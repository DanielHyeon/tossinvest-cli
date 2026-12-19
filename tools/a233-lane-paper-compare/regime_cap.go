package main

import (
	"fmt"
	"math/big"
)

// regime_cap.go 는 국면 상한의 정정 매도와 초과 알림임(사람 결정 D10 82 G2 · D10 105 (가)(나) · D10 106 · D10 108, tasks 3.26 V4 · 3.33 V4b).
// 정정 매도는 그 계좌의 상한이 실제로 내려간 회차 하나뿐이고(D10 108 2번) 세 계좌(A · B · B-noavg) 모두 같은 규칙임. 넘어온 정정 매도는 다음 신호 단계가
// 다시 판정함(D10 108 3번). 정정 회차가 아닌 판정된 날은 상한 + 10%p 초과를 알리기만 함(주문 0) —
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

// prevJudged 는 마지막으로 판정된 국면(이름 · 코드)임 — 이전 상한을 accountCap 한 곳으로 다시 내려고 씀(laneACap 은 이름과 코드만 읽음).
func (c *dayCtx) prevJudged() RegimeResult {
	return RegimeResult{Regime: c.prevRegime, Code: c.prevCode}
}

// capDropped 는 정정 회차의 술어 하나임(사람 D10 108 2번 「상한이 실제로 내려간 회차에만 정정 매도」 · 「라벨이 바뀌었다고 파는 게 아니다」):
// 판정된 날이고 · 마지막으로 판정된 국면이 있고 · 그 계좌의 상한(accountCap — 매수 때와 같은 값)이 그 국면의 상한보다 작음. 등급 비교(c.worsened)가 아님 —
// KR · 레인 B 는 상한이 등급과 1:1 이라 같고, US 레인 A 만 갈림(중립 50% → 방어 50% 는 아님 · 중립 70% → 중립 50% 는 맞음).
// 정정 매도(regimeCapCheck)와 넘어온 정정 매도 재판정(rejudgeCarried)이 이 한 곳만 읽음 — 「상한은 내려간 채 그대로인데 하루 못 나간」 다음 날도
// 「악화 회차가 아님」 이라 지우는 것(사람 문장 그대로, Manager 가 사람에게 알림)을 뒤집으려면 이 술어만 바꿈.
func (a *Account) capDropped(c *dayCtx) bool {
	m := c.in.Market
	return !c.unjudged && c.prevRegime != "" && accountCap(a.ID, m, c.regime).Cmp(accountCap(a.ID, m, c.prevJudged())) < 0
}

// rejudgeCarried 는 체결 못 하고 넘어온 정정 매도(사유 regime_reduce)의 다음 신호 단계 재판정임(사람 D10 108 3번 「정정 매도만 다음 신호 단계에서
// 재판정」 · 「악화 회차가 아니면 지워라」). takeSells 바로 뒤 · 그날 새 매도를 합치기 전에 두 레인이 부름. 넘어온 정정 주문은 늘 걷어냄:
//   - 삼킨 사유 매도가 있으면 원래 주문 그대로 되살림(「손절 · 이평 이탈 같은 사유 매도는 지금대로 넘긴다」 — 정정이 없었을 때 넘어왔을 주문과 같음).
//   - 정정 회차가 아니면(회복 · 같은 국면 · 판정 불가) canceled_not_aggravated 한 줄(원래 회차 · 지운 주문 수량 · 되살린 수량 kept) — 새 주문 0.
//   - 정정 회차면 기록 없이 걷어내기만 함 — 뒤따르는 regimeCapCheck → reduceTo 가 그날 숫자로 새로 계산함(옛 수량을 그대로 쓰지 않음).
//
// 이 로트 전에 저장된 정정 주문(삼킨 주문 칸 없음)은 통째로 지워짐 — 저장된 단계가 0 이라 지금 걸리는 것은 없음.
func (a *Account) rejudgeCarried(c *dayCtx, sells map[string]*Order, log *DayLog) {
	reduceDay := a.capDropped(c)
	for _, o := range sortedSells(sells) {
		if o.Reason != EventRegimeReduce {
			continue
		}
		delete(sells, o.Symbol)
		kept := ""
		if o.Swallowed != nil {
			sells[o.Symbol] = o.Swallowed
			kept = " kept=" + o.Swallowed.Qty
		}
		if !reduceDay {
			log.event(a, c.in.Market, o.Symbol, EventCanceledNotAggravated, EventRegimeReduce, fmt.Sprintf("signal_date=%s qty=%s%s", o.SignalDate, o.Qty, kept))
		}
	}
}

