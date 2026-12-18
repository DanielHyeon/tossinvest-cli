package console

// a241 L3 후속(사람 결정 D1-9) — 결과 모름은 하루 누적에 셈 · 같은 내용은 10분 동안 같은 멱등 키 · 안전 기준을 하나라도 모르면 거부 ·
// 기업가치 적정가는 기준이 아님. 주문 창구는 지어낸 fakeBuyDesk 뿐(실주문 · 실 API 0). 값은 전부 지어낸 것.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

func ledgerLine(day, result, key string, krw int64) string {
	raw, _ := json.Marshal(buyLedgerLine{Day: day, Result: result, Key: key, TotalKRW: krw})
	return string(raw)
}

func TestA241BuyUnknownResultCountsTowardTheDailyCap(t *testing.T) {
	// 결과 모름 49,899,601 + 이번 100,400 = 50,000,001 → 거부. 브로커 거절이면 같은 금액이어도 안 셈 → 나감.
	for _, tc := range []struct {
		result string
		want   int
	}{{buyResultBrokerError, http.StatusUnprocessableEntity}, {buyResultBrokerRefused, http.StatusOK}} {
		g := newBuyRig(t, ptKRInput(10040), buyOn())
		form := g.mustTicket(t, ptKRSymbol, "", "10")
		g.desk.ledger = []string{ledgerLine("2026-03-18", buyResultSubmitting, "a241c-U", 49_899_601), ledgerLine("2026-03-18", tc.result, "a241c-U", 49_899_601)}
		status, res := g.confirm(t, form)
		if status != tc.want {
			t.Fatalf("%s: %d %s", tc.result, status, res)
		}
		if tc.want != http.StatusOK && (!strings.Contains(res, buyDailyCapText) || g.desk.calls() != 0) {
			t.Fatalf("%s: 하루 상한 거부가 아님 %s", tc.result, res)
		}
	}
}

func TestA241BuyBrokerRefusalIsNotCounted(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.submitErr, g.desk.rejected = errors.New("fabricated 400"), true
	status, res := g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
	if status != http.StatusUnprocessableEntity || !strings.Contains(res, "브로커가 주문을 거절했어요") || strings.Contains(res, "fabricated") {
		t.Fatalf("브로커 거절 = %d %s", status, res)
	}
	lines := g.ledger(t)
	if lines[len(lines)-1].Result != buyResultBrokerRefused {
		t.Fatalf("마지막 줄 = %+v", lines[len(lines)-1])
	}
	if spent, err := buySpentOn(mustLedger(g), "2026-03-18"); err != nil || spent != 0 {
		t.Fatalf("거절 누적 = %d %v", spent, err)
	}
	// 결과 모름은 셈 + 화면이 그렇게 말함.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.submitErr = errors.New("fabricated timeout")
	_, res = g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
	if !strings.Contains(res, "오늘 콘솔 주문 금액에 들어가요") {
		t.Fatalf("결과 모름 화면 = %s", res)
	}
	if spent, err := buySpentOn(mustLedger(g), "2026-03-18"); err != nil || spent != 100_400 {
		t.Fatalf("결과 모름 누적 = %d %v, want 100,400", spent, err)
	}
}

