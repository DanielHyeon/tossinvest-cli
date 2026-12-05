package engine_test

// a218 추적 하한 — 관측 루프 수준 시험(design 「시험」 2 · 3 · 4 · 5 · 7 · 8 · 10 · 10b · 11 · 13 · 19 · 20).
// 실제 저널 · 실제 Guardian · 가짜 시세 · 가짜 전송(exitloop_test.go 의 newExitHarness). 가격 · 수량은 전부 합성 값.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/audit"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// a218Harness 는 토글을 켠(on) 관측 루프임. mutate 는 그 뒤에 더 고칠 옵션.
func a218Harness(t *testing.T, on bool, mutate func(*engine.ExitObserverOptions)) *exitHarness {
	t.Helper()
	return newExitHarness(t, func(o *engine.ExitObserverOptions) {
		o.TrailingFloor = on
		if mutate != nil {
			mutate(o)
		}
	})
}

// a218Seed 는 관측 전에 exit 행을 직접 엶(a078 · a150 시험과 같은 SEED). highWater 가 비지 않으면 옛 판정 기록으로 그 고점을 남김
// (증거 열 없는 행 — 첫 관측이 저장 line 없이 판정함).
func a218Seed(t *testing.T, h *exitHarness, p journal.Position, kind, policyID, entry, stop, highWater string) {
	t.Helper()
	ctx := context.Background()
	if _, err := h.journal.OpenExitState(ctx, journal.ExitStateSeed{PositionID: p.ID, PolicyKind: kind, PolicyID: policyID,
		EntryPrice: entry, InitialStop: stop}); err != nil {
		t.Fatal(err)
	}
	if highWater != "" {
		if err := h.journal.RecordExitJudgement(ctx, journal.ExitJudgement{PositionID: p.ID, ObservedPrice: highWater,
			HighWater: highWater, Baseline: stop, RatchetLevel: journal.RatchetNone, ActiveRung: exitpolicy.NoRung}); err != nil {
			t.Fatal(err)
		}
	}
}

func a218Cycle(t *testing.T, h *exitHarness, symbol string, price float64) engine.ExitCycle {
	t.Helper()
	h.clk.Advance(time.Second)
	h.quote(symbol, price)
	return h.observe()
}

func a218SameDecimal(t *testing.T, label, got, want string) {
	t.Helper()
	if c, err := riskcalc.CompareDecimal(got, want); err != nil || c != 0 {
		t.Fatalf("%s = %s, want %s (err=%v)", label, got, want, err)
	}
}

func a218KRBreakEven(t *testing.T, entry, quantity string) string {
	t.Helper()
	be, err := costs.DefaultModel().BreakEvenSellPrice(entry, quantity, costs.MarketKR)
	if err != nil {
		t.Fatal(err)
	}
	return be
}

// 시험 2 — KR LADDER 트리거 경계: watermark +1.19% 하한 없음, +1.20% 정확히 → 보호선 = 비용 포함 본전(경계 포함).
// (+1.2% 에서는 default_v1 의 어느 rung 도 안 닿아 그 주기 발의 없음 — 그래서 활성 rung 없이 잼.)
func TestA218TriggerBoundaryRaisesToTheBreakEven(t *testing.T) {
	h := a218Harness(t, true, nil)
	p := h.entry("005930", "10", "70000", "68000", "70000")
	a218Seed(t, h, p, journal.ExitPolicyLadder, "", "70000", "68000", "")
	if c := a218Cycle(t, h, "005930", 70833); c.Err != nil || h.state(p.ID).Baseline != "68000" {
		t.Fatalf("+1.19%%: baseline = %s err=%v, want no floor", h.state(p.ID).Baseline, c.Err)
	}
	if c := a218Cycle(t, h, "005930", 70840); c.Err != nil || c.Proposed != 0 {
		t.Fatalf("+1.20%%: %+v", c)
	}
	a218SameDecimal(t, "+1.20% baseline", h.state(p.ID).Baseline, a218KRBreakEven(t, "70000", "10"))
}

