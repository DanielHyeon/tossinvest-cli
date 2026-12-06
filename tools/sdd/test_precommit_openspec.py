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

import json
import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[2]
HOOK = ROOT / ".githooks" / "pre-commit"
OPENSPEC = shutil.which("openspec")
NEEDS_OPENSPEC = unittest.skipUnless(OPENSPEC, "openspec CLI 가 PATH 에 없다 — 진짜 CLI 갈래는 건너뛴다")

# openspec 이 없는 PATH. 시험마다 정말 없는지 다시 단언한다(없는 도구는 깨끗하다고 보고한다).
BARE_PATH = "/usr/bin:/bin"
# openspec 1.16.0 은 기본으로 사용 통계를 보낸다. 시험은 끄고 돈다(훅도 끈다 — 시험 5 에서 단언).
QUIET = {"OPENSPEC_TELEMETRY": "0", "DO_NOT_TRACK": "1"}

# 훅이 부르는 openspec 인자(id 앞까지). `--type change` 는 spec 과 같은 이름의 change 를, `--` 는 `-` 로 시작하는 이름을 막는다.
ARGV = ["validate", "--strict", "--no-interactive", "--type", "change", "--"]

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
        self.top = top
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
        self.commit_base(".")
        self.case = case

    # ---- git ----------------------------------------------------------------

    def git(self, *args: str, env: dict | None = None, check: bool = True) -> subprocess.CompletedProcess:
        return subprocess.run(
            ["git", "-C", str(self.path), *args],
            capture_output=True,
            text=True,
            errors="surrogateescape",  # 시험 22 의 UTF-8 아닌 이름이 출력에 그대로 나옴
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
        # 가드: 대상이 이 시험의 임시 루트 밖이면 git 을 부르기 전에 실패(시험 28)
        target = self.path.resolve()
        if not target.is_relative_to(self.top):
            raise AssertionError(f"--no-verify 대상 {target} 이 임시 루트 {self.top} 밖이다")
        self.git("add", "--", *paths)
        # 경고가 이미 있는 상태를 시험 전제로 만들기 위해 훅을 건너뜀 — 임시 저장소 전용
        self.git("commit", "-q", "--no-verify", "-m", "fixture")

    def merge_conflict(self, cid: str, *, warn: bool) -> None:
        """남(main)이 change `cid` 를 고친 뒤, feat 에서 main 을 merge 하면 README 만 충돌하는 상태를 만든다.
        끝나면 MERGE_HEAD 가 있고 README 는 해결 · 스테이징까지 된 상태다."""
        self.change(cid, warn=warn)
        self.commit_base("openspec/")
        self.git("checkout", "-q", "-b", "feat")
        write(self.path / "README.md", "branch\n")
        self.commit_base("README.md")
        self.git("checkout", "-q", "main")
        write(self.path / "README.md", "main\n")
        with open(self.path / "openspec" / "changes" / cid / "tasks.md", "a", encoding="utf-8") as f:
            f.write("- [x] 1.2 main 이 고침\n")
        self.commit_base("README.md", "openspec/")
        self.git("checkout", "-q", "feat")
        m = self.git("merge", "main", check=False)
        self.case.assertNotEqual(m.returncode, 0, m.stdout)  # README 충돌
        self.case.assertEqual(self.git("rev-parse", "-q", "--verify", "MERGE_HEAD", check=False).returncode, 0)
        write(self.path / "README.md", "resolved\n")
        self.git("add", "README.md")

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
            self.assertIn(f'"argv": {json.dumps(ARGV + [CLEAN_ID], ensure_ascii=False)}', line)
            self.assertIn('"telemetry": "0"', line)
            self.assertNotIn(str(self.repo.path), line)  # cwd 는 작업 트리가 아니다
        # 출력하는 명령 문구가 실제로 부른 argv 와 같다(r1 nit)
        self.assertIn(f"pre-commit: openspec {' '.join(ARGV)} {CLEAN_ID}\n", r["hook"].stderr)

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

    # ---- 적대 리뷰 r1 처분 -------------------------------------------------------

    @NEEDS_OPENSPEC
    def test_11_merge_resolution_not_blocked_by_others_warning_change(self) -> None:
        """⑪ (r1 M2) 충돌 merge 해결 커밋 — main 이 고친 남의 경고 change 는 해결 커밋이 만든 변경이 아니므로 막지 않는다."""
        self.repo.merge_conflict(WARN_ID, warn=True)
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        self.assertNotIn(WARN_ID, r["hook"].stderr)

    @NEEDS_OPENSPEC
    def test_12_merge_resolution_that_edits_warning_change_blocks(self) -> None:
        """⑫ (r1 M2) 해결하면서 경고 change 를 직접 고치면(두 부모 어느 쪽과도 다름) 검증해 막는다."""
        self.repo.merge_conflict(WARN_ID, warn=True)
        with open(self.repo.path / "openspec" / "changes" / WARN_ID / "tasks.md", "a", encoding="utf-8") as f:
            f.write("- [x] 1.3 해결하며 고침\n")
        self.repo.git("add", "openspec/")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_blocked(r)
        self.assertIn(WARN_TEXT, r["hook"].stderr)

    @NEEDS_OPENSPEC
    def test_13_rename_between_changes_validates_the_change_left_behind(self) -> None:
        """⑬ (r1 M3-X1) a1 의 유일한 spec 을 a2 로 옮김 → 떠난 a1 이 delta 0 으로 깨지므로 막는다."""
        self.repo.change("a1", warn=False)
        self.repo.change("a2", warn=False)
        self.repo.commit_base("openspec/")
        (self.repo.path / "openspec" / "changes" / "a2" / "specs" / "moved").mkdir()
        self.repo.git("mv", "openspec/changes/a1/specs/widget/spec.md", "openspec/changes/a2/specs/moved/spec.md")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_blocked(r)
        self.assertIn("Change 'a1' has issues", r["hook"].stderr)

    def test_14_id_with_space_is_refused_not_skipped(self) -> None:
        """⑭ (r1 m1) 공백이 든 id → 단어로 쪼개 조용히 건너뛰지 않고 「검증 못 함」 으로 실패."""
        self.repo.change("a903 warn", warn=True)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_fake())
        self.repo.assert_blocked(r)
        self.assertIn("검증 못 함", r["hook"].stderr)
        self.assertIn("a903 warn", r["hook"].stderr)

    def test_15_id_starting_with_dash_is_refused(self) -> None:
        """⑮ (r1 m1) `--help` 같은 id → openspec 옵션으로 읽히지 않게 「검증 못 함」 으로 실패."""
        self.repo.change("--help", warn=True)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_fake())
        self.repo.assert_blocked(r)
        self.assertIn("검증 못 함", r["hook"].stderr)
        self.assertEqual(self.repo.calls(), [], "검증 못 하는 id 로 openspec 을 불렀다")

    @NEEDS_OPENSPEC
    def test_16_change_named_like_a_spec_is_validated_as_change(self) -> None:
        """⑯ (r1 m4) main spec 과 같은 이름의 깨끗한 change → 「Ambiguous」 가 아니라 change 로 검증해 통과."""
        write(
            self.repo.path / "openspec" / "specs" / "widget" / "spec.md",
            "# widget Specification\n\n## Purpose\n위젯 기록 규칙을 정한다. 이 문단은 목적 절이 너무 짧다는 경고를 피하려고 길게 쓴 설명이다.\n\n"
            "## Requirements\n### Requirement: 위젯은 응답한다\n위젯은 응답해야 한다(SHALL).\n\n"
            "#### Scenario: 요청\n- **WHEN** 요청이 오면\n- **THEN** 응답한다\n",
        )
        self.repo.commit_base("openspec/")
        self.repo.change("widget", warn=False)
        self.repo.git("add", "-A")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        self.assertIn("Change 'widget' is valid", r["hook"].stderr)

    @NEEDS_OPENSPEC
    def test_17_intent_to_add_file_is_not_judged(self) -> None:
        """⑰ (r1 m2) `add -N` 한 경고 spec 은 커밋에 안 들어가므로 판정하지 않는다 — 깨끗한 커밋은 통과."""
        base = self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        other = base / "specs" / "other" / "spec.md"
        write(other, f"## ADDED Requirements\n### Requirement: 다른 것\n{LONG}\n\n#### Scenario: s\n- **WHEN** a\n- **THEN** b\n")
        self.repo.git("add", "-N", str(other.relative_to(self.repo.path)))
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        tree = self.repo.git("ls-tree", "-r", "--name-only", "HEAD").stdout
        self.assertNotIn("specs/other/spec.md", tree)

    def test_18_symlink_inside_change_is_refused(self) -> None:
        """⑱ (r1 m3) change 아래 symlink 는 꺼낸 자리에서 가리키는 곳이 달라 판정을 믿을 수 없으므로 실패."""
        base = self.repo.change(CLEAN_ID, warn=False)
        write(self.repo.path / "docs" / "linked.md", f"## ADDED Requirements\n### Requirement: 링크\n{LONG}\n")
        link = base / "specs" / "linked" / "spec.md"
        link.parent.mkdir(parents=True)
        os.symlink("../../../../../docs/linked.md", link)
        self.repo.git("add", "-A")
        self.assertIn("120000", self.repo.git("ls-files", "-s", "--", str(link.relative_to(self.repo.path))).stdout)
        r = self.repo.judge(self.repo.env_fake())
        self.repo.assert_blocked(r)
        self.assertIn("symlink", r["hook"].stderr)

    def test_19_unmerged_index_fails_closed(self) -> None:
        """⑲ (r1 nit) 인덱스에 미해결 충돌이 있으면 커밋될 트리를 만들 수 없음 → git 실패를 통과로 두지 않는다.
        `git commit` 은 훅 전에 스스로 거절하므로 `git hook run` 만 잰다."""
        tasks = self.repo.path / "openspec" / "changes" / CLEAN_ID / "tasks.md"
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.commit_base("openspec/")
        self.repo.git("checkout", "-q", "-b", "feat")
        write(tasks, "## 1. 작업\n\n- [x] 1.1 feat 쪽\n")
        self.repo.commit_base("openspec/")
        self.repo.git("checkout", "-q", "main")
        write(tasks, "## 1. 작업\n\n- [x] 1.1 main 쪽\n")
        self.repo.commit_base("openspec/")
        self.repo.git("checkout", "-q", "feat")
        self.assertNotEqual(self.repo.git("merge", "main", check=False).returncode, 0)
        self.assertIn("UU", self.repo.git("status", "--porcelain").stdout)
        hook = self.repo.git("hook", "run", "pre-commit", env=self.repo.env_fake(), check=False)
        self.assertNotEqual(hook.returncode, 0, hook.stderr)

    # ---- gstack 리뷰 r2 처분 -----------------------------------------------------

    def test_20_memory_failure_without_change_blocks(self) -> None:
        """⑳ (r2 testing) change 를 안 건드린 커밋에서도 기억 검사 실패가 커밋을 막는다(대상 0 조기 종료가 rc 를 버리지 않음)."""
        write(self.repo.path / "scripts" / "memory_index.py", MEMORY_FAIL)
        self.repo.commit_base("scripts/memory_index.py")
        env = self.repo.env_fake()
        write(self.repo.path / "README.md", "바뀐 내용\n")
        self.repo.git("add", "README.md")
        r = self.repo.judge(env)
        self.repo.assert_blocked(r)
        self.assertIn("memory stub FAIL", r["hook"].stderr)
        self.assertEqual(self.repo.calls(), [])

    def test_21_symlinked_change_root_is_refused(self) -> None:
        """㉑ (r2 security · adversarial F1) `openspec/changes/<id>` 자체가 symlink → id 가 안 잡혀 조용히 통과하지 않고 실패."""
        change_files(self.repo.path / "elsewhere" / "x300", "x300", warn=True)
        (self.repo.path / "openspec" / "changes").mkdir(parents=True, exist_ok=True)
        os.symlink("../../elsewhere/x300", self.repo.path / "openspec" / "changes" / "x300")
        self.repo.git("add", "-A")
        self.assertIn("120000", self.repo.git("ls-files", "-s", "--", "openspec/changes/x300").stdout)
        r = self.repo.judge(self.repo.env_fake())
        self.repo.assert_blocked(r)
        self.assertIn("symlink", r["hook"].stderr)
        self.assertIn("x300", r["hook"].stderr)

    def test_22_non_utf8_id_is_refused_under_utf8_locale(self) -> None:
        """㉒ (r2 adversarial F2) UTF-8 아닌 바이트가 든 id — UTF-8 로캘의 sed 가 그 줄을 버려 조용히 통과하지 않고 「검증 못 함」."""
        name = os.fsdecode(b"bad\xffx")
        change_files(self.repo.path / "openspec" / "changes" / name, "badx", warn=True)
        self.repo.git("add", "-A")
        env = {**self.repo.env_fake(), "LC_ALL": "C.UTF-8"}
        r = self.repo.judge(env)
        self.repo.assert_blocked(r)
        self.assertIn("검증 못 함", r["hook"].stderr)
        self.assertEqual(self.repo.calls(), [])

    @NEEDS_OPENSPEC
    def test_23_merge_auto_merged_file_in_others_change_not_blocked(self) -> None:
        """㉓ (r2 red-team) 충돌 merge 에서 남의 경고 change 파일이 **자동 병합**(두 부모 어느 쪽과도 다름)돼도
        해결자가 그 결과를 바꾸지 않았으면 해결 커밋이 만든 변경이 아니므로 막지 않는다."""
        tasks = self.repo.path / "openspec" / "changes" / WARN_ID / "tasks.md"
        self.repo.change(WARN_ID, warn=True)
        self.repo.commit_base("openspec/")
        self.repo.git("checkout", "-q", "-b", "feat")
        write(tasks, tasks.read_text(encoding="utf-8").replace("## 1. 작업", "## 1. 작업(feat)"))
        write(self.repo.path / "README.md", "feat\n")
        self.repo.commit_base("openspec/", "README.md")
        self.repo.git("checkout", "-q", "main")
        write(tasks, tasks.read_text(encoding="utf-8") + "- [x] 1.2 main\n")
        write(self.repo.path / "README.md", "main\n")
        self.repo.commit_base("openspec/", "README.md")
        self.repo.git("checkout", "-q", "feat")
        self.assertNotEqual(self.repo.git("merge", "main", check=False).returncode, 0)
        status = self.repo.git("status", "--porcelain").stdout
        self.assertIn(f"M  openspec/changes/{WARN_ID}/tasks.md", status)  # 자동 병합 — 충돌 아님
        self.assertIn("UU README.md", status)
        write(self.repo.path / "README.md", "resolved\n")
        self.repo.git("add", "README.md")
        r = self.repo.judge(self.repo.env_real())
        self.repo.assert_passed(r)
        self.assertNotIn(WARN_ID, r["hook"].stderr)

    def test_24_symlinked_changes_dir_is_refused(self) -> None:
        """㉔ (r2 security) `openspec/changes` 자체를 symlink 로 바꿈 → 원래 change 가 「archive 로 옮긴 원본」처럼 빠져
        조용히 통과하지 않고 실패."""
        self.repo.change(WARN_ID, warn=True)
        self.repo.commit_base("openspec/")
        changes = self.repo.path / "openspec" / "changes"
        changes.rename(self.repo.path / "elsewhere")
        os.symlink("../elsewhere", changes)
        self.repo.git("add", "-A", "--", "openspec")
        self.assertIn("120000", self.repo.git("ls-files", "-s", "--", "openspec/changes").stdout)
        r = self.repo.judge(self.repo.env_fake())
        self.repo.assert_blocked(r)
        self.assertIn("openspec/changes", r["hook"].stderr)

    def test_25_gitlink_inside_change_is_refused(self) -> None:
        """㉕ (r2 security) change 아래 gitlink(모드 160000)는 꺼낼 내용이 없어 판정을 믿을 수 없으므로 실패."""
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        sub = f"openspec/changes/{CLEAN_ID}/specs/sub"
        self.repo.git("update-index", "--add", "--cacheinfo", f"160000,{self.repo.head()},{sub}")
        self.assertIn("160000", self.repo.git("ls-files", "-s", "--", sub).stdout)
        r = self.repo.judge(self.repo.env_fake())
        self.repo.assert_blocked(r)
        self.assertIn("gitlink", r["hook"].stderr)

    def test_26_merge_tree_failure_validates_without_narrowing(self) -> None:
        """㉖ (r2) merge-tree 가 실패하면(여기서는 MERGE_HEAD 가 커밋이 아님) 좁히지 않고 이 커밋의 change 를 전부 검증한다 —
        실패를 「대상 0」 으로 두지 않음. `git commit` 은 MERGE_HEAD 를 스스로 읽으므로 `git hook run` 만 잰다."""
        self.repo.change(CLEAN_ID, warn=False)
        self.repo.git("add", "-A")
        tree = self.repo.git("write-tree").stdout.strip()
        (self.repo.path / ".git" / "MERGE_HEAD").write_text(tree + "\n", encoding="utf-8")
        hook = self.repo.git("hook", "run", "pre-commit", env=self.repo.env_fake(), check=False)
        self.assertIn("merge-tree 실패", hook.stderr)
        self.assertEqual([json.loads(c)["argv"][-1] for c in self.repo.calls()], [CLEAN_ID])

    def test_27_non_utf8_file_name_inside_change_keeps_its_id(self) -> None:
        """㉗ (r2 adversarial F2) 정상 id 의 change 안 파일 이름에 UTF-8 아닌 바이트가 있어도 UTF-8 로캘에서 id 가
        「id + 나머지 바이트」 로 깨지지 않고 그 change 를 검증한다(LC_ALL=C 추출)."""
        base = self.repo.change(CLEAN_ID, warn=False)
        write(base / os.fsdecode(b"note\xff.md"), "메모\n")
        self.repo.git("add", "-A")
        env = {**self.repo.env_fake(), "LC_ALL": "C.UTF-8"}
        r = self.repo.judge(env)
        self.repo.assert_passed(r)
        self.assertEqual({json.loads(c)["argv"][-1] for c in self.repo.calls()}, {CLEAN_ID})


    def test_28_no_verify_guard_refuses_path_outside_temp_root(self) -> None:
        """㉘ (RH-14 유지 조건) `--no-verify` 시험 전제 커밋은 대상이 이 시험의 임시 루트 밖이면 git 을 부르기 전에 실패한다."""
        outside = tempfile.TemporaryDirectory(prefix="a234-outside-")
        self.addCleanup(outside.cleanup)
        self.repo.path = Path(outside.name).resolve()
        with mock.patch.object(self.repo, "git") as git:
            with self.assertRaises(AssertionError):
                self.repo.commit_base("README.md")
        git.assert_not_called()

class HookModeTest(unittest.TestCase):
    def test_hook_is_executable_in_the_index(self) -> None:
        """(r1 M1) 훅의 **인덱스** 모드가 100755 — 시험 픽스처의 chmod 와 무관하게 저장소에 기록된 모드를 본다.
        100644 면 ext4 체크아웃(연결 worktree 등)에서 git 이 훅을 실행하지 않고 건너뛴다."""
        for cmd in (["ls-files", "-s"], ["ls-tree", "HEAD"]):
            # 인덱스와 HEAD 둘 다 — core.fileMode=false 에서 경로 제한 커밋이 인덱스는 100755 인 채 HEAD 에 100644 를 쓴 적이 있음(r1)
            out = subprocess.run(
                ["git", "-C", str(ROOT), *cmd, "--", ".githooks/pre-commit"],
                capture_output=True, text=True, check=True,
            ).stdout
            self.assertTrue(out.startswith("100755 "), f"{cmd}: {out}")


if __name__ == "__main__":
    unittest.main()
