package console

// a241 L1 — 「사기 전 확인」 계산(design D3)의 경계 시험. 값은 전부 지어낸 것(실제 종목 · 금액 아님).

import (
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

// 지어낸 종목 코드 — 6자리 숫자는 KR, 글자는 US 로 읽힘.
const (
	ptKRSymbol = "999999"
	ptUSSymbol = "ZZTEST"
)

var ptSeoul = mustLocation(clock.MarketKR)
var ptNewYork = mustLocation(clock.MarketUS)

func mustLocation(m clock.Market) *time.Location {
	loc, err := m.Location()
	if err != nil {
		panic(err)
	}
	return loc
}

// ptBars 는 오늘 앞 n 개의 완성 일봉(고 high · 저 low · 종가 close 고정)을 만듦 — TR 은 모두 high-low.
func ptBars(loc *time.Location, today time.Time, n int, high, low, close float64) []domain.Candle {
	bars := make([]domain.Candle, 0, n)
	for i := n; i >= 1; i-- {
		day := time.Date(today.Year(), today.Month(), today.Day()-i, 0, 0, 0, 0, loc)
		bars = append(bars, domain.Candle{Time: day, Open: close, High: high, Low: low, Close: close})
	}
	return bars
}

func ptTodayBar(loc *time.Location, today time.Time, open, high, low, close float64) domain.Candle {
	return domain.Candle{Time: time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc),
		Open: open, High: high, Low: low, Close: close}
}

// ptKRInput 은 KR 정규장 10:00(달력 정상) · 완성 일봉 15개(ATR14 = 200원) · 오늘 저점 9,900원 · 편입 3% 인 입력임.
func ptKRInput(last float64) preTradeInput {
	now := time.Date(2026, 3, 18, 10, 0, 0, 0, ptSeoul)
	daily := append(ptBars(ptSeoul, now, 15, 10100, 9900, 10000), ptTodayBar(ptSeoul, now, 9950, last, 9900, last))
	return preTradeInput{
		Market: "KR", Symbol: ptKRSymbol, Now: now,
		Reading: PreTradeReading{
			Last: last, Daily: daily, CalendarDate: "2026-03-18",
			Regular:       &PreTradeSession{Open: time.Date(2026, 3, 18, 9, 0, 0, 0, ptSeoul), Close: time.Date(2026, 3, 18, 15, 30, 0, 0, ptSeoul)},
			TrailingFloor: true,
		},
		AdoptionWired: true,
		Adoption:      config.Adoption{Enabled: true, DefaultStopPct: 0.03},
	}
}

func ptUSInput(last float64, rate string) preTradeInput {
	now := time.Date(2026, 3, 18, 11, 0, 0, 0, ptNewYork)
	daily := append(ptBars(ptNewYork, now, 15, 101, 99, 100), ptTodayBar(ptNewYork, now, 100, last, 99, last))
	return preTradeInput{
		Market: "US", Symbol: ptUSSymbol, Now: now,
		Reading: PreTradeReading{
			Last: last, Daily: daily, CalendarDate: "2026-03-18",
			Regular:       &PreTradeSession{Open: time.Date(2026, 3, 18, 9, 30, 0, 0, ptNewYork), Close: time.Date(2026, 3, 18, 16, 0, 0, 0, ptNewYork)},
			USDKRW:        rate,
			TrailingFloor: true,
		},
		AdoptionWired: true,
		Adoption:      config.Adoption{Enabled: true, DefaultStopPct: 0.05},
	}
}

func ptReasons(r preTradeResult) string { return strings.Join(r.Reasons, " | ") }

