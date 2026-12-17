package main

// r1h_daily_guard_test.go 는 외부 리뷰 셋째 묶음 지적 3 「가」(사람 회신 2026-12-17 3번)의 시험임: 일봉 고가 < 저가는 parseSeries 의 값 결함이고
// 기존 값 결함과 같은 길로 감(기록 코드 daily_invalid 그대로 — Manager 결정 (가) · (나)). 고가 = 저가(상하한가 종목)는 결함이 아니고,
// 넓은 관계(시가 · 종가가 고저 밖)는 아직 보지 않음(회신 「5.2 실측 뒤에 정한다」). 입력은 전부 지어낸 값.

import (
	"strings"
	"testing"
)

// r1hDays 는 parseSeries 단위 시험의 지어낸 거래일 셋임.
var r1hDays = []string{"2027-01-04", "2027-01-05", "2027-01-06"}

// TestR1hParseSeriesHighBelowLow 는 고가 < 저가 봉 하나가 종목 일봉 전체를 오류로 돌리고, 문구에 그 봉 날짜 · 고가 · 저가가 들어감을 고정함.
// 결함 봉이 첫 자리 · 가운데 · 마지막 자리인 세 경우 모두(입력은 최신 먼저라 읽는 순서로도 첫 · 가운데 · 끝) — 가드가 봉 위치에 달리는 편집(K5b: 첫 봉 건너뜀)을 잡게.
func TestR1hParseSeriesHighBelowLow(t *testing.T) {
	for at := range r1hDays {
		specs := []dspec{flatSpec("100", "1"), flatSpec("100", "1"), flatSpec("100", "1")}
		specs[at] = dspec{"100", "95", "105", "100", "1"}
		s, err := parseSeries(MarketKR, dailyFor(t, MarketKR, r1hDays, specs))
		if err == nil {
			t.Errorf("%s 의 고가 95 < 저가 105 봉을 받음: %d 봉", r1hDays[at], len(s))
			continue
		}
		if want := "a233: daily bar " + r1hDays[at] + " high 95 below low 105"; err.Error() != want {
			t.Errorf("오류 %q, want %q", err, want)
		}
	}
}

// TestR1hDailyHighEqualsLowAccepted 는 고가 = 저가 봉(상하한가 종목에서 실제로 나옴)이 결함이 아니고 네 값이 그대로 읽힘을 직접 단언함
// (가드를 「<=」 로 바꾸는 변이를 panic 이 아니라 이 단언이 잡게).
func TestR1hDailyHighEqualsLowAccepted(t *testing.T) {
	bars := dailyFor(t, MarketKR, r1hDays[:1], []dspec{{"130", "130", "130", "130", "5"}})
	s, err := parseSeries(MarketKR, bars)
	if err != nil {
		t.Fatalf("고가 = 저가 봉을 거부함: %v", err)
	}
	if len(s) != 1 || s[0].date != r1hDays[0] {
		t.Fatalf("봉 %+v, want %s 하나", s, r1hDays[0])
	}
	for name, v := range map[string]string{"open": s[0].open.RatString(), "high": s[0].high.RatString(), "low": s[0].low.RatString(), "close": s[0].close.RatString(), "vol": s[0].vol.RatString()} {
		want := "130"
		if name == "vol" {
			want = "5"
		}
		if v != want {
			t.Errorf("%s = %s, want %s", name, v, want)
		}
	}
}

