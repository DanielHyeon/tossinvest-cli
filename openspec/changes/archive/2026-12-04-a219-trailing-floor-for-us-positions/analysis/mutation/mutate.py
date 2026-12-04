#!/usr/bin/env python3
"""a219 4.1 — 변이 원장 하네스(사본 트리에서만 돎 — 실제 작업 트리는 읽기만).

순서:
  1. 실제 작업 트리의 HEAD sha 와 `git status --porcelain` 을 기록(끝에 다시 재서 같아야 함).
  2. `git archive HEAD` 를 스크래치 사본(pid 붙은 디렉터리)으로 풂 — 사본의 HEAD 소스에서 변이할 원문이 정확히 1 번 나오는지(닿음) 먼저 확인.
  3. 무변이 대조군: 사본 그대로 선택 시험을 돌려 GREEN 이어야 함(아니면 멈춤 — 계측기가 눈멀었는지 가름).
  4. 변이마다: 원본 바이트에서 그 한 곳만 바꿔 쓰고 → 컴파일 + 선택 시험 → 원본 바이트로 되돌림 → 되돌린 파일 sha256 이 원본과 같은지 확인.
     판정: 시험 FAIL = CAUGHT, 컴파일 실패 = 무효(멈춤), 통과 = SURVIVED.
  5. 실제 작업 트리 HEAD · status 재측정 — 바뀌었으면 실패.
사용: python3 -I mutate.py <worktree> <scratch-root> <ledger.json> [<mutant-id> ...]
"""
import hashlib
import json
import os
import subprocess
import sys
import time
from pathlib import Path

WT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve() / f"mut-{os.getpid()}"
LEDGER = Path(sys.argv[3]).resolve()
ONLY = set(sys.argv[4:])
assert WT not in SCRATCH.parents and SCRATCH != WT, "사본은 작업 트리 밖이어야 함"

TF = "internal/app/engine/a218_trailing_floor.go"
GB = "internal/app/engine/a218_giveback.go"
RUN = ["go", "test", "-count=1", "-tags", "tossos_testseams", "-run", "TestA219|TestA218", "./internal/app/engine"]

# (id, design 원장 항목, 파일, 원문, 변이)
MUTANTS = [
    ("M01", "시장 조건 KR 로 되돌림(하한)", TF,
     "	if err != nil || (market != clock.MarketKR && market != clock.MarketUS) {\n		return m\n	}\n	watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, market)",
     "	if err != nil || market != clock.MarketKR {\n		return m\n	}\n	watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, market)"),
    ("M02", "시장 조건 KR 로 되돌림(기록)", GB,
     "	if err != nil || (market != clock.MarketKR && market != clock.MarketUS) {\n		return nil\n	}",
     "	if err != nil || market != clock.MarketKR {\n		return nil\n	}"),
    ("M03", "US 여유 조건 제거", TF,
     "	if market != clock.MarketUS || cmp < 0 {",
     "	if market != clock.MarketUS || cmp < 0 || true {"),
    ("M04", "여유 ≥ → >", TF,
     "	cmp, err = riskcalc.CompareDecimal(watermark, margin)\n	if err != nil {\n		return \"\", false, err\n	}\n	return watermark, cmp >= 0, nil",
     "	cmp, err = riskcalc.CompareDecimal(watermark, margin)\n	if err != nil {\n		return \"\", false, err\n	}\n	return watermark, cmp > 0, nil"),
    ("M05", "여유를 KR 에도 적용", TF,
     "	if market != clock.MarketUS || cmp < 0 {",
     "	if cmp < 0 {"),
    ("M06", "여유 배율 1.007 → 1", TF,
     "	trailingFloorUSBreakEvenMargin = \"1.007\"",
     "	trailingFloorUSBreakEvenMargin = \"1\""),
    ("M07", "기록이 하한과 다른 무장 판정(기록만 KR 식)", GB,
     "	watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, market)",
     "	watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, clock.MarketKR)"),
    ("M08", "기록 쪽 본전 누락(US 도 계산 안 함)", GB,
     "err == nil && market == clock.MarketUS {",
     "err == nil && market == clock.MarketUS && false {"),
    ("M09", "다른 포지션 본전 사용(첫 US 본전을 주기 내내 재사용)", GB,
     "		breakEven := \"\"\n		if market, err := clock.ParseMarket(m.position.Market); err == nil && market == clock.MarketUS {",
     "		if market, err := clock.ParseMarket(m.position.Market); err == nil && market == clock.MarketUS && staleBreakEven == \"\" {"),
    ("M10", "US 의 진입 × 1.012 항 제거", TF,
     "	if market != clock.MarketUS || cmp < 0 {",
     "	if market != clock.MarketUS {"),
    ("M11", "US 기록에서 본전 실패를 무시하고 기록(설계상 동등 — fail-closed)", GB,
     "			if breakEven, err = o.breakEven(m); err != nil {\n				continue\n			}",
     "			breakEven, _ = o.breakEven(m)"),
    # 구현 리뷰(gstack P2-1 · P2-2) 처분 — 수리 전 커밋에서 SURVIVED, 수리 후 CAUGHT 를 같은 하네스로 잼(ledger-review-*.json).
    ("M12", "US 진입 배율 경계 cmp < 0 → cmp <= 0(정확히 진입 × 1.012 에서 여유 검사 없이 무장)", TF,
     "	if market != clock.MarketUS || cmp < 0 {",
     "	if market != clock.MarketUS || cmp <= 0 {"),
    ("M13", "기록 경로 US 본전 실패 continue → break(뒤 포지션 기록 전부 누락)", GB,
     "			if breakEven, err = o.breakEven(m); err != nil {\n				continue\n			}",
     "			if breakEven, err = o.breakEven(m); err != nil {\n				break\n			}"),
    ("R01", "닿음 확인 — a218 D3 (b) 무력화(시험 5 가 복구 충돌 경로에 닿는지)", TF,
     "	_, _, err := exitpolicy.SelectRecoverySnapshot(saved, snapshot)\n	return err != nil",
     "	_, _, _ = exitpolicy.SelectRecoverySnapshot(saved, snapshot)\n	return false"),
]
# M09 는 두 자리를 바꿈: 루프 안의 지역 본전 대신 루프 밖 변수 하나(첫 계산값을 이후 US 포지션이 그대로 씀).
EXTRA = {
    "M09": [(GB, "	var fresh []journal.GivebackMark\n	for _, m := range g.states {",
             "	var fresh []journal.GivebackMark\n	staleBreakEven := \"\"\n	for _, m := range g.states {"),
            (GB, "			if breakEven, err = o.breakEven(m); err != nil {\n				continue\n			}\n		}\n		for _, mark := range givebackMarksFor(m, quote, breakEven, observedAt) {",
             "			if staleBreakEven, err = o.breakEven(m); err != nil {\n				continue\n			}\n		}\n		for _, mark := range givebackMarksFor(m, quote, staleBreakEven, observedAt) {")],
}
ENV = dict(os.environ, GOFLAGS="-trimpath", GOCACHE=str(Path(sys.argv[2]).resolve() / "gocache"), TMPDIR=str(Path(sys.argv[2]).resolve()))


