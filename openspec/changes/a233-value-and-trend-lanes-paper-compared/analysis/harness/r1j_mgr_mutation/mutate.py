#!/usr/bin/env python3
# a233 r1j(첫 실행 창 확인 · 구멍 수 k 등급 · 최근 20봉 m 예외 · 보유 초과 · 매도 안 함) Manager 독립 변이 — 구현자 r1j_mutation 의 갈래 J 와 다른 축.
# 틀은 구현자 r1i_mutation/mutate.py 를 그대로 읽어 변이 목록(M)과 사본 접두만 바꿔 끼움(r1i6_mgr_mutation 과 같은 손짓 — 사본에서만 변이 ·
# 무변이 대조군 앞뒤 · 앵커 1회 일치 · 원본 sha256 불변 · 메모리 상한 6G · 디스크 문턱 · 판별 전용 go 캐시 · need 를 다 잡고 panic 이 없을 때만 CAUGHT,
# need 가 비면 어느 시험이든 잡으면 CAUGHT).
# 축(구현자 J 가 건드리지 않은 자리):
#   ① 걷기의 달력 응답 검증: 직전 영업일이 날짜가 아니어도 걸음(X 가 빈 값 → 「검사 안 함」 으로 열림) · 정규장 창이 깨진 응답을 받아들임
#   ② 걷기의 멈춤 가르기: 인증 실패를 실행 정지로 안 봄 · 호출 상한 응답을 일시 실패로 안 봄
#   ③ 실행 사이에 구멍을 잇기: 검증이 저장된 구멍을 안 돌려줌 · 공급자가 시작할 때 구멍을 버림(k 가 줄어 매수가 열림)
#   ④ 하향이 읽는 국면: 신호 날이 아니라 체결 날 국면의 k · 다른 제약이 묶었는데도 gap_regime_cap 으로 적음
#   ⑤ 판정 기록: 빈 X 인데 창 확인 구멍을 읽음 · m 구간 한 봉 넓힘 · 미완료 기록(X · W0)을 안 남김 · 판정 불가 갈래에서 k · m 을 지움 · 구멍 날짜를 안 남김
#   ⑥ 판정 불가 목록: 새 사유 셋을 하나씩 목록에서 뺌(자료 구멍 날이 「판정된 방어」 가 되어 악화 · 정정 매도가 따라옴)
#   ⑦ 그 밖: 리포트 첫 줄이 첫 단계를 봄 · US 가 체결 단계에서 걸음 · 창 밖(W0 이하) 날까지 구멍으로 적음 · 리포트 등급별 날 수가 m 을 읽음
# 안 돌린 것: 직전 영업일 p = X 허용(p > X 만 거절) — 상한에 닿을 때까지 같은 날을 다시 부르는 고리라 판이 길어짐(「달력 비정상」 갈래는 ① 둘이 잼).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0)
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1i_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
TAIL = "\nM = [(mid, ops, need, desc) for mid, ops, need, desc in M]\n"
assert src.count("\nM = [\n") == 1 and src.count(TAIL) == 1 and src.count("a233-r1i-mut-") == 2, "구현자 하네스 모양이 바뀜"
assert "DISK_MIN_GB = 20.0" in src and "DISK_FLOOR_GB = 2.0" in src and "GC_BASE" in src, "디스크 문턱 · 판별 전용 캐시가 r1i 하네스에 없음 — 멈춤"
src = src.replace("a233-r1i-mut-", "a233-r1jmgr-mut-")
a = src.index("\nM = [\n")
b = src.index(TAIL) + len(TAIL)

WC, RG, GD, AD, VG, RJ = "window_check.go", "regime.go", "regime_index_guard.go", "account_day.go", "verify_gate.go", "report_r1j.go"
AUTH, USW = "TestR1jWindowAuthStopsTheRun", "TestR1jWindowUSWalksInTheSignalsStage"

P_VALID = "|| !officialValidDate(p) || p >= w.x {"
P_SESSION = "officialToSession(s.m, res.Day) == nil || "
P_AUTH = "\tif s.a.AuthStopped() {\n"
P_TRANS = "\tif officialTransientReasons[res.Reason] || res.Reason == officialReasonCallCap {\n"
VG_ASSIGN = "vm.days, vm.x, vm.gaps = in.Day.TradingDays, in.Day.X, in.Day.Gaps"
START = "w := windowCheck{x: prev.x, gaps: slices.Clone(prev.gaps)}"
PB_GATE = "\tif k := sigRegime.IndexGapCount; gapDowngrade(k) {\n"
PB_BIND = "\tif gapNote != \"\" && binding == \"regime_cap\" {\n"
RG_CONCAT = "\tif checkedFrom != \"\" {\n\t\tdays = slices.Concat(tradingDays, windowGaps)\n"
RG_RECENT = "\trecent := avail[n-ma20Days].date"
RG_XW0 = "\t\tr.CalendarCheckedFrom, r.WindowOldest = checkedFrom, w0\n"
RG_UNJ = "\tif code != \"\" {\n\t\tr.Regime, r.Reason, r.Code = RegimeDefense, code, code\n"
RG_REC = "r.IndexBarMalformed, r.IndexBarMissing, r.IndexGapCount = strings.Join(bad, \" \"), strings.Join(gap, \" \"), len(gap)"
UNJ2 = "\tReasonIndexWindowUnverified, ReasonIndexGapsOverLimit, ReasonIndexRecentGapsOverLimit}\n"
RJ_FIRST = "ls[len(ls)-1].in.Day.CalendarWindowEnd == windowEndNoAnswer"
RJ_COUNT = "gapGrade(l.acc.Ledger.Progress[m].Regime.IndexGapCount, \"\")"
WALKS = "\treturn day == s.day && (s.m == MarketKR || stage == stageSignals)\n"
W_APPEND = "\t\tif p > w0 && !have[p] {\n"

