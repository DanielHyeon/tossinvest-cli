package engine_test

// a226 — 외부 반대 매수 치우기(a197)와 눌림 기록(a218)의 로그 쓰기 패닉은 청산 관측 루프를 끝내지 않음(design 「시험」 1~8).
// 탐침(42f1b6116 추가 · ddc4494c5 삭제, 원문 analysis/probe.txt)의 (a)~(d) 를 정식 시험으로 옮김. 탐침 (e)(a090 같은 싱크 — 범위 밖)는 스위트에서 뺌 —
// 원문은 openspec/changes/a226-a197-stage-survives-a-panicking-log-sink/analysis/probe.txt.
// 실제 저널 · 진짜 Guardian · 가짜 시세 · 가짜 제출자 · 패닉 싱크(newExitHarness). 가격 · 수량은 전부 합성 값.

import (
	"context"
	"encoding/json"
	"errors"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

// --- 고정물 ---------------------------------------------------------------------

// a226Sink 는 쓰기 시도를 모두 세고, panicLeft 가 0 이 아니면 match 를 담은 줄의 쓰기에서 패닉하는 싱크임.
// panicLeft > 0 이면 그 횟수만(한 번만 패닉하는 싱크), < 0 이면 계속 패닉함. 기존 a129Sink 는 패닉 검사가 기록 앞이라 시도를 못 셈(design r1 P3-5).
type a226Sink struct {
	mu        sync.Mutex
	attempts  []string
	written   []string
	panicLeft int
	match     string
}

func (s *a226Sink) Write(p []byte) (int, error) {
	s.mu.Lock()
	line := string(p)
	s.attempts = append(s.attempts, line)
	if s.panicLeft != 0 && strings.Contains(line, s.match) {
		if s.panicLeft > 0 {
			s.panicLeft--
		}
		s.mu.Unlock()
		panic("a226: the log sink panicked")
	}
	s.written = append(s.written, line)
	s.mu.Unlock()
	return len(p), nil
}

// arm 은 시도 · 쓰인 줄 기록을 비우고 패닉 횟수(n: 양수 = 그 횟수, 음수 = 계속)와 대상 줄(match, 빈 값 = 모든 줄)을 정함.
func (s *a226Sink) arm(n int, match string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts, s.written, s.panicLeft, s.match = nil, nil, n, match
}

// count 는 attempts(쓰기 시도) 또는 written(쓰인 줄) 중 subs 를 모두 담은 줄을 셈.
func (s *a226Sink) count(attempts bool, subs ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	lines := s.written
	if attempts {
		lines = s.attempts
	}
	n := 0
	for _, l := range lines {
		all := true
		for _, sub := range subs {
			all = all && strings.Contains(l, sub)
		}
		if all {
			n++
		}
	}
	return n
}

// writtenLines 는 쓰인 줄을 JSON 으로 풂(문구 · 필드 단언용).
func (s *a226Sink) writtenLines(t *testing.T, subs ...string) []map[string]any {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]any
	for _, l := range s.written {
		keep := true
		for _, sub := range subs {
			keep = keep && strings.Contains(l, sub)
		}
		if !keep {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("log line %q: %v", l, err)
		}
		out = append(out, m)
	}
	return out
}

// a226Pager 는 a197 단계의 미체결 목록 판독기임 — err 이면 판독 실패, panics 면 패닉, 아니면 빈 목록.
type a226Pager struct {
	calls  int
	err    error
	panics bool
}

func (p *a226Pager) OrdersPageRaw(context.Context, execgw.OrderQuery, string) (execgw.OrderPage, error) {
	p.calls++
	if p.panics {
		panic("a226: the open-order reader panicked")
	}
	return execgw.OrderPage{}, p.err
}

