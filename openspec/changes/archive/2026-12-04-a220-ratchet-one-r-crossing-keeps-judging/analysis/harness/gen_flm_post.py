#!/usr/bin/env python3
"""a220 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(1.4 gen_flm_preedit.py 를 a219 gen_flm_post.py 와 같은 방식으로 판 표기 · 문장 · 커버리지 입력만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage.json(커버리지로 잰 분기별 시험)으로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · a220 편집 예정 ·
입력 · 불변식 · 안전 결론 문장뿐. 편집 결과 문장은 design D1~D3(freeze 1e4ce6679)과 실제 diff 를 옮긴 것이다.
대상: design 「편집 표면」 의 기존 함수 셋(편집 후 판). 개정 상수 리터럴 단언 시험 0(edit-surface (b)).
사용: python3 -I gen_flm_preedit.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_preedit.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a220-ratchet-one-r-crossing-keeps-judging"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강)"

# (파일, 함수, 역할, a220 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/exitpolicy/recovery.go", "compareRecoveryStage",
     "복구 선택의 단계 축 비교(a 가 b 보다 앞이면 +1): 두 후보 중 하나라도 rung 활성이면 rung 만 비교(B1~B5), 아니면 ratchet level 순위 [None, HalfRisk, Breakeven, PartialLock, ProfitLock](B6 · B7) — 해석 불가 level 은 ErrRecoveryIdentity(B8), 순위 비교(B9~B12).",
     "D1(design r1 P2-1 범위): level 순위 switch 의 default(`return 0, nil`)를 지우고, 같은 순위면 level NONE 은 0(B12 — 래더 · RATCHET 시작 전, 다음 라인 차이는 호출자 B8 이 거부), 아니면 다음 목표를 하위 단계로 비교함(B13~B16: 공백 걷은 문자열 같으면 0, 빈 값 = 마지막 라인 뒤 = 앞, 둘 다 값이면 `compareRecoveryDecimal` — 해석 불가는 오류 그대로 반환 = fail-closed, 호출자가 validateRecoverySnapshot 으로 먼저 막아 도달 불가 · M11). rung 활성 갈래(B1~B5) · level 이 다른 갈래(B10 · B11) · 해석 불가 level(B8) 무편집.",
     [("`a.ActiveRung` · `b.ActiveRung`", "NoRung 또는 0 이상", "ExitLineSnapshot(평가기 출력)", "rung 갈래(B1) — 오류 없음"),
      ("`a.RatchetLevel` · `b.RatchetLevel`", "순위표 다섯 값", "ExitLineSnapshot", "B8 → ErrRecoveryIdentity"),
      ("(D1 새로 읽음) `a.NextTarget` · `b.NextTarget`", "양수 decimal 또는 빈 값(마지막 라인 뒤)", "nextRatchetLine · nextLadderLine 출력", "decimal 해석 실패 → 오류(호출자 B7)")],
     "불변식: 순수 함수(쓰기 없음). 래더 rung 미활성 쌍은 같은 정책 · 같은 진입가라 NextTarget 이 같아 D1 하위 단계 0(design 불변식). 래칫 level 순위 자체는 무편집(`TestRatchetLevelRankingIsUnchanged`).",
     "- Safe edit boundary: 같은 level 순위 갈래(옛 default) 뒤의 하위 단계 비교 블록만.\n- High-risk impact: yes(복구 선택 → 격리 여부 → 손절 판정 정지 여부)."),
    ("internal/exitpolicy/recovery.go", "SelectRecoverySnapshot",
     "복구 후보 하나를 통째로 고름: 재계산 검증(B1) → 저장 없음이면 재계산(B2) → 저장 검증(B3) → identity 축 불일치 = ErrRecoveryIdentity(B4) → 보호선 · 고점 · 단계 비교 오류(B5~B7) → 같은 단계인데 다음 라인 다름 = ErrRecoveryIdentity(B8) → 세 축 다 ≥ 이면 재계산(B9), 다 ≤ 이면 저장 단조(B10) → 그 외 ErrRecoveryAmbiguous.",
     "D2(design r2 P3-3 범위): B8 앞에 `halfRiskBreakEvenOnly := 양쪽 rung 미활성 && saved.RatchetLevel == LevelHalfRisk` 대입을 두고, B8 조건을 `stage == 0 && (NextTarget 다름 || (NextProtection 다름 && !halfRiskBreakEvenOnly))` 로 좁힘. D3: 같은 파일 const `RecoverySelectorRevision` 2 → 3(함수 범위 밖) · 개정 이력 주석. 나머지 갈래 무편집. D1 이 단계 비교를 바꾸므로 B8 에 닿는 쌍은 「같은 level · 같은 다음 목표(HALF_RISK 이상)」 · 「level NONE」 · 「같은 rung」 으로 줄어듦.",
     [("`saved`", "nil 또는 완전한 line", "저널 tx: exit_states.effective_snapshot_json → decodeStoredSnapshot → validate(derivation 포함) / 엔진 a218: ExitState.Snapshot(같은 디코더)", "B3 · B4 → 오류"),
      ("`recomputed`", "완전한 line", "저널 tx: validateJudgementSnapshot(derivation 포함) / 엔진 a218: 평가기 출력 그대로", "B1 → 오류"),
      ("D2 새로 읽음 `saved.RatchetLevel`", "level 다섯 값(래더는 LevelNone)", "saved line", "—")],
     "불변식: 순수 함수. 축별 최대를 섞은 tuple 을 만들지 않음. 평가기 재실행(derivation) 검증은 이 함수가 아니라 호출자 몫 — edit-surface (a) 표.",
     "- Safe edit boundary: B8 조건식 + 바로 앞 대입 한 줄 + 함수 밖 상수 · 주석.\n- High-risk impact: yes(손절 판정 경로의 격리 문)."),
    ("internal/exitpolicy/recovery_test.go", "TestRecoveryRefusesCrossedAxesAndPolicyDrift",
     "선택기 거부 계약 시험: 교차 축 → ErrRecoveryAmbiguous(B2), 정책 digest drift → ErrRecoveryIdentity(B3), 진입가 축 → ErrRecoveryIdentity(B4), 같은 단계(BE) · 다음 목표만 다름(999) → ErrRecoveryIdentity(B5).",
     "design 시험 8: sameStage 블록을 셋으로 바꿈 — 앞선 위조 목표 999 는 순수 수준에서 재계산 채택(B5, 위조 탐지는 호출자 derivation 몫 — a220 시험 10), 목표 후퇴(120) + 보호선 · 고점 앞섬 → ErrRecoveryAmbiguous(B6), BREAKEVEN 같은 목표 · 다른 다음 보호선 → ErrRecoveryIdentity(B7). B1~B4 무편집.",
     [("`recoveryFixture`", "합성 값(진입 100 · 손절 90 · 목표 130 · 보호 110)", "같은 파일 헬퍼", "—")],
     "불변식: 시험 함수 — 생산 상태 · 외부 호출 없음.",
     "- Safe edit boundary: sameStage 블록(옛 L58-63 → 새 블록 셋)만.\n- High-risk impact: 간접(선택기 계약 고정 시험)."),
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
    cov = json.loads((BASE / "harness/btm-coverage-post.json").read_text())
    red_failed = set(re.findall(r"--- FAIL: (Test\w+)", (BASE / "tdd/red.txt").read_text()))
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

        def red_of(bid: str) -> str:
            if test_fn:
                return "해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL)" if ast["function"] in red_failed else "해당 없음(시험 함수)"
            taken = [k.split(":", 1)[1] for k in rows.get(bid, {}).get("taken", [])]
            failed = sorted(t for t in taken if t in red_failed)
            if failed:
                return "FAIL(red.txt): " + ", ".join(f"`{t}`" for t in failed[:2]) + (f" 외 {len(failed) - 2}" if len(failed) > 2 else "")
            return "RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류)"

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a220 편집 결과(3.2).** {plan}", "",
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
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{cond}` | 원문 참조 | {ret_after(b['at']['line'])} | {test} |")
        if not brs:
            flm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | — | " + (f"return(L{rets[0]['at']['line']})" if rets else "—") + " | "
                       + tests_for("B1")[0] + " |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        seen = {}
        for c in calls:
            # 함수 리터럴 즉시 호출(`defer func(){…}()`)은 text 가 없음 — 종류로 적음(a219 에서 처음 만남).
            seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(post-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 dc8b6d551).", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | {red_of(b['id'])} | {green} |")
        if not brs:
            test, green = tests_for("B1")
            btm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | {test} | {red_of('B1')} | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        note = (f"\n분류(a220 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 검토 후보 — 편집 후 소스 기준" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a220 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
