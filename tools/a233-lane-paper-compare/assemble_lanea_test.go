package main

// assemble_lanea_test.go 는 레인 A 가격 선판정 · 판정 사유 순서(사람 결정 2026-12-07) · 공시 조립(KR · US)을 고정함.
// 실호출 0 — 공시는 discMem(메모리 가짜 전송) + 표본 픽스처 · 이름에 「합성」을 단 본문만 씀.

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// laneAPriceReasons 는 가격만으로 정해지는 레인 A 사유임(laneACheck 의 가격 묶음).
var laneAPriceReasons = []string{"daily_invalid", "daily_missing", "daily_bar_missing", "history_short", "no_entry_setup", "near_resistance"}

// daysEnding 은 end 로 끝나는 평일 n 개임(오름차순).
func daysEnding(t *testing.T, end string, n int) []string {
	t.Helper()
	d, err := time.Parse("2006-01-02", end)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for len(out) < n {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			out = append(out, d.Format("2006-01-02"))
		}
		d = d.AddDate(0, 0, -1)
	}
	slices.Reverse(out)
	return out
}

// laneADay 는 end 날짜 신호 단계 입력임: 종목마다 specs(끝이 end), 후보는 공시 필드 nil · 시가총액만 있음(공급자가 넘기는 모양).
func laneADay(t *testing.T, m Market, end string, specs map[string][]dspec, cands ...string) DayInput {
	t.Helper()
	n := 260
	days := daysEnding(t, end, n)
	in := DayInput{Market: m, Date: end, TradingDays: days, IndexDaily: dailyFor(t, m, days, risingIndex(n)), Daily: map[string][]DailyBar{}}
	for sym, s := range specs {
		in.Daily[sym] = dailyFor(t, m, days[n-len(s):], s)
	}
	for _, sym := range cands {
		in.CandidatesA = append(in.CandidatesA, CandidateA{Symbol: sym, MarketCap: sPtr("1000000000")})
	}
	return in
}

// priceVariety 는 가격 사유마다 하나 이상 걸리는 종목들임(TestLaneAPriceRules 와 같은 모양) + 통과 둘.
func priceVariety() map[string][]dspec {
	chase := laneAPullback(260)
	chase[259] = dspec{"1262", "1262", "1240", "1262", "1000"}
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	return map[string][]dspec{
		"PULL": laneAPullback(260), "REC": recoverySpecs("1500"), "REC1499": recoverySpecs("1499"),
		"CHASE": chase, "NODIP": noDip, "SHORT": laneAPullback(260)[11:],
	}
}

// varietyInput 은 priceVariety 에 D 봉 없음 · 해석 불가 · 일봉 없음 종목을 더한 입력임.
func varietyInput(t *testing.T, m Market, end string) DayInput {
	t.Helper()
	specs := priceVariety()
	in := laneADay(t, m, end, specs)
	days := daysEnding(t, end, 261)
	in.Daily["STALE"] = dailyFor(t, m, days[:260], laneAPullback(260)) // 마지막 봉이 D 전날
	bad := dailyFor(t, m, days[1:], laneAPullback(260))
	bad[0].Close = "not-a-number"
	in.Daily["BAD"] = bad
	for _, sym := range []string{"PULL", "REC", "REC1499", "CHASE", "NODIP", "SHORT", "STALE", "BAD", "GONE"} {
		in.CandidatesA = append(in.CandidatesA, CandidateA{Symbol: sym, MarketCap: sPtr("1000000000")})
	}
	return in
}

