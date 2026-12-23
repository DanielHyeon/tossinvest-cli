package main

// l1_signals_test.go 는 L1 로트(tasks 3.28 — 레인 A 논리 손절, 사람 결정 D10 82 5번 · D10 114)의 신호 · 체결 단계 시험임.
// 기대값 출처 — 「사람」(D10 114): ① 「레인 A 신규 매수도 논리 손절을 봅니다」 · ② 「판정 불가면 역배열 2·3차 추가 매수 멈춤 … 멈춘 회차는
// 단계를 소비하지 않게 하고 사유를 logical_unjudgeable로 남기세요」 · ③ 「어제 논리 손절로 팔고 오늘 가격 조건을 통과해도 매수 0건」.
// 「Manager」(브리프 규칙 표): 보유 · 사유 → 다음 거래일 시가 전량 logic_stop:<코드>, 보유 · 판정 불가 → 매도 없음 · 20일선 · 60일선 매도는 그대로.
// 종목 기호 · 날짜 · 숫자는 전부 지어낸 값임.

import (
	"slices"
	"testing"
)

// l1Stop 은 논리 손절 입력 값 하나임("" = 사유 없음, 그 밖 = 사유 코드).
func l1Stop(code string) *string { return &code }

// l1Cand 는 공시 항목이 다 찬 후보(candA — 점수 10, 실적 구간 밖)에 논리 손절 입력 ls 를 얹은 것임(nil = 판정 불가).
func l1Cand(sym string, ls *string) CandidateA {
	c := candA(sym)
	c.LogicStop = ls
	return c
}

// l1Ctx 는 레인 A 논리 손절 표지가 켜진 신호 단계 문맥임(레인 A 조립기가 돈 단계의 모양).
func l1Ctx(t *testing.T, sc scenario, day string, cands ...CandidateA) *dayCtx {
	t.Helper()
	in := sc.input(day, cands, nil)
	in.LaneALogicStop = true
	return ctxFor(t, in)
}

// l1Account 는 계좌 A 가 pos 를 든 장부임(현금 넉넉 — 사이징 · 축소에 걸리지 않게).
func l1Account(pos ...Position) Account {
	a := NewLedger().Accounts[0]
	a.Cash[MarketKR] = "100000000"
	a.Positions = pos
	return a
}

// l1Run 은 계좌 A 신호 단계를 돌리고 장부와 그날 기록을 돌려줌.
func l1Run(t *testing.T, a Account, c *dayCtx) (Account, DayLog) {
	t.Helper()
	log := DayLog{Trades: map[string][]Trade{}}
	v4Signals(t, &a, c, &log)
	return a, log
}

// l1Buys 는 계좌의 매수 주문(종목 · 차수)임.
func l1Buys(a Account) []Order {
	var out []Order
	for _, o := range a.Orders {
		if o.Side == SideBuy {
			out = append(out, Order{Symbol: o.Symbol, Tranche: o.Tranche, New: o.New})
		}
	}
	return out
}

