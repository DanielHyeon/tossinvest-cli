#!/usr/bin/env python3
# Manager 일회 탐침 — 주어진 문자열의 판정을 리비전마다 잼(w3ca5_mgr_verdicts.py 와 같은 방식: git archive 사본 + 메모리 상한).
# 실행: python3 -I <this> <호스트 워크트리> <문자열 JSON 파일> <이름=리비전> ...
import json, os, shutil, subprocess, sys, tempfile
ROOT, FIN = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
REVS = [tuple(a.split("=", 1)) for a in sys.argv[3:]]
TOOL = "tools/a233-lane-paper-compare"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
src = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "manager_verdicts.py"), encoding="utf-8").read()
GOTEST = src.split("GOTEST = '''", 1)[1].split("'''", 1)[0]
git = lambda *a: subprocess.run(["git", "-C", ROOT, *a], check=True, capture_output=True, text=True).stdout
S0, H0 = git("status", "--porcelain"), git("rev-parse", "HEAD")
inp = json.load(open(FIN, encoding="utf-8"))
res, tmp = {}, tempfile.mkdtemp(prefix="mgrp-")
try:
    for name, rev in REVS:
        dst = os.path.join(ROOT, "tools", f"a233-mgrp-{name}-{os.getpid()}")
        try:
            ex = os.path.join(tmp, name); os.mkdir(ex)
            ar = subprocess.run(["git", "-C", ROOT, "archive", rev, TOOL], check=True, capture_output=True).stdout
            subprocess.run(["tar", "-x", "-C", ex], input=ar, check=True)
            shutil.move(os.path.join(ex, TOOL), dst)
            open(os.path.join(dst, "zz_mgr_verdict_test.go"), "w", encoding="utf-8").write(GOTEST)
            fout = os.path.join(tmp, name + ".json")
            p = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", "^TestZZMgrVerdicts$", "."], cwd=dst,
                               env={**os.environ, "MGR_IN": FIN, "MGR_OUT": fout}, capture_output=True, text=True, timeout=900)
            if p.returncode != 0:
                sys.exit(f"[{name}] rc {p.returncode}\n{(p.stdout + p.stderr)[-2000:]}")
            res[name] = json.load(open(fout, encoding="utf-8"))
        finally:
            shutil.rmtree(dst, ignore_errors=True)
finally:
    shutil.rmtree(tmp, ignore_errors=True)
assert git("status", "--porcelain") == S0 and git("rev-parse", "HEAD") == H0
show = lambda v: {"nonclean": f"비적정[{v[1]}]", "pass": "통과", "unconfirmed": f"확인불가[{v[2].removeprefix('audit_opinion_')}]"}[v[0]]
for k, s in enumerate(inp):
    print(json.dumps(s, ensure_ascii=False), "|", " → ".join(show(res[n][k]) for n, _ in REVS))
