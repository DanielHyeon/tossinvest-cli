package main

import (
	"testing"
)

// 시나리오 날짜: KR 2026-12-04(금), US EST 2026-12-04(금)·EDT 2026-07-01(수).

// krStockDay 는 국내 종목 하루(정규장 390봉)임.
//   - 09:01 시가 동시호가 봉 시가 1010, 09:35 진입 봉 종가 1000.
//   - 09:50 은 0거래량 자리채움 봉(가격 500) — 가격으로 쓰면 지정가·손절이 잘못 체결됨.
//   - 10:10 실제 체결 봉 저가 985 — 지정가 990 의 첫 체결 지점.
//   - 15:21~15:30 은 종가 동시호가 구간 0거래량 자리채움(측정 2026-12-04 005930 과 같은 모양).
func krStockDay(t *testing.T) []Bar {
	t.Helper()
	ov := map[string]Bar{
		"09:01": {Open: "1010", High: "1012", Low: "1000", Close: "1005", Volume: "5000"},
		"09:35": {Open: "1001", High: "1002", Low: "999", Close: "1000", Volume: "300"},
		"09:50": flatBar("", "500", "0"),
		"10:10": {Open: "1000", High: "1000", Low: "985", Close: "995", Volume: "700"},
	}
	for _, l := range []string{"15:21", "15:22", "15:23", "15:24", "15:25", "15:26", "15:27", "15:28", "15:29", "15:30"} {
		ov[l] = flatBar("", "1000", "0")
	}
	return dayBars(t, MarketKR, "2026-12-04", regularLabels(MarketKR), "1000", "100", ov)
}

// krIndexDay 는 KOSPI 지수 하루임. 09:01 시가 2510, 09:35 종가 2450.
func krIndexDay(t *testing.T) []Bar {
	t.Helper()
	ov := map[string]Bar{
		"09:01": {Open: "2510", High: "2512", Low: "2500", Close: "2505", Volume: "90000"},
		"09:35": {Open: "2455", High: "2456", Low: "2449", Close: "2450", Volume: "40000"},
	}
	return dayBars(t, MarketKR, "2026-12-04", regularLabels(MarketKR), "2500", "30000", ov)
}

// usStockDay 는 미국 종목 하루임. 09:31 시가 101, 10:00 진입 봉 종가 100.5.
func usStockDay(t *testing.T, day string) []Bar {
	t.Helper()
	ov := map[string]Bar{
		"09:31": {Open: "101", High: "101.2", Low: "100.4", Close: "100.8", Volume: "90000"},
		"10:00": {Open: "100.6", High: "100.7", Low: "100.3", Close: "100.5", Volume: "20000"},
	}
	return dayBars(t, MarketUS, day, regularLabels(MarketUS), "100", "1000", ov)
}

// oneqDay 는 ONEQ 하루임 — 실제 체결 봉만 띄엄띄엄 옴(빈 분은 응답에 없음, 측정 72~78% 결측).
// 첫 체결 09:33(α=3) 종가 80.10, 10:00 이하 마지막 체결 09:58(β=2) 종가 79.20, 10:05 는 기준 시각 뒤.
func oneqDay(t *testing.T, day string) []Bar {
	t.Helper()
	labels := []string{"09:33", "09:41", "09:50", "09:58", "10:05", "11:30", "15:59"}
	ov := map[string]Bar{
		"09:33": {Open: "80.00", High: "80.12", Low: "79.98", Close: "80.10", Volume: "1200"},
		"09:58": {Open: "79.30", High: "79.31", Low: "79.18", Close: "79.20", Volume: "800"},
		"10:05": {Open: "78.00", High: "78.00", Low: "77.00", Close: "77.50", Volume: "500"},
	}
	return dayBars(t, MarketUS, day, labels, "79.50", "300", ov)
}

// krStockOutcomes 는 국내 종목 하루의 진입가·시가·지정가 체결 셋·진입일 손절/익절을 한 덩어리로 모음.
type krStockOutcomes struct {
	Entry, Open, Limit990, Limit950, Limit1000, Exit Outcome
}

