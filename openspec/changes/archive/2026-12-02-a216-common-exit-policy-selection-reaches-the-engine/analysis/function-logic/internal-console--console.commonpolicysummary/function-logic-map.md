# Function Logic Map: `Console.commonPolicySummary`

- Source: `internal/console/settings_tabs.go` (230-242)
- Qualified: `Console.commonPolicySummary`
- Revision: `current`(편집 뒤 판, `source_sha256` 0fde260633a56d4a…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 4 · returns 4 · calls 2
- Risk scan: `risk-pattern-report.md`

**역할.** 설정 「전략」 탭 진입점의 최적화 요약 한 줄 — 화면 타일과 같은 한 함수(`selectedCommonPolicy`)로 config 값.

**a216 편집.** 편집함(D3): 이력 desired 읽기를 지우고 config(`loadConfigCommonPolicy`)만 — 모르면 「알 수 없음 — 사유」, 거부면 거부 문구.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.opts.ExitPolicies` | nil 또는 seam | Options | nil · 오류 → 「알 수 없음 — 사유」 |

불변식: 요약의 선택 = 타일의 선택(같은 함수).

## Branches and early returns

Exact AST return positions: 234:3, 236:3, 239:3, 241:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `switch at 232:2` | 값 상태 분기 | — | — | `TestA216UnknownAndRejectedValuesNeverDriveANotice` · `TestTheEntryPointsCarryTheTargetsCurrentLine` |
| B2 | `case at 233:2` | config 모름 | — | return(234) 「알 수 없음 — …」 | `TestA216UnknownAndRejectedValuesNeverDriveANotice` · `TestTheEntryPointsCarryTheTargetsCurrentLine` |
| B3 | `case at 235:2` | config 거부 | — | return(236) 거부 문구 | `TestA216UnknownAndRejectedValuesNeverDriveANotice` |
| B4 | `if at 238:2` | 선택 있음 | — | return(239) 「공통 익절 정책 <ID>」(없으면 241 미지정) | `TestA216TilesSelectTheConfigAndDisableTheHistoryChoice` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `loadConfigCommonPolicy` | config 읽기 · trim | 모름 = 사유 | AST 231 |
| `selectedCommonPolicy` | 선택 한 함수 | — | AST 238 |

## State mutations and fallbacks

- 상태 변경 없음.

## Safety conclusion

- 표시 전용.
