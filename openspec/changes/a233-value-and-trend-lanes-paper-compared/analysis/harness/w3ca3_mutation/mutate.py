#!/usr/bin/env python3
# a233 W3c-A3 자기 변이 하네스 — W3c-A2 하네스(../w3ca2_mutation/mutate.py)와 같은 틀(W2c 하네스 ../w2c_mutation/mutate.py 를 그대로 씀):
# 사본 tools/a233-w3ca3-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — W2c 하네스에 들어 있음).
# 대상은 W3c-A3 가 바꾼 것: dartAuditDropGloss(「한정」 바로 뒤 정확히 「(限定)」 · 줄바꿈 없음 · 한 「한정」 에 한 묶음 · rs/at/nl 같이 지움) · dartAuditStrip 의 호출.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 testdata · 코드로 만든 입력 · 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3ca3"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca3-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca3-mut-"

AU = "opendart_audit.go"
COND = "\t\tif p >= len(w) && p+len(g) <= len(rs) && slices.Equal(rs[p-len(w):p], w) && slices.Equal(rs[p:p+len(g)], g) && !slices.Contains(nl[p:p+len(g)], true) {\n"
SKIP = "\t\t\tp += len(g) - 1\n\t\t\tcontinue\n"

M = [
    ("H01", AU, [(COND, COND.replace("slices.Equal(rs[p:p+len(g)], g)", "slices.Equal(rs[p:p+len(g)-1], g[:len(g)-1])"))],
     "걷는 조건 완화(접두 일치): 「(限定」 세 글자만 보고 네 글자를 걷음(「한정(限定이)」 등)"),
    ("H02", AU, [(COND, COND.replace("slices.Equal(rs[p-len(w):p], w) && ", ""))],
     "「한정」 검사 삭제: 어느 낱말 뒤든 「(限定)」 을 걷음"),
    ("H03", AU, [(COND, COND.replace(" && !slices.Contains(nl[p:p+len(g)], true)", ""))],
     "줄바꿈 검사 삭제: 묶음 글자 앞에 줄바꿈이 있어도 걷음"),
    ("H04", AU, [(COND, COND.replace("!slices.Contains(nl[p:p+len(g)], true)", "!nl[p]"))],
     "줄바꿈 검사를 첫 글자만: 「한정(\\n限定)」 · 「한정(限定\\n)」 을 걷음"),
    ("H05", AU, [(SKIP, "\t\t\toat, onl = append(oat, at[p:p+len(g)]...), append(onl, nl[p:p+len(g)]...)\n" + SKIP)],
     "at · nl 을 안 지움: rs 와 길이가 어긋남(원문 문장 자르기 · 줄바꿈 창이 어긋남)"),
    ("H06", AU, [("\treturn dartAuditDropGloss(rs, at, nl)\n", "\treturn rs, at, nl\n")],
     "걷어내기 자체 삭제(dartAuditStrip 이 부르지 않음)"),
    ("H07", AU, [(COND, COND.replace("p >= len(w) && p+len(g) <= len(rs) && slices.Equal(rs[p-len(w):p], w)", "p+len(g) <= len(rs) && len(ors) >= len(w) && slices.Equal(ors[len(ors)-len(w):], w)"))],
     "걷은 결과로 다시 봄: 「한정(限定)(限定)」 의 묶음 둘 다 걷음"),
    ("H08", AU, [(COND, COND.replace("slices.Equal(rs[p:p+len(g)], g)", "slices.Equal(rs[p:p+len(g)-1], g[:len(g)-1])")), (SKIP, SKIP.replace("p += len(g) - 1", "p += len(g) - 2"))],
     "닫는 괄호를 안 걷음: 「(限定」 만 지워 「)」 가 절 경계로 남음"),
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
