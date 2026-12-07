#!/usr/bin/env python3
"""RED 용 빈 껍데기 — 2.2 에서 구현으로 교체함."""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def collect(root: Path) -> list[str]:
    return []


def main(argv: list[str] | None = None) -> int:
    return 0


if __name__ == "__main__":
    sys.exit(main())
