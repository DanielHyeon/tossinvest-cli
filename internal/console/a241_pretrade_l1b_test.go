package console

// a241 L1b — 승인된 시안(analysis/screens/v3)의 계산 · 상태 경계 시험. 값은 전부 지어낸 것(실제 종목 · 금액 아님).

import (
	"math/big"
	"strings"
	"testing"
	"time"
)

// ptWhyText 는 상태 문장을 굵은 글자 구분 없이 이어 붙인 것임.
func ptWhyText(r preTradeResult) string {
	var b strings.Builder
	for _, seg := range r.Why {
		b.WriteString(seg.Text)
	}
	return b.String()
}

func TestA241DefaultPriceIsTheLowerOfLastAndTheChaseLimit(t *testing.T) {
	cases := []struct {
		last          float64
		price, suffix string
		basis, hint   string
	}{
		// 지금가 10,360 > 한도 10,300 → 한도 가격.
		{10360, "10,300원", "이하 지정가", "추격 한도 가격이에요. 지금가로 사면 추격입니다.", "가격을 비우면 추격 한도로 계산해요."},
		// 지금가 = 한도 → 추격 판정과 같은 경계(≥ 내린 한도, D1-8 2번)라 한도 가격.
		{10300, "10,300원", "이하 지정가", "추격 한도 가격이에요. 지금가로 사면 추격입니다.", "가격을 비우면 추격 한도로 계산해요."},
		{10290, "10,290원", "지정가", "지금가예요. 이 가격에 산다고 보고 계산했습니다.", "가격을 비우면 지금가로 계산해요."},
		{10040, "10,040원", "지정가", "지금가예요. 이 가격에 산다고 보고 계산했습니다.", "가격을 비우면 지금가로 계산해요."},
	}
	for _, tc := range cases {
		got := computePreTrade(ptKRInput(tc.last))
		if !got.Price.Known || got.Price.Text != tc.price || got.PriceSuffix != tc.suffix || got.Price.Note != tc.basis || got.PriceHint != tc.hint {
			t.Errorf("지금가 %.0f: price=%+v suffix=%q hint=%q, want %s %s · %q · %q", tc.last, got.Price, got.PriceSuffix, got.PriceHint, tc.price, tc.suffix, tc.basis, tc.hint)
		}
		if got.Ticket.Price == nil || ptPrice(got.Ticket.Price, "KR") != tc.price {
			t.Errorf("지금가 %.0f: 주문표 가격 = %v, want %s", tc.last, got.Ticket.Price, tc.price)
		}
	}
	// 손절 · 총액은 그 살 가격으로 셈: 10,300 × 0.97 = 9,991, 10주 = 103,000.
	in := ptKRInput(10360)
	in.Shares = "10"
	got := computePreTrade(in)
	if got.Stop.Text != "9,991원" || got.Total.Text != "103,000원" {
		t.Fatalf("한도 가격 기준 손절 · 총액 = %+v · %+v, want 9,991원 · 103,000원", got.Stop, got.Total)
	}
	// 넣은 가격이면 그 가격.
	in.Price = "10200"
	if got := computePreTrade(in); got.Price.Text != "10,200원" || got.Price.Note != "넣은 가격이에요." || got.PriceSuffix != "지정가" {
		t.Fatalf("넣은 가격 = %+v suffix=%q", got.Price, got.PriceSuffix)
	}
}

