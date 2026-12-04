package engine_test

// a225 2차 증거 전용 탐침(생산 코드 무변): 원장 밖 앱 매도 경로. 지금(main c95e5c8dc) 동작을 그대로 단언함 — 수리 change 가 뒤집어 RED 로 씀.
// 원문 출력은 openspec/changes/a225-a-stop-does-not-oversell-working-sells/analysis/probe-r2.txt.
//
// 모양(사용자 답 2026-12-04): 앱에서 산 종목이 편입(adopted)되어 관리 중인데, 사람이 앱에서 매도를 걸어 둠. 그 매도는 게이트웨이를 거치지 않아
// 원장(mutation_attempts)에 없고 브로커에만 있음. 시세가 보호선 아래로 내려가면 손절이 무엇을 내는지 잼.
//
// 흉내 브로커: 1차 a225Broker 를 그대로 씀 — 매도가능 = holdings − 원장 작업 중 매도. 앱 매도는 원장에 없으므로 holdings 자리에
// 「브로커 보유 10 − 앱 매도 4 = 6」 을 넣음(M29 · M33: 작업 중 지정가 매도는 매도가능을 예약함). 넘는 매도는 422 insufficient-sellable-quantity
// (M30 · M33) — 측정은 「보유 초과」 뿐이고 이 모양(보유 이하 · 매도가능 초과)은 미측정이라 흉내는 추정임(evidence.md D).
//
//   - H1: 5 주기 내내 편입 손절이 10 주 전량 제출 → 거절 → 해제 → 재발의. a197 토글을 켜고 미체결 판독기를 달아도 판독 0
//     (열 조건이 「반대 미체결 거절」 뿐 — externalBuyOpens).
//   - H2: 대조 — 앱 매도가 끝나면(흉내 브로커 매도가능 10) 다음 주기 같은 손절이 접수되어 무장 유지. 거절이 끝나는 조건이 그 매도의 종결뿐임.

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

// a225AppSellPager 는 브로커 OPEN 목록에 앱 매도 한 행이 있는 판독기임 — 부를 때마다 셈(a197 판독이 이 경로에서 도는지 재는 계측기).
type a225AppSellPager struct{ calls int }

func (p *a225AppSellPager) OrdersPageRaw(_ context.Context, _ execgw.OrderQuery, _ string) (execgw.OrderPage, error) {
	p.calls++
	row, _ := json.Marshal(map[string]any{"orderId": "APP-SELL-1", "symbol": a217Symbol, "side": "SELL",
		"quantity": "4", "price": "11000", "currency": "KRW", "execution": map[string]any{"filledQuantity": "0"}})
	return execgw.OrderPage{Orders: []json.RawMessage{row}}, nil
}

// a225AppSellHarness 는 편입 BALANCED 포지션(보유 10, 합성 손절 9500)과 흉내 브로커 · a197 토글 켠 관측기를 세움.
func a225AppSellHarness(t *testing.T) (*exitHarness, *a225Broker, *a225AppSellPager, journal.Position) {
	t.Helper()
	var broker *a225Broker
	pager := &a225AppSellPager{}
	h := a218Harness(t, false, func(o *engine.ExitObserverOptions) {
		broker = &a225Broker{fakeSubmitter: o.Submit.(*fakeSubmitter), t: t, holdings: 10 - 4} // 브로커 보유 10 − 앱 매도 4
		o.Submit = broker
		o.ExternalBuyCancel = true // 운영 ON(a197) 과 같게 — 이 경로에서도 판독이 0 임을 잼
		o.OpenOrders = pager
	})
	broker.h = h
	p := a217Adopt(t, h, exitpolicy.CommonLadderBalanced)
	h.clk.Advance(time.Second)
	h.quote(a217Symbol, 10120)
	if c := h.observe(); c.Err != nil || c.Opened != 1 {
		t.Fatalf("opening cycle: opened=%d err=%v", c.Opened, c.Err)
	}
	return h, broker, pager, p
}

