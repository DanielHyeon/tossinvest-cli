#!/usr/bin/env python3
# a233 r1i ⑤ · (3) RED — 새 시험(r1i_chain_test.go)과 고친 달력 스텁을 시작 커밋의 생산 코드(supply_official.go · verify_gate.go · run_cmd.go)에 붙여 돌림.
# 사본(tools/a233-r1i-redc-<pid>/)에 지금 작업 트리의 도구 폴더를 복사하고, 그 세 파일만 시작 커밋 것으로 되돌린 뒤 사본에만 shim:
#   - newOfficialSupplier 를 newOfficialSupplierOld 로 이름 바꾸고, 새 서명(검증 결과 인자)을 받아 버리는 감싸개를 둠(동작 = 옛 것)
#   - verifiedMarket 에 days 칸만 덧붙임(동작 없음 — 시험이 칸을 채우므로 컴파일용)
# 실호출 0, 상한 6G. 실행: python3 -I <this> <워크트리 루트> <시작 커밋>
import os, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
BASE = sys.argv[2]
PKG_REL = "tools/a233-lane-paper-compare"
CP = os.path.join(ROOT, "tools", f"a233-r1i-redc-{os.getpid()}")
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
OLD_SIG = "func newOfficialSupplier(ctx context.Context, a *officialAdapter, rec *sourceRecorder, m Market, root, day string) (*officialSupplier, error) {"
SHIM = ('func newOfficialSupplier(ctx context.Context, a *officialAdapter, rec *sourceRecorder, m Market, root, day string, _ verifiedMarket) (*officialSupplier, error) {\n'
        '\treturn newOfficialSupplierOld(ctx, a, rec, m, root, day)\n}\n\n' + OLD_SIG.replace("newOfficialSupplier(", "newOfficialSupplierOld(", 1))
VM_OLD = "type verifiedMarket struct {\n\trefs   []stageRef\n\tledger Ledger\n}"
VM_NEW = "type verifiedMarket struct {\n\trefs   []stageRef\n\tledger Ledger\n\tdays   []string\n}"
CALL_OLD = "sup, err := newOfficialSupplier(context.Background(), a, rec, m, state, day)"


def put(name, old, new):
    p = os.path.join(CP, name)
    s = subprocess.run(["git", "-C", ROOT, "show", f"{BASE}:{PKG_REL}/{name}"], capture_output=True, check=True, text=True).stdout
    assert s.count(old) == 1, f"anchor {name}"
    open(p, "w", encoding="utf-8").write(s.replace(old, new))


def main():
    if any(d.startswith("a233-r1i-redc-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale copy under tools/")
    try:
        shutil.copytree(os.path.join(ROOT, PKG_REL), CP)
        put("supply_official.go", OLD_SIG, SHIM)
        put("verify_gate.go", VM_OLD, VM_NEW)
        put("run_cmd.go", CALL_OLD, CALL_OLD.replace("newOfficialSupplier(", "newOfficialSupplierOld(", 1))
        pat = "TestR1i(Chain|RecomputeFailureEdition)"
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", pat, "-v", "."], cwd=CP, capture_output=True, text=True, timeout=1200)
        print(f"# 명령: go test -count=1 -run '{pat}' -v .  (rc {r.returncode})")
        for l in (r.stdout + r.stderr).splitlines():
            if l.startswith("=== RUN") or l.strip().startswith(("=== CONT", "=== PAUSE")):
                continue
            print(l.replace(CP, "<copy>"))
    finally:
        shutil.rmtree(CP, ignore_errors=True)


main()
