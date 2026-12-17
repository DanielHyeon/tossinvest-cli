#!/usr/bin/env python3
# a233 r1i(검증 진입 조건 · 지수 봉 가드 · 직전 영업일 사슬) Manager 독립 변이 — 구현자 r1i_mutation 과 다른 축.
# 틀은 구현자 r1i_mutation/mutate.py 를 그대로 읽어 변이 목록(M)과 사본 접두만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT).
# 축: ① 사슬의 끝점 L 을 잘못 고름(첫 단계 날) · L = D 재실행 갈래 · 사슬이 받은 달력을 안 담아 둠 · 사슬이 늘 KR 달력을 부름 ·
#        거절 문구에서 「어느 날 · 왜」 가 빠짐 · 단계 없는 첫 실행에서는 직전 영업일 검사를 건너뜀
#     ② 검증 결과를 다른 시장 것으로 넘김(US 실행에 KR 의 L · 목록) · 저장 목록을 마지막이 아니라 첫 단계에서 읽음
#     ③ 검증: run 진입에서 지금 판을 안 넘김 · 불일치 목록이 처음 갈린 파일만 · 값 글자 상한 없음 · 제안 폴더가 상태 폴더 안
#     ④ 지수 봉 가드: 날짜 칸 둘을 맞바꿈 · 둘 다일 때 구멍 날짜를 버림 · 창을 asOf 뒤 봉까지(룩어헤드)
#     ⑤ 리포트 줄: 체결 단계를 셈 · 두 코드 순서 맞바꿈 · 0 일 때 안 적음 · 늘 KR 국면을 읽음
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1i_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("\nM = [\n") == 1 and src.count("a233-r1i-mut-") == 2, "구현자 하네스 모양이 바뀜"
src = src.replace("a233-r1i-mut-", "a233-r1imgr-mut-")  # 구현자 판과 사본 접두를 가름(같은 워크트리의 낡은 사본 검사에 서로 안 걸리게)
a = src.index("\nM = [\n")
# r1i6 부터 구현자 하네스는 M 을 두 덩이(M = [...] · M += [...])로 적고 끝에 정리 줄을 둠 — 그 줄까지 통째로 바꿔 끼움(둘째 덩이가 Manager 목록에 붙지 않게).
TAIL = "\nM = [(mid, ops, need, desc) for mid, ops, need, desc in M]\n"
b = src.index(TAIL) + len(TAIL) if TAIL in src else src.index("\n]\n", a) + len("\n]\n")

VG, RC, SO, RG, RR = "verify_gate.go", "run_cmd.go", "supply_official.go", "regime.go", "report_r1i.go"
REASONS, CAP, REFUSE = "TestR1iVerifyReasonsAndList", "TestR1iDiffListCap", "TestR1iRunRefusesBeforeOpening"
GUARD, RLINE = "TestR1iRegimeIndexGuard", "TestR1iIndexDefectReportLine"
REJ, CALLS, HOLE = "TestR1iChainRejects", "TestR1iChainListAndCalls", "TestR1iChainHoleIsIndexBarMissingOnRun"
# 「시장을 섞어도 모른다」 한 계열(N4 · N14 · N40)은 한 시험 묶음이 잡아야 함(사람 지시 2026-12-17 12:55) — 그 시험이 생기기 전 트리에서는 이 셋이 생존 · 지정 시험 밖으로 나옴.
MIX = "TestR1iMarketsNotMixed"

LAST = "\t\tlast = prev.refs[n-1].day\n"
SHORT = "\t\tif last == \"\" || last >= s.day {\n"
KEEP = "\t\ts.sessions[p], s.cals[p] = res.Day, sd // 그날 단계를 메울 때 다시 부르지 않음(calendar 가 이 값을 씀)\n"
CALL = "\t\tres, err := s.a.Calendar(s.ctx, string(s.m), p)\n"
WHY = "fmt.Errorf(\"a233: %s %s %s: %s — 그 시장 그날 실행 오류, 아무것도 안 씀\", s.m, s.day, tradingDaysUndecidable, fmt.Sprintf(why, args...))"
P1CHK = "\t\tif !officialValidDate(p) || p >= cur {\n"
PASS = "newOfficialSupplier(context.Background(), a, rec, m, state, day, vs[m])"
ENTRY = "\tvs, _, err := verifyState(state, &stamp)\n"
LASTIN = "\t\t\tprev, lastIn = next, stored[0]\n"
ROWS = "\tfor i := first; i < len(stateFiles); i++ {\n\t\tif !bytes.Equal(got[i], stored[i]) {\n\t\t\trows = append(rows,"
VCAP = "\tif r := []rune(s); len(r) > stateDiffValueMax {\n"
SIB = "\treturn filepath.Join(filepath.Dir(clean), filepath.Base(clean)+\"-rules-\"+cur.Edition)\n"
DATES = "\t\tr.IndexBarMalformed, r.IndexBarMissing = strings.Join(bad, \" \"), strings.Join(gap, \" \")\n"
WIN = "indexBarDefects(avail[n-ma200Days:], tradingDays)"
STG = "\t\tfor _, l := range r.stages(m, stageSignals) {\n\t\t\tif c := l.acc.Ledger.Progress[m].Regime.Code; c == ReasonIndexBarMissing"
# r1i6(6번 겹친 날 수리)가 리포트 줄의 셈 꼴을 바꿈 — 그 트리에서는 같은 뜻의 새 앵커를 씀(N23 단계 종류 · N40 시장).
NEW_RR = "g := l.acc.Ledger.Progress[m].Regime" in open(os.path.join(ROOT, "tools/a233-lane-paper-compare", RR), encoding="utf-8").read()
STG23 = ("\t\tfor _, l := range r.stages(m, stageSignals) {\n", "\t\tfor _, l := range r.stages(m, StageFills) {\n") if NEW_RR else (STG, STG.replace("stageSignals", "StageFills"))
STG40 = ("\t\t\tg := l.acc.Ledger.Progress[m].Regime\n", "\t\t\tg := l.acc.Ledger.Progress[MarketKR].Regime\n") if NEW_RR else (STG, STG.replace("Progress[m]", "Progress[MarketKR]"))
ORDER = "\t\tfor _, c := range []string{ReasonIndexBarMissing, ReasonIndexBarMalformed} {\n"
ZERO = "\t\t\ts := fmt.Sprintf(\"%s %d일\", c, len(days[c]))\n"

