# Function Logic Map: `SelectRecoverySnapshot`

- Source: `internal/exitpolicy/recovery.go` (141-184)
- Qualified: `SelectRecoverySnapshot`
- Revision: `current` — 편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강), `source_sha256` 2c534800de584319…
- AST evidence: `ast.json` — AST branches 10 · returns 11 · calls 9
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 복구 후보 하나를 통째로 고름: 재계산 검증(B1) → 저장 없음이면 재계산(B2) → 저장 검증(B3) → identity 축 불일치 = ErrRecoveryIdentity(B4) → 보호선 · 고점 · 단계 비교 오류(B5~B7) → 같은 단계인데 다음 라인 다름 = ErrRecoveryIdentity(B8) → 세 축 다 ≥ 이면 재계산(B9), 다 ≤ 이면 저장 단조(B10) → 그 외 ErrRecoveryAmbiguous.

**a220 편집 결과(3.2).** D2(design r2 P3-3 범위): B8 앞에 `halfRiskBreakEvenOnly := 양쪽 rung 미활성 && saved.RatchetLevel == LevelHalfRisk` 대입을 두고, B8 조건을 `stage == 0 && (NextTarget 다름 || (NextProtection 다름 && !halfRiskBreakEvenOnly))` 로 좁힘. D3: 같은 파일 const `RecoverySelectorRevision` 2 → 3(함수 범위 밖) · 개정 이력 주석. 나머지 갈래 무편집. D1 이 단계 비교를 바꾸므로 B8 에 닿는 쌍은 「같은 level · 같은 다음 목표(HALF_RISK 이상)」 · 「level NONE」 · 「같은 rung」 으로 줄어듦.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `saved` | nil 또는 완전한 line | 저널 tx: exit_states.effective_snapshot_json → decodeStoredSnapshot → validate(derivation 포함) / 엔진 a218: ExitState.Snapshot(같은 디코더) | B3 · B4 → 오류 |
| `recomputed` | 완전한 line | 저널 tx: validateJudgementSnapshot(derivation 포함) / 엔진 a218: 평가기 출력 그대로 | B1 → 오류 |
| D2 새로 읽음 `saved.RatchetLevel` | level 다섯 값(래더는 LevelNone) | saved line | — |

불변식: 순수 함수. 축별 최대를 섞은 tuple 을 만들지 않음. 평가기 재실행(derivation) 검증은 이 함수가 아니라 호출자 몫 — edit-surface (a) 표.

## Branches and early returns

Exact AST return positions: 143:3, 146:3, 149:3, 155:3, 159:3, 163:3, 167:3, 175:3, 178:3, 181:3, 183:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 142:2` | `if err := validateRecoverySnapshot(recomputed); err != nil {` | 원문 참조 | return(L143) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestAnUnrankedRatchetLevelIsStillRefused` 외 1 |
| B2 | `if at 145:2` | `if saved == nil {` | 원문 참조 | return(L146) | taken: `TestTheFirstRungActivationIsRecordedRatherThanQuarantined`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` 외 18 |
| B3 | `if at 148:2` | `if err := validateRecoverySnapshot(*saved); err != nil {` | 원문 참조 | return(L149) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B4 | `if at 151:2` | `if saved.PositionID != recomputed.PositionID \|\| saved.PositionGeneration != recomputed.PositionGeneration \|\|` | 원문 참조 | return(L155) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestIdentityDriftIsStillRefusedAcrossRungs` 외 1 |
| B5 | `if at 158:2` | `if err != nil {` | 원문 참조 | return(L159) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B6 | `if at 162:2` | `if err != nil {` | 원문 참조 | return(L163) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B7 | `if at 166:2` | `if err != nil {` | 원문 참조 | return(L167) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B8 | `if at 173:2` | `if stage == 0 && (saved.NextTarget != recomputed.NextTarget \|\|` | 원문 참조 | return(L175) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestEqualStageWithDifferentDerivedLinesIsStillRefused` 외 5 |
| B9 | `if at 177:2` | `if protection >= 0 && high >= 0 && stage >= 0 {` | 원문 참조 | return(L178) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 11 |
| B10 | `if at 180:2` | `if protection <= 0 && high <= 0 && stage <= 0 {` | 원문 참조 | return(L181) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 5 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `validateRecoverySnapshot` | 기계 열거(post-edit) | 원문 L142 참조 | AST L142 |
| `sameRecoveryPolicy` | 기계 열거(post-edit) | 원문 L152 참조 | AST L152 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L153 참조 | AST L153 |
| `compareRecoveryDecimal` | 기계 열거(post-edit) | 원문 L157 참조 | AST L157 |
| `compareRecoveryStage` | 기계 열거(post-edit) | 원문 L165 참조 | AST L165 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L175 참조 | AST L175 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 dc8b6d551).

## Safety conclusion

- Safe edit boundary: B8 조건식 + 바로 앞 대입 한 줄 + 함수 밖 상수 · 주석.
- High-risk impact: yes(손절 판정 경로의 격리 문).
