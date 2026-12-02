# a216 편집 표면 (task 1.3)

- 측정 순간: 2026-12-02, worktree `/home/daniel/tossos-work/a216`, HEAD `50649f47e`(base `4552d55d9` 대비 `.go` 변경 0). 모든 file:line 은 이 HEAD 기준.
- 표기: **확인함** = 소스 · AST · 명령 출력으로 직접 봄. **추정** = 유도했지만 실행 · 실측하지 않음.
- 분기 주장은 `analysis/function-logic/*/ast.json`(tools/logic-map, task 1.4 번들)의 Bn 을 근거로 한다.
- 이 문서는 design 을 고치지 않는다. design 과 어긋나는 점은 §7 에 모아 Manager 결정으로 넘긴다.

---

## 1. 편집할 기존 함수 (gate ⑤ FLM 대상 — 번들은 `analysis/function-logic/`)

| # | 함수 | file:line(HEAD) | 요구하는 design 결정 | AST 분기 | 번들 디렉터리 |
|---|---|---|---|---|---|
| 1 | `Console.handleOptimizationSave` | `internal/console/optimization.go:187-245` | D2(apply 성공 뒤 Save 1회) · D3(실패 안내) · D5(`sync-config` 갈래) | 11 | `internal-console--console.handleoptimizationsave` |
| 2 | `validateOptimizationForm` | `internal/console/optimization.go:247-291` | **D5** — `sync-config` 를 받지 않으면 B11(L274-275) `알 수 없는 action` 400. design · proposal Impact 목록에 **없음**(§7-1) | 16 | `internal-console--validateoptimizationform` |
| 3 | `Console.handleOptimization` | `internal/console/optimization.go:66-127` | D4(타일 `Selected` = config, B10·B11 L108-116 인라인 식 제거) · D4/D6(세 값 · 안내 채우기, `PositionPolicies.Runtime` 읽기) | 14 | `internal-console--console.handleoptimization` |
| 4 | `Console.commonPolicySummary` | `internal/console/settings_tabs.go:231-255` | D4(설정 요약도 같은 한 함수로 config 값) | 7 | `internal-console--console.commonpolicysummary` |
| 5 | `selectedCommonPolicy` | `internal/console/settings_tabs.go:259-264` | D4(선택 우선순위를 config 로 — 시그니처 변경 · 삭제 · 교체 어느 쪽이든 base 증거 필요) | 1 | `internal-console--selectedcommonpolicy` |
| 6 | `PositionPolicyCommandService.Runtime` | `internal/app/engine/position_policy_command.go:121-139` | D6(`s.commonPolicy` 를 반환 struct 에 채움) | 2 | `internal-app-engine--positionpolicycommandservice.runtime` |

조건부(Manager 결정에 따라 — §5 · §7-5): 시험 함수 `TestExitPresetsCompareInOneTable`(`internal/console/a175_optimization_runtime_matrix_test.go:148-205`)을 고치게 되면 그 시험 함수도 gate ⑤ 번들 대상이다(시험 파일 포함 — WORKFLOW 「비례 원칙」). 1.4 에서 번들을 만들지 않았다.

편집하지 않는 것(확인함): `engine.go` `NewContext` · `NewOrderPath`, `engine_assembly.go` `assembleEngine`(a166 census), `cmd/tossctl/exitpolicysettings.go`(seam 그대로 씀), `cmd/tossctl/console.go`(새 Options 필드 불필요 — §4.3), `internal/positionpolicyrpc/runtime.go`(디코더 무편집 — §7-3 참고), `optimization_matrix_view.go` `PresetMatrix`(L30-…, `Selected` 를 `p.Policies` 에서 복사만 함 — 편집 불필요).

## 2. 선언 · 상수 편집 (함수 본문 아님 — FLM 대상 아님)

