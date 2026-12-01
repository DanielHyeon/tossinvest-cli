#!/usr/bin/env python3
"""Refresh TossOS hard/advisory indexes with explicit failure reporting."""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys
from pathlib import Path

from check_index_freshness import record_index_state
from gbrain_project import (
    BUSY_EXIT,
    BUSY_MARKER,
    GBRAIN_HOME,
    project_environment,
)

ROOT = Path(__file__).resolve().parents[2]
GBRAIN_WRAPPER = ROOT / "tools" / "sdd" / "gbrain_project.py"

# `gbrain sources list` answers these on stdout with returncode 0 when it cannot
# reach the engine at all. Measured 2026-07-28: a wedged `gbrain serve` kept the
# project lock's heartbeat alive while its PGLite postmaster was dead, so every
# probe exited 0 saying "connect timed out". Reading that as an empty listing
# blamed source registration for an engine fault and hid the real remedy.
UNREACHABLE_MARKERS = (
    "connect timed out",
    "timed out waiting for pglite lock",
    "could not connect",
)


def probe_unreachable(listed: subprocess.CompletedProcess) -> bool:
    """Report that the probe reached no engine, whatever its exit status."""
    text = (listed.stdout + listed.stderr).lower()
    return any(marker in text for marker in UNREACHABLE_MARKERS)


def source_registered(listed: subprocess.CompletedProcess, source: str) -> bool:
    """Report that a reachable engine listed this source.

    An unreachable probe is never evidence either way, so it answers False here
    and the caller stops on probe_unreachable before acting on it.
    """
    if probe_unreachable(listed):
        return False
    return source in listed.stdout


def registered_path(listed: subprocess.CompletedProcess, source: str) -> str | None:
    """`gbrain sources list` 가 이 source 아래에 찍은 로컬 경로를 읽어 돌려준다.

    이름만 보는 등록 검사는 **경로 표류를 영원히 못 본다.** 2026-09-05 실측:
    체크아웃을 옮기자 source 는 이름으로는 그대로 등록돼 있어서 `sources add` 가
    건너뛰어졌고, 등록된 경로는 옛 자리를 계속 가리켰다. 그 뒤 sync 가 낸 말은
    `Not a git repository: <옛 경로>` 였다 — 참이지만 무엇을 고쳐야 하는지는
    말하지 않는다.

    경로가 안 찍히면 `None` 이다. 그것은 "제자리"가 아니라 **"모름"** 이고,
    호출자는 모름을 표류로 읽지 않는다. 옛 gbrain 이 경로를 안 찍기 때문이고,
    표류 자체는 그때도 sync 가 자기 오류로 잡는다 — 이 검사가 더하는 것은 안전이
    아니라 **진단**이므로, 못 읽는다고 멀쩡한 sync 를 막을 이유가 없다.
    """

    if probe_unreachable(listed):
        return None
    named = False
    for line in listed.stdout.splitlines():
        stripped = line.strip()
        if not stripped:
            continue
        if named:
            return stripped if stripped.startswith("/") else None
        if stripped.split()[0] == source:
            named = True
    return None


def project_gbrain_command(*arguments: str) -> list[str]:
    return [sys.executable, str(GBRAIN_WRAPPER), *arguments]


def project_gbrain_busy(process: subprocess.CompletedProcess) -> bool:
    text = (process.stdout + process.stderr).lower()
    return process.returncode == BUSY_EXIT and BUSY_MARKER.lower() in text


def run_project_gbrain(
    arguments: list[str],
    timeout: int,
    env: dict[str, str],
) -> subprocess.CompletedProcess | None:
    command = project_gbrain_command(*arguments)
    print("+", " ".join(command))
    try:
        process = subprocess.run(
            command,
            cwd=ROOT,
            timeout=timeout,
            check=False,
            capture_output=True,
            text=True,
            env=env,
        )
    except Exception as exc:
        print(f"  failed: {exc}")
        return None
    if process.stdout:
        print(process.stdout, end="")
    if process.stderr:
        print(process.stderr, end="", file=sys.stderr)
    return process


