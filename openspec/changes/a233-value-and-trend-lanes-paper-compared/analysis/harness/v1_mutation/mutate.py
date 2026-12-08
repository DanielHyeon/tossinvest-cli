#!/usr/bin/env python3
# a233 V1 자기 변이 하네스 — W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀(W3a 하네스와 같은 방식):
# 사본 tools/a233-v1-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · -trimpath 안 씀. 변이 목록과 사본 이름만 바꿈.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 코드로 만든 입력 · 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "v1"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v1-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v1-mut-"

LB, RU, AC = "laneb.go", "rules.go", "account.go"
TRIG = "roundHalfEven(sub(mustRat(p.LastBuyPrice), mul(avgATRMult, atr)), priceUnit[m])"
EV = "\t\t\tif a.ID == AccountB {\n\t\t\t\tlog.event(a, m, p.Symbol, EventAveragingBlocked, \"atr_unavailable\", \"\")\n\t\t\t}\n"
MEAN = "\tv, err := meanOf(trs, atrWindow)\n\treturn v, err == nil"
WIN = "\tw := s[len(s)-atrWindow-1:]\n"
QTY = "ceilTo(mul(mustRat(p.LastBuyQty), avgQtyRatio), qtyUnit[m])"
# Wilder 평활: (앞값 × 13 + TR) ÷ 14 를 이음.
WILDER_REC = ("\tv := new(big.Rat).Set(trs[0])\n\tif len(trs) > atrWindow {\n\t\tv, _ = meanOf(trs[:atrWindow], atrWindow)\n\t\ttrs = trs[atrWindow-1:]\n\t}\n"
              "\tfor _, tr := range trs[1:] {\n\t\tv = quo(add(mul(v, big.NewRat(int64(atrWindow-1), 1)), tr), big.NewRat(int64(atrWindow), 1))\n\t}\n\treturn v, true")