// a226Contained 는 fn(한 관측 주기)을 돌리고 ObserveOnce 밖으로 나온 패닉 값을 돌려줌(nil = 주기 안에서 거둬짐).
// 패닉이 나오면 그 순간의 스택에서 엔진 · obs 프레임만 골라 남김 — 어느 처리기가 다시 패닉했는지의 증거.
func a226Contained(t *testing.T, fn func()) (escaped any) {
	t.Helper()
	defer func() {
		if escaped = recover(); escaped != nil {
			var frames []string
			for _, line := range strings.Split(string(debug.Stack()), "\n") {
				if strings.Contains(line, "internal/app/engine.") || strings.Contains(line, "internal/obs.") ||
					strings.Contains(line, "a226Sink") || strings.Contains(line, "a129Sink") {
					frames = append(frames, strings.TrimSpace(line))
				}
			}
			t.Logf("escaped panic stack (engine · obs frames, innermost first):\n\t%s", strings.Join(frames, "\n\t"))
		}
	}()
	fn()
	return nil
}

const (
	a226Stage   = `"stage":"a197_external_buy"`
	a226Handler = "the external-buy stage panicked and was contained; nothing more is attempted this cycle"
	a226Gb      = `"event":"exit.giveback_mark_failed"`
)

// a226A197Line 은 a197 단계의 줄 하나(호출 자리 · 갈래 · 문구)와 그 줄을 쓰게 하는 판독기임.
type a226A197Line struct {
	name   string
	pager  func() *a226Pager // nil 반환 = 판독기를 달지 않음(handleExternalBuy 의 판독기 없음 갈래)
	level  string
	detail string
}

var a226A197Lines = []a226A197Line{
	{"read failure (warn)", func() *a226Pager { return &a226Pager{err: errors.New("a226: the open-order list could not be read")} },
		"WARN", "the open-order list could not be read completely; nothing is cancelled this cycle"},
	{"no reader (warn)", func() *a226Pager { return nil },
		"WARN", "no open-order reader is wired; the external-buy stage cannot read and cancels nothing"},
	{"empty list (event)", func() *a226Pager { return &a226Pager{} },
		"INFO", "the open-order list holds no external buy left to cancel"},
}

// a226A197Setup 은 a197 토글을 켜고 ExitOrderLog 를 sink 로 단 하네스에서 005930 포지션을 열고(싱크 정상),
// 그 보호 손절이 반대 미체결 사유로 확정 거절되게 함 — 다음 주기 끝에 a197 단계가 줄을 씀.
func a226A197Setup(t *testing.T, sink *a226Sink, pager *a226Pager) *a225Fixture {
	t.Helper()
	f := a225Setup(t, nil, false, func(o *engine.ExitObserverOptions) {
		o.ExternalBuyCancel = true
		if pager != nil {
			o.OpenOrders = pager
		}
		o.ExitOrderLog = obs.NewLogger(obs.LogOptions{Writer: sink, JSON: true, Clock: o.Clock})
	})
	f.open(a225Sym)
	f.broker.reason = map[string]execgw.ReasonCode{a225Sym: execgw.ReasonOppositePendingOrder}
	return f
}

// a226A197Cycle 은 손절선 아래 시세로 한 주기를 돌려 패닉 값을 돌려줌. 그 주기에 손절이 실제로 나갔다가 반대 미체결로 거절됐는지
// (= a197 대기열이 열렸는지) 먼저 확인함(양성 대조 — 안 열리면 나머지 단언은 아무것도 재지 않음).
func a226A197Cycle(t *testing.T, f *a225Fixture) any {
	t.Helper()
	before, rejected := len(f.broker.places), f.broker.rejected
	escaped := a226Contained(t, func() {
		f.clk.Advance(5 * time.Second)
		f.quote(a225Sym, 67900)
		f.observe()
	})
	if got := len(f.broker.places) - before; got != 1 || f.broker.rejected-rejected != 1 {
		t.Fatalf("places this cycle = %d rejected = %d, want the stop placed once and refused (the a197 queue must open)",
			got, f.broker.rejected-rejected)
	}
	return escaped
}

