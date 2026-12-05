package engine_test

// a218 design 시험 1 · D7 — 추적 하한 토글이 거짓(영값)이면 판정 · 발의 · 기존 표 행이 편집 전 HEAD 와 같음.
//
// 골든(testdata/a218_off_golden.txt)은 편집 전 HEAD(base bad2ba5f5 와 같은 Go 소스)에서 A218_WRITE_GOLDEN=1 로 이 시험을 돌려 만들었음
// (analysis/tdd/red.txt). 이 파일은 a218 의 새 기호를 쓰지 않아 HEAD 에서 그대로 컴파일됨 — 그래서 골든은 「a218 이전 코드의 출력」 임.
// 시나리오마다 하한이 켜졌다면 보호선이 올랐을 관측(+1.2% 이상 · 고점 뒤 눌림)을 넣어, OFF 가 그 길을 안 탔음을 바이트로 잼.
// a150 admitted floor 가 있는 경우(D4 — 토글 무관 수리)는 시험 6 · 6p 가 따로 고정함.
//
// a221 갱신 — 골든 한 줄(S1-ladder c5, 이유 하나 — 취소 주기 손절): c5 에 익절 매도를 취소하고 가짜 제출자가 그 종결 스냅숏을 같이
// 기록하므로 치움 뒤 재판정이 같은 주기에 손절(STOP_LOSS_LADDER 10@70600)을 냄 — proposed 0→1 · events 7→8 · pending · places 가 바뀜.
// 나머지 열둘 줄 바이트 동일. A218_WRITE_GOLDEN=1 로 a221 작업 트리에서 다시 쓰고 diff 가 그 한 줄뿐임을 확인함(a221 review.md 계약 갱신 표).

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

const a218GoldenPath = "testdata/a218_off_golden.txt"

// a218Dump 는 한 주기 뒤의 판정 결과를 한 줄로 적음 — 행 상태 · 주기 집계 · 주문 · 이벤트(마지막 행의 행동 · 보류 사유 · 보호선).
func a218Dump(t *testing.T, h *exitHarness, label string, positionID string, quote float64, cycle string) string {
	t.Helper()
	s := h.state(positionID)
	events, err := h.journal.ExitEvents(context.Background(), positionID)
	if err != nil {
		t.Fatal(err)
	}
	last := journal.ExitEvent{}
	if len(events) > 0 {
		last = events[len(events)-1]
	}
	places := make([]string, 0, len(h.submit.places))
	for _, p := range h.submit.places {
		places = append(places, fmt.Sprintf("%s:%v@%v", p.Intent.Symbol, p.Intent.Quantity, p.Intent.Price))
	}
	return fmt.Sprintf("%s q=%v %s | baseline=%s hw=%s level=%s rung=%d pending=%s/%s taken=%s status=%s completed=%v | events=%d last=%s/%s/%s | places=[%s] cancels=%d",
		label, quote, cycle, s.Baseline, s.HighWater, s.RatchetLevel, s.ActiveRung, s.PendingAction, s.PendingLevel,
		s.TakenRatioTotal, s.SnapshotStatus, s.Completed, len(events), last.Action, last.ArmSuppressedReason, last.BaselineAfter,
		strings.Join(places, ","), len(h.submit.cancels))
}

func a218RunScenario(t *testing.T, h *exitHarness, label, symbol, positionID string, quotes []float64) []string {
	t.Helper()
	var out []string
	for i, q := range quotes {
		h.clk.Advance(time.Second)
		h.quote(symbol, q)
		c := h.observe()
		cycle := fmt.Sprintf("c%d judged=%d proposed=%d opened=%d err=%v", i+1, c.Judged, c.Proposed, c.Opened, c.Err != nil)
		out = append(out, a218Dump(t, h, label, positionID, q, cycle))
	}
	return out
}

// a218OffScenarios 는 토글을 건드리지 않은(영값) 관측자로 세 시나리오를 돌림 — LADDER(엔진 진입) · RATCHET(엔진 진입) · 편입 BALANCED.
func a218OffScenarios(t *testing.T) []string {
	t.Helper()
	var lines []string

	// S1 LADDER default_v1: +1.2% 정확히 · rung0(1.5%) · rung1(2.5%, 부분익절 발의) · 고점 · rung1 lock(70700) 아래 → 손절.
	h := newExitHarness(t, func(o *engine.ExitObserverOptions) {
		policy := exitpolicy.DefaultLadderPolicy()
		o.Ladder = &policy
	})
	p := h.entry("005930", "10", "70000", "68000", "70000")
	if _, err := h.journal.OpenExitState(context.Background(), journal.ExitStateSeed{PositionID: p.ID,
		PolicyKind: journal.ExitPolicyLadder, EntryPrice: "70000", InitialStop: "68000"}); err != nil {
		t.Fatal(err)
	}
	lines = append(lines, a218RunScenario(t, h, "S1-ladder", "005930", p.ID, []float64{70840, 71500, 72100, 72300, 70600})...)

	// S2 RATCHET(공통 정책 없음 = RATCHET 기본, R = 10000): +3.0% · +3.57% · 눌림 · 초기 손절 아래 → 손절.
	h = newExitHarness(t, nil)
	p = h.entry("000660", "10", "70000", "60000", "70000")
	lines = append(lines, a218RunScenario(t, h, "S2-ratchet", "000660", p.ID, []float64{72100, 72500, 71000, 59000})...)

	// S3 편입 BALANCED(기준가 = 편입 관측가 10000, 합성 손절 9500): +1.2% · +3.0%(rung1 부분익절) · 눌림 · 손절 아래.
	h = newExitHarness(t, nil)
	adopted := a217Adopt(t, h, exitpolicy.CommonLadderBalanced)
	lines = append(lines, a218RunScenario(t, h, "S3-adopted", a217Symbol, adopted.ID, []float64{10120, 10300, 10150, 9400})...)
	return lines
}

func TestA218OffJudgementsMatchTheHeadGolden(t *testing.T) {
	got := strings.Join(a218OffScenarios(t), "\n") + "\n"
	if os.Getenv("A218_WRITE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(a218GoldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(a218GoldenPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Skip("golden written — commit it from the HEAD run only")
	}
	want, err := os.ReadFile(a218GoldenPath)
	if err != nil {
		t.Fatalf("golden %s: %v (written only from the pre-edit HEAD run, see the file header)", a218GoldenPath, err)
	}
	if got != string(want) {
		t.Fatalf("toggle-off judgements moved from the pre-edit HEAD:\n--- got\n%s--- want\n%s", got, want)
	}
}