// TestLaneAPriceScreenEquivalence 는 선판정 탈락 ⟺ 공시 필드가 nil 인 그 후보를 laneACheck 가 가격 사유로 거절(같은 사유),
// 선판정 통과 ⟹ 공시 nil 이면 input_missing 임을 고정함(사람 결정 2026-12-07 셋째 줄). 가격 사유 종류마다 한 후보 이상 · 통과 쪽도 있음을 함께 봄.
func TestLaneAPriceScreenEquivalence(t *testing.T) {
	for _, m := range []Market{MarketKR, MarketUS} {
		in := varietyInput(t, m, "2026-11-16")
		c := ctxFor(t, in)
		seen := map[string]bool{}
		for _, cand := range in.CandidatesA {
			screen := laneAPriceScreen(c, cand.Symbol)
			full := laneACheck(c, CandidateA{Symbol: cand.Symbol}, &CandidateSignal{})
			switch {
			case screen != "" && (screen != full || !slices.Contains(laneAPriceReasons, full)):
				t.Errorf("%s %s: screened %q but laneACheck(nil disclosure) = %q", m, cand.Symbol, screen, full)
			case screen == "" && full != "input_missing":
				t.Errorf("%s %s: passed the screen but laneACheck(nil disclosure) = %q, want input_missing", m, cand.Symbol, full)
			}
			seen[full] = true
		}
		for _, r := range append(slices.Clone(laneAPriceReasons), "input_missing") {
			if !seen[r] {
				t.Errorf("%s: no candidate exercised %q — the equivalence would be vacuous there", m, r)
			}
		}
	}
}

// TestLaneAPriceReasonWinsWithoutChangingTrades 는 사람 조건 ①: 가격 조건과 공시 결측에 둘 다 걸리는 후보가 든 하루를 계좌까지 돌려,
// 그 후보가 있을 때와 없을 때 원장 · 체결 · 사건이 같고(그 후보 매수 0) 사유가 가격 사유임을 가격 사유 종류마다 고정함.
// 통과 후보(PULL, 공시 만점)가 함께 있어 주문이 실제로 생김 — 같음 비교가 빈 원장끼리가 아니게.
// W2b(W2a 이월): 일봉 결측 셋(daily_missing · daily_bar_missing · daily_invalid) 행과, 공시 결측 표지(response_format_error — D10 71 ⓒ)가 붙은 변형을 더함 —
// 표지가 있어도 가격 사유가 앞서고 원장 · 체결 · 사건이 같음.
func TestLaneAPriceReasonWinsWithoutChangingTrades(t *testing.T) {
	cases := []struct{ sym, reason, gap string }{}
	for _, c := range []struct{ sym, reason string }{{"SHORT", "history_short"}, {"NODIP", "no_entry_setup"}, {"CHASE", "near_resistance"},
		{"GONE", "daily_missing"}, {"STALE", "daily_bar_missing"}, {"BAD", "daily_invalid"}} {
		cases = append(cases, struct{ sym, reason, gap string }{c.sym, c.reason, ""}, struct{ sym, reason, gap string }{c.sym, c.reason, disclosureGapResponseFormat})
	}
	for _, c := range cases {
		base := varietyInput(t, MarketKR, "2026-11-16")
		base.CandidatesA = []CandidateA{candA("PULL")}
		with := base
		with.CandidatesA = []CandidateA{candA("PULL"), {Symbol: c.sym, MarketCap: sPtr("1000000000"), DisclosureGap: c.gap}} // 공시 필드 nil
		prev := NewLedger()
		prev.Progress[MarketKR] = MarketProgress{Date: base.Date, Stage: StageFills}
		l0, log0, err0 := SignalPhase(prev, base)
		l1, log1, err1 := SignalPhase(prev, with)
		if err0 != nil || err1 != nil {
			t.Fatalf("%s: SignalPhase %v / %v", c.sym, err0, err1)
		}
		if jsonOf(t, l0) != jsonOf(t, l1) || jsonOf(t, log0.Trades) != jsonOf(t, log1.Trades) || jsonOf(t, log0.Events) != jsonOf(t, log1.Events) {
			t.Errorf("%s: ledger · trades · events differ with the doubly-failing candidate present", c.sym)
		}
		orders := 0
		for _, a := range l1.Accounts {
			for _, o := range a.Orders {
				orders++
				if o.Symbol == c.sym {
					t.Errorf("%s: order placed for a candidate failing price and disclosure: %+v", c.sym, o)
				}
			}
		}
		if orders == 0 {
			t.Errorf("%s: no orders at all — the comparison is vacuous", c.sym)
		}
		if s := sigOf(t, log1.Signals, c.sym); s.Reason != c.reason || s.Pass {
			t.Errorf("%s: reason %q pass %v, want price reason %q", c.sym, s.Reason, s.Pass, c.reason)
		}
	}
}

