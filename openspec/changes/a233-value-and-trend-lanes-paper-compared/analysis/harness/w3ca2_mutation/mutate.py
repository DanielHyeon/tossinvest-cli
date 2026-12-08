#!/usr/bin/env python3
# a233 W3c-A2 자기 변이 하네스 — W3c-A 하네스(../w3ca_mutation/mutate.py)와 같은 틀(W2c 하네스 ../w2c_mutation/mutate.py 를 그대로 씀):
# 사본 tools/a233-w3ca2-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — W2c 하네스에 들어 있음).
# 대상은 D10 86 이 바꾼 것: dartAuditAttachedClose(「(限定)」 내용 일치) · dartAuditAfterEnd(넘김 하나) · 넘긴 뒤 판정 낱말 없음 → 확인 불가.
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
ns = {"__name__": "w3ca2"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca2-mut-"

AU = "opendart_audit.go"
GATE = "\tif j+len(g) > hi || string(rs[j:j+len(g)]) != dartAuditQualifiedGloss {\n"
PE_ANY = "\t\tfor k := j + 1; k < hi; k++ {\n\t\t\tif unicode.Is(unicode.Pe, rs[k]) {\n\t\t\t\treturn k\n\t\t\t}\n\t\t}\n"
STRIP_KEEP = "\t\t\tcase !unicode.IsSpace(r) && !dartAuditInvisible(r):\n"
STRIP_NFKC = "\t\tfor _, r := range norm.NFKC.String(raw[p : p+n]) {\n"
STOP = "dartAuditClauseStop(rs[k]) && k != skip || nl[k]"

M = [
    # G01~G04 · G07 · G08 · G09 · G11 · G12 는 W3c-A3 가 그 코드(dartAuditAttachedClose · k != skip 예외)를 지워 앵커가 없음 — 목록에서 뺌(뜻은 W3c-A3 H01~H08 이 이음).
    # --- 조건 1 · 3: 넘김은 내용 「限定」 과의 정확 일치로만 ---
    ("G05", AU, [(STRIP_KEEP, "\t\t\tcase !unicode.IsSpace(r) && !dartAuditInvisible(r) || unicode.IsSpace(r) && len(rs) > 0 && (rs[len(rs)-1] == '(' || rs[len(rs)-1] == '定'):\n")],
     "공백 허용 삭제: 괄호 안 「限定」 앞뒤 공백 · 전각 공백을 지우지 않음(「한정( 限定 )」 안 넘김)"),
    ("G06", AU, [(STRIP_NFKC, "\t\tfor _, r := range map[bool]string{true: raw[p : p+n], false: norm.NFKC.String(raw[p : p+n])}[strings.ContainsAny(raw[p:p+n], \"（）\")] {\n")],
     "전각 괄호 허용 삭제: 「（）」 만 NFKC 를 건너뜀(「한정（限定）」 안 넘김)"),
    ("G10", AU, [("\tif !strings.Contains(string(rs), dartAuditCleanWord) || dartAuditCleanDenied(rs) {\n", "\tif dartAuditCleanDenied(rs) {\n")],
     "조건 2: 넘긴 뒤 판정 낱말이 없는(「적정」 없는) 의견을 통과로"),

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
