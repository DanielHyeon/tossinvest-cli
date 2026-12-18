package console

// a241_pretrade.go — 「사기 전 확인」(/buy-check) 의 읽기 seam 과 계산(change a241 design D3 · D1-6 · D1-7).
//
// 화면은 읽기만 함: 상태 변경 route · 주문 능력 · 설정 쓰기 없음(design D2 L1). 상태 셋(추격 자리 · 추격 신호 없음 ·
// 판정 못 함)은 표시일 뿐 아무것도 막지 않음(spec console-pre-buy-order). 계산은 시세 seam · 장부와 떨어진 순수 함수라
// 시험이 경계를 직접 잼.
// 돈 계산은 math/big.Rat 로만 함 — 공식 API 가 float64 로 준 값은 가장 짧은 십진 표기로 되돌린 뒤 씀.

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/verifylive"
)

// 추격 기준(design D3). 2주 72건 표본에서 나온 값이라 근거 접기에 「72건 표본 값」 을 같이 적음 — 바꾸려면 이 자리 + 사람 결정.
const (
	// preTradeChaseMultiple 은 ATR 사용 배수의 추격 기준임 — 이 값 이상이면 「추격 자리」.
	preTradeChaseMultiple = 2
	// preTradeKRCautionHour 는 KR 장 시작 전 사유의 기준 시각(KST, 시 단위)임 — 이 시각 전이면 「추격 자리」.
	preTradeKRCautionHour = 9
	// preTradeATRDays 는 ATR 기간임. 전일 종가가 하나 더 필요해 완성 일봉은 이것 + 1 개가 있어야 함.
	preTradeATRDays = 14
)

// 엔진 a218 추적 하한 배율의 사본(internal/app/engine/a218_trailing_floor.go). 엔진 파일은 고치지 않고,
// a241_pretrade_engine_test.go 가 그 파일을 AST 로 읽어 세 값이 같은지 고정함(옮겨 적은 값은 양쪽을 다 못 박음).
const (
	preTradeTrailTrigger  = "1.012" // 무장 배율 — 고점 ≥ 가격 × 1.012
	preTradeTrailKeep     = "0.98"  // 추적 배율 — 하한 = 고점 × 0.98
	preTradeTrailUSMargin = "1.007" // US 무장 추가 조건 — 고점 ≥ 본전 × 1.007
)

// 상한 안내(사람 결정 D1-3 · D1-5). 이 로트는 표시만 하고 막는 것은 다음 로트(L3)의 서버 몫임.
const (
	preTradeOnceCapKRW  int64 = 3_000_000
	preTradeDailyCapKRW int64 = 50_000_000
)

// PreTradeReader 는 「사기 전 확인」 화면의 읽기 seam 임 — 종목 하나의 시세 · 일봉 · 거래일 달력 · (US) 환율 · 추적 하한 토글.
//
// 메서드는 Read 하나이고 돌려주는 값은 숫자 · 문자열 · 시각뿐임. 주문 · 정정 · 취소 능력이 닿는 타입은 없음
// (static_test.go 의 consoleCapabilities 가 이 메서드 집합을 열거로 고정). cmd/tossctl 이 콘솔 공유 공식 클라이언트로 채움.
type PreTradeReader interface {
	Read(ctx context.Context, market, symbol string) (PreTradeReading, error)
}

// PreTradeReading 은 읽은 값 그대로임. 칸마다 실패 사유를 따로 둬서 한 읽기가 실패해도 다른 칸은 보임(spec 「다른 칸은 그대로」).
type PreTradeReading struct {
	// Last 는 지금가(공식 /prices lastPrice)임. 0 이하 = 못 읽음.
	Last    float64
	LastErr string
	// Daily 는 일봉임(순서 무관 — 계산 쪽이 시각으로 정렬). 오늘 봉이 있으면 그 저가가 오늘 저점(design D3 실측).
	Daily    []domain.Candle
	DailyErr string
	// CalendarDate 는 달력 응답의 「오늘」(거래소 현지 날짜), Regular 는 그날 정규장 창(nil = 정규장 없음 · 휴장).
	CalendarDate string
	Regular      *PreTradeSession
	CalendarErr  string
	// USDKRW 는 원/달러 매수 기준 환율 원문(US 만)임. 빈 값 = 못 읽음.
	USDKRW string
	FXErr  string
	// TrailingFloor 는 config 의 exit_trailing_floor(다음 엔진 기동 값)임 — 엔진 메모리 값이 아님.
	TrailingFloor    bool
	TrailingFloorErr string
}

// PreTradeSession 은 정규장 창 하나임.
type PreTradeSession struct{ Open, Close time.Time }

// 화면 상태 넷(사람 결정 D1-6 P1-2 · D1-8 1번). 「보통」 낱말 · 초록은 쓰지 않음 — 「신호 없음」 이 허락처럼 읽히지 않게.
// 배지는 하나만 고름: 장 밖 시간 > 추격 자리 > 판정 못 함 > 추격 신호 없음(D1-8 Manager 결정 — 장 밖이면 늘 장 밖 배지).
const (
	ptStateOffHours = "offhours" // 장 밖 시간 — KR 09:00 전 · US 정규장 밖(주황). 추격 한도 초과 줄은 따로 늘 보임
	ptStateChase    = "chase"    // 추격 자리 — 지금가가 호가로 내린 추격 한도 이상(주황)
	ptStateNone     = "none"     // 추격 신호 없음 — 사유도, 판정 못 한 기준도 없음(회색)
	ptStateUnknown  = "unknown"  // 판정 못 함 — 사유는 없고 판정 못 한 기준이 있음(회색, 주문표 숨김)
)

// preTradeResoldWindow 는 「최근 매도」 를 찾는 기간임(D1-7 Manager 결정 — 30일 안 마지막 매도 1건).
const preTradeResoldWindow = 30 * 24 * time.Hour

// preTradePriceWarnPct 는 넣은 가격이 지금가에서 이 % 를 넘게 벌어지면 오타 확인 문장을 붙이는 기준임(막지 않음).
const preTradePriceWarnPct = 10

// preTradeStopNormalMultiple 은 손절 폭이 하루 평균 움직임(ATR14)의 이 배수 미만이면
// 「평범한 날에도 닿을 수 있어요」 를 붙이는 기준임(D1-7 Manager 결정).
const preTradeStopNormalMultiple = 2

// preTradeTransientAdvice 는 다시 조회하면 풀릴 수 있는 「판정 못 함」 에만 붙이는 권고임(시안 v3-unknown 문구 그대로).
const preTradeTransientAdvice = "잠시 뒤 다시 조회해 보세요. 계속 안 되면 토스 앱의 시세를 그대로 믿지 말고 조회가 될 때까지 기다리는 편이 안전해요."

