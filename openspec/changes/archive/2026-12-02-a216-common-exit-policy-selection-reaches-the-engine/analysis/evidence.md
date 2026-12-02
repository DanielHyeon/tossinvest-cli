# a216 증거 — 공통 익절 정책 선택이 엔진에 닿는가

- 측정 순간: 2026-12-02, base `4552d55d92b7a19689c6e8bf64eaeab82038409f`(= origin/main), worktree `/home/daniel/tossos-work/a216` 무수정 상태.
- 이 문서는 증거만 모은다. 설계 결정·proposal 문장은 Manager 몫이다.
- 표기: **확인함** = 현재 소스·AST·명령 출력으로 직접 본 것. **추정** = 코드에서 유도했지만 실행·실측하지 않은 것.
- 분기 주장은 전부 `analysis/ast-evidence/*.ast.json`(tools/logic-map)과 그것을 기계적으로 소스 줄에 붙인
  `analysis/ast-evidence/branch-lines.txt` 의 Bn 번호를 근거로 한다. 손으로 고른 분기 주장은 없다.
- CodeGraph: `codegraph --version` = **1.6.7**. MCP `codegraph_explore` 는 v1.6.0 잔존 서버라
  `Cannot find module '../index'`(…/versions/v1.6.0/…) 로 실패했다 → CLI 로 판별(`codegraph status .` = 「Index is up to date」,
  파일 3,421 · 노드 59,164 · 엣지 202,063, primary checkout HEAD 4552d55d9 = 이 worktree 와 같은 트리). 호출자 출력 원문은
  `analysis/codegraph-callers.txt`.
- 금지 사항 준수: 실제 config.json · journal DB · optimization-control.db · 토큰/세션 파일은 읽지 않았다. 전체 시험·게이트·`make sdd-sync` 미실행.

---

## 1. Spec — 관련 요구사항과 현재 코드 위반 여부

### common-exit-policy (`openspec/specs/common-exit-policy/spec.md`)

| 줄 | Requirement / Scenario | 현재 코드 |
|---|---|---|
| 6 | Req 「서버 권위 공통 정책 레지스트리」 | 지킴(확인함): 세 ID 레지스트리 `internal/exitpolicy/common_policy.go:193-211` 의 descriptor 옵션 |
| 13-15 | Scn 「알 수 없는 정책 저장」 — 전체 저장 거부, **기존 config와 audit의 effective value 불변** | config 경로는 지킴(`SaveEngineExitPolicy` B1 L35 validate 거부). 스냅숏 경로는 `ValidateOption`(preview B11 L608) 거부 |
| 17 | Req 「공통 정책은 명시적으로 승인된다」 | — |
| 20-22 | Scn 「업그레이드 직후 미승인」 — config 에 `engine.exit_policy.common_policy` 없음 → RATCHET 유지, 화면은 승인 필요 표시 | 엔진은 지킴(확인함: `openState` B6/B7 L823 빈 값이면 RATCHET). 화면은 config 가 아니라 스냅숏 desired 를 먼저 봄(§6) |
| **24-26** | Scn 「운영자가 HYBRID_50 승인」 — **ID만 config에 저장**, 변경 전후 값 **audit 기록**, **다음 엔진 기동부터** 신규 관리 포지션에 적용 | **위반(확인함)**: 콘솔 apply 는 `optimization-control.db` 에만 쓴다(`Store.apply` L877-918). config 파일·`audit.ActionExitPolicy` 기록 없음 — 그 기록을 하는 유일한 코드 `cmd/tossctl/exitpolicysettings.go:22-41` 의 생산 호출자 0(§5). 엔진은 config 만 읽음(§2) → 재기동해도 반영 안 됨 |
| 43-52 | Req 「활성 포지션은 정책을 스냅샷한다」 | 지킴(확인함): `openState` B5 L820 저장된 protection 정책 우선, 시험 `TestStoredPolicyWinsOverLaterObserverCommonPolicy` |
| 54-67 | Req 「외부 구매분도 편입 시 정책을 고정한다」(crash 시 adoption record 의 ID 로 복구) | 엔진 측 지킴(확인함): `adoptionExitPolicyID` → `adoptOne`(adoption.go:392). 값 원천은 역시 config(§2) |
| 69-74 | Req 「정책 설정은 주문 권한을 만들지 않는다」 | 지킴(확인함): `OptimizationCommander` 인터페이스(optimization_view.go:21-27)에 broker/journal 메서드 없음 |

### strategy-optimization (`openspec/specs/strategy-optimization/spec.md`)

