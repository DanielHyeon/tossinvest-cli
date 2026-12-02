# Function Logic Map: `PositionPolicyCommandService.issueCapability`

- Source: `internal/app/engine/position_policy_command.go` (220-252)
- Qualified: `PositionPolicyCommandService.issueCapability`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` 24f9c5db95e20abd…
- AST evidence: `ast.json` — AST branches 6 · returns 4 · calls 17
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** preview 결과로 1 회용 capability 발급(만료 정리 · 개수 상한 · 난수 · RELEASE/READOPT 는 notBefore +3 초).

**a217 편집(반영 — design 근거).** 3 초 지연 조건에 `req.LowersProtection()` 추가, 저장 요청을 `bindReapplyExpectation(req, preview)`(새 파일)로 — preview 의 exit 진행 값 결속(M3).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req.Action` | enum | prepare 된 요청 | — |

불변식: capability 는 요청 · before · after 를 묶음(브라우저는 범위를 못 바꿈).

## Branches and early returns

Exact AST return positions: 223:3, 234:3, 238:3, 251:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 222:2` | `if err := s.ensureInstanceID(); err != nil {` | 원문 참조(편집 후) | return(L223) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B2 | `range at 227:2` | `for _, grant := range s.capabilities {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B3 | `if at 228:3` | `if now.Before(grant.expiresAt) {` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `if at 233:2` | `if len(s.capabilities) >= positionPolicyCapabilityLimit {` | 원문 참조(편집 후) | return(L234) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B5 | `if at 237:2` | `if _, err := rand.Read(raw); err != nil {` | 원문 참조(편집 후) | return(L238) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B6 | `if at 242:2` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt \|\| req.LowersProtection() {` | 원문 참조(편집 후) | return(L251) | taken: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 3 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `s.ensureInstanceID` | 기계 열거(post-edit) | 원문 L222 참조 | AST L222 |
| `UTC` | 기계 열거(post-edit) | 원문 L225 참조 | AST L225 |
| `s.clk.Now` | 기계 열거(post-edit) | 원문 L225 참조 | AST L225 |
| `now.Before` | 기계 열거(post-edit) | 원문 L228 참조 | AST L228 |
| `append` | 기계 열거(post-edit) | 원문 L229 참조 | AST L229 |
| `len` | 기계 열거(post-edit) | 원문 L233 참조 | AST L233 |
| `errors.New` | 기계 열거(post-edit) | 원문 L234 참조 | AST L234 |
| `make` | 기계 열거(post-edit) | 원문 L236 참조 | AST L236 |
| `rand.Read` | 기계 열거(post-edit) | 원문 L237 참조 | AST L237 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L238 참조 | AST L238 |
| `sha256.Sum256` | 기계 열거(post-edit) | 원문 L240 참조 | AST L240 |
| `req.LowersProtection` | 기계 열거(post-edit) | 원문 L242 참조 | AST L242 |
| `now.Add` | 기계 열거(post-edit) | 원문 L243 참조 | AST L243 |
| `bindReapplyExpectation` | 기계 열거(post-edit) | 원문 L248 참조 | AST L248 |
| `base64.RawURLEncoding.EncodeToString` | 기계 열거(post-edit) | 원문 L251 참조 | AST L251 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B6 조건식.
- High-risk impact: yes(위험 명령 대기).
