#!/usr/bin/env python3
# a233 r1i 이어 하기 — 도구 폴더 시험 전건 벽시계 시간(브리프 2 「143f2fb74 대 지금」 — 재기만 하고 고치지 않음).
# 판마다 패키지를 사본(tools/a233-r1i-time-<pid>-<tag>/)에 풀고(커밋은 git archive, WT 는 지금 작업 트리 복사) 메모리 상한 6G 안에서
# `go test -count=1 -json .` 한 번 — 컴파일 포함 벽시계 · 시험 수 · 실패 수 · 가장 느린 최상위 시험 10 개를 찍음. 한 번에 한 판(순서대로).
# 실행: python3 -I <this> <워크트리 루트> <판> [<판> ...]   (판 = 커밋 또는 WT, 같은 판을 여러 번 줘도 됨). 실호출 0.
import json, os, shutil, subprocess, sys, time

ROOT = os.path.abspath(sys.argv[1])
PKG_REL = "tools/a233-lane-paper-compare"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

for i, rev in enumerate(sys.argv[2:]):
    cp = os.path.join(ROOT, "tools", f"a233-r1i-time-{os.getpid()}-{i}")
    try:
        if rev == "WT":
            shutil.copytree(os.path.join(ROOT, PKG_REL), cp)
        else:
            os.makedirs(cp)
            arc = subprocess.run(["git", "-C", ROOT, "archive", rev, PKG_REL], capture_output=True, check=True).stdout
            subprocess.run(["tar", "-x", "--strip-components=2", "-C", cp], input=arc, check=True)
        t0 = time.monotonic()
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-json", "."], cwd=cp, capture_output=True, text=True, timeout=3600)
        wall = time.monotonic() - t0
        top, npass, nfail = {}, 0, 0
        for l in r.stdout.splitlines():
            try:
                e = json.loads(l)
            except ValueError:
                continue
            t = e.get("Test")
            if not t or e.get("Action") not in ("pass", "fail"):
                continue
            if "/" not in t:
                top[t] = e.get("Elapsed", 0)
                npass += e["Action"] == "pass"
                nfail += e["Action"] == "fail"
        slow = sorted(top.items(), key=lambda kv: -kv[1])[:10]
        print(f"## {rev} rc {r.returncode} 벽시계 {wall:.1f}s · 최상위 시험 pass {npass} fail {nfail} · 시험 시간 합 {sum(top.values()):.1f}s")
        for name, el in slow:
            print(f"   {el:7.2f}s {name}")
    finally:
        shutil.rmtree(cp, ignore_errors=True)
