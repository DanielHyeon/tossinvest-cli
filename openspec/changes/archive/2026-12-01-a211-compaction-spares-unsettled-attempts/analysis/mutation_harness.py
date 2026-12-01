#!/usr/bin/env python3
"""a211 변이 하네스(design D5) — 사본 위에서 변이를 하나씩 심고 해당 패키지의 a206 · a211 시험을 돌림.

규칙(저장소 교훈):
  - 원본 worktree 는 건드리지 않음. 사본은 `git archive <sha>` 로 만들고 pid 를 붙인 디렉터리에 둠(두 판이 한 사본을 쓰지 않음).
  - 무변이 대조군이 GREEN 이 아니면 멈춤(사본이 깨졌으면 모든 변이가 「CAUGHT」 로 찍힘).
  - 변이는 정확히 한 번 일치해야 심음(0 · 2 이상이면 멈춤) — 「안 닿은 변이」를 생존으로 세지 않음.
  - 빌드 실패는 CAUGHT 가 아니라 BUILD 로 따로 셈.
  - 한 번에 하나씩, GOFLAGS=-trimpath · 전용 GOCACHE.

쓰는 법: python3 mutation_harness.py --scratch <scratch 디렉터리> [--only M1,M2]
결과는 표준 출력에 표로, 원문 로그는 <scratch>/a211-impl-mut-<pid>/logs/ 에 남김.
"""

from __future__ import annotations

import argparse
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]  # openspec/changes/<id>/analysis/ → 저장소 루트
JFILE = "internal/journal/a206_exit_evidence_compact.go"
CFILE = "cmd/tossctl/a206_exit_evidence_compact.go"
JPKG, CPKG = "./internal/journal/", "./cmd/tossctl/"
RUN = "A206|A211"

SETTLED = "('CONFIRMED','NOT_DISPATCHED','FAILED_CONFIRMED')"
START_BLOCK = (
    "\tlog, err := audit.Open(audit.Options{Path: filepath.Join(dir, audit.FileName), Clock: deps.clock,\n"
    "\t\tSubject: strings.TrimSpace(opts.operator)})\n"
    "\tif err == nil {\n"
    "\t\terr = log.RecordAction(auditActionExitEvidenceCompact, \"journal.exit_events.evidence\", \"\",\n"
    "\t\t\tfmt.Sprintf(\"approval=%s; note=%s; outcome=started\", approval, note))\n"
    "\t}\n"
    "\tif err != nil {\n"
    "\t\treturn fmt.Errorf(\"engine exit-evidence-compact: refused, nothing was changed — recording the start audit line: %w\", err)\n"
    "\t}\n"
)
OPEN_LINE = "\tj, compactErr := deps.open(ctx, journal.Options{Path: path, Clock: deps.clock})\n"
END_CALL = "\tif err := log.RecordAction(auditActionExitEvidenceCompact, \"journal.exit_events.evidence\", summary,\n"
END_TAIL = "approval, note, report.Backup, outcome)); err != nil {\n"

# (id, 설명, 파일, 패키지, [(old, new), ...])
MUTANTS = [
    ("M1", "(가) 둘째 절(비해소 상태) 삭제", JFILE, JPKG,
     [(f"\n\t                           OR m.state NOT IN {SETTLED}))", "))")]),
    ("M2", "NOT IN → IN", JFILE, JPKG, [(f"OR m.state NOT IN {SETTLED}", f"OR m.state IN {SETTLED}")]),
    ("M3", "둘째 절을 손으로 쓴 비해소 다섯 IN(...) 으로", JFILE, JPKG,
     [(f"OR m.state NOT IN {SETTLED}",
       "OR m.state IN ('RECORDED','DISPATCH_STARTED','ACKED','IN_DOUBT','UNRESOLVED_IN_DOUBT')")]),
    ("M4", "리터럴에 UNRESOLVED_IN_DOUBT 추가", JFILE, JPKG,
     [(SETTLED, "('CONFIRMED','NOT_DISPATCHED','FAILED_CONFIRMED','UNRESOLVED_IN_DOUBT')")]),
    ("M5", "시작 줄 실패를 무시하고 진행", CFILE, CPKG,
     [("\t\treturn fmt.Errorf(\"engine exit-evidence-compact: refused, nothing was changed — recording the start audit line: %w\", err)\n",
       "\t\t_ = err // a211 M5\n")]),
    ("M6", "시작 줄을 open 뒤로 이동", CFILE, CPKG, [(START_BLOCK, ""), (OPEN_LINE, OPEN_LINE + START_BLOCK)]),
    ("M7a", "성공 경로의 끝 줄 삭제", CFILE, CPKG,
     [(END_CALL, "\tif err := func() error {\n\t\tif compactErr == nil {\n\t\t\treturn nil\n\t\t}\n\t\treturn log.RecordAction("
                 "auditActionExitEvidenceCompact, \"journal.exit_events.evidence\", summary,\n"),
      (END_TAIL, "approval, note, report.Backup, outcome))\n\t}(); err != nil {\n")]),
    ("M7b", "백업 전 실패 경로의 끝 줄 삭제(a206 의 「백업 있을 때만」)", CFILE, CPKG,
     [("\t// 끝 줄 — 성공이든 실패든", "\tif compactErr != nil && report.Backup == \"\" {\n\t\treturn compactErr\n\t}\n\t// 끝 줄 — 성공이든 실패든")]),
    ("M8", "(가)의 OR → AND", JFILE, JPKG,
     [("<> ''\n\t                           OR m.state", "<> ''\n\t                           AND m.state")]),
    ("M9", "(나) 삭제", JFILE, JPKG,
     [("\n\t   AND NOT (EXISTS (SELECT 1 FROM intents i WHERE i.id = e.proposed_intent_id)\n"
       "\t            AND NOT EXISTS (SELECT 1 FROM mutation_attempts m2 WHERE m2.intent_id = e.proposed_intent_id))", "")]),
    ("M10", "배선 검사에서 deps.open == nil 삭제", CFILE, CPKG,
     [(" || deps.clock == nil || deps.open == nil {", " || deps.clock == nil {")]),
    ("M11", "(가)의 브로커 절 삭제(gstack 1회차 지적 1)", JFILE, JPKG,
     [("AND (coalesce(m.broker_order_id, '') <> ''\n\t                           OR m.state", "AND (m.state")]),
    ("M12", "브로커 절을 집계형(모든 attempt 가 번호를 가질 때만)으로(gstack 2회차)", JFILE, JPKG,
     [("AND (coalesce(m.broker_order_id, '') <> ''\n",
       "AND ((SELECT min(coalesce(m3.broker_order_id,'')) FROM mutation_attempts m3 WHERE m3.intent_id = m.intent_id) <> ''\n")]),
]


