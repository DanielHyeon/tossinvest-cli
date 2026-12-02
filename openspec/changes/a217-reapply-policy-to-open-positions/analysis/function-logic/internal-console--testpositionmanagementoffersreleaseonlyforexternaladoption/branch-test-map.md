# Branch Test Map: `TestPositionManagementOffersReleaseOnlyForExternalAdoption`

- Source: `internal/console/position_policy_test.go` (302-332) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 311:3` | `if strings.Contains(page, "자동관리 해제") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B2 | `range at 314:3` | `for _, want := range []string{"균형형", string(positionpolicy.ProvenanceEngineEntry), string(positionpolicy.EligibilityExitOnly)} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B3 | `if at 315:4` | `if !strings.Contains(page, want) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B4 | `range at 326:3` | `for _, want := range []string{"자동관리 해제", string(positionpolicy.ProvenanceExternalAdoption), string(positionpolicy.EligibilityExternalLifecycle)} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B5 | `if at 327:4` | `if !strings.Contains(page, want) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
