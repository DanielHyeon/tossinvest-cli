#!/usr/bin/env python3
# a233 V5 보강(로트 b5ff0ff74) Manager 독립 변이 — 앞 판(../v5_mgr_mutation) 다섯(m1~m4 · m6)을 그대로 다시 돌리고, 보강 diff(420e63b34..b5ff0ff74)에서 구현자 목록(C01~C07 · U01~U06 · V01 · V02 · K01~K03)과 다른 축 여섯(n1~n6)을 더함.
# n1 은 사람이 이름 댄 「ATR 결측으로 레그를 만들어 보는 변이」 의 Manager 판(구현자 C01 은 continue 삭제 — 여기는 한 계좌에만 레그가 서게 함).
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "v5b_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v5bmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v5bmgr-mut-"
GUARD = '\t\tif p.LadderBase != "" {\n\t\t\tp.LadderBase = fmtQty(m, add(mustRat(p.LadderBase), qty))\n'
ATRC = "\t\tif atr, ok := atr14(s); !ok || atr.Sign() <= 0 {\n"
SKIP = "\t\t\t\tlog.event(a, m, p.Symbol, EventLegBlocked, ReasonATRUnavailable, \"\")\n\t\t\t}\n\t\t\tcontinue\n"
LEGEV = "log.event(a, m, p.Symbol, EventLegBlocked, ReasonATRUnavailable, \"\")"
LATE = "\t\t\tlate := quo(mul(qty, big.NewRat(int64(p.SellSteps), 1)), big.NewRat(int64(laneBSteps), 1))\n"
CARRY = "\t\t\tp.UnsoldFromLateLegs, lateUnsold = total.RatString(), late.RatString()\n"
STEPS = "\t\tsteps := p.SellSteps //"
M = [
    ("m1", "account.go", [(GUARD, GUARD.replace('p.LadderBase != "" {', 'p.LadderBase != "" && o.Leg == 2 {'))], "레그 2 만 더하고 레그 3 은 뺌"),
    ("m2", "account.go", [(GUARD, GUARD.replace("add(mustRat(p.LadderBase), qty)", "sub(mustRat(p.LadderBase), qty)"))], "더하지 않고 뺌"),
    ("m3", "account.go", [(GUARD, GUARD.replace("add(mustRat(p.LadderBase), qty)", "add(mustRat(p.LadderBase), oldQty)"))], "체결 수량이 아니라 체결 전 보유를 더함"),
    ("m4", "account.go", [(GUARD, GUARD.replace('p.LadderBase != "" {', 'p.LadderBase != "" && p.SellSteps < laneBSteps {'))], "7단계를 마친 포지션에는 더하지 않음(사람 결정에 그런 예외 없음)"),
    ("m6", "laneb.go", [(ATRC, ATRC.replace("atr.Sign() <= 0 {", "atr.Sign() <= 0 && a.ID == AccountB {"))], "ATR 0 결측 갈래를 계좌 B 에만(B-noavg 는 옛 하한 길)"),
    ("n1", "laneb.go", [(SKIP, SKIP.replace("\t\t\tcontinue\n", "\t\t\tif a.ID == AccountB {\n\t\t\t\tcontinue\n\t\t\t}\n"))], "결측인데 B-noavg 계좌에는 레그 주문이 섬(기록은 남김)"),
    ("n2", "account.go", [(LATE, LATE.replace("int64(p.SellSteps)", "int64(laneBSteps-p.SellSteps)"))], "늦은 레그 잔여를 지난 단계가 아니라 남은 단계로 셈"),
    ("n3", "account.go", [(CARRY, CARRY.replace("total.RatString(), late.RatString()", "total.RatString(), total.RatString()"))], "체결 기록에 이번 체결분이 아니라 누계를 실음"),
    ("n4", "account.go", [(STEPS, "\t\tsteps := p.Tranches //")], "물타기 체결에 단계 번호 대신 물타기 차수를 적음"),
    ("n5", "laneb.go", [(LEGEV, LEGEV.replace("ReasonATRUnavailable", "ReasonAvgTriggerNotBelow"))], "레그 건너뜀 사유를 atr_unavailable 이 아닌 것으로"),
    ("n6", "account.go", [(LATE, LATE.replace("int64(p.SellSteps)", "int64(min(p.SellSteps, laneBSteps-1))"))], "7단계를 마친 뒤의 레그는 전량이 아니라 6/7 만 잔여로"),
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
