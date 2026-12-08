#!/usr/bin/env python3
# a233 S6 자기 변이 하네스 — S5 하네스(analysis/harness/s5_mutation/mutate.py)를 본으로 함(실행 틀은 그대로, 변이 표만 S6 코드에 맞춤).
# 패키지를 사본(tools/a233-s6-mut-<pid>/)에 떠서 변이 하나씩 넣고 시험을 돌림. 원본은 건드리지 않음 — 시작 · 끝에 원본 파일 sha256 을 재서 같음을 단언.
# 무변이 대조군이 처음 · 끝 모두 GREEN 이 아니면 멈춤(사본이 깨지면 모든 변이가 CAUGHT 로 찍힘). 빌드 실패는 CAUGHT 로 세지 않음(BUILD-FAIL).
# 각 변이의 (옛, 새) 쌍은 원본에 정확히 한 번 맞아야 적용 — 아니면 NOT_APPLIED. 한 번에 한 판(남은 사본 · 다른 판이 있으면 멈춤). 끝나면 사본 삭제.
# 시험 범위: -run '^TestDartAudit'(근거는 run() 주석). 실행: python3 -I <this> <저장소 루트> [변이 id ...]
import hashlib, os, re, shutil, signal, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-s6-mut-{os.getpid()}")
STALE_PREFIXES = ("a233-s6-mut-", "a233-s6-ab-", "a233-s5-mut-", "a233-s5-ab-")  # A/B 사본이 남아도 같은 패키지가 둘이 되므로 같이 거절

F = "opendart_audit.go"
STOPS = 'const dartAuditSentenceStops = ".。．｡" + dartAuditLineBreaks'
PE = "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r)"
AE_HI = "\thi := min(i+dartAuditNegationWindow, len(rs))"
AE_STOP = "\t\tif dartAuditClauseStop(rs[k]) || nl[k] {"
BE_STOP = "\t\tif dartAuditClauseStop(rs[k]) || nl[k+1] {"
LO = "\tlo := max(j-dartAuditNegationWindow, 0)"
NORM = "\t\tfor _, r := range norm.NFKC.String(raw[p : p+n]) {"
SEG = "\t\tn := norm.NFKC.NextBoundaryInString(raw[p:], true)"
CF = "case !unicode.IsSpace(r) && !dartAuditInvisible(r):"
INV = "\treturn unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || unicode.Is(unicode.Variation_Selector, r)"
REST = "\trest := string(rs[j:min(j+dartAuditNegationWindow, len(rs))])"
SC = "\tfor _, s := range dartAuditQualifiedScopes {\n\t\tif strings.HasPrefix(rest, s) {\n\t\t\treturn false\n\t\t}\n\t}\n"
TM = "\tfor _, t := range dartAuditQualifiedTerms {\n\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditAny(after, dartAuditTermNegation)\n\t\t}\n\t}\n"
TERMS = 'var dartAuditQualifiedTerms = []string{"의견", "감사의견"}'
TNEG = 'var dartAuditTermNegation = []string{"아님"}'
SCOPES = 'var dartAuditQualifiedScopes = []string{"(별도)", "(연결)"}'
CNEG = 'var dartAuditCleanNegation = []string{"아니", "아님", "거절"}'
BW = '\tdartAuditNegationBefore = []string{"면제"}'
AW = '\tdartAuditNegationAfter  = []string{"아니", "없", "않"}'
RET = "\treturn dartAuditAny(string(rs[lo:j]), dartAuditNegationBefore) || dartAuditAny(after, dartAuditNegationAfter)"
CD = "\t\tif string(rs[i:i+len(w)]) == dartAuditCleanWord && dartAuditAny(string(rs[i:min(i+dartAuditNegationWindow, len(rs))]), dartAuditCleanNegation) {\n\t\t\treturn true\n\t\t}\n"
CDCALL = "min(i+dartAuditNegationWindow, len(rs))]), dartAuditCleanNegation"
CLS = "\tif !strings.Contains(string(rs), dartAuditCleanWord) || dartAuditCleanDenied(rs) {"
HIT_OLD = "\t\tif word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w)) {\n\t\t\treturn i\n\t\t}\n\t}\n\treturn -1\n"
CAP_OLD = ("\tr := []rune(raw[start:end])\n\tfrom := max(utf8.RuneCountInString(raw[start:wEnd])-dartAuditSentenceMax, 0)\n"
           "\treturn strings.TrimSpace(string(r[from:min(from+dartAuditSentenceMax, len(r))]))\n")
ORDER = '{"부적정", "비적정", dartAuditQualifiedWord, "의견거절"}'