def sh(cmd: list[str], cwd: Path, env: dict | None = None) -> subprocess.CompletedProcess:
    return subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--scratch", required=True, help="사본 · GOCACHE 를 둘 디렉터리(저장소 밖)")
    ap.add_argument("--only", default="", help="쉼표로 고른 변이 id")
    args = ap.parse_args()
    scratch = Path(args.scratch).resolve()
    if scratch.is_relative_to(ROOT):
        sys.exit("scratch must be outside the repository")
    sha = sh(["git", "rev-parse", "HEAD"], ROOT).stdout.strip()
    dirty = sh(["git", "status", "--porcelain", "--", JFILE, CFILE, "internal/journal", "cmd/tossctl"], ROOT).stdout.strip()
    if dirty:
        sys.exit(f"uncommitted changes under the mutated packages — the copy is built from HEAD {sha}:\n{dirty}")

    work = scratch / f"a211-impl-mut-{os.getpid()}"
    logs = work / "logs"
    logs.mkdir(parents=True)
    env = dict(os.environ, GOFLAGS="-trimpath", GOCACHE=str(scratch / "a211-impl-gocache"))
    print(f"HEAD {sha} · copies under {work}")

    def fresh_copy() -> Path:
        src = work / "src"
        if src.exists():
            shutil.rmtree(src)
        src.mkdir()
        arch = subprocess.run(["git", "archive", sha, "go.mod", "go.sum", "cmd", "internal", "fixtures", "schemas"],
                              cwd=ROOT, capture_output=True, check=True).stdout
        subprocess.run(["tar", "-x", "-C", str(src)], input=arch, check=True)
        return src

    def run(src: Path, pkg: str, tag: str) -> tuple[int, str]:
        p = sh(["go", "test", pkg, "-run", RUN, "-count=1"], src, env)
        out = p.stdout + p.stderr
        (logs / f"{tag}.log").write_text(out)
        return p.returncode, out

    # 무변이 대조군 — 두 패키지 모두 GREEN 이어야 진행.
    src = fresh_copy()
    for pkg in (JPKG, CPKG):
        rc, out = run(src, pkg, "control-" + pkg.strip("./").replace("/", "-"))
        print(f"control {pkg}: rc={rc}")
        if rc != 0:
            print(out[-3000:])
            sys.exit("control is not GREEN — stop (a broken copy would make every mutant look CAUGHT)")

    only = {m for m in args.only.split(",") if m}
    rows = []
    for mid, desc, rel, pkg, edits in MUTANTS:
        if only and mid not in only:
            continue
        src = fresh_copy()
        path = src / rel
        text = path.read_text()
        for old, new in edits:
            n = text.count(old)
            if n != 1:
                sys.exit(f"{mid}: pattern matched {n} times (want exactly 1) — the mutant would not reach its target")
            text = text.replace(old, new)
        path.write_text(text)
        rc, out = run(src, pkg, mid)
        failed = sorted(set(re.findall(r"^--- FAIL: (\S+)", out, re.M)))
        if rc == 0:
            verdict = "SURVIVED"
        elif failed:
            verdict = "CAUGHT"
        else:
            verdict = "BUILD" if "[build failed]" in out or "setup failed" in out else "ERROR"
        rows.append((mid, desc, verdict, failed))
        print(f"{mid}\t{verdict}\t{', '.join(failed)}", flush=True)

    shutil.rmtree(work / "src", ignore_errors=True)
    print("\n| 변이 | 내용 | 판정 | 실패한 시험 |\n|---|---|---|---|")
    for mid, desc, verdict, failed in rows:
        print(f"| {mid} | {desc} | {verdict} | {' · '.join(f'`{t}`' for t in failed) or '—'} |")
    return 0


if __name__ == "__main__":
    sys.exit(main())
