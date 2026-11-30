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

## 종결 기록 (2026-11-30 — 종결 1단계, 문서 정리만; 적대 리뷰 r1 수리 반영)

브랜치 `docs/close-a205`(base main `9443af467`). 이 단계는 tasks 4.1 · 4.2 체크, 4.3 을 「`make gate` → archive」 한 task 로 고침, 이 절,
읽기 전용 측정 하네스(`analysis/a205_measure.py` · URI 자체 점검 `analysis/a205_measure_uri_check.py`)와 집계 출력, Manager 원 출력 사본만 더함.
4.3(`make gate` → archive) · main 병합은 하지 않음 — 2단계.

- **4.1 이행됨 — a205 전용 `make image` 없음.** 착지 `ae025f919` 는 a207 이미지 커밋 `baeddfe31`(image `ec3b4aaa9117`, 생성 2026-11-28T01:00:40Z,
  먼저 릴리스)과 현재 릴리스 a209 이미지 커밋 `8db0463b7`(image `0c4c813eb033`)의 조상(`merge-base --is-ancestor` 둘 다 rc 0).
  2026-11-30 18:54 KST `docker ps` · `docker image inspect` 읽기: `tossos-tossos-1` · `tossos-httpapi-1` 둘 다 `0c4c813eb033`
  = `tossos:a209-console-exit-evidence-counts-arming-rows-only-8db0463b7`.

### 4.2 주기 — 2s 주기로 돎, 예측보다 김, 원인 미측정

운영 저널 `exit_states.last_observed_at` 을 `?mode=ro` 로 0.25s 폴링(간격 = 연속한 저장값의 차).

| 측정 | 시각(KST) | 갱신 행 | 간격 수 | min | p50 | p90 | max | 원문 |
|---|---|---|---|---|---|---|---|---|
| Manager | 2026-11-30 08:15:29~08:16:18 | 4 | 66 | 2.12 | 2.29 | 2.35 | 2.37 | `analysis/a205_manager_0815.out.txt` |
| 재측정(`a205_measure.py cadence 40`) | 2026-11-30 18:56 | 1 | 19 | 2.07 | 2.08 | 2.09 | 2.15 | `analysis/a205_measure.cadence.out.txt` |
| 참고: design F1(5s 때, US 1종목) | 2026-11-27 | 1 | 106 | 5.067 | 5.083 | — | 5.158 | design F1 |

- 예측 기준 둘: design F1 예측 p50 = 2 + (5.083 − 5) = **2.083s** → Manager p50 은 **+0.21s**, 재측정 p50 은 ≈0. 예측 범위(2.07~2.16s) 상한 대비 Manager p50 은 **+0.13s**.
- 교란 요인 둘 — 어느 쪽도 단정하지 않음(처리시간 자체는 재지 않음):
  1. 갱신 행 수 4 대 1(행이 많을수록 주기당 처리시간이 는다는 가설).
  2. Manager 측정창 08:15:29~08:16:18 이 LADDER_PARTIAL 막힘 에피소드 시작(첫 비압축 행 08:15:50)과 겹침. 창 안 PLACE 시도 13(전부
     `opposite_pending_order_exists` 거절), 11-30 하루 PLACE 543 중 그 거절 534(`analysis/a205_measure.places.out.txt`) — 거절 반복 주기의 기록 · 제출 처리가
     같은 루프에 들어감.
- 손절 · 익절 트리거를 늦게 볼 수 있는 최대 표본 간격: 5s 때 약 5.1s → 관측 최댓값 2.37s.

### 4.2 R3 — 판정 기준 없는 관찰 과제

design R3 은 「성장률 미측정, 관찰」로만 남겼고 상한을 정하지 않음 — PASS · FAIL 판정이 아님.

- **두 checkpoint 시점 사이 db 크기 차**: db mtime 08:16:02 KST 68,947,968 B → 18:34:02 KST 73,314,304 B, +4,366,336 B(Manager 원 출력의 stat).
  WAL 모드에서 db 파일 크기 · mtime 은 checkpoint 때만 바뀌므로 이 값은 두 checkpoint 사이에 db 로 옮겨진 성장분임. 하루 성장률로 읽지 않음
  (구간이 하루가 아니고 미국 세션이 빠짐).
