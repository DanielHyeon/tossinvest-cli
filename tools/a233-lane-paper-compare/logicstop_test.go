package main

// logicstop_test.go 는 논리 손절 v6(D10 82 — logicstop.go)의 갈래 시험임. 입력은 코드로 만든 합성 정기보고서 · 발행결정뿐.

import (
	"fmt"
	"math/big"
	"testing"
)

// lsQuarter 는 합성 분기 단독 영업이익 하나임(연도, 분기, 값 — 값 "" 은 그 분기 보고서 없음).
type lsQuarter struct {
	y, q int
	v    string
}

// lsReports 는 분기 단독 값들로 누적 정기보고서를 만듦(1분기 = 그 분기, 반기 = 1 + 2, 3분기 = 1 + 2 + 3, 사업 = 넷).
// 한 해 안에서 앞 분기 값이 없으면 그 뒤 누적은 만들 수 없어 그 보고서도 없음. 자본총계는 equity, 접수번호는 「연도 분기」 로 만든 14자리.
func lsReports(t *testing.T, equity string, qs ...lsQuarter) []ValReport {
	t.Helper()
	byYear := map[int]map[int]string{}
	for _, x := range qs {
		if byYear[x.y] == nil {
			byYear[x.y] = map[int]string{}
		}
		byYear[x.y][x.q] = x.v
	}
	var out []ValReport
	for y, m := range byYear {
		sum, ok := new(big.Rat), true
		for q := 1; q <= 4; q++ {
			v, has := m[q]
			if !has || v == "" {
				ok = false
				continue
			}
			if !ok {
				continue
			}
			sum.Add(sum, ratio(v))
			cum := sum.RatString()
			eq := equity
			r := ValReport{FiscalYear: y, Kind: valKindOf(q), Currency: "KRW", FilingID: fmt.Sprintf("%d%d00000000%d", y+1, 0, q), OperatingIncome: &cum}
			if equity != "" {
				r.TotalEquity = &eq
			}
			out = append(out, r)
		}
	}
	return out
}

// lsSeq 는 2025 Q1 부터 차례로 분기 값을 매김(마지막 = 최신).
func lsSeq(vals ...string) []lsQuarter {
	var out []lsQuarter
	y, q := 2025, 1
	for _, v := range vals {
		out = append(out, lsQuarter{y, q, v})
		if q++; q > 4 {
			y, q = y+1, 1
		}
	}
	return out
}

func lsCB(id, face string) DartCBDecision {
	d := DartCBDecision{FilingID: id}
	if face == "" {
		d.Unknown = dartCBFaceAbsent
		return d
	}
	d.FaceValue, _ = new(big.Int).SetString(face, 10)
	return d
}

