#!/usr/bin/env python3
"""Refresh the TossOS CodeGraph hard-evidence index with explicit failure reporting."""

from __future__ import annotations

import argparse
import shutil
import subprocess
from pathlib import Path

from check_index_freshness import record_index_state

ROOT = Path(__file__).resolve().parents[2]


def run(
    command: list[str],
    timeout: int = 600,
    env: dict[str, str] | None = None,
) -> bool:
    print("+", " ".join(command))
    try:
        proc = subprocess.run(
            command,
            cwd=ROOT,
            timeout=timeout,
            check=False,
            env=env,
        )
        return proc.returncode == 0
    except Exception as exc:
        print(f"  failed: {exc}")
        return False


def sync(full: bool = False) -> list[str]:
    failures: list[str] = []
    successes: set[str] = set()
    if shutil.which("codegraph"):
        if not (ROOT / ".codegraph").exists():
            command = ["codegraph", "init", "."]
        elif full:
            command = ["codegraph", "index", "--force", "."]
        else:
            command = ["codegraph", "sync", "."]
        if not run(command):
            failures.append("codegraph")
        else:
            successes.add("codegraph")
    else:
        failures.append("codegraph missing")

    record_index_state(successes)
    return failures


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--full", action="store_true")
    args = parser.parse_args()
    failures = sync(args.full)
    if failures:
        print("[sdd-sync] incomplete:")
        for failure in failures:
            print(f"  - {failure}")
        return 1
    print("[sdd-sync] all indexes current")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
