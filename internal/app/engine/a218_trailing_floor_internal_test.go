//go:build tossos_testseams

package engine

// a218 추적 하한 — 엔진 내부 단위 · a150 고정물 시험(design 「시험」 9 · 12 · 14 · 15 (가)(나) · 16 · 17 · 18 · 19 일부 · 22 · 1 구조).

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// a218Managed 는 판정 입력만 채운 managed 임(단위 시험 — 저널 없음).
func a218Managed(market, entry, highWater, baseline string) managed {
	return managed{
		position: journal.Position{ID: "a218-p", Market: market, Symbol: "005930", InstanceSeq: 1, Quantity: "10"},
		state: journal.ExitState{PositionID: "a218-p", EntryPrice: entry, InitialStop: "68000", HighWater: highWater,
			Baseline: baseline, LifecycleGeneration: 1},
	}
}

func a218BreakEven(t *testing.T, entry, quantity string, market costs.Market) string {
	t.Helper()
	be, err := costs.DefaultModel().BreakEvenSellPrice(entry, quantity, market)
	if err != nil {
		t.Fatal(err)
	}
	return be
}

func a218Quote(price string) observedQuote { return observedQuote{Price: price} }

// 시험 14 — 단조 property: 임의 관측열에서 보호선은 내려가지 않고, 하한이 선 주기의 보호선은 그 주기 관측가보다 낮음.
func TestA218FloorStaysBelowTheQuoteAndNeverFalls(t *testing.T) {
	o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}
	be := a218BreakEven(t, "70000", "10", costs.MarketKR)
	rng := rand.New(rand.NewSource(218))
	raisedSeen := 0
	for walk := 0; walk < 200; walk++ {
		m := a218Managed("kr", "70000", "70000", "68000")
		price := 70000.0
		for step := 0; step < 60; step++ {
			price *= 1 + (rng.Float64()-0.46)*0.02
			quote := strconv.Itoa(int(price))
			before := m.state.Baseline
			out := o.raiseTrailingFloor(m, a218Quote(quote), be)
			if out.trailing.raised {
				raisedSeen++
				if c, _ := riskcalc.CompareDecimal(out.state.Baseline, quote); c >= 0 {
					t.Fatalf("walk %d step %d: floor %s is not below the quote %s", walk, step, out.state.Baseline, quote)
				}
				if c, _ := riskcalc.CompareDecimal(out.state.Baseline, before); c <= 0 {
					t.Fatalf("walk %d step %d: a raise to %s does not exceed the baseline %s", walk, step, out.state.Baseline, before)
				}
				if out.floorExpectedState == nil || out.floorExpectedState.Baseline != before || !out.trailing.ownsFence ||
					out.trailing.fitBaseline != before {
					t.Fatalf("walk %d step %d: the raise did not fence the pre-raise row: %+v", walk, step, out.trailing)
				}
			} else if out.state.Baseline != before || out.floorExpectedState != nil {
				t.Fatalf("walk %d step %d: no raise but the judged input moved: %s → %s", walk, step, before, out.state.Baseline)
			}
			// 커밋 모형: 평가기는 max(이전, …) 로 보호선을 잇고 행의 고점은 watermark 를 따름(커밋된 값만 다음 주기 입력).
			if c, _ := riskcalc.CompareDecimal(out.state.Baseline, before); c < 0 {
				t.Fatalf("walk %d step %d: baseline fell %s → %s", walk, step, before, out.state.Baseline)
			}
			m.state.Baseline = out.state.Baseline
			if hw, _ := riskcalc.MaxDecimal(m.state.HighWater, quote); hw != "" {
				m.state.HighWater = hw
			}
		}
	}
	if raisedSeen == 0 {
		t.Fatal("the walks never armed the floor — the property was checked on an empty sample")
	}
}

