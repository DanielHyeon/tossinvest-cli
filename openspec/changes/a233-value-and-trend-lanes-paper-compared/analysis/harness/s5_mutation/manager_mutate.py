#!/usr/bin/env python3
# a233 S5 Manager 독립 변이 — 구현자 S5 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 실행: python3 -I <this> <구현자 s5_mutation/mutate.py> <저장소 루트> [--dry] [변이 id ...]
import os, sys

HARN, ROOT = sys.argv[1], os.path.abspath(sys.argv[2])
rest = sys.argv[3:]
DRY = "--dry" in rest
rest = [a for a in rest if a != "--dry"]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
src = src.rstrip()[: -len("main()")]
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "mgr", "__file__": HARN}
exec(compile(src, HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-s5-mut-mgr-{os.getpid()}")

F = "opendart_audit.go"
EX = "\tif strings.HasPrefix(string(rs[j:]), dartAuditQualifiedOpinion) {\n\t\treturn false\n\t}\n"
AFTER_LOOP = "\tfor _, n := range dartAuditNegationAfter {"

M = [
    ("m1", F, [(EX, ""), (AFTER_LOOP, EX + AFTER_LOOP)], "앞 창 「면제」 가 「한정의견」 예외를 이김(예외를 뒤 창에만)"),
    ("m2", F, [("\t\tif strings.Contains(before, n) {", "\t\tif strings.HasSuffix(strings.TrimSuffix(before, dartAuditQualifiedWord), n) {")], "「면제」 가 「한정」 바로 앞에 붙어야만 부정"),
    ("m3", F, [('\tdartAuditNegationAfter  = []string{"아니", "없", "않"}', '\tdartAuditNegationAfter  = []string{"아니", "없", "않습"}')], "뒤 창 「않」 을 「않습」 으로 좁힘"),
    ("m4", F, [('\tdartAuditNegationBefore = []string{"면제"}', '\tdartAuditNegationBefore = []string{"면"}')], "앞 창 「면제」 를 「면」 으로 넓힘"),
    ("m8", F, [("\tfor k := j; k < hi; k++ {", "\tfor k := j + 1; k < hi; k++ {")], "「한정」 바로 뒤 글자의 문장 경계를 안 봄"),
    ("m9", F, [("\tfor k := i - 1; k >= lo; k-- {", "\tfor k := i - 2; k >= lo; k-- {")], "「한정」 바로 앞 글자의 문장 경계를 안 봄"),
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

ns["main"]()
