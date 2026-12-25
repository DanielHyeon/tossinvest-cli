package main

// supply_official.go 는 run 의 공급자(Supplier)를 공식 API 로 채움(design D3 · D8 · D12).
//   - 거래일 목록: 지수 일봉(KR KOSPI · US ONEQ)에 봉이 있는 D 이전 날짜 + 달력이 확인한 D. 지수 일봉 · D 달력을 못 받으면 아무 단계도 쓰지 않음.
//   - 체결 단계: 그날 달력(정규장 창) + 지수 1분봉 + 직전 원장의 보유 · 대기 주문 종목 1분봉 · 일봉.
//   - 신호 단계: 후보군(그 주 첫 신호 단계의 기록을 다시 쓰거나 새로 짬) + 후보 · 보유 · 대기 종목 일봉, 후보 market_cap 재계산, 공시 조립.
// 받지 못한 것은 0 이나 직전 값으로 채우지 않음: 종목 1분봉 키 없음(판정 불가) · 일봉 키 없음(판정 불가, 보유 종목이면 computeStage 하드 오류) ·
// 달력 nil(판정 불가). 인증 실패 걸쇠가 걸리면 그 단계를 쓰지 않음(한 번만 쓰는 날짜 디렉터리에 「확인 불가」가 굳지 않게).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	// supplyDailyWant · supplyDailyPages 는 일봉 한 종목 요청임(design D3 「최초 250봉 백필 2페이지」).
	// 단계마다 250봉을 다시 받음 — inputs.json 하나만으로 그 단계를 다시 계산할 수 있어야 하므로(verify) 앞 단계 봉을 이어 붙이지 않음.
	supplyDailyWant  = 250
	supplyDailyPages = 2
	// supplyKRDailyWant · supplyKRDailyPages 는 KR 신호 단계의 종목 일봉 요청임(design D12 추가 5 W3b — 레인 B 차트가 2년 남짓을 봄, 쪽 200봉 × 3).
	// US 종목 · 지수 일봉과 체결 단계는 250봉 · 2쪽 그대로.
	supplyKRDailyWant  = 520
	supplyKRDailyPages = 3
	// supplyMinutePages 는 1분봉 한 종목의 쪽 상한임(design D3 「× 2」 — 정규장 마지막 이름표 다음 분부터 거꾸로 2쪽이면 개장 분에 닿음).
	supplyMinutePages = 2
	// supplyKRSignalsNotBefore 는 KR 신호 단계의 시각 하한(D 현지 자정부터)임: 신호는 「닫힌 일봉으로」 계산하고(design D4 신호 단계),
	// KR 일봉 종가는 20:00 봉(NXT 애프터 마지막 분) 종가임(design D3 「KR 종목 일봉의 시가·종가 출처」 측정 36/36). 그 전에 쓰면 덜 닫힌 일봉이 굳음.
	supplyKRSignalsNotBefore = 20 * time.Hour
)

// supplyIndex 는 시장별 지수임 — symbol 은 국면 일봉 · 거래일 목록 · 창 확인용(KR KOSPI 지수 봉, US ONEQ 종목 봉 — design D3 · D7),
// gap 은 진입일 갭 조건의 1분봉용임(KR 은 같은 KOSPI, US 는 QQQ — D10 180). ONEQ 는 개장 뒤 빈 분이 많아 갭이 자주 판정 불가라 갈랐고,
// QQQ 를 못 받은 날 ONEQ 로 대신하지 않음(날마다 프록시가 달라지지 않게). index 는 두 종목 모두에 걸리는 봉 종류임(true = 지수 봉).
var supplyIndex = map[Market]struct {
	index  bool
	symbol string
	gap    string
}{MarketKR: {true, "KOSPI", "KOSPI"}, MarketUS: {false, "ONEQ", "QQQ"}}

