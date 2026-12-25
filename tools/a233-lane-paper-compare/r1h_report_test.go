package main

// r1h_report_test.go 는 외부 리뷰 셋째 묶음 지적 4 · 5 · 6(사람 회신 2026-12-17 2번)의 리포트 시험임: 재무 필터 기여를 매매(포지션) 단위로,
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
//	d2 체결: X 배당 500(그날 체결보다 먼저 적립 — 매매 1) · X 10주 900 매도(보유 0 → 매매 1 닫힘) 뒤 X 10주 1000 다시 매수(매매 2, d1 결과).
//	d2 신호: X 결과 = 부채비율 미통과(fail) — 뒤에 바뀐 결과는 어느 매매에도 안 묶임.
//	d3 체결: 없음.
//	d3 신호(마지막): B 보유 X 10 · Y 10, 종가 X 1300 · Y 1100 → 끝 평가 X 13000(매매 2) · Y 11000.
//
// 매매 1 = −10000 + 500 + 9000 = −500, 매매 2 = −10000 + 13000 = 3000, Y = −10000 + 11000 = 1000. 종목 단위(수리 전)라면 X 는 마지막 새 매수의 결과로 −500 + 3000 = 2500.
// 같은 단계 안에서 배당을 매매 뒤에 귀속하면 배당이 닫힌 매매 1 이 아니라 새 매매 2 로 감(매매 1 −1000 · 매매 2 3500) — 순서를 이 픽스처가 고정함.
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
		tr("X", SideSell, "10", "9000", "0"), tr("X", SideBuy, "10", "10000", "10")}},
		// 계좌 A 의 X 배당 7000 은 B 매매에 안 들어가야 함(계좌 비교를 지우는 변이 F17 을 잡는 값).
		events: []Event{{Account: AccountB, Market: MarketKR, Symbol: "X", Kind: EventDividend, Detail: "500"},
			{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventDividend, Detail: "7000"}}})
	writeSynth(t, root, MarketKR, days[2], stageSignals, synthStage{in: in(2, []FinResult{fin("X", check(FinCheckDebtIndustry, "fail"))}, nil)})
	writeSynth(t, root, MarketKR, days[3], StageFills, synthStage{in: in(3, nil, nil)})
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
		"- quick_ratio: 통과 매매 1(종목 1) · B 기여 합 -500 · 적용 불가로 뺀 매매 1(종목 X) (매수는 체결 단계 — " + reportFillNoDisc + ")",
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
			f = "빈 결과" // 결과 없는 매수에 빈 결과를 묶는 변이(F09b)가 panic 이 아니라 이 단언으로 잡히게
			if n := len(p.fin.Checks); n > 0 {
				f = p.fin.Checks[n-1].Status
			}
		}
		got = append(got, p.symbol+" "+p.sum.RatString()+" "+f)
	}
	if g := strings.Join(got, "; "); g != "X -500 pass; Y 1000 -; X 3000 not_applicable" {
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

// r1hSig 는 신호 단계 하나임(그 단계의 거래일 목록 · 종목 X 일봉 — days[i] 에 closes[i], 지어낸 값).
func r1hSig(t *testing.T, day string, td []string, xDays []string, xCloses []string) loaded {
	t.Helper()
	specs := make([]dspec, len(xCloses))
	for i, c := range xCloses {
		specs[i] = flatSpec(c, "1")
	}
	daily := map[string][]DailyBar{}
	if len(xDays) > 0 {
		daily["X"] = dailyFor(t, MarketKR, xDays, specs)
	}
	return loaded{ref: stageRef{day: day, stage: stageSignals}, acc: StageAccounts{Ledger: NewLedger()}, in: StageInput{Day: DayInput{TradingDays: td, Daily: daily}}}
}

// TestR1hForwardReturnEarlierStage 는 사후 수익률이 목표일 이후에 쓴 신호 단계를 최신부터 거슬러 목표 거래일 봉을 찾음을 고정함
// (외부 리뷰 셋째 지적 5, 사람 회신 2026-12-17 2번): 최신 단계에 그 봉이 없으면 더 이른 단계로 넘어가고, 찾은 단계가 최신이 아니면 그 단계 날짜를 적음.
// 「봉 없음」 은 범위(단계 날짜 ≥ 목표일)의 어느 단계에도 목표 거래일 봉이 없을 때만 — 목표일 전 단계는 보지 않음(묵은 종가를 수익으로 적지 않음).
// 목표 거래일(want)은 단계마다 그 단계의 거래일 목록으로 잼. 「봉 결함」 · 「미도달」 · 「진입가 0」 · 0.00% 는 서로 다른 글자.
func TestR1hForwardReturnEarlierStage(t *testing.T) {
	const target = "2027-02-01" // 월요일
	tdTo := func(last string) []string {
		all := []string{"2027-01-27", "2027-01-28", "2027-01-29", "2027-02-01", "2027-02-02", "2027-02-03"}
		var out []string
		for _, d := range all {
			if d <= last {
				out = append(out, d)
			}
		}
		return out
	}
	cut := r1hSig(t, "2027-02-03", tdTo("2027-02-03"), []string{"2027-01-28", "2027-01-29"}, []string{"105", "110"}) // 최신 단계 — X 봉이 목표일 전에 끊김
	full := r1hSig(t, "2027-02-02", tdTo("2027-02-02"), []string{"2027-01-29", "2027-02-01", "2027-02-02"}, []string{"110", "120", "125"})
	early := r1hSig(t, "2027-01-29", tdTo("2027-01-29"), []string{"2027-01-28", "2027-01-29"}, []string{"105", "110"}) // 목표일 전 단계
	cases := []struct {
		name  string
		sig   []loaded
		price string
		want  string
	}{
		{"최신 단계에서 찾음 — 표시 없음", []loaded{early, r1hSig(t, "2027-02-03", tdTo("2027-02-03"), []string{"2027-01-29", "2027-02-01"}, []string{"110", "120"})}, "100", "20.00%"},
		{"한 단계 앞에서 찾음 — 단계 표시", []loaded{early, full, cut}, "100", "20.00% (2027-02-02 단계)"},
		{"범위 안 어느 단계에도 없음 — 목표일 전 단계는 안 봄", []loaded{early, r1hSig(t, "2027-02-02", tdTo("2027-02-02"), []string{"2027-01-28", "2027-01-29"}, []string{"105", "110"}), cut}, "100", "봉 없음"},
		// 앞 단계의 거래일 목록에 02-01 이 없음(그 단계 기준 휴장) — 그 단계의 목표 거래일은 01-29 이고 그 봉이 있으므로 찾음(최신 단계 목록으로 재면 02-01 이라 못 찾음).
		{"단계마다 자기 거래일 목록", []loaded{early, r1hSig(t, "2027-02-02", []string{"2027-01-28", "2027-01-29", "2027-02-02"}, []string{"2027-01-29", "2027-02-02"}, []string{"110", "125"}), cut}, "100", "10.00% (2027-02-02 단계)"},
		{"최신 단계 봉 결함 — 앞 단계로 넘어가지 않음", []loaded{early, full, r1hSig(t, "2027-02-03", tdTo("2027-02-03"), []string{"2027-01-29", "2027-02-01"}, []string{"110", "0"})}, "100", "봉 결함"},
		{"진입가 0", []loaded{early, full, cut}, "0", "진입가 0"},
		{"수익 0", []loaded{early, full, cut}, "120", "0.00% (2027-02-02 단계)"},
		{"미도달", []loaded{early}, "100", "미도달"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := &reporter{st: map[Market][]loaded{MarketKR: c.sig}, asOf: "2027-02-03"}
			if got := r.forwardReturn(MarketKR, "X", c.price, target); got != c.want {
				t.Errorf("forwardReturn = %q, want %q", got, c.want)
			}
		})
	}
}

