# Branch Test Map: `PositionPolicyCommandService.issueCapability`

- Source: `internal/app/engine/position_policy_command.go` (220-252) — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리). AST branches 6.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 222:2` | `if err := s.ensureInstanceID(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `range at 227:2` | `for _, grant := range s.capabilities {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 228:3` | `if now.Before(grant.expiresAt) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 233:2` | `if len(s.capabilities) >= positionPolicyCapabilityLimit {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 237:2` | `if _, err := rand.Read(raw); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B6 | `if at 242:2` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt \|\| req.LowersProtection() {` | taken: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 3 | FAIL(red.txt): `TestA217LowerCapabilityRequiresConfirmationAndIsNotConsumedWithoutIt` 외 1 | PASS · taken(커버리지) |
