"""make_results.py raw 의 출력 경로 가드 시험 — 지어낸 결과 JSON 만 씀(실제 표본 접근 0)."""

from __future__ import annotations

import json
import os
import stat
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent / "make_results.py"
MARK = "지어낸원문표식"

RAW_DOC = {
    "run": {"run_id": "T-1", "model": "fake-model:1b", "think": False},
    "grade": "불채택(문턱 미달)", "grade_reasons": ["지어낸 사유"],
    "rows": [{"id": "E01", "stratum": "S9 시험층", "label": "발동", "ls1_on_opinion": "미발동",
              "keyword_base": "발동", "keyword_plus": "발동", "verdict_pre": "발동", "verdict_final": "발동",
              "quote_verbatim": True, "quote_loose": True, "flags": [], "wall_ms": 10,
              "evidence_quote": "횡령 혐의", "reason": "지어낸 이유.", "emphasis": MARK + " 가나다 주식회사의 횡령 혐의."}],
}


class TestRawOutputGuard(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.dir = Path(self.tmp.name)
        self.src = self.dir / "in.raw.json"
        self.src.write_text(json.dumps(RAW_DOC, ensure_ascii=False), encoding="utf-8")

    def tearDown(self):
        self.tmp.cleanup()

    def raw(self, out):
        return subprocess.run([sys.executable, str(SCRIPT), "raw", str(self.src), str(out)],
                              capture_output=True, text=True, timeout=30)

    def test_raw_output_inside_git_worktree_rejected_no_file(self):
        (self.dir / "repo" / ".git").mkdir(parents=True)  # 저장소 흉내
        (self.dir / "repo" / "sub").mkdir()
        out = self.dir / "repo" / "sub" / "raw.md"
        p = self.raw(out)
        self.assertNotEqual(p.returncode, 0)
        self.assertIn("git 작업 트리 안", p.stderr)
        self.assertFalse(out.exists())
        self.assertEqual(sorted(x.name for x in (self.dir / "repo" / "sub").iterdir()), [])

    def test_raw_output_outside_git_worktree_written_0600(self):
        out = self.dir / "raw.md"
        p = self.raw(out)
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertEqual(stat.S_IMODE(os.stat(out).st_mode), 0o600)
        self.assertIn(MARK, out.read_text(encoding="utf-8"))  # 양성 대조 — 원문이 실제로 들어감


if __name__ == "__main__":
    unittest.main()