func TestA241NoChaseLimitMeansNoDefaultPrice(t *testing.T) {
	for name, edit := range map[string]func(*preTradeInput){
		"일봉 14개":   func(in *preTradeInput) { in.Reading.Daily = in.Reading.Daily[1:] },
		"오늘 봉 없음":  func(in *preTradeInput) { in.Reading.Daily = in.Reading.Daily[:len(in.Reading.Daily)-1] },
		"지금가 못 읽음": func(in *preTradeInput) { in.Reading.Last = 0; in.Reading.LastErr = "fabricated" },
	} {
		in := ptKRInput(10100)
		in.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul) // 세션 사유가 있어 주문표가 보이는 상태로도 잼
		in.Shares = "10"
		edit(&in)
		got := computePreTrade(in)
		if got.Price.Known || got.Price.Note != "가격을 넣어 주세요" || got.Ticket.Price != nil {
			t.Errorf("%s: 기본 가격 = %+v ticket=%v, want 가격을 넣어 주세요(지금가로 채우지 않음)", name, got.Price, got.Ticket.Price)
		}
		if got.Stop.Known || got.Stop.Note != "가격을 넣어 주세요" || got.Total.Known || got.Total.Note != "가격을 넣어 주세요" {
			t.Errorf("%s: 손절 %+v · 총액 %+v 가 가격 없이 계산됨", name, got.Stop, got.Total)
		}
		if got.PricePlaceholder != "" {
			t.Errorf("%s: 가격 칸 자리표시 %q — 모르는 기본값을 보이면 안 됨", name, got.PricePlaceholder)
		}
	}
}

func TestA241ThreeStates(t *testing.T) {
	// 추격 자리 — 배수 사유.
	got := computePreTrade(ptKRInput(10360))
	if got.State != ptStateChase || got.StateLabel() != "추격 자리" {
		t.Fatalf("배수 2.3: state=%q", got.State)
	}
	if why := ptWhyText(got); why != "지금가 10,360원이 추격 한도보다 60원 위예요. 오늘 이미 하루 평균 움직임의 2.3배를 올랐습니다." {
		t.Fatalf("추격 문장 = %q", why)
	}
	// 지금가가 한도와 같으면(배수 정확히 2.0) 「위예요」 가 아니라 「같아요」.
	if why := ptWhyText(computePreTrade(ptKRInput(10300))); why != "지금가 10,300원이 추격 한도와 같아요. 오늘 이미 하루 평균 움직임의 2.0배를 올랐습니다." {
		t.Fatalf("한도와 같은 지금가 문장 = %q", why)
	}
	// 장 밖 시간 — 세션 사유만(배수는 1.0). 「추격 자리」 와 따로 보임(D1-8 1번).
	in := ptKRInput(10100)
	in.Now = time.Date(2026, 3, 18, 8, 59, 0, 0, ptSeoul)
	if got := computePreTrade(in); got.State != ptStateOffHours || got.StateLabel() != "장 밖 시간" || ptWhyText(got) != "지금은 정규장 시작 전이에요." || got.ChaseLine != nil {
		t.Fatalf("08:59: state=%q why=%q chase=%v", got.State, ptWhyText(got), got.ChaseLine)
	}
	// 추격 신호 없음 — 경계값 문장, 「보통」 낱말 없음.
	got = computePreTrade(ptKRInput(10040))
	if got.State != ptStateNone || got.StateLabel() != "추격 신호 없음" {
		t.Fatalf("배수 0.7: state=%q", got.State)
	}
	if why := ptWhyText(got); why != "10,300원을 넘기면 추격이에요. 지금가 10,040원은 그 아래입니다." {
		t.Fatalf("추격 신호 없음 문장 = %q", why)
	}
	// 판정 못 함 — 추격 사유가 없고 판정 못 한 기준이 있음.
	for name, edit := range map[string]func(*preTradeInput){
		"오늘 봉 없음": func(in *preTradeInput) { in.Reading.Daily = in.Reading.Daily[:len(in.Reading.Daily)-1] },
		"달력 실패":   func(in *preTradeInput) { in.Reading.CalendarErr = "fabricated calendar" },
		"읽기 실패":   func(in *preTradeInput) { in.Reading = PreTradeReading{}; in.ReadErr = "fabricated outage" },
	} {
		in := ptKRInput(10040)
		edit(&in)
		got := computePreTrade(in)
		if got.State != ptStateUnknown || got.StateLabel() != "판정 못 함" {
			t.Errorf("%s: state=%q", name, got.State)
		}
		if !strings.HasSuffix(ptWhyText(got), "추격인지 알 수 없어서 살 가격과 손절선을 보여 주지 않습니다.") {
			t.Errorf("%s: 판정 못 함 문장 = %q", name, ptWhyText(got))
		}
		if strings.Contains(ptWhyText(got), "fabricated") {
			t.Errorf("%s: 오류 원문이 본문 문장에 섞임 — %q", name, ptWhyText(got))
		}
	}
	// 판정 못 한 기준이 있어도 장 밖이면 장 밖 시간(배지 순서 장 밖 > 추격 > 판정 못 함).
	in = ptKRInput(10100)
	in.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul)
	in.Reading.Daily = in.Reading.Daily[:len(in.Reading.Daily)-1]
	if got := computePreTrade(in); got.State != ptStateOffHours {
		t.Fatalf("세션 사유 + 배수 판정 못 함: state=%q", got.State)
	}
}

