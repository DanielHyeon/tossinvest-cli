#!/usr/bin/env python3
# a233 W3c-A4 Manager 독립 측정 — 구현자 판정표(w3ca4-fixture-verdicts.txt)의 다섯 열을 구현자 하네스 없이 다시 잼.
# 방법: 리비전마다 `git archive` 로 도구 폴더를 tools/a233-mgrv-<rev>-<pid>/ 에 풀고, 판정 함수만 부르는 시험 하나를 넣어 메모리 상한 cgroup 안에서 돌림.
#       문자열 모집단만 표에서 읽고(표가 자른 긴 문자열은 대조 밖), 판정은 전부 여기서 다시 냄. 끝나면 사본 삭제 · 로트 트리 git status 가 비었는지 단언.
# 실행: python3 -I <this> <로트 워크트리 루트> <판정표>
import ast, json, os, re, shutil, subprocess, sys, tempfile

ROOT, TABLE = os.path.abspath(sys.argv[1]), sys.argv[2]
TOOL = "tools/a233-lane-paper-compare"
REVS = [("d99cae19d", "d99cae19d"), ("f57b3badb", "f57b3badb"), ("eeb7b106b", "eeb7b106b"), ("A3", "68e174a96"), ("A4", "HEAD")]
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
assert git("status", "--porcelain").strip() == "", "lot tree not clean — refuse"
HEAD = git("rev-parse", "HEAD").strip()

Q = re.compile(r'"(?:[^"\\]|\\.)*"')
rows, cut, sec = [], 0, None
for line in open(TABLE, encoding="utf-8").read().split("\n"):
    if line.startswith("## "):
        sec = line
        continue
    if sec and sec.startswith("## 전체") and re.match(r"^[ *]\d{4} ", line):
        parts = line[6:].split(" | ", 5)
        m = Q.match(parts[5])
        if not m or "…(len " in parts[5][: m.end() + 1]:
            cut += 1
            continue
        rows.append((line[1:5], ast.literal_eval(m.group(0)), parts[:5]))
print(f"모집단 {len(rows)} · 표가 잘라 대조 밖 {cut} · HEAD {HEAD[:9]}")

# 사람 기대값(D10 88 아홉 줄 · D10 89 일곱 줄) — design.md 원문에서 옮김. True = 발동
EXPECT = [("한정(限定)되지 않습니다", False), ("「한정」되지 않습니다", False), ("(연결) 한정(限定)되지 않습니다", False), ("한정(개별) 강조사항 없음", True),
          ("한정(別途) 강조사항 없음", True), ("한정(별도) - 강조사항 없음", True), ("한정의견. 강조사항 없음", True), ("한정(限定) 의견", True),
          ("한정감사의견을 표명하지 않을 수 없었습니다", True),
          ("한정의견 없음", False), ("한정 의견 없음", False), ("한정의견 해당 없음", False), ("감사의견: 한정의견 아님", False),
          ("한정의견을 표명하였습니다", True), ("한정의견", True)]
# 열린 질문 · 남은 위험 탐침(실측만)
PROBE = ["한정(限定) 의견을 표명하지 않았습니다", "한정 의견을 표명하지 않았습니다", "한정의견을 내지 않음", "적정의견. 한정의견 없습니다", "적정의견. 한정의견 해당사항 없음",
         "적정의견. 한정의견 - 없음", "적정의견. 감사범위를 한정하지 아니할 수 없었습니다", "한정 - 강조사항없지않음", "적정의견.한정\n의견 없음", "적정(연결), 한정 - 해당 없음"]
GLOSS = re.compile(r"한정[ \t　]*[(（][ \t　]*限定[ \t　]*[)）]")
pop = [s for _, s, _ in rows]
plain = [GLOSS.sub("한정", s) for s in pop]
inp = pop + plain + [s for s, _ in EXPECT] + PROBE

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
assert git("status", "--porcelain").strip() == "" and git("rev-parse", "HEAD").strip() == HEAD, "lot tree changed during the run"

N = len(pop)
fire = lambda v: v.startswith("비적정")
print("## 1) 표 열과 대조(판정 · 낱말 · 사유 글자 그대로)")
for k, (name, _) in enumerate(REVS):
    bad = [(i, s, c[k], res[name][n]) for n, (i, s, c) in enumerate(rows) if c[k] != res[name][n]]
    print(f"  {name}: 어긋남 {len(bad)}/{N}")
    for b in bad[:20]:
        print("    ", b)
print("## 2) 미발동 → 발동(Manager 재측정)")
for base in ("d99cae19d", "f57b3badb", "eeb7b106b", "A3"):
    up = [(rows[n][0], pop[n], res[base][n], res["A4"][n]) for n in range(N) if not fire(res[base][n]) and fire(res["A4"][n])]
    dn = [n for n in range(N) if fire(res[base][n]) and not fire(res["A4"][n])]
    print(f"  {base} → A4: 미발동→발동 {len(up)} · 발동→미발동 {len(dn)}")
    if base in ("d99cae19d", "A3"):
        for i, s, a, b in up:
            print(f"     {i} {json.dumps(s, ensure_ascii=False)} | {a} → {b}")
print("## 3) 성질 (a): 판정(묶음) = 판정(묶음 뺀 문장), A4")
pairs = [n for n in range(N) if plain[n] != pop[n]]
off = [(pop[n], res["A4"][n], plain[n], res["A4"][N + n]) for n in pairs if res["A4"][n] != res["A4"][N + n]]
print(f"  묶음 든 문자열 {len(pairs)} · 어긋남 {len(off)}")
for o in off:
    print("    ", json.dumps(o, ensure_ascii=False))
print("## 4) 「한정」 없는 문자열 A3 → A4 변화")
nq = [n for n in range(N) if "한정" not in re.sub(r"\s", "", pop[n])]
print(f"  {len(nq)}건 중 변화 {sum(res['A3'][n] != res['A4'][n] for n in nq)}")
print("## 5) 사람 기대값 열다섯 줄(A4)")
for k, (s, want) in enumerate(EXPECT):
    v = res["A4"][2 * N + k]
    print("  ", "OK " if fire(v) == want else "BAD", v, "| 기대", "발동" if want else "미발동", "|", s)
print("## 6) 탐침(다섯 판)")
for k, s in enumerate(PROBE):
    print("  ", json.dumps(s, ensure_ascii=False), "|", " → ".join(res[name][2 * N + len(EXPECT) + k] for name, _ in REVS))