// TestR1hSignalReturnsNote 는 신호 단위 수익 표가 단계 표시를 칸에 달고 「표시 없는 값은 최신 신호 단계의 봉」 한 줄을 적음을 고정함.
func TestR1hSignalReturnsNote(t *testing.T) {
	fill := loaded{ref: stageRef{day: "2027-01-04", stage: StageFills}, acc: StageAccounts{Ledger: NewLedger(), Trades: map[string][]Trade{AccountA: {buyTrade(MarketKR, "X", "1", "1")}}}}
	td := []string{"2027-01-29", "2027-02-01", "2027-02-02", "2027-02-03"}
	r := &reporter{st: map[Market][]loaded{MarketKR: {fill,
		r1hSig(t, "2027-02-02", td[:3], []string{"2027-02-01", "2027-02-02"}, []string{"120", "125"}),
		r1hSig(t, "2027-02-03", td, []string{"2027-01-29"}, []string{"110"})}}, asOf: "2027-02-03"}
	var b strings.Builder
	r.signalReturns(&b)
	for _, w := range []string{
		"| A | KR | X | 2027-01-04 (" + reportFillNoDisc + ") | 100 | 20.00% (2027-02-02 단계) | 미도달 |\n",
		"\n- 표시 없는 값은 최신 신호 단계의 봉 · 「(날짜 단계)」 는 최신 단계에 그 봉이 없어 더 이른 신호 단계(목표일 이후에 쓴 것)에서 찾은 봉\n",
	} {
		if !strings.Contains(b.String(), w) {
			t.Errorf("표에 %q 없음\n%s", w, b.String())
		}
	}
}

