package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func finPeers(n int, code, liab, eq string) []FinPeer {
	out := make([]FinPeer, n)
	for i := range out {
		out[i] = FinPeer{Symbol: fmt.Sprintf("P%03d", i), IndustryCode: code, TotalLiabilities: valS(liab), TotalEquity: valS(eq)}
	}
	return out
}

// finBase 는 모든 검사를 통과하는 입력임. 최근 분기 2025Q4 → TTM = 사업보고서 연간 누적.
// ROE 1000/5000 = 20%, 부채비율 2500/5000 = 50%, 당좌 (2000−500)/1000 = 150%, 제조(26) 비교 기업 5개 평균 100%.
func finBase() FinInput {
	rs := valYearReports(2025,
		[4]string{"250", "500", "750", "1000"},
		[4]string{"300", "600", "900", "1200"},
		[4]string{"1000", "2000", "3000", "4000"})
	fy := &rs[3]
	fy.EquityOwners, fy.TotalEquity, fy.PaidInCapital = valS("5000"), valS("5000"), valS("1000")
	fy.TotalLiabilities, fy.CurrentAssets, fy.Inventories, fy.CurrentLiabilities = valS("2500"), valS("2000"), valS("500"), valS("1000")
	return FinInput{
		Symbol: "000001", AsOf: "2026-03-31", IndustryCode: "26410",
		LatestFiscalYear: 2025, LatestQuarter: 4, Reports: rs,
		Peers:                  finPeers(5, "26110", "100", "100"),
		ConvertibleBondChecked: true,
	}
}

func finFY(in *FinInput) *ValReport { return &in.Reports[3] }

func finCheckOf(t *testing.T, r FinResult, name string) FinCheck {
	t.Helper()
	for _, c := range r.Checks {
		if c.Check == name {
			return c
		}
	}
	t.Fatalf("no check %s in %+v", name, r.Checks)
	return FinCheck{}
}

func TestFinBasePasses(t *testing.T) {
	r, err := FinEvaluate(finBase())
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != FinStatusPass || len(r.Reasons) != 0 || len(r.Checks) != 8 || r.Section != "C" || r.PeerCount != 5 || r.IndustryAverage != "1" {
		t.Fatalf("base = %+v", r)
	}
	order := []string{FinCheckOperatingIncome, FinCheckNetIncome, FinCheckCapitalImpairment, FinCheckROE,
		FinCheckDebtIndustry, FinCheckDebtCap, FinCheckQuickRatio, FinCheckConvertibleBond}
	for i, c := range r.Checks {
		if c.Check != order[i] || c.Status != FinStatusPass {
			t.Fatalf("check %d = %+v", i, c)
		}
	}
	if got := finCheckOf(t, r, FinCheckROE).Value; got != "1/5" {
		t.Fatalf("ROE = %s, want 1/5", got)
	}
	if r.NotApplicable != nil {
		t.Fatalf("not applicable = %v, want none", r.NotApplicable)
	}
}

