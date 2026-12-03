# Branch Test Map: `PositionPolicyCommandService.issueCapability`

- Source: `internal/app/engine/position_policy_command.go` (224-256) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 6.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 226:2` | `if err := s.ensureInstanceID(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `range at 231:2` | `for _, grant := range s.capabilities {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 232:3` | `if now.Before(grant.expiresAt) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 237:2` | `if len(s.capabilities) >= positionPolicyCapabilityLimit {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 241:2` | `if _, err := rand.Read(raw); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | —(기존 동작 · RED 대상 아님) | — |
| B6 | `if at 246:2` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt \|\| req.LowersProtection() {` | taken: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 4 | FAIL(red.txt): `TestA217LowerCapabilityRequiresConfirmationAndIsNotConsumedWithoutIt` 외 2 | PASS · taken(커버리지) |