| 대상 | file:line | 이유 |
|---|---|---|
| `positionpolicy.ManagementRuntime` struct | `internal/positionpolicy/management.go:123-128` | D6 필드(+ §7-3 의 known 표지 여부) |
| `optimizationPage` struct | `internal/console/optimization_view.go:60-80` | 세 값 · 안내 · 다시 쓰기 버튼 표시용 필드 |
| `ExitPolicySettings` 문서 주석 | `internal/console/optimization_view.go:29-31` | 「a050 never calls it」 이 거짓이 됨 — 주석만 |
| `optimizationTemplates` 상수 | `internal/console/templates_optimization.go:3-…`(정책 표 L88-104) | 세 값 · 안내 · 버튼 렌더. 버튼 문구 `현재 desired · 선택됨`(L100) · 머리글 `현재 desired`(L91)는 D4 뒤 의미가 config 값이 됨 |

새 함수는 새 파일에 두는 것을 권고(WORKFLOW 「비례 원칙」 · 기억 「Logic Map은 계획보다 항상 많다」): config 비교 · 저장 · 세 값 조립 · `sync-config` 처리.

## 3. a166 census (`internal/accountbudgetruntime/testdata/a166-wiring/`)

`grep -c -F <file>` 결과(확인함):

| 파일 | shapes.json | sites.json |
|---|---|---|
| `internal/console/optimization.go` | 0 | 0 |
| `internal/console/settings_tabs.go` | 0 | 0 |
| `internal/console/optimization_view.go` | 0 | 0 |
| `internal/console/templates_optimization.go` | 0 | 0 |
| `internal/app/engine/position_policy_command.go` | 0 | 0 |
| `internal/positionpolicy/management.go` | 0 | 0 |
| `cmd/tossctl/exitpolicysettings.go` | 0 | 0 |
| `cmd/tossctl/console.go` | 1(`consoleBroker.resolve`) | 1(`consoleBroker.lock|c.gateOnce.Do`) — a216 무편집 |
| `internal/positionpolicyrpc/runtime.go` | 0 | 1(`RuntimeClient.Runtime|c.http.Do`, class `local-rpc`) — a216 무편집 |

결론: 편집 표면 1~6 은 a166 census 밖이다.

## 4. 그 함수들을 고정하는 구조 · census · 핀 시험 (grep 전수)

### 4.1 「a163 렌더 해시」 — 해당 없음

`rg -i a163 --type go -g '*_test.go'` 는 quote JSON 골든(`internal/official/a163_stocks_quote_json_golden_test.go`, `internal/output/a163_quote_json_golden_test.go`)과
`cmd/tossctl/a163_engine_runtime_source_age_log_test.go`(engineRuntime 구조 핀)뿐이다. 콘솔 최적화 화면의 렌더 해시 핀은 없다(확인함).
콘솔 쪽 sha256 은 셋: preview 화면의 CSP 스크립트 해시(`optimization_review_block_test.go:139` — preview 스크립트를 안 바꾸면 무관),
`exit_lines_trading_views_test.go:47`(exit snapshot digest), `strategy_runtime_multimarket_test.go:221` — 모두 a216 표면 밖.

### 4.2 `static_test.go` capability · 라우트 · 동사 검사

- `TestEveryCapabilityTheConsoleReceivesIsEnumeratedAndDeclaresNothingButReads`(:1166) 의 표:
  `"ExitPolicies": {Methods: Load, Save}`(:1012) — Save 는 이미 선언돼 있어 D2 · D5 가 부르는 것만으로는 표가 안 바뀐다.
  `"PositionPolicies": {Methods: List, Runtime, Preview, Apply}`(:1029-1036) — D6 의 읽기는 기존 `Runtime` 이다.
  `checkCapability`(:1273-)는 인터페이스 메서드 집합과 콘솔 패키지 선언 타입 폐포의 이름을 본다 — `positionpolicy.ManagementRuntime` 은 다른 패키지라 필드 추가가 이 검사에 안 걸린다(추정: `capabilityClosure` 가 패키지 내 선언만 따라감 — 코드 읽음, 실행 확인은 3.x 시험 실행에서).
  → **갱신 불필요**(새 Options 필드를 만들지 않는 한).
