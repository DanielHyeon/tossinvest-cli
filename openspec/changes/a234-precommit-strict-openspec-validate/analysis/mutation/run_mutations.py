#!/usr/bin/env python3
"""a234 변이 하네스(3.3 → r1 → r2 개정). 훅 **사본**에 변이를 하나씩 적용해 **기대한 시험이** 실패하는지 잰다.

실행: python3 run_mutations.py <저장소 뿌리> > mutation-r2.txt
- 사본은 /tmp/a234-mut-<pid>/ 에 `.githooks/pre-commit` 과 `tools/sdd/test_precommit_openspec.py` 만 같은 배치로 둔다.
  시험은 자기 위치에서 ROOT 를 유도하므로 사본의 훅을 잰다. 저장소 원본은 읽기만 함.
  `HookModeTest` 는 ROOT 의 git 인덱스를 읽으므로(사본은 git 저장소가 아님) `PrecommitOpenspecTest` 만 돈다.
- 무변이 대조군이 먼저 GREEN(건너뜀 0)이어야 하고, 아니면 멈춤.
- 변이마다 대상 문자열이 기대 횟수만큼 있는지, 적용 뒤 바이트가 실제로 바뀌었는지 단언함.
- 판정: CAUGHT = rc≠0 이고 기대 시험이 모두 실패 시험에 듦. CAUGHT-기대밖 = rc≠0 이지만 기대 시험 일부가 통과(하네스 실패).
  SURVIVED = rc 0. 동등으로 선언한 변이(사유 적음)는 SURVIVED-동등 으로 적고, 그 판정 근거를 실측 데모로 함께 낸다.
"""

from __future__ import annotations

import difflib
import hashlib
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

SRC = Path(sys.argv[1]).resolve()
WORK = Path(f"/tmp/a234-mut-{os.getpid()}")
HOOK_REL = Path(".githooks/pre-commit")
TEST_REL = Path("tools/sdd/test_precommit_openspec.py")
QUIET = {"OPENSPEC_TELEMETRY": "0", "DO_NOT_TRACK": "1"}