// preTradeInput 은 계산 한 번의 입력 전부임 — 읽은 값 · 사람이 넣은 값 · 편입 설정 · 장부의 최근 매도 · 지금 시각.
type preTradeInput struct {
	Market, Symbol string // Market 은 "KR" | "US"
	Now            time.Time
	Reading        PreTradeReading
	// ReadErr 는 읽기 전체가 없는 사유(기술 정보)임(배선 없음 · 브로커 실패 · 검증 중 보류 · 오래된 시세).
	// 비어 있지 않으면 Reading 은 보지 않음. ReadSay 는 그때 사람에게 보일 문장(비면 「오늘 시세를 읽지 못했어요.」).
	ReadErr, ReadSay string
	// ReadPermanent 는 다시 조회해도 풀리지 않는 읽기 없음(시세 읽기 미배선)임 — 「잠시 뒤 다시」 권고를 붙이지 않음.
	ReadPermanent bool
	// QuoteAt 은 시세를 읽은 시각임 — 주문표에 실음.
	QuoteAt time.Time
	// Price · Amount · Shares 는 사람이 넣은 문자열 그대로임(빈 값 허용).
	Price, Amount, Shares string
	// 편입 설정(콘솔이 이미 받는 AdoptionSettings.Load 결과).
	AdoptionWired   bool
	Adoption        config.Adoption
	AdoptionVerdict string
	AdoptionErr     string
	// LastSell 은 장부의 30일 안 마지막 매도(없으면 nil), LastSellErr 는 장부를 읽지 못한 사유(기술 정보)임.
	LastSell    *PreTradeSell
	LastSellErr string
}

// PreTradeSell 은 장부에서 읽은 마지막 매도 한 건임 — 장부가 체결을 기록한 시각과 평균 체결가 원문.
type PreTradeSell struct {
	At    time.Time
	Price string
}

// preTradeValue 는 화면 칸 하나임 — 값이 있으면 Text, 없으면 Note 가 「계산 불가」 사유.
type preTradeValue struct {
	Known bool
	Text  string
	Note  string
}

func ptKnown(text, note string) preTradeValue {
	return preTradeValue{Known: true, Text: text, Note: note}
}
func ptUnknown(why string) preTradeValue { return preTradeValue{Note: why} }

// ptSeg 는 문장 조각임 — Strong 이면 굵게(숫자) 보임. 템플릿이 조각마다 이스케이프하므로 HTML 을 조립하지 않음.
type ptSeg struct {
	Text   string
	Strong bool
}

// preTradeTicket 은 「주문표」 한 장임(D1-6 질문 1) — 상태 · 살 가격 · 손절 · 수량 · 총액 · 상한 · 시세 시각.
// L3 확인 화면이 이 구조체를 그대로 받아 보이게 하려고 화면 문자열이 아니라 값으로 둠. nil = 모름.
type preTradeTicket struct {
	State          string
	Market, Symbol string
	// Price 는 살 가격(호가 단위)이고 PriceBasis 는 그 출처임: "limit"(추격 한도) · "last"(지금가) · "input"(넣은 값).
	Price      *big.Rat
	PriceBasis string
	// Stop 은 그 가격에 샀다고 볼 때 엔진이 걸 처음 손절가임.
	Stop *big.Rat
	// Shares 는 주 수, Total 은 시장 통화 총액, TotalKRW 는 원화 총액(원 단위 올림 — 환율을 모르면 nil).
	Shares   *big.Int
	Total    *big.Rat
	TotalKRW *big.Int
	// CapOver 는 원화 총액이 1회 상한(300만 원)을 넘음.
	CapOver bool
	// QuoteAt 은 계산에 쓴 시세를 읽은 시각임.
	QuoteAt time.Time
}

// ptResold 는 「최근 매도」 한 줄임 — Warn 이면 살 가격이 판 값보다 비쌈(주황 상자).
type ptResold struct {
	Date, Price string
	Warn        bool
}

// preTradeResult 는 화면이 그대로 그리는 계산 결과임.
type preTradeResult struct {
	Market, Symbol string
	// Caution 은 추격 사유가 하나라도 있음. Unjudged 는 판정 못 한 기준(사유로 세지 않음 — design D3).
	// Reasons · Unjudged 문자열은 상태 판정 · 시험용 내부 기록임 — 화면에 싣지 않음(사람 문장은 Why).
	Caution  bool
	Reasons  []string
	Unjudged []string
	// State 는 상태 넷 중 하나, Why 는 그 아래 문장, Advice 는 판정 못 함일 때의 권고(다시 조회로 풀릴 사유일 때만).
	// ChaseLine 은 지금가가 추격 한도 이상일 때의 문장임 — 배지와 따로 늘 계산함(장 밖 배지여도 두 위험이 다 보이게, D1-8 보완).
	State     string
	Why       []ptSeg
	ChaseLine []ptSeg
	Advice    string
	Ticket    preTradeTicket

	Last, FirstTrade, TodayLow, Rise, ATR, Usage, ChaseLimit, Session preTradeValue

	// Price 는 살 가격(Note 가 기준 한 줄)임. PriceSuffix 는 「이하 지정가」 · 「지정가」, PriceHint 는 가격 칸을 비울 때의 기준,
	// PricePlaceholder 는 가격 칸 자리표시(기본 가격 — 없으면 빈 값), PriceWarn 은 지금가에서 ±10% 를 넘은 입력의 확인 문장.
	Price                                               preTradeValue
	PriceSuffix, PriceHint, PricePlaceholder, PriceWarn string

	// Stop 은 처음 손절가, StopTag 는 「−3%」, StopNote 는 손절 폭의 ATR 배수 한 줄임.
	Stop, BreakEven, Trailing preTradeValue
	StopTag, StopNote         string
	// BreakEvenRaw 는 비용 모형이 낸 본전 원문임(시험이 엔진 모형 값과 대조).
	BreakEvenRaw string
	Adoption     string
	AdoptionWarn bool

	Shares, Total, TotalKRW preTradeValue
	CapOver                 bool
	CapTag, CapNote         string

	// Resold 는 30일 안 마지막 매도 한 줄(없으면 nil), ResoldNote 는 장부를 못 읽었을 때 근거 접기에 넣는 한 줄임.
	Resold     *ptResold
	ResoldNote string

	// Tech 는 오류 원문 · 설정 원문 같은 기술 정보임 — 본문이 아니라 근거 접기 안에만 보임.
	Tech []string
	// Errors 는 입력 칸별 오류임(symbol · price · amount · shares).
	Errors map[string]string
}

