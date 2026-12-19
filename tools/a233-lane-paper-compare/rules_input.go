package main

// rules_input.go 는 계좌 하루 전진이 받는 입력 구조임. 공시에서 오는 값(점수·상승여력·필터·업종·시총·논리 손절·실적 구간)은
// 이 도구의 가격 규칙이 계산하지 않고 통합 로트가 채움. 값이 없으면 nil 로 두고 0 으로 채우지 않음 — 그 규칙은 보류함.

// DayInput 은 한 시장 하루(D)의 입력임.
// 체결 단계(FillPhase)는 Market·Date·TradingDays(직전 거래일 확인)·Dividends 와 보유·대기 종목의 D−1 이하 일봉(평가 가격)만 읽고,
// 신호 단계(SignalPhase)는 나머지를 읽음.
type DayInput struct {
	Market      Market                `json:"market"`
	Date        string                `json:"date"`         // 시장 현지 날짜 D
	TradingDays []string              `json:"trading_days"` // 그 시장 거래일 목록(오름차순, D 포함) — 국면 낡음 판정·재진입 거래일 수
	IndexDaily  []DailyBar            `json:"index_daily"`  // 국면용 지수 일봉(KR KOSPI, US ONEQ), D 이하
	Daily       map[string][]DailyBar `json:"daily"`        // 종목별 일봉(시가·고가·저가·종가·거래량), D 이하 — 보유 종목과 후보 모두
	CandidatesA []CandidateA          `json:"candidates_a"`
	CandidatesB []CandidateB          `json:"candidates_b"` // KR 전용(US 에 값이 있으면 거부)
	Dividends   []DividendInput       `json:"dividends"`
	// LaneALogicStop 은 이 신호 단계의 레인 A 줄(CandidatesA)이 논리 손절 판정 입력(CandidateA.LogicStop)을 받았는지임(L1, tasks 3.28 — 레인 A 조립기가 켬).
	// false(빈 값) = L1 전 기록 · 조립기 없는 시험 입력: 레인 A 논리 손절 검사를 하지 않음 — 옛 단계를 다시 계산해도 L1 전 판정 그대로(verify 바이트 불변).
	// omitempty 라 false 면 inputs.json 바이트가 이 필드 전과 같음. true 면 CandidateA.LogicStop nil 과 줄이 없는 계좌 A 보유 종목은 판정 불가(매도 없음 ·
	// 신규 매수 · 역배열 추가 매수 멈춤, D10 114).
	LaneALogicStop bool `json:"lane_a_logic_stop,omitempty"`
	// 창 확인 칸(r1j — design D10 135 ~ 137, 전부 omitempty):
	// CalendarCheckedFrom = X — 공식 달력의 직전 영업일 사슬을 끊김 없이 따라 확인한 가장 이른 날(X ~ D 의 영업일을 다 앎). 빈 값 = 이 칸 전 기록 ·
	// 공급자 없는 시험 입력이라 창 확인 검사를 하지 않음(옛 단계를 다시 계산해도 바이트 · 판정 불변). 생산 공급자(officialSupplier.supply)는 늘 적음.
	// CalendarWindowGaps = 창 확인이 걸으며 찾은 구멍(영업일인데 지수 봉이 없는 날, 날짜 오름차순) — 거래일 목록(TradingDays)에는 넣지 않음.
	// CalendarWindowEnd = 그 실행의 창 끝 물음(창의 가장 오래된 봉 날짜의 달력을 걷기 전에 한 번 물음) 결과: answered · no_answer · unasked — 물은 실행의 D 단계에만.
	CalendarCheckedFrom string   `json:"calendar_checked_from,omitempty"`
	CalendarWindowGaps  []string `json:"calendar_window_gaps,omitempty"`
	CalendarWindowEnd   string   `json:"calendar_window_end,omitempty"`
}