- 라우트 표(:400 `"/optimization/exit-policy": true` — mutating/CSRF 목록): D5 는 같은 라우트의 새 `action` 이므로 **표 갱신 불필요**. 새 경로를 만들면 표 · 라우트 등록 · CSRF 체인 셋을 같이 고쳐야 한다.
- `TestNoCapabilityReachesTheConsoleAroundOptions`(:1651): 내보낸 `*Console` 메서드 · 패키지 수준 var 이름에 `mutationVerbs`(:920 = `sharedAccountVerbs` :716-718 + `methodOnlyMutationVerbs` :734-736 — 예: `order` · `cancel` · `place` · `create` · `delete` · `update` · `submit`)가 들어가면 실패. 새 handler 는 비공개로, 새 var 이름은 그 동사를 피할 것.

### 4.3 HTTP API census

- `cmd/tossctl/httpapi.go:536-547`: 원격 apply 는 `SafetyNeutral` 이 아닌 전이를 `REMOTE_TRANSITION_REFUSED` 403 으로 막는다 — `exit.common-policy`(contextual)는 원격으로 스냅숏에 쓸 수 없다(시험 `TestHTTPAPIApplicationsCannotApplyCurrentContextualProtectionField`, `cmd/tossctl/httpapi_mutation_test.go:75`). 그래서 config 와 스냅숏이 갈리는 길은 콘솔 apply 하나다.
- `ManagementRuntime` 은 HTTP API 응답으로 직렬화되지 않는다 — `httpapi_reader.go:202-222 · 501` 은 필드를 읽어 projection 을 만들 뿐. runtime RPC 응답 JSON 골든은 0(`rg 'effective_known|block_source'` 는 정의 줄뿐). → **HTTP API census · 라우터 계약 시험 갱신 불필요**(확인함).
- `ManagementRuntime` 을 만드는 시험(`internal/positionpolicy/management_test.go:16` 외, `cmd/tossctl/position_policy_commander*_test.go`, `internal/app/engine/position_policy_runtime_transport_test.go`, `cmd/tossctl/a053_httpapi_reader_test.go`, `httpapi_reader_test.go`)은 필드별 단언 · 키 지정 리터럴이다 — 필드 추가로 안 깨진다(확인함: 전체 struct 동등 비교 0).

### 4.4 콘솔 화면 구조 핀 (D4 · D5 렌더가 걸리는 곳)

| 시험 | 위치 | 무엇을 고정 | a216 영향 |
|---|---|---|---|
| `TestExitPresetsCompareInOneTable` | `a175_optimization_runtime_matrix_test.go:148` | (a) action `/optimization/exit-policy` 폼 수 == 정책 수(:163-166), (b) 그 폼마다 hidden `csrf`·`base_version`·`category`·`setting_key`·`option_id` 각 1(:167-173), (c) 템플릿 원문 조각 7개(:174-186) — 버튼 `{{if .Selected}}현재 desired · 선택됨{{else}}…` 포함 | D5 버튼이 이 하네스(ExitPolicies nil)에서 렌더되면 (a)(b) 실패. D4 뒤 버튼 문구를 바꾸면 (c) 실패 → 시험 함수 편집 + FLM 번들 |
| `TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed` | `optimization_ui_contract_test.go:227` | lifecycle Read 실패 시 정책 절에 `<form` · `<button` 0 | Read 실패면 스냅숏 desired 를 모르므로 D5 버튼을 그리면 안 됨 |
| `TestOptimizationReadOnlyCategoriesContainNoMutationControl` | `optimization_ui_contract_test.go:65` | 다른 카테고리에 form · input · button 0 | D5 버튼은 exit-protection 카테고리 안에만 |
| `TestOptimizationDOMHasNoArbitraryInputAndSubmitsOnlyOwnerOptions` | `optimization_ui_contract_test.go:14` | input 은 hidden · checkbox 만, `option_id` 는 등록 option 만, text/number/range 금지 | D5 폼은 hidden `csrf` · `action` 만이면 통과 |
| `stripHypothetical` / `TestA154ContractScopeRejectsForgedControls` | `a154_contract_scope_test.go:12-111 · 113` | 가설 계산 절의 폼 하나 · 필드 집합 | D5 를 그 절 밖에 두면 무관 |
| `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies` · `…ThreePoliciesAndExternalBehavior` | `optimization_lifecycle_test.go:82`, `optimization_test.go:37` | `name="option_id"` 정확히 3 | D5 폼에 `option_id` 가 없으면 통과 |
| `TestTheEntryPointsCarryTheTargetsCurrentLine` | `settings_cadence_test.go:359` | 전략 탭 진입점 요약이 빈 값이 아님 | `commonPolicySummary` 미배선 문구가 비지 않으면 통과 |

