# Branch Test Map: `PositionPolicyCommandService.issueCapability`

- Source: `internal/app/engine/position_policy_command.go` (219-250) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 6.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 221:2` | `if err := s.ensureInstanceID(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | 해당 없음(편집 전) | — |
| B2 | `range at 226:2` | `for _, grant := range s.capabilities {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | 해당 없음(편집 전) | — |
| B3 | `if at 227:3` | `if now.Before(grant.expiresAt) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B4 | `if at 232:2` | `if len(s.capabilities) >= positionPolicyCapabilityLimit {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | 해당 없음(편집 전) | — |
| B5 | `if at 236:2` | `if _, err := rand.Read(raw); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime` | 해당 없음(편집 전) | — |
| B6 | `if at 241:2` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt {` | taken: `TestPositionPolicyServiceDerivesReadoptObservationInsideEngine`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
