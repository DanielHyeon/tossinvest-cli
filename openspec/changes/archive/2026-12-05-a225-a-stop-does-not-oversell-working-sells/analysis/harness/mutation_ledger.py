#!/usr/bin/env python3
"""a225 4.1 — 변이 원장 M1~M24(design 「변이 원장」, M9 는 아래 동등 사유) + 구현자가 찾은 분기 N1~N3(a222 harness/mutation_ledger.py 를 옮겨 대상 · 변이만 바꿈).

사본 하나(git archive <rev> 의 go.mod go.sum internal cmd)를 만들고, 변이마다 대상 파일을 원본 바이트로 되돌린 뒤(sha 확인)
문자열 치환 하나(정확히 1 회 일치 단언 — 자리를 옮기는 변이는 원문에서 덩어리를 잘라 만든 치환)를 적용해 선택 시험을 돌림.
무변이 대조군이 GREEN 이 아니면 멈춤(한 번에 하나, 사본에 pid). 실제 worktree 의 대상 파일 sha 는 시작 · 끝에 같아야 함(사본만 변이).
GOFLAGS 없음(소스를 읽는 구조 시험이 있음). openspec/ 는 사본에 없으므로 그것을 읽는 TestA225EvidenceOpsQueries 는 -skip.
M9(「판독 실패 시 직전 기억 유지」)은 실행하지 않음 — 동등 변이: 주기 끝 단계가 판독 전에 그 앞의 기억을 모두 지우고(M22 자리),
판독한 항목은 대기열에서 빠지며, 같은 포지션은 10 초 간격 안에 다시 읽히지 않는데 기억은 10 초 · 다음 주기까지만 유효함 — 판독이 실패하는
단계에 그 포지션의 유효한 직전 기억이 남아 있는 도달 가능한 상태가 없음(ledger.md 사유).
사용: python3 -I mutation_ledger.py <worktree> <scratch-dir> [<rev> [<id,id…> [<출력 이름>]]]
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
CHANGE = ROOT / "openspec/changes/a225-a-stop-does-not-oversell-working-sells"
OUT = CHANGE / "analysis/mutation"
CAP = "internal/app/engine/a225_sellable_cap.go"
LOOP = "internal/app/engine/exitloop.go"
LOG = "internal/app/engine/exit_order_log.go"
WIRE = "internal/app/engine/exitwiring.go"

# 선택 시험: a225 전부 + 자리 · 배선 핀(a087 submit 순서 · a092 기록 전용 retrier) + 같은 자리를 지나는 a197 · a129 · a091 · a221(병합 f46b7d90a 뒤 같은 주기 재판정).
RUN = "^(TestA225|TestA087SubmitUsesOneChoice|TestA092ExitObserverGetsRecordOnly|TestA197|TestA129|TestA091|TestA221)"
SKIP = "^TestA225EvidenceOpsQueries$"
PACKAGES = ["./internal/app/engine/"]


def move_cap_after_guardian(src: str):
    """M16: 상한 줄(주석 포함)을 IssueReduction 오류 갈래 뒤로 옮김."""
    cap = ("\t// a225 D3 · D5 · D6: 매도가능 상한 자리 — 확정 하한 뒤 · 주문 줄 · Guardian 앞 한 곳(메모리만 읽음, 브로커 조회 0). 기억 · 대기열 소비도 여기서.\n"
           "\tsubmitQuantity, capped = o.capAtSellable(m, proposal, submitQuantity, capped, floorApplies)\n")
    start = src.index(cap)
    end = src.index("\t// Attach before submitting.", start)
    old = src[start:end]
    return old, old[len(cap):] + cap


def move_stage_after_logger_return(src: str):
    """M17: a225 단계 호출을 전용 로거 조기 반환 뒤로 옮김."""
    call = ("\t// a225 D2: 확정 거절된 보호 손절의 매도가능 판독 — a197 바로 뒤, 전용 로거 유무와 무관하게(아래 조기 반환 앞).\n"
            "\to.runSellableStage(ctx, a197Reads)\n")
    start = src.index(call)
    ret = "\tif o.opts.ExitOrderLog == nil {\n\t\treturn\n\t}\n"
    end = src.index(ret, start) + len(ret)
    old = src[start:end]
    return old, old[len(call):] + "\to.runSellableStage(ctx, a197Reads)\n"


OPENS = "\treturn isProtective(p) && out.State == journal.StateFailedConfirmed && out.Reason == journal.ReasonDispatchRejected\n"
GUARD = "\tif floorApplies || !isProtective(proposal) || mem.item.instanceSeq != m.position.InstanceSeq {\n"

# (id, 설명, 파일, 원문, 치환)
MUTANTS = [
    ("M1", "확정 거절 검사 삭제", CAP, OPENS,
     "\treturn isProtective(p) && out.Reason == journal.ReasonDispatchRejected\n"),
    ("M2", "사유 일치 → 불일치(인증 · 반대 미체결 사유에 열림)", CAP, OPENS,
     "\treturn isProtective(p) && out.State == journal.StateFailedConfirmed && out.Reason != journal.ReasonDispatchRejected\n"),
    ("M3a", "열 조건의 isProtective 제거(익절 거절에 열림)", CAP, OPENS,
     "\treturn out.State == journal.StateFailedConfirmed && out.Reason == journal.ReasonDispatchRejected\n"),
    ("M3b", "상한의 isProtective 제거(익절에 상한)", CAP, GUARD,
     "\tif floorApplies || mem.item.instanceSeq != m.position.InstanceSeq {\n"),
    ("M4", "min 삭제 — 매도가능 ≥ 판정 수량이어도 판독값 그대로(cmp 를 남겨 빌드 유지: -1/0/1 이라 `> 1` 은 늘 거짓)", CAP,
     "\tif err != nil || cmp >= 0 {\n", "\tif err != nil || cmp > 1 {\n"),
    ("M5", "1 ≤ 하한 삭제(0 을 기억 — 0 주 억제)", CAP,
     "\tif !(whole >= 1) || math.IsInf(whole, 1) {\n", "\tif !(whole >= 0) || math.IsInf(whole, 1) {\n"),
    ("M6", "floor 삭제(소수 판독값을 그대로 — 문자열화에서 반올림)", CAP,
     "\twhole := math.Floor(q.Quantity)\n", "\twhole := q.Quantity\n"),
    ("M7", "10 초 낡음 검사 삭제", CAP,
     "\tif o.clk.Now().Sub(mem.requestedAt) > sellableValidFor {\n", "\tif false && o.clk.Now().Sub(mem.requestedAt) > sellableValidFor {\n"),
    ("M8", "세대 검사 삭제", CAP, GUARD,
     "\tif floorApplies || !isProtective(proposal) {\n"),
    ("M10", "한 번 쓰기 삭제(submit 이 기억을 지우지 않음)", CAP,
     "\tdelete(o.sellableMemo, id)\n\tif !ok {\n", "\tif !ok {\n"),
    ("M11", "판독 전 원장 재확인 삭제", CAP,
     "\tif !externalBuyItemCurrent(item, positions) {\n", "\tif false && !externalBuyItemCurrent(item, positions) {\n"),
    ("M12", "주기당 한 포지션 → 대기열 전부 판독", CAP,
     "\to.sellableMemo[item.positionID] = sellableMemory{item: item, quantity: strconv.FormatFloat(whole, 'f', 0, 64), requestedAt: requested}\n}\n",
     "\to.sellableMemo[item.positionID] = sellableMemory{item: item, quantity: strconv.FormatFloat(whole, 'f', 0, 64), requestedAt: requested}\n"
     "\tfor len(o.sellableQueue) > 0 {\n\t\tnext := o.sellableQueue[0]\n\t\to.dropSellableQueued(next.positionID)\n\t\t_, _ = o.readSellable(ctx, next.symbol)\n\t}\n}\n"),
    ("M13", "재판독 간격(10 초) 삭제", CAP,
     "\t\tif read && now.Sub(last) < sellableRereadGap {\n", "\t\tif false && read && now.Sub(last) < sellableRereadGap {\n"),
    ("M14", "a197 판독 주기 건너뛰기 삭제", CAP,
     "\tif a197Read || len(o.sellableQueue) == 0 || ctx.Err() != nil {\n", "\tif len(o.sellableQueue) == 0 || ctx.Err() != nil {\n"),
    ("M15", "판독을 submit 거절 갈래 안으로(판정 경로 브로커 호출)", LOOP,
     "\t\t\to.noteSellableRefusal(m)\n", "\t\t\to.noteSellableRefusal(m)\n\t\t\to.runSellableStage(ctx, false)\n"),
    ("M16", "상한을 IssueReduction 뒤로", LOOP, move_cap_after_guardian, None),
    ("M17", "단계를 로거 조기 반환 뒤로", LOG, move_stage_after_logger_return, None),
    ("M18", "공유 retrier 사용(exit 기록 전용 사본 대신)", WIRE,
     "\topts.Retrier = exitRetrier\n", "\topts.Retrier = c.Retrier\n"),
    ("M19a", "판독 시한 삭제", CAP,
     "\tctx, cancel := context.WithTimeout(accountbudget.WithPriority(ctx, accountbudget.Critical), sellableReadTimeout)\n",
     "\tctx, cancel := context.WithCancel(accountbudget.WithPriority(ctx, accountbudget.Critical))\n"),
    ("M19b", "판독 시한 확대(1.5 s → 8 s)", CAP,
     "\tsellableReadTimeout = 1500 * time.Millisecond\n", "\tsellableReadTimeout = 8 * time.Second\n"),
    ("M20a", "신선도 기준을 판독 완료 시각으로", CAP,
     "requestedAt: requested}\n", "requestedAt: o.clk.Now()}\n"),
    ("M20b", "신선도 기준을 FetchedAt 으로", CAP,
     "requestedAt: requested}\n", "requestedAt: q.FetchedAt}\n"),
    ("M21", "단계 recover 삭제", CAP,
     "\t\tif r := recover(); r != nil {\n", "\t\tif r := any(nil); r != nil {\n"),
    ("M22", "다음 주기 검사 삭제(단계 앞 기억 정리 삭제)", CAP,
     "\tfor id, mem := range o.sellableMemo {\n\t\tdelete(o.sellableMemo, id)\n",
     "\tfor id, mem := range map[string]sellableMemory{} {\n\t\tdelete(o.sellableMemo, id)\n"),
    ("M23", "확정 하한 적용 제출에도 a225 상한 사용", CAP, GUARD,
     "\tif !isProtective(proposal) || mem.item.instanceSeq != m.position.InstanceSeq {\n"),
    ("M24", "submit 재도달 시 대기열 지움 삭제", CAP,
     "\to.dropSellableQueued(id)\n\tmem, ok := o.sellableMemo[id]\n", "\tmem, ok := o.sellableMemo[id]\n"),
    ("N1", "상한 제출의 capped 표시 삭제(a129 줄 · 확정 로그)", CAP,
     "\treturn mem.quantity, true\n", "\treturn mem.quantity, capped\n"),
    ("N2", "가장 오래 안 읽은 것 먼저 → 대기열 첫 항목", CAP,
     "\t\tif !found || last.Before(o.sellableReadAt[best.positionID]) {\n", "\t\tif !found {\n"),
    ("R1", "리뷰 r1 P1-1 — a225 줄을 대기열 대신 동기로 씀(submit 안 · Place 앞)", CAP,
     "\to.sellableLines = append(o.sellableLines, sellableLine{stage: stage, item: item, detail: detail, extra: extra})\n",
     "\to.writeSellableLine(sellableLine{stage: stage, item: item, detail: detail, extra: extra})\n"),
    ("R2", "리뷰 r1 P2-1 — 줄 쓰기의 recover 삭제", CAP,
     "\tdefer func() { _ = recover() }()\n\targs := append(", "\targs := append("),
    ("G1", "gstack P3-A — 판독 성공 시 expired 래치 해제 삭제", CAP,
     "\to.sellableUnlatch(sellableStageExpired, item.positionID)\n\to.sellableMemo[item.positionID] = sellableMemory{",
     "\to.sellableMemo[item.positionID] = sellableMemory{"),
    ("N3", "applyFloor 의 「하한 ≥ 수량」 갈래가 applies=false 를 돌려줌", LOOP,
     "\tif cmp >= 0 {\n\t\treturn quantity, false, true, nil\n", "\tif cmp >= 0 {\n\t\treturn quantity, false, false, nil\n"),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests(copy: Path, log: list[str]) -> tuple[bool, list[str], list[str]]:
    proc = subprocess.run(["go", "test", "-count=1", "-timeout", "45m", "-run", RUN, "-skip", SKIP, *PACKAGES],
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
    targets = {CAP, LOOP, LOG, WIRE}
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
        if callable(old):
            old, new = old(src)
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
    (OUT / f"{STEM}.json").write_text(json.dumps({"head": head, "run": RUN, "skip": SKIP, "packages": PACKAGES, "mutants": ledger},
                                                ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (OUT / f"{STEM}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    shutil.rmtree(copy)
    for m in ledger:
        print(m["id"], m["verdict"], ",".join(m["failed_tests"]))


if __name__ == "__main__":
    main()