func TestA241ATRNeedsFifteenCompletedDailyBars(t *testing.T) {
	in := ptKRInput(10100)
	in.Reading.Daily = in.Reading.Daily[1:] // 완성 일봉 14개 + 오늘
	got := computePreTrade(in)
	if got.ATR.Known || !strings.Contains(got.ATR.Note, "15") {
		t.Fatalf("일봉 14개의 ATR = %+v, want 계산 불가(15개 미만)", got.ATR)
	}
	if got.ChaseLimit.Known || got.Usage.Known {
		t.Fatalf("ATR 이 없는데 추격 한도 %+v · 배수 %+v 가 계산됨", got.ChaseLimit, got.Usage)
	}
	if !got.TodayLow.Known || got.TodayLow.Text != "9,900원" {
		t.Fatalf("ATR 계산 불가가 오늘 저점 칸까지 지움: %+v", got.TodayLow)
	}

	got = computePreTrade(ptKRInput(10100))
	if !got.ATR.Known || got.ATR.Text != "200.0원" {
		t.Fatalf("일봉 15개의 ATR = %+v, want 200.0원", got.ATR)
	}
	if !got.ChaseLimit.Known || got.ChaseLimit.Text != "10,300원" {
		t.Fatalf("추격 한도 = %+v, want 9,900 + 2 × 200 = 10,300원", got.ChaseLimit)
	}
}

func TestA241ATRLeavesTodaysBarOut(t *testing.T) {
	in := ptKRInput(10100)
	// 오늘 봉의 폭을 크게 해도 ATR 은 그대로여야 함(장중 미완성 봉은 넣지 않음).
	in.Reading.Daily[len(in.Reading.Daily)-1].High = 20000
	if got := computePreTrade(in); got.ATR.Text != "200.0원" {
		t.Fatalf("오늘 봉이 ATR 에 섞임: %+v", got.ATR)
	}
}

func TestA241UsageOfExactlyTwoIsACaution(t *testing.T) {
	got := computePreTrade(ptKRInput(10300)) // (10,300 − 9,900) ÷ 200 = 2.0
	if !got.Caution || got.Usage.Text != "2.0배" || !strings.Contains(ptReasons(got), "하루 평균 폭의 2.0배를 이미 씀") {
		t.Fatalf("배수 정확히 2.0: caution=%v usage=%+v reasons=%q", got.Caution, got.Usage, got.Reasons)
	}
	got = computePreTrade(ptKRInput(10299)) // 1.995 — 표시는 내림 1.9, 주의 아님
	if got.Caution || got.Usage.Text != "1.9배" {
		t.Fatalf("배수 1.995: caution=%v usage=%+v reasons=%q", got.Caution, got.Usage, got.Reasons)
	}
	if got.State != ptStateNone {
		t.Fatalf("배수 1.995 의 상태 = %q, want 추격 신호 없음", got.State)
	}
	if got := computePreTrade(ptKRInput(10300)); got.State != ptStateChase {
		t.Fatalf("배수 2.0 의 상태 = %q, want 추격 자리", got.State)
	}
}

func TestA241NoTodayBarMeansNoTodayLow(t *testing.T) {
	in := ptKRInput(10100)
	in.Reading.Daily = in.Reading.Daily[:len(in.Reading.Daily)-1]
	got := computePreTrade(in)
	if got.TodayLow.Known || !strings.Contains(got.TodayLow.Note, "오늘 저점 없음") {
		t.Fatalf("오늘 봉 없음의 저점 = %+v", got.TodayLow)
	}
	if got.ChaseLimit.Known || !strings.Contains(got.ChaseLimit.Note, "오늘 저점 없음") {
		t.Fatalf("오늘 봉 없음의 추격 한도 = %+v", got.ChaseLimit)
	}
	if !got.ATR.Known {
		t.Fatalf("오늘 봉이 없어도 ATR 은 계산돼야 함: %+v", got.ATR)
	}
	if got.Caution {
		t.Fatalf("판정 못 한 기준이 주의로 셈: %q", got.Reasons)
	}
	if len(got.Unjudged) == 0 {
		t.Fatal("추격 판정을 못 했는데 판정 못 한 기준에 없음")
	}
}

func TestA241KRSessionCautionBeforeNine(t *testing.T) {
	in := ptKRInput(10100)
	in.Now = time.Date(2026, 3, 18, 8, 59, 0, 0, ptSeoul)
	got := computePreTrade(in)
	if !got.Caution || !strings.Contains(ptReasons(got), "09:00 전") {
		t.Fatalf("KR 08:59: caution=%v reasons=%q", got.Caution, got.Reasons)
	}
	in.Now = time.Date(2026, 3, 18, 9, 0, 0, 0, ptSeoul)
	if got := computePreTrade(in); got.Caution {
		t.Fatalf("KR 09:00 정각이 주의: %q", got.Reasons)
	}
}