| 줄 | Requirement / Scenario | 현재 코드 |
|---|---|---|
| 6-19 | Req 「최적화 설정은 versioned lifecycle을 가진다」, Scn candidate preview(**restart 범위** 포함) · CAS apply · rollback | 지킴(확인함): `Preview.RestartRequired`(preview L646). 단 restart 해도 엔진이 이 값을 안 읽음(§2·§4) → restart 표시의 의미가 비어 있음(**추정: 의미상 위반**) |
| 28-33 | Req 「설정 적용은 LIVE 권한을 만들지 않는다」 | 지킴(확인함) |
| 35-53 | Req 「parameter registry는 UI 계약을 완전하게 제공한다」 | 지킴(확인함): descriptor 에 ApplyTiming=`new-position-only`, Safety=`contextual` |

### operator-console (`openspec/specs/operator-console/spec.md`)

| 줄 | Requirement / Scenario | 현재 코드 |
|---|---|---|
| 530 / 537-539 | Req 「optimization 화면은 근거와 변경 수명주기를 표시한다」 / Scn 「적용 승인」 — 결과 version 과 **restart 필요 여부** 표시 | 표시는 함(templates_optimization.go:17, 234). restart 로 반영되지 않으므로 표시가 오도(**추정: 의미상 위반**) |
| 541 / 544-546 | Req 「optimization 설정은 카테고리와 설명으로 탐색된다」 / Scn 「기본값과 현재값 구분」 — 기본값·**현재 desired·현재 effective** 구분 | **위반(확인함)**: 이 키의 `Effective` 는 apply 가 절대 쓰지 않음(apply B33 L845 은 `ApplyImmediate && SafetyNeutral` 만) → 화면 effective 는 항상 descriptor 대체값 「기존 RATCHET 유지」(optimization_view.go:239 → `displayOption` B1 L249). 엔진이 config 로 HYBRID_50 을 쓰고 있어도 RATCHET 로 표시됨 |
| 556 / 568-570 | Req 「위험 설정은 before/after 확인을 요구한다」 | 지킴(확인함): contextual → riskRequired → 3초(`riskWait`=3s store.go:33) + 확인 |
| 724-733 | Req 「포지션 관리는 실제 adoption desired/effective를 구분한다」 — config desired vs **running engine 이 시작 때 로드한 effective**, runtime 못 읽으면 `알 수 없음` | 이 키 대상 아님. **재사용 가능한 선례**(§4) |
| 1498 / 1501-1503 | Req 「최적화 화면은 공통 청산 정책을 설명한다」(**현재 승인값**) / Scn 「미승인 화면」 | 「현재 승인값」을 스냅숏 desired 로 보여줌(§6) — config·엔진 값과 다를 수 있음(**위반 성격, 확인함: 코드 경로**) |
| 1509 / **1512-1514** | Req 「정책 변경은 세션과 CSRF를 통과한 사람의 POST다」 / Scn 「정상 저장」 — **config seam을 정확히 한 번 호출** | **위반(확인함)**: `handleOptimizationSave` 는 `c.opts.ExitPolicies.Save` 를 부르지 않음(AST B1-B11 어느 갈래에도 없음). 시험 `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave`(optimization_lifecycle_test.go:112-135)가 `legacy.saves != 0` 이면 실패 — **spec 과 반대 방향을 시험이 고정** |
| 1516-1518 | Scn 「CSRF 누락」 | 지킴(확인함): route `session0(mutating(...))` console.go:833-834 |
| 1520-1525 | Req 「최적화 화면은 최소 권한 seam만 가진다」 | 지킴(확인함): static_test.go:1012 `"ExitPolicies": {Load, Save}` |

**역사(확인함, `git log -S`)**: `c06192799`(2026-07-31) 콘솔은 `c.opts.ExitPolicies.Save(config.ExitPolicy{CommonPolicy: id})` 를 불렀다.
`a5c34f235`(2026-08-01, a050 「add versioned strategy control plane」)이 그 호출을 지우고 스냅숏 lifecycle 로 바꿨다. 그때 남긴 주석
`internal/console/optimization_view.go:29-31` 「ExitPolicySettings remains a read-only compatibility projection **until the engine consumes the
canonical optimization snapshot**. Save is retained … but a050 never calls it.」 — 엔진 소비는 그 뒤 구현되지 않았다(§4).
canonical spec 의 「config seam 정확히 한 번」(1512-1514)·「ID만 config에 저장」(common-exit-policy 24-26)은
`2026-08-29-add-common-exit-optimization` archive 로 남아 있다. a050 design.md:32-34 는 「high-risk key apply … manifest digest 가 바뀌면
effective entry 는 OFF」, :39 「engine effective drift → desired/effective version 과 restart 필요 여부 표시」를 적었다.

