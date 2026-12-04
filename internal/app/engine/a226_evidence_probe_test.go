package engine_test

// a226_evidence_probe_test.go 는 a226 의 증거 전용 탐침임(생산 코드 무변, base c7fec3694).
// 기대(「쓰기 대상이 패닉해도 그 패닉이 ObserveOnce 밖으로 안 나감」)를 단언함 — 지금은 (a) · (b) · (c) · (e) 가 FAIL, (d) 대조와
// 양성 대조 갈래가 PASS. 수리 구현이 FAIL 갈래를 GREEN 으로 뒤집거나 정식 시험으로 옮기고 이 파일을 정리함(이 파일이 남아 있는 동안
// 이 브랜치의 engine 패키지 시험은 빨감 — 의도된 RED).
// 원문 출력은 openspec/changes/a226-a197-stage-survives-a-panicking-log-sink/analysis/probe.txt.
//
// 재는 것:
//   - (a) a197 단계가 미체결 목록 판독 실패 줄(warn)을 쓰는 주기 — 줄 쓰기 패닉 → 단계 recover 처리기의 줄 쓰기가 다시 패닉.
//   - (b) a197 단계의 다른 줄 — 판독기 없음(warn) · 빈 목록(event).
//   - (c) a218 눌림 기록 실패 처리기 — 토글 참, 기록 실패(닫힌 핸들 · 빈 핸들 패닉) + 패닉하는 GivebackLog.
//   - (d) 대조 — 같은 패닉 싱크에서 a129 주문 줄(a197 토글 꺼짐)과 a225 판독 실패 줄은 주기 안에서 거둬짐.
//   - (e) 범위 확인 — 처리기 밖, 같은 생산 싱크를 받는 a090 UnobservedLog 의 무보호 쓰기(settleUnobserved → logUnobserved).

