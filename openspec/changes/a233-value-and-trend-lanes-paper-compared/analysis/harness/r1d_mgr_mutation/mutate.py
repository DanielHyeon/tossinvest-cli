#!/usr/bin/env python3
# a233 로트 D Manager 독립 변이(2026-12-15) — 구현자 묶음(r1d_mutation: gap 13 · dup 7 · kind 10)이 안 잰 자리만.
# 틀은 구현자 하네스와 같음(공용 w2c_mutation 틀 — 메모리 상한 6G · 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 · 원본 sha256 불변 ·
# 빌드 실패는 CAUGHT 로 세지 않음). need/deny 는 비워 둠 — 「어느 시험이든 잡는가」 만 잼(생존이 나오면 시험을 더하지 않고 먼저 보고).
#   gap  — 개장 = 진입 − 1 분 경계 · EntryPrice 상태/이름표 · SessionOpen · USProxyGap 가드가 ok 를 냄 · LimitFill 에 가드를 더함(지금 행동 고정 시험이 잡는지).
#   dup  — 키에서 종목을 뺌 · 문구의 줄 수를 상수로 · 계좌 A 만 봄 · KR 주문만 봄.
#   kind — 눌림 갈래 안 cross 의 일수 ±1 · 방향 · 거래량 조건 빼기 · 돌파 조건 빼기 · omitempty 빼기 · 겹친 날 재진입을 막음.
# 실행: python3 -I <this> <로트 D 워크트리 루트> [--dry] [묶음 이름 · 변이 id ...]   (실호출 0)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1d_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1d-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1d-mgr-mut-"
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

MI, AC, LA = "minute.go", "account.go", "lanea.go"
G_EP = "return Outcome{Status: StatusHeld, Reason: ReasonOpenDelayed, Label: hhmm(s.entry)}"
G_SO = "return Outcome{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil // 지연 개장일 — 진입 시각까지"
G_US = "return GapResult{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil // 지연 개장일 — 「첫"
LF = "return Outcome{}, err\n\t}\n\tif badAt(rb, s.entry) {"
KEY = "k := key{id: a.ID, market: o.Market, symbol: o.Symbol}"
FILT = "\t\t\tif o.Side != SideBuy || !o.New {\n"
CROSS = "if up, err := cross(s, laneAEntryMADays, true); err == nil && up {"
SURGE = "if surge, err := volumeSurge(s); err == nil && surge {"
REENT = "if c.tradingDaysSince(st.Date) < reentryWaitDays || sig.Entry != EntryRecovery {"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    ("Z1", "gap", MI, [("return s.open >= s.entry", "return s.open >= s.entry-1")], "개장이 진입 1분 전인 날도 지연으로 봄(반대쪽 경계)", [], []),
    ("Z2", "gap", MI, [(G_EP, G_EP.replace("StatusHeld", "StatusUnavailable"))], "EntryPrice 지연 개장 상태 보류 → 판정 불가", [], []),
    ("Z3", "gap", MI, [(G_EP, G_EP.replace("hhmm(s.entry)", "hhmm(s.open)"))], "EntryPrice 지연 개장 이름표를 개장 시각으로", [], []),
    ("Z4", "gap", MI, [(G_SO, "return Outcome{Status: StatusOK}, nil // 지연 개장일 — 진입 시각까지")], "SessionOpen 가드가 빈 값 ok 를 냄", [], []),
    ("Z5", "gap", MI, [(LF, "return Outcome{}, err\n\t}\n\tif s.openDelayed() {\n\t\treturn Outcome{Status: StatusHeld, Reason: ReasonOpenDelayed}, nil\n\t}\n\tif badAt(rb, s.entry) {")], "LimitFill 에 지연 개장 가드를 더함(바꾸지 않기로 한 자리)", [], []),
    ("Z7", "gap", MI, [(G_US, "return GapResult{Status: StatusOK}, nil // 지연 개장일 — 「첫")], "USProxyGap 가드가 빈 값 ok 를 냄", [], []),
    ("Y1", "dup", AC, [(KEY, "k := key{id: a.ID, market: o.Market}")], "키에서 종목을 뺌(다른 종목 신규 매수 둘도 거절)", [], []),
    ("Y2", "dup", AC, [("k.id, k.market, k.symbol, n[k])", "k.id, k.market, k.symbol, 2)")], "문구의 줄 수를 상수 2 로", [], []),
    ("Y3", "dup", AC, [(FILT, "\t\t\tif o.Side != SideBuy || !o.New || a.ID != AccountA {\n")], "계좌 A 의 중복만 봄", [], []),
    ("Y4", "dup", AC, [(FILT, "\t\t\tif o.Side != SideBuy || !o.New || o.Market != MarketKR {\n")], "KR 주문의 중복만 봄", [], []),
    ("X1", "kind", LA, [(CROSS, CROSS.replace("laneAEntryMADays", "laneAEntryMADays+1"))], "눌림 갈래 안 돌파의 일수 +1", [], []),
    ("X2", "kind", LA, [(CROSS, CROSS.replace("laneAEntryMADays", "laneAEntryMADays-1"))], "눌림 갈래 안 돌파의 일수 −1", [], []),
    ("X3", "kind", LA, [(CROSS, CROSS.replace("true", "false"))], "눌림 갈래 안 돌파 방향을 아래로", [], []),
    ("X4", "kind", LA, [(SURGE, "if _, err := volumeSurge(s); err == nil {")], "겹침 판정에서 거래량 조건을 뺌(눌림 + 돌파만으로 회복)", [], []),
    ("X5", "kind", LA, [(CROSS, "if _, err := cross(s, laneAEntryMADays, true); err == nil {")], "겹침 판정에서 돌파 조건을 뺌(눌림 + 거래량만으로 회복)", [], []),
    ("X6", "kind", LA, [('`json:"entry_both,omitempty"`', '`json:"entry_both"`')], "신호 칸 omitempty 를 뺌(빈 값도 실림)", [], []),
    ("X7", "kind", LA, [(REENT, REENT.replace("sig.Entry != EntryRecovery", "sig.Entry != EntryRecovery || sig.EntryBoth"))], "겹친 날은 회복으로 적되 재진입은 막음", [], []),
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
