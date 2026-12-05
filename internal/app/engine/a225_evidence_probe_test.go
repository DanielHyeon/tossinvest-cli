package engine_test

// a225_evidence_probe_test.go 는 a225 의 증거 전용 탐침임(생산 코드 무변). 지금(main c95e5c8dc) 동작을 그대로 단언함 —
// 수리 change 가 이 단언을 뒤집어 RED 로 씀. 원문 출력은 openspec/changes/a225-a-stop-does-not-oversell-working-sells/analysis/probe.txt.
//
// 재는 것:
//   - P1: 발의 없는 포지션(보유 10)에 다른 intent 의 접수 확정 매도 4 주가 작업 중일 때, 손절 판정이 그 매도를 취소하지 않고
//     ProjectedQuantity 10 주 전량을 제출함(작업 중 매도 합 14 > 보유 10). 작업 중 매도의 Source 는 판정에 쓰이지 않음 — 엔진 · flatten-all 둘 다 같음.
//   - P2(a225 수리 뒤 시험 9 로 뒤집음): 브로커가 보유 초과 매도를 거절하는 측정(verify-execution-capability measurements.md M29 · M30 · M33 — 작업 중 지정가 매도는
//     매도가능수량을 예약하고, 초과 매도는 422 insufficient-sellable-quantity)을 흉내 낸 제출자로 같은 모양을 여러 주기 돌림:
//     주기마다 10 주 제출 → 거절 → 발의 해제 → 다음 주기 재발의. 손절은 작업 중 매도가 남는 한 한 주도 나가지 않음.
//   - P3: 대조 — 같은 모양에서 보유 − 작업 중 매도(6 주)를 넘지 않는 제출이면 흉내 낸 브로커가 받음(제출자 자체의 대조군).

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

// a225RecordWorkingSell 은 같은 종목(005930)에 source 가 만든 접수 확정 지정가 매도를 원장에 남김(게이트웨이 기록 모양 그대로:
// Prepare → DISPATCH_STARTED → ACKED → CONFIRMED). intent 는 무장 발의와 무관함.
func a225RecordWorkingSell(t *testing.T, h *exitHarness, intentID, source string, quantity, price float64) string {
	t.Helper()
	ctx := context.Background()
	h.ids++
	attemptID := fmt.Sprintf("a-a225-%d", h.ids)
	orderID := fmt.Sprintf("O-a225-%d", h.ids)
	attempt, err := h.journal.Prepare(ctx, journal.PrepareRequest{
		Intent: journal.Intent{
			ID: intentID, Market: "kr", TradingDay: "2026-03-30", AccountRef: exitAccount,
			Symbol: "005930", Side: "SELL", OrderType: "LIMIT", TimeInForce: "DAY",
			Quantity: decimalText(quantity), Price: decimalText(price), Currency: "KRW",
			Source: source, Fingerprint: "fp-" + intentID,
		},
		Kind: journal.KindPlace, AttemptID: attemptID, AccountRef: exitAccount,
	})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	for _, step := range []func(context.Context) error{
		attempt.MarkDispatchStarted,
		func(ctx context.Context) error { return attempt.MarkAcked(ctx, orderID) },
		func(ctx context.Context) error {
			return attempt.Settle(ctx, journal.StateConfirmed, "broker_accepted", "")
		},
	} {
		if err := step(ctx); err != nil {
			t.Fatalf("driving %s: %v", attemptID, err)
		}
	}
	return orderID
}

// a225Broker 는 M29 · M30 · M33 의 측정만 흉내 냄: 매도가능 = 보유 − 원장의 작업 중 매도 합, 그것을 넘는 매도는 422
// insufficient-sellable-quantity 로 거절(게이트웨이가 남기는 기록 모양: FAILED_CONFIRMED · dispatch_rejected_by_broker).
// 넘지 않으면 기본 가짜 제출자가 접수함. 실제 브로커 호출 0.
type a225Broker struct {
	*fakeSubmitter
	h        *exitHarness
	t        *testing.T
	holdings float64
	rejected int
}

