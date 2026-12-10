package main

import (
	"fmt"
	"math/big"
)

// regime_cap.go 는 국면 상한의 정정 매도와 초과 알림임(사람 결정 D10 82 G2 · D10 105 (가)(나) · D10 106, tasks 3.26 V4).
// 정정 매도는 국면이 악화된 회차 하나뿐이고 세 계좌(A · B · B-noavg) 모두 같은 규칙임. 악화가 아닌 판정된 날은 상한 + 10%p 초과를 알리기만 함(주문 0) —
// 매수는 체결 때 상한까지만 차므로 그 뒤 비율이 넘는 것은 가격 상승뿐이고, 오른 종목을 파는 신호로 쓰지 않음(D10 105 (가)).

var (
	// capExcessAlert 는 팔지 않고 알리기만 하는 초과 폭임(사람 D10 105 (가) 「상한을 10%p 넘게 넘으면 … 팔지 않고 그 사실만 보고한다 …
	// 이 10%p는 내가 정한 숫자다」). 「넘게」 라 같으면 알리지 않음.
	capExcessAlert = ratio("0.1")
	// reduceQtyUnit 은 정정 매도 수량의 올림 단위임(사람 D10 105 「수량 올림 단위를 계좌별로 나눠라. A·B 원화는 1주 단위 올림, A 달러는 0.01주 단위 올림」 ·
	// D10 106 「정정 매도 전용 단위」). US 의 qtyUnit(0.0001)과 다름 — 정정 매도만 이 단위로 올리고 그 밖 수량은 그대로.
	reduceQtyUnit = map[Market]*big.Rat{MarketKR: ratio("1"), MarketUS: ratio("0.01")}
)

// accountCap 은 계좌의 총 노출 상한임 — 체결 때 매수(placeBuy)와 정정 매도 · 알림이 이 한 곳에서 읽음(사람 「상한은 매수 때와 같은 값」).
// 레인 A 는 laneACap(US 는 ONEQ 200일선 아래면 50%), 레인 B 는 국면 상한 그대로.
func accountCap(id string, m Market, r RegimeResult) *big.Rat {
	if id == AccountA {
		return laneACap(m, r)
	}
	return ratio(RegimeCap(r.Regime))
}

// regimeCapCheck 는 신호 단계의 상한 확인임(레인 A · B 공통 — 그날 사유 매도를 sells 에 넣은 뒤 부름).
//   - 판정 불가일: 아무것도 안 함 — 자료 결손이 대량 매도가 되면 안 되고(D10 105 (나) 「판정 불가 회차에는 축소 0.」), 상한도 모름.
//   - 악화 회차: 새 상한까지 정정 매도(reduceTo)와 regime_reduce 한 줄(이전→새 국면 · 상한 · 악화 전 노출 · 사유 매도액 · 추가 축소액).
//   - 그 밖 판정된 날: 노출 > (상한 + 10%p) × 총자산이면 cap_excess 한 줄만(주문 0). 나눗셈 없이 곱으로 비교함(총자산 0 이어도 안전).
func (a *Account) regimeCapCheck(c *dayCtx, b book, sells map[string]*Order, log *DayLog) {
	if c.unjudged {
		return
	}
	m := c.in.Market
	capRatio := accountCap(a.ID, m, c.regime)
	if c.worsened {
		reasonSells, reduce := a.reduceTo(c, b, capRatio, sells)
		log.event(a, m, "", EventRegimeReduce, c.prevRegime+"→"+c.regime.Regime,
			fmt.Sprintf("cap=%s exposure=%s reason_sells=%s reduce=%s", capRatio.FloatString(2), fmtMoney(m, b.exposure), fmtMoney(m, reasonSells), fmtMoney(m, reduce)))
		return
	}
	if b.exposure.Cmp(mul(add(capRatio, capExcessAlert), b.equity)) > 0 {
		log.event(a, m, "", EventCapExcess, c.regime.Regime,
			fmt.Sprintf("cap=%s exposure=%s equity=%s", capRatio.FloatString(2), fmtMoney(m, b.exposure), fmtMoney(m, b.equity)))
	}
}

// roundUpExtra 는 정정 매도 체결이 올림 전 필요 수량보다 더 판 수량임(분수 표기, 사람 D10 106 「체결 기록에 「올림 축소 — 넘는 만큼보다 n주 더」를
// 남겨라」). 더 판 수량 = 실제 판 수량 − 올림 전 필요 수량이고 0 이하면 ""(정확히 나눠짐 · 보유 전량으로 잘려 필요보다 덜 판 경우 — 칸 없음).
// 필요 수량이 없는 주문(정정 매도가 아님)도 "". 필요 수량은 CheckRecords 가 양수 분수로 읽힘을 확인한 값임.
func roundUpExtra(o Order, t Trade) string {
	if o.ReduceNeed == "" {
		return ""
	}
	extra := sub(mustRat(t.Qty), mustATR(o.ReduceNeed))
	if extra.Sign() <= 0 {
		return ""
	}
	return extra.RatString()
}
