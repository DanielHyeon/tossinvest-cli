package main

// selftest.go 는 self-test 명령임(tasks 3.12 · design D10 146): 코드로 만든 고정 입력으로 KR · US 각 20 거래일을 임시 폴더에 전진시키고
// verify · report 까지 돌림 — 설치한 실행 파일이 규칙 계산 → 원장 → 상태 쓰기 → 재현 검증 → 리포트를 끝까지 도는지 보는 연기 시험임.
// 외부 호출 0: 공식 API · OpenDART · EDGAR 클라이언트를 만들지 않고 키 · 설정 폴더 · 상태 루트 · 시계를 읽지 않음(날짜는 코드에 박힌 달력).
// 재는 범위는 상태 계층 공급자(Supplier) 아래임 — 응답 파서와 공시 조립은 돌리지 않음(그쪽은 go 시험이 덮음).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	selfTestHistory = 299 // 첫 실행일 앞에 두는 일봉 수(레인 B 차트 조건 52주 · 200일선이 서는 길이)
	selfTestRunDays = 20  // 시장마다 전진시키는 거래일 수(tasks 3.12)
	selfTestStamp   = "2006-01-02T15:04:05.000-07:00"
)

// selfBar 는 합성 봉 하나의 시가 · 고가 · 저가 · 종가임.
type selfBar struct{ o, h, l, c string }

// selfWorld 는 한 시장의 합성 입력임: 평일 달력, 오르는 지수(국면 공격), 종목 일봉, 날짜별 분봉 덮어쓰기.
type selfWorld struct {
	m     Market
	days  []string
	index []DailyBar
	daily map[string][]DailyBar
	base  map[string]string                    // 종목별 분봉 기본 가격
	byDay map[string]map[string]map[string]Bar // 날짜 → 종목 → (현지 HH:MM → 덮어쓸 봉)
	candA []CandidateA
	candB []CandidateB
}

// selfTestDays 는 2025-01-01 부터 평일 n 개임(휴장 없는 합성 달력).
func selfTestDays(n int) []string {
	var out []string
	for d := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC); len(out) < n; d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			out = append(out, d.Format("2006-01-02"))
		}
	}
	return out
}

// selfDaily 는 days[i] 에 bars[i] 를 놓은 일봉을 공식 응답 모양(현지 자정의 +09:00 표기 · 최신 먼저)으로 만듦.
func selfDaily(m Market, days []string, bars []selfBar) ([]DailyBar, error) {
	if len(days) != len(bars) {
		return nil, fmt.Errorf("a233: self-test: %d days, %d bars", len(days), len(bars))
	}
	out := make([]DailyBar, 0, len(days))
	for i := len(days) - 1; i >= 0; i-- {
		d, err := time.ParseInLocation("2006-01-02", days[i], markets[m].loc)
		if err != nil {
			return nil, err
		}
		b := bars[i]
		out = append(out, DailyBar{Timestamp: d.In(kst).Format(selfTestStamp), Open: b.o, High: b.h, Low: b.l, Close: b.c, Volume: "1000"})
	}
	return out, nil
}

// selfMinute 는 그날 정규장 전 분을 price 로 채우고 over(현지 HH:MM → 봉)로 덮은 1분봉임(최신 먼저).
func selfMinute(m Market, day, price string, over map[string]Bar) ([]Bar, error) {
	s, err := StandardSession(m, day).session()
	if err != nil {
		return nil, err
	}
	d, err := time.ParseInLocation("2006-01-02", day, s.loc)
	if err != nil {
		return nil, err
	}
	var out []Bar
	for mm := s.close; mm > s.open; mm-- {
		b, ok := over[fmt.Sprintf("%02d:%02d", mm/60, mm%60)]
		if !ok {
			b = Bar{Open: price, High: price, Low: price, Close: price, Volume: "100"}
		}
		b.Timestamp = d.Add(time.Duration(mm) * time.Minute).In(kst).Format(selfTestStamp)
		out = append(out, b)
	}
	return out, nil
}

// selfPullback 은 레인 A 「20일선 위 눌림」 신호가 마지막 봉에 나는 n 봉임: 하루 1 씩 오르다가 마지막 날 저가가 20일선을 건드리고 위에서 마감.
func selfPullback(n int, lastHigh string) []selfBar {
	out := make([]selfBar, n)
	for i := 0; i < n-1; i++ {
		c := 1000 + i - (n - 260)
		out[i] = selfBar{fmt.Sprint(c), fmt.Sprint(c + 5), fmt.Sprint(c - 5), fmt.Sprint(c)}
	}
	out[n-1] = selfBar{"1262", lastHigh, "1240", "1270"}
	return out
}

