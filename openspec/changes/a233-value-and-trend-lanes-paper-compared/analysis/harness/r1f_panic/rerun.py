#!/usr/bin/env python3
# a233 r1f — panic 으로만 죽은 변이(r1p2 C01 · r1 G15)를 panic 낸 시험을 -skip 으로 빼고 다시 돌려 단언이 잡는지 잼.
# panic 은 시험 바이너리를 통째로 멈춰 뒤의 시험이 안 돎 → panic 낸 시험 이름을 하나씩 -skip 에 더해 panic 이 없어질 때까지(최대 6회).
# 앵커는 원래 하네스(r1p2_mutation · r1_mutation)의 그 변이 쌍을 그대로 읽어 씀. 사본은 tools/a233-r1f-pan-<pid>, 끝에 지움. 메모리 상한 6G.
# 실행: python3 -I <this> <워크트리 루트> <C01|G15>
import os, re, shutil, subprocess, sys

ROOT, MID = os.path.abspath(sys.argv[1]), sys.argv[2]
H = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness")
PKG = os.path.join(ROOT, "tools/a233-lane-paper-compare")
SRC = {"C01": ("r1p2_mutation/mutate.py", "rules_stamp.go"), "G15": ("r1_mutation/mutate.py", "rules_dump.go")}
hp, f = SRC[MID]
line = [l for l in open(os.path.join(H, hp), encoding="utf-8") if l.lstrip().startswith(f'("{MID}",')]
assert len(line) == 1, line
pair = eval(re.search(r"\[(\(.*\))\]", line[0]).group(1))  # 원래 하네스의 (옛, 새) 쌍 — 저장소 파일이라 신뢰함
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
D = os.path.join(ROOT, "tools", f"a233-r1f-pan-{os.getpid()}")
try:
    shutil.copytree(PKG, D)
    p = os.path.join(D, f)
    s = open(p, encoding="utf-8").read()
    assert s.count(pair[0]) == 1, "anchor"
    open(p, "w", encoding="utf-8").write(s.replace(pair[0], pair[1]))
    skip = []
    for _ in range(6):
        args = ["rtk", "proxy", "go", "test", "-count=1", "-v"] + (["-skip", "^(" + "|".join(skip) + ")$"] if skip else []) + ["."]
        r = subprocess.run(MEM + args, cwd=D, capture_output=True, text=True, timeout=900)
        out = r.stdout + r.stderr
        fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
        panic = re.findall(r"^panic: .*", out, re.M)
        print(f"{MID} skip={skip} rc={r.returncode} panic={panic[:1]} fails={fails}", flush=True)
        if not panic:
            break
        top = [x for x in fails if "/" not in x]
        new = [x for x in top if x not in skip]
        if not new:
            print("panic 낸 시험 이름을 못 찾음 — 멈춤"); break
        skip += new
    print(f"{MID} 결과:", "CAUGHT(단언)" if (r.returncode != 0 and not panic) else ("SURVIVED" if r.returncode == 0 else "PANIC 남음"))
finally:
    shutil.rmtree(D, ignore_errors=True)
