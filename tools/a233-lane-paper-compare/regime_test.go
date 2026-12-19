package main

import (
	"fmt"
	"testing"
	"time"
)

// dailySeries 는 start(시장 현지 날짜)부터 평일마다 일봉을 하나씩 만들어 공식 응답처럼 최신 봉부터 돌려줌.
// 시각은 KR = KST 자정, US = ET 자정을 +09:00 으로 적은 값(측정 daily-depth-2026-12-07: EST 14:00+09:00, EDT 13:00+09:00).
func dailySeries(t *testing.T, m Market, start string, closes []string) (bars []DailyBar, dates []string) {
	t.Helper()
	loc := marketLoc(t, m)
	d, err := time.ParseInLocation("2006-01-02", start, loc)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range closes {
		for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			d = d.AddDate(0, 0, 1)
		}
		// 고가 · 저가 = 종가(지수 봉 가드가 읽는 칸 — 비워 두면 index_bar_malformed, r1i 사전 실측 9건)
		bars = append(bars, DailyBar{Timestamp: d.In(kstZone).Format("2006-01-02T15:04:05.000-07:00"), High: c, Low: c, Close: c})
		dates = append(dates, d.Format("2006-01-02"))
		d = d.AddDate(0, 0, 1)
	}
	for i, j := 0, len(bars)-1; i < j; i, j = i+1, j-1 {
		bars[i], bars[j] = bars[j], bars[i]
	}
	return bars, dates
}

func seq(from, step, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprint(from + i*step)
	}
	return out
}

func repeat(v string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = v
	}
	return out
}

// TestDailyHistoryRecordsOldestAndFirstMA200Date 는 시장마다 가장 오래된 일봉 날짜와
// 200일선을 처음 계산할 수 있는 날(200번째 봉 날짜)을 기록하는지 봄(tasks 3.6.2, design D7).
func TestDailyHistoryRecordsOldestAndFirstMA200Date(t *testing.T) {
	for _, m := range []Market{MarketKR, MarketUS} {
		// US 는 서머타임 경계(2026-03-08)를 가로지르게 시작함 — ET 자정의 +09:00 시각이 14:00 → 13:00 으로 바뀜.
		bars, dates := dailySeries(t, m, "2025-11-03", seq(100, 1, 250))
		got, err := DailyHistory(m, bars)
		if err != nil {
			t.Fatalf("%s: DailyHistory: %v", m, err)
		}
		want := History{Bars: 250, OldestDate: dates[0], FirstMA200Date: dates[199]}
		if got != want {
			t.Errorf("%s: DailyHistory = %+v, want %+v", m, got, want)
		}
	}
	// 정확히 200개면 마지막 봉 날짜가 첫 계산일, 200개 미만이면 비어 있음(지어내지 않음).
	bars, dates := dailySeries(t, MarketKR, "2026-01-05", seq(100, 1, 200))
	got, err := DailyHistory(MarketKR, bars)
	if err != nil {
		t.Fatalf("DailyHistory 200: %v", err)
	}
	if want := (History{Bars: 200, OldestDate: dates[0], FirstMA200Date: dates[199]}); got != want {
		t.Errorf("DailyHistory 200 = %+v, want %+v", got, want)
	}
	bars, dates = dailySeries(t, MarketKR, "2026-01-05", seq(100, 1, 199))
	got, err = DailyHistory(MarketKR, bars)
	if err != nil {
		t.Fatalf("DailyHistory 199: %v", err)
	}
	if want := (History{Bars: 199, OldestDate: dates[0]}); got != want {
		t.Errorf("DailyHistory 199 = %+v, want %+v", got, want)
	}
}

// TestDailyDateUsesMarketTimezone 은 ONEQ 일봉 시각(ET 자정, +09:00 표기)을 ET 날짜로 읽는지 실측 값으로 봄.
func TestDailyDateUsesMarketTimezone(t *testing.T) {
	bars := []DailyBar{
		{Timestamp: "2026-12-04T14:00:00.000+09:00", Close: "1"}, // EST 날 = 2026-12-04 00:00 EST
		{Timestamp: "2025-05-05T13:00:00.000+09:00", Close: "1"}, // EDT 날 = 2025-05-05 00:00 EDT
	}
	got, err := DailyHistory(MarketUS, bars)
	if err != nil {
		t.Fatalf("DailyHistory: %v", err)
	}
	if got.OldestDate != "2025-05-05" {
		t.Errorf("OldestDate = %q, want 2025-05-05", got.OldestDate)
	}
}

