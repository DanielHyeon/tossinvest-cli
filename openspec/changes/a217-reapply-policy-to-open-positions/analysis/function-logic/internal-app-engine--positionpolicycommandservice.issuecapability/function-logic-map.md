# Function Logic Map: `PositionPolicyCommandService.issueCapability`

- Source: `internal/app/engine/position_policy_command.go` (219-250)
- Qualified: `PositionPolicyCommandService.issueCapability`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 211e06d12ddddb93…
- AST evidence: `ast.json` — AST branches 6 · returns 4 · calls 15
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** preview 결과로 1 회용 capability 발급(만료 정리 · 개수 상한 · 난수 · RELEASE/READOPT 는 notBefore +3 초).

**a217 편집 예정(design).** D4: 하향 REAPPLY 도 notBefore +3 초(B6).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req.Action` | enum | prepare 된 요청 | — |

불변식: capability 는 요청 · before · after 를 묶음(브라우저는 범위를 못 바꿈).

## Branches and early returns

Exact AST return positions: 222:3, 233:3, 237:3, 249:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 221:2` | `if err := s.ensureInstanceID(); err != nil {` | 원문 참조(편집 전) | return(L222) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B2 | `range at 226:2` | `for _, grant := range s.capabilities {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B3 | `if at 227:3` | `if now.Before(grant.expiresAt) {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `if at 232:2` | `if len(s.capabilities) >= positionPolicyCapabilityLimit {` | 원문 참조(편집 전) | return(L233) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B5 | `if at 236:2` | `if _, err := rand.Read(raw); err != nil {` | 원문 참조(편집 전) | return(L237) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B6 | `if at 241:2` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt {` | 원문 참조(편집 전) | return(L249) | taken: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `s.ensureInstanceID` | 기계 열거(pre-edit) | 원문 L221 참조 | AST L221 |
| `UTC` | 기계 열거(pre-edit) | 원문 L224 참조 | AST L224 |
| `s.clk.Now` | 기계 열거(pre-edit) | 원문 L224 참조 | AST L224 |
| `now.Before` | 기계 열거(pre-edit) | 원문 L227 참조 | AST L227 |
| `append` | 기계 열거(pre-edit) | 원문 L228 참조 | AST L228 |
| `len` | 기계 열거(pre-edit) | 원문 L232 참조 | AST L232 |
| `errors.New` | 기계 열거(pre-edit) | 원문 L233 참조 | AST L233 |
| `make` | 기계 열거(pre-edit) | 원문 L235 참조 | AST L235 |
| `rand.Read` | 기계 열거(pre-edit) | 원문 L236 참조 | AST L236 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L237 참조 | AST L237 |
| `sha256.Sum256` | 기계 열거(pre-edit) | 원문 L239 참조 | AST L239 |
| `now.Add` | 기계 열거(pre-edit) | 원문 L242 참조 | AST L242 |
| `base64.RawURLEncoding.EncodeToString` | 기계 열거(pre-edit) | 원문 L249 참조 | AST L249 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B6 조건식.
- High-risk impact: yes(위험 명령 대기).
