package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"sort"

	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
)

// account.go 는 종이 계좌 셋(A·B·B-noavg)의 상태·현금·상한·체결 기록임(design D4·D7, tasks 3.4).
// 금액·수량은 10진 문자열로 저장하고 계산은 big.Rat 으로 함. KR 은 정수 주·원 단위, US 는 수량 4자리 내림·금액 센트 반올림.

const (
	AccountA      = "A"       // 레인 A(질·추세), KR·US
	AccountB      = "B"       // 레인 B(가치 공식) v4 원형, 물타기 포함, KR 전용
	AccountBNoAvg = "B-noavg" // B 와 같고 물타기만 끈 대조군

	SideBuy  = "buy"
	SideSell = "sell"

	// 주문 종류
	OrderEntry = "entry" // 레인 A 진입 시각 시장가
	OrderLimit = "limit" // 레인 B 지정가
	OrderOpen  = "open"  // 정규장 첫 체결 분봉 시가 매도

	// 체결 종류
	TradeEntry      = "entry"
	TradeLimit      = "limit"
	TradeStop       = "stop"
	TradeTakeProfit = "take_profit"
	TradeOpenSell   = "open_sell"

	// TradeReasonDelayedStop 은 손절을 못 잰 구간 뒤 첫 유효 봉에서 체결된 손절의 표시임(리포트 문구 「지연 손절」, 사용자 넷째 답 5번).
	TradeReasonDelayedStop = "delayed_stop"
	// TradeReasonHigh52BelowEntry 는 52주 고가 ≤ 첫 매입가라 목표가를 2 ATR 쪽으로 정한 레인 A 진입 체결의 표시임
	// (사람 결정 D10 79 (나), 리포트 문구 「52주 고가가 진입가 아래 — 2 ATR 기준 적용」).
	TradeReasonHigh52BelowEntry = "high52_below_entry"
	// TradeReasonAvgLowered 는 물타기가 체결된 포지션(averaging_tranches ≥ 1)의 분할 매도 사유 꼬리임("step_3:avg_lowered" —
	// 사람 결정 D10 79 (다), 리포트 문구 「평단 변동으로 단계 하향」).
	TradeReasonAvgLowered = "avg_lowered"

	// 진입 주문을 만들지 않은 사유(not_held 사건, D10 78 · 79): 신호일 ATR14 결측(리포트 문구 「ATR 결측 — 손절선 미정」),
	// 또는 종가 기준 손절선(종가 − 3 × ATR)이 0 이하. ATR 결측 코드는 물타기 금지 사건(V1)과 같은 값.
	ReasonATRUnavailable  = "atr_unavailable"
	ReasonStopNotPositive = "stop_not_positive"
)

// 공통 규칙 상수(v4 §1, design D7). 사람이 바꿀 수 있게 한곳에 모음.
var (
	seedCash      = map[Market]string{MarketKR: "3000000", MarketUS: "100.00"} // 시드: 원화 3,000,000 + 달러 100, 환전 없음
	cashMin       = ratio("0.2")                                               // 현금 20% 이상
	stockMax      = ratio("0.4")                                               // 종목(같은 업종 묶음) 40%
	usBelow200Cap = ratio("0.5")                                               // US 레인 A: 나스닥(ONEQ) 200일선 아래면 총 노출 50%
	newBuysPerDay = 2                                                          // 하루 신규 매수 2건
)

// 시장별 단위: 금액(KR 원, US 센트), 수량(KR 1주, US 0.0001주), 계산 가격(KR 원, US 센트).
var (
	moneyUnit   = map[Market]*big.Rat{MarketKR: ratio("1"), MarketUS: ratio("0.01")}
	moneyDigits = map[Market]int{MarketKR: 0, MarketUS: 2}
	qtyUnit     = map[Market]*big.Rat{MarketKR: ratio("1"), MarketUS: ratio("0.0001")}
	qtyDigits   = map[Market]int{MarketKR: 0, MarketUS: 4}
	priceUnit   = map[Market]*big.Rat{MarketKR: ratio("1"), MarketUS: ratio("0.01")}
	priceDigits = map[Market]int{MarketKR: 0, MarketUS: 2}
)

// Ledger 는 세 계좌와 시장별 진행 상태임. 하루 전진 함수의 입출력이며 직렬화는 결정적(구조체 필드 순서, 맵 키 정렬, 슬라이스 정렬)임.
type Ledger struct {
	Accounts []Account                 `json:"accounts"` // A, B, B-noavg 순
	Progress map[Market]MarketProgress `json:"progress"`
}

// MarketProgress 는 시장 하나의 마지막 진행 지점임. 체결 단계 없이 신호 단계를 부르는 것을 막는 데 씀.
type MarketProgress struct {
	Date       string       `json:"date"`
	Stage      string       `json:"stage"`       // StageFills = 체결 단계까지, StageDone = 하루 끝
	Regime     RegimeResult `json:"regime"`      // 마지막 신호 시점(Stage done 의 Date 장 마감) 국면 — 판정 불가면 방어(체결 상한에 씀)
	LastJudged RegimeResult `json:"last_judged"` // 마지막으로 판정된 국면(데이터 결손 판정 불가일은 건너뜀) — 악화 비교의 기준
}

const (
	StageFills = "fills"
	StageDone  = "done"
)

