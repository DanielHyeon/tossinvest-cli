#!/usr/bin/env python3
# a233 r1k2(「다른 판」 판정의 생존 변이 둘 닫기 — 시험 전용) 구현자 변이 — verify_gate.go otherEditionTail 의 찍힌 판 ↔ 지금 판 비교 축.
# Manager 독립 변이(r1k 검증 2026-12-20, 대상 a92f4b010)의 생존 Q6(판 글자만 견줌) · Q7(sha256 만 견줌)과 같은 축의 변이를 더해 돌림.
# 틀은 r1f_mgr_mutation 과 같음: 구현자 r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT).
# 사본 접두는 자르는 자리(a · b)를 구하기 전에 바꿈(길이가 달라 어긋나지 않게).
# 판별 전용 go 캐시 · 디스크 기록은 r1k 감싸개(run.py — r1k 브랜치가 r1k_mutation/run.py 로 커밋할 파일)가 감쌈.
# 실행: python3 -I <run.py> <워크트리 루트> r1k2_mutation/mutate.py [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("a233-r1f-mut-") == 2, "사본 접두 모양이 바뀜"
src = src.replace("a233-r1f-mut-", "a233-r1k2-mut-")
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"

VG = "verify_gate.go"
NEW = "TestR1k2EditionComparesBothParts"
CMP = "\t\tif *was == *cur {\n"
WAS = 'wasText = was.Edition + " (sha256 " + was.SHA256 + ")"'
RECOMP = "if tail, other := otherEditionTail(root, stored[0], cur); other {"
DIFF = "if t, other := otherEditionTail(root, stored[0], cur); other {"

K2_M = [
    ("Q6", [("sub", VG, CMP, "\t\tif was.Edition == cur.Edition {\n")], [NEW], "찍힌 판과 지금 판을 판 글자만 견줌(Manager 생존 Q6)"),
    ("Q7", [("sub", VG, CMP, "\t\tif was.SHA256 == cur.SHA256 {\n")], [NEW], "찍힌 판과 지금 판을 sha256 만 견줌(Manager 생존 Q7)"),
    ("Q8", [("sub", VG, CMP, "\t\tif was.Edition == cur.Edition || was.SHA256 == cur.SHA256 {\n")], [NEW], "한 칸만 같아도 같은 판으로 침"),
    ("Q9", [("sub", VG, CMP, "\t\tif true {\n")], [NEW], "판이 찍혀 있으면 늘 같은 판(다른 판은 판 없는 옛 기록뿐)"),
    ("Q10", [("sub", VG, CMP, "\t\tif false {\n")], [NEW], "판이 찍혀 있으면 늘 다른 판(같은 판도 다른 판)"),
    ("Q11", [("sub", VG, WAS, 'wasText = cur.Edition + " (sha256 " + was.SHA256 + ")"')], [NEW], "찍힌 판 문장의 판 글자를 지금 판 것으로"),
    ("Q12", [("sub", VG, WAS, 'wasText = was.Edition + " (sha256 " + cur.SHA256 + ")"')], [NEW], "찍힌 판 문장의 sha256 을 지금 판 것으로"),
    ("Q13", [("sub", VG, RECOMP, "if tail, other := otherEditionTail(root, stored[0], nil); other {")], [NEW], "다시 계산 실패 길에 지금 판을 안 넘김(인자 배관)"),
    ("Q14", [("sub", VG, DIFF, "if t, other := otherEditionTail(root, stored[0], nil); other {")], [NEW], "바이트 다름 길에 지금 판을 안 넘김(인자 배관)"),
]

exec(compile(src[:a] + "\nM = K2_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1k2_mut", "K2_M": K2_M})
