package main

// assemble_us_test.go 는 W2b 의 US 레인 A 실적 구간(design D12 추가 「US 실적 구간과 미래 거래일」)과 Form 4 기록(「Form 4 는 기록만」)을 고정함.
// 실호출 0 — 요청은 discMem(메모리 가짜 전송)이 받음. 합성 8-K 목록 · 합성 미래 거래일은 이름 · 주석에 「합성」.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// usFutureSynth 는 2026-12-07(월) 뒤 평일 7개임 — **합성**(공식 달력 응답이 아님, 휴장 없음 가정은 시험 안에서만).
var usFutureSynth = []string{"2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16"}

// subs8K 는 Item 2.02 8-K 접수일 목록으로 만든 **합성** submissions 임.
func subs8K(dates ...string) EdgarSubmissions {
	var s EdgarSubmissions
	for _, d := range dates {
		s.Filings = append(s.Filings, EdgarFiling{Form: "8-K", Items: "2.02", FilingDate: d})
	}
	return s
}

// TestUSEarningsWindow 는 실적 구간 판정을 경계마다 고정함. D = 2026-12-07(월), D 까지 거래일은 평일, 셋째 앞 거래일 p3 = 12-03(목),
// b(매수일) = 12-08, 넷째 미래 거래일 = 12-11. 추정일 = 8-K 접수일 + 1년.
//   - 추정일 < p3 이면 구간 끝(추정일 뒤 셋째 거래일)이 D 이하 → 지난 구간. 지나지 않은 추정일이 없으면 「직전 연도 8-K 없음」 → true(보류).
//   - 추정일 = p3(12-03): 뒤 셋째 = 12-08 = b → 구간 안 true.
//   - 추정일 = 넷째 미래 거래일(12-11): 앞 셋째 = 12-08 = b → 구간 안 true. 넷째보다 뒤(12-14)면 구간 밖 false(design 「정확한 판정」).
//   - 미래 거래일이 모자라 구간을 못 정하면 nil(미확인). submissions 가 p3 − 1년 뒤부터만 덮으면 nil(확인 불가).
func TestUSEarningsWindow(t *testing.T) {
	days := daysEnding(t, "2026-12-07", 260)
	for _, c := range []struct {
		name    string
		sub     EdgarSubmissions
		future  []string
		want    *bool
		reason  string
		records int
	}{
		{"only passed estimate → prior-year missing", subs8K("2025-12-02"), usFutureSynth, bPtr(true), EarnReasonPriorYearMissing, 2},
		{"no 8-K at all → prior-year missing", subs8K(), usFutureSynth, bPtr(true), EarnReasonPriorYearMissing, 1},
		{"estimate = p3 → window", subs8K("2025-12-03"), usFutureSynth, bPtr(true), EarnNotHeldWindow, 1},
		{"estimate = 4th future day → window", subs8K("2025-12-11"), usFutureSynth, bPtr(true), EarnNotHeldWindow, 1},
		{"estimate after 4th future day → outside", subs8K("2025-12-14"), usFutureSynth, bPtr(false), usEarnOutside, 0},
		{"short future → unconfirmed", subs8K("2025-12-14"), usFutureSynth[:3], nil, usEarnFutureUnconfirmed, 0},
		{"no future → unconfirmed", subs8K("2025-12-14"), nil, nil, usEarnFutureUnconfirmed, 0},
		{"no future but nothing unpassed → hold", subs8K("2025-12-02"), nil, bPtr(true), EarnReasonPriorYearMissing, 2},
		{"filed after stage day ignored", subs8K("2026-12-08"), usFutureSynth, bPtr(true), EarnReasonPriorYearMissing, 1},
		{"coverage starts too late", EdgarSubmissions{Filings: subs8K("2025-12-14").Filings, CoveredFrom: "2025-12-04"}, usFutureSynth, nil, usEarnCoverage, 0},
		{"coverage just enough", EdgarSubmissions{Filings: subs8K("2025-12-14").Filings, CoveredFrom: "2025-12-03"}, usFutureSynth, bPtr(false), usEarnOutside, 0},
		// 합성: 12-10 추정은 미래 거래일 넷으로 구간 끝을 못 정함(미확인), 12-03 추정은 구간 안 — 구간 안이 미확인보다 앞섬.
		{"window beats unconfirmed", subs8K("2025-12-10", "2025-12-03", "2025-12-01"), usFutureSynth[:4], bPtr(true), EarnNotHeldWindow, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, recs, why := usEarnings("X", c.sub, "2026-12-07", days, c.future)
			if (got == nil) != (c.want == nil) || got != nil && *got != *c.want || why != c.reason || len(recs) != c.records {
				t.Errorf("window %v reason %q records %d (%+v), want %v %q %d", fmtBoolp(got), why, len(recs), recs, fmtBoolp(c.want), c.reason, c.records)
			}
		})
	}
}