func TestA241BuySameContentGetsTheSameKeyForTenMinutes(t *testing.T) {
	// 뒤로 가기 · 탭 둘: 같은 내용으로 확인을 두 번 받으면 같은 키, 두 확정 모두 같은 키를 브로커에 보냄.
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	first := g.mustTicket(t, ptKRSymbol, "", "10")
	*g.now = g.now.Add(time.Minute)
	second := g.mustTicket(t, ptKRSymbol, "", "10")
	if first.Get("ticket") == second.Get("ticket") {
		t.Fatal("표지 id 는 따로여야 함")
	}
	if s1, _ := g.confirm(t, first); s1 != http.StatusOK {
		t.Fatal("첫 확정")
	}
	if s2, _ := g.confirm(t, second); s2 != http.StatusOK {
		t.Fatal("둘째 확정")
	}
	if len(g.desk.submitted) != 2 || g.desk.submitted[0].Key != g.desk.submitted[1].Key || !journal.ValidClientOrderID(g.desk.submitted[0].Key) {
		t.Fatalf("두 확정의 키 = %+v", g.desk.submitted)
	}
	// 같은 키의 접수는 하루 누적에 한 번만.
	if spent, err := buySpentOn(mustLedger(g), "2026-03-18"); err != nil || spent != 100_400 {
		t.Fatalf("같은 키 두 접수의 누적 = %d %v, want 100,400", spent, err)
	}

	// 창 경계: ptKRInput 의 10:00:00 KST(01:00 UTC)는 창 시작 — 9분 59초는 같은 키, 10분 0초는 새 키.
	start := time.Date(2026, 3, 18, 10, 0, 0, 0, ptSeoul)
	k0 := buyIdempotencyKey("KR", ptKRSymbol, "10040", 10, start)
	if k := buyIdempotencyKey("KR", ptKRSymbol, "10040", 10, start.Add(10*time.Minute-time.Second)); k != k0 {
		t.Fatal("9분 59초에 키가 바뀜")
	}
	if k := buyIdempotencyKey("KR", ptKRSymbol, "10040", 10, start.Add(10*time.Minute)); k == k0 {
		t.Fatal("10분 0초에 같은 키")
	}
	if k := buyIdempotencyKey("KR", ptKRSymbol, "10040", 10, start.Add(-time.Second)); k == k0 {
		t.Fatal("창 시작 1초 전에 같은 키")
	}
	// 값 하나라도 다르면 새 키. 형식은 브로커 규칙 안.
	for name, k := range map[string]string{
		"시장": buyIdempotencyKey("US", ptKRSymbol, "10040", 10, start),
		"종목": buyIdempotencyKey("KR", "777777", "10040", 10, start),
		"가격": buyIdempotencyKey("KR", ptKRSymbol, "10030", 10, start),
		"수량": buyIdempotencyKey("KR", ptKRSymbol, "10040", 11, start),
	} {
		if k == k0 {
			t.Errorf("%s 이 달라도 같은 키", name)
		}
		if !journal.ValidClientOrderID(k) || !strings.HasPrefix(k, buyKeyPrefix) {
			t.Errorf("%s 키 형식 %q", name, k)
		}
	}
	// 화면을 거친 확인도 창이 바뀌면 새 키.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	a := g.mustTicket(t, ptKRSymbol, "", "10")
	*g.now = g.now.Add(10 * time.Minute)
	b := g.mustTicket(t, ptKRSymbol, "", "10")
	g.confirm(t, a)
	g.confirm(t, b)
	// a 는 10분 지나 만료 → 거부, b 만 나감.
	if len(g.desk.submitted) != 1 || g.desk.submitted[0].Key == k0 {
		t.Fatalf("창이 바뀐 확정 = %+v", g.desk.submitted)
	}
}

func TestA241BuyRefusesWhenASafetyCriterionIsUnknown(t *testing.T) {
	kr := func(last float64) preTradeInput { return ptKRInput(last) }
	cases := []struct {
		name  string
		in    preTradeInput
		sym   string
		price string
		opts  func(*Options)
		want  string
	}{
		// 달력을 못 읽었는데 지금가가 한도 위(추격 자리) — 예전에는 확정이 나가던 길.
		{"장 시간", func() preTradeInput { in := kr(10360); in.Reading.CalendarErr = "fabricated"; return in }(), ptKRSymbol, "", nil, "장 시간(거래일 달력)"},
		{"지금가", func() preTradeInput {
			in := kr(10040)
			in.Reading.Last, in.Reading.LastErr = 0, "fabricated"
			return in
		}(), ptKRSymbol, "10000", nil, "지금가"},
		// 장 밖 + 오늘 봉 없음(추격 판정 못 함) — 예전에는 장 밖 배지라 확정이 나가던 길.
		{"추격 한도", func() preTradeInput {
			in := kr(10100)
			in.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul)
			in.Reading.Daily = in.Reading.Daily[:len(in.Reading.Daily)-1]
			return in
		}(), ptKRSymbol, "10000", nil, "추격 한도(오늘 저점 · 하루 평균 움직임)"},
		{"추적 하한 설정", func() preTradeInput { in := kr(10040); in.Reading.TrailingFloorErr = "fabricated"; return in }(), ptKRSymbol, "", nil, "엔진 손절선"},
		{"편입 손절 설정", kr(10040), ptKRSymbol, "", func(o *Options) {
			o.Settings = &fakeSettings{block: config.Adoption{Enabled: true, DefaultStopPct: 0.03}, loadErr: errors.New("fabricated")}
		}, "엔진 손절선"},
		{"원/달러 환율", ptUSInput(100.5, ""), ptUSSymbol, "100", nil, "원/달러 환율"},
		// 하루 평균 움직임이 0 — 한도는 오늘 저점으로 계산되지만 추격 배수는 모름.
		{"추격 배수", func() preTradeInput {
			in := kr(10040)
			for i := range in.Reading.Daily[:len(in.Reading.Daily)-1] {
				in.Reading.Daily[i].High, in.Reading.Daily[i].Low, in.Reading.Daily[i].Close = 10000, 10000, 10000
			}
			return in
		}(), ptKRSymbol, "10000", nil, "추격 한도(오늘 저점 · 하루 평균 움직임)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := &stubPreTrade{reading: tc.in.Reading}
			now := tc.in.Now
			desk := buyOn()
			h := ptHarness(t, stub, &now, func(o *Options) {
				o.BuyLimit = desk
				o.InstrumentNames = &a061InstrumentNames{rows: append(append([]InstrumentName(nil), ptNames...),
					InstrumentName{Market: "us", Symbol: ptUSSymbol, Name: "예시테크"})}
				if tc.opts != nil {
					tc.opts(o)
				}
			})
			resp := h.post(t, "/buy-check/preview", url.Values{"csrf": {h.csrf}, "symbol": {tc.sym}, "price": {tc.price}, "by": {"shares"}, "qty": {"1"}})
			page := body(t, resp)
			if !strings.Contains(page, "주문 안전 기준을 확인하지 못했어요") || !strings.Contains(page, tc.want) || !strings.Contains(page, "잠시 뒤 다시 조회해 주세요") ||
				strings.Contains(page, `action="/buy-check/confirm"`) || len(h.buyTickets.m) != 0 || desk.calls() != 0 {
				t.Fatalf("확인 화면이 %q 를 이유로 막지 않음:\n%s", tc.want, page)
			}
		})
	}
	// 확정 때: 표지를 받은 뒤 달력을 못 읽게 되면(추격 자리 그대로) 거부.
	g := newBuyRig(t, ptKRInput(10360), buyOn())
	form := g.mustTicket(t, ptKRSymbol, "", "10")
	g.stub.mu.Lock()
	g.stub.reading.CalendarErr = "fabricated"
	g.stub.mu.Unlock()
	*g.now = g.now.Add(preTradeTTL)
	status, res := g.confirm(t, form)
	if status != http.StatusUnprocessableEntity || !strings.Contains(res, "장 시간(거래일 달력)") || g.desk.calls() != 0 {
		t.Fatalf("확정 때 달력 못 읽음 = %d %s", status, res)
	}
}

