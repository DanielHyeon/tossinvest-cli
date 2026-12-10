#!/usr/bin/env python3
# a233 V5 자기 변이 하네스 — 공용 틀(W2c 하네스 ../w2c_mutation/mutate.py)을 그대로 씀(W3c-A8 하네스 ../w3ca8_mutation/mutate.py 와 같은 감쌈):
# 사본 tools/a233-v5-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — 공용 틀에 들어 있음, 올리지 않음).
# 대상: account.go buyFill 의 레그 → ladder_base 가산(D10 85 V3 결정 1) · laneb.go laneBSignals 의 ATR 0 결측 갈래(V3 결정 3) ·
# stopAt · 논리 손절이 ladder_exhausted 를 안 읽음(V3 결정 2 — 생산 변경 없음, 시험이 지키는지만 잼).
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry] | --show <시험 정규식> <변이 id ...>
# 실호출 0: 시험은 코드로 만든 입력만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "v5"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v5-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v5-mut-"

AC, LB = "account.go", "laneb.go"
BLOCK = "\t\tif p.LadderBase != \"\" {\n\t\t\tp.LadderBase = fmtQty(m, add(mustRat(p.LadderBase), qty))\n\t\t}\n"
ADD = "add(mustRat(p.LadderBase), qty)"
AVG = "\t\tp.Tranches = o.AveragingTranche\n"
TRANCHE = "\tif o.Tranche > 0 {\n\t\tp.Tranche = o.Tranche\n\t}\n"
ZERO = "if atr, ok := atr14(s); !ok || atr.Sign() <= 0 {"
ZEV = "\t\t\tif a.ID == AccountB {\n\t\t\t\tlog.event(a, m, p.Symbol, EventAveragingBlocked, ReasonATRUnavailable, \"\")\n\t\t\t}\n"
STOP = "\tp := a.Positions[i]\n\tstop := mustRat(p.StopPrice)\n"
LOGIC = "if cand.LogicStop != nil && *cand.LogicStop != \"\" {\n\t\t\tmergeSell"

