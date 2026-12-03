"""a214: GBrain 이 없는 기계에서 SDD 도구가 GBrain 을 호출 · 요구 · 경고하지 않음을 고정함.

spec `sdd-workflow` 「두 계층 기억」 시나리오 「의미 검색 보조 계층이 없는 기계」의 시험.
GBrain 실행 파일이 PATH 에 없고 `.gbrain-source` 가 없어도 `make sdd-sync` · `make sdd-doctor` ·
`make sdd-check`(= gate ⑥) 가 GBrain 때문에 실패 · 경고하지 않아야 하고, CodeGraph hard-evidence
색인이 stale 이면 여전히 실패해야 함.
"""

from __future__ import annotations

import contextlib
import io
import json
import os
import subprocess
import tempfile
import tomllib
import unittest
from pathlib import Path
from unittest import mock

import check_index_freshness as freshness
import sdd_doctor
import sdd_sync

ROOT = Path(__file__).resolve().parents[2]


def environ_without_cgc() -> dict[str, str]:
    """CGC 플래그를 뺀 현재 환경 사본을 만듦 — CGC 갈래를 끈 기본 상태에서 잼."""
    return {key: value for key, value in os.environ.items() if key != "TOSSOS_CGC_ENABLED"}


class SyncWithoutGBrainTest(unittest.TestCase):
    def sync_in(self, root: Path, which, ran: bool = True):
        """`.gbrain-source` 없는 임시 ROOT 에서 sync 를 돌려 (failures, 나간 명령들, 기록된 색인) 을 돌려줌."""
        probe_result = subprocess.CompletedProcess(args=[], returncode=0, stdout="", stderr="")
        with mock.patch.dict(os.environ, environ_without_cgc(), clear=True), \
             mock.patch.object(sdd_sync, "ROOT", root), \
             mock.patch.object(sdd_sync.shutil, "which", which), \
             mock.patch.object(sdd_sync.subprocess, "run", return_value=probe_result) as probe, \
             mock.patch.object(sdd_sync, "run", return_value=ran) as run, \
             mock.patch.object(sdd_sync, "record_index_state") as record, \
             contextlib.redirect_stdout(io.StringIO()):
            failures = sdd_sync.sync()
        commands = [call.args[0] for call in probe.call_args_list + run.call_args_list]
        record.assert_called_once()
        return failures, commands, record.call_args.args[0]

    def test_gbrain_missing_from_path_is_not_a_failure(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            failures, commands, recorded = self.sync_in(
                Path(tmp), lambda name: None if name == "gbrain" else f"/usr/bin/{name}"
            )
        self.assertEqual(failures, [])
        self.assertEqual(recorded, {"codegraph"})
        self.assertEqual(commands, [["codegraph", "init", "."]])

    def test_gbrain_on_path_is_never_called(self) -> None:
        # gbrain 이 PATH 에 있어도 sync 는 그것을 부르지 않음 — `.gbrain-source` 도 읽지 않음.
        with tempfile.TemporaryDirectory() as tmp:
            failures, commands, recorded = self.sync_in(Path(tmp), lambda name: f"/usr/bin/{name}")
        self.assertEqual(failures, [])
        self.assertEqual(recorded, {"codegraph"})
        flat = " ".join(" ".join(command) for command in commands)
        self.assertNotIn("gbrain", flat)

    def test_a_missing_codegraph_still_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            failures, _, recorded = self.sync_in(Path(tmp), lambda name: None)
        self.assertEqual(failures, ["codegraph missing"])
        self.assertEqual(recorded, set())

    def test_the_removed_no_gbrain_flag_is_rejected(self) -> None:
        # 호환 분기 없음 — 옛 플래그는 argparse 오류(rc 2). sync 는 대역이라 실제 색인 명령은 안 나감.
        with mock.patch("sys.argv", ["sdd_sync.py", "--no-gbrain"]), \
             mock.patch.object(sdd_sync, "sync", return_value=[]) as sync, \
             contextlib.redirect_stdout(io.StringIO()), \
             contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as raised:
                sdd_sync.main()
        self.assertEqual(raised.exception.code, 2)
        sync.assert_not_called()


class DoctorWithoutGBrainTest(unittest.TestCase):
    def test_doctor_passes_without_gbrain_or_its_source_file(self) -> None:
        def status(name: str, command: tuple[str, ...]) -> dict:
            # gbrain 만 없는 기계를 흉내 냄 — 나머지 도구는 모두 있음.
            if command[0] == "gbrain":
                return {"ok": False, "detail": "missing; install gbrain"}
            return {"ok": True, "detail": "available"}

        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            # GBrain 과 무관한 필수 파일만 만듦 — `.gbrain-source` · wrapper 는 없음.
            for relative in sdd_doctor.FILES:
                if "gbrain" in relative:
                    continue
                (root / relative).parent.mkdir(parents=True, exist_ok=True)
                (root / relative).write_text("", encoding="utf-8")
            output = io.StringIO()
            with mock.patch("sys.argv", ["sdd_doctor.py", "--root", str(root)]), \
                 mock.patch("sdd_doctor.command_status", side_effect=status), \
                 mock.patch("sdd_doctor._driver_status", return_value={"ok": True, "detail": "ok"}), \
                 mock.patch("sdd_doctor.skill_status", return_value={}), \
                 mock.patch(
                     "sdd_doctor.service_status",
                     return_value={"ok": True, "detail": "available", "required": False},
                 ), \
                 contextlib.redirect_stdout(output):
                code = sdd_doctor.main()
        self.assertEqual(code, 0, output.getvalue())
        self.assertNotIn("gbrain", output.getvalue().lower())


class FreshnessWithoutGBrainTest(unittest.TestCase):
    def check_with_state(self, indexes: dict) -> tuple[int, str]:
        """주어진 index-state 로 check_index_freshness.main() 을 돌려 (rc, 출력) 을 돌려줌."""
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            state = root / ".sdd" / "index-state.json"
            state.parent.mkdir(parents=True)
            state.write_text(json.dumps({"indexes": indexes}), encoding="utf-8")
            output = io.StringIO()
            with mock.patch("sys.argv", ["check_index_freshness.py", "--root", str(root)]), \
                 mock.patch.object(freshness, "repository_fingerprint", return_value="current"), \
                 mock.patch.object(freshness, "codegraph_index_status", return_value=(True, "ok")), \
                 contextlib.redirect_stdout(output):
                code = freshness.main()
        return code, output.getvalue()

    def test_a_fresh_hard_index_passes_without_any_gbrain_warning(self) -> None:
        code, printed = self.check_with_state({"codegraph": {"fingerprint": "current"}})
        self.assertEqual(code, 0, printed)
        self.assertNotIn("gbrain", printed.lower())

    def test_a_stale_hard_index_still_fails(self) -> None:
        code, printed = self.check_with_state({"codegraph": {"fingerprint": "old"}})
        self.assertEqual(code, 1)
        self.assertIn("CodeGraph hard-evidence index is missing or stale", printed)
        self.assertNotIn("gbrain", printed.lower())


class AgentConfigWithoutGBrainTest(unittest.TestCase):
    """저장소의 MCP 등록 · 자동 승인에 GBrain 이 없음 — 지운 등록이 다시 들어오면 실패함."""

    def test_claude_mcp_registers_no_gbrain_server(self) -> None:
        servers = json.loads((ROOT / ".mcp.json").read_text(encoding="utf-8"))["mcpServers"]
        self.assertNotIn("gbrain", json.dumps(servers).lower())
        self.assertIn("codegraph", servers)

    def test_codex_config_registers_no_gbrain_server(self) -> None:
        config = tomllib.loads((ROOT / ".codex" / "config.toml").read_text(encoding="utf-8"))
        servers = config.get("mcp_servers", {})
        self.assertNotIn("gbrain", json.dumps(servers).lower())
        self.assertIn("codegraph", servers)

    def test_claude_settings_allow_no_gbrain_command(self) -> None:
        settings = json.loads((ROOT / ".claude" / "settings.json").read_text(encoding="utf-8"))
        allowed = settings.get("permissions", {}).get("allow", [])
        self.assertEqual([entry for entry in allowed if "gbrain" in entry.lower()], [])


if __name__ == "__main__":
    unittest.main()