// TestFinBoundaryTable 은 검사마다 경계값 양쪽을 하나씩 밀어 결과 상태·사유를 고정함.
func TestFinBoundaryTable(t *testing.T) {
	type edit func(in *FinInput)
	cases := []struct {
		name    string
		edit    edit
		status  string
		reasons []string
	}{
		{"operating income -1", func(in *FinInput) { finFY(in).OperatingIncome = valS("-1") }, FinStatusExclude, []string{FinReasonOperatingLoss}},
		{"operating income 0", func(in *FinInput) { finFY(in).OperatingIncome = valS("0") }, FinStatusPass, nil},
		{"net income -1", func(in *FinInput) { finFY(in).NetIncomeOwners = valS("-1") }, FinStatusExclude, []string{FinReasonNetLoss, FinReasonROEBelow}},
		{"equity below paid-in", func(in *FinInput) { finFY(in).PaidInCapital = valS("5001") }, FinStatusExclude, []string{FinReasonCapitalImpaired}},
		{"equity equals paid-in", func(in *FinInput) { finFY(in).PaidInCapital = valS("5000") }, FinStatusPass, nil},

		// ROE 14.99 / 15 / 15.01 %
		{"roe 14.99", func(in *FinInput) { finFY(in).EquityOwners = valS("10000"); finFY(in).NetIncomeOwners = valS("1499") }, FinStatusExclude, []string{FinReasonROEBelow}},
		{"roe 15.00", func(in *FinInput) { finFY(in).EquityOwners = valS("10000"); finFY(in).NetIncomeOwners = valS("1500") }, FinStatusPass, nil},
		{"roe 15.01", func(in *FinInput) { finFY(in).EquityOwners = valS("10000"); finFY(in).NetIncomeOwners = valS("1501") }, FinStatusPass, nil},
		{"bps nonpositive", func(in *FinInput) { finFY(in).EquityOwners = valS("-1") }, FinStatusExclude, []string{FinReasonBPSNonPositive}},

		// 제조(C) 절대 상한 100 / 100.01 % — 업종 평균은 300% 라 (a) 는 통과.
		{"manufacturing 100", func(in *FinInput) {
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("10000"), valS("10000")
			in.Peers = finPeers(5, "26", "300", "100")
		}, FinStatusPass, nil},
		{"manufacturing 100.01", func(in *FinInput) {
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("10000"), valS("10001")
			in.Peers = finPeers(5, "26", "300", "100")
		}, FinStatusExclude, []string{FinReasonDebtAboveCap}},
		// 건설(F) 절대 상한 600 / 600.01 % — 업종 평균 700%.
		{"construction 600", func(in *FinInput) {
			in.IndustryCode = "41221"
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("10000"), valS("60000")
			in.Peers = finPeers(5, "41", "700", "100")
		}, FinStatusPass, nil},
		{"construction 600.01", func(in *FinInput) {
			in.IndustryCode = "41221"
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("10000"), valS("60001")
			in.Peers = finPeers(5, "41", "700", "100")
		}, FinStatusExclude, []string{FinReasonDebtAboveCap}},
		// 상한 없는 업종(G 도매, 46)은 (a) 만 — 평균 150% 와 같으면 통과, 넘으면 제외. 절대 상한 300% 이어도 무관.
		{"wholesale equals average", func(in *FinInput) {
			in.IndustryCode = "46"
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("10000"), valS("15000")
			in.Peers = finPeers(5, "46", "150", "100")
		}, FinStatusPass, nil},
		{"wholesale above average", func(in *FinInput) {
			in.IndustryCode = "46"
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("10000"), valS("15001")
			in.Peers = finPeers(5, "46", "150", "100")
		}, FinStatusExclude, []string{FinReasonDebtAboveIndustry}},
		// 제조인데 업종 평균(50%)만 넘음 — 절대 상한(100%)은 통과해도 「둘 다」라 제외.
		{"manufacturing above average under cap", func(in *FinInput) {
			finFY(in).TotalLiabilities = valS("2501")
			in.Peers = finPeers(5, "26", "50", "100")
		}, FinStatusExclude, []string{FinReasonDebtAboveIndustry}},

		// 당좌비율 66.99 / 67 %
		{"quick 66.99", func(in *FinInput) {
			finFY(in).CurrentAssets, finFY(in).Inventories, finFY(in).CurrentLiabilities = valS("7199"), valS("500"), valS("10000")
		}, FinStatusExclude, []string{FinReasonQuickBelow}},
		{"quick 67", func(in *FinInput) {
			finFY(in).CurrentAssets, finFY(in).Inventories, finFY(in).CurrentLiabilities = valS("7200"), valS("500"), valS("10000")
		}, FinStatusPass, nil},

		// 전환사채: 판정일 포함 12개월(1년 전 같은 날 포함).
		{"cb same day", func(in *FinInput) { in.ConvertibleBondFilings = []FinFiling{{"cb1", "2026-03-31"}} }, FinStatusExclude, []string{FinReasonConvertibleBond}},
		{"cb exactly 12 months", func(in *FinInput) { in.ConvertibleBondFilings = []FinFiling{{"cb1", "2025-03-31"}} }, FinStatusExclude, []string{FinReasonConvertibleBond}},
		{"cb 12 months + 1 day", func(in *FinInput) { in.ConvertibleBondFilings = []FinFiling{{"cb1", "2025-03-30"}} }, FinStatusPass, nil},

		// 결측은 보류. 다른 검사의 제외는 그대로 제외.
		{"cb unchecked", func(in *FinInput) { in.ConvertibleBondChecked = false }, FinStatusHold, nil},
		// 조회 표지가 없어도 받은 목록에 창 안 공시가 있으면 확정 제외임.
		{"cb unchecked with in-window filing", func(in *FinInput) {
			in.ConvertibleBondChecked = false
			in.ConvertibleBondFilings = []FinFiling{{"cb1", "2026-03-31"}}
		}, FinStatusExclude, []string{FinReasonConvertibleBond}},
		{"bps zero", func(in *FinInput) { finFY(in).EquityOwners = valS("0") }, FinStatusExclude, []string{FinReasonBPSNonPositive}},
		// 순이익 결측이어도 BPS ≤ 0 은 순이익과 무관하게 확정 제외(결측이 확정 제외를 가리지 않음).
		{"bps nonpositive with net income missing", func(in *FinInput) {
			finFY(in).EquityOwners = valS("-1")
			finFY(in).NetIncomeOwners = nil
		}, FinStatusExclude, []string{FinReasonBPSNonPositive}},
		// 자본총계 ≤ 0: 자본잠식 + 부채비율 두 검사 모두 「무한대」로 제외.
		{"total equity zero", func(in *FinInput) {
			finFY(in).TotalEquity, finFY(in).PaidInCapital = valS("0"), valS("0")
		}, FinStatusExclude, []string{FinReasonEquityNonPositive, FinReasonEquityNonPositive}},
		{"total equity negative", func(in *FinInput) { finFY(in).TotalEquity = valS("-100") },
			FinStatusExclude, []string{FinReasonCapitalImpaired, FinReasonEquityNonPositive, FinReasonEquityNonPositive}},
		// 부채총계가 결측이어도 자본총계 ≤ 0 이면 부채비율은 무한대로 확정 — 결측이 제외를 가리지 않음.
		{"total equity negative with liabilities missing", func(in *FinInput) {
			finFY(in).TotalEquity, finFY(in).TotalLiabilities = valS("-100"), nil
		}, FinStatusExclude, []string{FinReasonCapitalImpaired, FinReasonEquityNonPositive, FinReasonEquityNonPositive}},
		// 비-금융(제조)에서 유동부채 ≤ 0 은 보류(사람 결정 2026-12-07 — 이전의 「무한대라 통과」를 바꿈).
		{"current liabilities zero", func(in *FinInput) { finFY(in).CurrentLiabilities = valS("0") }, FinStatusHold, nil},
		{"current liabilities negative", func(in *FinInput) { finFY(in).CurrentLiabilities = valS("-1") }, FinStatusHold, nil},
		{"current assets missing", func(in *FinInput) { finFY(in).CurrentAssets = nil }, FinStatusHold, nil},
		{"missing plus exclusion", func(in *FinInput) {
			finFY(in).CurrentAssets = nil
			finFY(in).OperatingIncome = valS("-1")
		}, FinStatusExclude, []string{FinReasonOperatingLoss}},
		{"quarter report missing", func(in *FinInput) { in.Reports = valDrop(in.Reports, 2025, ValKindH1) }, FinStatusHold, nil},
		{"industry code missing", func(in *FinInput) { in.IndustryCode = "" }, FinStatusHold, nil},
		{"peers 4", func(in *FinInput) { in.Peers = in.Peers[:4] }, FinStatusHold, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := finBase()
			c.edit(&in)
			r, err := FinEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			if r.Status != c.status || !reflect.DeepEqual(r.Reasons, c.reasons) {
				t.Fatalf("status %q reasons %v, want %q %v\nchecks %+v", r.Status, r.Reasons, c.status, c.reasons, r.Checks)
			}
		})
	}
}

