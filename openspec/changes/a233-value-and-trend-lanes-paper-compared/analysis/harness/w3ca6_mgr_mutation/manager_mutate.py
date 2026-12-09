#!/usr/bin/env python3
# a233 W3c-A6 Manager 독립 변이 — 생산 코드(opendart_audit.go · report_w3cc.go 의 로트 diff 8077e5c80..f87071255)를 읽어 고름. 구현자 목록은 보지 않음.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "w3ca6_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca6mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca6mgr-mut-"
A, W = "opendart_audit.go", "report_w3cc.go"
DEL = 'const dartAuditClauseDelims = "-–—:"'
LST = 'var dartAuditDelimDenials = []string{"없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당없음", "해당사항없음", "미해당"}'
WORDS = ["없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당없음", "해당사항없음", "미해당"]
BND = "string(rs[e+1:k]) == d && (k == len(rs) || nl[k] || sp[k] || !unicode.IsLetter(rs[k]))"
HEADIF = "\tif 5*(u+k) > n+k {\n"
M = [
    ("a1", A, [(" || strings.ContainsRune(dartAuditClauseDelims, r)\n}", "\n}")], "구분자가 절 경계가 아님"),
    ("a2", A, [(DEL, 'const dartAuditClauseDelims = "-–—"')], "쌍점을 뺌"),
    ("a3", A, [(DEL, 'const dartAuditClauseDelims = "–—:"')], "하이픈을 뺌"),
    ("a4", A, [(DEL, 'const dartAuditClauseDelims = "-—:"')], "엔 대시를 뺌"),
    ("a5", A, [(DEL, 'const dartAuditClauseDelims = "-–:"')], "엠 대시를 뺌"),
    ("a6", A, [(DEL, 'const dartAuditClauseDelims = "-–—:~"')], "물결을 구분자로 넣음"),
    ("a7", A, [(DEL, 'const dartAuditClauseDelims = "-–—:,"')], "쉼표를 구분자로 넣음"),
    ("a8", A, [(DEL, 'const dartAuditClauseDelims = "-–—:/"')], "빗금을 구분자로 넣음"),
    ("a9", A, [(DEL, 'const dartAuditClauseDelims = "-–—:−"')], "빼기 기호를 구분자로 넣음"),
]
for n_, w_ in enumerate(WORDS):
    M.append((f"w{n_+1}", A, [(LST, LST.replace(f'"{w_}"' + (", " if n_ < len(WORDS) - 1 else ""), "", 1) if n_ < len(WORDS) - 1 else LST.replace(f', "{w_}"', ""))], f"어휘 「{w_}」 를 뺌"))
for n_, w_ in enumerate(["사항없음", "특기사항없음", "강조사항없음", "강조사항아님"]):
    M.append((f"x{n_+1}", A, [(LST, LST[:-1] + f', "{w_}"}}')], f"넣지 않는 어휘 「{w_}」 를 넣음"))