// 시험 1(구조) · 16 · 17 — 토글 거짓 · 격리 재판정 주기에서는 판정 입력이 한 바이트도 안 바뀜(양성 대조군: 같은 입력의 KR · 토글 참은 오름).
// a219 design 시험 10 — US 경우는 뒤집힘: 같은 입력의 US 는 자기 본전(US 비용 모형)으로 오르고 눌림도 기록됨(이름은 gate ⑤ 키 보존으로 유지).
func TestA218OnlyAToggledKRJudgementTakesTheFloor(t *testing.T) {
	be := a218BreakEven(t, "70000", "10", costs.MarketKR)
	armed := a218Managed("kr", "70000", "72100", "68000")
	if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("72030"), be); out.state.Baseline != "70658" {
		t.Fatalf("positive control: baseline = %s, want 72100 × 0.98 = 70658", out.state.Baseline)
	}
	// 결정 ② — 하한(70658)이 관측가(70600) 이상이면 올리지 않음(켜는 첫 주기의 낡은 고점). 루프 수준에서는 돌파 발의 → D3 (a) 가
	// 같은 결과를 내 가려지므로(변이 M04 SURVIVED, 4.1) 함수 수준에서 직접 잼.
	if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70600"), be); !reflect.DeepEqual(out, armed) {
		t.Fatalf("a floor at or above the quote was applied: baseline %s", out.state.Baseline)
	}
	// 구현 리뷰 r1 P3-1 — 경계: 하한 = 관측가(72100 × 0.98 = 70658)도 「이상」 이라 올리지 않음.
	if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70658"), be); !reflect.DeepEqual(out, armed) {
		t.Fatalf("a floor equal to the quote was applied: baseline %s", out.state.Baseline)
	}
	reJudge := armed
	reJudge.reJudge = true
	us := armed
	us.position.Market = "us"
	for name, tc := range map[string]struct {
		on bool
		m  managed
	}{"toggle off": {false, armed}, "re-judgement": {true, reJudge}} {
		o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: tc.on}}
		if out := o.raiseTrailingFloor(tc.m, a218Quote("72030"), be); !reflect.DeepEqual(out, tc.m) {
			t.Errorf("%s: judged input moved: %+v", name, out.state)
		}
	}
	// a219 — US 본전 71486.34984833165(= 70000 × 1.01 / 0.989, 독립 계산 — r1 탐침과 같음) × 1.007 ≈ 71986.75 ≤ 고점 72100 이라 무장,
	// 하한 = max(본전, 70658) = 본전 < 관측가 72030.
	usBE := a218BreakEven(t, "70000", "10", costs.MarketUS)
	if usBE != "71486.34984833165" {
		t.Fatalf("US break-even = %s, want 71486.34984833165", usBE)
	}
	if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(us, a218Quote("72030"), usBE); out.state.Baseline != usBE || !out.trailing.raised {
		t.Fatalf("a219: the US position did not take its break-even floor: baseline %s", out.state.Baseline)
	}
	at := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	if marks := givebackMarksFor(us, a218Quote("70600"), usBE, at); len(marks) != 4 {
		t.Fatalf("a219: US marks at 2.08%% give-back = %+v, want 50 · 100 · 150 · 200 bp", marks)
	}
	if marks := givebackMarksFor(armed, a218Quote("70600"), "", at); len(marks) != 4 {
		t.Fatalf("positive control: KR marks at 2.08%% give-back = %+v, want 50 · 100 · 150 · 200 bp", marks)
	}
}

// 시험 16 — 본전 계산 실패 → OFF 와 같은 거절(하한은 본전이 있을 때만 — judge B6 뒤).
func TestA218AnUnpricedBreakEvenIsRefusedAsBefore(t *testing.T) {
	j, p, _ := a218AdmittedFixture(t, "100", "95", "3", -1)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	o.opts.TrailingFloor = true
	m := a218WorkingState(t, o)
	m.position.Quantity = "0"
	if err := a218Judge(t, o, clk, m, "103", 1); err != nil {
		t.Fatal(err)
	}
	state, err := j.ExitState(context.Background(), p.ID)
	if !o.refused[p.ID] || err != nil || state.SnapshotStatus != journal.SnapshotStatusSeed || len(submit.requests) != 0 {
		t.Fatalf("refused=%v state=%+v err=%v requests=%d", o.refused[p.ID], state, err, len(submit.requests))
	}
}

