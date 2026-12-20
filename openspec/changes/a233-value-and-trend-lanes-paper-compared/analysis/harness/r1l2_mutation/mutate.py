#!/usr/bin/env python3
# a233 r1l2(판 글자 앞부분 관계 시험 r1l2_edition_prefix_test.go TestR1l2EditionPrefixIsAnotherEdition) 구현자 변이 — Manager 독립 변이 P8 생존을 닫는지 잼.
# 틀은 r1k_mgr_mutation/mutate.py 와 같음: r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT). 판별 전용 go 캐시 · 디스크 기록은 r1k_mutation/run.py 가 감쌈.
# 축: otherEditionTail 의 「같은 판」 판정(*was == *cur)을 판 글자 앞부분 관계 · sha 만 · 길이만 다름으로 느슨하게 함 — 모두 sha256 이 같은 픽스처라야 드러남.
# 실행: python3 -I r1k_mutation/run.py <워크트리 루트> r1l2_mutation/mutate.py [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("a233-r1f-mut-") == 2, "사본 접두 모양이 바뀜"
# 접두 길이가 달라 자르는 자리(a · b)를 구하기 전에 바꿈
src = src.replace("a233-r1f-mut-", "a233-r1l2-mut-")
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"

VG = "verify_gate.go"
SAME = "\t\tif *was == *cur {\n"
NEED = ["TestR1l2EditionPrefixIsAnotherEdition"]

R1L2_M = [
    ("X1", [("sub", VG, SAME, "\t\tif *was == *cur || (len(cur.Edition) > len(was.Edition) && cur.Edition[:len(was.Edition)] == was.Edition) {\n")], NEED,
     "다른 판 판정: 찍힌 판 글자가 지금 판 글자의 앞부분이면 같은 판으로 봄(Manager P8 그대로 — 2026-12-20 ↔ 2026-12-20b)"),
    ("X2", [("sub", VG, SAME, "\t\tif *was == *cur || (len(was.Edition) > len(cur.Edition) && was.Edition[:len(cur.Edition)] == cur.Edition) {\n")], NEED,
     "다른 판 판정: 지금 판 글자가 찍힌 판 글자의 앞부분이면 같은 판으로 봄(반대 방향)"),
    ("X3", [("sub", VG, SAME, "\t\tif was.SHA256 == cur.SHA256 {\n")], NEED,
     "다른 판 판정이 sha256 만 견줌(r1k Manager Q7 과 같은 꼴)"),
    ("X4", [("sub", VG, SAME, "\t\tif *was == *cur || (was.SHA256 == cur.SHA256 && len(was.Edition) != len(cur.Edition)) {\n")], NEED,
     "다른 판 판정: sha256 이 같고 판 글자 길이만 다르면 같은 판으로 봄"),
]

exec(compile(src[:a] + "\nM = R1L2_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1l2_mut", "R1L2_M": R1L2_M})
