# a225 구현 적대 리뷰 r1 (읽기 전용, HEAD 0968d11cc)

## 1. 판정

BLOCKER 0 · P1 1 · P2 1 · P3 4

## 2. 발견

### P1-1 상한 warn 줄을 submit 안 · Place 앞에서 recover 없이 동기로 씀 — 쓰기 대상이 패닉하면 손절이 나가지 않고 패닉이 ObserveOnce 밖으로 나감

- 자리: `internal/app/engine/a225_sellable_cap.go:132-134`(상한 warn), `:123`(10 초 만료 warn) → `sellableWarn` `:236` → `sellableLog` `:249`
  `o.opts.ExitOrderLog.Warn(obs.EventExitProposalCapped, args...)`. 호출 자리는 `exitloop.go:1606` — `IssueReduction`(`:1618`) · `Place` 앞.
- 결함: a129 정본(`exit_order_log.go:18-22` 「submit 은 줄을 쓰지 않고 이 주기의 대기열에 넣기만 함 … 줄 하나의 쓰기는 그 줄만 감싼 recover 안에서 함」,
  `writeExitOrder` `:268-279`)을 어김. `obs.Logger.emit` 은 slog 동기 쓰기이고(`internal/obs/log.go:194-204`) recover 가 없음. 생산 싱크는 stderr
  (`cmd/tossctl/engine.go:220` · `:686`). `Run`(`exitloop.go:470-481`)과 런타임에 recover 가 없으므로 패닉은 엔진 프로세스를 내림(손절 0 — 불변식 4).
  막힌 쓰기 대상(파이프 백프레셔)이면 이 손절과 같은 주기 뒤 포지션들의 판정 · 제출이 그만큼 늦음 — a129 가 막으려던 바로 그 지연.
- 실패 시나리오: 보유 10 · 앱 매도 4 → c1 sell x10 확정 거절 → 주기 끝 판독 6 → c2 에 로그 싱크가 패닉 → capAtSellable 의 warn 에서 패닉 → Place 0, 패닉이 ObserveOnce 밖으로.
  (기억은 warn 앞에서 이미 지워졌고, 발의는 무장된 채 attempt 없이 남음.)
- 재현(사본 `…/scratchpad/a225-rev-3823708`, 시험 `internal/app/engine/zz_review_r1_test.go`):
  `go test ./internal/app/engine/ -run '^TestReview' -count=1 -v`
  ```
  zz_review_r1_test.go:28: places in this cycle when the cap line was written = 0        (TestReviewCapLineIsWrittenBeforePlace — 줄이 Place 앞에 쓰임)
  zz_review_r1_test.go:48: panic escaped ObserveOnce: a129: the log sink panicked (places this cycle = 0)
  zz_review_r1_test.go:56: places = 0, want the capped stop submitted regardless of the log sink
  --- FAIL: TestReviewPanickingSinkDoesNotStopTheCappedStop
  ```
  같은 싱크(`a129Sink{panics:true}`)로 a129 의 `TestA129GAFailingOrPanickingLoggerDoesNotStopTheExit` 는 통과함 — a225 가 새로 연 길.
- 제안 수리: 상한 · 10 초 만료 줄을 `noteExitOrder` 처럼 주기 대기열에 넣고 주기 끝 recover 안에서 쓰기(또는 최소한 `sellableLog` 를 `writeExitOrder` 와 같은 recover 로 감싸고 Place 뒤로) + 패닉 싱크 시험 추가.

### P2-1 단계 recover 처리기가 같은 로거로 다시 써서, 쓰기 대상 패닉이면 recover 가 무력화됨

- 자리: `a225_sellable_cap.go:141-146` — `defer func(){ if r := recover(); r != nil { o.sellableLog(...) } }()`. 단계 안의 warn(`:163` · `:177` · `:151`)이
  패닉 싱크에서 패닉 → recover → 처리기의 `sellableLog` 가 다시 패닉 → endExitOrderCycle · ObserveOnce 밖으로 전파.
- 실패 시나리오: 판독 오류(또는 원장 재읽기 오류 · 기억 만료) + 패닉 싱크 → 그 주기 끝에서 프로세스 패닉. 그 주기 손절은 이미 나갔으나 이후 보호 0.
  r2 P3-7 이 요구한 「단계 패닉이 관측 루프를 내리지 않음」 이 로거 패닉에는 성립하지 않음.
