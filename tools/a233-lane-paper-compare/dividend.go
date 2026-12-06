package main

import "fmt"

// dividend.go 는 배당 적립 규칙임(design D4 배당, tasks 3.6.3). 배당 달력·출처 어댑터는 다음 로트.
// 배당락일에 그날 장 시작 보유 수량 × 주당 금액을 그 시장 현금에 더함 — 재투자 0, 세전.
// 주당 금액이 없으면 적립하지 않고 「배당 미반영」으로 표시함(0 으로 채워 「배당 없음」처럼 보이게 하지 않음).

// applyDividends 는 청산 단계 맨 앞(장 시작 보유 기준)에서 부름.
func (a *Account) applyDividends(in DayInput, log *DayLog) error {
	m := in.Market
	for _, d := range in.Dividends {
		if d.ExDate != in.Date {
			continue
		}
		i, ok := a.position(m, d.Symbol)
		if !ok {
			continue
		}
		p := &a.Positions[i]
		if d.PerShare == nil {
			p.DividendUnreflected = true
			log.event(a, m, d.Symbol, EventDividendUnreflected, d.Reason, "배당 미반영")
			continue
		}
		ps, err := parseDecimal("dividend per share", *d.PerShare)
		if err != nil {
			return fmt.Errorf("a233: dividend %s: %w", d.Symbol, err)
		}
		amount := roundTo(mul(mustRat(p.Qty), ps), moneyUnit[m])
		a.Cash[m] = fmtMoney(m, add(a.cash(m), amount))
		log.event(a, m, d.Symbol, EventDividend, "", fmtMoney(m, amount))
	}
	return nil
}