---

## 2. 엔진의 `Engine.ExitPolicy.CommonPolicy` 소비자 — 읽는 시점과 재로드 여부

**config 로드(확인함)**: 엔진 config 는 `NewOrderPath`(internal/app/engine/engine.go:366-421) 안 L377
`config.NewService(paths.ConfigFile).Load(context.Background())` 에서 **한 번** 읽고, `NewContext`(engine.go:452) L453-457 이 그 값을
`Context.Config config.File`(값 타입, engine.go:149)로 복사한다. 병합은 `mergeEngine`(internal/config/engine.go:349-393) B3 L357-361:
`CommonPolicy` 를 trim 해 두고 `Rejected = validate()` 를 채운다(미등록 ID 도 값은 남김). L363 a208 `FloorOnlyIgnored` 도 이때 파생.

**재로드 없음(확인함)**: `rg 'config\.Load|LoadConfig|Reload|reload|fsnotify|SIGHUP'` 를 internal/app/engine · cmd/tossctl/engine*.go ·
internal/config 비시험 파일에 돌려 **0건**. 엔진 패키지에서 config 를 읽는 자리는 engine.go:377 하나.

| 소비자 | file:line | 생성/호출 시점 | 비고 |
|---|---|---|---|
| `Context.ExitObserver` → `opts.CommonPolicy` | exitwiring.go:343 | `engineRuntime`(cmd/tossctl/engine.go:661) L677, 엔진 기동 1회 | 호출자 값과 무관하게 덮음 |
| `NewExitObserver` 검증 | exitloop.go:382-386 (NewExitObserver 342-407) | 위와 같이 1회 | 미등록 ID → `engine: unknown common exit policy` 오류로 observer 생성 실패(확인함, 코드) |
| `ExitObserver.openState` | exitloop.go:818-825 (AST B5 L820, B6/B7 L823) | **새 exit state 를 열 때마다**, 값은 기동 때 고정된 `o.opts.CommonPolicy` | protection 정책 > common > RATCHET |
| `Context.ReconcileDriver` → `opts.CommonPolicy` | reconcileloop.go:386 | engine.go(cmd):668, 기동 1회 | |
| `NewReconcileDriver` 검증 | reconcileloop.go:337-342 | 기동 1회 | 미등록 → `ErrReconcileDriverUnavailable` |
| a208 `adoptionExitPolicyID` / `adoptionFloorOnlyPolicy` | a208_adoption_floor_only.go:18-31 | 편입마다(`adoptOne` adoption.go:392), 값은 기동 때 고정 | |
| `NewPairedStrategyEntryProductionAssembly` | strategy_entry_supervisor.go:366-372 | **refresh wave 마다 재조립**(strategy_entry_supervisor.go:643-645) 하지만 읽는 것은 기동 때 복사된 `c.Config` | `Rejected` 면 조립 거부(B5 L367) |
| `collectStrategyFirstLegAuthority` | strategy_account_first_leg_authority.go:302-304 | first-leg 마다, 위 조립이 넘긴 `loader.exitPolicy` 재검증 | |
| `NewPositionPolicyCommandService` → `commonPolicy` | position_policy_command.go:107 | `runEngineRun`(cmd/tossctl/engine.go:198) L287, 기동 1회 | |
| `PositionPolicyCommandService.prepare` | position_policy_command.go:359-362 (AST B14 L360) | re-adopt 요청마다; 종목 desired 가 비면 `s.commonPolicy` | |

**결론(확인함)**: 모든 엔진 소비자는 기동 때 config 파일에서 읽은 값 하나를 쓴다. 런타임 재로드는 없다. 값 변경은 **config 파일 변경 + 엔진 재기동**으로만 반영된다.
엔진은 기동 때 이 값을 audit 하지 않는다 — `recordGateSettings`(interlock.go:774-775) 인자는 gate · adoption · notifications · attestation · sourceAgeReport 뿐(engine.go:487-488).

---

## 3. 최적화 스토어 preview/apply 경로 — `exit.common-policy` 한 키

descriptor(확인함, common_policy.go:202-210): Category `exit-protection`(providers.go:16), Control `radio-tile`,
Default/Effective = `{Kind: unapproved, Display: "기존 RATCHET 유지"}`, **ApplyTiming=`new-position-only`**, **Safety=`contextual`**.

