#!/usr/bin/env python3
# a233 V5 Manager 독립 변이 — 생산 diff(account.go · laneb.go, cc205be36..420e63b34)를 읽어 구현자 목록(L01~L09 · A01~A05 · S01 · S02 · O01)과 다른 축을 고름.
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
ns = {"__name__": "v5_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v5mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v5mgr-mut-"
GUARD = '\t\tif p.LadderBase != "" {\n\t\t\tp.LadderBase = fmtQty(m, add(mustRat(p.LadderBase), qty))\n'
ATRC = "\t\tif atr, ok := atr14(s); !ok || atr.Sign() <= 0 {\n"
M = [
    ("m1", "account.go", [(GUARD, GUARD.replace('p.LadderBase != "" {', 'p.LadderBase != "" && o.Leg == 2 {'))], "레그 2 만 더하고 레그 3 은 뺌"),
    ("m2", "account.go", [(GUARD, GUARD.replace("add(mustRat(p.LadderBase), qty)", "sub(mustRat(p.LadderBase), qty)"))], "더하지 않고 뺌"),
    ("m3", "account.go", [(GUARD, GUARD.replace("add(mustRat(p.LadderBase), qty)", "add(mustRat(p.LadderBase), oldQty)"))], "체결 수량이 아니라 체결 전 보유를 더함"),
    ("m4", "account.go", [(GUARD, GUARD.replace('p.LadderBase != "" {', 'p.LadderBase != "" && p.SellSteps < laneBSteps {'))], "7단계를 마친 포지션에는 더하지 않음(사람 결정에 그런 예외 없음)"),
    ("m6", "laneb.go", [(ATRC, ATRC.replace("atr.Sign() <= 0 {", "atr.Sign() <= 0 && a.ID == AccountB {"))], "ATR 0 결측 갈래를 계좌 B 에만(B-noavg 는 옛 하한 길)"),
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