func TestA241BuyUnknownStateAlwaysHasASafetyGap(t *testing.T) {
	// 「판정 못 함」 이면 안전 기준 중 하나는 늘 모름 — 판정 못 함만 보던 옛 거부를 기준 목록이 빠짐없이 덮음.
	for name, edit := range map[string]func(*preTradeInput){
		"오늘 봉 없음": func(in *preTradeInput) { in.Reading.Daily = in.Reading.Daily[:len(in.Reading.Daily)-1] },
		"달력 실패":   func(in *preTradeInput) { in.Reading.CalendarErr = "x" },
		"읽기 실패":   func(in *preTradeInput) { in.Reading = PreTradeReading{}; in.ReadErr = "x" },
		"일봉 14개":  func(in *preTradeInput) { in.Reading.Daily = in.Reading.Daily[1:] },
		"지금가 없음":  func(in *preTradeInput) { in.Reading.Last, in.Reading.LastErr = 0, "x" },
	} {
		in := ptKRInput(10040)
		in.Price, in.Shares = "10000", "1"
		edit(&in)
		got := computePreTrade(in)
		if got.State != ptStateUnknown || len(buySafetyGaps(got)) == 0 {
			t.Errorf("%s: state=%q gaps=%v", name, got.State, buySafetyGaps(got))
		}
	}
	// 모두 확인되면 빈 목록.
	in := ptKRInput(10040)
	in.Shares = "10"
	if gaps := buySafetyGaps(computePreTrade(in)); len(gaps) != 0 {
		t.Fatalf("다 아는데 gaps=%v", gaps)
	}
}

// --- 기업가치 적정가(L2)는 안전 기준이 아님 ---------------------------------------------------

const fairValueFold = `<details><summary>기업가치 적정가</summary><p>아직 연결하지 않았어요. 재무 자료를 붙이면 여기에 보여 드려요.</p></details>`

func TestA241FairValueFoldAlwaysRenders(t *testing.T) {
	// 적정가 칸은 계산 불가 상태 문구로 늘 보임 — 다른 칸이 계산 불가여도, 매수가 켜져 있어도. 다크는 같은 HTML 에
	// prefers-color-scheme 스타일만 다름(대비는 a241_pretrade_style_test.go 가 두 테마를 잼).
	unknown := ptKRInput(10040)
	unknown.Reading.CalendarErr = "fabricated"
	us := ptUSInput(100.5, "")
	for name, tc := range map[string]struct {
		in   preTradeInput
		path string
		desk *fakeBuyDesk
	}{
		"추격 자리":      {ptKRInput(10360), "/buy-check?symbol=" + ptKRSymbol + "&qty=10", nil},
		"판정 못 함":     {unknown, "/buy-check?symbol=" + ptKRSymbol, nil},
		"US 환율 없음":   {us, "/buy-check?symbol=" + ptUSSymbol + "&qty=1", nil},
		"매수 켜짐":      {ptKRInput(10040), "/buy-check?symbol=" + ptKRSymbol + "&qty=10", buyOn()},
		"종목 없는 첫 화면": {ptKRInput(10040), "/buy-check", nil},
	} {
		g := newBuyRig(t, tc.in, tc.desk)
		if tc.desk == nil {
			g.h.opts.BuyLimit = nil
		}
		if page := body(t, g.h.get(t, tc.path)); strings.Count(page, fairValueFold) != 1 {
			t.Errorf("%s: 적정가 칸이 깨짐", name)
		}
	}
}

