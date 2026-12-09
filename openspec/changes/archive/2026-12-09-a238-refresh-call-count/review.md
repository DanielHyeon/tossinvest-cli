# a238 review

## 범위 · 면제 (2026-12-09, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0. Go diff 는 새 파일 `internal/filldetect/a238_refresh_call_count_test.go`(새 함수 `TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic`) 하나뿐이고, `hints_test.go`(`blockingRefresh` · `waitFor`) · `a237_live_sse_exact_count_test.go`(`a237Frames`) · `hints.go` · `listen.go` 는 읽기만 함. gate ⑤ `check_analysis.py` 실측은 `analysis/verify.out.txt`.
- 생산 코드 diff 0(`git diff d645ccde4 --stat -- '*.go' ':!*_test.go'` 빈 출력, `analysis/verify.out.txt`).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변`(비례 원칙). Acceptance 1 의 세 변형(`analysis/red.out.txt`)이 새 단언의 반증을 겸함.

## 구현 선택 — 동기화 지점(왜 읽는 순간의 호출 수가 최종인가)

브리프 제안(스트림 끝 → `Refreshes == 3` 대기 → ctx 취소 → `Run` 반환 대기)을 따르되 앞에 한 단계를 더함. 줄 번호는 base `d645ccde4` 의 `internal/filldetect/hints.go` · `internal/push/listen.go`.

1. **`Listen` 반환을 기다림** — 스트림 끝의 logf(listen.go 123-131)에서 청취 ctx 를 취소하면 백오프 select 가 `ctx.Done()`(134-136)으로 끝나 `ListenWithRetry` 가 돌아옴. `Observe` 의 유일한 호출자가 청취기이고 `parseStream` 은 프레임마다 `Observe` 를 동기 호출하므로, 이 뒤로 새 `Observe` 는 없음. 여기서 전제 단언 `Events == 4 · Coalesced == 0`(리뷰 A1 처분)을 둠.
2. **`h.Stats().Refreshes >= 3` 을 기다림** — `Refreshes++`(236)는 큐에서 꺼낸(216) 뒤 호출(232) 다음에 옴. 3 이면 세 토픽 작업자가 각자 신호를 꺼내 호출 자리를 지났다는 뜻이고, 큐(용량 1, 252-260)에는 남은 신호가 없음 → 다음 단계의 취소가 큐 신호와 `ctx.Done` 사이의 무작위 select(213-217)를 만들지 않음. `refresh.count()` 로 기다리지 않은 이유: (가) 변형에서 작업자 둘만으로 3 에 닿아 셋째 작업자가 취소와 경합 → 실패가 비결정적이 됨.
3. **ctx 취소 → `Run` 반환을 기다림** — `Run` 은 토픽 작업자 전부의 `wg.Wait()`(182) 뒤에 돌아오므로, 「계수 뒤 한 번 더 부르는」 (나) 변형의 여분 호출까지 끝난 값을 읽음.

넷째 호출이 올 수 없는 이유: `Observe` 가 더는 없고(1), 큐는 비었고(2), `work` 고루틴은 모두 끝남(3). `time.Sleep` 대기 없음(`waitFor` 는 조건 폴링).
한계(시험 주석에도 적음): `work` 자기 고루틴의 **무조건** 호출에만 해당 — 잔여 A2.

## RED 실측 (`analysis/red.out.txt`, 하네스 `analysis/harness/copy_harness.py`)

사본은 `/tmp/claude-1000/a238-red/<변형>-<pid>`(뿌리 · 대상이 git 밖임을 「not a git repository」 문구로만 통과시키는 fail-closed 단언), `go test` 는 `systemd-run --user --scope --quiet -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue` 안에서, `-count=50`. 원본 sha 재확인 True · 사본 제거 True(매 판).

| 변형 | a237 시험 | 새 시험 | 실패 문구 |
|---|---|---|---|
| none(앞) | PASS 50/50 | PASS 50/50 | — |
| (가) extra-before-count | PASS 50/50 | FAIL 50/50 | `refresh calls = 6, want exactly 3 …` 50 |
| (나) extra-after-count | PASS 50/50 | FAIL 50/50 | `refresh calls = 6, want exactly 3 …` 50 |
| (다) wrong-topic(늘 `TopicHoldings`) | PASS 50/50 | FAIL 50/50 | `refresh topics = map[share-holdings:3], want exactly one call each …` 50 |
| none(뒤) | PASS 50/50 | PASS 50/50 | — |

「timed out」 0 · KILLED/INCOMPLETE 0. r1(커밋 `88d67d634` 의 같은 파일, 새 시험 sha `fb230303…`)과 r2(리뷰 처분 뒤, sha `bae2961e…`) 수치 같음. (나)는 결정적으로 잡힘(50/50).

## 4.1 gstack review (2026-12-09, 구현자)

- 범위: `git diff d645ccde4..88d67d634`(fetch 없음 — 외부 전송 금지). 전문가 둘(Testing · Maintainability) + Claude 적대 패스 1. Simplification · Red Team 은 생략 — DIFF_LINES 910 중 코드는 259 줄(나머지는 생성 tracker · 문서 · AST JSON), 비례 원칙의 경량 리뷰. Codex 외부 패스는 4.3(Manager, archive 전)으로 미룸. gate scan `listed=1 eligible=0`(새 시험 파일 추가뿐 — 완화된 게이트 0).
- Testing: NO FINDINGS. Maintainability: NO FINDINGS. 적대 패스: 막는 것 0, Low 6. 적대 패스가 직접 잰 것: 새 시험 `-race -count=30` ok, `red.out.txt` 의 sha 가 커밋된 blob 과 같음, 하네스 격리(뿌리 아래만 · 비지 않은 대상 거절 · 정확한 경로 rmtree).

| # | 지적 | 처분 |
|---|---|---|
| A1 | 시험이 자기 전제(행동 Observe 셋 · 합쳐짐 0)를 단언하지 않음 — 프레임 중복이면 깜빡임(3 · 4)으로 나타남(a237 시험은 결정적으로 잡음). | **수용 · 고침** — `Listen` 반환 직후 `Events == 4 · Coalesced == 0` 전제 단언(문구 `precondition: …`). RED r2 재실행 · 검증 재실행. |
| A2 | ctx 를 보고 건너뛰는 여분 호출(`if ctx.Err()==nil { Refresh }`)이나 WaitGroup 밖 고루틴의 호출은 결정적으로 안 잡힘. | **잔여** — 지금 `hints.go` 에 그런 모양 없음. 시험 주석에 한계를 적음. 4.2 Manager 독립 변이에서 고려 후보. |
| A3 | 하네스가 일부 반복만 끝난 실행(상한 kill · panic)을 KILLED 로 안 셈. | **수용 · 고침** — 두 시험 각각 PASS+FAIL ≠ count 면 `INCOMPLETE (KILLED_OR_PANIC)`. r2 에서 0. |
| A4 | 하네스가 중단되면 사본을 남김(rmtree 가 finally 밖), gocache 정리 없음. | **수용 · 고침** — `try/finally` 로 자기 대상 하나만 제거. gocache(`/tmp/claude-1000/a238-gocache`)는 실행 뒤 정확한 경로로 손으로 지움. |
| A5 | `not_in_git` 이 git 의 영어 문구에 기댐 — 번역된 git 에선 실행 거절. | **잔여(의도)** — fail-closed(거짓 통과 아님), a237 하네스와 같은 설계. |
| A6 | 고정 2 s 기한이 부하 큰 `-race` 전체 실행에서 빠듯할 수 있음. | **잔여** — a237 시험 · `waitFor` 와 같은 예산(a237 외부 리뷰 E5 「실시간 2초 기한」 과 같은 항목), `-race -count=50` 실측 깜빡임 0. |

- 고친 뒤 재리뷰: 두 번째 전체 gstack 패스는 돌리지 않음 — 고친 것은 새 시험의 전제 단언 하나 · 주석 · 하네스 두 곳이고, RED r2 · 검증 재실행(`analysis/verify.out.txt`)으로 대신함. 수렴(converged) 기록은 false · cycles 1.
- 생산 코드 제안 0, 기존 시험 함수 편집 0.

## 4.2 Manager 독립 검증 (2026-12-09, Manager)

대상 `addfd409d`(로컬 = 원격, 작업 트리 깨끗). 하네스 `analysis/harness/manager_mutate.py`(git archive HEAD 사본 `/tmp/claude-1000/a238-mgr/copy-<pid>`, 조상에 `.git` 없음 단언, `go test` 는 `systemd-run --user --scope --quiet -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue` 안, 무변이 대조군 앞뒤), 원문 `analysis/manager-mutation.out.txt` · `analysis/manager-repeat.out.txt`. 잰 순간의 호스트 loadavg 는 28~41(다른 프로젝트의 java 프로세스) — 부하가 걸린 상태의 수치임.

**독립 변이 8**(구현자 세 변형과 겹치지 않는 손짓, 전부 `internal/filldetect/hints.go`) — 대조군 앞뒤 새 시험 · a237 시험 50/50 PASS, 원본 sha 불변, 사본 제거 확인.

| # | 손짓 | 새 시험 | a237 시험 | 실패 문구 |
|---|---|---|---|---|
| g1 | 호출 없이 계수만(`var err error`) | CAUGHT 0/50 | PASS 50/50 | `refresh calls = 0, want exactly 3` |
| g2 | `TopicPurchasePrice` 자리에 `TopicHoldings` 를 넘김(합 3) | CAUGHT 0/50 | PASS 50/50 | `refresh topics = map[pending-order-refresh:1 share-holdings:2]` |
| g3 | `TopicHoldings` 만 여분 호출(합 4) | CAUGHT 0/50 | PASS 50/50 | `refresh calls = 4` |
| g4 | 두 토픽을 서로 바꿔 넘김(pending ↔ holdings) | **SURVIVED 50/50** | PASS 50/50 | — (패키지 전체 `-count=1` 도 rc 0 · 실패 시험 0) |
| g5 | 계수 뒤 `if ctx.Err() == nil { Refresh }`(잔여 A2) | CAUGHT 0/200 | PASS 50/50 | `refresh calls = 6` |
| g6 | 계수 뒤 `go func() { Refresh }()`(WaitGroup 밖, 잔여 A2) | CAUGHT 0/200 | PASS 50/50 | `refresh calls = 6` |
| g7 | `Observe` 가 큐에 두 번 넣음 | CAUGHT 0/200(`= 4` 19 · `= 6` 181) | FAIL 50/50 | `refresh calls = 4` · `= 6` |
| g8 | 호출 앞 여분 호출(오류면 return) | CAUGHT 0/50 | PASS 50/50 | `refresh calls = 6` |

CAUGHT 7 · SURVIVED 1 · KILLED/INCOMPLETE/NOT_APPLIED 0, 「timed out」 0. g1 · g2 · g3 · g5 · g6 · g8 은 a237 시험이 못 보는 자리(a237 PASS 50/50)라 이 change 가 더한 눈임.

- **g5 · g6(잔여 A2)**: 이번 실측은 200/200 이지만 **구조상 결정적이지 않음** — 시험의 `cancel()` · `Run` 반환과 여분 호출이 경합함(g5 는 `Refreshes++` 직후 ctx 를 보므로 시험이 `Refreshes >= 3` 을 보고 취소하기 전에 거의 늘 지나가고, g6 는 `Run` 반환 대기 동안 고루틴이 돎). A2 의 「결정적으로 안 잡힘」 은 그대로 맞고, 「실제로는 200/200 잡힘」 이 더해진 사실임.
- **g4(생존) — 잔여로 둠**: 프레임이 토픽마다 하나씩이라 「어느 작업자가 어느 토픽으로 불렀나」 는 이 시험이 볼 수 없음(횟수 지도는 같음). `internal/filldetect` 의 다른 시험도 못 잡음(`TestTopicsCoalesceIndependently` 는 「세 토픽이 각각 한 번은 나옴」 만 봄, hints_test.go 179-188). 고치지 않는 이유: 생산 소비자 `Detector.Refresh(ctx, _ HintTopic)`(hints.go 287)가 토픽 인자를 **버림** — 지금 생산에서 뒤바뀐 토픽은 관측 가능한 차이가 0 이고, 승인된 범위는 「호출 수 · 토픽별 횟수」(E1)임. 토픽을 실제로 쓰는 소비자가 생기면 그 change 가 「행동 토픽 하나만 든 스트림 → `seen() == [그 토픽]`」 시험을 더해야 함. 새 시험의 실패 문구 「a call went to the wrong topic」 은 횟수 지도가 달라지는 꼴(g2 · 구현자 (다))에만 해당함.

**반복 실행(원본 워크트리, 메모리 상한 안)**: 새 시험 `-count=200` PASS 200 / FAIL 0(rc 0) · `-race -count=50` PASS 50 / FAIL 0 · DATA RACE 0(rc 0) · 패키지 무태그 ok(rc 0) · `-tags tossos_testseams` ok(rc 0) · 생산 Go diff 0 줄. 구현자 `verify.out.txt` r2 와 같은 수치.

판정: 4.2 통과. 병합을 막는 것 0, 잔여 1(g4).

## 4.3 외부 리뷰 1회 — Codex (2026-12-09 07:34 KST, 대상 HEAD `a5597cc8d`, archive 전)

- 실행: `codex exec -s read-only -C <입력 폴더> --skip-git-repo-check --color never "<프롬프트>" </dev/null`(codex-cli 0.165.0), rc 0, 84초. 입력 폴더(git 밖 임시, 실행 뒤 제거)에는 파일 다섯만 둠 — 새 시험 · a237 시험 · `hints.go` · `hints_test.go` · `internal/push/listen.go`. 프롬프트 `analysis/review/codex-external-review-prompt.txt`(결론 없이 다섯 질문), 원문 `analysis/review/codex-external-review-2026-12-09.txt`.
- **한계**: 읽기 전용 샌드박스라 Codex 는 시험을 돌리지 않았다(정적 읽기). 처분은 Manager 가 코드 · 4.2 변이 결과와 대조했고, X2 는 변이 g9 를 더해 직접 쟀다(`analysis/manager-mutation.r2.out.txt` — 대상 `3d7af4488`, g1~g8 판정은 r1 과 같음, 대조군 앞뒤 50/50).

| # | 지적(Codex 등급) | 처분 |
|---|---|---|
| X1 | (Medium) 토픽 **횟수 지도**만 보므로 사건 → 토픽 배선이 뒤바뀌어도 통과 — `Observe` 에서 토픽 맞바꿈, `Refresh` 인자 치환, `parseStream` 에서 타입 맞바꿈, 「purchase-price 를 무시하고 web-push 를 purchase-price 로」 | **잔여** — 4.2 의 g4 와 같은 자리(Codex 가 독립으로 같은 결론). 생산 소비자 `Detector.Refresh(ctx, _ HintTopic)` 가 토픽을 버려 지금은 관측 차이 0, 승인 범위(E1)는 호출 수 · 토픽별 횟수. 토픽을 쓰는 소비자가 생기는 change 가 「행동 프레임 하나짜리 스트림 → 토픽 목록 리터럴」 시험을 더할 것 |
| X2 | (Medium) `Refreshes >= 3` 직후 cancel 이 큐에 남은 여분 작업을 버릴 수 있음 — 예: 작업자가 호출 뒤 · 계수 앞에 자기 큐에 다시 넣음. ctx 조건부 · WaitGroup 밖 호출도 같음 | **잔여(실측 있음)** — g9(작업자 재삽입) CAUGHT 0/200(`refresh calls` 최소 6 · 최대 5921 — 재삽입이 고리를 만들어 cancel 까지 계속 부름), g5 · g6 CAUGHT 0/200. 구조상 비결정이라는 지적은 맞음(시험 주석 87-88 · 잔여 A2 에 이미 적힘). 정지 경계(큐 빔)를 밖에서 볼 수 없어 시험만으로는 결정적으로 못 닫음 — a237 E2 와 같은 한계 |
| X3 | (Low) 로거가 **모든** 로그에 청취를 끊고 `Listen` 의 반환 오류를 버림 — 프레임 넷 뒤 오류로 끝나는 회귀는 통과, 로그 자리가 바뀌면 거짓 실패 · 시한 초과 | **잔여** — a237 E5 와 같은 항목(a237 시험과 같은 종료 신호). 이 시험의 대상은 호출 수이고 EOF 판정은 `internal/push` 시험의 몫 |
| X4 | (Low) 실시간 2초 기한 둘 + `waitFor` 1 ms 폴링 — CPU 기아에서 맞는 생산이 실패할 수 있음 | **잔여** — A6 과 같음. 실측: loadavg 28~41 에서 `-count=200` 200/0 · `-race -count=50` 50/0 |
| X5 | (Low) 실패 경로(69 · 74 행 · `waitFor`)가 고루틴 join 을 건너뜀 — 영구 누수는 없음(defer 취소 · 서버 닫힘 · 버퍼 채널) | 기록만 — a237 과 같은 모양 |
| — | 질문 3(읽는 순간의 값이 최종인가): 「지금 생산에서는 예」 — `Listen` 반환 → `Run` 이 작업자 전부를 기다림 → 호출은 동기 | 지적 없음(구현 선택 1~3 과 같은 논증) |
| — | 질문 5: 자기 가짜를 단언하는 곳 없음. 전제 단언의 문구 「each frame once」 는 합계로는 프레임 신원을 못 보이므로 과장 | 기록만 — 문구만의 문제(판정 불변), 시험을 다시 고쳐 재검증하지 않음 |

- 병합을 막는 것 0. 지적 5 전부 잔여 · 기록. 시험 · 생산 코드 변경 0(하네스에 g9 한 줄 추가만).
- 사람에게 올린 것: 없음(X1 은 생산이 토픽을 쓰게 되는 날의 조건으로 남김).

## 완료 게이트(4.4, 2026-12-09) — PASS(r1, 재실행 없음)

- HEAD `fbdcbfa67adfb7696bf38ba11b0b66a7f36b9747`(종결 준비 커밋, origin/main `d645ccde4` 기준 0 뒤라 병합 없음 — `git fetch origin` 뒤 확인), `make gate CHANGE=a238-refresh-call-count` 를 `systemd-run --user --scope -p MemoryMax=16G -p MemorySwapMax=0 -p OOMPolicy=continue` 아래에서 파이프 없이 로그 파일로 실행(a237 선례).
- 게이트 전: `--record-landing` rc 1(「no landing recorded — no `revision: current` evidence pins a landing for this change」, 고정 번들 0 — 억지로 통과시키지 않음) · `make sdd-sync` rc 0(`.codegraph/` 없어 정본 명령이 `codegraph init .` 을 부름, 3,649 파일 · 62,552 노드 · 211,409 엣지, 「all indexes current」, 로그는 worktree 밖에 쓴 뒤 옮김) · sync 뒤 HEAD 불변 · 작업 트리 깨끗 · `make sdd-infra` rc 0(.sdd/.venv 생성, Python 3.13.13) · `check_index_freshness.py` rc 0.
- 부하 대기 없음(a237 과 다름): 호스트의 다른 프로젝트 부하가 있었으나 브리프대로 시작 · 끝 loadavg 만 기록.
- r1: 2026-12-09 07:40:11 → 08:26:56 KST(약 47분), **`GATE_RC=0`**. loadavg 시작 14.09 / 15.79 / 16.13, 끝 2.94 / 5.23 / 7.16. `signal: killed` 0 · `FAIL` 줄 0. 원문 `analysis/gate/gate-r1.log` · `gate-meta.txt` · `sdd-sync.log` · `sdd-infra.log`.
  ⑦ `ok internal/filldetect 13.862s` · `ok internal/performance 48.336s`, ⑧ `ok internal/filldetect 12.905s` · `ok internal/performance 41.316s`. ⑥ 안 `make sdd-test`: `== ` 머리 줄 13 · unittest 합계 870 · `self-test OK`.
- 단계 결과 줄(원문):
  - ① `OK: openspec/changes/a238-refresh-call-count/tasks.md`
  - ② `OK: 미완료 태스크 0건`
  - ③ `OK: 짝 선언 없음 — 이 change 는 혼자 배포한다`
  - ④ `OK: openspec/changes/a238-refresh-call-count/review.md`
  - ⑤ `[logic-map] … required 0 function(s) — judged at HEAD fbdcbfa67adf` · `evidence complete or diff-proven exempt` · `OK: Function Logic Map`
  - ⑥ `OK: make sdd-check`
  - ⑦ `OK: make test`
  - ⑧ `OK: make test-seams`
  - ⑨ `OK: make test-race`
  - ⑩ `OK: make vet`
  - ⑪ `(가) OK: a238-refresh-call-count strict valid` · `(나) OK: 저장소 전체(strict 없음) 오류 0` · `advisory — 판정 아님: 저장소 전체 strict 5 passed, 48 failed (53 items) — 목록: make validate` · `OK: openspec validate`
  - `GATE PASS: a238-refresh-call-count`
- archive: `openspec archive a238-refresh-call-count --skip-specs -y` rc 0(경고 1 「Why section should not exceed 1000 characters」, non-blocking) → `openspec/changes/archive/2026-12-09-a238-refresh-call-count`, `openspec/specs/` 변경 0. Story `STORY-TOS-a238` 경로를 archive 로, `generate_master_tracker.py --check` rc 0, `openspec validate --all` 52 passed · 0 failed(rc 0), `--all --strict` 4 passed · 48 failed(rc 1, advisory — a237 선례와 같은 수치).
- 하네스 둘(`copy_harness.py` · `manager_mutate.py`)은 `__file__` → `git rev-parse --show-toplevel` 유도라 경로 수정 불필요 — 새 경로에서 재실행은 하지 않음.
- CI 없음(의도된 상태 — 워크플로는 사용자가 끈 상태, 기다리거나 켜지 않음). main 병합은 Manager.

## main 병합 · CI 없음 (2026-12-09 08:5x KST, Manager)

- 병합 전 확인: 사용자에게 「지금 새로 시작한 일이 있나」 를 묻고(「진행하세요」), 병합 자체도 따로 승인받음(「승인」 — 첫 병합 명령이 권한 검사에서 거절돼 다시 물음). origin/main 은 `d645ccde4` 그대로(0 뒤).
- 병합 `2f3d39571`(`--no-ff`, 로컬 = origin/main). base 대비 Go 변경은 `internal/filldetect/a238_refresh_call_count_test.go` 하나(+121), 생산 Go 0.
- 병합된 main 에서 `go test ./internal/filldetect/ -count=1` ok(rc 0, 6.485s). 그 밖의 시험은 병합 뒤 다시 돌리지 않음 — 게이트 r1(HEAD `fbdcbfa67`)이 같은 트리 위 문서 커밋 하나 앞에서 돈 것.
- **CI 없음**: 워크플로는 의도적으로 꺼져 있음. 이 push 의 run 0(`gh run list --commit 2f3d39571` 빈 출력). 로컬 게이트로 닫음.
- 남긴 것(잔여): g4 · X1 — 토픽 배선 맞바꿈은 어느 시험도 못 잡음(생산 `Detector.Refresh` 가 토픽 인자를 버려 지금은 관측 차이 0). 토픽을 실제로 쓰는 소비자를 들이는 change 가 「행동 프레임 하나짜리 스트림 → 토픽 목록 리터럴」 시험을 더할 것. A2 · X2(ctx 조건부 · WaitGroup 밖 · 큐 재삽입 여분 호출)는 실측으로는 잡히나 구조상 비결정.
