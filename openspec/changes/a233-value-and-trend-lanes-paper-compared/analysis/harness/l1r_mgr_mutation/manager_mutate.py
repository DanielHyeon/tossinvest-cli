#!/usr/bin/env python3
# a233 L1r(레인 A 논리 손절 리포트 보강, 로트 9af4d7b73) Manager 독립 변이 — 구현자 목록(S · C · X 18개)의 이름만 보고, 생산 코드(report_l1.go · report_l1_streak.go)를 읽어 겹치지 않게 고른 꼴.
# 중점: 갈래가 조용히 다른 칸으로 흐르는 길(k4 · k11 · k15) · 연속 구간의 종목 · 길이 · 평균(k6 · k7 · k9 · k18).
#   k4  기록 없는 표지를 「수집 미룸」 으로 셈(구현자 S02 는 판정 불가로)
#   k6  연속 구간을 종목과 무관하게 이음(다른 종목이 이어 막힌 날을 한 구간으로)
#   k7  구간을 이어도 길이를 늘리지 않음(최대가 늘 1)
#   k9  평균의 분모를 구간 수가 아니라 종목 수로
#   k11 총계 아래 두 줄의 수를 맞바꿈(판정 불가 줄에 수집 미룸 수)
#   k15 기록이 있을 때만 셈(기록 없는 표지가 갈래 · 연속에서 조용히 빠짐)
#   k18 연속 줄의 종목 수를 구간 수로
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "l1r_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-l1rmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-l1rmgr-mut-"
RL, RS = "report_l1.go", "report_l1_streak.go"
M = [
    ("k4", RS, [("\tcase !ok:\n\t\ta.norec++\n", "\tcase !ok:\n\t\ta.deferred++\n")],
     "기록 없는 표지를 수집 미룸으로 셈"),
    ("k6", RS, [("\tif r := a.open[sym]; r != nil && prev != \"\" && r.end == prev {", "\tif r := a.open[\"\"]; r != nil && prev != \"\" && r.end == prev {"),
                ("\ta.open[sym] = r\n", "\ta.open[\"\"] = r\n")],
     "연속 구간을 종목과 무관하게 이음"),
    ("k7", RS, [("\t\tr.end, r.n = day, r.n+1\n", "\t\tr.end, r.n = day, r.n\n")],
     "구간을 이어도 길이를 늘리지 않음"),
    ("k9", RS, [("\tavg := big.NewRat(int64(total), int64(len(runs))).FloatString(2)", "\tavg := big.NewRat(int64(total), int64(len(syms))).FloatString(2)")],
     "평균의 분모를 종목 수로"),
    ("k11", RL, [("%d건(후보 · 일)\\n\", m, ga.unjudged)", "%d건(후보 · 일)\\n\", m, ga.deferred)"),
                 ("%d건(후보 · 일)\\n\", m, ga.deferred)\n\t\tif ga.norec", "%d건(후보 · 일)\\n\", m, ga.unjudged)\n\t\tif ga.norec")],
     "총계 아래 두 줄의 수를 맞바꿈"),
    ("k15", RL, [("\t\t\t\tga.add(s.Symbol, l.ref.day, prev, rec, ok)\n", "\t\t\t\tif ok {\n\t\t\t\t\tga.add(s.Symbol, l.ref.day, prev, rec, ok)\n\t\t\t\t}\n")],
     "기록이 있을 때만 셈(기록 없는 표지가 조용히 빠짐)"),
    ("k18", RS, [("len(runs), len(syms), best.n, best.sym", "len(runs), len(runs), best.n, best.sym")],
     "연속 줄의 종목 수를 구간 수로"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, b in reps:
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