// TestLaneAPricePassDisclosureMissingIsInputMissing 는 사람 조건 ②: 가격을 통과하고 공시가 없는 후보(점수 nil · Sector nil · MarketCap nil 각각)의
// 사유가 input_missing 임을 고정함 — 순서를 바꾼 뒤에도 진짜 결측이 사라진 것처럼 보이지 않게.
func TestLaneAPricePassDisclosureMissingIsInputMissing(t *testing.T) {
	in := laneADay(t, MarketKR, "2026-11-16", map[string][]dspec{"P": laneAPullback(260)})
	c := ctxFor(t, in)
	for name, mut := range map[string]func(*CandidateA){
		"item2 nil": func(a *CandidateA) { a.Item2 = nil }, "item3 nil": func(a *CandidateA) { a.Item3 = nil },
		"item4 nil": func(a *CandidateA) { a.Item4 = nil }, "item6 nil": func(a *CandidateA) { a.Item6 = nil },
		"sector nil": func(a *CandidateA) { a.Sector = nil }, "market cap nil": func(a *CandidateA) { a.MarketCap = nil },
		"all nil": func(a *CandidateA) { *a = CandidateA{Symbol: a.Symbol} },
	} {
		cand := candA("P")
		mut(&cand)
		if why := laneACheck(c, cand, &CandidateSignal{}); why != "input_missing" {
			t.Errorf("%s: reason %q, want input_missing", name, why)
		}
	}
	if why := laneACheck(c, candA("P"), &CandidateSignal{}); why != "" {
		t.Fatalf("control: full candidate reason %q, want pass", why)
	}
}

// TestScoreNeededReports 는 채점 읽기 함수가 요구하는 보고서 집합을 최신 분기마다 고정함(받을 것만 받음 — D12 추가).
func TestScoreNeededReports(t *testing.T) {
	want := map[int]string{
		4: "[{2026 FY} {2026 H1} {2026 Q1} {2026 Q3} {2025 FY} {2025 Q3}]",
		3: "[{2026 H1} {2026 Q1} {2026 Q3} {2025 FY} {2025 H1} {2025 Q3}]",
		2: "[{2026 H1} {2026 Q1} {2025 FY} {2025 H1} {2025 Q1} {2025 Q3}]",
		1: "[{2026 Q1} {2025 FY} {2025 H1} {2025 Q1} {2025 Q3}]",
	}
	for q, w := range want {
		if got := fmt.Sprint(scoreNeededReports(2026, q)); got != w {
			t.Errorf("q%d: %s, want %s", q, got, w)
		}
	}
}

// laneAKRWorld 는 삼성(005930, 가격 통과) · KB(105560, 가격 탈락 no_entry_setup) · 999999(가격 통과, corpCode 에 없음) 신호 단계 입력임.
func laneAKRWorld(t *testing.T, day string) DayInput {
	t.Helper()
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	return laneADay(t, MarketKR, day, map[string][]dspec{"005930": laneAPullback(260), "105560": noDip, "999999": laneAPullback(260)}, "005930", "105560", "999999")
}

func scoreOf(t *testing.T, in StageInput, sym string) LaneAScore {
	t.Helper()
	for _, r := range in.LaneAScores {
		if r.Symbol == sym {
			return r
		}
	}
	t.Fatalf("no lane A score for %s in %+v", sym, in.LaneAScores)
	return LaneAScore{}
}

func candOf(t *testing.T, in StageInput, sym string) CandidateA {
	t.Helper()
	for _, c := range in.Day.CandidatesA {
		if c.Symbol == sym {
			return c
		}
	}
	t.Fatalf("no candidate %s", sym)
	return CandidateA{}
}

