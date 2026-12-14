#!/usr/bin/env python3
# a233 로트 C A/B — 「판정이 달라지지 않는다」 의 증거(브리프 「증명 — 판정 불변 A/B」: 옛 쪽 = 로트 시작 커밋, 새 쪽 = HEAD 작업 트리).
# r1m_ab/ab.py 를 그대로 읽어 실행하고(고치지 않음) 한 곳만 바꿈: 새 쪽 사본의 시험 파일을 **옛 쪽 시험 파일로 통째로 갈아 끼움**.
# 까닭: r1m_ab 는 새 쪽에만 있는 시험 파일만 빼는데, 로트 C 는 기존 시험 파일(r1m2b2_boundary_test.go)의 표에 줄을 더했고 그 줄이 새 파일
# (r1c_bounds_test.go)의 도우미를 부름 — 새 파일만 빼면 새 쪽이 빌드되지 않음. 두 쪽이 같은 시험 바이트를 돌아야 단계 · 리포트 순번이 맞으므로
# 새 쪽도 옛 시험 집합 그대로 돌림(로트 C 의 새 시험은 따로 시험 전건에서 셈). 판정 모드 · 계측 · 대조는 r1m_ab 그대로.
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> extract
import os, shutil, sys

HERE = os.path.dirname(os.path.abspath(__file__))
BASEH = os.path.join(HERE, "..", "r1m_ab", "ab.py")
src = open(BASEH, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "r1m_ab tail changed"
ns = {"__name__": "r1c_ab", "__file__": BASEH}
exec(compile(src.rstrip()[: -len("main()")], BASEH, "exec"), ns)
orig = ns["prep"]
seen = {}


def prep(tag, src_tree, old_tests=None):
    d, dropped = orig(tag, src_tree, old_tests)
    if tag == "old":
        seen["old"] = d
        return d, dropped
    old = seen["old"]
    replaced = []
    for n in sorted(os.listdir(d)):
        if n.endswith("_test.go") and n != "zz_r1mab_test.go":
            a, b = os.path.join(old, n), os.path.join(d, n)
            if open(a, "rb").read() != open(b, "rb").read():
                shutil.copyfile(a, b)
                replaced.append(n)
    print("새 쪽 시험 파일을 옛 바이트로 갈아 끼움:", replaced)
    return d, dropped


ns["prep"] = prep
ns["main"]()
