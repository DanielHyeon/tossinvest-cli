#!/usr/bin/env python3
# a233 R1m2-B(45행 밖 식 안 숫자 다섯 자리 + 주봉 바닥 「최근 2주」 를 이름으로 뽑아 거울에 — 사람 회신 2026-12-14 「R1m 생존 셋 · 후속 로트 — 답」, D10 120) 구현자 변이.
# 묶음(인자로 고름):
#   pre    ⓪ — 뽑기 「전」 코드에서 식 안 숫자를 한 칸 올림(정수 +1). 한 값 두 자리는 자리마다 하나씩 + 둘 다 하나, []int{4, 8} 은 숫자마다 하나.
#   post   ① — 뽑은 「뒤」 코드에서 새 선언 한 곳의 값을 한 칸 올림(선언 쪽 앵커 — 한 값 두 자리면 두 자리가 함께 움직임).
#   mirror ② — 거울 쪽(새 키가 값 같은 · 역할 다른 선언을 읽음 · 사후 수익률 두 키 맞바꿈).
# 틀은 r1m_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> <pre|post|mirror> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
GROUP = sys.argv[2]
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[3:] if a != "--dry"]
ns = {"__name__": "r1m2b_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m2b-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m2b-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest


def apply(m):
    # 쌍은 (옛, 새) 또는 (옛, 새, n) — n 은 그 파일에서 정확히 맞아야 하는 수(전부 바꿈). 수가 다르면 NOT_APPLIED.
    mid, f, pairs, _ = m
    p = os.path.join(ns["MUT"], f)
    s = open(p, encoding="utf-8").read()
    for pr in pairs:
        old, new = pr[0], pr[1]
        want = pr[2] if len(pr) > 2 else 1
        n = s.count(old)
        if n != want or old == new:
            return f"{mid} matches {n} places in {f} (want {want}): {old[:60]!r}"
        s = s.replace(old, new)
    open(p, "w", encoding="utf-8").write(s)
    return None


ns["apply"] = apply

LA, LB, RP, RD = "lanea.go", "laneb.go", "report.go", "rules_dump.go"
E1, E2 = "ma20, err := maClose(s, 20)", "up, err := cross(s, 20, true)"
PRIOR, RECENT = "for _, p := range w[len(w)-5 : len(w)-2] {", "for _, p := range w[len(w)-2:] {"

PRE = [
    # 1 — 진입 조건 20일선(한 값 두 자리: 눌림의 maClose · 회복 돌파의 cross).
    ("P1a", LA, [(E1, "ma20, err := maClose(s, 21)")], "1 진입 20일선 — 눌림 자리(maClose) 20 → 21"),
    ("P1b", LA, [(E2, "up, err := cross(s, 21, true)")], "1 진입 20일선 — 회복 돌파 자리(cross) 20 → 21"),
    ("P1c", LA, [(E1, "ma20, err := maClose(s, 21)"), (E2, "up, err := cross(s, 21, true)")], "1 진입 20일선 — 두 자리 함께 20 → 21"),
    # 2 — 추격 금지의 60일선.
    ("P2", LA, [("ma60, err := maClose(s, 60)", "ma60, err := maClose(s, 61)")], "2 추격 60일선 60 → 61"),
    # 3 — 60일선 이탈(거래량 동반) 절반 매도.
    ("P3", LA, [("down60, err60 := cross(s, 60, false)", "down60, err60 := cross(s, 61, false)")], "3 60일선 이탈 60 → 61"),
    # 4 — 공시 채점 항목 2 · 3 · 4 · 6 의 점수 범위(최대 2).
    ("P4", LA, [("if it == nil || *it < 0 || *it > 2 {", "if it == nil || *it < 0 || *it > 3 {")], "4 항목 점수 최대 2 → 3"),
    # 5 — 리포트 신호 단위 사후 수익률 4주 · 8주(숫자마다).
    ("P5a", RP, [("for _, w := range []int{4, 8} {", "for _, w := range []int{5, 8} {")], "5 사후 수익률 첫 시점 4주 → 5"),
    ("P5b", RP, [("for _, w := range []int{4, 8} {", "for _, w := range []int{4, 9} {")], "5 사후 수익률 둘째 시점 8주 → 9"),
    # 6 — 주봉 바닥 「최근 2주」(한 값 두 자리: 앞 창의 끝 · 최근 창의 시작). 5 는 건드리지 않음(D10 120).
    ("P6a", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-3] {")], "6 최근 2주 — 앞 창의 끝 자리 2 → 3"),
    ("P6b", LB, [(RECENT, "for _, p := range w[len(w)-3:] {")], "6 최근 2주 — 최근 창의 시작 자리 2 → 3(R1m2-A A6 과 같은 손짓 — 동등 변이)"),
    ("P6c", LB, [(PRIOR, "for _, p := range w[len(w)-5 : len(w)-3] {"), (RECENT, "for _, p := range w[len(w)-3:] {")], "6 최근 2주 — 두 자리 함께 2 → 3"),
]

POST = [
    # 뽑은 뒤 — 새 선언 한 곳의 값을 한 칸 올림(한 값 두 자리 선언은 두 자리가 함께 움직임 = pre 의 「둘 다」 와 같은 변이).
    ("Q1", LA, [("\tlaneAEntryMADays    = 20 ", "\tlaneAEntryMADays    = 21 ")], "1 laneAEntryMADays 20 → 21(두 자리 함께)"),
    ("Q2", LA, [("\tlaneAChaseMADays    = 60 ", "\tlaneAChaseMADays    = 61 ")], "2 laneAChaseMADays 60 → 61"),
    ("Q3", LA, [("\tlaneAMA60ExitMADays = 60 ", "\tlaneAMA60ExitMADays = 61 ")], "3 laneAMA60ExitMADays 60 → 61"),
    ("Q4", LA, [("\tlaneAItemPointsMax  = 2 ", "\tlaneAItemPointsMax  = 3 ")], "4 laneAItemPointsMax 2 → 3"),
    ("Q5a", RP, [("\treportSignalReturnsFirstWeeks  = 4 ", "\treportSignalReturnsFirstWeeks  = 5 ")], "5 reportSignalReturnsFirstWeeks 4 → 5"),
    ("Q5b", RP, [("\treportSignalReturnsSecondWeeks = 8 ", "\treportSignalReturnsSecondWeeks = 9 ")], "5 reportSignalReturnsSecondWeeks 8 → 9"),
    ("Q6", LB, [("const laneBReentryBottomRecentWeeks = 2\n", "const laneBReentryBottomRecentWeeks = 3\n")], "6 laneBReentryBottomRecentWeeks 2 → 3(두 자리 함께)"),
]

MIRROR = [
    # ② 거울 — 새 키가 값 같은 · 역할 다른 선언을 읽음(거울 바이트가 같아 표류 시험으로는 못 봄 — 키 ↔ 선언 표가 잡아야 함), 사후 수익률 두 키 맞바꿈.
    ("R1", RD, [('{"ma_days", laneAChaseMADays}', '{"ma_days", laneAMA60ExitMADays}')], "추격 60 키가 이탈 60 선언(값 같음)을 읽음"),
    ("R2", RD, [('{"ma_days", laneAMA60ExitMADays}', '{"ma_days", laneAChaseMADays}')], "이탈 60 키가 추격 60 선언(값 같음)을 읽음"),
    ("R3", RD, [('{"ma_days", laneAEntryMADays}', '{"ma_days", laneAItem7MA20Days}')], "진입 20 키가 항목 7 의 20일선 선언(값 같음)을 읽음"),
    ("R4", RD, [('{"recent_weeks", laneBReentryBottomRecentWeeks}', '{"recent_weeks", reentryWaitDays}')], "최근 2주 키가 재진입 대기 2 선언(값 같음)을 읽음"),
    ("R5", RD, [('{"first_weeks", reportSignalReturnsFirstWeeks}, {"second_weeks", reportSignalReturnsSecondWeeks}',
                 '{"first_weeks", reportSignalReturnsSecondWeeks}, {"second_weeks", reportSignalReturnsFirstWeeks}')], "사후 수익률 두 키 맞바꿈"),
    ("R6", RD, [('{"item_points_max", laneAItemPointsMax}', '{"item_points_max", reentryWaitDays}')], "항목 점수 최대 키가 재진입 대기 2 선언(값 같음)을 읽음"),
]
GROUPS = {"pre": PRE, "post": POST, "mirror": MIRROR}
M = GROUPS[GROUP]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for pr in reps:
            want = pr[2] if len(pr) > 2 else 1
            n = s.count(pr[0])
            if n != want or pr[0] == pr[1]:
                bad += 1
                print("ANCHOR", mid, n, want, repr(pr[0][:70]))
            s = s.replace(pr[0], pr[1])
    print("dry:", GROUP, "변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
