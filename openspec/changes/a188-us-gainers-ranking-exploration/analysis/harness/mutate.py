#!/usr/bin/env python3
"""a188 3.1 사본 변이 — 기본 경로 불변과 옵션 검사를 시험이 잡는지 잼.

HEAD 를 git archive 로 저장소 밖 <임시 디렉터리>/a188-mut-<pid>/ 에 풀고(임시 디렉터리는 tempfile.gettempdir() — TMPDIR 을 따름)(작업 트리 무편집), 전용 GOCACHE ·
GOFLAGS=-trimpath 로 돌림. 무변이 대조군이 GREEN 이 아니면 멈춤. 변이마다 대상 문자열 1회 단언 → 적용 → 컴파일(시험 파일 포함) →
시험 → 기대 시험의 FAIL 단언 → 원복 확인.
-trimpath 에서는 소스 경로를 runtime.Caller 로 찾는 static_test.go 5개가 「no source files found」로 실패하므로,
시험 범위는 a188 시험과 기존 규칙 이름 시험(-run 아래 정규식)으로 한정함.
사용: python3 -I openspec/changes/a188-us-gainers-ranking-exploration/analysis/harness/mutate.py
"""
import os, shutil, subprocess, sys, tempfile
from pathlib import Path

PKG = "./tools/a128-jev-shadow-probe/"
RUN = "^(TestA188|TestSelectionSeedReproduces)"
RANKING = "tools/a128-jev-shadow-probe/ranking.go"
MAIN = "tools/a128-jev-shadow-probe/main.go"
CONTRACT = "tools/a128-jev-shadow-probe/a188_contract_test.go"
COLLECT = "tools/a128-jev-shadow-probe/collect.go"
GUARD = '\tspec, ok := rankings[name]\n\tif !ok {\n\t\treturn fmt.Errorf("--ranking must be %s, got %q", rankingChoices(), name)\n\t}\n'
OUT_GUARD = '\tif name != defaultRanking && !explicitOut {\n\t\treturn fmt.Errorf("--ranking %s writes a separate lot; pass --out with a ledger directory of its own", name)\n\t}\n'
# (id, 설명, 파일, 옛 문자열, 새 문자열, 잡아야 할 시험들)
MUTANTS = [
    ("M1", "기본 이름이 바뀜(top → amount)", RANKING, '\tdefaultRanking: {word: "top", duration: "realtime"},\n', '\tdefaultRanking: {word: "amount", duration: "realtime"},\n',
     ["TestA188SelectionRuleNames", "TestA188DefaultCycleBytesUnchanged", "TestA188DefaultCycleWithPool45KeepsTheA184Name", "TestSelectionSeedReproduces"]),
    ("M2", "급상승 이름이 기본과 같아짐(gainers → top)", RANKING, '\t"TOP_GAINERS": {word: "gainers", duration: "1d"},\n', '\t"TOP_GAINERS": {word: "top", duration: "1d"},\n',
     ["TestA188SelectionRuleNames", "TestA188GainersCycleIsASeparateLot"]),
    ("M3", "옵션 검사 삭제(허용값 표 밖 거절)", RANKING, GUARD, "\tspec := rankings[name]\n",
     ["TestA188UnknownRankingIsRefusedBeforeAnyRequest"]),
    ("M4", "기본값이 급상승으로 바뀜(플래그 기본값)", MAIN, 'flags.String("ranking", defaultRanking,', 'flags.String("ranking", "TOP_GAINERS",',
     ["TestA188RunSetsTheRankingBeforeCredentials"]),
    ("M5", "기본값이 급상승으로 바뀜(패키지 변수 초기값)", RANKING, "\trankingType     = defaultRanking\n", '\trankingType     = "TOP_GAINERS"\n',
     ["TestA188DefaultCycleBytesUnchanged", "TestA188DefaultCycleWithPool45KeepsTheA184Name", "TestSelectionSeedReproduces"]),
    ("M6", "기동 대입 삭제", RANKING, "\trankingType, rankingDuration = name, spec.duration\n", "\t_ = spec\n",
     ["TestA188RunSetsTheRankingBeforeCredentials"]),
    ("M7", "급상승 기간을 realtime 으로 되돌림(r1 blocker)", RANKING, '\t"TOP_GAINERS": {word: "gainers", duration: "1d"},\n', '\t"TOP_GAINERS": {word: "gainers", duration: "realtime"},\n',
     ["TestA188RankingTableFitsTheContract", "TestA188GainersCycleIsASeparateLot", "TestA188RunSetsTheRankingBeforeCredentials"]),
    ("M8", "--out 검사 삭제(D6)", RANKING, OUT_GUARD, "",
     ["TestA188NonDefaultRankingNeedsAnExplicitOut"]),
    ("M9", "rig mock 의 금지 조합 제거", CONTRACT, 'if err != nil || c.forbidden[q.Get("type")][q.Get("duration")] {', 'if err != nil || c.forbidden[q.Get("type")][q.Get("duration")] && false {',
     ["TestA188RigRefusesTheForbiddenRankingDuration"]),
    ("M10", "계약 파서의 언급 수 · 매칭 수 대조 제거(gstack minor 4)", CONTRACT, "mentions != len(matches) {", "mentions != len(matches) && false {",
     ["TestA188RankingContractRefusesAnUnparsedForbiddenLine"]),
    ("M11", "입력 상태 ranking_type 을 비움(gstack nit 2)", COLLECT, "RankingType: rankingType, Rank: item,", 'RankingType: "", Rank: item,',
     ["TestA188DefaultCycleWithPool45KeepsTheA184Name", "TestA188GainersCycleIsASeparateLot"]),
]