- 재현: `TestReviewPanickingSinkOnReadFailure` → `panic escaped ObserveOnce through the a225 stage: a129: the log sink panicked` (FAIL).
  a197 의 `runExternalBuyStage`(`a197_external_opposite_buy.go:112-116`)도 같은 모양 — 선례 결함을 복제함(a197 쪽은 범위 밖, 기존).
- 제안 수리: 처리기 안 쓰기를 `defer func(){ _ = recover() }()` 로 감싼 별도 함수로(또는 sellableLog 자체를 recover 로 감쌈).

### P3-1 a197 대기열이 매 주기 차 있으면 a225 판독이 무기한 굶음

- 자리: `exit_order_log.go:237` `a197Reads := len(o.externalBuyQueue) > 0`, `a225_sellable_cap.go:153`. a197 대기열은 주기마다 새로 차고(포지션 간격 없음,
  `pickExternalBuyItem` `a197_external_opposite_buy.go:121-133`), 다른 포지션 X 의 손절이 반대 미체결로 매 주기 거절되고 a197 이 치우지 못하면(park · 판독 실패 · 대상 없음)
  매 주기 a197Reads=true → 포지션 Y 의 a225 판독 0 → Y 손절은 HEAD 와 같은 0 주 반복. HEAD 보다 나쁘지 않으나 design 「다음 주기 끝 판독 1」(시험 7b)은 두 주기 모양만 잼.
- 제안: a197 이 실제로 브로커를 읽었는지를 신호로 쓰거나, a225 지연 횟수 상한(예: 연속 2 주기) — 또는 남는 위험에 공시.

### P3-2 상한 warn 문구가 원인을 「원장 밖 매도(앱 주문 등)」 · 「남은 몫은 그 주문이 덮는다」 로 단정

- 자리: `a225_sellable_cap.go:133`. D1 은 모든 dispatch_rejected 에서 열리고, 매도가능 < 판정 수량은 원장 매도(flatten-all, evidence P2)나 원장 > 브로커 보유 표류에서도 생김.
  표류면 남은 몫을 덮는 주문이 없는데 운영자는 「덮인다」 로 읽음. 문구만, 판정 무변.
- 제안: 「매도가능이 판정 수량보다 적어 N 주만 냈다 — 남은 몫은 다른 작업 중 매도가 있으면 그것이, 없으면 아무것도 덮지 않음」.

### P3-3 판독 대상이 아닌 낡은 대기열 항목도 읽음

- 자리: `pickSellableItem` `:192-208`. 10 초 간격으로 미뤄진 항목은 그 포지션 손절이 더는 발의되지 않아도(시세 회복) 남아 있다가 읽힘 → 판독 1(≤1.5 s 주기 끝 체류) + 만료 warn 1. 항목당 한 번이라 유계.
- 제안: 무시 가능 · 또는 항목에 적재 시각을 두고 10 초 넘은 항목은 버림.

### P3-4 `sellableReadAt` · `sellableWarned` 를 닫힌 포지션에 대해 지우지 않음

- 자리: `:168-171`, `:226-241`. 프로세스 수명 동안 포지션 수만큼 자람(작음). D3 「닫힌 포지션 정리」 는 기억(memo)만 해당 — 래치는 남음.
  같은 id 가 다시 오지 않으므로 행동 영향 없음.

## 3. 재현한 변이(사본 `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a225-rev-3823708`, `git archive 0968d11cc`, 사본 toplevel 단언)

무변이 대조군: `go test ./internal/app/engine/ -run '^TestA225' -skip '^TestA225EvidenceOpsQueries$' -count=1` → `ok … 13.280s`.
하네스 `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a225-mut.sh`(정확히 1 회 일치 단언, 변이마다 `git checkout` 원복 + `git diff --quiet`), 로그 `…/scratchpad/mut-out/mut-*.log`.