// TestRegime199Versus200Bars 는 「그날 쓸 수 있는 봉」이 199개면 판정 불가 → 방어 + ma200_unavailable,
// 200개면 계산됨을 고정함(design D7). 미래 봉(asOf 뒤)은 세지 않음. 경계가 어긋나면 panic 이 아니라 단언으로 실패해야 함
// (로트 0 리뷰 c) — 평균 함수가 봉 부족을 오류로 돌려주므로 RegimeAt 오류도 단언 문구로 보고함.
func TestRegime199Versus200Bars(t *testing.T) {
	bars, dates := dailySeries(t, MarketKR, "2025-01-02", seq(100, 1, 250)) // 오르는 지수 → 계산되면 공격
	only199, dates199 := dailySeries(t, MarketKR, "2025-01-02", seq(100, 1, 199))
	cases := []struct {
		name string
		bars []DailyBar
		days []string
		asOf string
		want RegimeResult
	}{
		{"199 available (future bars present)", bars, dates, dates[198], RegimeResult{AsOf: dates[198], Regime: RegimeDefense, Reason: ReasonMA200Unavailable, Code: ReasonMA200Unavailable, Bars: 199, LastBarDate: dates[198], CloseSource: dailyCloseSource[MarketKR]}},
		{"200 available", bars, dates, dates[199], RegimeResult{AsOf: dates[199], Regime: RegimeOffense, Bars: 200, LastBarDate: dates[199], CloseSource: dailyCloseSource[MarketKR]}},
		{"201 available", bars, dates, dates[200], RegimeResult{AsOf: dates[200], Regime: RegimeOffense, Bars: 201, LastBarDate: dates[200], CloseSource: dailyCloseSource[MarketKR]}},
		{"199-bar fixture", only199, dates199, dates199[198], RegimeResult{AsOf: dates199[198], Regime: RegimeDefense, Reason: ReasonMA200Unavailable, Code: ReasonMA200Unavailable, Bars: 199, LastBarDate: dates199[198], CloseSource: dailyCloseSource[MarketKR]}},
	}
	for _, c := range cases {
		got, err := RegimeAt(MarketKR, c.bars, c.asOf, c.days, "", nil)
		if err != nil {
			t.Errorf("%s: RegimeAt error %q, want %+v", c.name, err, c.want)
			continue
		}
		if got != c.want {
			t.Errorf("%s: RegimeAt = %+v, want %+v", c.name, got, c.want)
		}
	}
}

// TestMovingAverageNeedsEnoughBars 는 평균 함수가 봉이 모자라면 slice panic 대신 오류 문구를 돌려줌을 고정함.
func TestMovingAverageNeedsEnoughBars(t *testing.T) {
	bars, _ := dailySeries(t, MarketKR, "2025-01-02", seq(100, 1, 199))
	dc, err := dailyCloses(MarketKR, bars)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mean(dc, 200); err == nil || err.Error() != "a233: average of 200 bars needs 200, have 199" {
		t.Errorf("mean(199 bars, 200) error = %v, want %q", err, "a233: average of 200 bars needs 200, have 199")
	}
	if got, err := mean(dc, 199); err != nil || got.RatString() != "199" {
		t.Errorf("mean(199 bars, 199) = %v, %v, want 199", got, err)
	}
}

// TestRegimeRules 는 국면 규칙을 고정함: 공격(20·200일선 위)·중립(20일선 위·200일선 아래)·방어(둘 다 아래).
// 「위」는 종가 > 이평(같으면 위가 아님). 규칙에 없던 조합(20일선 아래·200일선 위)은 사람 결정 5b(2026-12-07)로
// 중립 70% — 사유 문구는 정해진 문자열, 날 수를 셀 수 있게 별도 코드.
func TestRegimeRules(t *testing.T) {
	cat := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	cases := []struct {
		name   string
		closes []string
		want   RegimeResult
	}{
		{"offense rising", seq(1, 1, 200), RegimeResult{Regime: RegimeOffense}},
		// 180일 200 뒤 20일 100~119: 종가 119 > 20일선 109.5, < 200일선 190.95.
		{"neutral", cat(repeat("200", 180), seq(100, 1, 20)), RegimeResult{Regime: RegimeNeutral}},
		{"defense falling", seq(300, -1, 200), RegimeResult{Regime: RegimeDefense}},
		// 종가 = 이평 이면 위가 아님 → 둘 다 아래 → 방어.
		{"flat equals ma", repeat("100", 200), RegimeResult{Regime: RegimeDefense}},
		// 180일 100 뒤 20일 200~181: 종가 181 < 20일선 190.5, > 200일선 109.05.
		{"below 20 above 200", cat(repeat("100", 180), seq(200, -1, 20)), RegimeResult{Regime: RegimeNeutral, Reason: "20일선 아래·200일선 위 — 중립 70%", Code: CodeBelow20Above200}},
	}
	for _, c := range cases {
		bars, dates := dailySeries(t, MarketKR, "2025-01-02", c.closes)
		got, err := RegimeAt(MarketKR, bars, dates[len(dates)-1], dates, "", nil)
		if err != nil {
			t.Fatalf("%s: RegimeAt: %v", c.name, err)
		}
		c.want.AsOf, c.want.Bars, c.want.LastBarDate, c.want.CloseSource = dates[len(dates)-1], len(c.closes), dates[len(dates)-1], dailyCloseSource[MarketKR]
		if got != c.want {
			t.Errorf("%s: RegimeAt = %+v, want %+v", c.name, got, c.want)
		}
	}
	if RegimeCap(RegimeOffense) != "0.9" || RegimeCap(RegimeNeutral) != "0.7" || RegimeCap(RegimeDefense) != "0.5" {
		t.Errorf("RegimeCap = %s/%s/%s, want 0.9/0.7/0.5", RegimeCap(RegimeOffense), RegimeCap(RegimeNeutral), RegimeCap(RegimeDefense))
	}
}