// a226A129Written 은 쓰인 a129 주문 줄(origin exit · a197 단계 줄이 아님) 수임.
func a226A129Written(s *a226Sink) int {
	return s.count(false, `"origin":"exit"`) - s.count(false, `"origin":"exit"`, a226Stage)
}

// --- 시험 1 · 2 · 8: a197 단계 ------------------------------------------------------------

// 시험 1 — handleExternalBuy 의 판독 실패 줄 · 판독기 없음 줄 · 빈 목록 줄(Event 갈래), 두 모드(design r2 P2-1).
func TestA226TheA197StageLineSurvivesAPanickingSink(t *testing.T) {
	for _, line := range a226A197Lines {
		t.Run(line.name+"/sink keeps panicking", func(t *testing.T) {
			// (가) 계속 패닉하는 싱크 → 줄 쓰기 패닉도 runExternalBuyStage 처리기 줄 쓰기 패닉도 ObserveOnce 밖으로 안 나감(탐침 (a)(b) 승계).
			sink := &a226Sink{}
			f := a226A197Setup(t, sink, line.pager())
			sink.arm(-1, "")
			escaped := a226A197Cycle(t, f)
			if sink.count(true, a226Stage) == 0 {
				t.Fatalf("no a197 line was attempted on the refused cycle — the case measures nothing")
			}
			if escaped != nil {
				t.Fatalf("panic escaped ObserveOnce from the a197 stage (%s): %v", line.name, escaped)
			}
		})
		t.Run(line.name+"/sink panics once", func(t *testing.T) {
			sink := &a226Sink{}
			f := a226A197Setup(t, sink, line.pager())
			sink.arm(1, a226Stage)
			if escaped := a226A197Cycle(t, f); escaped != nil {
				t.Fatalf("panic escaped ObserveOnce: %v", escaped)
			}
			// (나) 그 주기 a197 줄 쓰기 시도 1 회 · 처리기 줄 없음 = 쓰기 회수가 받았고 단계 회수가 받지 않음(M2 · M9 를 잡음).
			if a, h := sink.count(true, a226Stage), sink.count(true, a226Handler); a != 1 || h != 0 {
				t.Errorf("a197 line attempts = %d handler-line attempts = %d, want 1 and 0 (the write's own recover must take the panic)", a, h)
			}
			// (다) 같은 주기에 a197 뒤에 쓰이는 a129 거절 줄 1 개가 쓰임(넓은 회수 · 일찍 돌아가는 주기 끝을 잡음).
			if got := a226A129Written(sink); got != 1 {
				t.Errorf("a129 order lines written this cycle = %d, want 1", got)
			}
			// (라) 다음 주기에 그 포지션의 보호 손절이 다시 제출됨.
			before := len(f.broker.places)
			if escaped := a226Contained(t, func() {
				f.clk.Advance(5 * time.Second)
				f.quote(a225Sym, 67900)
				f.observe()
			}); escaped != nil {
				t.Fatalf("panic escaped ObserveOnce on the next cycle: %v", escaped)
			}
			if got := len(f.broker.places) - before; got != 1 {
				t.Errorf("next-cycle places = %d, want the protective stop submitted again", got)
			}
		})
	}
}

// 시험 2 — 단계 안에서 판독기가 패닉 + 싱크도 계속 패닉 → runExternalBuyStage 처리기 줄 쓰기가 회수됨(패닉 미유출).
func TestA226TheA197HandlerLineSurvivesAPanickingSink(t *testing.T) {
	sink := &a226Sink{}
	pager := &a226Pager{panics: true}
	f := a226A197Setup(t, sink, pager)
	sink.arm(-1, "")
	escaped := a226A197Cycle(t, f)
	if pager.calls != 1 || sink.count(true, a226Handler) != 1 {
		t.Fatalf("reader calls = %d handler-line attempts = %d, want 1 and 1 (the handler must have run)", pager.calls, sink.count(true, a226Handler))
	}
	if escaped != nil {
		t.Fatalf("panic escaped ObserveOnce from the a197 stage handler: %v", escaped)
	}
}

