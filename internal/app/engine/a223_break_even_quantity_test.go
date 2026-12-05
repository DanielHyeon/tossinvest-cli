package engine_test

// a223 엔진 · 저널 시험(design 「시험」 1 · 1b · 2 · 7): 보유 수량이 바뀌어도 판정이 쓰는 본전 문자열이 같아 RATCHET 포지션이 격리되지 않고
// 손절 판정이 이어지는지, 그리고 옛 빌드식 저장(수량별 본전)을 새 빌드가 읽는 배포 순간의 격리 모양을 저널까지 통째로 잼.
// 합성 값만(KR 005930 · US AAPL, 가짜 시세 · 가짜 제출기 — 실계좌 없음). 기대 본전은 시험 안에서 costs.DefaultModel() 로 독립 계산함.

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

// a223Cycle 은 한 주기 뒤 시험이 보는 값 — a220Cycle 에 「그 주기 판정이 평가기에 넣은 본전 문자열」 을 더함.
type a223Cycle struct {
	a220Cycle
	breakEven string
}

// a223Judged 는 마지막 판정 이벤트의 재계산 snapshot 에서 평가기 입력 본전(RealBreakeven)을 읽음. 이벤트 수가 그대로면 빈 값(그 주기 판정 기록 없음).
func a223Judged(t *testing.T, h *exitHarness, positionID string, before int) (string, int) {
	t.Helper()
	db := openRaw(t, h)
	var count int
	var raw string
	if err := db.QueryRow(`SELECT count(*), coalesce((SELECT recomputed_snapshot_json FROM exit_events WHERE position_id=?
		AND recomputed_snapshot_json IS NOT NULL ORDER BY id DESC LIMIT 1),'') FROM exit_events WHERE position_id=?`,
		positionID, positionID).Scan(&count, &raw); err != nil {
		t.Fatal(err)
	}
	if count == before || raw == "" {
		return "", count
	}
	var stored a220Stored
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		t.Fatal(err)
	}
	if stored.RecoveryPolicy.Ratchet == nil {
		return "", count
	}
	return stored.RecoveryPolicy.Ratchet.Evaluation.Input.RealBreakeven, count
}

// a223Observe 는 한 관측 주기를 돌리고 a223Cycle 을 채움(주문 · 격리 · 보호선 · 대기 발의 · 그 주기 본전).
func a223Observe(t *testing.T, h *exitHarness, p journal.Position, symbol string, price float64, events int) (a223Cycle, int) {
	t.Helper()
	before := len(h.submit.places)
	c := a218Cycle(t, h, symbol, price)
	q, active, err := h.journal.ActiveExitSnapshotQuarantine(context.Background(), p.ID, p.InstanceSeq)
	if err != nil {
		t.Fatal(err)
	}
	s := h.state(p.ID)
	out := a223Cycle{a220Cycle: a220Cycle{quarantined: active, reason: q.Reason, baseline: s.Baseline, pending: s.PendingAction, err: c.Err}}
	for _, pl := range h.submit.places[before:] {
		out.placed = append(out.placed, fmt.Sprintf("%s x%v", pl.Intent.Side, pl.Intent.Quantity))
	}
	out.breakEven, events = a223Judged(t, h, p.ID, events)
	return out, events
}