`commonPolicySummary` · `selectedCommonPolicy` 를 직접 부르거나 그 문구(「공통 익절 정책 …」)를 단언하는 시험: **0**(확인함 — `rg -F '공통 익절' -g '*_test.go'` 는 `settings_test.go:83` 「기존 공통 익절·보호선·손익 극대화 정책」 하나, 다른 화면 문구).

### 4.5 apply 경로 시험(ExitPolicies 미배선으로 apply 성공을 기대)

`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`(`optimization_review_block_test.go:71`) · `TestActualApplyCASConflictRendersInputFreeRecoveryWithoutRetry`(:181) · `TestOptimizationApplyMapsCASConflictTo412WithoutRetry`(`optimization_lifecycle_test.go:177`)는 `Options.ExitPolicies` 를 넣지 않는다. 앞의 것은 apply 뒤 최종 200 · 스냅숏 v2 · 같은 capability 재전송 시 그대로임을 단언한다. D2 가 `ExitPolicies == nil` 에서 apply 를 거절하면 깨진다(§7-4).

## 5. 뒤집힐 기존 시험 — 실측 결론: **D2 아래에서 뒤집히는 기존 시험은 0**

design §4.1 · proposal 표 「시험이 정본과 반대 방향(저장 0 회)을 고정한다 — `optimization_lifecycle_test.go:127-133`」 을 대조했다(확인함):

- `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave`(:112-135)는 `action` 없는 **preview** 요청만 보낸다(:120-121 값에 `action` 없음 — 빈 action = preview). D2 는 preview 에서 Save 0 을 유지하므로(design §4.1 「preview 단계는 여전히 0」) 이 시험은 **그대로 초록**이다. 이름의 「NeverUsesLegacySave」 만 부정확해진다.
- `legacy.saves`/`seam.saves` 를 단언하는 자리 전수: `optimization_test.go:78 · 84 · 101`(CSRF 누락 · preview · 미등록 option), `optimization_lifecycle_test.go:127 · 132 · 172`(CSRF 누락 · preview · lifecycle 미배선 501), `a154_hypothetical_http_test.go:65 · 69`(가설 계산 경로) — 전부 D2 가 0 을 유지하는 경로다.
- `ExitPolicies` 를 배선한 채 **apply 성공**을 지나는 기존 시험은 0 이다. 그래서 design §4 의 1 번 시험은 「뒤집기」 가 아니라 **새 시험**이다(새 파일 권고 — 기존 시험 함수를 안 고치면 FLM 번들 불필요).

조건부로 편집이 필요한 기존 시험은 §4.4 의 `TestExitPresetsCompareInOneTable` 하나(버튼 문구를 바꾸거나 D5 버튼이 그 하네스에서 렌더될 때).

## 6. design 전제 검증

### (a) `ExitPolicySettings` 가 생산 콘솔 Options 에 배선되어 Save · Load 를 쓸 수 있다 — **참**(확인함)

- `cmd/tossctl/console.go:432` `ExitPolicies: consoleExitPolicySettingsSeam(root)` → `:644-649` 가 `newExitPolicySettingsSeam(root)` 의 비-nil 포인터를 돌려줌(typed-nil 방지).
- `cmd/tossctl/exitpolicysettings.go:10-16`: `configServiceFor(root)` 가 nil 일 때만 nil — `configServiceFor`(`cmd/tossctl/adoptionsettings.go:41-54`)는 `--config-dir` 가 있으면 `<dir>/config.json`, 없으면 `config.DefaultPaths()` 실패 때만 nil.
- `Save`(:22-41): before 읽기 → `SaveEngineExitPolicy`(validate · flock · splice · 원자 rename — `internal/config/exit_policy_io.go:32-`) → best-effort audit `exit_policy.common`. 빈 값 저장 허용(`ExitPolicy.validate`, `internal/config/engine.go:76-85`).
- 경로: 엔진은 `apppaths.Resolve(opts.ConfigDir, "")` → `paths.ConfigFile`(`internal/app/engine/engine.go:372-377`), 콘솔은 `configServiceFor`(같은 `<configDir>/config.json` 모양). 콘솔 · 엔진이 같은 `--config-dir` 로 떠야 한다는 조건은 adoption 저장(`/settings/save`)이 이미 기대는 것과 같다(추정: 운영 compose 의 두 프로세스 config dir 일치는 이 측정에서 보지 않음).

