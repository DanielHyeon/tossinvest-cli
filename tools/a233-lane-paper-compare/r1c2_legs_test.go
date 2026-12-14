package main

// r1c2_legs_test.go 는 로트 C2 의 레그 시험임 — TestLaneBLegs 표의 「leg 3 after two」 줄이 고정하지 않는 3차 예산을 따로 고정함
// (기존 표의 예산 단언은 `o.Leg == 2` 에만 걸려 있고 그 줄은 고치지 않음). 1차 레그는 보유 포지션 길이 아니라 새 포지션 진입 길에서만 나옴
// (보유 레인 B 포지션의 Legs 0 은 원장 검증이 거절 — account.go 「lane B position without leg record」) — 그 길은
// TestV2EntryATRIsSignalDay(새 주문 Leg 1 단언)가 이미 고정함. 기대값은 손 셈, 가격은 지어낸 값임.

import "testing"

// TestR1c2LegThreeBudget 은 3차 레그 주문 하나의 예산 · 지정가 · 레그 번호를 고정함:
// laneBHolding(현금 2,700,000 · 294주 · 종가 1050) 의 총자산 = 2,700,000 + 294 × 1050 = 3,008,700 → 예산 10% = 300,870(1원 내림),
// 지정가 1050 × 0.98 = 1029, 보유 레그 2 → Leg 3.
func TestR1c2LegThreeBudget(t *testing.T) {
	a, ctx := laneBHolding(t, AccountBNoAvg, "1050", "2025-02-21", candB("S", "0.9"), func(p *Position) { p.Legs = 2 })
	if err := a.laneBSignals(ctx, evalLaneB(ctx), &DayLog{Trades: map[string][]Trade{}}); err != nil {
		t.Fatal(err)
	}
	if len(a.Orders) != 1 {
		t.Fatalf("orders %+v, want one leg 3 buy", a.Orders)
	}
	if o := a.Orders[0]; o.Leg != 3 || o.Budget != "300870" || o.Limit != "1029" || o.New {
		t.Errorf("order leg %d budget %s limit %s new %v, want leg 3 budget 300870 limit 1029 not new", o.Leg, o.Budget, o.Limit, o.New)
	}
}