- **checkpoint · WAL 재시작 증거**(`analysis/a205_measure.wal.out.txt`): 19:08 KST stat 에서 db mtime 18:34:02 → 19:09:01 `wal` 표본에서 db mtime 19:08:52 —
  그 사이 checkpoint 가 db 를 씀. 같은 표본의 `-shm` 헤더 mxFrame 4 · nBackfill 0 · WAL 헤더 checkpoint 순번 112, WAL 파일은 4,564,992 B(약 1,108 프레임)
  — 유효 프레임이 앞 4 개뿐이라 WAL 이 처음부터 다시 쓰이고 있음(재시작). 이어서 60s 간격 표본에서 mxFrame 이 984(19:43:17)까지 자란 뒤
  19:44:17 표본에서 db mtime 19:43:50 · WAL checkpoint 순번 112 → 113 · mxFrame 12 — 자동 checkpoint(약 1,000 프레임) 뒤 WAL 재시작을 두 시점 사이에서 직접 봄
  (주기 약 35 분, 이 시간대 갱신 행 1 개 기준). 두 checkpoint 뒤 db 크기는 73,314,304 B 그대로(그 사이 페이지 수 증가 0).
  WAL 파일 크기가 일정한 것은 최고 수위라 증거로 쓰지 않음(r1 정정).
  `-shm` · `-wal` 은 `open(…, 'rb')` 로 앞 136 · 32 바이트만 읽음(쓰기 · 잠금 0).
- 18:55 · 19:09 재측정 page_count 17,899 × page_size 4,096 = db 크기, freelist 0.
- `exit_events` KST 일별 행(`date(created_at,'+9 hours')`, 0 행인 날 포함): 11-24 5 · 11-25 244 · 11-26 79 · 11-27 239 · 11-28 0 · 11-29 0 · 11-30 1,204.
  11-30 의 1,204 중 거절 반복(`PROPOSAL_REFUSED`) 535 + 압축 행(`recomputed_repeat`) 531(스냅숏 JSON 0 B).
  **같은 조건의 5s 기준선이 없음** — 11-25~27 은 5s · a207 압축 전이고 막힘 조건(포지션 수 · 거절 사유 · 길이)이 달라, 「거절 반복 구간 행 2.5배」(design §5)는 재지 못함.
- 압축되지 않은 recomputed 행의 스냅숏 JSON 은 행당 약 6.2 KB(11-30 action 없는 recomputed 100 행 624,625 B · 최신 recomputed 100 행 631,384 B) —
  a207 압축이 없었다면 531 행 × 약 6.2 KB ≈ 3.3 MB 가 더 쌓였을 것(**추정**, 평균 행 크기를 곱한 값). 미국 세션 몫은 재지 않음.

### a207 이월 관측 (→ `docs/ROADMAP.md` 「a207 이월」 갱신)

- **압축 행**: 11-30 KST 압축 행 531 = LADDER_PARTIAL 528(08:15:52~08:43:14, 두 포지션) + STOP_LOSS_LADDER 3(08:18:54 · 09:05:21 · 09:05:46, 세 포지션).
  **a207 design D2 전체 술어 재현으로 531/531 일치** — 압축 행마다 같은 포지션의 직전 무장 행(`proposed_intent_id` 있음 · 훅 아님)이 있고, 그 intent 의
  거절 · 취소 훅이 압축 행보다 앞에 있으며, 그 행이 decision_id 를 갖고 `lifecycle_generation` · `action` · `level_after` 가 압축 행과 같음
  (`a205_measure.py growth` 의 `matching_a207_D2_key`). 같은 조건 연속 구간에만 생겼음.
- 사유(행이 낸 PLACE = 자기 `proposed_intent_id` 의 마지막 시도 사유): LADDER_PARTIAL 압축 행 528 은 `opposite_pending_order_exists`,
  STOP_LOSS_LADDER 압축 행 3 은 `broker_accepted`(수용된 재시도도 압축되는 design 의 예상 경우). 그 STOP_LOSS 3 행이 반복한 직전 무장 행의 거절 사유는
  `opposite_pending_order_exists` 2 · `dispatch_rejected_by_broker` 1.