MGR_M = [
    ("N1", [(SO, LAST, "\t\tlast = prev.refs[0].day\n")], [CALLS], "사슬의 끝점 L 을 마지막이 아니라 첫 단계의 날로 잡음"),
    ("N2", [(SO, SHORT, "\t\tif last == \"\" || last > s.day {\n")], [CALLS], "L = D(같은 날 이어 실행)를 「P1 만」 갈래에서 뺌"),
    ("N3", [(SO, KEEP, "")], [CALLS], "사슬이 받은 지난 날 달력을 담아 두지 않음(메울 때 다시 부름 · 호출 수)"),
    ("N4", [(SO, CALL, "\t\tres, err := s.a.Calendar(s.ctx, string(MarketKR), p)\n")], [MIX], "사슬이 시장과 무관하게 늘 KR 달력을 부름"),
    ("N7", [(SO, WHY, "fmt.Errorf(\"a233: %s %s %s — 그 시장 그날 실행 오류, 아무것도 안 씀\", s.m, s.day, tradingDaysUndecidable)")], [REJ], "거절 문구에서 「어느 날 · 왜」 가 빠짐"),
    ("N43", [(SO, P1CHK, "\t\tif last != \"\" && (!officialValidDate(p) || p >= cur) {\n")], [REJ], "단계 없는 첫 실행에서는 직전 영업일 검사를 건너뜀"),
    ("N14", [(RC, PASS, PASS.replace("vs[m]", "vs[MarketKR]"))], [MIX], "run 이 공급자에 늘 KR 의 검증 결과(L · 저장 목록)를 넘김"),
    ("N11", [(VG, LASTIN, "\t\t\tprev = next\n\t\t\tif lastIn == nil {\n\t\t\t\tlastIn = stored[0]\n\t\t\t}\n")], [HOLE], "저장 목록을 마지막 단계가 아니라 첫 단계에서 읽음"),
    ("N30", [(RC, ENTRY, "\tvs, _, err := verifyState(state, nil)\n\t_ = stamp\n")], [REFUSE], "run 진입 검증이 지금 판을 안 넘김(다른 판 단계가 손상으로 보임)"),
    ("N29", [(VG, ROWS, ROWS.replace("i < len(stateFiles)", "i < first+1"))], [REASONS], "불일치 목록이 처음 갈린 파일만 담음(뒤 파일의 항목이 빠짐)"),
    ("N28", [(VG, VCAP, "\tif r := []rune(s); len(r) > stateDiffValueMax*1000 {\n")], [CAP], "불일치 목록 값 글자 상한이 사실상 없음"),
    ("N33", [(VG, SIB, "\treturn filepath.Join(clean, \"rules-\"+cur.Edition)\n")], [REFUSE], "제안하는 새 폴더가 옆이 아니라 지금 상태 폴더 안"),
    ("N19", [(RG, DATES, "\t\tr.IndexBarMalformed, r.IndexBarMissing = strings.Join(gap, \" \"), strings.Join(bad, \" \")\n")], [GUARD], "날짜 칸 둘을 맞바꿈"),
    ("N21", [(RG, DATES, DATES + "\t\tif len(bad) > 0 {\n\t\t\tr.IndexBarMissing = \"\"\n\t\t}\n")], [GUARD], "둘 다일 때 구멍 날짜를 버림"),
    ("N36", [(RG, WIN, "indexBarDefects(dc[len(dc)-ma200Days:], tradingDays)")], [GUARD], "가드 창을 asOf 뒤 봉까지 포함한 마지막 200봉으로(룩어헤드)"),
    ("N23", [(RR, STG23[0], STG23[1])], [RLINE], "리포트 줄이 신호 단계가 아니라 체결 단계를 셈"),
    ("N24", [(RR, ORDER, "\t\tfor _, c := range []string{ReasonIndexBarMalformed, ReasonIndexBarMissing} {\n")], [RLINE], "리포트 줄의 두 코드 순서를 맞바꿈"),
    ("N26", [(RR, ZERO, "\t\t\tif len(days[c]) == 0 {\n\t\t\t\tcontinue\n\t\t\t}\n" + ZERO)], [RLINE], "0 일인 코드를 줄에 안 적음"),
    ("N40", [(RR, STG40[0], STG40[1])], [MIX], "리포트 줄이 시장과 무관하게 늘 KR 국면을 읽음"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1i_mgr_mut", "MGR_M": MGR_M})
