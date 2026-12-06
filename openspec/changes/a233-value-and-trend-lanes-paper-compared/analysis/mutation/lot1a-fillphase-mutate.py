#!/usr/bin/env python3
"""a233 로트 1a 재작업(체결 단계 한 타임라인 · 국면 축소 목표 · 데이터 결손 · 시장별 종가 출처) 변이 하네스.

옛 하네스 lot1a-mutate.sh 의 mx01–mx40 을 그 파일의 LIST 에서 그대로 읽고(재작업으로 옮겨진 원문만 아래 ANCHOR 로 다시 심음),
재작업 변이 mxF* · 후속 수리 mxM* · 후속 B(분봉 결함 · 지연 손절) mxB* 를 더함. 변이마다: 원본 백업 → 바꿈(원문이 정확히 한 번 있어야 함) → 패키지 시험 전체 → 원본 바이트 복원 → sha256 대조.
git 으로 되돌리지 않음. 무변이 대조군이 GREEN 이 아니면 멈춤.
판정: CAUGHT = 시험 실패 줄 있음 · INVALID = 빌드 실패 또는 실패 줄 없는 비정상 종료(닿지 않음) · SURVIVED = 시험 통과.
사용: python3 lot1a-fillphase-mutate.py <스크래치 디렉터리>   (저장소 루트는 git 으로 유도)
"""
import hashlib
import pathlib
import re
import shutil
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.check_output(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"], text=True).strip())
PKG = ROOT / "tools/a233-lane-paper-compare"
SCRATCH = pathlib.Path(sys.argv[1])


def sub(old, new):
    """원문 old 를 정확히 한 번 new 로 바꾸는 변이."""
    def f(text):
        n = text.count(old)
        if n != 1:
            raise ValueError(f"원문 {n}회: {old!r}")
        return text.replace(old, new)
    return f


# 옛 원문이 재작업으로 옮겨진 변이의 새 원문(뜻은 같음). mx13(기존 보유분 추가는 진입일 청산 재판정 안 함)은 한 타임라인으로
# 개념이 없어져 은퇴하고 mxF05(매수 봉 즉시 청산 판정)가 그 자리를 잼.
ANCHOR = {
    "mx06-stop-ignores-gap-open": ("account.go", "\tif bar.open.Cmp(stop) < 0 {", "\tif false {"),
    "mx07-stop-strict": ("account.go", "\tif bar.low.Cmp(stop) > 0 {", "\tif bar.low.Cmp(stop) >= 0 {"),
    "mx08-b-step-sells-all": ("account.go",
                              "\t\tqty := ceilTo(quo(mustRat(a.Positions[j].Qty), big.NewRat(int64(laneBSteps-k+1), 1)), qtyUnit[m])",
                              "\t\tqty := mustRat(a.Positions[j].Qty)"),
    "mx09-held-entry-carried": ("account_day.go", "\t\t\tlog.event(a, m, o.Symbol, EventHeld, out.Reason, \"\")",
                                "\t\t\ta.Orders = append(a.Orders, o); log.event(a, m, o.Symbol, EventHeld, out.Reason, \"\")"),
    "mx17-phase-order-unchecked": ("account_day.go", "\tif pr.Date != in.Date || pr.Stage != StageFills {", "\tif false {"),
    "mx29-target-half-repeats": ("account.go", "if p.TargetHit || p.Target == \"\" ||", "if p.Target == \"\" ||"),
    "mx32-position-closed-unchecked": ("account_day.go", "!pb.o.New && !h {", "false && !h {"),
    "mx34-worsened-ge": ("account_day.go", "regimeRank[r.Regime] > regimeRank[lastJudged.Regime]",
                         "regimeRank[r.Regime] >= regimeRank[lastJudged.Regime]"),
    "mx38-entry-exit-unavailable-unrecorded": ("account_day.go",
                                               "log.event(a, m, pb.o.Symbol, EventExitUnavailable, why, \"\") // 신규 진입분",
                                               "_ = why // 신규 진입분"),
    # newDayCtx 반환값이 둘로 줄어 옛 치환(return nil, nil, …)은 빌드 실패(INVALID) — 같은 뜻을 두 값 반환으로 다시 심음.
    "mx40-nonheld-defect-hard": ("account_day.go", "c.invalid[sym] = fmt.Sprintf(\"daily %s: %v\", sym, err)",
                                 "return nil, fmt.Errorf(\"a233: daily %s: %w\", sym, err)"),
}
RETIRED = {"mx13-adds-rerun-exits": "한 타임라인으로 개념 소멸(기존 보유분 추가도 다음 봉부터 새 평단으로 잼) — mxF05 가 대신 잼"}


def old_list():
    """lot1a-mutate.sh 의 LIST 를 읽음(id ¦ 파일 ¦ 원문 ¦ 치환)."""
    text = (HERE / "lot1a-mutate.sh").read_text()
    body = text.split("<<'LIST'\n", 1)[1].split("\nLIST\n", 1)[0]
    out = []
    for line in body.splitlines():
        if not line or line.startswith("#"):
            continue
        mid, rest = line.split(" ¦ ", 1)
        fname, rest = rest.split(" ¦ ", 1)
        old, new = rest.split(" ¦ ", 1)
        if mid in RETIRED:
            out.append((mid, fname, None, RETIRED[mid]))
            continue
        if mid in ANCHOR:
            fname, old, new = ANCHOR[mid]
        out.append((mid, fname, sub(old, new), f"{old.strip()!r} → {new.strip()!r}"))
    return out


# 체결 단계 이름표 루프의 세 칸(① 손절 · ② 매도 · ③ 매수) 블록을 잘라 순서를 바꾸는 변이.
SLOT1, SLOT2, SLOT3 = "\t\t// ① 손절(전 종목)", "\t\t// ② 매도", "\t\t// ③ 매수\n"
LOOP_END = "\t}\n\tfor sym := range sells {"


def reorder(order):
    def f(text):
        i1, i2, i3 = text.index(SLOT1), text.index(SLOT2), text.index(SLOT3)
        end = text.index(LOOP_END, i3)
        blocks = {1: text[i1:i2], 2: text[i2:i3], 3: text[i3:end]}
        return text[:i1] + "".join(blocks[k] for k in order) + text[end:]
    return f


NEW = [
    ("mxF01-buy-before-stop", "account_day.go", reorder((3, 1, 2)), "같은 이름표에서 ③ 매수를 ① 손절 앞에"),
    ("mxF02-sell-after-buy", "account_day.go", reorder((1, 3, 2)), "같은 이름표에서 ② 매도를 ③ 매수 뒤에"),
    ("mxF03-stop-after-sell", "account_day.go", reorder((2, 1, 3)), "같은 이름표에서 ① 손절을 ② 매도 뒤에"),
    ("mxF04-cap-uses-end-of-day-cash", "account_day.go", sub("\t\t\tif pb.min != mn {", "\t\t\tif mn != mins[len(mins)-1] {"),
     "매수 상한·현금 확인을 그날 마지막 이름표(모든 매도 뒤 현금)로"),
    ("mxF05-buy-bar-exit-judged", "account_day.go", sub(
        "\t\t\tif bought && pb.o.New {",
        "\t\t\tif bar, ok := at[pb.o.Symbol][mn]; ok && bought {\n"
        "\t\t\t\tif t, hit, _ := a.stopAt(m, pb.o.Symbol, bar, c.in.Date); hit {\n"
        "\t\t\t\t\tlog.trade(a, t)\n"
        "\t\t\t\t} else if ts, _ := a.takeProfitAt(m, pb.o.Symbol, bar); len(ts) > 0 {\n"
        "\t\t\t\t\tlog.trade(a, ts...)\n"
        "\t\t\t\t}\n"
        "\t\t\t}\n"
        "\t\t\tif bought && pb.o.New {"), "매수한 봉에서 바로 손절·익절 판정"),
    ("mxF06-signal-phase-fills", "account_day.go", sub(
        "\tlog.Signals = append(sigsA, sigsB...)",
        "\tfor i := range next.Accounts {\n"
        "\t\ta := &next.Accounts[i]\n"
        "\t\tfor _, p := range a.Positions {\n"
        "\t\t\tif px := c.marks[p.Symbol]; p.Market == m && px != nil {\n"
        "\t\t\t\tif t, err := a.sellFill(m, p.Symbol, ratio(\"1\"), fmtPrice(m, px), TradeOpenSell, \"mutant\", \"15:30\"); err == nil {\n"
        "\t\t\t\t\tlog.trade(a, t)\n"
        "\t\t\t\t}\n"
        "\t\t\t\tbreak\n"
        "\t\t\t}\n"
        "\t\t}\n"
        "\t}\n"
        "\tlog.Signals = append(sigsA, sigsB...)"), "신호 단계가 종가로 1주 체결을 만듦"),
    ("mxF07-unjudged-counts-as-worsening", "account_day.go", sub("\tif !c.unjudged && lastJudged.Regime != \"\" {",
                                                                 "\tif lastJudged.Regime != \"\" {"), "판정 불가일을 악화로 셈"),
    ("mxF08-worsening-vs-previous-day", "account_day.go", sub("c, err := newDayCtx(in, pr.LastJudged)", "c, err := newDayCtx(in, pr.Regime)"),
     "악화를 마지막 판정 국면이 아니라 전날 국면과 비교"),
    ("mxF09-reduce-ignores-reason-sells", "lanea.go", sub("\t\t\tafter.Sub(after, v)\n", ""), "축소가 사유 매도를 빼지 않음"),
    ("mxF10-us-close-source-confirmed", "regime.go", sub("\tMarketUS: \"종가 출처 미확정\",",
                                                         "\tMarketUS: \"KR 종목 일봉 = NXT 08:01 시가 ~ 20:00 종가 · KOSPI 지수 일봉 = 정규장(측정 2026-12-07)\","),
     "US 종가 출처 표지를 확정 문구로"),
    ("mxF11-a-unjudged-not-blocked", "lanea.go", sub("\t\tif c.unjudged {", "\t\tif false && c.unjudged {"), "판정 불가일 A 신규 허용"),
    ("mxF12-b-unjudged-not-blocked", "laneb.go", sub("\t\tif c.unjudged {", "\t\tif false && c.unjudged {"), "판정 불가일 B 신규 허용"),
    ("mxF13-reduce-event-missing", "lanea.go", sub("\t\tlog.event(a, m, \"\", EventRegimeReduce,", "\t\t_ = log.event\n\t\t_ = fmt.Sprint(m, \"\", EventRegimeReduce,"),
     "regime_reduce 이벤트 없음"),
    ("mxF14-fill-uses-day-bar", "account_day.go", sub("\t\t\t\tif d < in.Date {", "\t\t\t\tif d <= in.Date {"), "체결 단계 평가 가격에 D 일봉 사용"),
    ("mxF15-open-sell-not-carried", "account_day.go", sub("\ta.Orders = append(a.Orders, sortedSells(sells)...)\n\treturn nil\n}",
                                                         "\t_ = sortedSells\n\treturn nil\n}"), "분봉 없는 보유 종목의 시가 매도를 이월하지 않음"),
    ("mxF16-last-judged-follows-unjudged", "account_day.go", sub("\tif !c.unjudged {\n\t\tlastJudged = c.regime", "\tif true {\n\t\tlastJudged = c.regime"),
     "판정 불가일이 마지막 판정 국면을 바꿈"),
    ("mxF17-stop-uses-old-average", "account_day.go", sub("\t\t\tt, hit, err := a.stopAt(m, sym, bar, c.in.Date)",
                                                          "\t\t\tif pb := pend; len(pb) > 0 && pb[0].o.AveragingTranche > 0 && mn > pb[0].min {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tt, hit, err := a.stopAt(m, sym, bar, c.in.Date)"),
     "물타기 뒤 손절 판정을 건너뜀(새 평단 손절 미적용)"),
    # gstack 리뷰 1회차(Testing 전문가) 생존 변이 → 시험 추가 뒤 다시 잼
    ("mxF18-progress-regime-is-last-judged", "account_day.go",
     sub("Stage: StageDone, Regime: c.regime, LastJudged: lastJudged}", "Stage: StageDone, Regime: lastJudged, LastJudged: lastJudged}"),
     "하루 끝 Regime(다음 날 체결 상한)에 마지막 판정 국면을 적음"),
    ("mxF19-fill-cap-from-last-judged", "account_day.go", sub("a.fillDay(c, fills, marks, pr.Regime, idx, &log)", "a.fillDay(c, fills, marks, pr.LastJudged, idx, &log)"),
     "체결 상한을 마지막 판정 국면으로"),
    ("mxF20-unjudged-keeps-last-regime", "account_day.go",
     sub("\tc.unjudged = r.Code == ReasonMA200Unavailable || r.Code == ReasonRegimeBarStale\n",
         "\tc.unjudged = r.Code == ReasonMA200Unavailable || r.Code == ReasonRegimeBarStale\n\tif c.unjudged && lastJudged.Regime != \"\" {\n\t\tc.regime.Regime = lastJudged.Regime\n\t}\n"),
     "판정 불가일 국면을 방어 대신 마지막 판정 국면으로"),
    ("mxF21-marks-use-valid-day-bar", "account_day.go",
     sub("\t\t\ts, err := parseSeries(in.Market, keep)\n",
         "\t\t\ts, err := parseSeries(in.Market, keep)\n\t\t\tif all, e2 := parseSeries(in.Market, in.Daily[sym]); e2 == nil {\n\t\t\t\ts = all\n\t\t\t}\n"),
     "정상인 D 일봉이 있으면 D 종가로 평가(깨졌을 때만 D−1)"),
    ("mxF22-buys-symbol-desc", "account_day.go", sub("return pend[i].o.Symbol < pend[j].o.Symbol", "return pend[i].o.Symbol > pend[j].o.Symbol"),
     "③ 매수 칸 종목 내림차순"),
    ("mxF23-new-entry-keeps-stop-record", "account_day.go", sub("\t\t\t\ta.dropStops(m, pb.o.Symbol)\n", ""), "신규 진입이 옛 손절 기록을 지우지 않음"),
    ("mxF24-slots-symbol-desc", "account_day.go", sub("\tsort.Strings(syms)\n", "\tsort.Sort(sort.Reverse(sort.StringSlice(syms)))\n"),
     "①·② 칸 종목 내림차순"),
    ("mxF25-reduce-event-regime-cap", "lanea.go",
     sub("capRatio.FloatString(2), fmtMoney(m, b.exposure)", "ratio(RegimeCap(c.regime.Regime)).FloatString(2), fmtMoney(m, b.exposure)"),
     "regime_reduce 기록의 cap 을 laneACap 대신 RegimeCap 으로"),
    # 후속 수리(Manager 지시 2026-12-07): 보유·대기 종목 일봉 없음 = 하드 오류
    ("mxM1-fill-missing-daily-guard-removed", "account_day.go",
     sub("if n == 0 {\n\t\t\t\treturn nil, fmt.Errorf(\"a233: %s fill phase",
         "if n == 0 {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tif false {\n\t\t\t\treturn nil, fmt.Errorf(\"a233: %s fill phase"),
     "체결 단계 일봉 없음 가드 삭제(조용히 건너뜀)"),
    ("mxM2-signal-missing-daily-guard-removed", "account_day.go", sub("if len(c.series[sym]) == 0 {", "if false {"),
     "신호 단계 일봉 없음 가드 삭제"),
    ("mxM3-fill-guard-held-only", "account_day.go",
     sub("for _, sym := range a.symbols(in.Market) {",
         "for _, p := range a.Positions {\n\t\t\tsym := p.Symbol\n\t\t\tif p.Market != in.Market {\n\t\t\t\tcontinue\n\t\t\t}"),
     "체결 단계 가드가 보유만 보고 대기 주문 종목을 뺌"),
    ("mxM4-signal-guard-widened-to-candidates", "account_day.go",
     sub("\tfor _, a := range prev.Accounts {\n\t\tfor _, sym := range a.symbols(m) {",
         "\tfor _, cd := range in.CandidatesA {\n\t\tif len(c.series[cd.Symbol]) == 0 {\n\t\t\treturn Ledger{}, DayLog{}, fmt.Errorf(\"a233: mutant candidate %s\", cd.Symbol)\n\t\t}\n\t}\n"
         "\tfor _, a := range prev.Accounts {\n\t\tfor _, sym := range a.symbols(m) {"),
     "신호 단계 가드를 후보 종목까지 넓힘(정상 입력 거절)"),
    # Manager 사본 변이 f5~f8(2026-12-07, 898d93159 에서 SURVIVED 4) — 시험 보강 뒤 같은 변이를 이 하네스로 다시 잼
    ("mxM5-laneA-equity-unavailable-nil", "lanea.go",
     sub("\t\treturn fmt.Errorf(\"a233: %s account %s: equity unavailable (a held symbol has no mark)\", m, a.ID)\n",
         "\t\t_ = fmt.Errorf\n\t\treturn nil\n"),
     "(Manager f5) laneASignals 평가 불가를 오류 대신 nil"),
    ("mxM6-laneB-equity-unavailable-nil", "laneb.go",
     sub("\t\treturn fmt.Errorf(\"a233: %s account %s: equity unavailable (a held symbol has no mark)\", m, a.ID)\n",
         "\t\t_ = fmt.Errorf\n\t\treturn nil\n"),
     "(Manager f6) laneBSignals 평가 불가를 오류 대신 nil"),
    ("mxM7-signal-guard-first-symbol-only", "account_day.go",
     sub("if len(c.series[sym]) == 0 {", "if len(c.series[sym]) == 0 && sym == a.symbols(m)[0] {"),
     "(Manager f7) 신호 단계 일봉 없음 가드가 계좌 첫 종목만 봄"),
    ("mxM8-fill-guard-first-symbol-only", "account_day.go",
     sub("if n == 0 {\n\t\t\t\treturn nil, fmt.Errorf(\"a233: %s fill phase",
         "if n == 0 && len(marks) == 0 {\n\t\t\t\treturn nil, fmt.Errorf(\"a233: %s fill phase"),
     "(Manager f8) 체결 단계 일봉 없음 가드가 첫 종목만 봄"),
    # 후속 B(사용자 넷째 답 5번, 2026-12-07): 분봉 값 결함 = 그 봉만 버림 · 보유 손절은 다음 유효 봉에서 지연 손절
    ("mxB1-bad-bar-forward-filled", "session.go",
     sub("\t\tif mb.bad != nil {\n\t\t\tmb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil\n\t\t}\n",
         "\t\tif mb.bad != nil && len(out) > 0 {\n\t\t\tp := out[len(out)-1]\n"
         "\t\t\tmb.open, mb.high, mb.low, mb.close, mb.traded, mb.bad = p.open, p.high, p.low, p.close, p.traded, nil\n"
         "\t\t\tmb.raw.Open, mb.raw.Close = p.raw.Open, p.raw.Close\n"
         "\t\t} else if mb.bad != nil {\n\t\t\tmb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil\n\t\t}\n"),
     "결함 봉을 직전 봉 값으로 채움"),
    ("mxB2-delayed-marked-plain", "account.go", sub("\t\treason = TradeReasonDelayedStop\n", "\t\treason = \"\"\n"),
     "못 잰 구간 뒤 손절도 보통 손절로 표시"),
    ("mxB3-mark-never-cleared", "account.go", sub("\t\ta.Positions[i].StopUnjudged = false\n", ""),
     "안 닿아도 표시를 안 풂(다음 보통 손절이 지연으로 찍힘)"),
    ("mxB4-delayed-price-fixed-to-stop", "account.go", sub("\tif bar.open.Cmp(stop) < 0 {", "\tif bar.open.Cmp(stop) < 0 && !p.StopUnjudged {"),
     "지연 손절 체결가를 손절가로 고정(갭 시가 무시)"),
    ("mxB5-limit-skips-bad-bar", "minute.go",
     sub("\t\tif b.bad != nil {\n\t\t\treturn Outcome{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil\n\t\t}\n\t\tif b.traded && b.low.Cmp(lim) <= 0 {",
         "\t\tif b.bad != nil {\n\t\t\tcontinue\n\t\t}\n\t\tif b.traded && b.low.Cmp(lim) <= 0 {"),
     "지정가 판정 구간 결함 봉을 건너뛰고 뒤 유효 봉에서 체결"),
    ("mxB5b-limit-entry-bar-bad-ignored", "minute.go",
     sub("\tif badAt(rb, s.entry) {\n\t\treturn Outcome{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil\n\t}\n", ""),
     "지정가 기준 봉(진입 시각) 결함을 무시하고 뒤 유효 봉에서 체결"),
    ("mxB6-mark-dropped-across-days", "account.go", sub('`json:"stop_unjudged,omitempty"`', '`json:"-"`'),
     "원장 필드를 날 넘길 때 버림"),
    ("mxB7-dropped-bar-low-judges-stop", "session.go",
     sub("\t\tif mb.bad != nil {\n\t\t\tmb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil\n\t\t}\n",
         "\t\tif mb.bad != nil {\n\t\t\tif lo, e := parsePrice(\"low\", b.Low); e == nil {\n"
         "\t\t\t\tmb.open, mb.high, mb.low, mb.close, mb.traded, mb.bad = lo, lo, lo, lo, true, nil\n\t\t\t}\n\t\t}\n"),
     "버린 봉의 원문 저가로 판정(못 잰 구간 가격을 지어냄)"),
    ("mxB8-bad-bar-stops-fill-phase", "account_day.go",
     sub("\t\t\tif b.bad != nil {\n\t\t\t\tif nBad == 0 {", "\t\t\tif b.bad != nil {\n\t\t\t\treturn b.bad\n\t\t\t}\n\t\t\tif false {\n\t\t\t\tif nBad == 0 {"),
     "값 결함 봉이 체결 단계를 멈춤(옛 동작)"),
    # Manager 사본 변이(0f1da9a21) SURVIVED 5 — 시험 보강 뒤 같은 변이를 다시 잼
    ("mxG5-new-entry-unavailable-not-marked", "account_day.go", sub("\t\t\t\t\ta.markStopUnjudged(m, pb.o.Symbol)\n", ""),
     "(Manager g5) 신규 진입분 exit_unavailable 에 표시 안 남김"),
    ("mxG10-session-open-skips-bad-bar", "minute.go",
     sub("\t\tif b.bad != nil {\n\t\t\t// 첫 체결 봉보다 앞의 결함 봉이", "\t\tif false {\n\t\t\t// 첫 체결 봉보다 앞의 결함 봉이"),
     "(Manager g10) SessionOpen 결함 봉 검사 삭제(뒤 봉 시가 사용)"),
    ("mxG12-proxy-gap-ignores-bad-bar", "minute.go", sub("if b.min <= s.entry && b.bad != nil {", "if false {"),
     "(Manager g12) USProxyGap 결함 봉 검사 삭제(유효 봉만으로 판정)"),
    ("mxG14-checkrecords-delayed-unchecked", "account.go",
     sub("if t.Reason == TradeReasonDelayedStop && (t.Kind != TradeStop || t.Side != SideSell) {", "if false {"),
     "(Manager g14) CheckRecords 의 delayed_stop 검사 끔"),
    ("mxG17-bad-bar-keeps-parsed-prices", "session.go", sub("\t\t\tmb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil\n", ""),
     "(Manager g17) 결함 봉의 먼저 읽힌 가격을 남김"),
]


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


def runtests():
    proc = subprocess.run(["go", "test", "-count=1", "./tools/a233-lane-paper-compare/..."], cwd=ROOT, capture_output=True, text=True)
    return proc.returncode, proc.stdout + proc.stderr


def main():
    SCRATCH.mkdir(parents=True, exist_ok=True)
    rc, out = runtests()
    print(f"# 무변이 대조군(전): rc={rc}")
    if rc != 0:
        print(out)
        return 1
    rows = []
    for mid, fname, fn, desc in old_list() + NEW:
        if fn is None:
            rows.append((mid, fname, desc, "RETIRED", "-", "-"))
            continue
        target = PKG / fname
        before = sha(target)
        backup = SCRATCH / f"{mid}-{fname}.orig"
        shutil.copyfile(target, backup)
        try:
            try:
                mutated = fn(target.read_text())
            except ValueError as e:
                rows.append((mid, fname, desc, "NOT APPLIED", str(e), before[:12]))
                continue
            target.write_text(mutated)
            rc, out = runtests()
            (SCRATCH / f"{mid}.log").write_text(out)
            fails = [l.strip() for l in out.splitlines() if re.match(r"^\s*--- FAIL", l)]
            if rc == 0:
                verdict = "SURVIVED"
            elif "[build failed]" in out or "[setup failed]" in out or not fails:
                verdict = "INVALID"
            else:
                verdict = "CAUGHT"
            first = fails[0].replace("--- FAIL: ", "") if fails else (out.strip().splitlines() or ["-"])[-1]
        finally:
            shutil.copyfile(backup, target)
        after = sha(target)
        if after != before:
            print(f"{mid}: RESTORE MISMATCH {before} != {after}", file=sys.stderr)
            return 2
        rows.append((mid, fname, desc, verdict, first, after[:12]))
    rc, _ = runtests()
    print(f"# 무변이 대조군(후): rc={rc}")
    print("| id | 파일 | 변이 | 판정 | 처음 실패한 시험 | 복원 sha256(앞 12) |")
    print("|---|---|---|---|---|---|")
    for r in rows:
        print("| " + " | ".join(str(c).replace("|", "\\|") for c in r) + " |")
    counts = {}
    for r in rows:
        counts[r[3]] = counts.get(r[3], 0) + 1
    print("# 합계: " + " · ".join(f"{k} {v}" for k, v in sorted(counts.items())))
    return 0


if __name__ == "__main__":
    sys.exit(main())