### preview (`Store.preview`, store.go:566-670, AST 21 분기)
- B12 L611: 현재 desired 와 같으면 건너뜀(변경 없음 → B15 L625 `ErrInvalidCandidate`).
- **B13 L617**: `SafetyDirection != SafetyNeutral` → contextual 이므로 `riskRequired = true`.
- **B14 L620-621**: `ApplyNextEngineStart || ApplyNewPositionOnly` → `restartRequired = true`.
- B19 L641: riskRequired → `NotBefore = now + riskWait(3s)`.
- **L648**: `EffectiveEntryAfterApply: current.EffectiveEntry && !riskRequired` → **false**.

### apply (`Store.apply`, store.go:706-919, AST 49 분기)
- B27 L823 / B28 L826: riskDerived=true, restartDerived=true 재유도. B29 L830-832: candidate 저장값과 대조(불일치면 `ErrCapabilityInvalid`).
- B19 L787: risk 면 `Confirmed` 필요.
- L834-852 루프: B31/B32 L840-843 `desired[key] = AfterOptionID` — **desired 는 갱신**.
  **B33 L845** `ApplyTiming == ApplyImmediate && Safety == SafetyNeutral` 일 때만 effective 를 씀 → 이 키는 거짓 →
  **`Effective["exit.common-policy"]` 는 설정되지 않음(확인함)**.
- L857-860: `next.EffectiveEntry = effectiveEntryAfter != 0`(=false), `ActivationManifestDigest = current…`, `RestartRequired = true`.
- **B37 L862-865**: `riskRequired != 0` → `ActivationManifestDigest = ""`, `EffectiveEntry = false`.
- B39/B40 L868-875: 하나라도 immediate+neutral 이 아니면 `EffectiveVersion` 은 올라가지 않음 → desired v 는 +1, effective v 는 그대로.
- 그 뒤 CAS UPDATE(B41-B43) · snapshot insert(B44) · audit row(B46-B47, `optimization_audit` 테이블 — 파일 audit 로그 아님) · application(B48) · commit(B49).

### 「오늘 이 타일을 apply 하면 진입이 꺼지는가?」
- **스냅숏 안에서는 EffectiveEntry=false, manifest digest="" 가 된다(확인함)**. 그러나:
  - `ensureInitialSnapshot`(store.go:452-504) L487 은 초기 스냅숏을 `EffectiveEntry: false`, digest 없음으로 만든다. 생산 코드에서 EffectiveEntry 를
    쓰는 자리는 L487(false) · L860(`current.EffectiveEntry && !risk` 에서 유도) · L864(false) 셋뿐이고, digest 를 쓰는 자리는 L859(현재값 복사) · L863("") 뿐이다
    (`rg EffectiveEntry|ActivationManifestDigest internal/optimization -g '!*_test.go'`). 따라서 **생산에서 이 스냅숏의 EffectiveEntry 는 처음부터 늘 false,
    digest 는 늘 "" 이다** — apply 가 「끄는」 것이 아니라 이미 꺼진 표시값을 유지한다(확인함: 코드상 불변. 실제 DB 행은 읽지 않음 — 수동 SQL 변조 가능성은 **추정 밖**).
  - 엔진의 진입 manifest 는 스냅숏이 아니라 **환경변수 + config dir** 에서 온다: `strategyScheduleAuthorityLoader.activationConfig`
    (strategy_schedule_authority.go:235-245) L236 `getenv(strategyActivationManifestDigestEnv(market))`.
  - `go list -deps ./internal/app/engine | grep -c internal/optimization` = **0**. `optimization-control.db`(store.go:31) 문자열은 저장소 비시험 Go 에서
    store.go:31 한 곳뿐 → 엔진은 이 DB 를 열지 않는다.
  - **결론(확인함)**: 이 타일 apply 는 **엔진 진입을 끄지 않는다**. 콘솔의 「Effective entry OFF · manifest 재승인 전 진입 없음」
    (templates_optimization.go:15, 18, 52, 235)은 엔진 상태와 무관한 표시이며, 이 스냅숏에서는 항상 OFF 로 보인다.
- **`Effective["exit.common-policy"]` 는 설정되지 않는다(확인함, B33)**. 원격 httpapi 경로는 contextual 필드 apply 자체를 403
  `REMOTE_TRANSITION_REFUSED` 로 거부한다(시험 `TestHTTPAPIApplicationsCannotApplyCurrentContextualProtectionField`, cmd/tossctl/httpapi_mutation_test.go:75).

---

## 4. 최적화 스냅숏 키 중 엔진에 닿는 것이 있는가

**없다(확인함).**
- 레지스트리는 `CoreRegistry`(internal/optimization/providers.go:13-22) 하나이고 키는 `exit.common-policy` 하나뿐
  (`BuildRequiredRegistry` 생산 호출자는 CoreRegistry 뿐; CoreRegistry 생산 호출자는 `newConsoleOptimizationCommander` cmd/tossctl/optimization.go:56,
  `openHTTPAPIResources` cmd/tossctl/httpapi.go:638 — codegraph-callers.txt).
