//go:build tossos_testseams

package engine

// a219 US 추적 하한 — 함수 수준 · 눌림 기록 경로 시험(design 「시험」 1 · 2 · 3 · 4 · 6 · 7 · 8 · 9 · 11 · 12 의 함수 수준 몫).
// 본전 리터럴은 Go 비용 모형 · ScaledPrice 를 부르지 않는 독립 계산(analysis/tdd/be.py)에서 오고, 모형 출력과 양성 대조함(r1 P3-1 · P3-9).

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

const (
	a219InBE100     = "102.12335692618807"    // US 진입 100 · 1 주(DefaultModel)
	a219InMargin100 = "102.83822042467138649" // = 본전 × 1.007
	a219InBelow100  = "102.83822042467138648" // 경계 바로 아래
	a219InBE200     = "204.24671385237613"    // US 진입 200 · 1 주
	a219InBESub     = "0.5231779575328614"    // US 진입 0.5123 · 1000 주
	a219InMarginSub = "0.5268402032355914298"
	a219InBelowSub  = "0.5268402032355914297"
	a219InBECent    = "23.947927199191103" // US 진입 23.45 · 3 주
	a219InMarginCnt = "24.115562689585440721"
	a219InBelowCnt  = "24.115562689585440720"
)

var a219InAt = time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)

// a219InUS 는 US managed 임(수량 · 기호만 a218Managed 와 다름).
func a219InUS(id, entry, quantity, highWater, baseline string) managed {
	m := a218Managed("us", entry, highWater, baseline)
	m.position.ID, m.state.PositionID = id, id
	m.position.Symbol, m.position.Quantity = "AAPL", quantity
	return m
}

func a219InBreakEven(t *testing.T, entry, quantity, want string) string {
	t.Helper()
	if got := a218BreakEven(t, entry, quantity, costs.MarketUS); got != want {
		t.Fatalf("US break-even of %s × %s = %s, want the independent literal %s", entry, quantity, got, want)
	}
	return want
}

func a219InOn() *ExitObserver { return &ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}} }

// 시험 1 · 2 · 7 — US 무장 경계(본전 × 1.007, 경계 포함)를 세 가격대(일반 · 1 달러 미만 · 센트)에서: 바로 아래는 하한 · 기록 없음
// (관측가 > 본전이어도), 정확히 경계면 하한 = 본전 · 눌림 50 bp 한 행.
func TestA219USArmsOnlyFromTheBreakEvenMargin(t *testing.T) {
	for _, tc := range []struct {
		name, entry, qty, be, below, margin, baseline, quote string
	}{
		{"dollar", "100", "1", a219InBE100, a219InBelow100, a219InMargin100, "80", "102.3"},
		{"sub-dollar", "0.5123", "1000", a219InBESub, a219InBelowSub, a219InMarginSub, "0.4", "0.5241"},
		{"cents", "23.45", "3", a219InBECent, a219InBelowCnt, a219InMarginCnt, "20", "23.99"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			be := a219InBreakEven(t, tc.entry, tc.qty, tc.be)
			// 관측가는 본전 위 · 경계 고점에서 0.5 % 이상 · 1.0 % 미만 눌림(무장되면 50 bp 한 행).
			below := a219InUS("a219-p", tc.entry, tc.qty, tc.below, tc.baseline)
			if out := a219InOn().raiseTrailingFloor(below, a218Quote(tc.quote), be); !reflect.DeepEqual(out, below) {
				t.Fatalf("below the margin: judged input moved to %s", out.state.Baseline)
			}
			if marks := givebackMarksFor(below, a218Quote(tc.quote), be, a219InAt); len(marks) != 0 {
				t.Fatalf("below the margin: marks %+v", marks)
			}
			at := a219InUS("a219-p", tc.entry, tc.qty, tc.margin, tc.baseline)
			out := a219InOn().raiseTrailingFloor(at, a218Quote(tc.quote), be)
			if !out.trailing.raised || out.state.Baseline != tc.be {
				t.Fatalf("at the margin: baseline = %s raised=%v, want the break-even %s", out.state.Baseline, out.trailing.raised, tc.be)
			}
			marks := givebackMarksFor(at, a218Quote(tc.quote), be, a219InAt)
			if len(marks) != 1 || marks[0].ThresholdBP != 50 || marks[0].HighWater != tc.margin {
				t.Fatalf("at the margin: marks = %+v, want one 50 bp mark under the high water %s", marks, tc.margin)
			}
		})
	}
}

