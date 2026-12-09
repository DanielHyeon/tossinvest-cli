#!/usr/bin/env python3
# a233 W3c-A6 자기 변이 하네스 — 공용 틀(W2c 하네스 ../w2c_mutation/mutate.py)을 그대로 씀(W3c-A5c 하네스와 같은 감쌈):
# 사본 tools/a233-w3ca6-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — 공용 틀에 들어 있음, 올리지 않음).
# 묶음 A(판정 — 구분자 절 경계 · 구분자 뒤 부정 예외 · 낱말 경계)는 A01~, 묶음 B(리포트)는 B01~(같은 파일 아래쪽 — 묶음 B 커밋에서 더함).
# 묶음 B 만 돌리기: python3 -I <this> <저장소 루트> B01 B02 … (id 를 주면 그 변이만 — 공용 틀 규칙)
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
ns = {"__name__": "w3ca6"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca6-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca6-mut-"

AU = "opendart_audit.go"
DL = 'const dartAuditClauseDelims = "-–—:"'
DEN = 'var dartAuditDelimDenials = []string{"없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당없음", "해당사항없음", "미해당"}'
GUARD = "\tif e+1 >= len(rs) || nl[e] || nl[e+1] || !strings.ContainsRune(dartAuditClauseDelims, rs[e]) {"
BOUND = "(k == len(rs) || nl[k] || sp[k] || !unicode.IsLetter(rs[k]))"
MATCH = "k <= len(rs) && string(rs[e+1:k]) == d && "
# D10 96(W3c-A6 후속 수리) 뒤 dartAuditNegated: 용어 꼴 갈래 안에서 용어(+조사 하나) 바로 뒤 구분자 예외, 그 밖 꼴은 갈래 뒤에서 절 끝(after.end) 구분자 예외
NEG = "\tneg := after.negated(rs, nl, i, j)\n"
EXC = "\t// 그 밖 꼴은 절 끝 구분자(A6 그대로 — D10 96: 「한정 계속기업: 미해당」 류는 W3c-D 에서 센 뒤 정함)\n\tif dartAuditDelimDenied(rs, nl, sp, after.end) {\n\t\treturn true\n\t}\n"
TERMD = "\t\t\treturn dartAuditDelimDenied(rs, nl, sp, e) ||\n"
PART = "\t\t\t\te < len(rs) && slices.Contains(dartAuditQualifiedParticles, string(rs[e])) && dartAuditDelimDenied(rs, nl, sp, e+1) ||\n"
SCOPE = "\tfor _, s := range dartAuditQualifiedScopes {\n\t\tif strings.HasPrefix(rest, s) {\n\t\t\treturn false\n\t\t}\n\t}\n"
STOP = "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) && r != '」' || strings.ContainsRune(dartAuditClauseDelims, r)\n"
OLDSTOP = "(strings.ContainsRune(dartAuditSentenceStops, %s) || unicode.Is(unicode.Pe, %s) && %s != '」')"
FRONT = "\t\tif dartAuditClauseStop(rs[k]) || nl[k+1] {"
BACK = "\t\tfor end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {"


def den_without(w):
    return [(DEN, DEN.replace(f'"{w}", ' if w != "미해당" else ', "미해당"', "", 1))]


M = [
    # --- A1 구분자(절 경계) 하나씩 빼기 · 다른 글자로 ---
    ("A01", AU, [(DL, 'const dartAuditClauseDelims = "–—:"')], "대시 `-` 를 뺌 → 0336 · 0513 · 행렬 `-` 줄"),
    ("A02", AU, [(DL, 'const dartAuditClauseDelims = "-—:"')], "대시 `–` 를 뺌 → 행렬 `–` 줄"),
    ("A03", AU, [(DL, 'const dartAuditClauseDelims = "-–:"')], "대시 `—` 를 뺌 → 행렬 `—` 줄 · 「한정의견 — 해당 없음」"),
    ("A04", AU, [(DL, 'const dartAuditClauseDelims = "-–—"')], "쌍점 `:` 를 뺌 → 행렬 `:` 줄 · D10 91 되돌림 줄"),
    ("A05", AU, [(DL, 'const dartAuditClauseDelims = "−–—:"')], "`-` 를 빼기 기호 `−` 로 바꿈 → `-` 줄 · 빼기 기호 이웃"),
    ("A06", AU, [(DL, 'const dartAuditClauseDelims = "-–—:~/"')], "물결 · 빗금을 구분자에 더함 → 「한정 ~ 없음」 · 「한정 / 없음」 이웃(지금 판정)"),
    # --- A2 예외 열하나에서 하나씩 빼기 · 넣지 않는 것 넣기 ---
] + [(f"A{7 + n:02d}", AU, den_without(w), f"예외 「{w}」 뺌 → 행렬 · 두 줄 시험") for n, w in enumerate(
    ["없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당없음", "해당사항없음", "미해당"])] + [
    ("A18", AU, [(DEN, DEN.replace('"미해당"}', '"미해당", "특기사항없음"}'))], "「특기사항없음」 을 예외에 넣음 → 「한정 - 특기사항 없음」 발동 고정"),
    ("A19", AU, [(DEN, DEN.replace('"미해당"}', '"미해당", "강조사항아님"}'))], "「강조사항아님」 을 예외에 넣음 → 「한정 - 강조사항 아님」 발동 고정"),
    # --- 낱말 경계 ---
    ("A20", AU, [(BOUND, "true")], "낱말 경계 검사 뺌(접두만) → 「없음이 아님」 류 발동 고정"),
    ("A21", AU, [(BOUND, "(k == len(rs) || nl[k] || !unicode.IsLetter(rs[k]))")], "원문 공백 경계 뺌 → 「…해당사항 없음 감사인 가나회계법인」 · 「없음 특기사항 없음」 통과"),
    ("A22", AU, [(BOUND, "(k < len(rs) && (nl[k] || sp[k] || !unicode.IsLetter(rs[k])))")], "글 끝 경계 뺌(어휘가 글 끝이면 거짓) → 행렬"),
    ("A23", AU, [(BOUND, "(k == len(rs) || sp[k] || !unicode.IsLetter(rs[k]))")], "줄바꿈 경계 뺌 → 「한정: 없음\\n특기사항 없음」 통과"),
    ("A24", AU, [(BOUND, "(k == len(rs) || nl[k] || sp[k])")], "글자 아님 경계 뺌 → 「한정: 없음(주1)」 통과"),
    ("A25", AU, [("\t\t\t\tgap = true // 정규화 뒤 글자로 봄", "\t\t\t\tgap = false // 정규화 뒤 글자로 봄")], "dartAuditStrip 이 공백 자리를 안 적음 → 원문 공백 경계 시험"),
    ("A26", AU, [("append(onl, nl[p]), append(osp, sp[p])", "append(onl, nl[p]), append(osp, false)")], "dartAuditDropGloss 가 sp 를 버림 → 묶음 꼴 필드 목록(성질 시험)"),
    # --- 접두 · 구분자 · 줄바꿈 ---
    ("A27", AU, [(MATCH, "strings.Contains(string(rs[e+1:]), d) && k <= len(rs) && ")], "예외를 접두가 아니라 포함으로 → 「한정 - 특기사항 없음」 발동 고정"),
    ("A28", AU, [(GUARD, "\tif e+1 >= len(rs) || nl[e] || nl[e+1] {")], "구분자 없이도 예외(마침표 · 괄호 · 줄 끝 뒤) → 「한정. 없음」 류 · 이웃"),
    ("A29", AU, [(GUARD, "\tif e+1 >= len(rs) || nl[e] || !strings.ContainsRune(dartAuditClauseDelims, rs[e]) {")], "구분자와 어휘 사이 줄바꿈을 넘어 예외 → 「한정 -\\n없음」 발동 고정"),
    ("A30", AU, [(GUARD, "\tif e+1 >= len(rs) || nl[e+1] || !strings.ContainsRune(dartAuditClauseDelims, rs[e]) {")], "구분자 앞 줄바꿈 검사 뺌(줄바꿈이 먼저 절을 끊어도 그 줄 첫 글자가 구분자면 예외) → 「한정\\n- 없음」 발동 고정"),
    # --- 갈래 순서 ---
    ("A31", AU, [(SCOPE + "\t// 뒤 창을 먼저 구해 둠", "\t// 뒤 창을 먼저 구해 둠"), (EXC, EXC + SCOPE)], "범위 표지 갈래를 절 끝 구분자 예외 뒤로(예외를 앞으로) → 「한정(별도) - 해당 없음」 발동 고정 · 차례 시험(D10 96 에서 앵커 갱신)"),
    ("A32", AU, [(EXC, ""), (NEG, NEG + EXC)], "절 끝 구분자 예외를 용어 꼴 갈래 앞으로(A6 차례 — D10 96 전으로 되돌림) → 라벨 낀 용어 꼴 11줄 발동 고정(D10 96)"),
    ("A33", AU, [("dartAuditDelimDenied(rs, nl, sp, after.end)", "dartAuditDelimDenied(rs, nl, sp, j)")], "절 끝 대신 「한정」 바로 뒤를 구분자로 봄 → 「한정의견: 없음」 · 「한정되는 것은 - 아닙니다」"),
    # --- 앞 창 / 뒤 창 한쪽에만 경계 ---
    ("A34", AU, [(FRONT, "\t\tif " + OLDSTOP % ("rs[k]", "rs[k]", "rs[k]") + " || nl[k+1] {")], "앞 창이 구분자에서 안 끊김(뒤 창만 경계) → 0336 「면제-한정됨」"),
    # --- D10 96: 용어 꼴의 구분자 예외는 용어(+조사 하나) 바로 뒤만 ---
    ("D01", AU, [(DL, 'const dartAuditClauseDelims = "-–—:−"')], "빼기 기호 「−」(U+2212)를 구분자에 더함(Manager 변이 생존) → 「적정의견.면제−한정됨」 통과 고정"),
    ("D02", AU, [(TERMD, "\t\t\treturn false ||\n")], "용어 바로 뒤 구분자 예외 뺌 → 「한정의견: 없음」 · D10 91 되돌림 줄"),
    ("D03", AU, [(PART, "\t\t\t\tfalse ||\n")], "조사 하나 건너뛴 구분자 예외 뺌 → 「한정의견은: 없음」 · 「한정의견이 - 아닙니다」"),
    ("D04", AU, [(TERMD, "\t\t\treturn dartAuditDelimDenied(rs, nl, sp, after.end) ||\n")], "용어 꼴도 절 끝 구분자(A6) → 라벨 낀 용어 꼴 11줄(D10 96)"),
    ("D05", AU, [(PART, "\t\t\t\te < len(rs) && dartAuditDelimDenied(rs, nl, sp, e+1) ||\n")], "조사 검사 뺌(아무 글자 하나 건너뜀) → 「한정의견서: 없음」 발동 고정"),
    ("D06", AU, [(EXC, "")], "그 밖 꼴의 절 끝 구분자 예외 뺌 → 「한정되는 것은 - 아닙니다」 · 「한정 계속기업: 미해당」 통과 고정(A6 그대로)"),
    ("A35", AU, [(BACK, "\t\tfor end < len(rs) && !" + OLDSTOP % ("rs[end]", "rs[end]", "rs[end]") + " && !nl[end] {")], "뒤 창이 구분자에서 안 끊김(앞 창만 경계) → 0513 「한정 - 사항 없음」"),
]

# --- 묶음 B(리포트 — report_w3cc.go) ---
RW = "report_w3cc.go"
HEADC = "\tif 5*(u+k) > n+k {"
ABSC = "\tif 5*a > n+k+a {"
REST = '\trest := fmt.Sprintf("못 읽음 %s · 보고서 없음 %d · 단계 뒤 접수 %d%s", miss, a, f, laneBOnlyUS)'
MB = [
    ("B01", RW, [(HEADC, "\tif 5*u > n+k {")], "판정 불가 분자에서 못 읽음 k 를 뺌 → 「k only」 1/4"),
    ("B02", RW, [(HEADC, "\tif 5*(u+k) > n {")], "판정 불가 분모에서 k 를 뺌 → 「exactly 20%」 1/5"),
    ("B03", RW, [(HEADC, "\tif 5*(u+k) >= n+k {")], "초과를 이상으로 → 「exactly 20%」"),
    ("B04", RW, [(HEADC, "\tif 5*(u+k) > n+k+a {")], "보고서 없음을 판정 불가 분모에 넣음 → 「absent outside」 1/4"),
    ("B05", RW, [(HEADC, "\tif 5*(u+k+a) > n+k {")], "보고서 없음을 판정 불가 분자에 넣음 → 「absent and late only」"),
    ("B06", RW, [(HEADC, "\tif 5*(u+k) > n+k || 5*a > n+k+a {")], "보고서 없음 줄이 판정 불가 줄을 띄움 → 「25%」 · 「absent only」"),
    ("B07", RW, [("strings.HasPrefix(c, reportAuditCodePrefix)", "c != \"\"")], "audit_ 접두 조건을 뺌(결측 전체를 코드로) → 「by code」 logic_stop_*"),
    ("B08", RW, [("\t\t\t\t\t\taddCode(reportAuditNoCode, rec.Symbol)\n", "\t\t\t\t\t\t_ = rec\n")], "「사유 기록 없음」 을 안 셈(0) → 「by code」 · 「zero docs」"),
    ("B09", RW, [("\t\t\t\t\tabsent[rec.Symbol] = true\n", "\t\t\t\t\tunread[rec.Symbol] = true\n")], "보고서 없음을 못 읽음에 넣음 → 「by code」 k · a"),
    ("B10", RW, [("\t\t\t\t\tlate[rec.Symbol] = true\n", "\t\t\t\t\tunread[rec.Symbol] = true\n")], "단계 뒤 접수를 못 읽음에 넣음 → 「by code」 k · f"),
    ("B11", RW, [("\t\t\t\t\tlate[rec.Symbol] = true\n", "\t\t\t\t\tabsent[rec.Symbol] = true\n")], "단계 뒤 접수를 보고서 없음과 합침 → 「by code」 a · f"),
    ("B12", RW, [(ABSC, "\tif 5*a > k+a {")], "보고서 없음 줄 분모에서 n 을 뺌 → 「exactly 20%」"),
    ("B13", RW, [(ABSC, "\tif 5*a > n+a {")], "보고서 없음 줄 분모에서 k 를 뺌 → 「k in denominator」"),
    ("B14", RW, [(ABSC, "\tif 5*a > n+k {")], "보고서 없음 줄 분모에서 a 를 뺌 → 「k in denominator」"),
    ("B15", RW, [(ABSC, "\tif 5*a > n+k+a+f {")], "단계 뒤 접수를 보고서 없음 줄 분모에 넣음 → 「25%」"),
    ("B16", RW, [(ABSC, "\tif 5*a >= n+k+a {")], "보고서 없음 줄 초과를 이상으로 → 「by code」 · 「exactly 20%」"),
    ("B17", RW, [(REST, '\trest := fmt.Sprintf("못 읽음 %s%s%s", miss, map[bool]string{true: fmt.Sprintf(" · 보고서 없음 %d", a)}[a > 0], map[bool]string{true: fmt.Sprintf(" · 단계 뒤 접수 %d", f)}[f > 0]) + laneBOnlyUS')], "내역 0 생략 → 「k only」 · 「u only」"),
    ("B18", RW, [("\tif k > 0 {\n\t\tvar parts", "\tif k >= 0 {\n\t\tvar parts")], "못 읽음 0 에도 빈 괄호 → 「u only」"),
    ("B19", RW, [("\t\tfor _, c := range sortedKeys(codes) {", "\t\tfor c := range codes {")], "코드 정렬 뺌 → 「by code」(맵 차례 — 5 코드라 우연히 맞을 확률 1/120)"),
    ("B20", RW, [("사유 코드(상태 결측 전체)): ", "사유 코드): ")], "연속 줄 라벨을 옛 문구로 → TestW3ca6StreakLabel"),
    ("B21", RW, [("\t\t\t\tswitch {\n\t\t\t\tcase slices.Contains(rec.Missing, reportAuditReportAbsent):", "\t\t\t\tswitch {\n\t\t\t\tcase slices.Contains(rec.Missing, \"x\"):")], "보고서 없음 글자를 못 맞춤 → 「by code」 · 「absent only」"),
]

M = M + MB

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