// StateLabel 은 상태 알약 낱말임.
func (r preTradeResult) StateLabel() string {
	switch r.State {
	case ptStateOffHours:
		return "장 밖 시간"
	case ptStateChase:
		return "추격 자리"
	case ptStateNone:
		return "추격 신호 없음"
	default:
		return "판정 못 함"
	}
}

var (
	ptKRSymbolPattern = regexp.MustCompile(`^[0-9]{6}$`)
	ptUSSymbolPattern = regexp.MustCompile(`^[A-Z][A-Z0-9.]{0,9}$`)
	ptSharesPattern   = regexp.MustCompile(`^[0-9]{1,9}$`)
)

// preTradeSymbol 은 종목 코드를 검사하고 시장을 정함 — KR 6자리 숫자, 그 밖은 US 티커(verifylive.MarketOf 와 같은 규칙).
func preTradeSymbol(raw string) (symbol, market string, ok bool) {
	symbol = strings.ToUpper(strings.TrimSpace(raw))
	market = verifylive.MarketOf(symbol)
	if market == verifylive.MarketKR {
		return symbol, market, ptKRSymbolPattern.MatchString(symbol)
	}
	return symbol, verifylive.MarketUS, ptUSSymbolPattern.MatchString(symbol)
}

// ptCause 는 「판정 못 함」 의 사람 문장 하나임 — transient 면 다시 조회로 풀릴 수 있는 사유.
type ptCause struct {
	say       string
	transient bool
}

// computePreTrade 는 design D3 · D1-6 의 계산 전부임. 칸 하나를 못 구해도 다른 칸은 계속 셈(추정 · 0 채움 없음).
func computePreTrade(in preTradeInput) preTradeResult {
	out := preTradeResult{Market: in.Market, Symbol: in.Symbol, State: ptStateUnknown, Errors: map[string]string{}}
	out.Ticket = preTradeTicket{State: ptStateUnknown, Market: in.Market, Symbol: in.Symbol, QuoteAt: in.QuoteAt}
	market, err := clock.ParseMarket(in.Market)
	if err != nil {
		out.Errors["symbol"] = "시장을 알 수 없음: " + in.Market
		return out
	}
	loc, err := market.Location()
	if err != nil {
		out.Errors["symbol"] = "거래소 시간대를 읽지 못함: " + err.Error()
		return out
	}
	r := in.Reading

	// 판정 못 한 사유는 처음 것 하나만 본문 문장이 되고, 원문은 기술 정보로 감(같은 문장은 한 번).
	var causes []ptCause
	cause := func(say, tech string, transient bool) {
		for _, c := range causes {
			if c.say == say {
				return
			}
		}
		causes = append(causes, ptCause{say: say, transient: transient})
		if tech != "" {
			out.Tech = append(out.Tech, tech)
		}
	}
	readSay := in.ReadSay
	if readSay == "" {
		readSay = "오늘 시세를 읽지 못했어요."
	}
	readTransient := !in.ReadPermanent

	// --- 시세 · 일봉 -------------------------------------------------------------
	last := ptRead(in.ReadErr, r.LastErr, "지금가 없음", r.Last)
	if last.why == "" {
		out.Last = ptKnown(ptPrice(last.v, in.Market), "")
	} else {
		out.Last = ptUnknown(last.why)
	}
	completed, today, dailyWhy := ptSplitDaily(in.ReadErr, r, in.Now.In(loc).Format("2006-01-02"), loc)
	atr, atrWhy := preTradeATR(completed)
	if dailyWhy != "" {
		atr, atrWhy = nil, dailyWhy
	}
	if atr != nil {
		note := ""
		if in.Market != verifylive.MarketKR {
			note = "US 일봉의 오늘 봉 구분(뉴욕 날짜)은 아직 실측 전"
			out.Tech = append(out.Tech, note)
		}
		out.ATR = ptKnown(ptATRText(atr, in.Market), note)
	} else {
		out.ATR = ptUnknown(atrWhy)
	}

	low, lowWhy := (*big.Rat)(nil), dailyWhy
	if lowWhy == "" && today == nil {
		lowWhy = "오늘 저점 없음 — 오늘 일봉이 아직 없음(개장 전)"
	}
	if lowWhy == "" {
		open, okOpen := ptRat(today.Open)
		l, okLow := ptRat(today.Low)
		if !okLow {
			lowWhy = "오늘 저점 없음 — 오늘 일봉의 저가가 0 이하"
		} else {
			low = l
			out.TodayLow = ptKnown(ptPrice(low, in.Market), "")
			if okOpen {
				out.FirstTrade = ptKnown(ptPrice(open, in.Market), "")
			} else {
				out.FirstTrade = ptUnknown("오늘 첫 거래가가 0 이하")
			}
		}
	}
	if lowWhy != "" {
		out.TodayLow, out.FirstTrade = ptUnknown(lowWhy), ptUnknown(lowWhy)
	}

	switch {
	case last.why != "":
		out.Rise = ptUnknown(last.why)
	case low == nil:
		out.Rise = ptUnknown(lowWhy)
	default:
		rise := new(big.Rat).Quo(new(big.Rat).Sub(last.v, low), low)
		out.Rise = ptKnown(ptPercent(rise.Mul(rise, big.NewRat(100, 1)), true), "")
	}

	// 추격 한도 = 오늘 저점 + 2 × ATR14(호가 단위로 내림 — 그 값 이하 지정가가 한도 안).
	var limit *big.Rat
	switch {
	case low == nil:
		out.ChaseLimit = ptUnknown(lowWhy)
	case atr == nil:
		out.ChaseLimit = ptUnknown(atrWhy)
	default:
		raw := new(big.Rat).Add(low, new(big.Rat).Mul(big.NewRat(preTradeChaseMultiple, 1), atr))
		limit = ptFloorTick(raw, in.Market)
		out.ChaseLimit = ptKnown(ptPrice(limit, in.Market), "호가 단위로 내림")
	}

	// ATR 사용 배수 = (지금가 − 오늘 저점) ÷ ATR14 — 표시용 값임. 추격 판정은 호가로 내린 추격 한도로 함(사람 결정 D1-8 2번 —
	// 화면의 「N원을 넘기면 추격」 경계와 판정을 맞추고 보수 쪽으로): 지금가 ≥ 내린 한도면 추격. 내린 한도 ≤ 원래 한도라
	// 옛 판정(배수 ≥ 2)이 추격이던 지금가는 모두 여전히 추격임.
	usageChase := false
	switch {
	case last.why != "":
		out.Usage = ptUnknown(last.why)
		if in.ReadErr != "" {
			cause(readSay, in.ReadErr, readTransient)
		} else {
			cause("오늘 시세를 읽지 못했어요.", "지금가: "+last.why, true)
		}
	case low == nil:
		out.Usage = ptUnknown(lowWhy)
		switch {
		case in.ReadErr != "":
			cause(readSay, in.ReadErr, readTransient)
		case r.DailyErr != "":
			cause("일봉을 읽지 못했어요.", lowWhy, true)
		case today == nil:
			cause("오늘 거래가 아직 없어 오늘 저점을 알 수 없어요.", lowWhy, false)
		default:
			cause("오늘 저점을 읽지 못했어요.", lowWhy, true)
		}
	case atr == nil:
		out.Usage = ptUnknown(atrWhy)
		if len(completed) < preTradeATRDays+1 {
			cause(fmt.Sprintf("거래한 날이 %d일보다 적어 하루 평균 움직임을 셀 수 없어요.", preTradeATRDays+1), atrWhy, false)
		} else {
			cause("일봉 값이 맞지 않아 하루 평균 움직임을 셀 수 없어요.", atrWhy, false)
		}
	case atr.Sign() <= 0:
		out.Usage = ptUnknown("ATR14 가 0 — 나눌 수 없음")
		cause("하루 평균 움직임이 0이라 셀 수 없어요.", out.Usage.Note, false)
	default:
		usage := new(big.Rat).Quo(new(big.Rat).Sub(last.v, low), atr)
		text := ptFixed(usage, 1, true) + "배"
		out.Usage = ptKnown(text, "")
		if last.v.Cmp(limit) >= 0 {
			usageChase = true
			out.Reasons = append(out.Reasons, "추격 매수: 하루 평균 폭의 "+text+"를 이미 씀(ATR14 기준)")
		}
	}
	if !out.Usage.Known {
		out.Unjudged = append(out.Unjudged, "추격 판정 못 함 — "+out.Usage.Note)
	}

	// --- 세션 -------------------------------------------------------------------
	sessionSay, offHours := "", false
	label, caution, unjudged := preTradeSession(in.Market, in.Now, loc, in.ReadErr, r)
	switch {
	case unjudged != "":
		out.Session = ptUnknown(unjudged)
		out.Unjudged = append(out.Unjudged, unjudged)
		switch {
		case in.ReadErr != "":
			cause(readSay, in.ReadErr, readTransient)
		case r.CalendarErr != "":
			cause("거래일 달력을 읽지 못해 장 시간을 알 수 없어요.", unjudged, true)
		default:
			cause("거래일 달력의 날짜가 오늘과 맞지 않아요.", unjudged, true)
		}
	default:
		out.Session = ptKnown(label, "")
		if caution != "" {
			out.Reasons = append(out.Reasons, caution)
			sessionSay = ptSessionSay(in.Market, label)
			offHours = true
		}
	}

	// --- 상태 넷: 장 밖 시간 > 추격 자리 > 판정 못 함 > 추격 신호 없음(D1-8) ---------------------------------
	out.Caution = len(out.Reasons) > 0
	switch {
	case offHours:
		out.State = ptStateOffHours
	case usageChase:
		out.State = ptStateChase
	case len(out.Unjudged) > 0:
		out.State = ptStateUnknown
	default:
		out.State = ptStateNone
	}
	out.Ticket.State = out.State
	if usageChase {
		out.ChaseLine = ptChaseSegs(in.Market, last, limit, out.Usage.Text)
	}
	out.Why, out.Advice = ptWhy(out.State, in.Market, last, limit, out.ChaseLine, sessionSay, causes)

	// --- 가격 · 수량 · 금액 -------------------------------------------------------
	price := preTradePrice(&out, in, last, limit)
	preTradeQuantity(&out, in, price)

	// --- 예상 손절선 · 최근 매도 ----------------------------------------------------
	preTradeStopLines(&out, in, market, price, atr)
	preTradeResoldLine(&out, in, price)
	return out
}

