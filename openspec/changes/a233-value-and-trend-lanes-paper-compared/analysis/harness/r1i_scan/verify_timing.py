#!/usr/bin/env python3
# a233 r1i 검증 시간(단계당) — 브리프 2부 (나) 「같은 검증이 한 실행에 여러 번 도는 꼴이면 단계당 시간을 재서 보고」.
# 패키지를 사본(tools/a233-r1i-vtime-<pid>/)에 떠서 시간 재기 시험 하나를 더해 돌림: krWorld · usWorld 의 days[from..301] 을 Run 으로 쓴 뒤
# verifyState 를 세 번 재고(단계 수 · 걸린 시간 · 단계당), 마지막 날 다음 단계를 쓰는 Run 한 번(검증 포함)도 잼. 실호출 0, 상한 6G.
# 실행: python3 -I <this> <워크트리 루트> <from(기본 200)>
import os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
FROM = int(sys.argv[2]) if len(sys.argv) > 2 else 200
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CP = os.path.join(ROOT, "tools", f"a233-r1i-vtime-{os.getpid()}")
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

TEST = r'''package main

import (
	"testing"
	"time"
)

func TestZZVerifyTiming(t *testing.T) {
	kw, uw := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}), usWorld(t)
	root := t.TempDir()
	runDays(t, root, kw, FROM, 300)
	runDays(t, root, uw, FROM, 301)
	for i := 0; i < 3; i++ {
		t0 := time.Now()
		_, n, err := verifyState(root, nil)
		d := time.Since(t0)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("TIMING verifyState stages=%d total=%s per_stage=%s", n, d, d/time.Duration(n))
	}
	t0 := time.Now()
	if err := Run(root, MarketKR, kw.sc.days[301], StageFills, kw.sc.days, kw.supplier(t)); err != nil {
		t.Fatal(err)
	}
	t.Logf("TIMING Run(one stage incl. verify) total=%s", time.Since(t0))
}
'''


def main():
    if any(d.startswith("a233-r1i-vtime-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale copy under tools/")
    try:
        shutil.copytree(PKG, CP)
        open(os.path.join(CP, "zz_vtime_test.go"), "w", encoding="utf-8").write(TEST.replace("FROM", str(FROM)))
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", "TestZZVerifyTiming", "-v", "."], cwd=CP,
                           capture_output=True, text=True, timeout=1800)
        out = r.stdout + r.stderr
        print(f"# from days[{FROM}] (KR {FROM}..300 + 다음 Run 301 체결, US {FROM}..301) rc {r.returncode}")
        for l in out.splitlines():
            if "TIMING" in l or "FAIL" in l or l.startswith("ok"):
                print(l.strip())
    finally:
        shutil.rmtree(CP, ignore_errors=True)


main()