// TestAssembleLaneAKR 는 KR 조립을 고정함: 가격 탈락(KB)은 공시 호출 0 · 기록 없음, 삼성은 최신 2026 3분기 · 필요한 보고서만 받아 네 항목 · 업종이 채워짐,
// corpCode 에 없는 종목은 그 종목만 결측, 받은 문서는 출처 기록에 실림. 같은 날 다시 조립하면(다음 실행) 호출 0.
func TestAssembleLaneAKR(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
	ds := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt)
	if err := (laneADisc{}).Assemble(ctx, ds, &in); err != nil {
		t.Fatal(err)
	}
	if n := mem.calls("corp_code=00688996"); n != 0 {
		t.Errorf("price-screened KB got %d disclosure calls, want 0 (D10 50)", n)
	}
	// corpCode 1 + 사업 2026(013) · 3분기 2026(최신) + 필요 보고서 5(2026 반기 · 1분기, 2025 사업 · 반기 · 3분기) + 기업개황 1 + 배당 2025 1.
	if mem.total() != 10 {
		t.Errorf("calls %d, want 10: %v", mem.total(), mem.seen)
	}
	s := scoreOf(t, in, "005930")
	if s.Latest != "2026 Q3" || len(s.Missing) != 0 || s.Score == nil || s.Score.SubtotalStatus != ScoreStatusScored || s.DPSBasis != DPSBasisReported {
		t.Fatalf("samsung score %+v", s)
	}
	c := candOf(t, in, "005930")
	if c.Sector == nil || *c.Sector != "26" || c.Item2 == nil || c.Item3 == nil || c.Item4 == nil || c.Item6 == nil || c.USEarningsWindow != nil {
		t.Fatalf("samsung candidate %+v", c)
	}
	// 점수 값(W2a 생존 변이 a13 — 상태만 보던 단언). 손 유도는 TestAssembleLaneAKRScoreValuesTrackObservedPrice 와 같고 관측가만 D 종가 1270:
	// 항목 2 = 0(합성 전년 분기 = 올해 분기), 항목 3 = 1(OPM ≈ 13.07%), 항목 4 = 2(부채비율 ≈ 28.9%), 항목 6 = 2(1668 ÷ 1270 = 834/635 ≈ 131% ≥ 2%), 소계 5.
	if *c.Item2 != 0 || *c.Item3 != 1 || *c.Item4 != 2 || *c.Item6 != 2 || s.Score.Subtotal == nil || *s.Score.Subtotal != 5 {
		t.Errorf("samsung points %d %d %d %d subtotal %v, want 0 1 2 2 and 5", *c.Item2, *c.Item3, *c.Item4, *c.Item6, s.Score.Subtotal)
	}
	if _, vals := scoreItems(t, s); vals[6]["dividend_yield"] != "834/635" {
		t.Errorf("samsung dividend yield %q, want 834/635", vals[6]["dividend_yield"])
	}
	if kb := candOf(t, in, "105560"); kb.Item2 != nil || kb.Sector != nil || slices.ContainsFunc(in.LaneAScores, func(r LaneAScore) bool { return r.Symbol == "105560" }) {
		t.Errorf("screened KB got disclosure fields or a score record: %+v", kb)
	}
	if g := scoreOf(t, in, "999999"); !slices.Equal(g.Missing, []string{"corp_code_absent"}) || candOf(t, in, "999999").Item2 != nil {
		t.Errorf("unknown stock %+v", g)
	}
	if len(in.Sources) != 10 || in.Sources[0].Endpoint != "opendart_corpcode_d2026-11-16" {
		t.Errorf("sources %+v", in.Sources)
	}
	// 다음 실행(같은 날, 새 세션 · 같은 캐시): 호출 0, 같은 기록.
	again := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
	if err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, dir, 100, mem, discTestAt), &again); err != nil {
		t.Fatal(err)
	}
	if mem.total() != 10 || jsonOf(t, again.LaneAScores) != jsonOf(t, in.LaneAScores) || jsonOf(t, again.Sources) != jsonOf(t, in.Sources) {
		t.Errorf("rerun from cache: calls %d (want 10), scores or sources differ", mem.total())
	}
}

