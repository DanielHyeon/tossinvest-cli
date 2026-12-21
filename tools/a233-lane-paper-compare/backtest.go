package main

// backtest.go 는 가격 규칙만의 백테스트 계산임(tasks 3.13 앞 절반 · design D11 · D10 147). 규칙 코드는 실시간과 같은 함수(AdvanceDay · MinuteFills)이고
// 이 파일이 만드는 것은 그 둘의 입력뿐임: 일봉 하나를 분봉 둘로 옮긴 체결 입력과, 공시 규칙을 끄는 값으로 채운 후보 입력.
// 네트워크 · 공시 어댑터 · 벽시계 · 상태 루트에 닿지 않음(받기는 받기 묶음). 결과는 행동 특성 확인용이고 판정에 쓰지 않음.

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"time"
)

// BacktestMissing 은 받지 못한 종목 · 구간 하나임(받기 묶음이 채움). 빠진 구간을 다른 값으로 채우지 않고 표 머리에 그대로 냄.
type BacktestMissing struct {
	Symbol string `json:"symbol"`
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason"`
}

// BacktestInputs 는 백테스트 입력 파일(inputs.json)임: 한 시장의 지수 일봉(KR KOSPI · US ONEQ)과 종목별 일봉.
// 거래일 = 지수 일봉이 있는 날(달력을 받지 않음).
// Sources · Fetch 는 받기 묶음(backtest_fetch.go)이 채움 — 손으로 만든 입력에는 없어도 됨. 계산은 둘을 읽지 않고 Fetch 만 결과와 표 머리에 옮김.
type BacktestInputs struct {
	Market     Market                `json:"market"`
	IndexDaily []DailyBar            `json:"index_daily"`
	Daily      map[string][]DailyBar `json:"daily"`
	Missing    []BacktestMissing     `json:"missing,omitempty"`
	Sources    []BacktestSource      `json:"sources,omitempty"`
	Fetch      *BacktestFetch        `json:"fetch,omitempty"`
}

// BacktestSource 는 입력에 실은 일봉 쪽 하나의 출처임(받은 응답 본문의 SHA-256 과 받은 시각). Symbol 은 종목 코드, 지수는 "_index".
type BacktestSource struct {
	Symbol    string `json:"symbol"`
	Page      int    `json:"page"`
	SHA256    string `json:"sha256"`
	FetchedAt string `json:"fetched_at"`
}

// 받기 모드임(design D11 · D10 148). 타입과 값을 이 파일에 두는 까닭: 계산 · 표가 읽는 값이라 받기 파일(backtest_fetch*.go)에 두면 계산이 받기 코드에 닿음.
const (
	fetchModeKnown   = "known"   // 한도 헤더 셋을 다 읽음 — 간격 = 2초 ÷ 가장 작은 Limit
	fetchModeUnknown = "unknown" // 헤더가 하나라도 없거나 비었거나 정수가 아님 — 초당 1회
)

// BacktestFetch 는 일봉을 받은 과정의 요약임(받기의 진행 원장에서 셈 — 여러 번 이어받았으면 그 합).
// AsOf 는 계획을 만든 날의 그 시장 현지 날짜(이 날짜 앞의 봉만 입력에 실림), Mode 는 한 번이라도 한도 미상이었으면 unknown,
// Limit 은 본 가장 작은 초당 한도(미상이면 0), Unfinished 는 끝 줄 없이 끊긴 실행 수(그 실행들의 호출 수 · 소요 시간은 합계에 없음).
type BacktestFetch struct {
	AsOf           string `json:"as_of"`
	Mode           string `json:"mode"`
	Limit          int    `json:"limit,omitempty"`
	Backoffs       int    `json:"backoffs"`
	ElapsedSeconds int    `json:"elapsed_seconds"`
	Calls          int    `json:"calls"`
	Unfinished     int    `json:"unfinished_runs"`
}