func TestA241SessionUnreadableIsNotACaution(t *testing.T) {
	in := ptKRInput(10100)
	in.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul)
	in.Reading.CalendarErr = "calendar read failed"
	got := computePreTrade(in)
	if got.Caution {
		t.Fatalf("세션 판정 실패가 주의로 셈: %q", got.Reasons)
	}
	if got.Session.Known || !strings.Contains(got.Session.Note, "세션 판정 불가") {
		t.Fatalf("세션 칸 = %+v", got.Session)
	}
	if !strings.Contains(strings.Join(got.Unjudged, " "), "세션 판정 불가") {
		t.Fatalf("판정 못 한 기준 = %q", got.Unjudged)
	}

	in.Reading.CalendarErr = ""
	in.Reading.CalendarDate = "2026-03-17" // 달력의 오늘이 거래소 날짜와 다름
	if got := computePreTrade(in); got.Caution || got.Session.Known {
		t.Fatalf("날짜 어긋난 달력: caution=%v session=%+v", got.Caution, got.Session)
	}
}

func TestA241USOutsideRegularHoursIsACaution(t *testing.T) {
	in := ptUSInput(100.5, "1400")
	in.Now = time.Date(2026, 3, 18, 9, 29, 0, 0, ptNewYork)
	if got := computePreTrade(in); !got.Caution || !strings.Contains(ptReasons(got), "정규장 밖") {
		t.Fatalf("US 09:29: caution=%v reasons=%q", got.Caution, got.Reasons)
	}
	in.Now = time.Date(2026, 3, 18, 16, 0, 0, 0, ptNewYork)
	if got := computePreTrade(in); !got.Caution {
		t.Fatalf("US 16:00(장 마감 시각): caution=%v", got.Caution)
	}
	in.Now = time.Date(2026, 3, 18, 9, 30, 0, 0, ptNewYork)
	if got := computePreTrade(in); got.Caution {
		t.Fatalf("US 09:30 정각이 주의: %q", got.Reasons)
	}
}

func TestA241PriceIsFlooredToTheTick(t *testing.T) {
	cases := []struct {
		market, price, want string
	}{
		{"KR", "10049", "10,040원"}, // 10,000~20,000 구간 10원
		{"KR", "2003", "2,000원"},   // 2,000 경계 — 5원 단위
		{"KR", "1999.5", "1,999원"}, // 2,000 미만 1원
		{"KR", "20049", "20,000원"}, // 20,000~50,000 구간 50원
		{"US", "12.345", "$12.34"}, // 0.01 달러
		{"US", "12.34", "$12.34"},  // 이미 격자 위 — 부동소수 잡음으로 한 틱 내려가면 안 됨
		{"US", "0.38", "$0.3800"},  // 1달러 미만 0.0001
	}
	for _, tc := range cases {
		var in preTradeInput
		if tc.market == "KR" {
			in = ptKRInput(10100)
		} else {
			in = ptUSInput(100.5, "1400")
		}
		in.Price = tc.price
		got := computePreTrade(in)
		if !got.Price.Known || got.Price.Text != tc.want {
			t.Errorf("%s 가격 %s → %+v, want %s", tc.market, tc.price, got.Price, tc.want)
		}
	}
}

func TestA241SharesAndAmount(t *testing.T) {
	in := ptKRInput(10000)
	in.Amount = "1000000"
	got := computePreTrade(in)
	if got.Shares.Text != "100주" || got.Total.Text != "1,000,000원" {
		t.Fatalf("금액 100만 원 ÷ 10,000원: shares=%+v total=%+v", got.Shares, got.Total)
	}
	in.Amount = "1009999"
	if got := computePreTrade(in); got.Shares.Text != "100주" || got.Total.Text != "1,000,000원" {
		t.Fatalf("금액은 주 수로 내림이어야 함: shares=%+v total=%+v", got.Shares, got.Total)
	}
	in.Amount = "9999"
	if got := computePreTrade(in); got.Shares.Known || !strings.Contains(got.Shares.Note, "1주") {
		t.Fatalf("1주 값보다 작은 금액: %+v", got.Shares)
	}
	in.Amount, in.Shares = "1000000", "3"
	if got := computePreTrade(in); got.Errors["amount"] == "" {
		t.Fatal("금액과 주 수를 둘 다 넣었는데 오류가 없음")
	}
	in.Amount, in.Shares = "", "1.5"
	if got := computePreTrade(in); got.Errors["shares"] == "" {
		t.Fatal("소수 주 수를 받아들임")
	}
}

