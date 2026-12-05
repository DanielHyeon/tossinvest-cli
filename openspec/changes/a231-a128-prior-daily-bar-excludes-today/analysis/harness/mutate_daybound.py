#!/usr/bin/env python3
"""a231 3.3 — 경계 · 시간대 · 판본 변이가 시험에 잡히는지 사본에서 잼(저장소는 안 건드림).

사본: /tmp/claude-1000/a231-mut-<pid>/ 에 `git archive <sha>` 의 go.mod · go.sum · internal · tools/a128-jev-shadow-probe 만 풂.
GOCACHE 는 사본 전용(끝에 지움). GOFLAGS=-trimpath 는 **쓰지 않음** — static_test.go 가 runtime.Caller 경로로 자기 패키지
소스를 glob 하는데 -trimpath 면 그 경로가 모듈 상대가 되어 5 시험이 「no source files found」로 실패함(2026-12-06 대조군 실측,
analysis/mutation.out.txt 머리). 캐시 증가는 전용 GOCACHE 를 지워서 막음. 무변이 대조군이 GREEN 이 아니면 멈춤. 변이마다 대상 문자열이 정확히 한 번
있어야 하고(아니면 멈춤), 돌린 뒤 원문으로 되돌려 다음 변이는 깨끗한 사본에서 시작함.
사용: python3 mutate_daybound.py [<commit>]   (기본 HEAD — 시작 sha 를 출력에 적음)
"""
import os
import pathlib
import shutil
import subprocess
import sys

ROOT = pathlib.Path(subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
PKG = "tools/a128-jev-shadow-probe"
# (이름, 파일, 원문, 변이) — 원문은 사본에 정확히 한 번 있어야 함.
MUTANTS = [
    ("M1 daily boundary back to open (caller)", f"{PKG}/state.go",
     "dailyFeatures(in.DailyBars, localDayStart(in.Session.Open, loc), in.LastPrice)",
     # loc 을 쓰게 남김(안 쓰면 컴파일 오류라 변이가 시험에 닿지 않음)
     "dailyFeatures(in.DailyBars, in.Session.Open.In(loc), in.LastPrice)"),
    ("M1b index boundary back to open", f"{PKG}/features.go",
     "stamp.Before(dayStart) && stamp.After(priorAt)",
     "stamp.Before(open) && stamp.After(priorAt)"),
    ("M2 day start in UTC", f"{PKG}/daybound.go",
     "y, m, d := t.In(loc).Date()\n\treturn time.Date(y, m, d, 0, 0, 0, 0, loc)",
     "y, m, d := t.In(time.UTC).Date()\n\treturn time.Date(y, m, d, 0, 0, 0, 0, time.UTC)"),
    ("M2b day start in the open value's own zone", f"{PKG}/daybound.go",
     "y, m, d := t.In(loc).Date()\n\treturn time.Date(y, m, d, 0, 0, 0, 0, loc)",
     "y, m, d := t.Date()\n\treturn time.Date(y, m, d, 0, 0, 0, 0, t.Location())"),
    ("X1 date taken in UTC, midnight in market zone (적대 리뷰 r1 F1)", f"{PKG}/daybound.go",
     "y, m, d := t.In(loc).Date()", "y, m, d := t.UTC().Date()"),
    ("M3 stateRev back to a128-s3", f"{PKG}/features.go",
     'stateRev = "a128-s5"', 'stateRev = "a128-s3"'),
    ("M4 unknown zone is not named", f"{PKG}/state.go",
     'state.MissingInputs = append(state.MissingInputs, "daily_bars: "+reasonOf(err))',
     "_ = err"),
]


def run(cmd, cwd, env=None):
    return subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True)


def main():
    ref = sys.argv[1] if len(sys.argv) > 1 else "HEAD"
    sha = run(["git", "rev-parse", ref], ROOT).stdout.strip()
    if len(sha) != 40:
        sys.exit(f"cannot resolve {ref}")
    copy = pathlib.Path(f"/tmp/claude-1000/a231-mut-{os.getpid()}")
    if copy.exists():
        sys.exit(f"{copy} already exists")
    copy.mkdir(parents=True)
    try:
        archive = subprocess.run(["git", "archive", sha, "go.mod", "go.sum", "internal", PKG], cwd=ROOT, capture_output=True, check=True).stdout
        subprocess.run(["tar", "-x", "-C", str(copy)], input=archive, check=True)
        env = {**os.environ, "GOCACHE": str(copy) + "-gocache"}
        env.pop("GOFLAGS", None)
        test = ["go", "test", f"./{PKG}/", "-count=1"]
        print(f"# copy of {sha} at {copy}; cmd: GOCACHE=<copy>-gocache {' '.join(test)}")
        control = run(test, copy, env)
        print(f"control (no mutation): rc={control.returncode} {control.stdout.strip().splitlines()[-1] if control.stdout.strip() else control.stderr.strip()[-300:]}")
        if control.returncode != 0:
            sys.exit("control is not GREEN — stop (a mutant would read as CAUGHT for the wrong reason)")
        caught = 0
        for name, rel, original, mutant in MUTANTS:
            path = copy / rel
            text = path.read_text()
            if text.count(original) != 1:
                sys.exit(f"{name}: original found {text.count(original)} times in {rel} — stop")
            path.write_text(text.replace(original, mutant))
            try:
                result = run(test, copy, env)
            finally:
                path.write_text(text)
            fails = [l.strip() for l in result.stdout.splitlines() if l.startswith("--- FAIL") or l.lstrip().startswith("--- FAIL")]
            verdict = "CAUGHT" if result.returncode != 0 and fails else ("BUILD-FAIL" if result.returncode != 0 else "SURVIVED")
            caught += verdict == "CAUGHT"
            print(f"{name}: rc={result.returncode} {verdict}; failing: {', '.join(f.split()[2] for f in fails) or '-'}")
        restored = run(test, copy, env)
        print(f"restored copy: rc={restored.returncode}")
        print(f"caught {caught}/{len(MUTANTS)}")
    finally:
        shutil.rmtree(copy, ignore_errors=True)
        shutil.rmtree(str(copy) + "-gocache", ignore_errors=True)


if __name__ == "__main__":
    main()
