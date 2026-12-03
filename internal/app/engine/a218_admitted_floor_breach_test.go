//go:build tossos_testseams

package engine

// a218 design D4(결정 ③ · ⓑ — 토글 무관): a150 admitted floor 가 판정 입력 보호선을 올린 주기에 관측가가 이미 저장 보호선 아래면,
// 그 주기는 a150 하한 · 울타리 없이(= admitted floor 가 없는 포지션과 똑같이) 판정해 같은 주기에 손절을 무장함.
// 이 파일은 편집 전 HEAD 의 기호만 써서 그대로 컴파일됨 — 시험 6 · 6p · 15(다)는 HEAD 에서 지금 결함(한 주기 보류) 때문에 실패해야 함(RED).

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/risk"
)

// a218AdmittedFixture 는 a150 고정물(엔진 진입 · admitted stop 95) 위에 HYBRID_50 LADDER exit 행을 직접 엶.
// rung ≥ 0 이면 SEED 행의 active_rung 을 그 값으로 둠(표 교체 방어 시험용 — SEED 행은 증거 열이 없어 손상으로 읽히지 않음).
func a218AdmittedFixture(t *testing.T, entry, stop, quantity string, rung int) (*journal.Journal, journal.Position, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	j, p, _, db := a150ExitFixture(t)
	if _, err := db.Exec(`UPDATE positions SET quantity=? WHERE id=?`, quantity, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := j.OpenExitState(ctx, journal.ExitStateSeed{PositionID: p.ID, PolicyKind: journal.ExitPolicyLadder,
		PolicyID: exitpolicy.CommonLadderHybrid50, EntryPrice: entry, InitialStop: stop}); err != nil {
		t.Fatal(err)
	}
	if rung >= 0 {
		if _, err := db.Exec(`UPDATE exit_states SET active_rung=? WHERE position_id=?`, rung, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	return j, p, db
}

// a218AdmittedObserver 는 a150 시험과 같은 조립(실제 Guardian · 가짜 전송 · 매도 가능 상한 2 주)임.
func a218AdmittedObserver(t *testing.T, j *journal.Journal, p journal.Position) (*ExitObserver, *a150Submitter, *clock.Fake) {
	t.Helper()
	clk := clock.NewFake(j.Now())
	guardian, err := execgw.NewRiskGuardian(execgw.RiskGuardianOptions{Journal: j, Clock: clk, AccountRef: p.AccountRef,
		Policy: risk.DefaultPolicy(), Costs: costs.DefaultModel(), PolicyVersion: "a218-test"})
	if err != nil {
		t.Fatal(err)
	}
	submit := &a150Submitter{}
	o := &ExitObserver{opts: ExitObserverOptions{Journal: j, AccountRef: p.AccountRef, Costs: costs.DefaultModel(), Issuer: guardian,
		Submit: submit, Floor: a150Floor{}, NewID: func() string { return "a218-intent" }},
		clk: clk, ladder: exitpolicy.DefaultLadderPolicy(), ratchet: exitpolicy.DefaultRatchetConfig(), refused: map[string]bool{},
		delayedSince: map[string]time.Time{}, delayAlerted: map[string]bool{}}
	return o, submit, clk
}

// a218WorkingState 는 작업 집합 한 번(a150 floor 상향 포함)의 유일한 포지션을 돌려줌.
func a218WorkingState(t *testing.T, o *ExitObserver) managed {
	t.Helper()
	cycle := ExitCycle{}
	states, err := o.workingSet(context.Background(), &cycle)
	if err != nil || len(states) != 1 {
		t.Fatalf("working set: states=%+v cycle=%+v err=%v", states, cycle, err)
	}
	return states[0]
}

// a218Judge 는 관측가 하나로 판정 한 번을 돌림(시세 · 관측 시각은 가짜 시계).
func a218Judge(t *testing.T, o *ExitObserver, clk *clock.Fake, m managed, price string, seq uint64) error {
	t.Helper()
	now := clk.Now()
	cycle := ExitCycle{}
	return o.judge(context.Background(), m, observedQuote{Price: price, FetchedAt: now.UTC(), Source: "a218-test",
		leaseAnchor: clock.LeaseAnchor(clk)}, cycleObservation{at: now.UTC(), sequence: seq}, &cycle)
}

func a218LastEvent(t *testing.T, j *journal.Journal, positionID string) journal.ExitEvent {
	t.Helper()
	events, err := j.ExitEvents(context.Background(), positionID)
	if err != nil || len(events) == 0 {
		t.Fatalf("exit events: %+v err=%v", events, err)
	}
	return events[len(events)-1]
}

// 시험 6 — a150 floor 상향 주기 + 저장 보호선 아래 관측 → a150 하한 빠짐 · 같은 주기 손절 무장(지금은 한 주기 보류 — RED).
func TestA218BreachedStoredStopIsArmedInTheAdmittedFloorCycle(t *testing.T) {
	ctx := context.Background()
	j, p, _ := a218AdmittedFixture(t, "100", "90", "3", -1)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	m := a218WorkingState(t, o)
	if m.floorExpectedState == nil || m.state.Baseline != "95" {
		t.Fatalf("fixture: the admitted floor did not raise the judged baseline: baseline=%s fence=%v", m.state.Baseline, m.floorExpectedState != nil)
	}
	if err := a218Judge(t, o, clk, m, "89", 1); err != nil {
		t.Fatal(err)
	}
	if len(submit.requests) != 1 || submit.requests[0].Intent.Quantity != 2 {
		t.Fatalf("stop below the stored baseline 90 was not armed in the same cycle: requests=%+v", submit.requests)
	}
	if e := a218LastEvent(t, j, p.ID); e.ArmSuppressedReason == journal.ArmSuppressedFloorReconciliation {
		t.Fatalf("the breached stop was held for floor reconciliation: %+v", e)
	}
	state, err := j.ExitState(ctx, p.ID)
	if err != nil || state.Baseline != "90" || state.PendingAction != string(exitpolicy.ActionLadderStop) {
		t.Fatalf("judged state = %+v err=%v, want the stored baseline 90 judged without the floor and the stop pending", state, err)
	}
}

// 시험 6p — 6 과 같은데 pending 발의(부분익절)가 있음 → 같은 주기 정리 · 무장, 울타리 충돌 없음(r1 P1-1, 지금은 보류 — RED).
func TestA218BreachedStoredStopClearsThePendingProposalInTheSameCycle(t *testing.T) {
	ctx := context.Background()
	j, p, _ := a218AdmittedFixture(t, "100", "90", "3", -1)
	if err := j.RecordExitJudgement(ctx, journal.ExitJudgement{PositionID: p.ID, ObservedPrice: "100", HighWater: "100", Baseline: "90",
		RatchetLevel: journal.RatchetNone, ActiveRung: exitpolicy.NoRung,
		// 무장 뒤 제출 전에 멈춘 발의(intent 는 있고 attempt 는 없음) — 정리 갈래가 풀 수 있는 pending.
		Proposal: &journal.ExitProposal{Action: string(exitpolicy.ActionLadderPartial), Level: "0", IntentID: "a218-pending-partial"}}); err != nil {
		t.Fatal(err)
	}
	o, submit, clk := a218AdmittedObserver(t, j, p)
	m := a218WorkingState(t, o)
	if m.floorExpectedState == nil || m.state.PendingAction != string(exitpolicy.ActionLadderPartial) {
		t.Fatalf("fixture: want an admitted-floor cycle over a pending partial, got %+v", m.state)
	}
	if err := a218Judge(t, o, clk, m, "89", 1); err != nil {
		t.Fatalf("the breached stop met a fence conflict instead of being armed: %v", err)
	}
	if len(submit.requests) != 1 {
		t.Fatalf("stop below the stored baseline was not armed in the same cycle: requests=%d", len(submit.requests))
	}
	state, err := j.ExitState(ctx, p.ID)
	if err != nil || state.PendingAction != string(exitpolicy.ActionLadderStop) {
		t.Fatalf("pending = %q err=%v, want the partial cleared and the stop armed", state.PendingAction, err)
	}
}

// 시험 15 (다) — D4 로 a150 을 뺀 주기에도 표 교체 방어의 비교값은 a150 값: 「저장 보호선 90 < rung0 lock 94 ≤ admitted 95」 ·
// 관측가 89 < 90 → 같은 주기 손절 무장(저장 보호선과 비교하면 매 주기 거절돼 손절이 무장되지 않음 — r2 P3-1).
func TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped(t *testing.T) {
	j, p, _ := a218AdmittedFixture(t, "94", "90", "3", 0)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	m := a218WorkingState(t, o)
	if m.floorExpectedState == nil || m.state.Baseline != "95" || m.state.ActiveRung != 0 {
		t.Fatalf("fixture: want rung 0 under an admitted floor of 95, got %+v", m.state)
	}
	if err := a218Judge(t, o, clk, m, "89", 1); err != nil {
		t.Fatal(err)
	}
	if o.refused[p.ID] {
		t.Fatal("the rung-table defence refused the position in the cycle the admitted floor was dropped")
	}
	if len(submit.requests) != 1 {
		t.Fatalf("stop below the stored baseline was not armed in the same cycle: requests=%d", len(submit.requests))
	}
}

// 구현 리뷰 r1 P2-1 — D4 경계: 관측가 = 저장 보호선(90)은 「이미 깨짐」 이 아님(평가기와 같은 엄격 <) → a150 하한(95)을 남겨 기존대로
// 한 주기 floor reconciliation 보류, 다음 주기 커밋된 95 로 손절 무장. 등호에서 a150 을 빼면 90 은 돌파가 아니라 발의가 없고 a150 하한도
// 커밋되지 않아, 가격이 90 에 머무는 동안 admitted stop 손절이 매 주기 안 나감.
func TestA218ObservationAtTheStoredStopKeepsTheAdmittedFloor(t *testing.T) {
	ctx := context.Background()
	j, p, _ := a218AdmittedFixture(t, "100", "90", "3", -1)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	if err := a218Judge(t, o, clk, a218WorkingState(t, o), "90", 1); err != nil {
		t.Fatal(err)
	}
	if len(submit.requests) != 0 || a218LastEvent(t, j, p.ID).ArmSuppressedReason != journal.ArmSuppressedFloorReconciliation {
		t.Fatalf("observation at the stored stop: requests=%d, want the admitted floor held for one reconciliation cycle", len(submit.requests))
	}
	if state, err := j.ExitState(ctx, p.ID); err != nil || state.Baseline != "95" {
		t.Fatalf("baseline = %s err=%v, want the admitted floor 95 committed", state.Baseline, err)
	}
	clk.Advance(time.Second)
	if err := a218Judge(t, o, clk, a218WorkingState(t, o), "90", 2); err != nil {
		t.Fatal(err)
	}
	if len(submit.requests) != 1 {
		t.Fatalf("the committed admitted floor did not arm on the next cycle: requests=%d", len(submit.requests))
	}
}
