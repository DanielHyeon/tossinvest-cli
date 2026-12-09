#!/usr/bin/env python3
# a233 W3c-A5 로트 Manager 독립 측정 — 구현자 판정표의 판정 열을 구현자 하네스 없이 다시 잼.
# 방법: 리비전마다 `git archive` 로 도구 폴더를 <호스트 워크트리>/tools/a233-mgrv-<이름>-<pid>/ 에 풀고, 판정 함수만 부르는 시험 하나를 넣어
#       메모리 상한 cgroup 안에서 돌림. 호스트는 구현자가 편집 중인 로트 트리가 아니라 Manager 의 기능 브랜치 워크트리(같은 저장소 · 같은 go.mod).
#       문자열 모집단만 표에서 읽고(표가 자른 긴 문자열은 대조 밖), 판정은 전부 여기서 다시 냄. 끝나면 사본 삭제 · 호스트 git status · HEAD 가 그대로인지 단언.
# 실행: python3 -I <this> <호스트 워크트리 루트> <판정표> <이름=리비전> [<이름=리비전> ...]   (표의 판정 열 순서와 같은 순서, 첫 열이 기준 A4)
import json, os, re, shutil, subprocess, sys, tempfile

ROOT, TABLE = os.path.abspath(sys.argv[1]), sys.argv[2]
REVS = [tuple(a.split("=", 1)) for a in sys.argv[3:]]
TOOL = "tools/a233-lane-paper-compare"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
GOTEST = '''package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestZZMgrVerdicts(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("MGR_IN"))
	if err != nil {
		t.Fatal(err)
	}
	var in []string
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	out := make([][3]string, len(in))
	for i := range in {
		s := in[i]
		o, w, r := dartAuditClassify(&s)
		out[i] = [3]string{string(o), w, r}
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("MGR_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
'''

def git(*a):
    return subprocess.run(["git", "-C", ROOT, *a], check=True, capture_output=True, text=True).stdout

assert git("rev-parse", "--show-toplevel").strip() == ROOT
STATUS0, HEAD0 = git("status", "--porcelain"), git("rev-parse", "HEAD").strip()

# 표 「## 전체」 절: ` 0000 판정 | 판정 | … | "문자열" | 자리` — 판정 열은 따옴표로 시작하지 않으므로 첫 따옴표 열이 문자열
dec = json.JSONDecoder()
rows, cut, sec = [], 0, None
for line in open(TABLE, encoding="utf-8").read().split("\n"):
    if line.startswith("## "):
        sec = line
        continue
    if not (sec and sec.startswith("## 전체") and re.match(r"^[ *]\d{4} ", line)):
        continue
    cols, pos = [], 6
    while line[pos] != '"':
        nxt = line.index(" | ", pos)
        cols.append(line[pos:nxt])
        pos = nxt + 3
    s, end = dec.raw_decode(line, pos)
    if "…(len " in line[pos:end + 12] or "…(len " in s:
        cut += 1
        continue
    rows.append((line[1:5], s, cols))
assert rows and all(len(c) == len(REVS) for _, _, c in rows), f"표 판정 열 수 ≠ 리비전 수 {len(REVS)}"
print(f"모집단 {len(rows)} · 표가 잘라 대조 밖 {cut} · 호스트 HEAD {HEAD0[:9]} · 리비전 {REVS}")

