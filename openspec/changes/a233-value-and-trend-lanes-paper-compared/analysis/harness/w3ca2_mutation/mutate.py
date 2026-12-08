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
    # --- 조건 1 · 3: 넘김은 내용 「限定」 과의 정확 일치로만 ---
    ("G01", AU, [(GATE, "\tif j < hi && unicode.Is(unicode.Ps, rs[j]) {\n" + PE_ANY + "\t}\n" + GATE)],
     "넘김 조건 완화: 여는 괄호 뒤 첫 닫는 글자를 내용과 무관하게 넘김(W3c-A Ps 갈래 되살림)"),
    ("G02", AU, [(GATE, "\tif strings.HasPrefix(string(rs[j:hi]), \"(限定\") {\n" + PE_ANY + "\t}\n" + GATE)],
     "내용 일치 완화(접두 일치): 「(限定」 으로 시작하면 다음 닫는 글자를 넘김"),
    ("G03", AU, [(GATE, "\tif j+len(g) <= hi && rs[j] == '(' && unicode.Is(unicode.Han, rs[j+1]) && unicode.Is(unicode.Han, rs[j+2]) && rs[j+3] == ')' {\n\t\treturn j + 3\n\t}\n" + GATE)],
     "내용 일치 완화(한자 아무거나): 「(」 + 한자 두 글자 + 「)」 면 넘김"),
    ("G04", AU, [(GATE, "\tif j < hi && rs[j] == '(' && strings.ContainsRune(string(rs[j:hi]), '限') {\n" + PE_ANY + "\t}\n" + GATE)],
     "내용 일치 완화(「限」 포함): 괄호 안에 「限」 이 들어 있으면 넘김"),
    ("G05", AU, [(STRIP_KEEP, "\t\t\tcase !unicode.IsSpace(r) && !dartAuditInvisible(r) || unicode.IsSpace(r) && len(rs) > 0 && (rs[len(rs)-1] == '(' || rs[len(rs)-1] == '定'):\n")],
     "공백 허용 삭제: 괄호 안 「限定」 앞뒤 공백 · 전각 공백을 지우지 않음(「한정( 限定 )」 안 넘김)"),
    ("G06", AU, [(STRIP_NFKC, "\t\tfor _, r := range map[bool]string{true: raw[p : p+n], false: norm.NFKC.String(raw[p : p+n])}[strings.ContainsAny(raw[p:p+n], \"（）\")] {\n")],
     "전각 괄호 허용 삭제: 「（）」 만 NFKC 를 건너뜀(「한정（限定）」 안 넘김)"),
    ("G07", AU, [("\tg := []rune(dartAuditQualifiedGloss)\n", "\tif j < hi && unicode.Is(unicode.Pe, rs[j]) {\n\t\treturn j\n\t}\n\tg := []rune(dartAuditQualifiedGloss)\n")],
     "Pe 갈래 되살림: 「한정」 바로 뒤 닫는 낫표 · 괄호 하나를 넘김(「「한정」되지 않습니다」 미발동)"),
    ("G08", AU, [("\tskip := dartAuditAttachedClose(rs, j, hi)\n", "\tskip := -1\n")],
     "넘김 삭제: 「(限定)」 의 닫는 괄호도 경계(「한정(限定)되지 않습니다」 발동)"),
    ("G09", AU, [(STOP, "dartAuditClauseStop(rs[k]) && (skip < 0 || k < skip || !unicode.Is(unicode.Pe, rs[k])) || nl[k]")],
     "넘김이 하나가 아님: 「(限定)」 뒤의 닫는 괄호 · 낫표도 전부 넘김"),
    ("G10", AU, [("\tif !strings.Contains(string(rs), dartAuditCleanWord) || dartAuditCleanDenied(rs) {\n", "\tif dartAuditCleanDenied(rs) {\n")],
     "조건 2: 넘긴 뒤 판정 낱말이 없는(「적정」 없는) 의견을 통과로"),
    ("G11", AU, [(STOP, "dartAuditClauseStop(rs[k]) && k != skip || nl[k] && k != skip")],
     "묶음 안 줄바꿈(「(限定\\n)」)을 넘김"),
    ("G12", AU, [("j+len(g) > hi || ", "")],
     "길이 검사 삭제: 「한정」 이 끝에 있으면 범위 밖 슬라이스(패닉 기대)"),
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