MGR_M = [
    ("Q01", [(WC, P_VALID, "|| p >= w.x {")], [], "①: 직전 영업일이 날짜가 아니어도 걸음(빈 값이면 X 가 빈 값이 되어 「검사 안 함」 으로 열림)"),
    ("Q02", [(WC, P_SESSION, "")], [], "①: 정규장 창이 깨진 달력 응답을 영업일로 받아들이고 걸음"),
    ("Q03", [(WC, P_AUTH, "\tif false && s.a.AuthStopped() {\n")], [AUTH], "②: 창 확인 중 인증 실패를 실행 정지로 안 봄"),
    ("Q04", [(WC, P_TRANS, "\tif officialTransientReasons[res.Reason] {\n")], [], "②: 호출 상한 응답을 일시 실패로 안 봄(달력 비정상으로 흘림)"),
    ("Q05", [(VG, VG_ASSIGN, "vm.days, vm.x, vm.gaps = in.Day.TradingDays, in.Day.X, nil")], [], "③: 검증이 저장된 구멍을 공급자에 안 돌려줌(다음 실행에서 k 가 줄어듦)"),
    ("Q06", [(WC, START, "w := windowCheck{x: prev.x}")], [], "③: 공급자가 시작할 때 저장된 구멍을 버림"),
    ("Q07", [(AD, PB_GATE, "\tif k := c.regime.IndexGapCount; gapDowngrade(k) {\n")], [], "④: 하향이 신호 날이 아니라 체결 날 국면의 k 를 읽음"),
    ("Q08", [(AD, PB_BIND, "\tif gapNote != \"\" {\n")], [], "④: 다른 제약이 묶었는데도 gap_regime_cap 으로 적음"),
    ("Q09", [(RG, RG_CONCAT, "\tif true {\n\t\tdays = slices.Concat(tradingDays, windowGaps)\n")], [], "⑤: X 가 빈 값(검사 안 함)인데 창 확인 구멍을 읽음"),
    ("Q10", [(RG, RG_RECENT, "\trecent := avail[n-ma20Days-1].date")], [], "⑤: m 구간을 한 봉 넓힘(21봉)"),
    ("Q11", [(RG, RG_XW0, "")], [], "⑤: 미완료 판정에 X · W0 를 안 남김(어디까지 확인했는지 기록 없음)"),
    ("Q12", [(RG, RG_UNJ, RG_UNJ + "\t\tr.IndexGapCount, r.IndexRecentGapCount = 0, 0\n")], [], "⑤: 판정 불가 갈래에서 k · m 기록을 지움"),
    ("Q13a", [(GD, UNJ2, "\tReasonIndexGapsOverLimit, ReasonIndexRecentGapsOverLimit}\n")], [], "⑥: 판정 불가 목록에서 index_window_unverified 뺌"),
    ("Q13b", [(GD, UNJ2, "\tReasonIndexWindowUnverified, ReasonIndexRecentGapsOverLimit}\n")], [], "⑥: 판정 불가 목록에서 index_gaps_over_limit 뺌"),
    ("Q13c", [(GD, UNJ2, "\tReasonIndexWindowUnverified, ReasonIndexGapsOverLimit}\n")], [], "⑥: 판정 불가 목록에서 index_recent_gaps_over_limit 뺌"),
    ("Q14", [(RJ, RJ_FIRST, "ls[0].in.Day.CalendarWindowEnd == windowEndNoAnswer")], [], "⑦: 리포트 첫 줄이 마지막이 아니라 첫 단계의 창 끝 물음을 봄"),
    ("Q15", [(WC, WALKS, "\treturn day == s.day\n")], [USW], "⑦: US 가 체결 단계에서 걸음(신호 단계의 호출 한도를 먼저 씀)"),
    ("Q17", [(WC, W_APPEND, "\t\tif !have[p] {\n")], [], "⑦: 창 밖(W0 이하) 날까지 구멍으로 적음"),
    ("Q22", [(RJ, RJ_COUNT, "gapGrade(l.acc.Ledger.Progress[m].Regime.IndexRecentGapCount, \"\")")], [], "⑦: 리포트 등급별 날 수가 k 가 아니라 m 을 읽음"),
    ("Q23", [(RG, RG_REC, "r.IndexBarMalformed, r.IndexBarMissing, r.IndexGapCount = strings.Join(bad, \" \"), \"\", len(gap)")], [], "⑤: 구멍 날짜를 기록에 안 남김(k 만 남음)"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1j_mgr_mut", "MGR_M": MGR_M})