// ptChaseSegs 는 지금가가 (호가로 내린) 추격 한도 이상일 때의 문장임. 숫자는 굵게(시안 v3 그대로).
func ptChaseSegs(market string, last ptReading, limit *big.Rat, usage string) []ptSeg {
	b := func(s string) ptSeg { return ptSeg{Text: s, Strong: true} }
	t := func(s string) ptSeg { return ptSeg{Text: s} }
	var segs []ptSeg
	if diff := new(big.Rat).Sub(last.v, limit); diff.Sign() > 0 {
		segs = append(segs, t("지금가 "), b(ptPrice(last.v, market)), t(ptJosa(market, "이", "가")+" 추격 한도보다 "), b(ptPrice(diff, market)), t(" 위예요."))
	} else {
		segs = append(segs, t("지금가 "), b(ptPrice(last.v, market)), t(ptJosa(market, "이", "가")+" 추격 한도와 같아요."))
	}
	return append(segs, t(" 오늘 이미 하루 평균 움직임의 "), b(usage), t("를 올랐습니다."))
}

// ptWhy 는 상태 알약 아래 문장임. 장 밖 시간은 세션 문장(추격 한도 초과 줄은 ChaseLine 으로 따로), 추격 자리는 초과 문장,
// 판정 못 함은 첫 사유 한 문장 + 고정 문장.
func ptWhy(state, market string, last ptReading, limit *big.Rat, chase []ptSeg, sessionSay string, causes []ptCause) ([]ptSeg, string) {
	b := func(s string) ptSeg { return ptSeg{Text: s, Strong: true} }
	t := func(s string) ptSeg { return ptSeg{Text: s} }
	switch state {
	case ptStateOffHours:
		return []ptSeg{t(sessionSay)}, ""
	case ptStateChase:
		return chase, ""
	case ptStateNone:
		// 「추격 신호 없음」 은 지금가 · 한도를 다 알고 지금가 < 내린 한도일 때만 나옴(상태 판정의 불변식).
		// 깨지면 패닉 대신 판정 못 함 문장으로 떨어짐.
		if limit == nil || last.v == nil {
			break
		}
		return []ptSeg{b(ptPrice(limit, market)), t(ptJosa(market, "을", "를") + " 넘기면 추격이에요. 지금가 "),
			b(ptPrice(last.v, market)), t(ptJosa(market, "은", "는") + " 그 아래입니다.")}, ""
	}
	first := ptCause{say: "판정에 필요한 값을 읽지 못했어요."}
	if len(causes) > 0 {
		first = causes[0]
	}
	advice := ""
	if first.transient {
		advice = preTradeTransientAdvice
	}
	return []ptSeg{t(first.say + " 추격인지 알 수 없어서 살 가격과 손절선을 보여 주지 않습니다.")}, advice
}