### (b) `PositionPolicyCommandService.Runtime` 이 생산에서 RPC 로 콘솔에 닿는다 — **참**(확인함), 조건 둘

- 엔진: `cmd/tossctl/engine.go:287` `NewPositionPolicyCommandService(ectx, clk)` → `:318` `enginePositionPolicyRuntimeStart(dir, policyCommands)`(= `engine.StartPositionPolicyRuntimeServer`, `:572`) → `internal/app/engine/position_policy_runtime_transport_unix.go:116-126` `GET /v1/runtime` 가 `reader.Runtime` 결과를 JSON 으로 씀. 시작 실패는 엔진을 죽이지 않고 degraded 보고(`engine.go:322-325`).
- 콘솔: `cmd/tossctl/console.go:391-395`(engineDir 가 있을 때만) → `console_lifecycle_attach.go:458-463` `consolePositionPolicyCommander{runtime: positionPolicyRuntimeDescriptorReader{…}}` → `position_policy_commander.go:35-41` 매 호출 `positionpolicyrpc.DialRuntime` → `internal/positionpolicyrpc/runtime.go:126-150` GET + `json.NewDecoder(...).Decode`(**`DisallowUnknownFields` 없음**).
- 지금 콘솔이 부르는 자리: `internal/console/position_policy.go:240`(`/position-management` 화면), a081 캐시 `position_policy_cache.go:269`(`refreshRuntimeLocked`). `/optimization` 은 부르지 않는다. 캐시 문서(:43-50)에 따르면 Runtime 은 DB 를 안 건드려 손절 판정을 늦추지 않는다 — 렌더마다 직접 불러도 되고 캐시(`c.enginePolicy`, console.go:418)를 재사용해도 된다(구현 선택).
- 조건 1: engineDir 가 비면 `PositionPolicies` nil → 「알 수 없음」. 조건 2: 버전 어긋남(§7-3).

### (c) 콘솔이 현재 config 값을 `ExitPolicies.Load` 로 읽는다 — **참**(확인함), 주의 둘

- `consoleExitPolicySettings.Load`(`exitpolicysettings.go:18-20`) → `Service.LoadRawEngineExitPolicy`(`internal/config/exit_policy_io.go:11-30`): 파일 없음 → 영값 · nil, JSON 오류 → 오류, 미등록 ID → 값 유지 + `Rejected`.
- 주의 1: 이 읽기는 **trim 하지 않는다**(:27). 엔진은 `mergeEngine` 에서 trim 하고 Save 도 trim 한다(:33-34). D2 · D4 의 값 비교는 양쪽 `strings.TrimSpace` 가 필요하다.
- 주의 2: 읽기는 잠금 없이 한다 — Save 의 flock 과 경합해도 rename 원자성 때문에 옛 파일 또는 새 파일 하나를 읽는다(추정, 코드 읽음).
- 이미 쓰는 자리: `optimization.go:88`, `settings_tabs.go:245`.

## 7. design 과 어긋나거나 결정이 빠진 점 (Manager 결정 필요 — 문서는 고치지 않음)

