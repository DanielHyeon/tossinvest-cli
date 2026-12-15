#!/usr/bin/env python3
# a233 로트 C2(사람 회신 2026-12-15 「a233 회신 — 로트 C: 생존 하나는 C2로, weeklyBottom의 5도 C2에서」) 구현자 변이.
# 틀은 r1c_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음 · 잡은 시험 이름 전부 출력 ·
# 변이마다 need(잡은 목록에 있어야) / deny(없어야) 판정 OK / BAD.
# 묶음: legs(⓪ 커밋부터 — TestLaneBLegs 표가 세 레그를 다 씀) ·
#       bottom(① 커밋부터 — 「창 − 1」 한 식 · 안쪽 함수 weeklyBottomOf) ·
#       review(자체 리뷰 수리 뒤 — 검사 쪽 비교 · 문구가 식의 값을 쓰는지) ·
#       moved(① 커밋부터 — 옛 하네스가 weeklyBottom 줄에 앵커를 건 변이를 새 앵커로 옮겨 적음; 옛 하네스 파일은 고치지 않음 — 옛 앵커는 이제 0곳).
# 옛 기록의 동등 변이(W2 = A2 · W6 = A6 = P6b · 새 B11)는 첫 판에서 need None(SURVIVED 기대)으로 넣었으나 전부 CAUGHT — 행동은 여전히 동등이고
# (받는 입력에서 판정 같음) 잡은 것은 모양 시험(weeklyBottomOf 의 0 아닌 정수 리터럴 0 — B3 「숫자 5」 를 막으려 넣은 핀)과, A2 · W2 는 「거절 값(최근 주 = 창)은 panic」 줄임.
# 죽이려고 더한 시험은 없음. 둘째 판에서 need 를 실제로 잡은 시험으로 고쳐 다시 돌림(r1c2-mutations.txt 에 첫 판 · 둘째 판 둘 다). need None 은 이제 쓰지 않음.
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
ns = {"__name__": "r1c2_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1c2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1c2-mut-"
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

LB, RC = "laneb.go", "rules_check.go"
LEGS = "TestLaneBLegs"
# ① 뒤 weeklyBottomOf 의 앵커(옛 하네스의 PRIOR · RECENT · FIRST 자리).
PRIOR = "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent] {"
RECENT = "for _, p := range w[len(w)-recent:] {"
FIRST = "prior := w[len(w)-window]"
GUARD = "if len(w) < window {"
CALL = "return weeklyBottomOf(s, laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks)"
WIRE = "TestR1c2BottomWindowWiring"
START = "TestR1c2BottomPriorStartFollowsWindow"
FULL = "TestR1c2BottomRecentIsWindowMinusOne"
CHK = "TestR1c2BottomCheckAtWindowEdges"
OLD6 = "TestR1m2aWeeklyBottomPriorIsSixWeeksMinusRecentTwo"
EDGE6 = "TestR1m2aWeeklyBottomWindowEdges"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny) — need 가 None 이면 동등 변이(SURVIVED 가 OK).
M = [
    # --- legs(⓪): 레그 판정 ---
    ("L1", "legs", LB, [("legDue := p.Legs < maxLegs &&", "legDue := p.Legs < maxLegs-1 &&")], "legDue 상한 maxLegs → maxLegs−1(3차가 안 나감 — Manager 생존 1)", [LEGS, "TestR1c2LegThreeBudget"], []),
    ("L2", "legs", LB, [("legDue := p.Legs < maxLegs &&", "legDue := p.Legs < maxLegs+1 &&")], "legDue 상한 maxLegs → maxLegs+1(4차가 나감)", [LEGS], []),
    ("L3", "legs", LB, [("Leg: p.Legs + 1, SignalDate", "Leg: p.Legs + 2, SignalDate")], "보유 레그 번호 +1 → +2", [LEGS, "TestR1c2LegThreeBudget"], []),
    ("L4", "legs", LB, [("Leg: p.Legs + 1, SignalDate", "Leg: p.Legs, SignalDate")], "보유 레그 번호 +1 → +0", [LEGS, "TestR1c2LegThreeBudget"], []),
    ("L5", "legs", LB, [("New: true, Leg: 1, ATR", "New: true, Leg: 2, ATR")], "새 포지션 1차 → 2차(레그 0 → 1차 길)", ["TestV2EntryATRIsSignalDay"], []),
    ("L6", "legs", LB, [("New: true, Leg: 1, ATR", "New: true, Leg: 0, ATR")], "새 포지션 1차 → 0", ["TestV2EntryATRIsSignalDay"], []),
    # --- bottom(①): 「창 − 1」 한 식 ---
    ("B1", "bottom", LB, [("{ return window - 1 }", "{ return window - 2 }")], "식 window − 1 → window − 2(검사 위 경계 · 앞 창 시작 둘 다)", [START, CHK, "TestR1cBottomRecentWeeksRange"], []),
    ("B2", "bottom", LB, [("{ return window - 1 }", "{ return window }")], "식 window − 1 → window(검사가 창 = 최근 주를 받음)", [CHK, "TestR1cBottomRecentWeeksRange"], []),
    ("B3", "bottom", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-recent] {")], "앞 창 시작을 숫자 5 로 되돌림(창 7 · 8 이 죽여야)", [START, FULL, WIRE], []),
    ("B4", "bottom", RC, [("most := bottomWeeksAfterOldest(window)", "most := window - 1")], "검사 쪽을 window − 1 로 따로 적음(지금 값에서 행동 동등 — AST 가 죽여야)", [WIRE], []),
    ("B5", "bottom", LB, [(CALL, "return weeklyBottomOf(s, 6, 2)")], "weeklyBottom 이 숫자 6, 2 로 부름(행동 동등 — AST)", [WIRE], []),
    ("B6", "bottom", LB, [(CALL, "return weeklyBottomOf(s, laneBReentryBottomRecentWeeks, laneBReentryBottomWeeks)")], "weeklyBottom 인자 맞바꿈(창 2 · 최근 6 — 첫 판정에서 슬라이스 panic 이 시험 바이너리를 멈춰 AST 시험까지 닿지 않음: 첫 판 need [WIRE] 는 BAD, panic 이 난 시험으로 고침)", ["TestReentryWait"], []),
    ("B7", "bottom", LB, [(FIRST, "prior := w[len(w)-window+1]")], "맨 앞 주 한 칸 뒤", [FULL, OLD6], []),
    ("B8", "bottom", LB, [(FIRST, "prior := w[len(w)-window-1]")], "맨 앞 주 한 칸 앞(창 개 주봉이면 색인 −1)", [FULL], []),
    ("B9", "bottom", LB, [(GUARD, "if len(w) <= window {")], "길이 가드 < → <=(꼭 창 개면 거절)", [FULL, OLD6], []),
    ("B10", "bottom", LB, [(RECENT, "for _, p := range w[len(w)-recent+1:] {")], "최근 창 시작 +1(최근 한 주 덜 봄)", [FULL, EDGE6], []),
    ("B11", "bottom", LB, [(RECENT, "for _, p := range w[len(w)-recent-1:] {")], "최근 창 시작 −1(앞 창 끝 주를 최근으로도 봄 — W6 · A6 · P6b 와 같은 손짓, 행동 동등 · 모양 시험이 잡음)", [WIRE], []),
    ("B12", "bottom", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent+1] {")], "앞 창 끝 +1(뒤에서 둘째가 앞 창에 듦)", [EDGE6], []),
    ("B13", "bottom", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {")], "앞 창 끝 −1(뒤에서 셋째를 안 봄)", [START, EDGE6], []),
    # 자체 리뷰 적대 패스 지적 3(수리 뒤 — 묶음 review): 식을 부르기만 하고 비교 · 문구는 따로 적는 손짓(모든 창에서 행동 동등 — AST ③ 이 죽여야).
    ("R1", "review", RC, [("recent < 2 || recent > most {", "recent < 2 || recent >= window {")], "위 경계 비교를 recent >= window 로 따로 적음(most 는 문구에만)", [WIRE], []),
    ("R2", "review", RC, [("recent, most, window)", "recent, window-1, window)")], "오류 문구의 허용 범위를 window-1 로 따로 적음", [WIRE], []),
    # --- moved: 옛 하네스 변이를 새 앵커로(옛 id 그대로 — 옛 판정은 r1c2-mutations.txt 표에) ---
    ("G1", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window)+1 : len(w)-recent] {")], "r1m_mgr G1 — 앞 창 시작 −5 → −4", [OLD6], []),
    ("G2", "moved", LB, [(RECENT, "for _, p := range w[len(w)-recent+1:] {")], "r1m_mgr G2 — 최근 창 2주 → 1주", [OLD6], []),
    ("A1", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window)+1 : len(w)-recent] {")], "r1m2a A1 — 앞 창 시작 −5 → −4", [OLD6], []),
    ("A2", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window)-1 : len(w)-recent] {")], "r1m2a A2 — 앞 창 시작 −5 → −6(받는 값에서 행동 동등 · 모양 시험과 「거절 값은 panic」 줄이 잡음)", [WIRE, "TestR1c2BottomAcceptedNeverPanics"], []),
    ("A3", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent+1] {")], "r1m2a A3 — 앞 창 끝 −2 → −1", [OLD6], []),
    ("A4", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {")], "r1m2a A4 — 앞 창 끝 −2 → −3", [OLD6], []),
    ("A5", "moved", LB, [(RECENT, "for _, p := range w[len(w)-recent+1:] {")], "r1m2a A5 — 최근 창 시작 −2 → −1", [OLD6], []),
    ("A6", "moved", LB, [(RECENT, "for _, p := range w[len(w)-recent-1:] {")], "r1m2a A6 — 최근 창 시작 −2 → −3(행동 동등 · 모양 시험이 잡음)", [WIRE], []),
    ("A7", "moved", LB, [(FIRST, "prior := w[len(w)-window+1]")], "r1m2a A7 — 맨 앞 주 한 칸 뒤", [OLD6], []),
    ("A8", "moved", LB, [(FIRST, "prior := w[len(w)-window-1]")], "r1m2a A8 — 맨 앞 주 한 칸 앞", [OLD6], []),
    ("H3", "moved", LB, [(GUARD, "if len(w) <= window {")], "r1m2a_mgr H3 — 꼭 6주도 거절", [OLD6], []),
    ("H4", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent+1] {"), (RECENT, "for _, p := range w[len(w)-recent+1:] {")], "r1m2a_mgr H4 — 두 경계 같이 한 주 뒤로", [OLD6], []),
    ("H5", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {"), (RECENT, "for _, p := range w[len(w)-recent-1:] {")], "r1m2a_mgr H5 — 두 경계 같이 한 주 앞으로", [OLD6], []),
    ("P6a", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {")], "r1m2b P6a — 앞 창 끝 2 → 3", [OLD6], []),
    ("P6b", "moved", LB, [(RECENT, "for _, p := range w[len(w)-recent-1:] {")], "r1m2b P6b — 최근 창 시작 2 → 3(행동 동등 · 모양 시험이 잡음)", [WIRE], []),
    ("P6c", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {"), (RECENT, "for _, p := range w[len(w)-recent-1:] {")], "r1m2b P6c — 두 자리 함께 2 → 3", [OLD6], []),
    ("W1", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window)+1 : len(w)-recent] {")], "r1m2b_mgr W1 — 앞 창 시작 −5 → −4", [OLD6], []),
    ("W2", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window)-1 : len(w)-recent] {")], "r1m2b_mgr W2 — 앞 창 시작 −5 → −6(받는 값에서 행동 동등 · 모양 시험과 「거절 값은 panic」 줄이 잡음)", [WIRE, "TestR1c2BottomAcceptedNeverPanics"], []),
    ("W3", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent+1] {")], "r1m2b_mgr W3 — 앞 창 끝만 −2 → −1", [OLD6], []),
    ("W4", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {")], "r1m2b_mgr W4 — 앞 창 끝만 −2 → −3", [OLD6], []),
    ("W5", "moved", LB, [(RECENT, "for _, p := range w[len(w)-recent+1:] {")], "r1m2b_mgr W5 — 최근 창 시작만 −2 → −1", [OLD6], []),
    ("W6", "moved", LB, [(RECENT, "for _, p := range w[len(w)-recent-1:] {")], "r1m2b_mgr W6 — 최근 창 시작만 −2 → −3(행동 동등 · 모양 시험이 잡음)", [WIRE], []),
    ("W7", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent+1] {"), (RECENT, "for _, p := range w[len(w)-recent+1:] {")], "r1m2b_mgr W7 — 두 경계 같이 한 주 뒤로", [OLD6], []),
    ("W8", "moved", LB, [(PRIOR, "for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent-1] {"), (RECENT, "for _, p := range w[len(w)-recent-1:] {")], "r1m2b_mgr W8 — 두 경계 같이 한 주 앞으로", [OLD6], []),
    ("P26", "moved", LB, [(GUARD, "if len(w) < window+1 {"), (FIRST, "prior := w[len(w)-window-1]")], "r1m P26 — 길이 가드 · 맨 앞 주 6 → 7(앞 창 시작은 옛 손짓처럼 그대로)", ["TestR1mWeeklyBottomSixWeeks"], []),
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
        if need is None:
            ok = v == "SURVIVED"  # 옛 기록의 동등 변이
        else:
            ok = v == "CAUGHT" and all(n in d for n in need) and not any(n in d for n in deny)
        bad += not ok
        tally[v] = tally.get(v, 0) + 1
        print(f"{mid} [{g}] {v} {'OK' if ok else 'BAD'} | {desc} | {f} | need {'동등(SURVIVED)' if need is None else need} deny {deny} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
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
