package main

// assemble_laneb_test.go 는 W3b 레인 B 공시 조립(assemble_laneb.go)의 시험임. 입력은 testdata 실표본 + 코드로 만든 합성 본문 · 메모리 전송 · 고정 시계뿐(실호출 0).
// 합성 표시: 000100 · 000200 은 삼성 실표본의 법인 · 종목 코드만 바꾼 **합성** 기업, corpCode 표 · 공시 목록 쪽도 **합성**.

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// laneBDocKey 는 dartDocs 키 규칙에 주식 총수("shares <법인> <연도>") · 공시 목록("list <쪽>") · 발행결정 상세("cvbd <법인>") ·
// 감사의견("audit <법인> <연도>" — W3c-A)을 더한 키임.
func laneBDocKey(hp string, q url.Values) (string, bool) {
	switch strings.TrimPrefix(hp, dartHost) {
	case "/api/stockTotqySttus.json":
		return "shares " + q.Get("corp_code") + " " + q.Get("bsns_year"), true
	case "/api/accnutAdtorNmNdAdtOpinion.json":
		return "audit " + q.Get("corp_code") + " " + q.Get("bsns_year"), true
	case "/api/list.json":
		return "list " + q.Get("page_no"), true
	case "/api/cvbdIsDecsn.json":
		return "cvbd " + q.Get("corp_code"), true
	}
	return "", false
}

// laneBResp 는 dartDocs 응답표에 레인 B 경로를 더한 가짜 응답임(없는 키는 013, status 키는 그 HTTP 상태).
// 공시 목록 쪽은 질의 창(bgn_de ~ end_de, 접수일 rcept_dt 기준 · 양 끝 포함)에 든 행만 돌려주고 총건수를 그 행 수로 고침(W3c-A —
// 목록을 3개월 이하 창으로 나눠 물어도 행이 창마다 겹쳐 나오지 않게, 실서버의 기간 검색과 같은 모양). 모양을 못 읽는 본문은 그대로 돌려줌.
func laneBResp(d dartDocs) func(string, url.Values) (int, []byte) {
	return func(hp string, q url.Values) (int, []byte) {
		key, ok := laneBDocKey(hp, q)
		if !ok {
			return d.resp(hp, q)
		}
		if c, ok := d.status[key]; ok {
			return c, nil
		}
		if b, ok := d.docs[key]; ok {
			if strings.HasPrefix(key, "list ") {
				return http.StatusOK, laneBListInWindow(b, q.Get("bgn_de"), q.Get("end_de"))
			}
			return http.StatusOK, b
		}
		return http.StatusOK, []byte(discNoDataSynth)
	}
}

// laneBListInWindow 는 목록 쪽 본문에서 접수일이 [bgn, end] 밖인 행을 빼고 총건수를 남은 행 수로 고친 본문임(laneBResp 의 기간 검색 흉내).
func laneBListInWindow(body []byte, bgn, end string) []byte {
	var d map[string]any
	if json.Unmarshal(body, &d) != nil || bgn == "" || end == "" {
		return body
	}
	rows, ok := d["list"].([]any)
	if !ok {
		return body
	}
	kept := []any{}
	for _, r := range rows {
		if m, ok := r.(map[string]any); ok {
			if dt, _ := m["rcept_dt"].(string); dt < bgn || dt > end {
				continue
			}
		}
		kept = append(kept, r)
	}
	d["list"], d["total_count"] = kept, len(kept)
	out, err := json.Marshal(d)
	if err != nil {
		return body
	}
	return out
}