M = [
    # --- ATR14 정의 ---
    ("A01", LB, [("\tatrWindow       = 14 ", "\tatrWindow       = 13 ")], "창 14 → 13 → 봉 14개 결측 · 값 행"),
    ("A02", LB, [("\tatrWindow       = 14 ", "\tatrWindow       = 15 ")], "창 14 → 15 → 봉 15개 = 3 행"),
    ("A03", RU, [(WIN, "\tw := s\n"), (MEAN, WILDER_REC)],
     "Wilder 평활(시리즈 전체, 첫 14개 단순평균 씨앗) → 「simple mean, not Wilder」 행(사람 지시 §5)"),
    ("A04", RU, [(MEAN, WILDER_REC.replace("\tif len(trs) > atrWindow {\n\t\tv, _ = meanOf(trs[:atrWindow], atrWindow)\n\t\ttrs = trs[atrWindow-1:]\n\t}\n", ""))],
     "Wilder 평활(창 14개 안, 첫 TR 씨앗) → 「large TR at window start」 행"),
    ("A05", RU, [("\t\tfor _, x := range []*big.Rat{new(big.Rat).Abs(sub(b.high, prev)), new(big.Rat).Abs(sub(b.low, prev))} {",
                  "\t\tfor _, x := range []*big.Rat{} {")], "TR = 고가 − 저가 만 → 갭 행"),
    ("A06", RU, [("\t\tfor _, x := range []*big.Rat{new(big.Rat).Abs(sub(b.high, prev)), new(big.Rat).Abs(sub(b.low, prev))} {",
                  "\t\tfor _, x := range []*big.Rat{new(big.Rat).Abs(sub(b.high, prev))} {")], "|저가 − 전일 종가| 항 삭제 → 갭 하락 행"),
    ("A07", RU, [("\t\tb, prev := w[i], w[i-1].close\n", "\t\tb, prev := w[i], w[i].close\n")], "전일 종가 대신 당일 종가 → 갭 행"),
    ("A08", RU, [(WIN, "\tw := s[:atrWindow+1]\n")], "최근 14개 대신 처음 14개 → 「only the latest 14 TRs」 행"),
    ("A09", RU, [("\t\tif b.high == nil || b.low == nil || prev == nil {", "\t\tif b.low == nil || prev == nil {")], "고가 결측 검사 삭제 → 고가 빠진 봉 행(nil 역참조)"),
    ("A10", RU, [("\t\tif b.high == nil || b.low == nil || prev == nil {", "\t\tif b.high == nil || prev == nil {")], "저가 결측 검사 삭제 → 저가 빠진 봉 행"),
    ("A11", RU, [("\t\tif b.high == nil || b.low == nil || prev == nil {", "\t\tif b.high == nil || b.low == nil {")], "전일 종가 결측 검사 삭제 → 전일 종가 빠진 봉 행"),
    # --- 발동가 ---
    ("T01", LB, [("\tavgATRMult      = ratio(\"1.5\")", "\tavgATRMult      = ratio(\"1.0\")")], "배수 1.5 → 1.0 → 142,897 발동 안 함 행"),
    ("T02", LB, [("\tavgATRMult      = ratio(\"1.5\")", "\tavgATRMult      = ratio(\"2.0\")")], "배수 1.5 → 2.0 → 142,896 발동 행"),
    ("T03", LB, [(TRIG, TRIG.replace("p.LastBuyPrice", "p.AvgPrice"))], "기준가를 평단으로 → 사람 시험값 행"),
    ("T04", LB, [(TRIG, TRIG.replace("p.LastBuyPrice", "p.LastLegPrice"))], "기준가를 직전 레그가로 → 사람 시험값 행"),
    ("T05", LB, [(TRIG + ") <= 0 {", TRIG + ") < 0 {")], "≤ → < → 경계(142,896 · 915) 행"),
    ("T06", LB, [(TRIG, TRIG.replace("roundHalfEven(", "roundTo(", 1))], "반올림을 0.5 올림으로 → 142,897 행"),
    ("T07", LB, [(TRIG, TRIG.replace("roundHalfEven(", "floorTo(", 1))], "반올림을 내림으로 → 홀수 + 0.5(142,898) 행"),
    ("T08", LB, [(TRIG, "sub(mustRat(p.LastBuyPrice), mul(avgATRMult, atr))")], "반올림 없음 → 홀수 + 0.5(142,898) 행"),
    ("T09", AC, [("\t\tif quo(f, unit).Num().Bit(0) == 1 {", "\t\tif false {")], "반은 언제나 내림(half-down) → 142,897.5 행"),
    ("T10", AC, [("\t\tif quo(f, unit).Num().Bit(0) == 1 {", "\t\tif quo(f, unit).Num().Bit(0) == 0 {")], "반은 홀수 쪽 → 142,896.5 행"),
    ("T11", AC, [("\tcase 1:\n\t\tf.Add(f, unit)\n", "\tcase 1:\n")], "반 넘음도 내림 → 142,895.75 행"),
    # --- 수량 ---
    ("Q01", LB, [("\tavgQtyRatio     = ratio(\"0.03\")", "\tavgQtyRatio     = ratio(\"1.03\")")], "수량 비율 0.03 → 1.03(옛 규칙) → 수량 행"),
    ("Q02", LB, [(QTY, QTY.replace("ceilTo(", "floorTo(", 1))], "올림 → 내림 → 4 → 1 · 34 → 2 행"),
    ("Q03", LB, [(QTY, QTY.replace("ceilTo(", "roundTo(", 1))], "올림 → 반올림(최소 1주 깨짐 — 별도 최소 1주 코드는 없음: 양수의 올림이 최소 1주) → 4 → 1 행"),
    # --- ATR 결측 ---
    ("U01", RU, [("\tif len(s) < atrWindow+1 {\n\t\treturn nil, false", "\tif len(s) < atrWindow+1 {\n\t\treturn new(big.Rat), true")], "봉 부족 결측을 0 으로 → 결측 주문 없음 행(155,000)"),
    ("U02", RU, [("\t\t\treturn nil, false\n\t\t}\n\t\ttr :=", "\t\t\treturn new(big.Rat), true\n\t\t}\n\t\ttr :=")], "값 결측을 0 으로 → 결측 · 레그 행"),
    ("U03", LB, [(EV, EV + "\t\t\tif o, ok := a.averaging(c, p, closeD, log); ok {\n\t\t\t\tbuys = append(buys, o)\n\t\t\t}\n\t\t\tcontinue\n")], "ATR 결측에도 물타기 주문 → 결측 행"),
    ("U04", LB, [(EV, EV.replace("if a.ID == AccountB {", "if false {"))], "결측 사건 삭제 → 결측 행"),
    ("U05", LB, [(EV, EV.replace("if a.ID == AccountB {", "if true {"))], "결측 사건을 B-noavg 에도 → B-noavg 결측 행"),
    ("U06", LB, [(EV, EV + "\t\t\tcontinue\n")], "결측이면 레그도 건너뜀 → 결측 레그 행(D10 78 Manager 기본값)"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

ns["main"]()
