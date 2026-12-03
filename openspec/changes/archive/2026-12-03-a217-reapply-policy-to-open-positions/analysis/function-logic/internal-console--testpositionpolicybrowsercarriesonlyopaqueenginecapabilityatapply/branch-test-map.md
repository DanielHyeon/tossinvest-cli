# Branch Test Map: `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply`

- Source: `internal/console/position_policy_test.go` (339-362) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 4.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 348:2` | `if !strings.Contains(preview, 'name="capability" value="opaque-engine-capability"') {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B2 | `if at 351:2` | `if strings.Contains(preview, "3초") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B3 | `range at 354:2` | `for _, forbidden := range []string{` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B4 | `if at 358:3` | `if strings.Contains(preview, forbidden) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
