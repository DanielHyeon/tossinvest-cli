package main

// run_w2b_test.go 는 W2b 의 run 배선을 고정함: KR 체결 회차는 네트워크 공시 세션을 열지 않음(D10 71 — W2c 부터 캐시 전용 세션만, D10 72) · 공식 API 인증 실패 실행은 공시 호출 0(W2a 생존 변이 s1) ·
// US 레인 A 를 생산 조립기로 run 끝까지 돌려 갭 조건(지수 −3% → 절반)에 닿음 · Form 4 를 넣은 실행과 뺀 실행의 원장 · 체결 · 신호가 같음(D5 · tasks 3.7).
// 실호출 0 — 공식 API 는 로컬 fixture, 공시는 discMem.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRunKRFillsOpensNoDisclosureSession 은 KR 체결 회차가 공시 인자 없이 돌고 네트워크 공시 세션(runDeps.discOpen)을 열지 않음 · stdout 에 공시 줄이 없음 ·
// 실패해도 오류 문구에 공시 시도 수가 없음을 고정함(네트워크 세션이 없으므로 — 0 으로 지어내지 않음). 신호 회차는 그대로 공시 인자가 필수.
// W2c(D10 72)부터 KR 체결 회차는 캐시 전용 세션을 엶(키 · HTTP 0 — TestRunKRFillsBackfillsSignalsCacheOnly · TestDiscCacheOnlySessionShape).
func TestRunKRFillsOpensNoDisclosureSession(t *testing.T) {
	w, day, _ := laneARunWorld(t)
	open := runDeps.discOpen
	runDeps.discOpen = func(m Market, dir string, n int, now func() time.Time) (*discSession, error) {
		t.Errorf("KR fills opened a disclosure session")
		return open(m, dir, n, now)
	}
	rc, out, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills")
	if rc != 0 || w.discOpens != 0 || strings.Contains(out, "공시 HTTP 시도") || !strings.Contains(out, "run: HTTP 시도 ") {
		t.Errorf("fills rc %d err %q out %q opens %d", rc, errOut, out, w.discOpens)
	}
	// 실패 경로(공식 API 인증 실패): 오류에 공시 시도 수가 없음, 공시 세션 없음.
	w2, day2, _ := laneARunWorld(t)
	runDeps.discOpen = func(Market, string, int, func() time.Time) (*discSession, error) {
		t.Errorf("KR fills opened a disclosure session on the failure path")
		return nil, errors.New("unexpected")
	}
	w2.tokenCode = http.StatusUnauthorized
	w2.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		http.Error(rw, "no", http.StatusUnauthorized)
		return true
	}
	rc, _, errOut = w2.run(t, atKST(day2, 15, 45), "--market", "KR", "--date", day2, "--stage", "fills")
	if rc != 1 || strings.Contains(errOut, "disclosure HTTP attempts") || !strings.Contains(errOut, "(HTTP attempts ") {
		t.Errorf("failing fills rc %d err %q", rc, errOut)
	}
}

// TestRunKRFillsRejectsDisclosureArgs 는 KR 체결 회차에 OpenDART 상한을 주면 사용법 오류(rc 2)이고 아무것도 열지 않음을 고정함 —
// 다른 시장 상한 인자와 같은 관례(design D12 추가 2). KR 신호 회차 · US 는 여전히 공시 인자가 필수.
// 캐시 인자는 W2c(D10 72)부터 KR 체결 회차도 받음(캐시 전용 세션 — TestRunKRFillsBackfillsSignalsCacheOnly). 옛 행 「fills given cache」 를 뺌.
func TestRunKRFillsRejectsDisclosureArgs(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	base := []string{"run", "--config-dir", w.configDir, "--state", w.state, "--max-calls", "50", "--date", day, "--market", "KR"}
	for _, c := range []struct {
		name string
		args []string
		msg  string
	}{
		{"fills given dart cap", append(append([]string{}, base...), "--stage", "fills", "--max-dart-calls", "10"), "공시를 부르지 않음"},
		{"fills given both", append(append([]string{}, base...), "--stage", "fills", "--disclosure-cache", w.discCache, "--max-dart-calls", "10"), "공시를 부르지 않음"},
		{"fills cache inside state", append(append([]string{}, base...), "--stage", "fills", "--disclosure-cache", filepath.Join(w.state, "c")), "상태 디렉터리 밖"},
		{"fills given edgar cap", append(append([]string{}, base...), "--stage", "fills", "--max-edgar-calls", "10"), "--max-edgar-calls 를 받지 않음"},
		{"signals without cache", append(append([]string{}, base...), "--stage", "signals", "--max-dart-calls", "10"), "--disclosure-cache 필수"},
		{"signals without cap", append(append([]string{}, base...), "--stage", "signals", "--disclosure-cache", w.discCache), "--max-dart-calls 는 양의 정수"},
	} {
		var out, errb bytes.Buffer
		if rc := cli(c.args, &out, &errb); rc != 2 || !strings.Contains(errb.String(), c.msg) || w.opened != 0 || w.discOpens != 0 || w.f.hitCount() != 0 {
			t.Errorf("%s: rc %d err %q opened %d/%d hits %d", c.name, rc, errb.String(), w.opened, w.discOpens, w.f.hitCount())
		}
	}
}

