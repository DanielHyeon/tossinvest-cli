#!/usr/bin/env python3
# a233 R1(rules 파일 거울 + 표류 시험, tasks 3.27) 구현자 변이. 브리프 「시험 · 변이」 최소 목록을 그대로 묶음:
#   V 선언 값 하나씩(키 묶음마다 · 뽑은 선언 전부 · 새 키 전부 · 문구가 대조하는 상수) — 표류 시험이 키 이름을 찍는지 + 행동 시험도 잡는지
#   R 뽑은 자리의 참조를 원래 리터럴로 되돌림(선언은 남김 — 값이 같아 동등, 잡는 시험이 있는지 보고용)
#   F 파일 쪽(값 한 글자 · 키 이름 · 줄 삭제 · 끝 줄바꿈 · 들여쓰기 · 파일 삭제)
#   W 표류 시험 비교를 약하게 한 판 + 파일 값 한 글자(다른 단언이 잡는지)
#   G 덤프에 리터럴 · 비시험 코드가 파일을 읽음 · 덤프 이름을 다른 코드가 씀 · rules-dump 갈래 · 유한 소수 가드
#   X 문구 속 숫자 하나씩(18 행)
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED ·
# 원본 sha256 불변. 바꾼 것: digest 가 rules/ 하위까지 셈 · 파일 삭제 변이 · 실패 메시지 앞 몇 줄(키 이름 · 「파일 없음」)을 결과에 실음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 가짜 전송 · 가짜 시계만 씀)
import hashlib, os, re, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1-mut-"
PKG = ns["PKG"]
RULES = "rules/rules-2026-12-13.json"
DELETE = "DELETE"


def digest():
    # 원본 패키지 무변이 확인 — rules/ 하위 파일까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


base_apply = ns["apply"]


def apply(m):
    # 파일 삭제 변이(F06)만 따로 — 나머지는 공용 앵커 규칙(정확히 한 번).
    # 쌍 가운데 세 칸짜리 (파일, 옛, 새) 는 다른 파일에 넣음(G12 — 두 파일에 걸친 변이).
    if m[2] != DELETE and any(len(p) == 3 for p in m[2]):
        for p in m[2]:
            f, old, new = p if len(p) == 3 else (m[1],) + tuple(p)
            bad = base_apply((m[0], f, [(old, new)], m[3]))
            if bad:
                return bad
        return None
    if m[2] == DELETE:
        p = os.path.join(ns["MUT"], m[1])
        if not os.path.isfile(p):
            return f"{m[0]}: {m[1]} not in copy"
        os.remove(p)
        return None
    return base_apply(m)


MSG = re.compile(r"(파일 없음|파일에만|코드에만| · 코드 |바이트만 다름|맞는 문구|≠ 상수|리터럴|읽는|import|rules-dump|rulesDec|1/3|키 |want|got)")


def run():
    r = subprocess.run(ns["MEMCAP"] + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=ns["MUT"],
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "signal: killed" in out:
        return "KILLED", ["memory cap " + ns["MEMCAP_MAX"]]
    if "[build failed]" in out or "[setup failed]" in out:
        return "BUILD-FAIL", [l for l in out.splitlines() if l.startswith("./")][:5]
    fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
    panic = re.findall(r"^panic: .*", out, re.M)
    if r.returncode == 0:
        return "SURVIVED", []
    # 실패 메시지 앞 네 줄(TestRules* 출력에서) — 키 이름을 찍었는지 결과에 남김.
    msgs = []
    for l in out.splitlines():
        s = l.strip()
        if s.startswith(("rules_dump_test.go:", "regime.", "atr.", "laneA.", "laneB.", "logicStopAuto.", "priority", "unknown_data.", "12-09", "version", "note")) and MSG.search(s):
            msgs.append("MSG " + s[:170])
        if len(msgs) == 4:
            break
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else []) + msgs


ns["digest"], ns["apply"], ns["run"] = digest, apply, run