| 변이 | 기대 | 결과 | 잡은 시험 |
|---|---|---|---|
| M22 단계 앞 기억 정리 루프 삭제 | CAUGHT | CAUGHT rc=1 | TestA225AMemoryNotUsedInTheNextCycleExpires |
| N2 `!found \|\| last.Before(...)` → `!found`(대기열 첫 항목) | CAUGHT | CAUGHT rc=1 | TestA225TheLongestUnreadPositionIsReadFirst |
| M5 `!(whole >= 1)` → `NaN \|\| whole < 0`(0 기억 — 손절 0 주, 불변식 4) | CAUGHT | CAUGHT rc=1 | TestA225TheCapOnlyLowersAndNeverZeroes(zero · below_one_share) |
| M19a WithTimeout → WithCancel(판독 시한 삭제, 불변식 4 지연) | CAUGHT | CAUGHT rc=1 | TestA225TheReadGoesThroughTheRetrierUnderADeadline, TestA225TheReadIsCutWithinItsDeadline |

명령(각 변이): `go test ./internal/app/engine/ -run '^TestA225' -skip '^(TestReview|TestA225EvidenceOpsQueries)' -count=1`.

M9 동등 판정(코드): 동의. `runSellableStage` 는 `:149-152` 에서 판독 전에 기억을 모두 지우고, 그 뒤 실패 갈래(`:162-165` · `:176-179`)까지 기억을 쓰는 곳이 없음 —
「실패 시 직전 기억 유지」 를 표현할 대상이 없음. 그 성질을 되살리려면 정리 루프를 옮기거나 지워야 하는데 그것이 M22 이고 CAUGHT 를 재현함.

## 4. 구현자 이탈 · 미검증 위험 판정

1. applyFloor 편집(applies 노출): 타당. 넷째 반환값은 Floor nil · !applies 에서만 false, 오류(ConfirmedFloor 오류의 "0" 포함) · 하한 ≥ 수량 · 부분 · 0 하한에서 true.
   CompareDecimal · SubDecimal 오류 갈래의 applies=true 는 submit 이 err 로 먼저 반환해 쓰이지 않음. 수량 · capped 값은 HEAD 와 같음. N3 원장 CAUGHT.
2. 「다음 주기」 = 단계 시작 시 기억 삭제: 타당. submit 은 ObserveOnce 본문(a221 재판정 `judgeAfterClear` 도 본문 `exitloop.go:616`)에서, 단계는 defer
   (`exitloop.go:539` → `exit_order_log.go:241`)에서 돌므로 「판독 주기 끝 → 다음 주기 본문」 창만 남음. 조기 반환 주기(SLO 지연 · workingSet · 시세 실패)에도 defer 가 돌아 만료됨.
   M22 재현 CAUGHT, M9 동등 동의(위).
3. retrier-nil 갈래 N/A: 타당. `NewExitObserver` 가 `opts.Retrier == nil` 을 거절(`exitloop.go:382`) — 그 갈래는 구조체 직접 조립(내부 시험)에서만 닿음.
- 미검증 위험(a221 「취소 전 부분 체결」 재판정 손절이 a225 상한을 탐): **코드상 도달 불가로 판정**(조건부). 기억이 있으려면 직전 주기 N 에 그 포지션 손절이
  제출 · 확정 거절돼야 하고, 손절은 isFullExit 라 제출 전에 길 치우기가 엔진 매도 0 을 확인함(`exitloop.go:1458-1503`). a221 재판정은 N+1 시작에
  엔진 귀속 작업 중 매도가 있어야 열리는데, 엔진 매도는 이 goroutine 의 submit 에서만 나옴(`rg '\.Place\(|IssueReduction\('` — exitloop · tracer(수동) · a197(취소)뿐) —
  N 의 유일한 submit 은 거절된 손절. 따라서 N 끝 판독과 N+1 재판정 사이에 엔진 매도가 생길 길이 없음. 도달하더라도 상한은 `1 ≤ 상한 < 판정 수량` 이라 HEAD(전량 → 거절 → 0 주)보다
  덜 팔지 않음(낡은 낮은 값 공시 범주). 단 「엔진 귀속 매도의 다른 생산자 0」 은 rg 한 번의 결과이고 콘솔 · CLI 경로가 엔진 귀속 attempt 를 만드는지는 안 봤음.

## 불변식 4 점검(A) 요약

