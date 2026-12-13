#!/usr/bin/env python3
# a233 R1 2부 A/B — 「행동 0줄」 의 증거(브리프 「행동 0줄의 증거」): 1부 커밋(판 표기 전)과 2부 작업 트리에서 같은 시험 스위트를 돌려
# 단계 디렉터리가 공개될 때(trace "rename")마다 세 파일을 떠서 순번으로 맞대 봄.
#   - 두 사본 모두 같은 방식으로 계측: state.go trace() 에 abTrace 호출(앵커 1회 일치 단언)과 변수 선언 + 시험 파일 zz_r1p2ab_test.go(init 에서 abTrace 설정).
#     새 쪽 사본에서는 2부가 더한 rules_stamp_test.go 를 뺌(같은 시험 집합 — 단계 순번이 맞게).
#     시험이 stateTrace 를 바꿔도(run_guards_test 등) abTrace 는 그대로라 빠짐없이 뜸.
#   - 판정: signals.json 바이트 동일 · accounts.json 은 inputs_sha256 값만 다름(그 밖 바이트 동일) · inputs.json 은 끝의 ,"rules":{…} 만 더해짐
#     (또는 판 없는 합성 단계면 바이트 동일). 순번 · 상대 경로(days/<시장>/<날>/<단계>)가 두 쪽에서 같아야 함.
#     예외 하나: 시험이 map 순회로 돈 픽스처는 실행마다 순번이 섞임 — 그 순번들은 묶음 바이트가 다중집합으로 같으면 「순서만 다름」.
# 실행: python3 -I <this> <워크트리 루트> <1부 커밋>   — 사본은 <워크트리>/tools/a233-r1p2-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G.
import json, os, re, shutil, subprocess, sys, tempfile

WT, BASE = os.path.abspath(sys.argv[1]), sys.argv[2]
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
ANCHOR = "func trace(op, path string) {\n"
HOOK = "\tif abTrace != nil {\n\t\tabTrace(op, path)\n\t}\n"
DECL = "\n// abTrace 는 A/B 계측 전용(사본에만 있음).\nvar abTrace func(op, path string)\n"
TESTF = '''package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A/B 계측(사본 전용 — 저장소에 없음): 공개된 단계의 세 파일을 A233_AB_OUT/<순번>/ 에 떠 둠.
var abSeq int

func init() {
	out := os.Getenv("A233_AB_OUT")
	if out == "" {
		panic("A233_AB_OUT unset")
	}
	abTrace = func(op, path string) {
		if op != "rename" {
			return
		}
		i := strings.LastIndex(path, string(filepath.Separator)+"days"+string(filepath.Separator))
		if i < 0 {
			return
		}
		abSeq++
		dst := filepath.Join(out, fmt.Sprintf("%06d", abSeq))
		if err := os.MkdirAll(dst, 0o700); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(dst, "REL"), []byte(path[i+1:]), 0o600); err != nil {
			panic(err)
		}
		for _, n := range []string{"inputs.json", "signals.json", "accounts.json"} {
			b, err := os.ReadFile(filepath.Join(path, n))
			if err != nil {
				panic(err)
			}
			if err := os.WriteFile(filepath.Join(dst, n), b, 0o600); err != nil {
				panic(err)
			}
		}
	}
}
'''


def prep(tag, src_tree):
    d = os.path.join(WT, "tools", f"a233-r1p2-ab-{tag}-{os.getpid()}")
    if src_tree is None:
        os.makedirs(d)
        a = subprocess.run(["git", "-C", WT, "archive", BASE, "tools/a233-lane-paper-compare"], capture_output=True, check=True).stdout
        subprocess.run(["tar", "-x", "--strip-components=2", "-C", d], input=a, check=True)
    else:
        shutil.copytree(src_tree, d)
    p = os.path.join(d, "state.go")
    s = open(p, encoding="utf-8").read()
    assert s.count(ANCHOR) == 1, (tag, "anchor")
    open(p, "w", encoding="utf-8").write(s.replace(ANCHOR, ANCHOR + HOOK) + DECL)
    if tag == "new":
        # 2부가 더한 시험 파일은 뺌 — 두 쪽이 같은 시험 집합(같은 단계 순번)을 돌게. 새 시험은 따로 GREEN 에서 셈.
        os.remove(os.path.join(d, "rules_stamp_test.go"))
    open(os.path.join(d, "zz_r1p2ab_test.go"), "w", encoding="utf-8").write(TESTF)
    return d