func (b *a225Broker) Place(ctx context.Context, req execgw.PlaceRequest) (execgw.Outcome, error) {
	live, err := b.h.journal.LiveOrdersForSymbol(ctx, exitAccount, "kr", req.Intent.Symbol)
	if err != nil {
		b.t.Fatalf("LiveOrdersForSymbol: %v", err)
	}
	working := 0.0
	for _, o := range live {
		if o.Side == "SELL" {
			q, err := strconv.ParseFloat(o.Quantity, 64)
			if err != nil {
				b.t.Fatalf("working quantity %q: %v", o.Quantity, err)
			}
			working += q
		}
	}
	if req.Intent.Side != "sell" || req.Intent.Quantity <= b.holdings-working {
		return b.fakeSubmitter.Place(ctx, req)
	}
	b.places = append(b.places, req)
	b.rejected++
	b.h.ids++
	attemptID := fmt.Sprintf("a-a225-rej-%d", b.h.ids)
	attempt, err := b.h.journal.Prepare(ctx, journal.PrepareRequest{
		Intent: journal.Intent{
			ID: req.IntentID, Market: "kr", TradingDay: "2026-03-30", AccountRef: exitAccount,
			Symbol: req.Intent.Symbol, Side: "SELL", OrderType: "LIMIT", TimeInForce: "DAY",
			Quantity: decimalText(req.Intent.Quantity), Price: decimalText(req.Intent.Price), Currency: "KRW",
			Source: "engine", Fingerprint: "fp-" + attemptID,
		},
		Kind: journal.KindPlace, AttemptID: attemptID, AccountRef: exitAccount,
	})
	if err != nil {
		b.t.Fatalf("Prepare: %v", err)
	}
	const detail = `official: API error 422: {"error":{"code":"insufficient-sellable-quantity","message":"주문수량이 일반매도가능수량을 초과하였습니다"}}`
	if err := attempt.MarkDispatchStarted(ctx); err != nil {
		b.t.Fatal(err)
	}
	if err := attempt.Settle(ctx, journal.StateFailedConfirmed, journal.ReasonDispatchRejected, detail); err != nil {
		b.t.Fatal(err)
	}
	return execgw.Outcome{IntentID: req.IntentID, AttemptID: attemptID, State: journal.StateFailedConfirmed,
		Reason: execgw.ReasonCode(journal.ReasonDispatchRejected), Detail: detail}, nil
}

func a225Placed(reqs []execgw.PlaceRequest) []string {
	var out []string
	for _, pl := range reqs {
		out = append(out, fmt.Sprintf("%s %s x%v", pl.Intent.Symbol, pl.Intent.Side, pl.Intent.Quantity))
	}
	return out
}

