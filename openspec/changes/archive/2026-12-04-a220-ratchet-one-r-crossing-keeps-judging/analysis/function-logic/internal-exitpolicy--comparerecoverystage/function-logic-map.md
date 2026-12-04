# Function Logic Map: `compareRecoveryStage`

- Source: `internal/exitpolicy/recovery.go` (296-344)
- Qualified: `compareRecoveryStage`
- Revision: `current` — 편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강), `source_sha256` 2c534800de584319…
- AST evidence: `ast.json` — AST branches 16 · returns 13 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 복구 선택의 단계 축 비교(a 가 b 보다 앞이면 +1): 두 후보 중 하나라도 rung 활성이면 rung 만 비교(B1~B5), 아니면 ratchet level 순위 [None, HalfRisk, Breakeven, PartialLock, ProfitLock](B6 · B7) — 해석 불가 level 은 ErrRecoveryIdentity(B8), 순위 비교(B9~B12).

**a220 편집 결과(3.2).** D1(design r1 P2-1 범위): level 순위 switch 의 default(`return 0, nil`)를 지우고, 같은 순위면 level NONE 은 0(B12 — 래더 · RATCHET 시작 전, 다음 라인 차이는 호출자 B8 이 거부), 아니면 다음 목표를 하위 단계로 비교함(B13~B16: 공백 걷은 문자열 같으면 0, 빈 값 = 마지막 라인 뒤 = 앞, 둘 다 값이면 `compareRecoveryDecimal` — 해석 불가는 오류 그대로 반환 = fail-closed, 호출자가 validateRecoverySnapshot 으로 먼저 막아 도달 불가 · M11). rung 활성 갈래(B1~B5) · level 이 다른 갈래(B10 · B11) · 해석 불가 level(B8) 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `a.ActiveRung` · `b.ActiveRung` | NoRung 또는 0 이상 | ExitLineSnapshot(평가기 출력) | rung 갈래(B1) — 오류 없음 |
| `a.RatchetLevel` · `b.RatchetLevel` | 순위표 다섯 값 | ExitLineSnapshot | B8 → ErrRecoveryIdentity |
| (D1 새로 읽음) `a.NextTarget` · `b.NextTarget` | 양수 decimal 또는 빈 값(마지막 라인 뒤) | nextRatchetLine · nextLadderLine 출력 | decimal 해석 실패 → 오류(호출자 B7) |

불변식: 순수 함수(쓰기 없음). 래더 rung 미활성 쌍은 같은 정책 · 같은 진입가라 NextTarget 이 같아 D1 하위 단계 0(design 불변식). 래칫 level 순위 자체는 무편집(`TestRatchetLevelRankingIsUnchanged`).

## Branches and early returns

Exact AST return positions: 300:4, 302:4, 304:4, 310:5, 313:3, 318:3, 322:3, 324:3, 330:3, 335:3, 338:3, 340:3, 343:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 297:2` | `if a.ActiveRung != NoRung \|\| b.ActiveRung != NoRung {` | 원문 참조 | — | taken: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 4 |
| B2 | `switch at 298:3` | `switch {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` |
| B3 | `case at 299:3` | `case a.ActiveRung < b.ActiveRung:` | 원문 참조 | return(L300) | taken: `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` |
| B4 | `case at 301:3` | `case a.ActiveRung > b.ActiveRung:` | 원문 참조 | return(L302) | taken: `TestFirstRungActivationIsAForwardMove`, `TestCrossedAxesAcrossRungsAreStillRefused` 외 2 |
| B5 | `case at 303:3` | `default:` | 원문 참조 | return(L304) | taken: `TestEqualStageWithDifferentDerivedLinesIsStillRefused`, `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines` |
| B6 | `range at 308:3` | `for i, candidate := range []Level{LevelNone, LevelHalfRisk, LevelBreakeven, LevelPartialLock, LevelProfitLock} {` | 원문 참조 | — | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 15 |
| B7 | `if at 309:4` | `if level == candidate {` | 원문 참조 | return(L310) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 15 |
| B8 | `if at 317:2` | `if !aok \|\| !bok {` | 원문 참조 | return(L318) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B9 | `switch at 320:2` | `switch {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B10 | `case at 321:2` | `case ar < br:` | 원문 참조 | return(L322) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRatchetLevelRankingIsUnchanged` |
| B11 | `case at 323:2` | `case ar > br:` | 원문 참조 | return(L324) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 1 |
| B12 | `if at 329:2` | `if a.RatchetLevel == LevelNone {` | 원문 참조 | return(L330) | taken: `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines`, `TestExitSnapshotPersistsWholeRecoveryCandidates` 외 1 |
| B13 | `switch at 333:2` | `switch {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestA220SameStageForwardTargetIsAForwardMove` |
| B14 | `case at 334:2` | `case at == bt:` | 원문 참조 | return(L335) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine` 외 6 |
| B15 | `case at 336:2` | `case at == "":` | 원문 참조 | return(L338) | taken: `TestA220EmptyNextTargetIsTheLastLine` |
| B16 | `case at 339:2` | `case bt == "":` | 원문 참조 | return(L340) | taken: `TestA220EmptyNextTargetIsTheLastLine` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `rank` | 기계 열거(post-edit) | 원문 L315 참조 | AST L315 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L332 참조 | AST L332 |
| `compareRecoveryDecimal` | 기계 열거(post-edit) | 원문 L343 참조 | AST L343 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 dc8b6d551).

## Safety conclusion

- Safe edit boundary: 같은 level 순위 갈래(옛 default) 뒤의 하위 단계 비교 블록만.
- High-risk impact: yes(복구 선택 → 격리 여부 → 손절 판정 정지 여부).
