#!/usr/bin/env python3
"""a223 1.4 — 편집 전(pre-edit) FLM/BTM 번들 생성(a220 harness/gen_flm_preedit.py 를 옮겨 대상 · 문장만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage.json(커버리지로 잰 분기별 시험)으로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · a223 편집 예정 ·
입력 · 불변식 · 안전 결론 문장뿐. 편집 예정 문장은 design D1 과 edit-surface.md 판정을 옮긴 것이며 Manager freeze 전이다.
대상: design D1 의 `ExitObserver.breakEven` 과 design 「시험」 4 의 `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`(11b).
사용: python3 -I gen_flm_preedit.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_preedit.py render <worktree>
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
PRE = "편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트)"

# (파일, 함수, 역할, a223 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/exitloop.go", "ExitObserver.breakEven",
     "포지션의 비용 포함 본전 매도가(BREAKEVEN 후보 · 추적 하한 · US 무장 여유의 입력)를 냄: 시장 해석 실패면 오류(B1), 보유 수량이 공백 · 해석 불가 · 0 이하면 오류(B2, `isZeroQuantity`), 아니면 `Costs.BreakEvenSellPrice(진입가, 현재 수량, 시장)`(L1099). 호출자 둘: `judge` L1067(오류 → `alertRefused` · return nil, 그 주기 판정 없음) · `recordGivebackMarks` L102(US 만, 오류 → 그 포지션 눌림 기록 건너뜀).",
     "D1: L1099 의 수량 인자를 `\"1\"` 로 — `BreakEvenSellPrice(m.state.EntryPrice, \"1\", market)`(Guardian · 순 RR · 진입 관측과 같은 정의). 함수 doc 주석(L1083-1089 「*current* quantity」)을 새 정의로 고침(한글). B1 · B2 무편집(수량 공백 · 0 거절 유지 — 본전이 아니라 「보유가 있는가」 검사). D1 뒤 `quantity` 는 B2 검사에만 쓰임. 비용 층의 수량 거절(float 범위 밖 수량: 401 자리 정수 → 「not a decimal」, 1e-401 → 「must be positive」)은 수량을 더 넘기지 않으므로 사라짐(edit-surface §4).",
     [("`m.position.Market`", "`kr` · `us`(clock.ParseMarket 이 받는 값)", "journal.Position(positions.market)", "B1 → 오류 반환 → judge B6 거절"),
      ("`m.position.Quantity`", "양의 평문 십진(riskcalc 문법: 부호 · 숫자 · 점 하나)", "journal.Position(positions.quantity)", "B2(공백 · 해석 불가 · ≤ 0) → 오류 반환"),
      ("`m.state.EntryPrice`", "양의 십진(ParseFloat 유한)", "journal.ExitState(exit_states 진입가 — 진입 시 동결)", "costs parsePositive 실패 → 오류 반환(L1099)"),
      ("`o.opts.Costs`", "costs.Model(요율만 — 최소 · 고정 수수료 · 반올림 없음, `EstimateTradeCost` L485-514)", "ExitObserverOptions.Costs(엔진 기동 시 설정)", "매도 측 요율 ≥ 1 → 오류(costs L581-584)")],
     "불변식: 순수 계산(쓰기 · 외부 호출 없음). 비용이 금액 비례라 본전 식 `(price·q + cost(price·q)) / (q·(1 − sell_rate))` 에서 q 는 수학적으로 약분되고, q 에 따른 차이는 float 잡음뿐(증거 A-2: KR ≤ 2.0e-10 · US ≤ 2.0e-13). 결과 문자열은 소비자가 big.Rat/riskcalc 로 정확히 읽음.",
     "- Safe edit boundary: L1099 의 수량 인자 하나 + 함수 doc 주석. B1 · B2 · 시그니처 · 호출자 무편집.\n- High-risk impact: yes(본전 → RATCHET 다음 보호선 · 추적 하한 → 복구 선택 격리 여부 → 손절 판정 정지 여부)."),
    ("internal/app/engine/a220_same_stage_recovery_test.go", "TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly",
     "a220 시험 11b(현재 동작 고정): 토글 OFF · ON(B1 range) 마다 수량 6 RATCHET 에 71700 → 71750+추가 매수 1 → 69000 → 67000 주기를 돌려, 추가 매수 전 격리 없음(B2), 둘째 주기 `ambiguous_recovery` 격리(B3), 격리 경보 1 이상(B4), 셋째 · 넷째 주기 발의 0(B5 — `placedAt` 기대 인자 없음 = 발의 목록이 비어야 함, 격리로 손절 정지)을 단언.",
     "design 「시험」 4: 이름을 새 규칙으로 바꾸고 B3 · B4 의 기대를 뒤집음(둘째 주기 격리 0 · 경보 0), B5 의 기대를 손절 발의(`sell` 전량)로. 정확한 새 이름 · 주기별 기대 문자열은 3.1 RED 에서 정함 — Manager freeze 전. B1 · B2 무편집. D1 사본(후보 c) 실측: E4 둘째 주기 격리가 사라져 이 시험이 FAIL(증거 A-5 · edit-surface §5).",
     [("`a220Run(t, on, \"6\", steps)`", "합성 값(KR 005930 · 진입 70000 · 수량 6 → 7, 본전 …248995 → …248997)", "같은 파일 하네스(a218Harness)", "—")],
     "불변식: 시험 함수 — 합성 저널(임시 파일) · 가짜 주문 게이트웨이만, 실계좌 · 운영 저널 접근 없음.",
     "- Safe edit boundary: 함수 이름 · B3 · B4 단언 · B5 의 `placedAt` 기대 인자.\n- High-risk impact: 간접(손절 판정 정지 여부를 고정하는 시험)."),
    # a223 2.1(Pre-Edit) 에서 더함: design D1 · r1 P3-2 의 a218_giveback.go L98 주석이 이 함수 본문 안이라 gate ⑤ 대상.
    ("internal/app/engine/a218_giveback.go", "ExitObserver.recordGivebackMarks",
     "a218 눌림 기록(ObserveOnce 의 마지막 defer): 토글 거짓 · 핸들 없음 · 작업 집합 없음이면 쓰기 0(B1), 주기 안 판정된 포지션마다 판정 안 됨 · 신원 오류 · refused 래치면 건너뜀, US 면 `o.breakEven(m)` 으로 본전을 다시 계산해 무장 여유(본전 × 1.007)를 `givebackMarksFor` 에 넘김(실패면 그 포지션 건너뜀), 새 눌림 첫 통과만 모아 한 번에 `GivebackMarks.Record`, 성공 뒤에만 메모리에 더함.",
     "r1 P3-2: 본문 안 주석 한 줄(L98 「judge 와 같은 입력(시장 · 수량 · 진입가)으로」)에서 「수량」 을 빼고 수량 1 기준(a223 D1)임을 적음. 실행문 · 분기 · 호출 무편집 — 바뀌는 것은 주석 바이트뿐이지만 함수 본문 소스가 바뀌므로 gate ⑤ 번들 대상. `o.breakEven` 의 값 정의가 D1 로 바뀌는 효과(US 무장 여유가 수량과 무관해짐)는 이 함수가 아니라 `breakEven` 번들 몫.",
     [("`g.states` · `g.judged`", "이번 주기 작업 집합 · 판정한 시세", "ObserveOnce(같은 주기)", "nil 이면 B1 return"),
      ("`m.position.Market`", "`kr` · `us`", "journal.Position", "해석 실패 · KR → 본전 계산 안 함(빈 문자열)"),
      ("`o.breakEven(m)` 결과", "양의 십진 문자열", "ExitObserver.breakEven(같은 패키지)", "오류 → 그 포지션 continue")],
     "불변식: 토글 거짓이면 쓰기 0(a218 이전 동작). 기록 실패 · panic 은 판정 · 주문 경로에 닿지 않음(전용 핸들 · recover).",
     "- Safe edit boundary: L98 주석 한 줄(실행문 무편집).\n- High-risk impact: 없음(주석) — 본전 값 변화는 `breakEven` 번들이 다룸."),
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
               f"**역할.** {role}", "", f"**a223 편집 예정(design · edit-surface).** {plan}", "",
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
            # 함수 리터럴 즉시 호출(`defer func(){…}()`)은 text 가 없음 — 종류로 적음(a219 에서 처음 만남).
            seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(pre-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a223 편집 뒤(3.3) 다시 만듦.", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).",
               "- a223 의 새 시험(design 「시험」 1~7)은 3.1 RED 에서 이 표에 더함.", "",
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
        note = (f"\n분류(a223 1.4, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 편집 전 기존 코드, 검토 후보이며 a223 편집이 그 줄을 바꾸면 3.3 에서 다시 분류" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a223 1.4" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
