#!/usr/bin/env python3
# a233 S6 Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 구현자 변이(s6_mutation/mutate.py 78건)와 겹치지 않는 자리만 고름.
# 실행: python3 -I <this> <../w2c_mutation/mutate.py> <저장소 루트> [--dry] [변이 id ...]
import os, sys

HARN, ROOT = sys.argv[1], os.path.abspath(sys.argv[2])
rest = sys.argv[3:]
DRY = "--dry" in rest
rest = [a for a in rest if a != "--dry"]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
src = src.rstrip()[: -len("main()")]
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "mgr"}
exec(compile(src, HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-muts6-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-mgr-muts6-"

F = "opendart_audit.go"
M = [
    ("n3", F, [("\t\tif strings.HasPrefix(rest, s) {\n\t\t\treturn false", "\t\tif strings.Contains(rest, s) {\n\t\t\treturn false")], "연결 · 별도 표지가 「한정」 바로 뒤가 아니라 12자 안 어디든 있으면 비적정(넓힘 — 오탐)"),
    ("n4", F, [("\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditAny(after, dartAuditTermNegation)", "\t\tif strings.Contains(rest, t) {\n\t\t\treturn dartAuditAny(after, dartAuditTermNegation)")], "판정 용어 꼴을 「한정」 바로 뒤가 아니라 12자 안 어디든 「의견」 이 있으면 꼴로 봄(넓힘 — 오탐)"),
    ("n6", F, [("\tif !strings.Contains(string(rs), dartAuditCleanWord) || dartAuditCleanDenied(rs) {", "\tif !strings.Contains(string(rs), dartAuditCleanWord) && dartAuditCleanDenied(rs) {")], "「적정」 없음 또는 부정 → 그리고(모르는 표기 · 부정된 적정이 통과로 샘)"),
    ("n7", F, [("\t\t\t\trs, at, nl = append(rs, r), append(at, p), append(nl, brk)\n\t\t\t\tbrk = false\n", "\t\t\t\trs, at, nl = append(rs, r), append(at, p), append(nl, brk)\n")], "줄바꿈 표시를 안 내림(첫 줄바꿈 뒤 모든 글자가 줄 머리 — 창이 전부 끊김)"),
    ("n10", F, [("\t\tstart = k + n // 경계 글자 다음", "\t\tstart = k + 1 // 경계 글자 다음")], "원문 문장 시작을 경계 글자 1바이트 뒤로(전각 · 반각 고리점이면 글자 중간)"),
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
