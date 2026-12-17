#!/usr/bin/env python3
# a233 생산 코드 토큰 해시 — 「이 로트는 생산 동작에 닿지 않았다」 를 재는 자(사람 회신 2026-12-17 「생산 코드 토큰 해시(주석·공백·포맷 제거 기준)가 같다는 것을 붙여라」).
# 커밋마다 도구 폴더를 git archive 로 꺼내(작업 트리가 아님 — 잰 순간 고정) 시험 파일이 아닌 .go 파일을 go/scanner 로 토큰화함.
#   - 주석은 토큰이 아님(scanner 기본 모드가 버림) · 공백 · 줄바꿈 · 들여쓰기는 토큰에 없음 · 줄 끝 자동 세미콜론과 적은 세미콜론은 같은 토큰으로 침.
#   - 파일마다 sha256(토큰 종류 + 글자) 한 줄, 전체 = sha256(파일 이름 + 파일 해시 …). .go 가 아닌 비시험 파일(rules/ 거울 등, testdata 밖)은 바이트 해시.
#   - 커밋 둘을 주면 갈린 파일을 적고, 갈리면 rc 1.
# 한계: 토큰이 같으면 컴파일 결과가 같다는 것이지 「시험이 같다」 는 뜻이 아님(시험 파일은 재지 않음). 빌드 태그 줄(//go:build)은 주석이라 토큰에 없음 —
#       그래서 주석 가운데 「//go:」 로 시작하는 지시문 줄은 따로 모아 같은 해시에 넣음(지시문이 바뀌면 갈림).
# 실행: python3 -I token_hash.py <저장소(워크트리) 루트> <커밋> [<커밋>]      — 실호출 0, 저장소를 바꾸지 않음.
import hashlib, os, subprocess, sys, tempfile

TOOL = "tools/a233-lane-paper-compare"
GO = r'''package main

import (
	"crypto/sha256"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"strings"
)

func main() {
	for _, p := range os.Args[1:] {
		src, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fset := token.NewFileSet()
		var s scanner.Scanner
		nerr := 0
		// 주석을 받아(ScanComments) 지시문(//go:…)만 해시에 넣고 나머지 주석은 버림.
		s.Init(fset.AddFile(p, fset.Base(), len(src)), src, func(token.Position, string) { nerr++ }, scanner.ScanComments)
		h := sha256.New()
		n := 0
		for {
			_, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.COMMENT {
				if strings.HasPrefix(lit, "//go:") {
					fmt.Fprintf(h, "DIRECTIVE\x00%s\n", strings.TrimRight(lit, " \t\r"))
					n++
				}
				continue
			}
			if tok == token.SEMICOLON {
				lit = ""
			}
			fmt.Fprintf(h, "%s\x00%s\n", tok, lit)
			n++
		}
		if nerr > 0 {
			fmt.Fprintf(os.Stderr, "%s: %d scan errors\n", p, nerr)
			os.Exit(2)
		}
		fmt.Printf("%x %d %s\n", h.Sum(nil), n, p)
	}
}
'''


def measure(root, commit, tmp):
    sha = subprocess.run(["git", "-C", root, "rev-parse", "--verify", commit + "^{commit}"], capture_output=True, text=True, check=True).stdout.strip()
    out = tempfile.mkdtemp(prefix=sha[:12] + "-", dir=tmp)  # 같은 커밋을 두 번 줘도 되게
    tar = subprocess.run(["git", "-C", root, "archive", sha, TOOL], capture_output=True, check=True).stdout
    subprocess.run(["tar", "-x", "-C", out], input=tar, check=True)
    pkg = os.path.join(out, TOOL)
    gos, others = [], []
    for dp, dns, fns in os.walk(pkg):
        dns.sort()
        rel = os.path.relpath(dp, pkg)
        if rel.split(os.sep)[0] == "testdata":
            continue
        for n in sorted(fns):
            r = os.path.normpath(os.path.join(rel, n))
            if n.endswith("_test.go"):
                continue
            (gos if n.endswith(".go") else others).append(r)
    res = {}
    if gos:
        p = subprocess.run([os.path.join(tmp, "tokhash")] + gos, cwd=pkg, capture_output=True, text=True)
        if p.returncode != 0:
            sys.exit("token scan failed: " + p.stderr)
        for line in p.stdout.splitlines():
            h, n, f = line.split(" ", 2)
            res[f] = ("go", h, int(n))
    for r in others:
        res[r] = ("bytes", hashlib.sha256(open(os.path.join(pkg, r), "rb").read()).hexdigest(), 0)
    total = hashlib.sha256("".join(f"{f}\0{v[0]}\0{v[1]}\n" for f, v in sorted(res.items())).encode()).hexdigest()
    return sha, res, total


def main():
    root, commits = os.path.abspath(sys.argv[1]), sys.argv[2:]
    assert 1 <= len(commits) <= 2, "커밋 하나 또는 둘"
    with tempfile.TemporaryDirectory(prefix="a233-tokhash-", dir=os.environ.get("TMPDIR")) as tmp:
        open(os.path.join(tmp, "main.go"), "w", encoding="utf-8").write(GO)
        # go run 은 .go 인자를 소스로 읽으므로 한 번 빌드해 실행 파일로 부름(표준 라이브러리만 — 모듈 밖 단일 파일).
        subprocess.run(["go", "build", "-o", os.path.join(tmp, "tokhash"), os.path.join(tmp, "main.go")], cwd=tmp, check=True)
        got = [measure(root, c, tmp) for c in commits]
    for sha, res, total in got:
        ngo = sum(1 for v in res.values() if v[0] == "go")
        print(f"{sha} 생산 .go {ngo} 파일 · 토큰 {sum(v[2] for v in res.values())} · 그 밖 비시험 파일 {len(res) - ngo} · 전체 해시 {total}")
    if len(got) == 2:
        (sa, a, ta), (sb, b, tb) = got
        diff = sorted(f for f in set(a) | set(b) if a.get(f, ("", ""))[:2] != b.get(f, ("", ""))[:2])
        for f in diff:
            print(f"갈림 {f}: {a.get(f, ('없음', '-'))[1][:16]} → {b.get(f, ('없음', '-'))[1][:16]}")
        print("판정:", "같음 — 생산 코드 토큰 · 지시문 · 비시험 파일 바이트가 같다" if ta == tb else f"다름 — 파일 {len(diff)}")
        sys.exit(0 if ta == tb else 1)


main()
