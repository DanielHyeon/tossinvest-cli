#!/usr/bin/env python3
"""a230 3.3 불변 하네스: 편집 전(git 객체)과 작업 트리 prereg_eval.py 를 실 원장(읽기 전용)으로 돌려 stdout 바이트를 대조함.

- 두 판을 저장소 밖 폴더(실행마다 pid)에 복사하고 원장 · state · 영수증은 primary checkout 의 것을 심링크로 붙임(쓰기 없음).
- 출력은 sha256 · 바이트 수 · rc 만 적음. --d2 집계 수치 · 판정 칸은 화면에도 파일에도 옮기지 않음(사전등록 §8 — 창 끝 전 실행은 중간 집계).
- 원장 sha256 · state/영수증 폴더 (파일 수, 최신 mtime) 를 실행 전후로 대조해 입력이 그대로였음을 보임.
- 생산 판정 코드 diff 0 을 AST 로도 봄: d2_self_test 밖 모든 최상위 노드의 ast.dump 가 두 판에서 같아야 함.

사용: python3 -I -B invariance_real_ledger.py [git 객체(기본 6bd2f0e5e)]
"""
import ast
import hashlib
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
# 실 원장은 primary checkout(worktree 목록의 첫 항목)에만 있음 — 경로를 박지 않고 git 에게 물음
PRIMARY = pathlib.Path(subprocess.run(["git", "-C", str(ROOT), "worktree", "list", "--porcelain"], capture_output=True,
                                      text=True, check=True).stdout.splitlines()[0].split(" ", 1)[1])
REL = "openspec/changes/a128-jev-shadow-judgment-probe/analysis"
DATA = PRIMARY / REL
LINKS = ("shadow-ledger", "shadow-ledger-compare", "d2-receipts")
ARGS = (["--window", "in-sample"], ["--calibrate-x"], ["--d2"])


def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def inputs():
    """입력 지문: 원장 sha256 과 폴더 (파일 수, 최신 mtime_ns)."""
    out = {f"{d}/ledger.jsonl": sha(DATA / d / "ledger.jsonl") for d in ("shadow-ledger", "shadow-ledger-compare")}
    for d in ("shadow-ledger/states", "shadow-ledger-compare/states", "d2-receipts"):
        ents = [e.stat().st_mtime_ns for e in os.scandir(DATA / d)] if (DATA / d).is_dir() else []
        out[d] = (len(ents), max(ents, default=0))
    return out


def outside_self_test(src):
    return [ast.dump(n) for n in ast.parse(src).body if getattr(n, "name", None) != "d2_self_test"]


def main(argv):
    obj = argv[1] if len(argv) > 1 else "6bd2f0e5e"
    srcs = {"base": subprocess.run(["git", "-C", str(ROOT), "cat-file", "-p", f"{obj}:{REL}/prereg_eval.py"],
                                   capture_output=True, text=True, check=True).stdout,
            "new": (ROOT / REL / "prereg_eval.py").read_text(encoding="utf-8")}
    same_ast = outside_self_test(srcs["base"]) == outside_self_test(srcs["new"])
    print(f"# base = {obj}:{REL}/prereg_eval.py, new = 작업 트리. 데이터 = primary checkout {REL}/ (심링크, 읽기 전용)")
    print(f"src sha256 base {hashlib.sha256(srcs['base'].encode()).hexdigest()} new {hashlib.sha256(srcs['new'].encode()).hexdigest()}")
    print(f"AST: d2_self_test 밖 최상위 노드 동일 = {same_ast}")
    pre = inputs()
    for k, v in pre.items():
        print(f"입력 전 {k}: {v}")
    res = {}
    with tempfile.TemporaryDirectory(prefix=f"a230-run-{os.getpid()}-", dir=os.environ.get("TMPDIR")) as tmp:
        tmp = pathlib.Path(tmp).resolve()
        assert ROOT not in tmp.parents and PRIMARY not in tmp.parents, f"실행 폴더가 저장소 안: {tmp}"
        for ver, src in srcs.items():
            d = tmp / ver
            d.mkdir()
            (d / "prereg_eval.py").write_text(src, encoding="utf-8")
            for name in LINKS:
                os.symlink(DATA / name, d / name)
        for a in ARGS:
            for ver in srcs:
                done = subprocess.run([sys.executable, "-I", "-B", str(tmp / ver / "prereg_eval.py"), *a],
                                      capture_output=True, timeout=1800)
                h = hashlib.sha256(done.stdout).hexdigest()
                res[(ver, " ".join(a))] = (h, done.returncode)
                print(f"{ver} {' '.join(a)}: rc={done.returncode} stdout sha256 {h} {len(done.stdout)}B "
                      f"stderr {len(done.stderr)}B", flush=True)
        shutil.rmtree(tmp / "base")
        shutil.rmtree(tmp / "new")
    post = inputs()
    print(f"입력 전후 동일 = {pre == post}")
    ok = same_ast and pre == post
    for a in ARGS:
        k = " ".join(a)
        eq = res[("base", k)] == res[("new", k)]
        ok &= eq and res[("base", k)][1] == 0
        print(f"{k}: base = new {eq}")
    print(f"판정: {'IDENTICAL' if ok else 'DIFFERENT'}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))
