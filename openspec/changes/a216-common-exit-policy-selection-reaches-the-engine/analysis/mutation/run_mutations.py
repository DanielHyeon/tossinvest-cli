#!/usr/bin/env python3
"""a216 4.1 — 변이 원장 하네스.

워크트리가 아니라 pid 가 붙은 사본(git archive <rev>)에서 돈다. 순서:
  1) 사본 생성 · 시작 rev 기록  2) 무변이 대조군: 모든 대상 시험 GREEN 이어야 함(아니면 멈춤)
  3) 변이마다: 원문 조각이 정확히 1 번 있는지(닿음) → 바꿈 → 대상 시험 → 원복 · sha256 대조
결과는 표준 출력의 Markdown 표와 같은 디렉터리의 ledger.md.
사용: python3 -I run_mutations.py <worktree> <rev>
"""
from __future__ import annotations

import hashlib
import os
import shutil
import subprocess
import sys
import tarfile
import io
from pathlib import Path

WT = Path(sys.argv[1]).resolve()
REV = sys.argv[2]
HERE = Path(__file__).resolve().parent
COPY = Path.home() / "tossos-work" / f".a216-mut-{os.getpid()}"
ENV = dict(os.environ, GOFLAGS="-trimpath", GOCACHE=str(COPY.parent / f".a216-mut-gocache-{os.getpid()}"))

OPT = "./internal/optimization"
CON = "./internal/console"
ENG = "./internal/app/engine"
RPC = "./internal/positionpolicyrpc"