// selfBase 는 레인 B 차트 조건(주봉 최고 ÷ 최저 2~3배 · 26주 횡보 · 중앙 이하)을 통과하는 n 봉임: 앞 100봉 2600, 뒤는 1050 횡보.
func selfBase(n int) []selfBar {
	out := make([]selfBar, n)
	for i := range out {
		out[i] = selfBar{"1050", "1060", "990", "1050"}
		if i < 100 {
			out[i] = selfBar{"2600", "2610", "2590", "2600"}
		}
	}
	return out
}

// selfRepeat 는 bars 뒤에 b 를 n 번 붙임.
func selfRepeat(bars []selfBar, b selfBar, n int) []selfBar {
	for i := 0; i < n; i++ {
		bars = append(bars, b)
	}
	return bars
}

// newSelfWorld 는 시장 m 의 runDays 거래일짜리 합성 세계임(runDays ≥ 3 — 신호 · 체결 · 익절 날). 첫 실행일(days[selfTestHistory])에 신호가 나고, 다음 날 체결, 그다음 날 익절 · 물타기가 닿게 짬.
// KR: 레인 A 후보 P(눌림 진입 → 목표가 익절) · 레인 B 후보 S(레그 1 지정가 → 종가가 물타기 발동가 아래 → 물타기는 계좌 B 만 → 1단계 익절).
// US: 레인 A 후보 AAPL(소수 수량 · 소수 52주 고가). 그 뒤 날은 값이 그대로인 봉 — 무엇이 더 일어나는지는 규칙이 정함.
func newSelfWorld(m Market, runDays int) (*selfWorld, error) {
	if runDays < 3 {
		return nil, fmt.Errorf("a233: self-test: %d run days, want 3 or more", runDays)
	}
	n := selfTestHistory + runDays
	w := &selfWorld{m: m, days: selfTestDays(n), daily: map[string][]DailyBar{}}
	fill, next := w.days[selfTestHistory+1], w.days[selfTestHistory+2]
	idx := make([]selfBar, n)
	for i := range idx {
		p := fmt.Sprint(2000 + i)
		idx[i] = selfBar{p, p, p, p}
	}
	tail := runDays - 1 // 신호가 난 날 뒤의 봉 수
	held := selfBar{"1270", "1275", "1265", "1270"}
	sector, mcap, two, no := "C26", "1000000000", 2, false
	a := func(sym string) CandidateA {
		return CandidateA{Symbol: sym, Sector: &sector, MarketCap: &mcap, Item2: &two, Item3: &two, Item4: &two, Item6: &two, USEarningsWindow: &no}
	}
	series := map[string][]selfBar{}
	switch m {
	case MarketKR:
		upside, pass, clean := "0.9", true, ""
		series["P"] = selfRepeat(selfPullback(selfTestHistory+1, "1272"), held, tail)
		// 체결일 일봉(저가 890 · 종가 900)이 물타기 발동가(레그 1 평단 − 1.5 × ATR14) 아래로 내려 물타기 조건이 닿음.
		s := append(selfBase(selfTestHistory+1), selfBar{"1050", "1060", "890", "900"})
		series["S"] = selfRepeat(s, selfBar{"1050", "1060", "990", "1050"}, tail-1)
		w.base = map[string]string{"P": "1270", "S": "1050"}
		w.byDay = map[string]map[string]map[string]Bar{
			fill: {"S": {"10:00": {Open: "1050", High: "1050", Low: "1020", Close: "1040", Volume: "100"}}},
			next: {
				"P": {"13:00": {Open: "1270", High: "1272", Low: "1270", Close: "1271", Volume: "100"}},
				"S": {"10:30": {Open: "900", High: "900", Low: "885", Close: "890", Volume: "100"},
					"11:00": {Open: "1050", High: "1100", Low: "1050", Close: "1055", Volume: "100"}},
			},
		}
		w.candA = []CandidateA{a("P")}
		w.candB = []CandidateB{{Symbol: "S", Sector: &sector, MarketCap: &mcap, Upside: &upside, FilterPass: &pass, LogicStop: &clean}}
	case MarketUS:
		series["AAPL"] = selfRepeat(selfPullback(selfTestHistory+1, "1272.37"), held, tail)
		w.base = map[string]string{"AAPL": "1270"}
		w.byDay = map[string]map[string]map[string]Bar{
			next: {"AAPL": {"13:00": {Open: "1270", High: "1273", Low: "1270", Close: "1271", Volume: "100"}}},
		}
		w.candA = []CandidateA{a("AAPL")}
	default:
		return nil, fmt.Errorf("a233: self-test: unknown market %q", m)
	}
	var err error
	if w.index, err = selfDaily(m, w.days, idx); err != nil {
		return nil, err
	}
	for sym, bars := range series {
		if w.daily[sym], err = selfDaily(m, w.days, bars); err != nil {
			return nil, err
		}
	}
	return w, nil
}