// CandidateA 는 레인 A 후보 하나의 공시 입력임(KR KOSPI 시총 상위 200, US 시총 상위 500).
// 레인 A 총점 = Item2 + Item3 + Item4 + Item6 + 가격 규칙이 계산하는 항목 7(만점 10, 8 이상 매수 후보).
// 점수 필드 하나라도 nil 이면 매수 후보가 아님.
type CandidateA struct {
	Symbol    string  `json:"symbol"`
	Sector    *string `json:"sector"`     // 업종 코드(KR KSIC 중분류 2자리, US SIC 2자리). 같은 업종은 한 종목으로 셈. nil = 결측 → 보류
	MarketCap *string `json:"market_cap"` // 시가총액(그 시장 통화, 음 아닌 10진 문자열). 우선순위 2순위. nil = 결측 → 보류
	Item2     *int    `json:"item2"`      // 항목 2 실적(0~2점)
	Item3     *int    `json:"item3"`      // 항목 3 수익성(0~2점)
	Item4     *int    `json:"item4"`      // 항목 4 재무(0~2점)
	Item6     *int    `json:"item6"`      // 항목 6 주주환원(0~2점, 배당만)
	// USEarningsWindow 는 US 만 씀: true = 실적 발표 추정 구간(±3 거래일) 또는 직전 연도 8-K 없음 → 신규 매수 안 함,
	// false = 구간 밖, nil = 결측 → 보류. KR 은 무시함.
	USEarningsWindow *bool `json:"us_earnings_window"`
	// DisclosureGap 은 공시 항목(Item2 · 3 · 4 · 6) · 업종이 비어 있는 까닭의 표지임(사람 결정 D10 71 · 총괄 지시 — 공시가 없음과 서버가 이상함을 가름).
	// "" = 표지 없음(그 결측은 input_missing), 그 밖 = 허용 목록(disclosureGapReasons)의 신호 사유. 빈 값이면 inputs.json 바이트가 이 필드 전과 같음.
	DisclosureGap string `json:"disclosure_gap,omitempty"`
	// LogicStop 은 레인 A 논리 손절 판정임(L1 — DayInput.LaneALogicStop 이 켜진 단계에서만 읽음, 정의는 logicstop.go LogicStopDecide 하나).
	// nil = 판정 불가(신규 매수 안 함 · 보유면 매도 없음 · 역배열 추가 매수 멈춤), "" = 사유 없음, 그 밖 = 사유 코드(보유면 다음 거래일 시가 전량 정리 · 신규 매수 안 함).
	// omitempty — nil 이면 inputs.json 바이트가 이 필드 전과 같음("" 은 그대로 적힘).
	LogicStop *string `json:"logic_stop,omitempty"`
}

// CandidateB 는 레인 B 후보(또는 보유 종목) 하나의 공시 입력임(KR 전용).
type CandidateB struct {
	Symbol     string  `json:"symbol"`
	Sector     *string `json:"sector"`      // 업종 코드(KSIC 중분류 2자리). nil = 결측 → 보류
	MarketCap  *string `json:"market_cap"`  // 시가총액(원, 10진 문자열). 우선순위 2순위. nil = 결측 → 보류
	Upside     *string `json:"upside"`      // 상승여력 = (적정가 − 관측가) ÷ 관측가, 비율 10진(0.5 = 50%, 음수 허용). nil = HOLD(입력 결측)
	FilterPass *bool   `json:"filter_pass"` // 재무 필터 통과 여부. nil = 보류
	// LogicStop 은 논리 손절 사유임: nil = 판정 불가(신규 매수·물타기 안 함, 정리도 안 함), "" = 사유 없음,
	// 그 밖 = 사유 코드(보유 중이면 다음 거래일 시가에 전량 정리, 물타기 금지).
	LogicStop *string `json:"logic_stop"`
	// DisclosureGap 은 공시 필드(Sector · Upside · FilterPass · LogicStop)가 비어 있는 까닭의 표지임(사람 결정 D10 71 · 72 — CandidateA.DisclosureGap 과 같은 규칙).
	// "" = 표지 없음(그 결측은 input_missing), 그 밖 = 허용 목록(disclosureGapReasons)의 신호 사유. 빈 값이면 inputs.json 바이트가 이 필드 전과 같음. 붙이는 자리는 W3b 조립기.
	DisclosureGap string `json:"disclosure_gap,omitempty"`
}

// DividendInput 은 배당락일 하나임. PerShare 가 nil 이면 배당 미반영(0 으로 채워 「배당 없음」처럼 보이게 하지 않음).
type DividendInput struct {
	Symbol   string  `json:"symbol"`
	ExDate   string  `json:"ex_date"`          // 배당락일(시장 현지 날짜)
	PerShare *string `json:"per_share"`        // 주당 금액(그 시장 통화, 세전)
	Reason   string  `json:"reason,omitempty"` // PerShare 가 없는 사유
}