// 시험 3 — watermark +3.0%(저장 고점) · 관측가 +2.9% → watermark × 0.98. 관측가가 트리거 아래여도 저장 고점으로 무장(+1.14%).
// 시험 4 — 하한 ≥ 관측가면 하한 없음(켜는 첫 주기의 낡은 고점 포함, 결정 ②) · 매도 0.
func TestA218FloorTracksTheStoredHighWater(t *testing.T) {
	for _, tc := range []struct {
		name     string
		quote    float64
		baseline string
	}{{"quote 2.9 pct up", 72030, "70658"}, {"quote below the trigger", 70800, "70658"}, {"floor at or above the quote", 70600, "60000"}} {
		t.Run(tc.name, func(t *testing.T) {
			h := a218Harness(t, true, nil)
			p := h.entry("005930", "10", "70000", "60000", "70000")
			a218Seed(t, h, p, journal.ExitPolicyRatchet, "", "70000", "60000", "72100")
			if c := a218Cycle(t, h, "005930", tc.quote); c.Err != nil {
				t.Fatal(c.Err)
			}
			if got := h.state(p.ID).Baseline; got != tc.baseline || len(h.submit.places) != 0 {
				t.Fatalf("baseline = %s places=%d, want %s and no sale", got, len(h.submit.places), tc.baseline)
			}
		})
	}
}

// 시험 5 — 저장 보호선 아래 관측(토글 참) → 하한 없음 · 같은 주기 손절 무장(지연 0).
func TestA218BreachOfTheCommittedFloorSellsInTheSameCycle(t *testing.T) {
	h := a218Harness(t, true, nil)
	p := h.entry("005930", "10", "70000", "60000", "70000")
	if c := a218Cycle(t, h, "005930", 72100); c.Err != nil || h.state(p.ID).Baseline != "70658" {
		t.Fatalf("floor cycle: baseline=%s err=%v", h.state(p.ID).Baseline, c.Err)
	}
	c := a218Cycle(t, h, "005930", 70500)
	if c.Err != nil || c.Proposed != 1 || len(h.submit.places) != 1 {
		t.Fatalf("breach of the committed floor: %+v places=%d", c, len(h.submit.places))
	}
	if s := h.state(p.ID); s.PendingAction != string(exitpolicy.ActionBaselineBreach) || s.Baseline != "70658" {
		t.Fatalf("state = %+v", s)
	}
}

// 시험 7 — 하한 상향 주기 + LADDER rung 승격 → 그 주기 하한 없이 익절 무장 1 건 · 다음 무발의 주기에 하한 커밋(D3 (a)).
// 73360 = +4.8%: HYBRID_50 rung2(lock 71750 · 부분익절 1/3), 하한 71892.8 > lock — 하한이 남으면 보호선이 달라짐.
func TestA218RungPromotionArmsWithoutTheFloorThenTheFloorCommits(t *testing.T) {
	h := a218Harness(t, true, nil)
	p := h.entry("005930", "10", "70000", "68000", "70000")
	a218Seed(t, h, p, journal.ExitPolicyLadder, exitpolicy.CommonLadderHybrid50, "70000", "68000", "")
	c := a218Cycle(t, h, "005930", 73360)
	if s := h.state(p.ID); c.Err != nil || c.Proposed != 1 || len(h.submit.places) != 1 || s.Baseline != "71750" || s.ActiveRung != 2 {
		t.Fatalf("promotion cycle: %+v places=%d state=%+v", c, len(h.submit.places), s)
	}
	c = a218Cycle(t, h, "005930", 73300)
	if s := h.state(p.ID); c.Err != nil || len(h.submit.places) != 1 || s.Baseline != "71892.8" {
		t.Fatalf("next quiet cycle: %+v places=%d baseline=%s, want the floor 71892.8 committed", c, len(h.submit.places), s.Baseline)
	}
}