- 첫 제출: capAtSellable 은 기억이 없으면 수량 그대로 · 브로커 조회 0(메모리 · 대기열 조작만). 정상 경로 판독 0 은 TestA225AStopThatIsAcceptedReadsNothing.
- 수량: 상한 결과 ∈ [1, 판정) — `mem.quantity` ≥ 1 정수(`:181-187`), cmp<0 일 때만 교체. 0 · 증가 길 없음(M5 · M4 CAUGHT).
- 지연: 단계는 대기열이 있을 때만, 판독 1 회, ctx 1.5 s(`readSellable` `:213-224`) — Retrier.Query 의 재시도 잠(`sleepWithin`)과 fn 호출에 같은 ctx 가 감. `pollContext` 는 막지 않음
  (`engine_poll.go:44-74`). 시한으로 못 끊는 것은 `getAcct` 토큰 획득(공시됨). 포지션당 10 초에 한 번 → 거절이 이어지는 동안 모든 포지션 다음 관측이 10 초당 ≤ 1.5 s 늦음(공시됨).
  예외: P1-1 · P2-1(로거).
- 401 이면 Retrier 가 Gate.Block(진입 차단)과 기록 전용 통지 — a197 · 확정 하한과 같은 경로(새 위험 아님).

## 동시성(F)

- sellable* 상태는 ObserveOnce 프레임(submit · defer 단계)에서만 만짐 — exit 관련 파일에 goroutine 생성 0(`rg 'go func|go o\.'`). 잠금 불필요.
- `go test -race ./internal/app/engine/ -run '^(TestA225|TestA221|TestA197)'`(사본): `ok … 405.008s`, `WARNING: DATA RACE` 0 건

## 선택 시험 실행(사본, 생산 diff 무변)

- 무태그 `-run '^(TestA225|TestA090|TestA091|TestA163|TestA197|TestA129|TestA221|TestA087|TestA092|TestA218|TestA207)'` → `ok … 129.069s`
- 태그 `-tags tossos_testseams -run '^(TestA225|TestA090|TestA091|TestA163|TestA197|TestA129|TestA221)'` → `ok … 99.115s`
- `./internal/obs/ ./internal/accountbudgetruntime/` ok. `./internal/execgw/` 는 사본에 `tools/` 가 없어 `TestA066LedgerUsageHasOneComputation` 이 lstat 실패(사본 산물) —
  worktree 에서 `go test ./internal/execgw/ ./internal/reconcile/ -run 'TestA225|TestA066LedgerUsageHasOneComputation'` → 둘 다 ok.
- census · 핀(H): a166 shapes.json 에 a225 편집 함수 없음(`exitwiring.go` · `exitloop.go` 미등재). obs 이벤트는 기존 `EventExitProposalCapped` 재사용 — 새 이벤트 등록 불필요.
  stage 값 레지스트리는 rg 로 없음(a197 도 문자열 직접).

## 한글 주석 · 새 파일(I)

- 새 로직은 새 파일 `a225_sellable_cap.go`, 기존 파일은 호출 한 줄 · 필드 · applyFloor 반환값만. 주석 종결 「~임/~함/~음」 대체로 지킴. 위반 지적 없음.

## 5. 안 본 것 · 돌리지 않은 것

- 전체 `go test ./...` · `make gate` · `make test-seams` 전체 · `make lint` 안 돌림(지시대로).
- a091 critical 수 핀 · a090 · a163 census 는 위 선택 시험 묶음으로만 확인 — 개별 핀 소스는 안 읽음.
- 콘솔 · CLI 경로가 엔진 귀속 sell attempt 를 만드는지(위 a221 판정의 전제) — rg 한 번만, 콘솔 코드 안 봄.
- 생산 stderr 쓰기가 실제로 막히는지(도커 로그 드라이버 모드) — 안 봄. P1-1 의 「막힘」 갈래는 코드 근거뿐, 패닉 갈래는 재현.
- 브로커 실제 응답(「보유 이하 · 매도가능 초과」 code) — 미측정(설계 공시와 같음).
- CodeGraph · logic-map 도구는 안 씀(rg · 직접 읽기 · 사본 실행으로 판정).
- 원장 ApplyExitFill 의 사다리 손절 부분 체결 뒤 재발의(남은 몫) — applyFloor 선례와 같은 성질로 보고 안 봄.

## 상태 확인

`git -C /home/daniel/tossos-work/a225 status --short` → 빈 출력, HEAD `0968d11cc57d4e7debfe437f2f2fda6f0caad759`. worktree 파일 편집 · 커밋 · push · 체크아웃 0. 변이 · 재현 시험은 사본에서만.
