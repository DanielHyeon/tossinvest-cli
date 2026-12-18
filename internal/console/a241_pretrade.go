package console

// a241_pretrade.go — 「사기 전 확인」(/buy-check) 의 읽기 seam 과 계산(change a241 design D3).
//
// 화면은 읽기만 함: 상태 변경 route · 주문 능력 · 설정 쓰기 없음(design D2 L1). 「주의 / 보통」 판정은 표시일 뿐
// 아무것도 막지 않음(spec console-pre-buy-order). 계산은 시세 seam 과 떨어진 순수 함수라 시험이 경계를 직접 잼.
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

// 주의 기준(design D3). 2주 72건 표본에서 나온 값이라 화면에 「바뀔 수 있음」 을 같이 적음 — 바꾸려면 이 자리 + 사람 결정.
const (
	// preTradeChaseMultiple 은 ATR 사용 배수의 주의 기준임 — 이 값 이상이면 「추격 매수」 주의.
	preTradeChaseMultiple = 2
	// preTradeKRCautionHour 는 KR 장 시작 전 주의의 기준 시각(KST, 시 단위)임 — 이 시각 전이면 주의.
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
	preTradeOnceCapKRW  = 3_000_000
	preTradeDailyCapKRW = 50_000_000
)

// preTradeFairValueText 는 기업가치 적정가 칸의 고정 문구임 — L2(재무 자료 경로)가 사람 결정으로 뒤로 밀림(design D1-5 · D5).
const preTradeFairValueText = "계산 불가 — 재무 자료 경로 없음"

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

