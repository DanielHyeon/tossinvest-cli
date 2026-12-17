#!/usr/bin/env python3
# a233 r1i 1부 RED — 새 국면 시험(r1i_regime_test.go)을 시작 커밋 코드에 붙여 돌림.
# 시작 커밋의 패키지를 사본(tools/a233-r1i-red-<pid>/)에 풀고(git archive), 사본에만 shim 을 넣음:
#   - regime.go 의 RegimeResult 에 두 날짜 칸만 덧붙임(동작 없음 — 시험이 칸을 읽으므로 컴파일용)
#   - zz_red_shim.go: 새 상수 둘 · regimeUnjudged(옛 판정 그대로: ma200_unavailable · regime_bar_stale 만)
# 실호출 0, 상한 6G. 실행: python3 -I <this> <워크트리 루트> <시작 커밋>
import os, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
BASE = sys.argv[2]
PKG_REL = "tools/a233-lane-paper-compare"
CP = os.path.join(ROOT, "tools", f"a233-r1i-red-{os.getpid()}")
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

SHIM = '''package main

const (
	ReasonIndexBarMissing   = "index_bar_missing"
	ReasonIndexBarMalformed = "index_bar_malformed"
)

func regimeUnjudged(code string) bool { return code == ReasonMA200Unavailable || code == ReasonRegimeBarStale }
'''
FIELD_ANCHOR = '\tCloseSource string `json:"close_source"`            // 일봉 종가 출처 표지\n}'
FIELD_NEW = FIELD_ANCHOR[:-1] + '\tIndexBarMissing   string\n\tIndexBarMalformed string\n}'


def main():
    if any(d.startswith("a233-r1i-red-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale copy under tools/")
    try:
        os.makedirs(CP)
        arc = subprocess.run(["git", "-C", ROOT, "archive", BASE, PKG_REL], capture_output=True, check=True).stdout
        subprocess.run(["tar", "-x", "--strip-components=2", "-C", CP], input=arc, check=True)
        rg = os.path.join(CP, "regime.go")
        s = open(rg, encoding="utf-8").read()
        assert s.count(FIELD_ANCHOR) == 1, "anchor"
        open(rg, "w", encoding="utf-8").write(s.replace(FIELD_ANCHOR, FIELD_NEW))
        open(os.path.join(CP, "zz_red_shim.go"), "w", encoding="utf-8").write(SHIM)
        shutil.copy(os.path.join(ROOT, PKG_REL, "r1i_regime_test.go"), CP)
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", "TestR1i(RegimeIndexGuard|UnjudgedCodesOneList|IndexDefect|StopStill)", "-v", "."],
                           cwd=CP, capture_output=True, text=True, timeout=1200)
        print(f"# 명령: go test -count=1 -run 'TestR1i(RegimeIndexGuard|UnjudgedCodesOneList|IndexDefect|StopStill)' -v .  (rc {r.returncode})")
        for l in (r.stdout + r.stderr).splitlines():
            if l.startswith("=== RUN") or l.strip().startswith("=== CONT") or l.strip().startswith("=== PAUSE"):
                continue
            print(l.replace(CP, "<copy>"))
    finally:
        shutil.rmtree(CP, ignore_errors=True)


main()