// TestAssembleLaneAKRAsOfBoundary 는 정기보고서의 판정일 경계를 고정함(리뷰 C7 — 사람 결정 2026-12-21 「접수번호 날짜 < 판정일」, design D10 151):
// 3분기 접수번호 날짜(2026-11-16, 월) **당일은 아직 반기가 최신**이고 다음 날(11-17)부터 3분기가 최신. 직전 거래일(11-13, 금)도 반기.
// 접수번호 앞 8자리가 접수일보다 하루 이를 수 있어 당일 접수분을 다음 단계부터 씀(일찍 보지 않음). 하루 경계는 krFiledBy 로 직접 봄.
// (2026-12-21 전 기대값: 당일 포함 — 11-16 에 3분기.)
func TestAssembleLaneAKRAsOfBoundary(t *testing.T) {
	q3 := DiscReport{Report: ValReport{FilingID: samsungQ3RceptReal}}
	if krFiledBy(q3, "2026-11-16") || !krFiledBy(q3, "2026-11-17") {
		t.Errorf("krFiledBy boundary: same day %v (want false), next day %v (want true)", krFiledBy(q3, "2026-11-16"), krFiledBy(q3, "2026-11-17"))
	}
	for day, want := range map[string]string{"2026-11-16": "2026 H1", "2026-11-13": "2026 H1", "2026-11-17": "2026 Q3"} {
		docs := samsungDocs(t)
		docs.docs["fnltt 00126380 2026 11014"] = discFixture(t, "dart-04-fnltt-samsung-2026-11014.json") // 표본 그대로 — 실제 접수번호(2026-11-16)
		mem := &discMem{resp: docs.resp}
		in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, day)}
		if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 100, mem, discTestAt), &in); err != nil {
			t.Fatal(err)
		}
		if got := scoreOf(t, in, "005930"); got.Latest != want {
			t.Errorf("stage %s: latest %q, want %q", day, got.Latest, want)
		}
	}
}

// TestAssembleLaneADeterministicVsTransient 는 결정적 실패(모양 불일치 · 4xx)는 그 종목만 결측으로 두고 계속하고, 일시 실패(5xx · 상한)는
// 오류로 돌려 단계를 쓰지 않음을 고정함. 시장 전체 표(corpCode)의 결정적 실패도 단계를 쓰지 않음.
func TestAssembleLaneADeterministicVsTransient(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T, docs dartDocs, maxCalls int) (StageInput, error) {
		t.Helper()
		in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
		in.Day.Daily["105560"] = in.Day.Daily["005930"] // KB 도 가격 통과로
		err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, t.TempDir(), maxCalls, &discMem{resp: docs.resp}, discTestAt), &in)
		return in, err
	}
	t.Run("schema one symbol", func(t *testing.T) {
		docs := samsungDocs(t)
		docs.docs["fnltt 00688996 2026 11011"] = []byte(`{"status":"000","list":[{"rcept_no":"x"}]}`) // 합성 — 모양 불일치
		in, err := run(t, docs, 100)
		if err != nil {
			t.Fatal(err)
		}
		if kb := scoreOf(t, in, "105560"); !slices.Equal(kb.Missing, []string{"fnltt_schema"}) || kb.Score != nil {
			t.Errorf("KB %+v, want only fnltt_schema", kb)
		}
		if s := scoreOf(t, in, "005930"); len(s.Missing) != 0 {
			t.Errorf("samsung affected by KB failure: %+v", s)
		}
	})
	t.Run("4xx one document", func(t *testing.T) {
		docs := samsungDocs(t)
		docs.status["company 00126380"] = 404
		in, err := run(t, docs, 100)
		if err != nil {
			t.Fatal(err)
		}
		if s := scoreOf(t, in, "005930"); !slices.Equal(s.Missing, []string{"company_http_status"}) || candOf(t, in, "005930").Sector != nil || candOf(t, in, "005930").Item2 == nil {
			t.Errorf("samsung %+v", s)
		}
	})
	// W2c(사람 결정 D10 72): 한도(429 걸쇠 · 상한 · OpenDART 020)는 오류가 아니라 남은 종목 refresh_deferred — 단계는 씀(옛 행 「429 latch」 · 「call cap」 을 옮김).
	for name, mut := range map[string]func(d dartDocs) int{
		"429 latch": func(d dartDocs) int { d.status["alot 00126380 2025"] = 429; return 100 },
		"call cap":  func(d dartDocs) int { return 4 },
		"dart 020": func(d dartDocs) int {
			d.docs["fnltt 00126380 2026 11013"] = []byte(`{"status":"020","message":"합성"}`)
			return 100
		},
	} {
		t.Run(name, func(t *testing.T) {
			docs := samsungDocs(t)
			cap := mut(docs)
			in, err := run(t, docs, cap)
			if err != nil {
				t.Fatalf("limit dropped the stage: %v", err)
			}
			assertDeferred(t, in, "005930")
			assertDeferred(t, in, "105560")
		})
	}
	for name, mut := range map[string]func(d dartDocs) int{
		"5xx": func(d dartDocs) int { d.status["fnltt 00126380 2026 11013"] = 503; return 100 },
		"dart 800": func(d dartDocs) int {
			d.docs["fnltt 00126380 2026 11013"] = []byte(`{"status":"800","message":"합성"}`)
			return 100
		},
		"corpCode bad": func(d dartDocs) int { d.docs["corpcode"] = dartTestZip(t, "OTHER.xml", "x"); return 100 },
	} {
		t.Run(name, func(t *testing.T) {
			docs := samsungDocs(t)
			cap := mut(docs)
			in, err := run(t, docs, cap)
			if err == nil {
				t.Fatalf("no error; scores %+v", in.LaneAScores)
			}
			discAssertClean(t, name, err)
		})
	}
}