def git(*args):
    return subprocess.run(["git", "-C", str(WT), *args], capture_output=True, text=True, check=True).stdout


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests():
    t0 = time.time()
    r = subprocess.run(RUN, cwd=SCRATCH, env=ENV, capture_output=True, text=True, timeout=1800)
    out = r.stdout + r.stderr
    failed = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL: ")})
    build_failed = "[build failed]" in out or "setup failed" in out
    return r.returncode, failed, build_failed, round(time.time() - t0, 1), out


def main():
    head0, status0 = git("rev-parse", "HEAD").strip(), git("status", "--porcelain")
    subprocess.run(["rm", "-rf", str(SCRATCH)], check=True)
    SCRATCH.mkdir(parents=True)
    archive = subprocess.run(["git", "-C", str(WT), "archive", "HEAD"], capture_output=True, check=True).stdout
    subprocess.run(["tar", "-x", "-C", str(SCRATCH)], input=archive, check=True)
    pristine = {rel: (SCRATCH / rel).read_bytes() for rel in (TF, GB)}
    selected = [m for m in MUTANTS if not ONLY or m[0] in ONLY]
    # 닿음: 변이 원문이 사본 HEAD 소스에 정확히 한 번.
    for mid, _, rel, old, _ in selected:
        n = pristine[rel].decode().count(old)
        assert n == 1, f"{mid}: 원문이 {rel} 에 {n} 번 — 닿지 않음"
        for xrel, xold, _ in EXTRA.get(mid, []):
            assert pristine[xrel].decode().count(xold) == 1, f"{mid}: 보조 원문이 {xrel} 에 정확히 한 번이 아님"
    rows = {"head": head0, "go": subprocess.run(["go", "version"], capture_output=True, text=True).stdout.strip(),
            "command": " ".join(RUN), "mutants": []}
    rc, failed, build, secs, out = run_tests()
    rows["control"] = {"rc": rc, "failed": failed, "seconds": secs}
    if rc != 0:
        raise SystemExit("무변이 대조군이 GREEN 이 아님 — 멈춤\n" + out[-3000:])
    for mid, label, rel, old, new in selected:
        edits = [(rel, old, new)] + EXTRA.get(mid, [])
        texts = {r: pristine[r].decode() for r in pristine}
        for erel, eold, enew in edits:
            texts[erel] = texts[erel].replace(eold, enew, 1)
        for erel in {e[0] for e in edits}:
            (SCRATCH / erel).write_text(texts[erel])
        rc, failed, build, secs, out = run_tests()
        for erel in pristine:
            (SCRATCH / erel).write_bytes(pristine[erel])
            assert hashlib.sha256(pristine[erel]).hexdigest() == sha(SCRATCH / erel), f"{mid}: 되돌림 실패 {erel}"
        if build:
            raise SystemExit(f"{mid}: 컴파일 실패 — 변이 무효\n" + out[-3000:])
        verdict = "CAUGHT" if rc != 0 and failed else ("SURVIVED" if rc == 0 else "ERROR")
        rows["mutants"].append({"id": mid, "label": label, "file": rel, "verdict": verdict, "rc": rc, "killed_by": failed, "seconds": secs})
        print(mid, verdict, failed, flush=True)
    head1, status1 = git("rev-parse", "HEAD").strip(), git("status", "--porcelain")
    rows["worktree_unchanged"] = head0 == head1 and status0 == status1
    LEDGER.write_text(json.dumps(rows, ensure_ascii=False, indent=1) + "\n")
    subprocess.run(["rm", "-rf", str(SCRATCH)], check=True)
    if not rows["worktree_unchanged"]:
        raise SystemExit("실제 작업 트리가 바뀜 — 실패")


if __name__ == "__main__":
    main()
