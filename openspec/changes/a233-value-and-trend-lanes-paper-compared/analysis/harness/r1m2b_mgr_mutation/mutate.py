#!/usr/bin/env python3
# a233 R1m2-B(45행 밖 식 안 숫자 다섯 자리 + 주봉 바닥 「최근 2주」 를 이름 있는 선언 · 거울 키로, D10 120) Manager 독립 변이 — 병합 트리에서 돌림.
# 구현자 변이(r1m2b_mutation/mutate.py — 선언 값 +1 · 거울 키가 값 같은 다른 선언을 읽음 · 두 키 맞바꿈)와 겹치지 않는 축만 잼:
#   S  쓰는 「자리」 에서 ±1(선언은 그대로 — 거울 바이트가 안 바뀌므로 표류 시험이 아니라 행동 시험만 잡을 수 있음). 한 값 두 자리는 자리마다, 아래 방향(−1)도.
#   W  R1m2-A 의 창 경계 변이(A1 ~ A6 · H4 · H5, R1m 의 G1 · G2)를 새 앵커로 옮겨 적음 — 이 로트가 `len(w)-2` 를 선언으로 바꿔 옛 하네스 앵커가 0곳에 맞음.
#      W2 · W6 은 R1m2-A 의 A2 · A6 과 같은 손짓(동등 변이 — review §60)이라 SURVIVED 가 정상.
#   D  R1m 의 선언 18개를 아래 방향으로 한 칸(R1m 구현자 post 묶음 Q18a ~ Q45 는 위 방향만 잼) — S 의 아래 방향 생존이 이 로트만의 일인지 보려는 측정.
#      선언 값을 바꾸므로 거울 표류 시험 셋(TestRulesFileMatchesCode · TestRulesStampMatchesMirrorFile · TestReportGoldenAndDeterministic)은 늘 죽음 —
#      판정은 「그 셋 밖의 행동 시험이 죽였는가」 로 읽음(잡은 시험 이름이 전부 찍힘).
#   K  거울 쪽: 거울 파일의 값만 고침 · rulesTree 에서 새 키 하나를 뺌 · `bottom.recent_weeks` 를 납작한 키로 바꿈.
# 틀은 r1m2a_mgr_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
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
ns = {"__name__": "r1m2b_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m2b-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m2b-mgr-mut-"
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

LA, LB, RP, RD, RJ = "lanea.go", "laneb.go", "report.go", "rules_dump.go", "rules/rules-2026-12-14.json"
E1, E2 = "ma20, err := maClose(s, laneAEntryMADays)", "up, err := cross(s, laneAEntryMADays, true)"
CH, EX = "ma60, err := maClose(s, laneAChaseMADays)", "down60, err60 := cross(s, laneAMA60ExitMADays, false)"
IT = "*it > laneAItemPointsMax {"
SR = "[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks}"
PRIOR = "for _, p := range w[len(w)-5 : len(w)-laneBReentryBottomRecentWeeks] {"
RECENT = "for _, p := range w[len(w)-laneBReentryBottomRecentWeeks:] {"
R = "laneBReentryBottomRecentWeeks"
M = [
    ("S1a", LA, [(E1, "ma20, err := maClose(s, laneAEntryMADays+1)")], "진입 눌림 자리(maClose)만 20 → 21"),
    ("S1b", LA, [(E1, "ma20, err := maClose(s, laneAEntryMADays-1)")], "진입 눌림 자리(maClose)만 20 → 19"),
    ("S2a", LA, [(E2, "up, err := cross(s, laneAEntryMADays+1, true)")], "진입 회복 돌파 자리(cross)만 20 → 21"),
    ("S2b", LA, [(E2, "up, err := cross(s, laneAEntryMADays-1, true)")], "진입 회복 돌파 자리(cross)만 20 → 19"),
    ("S3a", LA, [(CH, "ma60, err := maClose(s, laneAChaseMADays+1)")], "추격 60일선 자리 60 → 61"),
    ("S3b", LA, [(CH, "ma60, err := maClose(s, laneAChaseMADays-1)")], "추격 60일선 자리 60 → 59"),
    ("S4a", LA, [(EX, "down60, err60 := cross(s, laneAMA60ExitMADays+1, false)")], "60일선 이탈 자리 60 → 61"),
    ("S4b", LA, [(EX, "down60, err60 := cross(s, laneAMA60ExitMADays-1, false)")], "60일선 이탈 자리 60 → 59"),
    ("S5a", LA, [(IT, "*it > laneAItemPointsMax+1 {")], "항목 점수 최대 2 → 3(자리에서)"),
    ("S5b", LA, [(IT, "*it >= laneAItemPointsMax {")], "항목 점수 최대 2 → 1(자리에서 — 2점이 범위 밖이 됨)"),
    ("S6a", RP, [(SR, "[]int{reportSignalReturnsFirstWeeks + 1, reportSignalReturnsSecondWeeks}")], "사후 수익률 첫 시점 4주 → 5주(자리에서)"),
    ("S6b", RP, [(SR, "[]int{reportSignalReturnsFirstWeeks - 1, reportSignalReturnsSecondWeeks}")], "사후 수익률 첫 시점 4주 → 3주(자리에서)"),
    ("S6c", RP, [(SR, "[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks + 1}")], "사후 수익률 둘째 시점 8주 → 9주(자리에서)"),
    ("S6d", RP, [(SR, "[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks - 1}")], "사후 수익률 둘째 시점 8주 → 7주(자리에서)"),
    ("W1", LB, [(PRIOR, f"for _, p := range w[len(w)-4 : len(w)-{R}] {{")], "앞 창 시작 -5 → -4(R1m G1 · R1m2-A A1)"),
    ("W2", LB, [(PRIOR, f"for _, p := range w[len(w)-6 : len(w)-{R}] {{")], "앞 창 시작 -5 → -6(R1m2-A A2 — 동등 변이)"),
    ("W3", LB, [(PRIOR, f"for _, p := range w[len(w)-5 : len(w)-{R}+1] {{")], "앞 창 끝만 -2 → -1(R1m2-A A3)"),
    ("W4", LB, [(PRIOR, f"for _, p := range w[len(w)-5 : len(w)-{R}-1] {{")], "앞 창 끝만 -2 → -3(R1m2-A A4 · 구현자 P6a)"),
    ("W5", LB, [(RECENT, f"for _, p := range w[len(w)-{R}+1:] {{")], "최근 창 시작만 -2 → -1(R1m G2 · R1m2-A A5)"),
    ("W6", LB, [(RECENT, f"for _, p := range w[len(w)-{R}-1:] {{")], "최근 창 시작만 -2 → -3(R1m2-A A6 · 구현자 P6b — 동등 변이)"),
    ("W7", LB, [(PRIOR, f"for _, p := range w[len(w)-5 : len(w)-{R}+1] {{"), (RECENT, f"for _, p := range w[len(w)-{R}+1:] {{")], "두 경계를 같이 한 주 뒤로(R1m2-A H4 — 선언 값 2 → 1 과 같음)"),
    ("W8", LB, [(PRIOR, f"for _, p := range w[len(w)-5 : len(w)-{R}-1] {{"), (RECENT, f"for _, p := range w[len(w)-{R}-1:] {{")], "두 경계를 같이 한 주 앞으로(R1m2-A H5 — 선언 값 2 → 3 과 같음)"),
    ("K1", RJ, [('      "chase": {\n        "ma_days": 60\n', '      "chase": {\n        "ma_days": 61\n')], "거울 파일에서 추격 60일선 값만 61 로(코드는 그대로)"),
    ("K2", RD, [('\t\t\t\t{"item_points_max", laneAItemPointsMax},\n', "")], "rulesTree 에서 item_points_max 키를 뺌"),
    ("K3", RD, [('{"bottom", rulesObj{{"recent_weeks", laneBReentryBottomRecentWeeks}}}', '{"bottom_recent_weeks", laneBReentryBottomRecentWeeks}')], "bottom.recent_weeks 를 납작한 bottom_recent_weeks 로"),
    ("D18a", LA, [("laneAItem7MA5Days          = 5 ", "laneAItem7MA5Days          = 4 ")], "행 18 laneAItem7MA5Days 5 → 4"),
    ("D18b", LA, [("laneAItem7MA20Days         = 20 ", "laneAItem7MA20Days         = 19 ")], "행 18 laneAItem7MA20Days 20 → 19"),
    ("D18c", LA, [("laneAItem7MA60Days         = 60 ", "laneAItem7MA60Days         = 59 ")], "행 18 laneAItem7MA60Days 60 → 59"),
    ("D18d", LA, [("laneAItem7MA120Days        = 120 ", "laneAItem7MA120Days        = 119 ")], "행 18 laneAItem7MA120Days 120 → 119"),
    ("D18e", LA, [("laneAItem7MA20Weeks        = 20 ", "laneAItem7MA20Weeks        = 19 ")], "행 18 laneAItem7MA20Weeks 20 → 19"),
    ("D18f", LA, [("laneAItem7MA10Months       = 10 ", "laneAItem7MA10Months       = 9 ")], "행 18 laneAItem7MA10Months 10 → 9"),
    ("D19", LA, [("laneATargetBreakMA20Days   = 20 ", "laneATargetBreakMA20Days   = 19 ")], "행 19 laneATargetBreakMA20Days 20 → 19"),
    ("D20a", LA, [("laneAInverseTranche2MADays = 20 ", "laneAInverseTranche2MADays = 19 ")], "행 20 laneAInverseTranche2MADays 20 → 19"),
    ("D20b", LA, [("laneAInverseTranche3MADays = 60 ", "laneAInverseTranche3MADays = 59 ")], "행 20 laneAInverseTranche3MADays 60 → 59"),
    ("D26", LB, [("const laneBReentryBottomWeeks = 6\n", "const laneBReentryBottomWeeks = 5\n")], "행 26 laneBReentryBottomWeeks 6 → 5"),
    ("D28", "valuation.go", [("recordValuationQuickEPSMult = big.NewRat(10, 1)", "recordValuationQuickEPSMult = big.NewRat(9, 1)")], "행 28 recordValuationQuickEPSMult 10 → 9"),
    ("D36a", "assemble_laneb.go", [('var laneBUpsideFloorUnit = ratio("0.000001")', 'var laneBUpsideFloorUnit = ratio("0.0000005")')], "행 36 laneBUpsideFloorUnit 0.000001 → 0.0000005"),
    ("D36b", "assemble_laneb.go", [("const laneBUpsideFloorDigits = 6\n", "const laneBUpsideFloorDigits = 5\n")], "행 36 laneBUpsideFloorDigits 6 → 5"),
    ("D40a", RP, [("reportNeutralWarnOverDen = 10 ", "reportNeutralWarnOverDen = 9 ")], "행 40 reportNeutralWarnOverDen 10 → 9"),
    ("D40b", RP, [("reportNeutralWarnOverNum = 3 ", "reportNeutralWarnOverNum = 2 ")], "행 40 reportNeutralWarnOverNum 3 → 2"),
    ("D41", "edgar.go", [("const dividendUSNoDividendFiscalYears = 3\n", "const dividendUSNoDividendFiscalYears = 2\n")], "행 41 dividendUSNoDividendFiscalYears 3 → 2"),
    ("D42", RP, [('var reportTargetDeepHigh52Ratio = ratio("0.6")', 'var reportTargetDeepHigh52Ratio = ratio("0.5")')], "행 42 reportTargetDeepHigh52Ratio 0.6 → 0.5"),
    ("D45", "account_day.go", [('laneAEntryGapHalveFactor = ratio("0.5")', 'laneAEntryGapHalveFactor = ratio("0.4")')], "행 45 laneAEntryGapHalveFactor 0.5 → 0.4"),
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
