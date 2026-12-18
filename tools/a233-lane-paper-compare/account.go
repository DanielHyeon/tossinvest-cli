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
	// TradeReasonHalfUnavailable 은 절반 매도(레인 A 목표 1/2 · 60일선 이탈 절반)의 내림 수량이 0 이라 보유 전량을 판 체결 · 주문의 사유 꼬리임
	// ("target_full:half_unavailable" · "ma60_break_volume:half_unavailable" — 사람 결정 D10 83 「1주 포지션, 절반 불가로 전량 익절」, 「매도 없음」 폐기).
	TradeReasonHalfUnavailable = "half_unavailable"

	// 진입 주문을 만들지 않은 사유(not_held 사건, D10 78 · 79 · 83): 신호일 ATR14 결측(리포트 문구 「ATR 결측 — 손절선 미정」),
	// 3 × ATR_eff 가 D 종가의 25% 초과(stop_too_wide — 손절폭이 너무 넓은 초변동주), 또는 종가 기준 손절선(종가 − 3 × ATR_eff)이 0 이하.
	// ATR 결측 코드는 물타기 금지 사건(V1)과 같은 값.
	ReasonATRUnavailable = "atr_unavailable"
	// ReasonATRZero 는 ATR14 가 정확히 0 인 날의 사유임(창 안 봉이 전부 평탄 — 데이터가 깨진 날). 0 도 결측이라 주문은 atr_unavailable 과 똑같이
	// 안 나가고 사유 코드만 가름(사람 회신 2026-12-10 16:40 1절 「0에는 atr_zero, 봉 부족에는 atr_unavailable. 새 문구를 리포트에 만들지는 말고 코드만
	// 나눠라」 · D10 85 V3 결정 3) — 신규 진입 not_held · 물타기 averaging_blocked · 레그 leg_blocked 세 자리 같은 규칙(usableATR14).
	// 리포트는 atr_unavailable 이 세어지는 바로 그 줄에 함께 셈.
	ReasonATRZero         = "atr_zero"
	ReasonStopTooWide     = "stop_too_wide"
	ReasonStopNotPositive = "stop_not_positive"

	// ReasonAvgTriggerNotBelow 는 물타기 발동가(직전 매수 체결가 − 1.5 × ATR_eff, 맞춤 뒤)가 직전 매수 체결가보다 낮지 않아 물타기 조건을
	// 보지 않은 사유임(averaging_blocked 사건, 계좌 B 만 — D10 82 (아) G7. ATR 하한(D10 83) 뒤에는 1.5 × 0.0266667 × 종가가 맞춤으로 0 인
	// 아주 싼 종목에서만 닿음).
	ReasonAvgTriggerNotBelow = "trigger_not_below_last_buy"
	// ReasonLadderExhausted 는 7단계를 마친 레인 B 포지션이 8단계 이상 가격에 닿아 더 팔지 않은 사유임(held 사건, 포지션마다 한 번 —
	// 사람 결정 D10 83 「사다리 소진(7단계 종료) 한 줄만 남긴다」).
	ReasonLadderExhausted = "ladder_exhausted"
	// ReasonBarMalformedNoValidBar 는 보유 종목에 그날 값 결함 봉(minute_invalid)이 있었고 그 뒤로 유효 봉 없이 장이 끝나 손절을 끝내 못 잰 사유임
	// (exit_unavailable 사건, 계좌 · 종목 · 날마다 한 번 — 외부 리뷰 1번 「가」, 사람 회신 D10 125). 표시는 원장으로 넘어가 다음 거래일 첫 유효 봉에서 지연 손절.
	ReasonBarMalformedNoValidBar = "bar_malformed_no_valid_bar"
)

