package main

// r1d_dup_test.go 는 로트 D ②(외부 리뷰 4번 — 사람 회신 2026-12-15 「주문 중복도 거절」)의 시험임.
// 같은 계좌 · 시장 · 종목 · 매수 · 신규 주문이 두 줄 이상이면 상태 파일이 손상된 것 — 한 줄만 골라 쓰지 않고 CheckRecords 가 거절하며
// 무엇이 겹쳤는지(계좌 · 시장 · 종목 · 줄 수)를 문구에 실음. 키의 네 칸 중 하나만 달라도 통과. 값은 전부 지어낸 값임.

import (
	"strings"
	"testing"
)

// r1dNewBuy 는 신규 매수 주문 하나임(계좌 A 는 레인 A 시장가 진입, 그 밖은 레인 B 레그 1 지정가 — checkOrderShape · checkBuyFields 를 지나는 모양).
func r1dNewBuy(id string, m Market, sym string) Order {
	if id == AccountA {
		return Order{Market: m, Symbol: sym, Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: "2027-01-04"}
	}
	return Order{Market: m, Symbol: sym, Sector: "C26", Side: SideBuy, Kind: OrderLimit, Budget: "100000", Limit: "980", New: true, Leg: 1, ATR: "50", SignalDate: "2027-01-04"}
}

// r1dLedgerWith 는 계좌별 주문만 채운 새 원장임.
func r1dLedgerWith(orders map[string][]Order) Ledger {
	l := NewLedger()
	for i := range l.Accounts {
		l.Accounts[i].Orders = append([]Order{}, orders[l.Accounts[i].ID]...)
	}
	return l
}

// TestR1dCheckRecordsRejectsDuplicateNewBuy 는 신규 매수 중복 둘 · 셋을 거절하고 문구에 계좌 · 시장 · 종목 · 줄 수가 실림을 고정함.
// 겹친 줄 사이에 다른 종목 주문을 끼워도 같음(줄이 붙어 있을 때만 잡는 검사가 아님).
func TestR1dCheckRecordsRejectsDuplicateNewBuy(t *testing.T) {
	for _, c := range []struct {
		name   string
		orders map[string][]Order
		want   string
	}{
		{"A KR P twice", map[string][]Order{AccountA: {r1dNewBuy(AccountA, MarketKR, "P"), r1dNewBuy(AccountA, MarketKR, "P")}},
			"a233: account A KR P: 2 new buy orders for one symbol"},
		{"B KR Q three times with another symbol between", map[string][]Order{AccountB: {r1dNewBuy(AccountB, MarketKR, "Q"), r1dNewBuy(AccountB, MarketKR, "R"), r1dNewBuy(AccountB, MarketKR, "Q"), r1dNewBuy(AccountB, MarketKR, "Q")}},
			"a233: account B KR Q: 3 new buy orders for one symbol"},
		{"A US P twice", map[string][]Order{AccountA: {r1dNewBuy(AccountA, MarketUS, "P"), r1dNewBuy(AccountA, MarketUS, "P")}},
			"a233: account A US P: 2 new buy orders for one symbol"},
	} {
		err := CheckRecords(r1dLedgerWith(c.orders), DayLog{})
		if err == nil || !strings.HasPrefix(err.Error(), c.want) || !strings.Contains(err.Error(), "ledger is damaged") {
			t.Errorf("%s: CheckRecords = %v, want an error starting %q (ledger is damaged)", c.name, err, c.want)
		}
	}
}

// TestR1dCheckRecordsAcceptsNonDuplicates 는 키(계좌 · 시장 · 종목 · 매수 · 신규) 중 한 칸만 달라도 통과함을 고정함:
// 시장만 다른 같은 종목 · 계좌만 다른 같은 종목 · 한쪽이 신규가 아닌 매수 · 한쪽이 매도(신규 표지가 있어도 매수가 아님).
func TestR1dCheckRecordsAcceptsNonDuplicates(t *testing.T) {
	notNew := r1dNewBuy(AccountA, MarketKR, "P")
	notNew.New, notNew.Tranche, notNew.ATR = false, 2, "" // 역배열 차수 매수 모양(신규 아님)
	sellNew := Order{Market: MarketKR, Symbol: "P", Side: SideSell, Kind: OrderOpen, Qty: "10", New: true, SignalDate: "2027-01-04"}
	for _, c := range []struct {
		name   string
		orders map[string][]Order
	}{
		{"market differs", map[string][]Order{AccountA: {r1dNewBuy(AccountA, MarketKR, "P"), r1dNewBuy(AccountA, MarketUS, "P")}}},
		{"account differs", map[string][]Order{AccountA: {r1dNewBuy(AccountA, MarketKR, "P")}, AccountB: {r1dNewBuy(AccountB, MarketKR, "P")}, AccountBNoAvg: {r1dNewBuy(AccountBNoAvg, MarketKR, "P")}}},
		{"one not new", map[string][]Order{AccountA: {r1dNewBuy(AccountA, MarketKR, "P"), notNew}}},
		{"one is a sell", map[string][]Order{AccountA: {r1dNewBuy(AccountA, MarketKR, "P"), sellNew}}},
	} {
		if err := CheckRecords(r1dLedgerWith(c.orders), DayLog{}); err != nil {
			t.Errorf("%s: CheckRecords = %v, want nil", c.name, err)
		}
	}
}

// TestR1dFillPhaseRejectsDuplicateNewBuyState 는 손상된 상태(신규 매수 중복)로 체결 단계를 부르면 한 줄을 골라 체결하지 않고 단계가 거절됨을 고정함.
func TestR1dFillPhaseRejectsDuplicateNewBuyState(t *testing.T) {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", nil)
	b.l.Accounts[0].Orders = []Order{r1dNewBuy(AccountA, MarketKR, "P"), r1dNewBuy(AccountA, MarketKR, "P")}
	_, _, err := b.runErr()
	if err == nil || !strings.Contains(err.Error(), "account A KR P: 2 new buy orders") {
		t.Errorf("FillPhase on a duplicated new buy = %v, want the duplicate rejected", err)
	}
}
