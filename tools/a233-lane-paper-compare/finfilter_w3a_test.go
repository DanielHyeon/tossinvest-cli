package main

// finfilter_w3a_test.go 는 W3a(tasks 3.16 (b))를 고정함: 부채비율 (a) 업종 평균의 「같은 중분류 표본 5개 미만」 → 그 검사만 적용 불가 통과 + 목록,
// 「비교 기업 조회 실패」 → 그 중분류만 보류(사람 결정 D10 65). 두 상태는 섞지 않음.

import (
	"reflect"
	"strings"
	"testing"
)

// TestFinPeersBelowMinNotApplicable 는 표본 4 · 5 · 6 경계와 「세지 않는 기업」 때문에 5개 미만이 된 경우를 고정함:
// 4 이하는 업종 평균 검사만 적용 불가(사유 industry_peers_below_5) · 종합 통과 · 목록에 그 검사 이름, 5 이상은 평소처럼 평균과 비교.
func TestFinPeersBelowMinNotApplicable(t *testing.T) {
	cases := []struct {
		name      string
		edit      func(in *FinInput)
		na        bool
		peerCount int
		avg       string
	}{
		{"peers 4", func(in *FinInput) { in.Peers = finPeers(4, "26110", "100", "100") }, true, 4, ""},
		{"peers 5", func(in *FinInput) { in.Peers = finPeers(5, "26110", "100", "100") }, false, 5, "1"},
		{"peers 6", func(in *FinInput) { in.Peers = finPeers(6, "26110", "100", "100") }, false, 6, "1"},
		{"peers 0", func(in *FinInput) { in.Peers = nil }, true, 0, ""},
		{"other industry peer not counted", func(in *FinInput) { in.Peers[0].IndustryCode = "27" }, true, 4, ""},
		{"peer without equity not counted", func(in *FinInput) { in.Peers[0].TotalEquity = nil }, true, 4, ""},
		{"peer with nonpositive equity not counted", func(in *FinInput) { in.Peers[0].TotalEquity = valS("0") }, true, 4, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := finBase()
			c.edit(&in)
			r, err := FinEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			got := finCheckOf(t, r, FinCheckDebtIndustry)
			if r.Status != FinStatusPass || r.PeerCount != c.peerCount || r.IndustryAverage != c.avg {
				t.Fatalf("status %q peers %d avg %q, want pass %d %q\nchecks %+v", r.Status, r.PeerCount, r.IndustryAverage, c.peerCount, c.avg, r.Checks)
			}
			if c.na {
				if got.Status != FinStatusNotApplicable || got.Reason != FinReasonPeersBelowMin || !reflect.DeepEqual(r.NotApplicable, []string{FinCheckDebtIndustry}) {
					t.Fatalf("industry check %+v not-applicable %v, want not_applicable %s [%s]", got, r.NotApplicable, FinReasonPeersBelowMin, FinCheckDebtIndustry)
				}
			} else if got.Status != FinStatusPass || r.NotApplicable != nil {
				t.Fatalf("industry check %+v not-applicable %v, want pass and none", got, r.NotApplicable)
			}
		})
	}
	// 적용 불가여도 절대 상한 (b) 는 그대로(D10 65 「절대 상한 (b)(제조 100 · 건설 600)는 그대로 적용」): 제조 100.01% 는 제외.
	in := finBase()
	in.Peers = in.Peers[:4]
	finFY(&in).TotalEquity, finFY(&in).TotalLiabilities = valS("10000"), valS("10001")
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != FinStatusExclude || !reflect.DeepEqual(r.Reasons, []string{FinReasonDebtAboveCap}) || finCheckOf(t, r, FinCheckDebtIndustry).Status != FinStatusNotApplicable {
		t.Fatalf("cap with peers 4: status %q reasons %v checks %+v, want exclude [%s] and (a) not applicable", r.Status, r.Reasons, r.Checks, FinReasonDebtAboveCap)
	}
	// 표본 4개 + 자기 자본총계 0(납입자본 0 이라 자본잠식 검사는 안 걸림): 비율이 무한대라 (a) 는 N/A 가 아니라 제외(Manager 결정, 보수 방향).
	// 도매(46)는 절대 상한이 없어 이 갈래가 없으면 종목 전체가 통과함 — 제조(26)는 (b) 가 같이 제외.
	for _, ind := range []struct {
		code    string
		reasons []string
	}{
		{"26110", []string{FinReasonEquityNonPositive, FinReasonEquityNonPositive}},
		{"46", []string{FinReasonEquityNonPositive}},
	} {
		in = finBase()
		in.IndustryCode = ind.code
		in.Peers = finPeers(4, ind.code, "100", "100")
		finFY(&in).TotalEquity, finFY(&in).PaidInCapital = valS("0"), valS("0")
		if r, err = FinEvaluate(in); err != nil {
			t.Fatal(err)
		}
		if got := finCheckOf(t, r, FinCheckDebtIndustry); got.Status != FinStatusExclude || got.Reason != FinReasonEquityNonPositive || r.Status != FinStatusExclude || !reflect.DeepEqual(r.Reasons, ind.reasons) || r.NotApplicable != nil {
			t.Fatalf("industry %s peers 4 equity 0: (a) %+v status %q reasons %v n/a %v, want (a) exclude %s, overall exclude %v", ind.code, got, r.Status, r.Reasons, r.NotApplicable, FinReasonEquityNonPositive, ind.reasons)
		}
	}
	// 적용 불가여도 빠진 항목 목록은 남김(당좌비율 N/A 와 같은 처리) — 종목 부채총계 결측이면 (b) 는 결측 보류.
	in = finBase()
	in.Peers = in.Peers[:4]
	finFY(&in).TotalLiabilities = nil
	if r, err = FinEvaluate(in); err != nil {
		t.Fatal(err)
	}
	if got := finCheckOf(t, r, FinCheckDebtIndustry); got.Status != FinStatusNotApplicable || !reflect.DeepEqual(got.Missing, []string{"2025/FY total_liabilities"}) || r.Status != FinStatusHold {
		t.Fatalf("missing debt with peers 4: (a) %+v status %q, want not_applicable with missing list and overall hold (b)", got, r.Status)
	}
}