// TestL1EntryBlockedAfterLogicStopSale 는 사람 원문 ③ 의 입구 고정임: D−1 에 계좌 A 보유 P 에 사유(operating_loss_turn) →
// D 체결 단계에서 시가 전량 정리 → D 신호에서 P 가 가격(20일선 위 눌림) · 점수(10) · 실적 구간을 다 통과하고 사유가 남아 있으면 계좌 A 매수 0건.
// 같은 시험에서 (a) P 에 손절 기록(stopRecord)이 없음 — 재진입 대기가 아니라 입구 검사가 막음, (b) 사유를 지운 대조("")에서는 P 매수 주문이 생김.
func TestL1EntryBlockedAfterLogicStopSale(t *testing.T) {
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P": laneAPullback(260)})
	prev := sc.days[slices.Index(sc.days, d)-1]
	fills := func(day, px string) MinuteFills {
		return fillsFor(MarketKR, day, minuteDay(t, MarketKR, day, "2500", nil), map[string][]Bar{"P": minuteDay(t, MarketKR, day, px, nil)})
	}
	run := func(today *string) (Ledger, DayLog) {
		t.Helper()
		l := NewLedger()
		l.Accounts[0].Positions = []Position{v4Pos(AccountA, MarketKR, "P", "10", "1200.0000")}
		in1 := sc.input(prev, []CandidateA{l1Cand("P", l1Stop(LogicStopOperatingTurn))}, nil)
		in1.LaneALogicStop = true
		l1, _, err := AdvanceDay(l, in1, fills(prev, "1250"))
		if err != nil {
			t.Fatal(err)
		}
		want := []Order{{Market: MarketKR, Symbol: "P", Side: SideSell, Kind: OrderOpen, Qty: "10", Reason: "logic_stop:operating_loss_turn", SignalDate: prev}}
		if got := jsonOf(t, l1.Accounts[0].Orders); got != jsonOf(t, want) {
			t.Fatalf("D-1 orders %s, want %s", got, jsonOf(t, want))
		}
		in2 := sc.input(d, []CandidateA{l1Cand("P", today)}, nil)
		in2.LaneALogicStop = true
		l2, log2, err := AdvanceDay(l1, in2, fills(d, "1260"))
		if err != nil {
			t.Fatal(err)
		}
		ts := log2.Trades[AccountA]
		if len(ts) == 0 || ts[0].Symbol != "P" || ts[0].Kind != TradeOpenSell || ts[0].Qty != "10" || ts[0].Reason != "logic_stop:operating_loss_turn" || ts[0].PositionQty != "0" {
			t.Fatalf("D fill trades %+v, want P open sell of 10 (logic_stop:operating_loss_turn) first", ts)
		}
		return l2, log2
	}
	l, log := run(l1Stop(LogicStopOperatingTurn))
	a := l.Accounts[0]
	if b := l1Buys(a); len(b) != 0 {
		t.Errorf("buy orders %+v after yesterday's logic stop sale with the reason still on, want 0", b)
	}
	if sig := sigOf(t, log.Signals, "P"); sig.Reason != "logic_stop" || sig.Pass || sig.Total == nil || *sig.Total != 10 || sig.Entry != EntryPullback {
		t.Errorf("P signal %+v, want reason logic_stop after passing price and score 10", sig)
	}
	if st, ok := a.stopRecord(MarketKR, "P"); ok {
		t.Errorf("stop record %+v for P, want none (the entry check blocks, not the re-entry wait)", st)
	}
	if e := eventsOf([]DayLog{log}, EventNotHeld); len(e) != 0 {
		t.Errorf("not_held events %+v, want none (no reentry_wait — the signal itself fails)", e)
	}
	// 대조: 사유를 지운 입력에서는 같은 날 P 매수 주문이 섬(위의 0 이 다른 까닭이 아님).
	l, _ = run(l1Stop(""))
	if b := l1Buys(l.Accounts[0]); jsonOf(t, b) != jsonOf(t, []Order{{Symbol: "P", Tranche: 1, New: true}}) {
		t.Errorf("control buys %+v, want one new P entry", b)
	}
}

// TestL1HeldReasonSellsAll 는 보유 · 사유 칸을 고정함: 보유 수량 전량 · 사유 logic_stop:<코드> · 그 종목 나머지 판정 건너뜀.
// X 는 같은 날 60일선 이탈 + 거래량(절반 500주 매도 조건)도 맞음 — 사유가 없으면(대조 "") 500주 ma60_break_volume.
// 넘어온 매도와 겹치면 mergeSell 결과: 넘어온 500주 < 1000주 → 논리 손절 1000주가 이김, 넘어온 1000주(같은 수량) → 넘어온 것이 남음(같으면 앞의 것).
func TestL1HeldReasonSellsAll(t *testing.T) {
	ma60 := make([]dspec, 260)
	for k := range ma60 {
		ma60[k] = flatSpec("1000", "1000")
	}
	ma60[259] = dspec{"1000", "1000", "900", "900", "2000"} // 종가 900 < 60일선 · 거래량 2배
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": ma60})
	sell := func(qty, reason, date string) Order {
		return Order{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: qty, Reason: reason, SignalDate: date}
	}
	cases := []struct {
		name    string
		ls      *string
		carried []Order
		want    Order
	}{
		{"reason", l1Stop(LogicStopAuditNonClean), nil, sell("1000", "logic_stop:audit_nonclean", d)},
		{"control no reason", l1Stop(""), nil, sell("500", "ma60_break_volume", d)},
		{"carried smaller", l1Stop(LogicStopConvertibleBond), []Order{sell("500", "ma20_break", "2025-01-01")}, sell("1000", "logic_stop:convertible_bond_ratio", d)},
		{"carried equal", l1Stop(LogicStopConvertibleBond), []Order{sell("1000", "ma20_break", "2025-01-01")}, sell("1000", "ma20_break", "2025-01-01")},
	}
	for _, cs := range cases {
		a := l1Account(v4Pos(AccountA, MarketKR, "X", "1000", "1000.0000"))
		a.Orders = cs.carried
		a, log := l1Run(t, a, l1Ctx(t, sc, d, l1Cand("X", cs.ls)))
		if got := jsonOf(t, a.Orders); got != jsonOf(t, []Order{cs.want}) {
			t.Errorf("%s: orders %s, want %s", cs.name, got, jsonOf(t, []Order{cs.want}))
		}
		if len(log.Events) != 0 {
			t.Errorf("%s: events %+v, want none", cs.name, log.Events)
		}
	}
}