// 시험 15 (가)(나) — 표 교체 방어의 비교값은 a218 하한 전 값(a150 이 올렸으면 그 값).
func TestA218FitCheckComparesThePreFloorValue(t *testing.T) {
	t.Run("a218 only: lock above the stored baseline stays refused under the floor", func(t *testing.T) {
		// 저장 95 < rung1 lock 101.2 ≤ 하한 101.92(104 × 0.98) — 하한과 비교하면 표 교체를 놓침.
		j, p, _ := a218AdmittedFixture(t, "100", "95", "3", 1)
		o, _, clk := a218AdmittedObserver(t, j, p)
		o.opts.TrailingFloor = true
		m := a218WorkingState(t, o)
		if m.floorExpectedState != nil {
			t.Fatal("fixture: the admitted floor must not raise a 95 baseline")
		}
		if err := a218Judge(t, o, clk, m, "104", 1); err != nil {
			t.Fatal(err)
		}
		if state, _ := j.ExitState(context.Background(), p.ID); !o.refused[p.ID] || state.HighWater != "100" {
			t.Fatalf("a swapped rung table was judged under the floor: refused=%v hw=%s", o.refused[p.ID], state.HighWater)
		}
	})
	t.Run("a150 and a218: compare against the admitted value", func(t *testing.T) {
		// 진입 94, 저장 90, admitted 95, 하한 97.02(99 × 0.98). rung0 lock 94 ≤ 95 → 판정, rung1 lock 95.128 > 95 → 거절.
		for _, tc := range []struct {
			rung    int
			refused bool
		}{{0, false}, {1, true}} {
			j, p, _ := a218AdmittedFixture(t, "94", "90", "3", tc.rung)
			o, _, clk := a218AdmittedObserver(t, j, p)
			o.opts.TrailingFloor = true
			m := a218WorkingState(t, o)
			if m.state.Baseline != "95" {
				t.Fatalf("fixture: admitted floor not applied: %s", m.state.Baseline)
			}
			if err := a218Judge(t, o, clk, m, "99", 1); err != nil {
				t.Fatal(err)
			}
			if o.refused[p.ID] != tc.refused {
				t.Fatalf("rung %d: refused = %v, want %v (comparison value must be the admitted 95)", tc.rung, o.refused[p.ID], tc.refused)
			}
		}
	})
}

// 시험 18 — D3 되돌림은 a218 이 바꾼 것만: a150 + a218 같은 주기에 rung 승격 발의 → a150 값 · 울타리는 남아 기존 a150 보류 그대로.
func TestA218RevertKeepsTheAdmittedFloorAndItsFence(t *testing.T) {
	ctx := context.Background()
	j, p, _ := a218AdmittedFixture(t, "100", "90", "10", -1)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	o.opts.TrailingFloor = true
	m := a218WorkingState(t, o)
	if m.state.Baseline != "95" || m.floorExpectedState == nil {
		t.Fatalf("fixture: %+v", m.state)
	}
	// 103 = +3.0%: HYBRID_50 rung1 부분익절 발의(10 주의 25% = 2 주), 하한 100.94 > 95 — a218 은 빠지고 a150 은 남음.
	if err := a218Judge(t, o, clk, m, "103", 1); err != nil {
		t.Fatal(err)
	}
	state, err := j.ExitState(ctx, p.ID)
	if err != nil || state.Baseline != "101.2" || state.ActiveRung != 1 || len(submit.requests) != 0 {
		t.Fatalf("state=%+v requests=%d err=%v, want the a150 cycle unchanged by a218 (rung lock 101.2, floor reconciliation)", state, len(submit.requests), err)
	}
	if e := a218LastEvent(t, j, p.ID); e.ArmSuppressedReason != journal.ArmSuppressedFloorReconciliation {
		t.Fatalf("the a150 fence was dropped with the a218 floor: %+v", e)
	}
}

