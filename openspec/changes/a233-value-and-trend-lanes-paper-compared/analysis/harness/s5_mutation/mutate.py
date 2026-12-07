#!/usr/bin/env python3
# a233 S5 자기 변이 하네스 — S4 하네스(analysis/harness/s4_mutation/mutate.py)를 본으로 함.
# 패키지를 사본(tools/a233-s5-mut-<pid>/)에 떠서 변이 하나씩 넣고 시험을 돌림. 원본은 건드리지 않음 — 시작 · 끝에 원본 파일 sha256 을 재서 같음을 단언.
# 무변이 대조군이 처음 · 끝 모두 GREEN 이 아니면 멈춤(사본이 깨지면 모든 변이가 CAUGHT 로 찍힘). 빌드 실패는 CAUGHT 로 세지 않음(BUILD-FAIL).
# 각 변이의 (옛, 새) 쌍은 원본에 정확히 한 번 맞아야 적용 — 아니면 NOT_APPLIED. 한 번에 한 판(남은 사본 · 다른 판이 있으면 멈춤). 끝나면 사본 삭제.
# 시험 범위: -run '^TestDartAudit'(근거는 run() 주석). 실행: python3 -I <this> <저장소 루트> [변이 id ...]
import hashlib, os, re, shutil, signal, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-s5-mut-{os.getpid()}")
STALE_PREFIXES = ("a233-s5-mut-", "a233-s5-ab-")  # A/B 사본이 남아도 같은 패키지가 둘이 되므로 같이 거절(S5 리뷰)

F = "opendart_audit.go"
HIT_OLD = "\t\tif word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w)) {\n\t\t\treturn i\n\t\t}\n\t}\n\treturn -1\n"
CAP_OLD = ("\tr := []rune(raw[start:end])\n\tfrom := max(utf8.RuneCountInString(raw[start:wEnd])-dartAuditSentenceMax, 0)\n"
           "\treturn strings.TrimSpace(string(r[from:min(from+dartAuditSentenceMax, len(r))]))\n")
EX = "\tif strings.HasPrefix(string(rs[j:]), dartAuditQualifiedOpinion) {\n\t\treturn false\n\t}\n"
BW = '\tdartAuditNegationBefore = []string{"면제"}'
AW = '\tdartAuditNegationAfter  = []string{"아니", "없", "않"}'
LO = "\tlo := max(j-dartAuditNegationWindow, 0)"
HI = "\thi := min(i+dartAuditNegationWindow, len(rs))"
CB = "\t\tif strings.Contains(before, n) {"
CA = "\t\tif strings.Contains(after, n) {"
STOP_B = "if strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k+1] {"
STOP_A = "if strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k] {"
ORDER = '{"부적정", "비적정", dartAuditQualifiedWord, "의견거절"}'

