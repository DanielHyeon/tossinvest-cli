package engine_test

// a219 US 추적 하한 — 관측 루프 수준 시험(design 「시험」 1 · 2 · 3 · 4 · 5 · 6 · 7 · 9 · 11 · 12).
// 실제 저널 · 실제 Guardian · 가짜 시세 · 가짜 전송(exitloop_test.go 의 newExitHarness). 비용 모형은 하네스의 costs.DefaultModel().
// 가격 · 수량은 전부 합성 값. 본전 · 경계 리터럴은 Go 비용 모형 · ScaledPrice 를 부르지 않는 독립 계산(analysis/tdd/be.py)에서 옴 —
// 시험은 그 리터럴을 모형 출력과 양성 대조함(영값 모형이면 US 본전 = 진입가라 여유 조건이 묶이지 않음, r1 P3-1).

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

// US 본전 · 무장 경계 리터럴(진입가 · 수량별, DefaultModel — 매수 수수료 0.5% · FX 0.5% 양쪽 · 매도 규제 0.1%).
const (
	a219BE100     = "102.12335692618807"    // 진입 100 · 1 주
	a219Margin100 = "102.83822042467138649" // = a219BE100 × 1.007 (정확한 십진 곱)
	a219Below100  = "102.83822042467138648" // 경계 바로 아래(마지막 자리 −1)
	a219BE200     = "204.24671385237613"    // 진입 200 · 1 주
	a219BESub     = "0.5231779575328614"    // 진입 0.5123 · 1000 주
	a219MarginSub = "0.5268402032355914298" // = a219BESub × 1.007
)

// a219USEntry 는 US 체결 매수 포지션을 만듦 — 기존 (h *exitHarness).entry(kr/KRW 고정)와 같은 공개 API 경로를 시장만 바꿔 탐
// (기존 헬퍼는 고치지 않음 — gate ⑤ · 호출자 전수 변경 회피, r2 P3-4).
func a219USEntry(h *exitHarness, symbol, quantity, limit, stop, avg string) journal.Position {
	h.t.Helper()
	ctx := context.Background()
	limits, err := execgw.EncodeLimits(execgw.Limits{
		MaxQuantity: execgw.Bound(1e6), MaxNotional: execgw.Bound(1e9),
		MaxTotalExposure: execgw.Bound(1e9), MaxDailyLossAmount: execgw.Bound(1e6),
		MaxDailyLossRatio: execgw.Bound(0.02), Currency: "USD",
	})
	if err != nil {
		h.t.Fatalf("EncodeLimits: %v", err)
	}
	decisionID := "d-entry-" + symbol
	if _, err := h.journal.RecordDecision(ctx, journal.DecisionRequest{
		ID: decisionID, AccountRef: exitAccount, SafetyClass: journal.SafetyClassExposureRaising,
		Kind: journal.KindPlace,
		Preimage: journal.RiskIntent{
			AccountRef: exitAccount, Market: "us", Symbol: symbol, Side: "BUY",
			Quantity: quantity, EntryPrice: limit, StopPrice: stop,
			TargetPrice: "999999", PolicyVersion: "test/v1",
		},
		LimitsJSON: limits, Nonce: "nonce-" + decisionID,
		IssuedAt: h.clk.Now(), ExpiresAt: h.clk.Now().Add(time.Hour),
	}); err != nil {
		h.t.Fatalf("RecordDecision: %v", err)
	}
	h.ids++
	intentID, attemptID, orderID := fmt.Sprintf("i-%d", h.ids), fmt.Sprintf("a-%d", h.ids), fmt.Sprintf("O-%d", h.ids)
	attempt, err := h.journal.Prepare(ctx, journal.PrepareRequest{
		Intent: journal.Intent{
			ID: intentID, Market: "us", TradingDay: "2026-03-29", AccountRef: exitAccount,
			Symbol: symbol, Side: "BUY", OrderType: "LIMIT", TimeInForce: "DAY",
			Quantity: quantity, Price: limit, Currency: "USD", Source: "engine/test",
			Fingerprint: "fp-" + intentID,
		},
		Kind: journal.KindPlace, AttemptID: attemptID,
		AccountRef: exitAccount, DecisionID: decisionID, SafetyClass: journal.SafetyClassExposureRaising,
		ClientOrderID: journal.DeriveClientOrderID(decisionID, 0),
	})
	if err != nil {
		h.t.Fatalf("Prepare: %v", err)
	}
	if err := attempt.MarkDispatchStarted(ctx); err != nil {
		h.t.Fatalf("MarkDispatchStarted: %v", err)
	}
	if err := attempt.MarkAcked(ctx, orderID); err != nil {
		h.t.Fatalf("MarkAcked: %v", err)
	}
	if err := attempt.Settle(ctx, journal.StateConfirmed, "broker_accepted", ""); err != nil {
		h.t.Fatalf("Settle: %v", err)
	}
	if _, err := h.journal.RecordFill(ctx, journal.FillObservation{
		OrderID: orderID, Symbol: symbol, Market: "us", State: "CLOSED_FILLED", Terminal: true,
		Quantity: quantity, FilledQuantity: quantity, AveragePrice: avg,
		ObservedAt: h.clk.Now().Format(time.RFC3339),
	}); err != nil {
		h.t.Fatalf("RecordFill(entry): %v", err)
	}
	p, err := h.journal.CurrentPosition(ctx, exitAccount, "us", symbol)
	if err != nil {
		h.t.Fatalf("CurrentPosition: %v", err)
	}
	return p
}