- **해소 알림 — 로그 이벤트 3건 관측(건수 · 시각만)**: `~/.config/tossctl/engine.log`(config 프로필 폴더, `docs/architecture.md:203` 의 `engine.log` —
  `docs/operations.md` 에는 경로 언급 0)에서 `"msg":"exit.proposal_unblocked"` 줄 3(그 문자열을 담은 줄 전체도 3, 로그 첫 JSON 시각
  2026-10-13T17:27:11Z 이후 전 기간). 시각 2026-11-29T23:18:54Z · 2026-11-30T00:05:21Z · 00:05:47Z = KST 08:18:54 · 09:05:21 · 09:05:47 —
  STOP_LOSS_LADDER `broker_accepted` 압축 행 셋과 1초 안에서 짝지어짐(`analysis/a205_unblock_log.out.txt`, 원문 출력 0).
- **남는 미측정 둘**:
  - (가) relay 원격 전달 — `RecordOnly.Notify`(`internal/obs/record_only.go:45`)는 `n.logEvent(withoutFields(e), severity)`(:51) 뒤 일반 등급이면
    `r.Relay.Offer(e)`(:57)로 유계 버퍼에 넣고 반환함. exit 경로가 이 입구를 씀(`internal/app/engine/exitwiring.go:333`). 로그 줄은 전송 앞에서 찍히므로
    원격 전달을 증명하지 않음.
  - (나) 포지션별 「해소당 한 번」 매핑 — 사건의 `Fields`(`position_id` 등, `internal/app/engine/a207_unblock_notice.go:65-67`)는 로그 줄에서
    `withoutFields`(`internal/obs/record_only.go:106-109`)가 지우고, `logEvent`(`internal/obs/notifier.go:161-177`)는 `Key`(:60 의 포지션 · intent)를 쓰지 않음 —
    로그로는 세 줄이 서로 다른 해소인지 잴 수 없음(시각 짝짓기는 근거가 아니라 정황).
- 이 수치들은 리뷰 r1 의 「STOP_LOSS_LADDER 가 `opposite_pending_order_exists` 거절 뒤 `broker_accepted` 3회」와 한 곳이 다름 — 반복한 거절 사유는 2 · 1 로 갈림(위).

### Manager · 리뷰 수치와 다른 점

- `exit_events` 일별 행의 날짜 표지: Manager 「11-24 244 · 11-25 79 · 11-26 239」는 KST 로 세면 11-25 244 · 11-26 79 · 11-27 239(KST 11-24 는 5 행).
- 압축 LADDER_PARTIAL 첫 행은 08:15:52 — 08:15:50 은 같은 에피소드의 첫 비압축 LADDER_PARTIAL 행(에피소드 시작).
- STOP_LOSS_LADDER 압축 행이 반복한 거절 사유(위). 그 밖의 수치(535 · 528 · 3 · 1,204 · db · WAL · page 수 · 624,625 B · 로그 3건 · 시각)는 같음.

### 측정 방법 · 한계 · not-applicable

- 하네스는 저널 경로를 `pathlib.Path(...).resolve().as_uri()` 로 퍼센트 인코딩한 뒤 `?mode=ro` 를 붙여 엶 — 경로 속 `?` `#` 이 질의 인자가 되지 않음(r1 수리).
  자체 점검 `a205_measure_uri_check.py`(임시 scratch DB, 운영 저널 아님): `TOSSOS_JOURNAL=…/x.db?mode=rw&x=` 에서 옛 조립은 쓰기 성공(양성 대조군),
  고친 `connect()` 는 `unable to open database file`, 정상 경로에서도 `attempt to write a readonly database` — rc 0(`analysis/a205_measure.uri-check.out.txt`).
- 출력은 건수 · 바이트 · 시각 · 사유 코드 · 분포만(행 키 · id · 종목 · 가격 출력 0). engine.log 는 `grep -c` 와 `"time"` 필드만 읽음.
  cadence 는 운영 중인 저널을 직접 폴링하므로 재현 시각의 포지션 수 · 막힘 여부에 따라 값이 달라짐. growth · wal 은 실행 순간의 스냅숏.
- **not-applicable**: 이 단계는 생산 · 시험 Go diff 0(문서 · Python 측정 스크립트만, 기존 함수 편집 0)이라 Function Logic Map · 변이 원장 · 다중 적대 리뷰는
  not-applicable(경량 적대 리뷰 r1 은 받음 — blocker 0 · should-fix 4 · nit 5, 전부 이 절에 반영).
- 남은 것: 4.3 `make gate CHANGE=a205-exit-observation-2s` → archive(2단계 — 사용자 명시 요청 시), 미국 세션 몫 저널 성장(관찰),
  a207 해소 알림 (가) · (나)(ROADMAP).