// TestRunSignalsAuthFailureMakesNoDisclosureCall 은 W2a 생존 변이 s1: 공식 API 가 신호 단계 도중 인증 실패(걸쇠)면 공시 조립을 부르지 않음(공시 호출 0)을
// 고정함. 가격 통과 종목(000010)의 일봉은 정상이고 가격 탈락 종목(000030) 일봉만 401 — 공급자는 그 종목을 결측으로 두고 계속하므로 가드가 없으면 공시를 부름.
func TestRunSignalsAuthFailureMakesNoDisclosureCall(t *testing.T) {
	w, day, _ := laneARunWorld(t)
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/candles" && r.URL.Query().Get("symbol") == "000030" {
			http.Error(rw, "no", http.StatusUnauthorized)
			return true
		}
		return false
	}
	w.tokenCode = http.StatusUnauthorized
	rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 1 || !strings.Contains(errOut, "auth") {
		t.Errorf("auth failure rc %d err %q", rc, errOut)
	}
	if n := w.disc.total(); n != 0 {
		t.Errorf("disclosure calls %d after the official API auth latch, want 0", n)
	}
}

// laneAUSBump 은 생산 레인 A 조립기를 그대로 돌린 뒤 채점된 후보의 항목 2 · 3 · 4 · 6 을 2 로 올리는 **합성** 조립기임 —
// AAPL 표본은 항목 4 가 0 · 항목 6 이 1 이라 총점 8 에 못 닿아 갭 조건까지 가지 못함. Lanes 는 레인 A 조립기(laneADisc) 것 그대로.
// dropForm4 면 Form 4 기록을 뺌(「Form 4 를 뺀 실행」).
type laneAUSBump struct{ dropForm4 bool }

func (laneAUSBump) Lanes() (bool, bool) { return laneADisc{}.Lanes() }
func (b laneAUSBump) Assemble(ctx context.Context, ds *discSession, in *StageInput) error {
	if err := (laneADisc{}).Assemble(ctx, ds, in); err != nil {
		return err
	}
	for i := range in.Day.CandidatesA {
		if c := &in.Day.CandidatesA[i]; c.Item2 != nil {
			two := 2
			c.Item2, c.Item3, c.Item4, c.Item6 = &two, &two, &two, &two
		}
	}
	if b.dropForm4 {
		in.Form4 = nil
	}
	return nil
}

// usCalendarNextJSON 은 다음 영업일을 정해 준 US 달력 응답임(공식 응답 MarketCalendarResponse 의 nextBusinessDay 자리 — 값은 **합성** 평일 사슬).
// 직전 영업일은 같은 평일 사슬에서 냄(그 날 앞의 가장 가까운 평일 — r1i, 명세의 필수 칸).
func usCalendarNextJSON(day, next string) string {
	prev := calendarDayShift(day, -1)
	for d, _ := time.Parse("2006-01-02", prev); d.Weekday() == time.Saturday || d.Weekday() == time.Sunday; d, _ = time.Parse("2006-01-02", prev) {
		prev = calendarDayShift(prev, -1)
	}
	return calendarJSON(MarketUS, day, prev, next)
}

