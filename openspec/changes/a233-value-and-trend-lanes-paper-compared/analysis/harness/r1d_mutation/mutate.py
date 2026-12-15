#!/usr/bin/env python3
# a233 로트 D(사람 회신 2026-12-15 「a233 회신 — 로트 D 승인, 1번은 가, 2번은 가」) 구현자 변이.
# 틀은 r1c2_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음 · 잡은 시험 이름 전부 출력 ·
# 변이마다 need(잡은 목록에 있어야) / deny(없어야) 판정 OK / BAD.
# 묶음(브리프 「변이」 최소 목록):
#   gap  — ① 지연 개장: 함수 넷의 가드 제거 · >= → > · 사유를 옛 것으로 · KRIndexGap 가드가 빈 값 ok · 리포트 줄이 다른 사유를 셈 · 리포트 줄 삭제 · 사유 글자 값.
#   dup  — ② 신규 매수 중복: 검사 제거 · 키에서 시장/계좌/방향/신규를 하나씩 뺌 · 둘 이상 → 셋 이상 · 문구에서 종목을 뺌.
#   kind — ③ 눌림 · 회복 겹침: 판정 순서를 눌림 먼저로 · 겹친 날 표시 늘 참/늘 거짓 · 눌림만 맞는 날도 회복 · 리포트 건수가 다른 것을 셈 ·
#          리포트 줄 삭제 · 거울 키 값 바꿈/삭제 · 새 오류 길(눌림인데 돌파를 못 재면 오류).
# 첫 판(2026-12-15)에서 K2 · K10 이 「both 를 안 씀」 빌드 실패(BUILD-FAIL — CAUGHT 로 안 셈)라 변이 꼴을 both || true · both && false 로 고쳐 그 둘만 다시 돎.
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
ns = {"__name__": "r1d_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1d-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1d-mut-"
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

MI, AC, LA, RP, RD = "minute.go", "account.go", "lanea.go", "report.go", "rules_dump.go"
# ① 가드 넷(함수마다 뒤 줄까지 묶어 앵커를 한 곳으로)
G_EP = "if s.openDelayed() {\n\t\treturn Outcome{Status: StatusHeld, Reason: ReasonOpenDelayed"
G_SO = "if s.openDelayed() {\n\t\treturn Outcome{Status: StatusUnavailable, Reason: ReasonOpenDelayed}"
G_KR = "if s.openDelayed() {\n\t\t// 지연 개장일엔"
G_US = "if s.openDelayed() {\n\t\treturn GapResult{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil // 지연 개장일 — 「첫"
KR_RET = "return GapResult{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil\n\t}\n\tvar first, last minuteBar"
FN = "TestR1dOpenDelayedMinuteFunctions"
SWEEP = "TestR1dGapOKNeverEmpty"
E2E = "TestR1dDelayedOpenFillPhase"
RL1 = "TestR1dReportOpenDelayedLine"
# ② 중복
DUPCALL = "if err := checkNewBuyDup(l); err != nil {"
KEY = "k := key{id: a.ID, market: o.Market, symbol: o.Symbol}"
FILT = "if o.Side != SideBuy || !o.New {"
REJ = "TestR1dCheckRecordsRejectsDuplicateNewBuy"
ACC = "TestR1dCheckRecordsAcceptsNonDuplicates"
FP = "TestR1dFillPhaseRejectsDuplicateNewBuyState"
# ③ 겹침
BOTHRET = "return EntryRecovery, true, nil"
PULLRET = "return EntryPullback, false, nil\n\t}\n\tup, err := cross(s, laneAEntryMADays, true)"
SETFLAG = "sig.Entry, sig.EntryBoth = kind, both"
OVL = "TestR1dEntryKindOverlapIsRecovery"
REENTRY = "TestR1dOverlapReentry"
SIGREC = "TestR1dOverlapSignalRecord"
RL3 = "TestR1dReportOverlapLine"
NOERR = "TestR1dEntryKindNoNewError"
CROSS_IN = "if up, err := cross(s, laneAEntryMADays, true); err == nil && up {"  # 눌림 갈래 안 돌파(Manager 하네스 CROSS 와 같은 글자)
XBND = "TestR1d3EntryCrossDayBoundary"
XRE = "TestR1d3PullbackSurgeNoCrossNoReentry"
DRIFT = "TestRulesFileMatchesCode"  # 거울 표류 시험(rules_dump_test.go — 거울 파일 바이트 = rules-dump 출력)

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    # --- gap(①) ---
    ("G1", "gap", MI, [(G_EP, "if false {\n\t\treturn Outcome{Status: StatusHeld, Reason: ReasonOpenDelayed")], "EntryPrice 지연 개장 가드 제거", [FN, E2E], []),
    ("G2", "gap", MI, [(G_SO, "if false {\n\t\treturn Outcome{Status: StatusUnavailable, Reason: ReasonOpenDelayed}")], "SessionOpen 지연 개장 가드 제거", [FN], []),
    ("G3", "gap", MI, [(G_KR, "if false {\n\t\t// 지연 개장일엔")], "KRIndexGap 지연 개장 가드 제거(빈 값 ok 로 돌아감)", [FN, SWEEP, E2E], []),
    ("G4", "gap", MI, [(G_US, "if false {\n\t\treturn GapResult{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil // 지연 개장일 — 「첫")], "USProxyGap 지연 개장 가드 제거", [FN, SWEEP], []),
    ("G5", "gap", MI, [("return s.open >= s.entry", "return s.open > s.entry")], "openDelayed >= → >(개장 = 진입 시각이 지연 아님)", [FN, SWEEP], []),
    ("G6", "gap", MI, [(G_EP + ", Label: hhmm(s.entry)}", G_EP.replace("ReasonOpenDelayed", "ReasonEntryMinuteMissing") + ", Label: hhmm(s.entry)}")], "EntryPrice 사유를 옛 entry_minute_missing 으로", [FN, E2E], []),
    ("G7", "gap", MI, [(G_SO, G_SO.replace("ReasonOpenDelayed", "ReasonOpenMinuteMissing"))], "SessionOpen 사유를 옛 open_minute_missing 으로", [FN], []),
    ("G8", "gap", MI, [(KR_RET, KR_RET.replace("ReasonOpenDelayed", "ReasonGapIndexMinuteMissing"))], "KRIndexGap 사유를 gap_index_minute_missing 으로", [FN, SWEEP, E2E], []),
    ("G9", "gap", MI, [(G_US, G_US.replace("ReasonOpenDelayed", "ReasonGapProxyFirstLate"))], "USProxyGap 사유를 옛 gap_proxy_first_trade_late 로", [FN, SWEEP], []),
    ("G10", "gap", MI, [(KR_RET, "return GapResult{Status: StatusOK}, nil\n\t}\n\tvar first, last minuteBar")], "KRIndexGap 가드가 빈 값 ok 를 냄", [FN, SWEEP, E2E], []),
    ("G11", "gap", RP, [("if e.Kind == EventHeld && e.Reason == ReasonOpenDelayed {", "if e.Kind == EventHeld && e.Reason == ReasonEntryMinuteMissing {")], "리포트 개장 지연 줄이 entry_minute_missing 을 셈", [RL1], []),
    ("G12", "gap", RP, [('line("개장 지연(open_delayed): %s", perMarket(', '_ = fmt.Sprintf("개장 지연(open_delayed): %s", perMarket(')], "리포트 개장 지연 줄 삭제", [RL1], []),
    ("G13", "gap", MI, [('ReasonOpenDelayed = "open_delayed"', 'ReasonOpenDelayed = "open_late"')], "사유 글자 값 바꿈", [FN, E2E, RL1], []),
    # --- dup(②) ---
    ("D1", "dup", AC, [(DUPCALL, "if err := checkNewBuyDup(Ledger{}); err != nil {")], "중복 검사 제거(빈 원장만 봄)", [REJ, FP], []),
    ("D2", "dup", AC, [(KEY, "k := key{id: a.ID, symbol: o.Symbol}")], "키에서 시장을 뺌", [ACC], []),
    ("D3", "dup", AC, [(KEY, "k := key{market: o.Market, symbol: o.Symbol}")], "키에서 계좌를 뺌", [ACC], []),
    ("D4", "dup", AC, [(FILT, "if !o.New {")], "키에서 방향(매수)을 뺌", [ACC], []),
    ("D5", "dup", AC, [(FILT, "if o.Side != SideBuy {")], "키에서 신규를 뺌", [ACC], []),
    ("D6", "dup", AC, [("if n[k] > 1 {", "if n[k] > 2 {")], "둘 이상 → 셋 이상", [REJ, FP], []),
    ("D7", "dup", AC, [('"a233: account %s %s %s: %d new buy orders for one symbol — the ledger is damaged (rejected, none chosen)", k.id, k.market, k.symbol, n[k])',
                       '"a233: account %s %s: %d new buy orders for one symbol — the ledger is damaged (rejected, none chosen)", k.id, k.market, n[k])')], "문구에서 종목을 뺌", [REJ, FP], []),
    # --- kind(③) ---
    ("K1", "kind", LA, [(BOTHRET, "return EntryPullback, false, nil")], "판정 순서를 눌림 먼저로 되돌림(겹친 날 = 눌림)", [OVL, REENTRY, SIGREC], []),
    ("K2", "kind", LA, [(SETFLAG, "sig.Entry, sig.EntryBoth = kind, both || true")], "겹친 날 표시 늘 참", [SIGREC], []),
    ("K3", "kind", LA, [(BOTHRET, "return EntryRecovery, false, nil")], "겹친 날 표시 늘 거짓", [OVL, SIGREC], []),
    ("K4", "kind", LA, [(PULLRET, PULLRET.replace("return EntryPullback, false, nil", "return EntryRecovery, false, nil"))], "눌림만 맞는 날도 회복", [OVL, REENTRY, SIGREC, "TestLaneAPriceRules"], []),
    ("K5", "kind", RP, [("if s.Lane == \"A\" && s.EntryBoth {", "if s.Lane == \"A\" && s.Entry == EntryRecovery {")], "리포트 건수가 회복 신호 전부를 셈", [RL3], []),
    ("K6", "kind", RP, [('line("레인 A 진입 눌림 · 회복이 같은 날 겹친 신호(회복으로 기록함 — 손절 뒤 재진입 허용): %s", perMarket(',
                         '_ = fmt.Sprintf("레인 A 진입 눌림 · 회복이 같은 날 겹친 신호(회복으로 기록함 — 손절 뒤 재진입 허용): %s", perMarket(')], "리포트 겹침 줄 삭제", [RL3], []),
    ("K7", "kind", RD, [('{"pullback_and_recovery_same_day", EntryRecovery},', '{"pullback_and_recovery_same_day", EntryPullback},')], "거울 키 값 바꿈", [DRIFT], []),
    ("K8", "kind", RD, [('{"pullback_and_recovery_same_day", EntryRecovery},', "")], "거울 키 삭제", [DRIFT], []),
    ("K9", "kind", LA, [("if up, err := cross(s, laneAEntryMADays, true); err == nil && up {", "if up, err := cross(s, laneAEntryMADays, true); err != nil || up {\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", false, err\n\t\t\t}")],
     "새 오류 길: 눌림인데 돌파를 못 재면 오류", [NOERR], []),
    ("K10", "kind", LA, [(SETFLAG, "sig.Entry, sig.EntryBoth = kind, both && false")], "신호 기록에 표지를 안 실음", [SIGREC], []),
    # r1d3(2026-12-15) — Manager 독립 변이(r1d_mgr_mutation)에서 살아남은 둘을 같은 글자로 옮김, 닫는 시험을 need 로.
    ("X2", "kind", LA, [(CROSS_IN, CROSS_IN.replace("laneAEntryMADays", "laneAEntryMADays-1"))], "눌림 갈래 안 돌파의 일수 −1(Manager X2)", [XBND], []),
    ("X5", "kind", LA, [(CROSS_IN, "if _, err := cross(s, laneAEntryMADays, true); err == nil {")], "겹침 판정에서 돌파 조건을 뺌(Manager X5)", [XBND, XRE], []),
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
