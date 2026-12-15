#!/usr/bin/env python3
# a233 r1d4 구현자 변이 — Manager 생존 넷(r1d2_mgr_mutation P1 · P2 · Q8 · Q15)과 선언 맞바꿈 생존 16(r1c_mgr_swap W01 … W37)을
# 같은 손짓으로 다시 걸고, 「r1d4 의 그 시험이 이름으로 잡음」 을 need 로 판정함(Manager 하네스는 need 를 비워 「어느 시험이든」 만 잼).
# 틀은 r1d2_mgr_mutation 과 같음(공용 w2c_mutation — 메모리 상한 6G · 사본 · 무변이 대조군 앞뒤 · 앵커 1회 일치 · 원본 sha256 불변(하위 폴더까지) ·
# 빌드 실패는 CAUGHT 아님). W05 는 이 트리에서 앵커가 두 곳(laneAEntrySetup 눌림 갈래 안 · 회복 갈래)이라 자리마다 W05a · W05b 로 나눠 겸.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1d4_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1d4-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1d4-mut-"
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

RC, RP, SE, LA, LB, AC, SC = "run_cmd.go", "report.go", "session.go", "lanea.go", "laneb.go", "account.go", "score.go"
ORIGIN_OK = 'if err != nil || o.Host == "" || o.Scheme != "https" && o.Scheme != "http" {'
GUARD = "case mb.high.Cmp(mb.low) < 0:"
BASE, DROP, ZINV = "TestR1d4OpenRecordedRefusesUnusableBase", "TestR1d4MinuteInvalidDroppedParse", "TestR1d4ZeroVolumeInvertedBarIsDefect"
PIN = "TestR1d4PinSwapSitesReferenceNames"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny) — 손짓은 Manager 하네스의 것을 그대로 옮김(W05 만 자리마다 나눔).
M = [
    ("P1", "guard", RC, [(ORIGIN_OK, 'if err != nil || o.Scheme != "https" && o.Scheme != "http" {')], "기준 주소의 빈 호스트 검사를 뺌", [BASE], []),
    ("P2", "guard", RC, [(ORIGIN_OK, 'if err != nil || o.Host == "" {')], "기준 주소의 scheme 검사를 뺌", [BASE], []),
    ("Q8", "guard", RP, [("return n, err == nil && n > 0", "return n, err == nil && n >= 0")], "dropped=0 을 읽은 것으로 봄", [DROP], []),
    ("Q15", "guard", SE, [(GUARD, "case vol.Sign() > 0 && mb.high.Cmp(mb.low) < 0:")], "거래량 0 인 뒤집힌 봉은 결함으로 안 봄", [ZINV], []),
    ("W01", "swap", LA, [("[]int{laneAItem7MA5Days, laneAItem7MA20Days,", "[]int{laneAItem7MA5Days, laneAEntryMADays,")], "항목 7 일봉 창 목록의 20 ← 진입 20일선 선언", [PIN], []),
    ("W02", "swap", LA, [("last.close.Cmp(ma[laneAItem7MA20Days])", "last.close.Cmp(ma[laneATargetBreakMA20Days])")], "항목 7 「모두 위」 의 20일선 ← 목표 이탈 20일선 선언", [PIN], []),
    ("W04", "swap", LA, [("maClose(s, laneAEntryMADays)", "maClose(s, laneAItem7MA20Days)")], "진입 눌림 20일선 ← 항목 7 20일선 선언", [PIN], []),
    ("W05a", "swap", LA, [("if up, err := cross(s, laneAEntryMADays, true); err == nil && up {", "if up, err := cross(s, laneATargetBreakMA20Days, true); err == nil && up {")],
     "눌림 갈래 안 회복 돌파 20일선 ← 목표 이탈 선언(W05 의 첫 자리)", [PIN], []),
    ("W05b", "swap", LA, [("\n\tup, err := cross(s, laneAEntryMADays, true)\n", "\n\tup, err := cross(s, laneATargetBreakMA20Days, true)\n")],
     "회복 갈래 돌파 20일선 ← 목표 이탈 선언(W05 의 둘째 자리 — fdbd1f2e4 의 유일한 자리)", [PIN], []),
    ("W13", "swap", LA, [("if len(s) < priorHighBars+1 {", "if len(s) < laneAChaseMADays+1 {")], "직전 고점 봉 수 가드 ← 추격 60일선 선언", [PIN], []),
    ("W14", "swap", LA, [("laneAItem7MA60Days, laneAItem7MA120Days} {", "laneAChaseMADays, laneAItem7MA120Days} {")], "항목 7 일봉 창 목록의 60 ← 추격 선언", [PIN], []),
    ("W15", "swap", LA, [("return laneAItemPointsMax, inverse, h52, nil", "return laneBReentryBottomRecentWeeks, inverse, h52, nil")], "항목 7 「모두 위」 점수 ← 주봉 바닥 최근 주 선언", [PIN], []),
    ("W16", "swap", LA, [("*it > laneAItemPointsMax {", "*it > newBuysPerDay {")], "항목 점수 상한 검사 ← 하루 새 매수 수 선언", [PIN], []),
    ("W19", "swap", LB, [("if newCount == newBuysPerDay {", "if newCount == reentryWaitDays {")], "레인 B 하루 새 매수 수 ← 재진입 대기 선언", [PIN], []),
    ("W20", "swap", SC, [("at(roe, scoreROEHigh):\n\t\treturn laneAItemPointsMax\n", "at(roe, scoreROEHigh):\n\t\treturn newBuysPerDay\n")], "scoreProfitability 윗 칸 ← 하루 새 매수 수 선언", [PIN], []),
    ("W21", "swap", LB, [("p.Legs < maxLegs &&", "p.Legs < maxAveraging &&")], "다음 레그 판정 ← 물타기 차수 선언", [PIN], []),
    ("W23", "swap", AC, [("tranche > maxAveraging:", "tranche > maxLegs:")], "매수 필드 검사 물타기 상한 ← 레그 선언", [PIN], []),
    ("W24", "swap", LB, [("p.Tranches >= maxAveraging:", "p.Tranches >= maxLegs:")], "물타기 소진 판정 ← 레그 선언", [PIN], []),
    ("W30", "swap", RP, [("[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks} {", "[]int{reportSignalReturnsFirstWeeks, laneAPass} {")], "사후 수익 둘째 주 수 ← 통과 점수 선언", [PIN], []),
    ("W31", "swap", RP, [("[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks} {", "[]int{prelimWeeks, reportSignalReturnsSecondWeeks} {")], "사후 수익 첫째 주 수 ← 예비 판정 주 수 선언", [PIN], []),
    ("W37", "swap", LA, [("inverse = ma[laneAItem7MA5Days]", "inverse = ma[finPeerMin]")], "역배열 5일선 ← 업종 최소 수 선언", [PIN], []),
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
        ok = v == "CAUGHT" and all(n in d for n in need) and not any(n in d for n in deny) and not any(x.startswith("PANIC") for x in d)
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
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())), "· need/deny · panic 어긋남", bad)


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
