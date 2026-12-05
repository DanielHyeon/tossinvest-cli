#!/usr/bin/env python3
"""a219 3.1 RED — 스크래치 사본에서만 돎(실제 작업 트리 무변).

세 단계:
  (A0) HEAD 원문 + 루프 수준 시험 파일(HEAD 기호만 씀) → 동작 RED
  (A)  HEAD 원문 + a219 시험 파일 둘 + 고친 a218 시험 → 컴파일 RED(새 시그니처)
  (B)  (A) + 선언만 스텁(trailingFloorWatermark · givebackMarksFor 시그니처에 본전 · 시장 인자, 동작은 HEAD 그대로 — KR 한정) → 단언 RED

사용: red.py <worktree> <scratch-dir> <out.txt>
"""
import hashlib
import os
import re
import subprocess
import sys
from pathlib import Path

WT, SCRATCH, OUT = Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve(), Path(sys.argv[3]).resolve()
assert SCRATCH != WT and WT not in SCRATCH.parents, "스크래치는 작업 트리 밖이어야 함"
ENGINE = "internal/app/engine"
TESTS = [f"{ENGINE}/a219_us_trailing_floor_test.go", f"{ENGINE}/a219_us_trailing_floor_internal_test.go",
         f"{ENGINE}/a218_trailing_floor_internal_test.go"]
ENV = dict(os.environ, GOFLAGS="-trimpath", GOCACHE=str(SCRATCH / "gocache"))
RUN = "TestA219|TestA218OnlyAToggledKRJudgementTakesTheFloor"


def sh(args, cwd):
    return subprocess.run(args, cwd=cwd, env=ENV, capture_output=True, text=True)


def fresh(name):
    d = SCRATCH / name
    subprocess.run(["rm", "-rf", str(d)], check=True)
    d.mkdir(parents=True)
    archive = subprocess.run(["git", "-C", str(WT), "archive", "HEAD"], capture_output=True, check=True).stdout
    subprocess.run(["tar", "-x", "-C", str(d)], input=archive, check=True)
    return d


def copy(d, rel):
    (d / rel).write_bytes((WT / rel).read_bytes())


def stub(d):
    """선언만: 두 함수 시그니처와 호출만 바꾸고 동작(KR 한정 · 본전 무시)은 HEAD 그대로."""
    f = d / ENGINE / "a218_trailing_floor.go"
    s = f.read_text()
    s = s.replace("watermark, armed, err := trailingFloorWatermark(m, quote)\n",
                  "watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, clock.MarketKR)\n", 1)
    s = s.replace("func trailingFloorWatermark(m managed, quote observedQuote) (string, bool, error) {",
                  "func trailingFloorWatermark(m managed, quote observedQuote, _ string, _ clock.Market) (string, bool, error) {", 1)
    f.write_text(s)
    g = d / ENGINE / "a218_giveback.go"
    s = g.read_text()
    s = s.replace("func givebackMarksFor(m managed, quote observedQuote, at time.Time) []journal.GivebackMark {",
                  "func givebackMarksFor(m managed, quote observedQuote, breakEven string, at time.Time) []journal.GivebackMark {", 1)
    s = s.replace("watermark, armed, err := trailingFloorWatermark(m, quote)\n",
                  "watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, clock.MarketKR)\n", 1)
    s = s.replace("givebackMarksFor(m, quote, observedAt)", 'givebackMarksFor(m, quote, "", observedAt)', 1)
    g.write_text(s)


def test(d, tags):
    args = ["go", "test", "-count=1", "-v"] + (["-tags", "tossos_testseams"] if tags else []) + ["-run", RUN, "./" + ENGINE]
    r = sh(args, d)
    keep = [l for l in (r.stdout + r.stderr).splitlines()
            if re.match(r"\s*(--- (FAIL|PASS)|FAIL|ok|PASS|#|internal/|\S+_test\.go:\d+)", l) or "_test.go:" in l]
    return "$ " + " ".join(args) + "\n" + "\n".join(keep) + f"\nrc={r.returncode}\n"


def main():
    head = subprocess.run(["git", "-C", str(WT), "rev-parse", "--short", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    gover = subprocess.run(["go", "version"], capture_output=True, text=True).stdout.strip()
    lines = [f"# a219 3.1 RED — {gover} · HEAD {head}(생산 Go 소스 = base 2a7fa2cad 와 같은 바이트 — 시험 파일은 아래 sha256 판) · harness analysis/harness/red.py",
             "# 실행 자리: 스크래치 사본(git archive HEAD → 시험 파일만 복사). 실제 작업 트리 무변. GOFLAGS=-trimpath · 전용 GOCACHE.",
             "# 시험 파일 sha256(이 RED 가 돈 바이트 = 커밋한 바이트):"]
    for rel in TESTS:
        lines.append(f"#   {hashlib.sha256((WT / rel).read_bytes()).hexdigest()}  {rel}")
    d = fresh("red-a0")
    copy(d, TESTS[0])
    lines += ["", "## (A0) 동작 RED — HEAD 원문 + 루프 수준 시험 파일(HEAD 기호만 씀, 태그 없음)", test(d, False)]
    d = fresh("red-a")
    for rel in TESTS:
        copy(d, rel)
    lines += ["## (A) 컴파일 RED — 생산 .go 무편집(HEAD) + 시험 파일 셋(태그 tossos_testseams)", test(d, True)]
    stub(d)
    lines += ["## (B) 선언만 스텁(시그니처 · 호출만, 동작 = HEAD KR 한정) — 단언 RED", test(d, True)]
    OUT.write_text("\n".join(lines) + "\n")


if __name__ == "__main__":
    main()