M += [
    ("d1", A, [(BND, BND.replace("sp[k] || ", ""))], "낱말 경계에서 원문 공백을 뺌"),
    ("d2", A, [(BND, BND.replace("nl[k] || ", ""))], "낱말 경계에서 줄바꿈을 뺌"),
    ("d3", A, [(BND, BND.replace("!unicode.IsLetter(rs[k])", "false"))], "낱말 경계에서 글자 아님을 뺌"),
    ("d4", A, [(BND, BND.replace("(k == len(rs)", "(true || k == len(rs)"))], "낱말 경계를 안 봄"),
    ("d5", A, [("\tif e+1 >= len(rs) || nl[e] || nl[e+1] || !strings.ContainsRune", "\tif e+1 >= len(rs) || nl[e+1] || !strings.ContainsRune")], "구분자 앞 줄바꿈을 안 봄"),
    ("d6", A, [("\tif e+1 >= len(rs) || nl[e] || nl[e+1] || !strings.ContainsRune", "\tif e+1 >= len(rs) || nl[e] || !strings.ContainsRune")], "구분자 뒤 줄바꿈을 안 봄"),
    ("d7", A, [("nl[e+1] || !strings.ContainsRune(dartAuditClauseDelims, rs[e]) {", "nl[e+1] || !dartAuditClauseStop(rs[e]) {")], "구분자가 아닌 절 경계(마침표 · 괄호) 뒤 어휘도 예외"),
    ("d8", A, [("\t\tif k <= len(rs) && string(rs[e+1:k]) == d", "\t\tif k < len(rs) && string(rs[e+1:k]) == d")], "글 끝의 어휘를 안 받음"),
    ("d9", A, [("\tif dartAuditDelimDenied(rs, nl, sp, after.end) {\n", "\tif false {\n")], "구분자 예외를 안 씀"),
    ("d10", A, [("\t\t\treturn dartAuditDelimDenied(rs, nl, sp, e) ||\n", "\t\t\treturn false ||\n")], "용어 바로 뒤 구분자 예외를 뺌"),
    ("d11", A, [("&& dartAuditDelimDenied(rs, nl, sp, e+1) ||\n", "&& false ||\n")], "조사 하나 건너뛴 구분자 예외를 뺌"),
    ("d12", A, [("slices.Contains(dartAuditQualifiedParticles, string(rs[e])) && dartAuditDelimDenied", "true && dartAuditDelimDenied")], "조사가 아닌 글자 하나도 건너뜀"),
    ("d13", A, [("\t\t\treturn dartAuditDelimDenied(rs, nl, sp, e) ||\n", "\t\t\treturn dartAuditDelimDenied(rs, nl, sp, e) || dartAuditDelimDenied(rs, nl, sp, after.end) ||\n")], "용어 꼴도 절 끝 구분자를 봄(D10 96 되돌림)"),
    ("d14", A, [("\t\t\t\tdartAuditTermDenied(rs, nl, j)\n", "\t\t\t\tfalse\n")], "용어 꼴 갈래의 기존 예외를 뺌"),
    ("d15", A, [("\t\t\te := j + utf8.RuneCountInString(t)\n", "\t\t\te := j + utf8.RuneCountInString(t) + 1\n")], "용어 뒤 자리를 한 글자 밀어 봄"),
    ("d16", A, [("slices.Contains(dartAuditQualifiedParticles, string(rs[e]))", "slices.Contains(dartAuditTermParticles, string(rs[e]))")], "건너뛰는 조사에서 을 · 를 을 뺌(동등 후보)"),
    ("s1", A, [("\t\t\t\tbrk, gap = false, false\n", "\t\t\t\tbrk = false\n")], "공백 표시를 안 지움(뒤 글자 전부 공백 뒤로 봄)"),
    ("s2", A, [("\t\t\t\tgap = true // ", "\t\t\t\tgap = false // ")], "원문 공백을 안 적음"),
    ("s3", A, [("\t\t\tcase unicode.IsSpace(r):\n", "\t\t\tcase unicode.IsSpace(r) || dartAuditInvisible(r):\n")], "보이지 않는 글자를 공백으로 봄"),
    ("s4", A, [("append(onl, nl[p]), append(osp, sp[p])", "append(onl, nl[p]), append(osp, false)")], "한자 표기를 걷으며 공백 자리를 버림"),
    ("s5", A, [("append(nl, brk), append(sp, gap)", "append(nl, brk), append(sp, gap || brk)")], "줄바꿈도 공백 자리로 적음(동등 후보 — 경계는 nl 이 이미 봄)"),
    ("b1", W, [(HEADIF, "\tif 5*(u+k) >= n+k {\n")], "정확히 20% 에도 머리 줄"),
    ("b2", W, [(HEADIF, "\tif 5*(u+k) > n {\n")], "문턱 분모에서 못 읽음을 뺌"),
    ("b3", W, [(HEADIF, "\tif 5*u > n+k {\n")], "문턱 분자에서 못 읽음을 뺌"),
    ("b4", W, [(HEADIF, "\tif 5*(u+k) > n+k+a {\n")], "보고서 없음이 문턱 분모를 희석"),
    ("b5", W, [(HEADIF, "\tif 5*(u+k) > n+k+f {\n")], "단계 뒤 접수가 문턱 분모를 희석"),
    ("b6", W, [(HEADIF, "\tif 5*(u+k+a) > n+k {\n")], "보고서 없음이 문턱 분자에 듦"),
    ("b7", W, [(HEADIF, "\tif 5*(u+k+f) > n+k {\n")], "단계 뒤 접수가 문턱 분자에 듦"),
    ("b8", W, [(HEADIF, "\tif 4*(u+k) > n+k {\n")], "문턱 25%"),
    ("b9", W, [("u+k, n+k, reportPct(u+k, n+k), u, k)", "u+k, n+k, reportPct(u+k, n+k), k, u)")], "머리 줄의 확인 불가 · 못 읽음 맞바꿈"),
    ("b10", W, [("u+k, n+k, reportPct(u+k, n+k), u, k)", "u+k, n+k, reportPct(u, n), u, k)")], "머리 줄 비율이 확인 불가만의 비율"),
    ("b11", W, [("u+k, n+k, reportPct(u+k, n+k), u, k)", "u+k, n, reportPct(u+k, n+k), u, k)")], "머리 줄 분모 글자에서 못 읽음을 뺌"),
    ("b12", W, [("\tif 5*a > n+k+a {\n", "\tif 5*a >= n+k+a {\n")], "보고서 없음 정확히 20% 에도 줄"),
    ("b13", W, [("\tif 5*a > n+k+a {\n", "\tif 5*a > n+k {\n")], "보고서 없음 문턱 분모에서 자기를 뺌"),
    ("b14", W, [("\tif 5*a > n+k+a {\n", "\tif 5*a > n+k+a+f {\n")], "보고서 없음 문턱 분모에 단계 뒤 접수를 넣음"),
    ("b15", W, [("a, n+k+a, reportPct(a, n+k+a))", "a, n+k+a+f, reportPct(a, n+k+a+f))")], "보고서 없음 줄 분모에 단계 뒤 접수를 넣음"),
    ("b16", W, [("\tif 5*a > n+k+a {\n", "\tif 5*a > n+k+a && 5*(u+k) <= n+k {\n")], "머리 줄이 뜨면 보고서 없음 줄을 막음"),
    ("b17", W, [("\t\t\t\t\tabsent[rec.Symbol] = true\n", "\t\t\t\t\tabsent[rec.Symbol], unread[rec.Symbol] = true, true\n")], "보고서 없음을 못 읽음에도 셈"),
    ("b18", W, [("\t\t\t\t\tlate[rec.Symbol] = true\n", "\t\t\t\t\tlate[rec.Symbol], unread[rec.Symbol] = true, true\n")], "단계 뒤 접수를 못 읽음에도 셈"),
    ("b19", W, [("\t\t\t\t\tlate[rec.Symbol] = true\n", "\t\t\t\t\tabsent[rec.Symbol] = true\n")], "단계 뒤 접수를 보고서 없음에 합침"),
    ("b20", W, [("\t\t\t\t\t\tif strings.HasPrefix(c, reportAuditCodePrefix) {\n", "\t\t\t\t\t\tif true {\n")], "audit_ 아닌 결측도 못 읽음 코드로"),
    ("b21", W, [("\t\t\t\t\tif !coded {\n", "\t\t\t\t\tif !coded && false {\n")], "사유 기록 없음을 안 적음"),
    ("b22", W, [("\t\t\t\t\t\t\taddCode(c, rec.Symbol)\n", "\t\t\t\t\t\t\taddCode(c, rec.Symbol+l.ref.day)\n")], "코드별 수를 종목·일로 셈"),
    ("b23", W, [("\t\t\t\t\tunread[rec.Symbol] = true\n\t\t\t\t\tcoded := false\n", "\t\t\t\t\tunread[rec.Symbol+l.ref.day] = true\n\t\t\t\t\tcoded := false\n")], "못 읽음을 종목·일로 셈"),
    ("b24", W, [("\t\t\t\t\tabsent[rec.Symbol] = true\n", "\t\t\t\t\tabsent[rec.Symbol+l.ref.day] = true\n")], "보고서 없음을 종목·일로 셈"),
    ("b25", W, [("\treturn big.NewRat(int64(100*a), int64(b)).FloatString(1)\n", "\treturn big.NewRat(int64(100*a), int64(b)).FloatString(0)\n")], "비율 소수 자리 0"),
    ("b26", W, [("못 읽음 %s · 보고서 없음 %d · 단계 뒤 접수 %d%s\", miss, a, f, laneBOnlyUS)", "못 읽음 %s · 보고서 없음 %d · 단계 뒤 접수 %d%s\", miss, f, a, laneBOnlyUS)")], "내역의 보고서 없음 · 단계 뒤 접수 맞바꿈"),
    ("b27", W, [("\tif k > 0 {\n\t\tvar parts []string\n", "\tif k > 1 {\n\t\tvar parts []string\n")], "못 읽음 1종목이면 코드 내역 없음"),
    ("b28", W, [("\tif n == 0 {\n\t\tline(\"%sKR 판정 0 · %s\", pre, rest)\n", "\tif u == 0 {\n\t\tline(\"%sKR 판정 0 · %s\", pre, rest)\n")], "확인 불가 0 을 판정 0 으로 적음"),
    ("b29", W, [("사유 코드(상태 결측 전체)): \", unjudgedStreakMin)", "사유 코드): \", unjudgedStreakMin)")], "연속 줄 라벨을 옛 문구로"),
    ("b30", W, [("\t\t\t\tcase slices.Contains(rec.Missing, reportAuditReportAbsent):\n", "\t\t\t\tcase false:\n")], "보고서 없음을 못 읽음으로 떨어뜨림"),
    ("b31", W, [("\t\t\t\tcase slices.Contains(rec.Missing, reportAuditFiledAfter):\n", "\t\t\t\tcase false:\n")], "단계 뒤 접수를 못 읽음으로 떨어뜨림"),
    ("b32", W, [("\tif 5*(u+k) > n+k {\n\t\tline(", "\tif 5*(u+k) > n+k && n > 0 {\n\t\tline(")], "판정 0 이면 머리 줄을 안 찍음"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, b in reps:
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