func computeKRStock(t *testing.T, bars []Bar) krStockOutcomes {
	t.Helper()
	var o krStockOutcomes
	var err error
	day := "2026-12-04"
	if o.Entry, err = EntryPrice(MarketKR, day, bars); err != nil {
		t.Fatalf("EntryPrice: %v", err)
	}
	if o.Open, err = SessionOpen(MarketKR, day, bars); err != nil {
		t.Fatalf("SessionOpen: %v", err)
	}
	if o.Limit990, err = LimitFill(MarketKR, day, bars, "990"); err != nil {
		t.Fatalf("LimitFill 990: %v", err)
	}
	if o.Limit950, err = LimitFill(MarketKR, day, bars, "950"); err != nil {
		t.Fatalf("LimitFill 950: %v", err)
	}
	if o.Limit1000, err = LimitFill(MarketKR, day, bars, "1000"); err != nil {
		t.Fatalf("LimitFill 1000: %v", err)
	}
	// 레인 A 손절 -12%(880)·목표가 +20%(1200).
	if o.Exit, err = EntryDayExit(MarketKR, day, bars, "09:35", "880", "1200"); err != nil {
		t.Fatalf("EntryDayExit: %v", err)
	}
	return o
}

type usStockOutcomes struct {
	Entry, Open, Exit Outcome
}

func computeUSStock(t *testing.T, day string, bars []Bar) usStockOutcomes {
	t.Helper()
	var o usStockOutcomes
	var err error
	if o.Entry, err = EntryPrice(MarketUS, day, bars); err != nil {
		t.Fatalf("EntryPrice: %v", err)
	}
	if o.Open, err = SessionOpen(MarketUS, day, bars); err != nil {
		t.Fatalf("SessionOpen: %v", err)
	}
	if o.Exit, err = EntryDayExit(MarketUS, day, bars, "10:00", "88.44", "120.6"); err != nil {
		t.Fatalf("EntryDayExit: %v", err)
	}
	return o
}