// a219USBreakEven 은 하네스 모형(DefaultModel)의 US 본전이 독립 계산 리터럴과 같음을 확인함(양성 대조 — 영값 모형 방지).
func a219USBreakEven(t *testing.T, entry, quantity, want string) string {
	t.Helper()
	got, err := costs.DefaultModel().BreakEvenSellPrice(entry, quantity, costs.MarketUS)
	if err != nil || got != want {
		t.Fatalf("US break-even of %s × %s = %q (err=%v), want the independent literal %s", entry, quantity, got, err, want)
	}
	return got
}

// 시험 1 — US LADDER: watermark 가 본전 × 1.007 바로 아래면 관측가가 본전 위여도 하한이 없음 — 결과가 토글 거짓과 같고 보호선 ≠ 본전.
func TestA219USLadderBelowTheMarginMatchesOff(t *testing.T) {
	a219USBreakEven(t, "100", "1", a219BE100)
	outcome := func(on bool) string {
		h := a218Harness(t, on, nil)
		p := a219USEntry(h, "AAPL", "1", "100", "80", "100")
		a218Seed(t, h, p, journal.ExitPolicyLadder, "", "100", "80", a219Below100)
		c := a218Cycle(t, h, "AAPL", 102.3)
		s := h.state(p.ID)
		if s.Baseline == a219BE100 {
			t.Fatalf("toggle %v: the floor rose to the break-even below the margin", on)
		}
		return fmt.Sprintf("err=%v proposed=%d baseline=%s hw=%s rung=%d places=%d", c.Err != nil, c.Proposed, s.Baseline, s.HighWater,
			s.ActiveRung, len(h.submit.places))
	}
	if on, off := outcome(true), outcome(false); on != off {
		t.Fatalf("below the margin ON differs from OFF:\nON  %s\nOFF %s", on, off)
	}
}

// 시험 2 — US: watermark = 본전 × 1.007 정확히(저장 고점) · 관측가 > 본전 · 본전 > 보호선 · 무발의 → 보호선 = 본전(경계 포함).
func TestA219USBoundaryRaisesToTheBreakEven(t *testing.T) {
	a219USBreakEven(t, "100", "1", a219BE100)
	h := a218Harness(t, true, nil)
	p := a219USEntry(h, "AAPL", "1", "100", "80", "100")
	a218Seed(t, h, p, journal.ExitPolicyRatchet, "", "100", "80", a219Margin100)
	if c := a218Cycle(t, h, "AAPL", 102.3); c.Err != nil || c.Proposed != 0 {
		t.Fatalf("boundary cycle: %+v", c)
	}
	if s := h.state(p.ID); s.Baseline != a219BE100 || len(h.submit.places) != 0 {
		t.Fatalf("baseline = %s places=%d, want the break-even %s and no sale", s.Baseline, len(h.submit.places), a219BE100)
	}
}

// 시험 3 — US watermark > 본전 / 0.98(≈ 104.21) → 하한 = watermark × 0.98. 시험 4 — 하한 ≥ 관측가면 하한 없음 · 매도 0
// (보호선 90 = 저장 고점 110 의 RATCHET 단계가 정한 값 — 토글 거짓과 같음).
func TestA219USFloorTracksTheHighWater(t *testing.T) {
	for _, tc := range []struct {
		name     string
		quote    float64
		baseline string
	}{{"quote under the high water", 108, "107.8"}, {"floor equal to the quote", 107.8, "90"}, {"floor above the quote", 107.5, "90"}} {
		t.Run(tc.name, func(t *testing.T) {
			h := a218Harness(t, true, nil)
			p := a219USEntry(h, "AAPL", "1", "100", "80", "100")
			a218Seed(t, h, p, journal.ExitPolicyRatchet, "", "100", "80", "110")
			if c := a218Cycle(t, h, "AAPL", tc.quote); c.Err != nil {
				t.Fatal(c.Err)
			}
			if got := h.state(p.ID).Baseline; got != tc.baseline || len(h.submit.places) != 0 {
				t.Fatalf("baseline = %s places=%d, want %s and no sale", got, len(h.submit.places), tc.baseline)
			}
		})
	}
}