func TestA241FairValueUnavailableDoesNotBlockTheOrder(t *testing.T) {
	// 적정가는 늘 계산 불가(L2 미연결)인 채로, 다른 안전 기준이 모두 확인되면 표지가 나오고 확정이 브로커를 한 번 부름.
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	if page := body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol+"&qty=10")); !strings.Contains(page, fairValueFold) {
		t.Fatal("적정가가 계산 불가 상태가 아님 — 이 시험의 전제")
	}
	page, form := g.preview(t, ptKRSymbol, "", "10")
	if form == nil || strings.Contains(page, "적정가") {
		t.Fatalf("확인 화면이 적정가를 이유로 막거나 언급함:\n%s", page)
	}
	if status, res := g.confirm(t, form); status != http.StatusOK || g.desk.calls() != 1 {
		t.Fatalf("확정 = %d calls=%d %s", status, g.desk.calls(), res)
	}
}

func TestA241BuySpentCountsAnOrphanEvenWhenTheKeyIsReused(t *testing.T) {
	d := "2026-03-18"
	// 앞 시도가 결과 없이 끝난 뒤(재시작 등) 같은 키의 다음 시도가 브로커 전에 막힘 — 앞 시도는 여전히 셈.
	for name, tc := range map[string]struct {
		lines []string
		want  int64
	}{
		"고아 뒤 not_sent":        {[]string{ledgerLine(d, buyResultSubmitting, "K", 100), ledgerLine(d, buyResultSubmitting, "K", 100), ledgerLine(d, buyResultNotSent, "K", 100)}, 100},
		"고아 뒤 broker_rejected": {[]string{ledgerLine(d, buyResultSubmitting, "K", 100), ledgerLine(d, buyResultSubmitting, "K", 100), ledgerLine(d, buyResultBrokerRefused, "K", 100)}, 100},
		"고아 뒤 접수(같은 주문)":       {[]string{ledgerLine(d, buyResultSubmitting, "K", 100), ledgerLine(d, buyResultSubmitting, "K", 100), ledgerLine(d, buyResultAccepted, "K", 100)}, 100},
		"같은 키는 큰 금액 하나":        {[]string{ledgerLine(d, buyResultBrokerError, "K", 100), ledgerLine(d, buyResultAccepted, "K", 120)}, 120},
		"다른 키는 따로":             {[]string{ledgerLine(d, buyResultAccepted, "K", 100), ledgerLine(d, buyResultAccepted, "L", 100)}, 200},
	} {
		if got, err := buySpentOn(tc.lines, d); err != nil || got != tc.want {
			t.Errorf("%s: %d %v, want %d", name, got, err, tc.want)
		}
	}
}

func TestA241BuyKeyMustStillBeInItsWindowAtSubmit(t *testing.T) {
	// 표지는 5분 살지만 키는 받은 시각의 10분 칸 것 — 칸이 바뀌었거나 끝 10초 안이면 내지 않음(같은 키가 브로커 멱등 10분을 넘지 않게).
	for _, tc := range []struct {
		name      string
		previewAt time.Time
		submitAt  time.Time
		ok        bool
	}{
		{"칸 안", time.Date(2026, 3, 18, 10, 9, 0, 0, ptSeoul), time.Date(2026, 3, 18, 10, 9, 49, 0, ptSeoul), true},
		{"끝 10초 안", time.Date(2026, 3, 18, 10, 9, 0, 0, ptSeoul), time.Date(2026, 3, 18, 10, 9, 51, 0, ptSeoul), false},
		{"칸 바뀜", time.Date(2026, 3, 18, 10, 9, 55, 0, ptSeoul), time.Date(2026, 3, 18, 10, 10, 1, 0, ptSeoul), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newBuyRig(t, ptKRInput(10040), buyOn())
			*g.now = tc.previewAt
			form := g.mustTicket(t, ptKRSymbol, "", "10")
			*g.now = tc.submitAt
			status, res := g.confirm(t, form)
			if tc.ok != (status == http.StatusOK) || (tc.ok != (g.desk.calls() == 1)) {
				t.Fatalf("%d calls=%d %s", status, g.desk.calls(), res)
			}
			if !tc.ok && !strings.Contains(res, "확인한 지 오래돼 주문하지 않았어요") {
				t.Fatalf("거부 문장 = %s", res)
			}
		})
	}
}