// ptSessionSay 는 세션 사유의 사람 문장임.
func ptSessionSay(market, label string) string {
	switch {
	case market == verifylive.MarketKR:
		return "지금은 정규장 시작 전이에요."
	case label == "프리마켓":
		return "지금은 미국 정규장 시작 전이에요."
	default:
		return "지금은 미국 정규장이 끝난 뒤예요."
	}
}

// ptJosa 는 금액 표기 뒤 조사를 고름 — KR 은 「…원」(받침 있음), US 는 「…달러」 로 읽혀 받침 없음.
func ptJosa(market, withFinal, withoutFinal string) string {
	if market == verifylive.MarketKR {
		return withFinal
	}
	return withoutFinal
}

// ptReading 은 float64 로 받은 값 하나를 정확한 유리수로 옮긴 결과임 — why 가 비면 v 가 있음.
type ptReading struct {
	v   *big.Rat
	why string
}

func ptRead(readErr, fieldErr, empty string, f float64) ptReading {
	switch {
	case readErr != "":
		return ptReading{why: readErr}
	case fieldErr != "":
		return ptReading{why: fieldErr}
	}
	v, ok := ptRat(f)
	if !ok {
		return ptReading{why: empty}
	}
	return ptReading{v: v}
}

// ptRat 은 양의 float64 를 가장 짧은 십진 표기로 되돌려 정확한 유리수로 만듦(0 이하 · NaN · 무한 = 없음).
// 공식 API 의 십진 원문을 parseDecimal 이 float64 로 바꿨으므로, 가장 짧은 표기가 원문 값과 같음.
func ptRat(f float64) (*big.Rat, bool) {
	if !(f > 0) || math.IsInf(f, 0) {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'f', -1, 64))
	return r, ok
}

// ptSplitDaily 는 일봉을 시각 순으로 정렬해 완성 봉(오늘 전)과 오늘 봉으로 가름. 날짜는 거래소 시간대로 읽음
// (KR 은 a203 의 Asia/Seoul 관례, US 는 America/New_York — US 일봉 시각 관례는 미측정, l1-evidence.md §1).
func ptSplitDaily(readErr string, r PreTradeReading, today string, loc *time.Location) ([]domain.Candle, *domain.Candle, string) {
	switch {
	case readErr != "":
		return nil, nil, readErr
	case r.DailyErr != "":
		return nil, nil, "일봉을 읽지 못함 — " + r.DailyErr
	}
	bars := append([]domain.Candle(nil), r.Daily...)
	sort.SliceStable(bars, func(i, j int) bool { return bars[i].Time.Before(bars[j].Time) })
	var completed []domain.Candle
	var todayBar *domain.Candle
	for i := range bars {
		switch day := bars[i].Time.In(loc).Format("2006-01-02"); {
		case day < today:
			completed = append(completed, bars[i])
		case day == today:
			todayBar = &bars[i]
		}
	}
	return completed, todayBar, ""
}

// preTradeATR 은 완성 일봉 마지막 15개로 ATR14(단순 평균 TR)를 셈 — 오늘 봉은 호출자가 이미 뺌.
// TR = max(고 − 저, |고 − 전일 종가|, |저 − 전일 종가|). 15개 미만이거나 값이 0 이하면 계산 불가(추정 금지).
func preTradeATR(completed []domain.Candle) (*big.Rat, string) {
	need := preTradeATRDays + 1
	if len(completed) < need {
		return nil, fmt.Sprintf("완성 일봉 %d개 — %d개 미만이라 계산 불가", len(completed), need)
	}
	window := completed[len(completed)-need:]
	prevClose, ok := ptRat(window[0].Close)
	if !ok {
		return nil, "일봉 종가가 0 이하"
	}
	sum := new(big.Rat)
	for _, bar := range window[1:] {
		high, okH := ptRat(bar.High)
		low, okL := ptRat(bar.Low)
		closing, okC := ptRat(bar.Close)
		if !okH || !okL || !okC || high.Cmp(low) < 0 {
			return nil, "일봉 값이 0 이하이거나 고가 < 저가"
		}
		tr := new(big.Rat).Sub(high, low)
		for _, edge := range []*big.Rat{high, low} {
			if gap := new(big.Rat).Abs(new(big.Rat).Sub(edge, prevClose)); gap.Cmp(tr) > 0 {
				tr = gap
			}
		}
		sum.Add(sum, tr)
		prevClose = closing
	}
	return sum.Quo(sum, big.NewRat(preTradeATRDays, 1)), ""
}

// preTradeSession 은 세션 이름과 추격 사유를 냄. 달력을 못 읽었거나 날짜가 어긋나면 unjudged 만 냄(사유로 세지 않음).
func preTradeSession(market string, now time.Time, loc *time.Location, readErr string, r PreTradeReading) (label, caution, unjudged string) {
	today := now.In(loc).Format("2006-01-02")
	switch {
	case readErr != "":
		return "", "", "세션 판정 불가 — " + readErr
	case r.CalendarErr != "":
		return "", "", "세션 판정 불가 — 거래일 달력을 읽지 못함: " + r.CalendarErr
	case r.CalendarDate != today:
		return "", "", fmt.Sprintf("세션 판정 불가 — 달력의 오늘(%s)이 거래소 날짜(%s)와 다름", r.CalendarDate, today)
	case r.Regular == nil:
		return "휴장", "", ""
	}
	if market == verifylive.MarketKR {
		switch {
		// 09:00 상수 또는 달력의 정규장 시작 전(늦게 여는 날) — 둘 중 늦은 쪽까지 사유(보수 방향).
		case now.In(loc).Hour() < preTradeKRCautionHour || now.Before(r.Regular.Open):
			return "정규장 전", fmt.Sprintf("장 시작 전 매수: KR %02d:00 전", preTradeKRCautionHour), ""
		case now.Before(r.Regular.Close):
			return "정규장", "", ""
		default:
			return "정규장 뒤", "", ""
		}
	}
	switch {
	case now.Before(r.Regular.Open):
		return "프리마켓", "정규장 밖 매수: US 프리마켓", ""
	case !now.Before(r.Regular.Close):
		return "애프터마켓", "정규장 밖 매수: US 애프터마켓", ""
	default:
		return "정규장", "", ""
	}
}