// 시험 8 — 다른 패닉은 삼키지 않음: 싱크 정상 + 판독기 패닉 → 처리기 줄이 종전 문구로 쓰이고, 단계 밖 동작(같은 주기 a129 줄 ·
// 다음 주기 손절 재제출)은 종전과 같음(M7 — 회수를 단계 본문으로 넓히면 처리기 줄이 사라짐).
func TestA226AReaderPanicIsStillContainedByTheStageHandler(t *testing.T) {
	sink := &a226Sink{}
	pager := &a226Pager{panics: true}
	f := a226A197Setup(t, sink, pager)
	sink.arm(0, "")
	if escaped := a226A197Cycle(t, f); escaped != nil {
		t.Fatalf("panic escaped ObserveOnce: %v", escaped)
	}
	lines := sink.writtenLines(t, a226Stage)
	if pager.calls != 1 || len(lines) != 1 || lines[0]["detail"] != a226Handler || lines[0]["level"] != "WARN" ||
		lines[0]["event"] != string(obs.EventExitLiquidationDelayed) || lines[0]["symbol"] != a225Sym {
		t.Fatalf("reader calls = %d a197 lines = %v, want one warn handler line %q", pager.calls, lines, a226Handler)
	}
	if got := a226A129Written(sink); got != 1 {
		t.Errorf("a129 order lines written this cycle = %d, want 1", got)
	}
	before := len(f.broker.places)
	f.clk.Advance(5 * time.Second)
	f.quote(a225Sym, 67900)
	f.observe()
	if got := len(f.broker.places) - before; got != 1 {
		t.Errorf("next-cycle places = %d, want the protective stop submitted again", got)
	}
}

// --- 시험 3 · 4 · 5: a218 눌림 기록 -------------------------------------------------------

// a226GivebackSetup 은 토글을 켠 a218 하네스(GivebackLog = sink)에서 005930 을 열고 무장(고점 72500 — 기록 0 · 줄 0)함.
func a226GivebackSetup(t *testing.T, sink *a226Sink, handle func(string) *journal.GivebackMarks) (*exitHarness, journal.Position) {
	t.Helper()
	h := a218Harness(t, true, func(o *engine.ExitObserverOptions) {
		o.GivebackMarks = handle(o.Journal.Path())
		o.GivebackLog = obs.NewLogger(obs.LogOptions{Writer: sink, JSON: true, Clock: o.Clock})
	})
	p := h.entry("005930", "10", "70000", "60000", "70000")
	if c := a218Cycle(t, h, "005930", 72500); c.Err != nil {
		t.Fatalf("arming cycle: %v", c.Err)
	}
	if n := sink.count(true, a226Gb); n != 0 {
		t.Fatalf("arming cycle attempted %d give-back line(s), want 0", n)
	}
	return h, p
}

func a226ClosedMarks(t *testing.T) func(string) *journal.GivebackMarks {
	return func(path string) *journal.GivebackMarks {
		marks := a218OpenMarks(t)(path)
		_ = marks.Close()
		return marks
	}
}

func a226EmptyMarks(string) *journal.GivebackMarks { return &journal.GivebackMarks{} }

// a226GivebackCycle 은 after 만큼 더 기다린 뒤 0.5% 첫 통과 시세(72100)로 한 주기를 돌려 패닉 값을 돌려줌 — 매 주기 기록 시도 → 실패.
func a226GivebackCycle(t *testing.T, h *exitHarness, after time.Duration) any {
	t.Helper()
	return a226Contained(t, func() {
		h.clk.Advance(after)
		if c := a218Cycle(t, h, "005930", 72100); c.Err != nil {
			t.Errorf("the give-back failure reached the cycle: %v", c.Err)
		}
	})
}

