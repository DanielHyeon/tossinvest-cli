# a205 review

## Pre-Edit Gate (2026-11-27, 팀메이트 Opus)

```text
Pre-Edit Gate:
- change id / task id: a205-exit-observation-2s / 2.2 · 2.3
- 대상 심볼(패키지.함수):
    생산(상수 · 주석만, 함수 본문 0): engine.DefaultExitObservationInterval(5s→2s) · engine.DefaultExitObservationOutage 주석 ·
      engine.externalBuyListTimeout 주석 · console.lineRefreshInterval(5s→2s) · console.engineRuntimeInterval(5s→2s)
    시험(기존 함수 본문 편집): console.TestTheRedrawCadenceIsTheEnginesAndNotTheCaches · console.TestTheCacheIntervalsAreTheirOwnConstants ·
      (r1 #1 뒤 추가) console.TestTheOverviewSpendsNothingHoweverOftenItReloads
    시험(새 파일): engine.TestA205DefaultExitObservationIntervalIsTwoSeconds · engine.TestA205LowerLimitRefreshBudgetAtTheDefaultInterval
- CodeGraph definition/callers/callees/impact: analysis/code-context/codegraph-baseline.md(1.6.0, base e2921fc00) — 각 상수의 호출자 1,
    `Interval()` 의 Tracer 호출은 CodeGraph 누락 → AST 로 보충
- CodeGraphContext 후보와 evidence reconciliation: not-applicable(사유 codegraphcontext-context.md) · 미해소 불일치 0(evidence-reconciliation.md)
- 기존 동작 파악 근거: base AST 7(analysis/ast-evidence/claims.md C1~C4) · 생산 배선 cmd/tossctl/engine.go:675-685(Interval 미전달) ·
    사전 탐침(상수만 2s, 엔진 패키지 시험 rc 0) · 콘솔 import 금지 static_test.go:598
- Function Logic Map / Branch Test Map: analysis/function-logic/internal-console--testtheredrawcadenceistheenginesandnotthecaches/ ·
    analysis/function-logic/internal-console--testthecacheintervalsaretheirownconstants/ ·
    analysis/function-logic/internal-console--testtheoverviewspendsnothinghoweveroftenitreloads/(r1 #1 뒤, 편집 전 scaffold · 편집 후 AST)
    (생산 함수 본문 편집 0 — 번들 불요, check_analysis required = 위 시험 함수 3)
- upstream 상속 테스트 영향: no — upstream/main 에 internal/app/engine 없음(design D6), 콘솔 두 상수는 TossOS 전용
- 실패 테스트 선행 작성: yes — analysis/verify/red.txt
- 설정·DB·journal 변경과 rollback: 없음(스키마 · 설정 키 · 토글 0). 런타임 쓰기 빈도만 2.5배(design §5). rollback = 직전 이미지로 엔진 교체
- 안전 불변식 §0 위반 여부 검토: 통과 — §0.3 손절 즉시성: 판정 주기가 빨라지고 하한가 갱신기는 판정 goroutine 밖(C2) ·
    §0.4 공식 API 호출 추가 없음(같은 호출의 빈도 증가 — design §5 에 계상) · §0.9 손절 · 익절 규칙 무변경, 관측만 잦아짐(보수 방향) ·
    §0.2 토글 아님, 엔진 없는 upstream 과 동일 · §0.7 운영 토글 flip 0
```

## proposal-freeze 리뷰

이 change 는 상수 3개 · 주석 2곳 · 시험 3개라 proposal-freeze 리뷰를 구현 리뷰와 **합쳐** 한 번에 받음(사유: 설계 결정이 diff 와 같은 크기이고,
리뷰 회차 상한 2 — Manager 지시). 리뷰어에게 proposal · design · spec delta · diff 를 함께 주고 설계 결정 D1~D6 을 적대적으로 보게 함. 아래 「구현 리뷰」 참조.

## 구현 리뷰 r1 (2026-11-27, Codex codex-cli 0.165.0 — 작성자와 다른 계열, 적대적 Eng · proposal-freeze 겸)

- 구성: Codex 1 보이스, `codex exec -s read-only`, 입력 = proposal · design · spec delta · tasks · claims · diff(`git diff` + 새 시험 파일). 리뷰어 실행 전후 `git status --porcelain` 동일(쓰기 0).
- 판정: **FAIL** — P0/P1(런타임 안전 결함) 0, P2 blocker 5. 리뷰어 원문 요지는 아래 표, 7 항목 판정 ①~⑦ 포함.