func TestA241ReadFailureSentenceAndAdvice(t *testing.T) {
	in := ptKRInput(10040)
	in.Reading, in.ReadErr = PreTradeReading{}, "fabricated outage"
	got := computePreTrade(in)
	if !strings.HasPrefix(ptWhyText(got), "오늘 시세를 읽지 못했어요.") || got.Advice == "" {
		t.Fatalf("읽기 실패: why=%q advice=%q", ptWhyText(got), got.Advice)
	}
	if !strings.Contains(strings.Join(got.Tech, " "), "fabricated outage") {
		t.Fatalf("오류 원문이 기술 정보에 없음: %q", got.Tech)
	}
	// 오래 기다려도 바뀌지 않는 사유(일봉 부족)에는 「잠시 뒤 다시」 권고를 두지 않음.
	in = ptKRInput(10040)
	in.Reading.Daily = in.Reading.Daily[1:]
	if got := computePreTrade(in); got.Advice != "" || !strings.Contains(ptWhyText(got), "15일") {
		t.Fatalf("일봉 부족: why=%q advice=%q", ptWhyText(got), got.Advice)
	}
}

func TestA241StopWidthInATRMultiples(t *testing.T) {
	cases := []struct {
		pct  float64
		want string
	}{
		{0.04, "하루 평균 움직임의 2.0배"},                      // 400 ÷ 200 = 2.0 — 경계는 「평범한 날」 아님
		{0.0401, "하루 평균 움직임의 2.0배"},                    // 401 ÷ 200 = 2.005
		{0.0399, "하루 평균 움직임의 1.9배 — 평범한 날에도 닿을 수 있어요"}, // 399 ÷ 200 = 1.995 — 내림 표시
		{0.03, "하루 평균 움직임의 1.5배 — 평범한 날에도 닿을 수 있어요"},
	}
	for _, tc := range cases {
		in := ptKRInput(10000)
		in.Adoption.DefaultStopPct = tc.pct
		if got := computePreTrade(in); got.StopNote != tc.want {
			t.Errorf("손절 %.4f: note=%q, want %q", tc.pct, got.StopNote, tc.want)
		}
	}
	// ATR 을 모르면 배수 줄 생략.
	in := ptKRInput(10000)
	in.Reading.Daily = in.Reading.Daily[1:]
	in.Price = "10000"
	if got := computePreTrade(in); got.StopNote != "" || !got.Stop.Known {
		t.Fatalf("ATR 없음: stop=%+v note=%q", got.Stop, got.StopNote)
	}
}

func TestA241PriceFarFromLastIsFlaggedNotBlocked(t *testing.T) {
	cases := []struct{ price, want string }{
		// 한도 10,300 위라 한도 줄은 늘 붙음 — ±10% 줄만 경계를 잼.
		{"11000", "추격 한도 10,300원보다 높은 가격이에요"}, // 정확히 +10% — 넘지 않음
		{"11010", "지금가보다 10.1% 높아요 — 오타인지 확인하세요 · 추격 한도 10,300원보다 높은 가격이에요"},
		{"9000", ""},
		{"8990", "지금가보다 10.1% 낮아요 — 오타인지 확인하세요"},
		{"", ""},
	}
	for _, tc := range cases {
		in := ptKRInput(10000)
		in.Price = tc.price
		got := computePreTrade(in)
		if got.PriceWarn != tc.want {
			t.Errorf("가격 %q: warn=%q, want %q", tc.price, got.PriceWarn, tc.want)
		}
		if tc.price != "" && (!got.Price.Known || len(got.Errors) != 0) {
			t.Errorf("가격 %q: 경고가 계산을 막음 — price=%+v errors=%v", tc.price, got.Price, got.Errors)
		}
	}
}