# (id, 설명, [(바꿀 문자열, 새 문자열, 기대 출현 횟수)], 기대로 실패할 시험 접두어 목록, 동등 사유 또는 None)
MUTANTS = [
    ("M1", "대상 필터 제거 — 스테이징이 아니라 인덱스의 모든 파일을 대상으로",
     [('paths="$(staged)" ||', 'paths="$(git ls-files)" ||', 1)], ["test_6_"], None),
    ("M2", "커밋될 트리 대신 작업 트리 사용 — openspec 을 저장소 뿌리에서 실행",
     [('(cd "$tmp/root" && timeout', '(cd "$REPO" && timeout', 1)], ["test_3_", "test_4_", "test_5_"], None),
    ("M3", "rc 합치기를 마지막 명령 rc 로 — 두 자리 모두",
     [('--memory-root "$REPO/docs/memory" || status=1', '--memory-root "$REPO/docs/memory"; status=$?', 1),
      ('[ "$rc" -eq 0 ] || status=1', 'status=$rc', 1)], ["test_8_", "test_10_"], None),
    ("M4", "openspec 없음 갈래를 통과로",
     [('검증 대상:$ids" >&2\n  exit 1', '검증 대상:$ids" >&2\n  exit 0', 1)], ["test_7_"], None),
    ("M1b", "(보강) archive · 인덱스에서 사라진 change 거름 제거",
     [("    '' | archive) continue ;;", "    '') continue ;;", 1),
      ('  [ -n "$left" ] || continue', '  :', 1)], ["test_9_"], None),
    ("M3a", "(보강) 기억 검사 rc 를 버림 — 옛 훅처럼 뒤 명령이 앞 실패를 덮음",
     [('--memory-root "$REPO/docs/memory" || status=1', '--memory-root "$REPO/docs/memory"', 1)], ["test_8_"], None),
    ("M3b", "(보강) openspec 루프 자리만 마지막 rc 로",
     [('[ "$rc" -eq 0 ] || status=1', 'status=$rc', 1)], ["test_10_"], None),
    # ---- r1 처분 고정 ----
    ("R-M2", "(r1 M2 · r2 개정) merge 해결 커밋의 좁히기 제거 — 늘 전부 검증",
     [('  if [ $? -le 1 ] && [ -n "$auto" ]; then', '  if false; then', 1)], ["test_11_", "test_23_"], None),
    ("R-m1", "(r1 m1) 이름 검사 제거",
     [("    -* | *[!A-Za-z0-9._-]*)", "    __never__)", 1)], ["test_14_", "test_15_"], None),
    ("R-m4", "(r1 m4) --type change 제거(호출만)",
     [('timeout 120 openspec validate --strict --no-interactive --type change --', 'timeout 120 openspec validate --strict --no-interactive --', 1)],
     ["test_16_"], None),
    ("R-m2", "(r1 m2) 커밋될 트리 대신 인덱스 사본에서 꺼냄(intent-to-add 가 빈 파일로 들어감)",
     [('GIT_INDEX_FILE="$tmp/index" git read-tree "$tree" || fail "git read-tree 실패"',
       'cp "${GIT_INDEX_FILE:-$(git rev-parse --git-path index)}" "$tmp/index" || fail "git read-tree 실패"', 1)],
     ["test_17_"], None),
    ("R-m3", "(r1 m3) symlink 거절 제거",
     [("grep '^1[26]0000 '", "grep '^999999 '", 1)], ["test_18_", "test_21_", "test_25_"], None),
    ("R-nit", "(r1 nit) write-tree 실패를 무시",
     [('tree="$(git write-tree)" || fail', 'tree="$(git write-tree)" || true', 1)], [],
     "뒤의 read-tree 가 빈 트리 이름에 실패해 같은 자리에서 막음 — 판정이 같음(가드가 둘). 아래 데모 R-nit 가 실측"),
    # ---- 리뷰어 X1~X5 ----
    ("X1", "(리뷰어) --no-renames 제거",
     [("diff --cached --no-renames --name-only", "diff --cached --name-only", 1)], ["test_13_"], None),
    ("X2", "(리뷰어) openspec/specs/ 꺼내기 제거",
     [('git ls-files -z -- openspec/specs/ $specs', 'git ls-files -z -- $specs', 1)], [],
     "openspec 1.16.0 은 main spec 이 없을 때 MODIFIED delta 에 INFO 한 줄만 바꾸고 rc 는 같음 — 아래 데모 X2 가 실측"),
    ("X3", "(리뷰어) set -f 제거",
     [("set -f  #", ": #", 1)], [],
     "이름 검사가 글롭 문자(* ? [)가 든 id 를 먼저 거절해 펼칠 이름이 남지 않음 — 아래 데모 X3 가 실측"),
    ("X4", "(리뷰어) ls-files 의 :(literal) 제거",
     [('git ls-files -- ":(literal)openspec/changes/$id"', 'git ls-files -- "openspec/changes/$id"', 1)], [],
     "이름 검사가 pathspec 마법 글자(: * ? [)가 든 id 를 먼저 거절함 — 아래 데모 X4 가 실측"),
    ("X5", "(리뷰어) --strict 제거",
     [('openspec validate --strict --no-interactive --type change -- "$id"', 'openspec validate --no-interactive --type change -- "$id"', 1)],
     ["test_1_"], None),
    # ---- gstack 리뷰 r2 처분 고정 ----
    ("R2-G1", "(r2 testing) 대상 0 조기 종료가 기억 검사 rc 를 버림",
     [('[ -n "$ids" ] || exit "$status"', '[ -n "$ids" ] || exit 0', 1)], ["test_20_"], None),
    ("R2-G2a", "(r2 security) change 자리 조회를 끝 / 로 되돌림 — change 자리 symlink 가 「사라진 change」로 빠짐",
     [('git ls-files -- ":(literal)openspec/changes/$id")"', 'git ls-files -- ":(literal)openspec/changes/$id/")"', 1)],
     ["test_21_"], None),
    ("R2-G2b", "(r2 security) 꺼낼 대상을 끝 / 로 되돌림 — change 자리 symlink 항목이 거절 검사에 안 보임",
     [('specs="$specs :(literal)openspec/changes/$id"', 'specs="$specs :(literal)openspec/changes/$id/"', 1)],
     ["test_21_"], None),
    ("R2-G2c", "(r2 security) openspec · openspec/changes 자리 거절 제거",
     [("grep -x -e openspec -e openspec/changes >&2", "grep -x -e __never__ >&2", 1)], ["test_24_"], None),
    ("R2-G2d", "(r2 security) gitlink(160000) 거절 제거",
     [("grep '^1[26]0000 '", "grep '^120000 '", 1)], ["test_25_"], None),
    ("R2-G3", "(r2 adversarial F2) id 추출 sed 의 LC_ALL=C 제거 — 시험 22(id 안 바이트)는 끝 / 를 요구하지 않는 추출식이 "
     "따로 막으므로(UTF-8 sed 가 「id 일부 + 나머지」 를 내 이름 검사에 걸림) 시험 27(파일 이름 안 바이트)이 잡음",
     [("LC_ALL=C sed -n", "sed -n", 1)], ["test_27_"], None),
    ("R2-G4", "(r2 red-team) 자동 병합 트리 대신 r1 의 두 부모 교집합",
     [('    paths="$(staged "${auto%%\n*}")" || fail "git diff --cached <자동 병합 트리> 실패"',
       '    theirs="$(staged "$merge_head")"; paths="$({ printf \'%s\\n\' "$paths" | sort -u; '
       'printf \'%s\\n\' "$theirs" | sort -u; } | sort | uniq -d)"', 1)], ["test_23_"], None),
    ("R2-G4b", "(r2) merge-tree 실패를 「대상 0」으로",
     [('    echo "pre-commit: git merge-tree 실패', '    paths=""; echo "pre-commit: git merge-tree 실패', 1)],
     ["test_26_"], None),
    ("R2-G4c", "(r2) merge-tree 빈 출력 검사 제거 — 빈 트리 이름으로 diff",
     [('  if [ $? -le 1 ] && [ -n "$auto" ]; then', '  if [ $? -le 1 ]; then', 1)], ["test_26_"], None),
]


