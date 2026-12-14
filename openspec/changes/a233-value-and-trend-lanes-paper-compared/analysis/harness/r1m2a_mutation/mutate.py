#!/usr/bin/env python3
# a233 R1m2-A(시험 전용 로트 — R1m 생존 셋 G1 · G2 · G7 을 시험으로 닫음, 사람 회신 2026-12-14 「R1m 생존 셋 · 후속 로트 — 답」) 구현자 변이.
# 대상: laneb.go weeklyBottom(「6주 중 최근 2주를 뺀 앞 4주」 와 최근 2주 창의 경계) · lanea.go laneAItem7 의 「모두 위」(어느 이평 · 주 · 월 조건).
# 틀은 r1m_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1m2a_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m2a-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m2a-mut-"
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


def apply(m):
    # 앵커는 그 파일에서 정확히 한 번 맞아야 함(아니면 NOT_APPLIED — 변이를 안 넣은 실행을 세지 않음).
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
FIRST = "prior := w[len(w)-laneBReentryBottomWeeks]"
ALLUP = "allUp := last.close.Cmp(ma[laneAItem7MA20Days]) > 0 &&"
M = [
    # 주봉 바닥 — 앞 창(6주 중 최근 2주를 뺀 앞 4주)의 시작 · 끝, 최근 창(2주)의 시작, 맨 앞 주(prior), 최근 창 비교.
    ("A1", LB, [(PRIOR, "for _, p := range w[len(w)-4 : len(w)-2] {")], "앞 창 시작 -5 → -4(뒤에서 다섯째 주를 안 봄 — Manager G1)"),
    ("A2", LB, [(PRIOR, "for _, p := range w[len(w)-6 : len(w)-2] {")], "앞 창 시작 -5 → -6(뒤에서 여섯째 주를 루프가 한 번 더 봄)"),
    ("A3", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-1] {")], "앞 창 끝 -2 → -1(뒤에서 둘째 주가 앞 창에 듦)"),
    ("A4", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-3] {")], "앞 창 끝 -2 → -3(뒤에서 셋째 주를 안 봄)"),
    ("A5", LB, [(RECENT, "for _, p := range w[len(w)-1:] {")], "최근 창 시작 -2 → -1(최근 1주만 — Manager G2)"),
    ("A6", LB, [(RECENT, "for _, p := range w[len(w)-3:] {")], "최근 창 시작 -2 → -3(뒤에서 셋째 주까지 최근 창)"),
    ("A7", LB, [(FIRST, "prior := w[len(w)-laneBReentryBottomWeeks+1]")], "맨 앞 주를 한 칸 뒤(뒤에서 다섯째)로"),
    ("A8", LB, [(FIRST, "prior := w[len(w)-laneBReentryBottomWeeks-1]")], "맨 앞 주를 한 칸 앞(뒤에서 일곱째)으로"),
    ("A9", LB, [("if p.low.Cmp(low) < 0 {\n\t\t\treturn false", "if p.low.Cmp(low) <= 0 {\n\t\t\treturn false")], "최근 창 비교 < 0 → <= 0(기준과 같은 저가도 깸)"),
    # 항목 7 「모두 위」 — 어느 이평을 보는가 · 주 · 월 조건.
    ("B1", LA, [(ALLUP, "allUp := last.close.Cmp(ma[laneAItem7MA5Days]) > 0 &&")], "「모두 위」 20일선 → 5일선(Manager G7)"),
    ("B2", LA, [(ALLUP, "allUp := last.close.Cmp(ma[laneAItem7MA60Days]) > 0 &&")], "「모두 위」 20일선 → 60일선"),
    ("B3", LA, [(ALLUP, "allUp := last.close.Cmp(ma[laneAItem7MA120Days]) > 0 &&")], "「모두 위」 20일선 → 120일선"),
    ("B4", LA, [("\t\tw[len(w)-1].close.Cmp(wk) > 0 &&\n", "\t\tlen(w) > 0 && wk != nil &&\n")], "「모두 위」 의 주 조건(주봉 종가 > 20주선)을 지움"),
    ("B5", LA, [("\t\tmth[len(mth)-1].close.Cmp(mo) > 0 &&\n", "\t\tlen(mth) > 0 && mo != nil &&\n")], "「모두 위」 의 월 조건(월봉 종가 > 10개월선)을 지움"),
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
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
