package main

// w3cb_report_test.go 는 W3c-B 리포트 로트(tasks 3.16 W3c, review §34 · §35 · §37 · §38, design D10 82 · 83)의 시험임:
// V3 새 사유 표시(절반 불가 전량 · 진입 상한 · 사다리 소진 · 물타기 가드) · 머리의 「자동 판정 없음」 경고 · 상승여력 0 이하 보유 목록 ·
// 전환사채 사유의 비율과 접수번호 · 체결 줄 나눔 · 금액 천 단위 구분자.
// 기대 문구는 상수가 아니라 글자 그대로 적음 — 사유 문자열을 바꿔치는 변이가 상수와 시험을 같이 바꿔 통과하지 않게 함.

import (
	"strings"
	"testing"
)

func w3cbReport(t *testing.T, root, asOf string) (head, body string) {
	t.Helper()
	out, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	cut := strings.Index(out, reportBodyMarker)
	if cut < 0 {
		t.Fatalf("no body marker\n%s", out)
	}
	return out[:cut], out[cut:]
}

func w3cbWant(t *testing.T, where, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q\n%s", where, w, text)
		}
	}
}

// TestW3cbHeadWarningFirst 는 출처 없는 세 신호(D10 82)의 경고가 한계 머리말의 첫 줄로 한 번만 나옴을 고정함 — 세 신호는 판정식에 없음.
func TestW3cbHeadWarningFirst(t *testing.T) {
	start := "2027-01-04"
	root := closesState(t, start, 0, func(int) [3]int { return [3]int{} })
	head, body := w3cbReport(t, root, start)
	const warn = "- 관리종목 · 상장폐지 / 횡령 · 배임 / 재무제표 재작성 — 자동 판정 없음(표본 전)\n"
	if !strings.Contains(head, "## 한계 — 먼저 읽을 것\n\n"+warn) {
		t.Errorf("head does not open with the no-auto-judge warning\n%s", head)
	}
	if n := strings.Count(head+body, "자동 판정 없음(표본 전)"); n != 1 {
		t.Errorf("warning count = %d, want 1", n)
	}
}

// TestW3cbHalfUnavailableShown 는 절반 내림이 0 이라 보유 전량을 판 체결(D10 83 2 — 「1주 포지션, 절반 불가로 전량 익절」)이
// 체결 줄 · 레인 A 익절 통계 · 60일선 줄에 나옴을 고정함. 절반이 아닌 60일선 매도(꼬리 없음)는 그 줄에 안 섞임.
func TestW3cbHalfUnavailableShown(t *testing.T) {
	d := "2027-01-04"
	root := t.TempDir()
	buyH := buyTrade(MarketKR, "H", "1", "1")
	fullH := sellTrade(MarketKR, "H", "0")
	fullH.Kind, fullH.Reason, fullH.Level = TradeTakeProfit, "target_full:half_unavailable", "110"
	buyP := buyTrade(MarketKR, "P", "2", "2")
	halfP := sellTrade(MarketKR, "P", "1")
	halfP.Kind, halfP.Reason, halfP.Level = TradeTakeProfit, "target_half", "120"
	ma60K := sellTrade(MarketKR, "K", "0")
	ma60K.Kind, ma60K.Reason = TradeOpenSell, "ma60_break_volume:half_unavailable"
	ma60J := sellTrade(MarketKR, "J", "2")
	ma60J.Kind, ma60J.Reason, ma60J.Qty = TradeOpenSell, "ma60_break_volume", "2"
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{AccountA: {buyH, fullH, buyP, halfP, ma60K, ma60J}}})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{})
	buyF := buyTrade(MarketUS, "F", "0.0100", "0.0100")
	fullF := sellTrade(MarketUS, "F", "0")
	fullF.Kind, fullF.Reason, fullF.Level, fullF.Qty = TradeTakeProfit, "target_full:half_unavailable", "12.34", "0.0100"
	writeSynth(t, root, MarketUS, d, StageFills, synthStage{trades: map[string][]Trade{AccountA: {buyF, fullF}}})
	writeSynth(t, root, MarketUS, d, stageSignals, synthStage{})
	head, body := w3cbReport(t, root, d)
	w3cbWant(t, "head", head,
		"  - KR "+d+" A H 목표가 전량 익절 — 110 도달 · 1주 포지션, 절반 불가로 전량 익절\n",
		"  - KR "+d+" A P 목표가 1/2 익절 — 120 도달\n",
		"  - US "+d+" A F 목표가 전량 익절 — 12.34 도달 · 보유 전량(0.0100주) · 절반 내림 0 — 절반 불가로 전량 익절\n",
		"- 60일선 이탈 절반 축소 — 절반 불가로 전량 매도(계좌·종목·일 건수와 종목): KR 1("+d+" A K 1주) · US 0\n",
	)
	if strings.Contains(head, " A J ") {
		t.Errorf("half ma60 sell (no tail) listed as a full sell\n%s", head)
	}
	w3cbWant(t, "body", body, "- 전체: 3건 · 평균 보유 0.0거래일 · 그중 절반 불가로 전량 익절 2건\n")
	// 목표 체결이 하나도 없으면 「—」 와 0건(없음과 0 을 섞지 않음).
	empty := closesState(t, d, 0, func(int) [3]int { return [3]int{} })
	_, body0 := w3cbReport(t, empty, d)
	w3cbWant(t, "empty body", body0, "- 전체: — · 그중 절반 불가로 전량 익절 0건\n")
}

