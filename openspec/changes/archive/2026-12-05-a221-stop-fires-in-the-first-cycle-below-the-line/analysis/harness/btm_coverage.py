#!/usr/bin/env python3
"""a221 1.4 — a220 harness/btm_coverage.py 를 옮겨 대상(SUITES)만 바꾸고 시험 실행을 병렬(작업자 6)로 함. 편집 전 BTM 의 「어느 시험이 이 분기를 타는가」를 손으로 고르지 않고 커버리지로 잼.
GOFLAGS=-trimpath 는 쓰지 않음(a221 지시 — 소스를 읽는 시험이 있음) — 프로파일 경로는 모듈 경로라 판정 무관.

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
# 후보 = 관측 루프를 모는 engine 시험 파일 + workingSet 을 직접 부르는 파일(rg -l 'ObserveOnce|h\.observe\(\)|\.workingSet\(' --glob '*_test.go' internal/app/engine — 편집 전 HEAD).
# coverpkg 에 journal 포함(2.1 — Journal.ReleaseClearedExitProposal 번들의 엔진 경유 커버리지).
# 태그 tossos_testseams 로 빌드 — 두 태그 파일(a150 · a218 internal)이 그 태그에만 있고, 태그 빌드는 무태그 시험의 상위집합(a221 증거 §5.1).
ENGINE_FILES = sorted(str(p.relative_to(Path(sys.argv[1]).resolve())) for p in (Path(sys.argv[1]).resolve() / "internal/app/engine").glob("*_test.go")
                      if re.search(r"ObserveOnce|h\.observe\(\)|\.workingSet\(", p.read_text(encoding="utf-8")))
SUITES = {
    "engine": ("./internal/app/engine", ["./internal/app/engine", "./internal/journal"], ["tossos_testseams"], ENGINE_FILES),
}
DECL = re.compile(r"^func (Test\w+)\(t \*testing\.T\)")
PROFILE = re.compile(r"^(.+):(\d+)\.(\d+),(\d+)\.(\d+) (\d+) (\d+)$")


def tests_in(path: Path) -> list[str]:
    return [m.group(1) for line in path.read_text(encoding="utf-8").splitlines() if (m := DECL.match(line))]


def main() -> None:
    log = []
    hits: dict[str, list[tuple[str, int, int, int, int]]] = {}  # test -> executed blocks (file, sl, sc, el, ec)
    for name, (pkg, cover, tags, files) in SUITES.items():
        binary = SCRATCH / f"{name}.cover.test"
        cmd = ["go", "test", "-c", "-cover", "-covermode=set", "-coverpkg=" + ",".join(cover)] + (["-tags", ",".join(tags)] if tags else []) + ["-o", str(binary), pkg]
        proc = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True,
                              env={**__import__("os").environ, "GOFLAGS": "-buildvcs=false", "GOCACHE": str(SCRATCH / "gocache")})
        log.append(f"$ {' '.join(cmd)}\nrc={proc.returncode}\n{proc.stderr.strip()}".replace(str(SCRATCH), "<scratch>"))
        if proc.returncode != 0:
            raise SystemExit("\n".join(log))
        pkgdir = ROOT / pkg
        jobs = [(file, test) for file in files for test in tests_in(ROOT / file)]

        def one(job):
            file, test = job
            prof = SCRATCH / f"{name}.{test}.cov"
            run = subprocess.run([str(binary), "-test.run", f"^{test}$", "-test.count=1", "-test.timeout=20m",
                                  f"-test.coverprofile={prof}"], cwd=pkgdir, capture_output=True, text=True, timeout=1500,
                                 env={**__import__("os").environ, "TMPDIR": str(SCRATCH)})
            tail = (run.stdout.strip().splitlines() or [""])[-1]
            blocks = []
            if prof.exists():
                for line in prof.read_text().splitlines()[1:]:
                    m = PROFILE.match(line)
                    if m and int(m.group(7)) > 0:
                        path = m.group(1).replace(MODULE + "/", "")
                        blocks.append((path, int(m.group(2)), int(m.group(3)), int(m.group(4)), int(m.group(5))))
            return file, test, run.returncode, tail, blocks

        from concurrent.futures import ThreadPoolExecutor
        with ThreadPoolExecutor(max_workers=6) as pool:
            done = list(pool.map(one, jobs))
        # 병렬 부하에서만 지는 시간 민감 시험(a221 실측: TestA091TheReportFitsItsShare — 단독 2회 PASS)은 단독으로 한 번 다시 돌림.
        # 두 결과를 다 로그에 남기고, 재실행도 지면 그 시험의 블록은 버림(커버리지를 지어내지 않음).
        for i, (file, test, rc, tail, blocks) in enumerate(done):
            if rc != 0:
                log.append(f"{name} {test} rc={rc} {tail} (parallel; retrying alone)")
                done[i] = one((file, test))
        for file, test, rc, tail, blocks in done:
            log.append(f"{name} {test} rc={rc} {tail}")
            hits[f"{file}:{test}"] = blocks if rc == 0 else []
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
            # a220: `if` 조건이 여러 줄(줄 끝이 || · && · , · ( 로 이어짐)이면 본문 블록은 `{` 로 끝나는 마지막 조건 줄에서 시작함.
            # a219 판은 첫 줄만 봐서 이런 분기(예: SelectRecoverySnapshot B4)를 「본문 미실행」 으로 적었음. case · 한 줄 조건은 그대로.
            src_lines = (ROOT / rel).read_text(encoding="utf-8").splitlines()
            brace = line
            if branch["kind"] == "if":
                n = line
                while n < len(src_lines) and src_lines[n - 1].split("//")[0].rstrip().endswith(("||", "&&", ",", "(")):
                    n += 1
                if n > line and src_lines[n - 1].split("//")[0].rstrip().endswith("{"):
                    brace = n
            taken, reached = [], []
            for key, blocks in hits.items():
                mine = [b for b in blocks if b[0] == rel]
                if any((b[1] == line and b[2] > col) or (brace > line and b[1] == brace) for b in mine):
                    taken.append(key)
                elif any((b[1], b[2]) <= (line, col) <= (b[3], b[4]) for b in mine):
                    reached.append(key)
            rows[branch["id"]] = {"taken": taken, "reached": reached}
        if not ast.get("branches"):
            # 분기 없는 함수(a221 2.1 — Journal.ReleaseClearedExitProposal)는 BTM 의 B1(branchless happy path)을 함수 범위 안 블록 실행으로 잼.
            s, e = ast["start"]["line"], ast["end"]["line"]
            rows["B1"] = {"taken": [k for k, blocks in hits.items() if any(b[0] == rel and b[1] <= e and b[3] >= s for b in blocks)], "reached": []}
        result[bundle.name] = rows
    out = BUNDLES.parent / "harness"
    (out / "btm-coverage.json").write_text(json.dumps(result, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (out / "btm-coverage.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    print("ok", len(hits), "tests", len(result), "bundles")


if __name__ == "__main__":
    main()