// r1 P3-2 — US 는 진입가 × 1.012 도 요구함: 본전이 진입가보다 낮은 모형(낮은 요율)이면 그 항이 무장을 정함. 빈 본전은 미무장(r2 P3-1).
func TestA219USStillNeedsTheEntryTrigger(t *testing.T) {
	m := a219InUS("a219-p", "100", "1", "101.1", "80")
	// 본전 99(가상 — 낮은 요율 모형): 101.1 ≥ 99 × 1.007 = 99.693 이지만 101.1 < 100 × 1.012 = 101.2.
	if _, armed, err := trailingFloorWatermark(m, a218Quote("101"), "99", clock.MarketUS); err != nil || armed {
		t.Fatalf("below the entry trigger: armed=%v err=%v, want unarmed", armed, err)
	}
	m.state.HighWater = "101.2"
	if wm, armed, err := trailingFloorWatermark(m, a218Quote("101"), "99", clock.MarketUS); err != nil || !armed || wm != "101.2" {
		t.Fatalf("at the entry trigger with a low break-even: wm=%s armed=%v err=%v, want armed", wm, armed, err)
	}
	if _, armed, _ := trailingFloorWatermark(m, a218Quote("101"), "", clock.MarketUS); armed {
		t.Fatal("an empty US break-even armed the floor")
	}
	if marks := givebackMarksFor(a219InUS("a219-p", "100", "1", "110", "80"), a218Quote("100"), "", a219InAt); len(marks) != 0 {
		t.Fatalf("an empty US break-even was marked: %+v", marks)
	}
}

// 시험 3 · 4 · 12 — US 무장 뒤: 고점 × 0.98 추적, 하한 ≥ 관측가면 무동작(경계 = 포함), 배포 순간(관측가가 본전 바로 위)은 하한 = 본전.
func TestA219USFloorTracksAndStaysUnderTheQuote(t *testing.T) {
	be := a219InBreakEven(t, "100", "1", a219InBE100)
	for _, tc := range []struct {
		name, highWater, quote, want string
	}{
		{"tracks the high water", "110", "108", "107.8"},
		{"break-even band", "104", "103.9", a219InBE100},
		{"deployment moment", "103.5", "102.124", a219InBE100},
		{"ratchet breakeven stage still raises", "104.5", "104.5", "102.41"},
	} {
		m := a219InUS("a219-p", "100", "1", tc.highWater, "80")
		if out := a219InOn().raiseTrailingFloor(m, a218Quote(tc.quote), be); out.state.Baseline != tc.want || !out.trailing.raised {
			t.Errorf("%s: baseline = %s raised=%v, want %s", tc.name, out.state.Baseline, out.trailing.raised, tc.want)
		}
	}
	for _, quote := range []string{"107.8", "107.5"} {
		m := a219InUS("a219-p", "100", "1", "110", "80")
		if out := a219InOn().raiseTrailingFloor(m, a218Quote(quote), be); !reflect.DeepEqual(out, m) {
			t.Errorf("floor 107.8 at or above the quote %s was applied: %s", quote, out.state.Baseline)
		}
	}
	// 센트 · 1 달러 미만 고점 추적(시험 7): 25.5 × 0.98 = 24.99, 0.55 × 0.98 = 0.539.
	for _, tc := range []struct{ entry, qty, be, hw, quote, want string }{
		{"23.45", "3", a219InBECent, "25.5", "25.2", "24.99"},
		{"0.5123", "1000", a219InBESub, "0.55", "0.545", "0.539"},
	} {
		be := a219InBreakEven(t, tc.entry, tc.qty, tc.be)
		if out := a219InOn().raiseTrailingFloor(a219InUS("a219-p", tc.entry, tc.qty, tc.hw, "0.1"), a218Quote(tc.quote), be); out.state.Baseline != tc.want {
			t.Errorf("entry %s: baseline = %s, want %s", tc.entry, out.state.Baseline, tc.want)
		}
	}
}