- `internal/optimization` 을 import 하는 비시험 패키지: cmd/tossctl(httpapi.go, optimization.go, httpapi_reader.go, console.go), internal/console,
  internal/optimizationevidence, internal/httpapi. 엔진 패키지와 그 의존 폐포에는 없음(`go list -deps` 0).
- 스냅숏 DB 파일명 참조는 store.go:31 뿐.

**재사용할 수 있는 기존 패턴(확인함)** — 스냅숏이 아니라 config 파일 경유:
1. desired 쓰기: 콘솔 seam → `config.Service.Save…`(flock + splice + 원자 rename) + 파일 audit(§5). 엔진은 다음 기동에 config 를 읽음(§2).
2. effective 읽기: 엔진이 기동 때 로드한 값을 RPC 로 노출 — `PositionPolicyCommandService.Runtime`(position_policy_command.go:121-139)이
   `ManagementRuntime{Effective: adoption…, EffectiveKnown: true}` 를 돌려주고, 콘솔은 `positionPolicyRuntimeDescriptorReader.Runtime`
   (cmd/tossctl/position_policy_commander.go:31-37, `positionpolicyrpc.DialRuntime`)으로 매 요청 읽는다. 엔진 서비스는 이미
   `commonPolicy` 필드(position_policy_command.go:64, 107)를 갖고 있지만 `Runtime()` 은 노출하지 않는다(AST B1-B2: blocks nil 여부만).
   spec operator-console:724-733 이 이 desired/effective/unknown 구분을 adoption 에 대해 요구한다.

---

## 5. config 쓰기 선례 — `/settings/save`(adoption)와 `ExitPolicySettings.Save`

### adoption (`cmd/tossctl/adoptionsettings.go`)
- `consoleAdoptionSettings.Save`(L62-72, AST B1 L63): `SaveEngineAdoption` 실패면 반환, 성공이면 `recordAdoptionSave` 후 nil.
- `Service.SaveEngineAdoption`(internal/config/adoption_io.go:81-127, AST 9 분기): validate 거부(B1) → `acquireConfigLock(path+".lock")`(flock, adoption_flock_unix.go:29) →
  ReadFile → 없으면 DefaultFile 골격 → 유효 JSON 아니면 거부 → `spliceAdoption`(그 블록만 교체) → `installBytes`.
- `Service.installBytes`(adoption_io.go:131-155, AST 5 분기): 같은 디렉터리 `CreateTemp` → Write → Close → Chmod 0600 → `os.Rename`.
  **원자 교체는 rename 으로 함(확인함). 파일·디렉터리 fsync 호출은 본문에 없음(확인함)** — 정전 내구성은 보장하지 않음(추정).
- audit: `recordAdoptionSave`(L75-92) best-effort, `log.RecordChange`(설정별 마지막 값과 같으면 중복 제거) 4건 —
  `console.adoption.enabled` · `default_stop_pct` · `exclude_symbols` · `include_symbols`. 실패해도 저장은 되돌리지 않음(주석 L66-69).
  엔진 기동 때 `recordGateSettings` 가 adoption 을 다시 audit 함(두 기록, 주석 L7-12).
- 반영 시점: 다음 엔진 기동(확인함, §2). 콘솔 호출자: `internal/console/settings.go:270, 300, 333, 373, 402`, route `/settings/save` console.go:796.

### exit policy (`cmd/tossctl/exitpolicysettings.go:22-41`, AST 3 분기)
- L23 저장 전 `LoadRawEngineExitPolicy`(exit_policy_io.go:11-30) 로 before 읽음.
- B1 L24: `SaveEngineExitPolicy` 실패면 반환. `Service.SaveEngineExitPolicy`(exit_policy_io.go:32-70, AST 9 분기)는 adoption 과 같은 구조:
  validate 거부(B1 L35) · flock(B2 L40) · 없으면 골격(B4 L47) · 유효 JSON 아니면 거부(B7 L58) · `spliceExitPolicy`(L72-94, `engine.exit_policy` 만 교체) · `installBytes`.
- B2 L28: before 읽기 실패면 Old=`"unknown"`.
- B3 L31: `openAuditLog()`(operatingsettings.go:89-99) 가 열리면 best-effort `log.Record`(RecordChange 아님 → 중복 제거 없음):
  Action `exit_policy.common`(audit.go:91), Setting `engine.exit_policy.common_policy`, Old/New, Detail 「…다음 엔진 기동부터 신규 관리 포지션에 적용」.