// laneBCorpZip 은 합성 corpCode 표임(법인 · 종목 쌍).
func laneBCorpZip(t *testing.T, pairs ...[2]string) []byte {
	t.Helper()
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><result>`)
	for _, p := range pairs {
		fmt.Fprintf(&b, "<list><corp_code>%s</corp_code><corp_name>n</corp_name><corp_eng_name>n</corp_eng_name><stock_code>%s</stock_code><modify_date>20261201</modify_date></list>", p[0], p[1])
	}
	b.WriteString(`</result>`)
	return dartTestZip(t, "CORPCODE.xml", b.String())
}

// laneBCBPage 는 합성 공시 목록 한 쪽(총 1쪽)임. 행 = {법인, 종목, 공시 이름, 접수번호(앞 8자리 = 접수일)}.
func laneBCBPage(t *testing.T, rows ...[4]string) []byte {
	t.Helper()
	list := []map[string]string{}
	for _, r := range rows {
		list = append(list, map[string]string{"corp_code": r[0], "corp_name": "n", "stock_code": r[1], "corp_cls": "Y", "report_nm": r[2], "rcept_no": r[3], "flr_nm": "n", "rcept_dt": r[3][:8], "rm": ""})
	}
	b, err := json.Marshal(map[string]any{"status": "000", "message": "정상", "page_no": 1, "page_count": 100, "total_count": len(list), "total_page": 1, "list": list})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// laneBCBUnrelated 는 전환사채와 무관한 목록 행 하나임(빈 목록이 아니게).
var laneBCBUnrelated = [4]string{"00000999", "000999", "주요사항보고서(유상증자결정)", "20261110000001"}

const laneBCBName = "주요사항보고서(전환사채권발행결정)"

// laneBDocs 는 레인 B 응답표임: 삼성(00126380/005930) · KB(00688996/105560) 실표본 + 삼성 주식 총수 실표본(dart-07) · 감사의견 실표본(dart-13),
// 000100(00000100) · 000200(00000200) = 삼성 문서의 법인 · 종목 코드만 바꾼 합성, corpCode · 공시 목록 = 합성(전환사채 무관 행 하나).
func laneBDocs(t *testing.T) dartDocs {
	t.Helper()
	d := samsungDocs(t)
	d.docs["corpcode"] = laneBCorpZip(t, [2]string{"00126380", "005930"}, [2]string{"00688996", "105560"}, [2]string{"00000100", "000100"}, [2]string{"00000200", "000200"})
	d.docs["shares 00126380 2025"] = discFixture(t, "dart-07-stocktotqy-samsung-2025.json")
	d.docs["audit 00126380 2025"] = discFixture(t, "dart-13-audit-samsung-2025-11011.json") // 당기 「적정의견」 — 감사의견 통과(W3c-A)
	d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated)
	for _, clone := range [][2]string{{"00000100", "000100"}, {"00000200", "000200"}} {
		for k, v := range d.docs {
			if !strings.Contains(k, "00126380") {
				continue
			}
			b := strings.ReplaceAll(string(v), `"corp_code":"00126380"`, `"corp_code":"`+clone[0]+`"`)
			b = strings.ReplaceAll(b, `"stock_code":"005930"`, `"stock_code":"`+clone[1]+`"`)
			d.docs[strings.ReplaceAll(k, "00126380", clone[0])] = []byte(b)
		}
	}
	return d
}

// laneBAbove 는 레인 B 가격 선판정에서 떨어지는 봉(마지막 종가 1051 > 26주 중앙 1050.5 — chart_above_mid)임.
func laneBAbove() []dspec {
	s := laneBBase(300)
	s[299] = dspec{"1051", "1060", "990", "1051", "1000"}
	return s
}

// laneBDay 는 day 로 끝나는 300 거래일 KR 신호 단계 입력임: specs 의 종목 일봉, 후보 = cands(시가총액만), 후보군 = cands(ok).
func laneBDay(t *testing.T, day string, specs map[string][]dspec, cands ...string) StageInput {
	t.Helper()
	days := daysEnding(t, day, 300)
	in := StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: day, TradingDays: days, IndexDaily: dailyFor(t, MarketKR, days, risingIndex(300)), Daily: map[string][]DailyBar{}}}
	for sym, s := range specs {
		in.Day.Daily[sym] = dailyFor(t, MarketKR, days[300-len(s):], s)
	}
	u := UniverseRecord{Status: universeStatusOK, Built: day, Members: []UniverseMember{}}
	for _, sym := range cands {
		in.Day.CandidatesB = append(in.Day.CandidatesB, CandidateB{Symbol: sym, MarketCap: sPtr("1000000000")})
		u.Members = append(u.Members, UniverseMember{Symbol: sym, SharesOutstanding: "1"})
	}
	in.Universe = &u
	return in
}

func laneBRec(t *testing.T, in StageInput, sym string) LaneBRecord {
	t.Helper()
	for _, r := range in.LaneBRecords {
		if r.Symbol == sym {
			return r
		}
	}
	t.Fatalf("no lane B record for %s in %+v", sym, in.LaneBRecords)
	return LaneBRecord{}
}

func laneBCand(t *testing.T, in StageInput, sym string) CandidateB {
	t.Helper()
	for _, c := range in.Day.CandidatesB {
		if c.Symbol == sym {
			return c
		}
	}
	t.Fatalf("no lane B candidate %s", sym)
	return CandidateB{}
}

// laneBAssemble 은 레인 B 조립만 돌림(heldB = 레인 B 보유 종목).
func laneBAssemble(t *testing.T, in *StageInput, mem *discMem, maxCalls int, heldB ...string) (*discSession, error) {
	t.Helper()
	ds := testDiscSession(t, MarketKR, t.TempDir(), maxCalls, mem, discTestAt)
	ds.heldB = heldB
	return ds, assembleLaneB(context.Background(), ds, in)
}

// laneBDocsOf 는 법인 corp 의 「후보 문서」(배당 · 주식 총수 · 감사의견 — 비교 기업은 받지 않는 문서) 호출 수임.
func laneBDocsOf(mem *discMem, corp string) int {
	return mem.calls("alotMatter.json?bsns_year=2025&corp_code="+corp) + mem.calls("stockTotqySttus.json?bsns_year=2025&corp_code="+corp) +
		mem.calls("accnutAdtorNmNdAdtOpinion.json?bsns_year=2025&corp_code="+corp)
}

// TestAssembleLaneBKR 는 레인 B 조립의 기본 모양을 고정함:
// - 삼성(가격 통과 신규 후보): 업종 · 재무 필터 · 상승여력 · 논리 손절 · 배당 달력이 채워짐(결측 없음).
// - KB(가격 탈락 신규 후보): 후보 문서(배당 · 주식 총수 · 감사의견) 호출 0 · 기록 없음 · 공시 필드 nil — 비교 기업 문서(기업개황 · 최신 정기보고서)만 받음(D10 50 · 65).
// - 000100(가격 탈락이지만 레인 B 보유): 문서를 받고 기록에 held(D10 75).
// - 호출 수 나눔: 시장 = corpCode + 목록 1쪽, 보유 = 000100 문서, 비교 기업 = 후보군 셋의 기업개황 · 최신 탐색, 후보 = 삼성 문서 중 비교 기업이 이미 받지 않은 것.
// 같은 날 다시 조립하면(재개 실행) 호출 0 · 같은 기록.
func TestAssembleLaneBKR(t *testing.T) {
	mem := &discMem{resp: laneBResp(laneBDocs(t))}
	world := func() StageInput {
		return laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "105560": laneBAbove(), "000100": laneBAbove()}, "005930", "105560", "000100")
	}
	in := world()
	ds, err := laneBAssemble(t, &in, mem, 1000, "000100")
	if err != nil {
		t.Fatal(err)
	}
	if n := laneBDocsOf(mem, "00688996"); n != 0 {
		t.Errorf("price-screened KB candidate documents: %d calls, want 0 (D10 50)", n)
	}
	// 비교 기업 몫(KB): 기업개황 1 + 최신 탐색 2026 사업(013) · 3분기(013) · 반기(있음) 3.
	if n := mem.calls("corp_code=00688996"); n != 4 {
		t.Errorf("KB calls %d, want 4 (peer company + latest search only): %v", n, mem.seen)
	}
	if slices.ContainsFunc(in.LaneBRecords, func(r LaneBRecord) bool { return r.Symbol == "105560" }) {
		t.Errorf("screened KB has a lane B record")
	}
	if kb := laneBCand(t, in, "105560"); kb.Sector != nil || kb.FilterPass != nil || kb.Upside != nil || kb.LogicStop != nil || kb.DisclosureGap != "" {
		t.Errorf("screened KB got disclosure fields: %+v", kb)
	}
	if n := laneBDocsOf(mem, "00000100"); n != 3 {
		t.Errorf("held 000100 (price-failed) candidate documents %d calls, want 3 (D10 75 — 배당 · 주식 총수 · 감사의견)", n)
	}
	h := laneBRec(t, in, "000100")
	if !h.Held || len(h.Missing) != 0 || h.LogicStop == nil || *h.LogicStop != "" {
		t.Errorf("held 000100 record %+v, want held · complete · logic stop none", h)
	}
	s := laneBRec(t, in, "005930")
	c := laneBCand(t, in, "005930")
	if s.Held || len(s.Missing) != 0 || s.Latest != "2026 Q3" || s.LogicStop == nil || *s.LogicStop != "" || s.CB != nil ||
		s.Dividend == nil || s.Dividend.Status != DivCalStatusUnknown || len(s.Valuation) != 2 {
		t.Fatalf("samsung record %+v", s)
	}
	if c.Sector == nil || *c.Sector != "26" || c.FilterPass == nil || c.Upside == nil || c.LogicStop == nil || *c.LogicStop != "" || c.DisclosureGap != "" {
		t.Fatalf("samsung candidate %+v", c)
	}
	// 상승여력 = 정밀식 원문(유리수)을 1e-6 단위로 내린 10진 문자열.
	up, _ := new(big.Rat).SetString(s.Valuation[0].Upside)
	if want := floorTo(up, ratio("0.000001")).FloatString(6); *c.Upside != want || up.Sign() <= 0 {
		t.Errorf("samsung upside %q, want %q from %s", *c.Upside, want, s.Valuation[0].Upside)
	}
	// FilterPass 는 비교 기업을 넣은 필터 결과와 같음(fin_results 기록).
	if len(in.FinResults) != 2 || in.FinResults[0].Symbol != "005930" || in.FinResults[1].Symbol != "000100" {
		t.Fatalf("fin results %+v", in.FinResults)
	}
	if got := in.FinResults[0].Status != FinStatusExclude; *c.FilterPass != got || in.FinResults[0].Status == FinStatusHold {
		t.Errorf("samsung FilterPass %v vs fin result %s", *c.FilterPass, in.FinResults[0].Status)
	}
	calls := in.LaneBCalls
	// 시장 5(corpCode + 목록 3개월 창 넷 × 1쪽 — W3c-A, 옛 12개월 한 번이면 2), 보유 11(000100: 최신 탐색 2 · 필요 보고서 5 · 기업개황 · 배당 · 주식 총수 · 감사의견),
	// 비교 기업 7(삼성 기업개황 + 최신 탐색 2, KB 4, 000100 은 보유분 캐시로 0), 후보 8(삼성: 필요 보고서 5 · 배당 · 주식 총수 · 감사의견 — 기업개황 · 최신은 비교 기업 몫 캐시).
	if calls == nil || calls.Market != 5 || calls.Held != 11 || calls.Candidates != 8 || calls.Peers != 7 ||
		calls.Market+calls.Held+calls.Peers+calls.Candidates != mem.total() {
		t.Errorf("call split %+v (total %d), want market 5 · held 11 · peers 7 · candidates 8", calls, mem.total())
	}
	if ds.c.dart.calls != mem.total() {
		t.Errorf("session dart calls %d vs transport %d", ds.c.dart.calls, mem.total())
	}
	if err := checkStageInput(in, MarketKR, krDay, stageSignals); err != nil {
		t.Errorf("stage input rejected: %v", err)
	}
	// 재개 실행(같은 날 · 같은 캐시): 호출 0, 같은 기록.
	again := world()
	ds2 := testDiscSession(t, MarketKR, ds.dir, 1000, mem, discTestAt)
	ds2.heldB = []string{"000100"}
	n := mem.total()
	if err := assembleLaneB(context.Background(), ds2, &again); err != nil {
		t.Fatal(err)
	}
	if mem.total() != n || jsonOf(t, again.LaneBRecords) != jsonOf(t, in.LaneBRecords) || jsonOf(t, again.Day.CandidatesB) != jsonOf(t, in.Day.CandidatesB) {
		t.Errorf("rerun from cache: calls %d → %d, records or candidates differ", n, mem.total())
	}
	if again.LaneBCalls == nil || *again.LaneBCalls != (LaneBCalls{}) {
		t.Errorf("rerun call split %+v, want all zero", again.LaneBCalls)
	}
}

// TestAssembleLaneBScreenedNewCandidateZeroCalls 는 경계를 고정함: 후보군 기록이 없어(비교 기업 집합 없음) 가격 탈락 신규 후보의 호출이 말 그대로 0,
// 보유 종목은 같은 가격 탈락이어도 받음. 비교 기업 집합을 모르면 FilterPass nil · peer_set_unconfirmed(빈 표본의 적용 불가 통과로 흘리지 않음).
func TestAssembleLaneBScreenedNewCandidateZeroCalls(t *testing.T) {
	mem := &discMem{resp: laneBResp(laneBDocs(t))}
	in := laneBDay(t, krDay, map[string][]dspec{"105560": laneBAbove(), "000100": laneBAbove()}, "105560", "000100")
	in.Universe = nil
	if _, err := laneBAssemble(t, &in, mem, 1000, "000100"); err != nil {
		t.Fatal(err)
	}
	if n := mem.calls("corp_code=00688996"); n != 0 {
		t.Errorf("price-screened new candidate: %d calls, want 0", n)
	}
	if n := mem.calls("corp_code=00000100"); n == 0 {
		t.Errorf("held price-failed stock got no calls")
	}
	r := laneBRec(t, in, "000100")
	if c := laneBCand(t, in, "000100"); c.FilterPass != nil || !slices.Contains(r.Missing, "peer_set_unconfirmed") || c.DisclosureGap != "" {
		t.Errorf("no universe: FilterPass %v missing %v gap %q, want nil · peer_set_unconfirmed · no gap mark", c.FilterPass, r.Missing, c.DisclosureGap)
	}
	if len(in.LaneBRecords) != 1 || in.LaneBCalls.Peers != 0 || in.LaneBCalls.Candidates != 0 {
		t.Errorf("records %d calls %+v", len(in.LaneBRecords), in.LaneBCalls)
	}
}

// TestLaneBHeldIsLaneBPositionsOnly 는 보유 예외의 집합을 고정함: 그 시장의 계좌 B · B-noavg 열린 포지션만(계좌 A 포지션 · 대기 주문 · 다른 시장 제외).
func TestLaneBHeldIsLaneBPositionsOnly(t *testing.T) {
	prev := NewLedger()
	for i := range prev.Accounts {
		a := &prev.Accounts[i]
		switch a.ID {
		case AccountA:
			a.Positions = []Position{{Market: MarketKR, Symbol: "000001"}}
		case AccountB:
			a.Positions = []Position{{Market: MarketKR, Symbol: "000003"}, {Market: MarketUS, Symbol: "AAA"}}
			a.Orders = []Order{{Market: MarketKR, Symbol: "000002", Side: SideBuy}}
		case AccountBNoAvg:
			a.Positions = []Position{{Market: MarketKR, Symbol: "000004"}, {Market: MarketKR, Symbol: "000003"}}
		}
	}
	if got := laneBHeld(prev, MarketKR); !slices.Equal(got, []string{"000003", "000004"}) {
		t.Errorf("lane B held %v, want [000003 000004]", got)
	}
	if got := heldSymbols(prev, MarketKR); !slices.Equal(got, []string{"000001", "000002", "000003", "000004"}) {
		t.Errorf("control: heldSymbols %v — the two sets must differ", got)
	}
}

// TestSupplierLaneBHeldAndKRDaily 는 공급자 배관을 고정함: 세션 heldB = 레인 B 보유만, 후보군 밖 레인 B 보유 종목이 CandidatesB 에 붙음(계좌 A 보유는 안 붙음),
// KR 신호 단계 종목 일봉은 520봉 · 3쪽(700봉 이력에서 520개 — 2쪽이면 쪽 상한으로 판정 불가), 체결 단계는 250봉 그대로.
func TestSupplierLaneBHeldAndKRDaily(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	w.f.series[officialStockKey("000030", "1d")] = officialDailySeries("KRW", runFirstDaily.AddDate(0, 0, -400), 720)
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	spy := &laneBHeldSpy{}
	s.disc, s.ds = spy, &discSession{}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "000020"}}
	prev.Accounts[1].Orders = []Order{{Market: MarketKR, Symbol: "000030", Side: SideBuy}}
	prev.Accounts[2].Positions = []Position{{Market: MarketKR, Symbol: "000040"}}
	sig, err := s.supply(prev, day, stageSignals)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(spy.heldB, []string{"000040"}) {
		t.Errorf("session heldB %v, want [000040]", spy.heldB)
	}
	var syms []string
	for _, c := range sig.Day.CandidatesB {
		syms = append(syms, c.Symbol)
	}
	if !slices.Contains(syms, "000040") || slices.Contains(syms, "000020") || slices.Index(syms, "000040") != len(syms)-1 {
		t.Errorf("lane B candidates %v, want held-B 000040 appended last and account-A 000020 absent", syms)
	}
	// 기대값은 상수가 아니라 숫자로 적음 — 상수를 바꾸는 변이(D01)가 기대값까지 바꿔 통과하지 않게.
	if n := len(sig.Day.Daily["000030"]); n != 520 {
		t.Errorf("KR signals daily bars %d, want 520", n)
	}
	fills, err := s.supply(prev, day, StageFills)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(fills.Day.Daily["000030"]); n != 250 {
		t.Errorf("fills daily bars %d, want 250", n)
	}
}

type laneBHeldSpy struct{ heldB []string }

func (h *laneBHeldSpy) Assemble(_ context.Context, ds *discSession, _ *StageInput) error {
	h.heldB = slices.Clone(ds.heldB)
	return nil
}
func (*laneBHeldSpy) Lanes() (bool, bool) { return true, true }

// TestAssembleLaneBPeerQueryFailed 는 비교 기업 실패가 목록에서 빠지지 않고 QueryFailed 로 넘어감을 고정함(D10 65):
// 법인코드 없음 · 기업개황 없음 → 업종 "", 업종을 안 뒤 재무 해석 실패 → 그 업종 코드 유지, 정기보고서 없음은 실패 아님(값 없는 비교 기업).
// 일시 실패(5xx)는 단계 오류.
func TestAssembleLaneBPeerQueryFailed(t *testing.T) {
	ctx := context.Background()
	docs := laneBDocs(t)
	ids := map[string]string{"005930": "00126380", "000100": "00000100", "000200": "00000200"}
	docs.docs["fnltt 00000100 2026 11014"] = []byte("not json")
	delete(docs.docs, "company 00000200")
	mem := &discMem{resp: laneBResp(docs)}
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, mem, discTestAt)
	for _, c := range []struct {
		sym  string
		want FinPeer
	}{
		{"999999", FinPeer{Symbol: "999999", QueryFailed: true}},
		{"000200", FinPeer{Symbol: "000200", QueryFailed: true}},
		{"000100", FinPeer{Symbol: "000100", IndustryCode: "26410", QueryFailed: true}},
	} {
		got, err := laneBPeer(ctx, ds, ids, c.sym, krDay)
		if err != nil || jsonOf(t, got) != jsonOf(t, c.want) {
			t.Errorf("%s: %+v %v, want %+v", c.sym, got, err, c.want)
		}
	}
	ok, err := laneBPeer(ctx, ds, ids, "005930", krDay)
	if err != nil || ok.QueryFailed || ok.IndustryCode != "26410" || ok.TotalEquity == nil || ok.TotalLiabilities == nil {
		t.Errorf("samsung peer %+v %v", ok, err)
	}
	// 정기보고서가 없는 기업: 실패가 아니라 값 없는 비교 기업(평균에서 skipped).
	empty := laneBDocs(t)
	for k := range empty.docs {
		if strings.HasPrefix(k, "fnltt 00000200") {
			delete(empty.docs, k)
		}
	}
	got, err := laneBPeer(ctx, testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(empty)}, discTestAt), ids, "000200", krDay)
	if err != nil || got.QueryFailed || got.IndustryCode != "26410" || got.TotalLiabilities != nil {
		t.Errorf("no periodic report peer %+v %v", got, err)
	}
	// 일시 실패는 오류(단계 미기록).
	hot := laneBDocs(t)
	hot.status["company 00126380"] = http.StatusBadGateway
	if _, err := laneBPeer(ctx, testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(hot)}, discTestAt), ids, "005930", krDay); err == nil {
		t.Errorf("5xx peer company accepted")
	}
	// 조립 안에서: 실패한 비교 기업이 같은 중분류에 있으면 삼성 필터는 보류(FilterPass nil · fin_filter_hold) — 빠졌다면 표본이 줄어 판정이 났을 것.
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000); err != nil {
		t.Fatal(err)
	}
	if len(in.FinResults) == 0 {
		t.Fatalf("no fin results recorded")
	}
	// 업종 평균 검사가 보류(peer 조회 실패)이고, 종합은 그 보류가 있어도 확정된 제외가 이김 — FilterPass 는 종합을 따름.
	if !slices.ContainsFunc(in.FinResults[0].Checks, func(c FinCheck) bool {
		return c.Check == FinCheckDebtIndustry && c.Status == FinStatusHold && c.Reason == FinReasonPeerQueryFailed
	}) {
		t.Errorf("fin result lacks the peer-query-failed hold: %+v", in.FinResults[0].Checks)
	}
	c, r := laneBCand(t, in, "005930"), laneBRec(t, in, "005930")
	switch in.FinResults[0].Status {
	case FinStatusExclude:
		if c.FilterPass == nil || *c.FilterPass {
			t.Errorf("excluded samsung FilterPass %v", c.FilterPass)
		}
	default:
		if c.FilterPass != nil || !slices.Contains(r.Missing, "fin_filter_hold") {
			t.Errorf("held-back samsung FilterPass %v missing %v", c.FilterPass, r.Missing)
		}
	}
}

// TestAssembleLaneBBackfillZeroCalls 는 메우기 단계(ds.backfill)가 공시 실호출 0 이고 캐시에 없는 시장 전체 문서 때문에 받을 종목 전원이
// backfill_no_original 결측 · 표지가 됨(단계는 씀)을 고정함(D10 72).
func TestAssembleLaneBBackfillZeroCalls(t *testing.T) {
	mem := &discMem{resp: laneBResp(laneBDocs(t))}
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, mem, discTestAt)
	ds.heldB, ds.backfill = []string{"000100"}, true
	if err := assembleLaneB(context.Background(), ds, &in); err != nil {
		t.Fatalf("backfill dropped the stage: %v", err)
	}
	if mem.total() != 0 {
		t.Errorf("backfill made %d calls, want 0", mem.total())
	}
	for _, sym := range []string{"005930", "000100"} {
		r, c := laneBRec(t, in, sym), laneBCand(t, in, sym)
		if len(r.Missing) != 1 || !discBackfillMiss(r.Missing[0]) || c.DisclosureGap != disclosureGapBackfill || c.LogicStop != nil || c.FilterPass != nil {
			t.Errorf("%s: record %+v candidate %+v, want backfill_no_original only", sym, r, c)
		}
	}
}

// TestAssembleLaneBLimitDefersCandidatesNotHeld 는 한도(D10 72 「보유 종목 먼저」)를 고정함: 상한을 시장 문서 + 보유 몫 + 비교 기업 몫에 딱 맞추면
// 보유 000100 은 판정되고 신규 후보 삼성은 비교 기업이 받은 문서 뒤 다음 문서에서 상한 → 통째로 refresh_deferred(단계는 씀).
func TestAssembleLaneBLimitDefersCandidatesNotHeld(t *testing.T) {
	mem := &discMem{resp: laneBResp(laneBDocs(t))}
	full := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	if _, err := laneBAssemble(t, &full, mem, 1000, "000100"); err != nil {
		t.Fatal(err)
	}
	c := full.LaneBCalls
	mem = &discMem{resp: laneBResp(laneBDocs(t))}
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	if _, err := laneBAssemble(t, &in, mem, c.Market+c.Held+c.Peers, "000100"); err != nil {
		t.Fatalf("limit dropped the stage: %v", err)
	}
	if r := laneBRec(t, in, "000100"); len(r.Missing) != 0 || r.LogicStop == nil {
		t.Errorf("held 000100 %+v, want judged first", r)
	}
	r, cand := laneBRec(t, in, "005930"), laneBCand(t, in, "005930")
	if !slices.Equal(r.Missing, []string{disclosureGapDeferred}) || cand.DisclosureGap != disclosureGapDeferred || cand.LogicStop != nil || cand.Upside != nil || cand.FilterPass != nil {
		t.Errorf("samsung record %+v candidate %+v, want refresh_deferred only", r, cand)
	}
	if err := checkStageInput(in, MarketKR, krDay, stageSignals); err != nil {
		t.Errorf("stage with refresh_deferred rejected: %v", err)
	}
}

// TestAssembleLaneBFormatErrorIsolated 는 문서 하나의 응답 형식 오류(비 JSON)가 그 종목만 결측(response_format_error 표지)으로 두고 단계를 계속함을 고정함(D10 71).
// 시장 전체 문서(공시 목록)의 결정적 실패는 단계 오류(corpCode 와 같은 규칙).
func TestAssembleLaneBFormatErrorIsolated(t *testing.T) {
	// 삼성 배당 · 000100 주식 총수 · 000200 발행결정 상세가 각각 비 JSON — 각자 그 문서만 결측, 나머지는 판정.
	docs := laneBDocs(t)
	docs.docs["alot 00126380 2025"] = []byte("<html>busy</html>")
	docs.docs["shares 00000100 2025"] = []byte("<html>busy</html>")
	docs.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00000200", "000200", laneBCBName, "20260601000001"})
	docs.docs["cvbd 00000200"] = []byte("<html>busy</html>")
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove(), "000200": laneBBase(300)}, "005930", "000100", "000200")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000, "000100"); err != nil {
		t.Fatalf("format error dropped the stage: %v", err)
	}
	for sym, want := range map[string]string{"005930": "alot_not_json", "000100": "shares_not_json", "000200": "cvbd_not_json"} {
		r, c := laneBRec(t, in, sym), laneBCand(t, in, sym)
		if !slices.Contains(r.Missing, want) || c.DisclosureGap != disclosureGapResponseFormat {
			t.Errorf("%s record %+v gap %q, want %s · response_format_error", sym, r, c.DisclosureGap, want)
		}
		for _, other := range []string{"alot_not_json", "shares_not_json", "cvbd_not_json"} {
			if other != want && slices.Contains(r.Missing, other) {
				t.Errorf("%s caught another stock's bad document %s", sym, other)
			}
		}
	}
	if r := laneBRec(t, in, "000200"); r.LogicStop != nil {
		t.Errorf("000200 with an unreadable CB detail: logic stop %q, want undecided", *r.LogicStop)
	}
	if r := laneBRec(t, in, "000100"); r.LogicStop == nil || *r.LogicStop != "" {
		t.Errorf("000100 logic stop should not depend on the shares document: %+v", r)
	}
	bad := laneBDocs(t)
	bad.docs["list 1"] = []byte(`{"status":"000","message":"정상"}`)
	in = laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300)}, "005930")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(bad)}, 1000); err == nil || !strings.Contains(err.Error(), "cblist") {
		t.Errorf("malformed market-wide list: %v, want a stage error naming cblist", err)
	}
}

// laneBCvbd 는 합성 발행결정 상세 본문임(회사 하나, 행 = {접수번호, 권면총액 원문}).
func laneBCvbd(t *testing.T, corp string, rows ...[2]string) []byte {
	t.Helper()
	list := []map[string]string{}
	for _, r := range rows {
		list = append(list, map[string]string{"rcept_no": r[0], "corp_cls": "Y", "corp_code": corp, "corp_name": "n", "bddd": "2026년 05월 19일", "bd_tm": "1", "bd_fta": r[1],
			"ovis_fta": "-", "ovis_fta_crn": "-", "ovis_ster": "-"})
	}
	b, err := json.Marshal(map[string]any{"status": "000", "message": "정상", "list": list})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestAssembleLaneBLogicStopFromDocuments 는 조립이 문서에서 논리 손절(v6, D10 82)을 정함을 고정함:
//   - 삼성: 목록에 12개월 안 발행결정 → 상세를 받아 건별 권면총액 ÷ 자본총계 ≥ 30% → 사유 · 비율 · 접수번호 기록.
//   - 000200: 목록에 「전환사채」 를 포함하지만 같지 않은 이름만 → 상세 조회(013) → 그 보류 행의 상세가 없어 판정 불가 · cvbd_held_unconfirmed
//     (r1e5 — 사람 회신 2026-12-15 4번 · D10 128 (라): 보류 행은 자기 접수번호의 상세가 와야 확인됨. 그 전에는 「사유 없음」 으로 통과했음).
//   - 000100(보유, 관측가가 적정가 위): 상승여력 ≤ 0 은 사유가 아님 → 논리 손절 "" + upside_nonpositive 기록, 목록에 없어 상세 호출 0.
//   - 777777(보유, 법인코드 없음): 판정 불가(nil).
//   - 같은 목록에서 상세가 비면(cvbd 013) 판정 불가 · cvbd_unmatched, 비율 30% 미만이면 사유 없음(비율은 기록).
func TestAssembleLaneBLogicStopFromDocuments(t *testing.T) {
	high := laneBBase(300)
	high[299] = dspec{"99000000", "99000000", "99000000", "99000000", "1000"}
	world := func() StageInput {
		return laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": high, "000200": laneBBase(300), "777777": laneBBase(300)}, "005930", "000100", "000200", "777777")
	}
	docs := func(samsungCvbd []byte) dartDocs {
		d := laneBDocs(t)
		d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00126380", "005930", "[기재정정]" + laneBCBName, "20260520000002"},
			[4]string{"00000200", "000200", "주요사항보고서(전환사채권발행결정 철회)", "20261020000001"})
		if samsungCvbd != nil {
			d.docs["cvbd 00126380"] = samsungCvbd
		}
		return d
	}
	mem := &discMem{resp: laneBResp(docs(laneBCvbd(t, "00126380", [2]string{"20260520000002", "999,999,999,999,999"})))}
	in := world()
	if _, err := laneBAssemble(t, &in, mem, 1000, "000100", "777777"); err != nil {
		t.Fatal(err)
	}
	r := laneBRec(t, in, "005930")
	if r.LogicStop == nil || *r.LogicStop != LogicStopConvertibleBond || r.LogicStopFiling != "20260520000002" || r.LogicStopRatio == "" || len(r.CB) != 1 || r.CB[0].Ratio != r.LogicStopRatio {
		t.Fatalf("samsung with a large CB decision: %+v", r) // 실패 뒤 멈춤 — 계속 가면 빈 비율로 ratio 가 panic 해 뒤 시험까지 막음
	}
	if ratio(r.LogicStopRatio).Cmp(logicStopCBRatioMin) < 0 {
		t.Errorf("recorded ratio %s below the threshold", r.LogicStopRatio)
	}
	if r := laneBRec(t, in, "000200"); r.LogicStop != nil || !slices.Contains(r.Missing, "cvbd_held_unconfirmed") || mem.calls("cvbdIsDecsn.json?bgn_de=20251116&corp_code=00000200&end_de=20261116") != 1 {
		t.Errorf("000200 with an ambiguous list name and no detail: %+v, want undecided with cvbd_held_unconfirmed (cvbd calls %d)", r, mem.calls("cvbdIsDecsn.json?bgn_de=20251116&corp_code=00000200"))
	}
	h := laneBRec(t, in, "000100")
	if h.LogicStop == nil || *h.LogicStop != "" || h.UpsideNonPositive == "" || ratio(h.UpsideNonPositive).Sign() > 0 || mem.calls("corp_code=00000100&end_de") != 0 {
		t.Errorf("held 000100 above fair value: %+v, want no reason · upside_nonpositive recorded · no cvbd call", h)
	}
	if r := laneBRec(t, in, "777777"); r.LogicStop != nil || !slices.Contains(r.Missing, "corp_code_absent") || !r.Held {
		t.Errorf("held stock without corp code: %+v", r)
	}
	if n := mem.calls("cvbdIsDecsn.json"); n != 2 {
		t.Errorf("cvbd calls %d, want 2 (only the listed samsung and the ambiguous 000200)", n)
	}
	// 상승여력 ≤ 0 보유 종목은 매도 주문을 만들지 않음 — 계좌 B 가 000100 을 들고 그날 신호 단계를 돌림(분할 매도 단계 · 손절선이 안 닿게 평단 · 진입 ATR 을 둠).
	pos := humanPos("6474")
	pos.EntryATR = "1000000"
	pos.Symbol, pos.AvgPrice, pos.EntryPrice, pos.LastLegPrice, pos.LastBuyPrice = "000100", "99000000.0000", "99000000", "99000000", "99000000"
	s, _ := stopLine(MarketKR, ratio(pos.EntryPrice), mustATR(pos.EntryATR))
	pos.StopPrice = fmtPrice(MarketKR, s)
	prev := NewLedger()
	prev.Progress[MarketKR] = MarketProgress{Date: krDay, Stage: StageFills}
	prev.Accounts[1].Positions = []Position{pos}
	l, _, err := SignalPhase(prev, in.Day)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range l.Accounts {
		for _, o := range a.Orders {
			if o.Symbol == "000100" && o.Side == SideSell {
				t.Errorf("sell order for a held stock whose upside is ≤ 0: %+v", o)
			}
		}
	}
	// 상세가 비면(013) 판정 불가.
	mem = &discMem{resp: laneBResp(docs(nil))}
	in = world()
	if _, err := laneBAssemble(t, &in, mem, 1000, "000100", "777777"); err != nil {
		t.Fatal(err)
	}
	if r := laneBRec(t, in, "005930"); r.LogicStop != nil || !slices.Contains(r.Missing, "cvbd_unmatched") {
		t.Errorf("listed decision without detail: %+v, want undecided · cvbd_unmatched", r)
	}
	// 작은 발행결정은 사유 없음, 비율은 기록. 단계 날짜 뒤 접수된 큰 건(정정본 등)은 미래 정보라 쓰지 않음.
	mem = &discMem{resp: laneBResp(docs(laneBCvbd(t, "00126380", [2]string{"20260520000002", "1,000"}, [2]string{"20261201000009", "999,999,999,999,999"})))}
	in = world()
	if _, err := laneBAssemble(t, &in, mem, 1000, "000100", "777777"); err != nil {
		t.Fatal(err)
	}
	if r := laneBRec(t, in, "005930"); r.LogicStop == nil || *r.LogicStop != "" || len(r.CB) != 1 || r.CB[0].Ratio == "" {
		t.Errorf("small CB decision: %+v, want no reason with the ratio recorded", r)
	}
}

// TestLaneBNeedsWithinScoreNeeds 는 레인 B 필터 · 적정가가 읽는 보고서가 채점이 받는 보고서(scoreNeededReports) 안에 듦을 고정함 —
// 레인 B 가 같은 묶음(loadKRPeriodic)을 쓰므로 밖으로 나가면 레인 B 쪽만 조용히 결측이 됨. 보고서 없이 두 함수를 돌려 결측 이름표를 모음.
func TestLaneBNeedsWithinScoreNeeds(t *testing.T) {
	for q := 1; q <= 4; q++ {
		have := map[string]bool{}
		for _, n := range scoreNeededReports(2026, q) {
			have[fmt.Sprintf("%d/%s", n.year, n.kind)] = true
		}
		var labels []string
		fin, err := FinEvaluate(FinInput{Symbol: "X", AsOf: "2026-11-16", LatestFiscalYear: 2026, LatestQuarter: q, ConvertibleBondChecked: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range fin.Checks {
			labels = append(labels, c.Missing...)
		}
		shares := ValFact{Value: "1", FilingID: "20260101000001"}
		vals, err := ValEvaluate(ValInput{Symbol: "X", LatestFiscalYear: 2026, LatestQuarter: q, Shares: &shares, ObservedPrice: "1"})
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range vals {
			labels = append(labels, v.Missing...)
		}
		// 논리 손절 ①: 최신 분기 단독 값이 음수인 보고서만 주면 직전 4분기 합을 읽으러 가서 그 결측 이름표가 나옴(짧게 끊기지 않게).
		neg, zero := "-1", "0"
		lsIn := []ValReport{{FiscalYear: 2026, Kind: valKindOf(q), FilingID: "20261116000001", OperatingIncome: &neg}}
		if q > 1 {
			lsIn = append(lsIn, ValReport{FiscalYear: 2026, Kind: valKindOf(q - 1), FilingID: "20261116000002", OperatingIncome: &zero})
		}
		ls, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: q, Reports: lsIn, CBChecked: true, Audit: lsAuditPass})
		if err != nil || ls.Reason != nil || len(ls.Missing) == 0 {
			t.Fatalf("q%d: logic stop probe %s %v missing %v — the prior four quarters were not read", q, ls, err, ls.Missing)
		}
		labels = append(labels, ls.Missing...)
		reports := 0
		for _, l := range labels {
			head, _, _ := strings.Cut(l, " ")
			if !strings.Contains(head, "/") {
				continue
			}
			reports++
			if !have[head] {
				t.Errorf("q%d: lane B reads %q outside scoreNeededReports %v", q, l, scoreNeededReports(2026, q))
			}
		}
		if reports == 0 {
			t.Fatalf("q%d: no report labels collected — the containment check is vacuous", q)
		}
	}
}
