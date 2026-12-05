# a226 구현 적대 리뷰 r1

대상: worktree `/home/daniel/tossos-work/a226`, branch `feat/a226-a197-stage-survives-a-panicking-log-sink`, HEAD `da235aba4`(시작 · 끝 같음), base `c7fec3694`.

## 1. 판정

BLOCKER 0 · P1 0 · P2 0 · P3 3.

## 2. 발견

### P3-1 — a197 취소 경로에서 싱크가 패닉하면 「취소 전 기록」 없이 외부 매수 취소가 나감. design 에도 시험에도 없음
- 자리: `internal/app/engine/a197_external_opposite_buy.go:177`(`recordExternalBuyCritical` → 알림 꺼짐이면 `externalBuyLog(item, true, e.Title)`, `:430`) 다음 `IssueReduction` · `Submit.Cancel`(`:186-207`).
- 결함: base 에서는 이 「취소 시도」 줄 쓰기가 패닉하면 단계가 끊겨 그 주기에 취소가 나가지 않았음. 처리기 줄도 패닉하면 엔진이 내려감. a226 뒤에는 줄만 유실되고 사람의 BUY 주문 취소가 그대로 나감. 결과 줄(`:207` 확정, `recordExternalBuyUncleared`)도 같은 싱크라 유실될 수 있음.
- 결과는 싱크가 정상일 때와 같은 제출이라 spec 「제출을 바꿔서는 안 된다」 와 맞음. 원장(IssueReduction 결정)에는 흔적이 남음. 그래서 결함이라기보다 미기술 · 미시험임.
- 문제는 a197 D6 의 「취소를 내기 전에 기록」 보장이 알림 꺼짐 모드에서 「싱크가 받으면」 으로 약해진 점임. 이것이 주문 경로(High-risk)의 동작 변화인데 design D1 · D3 · 남는 위험에 없음.
- 시험 1 의 고정물은 판독 실패 · 판독기 없음 · 빈 목록 세 갈래뿐이라 취소 갈래에는 안 닿음.
- 수리 한 줄: design 「남는 위험」 에 이 갈래(줄 유실 뒤에도 취소는 나감, 증거는 원장)를 적고, 원하면 취소 갈래 + 한 번 패닉 싱크로 「취소 1 회 · 패닉 미유출」 시험을 하나 둠.

### P3-2 — 생산 주석이 절대 줄 번호(L79)를 인용함
- 자리: `internal/app/engine/a218_giveback.go:141`(「처리기(L79)」), `internal/app/engine/a226_log_write_recover.go:6`(「처리기(L79)」).
- 결함: 지금 L79 는 `o.givebackFailed("panic")` 로 맞음. 하지만 `recordGivebackMarks` 위쪽을 편집하면 조용히 낡음(얼린 좌표 문제).
- 수리 한 줄: 「recordGivebackMarks 의 패닉 처리기」 처럼 이름으로 가리킴.

### P3-3 — `externalBuyLog` 주석 「이 줄만 감싼 recover」 가 실제 범위보다 좁게 말함
- 자리: `a197_external_opposite_buy.go:444-447`.
- 결함: defer 는 nil 판정 뒤 함수 나머지 전체(인자 조립 + 두 갈래 쓰기)를 덮음. 인자 조립은 필드 읽기뿐이라 패닉 원천이 없고, design D1 도 이 모양을 허용함(r1 P3-3). 행동 결함은 아님.
- 수리 한 줄: 「이 함수의 쓰기(인자 조립 포함)만」 으로 고치거나 그대로 둠.