# (id, 파일, [(옛, 새), ...], 설명)
M = [
    # --- 절 경계(D10 80 — 마침표 · 「｡」 · 「。」 · 「．」 · 줄 구분 · 닫는 괄호) 종류마다 삭제 ---
    ("k.", F, [(STOPS, 'const dartAuditSentenceStops = "。．｡" + dartAuditLineBreaks')], "경계에서 「.」 뺌"),
    ("k。", F, [(STOPS, 'const dartAuditSentenceStops = ".．｡" + dartAuditLineBreaks')], "경계에서 「。」 뺌(NFKC 뒤 「｡」 도 이 글자)"),
    ("k．", F, [(STOPS, 'const dartAuditSentenceStops = ".。｡" + dartAuditLineBreaks')], "경계에서 「．」 뺌(판정은 NFKC 가 「.」 로 — 원문 문장만 다름)"),
    ("k｡", F, [(STOPS, 'const dartAuditSentenceStops = ".。．" + dartAuditLineBreaks')], "경계에서 「｡」 뺌(판정은 NFKC 가 「。」 로 — 원문 문장만 다름)"),
    ("kPe", F, [(PE, "\treturn strings.ContainsRune(dartAuditSentenceStops, r)")], "닫는 괄호 경계 삭제"),
    ("kPe)", F, [(PE, "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || r == ')'")], "닫는 괄호를 「)」 하나로 좁힘"),
    ("kPs", F, [(PE, "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) || unicode.Is(unicode.Ps, r)")], "여는 괄호도 경계로 넓힘"),
    ("kPo", F, [(PE, "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) || r == ',' || r == '-'")], "쉼표 · 하이픈도 경계로(D10 80 이 아니라고 함)"),
    ("knA", F, [(AE_STOP, "\t\tif dartAuditClauseStop(rs[k]) {")], "뒤 창(한정 · 적정) 줄바꿈 경계 제거"),
    ("knB", F, [(BE_STOP, "\t\tif dartAuditClauseStop(rs[k]) {")], "앞 창 줄바꿈 경계 제거"),
    ("ksA", F, [(AE_STOP, "\t\tif nl[k] {")], "뒤 창 경계 글자 삭제(줄바꿈만)"),
    ("ksB", F, [(BE_STOP, "\t\tif nl[k+1] {")], "앞 창 경계 글자 삭제(줄바꿈만)"),
    ("kAPe", F, [(AE_STOP, "\t\tif strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k] {")], "뒤 창만 닫는 괄호를 안 봄"),
    ("kBPe", F, [(BE_STOP, "\t\tif strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k+1] {")], "앞 창만 닫는 괄호를 안 봄"),
    ("q1", F, [("\t\t\tlo = k + 1\n", "\t\t\tlo = k\n")], "앞 창이 경계 글자 · 앞 줄 마지막 글자를 포함"),
    ("q2", F, [("\t\t\treturn k\n", "\t\t\treturn k + 1\n")], "뒤 창이 경계 글자 · 다음 줄 첫 글자를 포함"),
    ("q15", F, [("\tfor k := i - 1; k >= lo; k-- {", "\tfor k := i - 2; k >= lo; k-- {")], "「한정」 바로 앞 경계 글자를 못 봄"),
    ("q16", F, [("\tfor k := j; k < hi; k++ {", "\tfor k := j + 1; k < hi; k++ {")], "낱말 바로 뒤 경계 글자를 못 봄"),
    ("lb", F, [('const dartAuditLineBreaks = "\\n\\r\\v\\f\\u0085\\u2028\\u2029"', 'const dartAuditLineBreaks = "\\n\\r"')], "줄 경계를 \\n \\r 만으로"),
    # --- 창 길이 12 ±1 ---
    ("w11", F, [("const dartAuditNegationWindow = 12", "const dartAuditNegationWindow = 11")], "모든 창 12 → 11"),
    ("w13", F, [("const dartAuditNegationWindow = 12", "const dartAuditNegationWindow = 13")], "모든 창 12 → 13"),
    ("wa11", F, [(AE_HI, "\thi := min(i+dartAuditNegationWindow-1, len(rs))")], "뒤 창(한정 · 적정) 12 → 11"),
    ("wa13", F, [(AE_HI, "\thi := min(i+dartAuditNegationWindow+1, len(rs))")], "뒤 창(한정 · 적정) 12 → 13"),
    ("wb11", F, [(LO, "\tlo := max(j-(dartAuditNegationWindow-1), 0)")], "앞 창 12 → 11"),
    ("wb13", F, [(LO, "\tlo := max(j-(dartAuditNegationWindow+1), 0)")], "앞 창 12 → 13"),
    ("wc11", F, [(CDCALL, "min(i+dartAuditNegationWindow-1, len(rs))]), dartAuditCleanNegation")], "「적정」 창만 12 → 11"),
    ("wc13", F, [(CDCALL, "min(i+dartAuditNegationWindow+1, len(rs))]), dartAuditCleanNegation")], "「적정」 창만 12 → 13"),
    ("wcC", F, [(CDCALL, "dartAuditAfterEnd(rs, nl, i, i+len(w))]), dartAuditCleanNegation"),
                ("func dartAuditCleanDenied(rs []rune) bool {", "func dartAuditCleanDenied(rs []rune, nl []bool) bool {"),
                (CLS, CLS.replace("dartAuditCleanDenied(rs)", "dartAuditCleanDenied(rs, nl)"))],
     "「적정」 창을 절 경계에서 끊음(S6 첫 판 동작 — 리뷰가 누출로 지적)"),
    ("wcJ", F, [(CDCALL, "min(i+len(w)+dartAuditNegationWindow, len(rs))]), dartAuditCleanNegation")], "「적정」 창을 「적정」 뒤부터 12자로(다른 셈법)"),
    # --- NFKC · 서식 문자 ---
    ("nf0", F, [(NORM, "\t\tfor _, r := range raw[p : p+n] {")], "NFKC 생략"),
    ("nfc", F, [(NORM, "\t\tfor _, r := range norm.NFC.String(raw[p : p+n]) {")], "NFKC 대신 NFC(호환 문자 안 바꿈)"),
    ("nfd", F, [(NORM, "\t\tfor _, r := range norm.NFKD.String(raw[p : p+n]) {")], "NFKC 대신 NFKD(자모로 쪼갬)"),
    ("nfr", F, [(SEG, "\t\t_, n := utf8.DecodeRuneInString(raw[p:])")], "조각 대신 글자마다 정규화(분해 자모를 못 합침)"),
    ("cf0", F, [(CF, "case !unicode.IsSpace(r):")], "서식 문자(Cf) 삭제 생략"),
    ("sp0", F, [(CF, "case !unicode.Is(unicode.Cf, r):")], "공백 삭제 생략"),
    ("inv0", F, [(INV, "\treturn unicode.Is(unicode.Cf, r)")], "보이지 않는 글자를 Cf 만으로(S6 첫 판 동작)"),
    ("invO", F, [(INV, "\treturn unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Variation_Selector, r)")], "기본 무시 글자(CGJ · 한글 채움) 삭제 생략"),
    ("invV", F, [(INV, "\treturn unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r)")], "이체자 선택자 삭제 생략"),
    ("invM", F, [(INV, INV + " || unicode.Is(unicode.Mn, r)")], "결합 부호(Mn)도 지움(넓힘)"),
    ("rst", F, [(REST, "\trest := string(rs[j:])")], "표지 비교에 꼬리 전체를 씀(이차 시간 — S5 동작)"),
    ("rst3", F, [(REST, "\trest := string(rs[j:min(j+3, len(rs))])")], "표지 비교를 3자로 좁힘(4자 표지 「감사의견」 · 「(별도)」 를 못 봄)"),
    ("at0", F, [("append(at, p)", "append(at, 0)")], "원문 위치를 조각 시작으로 안 남김"),
    # --- 「한정(별도)」 · 「한정(연결)」 ---
    ("sc0", F, [(SC, "")], "연결 · 별도 꼴 규칙 삭제"),
    ("scB", F, [(SCOPES, 'var dartAuditQualifiedScopes = []string{"(별도)"}')], "꼴을 「(별도)」 만"),
    ("scL", F, [(SCOPES, 'var dartAuditQualifiedScopes = []string{"(연결)"}')], "꼴을 「(연결)」 만"),
    ("scP", F, [(SCOPES, 'var dartAuditQualifiedScopes = []string{"(별도)", "(연결)", "("}')], "꼴을 「한정(」 아무 괄호로 넓힘"),
    # --- 「한정의견」 · 「한정감사의견」 꼴 ---
    ("tm0", F, [(TM, "")], "판정 용어 꼴 갈래 삭제(일반 규칙으로)"),
    ("tmA", F, [(TM, TM.replace("return dartAuditAny(after, dartAuditTermNegation)", "return false"))], "꼴을 다시 절대 예외로(S5 동작 — 「아님」 도 못 지움)"),
    ("tmG", F, [(TERMS, 'var dartAuditQualifiedTerms = []string{"의견"}')], "꼴에서 「감사의견」 뺌"),
    ("tmO", F, [(TERMS, 'var dartAuditQualifiedTerms = []string{"감사의견"}')], "꼴에서 「의견」 뺌"),
    ("tmX", F, [(TERMS, 'var dartAuditQualifiedTerms = []string{"의견", "감사의견", "감사"}')], "꼴에 「한정감사」 더함(넓힘)"),
    ("tn0", F, [(TNEG, "var dartAuditTermNegation = []string{}")], "꼴 부정 「아님」 뺌"),
    ("tnA", F, [(TNEG, 'var dartAuditTermNegation = []string{"아님", "아니"}')], "꼴 부정에 「아니」 더함(이중 부정 「아니할 수 없」 이 지움)"),
    ("tnN", F, [(TNEG, 'var dartAuditTermNegation = []string{"아님", "않"}')], "꼴 부정에 「않」 더함"),
    ("tnE", F, [(TNEG, 'var dartAuditTermNegation = []string{"아님", "없"}')], "꼴 부정에 「없」 더함"),
    ("tnB", F, [(TM, TM.replace("return dartAuditAny(after, dartAuditTermNegation)", "return dartAuditAny(after, dartAuditTermNegation) || strings.Contains(string(rs[max(i-dartAuditNegationWindow, 0):i]), \"면제\")"))],
     "꼴도 앞 「면제」 로 지움"),
    ("tnW", F, [(TM, TM.replace("return dartAuditAny(after, dartAuditTermNegation)", "return strings.Contains(rest, \"아님\")"))], "꼴 부정 「아님」 을 창 · 절 밖까지 봄"),
    # --- 일반 「한정」 부정 낱말(S5 규칙 유지) · S5 생존 m4 ---
    ("m4", F, [(BW, '\tdartAuditNegationBefore = []string{"면"}')], "앞 창 「면제」 를 「면」 으로 넓힘(S5 Manager 생존)"),
    ("b0", F, [(BW, "\tdartAuditNegationBefore = []string{}")], "앞 창 「면제」 뺌"),
    ("bA", F, [(BW, '\tdartAuditNegationBefore = []string{"면제", "아니"}')], "앞 창에 「아니」 더함"),
    ("a1", F, [(AW, '\tdartAuditNegationAfter  = []string{"없", "않"}')], "뒤 창 「아니」 뺌"),
    ("a2", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "않"}')], "뒤 창 「없」 뺌"),
    ("a3", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "없"}')], "뒤 창 「않」 뺌"),
    ("aM", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "없", "않", "아님"}')], "뒤 창에 「아님」 더함(넓힘)"),
    ("rB", F, [(RET, "\treturn dartAuditAny(after, dartAuditNegationAfter)")], "앞 창 부정을 안 봄"),
    ("rA", F, [(RET, "\treturn dartAuditAny(string(rs[lo:j]), dartAuditNegationBefore)")], "뒤 창 부정을 안 봄"),
    # --- 「적정」 부정 → 확인 불가 ---
    ("cd0", F, [(CLS, "\tif !strings.Contains(string(rs), dartAuditCleanWord) {")], "「적정」 부정 규칙 삭제"),
    ("cdF", F, [(CD, CD.replace("\t\t\treturn true\n\t\t}\n", "\t\t\treturn true\n\t\t}\n\t\tif string(rs[i:i+len(w)]) == dartAuditCleanWord {\n\t\t\treturn false\n\t\t}\n"))], "첫 「적정」 만 봄"),
    ("cn1", F, [(CNEG, 'var dartAuditCleanNegation = []string{"아님", "거절"}')], "「적정」 부정에서 「아니」 뺌"),
    ("cn2", F, [(CNEG, 'var dartAuditCleanNegation = []string{"아니", "거절"}')], "「적정」 부정에서 「아님」 뺌"),
    ("cn3", F, [(CNEG, 'var dartAuditCleanNegation = []string{"아니", "아님"}')], "「적정」 부정에서 「거절」 뺌"),
    ("cnE", F, [(CNEG, 'var dartAuditCleanNegation = []string{"아니", "아님", "거절", "없"}')], "「적정」 부정에 「없」 더함(시험 5 오탐)"),
    ("cnN", F, [(CNEG, 'var dartAuditCleanNegation = []string{"아니", "아님", "거절", "않"}')], "「적정」 부정에 「않」 더함"),
    # --- 낱말 목록 · 여러 「한정」 · 원문 문장(S4 · S5 에서 이어 옴, 같은 판에서 다시 잼) ---
    ("q4", F, [(ORDER, '{"부적정", "비적정", "의견거절", dartAuditQualifiedWord}')], "기록 낱말 순서(한정 ↔ 의견거절)"),
    ("first", F, [(HIT_OLD, "\t\tif word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w)) {\n\t\t\treturn i\n\t\t}\n\t\treturn -1\n\t}\n\treturn -1\n")], "첫 「한정」 만 봄"),
    ("none", F, [("if word != dartAuditQualifiedWord || !dartAuditNegated(", "if true || !dartAuditNegated(")], "부정문 처리 끔"),
    ("c0", F, [(CAP_OLD, "\treturn strings.TrimSpace(raw[start:end])\n")], "200자 상한 제거"),
    ("sv", F, [("\t\t\tv.OpinionSentence = dartAuditSentence(*r.Opinion, word)\n", "")], "판정 값에 문장 안 남김"),
]