// usLaneARun 은 US 레인 A 를 d0(2026-12-07) 신호 → d1(12-08) 체결까지 run 으로 돌리고 d0 신호 바이트와 d1 체결 단계 계좌를 돌려줌.
// gap 이면 d1 QQQ 1분봉(갭 프록시, D10 180)이 첫 체결 봉 종가 100 · 그 뒤 97(−3% — 지수 갭 절반 문턱), 아니면 100 평탄. AAPL 1분봉은 1270 평탄(종목 갭 없음).
// AAPL 1분봉을 신호일 종가 1270 에 맞춤(V2): 진입 ATR(≈ 11.57)로 낸 손절선이 체결가에서 양수여야 체결됨 — 옛 10 은 손절선 ≤ 0 오류.
func usLaneARun(t *testing.T, gap, dropForm4 bool) ([]byte, StageAccounts, *runWorld) {
	t.Helper()
	all := daysEnding(t, "2026-12-08", 261)
	d0, d1 := all[259], all[260]
	chain := append([]string{d0, d1}, "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18")
	w := newRunWorld(t, nil)
	runDeps.disc = laneAUSBump{dropForm4: dropForm4}
	f := w.f
	for i := 0; i+1 < len(chain); i++ {
		f.calendar["US|"+chain[i]] = usCalendarNextJSON(chain[i], chain[i+1])
	}
	f.oldCalendar = map[string]string{"US": chain[0]} // 옛 날짜는 평일 달력(r1j 창 확인 — 이 세계의 거래일은 평일)
	f.series[officialStockKey("ONEQ", "1d")] = runSeries(t, "USD", dailyAsBars(dailyFor(t, MarketUS, all, risingIndex(261))))
	f.series[officialStockKey("AAPL", "1d")] = runSeries(t, "USD", dailyAsBars(dailyFor(t, MarketUS, all, append(laneAPullback(260), laneAPullback(260)[259]))))
	qqq := minuteDay(t, MarketUS, d0, "100", nil)
	if gap {
		first := regularLabels(MarketUS)[0]
		qqq = append(qqq, minuteDay(t, MarketUS, d1, "97", map[string]Bar{first: {Open: "100", High: "100", Low: "100", Close: "100", Volume: "100"}})...)
	} else {
		qqq = append(qqq, minuteDay(t, MarketUS, d1, "100", nil)...)
	}
	f.series[officialStockKey("QQQ", "1m")] = runSeries(t, "USD", qqq)
	f.series[officialStockKey("AAPL", "1m")] = runSeries(t, "USD", append(minuteDay(t, MarketUS, d0, "1270", nil), minuteDay(t, MarketUS, d1, "1270", nil)...))
	f.routes["/api/v1/stocks/all"] = func(q url.Values) string {
		if q.Get("market") != "NASDAQ" {
			// 목록은 비지 않게 둠(빈 목록은 후보군 확인 불가 — 리뷰 A④). NYSX 는 상세가 없어 후보군에 들지 않음.
			return `[{"symbol":"NYSX","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X0"}]`
		}
		return `[{"symbol":"AAPL","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X"}]`
	}
	f.routes["/api/v1/stocks"] = func(url.Values) string {
		return `[{"symbol":"AAPL","name":"n","market":"M","currency":"C","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"1000000"}]`
	}
	f.routes["/api/v1/prices"] = func(url.Values) string {
		return `[{"symbol":"AAPL","lastPrice":"10","currency":"C","timestamp":"2026-12-07T16:00:00-05:00"}]`
	}
	w.disc.resp = usAAPLDocs(t, nil)
	for _, d := range []string{d0, d1} {
		at := atKST(d, 7, 0).Add(24 * time.Hour) // 실행 시각: 그날 ET 정규장 끝 뒤(다음 날 07:00 KST)
		if rc, out, errOut := w.run(t, at, "--market", "US", "--date", d); rc != 0 {
			t.Fatalf("US %s rc %d out %q err %q", d, rc, out, errOut)
		}
	}
	sig, err := os.ReadFile(stagePath(w.state, MarketUS, d0, stageSignals, "signals.json"))
	if err != nil {
		t.Fatal(err)
	}
	var acc StageAccounts
	raw, err := os.ReadFile(stagePath(w.state, MarketUS, d1, StageFills, "accounts.json"))
	if err != nil || json.Unmarshal(raw, &acc) != nil {
		t.Fatalf("accounts %v", err)
	}
	return sig, acc, w
}