- **생산 호출자 0(확인함)**: `rg 'ExitPolicies\.Save|SaveEngineExitPolicy' -g '!*_test.go'` → seam 자신과 정의뿐. CodeGraph 1.6.7
  `callers SaveEngineExitPolicy` → `Save`(exitpolicysettings.go:24) + 시험 2. seam 은 `consoleExitPolicySettingsSeam`(console.go:644) → `runConsole` L432 로
  `Options.ExitPolicies` 에 배선되지만 콘솔은 `Load` 만 부름(optimization.go:88, settings_tabs.go:245).
- 시험 `TestExitPolicySeamSavesAuditsAndPreservesUnrelatedConfig`(cmd/tossctl/exitpolicysettings_test.go:13)가 seam 단독 동작(저장·audit·무관 설정 보존)을 고정.

---

## 6. 콘솔 handler 와 선택 표시 — 화면의 「현재」 vs 엔진 사용값

### `handleOptimizationSave`(internal/console/optimization.go:187-245, AST 11 분기)
- B1 L188 form 검증 거부 · B2 L193 `Optimization == nil` 이면 501 「legacy config seam으로 우회하지 않았다」.
- B3 switch L198: B4 `apply` → `Optimization.Apply`(B5 오류) → notice 「desired v… / effective v… · audit … LIVE·lane·gate·기존 포지션은 그대로다」(L207-208, restart·엔진 미반영 언급 없음);
  B6 `rollback-preview`; B9 default(=preview) → B10 필드 누락 거부 → `Optimization.Preview`(Changes `{key: optionID}`).
- **어느 갈래도 `c.opts.ExitPolicies.Save` 를 부르지 않음(확인함, AST calls).**

### `handleOptimization`(optimization.go:66-127, AST 14 분기)
- B4-B6 L87-93: `ExitPolicies.Load()` → `page.LegacyCurrent`(config 파일 값) 또는 `LegacyLoadErr`.
- B7-B9 L95-106: `Optimization.Read` → Snapshot · Fields(`optimizationFieldViews`).
- **B10/B11 L108-115**: 정책 타일마다 `selectedPolicy = Snapshot.Desired["exit.common-policy"]`, 비면 `LegacyCurrent.CommonPolicy`; `Selected = policy.ID == selectedPolicy`.
  템플릿은 이것을 「현재 desired」로 표시(templates_optimization.go:91, 100). `LegacyCurrent` 값 자체는 템플릿에 직접 출력되지 않음(`.LegacyLoadErr` 만, L68).
- 이 L108-112 는 `selectedCommonPolicy` 를 **호출하지 않고 같은 식을 인라인 복사**함(확인함: CodeGraph `callers selectedCommonPolicy` = `commonPolicySummary` 하나).
  settings_tabs.go:257-258 주석 「the one expression both this summary and the optimization screen resolve the selected policy with」은 사실과 다름.

### `commonPolicySummary` / `selectedCommonPolicy`(settings_tabs.go:231-255 / 259-264)
- B1 L232 둘 다 nil → 「미배선」. B2-B4 L236-240 스냅숏 desired(읽기 실패면 「읽지 못함」). B5-B6 L244-249 config legacy. B7 L251 선택식.
- `selectedCommonPolicy` B1 L260: desired 우선, 아니면 legacy.

### 필드 표시(`optimizationFieldViews` optimization_view.go:232-246, `displayOption` 248-258)
- Desired = `displayOption(snapshot.Desired[key], d.Default, …)`, Effective = `displayOption(snapshot.Effective[key], d.Effective, …)`.
- `displayOption` B1 L249: 빈 ID → fallback State 의 Display. 이 키의 Effective 는 §3 B33 때문에 늘 빈 값 → **늘 「기존 RATCHET 유지」**.

### 화면 vs 엔진(확인함: 코드 경로 / 실제 운영 값은 읽지 않음)
| 상황 | 화면 「현재 desired」 | 화면 effective | 엔진이 쓰는 값 |
|---|---|---|---|
| 스냅숏 desired=X, config 비어 있음 | X | 기존 RATCHET 유지 | RATCHET(재기동해도) |
| 스냅숏 비어 있음, config=Y | Y(fallback) | 기존 RATCHET 유지 | 마지막 기동 때 config 값(기동 뒤 config 가 안 바뀌었다면 Y — 추정) |
| 스냅숏 X, config Y(X≠Y) | X | 기존 RATCHET 유지 | Y |
| config 에 미등록 ID | 그 ID 가 어느 타일과도 안 맞아 선택 없음 | 기존 RATCHET 유지 | `NewExitObserver`/`NewReconcileDriver` 가 오류, strategy 조립 거부(§2) |

