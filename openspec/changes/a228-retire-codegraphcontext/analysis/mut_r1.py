#!/usr/bin/env python3
"""a228 적대 리뷰 r1 의 M6 · M9 · M11 을 저장소 밖 사본에 다시 넣어 잡히는지 잼(tasks 4b.9).

사용법: python3 mut_r1.py <사본 디렉터리(git 밖, 없거나 비어 있음)>
- 사본은 이 worktree 의 추적 · 미추적(무시 제외) 파일을 복사해 만듦 — 실제 저장소가 아님을 확인함.
- 이미 있고 비어 있지 않은 경로 · 작업 트리 접두 경로는 거부함(SystemExit) — 하네스는 아무것도 지우지 않음(gstack r1 P1-1).
- PATH 앞에 호출만 기록하는 가짜 `codegraphcontext` · `cgc` 를 사본 안 `.shim/` 에 둠(진짜 cgc 는 절대 실행되지 않음).
- 변이마다 tools/sdd · tools/sdd-history discover 둘 다 돌려, 하나라도 rc≠0 이면 CAUGHT.
- 무변이 대조군(두 discover)이 rc 0 이 아니면 판정 전체를 무효로 보고 멈춤.
"""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
from pathlib import Path

# archive 로 옮겨져도 깨지지 않게 저장소 루트를 git 으로 유도함(고정 깊이 parents[N] 금지).
REPO = Path(
    subprocess.run(
        ["git", "-C", str(Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
        capture_output=True, text=True, check=True,
    ).stdout.strip()
)
S = "tools/sdd/sdd_sync.py"
H = "tools/sdd-history/refresh_indexes.py"
D = "tools/sdd/sdd_doctor.py"
ANCHOR_SYNC = "    record_index_state(successes)\n"
ANCHOR_DOCTOR = '    "codegraph": ("codegraph", "--version"),\n'
ANCHOR_GRAPH = '    if os.environ.get("TOSSOS_CONTEXT_GRAPH_SYNC") == "1":\n'
# 리뷰 원문 /tmp/claude-1000/a228-review/mut.py 의 같은 이름 변이를 그대로 옮김.
MUTANTS = (
    ("M6 sync: cgc via subprocess.Popen (bypasses mocks)", S, ANCHOR_SYNC,
     '    if shutil.which("codegraphcontext"):\n'
     '        subprocess.Popen(["codegraphcontext", "update", ".", "--quiet"], cwd=ROOT).wait()\n' + ANCHOR_SYNC),
    ("M9 refresh: cgc inside TOSSOS_CONTEXT_GRAPH_SYNC branch", H, ANCHOR_GRAPH,
     ANCHOR_GRAPH + '        run_command(["codegraphcontext", "update", ".", "--quiet"], 300)\n'),
    ("M11 doctor: cgc probe re-added under alias key 'cgc'", D, ANCHOR_DOCTOR,
     ANCHOR_DOCTOR + '    "cgc": ("codegraphcontext", "--help"),\n'),
)
SUITES = (("tools/sdd", "test_*.py"), ("tools/sdd-history", "test_*.py"))


def build_copy(copy: Path) -> None:
    """worktree 의 추적 · 미추적 파일을 사본으로 복사함(.git 없음)."""
    listing = subprocess.run(
        ["git", "-C", str(REPO), "ls-files", "-co", "--exclude-standard", "-z"],
        capture_output=True, check=True,
    ).stdout.split(b"\0")
    for raw in listing:
        if not raw:
            continue
        relative = raw.decode("utf-8", errors="surrogateescape")
        source = REPO / relative
        if not source.is_file():
            continue  # 지운 파일 · 심링크 고리 등은 건너뜀
        target = copy / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, target)


def run_suites(copy: Path, env: dict[str, str]) -> list[tuple[str, int, str]]:
    results = []
    for start, pattern in SUITES:
        proc = subprocess.run(
            [sys.executable, "-m", "unittest", "discover", "-s", start, "-p", pattern],
            cwd=copy, env=env, capture_output=True, text=True, timeout=900,
        )
        failed = [line for line in proc.stderr.splitlines() if line.startswith(("FAIL:", "ERROR:"))]
        tail = (proc.stderr.strip().splitlines() or [""])[-1]
        results.append((start, proc.returncode, tail + (" :: " + " | ".join(failed) if failed else "")))
    return results


def main() -> int:
    if len(sys.argv) != 2:
        raise SystemExit("사용법: python3 mut_r1.py <사본 디렉터리(없거나 비어 있음)>")
    copy = Path(sys.argv[1]).resolve()
    # 실제 저장소 · 작업 트리 위에서 돌면 안 됨 — assert 는 -O 에서 사라지므로 SystemExit 로 거부함.
    if str(copy).startswith(("/home/daniel/tossos-work", "/mnt/D")) or copy == REPO or REPO in copy.parents:
        raise SystemExit(f"거부: 작업 트리 안 경로 {copy}")
    # 이미 있는 내용은 남의 것일 수 있으므로 지우지 않고 거부함.
    if copy.exists() and (not copy.is_dir() or any(copy.iterdir())):
        raise SystemExit(f"거부: {copy} 가 이미 있고 비어 있지 않음 — 없거나 빈 경로를 줄 것")
    copy.mkdir(parents=True, exist_ok=True)
    build_copy(copy)
    if (copy / ".git").exists():
        raise SystemExit("거부: 사본에 .git 이 있음")
    shim = copy / ".shim"
    shim.mkdir()
    log = shim / "invoked.log"
    for name in ("codegraphcontext", "cgc"):
        tool = shim / name
        tool.write_text(f'#!/bin/sh\necho "{name} $*" >> {log}\nexit 0\n', encoding="utf-8")
        tool.chmod(0o755)
    env = dict(os.environ, PATH=f"{shim}:{os.environ['PATH']}")
    env.pop("TOSSOS_CGC_ENABLED", None)
    print(f"# copy={copy} shim={shim} python={sys.version.split()[0]}")

    control = run_suites(copy, env)
    for start, code, tail in control:
        print(f"CONTROL {start} rc={code} :: {tail}")
    if any(code for _, code, _ in control):
        print("CONTROL NOT GREEN — 판정 무효")
        return 2

    for name, path, old, new in MUTANTS:
        target = copy / path
        original = target.read_text(encoding="utf-8")
        if original.count(old) != 1:  # 닻이 하나가 아니면 변이가 안 닿으므로 판정 무효
            raise SystemExit(f"{name}: 닻 {original.count(old)} 개")
        if log.exists():
            log.unlink()
        target.write_text(original.replace(old, new), encoding="utf-8")
        try:
            results = run_suites(copy, env)
        finally:
            target.write_text(original, encoding="utf-8")
        if target.read_text(encoding="utf-8") != original:
            raise SystemExit(f"{name}: 원복 실패")
        verdict = "CAUGHT" if any(code for _, code, _ in results) else "MISSED"
        shim_calls = log.read_text().strip().replace("\n", " | ") if log.exists() else "-"
        print(f"{verdict} {name} :: shim={shim_calls}")
        for start, code, tail in results:
            print(f"    {start} rc={code} :: {tail}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