// TestL1HeldUnjudgeableNoSell 는 「안 팔아야 할 것을 파는」 방향을 막음: 보유 · 판정 불가(nil) · 줄 없음(표지가 켜진 단계에 그 보유 종목 줄이 빠짐) ·
// 근거 접수번호 없는 사유(LogicStopDecide 가 판정 불가로 돌림 — ① 적자 전환 · ③ 비적정)는 모두 매도 0.
// 그날 다른 매도 조건은 없음(평탄한 봉 — 이평 이탈 · 국면 축소 없음).
func TestL1HeldUnjudgeableNoSell(t *testing.T) {
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": flatSpecs("1000", 260), "Y": flatSpecs("1000", 260)})
	// 근거 없는 ①: 최근 분기 −5 · 직전 4분기 합 > 0 이지만 최신 보고서 접수번호가 빔(가짜 보고서).
	reps := lsReports(t, "100", lsSeq("10", "10", "10", "10", "-5")...)
	for i := range reps {
		if reps[i].FiscalYear == 2026 && reps[i].Kind == valKindOf(1) {
			reps[i].FilingID = ""
		}
	}
	turn, err := laneALogicUSDecide(2026, 1, reps, nil)
	if err != nil || turn.Reason != nil {
		t.Fatalf("turn without a filing id: %v %v, want undecided", turn, err)
	}
	// 근거 없는 ③: 비적정인데 접수번호가 빔.
	audit, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 1, Reports: lsReports(t, "100", lsSeq("10", "10", "10", "10", "5")...),
		CBChecked: true, Audit: &LogicStopAudit{Outcome: string(DartAuditNonClean), Word: "의견거절"}})
	if err != nil || audit.Reason != nil {
		t.Fatalf("nonclean audit without a filing id: %v %v, want undecided", audit, err)
	}
	cases := []struct {
		name  string
		cands []CandidateA
	}{
		{"undecided", []CandidateA{l1Cand("X", nil)}},
		{"no line for the held stock", nil},
		{"turn without filing", []CandidateA{l1Cand("X", turn.Reason)}},
		{"nonclean without filing", []CandidateA{l1Cand("X", audit.Reason)}},
		// 다른 종목(Y) 줄의 사유는 X 의 근거가 아님 — X 줄이 없으면 판정 불가(변이 H02: 종목 대조를 빼면 Y 의 사유로 X 를 팖).
		{"another symbol's reason", []CandidateA{l1Cand("Y", l1Stop(LogicStopOperatingTurn))}},
	}
	for _, cs := range cases {
		a, _ := l1Run(t, l1Account(v4Pos(AccountA, MarketKR, "X", "1000", "1000.0000")), l1Ctx(t, sc, d, cs.cands...))
		if s := v4Sells(a); len(s) != 0 {
			t.Errorf("%s: sell orders %+v, want none", cs.name, s)
		}
	}
}

// l1CrossUp 는 259봉 1000 뒤 마지막 날 1100 으로 20일선 · 60일선을 함께 상향 돌파하는 봉임(역배열 2 · 3차 조건).
func l1CrossUp() []dspec {
	s := flatSpecs("1000", 260)
	s[259] = flatSpec("1100", "1000")
	return s
}