func fmtBoolp(b *bool) string {
	if b == nil {
		return "nil"
	}
	if *b {
		return "true"
	}
	return "false"
}

// TestUSEarningsRecords 는 기록 둘(가장 최근에 지난 추정 · 지나지 않은 가장 이른 추정)과 실제 접수일 짝짓기를 고정함.
// 합성 8-K: 2025-10-30(추정 2026-10-30, 구간 10-27~11-04) · 2025-12-10(추정 12-10, 구간 12-07~12-15) · 2026-11-02(추정 2027-11-02 — 넷째 미래 거래일 뒤).
// 실제 접수 2026-11-02 는 그보다 앞선 8-K 의 추정일 중 가장 가까운 2026-10-30(3일)에 짝지어지고 구간 안이라 추정 오류 false.
func TestUSEarningsRecords(t *testing.T) {
	days := daysEnding(t, "2026-12-07", 260)
	got, recs, why := usEarnings("X", subs8K("2026-11-02", "2025-12-10", "2025-10-30"), "2026-12-07", days, usFutureSynth)
	if got == nil || !*got || why != EarnNotHeldWindow || len(recs) != 2 {
		t.Fatalf("window %s %q records %+v", fmtBoolp(got), why, recs)
	}
	p, u := recs[0], recs[1]
	if p.EstimatedDate != "2026-10-30" || p.WindowStart != "2026-10-27" || p.WindowEnd != "2026-11-04" || p.ActualDate != "2026-11-02" ||
		p.EstimateError == nil || *p.EstimateError || p.Quarter != "2026Q4" || p.Status != EarnStatusOK || p.Symbol != "X" {
		t.Errorf("passed record %+v", p)
	}
	if u.EstimatedDate != "2026-12-10" || u.WindowStart != "2026-12-07" || u.WindowEnd != "2026-12-15" || u.ActualDate != "" || u.EstimateError != nil {
		t.Errorf("unpassed record %+v", u)
	}
	// 보류 기록: 지나지 않은 추정이 없으면 hold 기록이 붙음(EarnEstimate 의 hold 모양 그대로).
	_, recs, _ = usEarnings("X", subs8K(), "2026-12-07", days, usFutureSynth)
	if len(recs) != 1 || recs[0].Status != EarnStatusHold || recs[0].Reason != EarnReasonPriorYearMissing {
		t.Errorf("hold record %+v", recs)
	}
}