// TestW3cbEntryLadderAveragingReasons 는 진입 상한(stop_too_wide) · 사다리 소진 · 물타기 안 한 사유가 각자 따로 세어짐을 고정함
// (review §34 · §38 — 물타기 ATR 결측 · 3차 소진 · 판정 불가 · 발동가 가드가 한 덩어리로 섞이지 않게, 모르는 사유도 조용히 빠지지 않게).
func TestW3cbEntryLadderAveragingReasons(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	root := t.TempDir()
	ev := func(acct, sym, kind, why string) Event {
		return Event{Account: acct, Market: MarketKR, Symbol: sym, Kind: kind, Reason: why}
	}
	for i, d := range []string{d1, d2} {
		fills := synthStage{}
		if i == 1 {
			// 같은 날 다른 held 사건(position_closed)은 사다리 소진이 아님 — 사다리 줄이 held 사건 전부를 세면 틀림(변이 T9 생존으로 더함).
			fills.events = []Event{ev(AccountB, "L", EventHeld, "ladder_exhausted"), ev(AccountB, "M", EventHeld, "position_closed")}
		}
		writeSynth(t, root, MarketKR, d, StageFills, fills)
		sig := []Event{ev(AccountB, "S", EventAveragingBlocked, "trigger_not_below_last_buy")}
		if i == 0 {
			sig = append(sig,
				ev(AccountA, "X", EventNotHeld, "stop_too_wide"),
				ev(AccountB, "Y", EventNotHeld, "stop_too_wide"),
				ev(AccountB, "T", EventAveragingBlocked, "atr_unavailable"),
				ev(AccountB, "U", EventAveragingExhausted, ""),
				ev(AccountB, "V", EventAveragingBlocked, "logic_stop_unknown"),
				ev(AccountB, "W", EventAveragingBlocked, "weird_code"),
				ev(AccountB, "E", EventAveragingBlocked, ""),
			)
		}
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{events: sig})
	}
	head, _ := w3cbReport(t, root, d2)
	w3cbWant(t, "head", head,
		"KR 0 · US "+reportNoRecord+" · 손절선 0 이하 KR 0 · US "+reportNoRecord+" · 3 × ATR_eff 가 D 종가의 25% 초과(stop_too_wide) KR 2(A X, B Y) · US "+reportNoRecord+"\n",
		"- 사다리 소진(7단계 종료)(레인 B — 8단계 이상 가격, 더 팔지 않음 · 계좌·종목·일 건수와 종목): KR 1("+d2+" B L) · US — (레인 B 는 KR 전용)\n",
		"- 물타기 안 함(계좌·종목·일 건수와 계좌 · 종목, 사유별):\n"+
			"  - 발동가 ≥ 직전 매수가(trigger_not_below_last_buy): KR 2(B S) · US — (레인 B 는 KR 전용)\n"+
			"  - ATR 결측(atr_unavailable): KR 1(B T) · US — (레인 B 는 KR 전용)\n"+
			"  - 3차 소진(averaging_exhausted): KR 1(B U) · US — (레인 B 는 KR 전용)\n"+
			"  - 논리 손절 판정 불가(logic_stop_unknown): KR 1(B V) · US — (레인 B 는 KR 전용)\n"+
			"  - 그 밖 (빈 사유): KR 1(B E) · US — (레인 B 는 KR 전용)\n"+
			"  - 그 밖 weird_code: KR 1(B W) · US — (레인 B 는 KR 전용)\n",
	)
	// 사유가 하나도 없으면 0(기록이 있는 시장) — 「그 밖」 줄은 없음.
	empty := closesState(t, d1, 0, func(int) [3]int { return [3]int{} })
	head0, _ := w3cbReport(t, empty, d1)
	w3cbWant(t, "empty head", head0,
		"(stop_too_wide) KR 0 · US "+reportNoRecord+"\n",
		"- 사다리 소진(7단계 종료)(레인 B — 8단계 이상 가격, 더 팔지 않음 · 계좌·종목·일 건수와 종목): KR 0 · US — (레인 B 는 KR 전용)\n",
		"  - 논리 손절 판정 불가(logic_stop_unknown): KR 0 · US — (레인 B 는 KR 전용)\n",
	)
	if strings.Contains(head0, "그 밖 ") {
		t.Errorf("empty report has an other-reason line\n%s", head0)
	}
}