M = [
    # --- ① 레그 체결 → ladder_base ---
    ("L01", AC, [(BLOCK, "\t\tlb := ratio(\"0\")\n\t\tif p.LadderBase != \"\" {\n\t\t\tlb = mustRat(p.LadderBase)\n\t\t}\n\t\tp.LadderBase = fmtQty(m, add(lb, qty))\n")],
     "가드 LadderBase != \"\" 삭제(사다리 전에도 더함 — 빈 값은 0 으로)"),
    ("L02", AC, [(BLOCK, ""), (AVG, AVG + BLOCK)], "레그가 아니라 물타기 체결에 더함"),
    ("L03", AC, [(BLOCK, ""), (TRANCHE, BLOCK.replace("\t\t", "\t", 1).replace("\n\t\t\t", "\n\t\t").replace("\n\t\t}", "\n\t}") + TRANCHE)], "모든 매수(레그 · 물타기 · 차수)에 더함"),
    ("L04", AC, [(BLOCK, "")], "더하지 않음(편집 전 동작)"),
    ("L05", AC, [(ADD, "add(mustRat(p.LadderBase), floorTo(quo(mustRat(o.Budget), px), qtyUnit[m]))")], "체결 수량 대신 주문 수량(예산 ÷ 체결가 내림)을 더함"),
    ("L06", AC, [(ADD, "add(mustRat(p.LadderBase), newQty)")], "체결 수량 대신 체결 뒤 보유 전량을 더함"),
    ("L07", AC, [(BLOCK, BLOCK.replace("\t\t}\n", "\t\t\tp.StepAccumQty = \"0\"\n\t\t}\n"))], "레그 체결이 누적분을 0 으로 지움"),
    ("L08", AC, [(BLOCK, BLOCK.replace("\t\t}\n", "\t\t\tp.SellSteps--\n\t\t}\n"))], "레그 체결이 단계 번호를 하나 되돌림"),
    ("L09", AC, [(BLOCK, BLOCK.replace("\t\t}\n", "\t\t\tif p.SellSteps < laneBSteps {\n\t\t\t\tp.SellSteps++\n\t\t\t}\n\t\t}\n"))], "레그 체결이 단계 번호를 하나 올림"),
    # --- ② ATR 정확히 0 → 물타기 판정 건너뜀 ---
    ("A01", LB, [(ZERO, "if atr, ok := atr14(s); !ok {")], "ATR 0 조건 삭제(편집 전 — 하한으로 채움)"),
    ("A02", LB, [(ZEV, ZEV + "\t\t\tif ok {\n\t\t\t\tcontinue\n\t\t\t}\n")], "ATR 0 이면 레그 판정까지 건너뜀(continue)"),
    ("A03", LB, [(ZEV, ZEV.replace("a.ID == AccountB", "a.ID != AccountA"))], "B-noavg 에도 atr_unavailable 기록"),
    ("A04", LB, [(ZERO, "if atr, ok := atr14(s); !ok || atr.Cmp(mul(atrFloorRatio, closeD)) <= 0 {")], "0 < ATR ≤ 하한 까지 결측으로"),
    ("A05", LB, [(ZERO, "if atr, ok := atr14(s); !ok || atr.Sign() < 0 {")], "<= 0 → < 0 (0 을 놓침 — 음수는 atr14 가 안 만듦)"),
    # --- ③ ladder_exhausted 가 다른 사유 매도를 막지 않음(생산 변경 없음) ---
    ("S01", AC, [(STOP, "\tp := a.Positions[i]\n\tif p.LadderExhausted {\n\t\treturn Trade{}, false, nil\n\t}\n\tstop := mustRat(p.StopPrice)\n")], "stopAt 이 ladder_exhausted 면 손절 안 함"),
    ("S02", LB, [(LOGIC, LOGIC.replace("!= \"\" {", "!= \"\" && !p.LadderExhausted {"))], "논리 손절이 ladder_exhausted 면 정리 주문 안 냄"),
    # --- 자기 리뷰(adversarial #1 · #5) 뒤 더함 — 둘째 판에서만 돎 ---
    ("O01", LB, [("\t\t\t\tLeg: p.Legs + 1, SignalDate: c.in.Date})\n",
                  "\t\t\t\tLeg: p.Legs + 1, SignalDate: c.in.Date})\n\t\t\tif i, ok := a.position(m, p.Symbol); ok && a.Positions[i].LadderBase != \"\" {\n"
                  "\t\t\t\ta.Positions[i].LadderBase = fmtQty(m, add(mustRat(a.Positions[i].LadderBase), ratio(\"1\")))\n\t\t\t}\n")],
     "레그 주문 생성 때 ladder_base 에 더함(체결 전)"),
    ("G01", LB, [("; trig.Cmp(mustRat(p.LastBuyPrice)) >= 0 {", "; false && trig.Cmp(mustRat(p.LastBuyPrice)) >= 0 {")],
     "발동가 ≥ 직전 매수가 가드 삭제(V5 가 ATR 0 행을 옮긴 뒤에도 가드가 잡히는지)"),
]

ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

# --show <시험 정규식> <변이 id ...>: 변이마다 그 변이만 넣은 사본에서 정규식에 맞는 시험을 -v 로 돌려 실패 단언 줄을 찍고,
# 끝에 무변이 사본에서 같은 시험의 PASS 줄을 찍음(「변이 코드에서 실패 · 원본에서 통과」 — 변이가 앉은 줄에 시험이 닿음의 증거).
if "--show" in rest:
    import re, shutil, subprocess
    pat, ids = rest[rest.index("--show") + 1], rest[rest.index("--show") + 2:]
    start = ns["digest"]()

    def go(label):
        r = subprocess.run(ns["MEMCAP"] + ["rtk", "proxy", "go", "test", "-count=1", "-v", "-run", pat, "."], cwd=ns["MUT"], capture_output=True, text=True, timeout=900)
        lines = [l for l in (r.stdout + r.stderr).splitlines() if re.match(r"^(\s*--- (FAIL|PASS)|\s+\w+_test\.go:\d+:|panic:|ok|FAIL)", l)]
        print(f"### {label} rc={r.returncode}")
        for l in lines[:12]:
            print(l[:260])
        if len(lines) > 12:
            print(f"… (줄 {len(lines)} 중 12 만)")

    try:
        for mid in ids:
            m = next(x for x in M if x[0] == mid)
            ns["fresh"]()
            bad = ns["apply"](m)
            if bad:
                sys.exit("NOT_APPLIED " + bad)
            go(f"{mid} 변이 코드 — {m[3]}")
        ns["fresh"]()
        go("원본(무변이) 코드")
    finally:
        shutil.rmtree(ns["MUT"], ignore_errors=True)
    if ns["digest"]() != start:
        sys.exit("source package changed during --show")
    sys.exit(0)

ns["main"]()