// TestExtendedHoursBarsDoNotChangePrices 는 spec 「시간외 봉에 극단 가격」 시나리오임(tasks 3.6.1, 리뷰 요청 A).
// 정규장 밖 봉(프리·애프터·NXT·경계 밖 이름표)에 정규장 가격의 ×10·×0.1 과 큰 거래량을 넣어도
// 진입가·시가·갭·지정가 체결·진입일 손절/익절의 직렬화 결과가 시간외 봉을 지운 입력과 바이트 동일해야 함.
// 기대값도 함께 단언함 — 둘 다 빈 값이라 같은 경우를 통과시키지 않기 위함.
func TestExtendedHoursBarsDoNotChangePrices(t *testing.T) {
	t.Run("KR stock", func(t *testing.T) {
		regular := newestFirst(krStockDay(t))
		mixed := newestFirst(krStockDay(t), poisonBars(t, MarketKR, "2026-12-04", "1000", krPoison))
		clean := jsonOf(t, computeKRStock(t, regular))
		dirty := jsonOf(t, computeKRStock(t, mixed))
		if dirty != clean {
			t.Fatalf("extended-hours bars changed KR stock outcomes\n with: %s\n  w/o: %s", dirty, clean)
		}
		want := jsonOf(t, krStockOutcomes{
			Entry:     Outcome{Status: StatusFilled, Label: "09:35", Price: "1000"},
			Open:      Outcome{Status: StatusOK, Label: "09:01", Price: "1010"},
			Limit990:  Outcome{Status: StatusFilled, Label: "10:10", Price: "990"},
			Limit950:  Outcome{Status: StatusExpired, Reason: ReasonLimitNotReached},
			Limit1000: Outcome{Status: StatusFilled, Label: "09:35", Price: "1000"},
			Exit:      Outcome{Status: StatusNone},
		})
		if clean != want {
			t.Fatalf("KR stock outcomes\n got %s\nwant %s", clean, want)
		}
	})

	t.Run("KR index gap", func(t *testing.T) {
		regular := newestFirst(krIndexDay(t))
		mixed := newestFirst(krIndexDay(t), poisonBars(t, MarketKR, "2026-12-04", "2500", krPoison))
		g1, err := KRIndexGap("2026-12-04", regular)
		if err != nil {
			t.Fatalf("KRIndexGap: %v", err)
		}
		g2, err := KRIndexGap("2026-12-04", mixed)
		if err != nil {
			t.Fatalf("KRIndexGap mixed: %v", err)
		}
		if jsonOf(t, g2) != jsonOf(t, g1) {
			t.Fatalf("extended-hours bars changed KR index gap\n with: %s\n  w/o: %s", jsonOf(t, g2), jsonOf(t, g1))
		}
		want := jsonOf(t, GapResult{Status: StatusOK, OpenLabel: "09:01", Open: "2510", CurrentLabel: "09:35", Current: "2450"})
		if jsonOf(t, g1) != want {
			t.Fatalf("KR index gap\n got %s\nwant %s", jsonOf(t, g1), want)
		}
	})

	for _, day := range []string{"2026-12-04", "2026-07-01"} { // EST · EDT
		t.Run("US stock "+day, func(t *testing.T) {
			regular := newestFirst(usStockDay(t, day))
			mixed := newestFirst(usStockDay(t, day), poisonBars(t, MarketUS, day, "100", usPoison))
			clean := jsonOf(t, computeUSStock(t, day, regular))
			dirty := jsonOf(t, computeUSStock(t, day, mixed))
			if dirty != clean {
				t.Fatalf("extended-hours bars changed US stock outcomes\n with: %s\n  w/o: %s", dirty, clean)
			}
			want := jsonOf(t, usStockOutcomes{
				Entry: Outcome{Status: StatusFilled, Label: "10:00", Price: "100.5"},
				Open:  Outcome{Status: StatusOK, Label: "09:31", Price: "101"},
				Exit:  Outcome{Status: StatusNone},
			})
			if clean != want {
				t.Fatalf("US stock outcomes\n got %s\nwant %s", clean, want)
			}
		})
		t.Run("US ONEQ gap "+day, func(t *testing.T) {
			regular := newestFirst(oneqDay(t, day))
			mixed := newestFirst(oneqDay(t, day), poisonBars(t, MarketUS, day, "79.50", usPoison))
			g1, err := USProxyGap(day, regular)
			if err != nil {
				t.Fatalf("USProxyGap: %v", err)
			}
			g2, err := USProxyGap(day, mixed)
			if err != nil {
				t.Fatalf("USProxyGap mixed: %v", err)
			}
			if jsonOf(t, g2) != jsonOf(t, g1) {
				t.Fatalf("extended-hours bars changed ONEQ gap\n with: %s\n  w/o: %s", jsonOf(t, g2), jsonOf(t, g1))
			}
			want := jsonOf(t, GapResult{Status: StatusOK, OpenLabel: "09:33", Open: "80.10", CurrentLabel: "09:58", Current: "79.20", AlphaMin: intp(3), BetaMin: intp(2)})
			if jsonOf(t, g1) != want {
				t.Fatalf("ONEQ gap\n got %s\nwant %s", jsonOf(t, g1), want)
			}
		})
	}
}