// preTradeInput 은 계산 한 번의 입력 전부임 — 읽은 값 · 사람이 넣은 값 · 편입 설정 · 지금 시각.
type preTradeInput struct {
	Market, Symbol string // Market 은 "KR" | "US"
	Now            time.Time
	Reading        PreTradeReading
	// ReadErr 는 읽기 전체가 없는 사유임(배선 없음 · 브로커 실패 · 검증 중 보류). 비어 있지 않으면 Reading 은 보지 않음.
	ReadErr string
	// Price · Amount · Shares 는 사람이 넣은 문자열 그대로임(빈 값 허용).
	Price, Amount, Shares string
	// 편입 설정(콘솔이 이미 받는 AdoptionSettings.Load 결과).
	AdoptionWired   bool
	Adoption        config.Adoption
	AdoptionVerdict string
	AdoptionErr     string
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

// preTradeResult 는 화면이 그대로 그리는 계산 결과임.
type preTradeResult struct {
	Market, Symbol string
	// Caution 은 주의 사유가 하나라도 있음. Unjudged 는 판정 못 한 기준(주의로 세지 않음 — design D3).
	Caution  bool
	Reasons  []string
	Unjudged []string

	Last, FirstTrade, TodayLow, Rise, ATR, Usage, ChaseLimit, Session preTradeValue
	// ChaseAdvice 는 지금가가 추격 한도보다 높을 때의 권고 한 줄임(막지 않음).
	ChaseAdvice string

	// Price 는 계산에 쓴 가격(입력이면 호가 단위로 내림, 비면 지금가)임.
	Price                     preTradeValue
	Stop, BreakEven, Trailing preTradeValue
	// BreakEvenRaw 는 비용 모형이 낸 본전 원문임(시험이 엔진 모형 값과 대조).
	BreakEvenRaw string
	Adoption     string
	AdoptionWarn bool

	Shares, Total, TotalKRW preTradeValue
	CapOnce                 string
	CapOver                 bool
	CapDaily                string

	FairValue string
	// Errors 는 입력 칸별 오류임(symbol · price · amount · shares).
	Errors map[string]string
}

// Verdict 는 화면 맨 위 판정 낱말임.
func (r preTradeResult) Verdict() string {
	if r.Caution {
		return "주의"
	}
	return "보통"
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

// computePreTrade 는 design D3 의 계산 전부임. 칸 하나를 못 구해도 다른 칸은 계속 셈(추정 · 0 채움 없음).
func computePreTrade(in preTradeInput) preTradeResult {
	out := preTradeResult{Market: in.Market, Symbol: in.Symbol, FairValue: preTradeFairValueText, Errors: map[string]string{}}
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
	if limit != nil && last.why == "" && last.v.Cmp(limit) > 0 {
		out.ChaseAdvice = "지금가가 추격 한도보다 높음 — 한도 가격 " + ptPrice(limit, in.Market) + " 이하로 지정가 매수를 권함(막지는 않음)."
	}

	// ATR 사용 배수 = (지금가 − 오늘 저점) ÷ ATR14. 표시는 소수 한 자리 내림이라 주의 기준(≥ 2)과 어긋나지 않음.
	switch {
	case last.why != "":
		out.Usage = ptUnknown(last.why)
	case low == nil:
		out.Usage = ptUnknown(lowWhy)
	case atr == nil:
		out.Usage = ptUnknown(atrWhy)
	case atr.Sign() <= 0:
		out.Usage = ptUnknown("ATR14 가 0 — 나눌 수 없음")
	default:
		usage := new(big.Rat).Quo(new(big.Rat).Sub(last.v, low), atr)
		text := ptFixed(usage, 1, true) + "배"
		out.Usage = ptKnown(text, "")
		if usage.Cmp(big.NewRat(preTradeChaseMultiple, 1)) >= 0 {
			out.Reasons = append(out.Reasons, "추격 매수: 하루 평균 폭의 "+text+"를 이미 씀(ATR14 기준)")
		}
	}
	if !out.Usage.Known {
		out.Unjudged = append(out.Unjudged, "추격 판정 못 함 — "+out.Usage.Note)
	}

	// --- 세션 -------------------------------------------------------------------
	label, caution, unjudged := preTradeSession(in.Market, in.Now, loc, in.ReadErr, r)
	switch {
	case unjudged != "":
		out.Session = ptUnknown(unjudged)
		out.Unjudged = append(out.Unjudged, unjudged)
	default:
		out.Session = ptKnown(label, "")
		if caution != "" {
			out.Reasons = append(out.Reasons, caution)
		}
	}
	out.Caution = len(out.Reasons) > 0

	// --- 가격 · 수량 · 금액 -------------------------------------------------------
	price := preTradePrice(&out, in, last)
	preTradeQuantity(&out, in, price)

	// --- 예상 손절선 -------------------------------------------------------------
	preTradeStopLines(&out, in, market, price)
	return out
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

// preTradeSession 은 세션 이름과 주의 사유를 냄. 달력을 못 읽었거나 날짜가 어긋나면 unjudged 만 냄(주의로 세지 않음).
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
		return "오늘 휴장(정규장 없음)", "", ""
	}
	if market == verifylive.MarketKR {
		switch {
		// 09:00 상수 또는 달력의 정규장 시작 전(늦게 여는 날) — 둘 중 늦은 쪽까지 주의(보수 방향).
		case now.In(loc).Hour() < preTradeKRCautionHour || now.Before(r.Regular.Open):
			return "정규장 전(NXT 프리마켓)", fmt.Sprintf("장 시작 전 매수: KR %02d:00 전", preTradeKRCautionHour), ""
		case now.Before(r.Regular.Close):
			return "정규장 시간대", "", ""
		default:
			return "정규장 뒤(NXT 애프터마켓)", "", ""
		}
	}
	switch {
	case now.Before(r.Regular.Open):
		return "프리마켓", "정규장 밖 매수: US 프리마켓", ""
	case !now.Before(r.Regular.Close):
		return "애프터마켓 · 장 마감 뒤", "정규장 밖 매수: US 애프터마켓", ""
	default:
		return "정규장", "", ""
	}
}

// preTradePrice 는 계산에 쓸 가격을 정함 — 입력이 있으면 호가 단위로 내리고, 없으면 지금가.
func preTradePrice(out *preTradeResult, in preTradeInput, last ptReading) *big.Rat {
	if strings.TrimSpace(in.Price) == "" {
		if last.why != "" {
			out.Price = ptUnknown("가격을 넣거나 지금가가 있어야 함 — " + last.why)
			return nil
		}
		out.Price = ptKnown(ptPrice(last.v, in.Market), "지금가")
		return last.v
	}
	raw, ok := hypotheticalNumber(strings.TrimSpace(in.Price))
	if !ok {
		out.Errors["price"] = "양의 숫자를 넣으세요(최대 32자, 소수 8자리)."
		out.Price = ptUnknown("가격 입력 오류")
		return nil
	}
	price := ptFloorTick(raw, in.Market)
	if price.Sign() <= 0 {
		out.Errors["price"] = "호가 단위보다 작은 가격입니다."
		out.Price = ptUnknown("가격 입력 오류")
		return nil
	}
	note := "넣은 가격"
	if price.Cmp(raw) != 0 {
		note = "호가 단위로 내림(넣은 값 " + hypotheticalText(raw) + ")"
	}
	out.Price = ptKnown(ptPrice(price, in.Market), note)
	return price
}

// preTradeQuantity 는 주 수 ↔ 금액 환산과 1회 상한 비교를 함. 원화 환산은 원 단위 올림(상한을 넘는 쪽으로).
func preTradeQuantity(out *preTradeResult, in preTradeInput, price *big.Rat) {
	out.CapDaily = fmt.Sprintf("하루 누적 상한 %s원 — 콘솔 주문 기능이 생기면 그날 접수분으로 셈(지금은 셀 것 없음).", ptGroup(strconv.Itoa(preTradeDailyCapKRW)))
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
			out.Shares = ptUnknown("금액이 1주 가격보다 작음")
			count = nil
		}
	}
	if count == nil {
		if out.Shares.Note == "" {
			out.Shares = ptUnknown("금액 또는 주 수를 넣으면 계산함")
		}
		out.Total, out.TotalKRW = ptUnknown(out.Shares.Note), ptUnknown(out.Shares.Note)
		out.CapOnce = fmt.Sprintf("1회 상한 %s원 — 총액이 있어야 비교함.", ptGroup(strconv.Itoa(preTradeOnceCapKRW)))
		return
	}
	out.Shares = ptKnown(count.String()+"주", "")
	if price == nil {
		out.Total, out.TotalKRW = ptUnknown(out.Price.Note), ptUnknown(out.Price.Note)
		out.CapOnce = "1회 상한 — 가격이 없어 비교 못 함."
		return
	}
	total := new(big.Rat).Mul(new(big.Rat).SetInt(count), price)
	out.Total = ptKnown(ptPrice(total, in.Market), "")

	won := total
	if in.Market != verifylive.MarketKR {
		rate, ok := new(big.Rat).SetString(strings.TrimSpace(in.Reading.USDKRW))
		if in.ReadErr != "" || !ok || rate.Sign() <= 0 {
			why := "환율 없음"
			if in.Reading.FXErr != "" {
				why += " — " + in.Reading.FXErr
			}
			out.TotalKRW = ptUnknown(why)
			out.CapOnce = "1회 상한 " + ptGroup(strconv.Itoa(preTradeOnceCapKRW)) + "원 — 환율 없음이라 비교 못 함."
			return
		}
		won = new(big.Rat).Mul(total, rate)
	}
	wonCeil := ptCeilInt(won)
	out.TotalKRW = ptKnown(ptGroup(wonCeil.String())+"원", ptWonNote(in.Market))
	if wonCeil.Cmp(big.NewInt(preTradeOnceCapKRW)) > 0 {
		out.CapOver = true
		out.CapOnce = "1회 상한 " + ptGroup(strconv.Itoa(preTradeOnceCapKRW)) + "원 초과 — 콘솔 주문(다음 단계)은 이 총액을 받지 않음."
	} else {
		out.CapOnce = "1회 상한 " + ptGroup(strconv.Itoa(preTradeOnceCapKRW)) + "원 이내."
	}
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
//	추적 하한  위 세 배율(엔진 상수 사본) · config 의 exit_trailing_floor.
func preTradeStopLines(out *preTradeResult, in preTradeInput, market clock.Market, price *big.Rat) {
	out.Adoption, out.AdoptionWarn = preTradeAdoptionScope(in)
	if price == nil {
		out.Stop, out.BreakEven, out.Trailing = ptUnknown(out.Price.Note), ptUnknown(out.Price.Note), ptUnknown(out.Price.Note)
		return
	}
	priceText := hypotheticalText(price)
	pct := in.Adoption.DefaultStopPct
	switch {
	case !in.AdoptionWired:
		out.Stop = ptUnknown("편입 설정 seam 미배선")
	case in.AdoptionErr != "":
		out.Stop = ptUnknown("편입 설정을 읽지 못함 — " + in.AdoptionErr)
	case in.AdoptionVerdict != "":
		out.Stop = ptUnknown("편입 설정이 거부됨 — " + in.AdoptionVerdict)
	case pct == 0:
		out.Stop = ptUnknown("편입 손절 % 가 비어 있음")
	default:
		stop, err := exitpolicy.SyntheticStop(priceText, pct)
		if err != nil {
			out.Stop = ptUnknown(err.Error())
			break
		}
		stopRat, _ := new(big.Rat).SetString(stop)
		out.Stop = ptKnown(ptPrice(stopRat, in.Market)+" (−"+fractionPercentText(pct)+"%)", "엔진은 편입 때 본 시세로 정함 — 체결가와 다르면 그만큼 다름")
	}

	breakEven, err := costs.DefaultModel().BreakEvenSellPrice(priceText, "1", market)
	if err != nil {
		out.BreakEven = ptUnknown(err.Error())
		out.Trailing = ptUnknown("본전이 없어 계산 못 함")
		return
	}
	out.BreakEvenRaw = breakEven
	beRat, _ := new(big.Rat).SetString(breakEven)
	out.BreakEven = ptKnown(ptPriceUp(beRat, in.Market), "비용 포함(엔진 비용 모형) · 표시는 올림")

	switch {
	case in.ReadErr != "":
		out.Trailing = ptUnknown(in.ReadErr)
	case in.Reading.TrailingFloorErr != "":
		out.Trailing = ptUnknown("추적 하한 설정을 읽지 못함 — " + in.Reading.TrailingFloorErr)
	case !in.Reading.TrailingFloor:
		out.Trailing = ptKnown("추적 하한 꺼짐 — 처음 손절선만 지킴", "config exit_trailing_floor(다음 엔진 기동 값)")
	default:
		out.Trailing = preTradeTrailing(in.Market, price, priceText, breakEven)
	}
}