def sha(path):
    return hashlib.sha256(open(path, "rb").read()).hexdigest()


def snapshot():
    return {f: sha(os.path.join(PKG, f)) for f in sorted(os.listdir(PKG)) if f.endswith(".go")}


def fresh():
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)


def applies(m, src):
    return all(src.count(old) == 1 for old, _ in m[2])


def apply(m):
    p = os.path.join(MUT, m[1])
    orig = src = open(p, encoding="utf-8").read()
    for old, new in m[2]:
        src = src.replace(old, new, 1)
    if src == orig:
        sys.exit(f"mutation {m[0]} left the source unchanged — harness error")
    open(p, "w", encoding="utf-8").write(src)


def run():
    # 변이는 opendart_audit.go 만 건드림. 그 심볼을 부르는 시험 파일은 opendart_audit_test.go · _s4_test.go · _s5_test.go · s6_audit_clause_test.go 넷뿐이고
    # 넷의 시험 함수는 전부 TestDartAudit* 임(2026-12-08 rg 실측, S6) — 그래서 거르기가 잡을 수 있는 시험을 빼지 않음. 비시험 호출자는 0.
    # 패키지 전체는 여전히 컴파일됨(빌드 실패는 BUILD-FAIL).
    r = subprocess.run(["rtk", "proxy", "go", "test", "-count=1", "-run", "^TestDartAudit", "-v", "."], cwd=MUT,
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "[build failed]" in out or "[setup failed]" in out:
        return "BUILD-FAIL", [l for l in out.splitlines() if l.startswith("./")][:5]
    fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
    panic = re.findall(r"^panic: .*", out, re.M)
    if r.returncode == 0:
        return "SURVIVED", []
    if not fails and not panic:
        sys.exit("ERROR: go test failed without a failing test or panic:\n" + out[-2000:])
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else [])


