#!/usr/bin/env python3
# a233 로트 D 둘째 묶음(r1d2 — 5번 리다이렉트 · 허용 주소, 1가 결함 봉) Manager 독립 변이(2026-12-15) — 구현자 묶음(r1d2_mutation H1~H14 · O1~O3 · B1~B11)이 안 잰 자리만.
# 틀은 구현자 하네스와 같음(공용 w2c_mutation — 메모리 상한 6G · 사본 · 무변이 대조군 앞뒤 · 앵커 1회 일치 · 원본 sha256 불변 · 빌드 실패는 CAUGHT 아님).
# need/deny 는 비움 — 「어느 시험이든 잡는가」 만 잼(생존이 나오면 시험을 더하지 않고 먼저 보고).
# 실행: python3 -I <this> <r1d 워크트리 루트> [--dry] [id ...]   (실호출 0)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1d2_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1d2-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1d2-mgr-mut-"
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

RC, SR, AD, RP, SE = "run_cmd.go", "source_record.go", "account_day.go", "report.go", "session.go"
ORIGIN_OK = 'if err != nil || o.Host == "" || o.Scheme != "https" && o.Scheme != "http" {'
CLOSE = "\t\tif req.Body != nil {\n\t\t\treq.Body.Close()\n\t\t}\n"
NOVALID = "if i, h := a.position(m, sym); h && a.Positions[i].StopUnjudged && len(bad[sym]) > 0 {"
EV = 'log.event(a, m, sym, EventExitUnavailable, ReasonBarMalformedNoValidBar, "")'
DSYM = "\t\t\t\t\tdefectSyms[m][e.Symbol] = true\n"
SEEN = "\t\t\t\t\tseen[k] = true\n"
GUARD = "case mb.high.Cmp(mb.low) < 0:"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    ("P1", "redir", RC, [(ORIGIN_OK, 'if err != nil || o.Scheme != "https" && o.Scheme != "http" {')], "기준 주소의 빈 호스트 검사를 뺌", [], []),
    ("P2", "redir", RC, [(ORIGIN_OK, 'if err != nil || o.Host == "" {')], "기준 주소의 scheme 검사를 뺌", [], []),
    ("P4", "redir", SR, [(CLOSE, "")], "거절 때 요청 본문을 안 닫음", [], []),
    ("P5", "redir", SR, [('why = "outside the allowed origin"', 'why = "outside the read allow list"')], "주소 거절 문구를 경로 거절 문구로(두 층이 안 갈림)", [], []),
    ("Q2", "bar", AD, [(NOVALID, "if i, h := a.position(m, sym); h && a.Positions[i].StopUnjudged {")], "새 사건이 「분봉이 통째로 없는 날」 에도 남(두 사유가 겹침)", [], []),
    ("Q13", "bar", AD, [(EV, EV + "\n\t\t\ta.Positions[i].StopUnjudged = false")], "새 사건을 남긴 뒤 표시를 지움(다음 거래일 지연 손절이 사라짐)", [], []),
    ("Q5", "bar", RP, [(DSYM, ""), (SEEN, SEEN + DSYM)], "못 읽는 기록뿐인 종목이 결함 종목 목록에서 빠짐", [], []),
    ("Q6", "bar", RP, [("k := [3]string{string(m), l.ref.day, e.Symbol}", 'k := [3]string{string(m), "", e.Symbol}')], "결함 봉 수가 날을 안 가름(같은 종목의 둘째 날 누락)", [], []),
    ("Q8", "bar", RP, [("return n, err == nil && n > 0", "return n, err == nil && n >= 0")], "dropped=0 을 읽은 것으로 봄", [], []),
    ("Q11", "bar", RP, [("if unread[m] > 0 {", "if unread[m] > 1 {")], "셈 불가 1건은 안 냄", [], []),
    ("Q15", "bar", SE, [(GUARD, "case vol.Sign() > 0 && mb.high.Cmp(mb.low) < 0:")], "거래량 0 인 뒤집힌 봉은 결함으로 안 봄", [], []),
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