def sha(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def run_tests() -> tuple[int, str]:
    env = {**os.environ, **QUIET}
    r = subprocess.run([sys.executable, str(WORK / TEST_REL), "PrecommitOpenspecTest", "-v"],
                       capture_output=True, text=True, env=env, cwd=WORK)
    return r.returncode, r.stdout + r.stderr


def failed(out: str) -> list[str]:
    return sorted(set(re.findall(r"^(?:FAIL|ERROR): (test_\w+)", out, re.M)))


def git(repo: Path, *args: str, check: bool = True) -> subprocess.CompletedProcess:
    return subprocess.run(["git", "-C", str(repo), *args], capture_output=True, text=True,
                          env={**os.environ, **QUIET}, check=check)


def fixture_commit(repo: Path, root: Path, *args: str) -> None:
    """시험 전제 커밋. 가드: 대상이 데모가 만든 임시 루트 밖이면 git 을 부르기 전에 실패."""
    target = repo.resolve()
    if not target.is_relative_to(root.resolve()):
        raise AssertionError(f"--no-verify 대상 {target} 이 임시 루트 {root} 밖이다")
    # 경고가 이미 있는 상태를 시험 전제로 만들기 위해 훅을 건너뜀 — 임시 저장소 전용
    git(repo, "commit", "-q", "--no-verify", *args)


def demo(hook_text: str, setup) -> tuple[int, str]:
    """임시 저장소에 훅 사본을 걸고 setup 으로 스테이징한 뒤 `git hook run pre-commit` 의 rc · 출력을 돌려준다."""
    with tempfile.TemporaryDirectory(prefix="a234-mutdemo-") as d:
        root = Path(d).resolve()
        repo = root / "repo"
        repo.mkdir()
        git(repo, "init", "-q", "-b", "main")
        assert Path(git(repo, "rev-parse", "--show-toplevel").stdout.strip()).resolve() == repo
        git(repo, "config", "user.name", "t"); git(repo, "config", "user.email", "t@t.invalid")
        (repo / ".githooks").mkdir()
        (repo / ".githooks" / "pre-commit").write_text(hook_text, encoding="utf-8")
        (repo / ".githooks" / "pre-commit").chmod(0o755)
        git(repo, "config", "core.hooksPath", str(repo / ".githooks"))
        (repo / "scripts").mkdir()
        (repo / "scripts" / "memory_index.py").write_text("import sys\nsys.exit(0)\n", encoding="utf-8")
        (repo / "openspec" / "specs").mkdir(parents=True)
        (repo / "openspec" / "specs" / ".keep").write_text("", encoding="utf-8")
        git(repo, "add", "-A"); fixture_commit(repo, root, "-m", "init")
        setup(repo, root)
        r = git(repo, "hook", "run", "pre-commit", check=False)
        return r.returncode, r.stdout + r.stderr


def put(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def clean_change(repo: Path, cid: str, spec_body: str | None = None) -> None:
    base = repo / "openspec" / "changes" / cid
    put(base / "proposal.md", "## Why\n시험 픽스처의 change 다.\n\n## What Changes\n- 위젯이 응답을 기록한다.\n")
    put(base / "tasks.md", "## 1. 작업\n\n- [x] 1.1 끝났다\n")
    put(base / "specs" / "widget" / "spec.md", spec_body or
        "## ADDED Requirements\n### Requirement: 위젯은 응답을 기록한다\n위젯은 응답을 기록해야 한다(SHALL).\n\n"
        "#### Scenario: 기록\n- **WHEN** 응답하면\n- **THEN** 기록한다\n")


def setup_x2(repo: Path, root: Path) -> None:
    # main spec 에 없는 요구사항을 MODIFIED 하는 change(리뷰어 t11 과 같은 모양)
    put(repo / "openspec" / "specs" / "widget" / "spec.md",
        "# widget Specification\n\n## Purpose\n위젯 기록 규칙을 정한다. 이 문단은 목적 절이 너무 짧다는 경고를 피하려고 길게 쓴 설명이다.\n\n"
        "## Requirements\n### Requirement: 위젯은 응답을 기록한다\n위젯은 응답을 기록해야 한다(SHALL).\n\n"
        "#### Scenario: 기록\n- **WHEN** 응답하면\n- **THEN** 기록한다\n")
    git(repo, "add", "-A"); fixture_commit(repo, root, "-m", "spec")
    clean_change(repo, "a3", "## MODIFIED Requirements\n### Requirement: 없는 요구사항\n위젯은 응답을 기록해야 한다(SHALL).\n\n"
                 "#### Scenario: 기록\n- **WHEN** 응답하면\n- **THEN** 기록한다\n")
    git(repo, "add", "-A")


def setup_glob(repo: Path, root: Path) -> None:
    # 글롭 · pathspec 마법 글자가 든 id 두 개와, 그 글롭에 걸릴 수 있는 정상 id 하나
    clean_change(repo, "a9*")
    clean_change(repo, ":(glob)a9")
    clean_change(repo, "a9-ok")
    git(repo, "add", "-A")


def setup_unmerged(repo: Path, root: Path) -> None:
    # change 파일이 충돌한 채(UU) 인덱스가 남은 merge — 시험 19 와 같은 모양
    tasks = repo / "openspec" / "changes" / "a5" / "tasks.md"
    clean_change(repo, "a5")
    git(repo, "add", "-A"); fixture_commit(repo, root, "-m", "base")
    git(repo, "checkout", "-q", "-b", "feat")
    put(tasks, "## 1. 작업\n\n- [x] 1.1 feat 쪽\n"); fixture_commit(repo, root, "-am", "feat")
    git(repo, "checkout", "-q", "main")
    put(tasks, "## 1. 작업\n\n- [x] 1.1 main 쪽\n"); fixture_commit(repo, root, "-am", "main")
    git(repo, "checkout", "-q", "feat")
    assert git(repo, "merge", "main", check=False).returncode != 0
    assert "UU" in git(repo, "status", "--porcelain").stdout


def check_guard() -> None:
    """fixture_commit 가드 자기 점검. 밖 경로는 존재하지 않는 곳이라 가드가 깨져도 git 이 실패할 뿐 쓰지 않음."""
    outside = Path(tempfile.gettempdir()) / f"a234-not-a-repo-{os.getpid()}"
    assert not outside.exists(), outside
    try:
        fixture_commit(outside, WORK, "-m", "x")
    except AssertionError:
        return
    raise SystemExit("fixture_commit 가드가 임시 루트 밖 경로를 막지 않았다")


def main() -> int:
    assert not WORK.exists(), WORK
    check_guard()
    for rel in (HOOK_REL, TEST_REL):
        (WORK / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(SRC / rel, WORK / rel)
        assert sha(WORK / rel) == sha(SRC / rel), rel
    hook = WORK / HOOK_REL
    original = hook.read_text(encoding="utf-8")
    head = subprocess.run(["git", "-C", str(SRC), "rev-parse", "--short", "HEAD"], capture_output=True, text=True).stdout.strip()
    print(f"# a234 변이(r2 개정) — 원본 {SRC} HEAD {head} · 훅 sha256 {sha(SRC / HOOK_REL)} · 사본 {WORK}")
    print("# 실행 시험: PrecommitOpenspecTest(HookModeTest 는 사본이 git 저장소가 아니라 제외)")

    try:
        rc, out = run_tests()
        skipped = re.search(r"\.\.\. skipped|skipped=", out) is not None  # 시험 이름의 "skipped" 는 세지 않음
        print(f"\n## 대조군(무변이) rc={rc} 실패={failed(out)} 건너뜀={'있음' if skipped else '없음'}")
        print(out.strip().splitlines()[-1])
        if rc != 0 or skipped:
            print("대조군이 GREEN(건너뜀 0)이 아니다 — 멈춤")
            print(out)
            return 2

        texts: dict[str, str] = {}
        verdicts = []
        for mid, desc, edits, expect, equiv in MUTANTS:
            mutated = original
            for old, new, count in edits:
                n = mutated.count(old)
                assert n == count, f"{mid}: 대상 {old!r} {n}회(기대 {count})"
                mutated = mutated.replace(old, new)
            assert mutated != original, mid
            hook.write_text(mutated, encoding="utf-8")
            assert sha(hook) != sha(SRC / HOOK_REL), f"{mid}: 사본이 바뀌지 않았다"
            texts[mid] = mutated
            rc, out = run_tests()
            fails = failed(out)
            missing = [e for e in expect if not any(f.startswith(e) for f in fails)]
            if rc != 0 and fails and not missing:
                verdict = "CAUGHT"
            elif rc != 0:
                verdict = "CAUGHT-기대밖"
            else:
                verdict = "SURVIVED-동등" if equiv else "SURVIVED"
            verdicts.append((mid, verdict, expect, fails))
            print(f"\n## {mid} {desc}\n- 기대로 실패할 시험: {expect or '없음'}" + (f"\n- 동등 사유: {equiv}" if equiv else ""))
            print(f"- rc={rc} 판정={verdict} 실패 시험={fails}" + (f" 기대인데 통과={missing}" if missing and rc != 0 else ""))
            print("```diff")
            sys.stdout.writelines(difflib.unified_diff(original.splitlines(True), mutated.splitlines(True), "원본", mid, n=0))
            print("```")
        hook.write_text(original, encoding="utf-8")
        assert sha(hook) == sha(SRC / HOOK_REL)

        print("\n## 동등 선언 데모(실측) — `git hook run pre-commit` 의 rc 와 원문 출력")
        for label, mid, setup in (("X2 MODIFIED delta, main spec 에 없는 요구사항", "X2", setup_x2),
                                  ("X3 글롭 id", "X3", setup_glob), ("X4 pathspec 마법 id", "X4", setup_glob),
                                  ("R-nit 미해결 충돌 인덱스", "R-nit", setup_unmerged)):
            for name, text in (("원본", original), (mid, texts[mid])):
                rc, out = demo(text, setup)
                print(f"\n### {label} — {name} rc={rc}\n```\n{out.rstrip()}\n```")

        print("\n## 요약")
        for mid, v, expect, fails in verdicts:
            print(f"{mid} {v} 기대={expect or '-'} 실패={fails}")
        bad = [m for m, v, *_ in verdicts if v in ("SURVIVED", "CAUGHT-기대밖")]
        print(f"\n판정 실패(SURVIVED · CAUGHT-기대밖): {bad or '없음'}")
        return 0 if not bad else 1
    finally:
        shutil.rmtree(WORK, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
