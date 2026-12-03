# Function Logic Map: `Context.Close`

- Source: `internal/app/engine/engine.go` (651-666)
- Qualified: `Context.Close`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리), `source_sha256` ecf95dc35f1b6e64…
- AST evidence: `ast.json` — AST branches 3 · returns 3 · calls 2
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 Context 의 종료: 저널 핸들을 떼어 내고(c.Journal = nil) 닫음.

**a218 편집(반영 — design 근거).** D5: 저널 닫기 전에 전용 핸들을 필드에서 떼어 닫는 갈래 하나(토글 참으로 열렸을 때만). 저널 닫기 갈래 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c` | nil 또는 NewContext 결과 | NewContext | B1 → nil 반환 |

불변식: 여러 번 불러도 안전(필드를 nil 로 비운 뒤 닫음), 저널 닫기 오류만 반환.

## Branches and early returns

Exact AST return positions: 653:3, 663:3, 665:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 652:2` | `if c == nil {` | 원문 참조(편집 후) | return(L653) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B2 | `if at 656:2` | `if marks := c.givebackMarks; marks != nil {` | 원문 참조(편집 후) | — | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` |
| B3 | `if at 662:2` | `if j != nil {` | 원문 참조(편집 후) | return(L663) | taken: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` 외 24 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `marks.Close` | 기계 열거(post-edit) | 원문 L658 참조 | AST L658 |
| `j.Close` | 기계 열거(post-edit) | 원문 L663 참조 | AST L663 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: B1 뒤 · `j := c.Journal` 앞.
- High-risk impact: 간접(종료 순서 — 판정 경로 아님).
