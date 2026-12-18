#!/usr/bin/env python3
"""a241 L3 — 고친 기존 함수의 FLM/BTM 을 ast.json(tools/logic-map 산출물)에서 다시 씀.

분기 표의 행은 ast.json 의 branches 를 그대로 열거함(손으로 고른 분기 없음). 사람이 쓴 것은 번들마다의 머리 문장과
a241 이 바꾼 분기의 설명뿐이고, 나머지 행은 「편집 밖 분기」 로 채움. 편집 전 AST 는 scratch 의 pre-ast-*.json 과
분기 종류 열을 비교해 머리에 적음(같으면 같다고, 다르면 무엇이 더해졌는지).

사용: python3 l3_flm.py <저장소 루트>
"""
import json
import os
import sys

ROOT = sys.argv[1] if len(sys.argv) > 1 else "."
CHANGE = "openspec/changes/a241-console-pre-buy-check-and-order"
FL = os.path.join(ROOT, CHANGE, "analysis/function-logic")


def kinds(ast):
    return "".join(b["kind"][0] for b in ast["branches"])


BUNDLES = {
    "cmd-tossctl--runconsole": {
        "qualified": "runConsole",
        "role": "`tossctl console` 의 조립: 기록 경로 · 설정 · 엔진 디렉터리 · 업데이트 seam 을 정하고 `console.ListenAndServe(ctx, console.Options{…})` 로 콘솔을 띄움.",
        "edit": "a241 편집(둘 다 `console.Options` 리터럴 필드 한 줄씩, 분기 · return · 호출 순서 그대로): L1 `PreTrade: consolePreTradeView{…}` · "
                "L3 `BuyLimit: consoleBuyLimitSeam(root, reads)`. 새 값은 이미 있는 공유 해석기 `reads`(`newConsoleBroker`)를 넘길 뿐 새 클라이언트를 만들지 않음. "
                "`consoleBuyLimitSeam` 은 설정 서비스 · 데이터 폴더를 못 정하면 nil(콘솔 매수 꺼짐), 생성 때 네트워크 · 파일 I/O 없음(발주 창구는 요청 때 지연 해석).",
        "inputs": [("`root`", "rootOptions", "cobra", "기존 그대로"),
                   ("`reads`", "`*consoleBroker`(지연 생성)", "이 함수 안 `newConsoleBroker`", "a241 은 받아 넘기기만 함")],
        "invariant": "`internal/console` 로 건너가는 L3 값은 메서드 다섯(Settings · Ledger · Append · Ready · Submit)의 `consoleBuyLimitView` — "
                     "공식 클라이언트 · trading.Service 는 건너가지 않음(`TestA241ConsoleBuySeamCarriesFiveMethods`).",
        "default_row": "편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수)",
        "calls": [("`consoleBuyLimitSeam(root, reads)`(a241 새 함수)", "발주 창구 어댑터", "오류 없음 · I/O 없음(nil = 꺼짐)",
                   "`cmd/tossctl/console.go`, `TestA241ConsoleBuySeamCarriesFiveMethods`"),
                  ("`console.ListenAndServe`", "기존", "기존", "AST")],
        "mutations": "a241 이 더한 상태 변경 없음. 리터럴 필드 한 줄.",
        "boundary": "`console.Options` 리터럴의 필드 한 줄. 분기 · return · 다른 필드는 그대로.",
        "high_risk": "yes(간접) — 넘기는 값이 콘솔 지정가 매수 창구임. 이 함수의 분기 · 제어 흐름은 바뀌지 않았고, 창구의 거부 갈래는 "
                     "`internal/console/a241_buy_order.go` · `cmd/tossctl/a241_console_buy.go`(새 파일)의 시험 · 변이가 잼.",
        "notes": {},
        "test_default": "해당 없음(a241 이 바꾸지 않은 분기)",
    },
    "internal-console--console.routes": {
        "qualified": "Console.routes",
        "role": "콘솔의 route 표 조립. 화면별 등록 함수(`registerOverview` · `registerOrders` · `registerSignals` · `registerPreTrade`)를 부르고 원격 모드면 보안 감싸개를 씌움.",
        "edit": "a241 L1 편집: `c.registerPreTrade(mux)` 한 줄. L3 는 이 함수를 고치지 않음 — 확인 · 확정 route 는 `registerPreTrade` 안의 `c.registerBuyLimit(mux)`(a241 이 만든 함수)가 등록함. "
                "이 번들의 AST 를 다시 뽑은 이유는 같은 파일(`internal/console/console.go`)의 `Options` · `Console` 구조체에 칸이 더해져 파일 해시가 바뀌었기 때문임(함수 본문 · 분기 같음).",
        "inputs": [("`c.remote`", "nil 또는 원격 설정", "`New`", "기존 그대로")],
        "invariant": "모든 route 는 같은 원격 보안 감싸개 안. L3 두 route 는 `session0(mutating(…))` — 정적 검사 `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate`.",
        "default_row": "편집 밖 분기 — 조건 · 본문 그대로(L1 · L3 둘 다)",
        "calls": [("`c.registerPreTrade(mux)`(a241)", "`/buy-check` GET + L3 확인 · 확정 POST 등록", "오류 없음", "`TestA241BuyLimitIsReachedFromOneHandlerOnly`")],
        "mutations": "없음.",
        "boundary": "L1 의 한 줄 그대로. L3 편집 0.",
        "high_risk": "no(이 함수) — 주문 route 는 a241 새 함수가 등록하고 정적 검사가 게이트 사슬을 고정함.",
        "notes": {},
        "test_default": "해당 없음(a241 이 바꾸지 않은 분기)",
    },
    "internal-console--routefindings": {
        "qualified": "routeFindings",
        "role": "route 하나의 계좌 동사 판정(시험 도우미, 순수 함수). 계좌 동사가 이름에 있으면 지적하고, 상태 변경 목록 밖에서 행위 동사가 있으면 지적함.",
        "edit": "a241 L3 편집: 첫 고리에 `if verb == \"buy\" && consoleBuyLimitRoutes[r.Path] && r.CSRFGated { continue }` 한 갈래(B5)를 더함 — "
                "consoleGateWriters 와 같은 모양으로 두 경로 byte 단위 · 낱말 하나 · CSRF 안에서만 예외. 편집 전 분기 7(rriiiri) → 편집 뒤 8(rriiiiri).",
        "inputs": [("`r`", "route 기록(Path · Session · CSRFGated · ReadOnly)", "`registeredRoutes` 또는 시험의 지어낸 route", "지적 목록을 돌려줌")],
        "invariant": "예외는 `/buy-check/preview` · `/buy-check/confirm` 두 경로가 CSRF 안일 때 「buy」 한 낱말에만 섬. 다른 동사(sell · cancel · order …) · 다른 철자 · 끝 슬래시 · CSRF 밖은 그대로 지적.",
        "default_row": "편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음",
        "calls": [("`strings.Contains` · `strings.ToLower`", "낱말 판정", "없음", "AST")],
        "mutations": "없음(순수).",
        "boundary": "B5 한 갈래 추가. 다른 갈래 · 동사 목록 그대로.",
        "high_risk": "yes(간접) — 주문 route 의 존재를 허용하는 정적 검사 예외. 넓어지면 다른 주문 route 가 통과하므로 음성 시험 `TestA241BuyRouteExceptionIsExact` 로 7 모양을 고정.",
        "notes": {"B5": ("a241 L3 새 갈래 — 주문 route 두 경로의 「buy」 예외(CSRF 안일 때만)",
                         "`TestA241BuyRouteExceptionIsExact`(양성 2 · 음성 7) · `TestNoRouteNamesAnAccountMutation`",
                         "예 — 갈래 넣기 전 `TestNoRouteNamesAnAccountMutation` 이 두 경로에 「names \"buy\"」 로 실패(`analysis/tdd/l3-red-static.txt`)")},
        "test_default": "해당 없음(a241 이 바꾸지 않은 분기)",
    },
    "internal-console--testeverystatechangingroutealsogoesthroughthecsrfgate": {
        "qualified": "TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate",
        "role": "상태 변경 route 는 모두 CSRF 게이트 안, 읽기 route 는 밖임을 등록 표로 잼(시험 함수).",
        "edit": "a241 L3 편집: 함수 안 `stateChanging` 지도에 `\"/buy-check/preview\"` · `\"/buy-check/confirm\"` 두 칸(+ 주석). 분기 7 그대로(rscccri).",
        "inputs": [("`registeredRoutes(t)`", "패키지 전체 HandleFunc", "소스 AST", "기존 그대로")],
        "invariant": "두 주문 route 는 CSRF 안 — 빠지면 B4 가 실패.",
        "default_row": "편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함)",
        "calls": [("`registeredRoutes`", "등록 표", "없음", "AST")],
        "mutations": "없음.",
        "boundary": "지도 리터럴 두 칸.",
        "high_risk": "no(시험 함수) — 단, 주문 route 가 CSRF 밖으로 나가면 이 시험이 잡음.",
        "notes": {"B5": ("두 경로를 넣기 전 「read route behind the CSRF gate」 로 실패했던 갈래",
                         "`TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate`",
                         "예 — 지도에 넣기 전 두 경로가 이 갈래에서 실패(`analysis/tdd/l3-red-static.txt`)")},
        "test_default": "해당 없음(a241 이 바꾸지 않은 분기)",
    },
    "internal-console--testtheordersrouteisregisteredreadonlyandnothingelseis": {
        "qualified": "TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs",
        "role": "`/orders` · `/buy-check` 가 읽기 전용(readOnly · CSRF 밖 · 세션 안)으로 등록됨을 잼(시험 함수).",
        "edit": "a241 L1 편집(`/buy-check` 를 found 에 넣음). L3 는 이 함수를 고치지 않음 — 같은 파일(`orders_static_test.go`)의 다른 시험 함수를 고쳐 파일 해시가 바뀌어 AST 를 다시 뽑음.",
        "inputs": [("`registeredRoutes(t)`", "패키지 전체 HandleFunc", "소스 AST", "기존 그대로")],
        "invariant": "L3 의 두 POST route 는 이 함수의 found 에 없음 — 읽기 전용 예외는 GET `/buy-check` 하나.",
        "default_row": "편집 밖 분기 — L3 에서 조건 · 본문 그대로",
        "calls": [("`registeredRoutes`", "등록 표", "없음", "AST")],
        "mutations": "없음.",
        "boundary": "L3 편집 0.",
        "high_risk": "no(시험 함수).",
        "notes": {},
        "test_default": "해당 없음(L3 가 바꾸지 않은 분기)",
    },
    "internal-console--testtheseamswithverbexemptionsareenumeratedandargued": {
        "qualified": "TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued",
        "role": "계좌 동사 예외를 가진 seam 은 모두 이 시험의 want 지도에 이름 · 철자별로 열거돼야 함을 잼(시험 함수).",
        "edit": "a241 L3 편집: want 지도에 `\"BuyLimit\": {BuyLimit, BuyLimitDesk, Submit}` 한 칸(+ 주석). 분기 17 그대로.",
        "inputs": [("`consoleCapabilities`", "static_test.go 의 능력 목록", "시험 소스", "기존 그대로")],
        "invariant": "BuyLimit seam 의 동사 예외는 세 철자뿐 — 더 생기면 B5 가 실패.",
        "default_row": "편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함)",
        "calls": [],
        "mutations": "없음.",
        "boundary": "지도 리터럴 한 칸.",
        "high_risk": "no(시험 함수) — 단, 주문 seam 의 예외 철자가 늘면 이 시험이 잡음.",
        "notes": {"B3": ("BuyLimit 을 넣기 전 「carries verb exemptions and is not enumerated here」 로 실패했던 갈래",
                         "`TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued`",
                         "예 — want 에 넣기 전 실패(`analysis/tdd/l3-red-static.txt`)")},
        "test_default": "해당 없음(a241 이 바꾸지 않은 분기)",
    },
}

