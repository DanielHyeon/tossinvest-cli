#!/usr/bin/env python3
# a233 V4(국면 악화 회차 정정 매도 · 알림 둘, 로트 b07c654d4) Manager 독립 변이 — 구현자 목록(O · S · W · B · C · Q · R · L · A · U 36개)과 다른 축 일곱.
#   v1 평가액을 전일 종가가 아니라 매입가로 · v2 악화일에도 알림 · v4 더 판 몫을 체결 수량이 아니라 주문 수량으로 · v5 필요 수량에서 사유 매도분을 뺌 ·
#   v7 알림을 한 계좌만 뺌 · v8 연속 세기가 시장 사이로 샘 · v9 알림 줄이 첫 날짜만.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "v4_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v4mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v4mgr-mut-"
VAL = "val: mul(mustRat(p.Qty), px)"
RET = "fmtMoney(m, reduce)))\n\t\treturn\n"
EXTRA = "extra := sub(mustRat(t.Qty), mustATR(o.ReduceNeed))"
NEED = "sells[it.p.Symbol].ReduceNeed = add(already, raw).RatString()"
ALERT = "\tif b.exposure.Cmp(mul(add(capRatio, capExcessAlert), b.equity)) > 0 {\n"
TRY = "\ttype try struct{ day, code string }\n"
RUN = "\t\tvar run, last []try\n"
JOIN = 'rows = append(rows, id+" "+string(m)+" "+strings.Join(items, " · "))'
M = [
    ("v1", "lanea.go", [(VAL, "val: mul(mustRat(p.Qty), mustRat(p.AvgPrice))")], "큰 종목 순서를 전일 종가 평가액이 아니라 매입액(평단 × 수량)으로"),
    ("v2", "regime_cap.go", [(RET, "fmtMoney(m, reduce)))\n")], "악화 회차에도 10%p 초과 알림을 같이 냄(사람: 악화일은 정정 매도가 맡음)"),
    ("v4", "regime_cap.go", [(EXTRA, EXTRA.replace("t.Qty", "o.Qty"))], "더 판 몫을 체결 수량이 아니라 주문 수량으로 셈"),
    ("v5", "lanea.go", [(NEED, NEED.replace("add(already, raw)", "raw"))], "올림 전 필요 수량에서 이미 잡힌 사유 매도분을 뺌(더 판 몫이 부풀음)"),
    ("v7", "regime_cap.go", [(ALERT, ALERT.replace(" > 0 {", " > 0 && a.ID != AccountBNoAvg {"))], "10%p 초과 알림을 B-noavg 계좌만 안 냄"),
    ("v8", "report_v4.go", [(TRY, TRY + "\tvar run []try\n"), (RUN, "\t\tvar last []try\n")], "판정 불가 연속 세기가 시장 사이로 샘(KR 끝의 줄이 US 로 이어짐)"),
    ("v9", "report_v4.go", [(JOIN, JOIN.replace("strings.Join(items,", "strings.Join(items[:1],"))], "10%p 초과 알림 줄이 계좌 · 시장마다 첫 날짜만 적음"),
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
