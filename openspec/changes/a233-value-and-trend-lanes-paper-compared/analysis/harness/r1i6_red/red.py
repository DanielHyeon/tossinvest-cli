#!/usr/bin/env python3
# a233 r1i 셋째 지시(r1i6) RED — 새 시험(r1i_report_gate_test.go · report_test.go 의 시험 진입점 Report · offline_reach_test.go 뿌리 교체)을
# 시작 커밋의 생산 코드에 붙여 돌림. 사본(tools/a233-r1i6-red-<pid>/)에 지금 작업 트리의 도구 폴더를 복사하고, 비시험 .go 전부를 시작 커밋 것으로
# 되돌린 뒤 사본에만 shim(동작 = 옛 것 — 검증 없이 그림):
#   - report.go 의 Report 를 reportOld 로, cli.go 의 Report( 호출을 reportOld( 로 이름만 바꿈(시험 진입점 Report 와 겹치지 않게)
#   - zz_red_shim.go: heldState{root} · readState · judgeState(=verifyState) · drawReport(=reportOld) · reportCommand(=옛 report 분기) — 컴파일용
# 실호출 0, 상한 6G. 실행: python3 -I <this> <워크트리 루트> <시작 커밋>
import os, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
BASE = sys.argv[2]
PKG_REL = "tools/a233-lane-paper-compare"
CP = os.path.join(ROOT, "tools", f"a233-r1i6-red-{os.getpid()}")
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
SHIM = '''package main

import "io"

type heldState struct{ root string }

func readState(root string) heldState { return heldState{root: root} }

func judgeState(s heldState, cur *RulesStamp) (map[Market]verifiedMarket, int, error) { return verifyState(s.root, cur) }

func drawReport(s heldState, asOf string) (string, error) { return reportOld(s.root, asOf) }

func reportCommand(state, asOf string, stdout io.Writer) error {
	out, err := reportOld(state, asOf)
	if err == nil {
		_, err = io.WriteString(stdout, out)
	}
	return err
}
'''


def show(name):
    return subprocess.run(["git", "-C", ROOT, "show", f"{BASE}:{PKG_REL}/{name}"], capture_output=True, check=True, text=True).stdout


def main():
    if any(d.startswith("a233-r1i6-red-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale copy under tools/")
    base = subprocess.run(["git", "-C", ROOT, "ls-tree", "--name-only", BASE, PKG_REL + "/"], capture_output=True, check=True, text=True).stdout.split()
    try:
        shutil.copytree(os.path.join(ROOT, PKG_REL), CP)
        for n in os.listdir(CP):
            if n.endswith(".go") and not n.endswith("_test.go"):
                os.remove(os.path.join(CP, n))
        for p in base:
            n = os.path.basename(p)
            if n.endswith(".go") and not n.endswith("_test.go"):
                s = show(n)
                if n == "report.go":
                    a = "func Report(root, asOf string) (string, error) {"
                    assert s.count(a) == 1
                    s = s.replace(a, "func reportOld(root, asOf string) (string, error) {")
                if n == "cli.go":
                    a = "out, err = Report(state, asOf)"
                    assert s.count(a) == 1
                    s = s.replace(a, "out, err = reportOld(state, asOf)")
                open(os.path.join(CP, n), "w", encoding="utf-8").write(s)
        open(os.path.join(CP, "zz_red_shim.go"), "w", encoding="utf-8").write(SHIM)
        pat = "TestR1iReport|TestVerifyReportReachNoNetworkFileOrClock|TestCLIVerifyAndReport"
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", pat, "-v", "."], cwd=CP, capture_output=True, text=True, timeout=1200)
        print(f"# 명령: go test -count=1 -run '{pat}' -v .  (rc {r.returncode})")
        for l in (r.stdout + r.stderr).splitlines():
            if l.startswith("=== RUN") or l.strip().startswith(("=== CONT", "=== PAUSE")):
                continue
            print(l.replace(CP, "<copy>"))
    finally:
        shutil.rmtree(CP, ignore_errors=True)


main()