AD = "account_day.go"
AC = "account.go"
RD = "rules_dump.go"
RT = "rules_dump_test.go"
M = [
    # --- V: 선언 값(키 묶음 · 뽑은 선언 · 새 키 · 문구 상수) ---
    ("V01", AC, [('atrFloorRatio     = ratio("0.0266667")', 'atrFloorRatio     = ratio("0.0266668")')], "ATR 하한 비율 → atr.min_pct_of_price"),
    ("V02", AC, [('maxStopPctOfPrice = ratio("0.25")', 'maxStopPctOfPrice = ratio("0.26")')], "손절 상한 비율 → atr.max_stop_pct_of_price · 문구 25%"),
    ("V03", AC, [('priceUnit   = map[Market]*big.Rat{MarketKR: ratio("1"), MarketUS: ratio("0.01")}', 'priceUnit   = map[Market]*big.Rat{MarketKR: ratio("1"), MarketUS: ratio("0.001")}')], "US 가격 단위 → atr.rounding.USD"),
    ("V04", "regime.go", [('RegimeNeutral: "0.7"', 'RegimeNeutral: "0.75"')], "국면 표 중립 상한 → regime.table[].max_exposure · 문구 70%"),
    ("V05", AC, [('usBelow200Cap = ratio("0.5")', 'usBelow200Cap = ratio("0.55")')], "새 키 regime.us_laneA_below200_cap"),
    ("V06", "regime_cap.go", [('capExcessAlert = ratio("0.1")', 'capExcessAlert = ratio("0.15")')], "새 키 regime.cap_excess_alert · 문구 10%p"),
    ("V07", "session.go", [("MarketKR: {loc: kst, entry: 9*60 + 35,", "MarketKR: {loc: kst, entry: 9*60 + 36,")], "새 키 entry_time_local.KR"),
    ("V08", "session.go", [('entry: 10 * 60}', 'entry: 10*60 + 1}')], "새 키 entry_time_local.US"),
    ("V09", "lanea.go", [('volumeBreakout  = ratio("1.5")', 'volumeBreakout  = ratio("1.6")')], "쪼갠 두 키 volume_multiple_min · ma60_exit_volume_mult"),
    ("V10", AD, [('indexGapBlockAt = ratio("-0.04")', 'indexGapBlockAt = ratio("-0.041")')], "뽑은 선언 index_gap_block_at · 사유 코드 4pct"),
    ("V11", AD, [('indexGapHalveAt = ratio("-0.03")', 'indexGapHalveAt = ratio("-0.031")')], "뽑은 선언 index_gap_halve_at"),
    ("V12", AD, [('stockGapHalveAt = ratio("-0.02")', 'stockGapHalveAt = ratio("-0.021")')], "뽑은 선언 stock_gap_halve_at"),
    ("V13", AC, [('stopATRMult   = ratio("3")', 'stopATRMult   = ratio("4")')], "손절 배수(두 키) · 문구 3 ATR"),
    ("V14", AC, [('targetATRMult = ratio("2")', 'targetATRMult = ratio("3")')], "목표 배수 · 문구 2 ATR"),
    ("V15", AC, [('halfQtyDivisor = ratio("2")', 'halfQtyDivisor = ratio("3")')], "뽑은 선언 target_partial(÷2) · 문구 1/2"),
    ("V16", AC, [('halfFracUnit = ratio("0.01")', 'halfFracUnit = ratio("0.001")')], "target_partial_unit 의 0.01"),
    ("V17", "valuation.go", [("valCoefEPS   = big.NewRat(11, 2)", "valCoefEPS   = big.NewRat(6, 1)")], "뽑은 선언 정밀식 EPS 계수"),
    ("V18", "valuation.go", [("valCoefBPS   = big.NewRat(9, 20)", "valCoefBPS   = big.NewRat(1, 2)")], "뽑은 선언 정밀식 BPS 계수"),
    ("V19", "valuation.go", [("valCoefDPS   = big.NewRat(4, 1)", "valCoefDPS   = big.NewRat(5, 1)")], "뽑은 선언 정밀식 DPS 계수"),
    ("V20", "valuation.go", [("valCoefScale = big.NewRat(9, 10)", "valCoefScale = big.NewRat(8, 10)")], "뽑은 선언 정밀식 배율"),
    ("V21", "laneb.go", [('laneBBuy        = ratio("0.5")', 'laneBBuy        = ratio("0.55")')], "laneB.min_upside(판정 사본만 — 같은 값 시험)"),
    ("V22", "laneb.go", [('legDiscount     = ratio("0.98")', 'legDiscount     = ratio("0.97")')], "laneB.entry_discount"),
    ("V23", "laneb.go", [("maxLegs         = 3", "maxLegs         = 4")], "laneB.tranches(checkBuyFields 가 참조)"),
    ("V24", "laneb.go", [('avgATRMult      = ratio("1.5")', 'avgATRMult      = ratio("1.6")')], "물타기 발동 배수"),
    ("V25", "laneb.go", [('avgQtyRatio     = ratio("0.03")', 'avgQtyRatio     = ratio("0.04")')], "물타기 수량 비율(qty_rule 조립)"),
    ("V26", AC, [("maxAveraging  = 3", "maxAveraging  = 4")], "averaging.max_tranches · 문구 3차"),
    ("V27", AC, [('stockMax      = ratio("0.4")', 'stockMax      = ratio("0.45")')], "쪼갠 두 키 max_position_pct · position_cap_pct"),
    ("V28", AC, [('ladderStepATRMult = ratio("1")', 'ladderStepATRMult = ratio("2")')], "뽑은 선언 sell_ladder.step_atr_mult"),
    ("V29", AC, [("laneBSteps    = 7 ", "laneBSteps    = 8 ")], "sell_ladder.steps · 문구 7단계"),
    ("V30", "logicstop.go", [("logicStopCBRatioMin = big.NewRat(3, 10)", "logicStopCBRatioMin = big.NewRat(4, 10)")], "cb_issue.ratio_min · 문구 30%"),
    ("V31", "opendart_audit.go", [('dartAuditNonCleanWords = []string{"부적정", "비적정", ', 'dartAuditNonCleanWords = []string{"부적정", ')], "논리 손절 낱말 bad_words"),
    ("V32", "supply_official.go", [('MarketUS: {false, "ONEQ"}', 'MarketUS: {false, "ONEQX"}')], "regime.index_by_account.USD(지어낸 기호)"),
    ("V33", "regime.go", [('RegimeOffense = "offense"', 'RegimeOffense = "offence"')], "국면 글자 → table[].regime · 새 키 국면이름"),
    ("V34", AC, [('EntryATR   string `json:"entry_atr"`', 'EntryATR   string `json:"entry_atr_x"`')], "entry_atr.store_field(json 태그)"),
    ("V35", AC, [('TradeReasonHalfUnavailable = "half_unavailable"', 'TradeReasonHalfUnavailable = "half_unavail"')], "target_partial_if_below_one_unit 사유 조립"),
    ("V36", "laneb.go", [("atrWindow       = 14 ", "atrWindow       = 15 ")], "atr.window"),
    ("V37", "report.go", [("prelimWeeks    = 4", "prelimWeeks    = 5")], "문구 상수 prelimWeeks(파일 밖)"),
    ("V38", "report.go", [("var judgeWeeks = []int{8, 10, 12}", "var judgeWeeks = []int{8, 11, 14}")], "문구 상수 judgeWeeks(2주 연장 · 파일 밖)"),
    ("V39", "regime.go", [("ma200Days = 200", "ma200Days = 199")], "문구 상수 ma200Days(파일 밖)"),
    ("V40", "universe.go", [("MarketUS: 500}", "MarketUS: 499}")], "문구 상수 universeTop US(파일 밖)"),
    ("V41", "edgar.go", [('"DividendsCommonStockCash", "DividendsCash",', '"DividendsCommonStockCash",')], "문구 상수 len(edgarDividendEvidence)(파일 밖)"),
    # --- R: 뽑은 자리의 참조를 원래 리터럴로(선언 남김 — 값이 같아 동등) ---
    ("R01", AD, [("chg.Cmp(indexGapBlockAt) <= 0", 'chg.Cmp(ratio("-0.04")) <= 0')], "참조 되돌림 indexGapBlockAt"),
    ("R02", AD, [("chg.Cmp(indexGapHalveAt) <= 0", 'chg.Cmp(ratio("-0.03")) <= 0')], "참조 되돌림 indexGapHalveAt"),
    ("R03", AD, [("chg.Cmp(stockGapHalveAt) <= 0", 'chg.Cmp(ratio("-0.02")) <= 0')], "참조 되돌림 stockGapHalveAt"),
    ("R04", AC, [("quo(qty, halfQtyDivisor)", 'quo(qty, ratio("2"))')], "참조 되돌림 halfQtyDivisor"),
    ("R05", AC, [("mul(atr, ladderStepATRMult)", 'mul(atr, ratio("1"))')], "참조 되돌림 ladderStepATRMult"),
    ("R06", "valuation.go", [("Mul(eps, valCoefEPS)", "Mul(eps, big.NewRat(11, 2))")], "참조 되돌림 valCoefEPS"),
    ("R07", "valuation.go", [("Mul(bps, valCoefBPS)", "Mul(bps, big.NewRat(9, 20))")], "참조 되돌림 valCoefBPS"),
    ("R08", "valuation.go", [("Mul(dps, valCoefDPS)", "Mul(dps, big.NewRat(4, 1))")], "참조 되돌림 valCoefDPS"),
    ("R09", "valuation.go", [("v.Mul(v, valCoefScale)", "v.Mul(v, big.NewRat(9, 10))")], "참조 되돌림 valCoefScale"),
    ("R10", AC, [("leg > maxLegs ||", "leg > 3 ||")], "참조 되돌림 checkBuyFields maxLegs"),
    # --- F: 파일 쪽 ---
    ("F01", RULES, [('"max_stop_pct_of_price": 0.25,', '"max_stop_pct_of_price": 0.26,')], "파일 값 한 글자"),
    ("F02", RULES, [('"cap_excess_alert": 0.1', '"cap_excess_alerts": 0.1')], "파일 키 이름 하나"),
    ("F03", RULES, [('      "recompute": false,\n', '')], "파일 줄 하나 삭제"),
    ("F04", RULES, [("  }\n}\n", "  }\n}")], "파일 끝 줄바꿈 삭제"),
    ("F05", RULES, [('  "atr": {\n    "window": 14,', '  "atr": {\n     "window": 14,')], "파일 들여쓰기 한 칸(잎 같음)"),
    ("F06", RULES, DELETE, "파일 삭제 → 「파일 없음」(건너뜀 아님)"),
    # --- W: 표류 시험 비교를 약하게 + 파일 값 한 글자 ---
    ("W01", RT, [("\tif !bytes.Equal(got, want) {\n", "\tif len(got) != len(want) {\n")], "바이트 비교 → 길이 비교(+ F01 같은 파일 값)"),
    ("W02", RT, [("\t\tswitch {\n\t\tcase !inC:", "\t\tif strings.HasPrefix(k, \"atr.\") {\n\t\t\tcontinue\n\t\t}\n\t\tswitch {\n\t\tcase !inC:")], "잎 비교에서 atr 묶음 건너뜀(+ F01 같은 파일 값)"),
    # --- G: 가드 ---
    ("G01", RD, [("rulesNum(atrFloorRatio)", 'rulesNum(ratio("0.0266667"))')], "덤프에 글자→수 호출(같은 값) → 리터럴 0 시험"),
    ("G02", RD, [('{"window", atrWindow},', '{"window", 14},')], "덤프에 수 리터럴(같은 값) → 리터럴 0 시험"),
    ("G03", "run_cmd.go", [("const officialHTTPTimeout = 15 * time.Second", 'const officialHTTPTimeout = 15 * time.Second\n\nvar _, _ = os.ReadFile("rules/rules-2026-12-13.json")')], "비시험 코드가 파일을 읽음(경로 글자)"),
    ("G04", "state.go", [("import (\n", 'import (\n\t_ "embed"\n'), ("const maxFillDays = 10", "const maxFillDays = 10\n\n//go:embed rules/rules-2026-12-13.json\nvar rulesEmbedded []byte")], "비시험 코드가 embed 로 파일을 실음"),
    ("G05", "report.go", [("var judgeWeeks = []int{8, 10, 12}", "var judgeWeeks = []int{8, 10, 12}\n\nvar _ = rulesTree")], "덤프 이름을 cli 밖 코드가 씀"),
    ("G06", "cli.go", [('if args[0] == "rules-dump" {', 'if false && args[0] == "rules-dump" {')], "rules-dump 갈래 끔(상태 루트로 흘러감)"),
    ("G07", "cli.go", [('\t\t\tfmt.Fprintln(stderr, "a233-lane-paper-compare:", err)\n\t\t\treturn 1\n\t\t}\n\t\treturn 0\n\t}\n\tstate, asOf',
                        '\t\t\tfmt.Fprintln(stderr, "a233-lane-paper-compare:", err)\n\t\t\treturn 0\n\t\t}\n\t\treturn 0\n\t}\n\tstate, asOf')], "rules-dump 쓰기 실패를 성공으로"),
    ("G08", RD, [("\tif !exact {\n", "\tif false && !exact {\n")], "유한 소수 가드 끔(1/3 을 반올림 숫자로)"),
    ("G09", RD, [('{"steps", laneBSteps},', '{"steps", maxAveraging},')], "덤프가 다른 선언을 찍음(키 ↔ 선언 짝 어긋남)"),
    # 외부 리뷰 1회(r1-self-review.txt) 지적을 닫은 가드의 변이
    ("G10", RD, [('atrFloorNone: fmt.Sprintf("없음 — ATR%d 가 양수가 아니면 결측(%s), 그 밖은 atr.min_pct_of_price 하한으로 채움", atrWindow, ReasonATRZero),',
                  'atrFloorNone: "없음 — ATR14 가 양수가 아니면 결측(" + ReasonATRZero + "), 그 밖은 atr.min_pct_of_price 하한으로 채움",')], "덤프 글자에 손 숫자 ATR14(같은 바이트) → 글자 속 숫자 0 시험"),
    ("G11", RD, [('json.Number("0.7"), now.usBelow200,', 'json.Number("0.7"), json.Number("0.5"),')], "머리 「지금」 에 손 값(같은 바이트) → 지금 = now 필드 시험"),
    ("G12", "regime.go", [("\tma200Days = 200\n", "\tma200Days = 200\n\trulesKRWIndex = \"KOSPI\"\n"),
                          (RD, '{"KRW", supplyIndex[MarketKR].symbol}', '{"KRW", rulesKRWIndex}')], "다른 파일에 거울 전용 값 + 덤프가 그것을 찍음(같은 바이트) → 덤프 이름 쓰임 시험"),
    ("G13", "report.go", [("var judgeWeeks = []int{8, 10, 12}", 'var judgeWeeks = []int{8, 10, 12}\n\nvar _ = "cap_excess_alert"')], "비시험 코드에 거울 전용 키 글자 → 읽는 코드 0 시험"),
    ("G14", RD, [("rulesNum(sub(rulesUnity, legDiscount))", "rulesNum(sub(add(rulesUnity, rulesUnity), add(rulesUnity, legDiscount)))")], "단위원으로 수 조립(같은 바이트) → rulesUnity 참조 하나 시험"),
    ("G15", RD, [('rulesJSONTag(Position{}, "EntryATR")', 'rulesJSONTag(Position{}, "EntryAtr")')], "없는 필드 태그 → 빈 store_field 대신 멈춤"),
    ("F07", RULES, [('    "window": 14,\n    "method": "simple_mean_true_range",', '    "method": "simple_mean_true_range",\n    "window": 14,')], "파일 키 순서만 바꿈 → 키 순서 어긋남 이름"),
    ("X19", "report.go", [("var judgeWeeks = []int{8, 10, 12}", "var judgeWeeks = []int{8, 10, 13}")], "연장 간격이 갈림(2주 문구 그대로) → 간격 전부 시험"),
    # --- X: 문구 속 숫자 ---
    ("X01", "regime.go", [('중립 70%"', '중립 71%"')], "문구 중립 70%"),
    ("X02", "report.go", [("시총 상위 500)", "시총 상위 501)")], "문구 상위 500"),
    ("X03", "report.go", [('"52주 고가가 진입가 아래 — 2 ATR 기준 적용"', '"52주 고가가 진입가 아래 — 3 ATR 기준 적용"')], "문구 2 ATR 기준"),
    ("X04", "report.go", [('"US 배당 증거 개념 9 개', '"US 배당 증거 개념 8 개')], "문구 개념 9 개"),
    ("X05", "report.go", [("관측 4주 이상", "관측 5주 이상")], "문구 관측 4주"),
    ("X06", "report.go", [(") — 2주 연장", ") — 3주 연장")], "문구 2주 연장"),
    ("X07", "report.go", [("200일선 첫 계산일", "201일선 첫 계산일")], "문구 200일선 첫 계산일"),
    ("X08", "report.go", [("(200봉 미만)", "(201봉 미만)")], "문구 200봉 미만"),
    ("X09", "report.go", [("≥ 30%%", "≥ 31%%")], "문구 전환사채 30%"),
    ("X10", "report.go", [("익절(목표가 1/2)", "익절(목표가 1/3)")], "문구 목표가 1/2(머리)"),
    ("X11", "report.go", [("min 의 2 ATR 쪽", "min 의 3 ATR 쪽")], "문구 min 의 2 ATR"),
    ("X12", "report.go", [("종가의 25%%", "종가의 26%%")], "문구 25% 초과"),
    ("X13", "report.go", [("(7단계 종료)", "(6단계 종료)")], "문구 7단계 종료"),
    ("X14", "report.go", [('"3차 소진(averaging_exhausted)"', '"4차 소진(averaging_exhausted)"')], "문구 3차 소진"),
    ("X15", "report.go", [('"3 ATR 손절 — "', '"4 ATR 손절 — "')], "문구 3 ATR 손절"),
    ("X16", "report.go", [('"목표가 1/2 익절 — "', '"목표가 1/3 익절 — "')], "문구 목표가 1/2 익절"),
    ("X17", "report_v4.go", [("+ 10%%p 초과", "+ 11%%p 초과")], "문구 10%p"),
    ("X18", AD, [('"gap_index_down_4pct"', '"gap_index_down_5pct"')], "사유 코드 4pct"),
]
# W01 · W02 는 시험을 약하게 한 판에 파일 값 한 글자(F01)를 같이 넣음 — 약한 비교만으로는 아무것도 틀리지 않으므로.
F01 = M[[m[0] for m in M].index("F01")]
ns["M"] = M

base_apply_w = apply


def apply_w(m):
    bad = base_apply_w(m)
    if bad or not m[0].startswith("W"):
        return bad
    return base_apply(F01)


ns["apply"] = apply_w

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        p = os.path.join(PKG, f)
        if reps == DELETE:
            if not os.path.isfile(p):
                bad += 1
                print("MISSING", mid, f)
            continue
        for r in reps:
            f2, a, b = r if len(r) == 3 else (f,) + tuple(r)
            s = open(os.path.join(PKG, f2), encoding="utf-8").read()
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