### 결함 없음으로 확인한 것
- **A 회수 범위:**
  - `externalBuyLog` 의 defer 는 nil 판정(`:441-443`) 뒤에 있음.
  - Go 의 recover 는 자기 프레임 아래 패닉만 받으므로 판독기 · 취소 패닉(`handleExternalBuy` 안)에 닿지 않음. M7 · 시험 8 이 실측함.
  - `givebackWarn` 은 `Warn` 한 호출만 감쌈.
  - `givebackFailed` 를 base(`git show c7fec3694:…a218_giveback.go` 139-156)와 나란히 대조함: 래치 대입 순서와 값, B1 의 「쓰기 앞 갱신」, B2 의 「쓰기 뒤 초기화」 가 바이트 동일함. 다른 점은 호출 대상(`o.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, …)` → `o.givebackWarn(…)`)과 주석뿐임.
  - `repeats` 인자는 호출 전에 평가되므로 줄 값도 같음.
- **B 정상 싱크:**
  - 줄 문구 · 필드 · 순서 · 레벨(Warn/Event)이 그대로임.
  - `givebackWarn(args...)` 는 같은 슬라이스를 `Warn` 에 넘김.
  - defer 클로저는 캡처가 없어 할당이 없음.
  - nil `*obs.Logger` 는 `emit`(`internal/obs/log.go:194`)이 받으므로 nil-safe 가 유지됨.
  - 회수 뒤 잠금 상태: slog `commonHandler.handle` 이 `h.mu.Lock(); defer h.mu.Unlock()` 이라 패닉 뒤에 잠금이 풀림(go1.26.5 소스 확인). redact 는 쓰기 경로에 잠금이 없음.
- **C 시험:**
  - 1 (가)(나)(다)(라) · 5 (가)(나) · 8 이 design 문장과 맞음.
  - (나)의 시도 수는 `a226Stage` 를 담은 줄만 셈. 처리기 줄도 같은 stage 필드를 가지므로 M9 · M2 에서 2 · 1 이 됨(실측 출력 아래).
  - (다)의 a129 줄은 `arm` 이 기록을 비운 뒤 그 주기에 쓰인 줄임. `endExitOrderCycle` 순서(`exit_order_log.go:239-251`, a197 → a225 → 해소 → a129 대기열)상 a197 뒤에 쓰임.
  - `a226Sink` 는 패닉 전에 `mu` 를 풂. `a226Pager.calls` 는 비동기화지만 판독기가 동기 호출(`:267`)이라 경합이 없음.
  - `-race -count=3 -run '^(TestA226|TestA225Evidence)'` 는 rc 0 임.
- **E a225 경로:**
  - 사본에서 세 상태를 실측함: archive 만 → ok, 활성 + archive → `found [...], want exactly one` FAIL, 활성만 → ok.
  - archive 커밋은 디렉터리를 옮기므로(동시 존재 없음) 그 커밋 안에서 깨지지 않음. 동시 존재는 누가 복사할 때만 생기고, 그때는 시끄럽게 실패함.
  - a226 시험이 `openspec/changes/a226-…` 를 언급하는 것은 주석 1 줄(`a226_panicking_sink_test.go:5`)뿐이고 파일 읽기는 0 임.
  - **P2 SURVIVED 처분은 타당함.** 개수 검사가 판정에 들어가는 것은 2 개 일치뿐인데 그 상태는 복사 없이 도달할 수 없음. 도달하더라도 두 파일이 같은 내용(이동)이라 잘못 읽을 위험도 없음. 0 개 일치는 `found[0]` 색인 패닉으로 여전히 실패함.
- **F census · 다른 시험(실제 실행):**
  - `go test -count=1 -timeout 60m ./internal/app/engine/` 무태그: ok 403s, rc 0.
  - 태그(`-tags tossos_testseams`): ok 519.7s, rc 0.
  - 엔진 소스를 읽는 바깥 패키지 14 개(measure · strategyworker · protection · position · soak · console · candidate · execgw · verifylive · strategyhandoff · campaignstateevidence · strategyengine · strategyrouter · accountbudgetruntime) 무태그: 전부 ok, rc 0.
  - 참고: 첫 엔진 패키지 실행은 기본 10 분 시한에 걸려 `TestA199AStopLossFromAVerifiedRunIsTheEvidenceForTheNextExitOnlyStart` 에서 timeout 됨. 원인은 변이 하네스 · race 실행과 동시에 돌린 부하이고, 단독 재실행(-timeout 60m)은 통과함.
