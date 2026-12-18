package main

// r1i_chain_test.go 는 r1i ⑤(처음 브리프 1부 (가)(나)(마) · 거절 표 1~4)와 (3) 다시 계산 실패 분류의 시험임:
// 공급자가 D 달력의 직전 영업일(P1)부터 previousBusinessDay 사슬을 마지막으로 쓴 날 L 까지 따라가고, 거래일 목록 = 사슬 ∪ 마지막 단계 저장 목록 ∪
// 지수 봉 날짜 ∪ {D}. 지수 봉이 없는 거래일이 목록에 남아 생산 경로에서 index_bar_missing 이 실제로 남(사유 글자는 글자 그대로 단언).
// 실호출 0 — 공식 API 는 로컬 fixture, 달력 스텁의 직전 · 다음 영업일은 그 시험의 거래일 목록에서 냄.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// r1iCalendarDates 는 fixture 가 받은 달력 요청의 날짜(받은 순서)임.
func r1iCalendarDates(f *officialFixture) []string {
	var out []string
	for i := range f.hitCount() {
		if u := f.hit(i); strings.Contains(u.Path, "/market-calendar/") {
			out = append(out, u.Query().Get("date"))
		}
	}
	return out
}

// r1iWritten 은 마지막으로 쓴 단계가 (last, signals) 인 검증 결과임(저장 목록 days).
func r1iWritten(last string, days ...string) verifiedMarket {
	return verifiedMarket{refs: []stageRef{{day: last, stage: stageSignals}}, days: days}
}