// P1 — 지금 동작: 발의 없는 손절은 다른 intent 의 작업 중 매도를 건너뛰고 보유 전량을 제출함(Source 무관).
func TestA225EvidenceP1StopSubmitsFullOverAWorkingSell(t *testing.T) {
	for _, source := range []string{"engine", "flatten-all"} {
		t.Run(source, func(t *testing.T) {
			reader := &a225Reader{value: 6} // a225 수리 뒤 확장: 접수된 손절 경로는 매도가능 판독 0(design 시험 1 짝)
			h := a218Harness(t, false, func(o *engine.ExitObserverOptions) { o.Sellable = reader })
			reader.h = h
			p := h.entry("005930", "10", "70000", "68000", "70000")
			h.clk.Advance(time.Second)
			h.quote("005930", 70100)
			if c := h.observe(); c.Err != nil {
				t.Fatalf("opening cycle: %v", c.Err)
			}
			a225RecordWorkingSell(t, h, "other-sell-"+source, source, 4, 72000)
			live, err := h.journal.LiveOrdersForSymbol(context.Background(), exitAccount, "kr", "005930")
			if err != nil {
				t.Fatal(err)
			}
			before := len(h.submit.places)
			h.clk.Advance(time.Second)
			h.quote("005930", 67900)
			c := h.observe()
			st := h.state(p.ID)
			placed := a225Placed(h.submit.places[before:])
			t.Logf("PROBE P1 source=%s live_before=%d placed=%v cancels=%d err=%v pending=%q",
				source, len(live), placed, len(h.submit.cancels), c.Err, st.PendingAction)

			// 지금 동작 단언(수리 change 가 뒤집음).
			if len(live) != 1 {
				t.Fatalf("control: working orders = %d, want the one other-intent sell", len(live))
			}
			if c.Err != nil {
				t.Fatalf("cycle error: %v", c.Err)
			}
			if len(h.submit.cancels) != 0 {
				t.Fatalf("cancels = %d — main skips a working sell when no proposal is armed", len(h.submit.cancels))
			}
			if len(placed) != 1 || placed[0] != "005930 sell x10" {
				t.Fatalf("placed = %v, want [005930 sell x10] (working 4 + stop 10 = 14 > holdings 10)", placed)
			}
			if st.PendingAction != "BASELINE_BREACH_EXIT" {
				t.Fatalf("pending = %q, want the armed stop", st.PendingAction)
			}
			if len(reader.calls) != 0 {
				t.Fatalf("sellable reads = %d, want none on an accepted stop (no broker read before a first submission)", len(reader.calls))
			}
		})
	}
}

// 시험 9(evidence 탐침 P2 를 뒤집음): 원장 경로 — flatten-all 매도 4 가 작업 중(흉내 브로커 매도가능 10 − 4 = 6). c1 손절 10 주가 거절되면
// 주기 끝에 매도가능을 한 번 읽고 c2 에 6 주가 접수됨(그 뒤 무장 유지 — 다시 제출 0).
func TestA225ALedgerSellRefusalGoesOutWithinSellableNextCycle(t *testing.T) {
	var broker *a225Broker
	reader := &a225Reader{value: 6}
	h := a218Harness(t, false, func(o *engine.ExitObserverOptions) {
		broker = &a225Broker{fakeSubmitter: o.Submit.(*fakeSubmitter), t: t, holdings: 10}
		o.Submit = broker
		o.Sellable = reader
	})
	broker.h, reader.h = h, h
	p := h.entry("005930", "10", "70000", "68000", "70000")
	h.clk.Advance(time.Second)
	h.quote("005930", 70100)
	if c := h.observe(); c.Err != nil {
		t.Fatalf("opening cycle: %v", c.Err)
	}
	a225RecordWorkingSell(t, h, "other-sell", "flatten-all", 4, 72000) // 시세 위 지정가 — 시세가 내려가는 동안 체결되지 않음
	want := [][]string{{"005930 sell x10"}, {"005930 sell x6"}, nil}
	for i, w := range want {
		before := len(broker.places)
		h.clk.Advance(5 * time.Second)
		h.quote("005930", 67900-float64((i+1)*10))
		c := h.observe()
		got := a225Placed(broker.places[before:])
		t.Logf("cycle=%d placed=%v rejected_total=%d reads=%d err=%v pending=%q", i+1, got, broker.rejected, len(reader.calls), c.Err, h.state(p.ID).PendingAction)
		if strings.Join(got, ";") != strings.Join(w, ";") {
			t.Fatalf("cycle %d placed = %v, want %v", i+1, got, w)
		}
	}
	if broker.rejected != 1 || len(reader.calls) != 1 || len(broker.cancels) != 0 {
		t.Fatalf("rejected = %d reads = %d cancels = %d, want 1, 1, 0", broker.rejected, len(reader.calls), len(broker.cancels))
	}
	if st := h.state(p.ID); st.PendingAction != "BASELINE_BREACH_EXIT" {
		t.Fatalf("pending = %q, want the capped stop armed", st.PendingAction)
	}
}

