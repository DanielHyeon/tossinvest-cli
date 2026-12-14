#!/usr/bin/env python3
# a233 R1m A/B — 「판정이 달라지지 않는다」 의 증거(사람 결정 D10 117 조건 3 · 브리프 ① · ②). 틀은 r1p2_ab/ab.py.
# 옛 쪽 = 인자로 준 커밋(git archive — ① 은 로트 시작 커밋, ①′ 은 ① 커밋, ② 는 ①′ 커밋), 새 쪽 = 지금 작업 트리 패키지(커밋 직전 — 도는 동안 커밋하지 않음, HEAD 시작 = 끝 단언).
# 두 사본 모두 같은 계측:
#   - state.go trace() 에 abTrace 호출(앵커 1회 일치 단언) — 단계가 rename 으로 공개될 때마다 세 파일(inputs · signals · accounts)을 순번 폴더에 뜸.
#   - report.go 의 Report 를 감싸 abReport 호출(앵커 1회 일치) — 스위트가 만든 리포트(성공한 것) 전부를 순번 파일에 뜸.
#   - 새 쪽에만 있는 시험 파일은 뺌(두 쪽이 같은 시험 집합 — 단계 · 리포트 순번이 맞게). 뺀 파일 이름을 찍음.
# 판정(모드):
#   extract(① 추출) — signals · inputs · accounts · 리포트 전부 바이트 동일.
#   hash(①′ 입력 해시가 판을 안 덮게, D10 118 A) — signals · inputs · 리포트 전부 동일, accounts 는 판이 찍힌 단계만 inputs_sha256 값이 다를 수 있음
#     (새 쪽 값 = 새 쪽 inputs.json 에서 판 멤버를 바이트로 뺀 것의 sha256 임을 이 하네스가 따로 셈), 판 없는 단계의 accounts 는 전부 동일(해시 포함).
#     시험 픽스처가 computeStage 없이 쓴 단계(inputs_sha256 "" · `{}`)는 fixture_no_hash 로 따로 셈 — 해시 검사 밖, 옛 · 새 바이트 동일만 봄.
#     순번이 섞인 묶음의 다중집합 대조도 판이 찍힌 단계만 해시를 가림(첫 판은 전부 가려 판 없는 단계의 해시 동일을 못 봤음 — 2026-12-14 고침).
#   mirror(② 거울 · 판, ①′ 뒤) — signals · accounts 전부 동일 · inputs 는 rules 필드 값만(옛 판 도장 → 새 판 도장으로 바꾸면 동일) ·
#     리포트는 판 표시(「<판> (sha256 <앞 12자>)」)를 옛 → 새로 바꾸면 동일. 판 · sha 는 각 쪽 rules/rules-<판>.json 바이트에서 계산.
#     시험이 지어낸 sha 로 지금 판 글자를 찍은 단계(예: f×64)는 inputs_rules_only_other_sha — 끝의 판 멤버 값만 다르고 그 밖 바이트 동일,
#     그 리포트는 「<옛 판> (sha256 」 → 「<새 판> (sha256 」 만 다름(reports_stamp_only 에 셈). 2026-12-14 ② 첫 판에서 이 둘이 BAD 로 떠 넓힘.
#   공통 예외: 시험이 map 순회로 돈 픽스처는 실행마다 순번이 섞임 — 그 순번들은 묶음 바이트가 다중집합으로 같으면 「순서만 다름」.
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> <extract|hash|mirror>   — 사본은 <워크트리>/tools/a233-r1m-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G.
import hashlib, json, os, re, shutil, subprocess, sys, tempfile

WT, BASE, MODE = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
assert MODE in ("extract", "hash", "mirror"), MODE
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
ANCHOR = "func trace(op, path string) {\n"
HOOK = "\tif abTrace != nil {\n\t\tabTrace(op, path)\n\t}\n"
DECL = "\n// abTrace 는 A/B 계측 전용(사본에만 있음).\nvar abTrace func(op, path string)\n"
RANCHOR = "func Report(root, asOf string) (string, error) {\n"
RWRAP = ("func Report(root, asOf string) (string, error) {\n\tout, err := reportABInner(root, asOf)\n\tif abReport != nil && err == nil {\n"
         "\t\tabReport(out)\n\t}\n\treturn out, err\n}\n\n// abReport 는 A/B 계측 전용(사본에만 있음).\nvar abReport func(string)\n\n"
         "func reportABInner(root, asOf string) (string, error) {\n")
