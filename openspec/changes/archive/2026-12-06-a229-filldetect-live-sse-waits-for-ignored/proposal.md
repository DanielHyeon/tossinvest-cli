# a229 — filldetect 실 SSE 시험이 4 번째 프레임 관측까지 기다린다

## Why

a227 완료 게이트 r1(2026-12-05, HEAD d8e2ce3b1)이 ⑧ `make test-seams` 에서 a227 과 무관한 시험 하나로 실패했다:

```
--- FAIL: TestListenConsumesALiveSSEStream (0.01s)
    hints_test.go:322: ignored = 0, want 1 (the web-push frame)
```

(원문: `openspec/changes/archive/2026-12-05-a227-gortex-isolated-trial/analysis/gate/gate-r1.log`. 같은 실행에서 `internal/execgw` 371 s — 부하 큼.
단독 `-count=300` 은 실패 0, 같은 코드가 a226 · a227 r2 게이트를 통과.) 부하 때마다 다른 change 의 게이트를 다시 떨어뜨릴 수 있다.

원인(AST 산출물 `analysis/ast-evidence/*.ast.json` 으로 자리를 정하고 그 줄을 읽음, base 56291c86b):

- 시험(`internal/filldetect/hints_test.go` `TestListenConsumesALiveSSEStream`, AST B3 = 321 행)은 `waitFor(… Refreshes >= 3)`(320 행)만 기다린 뒤 곧바로 `Ignored != 1` 을 단언한다.
- `Refreshes++` 는 토픽별 worker 고루틴의 `Hints.work`(236 행, `Run` 이 토픽마다 띄움 — `Run` B2 range · 177 행 go)에서 오른다.
- `Ignored++` 는 SSE 청취 고루틴이 부르는 `Hints.Observe`(`Listen` → `listener.ListenWithRetry(ctx, h.Observe)` 196 행)의 B1(127 행)에서 오른다.
- 서버는 행동 가능한 프레임 셋 뒤에 web-push 프레임을 보낸다. 셋째 프레임의 refresh 가 끝나 `Refreshes` 가 3 이 된 순간, 청취 고루틴이 넷째 프레임을 아직 `Observe` 하지 않았을 수 있다 — 그때 `Ignored` 는 0.

같은 파일의 다른 `waitFor` 여섯 자리(115 · 147 · 158 · 177 · 239 · 270 행)는 기다린 값과 단언 값이 같은 카운터 · 같은 고루틴 결과이거나, 잉여 확인에 sleep 을 둔다 — 이 경합 모양은 320 행 하나다.

## What Changes

- 320 행 대기 조건을 `Refreshes >= 3 && Events >= 4` 로 바꾼다. `Observe` 는 `Events++`(126 행)와 `Ignored++`(128 행)를 **같은 잠금 구간**(125~129 행)에서 올리므로, `Events >= 4` 가 보이면 넷째 프레임의 `Ignored` 판정은 이미 끝나 있다. 단언 `Ignored == 1` 은 그대로 둔다.
  - `Ignored >= 1` 을 기다리지 않는 이유: web-push 가 행동 프레임으로 잘못 분류되는 회귀면 `Ignored` 가 영영 0 이라 2 s 시한 초과(「timed out」)로 죽는다 — `Events >= 4` 를 기다리면 같은 회귀가 원래 문구(「ignored = 0, want 1」)로 즉시 실패한다.
- 생산 코드 diff 0. 시험 함수 하나만 바뀐다.

## Non-goals

- `waitFor` 의 2 s 시한(부하 때 다른 실패 모양이 될 수 있으나 관측된 적 없음), 다른 `waitFor` 자리, `filldetect` 생산 코드.
- 시험을 `-count` · 재시도로 감싸는 것(증상 우회 — 규칙 3).

## Capabilities

없음 — 시험 전용(`skip_specs: true`, a202 선례).

## Impact

- 위험 등급: 시험 전용. `filldetect`(체결 감지)는 High-risk 경로지만 생산 diff 0 이라 행동 불변. 비례 원칙: 변이 원장 · 다중 적대 리뷰 `not-applicable — 시험 전용, 게이트 판정 불변`. 사용자 상시 지시대로 구현 적대 리뷰 1 + gstack 1 + Manager 검증은 한다.
- FLM: 기존 Go 시험 함수 본문을 고치므로 gate ⑤ 가 그 함수의 번들을 요구한다 — `tools/logic-map` scaffold 로 만든다.

## Acceptance

1. RED(결정적): 사본에서 서버의 넷째 프레임 앞에 지연(예 50 ms)을 넣으면 **현재 시험은 반드시 실패**(「ignored = 0, want 1」)하고, 고친 시험은 같은 지연에서 통과한다. 사본 하네스와 결과를 `analysis/` 에 커밋한다.
2. 반증: 사본에서 web-push 프레임을 행동 프레임(예 `pending-order-refresh`)으로 바꾸면 고친 시험이 「ignored = 0, want 1」 로 실패한다(시한 초과가 아님).
3. `go test ./internal/filldetect/ -run TestListenConsumesALiveSSEStream -count=200` · `-race -count=50` · 패키지 전체 `go test ./internal/filldetect/...` 통과(원문은 `analysis/`).
4. `check_analysis.py --change a229-…` rc 0(FLM 번들 완성), `openspec validate --strict` 통과, 생산 Go diff 0(`git diff --name-only <base>.. -- '*.go' ':!*_test.go'` 0 줄).