// TestR1hDailyWideRelationNotChecked 는 넓은 관계 넷(종가 < 저가 · 종가 > 고가 · 시가 < 저가 · 시가 > 고가)을 지금은 보지 않음을 하나씩 고정함
// (각각 오류가 아니고 네 값이 그대로 읽힘) — 그 검사는 5.2 실측 뒤에 정함. 봉마다 위반은 하나뿐(나머지 관계는 맞음).
func TestR1hDailyWideRelationNotChecked(t *testing.T) {
	for _, c := range []struct {
		name string
		bar  dspec
	}{
		{"종가 < 저가", dspec{"100", "110", "90", "85", "1"}},
		{"종가 > 고가", dspec{"100", "110", "90", "115", "1"}},
		{"시가 < 저가", dspec{"85", "110", "90", "100", "1"}},
		{"시가 > 고가", dspec{"115", "110", "90", "100", "1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, err := parseSeries(MarketKR, dailyFor(t, MarketKR, r1hDays[:1], []dspec{c.bar}))
			if err != nil {
				t.Fatalf("넓은 관계 위반 봉을 거부함(넣지 않는 검사): %v", err)
			}
			if len(s) != 1 {
				t.Fatalf("봉 %d 개, want 1", len(s))
			}
			got := strings.Join([]string{s[0].open.RatString(), s[0].high.RatString(), s[0].low.RatString(), s[0].close.RatString()}, " ")
			if want := strings.Join([]string{c.bar.o, c.bar.h, c.bar.l, c.bar.c}, " "); got != want {
				t.Errorf("시가 · 고가 · 저가 · 종가 %s, want %s", got, want)
			}
		})
	}
}

// r1hWith 는 krWorld(신호일 days[299] · 체결일 days[300] · 둘째 날 days[301]) 에서 종목 sym 의 일봉을 bars 로 바꾼 입력을 만드는 도우미임.
func r1hWith(w world, day int, extraA []CandidateA, sym string, bars []DailyBar) DayInput {
	in := w.sc.input(w.sc.days[day], append(append([]CandidateA{}, w.candA...), extraA...), w.candB)
	daily := map[string][]DailyBar{}
	for k, v := range in.Daily {
		daily[k] = v
	}
	daily[sym] = bars
	in.Daily = daily
	return in
}

// TestR1hDailyInvalidCandidateOnly 는 후보(비보유 · 대기 주문 없음) 종목의 고가 < 저가 봉이 그 종목만 판정 불가로 두고
// (이벤트 signal_unavailable · 사유 글자 "daily_invalid" · detail 에 봉 날짜), 같은 날 다른 후보의 판정 · 원장은 깨끗한 입력과 같음을 고정함.
// D 뒤 날짜의 결함 봉도 같음(newDayCtx 는 전 봉을 해석한 뒤 upTo 로 자름 — 기존 값 결함과 같은 동작, 이 로트에서 바꾸지 않음).
func TestR1hDailyInvalidCandidateOnly(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	specs := func(badAt int) []dspec {
		out := make([]dspec, len(d))
		for i := range out {
			out[i] = flatSpec("1000", "1000")
		}
		if badAt >= 0 {
			out[badAt] = dspec{"1000", "990", "1010", "1000", "1000"} // 고가 990 < 저가 1010
		}
		return out
	}
	clean, cleanLog, err := AdvanceDay(NewLedger(), r1hWith(w, 299, []CandidateA{candA("Q")}, "Q", dailyFor(t, MarketKR, d, specs(-1))), w.fills(t, d[299], false))
	if err != nil {
		t.Fatal(err)
	}
	others := func(sigs []CandidateSignal) string {
		var out []CandidateSignal
		for _, s := range sigs {
			if s.Symbol != "Q" {
				out = append(out, s)
			}
		}
		return jsonOf(t, out)
	}
	if q := sigOf(t, cleanLog.Signals, "Q"); q.Reason == "daily_invalid" {
		t.Fatalf("픽스처: 깨끗한 Q 신호 %+v", q)
	}
	for _, c := range []struct {
		name  string
		badAt int
	}{{"D 전 봉", 150}, {"D 봉", 299}, {"D 뒤 봉", 301}} {
		t.Run(c.name, func(t *testing.T) {
			bad, badLog, err := AdvanceDay(NewLedger(), r1hWith(w, 299, []CandidateA{candA("Q")}, "Q", dailyFor(t, MarketKR, d, specs(c.badAt))), w.fills(t, d[299], false))
			if err != nil {
				t.Fatalf("후보 결함 일봉이 단계를 멈춤: %v", err)
			}
			if q := sigOf(t, badLog.Signals, "Q"); q.Pass || q.Reason != "daily_invalid" {
				t.Errorf("Q 신호 %+v, want 통과 아님 · daily_invalid", q)
			}
			ev := eventsOf([]DayLog{badLog}, EventSignalUnavailable)
			if len(ev) != 1 || ev[0].Symbol != "Q" || ev[0].Reason != "daily_invalid" || !strings.Contains(ev[0].Detail, d[c.badAt]) || !strings.Contains(ev[0].Detail, "high 990 below low 1010") {
				t.Errorf("이벤트 %+v, want Q daily_invalid 하나(detail 에 %s · 고가 · 저가)", ev, d[c.badAt])
			}
			if o := others(badLog.Signals); o != others(cleanLog.Signals) || o == "null" {
				t.Errorf("다른 후보 판정이 바뀜:\n%s\n%s", o, others(cleanLog.Signals))
			}
			if jsonOf(t, bad) != jsonOf(t, clean) {
				t.Errorf("원장이 바뀜:\n%s\n%s", jsonOf(t, bad), jsonOf(t, clean))
			}
		})
	}
}