// disclosureAssembler 는 신호 단계 입력의 공시 필드(후보의 점수 · 업종 · 상승여력 · 필터 · 논리 손절 · 실적 구간과 공시 기록)를 채우는 자리임.
// W2(레인 A) · W3(레인 B)이 구현을 끼움. in 에는 후보 종목 · market_cap · 일봉이 이미 들어 있음.
// 다시 돌리면 받을 수 있는 실패(5xx · 전송 · 시간 초과)와 인증 걸쇠(401 · 403)는 필드를 nil 로 두지 말고 오류로 돌려줌 — nil 은 한 번만 쓰는 단계에
// input_missing 으로 굳음(design D12 「일시 실패는 그 단계를 쓰지 않음」). 단 공시 한도(discLimit — 상한 · 429 · OpenDART 020)는 오류가 아니라
// 단계를 쓰고 다 못 받은 종목을 refresh_deferred 로 표시함(사람 결정 D10 72 — 보유 종목 먼저). 메우기 단계(ds.backfill)는 캐시만 읽음.
// Lanes 는 레인 A · B 공시 조립을 끼웠는지임 — run 은 그 시장에 필요한 레인(KR: A · B, US: A)이 다 끼워지기 전에는 거부함(design D12).
// ds 는 run 이 연 공시 세션(클라이언트 + 문서 캐시)임 — 공급자를 직접 부르는 시험에서는 nil. 조립기는 받은 문서의 출처 기록을 in.Sources 에 더함.
type disclosureAssembler interface {
	Assemble(ctx context.Context, ds *discSession, in *StageInput) error
	Lanes() (laneA, laneB bool)
}

// disclosureMissing 은 W1 기본 구현임: 아무것도 채우지 않음 — 공시 포인터 필드가 nil 이라 가격 통과 후보는 input_missing 보류
// (가격 탈락 후보는 그 가격 사유 — laneACheck 순서, 사람 결정 2026-12-07), 매수 0(design D12).
// 두 레인 다 미배선이라 run 은 이 구현으로 돌지 않음(시험만 공급자를 직접 부름).
type disclosureMissing struct{}

func (disclosureMissing) Assemble(context.Context, *discSession, *StageInput) error { return nil }
func (disclosureMissing) Lanes() (bool, bool)                                       { return false, false }

// officialSupplier 는 run 한 번(시장 하나)의 공급자임. 지수 일봉과 D 달력은 시작할 때 한 번 받고 단계마다 날짜로 자름.
type officialSupplier struct {
	ctx      context.Context
	a        *officialAdapter
	rec      *sourceRecorder
	m        Market
	root     string
	day      string // 실행 날짜 D — 시각 하한은 이 날 단계에만 걸림(지난 날 메우기는 이미 닫힌 날)
	disc     disclosureAssembler
	ds       *discSession                  // 공시 세션(run 이 엶, 시험은 nil)
	days     []string                      // 거래일 목록(오름차순, D 포함) — Run 에 그대로 넘김
	index    []DailyBar                    // 지수 일봉(D 이하)
	sessions map[string]officialSessionDay // 받은 정규장 창(ok 인 날만)
	cals     map[string]*SessionDay        // 날짜별 달력 입력(nil = 판정 불가)
	shared   []SourceRecord                // 시작할 때 받은 응답 기록(지수 일봉 · D 달력) — 모든 단계에 실음
	deferred []string                      // 공시 한도로 「갱신 못 함」(D10 72) · 메우기 「원문 없음」(D12 추가 4)이 된 종목 — 단계 · 사유마다 한 줄, run 이 stdout 에 냄
	win      windowCheck                   // 창 확인 상태(r1j — window_check.go)
}