// Account 는 종이 계좌 하나임.
type Account struct {
	ID         string            `json:"id"`
	Cash       map[Market]string `json:"cash"`
	Positions  []Position        `json:"positions"`   // 시장·종목 순 정렬
	Orders     []Order           `json:"orders"`      // 다음 거래일에 낼 주문(매수는 우선순위 순, 미체결 시가 매도는 이월)
	Stops      []StopRecord      `json:"stops"`       // 손절 뒤 재진입 대기
	HoldCounts map[string]int    `json:"hold_counts"` // "<시장>:<사유>" 별 누적 보류·판정 불가 건수(리포트용)
}

// Position 은 보유 종목 하나임. 평단은 수수료를 뺀 매수 단가의 가중 평균(4자리 반올림)이고, 매도로는 바뀌지 않음.
type Position struct {
	Market    Market `json:"market"`
	Symbol    string `json:"symbol"`
	Sector    string `json:"sector"`
	Qty       string `json:"qty"`
	AvgPrice  string `json:"avg_price"`
	Invested  string `json:"invested"` // 이 포지션을 연 뒤 매수 금액 누계(수수료 제외, 매도로 줄지 않음)
	EntryDate string `json:"entry_date"`
	// 포지션을 열 때 한 번 정하고 그 뒤 어떤 매수 · 날짜로도 바꾸지 않는 값(사람 결정 D10 78 · 79).
	EntryPrice string `json:"entry_price"` // 첫 진입 체결가
	EntryATR   string `json:"entry_atr"`   // 진입 주문을 만든 신호일 D 의 ATR14 — big.Rat 분수 표기(예: "54500/7"), 10진 반올림이 손절 · 단계 맞춤을 흔들지 않게 정확히 둠
	StopPrice  string `json:"stop_price"`  // 손절선 = 첫 진입 체결가 − 3 × 진입 ATR(가격 단위 half-even) — 평단 · 당일 ATR 과 무관
	// 레인 A
	Target    string `json:"target,omitempty"`     // 목표가 = min(52주 고가, 첫 매입가 + 2 × 진입 ATR)(52주 고가 ≤ 첫 매입가면 2 ATR 쪽)
	TargetHit bool   `json:"target_hit,omitempty"` // 목표가 1/2 익절을 마침 → 나머지는 20일선 이탈까지
	Inverse   bool   `json:"inverse,omitempty"`    // 역배열에서 1/3 로 진입함(20일선 회복 2차 → 60일선 회복 3차)
	Tranche   int    `json:"tranche,omitempty"`    // 레인 A 차수
	// 레인 B
	Legs         int    `json:"legs,omitempty"`
	LastLegPrice string `json:"last_leg_price,omitempty"`
	LastLegDate  string `json:"last_leg_date,omitempty"`
	Tranches     int    `json:"averaging_tranches,omitempty"`
	SellSteps    int    `json:"sell_steps,omitempty"` // 「현재 평단 + k × 진입 ATR」 7 단계 분할 매도 중 마친 단계 수
	// 공통
	LastBuyPrice        string `json:"last_buy_price"`
	LastBuyQty          string `json:"last_buy_qty"`
	DividendUnreflected bool   `json:"dividend_unreflected,omitempty"` // 보유 중 배당 정보를 못 얻은 적이 있음(배당 미반영)
	// StopUnjudged 는 손절을 못 잰 구간(결함 봉 · 그날 분봉 없음)이 생겼음 — 다음 유효 봉에서 바로 재고 거기서 체결된 손절만
	// delayed_stop 으로 표시함(사용자 넷째 답 5번). 유효 봉을 한 번 재거나 포지션이 닫히면 지워짐. 날을 넘기므로 원장 필드임.
	StopUnjudged bool `json:"stop_unjudged,omitempty"`
}

// Order 는 다음 거래일에 낼 주문임(신호는 D 일 장 마감 뒤, 주문은 D+1 일 — design D4·D8).
// 레인 B 매수는 Leg 와 AveragingTranche 중 정확히 하나만 가짐(CheckRecords 가 거부).
type Order struct {
	Market           Market `json:"market"`
	Symbol           string `json:"symbol"`
	Sector           string `json:"sector,omitempty"`
	Side             string `json:"side"`
	Kind             string `json:"kind"`
	Budget           string `json:"budget,omitempty"` // 매수 예산 금액(신호 시점 총자산 기준). 수량 = 예산 ÷ 체결가 내림
	Qty              string `json:"qty,omitempty"`    // 물타기 수량(고정) · 매도 수량
	Limit            string `json:"limit,omitempty"`
	New              bool   `json:"new,omitempty"` // 신규 포지션(하루 2건에 셈)
	Leg              int    `json:"leg,omitempty"`
	AveragingTranche int    `json:"averaging_tranche,omitempty"`
	Tranche          int    `json:"tranche,omitempty"`
	Inverse          bool   `json:"inverse,omitempty"`
	High52           string `json:"high52,omitempty"`
	ATR              string `json:"atr,omitempty"` // 신규 포지션 주문만: 신호일 D 의 ATR14(분수 표기) — 체결 때 포지션의 진입 ATR 이 됨(D10 78 · 81)
	Reason           string `json:"reason,omitempty"`
	SignalDate       string `json:"signal_date"`
}

// StopRecord 는 손절된 종목의 재진입 대기 기록임.
type StopRecord struct {
	Market Market `json:"market"`
	Symbol string `json:"symbol"`
	Date   string `json:"date"`
}