// BacktestDay 는 하루의 결과 기록임. RulePassed 는 레인("A" · "B")별로 그날 규칙을 통과한 종목, Equity 는 계좌별 그 시장 총자산(현금 + Σ 수량 × D 이하 마지막 종가).
type BacktestDay struct {
	Date       string             `json:"date"`
	Regime     string             `json:"regime"`
	RegimeCode string             `json:"regime_code,omitempty"`
	Trades     map[string][]Trade `json:"trades"`
	Events     []Event            `json:"events"`
	// 이름이 Passed 가 아닌 까닭: internal/candidate 의 census(TestOnlyTheListedFilesCanNameTheChaseVerdict)가 저장소 전체에서 `.Passed` 선택자를
	// 매수 판정(candidate.Chase.Passed) 읽기로 셈 — 이 칸은 그 판정과 무관함(JSON 키는 그대로 "passed").
	RulePassed map[string][]string `json:"passed"`
	Equity     map[string]string   `json:"equity"`
	log        DayLog              // 그날 단계 기록 전체(후보별 신호 포함) — 결과 파일에는 싣지 않고 시험이 읽음
}

// backtestSeries 는 종목(또는 지수) 하나의 일봉을 날짜 오름차순으로 둔 것임. raw[i] 의 날짜가 dates[i].
// good 은 앞에서부터 해석에 성공한 봉(len(good) = 첫 결함 봉 또는 첫 중복 날짜의 자리) — D 이하 봉이 그 자리를 넘으면
// 규칙 코드의 parseSeries 가 그 종목을 거절하므로(daily_invalid), 여기서도 그날부터 「해석 불가」 로 봄(D 뒤의 결함이 D 일 입력을 바꾸지 않게 앞에서부터 셈).
type backtestSeries struct {
	dates []string
	raw   []DailyBar
	good  []dayBar
}

// upTo 는 day 이하 봉 수임.
func (s backtestSeries) upTo(day string) int { return sort.SearchStrings(s.dates, day+"\x00") }

// parsed 는 day 이하 봉의 해석 결과임(ok=false 면 그 구간에 결함 봉 · 중복 날짜가 있음).
func (s backtestSeries) parsed(day string) ([]dayBar, bool) {
	n := s.upTo(day)
	if n > len(s.good) {
		return nil, false
	}
	return s.good[:n], true
}

func newBacktestSeries(m Market, bars []DailyBar) (backtestSeries, error) {
	mi := markets[m]
	s := backtestSeries{dates: make([]string, len(bars)), raw: append([]DailyBar(nil), bars...)}
	type dated struct {
		date string
		bar  DailyBar
	}
	ds := make([]dated, len(bars))
	for i, b := range bars {
		d, err := dailyDate(mi, b.Timestamp)
		if err != nil {
			return backtestSeries{}, err
		}
		ds[i] = dated{d, b}
	}
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].date < ds[j].date })
	clean := true
	for i, d := range ds {
		s.dates[i], s.raw[i] = d.date, d.bar
		if !clean {
			continue
		}
		one, err := parseSeries(m, []DailyBar{d.bar})
		if err != nil || (i > 0 && ds[i-1].date == d.date) {
			clean = false
			continue
		}
		s.good = append(s.good, one[0])
	}
	return s, nil
}

// backtestWorld 는 입력 파일을 날짜 순으로 정리한 것임. 날마다 여기서 D 이하만 잘라 입력을 만듦.
type backtestWorld struct {
	m       Market
	days    []string // 거래일 = 지수 일봉 날짜(오름차순, 중복 없음)
	index   backtestSeries
	stocks  map[string]backtestSeries
	symbols []string // 정렬
}