// TestZeroVolumeBarsAreEmpty 는 D4 「빈 봉 = 응답에 없는 분 + 0거래량 봉」을 고정함.
// 0거래량 봉을 지운 입력과 결과가 바이트 동일해야 하고, 빈 진입 봉은 직전 값으로 채우지 않고 보류함.
func TestZeroVolumeBarsAreEmpty(t *testing.T) {
	all := krStockDay(t)
	var traded []Bar
	for _, b := range all {
		if b.Volume != "0" {
			traded = append(traded, b)
		}
	}
	if len(traded) != len(all)-11 {
		t.Fatalf("fixture should carry 11 zero-volume bars, got %d", len(all)-len(traded))
	}
	if a, b := jsonOf(t, computeKRStock(t, all)), jsonOf(t, computeKRStock(t, traded)); a != b {
		t.Fatalf("zero-volume bars changed KR outcomes\n with: %s\n  w/o: %s", a, b)
	}

	// 진입 봉이 0거래량 자리채움이거나 아예 없으면 보류(직전 봉 09:34 의 값으로 채우지 않음).
	for name, mutate := range map[string]func([]Bar) []Bar{
		"zero-volume entry bar": func(bs []Bar) []Bar { return replaceLabel(bs, "09:35", flatBar("", "1000", "0")) },
		"missing entry bar":     func(bs []Bar) []Bar { return dropLabel(bs, "09:35") },
	} {
		got, err := EntryPrice(MarketKR, "2026-12-04", mutate(krStockDay(t)))
		if err != nil {
			t.Fatalf("%s: EntryPrice: %v", name, err)
		}
		want := Outcome{Status: StatusHeld, Reason: ReasonEntryMinuteMissing, Label: "09:35"}
		if got != want {
			t.Errorf("%s: EntryPrice = %+v, want %+v", name, got, want)
		}
	}

	// 첫 봉 09:01 이 0거래량이면 시가는 다음 실제 체결 봉(09:02)의 시가임.
	open, err := SessionOpen(MarketKR, "2026-12-04", replaceLabel(krStockDay(t), "09:01", flatBar("", "500", "0")))
	if err != nil {
		t.Fatalf("SessionOpen: %v", err)
	}
	if want := (Outcome{Status: StatusOK, Label: "09:02", Price: "1000"}); open != want {
		t.Errorf("SessionOpen with zero-volume 09:01 = %+v, want %+v", open, want)
	}

	// KOSPI 지수 09:01~09:35 에 빈 봉(없음·0거래량)이 하나라도 있으면 갭 판정 불가.
	for name, bars := range map[string][]Bar{
		"missing 09:20":     dropLabel(krIndexDay(t), "09:20"),
		"zero-volume 09:20": replaceLabel(krIndexDay(t), "09:20", flatBar("", "2500", "0")),
		"missing 09:01":     dropLabel(krIndexDay(t), "09:01"),
		"missing 09:35":     dropLabel(krIndexDay(t), "09:35"),
	} {
		got, err := KRIndexGap("2026-12-04", bars)
		if err != nil {
			t.Fatalf("%s: KRIndexGap: %v", name, err)
		}
		if got.Status != StatusUnavailable || got.Reason != ReasonGapIndexMinuteMissing || got.Open != "" || got.Current != "" {
			t.Errorf("%s: KRIndexGap = %s, want unavailable/%s without prices", name, jsonOf(t, got), ReasonGapIndexMinuteMissing)
		}
	}
}

// TestUSProxyGapOffsets 는 ONEQ 첫·마지막 체결 오프셋 α·β 의 5분 경계를 고정함(design D4, spec 「ONEQ 첫 체결이 늦음」).
func TestUSProxyGapOffsets(t *testing.T) {
	day := "2026-12-04"
	mk := func(labels ...string) []Bar {
		return dayBars(t, MarketUS, day, labels, "80", "100", nil)
	}
	cases := []struct {
		name string
		bars []Bar
		want GapResult
	}{
		{"alpha 5 ok", mk("09:35", "09:58"), GapResult{Status: StatusOK, OpenLabel: "09:35", Open: "80", CurrentLabel: "09:58", Current: "80", AlphaMin: intp(5), BetaMin: intp(2)}},
		{"alpha 6 late", mk("09:36", "09:58"), GapResult{Status: StatusUnavailable, Reason: ReasonGapProxyFirstLate, AlphaMin: intp(6), BetaMin: intp(2)}},
		{"beta 5 ok", mk("09:31", "09:55", "10:01"), GapResult{Status: StatusOK, OpenLabel: "09:31", Open: "80", CurrentLabel: "09:55", Current: "80", AlphaMin: intp(1), BetaMin: intp(5)}},
		{"beta 6 early", mk("09:31", "09:54", "10:01"), GapResult{Status: StatusUnavailable, Reason: ReasonGapProxyLastEarly, AlphaMin: intp(1), BetaMin: intp(6)}},
		{"beta 0 at 10:00", mk("09:31", "10:00"), GapResult{Status: StatusOK, OpenLabel: "09:31", Open: "80", CurrentLabel: "10:00", Current: "80", AlphaMin: intp(1), BetaMin: intp(0)}},
		{"no trade until 10:00", mk("10:01", "11:00"), GapResult{Status: StatusUnavailable, Reason: ReasonGapProxyFirstLate}},
		// 0거래량 봉은 체결이 아니므로 첫·마지막 체결로 치지 않음(D4 빈 봉 정의는 US 에도 같음).
		{"zero-volume bars are not trades", append(mk("09:36", "09:54"), dayBars(t, MarketUS, day, []string{"09:31", "09:59"}, "1", "0", nil)...),
			GapResult{Status: StatusUnavailable, Reason: ReasonGapProxyFirstLate, AlphaMin: intp(6), BetaMin: intp(6)}},
	}
	for _, c := range cases {
		got, err := USProxyGap(day, c.bars)
		if err != nil {
			t.Fatalf("%s: USProxyGap: %v", c.name, err)
		}
		if jsonOf(t, got) != jsonOf(t, c.want) {
			t.Errorf("%s:\n got %s\nwant %s", c.name, jsonOf(t, got), jsonOf(t, c.want))
		}
	}
}