// Trade 는 체결 하나임. 계좌 ID 를 싣지 않음 — B 와 B-noavg 의 거래 기록을 바이트로 비교할 수 있게 함.
type Trade struct {
	Market           Market `json:"market"`
	Symbol           string `json:"symbol"`
	Side             string `json:"side"`
	Kind             string `json:"kind"`
	Reason           string `json:"reason,omitempty"`
	Level            string `json:"level,omitempty"` // 손절 · 익절 체결의 규칙 가격(손절선 · 목표가 · 단계 가격) — 리포트가 사유 문장에 넣음(D10 81 G6)
	Label            string `json:"label,omitempty"` // 체결 분봉 이름표(현지 HH:MM)
	Price            string `json:"price"`
	Qty              string `json:"qty"`
	Amount           string `json:"amount"` // 가격 × 수량(금액 단위 반올림)
	Fee              string `json:"fee"`    // costs.DefaultModel 수수료 + 세금(환전 비용 제외 — 환전하지 않음)
	Leg              int    `json:"leg,omitempty"`
	AveragingTranche int    `json:"averaging_tranche,omitempty"`
	Tranche          int    `json:"tranche,omitempty"`
	AvgPrice         string `json:"avg_price"`    // 체결 뒤 평단
	PositionQty      string `json:"position_qty"` // 체결 뒤 보유 수량
	Invested         string `json:"invested"`     // 체결 뒤 투입 금액
}

