# Branch Test Map: `writePositionPolicyRPCError`

- Source: `internal/app/engine/position_policy_transport.go` (269-299) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 13.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `switch at 271:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LowerConfirmationHasItsOwnRPCCode` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `case at 272:2` | `case errors.Is(err, positionpolicy.ErrInvalidRequest):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B3 | `case at 274:2` | `case errors.Is(err, positionpolicy.ErrPositionNotFound):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B4 | `case at 276:2` | `case errors.Is(err, positionpolicy.ErrVersionMismatch):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B5 | `case at 278:2` | `case errors.Is(err, positionpolicy.ErrExitConflict):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B6 | `case at 280:2` | `case errors.Is(err, positionpolicy.ErrUnknownState):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B7 | `case at 282:2` | `case errors.Is(err, positionpolicy.ErrIneligible):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B8 | `case at 284:2` | `case errors.Is(err, positionpolicy.ErrCapabilityTooEarly):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B9 | `case at 286:2` | `case errors.Is(err, positionpolicy.ErrCapabilityExpired):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B10 | `case at 288:2` | `case errors.Is(err, positionpolicy.ErrCapabilityStale):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B11 | `case at 290:2` | `case errors.Is(err, positionpolicy.ErrCapabilityInvalid):` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B12 | `case at 292:2` | `case errors.Is(err, positionpolicy.ErrLowerProtectionConfirmationRequired):` | taken: `TestA217LowerConfirmationHasItsOwnRPCCode` | FAIL(red.txt): `TestA217LowerConfirmationHasItsOwnRPCCode` | PASS · taken(커버리지) |
| B13 | `case at 295:2` | `case errors.Is(err, positionpolicy.ErrConfirmationRequired):` | taken: `TestA217LowerConfirmationHasItsOwnRPCCode` | FAIL(red.txt): `TestA217LowerConfirmationHasItsOwnRPCCode` | PASS · taken(커버리지) |
