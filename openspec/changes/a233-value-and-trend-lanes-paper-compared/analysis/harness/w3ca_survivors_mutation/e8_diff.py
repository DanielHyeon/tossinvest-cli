#!/usr/bin/env python3
# a233 W3c-A 생존 변이 e8(「a.dbl < d」 → 「a.dbl < 0」) 동등성 차등 측정 — 코드 논증(../../measurements/w3ca-survivors.txt)의 실측 짝.
# 판정 · 걸린 낱말 · 원문 문장은 모두 dartAuditHit(rs, nl, "한정") 의 돌려준 자리 하나에서 나옴(dartAuditClassify · dartAuditSentence) —
# 그래서 그 자리를 원본 · e8 사본에서 같은 모집단으로 구해 비교함. 양성 대조군 e7(「a.neg >= d」 → 「a.neg >= 0」)은 차이가 나야 함(아니면 계측기가 눈먼 것 — 판 무효).
# 모집단: 낱말 조각 15개로 만든 길이 0~5 의 모든 조각열(15^0 + … + 15^5 = 813,616) — 「한정」 여러 개 · 부정어 · 이중 부정 두 꼴(조각 둘로 이어짐) ·
# 선삭제 「강조사항」+「없」 · 용어 「의견」 · 범위 표지 · 앞 창 「면제」 · 절 경계(. ) 줄바꿈) · 경계 아닌 「」」 를 다 섞음.
# 사본은 tools/a233-w3cas-e8diff-<pid>-<판>/ 에만, 시험은 메모리 상한 6G cgroup 에서만, 끝나면 사본 삭제 · 원본 패키지 sha256 전후 대조.
# 실행: python3 -I <this> <저장소 루트>   (중간 출력은 저장소 루트의 형제 폴더 .scratch-w3cas/ 에 두고 판마다 지움 — 절대경로를 박지 않음)
import hashlib, os, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
SCRATCH = os.path.join(os.path.dirname(ROOT), ".scratch-w3cas")
PID = os.getpid()
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
NEG = "return a.neg >= d && a.dbl < d"
VARIANTS = [("orig", None), ("e8", "return a.neg >= d && a.dbl < 0"), ("e7", "return a.neg >= 0 && a.dbl < d")]
TOKENS = ["한정", "않", "을수없", "으면안", "아니", "없", "강조사항", "의견", "(별도)", "면제", ".", ")", "」", "\n", "가"]

TEST = r'''package main

import (
	"bufio"
	"os"
	"strconv"
	"testing"
)

func TestW3casE8Diff(t *testing.T) {
	toks := []string{%s}
	f, err := os.Create(os.Getenv("W3CAS_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	idx := make([]int, 0, 5)
	var emit func(depth int)
	emit = func(depth int) {
		s := ""
		for _, k := range idx {
			s += toks[k]
		}
		rs, _, nl := dartAuditStrip(s)
		w.WriteString(strconv.Itoa(dartAuditHit(rs, nl, dartAuditQualifiedWord)))
		w.WriteByte('\n')
		if depth == 5 {
			return
		}
		for k := range toks {
			idx = append(idx, k)
			emit(depth + 1)
			idx = idx[:len(idx)-1]
		}
	}
	emit(0)
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
'''


def digest():
    h = hashlib.sha256()
    for n in sorted(os.listdir(PKG)):
        fp = os.path.join(PKG, n)
        if os.path.isfile(fp):
            h.update(n.encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


def corpus():
    # 시험의 깊이 우선 순서와 같은 순서로 조각열을 다시 만듦(차이 예시를 문자열로 보이려고).
    out, idx = [], []
    def rec(depth):
        out.append("".join(TOKENS[k] for k in idx))
        if depth == 5:
            return
        for k in range(len(TOKENS)):
            idx.append(k); rec(depth + 1); idx.pop()
    rec(0)
    return out


def run(name, new):
    mut = os.path.join(ROOT, "tools", f"a233-w3cas-e8diff-{PID}-{name}")
    out = os.path.join(SCRATCH, f"e8diff-{PID}-{name}.txt")
    shutil.rmtree(mut, ignore_errors=True)
    shutil.copytree(PKG, mut)
    try:
        if new is not None:
            p = os.path.join(mut, "opendart_audit.go")
            s = open(p, encoding="utf-8").read()
            assert s.count(NEG) == 1, f"{name}: anchor matches {s.count(NEG)}"
            open(p, "w", encoding="utf-8").write(s.replace(NEG, new, 1))
        toks = ", ".join('"' + t.replace("\n", "\\n") + '"' for t in TOKENS)
        open(os.path.join(mut, "zz_w3cas_e8diff_test.go"), "w", encoding="utf-8").write(TEST % toks)
        r = subprocess.run(MEMCAP + ["go", "test", "-count=1", "-run", "^TestW3casE8Diff$", "."], cwd=mut,
                           env=dict(os.environ, W3CAS_OUT=out), capture_output=True, text=True, timeout=900)
        if r.returncode != 0:
            sys.exit(f"{name}: go test failed\n{r.stdout}{r.stderr}")
        return open(out, encoding="utf-8").read().split("\n")[:-1]
    finally:
        shutil.rmtree(mut, ignore_errors=True)
        if os.path.exists(out):
            os.remove(out)


def main():
    os.makedirs(SCRATCH, exist_ok=True)
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3cas-e8diff-")]
    if stale:
        sys.exit(f"stale copies: {stale}")
    start = digest()
    print(f"SOURCE sha256 {start}")
    strs = corpus()
    print(f"모집단 {len(strs)} 조각열 (조각 {len(TOKENS)}개, 길이 0~5)")
    res = {name: run(name, new) for name, new in VARIANTS}
    for name in res:
        assert len(res[name]) == len(strs), f"{name}: {len(res[name])} lines"
    fired = sum(1 for v in res["orig"] if v != "-1")
    print(f"원본: 「한정」 발동 {fired} / {len(strs)}")
    for name in ("e8", "e7"):
        diff = [i for i, (a, b) in enumerate(zip(res["orig"], res[name])) if a != b]
        print(f"{name}: 원본과 다른 자리 {len(diff)}")
        for i in diff[:5]:
            print(f"  {strs[i]!r}: 원본 {res['orig'][i]} · {name} {res[name][i]}")
    e8d = sum(1 for a, b in zip(res["orig"], res["e8"]) if a != b)
    e7d = sum(1 for a, b in zip(res["orig"], res["e7"]) if a != b)
    end = digest()
    print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}")
    if end != start:
        sys.exit("source changed")
    if e7d == 0:
        sys.exit("양성 대조군 e7 차이 0 — 계측기가 눈멂, 판 무효")
    print(f"판정: e8 차이 {e8d} (양성 대조군 e7 차이 {e7d})")


main()