1. **`validateOptimizationForm` 이 편집 표면에 빠짐.** D5 의 `action=sync-config` 는 지금 B11(L274-275)에서 400 이다. switch 에 case 를 더해야 하고 이 함수도 FLM 대상이다(번들은 1.4 에서 만듦).
2. **design §4.6 「브라우저가 값 필드를 보내도 무시」 와 기존 폼 계약이 충돌.** 이 라우트는 모르는 필드를 commander 호출 전에 400 으로 거절한다(B13, 시험 `TestOptimizationRejectsUnexpectedAndDuplicateFields`). `sync-config` 를 필수 `csrf` · `action` 만으로 두면 값 필드는 「무시」 가 아니라 「400 거절, config 무변경」 이 된다. 어느 쪽을 시험 기대값으로 할지 결정 필요(권고: 기존 계약대로 400).
3. **D6 버전 어긋남.** runtime RPC 디코더는 빠진 필드를 영값으로 둔다(`runtime.go:147`). 새 콘솔 + 옛 엔진(이미지 교체 뒤 엔진 재기동 전)이면 공통 정책 필드가 빈 값 = 「RATCHET」 으로 읽혀, 실제로 HYBRID_50 을 쓰는 엔진을 RATCHET 으로 표시하고 거짓 재기동 안내를 낼 수 있다. `EffectiveKnown` 같은 known 표지(예: `CommonPolicyKnown bool`)가 있어야 「알 수 없음」 으로 갈 수 있다. design D6 은 필드 1개(`CommonPolicy string`)만 적는다.
4. **D2 에서 `ExitPolicies == nil` · `Load` 실패 동작이 정해지지 않음.** §4.5 의 apply 시험 셋은 seam 없이 apply 성공(최종 200)을 기대한다. 권고: apply 는 거절하지 않고 D3 처럼 「config 반영 안 됨(seam 미배선 / config 읽기 실패) — 엔진에 닿지 않음」 안내. `Load` 실패 때 Save 를 그래도 시도할지(seam 이 자체 validate · before 읽기를 함)도 결정 필요.
5. **D4 뒤 화면 문구.** 타일 버튼 `현재 desired · 선택됨` 과 머리글 `현재 desired`(templates_optimization.go:91 · 100)가 D4 뒤에는 config 값을 가리킨다. 문구를 바꾸면 `TestExitPresetsCompareInOneTable` 의 템플릿 원문 핀(:181 버튼 조각)을 고쳐야 하고 그 시험 함수의 FLM 번들이 필요하다. 그대로 두면 문구가 사실과 다르다.
6. **「뒤집을 시험」 전제가 사실과 다름(§5).** `optimization_lifecycle_test.go:127-133` 은 preview 경로라 D2 뒤에도 초록이다. design §4.1 의 1 번 시험은 새 시험이고, 「정본과 반대 방향을 고정하는 시험」 은 실제로는 없다(apply 성공 + seam 배선 시험이 0 — 결함이 시험의 공백에 있었음). proposal Why 표의 해당 행 표현도 같은 이유로 부정확하다.
7. 사소: task 지시의 `tools/sdd/check_analysis.py` 는 없다 — 정본 경로는 `tools/logic-map/check_analysis.py`(WORKFLOW 「Function Logic Map」).

## 8. 실행한 명령

```bash
set -euo pipefail; cd /home/daniel/tossos-work/a216
# census
for f in <§3 의 파일들>; do grep -c -F "$f" internal/accountbudgetruntime/testdata/a166-wiring/{shapes,sites}.json; done
rtk proxy rg -n -i 'a163' --type go -g '*_test.go' .
rtk proxy rg -n 'sha256\.' internal/console --type go -g '*_test.go'
sed -n 385,410p internal/console/static_test.go; sed -n 995,1036p internal/console/static_test.go; sed -n 1160,1215p internal/console/static_test.go
rtk proxy rg -n 'ExitPolicies\s*=|ExitPolicies:|fakeExitPolicySettings|\.saves' internal/console --type go -g '*_test.go'
rtk proxy rg -n 'ManagementRuntime\{|\.Runtime\(' --type go -g '*_test.go' internal/app/engine internal/positionpolicyrpc internal/positionpolicy cmd/tossctl
rtk proxy rg -n 'effective_known|block_source|"blocks"' --type go .
rtk proxy rg -n 'REMOTE_TRANSITION_REFUSED' --type go -g '!*_test.go'
rtk proxy rg -n -F '공통 익절' --type go -g '*_test.go' .
# 겹침(1.2): 활성 change 문서 grep · ref 145 개 origin/main.. · worktree 19 개 status — 커밋 50649f47e 메시지
```