// supply 는 그날 단계의 입력임(체결 단계만 분봉을 실음). 일봉은 전 기간을 넣어 둠 — D 이하만 쓰는 것은 규칙 코드 몫(룩어헤드 시험이 따로 봄).
// 창 확인 칸 X(CalendarCheckedFrom)는 합성 이력의 첫날로 늘 적음: 생산 공급자처럼 「빈 X = 검사 안 함」 이 아니라 「창 끝까지 확인함(X ≤ W0)」 갈래를 돌림.
func (w *selfWorld) supply(_ Ledger, day, stage string) (StageInput, error) {
	in := StageInput{Stage: stage, Day: DayInput{Market: w.m, Date: day, TradingDays: w.days, IndexDaily: w.index, Daily: w.daily,
		CandidatesA: w.candA, CandidatesB: w.candB, CalendarCheckedFrom: w.days[0]}}
	if stage != StageFills {
		return in, nil
	}
	cal := StandardSession(w.m, day)
	f := MinuteFills{Cal: &cal, Stocks: map[string][]Bar{}}
	var err error
	if f.Index, err = selfMinute(w.m, day, "2500", nil); err != nil {
		return StageInput{}, err
	}
	for sym, price := range w.base {
		if f.Stocks[sym], err = selfMinute(w.m, day, price, w.byDay[day][sym]); err != nil {
			return StageInput{}, err
		}
	}
	in.Fills = &f
	return in, nil
}

// selfTestMarkets 는 self-test 가 도는 시장 순서임.
var selfTestMarkets = []Market{MarketKR, MarketUS}

// selfTestBuild 는 root 에 두 시장을 runDays 거래일씩 전진시킴(날마다 체결 → 신호, 생산과 같은 Run). 마지막 날짜를 돌려줌.
// Run 은 부를 때마다 이미 쓴 단계를 전부 다시 계산해 대조하므로 걸리는 시간은 날 수의 제곱에 비례함(20 일 = 약 30 초) — 명령은 20, 시험은 짧게.
func selfTestBuild(root string, runDays int) (string, error) {
	last := ""
	for _, m := range selfTestMarkets {
		w, err := newSelfWorld(m, runDays)
		if err != nil {
			return "", err
		}
		for _, day := range w.days[selfTestHistory:] {
			for _, stage := range []string{StageFills, stageSignals} {
				if err := Run(root, m, day, stage, w.days, w.supply); err != nil {
					return "", fmt.Errorf("a233: self-test: %s %s %s: %w", m, day, stage, err)
				}
			}
			last = day
		}
	}
	return last, nil
}

// selfTestTrades 는 root 의 시장 · 계좌별 체결 수임(모든 단계의 accounts.json 을 합침).
func selfTestTrades(root string) (map[Market]map[string]int, map[Market]int, error) {
	trades, stages := map[Market]map[string]int{}, map[Market]int{}
	for _, m := range selfTestMarkets {
		refs, err := marketStages(root, m)
		if err != nil {
			return nil, nil, err
		}
		stages[m], trades[m] = len(refs), map[string]int{}
		for _, ref := range refs {
			files, err := readStage(ref)
			if err != nil {
				return nil, nil, err
			}
			var acc StageAccounts
			if err := json.Unmarshal(files[2], &acc); err != nil {
				return nil, nil, fmt.Errorf("a233: self-test: %s %s accounts.json: %w", m, ref.name(), err)
			}
			for id, ts := range acc.Trades {
				trades[m][id] += len(ts)
			}
		}
	}
	return trades, stages, nil
}