// TestR1iChainRejects 는 거절 표 1~3 행(과 사슬 위 지난 날 달력 실패의 갈래 · 걸음 상한)을 글자 그대로 고정함 — 모두 그 시장 그날 실행 오류.
func TestR1iChainRejects(t *testing.T) {
	const d = "2025-10-27"
	days := []string{}
	for i := 15; i >= 0; i-- {
		days = append(days, calendarDayShift(d, -i))
	}
	const tail = " — 그 시장 그날 실행 오류, 아무것도 안 씀"
	for _, c := range []struct {
		name string
		prev verifiedMarket
		cal  map[string]string // 덮어쓸 KR 달력(빈 글자 = 지움)
		want string
	}{
		{"row 1: D prev empty", verifiedMarket{}, map[string]string{d: calendarJSON(MarketKR, d, "", "2025-10-28")},
			`a233: KR 2025-10-27 trading_days_undecidable: 2025-10-27 달력의 직전 영업일 "" 이 날짜가 아니거나 그날보다 앞서지 않음` + tail},
		{"row 1: D prev not a date", verifiedMarket{}, map[string]string{d: calendarJSON(MarketKR, d, "20251026", "2025-10-28")},
			`a233: KR 2025-10-27 trading_days_undecidable: 2025-10-27 달력의 직전 영업일 "20251026" 이 날짜가 아니거나 그날보다 앞서지 않음` + tail},
		{"row 1: D prev on that day", r1iWritten("2025-10-20"), map[string]string{d: calendarJSON(MarketKR, d, d, "2025-10-28")},
			`a233: KR 2025-10-27 trading_days_undecidable: 2025-10-27 달력의 직전 영업일 "2025-10-27" 이 날짜가 아니거나 그날보다 앞서지 않음` + tail},
		{"row 1: D prev after that day", verifiedMarket{}, map[string]string{d: calendarJSON(MarketKR, d, "2025-10-28", "2025-10-28")},
			`a233: KR 2025-10-27 trading_days_undecidable: 2025-10-27 달력의 직전 영업일 "2025-10-28" 이 날짜가 아니거나 그날보다 앞서지 않음` + tail},
		{"row 1 on the chain: past day prev empty", r1iWritten("2025-10-24"), map[string]string{"2025-10-26": calendarJSON(MarketKR, "2025-10-26", "", d)},
			`a233: KR 2025-10-27 trading_days_undecidable: 2025-10-26 달력의 직전 영업일 "" 이 날짜가 아니거나 그날보다 앞서지 않음` + tail},
		{"row 2: past day calendar missing (404)", r1iWritten("2025-10-24"), map[string]string{"2025-10-25": ""},
			"a233: KR 2025-10-27 trading_days_undecidable: 사슬 위 지난 날 2025-10-25 달력 unconfirmed (official_api_404)" + tail},
		{"row 2: past day calendar closed", r1iWritten("2025-10-24"), map[string]string{"2025-10-26": runCalendarJSON(MarketKR, "2025-10-19")},
			"a233: KR 2025-10-27 trading_days_undecidable: 사슬 위 지난 날 2025-10-26 달력 closed (today_date_mismatch)" + tail},
		{"row 2: past day regular window missing", r1iWritten("2025-10-24"), map[string]string{"2025-10-26": `{"today":{"date":"2025-10-26"},"previousBusinessDay":{"date":"2025-10-25"}}`},
			"a233: KR 2025-10-27 trading_days_undecidable: 사슬 위 지난 날 2025-10-26 달력 undecidable (regular_market_missing)" + tail},
		{"row 3: chain skips L", r1iWritten("2025-10-24"), map[string]string{"2025-10-26": calendarJSON(MarketKR, "2025-10-26", "2025-10-23", d)},
			"a233: KR 2025-10-27 trading_days_undecidable: 직전 영업일 사슬이 마지막으로 쓴 날 2025-10-24 를 건너뜀(2025-10-26 의 직전 영업일 2025-10-23)" + tail},
		{"row 3: P1 already before L", r1iWritten("2025-10-26"), map[string]string{d: calendarJSON(MarketKR, d, "2025-10-25", "2025-10-28")},
			"a233: KR 2025-10-27 trading_days_undecidable: 직전 영업일 사슬이 마지막으로 쓴 날 2025-10-26 를 건너뜀(2025-10-27 의 직전 영업일 2025-10-25)" + tail},
		{"step cap: 11 missing days", r1iWritten("2025-10-15"), nil,
			"a233: KR 2025-10-27 trading_days_undecidable: 직전 영업일 사슬이 11 걸음 안에 마지막으로 쓴 날 2025-10-15 에 닿지 않음 — 빠진 거래일이 10 일을 넘음(max 10)" + tail},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRunWorld(t, days)
			for k, v := range c.cal {
				if v == "" {
					delete(w.f.calendar, "KR|"+k)
				} else {
					w.f.calendar["KR|"+k] = v
				}
			}
			a, _ := officialTestAdapter(t, w.f, 1000)
			s, err := newOfficialSupplier(context.Background(), a, lateRec(d), MarketKR, w.state, d, c.prev)
			if s != nil || err == nil || err.Error() != c.want {
				t.Errorf("err = %v\nwant %s", err, c.want)
			}
		})
	}
	// 걸음 상한: 11 걸음째(L 아닌 날)에서 멈추고 그 날의 달력은 부르지 않음 — D 와 그 앞 10 일만.
	w := newRunWorld(t, days)
	a, _ := officialTestAdapter(t, w.f, 1000)
	if _, err := newOfficialSupplier(context.Background(), a, lateRec(d), MarketKR, w.state, d, r1iWritten("2025-10-15")); err == nil {
		t.Fatal("cap case passed")
	}
	if got := r1iCalendarDates(w.f); len(got) != 11 || got[0] != d || got[10] != "2025-10-17" {
		t.Errorf("cap case calendar calls %v, want D then 2025-10-26 .. 2025-10-17", got)
	}
}