// 시험 8 — 하한 상향 주기 + 평가기 후보가 관측가 위(보호 발의) → 하한 빠짐 · 같은 주기 무장, ON/OFF 결과 같음.
// 저장 고점 72100(+3.0%) · rung 없음: 관측 70800 에서 rung1 lock 70840 > 70800 → 손절. 하한 70658 < 70800 이라 하한은 섬.
func TestA218ProtectiveProposalCycleIsJudgedAsOff(t *testing.T) {
	outcome := func(on bool) string {
		h := a218Harness(t, on, nil)
		p := h.entry("005930", "10", "70000", "68000", "70000")
		a218Seed(t, h, p, journal.ExitPolicyLadder, exitpolicy.CommonLadderHybrid50, "70000", "68000", "72100")
		c := a218Cycle(t, h, "005930", 70800)
		s := h.state(p.ID)
		return fmt.Sprintf("err=%v proposed=%d places=%d baseline=%s pending=%s", c.Err != nil, c.Proposed, len(h.submit.places), s.Baseline, s.PendingAction)
	}
	on, off := outcome(true), outcome(false)
	if on != off || !strings.Contains(on, "places=1") || !strings.Contains(on, "baseline=70840") {
		t.Fatalf("ON %q vs OFF %q, want the same stop armed at the rung lock", on, off)
	}
}

// 시험 10 — RATCHET BREAKEVEN · taken 0 · r 0.85 → 0.9: 하한 판 다음 라인(Partial 의 NextProtection = 보호선)을 복구 선택이 거부 →
// 하한 빠짐, 커밋 성공, 고점 저장, 충돌 고리 없음(D3 (b)).
func TestA218RatchetBreakevenStageCommitsWithoutTheFloor(t *testing.T) {
	ctx := context.Background()
	h := a218Harness(t, true, nil)
	p := h.entry("005930", "10", "70000", "68000", "70000")
	be := a218KRBreakEven(t, "70000", "10")
	for i, q := range []float64{71700, 71800, 71800} {
		if c := a218Cycle(t, h, "005930", q); c.Err != nil {
			t.Fatalf("cycle %d: %v", i+1, c.Err)
		}
	}
	s := h.state(p.ID)
	if s.HighWater != "71800" || s.RatchetLevel != "BREAKEVEN" || len(h.submit.places) != 0 {
		t.Fatalf("state = %+v places=%d", s, len(h.submit.places))
	}
	a218SameDecimal(t, "baseline", s.Baseline, be)
	if _, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); err != nil || active {
		t.Fatalf("quarantined: %v %v", active, err)
	}
}

// 시험 10b — RATCHET taken 0 · r 0.85 → 0.9 → 1.05(1.0R 통과, evidence3 N2) → 결과가 OFF 와 같음(격리 포함).
func TestA218RatchetPartialCrossingMatchesOff(t *testing.T) {
	ctx := context.Background()
	outcome := func(on bool) (string, bool) {
		h := a218Harness(t, on, nil)
		p := h.entry("005930", "10", "70000", "68000", "70000")
		var lines []string
		for _, q := range []float64{71700, 71800, 72100} {
			c := a218Cycle(t, h, "005930", q)
			s := h.state(p.ID)
			lines = append(lines, fmt.Sprintf("err=%v proposed=%d baseline=%s hw=%s level=%s pending=%s places=%d",
				c.Err != nil, c.Proposed, s.Baseline, s.HighWater, s.RatchetLevel, s.PendingAction, len(h.submit.places)))
		}
		_, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(lines, "\n"), active
	}
	on, onQ := outcome(true)
	off, offQ := outcome(false)
	if on != off || onQ != offQ {
		t.Fatalf("ON differs from OFF:\nON (quarantined=%v)\n%s\nOFF (quarantined=%v)\n%s", onQ, on, offQ, off)
	}
	t.Logf("OFF quarantined=%v (evidence3 N2)", offQ)
}

