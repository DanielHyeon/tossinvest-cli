#!/usr/bin/env python3
# a233 W3c-A6 D10 96 수리 대조(로트 구현자) — Manager 하네스 w3ca6_premeasure/mgr_verify.py(로트 밖 a233 워크트리, 2026-12-09)를 그대로 베끼고 열 IMPL(작업 트리 = 수리 코드)만 더함.
# A6 · N2 열은 4bee1a81f(수리 전 로트 HEAD) 고정 — 커밋 뒤 HEAD 가 움직여도 같은 열. 걸쇠: 모든 입력에서 IMPL ≠ N2 = 0(어기면 rc 1).
# 실행: python3 -I <this> <로트 워크트리> <w3ca5c 판정표> <manager_four_items.in.json> <label-probes.in.json>
# --- 아래는 Manager 원본(첫 줄 shebang 만 위로 옮김) ---
# a233 W3c-A6 넷째 측정(Manager, D10 95 — 구분자 뒤 부정 어휘 열셋 · 원문 낱말 경계) — 절 경계 후보 규칙마다 판정이 바뀌는 문장을 셈. 생산 코드는 안 바꿈: HEAD 의 도구 폴더를 사본으로 풀고
# opendart_audit.go 에 글자열 치환(앵커 1회)만 적용해 판정 함수를 돌림. 메모리 상한 안에서, 끝나면 사본 삭제 · 호스트 status/HEAD 불변 단언.
# 실행: python3 -I <this> <호스트 워크트리> <판정표(w3ca5c)> <four-items.in.json>
import json, os, re, shutil, subprocess, sys, tempfile
ROOT, TABLE, FOUR = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
TOOL = "tools/a233-lane-paper-compare"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3ca5c_verdicts/manager_verdicts.py")
hs = open(HARN, encoding="utf-8").read()
GOTEST = hs[hs.index("GOTEST = '''") + len("GOTEST = '''"):hs.index("'''\n\ndef git")]
def git(*a): return subprocess.run(["git", "-C", ROOT, *a], check=True, capture_output=True, text=True).stdout
assert git("rev-parse", "--show-toplevel").strip() == ROOT
STATUS0, HEAD0 = git("status", "--porcelain"), git("rev-parse", "HEAD").strip()
dec, rows, cut, sec = json.JSONDecoder(), [], 0, None
for line in open(TABLE, encoding="utf-8").read().split("\n"):
    if line.startswith("## "): sec = line; continue
    if not (sec and sec.startswith("## 전체") and re.match(r"^[ *]\d{4} ", line)): continue
    pos = 6
    while line[pos] != '"': pos = line.index(" | ", pos) + 3
    s, end = dec.raw_decode(line, pos)
    if "…(len " in line[pos:end + 12] or "…(len " in s: cut += 1; continue
    rows.append((line[1:5], s))
PROBE = json.load(open(FOUR, encoding="utf-8")) + [
    "한정 - 없음", "한정 - 아님", "한정 - 해당 없음", "한정 - 해당사항 없음", "한정: 없음", "한정: 해당없음", "한정 — 해당 없음", "한정 – 없음",
    "한정의견 - 없음", "한정의견: 없음", "한정의견 — 해당 없음", "한정의견: 해당사항 없음", "한정 의견: 특기사항 없음", "한정 - 특기사항 없음",
    "한정 -\n없음", "한정\n- 없음", "한정 - 없음이 아님", "한정 - 없음. 한정의견", "한정 - 없음 - 한정", "한정(별도) - 해당 없음", "적정(연결), 한정(별도) - 해당 없음",
    "적정(연결) - 해당 없음, 한정", "의견거절 - 해당 없음", "부적정: 없음", "적정의견. 감사범위가 한정되었는지: 아니오", "적정의견. 감사범위가 한정되었는지: 아님",
    "적정의견. 책임한정계약 체결 여부: 없음", "적정의견. 손해배상책임 한정 — 해당사항 없음", "적정의견. 손해배상책임 한정 — 해당 없음",
    "K-IFRS에 따른 적정의견. 감사범위는 이에 한정되지 않습니다", "적정의견. 제3-1기 감사범위는 이에 한정되지 않습니다", "적정의견. 이에 한정되지 않으며 K-IFRS를 따릅니다",
    "적정의견. 한정되는 것은 - 아닙니다", "적정의견. 면제-한정됨", "적정의견. 한정됨-않음", "적정의견. 한정 −  없음", "적정의견. 한정 ~ 없음", "적정의견. 한정 / 없음",
    "적정의견. 이에 한정되지, 아니합니다", "적정의견. 한정의견 없음 - 특기사항 없음", "적정의견. 한정의견을 표명하지 않았습니다 - 강조사항 없음",
]
WORDS8 = ["없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당 없음", "해당없음", "해당사항 없음", "해당사항없음", "미해당"]
for w8 in WORDS8:
    for d8 in ["-", "–", "—", ":"]:
        PROBE += [f"한정 {d8} {w8}", f"적정의견. 한정 {d8} {w8}", f"한정의견 {d8} {w8}", f"적정의견. 한정의견 {d8} {w8}"]