// TestR1iChainCallFailures 는 사슬 위 지난 날 달력 호출의 나머지 갈래를 고정함: 인증 실패는 trading_days_undecidable 이 아니라 기존 인증 문구 하나,
// 취소된 실행은 취소 오류 그대로, 창이 분 경계가 아니면 trading_days_undecidable(어느 날 · 왜).
func TestR1iChainCallFailures(t *testing.T) {
	const d, l, p2 = "2025-10-27", "2025-10-24", "2025-10-25"
	days := []string{}
	for i := 15; i >= 0; i-- {
		days = append(days, calendarDayShift(d, -i))
	}
	t.Run("auth", func(t *testing.T) {
		w := newRunWorld(t, days)
		a, _ := officialTestAdapter(t, w.f, 1000)
		// 그 날 달력 호출 중 인증 걸쇠가 걸린 것으로 둠(어댑터의 401 처리는 official_review3_test 가 고정 — 여기서는 사슬이 걸쇠를 보는 자리만).
		w.f.fail = func(_ http.ResponseWriter, r *http.Request) bool {
			if strings.Contains(r.URL.Path, "/market-calendar/") && r.URL.Query().Get("date") == p2 {
				a.authStopped = true
			}
			return false
		}
		_, err := newOfficialSupplier(context.Background(), a, lateRec(d), MarketKR, w.state, d, r1iWritten(l))
		if err == nil || err.Error() != "a233: official API auth failed — run stopped, nothing written" {
			t.Errorf("err = %v, want the existing auth message only", err)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		w := newRunWorld(t, days)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
			if strings.Contains(r.URL.Path, "/market-calendar/") && r.URL.Query().Get("date") == p2 {
				cancel()
			}
			return false
		}
		a, _ := officialTestAdapter(t, w.f, 1000)
		_, err := newOfficialSupplier(ctx, a, lateRec(d), MarketKR, w.state, d, r1iWritten(l))
		if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "trading_days_undecidable") {
			t.Errorf("err = %v, want context.Canceled as is", err)
		}
	})
	t.Run("window off minute", func(t *testing.T) {
		w := newRunWorld(t, days)
		w.f.calendar["KR|"+p2] = `{"today":{"date":"2025-10-25","integrated":{"regularMarket":{"startTime":"2025-10-25T09:00:30+09:00","endTime":"2025-10-25T15:30:00+09:00"}}},"previousBusinessDay":{"date":"2025-10-24"}}`
		a, _ := officialTestAdapter(t, w.f, 1000)
		_, err := newOfficialSupplier(context.Background(), a, lateRec(d), MarketKR, w.state, d, r1iWritten(l))
		want := "a233: KR 2025-10-27 trading_days_undecidable: 사슬 위 지난 날 2025-10-25 달력 창이 분 경계가 아님 — 그 시장 그날 실행 오류, 아무것도 안 씀"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v\nwant %s", err, want)
		}
	})
}

// TestR1iChainListAndCalls 는 사슬이 닿는 경우의 거래일 목록(합집합)과 달력 호출 수를 고정함:
// 단계 없음 · L = P1 · L = D 면 D 달력 하나(추가 호출 0, 목록에 P1), 빠진 날 10 일(상한 경계)이면 그 10 일의 달력만 더 부르고 목록에 사슬 전부,
// 마지막 단계에 저장된 목록의 날(지수 봉에도 사슬에도 없는 날)도 목록에 들어감.
func TestR1iChainListAndCalls(t *testing.T) {
	const d = "2025-10-27"
	days := []string{}
	for i := 15; i >= 0; i-- {
		days = append(days, calendarDayShift(d, -i))
	}
	for _, c := range []struct {
		name  string
		prev  verifiedMarket
		calls []string
		in    []string // 목록에 있어야 하는 날
	}{
		{"no stages", verifiedMarket{}, []string{d}, []string{"2025-10-26", d}},
		{"L = P1", r1iWritten("2025-10-26"), []string{d}, []string{"2025-10-26", d}},
		{"L = D", r1iWritten(d), []string{d}, []string{"2025-10-26", d}},
		{"10 missing days (cap boundary)", r1iWritten("2025-10-16"),
			[]string{d, "2025-10-26", "2025-10-25", "2025-10-24", "2025-10-23", "2025-10-22", "2025-10-21", "2025-10-20", "2025-10-19", "2025-10-18", "2025-10-17"},
			[]string{"2025-10-16", "2025-10-17", "2025-10-26"}},
		{"stored list day outside index and chain", r1iWritten("2025-10-26", "2025-02-10", "2025-10-26"), []string{d}, []string{"2025-02-10", "2025-02-20"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRunWorld(t, days)
			a, _ := officialTestAdapter(t, w.f, 1000)
			s, err := newOfficialSupplier(context.Background(), a, lateRec(d), MarketKR, w.state, d, c.prev)
			if err != nil {
				t.Fatal(err)
			}
			if got := r1iCalendarDates(w.f); !slices.Equal(got, c.calls) {
				t.Errorf("calendar calls %v, want %v", got, c.calls)
			}
			for _, x := range c.in {
				if !slices.Contains(s.days, x) {
					t.Errorf("trading-day list lacks %s", x)
				}
			}
			if !slices.IsSorted(s.days) || len(slices.Compact(slices.Clone(s.days))) != len(s.days) || s.days[len(s.days)-1] != d {
				t.Errorf("trading-day list not sorted / unique / ending at D: %v", s.days)
			}
		})
	}
	r1i7ChainLongState(t)
}

