# a237 review

## 범위 · 면제 (2026-12-08, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0. Go diff 는 새 파일 `internal/filldetect/a237_live_sse_exact_count_test.go`(새 함수 `TestListenObservesExactlyTheFramesOfALiveSSEStream` · 새 패키지 변수 `a237Frames`) 하나뿐이고, `internal/filldetect/hints_test.go` 의 `TestListenConsumesALiveSSEStream` 은 손대지 않음. gate ⑤ `check_analysis.py` 실측 「required 0 function(s)」(`analysis/verify.out.txt` [5]).
- 생산 코드 diff 0(`git diff --stat d4370ab21 -- . ':!*_test.go' ':!openspec' ':!docs'` 빈 출력, `analysis/verify.out.txt` [7]).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변`(비례 원칙). Acceptance 1 의 두 변형(`analysis/red.out.txt`)이 새 단언의 반증을 겸함.

## 구현 선택 — 새 함수 · 스트림 끝 동기화

- 기존 함수 편집 대신 새 파일 · 새 함수: 옛 함수 본문을 고치면 gate ⑤ 가 FLM 번들을 요구함. 옛 시험은 그대로 두어 「고치기 전 시험은 같은 사본에서 통과」(Acceptance 1)를 같은 실행에서 보여 줌.
- 옛 시험처럼 서버가 `<-r.Context().Done()` 에서 막히면 「Events >= 4 대기 직후 단언」 은 중복 프레임이 단언 **뒤에** 도착하는 타이밍을 놓침(dup-frame 변형을 맨 뒤에 둔 이유가 그 타이밍임). 새 시험은 서버가 넷을 보낸 뒤 처리기를 끝내 스트림을 닫고, `push.WithLogger` 로 받는 재연결 직전 logf(`internal/push/listen.go` 123-131 — Listen 반환마다 정확히 한 번)에서 Stats 를 떠 둠. 그 시점에는 `parseStream` 이 모든 프레임의 `Observe` 를 동기 호출로 마친 뒤(listen.go 192 `handler(ev)`, 227 EOF flush)이므로 그 연결이 남긴 최종 수임 — 무조건 sleep 없음.
- 다섯째 프레임이 올 수 없는 이유: 프레임의 출처는 서버 처리기의 고정 목록 넷(`a237_live_sse_exact_count_test.go` 22-27, 45-48)뿐이고, 같은 프레임을 다시 받는 유일한 길은 `ListenWithRetry` 의 재연결(listen.go 133-143, 2 s 백오프 뒤 `continue` → 새 `Listen`)임. 새 시험은 logf 안에서 청취 ctx 를 취소하므로 백오프 select 가 `ctx.Done()`(listen.go 134-136)으로 끝나 재연결이 없음. graceful(`connection-close`) 경로(123-126, 백오프 없이 즉시 재연결)는 서버가 그 프레임을 보내지 않으므로 타지 않음.
- refresh 정확히 3: 행동 프레임 셋은 서로 다른 토픽이고 큐(용량 1, hints.go 252-260)가 비어 있으므로 셋 다 들어감(hints.go 134-135). `Observe` 하나는 큐에 최대 한 번 넣으므로 Events = 4 · Ignored = 1 단언 뒤에는 넷째 refresh 의 길이 없고, `Refreshes >= 3` 대기 뒤 읽은 값이 최종임.

## RED 실측 기록

- r1(버려짐, 출력은 덮어씀): 기대값을 `len(a237Frames)` 로 썼더니 dup-frame 변형이 서버 목록과 기대값을 **같이** 늘려 수 단언이 안 걸림 — 10 중 9 가 `refreshes = 4, want exactly 3` 으로, 1 이 PASS. 기대값을 리터럴 4 로 고침(시험 주석에 이유).
- r2(`analysis/red.out.txt`, 새 시험 sha `1df5d29c…`): [none] 옛 10/10 · 새 10/10 PASS, [dup-frame] · [observe-double] 옛 10/10 PASS · 새 10/10 `events = 5, want exactly 4 — a frame was delivered or counted more than once (or lost)`, 「timed out」 0.

## 4.1 gstack review (2026-12-08, 이어받은 구현자 — 재부팅으로 앞 리뷰 결과가 사라져 다시 1회)

- 범위: `git diff d4370ab21..5ca91372c`(fetch 없음 — 네트워크 금지). 전문가 둘(Testing · Maintainability) + Claude 적대 패스 1. Codex 외부 패스는 네트워크 금지로 생략(외부 coverage 없음). gate scan `listed=1 eligible=0`(새 시험 파일 추가뿐 — 완화된 게이트 0). 시험 파일 편집 0 → 재검증 · RED 재실행 불요.
- 적대 패스가 직접 잰 것: 새 시험 `-race -count=300` · `-count=2000` ok, `red.out.txt` · `verify.out.txt` 의 sha 가 커밋된 시험 · `hints.go` 와 같음, 생산 diff 0. 이어받은 뒤 `-count=20` ok.

| # | 출처 | 지적 | 처분 |
|---|---|---|---|
| R1 | Testing(6/10) · 적대 #2 | `Refreshes == 3` 단언은 RED 로 실패를 본 적이 없음 — 두 변형 모두 86 행 `events` 에서 먼저 멈춤(`red.out.txt` 의 `refreshes = ` 0 줄, 실측). 또 `Observe` 가 큐에 두 번 넣는 회귀는 넷째 refresh 가 읽기 **뒤에** 올 수 있어 확률적으로만 잡힘. 주 단언 `Events == 4` 는 결정적이라 Acceptance 1(중복 전달 → 수 문구 실패)은 충족. | **잔여** — refresh 단언은 추론 근거뿐(반증 미실측)임을 여기 적음. 결정적으로 하려면 Run ctx 취소 · 합류 후 읽기 또는 사본 하네스에 refresh 회계 변형 추가가 필요 — 4.2 Manager 판단. |
| R2 | 적대 #3 | 재연결 뒤 재전송(Last-Event-ID 없음)으로 생기는 중복은 시험이 구조상 못 봄(재연결 전에 취소). | **잔여** — 범위 밖(a229 G1 은 한 연결 안의 중복). 「미커버」로 기록. |
| R3 | 적대 #4 | 동기화 지점이 「logf 는 스트림 끝에서만 불림」 에 기댐 — 생산이 연결 시 logf 를 더하면 시험이 일찍 떠서 `events < 4 (or lost)` 로 실패. | **기각** — 시끄러운 실패(거짓 통과 아님), 시험 주석이 이미 그 전제를 적음(59 행). |
| R4 | Maintainability(4/10) | 주석의 다른 파일 줄 번호(listen.go 123-131 · 134-136, hints.go 134-135)는 HEAD 에서 맞지만 남의 편집에 낡음. | **기각** — 주석이 심볼(`ListenWithRetry` · `parseStream` · 백오프 select)을 같이 적고 있고 base `d4370ab21` 기준임. 고치면 시험 파일 편집 → 재검증 비용. |
| R5 | 적대 #1 | `copy_harness.py` 는 늘 rc 0 으로 끝남(`go test rc=` 를 찍기만 함) — 래퍼가 `$?` 를 보면 변형마다 GREEN 으로 기록됨. | **잔여**(Low) — 지금 판정은 원문 문구로 함. 하네스를 바꾸면 `red.out.txt` 와 판이 갈려 이번엔 손대지 않음. |
| R6 | 적대 #7 | 하네스가 `GOFLAGS` 를 `-trimpath` 로 덮고 `GOPROXY` 를 물려받음 — 모듈 캐시가 차가우면 사본 `go test` 가 내려받기(네트워크)를 할 수 있음. | **잔여**(Low) — 다음 실행 전 `GOPROXY=off` · `-mod=readonly` 권고. |
| R7 | 적대 #5 · #6 | `/tmp/claude-1000` 고정 경로 신뢰(다중 사용자 호스트에서 선점 가능 — 이 호스트는 0700 · 본인 소유), `not_in_git` 의 영어 문구 · `GIT_*` 환경 의존(fail-closed 라 사용성 문제). 실제 저장소에 쓰는 길은 없음(적대 패스 확인). | **잔여**(Low) — 이론적. |

- 하네스가 뿌리(`/tmp/claude-1000/a237-red`) 없이도 도는지: 읽어서 확인 — `ROOT.resolve()` 는 없는 경로도 풀고, `ROOT.mkdir(parents=True, exist_ok=True)` 뒤 `not_in_git` 단언, GOCACHE 는 go 가 만듦. 재실행은 안 함(결과는 `red.out.txt`).
- 새 정책 · 새 가드 · 생산 코드 변경 제안: 없음(R1 의 결정적 방법은 시험 쪽 변경이라 Manager 판단으로 남김).

## 4.2 Manager 독립 검증 (2026-12-08, HEAD `0426a3dd8` — 원격 `git ls-remote` 와 같음)

- 읽은 것: 새 시험 100 줄 전부, `hints.go` 의 `Observe`(121-143) · `work`(207-) · `Stats`, `push/listen.go` 의 `ListenWithRetry`(112-) · `parseStream` 의 `handler(ev)`(192).
- 직접 다시 돌린 것(원본 트리): 새 시험 `-count=200` PASS 200 · FAIL 0, `-race -count=50` PASS 50 · FAIL 0 · DATA RACE 0, `go test ./internal/filldetect/...` 무태그 ok · `-tags tossos_testseams` ok, `go vet` rc 0, `check_analysis.py` rc 0(required 0), `openspec validate --strict` valid, 생산 Go diff 0(`git diff --stat d4370ab21 -- . ':!*_test.go' ':!openspec' ':!docs'` 빈 출력).
- 독립 변이(구현자 하네스와 다른 변이 6 — `analysis/harness/manager_mutate.py`, 사본은 `git archive HEAD` 를 git 밖에 푼 것, 무변이 대조군 앞뒤 GREEN 20/20 · 원본 sha256 불변 · 사본 삭제). 두 판: r1 `analysis/manager-mutation.r1.out.txt`(세션 스크래치에서) · r2 `analysis/manager-mutation.out.txt`(커밋된 하네스를 이 자리에서 실행).

| 변이 | 새 시험 | 옛 시험(`TestListenConsumesALiveSSEStream`) | 실패 문구 |
|---|---|---|---|
| m1 `Events++` → `+= 2` | CAUGHT 20/20 | **통과 20/20** | `events = 8, want exactly 4` |
| m2 `Ignored++` 제거 | CAUGHT 20/20 | 실패 20/20 | `ignored = 0, want 1` |
| m3 `Refreshes++` → `+= 2` | CAUGHT 20/20 | **통과 20/20** | `refreshes = 4` 또는 `6, want exactly 3` |
| m4 `Observe` 가 큐에 두 번 넣음 | r1 199/200 · r2 200/200 | **통과 20/20** | `refreshes = 4 · 5 · 6, want exactly 3` |
| m5 `parseStream` 이 `handler(ev)` 를 두 번 부름 | CAUGHT 20/20 | 실패 20/20 | `events = 8, want exactly 4` |
| m6 무시 프레임을 `Events` 에서 뺌 | CAUGHT 20/20 | 실패 20/20 | `events = 3, want exactly 4` |

- 판정: **통과.** a229 G1 이 짚은 구멍(옛 시험이 행동 프레임 중복을 못 잡음)은 m1 · m3 · m4 에서 옛 시험 통과 · 새 시험 실패로 재현됨. 주 단언 `Events == 4` 는 결정적(m1 · m5 · m6 전부 20/20).
- R1 처분(4.1 이 넘긴 것): **수용 — 시험을 고치지 않음.** `Refreshes == 3` 은 이제 실패를 본 단언임(m3 결정적, m4 400 중 399). m4 의 한 번 통과는 넷째 refresh 가 읽기 뒤에 온 경우로, 4.1 이 말한 타이밍 그대로임. 결정적으로 만들려면 큐가 비었음을 밖에서 알아야 하는데 `queues` 는 비공개라 시험 파일만으로는 안 됨(「생산 코드 0줄」 조건). 그래서 이 단언은 「계수 두 배는 결정적, 큐 이중 삽입은 확률적(실측 399/400)」 으로 기록함.
- 남는 한계: `Refreshes` 는 Hints 자신의 통계라, `work` 가 `Refresh` 를 두 번 부르고 한 번만 세는 회귀는 이 시험이 못 봄(가짜 refresh 의 호출 수는 단언하지 않음) — a229 G1 범위 밖, 미커버로 기록. R2(재연결 뒤 재전송) · R5 ~ R7(구현자 하네스) 도 잔여 그대로.

## 4.3 종결 준비 (2026-12-08, 종결 담당)

- Function Logic Map 표지는 위 「범위 · 면제」 그대로. gate ⑤ `check_analysis.py --change a237-filldetect-live-sse-asserts-exact-events` 재실측 rc 0 「required 0 function(s) — judged at HEAD 8d702b4b5826」 · 「evidence complete or diff-proven exempt」.
- 착지 기록 불가: `--record-landing` rc 1 「no landing recorded — no `revision: current` evidence pins a landing for this change」(고정 번들 0, a236 선례 · `analysis/gate/record-landing.log`).
- origin/main `d4370ab21` 기준 0 뒤(`git fetch` 뒤 재확인) — 병합 불필요.
- 4.3 은 이 준비 커밋에서 체크함(게이트 ② 가 4.3 줄도 미완료로 세므로 — a236 4.1 선례). 게이트 · archive · push 결과는 뒤 커밋에 기록.

## 완료 게이트(4.3, 2026-12-08) — PASS(r1, 재실행 없음)

- HEAD `5c09f5ab564a7bfbd359662f386c2428b0f4bb87`(종결 준비 커밋, origin/main `d4370ab21` 기준 0 뒤라 병합 없음), `make gate CHANGE=a237-filldetect-live-sse-asserts-exact-events`를 `systemd-run --user --scope -p MemoryMax=16G -p MemorySwapMax=0 -p OOMPolicy=continue` 아래에서 실행.
- 게이트 전: `make sdd-sync` rc 0(`.codegraph/` 없어 init, 「all indexes current」, 로그는 worktree 밖에 쓴 뒤 옮김 — a236 의 stale 함정 회피) · sync 뒤 HEAD 불변 · `make sdd-infra` rc 0(.sdd/.venv 생성) · `check_index_freshness.py` rc 0.
- 부하 대기(`analysis/gate/wait.log`): 19:28:29 KST 시작(loadavg 9.14 / 6.19 / 3.44, a233 변이 `mutate.py` 둘) → 20:57:31 KST 조건 충족(`^python3.*mutate\.py` 0 · 1분 2.38), 5,342 s(상한 90분 안).
- r1: 2026-12-08 20:57:39 → 21:43:17 KST(약 46분), **`GATE_RC=0`**. loadavg 시작 2.24 / 5.84 / 6.41, 끝 2.31 / 3.88 / 6.06. `signal: killed` 0. 원문 `analysis/gate/gate-r1.log` · `gate-meta.txt`.
  ⑦ `ok internal/performance 40.461s` · `ok internal/filldetect 12.646s`, ⑧ `ok internal/filldetect 13.138s`. ⑥ 안 `make sdd-test`: `== ` 머리 줄 13 · unittest 합계 870 · `self-test OK`.
- 단계 결과 줄(원문):
  - ① `OK: openspec/changes/a237-filldetect-live-sse-asserts-exact-events/tasks.md`
  - ② `OK: 미완료 태스크 0건`
  - ③ `OK: 짝 선언 없음 — 이 change 는 혼자 배포한다`
  - ④ `OK: openspec/changes/a237-filldetect-live-sse-asserts-exact-events/review.md`
  - ⑤ `[logic-map] … required 0 function(s) — judged at HEAD 5c09f5ab564a` · `evidence complete or diff-proven exempt` · `OK: Function Logic Map`
  - ⑥ `OK: make sdd-check`
  - ⑦ `OK: make test`
  - ⑧ `OK: make test-seams`
  - ⑨ `OK: make test-race`
  - ⑩ `OK: make vet`
  - ⑪ `(가) OK: a237-filldetect-live-sse-asserts-exact-events strict valid` · `(나) OK: 저장소 전체(strict 없음) 오류 0` · `advisory — 판정 아님: 저장소 전체 strict 5 passed, 48 failed (53 items) — 목록: make validate` · `OK: openspec validate`
  - `GATE PASS: a237-filldetect-live-sse-asserts-exact-events`
- CI 없음(의도된 상태 — 워크플로는 사용자가 끈 상태, 기다리거나 켜지 않음).

## 외부 리뷰 1회 — Codex (2026-12-09 02:42 KST, 대상 HEAD `776673507`, main 병합 전)

- **순서 어긋남(Manager 실수 — 그대로 적음)**: 규칙은 「archive · main 병합 전 외부 리뷰 1회」 인데 종결 브리프에 이 단계를 빠뜨려 archive(`776673507`)가 먼저 됐다. 외부 리뷰는 main 병합 전에 했다.
- 실행: `codex exec -s read-only -C <입력 폴더> --skip-git-repo-check --color never "<프롬프트>" </dev/null`(codex-cli 0.165.0), rc 0, 80초. 입력 폴더에는 파일 넷만 둠 — 새 시험 · `hints.go` · `hints_test.go`(옛 시험과 가짜 refresh) · `push/listen.go`. 저장소의 다른 내용은 보내지 않음.
  프롬프트 `analysis/review/codex-external-review-prompt.txt`(결론 없이 「생산이 틀렸는데 통과하는 경로 · 생산이 맞는데 실패하는 경로 · 단언이 결정적인가 · 누수 · 자기 가짜를 단언하는가」 를 물음), 출력 전문 `analysis/review/codex-external-review-2026-12-09.txt`.
- **한계**: 읽기 전용 샌드박스라 Codex 는 시험을 하나도 돌리지 않았다(읽기만). 아래 지적은 Manager 가 코드 · 4.2 의 변이 결과와 대조해 처분함 — 새로 실행해 확인한 것은 없다.

| # | 지적(Codex 등급) | 처분 |
|---|---|---|
| E1 | (P2) `work` 가 `Refresh` 를 두 번 부르고 `Refreshes` 를 한 번만 세면 `Refreshes == 3` 이 그대로 통과 — 가짜 refresh 의 실제 호출 수 · 토픽별 횟수를 단언하지 않음 | **잔여(후속 후보)** — 4.2 「남는 한계」 에 이미 적은 것과 같다. Codex 는 `hints_test.go` 의 기존 기록기로 호출 수를 단언하면 결정적으로 닫힌다고 봄(시험 전용 · 몇 줄). 게이트(`5c09f5ab5`)와 archive 뒤라 이 change 에서는 고치지 않고 후속 시험 전용 change 후보로 사람에게 보고 |
| E2 | (P2) 큐 이중 삽입 · 계수 두 배는 읽는 시점에 따라 통과할 수 있음 | **잔여(실측 있음)** — 4.2 의 m4 399/400 · m3 20/20. 정지 경계(큐 비었음)를 밖에서 볼 수 없어 시험만으로는 결정적으로 못 만듦(R1 처분 그대로) |
| E3 | (P2) 합계만 보므로 프레임 순서 뒤집기 · 한 프레임을 빼고 다른 프레임을 두 번 · 토픽을 다른 refresh 로 보냄 · id/payload 바뀜을 못 봄 | **잔여(범위 밖)** — a229 G1 은 「옛 시험이 중복을 못 잡는다」 였고 이 change 는 개수 단언만 더함. 토픽별 횟수는 E1 후속과 한 묶음, 순서 · 내용은 `push` 패키지 시험의 몫 |
| E4 | (P2) EOF 끝 프레임 flush · 여러 줄 data · 재연결 뒤 중복은 이 픽스처가 안 밟음 | **잔여(범위 밖)** — R2(재연결 뒤 재전송)와 같다 |
| E5 | (P3) 실시간 2초 기한 · 1 ms 폴링, 그리고 「로그가 한 번 찍히면 스트림 끝」 을 완료 신호로 씀(로그 자리가 바뀌면 일찍 끊김) | **잔여** — 느린 스케줄링에서의 거짓 실패는 실측 0(`-count=200` 200/0 · `-race -count=50` 50/0 · 부하 속 완료 게이트 ⑦ ⑨ 통과). 로그를 완료 계약으로 쓰는 것은 옛 시험과 같은 방식 |
| — | 누수: 영구 누수 없음(defer 로 취소 · 서버 닫힘), 다만 고루틴 둘을 join 하지 않음 | 기록만 |
| — | 자기 가짜를 단언하는가: 없음(생산 `Stats` 를 읽음) | 지적 없음 |

- 판정: **병합을 막는 지적 없음.** 다섯 모두 「이 시험이 덮지 않는 것」 이고 「시험이 틀렸다」 · 「생산이 틀렸다」 는 지적은 0. E1 은 싸게 닫을 수 있는 실제 구멍이라 후속 후보로 올린다.

## main 병합 · CI 없음 (2026-12-09 02:5x KST, Manager)

- 병합 전 확인: 사용자 「a237 종결 진행해, 새로 시작한 작업 없어」(2026-12-08). primary checkout 깨끗함 · `main` = `origin/main` = `d4370ab21`(게이트 base 그대로, 그 사이 main 커밋 0).
- 병합: `78222d060`(`--no-ff`, 브랜치 `a8a1a2392`). 병합 diff 의 생산 Go 변경 0(`git diff --name-only HEAD~1 HEAD -- '*.go'` 에서 `_test.go` 아닌 것 0).
- 병합된 main 에서 `go test -count=1 ./internal/filldetect/` ok(8.1 s, 메모리 상한 6G scope 안). 전체 게이트는 병합 뒤 다시 돌리지 않음 — 게이트는 `5c09f5ab5` 에서 PASS 했고 그 뒤 커밋은 archive 이동 · tracker · 문서뿐(Go · Makefile · tools 변경 0), main 은 base 에서 안 움직임.
- push: `origin/main` = `78222d060`(`git ls-remote` 로 확인).
- **CI 없음**: 워크플로 일곱 전부 `disabled_manually`(`gh workflow list --all` 실측 — 의도된 상태). 이 push 의 run 0(main 의 가장 최근 run 은 2026-12-06). 로컬 게이트로 닫음.
- 사람에게 올린 것: 외부 리뷰 E1(가짜 refresh 호출 수 · 토픽별 횟수 단언)을 후속 시험 전용 change 로 할지.