// preTradePrice 는 살 가격을 정함(사람 원문 P1-1). 입력이 있으면 호가 단위로 내린 그 값, 비면 기본 가격
// min(지금가, 추격 한도). 둘 중 하나라도 모르면 기본 가격 없음 — 지금가로 채우지 않음(모른 채 주문 기본값이 잡히지 않게).
func preTradePrice(out *preTradeResult, in preTradeInput, last ptReading, limit *big.Rat) *big.Rat {
	var def *big.Rat
	basis := ""
	switch {
	case limit == nil || last.why != "":
		out.PriceHint = "추격 한도를 몰라 가격을 비우면 계산하지 않아요."
	default:
		// 지금가가 내린 한도 이상이면 추격 판정과 같은 경계로 한도 가격을 기본값으로 씀(D1-8 2번).
		lastTick := ptFloorTick(last.v, in.Market)
		if lastTick.Cmp(limit) >= 0 {
			def, basis = limit, "limit"
			out.PriceHint = "가격을 비우면 추격 한도로 계산해요."
		} else {
			def, basis = lastTick, "last"
			out.PriceHint = "가격을 비우면 지금가로 계산해요."
		}
		out.PricePlaceholder = ptFixed(def, ptDecimals(def, in.Market), false)
	}

	if strings.TrimSpace(in.Price) == "" {
		if def == nil {
			out.Price = ptUnknown("가격을 넣어 주세요")
			return nil
		}
		out.Ticket.Price, out.Ticket.PriceBasis = def, basis
		if basis == "limit" {
			out.PriceSuffix = "이하 지정가"
			out.Price = ptKnown(ptPrice(def, in.Market), "추격 한도 가격이에요. 지금가로 사면 추격입니다.")
		} else {
			out.PriceSuffix = "지정가"
			out.Price = ptKnown(ptPrice(def, in.Market), "지금가예요. 이 가격에 산다고 보고 계산했습니다.")
		}
		return def
	}
	raw, ok := hypotheticalNumber(strings.TrimSpace(in.Price))
	if !ok {
		out.Errors["price"] = "양의 숫자를 넣으세요(최대 32자, 소수 8자리)."
		out.Price = ptUnknown("가격을 다시 넣어 주세요")
		return nil
	}
	price := ptFloorTick(raw, in.Market)
	if price.Sign() <= 0 {
		out.Errors["price"] = "호가 단위보다 작은 가격입니다."
		out.Price = ptUnknown("가격을 다시 넣어 주세요")
		return nil
	}
	note := "넣은 가격이에요."
	if price.Cmp(raw) != 0 {
		note = "넣은 가격을 호가 단위로 내렸어요(넣은 값 " + hypotheticalText(raw) + ")."
	}
	out.Ticket.Price, out.Ticket.PriceBasis = price, "input"
	out.PriceSuffix = "지정가"
	out.Price = ptKnown(ptPrice(price, in.Market), note)

	// 넣은 가격이 지금가에서 ±10% 를 넘으면 오타 확인 한 줄(막지 않음). 정확히 10% 는 넘지 않음.
	if last.why == "" {
		gap := new(big.Rat).Mul(new(big.Rat).Quo(new(big.Rat).Sub(price, last.v), last.v), big.NewRat(100, 1))
		bound := big.NewRat(preTradePriceWarnPct, 1)
		switch {
		case gap.Cmp(bound) > 0:
			out.PriceWarn = "지금가보다 " + ptFixed(gap, 1, false) + "% 높아요 — 오타인지 확인하세요"
		case gap.Cmp(new(big.Rat).Neg(bound)) < 0:
			out.PriceWarn = "지금가보다 " + ptFixed(new(big.Rat).Neg(gap), 1, false) + "% 낮아요 — 오타인지 확인하세요"
		}
	}
	// 넣은 가격이 추격 한도보다 높으면 한 줄 더(막지 않음) — 상태는 시장만 보므로 넣은 가격의 추격은 여기서만 보임.
	// 배지와 따로 늘 계산함(장 밖 배지여도 보임 — D1-8 보완).
	if limit != nil && price.Cmp(limit) > 0 {
		over := "추격 한도 " + ptPrice(limit, in.Market) + "보다 높은 가격이에요"
		if out.PriceWarn != "" {
			over = out.PriceWarn + " · " + over
		}
		out.PriceWarn = over
	}
	return price
}

// preTradeDailyLine 은 하루 누적 상한 한 줄임 — L3 전에는 콘솔에 주문 경로가 없어 콘솔 주문은 늘 0원(시안 v3 문구).
var preTradeDailyLine = "오늘 콘솔 주문 0원 / " + ptManWon(preTradeDailyCapKRW)

// preTradeQuantity 는 주 수 ↔ 금액 환산과 1회 상한 비교를 함. 원화 환산은 원 단위 올림(상한을 넘는 쪽으로).
func preTradeQuantity(out *preTradeResult, in preTradeInput, price *big.Rat) {
	out.CapNote = preTradeDailyLine
	amount, shares := strings.TrimSpace(in.Amount), strings.TrimSpace(in.Shares)
	var count *big.Int
	switch {
	case amount != "" && shares != "":
		out.Errors["amount"] = "금액과 주 수 중 하나만 넣으세요."
	case shares != "":
		if !ptSharesPattern.MatchString(shares) || strings.Trim(shares, "0") == "" {
			out.Errors["shares"] = "1 이상의 정수 주 수를 넣으세요(소수 주 없음)."
			break
		}
		count, _ = new(big.Int).SetString(shares, 10)
	case amount != "":
		a, ok := hypotheticalNumber(amount)
		if !ok {
			out.Errors["amount"] = "양의 숫자를 넣으세요(최대 32자, 소수 8자리)."
			break
		}
		if price == nil {
			out.Shares = ptUnknown(out.Price.Note)
			break
		}
		q := new(big.Rat).Quo(a, price)
		count = new(big.Int).Quo(q.Num(), q.Denom())
		if count.Sign() == 0 {
			out.Shares = ptUnknown("금액이 1주 값보다 작아요")
			count = nil
		}
	}
	if count == nil {
		if out.Shares.Note == "" {
			out.Shares = ptUnknown("주 수나 금액을 넣어 주세요")
		}
		out.Total, out.TotalKRW = ptUnknown(out.Shares.Note), ptUnknown(out.Shares.Note)
		return
	}
	out.Shares = ptKnown(count.String()+"주", "")
	out.Ticket.Shares = count
	if price == nil {
		out.Total, out.TotalKRW = ptUnknown(out.Price.Note), ptUnknown(out.Price.Note)
		return
	}
	total := new(big.Rat).Mul(new(big.Rat).SetInt(count), price)
	out.Total = ptKnown(ptPrice(total, in.Market), "")
	out.Ticket.Total = total

	won := total
	if in.Market != verifylive.MarketKR {
		rate, ok := new(big.Rat).SetString(strings.TrimSpace(in.Reading.USDKRW))
		if in.ReadErr != "" || !ok || rate.Sign() <= 0 {
			why := "환율 없음"
			if in.Reading.FXErr != "" {
				why += " — " + in.Reading.FXErr
				out.Tech = append(out.Tech, "환율: "+in.Reading.FXErr)
			}
			out.TotalKRW = ptUnknown(why)
			out.CapNote = "환율을 읽지 못해 " + ptManWon(preTradeOnceCapKRW) + "과 비교하지 못했어요 · " + preTradeDailyLine
			return
		}
		won = new(big.Rat).Mul(total, rate)
	}
	wonCeil := ptCeilInt(won)
	out.TotalKRW = ptKnown(ptGroup(wonCeil.String())+"원", ptWonNote(in.Market))
	out.Ticket.TotalKRW = wonCeil
	out.CapOver = wonCeil.Cmp(big.NewInt(preTradeOnceCapKRW)) > 0
	out.Ticket.CapOver = out.CapOver
	if out.CapOver {
		out.CapTag = ptManWon(preTradeOnceCapKRW) + " 넘음"
	} else {
		out.CapTag = ptManWon(preTradeOnceCapKRW) + " 안"
	}
}

