#!/usr/bin/env python3
# a233 로트 D 셋째 묶음(r1e — 7번 목록 총건수 · 9번 음수 부채총계) Manager 독립 변이(2026-12-15) — 구현자 묶음(r1e_mutation L1~L9 · D1~D5)이 안 잰 자리만.
# 틀은 구현자 하네스와 같음(공용 w2c_mutation — 메모리 상한 6G · 사본 · 무변이 대조군 앞뒤 · 앵커 1회 일치 · 원본 sha256 불변 · 빌드 실패는 CAUGHT 아님).
# need/deny 는 비움 — 「어느 시험이든 잡는가」 만 잼(생존이 나오면 시험을 더하지 않고 먼저 보고).
# 실행: python3 -I <this> <r1e 워크트리 루트> [--dry] [id ...]   (실호출 0)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1e_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1e-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1e-mgr-mut-"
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

OD, SC, AL = "opendart.go", "score.go", "assemble_laneb.go"
HELD = "m.Held[r.StockCode] = append(m.Held[r.StockCode], r.RceptNo)"
GUARD = "\t\t\tif rows != first.TotalCount {\n"
PREFIX = "strings.HasPrefix(de.Detail, dartCBRowsMismatch)"
LG = "\t\tif liab.Sign() < 0 {\n"
LMISS = "item4 = scoreMissing(4, ScoreReasonLiabilitiesNeg, nil)"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    ("N1", "list", OD, [(GUARD, "\t\t\tif page == 1 && rows != first.TotalCount {\n")], "한 쪽짜리 목록만 대조(여러 쪽 목록의 어긋남 통과)", [], []),
    ("N3", "list", OD, [(PREFIX, 'strings.HasPrefix(de.Detail, "list:")')], "캐시 지우기 인식을 목록 실패 전부로 넓힘", [], []),
    ("N5", "liab", SC, [(LG, "\t\tif eq.Sign() < 0 {\n")], "부채총계 대신 자본총계 음수를 봄", [], []),
    ("N6", "liab", SC, [(LMISS, "item4 = scoreMissing(2, ScoreReasonLiabilitiesNeg, nil)")], "미채점 항목 번호를 2 로", [], []),
    ("N7", "liab", SC, [(LG, "\t\tif liab.Sign() < 0 && eq.Sign() > 0 {\n")], "자본총계가 양수일 때만 미채점(부채 음수 · 자본 0 이하는 다시 채점)", [], []),
    ("K1", "cb", AL, [("if len(got) < len(orig) {", "if len(got) != len(orig) {")], "상세가 원 공시보다 많아도 판정 불가(등호 — 정정본만 온 정상 꼴 거부)", [], []),
    ("K2", "cb", OD, [(HELD, HELD + "\n\t\t\tm.Originals[r.StockCode] = append(m.Originals[r.StockCode], r.RceptNo)")], "보류 행(이름이 정확히 같지 않은 것)도 원 공시로 셈", [], []),
    ("K3", "cb", OD, [("out.Originals[k] = append(out.Originals[k], v...)", "out.Originals[k] = v")], "창 합치기가 원 공시를 덮어씀(두 창에 나뉜 원 공시 중 한 창 것만 남음)", [], []),
    ("K4", "cb", OD, [('if !strings.HasPrefix(r.ReportName, "[") {', 'if !strings.HasPrefix(r.ReportName, "[기재정정]") {')], "기재정정이 아닌 대괄호 머리 행을 원 공시로 셈", [], []),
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
