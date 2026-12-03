# Branch Test Map: `TestPositionManagementOffersReleaseOnlyForExternalAdoption`

- Source: `internal/console/position_policy_test.go` (303-337) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 6.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 313:3` | `if strings.Contains(page, "자동관리 해제") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B2 | `if at 316:3` | `if strings.Contains(page, 'name="action_token"') {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B3 | `range at 319:3` | `for _, want := range []string{"개시 때 정한 정책으로 끝까지 관리됨", string(positionpolicy.ProvenanceEngineEntry), string(positionpolicy.EligibilityExitOnly)} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B4 | `if at 320:4` | `if !strings.Contains(page, want) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B5 | `range at 331:3` | `for _, want := range []string{"자동관리 해제", string(positionpolicy.ProvenanceExternalAdoption), string(positionpolicy.EligibilityExternalLifecycle)} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B6 | `if at 332:4` | `if !strings.Contains(page, want) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