# Manager 탐침 — 구현자 표와 따로 고름. 기대: True = 마지막 리비전에서 발동, False = 미발동, None = 재기만
PROBE = [
    ("적정의견. 한정의견을 표명하지 않을 수밖에 없었습니다", True),
    ("적정의견. 한정의견을 표명하지 않았음을 부인할 수 없습니다", True),
    ("적정의견. 한정의견(연결)을 표명하지 않을 수가 없었습니다", True),
    ("적정의견. 한정의견을 내지 않을 수 없습니다", True),
    ("적정의견. 한정의견을 표명하지 아니하였습니다", True),
    ("적정의견. 한정의견을 표명하지\n않을 수가 없었습니다", True),
    ("적정의견. 한정의견을 표명하지 않을 수가 없​었습니다", True),
    ("적정의견. 한정의견을 표명하지 않았으며 강조사항 없지 않음", True),
    ("적정의견. 한정의견을 표명하지 않았습니다만 감사범위 제한이 있습니다", True),
    ("적정의견. 한정의견 없습니다만 않을 수 없", True),
    ("적정의견. 한정의견이 없습니다라는 주장은 사실이 아닙니다", True),
    ("적정의견. 한정의견 해당사항 없음은 아닙니다", True),
    ("적정의견. 한정의견을 표명하지 않았습니다. 다만 한정의견 사유가 있습니다", True),
    ("적정의견. 한정의견을 내지 않고서는 안 되었습니다", True),
    ("적정의견. 한정의견을 표명하지 않을 이유가 없었습니다", True),
    ("적정의견. 한정의견을 표명하지 않은 채 넘어갈 수 없었습니다", True),
    ("적정의견. 한정의견을 표명하지 못할 이유가 없습니다", True),
    ("한정의견을 표명하지 않았음에도 불구하고 한정 사유가 존재합니다", True),
    ("적정의견. 한정의견을 표명하지 않았습니다", False),
    ("감사의견: 적정. 한정의견을 표명하지 않음", False),
    ("적정의견. 한정의견을 표명하지 않았습니다; 특기사항 없음", False),
    ("적정의견. 한정의견을 표명하지 않았습니다 (특기사항 없음)", False),
    ("적정의견. 한정의견을 표명하지 않았습니다 - 강조사항 없음", False),
    ("적정의견. 한정의견 없습니다.", False),
    ("적정의견. 한정의견은 없습니다\n감사범위 제한 없음", False),
    ("적정의견. 한정감사의견(연결)(별도)를 내지 않았음", False),
    ("적정의견. 한정의견 해당사항 없음 / 특기사항 없음", False),
    ("적정의견. 한정(限定)의견을 표명하지 않았습니다", False),
    ("적정의견. 한정의견을 표명하지 않았습니다, 라고는 할 수 없습니다", None),
    ("적정의견. 한정의견 없습니다 — 라는 것은 아닙니다", None),
    ("적정의견. 한정의견을 표명하지 않음\n이 아님", None),
    ("적정의견. 「한정의견」을 표명하지 않았습니다", None),
    ("적정의견. 한정의견 없음을 표명하지 않을 수 없었습니다", None),
    ("적정의견. 회사의 책임은 이에 한정되지 않으며 경영진은 이를 공시하지 않을 수 없습니다", None),
    ("적정의견. 회사의 책임은 이에 한정되지 않으며 경영진은 이를 공시하지 아니할 수 없습니다", None),
    ("적정의견. 회사의 책임은 이에 한정되지 않습니다. 경영진은 이를 공시하지 아니할 수 없습니다", None),
    ("적정의견. 감사범위는 한정되지 아니하였습니다", None),
]
GLOSS = re.compile(r"한정[ \t　]*[(（][ \t　]*限定[ \t　]*[)）]")
pop = [s for _, s, _ in rows]
plain = [GLOSS.sub("한정", s) for s in pop]
inp = pop + plain + [s for s, _ in PROBE]

def show(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.removeprefix('audit_opinion_')}]"}[o]  # 표는 사유의 공통 접두를 떼고 적음

res = {}
tmp = tempfile.mkdtemp(prefix="mgrv-", dir=os.environ.get("TMPDIR"))
try:
    fin = os.path.join(tmp, "in.json")
    json.dump(inp, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
    for name, rev in REVS:
        dst = os.path.join(ROOT, "tools", f"a233-mgrv-{name}-{os.getpid()}")
        try:
            ex = os.path.join(tmp, name)
            os.mkdir(ex)
            ar = subprocess.run(["git", "-C", ROOT, "archive", rev, TOOL], check=True, capture_output=True).stdout
            subprocess.run(["tar", "-x", "-C", ex], input=ar, check=True)
            shutil.move(os.path.join(ex, TOOL), dst)
            open(os.path.join(dst, "zz_mgr_verdict_test.go"), "w", encoding="utf-8").write(GOTEST)
            fout = os.path.join(tmp, name + ".out.json")
            p = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", "^TestZZMgrVerdicts$", "."], cwd=dst,
                               env={**os.environ, "MGR_IN": fin, "MGR_OUT": fout}, capture_output=True, text=True, timeout=900)
            if p.returncode != 0 or not os.path.exists(fout):
                sys.exit(f"[{name}] go test rc {p.returncode}\n{(p.stdout + p.stderr)[-3000:]}")
            res[name] = [show(v) for v in json.load(open(fout, encoding="utf-8"))]
        finally:
            shutil.rmtree(dst, ignore_errors=True)