func TestA225EvidenceH1AdoptedStopLoopsOverAnAppSell(t *testing.T) {
	h, broker, pager, p := a225AppSellHarness(t)
	const cycles = 5
	for i := 1; i <= cycles; i++ {
		before := len(broker.places)
		h.clk.Advance(5 * time.Second)
		h.quote(a217Symbol, 9400-float64(i*10)) // 합성 손절 9500 아래
		c := h.observe()
		st := h.state(p.ID)
		live, err := h.journal.LiveOrdersForSymbol(context.Background(), exitAccount, "kr", a217Symbol)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("PROBE H1 cycle=%d placed=%v rejected_total=%d cancels=%d err=%v pending=%q journal_live=%d refused_alerts=%d delayed_alerts=%d open_order_reads=%d",
			i, a225Placed(broker.places[before:]), broker.rejected, len(broker.cancels), c.Err, st.PendingAction, len(live),
			h.alerts.count(obs.EventExitProposalRefused), h.alerts.count(obs.EventExitLiquidationDelayed), pager.calls)
		if got := a225Placed(broker.places[before:]); len(got) != 1 || got[0] != a217Symbol+" sell x10" {
			t.Fatalf("cycle %d placed = %v, want one full stop of 10 every cycle", i, got)
		}
		if st.PendingAction != "" || len(live) != 0 || c.Err != nil {
			t.Fatalf("cycle %d pending = %q journal_live = %d err = %v, want released, nothing in the journal", i, st.PendingAction, len(live), c.Err)
		}
	}
	if broker.rejected != cycles || len(broker.cancels) != 0 || pager.calls != 0 {
		t.Fatalf("rejected = %d cancels = %d reads = %d, want %d rejections, no cancel, no open-order read", broker.rejected, len(broker.cancels), pager.calls, cycles)
	}
	if got := h.alerts.count(obs.EventExitProposalRefused); got != cycles {
		t.Fatalf("exit.proposal_refused = %d, want %d", got, cycles)
	}
	if got := h.alerts.count(obs.EventExitLiquidationDelayed); got != 0 {
		t.Fatalf("exit.liquidation_delayed = %d, want 0 (this branch never calls noteDelay)", got)
	}
	if got := h.exitEventCount(p.ID, journal.ExitEventProposalRefused); got != cycles {
		t.Fatalf("PROPOSAL_REFUSED events = %d, want %d", got, cycles)
	}
}

func TestA225EvidenceH2StopGoesOutOnceTheAppSellEnds(t *testing.T) {
	h, broker, pager, p := a225AppSellHarness(t)
	for i := 1; i <= 4; i++ {
		if i == 3 {
			broker.holdings = 10 // 사람이 앱 매도를 취소함 — 흉내 브로커 매도가능 10
		}
		before := len(broker.places)
		h.clk.Advance(5 * time.Second)
		h.quote(a217Symbol, 9400-float64(i*10))
		c := h.observe()
		st := h.state(p.ID)
		t.Logf("PROBE H2 cycle=%d app_sell_working=%v placed=%v rejected_total=%d err=%v pending=%q open_order_reads=%d",
			i, i < 3, a225Placed(broker.places[before:]), broker.rejected, c.Err, st.PendingAction, pager.calls)
		switch {
		case i < 3 && (len(broker.places) != before+1 || st.PendingAction != ""):
			t.Fatalf("cycle %d: want a refused full stop while the app sell works", i)
		case i == 3 && (len(broker.places) != before+1 || st.PendingAction == ""):
			t.Fatalf("cycle 3: want the stop accepted and armed once the app sell is gone (pending=%q)", st.PendingAction)
		case i == 4 && len(broker.places) != before:
			t.Fatalf("cycle 4: an armed stop must not be submitted again")
		}
	}
	if broker.rejected != 2 || pager.calls != 0 {
		t.Fatalf("rejected = %d reads = %d, want 2 and 0", broker.rejected, pager.calls)
	}
}