// TestRegimeStaleLastBar 는 마지막 봉이 관측일 기준 2거래일 이상 낡으면 판정 불가(방어 + 사유)임을 고정함(사람 결정 5, 로트 0 리뷰 적대 #5).
// 1거래일 낡은 것은 판정함. 거래일 목록은 입력이고, 관측일이 목록에 없으면 거절함.
func TestRegimeStaleLastBar(t *testing.T) {
	bars, dates := dailySeries(t, MarketKR, "2025-01-02", seq(100, 1, 250))
	// 거래일 목록은 봉 날짜보다 2일 더 감(마지막 두 거래일 봉이 오지 않은 상황).
	_, days := dailySeries(t, MarketKR, "2025-01-02", seq(100, 1, 252))
	last := dates[249]
	cases := []struct {
		name string
		asOf string
		want RegimeResult
	}{
		{"fresh", days[249], RegimeResult{AsOf: days[249], Regime: RegimeOffense, Bars: 250, LastBarDate: last, CloseSource: dailyCloseSource[MarketKR]}},
		{"1 trading day stale", days[250], RegimeResult{AsOf: days[250], Regime: RegimeOffense, Bars: 250, LastBarDate: last, CloseSource: dailyCloseSource[MarketKR]}},
		{"2 trading days stale", days[251], RegimeResult{AsOf: days[251], Regime: RegimeDefense, Reason: ReasonRegimeBarStale, Code: ReasonRegimeBarStale, Bars: 250, LastBarDate: last, CloseSource: dailyCloseSource[MarketKR]}},
	}
	for _, c := range cases {
		got, err := RegimeAt(MarketKR, bars, c.asOf, days, "", nil)
		if err != nil {
			t.Errorf("%s: RegimeAt error %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: RegimeAt = %+v, want %+v", c.name, got, c.want)
		}
	}
	if _, err := RegimeAt(MarketKR, bars, "2026-12-26", days, "", nil); err == nil {
		t.Errorf("RegimeAt accepted an as-of date missing from the trading-day list")
	}
}

// TestDailyRejectsBadInput 은 같은 날짜 두 봉·해석 불가 종가·시각을 거절함을 봄.
func TestDailyRejectsBadInput(t *testing.T) {
	bad := map[string][]DailyBar{
		"duplicate date": {{Timestamp: "2026-12-04T00:00:00.000+09:00", Close: "1"}, {Timestamp: "2026-12-04T00:00:00.000+09:00", Close: "2"}},
		"bad close":      {{Timestamp: "2026-12-04T00:00:00.000+09:00", Close: "x"}},
		"bad timestamp":  {{Timestamp: "2026-12-04", Close: "1"}},
	}
	for name, bars := range bad {
		if _, err := DailyHistory(MarketKR, bars); err == nil {
			t.Errorf("%s: DailyHistory accepted bad input", name)
		}
		if _, err := RegimeAt(MarketKR, bars, "2026-12-04", []string{"2026-12-04"}, "", nil); err == nil {
			t.Errorf("%s: RegimeAt accepted bad input", name)
		}
	}
}

// TestRegimeRejectsBadAsOfAndEmpty 는 형식이 틀린 asOf(문자열 정렬로 미래 봉을 세게 됨)와 빈 입력을 거절함을 봄.
func TestRegimeRejectsBadAsOfAndEmpty(t *testing.T) {
	bars, _ := dailySeries(t, MarketKR, "2025-01-02", seq(100, 1, 250))
	for _, d := range []string{"2025-9-1", "garbage"} {
		if _, err := RegimeAt(MarketKR, bars, d, []string{d}, "", nil); err == nil {
			t.Errorf("RegimeAt accepted as-of %q", d)
		}
	}
	if _, err := DailyHistory(MarketKR, nil); err == nil {
		t.Errorf("DailyHistory accepted empty input")
	}
}
