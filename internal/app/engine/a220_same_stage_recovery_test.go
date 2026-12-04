package engine_test

// a220 엔진 시험(design 「시험」 9 · 10 · 11 · 11b · 12): RATCHET 포지션이 같은 단계 안에서 다음 라인만 바뀌는 주기
// (1.0R 통과 · 엔진 밖 수동 매도 · 본전 끝자리)에 격리되지 않고 손절 판정이 이어지는지 저널까지 통째로 잼.
// 합성 값: KR 005930 · 진입 70000 · 초기 손절 68000(1R = 2000). 주문은 하네스의 가짜 제출기로만 감 — 실계좌 없음.

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// a220Step 은 한 관측 주기. sell · buy 는 그 주기 전에 엔진 밖 체결을 기록함(수동 매도 · 추가 매수).
type a220Step struct {
	price float64
	sell  float64
	buy   string
}

// a220Cycle 은 한 주기 뒤 시험이 보는 값 — 새로 나간 주문 · 격리 여부 · 저장 보호선 · 대기 발의.
type a220Cycle struct {
	placed      []string
	quarantined bool
	reason      string
	baseline    string
	pending     string
	err         error
}

type a220Result struct {
	h      *exitHarness
	p      journal.Position
	cycles []a220Cycle
}

func a220Run(t *testing.T, on bool, quantity string, steps []a220Step) a220Result {
	t.Helper()
	ctx := context.Background()
	h := a218Harness(t, on, nil)
	p := h.entry("005930", quantity, "70000", "68000", "70000")
	res := a220Result{h: h, p: p}
	for i, st := range steps {
		if st.sell > 0 {
			_, orderID := h.a094RecordSell(fmt.Sprintf("i-manual-%d", i), st.sell, st.price, journal.StateConfirmed)
			if _, err := h.journal.RecordFill(ctx, journal.FillObservation{OrderID: orderID, AccountRef: exitAccount, Symbol: "005930",
				Market: "kr", TradingDay: "2026-03-30", Side: "SELL", State: "CLOSED_FILLED", Terminal: true,
				Quantity: decimalText(st.sell), FilledQuantity: decimalText(st.sell), AveragePrice: decimalText(st.price),
				ObservedAt: h.clk.Now().Format(time.RFC3339)}); err != nil {
				t.Fatalf("manual sell fill: %v", err)
			}
		}
		if st.buy != "" {
			a220ScaleIn(t, h, i, st.buy, decimalText(st.price))
		}
		before := len(h.submit.places)
		c := a218Cycle(t, h, "005930", st.price)
		q, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
		if err != nil {
			t.Fatal(err)
		}
		s := h.state(p.ID)
		cycle := a220Cycle{quarantined: active, reason: q.Reason, baseline: s.Baseline, pending: s.PendingAction, err: c.Err}
		for _, pl := range h.submit.places[before:] {
			cycle.placed = append(cycle.placed, fmt.Sprintf("%s x%v", pl.Intent.Side, pl.Intent.Quantity))
		}
		res.cycles = append(res.cycles, cycle)
	}
	return res
}