func TestA241OnceCapBoundaryIsInWonRoundedUp(t *testing.T) {
	in := ptKRInput(10000)
	in.Shares = "300"
	got := computePreTrade(in)
	if got.TotalKRW.Text != "3,000,000원" || got.CapOver {
		t.Fatalf("KR 3,000,000원: total=%+v over=%v", got.TotalKRW, got.CapOver)
	}
	in.Shares = "301"
	if got := computePreTrade(in); !got.CapOver || got.CapTag != "300만 원 넘음" {
		t.Fatalf("KR 3,010,000원: over=%v tag=%q", got.CapOver, got.CapTag)
	}

	us := ptUSInput(100.5, "1000")
	us.Price, us.Shares = "3000", "1"
	if got := computePreTrade(us); got.TotalKRW.Text != "3,000,000원" || got.CapOver {
		t.Fatalf("US $3,000 × 1,000 = 3,000,000원: total=%+v over=%v", got.TotalKRW, got.CapOver)
	}
	us.Reading.USDKRW = "1000.0001" // 3,000,000.3원 → 올림 3,000,001원
	if got := computePreTrade(us); got.TotalKRW.Text != "3,000,001원" || !got.CapOver {
		t.Fatalf("US 3,000,000.3원: total=%+v over=%v", got.TotalKRW, got.CapOver)
	}
}

func TestA241NoExchangeRateMeansNoWonTotal(t *testing.T) {
	in := ptUSInput(100.5, "")
	in.Reading.FXErr = "fx read failed"
	in.Shares = "2"
	got := computePreTrade(in)
	if !got.Total.Known || got.Total.Text != "$201.00" {
		t.Fatalf("달러 총액 = %+v", got.Total)
	}
	if got.TotalKRW.Known || !strings.Contains(got.TotalKRW.Note, "환율 없음") {
		t.Fatalf("환율 없음의 원화 = %+v", got.TotalKRW)
	}
	if got.CapOver || got.CapTag != "" || !strings.Contains(got.CapNote, "환율을 읽지 못해") {
		t.Fatalf("환율 없이 상한을 판정함: over=%v tag=%q note=%q", got.CapOver, got.CapTag, got.CapNote)
	}
}

func TestA241StopLineUsesTheEngineFunctions(t *testing.T) {
	got := computePreTrade(ptKRInput(10000))
	if !got.Stop.Known || got.Stop.Text != "9,700원" || got.StopTag != "−3%" {
		t.Fatalf("처음 손절 = %+v tag=%q, want 9,700원 · −3%%", got.Stop, got.StopTag)
	}
	want, err := costs.DefaultModel().BreakEvenSellPrice("10000", "1", clock.MarketKR)
	if err != nil {
		t.Fatal(err)
	}
	if !got.BreakEven.Known || got.BreakEvenRaw != want {
		t.Fatalf("본전 = %+v (raw %q), want 엔진 모형 값 %q", got.BreakEven, got.BreakEvenRaw, want)
	}
	if !got.Trailing.Known || got.Trailing.Text != "+1.2% 넘으면 손절선이 본전으로" || got.Trailing.Note != "그 뒤 고점에서 2% 밀리면 팔아요" {
		t.Fatalf("KR 오르면 줄 = %+v, want +1.2%% 넘으면 · 고점에서 2%%", got.Trailing)
	}

	off := ptKRInput(10000)
	off.Reading.TrailingFloor = false
	if got := computePreTrade(off); got.Trailing.Text != "손절선이 따라 올라가지 않아요" {
		t.Fatalf("토글 꺼짐 = %+v", got.Trailing)
	}
}

