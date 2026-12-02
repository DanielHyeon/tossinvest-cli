# Function Logic Map: `TestExitPresetsCompareInOneTable`

- Source: `internal/console/a175_optimization_runtime_matrix_test.go` (148-205)
- Qualified: `TestExitPresetsCompareInOneTable`
- Revision: `current`(편집 전 판 — HEAD `7b95cf4e4` 워킹트리 = base `4552d55d9` 와 같은 Go 바이트, `source_sha256` d22d52ad2b73b1c3…)
- AST evidence: `ast.json` — AST branches 12 · returns 0 · calls 42
- Risk scan: `risk-pattern-report.md`

**역할.** a175 정책 비교 표의 구조 핀: 표 1개 · 열 수 · 폼 수 == 정책 수 · 폼마다 hidden 다섯 · 템플릿 원문 조각 7개 · runner 999 미노출 · 읽기 전용 하네스의 폼 0.

**a216 편집 예정(design).** 1.4.1 · D3: 버튼 조각 `현재 desired · 선택됨`(L181) → 「현재 선택(config · 다음 기동 값)」, 버튼 `disabled` 조건이 선택 표시(config)와 갈라짐(스냅숏 desired 기준 새 필드) — B7 · B8 이 보는 조각 목록 편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `optimizationTemplates` | 템플릿 원문 상수 | `templates_optimization.go` | 조각 없으면 B8 실패 |
| 하네스 페이지 | Optimization 배선 · ExitPolicies 미배선 | `newDashboardHarness` | — |

불변식: 이 시험은 통과 실행에서 분기 본문(실패 보고)을 실행하지 않음 — 분기는 단언.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 156:2` | 표 수 ≠ 1 | — | `t.Fatalf` | `TestExitPresetsCompareInOneTable` |
| B2 | `if at 159:2` | 열 수 ≠ 정책+1 | — | `t.Errorf` | `TestExitPresetsCompareInOneTable` |
| B3 | `if at 164:2` | 폼 수 ≠ 정책 수 | — | `t.Fatalf` | `TestExitPresetsCompareInOneTable` |
| B4 | `range at 167:2` | 폼 순회 | — | — | `TestExitPresetsCompareInOneTable` |
| B5 | `range at 168:3` | hidden 다섯 순회 | — | — | `TestExitPresetsCompareInOneTable` |
| B6 | `if at 169:4` | hidden 개수 ≠ 1 | — | `t.Errorf` | `TestExitPresetsCompareInOneTable` |
| B7 | `range at 174:2` | 템플릿 조각 순회(7) | — | — | `TestExitPresetsCompareInOneTable` |
| B8 | `if at 183:3` | 조각이 템플릿에 없음 | — | `t.Errorf` — a216 문구 변경이 여기서 걸림 | `TestExitPresetsCompareInOneTable` |
| B9 | `if at 188:2` | 999 노출 | — | `t.Error` | `TestExitPresetsCompareInOneTable` |
| B10 | `if at 191:2` | 「고정 목표 없음」 ≠ 1 | — | `t.Errorf` | `TestExitPresetsCompareInOneTable` |
| B11 | `if at 199:2` | 읽기 전용 하네스의 폼 ≠ 0 | — | `t.Errorf` | `TestExitPresetsCompareInOneTable` |
| B12 | `if at 202:2` | 읽기 전용 라벨 수 ≠ 정책 수 | — | `t.Errorf` | `TestExitPresetsCompareInOneTable` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `h.page` · `a175HTML` · `a175FormsForAction` | 렌더 · 파싱 | — | AST 153-163 |
| `strings.Contains(optimizationTemplates, …)` | 원문 조각 핀 | — | AST 183 |

## State mutations and fallbacks

- 상태 변경 없음(시험).

## Safety conclusion

- Safe edit boundary: 조각 문구(B7 목록)만. 폼 수 · hidden 다섯 단언 유지 — D5 옛 버튼은 r1 에서 없어져 폼 수 불변.
- High-risk impact: 아님(시험) — gate ⑤ 가 시험 함수 본문 편집에도 번들을 요구함.