| # | 지적 | 처분 | 근거 |
|---|---|---|---|
| 1 | [P2] `TestTheOverviewSpendsNothingHoweverOftenItReloads` 가 2s 에서 반드시 실패(10회 × 2s = 20s ≤ TTL 30s) | **수용** — `redraws` 10 → 16(32s). 조건(창 > TTL)은 그대로 | 첫 GREEN 실행(`analysis/verify/green-attempt1.txt`)이 같은 실패를 냄 — 리뷰가 먼저 짚음. 새 FLM 번들 |
| 2 | [P2] D2 「겹침 0」 논증 불성립(시한은 토큰 수신 뒤 시작), 새 시험의 `prefetch+read ≤ interval` 은 항등식 | **수용** — design D2 를 「예산 합 = 주기」와 「비중첩」으로 분리, (가)·(다)의 「지킴」 철회, 항등식 단언 삭제 · 시험 이름 `…BudgetAtTheDefaultInterval` 로 바꾸고 「비중첩 증명 아님」을 주석에. 비중첩 강제는 새 가드 → **사람 결정**(R1b) | `refresh` :191 · :221, `Run` :434 · :435 |
| 3 | [P2] 「재시도가 잦아 첫 성공까지 기대 시간이 늘지 않음」 · 「약화 아님」은 미입증. 생산 admission=nil | **수용** — 미입증으로 정정, 「오늘의 LIMIT ≠ 하한가 보호」 명시, 생산 dormant(`engine.go:627`) 사실 추가 → 위험은 활성화 뒤 조건부(R1). 예산 재배분 (다)는 **사람 결정** | `engine.go:627`, a087 order-execution delta :34 |
| 4 | [P2] a197 3s 를 단계 전체 지연 상한처럼 설명 | **수용** — design D3 정정(3s 는 목록 판독만, 단계 전체 시한 없음 — 같은 파일 :159). 코드 주석은 「이 단계가 도는 주기만 다음 주기 시작이 최대 이만큼 밀림」→ 단계 체류만큼으로 고침 | `a197_external_opposite_buy.go:159-160` |
| 5 | [P2] 부하 표를 안전 상한으로 읽을 수 있음 | **수용** — §5 에 「평균 추산, 안전 상한 아님」과 표 밖 호출(a197 5쪽 · 취소 · 401 재전송 · 다른 루프 · 다른 프로세스 · 버스트) 명시, K≥4 경계 삭제. 감쇠 · admission 은 **사람 결정**(R2) | `client.go:325`, `a197…:260` |
| ⑦ | D6 「엔진이 꺼져 있으면 변화 없음」 부정확 — 콘솔 재로드는 엔진과 무관하게 바뀜 | **수용** — D6 · proposal 정정(upstream 에 콘솔도 없음 실측 0) | `git ls-tree upstream/main` |

- 새 가드 추가: 0(Manager 지시). 사람 결정으로 넘긴 것: R1(시한 재배분 · `/price-limits` 지연 측정), R1b(비중첩 강제), R2(재제출 감쇠 · admission).
- `analysis/verify/red.txt` 의 `TestA205LowerLimitRefreshStillFitsInsideOneInterval` 는 r1 전 이름(같은 시험 — RED 원문은 고치지 않음).

## 구현 리뷰 r2 (2026-11-27, Codex — 마지막 회차)

- 판정: **PASS** — r1 #1~#5 · ⑦ 처분 전부 확인, 잔여 blocker 0, 새 P0/P1 0. 리뷰어 실행 전후 `git status --porcelain` 동일.
- P3 두 건 **수용**: (1) 새 시험 주석이 「실제로 자는 주기」를 고정한다고 과장 → 「상수와 `Interval()` 반환값」으로 축소, Run · Sleep 미실행 명시.
  (2) proposal 의 「시험 함수 본문 2개」 → 3개.
- 리뷰 회차 상한 2 도달 — 추가 회차 없음. 사람 결정으로 넘긴 것: R1 · R1b · R2(design 「남은 위험」).

## 검증 (영향 범위 — 전체 시험 · `make gate` 는 요청 없음, 안 돌림)

