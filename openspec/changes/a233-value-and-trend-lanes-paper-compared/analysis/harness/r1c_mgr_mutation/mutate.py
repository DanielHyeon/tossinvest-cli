#!/usr/bin/env python3
# a233 로트 C(D10 121 · 122) Manager 변이 — 병합 트리에서 돌림.
#   E  착수 전 측정: R1 1부가 뽑은 열 자리의 선언(indexGapBlockAt · indexGapHalveAt · stockGapHalveAt · halfQtyDivisor · ladderStepATRMult ·
#      valCoefEPS · valCoefBPS · valCoefDPS · valCoefScale · maxLegs)을 R1 구현자 변이(r1_mutation/mutate.py V10 ~ V12 · V15 · V17 ~ V20 · V23 · V28)의
#      **반대 방향**으로 한 칸. 선언 값을 바꾸므로 거울 표류 시험 셋(TestRulesFileMatchesCode · TestRulesStampMatchesMirrorFile ·
#      TestReportGoldenAndDeterministic)은 늘 죽음 — 판정은 「그 셋 밖의 시험이 죽였는가」 로 읽음(잡은 시험 이름이 전부 찍힘).
# 틀은 r1m2b_mgr_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(하위 폴더까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1c_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1c-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1c-mgr-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지.
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest


def apply(m):
    mid, f, pairs, _ = m
    p = os.path.join(ns["MUT"], f)
    s = open(p, encoding="utf-8").read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1 or old == new:
            return f"{mid} matches {n} places in {f} (want 1): {old[:60]!r}"
        s = s.replace(old, new)
    open(p, "w", encoding="utf-8").write(s)
    return None


ns["apply"] = apply

