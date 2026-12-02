#!/usr/bin/env python3
"""Refresh TossOS hard/advisory indexes with explicit failure reporting."""

from __future__ import annotations

import argparse
import os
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

    # CGC DB(~/.codegraphcontext/global)는 모든 프로젝트가 공유하므로 명시적으로 켰을 때만 건드림(a212).
    # 끔이면 stats 조차 부르지 않음 — stats 실패가 곧 전체 `index .` 쓰기로 이어지기 때문임.
    # 건너뜀은 실패(incomplete)도 신선한 갱신(index-state 기록)도 아님.
    if os.environ.get("TOSSOS_CGC_ENABLED") != "1":
        print(
            "codegraphcontext: 건너뜀 — TOSSOS_CGC_ENABLED≠1"
            "(docs/WORKFLOW.md 「CodeGraphContext 현재 상태」)"
        )
    elif shutil.which("codegraphcontext"):
        try:
            stats = subprocess.run(
                ["codegraphcontext", "stats", "."],
                cwd=ROOT,
                capture_output=True,
                text=True,
                timeout=15,
                check=False,
            )
        except subprocess.TimeoutExpired:
            print("  codegraphcontext stats timed out")
            failures.append("codegraphcontext")
        else:
            missing = stats.returncode != 0 or "Repository not found" in (
                stats.stdout + stats.stderr
            )
            if missing:
                command = ["codegraphcontext", "index", "."]
            elif full:
                command = ["codegraphcontext", "index", ".", "--force"]
            else:
                command = ["codegraphcontext", "update", ".", "--quiet"]
            if not run(command, timeout=300):
                failures.append("codegraphcontext")
            else:
                successes.add("codegraphcontext")
    else:
        failures.append("codegraphcontext missing")

    # GBrain 단계는 a214 에서 제거함 — 남은 advisory 색인은 선택 계층인 CGC 뿐임.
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