- **H 주석:** 새 · 편집 주석이 전부 「~함/~음」 명사형 종결임.

## 3. 재현한 변이

사본: `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a226-rev-81270`(`git archive da235aba4`, .git 없음 · go.mod 있음 단언). 하네스 `…/scratchpad/mut.py`: 변이마다 원본 바이트 복원 → 정확히 1 회 치환 → 복원 sha 단언. 선택 시험은 `-run '^(TestA226|TestA197|TestA218|TestA129)'`.

| 변이 | 내용 | 무태그 | 태그 | 잡은 시험 · 사유(원문) |
|---|---|---|---|---|
| NONE | 무변이 대조군 | GREEN rc 0 | GREEN rc 0 | — |
| M5′ | givebackFailed 함수 전체 defer, givebackWarn 의 recover 제거 | CAUGHT | CAUGHT | TestA226TheGivebackRepeatLine…/sink_panics_once_then_recovers: 「lines … through the interval = 1 (… repeats:11 …), want 0」 |
| M7 | runExternalBuyStage 에서 handleExternalBuy 를 recover 로 감쌈 | CAUGHT | CAUGHT | 시험 8 「a197 lines = [], want one warn handler line」 · 시험 2 「handler-line attempts = 0」 |
| M9 | externalBuyLog 무보호 + 처리기 줄만 따로 감쌈 | CAUGHT | CAUGHT | 시험 1 (나) 세 갈래 모두 「a197 line attempts = 2 handler-line attempts = 1, want 1 and 0」 |
| M2 | Warn 갈래에만 recover(Event 무보호) | CAUGHT | 안 돌림 | 시험 1 |
| Mx (추가) | B2 초기화를 쓰기 앞으로(repeats 0 이 됨, D2 금지) | CAUGHT | 안 돌림 | 시험 5 (나) · 시험 6 B2 |
| Mretry_a218 (추가) | givebackWarn 회수 안에서 같은 줄 다시 씀(spec SHALL NOT) | CAUGHT | 안 돌림 | 시험 3 · 4 · 5 |
| Mretry_a197 (추가) | externalBuyLog 회수 안에서 같은 줄 다시 씀 | CAUGHT | 안 돌림 | 시험 1 · 2 |
| (내 실수) | 초기화를 앞으로 옮기되 repeats 를 미리 캡처 | SURVIVED | — | 동등 변이(줄 값 · 상태 동일), 결함 아님 |

원장의 P2(a225 개수 검사 삭제) SURVIVED 처분은 위 E 의 세 상태 실측으로 타당하다고 판정함.

끝 상태: `git -C /home/daniel/tossos-work/a226 status --short` 빈 출력, HEAD `da235aba4446596f22cf4b78487196fa115fc53e`(시작과 같음). 사본 디렉터리는 끝에 지움.

## 4. 안 본 것

- `analysis/` 의 FLM/BTM 번들 · AST 산출물의 정확성(gen_flm.py · btm_coverage.py 재실행)은 안 봤음.
- review.md 의 freeze r1 · r2 처분 하나하나는 안 봤음. design v2 와 spec 만 대조했음.
- 이 change 가 범위 밖으로 둔 issues 1~11 은 결정 그대로 두었고 재검증하지 않았음.
- cmd/tossctl · internal/journal 패키지 시험은 안 돌렸음. 엔진 소스 파일 하나만 읽으며(position_policy_transport.go · gateway.go) 편집 파일과 무관함.
- `-race` 는 TestA226 · TestA225Evidence 에만 돌렸음. 엔진 패키지 전체 race 는 안 돌렸음.
- M1 · M3 · M4 · M5 · M6 은 원장 기록을 믿었고 재현하지 않았음. 내가 재현한 것은 M5′ · M7 · M9 · M2 와 추가 셋임.
- 운영 로그 · 저널 · 설정은 안 봤음(금지).