// usAAPLDocs 는 AAPL 표본 응답표임: 티커 표 · submissions · companyfacts 실표본, Form 4 원문은 창 안 다섯 경로에 같은 표본을 **합성 재사용**.
// form4 에 경로 → 상태를 두면 그 Form 4 만 그 상태 · 빈 본문.
func usAAPLDocs(t *testing.T, form4 map[string]int) func(string, url.Values) (int, []byte) {
	t.Helper()
	return func(hp string, q url.Values) (int, []byte) {
		switch {
		case hp == edgarWWWHost+"/files/company_tickers.json":
			return 200, discFixture(t, "edgar-01-tickers-excerpt.json")
		case hp == edgarDataHost+"/submissions/CIK0000320193.json":
			return 200, discFixture(t, "edgar-02-submissions-aapl-excerpt.json")
		case hp == edgarDataHost+"/api/xbrl/companyfacts/CIK0000320193.json":
			return 200, discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json")
		case strings.HasPrefix(hp, edgarWWWHost+"/Archives/edgar/data/320193/"):
			if c, ok := form4[strings.TrimPrefix(hp, edgarWWWHost)]; ok {
				return c, nil
			}
			return 200, discFixture(t, "edgar-04-form4-aapl.xml")
		}
		return http.StatusNotFound, nil
	}
}

// usAAPLWorld 는 AAPL(가격 통과) · ZZZZ(가격 통과, 티커 표에 없음) · MSFT(가격 탈락 no_entry_setup) 신호 단계 입력임.
func usAAPLWorld(t *testing.T, day string) StageInput {
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	return StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, day, map[string][]dspec{"AAPL": laneAPullback(260), "ZZZZ": laneAPullback(260), "MSFT": noDip}, "AAPL", "ZZZZ", "MSFT")}
}

// usSession 은 미래 거래일 공급을 세는 US 세션임.
func usSession(t *testing.T, dir string, mem *discMem, future []string, ferr error) (*discSession, *int) {
	s := testDiscSession(t, MarketUS, dir, 50, mem, discTestAt)
	n := 0
	s.future = func(string) ([]string, error) { n++; return future, ferr }
	return s, &n
}

func form4Of(t *testing.T, in StageInput, sym string) Form4Result {
	t.Helper()
	for _, r := range in.Form4 {
		if r.Symbol == sym {
			return r
		}
	}
	t.Fatalf("no form 4 record for %s in %+v", sym, in.Form4)
	return Form4Result{}
}