func TestFinHoldReasons(t *testing.T) {
	cases := []struct {
		name, check, reason string
		edit                func(in *FinInput)
	}{
		{"peers 4", FinCheckDebtIndustry, FinReasonPeersBelowMin, func(in *FinInput) { in.Peers = in.Peers[:4] }},
		{"other industry peer not counted", FinCheckDebtIndustry, FinReasonPeersBelowMin, func(in *FinInput) { in.Peers[0].IndustryCode = "27" }},
		{"peer without equity not counted", FinCheckDebtIndustry, FinReasonPeersBelowMin, func(in *FinInput) { in.Peers[0].TotalEquity = nil }},
		{"peer with nonpositive equity not counted", FinCheckDebtIndustry, FinReasonPeersBelowMin, func(in *FinInput) { in.Peers[0].TotalEquity = valS("0") }},
		{"industry code missing (a)", FinCheckDebtIndustry, FinReasonIndustryCodeAbsent, func(in *FinInput) { in.IndustryCode = "" }},
		{"industry code missing (b)", FinCheckDebtCap, FinReasonIndustryCodeAbsent, func(in *FinInput) { in.IndustryCode = "" }},
		{"cb unchecked", FinCheckConvertibleBond, FinReasonCBUnchecked, func(in *FinInput) { in.ConvertibleBondChecked = false }},
		{"quick input", FinCheckQuickRatio, FinReasonInputMissing, func(in *FinInput) { finFY(in).Inventories = nil }},
		{"ttm input", FinCheckNetIncome, FinReasonInputMissing, func(in *FinInput) { in.Reports = valDrop(in.Reports, 2025, ValKindQ1) }},
		{"roe input", FinCheckROE, FinReasonInputMissing, func(in *FinInput) { finFY(in).EquityOwners = nil }},
		{"capital input", FinCheckCapitalImpairment, FinReasonInputMissing, func(in *FinInput) { finFY(in).PaidInCapital = nil }},
		{"debt input", FinCheckDebtCap, FinReasonInputMissing, func(in *FinInput) { finFY(in).TotalLiabilities = nil }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := finBase()
			c.edit(&in)
			r, err := FinEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			got := finCheckOf(t, r, c.check)
			if r.Status != FinStatusHold || got.Status != FinStatusHold || got.Reason != c.reason {
				t.Fatalf("status %q check %+v, want hold %s", r.Status, got, c.reason)
			}
		})
	}
	// 건너뛴 비교 기업은 세어 남김(조용히 버리지 않음).
	in := finBase()
	in.Peers = append(in.Peers, FinPeer{Symbol: "PX", IndustryCode: "26", TotalLiabilities: valS("1")})
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.PeerCount != 5 || r.PeerSkipped != 1 {
		t.Fatalf("peers %d skipped %d, want 5 1", r.PeerCount, r.PeerSkipped)
	}
	if got := finCheckOf(t, r, FinCheckQuickRatio); got.Status != FinStatusPass || got.Value != "3/2" {
		t.Fatalf("quick check = %+v", got)
	}
}