// preTradeTrailing 은 추적 하한 설명 한 줄임 — 무장가(KR: 가격 × 1.012, US: 그것과 본전 × 1.007 중 큰 값)와 추적 폭.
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
	beRat, _ := new(big.Rat).SetString(breakEven)
	return ptKnown(fmt.Sprintf("고점이 %s(%s) 이상이 되면 손절선이 본전 %s 이상으로 올라가고, 그 뒤 고점에서 %s%% 밀리면 팖.",
		ptPriceUp(arm, marketText), ptPercent(armPct, true), ptPriceUp(beRat, marketText), hypotheticalText(drop)),
		"하한 = max(본전, 고점 × "+preTradeTrailKeep+") · config exit_trailing_floor(다음 엔진 기동 값)")
}

// preTradeAdoptionScope 는 이 종목을 사면 엔진이 편입해 손절을 거는지 한 줄로 말함(경고면 warn).
func preTradeAdoptionScope(in preTradeInput) (string, bool) {
	if !in.AdoptionWired || in.AdoptionErr != "" {
		return "편입 설정을 읽지 못해 엔진이 손절을 걸지 알 수 없음.", true
	}
	if in.AdoptionVerdict != "" {
		return "편입 설정이 거부된 상태 — 엔진이 이 종목을 편입하지 않음(손절 없음).", true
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
		return "편입 제외 목록에 있음 — 이 종목을 사도 엔진이 손절을 걸지 않음.", true
	case in.Adoption.Enabled || has(in.Adoption.IncludeSymbols):
		return "편입 대상 — 사면 엔진이 앱에서 산 종목과 같이 편입해 손절을 검.", false
	default:
		return "편입 꺼짐 — 이 종목을 사도 엔진이 손절을 걸지 않음.", true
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