// ptManWon 은 만 원 단위로 나누어 떨어지는 원 금액을 「300만 원」 처럼 보임(상한 안내 전용).
func ptManWon(won int64) string {
	return ptGroup(strconv.FormatInt(won/10_000, 10)) + "만 원"
}

func ptWonNote(market string) string {
	if market == verifylive.MarketKR {
		return ""
	}
	return "공식 매수 기준 환율로 환산, 원 단위 올림"
}

// preTradeStopLines 는 그 가격에 샀다고 보고 엔진이 걸 손절선을 셈 — 엔진과 같은 공개 함수만 부름.
//
//	처음 손절  exitpolicy.SyntheticStop(가격, engine.adoption.default_stop_pct) — 엔진 편입 경로의 그 함수.
//	본전      costs.DefaultModel().BreakEvenSellPrice(가격, "1", 시장) — 엔진 ExitObserver 의 opts.Costs 와 같은 생성자.
//	추적 하한  위 세 배율(엔진 상수 사본) · 설정의 추적 하한 토글.
//	손절 폭   (살 가격 − 손절가) ÷ ATR14 — 2.0 미만이면 「평범한 날에도 닿을 수 있어요」(ATR 을 모르면 줄 생략).
func preTradeStopLines(out *preTradeResult, in preTradeInput, market clock.Market, price, atr *big.Rat) {
	out.Adoption, out.AdoptionWarn = preTradeAdoptionScope(in)
	if price == nil {
		out.Stop, out.BreakEven, out.Trailing = ptUnknown(out.Price.Note), ptUnknown(out.Price.Note), ptUnknown(out.Price.Note)
		return
	}
	priceText := hypotheticalText(price)
	pct := in.Adoption.DefaultStopPct
	switch {
	case !in.AdoptionWired:
		out.Stop = ptUnknown("손절 % 설정을 읽지 못했어요")
		out.Tech = append(out.Tech, "편입 설정 읽기가 이 콘솔에 연결되어 있지 않음")
	case in.AdoptionErr != "":
		out.Stop = ptUnknown("손절 % 설정을 읽지 못했어요")
		out.Tech = append(out.Tech, "편입 설정 읽기 실패 — "+in.AdoptionErr)
	case in.AdoptionVerdict != "":
		out.Stop = ptUnknown("손절 % 설정이 거부된 상태예요")
		out.Tech = append(out.Tech, "편입 설정 거부 — "+in.AdoptionVerdict)
	case pct == 0:
		out.Stop = ptUnknown("손절 % 설정이 비어 있어요")
	default:
		stop, err := exitpolicy.SyntheticStop(priceText, pct)
		if err != nil {
			out.Stop = ptUnknown("손절선을 계산하지 못했어요")
			out.Tech = append(out.Tech, "손절선 계산 — "+err.Error())
			break
		}
		stopRat, _ := new(big.Rat).SetString(stop)
		out.Stop = ptKnown(ptPrice(stopRat, in.Market), "")
		out.StopTag = "−" + fractionPercentText(pct) + "%"
		out.Ticket.Stop = stopRat
		if atr != nil && atr.Sign() > 0 {
			width := new(big.Rat).Quo(new(big.Rat).Sub(price, stopRat), atr)
			out.StopNote = "하루 평균 움직임의 " + ptFixed(width, 1, true) + "배"
			if width.Cmp(big.NewRat(preTradeStopNormalMultiple, 1)) < 0 {
				out.StopNote += " — 평범한 날에도 닿을 수 있어요"
			}
		}
	}

	breakEven, err := costs.DefaultModel().BreakEvenSellPrice(priceText, "1", market)
	if err != nil {
		out.BreakEven = ptUnknown(err.Error())
		out.Trailing = ptUnknown("본전이 없어 계산 못 함")
		out.Tech = append(out.Tech, "본전 계산 — "+err.Error())
		return
	}
	out.BreakEvenRaw = breakEven
	beRat, _ := new(big.Rat).SetString(breakEven)
	out.BreakEven = ptKnown(ptPriceUp(beRat, in.Market), "엔진과 같은 비용 계산 · 표시는 올림")

	switch {
	case in.ReadErr != "":
		out.Trailing = ptUnknown(in.ReadErr)
	case in.Reading.TrailingFloorErr != "":
		out.Trailing = ptUnknown("추적 하한 설정을 읽지 못함")
		out.Tech = append(out.Tech, "추적 하한 설정 읽기 실패 — "+in.Reading.TrailingFloorErr)
	case !in.Reading.TrailingFloor:
		out.Trailing = ptKnown("손절선이 따라 올라가지 않아요", "추적 하한이 꺼져 있어 처음 손절선만 지켜요")
	default:
		out.Trailing = preTradeTrailing(in.Market, price, priceText, breakEven)
	}
}

// preTradeTrailing 은 「오르면」 줄임 — 무장 상승률(KR: 가격 × 1.012, US: 그것과 본전 × 1.007 중 큰 값)과 추적 폭.
func preTradeTrailing(marketText string, price *big.Rat, priceText, breakEven string) preTradeValue {
	armText, err := exitpolicy.ScaledPrice(priceText, preTradeTrailTrigger)
	if err != nil {
		return ptUnknown(err.Error())
	}
	arm, _ := new(big.Rat).SetString(armText)
	if marketText != verifylive.MarketKR {
		marginText, err := exitpolicy.ScaledPrice(breakEven, preTradeTrailUSMargin)
		if err != nil {
			return ptUnknown(err.Error())
		}
		if margin, _ := new(big.Rat).SetString(marginText); margin.Cmp(arm) > 0 {
			arm = margin
		}
	}
	armPct := new(big.Rat).Mul(new(big.Rat).Sub(new(big.Rat).Quo(arm, price), big.NewRat(1, 1)), big.NewRat(100, 1))
	keep, _ := new(big.Rat).SetString(preTradeTrailKeep)
	drop := new(big.Rat).Mul(new(big.Rat).Sub(big.NewRat(1, 1), keep), big.NewRat(100, 1))
	return ptKnown(ptPercent(armPct, true)+" 넘으면 손절선이 본전으로", "그 뒤 고점에서 "+hypotheticalText(drop)+"% 밀리면 팔아요")
}

