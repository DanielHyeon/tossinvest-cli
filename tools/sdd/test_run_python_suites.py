"""`tools/sdd/run_python_suites.py` 시험(a236 design D5).

손 목록이 새 시험 폴더를 조용히 빠뜨린 것이 이 실행기의 이유임. 그래서 시험은 「무엇을 도는가」
(추적 · openspec 제외)와 「실패가 실패로 보이는가」(계속 돌기 · rc 5 · 검사 0)를 함께 잼.

임시 저장소는 매번 새 mkdtemp 아래에 만들고, `git -C <절대경로>` 만 쓰며, `git add` 전에
toplevel 이 그 임시 폴더인지 단언함 — 리뷰 픽스처가 실제 저장소에 떨어진 사고(2026-09-25) 방지.
"""

from __future__ import annotations

import contextlib
import io
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import run_python_suites
from test_ci_runs_portable_sdd_checks import recipe

ROOT = Path(__file__).resolve().parents[2]
RUNNER = Path(__file__).resolve().parent / "run_python_suites.py"

PASS = "import unittest\n\n\nclass T(unittest.TestCase):\n    def test_ok(self):\n        pass\n"
FAIL = (
    "import unittest\n\n\nclass T(unittest.TestCase):\n"
    "    def test_boom(self):\n        self.fail('boom')\n"
)
EMPTY = "import unittest\n"

# 2026-12-08 실측한 13곳 — 특히 손 목록 밖이던 a128 · auth-helper 가 빠지면 안 됨
EXPECTED_DIRS = {
    "auth-helper/tests",
    "scripts",
    "tools/a128-jev-shadow-probe",
    "tools/a145-jev-offline-analysis",
    "tools/a147-jev-mfi-offline",
    "tools/a151-compare-stop-policies-offline",
    "tools/a152-qualify-volume-profile-evidence",
    "tools/a153-evaluate-cost-aware-strategy-variants",
    "tools/deploy",
    "tools/logic-map",
    "tools/pm",
    "tools/sdd",
    "tools/sdd-history",
}

PREREG_LINE = (
    "python3 -I -B openspec/changes/a128-jev-shadow-judgment-probe/analysis/"
    "prereg_eval.py --self-test"
)


class TempRepo:
    """mkdtemp 아래 격리된 git 저장소. 시스템 · 전역 git 설정과 상위 저장소를 차단함."""

    def __init__(self, test: unittest.TestCase, init: bool = True) -> None:
        self.base = Path(tempfile.mkdtemp(prefix="a236-")).resolve()
        test.addCleanup(shutil.rmtree, self.base, ignore_errors=True)
        self.path = self.base / "repo"
        self.path.mkdir()
        # 물려받은 GIT_*(GIT_DIR · GIT_INDEX_FILE 등)는 -C 와 ceiling 을 무시하고 바깥 저장소를 가리키므로 버림
        self.env = {
            **{k: v for k, v in os.environ.items() if not k.startswith("GIT_")},
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_CONFIG_GLOBAL": os.devnull,
            # 상위 폴더의 stray .git(/tmp/.git 사고)을 저장소로 잡지 않게 함
            "GIT_CEILING_DIRECTORIES": str(self.base),
        }
        if init:
            self.git("init", "-q")
            top = self.git("rev-parse", "--show-toplevel").stdout.strip()
            test.assertEqual(Path(top).resolve(), self.path, "임시 저장소 toplevel 불일치")

    def git(self, *args: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            ["git", "-C", str(self.path), *args],
            env=self.env, capture_output=True, text=True, check=True,
        )

    def write(self, rel: str, body: str, track: bool = True) -> None:
        target = self.path / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(body, encoding="utf-8")
        if track:
            self.git("add", "--", rel)

    def run(self) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, str(RUNNER), str(self.path)],
            cwd=self.base, env=self.env, stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT, text=True, timeout=300,
        )