func TestA241USTrailingArmIsAboveTheBreakEvenMargin(t *testing.T) {
	got := computePreTrade(ptUSInput(100, "1400"))
	be, err := costs.DefaultModel().BreakEvenSellPrice("100", "1", clock.MarketUS)
	if err != nil {
		t.Fatal(err)
	}
	if got.BreakEvenRaw != be {
		t.Fatalf("US 본전 = %q, want %q", got.BreakEvenRaw, be)
	}
	// DefaultModel 의 US 본전은 +1.2% 보다 높아 무장가는 본전 × 1.007 쪽이어야 함(엔진 trailingFloorWatermark 와 같은 식).
	arm, err := exitpolicy.ScaledPrice(be, "1.007")
	if err != nil {
		t.Fatal(err)
	}
	armRat, _ := new(big.Rat).SetString(arm)
	armPct := new(big.Rat).Mul(new(big.Rat).Sub(new(big.Rat).Quo(armRat, big.NewRat(100, 1)), big.NewRat(1, 1)), big.NewRat(100, 1))
	want := ptPercent(armPct, true) + " 넘으면 손절선이 본전으로"
	if !got.Trailing.Known || got.Trailing.Text != want || want == "+1.2% 넘으면 손절선이 본전으로" {
		t.Fatalf("US 오르면 줄 = %+v, want 본전 × 1.007 = %s 의 %q", got.Trailing, arm, want)
	}
}

func TestA241AdoptionStateIsShown(t *testing.T) {
	in := ptKRInput(10000)
	in.Adoption = config.Adoption{Enabled: false, DefaultStopPct: 0.03}
	if got := computePreTrade(in); !got.AdoptionWarn || !strings.Contains(got.Adoption, "자동관리가 꺼져") {
		t.Fatalf("편입 꺼짐: warn=%v text=%q", got.AdoptionWarn, got.Adoption)
	}
	in.Adoption = config.Adoption{Enabled: true, DefaultStopPct: 0.03, ExcludeSymbols: []string{ptKRSymbol}}
	if got := computePreTrade(in); !got.AdoptionWarn || !strings.Contains(got.Adoption, "제외") {
		t.Fatalf("제외 종목: warn=%v text=%q", got.AdoptionWarn, got.Adoption)
	}
	in.Adoption = config.Adoption{IncludeSymbols: []string{ptKRSymbol}, DefaultStopPct: 0.03}
	if got := computePreTrade(in); got.AdoptionWarn {
		t.Fatalf("편입 지정 종목이 경고: %q", got.Adoption)
	}
	in.AdoptionWired = false
	if got := computePreTrade(in); got.Stop.Known {
		t.Fatalf("편입 설정 없이 손절을 셈: %+v", got.Stop)
	}
}

func TestA241AWholeReadFailureKeepsTheInputSideColumns(t *testing.T) {
	in := ptKRInput(10000)
	in.Reading = PreTradeReading{}
	in.ReadErr = "broker unavailable"
	in.Price, in.Shares = "10000", "10"
	got := computePreTrade(in)
	if got.Last.Known || !strings.Contains(got.Last.Note, "broker unavailable") {
		t.Fatalf("읽기 실패의 지금가 = %+v", got.Last)
	}
	if !got.Total.Known || got.Total.Text != "100,000원" || !got.Stop.Known {
		t.Fatalf("입력 가격으로 셀 수 있는 칸이 사라짐: total=%+v stop=%+v", got.Total, got.Stop)
	}
	if got.Caution || got.State != ptStateUnknown {
		t.Fatalf("읽기 실패: caution=%v state=%q reasons=%q", got.Caution, got.State, got.Reasons)
	}
}

func TestA241DailyOrderDoesNotMatter(t *testing.T) {
	in := ptKRInput(10100)
	bars := in.Reading.Daily
	for i, j := 0, len(bars)-1; i < j; i, j = i+1, j-1 {
		bars[i], bars[j] = bars[j], bars[i]
	}
	// 가장 오래된 봉 하나의 폭을 키워 둠 — 정렬 없이 앞 15개를 쓰면 ATR 이 달라짐.
	bars[len(bars)-1].High = 12000
	got := computePreTrade(in)
	if got.ATR.Text != "200.0원" || got.ChaseLimit.Text != "10,300원" {
		t.Fatalf("최신순 일봉: ATR=%+v limit=%+v", got.ATR, got.ChaseLimit)
	}
}

