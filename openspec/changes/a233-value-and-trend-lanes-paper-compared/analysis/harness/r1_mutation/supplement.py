# V13·V22·V28 보충: 행동 시험의 panic 이 바이너리를 죽여 TestRules* 가 못 돈 판 — 표류 시험만 따로 돌려 키 이름을 확인함.
import os, shutil, subprocess, sys
WT = os.path.abspath(sys.argv[1])  # 워크트리 루트(실행: python3 -I <this> <워크트리 루트>)
PKG = WT + "/tools/a233-lane-paper-compare"
MUT = WT + f"/tools/a233-r1-sup-{os.getpid()}"
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
M = [("V00", None, None, None),
     ("V13", "account.go", 'stopATRMult   = ratio("3")', 'stopATRMult   = ratio("4")'),
     ("V22", "laneb.go", 'legDiscount     = ratio("0.98")', 'legDiscount     = ratio("0.97")'),
     ("V28", "account.go", 'ladderStepATRMult = ratio("1")', 'ladderStepATRMult = ratio("2")')]
try:
    for mid, f, a, b in M:
        if os.path.exists(MUT): shutil.rmtree(MUT)
        shutil.copytree(PKG, MUT)
        if f:
            p = os.path.join(MUT, f); s = open(p, encoding="utf-8").read()
            assert s.count(a) == 1, (mid, s.count(a))
            open(p, "w", encoding="utf-8").write(s.replace(a, b))
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "-v", "-run", "^TestRules", "."], cwd=MUT, capture_output=True, text=True, timeout=900)
        out = r.stdout + r.stderr
        fails = sorted({l.split("--- FAIL:")[1].split()[0] for l in out.splitlines() if "--- FAIL:" in l})
        L=out.splitlines(); i=[k for k,l in enumerate(L) if "rules_dump_test.go:157" in l]; msgs=(L[i[0]:i[0]+5] if i else [])+[l.strip()[:200] for l in L if "rules_dump_test.go:667" in l]
        print(mid, "rc", r.returncode, "FAIL", fails, "panic" if "panic:" in out else "")
        for m in msgs: print("   ", m)
finally:
    if os.path.exists(MUT): shutil.rmtree(MUT)