// a226Unmoved 는 다음 주기의 판정이 실패가 없을 때와 같은지 잼(고점 72500 · 기준선 71050 — TestA218GivebackFailureDoesNotTouchTheJudgement 와 같은 값).
func a226Unmoved(t *testing.T, h *exitHarness, p journal.Position) {
	t.Helper()
	if escaped := a226Contained(t, func() {
		if c := a218Cycle(t, h, "005930", 71900); c.Err != nil {
			t.Errorf("next cycle: %v", c.Err)
		}
	}); escaped != nil {
		t.Fatalf("panic escaped ObserveOnce on the next cycle: %v", escaped)
	}
	if s := h.state(p.ID); s.HighWater != "72500" || s.Baseline != "71050" {
		t.Fatalf("judgement moved by the failure: %+v", s)
	}
}

// 시험 3 — 기록 실패(닫힌 핸들) + 계속 패닉하는 싱크 → 미유출(recordGivebackMarks 본문 → B1 → recordGivebackMarks 처리기 → B1 재패닉 사슬), 다음 주기 판정 그대로.
func TestA226AFailedGivebackRecordLineSurvivesAPanickingSink(t *testing.T) {
	sink := &a226Sink{}
	h, p := a226GivebackSetup(t, sink, a226ClosedMarks(t))
	sink.arm(-1, "")
	escaped := a226GivebackCycle(t, h, 0)
	if sink.count(true, a226Gb, `"class":"io"`) != 1 {
		t.Fatalf("io failure-line attempts = %d, want 1 (the failed record must have tried its line)", sink.count(true, a226Gb, `"class":"io"`))
	}
	if escaped != nil {
		t.Fatalf("panic escaped ObserveOnce from the a218 failure line: %v", escaped)
	}
	a226Unmoved(t, h, p)
}

// 시험 4 — 기록 중 패닉(빈 핸들) + 계속 패닉하는 싱크 → 미유출(recordGivebackMarks 처리기 → B1), 다음 주기 판정 그대로.
func TestA226APanickingGivebackRecordHandlerLineSurvivesAPanickingSink(t *testing.T) {
	sink := &a226Sink{}
	h, p := a226GivebackSetup(t, sink, a226EmptyMarks)
	sink.arm(-1, "")
	escaped := a226GivebackCycle(t, h, 0)
	if sink.count(true, a226Gb, `"class":"panic"`) != 1 {
		t.Fatalf("panic-class line attempts = %d, want 1 (the record handler must have run)", sink.count(true, a226Gb, `"class":"panic"`))
	}
	if escaped != nil {
		t.Fatalf("panic escaped ObserveOnce from the a218 record handler: %v", escaped)
	}
	a226Unmoved(t, h, p)
}

// a226ToRepeatLine 은 닫힌 핸들로 첫 실패 줄(io) 뒤 61 초 간격으로 9 주기(549 초, 반복 간격 10 분 안 — 줄 0)를 돌리고,
// 반복 줄이 나갈 주기(첫 줄 뒤 610 초)의 바로 앞에서 멈춤. 각 주기는 실패 하나(repeats +1).
func a226ToRepeatLine(t *testing.T, h *exitHarness, sink *a226Sink) {
	t.Helper()
	if escaped := a226GivebackCycle(t, h, 0); escaped != nil {
		t.Fatalf("first failure: %v", escaped)
	}
	for i := 0; i < 9; i++ {
		if escaped := a226GivebackCycle(t, h, time.Minute); escaped != nil {
			t.Fatalf("failure %d: %v", i+2, escaped)
		}
	}
	if got := sink.count(false, a226Gb); got != 1 {
		t.Fatalf("give-back lines before the repeat interval = %d, want only the first io line", got)
	}
}