TESTF = '''package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A/B 계측(사본 전용 — 저장소에 없음): 공개된 단계의 세 파일을 A233_AB_OUT/<순번>/ 에, 리포트를 A233_AB_OUT/R<순번> 에 떠 둠.
var abSeq, abRep int

func init() {
	out := os.Getenv("A233_AB_OUT")
	if out == "" {
		panic("A233_AB_OUT unset")
	}
	abReport = func(s string) {
		abRep++
		if err := os.WriteFile(filepath.Join(out, fmt.Sprintf("R%06d", abRep)), []byte(s), 0o600); err != nil {
			panic(err)
		}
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


def git(*a):
    return subprocess.run(["git", "-C", WT] + list(a), capture_output=True, check=True).stdout


def prep(tag, src_tree, old_tests=None):
    d = os.path.join(WT, "tools", f"a233-r1m-ab-{tag}-{os.getpid()}")
    if src_tree is None:
        os.makedirs(d)
        subprocess.run(["tar", "-x", "--strip-components=2", "-C", d], input=git("archive", BASE, "tools/a233-lane-paper-compare"), check=True)
    else:
        shutil.copytree(src_tree, d)
    for f, anc, rep in (("state.go", ANCHOR, ANCHOR + HOOK), ("report.go", RANCHOR, RWRAP)):
        p = os.path.join(d, f)
        s = open(p, encoding="utf-8").read()
        assert s.count(anc) == 1, (tag, f, "anchor")
        s = s.replace(anc, rep)
        if f == "state.go":
            s += DECL
        open(p, "w", encoding="utf-8").write(s)
    dropped = []
    if old_tests is not None:
        # 새 쪽에만 있는 시험 파일은 뺌 — 두 쪽이 같은 시험 집합(같은 단계 · 리포트 순번)을 돌게. 새 시험은 따로 전건 시험에서 셈.
        for n in sorted(os.listdir(d)):
            if n.endswith("_test.go") and n not in old_tests:
                os.remove(os.path.join(d, n)); dropped.append(n)
    open(os.path.join(d, "zz_r1mab_test.go"), "w", encoding="utf-8").write(TESTF)
    return d, dropped


def run(d, out):
    env = dict(os.environ, A233_AB_OUT=out)
    r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "-p", "1", "."], cwd=d, env=env, capture_output=True, text=True, timeout=1800)
    return r.returncode, (r.stdout + r.stderr)[-600:]


def stamp(d):
    # 그 쪽 패키지의 판(rules_dump.go 의 rulesMirrorEdition)과 rules/rules-<판>.json 바이트의 sha256.
    ed = re.search(r'const rulesMirrorEdition = "([0-9A-Za-z.-]+)"', open(os.path.join(d, "rules_dump.go"), encoding="utf-8").read()).group(1)
    sha = hashlib.sha256(open(os.path.join(d, "rules", f"rules-{ed}.json"), "rb").read()).hexdigest()
    return ed, sha


SHA = re.compile(rb'^\{"inputs_sha256":"[0-9a-f]*"')
# Run 이 쓰는 판 멤버 꼬리(마지막 멤버) — mirror 모드에서 「rules 값만 다름」 을 판 글자 · sha 와 무관하게 봄(시험이 지어낸 sha 로 찍은 단계 포함).
RULES_TAIL = re.compile(rb',"rules":\{"edition":"[0-9A-Za-z.-]+","sha256":"[0-9a-f]{64}"\}\}\n$')


def main():
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1mab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        old, _ = prep("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        new, dropped = prep("new", PKG, old_tests); dirs.append(new)
        print("mode", MODE, "· base", BASE, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped)
        (oed, osha), (ned, nsha) = stamp(old), stamp(new)
        print(f"판 옛 {oed} {osha[:12]} · 새 {ned} {nsha[:12]}")
        if MODE in ("extract", "hash"):
            assert (oed, osha) == (ned, nsha), "extract mode but the stamp differs"
        ost = b'"rules":{"edition":"%s","sha256":"%s"}' % (oed.encode(), osha.encode())
        nst = b'"rules":{"edition":"%s","sha256":"%s"}' % (ned.encode(), nsha.encode())
        olab = f"{oed} (sha256 {osha[:12]})".encode()
        oed_sha, ned_sha = f"{oed} (sha256 ".encode(), f"{ned} (sha256 ".encode()
        nlab = f"{ned} (sha256 {nsha[:12]})".encode()
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = run(d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        a, b = sorted(os.listdir(res["old"])), sorted(os.listdir(res["new"]))
        sa, sb = [x for x in a if not x.startswith("R")], [x for x in b if not x.startswith("R")]
        ra, rb = [x for x in a if x.startswith("R")], [x for x in b if x.startswith("R")]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        assert sa == sb and ra == rb, "stage/report count differs"
        cnt = {"stages": 0, "rel_same": 0, "signals_same": 0, "inputs_same": 0, "inputs_rules_only": 0, "inputs_rules_only_other_sha": 0, "accounts_same": 0,
               "accounts_sha_only": 0, "stamped_stages": 0, "unstamped_stages": 0, "new_sha_is_input_without_rules": 0, "fixture_no_hash": 0, "reports": 0, "reports_same": 0, "reports_stamp_only": 0, "BAD": 0}
        bad = []
        rd = lambda p, n: open(os.path.join(p, n), "rb").read()
        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL")); continue
            cnt["rel_same"] += 1
            if rd(pa, "signals.json") == rd(pb, "signals.json"):
                cnt["signals_same"] += 1
            else:
                bad.append((k, "signals", rd(pa, "REL").decode()))
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            if ia == ib:
                cnt["inputs_same"] += 1
            elif MODE == "mirror" and ia.count(ost) == 1 and ia.replace(ost, nst) == ib:
                cnt["inputs_rules_only"] += 1
            elif MODE == "mirror" and RULES_TAIL.search(ia) and RULES_TAIL.search(ib) and RULES_TAIL.sub(b"}\n", ia) == RULES_TAIL.sub(b"}\n", ib):
                # 판 멤버 값만 다름 — 시험이 지어낸 sha(예: f×64)와 지금 판 글자로 찍은 단계(옛 판 글자 → 새 판 글자).
                cnt["inputs_rules_only_other_sha"] += 1
            else:
                bad.append((k, "inputs", rd(pa, "REL").decode()))
            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")
            stamped = ib.count(b',"rules":{') == 1
            cnt["stamped_stages" if stamped else "unstamped_stages"] += 1
            if MODE == "hash" and (ab.startswith(b'{"inputs_sha256":"",') or ab == b"{}\n"):
                # 시험 픽스처가 computeStage 를 거치지 않고 손으로 쓴 단계(report_test.go writeStage 류 · 변조 시험) — 해시를 계산한 적이 없어 셈에서 따로 둠(옛 · 새 바이트 동일은 아래에서 봄).
                cnt["fixture_no_hash"] += 1
            elif MODE == "hash":
                # 새 쪽 inputs_sha256 = 새 쪽 inputs.json 에서 판 멤버(마지막 멤버)를 바이트로 뺀 것의 sha256(판 없으면 바이트 그대로).
                body = ib[: ib.index(b',"rules":{')] + b"}\n" if stamped else ib
                if ab.startswith(b'{"inputs_sha256":"%s"' % hashlib.sha256(body).hexdigest().encode()):
                    cnt["new_sha_is_input_without_rules"] += 1
                else:
                    bad.append((k, "new inputs_sha256", rd(pa, "REL").decode()))
            if aa == ab:
                cnt["accounts_same"] += 1
            elif MODE == "hash" and stamped and SHA.sub(b'{"inputs_sha256":"X"', aa) == SHA.sub(b'{"inputs_sha256":"X"', ab):
                cnt["accounts_sha_only"] += 1
            else:
                bad.append((k, "accounts", rd(pa, "REL").decode()))
        for k in ra:
            cnt["reports"] += 1
            xa, xb = rd(res["old"], k), rd(res["new"], k)
            if xa == xb:
                cnt["reports_same"] += 1
            elif MODE == "mirror" and olab in xa and xa.replace(olab, nlab).replace(oed_sha, ned_sha) == xb:
                # 판 표시만 다름 — 실제 판(olab → nlab)과, 시험이 지어낸 sha 로 찍은 판의 판 글자(「<옛 판> (sha256 」 → 「<새 판> (sha256 」).
                cnt["reports_stamp_only"] += 1
            else:
                bad.append((k, "report"))
        if bad:
            keys = [x[0] for x in bad]
            def bag(root, is_old):
                # mirror 모드면 옛 쪽 판 도장 · 표시를 새 것으로 바꾸고 accounts 의 inputs_sha256 값을 지운 뒤 견줌(위 순번별 판정과 같은 허용).
                def fix(x, n):
                    if MODE == "mirror":
                        if is_old:
                            x = x.replace(ost, nst).replace(olab, nlab).replace(oed_sha, ned_sha)
                        if n == "inputs.json":
                            x = RULES_TAIL.sub(b',"rules":R}\n', x)  # 판 멤버 값만 가림(있음 · 없음은 그대로 견줌)
                    return x
                def acc(root, k):
                    # hash 모드 — 판이 찍힌 단계(그 쪽 inputs.json 에 rules 멤버)만 inputs_sha256 을 가림. 판 없는 단계는 해시까지 바이트로 견줌.
                    x = rd(os.path.join(root, k), "accounts.json")
                    if MODE == "hash" and rd(os.path.join(root, k), "inputs.json").count(b',"rules":{') == 1:
                        x = SHA.sub(b'{"inputs_sha256":"X"', x)
                    return x
                out = []
                for k in keys:
                    if k.startswith("R"):
                        out.append((fix(rd(root, k), "R"),))
                    else:
                        out.append(tuple(fix(rd(os.path.join(root, k), n), n) for n in ("REL", "inputs.json", "signals.json")) + (fix(acc(root, k), "accounts.json"),))
                return sorted(out)
            if bag(res["old"], True) == bag(res["new"], False):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서 — 다중집합 동일):", " ".join(keys), "·", sorted({x[2] for x in bad if len(x) > 2}))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(cnt, ensure_ascii=False))
        for x in bad[:20]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        if os.environ.get("A233_AB_KEEP") == "1":
            # 진단용 — 갈린 자리를 직접 보려고 산출 폴더를 남김(사본은 지움). 경로를 찍음.
            print("남긴 산출:", tmp)
        else:
            shutil.rmtree(tmp, ignore_errors=True)


main()
