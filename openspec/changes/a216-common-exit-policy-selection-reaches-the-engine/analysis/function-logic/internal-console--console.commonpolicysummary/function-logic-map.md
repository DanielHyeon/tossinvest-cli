# Function Logic Map: `Console.commonPolicySummary`

- Source: `internal/console/settings_tabs.go` (231-255)
- Qualified: `Console.commonPolicySummary`
- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` 01d5b99fb447ca53…)
- AST evidence: `ast.json` — AST branches 7 · returns 5 · calls 6
- Risk scan: `risk-pattern-report.md`

**역할.** 설정 「전략」 탭 진입점(`strategyEntries`, settings_tabs.go:215)의 최적화 요약 한 줄. 스냅숏 desired 와 config 를 읽어 `selectedCommonPolicy` 로 고른 값을 문장으로.

**a216 편집 예정(design).** D4: 화면 타일과 **같은 한 함수**로 config 값을 현재 선택으로 — 스냅숏 읽기(B2~B4)와 「둘 다 nil」 조건(B1)의 의미가 바뀜.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.opts.ExitPolicies` · `c.opts.Optimization` | nil 또는 seam | Options | 둘 다 nil → B1 「미배선」 |
| 스냅숏 desired | 키 `exit.common-policy` | `Optimization.Read` | 읽기 실패 → B4 「읽지 못함」 |
| config 값 | 등록 ID 또는 빈 값 | `ExitPolicies.Load` | 읽기 실패 → B6 「읽지 못함」 |

불변식(현재): 요약의 선택 = `selectedCommonPolicy(desired, legacy)` = 스냅숏 desired 우선. 주석(settings_tabs.go:229-230 · 257-258)은 화면과 같은 식이라고 적지만 화면(`handleOptimization` B10·B11)은 이 함수를 부르지 않고 식을 복사함(evidence §6).

## Branches and early returns

Exact AST return positions: 233:3, 240:4, 247:4, 252:3, 254:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 232:2` | 두 seam 다 nil | — | return(233) 「미배선 — …」 | `TestTheEntryPointsCarryTheTargetsCurrentLine`(fullSettingsHarness 는 두 seam 미배선 — 요약이 빈 값이 아님만 단언) |
| B2 | `if at 236:2` | `Optimization` 배선됨 | `Read` 호출 | — | 시험 없음 |
| B3 | `if at 237:3` | `Read` 성공 | desired = 스냅숏 desired | — | 시험 없음 |
| B4 | `else at 239:10` | `Read` 실패 | — | return(240) 「읽지 못함 — …」 | 시험 없음 |
| B5 | `if at 244:2` | `ExitPolicies` 배선됨 | `Load` 호출 | — | 시험 없음 |
| B6 | `if at 246:3` | `Load` 실패 | — | return(247) 「읽지 못함 — …」 | 시험 없음 |
| B7 | `if at 251:2` | 선택 값 있음 | — | return(252) 「공통 익절 정책 <ID>」(없으면 254 「미지정」) | 시험 없음 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.opts.Optimization.Read` | 스냅숏 desired | 오류 = 문구 반환(B4) | AST 237 |
| `c.opts.ExitPolicies.Load` | config 값 | 오류 = 문구 반환(B6) | AST 245 |
| `selectedCommonPolicy` | 선택 식 | 오류 없음 | AST 251 |

## State mutations and fallbacks

- 상태 변경 없음.
- fallback: 스냅숏 desired 가 비면 config(선택 식 안).

## Safety conclusion

- Safe edit boundary: 선택 값의 출처만(config). 문구 · 미배선 · 읽기 실패 문구 형태는 유지 권장.
- High-risk impact: 표시 전용(설정 탭 요약). 쓰기 · 엔진 경로 없음. 이 문구를 단언하는 시험 0(rg `공통 익절 정책` · `commonPolicySummary`).
