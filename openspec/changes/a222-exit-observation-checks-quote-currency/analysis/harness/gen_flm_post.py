#!/usr/bin/env python3
"""a222 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(1.4 gen_flm_preedit.py 를 a220 gen_flm_post.py 와 같은 방식으로 판 표기 · 문장 · 커버리지 입력만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage-post.json(편집 후 커버리지로 잰 분기별 시험) · tdd/red.txt 로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 생산 함수의 시험 대응 · RED 판정은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · a222 편집 결과 ·
입력 · 불변식 · 안전 결론 문장뿐. 편집 결과 문장은 design D1~D4(freeze 99df104b4)와 실제 diff(3.1 750476ec0 · 3.2 4def38ff2)를 옮긴 것이다.
예외: fakePrices.Prices 는 _test.go 안 헬퍼라 go cover 가 재지 않음 — 그 분기의 시험 대응은 아래 STATIC 의 (파일, 줄 정규식) 출현을
감싸는 Test 함수를 소스에서 기계로 찾아 적음(rg 와 같은 검색, 손으로 고른 이름 0).
사용: python3 -I gen_flm_post.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_post.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a222-exit-observation-checks-quote-currency"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a222 3.1 RED `750476ec0` · 3.2 GREEN `4def38ff2` · 4.3 구현 리뷰 수리)"

# (파일, 함수, 역할, a222 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/exitloop.go", "ExitObserver.ObserveOnce",
     "청산 관측 한 주기: 체결 감지 양보(B1) → 작업 집합(B2 오류 · B3 비어 있음 → a090 settle) → 시세 한 번(`observe`, B4 오류 → 계정 두절 사다리) → "
     "포지션 순회(B5): 기호로 시세 조회(B6 없음 → `no_quote` 미관측) · 통화 대조(B7 오규모 → `quote_currency_mismatch` 미관측) · 사용 임대(B8 만료 → `quote_expired` 미관측) · 통화 경고 래치 · 판정 진입(`noteJudged` · `judge`, B9 첫 오류 보존) → "
     "통화 경고 래치 정리 → source age 보고 → a090 `settleUnobserved`.",
     "D1 · D2(3.2): B6(`!ok` → `no_quote`) 의 `continue` 뒤에 대입 `currency := quoteCurrencyCheck(quote.Currency, state.position.Market, "
     "state.state.EntryPrice, state.state.HighWater, quote.Price)` 와 새 갈래 B7(`currency == quoteCurrencyMisScaled` → "
     "`o.noteUnobservedCause(&cycle, id, unobservedQuoteCurrencyMismatch)` · `continue`)을 둠. 옛 B7(`quoteUsable`)은 B8, 옛 B8(judge 오류)은 B9 로 밀림. "
     "B8 통과 뒤 · `cycle.Judged++` 앞에 `o.noteQuoteCurrency(state, currency, quote.Currency)` 호출 하나 — 꼬리표만 엇갈린 시세의 경고(연속 구간 래치) · "
     "래치 해제(r2 P2-2 · P3-5). 술어(방향 · big.Rat · CanonicalDecimal · 고점 기준) · 래치는 새 파일 exit_quote_currency.go 의 새 함수. "
     "4.3(구현 리뷰 P3-4): 순회 뒤 · `reportSourceAge` 앞에 `o.pruneQuoteCurrencyWarned(&cycle)` 호출 하나(분기 없음) — 경고 래치를 이번 주기 a090 held 로 정리"
     "(체결 나이 래치와 같은 기준). B1~B6 · defer 순서 · `observe` 호출 · `reportSourceAge` · `settleUnobserved` 순서 무편집.",
     [("`state.position.Market`", "\"kr\" · \"us\"(대소문자 · 공백 무관), 그 밖 = 모름", "journal positions(`workingSet`)", "D1: 모름 → 거르지 않음(지금처럼 판정)"),
      ("(D1 새로 읽음) `quote.Currency`", "브로커 원문 — KRW · USD · 빈 값 · enum 밖", "`observe` B7 뒤 리터럴 ← `domain.Quote.Currency` ← `official.adaptPrices` L174", "빈 · 모름 → 거르지 않음"),
      ("(D1 새로 읽음) `state.state.EntryPrice` · `state.state.HighWater` · `quote.Price`", "양수 십진 문자열", "`workingSet` 이 채운 `journal.ExitState`(exit_state.go L108) · `observe` B7 뒤 리터럴 `decimalOf`", "진입가 · 시세가 유한 양수 십진이 아니면 규모 판단 불가 → 거르지 않음(꼬리표가 엇갈리면 경고만); 고점이 아니면 진입가만 기준"),
      ("`quotes`", "관리 기호 → 관측가(양수 · 유한 · 시각 유효)", "`observe` 반환", "B4 오류 → `checkOutage`, 순회 없음")],
     "불변식: 판정 진입(`noteJudged`)에 닿지 못한 보유 포지션은 원인과 함께 a090 미관측 집계에 들어감(조용한 건너뛰기 없음 — exit-policy spec 「미관측」). "
     "시세 읽기는 주기당 `observe` 한 번(브로커 호출 수 불변). `settleUnobserved` 는 모든 판정 뒤 한 번. 새 갈래는 쓰기 · 브로커 호출 없음.",
     "- Safe edit boundary: B6 뒤 대입 · 거름 갈래 B7 · B8 뒤 경고 호출 하나 · 순회 뒤 래치 정리 호출 하나(+ 새 파일의 술어 · 경고 래치 · 정리, exit_unobserved.go 원인 const 블록의 상수 하나, observedQuote · ExitObserver 필드, obs EventType 상수).\n"
     "- High-risk impact: yes(손절 · 익절 판정 진입 문 — 거른 주기에는 그 포지션의 손절도 판정되지 않음; 지속되면 a090 critical 알림 · 진입 강화)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.observe",
     "주기의 시세 읽기 한 번: `Retrier.Query`(Critical 우선) 안에서 `Prices` 호출(B1 오류 반환) → 요청 기호 집합(B2) → 응답 순회(B3): 미요청 · 0 이하 · NaN · Inf 거름(B4), "
     "`FetchedAt` 없음 = 주기 대체(B5), 미래 · 증거 수명 초과 거름(B6 · B7) → `observedQuote` 구성(B7 뒤) → 하나도 없으면 EvidenceInvalid(B8) → 대체 순번 복구(B9~B15).",
     "D3(3.2): B7 뒤 `observedQuote{…}` 리터럴에 `Currency: q.Currency` 키 하나(원문 그대로 — 정규화 · 거름은 `ObserveOnce`). 분기 · 거름 · Retrier · 대체 순번 무편집 "
     "(AST 분기 15 그대로). 여기서 거르지 않는 이유: 시장을 모르고, 유일 관리 기호를 거르면 B8 `NewEvidenceInvalidError` → Retrier 재시도로 브로커 호출이 늘 수 있음(edit-surface §1).",
     [("`symbols`", "관리 기호(`symbolsOf(states)`)", "`ObserveOnce`", "빈 목록은 B3(ObserveOnce) 이 먼저 return"),
      ("(D3 새로 읽음) `q.Currency`", "브로커 원문 문자열", "`official.adaptPrices` L174", "읽기만 — 실패 없음"),
      ("`q.Last` · `q.FetchedAt`", "양수 유한 · 유효 시각", "`adaptPrices`", "B4 · B7 `continue`")],
     "불변식: `Prices` 호출은 Retrier 안 한 번(재시도는 Retrier 규칙). `leaseAnchor` 대입 1 · 필드 1(a111 census `TestA111ObserverUsesClockLeaseHelpersForTheUseLease`), "
     "`SourceTimestamp` 출현 2(a163 census). D3 는 두 census 의 수를 바꾸지 않음(새 키는 `Currency`).",
     "- Safe edit boundary: B7 뒤 observedQuote 리터럴 키 하나.\n"
     "- High-risk impact: 간접(관측가 운반 — 판정이 읽는 필드 Price · FetchedAt · Source · leaseAnchor 불변, 새 필드는 `ObserveOnce` 거름만 읽음)."),
    ("internal/app/engine/exitloop_test.go", "fakePrices.Prices",
     "시험 가짜 시세 판독기(헬퍼): 호출 기록 → `err` 설정이면 오류(B1) → 요청 기호마다(B2) 가격이 있으면(B3) 통화 꼬리표 기본은 기호 모양(숫자만 → `\"KRW\"`, 그 밖 → `\"USD\"`, B4), `currencies` 에 지정이 있으면 그 값(B5).",
     "D4(3.1): B3 블록 안 기본 꼬리표 결정에 새 갈래 B4(`strings.IndexFunc(s, 숫자 아님) >= 0` → `\"USD\"`)를 둠 — 숫자로만 된 기호는 `\"KRW\"` 그대로. "
     "명시 맵 갈래(옛 B4)는 B5 로 밀리고 무편집(지정이 기본을 이김). 규칙 고정 시험 `TestA222FakePricesTagsBySymbolShape`.",
     [("`symbols`", "관측자가 요청한 기호", "`observe` · `observeCandidates`", "—"),
      ("`f.last`", "기호 → 가격", "시험(`h.quote` · `holds` · 직접 대입)", "없는 기호 = 응답에서 빠짐(B3 거짓)"),
      ("`f.currencies`", "기호 → 꼬리표", "`driverHarness.holdsMarket`(reconcileloop_test.go L193-203)", "지정이 기본을 이김(B4)")],
     "불변식: 시험 헬퍼 — 생산 상태 · 외부 호출 없음. 편입 경로의 US 시험은 전부 `currencies` 로 꼬리표를 지정(adoption_include_test.go 3 자리) — D4 는 그 값을 바꾸지 않음. US 기호(AAPL 등)의 기본이 USD 가 되어 a222 통화 대조에 걸리지 않음.",
     "- Safe edit boundary: B3 블록 안 기본 꼬리표 결정(B4 한 갈래).\n"
     "- High-risk impact: 간접(시험 픽스처 — 잘못 고치면 US 시험이 C1 에 걸러져 a219 시험 8 이 거짓 실패하거나, KR 포지션에 USD 를 붙여 손절 시험이 거짓으로 바뀜)."),
]

# fakePrices.Prices 분기 → 그 분기를 만드는 시험 소스 출현(파일, 줄 정규식). 감싸는 Test 함수 이름은 소스에서 기계로 찾음.
STATIC = {
    "B1": [("internal/app/engine/a092_exit_cycle_records_only_test.go", r"h\.prices\.err = ")],
    "B2": [("internal/app/engine/exitloop_test.go", r"h\.quote\(")],
    "B3": [("internal/app/engine/a163_source_age_report_test.go", r"delete\(f\.prices\.last"),
           ("internal/app/engine/reconcileloop_test.go", r"delete\(h\.prices\.last")],
    "B4": [("internal/app/engine/a222_quote_currency_test.go", r"\"AAPL\": \"USD\""),
           ("internal/app/engine/a219_us_trailing_floor_test.go", r"a218Cycle\(t, h, \"AAPL\"")],
    "B5": [("internal/app/engine/adoption_include_test.go", r"h\.holdsMarket\(\"us\""),
           ("internal/app/engine/a222_quote_currency_test.go", r"f\.prices\.currencies\[symbol\] = currency")],
}
DECL = re.compile(r"^func (Test\w+)\(t \*testing\.T\)")


def static_tests(bid: str) -> list[str]:
    out = []
    for file, pattern in STATIC.get(bid, []):
        current = None
        for line in (ROOT / file).read_text(encoding="utf-8").splitlines():
            m = DECL.match(line)
            if m:
                current = m.group(1)
            elif current and re.search(pattern, line) and f"{file}:{current}" not in out:
                out.append(f"{file}:{current}")
    return out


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
        helper = file.endswith("_test.go")
        rows = cov.get(d.name, {})
        lines_sorted = sorted(b["at"]["line"] for b in brs)

        def ret_after(line: int) -> str:
            nxt = [x for x in lines_sorted if x > line]
            bound = nxt[0] if nxt else e + 1
            found = [r["at"]["line"] for r in rets if line <= r["at"]["line"] < bound]
            return f"return(L{found[0]})" if found else "—"

        def tests_for(bid: str) -> tuple[str, str]:
            if helper:
                names = static_tests(bid)
                if not names:
                    return ("정적 대응 없음", "—")
                shown = ", ".join(short(k) for k in names[:2]) + (f" 외 {len(names) - 2}" if len(names) > 2 else "")
                return (f"정적(소스 출현): {shown}", "해당 없음(헬퍼 — go cover 밖, 정적 대응)")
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
            if helper:
                return "해당 없음(헬퍼 — 정적 대응; RED 분류는 red.txt 머리)"
            taken = [k.split(":", 1)[1] for k in rows.get(bid, {}).get("taken", [])]
            failed = sorted(t for t in taken if t in red_failed)
            if failed:
                return "FAIL(red.txt): " + ", ".join(f"`{t}`" for t in failed[:2]) + (f" 외 {len(failed) - 2}" if len(failed) > 2 else "")
            return "RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류)"

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        cover_note = ("- 시험 대응: 헬퍼(_test.go)라 go cover 밖 — `harness/gen_flm_post.py` STATIC 의 소스 출현을 감싸는 Test 함수(기계 검색)."
                      if helper else
                      "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.")
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`", cover_note, "",
               f"**역할.** {role}", "", f"**a222 편집 결과(3.1 · 3.2).** {plan}", "",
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
            seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(post-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 63905ba96 · 2.1 문장 정정 4a8495c1f).", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: " +
               ("정적 대응(헬퍼 — go cover 밖)." if helper else "편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`)."), "",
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
        note = (f"\n분류(a222 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 검토 후보 — 편집 후 소스 기준" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a222 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
