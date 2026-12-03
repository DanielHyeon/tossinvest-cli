#!/usr/bin/env python3
"""a217 3.3 — 편집 후 BTM(btm_coverage.py 의 후보 시험 파일에 a217 새 시험 4 개를 더한 판) 의 「어느 시험이 이 분기를 타는가」를 손으로 고르지 않고 커버리지로 잼.

시험 바이너리를 패키지마다 한 번 `-cover -covermode=set` 로 빌드하고, 후보 시험 함수를 하나씩 `-test.run '^이름$'` 으로 돌려
프로파일을 모음. 분기 (L, C) 의 판정:
  - taken   : 줄 L 에서 열 C 뒤에 시작하는 블록(그 분기의 본문 · case 몸통)이 실행됨
  - reached : 위가 없고 (L, C) 를 덮는 블록이 실행됨(조건은 평가됐으나 본문 미실행, 또는 조건이 여러 줄이라 본문 시작을 못 가림)
사용: python3 -I btm_coverage.py <worktree> <scratch-dir> <bundle-root>
출력: <bundle-root>/../harness/btm-coverage.json, 실행 원문 <bundle-root>/../harness/btm-coverage.log
"""
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
BUNDLES = Path(sys.argv[3]).resolve()
MODULE = "github.com/JungHoonGhae/tossinvest-cli"

# 패키지 → (커버할 패키지들, 후보 시험 파일들)
SUITES = {
    "journal": ("./internal/journal", ["./internal/journal", "./internal/positionpolicy"], [
        "internal/journal/position_policy_test.go", "internal/journal/exit_state_test.go",
        "internal/journal/exit_snapshot_persistence_test.go", "internal/journal/a078_first_rung_record_test.go",
        "internal/journal/a111_exit_observation_refresh_test.go", "internal/journal/a084b_rejudgement_eligibility_test.go",
        "internal/journal/policy_snapshot_test.go", "internal/journal/schema_test.go",
        "internal/journal/a217_reapply_test.go"]),
    "positionpolicy": ("./internal/positionpolicy", ["./internal/positionpolicy"], [
        "internal/positionpolicy/model_test.go", "internal/positionpolicy/a217_reapply_test.go"]),
    "engine": ("./internal/app/engine", ["./internal/app/engine", "./internal/positionpolicy"], [
        "internal/app/engine/position_policy_command_test.go", "internal/app/engine/a166_engine_poll_readopt_test.go",
        "internal/app/engine/exitloop_test.go", "internal/app/engine/exit_e2e_test.go", "internal/app/engine/common_policy_test.go",
        "internal/app/engine/a217_reapply_test.go",
        "internal/app/engine/a217_reapply_transport_test.go"]),
    "positionpolicyrpc": ("./internal/positionpolicyrpc", ["./internal/positionpolicyrpc", "./internal/positionpolicy"], [
        "internal/positionpolicyrpc/a217_lower_confirmation_test.go"]),
    "console": ("./internal/console", ["./internal/console", "./internal/positionpolicy"], [
        "internal/console/position_policy_test.go", "internal/console/position_policy_cache_test.go",
        "internal/console/a052_console_test.go", "internal/console/a111_exit_freshness_test.go",
        "internal/console/a079_quarantine_release_test.go",
        "internal/console/a217_reapply_test.go"]),
}
DECL = re.compile(r"^func (Test\w+)\(t \*testing\.T\)")
PROFILE = re.compile(r"^(.+):(\d+)\.(\d+),(\d+)\.(\d+) (\d+) (\d+)$")


def tests_in(path: Path) -> list[str]:
    return [m.group(1) for line in path.read_text(encoding="utf-8").splitlines() if (m := DECL.match(line))]


def main() -> None:
    log = []
    hits: dict[str, list[tuple[str, int, int, int, int]]] = {}  # test -> executed blocks (file, sl, sc, el, ec)
    for name, (pkg, cover, files) in SUITES.items():
        binary = SCRATCH / f"{name}.cover.test"
        cmd = ["go", "test", "-c", "-cover", "-covermode=set", "-coverpkg=" + ",".join(cover), "-o", str(binary), pkg]
        proc = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True,
                              env={**__import__("os").environ, "GOFLAGS": "-buildvcs=false"})
        log.append(f"$ {' '.join(cmd)}\nrc={proc.returncode}\n{proc.stderr.strip()}")
        if proc.returncode != 0:
            raise SystemExit("\n".join(log))
        pkgdir = ROOT / pkg
        for file in files:
            for test in tests_in(ROOT / file):
                prof = SCRATCH / f"{name}.{test}.cov"
                run = subprocess.run([str(binary), "-test.run", f"^{test}$", "-test.count=1",
                                      f"-test.coverprofile={prof}"], cwd=pkgdir, capture_output=True, text=True, timeout=600)
                tail = (run.stdout.strip().splitlines() or [""])[-1]
                log.append(f"{name} {test} rc={run.returncode} {tail}")
                blocks = []
                if prof.exists():
                    for line in prof.read_text().splitlines()[1:]:
                        m = PROFILE.match(line)
                        if m and int(m.group(7)) > 0:
                            path = m.group(1).replace(MODULE + "/", "")
                            blocks.append((path, int(m.group(2)), int(m.group(3)), int(m.group(4)), int(m.group(5))))
                hits[f"{file}:{test}"] = blocks if run.returncode == 0 else []
    result = {}
    for bundle in sorted(BUNDLES.iterdir()):
        ast_path = bundle / "ast.json"
        if not ast_path.exists():
            continue
        ast = json.loads(ast_path.read_text())
        rel = ast["file"]
        rows = {}
        for branch in ast.get("branches") or []:
            line, col = branch["at"]["line"], branch["at"]["column"]
            taken, reached = [], []
            for key, blocks in hits.items():
                mine = [b for b in blocks if b[0] == rel]
                if any(b[1] == line and b[2] > col for b in mine):
                    taken.append(key)
                elif any((b[1], b[2]) <= (line, col) <= (b[3], b[4]) for b in mine):
                    reached.append(key)
            rows[branch["id"]] = {"taken": taken, "reached": reached}
        result[bundle.name] = rows
    out = BUNDLES.parent / "harness"
    (out / "btm-coverage-post.json").write_text(json.dumps(result, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (out / "btm-coverage-post.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    print("ok", len(hits), "tests", len(result), "bundles")


if __name__ == "__main__":
    main()