func TestA241RecentSellLine(t *testing.T) {
	// 2026-12-14 15:30 UTC = 한국 날짜 12-15.
	sold := &PreTradeSell{At: time.Date(2026, 12, 14, 15, 30, 0, 0, time.UTC), Price: "10100"}
	in := ptKRInput(10360) // 살 가격 10,300 > 판 값 10,100
	in.LastSell = sold
	got := computePreTrade(in)
	if got.Resold == nil || !got.Resold.Warn || got.Resold.Date != "12-15" || got.Resold.Price != "10,100원" {
		t.Fatalf("비싸게 다시 삼: %+v", got.Resold)
	}
	in = ptKRInput(10040) // 살 가격 10,040 < 10,100
	in.LastSell = sold
	if got := computePreTrade(in); got.Resold == nil || got.Resold.Warn {
		t.Fatalf("싸게 다시 삼은 중립 줄이어야 함: %+v", got.Resold)
	}
	in.Price = "10100" // 같은 값은 「비싸게」 아님
	if got := computePreTrade(in); got.Resold == nil || got.Resold.Warn {
		t.Fatalf("같은 값: %+v", got.Resold)
	}
	in.Price = "10110"
	if got := computePreTrade(in); got.Resold == nil || !got.Resold.Warn {
		t.Fatalf("판 값 + 10원: %+v", got.Resold)
	}
	in = ptKRInput(10040)
	in.LastSellErr = "fabricated journal failure"
	got = computePreTrade(in)
	if got.Resold != nil || got.ResoldNote != "최근 매도 기록을 읽지 못함" || !strings.Contains(strings.Join(got.Tech, " "), "fabricated journal failure") {
		t.Fatalf("장부 읽기 실패: resold=%+v note=%q tech=%q", got.Resold, got.ResoldNote, got.Tech)
	}
	if got := computePreTrade(ptKRInput(10040)); got.Resold != nil || got.ResoldNote != "" {
		t.Fatalf("기록 없음은 줄 생략: %+v %q", got.Resold, got.ResoldNote)
	}
}

func TestA241TicketIsOneOrderSheet(t *testing.T) {
	in := ptKRInput(10360)
	in.Shares = "10"
	in.QuoteAt = time.Date(2026, 3, 18, 1, 0, 0, 0, time.UTC)
	got := computePreTrade(in)
	tk := got.Ticket
	if tk.State != ptStateChase || tk.Market != "KR" || tk.Symbol != ptKRSymbol {
		t.Fatalf("주문표 머리 = %+v", tk)
	}
	if tk.Price.Cmp(big.NewRat(10300, 1)) != 0 || tk.Stop.Cmp(big.NewRat(9991, 1)) != 0 {
		t.Fatalf("주문표 가격 %v · 손절 %v, want 10300 · 9991", tk.Price, tk.Stop)
	}
	if tk.Shares.Int64() != 10 || tk.Total.Cmp(big.NewRat(103000, 1)) != 0 || tk.TotalKRW.Int64() != 103000 || tk.CapOver {
		t.Fatalf("주문표 수량 · 총액 = %+v", tk)
	}
	if !tk.QuoteAt.Equal(in.QuoteAt) {
		t.Fatalf("주문표 시세 시각 = %v", tk.QuoteAt)
	}
	in.Shares = "300" // 3,090,000원
	if got := computePreTrade(in); !got.Ticket.CapOver {
		t.Fatal("주문표가 300만 원 초과를 싣지 않음")
	}
}