// a220ScaleIn 은 엔진 밖 추가 매수(같은 instance 로 수량만 늘어남)를 결정 · 주문 · 체결로 기록함.
func a220ScaleIn(t *testing.T, h *exitHarness, i int, quantity, price string) {
	t.Helper()
	ctx := context.Background()
	limits, err := execgw.EncodeLimits(execgw.Limits{
		MaxQuantity: execgw.Bound(1000), MaxNotional: execgw.Bound(1e9),
		MaxTotalExposure: execgw.Bound(1e9), MaxDailyLossAmount: execgw.Bound(1e6),
		MaxDailyLossRatio: execgw.Bound(0.02), Currency: "KRW",
	})
	if err != nil {
		t.Fatal(err)
	}
	decisionID := fmt.Sprintf("d-a220-scale-%d", i)
	if _, err := h.journal.RecordDecision(ctx, journal.DecisionRequest{
		ID: decisionID, AccountRef: exitAccount, SafetyClass: journal.SafetyClassExposureRaising, Kind: journal.KindPlace,
		Preimage: journal.RiskIntent{AccountRef: exitAccount, Market: "kr", Symbol: "005930", Side: "BUY",
			Quantity: quantity, EntryPrice: price, StopPrice: "68000", TargetPrice: "999999", PolicyVersion: "test/v1"},
		LimitsJSON: limits, Nonce: "nonce-" + decisionID, IssuedAt: h.clk.Now(), ExpiresAt: h.clk.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("RecordDecision(scale-in): %v", err)
	}
	orderID := h.place(decisionID, journal.SafetyClassExposureRaising, "005930", "BUY", quantity, price)
	if _, err := h.journal.RecordFill(ctx, journal.FillObservation{OrderID: orderID, Symbol: "005930", Market: "kr",
		State: "CLOSED_FILLED", Terminal: true, Quantity: quantity, FilledQuantity: quantity, AveragePrice: price,
		ObservedAt: h.clk.Now().Format(time.RFC3339)}); err != nil {
		t.Fatalf("RecordFill(scale-in): %v", err)
	}
}

func (r a220Result) noQuarantine(t *testing.T, name string) {
	t.Helper()
	for i, c := range r.cycles {
		if c.quarantined || c.err != nil {
			t.Fatalf("%s cycle %d: quarantined=%v reason=%q err=%v — the position must keep being judged", name, i+1, c.quarantined, c.reason, c.err)
		}
	}
	if got := r.h.alerts.count(obs.EventExitSnapshotQuarantined); got != 0 {
		t.Fatalf("%s: quarantine alerts = %d, want 0", name, got)
	}
}

func (r a220Result) placedAt(t *testing.T, name string, cycle int, want ...string) {
	t.Helper()
	got := r.cycles[cycle-1].placed
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s cycle %d: placed %v, want %v", name, cycle, got, want)
	}
}

// 시험 9: N2 — BREAKEVEN · 부분 청산 0 에서 r .85 → .90 → 1.05 → 보호선(70351.4) 아래 · 초기 손절(68000) 위 69000 두 번.
// 3 주기 부분익절 4 주, 4 주기(첫 69000) 손절 10 주, 5 주기(같은 69000) 추가 제출 없음 — 1.0R 통과 뒤 보호선 무장을 초기 손절 위에서 잼. 토글 OFF · ON 같음.
// a221 갱신(이유 하나 — 취소 주기 손절): 4 주기에 익절 매도를 취소하고 가짜 제출자가 그 종결 스냅숏을 같이 기록하므로 치움 뒤 재판정이
// 같은 주기에 손절을 냄(이전 기대: 4 주기 빈 목록 · 5 주기 sell x10, 발의 확인은 5 주기 뒤). C6 대조도 같은 이유로 2 주기 손절.
func TestA220OneRCrossingKeepsJudging(t *testing.T) {
	steps := []a220Step{{price: 71700}, {price: 71800}, {price: 72100}, {price: 69000}, {price: 69000}}
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("N2 toggle=%v", on)
		r := a220Run(t, on, "10", steps)
		r.noQuarantine(t, name)
		r.placedAt(t, name, 3, "sell x4")
		r.placedAt(t, name, 4, "sell x10")
		r.placedAt(t, name, 5)
		if got := r.cycles[3].pending; got != "BASELINE_BREACH_EXIT" {
			t.Fatalf("%s: pending after the first 69000 = %q, want the stop exit", name, got)
		}
	}
	// 대조(C6): 저장 line 없이 첫 관측이 1.0R 위 — 손절은 보호선 아래 · 초기 손절 위 첫 69000 주기(2 주기)에 냄(a221 전에는 한 주기
	// 지연으로 3 주기). 수리가 이 시점을 늦추지 않음(토글 OFF · ON).
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("C6 toggle=%v", on)
		c6 := a220Run(t, on, "10", []a220Step{{price: 72100}, {price: 69000}, {price: 69000}})
		c6.noQuarantine(t, name)
		c6.placedAt(t, name, 1, "sell x4")
		c6.placedAt(t, name, 2, "sell x10")
		c6.placedAt(t, name, 3)
		if got := c6.cycles[1].pending; got != "BASELINE_BREACH_EXIT" {
			t.Fatalf("%s: pending after the first 69000 = %q, want the stop exit", name, got)
		}
	}
}

