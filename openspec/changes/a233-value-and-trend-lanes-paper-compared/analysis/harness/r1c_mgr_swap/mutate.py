#!/usr/bin/env python3
# a233 로트 C 뒤 Manager 측정(D10 121 · 123) — **값이 같은 두 선언을 자리끼리 바꿔 읽는 변이**.
#   쓰는 자리 하나가 제 선언 대신 값이 같은 다른 선언을 읽게 함(선언 값은 그대로). 지금 값에서는 신호 · 원장 · 거울이 전부 같으므로
#   행동 시험 · 거울 표류 시험은 못 잡음 — 「자리 ↔ 이름」 을 고정한 AST 핀이 있는 자리만 죽음. 판정은 「어느 자리가 이름으로 고정돼 있는가」 로 읽음.
#   W  생산 자리(레인 A 이평 창 20 · 60 · 항목 점수 2 · 차수 3 · 만점 10 · 통과 8 · 리포트 주 수 4 · 8 · 바닥 창 6 · 재진입 14)
#   D  거울 생성기(rules_dump.go) 자리 — 거울 키가 값이 같은 다른 선언을 읽음(거울 바이트는 같음)
# 틀은 r1c_mgr_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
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
ns = {"__name__": "r1c_mgr_swap"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1c-mgr-swap-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1c-mgr-swap-"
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

LA, LB, AC, RP, RD = "lanea.go", "laneb.go", "account.go", "report.go", "rules_dump.go"
M = [
    # 값 20(일 · 주)
    ("W01", LA, [("[]int{laneAItem7MA5Days, laneAItem7MA20Days,", "[]int{laneAItem7MA5Days, laneAEntryMADays,")], "항목 7 일봉 창 목록의 20 ← 진입 20일선 선언"),
    ("W02", LA, [("last.close.Cmp(ma[laneAItem7MA20Days])", "last.close.Cmp(ma[laneATargetBreakMA20Days])")], "항목 7 「모두 위」 의 20일선 ← 목표 이탈 20일선 선언"),
    ("W03", LA, [("periodCloses(weeks(s)), laneAItem7MA20Weeks)", "periodCloses(weeks(s)), laneAItem7MA20Days)")], "항목 7 20주선 ← 20일선 선언(단위가 다른 같은 수)"),
    ("W04", LA, [("maClose(s, laneAEntryMADays)", "maClose(s, laneAItem7MA20Days)")], "진입 눌림 20일선 ← 항목 7 20일선 선언"),
    # r1d 겹침 판정 뒤 같은 호출이 두 자리 — 자리마다 나눠 잼(한 번에 하나만 바꿔야 한쪽 핀이 빠진 것을 앎).
    ("W05a", LA, [("if up, err := cross(s, laneAEntryMADays, true); err == nil && up {", "if up, err := cross(s, laneATargetBreakMA20Days, true); err == nil && up {")], "진입 눌림 갈래 안 회복 돌파 20일선 ← 목표 이탈 선언"),
    ("W05b", LA, [("\n\tup, err := cross(s, laneAEntryMADays, true)\n", "\n\tup, err := cross(s, laneATargetBreakMA20Days, true)\n")], "진입 회복 갈래 돌파 20일선 ← 목표 이탈 선언"),
    ("W06", LA, [("maClose(s, laneATargetBreakMA20Days)", "maClose(s, laneAEntryMADays)")], "목표 도달 뒤 이탈 20일선 ← 진입 선언"),
    ("W07", LA, [("n := laneAInverseTranche2MADays", "n := laneAEntryMADays")], "역배열 2차 20일선 ← 진입 선언"),
    ("W08", LA, [("avgVolume(s, avgVolumeBars)", "avgVolume(s, laneAEntryMADays)")], "평균 거래량 봉 수 ← 진입 20일선 선언"),
    ("W09", "regime.go", [("mean(avail, ma20Days)", "mean(avail, laneAEntryMADays)")], "장세 20일선 ← 레인 A 진입 선언"),
    # 값 60
    ("W10", LA, [("maClose(s, laneAChaseMADays)", "maClose(s, laneAMA60ExitMADays)")], "추격 60일선 ← 이탈 60일선 선언"),
    ("W11", LA, [("cross(s, laneAMA60ExitMADays, false)", "cross(s, laneAChaseMADays, false)")], "이탈 60일선 ← 추격 선언"),
    ("W12", LA, [("n = laneAInverseTranche3MADays", "n = laneAChaseMADays")], "역배열 3차 60일선 ← 추격 선언"),
    ("W13", LA, [("if len(s) < priorHighBars+1 {", "if len(s) < laneAChaseMADays+1 {")], "직전 고점 봉 수 가드 ← 추격 60일선 선언"),
    ("W14", LA, [("laneAItem7MA60Days, laneAItem7MA120Days} {", "laneAChaseMADays, laneAItem7MA120Days} {")], "항목 7 일봉 창 목록의 60 ← 추격 선언"),
    # 값 2
    ("W15", LA, [("return laneAItemPointsMax, inverse, h52, nil", "return laneBReentryBottomRecentWeeks, inverse, h52, nil")], "항목 7 「모두 위」 점수 ← 주봉 바닥 최근 주 선언"),
    ("W16", LA, [("*it > laneAItemPointsMax {", "*it > newBuysPerDay {")], "항목 점수 상한 검사 ← 하루 새 매수 수 선언"),
    ("W17", LB, [("laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks)", "laneBReentryBottomWeeks, laneAItemPointsMax)")], "주봉 바닥 최근 주 인자 ← 항목 점수 선언"),
    ("W18", LA, [("< reentryWaitDays ||", "< newBuysPerDay ||")], "재진입 대기 거래일 ← 하루 새 매수 수 선언"),
    ("W19", LB, [("if newCount == newBuysPerDay {", "if newCount == reentryWaitDays {")], "레인 B 하루 새 매수 수 ← 재진입 대기 선언"),
    ("W20", "score.go", [("at(roe, scoreROEHigh):\n\t\treturn laneAItemPointsMax\n", "at(roe, scoreROEHigh):\n\t\treturn newBuysPerDay\n")], "scoreProfitability 윗 칸 ← 하루 새 매수 수 선언"),
    # 값 3
    ("W21", LB, [("p.Legs < maxLegs &&", "p.Legs < maxAveraging &&")], "다음 레그 판정 ← 물타기 차수 선언"),
    ("W22", AC, [("leg > maxLegs ||", "leg > maxAveraging ||")], "매수 필드 검사 레그 상한 ← 물타기 차수 선언(R1 핀이 덮는 자리)"),
    ("W23", AC, [("tranche > maxAveraging:", "tranche > maxLegs:")], "매수 필드 검사 물타기 상한 ← 레그 선언"),
    ("W24", LB, [("p.Tranches >= maxAveraging:", "p.Tranches >= maxLegs:")], "물타기 소진 판정 ← 레그 선언"),
    ("W25", RP, [("reportNeutralWarnOverNum*obs", "maxLegs*obs")], "중립 경고 분자 ← 레그 선언"),
    # 값 10
    ("W26", LA, [("total >= laneAFull:", "total >= laneAItem7MA10Months:")], "만점 판정 ← 10개월선 선언"),
    ("W27", LA, [("periodCloses(months(s)), laneAItem7MA10Months)", "periodCloses(months(s)), laneAFull)")], "항목 7 10개월선 ← 만점 선언"),
    ("W28", RP, [("reportNeutralWarnOverDen*n", "laneAFull*n")], "중립 경고 분모 ← 만점 선언"),
    # 값 8 · 4
    ("W29", LA, [("if total < laneAPass {", "if total < reportSignalReturnsSecondWeeks {")], "통과 점수 판정 ← 리포트 둘째 주 수 선언"),
    ("W30", RP, [("[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks} {", "[]int{reportSignalReturnsFirstWeeks, laneAPass} {")], "사후 수익 둘째 주 수 ← 통과 점수 선언"),
    ("W31", RP, [("[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks} {", "[]int{prelimWeeks, reportSignalReturnsSecondWeeks} {")], "사후 수익 첫째 주 수 ← 예비 판정 주 수 선언"),
    ("W32", RP, [("return weeks >= prelimWeeks,", "return weeks >= reportSignalReturnsFirstWeeks,")], "예비 판정 주 수 ← 사후 수익 첫째 주 수 선언"),
    # 값 6 · 14 · 5
    ("W33", LB, [("weeklyBottomOf(s, laneBReentryBottomWeeks,", "weeklyBottomOf(s, laneBUpsideFloorDigits,")], "주봉 바닥 창 인자 ← 상승여력 자릿수 선언"),
    ("W34", "assemble_laneb.go", [(".FloatString(laneBUpsideFloorDigits)", ".FloatString(laneBReentryBottomWeeks)")], "상승여력 자릿수 ← 주봉 바닥 창 선언"),
    ("W35", "rules_check.go", [("checkBottomRecentWeeks(laneBReentryBottomRecentWeeks,", "checkBottomRecentWeeks(laneAItemPointsMax,")], "입력 검증이 읽는 최근 주 ← 항목 점수 선언"),
    ("W36", LB, [("c.in.Date, reentryDays)", "c.in.Date, atrWindow)")], "재진입 달력일 14 ← ATR 창 선언"),
    ("W37", LA, [("inverse = ma[laneAItem7MA5Days]", "inverse = ma[finPeerMin]")], "역배열 5일선 ← 업종 최소 수 선언"),
    # D  거울 생성기 — 키가 값이 같은 다른 선언을 읽음
    ("D1", RD, [('{"ma20_days", laneATargetBreakMA20Days}', '{"ma20_days", laneAEntryMADays}')], "거울 목표 이탈 20일선 키 ← 진입 선언"),
    ("D2", RD, [('{"entry", rulesObj{{"ma_days", laneAEntryMADays}}}', '{"entry", rulesObj{{"ma_days", laneAItem7MA20Days}}}')], "거울 진입 20일선 키 ← 항목 7 선언"),
    ("D3", RD, [('{"tranches", maxLegs}', '{"tranches", maxAveraging}')], "거울 레그 수 키 ← 물타기 차수 선언"),
    ("D4", RD, [('{"item_points_max", laneAItemPointsMax}', '{"item_points_max", newBuysPerDay}')], "거울 항목 점수 키 ← 하루 새 매수 수 선언"),
    ("D5", RD, [('{"chase", rulesObj{{"ma_days", laneAChaseMADays}}}', '{"chase", rulesObj{{"ma_days", laneAMA60ExitMADays}}}')], "거울 추격 60일선 키 ← 이탈 선언"),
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