// 시험 11 — RATCHET HALF_RISK r 0.6 · PARTIAL_LOCK r 1.5(taken > 0) → 하한 적용, 커밋 성공.
func TestA218RatchetHalfRiskAndPartialLockTakeTheFloor(t *testing.T) {
	ctx := context.Background()
	h := a218Harness(t, true, nil)
	var lastOrder string
	record := h.submit.record
	h.submit.record = func(req execgw.PlaceRequest) string { lastOrder = record(req); return lastOrder }
	p := h.entry("005930", "10", "70000", "68000", "70000")
	be := a218KRBreakEven(t, "70000", "10")
	for _, q := range []float64{70500, 71200} {
		if c := a218Cycle(t, h, "005930", q); c.Err != nil {
			t.Fatal(c.Err)
		}
	}
	if s := h.state(p.ID); s.RatchetLevel != "HALF_RISK" {
		t.Fatalf("r 0.6 level = %s", s.RatchetLevel)
	}
	a218SameDecimal(t, "HALF_RISK baseline", h.state(p.ID).Baseline, be)
	// r 1.05: 부분익절 발의 주기 — 하한은 빠지고(D3 (a)) 40% 가 나감. 체결시켜 taken > 0 을 만듦.
	if c := a218Cycle(t, h, "005930", 72100); c.Err != nil || c.Proposed != 1 || lastOrder == "" {
		t.Fatalf("partial cycle: %+v order=%q", c, lastOrder)
	}
	sold := h.submit.places[len(h.submit.places)-1].Intent.Quantity
	if _, err := h.journal.RecordFill(ctx, journal.FillObservation{OrderID: lastOrder, AccountRef: exitAccount, Symbol: "005930",
		Market: "kr", TradingDay: "2026-03-30", Side: "SELL", State: "CLOSED_FILLED", Terminal: true,
		Quantity: decimalText(sold), FilledQuantity: decimalText(sold), AveragePrice: "72100",
		ObservedAt: h.clk.Now().Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	if c := a218Cycle(t, h, "005930", 73000); c.Err != nil {
		t.Fatal(c.Err)
	}
	s := h.state(p.ID)
	if s.RatchetLevel != "PARTIAL_LOCK" || s.TakenRatioTotal == "0" || s.Baseline != "71540" {
		t.Fatalf("r 1.5 state = level %s taken %s baseline %s, want PARTIAL_LOCK under the floor 71540", s.RatchetLevel, s.TakenRatioTotal, s.Baseline)
	}
}

// 시험 13 — a217 REAPPLY 전 · 뒤 하한 보호선 유지(PlanReapply 의 max 규칙, 편입 포지션 — 기준가 = 편입 관측가).
func TestA218ReapplyKeepsTheCommittedFloor(t *testing.T) {
	h := a218Harness(t, true, nil)
	p := a217Adopt(t, h, exitpolicy.CommonLadderBalanced)
	be := a218KRBreakEven(t, "10000", "10")
	if c := a218Cycle(t, h, a217Symbol, 10120); c.Err != nil {
		t.Fatal(c.Err)
	}
	a218SameDecimal(t, "floor before REAPPLY", h.state(p.ID).Baseline, be)
	a217ReapplyNow(t, h, a217Service(t, h), p.ID, exitpolicy.CommonLadderHybrid50)
	if s := h.state(p.ID); s.PolicyID != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("policy = %s", s.PolicyID)
	}
	a218SameDecimal(t, "baseline right after REAPPLY", h.state(p.ID).Baseline, be)
	if c := a218Cycle(t, h, a217Symbol, 10130); c.Err != nil {
		t.Fatal(c.Err)
	}
	a218SameDecimal(t, "baseline after the next cycle", h.state(p.ID).Baseline, be)
	a217NotQuarantined(t, h, p)
}

// --- 시험 19 — 눌림 기록(엔진 수준) -----------------------------------------------------------------

type a218Mark struct {
	bp       int
	gen      int64
	hw, obsv string
}

func a218Marks(t *testing.T, path string) []a218Mark {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT threshold_bp, lifecycle_generation, high_water, observed_price FROM exit_giveback_marks
		ORDER BY lifecycle_generation, threshold_bp`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []a218Mark
	for rows.Next() {
		var m a218Mark
		if err := rows.Scan(&m.bp, &m.gen, &m.hw, &m.obsv); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func a218GivebackHarness(t *testing.T, on bool, handle func(path string) *journal.GivebackMarks) (*exitHarness, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	h := a218Harness(t, on, func(o *engine.ExitObserverOptions) {
		o.GivebackMarks = handle(o.Journal.Path())
		o.GivebackLog = obs.NewLogger(obs.LogOptions{Writer: &logs, JSON: true})
	})
	return h, &logs
}

func a218OpenMarks(t *testing.T) func(string) *journal.GivebackMarks {
	return func(path string) *journal.GivebackMarks {
		marks, err := journal.OpenGivebackMarks(context.Background(), path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = marks.Close() })
		return marks
	}
}

func TestA218GivebackMarksRecordEachFirstCrossingOnce(t *testing.T) {
	h, logs := a218GivebackHarness(t, true, a218OpenMarks(t))
	p := h.entry("005930", "10", "70000", "60000", "70000")
	for _, q := range []float64{72500, 72100, 72100, 71700, 71300, 71050} {
		if c := a218Cycle(t, h, "005930", q); c.Err != nil || c.Proposed != 0 {
			t.Fatalf("q %v: %+v", q, c)
		}
	}
	want := []a218Mark{{50, 1, "72500", "72100"}, {100, 1, "72500", "71700"}, {150, 1, "72500", "71300"}, {200, 1, "72500", "71050"}}
	if got := a218Marks(t, h.dbPath); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("marks = %v, want %v", got, want)
	}
	// 재편입은 같은 instance_seq 에서 lifecycle_generation 만 올림 — 새 세대는 다시 기록함.
	db, err := sql.Open("sqlite", h.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE exit_states SET lifecycle_generation=2 WHERE position_id=?`, p.ID); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if c := a218Cycle(t, h, "005930", 71100); c.Err != nil {
		t.Fatal(c.Err)
	}
	got := a218Marks(t, h.dbPath)
	if len(got) != 7 || got[4].gen != 2 || got[6].bp != 150 {
		t.Fatalf("after a new lifecycle generation marks = %v, want 50 · 100 · 150 again under generation 2", got)
	}
	if logs.Len() != 0 {
		t.Fatalf("unexpected failure lines: %s", logs.String())
	}
}