// 시험 11: N2b(BREAKEVEN 에서 수동 매도 2 주) · N2c(HALF_RISK 에서 수동 매도 3 주, 본전 끝자리 변화) — 격리 0 · 손절 무장,
// 토글 ON 판은 보호선이 OFF 이상. E3b(10 → 8, 본전 문자열 같음)는 대조 — 전후 결과 불변.
func TestA220ManualSellsInTheSameStageKeepJudging(t *testing.T) {
	n2b := []a220Step{{price: 71700}, {price: 71800}, {price: 71850, sell: 2}, {price: 69000}, {price: 67000}}
	n2c := []a220Step{{price: 71200}, {price: 71240, sell: 3}, {price: 67500}}
	for _, tc := range []struct {
		name      string
		steps     []a220Step
		stopCycle int
		stop      string
	}{
		{"N2b", n2b, 4, "sell x8"},
		{"N2c", n2c, 3, "sell x7"},
		{"E3b", []a220Step{{price: 71200}, {price: 71240, sell: 2}, {price: 67500}}, 3, "sell x8"},
	} {
		off := a220Run(t, false, "10", tc.steps)
		on := a220Run(t, true, "10", tc.steps)
		for _, r := range []struct {
			label string
			res   a220Result
		}{{tc.name + " OFF", off}, {tc.name + " ON", on}} {
			r.res.noQuarantine(t, r.label)
			r.res.placedAt(t, r.label, tc.stopCycle, tc.stop)
		}
		for i := range off.cycles {
			if cmp := compareDecimalText(t, on.cycles[i].baseline, off.cycles[i].baseline); cmp < 0 {
				t.Fatalf("%s cycle %d: ON baseline %s is below OFF %s", tc.name, i+1, on.cycles[i].baseline, off.cycles[i].baseline)
			}
		}
	}
}

func compareDecimalText(t *testing.T, a, b string) int {
	t.Helper()
	cmp, err := riskcalc.CompareDecimal(a, b)
	if err != nil {
		t.Fatalf("compare %q %q: %v", a, b, err)
	}
	return cmp
}

// 시험 11b: 남는 결함의 현재 동작 고정(비목표) — BREAKEVEN · r < 1.0 에서 추가 매수로 본전 끝자리가 오르는 수량 쌍(6 → 7)은
// 지금처럼 격리 + 경보(조용하지 않음). 이 결함을 뒤에 고치면 이 시험은 뒤집힘(issues).
func TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly(t *testing.T) {
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("E4 toggle=%v", on)
		r := a220Run(t, on, "6", []a220Step{{price: 71700}, {price: 71750, buy: "1"}, {price: 69000}, {price: 67000}})
		if r.cycles[0].quarantined {
			t.Fatalf("%s: quarantined before the scale-in", name)
		}
		if !r.cycles[1].quarantined || r.cycles[1].reason != journal.QuarantineReasonAmbiguousRecovery {
			t.Fatalf("%s: cycle 2 quarantined=%v reason=%q, want the ambiguous_recovery quarantine", name, r.cycles[1].quarantined, r.cycles[1].reason)
		}
		if got := r.h.alerts.count(obs.EventExitSnapshotQuarantined); got == 0 {
			t.Fatalf("%s: the quarantine was silent", name)
		}
		for i := 2; i < len(r.cycles); i++ {
			r.placedAt(t, name, i+1)
		}
	}
}

// a220Stored 는 저널의 StoredExitSnapshot JSON 모양(위조 픽스처가 digest 를 다시 봉하려고 씀).
type a220Stored struct {
	Line              exitpolicy.ExitLineSnapshot         `json:"line"`
	RecoveryPolicy    exitpolicy.RecoveryPolicyDefinition `json:"recovery_policy"`
	ObservationSource string                              `json:"observation_source"`
	ObservedAt        string                              `json:"observed_at"`
	OutputDigest      string                              `json:"output_digest"`
}

