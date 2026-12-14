#!/usr/bin/env python3
# a233 R1m2-B2(시험 전용 로트 — 로트 B 여섯 자리의 아래쪽 경계, 사람 회신 2026-12-15 「a233 회신 — 로트 B: 아래 방향 생존 여섯은 닫고 push」 2번) 구현자 변이.
# 쓰는 「자리」 에서 창 · 주 수를 ±1(선언은 그대로 — 거울 시험이 아니라 행동 시험만 잡을 수 있게). 열둘 = 자리 여섯 × (−1, +1).
# 틀은 r1m2b_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음 · 잡은 시험 이름 전부 출력.
# 더한 것: 변이마다 「새 파일의 그 자리 줄이 잡은 목록에 있어야(need)」 · 「옆 자리 줄은 없어야(deny)」 를 판정해 OK / BAD 로 찍음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1m2b2_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m2b2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m2b2-mut-"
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

LA, RP = "lanea.go", "report.go"
WB, SR = "TestR1m2b2WindowBoundary/", "TestR1m2b2SignalReturnsMonotonic/"
PB, RC, CH, EX = WB + "entry_ma20_pullback", WB + "entry_ma20_recovery", WB + "chase_ma60", WB + "ma60_exit_break"
W4, W8 = SR + "4w", SR + "8w"
E1, E2 = "ma20, err := maClose(s, laneAEntryMADays)", "up, err := cross(s, laneAEntryMADays, true)"
C60, X60 = "ma60, err := maClose(s, laneAChaseMADays)", "down60, err60 := cross(s, laneAMA60ExitMADays, false)"
WK = "[]int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks}"

# (id, 파일, [(옛, 새)], 설명, need(잡은 목록에 있어야), deny(없어야))
M = [
    ("D1", LA, [(E1, E1.replace("laneAEntryMADays", "laneAEntryMADays-1"))], "진입 20일선 눌림 자리 −1", [PB], [RC]),
    ("D2", LA, [(E1, E1.replace("laneAEntryMADays", "laneAEntryMADays+1"))], "진입 20일선 눌림 자리 +1", [PB], [RC]),
    ("D3", LA, [(E2, E2.replace("laneAEntryMADays", "laneAEntryMADays-1"))], "진입 20일선 회복 돌파 자리 −1", [RC], [PB]),
    ("D4", LA, [(E2, E2.replace("laneAEntryMADays", "laneAEntryMADays+1"))], "진입 20일선 회복 돌파 자리 +1", [RC], [PB]),
    ("D5", LA, [(C60, C60.replace("laneAChaseMADays", "laneAChaseMADays-1"))], "추격 60일선 −1", [CH], []),
    ("D6", LA, [(C60, C60.replace("laneAChaseMADays", "laneAChaseMADays+1"))], "추격 60일선 +1", [CH], []),
    ("D7", LA, [(X60, X60.replace("laneAMA60ExitMADays", "laneAMA60ExitMADays-1"))], "60일선 이탈 매도 −1", [EX], []),
    ("D8", LA, [(X60, X60.replace("laneAMA60ExitMADays", "laneAMA60ExitMADays+1"))], "60일선 이탈 매도 +1", [EX], []),
    ("D9", RP, [(WK, WK.replace("FirstWeeks,", "FirstWeeks - 1,"))], "사후 수익률 첫 시점 4주 −1", [W4], [W8]),
    ("D10", RP, [(WK, WK.replace("FirstWeeks,", "FirstWeeks + 1,"))], "사후 수익률 첫 시점 4주 +1", [W4], [W8]),
    ("D11", RP, [(WK, WK.replace("SecondWeeks}", "SecondWeeks - 1}"))], "사후 수익률 둘째 시점 8주 −1", [W8], [W4]),
    ("D12", RP, [(WK, WK.replace("SecondWeeks}", "SecondWeeks + 1}"))], "사후 수익률 둘째 시점 8주 +1", [W8], [W4]),
]
ns["M"] = M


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
    for mid, f, pairs, desc, need, deny in M:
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
        print(f"{mid} {v} {'OK' if ok else 'BAD'} | {desc} | {f} | need {need} deny {deny} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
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

if DRY:
    bad = 0
    for mid, f, reps, *_ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            n = s.count(old)
            if n != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, n, repr(old[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
