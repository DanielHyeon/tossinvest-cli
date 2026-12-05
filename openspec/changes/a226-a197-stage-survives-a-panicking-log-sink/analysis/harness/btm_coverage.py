#!/usr/bin/env python3
"""a226 1.4 · 3.3 — a225 harness/btm_coverage.py 를 옮겨 대상(SUITES)과 출력 이름(pre · post)만 바꿈. BTM 의 「어느 시험이 이 분기를 타는가」를 손으로 고르지 않고 커버리지로 잼.
GOFLAGS=-trimpath 는 쓰지 않음 — 프로파일 경로는 모듈 경로라 판정 무관.

시험 바이너리를 패키지마다 한 번 `-cover -covermode=set` 로 빌드하고, 후보 시험 함수를 하나씩 `-test.run '^이름$'` 으로 돌려
프로파일을 모음. 분기 (L, C) 의 판정:
  - taken   : 줄 L 에서 열 C 뒤에 시작하는 블록(그 분기의 본문 · case 몸통)이 실행됨
  - reached : 위가 없고 (L, C) 를 덮는 블록이 실행됨(조건은 평가됐으나 본문 미실행, 또는 조건이 여러 줄이라 본문 시작을 못 가림)
rc != 0 인 시험(예: 편집 전 탐침의 FAIL 갈래)은 커버리지를 버림(통과한 실행만 근거).
사용: python3 -I btm_coverage.py <worktree> <scratch-dir> <bundle-root> pre|post
출력: <bundle-root>/../harness/btm-coverage-<pre|post>.json, 실행 원문 같은 이름 .log
"""
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
BUNDLES = Path(sys.argv[3]).resolve()
MODE = sys.argv[4]  # pre = 편집 전(증거 탐침 포함), post = 편집 뒤(탐침 대신 a226 정식 시험)
MODULE = "github.com/JungHoonGhae/tossinvest-cli"

# 패키지 → (커버할 패키지들, 후보 시험 파일들)
# 후보 = 편집 함수 둘(externalBuyLog · givebackFailed — edit-surface §1)에 닿는 시험 파일: a197 단계를 켜는 파일(ExternalBuyCancel 참) ·
# 눌림 기록 핸들 · 싱크를 다는 파일(GivebackMarks · GivebackLog) — rg 실측(edit-surface §3). 태그 tossos_testseams 로 한 바이너리(무태그 파일 포함).
COMMON = [
    "internal/app/engine/a197_external_opposite_buy_test.go", "internal/app/engine/a197_external_opposite_buy_internal_test.go",
    "internal/app/engine/a218_trailing_floor_test.go", "internal/app/engine/a218_trailing_floor_internal_test.go",
    "internal/app/engine/a219_us_trailing_floor_test.go", "internal/app/engine/a219_us_trailing_floor_internal_test.go",
    "internal/app/engine/a222_quote_currency_test.go", "internal/app/engine/a225_sellable_cap_test.go",
]
EXTRA = {"pre": ["internal/app/engine/a226_evidence_probe_test.go"], "post": ["internal/app/engine/a226_panicking_sink_test.go"]}
SUITES = {
    "engine": ("./internal/app/engine", ["./internal/app/engine"], ["tossos_testseams"], COMMON + EXTRA[MODE]),
}
DECL = re.compile(r"^func (Test\w+)\(t \*testing\.T\)")
PROFILE = re.compile(r"^(.+):(\d+)\.(\d+),(\d+)\.(\d+) (\d+) (\d+)$")


def tests_in(path: Path) -> list[str]:
    return [m.group(1) for line in path.read_text(encoding="utf-8").splitlines() if (m := DECL.match(line))]


def main() -> None:
    log = []
    hits: dict[str, list[tuple[str, int, int, int, int]]] = {}  # test -> executed blocks (file, sl, sc, el, ec)
    for name, (pkg, cover, tags, files) in SUITES.items():
        binary = SCRATCH / f"{name}.{MODE}.cover.test"
        cmd = ["go", "test", "-c", "-cover", "-covermode=set", "-coverpkg=" + ",".join(cover)] + (["-tags", ",".join(tags)] if tags else []) + ["-o", str(binary), pkg]
        proc = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True,
                              env={**__import__("os").environ, "GOFLAGS": "-buildvcs=false", "GOCACHE": str(SCRATCH / "gocache")})
        log.append(f"$ {' '.join(cmd)}\nrc={proc.returncode}\n{proc.stderr.strip()}".replace(str(SCRATCH), "<scratch>"))
        if proc.returncode != 0:
            raise SystemExit("\n".join(log))
        pkgdir = ROOT / pkg
        for file in files:
            for test in tests_in(ROOT / file):
                prof = SCRATCH / f"{name}.{MODE}.{test}.cov"
                run = subprocess.run([str(binary), "-test.run", f"^{test}$", "-test.count=1",
                                      f"-test.coverprofile={prof}"], cwd=pkgdir, capture_output=True, text=True, timeout=600,
                                      env={**__import__("os").environ, "TMPDIR": str(SCRATCH)})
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
        result[bundle.name] = rows
    out = BUNDLES.parent / "harness"
    (out / f"btm-coverage-{MODE}.json").write_text(json.dumps(result, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (out / f"btm-coverage-{MODE}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    print("ok", len(hits), "tests", len(result), "bundles")


if __name__ == "__main__":
    main()
