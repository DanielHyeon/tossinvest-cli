#!/usr/bin/env python3
"""a221 4.1 — 변이 원장 M1~M12(design 「변이 원장」, M9 포함) + M13~M18(FLM · 3.2 구현에서 찾은 갈래)
+ R1 · R7 · R10(4.3 구현 적대 리뷰 변이, 3판).
a220 harness/mutation_ledger.py 를 옮겨 대상 · 변이 · 선택 시험만 바꿈(태그 tossos_testseams 로 빌드 — a221 태그 시험 포함).

사본 하나(git archive <rev> 의 go.mod go.sum internal cmd)를 만들고, 변이마다 대상 파일을 원본 바이트로 되돌린 뒤(sha 확인)
문자열 치환 하나(정확히 1 회 일치 단언)를 적용해 선택 시험을 돌림. 무변이 대조군이 GREEN 이 아니면 멈춤.
실제 worktree 의 대상 파일 sha 는 시작 · 끝에 같아야 함(사본만 변이).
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
CHANGE = ROOT / "openspec/changes/a221-stop-fires-in-the-first-cycle-below-the-line"
OUT = CHANGE / "analysis/mutation"
LOOP = "internal/app/engine/exitloop.go"
AFTER = "internal/app/engine/exit_after_clear.go"
CLEARS = "internal/journal/exit_proposal_clears.go"

# 선택 시험: a221 시험 전부 + 계약 넷 + 같은 갈래를 고정한 a090(미관측 · census) · a094(치우기 · 해제) · a084(격리 재판정) ·
# a198(치우기 취소 기록) · journal a094 해제 판정.
RUN = ("^(TestA221|TestABreachDisplacesAnOutstandingTakeProfit|TestA220OneRCrossingKeepsJudging|TestA218OffJudgementsMatchTheHeadGolden"
       "|TestA163|TestA090|TestA094|TestA084|TestA198)")
PACKAGES = ["./internal/app/engine/", "./internal/journal/"]

CALL = "res.closedOnReread = res.cleared && !o.judgingAfterClear && o.closedOnReread(ctx, m, withPending, live, cancelledSells)"
# (id, 설명, 파일, 원문, 치환)
MUTANTS = [
    ("M1", "재확인 삭제(취소 주기는 HEAD 대로 보류만)", LOOP, CALL, "res.closedOnReread = false"),
    ("M2", "후보 A: 재확인이 참이면 첫 판정을 치움으로 보고 첫 판 수량으로 무장", LOOP,
     "\t\tres.cleared, res.awaitingClose = false, true\n\t}\n\tif !res.cleared {",
     "\t\tres.cleared, res.awaitingClose = res.closedOnReread, !res.closedOnReread\n\t}\n\tif !res.cleared {"),
    ("M3", "「그 밖의 원인 없음」(res.cleared) 조건 삭제", LOOP, CALL,
     "res.closedOnReread = !o.judgingAfterClear && o.closedOnReread(ctx, m, withPending, live, cancelledSells)"),
    ("M4", "재판정 판의 재확인 억제 삭제", LOOP, CALL,
     "res.closedOnReread = res.cleared && o.closedOnReread(ctx, m, withPending, live, cancelledSells)"),
    ("M5", "첫 판 보류 기록 생략(표시하고 바로 반환 — 후보 B 모양)", LOOP,
     "\t\t\t\tafterClear = cleared.closedOnReread\n",
     "\t\t\t\tafterClear = cleared.closedOnReread\n\t\t\t\tif afterClear {\n\t\t\t\t\to.markAfterClear(m.position.ID)\n\t\t\t\t\treturn nil\n\t\t\t\t}\n"),
    ("M6", "다시 읽기를 workingSet 전체 재호출로(같은 cycle)", AFTER,
     "\t\tfresh, ok := o.rereadAfterClear(ctx, first)\n",
     "\t\tfresh, ok := managed{}, false\n\t\tif all, err := o.workingSet(ctx, cycle); err == nil {\n\t\t\tfor _, c := range all {\n\t\t\t\tif c.position.ID == first.position.ID {\n\t\t\t\t\tfresh, ok = c, true\n\t\t\t\t}\n\t\t\t}\n\t\t}\n"),
    ("M7", "재확인의 UnsettledOnSymbol 판정 삭제", AFTER,
     "\tif err != nil || len(unsettled) > 0 {\n\t\treturn false\n\t}\n\tif !withPending",
     "\tif false && (err != nil || len(unsettled) > 0) {\n\t\treturn false\n\t}\n\tif !withPending"),
    ("M8", "재확인의 허용식 판정 삭제(목록에서 빠짐만으로 참)", AFTER,
     "return err == nil && facts.Verdict.ClearsTheProposal()", "return err == nil && (true || facts.Verdict.ClearsTheProposal())"),
    ("M9", "재판정을 settleUnobserved 뒤로(치환 둘: 호출 삭제 + settleUnobserved 뒤에 넣음)", LOOP,
     # 첫 원문은 호출 줄만 — origin/main 병합(1924faaf4)으로 a222 prune 줄이 호출과 a163 주석 사이에 들어와 옛 원문이 0회가 됨.
     ["\to.judgeAfterClear(ctx, states, quotes, observation, &cycle)\n",
      "\to.settleUnobserved(ctx, &cycle)\n\treturn cycle\n}"],
     ["",
      "\to.settleUnobserved(ctx, &cycle)\n\to.judgeAfterClear(ctx, states, quotes, observation, &cycle)\n\treturn cycle\n}"]),
    ("M10", "D2c 조건 삭제(발의 · 수량이 같아도 재판정)", AFTER,
     "\t\tif !ok || !rereadMoved(first, fresh) {", "\t\tif !ok {"),
    ("M11", "재판정 판의 noteClearFailure 생략 삭제(D2d)", LOOP,
     "\t\t\t\tif !o.judgingAfterClear {\n\t\t\t\t\to.noteClearFailure(ctx, m, cleared)",
     "\t\t\t\tif true {\n\t\t\t\t\to.noteClearFailure(ctx, m, cleared)"),
    ("M12", "D3-i 무산 갈래 삭제(손상 상태에서도 재판정)", AFTER,
     "\tif !found || result.Corruption != nil {", "\tif !found {"),
    ("M13", "다시 읽기의 세대(InstanceSeq) 비교 삭제", AFTER,
     "\tif !found || p.InstanceSeq != first.position.InstanceSeq ||", "\tif !found ||"),
    ("M14", "재확인의 「취소한 매도가 아직 목록에 있음」 판정 삭제", AFTER,
     "\t\tif cancelled[order.OrderID] || !seen[order.OrderID] {", "\t\tif !seen[order.OrderID] {"),
    ("M15", "재확인의 「첫 읽기에 없던 주문」 판정 삭제", AFTER,
     "\t\tif cancelled[order.OrderID] || !seen[order.OrderID] {", "\t\tif cancelled[order.OrderID] {"),
    ("M16", "다시 읽기의 활성 격리 무산 삭제", AFTER,
     "err != nil || active {\n\t\treturn managed{}, false", "err != nil || (false && active) {\n\t\treturn managed{}, false"),
    ("M17", "허용식에서 ORDERS_CLOSED 삭제(journal 공유 판정)", CLEARS,
     "return v.releasesUnaccepted() || v == ExitIntentOrdersClosed", "return v.releasesUnaccepted()"),
    ("M18", "재판정 오류를 cycle.Err 로 올리지 않음", AFTER,
     "\t\tif err != nil && cycle.Err == nil {\n\t\t\tcycle.Err = err\n\t\t}", "\t\t_ = err"),
    ("R1", "리뷰 R1: 다시 읽기의 전략 보호 불일치 무산을 오류만으로 줄임", AFTER,
     "if err != nil || (!protection.Legacy && !strategyProtectionMatchesExit(protection, p, state)) {", "if err != nil {"),
    ("R7", "리뷰 R7: 다시 읽기의 admittedFloorOverlay 생략", AFTER,
     "\tstate, floorExpectedState := admittedFloorOverlay(p, state, protection)\n\treturn managed{",
     "\tvar floorExpectedState *journal.ExitState\n\t_ = protection\n\treturn managed{"),
    ("R10", "리뷰 R10: 다시 읽기의 ExitEligible 검사 삭제", AFTER,
     "isZeroQuantity(p.Quantity) || !p.ExitEligible() {", "isZeroQuantity(p.Quantity) {"),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests(copy: Path, log: list[str]) -> tuple[bool, list[str], list[str]]:
    proc = subprocess.run(["go", "test", "-count=1", "-timeout", "40m", "-tags", "tossos_testseams", "-run", RUN, *PACKAGES],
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
    targets = {LOOP, AFTER, CLEARS}
    before = {t: sha(ROOT / t) for t in targets}
    head = subprocess.run(["git", "rev-parse", REV], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    copy = SCRATCH / f"mutcopy-{__import__('os').getpid()}"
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
        pairs = list(zip(old, new)) if isinstance(old, list) else [(old, new)]
        for o_, n_ in pairs:
            if src.count(o_) != 1:
                raise SystemExit(f"{mid}: anchor matches {src.count(o_)} times in {target}")
            src = src.replace(o_, n_)
        (copy / target).write_text(src, encoding="utf-8")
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
    (OUT / f"{STEM}.json").write_text(json.dumps({"head": head, "run": RUN, "packages": PACKAGES, "mutants": ledger},
                                                ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (OUT / f"{STEM}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    shutil.rmtree(copy)
    for m in ledger:
        print(m["id"], m["verdict"], ",".join(m["failed_tests"]))


if __name__ == "__main__":
    main()