// 시험 5 — US RATCHET BREAKEVEN · taken 0 · r 0.85 → 0.9(R 4.8): r 0.85 의 104.08 은 하한 = 본전(× 0.98 = 101.9984 < 본전)이라 올릴 것이 없고,
// r 0.9 의 104.32 에서 하한(× 0.98 = 102.2336 > 본전)을 넣은 다음 라인을 복구 선택이 거부 → 하한 빠짐(a218 D3 (b)), 커밋 성공 ·
// 보호선 = 본전 · 격리 없음 — 결과가 토글 거짓과 같음. (r 0.85 가 본전/0.98 ≈ 104.21 위면 그 주기에 하한이 정상 커밋돼 시나리오가 달라짐.)
func TestA219USRatchetBreakevenStageCommitsWithoutTheFloor(t *testing.T) {
	ctx := context.Background()
	a219USBreakEven(t, "100", "1", a219BE100)
	outcome := func(on bool) string {
		h := a218Harness(t, on, nil)
		p := a219USEntry(h, "AAPL", "1", "100", "95.2", "100")
		for i, q := range []float64{104.08, 104.32, 104.32} {
			if c := a218Cycle(t, h, "AAPL", q); c.Err != nil {
				t.Fatalf("toggle %v cycle %d: %v", on, i+1, c.Err)
			}
		}
		s := h.state(p.ID)
		if s.HighWater != "104.32" || s.RatchetLevel != "BREAKEVEN" || len(h.submit.places) != 0 || s.Baseline != a219BE100 {
			t.Fatalf("toggle %v: state = %+v places=%d, want BREAKEVEN at the break-even %s", on, s, len(h.submit.places), a219BE100)
		}
		_, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
		if err != nil || active {
			t.Fatalf("toggle %v: quarantined=%v err=%v", on, active, err)
		}
		return fmt.Sprintf("%+v", s.Baseline)
	}
	if on, off := outcome(true), outcome(false); on != off {
		t.Fatalf("ON %s vs OFF %s", on, off)
	}
}

// 시험 6(루프) — US 눌림 기록: 무장 전(고점 < 본전 × 1.007)의 0.5% 눌림은 0 행, 무장 뒤 임계 첫 통과는 1 행(한 번만).
func TestA219USGivebackMarksStartOnlyAfterArming(t *testing.T) {
	h, logs := a218GivebackHarness(t, true, a218OpenMarks(t))
	a219USEntry(h, "AAPL", "1", "100", "80", "100")
	// 102.83 < 102.838… 이라 무장 전 — 102.3 은 그 고점에서 0.52% 눌림(무장됐다면 50 bp 행).
	for _, q := range []float64{102.83, 102.3} {
		if c := a218Cycle(t, h, "AAPL", q); c.Err != nil || c.Proposed != 0 {
			t.Fatalf("q %v: %+v", q, c)
		}
	}
	if got := a218Marks(t, h.dbPath); len(got) != 0 {
		t.Fatalf("marks before arming: %v", got)
	}
	for _, q := range []float64{104, 103.4, 103.4} {
		if c := a218Cycle(t, h, "AAPL", q); c.Err != nil || c.Proposed != 0 {
			t.Fatalf("q %v: %+v", q, c)
		}
	}
	want := []a218Mark{{50, 1, "104", "103.4"}}
	if got := a218Marks(t, h.dbPath); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("marks = %v, want %v", got, want)
	}
	if logs.Len() != 0 {
		t.Fatalf("unexpected failure lines: %s", logs.String())
	}
}

// 시험 7(루프) — US 1 달러 미만 진입가: 경계(저장 고점 = 본전 × 1.007) → 보호선 = 본전.
func TestA219USSubDollarBoundaryRaisesToTheBreakEven(t *testing.T) {
	a219USBreakEven(t, "0.5123", "1000", a219BESub)
	h := a218Harness(t, true, nil)
	p := a219USEntry(h, "SUBD", "1000", "0.5123", "0.4", "0.5123")
	a218Seed(t, h, p, journal.ExitPolicyRatchet, "", "0.5123", "0.4", a219MarginSub)
	if c := a218Cycle(t, h, "SUBD", 0.525); c.Err != nil || c.Proposed != 0 {
		t.Fatalf("cycle: %+v", c)
	}
	if got := h.state(p.ID).Baseline; got != a219BESub {
		t.Fatalf("baseline = %s, want the break-even %s", got, a219BESub)
	}
}