// checkSwallowed 는 정정 주문의 삼킨 주문 칸 검사임(CheckRecords 가 부름 — 되살린 주문이 그대로 체결 단계로 가므로 읽을 때 거절):
// 정정 주문에만 · 같은 시장 · 종목 · 매도 · 수량이 양수이고 정정 주문 수량 이하 · 삼킨 것이 정정 주문이 아님(되살린 주문이 다시 걷히는 고리 방지).
// 정정 주문 수량은 CheckRecords 가 앞에서 10진수로 읽힘을 확인한 값임.
func checkSwallowed(id string, o Order) error {
	s := o.Swallowed
	if s == nil {
		return nil
	}
	bad := func(why string) error {
		return fmt.Errorf("a233: account %s order %s: swallowed %s", id, o.Symbol, why)
	}
	if o.Reason != EventRegimeReduce {
		return bad("order on a non regime_reduce order")
	}
	if s.Market != o.Market || s.Symbol != o.Symbol || s.Side != SideSell {
		return bad(fmt.Sprintf("order %s %s %s is not a sell of the same market and symbol", s.Market, s.Symbol, s.Side))
	}
	if s.Reason == EventRegimeReduce {
		return bad("order is itself a regime_reduce order")
	}
	q, err := parsePrice("swallowed qty", s.Qty)
	if err != nil {
		return fmt.Errorf("a233: account %s order %s: %w", id, o.Symbol, err) // %w — err.Error() 를 부르면 오프라인 도달 검사가 모든 Error 메서드로 퍼짐
	}
	if q.Cmp(mustRat(o.Qty)) > 0 {
		return bad(fmt.Sprintf("qty %s exceeds the order qty %s", s.Qty, o.Qty))
	}
	return nil
}

// regimeCapCheck 는 신호 단계의 상한 확인임(레인 A · B 공통 — 그날 사유 매도를 sells 에 넣은 뒤 부름).
//   - 판정 불가일: 아무것도 안 함 — 자료 결손이 대량 매도가 되면 안 되고(D10 105 (나) 「판정 불가 회차에는 축소 0.」), 상한도 모름.
//   - 정정 회차(capDropped — 그 계좌의 상한이 실제로 내려간 판정된 회차, D10 108 2번): 새 상한까지 정정 매도(reduceTo)와 regime_reduce 한 줄
//     (이전→새 국면 · 이전 상한 cap_from · 상한 · 정정 전 노출 · 사유 매도액 · 추가 축소액). 「왜 이날 팔았나」 를 라벨이 아니라 숫자로 읽게 이전 상한을 남김.
//   - 그 밖 판정된 날: 노출 > (상한 + 10%p) × 총자산이면 cap_excess 한 줄만(주문 0). 나눗셈 없이 곱으로 비교함(총자산 0 이어도 안전).
func (a *Account) regimeCapCheck(c *dayCtx, b book, sells map[string]*Order, log *DayLog) {
	if c.unjudged {
		return
	}
	m := c.in.Market
	capRatio := accountCap(a.ID, m, c.regime)
	// 보유 초과 · 매도 안 함(r1j — D10 138 (나)): k 3 ~ 9 라 체결 때 매수 상한이 한 칸 내려간 날, 노출이 그 하향된 상한 × 총자산을 넘으면 기록만(주문 0).
	// 하향된 상한이 하향 전 상한보다 실제로 낮을 때만 적음(r1j2 — D10 141 (가)): 이미 사다리 맨 아래(방어 50% · 레인 A 의 US 50% 제한)면
	// gapCapDown 이 같은 값을 돌려주므로 구멍이 내린 것이 없음 — 「사유: 자료 구멍」 으로 읽히는 줄을 남기지 않음.
	// 정정 매도 회차여도 따로 한 줄(공격 → 중립처럼 실제 하락과 겹친 회차) — 아래 정정 매도 · 초과 알림은 하향 전 상한 그대로.
	if k := c.regime.IndexGapCount; gapDowngrade(k) {
		if low := gapCapDown(capRatio); low.Cmp(capRatio) < 0 && b.exposure.Cmp(mul(low, b.equity)) > 0 {
			log.event(a, m, "", EventGapCapExcessHeld, c.regime.Regime,
				fmt.Sprintf("k=%d cap=%s gap_cap=%s exposure=%s equity=%s", k, capRatio.FloatString(2), low.FloatString(2), fmtMoney(m, b.exposure), fmtMoney(m, b.equity)))
		}
	}
	if a.capDropped(c) {
		reasonSells, reduce := a.reduceTo(c, b, capRatio, sells)
		log.event(a, m, "", EventRegimeReduce, c.prevRegime+"→"+c.regime.Regime,
			fmt.Sprintf("cap_from=%s cap=%s exposure=%s reason_sells=%s reduce=%s", accountCap(a.ID, m, c.prevJudged()).FloatString(2), capRatio.FloatString(2),
				fmtMoney(m, b.exposure), fmtMoney(m, reasonSells), fmtMoney(m, reduce)))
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