// 실패 격리 — 쓰기 중 패닉(빈 핸들) · 오류(닫힌 핸들) → 그 주기 판정 결과는 같고, 다음 주기 판정 tx 도 성공, 실패는 로그 한 줄.
func TestA218GivebackFailureDoesNotTouchTheJudgement(t *testing.T) {
	for name, handle := range map[string]func(string) *journal.GivebackMarks{
		"panic": func(string) *journal.GivebackMarks { return &journal.GivebackMarks{} },
		"closed": func(path string) *journal.GivebackMarks {
			marks := a218OpenMarks(t)(path)
			_ = marks.Close()
			return marks
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, logs := a218GivebackHarness(t, true, handle)
			p := h.entry("005930", "10", "70000", "60000", "70000")
			for _, q := range []float64{72500, 72100, 71900} {
				if c := a218Cycle(t, h, "005930", q); c.Err != nil {
					t.Fatalf("q %v: the give-back failure reached the cycle: %v", q, c.Err)
				}
			}
			if s := h.state(p.ID); s.HighWater != "72500" || s.Baseline != "71050" {
				t.Fatalf("judgement moved by the failure: %+v", s)
			}
			if !strings.Contains(logs.String(), string(obs.EventExitGivebackMarkFailed)) {
				t.Fatalf("no failure line: %q", logs.String())
			}
		})
	}
}

