#!/usr/bin/env python3
# a233 R1m Manager A/B — 로트 「처음(시작 커밋) ↔ 끝(병합 트리)」 을 한 번에 맞댐(구현자 r1m_ab/ab.py 는 커밋마다 따로 쟀음).
# 사람 기준(D10 117 조건 3 · D10 118 A): 같은 입력에서 신호 · 주문은 바이트 동일, 바뀌는 자리는 「판 도장(inputs.json 의 rules) · 그 단계의
# inputs_sha256 값(해시 정의가 바뀜) · 리포트의 판 표시 · 리포트의 「기록 없음」 경고 한 줄(③)」 뿐. 그 밖이 갈리면 BAD.
# 계측 · 사본 만들기 · 실행(메모리 상한 6G)은 구현자 하네스 r1m_ab/ab.py 의 prep · run · stamp 를 그대로 씀(그 파일을 읽어 main 앞까지만 실행).
# 판정은 여기서 따로 씀:
#   signals.json — 전부 동일해야 함.
#   inputs.json — 동일, 또는 끝의 판 멤버 값만 다름(inputs_rules_only).
#   accounts.json — 동일, 또는 판 찍힌 단계에서 맨 앞 inputs_sha256 값만 다름(accounts_sha_only). 새 쪽 값은 「새 inputs.json 에서 판 멤버를
#     바이트로 뺀 것의 sha256」 이어야 함(hash_ok — 손으로 쓴 픽스처(해시 "" · {})는 fixture_no_hash 로 따로 셈).
#   리포트 — 동일, 또는 판 표시만 다름(reports_stamp_only), 또는 그에 더해 새 쪽에만 경고 줄이 있음(reports_warn_line — 줄 수도 셈).
#   순번이 섞인 묶음(맵 순회)은 같은 가림을 한 바이트의 다중집합이 같으면 「순서만 다름」.
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> [old-tests]
#   old-tests(로트 C 부터): 새 쪽의 기존 시험 파일 중 바이트가 바뀐 것을 옛 바이트로 갈아 끼움 — 로트가 기존 시험 파일의 표에 줄을 더하고 그 줄이
#   새 시험 파일의 도우미를 부르면, 새 파일만 빼서는 새 쪽이 빌드되지 않음. 두 쪽이 같은 시험 바이트를 돌아야 단계 · 리포트 순번이 맞음.
import hashlib, json, os, re, shutil, sys, tempfile

