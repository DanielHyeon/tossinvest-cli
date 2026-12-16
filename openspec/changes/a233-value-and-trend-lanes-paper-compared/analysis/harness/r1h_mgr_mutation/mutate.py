#!/usr/bin/env python3
# a233 r1h(일봉 `고가 < 저가` 가드 · 리포트 수리 셋) Manager 독립 변이 — 구현자 r1h_mutation 과 다른 축.
# 틀은 구현자 r1h_mutation/mutate.py 를 그대로 읽어 변이 목록(M)과 사본 접두만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT).
# 축: ① 가드가 넓어짐(시가 · 종가가 고저 밖 — 회신이 「첫 실호출 뒤에 정함」 이라 한 넓은 관계 넷) ② 가드가 봉 위치에 달림(첫 봉만 · 첫 봉 빼고)
#     ③ 오류 문구에서 날짜가 빠짐 ④ 결함 일봉 줄: 종목 축을 지움 · 늘 KR 을 읽음 · 0 일 때 「없음」 이 빠짐
#     ⑤ 선행 수익: 단계 표시의 날짜 · 표시 조건 · 목표 거래일 경계(<= → <, 목록 쪽 · 봉 쪽)
#     ⑥ 매매 단위 귀속: 닫힘을 잊음(구현자가 동등이라 한 것 — 측정) · 적용 불가 매매를 합에 넣음 · 묵은 필터 결과에 묶임 · 신호 단계 매수도 묶음 ·
#        배당 빠짐 · 끝 평가 빠짐 · 수수료 부호(매수 · 매도) ⑦ US 갭: 전부 판정 불가인 날을 「기록 없음」 과 섞음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1h_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("\nM = [\n") == 1 and src.count("a233-r1h-mut-") == 2, "구현자 하네스 모양이 바뀜"
src = src.replace("a233-r1h-mut-", "a233-r1hmgr-mut-")  # 구현자 판과 사본 접두를 가름(같은 워크트리의 낡은 사본 검사에 서로 안 걸리게)
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")

RU, RP = "rules.go", "report.go"
HBL, WIDE = "TestR1hParseSeriesHighBelowLow", "TestR1hDailyWideRelationNotChecked"
RLINE, FPT, FWD, USG = "TestR1hReportDailyInvalidLine", "TestR1hFilterContributionPerTrade", "TestR1hForwardReturnEarlierStage", "TestR1hUSGapNoRecord"

GUARD = "\t\tif d.high.Cmp(d.low) < 0 {\n"
GERR = "fmt.Errorf(\"a233: daily bar %s high %s below low %s\", date, b.High, b.Low)"
SEEN = "seen[[2]string{l.ref.day, e.Symbol}], syms[e.Symbol] = true, true"
LOOP = "\t\tfor _, l := range r.st[m] {\n\t\t\tfor _, e := range l.acc.Events {\n\t\t\t\tif e.Kind == EventSignalUnavailable && e.Reason == \"daily_invalid\" {"
NONE = "\t\tlist := \"없음\"\n\t\tif len(syms) > 0 {\n\t\t\tlist = strings.Join(sortedKeys(syms), \", \")\n\t\t}\n\t\treturn fmt.Sprintf(\"종목·날 %d"
MARK = "\t\t\tv += \" (\" + sig[i].ref.day + \" 단계)\""
WANT = "\t\t\tif d <= target {\n\t\t\t\twant = d\n"
LAST = "\t\t\tif s[j].date <= target {\n\t\t\t\tlast = &s[j]\n"
CLOSE = "\t\t\t} else if closed {\n\t\t\t\tdelete(open, t.Symbol)\n"
NA = "\t\t\tcase c.Status == FinStatusNotApplicable:\n\t\t\t\trw.excluded++\n\t\t\t\trw.exSym[p.symbol] = true\n"
FRESH = "\t\tif l.ref.stage == stageSignals {\n\t\t\torderFin = map[string]FinResult{}\n"
BIND = "if f, ok := orderFin[t.Symbol]; ok && l.ref.stage != stageSignals {"
DIV = "\t\t\tif e.Account == AccountB && e.Kind == EventDividend {\n\t\t\t\taddTo(e.Symbol"
ENDV = "\t\tfor _, sym := range sortedKeys(vals) {\n\t\t\taddTo(sym, vals[sym])\n\t\t}\n\t}\n\treturn out, rest\n"
FEES = "\t\t\t\taddTo(t.Symbol, new(big.Rat).Neg(add(amt, fee)))\n\t\t\t} else {\n\t\t\t\taddTo(t.Symbol, sub(amt, fee))\n\t\t\t}\n\t\t\tif closed, err"
NOREC = "\tif measured == 0 {\n\t\tb.WriteString(\"\\n- US 기록 없음\\n\")"


