#!/usr/bin/env python3
# a233 S4 자기 변이 하네스 — 패키지를 사본(tools/a233-s4-mut-<pid>/)에 떠서 변이 하나씩 넣고 스위트 전체를 돌림(W2b 하네스와 같은 틀).
# 무변이 대조군이 GREEN 이 아니면 멈춤(사본이 깨지면 모든 변이가 CAUGHT 로 찍힘).
# 빌드 실패는 CAUGHT 로 세지 않음. 각 변이의 (옛, 새) 쌍은 정확히 한 곳에만 맞아야 함(아니면 하네스 오류로 멈춤).
# 시험 범위: -run '^TestDartAudit'(근거는 run() 주석). 실행: python3 -I <this> <저장소 루트> [변이 id ...]   (저장소 루트는 인자로 받음 — 절대경로를 박지 않음)
import os, re, shutil, signal, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-s4-mut-{os.getpid()}")
STALE_PREFIX = "a233-s4-mut-"

F = "opendart_audit.go"
HIT_OLD = "\t\tif word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w)) {\n\t\t\treturn i\n\t\t}\n\t}\n\treturn -1\n"
CAP_OLD = ("\tr := []rune(raw[start:end])\n\tfrom := max(utf8.RuneCountInString(raw[start:wEnd])-dartAuditSentenceMax, 0)\n"
           "\treturn strings.TrimSpace(string(r[from:min(from+dartAuditSentenceMax, len(r))]))\n")

