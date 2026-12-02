from __future__ import annotations

import contextlib
import io
import os
import subprocess
import unittest
from unittest import mock

import sdd_sync


def environ_with_cgc_flag(value: str | None) -> dict[str, str]:
    """현재 환경에서 TOSSOS_CGC_ENABLED 만 원하는 값(None 이면 미설정)으로 바꾼 사본을 만듦."""
    environment = {
        key: item for key, item in os.environ.items() if key != "TOSSOS_CGC_ENABLED"
    }
    if value is not None:
        environment["TOSSOS_CGC_ENABLED"] = value
    return environment


class CodeGraphContextFlagTest(unittest.TestCase):
    """a212: 공유 CGC DB 에 쓰는 명령은 `TOSSOS_CGC_ENABLED=1` 일 때만 나간다.

    CGC DB `~/.codegraphcontext/global` 은 모든 프로젝트가 공유하고 지금 고장이다
    (docs/WORKFLOW.md 「CodeGraphContext 현재 상태」). 플래그가 없으면 stats 조차
    부르지 않아야 한다 — stats 실패는 곧 전체 `index .` 로 이어지기 때문이다.
    """

    def sync_with_flag(
        self, value: str | None, *, which=None, stats=None, ran=True, full=False
    ):
        """플래그 값 하나로 sync 를 돌리고 (failures, 나간 명령들, 기록된 successes, stdout) 를 돌려줌."""
        if which is None:
            which = lambda name: f"/usr/bin/{name}"
        if stats is None:
            stats = subprocess.CompletedProcess(
                args=["codegraphcontext", "stats", "."],
                returncode=0,
                stdout="Repository: TossOS\n",
                stderr="",
            )
        output = io.StringIO()
        with mock.patch.dict(os.environ, environ_with_cgc_flag(value), clear=True), \
             mock.patch.object(sdd_sync.shutil, "which", which), \
             mock.patch.object(sdd_sync.subprocess, "run", return_value=stats) as probe, \
             mock.patch.object(sdd_sync, "run", return_value=ran) as run, \
             mock.patch.object(sdd_sync, "record_index_state") as record, \
             mock.patch.object(sdd_sync.Path, "exists", return_value=True), \
             contextlib.redirect_stdout(output):
            failures = sdd_sync.sync(full=full)
        commands = [call.args[0] for call in probe.call_args_list + run.call_args_list]
        record.assert_called_once()
        return failures, commands, record.call_args.args[0], output.getvalue()

    def test_context_stats_timeout_preserves_only_successful_hard_index(self) -> None:
        for hard_ok in (True, False):
            with self.subTest(hard_ok=hard_ok), \
                 mock.patch.dict(os.environ, {"TOSSOS_CGC_ENABLED": "1"}), \
                 mock.patch.object(sdd_sync.shutil, "which", return_value="tool"), \
                 mock.patch.object(sdd_sync.subprocess, "run", side_effect=subprocess.TimeoutExpired("stats", 15)), \
                 mock.patch.object(sdd_sync, "run", return_value=hard_ok) as run, \
                 mock.patch.object(sdd_sync, "record_index_state") as record, \
                 mock.patch.object(sdd_sync.Path, "exists", return_value=True):
                failures = sdd_sync.sync()
            self.assertIn("codegraphcontext", failures)
            self.assertEqual("codegraph" in failures, not hard_ok)
            run.assert_called_once()
            record.assert_called_once_with({"codegraph"} if hard_ok else set())

    def test_without_the_flag_no_codegraphcontext_command_runs(self) -> None:
        for value in (None, "0", "", "yes", "true", " 1"):
            with self.subTest(flag=value):
                failures, commands, recorded, printed = self.sync_with_flag(value)
                cgc = [command for command in commands if command[0] == "codegraphcontext"]
                self.assertEqual(cgc, [], "플래그 없이 공유 CGC DB 에 명령이 나갔다")
                # CGC 를 건너뛴 것만으로 sdd-sync 가 incomplete(rc 1)가 되면 안 된다.
                self.assertEqual(failures, [])
                # 건너뜀은 신선한 갱신이 아니다 — index-state 에 CGC 기록이 생기면 안 된다.
                self.assertEqual(recorded, {"codegraph"})
                self.assertIn(
                    "codegraphcontext: 건너뜀 — TOSSOS_CGC_ENABLED≠1", printed
                )
                # codegraph hard evidence 단계는 그대로 돈다.
                self.assertIn(["codegraph", "sync", "."], commands)

    def test_without_the_flag_a_full_sync_sends_no_codegraphcontext_command(self) -> None:
        # `--full`(make sdd-sync-full)은 `index . --force` 갈래라 끔을 우회하면 가장 큰 쓰기가 나감.
        for value in (None, "0", "true"):
            with self.subTest(flag=value):
                failures, commands, recorded, printed = self.sync_with_flag(value, full=True)
                cgc = [command for command in commands if command[0] == "codegraphcontext"]
                self.assertEqual(cgc, [])
                self.assertEqual(failures, [])
                self.assertEqual(recorded, {"codegraph"})
                self.assertIn(["codegraph", "index", "--force", "."], commands)

    def test_without_the_flag_a_missing_cli_is_not_a_failure(self) -> None:
        failures, _, recorded, _ = self.sync_with_flag(
            None, which=lambda name: None if name == "codegraphcontext" else "/usr/bin/x"
        )
        self.assertEqual(failures, [])
        self.assertEqual(recorded, {"codegraph"})

    def test_with_the_flag_the_previous_update_path_runs(self) -> None:
        failures, commands, recorded, printed = self.sync_with_flag("1")
        cgc = [command for command in commands if command[0] == "codegraphcontext"]
        self.assertEqual(
            cgc,
            [
                ["codegraphcontext", "stats", "."],
                ["codegraphcontext", "update", ".", "--quiet"],
            ],
        )
        self.assertEqual(failures, [])
        self.assertEqual(recorded, {"codegraph", "codegraphcontext"})
        self.assertNotIn("건너뜀", printed)

    def test_with_the_flag_a_failed_stats_still_falls_back_to_index(self) -> None:
        failed = subprocess.CompletedProcess(
            args=["codegraphcontext", "stats", "."],
            returncode=1,
            stdout="",
            stderr="IO exception: Could not set lock on file\n",
        )
        _, commands, _, _ = self.sync_with_flag("1", stats=failed)
        cgc = [command for command in commands if command[0] == "codegraphcontext"]
        self.assertEqual(
            cgc,
            [["codegraphcontext", "stats", "."], ["codegraphcontext", "index", "."]],
        )

    def test_with_the_flag_a_failed_cgc_run_is_still_incomplete(self) -> None:
        failures, _, recorded, _ = self.sync_with_flag("1", ran=False)
        self.assertIn("codegraphcontext", failures)
        self.assertEqual(recorded, set())

    def test_with_the_flag_a_missing_cli_is_still_a_failure(self) -> None:
        failures, _, _, _ = self.sync_with_flag(
            "1", which=lambda name: None if name == "codegraphcontext" else "/usr/bin/x"
        )
        self.assertIn("codegraphcontext missing", failures)


if __name__ == "__main__":
    unittest.main()