// 공통 규칙 상수(v4 §1, design D7). 사람이 바꿀 수 있게 한곳에 모음.
var (
	seedCash      = map[Market]string{MarketKR: "3000000", MarketUS: "100.00"} // 시드: 원화 3,000,000 + 달러 100, 환전 없음
	cashMin       = ratio("0.2")                                               // 현금 20% 이상
	stockMax      = ratio("0.4")                                               // 종목(같은 업종 묶음) 40% — rules 파일의 두 키 laneA.max_position_pct · laneB.averaging.position_cap_pct 를 함께 받침(원래 한 상수 — 한쪽만 바꾸려면 쪼개야 함, D10 110)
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
	EntryATR   string `json:"entry_atr"`   // 진입 주문을 만든 신호일 D 의 ATR_eff(= max(ATR14, 0.0266667 × D 종가), D10 83) — big.Rat 분수 표기(예: "54500/7"), 10진 반올림이 손절 · 단계 맞춤을 흔들지 않게 정확히 둠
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
	SellSteps    int    `json:"sell_steps,omitempty"` // 「현재 평단 + k × 진입 ATR」 분할 매도에서 마친(판정한) 마지막 단계 번호 0..7(v9 step_recorded)
	// StepAccumQty 는 분할 매도 누적분(단계마다 LadderBase ÷ 7 을 더하고 판 만큼 뺀 나머지 — 늘 수량 단위 미만)임, big.Rat 분수 표기, 빈 값 = 0.
	// 원장에 두는 까닭: 재기동에서 사라지면 7주 미만 포지션이 영영 못 팖(사람 결정 D10 82 G4 「포지션에 저장」).
	StepAccumQty string `json:"step_accum_qty,omitempty"`
	// LadderBase 는 사다리 시작 보유 수량(첫 단계에 처음 닿은 판정의 시작 보유)에 그 뒤 체결된 레그 2 · 3 수량을 더한 값임(D10 85) — 매도 · 물타기로는 그대로(D10 83
	// 「분모를 ladder_base 로 고정」 — 현재 보유로 나누면 팔수록 1/7 이 작아져 7단계를 다 써도 다 못 팖). 빈 값 = 아직 사다리 전.
	LadderBase string `json:"ladder_base,omitempty"`
	// LadderExhausted 는 「사다리 소진」 사유를 이미 남겼음 표시임 — 7단계 뒤 가격이 분봉마다 8단계 위에 있어도 사유를 한 번만 남기려고 둠
	// (D10 83 「한 줄만」, 셋째 저장 필드 밖의 넷째 — 사유 기록 전용, 매도 수량에는 안 쓰임).
	LadderExhausted bool `json:"ladder_exhausted,omitempty"`
	// UnsoldFromLateLegs 는 사다리가 시작된 뒤 체결된 레그 2 · 3 의 「지난 단계 몫」(체결 수량 × 그때 단계 번호 ÷ 7) 누계임 — 지난 단계를 소급해 팔지 않으므로
	// 사다리로는 안 나가는 몫(사람 회신 2026-12-10 1절 조건 1). 기록 전용 — 어떤 매도 · 매수 수량 계산에도 안 씀. big.Rat 분수 표기, 빈 값 = 0.
	UnsoldFromLateLegs string `json:"unsold_from_late_legs,omitempty"`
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
	ATR              string `json:"atr,omitempty"` // 신규 포지션 주문만: 신호일 D 의 ATR_eff(분수 표기, D10 83 하한) — 체결 때 포지션의 진입 ATR 이 됨(D10 78 · 81)
	Reason           string `json:"reason,omitempty"`
	// ReduceNeed 는 국면 악화 정정 매도(regime_reduce) 주문만: 올림 전 필요 수량(앞서 잡힌 사유 매도 수량 + 초과액 ÷ 전일 종가, 분수 표기)임 —
	// 체결 때 「넘는 만큼보다 더 판 수량」 을 남기려고 주문에 실어 나름(사람 회신 2026-12-10 3절). 다른 주문은 빈 값 · 칸 없음.
	ReduceNeed string `json:"reduce_need,omitempty"`
	// Swallowed 는 정정 매도(regime_reduce) 주문만: 정정이 같은 종목 주문 하나로 합치며 삼킨 사유 매도 원래 주문임(이평 이탈 절반 · 이월 매도 등) —
	// 넘어온 정정 주문을 다음 신호 단계가 걷어낼 때 그 사유 매도를 그대로 되살리려고 실어 나름(사람 D10 108 3번 「사유 매도는 지금대로 넘긴다」).
	// 삼킨 것이 없으면 칸 없음 — 다른 주문의 JSON 은 바이트 그대로.
	Swallowed  *Order `json:"swallowed,omitempty"`
	SignalDate string `json:"signal_date"`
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
	// LateLegUnsold 는 사다리 시작 뒤 레그 체결의 이번 체결분 늦은 레그 잔여(포지션 unsold_from_late_legs 에 더한 값, 분수 표기)임 — 「늦은 레그 잔여 n주」 일지(회신 1절 조건 1).
	LateLegUnsold string `json:"late_leg_unsold,omitempty"`
	// SellStepsAtAveraging 은 물타기 체결 때의 분할 매도 단계 번호임(회신 1절 조건 2) — 사다리 전 물타기 = 0 도 남겨야 해서 포인터(물타기 아닌 체결은 nil · 칸 없음).
	SellStepsAtAveraging *int `json:"sell_steps_at_averaging,omitempty"`
	// RoundUpExtra 는 정정 매도 체결이 올림 전 필요 수량보다 더 판 수량(분수 표기)임 — 「올림 축소 — 넘는 만큼보다 n주 더」(사람 회신 2026-12-10 3절
	// 「나중에 「왜 44.6%가 아니라 43.9%인가」를 읽을 수 있어야 한다」). 더 판 것이 0 이하면(정확히 나눠짐 · 보유 전량으로 잘림) 칸 없음.
	RoundUpExtra string `json:"round_up_extra,omitempty"`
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
	EventAveragingBlocked    = "averaging_blocked"    // 논리 손절 사유(또는 판정 불가) · ATR14 결측(atr_unavailable, D10 77) · 0(atr_zero — 0 도 결측, 사유만 구분, D10 85 · 회신 2026-12-10 16:40) · 발동가 ≥ 직전 매수가(trigger_not_below_last_buy, D10 82)로 물타기 금지
	EventLegBlocked          = "leg_blocked"          // 레그 2 · 3 조건이 맞았지만 ATR14 결측이라 그 회차 레그 주문을 안 냄(atr_unavailable · 0 이면 atr_zero, 회신 2026-12-10 2절 · 16:40 1절) — 단계 소비 없음
	EventNotHeld             = "not_held"             // 규칙을 통과했지만 사지 않음(하루 2건·국면 악화·실적 구간 등)
	EventSignalUnavailable   = "signal_unavailable"   // 그날 신호 계산 불가(일봉 없음 등)
	EventDividend            = "dividend"             // 배당 현금 적립
	EventDividendUnreflected = "dividend_unreflected" // 배당 미반영(정보 없음)
	EventRegimeReduce        = "regime_reduce"        // 국면 악화일 축소 기록 — 모든 계좌(D10 105 (가) · D10 82 G2)(이전→새 국면, 상한, 노출, 사유 매도 몫, 추가 축소 몫)
	EventCapExcess           = "cap_excess"           // 판정된 악화 아닌 날 노출이 상한 + 10%p 초과 — 팔지 않고 알림만(D10 105 (가)), detail 은 상한 · 노출 · 총자산
	EventMinuteInvalid       = "minute_invalid"       // 종목·날마다 값 결함 분봉을 버림(버린 봉 수 · 첫 결함 이름표)
	// EventGapCapExcessHeld 는 지수 봉 구멍(k 3 ~ 9)으로 매수 상한이 한 칸 내려간 날 노출이 그 상한을 넘는데 팔지 않음의 기록임(r1j — 사람 D10 138
	// 「보유 초과 · 매도 안 함 · 사유: 자료 구멍 k」 · 주문 0). detail 은 k · 하향 전 상한 · 하향된 상한 · 노출 · 총자산.
	EventGapCapExcessHeld = "gap_cap_excess_held"
	// 넘어온 정정 매도 두 기록(사람 D10 108 3번 「지울 때는 원래 회차를 carried_over와 canceled_not_aggravated로 남겨라」 — 이름 그대로).
	// 사유 칸은 주문 사유 regime_reduce, detail 은 원래 회차(signal_date)와 수량(qty, 지울 때 되살린 사유 매도가 있으면 kept).
	EventCarriedOver           = "carried_over"            // 체결 단계 끝에 체결 못 하고 다음 거래일로 넘어가는 정정 매도(정정 매도만 — 사유 매도는 기록 0)
	EventCanceledNotAggravated = "canceled_not_aggravated" // 다음 신호 단계가 정정 회차가 아니라 넘어온 정정 매도를 지움(주문 0)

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
			// 사다리 기록(D10 82 G4 · D10 83)은 레인 B 만 가짐. 누적분은 takeProfitAt 이 늘 수량 단위 미만으로 남기므로 그 밖의 값(깨진 값 ·
			// 1 단위 이상)은 손으로 고친 원장 — 다음 단계에 보유를 한 번에 팔 수 있어 읽을 때 거절. 단계 번호는 0..7(상한 7).
			acc, err := parseAccum(p.StepAccumQty)
			if err != nil {
				return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
			}
			if acc.Cmp(qtyUnit[p.Market]) >= 0 {
				return fmt.Errorf("a233: account %s position %s: step_accum_qty %q is not below one quantity unit", a.ID, p.Symbol, p.StepAccumQty)
			}
			if p.LadderBase != "" {
				b, err := parsePrice("ladder_base", p.LadderBase)
				if err != nil {
					return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
				}
				if floorTo(b, qtyUnit[p.Market]).Cmp(b) != 0 {
					return fmt.Errorf("a233: account %s position %s: ladder_base %q is not a multiple of the quantity unit", a.ID, p.Symbol, p.LadderBase)
				}
			}
			// 늦은 레그 잔여(회신 2026-12-10 1절 조건 1)는 양수 분수 · 10진수만 — 빈 값 = 0 이라 "0" 은 저장되지 않는 값.
			if p.UnsoldFromLateLegs != "" {
				if _, err := parseATR("unsold_from_late_legs", p.UnsoldFromLateLegs); err != nil {
					return fmt.Errorf("a233: account %s position %s: %w", a.ID, p.Symbol, err)
				}
			}
			if p.SellSteps < 0 || p.SellSteps > laneBSteps {
				return fmt.Errorf("a233: account %s position %s: sell_steps %d outside 0..%d", a.ID, p.Symbol, p.SellSteps, laneBSteps)
			}
			if a.ID == AccountA && (p.StepAccumQty != "" || p.LadderBase != "" || p.SellSteps != 0 || p.LadderExhausted || p.UnsoldFromLateLegs != "") {
				return fmt.Errorf("a233: account %s position %s: lane A position carries lane B ladder fields", a.ID, p.Symbol)
			}
			// takeProfitAt 은 단계 번호 · 사다리 시작값 · 누적분을 한 번에 씀 → 서로 어긋난 기록은 손으로 고친 원장이거나 V3 전 원장(단계 번호만 있고
			// 시작값 없음 — 줄어든 현재 보유를 분모로 잡아 7단계에도 다 못 팖)임. 이전 경로가 없어 조용히 덜 팔지 않게 읽을 때 거절(fail-closed).
			// 늦은 레그 잔여는 사다리 시작 뒤 레그에서만 생김 → 시작값 없이 있으면 같은 줄에서 거절.
			if (p.SellSteps > 0) != (p.LadderBase != "") || p.SellSteps == 0 && p.StepAccumQty != "" || p.LadderExhausted && p.SellSteps != laneBSteps ||
				p.UnsoldFromLateLegs != "" && p.LadderBase == "" {
				return fmt.Errorf("a233: account %s position %s: inconsistent ladder fields (sell_steps %d, ladder_base %q, step_accum_qty %q, ladder_exhausted %v, unsold_from_late_legs %q)",
					a.ID, p.Symbol, p.SellSteps, p.LadderBase, p.StepAccumQty, p.LadderExhausted, p.UnsoldFromLateLegs)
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
			// 정정 매도의 올림 전 필요 수량은 체결 때 mustATR 로 읽음 — 깨진 값이 panic 이 되지 않게 여기서 양수 분수 · 10진수만 받음.
			if o.ReduceNeed != "" {
				if _, err := parseATR("reduce_need", o.ReduceNeed); err != nil {
					return fmt.Errorf("a233: account %s order %s: %w", a.ID, o.Symbol, err)
				}
			}
			if err := checkSwallowed(a.ID, o); err != nil {
				return err
			}
			if o.Side == SideBuy {
				if err := checkBuyFields(a.ID, o.Symbol, o.Leg, o.AveragingTranche); err != nil {
					return err
				}
			}
		}
	}
	if err := checkNewBuyDup(l); err != nil {
		return err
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

// checkNewBuyDup 은 같은 계좌 · 시장 · 종목의 신규 매수(매수 · New) 주문이 두 줄 이상인 원장을 거절함(외부 리뷰 4번, 사람 회신 2026-12-15).
// 신호 단계는 한 종목에 신규 매수를 한 줄만 내므로(후보 중복 거절 · 체결 단계가 그 시장 매수를 전부 소비) 두 줄이면 상태 파일이 손상된 것 —
// 체결 단계가 한 줄을 골라 쓰거나 두 번 사지 않게 무엇이 겹쳤는지(계좌 · 시장 · 종목 · 줄 수)를 싣고 멈춤. 신규 아닌 주문의 중복은 범위 밖.
func checkNewBuyDup(l Ledger) error {
	type key struct {
		id     string
		market Market
		symbol string
	}
	n := map[key]int{}
	var keys []key // 처음 나온 순서 — 오류 문구가 맵 순회 순서에 흔들리지 않게 함
	for _, a := range l.Accounts {
		for _, o := range a.Orders {
			if o.Side != SideBuy || !o.New {
				continue
			}
			k := key{id: a.ID, market: o.Market, symbol: o.Symbol}
			if n[k] == 0 {
				keys = append(keys, k)
			}
			n[k]++
		}
	}
	for _, k := range keys {
		if n[k] > 1 {
			return fmt.Errorf("a233: account %s %s %s: %d new buy orders for one symbol — the ledger is damaged (rejected, none chosen)", k.id, k.market, k.symbol, n[k])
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
	case leg < 0 || leg > maxLegs || tranche < 0 || tranche > maxAveraging:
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

// atrFraction 은 big.Rat.RatString 이 내는 「정수/정수」 저장 표기임 — 진입 ATR · 레인 B 분할 매도 누적분이 씀. 10진 표기는 plainDecimal 로 받음.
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

// parseAccum 은 레인 B 분할 매도 누적분을 읽음: 빈 값 = 0, 그 밖은 0 이상 10진수 또는 정수 분수(RatString 표기 — 1/7 을 10진 반올림 없이 둠).
func parseAccum(v string) (*big.Rat, error) {
	if v == "" {
		return new(big.Rat), nil
	}
	// 모양 검사를 먼저 함(parseATR 과 같은 순서) — 지수 표기 같은 큰 입력을 해석하기 전에 거절.
	if !plainDecimal.MatchString(v) && !atrFraction.MatchString(v) {
		return nil, fmt.Errorf("a233: bad step_accum_qty value %q", v)
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok {
		return nil, fmt.Errorf("a233: bad step_accum_qty value %q", v)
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
	lateUnsold, stepsAtAvg := "", (*int)(nil)
	switch {
	case o.Leg > 0:
		p.Legs, p.LastLegPrice, p.LastLegDate = o.Leg, price, date
		// 사다리가 이미 시작된 포지션이면 레그 체결 수량을 사다리 시작값에 더함(사람 결정 D10 85 V3 결정 1 — 레그는 계획된 진입이라 사다리 대상,
		// 주문 생성 때가 아니라 체결 때만 더함). 단계 번호 · 누적분은 그대로(지난 단계 몫을 소급하지 않음). 사다리 전이면 첫 단계가 그 판정의 보유를 씀.
		if p.LadderBase != "" {
			p.LadderBase = fmtQty(m, add(mustRat(p.LadderBase), qty))
			// 소급하지 않은 지난 단계 몫 = 체결 수량 × 지난 단계 수 ÷ 7 을 기록으로만 남김(회신 2026-12-10 1절 조건 1 — 수량 계산에 안 씀).
			// 누계는 CheckRecords 가 양수 분수로 읽힘을 확인한 값이라 mustATR 로 읽음.
			late := quo(mul(qty, big.NewRat(int64(p.SellSteps), 1)), big.NewRat(int64(laneBSteps), 1))
			total := late
			if p.UnsoldFromLateLegs != "" {
				total = add(mustATR(p.UnsoldFromLateLegs), late)
			}
			p.UnsoldFromLateLegs, lateUnsold = total.RatString(), late.RatString()
		}
	case o.AveragingTranche > 0:
		p.Tranches = o.AveragingTranche
		steps := p.SellSteps // 물타기 체결 때의 단계 번호(회신 1절 조건 2) — 0 도 남김
		stepsAtAvg = &steps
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
		AvgPrice: p.AvgPrice, PositionQty: p.Qty, Invested: p.Invested, LateLegUnsold: lateUnsold, SellStepsAtAveraging: stepsAtAvg}, nil
}

// openPosition 은 진입 주문 체결로 새 포지션을 엶(사람 결정 D10 78 · 79): 진입가 = 체결가, 진입 ATR = 주문에 실린 신호일 ATR_eff(다시 계산 안 함),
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
	// stopATRMult 는 rules 파일의 두 키 laneA.stop_atr_mult · laneB.stop_atr_mult 를 함께 받침(원래 한 상수 — 한쪽만 바꾸려면 쪼개야 함, D10 110).
	stopATRMult   = ratio("3") // 손절선 = 첫 진입 체결가 − 3 × 진입 ATR(A · B 같음), 포지션을 열 때 한 번 정하고 불변
	targetATRMult = ratio("2") // 레인 A 목표가 = min(52주 고가, 첫 매입가 + 2 × 진입 ATR)
	laneBSteps    = 7          // 레인 B 분할 매도 단계 수: k = 1..7(상한 7) = 현재 평단 + k × 진입 ATR, 단계마다 ladder_base ÷ 7 누적(D10 82 G4 · D10 83)
	maxAveraging  = 3
	// halfFracUnit 은 소수 주 절반 매도의 내림 단위 0.01주임(v9 half_qty — 정수 주는 1주 단위). a233 US 수량 단위 qtyUnit(0.0001)과
	// 다름: 절반 매도만 사람 규칙대로 0.01주로 내리고, 그 밖의 수량(분할 매도 · 진입)은 0.0001주 그대로.
	halfFracUnit = ratio("0.01")
	// halfQtyDivisor 는 절반 매도의 나눗수임 — rules 파일 laneA.target_partial = 1 ÷ 이 값(60일선 이탈 절반 축소도 같은 halfQty 를 씀).
	halfQtyDivisor = ratio("2")
	// ladderStepATRMult 는 레인 B 분할 매도 단계 간격의 진입 ATR 배수임(rules 파일 laneB.sell_ladder.step_atr_mult — k 단계 가격 = 현재 평단 + k × 이 값 × 진입 ATR).
	ladderStepATRMult = ratio("1")
	// ATR 하한 · 상한(사람 결정 D10 83, v9 rules.json 글자 그대로 — 본문 표의 0.0267 이 아님: 부록 C 「가격 10만 · ATR 100 → 2,666.67」 이
	// 이 값으로만 나옴). ATR_eff = max(ATR14, 하한 × 가격) — 진입 ATR 과 물타기 발동가 양쪽. 3 × ATR_eff > 상한 × 가격이면 신규 진입 금지.
	// R1 은 이 값을 rules 파일 거울(rules/)에 찍기만 함 — 정본은 여전히 이 선언(정본 뒤집기는 별도 로트, D10 110).
	atrFloorRatio     = ratio("0.0266667")
	maxStopPctOfPrice = ratio("0.25")
)

// halfQty 는 절반 매도 수량임(v9 half_qty): 보유가 정수면 ÷ 2 를 1주 단위, 정수가 아니면 0.01주 단위로 내림. 0 이면 보유 전량을 돌려주고
// full = true — 1주처럼 절반을 만들 수 없는 크기는 전량 매도(사람 결정 D10 83 「「매도 없음」은 폐기다」). 수량 0 은 돌려주지 않음.
func halfQty(qty *big.Rat) (*big.Rat, bool) {
	unit := halfFracUnit
	if qty.IsInt() {
		unit = ratio("1")
	}
	if h := floorTo(quo(qty, halfQtyDivisor), unit); h.Sign() > 0 {
		return h, false
	}
	return qty, true
}

// effATR 은 ATR_eff = max(ATR14, 0.0266667 × 가격)임(사람 결정 D10 83 — 하한이 없으면 3 ATR 손절이 하루 소음에 털림).
func effATR(atr, price *big.Rat) *big.Rat {
	if f := mul(atrFloorRatio, price); f.Cmp(atr) > 0 {
		return f
	}
	return atr
}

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
// (가격 단위 half-even, 사람 결정 D10 78 · 79 4번 — 물타기로 평단이 내려가면 단계도 내려감, 그 체결에는 avg_lowered 표시).
// 레인 B 수량은 누적(사람 결정 D10 82 G4 · (다) · D10 83): 새 단계(1..7)에 닿을 때마다 사다리 시작 보유(ladder_base) ÷ 7 을 누적분에 더하고,
// 누적분이 수량 단위 이상이면 내림 수량을 그 단계 지정가에 팔고 판 만큼만 뺌. 7단계 뒤 8단계 가격은 팔지 않고 「사다리 소진」 한 번.
// 레인 A 절반은 halfQty(0 이면 전량).
func (a *Account) takeProfitAt(m Market, symbol string, bar minuteBar, log *DayLog) ([]Trade, error) {
	i, ok := a.position(m, symbol)
	if !ok {
		return nil, nil
	}
	p := a.Positions[i]
	if laneOf(a.ID) == "A" {
		if p.TargetHit || p.Target == "" || bar.high.Cmp(mustRat(p.Target)) < 0 {
			return nil, nil
		}
		// 절반은 내림(D10 82 G3 — 올림이면 절반 규칙이 60% 규칙이 됨), 내림이 0 이면 보유 전량을 팔고 사유로 구분(D10 83 — 「매도 없음」 폐기).
		half, full := halfQty(mustRat(p.Qty))
		reason := "target_half"
		if full {
			reason = "target_full:" + TradeReasonHalfUnavailable
		}
		t, err := a.sellFill(m, symbol, half, p.Target, TradeTakeProfit, reason, bar.label())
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
	// 사다리 시작 보유(ladder_base)가 분모 — 없으면 이 판정의 시작 보유를 쓰고 첫 단계에 닿을 때 저장함(D10 83, v9 `ladder_base or qty`).
	baseQty := p.LadderBase
	if baseQty == "" {
		baseQty = p.Qty
	}
	share := quo(mustRat(baseQty), big.NewRat(int64(laneBSteps), 1))
	acc, err := parseAccum(p.StepAccumQty)
	if err != nil {
		return nil, err
	}
	level := func(k int) *big.Rat {
		return roundHalfEven(add(avg, mul(mul(atr, ladderStepATRMult), big.NewRat(int64(k), 1))), priceUnit[m])
	}
	var out []Trade
	// 단계 번호는 7 에서 자름(D10 83 「단계 인덱스 상한 7」 — 더 가면 오를수록 파는 무한 청산). 반복은 많아야 7 번.
	for k := p.SellSteps + 1; k <= laneBSteps; k++ {
		j, ok := a.position(m, symbol)
		if !ok {
			break
		}
		lv := level(k)
		if bar.high.Cmp(lv) < 0 {
			break
		}
		// 단계 번호가 바뀔 때만 가산(SellSteps 가 마친 단계라 같은 단계 재판정은 여기 안 옴 — D10 82 「두 번 누적하지 않는다」).
		acc.Add(acc, share)
		a.Positions[j].SellSteps, a.Positions[j].LadderBase = k, baseQty
		qty := floorTo(acc, qtyUnit[m])
		if qty.Sign() > 0 {
			// 보유보다 많이 팔지 않음은 sellFill 이 맞춤(보유 수량 상한) — 그때는 포지션이 닫혀 누적분도 같이 사라짐.
			t, err := a.sellFill(m, symbol, qty, fmtPrice(m, lv), TradeTakeProfit, fmt.Sprintf("step_%d", k)+tail, bar.label())
			if err != nil {
				return out, err
			}
			t.Level = fmtPrice(m, lv)
			out = append(out, t)
			acc.Sub(acc, qty) // 판 만큼만 뺌 — 나머지는 남김(D10 82 (다), 부록 C 「0.5714 → 0.1428」)
		}
		if j, ok := a.position(m, symbol); ok {
			a.Positions[j].StepAccumQty = acc.RatString()
		}
	}
	// 7단계를 마치고도 남은 보유(물타기로 늘어난 몫 등)가 8단계 가격에 닿으면 팔지 않고 「사다리 소진」 사유를 포지션마다 한 번 남김(D10 83).
	if j, ok := a.position(m, symbol); ok && a.Positions[j].SellSteps == laneBSteps && !a.Positions[j].LadderExhausted && bar.high.Cmp(level(laneBSteps+1)) >= 0 {
		a.Positions[j].LadderExhausted = true
		log.event(a, m, symbol, EventHeld, ReasonLadderExhausted, "")
	}
	return out, nil
}