// 시험 12 — 엔진 진입 strategy protection 포지션: 하한이 적용되고 다음 주기에도 protection 일치 검사(baseline 미비교)를 통과함.
func TestA218EngineEntryProtectionStaysMatchedAfterTheFloor(t *testing.T) {
	ctx := context.Background()
	j, p, campaign, _ := a150ExitFixture(t)
	o, _, clk := a218AdmittedObserver(t, j, p)
	o.opts.TrailingFloor = true
	m := a218WorkingState(t, o)
	if m.state.PolicyKind != journal.ExitPolicyRatchet || m.floorExpectedState != nil {
		t.Fatalf("fixture: want the admitted RATCHET exit without a floor raise, got %+v", m.state)
	}
	quote := "101.5"
	if err := a218Judge(t, o, clk, m, quote, 1); err != nil {
		t.Fatal(err)
	}
	be := a218BreakEven(t, m.state.EntryPrice, p.Quantity, costs.MarketKR)
	state, err := j.ExitState(ctx, p.ID)
	if c, _ := riskcalc.CompareDecimal(state.Baseline, be); err != nil || c != 0 {
		t.Fatalf("baseline = %s err=%v, want the cost-inclusive break-even %s", state.Baseline, err, be)
	}
	cycle := ExitCycle{}
	if _, err := o.workingSet(ctx, &cycle); err != nil || cycle.Err != nil || len(o.protectionAlerts) != 0 {
		t.Fatalf("protection latch after the floor: cycle=%+v alerts=%+v err=%v", cycle, o.protectionAlerts, err)
	}
	if c, err := j.PositionCampaign(ctx, campaign); err != nil || c.EntryBlocked {
		t.Fatalf("campaign blocked after the floor: %+v err=%v", c, err)
	}
}

// 시험 9 — a150 floor 상향 + 새 a150 하한 때문에만 생긴 돌파 → 한 주기 보류, 다음 주기 무장(토글 참에서도 기존 동작).
func TestA218AdmittedOnlyBreachStillWaitsOneCycle(t *testing.T) {
	j, p, _ := a218AdmittedFixture(t, "100", "90", "3", -1)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	o.opts.TrailingFloor = true
	if err := a218Judge(t, o, clk, a218WorkingState(t, o), "94", 1); err != nil {
		t.Fatal(err)
	}
	if len(submit.requests) != 0 || a218LastEvent(t, j, p.ID).ArmSuppressedReason != journal.ArmSuppressedFloorReconciliation {
		t.Fatalf("the admitted-floor-only breach was not held one cycle: requests=%d", len(submit.requests))
	}
	clk.Advance(time.Second)
	if err := a218Judge(t, o, clk, a218WorkingState(t, o), "94", 2); err != nil {
		t.Fatal(err)
	}
	if len(submit.requests) != 1 {
		t.Fatalf("the committed admitted floor did not arm on the next cycle: requests=%d", len(submit.requests))
	}
}

// 시험 22 — 하한 주기에 행이 바뀌면 ErrExitObservationConflict · 아무것도 안 씀(울타리, 기존 동작 유지).
func TestA218FloorCycleMeetsTheFenceWhenTheRowMoved(t *testing.T) {
	ctx := context.Background()
	j, p, _, _ := a150ExitFixture(t)
	o, submit, clk := a218AdmittedObserver(t, j, p)
	o.opts.TrailingFloor = true
	stale := a218WorkingState(t, o)
	if err := j.RecordExitJudgement(ctx, journal.ExitJudgement{PositionID: p.ID, ObservedPrice: "101", HighWater: "101", Baseline: "96",
		RatchetLevel: journal.RatchetNone, ActiveRung: exitpolicy.NoRung}); err != nil {
		t.Fatal(err)
	}
	err := a218Judge(t, o, clk, stale, "101.5", 1)
	if !errors.Is(err, journal.ErrExitObservationConflict) {
		t.Fatalf("floor cycle over a moved row: %v", err)
	}
	state, _ := j.ExitState(ctx, p.ID)
	if state.HighWater != "101" || state.Baseline != "96" || len(submit.requests) != 0 || submit.unsettledCalls != 0 {
		t.Fatalf("the fenced floor cycle wrote: %+v", state)
	}
}