// P3 — 흉내 낸 브로커 대조군: 같은 엔진 · 같은 손절이라도 매도가능이 전량을 덮으면(흉내 브로커 보유 14 − 작업 중 4 = 10) 받음.
// P2 의 거절이 제출자 결함이 아니라 매도가능 규칙(M29 · M30 · M33) 때문임을 보임.
func TestA225EvidenceP3BrokerStandInAcceptsWithinSellable(t *testing.T) {
	var broker *a225Broker
	h := a218Harness(t, false, func(o *engine.ExitObserverOptions) {
		broker = &a225Broker{fakeSubmitter: o.Submit.(*fakeSubmitter), t: t, holdings: 14}
		o.Submit = broker
	})
	broker.h = h
	p := h.entry("005930", "10", "70000", "68000", "70000")
	h.clk.Advance(time.Second)
	h.quote("005930", 70100)
	if c := h.observe(); c.Err != nil {
		t.Fatalf("opening cycle: %v", c.Err)
	}
	a225RecordWorkingSell(t, h, "other-sell", "engine", 4, 72000)
	before := len(broker.places)
	h.clk.Advance(5 * time.Second)
	h.quote("005930", 67900)
	c := h.observe()
	st := h.state(p.ID)
	t.Logf("PROBE P3 placed=%v rejected_total=%d err=%v pending=%q refused_alerts=%d",
		a225Placed(broker.places[before:]), broker.rejected, c.Err, st.PendingAction, h.alerts.count(obs.EventExitProposalRefused))
	if broker.rejected != 0 || st.PendingAction != "BASELINE_BREACH_EXIT" || c.Err != nil {
		t.Fatalf("control: rejected = %d pending = %q err = %v, want an accepted, still-armed stop", broker.rejected, st.PendingAction, c.Err)
	}
}

// a225OpsQueries 는 analysis/ops-queries.sql 을 「-- Qn:」 머리 단위로 나눔(주석 줄 제외, `;` 로 끝나는 줄에서 닫음).
func a225OpsQueries(t *testing.T) (labels []string, queries map[string]string) {
	t.Helper()
	// 활성 change 와 archive 아래를 둘 다 찾음(a226) — 게이트는 archive 전에 돌므로, 활성 경로만 읽으면 archive 뒤에 깨져도 게이트가 못 봄.
	// 일치가 정확히 하나가 아니면 실패(0 개 · 2 개 이상을 조용히 넘기지 않음) — 선례 internal/journal/a087_exit_slippage_query_test.go.
	const rel = "a225-a-stop-does-not-oversell-working-sells/analysis/ops-queries.sql"
	var found []string
	for _, pattern := range []string{
		filepath.Join("..", "..", "..", "openspec", "changes", rel),
		filepath.Join("..", "..", "..", "openspec", "changes", "archive", "*-"+rel),
	} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		found = append(found, matches...)
	}
	if len(found) != 1 {
		t.Fatalf("ops-queries.sql: found %v, want exactly one", found)
	}
	raw, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatalf("reading ops-queries.sql: %v", err)
	}
	queries = map[string]string{}
	label, body := "", []string{}
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- Q") {
			label = strings.TrimSuffix(strings.Fields(strings.TrimPrefix(trimmed, "-- "))[0], ":")
			continue
		}
		if strings.HasPrefix(trimmed, "--") || trimmed == "" || label == "" {
			continue
		}
		body = append(body, line)
		if strings.HasSuffix(trimmed, ";") {
			labels = append(labels, label)
			queries[label] = strings.Join(body, "\n")
			label, body = "", nil
		}
	}
	return labels, queries
}