// 시험 9 — 토글 거짓 · 격리 재판정 주기의 US: 판정 입력 무변 · 눌림 기록 시도 0.
func TestA219OffAndReJudgementLeaveUSUntouched(t *testing.T) {
	be := a219InBreakEven(t, "100", "1", a219InBE100)
	armed := a219InUS("a219-p", "100", "1", "104", "80")
	if out := a219InOn().raiseTrailingFloor(armed, a218Quote("103.9"), be); !out.trailing.raised {
		t.Fatal("positive control: the armed US position did not take the floor")
	}
	reJudge := armed
	reJudge.reJudge = true
	for name, tc := range map[string]struct {
		on bool
		m  managed
	}{"toggle off": {false, armed}, "re-judgement": {true, reJudge}} {
		o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: tc.on}}
		if out := o.raiseTrailingFloor(tc.m, a218Quote("103.9"), be); !reflect.DeepEqual(out, tc.m) {
			t.Errorf("%s: judged input moved: %s", name, out.state.Baseline)
		}
	}
	ctx := context.Background()
	j, _, _, _ := a150ExitFixture(t)
	marks, err := journal.OpenGivebackMarks(ctx, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = marks.Close() })
	o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: false, GivebackMarks: marks, Costs: costs.DefaultModel()}, clk: clock.NewFake(a219InAt)}
	o.recordGivebackMarks(ctx, &givebackCycle{states: []managed{armed}, judged: map[string]observedQuote{armed.position.ID: a218Quote("103")}, at: a219InAt})
	if len(o.givebackMarked) != 0 {
		t.Fatalf("toggle off recorded %d mark(s)", len(o.givebackMarked))
	}
}

// 시험 6 · 8 · 11 — 기록 경로: 한 주기 KR 1 · US 3. US 는 자기 본전으로만 무장(B 는 A 의 본전이면 무장됨), US 본전 계산 실패(C, 수량 0)는
// 그 포지션만 0 행, KR 은 본전을 계산하지 않음(D, 수량 "" — 본전이 실패할 입력으로도 4 행). 커밋된 기록만 메모리에 남으므로 메모리가 계측기.
func TestA219GivebackComputesEachUSBreakEvenOnly(t *testing.T) {
	a219InBreakEven(t, "100", "1", a219InBE100)
	a219InBreakEven(t, "200", "1", a219InBE200)
	ctx := context.Background()
	j, _, _, _ := a150ExitFixture(t)
	marks, err := journal.OpenGivebackMarks(ctx, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = marks.Close() })
	o := &ExitObserver{opts: ExitObserverOptions{TrailingFloor: true, GivebackMarks: marks, Costs: costs.DefaultModel()},
		clk: clock.NewFake(a219InAt), refused: map[string]bool{}}
	kr := a218Managed("kr", "70000", "72100", "68000") // 70600 = 2.08 % 눌림 → 4 행
	kr.position.ID, kr.state.PositionID, kr.position.Quantity = "a219-kr", "a219-kr", ""
	a := a219InUS("a219-us-a", "100", "1", a219InMargin100, "80") // 102.3 → 50 bp 한 행
	b := a219InUS("a219-us-b", "200", "1", "205.6", "160")        // 자기 경계 205.676… 아래 — A 의 본전이면 무장(0.535 % → 50 bp)
	c := a219InUS("a219-us-c", "100", "0", "110", "80")           // 본전 실패(수량 0) — 무장됐다면 4 행
	// 본전 실패 포지션 c 를 맨 앞에 둠 — 실패가 그 포지션만 건너뛰고(continue) 뒤 포지션 기록은 이어감을 못 박음(gstack P2-2, M13 continue → break).
	g := &givebackCycle{states: []managed{c, kr, a, b}, at: a219InAt, judged: map[string]observedQuote{
		kr.position.ID: a218Quote("70600"), a.position.ID: a218Quote("102.3"), b.position.ID: a218Quote("204.5"), c.position.ID: a218Quote("107"),
	}}
	o.recordGivebackMarks(ctx, g)
	count := map[string]int{}
	for key := range o.givebackMarked {
		count[key.position]++
	}
	want := map[string]int{"a219-kr": 4, "a219-us-a": 1}
	if !reflect.DeepEqual(count, want) {
		t.Fatalf("committed marks per position = %v, want %v", count, want)
	}
	if !o.givebackMarked[givebackKey{position: "a219-us-a", instance: 1, gen: 1, bp: 50}] {
		t.Fatalf("US A's 50 bp mark is missing: %v", o.givebackMarked)
	}
}

