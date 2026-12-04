# Function Logic Map: `SelectRecoverySnapshot`

- Source: `internal/exitpolicy/recovery.go` (134-172)
- Qualified: `SelectRecoverySnapshot`
- Revision: `current` — 편집 전 판(Go 소스 = base `8faf9fbd6` 와 같은 바이트), `source_sha256` 292a78a44ead7910…
- AST evidence: `ast.json` — AST branches 10 · returns 11 · calls 9
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 복구 후보 하나를 통째로 고름: 재계산 검증(B1) → 저장 없음이면 재계산(B2) → 저장 검증(B3) → identity 축 불일치 = ErrRecoveryIdentity(B4) → 보호선 · 고점 · 단계 비교 오류(B5~B7) → 같은 단계인데 다음 라인 다름 = ErrRecoveryIdentity(B8) → 세 축 다 ≥ 이면 재계산(B9), 다 ≤ 이면 저장 단조(B10) → 그 외 ErrRecoveryAmbiguous.

**a220 편집 예정(design · edit-surface).** D2: B8(L162) 조건을 `stage == 0 && (NextTarget 다름 || (NextProtection 다름 && saved.RatchetLevel != LevelHalfRisk))` 로 좁힘. D3: 같은 파일 const `RecoverySelectorRevision` 2 → 3(함수 범위 밖) · 주석. 나머지 갈래 무편집. D1 이 단계 비교를 바꾸므로 B8 에 닿는 쌍은 「같은 level · 같은 NextTarget(rung 미활성)」 또는 「같은 rung」 으로 줄어듦.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `saved` | nil 또는 완전한 line | 저널 tx: exit_states.effective_snapshot_json → decodeStoredSnapshot → validate(derivation 포함) / 엔진 a218: ExitState.Snapshot(같은 디코더) | B3 · B4 → 오류 |
| `recomputed` | 완전한 line | 저널 tx: validateJudgementSnapshot(derivation 포함) / 엔진 a218: 평가기 출력 그대로 | B1 → 오류 |
| D2 새로 읽음 `saved.RatchetLevel` | level 다섯 값(래더는 LevelNone) | saved line | — |

불변식: 순수 함수. 축별 최대를 섞은 tuple 을 만들지 않음. 평가기 재실행(derivation) 검증은 이 함수가 아니라 호출자 몫 — edit-surface (a) 표.

## Branches and early returns

Exact AST return positions: 136:3, 139:3, 142:3, 148:3, 152:3, 156:3, 160:3, 163:3, 166:3, 169:3, 171:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 135:2` | `if err := validateRecoverySnapshot(recomputed); err != nil {` | 원문 참조(편집 전) | return(L136) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestAnUnrankedRatchetLevelIsStillRefused` |
| B2 | `if at 138:2` | `if saved == nil {` | 원문 참조(편집 전) | return(L139) | taken: `TestTheFirstRungActivationIsRecordedRatherThanQuarantined`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` 외 12 |
| B3 | `if at 141:2` | `if err := validateRecoverySnapshot(*saved); err != nil {` | 원문 참조(편집 전) | return(L142) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B4 | `if at 144:2` | `if saved.PositionID != recomputed.PositionID \|\| saved.PositionGeneration != recomputed.PositionGeneration \|\|` | 원문 참조(편집 전) | return(L148) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestIdentityDriftIsStillRefusedAcrossRungs` |
| B5 | `if at 151:2` | `if err != nil {` | 원문 참조(편집 전) | return(L152) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B6 | `if at 155:2` | `if err != nil {` | 원문 참조(편집 전) | return(L156) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B7 | `if at 159:2` | `if err != nil {` | 원문 참조(편집 전) | return(L160) | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| B8 | `if at 162:2` | `if stage == 0 && (saved.NextTarget != recomputed.NextTarget \|\| saved.NextProtection != recomputed.NextProtection) {` | 원문 참조(편집 전) | return(L163) | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestEqualStageWithDifferentDerivedLinesIsStillRefused` |
| B9 | `if at 165:2` | `if protection >= 0 && high >= 0 && stage >= 0 {` | 원문 참조(편집 전) | return(L166) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestFirstRungActivationIsAForwardMove` 외 2 |
| B10 | `if at 168:2` | `if protection <= 0 && high <= 0 && stage <= 0 {` | 원문 참조(편집 전) | return(L169) | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 3 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `validateRecoverySnapshot` | 기계 열거(pre-edit) | 원문 L135 참조 | AST L135 |
| `sameRecoveryPolicy` | 기계 열거(pre-edit) | 원문 L145 참조 | AST L145 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L146 참조 | AST L146 |
| `compareRecoveryDecimal` | 기계 열거(pre-edit) | 원문 L150 참조 | AST L150 |
| `compareRecoveryStage` | 기계 열거(pre-edit) | 원문 L158 참조 | AST L158 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L163 참조 | AST L163 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a220 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B8 조건식 한 줄 + 함수 밖 상수 · 주석.
- High-risk impact: yes(손절 판정 경로의 격리 문).