class RunPythonSuitesTests(unittest.TestCase):
    def test_1_runs_every_tracked_test_dir(self) -> None:
        repo = TempRepo(self)
        repo.write("a/test_a.py", PASS)
        repo.write("a/test_a2.py", PASS)  # 같은 폴더의 파일 둘 — 폴더는 한 번만 돌아야 함
        repo.write("b/c/test_c.py", PASS)
        done = repo.run()
        self.assertEqual(done.returncode, 0, done.stdout)
        self.assertEqual(done.stdout.count("== a\n"), 1, done.stdout)
        self.assertIn("== b/c\n", done.stdout)
        # 머리 줄은 실행 전에 찍히므로 실행 증거가 아님 — 폴더마다 unittest 의 「Ran N」 을 봄(외부 리뷰 #6)
        a_out, bc_out = done.stdout.split("== a\n", 1)[1].split("== b/c\n", 1)
        self.assertIn("Ran 2 tests in", a_out)
        self.assertIn("Ran 1 test in", bc_out)

    def test_2_skips_openspec_harness_tests(self) -> None:
        repo = TempRepo(self)
        repo.write("a/test_a.py", PASS)
        repo.write("openspec/changes/x/analysis/test_a.py", FAIL)
        # 제외는 저장소 루트의 openspec/ 만 — 경로 중간에 openspec/ 가 든 폴더는 돌아야 함
        repo.write("tools/openspec/test_t.py", PASS)
        done = repo.run()
        self.assertIn("== a\n", done.stdout)
        self.assertIn("== tools/openspec\n", done.stdout)
        self.assertNotIn("== openspec", done.stdout)
        self.assertEqual(done.returncode, 0, done.stdout)

    def test_3_failure_keeps_running_and_is_summarised(self) -> None:
        repo = TempRepo(self)
        repo.write("bad/test_bad.py", FAIL)  # 정렬상 먼저 — 첫 실패에서 멈추면 good 이 안 돎
        repo.write("good/test_good.py", PASS)
        done = repo.run()
        self.assertEqual(done.returncode, 1, done.stdout)
        self.assertIn("== bad\n", done.stdout)
        self.assertIn("== good\n", done.stdout)
        tail = done.stdout.split("== good\n", 1)[1]
        self.assertIn("실패", tail)
        self.assertIn("bad", tail)

    def test_4_untracked_test_file_is_not_run(self) -> None:
        repo = TempRepo(self)
        repo.write("a/test_a.py", PASS)
        repo.write("u/test_u.py", FAIL, track=False)
        done = repo.run()
        self.assertIn("== a\n", done.stdout)
        self.assertNotIn("== u", done.stdout)
        self.assertEqual(done.returncode, 0, done.stdout)

    def test_5_dir_with_zero_tests_fails(self) -> None:
        repo = TempRepo(self)
        repo.write("a/test_a.py", PASS)
        repo.write("e/test_empty.py", EMPTY)
        done = repo.run()
        self.assertIn("== e\n", done.stdout)
        self.assertEqual(done.returncode, 1, done.stdout)

    def test_6_no_tracked_tests_is_check_zero(self) -> None:
        repo = TempRepo(self)
        repo.write("u/test_u.py", PASS, track=False)
        done = repo.run()
        self.assertEqual(done.returncode, 1, done.stdout)
        self.assertIn("검사 0", done.stdout)

    def test_6b_not_a_git_repo_fails(self) -> None:
        repo = TempRepo(self, init=False)
        repo.write("a/test_a.py", PASS, track=False)
        done = repo.run()
        self.assertEqual(done.returncode, 1, done.stdout)
        self.assertNotIn("== a", done.stdout)
        # 「검사 0」 가드도 rc 1 을 내므로 git 실패 가드만 내는 문구로 가름
        self.assertIn("git ls-files 실패", done.stdout)
        self.assertNotIn("검사 0", done.stdout)

    def test_7_real_repo_candidates_cover_known_dirs(self) -> None:
        # 실행기 자신의 기본 경로(인자 없는 `make sdd-test` 가 타는 것)를 씀 — 시험 쪽 ROOT 를 넘기면 그 경로를 안 지남
        found = run_python_suites.collect(run_python_suites.ROOT)
        missing = EXPECTED_DIRS - set(found)
        self.assertEqual(missing, set(), f"후보에서 빠진 폴더: {sorted(missing)}")
        self.assertEqual([d for d in found if d.startswith("openspec/")], [])

    def test_9_inherited_git_env_cannot_reach_outer_repo(self) -> None:
        # 연결 worktree 의 `git rebase -x` · 훅은 GIT_DIR 을 내보냄 — 픽스처가 그것을 물려받으면
        # `git -C <임시>` 도 바깥 저장소 index 에 씀(리뷰 red-team 재현, 2026-12-08)
        outer = TempRepo(self)
        with mock.patch.dict(os.environ, {"GIT_DIR": str(outer.path / ".git")}):
            repo = TempRepo(self)
            repo.write("a/test_a.py", PASS)
        self.assertEqual(outer.git("ls-files").stdout, "")
        self.assertEqual(repo.git("ls-files").stdout, "a/test_a.py\n")

    def test_10_no_argument_uses_runner_root_not_cwd(self) -> None:
        # 인자 없는 호출(make sdd-test)의 기본 경로가 cwd 가 아니라 실행기 자신의 ROOT 인지(외부 리뷰 #7).
        # 실제 스위트를 돌지 않게 collect 를 실패시키고, cwd 를 ROOT 밖으로 옮겨 둘을 가름
        elsewhere = Path(tempfile.mkdtemp(prefix="a236-cwd-")).resolve()
        self.addCleanup(shutil.rmtree, elsewhere, ignore_errors=True)
        with mock.patch.object(run_python_suites, "collect", side_effect=RuntimeError("stop")) as collect, \
                contextlib.chdir(elsewhere), contextlib.redirect_stderr(io.StringIO()):
            rc = run_python_suites.main([])
        self.assertEqual(rc, 1)
        collect.assert_called_once_with(run_python_suites.ROOT)

    def test_8_makefile_sdd_test_uses_runner_not_hand_list(self) -> None:
        _, body = recipe("sdd-test", (ROOT / "Makefile").read_text(encoding="utf-8"))
        self.assertIn("python3 tools/sdd/run_python_suites.py", body)
        self.assertIn(PREREG_LINE, body)
        self.assertIn("go test ./tools/logic-map", body)
        self.assertEqual([line for line in body if "unittest discover -s" in line], [])


if __name__ == "__main__":
    unittest.main()