// r1hPSpecs 는 krWorld 의 P 일봉(눌림 신호 300봉 + 보유 이틀)에서 days[at] 봉만 바꾼 것임.
func r1hPSpecs(at int, bar dspec) []dspec {
	held := dspec{"1270", "1275", "1265", "1270", "1000"}
	out := append(laneAPullback(300), held, held)
	out[at] = bar
	return out
}

// TestR1hDailyInvalidHeldStopsPhase 는 보유 종목 · 대기 주문 종목의 고가 < 저가 일봉이 그 단계를 오류로 멈추고(원장 미전진 · 매도 0)
// 오류 문구에 종목 · 봉 날짜가 들어감을 고정함. 대조: 같은 자리의 고저가 맞는 봉(같은 종가 800)이면 신호 단계가
// 목표 익절 뒤 20일선 이탈 전량 매도(ma20_break)를 냄 — 가드가 없으면 결함 종가로 그 매도가 나는 픽스처임을 같은 시험이 보임.
func TestR1hDailyInvalidHeldStopsPhase(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	badBar := dspec{"1000", "900", "1000", "800", "1000"}  // 고가 900 < 저가 1000, 종가 800(20일선 1270 근처 아래)
	goodBar := dspec{"1000", "1000", "800", "800", "1000"} // 같은 종가, 고저 맞음
	pBars := func(at int, bar dspec) []DailyBar { return dailyFor(t, MarketKR, d, r1hPSpecs(at, bar)) }
	wantErr := func(t *testing.T, err error, day string) {
		t.Helper()
		if err == nil {
			t.Fatal("결함 일봉이 단계를 통과함")
		}
		for _, s := range []string{"daily P", day, "below low"} {
			if !strings.Contains(err.Error(), s) {
				t.Errorf("오류 %q 에 %q 없음", err, s)
			}
		}
	}

	// 보유: 체결일(days[300]) 뒤 A 가 P 를 보유. 둘째 날(days[301]) 13:00 고가 1272 = 목표가 → 절반 익절(target_hit).
	held, _ := w.run(t, 299, 300, false)
	if len(held.Accounts[0].Positions) != 1 || held.Accounts[0].Positions[0].Symbol != "P" {
		t.Fatalf("픽스처: A 보유 %+v", held.Accounts[0].Positions)
	}
	f301 := w.fills(t, d[301], false)

	t.Run("보유 D 봉 — 신호 단계", func(t *testing.T) {
		good := r1hWith(w, 301, nil, "P", pBars(301, goodBar))
		mid, _, err := FillPhase(held, good, f301)
		if err != nil {
			t.Fatal(err)
		}
		if !mid.Accounts[0].Positions[0].TargetHit {
			t.Fatalf("픽스처: P 목표 익절 안 됨 %+v", mid.Accounts[0].Positions[0])
		}
		next, _, err := SignalPhase(mid, good)
		if err != nil {
			t.Fatal(err)
		}
		if o := next.Accounts[0].Orders; len(o) != 1 || o[0].Symbol != "P" || o[0].Side != SideSell || o[0].Reason != "ma20_break" {
			t.Fatalf("대조(고저 맞는 종가 800): 주문 %+v, want P ma20_break 매도 하나", o)
		}

		bad := r1hWith(w, 301, nil, "P", pBars(301, badBar))
		mid2, _, err := FillPhase(held, bad, f301) // 체결 단계는 D 봉을 안 씀 — 통과
		if err != nil {
			t.Fatalf("D 봉만 결함인데 체결 단계가 멈춤: %v", err)
		}
		got, log, err := SignalPhase(mid2, bad)
		wantErr(t, err, d[301])
		if len(got.Accounts) != 0 || len(log.Events) != 0 || len(log.Trades) != 0 {
			t.Errorf("오류인데 원장 · 기록을 돌려줌: %+v %+v", got, log)
		}
	})
	t.Run("보유 D 뒤 봉 — 신호 단계", func(t *testing.T) {
		// D = days[300] 의 신호 단계에 D 뒤(days[301]) 결함 봉 — newDayCtx 가 전 봉을 해석하므로 보유 종목이면 단계 오류(기존 값 결함과 같음).
		mid, _, err := FillPhase(func() Ledger { l, _ := w.run(t, 299, 299, false); return l }(), r1hWith(w, 300, nil, "P", pBars(301, badBar)), w.fills(t, d[300], false))
		if err != nil {
			t.Fatalf("D 뒤 봉 결함인데 체결 단계가 멈춤: %v", err)
		}
		_, _, err = SignalPhase(mid, r1hWith(w, 300, nil, "P", pBars(301, badBar)))
		wantErr(t, err, d[301])
	})
	t.Run("보유 D−1 봉 — 체결 단계", func(t *testing.T) {
		got, log, err := FillPhase(held, r1hWith(w, 301, nil, "P", pBars(300, badBar)), f301)
		wantErr(t, err, d[300])
		if len(got.Accounts) != 0 || len(log.Trades) != 0 {
			t.Errorf("오류인데 원장 · 체결을 돌려줌: %+v %+v", got, log)
		}
	})

	// 대기 주문: 신호일(days[299]) 뒤 A 가 P 진입 주문을 들고 있음(보유 아님).
	pending, _ := w.run(t, 299, 299, false)
	if len(pending.Accounts[0].Orders) != 1 || pending.Accounts[0].Orders[0].Symbol != "P" || len(pending.Accounts[0].Positions) != 0 {
		t.Fatalf("픽스처: A 주문 %+v 보유 %+v", pending.Accounts[0].Orders, pending.Accounts[0].Positions)
	}
	t.Run("대기 D−1 봉 — 체결 단계", func(t *testing.T) {
		got, log, err := FillPhase(pending, r1hWith(w, 300, nil, "P", pBars(299, badBar)), w.fills(t, d[300], false))
		wantErr(t, err, d[299])
		if len(got.Accounts) != 0 || len(log.Trades) != 0 {
			t.Errorf("오류인데 원장 · 체결을 돌려줌: %+v %+v", got, log)
		}
	})
	t.Run("대기 D 봉 — 신호 단계", func(t *testing.T) {
		// 대기 주문 종목은 체결 단계에서 매수되어 보유가 되거나 주문이 남음 — 어느 쪽이든 신호 단계가 그 종목 결함 D 봉에서 멈춤.
		in := r1hWith(w, 300, nil, "P", pBars(300, badBar))
		mid, _, err := FillPhase(pending, in, w.fills(t, d[300], false))
		if err != nil {
			t.Fatalf("D 봉만 결함인데 체결 단계가 멈춤: %v", err)
		}
		_, _, err = SignalPhase(mid, in)
		wantErr(t, err, d[300])
	})
}