// 시험 8 — KR 무장은 US 여유 조건과 무관: 정확히 +1.200% 고점(KR 본전 × 1.007 ≈ 70843.9 보다 낮음)에서 무장 · 하한 = KR 본전,
// 본전 인자가 비어도(KR 기록 경로는 빈 값을 넘김) 무장.
func TestA219KRArmingIgnoresTheUSMargin(t *testing.T) {
	be := a218BreakEven(t, "70000", "10", costs.MarketKR)
	m := a218Managed("kr", "70000", "70840", "68000")
	if out := a219InOn().raiseTrailingFloor(m, a218Quote("70840"), be); !out.trailing.raised || out.state.Baseline != be {
		t.Fatalf("KR +1.200%%: baseline = %s raised=%v, want the KR break-even %s", out.state.Baseline, out.trailing.raised, be)
	}
	if wm, armed, err := trailingFloorWatermark(m, a218Quote("70840"), "", clock.MarketKR); err != nil || !armed || wm != "70840" {
		t.Fatalf("KR with an empty break-even: wm=%s armed=%v err=%v, want armed", wm, armed, err)
	}
	m.state.HighWater = "70839"
	if _, armed, err := trailingFloorWatermark(m, a218Quote("70839"), "", clock.MarketKR); err != nil || armed {
		t.Fatalf("KR one below +1.200%%: armed=%v err=%v", armed, err)
	}
}

// gstack P2-1 — US 진입 배율 경계(정확히 진입 × 1.012)에서도 본전 여유 검사를 거침: 기본 비용 모형 본전(≈ 102.12)이면 101.2 는 여유
// 102.838… 아래라 미무장 · 눌림 기록 0 행(M12 cmp < 0 → cmp <= 0 이면 여유 검사 없이 무장되고 100.6 은 0.59 % 눌림 50 bp 한 행).
func TestA219USEntryTriggerBoundaryStillNeedsTheBreakEvenMargin(t *testing.T) {
	be := a219InBreakEven(t, "100", "1", a219InBE100)
	m := a219InUS("a219-p", "100", "1", "101.2", "80")
	if wm, armed, err := trailingFloorWatermark(m, a218Quote("100.6"), be, clock.MarketUS); err != nil || armed || wm != "101.2" {
		t.Fatalf("US exactly at entry × 1.012: wm=%s armed=%v err=%v, want 101.2 unarmed (break-even margin %s)", wm, armed, err, a219InMargin100)
	}
	if marks := givebackMarksFor(m, a218Quote("100.6"), be, a219InAt); len(marks) != 0 {
		t.Fatalf("US exactly at entry × 1.012 was marked: %+v", marks)
	}
}