// TestAssembleLaneAUSEarningsAndForm4 는 US 조립의 실적 구간 · Form 4 를 고정함(가격 통과 후보만 — D10 70 ③ · D10 71):
//   - AAPL(표본, D = 2026-12-07): 지나지 않은 추정일 2027-01-29 · 04-30 · 07-30 · 11-02 가 다 넷째 미래 거래일(12-11) 뒤 → 구간 밖 false.
//     기록은 지난 추정 2026-10-30(구간 10-27~11-04, 실제 11-02, 추정 오류 false) 하나 — 지나지 않은 추정은 거래일 목록이 닿지 않아 구간을 계산할 수 없음.
//   - Form 4: 창(11-08~12-07) 안 5건(11-18 · 11-19 · 11-25 · 11-30 · 12-03)을 읽고 보고자 1명 → 클러스터 아님(ok, false).
//   - ZZZZ(CIK 없음): 실적 구간 nil(cik_absent) · Form 4 확인 불가(cik_absent). MSFT(가격 탈락): 공시 · 실적 · Form 4 기록 없음.
//   - 미래 거래일 공급은 단계마다 한 번. 호출 = 티커 1 + submissions 1 + companyfacts 1 + Form 4 5 = 8.
//   - 다시 돌림(같은 날): 호출 0, 같은 기록. 다른 날(12-08): 날짜 이름 셋만 다시 받고 Form 4 는 접수번호 캐시라 0(만료 없음).
func TestAssembleLaneAUSEarningsAndForm4(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	in := usAAPLWorld(t, "2026-12-07")
	s, futureCalls := usSession(t, dir, mem, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
		t.Fatal(err)
	}
	if *futureCalls != 1 || mem.total() != 8 || mem.calls("/Archives/") != 5 {
		t.Errorf("future calls %d, total calls %d (form 4 %d), want 1, 8, 5: %v", *futureCalls, mem.total(), mem.calls("/Archives/"), mem.seen)
	}
	a := candOf(t, in, "AAPL")
	if a.USEarningsWindow == nil || *a.USEarningsWindow || scoreOf(t, in, "AAPL").USEarnings != usEarnOutside {
		t.Errorf("AAPL window %s reason %q, want false outside_window", fmtBoolp(a.USEarningsWindow), scoreOf(t, in, "AAPL").USEarnings)
	}
	if len(in.Earnings) != 1 {
		t.Fatalf("earnings records %+v, want one (AAPL passed estimate)", in.Earnings)
	}
	if e := in.Earnings[0]; e.Symbol != "AAPL" || e.EstimatedDate != "2026-10-30" || e.WindowStart != "2026-10-27" || e.WindowEnd != "2026-11-04" ||
		e.ActualDate != "2026-11-02" || e.EstimateError == nil || *e.EstimateError {
		t.Errorf("AAPL earnings record %+v", e)
	}
	if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusOK || f.Cluster == nil || *f.Cluster || f.WindowStart != "2026-11-08" || f.WindowEnd != "2026-12-07" {
		t.Errorf("AAPL form 4 %+v", f)
	}
	z := candOf(t, in, "ZZZZ")
	if z.USEarningsWindow != nil || scoreOf(t, in, "ZZZZ").USEarnings != "cik_absent" {
		t.Errorf("ZZZZ window %s reason %q, want nil cik_absent", fmtBoolp(z.USEarningsWindow), scoreOf(t, in, "ZZZZ").USEarnings)
	}
	if f := form4Of(t, in, "ZZZZ"); f.Status != Form4StatusUnavailable || f.Reason != "cik_absent" {
		t.Errorf("ZZZZ form 4 %+v", f)
	}
	if slices.ContainsFunc(in.Form4, func(r Form4Result) bool { return r.Symbol == "MSFT" }) || candOf(t, in, "MSFT").USEarningsWindow != nil {
		t.Error("price-screened MSFT got an earnings window or a Form 4 record")
	}
	var f4src []string
	for _, r := range in.Sources {
		if strings.HasPrefix(r.Endpoint, "edgar_form4_") {
			f4src = append(f4src, r.Endpoint)
		}
	}
	if len(f4src) != 5 || !slices.Contains(f4src, "edgar_form4_0001140361-26-046868") {
		t.Errorf("form 4 sources %v", f4src)
	}
	if strings.Contains(jsonOf(t, in), fakeEdgarContact) {
		t.Error("contact leaked into the stage input")
	}
	// 같은 날 다시: 호출 0, 같은 기록.
	again := usAAPLWorld(t, "2026-12-07")
	s2, _ := usSession(t, dir, mem, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s2, &again); err != nil {
		t.Fatal(err)
	}
	if mem.total() != 8 || jsonOf(t, again.Form4) != jsonOf(t, in.Form4) || jsonOf(t, again.Earnings) != jsonOf(t, in.Earnings) || jsonOf(t, again.Sources) != jsonOf(t, in.Sources) {
		t.Errorf("same-day rerun: calls %d (want 8) or records differ", mem.total())
	}
	// 다음 날: 날짜 이름 문서 셋만 다시, Form 4 원문은 만료 없음(접수번호 캐시).
	next := usAAPLWorld(t, "2026-12-08")
	s3, _ := usSession(t, dir, mem, []string{"2026-12-09", "2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17"}, nil)
	if err := (laneADisc{}).Assemble(ctx, s3, &next); err != nil {
		t.Fatal(err)
	}
	if mem.total() != 11 || mem.calls("/Archives/") != 5 {
		t.Errorf("next day: calls %d (form 4 %d), want 11 and 5 — Form 4 originals must not expire", mem.total(), mem.calls("/Archives/"))
	}
}