// 시험 10(엔진 판): 저장 line 의 다음 목표만 앞당긴 위조(digest 재봉인 · 평탄화 열 맞춤)는 derivation 검증에서
// stored_snapshot_corrupt 격리 + 경보로 시끄럽게 거부됨 — saved_monotone 0 · 발의 0. 손절 무장은 기대하지 않음(위조가 있으면 정지가 기존 동작).
// derivation 을 끄면(M9) 위조 line 이 매 주기 저장 후보로 조용히 선택되어 손절이 사라지므로 이 시험이 잡아야 함.
func TestA220ForgedAheadSavedLineIsRefusedLoudly(t *testing.T) {
	ctx := context.Background()
	h := a218Harness(t, false, nil)
	p := h.entry("005930", "10", "70000", "68000", "70000")
	a218Cycle(t, h, "005930", 71700)
	a218Cycle(t, h, "005930", 71800)
	db := openRaw(t, h)
	var raw string
	if err := db.QueryRowContext(ctx, `SELECT effective_snapshot_json FROM exit_states WHERE position_id=?`, p.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var stored a220Stored
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Line.RatchetLevel != exitpolicy.LevelBreakeven {
		t.Fatalf("fixture: saved level %s, want BREAKEVEN", stored.Line.RatchetLevel)
	}
	stored.Line.NextTarget = "99999"
	sealed, err := json.Marshal(struct {
		Line   exitpolicy.ExitLineSnapshot         `json:"line"`
		Policy exitpolicy.RecoveryPolicyDefinition `json:"policy"`
	}{stored.Line, stored.RecoveryPolicy})
	if err != nil {
		t.Fatal(err)
	}
	stored.OutputDigest = fmt.Sprintf("sha256:%x", sha256.Sum256(sealed))
	forged, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE exit_states SET effective_snapshot_json=?, next_target=? WHERE position_id=?`,
		string(forged), stored.Line.NextTarget, p.ID); err != nil {
		t.Fatal(err)
	}
	before := len(h.submit.places)
	for _, price := range []float64{69000, 67000} {
		a218Cycle(t, h, "005930", price)
	}
	q, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
	if err != nil {
		t.Fatal(err)
	}
	if !active || q.Reason != "stored_snapshot_corrupt" {
		t.Fatalf("forged saved line: quarantine active=%v reason=%q, want stored_snapshot_corrupt", active, q.Reason)
	}
	if got := h.alerts.count(obs.EventExitSnapshotQuarantined); got == 0 {
		t.Fatal("the forged saved line was refused silently")
	}
	var monotone int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM exit_events WHERE position_id=? AND effective_source=?`,
		p.ID, journal.EffectiveSourceSaved).Scan(&monotone); err != nil {
		t.Fatal(err)
	}
	if monotone != 0 {
		t.Fatalf("saved_monotone events = %d: the forged line was selected", monotone)
	}
	if placed := h.submit.places[before:]; len(placed) != 0 {
		t.Fatalf("orders after the forgery = %d, want none", len(placed))
	}
}

// 시험 12: 개정 2 로 찍힌 N2 격리 행은 개정 3 빌드에서 한 번 재판정되어 선택기 개정 원인으로 해제되고 같은 주기에 판정됨.
// 관측 두 판: 1.0R 위 72300(부분익절 — D1 이 없으면 다시 격리) · 보호선 아래 69000(손절).
func TestA220RevisionTwoQuarantineIsReJudgedAndReleased(t *testing.T) {
	for _, tc := range []struct {
		price float64
		want  string
	}{{72300, "sell x4"}, {69000, "sell x10"}} {
		ctx := context.Background()
		h := a218Harness(t, false, nil)
		p := h.entry("005930", "10", "70000", "68000", "70000")
		a218Cycle(t, h, "005930", 71700)
		a218Cycle(t, h, "005930", 71800)
		if _, err := h.journal.QuarantineExitSnapshot(ctx, p.ID, p.InstanceSeq, journal.QuarantineReasonAmbiguousRecovery,
			"exitpolicy: recovery candidate identity mismatch: equal policy stage has different derived next lines"); err != nil {
			t.Fatal(err)
		}
		db := openRaw(t, h)
		if _, err := db.ExecContext(ctx, `UPDATE exit_snapshot_quarantines SET selector_revision=2 WHERE position_id=?`, p.ID); err != nil {
			t.Fatal(err)
		}
		before := len(h.submit.places)
		a218Cycle(t, h, "005930", tc.price)
		if _, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); err != nil {
			t.Fatal(err)
		} else if active {
			t.Fatalf("price %v: the revision-2 quarantine is still active after the re-judgement", tc.price)
		}
		var kind string
		if err := db.QueryRowContext(ctx, `SELECT coalesce(max(release_kind),'') FROM exit_snapshot_quarantines WHERE position_id=?`,
			p.ID).Scan(&kind); err != nil {
			t.Fatal(err)
		}
		if kind != journal.QuarantineReleaseSelectorRevised {
			t.Fatalf("price %v: release kind %q, want %s", tc.price, kind, journal.QuarantineReleaseSelectorRevised)
		}
		var placed []string
		for _, pl := range h.submit.places[before:] {
			placed = append(placed, fmt.Sprintf("%s x%v", pl.Intent.Side, pl.Intent.Quantity))
		}
		if fmt.Sprint(placed) != fmt.Sprint([]string{tc.want}) {
			t.Fatalf("price %v: placed %v, want [%s] in the re-judging cycle", tc.price, placed, tc.want)
		}
	}
}
