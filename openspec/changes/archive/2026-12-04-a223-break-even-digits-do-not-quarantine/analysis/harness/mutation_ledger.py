#!/usr/bin/env python3
"""a223 4.1 — 변이 원장 M1~M4(design 「변이 원장」) + M5(구현자가 찾은 분기: breakEven B1) + M6(4.3 구현 리뷰 P3-1: a220 D2 끔).

a220 harness/mutation_ledger.py 를 옮겨 대상 · 선택 시험 · 변이 목록만 바꿈.
사본 하나(git archive <rev> 의 go.mod go.sum internal cmd)를 <scratch>/a223-mut-<pid>/ 에 만들고, 변이마다 대상 파일을 원본 바이트로
되돌린 뒤(sha 확인) 문자열 치환 하나(정확히 1 회 일치 단언)를 적용해 선택 시험을 돌림. 한 번에 한 판(순차). 무변이 대조군이 GREEN 이 아니면 멈춤.
실제 worktree 의 대상 파일 sha 는 시작 · 끝에 같아야 함(사본만 변이). GOFLAGS 에 -trimpath 를 넣지 않음(소스를 읽는 시험이 있음).
사용: python3 -I mutation_ledger.py <worktree> <scratch-dir> [<rev> [<id,id…> [<출력 이름>]]]
출력: <change>/analysis/mutation/<출력 이름>.json · .log
"""
import hashlib
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
REV = sys.argv[3] if len(sys.argv) > 3 else "HEAD"
ONLY = set(sys.argv[4].split(",")) if len(sys.argv) > 4 else None
STEM = sys.argv[5] if len(sys.argv) > 5 else "ledger"
CHANGE = ROOT / "openspec/changes/a223-break-even-digits-do-not-quarantine"
OUT = CHANGE / "analysis/mutation"
EXITLOOP = "internal/app/engine/exitloop.go"
COSTS = "internal/costs/costs.go"
RECOVERY = "internal/exitpolicy/recovery.go"

# 선택 시험: a223 새 시험 전부 · 11b 재정의 · a218 OFF 골든 · 수량 0 거절을 두 호출자 쪽에서 고정하는 기존 태그 시험 둘(edit-surface §3)
# · costs 의 a223 비례 시험. 태그 tossos_testseams 로 돌려 태그 내부 시험까지 넣음(무태그 파일도 같이 빌드됨).
RUN = ("^(TestA223|TestA220ScaleInBreakEvenDigitsKeepJudging|TestA218OffJudgementsMatchTheHeadGolden"
       "|TestA218AnUnpricedBreakEvenIsRefusedAsBefore|TestA219GivebackComputesEachUSBreakEvenOnly)")
PACKAGES = ["./internal/costs/", "./internal/app/engine/"]
TAGS = ["-tags", "tossos_testseams"]

