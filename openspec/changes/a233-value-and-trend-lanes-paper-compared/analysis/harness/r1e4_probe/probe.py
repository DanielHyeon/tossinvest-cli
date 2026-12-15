#!/usr/bin/env python3
# a233 r1e4 — K1~K4 가 어느 단언에서 잡히는지 잼(K3-soft = 1 의 Fatalf 를 사본에서만 Errorf 로 바꿔 3 이 혼자 K3 을 잡는지). 실행: python3 -I <this> <r1e 워크트리 루트>
# K1~K4 각 변이가 어느 단언에서 잡히는지 — 사본에서만, 메모리 상한 6G, 한 번에 한 판.
import os, re, shutil, subprocess, sys
ROOT = sys.argv[1]
PKG = os.path.join(ROOT, "tools/a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-r1e4-probe-{os.getpid()}")
CAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
OD, AL = "opendart.go", "assemble_laneb.go"
HELD = "m.Held[r.StockCode] = append(m.Held[r.StockCode], r.RceptNo)"
SOFT = ("r1e4_cb_test.go", 't.Fatalf("%s boundary %v|%v: originals', 't.Errorf("%s boundary %v|%v: originals')
M = [
  ("K1", [(AL, "if len(got) < len(orig) {", "if len(got) != len(orig) {")]),
  ("K2", [(OD, HELD, HELD + "\n\t\t\tm.Originals[r.StockCode] = append(m.Originals[r.StockCode], r.RceptNo)")]),
  ("K3", [(OD, "out.Originals[k] = append(out.Originals[k], v...)", "out.Originals[k] = v")]),
  ("K3-soft", [(OD, "out.Originals[k] = append(out.Originals[k], v...)", "out.Originals[k] = v"), SOFT]),
  ("K4", [(OD, 'if !strings.HasPrefix(r.ReportName, "[") {', 'if !strings.HasPrefix(r.ReportName, "[기재정정]") {')]),
]
assert not [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-r1e4-probe-")]
try:
    for mid, pairs in M:
        shutil.rmtree(MUT, ignore_errors=True); shutil.copytree(PKG, MUT)
        for f, old, new in pairs:
            p = os.path.join(MUT, f); s = open(p, encoding="utf-8").read()
            assert s.count(old) == 1, (mid, f, old)
            open(p, "w", encoding="utf-8").write(s.replace(old, new, 1))
        r = subprocess.run(CAP + ["rtk", "proxy", "go", "test", "-count=1", "-v", "-run", "TestAssembleLaneB|TestR1e2CB|TestR1e3CB|TestR1e4", "."], cwd=MUT, capture_output=True, text=True, timeout=900)
        out = r.stdout + r.stderr
        print(f"== {mid} rc {r.returncode}")
        for l in out.splitlines():
            if re.match(r"^\s*--- FAIL|^panic:|^\s+\S+_test\.go:\d+:", l):
                print("  " + l.strip()[:260])
finally:
    shutil.rmtree(MUT, ignore_errors=True)
print("stale:", [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-r1e4-probe-")])