PROBE += ["감사범위가 한정되었는지: 아니오", "손해배상책임 한정 — 해당사항 없음", "한정 - 없음이 아님", "적정의견. 한정 - 없음이 아님", "한정 - 없습니다", "적정의견. 한정 - 없습니다",
    "적정의견. 한정: 않습니다", "적정의견. 한정: 아닙니다", "한정의견: 해당사항 없음 감사인 가나회계법인", "적정의견. 한정의견: 해당사항 없음 감사인 가나회계법인", "적정의견. 한정: 없음 특기사항 없음",
    "적정의견. 한정: 없음(주1)", "적정의견. 한정: 없음, 특기사항 없음", "한정 - 강조사항 없음", "적정의견. 한정 - 강조사항 없음", "한정 - 사항 없음", "적정의견. 한정 - 미해당사항",
    "한정(별도) - 해당사항 없음", "적정의견. 한정 -\n해당사항 없음", "적정의견. 한정됨-않음", "적정의견.면제-한정됨", "한정의견: 해당사항 없음", "적정의견. 한정의견: 해당사항 없음",
    "한정 - 해당사항 없음", "적정의견. 한정 - 해당사항 없음",
    "한정: 아닙니다", "한정 - 않습니다", "적정의견. 한정 - 없습니다만 한정의견", "적정의견. 한정 - 아닙니다만", "적정의견. 한정: 않습니다만", "적정의견. 한정 - 없습니다 특기사항 없음",
    "적정의견. 한정 - 강조사항 아님", "한정 - 강조사항 아님", "적정의견. 한정 - 특기사항 없습니다", "적정의견. 한정: 않습니다.", "적정의견. 한정 - 해당없음이 아님", "적정의견. 한정 - 미해당이 아님",
    "적정의견. 한정 - 아님이 아님", "적정의견. 한정 - 않음이 아님", "적정의견. 한정 - 아니오라고 볼 수 없음", "적정의견. 감사범위 한정 - 아니요라고 볼 수 없음", "적정의견. 한정 - 해당사항없음이 아님",
    "적정의견. 한정: 아닙니다. 다만 한정의견", "한정의견: 아닙니다", "적정의견. 한정의견 - 없습니다", "적정의견. 한정의견: 않습니다"]
BASE = "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) && r != '」'\n"
def stop(extra): return [(BASE, BASE.rstrip("\n") + " || " + extra + "\n")]
TERMS = "\tfor _, t := range dartAuditQualifiedTerms {\n\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditTermDenied(rs, nl, j)\n"
def cand(delim, bound):
    exc = """\t// A6 시제품: 절이 구분자로 끝나고 바로 뒤가 옛 예외 셋이면 미발동
\te6 := j
\tfor e6 < len(rs) && !dartAuditClauseStop(rs[e6]) && !nl[e6] {
\t\te6++
\t}
\tif e6 < len(rs) && !nl[e6] && e6+1 < len(rs) && !nl[e6+1] && DELIM(rs[e6]) {
\t\ttail6 := string(rs[e6+1 : min(e6+1+6, len(rs))])
\t\tfor _, d := range []string{"해당사항없음", "해당없음", "미해당", "아니오", "아니요", "없습니다", "아닙니다", "않습니다", "없음", "아님", "않음"} {
\t\t\tif k6 := e6 + 1 + utf8.RuneCountInString(d); strings.HasPrefix(tail6, d) && (BOUND) {
\t\t\t\treturn true
\t\t\t}
\t\t}
\t}
""".replace("DELIM(rs[e6])", "(" + delim.replace("r ", "rs[e6] ").replace("r)", "rs[e6])") + ")").replace("BOUND", bound)
    return stop(delim) + [(TERMS, exc + TERMS)]