BE_CALL = "\treturn o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, \"1\", market)\n"
# (id, 설명, 파일, 원문, 치환)
MUTANTS = [
    ("M1", "수량 인자를 다시 현재 수량으로(옛 정의)", EXITLOOP,
     BE_CALL, "\treturn o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, quantity, market)\n"),
    ("M2", "수량 공백 · 0 거절(B2) 삭제", EXITLOOP,
     "\tif quantity == \"\" || isZeroQuantity(quantity) {\n\t\treturn \"\", fmt.Errorf(\"position %s holds no quantity to price a break-even against\", m.position.ID)\n\t}\n",
     "\t_ = quantity\n"),
    ("M3", "\"1\" 대신 \"3\"(2 의 거듭제곱은 IEEE 비트 동치라 안 씀 — r1 P2-1)", EXITLOOP,
     BE_CALL, "\treturn o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, \"3\", market)\n"),
    ("M4", "costs 에 최소 수수료 1(그 통화 단위) — 비용 비례 전제 붕괴", COSTS,
     "\tcommission := value * commissionRate\n", "\tcommission := math.Max(value*commissionRate, 1)\n"),
    ("M5", "breakEven B1(시장 해석 실패 반환) 삭제 — 동등 예상: 영값 시장을 costs 가 다시 거절", EXITLOOP,
     "\tmarket, err := clock.ParseMarket(m.position.Market)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tquantity :=",
     "\tmarket, _ := clock.ParseMarket(m.position.Market)\n\tquantity :="),
    ("M6", "a220 D2(HALF_RISK 다음 보호선만 다른 쌍 면제) 끔 — 시험 7b 가 잡아야 함(구현 리뷰 P3-1)", RECOVERY,
     "\thalfRiskBreakEvenOnly := saved.ActiveRung",
     "\thalfRiskBreakEvenOnly := false && saved.ActiveRung"),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests(copy: Path, log: list[str]) -> tuple[bool, list[str], list[str]]:
    proc = subprocess.run(["go", "test", *TAGS, "-count=1", "-timeout", "30m", "-run", RUN, *PACKAGES],
                          cwd=copy, capture_output=True, text=True)
    out = proc.stdout + proc.stderr
    failed = sorted(set(re.findall(r"--- FAIL: (Test\w+)", out)))
    lines = [l.strip() for l in out.splitlines() if re.search(r"_test\.go:\d+:", l)][:8]
    build = [l for l in out.splitlines() if l.startswith("#") or "build failed" in l or "[setup failed]" in l]
    summary = [l for l in out.splitlines() if re.match(r"^(ok|FAIL|---)\s", l) and not l.startswith("--- PASS")]
    log.extend(summary + build)
    return proc.returncode == 0, failed, lines + build


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    targets = {EXITLOOP, COSTS, RECOVERY}
    before = {t: sha(ROOT / t) for t in targets}
    head = subprocess.run(["git", "rev-parse", REV], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    copy = SCRATCH / f"a223-mut-{__import__('os').getpid()}"
    if copy.exists():
        shutil.rmtree(copy)
    copy.mkdir(parents=True)
    archive = subprocess.run(["git", "archive", REV, "go.mod", "go.sum", "internal", "cmd"], cwd=ROOT, capture_output=True, check=True)
    subprocess.run(["tar", "-x", "-C", str(copy)], input=archive.stdout, check=True)
    pristine = {t: (copy / t).read_bytes() for t in targets}
    pristine_sha = {t: hashlib.sha256(b).hexdigest() for t, b in pristine.items()}
    log = [f"HEAD {head}", f"worktree sha before {before}", f"copy {copy.name}"]

    ok, failed, lines = run_tests(copy, log)
    log.append(f"control ok={ok} failed={failed}")
    if not ok:
        (OUT / f"{STEM}.log").write_text("\n".join(log + lines) + "\n", encoding="utf-8")
        raise SystemExit("control is not GREEN — stop")

    ledger = []
    for mid, desc, target, old, new in MUTANTS:
        if ONLY is not None and mid not in ONLY:
            continue
        for t in targets:
            (copy / t).write_bytes(pristine[t])
            assert sha(copy / t) == pristine_sha[t], f"{t} not restored"
        src = pristine[target].decode()
        if src.count(old) != 1:
            raise SystemExit(f"{mid}: anchor matches {src.count(old)} times in {target}")
        (copy / target).write_text(src.replace(old, new), encoding="utf-8")
        ok, failed, lines = run_tests(copy, log)
        verdict = "SURVIVED" if ok else ("CAUGHT" if failed else "BUILD_FAILED")
        ledger.append({"id": mid, "mutation": desc, "file": target, "verdict": verdict, "failed_tests": failed, "evidence": lines})
        log.append(f"{mid} {verdict} failed={failed}")
    for t in targets:
        (copy / t).write_bytes(pristine[t])
    after = {t: sha(ROOT / t) for t in targets}
    log.append(f"worktree sha after {after}")
    if after != before:
        raise SystemExit("the real worktree changed during the run")
    (OUT / f"{STEM}.json").write_text(json.dumps({"head": head, "run": RUN, "packages": PACKAGES, "tags": TAGS, "mutants": ledger},
                                                ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (OUT / f"{STEM}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    shutil.rmtree(copy)
    for m in ledger:
        print(m["id"], m["verdict"], ",".join(m["failed_tests"]))


if __name__ == "__main__":
    main()
