#!/usr/bin/env python3
# a233 W3c-A6 사전 측정(Manager) — 절 경계 후보 규칙마다 판정이 바뀌는 문장을 셈. 생산 코드는 안 바꿈: HEAD 의 도구 폴더를 사본으로 풀고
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
BASE = "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) && r != '」'\n"
def stop(extra): return [(BASE, BASE.rstrip("\n") + " || " + extra + "\n")]
TERMS = "\tfor _, t := range dartAuditQualifiedTerms {\n\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditTermDenied(rs, nl, j)\n"
def cand(delim):
    exc = """\t// A6 시제품: 절이 구분자로 끝나고 바로 뒤가 옛 예외 셋이면 미발동
\te6 := j
\tfor e6 < len(rs) && !dartAuditClauseStop(rs[e6]) && !nl[e6] {
\t\te6++
\t}
\tif e6 < len(rs) && !nl[e6] && e6+1 < len(rs) && !nl[e6+1] && DELIM(rs[e6]) {
\t\ttail6 := string(rs[e6+1 : min(e6+1+4, len(rs))])
\t\tfor _, d := range dartAuditA4Denials {
\t\t\tif strings.HasPrefix(tail6, d) {
\t\t\t\treturn true
\t\t\t}
\t\t}
\t}
""".replace("DELIM(rs[e6])", "(" + delim.replace("r ", "rs[e6] ").replace("r)", "rs[e6])") + ")")
    return stop(delim) + [(TERMS, exc + TERMS)]
D3 = "r == '-' || r == '–' || r == '—' || r == ':'"
DPD = "unicode.Is(unicode.Pd, r) || r == ':'"
V = [("base", []), ("D(경계만)", stop(D3)), ("DX(경계+예외)", cand(D3)), ("DX-Pd", cand(DPD))]
inp = [s for _, s in rows] + PROBE
def show(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.removeprefix('audit_opinion_')}]"}[o]
res, tmp = {}, tempfile.mkdtemp(prefix="a6pre-")
try:
    fin = os.path.join(tmp, "in.json"); json.dump(inp, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
    for i_v, (name, reps) in enumerate(V):
        dst = os.path.join(ROOT, "tools", f"a233-a6pre-{i_v}-{os.getpid()}")
        try:
            ex = os.path.join(tmp, str(i_v)); os.mkdir(ex)
            ar = subprocess.run(["git", "-C", ROOT, "archive", "HEAD", TOOL], check=True, capture_output=True).stdout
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
print(f"모집단 {n}(표가 잘라 대조 밖 {cut}) · 탐침 {len(PROBE)} · 호스트 HEAD {HEAD0[:9]} · 후보 {[v for v, _ in V]}")
for name, _ in V[1:]:
    ch = [i for i in range(len(inp)) if res[name][i] != res["base"][i]]
    up = [i for i in ch if not fired(res["base"][i]) and fired(res[name][i])]
    dn = [i for i in ch if fired(res["base"][i]) and not fired(res[name][i])]
    pc = lambda xs: (sum(1 for i in xs if i < n), sum(1 for i in xs if i >= n))
    print(f"\n## {name}: 바뀐 줄 모집단 {pc(ch)[0]} · 탐침 {pc(ch)[1]} — 미발동→발동 {pc(up)} · 발동→미발동 {pc(dn)} · 그 밖(통과↔확인불가 등) {pc([i for i in ch if i not in up and i not in dn])}")
    for i in ch:
        tag = "↑발동" if i in up else "↓미발동" if i in dn else "  기타"
        idx = rows[i][0] if i < n else "탐침"
        print(f"{tag} {idx} {res['base'][i]} → {res[name][i]} | {json.dumps(inp[i], ensure_ascii=False)[:400]}")
print("\n## 탐침 전 판정(base → 후보별)")
for k, s in enumerate(PROBE):
    print(" | ".join(res[v][n + k] for v, _ in V), "|", json.dumps(s, ensure_ascii=False))
