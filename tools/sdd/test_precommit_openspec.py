#!/usr/bin/env python3
"""pre-commit 훅이 커밋이 건드린 OpenSpec change 를 strict 로 검증하는지 잰다 (a234).

왜 이게 필요한가
----------------
a233 에서 `openspec validate … --strict | tail -1` 로 결과를 줄여 보다가 strict 경고(요구사항 500자 초과)를
놓친 채 커밋했다(ee8f6f8e4). 사람이 조심할 일이 아니라 커밋 경로가 막아야 한다. 판정 대상은 **이번 커밋이
건드린 change 만**이다 — 저장소 전체 strict 는 옛 change · main spec 경고로 모든 커밋을 막는다(proposal 실측).

무엇을 관찰하는가 (design.md D5)
--------------------------------
- 훅은 저장소의 `.githooks/pre-commit` 을 임시 저장소에 복사해 `core.hooksPath` 로 건다. 실제 저장소의
  설정은 읽지도 쓰지도 않는다. 임시 저장소는 만든 직후 `rev-parse --show-toplevel` 로 뿌리를 단언한다
  (리뷰 픽스처가 실제 저장소에 떨어진 이력, 2026-09-25).
- 판정마다 `git commit` 과 `git hook run pre-commit` 둘 다로 잰다(`git commit` 이 훅을 조용히 건너뛰는
  경로가 있었다). 커밋 성패는 rc 만이 아니라 HEAD 가 움직였는지로도 본다.
- 진짜 openspec 갈래는 CLI 가 없으면 사유를 대고 건너뛴다(CI 에는 openspec 이 없다). 「실행 0」 과
  「CLI 없음」 갈래는 가짜 openspec · 지운 PATH 로 재므로 CI 에서도 돈다.
- 기억 검사(`scripts/memory_index.py`)는 이 시험의 대상이 아니라 rc 전달만 본다 — 가짜로 바꿔 끼운다.
"""

from __future__ import annotations

import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
HOOK = ROOT / ".githooks" / "pre-commit"
OPENSPEC = shutil.which("openspec")
NEEDS_OPENSPEC = unittest.skipUnless(OPENSPEC, "openspec CLI 가 PATH 에 없다 — 진짜 CLI 갈래는 건너뛴다")

# openspec 이 없는 PATH. 시험마다 정말 없는지 다시 단언한다(없는 도구는 깨끗하다고 보고한다).
BARE_PATH = "/usr/bin:/bin"
# openspec 1.16.0 은 기본으로 사용 통계를 보낸다. 시험은 끄고 돈다(훅도 끈다 — 시험 5 에서 단언).
QUIET = {"OPENSPEC_TELEMETRY": "0", "DO_NOT_TRACK": "1"}

WARN_ID = "a901-warn"
CLEAN_ID = "a902-clean"
LONG = "위젯은 요청마다 응답을 기록해야 한다(SHALL). " + "이 문장은 strict 경고를 만들기 위해 길게 늘인 서술이다. " * 20
# openspec 1.16.0 의 경고 문구 전문(2.1 실측). 잘리면 이 문장이 통째로 안 나온다.
WARN_TEXT = (
    "Requirement text is very long (>500 characters). Move examples and edge cases into scenarios, "
    "or split it into separate requirements that each state one behavior."
)

MEMORY_OK = "import sys\nprint('memory stub ok')\nsys.exit(0)\n"
MEMORY_FAIL = "import sys\nprint('memory stub FAIL', file=sys.stderr)\nsys.exit(1)\n"

# 호출을 기록하는 가짜 openspec. argv · cwd · 텔레메트리 env 를 한 줄씩 남기고 rc 0.
FAKE_OPENSPEC = """#!/usr/bin/env python3
import json, os, sys
with open(os.environ["FAKE_OPENSPEC_LOG"], "a", encoding="utf-8") as f:
    f.write(json.dumps({"argv": sys.argv[1:], "cwd": os.getcwd(),
                        "telemetry": os.environ.get("OPENSPEC_TELEMETRY")}) + "\\n")
print("fake openspec valid")
"""