def main():
    only = set(sys.argv[2:])
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith(STALE_PREFIXES)]
    if stale:
        sys.exit(f"stale mutation copies under tools/: {stale} — remove them first")
    me = os.getpid()
    for pid in filter(str.isdigit, os.listdir("/proc")):
        try:
            cmd = open(f"/proc/{pid}/cmdline", "rb").read().split(b"\0")
        except OSError:
            continue
        if int(pid) != me and any(c.endswith(b"s6_mutation/mutate.py") for c in cmd):
            sys.exit(f"another s6 mutation run is live: pid {pid}")
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))
    before = snapshot()
    print(f"원본 sha256 시작: {F} {before[F]} (패키지 .go {len(before)}개)", flush=True)
    try:
        run_all(only)
    finally:
        shutil.rmtree(MUT, ignore_errors=True)
        after = snapshot()
        print(f"원본 sha256 끝: {F} {after[F]} · 패키지 .go 전부 같음: {'예' if after == before else '아니오'} · 사본 남음: {os.path.exists(MUT)}", flush=True)
        if after != before:
            sys.exit("original package changed during the run")


def run_all(only):
    srcs = {f: open(os.path.join(PKG, f), encoding="utf-8").read() for f in {m[1] for m in M}}
    fresh()
    v, d = run()
    print(f"CONTROL (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("control not GREEN — stop")
    tally = {}
    for m in M:
        if only and m[0] not in only:
            continue
        if not applies(m, srcs[m[1]]):
            v, d = "NOT_APPLIED", [f"{old!r} x{srcs[m[1]].count(old)}" for old, _ in m[2] if srcs[m[1]].count(old) != 1]
        else:
            fresh()
            apply(m)
            v, d = run()
        tally[v] = tally.get(v, 0) + 1
        print(f"{m[0]} {v} | {m[3]} | {m[1]} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    fresh()
    v, d = run()
    print(f"CONTROL-END (무변이) {v} {d}", flush=True)
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())))
    if v != "SURVIVED":
        sys.exit("end control not GREEN")


main()