// TestAssembleLaneAUS 는 US 조립을 고정함: 티커 → CIK → submissions(SIC 앞 2자리) → companyfacts(판정일 = 단계 날짜) → 채점.
// CIK 없는 티커는 그 종목만 결측. W2b 의 실적 구간 · Form 4 는 assemble_us_test.go 가 따로 고정함.
func TestAssembleLaneAUS(t *testing.T) {
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	day := laneADay(t, MarketUS, "2026-12-07", map[string][]dspec{"AAPL": laneAPullback(260), "ZZZZ": laneAPullback(260)}, "AAPL", "ZZZZ")
	in := StageInput{Stage: stageSignals, Day: day}
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketUS, t.TempDir(), 10, mem, discTestAt), &in); err != nil {
		t.Fatal(err)
	}
	a := scoreOf(t, in, "AAPL")
	if a.Latest != "2026 FY" || a.Score == nil || a.DPSBasis != DPSBasisReported || len(a.Missing) != 0 {
		t.Fatalf("AAPL %+v", a)
	}
	c := candOf(t, in, "AAPL")
	// 항목 4: 부채비율 ≈ 261% → 0점(TestEdgarFactsFeedExistingScore 와 같은 표본), 항목 6: DPS 1.06 ÷ 관측가(D 종가 1270) 은 0 초과 2% 미만 → 1점.
	// 실적 구간(W2b): 미래 거래일이 없는 세션이라 지나지 않은 추정일(2027-01-29 …)의 구간을 못 정함 → nil(미확인).
	if c.Sector == nil || *c.Sector != "35" || c.Item2 == nil || c.Item3 == nil || c.Item4 == nil || *c.Item4 != 0 || c.Item6 == nil || *c.Item6 != 1 || c.USEarningsWindow != nil ||
		a.USEarnings != usEarnFutureUnconfirmed {
		t.Errorf("AAPL candidate %+v us_earnings %q", c, a.USEarnings)
	}
	// 값(W2a 생존 변이 a13 의 US 쪽): 배당수익률 = 1.06 ÷ 1270 = 106/127000 = 53/63500, 부채비율 = 292455/112093(≈ 261%).
	if _, vals := scoreItems(t, a); vals[6]["dividend_yield"] != "53/63500" || vals[4]["debt_ratio"] != "292455/112093" {
		t.Errorf("AAPL values item6 %v item4 %v", vals[6], vals[4])
	}
	// 호출: 티커 1 + submissions 1 + companyfacts 1 + Form 4 원문 5(W2b — 창 11-08~12-07 안 접수).
	if !slices.Equal(scoreOf(t, in, "ZZZZ").Missing, []string{"cik_absent"}) || mem.total() != 8 {
		t.Errorf("unknown ticker %+v calls %d", scoreOf(t, in, "ZZZZ"), mem.total())
	}
	if strings.Contains(jsonOf(t, in), fakeEdgarContact) {
		t.Error("contact leaked into the stage input")
	}
}