AC, AD, VA, LB, LA = "account.go", "account_day.go", "valuation.go", "laneb.go", "lanea.go"
CHK = '\tif err := startRulesCheck(); err != nil {\n\t\tfmt.Fprintln(stderr, "a233-lane-paper-compare:", err)\n\t\treturn 1\n\t}\n'
M = [
    ("E01", AD, [('indexGapBlockAt = ratio("-0.04")', 'indexGapBlockAt = ratio("-0.039")')], "지수 갭 막음 -0.04 → -0.039(V10 의 반대)"),
    ("E02", AD, [('indexGapHalveAt = ratio("-0.03")', 'indexGapHalveAt = ratio("-0.029")')], "지수 갭 절반 -0.03 → -0.029(V11 의 반대)"),
    ("E03", AD, [('stockGapHalveAt = ratio("-0.02")', 'stockGapHalveAt = ratio("-0.019")')], "종목 갭 절반 -0.02 → -0.019(V12 의 반대)"),
    ("E04", AC, [('halfQtyDivisor = ratio("2")', 'halfQtyDivisor = ratio("1")')], "절반 수량 나눗수 2 → 1(V15 의 반대)"),
    ("E05", AC, [('ladderStepATRMult = ratio("1")', 'ladderStepATRMult = ratio("0.5")')], "사다리 단계 ATR 배수 1 → 0.5(V28 의 반대)"),
    ("E06", VA, [("valCoefEPS   = big.NewRat(11, 2)", "valCoefEPS   = big.NewRat(5, 1)")], "정밀식 EPS 계수 5.5 → 5(V17 의 반대)"),
    ("E07", VA, [("valCoefBPS   = big.NewRat(9, 20)", "valCoefBPS   = big.NewRat(8, 20)")], "정밀식 BPS 계수 0.45 → 0.4(V18 의 반대)"),
    ("E08", VA, [("valCoefDPS   = big.NewRat(4, 1)", "valCoefDPS   = big.NewRat(3, 1)")], "정밀식 DPS 계수 4 → 3(V19 의 반대)"),
    ("E09", VA, [("valCoefScale = big.NewRat(9, 10)", "valCoefScale = big.NewRat(10, 10)")], "정밀식 배율 0.9 → 1.0(V20 의 반대)"),
    ("E10", LB, [("maxLegs         = 3", "maxLegs         = 2")], "분할 매수 차수 3 → 2(V23 의 반대)"),
    # ─── 로트 C 병합 뒤(2026-12-15) Manager 독립 변이 — 구현자 묶음(r1c_mutation)이 안 건드린 자리 ───
    # N  아래 방향 자리 변이: 선언은 그대로 두고 **쓰는 자리**에서 −1(거울 시험 셋은 안 죽음 — 죽였다면 행동 시험). 선언이 두 자리에서 읽히면 자리마다.
    ("N1", LA, [("meanOf(periodCloses(weeks(s)), laneAItem7MA20Weeks)", "meanOf(periodCloses(weeks(s)), laneAItem7MA20Weeks-1)")], "항목 7 20주선 자리 −1"),
    ("N2", LA, [("meanOf(periodCloses(months(s)), laneAItem7MA10Months)", "meanOf(periodCloses(months(s)), laneAItem7MA10Months-1)")], "항목 7 10개월선 자리 −1"),
    ("N3", LA, [("maClose(s, laneATargetBreakMA20Days)", "maClose(s, laneATargetBreakMA20Days-1)")], "목표 도달 뒤 20일선 이탈 자리 −1"),
    ("N4", LA, [("n := laneAInverseTranche2MADays\n", "n := laneAInverseTranche2MADays - 1\n")], "역배열 2차 20일선 자리 −1"),
    ("N5", LA, [("n = laneAInverseTranche3MADays\n", "n = laneAInverseTranche3MADays - 1\n")], "역배열 3차 60일선 자리 −1"),
    ("N6", "assemble_laneb.go", [("floorTo(up, laneBUpsideFloorUnit)", 'floorTo(up, ratio("0.0000005"))')], "상승여력 내림 단위 자리 0.000001 → 0.0000005"),
    ("N7", "report.go", [("reportNeutralWarnOverDen*n > ", "(reportNeutralWarnOverDen-1)*n > ")], "중립 경고 분모 자리 −1"),
    ("N8", AC, [("leg > maxLegs ||", "leg > maxLegs-1 ||")], "maxLegs — 매수 필드 검사 자리 −1"),
    ("N9", LB, [("p.Legs < maxLegs &&", "p.Legs < maxLegs-1 &&")], "maxLegs — 다음 레그 판정(legDue) 자리 −1"),
    ("N9u", LB, [("p.Legs < maxLegs &&", "p.Legs < maxLegs+1 &&")], "maxLegs — 다음 레그 판정(legDue) 자리 +1(비교용)"),
    # X  뽑은 return 네 자리를 자리에서 −1(구현자 Q1 ~ Q4 는 +1) — 윗 칸이 가운데 칸 1 과 같아짐.
    ("X1", LA, [("return laneAItemPointsMax, inverse, h52, nil", "return laneAItemPointsMax - 1, inverse, h52, nil")], "항목 7 「모두 위」 자리 −1"),
    ("X2", "score.go", [("at(roe, scoreROEHigh):\n\t\treturn laneAItemPointsMax\n", "at(roe, scoreROEHigh):\n\t\treturn laneAItemPointsMax - 1\n")], "scoreProfitability 윗 칸 자리 −1"),
    ("X3", "score.go", [("ratio.Cmp(scoreDebtHigh) <= 0:\n\t\treturn laneAItemPointsMax\n", "ratio.Cmp(scoreDebtHigh) <= 0:\n\t\treturn laneAItemPointsMax - 1\n")], "scoreLeverage 윗 칸 자리 −1"),
    ("X4", "score.go", [("y.Cmp(scoreYieldHigh) >= 0:\n\t\treturn laneAItemPointsMax\n", "y.Cmp(scoreYieldHigh) >= 0:\n\t\treturn laneAItemPointsMax - 1\n")], "scoreYield 윗 칸 자리 −1"),
    # K  입력 검증 — 경계의 반대쪽 · 논리 · 호출 자리 이동(구현자 C1 ~ C7 밖).
    ("K1", "rules_check.go", [("recent > most {", "recent > most-1 {")], "위 경계 창 − 1 → 창 − 2(5 를 거부) — C2 뒤 앵커(most)"),
    ("K2", "rules_check.go", [("; recent < 2 ||", "; recent < 3 ||")], "아래 경계 2 → 3(지금 값 2 를 거부) — C2 뒤 앵커"),
    ("K3", "rules_check.go", [("recent < 2 || recent > most", "recent < 2 && recent > most")], "|| → &&(아무것도 거부 안 함) — C2 뒤 앵커(most)"),
    ("K4", "cli.go", [(CHK, ""), ('\tstate, asOf := vals["--state"], vals["--as-of"]\n', CHK + '\tstate, asOf := vals["--state"], vals["--as-of"]\n')], "검사를 rules-dump 갈래 뒤로 옮김(rules-dump 는 검사 없이 끝남)"),
    ("K5", "cli.go", [(CHK, ""), ("\tvar err error\n\tswitch args[0] {\n", CHK + "\tvar err error\n\tswitch args[0] {\n")], "검사를 상태 루트 결정 뒤 · 명령 갈래 앞으로 옮김"),
    # R  관계 시험 셋 — 짝의 한쪽만 바꿈(선언 값이라 거울 셋도 죽음 — 관계 시험 이름이 잡은 목록에 있는지로 읽음).
    ("R1", LA, [("laneAPass       = 8 ", "laneAPass       = 9 ")], "통과 8 → 9(만점의 80% 가 깨짐)"),
    ("R2", LA, [("laneAFull       = 10 ", "laneAFull       = 11 ")], "만점 10 → 11(항목 5 × 최고 2 가 깨짐)"),
    ("R3", LA, [("laneAItemPointsMax  = 2  //", "laneAItemPointsMax  = 1  //")], "항목 최고 2 → 1(가운데 칸 1 과 같아짐)"),
    # U  리포트 문구 — 부르는 자리 인자 맞바꿈 · 날 수 식의 둘째를 첫째로.
    ("U1", "report.go", [("signalReturnsHead(reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks)", "signalReturnsHead(reportSignalReturnsSecondWeeks, reportSignalReturnsFirstWeeks)")], "부르는 자리 인자 맞바꿈"),
    ("U2", "report.go", [("first, second, 7*first, 7*second, first, second)", "first, second, 7*first, 7*first, first, second)")], "머리 줄 둘째 날 수를 첫째 주 수로"),
    # ─── 로트 C2 병합 뒤(2026-12-15) Manager 독립 변이 — 구현자 묶음(r1c2_mutation)이 안 건드린 자리. 안쪽 함수가 인자 대신 상수 · 숫자를 읽는 손짓(지금 값에서는 행동 같음) ───
    ("Z1", LB, [("func bottomWeeksAfterOldest(window int) int { return window - 1 }", "func bottomWeeksAfterOldest(window int) int { return 5 }")], "식이 창을 안 읽고 숫자 5 를 냄(창 6 에서만 같음)"),
    ("Z2", LB, [("w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent]", "w[len(w)-bottomWeeksAfterOldest(window) : len(w)-laneBReentryBottomRecentWeeks]")], "앞 창 끝이 인자 recent 대신 상수를 읽음"),
    ("Z3", LB, [("for _, p := range w[len(w)-recent:] {", "for _, p := range w[len(w)-laneBReentryBottomRecentWeeks:] {")], "최근 창 시작이 인자 recent 대신 상수를 읽음"),
    ("Z4", LB, [("if len(w) < window {", "if len(w) < laneBReentryBottomWeeks {")], "길이 가드가 인자 window 대신 상수를 읽음"),
    ("Z5", LB, [("prior := w[len(w)-window]", "prior := w[len(w)-laneBReentryBottomWeeks]")], "맨 앞 주가 인자 window 대신 상수를 읽음"),
    ("Z6", "rules_check.go", [("recent < 2 || recent > most {", "recent < 2 || recent >= window {")], "위 경계 비교를 식 값 대신 창으로 따로 적음(행동 같음 — AST 가 잡아야)"),
    ("Z8", LB, [("return weeklyBottomOf(s, laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks)", "return weeklyBottomOf(s, laneBReentryBottomWeeks, 2)")], "weeklyBottom 이 최근 주를 숫자 2 로 넘김(행동 같음 — AST 가 잡아야)"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            n = s.count(old)
            if n != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, n, repr(old[:70]))
            s = s.replace(old, new)
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
