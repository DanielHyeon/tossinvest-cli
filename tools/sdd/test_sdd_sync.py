from __future__ import annotations

import contextlib
import io
import os
import re
import subprocess
import unittest
from pathlib import Path
from unittest import mock

import sdd_sync


def environ_with_cgc_flag(value: str | None) -> dict[str, str]:
    """현재 환경에서 옛 플래그 TOSSOS_CGC_ENABLED 만 원하는 값(None 이면 미설정)으로 바꾼 사본을 만듦."""
    environment = {
        key: item for key, item in os.environ.items() if key != "TOSSOS_CGC_ENABLED"
    }
    if value is not None:
        environment["TOSSOS_CGC_ENABLED"] = value
    return environment


class CodeGraphContextRetiredTest(unittest.TestCase):
    """a228: CodeGraphContext 는 은퇴했으므로 sdd-sync 는 플래그와 무관하게 cgc 를 부르지 않음.

    a212 까지는 `TOSSOS_CGC_ENABLED=1` 이면 공유 CGC DB 에 stats · index · update 를 보냈음.
    옛 플래그를 켜 둔 셸에서도 공유 DB 쓰기가 되살아나면 안 되므로 미설정 · `1` 둘 다 잼.
    cgc 가 PATH 에 있다고 꾸며 두어야 지운 갈래가 남아 있을 때 명령이 실제로 잡힘.
    """

    def sync_with_flag(self, value: str | None, *, which=None, ran=True, full=False):
        """플래그 값 하나로 sync 를 돌리고 (failures, 나간 명령들, 기록된 successes, stdout) 를 돌려줌."""
        if which is None:
            which = lambda name: f"/usr/bin/{name}"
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

    def test_no_codegraphcontext_command_runs_with_or_without_the_old_flag(self) -> None:
        # `--full`(make sdd-sync-full)은 옛 `index . --force` 갈래라 가장 큰 쓰기였으므로 같이 잼.
        for value in (None, "1"):
            for full in (False, True):
                with self.subTest(flag=value, full=full):
                    failures, commands, recorded, printed = self.sync_with_flag(value, full=full)
                    self.assertEqual(
                        [command for command in commands if command[0] == "codegraphcontext"],
                        [],
                        "은퇴한 CGC 에 명령이 나갔다",
                    )
                    # codegraph hard evidence 단계 하나만 돈다.
                    expected = ["codegraph", "index", "--force", "."] if full else ["codegraph", "sync", "."]
                    self.assertEqual(commands, [expected])
                    self.assertEqual(failures, [])
                    self.assertEqual(recorded, {"codegraph"})
                    # 건너뜀 줄도 내지 않음 — CGC 는 출력 어디에도 없어야 함.
                    self.assertNotIn("codegraphcontext", printed.lower())
                    self.assertNotIn("cgc", printed.lower())

    def test_a_missing_codegraphcontext_cli_is_not_a_failure(self) -> None:
        for value in (None, "1"):
            with self.subTest(flag=value):
                failures, _, recorded, _ = self.sync_with_flag(
                    value, which=lambda name: None if name == "codegraphcontext" else "/usr/bin/x"
                )
                self.assertEqual(failures, [])
                self.assertEqual(recorded, {"codegraph"})

    def test_a_failed_codegraph_run_is_still_incomplete(self) -> None:
        # 남은 codegraph 갈래의 실패 처리는 그대로임 — 실패하면 incomplete, 기록 없음.
        failures, _, recorded, _ = self.sync_with_flag(None, ran=False)
        self.assertEqual(failures, ["codegraph"])
        self.assertEqual(recorded, set())

    def test_a_missing_codegraph_cli_is_still_a_failure(self) -> None:
        failures, commands, recorded, _ = self.sync_with_flag("1", which=lambda name: None)
        self.assertEqual(failures, ["codegraph missing"])
        self.assertEqual(commands, [])
        self.assertEqual(recorded, set())


class CodeGraphContextAbsentFromSourceTest(unittest.TestCase):
    """a228: 은퇴한 CGC 는 색인 · 점검 도구 원문(주석 포함)에 한 글자도 남지 않아야 함.

    행동 시험은 mock 한 호출 경로(subprocess.run · run · run_command)와 시험이 켠 환경 갈래만 봄.
    `subprocess.Popen` 처럼 mock 밖으로 나가는 호출, 시험이 끈 갈래(TOSSOS_CONTEXT_GRAPH_SYNC) 안의 호출,
    doctor 의 다른 키 이름(`cgc`)으로 되살린 탐침은 행동 시험을 통과함 — 그래서 원문 토큰을 직접 셈.
    """

    ROOT = Path(__file__).resolve().parents[2]
    SOURCES = (
        "tools/sdd/sdd_sync.py",
        "tools/sdd-history/refresh_indexes.py",
        "tools/sdd/sdd_doctor.py",
        "tools/sdd/check_index_freshness.py",
    )
    TOKEN = re.compile(r"codegraphcontext|\bcgc\b", re.IGNORECASE)

    def test_index_and_doctor_sources_name_no_codegraphcontext(self) -> None:
        for relative in self.SOURCES:
            with self.subTest(source=relative):
                text = (self.ROOT / relative).read_text(encoding="utf-8")
                hits = [
                    f"{number}: {line.strip()}"
                    for number, line in enumerate(text.splitlines(), 1)
                    if self.TOKEN.search(line)
                ]
                self.assertEqual(hits, [], f"{relative} 에 은퇴한 CGC 토큰이 남았음")


if __name__ == "__main__":
    unittest.main()