// TestW3cbUpsideNonPositiveHeld 는 「상승여력 0 이하 보유」 목록이 보유 기록의 표지만 날짜 · 종목 · 값으로 나열함을 고정함(D10 82 (사) —
// 기록만, 정리 사유 아님). 값 0 은 나오고(0 이하), 보유 아닌 후보(w10)는 빠지고, 기록이 없으면 「이 기간 기록 없음」, 있는데 표지가 없으면 「없음」.
// 표지가 빈 보유 기록 중 정밀식을 못 낸 것(H)은 「없음」 에 섞지 않고 「상승여력 못 냄」 으로 따로 세고, 정밀식이 선 것(G — 0 초과)은 세지 않음(적대 리뷰 1).
func TestW3cbUpsideNonPositiveHeld(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	const title = "## 상승여력 0 이하 보유(레인 B, KR — 추정 하향: 자동화 안 함, 사유로만 기록 · 정리 사유 아님 · 주문 없음)\n\n"
	root := t.TempDir()
	recs := map[string][]LaneBRecord{
		d1: {
			{Symbol: "S", Held: true, Missing: []string{}, UpsideNonPositive: "-1/20"},
			{Symbol: "Z", Held: true, Missing: []string{}, UpsideNonPositive: "0"},
			{Symbol: "N", Missing: []string{}, UpsideNonPositive: "-1/10"},
			{Symbol: "H", Held: true, Missing: []string{"valuation_hold"}},
			{Symbol: "G", Held: true, Missing: []string{}, Valuation: []ValRecord{{ValuationModel: ValModelPrecise, Status: ValStatusOK}}},
			// 정밀식 HOLD(P) · 약식 모형만(Q)도 「못 냄」 — 못 냄 판정의 상태 절 · 모형 절을 각자 못 박음(변이 V10 · V11 생존으로 더함).
			{Symbol: "P", Held: true, Missing: []string{"valuation_hold"}, Valuation: []ValRecord{{ValuationModel: ValModelPrecise, Status: ValStatusHold}}},
			{Symbol: "Q", Held: true, Missing: []string{}, Valuation: []ValRecord{{ValuationModel: ValModelQuick, Status: ValStatusOK}}},
		},
		d2: {{Symbol: "S", Held: true, Missing: []string{}, UpsideNonPositive: "-1/10"}},
	}
	for _, d := range []string{d1, d2} {
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: recs[d]}})
	}
	_, body := w3cbReport(t, root, d2)
	const unk = "- 상승여력 못 냄(보유 — 정밀식 적정가 없음, 0 이하인지 모름): "
	// 절 전체를 다음 절 머리까지 글자 그대로 — 비보유 N · 정밀식이 선 G 가 어디에도 안 섞임.
	w3cbWant(t, "body", body, title+"- "+d1+" S -5.00%(-1/20)\n- "+d1+" Z 0.00%(0)\n- "+d2+" S -10.00%(-1/10)\n"+unk+"3건\n  - "+d1+" H\n  - "+d1+" P\n  - "+d1+" Q\n\n## ")
	none := t.TempDir()
	writeSynth(t, none, MarketKR, d1, StageFills, synthStage{})
	writeSynth(t, none, MarketKR, d1, stageSignals, synthStage{in: StageInput{LaneBRecords: recs[d1][3:]}})
	_, bodyNone := w3cbReport(t, none, d1)
	w3cbWant(t, "flagless body", bodyNone, title+"- 없음\n"+unk+"3건\n  - "+d1+" H\n  - "+d1+" P\n  - "+d1+" Q\n\n## ")
	empty := closesState(t, d1, 0, func(int) [3]int { return [3]int{} })
	_, body0 := w3cbReport(t, empty, d1)
	w3cbWant(t, "no-record body", body0, title+"- "+reportNoRecord+"\n\n## ")
}

