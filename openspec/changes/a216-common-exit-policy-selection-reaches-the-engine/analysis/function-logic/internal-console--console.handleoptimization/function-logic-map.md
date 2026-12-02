# Function Logic Map: `Console.handleOptimization`

- Source: `internal/console/optimization.go` (66-127)
- Qualified: `Console.handleOptimization`
- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` 387f5d445be08e92…)
- AST evidence: `ast.json` — AST branches 14 · returns 1 · calls 31
- Risk scan: `risk-pattern-report.md`

**역할.** `GET /optimization` 화면 조립. 카테고리 파싱 → config 의 공통 정책(`ExitPolicies.Load`) → 최적화 스냅숏(`Optimization.Read`) → 정책 타일 `Selected` 계산(스냅숏 desired 우선, 비면 config) → 보호 상태 목록 → 렌더. 읽기 전용(쓰기 seam 호출 0).

**a216 편집 예정(design).** D4: 타일 `Selected` 를 config 값 한 함수로(B10·B11 인라인 식 제거), D4/D6: 세 값(스냅숏 desired · config · 실행 중 엔진 값 — `PositionPolicies.Runtime`)과 불일치 안내 두 개를 page 에 채움.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `r.Method` | GET · HEAD | HTTP | B1 → 405, 렌더 없음 |
| `category` 질의 | 등록 카테고리 또는 빈 값 | `strategyopt.ParseCategory` | B3 → 개요로 이동 + 경고, 동작 없음 |
| `c.opts.ExitPolicies` | nil 또는 seam | `cmd/tossctl/console.go:432` | nil → config 값 없음(LegacyCurrent 영값) |
| `c.opts.Optimization` | nil 또는 commander | `cmd/tossctl/console.go:433` | nil → 스냅숏 영값, Read 오류 → `LifecycleErr`(B8) |
| `c.opts.Protections` | nil 또는 commander | Options | nil → 보호 절 미배선 |

불변식: (1) 이 함수는 어떤 쓰기 seam 도 부르지 않음(AST calls 에 Save · Apply · Preview 없음). (2) 현재 `Selected` 는 스냅숏 desired 가 비지 않으면 그것이고 config 는 대체값일 뿐 — a216 이 뒤집는 지점(B10·B11).

## Branches and early returns

Exact AST return positions: 71:3

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 67:2` | GET·HEAD 아님 | `Allow` 헤더 | return(71) 405 `읽기 전용 조회다` | 시험 없음 |
| B2 | `if at 74:2` | `category` 질의가 빈 값 | known = true | — | `TestOptimizationDOMHasNoArbitraryInputAndSubmitsOnlyOwnerOptions` |
| B3 | `if at 81:2` | 알 수 없는 카테고리 | `page.Warning` | — | `TestOptimizationUnknownCategoryFallsBackToOverviewWithoutMutation` |
| B4 | `if at 87:2` | `ExitPolicies` 배선됨 | `Load()` 호출(파일 읽기) | — | `TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior` |
| B5 | `if at 89:3` | `Load` 오류 | `LegacyLoadErr` | — | 시험 없음(가짜 seam `fakeExitPolicySettings.Load` 는 오류를 못 냄) |
| B6 | `else at 91:10` | `Load` 성공 | `LegacyCurrent` = config 값 | — | `TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior` |
| B7 | `if at 95:2` | `Optimization` 배선됨 | `Read` 호출 | — | `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies` |
| B8 | `if at 97:3` | `Read` 오류 | `LifecycleErr` | — | `TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed` |
| B9 | `else at 99:10` | `Read` 성공 | Snapshot · Evidence · History · Audit · Fields | — | `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies` |
| B10 | `range at 108:2` | 등록 공통 정책 순회(3개) | `page.Policies` 에 `Selected` 를 붙여 추가 — 선택 식 `Snapshot.Desired["exit.common-policy"]` | — | `TestExitPresetsCompareInOneTable` |
| B11 | `if at 110:3` | 스냅숏 desired 가 빈 값 | 선택 = `LegacyCurrent.CommonPolicy`(config) — a216 D4 가 없애는 대체 갈래 | — | `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies`(가짜 스냅숏 desired 빈 값 — `optimization_lifecycle_test.go:32`). 스냅숏 desired 가 있는 쪽(거짓)을 단언하는 시험 없음 |
| B12 | `if at 117:2` | `Protections` 배선됨 | `ProtectionWired`, `List` 호출 | — | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox` |
| B13 | `if at 120:3` | `List` 오류 | `ProtectionLoadErr` | — | 시험 없음(가짜 `fakeProtectionCommander.List` 는 늘 성공) |
| B14 | `else at 122:10` | `List` 성공 | `page.Protections` | — | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.refuse` | 405 거절 화면 | 반환값 없음 | AST 69 |
| `strategyopt.ParseCategory` | 카테고리 검증 | 모르면 known=false(B3) | AST 73 |
| `c.opts.ExitPolicies.Load`(생산 `consoleExitPolicySettings.Load` → `Service.LoadRawEngineExitPolicy`) | config 의 `engine.exit_policy.common_policy` 원문(trim 없음) | 파일 없음 = 영값 nil, 파싱 실패 = 오류(B5), 재시도 없음 | AST 88 · `cmd/tossctl/exitpolicysettings.go:18-20` · `internal/config/exit_policy_io.go:11-30` |
| `c.opts.Optimization.Read` | 스냅숏 · 레지스트리 | 오류 = `LifecycleErr`(B8), 재시도 없음 | AST 96 |
| `optimizationFieldViews` | 필드 표시(effective 는 늘 descriptor 대체값 — evidence §6) | 오류 없음 | AST 105 |
| `exitpolicy.RegisteredCommonPolicies` | 타일 3개 | 오류 없음 | AST 108 |
| `c.opts.Protections.List` | 브로커 보호 행 | 오류 = `ProtectionLoadErr`(B13) | AST 119 |
| `c.render` | 템플릿 `optimization` | 렌더 오류는 render 가 처리 | AST 126 |

## State mutations and fallbacks

- 상태 변경 없음(읽기 전용). page 지역 값만 채움.
- fallback: config 읽기 오류 → 오류 문구만 표시하고 타일 선택은 스냅숏 또는 빈 값(B5 뒤 B11 의 `LegacyCurrent` 는 영값).

## Safety conclusion

- Safe edit boundary: 정책 타일 선택 식(B10·B11)과 page 의 새 표시 값 채우기만. 카테고리 · 405 · 보호 절 · 렌더 갈래 무변경.
- High-risk impact: yes(공통 익절 정책 선택 표시 — 운영자가 엔진 값으로 오인하는 표시). 주문 · 손절 판정 경로는 닿지 않음.
- 시험 고정 주의: `TestExitPresetsCompareInOneTable` 이 버튼 문구 `현재 desired · 선택됨` 을 템플릿 원문으로 고정, `TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed` 는 Read 실패 시 `<form`·`<button` 0 을 요구(D5 버튼이 그때 나오면 안 됨).