// a223KeepsJudging 은 수량이 바뀐 시나리오의 공통 단언: 격리 0 · 경보 0, 수량 변화 전후 두 주기 본전이 바이트 동일 = 독립 계산한 수량 1 본전,
// stopCycle 에 전량 손절 발의.
func a223KeepsJudging(t *testing.T, name string, h *exitHarness, cycles []a223Cycle, wantBE string, stopCycle int, stop string) {
	t.Helper()
	for i, c := range cycles {
		if c.quarantined || c.err != nil {
			t.Fatalf("%s cycle %d: quarantined=%v reason=%q err=%v — the position must keep being judged", name, i+1, c.quarantined, c.reason, c.err)
		}
	}
	if got := h.alerts.count(obs.EventExitSnapshotQuarantined); got != 0 {
		t.Fatalf("%s: quarantine alerts = %d, want 0", name, got)
	}
	for i := 0; i < 2; i++ {
		if cycles[i].breakEven != wantBE {
			t.Fatalf("%s cycle %d: the judgement priced the break-even at %q, want the one-share break-even %s (byte-equal before and after the quantity change)",
				name, i+1, cycles[i].breakEven, wantBE)
		}
	}
	for i, c := range cycles {
		want := ""
		if i+1 == stopCycle {
			want = fmt.Sprint([]string{stop})
		} else if len(c.placed) == 0 {
			continue
		}
		if fmt.Sprint(c.placed) != want {
			t.Fatalf("%s cycle %d: placed %v, want %s", name, i+1, c.placed, want)
		}
	}
	if got := cycles[stopCycle-1].pending; got != "BASELINE_BREACH_EXIT" {
		t.Fatalf("%s: pending after the stop cycle = %q, want the stop exit", name, got)
	}
}

func a223KRBreakEvenOne(t *testing.T, entry string) string {
	t.Helper()
	return a218KRBreakEven(t, entry, "1")
}

// 시험 1: RATCHET BREAKEVEN · taken 0 · r .85 에서 추가 매수로 수량 6 → 7(진입 70000 KR — 옛 정의로는 본전 …248995 → …248997).
// 같은 단계 관측(71750)에서 격리 0, 다음 관측 69000(보호선 70351.4 아래 · 초기 손절 68000 위)에서 같은 주기에 7 주 손절. 토글 OFF · ON.
func TestA223ScaleInKeepsTheBreakEvenAndTheStop(t *testing.T) {
	ctx := context.Background()
	want := a223KRBreakEvenOne(t, "70000")
	if old6, old7 := a218KRBreakEven(t, "70000", "6"), a218KRBreakEven(t, "70000", "7"); old6 == old7 {
		t.Fatalf("fixture: the old per-quantity break-even is the same at 6 and 7 (%s) — the pair cannot see the defect", old6)
	}
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("scale-in 6→7 toggle=%v", on)
		h := a218Harness(t, on, nil)
		p := h.entry("005930", "6", "70000", "68000", "70000")
		var cycles []a223Cycle
		events := 0
		for i, st := range []a220Step{{price: 71700}, {price: 71750, buy: "1"}, {price: 69000}} {
			if st.buy != "" {
				a220ScaleIn(t, h, i, st.buy, decimalText(st.price))
			}
			c, n := a223Observe(t, h, p, "005930", st.price, events)
			cycles, events = append(cycles, c), n
		}
		if cur, err := h.journal.CurrentPosition(ctx, exitAccount, "kr", "005930"); err != nil || cur.Quantity != "7" {
			t.Fatalf("%s fixture: quantity after the scale-in = %q err=%v, want 7", name, cur.Quantity, err)
		}
		a223KeepsJudging(t, name, h, cycles, want, 3, "sell x7")
	}
}

