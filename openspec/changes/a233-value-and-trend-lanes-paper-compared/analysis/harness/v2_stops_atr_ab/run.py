#!/usr/bin/env python3
# a233 V2 손절 · 목표 · 분할 매도 ATR 전환 A/B 측정 하네스(V1 v1_averaging_ab 의 방식 — before/after 사본 두 벌에 같은 계측을 넣고 기존 시험 전부를 돌림).
# before = git archive <기준 커밋> 의 도구 디렉터리, after = before + <after 디렉터리> 의 V2 생산 파일(시험 파일은 둘 다 기준 커밋 그대로 — 기존 시험 세계만).
# 계측: SignalPhase · FillPhase 이름을 abInner* 로 바꾸고 ab_capture.go 의 같은 이름 감싸개가 호출마다 한 줄(직접 부르는 시험 · AdvanceDay · run 경유 전부).
# 사본 tools/a233-v2-ab-{before,after}-<pid>/ 에만 계측을 넣고 끝나면 지움. 실호출 0(기존 시험만 돎).
# 실행: python3 -I <this> <저장소 루트> <기준 커밋> <after 패키지 디렉터리> <출력 디렉터리>
import os, shutil, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT, BASE, AFTER, OUT = (os.path.abspath(sys.argv[1]), sys.argv[2], os.path.abspath(sys.argv[3]), os.path.abspath(sys.argv[4]))
PKG = "tools/a233-lane-paper-compare"
AFTER_DROP = ["TestSellAndBuyCash", "TestLaneATarget"]
CHANGED = ["account.go", "account_day.go", "lanea.go", "laneb.go", "rules.go", "report.go"]
PATCHES = [
    ("account_day.go", "func FillPhase(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {\n",
     "func abInnerFillPhase(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {\n"),
    ("account_day.go", "func SignalPhase(prev Ledger, in DayInput) (Ledger, DayLog, error) {\n",
     "func abInnerSignalPhase(prev Ledger, in DayInput) (Ledger, DayLog, error) {\n"),
]


def sh(*a, **k):
    return subprocess.run(a, check=True, **k)


def make(side):
    d = os.path.join(ROOT, "tools", f"a233-v2-ab-{side}-{os.getpid()}")
    assert not os.path.exists(d), d
    os.makedirs(d)
    tar = subprocess.run(["git", "-C", ROOT, "archive", BASE, PKG], check=True, capture_output=True).stdout
    sh("tar", "-x", "--strip-components=2", "-C", d, input=tar)
    if side == "after":
        for f in CHANGED:
            shutil.copy(os.path.join(AFTER, f), os.path.join(d, f))
        # 서명이 바뀐 함수(buyFill · laneATarget)를 직접 부르는 기준 단위 시험 둘은 after 사본에서 컴파일이 안 돼 지움.
        # 둘 다 SignalPhase · FillPhase 를 부르지 않아 측정 모집단(단계 호출)에는 영향 없음.
        p = os.path.join(d, "account_test.go")
        s = open(p, encoding="utf-8").read()
        for fn in AFTER_DROP:
            i = s.index("\nfunc " + fn + "(t *testing.T) {\n")
            j = s.index("\n}\n", i) + 3
            assert s.count("\nfunc " + fn + "(") == 1
            s = s[:i] + "\n" + s[j:]
        open(p, "w", encoding="utf-8").write(s)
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
        tsv = os.path.join(OUT, f"{side}.jsonl")
        if os.path.exists(tsv):
            os.remove(tsv)
        env = dict(os.environ, A233_AB_OUT=tsv)
        # 시험 바이너리를 한 번 만들고 시험마다 따로 돌림 — after 사본에서 진입 기록 없는 손 픽스처가 mustATR panic 을 내도 뒤 시험이 계속 돌게 함.
        b = subprocess.run(["go", "test", "-c", "-o", "ab.test", "."], cwd=d, capture_output=True, text=True)
        if b.returncode != 0:
            print("# " + side + " build output:\n" + (b.stdout + b.stderr)[-3000:])
            raise SystemExit(1)
        names = [n for n in subprocess.run(["./ab.test", "-test.list", "."], cwd=d, check=True, capture_output=True, text=True).stdout.split() if n.startswith("Test")]
        fails, panics = [], []
        for n in names:
            r = subprocess.run(["./ab.test", "-test.count=1", "-test.run", "^" + n + "$"], cwd=d, env=env, capture_output=True, text=True)
            if r.returncode != 0:
                fails.append(n)
                if "panic:" in r.stdout + r.stderr:
                    panics.append(n)
        print(f"# {side}: tests {len(names)}; FAIL {len(fails)} (of which panic {len(panics)}): {' '.join(fails)}")
        if panics:
            print(f"# {side}: panicked: {' '.join(panics)}")
    subprocess.run([sys.executable, "-I", os.path.join(HERE, "compare.py"), os.path.join(OUT, "before.jsonl"), os.path.join(OUT, "after.jsonl")], check=True)
finally:
    for d in dirs:
        shutil.rmtree(d, ignore_errors=True)
    left = [e for e in os.listdir(os.path.join(ROOT, "tools")) if e.startswith("a233-v2-ab-")]
    print("# copies left:", left)
