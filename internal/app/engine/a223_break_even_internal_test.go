package engine

// a223 엔진 내부 시험(design 「시험」 3 · 5 · 6 일부): ExitObserver.breakEven 을 직접 불러 본전 정의를 잼.
// 기대값은 엔진 출력이 아니라 시험 안에서 costs.DefaultModel().BreakEvenSellPrice(진입가, "1", 시장) 으로 독립적으로 구함(r1 P3-3c).
// 합성 값만 — 저널 · 주문 · 외부 호출 없음(breakEven 은 순수 계산).

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/risk"
)

func a223Managed(market, quantity, entry string) managed {
	return managed{
		position: journal.Position{ID: "p-a223", Market: market, Quantity: quantity},
		state:    journal.ExitState{EntryPrice: entry},
	}
}

// 진입가 표본: KR 70000 은 수량 7 · 11 에서, KR 1800 · 2100 은 수량 3 에서, KR 99600 은 수량 5 에서, US 123.45 는 수량 3 · 6 에서,
// US 37.5 는 수량 9 · 11 에서 수량별 float 본전이 수량 1 값과 다름(a223 탐침 · evidence X1 · r1 P2-1 — M3 「"3"」 이 잡히게 하는 표본).
var a223Entries = []struct{ market, entry string }{
	{"kr", "70000"}, {"kr", "1800"}, {"kr", "2100"}, {"kr", "50000"}, {"kr", "9960"}, {"kr", "99600"},
	{"us", "123.45"}, {"us", "37.5"}, {"us", "100"},
}

// 시험 3: 여러 진입가 × 수량 1..50 에서 breakEven 결과가 수량 1 본전과 바이트 동일.
func TestA223BreakEvenIsTheOneShareBreakEvenAtEveryQuantity(t *testing.T) {
	o := &ExitObserver{opts: ExitObserverOptions{Costs: costs.DefaultModel()}}
	differs := 0 // 옛 정의(현재 수량)였다면 달랐을 (진입가, 수량) 쌍 수 — 표본이 결함 모양을 실제로 담는지 양성 대조
	for _, e := range a223Entries {
		market := costs.MarketKR
		if e.market == "us" {
			market = costs.MarketUS
		}
		want, err := costs.DefaultModel().BreakEvenSellPrice(e.entry, "1", market)
		if err != nil {
			t.Fatal(err)
		}
		for q := 1; q <= 50; q++ {
			quantity := fmt.Sprint(q)
			if old, err := costs.DefaultModel().BreakEvenSellPrice(e.entry, quantity, market); err == nil && old != want {
				differs++
			}
			got, err := o.breakEven(a223Managed(e.market, quantity, e.entry))
			if err != nil {
				t.Fatalf("%s %s × %s: %v", e.market, e.entry, quantity, err)
			}
			if got != want {
				t.Fatalf("%s entry %s quantity %s: breakEven = %s, want the one-share break-even %s (independent costs call)",
					e.market, e.entry, quantity, got, want)
			}
		}
	}
	if differs == 0 {
		t.Fatal("fixture: no sampled (entry, quantity) pair has a quantity-dependent float break-even — the sample cannot see the defect")
	}
}

// 시험 5(회귀): 수량 공백 · 0 · 음수 · 해석 불가는 지금처럼 거절됨. 생산 판정 경로에서는 workingSet 의 isZeroQuantity 가 먼저 거르므로
// 종단 시험으로는 닿지 않음(r1 P2-2) — 그래서 breakEven 을 직접 부름.
func TestA223BreakEvenStillRefusesAPositionWithoutQuantity(t *testing.T) {
	o := &ExitObserver{opts: ExitObserverOptions{Costs: costs.DefaultModel()}}
	for _, quantity := range []string{"", "  ", "0", "0.0", "-1", "abc", "1e3"} {
		got, err := o.breakEven(a223Managed("kr", quantity, "70000"))
		if err == nil || !strings.Contains(err.Error(), "holds no quantity") {
			t.Fatalf("quantity %q: breakEven = %q err=%v, want the no-quantity refusal", quantity, got, err)
		}
	}
	// 대조: 같은 포지션에 양의 수량이면 값이 나옴(거절이 진입가 · 시장 탓이 아님).
	if _, err := o.breakEven(a223Managed("kr", "7", "70000")); err != nil {
		t.Fatalf("control quantity 7: %v", err)
	}
}

// 시험 6(회귀 대조, 생산 무편집 쪽): 순 RR 의 본전(risk.NetBreakEven — Guardian checkStopContract 와 같은 BreakEvenSellPrice(entry, "1", market))은
// a223 이 바꾸지 않음. 엔진 본전은 그 값과 같아짐(GREEN 뒤).
func TestA223EngineBreakEvenEqualsTheNetRRBreakEven(t *testing.T) {
	model := costs.DefaultModel()
	o := &ExitObserver{opts: ExitObserverOptions{Costs: model}}
	for _, e := range a223Entries {
		market := costs.MarketKR
		if e.market == "us" {
			market = costs.MarketUS
		}
		net, err := risk.NetBreakEven(model, market, e.entry)
		if err != nil {
			t.Fatal(err)
		}
		one, _ := model.BreakEvenSellPrice(e.entry, "1", market)
		if oneRat, ok := new(big.Rat).SetString(one); !ok || oneRat.Cmp(net) != 0 {
			t.Fatalf("%s %s: net-RR break-even %s is not the one-share break-even %s", e.market, e.entry, net.FloatString(20), one)
		}
		for _, quantity := range []string{"3", "7", "11"} {
			got, err := o.breakEven(a223Managed(e.market, quantity, e.entry))
			if err != nil {
				t.Fatal(err)
			}
			if gotRat, ok := new(big.Rat).SetString(got); !ok || gotRat.Cmp(net) != 0 {
				t.Fatalf("%s %s × %s: engine break-even %s differs from the net-RR break-even %s", e.market, e.entry, quantity, got, net.FloatString(20))
			}
		}
	}
}
