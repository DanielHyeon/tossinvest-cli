package main

// run_integration_test.go 는 run 명령의 여러 거래일 통합 시험임(W1 review §16 이월 — tasks 3.5 · 3.6 체크 조건):
// 가짜 공식 API + 가짜 공시 조립기로 KR 을 여러 날 돌려 레인 B 레그 매수 → 다음 날 물타기 체결(B 만), 분봉 빈 날(판정 불가),
// B · B-noavg 원장 분기, verify rc 0 을 accounts.json 체결 기록(kind · reason · 날짜)으로 단언함.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

// runSeries 는 계산 계층 봉(시각 문자열)을 fixture 이력(오름차순)으로 옮김.
func runSeries(t *testing.T, currency string, bars []Bar) *officialSeries {
	t.Helper()
	s := &officialSeries{currency: currency}
	for _, b := range bars {
		at, err := time.Parse(time.RFC3339, b.Timestamp)
		if err != nil {
			t.Fatal(err)
		}
		s.bars = append(s.bars, officialSeriesBar{at: at, bar: b})
	}
	sort.Slice(s.bars, func(i, j int) bool { return s.bars[i].at.Before(s.bars[j].at) })
	return s
}

func dailyAsBars(d []DailyBar) []Bar {
	out := make([]Bar, len(d))
	for i, b := range d {
		out[i] = Bar{Timestamp: b.Timestamp, Open: b.Open, High: b.High, Low: b.Low, Close: b.Close, Volume: b.Volume}
	}
	return out
}

// laneBDisc 는 레인 B 후보에 공시 필드를 채우는 시험 조립기임(fixture candB — 상승여력 90% · 필터 통과 · 논리 손절 없음).
// market_cap 은 공급자가 D 종가 × 발행주식수로 다시 잰 값을 그대로 둠. 레인 A 는 채우지 않음(input_missing 보류).
type laneBDisc struct{}

func (laneBDisc) Lanes() (bool, bool) { return true, true }
func (laneBDisc) Assemble(_ context.Context, _ *discSession, in *StageInput) error {
	for i, c := range in.Day.CandidatesB {
		filled := candB(c.Symbol, "0.9")
		filled.MarketCap = c.MarketCap
		in.Day.CandidatesB[i] = filled
	}
	return nil
}