// TestReportLaneAScoreLine 은 리포트 줄을 고정함: 기간 합(종목 · 일) 평가 · 결측과 사유별 건수, 기록 없는 시장은 「기록 없음」(0 이 아님),
// 빈 목록(기록됨 · 가격 통과 0건)은 평가 0 · 결측 0, 어느 시장에도 기록이 없으면 줄 없음.
func TestReportLaneAScoreLine(t *testing.T) {
	st := func(day string, scores []LaneAScore) loaded {
		return loaded{ref: stageRef{day: day, stage: stageSignals}, in: StageInput{LaneAScores: scores}}
	}
	r := &reporter{st: map[Market][]loaded{
		MarketKR: {
			st("2026-11-16", []LaneAScore{{Symbol: "A", Missing: []string{}}, {Symbol: "B", Missing: []string{"corp_code_absent"}}}),
			st("2026-11-17", []LaneAScore{{Symbol: "B", Missing: []string{"corp_code_absent"}}, {Symbol: "C", Missing: []string{"item2_input_missing", "sector_absent"}}}),
			st("2026-11-18", nil),
		},
		MarketUS: {st("2026-11-16", nil)},
	}}
	var got []string
	line := func(f string, a ...any) { got = append(got, fmt.Sprintf(f, a...)) }
	r.laneAScoreLine(line)
	want := "레인 A 공시 채점(가격 통과 후보, 종목 · 일 건수): KR 평가 1 · 결측 3(corp_code_absent 2, item2_input_missing 1, sector_absent 1) · US " + reportNoRecord
	if len(got) != 1 || got[0] != want {
		t.Errorf("line %q, want %q", got, want)
	}
	r.st[MarketKR] = []loaded{st("2026-11-16", []LaneAScore{})}
	got = nil
	r.laneAScoreLine(line)
	if len(got) != 1 || !strings.Contains(got[0], "KR 평가 0 · 결측 0 · US") {
		t.Errorf("recorded-empty line %q", got)
	}
	r.st[MarketKR] = []loaded{st("2026-11-16", nil)}
	got = nil
	r.laneAScoreLine(line)
	if len(got) != 0 {
		t.Errorf("no record anywhere but line %q", got)
	}
}

// TestAssembleLaneAKRMissingReasons 는 KR 종목 하나의 결정적 결측 사유를 사유마다 고정함(리뷰 지적 — 사유별 시험 없음):
// 배당 공시 접수일이 단계 날짜 뒤 · 배당 공시 없음(013) · 기업개황 없음(013) · 업종 코드 빈 값 · 모양 밖 · 정기보고서 하나도 없음.
// 각 경우 그 항목만 결측이고(0 으로 채우지 않음) 다른 항목은 그대로 채워짐.
func TestAssembleLaneAKRMissingReasons(t *testing.T) {
	setInduty := func(code string) func(d dartDocs) {
		return func(d dartDocs) {
			d.docs["company 00126380"] = bytes.ReplaceAll(d.docs["company 00126380"], []byte(`"induty_code":"26410"`), []byte(`"induty_code":"`+code+`"`))
		}
	}
	for _, c := range []struct {
		name      string
		mut       func(d dartDocs)
		missing   []string
		item6Nil  bool
		sectorNil bool
		latest    string
	}{
		{"dps filed after stage", func(d dartDocs) {
			d.docs["alot 00126380 2025"] = bytes.ReplaceAll(d.docs["alot 00126380 2025"], []byte(`"rcept_no":"20260310002820"`), []byte(`"rcept_no":"20261117000001"`)) // 합성 — 접수번호만 바꿈
		}, []string{"dps_filed_after_stage", "item6_input_missing"}, true, false, "2026 Q3"},
		{"dps report absent", func(d dartDocs) { delete(d.docs, "alot 00126380 2025") }, []string{"dps_report_absent", "item6_input_missing"}, true, false, "2026 Q3"},
		{"company no data", func(d dartDocs) { delete(d.docs, "company 00126380") }, []string{"company_no_data"}, false, true, "2026 Q3"},
		{"sector absent", setInduty(""), []string{"sector_absent"}, false, true, "2026 Q3"},
		{"sector invalid", setInduty("x1"), []string{"sector_invalid"}, false, true, "2026 Q3"},
		{"no periodic report", func(d dartDocs) {
			for k := range d.docs {
				if strings.HasPrefix(k, "fnltt 00126380 ") {
					delete(d.docs, k)
				}
			}
		}, []string{"no_periodic_report"}, true, false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			docs := samsungDocs(t)
			c.mut(docs)
			in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
			if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: docs.resp}, discTestAt), &in); err != nil {
				t.Fatal(err)
			}
			s, cand := scoreOf(t, in, "005930"), candOf(t, in, "005930")
			if !slices.Equal(s.Missing, c.missing) || s.Latest != c.latest {
				t.Errorf("missing %v latest %q, want %v %q", s.Missing, s.Latest, c.missing, c.latest)
			}
			if (cand.Item6 == nil) != c.item6Nil || (cand.Sector == nil) != c.sectorNil {
				t.Errorf("item6 nil %v (want %v), sector nil %v (want %v)", cand.Item6 == nil, c.item6Nil, cand.Sector == nil, c.sectorNil)
			}
			if c.latest != "" && cand.Item2 == nil {
				t.Errorf("item2 lost although only %v is missing", c.missing)
			}
		})
	}
}

