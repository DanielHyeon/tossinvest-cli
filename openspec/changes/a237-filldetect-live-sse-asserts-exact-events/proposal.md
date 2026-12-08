# a237 — filldetect 실 SSE 시험이 관측한 프레임 수를 정확히 단언한다

## Why

a229(2026-12-06 아카이브) 구현 리뷰의 minor **G1** 이 후속 후보로 남았다(원문 `openspec/changes/archive/2026-12-06-a229-filldetect-live-sse-waits-for-ignored/review.md`):
「`Events >= 4` 대기만 하고 `Events == 4` 단언 없음 — 행동 프레임 중복 전달 회귀를 못 잡음」.

현재 시험(`internal/filldetect/hints_test.go` `TestListenConsumesALiveSSEStream`, AST 산출물 `analysis/ast-evidence/TestListenConsumesALiveSSEStream.ast.json` — base `d4370ab21`, 분기 셋: B1 293 행 if · B2 297 행 range · B3 327 행 if)은
서버가 프레임 넷을 보낸 뒤 `waitFor(… Refreshes >= 3 && Events >= 4)`(325 행)로 기다리고 `Ignored != 1`(B3) 하나만 단언한다. 프레임이 두 번 전달되어 `Events` 가 5 이상이 되어도 통과한다.
서버 처리기는 넷을 보낸 뒤 요청 컨텍스트가 끝날 때까지 막혀 있어(같은 함수 307 행 `<-r.Context().Done()`) 정상 경로에서 다섯째 프레임은 오지 않는다.

사용자 결정(2026-12-08 15:50, a233 design D10 85 에 원문): 「**a229 G1을 그 사이에 진행한다.** 조건 둘: 1. **시험 파일만 건드린다.** 생산 코드 0줄. 생산 코드가 필요해지면 그 자리에서 멈추고 알린다. 2. W3c-A와 같은 파일을 만지게 되면 **A 병합 뒤로 미룬다.**」

## What Changes

- 실 SSE 스트림을 끝까지 소비한 뒤 **관측한 프레임 수가 정확히 4**(행동 프레임 셋의 refresh 는 정확히 3)임을 단언하는 시험을 더한다.
- 구현 자리는 구현자가 정하되 **새 시험 함수 · 새 파일을 먼저 검토**한다(`docs/WORKFLOW.md` 「비례 원칙」 — 기존 함수 본문을 고치면 gate ⑤ 가 그 함수의 FLM 번들을 요구한다). 기존 함수를 고치는 쪽이 낫다고 판단하면 번들을 만들고 이유를 적는다.
- 생산 코드 변경 0(`internal/filldetect/hints.go` 등은 읽기만). spec delta 없음(`skip_specs: true` — a202 · a229 선례).

## Acceptance

1. 사본에서 행동 프레임 하나가 **두 번 전달**되게 만들면(서버가 같은 프레임을 한 번 더 보내는 변형과, `Observe` 가 한 프레임을 두 번 세는 변형 — 둘 다 사본에서만) 새 단언이 시한 초과가 아니라 **수가 다르다는 문구**로 실패한다. 고치기 전 시험은 같은 사본에서 통과한다(RED 의 근거).
2. 무변이에서 새 시험 `-count=200` · `-race -count=50` 통과(DATA RACE 0), `internal/filldetect` 패키지 전체(무태그 · `tossos_testseams`) 통과. 부하에서 거짓 실패가 나지 않는 이유(다섯째 프레임이 올 수 없는 이유)를 코드 줄로 적는다.
3. `check_analysis.py --change a237-filldetect-live-sse-asserts-exact-events` rc 0, `openspec validate --strict` 통과, 생산 Go diff 0, 바뀐 파일은 `internal/filldetect/*_test.go` 와 이 change 디렉터리 · PM 문서뿐.

## Impact

- 위험 등급: 체결 감지는 High-risk 경로지만 이 change 는 **시험 전용 · 게이트 판정 불변**이다. 변이 원장 · 다중 적대 리뷰는 `not-applicable — 시험 전용, 게이트 판정 불변`(Acceptance 1 의 두 변형이 새 단언의 반증을 겸한다).
- a233(도구 `tools/a233-lane-paper-compare/`)과 파일이 겹치지 않는다.
