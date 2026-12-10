#!/usr/bin/env python3
# a233 V4b(정정 회차 = 상한이 실제로 내려간 회차 · 넘어온 정정 매도 재판정, 로트 1899c00f1) Manager 독립 변이 — 구현자 목록(P · R · C · H · K · L 36개)과 다른 축 여덟.
#   w1 정정 회차인 날에는 삼킨 사유 매도를 안 되살림 · w2 그날 손절로 닫힌 종목의 정정 주문에도 carried_over 를 남김 ·
#   (w2 는 첫 판에서 NOT_APPLIED — 앞 치환이 뒤 앵커를 한 번 더 만들어 순서를 바꿔 다시 잼)
#   w3/w4 재판정을 그날 사유 매도를 합친 뒤(상한 확인 바로 앞)로 미룸(레인 A / B) · w5 지움 기록의 원래 회차를 오늘 날짜로 ·
#   w6 리포트 줄이 신호 단계 기록만 읽음(넘어감 기록이 빠짐) · w7 삼킨 주문을 레인 A 에서만 실음 · w8 등급 악화일에도 정정(합집합 — 첫째 줄이 다시 팔림).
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
ns = {"__name__": "v4b_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v4bmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v4bmgr-mut-"
SWNIL = "\t\tif o.Swallowed != nil {\n"
CLOSED = "\tfor sym := range sells {\n\t\tif _, h := a.position(m, sym); !h {\n"
CARRYIF = "\t\tif o.Reason == EventRegimeReduce {\n\t\t\tlog.event(a, m, o.Symbol, EventCarriedOver,"
CALLA = "\ta.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 B 와 같은 도우미)\n"
CALLB = "\ta.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 A 와 같은 도우미)\n"
CHECK = "\ta.regimeCapCheck(c, b, sells, log)\n"
CANDET = 'fmt.Sprintf("signal_date=%s qty=%s%s", o.SignalDate, o.Qty, kept)'
RST = "\t\t\tfor _, l := range r.st[m] {\n"
SWAL = "\t\tswallowed := sells[it.p.Symbol] // 있으면 정정 주문이 삼키는 사유 매도(nil 이면 칸 없음)\n"
PRED = "\treturn !c.unjudged && c.prevRegime != \"\" && accountCap(a.ID, m, c.regime).Cmp(accountCap(a.ID, m, c.prevJudged())) < 0\n"
EARLY = ("\tfor _, o := range sortedSells(sells) {\n\t\tif o.Reason == EventRegimeReduce {\n"
         "\t\t\tlog.event(a, m, o.Symbol, EventCarriedOver, EventRegimeReduce, fmt.Sprintf(\"signal_date=%s qty=%s\", o.SignalDate, o.Qty))\n\t\t}\n\t}\n")
M = [
    ("w1", "regime_cap.go", [(SWNIL, "\t\tif o.Swallowed != nil && !reduceDay {\n")], "정정 회차인 날에는 삼킨 사유 매도를 안 되살림(그날 정정이 그 종목에 안 닿으면 사유 매도가 사라짐)"),
    ("w2", "account_day.go", [(CARRYIF, CARRYIF.replace("if o.Reason == EventRegimeReduce {", "if false {")), (CLOSED, EARLY + CLOSED)], "그날 손절 등으로 닫힌 종목의 정정 주문에도 carried_over 를 남김(넘어가지 않는 주문)"),
    ("w3", "lanea.go", [(CALLA, ""), (CHECK, "\ta.rejudgeCarried(c, sells, log)\n" + CHECK)], "레인 A: 재판정을 그날 사유 매도를 합친 뒤로 미룸(넘어온 정정 주문이 그날 사유 매도를 mergeSell 에서 이기고 함께 지워짐)"),
    ("w4", "laneb.go", [(CALLB, ""), (CHECK, "\ta.rejudgeCarried(c, sells, log)\n" + CHECK)], "레인 B: 재판정을 그날 사유 매도를 합친 뒤로 미룸"),
    ("w5", "regime_cap.go", [(CANDET, CANDET.replace("o.SignalDate", "c.in.Date"))], "지움 기록의 원래 회차(signal_date)를 오늘 날짜로 적음"),
    ("w6", "report_v4.go", [(RST, "\t\t\tfor _, l := range r.stages(m, stageSignals) {\n")], "리포트 줄이 신호 단계 기록만 읽음(체결 단계의 넘어감 기록이 빠짐)"),
    ("w7", "lanea.go", [(SWAL, SWAL + "\t\tif a.ID != AccountA {\n\t\t\tswallowed = nil\n\t\t}\n")], "삼킨 주문을 레인 A 에서만 실음(B · B-noavg 는 지울 때 사유 매도가 사라짐)"),
    ("w8", "regime_cap.go", [(PRED, PRED.replace("return !c.unjudged", "return c.worsened || !c.unjudged"))], "등급 악화일에도 정정(상한이 그대로인 첫째 줄이 다시 팔림)"),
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