// r1iLaneBWorld 는 run_integration_test 의 KR 레인 B 세계(주 4 거래일 — 금 · 토 · 일 휴장, d0 신호에서 레인 B 레그 매수)를 만들고
// 지수 일봉에서 drop 날짜의 봉을 뺌. 달력의 직전 · 다음 영업일은 그 거래일 목록에서 냄. all[296..302] 의 달력 · 분봉을 줌.
func r1iLaneBWorld(t *testing.T, drop ...string) (*runWorld, []string) {
	t.Helper()
	const sym = "000100"
	var all []string
	for d := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC); len(all) < 304; d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Friday && wd != time.Saturday && wd != time.Sunday {
			all = append(all, d.Format("2006-01-02"))
		}
	}
	live := all[296:303]
	w := newRunWorld(t, live)
	runDeps.disc = laneBDisc{}
	f := w.f
	for i := 296; i <= 302; i++ {
		f.calendar["KR|"+all[i]] = calendarJSON(MarketKR, all[i], all[i-1], all[i+1])
	}
	f.oldCalendarJSON = calendarFromList(all) // 옛 날짜(창 확인이 걷는 live 앞)도 이 세계의 거래일로(r1j)
	all = all[:303]
	specs := append(laneBBase(300), krAvgDay300, dspec{"1050", "1060", "990", "1050", "1000"}, dspec{"1050", "1060", "990", "1050", "1000"})
	f.series[officialStockKey(sym, "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, specs)))
	var ix []DailyBar
	for _, b := range dailyFor(t, MarketKR, all, risingIndex(303)) {
		if d, err := dailyDate(markets[MarketKR], b.Timestamp); err != nil || !slices.Contains(drop, d) {
			ix = append(ix, b)
		}
	}
	f.series[officialIndexKey("KOSPI", "1d")] = runSeries(t, "", dailyAsBars(ix))
	// all[300] 10:00 저가 1020 — d0 신호의 레인 B 레그 1 지정가(1029)가 그날 체결됨(run_integration_test 와 같은 봉).
	over := map[string]map[string]Bar{all[300]: {"10:00": {Open: "1050", High: "1050", Low: "1020", Close: "1040", Volume: "100"}}}
	var stock, index []Bar
	for _, d := range live {
		index = append(index, minuteDay(t, MarketKR, d, "2500", nil)...)
		stock = append(stock, minuteDay(t, MarketKR, d, "1050", over[d])...)
	}
	f.series[officialStockKey(sym, "1m")] = runSeries(t, "KRW", stock)
	f.series[officialIndexKey("KOSPI", "1m")] = runSeries(t, "", index)
	f.routes["/api/v1/stocks/all"] = func(url.Values) string {
		return `[{"symbol":"` + sym + `","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X"}]`
	}
	f.routes["/api/v1/stocks"] = func(url.Values) string {
		return `[{"symbol":"` + sym + `","name":"n","market":"M","currency":"C","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"1000000"}]`
	}
	f.routes["/api/v1/prices"] = func(url.Values) string {
		return `[{"symbol":"` + sym + `","lastPrice":"1050","currency":"C","timestamp":"2025-10-27T15:30:00+09:00"}]`
	}
	return w, all
}

// r1iRunKR 는 KR 한 단계를 run 명령으로 돌림(실패면 시험 실패).
func r1iRunKR(t *testing.T, w *runWorld, day, stage string) {
	t.Helper()
	hh, mm := 15, 45
	if stage == stageSignals {
		hh, mm = 20, 30
	}
	if rc, out, errOut := w.run(t, atKST(day, hh, mm), "--market", "KR", "--date", day, "--stage", stage); rc != 0 {
		t.Fatalf("%s %s rc %d out %q err %q", day, stage, rc, out, errOut)
	}
}

// r1iStageAccounts 는 KR (day, stage) 의 accounts.json 임.
func r1iStageAccounts(t *testing.T, root, day, stage string) StageAccounts {
	t.Helper()
	b, err := os.ReadFile(stagePath(root, MarketKR, day, stage, "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var a StageAccounts
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// r1iNewBuys 는 원장의 KR 매수 주문 수(세 계좌 합)임 — 신호 단계가 낸 새 매수.
func r1iNewBuys(l Ledger) int {
	n := 0
	for _, a := range l.Accounts {
		for _, o := range a.Orders {
			if o.Market == MarketKR && o.Side == "buy" {
				n++
			}
		}
	}
	return n
}

// TestR1iChainHoleIsIndexBarMissingOnRun 은 생산 경로(run 명령 → 공급자 → Run)에서 index_bar_missing 이 실제로 남을 고정함:
// 달력은 all[298] 을 거래일이라 하는데(d0 의 직전 영업일) 지수 봉이 없음 → d0 신호 국면 판정 불가 · 새 매수 0(대조: 봉이 있으면 매수가 나옴).
// 다음 실행(d1)에서 봉이 채워졌으면 풀리고, 안 채워졌으면 마지막 단계 저장 목록(합집합)으로 그 날이 목록에 남아 판정 불가가 이어짐.
func TestR1iChainHoleIsIndexBarMissingOnRun(t *testing.T) {
	_, all := r1iLaneBWorld(t)
	d0, d1, hole := all[299], all[300], all[298]
	t.Run("control: bar present", func(t *testing.T) {
		w, _ := r1iLaneBWorld(t)
		r1iRunKR(t, w, d0, StageFills)
		r1iRunKR(t, w, d0, stageSignals)
		a := r1iStageAccounts(t, w.state, d0, stageSignals)
		if r := a.Ledger.Progress[MarketKR].Regime; r.Code != "" || r.IndexBarMissing != "" {
			t.Fatalf("control regime %+v, want judged", r)
		}
		if r1iNewBuys(a.Ledger) == 0 {
			t.Fatal("control: no new buy on a judged day — the hole case would be vacuous")
		}
	})
	for _, filled := range []bool{true, false} {
		t.Run("hole, next run bar filled="+map[bool]string{true: "yes", false: "no"}[filled], func(t *testing.T) {
			w, _ := r1iLaneBWorld(t, hole)
			r1iRunKR(t, w, d0, StageFills)
			r1iRunKR(t, w, d0, stageSignals)
			a := r1iStageAccounts(t, w.state, d0, stageSignals)
			if r := a.Ledger.Progress[MarketKR].Regime; r.Code != "index_bar_missing" || r.IndexBarMissing != hole {
				t.Fatalf("d0 regime %+v, want code index_bar_missing on %s", r, hole)
			}
			if n := r1iNewBuys(a.Ledger); n != 0 {
				t.Errorf("d0 new buys %d on an unjudged day, want 0", n)
			}
			if filled {
				w.f.series[officialIndexKey("KOSPI", "1d")] = runSeries(t, "", dailyAsBars(dailyFor(t, MarketKR, all, risingIndex(303))))
			}
			r1iRunKR(t, w, d1, StageFills)
			r1iRunKR(t, w, d1, stageSignals)
			b := r1iStageAccounts(t, w.state, d1, stageSignals)
			r := b.Ledger.Progress[MarketKR].Regime
			switch {
			case filled && (r.Code != "" || r.IndexBarMissing != ""):
				t.Errorf("d1 regime %+v after the bar was filled, want judged", r)
			// r1j(D10 137 (바) ⓑ): 안 채워진 구멍은 마지막 봉 바로 앞일 때(하루)만 판정 불가 — 다음 거래일부터는 k 로 셈(k = 1 → 판정됨, 날짜는 남음).
			case !filled && (r.Code != "" || r.IndexBarMissing != hole || r.IndexGapCount != 1 || r.IndexBarMissingLast != ""):
				t.Errorf("d1 regime %+v with the bar still missing, want judged with k=1 on %s (stored list keeps the day)", r, hole)
			}
		})
	}
	r1i7ChainHoleFromLastStage(t)
}

// TestR1iChainRegimeBarStaleNowFires 는 거절 표 4 행을 고정함: D 봉과 P1 봉이 둘 다 없으면 regime_bar_stale(P1 이 사슬로 목록에 들어가 낡음이 2).
func TestR1iChainRegimeBarStaleNowFires(t *testing.T) {
	_, all := r1iLaneBWorld(t)
	d0 := all[299]
	w, _ := r1iLaneBWorld(t, all[298], d0)
	r1iRunKR(t, w, d0, StageFills)
	r1iRunKR(t, w, d0, stageSignals)
	a := r1iStageAccounts(t, w.state, d0, stageSignals)
	if r := a.Ledger.Progress[MarketKR].Regime; r.Code != "regime_bar_stale" || r.LastBarDate != all[297] {
		t.Errorf("d0 regime %+v, want code regime_bar_stale with last bar %s", r, all[297])
	}
	if n := r1iNewBuys(a.Ledger); n != 0 {
		t.Errorf("d0 new buys %d on an unjudged day, want 0", n)
	}
}

// TestR1iChainBackfillsDayWithoutIndexBar 는 (마) 메우기를 고정함: d0 를 쓰고 d1(지수 봉 없음)을 건너뛴 뒤 d2 체결을 돌리면
// 사슬이 d1 을 목록에 넣어 Run 이 d1 의 두 단계를 메움(그날 체결은 종목 봉으로 — d0 신호의 레인 B 레그가 d1 에 체결됨). 메운 상태는 verify 를 지남.
func TestR1iChainBackfillsDayWithoutIndexBar(t *testing.T) {
	_, all := r1iLaneBWorld(t)
	d0, d1, d2 := all[299], all[300], all[301]
	w, _ := r1iLaneBWorld(t, d1)
	r1iRunKR(t, w, d0, StageFills)
	r1iRunKR(t, w, d0, stageSignals)
	r1iRunKR(t, w, d2, StageFills)
	for _, st := range []string{StageFills, stageSignals} {
		if _, err := os.Stat(stagePath(w.state, MarketKR, d1, st, "accounts.json")); err != nil {
			t.Fatalf("%s %s not backfilled: %v", d1, st, err)
		}
	}
	a := r1iStageAccounts(t, w.state, d1, StageFills)
	if len(a.Trades[AccountB]) == 0 {
		t.Errorf("backfilled %s fills: no lane B trade from stock bars", d1)
	}
	if n, err := Verify(w.state); err != nil || n != 5 {
		t.Errorf("verify after backfill = %d, %v", n, err)
	}
}

// TestR1iChainCapBeforeRunMissingDays 는 빠진 거래일이 11 일일 때 run 이 어느 문구로 멈추는지 고정함:
// 공급자의 걸음 상한(trading_days_undecidable)이 Run 의 「missing trading days … (max 10)」 보다 먼저 — 그 시장 그날 아무것도 안 씀.
func TestR1iChainCapBeforeRunMissingDays(t *testing.T) {
	const l, d = "2025-10-15", "2025-10-27"
	days := []string{}
	for i := 12; i >= 0; i-- {
		days = append(days, calendarDayShift(d, -i))
	}
	w := newRunWorld(t, days)
	r1iRunKR(t, w, l, StageFills)
	before := treeDigest(t, w.state)
	rc, _, errOut := w.run(t, atKST(d, 15, 45), "--market", "KR", "--date", d, "--stage", StageFills)
	if rc != 1 || !strings.Contains(errOut, "trading_days_undecidable: 직전 영업일 사슬이 11 걸음 안에 마지막으로 쓴 날 2025-10-15 에 닿지 않음 — 빠진 거래일이 10 일을 넘음(max 10)") ||
		strings.Contains(errOut, "missing trading days") {
		t.Errorf("rc %d err %q, want the chain cap message first (not Run's missing trading days)", rc, errOut)
	}
	if treeDigest(t, w.state) != before {
		t.Error("refused run changed the state tree")
	}
}

// TestR1iRecomputeFailureEdition 은 (3) 을 고정함: 다시 계산이 실패한 단계에 찍힌 판이 run 의 지금 판과 다르거나 없으면 state_other_edition
// (두 판 · 해시 · 제안 폴더 + 「다시 계산 실패: <오류>」), 같은 판 · verify(지금 판 없음) · 판 모양이 틀림이면 state_unreadable.
func TestR1iRecomputeFailureEdition(t *testing.T) {
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	clean := realState(t)
	stamped := r1iState(t, &r1iFakeStamp)
	cur, err := rulesStamp()
	if err != nil {
		t.Fatal(err)
	}
	// breakInput 은 KR days[299] 체결 inputs.json 의 단계를 신호로 바꿈 — JSON 은 읽히고 판 모양도 그대로인데 다시 계산이 실패함.
	breakInput := func(t *testing.T, root string) {
		r1iBump(t, stagePath(root, MarketKR, kr[299], StageFills, "inputs.json"), `"stage":"fills"`, `"stage":"signals"`)
	}
	dropStamp := func(t *testing.T, root string) {
		p := stagePath(root, MarketKR, kr[299], StageFills, "inputs.json")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		i := strings.LastIndex(string(b), `,"rules":`)
		if i < 0 {
			t.Fatal("no rules member")
		}
		if err := os.WriteFile(p, []byte(string(b[:i])+"}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	head := "KR " + kr[299] + " fills: 다시 계산 실패: "
	other := " — 이 단계를 쓴 규칙 판 %s · 지금 판 " + cur.Edition + " (sha256 " + cur.SHA256 + ") — 이어 가려면 새 상태 폴더에서 다시 시작: --state "
	for _, c := range []struct {
		name   string
		from   string
		tamper []func(*testing.T, string)
		cur    *RulesStamp
		want   []string
		not    string
	}{
		{"other edition (run)", stamped, []func(*testing.T, string){breakInput}, &cur,
			[]string{"state_other_edition: " + head, strings.Replace(other, "%s", "2000-01-01 (sha256 "+r1iFakeStamp.SHA256+")", 1), "-rules-" + cur.Edition}, "state_unreadable"},
		{"no stamp (run)", clean, []func(*testing.T, string){breakInput, dropStamp}, &cur,
			[]string{"state_other_edition: " + head, strings.Replace(other, "%s", "없음(판 기록 전 옛 기록)", 1), "-rules-" + cur.Edition}, "state_unreadable"},
		{"same edition (run)", clean, []func(*testing.T, string){breakInput}, &cur, []string{"state_unreadable: " + head}, "state_other_edition"},
		{"other edition (verify)", stamped, []func(*testing.T, string){breakInput}, nil, []string{"state_unreadable: " + head}, "state_other_edition"},
		{"malformed stamp (run)", stamped, []func(*testing.T, string){func(t *testing.T, root string) {
			r1iBump(t, stagePath(root, MarketKR, kr[299], StageFills, "inputs.json"), r1iFakeStamp.SHA256, "zz")
		}}, &cur, []string{"state_unreadable: " + head}, "state_other_edition"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, c.from, root)
			for _, f := range c.tamper {
				f(t, root)
			}
			_, _, err := verifyState(root, c.cur)
			if err == nil {
				t.Fatal("broken input passed")
			}
			for _, s := range c.want {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("err %q lacks %q", err, s)
				}
			}
			if strings.Contains(err.Error(), c.not) {
				t.Errorf("err %q says %s", err, c.not)
			}
		})
	}
}