// TestL1InverseTrancheHeldWhileUnjudgeable 는 사람 원문 ② 를 고정함: 보유 · 판정 불가 · 역배열 상향 돌파 회차 → 추가 매수 주문 0 · Tranche 불변 ·
// leg_blocked logical_unjudgeable 한 줄. 다음 회차에 판정이 돌아오고(사유 없음) 돌파가 서면 같은 차수 주문(단계 소비 없음).
// 돌파가 없던 회차에는 그 기록이 없음. 1차 → 2차(20일선) · 2차 → 3차(60일선) 둘 다.
func TestL1InverseTrancheHeldWhileUnjudgeable(t *testing.T) {
	up, _ := laneAScenario(t, MarketKR, map[string][]dspec{"X": l1CrossUp()})
	flat, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": flatSpecs("1000", 260)})
	for _, tranche := range []int{1, 2} {
		pos := v4Pos(AccountA, MarketKR, "X", "10", "1000.0000")
		pos.Inverse, pos.Tranche = true, tranche
		a, log := l1Run(t, l1Account(pos), l1Ctx(t, up, d, l1Cand("X", nil)))
		if b := l1Buys(a); len(b) != 0 {
			t.Errorf("tranche %d undecided: buys %+v, want none", tranche, b)
		}
		if i, ok := a.position(MarketKR, "X"); !ok || a.Positions[i].Tranche != tranche {
			t.Errorf("tranche %d undecided: positions %+v, want X with the tranche unchanged", tranche, a.Positions)
		}
		e := eventsOf([]DayLog{log}, EventLegBlocked)
		if jsonOf(t, e) != jsonOf(t, []Event{{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventLegBlocked, Reason: "logical_unjudgeable"}}) {
			t.Errorf("tranche %d undecided: leg_blocked %+v, want one X logical_unjudgeable", tranche, e)
		}
		// 다음 회차: 판정이 돌아옴("") — 같은 포지션(Tranche 그대로)으로 같은 차수 주문.
		a, _ = l1Run(t, l1Account(a.Positions...), l1Ctx(t, up, d, l1Cand("X", l1Stop(""))))
		if b := l1Buys(a); jsonOf(t, b) != jsonOf(t, []Order{{Symbol: "X", Tranche: tranche + 1}}) {
			t.Errorf("tranche %d judged next: buys %+v, want one tranche %d order", tranche, b, tranche+1)
		}
		// 돌파 없는 회차: 판정 불가여도 기록 없음.
		_, log = l1Run(t, l1Account(pos), l1Ctx(t, flat, d, l1Cand("X", nil)))
		if e := eventsOf([]DayLog{log}, EventLegBlocked); len(e) != 0 {
			t.Errorf("tranche %d no cross: leg_blocked %+v, want none", tranche, e)
		}
		// 사유가 있으면 전량 정리만 — 같은 날 돌파가 서도 추가 매수 주문 없음(변이 H05: 매도 뒤 나머지 판정을 건너뛰지 않으면 매수가 같이 섬).
		a, _ = l1Run(t, l1Account(pos), l1Ctx(t, up, d, l1Cand("X", l1Stop(LogicStopOperatingTurn))))
		if b, s := l1Buys(a), v4Sells(a); len(b) != 0 || jsonOf(t, s) != jsonOf(t, []Order{{Symbol: "X", Qty: "10", Reason: "logic_stop:operating_loss_turn"}}) {
			t.Errorf("tranche %d reason: buys %+v sells %+v, want no buy and one full logic_stop sale", tranche, b, s)
		}
		// 표지가 꺼진 단계(L1 전 기록 — 후보 줄 없음)는 옛 규칙: 돌파면 같은 차수 주문(변이 V01: 표지를 무시하면 판정 불가로 멈춤).
		a, _ = l1Run(t, l1Account(pos), ctxFor(t, up.input(d, nil, nil)))
		if b := l1Buys(a); jsonOf(t, b) != jsonOf(t, []Order{{Symbol: "X", Tranche: tranche + 1}}) {
			t.Errorf("tranche %d flag off: buys %+v, want one tranche %d order", tranche, b, tranche+1)
		}
	}
}

// TestL1UnjudgeableKeepsMASells 는 보유 · 판정 불가여도 20일선 이탈(목표 도달 뒤 전량) · 60일선 이탈 + 거래량(절반)은 그대로임을 고정함.
func TestL1UnjudgeableKeepsMASells(t *testing.T) {
	ma60 := make([]dspec, 260)
	for k := range ma60 {
		ma60[k] = flatSpec("1000", "1000")
	}
	ma60[259] = dspec{"1000", "1000", "900", "900", "2000"}
	ma20 := flatSpecs("1000", 260)
	ma20[259] = flatSpec("990", "1000") // 종가 990 < 20일선(≈ 999.5), 거래량 평범 — 60일선 절반 조건 아님
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"H": ma60, "T": ma20})
	hit := v4Pos(AccountA, MarketKR, "T", "10", "1000.0000")
	hit.TargetHit = true
	a, _ := l1Run(t, l1Account(v4Pos(AccountA, MarketKR, "H", "1000", "1000.0000"), hit), l1Ctx(t, sc, d))
	want := []Order{
		{Symbol: "H", Qty: "500", Reason: "ma60_break_volume"},
		{Symbol: "T", Qty: "10", Reason: "ma20_break"},
	}
	if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, want) {
		t.Errorf("sells with both holdings undecided (no lines) %s, want %s", got, jsonOf(t, want))
	}
}

