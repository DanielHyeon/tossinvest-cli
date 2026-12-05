package main

// daybound_test.go 는 a231 — 직전 일봉 경계가 「오늘 세션 날짜의 시장 현지 00:00」 임을 고정함.
// 공식 1d 봉은 자기 거래일 현지 자정으로 찍힘(openapi 1d 「시각은 현지 자정 고정」, a231 analysis/daily-boundary-receipts.md —
// 커밋된 state KR 7,406 · US 6,150 전부). 그래서 「개장보다 앞」 경계는 오늘 부분 봉을 직전 봉으로 넣었음.
// 세션 개장은 일부러 UTC 로 넘김 — 경계가 개장 값의 시간대가 아니라 시장 코드로 정해져야 함.

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
)

// midnightBars 는 loc 현지 자정으로 찍힌 일봉 — days 는 오래된 것부터, 마지막이 오늘(부분 봉).
// 종가 = 100 + 순번(오늘 봉은 999 로 튀게 해서 섞이면 수익률이 바로 어긋남).
func midnightBars(loc *time.Location, days ...string) []domain.Candle {
	var out []domain.Candle
	for i, day := range days {
		d, err := time.ParseInLocation("2006-01-02", day, loc)
		if err != nil {
			panic(err)
		}
		close := 100 + float64(i)
		if i == len(days)-1 {
			close = 999
		}
		out = append(out, domain.Candle{Time: d.UTC(), Open: close, High: close, Low: close, Close: close, Volume: 1})
	}
	return out
}