# (id, 파일, [(옛, 새), ...], 설명 — 잡아야 하는 시험)
M = [
    # --- 창 크기 · 셈법 ---
    ("w9", F, [("const dartAuditNegationWindow = 10", "const dartAuditNegationWindow = 9")], "창 10 → 9 → 10자째 경계 시험"),
    ("w11", F, [("const dartAuditNegationWindow = 10", "const dartAuditNegationWindow = 11")], "창 10 → 11 → 11자째 경계 시험"),
    ("wa", F, [("\thi := min(i+dartAuditNegationWindow, len(rs))", "\thi := min(j+dartAuditNegationWindow, len(rs))"),
               ("string(rs[lo:j]), string(rs[i:hi])", "string(rs[lo:j]), string(rs[j:hi])")],
     "뒤 창을 「한정」 뒤부터 10자로(다른 셈법) → 「한정되는것으로해석되지않습니다」 시험"),
    ("wb", F, [("\tlo := max(j-dartAuditNegationWindow, 0)", "\tlo := max(i-dartAuditNegationWindow, 0)")],
     "앞 창을 「한정」 앞 10자로(다른 셈법) → 앞 11자째 시험"),
    # --- 마침표 경계 ---
    ("p1", F, [("if strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k+1] {", "if false && (strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k+1]) {")],
     "앞 창 경계 전부 제거 → 「없었습니다.」 시험"),
    ("p2", F, [("if strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k] {", "if false && (strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k]) {")],
     "뒤 창 경계 전부 제거 → 「한정.않」 시험"),
    ("p3", F, [("if strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k+1] {", "if nl[k+1] {")],
     "앞 창 경계에서 마침표 글자만 뺌 → 「없었습니다.」 시험"),
    ("p4", F, [("if strings.ContainsRune(dartAuditSentenceStops, rs[k]) || nl[k] {", "if nl[k] {")],
     "뒤 창 경계에서 마침표 글자만 뺌 → 「한정.않」 시험"),
    ("nb", F, [("rs[k]) || nl[k+1] {", "rs[k]) {")], "앞 창 줄바꿈 경계 제거(리뷰 수리 전) → 「특기사항 없음」 시험"),
    ("na", F, [("rs[k]) || nl[k] {", "rs[k]) {")], "뒤 창 줄바꿈 경계 제거(리뷰 수리 전) → 「이상 없음」 시험"),
    ("nf", F, [("\t\t\tbrk = true\n", "\t\t\tbrk = false\n")], "줄바꿈 표지를 안 세움 → 줄바꿈 시험"),
    ("nr", F, [("\t\t\tbrk = false\n\t\t}", "\t\t}")], "줄바꿈 표지를 안 지움(뒤 글자 전부 줄 첫 글자) → 창 시험"),
    ("lb", F, [('const dartAuditLineBreaks = "\\n\\r\\v\\f\\u0085\\u2028\\u2029"', 'const dartAuditLineBreaks = "\\n\\r"')],
     "줄 경계를 \\n \\r 만으로(리뷰 2차 수리 전) → 유니코드 줄 구분 시험"),
    ("fw", F, [('const dartAuditSentenceStops = ".。．" + dartAuditLineBreaks', 'const dartAuditSentenceStops = "." + dartAuditLineBreaks')],
     "전각 마침표를 경계에서 뺌(리뷰 수리 전) → 「．」 · 「。」 시험"),
    ("k1", F, [('{"부적정", "비적정", dartAuditQualifiedWord, "의견거절"}', '{"부적정", "비적정", "의견거절"}')],
     "비적정 낱말에서 「한정」 뺌 → 한정 시험"),
    # --- 부정 낱말 넷 ---
    ("n1", F, [('{"아니", "없", "않", "면제"}', '{"없", "않", "면제"}')], "부정 낱말 「아니」 뺌"),
    ("n2", F, [('{"아니", "없", "않", "면제"}', '{"아니", "않", "면제"}')], "부정 낱말 「없」 뺌"),
    ("n3", F, [('{"아니", "없", "않", "면제"}', '{"아니", "없", "면제"}')], "부정 낱말 「않」 뺌"),
    ("n4", F, [('{"아니", "없", "않", "면제"}', '{"아니", "없", "않"}')], "부정 낱말 「면제」 뺌"),
    ("n5", F, [('{"아니", "없", "않", "면제"}', '{"아니", "없", "않", "면제", "아닙"}')], "부정 낱말 「아닙」 더함 → 「아닙니다」 시험"),
    # --- 여러 「한정」 · 다른 낱말 ---
    ("all", F, [("\tw := []rune(word)\n", "\tw := []rune(word)\n\tbare := -1\n"),
                (HIT_OLD, "\t\tif word != dartAuditQualifiedWord {\n\t\t\treturn i\n\t\t}\n\t\tif dartAuditNegated(rs, nl, i, i+len(w)) {\n"
                          "\t\t\treturn -1\n\t\t}\n\t\tif bare < 0 {\n\t\t\tbare = i\n\t\t}\n\t}\n\treturn bare\n")],
     "「하나라도 있으면 비적정」 → 「전부 부정 문맥 없어야 비적정」 → 혼재 시험"),
    ("first", F, [(HIT_OLD, "\t\tif word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w)) {\n\t\t\treturn i\n\t\t}\n\t\treturn -1\n\t}\n\treturn -1\n")],
     "첫 「한정」 만 봄 → 부정 + 진짜 혼재 시험"),
    ("other", F, [("if word != dartAuditQualifiedWord || !dartAuditNegated(", "if !dartAuditNegated(")],
     "부정문 처리를 다른 비적정 낱말에도 → 부적정 · 비적정 · 의견거절 시험"),
    ("none", F, [("if word != dartAuditQualifiedWord || !dartAuditNegated(", "if true || !dartAuditNegated(")],
     "부정문 처리 끔(S3 동작) → 제외 시험"),
    # --- 원문 문장 ---
    ("c0", F, [(CAP_OLD, "\treturn strings.TrimSpace(raw[start:end])\n")], "200자 상한 제거 → 긴 문장 시험"),
    ("cb", F, [(CAP_OLD, "\tfrom := max(wEnd-start-dartAuditSentenceMax, 0)\n"
                         "\treturn strings.TrimSpace(raw[start:end][from:min(from+dartAuditSentenceMax, end-start)])\n")],
     "상한을 바이트 기준으로 → 긴 문장 시험"),
    ("cs", F, [("\tfrom := max(utf8.RuneCountInString(raw[start:wEnd])-dartAuditSentenceMax, 0)", "\tfrom := 0")],
     "200자 뒤 낱말을 문장에 안 넣음 → 뒤 낱말 시험"),
    ("sb", F, [("strings.LastIndexAny(raw[:wStart], dartAuditSentenceStops)", 'strings.LastIndexAny(raw[:wStart], ".")')], "문장 앞 경계에서 줄바꿈 · 전각 뺌"),
    ("sa", F, [("strings.IndexAny(raw[wEnd:], dartAuditSentenceStops)", 'strings.IndexAny(raw[wEnd:], ".")')], "문장 뒤 경계에서 줄바꿈 · 전각 뺌"),
    ("sp", F, [("strings.LastIndexAny(raw[:wStart], dartAuditSentenceStops)", 'strings.LastIndexAny(raw[:wStart], "\\n")'),
               ("strings.IndexAny(raw[wEnd:], dartAuditSentenceStops)", 'strings.IndexAny(raw[wEnd:], "\\n")')], "문장 경계에서 마침표 뺌"),
    ("s1", F, [("start = k + n", "start = k + 1 + 0*n")], "문장 시작을 경계 +1 바이트로(리뷰 수리 전) → 전각 마침표 문장 시험"),
    ("sh", F, [("\ti := dartAuditHit(rs, nl, word)\n\tif i < 0 {\n\t\treturn \"\"",
                "\ti := func() int {\n\t\tif k := strings.Index(string(rs), word); k >= 0 {\n\t\t\treturn utf8.RuneCountInString(string(rs)[:k])\n\t\t}\n"
                "\t\treturn -1\n\t}()\n\t_ = nl\n\tif i < 0 {\n\t\treturn \"\"")],
     "문장을 첫 출현(부정 「한정」 포함)에서 자름 → 진짜 쪽 문장 시험"),
    ("sv", F, [("\t\t\tv.OpinionSentence = dartAuditSentence(*r.Opinion, word)\n", "")], "판정 값에 문장 안 남김"),
    # --- S3 Manager 생존 g3 · g4 재측정 + S3 g1 ---
    ("g1", F, [("\t\tcase !unicode.IsSpace(r):", "\t\tcase r != ' ' || unicode.IsSpace(0):")], "공백 제거를 띄어쓰기만(S3 g1 — 탭 등 줄 경계 아닌 공백을 남김; IsSpace(0) 은 import 유지용 false)"),
    ("g3", F, [("\tif strings.Contains(string(rs), dartAuditCleanWord) {", "\tif s := string(rs); s == \"적정\" || s == \"적정의견\" {")],
     "통과를 정확 두 꼴로(S3 g3)"),
    ("g4", F, [("\t\tif !strings.Contains(r.Period, dartAuditCurrentMark) {", "\t\tif !strings.HasSuffix(r.Period, dartAuditCurrentMark) {")],
     "당기 표지 접미 일치(S3 g4)"),
]