// Event 는 체결이 아닌 기록(보류·판정 불가·갭 미적용·물타기 소진·준비 등)임.
type Event struct {
	Account string `json:"account,omitempty"`
	Market  Market `json:"market"`
	Symbol  string `json:"symbol,omitempty"`
	Kind    string `json:"kind"`
	Reason  string `json:"reason,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// 사건 종류
const (
	EventHeld                = "held"                 // 주문이 체결되지 않음(사유)
	EventExitUnavailable     = "exit_unavailable"     // 그날 청산 판정 불가(분봉 없음 등)
	EventGapNotApplied       = "gap_not_applied"      // 「판정 불가 — 갭 조건 미적용」
	EventBuyReduced          = "buy_reduced"          // 체결 시점 현금·상한 재확인으로 수량을 줄임
	EventAveragingExhausted  = "averaging_exhausted"  // 3차를 마친 종목에 넷째 물타기 조건
	EventAveragingBlocked    = "averaging_blocked"    // 논리 손절 사유(또는 판정 불가) · ATR14 결측(atr_unavailable, D10 77)으로 물타기 금지
	EventNotHeld             = "not_held"             // 규칙을 통과했지만 사지 않음(하루 2건·국면 악화·실적 구간 등)
	EventSignalUnavailable   = "signal_unavailable"   // 그날 신호 계산 불가(일봉 없음 등)
	EventDividend            = "dividend"             // 배당 현금 적립
	EventDividendUnreflected = "dividend_unreflected" // 배당 미반영(정보 없음)
	EventRegimeReduce        = "regime_reduce"        // 국면 악화일 레인 A 축소 기록(이전→새 국면, 상한, 노출, 사유 매도 몫, 추가 축소 몫)
	EventMinuteInvalid       = "minute_invalid"       // 종목·날마다 값 결함 분봉을 버림(버린 봉 수 · 첫 결함 이름표)

	DetailGapNotApplied = "판정 불가 — 갭 조건 미적용"
)

// DayLog 는 한 단계의 결과 기록임. Trades 는 계좌 ID 별 체결 목록.
type DayLog struct {
	Trades  map[string][]Trade `json:"trades"`
	Events  []Event            `json:"events"`
	Signals []CandidateSignal  `json:"signals,omitempty"` // 레인별 후보 판정(신호 단계)
}

func (l *DayLog) merge(o DayLog) {
	if l.Trades == nil {
		l.Trades = map[string][]Trade{}
	}
	for id, ts := range o.Trades {
		l.Trades[id] = append(l.Trades[id], ts...)
	}
	l.Events = append(l.Events, o.Events...)
	l.Signals = append(l.Signals, o.Signals...)
}

// NewLedger 는 같은 시드의 세 계좌를 만듦.
func NewLedger() Ledger {
	l := Ledger{Progress: map[Market]MarketProgress{}}
	for _, id := range []string{AccountA, AccountB, AccountBNoAvg} {
		l.Accounts = append(l.Accounts, Account{
			ID:         id,
			Cash:       map[Market]string{MarketKR: seedCash[MarketKR], MarketUS: seedCash[MarketUS]},
			Positions:  []Position{},
			Orders:     []Order{},
			Stops:      []StopRecord{},
			HoldCounts: map[string]int{},
		})
	}
	return l
}

func laneOf(id string) string {
	if id == AccountA {
		return "A"
	}
	return "B"
}

// CheckRecords 는 상태 쓰기 전 관문임: 계좌 구성·숫자 형식, 그리고 매수 기록의 필드 분리를 확인함.
// 레인 B 매수(주문·체결)는 leg 와 averaging_tranche 중 정확히 하나, B-noavg 는 물타기 0, A 는 둘 다 없음.
func CheckRecords(l Ledger, log DayLog) error {
	ids := []string{AccountA, AccountB, AccountBNoAvg}
	if len(l.Accounts) != len(ids) {
		return fmt.Errorf("a233: ledger has %d accounts, want %d", len(l.Accounts), len(ids))
	}
	for i, a := range l.Accounts {
		if a.ID != ids[i] {
			return fmt.Errorf("a233: account %d is %q, want %q", i, a.ID, ids[i])
		}
		for _, m := range []Market{MarketKR, MarketUS} {
			if _, err := parseDecimal("cash", a.Cash[m]); err != nil {
				return fmt.Errorf("a233: account %s %s: %w", a.ID, m, err)
			}
		}
		seen := map[string]bool{}
		for _, p := range a.Positions {
			if _, ok := markets[p.Market]; !ok {
				return fmt.Errorf("a233: account %s position %s: unknown market %q", a.ID, p.Symbol, p.Market)
			}
			// 같은 종목 두 줄이면 position() 이 앞 줄만 보아 뒤 줄은 청산되지 않음 → 거절.
			if key := string(p.Market) + ":" + p.Symbol; seen[key] {
				return fmt.Errorf("a233: account %s holds %s twice", a.ID, key)
			} else {
				seen[key] = true
			}
			// 레인 B 포지션은 늘 레그 1 로 열리므로 레그 기록이 있어야 함(레그 판정이 읽음).
			if a.ID != AccountA && (p.Legs < 1 || p.LastLegPrice == "" || p.LastLegDate == "") {
				return fmt.Errorf("a233: account %s position %s: lane B position without leg record", a.ID, p.Symbol)
			}
			if _, err := parseDecimal("invested", p.Invested); err != nil {
				return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
			}
			// 수량·평단·직전 매수는 양수여야 함(0 이면 단계 가격이 0 이 되고 손익 비율 나눗셈이 깨짐).
			// 진입가·손절선·진입 ATR 도 있어야 함 — 없으면 손절 없는 포지션이라 읽을 때 거절(D10 78 · 79, 손절선은 저장 값만 읽음).
			for name, v := range map[string]string{"qty": p.Qty, "avg_price": p.AvgPrice, "last_buy_price": p.LastBuyPrice, "last_buy_qty": p.LastBuyQty,
				"entry_price": p.EntryPrice, "stop_price": p.StopPrice} {
				if _, err := parsePrice(name, v); err != nil {
					return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
				}
			}
			if _, err := parseATR("entry_atr", p.EntryATR); err != nil {
				return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
			}
			for name, v := range map[string]string{"target": p.Target, "last_leg_price": p.LastLegPrice} {
				if v == "" {
					continue
				}
				if _, err := parsePrice(name, v); err != nil {
					return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
				}
			}
		}
		for _, o := range a.Orders {
			if err := checkOrderShape(a.ID, o); err != nil {
				return err
			}
			for name, v := range map[string]string{"budget": o.Budget, "qty": o.Qty, "limit": o.Limit, "high52": o.High52} {
				if v == "" {
					continue
				}
				if _, err := parseDecimal(name, v); err != nil {
					return fmt.Errorf("a233: account %s order %s: %w", a.ID, o.Symbol, err)
				}
			}
			if o.ATR != "" {
				if _, err := parseATR("atr", o.ATR); err != nil {
					return fmt.Errorf("a233: account %s order %s: %w", a.ID, o.Symbol, err)
				}
			}
			if o.Side == SideBuy {
				if err := checkBuyFields(a.ID, o.Symbol, o.Leg, o.AveragingTranche); err != nil {
					return err
				}
			}
		}
	}
	for id, ts := range log.Trades {
		if id != AccountA && id != AccountB && id != AccountBNoAvg {
			return fmt.Errorf("a233: trades for unknown account %q", id)
		}
		for _, t := range ts {
			// 지연 손절 표시는 손절 매도에만 붙음(익절·시가 매도에 붙으면 리포트가 지연 손절을 잘못 셈).
			if t.Reason == TradeReasonDelayedStop && (t.Kind != TradeStop || t.Side != SideSell) {
				return fmt.Errorf("a233: account %s trade %s %s: delayed_stop on a non-stop trade", id, t.Symbol, t.Kind)
			}
			if t.Side == SideBuy {
				if err := checkBuyFields(id, t.Symbol, t.Leg, t.AveragingTranche); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkOrderShape 는 주문 종류마다 하루 전진이 읽는 필드가 있는지 확인함(빈 값은 뒤에서 mustRat panic 이 되므로 여기서 거절).
// 매도 = 시가 매도 + 수량, 물타기 = 지정가 + 고정 수량, 그 밖 매수 = 예산(레인 A 시장가 진입, 레인 B 레그는 지정가 + 예산).
// 새 포지션을 여는 매수는 진입 ATR 이 있어야 함(체결 때 손절선을 정함 — D10 78 · 79).
func checkOrderShape(id string, o Order) error {
	bad := func(why string) error { return fmt.Errorf("a233: account %s order %s: %s", id, o.Symbol, why) }
	if _, ok := markets[o.Market]; !ok {
		return bad(fmt.Sprintf("unknown market %q", o.Market))
	}
	switch {
	case o.Side == SideSell:
		if o.Kind != OrderOpen || o.Qty == "" {
			return bad("sell needs kind open and qty")
		}
	case o.Side != SideBuy:
		return bad(fmt.Sprintf("unknown side %q", o.Side))
	case o.AveragingTranche > 0:
		if o.Kind != OrderLimit || o.Qty == "" || o.Limit == "" {
			return bad("averaging buy needs kind limit, qty and limit")
		}
	case o.New && o.ATR == "":
		return bad("new position buy needs atr")
	case id == AccountA:
		if o.Kind != OrderEntry || o.Budget == "" {
			return bad("lane A buy needs kind entry and budget")
		}
	default:
		if o.Kind != OrderLimit || o.Budget == "" || o.Limit == "" {
			return bad("lane B leg needs kind limit, budget and limit")
		}
	}
	return nil
}

// checkBuyFields 는 매수 하나의 leg·averaging_tranche 필드 분리를 확인함(design D6, spec 「한 매수가 두 필드를 가짐」).
func checkBuyFields(id, symbol string, leg, tranche int) error {
	switch {
	case leg < 0 || leg > 3 || tranche < 0 || tranche > maxAveraging:
		return fmt.Errorf("a233: account %s buy %s: leg %d / averaging_tranche %d out of range", id, symbol, leg, tranche)
	case id == AccountA && (leg != 0 || tranche != 0):
		return fmt.Errorf("a233: account A buy %s carries lane B fields", symbol)
	case id != AccountA && (leg == 0) == (tranche == 0):
		return fmt.Errorf("a233: account %s buy %s must carry exactly one of leg (%d) and averaging_tranche (%d)", id, symbol, leg, tranche)
	case id == AccountBNoAvg && tranche != 0:
		return fmt.Errorf("a233: account B-noavg buy %s carries averaging_tranche %d", symbol, tranche)
	}
	return nil
}

// cloneLedger 는 깊은 사본임(JSON 왕복 — 상태가 전부 직렬화 가능한 값이라 결과가 같음).
func cloneLedger(l Ledger) (Ledger, error) {
	b, err := json.Marshal(l)
	if err != nil {
		return Ledger{}, err
	}
	var out Ledger
	if err := json.Unmarshal(b, &out); err != nil {
		return Ledger{}, err
	}
	if out.Progress == nil {
		out.Progress = map[Market]MarketProgress{}
	}
	for i := range out.Accounts {
		a := &out.Accounts[i]
		if a.Positions == nil {
			a.Positions = []Position{}
		}
		if a.Orders == nil {
			a.Orders = []Order{}
		}
		if a.Stops == nil {
			a.Stops = []StopRecord{}
		}
		if a.HoldCounts == nil {
			a.HoldCounts = map[string]int{}
		}
	}
	return out, nil
}

// --- 수 다루기 ---------------------------------------------------------------

// mustRat 은 CheckRecords 를 통과한 상태 문자열을 읽음(통과 뒤에는 실패할 수 없으므로 실패는 결함 — panic).
func mustRat(v string) *big.Rat {
	r, err := parseDecimal("state", v)
	if err != nil {
		panic(err)
	}
	return r
}

// floorTo·ceilTo·roundTo 는 음 아닌 x 를 unit 의 배수로 내림·올림·반올림(half-up)함.
func floorTo(x, unit *big.Rat) *big.Rat {
	q := quo(x, unit)
	n := new(big.Int).Quo(q.Num(), q.Denom())
	return mul(new(big.Rat).SetInt(n), unit)
}

func ceilTo(x, unit *big.Rat) *big.Rat {
	f := floorTo(x, unit)
	if f.Cmp(x) < 0 {
		f.Add(f, unit)
	}
	return f
}

func roundTo(x, unit *big.Rat) *big.Rat {
	return floorTo(add(x, quo(unit, ratio("2"))), unit)
}

// roundHalfEven 은 음 아닌 x 를 unit 의 배수로 반올림하되 정확히 반이면 짝수 배수 쪽으로 감(파이썬 round 와 같음).
// 물타기 발동가 · 손절선 · 목표가 · 분할 매도 단계 가격의 맞춤(사람 결정 D10 77 · 78 · 81 — 시험값 155,036 − 1.5 × 8,093 = 142,896.5 → 142,896).
// roundTo(0.5 올림)는 142,897 을 냄.
func roundHalfEven(x, unit *big.Rat) *big.Rat {
	f := floorTo(x, unit)
	switch sub(x, f).Cmp(quo(unit, ratio("2"))) {
	case 1:
		f.Add(f, unit)
	case 0:
		if quo(f, unit).Num().Bit(0) == 1 { // 내린 쪽이 홀수 배수면 짝수 배수는 위쪽
			f.Add(f, unit)
		}
	}
	return f
}

// atrFraction 은 진입 ATR 저장 표기 중 분수 꼴임(big.Rat.RatString 이 내는 「정수/정수」). 10진 표기는 plainDecimal 로 받음.
var atrFraction = regexp.MustCompile(`^[0-9]+/[0-9]+$`)

// parseATR 은 진입 ATR(주문 · 포지션)을 읽음: 10진수 또는 정수 분수, 양수만(0 이면 손절선 = 진입가라 진입 즉시 손절이 됨).
func parseATR(field, v string) (*big.Rat, error) {
	if !plainDecimal.MatchString(v) && !atrFraction.MatchString(v) {
		return nil, fmt.Errorf("a233: bad %s value %q", field, v)
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok || r.Sign() <= 0 {
		return nil, fmt.Errorf("a233: %s must be a positive number, got %q", field, v)
	}
	return r, nil
}

// mustATR 은 CheckRecords 를 통과한 진입 ATR 을 읽음(통과 뒤 실패는 결함 — panic).
func mustATR(v string) *big.Rat {
	r, err := parseATR("state atr", v)
	if err != nil {
		panic(err)
	}
	return r
}

// stopLine 은 손절선 = 진입가 − 3 × 진입 ATR 을 가격 단위의 가까운 값(절반은 짝수 쪽)으로 맞춘 값임(사람 결정 D10 78 · 79 · 81).
// 0 이하면 손절이 서지 않는 포지션이라 ok=false — 신호 단계는 진입 주문을 만들지 않고 체결 단계는 오류로 멈춤.
func stopLine(m Market, entry, atr *big.Rat) (*big.Rat, bool) {
	raw := sub(entry, mul(stopATRMult, atr))
	if raw.Sign() <= 0 {
		return nil, false
	}
	s := roundHalfEven(raw, priceUnit[m])
	return s, s.Sign() > 0
}

func fmtMoney(m Market, x *big.Rat) string { return x.FloatString(moneyDigits[m]) }
func fmtQty(m Market, x *big.Rat) string   { return x.FloatString(qtyDigits[m]) }
func fmtPrice(m Market, x *big.Rat) string { return x.FloatString(priceDigits[m]) }
func fmtAvg(x *big.Rat) string             { return roundTo(x, ratio("0.0001")).FloatString(4) }

func minRat(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

// --- 비용 --------------------------------------------------------------------

var costModel = costs.DefaultModel()

func costsMarket(m Market) costs.Market {
	if m == MarketUS {
		return costs.MarketUS
	}
	return costs.MarketKR
}

// tradeFee 는 한 레그의 비용 = costs.DefaultModel 의 수수료 + 세금(그 시장 금액 단위 반올림)임.
// 환전 비용(FXFee)은 계좌가 환전하지 않으므로 넣지 않음(design D4). costs 내부는 float 이라 반환 문자열을 10진수로 읽음.
func tradeFee(m Market, side costs.Side, notional *big.Rat) (*big.Rat, error) {
	tc, err := costModel.EstimateTradeCost(fmtMoney(m, notional), side, costsMarket(m))
	if err != nil {
		return nil, err
	}
	c, err := parseDecimal("commission", tc.Commission)
	if err != nil {
		return nil, err
	}
	t, err := parseDecimal("tax", tc.Tax)
	if err != nil {
		return nil, err
	}
	return roundTo(add(c, t), moneyUnit[m]), nil
}

// --- 계좌 조작 ---------------------------------------------------------------

func (a *Account) cash(m Market) *big.Rat { return mustRat(a.Cash[m]) }

func (a *Account) position(m Market, symbol string) (int, bool) {
	for i, p := range a.Positions {
		if p.Market == m && p.Symbol == symbol {
			return i, true
		}
	}
	return -1, false
}

func (a *Account) count(m Market, reason string) { a.HoldCounts[string(m)+":"+reason]++ }

func (a *Account) sortPositions() {
	sort.Slice(a.Positions, func(i, j int) bool {
		if a.Positions[i].Market != a.Positions[j].Market {
			return a.Positions[i].Market < a.Positions[j].Market
		}
		return a.Positions[i].Symbol < a.Positions[j].Symbol
	})
}

// equity 는 시장 m 의 총자산 = 현금 + Σ 보유 수량 × 평가 가격임. 평가 가격이 없는 보유 종목이 있으면 ok=false(계산하지 않음).
// exposure 는 보유 평가액 합, group 은 업종별 평가액, value 는 종목별 평가액.
type book struct {
	equity, exposure *big.Rat
	group, value     map[string]*big.Rat
}

func (a *Account) book(m Market, marks map[string]*big.Rat) (book, bool) {
	b := book{equity: a.cash(m), exposure: new(big.Rat), group: map[string]*big.Rat{}, value: map[string]*big.Rat{}}
	for _, p := range a.Positions {
		if p.Market != m {
			continue
		}
		px, ok := marks[p.Symbol]
		if !ok {
			return book{}, false
		}
		v := mul(mustRat(p.Qty), px)
		b.equity.Add(b.equity, v)
		b.exposure.Add(b.exposure, v)
		b.value[p.Symbol] = v
		if g, ok := b.group[p.Sector]; ok {
			b.group[p.Sector] = add(g, v)
		} else {
			b.group[p.Sector] = v
		}
	}
	return b, true
}

// buyRoom 은 상한들이 허용하는 최대 매수 금액(수수료 제외)과 그 값을 정한 상한 이름임.
// 현금 20%: 금액 + 수수료 ≤ 현금 − 20%×총자산. 국면 상한: 노출 + 금액 ≤ cap × 총자산.
// 종목 40%: 같은 업종 평가액 + 금액 ≤ 40% × 총자산(같은 업종 두 종목은 한 종목으로 셈).
// legCap(레인 B 정규 레그만): 그 종목 평가액 + 금액 ≤ 30% × 총자산.
func buyRoom(m Market, b book, cash *big.Rat, sector, symbol string, regimeCap, legCap *big.Rat) (*big.Rat, string, error) {
	rate, err := tradeFee(m, costs.SideBuy, ratio("1000000"))
	if err != nil {
		return nil, "", err
	}
	feeRate := quo(rate, ratio("1000000"))
	rooms := []struct {
		name string
		v    *big.Rat
	}{
		{"cash_floor", quo(sub(cash, mul(cashMin, b.equity)), add(ratio("1"), feeRate))},
		{"regime_cap", sub(mul(regimeCap, b.equity), b.exposure)},
		{"stock_cap", sub(mul(stockMax, b.equity), orZero(b.group[sector]))},
	}
	if legCap != nil {
		rooms = append(rooms, struct {
			name string
			v    *big.Rat
		}{"leg_cap", sub(mul(legCap, b.equity), orZero(b.value[symbol]))})
	}
	best, name := rooms[0].v, rooms[0].name
	for _, r := range rooms[1:] {
		if r.v.Cmp(best) < 0 {
			best, name = r.v, r.name
		}
	}
	if best.Sign() < 0 {
		best = new(big.Rat)
	}
	return best, name, nil
}

func orZero(r *big.Rat) *big.Rat {
	if r == nil {
		return new(big.Rat)
	}
	return r
}

// fitsCash 는 수수료까지 넣은 매수가 현금 20% 바닥을 지키는지 봄(반올림 뒤 실제 값으로 확인).
func fitsCash(m Market, b book, cash, notional *big.Rat) (bool, *big.Rat, error) {
	fee, err := tradeFee(m, costs.SideBuy, notional)
	if err != nil {
		return false, nil, err
	}
	return add(notional, fee).Cmp(sub(cash, mul(cashMin, b.equity))) <= 0, fee, nil
}

// buyFill 은 체결가·수량으로 매수를 장부에 반영하고 체결 기록을 돌려줌(현금·상한 확인은 호출자 몫).
// 포지션이 없으면 openPosition 으로 진입 기록(진입가 · 진입 ATR · 손절선 · 레인 A 목표가)을 한 번 정하고, 있으면 그 기록은 건드리지 않음 —
// 레그 2 · 3 · 차수 · 물타기는 평단 · 수량만 바꿈(D10 79 1번). 진입 기록을 못 정하면 장부를 바꾸기 전에 오류.
func (a *Account) buyFill(o Order, date, price, label string, qty, fee *big.Rat) (Trade, error) {
	m := o.Market
	px := mustRat(price)
	reason := ""
	i, ok := a.position(m, o.Symbol)
	if !ok {
		np, why, err := openPosition(a.ID, o, date, price)
		if err != nil {
			return Trade{}, err
		}
		reason = why
		a.Positions = append(a.Positions, np)
		a.sortPositions()
		i, _ = a.position(m, o.Symbol)
	}
	notional := roundTo(mul(px, qty), moneyUnit[m])
	a.Cash[m] = fmtMoney(m, sub(sub(a.cash(m), notional), fee))
	p := &a.Positions[i]
	oldQty := mustRat(p.Qty)
	newQty := add(oldQty, qty)
	avg := quo(add(mul(mustRat(p.AvgPrice), oldQty), mul(px, qty)), newQty)
	p.Qty, p.AvgPrice = fmtQty(m, newQty), fmtAvg(avg)
	p.Invested = fmtMoney(m, add(mustRat(p.Invested), notional))
	p.LastBuyPrice, p.LastBuyQty = price, fmtQty(m, qty)
	switch {
	case o.Leg > 0:
		p.Legs, p.LastLegPrice, p.LastLegDate = o.Leg, price, date
	case o.AveragingTranche > 0:
		p.Tranches = o.AveragingTranche
	}
	if o.Tranche > 0 {
		p.Tranche = o.Tranche
	}
	kind := TradeEntry
	if o.Kind == OrderLimit {
		kind = TradeLimit
	}
	return Trade{Market: m, Symbol: o.Symbol, Side: SideBuy, Kind: kind, Reason: reason, Label: label, Price: price, Qty: fmtQty(m, qty),
		Amount: fmtMoney(m, notional), Fee: fmtMoney(m, fee), Leg: o.Leg, AveragingTranche: o.AveragingTranche, Tranche: o.Tranche,
		AvgPrice: p.AvgPrice, PositionQty: p.Qty, Invested: p.Invested}, nil
}

// openPosition 은 진입 주문 체결로 새 포지션을 엶(사람 결정 D10 78 · 79): 진입가 = 체결가, 진입 ATR = 주문에 실린 신호일 ATR14(다시 계산 안 함),
// 손절선 = 체결가 − 3 × 진입 ATR, 레인 A 목표가 = laneATarget. 레인 A 진입은 52주 고가 ≤ 체결가이면 그 표시를 돌려줌(진입 체결 사유).
// 진입 ATR 이 없거나 손절선이 0 이하면 손절 없는 포지션이 되므로 만들지 않고 오류 — 신호 단계가 이미 걸렀으므로 닿으면 결함.
func openPosition(id string, o Order, date, price string) (Position, string, error) {
	m := o.Market
	px := mustRat(price)
	atr, err := parseATR("order atr", o.ATR)
	if err != nil {
		return Position{}, "", fmt.Errorf("a233: account %s opens %s without a usable entry atr: %w", id, o.Symbol, err)
	}
	stop, ok := stopLine(m, px, atr)
	if !ok {
		return Position{}, "", fmt.Errorf("a233: account %s opens %s with a stop line at or below zero (fill %s, atr %s)", id, o.Symbol, price, o.ATR)
	}
	p := Position{Market: m, Symbol: o.Symbol, Sector: o.Sector, Qty: "0", AvgPrice: "0", Invested: "0", EntryDate: date,
		EntryPrice: price, EntryATR: atr.RatString(), StopPrice: fmtPrice(m, stop)}
	why := ""
	if laneOf(id) == "A" {
		p.Inverse = o.Inverse
		p.Target, why = laneATarget(m, o.High52, px, atr)
	}
	return p, why, nil
}

// sellFill 은 보유 종목 일부·전부를 price 에 팔아 장부에 반영함. 수량이 0 이 되면 포지션을 지움.
func (a *Account) sellFill(m Market, symbol string, qty *big.Rat, price, kind, reason, label string) (Trade, error) {
	i, ok := a.position(m, symbol)
	if !ok {
		return Trade{}, fmt.Errorf("a233: account %s sells %s it does not hold", a.ID, symbol)
	}
	p := &a.Positions[i]
	held := mustRat(p.Qty)
	qty = minRat(qty, held)
	notional := roundTo(mul(mustRat(price), qty), moneyUnit[m])
	fee, err := tradeFee(m, costs.SideSell, notional)
	if err != nil {
		return Trade{}, err
	}
	a.Cash[m] = fmtMoney(m, sub(add(a.cash(m), notional), fee))
	rest := sub(held, qty)
	p.Qty = fmtQty(m, rest)
	t := Trade{Market: m, Symbol: symbol, Side: SideSell, Kind: kind, Reason: reason, Label: label, Price: price, Qty: fmtQty(m, qty),
		Amount: fmtMoney(m, notional), Fee: fmtMoney(m, fee), AvgPrice: p.AvgPrice, PositionQty: p.Qty, Invested: p.Invested}
	if rest.Sign() == 0 {
		a.Positions = append(a.Positions[:i], a.Positions[i+1:]...)
	}
	return t, nil
}

// --- 장중 청산(사람 결정 1a) -------------------------------------------------

// 레인별 청산 상수(proposal 레인 A·B 규칙, 사람 결정 D10 78 · 79 — 옛 평단 −12% · −15% 손절, 목표 +20%, 단계 +3% 를 진입 ATR 로 바꿈).
var (
	stopATRMult   = ratio("3") // 손절선 = 첫 진입 체결가 − 3 × 진입 ATR(A · B 같음), 포지션을 열 때 한 번 정하고 불변
	targetATRMult = ratio("2") // 레인 A 목표가 = min(52주 고가, 첫 매입가 + 2 × 진입 ATR)
	laneBSteps    = 7          // 레인 B 분할 매도 k 단계(1..7) = 현재 평단 + k × 진입 ATR, 단계마다 남은 수량 ÷ 남은 단계 수
	maxAveraging  = 3
)

// stopAt 은 한 체결 분봉에서 보유 종목 하나의 손절을 잼(장중 정지 주문): 저가 ≤ 손절가면 전량을 min(손절가, 그 분봉 시가)에 팔고
// 재진입 대기 기록을 남김. 손절가는 포지션을 열 때 저장한 손절선(첫 진입 체결가 − 3 × 진입 ATR)만 읽음 — 물타기 · 레그로 평단이 바뀌어도,
// 그 뒤 ATR 이 변해도 그대로(사람 결정 D10 79 1번: 평단을 따라 내려가는 손절선은 손실을 숨김).
func (a *Account) stopAt(m Market, symbol string, bar minuteBar, date string) (Trade, bool, error) {
	i, ok := a.position(m, symbol)
	if !ok {
		return Trade{}, false, nil
	}
	p := a.Positions[i]
	stop := mustRat(p.StopPrice)
	// 못 잰 구간 뒤 첫 유효 봉: 판정·체결가는 같고 체결되면 지연 손절 표시, 안 닿으면 표시를 풂(한 번 잼).
	reason := ""
	if p.StopUnjudged {
		reason = TradeReasonDelayedStop
	}
	if bar.low.Cmp(stop) > 0 {
		a.Positions[i].StopUnjudged = false
		return Trade{}, false, nil
	}
	price := fmtPrice(m, stop)
	if bar.open.Cmp(stop) < 0 {
		price = bar.raw.Open
	}
	t, err := a.sellFill(m, symbol, mustRat(p.Qty), price, TradeStop, reason, bar.label())
	if err != nil {
		return Trade{}, false, err
	}
	t.Level = p.StopPrice
	a.Stops = append(a.Stops, StopRecord{Market: m, Symbol: symbol, Date: date})
	return t, true, nil
}

// takeProfitAt 은 한 체결 분봉에서 보유 종목 하나의 익절을 잼: 레인 A 는 저장한 목표가 1/2(한 번만), 레인 B 는 k 단계 = 현재 평단 + k × 진입 ATR
// (가격 단위 half-even, 사람 결정 D10 78 · 79 4번 — 물타기로 평단이 내려가면 단계도 내려감, 그 체결에는 avg_lowered 표시)
// (한 분봉에 여러 단계가 닿으면 단계마다 그 지정가에 체결, 단계 수량 = 남은 수량 ÷ 남은 단계 수 올림 — 수량 규칙은 그대로).
func (a *Account) takeProfitAt(m Market, symbol string, bar minuteBar) ([]Trade, error) {
	i, ok := a.position(m, symbol)
	if !ok {
		return nil, nil
	}
	p := a.Positions[i]
	if laneOf(a.ID) == "A" {
		if p.TargetHit || p.Target == "" || bar.high.Cmp(mustRat(p.Target)) < 0 {
			return nil, nil
		}
		half := ceilTo(quo(mustRat(p.Qty), ratio("2")), qtyUnit[m])
		t, err := a.sellFill(m, symbol, half, p.Target, TradeTakeProfit, "target_half", bar.label())
		if err != nil {
			return nil, err
		}
		t.Level = p.Target
		if j, ok := a.position(m, symbol); ok {
			a.Positions[j].TargetHit = true
		}
		return []Trade{t}, nil
	}
	avg, atr := mustRat(p.AvgPrice), mustATR(p.EntryATR)
	// 물타기는 직전 매수가보다 아래에서만 사므로 한 번이라도 체결됐으면 평단이 내려가 있음 → 그 단계 체결에 표시(D10 79 Manager 읽기).
	tail := ""
	if p.Tranches > 0 {
		tail = ":" + TradeReasonAvgLowered
	}
	var out []Trade
	for k := p.SellSteps + 1; k <= laneBSteps; k++ {
		j, ok := a.position(m, symbol)
		if !ok {
			break
		}
		level := roundHalfEven(add(avg, mul(atr, big.NewRat(int64(k), 1))), priceUnit[m])
		if bar.high.Cmp(level) < 0 {
			break
		}
		qty := ceilTo(quo(mustRat(a.Positions[j].Qty), big.NewRat(int64(laneBSteps-k+1), 1)), qtyUnit[m])
		t, err := a.sellFill(m, symbol, qty, fmtPrice(m, level), TradeTakeProfit, fmt.Sprintf("step_%d", k)+tail, bar.label())
		if err != nil {
			return out, err
		}
		t.Level = fmtPrice(m, level)
		out = append(out, t)
		if j, ok := a.position(m, symbol); ok {
			a.Positions[j].SellSteps = k
		}
	}
	return out, nil
}