// TestL1NewCandidateBranches 는 신규 후보 세 갈래와 검사 자리(laneACheck 맨 끝)를 고정함:
// 사유 → logic_stop, 판정 불가 → logical_unjudgeable, 사유 없음 → 통과. 앞 검사(추격 금지 · 공시 결측 · 점수 미달 · US 실적 구간)에 걸린 후보는 그 사유 그대로이고,
// 판정 불가 표지(logic_unjudgeable)는 가격을 통과한 후보에만 사유와 따로 남음. 표지가 꺼진 단계(L1 전 기록)는 검사 없음(nil 이어도 통과).
// 판정 불가 후보는 하루 2건 한도를 차지하지 않음(기호 순 앞의 A1 이 판정 불가 → A2 · A3 둘이 삼).
func TestL1NewCandidateBranches(t *testing.T) {
	chase := laneAPullback(260)
	chase[259] = dspec{"1262", "1262", "1240", "1262", "1000"} // 전고점 1263 의 3% 안 아래 — near_resistance
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"A1": laneAPullback(260), "A2": laneAPullback(260), "A3": laneAPullback(260),
		"R": laneAPullback(260), "C": chase, "M": laneAPullback(260), "L": laneAPullback(260)})
	missing := l1Cand("M", nil)
	missing.Item2 = nil
	low := l1Cand("L", nil)
	low.Item2, low.Item3 = intp(0), intp(0) // 0+0+2+2+2 = 6 < 8
	c := l1Ctx(t, sc, d, l1Cand("A1", nil), l1Cand("A2", l1Stop("")), l1Cand("A3", l1Stop("")), l1Cand("R", l1Stop(LogicStopOperatingTurn)),
		l1Cand("C", l1Stop(LogicStopOperatingTurn)), missing, low)
	sigs := evalLaneA(c)
	want := map[string]struct {
		reason      string
		unjudgeable bool
	}{
		"A1": {"logical_unjudgeable", true}, "A2": {"", false}, "A3": {"", false}, "R": {"logic_stop", false},
		"C": {"near_resistance", false}, "M": {"input_missing", true}, "L": {"total_below_8", true},
	}
	for sym, w := range want {
		if s := sigOf(t, sigs, sym); s.Reason != w.reason || s.LogicUnjudgeable != w.unjudgeable || s.Pass != (w.reason == "") {
			t.Errorf("%s: reason %q unjudgeable %v pass %v, want %q %v", sym, s.Reason, s.LogicUnjudgeable, s.Pass, w.reason, w.unjudgeable)
		}
	}
	a, log := l1Run(t, l1Account(), c)
	if b := l1Buys(a); jsonOf(t, b) != jsonOf(t, []Order{{Symbol: "A2", Tranche: 1, New: true}, {Symbol: "A3", Tranche: 1, New: true}}) {
		t.Errorf("buys %+v, want A2 and A3 (the undecided A1 takes no daily slot)", b)
	}
	if e := eventsOf([]DayLog{log}, EventNotHeld); len(e) != 0 {
		t.Errorf("not_held %+v, want none", e)
	}
	// 가격 선판정은 공시 필드 nil 후보로 판정 함수를 부르고 input_missing 에 기댐 — 표지가 켜져도 그 성질 그대로(새 검사가 앞을 가리지 않음).
	if why := laneAPriceScreen(c, "A1"); why != "" {
		t.Errorf("price screen with the flag on: %q, want pass", why)
	}
	if why := laneAPriceScreen(c, "C"); why != "near_resistance" {
		t.Errorf("price screen of C: %q, want near_resistance", why)
	}
	// 표지가 꺼진 단계: nil 이어도 통과 · 표지 없음(L1 전 기록 재계산이 그대로).
	off := ctxFor(t, sc.input(d, []CandidateA{l1Cand("A1", nil), l1Cand("R", l1Stop(LogicStopOperatingTurn))}, nil))
	for _, s := range evalLaneA(off) {
		if s.Reason != "" || s.LogicUnjudgeable {
			t.Errorf("flag off %s: reason %q unjudgeable %v, want pass without the flag", s.Symbol, s.Reason, s.LogicUnjudgeable)
		}
	}
	// US: 실적 구간 사유가 판정 불가보다 앞.
	us, ud := laneAScenario(t, MarketUS, map[string][]dspec{"E": laneAPullback(260)})
	e := l1Cand("E", nil)
	e.USEarningsWindow = nil
	if s := sigOf(t, evalLaneA(l1Ctx(t, us, ud, e)), "E"); s.Reason != "earnings_window_unknown" || !s.LogicUnjudgeable {
		t.Errorf("US earnings unknown and undecided: %+v, want earnings_window_unknown with the flag", s)
	}
}
