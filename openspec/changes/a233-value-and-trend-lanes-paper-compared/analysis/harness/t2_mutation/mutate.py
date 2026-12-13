#!/usr/bin/env python3
# a233 T2(시험 전용 로트 — V4b 시험 공백 w1~w5 닫기, tasks 3.34) 구현자 변이. Manager 변이 w1~w8 은 그 하네스(v4b_mgr_mutation)를 그대로 돌리고,
# 여기는 그것과 다른 꼴 다섯:
#   x01 정정 회차인 날 넘어온 주문을 걷을 때도 지움 기록을 남김 · x02 carried_over 의 signal_date 를 체결 날짜로 ·
#   x03 레인 B 만 재판정을 정정 확인 뒤로 미룸(w4 는 정정 확인 바로 앞 — 다른 꼴) · x04 되살린 사유 매도의 신호일을 오늘로 바꿈 ·
#   x05 닫힌 종목이어도 정정 주문은 지우지 않고 넘김(w2 는 기록만 — 이것은 주문까지 넘어감).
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
ns = {"__name__": "t2_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-t2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-t2-mut-"
NOTREDUCE = "\t\tif !reduceDay {\n"
CARRYDET = 'fmt.Sprintf("signal_date=%s qty=%s", o.SignalDate, o.Qty))'
CALLB = "\ta.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 A 와 같은 도우미)\n"
CHECK = "\ta.regimeCapCheck(c, b, sells, log)\n"
RESTORE = "\t\t\tsells[o.Symbol] = o.Swallowed\n"
CLOSED = "\t\tif _, h := a.position(m, sym); !h {\n\t\t\tdelete(sells, sym)"
M = [
    # 첫 판 `if true {` 는 reduceDay 미사용으로 BUILD-FAIL — `true || !reduceDay` 로 바꿔 다시 잼
    ("x01", "regime_cap.go", [(NOTREDUCE, "\t\tif true || !reduceDay {\n")], "정정 회차인 날에도 넘어온 정정 주문을 걷을 때 canceled_not_aggravated 를 남김"),
    ("x02", "account_day.go", [(CARRYDET, CARRYDET.replace("o.SignalDate", "c.in.Date"))], "carried_over 의 signal_date 를 체결 단계 날짜로 적음"),
    ("x03", "laneb.go", [(CALLB, ""), (CHECK, CHECK + "\ta.rejudgeCarried(c, sells, log)\n")], "레인 B 만 재판정을 정정 확인(regimeCapCheck) 뒤로 미룸"),
    ("x04", "regime_cap.go", [(RESTORE, "\t\t\tr := *o.Swallowed\n\t\t\tr.SignalDate = c.in.Date\n\t\t\tsells[o.Symbol] = &r\n")], "되살린 사유 매도의 신호일을 오늘 날짜로 바꿈"),
    ("x05", "account_day.go", [(CLOSED, "\t\tif _, h := a.position(m, sym); !h && sells[sym].Reason != EventRegimeReduce {\n\t\t\tdelete(sells, sym)")],
     "닫힌 종목의 정정 주문을 지우지 않고 넘김(주문 · carried_over 둘 다 남음)"),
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