// TestR1hUSGapNoRecord 는 US 갭 요약 줄이 기록 없음 / 판정 불가 0일 / 판정 불가 N일 세 가지로 갈림을 고정함(외부 리뷰 셋째 지적 6, 사람 회신 2026-12-17 2번):
// 갭을 잰 US 체결 단계(분봉 입력 Fills 가 있는 것)가 0 이면 글자 그대로 「US 기록 없음」(분포 · 판정 불가 일수를 적지 않음) —
// US 단계가 아예 없을 때와 Fills == nil 인 US 체결 단계만 있을 때(usGap 이 건너뜀 — 잰 날 0) 둘 다.
func TestR1hUSGapNoRecord(t *testing.T) {
	fillsStage := func(day string, f *MinuteFills) loaded {
		return loaded{ref: stageRef{day: day, stage: StageFills}, acc: StageAccounts{Ledger: NewLedger()}, in: StageInput{Fills: f}}
	}
	okFills := func(day string) *MinuteFills {
		f := fillsFor(MarketUS, day, newestFirst(minuteDay(t, MarketUS, day, "100", nil)), nil)
		return &f
	}
	noIndex := func(day string) *MinuteFills {
		cal := StandardSession(MarketUS, day)
		return &MinuteFills{Cal: &cal}
	}
	summary := func(t *testing.T, us []loaded) string {
		t.Helper()
		r := &reporter{st: map[Market][]loaded{MarketUS: us}, asOf: "2027-01-06"}
		var b strings.Builder
		r.usGap(&b)
		if r.err != nil {
			t.Fatal(r.err)
		}
		lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
		return lines[len(lines)-1]
	}
	none := summary(t, nil)
	nilOnly := summary(t, []loaded{fillsStage("2027-01-04", nil), fillsStage("2027-01-05", nil)})
	zero := summary(t, []loaded{fillsStage("2027-01-04", okFills("2027-01-04")), fillsStage("2027-01-05", nil)})
	two := summary(t, []loaded{fillsStage("2027-01-04", noIndex("2027-01-04")), fillsStage("2027-01-05", okFills("2027-01-05")), fillsStage("2027-01-06", noIndex("2027-01-06"))})
	// 잰 날이 전부 판정 불가(Fills 있는 날 하나 · 지수 분봉 없음, Fills 없는 날 하나)는 기록 없음이 아니라 판정 불가 1일 — 둘을 섞는 편집(K15)을 잡게.
	allUn := summary(t, []loaded{fillsStage("2027-01-04", noIndex("2027-01-04")), fillsStage("2027-01-05", nil)})
	if allUn != "- ONEQ 분포(최소 · 중앙 · 최대): α 값 없음 / β 값 없음 · 판정 불가 1일(잰 날 1일)" {
		t.Errorf("기록 있고 전부 판정 불가: 요약 %q", allUn)
	}
	if allUn == none || allUn == zero || allUn == two {
		t.Errorf("전부 판정 불가 %q 가 다른 셋(%q · %q · %q) 중 하나와 같음", allUn, none, zero, two)
	}
	for name, got := range map[string]string{"US 단계 없음": none, "Fills 없는 체결 단계만": nilOnly} {
		if got != "- US 기록 없음" {
			t.Errorf("%s: 요약 %q, want 「- US 기록 없음」", name, got)
		}
	}
	if !strings.HasPrefix(zero, "- ONEQ 분포(최소 · 중앙 · 최대): α ") || !strings.HasSuffix(zero, " · 판정 불가 0일(잰 날 1일)") || strings.Contains(zero, "값 없음") {
		t.Errorf("기록 있고 판정 불가 0: 요약 %q", zero)
	}
	if !strings.HasPrefix(two, "- ONEQ 분포(최소 · 중앙 · 최대): α ") || !strings.HasSuffix(two, " · 판정 불가 2일(잰 날 3일)") {
		t.Errorf("기록 있고 판정 불가 2: 요약 %q", two)
	}
	if none == zero || zero == two || none == two {
		t.Errorf("세 글자가 같음: %q · %q · %q", none, zero, two)
	}
}
