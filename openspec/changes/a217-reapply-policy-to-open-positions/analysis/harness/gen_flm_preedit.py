#!/usr/bin/env python3
"""a217 1.4 — 편집 전(pre-edit) FLM/BTM 번들 생성.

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
PRE = "편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트)"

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
    ("internal/journal/exit_state.go", "scanExitProgress",
     "tx 안에서 exit 진행 값(kind · generation · baseline · high_water · ratchet_level · rung · completed · effective 스냅숏)을 읽음.",
     "D5 가드용: policy_id · policy_version · policy_digest 를 SELECT 에 더함(편집 — 별도 조회 함수로 피할 수도 있음).",
     [("`positionID`", "존재하는 exit 행", "호출자", "B1 → ErrExitStateNotFound")],
     "불변식: 읽기 전용. effective JSON 이 깨지면 ErrExitSnapshotCorrupt(B5).",
     "- Safe edit boundary: SELECT 열과 반환 구조체 필드 추가.\n- High-risk impact: yes(판정 기록의 입력)."),
    ("internal/journal/position_policy.go", "scanPositionPolicyScope",
     "positions × exit_states × 최신 lifecycle 한 행을 `positionpolicy.State` 로 읽음(provenance · eligibility · effective 정책).",
     "D5: preview before 에 exit 진행 값(policy identity · baseline · high_water · rung · taken · completed)을 넣을 경우 열 추가(edit-surface §8-2 — State 에 넣으면 모든 명령의 Apply B4 가 그 값에 묶임).",
     [("`row`", "positionPolicySelect 16 열", "SQL", "B1 → 오류")],
     "불변식: RELEASED 면 effective 를 비움(B4).",
     "- Safe edit boundary: 열 · 필드 추가만.\n- High-risk impact: 간접(명령 CAS 의 비교 대상)."),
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
    cov = json.loads((BASE / "harness/btm-coverage.json").read_text())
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
               "- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a217 편집 예정(design).** {plan}", "",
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
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{cond}` | 원문 참조(편집 전) | {ret_after(b['at']['line'])} | {test} |")
        if not brs:
            flm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | — | " + (f"return(L{rets[0]['at']['line']})" if rets else "—") + " | "
                       + tests_for("B1")[0] + " |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        seen = {}
        for c in calls:
            seen.setdefault(c["text"], c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(pre-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).",
               "- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | 해당 없음(편집 전) | {green} |")
        if not brs:
            test, green = tests_for("B1")
            btm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | {test} | 해당 없음(편집 전) | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        note = (f"\n분류(a217 1.4, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 편집 전 기존 코드, 검토 후보이며 a217 편집이 그 줄을 바꾸면 3.3 에서 다시 분류" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a217 1.4" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
