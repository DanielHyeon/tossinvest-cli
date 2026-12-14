#!/usr/bin/env python3
# a233 로트 C(D10 121 · 122) Manager 변이 — 병합 트리에서 돌림.
#   E  착수 전 측정: R1 1부가 뽑은 열 자리의 선언(indexGapBlockAt · indexGapHalveAt · stockGapHalveAt · halfQtyDivisor · ladderStepATRMult ·
#      valCoefEPS · valCoefBPS · valCoefDPS · valCoefScale · maxLegs)을 R1 구현자 변이(r1_mutation/mutate.py V10 ~ V12 · V15 · V17 ~ V20 · V23 · V28)의
#      **반대 방향**으로 한 칸. 선언 값을 바꾸므로 거울 표류 시험 셋(TestRulesFileMatchesCode · TestRulesStampMatchesMirrorFile ·
#      TestReportGoldenAndDeterministic)은 늘 죽음 — 판정은 「그 셋 밖의 시험이 죽였는가」 로 읽음(잡은 시험 이름이 전부 찍힘).
# 틀은 r1m2b_mgr_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(하위 폴더까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1c_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1c-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1c-mgr-mut-"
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


def apply(m):
    mid, f, pairs, _ = m
    p = os.path.join(ns["MUT"], f)
    s = open(p, encoding="utf-8").read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1 or old == new:
            return f"{mid} matches {n} places in {f} (want 1): {old[:60]!r}"
        s = s.replace(old, new)
    open(p, "w", encoding="utf-8").write(s)
    return None


ns["apply"] = apply

AC, AD, VA, LB = "account.go", "account_day.go", "valuation.go", "laneb.go"
M = [
    ("E01", AD, [('indexGapBlockAt = ratio("-0.04")', 'indexGapBlockAt = ratio("-0.039")')], "지수 갭 막음 -0.04 → -0.039(V10 의 반대)"),
    ("E02", AD, [('indexGapHalveAt = ratio("-0.03")', 'indexGapHalveAt = ratio("-0.029")')], "지수 갭 절반 -0.03 → -0.029(V11 의 반대)"),
    ("E03", AD, [('stockGapHalveAt = ratio("-0.02")', 'stockGapHalveAt = ratio("-0.019")')], "종목 갭 절반 -0.02 → -0.019(V12 의 반대)"),
    ("E04", AC, [('halfQtyDivisor = ratio("2")', 'halfQtyDivisor = ratio("1")')], "절반 수량 나눗수 2 → 1(V15 의 반대)"),
    ("E05", AC, [('ladderStepATRMult = ratio("1")', 'ladderStepATRMult = ratio("0.5")')], "사다리 단계 ATR 배수 1 → 0.5(V28 의 반대)"),
    ("E06", VA, [("valCoefEPS   = big.NewRat(11, 2)", "valCoefEPS   = big.NewRat(5, 1)")], "정밀식 EPS 계수 5.5 → 5(V17 의 반대)"),
    ("E07", VA, [("valCoefBPS   = big.NewRat(9, 20)", "valCoefBPS   = big.NewRat(8, 20)")], "정밀식 BPS 계수 0.45 → 0.4(V18 의 반대)"),
    ("E08", VA, [("valCoefDPS   = big.NewRat(4, 1)", "valCoefDPS   = big.NewRat(3, 1)")], "정밀식 DPS 계수 4 → 3(V19 의 반대)"),
    ("E09", VA, [("valCoefScale = big.NewRat(9, 10)", "valCoefScale = big.NewRat(10, 10)")], "정밀식 배율 0.9 → 1.0(V20 의 반대)"),
    ("E10", LB, [("maxLegs         = 3", "maxLegs         = 2")], "분할 매수 차수 3 → 2(V23 의 반대)"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            n = s.count(old)
            if n != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, n, repr(old[:70]))
            s = s.replace(old, new)
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
