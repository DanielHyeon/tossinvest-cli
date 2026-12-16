package main

// r1h_report_test.go 는 외부 리뷰 셋째 묶음 지적 4 · 5 · 6(사람 회신 2026-12-17 3번)의 리포트 시험임: 재무 필터 기여를 매매(포지션) 단위로,
// 사후 수익률이 더 이른 신호 단계의 봉을 찾음, US 갭의 「US 기록 없음」. 상태는 writeSynth 로 쓴 합성 단계(지어낸 종목 · 값).

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
)

// r1hLoad 는 root 의 상태를 Report 와 같은 순서(시장마다 단계 순)로 읽은 reporter 임 — 리포트 줄로 안 보이는 보존 단언에 씀.
func r1hLoad(t *testing.T, root, asOf string) *reporter {
	t.Helper()
	r := &reporter{st: map[Market][]loaded{}, asOf: asOf}
	for _, m := range []Market{MarketKR, MarketUS} {
		refs, err := marketStages(root, m)
		if err != nil {
			t.Fatal(err)
		}
		for _, ref := range refs {
			if ref.day > asOf {
				break
			}
			files, err := readStage(ref)
			if err != nil {
				t.Fatal(err)
			}
			l := loaded{ref: ref}
			for i, v := range []any{&l.in, &l.sigs, &l.acc} {
				if err := json.Unmarshal(files[i], v); err != nil {
					t.Fatal(err)
				}
			}
			r.st[m] = append(r.st[m], l)
		}
	}
	return r
}

// r1hSection 은 리포트에서 head 로 시작하는 절(다음 「## 」 전까지)의 줄들임.
func r1hSection(t *testing.T, out, head string) []string {
	t.Helper()
	i := strings.Index(out, head)
	if i < 0 {
		t.Fatalf("절 %q 없음\n%s", head, out)
	}
	body := out[i+len(head):]
	if j := strings.Index(body, "\n## "); j >= 0 {
		body = body[:j]
	}
	var lines []string
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "| ") {
			lines = append(lines, l)
		}
	}
	return lines
}

// r1hRebuyRoot 는 같은 종목 X 를 팔고 다시 산 KR 상태임(지어낸 값):
//
//	d0 신호: X 재무 결과 = 부채비율 통과 · 당좌비율 통과, Z 재무 결과 = 부채비율 통과(Z 는 사지 않음).
//	d1 체결: B 가 X 10주 1000 매수(새 매수 → 매매 1, d0 결과), Y 10주 1000 매수(d0 에 Y 결과 없음 → 필터 결과 없는 새 매수).
//	d1 신호: X 결과 = 부채비율 통과 · 당좌비율 적용 불가, Y 결과 = 부채비율 통과(Y 매수 뒤라 그 매수에 안 묶임).
//	d2 체결: X 10주 900 매도(보유 0 → 매매 1 닫힘, 기여 −1000) 뒤 X 10주 1000 다시 매수(매매 2, d1 결과).
//	d2 신호: X 결과 = 부채비율 미통과(fail) — 뒤에 바뀐 결과는 어느 매매에도 안 묶임.
//	d3 체결: X 배당 500(매매 2).
//	d3 신호(마지막): B 보유 X 10 · Y 10, 종가 X 1300 · Y 1100 → 끝 평가 X 13000(매매 2) · Y 11000.
//
// 매매 1 = −1000, 매매 2 = −10000 + 500 + 13000 = 3500, Y = −10000 + 11000 = 1000. 종목 단위(수리 전)라면 X 는 마지막 새 매수의 결과로 −1000 + 3500 = 2500.
func r1hRebuyRoot(t *testing.T) (string, []string) {
	t.Helper()
	root := t.TempDir()
	days := []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07"}
	check := func(c, s string) FinCheck { return FinCheck{Check: c, Status: s} }
	fin := func(sym string, cs ...FinCheck) FinResult {
		return FinResult{Symbol: sym, Status: FinStatusPass, Checks: cs}
	}
	tr := func(sym, side, qty, amount, after string) Trade {
		return Trade{Market: MarketKR, Symbol: sym, Side: side, Kind: TradeLimit, Label: "10:00", Price: "1000", Qty: qty, Amount: amount, Fee: "0",
			AvgPrice: "1000.0000", PositionQty: after, Invested: "10000"}
	}
	in := func(i int, fr []FinResult, daily map[string][]DailyBar) StageInput {
		return StageInput{FinResults: fr, Day: DayInput{TradingDays: days[:i+1], Daily: daily}}
	}
	writeSynth(t, root, MarketKR, days[0], StageFills, synthStage{in: in(0, nil, nil)})
	writeSynth(t, root, MarketKR, days[0], stageSignals, synthStage{in: in(0, []FinResult{
		fin("X", check(FinCheckDebtIndustry, FinStatusPass), check(FinCheckQuickRatio, FinStatusPass)),
		fin("Z", check(FinCheckDebtIndustry, FinStatusPass))}, nil)})
	writeSynth(t, root, MarketKR, days[1], StageFills, synthStage{in: in(1, nil, nil), trades: map[string][]Trade{AccountB: {
		tr("X", SideBuy, "10", "10000", "10"), tr("Y", SideBuy, "10", "10000", "10")}}})
	writeSynth(t, root, MarketKR, days[1], stageSignals, synthStage{in: in(1, []FinResult{
		fin("X", check(FinCheckDebtIndustry, FinStatusPass), check(FinCheckQuickRatio, FinStatusNotApplicable)),
		fin("Y", check(FinCheckDebtIndustry, FinStatusPass))}, nil)})
	writeSynth(t, root, MarketKR, days[2], StageFills, synthStage{in: in(2, nil, nil), trades: map[string][]Trade{AccountB: {
		tr("X", SideSell, "10", "9000", "0"), tr("X", SideBuy, "10", "10000", "10")}}})
	writeSynth(t, root, MarketKR, days[2], stageSignals, synthStage{in: in(2, []FinResult{fin("X", check(FinCheckDebtIndustry, "fail"))}, nil)})
	writeSynth(t, root, MarketKR, days[3], StageFills, synthStage{in: in(3, nil, nil),
		events: []Event{{Account: AccountB, Market: MarketKR, Symbol: "X", Kind: EventDividend, Detail: "500"}}})
	l := NewLedger()
	for i := range l.Accounts {
		if l.Accounts[i].ID == AccountB {
			l.Accounts[i].Positions = []Position{{Market: MarketKR, Symbol: "X", Qty: "10"}, {Market: MarketKR, Symbol: "Y", Qty: "10"}}
		}
	}
	writeSynth(t, root, MarketKR, days[3], stageSignals, synthStage{ledger: &l, in: in(3, nil, map[string][]DailyBar{
		"X": dailyFor(t, MarketKR, days[3:], []dspec{flatSpec("1300", "1")}),
		"Y": dailyFor(t, MarketKR, days[3:], []dspec{flatSpec("1100", "1")})})})
	return root, days
}

