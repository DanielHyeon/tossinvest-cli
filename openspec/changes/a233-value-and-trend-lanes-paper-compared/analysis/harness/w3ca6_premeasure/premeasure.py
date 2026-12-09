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
    "한정의견\n없음", "적정의견. 한정의견\n해당사항 없음", "적정의견. 감사범위는 이에 한정되지, 아니합니다", "적정의견. 책임은 이에 한정되는 것이 아니라, 그 밖의 사항을 포함합니다",
    "적정의견. 한정, 부적정, 의견거절 해당사항 없음", "적정의견. 한정·부적정·의견거절 의견 없음", "적정의견. 한정/부적정 해당 없음", "적정의견. 한정 또는 부적정 의견: 없음",
    "적정의견. 회사의 책임은 이에 한정되지 않으며, 경영진은 이를 공시합니다", "적정의견. 이에 한정되는 것은 아니며, 다음을 포함합니다", "적정의견. 이에 한정되지는, 않습니다",
    "적정의견. 한정의견, 없음", "적정의견. 한정의견(해당사항 없음)", "적정의견. 한정 (주1) 되지 않습니다", "적정의견. 감사범위가 한정되었는지: 아니오", "한정의견, 강조사항 없음",
    "적정의견. 손해배상책임 한정 — 해당사항 없음", "적정의견. 책임한정계약 체결 여부: 없음", "적정의견. 한정되지 않고, 제한되지도 않습니다",
]
BASE = "\treturn strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) && r != '」'\n"
def stop(extra): return [(BASE, BASE.rstrip("\n") + " || " + extra + "\n")]
NL = [("\tif from < 0 {\n\t\treturn false\n\t}\n\td := string(rs[from:to])\n", "\tif from < 0 {\n\t\treturn false\n\t}\n\tfor k := j; k < to; k++ {\n\t\tif nl[k] {\n\t\t\treturn false\n\t\t}\n\t}\n\td := string(rs[from:to])\n")]
D = "unicode.Is(unicode.Pd, r) || r == ':'"
V = [("base", []), ("N", NL), ("D+N", NL + stop(D)), ("DC+N", NL + stop(D + " || r == ',' || r == '、'")),
     ("C+N", NL + stop("r == ',' || r == '、'")),
     ("P+N", NL + stop("unicode.IsPunct(r) && !unicode.Is(unicode.Ps, r) && !unicode.Is(unicode.Pi, r) && r != '」'")),
     ("Pall+N", NL + stop("unicode.IsPunct(r) && r != '「' && r != '」'"))]
inp = [s for _, s in rows] + PROBE
def show(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.removeprefix('audit_opinion_')}]"}[o]
res, tmp = {}, tempfile.mkdtemp(prefix="a6pre-")
try:
    fin = os.path.join(tmp, "in.json"); json.dump(inp, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
    for name, reps in V:
        dst = os.path.join(ROOT, "tools", f"a233-a6pre-{name.replace('+','')}-{os.getpid()}")
        try:
            ex = os.path.join(tmp, name); os.mkdir(ex)
            ar = subprocess.run(["git", "-C", ROOT, "archive", "HEAD", TOOL], check=True, capture_output=True).stdout
            subprocess.run(["tar", "-x", "-C", ex], input=ar, check=True)
            shutil.move(os.path.join(ex, TOOL), dst)
            f = os.path.join(dst, "opendart_audit.go"); src = open(f, encoding="utf-8").read()
            for a, b in reps:
                assert src.count(a) == 1, (name, src.count(a), a[:50]); src = src.replace(a, b)
            open(f, "w", encoding="utf-8").write(src)
            open(os.path.join(dst, "zz_mgr_verdict_test.go"), "w", encoding="utf-8").write(GOTEST)
            fout = os.path.join(tmp, name + ".out.json")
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