// 토글 거짓이면 핸들이 있어도 0 행.
func TestA218GivebackMarksNothingWhenOff(t *testing.T) {
	h, _ := a218GivebackHarness(t, false, a218OpenMarks(t))
	h.entry("005930", "10", "70000", "60000", "70000")
	for _, q := range []float64{72500, 71000} {
		a218Cycle(t, h, "005930", q)
	}
	if got := a218Marks(t, h.dbPath); len(got) != 0 {
		t.Fatalf("marks with the toggle off: %v", got)
	}
}

// --- 시험 20 — 생산 배선 · 기동 audit ------------------------------------------------------------------

func TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle(t *testing.T) {
	for _, loaded := range []bool{true, false} {
		t.Run(fmt.Sprintf("loaded=%v", loaded), func(t *testing.T) {
			dir := isolate(t)
			writeGateConfig(t, dir, smallLiveGate())
			writeCredentials(t, dir, "test-api-key-000000", "test-secret")
			writeAttestation(t, dir, nil)
			srv, _ := interlockServer(t, "123-45")
			eng, err := openProtectedGateEngine(t, dir, srv, nil)
			if err != nil {
				t.Fatalf("production assembly: %v", err)
			}
			eng.Config.Engine.ExitTrailingFloor = loaded
			observer, err := eng.ExitObserver(engine.ExitObserverOptions{Costs: costs.DefaultModel(), TrailingFloor: !loaded})
			if err != nil {
				t.Fatalf("ExitObserver: %v", err)
			}
			got := observer.OptionsForTest()
			if got.TrailingFloor != loaded || (got.GivebackMarks != nil) != loaded || got.GivebackLog != eng.Log {
				t.Fatalf("TrailingFloor=%v handle=%v log=%v, want the loaded %v and a handle only when on", got.TrailingFloor,
					got.GivebackMarks != nil, got.GivebackLog != nil, loaded)
			}
			eng.Config.Engine.ExitTrailingFloor = !loaded
			if observer.OptionsForTest().TrailingFloor != loaded {
				t.Fatal("the toggle moved after startup")
			}
			if err := eng.Close(); err != nil {
				t.Fatal(err)
			}
			if loaded {
				err := got.GivebackMarks.Record(context.Background(), []journal.GivebackMark{{PositionID: "p", InstanceSeq: 1,
					LifecycleGeneration: 1, ThresholdBP: 50, HighWater: "2", ObservedPrice: "1", ObservedAt: time.Now()}})
				if err == nil {
					t.Fatal("the give-back handle outlived the engine context")
				}
			}
		})
	}
}

func a218WriteToggledConfig(t *testing.T, dir string, on bool) {
	t.Helper()
	cfg := config.DefaultFile()
	cfg.Trading = openTradingPolicy()
	cfg.Engine.AutomationGate = smallLiveGate()
	cfg.Engine.ExitTrailingFloor = on
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func TestA218StartupAuditsTheLoadedTrailingFloorToggle(t *testing.T) {
	dir := isolate(t)
	writeCredentials(t, dir, "test-api-key-000000", "test-secret")
	writeAttestation(t, dir, nil)
	srv, _ := interlockServer(t, "123-45")
	for i, on := range []bool{false, true, true} {
		a218WriteToggledConfig(t, dir, on)
		eng, err := openProtectedGateEngine(t, dir, srv, nil)
		if err != nil {
			t.Fatalf("start %d: %v", i, err)
		}
		if eng.Config.Engine.ExitTrailingFloor != on {
			t.Fatalf("start %d loaded the toggle as %v, want %v", i, eng.Config.Engine.ExitTrailingFloor, on)
		}
		_ = eng.Close()
	}
	var rows []audit.Entry
	for _, e := range readAudit(t, filepath.Join(dir, "audit.log")) {
		if e.Setting == "engine.exit_trailing_floor" {
			rows = append(rows, e)
		}
	}
	if len(rows) != 2 || rows[0].New != "false" || rows[1].Old != "false" || rows[1].New != "true" || rows[1].Action != audit.ActionExitTrailingFloor {
		t.Fatalf("toggle audit rows = %+v, want the first start (→false) and the one change (false→true), none for the repeat", rows)
	}
}