// TestEntryDayExitPrimitive 는 진입일 손절·익절 원시 함수의 체결 규칙을 고정함(design D4 매도, 분봉 적용).
// 진입 시각 이하 봉은 보지 않음, 손절 체결가 = min(손절가, 그 봉 시가), 같은 봉에 둘 다 닿으면 손절 먼저.
func TestEntryDayExitPrimitive(t *testing.T) {
	base := func(ov map[string]Bar) []Bar {
		return dayBars(t, MarketKR, "2026-12-04", regularLabels(MarketKR), "1000", "100", ov)
	}
	cases := []struct {
		name string
		bars []Bar
		want Outcome
	}{
		{"bars at or before entry ignored", base(map[string]Bar{
			"09:30": {Open: "1000", High: "1300", Low: "800", Close: "1000", Volume: "10"},
			"09:35": {Open: "1000", High: "1300", Low: "800", Close: "1000", Volume: "10"},
		}), Outcome{Status: StatusNone}},
		{"stop at stop price", base(map[string]Bar{"11:00": {Open: "900", High: "900", Low: "870", Close: "875", Volume: "10"}}),
			Outcome{Status: StatusStop, Label: "11:00", Price: "880"}},
		{"stop gap below fills at open", base(map[string]Bar{"11:00": {Open: "860", High: "870", Low: "850", Close: "855", Volume: "10"}}),
			Outcome{Status: StatusStop, Label: "11:00", Price: "860"}},
		{"take profit at limit", base(map[string]Bar{"13:00": {Open: "1150", High: "1210", Low: "1150", Close: "1190", Volume: "10"}}),
			Outcome{Status: StatusTakeProfit, Label: "13:00", Price: "1200"}},
		{"same bar stop first", base(map[string]Bar{"13:00": {Open: "1000", High: "1250", Low: "870", Close: "1000", Volume: "10"}}),
			Outcome{Status: StatusStop, Label: "13:00", Price: "880"}},
		{"zero-volume bar ignored", base(map[string]Bar{"11:00": flatBar("", "100", "0")}), Outcome{Status: StatusNone}},
	}
	for _, c := range cases {
		got, err := EntryDayExit(MarketKR, "2026-12-04", c.bars, "09:35", "880", "1200")
		if err != nil {
			t.Fatalf("%s: EntryDayExit: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func replaceLabel(bars []Bar, hhmm string, nb Bar) []Bar {
	out := make([]Bar, 0, len(bars))
	for _, b := range bars {
		if b.Timestamp[11:16] == hhmm {
			nb.Timestamp = b.Timestamp
			b = nb
		}
		out = append(out, b)
	}
	return out
}

func dropLabel(bars []Bar, hhmm string) []Bar {
	out := make([]Bar, 0, len(bars))
	for _, b := range bars {
		if b.Timestamp[11:16] != hhmm {
			out = append(out, b)
		}
	}
	return out
}

// TestReviewFollowUps 는 gstack 리뷰(2026-12-07)가 짚은 시험 구멍을 고정함.
func TestReviewFollowUps(t *testing.T) {
	day := "2026-12-04"
	// 지정가: 진입 전 봉(09:20)과 09:35 봉 저가가 지정가 아래여도 그 봉들로 체결하지 않음(09:35 는 종가만 봄).
	bars := dayBars(t, MarketKR, day, regularLabels(MarketKR), "1000", "100", map[string]Bar{
		"09:20": {Open: "1000", High: "1000", Low: "980", Close: "1000", Volume: "10"},
		"09:35": {Open: "1001", High: "1002", Low: "995", Close: "1000", Volume: "300"},
		"10:10": {Open: "1000", High: "1000", Low: "985", Close: "995", Volume: "700"},
	})
	if got, err := LimitFill(MarketKR, day, bars, "996"); err != nil || got != (Outcome{Status: StatusFilled, Label: "10:10", Price: "996"}) {
		t.Errorf("LimitFill pre-entry bars: got %+v err %v, want filled 10:10 @996", got, err)
	}

	// 시가: 진입 시각까지 체결이 없으면 판정 불가(진입 뒤 봉을 시가로 쓰지 않음).
	if got, err := SessionOpen(MarketKR, day, dayBars(t, MarketKR, day, []string{"09:36"}, "1000", "10", nil)); err != nil || got != (Outcome{Status: StatusUnavailable, Reason: ReasonOpenMinuteMissing}) {
		t.Errorf("SessionOpen after entry only: got %+v err %v, want unavailable/%s", got, err, ReasonOpenMinuteMissing)
	}

	// 진입일 손절·익절은 경계값에서 닿은 것으로 봄(저가 = 손절가, 고가 = 익절가).
	for name, c := range map[string]struct {
		ov   Bar
		want Outcome
	}{
		"low equals stop": {Bar{Open: "900", High: "900", Low: "880", Close: "890", Volume: "10"}, Outcome{Status: StatusStop, Label: "11:00", Price: "880"}},
		"high equals tp":  {Bar{Open: "1150", High: "1200", Low: "1150", Close: "1190", Volume: "10"}, Outcome{Status: StatusTakeProfit, Label: "11:00", Price: "1200"}},
	} {
		bs := dayBars(t, MarketKR, day, regularLabels(MarketKR), "1000", "100", map[string]Bar{"11:00": c.ov})
		if got, err := EntryDayExit(MarketKR, day, bs, "09:35", "880", "1200"); err != nil || got != c.want {
			t.Errorf("%s: got %+v err %v, want %+v", name, got, err, c.want)
		}
	}

	// 10진 표기: big.Rat 은 받지만 공식 응답 형식이 아닌 값(지수·분수·부호)은 거절함.
	for _, v := range []string{"1e3", "1/3", "-5", "+5", ""} {
		if _, err := LimitFill(MarketKR, day, nil, v); err == nil {
			t.Errorf("limit %q accepted", v)
		}
		if _, err := RegularBars(MarketKR, day, []Bar{{Timestamp: "2026-12-04T09:35:00.000+09:00", Open: "1", High: "1", Low: "1", Close: "1", Volume: v}}); err == nil {
			t.Errorf("volume %q accepted", v)
		}
	}

	// 날짜 형식이 틀리면 「보류」로 위장하지 않고 오류를 냄.
	for _, d := range []string{"2026-12-4", "garbage", ""} {
		if _, err := EntryPrice(MarketKR, d, krStockDay(t)); err == nil {
			t.Errorf("EntryPrice accepted day %q", d)
		}
		if _, err := IsRegularLabel(MarketKR, d, "2026-12-04T09:35:00.000+09:00"); err == nil {
			t.Errorf("IsRegularLabel accepted day %q", d)
		}
	}
}