// TestFinPeerQueryFailedHoldsOnlyThatDivision 는 비교 기업 조회 실패를 고정함(D10 65): 같은 중분류에 실패 기업이 하나라도 있으면
// 업종 평균 검사는 보류(사유 industry_peer_query_failed, Missing 에 실패 기업) — 남은 기업만으로 평균을 내지 않음.
// 실패와 5개 미만이 겹치면 실패(보류)가 이김: D10 65 원문 「「조회는 다 됐는데 5개 미만」(→ N/A 통과)과 「조회 실패」(→ 보류)는 다른 상태이며 섞지 않는다」 —
// N/A 의 전제가 「조회는 다 됐는데」 라서, 실패한 기업이 있으면 표본이 5개 이상이었을 수 있어 N/A 인지 알 수 없음.
// 다른 중분류의 실패는 이 종목에 닿지 않음. 업종 코드가 빈 실패 기업은 어느 중분류인지 몰라 보류(fail-closed — W3a 구현 결정, Manager 확인 대상).
func TestFinPeerQueryFailedHoldsOnlyThatDivision(t *testing.T) {
	failed := func(sym, code string) FinPeer { return FinPeer{Symbol: sym, IndustryCode: code, QueryFailed: true} }
	cases := []struct {
		name    string
		peers   []FinPeer
		status  string // 업종 평균 검사
		reason  string
		missing []string
		overall string
		avg     string
		counted int
		skipped int
	}{
		{"5 counted + 1 failed", append(finPeers(5, "26110", "100", "100"), failed("PF", "26")), FinStatusHold, FinReasonPeerQueryFailed, []string{"peer PF"}, FinStatusHold, "", 5, 0},
		{"4 counted + 1 failed", append(finPeers(4, "26110", "100", "100"), failed("PF", "26")), FinStatusHold, FinReasonPeerQueryFailed, []string{"peer PF"}, FinStatusHold, "", 4, 0},
		{"6 counted + 2 failed", append(finPeers(6, "26110", "100", "100"), failed("PF", "26999"), failed("PG", "26")), FinStatusHold, FinReasonPeerQueryFailed, []string{"peer PF", "peer PG"}, FinStatusHold, "", 6, 0},
		{"failed peer with unknown industry", append(finPeers(5, "26110", "100", "100"), failed("PF", "")), FinStatusHold, FinReasonPeerQueryFailed, []string{"peer PF"}, FinStatusHold, "", 5, 0},
		// 다른 중분류(27)의 실패는 이 종목(26)의 판정에 닿지 않음 — 5 → 평균 비교, 4 → 적용 불가.
		{"5 counted + failed in other division", append(finPeers(5, "26110", "100", "100"), failed("PF", "27")), FinStatusPass, "", nil, FinStatusPass, "1", 5, 0},
		{"4 counted + failed in other division", append(finPeers(4, "26110", "100", "100"), failed("PF", "27")), FinStatusNotApplicable, FinReasonPeersBelowMin, nil, FinStatusPass, "", 4, 0},
		// 실패 표지가 없는 값 결측 기업은 실패가 아니라 세지 않음(skipped) — 옛 동작 그대로.
		{"5 counted + value-missing peer", append(finPeers(5, "26110", "100", "100"), FinPeer{Symbol: "PX", IndustryCode: "26", TotalLiabilities: valS("1")}), FinStatusPass, "", nil, FinStatusPass, "1", 5, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := finBase()
			in.Peers = c.peers
			r, err := FinEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			got := finCheckOf(t, r, FinCheckDebtIndustry)
			if got.Status != c.status || got.Reason != c.reason || !reflect.DeepEqual(got.Missing, c.missing) || r.Status != c.overall ||
				r.IndustryAverage != c.avg || r.PeerCount != c.counted || r.PeerSkipped != c.skipped {
				t.Fatalf("(a) %+v overall %q avg %q peers %d/%d, want %s %s %v %s %q %d/%d",
					got, r.Status, r.IndustryAverage, r.PeerCount, r.PeerSkipped, c.status, c.reason, c.missing, c.overall, c.avg, c.counted, c.skipped)
			}
			// 절대 상한 (b) 는 비교 기업과 무관 — 실패가 있어도 평소처럼 판정(base 50% ≤ 제조 100%).
			if cp := finCheckOf(t, r, FinCheckDebtCap); cp.Status != FinStatusPass {
				t.Fatalf("(b) %+v, want pass", cp)
			}
		})
	}
	// 다른 중분류 종목(46, 표본 5)은 26 의 실패와 무관하게 평균 비교로 통과.
	in := finBase()
	in.IndustryCode = "46"
	in.Peers = append(finPeers(5, "46", "100", "100"), failed("PF", "26"))
	finFY(&in).TotalEquity, finFY(&in).TotalLiabilities = valS("10000"), valS("10000")
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if got := finCheckOf(t, r, FinCheckDebtIndustry); got.Status != FinStatusPass || r.Status != FinStatusPass || r.IndustryAverage != "1" {
		t.Fatalf("other division subject: (a) %+v status %q avg %q, want pass pass 1", got, r.Status, r.IndustryAverage)
	}
	// 실패와 확정 제외가 겹치면 제외(보류가 제외를 가리지 않음 — 종합 규칙 그대로): 제조 상한 초과.
	in = finBase()
	in.Peers = append(finPeers(5, "26110", "100", "100"), failed("PF", "26"))
	finFY(&in).TotalEquity, finFY(&in).TotalLiabilities = valS("10000"), valS("10001")
	if r, err = FinEvaluate(in); err != nil {
		t.Fatal(err)
	}
	if r.Status != FinStatusExclude || !reflect.DeepEqual(r.Reasons, []string{FinReasonDebtAboveCap}) {
		t.Fatalf("failed peer + cap breach: status %q reasons %v, want exclude [%s]", r.Status, r.Reasons, FinReasonDebtAboveCap)
	}
	// 실패 표지가 거짓이면 JSON 에 없음(FinPeer 바이트가 이 필드 전과 같음).
	if j := jsonOf(t, finPeers(1, "26", "1", "1")[0]); strings.Contains(j, "query_failed") {
		t.Fatalf("query_failed serialised when false: %s", j)
	}
}