// 시험 9(루프) — 토글 거짓 · US: 무장 조건을 넘는 관측열에서도 보호선 · 눌림 기록 무변(양성 대조군: 같은 관측열의 토글 참은 본전으로 오름).
func TestA219OffLeavesUSPositionsAlone(t *testing.T) {
	run := func(on bool) (string, int) {
		h, _ := a218GivebackHarness(t, on, a218OpenMarks(t))
		p := a219USEntry(h, "AAPL", "1", "100", "80", "100")
		for _, q := range []float64{104, 103.4} {
			if c := a218Cycle(t, h, "AAPL", q); c.Err != nil {
				t.Fatal(c.Err)
			}
		}
		return h.state(p.ID).Baseline, len(a218Marks(t, h.dbPath))
	}
	if baseline, marks := run(false); baseline != "80" || marks != 0 {
		t.Fatalf("toggle off: baseline = %s marks = %d, want 80 and none", baseline, marks)
	}
	if baseline, marks := run(true); baseline != a219BE100 || marks != 1 {
		t.Fatalf("positive control (toggle on): baseline = %s marks = %d, want %s and one", baseline, marks, a219BE100)
	}
}

// 시험 11(루프) — 한 주기에 KR 1 · 진입가가 다른 US 2: 각자 자기 본전 · 자기 무장.
// US B(진입 200)의 저장 고점 205.6 은 자기 경계(205.676…) 아래 — A 의 본전으로 재면 무장됨(다른 포지션 본전 사용 변이를 잡음).
func TestA219MixedCycleUsesEachPositionsOwnBreakEven(t *testing.T) {
	a219USBreakEven(t, "100", "1", a219BE100)
	a219USBreakEven(t, "200", "1", a219BE200)
	h, _ := a218GivebackHarness(t, true, a218OpenMarks(t))
	kr := h.entry("005930", "10", "70000", "68000", "70000")
	a := a219USEntry(h, "AAPL", "1", "100", "80", "100")
	b := a219USEntry(h, "MSFT", "1", "200", "160", "200")
	a218Seed(t, h, a, journal.ExitPolicyRatchet, "", "100", "80", a219Margin100)
	a218Seed(t, h, b, journal.ExitPolicyRatchet, "", "200", "160", "205.6")
	h.clk.Advance(time.Second)
	h.quote("005930", 70840)
	h.quote("AAPL", 102.3)
	h.quote("MSFT", 204.5)
	if c := h.observe(); c.Err != nil || c.Proposed != 0 {
		t.Fatalf("mixed cycle: %+v", c)
	}
	a218SameDecimal(t, "KR baseline", h.state(kr.ID).Baseline, a218KRBreakEven(t, "70000", "10"))
	if got := h.state(a.ID).Baseline; got != a219BE100 {
		t.Fatalf("US A baseline = %s, want its own break-even %s", got, a219BE100)
	}
	if got := h.state(b.ID).Baseline; got != "160" {
		t.Fatalf("US B baseline = %s, want 160 (its own margin is not reached)", got)
	}
	var lines []string
	for _, m := range a218Marks(t, h.dbPath) {
		lines = append(lines, fmt.Sprint(m))
	}
	if got := strings.Join(lines, ";"); got != fmt.Sprint(a218Mark{50, 1, a219Margin100, "102.3"}) {
		t.Fatalf("marks = %q, want only US A's 50 bp", got)
	}
}

// 시험 12(루프) — 배포 순간: 저장 고점 ≥ 본전 × 1.007 · 관측가가 본전 바로 위 → 하한 = 본전(관측가와의 틈 ≈ 0.0006%, 문서화된 동작).
func TestA219DeploymentMomentPutsTheFloorJustUnderTheQuote(t *testing.T) {
	a219USBreakEven(t, "100", "1", a219BE100)
	h := a218Harness(t, true, nil)
	p := a219USEntry(h, "AAPL", "1", "100", "80", "100")
	a218Seed(t, h, p, journal.ExitPolicyRatchet, "", "100", "80", "103.5")
	if c := a218Cycle(t, h, "AAPL", 102.124); c.Err != nil || c.Proposed != 0 {
		t.Fatalf("cycle: %+v", c)
	}
	if got := h.state(p.ID).Baseline; got != a219BE100 || len(h.submit.places) != 0 {
		t.Fatalf("baseline = %s places=%d, want the break-even %s just under the quote 102.124", got, len(h.submit.places), a219BE100)
	}
}