// 시험 19(단위) — 눌림 기록: 커밋 뒤에만 기억, 기억한 임계는 다시 쓰지 않음, 이번 주기 관리 목록 밖의 키는 지움, 실패는 로그 한 줄.
func TestA218GivebackMemoryIsCommittedOnlyAndPruned(t *testing.T) {
	ctx := context.Background()
	j, _, _, _ := a150ExitFixture(t)
	marks, err := journal.OpenGivebackMarks(ctx, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: true, GivebackMarks: marks,
		GivebackLog: obs.NewLogger(obs.LogOptions{Writer: &logs, JSON: true})}, clk: clock.NewFake(j.Now())}
	at := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	m := a218Managed("kr", "70000", "72100", "68000") // 70600 = 2.08% 눌림 → 50 · 100 · 150 · 200
	cycle := &givebackCycle{states: []managed{m}, judged: map[string]observedQuote{m.position.ID: a218Quote("70600")}, at: at}
	if err := marks.Close(); err != nil {
		t.Fatal(err)
	}
	o.recordGivebackMarks(ctx, cycle)
	if len(o.givebackMarked) != 0 || !strings.Contains(logs.String(), string(obs.EventExitGivebackMarkFailed)) {
		t.Fatalf("a failed write was remembered or not logged: memory=%d logs=%q", len(o.givebackMarked), logs.String())
	}
	if strings.Contains(logs.String(), "70600") || strings.Contains(logs.String(), "72100") {
		t.Fatalf("the failure line carries a price: %q", logs.String())
	}
	reopened, err := journal.OpenGivebackMarks(ctx, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	o.opts.GivebackMarks = reopened
	o.recordGivebackMarks(ctx, cycle)
	if len(o.givebackMarked) != 4 {
		t.Fatalf("memory = %d keys after a committed write, want 4", len(o.givebackMarked))
	}
	// 다시 쓰지 않음: 핸들을 닫아 두면 쓰기 시도는 곧 실패 줄 — 기억한 임계뿐이면 줄이 없어야 함.
	_ = reopened.Close()
	logs.Reset()
	o.recordGivebackMarks(ctx, cycle)
	if logs.Len() != 0 {
		t.Fatalf("remembered thresholds were written again: %q", logs.String())
	}
	other := a218Managed("kr", "70000", "70000", "68000")
	other.position.ID, other.state.PositionID = "a218-other", "a218-other"
	o.recordGivebackMarks(ctx, &givebackCycle{states: []managed{other}, judged: map[string]observedQuote{other.position.ID: a218Quote("70000")}, at: at})
	if len(o.givebackMarked) != 0 {
		t.Fatalf("keys of a position no longer managed were kept: %d", len(o.givebackMarked))
	}
}

// 시험 19(구조) · 구현 리뷰 r1 P3-4 — 눌림 기록은 ObserveOnce 의 맨 처음 등록한 defer 한 자리에서만 부름: 그래서 settleUnobserved ·
// 다른 주기 끝 defer(endExitOrderCycle · flushStrategyProtectionAlerts) 뒤 맨 마지막에 돎(판정 tx 밖).
func TestA218GivebackRecordingRunsAfterTheCycleSettles(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "recordGivebackMarks" {
					calls++
				}
			}
			return true
		})
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name.Name != "ObserveOnce" {
				continue
			}
			var defers []string
			for _, stmt := range fd.Body.List {
				if d, ok := stmt.(*ast.DeferStmt); ok {
					if sel, ok := d.Call.Fun.(*ast.SelectorExpr); ok {
						defers = append(defers, sel.Sel.Name)
					}
				}
			}
			if len(defers) < 3 || defers[0] != "recordGivebackMarks" {
				t.Fatalf("ObserveOnce defers = %v, want recordGivebackMarks registered first (so it runs last)", defers)
			}
		}
	}
	if calls != 1 {
		t.Fatalf("recordGivebackMarks is called %d time(s) in production files, want exactly one", calls)
	}
}

