#!/usr/bin/env python3
"""a225 3.3 — btm_coverage.py(1.4 편집 전 판)의 후보에서 지운 r2 탐침을 빼고 a225 시험 파일을 더함, 출력 이름만 -post.
(원래 머리) a225 1.4 — a223 harness/btm_coverage.py 를 옮겨 대상(SUITES)만 바꿈. 편집 전 BTM 의 「어느 시험이 이 분기를 타는가」를 손으로 고르지 않고 커버리지로 잼.
GOFLAGS=-trimpath 는 쓰지 않음(a225 지시) — 프로파일 경로는 모듈 경로라 판정 무관.

시험 바이너리를 패키지마다 한 번 `-cover -covermode=set` 로 빌드하고, 후보 시험 함수를 하나씩 `-test.run '^이름$'` 으로 돌려
프로파일을 모음. 분기 (L, C) 의 판정:
  - taken   : 줄 L 에서 열 C 뒤에 시작하는 블록(그 분기의 본문 · case 몸통)이 실행됨
  - reached : 위가 없고 (L, C) 를 덮는 블록이 실행됨(조건은 평가됐으나 본문 미실행, 또는 조건이 여러 줄이라 본문 시작을 못 가림)
사용: python3 -I btm_coverage.py <worktree> <scratch-dir> <bundle-root>
출력: <bundle-root>/../harness/btm-coverage-post.json, 실행 원문 <bundle-root>/../harness/btm-coverage-post.log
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
    # 후보 = 편집 예정 함수 셋(submit · endExitOrderCycle · Context.ExitObserver — edit-surface §1)을 부르는 시험 파일.
    # submit: 손절 · 익절 제출 갈래(exitloop · a091 0주 · a094 치움 · a129 줄 · a197 반대 미체결 · a207 해소 · a087 가격 · a166 우선순위 · a225 탐침).
    # endExitOrderCycle: 모든 ObserveOnce 의 defer 라 위 파일이 다 지나감. Context.ExitObserver: 생산 조립 시험(a092 · a094 · a198 · a199 · guardian · tracer — 게이트 꺼짐 갈래).
    # 태그 tossos_testseams 로 한 바이너리 — 무태그 파일도 같이 들어감.
    "engine": ("./internal/app/engine", ["./internal/app/engine"], ["tossos_testseams"], [
        "internal/app/engine/exitloop_test.go", "internal/app/engine/a129_exit_order_log_test.go",
        "internal/app/engine/a197_external_opposite_buy_test.go", "internal/app/engine/a197_external_opposite_buy_internal_test.go",
        "internal/app/engine/a091_stop_sold_nothing_test.go", "internal/app/engine/a207_unblock_notice_test.go",
        "internal/app/engine/a207_unblock_notice_internal_test.go", "internal/app/engine/a094_exit_clear_test.go",
        "internal/app/engine/a094_exit_clear_more_test.go", "internal/app/engine/a225_evidence_probe_test.go",
        "internal/app/engine/a198_clearing_cancel_test.go",
        "internal/app/engine/a092_exit_record_only_wiring_test.go", "internal/app/engine/a094_wiring_test.go",
        "internal/app/engine/a199_exit_only_runtime_test.go", "internal/app/engine/guardian_production_test.go",
        "internal/app/engine/a087_exit_wire_test.go", "internal/app/engine/a087_lower_limit_internal_test.go",
        "internal/app/engine/a166_priority_origin_test.go", "internal/app/engine/tracer_test.go",
        "internal/app/engine/a199_exit_only_test.go", "internal/app/engine/a225_sellable_cap_test.go",
        "internal/app/engine/a225_sellable_cap_internal_test.go", "internal/app/engine/a087_submit_structure_test.go",
        # origin/main 병합(f46b7d90a) 뒤: a221 같은 주기 재판정 시험도 submit 손절 제출 갈래를 지남.
        "internal/app/engine/a221_after_clear_test.go", "internal/app/engine/a221_reread_guards_test.go"]),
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
        for file in files:
            for test in tests_in(ROOT / file):
                prof = SCRATCH / f"{name}.{test}.cov"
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
    (out / "btm-coverage-post.json").write_text(json.dumps(result, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (out / "btm-coverage-post.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    print("ok", len(hits), "tests", len(result), "bundles")


if __name__ == "__main__":
    main()
