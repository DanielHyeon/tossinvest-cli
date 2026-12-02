#!/usr/bin/env python3
"""a216 1.4 — 편집 전(pre-edit) FLM/BTM 번들 산문 생성.

좌표(분기 앵커 · 범위 · 분기 수 · 반환 좌표)는 ast.json 에서 기계적으로 읽고,
조건 · 부작용 · 시험 인용만 손으로 적는다(손으로 적은 좌표 0).
사용: python3 -I gen_flm.py <worktree>
"""
import json
import sys
from pathlib import Path

ROOT = Path(sys.argv[1])
BASE = ROOT / "openspec/changes/a216-common-exit-policy-selection-reaches-the-engine/analysis/function-logic"
GREEN = "PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`)"
NOTEST = "시험 없음"

B = {}  # dir -> spec

B["internal-console--console.handleoptimization"] = dict(
    role="`GET /optimization` 화면 조립. 카테고리 파싱 → config 의 공통 정책(`ExitPolicies.Load`) → 최적화 스냅숏(`Optimization.Read`) → "
         "정책 타일 `Selected` 계산(스냅숏 desired 우선, 비면 config) → 보호 상태 목록 → 렌더. 읽기 전용(쓰기 seam 호출 0).",
    a216="D4: 타일 `Selected` 를 config 값 한 함수로(B10·B11 인라인 식 제거), D4/D6: 세 값(스냅숏 desired · config · 실행 중 엔진 값 — "
         "`PositionPolicies.Runtime`)과 불일치 안내 두 개를 page 에 채움.",
    inputs=[
        ("`r.Method`", "GET · HEAD", "HTTP", "B1 → 405, 렌더 없음"),
        ("`category` 질의", "등록 카테고리 또는 빈 값", "`strategyopt.ParseCategory`", "B3 → 개요로 이동 + 경고, 동작 없음"),
        ("`c.opts.ExitPolicies`", "nil 또는 seam", "`cmd/tossctl/console.go:432`", "nil → config 값 없음(LegacyCurrent 영값)"),
        ("`c.opts.Optimization`", "nil 또는 commander", "`cmd/tossctl/console.go:433`", "nil → 스냅숏 영값, Read 오류 → `LifecycleErr`(B8)"),
        ("`c.opts.Protections`", "nil 또는 commander", "Options", "nil → 보호 절 미배선"),
    ],
    invariants="불변식: (1) 이 함수는 어떤 쓰기 seam 도 부르지 않음(AST calls 에 Save · Apply · Preview 없음). "
               "(2) 현재 `Selected` 는 스냅숏 desired 가 비지 않으면 그것이고 config 는 대체값일 뿐 — a216 이 뒤집는 지점(B10·B11).",
    branches={
        "B1": ("GET·HEAD 아님", "`Allow` 헤더", "return(71) 405 `읽기 전용 조회다`", NOTEST),
        "B2": ("`category` 질의가 빈 값", "known = true", "—", "`TestOptimizationDOMHasNoArbitraryInputAndSubmitsOnlyOwnerOptions`"),
        "B3": ("알 수 없는 카테고리", "`page.Warning`", "—", "`TestOptimizationUnknownCategoryFallsBackToOverviewWithoutMutation`"),
        "B4": ("`ExitPolicies` 배선됨", "`Load()` 호출(파일 읽기)", "—", "`TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior`"),
        "B5": ("`Load` 오류", "`LegacyLoadErr`", "—", "시험 없음(가짜 seam `fakeExitPolicySettings.Load` 는 오류를 못 냄)"),
        "B6": ("`Load` 성공", "`LegacyCurrent` = config 값", "—", "`TestOptimizationShowsExactlyThreePoliciesAndExternalBehavior`"),
        "B7": ("`Optimization` 배선됨", "`Read` 호출", "—", "`TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies`"),
        "B8": ("`Read` 오류", "`LifecycleErr`", "—", "`TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed`"),
        "B9": ("`Read` 성공", "Snapshot · Evidence · History · Audit · Fields", "—", "`TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies`"),
        "B10": ("등록 공통 정책 순회(3개)", "`page.Policies` 에 `Selected` 를 붙여 추가 — 선택 식 `Snapshot.Desired[\"exit.common-policy\"]`", "—",
                "`TestExitPresetsCompareInOneTable`"),
        "B11": ("스냅숏 desired 가 빈 값", "선택 = `LegacyCurrent.CommonPolicy`(config) — a216 D4 가 없애는 대체 갈래", "—",
                "`TestOptimizationShowsExactlySixCategoriesAndThreeOwnerPolicies`(가짜 스냅숏 desired 빈 값 — `optimization_lifecycle_test.go:32`). 스냅숏 desired 가 있는 쪽(거짓)을 단언하는 시험 없음"),
        "B12": ("`Protections` 배선됨", "`ProtectionWired`, `List` 호출", "—", "`TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox`"),
        "B13": ("`List` 오류", "`ProtectionLoadErr`", "—", "시험 없음(가짜 `fakeProtectionCommander.List` 는 늘 성공)"),
        "B14": ("`List` 성공", "`page.Protections`", "—", "`TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox`"),
    },
    calls=[
        ("`c.refuse`", "405 거절 화면", "반환값 없음", "AST 69"),
        ("`strategyopt.ParseCategory`", "카테고리 검증", "모르면 known=false(B3)", "AST 73"),
        ("`c.opts.ExitPolicies.Load`(생산 `consoleExitPolicySettings.Load` → `Service.LoadRawEngineExitPolicy`)", "config 의 `engine.exit_policy.common_policy` 원문(trim 없음)", "파일 없음 = 영값 nil, 파싱 실패 = 오류(B5), 재시도 없음", "AST 88 · `cmd/tossctl/exitpolicysettings.go:18-20` · `internal/config/exit_policy_io.go:11-30`"),
        ("`c.opts.Optimization.Read`", "스냅숏 · 레지스트리", "오류 = `LifecycleErr`(B8), 재시도 없음", "AST 96"),
        ("`optimizationFieldViews`", "필드 표시(effective 는 늘 descriptor 대체값 — evidence §6)", "오류 없음", "AST 105"),
        ("`exitpolicy.RegisteredCommonPolicies`", "타일 3개", "오류 없음", "AST 108"),
        ("`c.opts.Protections.List`", "브로커 보호 행", "오류 = `ProtectionLoadErr`(B13)", "AST 119"),
        ("`c.render`", "템플릿 `optimization`", "렌더 오류는 render 가 처리", "AST 126"),
    ],
    mutations="- 상태 변경 없음(읽기 전용). page 지역 값만 채움.\n- fallback: config 읽기 오류 → 오류 문구만 표시하고 타일 선택은 스냅숏 또는 빈 값(B5 뒤 B11 의 `LegacyCurrent` 는 영값).",
    safety="- Safe edit boundary: 정책 타일 선택 식(B10·B11)과 page 의 새 표시 값 채우기만. 카테고리 · 405 · 보호 절 · 렌더 갈래 무변경.\n"
           "- High-risk impact: yes(공통 익절 정책 선택 표시 — 운영자가 엔진 값으로 오인하는 표시). 주문 · 손절 판정 경로는 닿지 않음.\n"
           "- 시험 고정 주의: `TestExitPresetsCompareInOneTable` 이 버튼 문구 `현재 desired · 선택됨` 을 템플릿 원문으로 고정, "
           "`TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed` 는 Read 실패 시 `<form`·`<button` 0 을 요구(D5 버튼이 그때 나오면 안 됨).",
)

