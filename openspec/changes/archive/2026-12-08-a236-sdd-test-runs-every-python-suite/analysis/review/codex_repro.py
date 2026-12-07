#!/usr/bin/env python3
"""a236 외부 리뷰(Codex) 발견 재현 — 임시 저장소에서만 실행기를 돌려 rc 와 실행 흔적을 잼.

임시 저장소는 mkdtemp 아래, 물려받은 GIT_* 를 버리고 `git -C <절대경로>` 만 씀(시험의 TempRepo 와 같은 격리).
실제 저장소에는 읽기(`git ls-files`)만 함.

사용: `TMPDIR=<임시> python3 -I -B <이 파일>`
"""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"],
                           capture_output=True, text=True, check=True).stdout.strip())
RUNNER = REPO / "tools/sdd/run_python_suites.py"
PASS = "import unittest\n\n\nclass T(unittest.TestCase):\n    def test_ok(self):\n        pass\n"
FAIL = "import unittest\n\n\nclass T(unittest.TestCase):\n    def test_boom(self):\n        self.fail('boom')\n"
ENV = {**{k: v for k, v in os.environ.items() if not k.startswith("GIT_")},
       "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull}


def repo(files: dict[str, tuple[str, bool]]) -> Path:
    base = Path(tempfile.mkdtemp(prefix="a236-codex-")).resolve()
    path = base / "repo"
    path.mkdir()
    env = {**ENV, "GIT_CEILING_DIRECTORIES": str(base)}
    subprocess.run(["git", "-C", str(path), "init", "-q"], env=env, check=True)
    top = subprocess.run(["git", "-C", str(path), "rev-parse", "--show-toplevel"],
                         env=env, capture_output=True, text=True, check=True).stdout.strip()
    assert Path(top).resolve() == path, top
    for rel, (body, track) in files.items():
        (path / rel).parent.mkdir(parents=True, exist_ok=True)
        (path / rel).write_text(body, encoding="utf-8")
        if track:
            subprocess.run(["git", "-C", str(path), "add", "--", rel], env=env, check=True)
    return path


def run(path: Path, env: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
    return subprocess.run([sys.executable, str(RUNNER), str(path)], cwd=path.parent,
                          env=env or {**ENV, "GIT_CEILING_DIRECTORIES": str(path.parent)},
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=300)


def show(name: str, done: subprocess.CompletedProcess[str]) -> None:
    ran = [l for l in done.stdout.splitlines() if l.startswith(("== ", "Ran ", "FAIL:", "ERROR:"))]
    print(f"{name}: rc {done.returncode} — {' | '.join(ran)}")


def main() -> int:
    bases: list[Path] = []
    try:
        # #2 추적되나 작업 트리에서 지운 실패 시험(같은 폴더에 통과 시험이 있음)
        p = repo({"a/test_ok.py": (PASS, True), "a/test_gone.py": (FAIL, True)})
        bases.append(p.parent)
        (p / "a/test_gone.py").unlink()
        show("#2 추적 · 디스크에 없는 실패 시험", run(p))

        # #3 이름이 식별자가 아닌 추적 실패 시험(같은 폴더에 통과 시험이 있음)
        p = repo({"a/test_ok.py": (PASS, True), "a/test_broken-name.py": (FAIL, True)})
        bases.append(p.parent)
        show("#3 test_broken-name.py(추적 · 실패)", run(p))

        # #4 추적 폴더 안의 추적 안 된 실패 시험
        p = repo({"a/test_ok.py": (PASS, True), "a/test_local.py": (FAIL, False)})
        bases.append(p.parent)
        show("#4 추적 폴더 안 추적 안 된 실패 시험", run(p))

        # #1 연결 worktree 에서 `git rebase -x` 류가 내보내는 GIT_DIR(자기 git 디렉터리)로 실제 저장소 후보를 잼 — 읽기만
        sys.path.insert(0, str(RUNNER.parent))
        import run_python_suites as r
        plain = r.collect(REPO)
        gitdir = subprocess.run(["git", "-C", str(REPO), "rev-parse", "--absolute-git-dir"],
                                capture_output=True, text=True, check=True).stdout.strip()
        old = os.environ.get("GIT_DIR")
        os.environ["GIT_DIR"] = gitdir
        try:
            with_dir = r.collect(REPO)
        finally:
            if old is None:
                os.environ.pop("GIT_DIR")
            else:
                os.environ["GIT_DIR"] = old
        print(f"#1 실제 저장소 후보: GIT_* 없음 {len(plain)}곳 · GIT_DIR={gitdir} {len(with_dir)}곳 · 같음 {plain == with_dir}")

        # #3 · #5 오늘 저장소 모양: 추적 test_*.py 중 이름이 식별자가 아닌 것 · 경로에 \r 이 든 것
        out = subprocess.run(["git", "-C", str(REPO), "ls-files", "-z", "--", ":(glob)**/test_*.py"],
                             capture_output=True, check=True).stdout
        paths = [p for p in out.split(b"\0") if p]
        bad_stem = [p for p in paths if not Path(p.decode()).stem.isidentifier()]
        has_cr = [p for p in paths if b"\r" in p]
        print(f"#3 · #5 오늘 추적 test_*.py {len(paths)}개 — 식별자 아닌 이름 {len(bad_stem)} · 경로에 CR {len(has_cr)}")
    finally:
        for b in bases:
            shutil.rmtree(b, ignore_errors=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
