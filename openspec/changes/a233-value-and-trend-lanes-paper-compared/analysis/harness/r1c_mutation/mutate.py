#!/usr/bin/env python3
# a233 로트 C(사람 회신 2026-12-15 D10 121 · 둘째 회신 — 아래 방향 열두 자리 · return 2 네 곳 추출 · 입력 검증 · 리포트 문구) 구현자 변이.
# 틀은 r1m2b2_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음 · 잡은 시험 이름 전부 출력 ·
# 변이마다 need(잡은 목록에 있어야) / deny(없어야) 판정 OK / BAD.
# 묶음: down(R1m 선언 −1 열둘 — 거울 시험 셋 밖의 새 시험이 잡아야) · pre(뽑기 전 return 2 네 자리 +1 — ⓪ 커밋에서) ·
#       post(뽑은 뒤 자리 +1 넷 · 선언 +1 — ① 커밋부터) · check(입력 검증 — ② 커밋부터) · text(리포트 문구 — ③ 커밋부터).
# 묶음은 그 커밋의 소스에 맞는 앵커만 가짐 — 다른 커밋에서 돌리면 NOT_APPLIED(BAD)로 찍힘.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [묶음 이름 · 변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1c_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1c-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1c-mut-"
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

LA, SC, AB, LB, RP = "lanea.go", "score.go", "assemble_laneb.go", "laneb.go", "report.go"
WB = "TestR1m2b2WindowBoundary/"
# 거울 시험 셋 — 선언을 바꾸면 늘 죽음(앞 둘은 거울 파일 · 판 — 선언을 안 건드린 자리 변이에는 걸리면 안 됨 = post 자리 변이의 deny). down 묶음의 need 는 이 셋 밖의 새 시험.
MIRROR = ["TestRulesFileMatchesCode", "TestRulesStampMatchesMirrorFile", "TestReportGoldenAndDeterministic"]

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    # --- down: R1m 선언을 한 칸 내림(Manager 하네스 r1m2b_mgr_mutation D18a ~ D40a 와 같은 앵커 · E10 은 브리프) ---
    ("D18a", "down", LA, [("laneAItem7MA5Days          = 5 ", "laneAItem7MA5Days          = 4 ")], "laneAItem7MA5Days 5 → 4", [WB + "item7_ma5_inverse"], []),
    ("D18b", "down", LA, [("laneAItem7MA20Days         = 20 ", "laneAItem7MA20Days         = 19 ")], "laneAItem7MA20Days 20 → 19", [WB + "item7_ma20_inverse"], []),
    ("D18c", "down", LA, [("laneAItem7MA60Days         = 60 ", "laneAItem7MA60Days         = 59 ")], "laneAItem7MA60Days 60 → 59", [WB + "item7_ma60_inverse"], []),
    ("D18d", "down", LA, [("laneAItem7MA120Days        = 120 ", "laneAItem7MA120Days        = 119 ")], "laneAItem7MA120Days 120 → 119", [WB + "item7_ma120_inverse"], []),
    ("D18e", "down", LA, [("laneAItem7MA20Weeks        = 20 ", "laneAItem7MA20Weeks        = 19 ")], "laneAItem7MA20Weeks 20 → 19", ["TestR1cItem7WeekMonthInnerEdge/20w"], ["TestR1cItem7WeekMonthInnerEdge/10m"]),
    ("D18f", "down", LA, [("laneAItem7MA10Months       = 10 ", "laneAItem7MA10Months       = 9 ")], "laneAItem7MA10Months 10 → 9", ["TestR1cItem7WeekMonthInnerEdge/10m"], ["TestR1cItem7WeekMonthInnerEdge/20w"]),
    ("D19", "down", LA, [("laneATargetBreakMA20Days   = 20 ", "laneATargetBreakMA20Days   = 19 ")], "laneATargetBreakMA20Days 20 → 19", [WB + "target_break_ma20"], []),
    ("D20a", "down", LA, [("laneAInverseTranche2MADays = 20 ", "laneAInverseTranche2MADays = 19 ")], "laneAInverseTranche2MADays 20 → 19", [WB + "inverse_tranche2_ma20"], [WB + "inverse_tranche3_ma60"]),
    ("D20b", "down", LA, [("laneAInverseTranche3MADays = 60 ", "laneAInverseTranche3MADays = 59 ")], "laneAInverseTranche3MADays 60 → 59", [WB + "inverse_tranche3_ma60"], [WB + "inverse_tranche2_ma20"]),
    ("D36a", "down", AB, [('var laneBUpsideFloorUnit = ratio("0.000001")', 'var laneBUpsideFloorUnit = ratio("0.0000005")')], "laneBUpsideFloorUnit 0.000001 → 0.0000005", ["TestR1cUpsideFloorUnit"], []),
    ("D40a", "down", RP, [("reportNeutralWarnOverDen = 10 ", "reportNeutralWarnOverDen = 9 ")], "reportNeutralWarnOverDen 10 → 9", ["TestR1cNeutralWarnDenominator/10_of_30"], []),
    ("E10", "down", LB, [("maxLegs         = 3", "maxLegs         = 2")], "maxLegs 3 → 2", ["TestR1cMaxLegsThree"], []),
    # --- pre: 뽑기 전 return 2 네 자리를 자리에서 +1(⓪ 커밋 — 생산 코드는 로트 시작과 같음) ---
    ("P1", "pre", LA, [("case allUp:\n\t\treturn 2, inverse, h52, nil", "case allUp:\n\t\treturn 3, inverse, h52, nil")], "항목 7 「모두 위」 return 2 → 3", [], []),
    ("P2", "pre", SC, [("at(roe, scoreROEHigh):\n\t\treturn 2\n", "at(roe, scoreROEHigh):\n\t\treturn 3\n")], "scoreProfitability(항목 3) 윗 칸 return 2 → 3", [], []),
    ("P3", "pre", SC, [("ratio.Cmp(scoreDebtHigh) <= 0:\n\t\treturn 2\n", "ratio.Cmp(scoreDebtHigh) <= 0:\n\t\treturn 3\n")], "scoreLeverage(항목 4) 윗 칸 return 2 → 3", [], []),
    ("P4", "pre", SC, [("y.Cmp(scoreYieldHigh) >= 0:\n\t\treturn 2\n", "y.Cmp(scoreYieldHigh) >= 0:\n\t\treturn 3\n")], "scoreYield(항목 6) 윗 칸 return 2 → 3", [], []),
    # --- post: 뽑은 뒤 네 자리를 자리에서 +1(선언은 그대로 — 거울 시험이 아니라 행동 시험이 잡아야) · 선언 +1(① 커밋부터) ---
    ("Q1", "post", LA, [("case allUp:\n\t\treturn laneAItemPointsMax, inverse, h52, nil", "case allUp:\n\t\treturn laneAItemPointsMax + 1, inverse, h52, nil")], "항목 7 「모두 위」 자리 +1", ["TestLaneAItem7"], MIRROR[:2]),
    ("Q2", "post", SC, [("at(roe, scoreROEHigh):\n\t\treturn laneAItemPointsMax\n", "at(roe, scoreROEHigh):\n\t\treturn laneAItemPointsMax + 1\n")], "scoreProfitability 윗 칸 자리 +1", ["TestScoreProfitabilityTable"], MIRROR[:2]),
    ("Q3", "post", SC, [("ratio.Cmp(scoreDebtHigh) <= 0:\n\t\treturn laneAItemPointsMax\n", "ratio.Cmp(scoreDebtHigh) <= 0:\n\t\treturn laneAItemPointsMax + 1\n")], "scoreLeverage 윗 칸 자리 +1", ["TestScoreLeverageTable"], MIRROR[:2]),
    ("Q4", "post", SC, [("y.Cmp(scoreYieldHigh) >= 0:\n\t\treturn laneAItemPointsMax\n", "y.Cmp(scoreYieldHigh) >= 0:\n\t\treturn laneAItemPointsMax + 1\n")], "scoreYield 윗 칸 자리 +1", ["TestScoreYieldTable"], MIRROR[:2]),
    ("Q5", "post", LA, [("laneAItemPointsMax  = 2  //", "laneAItemPointsMax  = 3  //")], "laneAItemPointsMax 선언 2 → 3", ["TestR1m2bItemPointsMax2", "TestR1cFullScoreIsFiveItemsAtMax"], []),
    # --- check: 입력 검증(② 커밋부터) ---
    ("C1", "check", "rules_check.go", [("if recent < 2 ||", "if recent < 1 ||")], "아래 경계 < 2 → < 1", ["TestR1cBottomRecentWeeksRange"], []),
    ("C2", "check", "rules_check.go", [("recent > window-1 {", "recent > window {")], "위 경계에서 −1 빼기(창 길이 이하)", ["TestR1cBottomRecentWeeksRange"], []),
    ("C3", "check", "cli.go", [("\tif err := startRulesCheck(); err != nil {\n\t\tfmt.Fprintln(stderr, \"a233-lane-paper-compare:\", err)\n\t\treturn 1\n\t}\n", "")], "cli 의 검사 호출 삭제", ["TestR1cRulesCheckStopsEveryCommand"], []),
    ("C4", "check", "cli.go", [("\t\tfmt.Fprintln(stderr, \"a233-lane-paper-compare:\", err)\n\t\treturn 1\n\t}\n\t// rules-dump", "\t\tfmt.Fprintln(stderr, \"a233-lane-paper-compare:\", err)\n\t}\n\t// rules-dump")], "검사 오류를 삼킴(찍고 계속)", ["TestR1cRulesCheckStopsEveryCommand"], []),
    ("C5", "check", "rules_check.go", [("checkBottomRecentWeeks(laneBReentryBottomRecentWeeks, laneBReentryBottomWeeks)", "checkBottomRecentWeeks(laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks)")], "진입 함수 인자 맞바꿈", ["TestR1cRulesCheckCurrentPasses"], []),
    ("C6", "check", "rules_check.go", [("return checkBottomRecentWeeks(laneBReentryBottomRecentWeeks, laneBReentryBottomWeeks)", "return nil")], "진입 함수가 nil 만 돌려줌(지금 값에서 행동 동등 — 자체 리뷰 지적 2)", ["TestR1cRulesCheckWiring"], []),
    ("C7", "check", "rules_check.go", [("var startRulesCheck = rulesCheck", "var startRulesCheck = func() error { return nil }")], "seam 초기값이 검사를 건너뜀(지금 값에서 행동 동등 — 자체 리뷰 지적 2)", ["TestR1cRulesCheckWiring"], []),
    # --- text: 리포트 문구(③ 커밋부터) ---
    ("T1", "text", RP, [("신호 단위 %d·%d주 수익(진입가 대비, 달력 %d·%d일", "신호 단위 4·8주 수익(진입가 대비, 달력 %d·%d일"),
                        ("\t\tfirst, second, 7*first, 7*second, first, second)", "\t\t7*first, 7*second, first, second)")], "머리 줄의 주 수를 숫자 4·8 로 되돌림", ["TestR1cSignalReturnsHeadFollowsWeeks"], []),
    ("T2", "text", RP, [("\t\tfirst, second, 7*first, 7*second, first, second)", "\t\tsecond, first, 7*second, 7*first, second, first)")], "두 주 수 맞바꿈", ["TestR1cSignalReturnsHeadFollowsWeeks"], []),
    ("T3", "text", RP, [("7*first, 7*second, first, second)", "6*first, 6*second, first, second)")], "날 수 식의 7 → 6", ["TestR1cSignalReturnsHeadFollowsWeeks"], []),
    ("T4", "text", RP, [("signalReturnsHead(reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks)", "signalReturnsHead(4, 8)")], "부르는 자리에 숫자 4 · 8(상수를 바꿔도 문구가 안 따라옴)", ["TestR1cSignalReturnsHeadReadsReportKeys"], []),
    ("T5", "text", RP, [("| 진입가 | %d주 | %d주 |", "| 진입가 | 4주 | 8주 |"), ("7*first, 7*second, first, second)", "7*first, 7*second)")], "표 머리의 주 수를 숫자로 되돌림", ["TestR1cSignalReturnsHeadFollowsWeeks"], []),
]