// newOfficialSupplier 는 지수 일봉 · D 달력 · 직전 영업일 사슬로 거래일 목록을 만듦. 하나라도 못 받으면 오류 — 그 시장 그날은 판정 불가이고 아무것도 쓰지 않음
// (기본 창 StandardSession 으로 대신하지 않음). prev 는 그 시장의 검증 결과(verifyState — 쓴 단계 · 마지막 단계의 거래일 목록, 단계가 없으면 빈 값).
// 거래일 목록 = 사슬의 날 ∪ 마지막 단계에 저장된 목록 ∪ 지수 봉 날짜(D 미만) ∪ {D}(r1i ⑤ — 지수 봉에 구멍이 난 거래일도 목록에 남아
// 국면 가드가 그 구멍을 셈, 사슬의 날은 지수 봉이 없어도 Run 이 메움).
func newOfficialSupplier(ctx context.Context, a *officialAdapter, rec *sourceRecorder, m Market, root, day string, prev verifiedMarket) (*officialSupplier, error) {
	s := &officialSupplier{ctx: ctx, a: a, rec: rec, m: m, root: root, day: day, disc: disclosureMissing{},
		sessions: map[string]officialSessionDay{}, cals: map[string]*SessionDay{}}
	ix := supplyIndex[m]
	res, err := a.Daily(ctx, officialDailyRequest{Index: ix.index, Market: string(m), Symbol: ix.symbol, AsOf: day, Want: supplyDailyWant, MaxPages: supplyDailyPages})
	if err != nil {
		return nil, err
	}
	if res.Status != officialStatusOK {
		return nil, fmt.Errorf("a233: %s %s index daily %s %s (%s) — trading-day list undecidable, nothing written", m, day, ix.symbol, res.Status, res.Reason)
	}
	cal, err := a.Calendar(ctx, string(m), day)
	if err != nil {
		return nil, err
	}
	if a.AuthStopped() {
		return nil, errors.New("a233: official API auth failed — run stopped, nothing written")
	}
	switch cal.Status {
	case officialStatusOK:
	case officialStatusClosed:
		return nil, fmt.Errorf("a233: %s %s is not a trading day (calendar today is another date)", m, day)
	default:
		return nil, fmt.Errorf("a233: %s %s calendar %s (%s) — day undecidable, nothing written", m, day, cal.Status, cal.Reason)
	}
	sd := officialToSession(m, cal.Day)
	if sd == nil {
		return nil, fmt.Errorf("a233: %s %s calendar window is not on minute boundaries — day undecidable, nothing written", m, day)
	}
	s.sessions[day], s.cals[day] = cal.Day, sd
	s.index = officialDailyBars(res.Bars)
	chain, err := s.chainDays(prev)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{day: true}
	s.days = []string{day}
	// add 는 D 미만의 날을 한 번씩 더함 — day 자신은 seen 에 먼저 넣어 둠.
	add := func(d string) {
		if d < day && !seen[d] {
			seen[d] = true
			s.days = append(s.days, d)
		}
	}
	for _, d := range chain {
		add(d)
	}
	for _, d := range prev.days {
		add(d) // 마지막 단계의 목록(검증한 저장본) — 지난 실행이 사슬로 넣은 날(지수 봉 없는 날 포함)이 다음 실행에서 빠지지 않게
	}
	for _, b := range s.index {
		d, err := dailyDate(markets[m], b.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("a233: %s index daily: %w", m, err)
		}
		// d < day 는 방어용, 도달 경로 없음 — official.go Daily 가 AsOf(=day) 뒤 봉을 이미 버림(kept: localDate(b) <= req.AsOf).
		add(d)
	}
	sort.Strings(s.days)
	s.win = startWindowCheck(prev, s.sessions[day].PreviousBusinessDay)
	s.shared = rec.take()
	return s, nil
}

// tradingDaysUndecidable 은 직전 영업일 사슬로 거래일을 못 정했을 때의 사유 글자임(오류 문구에 글자 그대로 들어감).
const tradingDaysUndecidable = "trading_days_undecidable"

// chainDays 는 D 달력의 직전 영업일(P1)부터 공식 달력의 previousBusinessDay 를 거꾸로 따라가 마지막으로 쓴 날 L 까지의 날을 돌려줌(P1, P2, …, L).
// 단계가 없거나 L ≥ D 면 P1 만(추가 호출 0). 사슬은 L 에 정확히 닿아야 하고(P_k < L 은 L 을 건너뛴 것), 걸음은 maxFillDays+1 이 상한
// (넘으면 Run 의 「missing trading days … (max 10)」 와 같은 뜻 — 빠진 거래일이 상한을 넘음). 직전 영업일이 비었거나 날짜가 아니거나
// 그날보다 앞서지 않으면 · 사슬 위 지난 날 달력이 OK 가 아니면 오류(trading_days_undecidable — 그 시장 그날 실행 오류, 아무것도 안 씀).
// 인증 걸쇠는 기존 문구 그대로, 호출 상한 · 일시 실패는 사유에 실음(run 의 failed 가 상한 안내를 덧붙임 — 판정은 하나).
func (s *officialSupplier) chainDays(prev verifiedMarket) ([]string, error) {
	last := ""
	if n := len(prev.refs); n > 0 {
		last = prev.refs[n-1].day
	}
	undecidable := func(why string, args ...any) error {
		return fmt.Errorf("a233: %s %s %s: %s — 그 시장 그날 실행 오류, 아무것도 안 씀", s.m, s.day, tradingDaysUndecidable, fmt.Sprintf(why, args...))
	}
	var out []string
	for cur := s.day; ; {
		p := s.sessions[cur].PreviousBusinessDay
		if !officialValidDate(p) || p >= cur {
			return nil, undecidable("%s 달력의 직전 영업일 %q 이 날짜가 아니거나 그날보다 앞서지 않음", cur, p)
		}
		if last == "" || last >= s.day {
			return []string{p}, nil
		}
		if p < last {
			return nil, undecidable("직전 영업일 사슬이 마지막으로 쓴 날 %s 를 건너뜀(%s 의 직전 영업일 %s)", last, cur, p)
		}
		out = append(out, p)
		if p == last {
			return out, nil
		}
		// 걸음 상한: 사슬이 L 아닌 날을 maxFillDays+1 개 모으면 빠진 거래일이 상한을 넘은 것 — 더 부르지 않음.
		if len(out) > maxFillDays {
			return nil, undecidable("직전 영업일 사슬이 %d 걸음 안에 마지막으로 쓴 날 %s 에 닿지 않음 — 빠진 거래일이 %d 일을 넘음(max %d)", maxFillDays+1, last, maxFillDays, maxFillDays)
		}
		res, err := s.a.Calendar(s.ctx, string(s.m), p)
		if err != nil {
			return nil, err
		}
		if s.a.AuthStopped() {
			return nil, errors.New("a233: official API auth failed — run stopped, nothing written")
		}
		if res.Status != officialStatusOK {
			return nil, undecidable("사슬 위 지난 날 %s 달력 %s (%s)", p, res.Status, res.Reason)
		}
		sd := officialToSession(s.m, res.Day)
		if sd == nil {
			return nil, undecidable("사슬 위 지난 날 %s 달력 창이 분 경계가 아님", p)
		}
		s.sessions[p], s.cals[p] = res.Day, sd // 그날 단계를 메울 때 다시 부르지 않음(calendar 가 이 값을 씀)
		cur = p
	}
}