// aaplQty 는 계좌 A 의 AAPL 진입 매수 수량임(없으면 0 — US 는 소수 넷째 자리 수량).
func aaplQty(t *testing.T, acc StageAccounts) *big.Rat {
	t.Helper()
	for _, tr := range acc.Trades[AccountA] {
		if tr.Symbol == "AAPL" && tr.Side == "buy" {
			q, ok := new(big.Rat).SetString(tr.Qty)
			if !ok {
				t.Fatalf("qty %q", tr.Qty)
			}
			return q
		}
	}
	return new(big.Rat)
}

// TestRunUSLaneAReachesGapRule 은 tasks 3.3 의 US 레인 A run 통합: 레인 A 조립기(Lanes = A 만)로 US 가 거부되지 않고 공시 조립 · 실적 구간(구간 밖 false) ·
// Form 4 기록을 거쳐 d0 신호가 통과하고, d1 체결에서 QQQ 갭 −3%(첫 체결 봉 100 → 10:00 이하 마지막 97)가 수량을 절반으로 줄임을 고정함.
// 수량 = 소수 넷째 자리 내림(예산 × 배수 ÷ 체결가)이라 절반 배수의 수량 × 2 는 평탄 수량과 같거나 0.0001 작음. verify rc 0.
func TestRunUSLaneAReachesGapRule(t *testing.T) {
	_, flat, w := usLaneARun(t, false, false)
	_, half, _ := usLaneARun(t, true, false)
	n, g := aaplQty(t, flat), aaplQty(t, half)
	twice := new(big.Rat).Mul(g, big.NewRat(2, 1))
	short := new(big.Rat).Sub(n, twice)
	if g.Sign() <= 0 || short.Sign() < 0 || short.Cmp(big.NewRat(1, 10000)) > 0 {
		t.Errorf("AAPL qty flat %s gap %s, want gap ≈ flat/2 (index gap −3%% halves the entry)", n.FloatString(4), g.FloatString(4))
	}
	in := w.stageInput(t, MarketUS, "2026-12-07", stageSignals)
	if c := candOf(t, in, "AAPL"); c.USEarningsWindow == nil || *c.USEarningsWindow {
		t.Errorf("AAPL earnings window %s, want false (outside)", fmtBoolp(c.USEarningsWindow))
	}
	if len(in.Form4) != 1 || in.Form4[0].Status != Form4StatusOK || len(in.Earnings) != 1 {
		t.Errorf("records form4 %+v earnings %+v", in.Form4, in.Earnings)
	}
	var out, errb bytes.Buffer
	if rc := cli([]string{"verify", "--state", w.state}, &out, &errb); rc != 0 {
		t.Errorf("verify rc %d %s", rc, errb.String())
	}
}

// TestRunUSForm4OnOffIdentical 는 Form 4 가 판정에 들어가지 않음을 고정함(D5 · tasks 3.7): Form 4 를 넣은 실행과 뺀 실행의 d0 신호 바이트,
// d1 체결 단계 원장 · 체결 · 사건이 바이트 동일. 대조: 두 실행의 inputs.json Form 4 기록은 실제로 다름(뺀 쪽이 null).
func TestRunUSForm4OnOffIdentical(t *testing.T) {
	sigOn, accOn, wOn := usLaneARun(t, true, false)
	sigOff, accOff, wOff := usLaneARun(t, true, true)
	if !bytes.Equal(sigOn, sigOff) {
		t.Error("signals.json differs with Form 4 on/off")
	}
	if jsonOf(t, accOn.Ledger) != jsonOf(t, accOff.Ledger) || jsonOf(t, accOn.Trades) != jsonOf(t, accOff.Trades) || jsonOf(t, accOn.Events) != jsonOf(t, accOff.Events) {
		t.Error("ledger · trades · events differ with Form 4 on/off")
	}
	on, off := wOn.stageInput(t, MarketUS, "2026-12-07", stageSignals), wOff.stageInput(t, MarketUS, "2026-12-07", stageSignals)
	if len(on.Form4) == 0 || off.Form4 != nil || aaplQty(t, accOn).Sign() == 0 {
		t.Errorf("control: form4 on %+v off %+v qty %s — the comparison would be vacuous", on.Form4, off.Form4, aaplQty(t, accOn).FloatString(4))
	}
}