// selfTestRequire 는 체결 수가 「도구가 실제로 돌았다」 를 말하는지 봄: KR 은 세 계좌 모두, US 는 계좌 A 가 한 건 이상 체결하고(레인 B 는 KR 전용),
// KR 의 B 체결 수가 B-noavg 보다 많아야 함 — 물타기는 B 만 하므로 두 계좌가 갈리지 않으면 비교 도구의 핵심 길이 안 돈 것임.
// 값 자체는 규칙 판이 바뀌면 달라지므로 고정하지 않음.
func selfTestRequire(trades map[Market]map[string]int) error {
	for _, need := range []struct {
		m  Market
		id string
	}{{MarketKR, AccountA}, {MarketKR, AccountB}, {MarketKR, AccountBNoAvg}, {MarketUS, AccountA}} {
		if trades[need.m][need.id] < 1 {
			return fmt.Errorf("a233: self-test: %s account %s has no trade", need.m, need.id)
		}
	}
	if kr := trades[MarketKR]; kr[AccountB] <= kr[AccountBNoAvg] {
		return fmt.Errorf("a233: self-test: KR account B (%d trades) did not diverge from B-noavg (%d) — averaging never filled", kr[AccountB], kr[AccountBNoAvg])
	}
	return nil
}

// selfTestCheck 는 root(selfTestBuild 가 runDays 로 쓴 상태)를 생산과 같은 verify · report 로 확인하고 요약 줄을 out 에 씀.
func selfTestCheck(root, asOf string, runDays int, out io.Writer) error {
	trades, stages, err := selfTestTrades(root)
	if err != nil {
		return err
	}
	total := 0
	for _, m := range selfTestMarkets {
		if want := 2 * runDays; stages[m] != want {
			return fmt.Errorf("a233: self-test: %s has %d stages, want %d", m, stages[m], want)
		}
		total += stages[m]
		fmt.Fprintf(out, "self-test: %s %d거래일 · %d단계\n", m, runDays, stages[m])
	}
	n, err := Verify(root)
	if err != nil {
		return fmt.Errorf("a233: self-test: %w", err)
	}
	if n != total {
		return fmt.Errorf("a233: self-test: verify covered %d stages, want %d", n, total)
	}
	fmt.Fprintf(out, "self-test: verify %d단계 바이트 동일\n", n)
	if err := selfTestRequire(trades); err != nil {
		return err
	}
	kr := trades[MarketKR]
	fmt.Fprintf(out, "self-test: 체결 수 KR A %d · B %d · B-noavg %d / US A %d\n", kr[AccountA], kr[AccountB], kr[AccountBNoAvg], trades[MarketUS][AccountA])
	var rep bytes.Buffer
	if err := reportCommand(root, asOf, &rep); err != nil {
		return fmt.Errorf("a233: self-test: %w", err)
	}
	fmt.Fprintf(out, "self-test: report %d줄(as-of %s)\n", strings.Count(rep.String(), "\n"), asOf)
	return nil
}

// selfTestCommand 는 self-test 명령 본체임: 20 거래일을 생산과 같은 검사(selfTestCheck)로 돌림.
func selfTestCommand(out io.Writer) error { return selfTestIn(out, selfTestRunDays, selfTestCheck) }

// selfTestIn 은 임시 폴더에서 selfTestBuild → check 를 돌리고 폴더를 지움(실패해도 지움). 상태 루트(--state · 홈)는 쓰지 않음.
// check 가 통과해야만 PASS 줄을 냄. check 를 인자로 받는 까닭은 시험이 「검사 실패 → PASS 줄 없음 · 폴더 지움」 을 재게 하려는 것뿐임.
func selfTestIn(out io.Writer, runDays int, check func(root, asOf string, runDays int, out io.Writer) error) (err error) {
	dir, err := os.MkdirTemp("", "a233-self-test-")
	if err != nil {
		return err
	}
	defer func() {
		if rerr := os.RemoveAll(dir); err == nil {
			err = rerr
		}
	}()
	root := filepath.Join(dir, "state")
	asOf, err := selfTestBuild(root, runDays)
	if err != nil {
		return err
	}
	if err := check(root, asOf, runDays, out); err != nil {
		return err
	}
	fmt.Fprintln(out, "self-test: PASS(외부 호출 0 · 상태 루트 미사용 · 임시 폴더 지움)")
	return nil
}
