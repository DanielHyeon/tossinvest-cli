#!/usr/bin/env python3
"""US 갭 프록시 교체(ONEQ → QQQ, 국면은 ONEQ 유지 — tasks 5.2, design D10 180)의 변이 목록.

쓰는 법: python3 -I mutate_gap_proxy.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
목록은 구현과 시험이 끝난 뒤 Manager 가 정했다(시험 전에 정한 목록이 아니다 — 구현자는 이 목록을 보지 않았다).
G20 · G21 은 적대 리뷰 뒤에 더했고 G22 · G23 은 need 가 빈 측정이다(지금은 같은 값이라 살아남는 것이 기대).
변이마다 도구 시험 전체를 돌리고(좁히지 않음), 틀의 대조군이 앞뒤로 TestA166WiringCensus 도 돌린다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

SUP = "supply_official.go"
REP = "report.go"
FILL = "fill.go"
RULES = "rules_dump.go"

T_READ = ["TestGapProxyUSReadsQQQMinutes"]
T_NOFB = ["TestGapProxyUSDoesNotFallBackToONEQ"]
T_KEEP = ["TestGapProxyUSUndecidableDayKeepsSymbol"]
T_KR = ["TestGapProxyKRStaysKOSPI"]
T_OLD = ["TestGapProxyOldStageBytesKept"]
T_REC = ["TestGapProxySymbolIsRecordOnly"]
T_SPLIT = ["TestGapProxyReportSplitsBySymbol"]
T_LIMIT = ["TestGapProxyReportLimitText"]
T_MIRROR = ["TestGapProxyRulesMirror"]

TABLE = '}{MarketKR: {true, "KOSPI", "KOSPI"}, MarketUS: {false, "ONEQ", "QQQ"}}'
NEWF = "\tf := MinuteFills{Cal: cal, Stocks: map[string][]Bar{}, IndexSymbol: ix.gap}\n"
OPEN = "\tif cal != nil && !cal.Holiday {\n"
FETCH = "\t\tif f.Index, err = s.minute(day, ix.gap, ix.index); err != nil {\n"
TAG = '\tIndexSymbol string `json:"IndexSymbol,omitempty"`\n'
BEFORE = 'const reportGapSymbolBefore = "ONEQ"'
SYM = "\t\tsymbol := l.in.Fills.IndexSymbol\n"
MEAS = "\t\tst.measured++\n"
UNAV = "\t\t\tst.unavailable++\n"
ROW = "show(g.AlphaMin, &st.alphas), show(g.BetaMin, &st.betas), verdict)"
MIRROR = '{"USD", supplyIndex[MarketUS].gap}'
USGAP = "\treturn USProxyGap(cal, f.Index)\n"

r4.M = [
    ("G1", "tool", SUP, TABLE, TABLE.replace('"ONEQ", "QQQ"', '"ONEQ", "ONEQ"'), T_READ, "갭 종목을 ONEQ 로 되돌림(교체 전 동작)"),
    ("G2", "tool", SUP, TABLE, TABLE.replace('"ONEQ", "QQQ"', '"QQQ", "QQQ"'), T_READ, "국면 지수까지 QQQ 로 바꿈(국면 일봉 · 거래일 목록이 QQQ 로 샘)"),
    ("G3", "tool", SUP, FETCH, FETCH.replace("ix.gap", "ix.symbol"), T_READ, "체결 단계가 분봉을 국면 지수(ONEQ)로 받음 — 기록은 QQQ"),
    ("G4", "tool", SUP, NEWF, NEWF.replace("ix.gap", "ix.symbol"), T_READ, "분봉은 QQQ 로 받고 기록만 ONEQ 로 적음"),
    ("G5", "tool", SUP, NEWF, NEWF.replace(", IndexSymbol: ix.gap", ""), T_READ, "프록시 종목을 적지 않음(새 단계가 리포트에 ONEQ 로 보임)"),
    ("G6", "tool", SUP, NEWF + "\t// 달력이 없거나 휴장이면 모든 가격 판정이 판정 불가라 1분봉을 받지 않음(호출 절약).\n" + OPEN,
     NEWF.replace(", IndexSymbol: ix.gap", "") + "\t// 달력이 없거나 휴장이면 모든 가격 판정이 판정 불가라 1분봉을 받지 않음(호출 절약).\n" + OPEN + "\t\tf.IndexSymbol = ix.gap\n",
     T_KEEP, "분봉을 요청한 날에만 종목을 적음(휴장 · 달력 없음 날이 ONEQ 로 보임 — 첫 구현의 동작)"),
    ("G7", "tool", SUP, FETCH,
     "\t\tif f.Index, err = s.minute(day, ix.gap, ix.index); err == nil && f.Index == nil {\n\t\t\tf.Index, err = s.minute(day, ix.symbol, ix.index)\n\t\t}\n\t\tif err != nil {\n",
     T_NOFB, "QQQ 를 못 받으면 ONEQ 로 대신함(설계가 금지한 갈래)"),
    ("G8", "tool", SUP, TABLE, TABLE.replace('"KOSPI", "KOSPI"', '"KOSPI", "QQQ"'), T_KR, "KR 갭 지수를 바꿈"),
    ("G9", "tool", FILL, TAG, TAG.replace(",omitempty", ""), T_OLD, "omitempty 를 뺌(칸 없는 옛 입력을 다시 쓰면 바이트가 달라짐)"),
    ("G10", "tool", FILL, USGAP,
     "\tif f.IndexSymbol == \"\" {\n\t\treturn GapResult{Status: StatusUnavailable, Reason: ReasonMinuteUnavailable}, nil\n\t}\n" + USGAP,
     T_REC, "갭 판정이 기록 칸을 읽음(칸 없는 옛 단계가 판정 불가로 바뀜)"),
    ("G11", "tool", REP, BEFORE, BEFORE.replace('"ONEQ"', '"QQQ"'), T_SPLIT, "칸 없는 옛 단계를 QQQ 로 읽음"),
    ("G12", "tool", REP, SYM, '\t\tsymbol := ""\n', T_SPLIT, "리포트가 기록 칸을 읽지 않음(모든 날이 ONEQ)"),
    ("G13", "tool", REP, MEAS, "\t\tstats[order[0]].measured++\n", T_SPLIT, "잰 날 수를 첫 프록시에 몰아 셈"),
    ("G14", "tool", REP, UNAV, "\t\t\tstats[order[0]].unavailable++\n", T_SPLIT, "판정 불가 일수를 첫 프록시에 몰아 셈"),
    ("G15", "tool", REP, ROW, ROW.replace("&st.alphas", "&stats[order[0]].alphas"), T_SPLIT, "α 분포를 첫 프록시에 섞음"),
    ("G16", "tool", REP, ROW, ROW.replace("&st.betas", "&stats[order[0]].betas"), T_SPLIT, "β 분포를 첫 프록시에 섞음"),
    ("G17", "tool", REP, " · QQQ 와 ONEQ 의 갭 크기 차이 미실측", "", T_LIMIT, "한계 머리말에서 「갭 크기 차이 미실측」 을 뺌(사람이 남기라고 한 줄)"),
    ("G18", "tool", RULES, MIRROR, MIRROR.replace(".gap", ".symbol"), T_MIRROR, "거울의 갭 지수 값을 국면 지수에서 읽음(거울이 ONEQ 로 적힘)"),
    ("G19", "tool", RULES, 'const rulesMirrorEdition = "2026-12-25b"', 'const rulesMirrorEdition = "2026-12-25"', ["TestRulesPastEditionFilesKept"], "판 글자를 앞 판으로 되돌림"),
    # G20 · G21 은 적대 리뷰가 「살아남는다」 고 짚은 변이 둘이다(둘 다 IndexSymbol 은 QQQ 인데 봉만 ONEQ 가 됨). 시험을 더한 뒤 목록에 넣었다.
    ("G20", "tool", SUP, FETCH,
     "\t\tgapSym := ix.gap\n\t\tif day != s.day {\n\t\t\tgapSym = ix.symbol\n\t\t}\n\t\tif f.Index, err = s.minute(day, gapSym, ix.index); err != nil {\n",
     ["TestGapProxyUSBackfilledDayReadsQQQ"], "지난 날을 메우는 체결 단계만 ONEQ 로 받음(리뷰 변이 a)"),
    ("G21", "tool", SUP, FETCH + "\t\t\treturn err\n\t\t}\n",
     FETCH + "\t\t\treturn err\n\t\t}\n\t\tif g, _ := f.IndexGap(); f.Index != nil && g.Status != StatusOK {\n\t\t\tif f.Index, err = s.minute(day, ix.symbol, ix.index); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t}\n",
     ["TestGapProxyUSSparseQQQStaysUndecidable"], "QQQ 봉이 왔지만 판정 불가인 날 ONEQ 로 다시 받음(리뷰 변이 b)"),
    # G22 · G23 은 need 가 빈 「측정」 이다: 지금은 두 값이 같아 행동이 같다(살아남는 것이 기대 — 리뷰의 「못 잡는 변이」 3 · 4).
    # G22 는 국면 지수를 바꾸는 날에야 틀리고(const 선언이 지킴), G23 은 KR 의 국면 지수와 갭 지수가 갈리는 날에야 틀린다.
    ("G22", "tool", REP, BEFORE, "var reportGapSymbolBefore = supplyIndex[MarketUS].symbol", [], "옛 단계 프록시 이름을 지금의 국면 지수에서 읽음 — 지금은 둘 다 ONEQ(측정)"),
    ("G23", "tool", RULES, '{"KRW", supplyIndex[MarketKR].gap}', '{"KRW", supplyIndex[MarketKR].symbol}', [], "거울의 KRW 갭 지수를 국면 지수에서 읽음 — 지금은 둘 다 KOSPI(측정)"),
]
r4.M += [(m[0] + "c", "census-pass", *m[2:5], "", m[6] + " — census") for m in r4.M]

if __name__ == "__main__":
    r4.main()