// TestFinIndustryAverageIsMeanOfCountedPeers 는 업종 평균이 「센 기업」만의 산술 평균임을 고정함(건너뛴 기업은 분모에 없음).
// 비율 100·100·100·100·300% → 평균 140%. 부채비율 140% 는 통과, 140.01% 는 제외.
func TestFinIndustryAverageIsMeanOfCountedPeers(t *testing.T) {
	mk := func(liab string) FinInput {
		in := finBase()
		in.IndustryCode = "46" // 절대 상한 없는 업종이라 (a) 만 판정
		in.Peers = append(finPeers(4, "46", "100", "100"),
			FinPeer{Symbol: "P9", IndustryCode: "46", TotalLiabilities: valS("300"), TotalEquity: valS("100")},
			FinPeer{Symbol: "PX", IndustryCode: "46", TotalLiabilities: valS("1")})
		finFY(&in).TotalEquity, finFY(&in).TotalLiabilities = valS("10000"), valS(liab)
		return in
	}
	for liab, want := range map[string]string{"14000": FinStatusPass, "14001": FinStatusExclude} {
		r, err := FinEvaluate(mk(liab))
		if err != nil {
			t.Fatal(err)
		}
		if r.IndustryAverage != "7/5" || r.PeerCount != 5 || r.PeerSkipped != 1 || r.Status != want {
			t.Errorf("liab %s: avg %s peers %d/%d status %s, want 7/5 5/1 %s", liab, r.IndustryAverage, r.PeerCount, r.PeerSkipped, r.Status, want)
		}
	}
	// 종목 업종 코드가 비면 업종 평균을 내지 않음 — 빈 코드 비교 기업을 「업종 기업」으로 세지 않음.
	in := finBase()
	in.IndustryCode = ""
	in.Peers = finPeers(5, "", "100", "100")
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.PeerCount != 0 || r.IndustryAverage != "" {
		t.Fatalf("empty industry: peers %d avg %q, want 0 \"\"", r.PeerCount, r.IndustryAverage)
	}
}