def write(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def change_files(base: Path, rel: str, *, warn: bool) -> None:
    """change 하나. warn = 요구 문장 500자 초과(strict 에서만 경고), 아니면 strict valid."""
    write(base / "proposal.md", "## Why\n시험 픽스처의 change 다.\n\n## What Changes\n- 위젯이 응답을 기록한다.\n")
    write(base / "tasks.md", "## 1. 작업\n\n- [x] 1.1 끝났다\n")
    text = LONG if warn else "위젯은 응답을 기록해야 한다(SHALL)."
    write(
        base / "specs" / "widget" / "spec.md",
        f"## ADDED Requirements\n### Requirement: 위젯은 응답을 기록한다 {rel}\n{text}\n\n"
        "#### Scenario: 기록\n- **WHEN** 응답하면\n- **THEN** 기록한다\n",
    )


class Repo:
    """임시 git 저장소 하나. 훅 사본을 `core.hooksPath` 로 걸고, 가짜 기억 검사를 커밋해 둔다."""

    def __init__(self, case: unittest.TestCase) -> None:
        self._tmp = tempfile.TemporaryDirectory(prefix="a234-precommit-")
        case.addCleanup(self._tmp.cleanup)
        top = Path(self._tmp.name).resolve()
        self.path = top / "repo"
        self.bin = top / "bin"
        self.log = top / "openspec-calls.log"
        self.path.mkdir()
        self.bin.mkdir()
        self.git("init", "-q", "-b", "main")
        # 뿌리 단언: 이 뒤의 모든 git 쓰기는 임시 저장소에만 떨어져야 한다.
        root = self.git("rev-parse", "--show-toplevel").stdout.strip()
        case.assertEqual(Path(root).resolve(), self.path)
        self.git("config", "user.name", "a234-test")
        self.git("config", "user.email", "a234@test.invalid")
        self.git("config", "commit.gpgsign", "false")
        hooks = self.path / ".githooks"
        hooks.mkdir()
        shutil.copy2(HOOK, hooks / "pre-commit")
        (hooks / "pre-commit").chmod(0o755)
        self.git("config", "core.hooksPath", str(hooks))
        write(self.path / "scripts" / "memory_index.py", MEMORY_OK)
        write(self.path / "openspec" / "project.md", "# 시험 프로젝트\n")
        write(self.path / "openspec" / "specs" / ".keep", "")
        write(self.path / "README.md", "시험 저장소\n")
        self.git("add", "-A")
        self.git("commit", "-q", "--no-verify", "-m", "init")
        self.case = case

    # ---- git ----------------------------------------------------------------

    def git(self, *args: str, env: dict | None = None, check: bool = True) -> subprocess.CompletedProcess:
        return subprocess.run(
            ["git", "-C", str(self.path), *args],
            capture_output=True,
            text=True,
            env=env if env is not None else {**os.environ, **QUIET},
            check=check,
        )

    def head(self) -> str:
        return self.git("rev-parse", "HEAD").stdout.strip()

    def change(self, cid: str, *, warn: bool) -> Path:
        base = self.path / "openspec" / "changes" / cid
        change_files(base, cid, warn=warn)
        return base

    def commit_base(self, *paths: str) -> None:
        """시험 전제를 훅 없이 커밋해 둔다(훅이 판정할 대상이 아님)."""
        self.git("add", "--", *paths)
        self.git("commit", "-q", "--no-verify", "-m", "fixture")

    # ---- 환경 ---------------------------------------------------------------

    def env_real(self) -> dict:
        return {**os.environ, **QUIET}

    def env_fake(self) -> dict:
        fake = self.bin / "openspec"
        fake.write_text(FAKE_OPENSPEC, encoding="utf-8")
        fake.chmod(0o755)
        # 가짜가 이기는지 시험 자신이 단언한다 — 진짜가 앞이면 「실행 0」 이 거짓 초록이 된다.
        path = f"{self.bin}:{os.environ['PATH']}"
        self.case.assertEqual(shutil.which("openspec", path=path), str(fake))
        env = {**os.environ, "PATH": path, "FAKE_OPENSPEC_LOG": str(self.log)}
        env.pop("OPENSPEC_TELEMETRY", None)  # 훅이 스스로 끄는지 보려고 비워 둔다
        env.pop("DO_NOT_TRACK", None)
        return env

    def env_bare(self) -> dict:
        self.case.assertIsNone(shutil.which("openspec", path=BARE_PATH))
        self.case.assertIsNotNone(shutil.which("git", path=BARE_PATH))
        return {**os.environ, **QUIET, "PATH": BARE_PATH}

    def calls(self) -> list[str]:
        return self.log.read_text(encoding="utf-8").splitlines() if self.log.exists() else []

    # ---- 판정: 두 경로 -------------------------------------------------------

    def judge(self, env: dict) -> dict:
        """스테이징을 그대로 두고 `git hook run` 을 먼저, 그다음 `git commit` 을 잰다."""
        hook = self.git("hook", "run", "pre-commit", env=env, check=False)
        before = self.head()
        commit = self.git("commit", "-m", "under test", env=env, check=False)
        moved = self.head() != before
        return {"hook": hook, "commit": commit, "moved": moved}

    def assert_blocked(self, r: dict) -> None:
        self.case.assertNotEqual(r["hook"].returncode, 0, r["hook"].stderr)
        self.case.assertNotEqual(r["commit"].returncode, 0, r["commit"].stderr)
        self.case.assertFalse(r["moved"], "커밋이 막혀야 하는데 HEAD 가 움직였다")

    def assert_passed(self, r: dict) -> None:
        self.case.assertEqual(r["hook"].returncode, 0, r["hook"].stderr + r["hook"].stdout)
        self.case.assertEqual(r["commit"].returncode, 0, r["commit"].stderr + r["commit"].stdout)
        self.case.assertTrue(r["moved"], "커밋이 성공해야 하는데 HEAD 가 그대로다")


class PrecommitOpenspecTest(unittest.TestCase):
    def setUp(self) -> None:
        self.repo = Repo(self)

    @NEEDS_OPENSPEC
    def test_1_warning_change_staged_blocks_with_full_text(self) -> None:
        """① 500자 초과 요구사항 change 스테이징 → 실패, stderr 에 경고 문구 전문."""
        self.repo.change(WARN_ID, warn=True)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_blocked(r)
        for key in ("hook", "commit"):
            self.assertIn(WARN_TEXT, r[key].stderr)
            self.assertIn(WARN_ID, r[key].stderr)

    @NEEDS_OPENSPEC
    def test_2_clean_change_staged_commits(self) -> None:
        """② 경고 0 change → 성공."""
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        self.assertIn(f"Change '{CLEAN_ID}' is valid", r["hook"].stderr)

    @NEEDS_OPENSPEC
    def test_3_staged_warning_fixed_only_in_worktree_blocks(self) -> None:
        """③ 스테이징은 경고 · 작업 트리는 고침 → 실패(스테이징 바이트를 판정)."""
        base = self.repo.change(WARN_ID, warn=True)
        self.repo.git("add", "-A")
        change_files(base, WARN_ID, warn=False)
        self.assertIn("M", self.repo.git("status", "--porcelain").stdout)  # 작업 트리가 정말 다르다
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_blocked(r)
        self.assertIn(WARN_TEXT, r["hook"].stderr)

    @NEEDS_OPENSPEC
    def test_4_staged_clean_worktree_warning_commits(self) -> None:
        """④ 스테이징은 깨끗 · 작업 트리는 경고 → 성공."""
        base = self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        change_files(base, CLEAN_ID, warn=True)
        self.assertIn("M", self.repo.git("status", "--porcelain").stdout)
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)

    def test_5_commit_outside_openspec_runs_openspec_zero_times(self) -> None:
        """⑤ `openspec/` 밖만 바꾼 커밋 → openspec 실행 0. 양성 대조군: change 를 스테이징하면 1회."""
        env = self.repo.env_fake()
        write(self.repo.path / "README.md", "바뀐 내용\n")
        self.repo.git("add", "-A")
        r = self.repo.judge(env)
        self.repo.assert_passed(r)
        self.assertEqual(self.repo.calls(), [], "openspec 밖만 바꿨는데 openspec 이 불렸다")

        # 양성 대조군: 같은 가짜가 change 스테이징에서는 불린다 — 계측기가 눈멀지 않았음.
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        r = self.repo.judge(env)
        self.repo.assert_passed(r)
        calls = self.repo.calls()
        self.assertEqual(len(calls), 2, calls)  # hook run 1 + commit 1
        for line in calls:
            self.assertIn(f'"argv": ["validate", "{CLEAN_ID}", "--strict", "--no-interactive"]', line)
            self.assertIn('"telemetry": "0"', line)
            self.assertNotIn(str(self.repo.path), line)  # cwd 는 작업 트리가 아니다

    @NEEDS_OPENSPEC
    def test_6_untouched_warning_change_does_not_block(self) -> None:
        """⑥ 경고 change 가 저장소에 있어도 건드리지 않은 커밋 → 성공(다른 change 를 건드려도)."""
        self.repo.change(WARN_ID, warn=True)
        self.repo.commit_base("openspec/")
        self.repo.change(CLEAN_ID, warn=False)
        write(self.repo.path / "README.md", "바뀐 내용\n")
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        self.assertNotIn(WARN_ID, r["hook"].stderr)

    def test_7_openspec_missing_with_change_staged_blocks(self) -> None:
        """⑦ PATH 에 openspec 없음 + change 스테이징 → 실패 · 안내 문구 · 대상 id."""
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_bare())
        self.repo.assert_blocked(r)
        for key in ("hook", "commit"):
            self.assertIn("openspec CLI 없음", r[key].stderr)
            self.assertIn(CLEAN_ID, r[key].stderr)

    def test_8_memory_check_failure_is_not_masked(self) -> None:
        """⑧ 기억 검사 실패 + 깨끗한 change → 실패. 뒤의 openspec 검사도 돌아 둘 다 보인다."""
        write(self.repo.path / "scripts" / "memory_index.py", MEMORY_FAIL)
        self.repo.commit_base("scripts/memory_index.py")
        env = self.repo.env_fake()  # openspec 은 rc 0 — 마지막 명령 rc 가 훅 rc 가 되면 통과해 버린다
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        r = self.repo.judge(env)
        self.repo.assert_blocked(r)
        self.assertIn("memory stub FAIL", r["hook"].stderr)
        self.assertEqual(len(self.repo.calls()), 2, "기억 검사 실패 뒤에도 openspec 검사가 돌아야 한다")

    @NEEDS_OPENSPEC
    def test_9_archive_move_is_not_validated(self) -> None:
        """⑨ archive 커밋 모양(change 삭제 + archive/ 추가) → 옮긴 change 를 검증하지 않고 성공."""
        self.repo.change(WARN_ID, warn=True)
        self.repo.commit_base("openspec/")
        (self.repo.path / "openspec" / "changes" / "archive").mkdir()
        self.repo.git("mv", f"openspec/changes/{WARN_ID}", f"openspec/changes/archive/2026-12-07-{WARN_ID}")
        staged = self.repo.git("diff", "--cached", "--no-renames", "--name-only").stdout
        self.assertIn(f"openspec/changes/{WARN_ID}/proposal.md", staged)  # 삭제 쪽도 스테이징에 있다
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        self.assertNotIn(WARN_TEXT, r["hook"].stderr)

    @NEEDS_OPENSPEC
    def test_10_one_failing_change_among_several_blocks(self) -> None:
        """⑩ (D5 밖 보강) 경고 change 와 깨끗한 change 를 함께 스테이징 → 실패.
        id 는 정렬돼 경고 change 가 먼저, 깨끗한 change 가 마지막 — 마지막 rc 만 보면 통과해 버린다."""
        self.assertLess(WARN_ID, CLEAN_ID)
        self.repo.change(WARN_ID, warn=True)
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_blocked(r)
        self.assertIn(WARN_TEXT, r["hook"].stderr)
        self.assertIn(f"Change '{CLEAN_ID}' is valid", r["hook"].stderr)


if __name__ == "__main__":
    unittest.main()