PRE = {
    "cmd-tossctl--runconsole": "pre-ast-runconsole.json",
    "internal-console--routefindings": "pre-ast-routefindings.json",
    "internal-console--testeverystatechangingroutealsogoesthroughthecsrfgate": "pre-ast-csrf.json",
    "internal-console--testtheseamswithverbexemptionsareenumeratedandargued": "pre-ast-verbexempt.json",
}

PRE_KINDS = {  # 편집 전 AST 의 분기 종류 열(scratch 의 pre-ast-*.json 에서 옮겨 적음 — 아래 실행에서 다시 대조)
    "cmd-tossctl--runconsole": "iiiiiiiiiieieieieieieieiieiiiiiii",
    "internal-console--routefindings": "rriiiri",
    "internal-console--testeverystatechangingroutealsogoesthroughthecsrfgate": "rscccri",
    "internal-console--testtheseamswithverbexemptionsareenumeratedandargued": "riiriiririrriirii",
}


def line_of(src, n):
    return src[n - 1].strip().replace("|", "\\|")


def main():
    scratch = os.environ.get("A241_PRE_AST_DIR", "")
    for d, spec in BUNDLES.items():
        ast = json.load(open(os.path.join(FL, d, "ast.json")))
        src = open(os.path.join(ROOT, ast["file"]), encoding="utf-8").read().split("\n")
        k = kinds(ast)
        pre = PRE_KINDS.get(d)
        if scratch and d in PRE:
            pre_ast = json.load(open(os.path.join(scratch, PRE[d])))
            assert kinds(pre_ast) == pre, (d, kinds(pre_ast), pre)
        if pre is None:
            pre_note = "편집 전후 분기 열 동일 — 이 번들은 같은 파일의 다른 편집으로 파일 해시만 바뀜"
        elif pre == k:
            pre_note = f"편집 전 AST 분기 열 `{pre}` = 편집 뒤 `{k}`(같음)"
        else:
            pre_note = f"편집 전 AST 분기 열 `{pre}` → 편집 뒤 `{k}`(a241 이 갈래를 더함 — 아래 표의 a241 행)"
        rets = ", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in (ast.get("returns") or [])) or "없음"
        flm = [f"# Function Logic Map: `{spec['qualified']}`", "",
               f"- Source: `{ast['file']}` ({ast['start']['line']}-{ast['end']['line']})",
               f"- Qualified: `{spec['qualified']}`",
               f"- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` {ast['source_sha256'][:16]}…). {pre_note}.",
               f"- AST evidence: `ast.json` — AST branches {len(ast['branches'])} · returns {len(ast.get('returns') or [])}",
               "- Risk scan: `risk-pattern-report.md`", "",
               f"**역할.** {spec['role']}", "", f"**a241 편집.** {spec['edit']}", "",
               "## Inputs and invariants", "", "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
        for row in spec["inputs"]:
            flm.append("| " + " | ".join(row) + " |")
        flm += ["", f"불변식: {spec['invariant']}", "", "## Branches and early returns", "",
                f"Exact AST return positions: {rets}", "",
                "| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |", "|---|---|---|---|---|---|"]
        btm = [f"# Branch Test Map: `{spec['qualified']}`", "",
               f"- Source: `{ast['file']}` ({ast['start']['line']}-{ast['end']['line']}) — a241 L3 편집 뒤 판. AST branches {len(ast['branches'])}.",
               "- RED/GREEN 원문: `analysis/tdd/l3-red-static.txt` · `analysis/tdd/l3-green.txt`.", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in ast["branches"]:
            anchor = f"`{b['kind']} at {b['at']['line']}:{b['at']['column']}`"
            cond = f"`{line_of(src, b['at']['line'])}`"
            note = spec["notes"].get(b["id"])
            if note:
                flm.append(f"| {b['id']} | {anchor} | {cond} | 없음 | 지적 · 실패 문장 | {note[0]} — {note[1]} |")
                btm.append(f"| {b['id']} | {anchor} | {note[0]} | {note[1]} | {note[2]} | PASS(`analysis/tdd/l3-green.txt`) |")
            else:
                flm.append(f"| {b['id']} | {anchor} | {cond} | 기존 그대로 | 기존 그대로 | {spec['default_row']} |")
                btm.append(f"| {b['id']} | {anchor} | {cond} — 기존 경로 | {spec['default_row']} | {spec['test_default']} | 해당 없음 |")
        flm += ["", "## Calls and live bindings", "", "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        for row in spec["calls"]:
            flm.append("| " + " | ".join(row) + " |")
        if not spec["calls"]:
            flm.append("| (없음) | 시험 함수 — 지도 · 목록만 읽음 | 없음 | AST |")
        flm += ["", "## State mutations and fallbacks", "", f"- {spec['mutations']}", "",
                "## Safety conclusion", "", f"- Safe edit boundary: {spec['boundary']}", f"- High-risk impact: {spec['high_risk']}", ""]
        open(os.path.join(FL, d, "function-logic-map.md"), "w", encoding="utf-8").write("\n".join(flm))
        open(os.path.join(FL, d, "branch-test-map.md"), "w", encoding="utf-8").write("\n".join(btm) + "\n")
        print(d, len(ast["branches"]), k)


if __name__ == "__main__":
    main()