// TestAssembleLaneAUSForm4Failures 는 Form 4 실패의 가름을 고정함: 결정적(4xx)은 그 종목 Form 4 만 확인 불가(form4_<사유>)이고 단계 · 실적 구간은 그대로,
// 일시(5xx)도 W2c(design D12 추가 3)부터 그 종목 Form 4 만 확인 불가(form4_http_status)이고 단계는 씀 — Form 4 는 기록만이라 단계 존재를 좌우하지 않음.
// Form 4 는 판정에 들어가지 않으므로 후보 필드는 같음.
func TestAssembleLaneAUSForm4Failures(t *testing.T) {
	ctx := context.Background()
	p := "/Archives/edgar/data/320193/000114036126046868/form4.xml"
	in := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, map[string]int{p: 404})}, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
		t.Fatal(err)
	}
	if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != "form4_http_status" || f.Cluster != nil {
		t.Errorf("form 4 404: %+v", f)
	}
	if a := candOf(t, in, "AAPL"); a.USEarningsWindow == nil || *a.USEarningsWindow || a.Item2 == nil {
		t.Errorf("form 4 failure changed the candidate %+v", a)
	}
	in = usAAPLWorld(t, "2026-12-07")
	s, _ = usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, map[string]int{p: 503})}, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
		t.Errorf("form 4 5xx dropped the stage: %v", err)
	} else if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != "form4_http_status" {
		t.Errorf("form 4 5xx: %+v", f)
	}
}

// TestAssembleLaneAUSNoPassAndFutureFailure 는 가격 통과 후보가 없으면 공시 · 미래 거래일 호출 0 이고 두 기록이 빈 목록(기록됨 · 0건)임을,
// 미래 거래일 공급 오류는 단계 미기록(공식 API 오류와 같음)임을, KR 은 두 기록을 nil(기록 없음)로 둠을 고정함.
func TestAssembleLaneAUSNoPassAndFutureFailure(t *testing.T) {
	ctx := context.Background()
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, "2026-12-07", map[string][]dspec{"AAPL": noDip}, "AAPL")}
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	s, fc := usSession(t, t.TempDir(), mem, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
		t.Fatal(err)
	}
	if mem.total() != 0 || *fc != 0 || in.Earnings == nil || len(in.Earnings) != 0 || in.Form4 == nil || len(in.Form4) != 0 {
		t.Errorf("no pass: calls %d future %d earnings %#v form4 %#v", mem.total(), *fc, in.Earnings, in.Form4)
	}
	in = usAAPLWorld(t, "2026-12-07")
	s, _ = usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, nil)}, nil, errors.New("calendar transport"))
	if err := (laneADisc{}).Assemble(ctx, s, &in); err == nil {
		t.Error("future trading day failure did not stop the stage")
	}
	kr := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
	if err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: samsungDocs(t).resp}, discTestAt), &kr); err != nil {
		t.Fatal(err)
	}
	if kr.Earnings != nil || kr.Form4 != nil {
		t.Errorf("KR got US records: %#v %#v", kr.Earnings, kr.Form4)
	}
}

// TestAssembleLaneAUSTickersNotJSON 는 시장 전체 표(티커 표)가 네 시도 다 비 JSON 이면 단계를 쓰지 않음을 고정함(총괄 해석 — 시장 전체 표는 실패 종류와 무관하게 미기록).
func TestAssembleLaneAUSTickersNotJSON(t *testing.T) {
	base := usAAPLDocs(t, nil)
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		if hp == edgarWWWHost+"/files/company_tickers.json" {
			return 200, []byte(discHTMLSynth)
		}
		return base(hp, q)
	}}
	in := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, t.TempDir(), mem, usFutureSynth, nil)
	waits := recordWaits(s)
	err := (laneADisc{}).Assemble(context.Background(), s, &in)
	var de *discError
	if !errors.As(err, &de) || de.Reason != discReasonNotJSON || mem.total() != 4 || len(*waits) != 3 {
		t.Errorf("tickers non-JSON: err %v calls %d waits %v, want not_json error after 4 calls", err, mem.total(), *waits)
	}
}