| 명령 | 결과 | 원문 |
|---|---|---|
| `go test -count=1 -run A205 ./internal/app/engine/` + 콘솔(RED, 상수 5s) | rc 1 — 새 시험 2 · 콘솔 5 실패 | `analysis/verify/red.txt` |
| `go test -count=1 ./internal/app/engine/... ./internal/console/... ./cmd/tossctl/`(첫 GREEN) | rc 1 — engine 10m 기본 시한 초과(동시 부하 · 단독 406.7s), console `TestTheOverviewSpendsNothing…` 실패(r1 #1), **cmd/tossctl ok 71.4s** | `analysis/verify/green-attempt1.txt` |
| `go test -timeout 30m -count=1 ./internal/app/engine/... ./internal/console/...`(r1 처분 뒤) | **rc 0** — engine 429.8s · console 75.8s | `analysis/verify/green.txt` |
| 대상 시험 `-v`(A205 2 · 콘솔 3) | rc 0, 5 PASS | `analysis/verify/targeted-v.txt` |
| `make lint`(gofmt · vet · 태그 vet) | rc 0 | `analysis/verify/lint.txt` |
| `make test-race` 둘째 줄(엔진 목록) + `-race -run 'A087|A205|LowerLimit|ExitObserver'` | rc 0 · rc 0, DATA RACE 0 | `analysis/verify/race.txt` |
| `go test -tags tossos_testseams ./internal/app/engine/ ./internal/console/`(test-seams 중 영향 패키지) | rc 0 — 572.4s · 100.6s | `analysis/verify/seams.txt` |
| `check_analysis.py --change` · `openspec validate --strict` · PM `--check` | rc 0 · rc 0 · rc 0(required 3, 증거 완전) | `analysis/verify/sdd-checks.txt` |

- 실행 순서 주의: green.txt 뒤에 바뀐 것은 주석뿐(a197 주석 한 줄 · 새 시험 주석 — r2 P3). seams · race(둘째 명령) · sdd-checks 는 최종 트리에서 돎.
- 안 돌린 것: 저장소 전체 `make test` · `make test-seams` · `make test-race` 첫 줄(전략 7 패키지 — 이 change 와 무관), `make sdd-check`(이 worktree 에 CodeGraph 색인 없음), `make gate`.
  `cmd/tossctl` 은 첫 GREEN 의 통과 결과(생산 상수는 최종과 같음, 그 뒤 생산 코드는 주석만 바뀜).

## 종결 기록 (2026-11-30 — 종결 1단계, 문서 정리만; 적대 리뷰 r1 · gstack 리뷰 수리 반영)

브랜치 `docs/close-a205`(base main `9443af467`). 이 단계는 tasks 4.1 · 4.2 체크, 4.3 을 「`make gate` → archive」 한 task 로 고침, 이 절,
읽기 전용 측정 하네스(`analysis/a205_measure.py` · URI 자체 점검 `analysis/a205_measure_uri_check.py`)와 그 출력, Manager 스크립트 · 출력 사본,
`docs/ROADMAP.md` 「a207 이월」 · 「a209 이월」 메모 · 「a205 이월」 절만 더함. 4.3(`make gate` → archive) · main 병합은 하지 않음 — 2단계.

**출처 규칙**: 아래 수치는 모두 커밋된 출력 파일에서 옴(파일명을 함께 적음). 대화 도구 출력에만 있던 값(첫 측정의 19:08 stat · 19:09:01 표본 등)은 쓰지 않음.
`*.out.txt` 의 `measured_at` 이 측정 시각임 — growth · places · unblock · deploy 는 2026-11-30 20:05 KST 재측정.

- **4.1 배포 — a205 전용 `make image` 없음, a207 · a209 이미지로 배포됨, 교체 창은 미측정**(`analysis/a205_deploy.out.txt`).
  착지 `ae025f919` 는 a207 이미지 커밋 `baeddfe31`(image `ec3b4aaa9117`, 생성 2026-11-28T10:00:40+09:00, 먼저 릴리스)과 현재 릴리스 a209 이미지 커밋 `8db0463b7`
  (image `0c4c813eb033`, 생성 2026-11-28T20:16:30+09:00)의 조상(`merge-base --is-ancestor` 둘 다 rc 0). `tossos-tossos-1` · `tossos-httpapi-1` 둘 다 `0c4c813eb033`,
  컨테이너 생성 2026-11-28 20:18:08 · 20:17:55 KST.

### 4.2 주기 — 2s 주기로 돎, 예측보다 김, 원인 미측정

운영 저널 `exit_states.last_observed_at` 을 `?mode=ro` 로 0.25s 폴링(간격 = 연속한 저장값의 차).

| 측정 | 시각(KST) | 갱신 행 | 간격 수 | min | p50 | p90 | max | 출처 |
|---|---|---|---|---|---|---|---|---|
| Manager | 쉘 08:15:29~08:16:18(폴링 40초, 전체 약 49초) | 4 | 66 | 2.12 | 2.29 | 2.35 | 2.37 | `analysis/a205_manager_cadence_0815.py` · `a205_manager_0815.out.txt` |
| 재측정(`a205_measure.py cadence 40`) | 18:56:07 시작 | 1 | 19 | 2.07 | 2.08 | 2.09 | 2.15 | `analysis/a205_measure.cadence.out.txt` |
| 참고: design F1(5s 때, US 1종목) | 2026-11-27 | 1 | 106 | 5.067 | 5.083 | — | 5.158 | design F1 |

- 예측 기준 둘: design F1 예측 p50 = 2 + (5.083 − 5) = **2.083s** → Manager p50 **+0.21s**, 재측정 p50 ≈0. 예측 범위(2.07~2.16s) 상한 대비 Manager p50 **+0.13s**.
- 교란 요인 둘 — 어느 쪽도 단정하지 않음(처리시간 자체는 재지 않음):
  1. 갱신 행 수 4 대 1(행이 많을수록 주기당 처리시간이 는다는 가설).
  2. Manager 창이 거절 반복 구간의 시작과 겹침 — 첫 `PROPOSAL_REFUSED` · 첫 비압축 LADDER_PARTIAL 행 모두 08:15:50(`a205_measure.growth.out.txt` 의 first~last 열).
     그 창(08:15:29~08:16:18) 안 PLACE 13 건 전부 `opposite_pending_order_exists` 거절(`a205_measure.places.out.txt`) — 거절 반복의 기록 · 제출 처리가 같은 루프에 들어감.
- 최대 표본 간격: 2.37s 는 짧은 두 창(약 49초 · 40초)의 **관측 최댓값이지 상한이 아님**. 5s 때 관측 최댓값은 약 5.1s(design F1).

### 4.2 R3 — 판정 기준 없는 관찰 과제

design R3 은 「성장률 미측정, 관찰」로만 남겼고 상한을 정하지 않음 — PASS · FAIL 판정이 아님.

- **두 checkpoint 시점 사이 db 크기 차**: db mtime 08:16:02 KST 68,947,968 B → 18:34:02 KST 73,314,304 B, **+4,366,336 B**(Manager 출력의 08:16 직후 · 18:52 stat).
  WAL 모드에서 db 파일 크기 · mtime 은 checkpoint 때만 바뀌므로 이 값은 두 checkpoint 사이에 db 로 옮겨진 성장분임. **하루 성장률로 읽지 않음**
  (구간이 하루가 아니고 미국 세션이 빠짐).
- **checkpoint · WAL 재시작 직접 증거**(`analysis/a205_measure.wal.out.txt` — 60s 간격 50 표본 원 출력):
  19:09:17 db mtime 19:08:52(18:52 stat 의 18:34:02 이후 checkpoint 한 번) · WAL checkpoint 순번 112 · mxFrame 11 → 19:43:17 mxFrame 984 →
  19:44:17 db mtime 19:43:50 · 순번 **112 → 113** · mxFrame 12 — 자동 checkpoint(약 1,000 프레임) 뒤 WAL 이 처음부터 다시 쓰임(이 시간대 갱신 행 1 개, 주기 약 35 분).
  두 checkpoint 뒤 db 크기는 73,314,304 B 그대로. WAL 파일 크기(4,564,992 B)가 일정한 것은 최고 수위라 증거로 쓰지 않음(r1 정정).
- 20:05 재측정 page_count 17,899 × page_size 4,096 = db 크기, freelist 0(`a205_measure.growth.out.txt`).
- `exit_events` KST 일별 행(`date(created_at,'+9 hours')`, 0 행인 날 포함): 11-24 5 · 11-25 244 · 11-26 79 · 11-27 239 · 11-28 0 · 11-29 0 · 11-30 1,204
  (**11-30 은 20:05 KST 까지 부분일**). 11-30 의 1,204 중 거절 반복(`PROPOSAL_REFUSED`) 535 + 압축 행(`recomputed_repeat`) 531(스냅숏 JSON 0 B).
  **같은 조건의 5s 기준선이 없음** — 11-25~27 은 5s · a207 압축 전이고 막힘 조건(포지션 수 · 거절 사유 · 길이)이 달라, 「거절 반복 구간 행 2.5배」(design §5)는 재지 못함.
- 압축되지 않은 recomputed 행의 스냅숏 JSON 은 행당 **6,246~6,314 B**(11-30 action 없는 recomputed 100 행 624,625 B · 최신 recomputed 100 행 631,384 B) —
  a207 압축이 없었다면 531 행 × 약 6.2~6.3 KB ≈ 3.3 MB 가 더 쌓였을 것(**추정**). 미국 세션 몫은 재지 않음 → `docs/ROADMAP.md` 「a205 이월」 R3.

### a207 이월 관측 (→ `docs/ROADMAP.md` 「a207 이월」 갱신)

- **압축 행**: 11-30 압축 행 531 = LADDER_PARTIAL 528(08:15:52~08:43:14, 두 포지션) + STOP_LOSS_LADDER 3(08:18:54 · 09:05:21 · 09:05:46, 세 포지션).
- **생산 압축 술어와 두 방향 대조**(`a205_measure.py growth` 의 `d2_forward` · `d2_reverse`):
  압축 행 → 술어 참 **531/531**, 압축 안 된 무장 행 → 술어 참 **0/12**(참이면 압축됐어야 할 행). 술어는 생산 `repeatsARefusedArmTx`
  (`internal/journal/a207_compact_evidence.go:27-47`)와 같은 거름 · 비교(직전 무장 행 = intent 있음 · 훅 아님, decision_id 있음, `coalesce(세대,1)` · action ·
  `coalesce(level_after,'')` 같음, 그 intent 에 거절 · 취소 훅)를 씀. 생산과 다른 점:
  (1) 생산은 쓰기 순간 엔진의 현재 (세대, action, 수준)을 넣고, 하네스는 그 행에 저장된 값을 넣음 — 두 값이 같다는 전제.
  (2) 하네스는 해제 훅을 그 행보다 앞선 행(`h.id < e.id`)으로만 셈 — 생산은 쓰기 순간 뒤의 행이 없으므로 같은 집합.
  (3) 앞 커밋의 하네스 훅 목록에는 `READOPTED` 가 없었음(지금은 생산 `a207HookActions` 와 같은 7 개). READOPTED 행은 intent 없이 쓰이므로
      (`internal/journal/apply_hook.go:750-754`, `ProposedIntentID` 없음) 「intent 있음」 거름에서 이미 빠져 결과가 같음.
  (4) 조회 실패 시 전체 증거로 떨어지는 D1b 갈래는 원장에서 구별되지 않음 — 0/12 가 D1b 0 회를 뜻하지는 않음.
  D2 키에는 거절 사유가 없어 **사유가 바뀌어도 압축됨** — STOP_LOSS 압축 행 3 이 반복한 직전 거절의 사유는 `opposite_pending_order_exists` 2 · `dispatch_rejected_by_broker` 1.
- 사유(그 행이 낸 PLACE = 자기 `proposed_intent_id` 의 마지막 시도): LADDER_PARTIAL 압축 행 528 은 `opposite_pending_order_exists`,
  STOP_LOSS_LADDER 압축 행 3 은 `broker_accepted`(수용된 재시도도 압축되는 design 의 예상 경우).
- **해소 알림 — 로그 이벤트 3건 관측, 원장과 하나씩 맞음**(`analysis/a205_unblock_log.out.txt`, `a205_measure.py unblock` — 로그 원문 · 경로 출력 0):
  - `"msg":"exit.proposal_unblocked"` 줄 3, 그 문자열을 담은 줄 전체도 3. 로그 첫 JSON 시각 2026-10-13T17:27:11Z, `engine.log*` 파일 1 개(회전 파일 없음).
  - 시각 23:18:54Z · 00:05:21Z · 00:05:47Z — STOP_LOSS_LADDER 압축 행(08:18:54 · 09:05:21 · 09:05:46 KST)과 **같은 초 또는 다음 초**(created_at 초 단위).
  - 본문(`logEvent` 가 남기는 `detail` = Body, `internal/obs/notifier.go:169-170`; 형식 `internal/app/engine/a207_unblock_notice.go:62-64`)에서 action · 거절 횟수 ·
    처음/마지막 거절 시각만 뽑음: STOP_LOSS_LADDER 80(23:15:50Z~23:18:51Z) · 454(23:26:32Z~00:05:18Z) · 1(00:05:44Z). 합 535 = 원장 `PROPOSAL_REFUSED` 535.
    각 이벤트마다 그 구간(±2s)의 거절 · 취소 훅 수가 같은 포지션이 정확히 1 개이고 그 포지션에 ±2s 안 수용 무장 행이 있음 — 세 이벤트가 서로 다른 세 포지션.
  - 반대 방향(놓친 해소 알림): 11-30 자기 PLACE 가 수용된 무장 행 8(압축 안 된 5 + 압축 3) 중 같은 세대 직전 무장이 거절 · 취소된 것 3 = 이벤트 3 — 놓침 0 · 중복 0.
    이전 날짜의 후보(10-22 1 · 11-16 1 · 11-25 2 · 11-27 1)는 a207 배포(2026-11-28) 전이라 대상 아님. 엔진 메모리의 거절 연속 셈은 재기동 때 사라지는데 이 창에는 재기동 없음
    (컨테이너 생성 11-28 20:18).
- **(나) 포지션별 「해소당 한 번」 — 이 표본(3건)에서 측정됨**(앞 판의 「로그로는 잴 수 없음」은 틀림 — `withoutFields`(`internal/obs/record_only.go:106-109`)가
  Fields 를, `logEvent` 가 Key(`internal/app/engine/a207_unblock_notice.go:60`)를 빼지만 Body 의 횟수 · 시각으로 원장 거절 구간과 대조할 수 있음).
- **(가) relay 원격 전달 — 남는 미측정(좁힘)**: `RecordOnly.Notify`(`internal/obs/record_only.go:45`)는 `:51` 에서 로그를 찍고 `:57` 에서 `Relay.Offer` 로 넘김.
  버퍼 가득 · 중지(`internal/obs/normal_relay.go:43-57`), 전송기 없음 · `Publish` 오류(`:103-111`)는 모두 `engine.normal_alert_dropped`(`trigger_event` 에 유형)를 남기는데
  그 줄이 0(모든 유형 0, 이 유형을 담은 줄 수 = msg 줄 수 3) — 같은 로그 파일 · 회전 없음 전제에서 **Publish 는 오류 없이 돌았음. 원격 수신만 미확인**.

### Manager · 리뷰 수치와 다른 점

- `exit_events` 일별 행의 날짜 표지: Manager 「11-24 244 · 11-25 79 · 11-26 239」는 KST 로 세면 11-25 244 · 11-26 79 · 11-27 239(KST 11-24 는 5 행).
- 압축 LADDER_PARTIAL 첫 행은 08:15:52 — 08:15:50 은 같은 구간의 첫 비압축 LADDER_PARTIAL · 첫 거절 행.
- 리뷰 r1 의 「STOP_LOSS_LADDER 가 `opposite_pending_order_exists` 거절 뒤 `broker_accepted` 3회」 — 반복한 거절 사유는 2 · 1 로 갈림(위).
- 앞 판의 「18:55 재측정」 · 「19:09:01 mxFrame 4」는 커밋된 출력에 없어 지움 — 지금 수치는 20:05 재측정 · 19:09:17 원 출력.

### 측정 방법 · 한계 · not-applicable

- 하네스는 저널 경로를 `pathlib.Path(...).resolve().as_uri()` 로 퍼센트 인코딩한 뒤 `?mode=ro` 를 붙여 엶 — 경로 속 `?` `#` 이 질의 인자가 되지 않음.
  자체 점검 `a205_measure_uri_check.py`(임시 scratch DB, 운영 저널 아님) rc 0(`analysis/a205_measure.uri-check.out.txt`): 옛 조립은 주입으로 쓰기 성공(양성 대조군),
  고친 `connect()` 는 주입 문자열을 파일 이름 그대로 열어 쓰기 `readonly` 거절 + 같은 연결 SELECT 가 미끼 표 3 행, 정상 경로도 `readonly` 거절 + SELECT 2 행,
  다른 DB 를 여는 변이 대조군은 실패. 사본에서 `journal_uri()` 를 옛 조립으로 되돌린 변이는 점검을 rc 1 로 깨뜨림(커밋 안 함, 실행만).
- 「쓰기 0」이 아님: `mode=ro` 연결도 WAL 모드에서 `-shm` 읽기 표지를 갱신함. 하네스는 `-wal` · `-shm` 이 있고 저널 소유 uid = 실행 uid 일 때만 저널을 엶
  (없으면 SQLite 가 만들 수 있음) — 엔진과 같은 uid 로만 돌릴 것. `wal` 은 `-shm` · `-wal` 앞 136 · 32 바이트만 `open(…, 'rb')` 로 읽음.
- 출력은 건수 · 바이트 · 시각 · 사유 코드 · action · 분포만(행 키 · id · 종목 · 가격 · 로그 원문 출력 0). cadence 는 운영 중인 저널을 직접 폴링하므로
  재현 시각의 포지션 수 · 막힘 여부에 따라 값이 달라짐. growth · wal · unblock 은 실행 순간의 스냅숏.
- 측정 중 실수 하나: 첫 리뷰 수리 때 engine.log 첫 줄 앞 30자(경로 문자열)를 한 번 대화 출력에 냄 — 커밋된 파일에는 없음. 이후 하네스는 로그 원문을 내지 않음.
- **not-applicable**: 이 단계는 생산 · 시험 Go diff 0(문서 · Python 측정 스크립트만, 기존 함수 편집 0)이라 Function Logic Map · 변이 원장 · 다중 적대 리뷰는
  not-applicable(경량 적대 리뷰 r1 · gstack 리뷰를 받음 — 지적 전부 이 절과 ROADMAP 에 반영).
- 남은 것: 4.3 `make gate CHANGE=a205-exit-observation-2s` → archive(2단계 — 사용자 명시 요청 시), `docs/ROADMAP.md` 「a205 이월」(R1 · R1b · R2 · 미국 세션 R3),
  「a207 이월」 (가) 원격 수신.

## 완료 게이트 (2026-11-30 KST · 게이트 시각은 UTC, 사용자 「네 돌리세요」)

- 선행: 착지 `ae025f919`(기존 `landed-commit.txt`, 재기록 불필요 — ⑤ required 3 이 종결 1단계 측정과 같음) → origin/main = 브랜치 base `9443af467` 라
  merge 불필요(rebase 아님) → 4.3 체크 · tracker 재생성(`27d67dbfb`, a205 `in_progress` → `implemented`) → `UV_OFFLINE=1 make sdd-infra` rc 0(워크트리 venv 없음).
- `make sdd-sync` rc 2 — advisory 둘 시한 초과(`codegraphcontext update` 300s · GBrain project sync 1800s, a207 선례와 같음, 판정 아님). HEAD `27d67dbfb` 무변
  (`head-before-sync.txt` · `head-after-sync.txt`), 미커밋 0. `make sdd-check` rc 0(`CodeGraph hard-evidence index matches the worktree`, advisory 둘 stale WARN).
  `codegraph status` 워밍업 0.46s · 0.37s · 0.41s. 로그는 지문을 깨지 않게 워크트리 밖에 두었다가 게이트 뒤 `analysis/gate/` 로 옮김.
- **1 회차 — HEAD `27d67dbfb`, rc 0, `GATE PASS`(11/11)** — 원문 `analysis/gate/gate-1.log` · `gate-1.rc`(2026-11-30T12:41:08Z → 13:25:03Z, 끝난 뒤 HEAD 무변 · 미커밋 0):

| 단계 | 결과 |
|---|---|
| ① tasks.md | OK |
| ② 미완료 태스크 | OK(0건) |
| ③ 짝 change | OK(선언 없음) |
| ④ review.md | OK |
| ⑤ Function Logic Map | OK — base `e2921fc00813` → landed `ae025f919` required 3, evidence complete or diff-proven exempt |
| ⑥ make sdd-check | OK |
| ⑦ make test | OK |
| ⑧ make test-seams | OK |
| ⑨ make test-race | OK(engine 이름 목록 240.2s) |
| ⑩ make vet | OK |
| ⑪ openspec validate | OK — (가) a205 strict valid · (나) 저장소 전체 오류 0; advisory 저장소 strict 5 passed / 49 failed(54) |

- 게이트 로그의 `ok` 패키지 줄 254, `FAIL` 줄 0. 운영 audit `~/.local/share/tossos/audit.log` · `~/.config/tossctl/audit.log` stat 은 게이트 전후 같음
  (size=256524 · 671, mtime 2026-11-28 20:18:12 · 10:01:58 +0900, 파일은 안 엶 — `analysis/gate/audit-stat.txt`).
