#!/usr/bin/env python3
# a233 R1m2-A(시험 전용 로트 — R1m 생존 셋 G1 · G2 · G7 을 닫음, D10 120) Manager 독립 변이. 구현자 변이(r1m2a_mutation/mutate.py — 창 경계를 한 곳씩 ±1 ·
# 「모두 위」 가 보는 일 이평 · 주 조건 · 월 조건 지움)와 겹치지 않는 축만 잼: 앞 창이 최저가 아니라 최고를 집음 · 최근 창을 앞 창 최저가 아니라 맨 앞 주 저가와 견줌 ·
# 길이 가드 · 두 창의 경계를 같이 옮김(5 + 1주 · 3 + 3주 — 한 경계만 고친 변이와 달리 두 창이 겹치거나 비지 않음) · 「모두 위」 의 일 조건이 20주선을 봄.
# 틀은 r1m_mgr_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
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
ns = {"__name__": "r1m2a_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m2a-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m2a-mgr-mut-"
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

LA, LB = "lanea.go", "laneb.go"
PRIOR = "for _, p := range w[len(w)-5 : len(w)-2] {"
RECENT = "for _, p := range w[len(w)-2:] {"
M = [
    ("H1", LB, [("if p.low.Cmp(low) < 0 {\n\t\t\tlow = p.low", "if p.low.Cmp(low) > 0 {\n\t\t\tlow = p.low")], "앞 창이 최저가 아니라 최고 저가를 기준으로 집음"),
    ("H2", LB, [("if p.low.Cmp(low) < 0 {\n\t\t\treturn false", "if p.low.Cmp(prior.low) < 0 {\n\t\t\treturn false")], "최근 창을 앞 4주 최저가 아니라 맨 앞 주 저가와 견줌"),
    ("H3", LB, [("if len(w) < laneBReentryBottomWeeks {", "if len(w) <= laneBReentryBottomWeeks {")], "주봉이 꼭 6개일 때도 바닥 확인을 거절"),
    ("H4", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-1] {"), (RECENT, "for _, p := range w[len(w)-1:] {")], "두 창의 경계를 같이 한 주 뒤로(앞 5주 + 최근 1주)"),
    ("H5", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-3] {"), (RECENT, "for _, p := range w[len(w)-3:] {")], "두 창의 경계를 같이 한 주 앞으로(앞 3주 + 최근 3주)"),
    ("H6", LA, [("allUp := last.close.Cmp(ma[laneAItem7MA20Days]) > 0 &&", "allUp := last.close.Cmp(wk) > 0 &&")], "「모두 위」 의 일 조건이 20일선 대신 20주선을 봄"),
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