func newBacktestWorld(in BacktestInputs) (*backtestWorld, error) {
	if _, ok := markets[in.Market]; !ok {
		return nil, fmt.Errorf("a233: backtest: unknown market %q", in.Market)
	}
	w := &backtestWorld{m: in.Market, stocks: map[string]backtestSeries{}}
	var err error
	if w.index, err = newBacktestSeries(in.Market, in.IndexDaily); err != nil {
		return nil, fmt.Errorf("a233: backtest: index daily: %w", err)
	}
	for _, d := range w.index.dates {
		if n := len(w.days); n == 0 || w.days[n-1] != d {
			w.days = append(w.days, d)
		}
	}
	if len(w.days) == 0 {
		return nil, fmt.Errorf("a233: backtest: %s has no index daily bar — trading days unknown", in.Market)
	}
	for sym, bars := range in.Daily {
		if w.stocks[sym], err = newBacktestSeries(in.Market, bars); err != nil {
			return nil, fmt.Errorf("a233: backtest: daily %s: %w", sym, err)
		}
		w.symbols = append(w.symbols, sym)
	}
	sort.Strings(w.symbols)
	return w, nil
}

// backtestValueDigits 는 거래대금(종가 × 거래량)을 시가총액 칸에 적는 소수 자릿수임(US 가격이 센트 단위).
const backtestValueDigits = 2

// dayInput 은 D 일의 단계 입력임 — 봉 · 거래일은 D 이하만 넣음(룩어헤드를 규칙 코드에 기대지 않고 입력에서 자름).
// 후보는 D 이하 봉이 하나라도 있는 모든 종목이고, 공시에서 오는 칸은 그 규칙을 끄는 값으로 채움(D10 147):
// 업종 = 종목 코드(업종 묶음 없음), 시가총액 칸 = D 일 거래대금(하루 2건 우선순위), 레인 A 항목 2 · 3 · 4 · 6 의 합 = 문턱 − 항목 7(총점이 늘 문턱 —
// KR 1차 1/3), US 실적 구간 밖, 레인 B 상승여력 1 · 재무 필터 통과 · 논리 손절 사유 없음. 배당 · 논리 손절 표지 · 창 확인 칸은 비움.
func (w *backtestWorld) dayInput(day string) (DayInput, error) {
	n := sort.SearchStrings(w.days, day)
	if n == len(w.days) || w.days[n] != day {
		return DayInput{}, fmt.Errorf("a233: backtest: %s %s is not a trading day (no index daily bar)", w.m, day)
	}
	k := w.index.upTo(day)
	in := DayInput{Market: w.m, Date: day, TradingDays: w.days[: n+1 : n+1], IndexDaily: w.index.raw[:k:k], Daily: map[string][]DailyBar{}}
	for _, sym := range w.symbols {
		st := w.stocks[sym]
		k := st.upTo(day)
		if k == 0 {
			continue // 아직 봉이 없는 종목(뒤에 상장) — 그날 후보가 아님
		}
		in.Daily[sym] = st.raw[:k:k]
		sector, value, sum, outside := sym, "0.00", laneAPass, false
		if s, ok := st.parsed(day); ok && len(s) > 0 {
			if last := s[len(s)-1]; last.date == day {
				value = mul(last.close, last.vol).FloatString(backtestValueDigits)
			}
			// 항목 7 은 실시간과 같은 함수로 구함. 못 구하면(이력 짧음) 규칙이 가격 검사에서 먼저 탈락시키므로 합은 쓰이지 않음.
			if item7, _, _, err := laneAItem7(s); err == nil {
				sum = laneAPass - item7
			}
		}
		var pts [4]int
		for i := range pts {
			pts[i] = min(sum, laneAItemPointsMax)
			sum -= pts[i]
		}
		in.CandidatesA = append(in.CandidatesA, CandidateA{Symbol: sym, Sector: &sector, MarketCap: &value,
			Item2: &pts[0], Item3: &pts[1], Item4: &pts[2], Item6: &pts[3], USEarningsWindow: &outside})
		if w.m == MarketKR {
			upside, pass, clean := "1", true, ""
			in.CandidatesB = append(in.CandidatesB, CandidateB{Symbol: sym, Sector: &sector, MarketCap: &value, Upside: &upside, FilterPass: &pass, LogicStop: &clean})
		}
	}
	return in, nil
}