// r1hHeadLine 은 리포트에서 prefix 로 시작하는 줄 하나를 돌려줌(없거나 둘 이상이면 실패).
func r1hHeadLine(t *testing.T, out, prefix string) string {
	t.Helper()
	var got []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, prefix) {
			got = append(got, l)
		}
	}
	if len(got) != 1 {
		t.Fatalf("%q 로 시작하는 줄 %d 개, want 1\n%s", prefix, len(got), out)
	}
	return got[0]
}

// TestR1hReportDailyInvalidLine 은 한계 머리말의 결함 일봉 줄 글자 그대로와 셈을 고정함: 신호 단계 이벤트 signal_unavailable · 사유 daily_invalid 만
// 시장 · 날 · 종목마다 한 번 셈(같은 날 같은 종목 두 기록은 1) — 다른 사유(daily_missing · daily_bar_missing)의 signal_unavailable 과
// 다른 종류 이벤트의 daily_invalid 는 세지 않음(섞은 픽스처에서 그 건수만 늘어남). 0 이면 0 과 「없음」, 상태 없는 시장은 「기록 없음」.
func TestR1hReportDailyInvalidLine(t *testing.T) {
	const prefix = "- 결함 일봉(daily_bar_malformed — 기록 코드 daily_invalid, 종목 · 날 단위 — 읽기는 첫 결함에서 멈추므로 봉 수가 아님): "
	const tail = " — 보유 · 대기 종목의 결함 일봉은 단계를 멈추므로(실행 오류) 이 수에 없음"
	ev := func(acc, sym, reason string) Event {
		return Event{Account: acc, Market: MarketKR, Symbol: sym, Kind: EventSignalUnavailable, Reason: reason}
	}
	other := []Event{ev("", "Y", "daily_missing"), ev(AccountA, "Z", "daily_bar_missing"), {Market: MarketKR, Symbol: "V", Kind: EventHeld, Reason: "daily_invalid"}}
	build := func(t *testing.T, defects bool, us bool) string {
		root := t.TempDir()
		days := []string{"2027-01-04", "2027-01-05"}
		for i, d := range days {
			evs := append([]Event{}, other...)
			if defects {
				if i == 0 {
					evs = append(evs, ev("", "X", "daily_invalid"), ev(AccountA, "X", "daily_invalid")) // 같은 날 같은 종목 두 기록 — 1
				} else {
					evs = append(evs, ev("", "X", "daily_invalid"), ev("", "W", "daily_invalid"))
				}
			}
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1]}}})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1]}}, events: evs})
			if us {
				writeSynth(t, root, MarketUS, d, StageFills, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1]}}})
				writeSynth(t, root, MarketUS, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1]}}})
			}
		}
		out, err := Report(root, days[1])
		if err != nil {
			t.Fatal(err)
		}
		return r1hHeadLine(t, out, prefix)
	}
	for _, c := range []struct {
		name        string
		defects, us bool
		want        string
	}{
		{"섞음 · US 0", true, true, "KR 종목·날 3 · 종목 W, X · US 종목·날 0 · 종목 없음"},
		{"다른 사유만 · US 0", false, true, "KR 종목·날 0 · 종목 없음 · US 종목·날 0 · 종목 없음"},
		{"섞음 · US 기록 없음", true, false, "KR 종목·날 3 · 종목 W, X · US " + reportNoRecord},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := build(t, c.defects, c.us); got != prefix+c.want+tail {
				t.Errorf("줄\n%q\nwant\n%q", got, prefix+c.want+tail)
			}
		})
	}
}