WT, BASE = os.path.abspath(sys.argv[1]), sys.argv[2]
OLD_TESTS = sys.argv[3:] == ["old-tests"]
assert OLD_TESTS or len(sys.argv) == 3, "모르는 인자"
IMPL = os.path.join(WT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1m_ab/ab.py")
src = open(IMPL, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()") and "MemoryMax=6G" in src, "implementer A/B harness changed"
sys.argv = [IMPL, WT, BASE, "mirror"]
ns = {"__name__": "r1m_mgr_ab"}
exec(compile(src.rstrip()[: -len("main()")], IMPL, "exec"), ns)
prep, run, stamp, git, PKG = ns["prep"], ns["run"], ns["stamp"], ns["git"], ns["PKG"]

SHA = re.compile(rb'^\{"inputs_sha256":"[0-9a-f]*"')
RULES_TAIL = re.compile(rb',"rules":\{"edition":"[0-9A-Za-z.-]+","sha256":"[0-9a-f]{64}"\}\}\n$')
WARN = re.compile("^- (KR|US) 경고: 위 「기록 없음」 [^\n]*\n".encode(), re.M)
rd = lambda p, n: open(os.path.join(p, n), "rb").read()


def main():
    head0 = git("rev-parse", "HEAD").strip()
    assert git("status", "--porcelain", "--", "tools/a233-lane-paper-compare").strip() == b"", "package tree is not clean — new side would not be HEAD"
    tmp = tempfile.mkdtemp(prefix="r1mmgrab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        old, _ = prep("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        new, dropped = prep("new", PKG, old_tests); dirs.append(new)
        print("base", BASE, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped)
        if OLD_TESTS:
            swapped = [n for n in sorted(old_tests) if os.path.exists(os.path.join(new, n)) and rd(old, n) != rd(new, n)]
            for n in swapped:
                shutil.copyfile(os.path.join(old, n), os.path.join(new, n))
            print("새 쪽 시험 파일을 옛 바이트로 갈아 끼움:", swapped)
        (oed, osha), (ned, nsha) = stamp(old), stamp(new)
        print(f"판 옛 {oed} {osha[:12]} · 새 {ned} {nsha[:12]}")
        olab, nlab = f"{oed} (sha256 {osha[:12]})".encode(), f"{ned} (sha256 {nsha[:12]})".encode()
        oed_sha, ned_sha = f"{oed} (sha256 ".encode(), f"{ned} (sha256 ".encode()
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
        keys = ["stages", "signals_same", "inputs_same", "inputs_rules_only", "accounts_same", "accounts_sha_only", "stamped_stages", "unstamped_stages",
                "hash_ok", "fixture_no_hash", "reports", "reports_same", "reports_stamp_only", "reports_warn_line", "warn_lines_added", "BAD"]
        cnt = dict.fromkeys(keys, 0)
        bad = []
        stage_fix = lambda i, acc, stamped: (RULES_TAIL.sub(b',"rules":R}\n', i), SHA.sub(b'{"inputs_sha256":"X"', acc) if stamped else acc)
        rep_old = lambda x: x.replace(olab, nlab).replace(oed_sha, ned_sha)
        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            rel = rd(pa, "REL").decode()
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL", rel)); continue
            if rd(pa, "signals.json") == rd(pb, "signals.json"):
                cnt["signals_same"] += 1
            else:
                bad.append((k, "signals", rel))
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            stamped = ib.count(b',"rules":{') == 1
            cnt["stamped_stages" if stamped else "unstamped_stages"] += 1
            if ia == ib:
                cnt["inputs_same"] += 1
            elif RULES_TAIL.search(ia) and RULES_TAIL.search(ib) and RULES_TAIL.sub(b"}\n", ia) == RULES_TAIL.sub(b"}\n", ib):
                cnt["inputs_rules_only"] += 1
            else:
                bad.append((k, "inputs", rel))
            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")
            if ab.startswith(b'{"inputs_sha256":"",') or ab == b"{}\n":
                cnt["fixture_no_hash"] += 1
            else:
                m = RULES_TAIL.search(ib)
                body = ib[: m.start()] + b"}\n" if (stamped and m) else ib
                if ab.startswith(b'{"inputs_sha256":"%s"' % hashlib.sha256(body).hexdigest().encode()):
                    cnt["hash_ok"] += 1
                else:
                    bad.append((k, "new inputs_sha256", rel))
            if aa == ab:
                cnt["accounts_same"] += 1
            elif stamped and SHA.sub(b'{"inputs_sha256":"X"', aa) == SHA.sub(b'{"inputs_sha256":"X"', ab):
                cnt["accounts_sha_only"] += 1
            else:
                bad.append((k, "accounts", rel))
        for k in ra:
            cnt["reports"] += 1
            xa, xb = rd(res["old"], k), rd(res["new"], k)
            if xa == xb:
                cnt["reports_same"] += 1
            elif rep_old(xa) == xb:
                cnt["reports_stamp_only"] += 1
            elif rep_old(xa) == WARN.sub(b"", xb):
                cnt["reports_warn_line"] += 1
                cnt["warn_lines_added"] += len(WARN.findall(xb))
            else:
                bad.append((k, "report"))
        if bad:
            ks = sorted({x[0] for x in bad})
            def bag(root, is_old):
                out = []
                for k in ks:
                    if k.startswith("R"):
                        x = rd(root, k)
                        out.append((WARN.sub(b"", rep_old(x) if is_old else x),))
                    else:
                        p = os.path.join(root, k)
                        i = rd(p, "inputs.json")
                        fi, fa = stage_fix(i, rd(p, "accounts.json"), i.count(b',"rules":{') == 1)
                        out.append((rd(p, "REL"), fi, rd(p, "signals.json"), fa))
                return sorted(out)
            if bag(res["old"], True) == bag(res["new"], False):
                cnt["permuted_same_bytes"] = len(ks)
                print("갈린 순번(맵 순회 순서 — 같은 가림 뒤 다중집합 동일):", " ".join(ks))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(cnt, ensure_ascii=False))
        for x in bad[:30]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        shutil.rmtree(tmp, ignore_errors=True)


main()