// TestLogicStopDecideBranches 는 v6 정의의 갈래를 고정함(사람 결정 D10 82 · 코디네이터 최소 시험 목록):
// ① 최근 분기 음수 + 직전 4분기 합 양수 → 사유 / 직전 합 0 이하(계속 적자) → 없음 / 최근 분기 양수 → 없음(옛 보고서 없어도) /
// 직전 합 결측 → 판정 불가 / TTM < 0 이지만 최근 분기 흑자 → 없음(옛 정의와 갈리는 자리).
// ② 건별 30% 정확히 → 사유 · 29.999% → 없음 · 비율 미상 → 판정 불가 · 두 건 합쳐 30% 넘지만 건별 미만 → 없음.
func TestLogicStopDecideBranches(t *testing.T) {
	q7 := func(vals ...string) []ValReport { return lsReports(t, "1000", lsSeq(vals...)...) } // 2025 Q1 ~ 2026 Q3 (최신 2026 Q3)
	latestID := "20270000000003"                                                              // 2026 3분기 보고서의 합성 접수번호
	cases := []struct {
		name      string
		reports   []ValReport
		cbChecked bool
		cb        []DartCBDecision
		want      string // "<undecided>" 또는 사유("" 포함)
		filing    string
		ratio     string
	}{
		{"① turn: latest −5, prior four sum +4", q7("1", "1", "1", "1", "1", "1", "-5"), true, nil, LogicStopOperatingTurn, latestID, ""},
		{"① continuing loss: prior sum 0", q7("1", "0", "0", "0", "0", "0", "-5"), true, nil, "", "", ""},
		{"① continuing loss: prior sum negative", q7("1", "-1", "-1", "-1", "-1", "-1", "-5"), true, nil, "", "", ""},
		{"① latest zero is not a loss", q7("1", "1", "1", "1", "1", "1", "0"), true, nil, "", "", ""},
		{"① latest positive, old reports absent", lsReports(t, "1000", lsQuarter{2026, 1, "1"}, lsQuarter{2026, 2, "1"}, lsQuarter{2026, 3, "1"}), true, nil, "", "", ""},
		{"① latest negative, prior sum missing (2025 absent)", lsReports(t, "1000", lsQuarter{2026, 1, "1"}, lsQuarter{2026, 2, "1"}, lsQuarter{2026, 3, "-5"}), true, nil, "<undecided>", "", ""},
		{"① latest quarter unreadable (2026 H1 absent)", lsReports(t, "1000", lsQuarter{2026, 1, "1"}, lsQuarter{2026, 3, "-5"}), true, nil, "<undecided>", "", ""},
		{"① TTM negative but latest positive (old rule would fire)", q7("1", "1", "1", "-100", "-50", "-50", "10"), true, nil, "", "", ""},
		{"② 30% exactly", q7("1", "1", "1", "1", "1", "1", "1"), true, []DartCBDecision{lsCB("20260601000001", "300")}, LogicStopConvertibleBond, "20260601000001", "3/10"},
		{"② just below 30%", lsReports(t, "100000", lsSeq("1", "1", "1", "1", "1", "1", "1")...), true, []DartCBDecision{lsCB("20260601000001", "29999")}, "", "", ""},
		{"② face unknown", q7("1", "1", "1", "1", "1", "1", "1"), true, []DartCBDecision{lsCB("20260601000001", "")}, "<undecided>", "", ""},
		{"② two below 30% each, 40% summed", q7("1", "1", "1", "1", "1", "1", "1"), true, []DartCBDecision{lsCB("20260601000001", "200"), lsCB("20260701000001", "200")}, "", "", ""},
		{"② unknown plus one ≥ 30% → reason", q7("1", "1", "1", "1", "1", "1", "1"), true, []DartCBDecision{lsCB("20260601000001", ""), lsCB("20260701000001", "500")}, LogicStopConvertibleBond, "20260701000001", "1/2"},
		{"② largest ratio is the evidence", q7("1", "1", "1", "1", "1", "1", "1"), true, []DartCBDecision{lsCB("20260601000001", "400"), lsCB("20260701000001", "900")}, LogicStopConvertibleBond, "20260701000001", "9/10"},
		{"② equity missing", lsReports(t, "", lsSeq("1", "1", "1", "1", "1", "1", "1")...), true, []DartCBDecision{lsCB("20260601000001", "300")}, "<undecided>", "", ""},
		{"② equity zero", lsReports(t, "0", lsSeq("1", "1", "1", "1", "1", "1", "1")...), true, []DartCBDecision{lsCB("20260601000001", "300")}, "<undecided>", "", ""},
		{"② not checked", q7("1", "1", "1", "1", "1", "1", "1"), false, nil, "<undecided>", "", ""},
		{"① fires even when ② unchecked", q7("1", "1", "1", "1", "1", "1", "-5"), false, nil, LogicStopOperatingTurn, latestID, ""},
		{"① before ②", q7("1", "1", "1", "1", "1", "1", "-5"), true, []DartCBDecision{lsCB("20260601000001", "900")}, LogicStopOperatingTurn, latestID, ""},
		{"② fires over ① undecided", lsReports(t, "1000", lsQuarter{2026, 1, "1"}, lsQuarter{2026, 2, "1"}, lsQuarter{2026, 3, "-5"}), true, []DartCBDecision{lsCB("20260601000001", "300")}, LogicStopConvertibleBond, "20260601000001", "3/10"},
	}
	for _, c := range cases {
		res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: c.reports, CBChecked: c.cbChecked, CBDecisions: c.cb, Audit: lsAuditPass})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		got := "<undecided>"
		if res.Reason != nil {
			got = *res.Reason
		}
		if got != c.want || res.FilingID != c.filing || res.Ratio != c.ratio {
			t.Errorf("%s: %s, want %q %s %s", c.name, res, c.want, c.filing, c.ratio)
		}
		if len(res.CB) != len(c.cb) {
			t.Errorf("%s: cb records %+v, want one per decision", c.name, res.CB)
		}
	}
}