// TestRunKRLaneBAveragingAcrossDays 는 KR run 을 거래일 넷으로 돌림(d2 의 두 단계는 d3 체결 실행이 메움):
// d0 신호 → d1 체결 10:00 레그 1 지정가 1029(B · B-noavg 둘 다) → d1 종가 900 이 물타기 조건(발동가 913, krAvgDay300) → d2 10:30 물타기 891 체결(B 만) →
// d3 은 종목 1분봉이 비어 청산 판정 불가. 주(週)에 4 거래일(금요일 휴장)인 달력 — 250 봉이 레인 B 차트 조건 52 주를 넘게.
func TestRunKRLaneBAveragingAcrossDays(t *testing.T) {
	const sym = "000100"
	var all []string
	for d := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC); len(all) < 303; d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Friday && wd != time.Saturday && wd != time.Sunday {
			all = append(all, d.Format("2006-01-02"))
		}
	}
	d0, d1, d2, d3 := all[299], all[300], all[301], all[302]
	w := newRunWorld(t, []string{d0, d1, d2, d3})
	runDeps.disc = laneBDisc{}
	f := w.f
	// 달력의 직전 · 다음 영업일은 이 시험의 거래일 목록(금 · 토 · 일 휴장)에서 냄 — d3 다음은 같은 규칙의 다음 날(r1i, 공식 명세의 필수 칸).
	nd, _ := time.Parse("2006-01-02", d3)
	for nd = nd.AddDate(0, 0, 1); nd.Weekday() == time.Friday || nd.Weekday() == time.Saturday || nd.Weekday() == time.Sunday; nd = nd.AddDate(0, 0, 1) {
	}
	for i := 299; i <= 302; i++ {
		n := nd.Format("2006-01-02")
		if i < 302 {
			n = all[i+1]
		}
		f.calendar["KR|"+all[i]] = calendarJSON(MarketKR, all[i], all[i-1], n)
	}
	// 옛 날짜(창 확인이 걷는 d0 앞)도 이 세계의 거래일(금 · 토 · 일 휴장)로 답함(r1j) — 평일 달력이면 금요일이 봉 없는 영업일(구멍)이 됨.
	f.oldCalendarJSON = calendarFromList(all)
	specs := append(laneBBase(300), krAvgDay300, dspec{"1050", "1060", "990", "1050", "1000"}, dspec{"1050", "1060", "990", "1050", "1000"})
	f.series[officialStockKey(sym, "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, specs)))
	f.series[officialIndexKey("KOSPI", "1d")] = runSeries(t, "", dailyAsBars(dailyFor(t, MarketKR, all, risingIndex(303))))
	over := map[string]map[string]Bar{
		d1: {"10:00": {Open: "1050", High: "1050", Low: "1020", Close: "1040", Volume: "100"}},
		d2: {"10:30": {Open: "900", High: "900", Low: "885", Close: "890", Volume: "100"}, "11:00": {Open: "1050", High: "1095", Low: "1050", Close: "1055", Volume: "100"}},
	}
	var stock, index []Bar
	for _, d := range []string{d0, d1, d2, d3} {
		index = append(index, minuteDay(t, MarketKR, d, "2500", nil)...)
		if d != d3 { // d3: 종목 1분봉 없음(개장 분 미도달 → 판정 불가)
			stock = append(stock, minuteDay(t, MarketKR, d, "1050", over[d])...)
		}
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
	for _, c := range []struct {
		day    string
		stage  string
		hh, mm int
	}{
		{d0, StageFills, 15, 45}, {d0, stageSignals, 20, 30},
		{d1, StageFills, 15, 45}, {d1, stageSignals, 20, 30},
		{d3, StageFills, 15, 45}, // d2 체결 · d2 신호를 메운 뒤 d3 체결
		{d3, stageSignals, 20, 30},
	} {
		if rc, out, errOut := w.run(t, atKST(c.day, c.hh, c.mm), "--market", "KR", "--date", c.day, "--stage", c.stage); rc != 0 {
			t.Fatalf("%s %s rc %d out %q err %q", c.day, c.stage, rc, out, errOut)
		}
	}
	acc := func(day string) StageAccounts {
		t.Helper()
		b, err := os.ReadFile(stagePath(w.state, MarketKR, day, StageFills, "accounts.json"))
		if err != nil {
			t.Fatal(err)
		}
		var a StageAccounts
		if err := json.Unmarshal(b, &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	// brief 는 체결 한 건의 (날짜 · 방향 · 종류 · 사유 · 이름표 · 가격 · 레그 · 물타기 차수) 요약임.
	brief := func(day string, ts []Trade) []string {
		var out []string
		for _, x := range ts {
			out = append(out, fmt.Sprintf("%s %s %s %s %s %s leg%d avg%d", day, x.Side, x.Kind, x.Reason, x.Label, x.Price, x.Leg, x.AveragingTranche))
		}
		return out
	}
	got, events := map[string][]string{}, map[string][]string{}
	for _, d := range []string{d0, d1, d2, d3} {
		a := acc(d)
		for _, id := range []string{AccountA, AccountB, AccountBNoAvg} {
			got[id] = append(got[id], brief(d, a.Trades[id])...)
		}
		for _, e := range a.Events {
			events[d] = append(events[d], fmt.Sprintf("%s %s %s %s", e.Account, e.Symbol, e.Kind, e.Reason))
		}
	}
	// 물타기 9주 891 체결로 B 평단이 1024.8600 으로 내려가 11:00 고가 1095 에 1단계(평단 + 진입 ATR 70 = 1094.86 → 1095) 익절 — 사유에 평단 하향 표지.
	// B-noavg 는 평단 1029 라 1단계 1099 에 못 닿음(V2 D10 78 — 옛 +3% 1056 · 1060 에서 고가를 1056 → 1095 로 옮김).
	want := map[string][]string{
		AccountB: {
			d1 + " buy limit  10:00 1029 leg1 avg0",
			d2 + " buy limit  10:30 891 leg0 avg1",
			d2 + " sell take_profit step_1:avg_lowered 11:00 1095 leg0 avg0",
		},
		AccountBNoAvg: {d1 + " buy limit  10:00 1029 leg1 avg0"},
	}
	for _, id := range []string{AccountA, AccountB, AccountBNoAvg} {
		if fmt.Sprint(got[id]) != fmt.Sprint(want[id]) {
			t.Errorf("%s 체결 %q, want %q", id, got[id], want[id])
		}
	}
	wantEv := map[string][]string{d3: {"B 000100 exit_unavailable minute_unavailable", "B-noavg 000100 exit_unavailable minute_unavailable"}}
	if fmt.Sprint(events) != fmt.Sprint(wantEv) {
		t.Errorf("체결 단계 사건 %v, want %v", events, wantEv)
	}
	// 원장 분기: d1 체결 뒤 B · B-noavg 보유는 같고, d2 체결(물타기) 뒤 다름.
	pos := func(day, id string) string {
		for _, x := range acc(day).Ledger.Accounts {
			if x.ID == id {
				return jsonOf(t, x.Positions)
			}
		}
		t.Fatalf("%s 계좌 %s 없음", day, id)
		return ""
	}
	if pos(d1, AccountB) != pos(d1, AccountBNoAvg) || pos(d2, AccountB) == pos(d2, AccountBNoAvg) {
		t.Errorf("B · B-noavg 보유: d1 같음 %v · d2 다름 %v", pos(d1, AccountB) == pos(d1, AccountBNoAvg), pos(d2, AccountB) != pos(d2, AccountBNoAvg))
	}

	var out, errb bytes.Buffer
	if rc := cli([]string{"verify", "--state", w.state}, &out, &errb); rc != 0 || !strings.Contains(out.String(), "verify: 8 단계") {
		t.Fatalf("verify rc %d out %q err %q", rc, out.String(), errb.String())
	}
}
