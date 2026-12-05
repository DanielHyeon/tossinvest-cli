#!/usr/bin/env python3
"""a226 4.1 — 변이 원장 M1~M7 · M5′ · M9(design 「변이」)(a225 harness/mutation_ledger.py 를 옮겨 대상 · 변이만 바꾸고, 변이 하나가 여러 파일을
고칠 수 있게(M9 · M5′) 편집 목록으로, 빌드 태그를 인자로 받게 함).

사본 하나(git archive <rev> 의 go.mod go.sum internal cmd)를 만들고(디렉터리 이름에 pid), 변이마다 대상 파일을 원본 바이트로 되돌린 뒤(sha 확인)
치환(정확히 1 회 일치 단언)을 적용해 선택 시험을 돌림. 무변이 대조군이 GREEN 이 아니면 멈춤(한 번에 한 판).
실제 worktree 의 대상 파일 sha 와 HEAD 는 시작 · 끝에 같아야 함(사본만 변이). GOFLAGS 없음(소스를 읽는 구조 시험이 있음).
FLM 이 찾은 새 분기: 0 — 편집은 분기를 더하지 않음(post AST branches externalBuyLog 2 · givebackFailed 2 = pre 와 같음), 그래서 N 변이 없음.
Manager 추가(a225OpsQueries 수리): P1 · P2 — 사본에 a225 archive 의 ops-queries.sql 도 넣고(시험이 ../../../openspec 를 읽음), 선택 시험은 7 번째 인자로 바꿈.
사용: python3 -I mutation_ledger.py <worktree> <scratch-dir> <rev> <tags(빈 값 = 무태그)> <출력 이름> [<id,id…> [<-run 정규식>]]
"""
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
REV = sys.argv[3]
TAGS = sys.argv[4]
STEM = sys.argv[5]
ONLY = set(sys.argv[6].split(",")) if len(sys.argv) > 6 else None
RUN_ARG = sys.argv[7] if len(sys.argv) > 7 else None
OUT = ROOT / "openspec/changes/a226-a197-stage-survives-a-panicking-log-sink/analysis/mutation"
A197 = "internal/app/engine/a197_external_opposite_buy.go"
A218 = "internal/app/engine/a218_giveback.go"
HELP = "internal/app/engine/a226_log_write_recover.go"
OPS = "internal/app/engine/a225_evidence_probe_test.go"
OPS_SQL = "openspec/changes/archive/2026-12-05-a225-a-stop-does-not-oversell-working-sells/analysis/ops-queries.sql"
TARGETS = [A197, A218, HELP, OPS]

# 선택 시험: a226 전부 + 같은 함수를 지나는 a197 · a218 · a129(주기 끝 줄).
RUN = RUN_ARG or "^(TestA226|TestA197|TestA218|TestA129)"
PACKAGES = ["./internal/app/engine/"]

REC = "\t// 회수는 쓰기에만 — 판독기 · 취소의 패닉은 종전대로 단계 처리기가 받고 그 처리기 줄이 남음.\n\tdefer func() { _ = recover() }()\n"
WARN = ("\tif warn {\n\t\to.opts.ExitOrderLog.Warn(obs.EventExitLiquidationDelayed, args...)\n\t\treturn\n\t}\n")
HANDLER = "\t\t\to.externalBuyLog(item, true, \"the external-buy stage panicked and was contained; nothing more is attempted this cycle\")\n"
B1W = "\t\to.givebackWarn(\"class\", class,\n"
B2W = "\t\to.givebackWarn(\"class\", class, \"repeats\", o.givebackFailRepeats,\n"
B2 = ("\t\to.givebackWarn(\"class\", class, \"repeats\", o.givebackFailRepeats,\n"
      "\t\t\tobs.FieldDetail, \"the same give-back record failure continues; counted since the previous line\")\n"
      "\t\to.givebackFailRepeats, o.givebackFailLoggedAt = 0, now // 쓰기가 회수돼도 돎 — 다음 반복 줄은 정상 쓰기 뒤와 같은 간격(a226 D2)\n")
RAW = "\t\to.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, "
TOP = "func (o *ExitObserver) givebackFailed(class string) {\n"

