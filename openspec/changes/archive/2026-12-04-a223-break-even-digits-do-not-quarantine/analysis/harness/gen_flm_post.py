#!/usr/bin/env python3
"""a223 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(a220 harness/gen_flm_post.py 를 옮겨 대상 · 문장만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage-post.json(커버리지로 잰 분기별 시험) · tdd/red.txt 로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · 편집 결과 ·
입력 · 불변식 · 안전 결론 문장뿐. 편집 결과 문장은 design D1(freeze 9862fc29e)과 실제 diff(3.2 커밋 3d6ec4725)를 옮긴 것이다.
대상: 본문이 바뀐 생산 함수 둘(`ExitObserver.breakEven` · `ExitObserver.recordGivebackMarks`). 이름이 바뀐 11b(base 함수 삭제)는
1.4 번들을 `revision: base` 로 두므로 이 스크립트 대상이 아님(`mark_base` 가 ast.json 에 revision 만 넣음).
사용: python3 -I gen_flm_post.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_post.py render <worktree>
      python3 -I gen_flm_post.py mark_base <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a223-break-even-digits-do-not-quarantine"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a223 3.2 GREEN `3d6ec4725`)"
BASE_BUNDLE = "internal-app-engine--testa220scaleinbreakevenriseisstillquarantinedloudly"

# (파일, 함수, 역할, a223 편집 결과, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/exitloop.go", "ExitObserver.breakEven",
     "포지션의 비용 포함 본전 매도가(BREAKEVEN 후보 · 추적 하한 · US 무장 여유의 입력)를 냄: 시장 해석 실패면 오류(B1), 보유 수량이 공백 · 해석 불가 · 0 이하면 오류(B2, `isZeroQuantity`), 아니면 `Costs.BreakEvenSellPrice(진입가, \"1\", 시장)`. 호출자 둘: `judge`(오류 → `alertRefused` · return nil, 그 주기 판정 없음) · `recordGivebackMarks`(US 만, 오류 → 그 포지션 눌림 기록 건너뜀).",
     "D1: 마지막 return 의 수량 인자를 현재 수량에서 `\"1\"` 로 — Guardian(`risk/contract.go` checkStopContract) · 순 RR(`risk.NetBreakEven`) · 진입 관측과 같은 정의. B1 · B2 · 시그니처 · 호출자 무편집(수량 검사는 「보유가 있는가」 확인으로만 남음 — 생산 경로에서는 workingSet 의 isZeroQuantity 가 먼저 거름). 함수 doc 주석(함수 범위 밖)을 한글 새 정의로 고침. 결과: 같은 진입가 · 시장 · 모형이면 본전 문자열이 수량과 무관하게 바이트 동일(시험 3). 비용 층의 float 범위 밖 수량 거절은 수량을 더 넘기지 않아 사라짐(edit-surface §4 — 현실 수량에서 닿지 않음).",
     [("`m.position.Market`", "`kr` · `us`(clock.ParseMarket 이 받는 값)", "journal.Position(positions.market)", "B1 → 오류 반환 → judge B6 거절"),
      ("`m.position.Quantity`", "양의 평문 십진(riskcalc 문법) — 값은 더 안 쓰고 존재 검사에만 씀", "journal.Position(positions.quantity)", "B2(공백 · 해석 불가 · ≤ 0) → 오류 반환"),
      ("`m.state.EntryPrice`", "양의 십진(ParseFloat 유한)", "journal.ExitState(exit_states 진입가 — 진입 시 동결)", "costs parsePositive 실패 → 오류 반환"),
      ("`o.opts.Costs`", "costs.Model(요율만 — 최소 · 고정 수수료 · 반올림 없음)", "ExitObserverOptions.Costs(생산은 costs.DefaultModel())", "매도 측 요율 ≥ 1 → 오류")],
     "불변식: 순수 계산(쓰기 · 외부 호출 없음). 본전은 진입가 · 시장 · 비용 모형만의 함수(spec 「청산 판정의 본전은 보유 수량에 따라 달라지지 않는다」). 그 근거인 비용 비례 전제는 `internal/costs/a223_break_even_quantity_free_test.go`(시험 8)가 고정.",
     "- Safe edit boundary: 마지막 return 의 수량 인자 하나 + 함수 doc 주석. B1 · B2 · 시그니처 · 호출자 무편집.\n- High-risk impact: yes(본전 → RATCHET 다음 보호선 · 추적 하한 → 복구 선택 격리 여부 → 손절 판정 정지 여부). 방향: 격리 감소(손절 판정 지속). KR 호가 격자 35 쌍은 한 호가 늦은 손절 — 정확한 본전 · 엄격 `<` 근거, 사용자 결정 「a223 1」(review.md Pre-Edit)."),
    ("internal/app/engine/a218_giveback.go", "ExitObserver.recordGivebackMarks",
     "a218 눌림 기록(ObserveOnce 의 마지막 defer): 토글 거짓 · 핸들 없음 · 작업 집합 없음이면 쓰기 0(B1), 주기 안 판정된 포지션마다 판정 안 됨 · 신원 오류 · refused 래치면 건너뜀, US 면 `o.breakEven(m)` 으로 본전을 다시 계산해 무장 여유(본전 × 1.007)를 `givebackMarksFor` 에 넘김(실패면 그 포지션 건너뜀), 새 눌림 첫 통과만 모아 한 번에 `GivebackMarks.Record`, 성공 뒤에만 메모리에 더함.",
     "r1 P3-2: 본문 안 주석 한 줄에서 「수량」 을 빼고 「시장 · 진입가, 수량 1 기준 — a223 D1」 로 고침. 실행문 · 분기 · 호출 무편집(분기 15 · 반환 · 호출 좌표 편집 전과 같음). 본전 값 정의 변화의 효과(US 무장 여유가 수량과 무관해짐)는 `breakEven` 번들 몫.",
     [("`g.states` · `g.judged`", "이번 주기 작업 집합 · 판정한 시세", "ObserveOnce(같은 주기)", "nil 이면 B1 return"),
      ("`m.position.Market`", "`kr` · `us`", "journal.Position", "해석 실패 · KR → 본전 계산 안 함(빈 문자열)"),
      ("`o.breakEven(m)` 결과", "양의 십진 문자열(수량 1 기준)", "ExitObserver.breakEven(같은 패키지)", "오류 → 그 포지션 continue")],
     "불변식: 토글 거짓이면 쓰기 0(a218 이전 동작). 기록 실패 · panic 은 판정 · 주문 경로에 닿지 않음(전용 핸들 · recover).",
     "- Safe edit boundary: 주석 한 줄(실행문 무편집).\n- High-risk impact: 없음(주석) — 본전 값 변화는 `breakEven` 번들이 다룸."),
]


def mark_base() -> None:
    # 11b 는 이름이 바뀌어 base 함수가 삭제됨 — 1.4 번들(base 소스 해시)을 `revision: base` 로 표시하고 지도 머리 문장을 맞춤.
    d = FLM / BASE_BUNDLE
    ast = json.loads((d / "ast.json").read_text())
    ast["revision"] = "base"
    (d / "ast.json").write_text(json.dumps(ast, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    for name in ("function-logic-map.md", "branch-test-map.md"):
        text = (d / name).read_text(encoding="utf-8")
        text = text.replace("- Revision: `current` — 편집 전 판", "- Revision: `base` — a223 3.1 에서 `TestA220ScaleInBreakEvenDigitsKeepJudging` 으로 이름이 바뀌어 삭제된 base 함수(편집 전 판")
        text = text.replace("— 편집 전 판(Go 소스", "— base 판, 이름 변경으로 삭제(Go 소스")
        if name == "branch-test-map.md":
            # 삭제된 시험 이름을 백틱으로 적으면 check_analysis 가 「추적 파일의 시험 인용」 으로 읽고 없다고 거절함 — 이름은 평문으로.
            text = text.replace("`TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`", "TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly(삭제됨)")
        # 구현 리뷰 P3-3: 편집 전에 쓴 미래형 문장(「3.1 RED 에서 더함」 · 「a223 편집 예정」)을 대체 사실로 바꿈.
        text = text.replace("- a223 의 새 시험(design 「시험」 1~7)은 3.1 RED 에서 이 표에 더함.",
                            "- 이 함수는 a223 3.1 에서 새 이름 함수 `TestA220ScaleInBreakEvenDigitsKeepJudging` 으로 대체됨 — 대응 RED/GREEN 은 `analysis/tdd/red.txt` · `green.txt`. 이 표는 base 판 분기만 담음.")
        text = re.sub(r"\*\*a223 편집 예정\(design · edit-surface\)\.\*\*[^\n]*",
                      "**a223 처분.** 3.1 에서 새 이름 함수 `TestA220ScaleInBreakEvenDigitsKeepJudging` 으로 대체됨 — B1 · B2 그대로, "
                      "B3 · B4 의 기대를 뒤집고(둘째 주기 격리 0 · 경보 0) B5 를 손절 발의(셋째 주기 `sell x7`)로. 대응 RED/GREEN 은 "
                      "`analysis/tdd/red.txt` · `green.txt`. 이 지도는 base 판 그대로임.", text)
        if "a223 3.3 base 표시" not in text:
            text = text.rstrip("\n") + "\n\n- a223 3.3 base 표시: 새 이름 함수는 base 에 없어 「수정된 기존 함수」 가 아님(WORKFLOW 「Function Logic Map」). 재정의 내용 · RED 는 `analysis/tdd/red.txt`(design 시험 4).\n"
        (d / name).write_text(text, encoding="utf-8")
    print(d.name, "revision=base")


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
            return "RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a223 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류)"

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a223 편집 결과(3.2).** {plan}", "",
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
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 · 2.1 커밋 a748e8ef0 · 075c05284).", "",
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
        note = (f"\n분류(a223 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 검토 후보 — 편집 후 소스 기준" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a223 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    elif sys.argv[1] == "mark_base":
        mark_base()
    else:
        do_render()
