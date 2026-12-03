# Branch Test Map: `Console.writePositionPolicyError`

- Source: `internal/console/position_policy.go` (428-461) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 11.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `switch at 429:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyStaleReturns412AndNeverRetries` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `case at 430:2` | `case errors.Is(err, positionpolicy.ErrVersionMismatch):` | taken: `TestPositionPolicyStaleReturns412AndNeverRetries` | FAIL(red.txt): `TestPositionPolicyStaleReturns412AndNeverRetries` | PASS · taken(커버리지) |
| B3 | `case at 433:2` | `case errors.Is(err, positionpolicy.ErrExitConflict):` | taken: `TestPositionPolicyActiveExitConflictIs409` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B4 | `case at 436:2` | `case errors.Is(err, positionpolicy.ErrIneligible):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B5 | `case at 439:2` | `case errors.Is(err, positionpolicy.ErrCapabilityTooEarly):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B6 | `case at 442:2` | `case errors.Is(err, positionpolicy.ErrCapabilityExpired):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B7 | `case at 445:2` | `case errors.Is(err, positionpolicy.ErrCapabilityStale):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B8 | `case at 448:2` | `case errors.Is(err, positionpolicy.ErrCapabilityInvalid):` | taken: `TestARefusedPolicyChangeKeepsTheCachedReading` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B9 | `case at 451:2` | `case errors.Is(err, positionpolicy.ErrLowerProtectionConfirmationRequired):` | taken: `TestA217UnconfirmedLowerSaysItIsAboutLowering` | FAIL(red.txt): `TestA217UnconfirmedLowerSaysItIsAboutLowering` | PASS · taken(커버리지) |
| B10 | `case at 455:2` | `case errors.Is(err, positionpolicy.ErrConfirmationRequired):` | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B11 | `case at 458:2` | `default:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