// 시험 1b: 같은 모양에서 엔진 밖 매도로 수량 8 → 7(옛 정의로는 본전 …248995 → …248997, q2 < q1 이면서 BE(q2) > BE(q1) — a223 탐침 쌍).
// 저널이 아는 매도 주문의 체결은 taken 을 올려(ApplyExitFill → TakenAfterFill) I1 모양이 아니게 됨 — 그래서 사람이 앱에서 판 수량을
// 대사가 반영하는 경로(ApplyPositionAdjustment, MANUAL)로 줄임. 이 경로는 taken 을 건드리지 않음.
func TestA223ManualSellKeepsTheBreakEvenAndTheStop(t *testing.T) {
	ctx := context.Background()
	want := a223KRBreakEvenOne(t, "70000")
	if old8, old7 := a218KRBreakEven(t, "70000", "8"), a218KRBreakEven(t, "70000", "7"); compareDecimalText(t, old7, old8) <= 0 {
		t.Fatalf("fixture: old BE(7)=%s is not above old BE(8)=%s — the pair cannot see the defect", old7, old8)
	}
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("manual sell 8→7 toggle=%v", on)
		h := a218Harness(t, on, nil)
		p := h.entry("005930", "8", "70000", "68000", "70000")
		var cycles []a223Cycle
		events := 0
		for _, st := range []a220Step{{price: 71700}, {price: 71750, sell: 1}, {price: 69000}} {
			if st.sell > 0 {
				watermark, err := h.journal.FillWatermark(ctx, "005930")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := h.journal.ApplyPositionAdjustment(ctx, journal.AdjustmentRequest{
					AccountRef: exitAccount, Market: "kr", Symbol: "005930", Kind: "MANUAL",
					ExpectedPrevQuantity: "8", ExpectedFillWatermark: watermark, NewQuantity: "7",
					BrokerAsOf: h.clk.Now().Format(time.RFC3339), Evidence: "sold 1 by hand (synthetic)",
				}); err != nil {
					t.Fatalf("ApplyPositionAdjustment: %v", err)
				}
			}
			c, n := a223Observe(t, h, p, "005930", st.price, events)
			cycles, events = append(cycles, c), n
		}
		if s := h.state(p.ID); s.TakenRatioTotal != "" && s.TakenRatioTotal != "0" {
			t.Fatalf("%s fixture: taken ratio %q after the outside sell, want 0 (the I1 shape needs taken 0)", name, s.TakenRatioTotal)
		}
		a223KeepsJudging(t, name, h, cycles, want, 3, "sell x7")
	}
}