func mustLocation(t *testing.T, market string) *time.Location {
	t.Helper()
	loc, err := marketLocation(market)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// TestPriorDailyBarExcludesTodaysLocalMidnightBar 는 KR · US 각각 월요일 세션에서 오늘(월) 00:00 현지 봉이 빠지고
// 직전 봉이 금요일 봉이며 PriorBars 가 오늘 봉을 세지 않음을 봄(assembleState 경유 — 시간대 선택까지).
func TestPriorDailyBarExcludesTodaysLocalMidnightBar(t *testing.T) {
	t.Parallel()
	monday := []string{"2026-10-12", "2026-10-13", "2026-10-14", "2026-10-15", "2026-10-16", "2026-10-19"}
	// 화 08:00 KST 개장(--session 이른 창) = 월 23:00Z — UTC 날짜는 하루 앞이라 날짜를 시장 현지에서 취해야 월요일 봉이 남음.
	tuesday := []string{"2026-10-13", "2026-10-14", "2026-10-15", "2026-10-16", "2026-10-19", "2026-10-20"}
	for _, tc := range []struct {
		name, market string
		open         time.Time // 정규장 개장, UTC 표기
		days         []string  // 오래된 것부터, 마지막이 오늘
		wantLastBar  string    // 직전 거래일 현지 00:00 의 UTC
		wantReturn1d float64   // base 106 대 직전 봉 종가 104
	}{
		{"KR", "KR", time.Date(2026, 10, 19, 0, 0, 0, 0, time.UTC), monday, "2026-10-15T15:00:00Z", 1.9231},              // 월 09:00 KST → 금
		{"US", "US", time.Date(2026, 10, 19, 13, 30, 0, 0, time.UTC), monday, "2026-10-16T04:00:00Z", 1.9231},            // 월 09:30 EDT → 금
		{"KR early open", "KR", time.Date(2026, 10, 19, 23, 0, 0, 0, time.UTC), tuesday, "2026-10-18T15:00:00Z", 1.9231}, // 화 08:00 KST → 월
	} {
		t.Run(tc.name, func(t *testing.T) {
			loc := mustLocation(t, tc.market)
			bars := midnightBars(loc, tc.days...)
			state := assembleState(marketInputs{
				Market: tc.market, ObservedAt: tc.open.Add(time.Hour), Session: session{Open: tc.open, Close: tc.open.Add(6 * time.Hour)},
				Rank: domain.RankingItem{Symbol: "X"}, LastPrice: 106, DailyBars: bars,
			})
			if state.Daily == nil {
				t.Fatalf("daily block missing: %v", state.MissingInputs)
			}
			if state.Daily.LastPriorBarAt != tc.wantLastBar || state.Daily.PriorBars != 5 {
				t.Fatalf("last prior bar %q (want %q, the previous trading day), prior bars %d (want 5 — today's bar left out)",
					state.Daily.LastPriorBarAt, tc.wantLastBar, state.Daily.PriorBars)
			}
			sameFloat(t, "return_1d vs the previous trading day", state.Daily.Return1dPct, fp(tc.wantReturn1d))
		})
	}
}

// TestLocalDayStartTakesTheDateInTheMarketZone 는 날짜를 UTC 가 아니라 시장 현지에서 취함을 봄 — KR 08:00 개장
// (= 전날 23:00Z)의 세션 날짜는 KST 날짜(10-19)이고 그 00:00 은 10-18T15:00Z.
func TestLocalDayStartTakesTheDateInTheMarketZone(t *testing.T) {
	t.Parallel()
	got := localDayStart(time.Date(2026, 10, 18, 23, 0, 0, 0, time.UTC), mustLocation(t, "KR"))
	if want := time.Date(2026, 10, 18, 15, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("localDayStart = %s, want %s", got.UTC().Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

// TestAssembleStateNamesAnUnplaceableDailyBoundary 는 시간대를 모르는 시장이면 경계를 지어내지 않고
// daily 블록을 빼고 이름을 남김(침묵 생략 금지). 운영 경로는 readSymbolContext 가 먼저 같은 시간대를 얻어야 일봉을 읽으므로 닿지 않음.
func TestAssembleStateNamesAnUnplaceableDailyBoundary(t *testing.T) {
	t.Parallel()
	open := time.Date(2026, 10, 19, 0, 0, 0, 0, time.UTC)
	state := assembleState(marketInputs{
		Market: "XX", ObservedAt: open.Add(time.Hour), Session: session{Open: open, Close: open.Add(6 * time.Hour)},
		Rank: domain.RankingItem{Symbol: "X"}, LastPrice: 106, DailyBars: midnightBars(time.UTC, "2026-10-16", "2026-10-19"),
	})
	if state.Daily != nil || !hasPrefix(state.MissingInputs, "daily_bars:") {
		t.Fatalf("an unknown market's daily boundary must be named, not guessed: daily %+v, missing %v", state.Daily, state.MissingInputs)
	}
}

// midnightIndexSource 는 시험 rig 의 공식 mock 앞에서 지수 · 종목 일봉만 KST 자정 표기로 바꿔 답함
// (오늘 10-07 부분 봉 포함). 나머지 읽기는 rig 그대로. 지수 봉의 자정 표기는 추정(영수증은 「개장 전 시각」까지만 보임) —
// 문서 예시의 09:00 표기는 TestLimitsAndIndexFeatures 가 덮음.
type midnightIndexSource struct{ marketSource }

func (s midnightIndexSource) MarketIndicatorCandles(ctx context.Context, symbol, interval string, count int, before string) (domain.MarketIndicatorCandles, error) {
	if interval != "1d" {
		return s.marketSource.MarketIndicatorCandles(ctx, symbol, interval, count, before)
	}
	// 현재가(mock) KOSPI 2600 · KOSDAQ 800. 오늘 부분 봉 종가가 기준이 되면 0.3861% · 1.2658%, 어제 종가면 4% · 25%.
	today, yesterday := 2590.0, 2500.0
	if symbol == "KOSDAQ" {
		today, yesterday = 790, 640
	}
	return domain.MarketIndicatorCandles{Symbol: symbol, Interval: "1d", Candles: []domain.MarketIndicatorCandle{
		{Timestamp: "2026-10-07T00:00:00+09:00", Close: today}, {Timestamp: "2026-10-06T00:00:00+09:00", Close: yesterday},
	}}, nil
}

func (s midnightIndexSource) Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error) {
	if interval != "1d" {
		return s.marketSource.Candles(ctx, symbol, interval, count, before, adjusted)
	}
	return domain.Chart{Symbol: symbol, Interval: "1d", Candles: midnightBars(kst, "2026-10-05", "2026-10-06", "2026-10-07")}, nil
}

// TestLocalDayStartFollowsNewYorkDaylightSaving 는 US 경계가 고정 오프셋이 아니라 America/New_York 의 DST 를 따름을 봄 —
// EDT(10-19) 자정 = 04:00Z, EST(11-02) 자정 = 05:00Z.
func TestLocalDayStartFollowsNewYorkDaylightSaving(t *testing.T) {
	t.Parallel()
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ open, want time.Time }{
		{time.Date(2026, 10, 19, 13, 30, 0, 0, time.UTC), time.Date(2026, 10, 19, 4, 0, 0, 0, time.UTC)}, // EDT
		{time.Date(2026, 11, 2, 14, 30, 0, 0, time.UTC), time.Date(2026, 11, 2, 5, 0, 0, 0, time.UTC)},   // EST
	} {
		if got := localDayStart(tc.open, newYork); !got.Equal(tc.want) {
			t.Errorf("localDayStart(%s) = %s, want %s", tc.open.Format(time.RFC3339), got.UTC().Format(time.RFC3339), tc.want.Format(time.RFC3339))
		}
	}
}

// TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight 는 수집 경로(readMarketContext · readSymbolContext →
// assembleState)를 통째로 돌려 지수 오늘 등락이 어제 종가 대비이고 종목 직전 봉이 어제임을 봄. 세션 개장 09:00 · 08:00 KST.
func TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight(t *testing.T) {
	t.Parallel()
	for _, open := range []int{9, 8} { // 8 = --session 이른 KR 창(08:00 KST = 전날 23:00Z — UTC 날짜가 하루 앞)
		t.Run(fmt.Sprintf("open %02d:00 KST", open), func(t *testing.T) {
			t.Parallel()
			cycleUsesYesterdaysClose(t, session{Open: at(open, 0), Close: at(15, 30), Source: sessionSourceCalendar})
		})
	}
}

func cycleUsesYesterdaysClose(t *testing.T, sess session) {
	t.Helper()
	rig := newTestRig(t)
	rig.probe.src = midnightIndexSource{rig.probe.src}
	if err := rig.probe.cycle(context.Background(), "KR", sess, at(10, 0)); err != nil {
		t.Fatal(err)
	}
	states := outboundStates(t, rig)
	if len(states) == 0 {
		t.Fatal("no state reached TypeSafe")
	}
	for _, state := range states {
		if state.MarketContext == nil || len(state.MarketContext.Indices) != 2 {
			t.Fatalf("%s: market context = %+v", state.Symbol, state.MarketContext)
		}
		want := map[string]float64{"KOSPI": 4, "KOSDAQ": 25}
		for _, index := range state.MarketContext.Indices {
			sameFloat(t, state.Symbol+" "+index.Symbol+" change_today vs yesterday's close", index.ChangeTodayPct, fp(want[index.Symbol]))
		}
		if state.Daily == nil || state.Daily.LastPriorBarAt != "2026-10-05T15:00:00Z" || state.Daily.PriorBars != 2 {
			t.Fatalf("%s: daily = %+v (want last prior bar 10-06 00:00 KST, 2 prior bars)", state.Symbol, state.Daily)
		}
	}
}

// TestStateRevMarksTheMidnightBoundary 는 경계 정의가 바뀐 행이 옛 a128-s3 행과 한 로트로 섞이지 않게 판본을 올렸음을 봄
// (s4 는 「질문 추가 s4」 이름과 겹쳐 건너뜀 — a231 design D2).
func TestStateRevMarksTheMidnightBoundary(t *testing.T) {
	t.Parallel()
	if stateRev != "a128-s5" {
		t.Fatalf("stateRev = %q, want a128-s5", stateRev)
	}
}