D3 = "r == '-' || r == '–' || r == '—' || r == ':'"
DPD = "unicode.Is(unicode.Pd, r) || r == ':'"
STRIPRET = "\treturn dartAuditDropGloss(rs, at, nl)\n}\n"
W3X = [(STRIPRET, "\trs, at, nl = dartAuditDropGloss(rs, at, nl)\n\ta6raw, a6at = raw, at\n\treturn rs, at, nl\n}\n\nvar a6raw string\nvar a6at []int\n\nfunc a6space(k int) bool {\n\treturn strings.ContainsFunc(a6raw[a6at[k-1]:a6at[k]], unicode.IsSpace)\n}\n")]
N2OLD = "\tif dartAuditDelimDenied(rs, nl, sp, after.end) {\n\t\treturn true\n\t}\n\tfor _, t := range dartAuditQualifiedTerms {\n"
N2NEW = "\tif a6n2(rs, nl, sp, j, rest, after.end) {\n\t\treturn true\n\t}\n\tfor _, t := range dartAuditQualifiedTerms {\n"
N2FN = """
// N2 시제품: 용어 꼴(「한정의견」 · 「한정감사의견」)은 용어(+조사 하나) 바로 뒤 구분자일 때만 예외, 그 밖 꼴은 A6 그대로(절 끝 구분자)
func a6n2(rs []rune, nl, sp []bool, j int, rest string, end int) bool {
	for _, t := range dartAuditQualifiedTerms {
		if strings.HasPrefix(rest, t) {
			e := j + utf8.RuneCountInString(t)
			if dartAuditDelimDenied(rs, nl, sp, e) {
				return true
			}
			return e < len(rs) && slices.Contains(dartAuditQualifiedParticles, string(rs[e])) && dartAuditDelimDenied(rs, nl, sp, e+1)
		}
	}
	return dartAuditDelimDenied(rs, nl, sp, end)
}
"""
N2 = [(N2OLD, N2NEW), ("\nfunc dartAuditClauseStop(r rune) bool {", N2FN + "\nfunc dartAuditClauseStop(r rune) bool {")]
V = [("base", "8077e5c80", []), ("X3", "8077e5c80", cand(D3, "k6 == len(rs) || nl[k6] || !unicode.IsLetter(rs[k6]) || a6space(k6)") + W3X), ("A6", "4bee1a81f", []), ("N2", "4bee1a81f", N2), ("IMPL", None, [])]
LABEL = json.load(open(sys.argv[4], encoding="utf-8"))
NP = len(PROBE)
PROBE = PROBE + [s for s in LABEL if s not in PROBE]
inp = [s for _, s in rows] + PROBE
def show(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.removeprefix('audit_opinion_')}]"}[o]
res, tmp = {}, tempfile.mkdtemp(prefix="a6pre-")
try:
    fin = os.path.join(tmp, "in.json"); json.dump(inp, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
    for i_v, (name, ref, reps) in enumerate(V):
        dst = os.path.join(ROOT, "tools", f"a233-a6pre-{i_v}-{os.getpid()}")
        try:
            ex = os.path.join(tmp, str(i_v)); os.mkdir(ex)
            if ref is None:  # IMPL: 작업 트리 도구 폴더 사본
                shutil.copytree(os.path.join(ROOT, TOOL), dst)
            else:
                ar = subprocess.run(["git", "-C", ROOT, "archive", ref, TOOL], check=True, capture_output=True).stdout
                subprocess.run(["tar", "-x", "-C", ex], input=ar, check=True)
                shutil.move(os.path.join(ex, TOOL), dst)
            f = os.path.join(dst, "opendart_audit.go"); src = open(f, encoding="utf-8").read()
            for a, b in reps:
                assert src.count(a) == 1, (name, src.count(a), a[:50]); src = src.replace(a, b)
            open(f, "w", encoding="utf-8").write(src)
            open(os.path.join(dst, "zz_mgr_verdict_test.go"), "w", encoding="utf-8").write(GOTEST)
            fout = os.path.join(tmp, str(i_v) + ".out.json")
            p = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", "^TestZZMgrVerdicts$", "."], cwd=dst,
                               env={**os.environ, "MGR_IN": fin, "MGR_OUT": fout}, capture_output=True, text=True, timeout=900)
            if p.returncode != 0 or not os.path.exists(fout): sys.exit(f"[{name}] go test rc {p.returncode}\n{(p.stdout + p.stderr)[-3000:]}")
            res[name] = [show(v) for v in json.load(open(fout, encoding="utf-8"))]
        finally:
            shutil.rmtree(dst, ignore_errors=True)