// TestAssembleLaneAUSDeterministicVsTransient 는 US 조립의 실패 가름을 고정함(리뷰 지적 — KR 만 시험): submissions 4xx 는 그 종목 업종만 결측이고
// 채점은 계속, companyfacts 5xx · 티커 표 5xx 는 오류(단계를 쓰지 않음 — 다시 받을 수 있던 입력을 한 번만 쓰는 단계에 굳히지 않음).
// 공시 상한은 W2c(D10 72)부터 오류가 아니라 refresh_deferred(단계는 씀).
func TestAssembleLaneAUSDeterministicVsTransient(t *testing.T) {
	run := func(t *testing.T, status map[string]int, maxCalls int) (StageInput, error) {
		t.Helper()
		mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
			if c, ok := status[hp]; ok {
				return c, nil
			}
			switch hp {
			case edgarWWWHost + "/files/company_tickers.json":
				return 200, discFixture(t, "edgar-01-tickers-excerpt.json")
			case edgarDataHost + "/submissions/CIK0000320193.json":
				return 200, discFixture(t, "edgar-02-submissions-aapl-excerpt.json")
			case edgarDataHost + "/api/xbrl/companyfacts/CIK0000320193.json":
				return 200, discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json")
			}
			return 404, nil
		}}
		in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, "2026-12-07", map[string][]dspec{"AAPL": laneAPullback(260)}, "AAPL")}
		err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketUS, t.TempDir(), maxCalls, mem, discTestAt), &in)
		return in, err
	}
	in, err := run(t, map[string]int{edgarDataHost + "/submissions/CIK0000320193.json": 404}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if a := scoreOf(t, in, "AAPL"); !slices.Equal(a.Missing, []string{"submissions_http_status"}) || a.Score == nil || candOf(t, in, "AAPL").Sector != nil || candOf(t, in, "AAPL").Item2 == nil {
		t.Errorf("submissions 404: %+v", a)
	}
	for name, c := range map[string]struct {
		status   map[string]int
		maxCalls int
	}{
		"submissions 5xx":  {map[string]int{edgarDataHost + "/submissions/CIK0000320193.json": 503}, 10},
		"companyfacts 5xx": {map[string]int{edgarDataHost + "/api/xbrl/companyfacts/CIK0000320193.json": 503}, 10},
		"tickers 5xx":      {map[string]int{edgarWWWHost + "/files/company_tickers.json": 503}, 10},
	} {
		t.Run(name, func(t *testing.T) {
			if in, err := run(t, c.status, c.maxCalls); err == nil {
				t.Fatalf("no error; scores %+v", in.LaneAScores)
			}
		})
	}
	// W2c(D10 72): 공시 상한은 오류가 아니라 그 종목 refresh_deferred(실적 까닭도 같은 사유) — 단계는 씀(옛 행 「call cap」 을 옮김).
	in, err = run(t, nil, 2)
	if err != nil {
		t.Fatalf("call cap dropped the stage: %v", err)
	}
	if a := scoreOf(t, in, "AAPL"); !slices.Equal(a.Missing, []string{disclosureGapDeferred}) || a.USEarnings != disclosureGapDeferred || candOf(t, in, "AAPL").DisclosureGap != disclosureGapDeferred {
		t.Errorf("call cap: %+v", a)
	}
	if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != disclosureGapDeferred {
		t.Errorf("call cap form 4 %+v, want refresh_deferred without a Form 4 fetch", f)
	}
}