엔진의 실제 로드값을 콘솔이 읽는 경로는 이 키에 대해 **없다(확인함)**: `rg 'CommonPolicy|commonPolicy'` 비시험 결과에 httpapi·positionpolicy runtime·console 의 effective 읽기 없음.

---

## 7. 시험 목록과 형상 고정 census

### 이 동작을 고정하는 시험(확인함, 이름·파일)
- 콘솔: `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave`(internal/console/optimization_lifecycle_test.go:112) — **legacy Save 0회를 단언(바뀌면 깨짐)**;
  `TestOptimizationLifecycleUnwiredRefusesPOSTInsteadOfLegacyBypass`(:165); `TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies`(:82);
  `TestOptimizationLifecycleRejectsAClientInventedPolicy`(:137); `TestOptimizationApplyMapsCASConflictTo412WithoutRetry`(:177);
  `TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior`(optimization_test.go:37), `TestOptimizationSaveRequiresSessionAndCSRF`(:61),
  `TestOptimizationRejectsAClientInventedPolicy`(:89), `TestOptimizationRequestBodyIsBounded`(:106), `TestOptimizationRejectsUnexpectedAndDuplicateFields`(:128),
  `TestOptimizationRejectsMultipartBeforeReadingPollutedValues`(:160); `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`
  (optimization_review_block_test.go:71), `TestActualApplyCASConflictRendersInputFreeRecoveryWithoutRetry`(:181);
  a175 화면 시험군(a175_optimization_runtime_matrix_test.go, 예 `TestOptimizationCategorySummaryFailsClosedForUnavailableLifecycle`:94, `TestExitPresetsCompareInOneTable`:148);
  `a154_hypothetical_http_test.go`(`TestA154ActualOptimizationDatabaseUnchanged`).
- 콘솔 정적 census: `TestEveryCapabilityTheConsoleReceivesIsEnumeratedAndDeclaresNothingButReads`(internal/console/static_test.go:1166) — 표
  `"ExitPolicies": {Methods: Load, Save}`(:1012). seam 메서드 집합을 바꾸면 깨짐. route 목록 :400-402(`/optimization/exit-policy` mutating).
- 스토어: `TestApplyIsVersionBoundOneShotCASAndAppendOnly`(internal/optimization/store_test.go:77) — L104 risk apply 뒤 `EffectiveEntry==false && digest==""` 단언;
  store_test.go 의 나머지(:50, :146, :197, :269), store_hardening_test.go(payload 변조 표 :107, :795 등), registry_test.go
  `TestCoreRegistryCoversExactApprovedSettingmetaManifest`(:165) 외.
- httpapi: `TestHTTPAPIApplicationsCannotApplyCurrentContextualProtectionField`(cmd/tossctl/httpapi_mutation_test.go:75); internal/httpapi/router_contract_test.go.
- cmd seam/wiring: `TestExitPolicySeamSavesAuditsAndPreservesUnrelatedConfig`(cmd/tossctl/exitpolicysettings_test.go:13);
  `TestConsoleOptimizationCommanderUsesSeparatePrivateControlStore`(cmd/tossctl/optimization_test.go:18) 외 optimization_test.go.
- config: internal/config/exit_policy_io_test.go — `TestMissingCommonExitPolicyPreservesLegacyRatchetSelection`(:11), `TestUnknownCommonExitPolicyIsRetainedAsRejected`(:22),
  `TestSaveCommonExitPolicyChangesOnlyItsValueBlock`(:34), `TestSaveUnknownCommonExitPolicyChangesNothing`(:66); a208_floor_only_ignored_test.go.
- 엔진: `TestNewSelfOpenedStateSnapshotsTheObserverCommonPolicy`(internal/app/engine/common_policy_test.go:12), `TestStoredPolicyWinsOverLaterObserverCommonPolicy`(:26);
  a208_adoption_floor_only_test.go, a150_exit_protection_test.go, a111_flat_exit_observation_test.go, exitline_contract_test.go, `TestA150AdmittedProtectionMatchesExitSnapshot`(a150_exit_policy_test.go:9).
- exitpolicy/settingmeta: internal/exitpolicy/common_policy_test.go, snapshot_test.go(`TestCommonPolicyDescriptorsAreServerAuthoritative`:242), a208_adopted_floor_only_test.go(`TestA208FloorOnlyCopyIsNotSelectable`:103),
  policy_identity_contract_test.go; internal/settingmeta/descriptor_test.go.