func TestA241RiseFirstTradeAndPriceInputErrors(t *testing.T) {
	got := computePreTrade(ptKRInput(10100))
	if got.Rise.Text != "+2.0%" || got.FirstTrade.Text != "9,950원" {
		t.Fatalf("저점 대비=%+v 첫 거래가=%+v", got.Rise, got.FirstTrade)
	}
	for _, price := range []string{"abc", "1" + strings.Repeat("0", 33)} {
		in := ptKRInput(10100)
		in.Price = price
		if got := computePreTrade(in); got.Errors["price"] != "양의 숫자를 넣으세요(최대 32자, 소수 8자리)." || got.Price.Known {
			t.Errorf("가격 %q: errors=%q price=%+v", price, got.Errors["price"], got.Price)
		}
	}
	in := ptKRInput(10100)
	in.Price = "0.5" // KR 1원 호가보다 작음
	if got := computePreTrade(in); got.Errors["price"] != "호가 단위보다 작은 가격입니다." {
		t.Fatalf("호가 미만 가격: %q", got.Errors["price"])
	}
}

func TestA241StopNeedsAUsableAdoptionBlock(t *testing.T) {
	cases := []struct {
		name string
		edit func(*preTradeInput)
		note string
	}{
		{"거부된 설정", func(in *preTradeInput) { in.AdoptionVerdict = "fabricated verdict" }, "손절 % 설정이 거부된 상태예요"},
		{"읽기 실패", func(in *preTradeInput) { in.AdoptionErr = "fabricated read error" }, "손절 % 설정을 읽지 못했어요"},
		{"비율 없음", func(in *preTradeInput) { in.Adoption.DefaultStopPct = 0 }, "손절 % 설정이 비어 있어요"},
	}
	for _, tc := range cases {
		in := ptKRInput(10000)
		tc.edit(&in)
		got := computePreTrade(in)
		if got.Stop.Known || got.Stop.Note != tc.note {
			t.Errorf("%s: stop=%+v, want 계산 불가 %q", tc.name, got.Stop, tc.note)
		}
		if tc.name != "비율 없음" && !got.AdoptionWarn {
			t.Errorf("%s: 편입 경고가 없음 — %q", tc.name, got.Adoption)
		}
		// 설정 원문 · 오류 원문은 본문이 아니라 기술 정보로만 감.
		if tc.name == "읽기 실패" && !strings.Contains(strings.Join(got.Tech, " "), "fabricated read error") {
			t.Errorf("%s: 오류 원문이 기술 정보에 없음 — %q", tc.name, got.Tech)
		}
	}
}

func TestA241KRLateOpenDayIsStillPreOpen(t *testing.T) {
	in := ptKRInput(10100)
	in.Reading.Regular.Open = time.Date(2026, 3, 18, 10, 0, 0, 0, ptSeoul)
	in.Now = time.Date(2026, 3, 18, 9, 30, 0, 0, ptSeoul)
	if got := computePreTrade(in); !got.Caution || !strings.Contains(ptReasons(got), "장 시작 전") {
		t.Fatalf("10시 개장일 09:30: caution=%v reasons=%q", got.Caution, got.Reasons)
	}
}

func TestA241BreakEvenIsShownRoundedUp(t *testing.T) {
	got := computePreTrade(ptKRInput(10000))
	be, _ := new(big.Rat).SetString(got.BreakEvenRaw)
	shown, _ := new(big.Rat).SetString(strings.ReplaceAll(strings.TrimSuffix(got.BreakEven.Text, "원"), ",", ""))
	if shown == nil || shown.Cmp(be) < 0 {
		t.Fatalf("본전 표시 %q 가 실제 본전 %s 보다 낮음", got.BreakEven.Text, got.BreakEvenRaw)
	}
}
