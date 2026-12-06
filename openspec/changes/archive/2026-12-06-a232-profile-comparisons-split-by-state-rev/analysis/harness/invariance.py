#!/usr/bin/env python3
"""a232 2.4 불변 하네스(a230 invariance_real_ledger.py 를 옮겨 대상을 셋으로 늘림): 편집 전(git 객체)과 작업 트리를 실 원장(읽기 전용)으로
돌려 stdout 바이트를 대조함.

  1. prereg_eval.py --window in-sample · --calibrate-x · --d2 (legacy + compare 원장 · d2-receipts)
  2. profile_eval.py <compare 원장> --states <compare states>
  3. 프로브 `report --compare --ledger <compare 원장>` — 두 바이너리를 작업 트리에서 `go build -overlay` 로 만듦
     (base = compare_report.go 를 base blob 으로, a232 새 파일을 지움). report 는 원장 · state 를 os.Open/ReadFile 로 읽기만 함.

- 실행 폴더는 저장소 밖(gettempdir 아래, pid). 원장 · state · 영수증은 primary checkout 의 것을 심링크로 붙임(쓰기 없음).
- 출력은 sha256 · 바이트 수 · rc 만 적음. --d2 집계 수치 · 판정 칸 · profile_eval · report 수치는 화면에도 파일에도 옮기지 않음(사전등록 §8).
- 입력 지문(원장 sha256 · state/영수증 폴더 (파일 수, 최신 mtime_ns))을 실행 전후로 대조함 — 프로브가 덧붙이는 중이면 다시 돌릴 것.
사용: python3 -I -B invariance.py [git 객체(기본 d540d652b)]
"""
import ast
import hashlib
import json
import os
import pathlib
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                                   check=True).stdout.strip())
PRIMARY = pathlib.Path(subprocess.run(["git", "-C", str(ROOT), "worktree", "list", "--porcelain"], capture_output=True,
                                      text=True, check=True).stdout.splitlines()[0].split(" ", 1)[1])
REL = "openspec/changes/a128-jev-shadow-judgment-probe/analysis"
DATA = PRIMARY / REL
LINKS = ("shadow-ledger", "shadow-ledger-compare", "d2-receipts")
PKG = "tools/a128-jev-shadow-probe"
PR, PE = f"{REL}/prereg_eval.py", f"{PKG}/profile_eval.py"
GO_CHANGED = {f"{PKG}/compare_report.go": True, f"{PKG}/a232_state_rev_split.go": False}  # True = base 에 있음
PREREG_ARGS = (["--window", "in-sample"], ["--calibrate-x"], ["--d2"])


def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def inputs():
    out = {f"{d}/ledger.jsonl": sha(DATA / d / "ledger.jsonl") for d in ("shadow-ledger", "shadow-ledger-compare")}
    for d in ("shadow-ledger/states", "shadow-ledger-compare/states", "d2-receipts"):
        ents = [e.stat().st_mtime_ns for e in os.scandir(DATA / d)] if (DATA / d).is_dir() else []
        out[d] = (len(ents), max(ents, default=0))
    return out


def blob(obj, rel):
    return subprocess.run(["git", "-C", str(ROOT), "cat-file", "-p", f"{obj}:{rel}"], capture_output=True, text=True, check=True).stdout


def top_names(src):
    """최상위 노드별 (이름, ast.dump) — 바뀐 이름만 보고에 적으려는 것."""
    out = {}
    for n in ast.parse(src).body:
        name = getattr(n, "name", None) or (ast.unparse(n.targets[0]) if isinstance(n, ast.Assign) else None) or f"<{type(n).__name__}@{n.lineno}>"
        out[name] = ast.dump(n)
    return out


def record(res, key, done):
    h = hashlib.sha256(done.stdout).hexdigest()
    res[key] = (h, done.returncode)
    print(f"{key[0]} {key[1]}: rc={done.returncode} stdout sha256 {h} {len(done.stdout)}B stderr {len(done.stderr)}B", flush=True)


