from __future__ import annotations

import os
import subprocess
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent


class MemoryScriptTests(unittest.TestCase):
    def test_recall_searches_only_the_file_memory_index(self) -> None:
        # a214: GBrain 을 제거했으므로 가짜 gbrain 이 PATH 에 있어도 파일 기억 색인 검색만 부름.
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            log = directory / "calls.log"
            fake_python = directory / "python"
            fake_python.write_text(
                '#!/usr/bin/env sh\nprintf "%s\\n" "$*" >> "$CALL_LOG"\n',
                encoding="utf-8",
            )
            fake_gbrain = directory / "gbrain"
            fake_gbrain.write_text("#!/usr/bin/env sh\nexit 0\n", encoding="utf-8")
            fake_python.chmod(0o700)
            fake_gbrain.chmod(0o700)
            environment = os.environ.copy()
            environment.update(
                {
                    "PYTHON": str(fake_python),
                    "CALL_LOG": str(log),
                    "PATH": f"{directory}:{environment['PATH']}",
                }
            )
            subprocess.run(
                ["bash", str(ROOT / "scripts" / "memory-recall.sh"), "query"],
                cwd=ROOT,
                env=environment,
                check=True,
                capture_output=True,
                text=True,
            )
            calls = log.read_text(encoding="utf-8").splitlines()
            self.assertEqual(calls, [f"{ROOT}/scripts/memory_index.py search query"])


if __name__ == "__main__":
    unittest.main()
