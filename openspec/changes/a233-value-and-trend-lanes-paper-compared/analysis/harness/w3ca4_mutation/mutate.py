#!/usr/bin/env python3
# a233 W3c-A4 자기 변이 하네스 — W3c-A3 하네스(../w3ca3_mutation/mutate.py)와 같은 틀(W2c 하네스 ../w2c_mutation/mutate.py 를 그대로 씀):
# 사본 tools/a233-w3ca4-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — W2c 하네스에 들어 있음).
# 대상은 W3c-A4 가 바꾼 것(D10 88 규칙 1 · 3 · 4 · 5, 뒤 창 「아님」, 앞 표지 삭제, D10 89 용어 꼴 예외)과 건드리지 말라는 것(앞 창 「면제」 만 · 적정 쪽 「아님」 만).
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
ns = {"__name__": "w3ca4"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca4-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca4-mut-"

AU = "opendart_audit.go"
EMPH = 'var dartAuditEmphasisNegation = []string{"강조사항없", "강조사항아님", "강조사항아니"}'
DBL = 'var dartAuditDoubleNegation = []string{"않을수없", "않으면안", "아니할수없"}'  # W3c-A5 가 「아니할수없」 을 더해 앵커를 옮김(M08 · M09 손짓 그대로)
DEN = 'var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음", "없습니다", "해당사항없음", "표명하지않", "내지않"}'  # W3c-A5 가 넷을 더해 앵커를 옮김(M12 · M13 손짓 그대로)
SCOPE = "\t\tif strings.HasPrefix(rest, s) {\n\t\t\treturn false\n"
TERM = "\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditTermDenied(rs, nl, j)\n"  # W3c-A5 가 예외 함수를 dartAuditTermDenied 로 바꿔 앵커를 옮김(A5b 가 인자 nl 을 더함)
LOOP = "for end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {"
NEGS = "a.neg, a.dbl = dartAuditLastAny(out.String(), dartAuditNegationAfter), dartAuditLastAny(out.String(), dartAuditDoubleNegation)"
FRONT = "return dartAuditAny(string(rs[lo:j]), dartAuditNegationBefore) || after.negated(rs, nl, i, j)"

M = [
    ("M01", AU, [("unicode.Is(unicode.Pe, r) && r != '」'", "unicode.Is(unicode.Pe, r)")], "R1 되돌림: 「」」 도 절 경계"),
    ("M02", AU, [(EMPH, "var dartAuditEmphasisNegation = []string{}")], "R3 삭제: 선삭제 없음"),
    ("M03", AU, [(EMPH, EMPH.replace('"강조사항없", ', ""))], "R3 어간 「강조사항없」 뺌"),
    ("M04", AU, [(EMPH, EMPH.replace('"강조사항아님", ', ""))], "R3 어간 「강조사항아님」 뺌"),
    ("M05", AU, [(EMPH, EMPH.replace(', "강조사항아니"', ""))], "R3 어간 「강조사항아니」 뺌"),
    ("M06", AU, [(NEGS, NEGS.replace("dartAuditLastAny(out.String(), dartAuditDoubleNegation)", "dartAuditLastAny(string(rs[i:end]), dartAuditDoubleNegation)"))],
     "R3 을 이중 부정 검사 뒤로: 이중 부정을 선삭제 전 글자열에서 셈"),
    ("M07", AU, [("\tif a.pos == nil || j > a.end {\n", "\tif true {\n"), (LOOP, LOOP.replace("end < len(rs)", "end < min(len(rs), i+dartAuditNegationWindow)"))],
     "R4 되돌림: 뒤 창 「한」 부터 12자"),
    ("M08", AU, [(DBL, DBL.replace('"않을수없", ', ""))], "R5 「않을수없」 뺌"),
    ("M09", AU, [(DBL, DBL.replace(', "않으면안"', ""))], "R5 「않으면안」 뺌"),
    ("M10", AU, [('dartAuditNegationAfter  = []string{"아니", "아님", "없", "않"}', 'dartAuditNegationAfter  = []string{"아니", "없", "않"}')], "뒤 창 「아님」 뺌"),
    ("M11", AU, [(SCOPE, "\t\tif strings.HasPrefix(rest, s) || strings.HasSuffix(string(rs[max(i-4, 0):i]), s) {\n\t\t\treturn false\n")], "앞 표지 규칙 되살림"),
    ("M12", AU, [(DEN, DEN.replace(', "없음"', ""))], "용어 꼴 예외 「없음」 뺌"),
    ("M13", AU, [(DEN, DEN.replace(', "해당없음"', ""))], "용어 꼴 예외 「해당없음」 뺌"),
    ("M14", AU, [(TERM, TERM.replace("if strings.HasPrefix", "if false && strings.HasPrefix"))], "용어 꼴 갈래 통째 삭제(한 경로)"),
    ("M15", AU, [("dartAuditTermParticles, []string{dartAuditTermDenial})", "dartAuditTermParticles, dartAuditQualifiedDenials)")],  # W3c-A5 가 dartAuditDeniedBy 인자를 늘려 앵커를 옮김
     "용어 꼴 예외를 적정 쪽에도 씀(적정의견 없음 → 확인 불가)"),
    ("M16", AU, [("if n := dartAuditEmphasisAt(rs[k:end]); n > 0 {", "if n := min(dartAuditEmphasisAt(rs[k:end]), 4); n > 0 {")],
     "선삭제가 「강조사항」 넉 자만 지움(부정 어간은 남음)"),
    ("M17", AU, [(FRONT, FRONT.replace("dartAuditNegationBefore)", "append(slices.Clone(dartAuditNegationBefore), dartAuditNegationAfter...))"))],
     "앞 창이 일반 부정어(아니 · 아님 · 없 · 않)도 읽음"),
    ("M18", AU, [('dartAuditNegationBefore = []string{"면제"}', "dartAuditNegationBefore = []string{}")], "앞 창 「면제」 삭제"),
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