func TestFinReasonsOnNonPositiveRows(t *testing.T) {
	in := finBase()
	finFY(&in).CurrentLiabilities = valS("0")
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if got := finCheckOf(t, r, FinCheckQuickRatio); got.Status != FinStatusHold || got.Reason != FinReasonCurrentLiabZero {
		t.Fatalf("quick check = %+v, want hold %s", got, FinReasonCurrentLiabZero)
	}
}

func TestFinRejectsBadInput(t *testing.T) {
	cases := map[string]func(in *FinInput){
		"self in peers":    func(in *FinInput) { in.Peers[0].Symbol = in.Symbol },
		"future cb filing": func(in *FinInput) { in.ConvertibleBondFilings = []FinFiling{{"cb1", "2026-04-01"}} },
		"bad cb date":      func(in *FinInput) { in.ConvertibleBondFilings = []FinFiling{{"cb1", "2026/03/01"}} },
		"bad as-of":        func(in *FinInput) { in.AsOf = "" },
		"bad value":        func(in *FinInput) { finFY(in).TotalLiabilities = valS("1/2") },
		"bad industry":     func(in *FinInput) { in.IndustryCode = "2A" },
	}
	for name, edit := range cases {
		in := finBase()
		edit(&in)
		if _, err := FinEvaluate(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestFinKSICSections 는 중분류 → 대분류(C·F) 범위 표의 양끝을 고정함.
func TestFinKSICSections(t *testing.T) {
	cases := map[string]string{
		"09": "", "10": "C", "10110": "C", "26": "C", "33": "C", "34": "C", "35": "",
		"40": "", "41": "F", "42": "F", "42xyz": "F", "43": "", "46": "",
		// K 금융 및 보험업 = 64~66. 63(J 정보서비스)·67·68(L 부동산)은 K 범위 밖임.
		"63": "", "64": "K", "64121": "K", "65": "K", "66": "K", "67": "", "68": "",
	}
	for code, want := range cases {
		if got := finSection(code); got != want {
			t.Errorf("finSection(%q) = %q, want %q", code, got, want)
		}
	}
}

// TestFinRejectsNegativeBalanceItems 는 음수일 수 없는 대차 항목의 음수를 오류로 거절하고
// 오류 문구에 필드 이름과 입력 값 문자열이 들어감을 고정함(사람 결정 2026-12-07). 0 은 오류가 아님.
func TestFinRejectsNegativeBalanceItems(t *testing.T) {
	fields := []struct {
		name string
		set  func(r *ValReport, v *string)
	}{
		{"total_liabilities", func(r *ValReport, v *string) { r.TotalLiabilities = v }},
		{"current_assets", func(r *ValReport, v *string) { r.CurrentAssets = v }},
		{"inventories", func(r *ValReport, v *string) { r.Inventories = v }},
		{"paid_in_capital", func(r *ValReport, v *string) { r.PaidInCapital = v }},
	}
	for _, f := range fields {
		t.Run(f.name, func(t *testing.T) {
			in := finBase()
			f.set(finFY(&in), valS("-1.5"))
			_, err := FinEvaluate(in)
			if err == nil {
				t.Fatalf("negative %s accepted", f.name)
			}
			if msg := err.Error(); !strings.Contains(msg, f.name) || !strings.Contains(msg, `"-1.5"`) {
				t.Fatalf("error %q does not name field %s and value \"-1.5\"", msg, f.name)
			}
			// 금융업(유동 구분 없음)이어도 음수는 오류임.
			in = finBase()
			in.IndustryCode, in.Peers = "64121", finPeers(5, "64", "100", "100")
			f.set(finFY(&in), valS("-1.5"))
			if _, err := FinEvaluate(in); err == nil {
				t.Fatalf("financial: negative %s accepted", f.name)
			}
			in = finBase()
			f.set(finFY(&in), valS("0"))
			if _, err := FinEvaluate(in); err != nil {
				t.Fatalf("zero %s rejected: %v", f.name, err)
			}
		})
	}
	// 비교 기업의 부채총계 음수도 오류 — 자본총계가 빠져 건너뛸 기업이어도 마찬가지.
	for name, eq := range map[string]*string{"with equity": valS("100"), "equity missing": nil} {
		in := finBase()
		in.Peers[2].TotalLiabilities, in.Peers[2].TotalEquity = valS("-7"), eq
		_, err := FinEvaluate(in)
		if err == nil {
			t.Fatalf("peer %s: negative liabilities accepted", name)
		}
		if msg := err.Error(); !strings.Contains(msg, "P002") || !strings.Contains(msg, "total_liabilities") || !strings.Contains(msg, `"-7"`) {
			t.Fatalf("peer %s: error %q does not name peer, field and value", name, msg)
		}
	}
	// 형식이 깨진 비교 기업 부채총계도 오류이고 문구에 그 기업 기호가 있어야 함(자본총계 결측이어도 — 읽기를 건너뛰기보다 앞에 둠).
	in := finBase()
	in.Peers[3].TotalLiabilities, in.Peers[3].TotalEquity = valS("1,000"), nil
	if _, err := FinEvaluate(in); err == nil || !strings.Contains(err.Error(), "P003") {
		t.Fatalf("malformed peer liabilities: err %v, want error naming P003", err)
	}
	// 비교 기업 부채총계 "0" 은 음수가 아니라 받아들여지고 평균에 0 으로 셈(오류 아님).
	in = finBase()
	in.Peers = finPeers(5, "26", "0", "100")
	if r, err := FinEvaluate(in); err != nil || r.PeerCount != 5 || r.IndustryAverage != "0" {
		t.Fatalf("zero peer liabilities: err %v peers %d avg %q, want nil 5 \"0\"", err, r.PeerCount, r.IndustryAverage)
	}
	// 다른 중분류 비교 기업은 이 종목의 비교 기업이 아니라 음수여도 읽지 않음(오류 아님, 세지도 않음).
	in = finBase()
	in.Peers = append(in.Peers, FinPeer{Symbol: "X001", IndustryCode: "41000", TotalLiabilities: valS("-7"), TotalEquity: valS("100")})
	if r, err := FinEvaluate(in); err != nil || r.Status != FinStatusPass || r.PeerCount != 5 {
		t.Fatalf("other-division negative peer: err %v status %s peers %d, want pass 5", err, r.Status, r.PeerCount)
	}
}

// TestFinQuickRatioByIndustry 는 유동부채 ≤ 0 · 결측의 당좌비율 처리를 업종(K 금융·보험 대 그 밖)별로 고정함.
// K 는 유동/비유동 구분이 없는 것이 정상이라 적용 불가 · 통과, 그 밖은 보류(사람 결정 2026-12-07,
// K 의 nil 처리는 Manager 해석 — 유동자산·재고자산이 하나라도 있으면 유동 구분이 있다는 증거라 결측 보류, 2026-12-07).
func TestFinQuickRatioByIndustry(t *testing.T) {
	financial := func(in *FinInput) { in.IndustryCode, in.Peers = "64121", finPeers(5, "64", "100", "100") }
	cases := []struct {
		name          string
		edit          func(in *FinInput)
		status        string // 종합
		quickStatus   string
		quickReason   string
		notApplicable []string
		missing       []string // nil 이 아니면 당좌 검사의 Missing 도 대조
	}{
		// 유동부채 값이 있고 ≤ 0 이면 유동자산이 있어도 적용 불가(사람 결정 그대로). base 는 유동자산 · 재고자산이 있음.
		{"K current liabilities zero", func(in *FinInput) { financial(in); finFY(in).CurrentLiabilities = valS("0") },
			FinStatusPass, FinStatusNotApplicable, FinReasonNoCurrentSplit, []string{FinCheckQuickRatio}, nil},
		{"K current liabilities negative", func(in *FinInput) { financial(in); finFY(in).CurrentLiabilities = valS("-1") },
			FinStatusPass, FinStatusNotApplicable, FinReasonNoCurrentSplit, []string{FinCheckQuickRatio}, nil},
		// 유동부채만 빠지고 유동자산 · 재고자산이 있으면 추출 누락 — 결측 보류.
		{"K current liabilities nil, current assets present", func(in *FinInput) { financial(in); finFY(in).CurrentLiabilities = nil },
			FinStatusHold, FinStatusHold, FinReasonInputMissing, nil, []string{"2025/FY current_liabilities"}},
		{"K current liabilities nil, only inventories present", func(in *FinInput) {
			financial(in)
			finFY(in).CurrentAssets, finFY(in).CurrentLiabilities = nil, nil
		}, FinStatusHold, FinStatusHold, FinReasonInputMissing, nil, []string{"2025/FY current_assets", "2025/FY current_liabilities"}},
		{"K current liabilities nil, only current assets present", func(in *FinInput) {
			financial(in)
			finFY(in).Inventories, finFY(in).CurrentLiabilities = nil, nil
		}, FinStatusHold, FinStatusHold, FinReasonInputMissing, nil, []string{"2025/FY current_liabilities", "2025/FY inventories"}},
		// 은행 재무제표처럼 유동자산 · 재고자산 · 유동부채가 다 없어도 적용 불가.
		{"K no current split at all", func(in *FinInput) {
			financial(in)
			finFY(in).CurrentAssets, finFY(in).Inventories, finFY(in).CurrentLiabilities = nil, nil, nil
		}, FinStatusPass, FinStatusNotApplicable, FinReasonNoCurrentSplit, []string{FinCheckQuickRatio}, nil},
		{"K insurance division 65", func(in *FinInput) {
			in.IndustryCode, in.Peers = "65110", finPeers(5, "65", "100", "100")
			finFY(in).CurrentLiabilities = valS("0")
		}, FinStatusPass, FinStatusNotApplicable, FinReasonNoCurrentSplit, []string{FinCheckQuickRatio}, nil},
		{"K holding division 66", func(in *FinInput) {
			in.IndustryCode, in.Peers = "66199", finPeers(5, "66", "100", "100")
			finFY(in).CurrentAssets, finFY(in).Inventories, finFY(in).CurrentLiabilities = nil, nil, nil
		}, FinStatusPass, FinStatusNotApplicable, FinReasonNoCurrentSplit, []string{FinCheckQuickRatio}, nil},
		// K 라도 유동부채가 양수면 평소처럼 계산함.
		{"K current liabilities positive", financial, FinStatusPass, FinStatusPass, "", nil, nil},
		// K 라도 유동부채가 양수인데 유동자산이 없으면 결측 보류(적용 불가가 아님).
		{"K current liabilities positive, current assets missing", func(in *FinInput) { financial(in); finFY(in).CurrentAssets = nil },
			FinStatusHold, FinStatusHold, FinReasonInputMissing, nil, nil},
		// K 인데 다른 검사가 제외면 종합은 제외 — 적용 불가가 제외를 가리지 않음.
		{"K with exclusion elsewhere", func(in *FinInput) {
			financial(in)
			finFY(in).CurrentLiabilities = valS("0")
			finFY(in).OperatingIncome = valS("-1")
		}, FinStatusExclude, FinStatusNotApplicable, FinReasonNoCurrentSplit, []string{FinCheckQuickRatio}, nil},
		// K 경계 밖(63 · 67) 은 비-K 규칙.
		{"division 63 current liabilities zero", func(in *FinInput) {
			in.IndustryCode, in.Peers = "63120", finPeers(5, "63", "100", "100")
			finFY(in).CurrentLiabilities = valS("0")
		}, FinStatusHold, FinStatusHold, FinReasonCurrentLiabZero, nil, nil},
		{"division 67 current liabilities zero", func(in *FinInput) {
			in.IndustryCode, in.Peers = "67000", finPeers(5, "67", "100", "100")
			finFY(in).CurrentLiabilities = valS("0")
		}, FinStatusHold, FinStatusHold, FinReasonCurrentLiabZero, nil, nil},
		{"non-K current liabilities zero", func(in *FinInput) { finFY(in).CurrentLiabilities = valS("0") },
			FinStatusHold, FinStatusHold, FinReasonCurrentLiabZero, nil, nil},
		{"non-K current liabilities negative", func(in *FinInput) { finFY(in).CurrentLiabilities = valS("-1") },
			FinStatusHold, FinStatusHold, FinReasonCurrentLiabZero, nil, nil},
		{"non-K current liabilities nil", func(in *FinInput) { finFY(in).CurrentLiabilities = nil },
			FinStatusHold, FinStatusHold, FinReasonInputMissing, nil, nil},
		// 업종 코드가 비면 K 로 보지 않음 → 보류.
		{"empty industry code current liabilities zero", func(in *FinInput) {
			in.IndustryCode = ""
			finFY(in).CurrentLiabilities = valS("0")
		}, FinStatusHold, FinStatusHold, FinReasonCurrentLiabZero, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := finBase()
			c.edit(&in)
			r, err := FinEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			q := finCheckOf(t, r, FinCheckQuickRatio)
			if r.Status != c.status || q.Status != c.quickStatus || q.Reason != c.quickReason || !reflect.DeepEqual(r.NotApplicable, c.notApplicable) {
				t.Fatalf("status %q quick %+v not-applicable %v, want %q %s/%s %v\nchecks %+v",
					r.Status, q, r.NotApplicable, c.status, c.quickStatus, c.quickReason, c.notApplicable, r.Checks)
			}
			if c.missing != nil && !reflect.DeepEqual(q.Missing, c.missing) {
				t.Fatalf("quick missing = %v, want %v", q.Missing, c.missing)
			}
		})
	}
	// 적용 불가로 통과해도 빠진 항목 목록은 기록에 남음(조용히 버리지 않음).
	in := finBase()
	financial(&in)
	finFY(&in).CurrentAssets, finFY(&in).Inventories, finFY(&in).CurrentLiabilities = nil, nil, nil
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2025/FY current_assets", "2025/FY current_liabilities", "2025/FY inventories"}
	if q := finCheckOf(t, r, FinCheckQuickRatio); !reflect.DeepEqual(q.Missing, want) {
		t.Fatalf("not-applicable quick missing = %v, want %v", q.Missing, want)
	}
}