// TestR1hReportDailyInvalidFromSignalPhase 는 리포트 셈이 신호 단계가 실제로 남긴 기록(SignalPhase 의 사유 리터럴)을 읽음을 고정함 —
// 기록 자리와 리포트의 사유 글자가 갈리면(한쪽만 바뀜) 이 시험이 깨짐.
func TestR1hReportDailyInvalidFromSignalPhase(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	specs := make([]dspec, len(d))
	for i := range specs {
		specs[i] = flatSpec("1000", "1000")
	}
	specs[150] = dspec{"1000", "990", "1010", "1000", "1000"}
	_, log, err := AdvanceDay(NewLedger(), r1hWith(w, 299, []CandidateA{candA("Q")}, "Q", dailyFor(t, MarketKR, d, specs)), w.fills(t, d[299], false))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d[299], StageFills, synthStage{in: StageInput{Day: DayInput{TradingDays: d[:300]}}})
	writeSynth(t, root, MarketKR, d[299], stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: d[:300]}}, events: log.Events})
	out, err := Report(root, d[299])
	if err != nil {
		t.Fatal(err)
	}
	got := r1hHeadLine(t, out, "- 결함 일봉(daily_bar_malformed")
	if !strings.Contains(got, "KR 종목·날 1 · 종목 Q · US ") {
		t.Errorf("줄 %q, want KR 종목·날 1 · 종목 Q", got)
	}
}