def main(argv):
    obj = argv[1] if len(argv) > 1 else "d540d652b"
    print(f"# base = {obj}, new = 작업 트리(HEAD {subprocess.run(['git', '-C', str(ROOT), 'rev-parse', '--short', 'HEAD'], capture_output=True, text=True).stdout.strip()}). "
          f"데이터 = primary checkout {REL}/ (심링크, 읽기 전용)")
    srcs = {ver: {PR: blob(obj, PR) if ver == "base" else (ROOT / PR).read_text(encoding="utf-8"),
                  PE: blob(obj, PE) if ver == "base" else (ROOT / PE).read_text(encoding="utf-8")} for ver in ("base", "new")}
    for rel in (PR, PE):
        b, n = top_names(srcs["base"][rel]), top_names(srcs["new"][rel])
        changed = sorted(k for k in set(b) | set(n) if b.get(k) != n.get(k))
        print(f"{rel}: 바뀐 최상위 노드 {changed}")
    pre = inputs()
    for k, v in pre.items():
        print(f"입력 전 {k}: {v}")
    res = {}
    with tempfile.TemporaryDirectory(prefix=f"a232-inv-{os.getpid()}-", dir=tempfile.gettempdir()) as t:
        tmp = pathlib.Path(t).resolve()
        for guard in (ROOT.resolve(), PRIMARY.resolve()):
            assert guard != tmp and guard not in tmp.parents, f"실행 폴더가 저장소 안: {tmp}"
        env = {**os.environ, "GOCACHE": str(tmp / "gocache"), "GOFLAGS": "-buildvcs=false"}
        for ver, files in srcs.items():
            d = tmp / ver
            for rel, text in files.items():
                (d / rel).parent.mkdir(parents=True, exist_ok=True)
                (d / rel).write_text(text, encoding="utf-8")
            for name in LINKS:
                os.symlink(DATA / name, d / REL / name)
            # 프로브 바이너리: 작업 트리에서 overlay 로 base · new 를 빌드(저장소 파일 무변경)
            replace = {}
            if ver == "base":
                for rel, existed in GO_CHANGED.items():
                    if existed:
                        (tmp / "base-go").mkdir(exist_ok=True)
                        p = tmp / "base-go" / pathlib.Path(rel).name
                        p.write_text(blob(obj, rel), encoding="utf-8")
                        replace[str(ROOT / rel)] = str(p)
                    else:
                        replace[str(ROOT / rel)] = ""
            (tmp / f"overlay-{ver}.json").write_text(json.dumps({"Replace": replace}))
            b = subprocess.run(["go", "build", f"-overlay={tmp / f'overlay-{ver}.json'}", "-o", str(tmp / f"probe-{ver}"), f"./{PKG}"],
                               cwd=ROOT, capture_output=True, text=True, env=env)
            assert b.returncode == 0, b.stderr
        compare = REL + "/shadow-ledger-compare"
        for a in PREREG_ARGS:
            for ver in srcs:
                record(res, (ver, "prereg_eval " + " ".join(a)),
                       subprocess.run([sys.executable, "-I", "-B", str(tmp / ver / PR), *a], cwd=tmp / ver, capture_output=True, timeout=1800))
        for ver in srcs:
            record(res, (ver, "profile_eval compare"),
                   subprocess.run([sys.executable, "-B", str(tmp / ver / PE), str(tmp / ver / compare / "ledger.jsonl"), "--states",
                                   str(tmp / ver / compare / "states")], cwd=tmp / ver, capture_output=True, timeout=1800))
        for ver in srcs:
            record(res, (ver, "probe report --compare"),
                   subprocess.run([str(tmp / f"probe-{ver}"), "report", "--compare", "--ledger", str(tmp / ver / compare / "ledger.jsonl")],
                                  cwd=tmp, capture_output=True, timeout=1800, env={"PATH": "/usr/bin:/bin", "HOME": str(tmp)}))
    post = inputs()
    print(f"입력 전후 동일 = {pre == post}")
    ok = pre == post
    for what in sorted({k[1] for k in res}):
        eq = res[("base", what)] == res[("new", what)]
        ok &= eq and res[("base", what)][1] == 0
        print(f"{what}: base = new {eq}")
    print(f"판정: {'IDENTICAL' if ok else 'DIFFERENT'}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))