// officialToSession 은 달력 정규장 창을 계산 계층의 달력 입력(현지 HH:MM)으로 바꿈.
// 시작 · 끝이 분 경계가 아니면 HH:MM 으로 옮기는 순간 창이 바뀌므로 nil(판정 불가) — 방어용, 공식 달력은 분 단위 시각을 줌(측정 표본).
func officialToSession(m Market, d officialSessionDay) *SessionDay {
	loc := markets[m].loc
	st, en := d.RegularStart.In(loc), d.RegularEnd.In(loc)
	if st.Second() != 0 || st.Nanosecond() != 0 || en.Second() != 0 || en.Nanosecond() != 0 {
		return nil
	}
	return &SessionDay{Market: m, Day: d.Date, Open: st.Format("15:04"), Close: en.Format("15:04")}
}

// lastLabel 은 그날 정규장 마지막 이름표임(KR 은 달력 끝 + 종가 동시호가 1분 — design D4, US 는 끝 그대로).
func (s *officialSupplier) lastLabel(day string) time.Time {
	return s.sessions[day].RegularEnd.Add(time.Duration(markets[s.m].auctionLabelMin) * time.Minute)
}

// calendar 는 day 의 달력 입력을 돌려줌(한 번만 받음). 휴장이면 Holiday, 못 받거나 창이 깨졌으면 nil(판정 불가) — 기본 창으로 대신하지 않음.
func (s *officialSupplier) calendar(day string) (*SessionDay, error) {
	if c, ok := s.cals[day]; ok {
		return c, nil
	}
	res, err := s.a.Calendar(s.ctx, string(s.m), day)
	if err != nil {
		return nil, err
	}
	var c *SessionDay
	switch res.Status {
	case officialStatusOK:
		if c = officialToSession(s.m, res.Day); c != nil {
			s.sessions[day] = res.Day
		}
	case officialStatusClosed:
		// 지수 일봉에는 봉이 있는데 달력은 휴장이라 함 — 고르지 않고 달력 답을 그대로 적음(가격 판정은 휴장 사유로 판정 불가).
		c = &SessionDay{Market: s.m, Day: day, Holiday: true}
	}
	s.cals[day] = c
	return c, nil
}

