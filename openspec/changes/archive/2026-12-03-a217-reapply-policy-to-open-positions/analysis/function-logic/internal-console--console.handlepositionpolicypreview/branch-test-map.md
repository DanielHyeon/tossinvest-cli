# Branch Test Map: `Console.handlePositionPolicyPreview`

- Source: `internal/console/position_policy.go` (365-399) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 6.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 366:2` | `if c.opts.PositionPolicies == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 371:2` | `if err != nil {` | taken: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B3 | `if at 377:2` | `if err != nil {` | taken: `TestPositionPolicyActiveExitConflictIs409` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B4 | `if at 381:2` | `if strings.TrimSpace(preview.Capability) == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 387:2` | `if danger {` | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 1 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B6 | `if at 394:2` | `if payload.Action == positionpolicy.ActionReapply {` | taken: `TestPositionPolicyStaleReturns412AndNeverRetries`, `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply` 외 2 | FAIL(red.txt): `TestPositionPolicyStaleReturns412AndNeverRetries` 외 3 | PASS · taken(커버리지) |