finally:
    shutil.rmtree(tmp, ignore_errors=True)
assert git("status", "--porcelain") == STATUS0 and git("rev-parse", "HEAD").strip() == HEAD0, "host tree changed during the run"

N, names = len(pop), [n for n, _ in REVS]
base, last = names[0], names[-1]
fire = lambda v: v.startswith("비적정")
J = lambda s: json.dumps(s if len(s) < 200 else s[:120] + f"…(len {len(s)})", ensure_ascii=False)
print("## 1) 표 열과 대조(판정 · 낱말 · 사유 글자 그대로)")
for k, name in enumerate(names):
    bad = [(i, J(s), c[k], res[name][n]) for n, (i, s, c) in enumerate(rows) if c[k] != res[name][n]]
    print(f"  {name}: 어긋남 {len(bad)}/{N}")
    for b in bad[:20]:
        print("    ", b)
print(f"## 2) {base} → {last} 미발동 → 발동(전 목록)")
up = [n for n in range(N) if not fire(res[base][n]) and fire(res[last][n])]
print(f"  {len(up)}건")
for n in up:
    print(f"     {rows[n][0]} {J(pop[n])} | " + " → ".join(res[x][n] for x in names))
print(f"## 3) {base} → {last} 발동 → 미발동(전 목록 — 뜻은 사람이 읽음)")
dn = [n for n in range(N) if fire(res[base][n]) and not fire(res[last][n])]
print(f"  {len(dn)}건")
for n in dn:
    print(f"     {rows[n][0]} {J(pop[n])} | " + " → ".join(res[x][n] for x in names))
if len(names) > 2:
    prev = names[-2]
    ch = [n for n in range(N) if res[prev][n] != res[last][n]]
    print(f"## 4) {prev} → {last} 판정이 바뀐 줄 {len(ch)}건 · 그중 새 발동인데 {base} 에서 미발동 {sum(1 for n in ch if fire(res[last][n]) and not fire(res[prev][n]) and not fire(res[base][n]))}건(0 이어야 함)")
    for n in ch:
        print(f"     {rows[n][0]} {J(pop[n])} | " + " → ".join(res[x][n] for x in names) + (" | 기준과 같음" if res[base][n] == res[last][n] else " | 기준과 다름"))
print(f"## 5) 성질 (a): 판정(묶음) = 판정(묶음 뺀 문장), {last}")
pairs = [n for n in range(N) if plain[n] != pop[n]]
off = [(J(pop[n]), res[last][n], J(plain[n]), res[last][N + n]) for n in pairs if res[last][n] != res[last][N + n]]
print(f"  묶음 든 문자열 {len(pairs)} · 어긋남 {len(off)}")
for o in off:
    print("    ", o)
print(f"## 6) 「한정」 없는 문자열 {base} → {last} 변화 · 「적정」 쪽만 바뀐 줄")
nq = [n for n in range(N) if "한정" not in re.sub(r"\s", "", pop[n])]
print(f"  「한정」 없음 {len(nq)}건 중 변화 {sum(res[base][n] != res[last][n] for n in nq)}")
print(f"  둘 다 비적정이 아닌데 판정이 다른 줄 {sum(1 for n in range(N) if not fire(res[base][n]) and not fire(res[last][n]) and res[base][n] != res[last][n])}")
print(f"## 7) Manager 탐침 {len(PROBE)}건(기대는 {last} 기준)")
for k, (s, want) in enumerate(PROBE):
    v = [res[x][2 * N + k] for x in names]
    tag = "    " if want is None else ("OK  " if fire(v[-1]) == want else "BAD ")
    mark = ("L1 " if not fire(v[0]) and fire(v[-1]) else "dn " if fire(v[0]) and not fire(v[-1]) else "   ")
    print("  ", tag, mark, J(s), "|", " → ".join(v), "" if want is None else ("| 기대 발동" if want else "| 기대 미발동"))
