# Branch Test Map: `Console.handleOptimization`

- Source: `internal/console/optimization.go` (66-127) — 편집 전 판. AST branches 14.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 돌린 원문(`analysis/flm-preedit-tests.txt`).
- a216 의 새 시험(design §4 의 1~9)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 67:2` | GET·HEAD 아님 | 시험 없음 | 해당 없음(편집 전) | — |
| B2 | `if at 74:2` | `category` 질의가 빈 값 | `TestOptimizationDOMHasNoArbitraryInputAndSubmitsOnlyOwnerOptions` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B3 | `if at 81:2` | 알 수 없는 카테고리 | `TestOptimizationUnknownCategoryFallsBackToOverviewWithoutMutation` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B4 | `if at 87:2` | `ExitPolicies` 배선됨 | `TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B5 | `if at 89:3` | `Load` 오류 | 시험 없음(가짜 seam `fakeExitPolicySettings.Load` 는 오류를 못 냄) | 해당 없음(편집 전) | — |
| B6 | `else at 91:10` | `Load` 성공 | `TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B7 | `if at 95:2` | `Optimization` 배선됨 | `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B8 | `if at 97:3` | `Read` 오류 | `TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B9 | `else at 99:10` | `Read` 성공 | `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B10 | `range at 108:2` | 등록 공통 정책 순회(3개) | `TestExitPresetsCompareInOneTable` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B11 | `if at 110:3` | 스냅숏 desired 가 빈 값 | `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies`(가짜 스냅숏 desired 빈 값 — `optimization_lifecycle_test.go:32`). 스냅숏 desired 가 있는 쪽(거짓)을 단언하는 시험 없음 | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B12 | `if at 117:2` | `Protections` 배선됨 | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B13 | `if at 120:3` | `List` 오류 | 시험 없음(가짜 `fakeProtectionCommander.List` 는 늘 성공) | 해당 없음(편집 전) | — |
| B14 | `else at 122:10` | `List` 성공 | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