// 시험 5 — 같은 종류 실패가 반복 간격을 넘긴 반복 줄(B2), 두 모드(design r2 P2-1).
func TestA226TheGivebackRepeatLineSurvivesAPanickingSink(t *testing.T) {
	t.Run("sink keeps panicking", func(t *testing.T) {
		// (가) 계속 패닉 → 미유출(B2 → recordGivebackMarks 처리기 → B1 재패닉 사슬).
		sink := &a226Sink{}
		h, _ := a226GivebackSetup(t, sink, a226ClosedMarks(t))
		a226ToRepeatLine(t, h, sink)
		sink.arm(-1, "")
		escaped := a226GivebackCycle(t, h, time.Minute)
		if sink.count(true, a226Gb, `"repeats":`) != 1 {
			t.Fatalf("repeat-line attempts = %d, want 1 (the interval must have passed)", sink.count(true, a226Gb, `"repeats":`))
		}
		if escaped != nil {
			t.Fatalf("panic escaped ObserveOnce from the a218 repeat line: %v", escaped)
		}
	})
	t.Run("sink panics once then recovers", func(t *testing.T) {
		// (나) 한 번만 패닉 → 회복 뒤 같은 실패를 이어 가면 반복 간격 안에는 새 줄 0, 간격 뒤에는 회수 시점부터 센 repeats 한 줄(M4 · M5 · M5′).
		sink := &a226Sink{}
		h, _ := a226GivebackSetup(t, sink, a226ClosedMarks(t))
		a226ToRepeatLine(t, h, sink)
		sink.arm(1, a226Gb)
		if escaped := a226GivebackCycle(t, h, time.Minute); escaped != nil {
			t.Fatalf("panic escaped ObserveOnce: %v", escaped)
		}
		if got := sink.count(true, a226Gb, `"repeats":`); got != 1 {
			t.Fatalf("repeat-line attempts = %d, want 1 (the interval must have passed)", got)
		}
		for i := 0; i < 9; i++ { // 회수 뒤 549 초 — 간격 안
			if escaped := a226GivebackCycle(t, h, time.Minute); escaped != nil {
				t.Fatalf("panic escaped ObserveOnce after the sink recovered: %v", escaped)
			}
		}
		if got := sink.count(false, a226Gb); got != 0 {
			t.Fatalf("give-back lines written from the recovered repeat line through the interval = %d (%v), want 0",
				got, sink.writtenLines(t, a226Gb))
		}
		if escaped := a226GivebackCycle(t, h, time.Minute); escaped != nil { // 회수 뒤 610 초
			t.Fatalf("panic escaped ObserveOnce: %v", escaped)
		}
		lines := sink.writtenLines(t, a226Gb)
		if len(lines) != 1 || lines[0]["class"] != "io" || lines[0]["repeats"] != float64(10) {
			t.Fatalf("lines after the interval = %v, want one io repeat line counting the 10 failures since the recovered line", lines)
		}
	})
}

// --- 시험 6: 양성 대조 — 싱크가 정상이면 1~5 의 각 줄이 종전 문구 · 필드로 한 번씩 쓰임(M6) -------------------------------

func TestA226WithAHealthySinkEveryLineIsWrittenAsBefore(t *testing.T) {
	for _, line := range a226A197Lines {
		t.Run("a197 "+line.name, func(t *testing.T) {
			sink := &a226Sink{}
			f := a226A197Setup(t, sink, line.pager())
			sink.arm(0, "")
			if escaped := a226A197Cycle(t, f); escaped != nil {
				t.Fatalf("panic escaped ObserveOnce: %v", escaped)
			}
			got := sink.writtenLines(t, a226Stage)
			if len(got) != 1 || got[0]["detail"] != line.detail || got[0]["level"] != line.level ||
				got[0]["event"] != string(obs.EventExitLiquidationDelayed) || got[0]["origin"] != "exit" ||
				got[0]["symbol"] != a225Sym || got[0]["position_id"] == nil {
				t.Fatalf("a197 lines = %v, want one %s line %q", got, line.level, line.detail)
			}
		})
	}
	a218 := func(t *testing.T, got []map[string]any, class string, repeats any, detail string) {
		t.Helper()
		if len(got) != 1 || got[0]["class"] != class || got[0]["repeats"] != repeats || got[0]["detail"] != detail ||
			got[0]["level"] != "WARN" || got[0]["severity"] != "normal" {
			t.Fatalf("give-back lines = %v, want one warn %s line (repeats %v) %q", got, class, repeats, detail)
		}
	}
	const first = "recording give-back marks failed; retried on the next cycle"
	t.Run("a218 record failure (B1 io)", func(t *testing.T) {
		sink := &a226Sink{}
		h, _ := a226GivebackSetup(t, sink, a226ClosedMarks(t))
		a226GivebackCycle(t, h, 0)
		a218(t, sink.writtenLines(t, a226Gb), "io", nil, first)
	})
	t.Run("a218 record panic handler (B1 panic)", func(t *testing.T) {
		sink := &a226Sink{}
		h, _ := a226GivebackSetup(t, sink, a226EmptyMarks)
		a226GivebackCycle(t, h, 0)
		a218(t, sink.writtenLines(t, a226Gb), "panic", nil, first)
	})
	t.Run("a218 repeat line (B2)", func(t *testing.T) {
		sink := &a226Sink{}
		h, _ := a226GivebackSetup(t, sink, a226ClosedMarks(t))
		a226ToRepeatLine(t, h, sink)
		sink.arm(0, "")
		a226GivebackCycle(t, h, time.Minute)
		a218(t, sink.writtenLines(t, a226Gb), "io", float64(10),
			"the same give-back record failure continues; counted since the previous line")
	})
}