func TestA241UserTextCarriesNoDeveloperTerms(t *testing.T) {
	in := ptKRInput(10360)
	in.Shares = "10"
	in.Reading.TrailingFloor = false
	got := computePreTrade(in)
	text := strings.Join([]string{ptWhyText(got), got.Price.Note, got.Stop.Text, got.StopNote, got.Total.Note, got.Trailing.Text,
		got.Trailing.Note, got.Adoption, got.CapNote, got.Session.Text}, " ")
	for _, bad := range []string{"seam", "exit_trailing_floor", "config", "편입 대상", "엔진 비용 모형", "보통", "주의", "막지 않습니다"} {
		if strings.Contains(text, bad) {
			t.Errorf("사용자 문구에 %q: %s", bad, text)
		}
	}
}

func TestA241USSentencesUseTheirOwnParticles(t *testing.T) {
	in := ptUSInput(100.5, "1400")
	in.Now = time.Date(2026, 3, 18, 9, 0, 0, 0, ptNewYork)
	if why := ptWhyText(computePreTrade(in)); why != "지금은 미국 정규장 시작 전이에요." {
		t.Errorf("US 프리마켓 문장 = %q", why)
	}
	in.Now = time.Date(2026, 3, 18, 16, 30, 0, 0, ptNewYork)
	if why := ptWhyText(computePreTrade(in)); why != "지금은 미국 정규장이 끝난 뒤예요." {
		t.Errorf("US 애프터마켓 문장 = %q", why)
	}
	in.Now = time.Date(2026, 3, 18, 11, 0, 0, 0, ptNewYork) // 한도 99 + 2 × 2 = 103
	if why := ptWhyText(computePreTrade(in)); why != "$103.00를 넘기면 추격이에요. 지금가 $100.50는 그 아래입니다." {
		t.Errorf("US 추격 신호 없음 문장 = %q", why)
	}
}

func TestA241InputAboveTheChaseLimitIsFlagged(t *testing.T) {
	in := ptKRInput(10040) // 한도 10,300
	in.Price = "10310"
	if got := computePreTrade(in); got.PriceWarn != "추격 한도 10,300원보다 높은 가격이에요" || got.State != ptStateNone {
		t.Fatalf("한도 위 입력: warn=%q state=%q", got.PriceWarn, got.State)
	}
	in.Price = "10300"
	if got := computePreTrade(in); got.PriceWarn != "" {
		t.Fatalf("한도와 같은 입력에 경고: %q", got.PriceWarn)
	}
	in.Price = "11050" // +10.06% 와 한도 위 — 두 줄을 이어 붙임
	if got := computePreTrade(in); got.PriceWarn != "지금가보다 10.1% 높아요 — 오타인지 확인하세요 · 추격 한도 10,300원보다 높은 가격이에요" {
		t.Fatalf("두 경고: %q", got.PriceWarn)
	}
}

func TestA241UnusableSoldPriceIsAReadFailure(t *testing.T) {
	for _, price := range []string{"0", "abc", ""} {
		in := ptKRInput(10040)
		in.LastSell = &PreTradeSell{At: in.Now, Price: price}
		if got := computePreTrade(in); got.Resold != nil || got.ResoldNote != "최근 매도 기록을 읽지 못함" {
			t.Errorf("평균가 %q: resold=%+v note=%q", price, got.Resold, got.ResoldNote)
		}
	}
}

func TestA241UnknownTicketCarriesTheUnknownState(t *testing.T) {
	in := ptKRInput(10040)
	in.Reading.CalendarErr = "fabricated calendar"
	if got := computePreTrade(in); got.Ticket.State != ptStateUnknown {
		t.Fatalf("판정 못 함인데 주문표 상태 = %q — L3 는 State 를 보고 주문표를 막아야 함", got.Ticket.State)
	}
}