// TestW3cbLogicStopRatio 는 전환사채 사유에 비율(발행액 ÷ 자기자본)과 접수번호가 함께 나오고(D10 82 「나눈 값을 사유에 함께 남길 것」),
// 판정 불가(logic_stop 없음)와 사유 없음이 따로 세어짐을 고정함. 기록 결함(비율 · 접수번호 빈 값)은 지어내지 않고 「기록 없음」.
func TestW3cbLogicStopRatio(t *testing.T) {
	d := "2027-01-04"
	const title = "## 논리 손절 기록(레인 B, KR — 종목 · 일)\n\n"
	cb, turn, none := "convertible_bond_ratio", "operating_loss_turn", ""
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: []LaneBRecord{
		{Symbol: "S", Held: true, Missing: []string{}, LogicStop: &cb, LogicStopFiling: "20270104000001", LogicStopRatio: "7/20"},
		{Symbol: "T", Missing: []string{}, LogicStop: &turn, LogicStopFiling: "20270104000002"},
		{Symbol: "U", Held: true, Missing: []string{"logic_stop_undecided"}},
		{Symbol: "V", Missing: []string{}, LogicStop: &none},
		{Symbol: "Q", Missing: []string{}, LogicStop: &none},
		{Symbol: "W", Missing: []string{}, LogicStop: &cb},
		// 문턱과 같은 30%(3/10)는 생산자가 사유로 내는 값 — 결함으로 리포트를 실패시키지 않음(변이 V12 생존으로 더함).
		{Symbol: "X", Missing: []string{}, LogicStop: &cb, LogicStopFiling: "20270104000003", LogicStopRatio: "3/10"},
	}}})
	_, body := w3cbReport(t, root, d)
	w3cbWant(t, "body", body, title+
		"- 전환사채(발행액 ÷ 자기자본 ≥ 30%): 3건\n  - "+d+" S 보유 · 비율 35.00%(7/20) · 접수번호 20270104000001\n  - "+d+" W 후보 · 비율 기록 없음 · 접수번호 기록 없음\n  - "+d+" X 후보 · 비율 30.00%(3/10) · 접수번호 20270104000003\n"+
		"- 그 밖 사유: 1건\n  - "+d+" T 후보 · operating_loss_turn · 접수번호 20270104000002\n"+
		"- 판정 불가(logic_stop 없음 — 신규 매수 · 물타기 중단, 보유 유지): 1건\n  - "+d+" U 보유\n"+
		"- 사유 없음: 2건\n")
	flat := t.TempDir()
	writeSynth(t, flat, MarketKR, d, StageFills, synthStage{})
	writeSynth(t, flat, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: []LaneBRecord{{Symbol: "V", Missing: []string{}, LogicStop: &none}}}})
	_, bodyFlat := w3cbReport(t, flat, d)
	w3cbWant(t, "reasonless body", bodyFlat, title+"- 전환사채(발행액 ÷ 자기자본 ≥ 30%): 0건\n- 그 밖 사유: 0건\n- 판정 불가(logic_stop 없음 — 신규 매수 · 물타기 중단, 보유 유지): 0건\n- 사유 없음: 1건\n")
	empty := closesState(t, d, 0, func(int) [3]int { return [3]int{} })
	_, body0 := w3cbReport(t, empty, d)
	w3cbWant(t, "no-record body", body0, title+"- "+reportNoRecord+"\n")
}