# (id, 파일, [(옛, 새), ...], 설명)
M = [
    # --- 창 길이(D10 76 — 12자, 「한정」 포함) ---
    ("w11", F, [("const dartAuditNegationWindow = 12", "const dartAuditNegationWindow = 11")], "두 창 12 → 11"),
    ("w13", F, [("const dartAuditNegationWindow = 12", "const dartAuditNegationWindow = 13")], "두 창 12 → 13"),
    ("wb11", F, [(LO, "\tlo := max(j-(dartAuditNegationWindow-1), 0)")], "앞 창만 12 → 11"),
    ("wb13", F, [(LO, "\tlo := max(j-(dartAuditNegationWindow+1), 0)")], "앞 창만 12 → 13"),
    ("wa11", F, [(HI, "\thi := min(i+dartAuditNegationWindow-1, len(rs))")], "뒤 창만 12 → 11"),
    ("wa13", F, [(HI, "\thi := min(i+dartAuditNegationWindow+1, len(rs))")], "뒤 창만 12 → 13"),
    ("wa", F, [(HI, "\thi := min(j+dartAuditNegationWindow, len(rs))"),
               ("string(rs[lo:j]), string(rs[i:hi])", "string(rs[lo:j]), string(rs[j:hi])")], "뒤 창을 「한정」 뒤부터 12자로(다른 셈법)"),
    ("wb", F, [(LO, "\tlo := max(i-dartAuditNegationWindow, 0)")], "앞 창을 「한정」 앞 12자로(다른 셈법)"),
    # --- 창마다 보는 낱말(D10 76) ---
    ("bA", F, [(BW, '\tdartAuditNegationBefore = []string{"면제", "아니"}')], "앞 창 낱말에 「아니」 더함"),
    ("bE", F, [(BW, '\tdartAuditNegationBefore = []string{"면제", "없"}')], "앞 창 낱말에 「없」 더함"),
    ("bN", F, [(BW, '\tdartAuditNegationBefore = []string{"면제", "않"}')], "앞 창 낱말에 「않」 더함"),
    ("b0", F, [(BW, "\tdartAuditNegationBefore = []string{}")], "앞 창 낱말 「면제」 뺌"),
    ("aM", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "없", "않", "면제"}')], "뒤 창 낱말에 「면제」 더함"),
    ("a1", F, [(AW, '\tdartAuditNegationAfter  = []string{"없", "않"}')], "뒤 창 낱말 「아니」 뺌"),
    ("a2", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "않"}')], "뒤 창 낱말 「없」 뺌"),
    ("a3", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "없"}')], "뒤 창 낱말 「않」 뺌"),
    ("a5", F, [(AW, '\tdartAuditNegationAfter  = []string{"아니", "없", "않", "아닙"}')], "뒤 창 낱말에 「아닙」 더함"),
    # 맞바꿈은 한 쌍으로 — 두 쌍으로 나누면 첫 쌍이 만든 글자를 둘째 쌍이 되돌려 원본과 같아짐(첫 판에서 그렇게 SURVIVED 로 찍혔음, 아래 기록)
    ("sw", F, [(CB + "\n\t\t\treturn true\n\t\t}\n\t}\n\tfor _, n := range dartAuditNegationAfter {\n" + CA,
                "\t\tif strings.Contains(after, n) {\n\t\t\treturn true\n\t\t}\n\t}\n\tfor _, n := range dartAuditNegationAfter {\n\t\tif strings.Contains(before, n) {")],
     "앞 · 뒤 창 낱말을 맞바꿈"),
    ("u4", F, [(CB, "\t\tif strings.Contains(before, n) || strings.Contains(after, n) {"),
               (CA, "\t\tif strings.Contains(before, n) || strings.Contains(after, n) {")], "두 창이 낱말 넷을 다 봄(D10 74 동작)"),
    ("q7", F, [(CA, "\t\tif false && strings.Contains(after, n) {")], "뒤 창 부정을 안 봄"),
    ("q8", F, [(CB, "\t\tif false && strings.Contains(before, n) {")], "앞 창 부정을 안 봄"),
    # --- 「한정의견」 예외 ---
    ("x0", F, [(EX, "")], "「한정의견」 예외 삭제"),
    ("xA", F, [(EX, "\tif j < len(rs) {\n\t\treturn false\n\t}\n")], "예외를 「한정」 뒤 아무 글자로 넓힘"),
    ("x1", F, [('const dartAuditQualifiedOpinion = "의견"', 'const dartAuditQualifiedOpinion = "의"')], "예외를 「한정의」 로 넓힘"),
    ("xC", F, [(EX, "\tif strings.Contains(string(rs[j:]), dartAuditQualifiedOpinion) {\n\t\treturn false\n\t}\n")], "예외를 「한정」 뒤 어디든 「의견」 으로 넓힘"),
    ("xB", F, [(EX, ""), (CA, "\t\tif strings.Contains(after, n) && !strings.HasPrefix(string(rs[j:]), dartAuditQualifiedOpinion) {")],
     "예외를 뒤 창에만(앞 창 「면제」 는 「한정의견」 을 지움)"),
    ("xL", F, [(EX, "\tif (j == len(nl) || !nl[j]) && strings.HasPrefix(string(rs[j:]), dartAuditQualifiedOpinion) {\n\t\treturn false\n\t}\n")],
     "예외가 줄을 넘지 않음(「한정\\n의견」 은 예외 밖 — S5 리뷰가 든 생존 후보; 글 끝 「한정」 에서 nl[j] 가 범위 밖이라 j == len 을 먼저 봄)"),
    ("xF", F, [(EX, ""), (CB, "\t\tif strings.Contains(before, n) && !strings.HasPrefix(string(rs[j:]), dartAuditQualifiedOpinion) {")],
     "예외를 앞 창에만(뒤 창 부정은 「한정의견」 을 지움)"),
    # --- 문장 경계 ---
    ("pb", F, [(STOP_B, "if false {")], "앞 창 경계 끊기 삭제"),
    ("pa", F, [(STOP_A, "if false {")], "뒤 창 경계 끊기 삭제"),
    ("p3", F, [(STOP_B, "if nl[k+1] {")], "앞 창 경계에서 마침표 글자만 뺌"),
    ("p4", F, [(STOP_A, "if nl[k] {")], "뒤 창 경계에서 마침표 글자만 뺌"),
    ("nb", F, [("rs[k]) || nl[k+1] {", "rs[k]) {")], "앞 창 줄바꿈 경계 제거"),
    ("na", F, [("rs[k]) || nl[k] {", "rs[k]) {")], "뒤 창 줄바꿈 경계 제거"),
    ("q1", F, [("\t\t\tlo = k + 1\n", "\t\t\tlo = k\n")], "앞 창이 경계 글자 · 앞 줄 마지막 글자를 포함(S4 Manager 생존)"),
    ("q2", F, [("\t\t\thi = k\n", "\t\t\thi = k + 1\n")], "뒤 창이 경계 글자 · 다음 줄 첫 글자를 포함"),
    ("q3", F, [('const dartAuditLineBreaks = "\\n\\r\\v\\f\\u0085\\u2028\\u2029"', 'const dartAuditLineBreaks = "\\n\\v\\f\\u0085\\u2028\\u2029"')], "줄 경계에서 홀로 선 CR 만 뺌"),
    ("lb", F, [('const dartAuditLineBreaks = "\\n\\r\\v\\f\\u0085\\u2028\\u2029"', 'const dartAuditLineBreaks = "\\n\\r"')], "줄 경계를 \\n \\r 만으로"),
    ("fw", F, [('const dartAuditSentenceStops = ".。．" + dartAuditLineBreaks', 'const dartAuditSentenceStops = "." + dartAuditLineBreaks')], "전각 마침표를 경계에서 뺌"),
    ("q15", F, [("\tfor k := i - 1; k >= lo; k-- {", "\tfor k := i - 2; k >= lo; k-- {")], "「한정」 바로 앞 경계 글자를 못 봄"),
    ("q16", F, [("\tfor k := j; k < hi; k++ {", "\tfor k := j + 1; k < hi; k++ {")], "「한정」 바로 뒤 경계 글자를 못 봄"),
    ("nf", F, [("\t\t\tbrk = true\n", "\t\t\tbrk = false\n")], "줄바꿈 표지를 안 세움"),
    ("nr", F, [("\t\t\tbrk = false\n\t\t}", "\t\t}")], "줄바꿈 표지를 안 지움"),
    # --- 기록 낱말 순서(S4 Manager 생존 q4) · 낱말 목록 ---
    ("q4", F, [(ORDER, '{"부적정", "비적정", "의견거절", dartAuditQualifiedWord}')], "기록 낱말 순서(한정 ↔ 의견거절)"),
    ("k1", F, [(ORDER, '{"부적정", "비적정", "의견거절"}')], "비적정 낱말에서 「한정」 뺌"),
    # --- 여러 「한정」 · 다른 낱말(S4 에서 이어 옴) ---
    ("all", F, [("\tw := []rune(word)\n", "\tw := []rune(word)\n\tbare := -1\n"),
                (HIT_OLD, "\t\tif word != dartAuditQualifiedWord {\n\t\t\treturn i\n\t\t}\n\t\tif dartAuditNegated(rs, nl, i, i+len(w)) {\n"
                          "\t\t\treturn -1\n\t\t}\n\t\tif bare < 0 {\n\t\t\tbare = i\n\t\t}\n\t}\n\treturn bare\n")],
     "「하나라도 있으면 비적정」 → 「전부 부정 문맥 없어야 비적정」"),
    ("first", F, [(HIT_OLD, "\t\tif word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w)) {\n\t\t\treturn i\n\t\t}\n\t\treturn -1\n\t}\n\treturn -1\n")],
     "첫 「한정」 만 봄"),
    ("other", F, [("if word != dartAuditQualifiedWord || !dartAuditNegated(", "if !dartAuditNegated(")], "부정문 처리를 다른 비적정 낱말에도"),
    ("none", F, [("if word != dartAuditQualifiedWord || !dartAuditNegated(", "if true || !dartAuditNegated(")], "부정문 처리 끔(S3 동작)"),
    # --- 원문 문장(S4 에서 이어 옴 — 이 로트는 안 고쳤으나 같은 판에서 다시 잼) ---
    ("c0", F, [(CAP_OLD, "\treturn strings.TrimSpace(raw[start:end])\n")], "200자 상한 제거"),
    ("cs", F, [("\tfrom := max(utf8.RuneCountInString(raw[start:wEnd])-dartAuditSentenceMax, 0)", "\tfrom := 0")], "200자 뒤 낱말을 문장에 안 넣음"),
    ("sh", F, [("\ti := dartAuditHit(rs, nl, word)\n\tif i < 0 {\n\t\treturn \"\"",
                "\ti := func() int {\n\t\tif k := strings.Index(string(rs), word); k >= 0 {\n\t\t\treturn utf8.RuneCountInString(string(rs)[:k])\n\t\t}\n"
                "\t\treturn -1\n\t}()\n\t_ = nl\n\tif i < 0 {\n\t\treturn \"\"")], "문장을 첫 출현(부정 「한정」 포함)에서 자름"),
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
    # 변이는 opendart_audit.go 만 건드림. 그 심볼을 부르는 시험 파일은 opendart_audit_test.go · _s4_test.go · _s5_test.go 셋뿐이고
    # 셋의 시험 함수는 전부 TestDartAudit* 임(2026-12-08 rg 실측) — 그래서 거르기가 잡을 수 있는 시험을 빼지 않음. 비시험 호출자는 0.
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
        if int(pid) != me and any(c.endswith(b"s5_mutation/mutate.py") for c in cmd):
            sys.exit(f"another s5 mutation run is live: pid {pid}")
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