finally:
    shutil.rmtree(tmp, ignore_errors=True)
assert git("status", "--porcelain") == STATUS0 and git("rev-parse", "HEAD").strip() == HEAD0, "host changed"
n = len(rows); fired = lambda v: v.startswith("비적정")
print(f"모집단 {n}(표가 잘라 대조 밖 {cut}) · 넷째 측정 탐침 {NP} · 덧붙인 라벨 탐침 {len(PROBE) - NP} · 호스트 HEAD {HEAD0[:9]} · 열 {[v[0] for v in V]}")
d = [i for i in range(n + NP) if res["A6"][i] != res["X3"][i]]
print(f"\n## ① 넷째 측정 입력(모집단 {n} + 탐침 {NP})에서 A6(구현) ≠ X3(시제품): {len(d)}")
for i in d: print("  ", res["base"][i], "|", res["X3"][i], "|", res["A6"][i], "|", json.dumps(inp[i], ensure_ascii=False)[:300])
for name in ["A6", "N2"]:
    ch = [i for i in range(len(inp)) if res[name][i] != res["base"][i]]
    up = [i for i in ch if not fired(res["base"][i]) and fired(res[name][i])]
    dn = [i for i in ch if fired(res["base"][i]) and not fired(res[name][i])]
    pc = lambda xs: (sum(1 for i in xs if i < n), sum(1 for i in xs if n <= i < n + NP), sum(1 for i in xs if i >= n + NP))
    print(f"\n## {name} 대 base: (모집단, 넷째 탐침, 라벨 탐침) 미발동→발동 {pc(up)} · 발동→미발동 {pc(dn)} · 그 밖 {pc([i for i in ch if i not in up and i not in dn])}")
    for i in [x for x in ch if x < n]:
        print("  모집단", rows[i][0], res["base"][i], "→", res[name][i], "|", json.dumps(inp[i], ensure_ascii=False)[:300])
    for i in [x for x in dn if x >= n]:
        print("  ↓미발동", res["base"][i], "→", res[name][i], "|", json.dumps(inp[i], ensure_ascii=False))
d2 = [i for i in range(len(inp)) if res["N2"][i] != res["A6"][i]]
print(f"\n## N2 ≠ A6 전체 {len(d2)}(모집단 {sum(1 for i in d2 if i < n)})")
for i in d2: print("  ", res["base"][i], "|", res["A6"][i], "|", res["N2"][i], "|", json.dumps(inp[i], ensure_ascii=False))
print("\n## 라벨 탐침 전 판정(base | A6 | N2)")
for k in range(NP, len(PROBE)): print(" | ".join(res[v][n + k] for v in ["base", "A6", "N2"]), "|", json.dumps(PROBE[k], ensure_ascii=False))
# --- IMPL 열(로트 구현자 추가) ---
di = [i for i in range(len(inp)) if res["IMPL"][i] != res["N2"][i]]
print(f"\n## 걸쇠: 모든 입력(모집단 {n} + 넷째 탐침 {NP} + 라벨 탐침 {len(PROBE) - NP})에서 IMPL ≠ N2: {len(di)}  ← 0 이어야 함")
for i in di: print("  ", res["base"][i], "|", res["A6"][i], "|", res["N2"][i], "|", res["IMPL"][i], "|", json.dumps(inp[i], ensure_ascii=False))
da = [i for i in range(len(inp)) if res["IMPL"][i] != res["A6"][i]]
print(f"\n## IMPL ≠ A6(4bee1a81f) 전체 {len(da)}(모집단 {sum(1 for i in da if i < n)} · 넷째 탐침 {sum(1 for i in da if n <= i < n + NP)}) — base | A6 | IMPL | 원문 전체")
for i in da: print("  ", res["base"][i], "|", res["A6"][i], "|", res["IMPL"][i], "|", json.dumps(inp[i], ensure_ascii=False))
sys.exit(1 if di else 0)
