#!/usr/bin/env python3
# a233 로트 D 셋째 묶음(r1e) A/B — 「판정 불변」 의 증거(사람 회신 2026-12-15 「판정 불변 A/B 포함」).
# r1d_ab/ab.py 를 읽고 그 바탕인 r1m_ab/ab.py 를 고치지 않고 extract 모드로 부름(옛 쪽 = 인자로 준 커밋 git archive, 새 쪽 = 지금 작업 트리):
#   signals · inputs · accounts · 리포트 전부 바이트 동일이어야 함(① 7번은 리포트에 줄을 더하지 않으므로 r1d_ab 의 「더한 줄」 허용이 필요 없음).
#   새 쪽에만 있는 시험 파일(r1e_*_test.go)은 뺌 — 두 쪽이 같은 시험 집합 · 같은 단계 · 리포트 순번. 새 시험은 시험 전건에서 따로 셈.
#   두 쪽이 바이트가 다른 기존 시험 파일(지어낸 픽스처 수리)은 새 쪽에서 새 바이트로 돎 — 그 이름을 먼저 찍음(갈린 단계가 있으면 그 시험에 귀속).
# 경계: b98bfd7d9(시작) ↔ ① 커밋 · ① 리뷰 수리 커밋, 그리고 e3b394321(기록) ↔ ③ 커밋(9번 — Manager 지시 2026-12-15 로 8번과 따로). r1e2: fb226b92c(① 생존 시험) ↔ ② 8번 「가」 커밋(사람 회신 2026-12-15).
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋>   — 사본은 <워크트리>/tools/a233-r1m-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G(r1m_ab run).
import os, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
BASEH = os.path.join(HERE, "..", "r1m_ab", "ab.py")
WT, BASE = os.path.abspath(sys.argv[1]), sys.argv[2]
PKG = "tools/a233-lane-paper-compare"
names = subprocess.run(["git", "-C", WT, "diff", "--name-only", BASE, "--", PKG], capture_output=True, text=True, check=True).stdout.split()
dirty = subprocess.run(["git", "-C", WT, "status", "--porcelain", "--", PKG], capture_output=True, text=True, check=True).stdout.split("\n")
print("옛", BASE, "↔ 새(작업 트리) 사이 바뀐 패키지 파일:", [os.path.basename(n) for n in names], "· 작업 트리 미커밋:", [l for l in dirty if l])
print("기존 시험 파일 중 바뀐 것(새 쪽은 새 바이트로 돎):", [os.path.basename(n) for n in names if n.endswith("_test.go") and not os.path.basename(n).startswith("r1e_")])
src = open(BASEH, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "r1m_ab tail changed"
sys.argv = [BASEH, WT, BASE, "extract"]
exec(compile(src, BASEH, "exec"), {"__name__": "r1e_ab", "__file__": BASEH})
