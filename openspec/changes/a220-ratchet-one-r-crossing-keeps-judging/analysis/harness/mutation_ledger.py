#!/usr/bin/env python3
"""a220 4.1 — 변이 원장 M1~M12(design 「변이 원장」) + M13(4.3 구현 리뷰 X1).

사본 하나(git archive HEAD 의 go.mod go.sum internal cmd)를 만들고, 변이마다 대상 파일을 원본 바이트로 되돌린 뒤(sha 확인)
문자열 치환 하나(정확히 1 회 일치 단언)를 적용해 선택 시험을 돌림. 무변이 대조군이 GREEN 이 아니면 멈춤.
실제 worktree 의 대상 파일 sha 는 시작 · 끝에 같아야 함(사본만 변이).
사용: python3 -I mutation_ledger.py <worktree> <scratch-dir> [<rev> [<id,id…> [<출력 이름>]]]
  rev 기본 HEAD(사본을 만들 커밋), id 목록 기본 전부, 출력 이름 기본 ledger.
출력: <change>/analysis/mutation/<출력 이름>.json · .log(실행 원문 요약 — 실패 시험 이름과 그 실패 줄)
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
CHANGE = ROOT / "openspec/changes/a220-ratchet-one-r-crossing-keeps-judging"
OUT = CHANGE / "analysis/mutation"
RECOVERY = "internal/exitpolicy/recovery.go"
SNAPSHOT = "internal/journal/exit_snapshot.go"

# 선택 시험: a220 새 시험 전부 + 선택기 · 재판정 · a218 RATCHET 회귀(design 시험 13 의 핵심).
RUN = ("^(TestA220|TestRecovery|TestEqualStage|TestFirstRung|TestARecomputation|TestCrossedAxes|TestAnUnranked"
       "|TestRatchetLevelRanking|TestASupersededQuarantine|TestAQuarantineThisSelector|TestTheFirstRungActivation"
       "|TestAGenuinelyAmbiguous|TestExitSnapshotPersists|TestA218Ratchet|TestA219USRatchet)")
PACKAGES = ["./internal/exitpolicy/", "./internal/journal/", "./internal/app/engine/"]

# (id, 설명, 파일, 원문, 치환)
MUTANTS = [
    ("M1", "D1 하위 단계 비교 제거(같은 level 이면 0)", RECOVERY,
     "\tif a.RatchetLevel == LevelNone {\n\t\treturn 0, nil\n\t}", "\tif true {\n\t\treturn 0, nil\n\t}"),
    ("M2", "빈 NextTarget 순서 뒤집기", RECOVERY,
     "\tcase at == \"\":\n\t\t// 빈 다음 목표 = 마지막 라인 뒤라 값이 있는 목표보다 앞임.\n\t\treturn 1, nil\n\tcase bt == \"\":\n\t\treturn -1, nil",
     "\tcase at == \"\":\n\t\treturn -1, nil\n\tcase bt == \"\":\n\t\treturn 1, nil"),
    ("M3", "NextTarget 비교 방향 뒤집기", RECOVERY,
     "\treturn compareRecoveryDecimal(at, bt)\n}", "\treturn compareRecoveryDecimal(bt, at)\n}"),
    ("M4", "D2 의 HALF_RISK 조건을 모든 level 로 넓힘", RECOVERY,
     "recomputed.ActiveRung == NoRung && saved.RatchetLevel == LevelHalfRisk",
     "recomputed.ActiveRung == NoRung && true"),
    ("M5", "D2 조건 제거(원래 B8)", RECOVERY,
     "(saved.NextProtection != recomputed.NextProtection && !halfRiskBreakEvenOnly)",
     "(saved.NextProtection != recomputed.NextProtection && (true || !halfRiskBreakEvenOnly))"),
    ("M6", "HALF_RISK → BREAKEVEN", RECOVERY,
     "saved.RatchetLevel == LevelHalfRisk\n", "saved.RatchetLevel == LevelBreakeven\n"),
    ("M7", "개정 상수 2 로 되돌림", RECOVERY,
     "const RecoverySelectorRevision int64 = 3", "const RecoverySelectorRevision int64 = 2"),
    ("M8", "하위 단계를 rung 활성 쌍에도 적용", RECOVERY,
     "\t\tdefault:\n\t\t\treturn 0, nil\n\t\t}\n\t}\n\trank :=",
     "\t\tdefault:\n\t\t\treturn compareRecoveryDecimal(strings.TrimSpace(a.NextTarget), strings.TrimSpace(b.NextTarget))\n\t\t}\n\t}\n\trank :="),
    ("M9", "D4: 저장 line derivation 검증 무력화(exit_snapshot.go validate)", SNAPSHOT,
     "\tif err := exitpolicy.ValidateRecoveryDerivation(s.Line, s.RecoveryPolicy); err != nil {",
     "\tif err := exitpolicy.ValidateRecoveryDerivation(s.Line, s.RecoveryPolicy); false && err != nil {"),
    ("M10", "D1 의 NONE 제외 제거(래더에도 하위 단계)", RECOVERY,
     "\tif a.RatchetLevel == LevelNone {\n\t\treturn 0, nil\n\t}", "\tif false {\n\t\treturn 0, nil\n\t}"),
    ("M11", "D1 비교 오류 갈래 제거(도달 불가 — 동등 예상)", RECOVERY,
     "\treturn compareRecoveryDecimal(at, bt)\n}", "\tcmp, _ := compareRecoveryDecimal(at, bt)\n\treturn cmp, nil\n}"),
    ("M12", "D2 의 양쪽 rung 미활성 조건 제거", RECOVERY,
     "saved.ActiveRung == NoRung && recomputed.ActiveRung == NoRung && saved.RatchetLevel == LevelHalfRisk",
     "saved.RatchetLevel == LevelHalfRisk"),
    ("M13", "X1: 다음 목표 비교를 문자열 비교로(자릿수 경계에서 순서 뒤집힘)", RECOVERY,
     "\treturn compareRecoveryDecimal(at, bt)\n}", "\treturn strings.Compare(at, bt), nil\n}"),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests(copy: Path, log: list[str]) -> tuple[bool, list[str], list[str]]:
    proc = subprocess.run(["go", "test", "-count=1", "-timeout", "30m", "-run", RUN, *PACKAGES],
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
    targets = {RECOVERY, SNAPSHOT}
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
    (OUT / f"{STEM}.json").write_text(json.dumps({"head": head, "run": RUN, "packages": PACKAGES, "mutants": ledger},
                                                ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (OUT / f"{STEM}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    shutil.rmtree(copy)
    for m in ledger:
        print(m["id"], m["verdict"], ",".join(m["failed_tests"]))


if __name__ == "__main__":
    main()
