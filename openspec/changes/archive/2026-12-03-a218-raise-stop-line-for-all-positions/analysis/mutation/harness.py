#!/usr/bin/env python3
"""a218 4.1 — 변이 원장 하네스(a217 harness.py 를 옮겨 여러 자리 치환 · 태그 · 작업 트리 불변 단언을 더함).

사본에서만 돎: HEAD 를 `git archive` 로 pid 이름 디렉터리에 풀고(실제 작업 트리 무접촉) 시작 HEAD · 작업 트리 상태를 단언, 끝에 다시 단언.
순서: (0) 닿음 확인 — 변이마다 치환할 원문이 사본 파일에 정확히 한 번(개수 1 단언) (1) 무변이 대조군 — 모든 변이의 시험 명령이
사본에서 GREEN 이어야 진행 (2) 변이마다 치환 → 시험 → 원문 복원(sha256 같음 단언). 한 번에 하나, 병렬 없음.
go 캐시는 전용 GOCACHE + -trimpath. 사용: python3 -I harness.py <worktree> <scratch-base>   (A218_ONLY=M01,M02 로 일부만)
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

ONLY = os.environ.get("A218_ONLY", "")
SUFFIX = ""
if ONLY:
    MUTANTS = [m for m in MUTANTS if m["id"] in ONLY.split(",")]
    SUFFIX = "-" + ONLY.replace(",", "-")


def sh(cmd, cwd, env=None, timeout=1800):
    return subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=timeout)


def tree_state():
    # 변이 대상(internal · cmd)의 커밋된 트리 sha + 작업 트리 상태 — 실행 중 문서 커밋(HEAD 이동)은 허용, Go 트리 이동은 거절.
    head = sh(["git", "rev-parse", "HEAD"], ROOT).stdout.strip()
    trees = sh(["git", "rev-parse", "HEAD:internal", "HEAD:cmd"], ROOT).stdout.strip().replace("\n", "+")
    status = sh(["git", "status", "--porcelain", "--", "internal", "cmd"], ROOT).stdout
    return head, trees + "/" + hashlib.sha256(status.encode()).hexdigest(), status.strip()


def main() -> None:
    head, status_sha, dirty = tree_state()
    if dirty:
        raise SystemExit(f"working tree has uncommitted Go changes — mutate a commit, not a draft:\n{dirty}")
    copy = SCRATCH / f"mut-{os.getpid()}"
    copy.mkdir(parents=True)
    archive = subprocess.Popen(["git", "archive", head], cwd=ROOT, stdout=subprocess.PIPE)
    subprocess.run(["tar", "-x", "-C", str(copy)], stdin=archive.stdout, check=True)
    archive.wait()
    env = {**os.environ, "GOFLAGS": "-trimpath -buildvcs=false", "GOCACHE": str(SCRATCH / "gocache-mut"), "TMPDIR": str(SCRATCH)}
    log = [f"# a218 mutation run · HEAD {head} · copy {copy} · {time.strftime('%Y-%m-%dT%H:%M:%S%z')}"]

    def run_tests(m):
        cmd = ["go", "test", "-count=1", "-tags", "tossos_testseams", "-run", m["run"], *m["pkgs"]]
        return sh(cmd, copy, env), " ".join(cmd)

    # (0) 닿음 확인
    for m in MUTANTS:
        for file, old, _new in m["sites"]:
            count = (copy / file).read_text(encoding="utf-8").count(old)
            if count != 1:
                raise SystemExit(f"{m['id']}: site in {file} found {count} time(s), want exactly one — the mutant would not reach")
    log.append(f"## reach: {len(MUTANTS)} mutants, every site found exactly once")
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
        originals = {}
        for file, old, new in m["sites"]:
            path = copy / file
            if file not in originals:
                originals[file] = path.read_bytes()
            text = path.read_text(encoding="utf-8")
            path.write_text(text.replace(old, new, 1), encoding="utf-8")
        proc, cmd = run_tests(m)
        out = proc.stdout + proc.stderr
        fails = [line for line in out.splitlines() if line.startswith(("--- FAIL", "    --- FAIL")) or "build failed" in line]
        verdict = "CAUGHT" if proc.returncode != 0 else "SURVIVED"
        for file, original in originals.items():
            (copy / file).write_bytes(original)
            if hashlib.sha256((copy / file).read_bytes()).hexdigest() != hashlib.sha256(original).hexdigest():
                raise SystemExit(f"{m['id']}: restore failed for {file}")
        ledger.append({"id": m["id"], "what": m["what"], "files": sorted(originals), "cmd": cmd, "rc": proc.returncode,
                       "verdict": verdict, "expect": m.get("expect", "CAUGHT"), "failing": fails[:12]})
        log.append(f"## {m['id']} {verdict} rc={proc.returncode}\n$ {cmd}\n{out[-3000:]}")
        print(m["id"], verdict, flush=True)
    after = tree_state()
    if after[1] != status_sha:
        raise SystemExit(f"the real working tree moved during the run: before {head}/{status_sha} after {after[0]}/{after[1]}")
    log.append(f"## Go tree unchanged: HEAD {head} → {after[0]}, internal+cmd trees/status {status_sha}")
    (HERE / f"ledger{SUFFIX}.json").write_text(json.dumps({"head": head, "copy": str(copy), "mutants": ledger},
                                                          ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (HERE / f"run{SUFFIX}.log").write_text("\n".join(log) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
