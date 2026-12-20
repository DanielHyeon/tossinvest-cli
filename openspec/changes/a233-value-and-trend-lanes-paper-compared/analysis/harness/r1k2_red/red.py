#!/usr/bin/env python3
# a233 r1k2 RED 측정 — 새 시험(TestR1k2EditionComparesBothParts)은 생산 0줄 로트라 지금 코드에서 통과하므로, RED 는 생존 변이 Q6 · Q7 을
# 사본에 넣어 새 시험이 **단언으로**(panic 아님) 실패하는 출력으로 봄. 출력(실패 줄 전문)을 그대로 찍음 — 측정 파일은 이 출력을 그대로 담음.
# 규칙: 사본(tools/a233-r1k2-red-<pid>)에서만 변이 · 무변이 대조군 앞뒤 GREEN · 앵커 1회 일치 · 원본 sha256 불변 · 메모리 상한 6G · -trimpath 없음.
# 실행: python3 -I <run.py 감싸개> <워크트리 루트> r1k2_red/red.py   (감싸개 없이 python3 -I red.py <워크트리 루트> 도 됨 — 그때는 공유 go 캐시)
import hashlib, os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-r1k2-red-{os.getpid()}")
NEW = "TestR1k2EditionComparesBothParts"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
CMP = "\t\tif *was == *cur {\n"
M = [
    ("Q6", "\t\tif was.Edition == cur.Edition {\n", "찍힌 판과 지금 판을 판 글자만 견줌"),
    ("Q7", "\t\tif was.SHA256 == cur.SHA256 {\n", "찍힌 판과 지금 판을 sha256 만 견줌"),
]


def digest():
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


def fresh():
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)


def run():
    r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-run", "^" + NEW + "$", "-v", "."], cwd=MUT,
                       capture_output=True, text=True, timeout=900)
    return r.returncode, r.stdout + r.stderr


def main():
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-r1k2-red-")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale} — remove them first")
    ok = True
    try:
        start = digest()
        print(f"SOURCE sha256 {start}", flush=True)
        fresh()
        rc, out = run()
        print(f"CONTROL (무변이) rc {rc} {'PASS' if rc == 0 and '--- PASS: ' + NEW in out else 'NOT GREEN'}", flush=True)
        if rc != 0:
            sys.exit("control not GREEN — stop")
        for mid, new, why in M:
            fresh()
            p = os.path.join(MUT, "verify_gate.go")
            s = open(p, encoding="utf-8").read()
            if s.count(CMP) != 1:
                sys.exit(f"{mid} anchor matches {s.count(CMP)}")
            open(p, "w", encoding="utf-8").write(s.replace(CMP, new))
            rc, out = run()
            fails = re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)
            panic = re.findall(r"^panic: .*", out, re.M)
            asserted = [l for l in out.splitlines() if "r1k2_edition_compare_test.go:" in l]
            red = rc != 0 and ("--- FAIL: " + NEW) in out and not panic and asserted
            ok = ok and bool(red)
            print(f"\n=== {mid} {'RED(단언)' if red else 'NOT RED'} | {why} | {CMP.strip()} → {new.strip()} | rc {rc} · FAIL {len(fails)} · panic {len(panic)} · 단언 줄 {len(asserted)}", flush=True)
            for f in fails:
                print(f"--- FAIL: {f}", flush=True)
            for l in asserted:
                print(l.strip(), flush=True)
        fresh()
        rc, out = run()
        print(f"\nCONTROL-END (무변이) rc {rc} {'PASS' if rc == 0 else 'NOT GREEN'}", flush=True)
        if rc != 0:
            sys.exit("end control not GREEN — results invalid")
        end = digest()
        print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
        if end != start:
            sys.exit("source package changed during the run")
    finally:
        shutil.rmtree(MUT, ignore_errors=True)
    print("결과", "Q6 · Q7 둘 다 단언으로 RED" if ok else "RED 아님 있음")
    sys.exit(0 if ok else 1)


main()