// a223USScaleIn 은 US 엔진 밖 추가 매수(같은 instance 로 수량만 늘어남)를 결정 · 주문 · 체결로 기록함 — a220ScaleIn 의 US 판
// (기존 헬퍼는 KR · KRW 고정이라 고치지 않고 새로 둠).
func a223USScaleIn(t *testing.T, h *exitHarness, symbol, quantity, price, stop string) {
	t.Helper()
	ctx := context.Background()
	limits, err := execgw.EncodeLimits(execgw.Limits{
		MaxQuantity: execgw.Bound(1e6), MaxNotional: execgw.Bound(1e9),
		MaxTotalExposure: execgw.Bound(1e9), MaxDailyLossAmount: execgw.Bound(1e6),
		MaxDailyLossRatio: execgw.Bound(0.02), Currency: "USD",
	})
	if err != nil {
		t.Fatal(err)
	}
	h.ids++
	decisionID := fmt.Sprintf("d-a223-us-scale-%d", h.ids)
	if _, err := h.journal.RecordDecision(ctx, journal.DecisionRequest{
		ID: decisionID, AccountRef: exitAccount, SafetyClass: journal.SafetyClassExposureRaising, Kind: journal.KindPlace,
		Preimage: journal.RiskIntent{AccountRef: exitAccount, Market: "us", Symbol: symbol, Side: "BUY",
			Quantity: quantity, EntryPrice: price, StopPrice: stop, TargetPrice: "999999", PolicyVersion: "test/v1"},
		LimitsJSON: limits, Nonce: "nonce-" + decisionID, IssuedAt: h.clk.Now(), ExpiresAt: h.clk.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("RecordDecision(us scale-in): %v", err)
	}
	intentID, attemptID, orderID := fmt.Sprintf("i-%d", h.ids), fmt.Sprintf("a-%d", h.ids), fmt.Sprintf("O-%d", h.ids)
	attempt, err := h.journal.Prepare(ctx, journal.PrepareRequest{
		Intent: journal.Intent{ID: intentID, Market: "us", TradingDay: "2026-03-29", AccountRef: exitAccount,
			Symbol: symbol, Side: "BUY", OrderType: "LIMIT", TimeInForce: "DAY", Quantity: quantity, Price: price,
			Currency: "USD", Source: "engine/test", Fingerprint: "fp-" + intentID},
		Kind: journal.KindPlace, AttemptID: attemptID, AccountRef: exitAccount, DecisionID: decisionID,
		SafetyClass: journal.SafetyClassExposureRaising, ClientOrderID: journal.DeriveClientOrderID(decisionID, 0),
	})
	if err != nil {
		t.Fatalf("Prepare(us scale-in): %v", err)
	}
	if err := attempt.MarkDispatchStarted(ctx); err != nil {
		t.Fatal(err)
	}
	if err := attempt.MarkAcked(ctx, orderID); err != nil {
		t.Fatal(err)
	}
	if err := attempt.Settle(ctx, journal.StateConfirmed, "broker_accepted", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.journal.RecordFill(ctx, journal.FillObservation{OrderID: orderID, Symbol: symbol, Market: "us",
		State: "CLOSED_FILLED", Terminal: true, Quantity: quantity, FilledQuantity: quantity, AveragePrice: price,
		ObservedAt: h.clk.Now().Format(time.RFC3339)}); err != nil {
		t.Fatalf("RecordFill(us scale-in): %v", err)
	}
}

// 시험 2: US 변형 — 진입 123.45 · 초기 손절 113.45(1R = 10), 수량 2 → 3(옛 정의로는 본전 …537917 → …537918, a223 탐침 쌍).
// r .85(131.95) → 같은 단계 131.96 + 추가 매수 1 → 125(본전 126.07 아래 · 초기 손절 위)에서 3 주 손절. 토글 OFF · ON.
func TestA223USScaleInKeepsTheBreakEvenAndTheStop(t *testing.T) {
	want, err := costs.DefaultModel().BreakEvenSellPrice("123.45", "1", costs.MarketUS)
	if err != nil {
		t.Fatal(err)
	}
	old2, _ := costs.DefaultModel().BreakEvenSellPrice("123.45", "2", costs.MarketUS)
	old3, _ := costs.DefaultModel().BreakEvenSellPrice("123.45", "3", costs.MarketUS)
	if compareDecimalText(t, old3, old2) <= 0 {
		t.Fatalf("fixture: old US BE(3)=%s is not above old BE(2)=%s — the pair cannot see the defect", old3, old2)
	}
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("US scale-in 2→3 toggle=%v", on)
		h := a218Harness(t, on, nil)
		p := a219USEntry(h, "AAPL", "2", "123.45", "113.45", "123.45")
		var cycles []a223Cycle
		events := 0
		for i, price := range []float64{131.95, 131.96, 125} {
			if i == 1 {
				a223USScaleIn(t, h, "AAPL", "1", "131.96", "113.45")
			}
			c, n := a223Observe(t, h, p, "AAPL", price, events)
			cycles, events = append(cycles, c), n
		}
		a223KeepsJudging(t, name, h, cycles, want, 3, "sell x3")
	}
}

// a223ReseedOldBuild 는 옛 빌드(수량별 본전)가 저장했을 exit 행을 만듦 — 지금 저장 행의 평가 입력 본전만 oldBE 로 바꿔 평가기를 다시 돌리고
// line · 평탄화 열 · digest 를 일관되게 재봉인함(r1 P3-3b). JSON 문자열 편집이면 stored_snapshot_corrupt 로 가 다른 결론을 고정하기 때문.
// 먼저 저장된 그대로 평가기를 돌려 저장 line 이 재현되는지(방법 대조)와 저장 단계가 level 인지 확인함.
func a223ReseedOldBuild(t *testing.T, h *exitHarness, p journal.Position, oldBE string, level exitpolicy.Level) {
	t.Helper()
	ctx := context.Background()
	db := openRaw(t, h)
	var raw string
	if err := db.QueryRowContext(ctx, `SELECT effective_snapshot_json FROM exit_states WHERE position_id=?`, p.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var stored a220Stored
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Line.RatchetLevel != level || stored.RecoveryPolicy.Ratchet == nil {
		t.Fatalf("fixture: saved level %s, want a RATCHET %s line", stored.Line.RatchetLevel, level)
	}
	// 평가기 재실행 — derivation 검증(ValidateRecoveryDerivation)과 같은 식.
	derive := func(evaluation exitpolicy.RatchetSnapshotInput) exitpolicy.ExitLineSnapshot {
		line, err := exitpolicy.EvaluateRatchetSnapshot(evaluation)
		if err != nil {
			t.Fatal(err)
		}
		in := evaluation.Input
		return line.ChangedFromState(in.HighWater, in.Baseline, in.Level, exitpolicy.NoRung)
	}
	evaluation := stored.RecoveryPolicy.Ratchet.Evaluation
	if again := derive(evaluation); fmt.Sprintf("%+v", again) != fmt.Sprintf("%+v", stored.Line) {
		t.Fatalf("fixture: re-running the evaluator does not reproduce the saved line\n got %+v\nwant %+v", again, stored.Line)
	}
	evaluation.Input.RealBreakeven = oldBE
	stored.Line = derive(evaluation)
	stored.RecoveryPolicy = exitpolicy.NewRatchetRecoveryPolicy(evaluation)
	sealed, err := json.Marshal(struct {
		Line   exitpolicy.ExitLineSnapshot         `json:"line"`
		Policy exitpolicy.RecoveryPolicyDefinition `json:"policy"`
	}{stored.Line, stored.RecoveryPolicy})
	if err != nil {
		t.Fatal(err)
	}
	stored.OutputDigest = fmt.Sprintf("sha256:%x", sha256.Sum256(sealed))
	reseeded, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	l := stored.Line
	if _, err := db.ExecContext(ctx, `UPDATE exit_states SET effective_snapshot_json=?, baseline_price=?, high_water=?, next_target=?,
		next_protection=?, snapshot_id=?, decision_id=?, snapshot_action=?, snapshot_ratio=?, projected_quantity=? WHERE position_id=?`,
		string(reseeded), l.CurrentProtection, l.HighWater, l.NextTarget, l.NextProtection, l.SnapshotID, l.DecisionID,
		string(l.Action), l.Ratio, l.ProjectedQuantity, p.ID); err != nil {
		t.Fatal(err)
	}
	// 재봉인 행이 corrupt 없이 그대로 읽히는지(저장 line = 재유도 line).
	if s := h.state(p.ID); s.Snapshot.Snapshot == nil || s.Snapshot.Snapshot.Line != l {
		t.Fatalf("fixture: the reseeded row does not read back as the old-build line (snapshot=%v)", s.Snapshot.Snapshot != nil)
	}
}

// 시험 7(배포 순간 고정, evidence X3 S1): 옛 빌드가 수량 5 본전(BE(5) = …425 < BE(1) = …426, 진입 50000 KR)으로 저장한 RATCHET BREAKEVEN ·
// taken 0 · r .85 행을 새 빌드가 읽으면 다음 보호선이 올라 ambiguous_recovery 격리 + 경보(시끄러운 fail-closed)이고, 그 뒤 손절 가격 두 주기도 주문 0
// (운영자 해제 전까지 손절 정지 — 그래서 배포 전제가 Q2 = 0).
func TestA223OldBuildPerQuantityBreakEvenQuarantinesLoudlyAtDeploy(t *testing.T) {
	ctx := context.Background()
	oldBE := a218KRBreakEven(t, "50000", "5")
	if compareDecimalText(t, oldBE, a223KRBreakEvenOne(t, "50000")) >= 0 {
		t.Fatalf("fixture: old BE(5)=%s is not below BE(1) — not the S1 shape", oldBE)
	}
	h := a218Harness(t, false, nil)
	p := h.entry("005930", "5", "50000", "48000", "50000")
	a218Cycle(t, h, "005930", 51700)
	a223ReseedOldBuild(t, h, p, oldBE, exitpolicy.LevelBreakeven)
	if s := h.state(p.ID); s.Baseline != oldBE {
		t.Fatalf("fixture: the reseeded row is protected at %s, want the old-build %s", s.Baseline, oldBE)
	}
	before := len(h.submit.places)
	a218Cycle(t, h, "005930", 51750)
	q, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
	if err != nil {
		t.Fatal(err)
	}
	if !active || q.Reason != journal.QuarantineReasonAmbiguousRecovery {
		t.Fatalf("deploy cycle: quarantine active=%v reason=%q, want ambiguous_recovery (loud fail-closed on the S1 shape)", active, q.Reason)
	}
	if got := h.alerts.count(obs.EventExitSnapshotQuarantined); got == 0 {
		t.Fatal("deploy cycle: the quarantine was silent")
	}
	for _, price := range []float64{47000, 46500} {
		a218Cycle(t, h, "005930", price)
	}
	if placed := h.submit.places[before:]; len(placed) != 0 {
		t.Fatalf("orders while quarantined = %d, want none until an operator releases it", len(placed))
	}
}

// 시험 7b(a220 D2 의 엔진 수준 고정, 구현 리뷰 P3-1): 같은 옛 빌드 행이 HALF_RISK(r .6, 다음 목표 = BREAKEVEN)이면 다음 보호선 = 옛 BE(5)
// 이고 새 빌드는 BE(1) 을 계산함 — 같은 단계 · 다음 보호선만 다른 쌍. a220 D2 가 이것을 거부 사유로 삼지 않으므로 격리 0 · 경보 0,
// 그 주기 판정은 recomputed 선택(다음 보호선 = BE(1))이고 이어서 보호선(49000) 아래 · 초기 손절(48000) 위 48500 에서 전량 손절 발의.
// 토글 OFF · ON 같음. D2(halfRiskBreakEvenOnly)를 끄면 배포 주기에 격리되어 이 시험이 깨짐(변이 원장 M6).
func TestA223OldBuildHalfRiskRowIsRecomputedAtDeploy(t *testing.T) {
	ctx := context.Background()
	oldBE := a218KRBreakEven(t, "50000", "5")
	newBE := a223KRBreakEvenOne(t, "50000")
	if oldBE == newBE {
		t.Fatalf("fixture: BE(5) == BE(1) == %s — the next protections would not differ", oldBE)
	}
	for _, on := range []bool{false, true} {
		name := fmt.Sprintf("toggle=%v", on)
		h := a218Harness(t, on, nil)
		p := h.entry("005930", "5", "50000", "48000", "50000")
		a218Cycle(t, h, "005930", 51200)
		a223ReseedOldBuild(t, h, p, oldBE, exitpolicy.LevelHalfRisk)
		before := len(h.submit.places)
		a218Cycle(t, h, "005930", 51240)
		if _, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); err != nil || active {
			t.Fatalf("%s deploy cycle: quarantine active=%v err=%v, want none (a220 D2 accepts a HALF_RISK next-protection change)", name, active, err)
		}
		if got := h.alerts.count(obs.EventExitSnapshotQuarantined); got != 0 {
			t.Fatalf("%s deploy cycle: %d quarantine alerts, want none", name, got)
		}
		var source, raw string
		if err := openRaw(t, h).QueryRowContext(ctx, `SELECT effective_source, effective_snapshot_json FROM exit_events
			WHERE position_id=? AND effective_snapshot_json IS NOT NULL ORDER BY id DESC LIMIT 1`, p.ID).Scan(&source, &raw); err != nil {
			t.Fatal(err)
		}
		var effective a220Stored
		if err := json.Unmarshal([]byte(raw), &effective); err != nil {
			t.Fatal(err)
		}
		if source != journal.EffectiveSourceRecomputed || effective.Line.NextProtection != newBE {
			t.Fatalf("%s deploy cycle: effective source %q next protection %s, want recomputed with BE(1) %s", name, source, effective.Line.NextProtection, newBE)
		}
		if placed := h.submit.places[before:]; len(placed) != 0 {
			t.Fatalf("%s deploy cycle: %d orders above the stop, want none", name, len(placed))
		}
		a218Cycle(t, h, "005930", 48500)
		var placed []string
		for _, pl := range h.submit.places[before:] {
			placed = append(placed, fmt.Sprintf("%s x%v", pl.Intent.Side, pl.Intent.Quantity))
		}
		if fmt.Sprint(placed) != fmt.Sprint([]string{"sell x5"}) {
			t.Fatalf("%s stop cycle: placed %v, want one full 5-share stop exit", name, placed)
		}
	}
}
