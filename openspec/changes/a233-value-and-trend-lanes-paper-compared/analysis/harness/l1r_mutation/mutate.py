#!/usr/bin/env python3
# a233 L1r(레인 A 논리 손절 리포트 보강 — 수집 미룸 가름 · 연속 막힌 거래일, tasks 3.36) 구현자 변이. 브리프 5번 목록을 묶음:
#   S 갈래(수집 미룸을 판정 불가에 합침 · 기록 없는 표지를 판정 불가에 넣음 · 기록 없음 줄 숨김/늘 냄 · (나) 괄호에 (가) 갈래)
#   C 연속(기록 없는 거래일을 이어 붙임 · L1 전 단계를 이어 붙임 · 평균을 최대로 · 평균 버림 · 동률 마지막 · 구간 0 을 0 으로)
#   X 기준 · 범위((가)/(나) 기준을 바꿔 씀 · 보유 종목 빼는 조건 제거 · 시장을 섞음)
# 틀은 l1_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 리포트 시험은 지어낸 상태 디렉터리만 읽음)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "l1r_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-l1r-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-l1r-mut-"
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

RS, RL = "report_l1_streak.go", "report_l1.go"
PREV = "\t\t\tprev := prevTradingDay(l.in.Day.TradingDays, l.ref.day)\n"

M = [
    # --- 갈래 ---
    ("S01", RS, [("\tcase slices.Contains(rec.Missing, disclosureGapDeferred):\n\t\ta.deferred++",
                  "\tcase false && slices.Contains(rec.Missing, disclosureGapDeferred):\n\t\ta.deferred++")],
     "수집 미룸(refresh_deferred)을 판정 불가에 합침"),
    ("S02", RS, [("\tcase !ok:\n\t\ta.norec++", "\tcase false && !ok:\n\t\ta.norec++")],
     "기록 없는 표지를 판정 불가에 넣음"),
    ("S03", RL, [("\t\tif ga.norec > 0 {\n", "\t\tif false && ga.norec > 0 {\n")],
     "기록 없음 줄을 숨김(합이 총계와 안 맞음)"),
    ("S04", RL, [("\t\tif ga.norec > 0 {\n", "\t\tif true || ga.norec > 0 {\n")],
     "기록 없음 0 이어도 줄을 냄"),
    ("S05", RL, [("len(soloSyms), na.splitNote())", "len(soloSyms), ga.splitNote())")],
     "(나) 괄호에 (가) 갈래를 씀"),
    ("S06", RS, [("\tif a.norec > 0 {\n\t\ts += ", "\tif false && a.norec > 0 {\n\t\ts += ")],
     "(나) 괄호에서 기록 없음 수를 숨김(첫 판 BTM 점검에서 더함 — 그 시험 TestL1rLongestNotFirst 와 함께)"),
    ("S07", RL, [("\t\tfmt.Fprintf(b, \"- %s 그중 판정 불가", "\t\tif solo > 0 {\n\t\tfmt.Fprintf(b, \"- %s 그중 판정 불가"),
                 ("len(soloSyms), na.splitNote())\n", "len(soloSyms), na.splitNote())\n\t\t}\n")],
     "(나) 0 이면 줄 생략(L1 하네스 P03 — 이 로트가 그 줄 끝을 바꿔 P03 앵커가 0 곳이 되어 여기서 다시 잼, 자기 리뷰 red-team)"),
    # --- 연속 ---
    ("C01", RL, [(PREV, PREV + "\t\t\tfor {\n\t\t\t\tseen := false\n\t\t\t\tfor _, x := range r.stages(m, stageSignals) {\n\t\t\t\t\tseen = seen || x.ref.day == prev\n\t\t\t\t}\n"
                         "\t\t\t\tif seen || prev == \"\" {\n\t\t\t\t\tbreak\n\t\t\t\t}\n\t\t\t\tprev = prevTradingDay(l.in.Day.TradingDays, prev)\n\t\t\t}\n")],
     "끊김 무시 — 기록 없는 거래일을 건너뛰어 이어 붙임"),
    ("C02", RL, [(PREV, PREV + "\t\t\tfor _, x := range r.stages(m, stageSignals) {\n\t\t\t\tif x.ref.day == prev && !x.in.Day.LaneALogicStop {\n"
                         "\t\t\t\t\tprev = prevTradingDay(l.in.Day.TradingDays, prev)\n\t\t\t\t}\n\t\t\t}\n")],
     "L1 전 기록 단계를 건너뛰어 이어 붙임"),
    ("C03", RS, [("\tavg := big.NewRat(int64(total), int64(len(runs))).FloatString(2)",
                  "\tavg := big.NewRat(int64(best.n)+0*int64(total), 1).FloatString(2)")],
     "평균을 최대로"),
    ("C04", RS, [("\tavg := big.NewRat(int64(total), int64(len(runs))).FloatString(2)",
                  "\tavg := big.NewRat(int64(total*100/len(runs)), 100).FloatString(2)")],
     "평균을 반올림 대신 버림"),
    ("C05", RS, [("\t\tif r.n > best.n {", "\t\tif r.n >= best.n {")],
     "최대 동률에서 정렬 마지막을 고름"),
    ("C06", RS, [("\t\treturn \"구간 0개 — 최대 · 평균 해당 없음\"", "\t\treturn \"구간 0개 · 0종목 · 최대 0거래일 · 평균 0.00거래일\"")],
     "구간 0 이면 최대 · 평균을 0 으로 적음"),
    ("C07", RS, [("\t\tif r.n > best.n {", "\t\tif false && r.n > best.n {")],
     "최대를 늘 정렬 첫째로(더 긴 뒤 구간을 안 봄 — 첫 판 BTM 점검에서 더함, TestL1rLongestNotFirst 와 함께)"),
    ("C08", RS, [("\tslices.SortStableFunc(runs, func(x, y *l1rRun) int", "\t_ = cmp.Or[int]\n\tif false {\n\t\tslices.SortStableFunc(runs, func(x, y *l1rRun) int"),
                 ("cmp.Compare(x.start, y.start)) })\n", "cmp.Compare(x.start, y.start)) })\n\t}\n")],
     "구간 정렬 삭제(동률이 넣은 순서로 갈림 — 자기 리뷰 testing, TestL1rTieSortsNotInsertion 과 함께)"),
    # --- 기준 · 범위 ---
    ("X01", RL, [("\\n\", m, ga.streak(), na.streak())", "\\n\", m, na.streak(), ga.streak())")],
     "(가) 기준과 (나) 기준을 바꿔 씀"),
    ("X02", RL, [("!s.LogicUnjudgeable || held[s.Symbol] {", "!s.LogicUnjudgeable {")],
     "보유 종목을 빼는 조건 제거"),
    ("X03", RL, [("\tb.WriteString(l1ReportHead + \"\\n\\n\")\n", "\tb.WriteString(l1ReportHead + \"\\n\\n\")\n\tgaAll, naAll := &l1rBlocked{}, &l1rBlocked{}\n"),
                 ("\t\tga, na := &l1rBlocked{}, &l1rBlocked{} //", "\t\tga, na := gaAll, naAll //")],
     "시장을 섞음(KR · US 가 같은 갈래 · 구간을 씀)"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for a, b in reps:
            n = s.count(a)
            if n != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, n, repr(a[:70]))
            s = s.replace(a, b, 1)
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