// TestLogicStopDecideEvidence 는 근거 없는 사유가 매도를 만들지 않음(D10 82 (바))과 형식 결함은 오류임을 고정함:
// ① 이 걸려도 최신 정기보고서 접수번호가 없으면 판정 불가, 비율 기록은 사유와 무관하게 건마다 남음, 중복 보고서는 오류.
func TestLogicStopDecideEvidence(t *testing.T) {
	reports := lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "-5")...)
	for i := range reports {
		if reports[i].FiscalYear == 2026 && reports[i].Kind == ValKindQ3 {
			reports[i].FilingID = ""
		}
	}
	res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: reports, CBChecked: true, Audit: lsAuditPass})
	if err != nil || res.Reason != nil {
		t.Errorf("turn without a filing id: %s %v, want undecided", res, err)
	}
	res, _ = LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "1")...), CBChecked: true, Audit: lsAuditPass,
		CBDecisions: []DartCBDecision{lsCB("20260601000001", "100"), lsCB("20260701000001", "")}})
	if len(res.CB) != 2 || res.CB[0].Ratio != "1/10" || res.CB[1].Unknown != dartCBFaceAbsent || res.CB[1].Ratio != "" {
		t.Errorf("cb records %+v", res.CB)
	}
	dup := append(lsReports(t, "1000", lsSeq("1")...), lsReports(t, "1000", lsSeq("1")...)...)
	if _, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2025, LatestQuarter: 1, Reports: dup, CBChecked: true, Audit: lsAuditPass}); err == nil {
		t.Errorf("duplicate report accepted")
	}
	if _, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2025, LatestQuarter: 5, CBChecked: true, Audit: lsAuditPass}); err == nil {
		t.Errorf("quarter 5 accepted")
	}
}

// TestLogicStopDecideEveryLatestQuarter 는 최신이 1 · 2 · 4분기여도 「직전 4분기」 가 한 분기 앞에서 끝남을 고정함(해 넘김 포함).
func TestLogicStopDecideEveryLatestQuarter(t *testing.T) {
	for _, c := range []struct {
		y, q int
		vals []string // 2025 Q1 부터
	}{
		{2026, 1, []string{"1", "1", "1", "1", "-5"}},
		{2026, 2, []string{"1", "1", "1", "1", "1", "-5"}},
		{2025, 4, []string{"1", "1", "1", "-5"}},
	} {
		reports := lsReports(t, "1000", lsSeq(c.vals...)...)
		if c.y == 2025 && c.q == 4 {
			reports = append(reports, lsReports(t, "1000", lsQuarter{2024, 1, "1"}, lsQuarter{2024, 2, "1"}, lsQuarter{2024, 3, "1"}, lsQuarter{2024, 4, "1"})...)
		}
		res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: c.y, LatestQuarter: c.q, Reports: reports, CBChecked: true, Audit: lsAuditPass})
		if err != nil || res.Reason == nil || *res.Reason != LogicStopOperatingTurn {
			t.Errorf("%d Q%d: %s %v, want operating_loss_turn", c.y, c.q, res, err)
		}
	}
}