// TestW3cbBadRecordValuesFailReport 는 레인 B 기록 값이 깨졌으면(유리수 아님 · 「0 이하」 표지에 양수) 그럴듯한 줄을 지어내지 않고
// 리포트 전체를 실패시킴을 고정함(상태 결함은 숫자 해석 실패와 같은 취급 — reporter.num). 생산자는 RatString 만 쓰므로 약분 안 된 분수 ·
// 16진 같은 모양도 결함이고, 전환사채 사유의 비율이 문턱(3/10) 아래인 것도 결함임(적대 리뷰 4).
func TestW3cbBadRecordValuesFailReport(t *testing.T) {
	d := "2027-01-04"
	cb := "convertible_bond_ratio"
	// want 는 그 가드만 내는 문구 — 다른 이유로 실패해도 통과하지 않게 실패 지점을 단언함(gstack 리뷰 testing).
	for name, c := range map[string]struct {
		rec  LaneBRecord
		want string
	}{
		"positive upside flag": {LaneBRecord{Symbol: "S", Held: true, Missing: []string{}, UpsideNonPositive: "1/20"}, "upside_nonpositive \"1/20\" is positive"},
		"bad upside value":     {LaneBRecord{Symbol: "S", Held: true, Missing: []string{}, UpsideNonPositive: "minus"}, "bad upside_nonpositive \"minus\""},
		"bad cb ratio":         {LaneBRecord{Symbol: "S", Held: true, Missing: []string{}, LogicStop: &cb, LogicStopFiling: "20270104000001", LogicStopRatio: "x"}, "bad logic_stop_ratio \"x\""},
		"unreduced upside":     {LaneBRecord{Symbol: "S", Held: true, Missing: []string{}, UpsideNonPositive: "-2/40"}, "bad upside_nonpositive \"-2/40\""},
		"hex upside":           {LaneBRecord{Symbol: "S", Held: true, Missing: []string{}, UpsideNonPositive: "-0x10"}, "bad upside_nonpositive \"-0x10\""},
		"cb ratio below 30%":   {LaneBRecord{Symbol: "S", Held: true, Missing: []string{}, LogicStop: &cb, LogicStopFiling: "20270104000001", LogicStopRatio: "29/100"}, "logic_stop_ratio \"29/100\" is below the threshold"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: []LaneBRecord{c.rec}}})
			out, err := Report(root, d)
			if err == nil {
				t.Fatalf("report accepted a broken record\n%s", out)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("report failed at the wrong guard: %v (want %q)", err, c.want)
			}
		})
	}
}

// TestW3cbExitsOneLinePerFill 는 손절 · 목표 · 분할 매도 체결이 머리 한 줄에 이어 붙지 않고 체결마다 아래 줄로 나옴을 고정함(review §35).
func TestW3cbExitsOneLinePerFill(t *testing.T) {
	d := "2027-01-04"
	root := t.TempDir()
	stop := sellTrade(MarketKR, "X", "0")
	stop.Level = "130757"
	step := sellTrade(MarketKR, "S", "5")
	step.Kind, step.Reason, step.Level = TradeTakeProfit, "step_1", "1050"
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{AccountB: {stop, step}}})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{})
	head, _ := w3cbReport(t, root, d)
	w3cbWant(t, "head", head, "- 손절 · 목표 · 분할 매도 체결(사유 — 규칙 값): KR 2건 · US "+reportNoRecord+"\n"+
		"  - KR "+d+" B X 3 ATR 손절 — 130757 이탈\n"+
		"  - KR "+d+" B S 분할 매도 1단계 — 1050 도달\n")
	empty := closesState(t, d, 0, func(int) [3]int { return [3]int{} })
	head0, _ := w3cbReport(t, empty, d)
	w3cbWant(t, "empty head", head0, "- 손절 · 목표 · 분할 매도 체결(사유 — 규칙 값): KR 0건 · US "+reportNoRecord+"\n- ")
}

// TestW3cbMoneyGrouping 는 금액 표기에 천 단위 구분자가 붙고 값(자릿수 · 부호 · 반올림)은 그대로임을 고정함(review §35).
func TestW3cbMoneyGrouping(t *testing.T) {
	for _, c := range []struct {
		m    Market
		v    string
		want string
	}{
		{MarketKR, "0", "0"},
		{MarketKR, "999", "999"},
		{MarketKR, "1000", "1,000"},
		{MarketKR, "-1000", "-1,000"},
		{MarketKR, "-999", "-999"},
		{MarketKR, "100000", "100,000"},
		{MarketKR, "1000000", "1,000,000"},
		{MarketKR, "-12345678", "-12,345,678"},
		{MarketKR, "2998230.5", "2,998,231"},
		{MarketUS, "99.81", "99.81"},
		{MarketUS, "1234.5", "1,234.50"},
		{MarketUS, "-1234.567", "-1,234.57"},
		{MarketUS, "-0.004", "0.00"},
		{MarketUS, "999999.995", "1,000,000.00"},
	} {
		if got := money(c.m, ratio(c.v)); got != c.want {
			t.Errorf("money(%s, %s) = %q, want %q", c.m, c.v, got, c.want)
		}
	}
}