// ptKRInputATR201 은 ptKRInput 과 같되 ATR14 = 201원이라 원래 한도 10,302원 · 호가로 내린 한도 10,300원인 입력임.
func ptKRInputATR201(last float64) preTradeInput {
	in := ptKRInput(last)
	for i := range in.Reading.Daily[:len(in.Reading.Daily)-1] {
		in.Reading.Daily[i].High = 10101
	}
	return in
}

func TestA241ChaseIsJudgedAgainstTheFlooredLimit(t *testing.T) {
	// 지금가 10,300 = 내린 한도 · 원래 한도 10,302 미만(배수 1.99). 옛 판정은 「추격 신호 없음」 + 「조금 위」 였음 — 이제 추격 자리.
	got := computePreTrade(ptKRInputATR201(10300))
	if got.ChaseLimit.Text != "10,300원" || got.Usage.Text != "1.9배" {
		t.Fatalf("한도 %+v · 배수 %+v, want 10,300원 · 1.9배", got.ChaseLimit, got.Usage)
	}
	if got.State != ptStateChase || ptWhyText(got) != "지금가 10,300원이 추격 한도와 같아요. 오늘 이미 하루 평균 움직임의 1.9배를 올랐습니다." {
		t.Fatalf("내린 한도와 같은 지금가: state=%q why=%q", got.State, ptWhyText(got))
	}
	// 한 호가 아래는 추격 신호 없음 — 문장 경계와 판정 경계가 같음.
	got = computePreTrade(ptKRInputATR201(10290))
	if got.State != ptStateNone || ptWhyText(got) != "10,300원을 넘기면 추격이에요. 지금가 10,290원은 그 아래입니다." {
		t.Fatalf("한 호가 아래: state=%q why=%q", got.State, ptWhyText(got))
	}
}

func TestA241OffHoursKeepsTheChaseLineVisible(t *testing.T) {
	// 장 밖(08:30)인데 지금가도 한도 위 — 배지는 장 밖 시간, 추격 한도 초과 줄은 따로 계산돼 보임(D1-8 보완).
	in := ptKRInput(10360)
	in.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul)
	got := computePreTrade(in)
	if got.State != ptStateOffHours || got.Ticket.State != ptStateOffHours {
		t.Fatalf("state=%q ticket=%q, want offhours", got.State, got.Ticket.State)
	}
	var chase strings.Builder
	for _, seg := range got.ChaseLine {
		chase.WriteString(seg.Text)
	}
	if chase.String() != "지금가 10,360원이 추격 한도보다 60원 위예요. 오늘 이미 하루 평균 움직임의 2.3배를 올랐습니다." {
		t.Fatalf("장 밖의 추격 줄 = %q", chase.String())
	}
	if ptWhyText(got) != "지금은 정규장 시작 전이에요." {
		t.Fatalf("장 밖 문장 = %q", ptWhyText(got))
	}
	// 넣은 가격이 한도 위면 그 줄도 장 밖과 함께 보임.
	in.Price = "10310"
	if got := computePreTrade(in); got.State != ptStateOffHours || !strings.Contains(got.PriceWarn, "추격 한도 10,300원보다 높은 가격이에요") {
		t.Fatalf("장 밖 + 한도 위 입력: state=%q warn=%q", got.State, got.PriceWarn)
	}
	// US 애프터마켓도 장 밖 시간.
	us := ptUSInput(100.5, "1400")
	us.Now = time.Date(2026, 3, 18, 16, 30, 0, 0, ptNewYork)
	if got := computePreTrade(us); got.State != ptStateOffHours || got.StateLabel() != "장 밖 시간" {
		t.Fatalf("US 애프터마켓 state=%q", got.State)
	}
}

func TestA241OffHoursScreenShowsBothRisks(t *testing.T) {
	in := ptKRInput(10360)
	in.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul)
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	for _, want := range []string{
		`<span class="state offhours">장 밖 시간</span><p class="state-why">지금은 정규장 시작 전이에요.</p>`,
		`<p class="state-why">지금가 <b class="num">10,360원</b>이 추격 한도보다 <b class="num">60원</b> 위예요.`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("장 밖 화면에 %q 가 없음", want)
		}
	}
}