// a225RunOps 는 질의 하나의 결과 행을 「a|b|c」 문자열로 돌려줌(값은 개수 · 범주뿐).
func a225RunOps(t *testing.T, db *sql.DB, query string) []string {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("query failed: %v\n%s", err, query)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []string
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		parts := make([]string, len(vals))
		for i, v := range vals {
			parts[i] = fmt.Sprint(v)
		}
		out = append(out, strings.Join(parts, "|"))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func a225OpsAll(t *testing.T, phase string, db *sql.DB) map[string][]string {
	t.Helper()
	labels, queries := a225OpsQueries(t)
	got := map[string][]string{}
	for _, label := range labels {
		got[label] = a225RunOps(t, db, queries[label])
		t.Logf("OPS %s %s rows=%v", phase, label, got[label])
	}
	return got
}

// ops-queries.sql 을 합성 저널(이 하네스)에서 돌려 기대값을 단언함. A225_OPS_DB 가 있으면 그 파일(운영 사본)을 읽기 전용으로 열어
// 같은 질의의 결과(개수 · 범주)만 찍음 — 합성 단언이 먼저 통과해야 거기에 감.
func TestA225EvidenceOpsQueries(t *testing.T) {
	var broker *a225Broker
	h := a218Harness(t, false, func(o *engine.ExitObserverOptions) {
		broker = &a225Broker{fakeSubmitter: o.Submit.(*fakeSubmitter), t: t, holdings: 10}
		o.Submit = broker
	})
	broker.h = h
	h.entry("005930", "10", "70000", "68000", "70000")
	h.clk.Advance(time.Second)
	h.quote("005930", 70100)
	if c := h.observe(); c.Err != nil {
		t.Fatalf("opening cycle: %v", c.Err)
	}
	a225RecordWorkingSell(t, h, "other-sell", "engine", 4, 72000)
	db, err := sql.Open("sqlite", "file:"+h.dbPath+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	want := func(phase string, got map[string][]string, label string, rows ...string) {
		t.Helper()
		if strings.Join(got[label], ";") != strings.Join(rows, ";") {
			t.Errorf("%s %s = %v, want %v", phase, label, got[label], rows)
		}
	}

	a := a225OpsAll(t, "A(before-stop)", db)
	want("A", a, "Q1", "engine|no_proposal|latest_day|1|1")
	want("A", a, "Q1d", "no_proposal|1")
	want("A", a, "Q2")
	want("A", a, "Q3")

	for i := 0; i < 2; i++ { // 흉내 브로커 거절 두 번
		h.clk.Advance(5 * time.Second)
		h.quote("005930", 67900)
		h.observe()
	}
	b := a225OpsAll(t, "B(two-rejected-stops)", db)
	want("B", b, "Q1", "engine|no_proposal|latest_day|1|1")
	want("B", b, "Q2", "FAILED_CONFIRMED|dispatch_rejected_by_broker|over_working_sell|2")
	want("B", b, "Q3", "engine|dispatch_rejected_by_broker|insufficient-sellable-quantity|2")

	broker.holdings = 14 // 매도가능이 전량을 덮게 해 한 번 접수시킴
	h.clk.Advance(5 * time.Second)
	h.quote("005930", 67800)
	h.observe()
	c := a225OpsAll(t, "C(accepted-stop)", db)
	want("C", c, "Q1", "engine|proposal_armed|latest_day|1|1")
	want("C", c, "Q1d", "proposal_armed|1")
	if n := len(c["Q2"]); n != 2 || !strings.HasSuffix(c["Q2"][0], "|over_working_sell|1") {
		t.Errorf("C Q2 = %v, want the accepted stop also counted over_working_sell", c["Q2"])
	}
	want("C", c, "Q4a")
	want("C", c, "Q4b")
	want("C", c, "Q4d", "exit_event:ADJUSTMENT_CLOSED|0")

	if path := os.Getenv("A225_OPS_DB"); path != "" {
		ops, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		defer ops.Close()
		a225OpsAll(t, "OPS-COPY", ops)
	}
}