// --- 시험 7: 대조 — a129 주문 줄 · a225 판독 실패 줄은 종전대로 회수(탐침 (d) 승계) ---------------------------------------
// 각 갈래는 먼저 패닉 없는 싱크로 그 줄이 그 주기에 실제로 쓰이는지 잼(양성 대조).

func TestA226ControlsA129AndA225LinesAreContained(t *testing.T) {
	for _, panics := range []bool{false, true} {
		mode := "line written (positive control)"
		if panics {
			mode = "panicking sink"
		}
		t.Run("a129 refused-order line (a197 toggle off)/"+mode, func(t *testing.T) {
			f := a225Setup(t, nil, true, nil)
			f.open(a225Sym)
			f.broker.reason = map[string]execgw.ReasonCode{a225Sym: execgw.ReasonOppositePendingOrder}
			f.sink.mu.Lock()
			f.sink.panics = panics
			f.sink.mu.Unlock()
			before := len(f.broker.places)
			escaped := a226Contained(t, func() {
				f.clk.Advance(5 * time.Second)
				f.quote(a225Sym, 67900)
				f.observe()
			})
			if got := len(f.broker.places) - before; got != 1 || f.broker.rejected != 1 {
				t.Fatalf("places = %d rejected = %d, want the refused stop whose order line is queued", got, f.broker.rejected)
			}
			if !panics {
				if !strings.Contains(f.sink.String(), `"origin":"exit"`) || !strings.Contains(f.sink.String(), `"symbol":"`+a225Sym+`"`) {
					t.Fatalf("no a129 order line was written on the refused cycle: %q", f.sink.String())
				}
				return
			}
			if escaped != nil {
				t.Fatalf("panic escaped ObserveOnce from the a129 order line: %v", escaped)
			}
		})
		t.Run("a225 sellable read-failure line/"+mode, func(t *testing.T) {
			reader := &a225Reader{err: errors.New("a226: sellable read failed")}
			f := a225Setup(t, reader, true, nil)
			f.open(a225Sym)
			f.sink.mu.Lock()
			f.sink.panics = panics
			f.sink.mu.Unlock()
			escaped := a226Contained(t, func() {
				f.clk.Advance(5 * time.Second)
				f.quote(a225Sym, 67900)
				f.observe()
			})
			if len(reader.calls) != 1 {
				t.Fatalf("sellable reads = %d, want 1 (the a225 stage must have run and written its line)", len(reader.calls))
			}
			if !panics {
				if got := f.lines("a225_sellable_read_failed"); got != 1 {
					t.Fatalf("a225 read-failed lines = %d, want 1", got)
				}
				return
			}
			if escaped != nil {
				t.Fatalf("panic escaped ObserveOnce from the a225 line: %v", escaped)
			}
		})
	}
}