// 시험 19 · 구현 리뷰 r1 P3-2 — 판정에 안 들어간 포지션(시세 없음 · 만료)과 이번 판정이 거절된 포지션은 기록하지 않음.
// 닫힌 핸들로 「쓰기 시도 = 실패 줄」 을 계측기로 씀(양성 대조군: 판정된 포지션이면 줄이 남).
func TestA218GivebackMarksOnlyWhatWasJudged(t *testing.T) {
	ctx := context.Background()
	j, _, _, _ := a150ExitFixture(t)
	marks, err := journal.OpenGivebackMarks(ctx, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	_ = marks.Close()
	at := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	m := a218Managed("kr", "70000", "72100", "68000")
	for name, tc := range map[string]struct {
		judged, refused, attempt bool
	}{"not judged": {false, false, false}, "refused this cycle": {true, true, false}, "judged (control)": {true, false, true}} {
		var logs bytes.Buffer
		o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: true, GivebackMarks: marks,
			GivebackLog: obs.NewLogger(obs.LogOptions{Writer: &logs, JSON: true})}, refused: map[string]bool{m.position.ID: tc.refused},
			clk: clock.NewFake(at)}
		g := &givebackCycle{states: []managed{m}, judged: map[string]observedQuote{}, at: at}
		if tc.judged {
			g.judged[m.position.ID] = a218Quote("70600")
		}
		o.recordGivebackMarks(ctx, g)
		if attempted := strings.Contains(logs.String(), string(obs.EventExitGivebackMarkFailed)); attempted != tc.attempt {
			t.Errorf("%s: write attempted = %v, want %v", name, attempted, tc.attempt)
		}
	}
}

func a218CalledName(stmt ast.Stmt) string {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return ""
	}
	call, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return ""
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		return sel.Sel.Name
	}
	return ""
}

// gstack 리뷰 P3-1 — 실패 줄은 종류(class)를 싣고, 같은 종류가 이어지면 10 분에 한 줄(반복 횟수)로 묶임, 종류가 바뀌면 바로 한 줄.
func TestA218GivebackFailureLinesAreClassedAndBounded(t *testing.T) {
	ctx := context.Background()
	j, _, _, _ := a150ExitFixture(t)
	marks, err := journal.OpenGivebackMarks(ctx, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	_ = marks.Close()
	var logs bytes.Buffer
	clk := clock.NewFake(j.Now())
	o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: true, GivebackMarks: marks,
		GivebackLog: obs.NewLogger(obs.LogOptions{Writer: &logs, JSON: true})}, clk: clk}
	m := a218Managed("kr", "70000", "72100", "68000")
	g := &givebackCycle{states: []managed{m}, judged: map[string]observedQuote{m.position.ID: a218Quote("70600")}, at: clk.Now()}
	lines := func() []string { return strings.Split(strings.TrimSpace(logs.String()), "\n") }
	for i := 0; i < 50; i++ { // 영구 실패 50 주기(약 4 분) — 줄은 처음 하나
		o.recordGivebackMarks(ctx, g)
		clk.Advance(5 * time.Second)
	}
	if got := lines(); len(got) != 1 || !strings.Contains(got[0], `"class":"io"`) {
		t.Fatalf("50 identical failures wrote %d line(s): %q, want one io line", len(got), got)
	}
	clk.Advance(givebackRepeatEvery)
	o.recordGivebackMarks(ctx, g)
	if got := lines(); len(got) != 2 || !strings.Contains(got[1], `"repeats":50`) {
		t.Fatalf("after the repeat interval: %q, want one count line with repeats 50", got)
	}
	o.opts.GivebackMarks = &journal.GivebackMarks{} // 종류가 바뀜(패닉) → 바로 한 줄
	o.recordGivebackMarks(ctx, g)
	if got := lines(); len(got) != 3 || !strings.Contains(got[2], `"class":"panic"`) {
		t.Fatalf("a new failure class: %q, want a panic line", got)
	}
	for _, line := range lines() {
		if strings.Contains(line, "70600") || strings.Contains(line, "72100") {
			t.Fatalf("a failure line carries a price: %s", line)
		}
	}
}