def fresh():
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)


def applies(m, src):
    # 각 (옛, 새) 쌍이 원본에 정확히 한 번 맞아야 적용 — 아니면 NOT_APPLIED(변이가 대상에 안 닿음)
    return all(src.count(old) == 1 for old, _ in m[2])


def apply(m):
    p = os.path.join(MUT, m[1])
    src = open(p, encoding="utf-8").read()
    for old, new in m[2]:
        src = src.replace(old, new, 1)
    open(p, "w", encoding="utf-8").write(src)


def run():
    # 변이는 opendart_audit.go 만 건드리고, 그 심볼을 부르는 시험 파일은 opendart_audit_test.go · opendart_audit_s4_test.go 뿐이며
    # 둘의 시험 함수는 전부 TestDartAudit* 임(2026-12-08 rg 실측) — 그래서 거르기는 잡을 수 있는 시험을 빼지 않음.
    # 패키지 전체는 여전히 컴파일됨(빌드 실패는 BUILD-FAIL). 전체 스위트가 병행 부하에서 판당 ~150초라 거름.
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
        # 실패한 시험도 panic 도 없는 비정상 종료(디스크 · 툴체인 · vet 오류)는 CAUGHT 로 세지 않음 — 하네스를 멈춤(S4 리뷰)
        sys.exit("ERROR: go test failed without a failing test or panic:\n" + out[-2000:])
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else [])


def main():
    only = set(sys.argv[2:])
    # 한 번에 한 판 — 남은 사본이나 다른 이 하네스 프로세스가 있으면 멈춤
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith(STALE_PREFIX)]
    if stale:
        sys.exit(f"stale mutation copies under tools/: {stale} — remove them first")
    me = os.getpid()
    for pid in filter(str.isdigit, os.listdir("/proc")):
        try:
            cmd = open(f"/proc/{pid}/cmdline", "rb").read().split(b"\0")
        except OSError:
            continue
        if int(pid) != me and any(c.endswith(b"s4_mutation/mutate.py") for c in cmd):
            sys.exit(f"another s4 mutation run is live: pid {pid}")
    # SIGTERM 으로 멈춰도 finally 가 돌아 사본이 지워지게 함(S4 리뷰 — 처음 판은 SIGTERM 에 사본을 남겼음)
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))
    try:
        run_all(only)
    finally:
        shutil.rmtree(MUT, ignore_errors=True)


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