// fills 는 D 일의 체결 입력임: 종목마다 D 일 일봉(시가 O · 고가 H · 저가 L · 종가 C)을 분봉 둘로 옮김 —
// 진입 시각 이름표 봉 = O · O · O · O, 그 다음 분 봉 = O · H · L · C. 실시간 체결 코드가 이 둘을 읽으면 D11 의 일봉 근사가 나옴
// (시장가 진입 = 시가, 지정가 = 시가 ≤ 지정가면 시가 · 아니면 저가 ≤ 지정가면 지정가, 손절 = min(손절선, 시가), 같은 날 손절 먼저, 산 날의 고저도 잼).
// 봉 없는 날은 봉을 만들지 않음. 거래량은 일봉 값을 그대로 실음 — 거래량 0 인 날은 실시간의 빈 봉 규칙(D4: 0거래량 봉 = 빈 봉)이 체결을 만들지 않음
// (여기서 따로 거르지 않음 — 같은 규칙을 두 자리에 두지 않음). 값이 깨진 봉도 글자 그대로 옮겨 실시간의 결함 봉 처리를 받게 함.
// 지수 분봉은 등락 0 인 평탄한 값 — 갭 조건은 어느 날에도 서지 않음(미적용).
func (w *backtestWorld) fills(day string) (MinuteFills, error) {
	cal := StandardSession(w.m, day)
	s, err := cal.session()
	if err != nil {
		return MinuteFills{}, err
	}
	d, err := time.ParseInLocation("2006-01-02", day, s.loc)
	if err != nil {
		return MinuteFills{}, err
	}
	stamp := func(min int) string {
		return time.Date(d.Year(), d.Month(), d.Day(), min/60, min%60, 0, 0, s.loc).In(kst).Format(selfTestStamp)
	}
	f := MinuteFills{Cal: &cal, Index: []Bar{}, Stocks: map[string][]Bar{}}
	for min := s.open + 1; min <= s.entry; min++ {
		f.Index = append(f.Index, Bar{Timestamp: stamp(min), Open: "1", High: "1", Low: "1", Close: "1", Volume: "1"})
	}
	for _, sym := range w.symbols {
		st := w.stocks[sym]
		f.Stocks[sym] = []Bar{}
		k := st.upTo(day)
		if k == 0 || st.dates[k-1] != day {
			continue
		}
		b := st.raw[k-1]
		f.Stocks[sym] = []Bar{
			{Timestamp: stamp(s.entry), Open: b.Open, High: b.Open, Low: b.Open, Close: b.Open, Volume: b.Volume},
			{Timestamp: stamp(s.entry + 1), Open: b.Open, High: b.High, Low: b.Low, Close: b.Close, Volume: b.Volume},
		}
	}
	return f, nil
}

// backtestAccounts 는 그 시장에서 도는 계좌임(레인 B 는 KR 전용).
func backtestAccounts(m Market) []string {
	if m == MarketKR {
		return []string{AccountA, AccountB, AccountBNoAvg}
	}
	return []string{AccountA}
}

// run 은 first 부터 마지막 거래일까지 하루씩 전진시킴(실시간과 같은 시드의 새 원장, 날마다 체결 단계 → 신호 단계).
func (w *backtestWorld) run(first string) ([]BacktestDay, error) {
	n := sort.SearchStrings(w.days, first)
	if n == len(w.days) || w.days[n] != first {
		return nil, fmt.Errorf("a233: backtest: %s %s is not a trading day (no index daily bar)", w.m, first)
	}
	ledger := NewLedger()
	var out []BacktestDay
	for _, day := range w.days[n:] {
		in, err := w.dayInput(day)
		if err != nil {
			return nil, err
		}
		f, err := w.fills(day)
		if err != nil {
			return nil, err
		}
		next, log, err := AdvanceDay(ledger, in, f)
		if err != nil {
			return nil, fmt.Errorf("a233: backtest: %s %s: %w", w.m, day, err)
		}
		ledger = next
		pr := next.Progress[w.m]
		rec := BacktestDay{Date: day, Regime: pr.Regime.Regime, RegimeCode: pr.Regime.Code, Trades: log.Trades, Events: log.Events,
			RulePassed: map[string][]string{}, Equity: map[string]string{}, log: log}
		for _, sig := range log.Signals {
			if sig.Pass {
				rec.RulePassed[sig.Lane] = append(rec.RulePassed[sig.Lane], sig.Symbol)
			}
		}
		for i := range next.Accounts {
			a := &next.Accounts[i]
			if !slices.Contains(backtestAccounts(w.m), a.ID) {
				continue
			}
			marks := map[string]*big.Rat{}
			for _, p := range a.Positions {
				if p.Market != w.m {
					continue
				}
				if s, ok := w.stocks[p.Symbol].parsed(day); ok && len(s) > 0 {
					marks[p.Symbol] = s[len(s)-1].close
				}
			}
			b, ok := a.book(w.m, marks)
			if !ok {
				return nil, fmt.Errorf("a233: backtest: %s %s: account %s holds a symbol with no close up to the day", w.m, day, a.ID)
			}
			rec.Equity[a.ID] = fmtMoney(w.m, b.equity)
		}
		out = append(out, rec)
	}
	return out, nil
}