# (id, 설계 출처, 파일, 원문, 변이, [(패키지, -run 정규식)], 기대)
MUTATIONS = [
    ("M1", "§4 훅 호출 삭제", "internal/optimization/a216_before_commit.go",
     "if err := beforeCommit(cloneSnapshot(next)); err != nil {",
     "if err := error(nil); err != nil {",
     [(OPT, "^TestA216HookRunsOnceWithTheResultSnapshot$"), (CON, "^TestA216ApplySavesTheConfigExactlyOnce$")], "CAUGHT"),
    ("M2", "§4 훅을 Replayed 갈래 앞으로", "internal/optimization/store.go",
     "\tif resultVersion.Valid {\n",
     "\tif req.BeforeCommit != nil {\n\t\t_ = req.BeforeCommit(current)\n\t}\n\treq.BeforeCommit = nil\n\tif resultVersion.Valid {\n",
     [(OPT, "^TestA216RefusedAndReplayedAppliesNeverReachTheHook$"), (CON, "^TestA216RefusedAndReplayedAppliesNeverSave$")], "CAUGHT"),
    ("M3", "§4 훅 오류 무시(commit 강행)", "internal/optimization/a216_before_commit.go",
     "\tif err := beforeCommit(cloneSnapshot(next)); err != nil {\n\t\treturn fmt.Errorf(\"%w: %w\", ErrExternalCommitFailed, err)\n\t}\n",
     "\t_ = beforeCommit(cloneSnapshot(next))\n",
     [(OPT, "^TestA216HookErrorRollsBackAsExternalCommitFailed$"), (CON, "^TestA216SaveFailureFailsTheApplyWith500$")], "CAUGHT"),
    ("M4", "§4 훅을 검사 앞으로", "internal/optimization/store.go",
     "\tdefer tx.Rollback()\n\trow := tx.QueryRowContext(ctx, `SELECT c.candidate_id",
     "\tdefer tx.Rollback()\n\tif req.BeforeCommit != nil {\n\t\t_ = req.BeforeCommit(Snapshot{})\n\t}\n\treq.BeforeCommit = nil\n\trow := tx.QueryRowContext(ctx, `SELECT c.candidate_id",
     [(OPT, "^TestA216RefusedAndReplayedAppliesNeverReachTheHook$"), (CON, "^TestA216RefusedAndReplayedAppliesNeverSave$")], "CAUGHT"),
    ("M4b", "§4b 훅을 검사 뒤 · CAS UPDATE(첫 쓰기) 앞으로", "internal/optimization/store.go",
     "\tnext.SettingsDigest = digestSnapshot(next)\n",
     "\tnext.SettingsDigest = digestSnapshot(next)\n\tif req.BeforeCommit != nil {\n\t\tif err := req.BeforeCommit(cloneSnapshot(next)); err != nil {\n\t\t\treturn ApplyResult{}, err\n\t\t}\n\t}\n\treq.BeforeCommit = nil\n",
     [(OPT, "^TestA216HookRunsInsideTheWriteLock$")], "CAUGHT"),
    ("M5a", "§4 trim 삭제(config 읽기)", "internal/console/a216_common_policy.go",
     "value := commonPolicyValue{ID: strings.TrimSpace(raw.CommonPolicy), Known: true}",
     "value := commonPolicyValue{ID: raw.CommonPolicy, Known: true}",
     [(CON, "^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$")], "CAUGHT"),
    ("M5b", "§4 trim 삭제(훅 인자)", "internal/console/a216_common_policy.go",
     "return seam.Save(config.ExitPolicy{CommonPolicy: strings.TrimSpace(next.Desired[commonPolicyKey])})",
     "return seam.Save(config.ExitPolicy{CommonPolicy: next.Desired[commonPolicyKey]})",
     [(CON, "^TestA216(ApplySavesTheConfigExactlyOnce|RollbackSavesTheEmptyValue)$")], "SURVIVED-EXPECTED"),
    ("M6", "§4 선택 표시를 스냅숏 우선으로", "internal/console/a216_common_policy.go",
     "\tselected := selectedCommonPolicy(cfg)\n",
     "\tselected := desired.ID\n\tif selected == \"\" {\n\t\tselected = selectedCommonPolicy(cfg)\n\t}\n",
     [(CON, "^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$")], "CAUGHT"),
    ("M7", "§4 버튼 비활성을 config 기준으로", "internal/console/a216_common_policy.go",
     "disabled := desired.Known && policy.ID == desired.ID",
     "disabled := isSelected",
     [(CON, "^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$")], "CAUGHT"),
    ("M8", "§4 Known 무시", "internal/console/a216_common_policy.go",
     "if !runtime.CommonPolicyKnown {",
     "if false {",
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    ("M8b", "D5 Runtime 의 Known 미채움", "internal/app/engine/position_policy_command.go",
     "CommonPolicy: s.commonPolicy, CommonPolicyKnown: true,",
     "CommonPolicy: s.commonPolicy,",
     [(ENG, "^TestA216RuntimeReportsTheStartupCommonPolicyAsKnown$")], "CAUGHT"),
    ("M9", "§4 floor-only 표시를 고정값으로", "internal/console/a216_common_policy.go",
     "if reason := adoption.FloorOnlyIgnoredReason(policy.ID); reason != \"\" {",
     "if reason := \"\"; reason != \"\" {",
     [(CON, "^TestA216PreviewShowsTheRealBeforeAndFloorOnly$")], "CAUGHT"),
    ("M10", "§4b floor-only 를 before 로 판정", "internal/console/a216_common_policy.go",
     "FloorOnly:       floorOnlyLine(c.adoptionReader(), after)}",
     "FloorOnly:       floorOnlyLine(c.adoptionReader(), cfg)}",
     [(CON, "^TestA216PreviewShowsTheRealBeforeAndFloorOnly$")], "CAUGHT"),
    ("M11", "§4b preview 실제 before 를 스냅숏 값으로", "internal/console/a216_common_policy.go",
     "\t\tbefore := commonPolicyDisplay(cfg, commonPolicyName(\"\"), nil)\n\t\tif cfg.comparable() && cfg.ID != \"\" {\n\t\t\tbefore = cfg.ID\n\t\t}\n",
     "\t\tbefore := commonPolicyName(change.BeforeOptionID)\n",
     [(CON, "^TestA216PreviewShowsTheRealBeforeAndFloorOnly$")], "CAUGHT"),
    ("M12", "§4b Replayed 안내 문구", "internal/console/a216_common_policy.go",
     "\tcase result.Replayed:\n\t\treturn notice + \" 이미 적용된 요청 — 다시 저장하지 않음.\"\n",
     "",
     [(CON, "^TestA216RefusedAndReplayedAppliesNeverSave$")], "CAUGHT"),
    ("M13", "D2 seam nil 안내 삭제", "internal/console/a216_common_policy.go",
     "\tcase c.opts.ExitPolicies == nil:\n\t\treturn notice + \" config seam 미배선 — 엔진에 닿지 않음.\"\n",
     "",
     [(CON, "^TestA216UnwiredSeamAppliesAndSaysItDidNotReachTheEngine$")], "CAUGHT"),
    ("M14", "D2 commit-after 를 hook-failed 와 섞음", "internal/optimization/a216_before_commit.go",
     "return fmt.Errorf(\"%w: %w\", ErrCommitAfterExternal, err)",
     "return fmt.Errorf(\"%w: %w\", ErrExternalCommitFailed, err)",
     [(OPT, "^TestA216CommitFailureAfterTheHookIsCommitAfterExternal$"), (CON, "^TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved$")], "CAUGHT"),
    ("M15", "D3 쌍 단위 안내 — config≠엔진 비교에서 모름 무시", "internal/console/a216_common_policy.go",
     "if cfg.comparable() && engine.Known && cfg.ID != engine.ID {",
     "if cfg.ID != engine.ID {",
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    # 구현 적대 리뷰 1회차 처분(2026-12-02) 뒤 추가 — 리뷰어 X 번호 대응은 처분 문구에서 추정(리뷰어 원문 변이 정의는 저장소에 없음).
    ("R1", "리뷰 P2-2 · X1(추정) 이력 읽기 실패를 알려진 빈 값으로", "internal/console/a216_common_policy.go",
     'desired := unknownCommonPolicy("최적화 이력을 읽지 못함")',
     "desired := commonPolicyValue{Known: true}",
     [(CON, "^TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice$")], "CAUGHT"),
    ("R2", "리뷰 P1-1 · X2/X7/X9/X10(추정) 빈 ID 행 값을 대체값 아닌 글로", "internal/console/a216_common_policy.go",
     '\tcase v.ID == "":\n\t\treturn empty\n',
     '\tcase v.ID == "":\n\t\treturn "없음"\n',
     [(CON, "^TestA216(NoticesFollowThePairwiseTruthTable|UnknownAndRejectedValuesNeverDriveANotice)$")], "CAUGHT"),
    ("R3", "리뷰 P1-1 · 「알 수 없음」 사유 누락", "internal/console/a216_common_policy.go",
     'return "알 수 없음 — " + v.Reason',
     'return "알 수 없음 — "',
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    ("R4", "리뷰 P1-1 · config Load 오류를 빈 config(RATCHET)로", "internal/console/a216_common_policy.go",
     '\tcase page.LegacyLoadErr != "":\n\t\tcfg = unknownCommonPolicy(page.LegacyLoadErr)\n',
     "",
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    ("R5", "리뷰 P1-1 · 설정 요약이 config 모름을 「미지정」으로", "internal/console/settings_tabs.go",
     '\tcase !cfg.Known:\n\t\treturn "알 수 없음 — " + cfg.Reason\n',
     "",
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    ("R6", "리뷰 P2-2 · X4(추정) floor-only 가 거부된 config 값으로 판정", "internal/console/a216_common_policy.go",
     "if !policy.comparable() {",
     "if !policy.Known {",
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    ("R7", "리뷰 P2-2 · X5(추정) 설정 요약이 거부를 선택처럼", "internal/console/settings_tabs.go",
     '\tcase cfg.Refused != "":\n\t\treturn cfg.Refused\n',
     "",
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
    ("R8", "리뷰 P2-1 · WithoutCancel 제거", "internal/console/optimization.go",
     "c.opts.Optimization.Apply(context.WithoutCancel(r.Context()), strategyopt.ApplyRequest{",
     "c.opts.Optimization.Apply(r.Context(), strategyopt.ApplyRequest{",
     [(CON, "^TestA216CanceledRequestStillCommitsTheSavedApply$")], "CAUGHT"),
    ("R9", "리뷰 P2-4 · 비활성 이유 글 제거", "internal/console/templates_optimization.go",
     '{{if .Disabled}}\n            <p class="muted policy-disabled-reason" id="policy-reason-{{.ID}}">{{.DisabledReason}}</p>{{end}}',
     "",
     [(CON, "^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$")], "CAUGHT"),
    ("R10", "리뷰 P1-1 · 다음 기동 값 행에 엔진 값", "internal/console/a216_common_policy.go",
     "field.NextStart = commonPolicyDisplay(cfg, field.Default, field.Options)",
     "field.NextStart = commonPolicyDisplay(engine, field.Default, field.Options)",
     [(CON, "^TestA216NoticesFollowThePairwiseTruthTable$")], "CAUGHT"),
    # gstack 리뷰 처분(2026-12-02) 뒤 추가.
    ("S1a", "gstack S1 · 키 부재를 빈 값으로 취급", "internal/console/a216_common_policy.go",
     "desired = commonPolicyValue{ID: strings.TrimSpace(id), Known: true, Absent: !ok}",
     "desired = commonPolicyValue{ID: strings.TrimSpace(id), Known: true, Absent: !ok && false}",
     [(CON, "^TestA216AbsentHistoryKeyIsNotAChoice$")], "CAUGHT"),
    ("S1b", "gstack S1 · 두 단계 안내가 키 부재를 무시", "internal/console/a216_common_policy.go",
     "if desired.Known && !desired.Absent && cfg.comparable() && desired.ID != cfg.ID {",
     "if desired.Known && cfg.comparable() && desired.ID != cfg.ID {",
     [(CON, "^TestA216AbsentHistoryKeyIsNotAChoice$")], "CAUGHT"),
    ("S2a", "gstack S2 · 「floor-only 꺼짐」 갈래 삭제", "internal/console/a216_common_policy.go",
     '\tcase !adoption.FloorOnlyExit:\n\t\treturn "floor-only 꺼짐 — 해당 없음"\n',
     "",
     [(CON, "^TestA216PreviewShowsTheRealBeforeAndFloorOnly$")], "CAUGHT"),
    ("S2b", "gstack S2 · adoption Load 오류 갈래 삭제", "internal/console/a216_common_policy.go",
     '\tcase err != nil:\n\t\treturn "floor-only 알 수 없음 — " + err.Error()\n',
     '\tcase err != nil && false:\n\t\treturn "floor-only 알 수 없음 — " + err.Error()\n',
     [(CON, "^TestA216PreviewShowsTheRealBeforeAndFloorOnly$")], "CAUGHT"),
    ("S3a", "gstack S3 · config 빈 값 갈래(되돌리기 먼저) 삭제", "internal/console/a216_common_policy.go",
     '\t\tif cfg.ID == "" {\n\t\t\tfirst = "먼저 공통 정책 없는 버전으로 되돌리기를 적용해 맞춘 뒤"\n\t\t}\n',
     "",
     [(CON, "^TestA216AbsentHistoryKeyIsNotAChoice$")], "CAUGHT"),
    ("S3b", "gstack S3 · 안내 문장의 ID 순서 뒤바꿈", "internal/console/a216_common_policy.go",
     "commonPolicyName(desired.ID), commonPolicyName(cfg.ID), commonPolicyName(desired.ID), first, commonPolicyName(desired.ID)))",
     "commonPolicyName(cfg.ID), commonPolicyName(desired.ID), commonPolicyName(desired.ID), first, commonPolicyName(desired.ID)))",
     [(CON, "^TestA216(TilesSelectTheConfigAndDisableTheHistoryChoice|AbsentHistoryKeyIsNotAChoice)$")], "CAUGHT"),
    ("SN2", "gstack N2 · aria-describedby 제거", "internal/console/templates_optimization.go",
     ' aria-describedby="policy-reason-{{.ID}}"',
     "",
     [(CON, "^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$")], "CAUGHT"),
    ("SN4", "gstack N4 · 거부 config 행의 덮어쓰기 안내 제거", "internal/console/a216_common_policy.go",
     'field.NextStart += " — 다른 정책을 적용하면 config 가 덮어써진다"',
     'field.NextStart += ""',
     [(CON, "^TestA216UnknownAndRejectedValuesNeverDriveANotice$")], "CAUGHT"),
]


def run(args, cwd, timeout=900):
    return subprocess.run(args, cwd=cwd, env=ENV, capture_output=True, text=True, timeout=timeout)


def go_test(pkg, pattern):
    proc = run(["go", "test", "-count=1", "-run", pattern, pkg], COPY)
    return proc.returncode, (proc.stdout + proc.stderr)


def main() -> int:
    if COPY.exists():
        raise SystemExit(f"copy already exists: {COPY}")
    COPY.mkdir(parents=True)
    archive = subprocess.run(["git", "-C", str(WT), "archive", REV], capture_output=True, check=True).stdout
    with tarfile.open(fileobj=io.BytesIO(archive)) as tar:
        tar.extractall(COPY, filter="data")
    rev = subprocess.run(["git", "-C", str(WT), "rev-parse", REV], capture_output=True, text=True, check=True).stdout.strip()
    rows = [f"# a216 변이 원장 — rev `{rev}`, 사본 `{COPY}`(pid {os.getpid()}), go `{run(['go', 'version'], COPY).stdout.strip()}`", ""]
    try:
        # 무변이 대조군
        targets = sorted({t for m in MUTATIONS for t in m[5]})
        control_ok = True
        rows += ["## 무변이 대조군", "", "| 패키지 | -run | 결과 |", "|---|---|---|"]
        for pkg, pattern in targets:
            code, _ = go_test(pkg, pattern)
            rows.append(f"| `{pkg}` | `{pattern}` | {'GREEN' if code == 0 else 'RED'} |")
            control_ok &= code == 0
        if not control_ok:
            rows.append("\n대조군이 GREEN 이 아니라 멈춤 — 변이 판정 없음.")
            return 1
        rows += ["", "## 변이", "", "| ID | 설계 출처 | 파일 | 닿음(원문 1회) | 대상 시험 | 결과 | 기대 | 원복 sha |", "|---|---|---|---|---|---|---|---|"]
        for mid, source, rel, old, new, tests, expect in MUTATIONS:
            path = COPY / rel
            original = path.read_bytes()
            text = original.decode()
            count = text.count(old)
            if count != 1:
                rows.append(f"| {mid} | {source} | `{rel}` | **아니오({count})** | — | NOT-REACHED | {expect} | — |")
                continue
            path.write_text(text.replace(old, new), encoding="utf-8")
            failed = []
            for pkg, pattern in tests:
                code, out = go_test(pkg, pattern)
                if code != 0:
                    failed.append(f"{pkg} {pattern}")
                    (HERE / f"{mid}.out.txt").write_text(out[-6000:], encoding="utf-8")
            path.write_bytes(original)
            restored = hashlib.sha256(path.read_bytes()).hexdigest() == hashlib.sha256(original).hexdigest()
            verdict = "CAUGHT" if failed else "SURVIVED"
            names = "<br>".join(f"`{p}` `{r}`" for p, r in tests)
            rows.append(f"| {mid} | {source} | `{rel}` | 예 | {names} | **{verdict}** | {expect} | {'같음' if restored else '**다름**'} |")
        return 0
    finally:
        (HERE / "ledger.md").write_text("\n".join(rows) + "\n", encoding="utf-8")
        print("\n".join(rows))
        shutil.rmtree(COPY, ignore_errors=True)
        shutil.rmtree(ENV["GOCACHE"], ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
