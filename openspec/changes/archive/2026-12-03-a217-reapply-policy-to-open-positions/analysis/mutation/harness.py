#!/usr/bin/env python3
"""a217 4.1 — 변이 원장 하네스.

사본에서만 돎: HEAD 를 `git archive` 로 pid 이름 디렉터리에 풀고(실제 작업 트리 무접촉), 시작 sha 를 단언함.
순서: (1) 무변이 대조군 — 모든 변이의 시험 명령이 사본에서 GREEN 이어야 진행 (2) 변이마다 정확히 한 자리 치환(개수 1 단언) →
시험 → 원문 복원(sha256 같음 단언). 한 번에 하나, 병렬 없음. go 캐시는 전용 GOCACHE + -trimpath.
사용: python3 -I harness.py <worktree> <scratch-base>
출력: 같은 폴더 ledger.json · run.log
"""
import hashlib
import json
import os
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from mutants import MUTANTS  # noqa: E402

# A217_ONLY=M10 이면 그 변이만 다시 돎(원장은 ledger-M10.json · run-M10.log 로 따로 — 전체 원장을 덮지 않음).
ONLY = os.environ.get("A217_ONLY", "")
SUFFIX = f"-{ONLY}" if ONLY else ""
if ONLY:
    MUTANTS = [m for m in MUTANTS if m["id"] in ONLY.split(",")]
    SUFFIX = "-" + ONLY.replace(",", "-")


def sh(cmd, cwd, env=None, timeout=900):
    return subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=timeout)


def main() -> None:
    head = sh(["git", "rev-parse", "HEAD"], ROOT).stdout.strip()
    dirty = sh(["git", "status", "--porcelain", "--", "internal"], ROOT).stdout.strip()
    if dirty:
        raise SystemExit(f"working tree has uncommitted Go changes — mutate a commit, not a draft:\n{dirty}")
    copy = SCRATCH / f"mut-{os.getpid()}"
    copy.mkdir(parents=True)
    archive = subprocess.Popen(["git", "archive", head], cwd=ROOT, stdout=subprocess.PIPE)
    subprocess.run(["tar", "-x", "-C", str(copy)], stdin=archive.stdout, check=True)
    archive.wait()
    env = {**os.environ, "GOFLAGS": "-trimpath -buildvcs=false", "GOCACHE": str(SCRATCH / "gocache-mut")}
    log = [f"# a217 mutation run · HEAD {head} · copy {copy} · {time.strftime('%Y-%m-%dT%H:%M:%S%z')}"]

    def run_tests(m):
        cmd = ["go", "test", "-count=1", "-run", m["run"], *m["pkgs"]]
        proc = sh(cmd, copy, env)
        return proc, " ".join(cmd)

    # (1) 무변이 대조군
    seen = set()
    for m in MUTANTS:
        key = (m["run"], tuple(m["pkgs"]))
        if key in seen:
            continue
        seen.add(key)
        proc, cmd = run_tests(m)
        log.append(f"## control {cmd}\nrc={proc.returncode}\n{proc.stdout[-1500:]}{proc.stderr[-1500:]}")
        if proc.returncode != 0:
            (HERE / f"run{SUFFIX}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
            raise SystemExit(f"control not GREEN: {cmd}")
    # (2) 변이
    ledger = []
    for m in MUTANTS:
        path = copy / m["file"]
        original = path.read_bytes()
        before = hashlib.sha256(original).hexdigest()
        text = original.decode("utf-8")
        count = text.count(m["old"])
        if count != 1:
            ledger.append({**m, "verdict": f"NOT-APPLIED(count={count})"})
            log.append(f"## {m['id']} NOT APPLIED count={count}")
            continue
        path.write_text(text.replace(m["old"], m["new"], 1), encoding="utf-8")
        proc, cmd = run_tests(m)
        out = proc.stdout + proc.stderr
        fails = [line for line in out.splitlines() if line.startswith(("--- FAIL", "    --- FAIL")) or "build failed" in line]
        verdict = "CAUGHT" if proc.returncode != 0 else "SURVIVED"
        path.write_bytes(original)
        if hashlib.sha256(path.read_bytes()).hexdigest() != before:
            raise SystemExit(f"{m['id']}: restore failed")
        ledger.append({"id": m["id"], "what": m["what"], "file": m["file"], "cmd": cmd, "rc": proc.returncode,
                       "verdict": verdict, "failing": fails[:12]})
        log.append(f"## {m['id']} {verdict} rc={proc.returncode}\n$ {cmd}\n{out[-3000:]}")
        print(m["id"], verdict, flush=True)
    (HERE / f"ledger{SUFFIX}.json").write_text(json.dumps({"head": head, "copy": str(copy), "mutants": ledger},
                                                  ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (HERE / f"run{SUFFIX}.log").write_text("\n".join(log) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
