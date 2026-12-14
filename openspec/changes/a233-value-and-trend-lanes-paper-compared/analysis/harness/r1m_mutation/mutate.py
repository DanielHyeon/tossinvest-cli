#!/usr/bin/env python3
# a233 R1m(거울 정리 — 식 안 숫자를 이름으로 뽑기 · 45행 거울 · 판 2026-12-14, 사람 결정 D10 116 · D10 117) 구현자 변이.
# 묶음(인자로 고름):
#   pre    ⓪ — 뽑기 「전」 코드에서 식 안 숫자를 한 칸 올림(정수 +1, 비율 글자는 마지막 자리 +1). 같은 역할의 숫자가 한 함수에 여러 번 나오면
#            전부 함께 올림(뽑은 뒤 선언 한 곳을 올리는 것과 같은 변이 — 예: 항목 7 의 20일선은 목록 · ma[20] 세 곳).
#   post   ① — 뽑은 「뒤」 코드에서 새 선언 한 곳의 값을 한 칸 올림(같은 18 개, 선언 쪽 앵커).
#   mirror ②③ — 거울 · 리포트 쪽(키가 다른 선언을 읽음 · 쪼갠 두 키 맞바꿈 · 판 글자 · 사유 코드 하나 뺌 · 키 자리 예외 넓힘 · 경고 조건).
# 틀은 l1r_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> <pre|post|mirror> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
GROUP = sys.argv[2]
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[3:] if a != "--dry"]
ns = {"__name__": "r1m_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest


def apply(m):
    # 쌍은 (옛, 새) 또는 (옛, 새, n) — n 은 그 파일에서 정확히 맞아야 하는 수(전부 바꿈). 수가 다르면 NOT_APPLIED.
    mid, f, pairs, _ = m
    p = os.path.join(ns["MUT"], f)
    s = open(p, encoding="utf-8").read()
    for pr in pairs:
        old, new = pr[0], pr[1]
        want = pr[2] if len(pr) > 2 else 1
        n = s.count(old)
        if n != want or old == new:
            return f"{mid} matches {n} places in {f} (want {want}): {old[:60]!r}"
        s = s.replace(old, new)
    open(p, "w", encoding="utf-8").write(s)
    return None


ns["apply"] = apply

LA, LB, VA, AB, RP, ED, AD = "lanea.go", "laneb.go", "valuation.go", "assemble_laneb.go", "report.go", "edgar.go", "account_day.go"
I7 = "[]int{5, 20, 60, 120}"

PRE = [
    # 행 18 — 항목 7 이평(일 5 · 20 · 60 · 120, 주 20, 월 10). 목록과 ma[n] 색인을 함께 올림.
    ("P18a", LA, [(I7, "[]int{6, 20, 60, 120}"), ("ma[5]", "ma[6]")], "행 18 항목 7 5일선 5 → 6"),
    ("P18b", LA, [(I7, "[]int{5, 21, 60, 120}"), ("ma[20]", "ma[21]", 3)], "행 18 항목 7 20일선 20 → 21"),
    ("P18c", LA, [(I7, "[]int{5, 20, 61, 120}"), ("ma[60]", "ma[61]", 2)], "행 18 항목 7 60일선 60 → 61"),
    ("P18d", LA, [(I7, "[]int{5, 20, 60, 121}"), ("ma[120]", "ma[121]")], "행 18 항목 7 120일선 120 → 121"),
    ("P18e", LA, [("meanOf(periodCloses(weeks(s)), 20)", "meanOf(periodCloses(weeks(s)), 21)")], "행 18 항목 7 20주선 20 → 21"),
    ("P18f", LA, [("meanOf(periodCloses(months(s)), 10)", "meanOf(periodCloses(months(s)), 11)")], "행 18 항목 7 10개월선 10 → 11"),
    # 행 19 — 목표 뒤 20일선 이탈 전량.
    ("P19", LA, [("ma20, err20 := maClose(s, 20)", "ma20, err20 := maClose(s, 21)")], "행 19 목표 뒤 이탈 20일선 20 → 21"),
    # 행 20 — 역배열 2차 20일선 · 3차 60일선 회복.
    ("P20a", LA, [("\t\t\tn := 20\n", "\t\t\tn := 21\n")], "행 20 역배열 2차 20일선 20 → 21"),
    ("P20b", LA, [("\t\t\t\tn = 60\n", "\t\t\t\tn = 61\n")], "행 20 역배열 3차 60일선 60 → 61"),
    # 행 26 — 재진입 주봉 바닥 6주(두 곳 함께).
    ("P26", LB, [("len(w) < 6", "len(w) < 7"), ("w[len(w)-6]", "w[len(w)-7]")], "행 26 주봉 바닥 6주 → 7"),
    # 행 28 — 간이식 EPS × 10.
    ("P28", VA, [("big.NewRat(10, 1)", "big.NewRat(11, 1)")], "행 28 간이식 EPS 배수 10 → 11"),
    # 행 36 — 상승여력 1e-6 내림 · 소수 6자리.
    ("P36a", AB, [('ratio("0.000001")', 'ratio("0.000002")')], "행 36 상승여력 내림 단위 0.000001 → 0.000002"),
    ("P36b", AB, [("FloatString(6)", "FloatString(7)")], "행 36 상승여력 소수 자릿수 6 → 7"),
    # 행 40 — 중립(20일선 아래 · 200일선 위) 판정일 30% 초과 경고: 10n > 3·obs.
    ("P40a", RP, [("10*n > 3*obs", "11*n > 3*obs")], "행 40 경고 분모 10 → 11"),
    ("P40b", RP, [("10*n > 3*obs", "10*n > 4*obs")], "행 40 경고 분자 3 → 4"),
    # 행 41 — US 무배당 판정 3 회계연도.
    ("P41", ED, [("a.fy-3", "a.fy-4")], "행 41 US 무배당 회계연도 3 → 4"),
    # 행 42 — 리포트 묶음 「52주 고가 대비 -40%」 0.6.
    ("P42", RP, [('ratio("0.6")', 'ratio("0.7")')], "행 42 52주 고가 깊은 묶음 0.6 → 0.7"),
    # 행 45 — 갭 「절반」 배율 0.5.
    ("P45", AD, [('half := ratio("0.5")', 'half := ratio("0.6")')], "행 45 갭 절반 배율 0.5 → 0.6"),
]

POST = [
    # 뽑은 뒤 — 새 선언 한 곳의 값을 한 칸 올림(pre 와 같은 18 개, 선언 쪽 앵커).
    ("Q18a", LA, [("laneAItem7MA5Days          = 5 ", "laneAItem7MA5Days          = 6 ")], "행 18 laneAItem7MA5Days 5 → 6"),
    ("Q18b", LA, [("laneAItem7MA20Days         = 20 ", "laneAItem7MA20Days         = 21 ")], "행 18 laneAItem7MA20Days 20 → 21"),
    ("Q18c", LA, [("laneAItem7MA60Days         = 60 ", "laneAItem7MA60Days         = 61 ")], "행 18 laneAItem7MA60Days 60 → 61"),
    ("Q18d", LA, [("laneAItem7MA120Days        = 120 ", "laneAItem7MA120Days        = 121 ")], "행 18 laneAItem7MA120Days 120 → 121"),
    ("Q18e", LA, [("laneAItem7MA20Weeks        = 20 ", "laneAItem7MA20Weeks        = 21 ")], "행 18 laneAItem7MA20Weeks 20 → 21"),
    ("Q18f", LA, [("laneAItem7MA10Months       = 10 ", "laneAItem7MA10Months       = 11 ")], "행 18 laneAItem7MA10Months 10 → 11"),
    ("Q19", LA, [("laneATargetBreakMA20Days   = 20 ", "laneATargetBreakMA20Days   = 21 ")], "행 19 laneATargetBreakMA20Days 20 → 21"),
    ("Q20a", LA, [("laneAInverseTranche2MADays = 20 ", "laneAInverseTranche2MADays = 21 ")], "행 20 laneAInverseTranche2MADays 20 → 21"),
    ("Q20b", LA, [("laneAInverseTranche3MADays = 60 ", "laneAInverseTranche3MADays = 61 ")], "행 20 laneAInverseTranche3MADays 60 → 61"),
    ("Q26", LB, [("const laneBReentryBottomWeeks = 6\n", "const laneBReentryBottomWeeks = 7\n")], "행 26 laneBReentryBottomWeeks 6 → 7"),
    ("Q28", VA, [("recordValuationQuickEPSMult = big.NewRat(10, 1)", "recordValuationQuickEPSMult = big.NewRat(11, 1)")], "행 28 recordValuationQuickEPSMult 10 → 11"),
    ("Q36a", AB, [('var laneBUpsideFloorUnit = ratio("0.000001")', 'var laneBUpsideFloorUnit = ratio("0.000002")')], "행 36 laneBUpsideFloorUnit 0.000001 → 0.000002"),
    ("Q36b", AB, [("const laneBUpsideFloorDigits = 6\n", "const laneBUpsideFloorDigits = 7\n")], "행 36 laneBUpsideFloorDigits 6 → 7"),
    ("Q40a", RP, [("reportNeutralWarnOverDen = 10 ", "reportNeutralWarnOverDen = 11 ")], "행 40 reportNeutralWarnOverDen 10 → 11"),
    ("Q40b", RP, [("reportNeutralWarnOverNum = 3 ", "reportNeutralWarnOverNum = 4 ")], "행 40 reportNeutralWarnOverNum 3 → 4"),
    ("Q41", ED, [("const dividendUSNoDividendFiscalYears = 3\n", "const dividendUSNoDividendFiscalYears = 4\n")], "행 41 dividendUSNoDividendFiscalYears 3 → 4"),
    ("Q42", RP, [('var reportTargetDeepHigh52Ratio = ratio("0.6")', 'var reportTargetDeepHigh52Ratio = ratio("0.7")')], "행 42 reportTargetDeepHigh52Ratio 0.6 → 0.7"),
    ("Q45", AD, [('laneAEntryGapHalveFactor = ratio("0.5")', 'laneAEntryGapHalveFactor = ratio("0.6")')], "행 45 laneAEntryGapHalveFactor 0.5 → 0.6"),
]

ST = "state.go"
HASH = [
    # ①′ 입력 해시가 판을 안 덮게(D10 118 A) — stageInputsHash.
    ("H1", ST, [("\tif in.Rules == nil {\n\t\treturn sha256.Sum256(inRaw), nil", "\tif true {\n\t\treturn sha256.Sum256(inRaw), nil")], "판을 빼지 않고 전체 해시"),
    ("H2", ST, [("\t\treturn sha256.Sum256(inRaw), nil\n\t}\n\tmember", "\t\tb, _ := json.Marshal(in)\n\t\treturn sha256.Sum256(append(b, '\\n')), nil\n\t}\n\tmember")], "판 없는 기록도 다시 인코딩해 해시"),
    ("H3", ST, [("if !bytes.HasSuffix(inRaw, tail) {", "if !bytes.HasSuffix(inRaw, tail) && false {")], "모양 가드(마지막 멤버) 제거"),
    ("H4", ST, [("err != nil || again.Rules != nil {", "err != nil {")], "두 번 적힘 가드 제거"),
    ("H5", ST, [('rest := slices.Concat(inRaw[:len(inRaw)-len(tail)], []byte("}\\n"))', 'rest := slices.Concat(inRaw[:len(inRaw)-len(tail)], []byte("}"))')], "뺀 뒤 줄바꿈을 붙이지 않음"),
    ("H6", ST, [('rest := slices.Concat(inRaw[:len(inRaw)-len(tail)], []byte("}\\n"))',
                 'rest := slices.Concat(inRaw[:bytes.LastIndex(inRaw[:len(inRaw)-len(tail)], []byte(",\\""))], []byte("}\\n"))')], "판 멤버 앞의 다른 마지막 멤버까지 뺌"),
]

RD, RT = "rules_dump.go", "rules_dump_test.go"
MIRROR = [
    # ② 거울 · 판(D10 116 · 117) — 거울 쪽 변이(브리프 「거울 쪽 변이 6개 이상」). 같은 값을 다른 선언에서 읽는 변이는 거울 바이트가 같아 표류 시험으로는 못 봄(한계 — 보고).
    ("R1", RD, [('{"pass_score", laneAPass},', '{"pass_score", laneAFull},')], "키가 다른 선언(값 다름)을 읽음"),
    ("R2", RD, [('{"ma20_days", laneAItem7MA20Days},', '{"ma20_days", ma20Days},')], "키가 다른 선언(값 같음 · 역할 다름 — 국면 20일선)을 읽음"),
    ("R3", RD, [('\t\t\t{"tr_previous_close", "previous_close"},\n\t\t\t{"price_anchor", "signal_close"},',
                 '\t\t\t{"tr_previous_close", "signal_close"},\n\t\t\t{"price_anchor", "previous_close"},')], "쪼갠 두 키 값을 맞바꿈"),
    ("R4", RD, [('{"price", rulesObj{{"rounding", rulesObj{{"KRW", rulesNum(priceUnit[MarketKR])}, {"USD", rulesNum(priceUnit[MarketUS])}}}}},',
                 '{"price", rulesObj{{"rounding", rulesObj{{"KRW", rulesNum(moneyUnit[MarketKR])}, {"USD", rulesNum(moneyUnit[MarketUS])}}}}},')], "price.rounding 이 다른 표(moneyUnit — 값 같음)를 읽음"),
    ("R5", RD, [('{"price", rulesObj{{"rounding", rulesObj{{"KRW", rulesNum(priceUnit[MarketKR])}, {"USD", rulesNum(priceUnit[MarketUS])}}}}},',
                 '{"price", rulesObj{{"rounding", rulesObj{{"KRW", rulesNum(qtyUnit[MarketKR])}, {"USD", rulesNum(qtyUnit[MarketUS])}}}}},')], "price.rounding 이 다른 표(qtyUnit — US 값 다름)를 읽음"),
    ("R6", RD, [('const rulesMirrorEdition = "2026-12-14"', 'const rulesMirrorEdition = "2026-12-13"')], "새 판 글자를 파일 이름에만 반영(상수는 옛 판)"),
    ("R7", RD, [('[]string{LogicStopOperatingTurn, LogicStopConvertibleBond, LogicStopAuditNonClean}', '[]string{LogicStopOperatingTurn, LogicStopConvertibleBond}')], "레인 A 논리 손절 KR 사유 코드 하나를 뺌"),
    ("R8", RT, [('\t\t\tif b, ok := c.Elts[0].(*ast.BasicLit); ok && b.Kind == token.STRING {\n\t\t\t\tkeys[b] = true\n\t\t\t}',
                 '\t\t\tif b, ok := c.Elts[0].(*ast.BasicLit); ok && b.Kind == token.STRING {\n\t\t\t\tkeys[b] = true\n\t\t\t}\n\t\t\tif b, ok := c.Elts[1].(*ast.BasicLit); ok && b.Kind == token.STRING {\n\t\t\t\tkeys[b] = true\n\t\t\t}')], "키 자리 예외를 값 자리로 넓힘"),
    ("R9", RD, [('const rulesMidFormula = "중간값 = (최고 + 최저) / 2"', 'const rulesMidFormula = "중간값 = (최고 + 최저) / 3"')], "식 글자의 숫자를 바꿈(예외는 그 글자 그대로 한 곳뿐)"),
    ("R10", RT, [('\t\tswitch id, _ := c.Type.(*ast.Ident); {', '\t\tif true {\n\t\t\treturn true\n\t\t}\n\t\tswitch id, _ := c.Type.(*ast.Ident); {')], "키 자리 예외를 통째로 끔(키 이름 숫자가 걸리는지)"),
]
RL = "report_l1.go"
_NR = '\t\t\tfmt.Fprintf(b, "- %s 위 총계 중 기록 없음(신호 표지는 있으나 그 단계 논리 손절 기록에 그 종목 줄 없음): %d건(후보 · 일)\\n", m, ga.norec)\n'
_WC = '\t\t\t// run 은 표지를 켠 단계에 가격 통과 후보 · 보유 종목마다 기록을 쓰므로(assembleLaneALogic) 0 이 아니면 기록이 고쳐졌거나 빠진 것임(R1m ③ · D10 117).\n'
_WL = '\t\t\tfmt.Fprintf(b, "- %s 경고: 위 「기록 없음」 은 정상 실행(run)이 쓴 단계에서는 생기지 않는 수임 — 그 신호 단계 inputs.json 의 논리 손절 기록을 확인할 것\\n", m)\n'
WARN = [
    # ③ 「기록 없음」 경고 한 줄(D10 117).
    ("W1", RL, [("if ga.norec > 0 {", "if ga.norec >= 0 {")], "경고 줄 조건을 >= 0 으로(0 일 때도 찍음)"),
    ("W2", RL, [(_WL, "")], "경고 줄을 지움"),
    ("W3", RL, [(_WC + _WL + "\t\t}\n", "\t\t}\n" + _WL)], "경고 줄을 조건 밖으로(기록 없음 0 이어도 찍음)"),
    ("W4", RL, [(_NR + _WC + _WL, _WL + _NR)], "경고 줄을 「기록 없음」 줄 위로"),
]
GROUPS = {"pre": PRE, "post": POST, "hash": HASH, "mirror": MIRROR, "warn": WARN}
M = GROUPS[GROUP]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for pr in reps:
            want = pr[2] if len(pr) > 2 else 1
            n = s.count(pr[0])
            if n != want or pr[0] == pr[1]:
                bad += 1
                print("ANCHOR", mid, n, want, repr(pr[0][:70]))
            s = s.replace(pr[0], pr[1])
    print("dry:", GROUP, "변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