// futureDays 는 day 뒤 거래일을 공식 달력의 다음 영업일(nextBusinessDay) 사슬로 최대 usFutureDays 개 돌려줌(design D12 추가 — 평일 가정 없음).
// 달력 호출은 day 뒤 최대 +6(day 의 달력은 이미 받음). 응답이 OK 가 아니거나(날짜 불일치는 어댑터가 closed 로 돌려줌 — official.go Calendar, 판정 한 곳) · 다음 영업일이 비었거나 앞으로 가지 않으면
// 거기서 멈춤(그 뒤는 「미확인」 — 오류 아님, 실적 구간이 nil 로 남음). 오류는 ctx 취소와 공식 API 일시 실패 · 인증 걸쇠(supply 가 어차피 그 단계를
// 버리므로 여기서 멈춰 공시 호출을 아낌 — 레인 A 조립은 이것을 EDGAR 호출보다 먼저 부름).
func (s *officialSupplier) futureDays(day string) ([]string, error) {
	var out []string
	for cur := day; len(out) < usFutureDays; {
		if _, err := s.calendar(cur); err != nil {
			return nil, err
		}
		if s.a.AuthStopped() || s.a.Transient() != "" {
			return nil, fmt.Errorf("a233: %s %s future trading days: official API failed (%s) — stage not written", s.m, day, s.a.Transient())
		}
		sd, ok := s.sessions[cur]
		if !ok || !officialValidDate(sd.NextBusinessDay) || sd.NextBusinessDay <= cur {
			break
		}
		cur = sd.NextBusinessDay
		out = append(out, cur)
	}
	return out, nil
}

