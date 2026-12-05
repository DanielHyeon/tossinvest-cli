package costs

// a223 design 시험 8 · D6 — 비용 비례 전제 고정.
//
// 엔진 청산 판정의 본전(internal/app/engine/exitloop.go 의 ExitObserver.breakEven)은 a223 부터 보유 수량과 무관하게
// BreakEvenSellPrice(진입가, "1", 시장) 으로 계산함. 그것이 옳은 근거는 이 패키지의 비용이 전부 금액 비례
// (EstimateTradeCost — 최소 · 고정 수수료 · 반올림 없음)라 본전 식에서 수량이 약분된다는 것 하나뿐임.
// 최소 수수료 · 고정 수수료 · 금액 반올림이 들어오면 이 시험이 깨지고, 그때는 엔진 본전 정의를 다시 봐야 함(변이 원장 M4).

import (
	"math"
	"strconv"
	"testing"
)

func TestA223BreakEvenIsQuantityFreeBecauseExitloopBreakEvenPricesOneShare(t *testing.T) {
	model := DefaultModel()
	samples := []struct {
		market  Market
		entries []string
	}{
		// 소액 진입가(1000 원 · 1.00 달러)는 금액 × 요율이 1 보다 작아 최소 수수료가 생기면 바로 드러나는 표본임.
		{MarketKR, []string{"1000", "1800", "9960", "70000", "99600", "996000"}},
		{MarketUS, []string{"0.5123", "1.00", "23.45", "100", "123.45"}},
	}
	for _, sample := range samples {
		for _, entry := range sample.entries {
			oneText, err := model.BreakEvenSellPrice(entry, "1", sample.market)
			if err != nil {
				t.Fatalf("%s %s × 1: %v", sample.market, entry, err)
			}
			one, _ := strconv.ParseFloat(oneText, 64)
			for _, quantity := range []string{"2", "3", "7", "50", "999"} {
				text, err := model.BreakEvenSellPrice(entry, quantity, sample.market)
				if err != nil {
					t.Fatalf("%s %s × %s: %v", sample.market, entry, quantity, err)
				}
				got, _ := strconv.ParseFloat(text, 64)
				// 상대 차 1e-12 는 float 잡음(실측 최대 6.2e-16)보다 크고 최소 수수료 1 단위(상대 1e-4 이상)보다 훨씬 작음.
				if relative := math.Abs(got-one) / one; relative > 1e-12 {
					t.Fatalf("%s entry %s: break-even at quantity %s = %s but at 1 = %s (relative %.3g > 1e-12) — "+
						"costs are no longer proportional to the notional, and exitloop breakEven prices every position "+
						"at quantity 1 on that assumption; revisit the engine break-even definition (a223 D6)",
						sample.market, entry, quantity, text, oneText, relative)
				}
			}
		}
	}
}
