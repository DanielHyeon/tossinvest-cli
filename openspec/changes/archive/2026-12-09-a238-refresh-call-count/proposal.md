# a238 — filldetect 실 SSE 시험이 가짜 refresh 의 실제 호출 수와 토픽별 횟수를 단언한다

## Why

a237(2026-12-08 아카이브)의 외부 리뷰 **E1**(P2)이 후속 후보로 남았다(원문 `openspec/changes/archive/2026-12-08-a237-filldetect-live-sse-asserts-exact-events/review.md` 표 E1 줄):
「`work` 가 `Refresh` 를 두 번 부르고 `Refreshes` 를 한 번만 세면 `Refreshes == 3` 이 그대로 통과 — 가짜 refresh 의 실제 호출 수 · 토픽별 횟수를 단언하지 않음」.

a237 의 시험(`internal/filldetect/a237_live_sse_exact_count_test.go` `TestListenObservesExactlyTheFramesOfALiveSSEStream`)은 생산 계수 `HintStats`(Events 4 · Ignored 1 · Refreshes 3)만 읽는다.
`Refreshes` 는 `Hints.work` 가 `h.Refresh(ctx, topic)` 를 부른 **뒤** 한 번 올리는 수다(AST 산출물 `analysis/ast-evidence/Hints.work.ast.json` — base `d645ccde4`, 분기 여덟 B1 212 행 for · B2 213 행 select · B3~B5 221~223 행 최소 간격 · B6 228 행 ctx · B7 237 행 실패 계수 · B8 242 행 로그; 호출은 232 행, 계수는 236 행).
그래서 호출이 두 번이 되거나 다른 토픽으로 가도 계수는 3 으로 남는다. 가짜 refresh `blockingRefresh`(`hints_test.go` 28~73 행)는 이미 호출 수(`count()`)와 받은 토픽(`seen()`)을 적고 있다 — 단언만 없다.

사용자 결정(2026-12-09 03:38 회신, a233 design D10 88 에 원문): 「후속 시험 전용 change로 승인. 이름 `a238-refresh-call-count`, 생산 코드 0줄 … W3c-A2 병합 직후에 넣고, W3c-C와 파일이 겹치면 C 뒤로」 · 「다음 종결 브리프에는 외부 리뷰를 게이트 목록에 넣어라」.

## What Changes

- 실 SSE 스트림(행동 프레임 셋 — 서로 다른 토픽 — 과 무시 프레임 하나)을 끝까지 소비한 뒤, **가짜 refresh 가 불린 횟수가 정확히 3** 이고 **토픽마다 정확히 1번**(`pending-order-refresh` · `share-holdings` · `purchase-price-refresh`)임을 단언하는 시험을 더한다.
- 호출 수를 읽는 시점은 **작업자가 전부 끝난 뒤**여야 한다: `Hints.Run` 은 토픽마다 작업자 하나를 띄우고 `wg.Wait()` 뒤에 돌아온다(AST `analysis/ast-evidence/Hints.Run.ast.json` — B1 169 행 Validate · B2 175 행 range). 스트림이 끝난 뒤 ctx 를 취소하고 `Run` 이 돌아오기를 기다리면, 계수 뒤에 오는 여분의 호출까지 끝난 값이 된다(구현자가 더 나은 동기화 지점을 찾으면 이유를 적고 바꾼다).
- 구현 자리는 **새 파일 · 새 시험 함수**(`internal/filldetect/a238_refresh_call_count_test.go`) — 기존 시험 함수 본문을 고치면 gate ⑤ 가 그 함수의 FLM 번들을 요구한다(`docs/WORKFLOW.md` 「비례 원칙」). `blockingRefresh` · `a237Frames` · `waitFor` 는 같은 패키지(`filldetect_test`)라 불러 쓴다.
- 생산 코드 변경 0(`internal/filldetect/hints.go` · `internal/push/` 는 읽기만). spec delta 없음(`skip_specs: true` — a202 · a229 · a237 선례).

## Acceptance

1. 사본에서 아래 세 변형을 넣으면 a237 의 시험은 통과하고(RED 의 근거 — E1 이 말한 구멍) 새 시험은 시한 초과가 아니라 **수 · 토픽이 다르다는 문구**로 실패한다:
   (가) `work` 가 계수 **앞**에서 `Refresh` 를 한 번 더 부름 · (나) 계수 **뒤**에 한 번 더 부름 · (다) `Refresh` 에 다른 토픽을 넘김(예: 늘 `TopicHoldings`).
   변형마다 `-count=50` 이상 돌려 결정적인지(전부 실패) 수로 적는다. 사본 하네스는 메모리 상한 cgroup 안에서만 돌린다(`docs/WORKFLOW.md` — `systemd-run --user --scope -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue`).
2. 무변이에서 새 시험 `-count=200` · `-race -count=50` 통과(DATA RACE 0), `internal/filldetect` 패키지 전체(무태그 · `tossos_testseams`) 통과. 부하에서 거짓 실패가 나지 않는 이유(넷째 호출이 올 수 없는 이유 · 호출 수를 읽는 시점이 최종인 이유)를 코드 줄로 적는다.
3. `check_analysis.py --change a238-refresh-call-count` rc 0, `openspec validate --strict` 통과, 생산 Go diff 0, 바뀐 파일은 `internal/filldetect/*_test.go`(새 파일 하나)와 이 change 디렉터리 · PM 문서뿐.
4. 종결 게이트 목록: 선택 시험 → gstack 리뷰 → Manager 독립 변이 → **외부 리뷰 1회(Codex, archive 전)** → 완료 게이트 → archive → main 병합(직전에 「새로 시작한 작업 있나」 확인).

## Impact

- 위험 등급: 체결 감지는 High-risk 경로지만 이 change 는 **시험 전용 · 게이트 판정 불변**이다. 변이 원장 · 다중 적대 리뷰는 `not-applicable — 시험 전용, 게이트 판정 불변`(Acceptance 1 의 세 변형이 새 단언의 반증을 겸한다).
- a233(도구 `tools/a233-lane-paper-compare/`)과 파일이 겹치지 않는다(W3c-C 도 그 도구 안).
- 남는 것(이 change 범위 밖 — a237 외부 리뷰 E2~E5): 큐 이중 삽입의 시점 의존 · 프레임 순서와 내용 · 재연결 뒤 중복 · 실시간 2초 기한.
