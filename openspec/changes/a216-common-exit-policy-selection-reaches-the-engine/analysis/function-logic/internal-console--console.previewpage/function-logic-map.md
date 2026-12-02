# Function Logic Map: `Console.previewPage`

- Source: `internal/console/optimization_view.go` (148-157)
- Qualified: `Console.previewPage`
- Revision: `current`(편집 전 판 — HEAD `7b95cf4e4` 워킹트리 = base `4552d55d9` 와 같은 Go 바이트, `source_sha256` 1f54437e13fb7b62…)
- AST evidence: `ast.json` — AST branches 1 · returns 1 · calls 5
- Risk scan: `risk-pattern-report.md`

**역할.** preview 결과를 preview 화면 page 로: 남은 대기 초 · 대기 여부 · notBefore(ms).

**a216 편집 예정(design).** D4: preview 화면에 실제 before(config 의 공통 정책)와 floor-only 유효/무시 한 줄을 넣음 — page 필드를 채우는 자리(이 함수 또는 호출자 `renderOptimizationPreview`).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `preview` | store preview 결과 | `Optimization.Preview` · `PreviewRollback` | — |
| `c.now()` | 콘솔 시계 | Options.Now | — |

불변식: 대기 표시는 risk 후보이고 notBefore 가 남았을 때만. 확인은 체크박스 · 대기뿐(확인 문구 입력 없음).

## Branches and early returns

Exact AST return positions: 155:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 152:2` | 대기 중(risk · 남은 시간 > 0) | waitSecs = 올림 초 | return(155) page | `TestActualApplyCASConflictRendersInputFreeRecoveryWithoutRetry` · `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.chromeOnRequest` | 공통 chrome | — | AST 154 |
| `preview.NotBefore.UnixMilli` | 스크립트 기준 시각 | — | AST 155 |

## State mutations and fallbacks

- 상태 변경 없음.

## Safety conclusion

- Safe edit boundary: page 에 읽기 전용 값 추가. 스크립트(`optimizationPreviewScript`)를 바꾸면 CSP 해시 핀(`optimization_review_block_test.go:139`)이 따라 바뀌어야 함 — 바꾸지 말 것.
- High-risk impact: 표시(사람의 before/after 확인 근거).
