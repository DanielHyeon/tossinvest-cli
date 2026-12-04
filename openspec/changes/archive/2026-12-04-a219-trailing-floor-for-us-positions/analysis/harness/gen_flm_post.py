#!/usr/bin/env python3
"""a219 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(1.4 의 gen_flm_preedit.py 를 옮겨 판 표기 · 문장 · 커버리지 입력만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 다시 만듦(편집 후 소스)
  render : ast.json · 소스 원문 · btm-coverage-post.json(편집 후 커버리지 실측) · tdd/red.txt(RED 에서 실패한 시험 이름)로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응 · RED 관측은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · 편집 결과 ·
입력 · 불변식 · 안전 결론 문장뿐.
사용: python3 -I gen_flm_post.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_post.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a219-trailing-floor-for-us-positions"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a219 3.2 GREEN)"

# (파일, 함수, 역할, a219 편집 결과, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/a218_trailing_floor.go", "ExitObserver.raiseTrailingFloor",
     "추적 하한 overlay: 토글 · 재판정 생략 → 시장 거름(KR · US) → watermark · 무장(US 는 본전 × 1.007 여유까지) → 하한 = max(본전, watermark × 0.98) → 보호선보다 높고 관측가보다 낮을 때만 판정 입력 보호선을 올리고 울타리를 세움.",
     "D1: B2 의 조건을 `err != nil || (market != clock.MarketKR && market != clock.MarketUS)` 로(ParseMarket 실패 반환 유지, `market` 을 if 밖 지역 변수로). D2: `trailingFloorWatermark(m, quote, breakEven, market)` — 이 함수가 받은 본전과 시장을 넘김. B3 이후 무편집(하한 식 · 적용 조건 a218 그대로).",
     [("`m.position.Market`", "\"kr\" · \"us\"(clock.ParseMarket)", "journal positions.market", "B2 → m 그대로(OFF 와 같음)"),
      ("`breakEven`", "양의 decimal 문자열(judge 가 계산)", "ExitObserver.breakEven(Costs 모형)", "US 무장 판정 · B5 ScaledPrice 오류 → m 그대로"),
      ("`quote.Price`", "양의 decimal", "observe 일괄 시세", "B3 · B8 비교 오류 → m 그대로")],
     "불변식: 하한은 보호선을 올리기만 하고(보호선 비교) 관측가 이상이 되지 않음(관측가 비교). 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 무편집. KR 결과는 a218 과 같음(D3 — TestA219KRArmingIgnoresTheUSMargin · a218 시험 기대값 무수정 통과).",
     "- Safe edit boundary: B2 조건식 + trailingFloorWatermark 호출 인자(편집 결과 그대로).\n- High-risk impact: yes(손절 판정 입력 보호선 — US 포지션에 새로 닿음, 올리기만)."),
    ("internal/app/engine/a218_trailing_floor.go", "trailingFloorWatermark",
     "watermark = max(저장 고점, 관측가) 와 무장 여부(watermark ≥ 진입가 × 1.012, US 는 그에 더해 ≥ 본전 × 1.007)를 냄 — 하한(raiseTrailingFloor)과 눌림 기록(givebackMarksFor)이 같은 함수를 부름.",
     "D2: 시그니처 `(m managed, quote observedQuote, breakEven string, market clock.Market)`. 진입 배율 비교 뒤 새 갈래 `market != clock.MarketUS || cmp < 0` 이면 a218 과 같은 반환(KR 무장 식 그대로), US 이고 진입 배율을 넘었으면 `ScaledPrice(breakEven, trailingFloorUSBreakEvenMargin)` 과 비교(경계 포함). 본전 · 비교 오류는 오류 반환 → 두 호출자 모두 「무장 안 됨」. 상수 `trailingFloorUSBreakEvenMargin = \"1.007\"` 은 const 블록(함수 범위 밖).",
     [("`m.state.HighWater`", "decimal 또는 빈 값", "exit_states.high_water", "MaxDecimal 오류 → 오류"),
      ("`m.state.EntryPrice`", "양의 decimal", "exit_states.entry_price", "ScaledPrice 오류 → 오류"),
      ("`breakEven`", "US 에서만 읽음 — 빈 · 깨진 값이면 ScaledPrice 오류", "raiseTrailingFloor 는 judge 값, givebackMarksFor 는 recordGivebackMarks 가 US 에 한해 계산한 값 · KR 은 빈 값", "오류 → 무장 안 됨(fail-closed)"),
      ("`market`", "KR · US(호출자가 ParseMarket 으로 거른 값)", "호출자", "US 아니면 여유 갈래 안 탐")],
     "불변식: 순수 함수(쓰기 없음). 두 호출자가 같은 무장 판정을 씀(design D2 — 두 사본 없음). KR 은 본전을 읽지 않음.",
     "- Safe edit boundary: 시그니처 + 진입 배율 비교 뒤 US 갈래.\n- High-risk impact: yes(무장 판정 = 하한 · 기록의 문)."),
    ("internal/app/engine/a218_giveback.go", "givebackMarksFor",
     "포지션 하나의 이번 관측에서 지난 눌림 임계(0.5 · 1.0 · 1.5 · 2.0%)를 냄 — 시장 거름(KR · US) → 무장(하한과 같은 함수) → 임계별 「관측가 ≤ watermark × 배율」.",
     "D1: B1 조건을 `err != nil || (market != clock.MarketKR && market != clock.MarketUS)` 로. D2: 시그니처에 `breakEven string`(at 앞), `trailingFloorWatermark(m, quote, breakEven, market)` 호출. 임계 순회 무편집.",
     [("`m.position.Market`", "\"kr\" · \"us\"", "journal positions.market", "B1 → nil"),
      ("`breakEven`", "US: judge 와 같은 값(recordGivebackMarks 가 계산) · KR: 빈 값(안 읽음)", "recordGivebackMarks", "US 빈 · 깨진 값 → 무장 안 됨 → nil"),
      ("`quote.Price`", "양의 decimal", "givebackCycle.judged", "비교 오류 → 그 임계 건너뜀")],
     "불변식: 순수 함수. 무장 판정은 trailingFloorWatermark 하나.",
     "- Safe edit boundary: B1 조건식 + 시그니처 + 호출 인자.\n- High-risk impact: 간접(정보성 동반 표 — 판정 · 발의에 영향 0)."),
    ("internal/app/engine/a218_giveback.go", "ExitObserver.recordGivebackMarks",
     "ObserveOnce 맨 마지막 defer: 토글 · 핸들 확인 → recover → 이번 주기 관리 목록 중 판정에 들어갔고 거절되지 않은 포지션마다 (US 면 본전 계산) givebackMarksFor → 기억 안 한 임계만 전용 핸들로 한 tx → 커밋 뒤에만 기억.",
     "D2(r1 P2-1 처분): 관측 시각 뒤 · givebackMarksFor 앞에 새 갈래 둘 — `ParseMarket` 이 US 면 `o.breakEven(m)`(Costs 모형 순수 계산 — 브로커 호출 0, judge 와 같은 입력), 실패하면 그 포지션 `continue`. KR(과 시장 파싱 실패)은 본전을 계산하지 않고 빈 값을 넘김. givebackMarksFor 호출에 본전 인자. judged 타입 · 시그니처 무변.",
     [("`g.judged[id]`", "판정이 쓴 시세", "ObserveOnce L582", "→ 건너뜀"),
      ("`o.refused[id]`", "이번(또는 앞) 판정 거절 래치", "alertRefused(exitloop.go:1954)", "→ 건너뜀"),
      ("본전(US 만)", "judge 와 같은 값", "o.breakEven(m)", "실패 → 그 포지션 기록 없음 · 다른 포지션 무영향(TestA219GivebackComputesEachUSBreakEvenOnly)")],
     "불변식: 판정 · 발의 뒤(맨 마지막 defer), 실패 · 패닉은 이 함수 안에서 거둠, 메모리는 커밋 뒤에만. KR 은 본전을 계산하지 않음(수량 \"\" KR 도 4 행 — 시험 8).",
     "- Safe edit boundary: 관측 시각 뒤 · givebackMarksFor 앞의 본전 갈래와 호출 인자.\n- High-risk impact: 간접(판정 tx 밖 정보성 기록)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.judge",
     "포지션 하나의 판정 진입: 시세 사용 가능 → 보류 발의 정리 → 신원 오류 거절 → 재판정 스탬프 → a150 하한 빼기(D4) → 비용 포함 본전 → 추적 하한 → 정책 kind 분기.",
     "r1 P3-6: 본문 안 주석(추적 하한 호출 위) 「KR 추적 하한」 → 「KR · US 추적 하한(US 무장은 본전 × 1.007 도 요구)」. 코드 무편집 — a163 렌더 해시 무변(주석 미적재 렌더, TestA163… 통과).",
     [("`quote`", "quoteUsable 참", "observe 일괄 시세", "B1 → 판정 없음"),
      ("`breakEven`", "양의 decimal", "o.breakEven(Costs 모형)", "B6 → alertRefused, 판정 없음")],
     "불변식: overlay 는 본전이 계산된 뒤에만(B6 통과). B2(보류 발의 정리) · B3(신원 오류)에서 반환한 주기는 본전을 계산하지 않음.",
     "- Safe edit boundary: 주석 한 줄(코드 무편집).\n- High-risk impact: no(주석 — 렌더 해시 무변, 판정 경로 무편집)."),
    ("internal/app/engine/exitwiring.go", "Context.ExitObserver",
     "생산 청산 관측기 조립: 저널 · 시세 · Retrier · 발급기 · 게이트웨이 · 기록 전용 알림기 · 로드된 설정 토글(호출자 값 덮음 — a163 · a197 · a218) · 눌림 전용 핸들 · floor 판독기 → NewExitObserver.",
     "r1 P3-6: 본문 안 주석 「KR 추적 하한 토글」 → 「KR · US(a219) 추적 하한 토글」. 코드 무편집(토글 · 핸들 대입 그대로).",
     [("`c.Config.Engine.ExitTrailingFloor`", "bool, 기동 때 로드", "config.json engine.exit_trailing_floor", "—")],
     "불변식: 토글은 로드된 설정에서만 옴(호출자 값 덮음), 전용 핸들은 토글 참일 때만 열림.",
     "- Safe edit boundary: 주석 한 줄.\n- High-risk impact: no(주석 — 배선 무변)."),
    ("internal/app/engine/a218_trailing_floor_internal_test.go", "TestA218OnlyAToggledKRJudgementTakesTheFloor",
     "a218 시험 1(구조) · 16 · 17 + a219 시험 10: 토글 거짓 · 재판정 주기면 판정 입력 불변, 양성 대조군(KR · 토글 참은 오름) · 하한 ≥ 관측가 경계, US 는 자기 본전으로 하한 · 눌림 4 행, KR 눌림 4 행.",
     "design 시험 10: 표에서 `\"us position\"` 경우를 빼고 새 단언으로 뒤집음 — US 본전 71486.34984833165(독립 계산 리터럴과 대조)로 하한 = 본전 · raised, `givebackMarksFor(us, …, usBE, at)` 4 행. KR 호출은 본전 자리에 빈 값(`\"\"`). 토글 거짓 · 재판정 경우와 양성 대조군 · 경계 단언 유지(a218 변이 M03 · M04 · M16 · M20 을 잡는 단언). 이름 유지(gate ⑤ 키).",
     [("`be`", "KR 본전(70000 × 10)", "a218BreakEven", "—"),
      ("`usBE`", "US 본전(70000 × 10) = 71486.34984833165", "a218BreakEven(…, MarketUS)", "리터럴과 다르면 Fatal"),
      ("`us`", "armed 의 Market 만 \"us\"", "시험 픽스처", "—")],
     "불변식: 시험 함수. a218 변이 원장 M03 · M04 · M16 · M20 단언 유지, a218 M07(KR 조건 제거)의 방향은 a219 수정 자체라 이제 이 시험의 US 단언이 「KR 로 되돌림」 변이를 잡음(4.1).",
     "- Safe edit boundary: US 경우 · givebackMarksFor 두 호출.\n- High-risk impact: no(시험)."),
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
                return "해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL)" if ast["function"] in red_failed else "해당 없음(시험 함수)"
            taken = [k.split(":", 1)[1] for k in rows.get(bid, {}).get("taken", [])]
            failed = sorted(t for t in taken if t in red_failed)
            if failed:
                return "FAIL(red.txt): " + ", ".join(f"`{t}`" for t in failed[:2]) + (f" 외 {len(failed) - 2}" if len(failed) > 2 else "")
            return "RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절)"

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a219 편집 결과(3.2).** {plan}", "",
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
            # 함수 리터럴 즉시 호출(`defer func(){…}()`)은 text 가 없음 — 종류로 적음(a219 에서 처음 만남, recordGivebackMarks L75).
            seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(post-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋).", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).", "",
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
        note = (f"\n분류(a219 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 검토 후보 — 편집 후 소스 기준" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a219 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
