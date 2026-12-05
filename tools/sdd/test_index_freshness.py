from __future__ import annotations

import contextlib
import io
import json
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import check_index_freshness as freshness


class IndexFreshnessTests(unittest.TestCase):
    def test_missing_physical_codegraph_database_is_unhealthy(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            ok, detail = freshness.codegraph_index_status(Path(tmp))
            self.assertFalse(ok)
            self.assertIn("missing or empty", detail)

    def test_missing_hard_index_fails_without_any_advisory_warning(self) -> None:
        # a228: CGC 은퇴 — advisory 색인이 없으므로 check 는 hard 판정(errors)만 돌려줌.
        with tempfile.TemporaryDirectory() as tmp, mock.patch.object(
            freshness,
            "repository_fingerprint",
            return_value="current",
        ):
            root = Path(tmp)
            errors = freshness.check(root)
            self.assertTrue(any("CodeGraph" in error for error in errors))

    def test_recorded_hard_index_passes_and_prints_no_warning(self) -> None:
        with tempfile.TemporaryDirectory() as tmp, mock.patch.object(
            freshness,
            "repository_fingerprint",
            return_value="current",
        ), mock.patch.object(
            freshness,
            "codegraph_index_status",
            return_value=(True, "ok"),
        ), mock.patch(
            "check_index_freshness.subprocess.run",
        ) as process:
            process.return_value.stdout = "abc123\n"
            root = Path(tmp)
            state = root / ".sdd" / "index-state.json"
            freshness.record_index_state({"codegraph"}, root, state)
            # a214 이전 · a228 이전에 남은 옛 CGC 기록이 있어도 읽지 않음.
            recorded = json.loads(state.read_text(encoding="utf-8"))
            recorded["indexes"]["codegraphcontext"] = {"fingerprint": "old"}
            state.write_text(json.dumps(recorded), encoding="utf-8")
            self.assertEqual(freshness.check(root, state), [])
            output = io.StringIO()
            with mock.patch("sys.argv", ["check_index_freshness.py", "--root", str(root)]), \
                 contextlib.redirect_stdout(output):
                code = freshness.main()
            self.assertEqual(code, 0)
            self.assertNotIn("codegraphcontext", output.getvalue().lower())
            self.assertNotIn("WARN", output.getvalue())