def run(d, out):
    env = dict(os.environ, A233_AB_OUT=out)
    r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "-p", "1", "."], cwd=d, env=env, capture_output=True, text=True, timeout=1800)
    return r.returncode, (r.stdout + r.stderr)[-400:]


RULES = re.compile(rb',"rules":\{"edition":"[0-9A-Za-z.-]{1,32}","sha256":"[0-9a-f]{64}"\}\}\n$')
SHA = re.compile(rb'^\{"inputs_sha256":"[0-9a-f]*"')


def main():
    tmp = tempfile.mkdtemp(prefix="r1p2ab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        old = prep("old", None); dirs.append(old)
        new = prep("new", PKG); dirs.append(new)
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = run(d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
            res[tag] = o
        a, b = sorted(os.listdir(res["old"])), sorted(os.listdir(res["new"]))
        print("stages old", len(a), "new", len(b))
        assert a == b, "stage count/order differs"
        cnt = {"stages": 0, "rel_same": 0, "signals_same": 0, "accounts_same": 0, "accounts_sha_only": 0, "inputs_same": 0, "inputs_rules_only": 0, "BAD": 0}
        bad = []
        for k in a:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            rd = lambda p, n: open(os.path.join(p, n), "rb").read()
            cnt["stages"] += 1
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL")); continue
            cnt["rel_same"] += 1
            if rd(pa, "signals.json") == rd(pb, "signals.json"):
                cnt["signals_same"] += 1
            else:
                bad.append((k, "signals"))
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            if ia == ib:
                cnt["inputs_same"] += 1
            elif RULES.sub(b"}\n", ib) == ia:
                cnt["inputs_rules_only"] += 1
            else:
                i = next((j for j in range(min(len(ia), len(ib))) if ia[j] != ib[j]), min(len(ia), len(ib)))
                bad.append((k, "inputs", rd(pa, "REL").decode(), len(ia), len(ib), i, ia[max(0, i - 60):i + 60].decode(errors="replace"), ib[max(0, i - 60):i + 120].decode(errors="replace")))
            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")
            if aa == ab:
                cnt["accounts_same"] += 1
            elif SHA.sub(b'{"inputs_sha256":"X"', aa) == SHA.sub(b'{"inputs_sha256":"X"', ab):
                cnt["accounts_sha_only"] += 1
            else:
                bad.append((k, "accounts"))
        # 맵 순회 순서: 같은 시험 안에서 map 으로 돈 픽스처(예 w3cb_report_test.go 의 경우 표)는 실행마다 단계 순번이 섞임 —
        # 갈린 순번들의 (경로 · 세 파일) 묶음이 두 쪽에서 같은 다중집합이면 「순서만 다름」 으로 따로 셈(판 없는 합성 단계라 바이트 그대로여야 함).
        if bad:
            keys = [x[0] for x in bad]
            def bag(root):
                return sorted(tuple(open(os.path.join(root, k, n), "rb").read() for n in ("REL", "inputs.json", "signals.json", "accounts.json")) for k in keys)
            if bag(res["old"]) == bag(res["new"]):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서):", " ".join(keys), "·", sorted({x[2] for x in bad if len(x) > 2}))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(cnt, ensure_ascii=False))
        for x in bad[:20]:
            print("BAD", x)
        sys.exit(1 if bad else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        shutil.rmtree(tmp, ignore_errors=True)


main()