// preTradeResoldLine 은 장부의 30일 안 마지막 매도를 한 줄로 만듦. 살 가격 > 판 값이면 경고(주황 상자), 아니면 중립 한 줄.
// 장부를 못 읽으면 줄은 생략하고 근거 접기에 한 줄만 둠(사람 원문 질문 3 — 이력이 없으면 생략).
func preTradeResoldLine(out *preTradeResult, in preTradeInput, price *big.Rat) {
	switch {
	case in.LastSellErr != "":
		out.ResoldNote = "최근 매도 기록을 읽지 못함"
		out.Tech = append(out.Tech, "최근 매도 — "+in.LastSellErr)
	case in.LastSell != nil:
		sold, ok := new(big.Rat).SetString(strings.TrimSpace(in.LastSell.Price))
		if !ok || sold.Sign() <= 0 {
			out.ResoldNote = "최근 매도 기록을 읽지 못함"
			out.Tech = append(out.Tech, fmt.Sprintf("최근 매도 평균가를 읽지 못함: %q", in.LastSell.Price))
			return
		}
		out.Resold = &ptResold{
			Date:  in.LastSell.At.In(ptKST).Format("01-02"),
			Price: ptPrice(sold, in.Market),
			Warn:  price != nil && price.Cmp(sold) > 0,
		}
	}
}

// ptKST 는 화면의 모든 날짜 · 시각을 읽는 시간대임(사람 원문 P1-4 — 한국 시간).
var ptKST = func() *time.Location {
	loc, err := clock.MarketKR.Location()
	if err != nil {
		return time.FixedZone("KST", 9*60*60)
	}
	return loc
}()

// preTradeAdoptionScope 는 이 종목을 사면 엔진이 손절을 거는지 한 줄로 말함(경고면 warn — 경고일 때만 화면에 보임).
func preTradeAdoptionScope(in preTradeInput) (string, bool) {
	if !in.AdoptionWired || in.AdoptionErr != "" {
		return "자동관리 설정을 읽지 못해 엔진이 손절을 걸지 알 수 없어요.", true
	}
	if in.AdoptionVerdict != "" {
		return "자동관리 설정이 거부된 상태라 엔진이 손절을 걸지 않아요.", true
	}
	has := func(list []string) bool {
		for _, s := range list {
			if strings.EqualFold(strings.TrimSpace(s), in.Symbol) {
				return true
			}
		}
		return false
	}
	switch {
	case has(in.Adoption.ExcludeSymbols):
		return "자동관리 제외 종목이라 사도 엔진이 손절을 걸지 않아요.", true
	case in.Adoption.Enabled || has(in.Adoption.IncludeSymbols):
		return "사면 엔진이 앱에서 산 종목처럼 손절을 걸어요.", false
	default:
		return "자동관리가 꺼져 있어 사도 엔진이 손절을 걸지 않아요.", true
	}
}

// --- 값 표시 -----------------------------------------------------------------------

// ptFloorTick 은 가격을 그 가격대의 호가 단위로 내림(KR 은 KRX 표, US 는 1달러 이상 0.01 · 미만 0.0001 — verifylive.TickSize).
// 나눗셈 · 내림은 유리수로 함 — float 로 하면 12.34/0.01 이 1233.999… 가 되어 한 틱 내려감.
func ptFloorTick(price *big.Rat, market string) *big.Rat {
	f, _ := price.Float64()
	tick, _ := new(big.Rat).SetString(strconv.FormatFloat(verifylive.TickSize(f, market), 'f', -1, 64))
	return hypotheticalFloor(price, tick)
}

// ptDecimals 는 시장별 가격 표시 자릿수임 — KR 원 단위, US 1달러 이상 센트 · 미만 0.0001.
func ptDecimals(r *big.Rat, market string) int {
	if market == verifylive.MarketKR {
		return 0
	}
	if r.Cmp(big.NewRat(1, 1)) < 0 {
		return 4
	}
	return 2
}

// ptPriceUp 은 표시 자릿수에서 올림한 가격임 — 본전 · 무장가처럼 「이 값 이상」 이어야 하는 값에 씀(반올림하면 본전 아래가 보일 수 있음).
func ptPriceUp(r *big.Rat, market string) string {
	scale := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(ptDecimals(r, market))), nil))
	up := new(big.Rat).Quo(new(big.Rat).SetInt(ptCeilInt(new(big.Rat).Mul(r, scale))), scale)
	return ptPrice(up, market)
}

func ptPrice(r *big.Rat, market string) string {
	text := ptFixed(r, ptDecimals(r, market), false)
	if market == verifylive.MarketKR {
		return text + "원"
	}
	return "$" + text
}

// ptATRText 는 ATR 을 가격보다 한 자리 더 보임(KR 원 아래 한 자리).
func ptATRText(r *big.Rat, market string) string {
	text := ptFixed(r, ptDecimals(r, market)+1, false)
	if market == verifylive.MarketKR {
		return text + "원"
	}
	return "$" + text
}

func ptPercent(r *big.Rat, signed bool) string {
	text := ptFixed(r, 1, false) + "%"
	if signed && r.Sign() > 0 {
		return "+" + text
	}
	return text
}

// ptFixed 는 유리수를 소수 d 자리로 보임(truncate 면 0 쪽으로 버림, 아니면 반올림) — 정수부는 세 자리마다 쉼표.
func ptFixed(r *big.Rat, d int, truncate bool) string {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(d)), nil)
	x := new(big.Rat).Mul(r, new(big.Rat).SetInt(scale))
	negative := x.Sign() < 0
	x.Abs(x)
	q, rem := new(big.Int).QuoRem(x.Num(), x.Denom(), new(big.Int))
	if !truncate && new(big.Int).Mul(rem, big.NewInt(2)).Cmp(x.Denom()) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	digits := q.String()
	for len(digits) <= d {
		digits = "0" + digits
	}
	text := ptGroup(digits[:len(digits)-d])
	if d > 0 {
		text += "." + digits[len(digits)-d:]
	}
	if negative && q.Sign() != 0 {
		text = "-" + text
	}
	return text
}

// ptCeilInt 는 양의 유리수를 정수로 올림.
func ptCeilInt(r *big.Rat) *big.Int {
	q, rem := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	if rem.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return q
}

// ptGroup 은 정수 숫자열에 세 자리마다 쉼표를 넣음.
func ptGroup(digits string) string {
	var b strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