def report_project_gbrain_busy(process: subprocess.CompletedProcess) -> None:
    detail = (process.stderr or process.stdout).strip()
    print(
        "[sdd-sync] WARN: GBrain advisory busy; "
        f"keeping its previous freshness ({detail})"
    )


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


def sync(full: bool = False, include_gbrain: bool = True) -> list[str]:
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

    if include_gbrain and shutil.which("gbrain"):
        source = (ROOT / ".gbrain-source").read_text(encoding="utf-8").strip()
        gbrain_env = project_environment()
        config_file = GBRAIN_HOME / ".gbrain" / "config.json"
        if not config_file.exists():
            initialized = run_project_gbrain(
                ["init", "--pglite", "--no-embedding"],
                timeout=120,
                env=gbrain_env,
            )
            if initialized is not None and project_gbrain_busy(initialized):
                report_project_gbrain_busy(initialized)
                record_index_state(successes)
                return failures
            if initialized is None or initialized.returncode != 0:
                failures.append("gbrain project initialization")
                record_index_state(successes)
                return failures
        try:
            listed = subprocess.run(
                project_gbrain_command("sources", "list"),
                cwd=ROOT,
                capture_output=True,
                text=True,
                timeout=15,
                check=False,
                env=gbrain_env,
            )
        except subprocess.TimeoutExpired:
            failures.append("gbrain engine locked during source probe")
            record_index_state(successes)
            return failures
        if project_gbrain_busy(listed):
            report_project_gbrain_busy(listed)
            record_index_state(successes)
            return failures
        if probe_unreachable(listed):
            # Stop here rather than fall through. `sources add` and `sync` would
            # both fail against the same dead engine and append their own
            # failures, burying the single fact that explains all three.
            failures.append("gbrain engine unreachable")
            record_index_state(successes)
            return failures
        if listed.returncode != 0:
            detail = (listed.stderr or listed.stdout).strip()
            if detail:
                print(f"[sdd-sync] GBrain source probe failed: {detail}")
            failures.append("gbrain source probe")
            record_index_state(successes)
            return failures
        drifted = registered_path(listed, source)
        if source_registered(listed, source) and drifted not in (None, str(ROOT)):
            print(
                f"[sdd-sync] GBrain source {source!r} is registered at {drifted},"
                f" not {ROOT}. Sync would read the old path. Repair is destructive"
                f" (it deletes this source's pages, then re-indexes):\n"
                f"  python3 {GBRAIN_WRAPPER} sources remove {source}"
                f" --confirm-destructive\n"
                f"  python3 {GBRAIN_WRAPPER} sources add {source} --path {ROOT}"
            )
            failures.append("gbrain source path drifted")
            record_index_state(successes)
            return failures
        if not source_registered(listed, source):
            added = run_project_gbrain(
                ["sources", "add", source, "--path", str(ROOT)],
                timeout=60,
                env=gbrain_env,
            )
            if added is not None and project_gbrain_busy(added):
                report_project_gbrain_busy(added)
                record_index_state(successes)
                return failures
            if added is None or added.returncode != 0:
                failures.append("gbrain source registration")
                record_index_state(successes)
                return failures
        arguments = [
            "sync",
            "--source",
            source,
            "--strategy",
            "code",
            "--no-embed",
            "--yes",
        ]
        if full:
            arguments.append("--full")
        synchronized = run_project_gbrain(
            arguments,
            timeout=1800,
            env=gbrain_env,
        )
        if synchronized is not None and project_gbrain_busy(synchronized):
            report_project_gbrain_busy(synchronized)
            record_index_state(successes)
            return failures
        if synchronized is None or synchronized.returncode != 0:
            failures.append("gbrain project sync")
        else:
            successes.add("gbrain")
    elif include_gbrain:
        failures.append("gbrain missing")
    record_index_state(successes)
    return failures


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--full", action="store_true")
    parser.add_argument("--no-gbrain", action="store_true")
    args = parser.parse_args()
    failures = sync(args.full, not args.no_gbrain)
    if failures:
        print("[sdd-sync] incomplete:")
        for failure in failures:
            print(f"  - {failure}")
        return 1
    print("[sdd-sync] all indexes current")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