const r1hFilterHead = "## 재무 필터 항목별 기여(레인 B, 적용 불가 제외)"

// TestR1hFilterContributionPerTrade 는 같은 종목을 팔고 다시 산 픽스처에서 각 항목의 합이 그 매수의 매매만 담는지 값으로 고정함
// (앞 매매 손익이 뒤 매수 필터로 옮겨가지 않음 · 끝 평가는 열린 매매에만 · 필터 결과 없는 새 매수는 따로 한 줄).
func TestR1hFilterContributionPerTrade(t *testing.T) {
	root, days := r1hRebuyRoot(t)
	out, err := Report(root, days[3])
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"- 기여는 매매 단위(새 매수 → 보유 0 — 매수 · 매도 · 배당과 끝 평가를 그 매매에 귀속), 그 매수를 낸 신호 단계의 필터 결과에만 셈",
		"- debt_ratio_vs_industry: 통과 매매 2(종목 1) · B 기여 합 2,500 · 적용 불가로 뺀 매매 0(종목 없음) (매수는 체결 단계 — " + reportFillNoDisc + ")",
		"- quick_ratio: 통과 매매 1(종목 1) · B 기여 합 -1,000 · 적용 불가로 뺀 매매 1(종목 X) (매수는 체결 단계 — " + reportFillNoDisc + ")",
		"- 필터 결과 없는 새 매수(그 매수를 낸 신호 단계에 그 종목 재무 결과 없음 — 어느 항목에도 넣지 않음): 매매 1 · 종목 Y",
	}
	if got := r1hSection(t, out, r1hFilterHead); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("절\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// 보존: 매매 기여 합 + 매매 밖(rest) = 계좌 B 종목별 기여 합(배당 · 끝 평가 포함). 매매마다의 값도 고정.
	r := r1hLoad(t, root, days[3])
	pos, rest := r.laneBPositions()
	total := new(big.Rat).Set(rest)
	var got []string
	for _, p := range pos {
		total.Add(total, p.sum)
		f := "-"
		if p.fin != nil {
			f = p.fin.Checks[len(p.fin.Checks)-1].Status
		}
		got = append(got, p.symbol+" "+p.sum.RatString()+" "+f)
	}
	if g := strings.Join(got, "; "); g != "X -1000 pass; Y 1000 -; X 3500 not_applicable" {
		t.Errorf("매매 %q", g)
	}
	sum := new(big.Rat)
	for _, v := range r.contributions(MarketKR, AccountB) {
		sum.Add(sum, v)
	}
	if total.Cmp(sum) != 0 || rest.Sign() != 0 || sum.RatString() != "3500" {
		t.Errorf("보존: 매매 합 + rest %s(rest %s), 종목별 기여 합 %s — want 같음 · rest 0 · 3500", total.RatString(), rest.RatString(), sum.RatString())
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
}

// TestR1hFilterContributionNoFinZero 는 필터 결과 없는 새 매수가 0 이면 0 과 「없음」 을 적음을 고정함.
func TestR1hFilterContributionNoFinZero(t *testing.T) {
	root := t.TempDir()
	d0, d1 := "2027-01-04", "2027-01-05"
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{in: StageInput{FinResults: []FinResult{{Symbol: "X", Checks: []FinCheck{{Check: "debt", Status: FinStatusPass}}}}}})
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"- 기여는 매매 단위(새 매수 → 보유 0 — 매수 · 매도 · 배당과 끝 평가를 그 매매에 귀속), 그 매수를 낸 신호 단계의 필터 결과에만 셈",
		"- 필터 결과가 있는 레인 B 매매 없음",
		"- 필터 결과 없는 새 매수(그 매수를 낸 신호 단계에 그 종목 재무 결과 없음 — 어느 항목에도 넣지 않음): 매매 0 · 종목 없음",
	}
	if got := r1hSection(t, out, r1hFilterHead); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("절\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
