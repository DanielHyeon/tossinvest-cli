package main

// 리뷰 넷 C2(사람 결정 2026-12-21 「모르면 멈춘다」, design D10 144 (나)): companyfacts 해석이 버린 접수(fy · fp null · 짝 불일치 · 같은
// (회계연도, 종류) 중복 주장)가 채택한 최신 보고서보다 늦게(또는 같은 날) 접수됐으면, 채택분은 「가장 최근 공시」 가 아닐 수 있음 —
// 표지(latest_dropped)를 세우고 그것을 읽는 두 자리(레인 A 점수 · 논리 손절)가 결측 사유 latest_report_dropped 로 멈춤.
// 수리 전에는 버린 접수가 Notes 에만 남고 두 자리는 한 단계 낡은 보고서를 최신으로 써서 판정했음.

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"testing"
)

// r4LatestDropped 는 해석 결과의 latest_dropped 값임(JSON 으로 읽음 — 없으면 "").
func r4LatestDropped(t *testing.T, ef EdgarFacts) string {
	t.Helper()
	b, err := json.Marshal(ef)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		LatestDropped string `json:"latest_dropped"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m.LatestDropped
}

// TestReview4EdgarLatestDroppedFlag 는 표지가 서는 조건을 버림 사유마다 고정함: 판정일까지 접수 · 접수일이 채택한 최신 보고서 이상(같은 날 포함).
// 대조: 버린 것 없음 · 채택분보다 일찍 접수 · 판정일 뒤 접수 · 정정 보고서(10-K/A — 버린 접수로 세지 않는 기존 규칙) · 채택분 없음.
func TestReview4EdgarLatestDroppedFlag(t *testing.T) {
	const rev = "RevenueFromContractWithCustomerExcludingAssessedTax"
	const a1, a2, a3 = "0000000001-26-000001", "0000000001-26-000002", "0000000001-26-000003"
	fy25 := edgarFact("2025-01-01", "2025-12-31", 5, a1, 2025, "FY", "10-K", "2026-02-01") // 채택되는 최신 보고서(접수 2026-02-01)
	q := func(accn string, fy, fp any, form, filed string) map[string]any {
		return edgarFact("2026-01-01", "2026-03-31", 1, accn, fy, fp, form, filed)
	}
	for _, c := range []struct {
		name  string
		facts []map[string]any
		want  string
		kept  int
	}{
		{"control: nothing dropped", []map[string]any{fy25}, "", 1},
		{"fy null, filed later", []map[string]any{fy25, q(a2, nil, "Q1", "10-Q", "2026-05-01")}, a2, 1},
		{"fp null, filed later", []map[string]any{fy25, q(a2, 2026, nil, "10-Q", "2026-05-01")}, a2, 1},
		{"fp and form not a pair, filed later", []map[string]any{fy25, q(a2, 2026, "FY", "10-Q", "2026-05-01")}, a2, 1},
		{"duplicate claim, filed later", []map[string]any{fy25, q(a2, 2026, "Q1", "10-Q", "2026-05-01"), q(a3, 2026, "Q1", "10-Q", "2026-05-02")}, a3, 1},
		{"filed the same day as the adopted latest", []map[string]any{fy25, q(a2, nil, "Q1", "10-Q", "2026-02-01")}, a2, 1},
		{"filed before the adopted latest", []map[string]any{fy25, q(a2, nil, "Q1", "10-Q", "2026-01-31")}, "", 1},
		{"filed after the as-of day", []map[string]any{fy25, q(a2, nil, "Q1", "10-Q", "2026-12-08")}, "", 1},
		{"amended annual report is not a dropped filing", []map[string]any{fy25, edgarFact("2025-01-01", "2025-12-31", 6, a2, 2025, "FY", "10-K/A", "2026-06-01")}, "", 1},
		{"nothing adopted", []map[string]any{q(a2, nil, "Q1", "10-Q", "2026-05-01")}, "", 0},
	} {
		ef, err := parseEdgarFacts(edgarSynthFacts(t, rev, "USD", c.facts...), aaplCIK, "2026-12-07", testObservedAt)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := r4LatestDropped(t, ef); got != c.want || len(ef.Reports) != c.kept {
			t.Errorf("%s: latest_dropped %q reports %d, want %q and %d", c.name, got, len(ef.Reports), c.want, c.kept)
		}
	}
	// 실제 표본(AAPL 발췌)에서는 표지가 서지 않음 — 정상 회사를 막지 않음(표본 1개, 그 밖 회사는 미측정).
	ef, err := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), aaplCIK, "2026-12-07", testObservedAt)
	if err != nil || r4LatestDropped(t, ef) != "" {
		t.Errorf("AAPL sample: latest_dropped %q err %v, want none", r4LatestDropped(t, ef), err)
	}
}

// TestReview4DroppedLatestStopsUSLogicStop 은 논리 손절 자리를 고정함: 2026 1분기(영업손실 −5)를 두 접수가 주장해 둘 다 버려지면
// 채택분의 최신은 2025 연간(흑자)임 — 수리 전에는 그것으로 「사유 없음」 을 냈음(손실 전환을 못 봄). 이제 판정 불가(latest_report_dropped).
// 대조: 중복이 없으면 operating_loss_turn.
func TestReview4DroppedLatestStopsUSLogicStop(t *testing.T) {
	day := "2026-11-16"
	dup := l1Q126(9000001, "-5")
	dup.accn, dup.filed = "0009000001-26-000003", "2026-05-02"
	facts := map[int][]byte{
		9000001: l1FactsBody(t, 9000001, append(l1Y25(9000001), l1Q126(9000001, "-5"), dup)...),
		9000003: l1FactsBody(t, 9000003, append(l1Y25(9000003), l1Q126(9000003, "-5"))...),
	}
	specs := map[string][]dspec{"SYNA": laneAPullback(260), "SYNC": laneAPullback(260)}
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, day, specs, "SYNA", "SYNC")}
	ds := testDiscSession(t, MarketUS, t.TempDir(), 50, &discMem{resp: l1USDocs(t, facts)}, discTestAt)
	if err := assembleLaneALogic(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	if c := l1Rec(t, in, "SYNC"); c.LogicStop == nil || *c.LogicStop != LogicStopOperatingTurn {
		t.Fatalf("control SYNC %+v, want operating_loss_turn — fixture changed", c)
	}
	if a := l1Rec(t, in, "SYNA"); a.LogicStop != nil || !slices.Equal(a.Missing, []string{"latest_report_dropped"}) || candOf(t, in, "SYNA").LogicStop != nil {
		t.Errorf("SYNA %+v (candidate logic stop %s), want undecided with latest_report_dropped", a, l1StopText(candOf(t, in, "SYNA").LogicStop))
	}
}

// TestReview4DroppedLatestStopsUSScore 는 점수 자리를 고정함: AAPL 표본에 「fy · fp 없는 10-Q, 접수 2026-12-01」 사실 하나를 더하면
// (채택분의 최신 2026 연간 보고서 접수 2026-11-03 보다 늦음) 점수를 내지 않고 결측 latest_report_dropped. 대조: 더하지 않으면 점수가 섬.
func TestReview4DroppedLatestStopsUSScore(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), &doc); err != nil {
		t.Fatal(err)
	}
	units := doc["facts"].(map[string]any)["us-gaap"].(map[string]any)["OperatingIncomeLoss"].(map[string]any)["units"].(map[string]any)
	units["USD"] = append(units["USD"].([]any), edgarFact("2026-09-27", "2026-12-26", 1, "0000320193-26-000099", nil, nil, "10-Q", "2026-12-01"))
	dropped, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	run := func(facts []byte) LaneAScore {
		mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
			switch hp {
			case edgarWWWHost + "/files/company_tickers.json":
				return 200, discFixture(t, "edgar-01-tickers-excerpt.json")
			case edgarDataHost + "/submissions/CIK0000320193.json":
				return 200, discFixture(t, "edgar-02-submissions-aapl-excerpt.json")
			case edgarDataHost + "/api/xbrl/companyfacts/CIK0000320193.json":
				return 200, facts
			}
			return 404, nil
		}}
		in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, "2026-12-07", map[string][]dspec{"AAPL": laneAPullback(260)}, "AAPL")}
		if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketUS, t.TempDir(), 10, mem, discTestAt), &in); err != nil {
			t.Fatal(err)
		}
		return scoreOf(t, in, "AAPL")
	}
	if s := run(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json")); s.Score == nil || len(s.Missing) != 0 {
		t.Fatalf("control AAPL %+v, want a score with nothing missing — fixture changed", s)
	}
	if s := run(dropped); s.Score != nil || !slices.Equal(s.Missing, []string{"latest_report_dropped"}) {
		t.Errorf("AAPL with a later dropped filing %+v, want no score and latest_report_dropped", s)
	}
}
