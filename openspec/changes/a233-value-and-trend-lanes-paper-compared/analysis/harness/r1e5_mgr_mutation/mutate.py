#!/usr/bin/env python3
# a233 r1e5(확인 단위 규칙 + 보류 종목 수리) Manager 독립 변이(2026-12-16) — 구현자 묶음(r1e5_mutation U1~U26 · C · K)이 안 잰 자리만.
# 틀은 구현자 하네스와 같음(공용 w2c_mutation — 메모리 상한 6G · 사본 · 무변이 대조군 앞뒤 · 앵커 1회 일치 · 원본 sha256 불변 · 빌드 실패는 CAUGHT 아님).
# need/deny 는 비움 — 「어느 시험이든 잡는가」 만 잼(생존이 나오면 시험을 더하지 않고 먼저 보고).
# 실행: python3 -I <this> <r1e5 워크트리 루트> [--dry] [id ...]   (실호출 0)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1e5_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1e5-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1e5-mgr-mut-"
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

OD, LA, AL, AA, CV = "opendart.go", "lanea.go", "assemble_laneb.go", "assemble_lanea_logic.go", "report_cvbd.go"
HLOOP = "\t\tif krFiledOnOrBefore(id, day) && !got[id] {\n\t\t\theldOK = false\n\t\t}\n"
HEAD = "\t\tif r.head {\n\t\t\tavail++\n\t\t}\n"
HELD = "m.Held[r.StockCode] = append(m.Held[r.StockCode], r.RceptNo)"
FILE = "m.Filings[r.StockCode] = append(m.Filings[r.StockCode], FinFiling{FilingID: r.RceptNo, Date: date})"
XA = "\t\tif up, err := cross(s, laneAEntryMADays, true); err == nil && up {\n"
XB = "\n\tup, err := cross(s, laneAEntryMADays, true)\n"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    ("R1", "held", AL, [(HLOOP, "\t\tif krFiledOnOrBefore(id, day) {\n\t\t\theldOK = got[id]\n\t\t}\n")], "보류 행이 둘 이상이면 마지막 것만 봄(앞 보류 행의 상세 없음이 묻힘)", [], []),
    ("R2", "held", OD, [("out.Held[k] = append(out.Held[k], v...)", "out.Held[k] = v")], "창 합치기가 보류 행을 덮어씀(두 창에 나뉜 보류 행 중 한 창 것만 남음)", [], []),
    ("R3", "held", OD, [(HELD, "m.Held[r.StockCode] = []string{r.RceptNo}")], "한 창 안 보류 행을 마지막 하나만 남김", [], []),
    ("R4", "held", AL, [("sl.cbOK = heldOK\n", "sl.cbOK = heldOK || listed\n")], "발행결정 행이 같이 있으면 보류 미확인을 통과시킴(사유 글자만 남음)", [], []),
    ("R5", "unit", AL, [(HEAD, "\t\tif r.head {\n\t\t\tavail = 1\n\t\t}\n")], "남은 덮개를 하나까지만 쌓음(원 공시 둘 뒤에 정정본 둘이 온 정상 꼴 거부)", [], []),
    ("R6", "unit", AL, [(HEAD, "\t\tif r.head && r.detail {\n\t\t\tavail++\n\t\t}\n")], "상세가 온 머리 행만 덮개로 침(정정 사슬 거부)", [], []),
    ("R7", "unit", OD, [("out.Filings[k] = append(out.Filings[k], v...)", "out.Filings[k] = v")], "창 합치기가 발행결정 행을 덮어씀(다른 창의 미확인 단위가 사라짐)", [], []),
    ("R8", "unit", OD, [(FILE, "m.Filings[r.StockCode] = []FinFiling{{FilingID: r.RceptNo, Date: date}}")], "한 창 안 발행결정 행을 마지막 하나만 남김", [], []),
    ("R9", "lanea", AA, [("CBChecked: sl.cbOK,", "CBChecked: sl.cbOK || len(sl.d.missing) > 0,")], "레인 A 가 결측이 있어도 확인된 것으로 넘김", [], []),
    ("R10", "report", CV, [("range r.stages(MarketKR, stageSignals)", "range r.stages(MarketKR, stageSignals)[:1]")], "셈이 첫 날만 셈(여러 날 합이 아님)", [], []),
    ("R11", "unit", AL, [("\trec.CBCovered = sl.covered\n", "\trec.CBCovered = min(sl.covered, 1)\n")], "덮임 수를 있다 · 없다로만 기록", [], []),
    # 옛 D3 · D4(r1m2b2) · S2a · S2b(r1m2b_mgr) — 회복 돌파 호출이 r1d 에서 두 자리가 되어 옛 앵커가 안 걸림. 자리마다 나눠 잼.
    ("D3a", "cross", LA, [(XA, XA.replace("MADays,", "MADays-1,"))], "눌림 갈래 안 회복 돌파 20일선 −1", [], []),
    ("D4a", "cross", LA, [(XA, XA.replace("MADays,", "MADays+1,"))], "눌림 갈래 안 회복 돌파 20일선 +1", [], []),
    ("D3b", "cross", LA, [(XB, XB.replace("MADays,", "MADays-1,"))], "회복 갈래 돌파 20일선 −1", [], []),
    ("D4b", "cross", LA, [(XB, XB.replace("MADays,", "MADays+1,"))], "회복 갈래 돌파 20일선 +1", [], []),
    # 옛 K2(r1e_mgr — 보류 행을 원 공시 목록에 넣음)는 단위 규칙 뒤 결과가 같음(원 공시 목록은 발행결정 행의 번호로만 조회). 같은 뜻을 새 꼴로: 보류 행을 발행결정 행으로도 셈.
    ("R12", "held", OD, [(HELD, HELD + '\n\t\t\tm.Filings[r.StockCode] = append(m.Filings[r.StockCode], FinFiling{FilingID: r.RceptNo, Date: r.RceptDt[:4] + "-" + r.RceptDt[4:6] + "-" + r.RceptDt[6:]})')], "보류 행을 발행결정 행으로도 셈(옛 K2 의 새 꼴)", [], []),
    # 옛 C1 · C2(r1c check — 최근 주 범위 검사의 두 경계)는 r1c2 에서 줄 모양이 바뀌어 앵커가 안 걸림. 새 줄에 다시 앉힘.
    ("R13", "check", "rules_check.go", [("recent < 2 || recent > most {", "recent < 1 || recent > most {")], "최근 주 아래 경계 < 2 → < 1(옛 C1)", [], []),
    ("R14", "check", "rules_check.go", [("recent < 2 || recent > most {", "recent < 2 || recent > most+1 {")], "최근 주 위 경계를 한 칸 넓힘(옛 C2)", [], []),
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
        print(f"{mid} [{g}] {v} {'OK' if ok else 'BAD'} | {desc} | {f} | need {need} deny {deny} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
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