class Fail(Exception):
    pass


def check(cond, msg):
    if not cond:
        raise Fail(msg)


def go(base, args, cache):
    env = dict(os.environ, GOCACHE=str(cache), GOFLAGS="-trimpath")
    p = subprocess.run(["go", *args], cwd=base, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    return p.returncode, p.stdout


def main():
    root = Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip())
    head = subprocess.check_output(["git", "-C", str(root), "rev-parse", "HEAD"], text=True).strip()
    dirty = subprocess.check_output(["git", "-C", str(root), "status", "--porcelain", "--", "tools", "internal", "cmd"], text=True)
    check(dirty == "", f"Go 소스가 커밋되지 않음 — 커밋 뒤 돌릴 것:\n{dirty}")
    scratch = Path(tempfile.gettempdir())
    base = scratch / f"a188-mut-{os.getpid()}"
    cache = scratch / f"a188-mut-gocache-{os.getpid()}"
    check(not base.exists(), f"{base} 가 이미 있음")
    base.mkdir(parents=True)
    cache.mkdir(parents=True, exist_ok=True)
    try:
        arc = subprocess.run(["git", "-C", str(root), "archive", "HEAD", "go.mod", "go.sum", "cmd", "internal", "tools",
                              "docs/migration/openapi.latest.json"],  # rig mock 이 랭킹 계약을 이 스냅숏에서 읽음
                             check=True, stdout=subprocess.PIPE).stdout
        subprocess.run(["tar", "-x", "-C", str(base)], input=arc, check=True)
        print(f"기준 HEAD {head}, 사본 {base}")
        test = ["test", "-count=1", "-v", "-run", RUN, PKG]
        rc, out = go(base, test, cache)
        if rc != 0:
            print(out)
            print("control: FAIL — 중단")
            return 1
        print(f"control: GREEN ({out.count('--- PASS')} PASS 줄, FAIL 0)")
        issues = 0
        for mid, desc, rel, old, new, expect in MUTANTS:
            target = base / rel
            original = target.read_text()
            check(original.count(old) == 1, f"{mid}: TARGET-COUNT {original.count(old)} {old!r}")
            target.write_text(original.replace(old, new, 1))
            brc, bout = go(base, ["test", "-count=1", "-run", "^$", PKG], cache)  # 시험 파일까지 컴파일되는지(변이가 유효한지) 먼저 봄
            rc, out = (1, "") if brc else go(base, test, cache)
            target.write_text(original)
            check(target.read_text() == original, f"{mid}: 원복 실패")
            failed = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL: ")})
            if brc:
                print(f"{mid} {desc}: INVALID(빌드 실패)\n    " + "\n    ".join(bout.splitlines()[:4])); issues += 1
            elif rc == 0:
                print(f"{mid} {desc}: SURVIVED"); issues += 1
            elif all(e in failed for e in expect):
                print(f"{mid} {desc}: CAUGHT — FAIL {failed}")
            else:
                print(f"{mid} {desc}: WRONG-CATCH — FAIL {failed}, 기대 {expect}"); issues += 1
        rc, out = go(base, test, cache)
        print(f"원복 뒤 대조군: {'GREEN' if rc == 0 else 'FAIL'}")
        issues += rc != 0
        print(f"끝: 판정 이상 {issues}건")
        return 1 if issues else 0
    finally:
        shutil.rmtree(base, ignore_errors=True)
        shutil.rmtree(cache, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