// TestAssembleLaneAUSCompanyFactsAsOfViaSession 는 W2a 생존 변이 c18: companyfacts 판정일이 세션 경로에서도 단계 날짜임을 고정함.
// AAPL 표본의 2026 사업보고서(10-K) 접수일은 2026-11-03 — 11-03 단계(당일 포함)는 「2026 FY」, 11-02 단계는 「2026 Q3」.
func TestAssembleLaneAUSCompanyFactsAsOfViaSession(t *testing.T) {
	for day, want := range map[string]string{"2026-11-03": "2026 FY", "2026-11-02": "2026 Q3"} {
		in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, day, map[string][]dspec{"AAPL": laneAPullback(260)}, "AAPL")}
		s, _ := usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, nil)}, usFutureSynth, nil)
		if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
			t.Fatal(err)
		}
		if got := scoreOf(t, in, "AAPL").Latest; got != want {
			t.Errorf("stage %s: latest %q, want %q", day, got, want)
		}
	}
}

// TestSupplierFutureDays 는 미래 거래일 사슬을 고정함(design 「D 의 달력 응답에서 b 를 얻고, 그 날짜로 달력을 다시 물어 다음 거래일을 잇는다」):
// 7개까지, 달력 호출은 D 뒤 최대 +6. 사슬 중간 달력이 OK 가 아니면 거기서 멈추고 앞의 것만(미확인 — 오류 아님), 다음 영업일이 비었거나
// 앞으로 가지 않으면 멈춤. 달력 응답은 **합성** 평일 사슬.
func TestSupplierFutureDays(t *testing.T) {
	day := "2025-10-27"
	chain := []string{day, "2025-10-28", "2025-10-29", "2025-10-30", "2025-10-31", "2025-11-03", "2025-11-04", "2025-11-05", "2025-11-06"}
	setup := func(t *testing.T, edit func(cal map[string]string)) (*officialSupplier, *runWorld) {
		t.Helper()
		w := newRunWorld(t, nil)
		for i := 0; i+1 < len(chain); i++ {
			w.f.calendar["US|"+chain[i]] = usCalendarNextJSON(chain[i], chain[i+1])
		}
		if edit != nil {
			edit(w.f.calendar)
		}
		a, _ := officialTestAdapter(t, w.f, 100)
		s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketUS, w.state, day, verifiedMarket{})
		if err != nil {
			t.Fatal(err)
		}
		return s, w
	}
	calHits := func(w *runWorld) int {
		return w.hitCount(func(u *url.URL) bool { return strings.HasPrefix(u.Path, "/api/v1/market-calendar/US") })
	}
	s, w := setup(t, nil)
	before := calHits(w)
	got, err := s.futureDays(day)
	if err != nil || !slices.Equal(got, chain[1:8]) || calHits(w)-before != 6 {
		t.Errorf("chain %v err %v calendar calls +%d, want %v and +6", got, err, calHits(w)-before, chain[1:8])
	}
	for name, c := range map[string]struct {
		edit func(cal map[string]string)
		want []string
	}{
		"calendar missing mid-chain": {func(cal map[string]string) { delete(cal, "US|2025-10-30") }, chain[1:4]},
		"next business day empty": {func(cal map[string]string) {
			cal["US|2025-10-29"] = calendarJSON(MarketUS, "2025-10-29", "2025-10-28", "")
		}, chain[1:3]},
		"next business day backward": {func(cal map[string]string) { cal["US|2025-10-29"] = usCalendarNextJSON("2025-10-29", "2025-10-28") }, chain[1:3]},
		"today date mismatch":        {func(cal map[string]string) { cal["US|2025-10-29"] = usCalendarNextJSON("2025-10-30", "2025-10-31") }, chain[1:3]},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := setup(t, c.edit)
			if got, err := s.futureDays(day); err != nil || !slices.Equal(got, c.want) {
				t.Errorf("chain %v err %v, want %v", got, err, c.want)
			}
		})
	}
}
