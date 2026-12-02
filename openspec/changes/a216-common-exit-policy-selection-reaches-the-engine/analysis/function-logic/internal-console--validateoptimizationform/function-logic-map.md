# Function Logic Map: `validateOptimizationForm`

- Source: `internal/console/optimization.go` (247-291)
- Qualified: `validateOptimizationForm`
- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` 387f5d445be08e92…)
- AST evidence: `ast.json` — AST branches 16 · returns 7 · calls 12
- Risk scan: `risk-pattern-report.md`

**역할.** `/optimization/exit-policy` 폼의 모양 검증. `application/x-www-form-urlencoded` 만, `action` 은 0 또는 1개, action 별 필수 필드 집합과 정확히 같은 필드(각 1값)만 허용.

**a216 편집 예정(design).** D5 가 새 `action=sync-config` 를 쓰므로 switch 에 case 를 더해야 함(필수 `csrf` · `action` 만). 지금은 B11 default 가 400 으로 거절 — design · proposal Impact 목록에 없던 편집 대상.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `Content-Type` | `application/x-www-form-urlencoded` | 요청 헤더 | B1 → 오류 |
| `r.PostForm["action"]` | 0 또는 1 값 | 폼 | B2 → 중복 오류, 모르는 값 → B11 |
| 나머지 필드 | action 별 필수 집합과 같고 각 1값 | 폼 | B13 · B14 · B16 → 오류 |

불변식: 허용 필드는 서버가 정한 집합뿐 — 모르는 필드 · 중복 · 누락은 commander 호출 전에 거절(`TestOptimizationRejectsUnexpectedAndDuplicateFields`). 그래서 design §4.6 의 「브라우저가 값 필드를 보내도 무시」 는 이 함수 아래에서는 「400 거절」 이 됨.

## Branches and early returns

Exact AST return positions: 250:3, 254:3, 275:3, 279:4, 282:4, 287:4, 290:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 249:2` | 미디어 타입 파싱 실패 또는 다른 타입 | — | return(250) | `TestOptimizationRejectsMultipartBeforeReadingPollutedValues` |
| B2 | `if at 253:2` | `action` 값 둘 이상 | — | return(254) | 시험 없음(중복 시험은 `base_version` 만 중복) |
| B3 | `if at 257:2` | `action` 값 하나 | action = 그 값 | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |
| B4 | `switch at 261:2` | action 별 필수 집합 선택 | — | — | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B5 | `case at 262:2` | 빈 action(preview) | — | — | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B6 | `range at 263:3` | preview 필수 넷 추가 | required 갱신 | — | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B7 | `case at 266:2` | `apply` | — | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |
| B8 | `range at 267:3` | apply 필수 셋 추가 | required 갱신 | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |
| B9 | `case at 270:2` | `rollback-preview` | — | — | 시험 없음 |
| B10 | `range at 271:3` | rollback 필수 넷 추가 | required 갱신 | — | 시험 없음 |
| B11 | `case at 274:2` | 그 밖의 action | — | return(275) `알 수 없는 action` — D5 전에는 `sync-config` 가 여기로 옴 | 시험 없음(모르는 action 요청 시험 0) |
| B12 | `range at 277:2` | 받은 필드 순회 | — | — | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B13 | `if at 278:3` | 필수가 아닌 필드 | — | return(279) | `TestOptimizationRejectsUnexpectedAndDuplicateFields`(unexpected) |
| B14 | `if at 281:3` | 필드 값이 1개가 아님 | — | return(282) | `TestOptimizationRejectsUnexpectedAndDuplicateFields`(duplicate) |
| B15 | `range at 285:2` | 필수 필드 순회 | — | — | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B16 | `if at 286:3` | 필수 필드 누락 | — | return(287) | `TestOptimizationRejectsUnexpectedAndDuplicateFields`(missing required) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `mime.ParseMediaType` | Content-Type 검증 | 오류 = 거절(B1) | AST 248 |
| `errors.New` · `fmt.Errorf` | 거절 사유 문구 | — | AST 250 · 254 · 275 · 279 · 282 · 287 |

## State mutations and fallbacks

- 상태 변경 없음. 지역 `required` 사전만.
- fallback 없음 — 모든 이상은 오류 반환.

## Safety conclusion

- Safe edit boundary: switch 에 `sync-config` case 하나(필수 `action` · `csrf`). 기존 세 case · 필드 순회 · 거절 문구 무변경.
- High-risk impact: 간접(새 쓰기 갈래의 입구). 필드 화이트리스트 원칙 유지 — sync-config 는 값 필드를 받지 않음.