def wide(expr):
    return [("sub", RU, GUARD, "\t\tif d.high.Cmp(d.low) < 0 || " + expr + " {\n")]


MGR_M = [
    ("K1", wide("d.close.Cmp(d.low) < 0"), [WIDE], "가드가 넓어짐: 종가 < 저가도 결함"),
    ("K2", wide("d.close.Cmp(d.high) > 0"), [WIDE], "가드가 넓어짐: 종가 > 고가도 결함"),
    ("K3", wide("d.open.Cmp(d.low) < 0"), [WIDE], "가드가 넓어짐: 시가 < 저가도 결함"),
    ("K4", wide("d.open.Cmp(d.high) > 0"), [WIDE], "가드가 넓어짐: 시가 > 고가도 결함"),
    ("K5", [("sub", RU, GUARD, "\t\tif len(out) == 0 && d.high.Cmp(d.low) < 0 {\n")], [HBL], "가드가 첫 봉에만 걸림"),
    ("K5b", [("sub", RU, GUARD, "\t\tif len(out) > 0 && d.high.Cmp(d.low) < 0 {\n")], [HBL], "가드가 첫 봉을 건너뜀"),
    ("K6", [("sub", RU, GERR, "fmt.Errorf(\"a233: daily bar high %s below low %s\", b.High, b.Low)")], [HBL], "오류 문구에서 봉 날짜가 빠짐"),
    ("K7", [("sub", RP, SEEN, "seen[[2]string{l.ref.day, \"\"}], syms[e.Symbol] = true, true")], [RLINE], "결함 일봉 셈에서 종목 축을 지움(날 수만 셈)"),
    ("K8", [("sub", RP, LOOP, LOOP.replace("r.st[m]", "r.st[MarketKR]"))], [RLINE], "결함 일봉 셈이 시장과 무관하게 늘 KR 을 읽음"),
    ("K8b", [("sub", RP, NONE, NONE.replace("> 0", ">= 0"))], [RLINE], "0 일 때 「없음」 대신 빈 목록"),
    ("K9", [("sub", RP, MARK, MARK.replace("sig[i].ref.day", "sig[len(sig)-1].ref.day"))], [FWD], "단계 표시에 찾은 단계가 아니라 최신 단계 날짜를 적음"),
    ("K10", [("sub", RP, "\t\tif i != len(sig)-1 {\n\t\t\tv += ", "\t\tif i != 0 {\n\t\t\tv += ")], [FWD], "단계 표시 조건을 「가장 이른 단계가 아니면」 으로"),
    ("K11", [("sub", RP, WANT, WANT.replace("<=", "<"))], [FWD], "목표 거래일을 목표일 미만으로 잼(목록 쪽 경계)"),
    ("K11b", [("sub", RP, LAST, LAST.replace("<=", "<"))], [], "봉을 목표일 미만에서만 찾음(봉 쪽 경계)"),
    ("K12", [("sub", RP, CLOSE, "\t\t\t} else if closed {\n")], [], "매매가 닫혀도 열린 매매로 남김(구현자가 동등이라 한 것 — 측정)"),
    ("K13", [("sub", RP, NA, NA + "\t\t\t\trw.sum = add(rw.sum, p.sum)\n")], [FPT], "적용 불가로 뺀 매매의 손익도 그 항목 합에 더함"),
    ("K14", [("sub", RP, FRESH, "\t\tif l.ref.stage == stageSignals && orderFin == nil {\n\t\t\torderFin = map[string]FinResult{}\n")], [], "필터 결과 표를 신호 단계마다 새로 만들지 않음(묵은 결과에 묶임)"),
    ("K14b", [("sub", RP, BIND, "if f, ok := orderFin[t.Symbol]; ok {")], [], "신호 단계의 새 매수도 그 단계 결과에 묶음"),
    ("K16", [("sub", RP, DIV, DIV.replace("e.Kind == EventDividend {", "e.Kind == EventDividend && false {"))], [], "배당을 매매에 귀속하지 않음"),
    ("K17", [("sub", RP, ENDV, "\t\t_ = vals\n\t}\n\treturn out, rest\n")], [], "끝 평가액을 열린 매매에 귀속하지 않음"),
    ("K18", [("sub", RP, FEES, FEES.replace("Neg(add(amt, fee))", "Neg(sub(amt, fee))"))], [], "매수 수수료 부호를 뒤집음"),
    ("K18b", [("sub", RP, FEES, FEES.replace("sub(amt, fee))\n\t\t\t}", "add(amt, fee))\n\t\t\t}"))], [], "매도 수수료 부호를 뒤집음"),
    ("K15", [("sub", RP, NOREC, NOREC.replace("measured == 0 {", "measured == 0 || measured == unavailable {"))], [USG], "잰 날이 전부 판정 불가이면 「US 기록 없음」 으로 섞음"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1h_mgr_mut", "MGR_M": MGR_M})
