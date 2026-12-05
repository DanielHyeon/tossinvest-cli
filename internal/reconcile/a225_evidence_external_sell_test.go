package reconcile_test

// a225 2차 증거 전용 탐침(생산 코드 무변): 편입 포지션에 사람이 앱에서 건 매도(원장에 없는 OPEN SELL)를 대사가 어떻게 판정하는지
// 지금 동작을 단언함. 보유 수량이 일치하면 그 매도는 외부 주문으로 분류만 되고 진입 차단(RECONCILE 블록)을 만들지 않음 →
// 손절 경로의 확정 하한(reconcileFloor — 블록이 그 종목을 덮을 때만 매도가능을 읽음)이 걸리지 않아 손절은 전량 제출됨.

import (
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/reconcile"
)

func TestA225EvidenceAnAppSellOnAManagedHoldingDoesNotBlock(t *testing.T) {
	snap := snapshotWith([]reconcile.Holding{{Symbol: "999217", Quantity: "10", AveragePrice: "9000"}},
		[]reconcile.BrokerOrder{{OrderID: "APP-SELL-1", Symbol: "999217", Side: "SELL", Quantity: "4", FilledQuantity: "0", Price: "11000"}})
	diff := reconcile.Comparer{}.Compare(snap, reconcile.LocalState{
		Positions:  map[string]string{"999217": "10"},
		OpenOrders: map[string]reconcile.LocalOrder{},
	})
	t.Logf("PROBE reconcile external_orders=%d quantity_mismatches=%d missing_orders=%d blocks_entry=%v",
		len(diff.ExternalOrd), len(diff.Quantities), len(diff.MissingOrders), diff.BlocksEntry())
	if len(diff.ExternalOrd) != 1 || len(diff.Quantities) != 0 || diff.BlocksEntry() {
		t.Fatalf("diff = %+v, want the app sell classified external and no block", diff)
	}
}