// backtestRun 은 입력을 first 부터 끝까지 돌린 날 기록임.
func backtestRun(in BacktestInputs, first string) ([]BacktestDay, error) {
	w, err := newBacktestWorld(in)
	if err != nil {
		return nil, err
	}
	return w.run(first)
}

// backtestWindowStart 는 마지막 거래일에서 months 개월 앞 날짜 이후의 첫 거래일임(그 앞 봉은 이평 · 52주 고가의 워밍업).
// 앞 달에 같은 날이 없으면 그 달 말일로 맞춤(3월 31일의 1개월 앞 = 2월 말일). 이력이 더 짧으면 첫 거래일.
func backtestWindowStart(days []string, months int) (string, error) {
	if months <= 0 {
		return "", fmt.Errorf("a233: backtest: months must be 1 or more, got %d", months)
	}
	if len(days) == 0 {
		return "", fmt.Errorf("a233: backtest: no trading day")
	}
	last, err := time.Parse("2006-01-02", days[len(days)-1])
	if err != nil {
		return "", err
	}
	month := time.Date(last.Year(), last.Month()-time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	cut := month.AddDate(0, 0, min(last.Day(), month.AddDate(0, 1, -1).Day())-1).Format("2006-01-02")
	return days[sort.SearchStrings(days, cut)], nil
}

// BacktestResult 는 결과 파일(results.json)임. 지표는 backtest_report.go 가 날 기록에서 셈.
type BacktestResult struct {
	Market       Market                 `json:"market"`
	Months       int                    `json:"months"`
	FirstDay     string                 `json:"first_day"`
	LastDay      string                 `json:"last_day"`
	TradingDays  int                    `json:"trading_days"`
	Symbols      int                    `json:"symbols"`
	UnjudgedDays int                    `json:"regime_unjudged_days"`
	Missing      []BacktestMissing      `json:"missing,omitempty"`
	Fetch        *BacktestFetch         `json:"fetch,omitempty"`
	Accounts     []BacktestAccountStats `json:"accounts"`
	Days         []BacktestDay          `json:"days"`
}

// Backtest 는 입력의 마지막 months 개월을 돌려 결과를 만듦.
func Backtest(in BacktestInputs, months int) (BacktestResult, error) {
	w, err := newBacktestWorld(in)
	if err != nil {
		return BacktestResult{}, err
	}
	first, err := backtestWindowStart(w.days, months)
	if err != nil {
		return BacktestResult{}, err
	}
	days, err := w.run(first)
	if err != nil {
		return BacktestResult{}, err
	}
	stats, err := backtestStats(in.Market, days)
	if err != nil {
		return BacktestResult{}, err
	}
	res := BacktestResult{Market: in.Market, Months: months, FirstDay: first, LastDay: w.days[len(w.days)-1], TradingDays: len(days),
		Symbols: len(w.symbols), Missing: backtestSortedMissing(in.Missing), Fetch: in.Fetch, Accounts: stats, Days: days}
	for _, d := range days {
		if regimeUnjudged(d.RegimeCode) {
			res.UnjudgedDays++
		}
	}
	return res, nil
}