# (id, 설명, [(파일, 원문, 치환)…])
MUTANTS = [
    ("M1", "externalBuyLog 의 회수 삭제", [(A197, REC, "\t// 회수는 쓰기에만 — 판독기 · 취소의 패닉은 종전대로 단계 처리기가 받고 그 처리기 줄이 남음.\n")]),
    ("M2", "externalBuyLog 의 회수를 Warn 갈래에만(Event 갈래 무보호)", [
        (A197, REC + "\targs := []any{", "\targs := []any{"),
        (A197, WARN, "\tif warn {\n\t\tfunc() {\n\t\t\tdefer func() { _ = recover() }()\n"
                     "\t\t\to.opts.ExitOrderLog.Warn(obs.EventExitLiquidationDelayed, args...)\n\t\t}()\n\t\treturn\n\t}\n")]),
    ("M9", "처리기 줄(L114)만 따로 감싸고 externalBuyLog 는 무보호", [
        (A197, REC + "\targs := []any{", "\targs := []any{"),
        (A197, HANDLER, "\t\t\tfunc() {\n\t\t\t\tdefer func() { _ = recover() }()\n\t" + HANDLER + "\t\t\t}()\n")]),
    ("M3", "givebackFailed B1 쓰기 회수 삭제", [(A218, B1W, RAW + "\"class\", class,\n")]),
    ("M4", "givebackFailed B2 쓰기 회수 삭제", [(A218, B2W, RAW + "\"class\", class, \"repeats\", o.givebackFailRepeats,\n")]),
    ("M5", "회수된 B2 쓰기 뒤 반복 집계 초기화 생략(초기화를 회수 클로저 안 · 쓰기 뒤로)", [
        (A218, B2, "\t\tfunc() {\n\t\t\tdefer func() { _ = recover() }()\n"
                   "\t\t\to.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, \"class\", class, \"repeats\", o.givebackFailRepeats,\n"
                   "\t\t\t\tobs.FieldDetail, \"the same give-back record failure continues; counted since the previous line\")\n"
                   "\t\t\to.givebackFailRepeats, o.givebackFailLoggedAt = 0, now\n\t\t}()\n")]),
    ("M5p", "M5′ givebackFailed 를 함수 전체 defer 로 회수(쓰기 헬퍼 대신)", [
        (A218, TOP, TOP + "\tdefer func() { _ = recover() }()\n"),
        (A218, B1W, RAW + "\"class\", class,\n"),
        (A218, B2W, RAW + "\"class\", class, \"repeats\", o.givebackFailRepeats,\n")]),
    ("M6a", "회수 안에서 줄을 버림 — a197(줄을 쓰지 않음)", [
        (A197, "\tif warn {\n\t\to.opts.ExitOrderLog.Warn(", "\tif true {\n\t\t_ = args\n\t\treturn\n\t}\n\tif warn {\n\t\to.opts.ExitOrderLog.Warn(")]),
    ("M6b", "회수 안에서 줄을 버림 — a218(givebackWarn 이 쓰지 않음)", [
        (HELP, "\to.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, args...)\n", "\t_ = args\n\t_ = obs.EventExitGivebackMarkFailed\n")]),
    ("M7", "회수를 handleExternalBuy 전체로 넓힘", [
        (A197, "\tctx = accountbudget.WithPriority(ctx, accountbudget.Critical)\n\n\tpositions, err := o.opts.Journal.Positions(",
         "\tctx = accountbudget.WithPriority(ctx, accountbudget.Critical)\n\tdefer func() { _ = recover() }()\n\n\tpositions, err := o.opts.Journal.Positions(")]),
    ("P1", "a225OpsQueries 의 archive 패턴 삭제(활성 경로만)", [
        (OPS, '\t\tfilepath.Join("..", "..", "..", "openspec", "changes", "archive", "*-"+rel),\n', "")]),
    ("P2", "a225OpsQueries 의 일치 개수 검사 삭제", [(OPS, "\tif len(found) != 1 {\n", "\tif false {\n")]),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests(copy: Path, log: list[str]) -> tuple[bool, list[str], list[str]]:
    cmd = ["go", "test", "-count=1", "-timeout", "45m"] + (["-tags", TAGS] if TAGS else []) + ["-run", RUN, *PACKAGES]
    proc = subprocess.run(cmd, cwd=copy, capture_output=True, text=True, env={**os.environ, "TMPDIR": str(SCRATCH)})
    out = proc.stdout + proc.stderr
    failed = sorted(set(re.findall(r"--- FAIL: (Test[\w/().,-]+)", out)))
    lines = [l.strip() for l in out.splitlines() if re.search(r"_test\.go:\d+:", l)][:8]
    build = [l for l in out.splitlines() if l.startswith("#") or "build failed" in l or "[setup failed]" in l]
    summary = [l for l in out.splitlines() if re.match(r"^(ok|FAIL|---)\s", l) and not l.startswith("--- PASS")]
    log.extend(summary + build)
    return proc.returncode == 0, failed, lines + build


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    git_head = lambda: subprocess.run(["git", "rev-parse", "HEAD"], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    head_before = git_head()
    before = {t: sha(ROOT / t) for t in TARGETS}
    rev = subprocess.run(["git", "rev-parse", REV], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    copy = SCRATCH / f"mutcopy-{os.getpid()}"
    if copy.exists():
        shutil.rmtree(copy)
    copy.mkdir(parents=True)
    archive = subprocess.run(["git", "archive", rev, "go.mod", "go.sum", "internal", "cmd", OPS_SQL], cwd=ROOT, capture_output=True, check=True)
    subprocess.run(["tar", "-x", "-C", str(copy)], input=archive.stdout, check=True)
    pristine = {t: (copy / t).read_bytes() for t in TARGETS}
    pristine_sha = {t: hashlib.sha256(b).hexdigest() for t, b in pristine.items()}
    if pristine_sha != before:
        raise SystemExit(f"the copy at {rev} differs from the worktree targets — commit first")
    log = [f"rev {rev}", f"tags {TAGS or '(none)'}", f"worktree HEAD before {head_before}", f"worktree sha before {before}", f"copy {copy.name}"]

    ok, failed, lines = run_tests(copy, log)
    log.append(f"control ok={ok} failed={failed}")
    if not ok:
        (OUT / f"{STEM}.log").write_text("\n".join(log + lines) + "\n", encoding="utf-8")
        raise SystemExit("control is not GREEN — stop")

    ledger = []
    for mid, desc, edits in MUTANTS:
        if ONLY is not None and mid not in ONLY:
            continue
        for t in TARGETS:
            (copy / t).write_bytes(pristine[t])
            assert sha(copy / t) == pristine_sha[t], f"{t} not restored"
        for target, old, new in edits:
            src = (copy / target).read_text(encoding="utf-8")
            if src.count(old) != 1:
                raise SystemExit(f"{mid}: anchor matches {src.count(old)} times in {target}")
            (copy / target).write_text(src.replace(old, new), encoding="utf-8")
        ok, failed, lines = run_tests(copy, log)
        verdict = "SURVIVED" if ok else ("CAUGHT" if failed else "BUILD_FAILED")
        ledger.append({"id": mid, "mutation": desc, "files": sorted({e[0] for e in edits}), "verdict": verdict,
                       "failed_tests": failed, "evidence": lines})
        log.append(f"{mid} {verdict} failed={failed}")
    for t in TARGETS:
        (copy / t).write_bytes(pristine[t])
    after = {t: sha(ROOT / t) for t in TARGETS}
    head_after = git_head()
    log.append(f"worktree HEAD after {head_after}")
    log.append(f"worktree sha after {after}")
    if after != before or head_after != head_before:
        raise SystemExit("the real worktree changed during the run")
    (OUT / f"{STEM}.json").write_text(json.dumps({"rev": rev, "tags": TAGS, "run": RUN, "packages": PACKAGES, "mutants": ledger},
                                                ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (OUT / f"{STEM}.log").write_text("\n".join(log).replace(str(SCRATCH), "<scratch>") + "\n", encoding="utf-8")
    shutil.rmtree(copy)
    for m in ledger:
        print(m["id"], m["verdict"], ",".join(m["failed_tests"]))


if __name__ == "__main__":
    main()