def groups_of(sel):
    names = {g for _, g, *_ in M}
    ids = set()
    for a in sel:
        if a in names:
            ids |= {mid for mid, g, *_ in M if g == a}
        else:
            ids.add(a)
    return ids


def run_all(only):
    # 공용 틀의 run_all 과 같은 순서(대조군 → 변이 → 끝 대조군 → sha256) — 변이마다 need/deny 판정만 더함.
    start = digest()
    print(f"SOURCE sha256 {start}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("control not GREEN — stop")
    tally, bad = {}, 0
    for mid, g, f, pairs, desc, need, deny in M:
        if only and mid not in only:
            continue
        ns["fresh"]()
        miss = ns["apply"]((mid, f, pairs, desc))
        if miss:
            v, d = "NOT_APPLIED", [miss]
        else:
            v, d = ns["run"]()
        ok = v == "CAUGHT" and all(n in d for n in need) and not any(n in d for n in deny)
        bad += not ok
        tally[v] = tally.get(v, 0) + 1
        outside = [n for n in d if n.split("/")[0] not in MIRROR]
        print(f"{mid} [{g}] {v} {'OK' if ok else 'BAD'} | {desc} | {f} | need {need} deny {deny} | 거울 셋 밖 {len(outside)} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL-END (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("end control not GREEN — results invalid")
    end = digest()
    print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
    if end != start:
        sys.exit("source package changed during the run")
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())), "· need/deny 어긋남", bad)


ns["run_all"] = run_all
only = groups_of(args)

if DRY:
    bad = n = 0
    for mid, g, f, reps, *_ in M:
        if only and mid not in only:
            continue
        n += 1
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            c = s.count(old)
            if c != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, c, repr(old[:70]))
    print("dry: 변이", n, "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
sys.argv = [HARN, ROOT] + sorted(only)
ns["main"]()
