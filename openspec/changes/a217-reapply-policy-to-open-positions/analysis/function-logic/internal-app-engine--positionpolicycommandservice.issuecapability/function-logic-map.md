# Function Logic Map: `PositionPolicyCommandService.issueCapability`

- Source: `internal/app/engine/position_policy_command.go` (224-256)
- Qualified: `PositionPolicyCommandService.issueCapability`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` b026eb7a47c01bcc…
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

Exact AST return positions: 227:3, 238:3, 242:3, 255:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 226:2` | `if err := s.ensureInstanceID(); err != nil {` | 원문 참조(편집 후) | return(L227) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B2 | `range at 231:2` | `for _, grant := range s.capabilities {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B3 | `if at 232:3` | `if now.Before(grant.expiresAt) {` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `if at 237:2` | `if len(s.capabilities) >= positionPolicyCapabilityLimit {` | 원문 참조(편집 후) | return(L238) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B5 | `if at 241:2` | `if _, err := rand.Read(raw); err != nil {` | 원문 참조(편집 후) | return(L242) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` |
| B6 | `if at 246:2` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt \|\| req.LowersProtection() {` | 원문 참조(편집 후) | return(L255) | taken: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 4 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `s.ensureInstanceID` | 기계 열거(post-edit) | 원문 L226 참조 | AST L226 |
| `UTC` | 기계 열거(post-edit) | 원문 L229 참조 | AST L229 |
| `s.clk.Now` | 기계 열거(post-edit) | 원문 L229 참조 | AST L229 |
| `now.Before` | 기계 열거(post-edit) | 원문 L232 참조 | AST L232 |
| `append` | 기계 열거(post-edit) | 원문 L233 참조 | AST L233 |
| `len` | 기계 열거(post-edit) | 원문 L237 참조 | AST L237 |
| `errors.New` | 기계 열거(post-edit) | 원문 L238 참조 | AST L238 |
| `make` | 기계 열거(post-edit) | 원문 L240 참조 | AST L240 |
| `rand.Read` | 기계 열거(post-edit) | 원문 L241 참조 | AST L241 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L242 참조 | AST L242 |
| `sha256.Sum256` | 기계 열거(post-edit) | 원문 L244 참조 | AST L244 |
| `req.LowersProtection` | 기계 열거(post-edit) | 원문 L246 참조 | AST L246 |
| `now.Add` | 기계 열거(post-edit) | 원문 L247 참조 | AST L247 |
| `bindReapplyExpectation` | 기계 열거(post-edit) | 원문 L252 참조 | AST L252 |
| `base64.RawURLEncoding.EncodeToString` | 기계 열거(post-edit) | 원문 L255 참조 | AST L255 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B6 조건식.
- High-risk impact: yes(위험 명령 대기).