B["internal-console--console.handleoptimizationsave"] = dict(
    role="`POST /optimization/exit-policy`(라우트 `session0(mutating(...))` — 세션 · CSRF 는 라우트에서) 의 본체. 폼 모양 검증 → "
         "commander 배선 확인 → `action` 갈래: `apply`(capability 적용) · `rollback-preview` · 기본(preview).",
    a216="D2: `apply` 성공 뒤 결과 스냅숏 desired 의 `exit.common-policy` 가 config 와 다르면 `ExitPolicies.Save` 1회, "
         "D3: Save 실패를 redirect 안내에 적음, D5: 새 `action=sync-config` 갈래(스냅숏 desired 를 config 에 다시 쓰기).",
    inputs=[
        ("폼(`r.PostForm`)", "`validateOptimizationForm` 이 허용한 필드만", "브라우저", "B1 → 400, 아무것도 안 바뀜"),
        ("`c.opts.Optimization`", "non-nil", "Options", "B2 → 501, legacy seam 으로 우회 안 함"),
        ("`action`", "`apply` · `rollback-preview` · 빈 값", "폼", "그 밖의 값은 B1 에서 이미 400"),
        ("`capability` · `confirm`", "preview 가 발급한 opaque 값 · `yes`", "폼", "검사는 `Optimization.Apply` 안(B5)"),
    ],
    invariants="불변식: (1) 어느 갈래도 `c.opts.ExitPolicies.Save` 를 부르지 않음(AST calls 에 없음 — evidence §6) — a216 이 바꾸는 지점. "
               "(2) 확인 · capability · CAS 검사는 `Optimization.Apply` 안에 있고 이 함수는 그 결과만 봄.",
    branches={
        "B1": ("폼 검증 실패", "—", "return(191) 400 `최적화 요청 필드 거부`", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`"),
        "B2": ("`Optimization` nil", "—", "return(196) 501 `legacy config seam으로 우회하지 않았다`", "`TestOptimizationLifecycleUnwiredRefusesPOSTInsteadOfLegacyBypass`"),
        "B3": ("`action` 갈래 선택", "—", "—", "`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
        "B4": ("`apply`", "`Optimization.Apply`(스냅숏 DB 쓰기) → 303 redirect + notice(desired/effective v · audit)", "—",
               "`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
        "B5": ("`Apply` 오류", "`writeOptimizationApplyError`(425 · 412 등)", "return(205)", "`TestOptimizationApplyMapsCASConflictTo412WithoutRetry`"),
        "B6": ("`rollback-preview`", "`PreviewRollback` → preview 렌더", "—", "시험 없음(콘솔 시험에 `rollback-preview` 요청 0 — rg 확인)"),
        "B7": ("rollback 숫자 · 카테고리 파싱 실패", "—", "return(216) `ErrInvalidCandidate`", NOTEST),
        "B8": ("`PreviewRollback` 오류", "—", "return(223)", NOTEST),
        "B9": ("기본(preview)", "`Optimization.Preview` → preview 렌더", "—", "`TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave`"),
        "B10": ("base · 카테고리 · key · option 누락/파싱 실패", "—", "return(233) `ErrInvalidCandidate`", NOTEST),
        "B11": ("`Preview` 오류(서버 미등록 option 등)", "—", "return(241)", "`TestOptimizationLifecycleRejectsAClientInventedPolicy`"),
    },
    calls=[
        ("`validateOptimizationForm`", "필드 화이트리스트", "오류 = 400(B1)", "AST 188"),
        ("`c.opts.Optimization.Apply`", "capability 1회 적용(확인 · CAS · 3초 대기 검사 포함)", "오류 그대로 `writeOptimizationApplyError`, 재시도 없음", "AST 200"),
        ("`c.writeOptimizationApplyError`", "적용 오류 → 상태 코드", "—", "AST 204"),
        ("`c.redirectOptimization`", "303 + notice", "—", "AST 209"),
        ("`c.opts.Optimization.PreviewRollback`", "되돌리기 preview", "오류 = `writeOptimizationError`", "AST 218"),
        ("`c.opts.Optimization.Preview`", "서버 preset preview", "오류 = `writeOptimizationError`", "AST 235"),
        ("`c.renderOptimizationPreview`", "preview 화면", "—", "AST 225 · 243"),
    ],
    mutations="- 쓰기는 `Optimization.Apply` 한 곳(스냅숏 DB · `optimization_audit`). config 파일 · 파일 audit 쓰기 0.\n- fallback 없음 — 오류는 전부 거절 화면.",
    safety="- Safe edit boundary: `apply` 성공 뒤(B4 안, B5 통과 후)에만 config seam 호출을 더함, 새 `sync-config` 갈래는 switch 에 case 추가. "
           "B1 · B2 · rollback · preview 갈래 무변경.\n"
           "- High-risk impact: yes(공통 익절 정책이 config 에 저장되는 유일한 콘솔 경로가 됨 → 다음 엔진 기동의 신규 포지션 익절 정책). "
           "주문 · 손절 판정 경로 무편집.\n"
           "- 순서 불변식(design D2): Save 는 Apply 성공 뒤에만 — 확인 안 한 요청이 config 를 바꾸면 안 됨.",
)

B["internal-console--validateoptimizationform"] = dict(
    role="`/optimization/exit-policy` 폼의 모양 검증. `application/x-www-form-urlencoded` 만, `action` 은 0 또는 1개, action 별 필수 필드 집합과 "
         "정확히 같은 필드(각 1값)만 허용.",
    a216="D5 가 새 `action=sync-config` 를 쓰므로 switch 에 case 를 더해야 함(필수 `csrf` · `action` 만). 지금은 B11 default 가 400 으로 거절 — "
         "design · proposal Impact 목록에 없던 편집 대상.",
    inputs=[
        ("`Content-Type`", "`application/x-www-form-urlencoded`", "요청 헤더", "B1 → 오류"),
        ("`r.PostForm[\"action\"]`", "0 또는 1 값", "폼", "B2 → 중복 오류, 모르는 값 → B11"),
        ("나머지 필드", "action 별 필수 집합과 같고 각 1값", "폼", "B13 · B14 · B16 → 오류"),
    ],
    invariants="불변식: 허용 필드는 서버가 정한 집합뿐 — 모르는 필드 · 중복 · 누락은 commander 호출 전에 거절(`TestOptimizationRejectsUnexpectedAndDuplicateFields`). "
               "그래서 design §4.6 의 「브라우저가 값 필드를 보내도 무시」 는 이 함수 아래에서는 「400 거절」 이 됨.",
    branches={
        "B1": ("미디어 타입 파싱 실패 또는 다른 타입", "—", "return(250)", "`TestOptimizationRejectsMultipartBeforeReadingPollutedValues`"),
        "B2": ("`action` 값 둘 이상", "—", "return(254)", "시험 없음(중복 시험은 `base_version` 만 중복)"),
        "B3": ("`action` 값 하나", "action = 그 값", "—", "`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
        "B4": ("action 별 필수 집합 선택", "—", "—", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`"),
        "B5": ("빈 action(preview)", "—", "—", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`"),
        "B6": ("preview 필수 넷 추가", "required 갱신", "—", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`"),
        "B7": ("`apply`", "—", "—", "`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
        "B8": ("apply 필수 셋 추가", "required 갱신", "—", "`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
        "B9": ("`rollback-preview`", "—", "—", NOTEST),
        "B10": ("rollback 필수 넷 추가", "required 갱신", "—", NOTEST),
        "B11": ("그 밖의 action", "—", "return(275) `알 수 없는 action` — D5 전에는 `sync-config` 가 여기로 옴", "시험 없음(모르는 action 요청 시험 0)"),
        "B12": ("받은 필드 순회", "—", "—", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`"),
        "B13": ("필수가 아닌 필드", "—", "return(279)", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`(unexpected)"),
        "B14": ("필드 값이 1개가 아님", "—", "return(282)", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`(duplicate)"),
        "B15": ("필수 필드 순회", "—", "—", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`"),
        "B16": ("필수 필드 누락", "—", "return(287)", "`TestOptimizationRejectsUnexpectedAndDuplicateFields`(missing required)"),
    },
    calls=[
        ("`mime.ParseMediaType`", "Content-Type 검증", "오류 = 거절(B1)", "AST 248"),
        ("`errors.New` · `fmt.Errorf`", "거절 사유 문구", "—", "AST 250 · 254 · 275 · 279 · 282 · 287"),
    ],
    mutations="- 상태 변경 없음. 지역 `required` 사전만.\n- fallback 없음 — 모든 이상은 오류 반환.",
    safety="- Safe edit boundary: switch 에 `sync-config` case 하나(필수 `action` · `csrf`). 기존 세 case · 필드 순회 · 거절 문구 무변경.\n"
           "- High-risk impact: 간접(새 쓰기 갈래의 입구). 필드 화이트리스트 원칙 유지 — sync-config 는 값 필드를 받지 않음.",
)

B["internal-console--console.commonpolicysummary"] = dict(
    role="설정 「전략」 탭 진입점(`strategyEntries`, settings_tabs.go:215)의 최적화 요약 한 줄. 스냅숏 desired 와 config 를 읽어 "
         "`selectedCommonPolicy` 로 고른 값을 문장으로.",
    a216="D4: 화면 타일과 **같은 한 함수**로 config 값을 현재 선택으로 — 스냅숏 읽기(B2~B4)와 「둘 다 nil」 조건(B1)의 의미가 바뀜.",
    inputs=[
        ("`c.opts.ExitPolicies` · `c.opts.Optimization`", "nil 또는 seam", "Options", "둘 다 nil → B1 「미배선」"),
        ("스냅숏 desired", "키 `exit.common-policy`", "`Optimization.Read`", "읽기 실패 → B4 「읽지 못함」"),
        ("config 값", "등록 ID 또는 빈 값", "`ExitPolicies.Load`", "읽기 실패 → B6 「읽지 못함」"),
    ],
    invariants="불변식(현재): 요약의 선택 = `selectedCommonPolicy(desired, legacy)` = 스냅숏 desired 우선. 주석(settings_tabs.go:229-230 · 257-258)은 "
               "화면과 같은 식이라고 적지만 화면(`handleOptimization` B10·B11)은 이 함수를 부르지 않고 식을 복사함(evidence §6).",
    branches={
        "B1": ("두 seam 다 nil", "—", "return(233) 「미배선 — …」", "`TestTheEntryPointsCarryTheTargetsCurrentLine`(fullSettingsHarness 는 두 seam 미배선 — 요약이 빈 값이 아님만 단언)"),
        "B2": ("`Optimization` 배선됨", "`Read` 호출", "—", NOTEST),
        "B3": ("`Read` 성공", "desired = 스냅숏 desired", "—", NOTEST),
        "B4": ("`Read` 실패", "—", "return(240) 「읽지 못함 — …」", NOTEST),
        "B5": ("`ExitPolicies` 배선됨", "`Load` 호출", "—", NOTEST),
        "B6": ("`Load` 실패", "—", "return(247) 「읽지 못함 — …」", NOTEST),
        "B7": ("선택 값 있음", "—", "return(252) 「공통 익절 정책 <ID>」(없으면 254 「미지정」)", NOTEST),
    },
    calls=[
        ("`c.opts.Optimization.Read`", "스냅숏 desired", "오류 = 문구 반환(B4)", "AST 237"),
        ("`c.opts.ExitPolicies.Load`", "config 값", "오류 = 문구 반환(B6)", "AST 245"),
        ("`selectedCommonPolicy`", "선택 식", "오류 없음", "AST 251"),
    ],
    mutations="- 상태 변경 없음.\n- fallback: 스냅숏 desired 가 비면 config(선택 식 안).",
    safety="- Safe edit boundary: 선택 값의 출처만(config). 문구 · 미배선 · 읽기 실패 문구 형태는 유지 권장.\n"
           "- High-risk impact: 표시 전용(설정 탭 요약). 쓰기 · 엔진 경로 없음. 이 문구를 단언하는 시험 0(rg `공통 익절 정책` · `commonPolicySummary`).",
)

B["internal-console--selectedcommonpolicy"] = dict(
    role="공통 정책 「현재 선택」 식. 스냅숏 desired 의 `exit.common-policy` 가 비지 않으면 그것, 아니면 config(legacy) 값.",
    a216="D4: config 값을 현재 선택으로 하는 한 함수로 바꾸거나(시그니처 변경) 새 함수로 대체 — 삭제 · 교체도 gate ⑤ 가 base 증거를 계속 요구함.",
    inputs=[
        ("`desired`", "스냅숏 desired 사전(nil 가능)", "`Optimization.Read`", "nil 사전 조회는 빈 값"),
        ("`legacy`", "config 의 공통 정책 원문", "`ExitPolicies.Load`", "—"),
    ],
    invariants="불변식(현재): 스냅숏 desired 가 config 를 이김 — 엔진이 읽는 값(config)과 화면이 갈리는 원인(evidence §6 표).",
    branches={
        "B1": ("스냅숏 desired 가 빈 값이 아님", "—", "return(261) desired(아니면 263 legacy)", "시험 없음(호출자 `commonPolicySummary` B7 을 지나는 시험 0)"),
    },
    calls=[],
    mutations="- 상태 변경 없음, 순수 함수.\n- fallback: desired 가 비면 legacy.",
    safety="- Safe edit boundary: 선택 우선순위.\n- High-risk impact: 표시 전용. 생산 호출자 1(`commonPolicySummary`, CodeGraph `callers selectedCommonPolicy` — `analysis/codegraph-callers.txt`).",
)

B["internal-app-engine--positionpolicycommandservice.runtime"] = dict(
    role="엔진의 읽기 전용 runtime RPC(`/v1/runtime`, `StartPositionPolicyRuntimeServer` — cmd/tossctl/engine.go:318)가 돌려주는 값. "
         "기동 때 고정된 adoption 설정과 reconcile 차단 목록 projection 을 `ManagementRuntime` 으로.",
    a216="D6: `ManagementRuntime` 에 공통 정책 필드를 더하고 이미 가진 `s.commonPolicy`(기동 config 값, position_policy_command.go:107)를 채움.",
    inputs=[
        ("`s.adoption`", "기동 config 의 adoption 블록", "`NewPositionPolicyCommandService`(:105)", "—"),
        ("`s.blocks`", "nil 또는 reconcile tracker", "`ectx.Reconcile`(:106)", "nil → 빈 Blocks(B1)"),
        ("`s.commonPolicy`", "기동 config 의 공통 정책(trim)", "`NewPositionPolicyCommandService`(:107)", "현재 노출 안 함 — a216 D6"),
    ],
    invariants="불변식: 계좌 식별자 · 해제 capability 를 싣지 않음(주석 :117-120 — `NewReconcileBlock` 인자에 `block.Account` 없음, AST 134-136). 값은 엔진 인스턴스 수명 동안 불변(adoption · commonPolicy).",
    branches={
        "B1": ("`s.blocks` nil", "—", "return(131) 빈 Blocks", "시험 없음(서비스 직접 시험은 blocks 를 늘 줌)"),
        "B2": ("차단 목록 순회", "`Blocks` 에 sanitize 된 행 추가(계좌 제외)", "return(138)", "`TestPositionPolicyRuntimeReturnsStartupEffectiveAndSanitizedBlocks`"),
    },
    calls=[
        ("`positionpolicy.NewAdoptionSettings`", "adoption 설정 정규화(심볼 정렬 · 사유 sanitize)", "오류 없음", "AST 123"),
        ("`s.blocks.Blocks`", "reconcile 차단 목록 사본", "오류 없음", "AST 133"),
        ("`positionpolicy.NewReconcileBlock`", "행 sanitize", "오류 없음", "AST 134"),
    ],
    mutations="- 상태 변경 없음(읽기). 반환 값만 조립.\n- fallback: blocks nil → 빈 목록.",
    safety="- Safe edit boundary: 반환 struct 에 필드 하나 채우기. 판정 · 주문 · 손절 경로 무접촉(이 함수는 RPC 읽기 전용).\n"
           "- High-risk impact: 낮음(엔진 쪽은 읽기 노출만). 단 콘솔 디코더(`positionpolicyrpc/runtime.go:147`)는 모르는 필드를 허용하고 빠진 필드를 영값으로 둠 → "
           "옛 엔진 + 새 콘솔이면 필드가 빈 값 = RATCHET 과 구분 불가(edit-surface §5 보고).",
)


def main() -> None:
    for name, spec in B.items():
        d = BASE / name
        ast = json.loads((d / "ast.json").read_text())
        src = ast["file"]
        q = f"{ast['receiver']}.{ast['function']}" if ast.get("receiver") else ast["function"]
        s, e = ast["start"]["line"], ast["end"]["line"]
        brs = ast.get("branches") or []
        rets = ", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in (ast.get("returns") or []))
        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        assert set(anchors) == set(spec["branches"]), (name, set(anchors) ^ set(spec["branches"]))
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{src}` ({s}-{e})",
               f"- Qualified: `{q}`",
               f"- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` {ast['source_sha256'][:16]}…)",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(ast.get('returns') or [])} · calls {len(ast.get('calls') or [])}",
               "- Risk scan: `risk-pattern-report.md`", "",
               f"**역할.** {spec['role']}", "",
               f"**a216 편집 예정(design).** {spec['a216']}", "",
               "## Inputs and invariants", "",
               "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in spec["inputs"]]
        flm += ["", spec["invariants"], "", "## Branches and early returns", "",
                f"Exact AST return positions: {rets}", "",
                "| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |",
                "|---|---|---|---|---|---|"]
        for b in brs:
            cond, mut, ret, test = spec["branches"][b["id"]]
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | {cond} | {mut} | {ret} | {test} |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in spec["calls"]] or ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "", spec["mutations"], "",
                "## Safety conclusion", "", spec["safety"], ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{src}` ({s}-{e}) — 편집 전 판. AST branches {len(brs)}.",
               "- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 돌린 원문(`analysis/flm-preedit-tests.txt`).",
               "- a216 의 새 시험(design §4 의 1~9)은 3.1 RED 에서 이 표에 더한다.", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            cond, _, _, test = spec["branches"][b["id"]]
            has = "`Test" in test
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | {cond} | {test} | 해당 없음(편집 전) | {GREEN if has else '—'} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")
        print(name, len(brs))


if __name__ == "__main__":
    main()
