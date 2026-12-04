# Function Logic Map: `compareRecoveryStage`

- Source: `internal/exitpolicy/recovery.go` (284-316)
- Qualified: `compareRecoveryStage`
- Revision: `current` — 편집 전 판(Go 소스 = base `8faf9fbd6` 와 같은 바이트), `source_sha256` 292a78a44ead7910…
- AST evidence: `ast.json` — AST branches 12 · returns 9 · calls 2
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 복구 선택의 단계 축 비교(a 가 b 보다 앞이면 +1): 두 후보 중 하나라도 rung 활성이면 rung 만 비교(B1~B5), 아니면 ratchet level 순위 [None, HalfRisk, Breakeven, PartialLock, ProfitLock](B6 · B7) — 해석 불가 level 은 ErrRecoveryIdentity(B8), 순위 비교(B9~B12).

**a220 편집 예정(design · edit-surface).** D1: B12(L313 default — 같은 level 순위) 의 `return 0, nil` 을 다음 목표(NextTarget) 하위 단계 비교로 바꿈 — 같으면 0, 빈 값 = 마지막 라인 뒤(가장 앞), 값끼리는 `compareRecoveryDecimal`(양수 decimal 아니면 오류 → 호출자 B7 이 그대로 반환). rung 활성 갈래(B1~B5) · level 이 다른 갈래(B10 · B11) · 해석 불가(B8) 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `a.ActiveRung` · `b.ActiveRung` | NoRung 또는 0 이상 | ExitLineSnapshot(평가기 출력) | rung 갈래(B1) — 오류 없음 |
| `a.RatchetLevel` · `b.RatchetLevel` | 순위표 다섯 값 | ExitLineSnapshot | B8 → ErrRecoveryIdentity |
| (D1 새로 읽음) `a.NextTarget` · `b.NextTarget` | 양수 decimal 또는 빈 값(마지막 라인 뒤) | nextRatchetLine · nextLadderLine 출력 | decimal 해석 실패 → 오류(호출자 B7) |

불변식: 순수 함수(쓰기 없음). 래더 rung 미활성 쌍은 같은 정책 · 같은 진입가라 NextTarget 이 같아 D1 하위 단계 0(design 불변식). 래칫 level 순위 자체는 무편집(`TestRatchetLevelRankingIsUnchanged`).

## Branches and early returns

Exact AST return positions: 288:4, 290:4, 292:4, 298:5, 301:3, 306:3, 310:3, 312:3, 314:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 285:2` | `if a.ActiveRung != NoRung \|\| b.ActiveRung != NoRung {` | 원문 참조(편집 전) | — | taken: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 3 |
| B2 | `switch at 286:3` | `switch {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` |
| B3 | `case at 287:3` | `case a.ActiveRung < b.ActiveRung:` | 원문 참조(편집 전) | return(L288) | taken: `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` |
| B4 | `case at 289:3` | `case a.ActiveRung > b.ActiveRung:` | 원문 참조(편집 전) | return(L290) | taken: `TestFirstRungActivationIsAForwardMove`, `TestCrossedAxesAcrossRungsAreStillRefused` 외 1 |
| B5 | `case at 291:3` | `default:` | 원문 참조(편집 전) | return(L292) | taken: `TestEqualStageWithDifferentDerivedLinesIsStillRefused` |
| B6 | `range at 296:3` | `for i, candidate := range []Level{LevelNone, LevelHalfRisk, LevelBreakeven, LevelPartialLock, LevelProfitLock} {` | 원문 참조(편집 전) | — | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 3 |
| B7 | `if at 297:4` | `if level == candidate {` | 원문 참조(편집 전) | return(L298) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 3 |
| B8 | `if at 305:2` | `if !aok \|\| !bok {` | 원문 참조(편집 전) | return(L306) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B9 | `switch at 308:2` | `switch {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B10 | `case at 309:2` | `case ar < br:` | 원문 참조(편집 전) | return(L310) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRatchetLevelRankingIsUnchanged` |
| B11 | `case at 311:2` | `case ar > br:` | 원문 참조(편집 전) | return(L312) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 1 |
| B12 | `case at 313:2` | `default:` | 원문 참조(편집 전) | return(L314) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestExitSnapshotPersistsWholeRecoveryCandidates` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `rank` | 기계 열거(pre-edit) | 원문 L303 참조 | AST L303 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a220 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B12 한 갈래(같은 level 순위)의 반환식.
- High-risk impact: yes(복구 선택 → 격리 여부 → 손절 판정 정지 여부).