- 목록 근거: `rg -ln 'exit\.common-policy|selectedCommonPolicy|commonPolicySummary|ExitPolicies|CommonPolicy' -g '*_test.go'` 26 파일.
  `selectedCommonPolicy` · `commonPolicySummary` 를 직접 부르거나 그 문구를 단언하는 시험은 **0건**(확인함).

### a166 census (`internal/accountbudgetruntime/testdata/a166-wiring/shapes.json`, 90 키 · 64 파일)
- 이 증거에서 다룬 파일 중 고정된 함수: **`internal/app/engine/engine.go` — `NewContext`, `NewOrderPath`**, **`cmd/tossctl/engine_assembly.go` — `assembleEngine`**.
  이 셋의 본문을 한 줄이라도 바꾸면 internal/accountbudgetruntime 시험이 깨진다(기억 「a166 census」).
- 고정 안 됨(확인함): exitwiring.go, reconcileloop.go, exitloop.go, strategy_entry_supervisor.go, position_policy_command.go, console/optimization.go,
  optimization_view.go, settings_tabs.go, optimization/store.go, cmd/tossctl/{exitpolicysettings,adoptionsettings,console,optimization,engine,position_policy_commander}.go,
  config/{exit_policy_io,engine}.go.

### gate ⑤ 관련(확인함, WORKFLOW.md:173-176)
위 기존 함수(시험 함수 포함) 본문을 고치면 함수마다 FLM 번들이 필요하다. 여기 `ast-evidence/` 는 그 번들이 아니다(증거용).

---

## 부록 A — 실행한 명령

```bash
set -euo pipefail
git -C /mnt/D/Axipient/workspace/TossOS fetch origin main
git -C /mnt/D/Axipient/workspace/TossOS rev-parse origin/main HEAD      # 둘 다 4552d55d92b7…
git -C /mnt/D/Axipient/workspace/TossOS worktree add -b feat/a216-common-exit-policy-selection-reaches-the-engine \
  /home/daniel/tossos-work/a216 4552d55d92b7a19689c6e8bf64eaeab82038409f
git -C /home/daniel/tossos-work/a216 rev-parse HEAD > openspec/changes/a216-…/base-commit.txt

# 재로드·의존 폐포
rtk proxy rg -n "config\.Load|LoadConfig|config\.Read|Reload|reload|fsnotify|SIGHUP" --type go -g '!*_test.go' internal/app/engine cmd/tossctl/engine*.go internal/config   # 0건
go list -deps ./internal/app/engine | grep -c "internal/optimization$"     # 0
rtk proxy rg -n -F "optimization-control.db" --type go -g '!*_test.go'    # store.go:31 만
rtk proxy rg -n "ExitPolicies\.Save|SaveEngineExitPolicy" --type go -g '!*_test.go'
rtk proxy rg -n "EffectiveEntry\b|\.EffectiveEntry|ActivationManifestDigest" --type go -g '!*_test.go'
rtk proxy rg -n "CommonPolicy\b|\.CommonPolicy|commonPolicy" --type go -g '!*_test.go'
git log --format='%h %ad %s' --date=short -S "ExitPolicies.Save" -- internal/console/

# CodeGraph (1.6.7 CLI; MCP 는 v1.6.0 잔존으로 실패)
codegraph --version; codegraph status /mnt/D/Axipient/workspace/TossOS
codegraph callers -p /mnt/D/Axipient/workspace/TossOS -l 40 <symbol>     # 기호 목록·출력: analysis/codegraph-callers.txt

# AST: analysis/ast-evidence/commands.txt (26 함수), 분기-소스 대조표 생성:
python3 -I - <dir> > branch-lines.txt <<'EOF'
import json,glob,sys
O=sys.argv[1]
for p in sorted(glob.glob(O+'/*.ast.json')):
    d=json.load(open(p)); src=open(d['file']).read().split('\n')
    for b in d['branches']:
        ln=b['at']['line']; print(b['id'], b['kind'], ln, src[ln-1].strip())
EOF

# a166 census
python3 -I -c "…shapes.json 키를 'file||func' 로 나눠 대상 파일 조회…"
```

## 부록 B — 산출물
- `base-commit.txt` — 4552d55d92b7a19689c6e8bf64eaeab82038409f
- `analysis/evidence.md` — 이 문서
- `analysis/codegraph-callers.txt` — CodeGraph 1.6.7 callers 원문(11 기호)
- `analysis/ast-evidence/*.ast.json` — 26 함수 AST(tools/logic-map)
- `analysis/ast-evidence/branch-lines.txt` — AST 분기 ↔ 소스 줄 대조(기계 생성)
- `analysis/ast-evidence/commands.txt` — AST 추출 명령
