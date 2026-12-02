# Branch Test Map: `Console.handlePositionPolicyPreview`

- Source: `internal/console/position_policy.go` (361-390) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 362:2` | `if c.opts.PositionPolicies == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` | 해당 없음(편집 전) | — |
| B2 | `if at 367:2` | `if err != nil {` | taken: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 373:2` | `if err != nil {` | taken: `TestPositionPolicyActiveExitConflictIs409` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 377:2` | `if strings.TrimSpace(preview.Capability) == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` | 해당 없음(편집 전) | — |
| B5 | `if at 383:2` | `if danger {` | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