import (
	"context"
	"errors"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

// a226Pager 는 a197 단계의 미체결 목록 판독기임 — err 이면 판독 실패, 아니면 빈 목록.
type a226Pager struct {
	calls int
	err   error
}

func (p *a226Pager) OrdersPageRaw(context.Context, execgw.OrderQuery, string) (execgw.OrderPage, error) {
	p.calls++
	return execgw.OrderPage{}, p.err
}

// a226Contained 는 fn(한 관측 주기)을 돌리고 ObserveOnce 밖으로 나온 패닉 값을 돌려줌(nil = 주기 안에서 거둬짐).
// 패닉이 나오면 그 순간의 스택(패닉 중 defer 는 패닉 지점 위에서 돎)에서 엔진 · obs 프레임만 골라 남김 — 어느 처리기가 다시 패닉했는지의 증거.
func a226Contained(t *testing.T, fn func()) (escaped any) {
	t.Helper()
	defer func() {
		if escaped = recover(); escaped != nil {
			var frames []string
			for _, line := range strings.Split(string(debug.Stack()), "\n") {
				if strings.Contains(line, "internal/app/engine.") || strings.Contains(line, "internal/obs.") ||
					strings.Contains(line, "internal/redact.") || strings.Contains(line, "a129Sink") {
					frames = append(frames, strings.TrimSpace(line))
				}
			}
			t.Logf("escaped panic stack (engine · obs · redact frames, innermost first):\n\t%s", strings.Join(frames, "\n\t"))
		}
	}()
	fn()
	return nil
}

// a226A197Cycle 은 a197 토글을 켠 하네스에서 005930 보호 손절을 반대 미체결 사유로 확정 거절시키고(대기열에 넣음),
// 싱크를 패닉으로 바꾼 뒤 그 주기를 돌림 — 주기 끝 a197 단계가 줄을 씀. 패닉 값과 그 주기 a197 판독 수를 돌려줌.
func a226A197Cycle(t *testing.T, openOrders execgw.OrderPager, pagerCalls func() int) any {
	t.Helper()
	f := a225Setup(t, nil, true, func(o *engine.ExitObserverOptions) {
		o.ExternalBuyCancel = true
		if openOrders != nil {
			o.OpenOrders = openOrders
		}
	})
	f.open(a225Sym)
	f.broker.reason = map[string]execgw.ReasonCode{a225Sym: execgw.ReasonOppositePendingOrder}
	f.sink.panics = true
	before := len(f.broker.places)
	escaped := a226Contained(t, func() {
		f.clk.Advance(5 * time.Second)
		f.quote(a225Sym, 67900)
		f.observe()
	})
	// 양성 대조: 그 주기에 손절이 실제로 나갔다가 반대 미체결로 거절됐는지(=a197 대기열이 열렸는지) 먼저 확인.
	if got := len(f.broker.places) - before; got != 1 || f.broker.rejected != 1 {
		t.Fatalf("places this cycle = %d rejected = %d, want the stop placed once and refused (the a197 queue must open)", got, f.broker.rejected)
	}
	if pagerCalls != nil {
		t.Logf("a197 open-order reads this cycle = %d", pagerCalls())
	}
	return escaped
}

// (a) 판독 실패 줄(a197_external_opposite_buy.go L163 warn).
func TestA226EvidenceA197ReadFailureLineWithAPanickingSink(t *testing.T) {
	pager := &a226Pager{err: errors.New("a226: the open-order list could not be read")}
	if escaped := a226A197Cycle(t, pager, func() int { return pager.calls }); escaped != nil {
		t.Fatalf("panic escaped ObserveOnce from the a197 stage (read-failure line): %v", escaped)
	}
}

// (b) 단계의 다른 줄 — 판독기 없음(L155 warn) · 빈 목록(L172 event).
func TestA226EvidenceA197OtherLinesWithAPanickingSink(t *testing.T) {
	t.Run("no open-order reader (L155 warn)", func(t *testing.T) {
		if escaped := a226A197Cycle(t, nil, nil); escaped != nil {
			t.Fatalf("panic escaped ObserveOnce from the a197 stage (no-reader line): %v", escaped)
		}
	})
	t.Run("empty open-order list (L172 event)", func(t *testing.T) {
		pager := &a226Pager{}
		if escaped := a226A197Cycle(t, pager, func() int { return pager.calls }); escaped != nil {
			t.Fatalf("panic escaped ObserveOnce from the a197 stage (nothing-to-cancel line): %v", escaped)
		}
	})
}

// (c) a218 눌림 기록 실패 처리기 — 토글 참 + 패닉하는 GivebackLog, 두 주기 모양(기록 실패 · 기록 중 패닉). a226 범위 포함(사용자 결정 2026-12-05) — 정식 RED 후보.
func TestA226EvidenceA218GivebackFailureWithAPanickingSink(t *testing.T) {
	for name, handle := range map[string]func(string) *journal.GivebackMarks{
		// 기록 실패 주기(닫힌 핸들): Record 오류 → L121 givebackFailed("io") 의 Warn(L145)이 패닉 → recover(L77) → 처리기 L79
		// givebackFailed("panic") 의 Warn(L145)이 다시 패닉.
		"record fails (closed handle) + panicking sink": func(path string) *journal.GivebackMarks {
			marks := a218OpenMarks(t)(path)
			_ = marks.Close()
			return marks
		},
		// 기록 중 패닉 주기(빈 핸들): Record 자체가 패닉 → recover(L77) → 처리기 L79 givebackFailed("panic") 의 Warn(L145)이 패닉.
		"record panics (empty handle) then givebackFailed panics": func(string) *journal.GivebackMarks { return &journal.GivebackMarks{} },
	} {
		t.Run(name, func(t *testing.T) {
			sink := &a129Sink{}
			h := a218Harness(t, true, func(o *engine.ExitObserverOptions) {
				o.GivebackMarks = handle(o.Journal.Path())
				o.GivebackLog = obs.NewLogger(obs.LogOptions{Writer: sink, JSON: true})
			})
			h.entry("005930", "10", "70000", "60000", "70000")
			// 무장(고점 72500) — 이 주기는 눌림이 없어 기록 0 · 줄 0.
			if c := a218Cycle(t, h, "005930", 72500); c.Err != nil {
				t.Fatalf("arming cycle: %v", c.Err)
			}
			sink.panics = true
			escaped := a226Contained(t, func() { a218Cycle(t, h, "005930", 72100) }) // 0.5% 첫 통과 → 기록 시도 → 실패
			if escaped != nil {
				t.Fatalf("panic escaped ObserveOnce from the a218 give-back record handler: %v", escaped)
			}
		})
	}
}

// (d) 대조 — 같은 패닉 싱크에서 a129 주문 줄과 a225 판독 실패 줄은 주기 안에서 거둬짐(지금 PASS).
// 각 갈래는 먼저 패닉 없는 싱크로 그 줄이 그 주기에 실제로 쓰이는지 잼(양성 대조) — 안 쓰이면 패닉 갈래의 PASS 는 아무것도 재지 않음.
func TestA226EvidenceControlsA129AndA225LinesAreContained(t *testing.T) {
	for _, panics := range []bool{false, true} {
		mode := "line written (positive control)"
		if panics {
			mode = "panicking sink"
		}
		t.Run("a129 refused-order line (a197 toggle off)/"+mode, func(t *testing.T) {
			f := a225Setup(t, nil, true, nil)
			f.open(a225Sym)
			f.broker.reason = map[string]execgw.ReasonCode{a225Sym: execgw.ReasonOppositePendingOrder}
			f.sink.panics = panics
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
			f.sink.panics = panics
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

// (e) 범위 확인 — a197 · a218 처리기 밖, 같은 생산 싱크(engine.go 의 logger 하나)를 받는 a090 UnobservedLog 의 무보호 쓰기
// (exit_unobserved.go logUnobserved L318 · L321, settleUnobserved 가 ObserveOnce 본문 L565 · L625 에서 직접 부름 — defer 아님).
// 형제는 판정되고 대상만 시세가 없는 첫 주기가 연속 시작 줄을 씀(양성 대조 갈래가 줄이 실제로 쓰이는지 먼저 잼).
func TestA226EvidenceSameSinkA090UnobservedLine(t *testing.T) {
	for _, panics := range []bool{false, true} {
		name := "control: the line is written"
		if panics {
			name = "panicking sink"
		}
		t.Run(name, func(t *testing.T) {
			sink := &a129Sink{}
			h := newExitHarness(t, func(o *engine.ExitObserverOptions) {
				o.UnobservedLog = obs.NewLogger(obs.LogOptions{Writer: sink, JSON: true, Clock: o.Clock})
			})
			h.entry("000001", "10", "70000", "68000", "70000")
			h.entry("005930", "10", "70000", "68000", "70000")
			h.clk.Advance(time.Second)
			h.quote("000001", 70100)
			h.quote("005930", 70100)
			h.observe() // 둘 다 판정(줄 없음)
			if sink.String() != "" {
				t.Fatalf("unexpected unobserved line on a judged cycle: %s", sink.String())
			}
			delete(h.prices.last, "005930") // 다음 주기 005930 만 시세 없음 → 미관측 연속 시작 줄(a090 R2 와 같은 모양 — 전 종목 실패는 포지션 줄이 없음)
			sink.panics = panics
			escaped := a226Contained(t, func() {
				h.clk.Advance(5 * time.Second)
				h.observe()
			})
			if !panics {
				// 양성 대조: 이 주기에 a090 줄이 실제로 쓰임(안 쓰이면 패닉 갈래는 아무것도 재지 않음).
				if !strings.Contains(sink.String(), string(obs.EventExitPositionUnobserved)) {
					t.Fatalf("no unobserved line was written on the failed-quote cycle: %q", sink.String())
				}
				return
			}
			if escaped != nil {
				t.Fatalf("panic escaped ObserveOnce from the a090 unobserved line: %v", escaped)
			}
		})
	}
}