// heldSymbols 는 직전 원장에서 시장 m 에 보유하거나 대기 주문을 둔 종목(세 계좌 합, 정렬 · 중복 없음)임.
func heldSymbols(prev Ledger, m Market) []string {
	var out []string
	for _, a := range prev.Accounts {
		out = append(out, a.symbols(m)...)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// daysUpTo 는 거래일 목록에서 day 이하만 돌려줌(지난 날을 메울 때 그날 뒤 거래일을 입력에 넣지 않음).
func (s *officialSupplier) daysUpTo(day string) []string {
	var out []string
	for _, d := range s.days {
		if d <= day {
			out = append(out, d)
		}
	}
	return out
}

// indexUpTo 는 지수 일봉 중 그 시장 현지 날짜가 day 이하인 봉임(지난 날을 메울 때 미래 봉을 넣지 않음).
func (s *officialSupplier) indexUpTo(day string) ([]DailyBar, error) {
	var out []DailyBar
	for _, b := range s.index {
		d, err := dailyDate(markets[s.m], b.Timestamp)
		if err != nil {
			return nil, err
		}
		if d <= day {
			out = append(out, b)
		}
	}
	return out, nil
}

// daily 는 종목들의 일봉(day 이하 want 봉, 쪽 상한 pages)을 받음. 못 받은 종목은 키를 두지 않음(판정 불가 — 0 · 직전 값으로 채우지 않음).
func (s *officialSupplier) daily(day string, syms []string, out map[string][]DailyBar, want, pages int) error {
	for _, sym := range syms {
		res, err := s.a.Daily(s.ctx, officialDailyRequest{Market: string(s.m), Symbol: sym, AsOf: day, Want: want, MaxPages: pages})
		if err != nil {
			return err
		}
		if res.Status == officialStatusOK {
			out[sym] = officialDailyBars(res.Bars)
		}
	}
	return nil
}

// minute 는 그날 정규장 1분봉 하나를 받음. ok 가 아니면 nil(판정 불가 — 개장 분 미도달 · 조회 실패 모두).
func (s *officialSupplier) minute(day, sym string, index bool) ([]Bar, error) {
	first := s.sessions[day].RegularStart.Add(time.Minute)
	res, err := s.a.Minute(s.ctx, officialMinuteRequest{Index: index, Market: string(s.m), Symbol: sym,
		FirstLabel: first, LastLabel: s.lastLabel(day), MaxPages: supplyMinutePages})
	if err != nil || res.Status != officialStatusOK {
		return nil, err
	}
	return res.Bars, nil
}

// notBefore 는 단계 입력의 시각 하한과 그 이유임(design D12). 실행 날짜 D: 체결 · US 신호 = D 정규장 마지막 이름표, KR 신호 = D 20:00 KST.
// 지난 날(메우기)에는 D 의 두 하한을 걸지 않고 D 현지 자정만 요구함 — 그날의 정규장 끝 · 20:00 은 D 자정보다 앞이라 이미 닫힌 날이고,
// D 보다 앞선 시계로 지난 날을 메우는 경로만 막음. 하한 전에 쓰면 받지 못한 분봉 · 덜 닫힌 일봉이 한 번만 쓰는 단계에 영구히 굳음.
func (s *officialSupplier) notBefore(day, stage string) (time.Time, string) {
	d, _ := time.ParseInLocation("2006-01-02", s.day, markets[s.m].loc) // s.day 는 run 인자 검사 · 달력 확인을 거친 날짜
	switch {
	case day != s.day:
		return d, "run date has not started"
	case stage == stageSignals && s.m == MarketKR:
		return d.Add(supplyKRSignalsNotBefore), "daily bar has not closed (KR signals wait past 20:00 KST)"
	}
	return s.lastLabel(day), "regular session has not ended (last label)"
}

// supply 는 Supplier 임(Run 이 단계마다 부름). Run 이 D 단계 입력을 받는 유일한 자리라 시각 하한을 여기서 봄 —
// KR 두 회차 · US 한 회차 · US 이어 쓰기 · 빠진 날 메우기 어느 경로든 D 단계는 이 검사를 지나야 함. 호출 전에 봐서 거부 시 요청 0.
func (s *officialSupplier) supply(prev Ledger, day, stage string) (StageInput, error) {
	if floor, why := s.notBefore(day, stage); !s.rec.now().After(floor) {
		return StageInput{}, fmt.Errorf("a233: %s %s %s %s — %s not written", s.m, day, why, floor.Format(time.RFC3339), stage)
	}
	idx, err := s.indexUpTo(day)
	if err != nil {
		return StageInput{}, err
	}
	in := StageInput{Stage: stage, Day: DayInput{Market: s.m, Date: day, TradingDays: s.daysUpTo(day), IndexDaily: idx, Daily: map[string][]DailyBar{}}}
	held := heldSymbols(prev, s.m)
	if stage == StageFills {
		if err := s.fills(&in, day, held); err != nil {
			return StageInput{}, err
		}
	} else if err := s.signals(&in, day, held, laneBHeld(prev, s.m), laneAHeld(prev, s.m)); err != nil {
		return StageInput{}, err
	}
	if s.a.AuthStopped() {
		return StageInput{}, errors.New("a233: official API auth failed — stage not written")
	}
	// 일시 실패(호출 상한 · 429 · 5xx · 전송 · 허용 목록 거절 등)가 이 실행에 한 번이라도 있었으면 쓰지 않음 — 쓰면 다시 돌려 받을 수 있던
	// 입력이 한 번만 쓰는 단계에 「확인 불가」로 굳음. 앞 단계(이미 쓴 날)는 그대로 두고 다음 실행이 이 단계부터 이어 씀.
	if r := s.a.Transient(); r != "" {
		return StageInput{}, fmt.Errorf("a233: official API transient failure (%s) — stage not written, rerun later", r)
	}
	// 창 확인(r1j) — 본 호출이 다 끝나고 일시 실패 검사를 통과한 뒤(창 확인이 한도를 먼저 써서 본 호출이 실패하는 고리를 피함). 걸은 날은 거래일 목록에 넣지 않음.
	if err := s.windowStage(&in, day, stage, idx); err != nil {
		return StageInput{}, err
	}
	// 공시 조립기가 더한 출처 기록(in.Sources)은 공식 API 기록 뒤에 둠 — 덮어쓰면 캐시 문서의 근거가 inputs.json 에서 빠짐.
	in.Sources = slices.Concat(s.shared, s.rec.take(), in.Sources)
	return in, nil
}

// fills 는 체결 단계 입력임: 달력 · 지수 1분봉 · 보유 · 대기 종목 1분봉과 일봉(평가 가격용 D−1 종가).
func (s *officialSupplier) fills(in *StageInput, day string, held []string) error {
	cal, err := s.calendar(day)
	if err != nil {
		return err
	}
	ix := supplyIndex[s.m]
	// 갭용 종목 이름은 분봉을 못 받거나 요청하지 않는 날에도 적음 — 빈 값은 「이 칸이 생기기 전 단계」 하나만 뜻해야 리포트가 옛 프록시와 섞지 않음.
	f := MinuteFills{Cal: cal, Stocks: map[string][]Bar{}, IndexSymbol: ix.gap}
	// 달력이 없거나 휴장이면 모든 가격 판정이 판정 불가라 1분봉을 받지 않음(호출 절약).
	if cal != nil && !cal.Holiday {
		if f.Index, err = s.minute(day, ix.gap, ix.index); err != nil {
			return err
		}
		for _, sym := range held {
			bars, err := s.minute(day, sym, false)
			if err != nil {
				return err
			}
			if bars != nil {
				f.Stocks[sym] = bars
			}
		}
	}
	in.Fills = &f
	return s.daily(day, held, in.Day.Daily, supplyDailyWant, supplyDailyPages)
}

// signals 는 신호 단계 입력임: 후보군 · 일봉 · 후보(market_cap 재계산) · 공시 조립.
// heldB 는 레인 B 열린 포지션 종목(laneBHeld) — 후보군 밖이어도 CandidatesB 에 넣어 논리 손절을 판정받게 함(D10 75 — 빠지면 그 포지션의 논리 손절이 영영 nil).
// heldA 는 계좌 A 열린 포지션 종목(laneAHeld) — 같은 까닭으로 후보군 밖이어도 CandidatesA 에 넣음(L1 · D10 113 (a) — 빠지면 판정 불가로 남아 매도 없이 추가 매수만 멈춤).
func (s *officialSupplier) signals(in *StageInput, day string, held, heldB, heldA []string) error {
	u, missing, err := s.universe(day)
	if err != nil {
		return err
	}
	in.Universe = &u
	in.SharesMissing = missing // 이 단계가 새로 짠 후보군일 때만 non-nil — 다시 쓴 날은 「기록 없음」(리포트가 기간 합집합으로 셈)
	syms := slices.Clone(held)
	for _, mb := range u.Members {
		syms = append(syms, mb.Symbol)
	}
	sort.Strings(syms)
	want, pages := supplyDailyWant, supplyDailyPages
	if s.m == MarketKR {
		want, pages = supplyKRDailyWant, supplyKRDailyPages
	}
	if err := s.daily(day, slices.Compact(syms), in.Day.Daily, want, pages); err != nil {
		return err
	}
	in.Day.CandidatesA = []CandidateA{}
	if s.m == MarketKR {
		in.Day.CandidatesB = []CandidateB{}
	}
	for _, mb := range u.Members {
		in.Day.CandidatesA = append(in.Day.CandidatesA, CandidateA{Symbol: mb.Symbol, MarketCap: s.marketCap(in.Day.Daily[mb.Symbol], day, mb.SharesOutstanding)})
		if s.m == MarketKR {
			in.Day.CandidatesB = append(in.Day.CandidatesB, CandidateB{Symbol: mb.Symbol, MarketCap: s.marketCap(in.Day.Daily[mb.Symbol], day, mb.SharesOutstanding)})
		}
	}
	// 후보군 밖 계좌 A 보유 종목은 뒤에 붙임(L1 — 시가총액 nil · 점수 없음: 신규 진입 판정은 input_missing, 논리 손절 문서만 받음). 두 시장 모두.
	for _, sym := range heldA {
		if !slices.ContainsFunc(in.Day.CandidatesA, func(c CandidateA) bool { return c.Symbol == sym }) {
			in.Day.CandidatesA = append(in.Day.CandidatesA, CandidateA{Symbol: sym})
		}
	}
	if s.m == MarketKR {
		// 후보군 밖 레인 B 보유 종목은 뒤에 붙임(시가총액은 후보군 기록에 주식수가 없어 nil — 신규 진입 판정은 input_missing, 논리 손절만 씀).
		for _, sym := range heldB {
			if !slices.ContainsFunc(in.Day.CandidatesB, func(c CandidateB) bool { return c.Symbol == sym }) {
				in.Day.CandidatesB = append(in.Day.CandidatesB, CandidateB{Symbol: sym})
			}
		}
	}
	// 공식 API 가 이미 이 단계를 못 쓰게 됐으면(인증 실패 · 일시 실패) 공시를 부르지 않음 — supply 가 그 사유로 단계를 버리므로 공시 호출만 씀.
	if s.a.AuthStopped() || s.a.Transient() != "" {
		return nil
	}
	if s.ds != nil {
		// 메우기 판정의 유일한 자리(D10 72): 단계 날짜가 주입 시계의 그 시장 현지 오늘이 아니면 메우기 — 공시 실호출 0, 그날 원문만 읽음.
		// 실행 단위가 아니라 단계마다 정함(한 실행이 빠진 날의 단계 · 오늘 단계를 함께 씀). 현지 날짜로 봄(UTC 날짜로 보면 KST 아침 · ET 저녁이 어긋남).
		s.ds.backfill = day != s.rec.now().In(markets[s.m].loc).Format(time.DateOnly)
		s.ds.held, s.ds.heldB, s.ds.heldA = held, heldB, heldA
	}
	if err := s.disc.Assemble(s.ctx, s.ds, in); err != nil {
		return err
	}
	// 메우기 원문 없음도 stdout 에 냄(design D12 추가 4) — 실행 날짜 자체가 메우기인 단계 · 캐시 없는 KR 체결 회차의 메우기가 「공시 HTTP 시도 0」 에 묻히지 않게.
	var late, gone []string
	note := func(sym string, missing []string) { // 두 레인에 다 든 종목은 줄마다 한 번만
		if slices.Contains(missing, disclosureGapDeferred) && !slices.Contains(late, sym) {
			late = append(late, sym)
		}
		if slices.ContainsFunc(missing, discBackfillMiss) && !slices.Contains(gone, sym) {
			gone = append(gone, sym)
		}
	}
	for _, r := range in.LaneAScores {
		note(r.Symbol, r.Missing)
	}
	for _, r := range in.LaneBRecords {
		note(r.Symbol, r.Missing)
	}
	for _, r := range in.LaneALogic { // 레인 A 논리 손절(L1) — 보유 종목만 받은 경우도 빠지지 않게
		note(r.Symbol, r.Missing)
	}
	if len(late) > 0 {
		s.deferred = append(s.deferred, fmt.Sprintf("run: 공시 갱신 못 함 %d종목(%s %s): %s", len(late), s.m, day, strings.Join(late, " ")))
	}
	if len(gone) > 0 {
		s.deferred = append(s.deferred, fmt.Sprintf("run: 공시 원문 없음(메우기) %d종목(%s %s): %s", len(gone), s.m, day, strings.Join(gone, " ")))
	}
	if c := in.LaneBCalls; c != nil { // 사람 결정 D10 75 「보유분과 후보분을 나눠 기록」 — inputs.json 에도 있음
		s.deferred = append(s.deferred, fmt.Sprintf("run: 레인 B 공시 호출(%s %s): 보유 %d · 후보 %d · 비교 기업 %d · 시장 %d", s.m, day, c.Held, c.Candidates, c.Peers, c.Market))
	}
	return nil
}

// marketCap 은 D 일 종가 × 발행주식수임. D 봉이 없거나 값이 깨졌으면 nil(결측 → 그 후보 보류, 0 으로 채우지 않음).
func (s *officialSupplier) marketCap(bars []DailyBar, day, shares string) *string {
	if len(bars) == 0 {
		return nil
	}
	b := bars[len(bars)-1]
	if d, err := dailyDate(markets[s.m], b.Timestamp); err != nil || d != day {
		return nil
	}
	v, err := universeMarketCap(b.Close, shares)
	if err != nil {
		return nil
	}
	return &v
}

// universe 는 그 주(ISO 주, 시장 현지 날짜)의 앞선 신호 단계가 쓴 확인된 후보군이 있으면 가장 이른 것을 다시 쓰고, 없으면 새로 짬(design D12).
// 새로 짠 날만 두 번째 값(발행주식수 결측 목록)이 non-nil.
func (s *officialSupplier) universe(day string) (UniverseRecord, []string, error) {
	refs, err := marketStages(s.root, s.m)
	if err != nil {
		return UniverseRecord{}, nil, err
	}
	for _, r := range refs {
		if r.stage != stageSignals || r.day >= day || !sameISOWeek(r.day, day) {
			continue
		}
		files, err := readStage(r)
		if err != nil {
			return UniverseRecord{}, nil, err
		}
		var in StageInput
		if err := json.Unmarshal(files[0], &in); err != nil {
			return UniverseRecord{}, nil, fmt.Errorf("a233: state %s inputs.json: %w", r.name(), err)
		}
		if in.Universe != nil && in.Universe.Status == universeStatusOK {
			return *in.Universe, nil, nil
		}
	}
	u, missing, err := s.a.buildUniverse(s.ctx, s.m, day)
	u.FetchedAt = s.rec.now().UTC().Format(time.RFC3339) // 지난 날을 메울 때는 단계 날짜보다 뒤 — 리포트가 그런 단계 수를 냄(D12)
	return u, missing, err
}

// sameISOWeek 는 두 날짜(YYYY-MM-DD, 이미 검증됨)가 같은 ISO 주인지임.
func sameISOWeek(a, b string) bool {
	ta, err1 := time.Parse("2006-01-02", a)
	tb, err2 := time.Parse("2006-01-02", b)
	if err1 != nil || err2 != nil {
		return false // 방어용, 도달 경로 없음 — 상태 디렉터리 날짜와 run 날짜는 앞에서 검증됨
	}
	ya, wa := ta.ISOWeek()
	yb, wb := tb.ISOWeek()
	return ya == yb && wa == wb
}
