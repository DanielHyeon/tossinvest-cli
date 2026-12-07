#!/usr/bin/env python3
# a233 W3a laneBCheck 순서 A/B 측정 하네스(W2a w2a_laneacheck_ab 의 방식 — before/after 사본 두 벌에 같은 계측을 넣고 기존 시험 전부를 돌림).
# before = git archive <기준 커밋> 의 도구 디렉터리, after = before + <after 디렉터리> 의 laneb.go · rules_input.go · state.go(시험 파일은 둘 다 기준 커밋 그대로).
# 사본 tools/a233-w3a-ab-{before,after}-<pid>/ 에만 계측을 넣고 끝나면 지움. 실호출 0(기존 시험만 돎).
# 실행: python3 -I <this> <저장소 루트> <기준 커밋> <after 패키지 디렉터리> <출력 디렉터리>
import os, shutil, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT, BASE, AFTER, OUT = (os.path.abspath(sys.argv[1]), sys.argv[2], os.path.abspath(sys.argv[3]), os.path.abspath(sys.argv[4]))
PKG = "tools/a233-lane-paper-compare"
CHANGED = ["laneb.go", "rules_input.go", "state.go"]
PATCHES = [
    ("laneb.go", "\t\tsig.Pass = sig.Reason == \"\"\n", "\t\tsig.Pass = sig.Reason == \"\"\n\t\tabCaptureB(abHash(c.in), cand, sig)\n"),
    ("account_day.go", "\t\t\terr = a.laneBSignals(c, sigsB, &log)\n",
     "\t\t\tabB0, abE0 := abJSON(a), len(log.Events)\n\t\t\terr = a.laneBSignals(c, sigsB, &log)\n\t\t\tabCaptureOrders(abHash(c.in), a.ID, abB0, abJSON(a), log.Events[abE0:])\n"),
]


def sh(*a, **k):
    return subprocess.run(a, check=True, **k)


def make(side):
    d = os.path.join(ROOT, "tools", f"a233-w3a-ab-{side}-{os.getpid()}")
    assert not os.path.exists(d), d
    os.makedirs(d)
    tar = subprocess.run(["git", "-C", ROOT, "archive", BASE, PKG], check=True, capture_output=True).stdout
    sh("tar", "-x", "--strip-components=2", "-C", d, input=tar)
    if side == "after":
        for f in CHANGED:
            shutil.copy(os.path.join(AFTER, f), os.path.join(d, f))
    shutil.copy(os.path.join(HERE, "ab_capture.go.txt"), os.path.join(d, "ab_capture.go"))
    for f, old, new in PATCHES:
        p = os.path.join(d, f)
        s = open(p, encoding="utf-8").read()
        assert s.count(old) == 1, (side, f, s.count(old))
        open(p, "w", encoding="utf-8").write(s.replace(old, new))
    return d


os.makedirs(OUT, exist_ok=True)
dirs = []
try:
    for side in ("before", "after"):
        d = make(side)
        dirs.append(d)
        tsv = os.path.join(OUT, f"{side}.tsv")
        if os.path.exists(tsv):
            os.remove(tsv)
        env = dict(os.environ, A233_AB_OUT=tsv)
        r = subprocess.run(["go", "test", "-count=1", "."], cwd=d, env=env, capture_output=True, text=True)
        print(f"# {side}: go test rc {r.returncode}; last line: {r.stdout.strip().splitlines()[-1] if r.stdout.strip() else r.stderr[-300:]}")
        if r.returncode != 0:
            print(r.stdout[-4000:])
    subprocess.run([sys.executable, "-I", os.path.join(HERE, "compare.py"), os.path.join(OUT, "before.tsv"), os.path.join(OUT, "after.tsv")], check=True)
finally:
    for d in dirs:
        shutil.rmtree(d, ignore_errors=True)
    left = [e for e in os.listdir(os.path.join(ROOT, "tools")) if e.startswith("a233-w3a-ab-")]
    print("# copies left:", left)
