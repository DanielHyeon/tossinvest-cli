#!/usr/bin/env python3
"""a217 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(gen_flm_preedit.py 를 기계 변환한 판 — 역할 · 입력 · 불변식 문장은 같은 T 표).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage.json(커버리지로 잰 분기별 시험)으로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · a217 편집 예정 ·
입력 · 불변식 · 안전 결론 문장뿐.
사용: python3 -I gen_flm_preedit.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_preedit.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a217-reapply-policy-to-open-positions"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a217 GREEN, HEAD `" + subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip() + "` + 작업 트리)"
RED = {m.group(1) for name in ("tdd/red.txt", "tdd/red-r1.txt")
       for m in re.finditer(r"--- FAIL: (Test\w+)", (BASE / name).read_text(encoding="utf-8"))}

# (파일, 함수, 역할, a217 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/journal/position_policy.go", "Journal.ApplyPositionPolicy",
     "정책 명령 하나를 한 쓰기 tx 로 적용: 요청 검증 → lifecycle 행 읽기 → generation/version CAS → `previewPositionPolicy` 재평가 → READOPT 면 exit state 재설정 + 새 generation INSERT, 첫 명령이면 INSERT, 아니면 version CAS UPDATE → 감사 INSERT → commit.",
     "D2: REAPPLY 갈래 하나 추가(새 함수 · 새 파일로 exit state UPDATE + `REAPPLIED` 이벤트를 같은 tx 에서), 기존 갈래 무편집이 목표. D5: 쓰기 tx 안에서 preview 때 본 exit 진행 값과 현재 행 비교(edit-surface §8-2 결정 대기).",
     [("`req`", "`Request.Validate` 통과", "콘솔 token → 엔진 서비스", "B1 → ErrInvalidRequest, 쓰기 없음"),
      ("lifecycle 행", "generation/version 이 요청과 같음", "`positionPolicyTx`", "B4 → ErrVersionMismatch"),
      ("exit_states 행", "READOPT 만 다시 씀", "`resetExitStateForReadoptTx`", "B8 → 오류, 롤백")],
     "불변식: lifecycle · exit state · 감사 행은 한 tx(B20 commit 하나). 실패 경로는 전부 `defer tx.Rollback()`. generation 은 READOPT 만 +1.",
     "- Safe edit boundary: B6 옆 새 REAPPLY 갈래 하나. B7-B14 · 감사 · commit 무편집.\n- High-risk impact: yes(원장 · 손절 보호선 경로)."),
    ("internal/journal/position_policy.go", "previewPositionPolicy",
     "쓰기 없는 순수 판정: CAS · CLOSING/미체결 exit(RELEASE/READOPT 만 거부) · 포지션 상태 · 명령별 after 계산.",
     "D1: REAPPLY 를 B3 의 미체결 exit/CLOSING 거부에 포함, B8 switch 에 REAPPLY case(편입 provenance · MANAGED · LADDER · 대상 ≠ 현재 · 등록 정책).",
     [("`current`", "lifecycle + exit 요약 State", "`positionPolicyTx`", "—"),
      ("`req.Action`", "OVERRIDE · INHERIT · RELEASE · READOPT", "Request", "B20 default → ErrInvalidRequest")],
     "불변식: 쓰기 없음. OVERRIDE/INHERIT 은 미체결 exit 를 통과시킴(B3 은 RELEASE/READOPT 만).",
     "- Safe edit boundary: B3 조건과 B8 switch 의 새 case.\n- High-risk impact: yes(거부 판정 — 미체결 청산 중 정책 교체 금지)."),
    ("internal/journal/exit_state.go", "Journal.recordExitJudgementTx",
     "엔진 판정 하나를 한 tx 로 기록: 입력 검증 → 행 읽기 → floor 비교(floor 후보만) → 완료 · generation · lifecycle 확인 → 중복 decision → (스냅숏 경로) 회복 선택 · (legacy) 단조 → exit_states UPDATE(스냅숏 경로는 policy 열까지) → 무장 → 이벤트 → commit.",
     "D5: 판정의 정책 identity ≠ 현재 행 identity 면 거부하는 갈래(edit-surface (나) — 실험에서 기존 가드 없음, 늦은 판정이 정책을 되돌리고 보호선을 70700→70000 으로 내림).",
     [("`judgement.Provenance.Policy`", "판정 스냅숏의 정책 identity", "엔진 `ExitObserver.record`", "현재 행과 비교 안 함(편집 전)"),
      ("`judgement.LifecycleGeneration`", "현재 exit · lifecycle generation", "엔진", "B20 · B24 → ErrExitLifecycleStale"),
      ("exit_states 행", "`scanExitProgress`(policy identity 열 없음)", "tx 안 읽기", "B11 → 오류")],
     "불변식: 쓰기는 한 tx. 스냅숏 경로는 `SelectRecoverySnapshot` 이 고른 후보를 통째로 씀(B44, policy 열 포함). legacy 경로만 notBelow(B29-B31).",
     "- Safe edit boundary: B11 뒤 · B44 앞에 identity 비교 갈래 하나. 회복 선택 · floor · 무장 갈래 무편집.\n- High-risk impact: yes(손절 보호선 · 판정 기록)."),
    ("internal/journal/exit_snapshot.go", "Journal.OpenExitStateResults",
     "엔진 작업 집합의 원천: 계정의 미완료 · 현재 MANAGED generation exit 행을 SELECT 한 번으로 읽음(`currentManagedExitLifecycle` 술어).",
     "M2 권고안(ii): 같은 SELECT 에 현재 lifecycle version 열을 더해(별칭 e 가 있는 유일한 엔진 경로) ExitState 의 새 필드로 넘김 — 다른 6 사용처 무편집.",
     [("`accountRef`", "계정", "엔진", "B1 → 오류")],
     "불변식: 한 SELECT(같은 스냅숏)로 행과 술어를 읽음.",
     "- Safe edit boundary: SELECT 열 하나 · scan 감싸개.\n- High-risk impact: yes(엔진 작업 집합)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.record",
     "판정 스냅숏으로 ExitJudgement 를 만들고(Provenance · LifecycleGeneration) 청소 · 무장 결정 뒤 RecordExitJudgementResult → 무장되면 제출.",
     "M2: 판정 구조체에 읽은 lifecycle version 을 실음(구조체 리터럴 한 필드). 거부 오류는 기존처럼 B16 으로 cycle.Err(경보 · 래치 없음).",
     [("`m.state`", "주기 시작에 읽은 ExitState", "workingSet", "—")],
     "불변식: 기록이 제출보다 먼저(크래시 계약). 기록 실패면 제출 없음.",
     "- Safe edit boundary: judgement 리터럴의 필드 하나.\n- High-risk impact: yes(손절 판정 기록 · 제출)."),
    # 2.1 추가(구현자, 2026-12-03): design §10 G1 · §9 구현에 새로 필요한 편집 함수 2 개.
    ("internal/journal/position_policy.go", "Journal.PreviewPositionPolicy",
     "쓰기 없는 preview: 요청 검증 → 현재 lifecycle State 읽기 → `previewPositionPolicy` 순수 판정.",
     "D4 · D7 · M3: REAPPLY 면 exit 행을 읽어 현재/새 보호선 · 새 rung · 하향 가능 여부 · 관측가 경고 · exit 진행 기대값을 Preview 에 붙임(새 함수 호출 한 갈래).",
     [("`req`", "`Request.Validate` 통과", "엔진 서비스", "B1 → ErrInvalidRequest"),
      ("lifecycle State", "positionPolicyTx 읽기", "`j.PositionPolicy`", "B2 → 오류")],
     "불변식: 쓰기 없음.",
     "- Safe edit boundary: 마지막 반환 앞 REAPPLY 갈래 하나.\n- High-risk impact: yes(보호선 preview — 승인 근거)."),
    ("internal/journal/apply_hook.go", "Journal.ExitState",
     "포지션 하나의 exit 행을 `exitStateSelect` 로 읽음. 엔진 openState 경로(`OpenExitState` · `OpenAdoptedExitState` 끝)가 판정 입력으로 씀.",
     "G1: openState 경로도 lifecycle version 을 갖도록 version 열을 더한 SELECT · scan 감싸개로 읽음(분기 없음).",
     [("`positionID`", "문자열", "호출자", "scan 오류 반환")],
     "불변식: 읽기 전용.",
     "- Safe edit boundary: SELECT · scan 한 줄.\n- High-risk impact: yes(판정 입력 행)."),
    ("internal/journal/position_policy.go", "Journal.PositionPolicyAudit",
     "position_policy_events 를 id 순으로 읽음(생산 호출자 0, 시험만).",
     "M4 (c): 동반 표 `position_policy_reapply_events` 를 합쳐 읽음(edit-surface §9 결론이 (c) 일 때).",
     [("`positionID`", "문자열", "호출자", "B1 → 오류")],
     "불변식: 읽기 전용.",
     "- Safe edit boundary: SELECT 합치기.\n- High-risk impact: no(감사 표시)."),
    ("internal/journal/schema_test.go", "TestSchemaTablesAndColumns",
     "저널의 모든 표 이름 · 주요 열을 고정하는 schema census 시험.",
     "M4 (c): 표 목록에 `position_policy_reapply_events` 추가.",
     [("새 저널", "현재 SchemaVersion", "openTestJournal", "—")], "불변식: 시험 함수.",
     "- Safe edit boundary: 표 이름 목록.\n- High-risk impact: no."),
    ("internal/positionpolicy/model.go", "Request.Validate",
     "명령 요청의 서버 정의 모양 검증: 위치 · generation · version, actor, action/reason 쌍, 정책 ID(OVERRIDE 만), 시각, READOPT 관측.",
     "D1 · D4: REAPPLY action/reason 쌍, REAPPLY 의 정책 ID(등록 3 개), 하향 플래그는 REAPPLY 만.",
     [("`r.Action`", "4 enum", "콘솔 token", "B3 → ErrInvalidRequest"),
      ("`r.PolicyID`", "OVERRIDE 만 등록 정책", "콘솔 token", "B6 · B7 → ErrInvalidRequest")],
     "불변식: 자유 문자열 actor/reason 거부, READOPT 관측은 엔진만 채움.",
     "- Safe edit boundary: action 표 · 정책 ID 갈래.\n- High-risk impact: yes(명령 경계 검증)."),
    ("internal/positionpolicy/model.go", "State.EffectiveLabel",
     "effective 정책 표시 문구. 빈 값이면 「공통 정책 상속」.",
     "D7: 빈 값 → 「저장된 정책 없음」.",
     [("`s.EffectivePolicyID`", "exit_states.policy_id 또는 빈 값", "scanPositionPolicyScope", "—")],
     "불변식: 표시 전용.",
     "- Safe edit boundary: 빈 값 문구.\n- High-risk impact: no(표시)."),
    ("internal/app/engine/position_policy_command.go", "PositionPolicyCommandService.Apply",
     "1 회용 capability 검증 → 위험 명령(RELEASE/READOPT) 확인 체크 → capability 소비 → 현재 State == preview before → journal 적용 → 결과 == preview after.",
     "D4: 하향 REAPPLY 도 B2 확인 체크 대상. (B6 은 commit 뒤 비교라 D5 의 「아무것도 안 씀」은 journal tx 안 비교로 — edit-surface §8-2.)",
     [("`apply.Capability`", "발급된 1 회용 token", "콘솔", "B1 → capability 오류"),
      ("`apply.Confirmed`", "체크박스", "콘솔", "B2 → ErrConfirmationRequired, 미소비")],
     "불변식: 확인 누락은 capability 를 소비하지 않음, 그 뒤 실패는 소비.",
     "- Safe edit boundary: B2 조건식.\n- High-risk impact: yes(위험 명령 확인)."),
    ("internal/app/engine/position_policy_command.go", "PositionPolicyCommandService.issueCapability",
     "preview 결과로 1 회용 capability 발급(만료 정리 · 개수 상한 · 난수 · RELEASE/READOPT 는 notBefore +3 초).",
     "D4: 하향 REAPPLY 도 notBefore +3 초(B6).",
     [("`req.Action`", "enum", "prepare 된 요청", "—")],
     "불변식: capability 는 요청 · before · after 를 묶음(브라우저는 범위를 못 바꿈).",
     "- Safe edit boundary: B6 조건식.\n- High-risk impact: yes(위험 명령 대기)."),
    ("internal/console/position_policy.go", "Console.handlePositionManagement",
     "`/position-management` 화면 조립: 편입 설정 · 대사 차단 · exit 줄 · 격리 · 행마다 정책 버튼(B21-B25).",
     "D7: MANAGED 편입 행만 REAPPLY 버튼(현재 effective 제외), 엔진 진입 행 정책 버튼 0 · 안내 문구, OVERRIDE · INHERIT 버튼 제거. 직접 시계 호출 추가 금지(a111 시험).",
     [("`state`", "PositionPolicies 목록", "엔진 RPC", "B5-B7")],
     "불변식: 읽기 전용 화면, 버튼은 서명 token 만.",
     "- Safe edit boundary: B21-B25 버튼 갈래.\n- High-risk impact: 간접(운영자가 누를 명령 노출)."),
    ("internal/console/position_policy.go", "reasonForPolicyAction",
     "action → 서버 정의 reason 표. token 서명 · 검증(`verifyPositionPolicyToken`)이 이 표로 action/reason 쌍을 맞춤.",
     "REAPPLY → OPERATOR_POLICY_REAPPLY 한 줄.",
     [("`action`", "enum", "호출자", "모르는 값은 빈 reason")],
     "불변식: 순수 함수.",
     "- Safe edit boundary: 표 항목 추가.\n- High-risk impact: no."),
    ("internal/console/position_policy.go", "Console.handlePositionPolicyPreview",
     "선택 token 검증 → 엔진 Preview → capability 확인 → preview 화면(위험 명령이면 3 초 · 체크박스).",
     "D4 · D7: 하향 REAPPLY 를 위험(danger) 갈래로, REAPPLY preview 정보(현재/새 정책 · 보호선 · rung · 경고) 전달.",
     [("`action_token`", "서명된 선택 token", "화면", "B2 → 403")],
     "불변식: 자유 입력 없음.",
     "- Safe edit boundary: danger 식(L381) · page 필드.\n- High-risk impact: 간접."),
    ("internal/positionpolicy/model_test.go", "TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance",
     "빈 desired/effective 문구가 둘 다 「공통 정책 상속」임을 고정하는 시험.",
     "D7: effective 단언을 「저장된 정책 없음」으로(desired 는 그대로).",
     [("`State{}`", "빈 State", "시험", "—")], "불변식: 시험 함수.",
     "- Safe edit boundary: effective 기대 문구.\n- High-risk impact: no."),
    ("internal/console/position_policy_test.go", "TestPositionManagementOffersReleaseOnlyForExternalAdoption",
     "엔진 진입 행은 정책 버튼은 있고 해제는 없음, 편입 행은 해제 있음을 고정.",
     "D7: 엔진 진입 하위 시험의 「균형형」 요구를 「정책 버튼 없음 + 안내 문구」로.",
     [("픽스처 State", "managedPolicyState", "시험", "—")], "불변식: 시험 함수.",
     "- Safe edit boundary: 엔진 진입 하위 시험 기대값.\n- High-risk impact: no."),
    ("internal/console/position_policy_test.go", "TestPositionPolicyStaleReturns412AndNeverRetries",
     "version 충돌이 412 이고 재시도 없음을 고정. 「균형형」 OVERRIDE 버튼 token 으로 진행.",
     "D7: OVERRIDE 버튼이 없어지므로 다른 버튼(REAPPLY) token 으로 진행하게 바꿈 — 단언(412 · 재시도 1 회) 그대로.",
     [("픽스처 State", "편입 · effective BALANCED", "시험", "—")], "불변식: 시험 함수.",
     "- Safe edit boundary: 버튼 라벨.\n- High-risk impact: no."),
    ("internal/console/position_policy_test.go", "TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply",
     "apply 가 엔진 capability 만 운반하고 일반 변경엔 3 초 문구가 없음을 고정. 「균형형」 token 으로 진행.",
     "D7: 버튼 라벨을 REAPPLY 로 — 하향 아닌 REAPPLY 는 일반 변경(3 초 없음)이므로 단언 그대로.",
     [("픽스처 State", "편입 · effective BALANCED", "시험", "—")], "불변식: 시험 함수.",
     "- Safe edit boundary: 버튼 라벨.\n- High-risk impact: no."),
]

# 4.4 구현 리뷰 r1 R3 처분(Manager 2026-12-03)으로 새로 편집한 기존 함수 3 개 — 사후 번들(편집 뒤 생성, review.md 에 기록).
T += [
    ("internal/app/engine/position_policy_transport.go", "writePositionPolicyRPCError",
     "엔진 RPC 오류를 상태 코드 · 코드 문자열로 바꿈(errors.Is 순서대로 첫 일치).",
     "R3: 하향 확인 누락(`ErrLowerProtectionConfirmationRequired`)을 일반 확인 갈래보다 먼저 `lower_confirmation_required` 로.",
     [("`err`", "명령 오류", "서비스", "모르는 오류 → 500 internal")],
     "불변식: 응답 본문은 code · message 뿐.",
     "- Safe edit boundary: switch case 하나.\n- High-risk impact: no(오류 표기)."),
    ("internal/positionpolicyrpc/client.go", "decodeRemoteError",
     "엔진 RPC 오류 코드를 positionpolicy sentinel 로 되돌림(메시지는 덧붙임).",
     "R3: `lower_confirmation_required` → `ErrLowerProtectionConfirmationRequired`(일반 확인 오류를 감쌈) 맵 한 줄.",
     [("`remote.Code`", "알려진 코드", "엔진 응답", "모르는 코드 → remote failure")],
     "불변식: 쓰기 없음.",
     "- Safe edit boundary: 맵 항목 하나.\n- High-risk impact: no(오류 표기)."),
    ("internal/console/position_policy.go", "Console.writePositionPolicyError",
     "정책 명령 오류를 운영자 문구 · 상태 코드로 바꿈.",
     "R3: 하향 확인 누락 전용 문구 갈래를 일반 확인 갈래 앞에.",
     [("`err`", "명령 오류", "엔진 RPC", "default → 400 + 원문")],
     "불변식: 아무것도 쓰지 않았다는 문장을 유지.",
     "- Safe edit boundary: switch case 하나.\n- High-risk impact: no(문구)."),
]


# 3.3: 편집 후 판의 「a217 편집」 문장 — 실제로 바꾼 것(설계 표의 편집 예정 문장을 대체). 역할 · 입력 · 불변식은 위 T 그대로.
DONE = {
    "Journal.ApplyPositionPolicy": "lifecycle 쓰기 · `position_policy_after_state` hook 뒤 `if req.Action == ActionReapply` 조기 반환 한 갈래 → `finishReapplyTx`(새 파일 a217_reapply.go: exit 행 재확인 · 기대값 비교 · 계획 · exit UPDATE · REAPPLIED · 동반 감사 · commit). 기존 갈래 무편집.",
    "previewPositionPolicy": "미체결 exit/CLOSING 거부 조건에 REAPPLY 를 더하고, switch 에 REAPPLY case(편입 provenance · MANAGED, desired = effective = 대상). exit 행 판정은 PlanReapply 가 함.",
    "Journal.PreviewPositionPolicy": "previewPositionPolicy 뒤 REAPPLY 면 `previewReapply`(새 파일)로 exit 행을 읽어 Preview.Reapply 를 붙이는 갈래 하나.",
    "Journal.recordExitJudgementTx": "M2: lifecycle SELECT 에 version 을 더하고(행 없음 = 0), generation 검사 바로 뒤에 `judgement.LifecycleVersion != nil && *… != 현재` 면 ErrExitLifecycleStale 로 거부하는 갈래 하나.",
    "Journal.OpenExitStateResults": "M7: SELECT 를 `exitStateVersionedSelect`(별칭 e · 최신 lifecycle version 열)로, scan 을 `scanVersionedExitStateResult` 로.",
    "Journal.ExitState": "G1: 같은 versioned SELECT · scan 감싸개로 읽어 openState 경로 판정도 version 을 가짐(분기 없음).",
    "Journal.PositionPolicyAudit": "M7: 기존 표(id 순) 다음 동반 표(id 순)를 UNION ALL 로 붙여 읽음(시간순 병합은 issues.md).",
    "TestSchemaTablesAndColumns": "표 목록에 `position_policy_reapply_events` 한 줄.",
    "Request.Validate": "REAPPLY action/reason 쌍, REAPPLY 만 사본 포함 대상(`IsReapplyTarget`), Reapply 필드는 REAPPLY 만.",
    "State.EffectiveLabel": "빈 effective → 「저장된 정책 없음」.",
    "PositionPolicyCommandService.Apply": "확인 필수 조건에 `grant.request.LowersProtection()`(하향 REAPPLY) 추가, 하향이면 하향 전용 확인 오류(R3).",
    "PositionPolicyCommandService.issueCapability": "3 초 지연 조건에 `req.LowersProtection()` 추가, 저장 요청을 `bindReapplyExpectation(req, preview)`(새 파일)로 — preview 의 exit 진행 값 결속(M3).",
    "ExitObserver.record": "ExitJudgement 리터럴에 `LifecycleVersion: &m.state.LifecycleVersion` 한 필드(늘 non-nil).",
    "Console.handlePositionManagement": "행 action 블록: INHERIT · OVERRIDE 버튼 제거, `c.reapplyActions`(새 파일)로 REAPPLY 버튼 · 사유 줄, RELEASE 는 그대로.",
    "reasonForPolicyAction": "REAPPLY → OPERATOR_POLICY_REAPPLY 한 줄.",
    "TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance": "뒤집힘(D7): 빈 effective 기대값 「저장된 정책 없음」.",
    "TestPositionManagementOffersReleaseOnlyForExternalAdoption": "뒤집힘(D7): 엔진 진입 하위 시험 — 정책 버튼 0 · 「개시 때 정한 정책으로 끝까지 관리됨」.",
    "TestPositionPolicyStaleReturns412AndNeverRetries": "뒤집힘(D7): OVERRIDE 버튼 대신 합성 저널 편입 행의 REAPPLY 버튼으로 412 · 무재시도를 잼.",
    "TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply": "뒤집힘(D7): REAPPLY 버튼(하향 없음)으로 불투명 capability 만 실림을 잼.",
    "Console.handlePositionPolicyPreview": "page 를 변수로 만들고 REAPPLY 면 `c.withReapplyLowerChoice`(새 파일)로 하향 capability 를 별도 preview 로 받아 붙임.",
}
T = [(f, fn, role, DONE.get(fn, plan), inputs, inv, safety) for f, fn, role, plan, inputs, inv, safety in T]


def slug(value: str) -> str:
    return re.sub(r"[^a-z0-9._-]+", "-", value.lower()).strip("-")


def bundle_dir(file: str, func: str) -> Path:
    return FLM / f"{slug(Path(file).parent.as_posix().replace('/', '-'))}--{slug(func)}"


def do_ast(logicmap: str) -> None:
    for file, func, *_ in T:
        d = bundle_dir(file, func)
        d.mkdir(parents=True, exist_ok=True)
        out = subprocess.run([logicmap, "--file", file, "--func", func], cwd=ROOT, capture_output=True, text=True, check=True)
        (d / "ast.json").write_text(out.stdout, encoding="utf-8")
        subprocess.run([sys.executable, "-I", "tools/logic-map/risk_pattern_report.py", file, "--output", str(d / "risk-pattern-report.md")],
                       cwd=ROOT, check=True)
        print(d.name)


def esc(text: str) -> str:
    return text.replace("|", "\\|").replace("`", "'")


def short(key: str) -> str:
    return "`" + key.split(":", 1)[1] + "`"


def do_render() -> None:
    cov = json.loads((BASE / "harness/btm-coverage-post.json").read_text())
    for file, func, role, plan, inputs, invariant, safety in T:
        d = bundle_dir(file, func)
        ast = json.loads((d / "ast.json").read_text())
        src = (ROOT / file).read_text(encoding="utf-8").splitlines()
        q = f"{ast['receiver']}.{ast['function']}" if ast.get("receiver") else ast["function"]
        s, e = ast["start"]["line"], ast["end"]["line"]
        brs = ast.get("branches") or []
        rets = ast.get("returns") or []
        calls = ast.get("calls") or []
        test_fn = file.endswith("_test.go")
        rows = cov.get(d.name, {})
        lines_sorted = sorted(b["at"]["line"] for b in brs)

        def ret_after(line: int) -> str:
            nxt = [x for x in lines_sorted if x > line]
            bound = nxt[0] if nxt else e + 1
            found = [r["at"]["line"] for r in rets if line <= r["at"]["line"] < bound]
            return f"return(L{found[0]})" if found else "—"

        def red_for(bid: str) -> str:
            if test_fn:
                return "해당 없음(시험 함수)"
            names = [k.split(":", 1)[1] for k in rows.get(bid, {"taken": []})["taken"]]
            hit = [n for n in names if n in RED]
            return f"FAIL(red.txt): `{hit[0]}`" + (f" 외 {len(hit) - 1}" if len(hit) > 1 else "") if hit else "—(기존 동작 · RED 대상 아님)"

        def tests_for(bid: str) -> tuple[str, str]:
            if test_fn:
                return ("자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐", "해당 없음(시험 함수)")
            r = rows.get(bid, {"taken": [], "reached": []})
            if r["taken"]:
                names = ", ".join(short(k) for k in r["taken"][:2])
                more = f" 외 {len(r['taken']) - 2}" if len(r["taken"]) > 2 else ""
                return (f"taken: {names}{more}", "PASS · taken(커버리지)")
            if r["reached"]:
                names = ", ".join(short(k) for k in r["reached"][:2])
                return (f"시험 없음(본문 미실행) — 조건만 평가: {names}", "—")
            return ("시험 없음(후보 시험 중 이 분기에 닿는 것 0)", "—")

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a217 편집(반영 — design 근거).** {plan}", "",
               "## Inputs and invariants", "",
               "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in inputs]
        flm += ["", invariant, "", "## Branches and early returns", "",
                "Exact AST return positions: " + ", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in rets), "",
                "| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |",
                "|---|---|---|---|---|---|"]
        for b in brs:
            cond = esc(src[b["at"]["line"] - 1].strip())
            test, _ = tests_for(b["id"])
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{cond}` | 원문 참조(편집 후) | {ret_after(b['at']['line'])} | {test} |")
        if not brs:
            flm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | — | " + (f"return(L{rets[0]['at']['line']})" if rets else "—") + " | "
                       + tests_for("B1")[0] + " |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        seen = {}
        for c in calls:
            seen.setdefault(c["text"], c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(post-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).",
               "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | {red_for(b['id'])} | {green} |")
        if not brs:
            test, green = tests_for("B1")
            btm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | {test} | {red_for("B1")} | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        note = (f"\n분류(a217 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 편집 전 기존 코드, 검토 후보이며 a217 편집이 그 줄을 바꾸면 3.3 에서 다시 분류" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a217 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
