package main

// l1_assemble_test.go 는 L1 로트(tasks 3.28)의 레인 A 논리 손절 조립 시험임(assemble_lanea_logic.go).
// 입력은 메모리 전송 · 고정 시계 · 합성 본문뿐(실호출 0). KR 은 레인 B 시험의 합성 응답표(laneBDocs — 000100 · 000200 은 법인 · 종목 코드만 바꾼 합성 기업)를
// 재사용하고 000300 · 000400 을 같은 방식으로 더함. 비적정 감사의견 · 접수번호 · US 티커 · CIK · 접수번호 · 금액은 전부 지어낸 값임.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// l1FakeAuditFiling 은 합성 비적정 감사의견의 지어낸 접수번호임(앞 8자리 = 접수일 2026-03-10, 단계 날짜 전).
const l1FakeAuditFiling = "20260310000001"

// l1KRDocs 는 레인 B 합성 응답표에 000300 · 000400 을 더하고 000200 의 감사의견을 합성 비적정(의견거절)으로 바꾼 것임.
func l1KRDocs(t *testing.T) dartDocs {
	t.Helper()
	d := laneBDocs(t)
	d.docs["corpcode"] = laneBCorpZip(t, [2]string{"00000100", "000100"},
		[2]string{"00000200", "000200"}, [2]string{"00000300", "000300"}, [2]string{"00000400", "000400"})
	for k, v := range d.docs {
		if strings.Contains(k, "00000100") {
			d.docs[strings.ReplaceAll(k, "00000100", "00000400")] = []byte(strings.ReplaceAll(strings.ReplaceAll(string(v),
				`"corp_code":"00000100"`, `"corp_code":"00000400"`), `"stock_code":"000100"`, `"stock_code":"000400"`))
		}
	}
	d.docs["audit 00000200 2025"] = w3caAuditBody(t, "00000200", l1FakeAuditFiling, "제10기(당기)", "의견거절")
	return d
}

// l1KRWorld 는 krDay KR 신호 단계 입력임: 000100(가격 통과 · 비보유) · 000200(가격 탈락 · 보유) · 000300(가격 탈락 · 비보유) — 후보군,
// 000400(가격 통과 · 보유 · 후보군 밖 — 공급자가 뒤에 붙인 모양, 시가총액 없음).
func l1KRWorld(t *testing.T) StageInput {
	t.Helper()
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	day := laneADay(t, MarketKR, krDay, map[string][]dspec{"000100": laneAPullback(260), "000200": noDip, "000300": noDip, "000400": laneAPullback(260)},
		"000100", "000200", "000300")
	day.CandidatesA = append(day.CandidatesA, CandidateA{Symbol: "000400"})
	u := UniverseRecord{Status: universeStatusOK, Built: krDay, Members: []UniverseMember{{Symbol: "000100", SharesOutstanding: "1"},
		{Symbol: "000200", SharesOutstanding: "1"}, {Symbol: "000300", SharesOutstanding: "1"}}}
	return StageInput{Stage: stageSignals, Day: day, Universe: &u}
}

// l1Assemble 는 생산 조립기(laneABDisc — 레인 A 논리 손절 · 점수 · 레인 B)를 돌림. heldA = 계좌 A 보유 종목.
func l1Assemble(t *testing.T, in *StageInput, mem *discMem, maxCalls int, heldA ...string) error {
	t.Helper()
	ds := testDiscSession(t, in.Day.Market, t.TempDir(), maxCalls, mem, discTestAt)
	ds.held, ds.heldA = heldA, heldA
	return (laneABDisc{}).Assemble(context.Background(), ds, in)
}

func l1Rec(t *testing.T, in StageInput, sym string) LaneALogicRecord {
	t.Helper()
	for _, r := range in.LaneALogic {
		if r.Symbol == sym {
			return r
		}
	}
	t.Fatalf("no lane A logic record for %s in %+v", sym, in.LaneALogic)
	return LaneALogicRecord{}
}

func l1StopText(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%q", *p)
}

// TestL1AssembleKRHeldAndScreen 는 KR 조립을 고정함(D10 113 (a) · D10 50):
//   - 000200(보유 · 가격 탈락): 논리 손절 문서를 받음 — 합성 비적정 → audit_nonclean · 근거 접수번호 · 감사의견 기록.
//   - 000400(보유 · 후보군 밖 · 가격 통과): 논리 손절 문서만 받음(사유 없음) — 점수 기록 없음.
//   - 000100(가격 통과 · 비보유): 사유 없음 + 점수 기록.
//   - 000300(가격 탈락 · 비보유): 공시 호출 0 · 기록 없음 · 입력 nil.
//
// 기록 순서는 후보 순서, 받는 순서는 보유 먼저. 단계 표지(lane_a_logic_stop)가 켜짐.
func TestL1AssembleKRHeldAndScreen(t *testing.T) {
	in := l1KRWorld(t)
	mem := &discMem{resp: laneBResp(l1KRDocs(t))}
	if err := l1Assemble(t, &in, mem, 1000, "000200", "000400"); err != nil {
		t.Fatal(err)
	}
	if !in.Day.LaneALogicStop {
		t.Fatal("stage flag lane_a_logic_stop off after lane A assembly")
	}
	var order []string
	for _, r := range in.LaneALogic {
		order = append(order, r.Symbol)
	}
	if !slices.Equal(order, []string{"000100", "000200", "000400"}) {
		t.Fatalf("records %v, want 000100 000200 000400 (candidate order, no 000300)", order)
	}
	h := l1Rec(t, in, "000200")
	if !h.Held || h.LogicStop == nil || *h.LogicStop != LogicStopAuditNonClean || h.LogicStopFiling != l1FakeAuditFiling || h.Audit == nil ||
		h.Audit.Outcome != string(DartAuditNonClean) || h.Audit.FilingID != l1FakeAuditFiling || len(h.NotJudged) != 0 {
		t.Errorf("held price-screened 000200 %+v, want audit_nonclean with filing %s", h, l1FakeAuditFiling)
	}
	if c := candOf(t, in, "000200"); c.LogicStop == nil || *c.LogicStop != LogicStopAuditNonClean {
		t.Errorf("000200 candidate logic stop %s, want audit_nonclean", l1StopText(c.LogicStop))
	}
	o := l1Rec(t, in, "000400")
	if !o.Held || o.LogicStop == nil || *o.LogicStop != "" || len(o.Missing) != 0 || o.Latest != "2026 Q3" {
		t.Errorf("held out-of-universe 000400 %+v, want no reason, latest 2026 Q3", o)
	}
	if slices.ContainsFunc(in.LaneAScores, func(r LaneAScore) bool { return r.Symbol == "000400" || r.Symbol == "000200" }) {
		t.Errorf("score records %+v, want none for held-only symbols", in.LaneAScores)
	}
	n := l1Rec(t, in, "000100")
	if n.Held || n.LogicStop == nil || *n.LogicStop != "" || len(n.Missing) != 0 {
		t.Errorf("new candidate 000100 %+v, want no reason", n)
	}
	if s := scoreOf(t, in, "000100"); s.Latest != "2026 Q3" {
		t.Errorf("000100 score %+v", s)
	}
	if c := candOf(t, in, "000300"); c.LogicStop != nil || mem.calls("corp_code=00000300") != 0 {
		t.Errorf("price-screened 000300: logic stop %s, calls %d — want nil and 0 (D10 50)", l1StopText(c.LogicStop), mem.calls("corp_code=00000300"))
	}
	first := func(corp string) int {
		return slices.IndexFunc(mem.seen, func(s string) bool { return strings.Contains(s, "corp_code="+corp) })
	}
	if f1, f2, f4 := first("00000100"), first("00000200"), first("00000400"); f2 < 0 || f4 < 0 || f1 < f2 || f1 < f4 {
		t.Errorf("fetch order: first 000100 call %d, 000200 %d, 000400 %d — want held first", f1, f2, f4)
	}
}

// TestL1AssembleKRCallsPerCandidate 는 KR 가격 통과 후보 하나당 늘어난 호출 수를 잼(브리프 시험 7):
// 같은 세계(000100 하나, 보유 0)를 점수만(laneADisc) 돌린 호출 수와 생산 조립기(논리 손절 + 점수)의 호출 수 차이.
// 손 유도: 단계마다 전환사채 목록 4(12개월을 3개월 이하 창 넷으로 — 레인 B 와 같은 문서 · 캐시), 후보마다 주식 총수 1 · 감사의견 1(laneBLoad 재사용 —
// 주식 총수는 논리 손절이 쓰지 않는 문서임, 보고에 적음), 목록에 그 종목 발행결정이 없으면 상세 0. 정기보고서 · 기업개황 · 배당은 캐시라 0.
func TestL1AssembleKRCallsPerCandidate(t *testing.T) {
	world := func() StageInput {
		in := l1KRWorld(t)
		in.Day.CandidatesA = in.Day.CandidatesA[:1]
		return in
	}
	base := world()
	memA := &discMem{resp: laneBResp(l1KRDocs(t))}
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 1000, memA, discTestAt), &base); err != nil {
		t.Fatal(err)
	}
	in := world()
	memL := &discMem{resp: laneBResp(l1KRDocs(t))}
	if err := l1Assemble(t, &in, memL, 1000); err != nil {
		t.Fatal(err)
	}
	extra := memL.total() - memA.total()
	list, shares, audit, cvbd := memL.calls("/api/list.json"), memL.calls("stockTotqySttus.json"), memL.calls("accnutAdtorNmNdAdtOpinion.json"), memL.calls("cvbdIsDecsn.json")
	t.Logf("score only %d calls, with logic stop %d (+%d): list %d shares %d audit %d cvbd %d", memA.total(), memL.total(), extra, list, shares, audit, cvbd)
	if extra != 6 || list != 4 || shares != 1 || audit != 1 || cvbd != 0 {
		t.Errorf("extra calls %d (list %d shares %d audit %d cvbd %d), want 6 = 4 + 1 + 1 + 0", extra, list, shares, audit, cvbd)
	}
	if jsonOf(t, in.LaneAScores) != jsonOf(t, base.LaneAScores) {
		t.Errorf("score records differ with the logic stop assembly:\n%s\n%s", jsonOf(t, in.LaneAScores), jsonOf(t, base.LaneAScores))
	}
}

// TestL1AssembleKRLimitDefersAll 는 공시 한도 날(시장 전체 문서에서 한도)이면 단계는 쓰고 대상 전원이 refresh_deferred 판정 불가임을 고정함(D10 72 —
// 매도 없음 · 신규 매수 멈춤). 한도 1 = corpCode 하나로 다 씀.
func TestL1AssembleKRLimitDefersAll(t *testing.T) {
	in := l1KRWorld(t)
	if err := l1Assemble(t, &in, &discMem{resp: laneBResp(l1KRDocs(t))}, 1, "000200", "000400"); err != nil {
		t.Fatalf("limit dropped the stage: %v", err)
	}
	for _, sym := range []string{"000100", "000200", "000400"} {
		if r := l1Rec(t, in, sym); r.LogicStop != nil || !slices.Equal(r.Missing, []string{disclosureGapDeferred}) {
			t.Errorf("%s after a limit: %+v, want undecided refresh_deferred only", sym, r)
		}
	}
	if !in.Day.LaneALogicStop {
		t.Error("stage flag off on a limit day")
	}
}

// TestL1AssembleKRLimitSweep 는 한도가 어느 호출에서 걸려도(시장 전체 문서 · 종목 문서 중간) 단계를 쓰고, 기록마다 「한도 없는 날과 같음」 또는
// 「판정 불가 refresh_deferred 하나」 임을 고정함(D10 72 — 일부만 받은 종목을 부분 문서로 판정하지 않음 · 사유 없음으로 바꾸지 않음).
// 변이 A07(종목 한도 → 단계 오류) · K02(종목 한도 → 사유 없음)가 TestL1AssembleKRLimitDefersAll(한도 1 = 시장 전체 문서)에 안 잡혀 더함.
func TestL1AssembleKRLimitSweep(t *testing.T) {
	full := l1KRWorld(t)
	if err := l1Assemble(t, &full, &discMem{resp: laneBResp(l1KRDocs(t))}, 1000, "000200", "000400"); err != nil {
		t.Fatal(err)
	}
	mixed := 0 // 한 단계 안에 판정된 종목과 refresh_deferred 종목이 섞인 한도 수 = 종목 문서 중간에서 걸린 한도
	for limit := 1; limit <= 40; limit++ {
		in := l1KRWorld(t)
		if err := l1Assemble(t, &in, &discMem{resp: laneBResp(l1KRDocs(t))}, limit, "000200", "000400"); err != nil {
			t.Fatalf("limit %d dropped the stage: %v", limit, err)
		}
		same, deferred := 0, 0
		for _, want := range full.LaneALogic {
			got := l1Rec(t, in, want.Symbol)
			switch {
			case jsonOf(t, got) == jsonOf(t, want):
				same++
			case got.LogicStop == nil && slices.Equal(got.Missing, []string{disclosureGapDeferred}) && got.Held == want.Held:
				deferred++
			default:
				t.Errorf("limit %d %s: %s, want the unlimited record or undecided refresh_deferred", limit, want.Symbol, jsonOf(t, got))
			}
		}
		if same > 0 && deferred > 0 {
			mixed++
		}
	}
	// 표본이 비지 않음: 종목 문서 중간의 한도가 실제로 한 번 이상 생김(안 생기면 이 시험은 시장 전체 한도만 잼).
	if mixed == 0 {
		t.Error("sweep never hit a per-symbol limit (no stage mixes judged and refresh_deferred records) — widen the range")
	}
}

// TestL1AssembleKRNoPeriodicReport 는 정기보고서를 하나도 못 받은 보유 종목이 「사유 없음」 이 아니라 판정 불가(logic_stop_undecided)임을 고정함 —
// 매도 없음 · 신규 매수 멈춤 쪽(변이 K01). 000400 의 합성 문서를 법인코드 표 밖에서 전부 지움(공시 없음 응답).
func TestL1AssembleKRNoPeriodicReport(t *testing.T) {
	docs := l1KRDocs(t)
	for k := range docs.docs {
		if strings.Contains(k, "00000400") {
			delete(docs.docs, k)
		}
	}
	in := l1KRWorld(t)
	if err := l1Assemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000, "000200", "000400"); err != nil {
		t.Fatal(err)
	}
	if r := l1Rec(t, in, "000400"); r.LogicStop != nil || !slices.Contains(r.Missing, "logic_stop_undecided") || !r.Held {
		t.Errorf("000400 without periodic reports %s, want undecided logic_stop_undecided", jsonOf(t, r))
	}
	if c := candOf(t, in, "000400"); c.LogicStop != nil {
		t.Errorf("000400 candidate logic stop %s, want nil", l1StopText(c.LogicStop))
	}
}

// l1HeldSpy 는 공급자가 세션에 넘긴 계좌 A 보유 종목을 잡고, 그 종목의 레인 A 논리 손절 기록을 refresh_deferred 로 남기는 조립기임.
type l1HeldSpy struct{ heldA []string }

func (h *l1HeldSpy) Assemble(_ context.Context, ds *discSession, in *StageInput) error {
	h.heldA = slices.Clone(ds.heldA)
	for _, sym := range ds.heldA {
		in.LaneALogic = append(in.LaneALogic, LaneALogicRecord{Symbol: sym, Held: true, Missing: []string{disclosureGapDeferred}})
	}
	return nil
}
func (*l1HeldSpy) Lanes() (bool, bool) { return true, true }

// TestL1SupplierPassesHeldA 는 공급자 배관을 고정함: 세션 heldA = 그 시장 계좌 A 보유만(정렬 · 레인 B 보유 · 다른 시장 제외, 변이 A04),
// 레인 A 논리 손절 기록에만 있는 refresh_deferred 종목도 stdout 「공시 갱신 못 함」 줄에 실림(변이 A11 — 점수 · 레인 B 기록에 없는 보유 전용 종목).
func TestL1SupplierPassesHeldA(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	spy := &l1HeldSpy{}
	s.disc, s.ds = spy, &discSession{}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "000040"}, {Market: MarketKR, Symbol: "000020"}, {Market: MarketUS, Symbol: "AAA"}}
	prev.Accounts[2].Positions = []Position{{Market: MarketKR, Symbol: "000030"}}
	if _, err := s.supply(prev, day, stageSignals); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(spy.heldA, []string{"000020", "000040"}) {
		t.Errorf("session heldA %v, want [000020 000040]", spy.heldA)
	}
	want := "run: 공시 갱신 못 함 2종목(KR " + day + "): 000020 000040"
	if !slices.Contains(s.deferred, want) {
		t.Errorf("deferred lines %q, want %q", s.deferred, want)
	}
}

// l1Fact 는 합성 companyfacts 의 영업이익 사실 하나임(지어낸 접수번호 · 금액).
type l1Fact struct {
	fy                        int
	fp, form, start, end, val string
	accn, filed               string
}

// l1FactsBody 는 영업이익(OperatingIncomeLoss)만 있는 합성 companyfacts 본문임.
func l1FactsBody(t *testing.T, cik int, facts ...l1Fact) []byte {
	t.Helper()
	var rows []map[string]any
	for _, f := range facts {
		rows = append(rows, map[string]any{"start": f.start, "end": f.end, "val": json.Number(f.val), "accn": f.accn, "fy": f.fy, "fp": f.fp, "form": f.form, "filed": f.filed})
	}
	b, err := json.Marshal(map[string]any{"cik": cik, "facts": map[string]any{"us-gaap": map[string]any{"OperatingIncomeLoss": map[string]any{"units": map[string]any{"USD": rows}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// l1Y25 는 합성 2025 회계연도 누적 영업이익 사실 넷임(1분기 25 · 반기 50 · 3분기 75 10-Q, 연간 100 10-K — 분기 단독은 각 25).
// ① 은 최근 분기가 음수면 직전 4개 분기 단독 값이 다 있어야 정해짐(LogicStopDecide) — 하나라도 빠지면 판정 불가.
func l1Y25(cik int) []l1Fact {
	return []l1Fact{
		{2025, "Q1", "10-Q", "2025-01-01", "2025-03-31", "25", fmt.Sprintf("%010d-25-000001", cik), "2025-05-01"},
		{2025, "Q2", "10-Q", "2025-01-01", "2025-06-30", "50", fmt.Sprintf("%010d-25-000002", cik), "2025-08-01"},
		{2025, "Q3", "10-Q", "2025-01-01", "2025-09-30", "75", fmt.Sprintf("%010d-25-000003", cik), "2025-11-01"},
		{2025, "FY", "10-K", "2025-01-01", "2025-12-31", "100", fmt.Sprintf("%010d-26-000001", cik), "2026-02-10"},
	}
}

// l1Q126 은 합성 2026 1분기(10-Q) 영업이익 사실임.
func l1Q126(cik int, val string) l1Fact {
	return l1Fact{2026, "Q1", "10-Q", "2026-01-01", "2026-03-31", val, fmt.Sprintf("%010d-26-000002", cik), "2026-05-01"}
}

// l1USDocs 는 합성 US 응답임: 티커 표 SYNA(9000001) · SYNB(9000002) · SYNC(9000003), companyfacts 는 facts 에 든 CIK 만.
func l1USDocs(t *testing.T, facts map[int][]byte) func(string, url.Values) (int, []byte) {
	t.Helper()
	tickers := []byte(`{"0":{"cik_str":9000001,"ticker":"SYNA","title":"n"},"1":{"cik_str":9000002,"ticker":"SYNB","title":"n"},"2":{"cik_str":9000003,"ticker":"SYNC","title":"n"}}`)
	return func(hp string, _ url.Values) (int, []byte) {
		if hp == edgarWWWHost+"/files/company_tickers.json" {
			return http.StatusOK, tickers
		}
		for cik, b := range facts {
			if hp == edgarDataHost+fmt.Sprintf("/api/xbrl/companyfacts/CIK%010d.json", cik) {
				return http.StatusOK, b
			}
		}
		return http.StatusNotFound, nil
	}
}

// TestL1AssembleUSOperatingTurnOnly 는 US 를 고정함(D10 82 5번 「US는 분기 영업이익만 자동 판정」):
//   - SYNA: 2025 분기마다 +25(연간 +100) · 2026 1분기 −5 → operating_loss_turn, 근거 = 1분기 보고서 접수번호.
//   - SYNB: 2026 1분기 −5 · 직전 4분기 없음 → 판정 불가(① 을 못 정함).
//   - SYNC: 2026 1분기 +5 → 사유 없음 — 전환사채 · 감사의견 입력이 원래 없어도 판정 불가가 아님.
//   - SYND: 티커 표에 없음 → 판정 불가(cik_absent).
//
// 기록에 감사의견 · 전환사채 값 0 · 「자동 판정 없음」 표지(not_judged) — 합성 입력(감사의견 통과)이 기록에 실리지 않음을 글자 전체로 봄.
// 그 판정을 넣은 신호 단계에서 SYNC 는 매수 주문이 섬(② · ③ 결측이 매수를 막지 않음).
func TestL1AssembleUSOperatingTurnOnly(t *testing.T) {
	day := "2026-11-16"
	facts := map[int][]byte{
		9000001: l1FactsBody(t, 9000001, append(l1Y25(9000001), l1Q126(9000001, "-5"))...),
		9000002: l1FactsBody(t, 9000002, l1Q126(9000002, "-5")),
		9000003: l1FactsBody(t, 9000003, append(l1Y25(9000003), l1Q126(9000003, "5"))...),
	}
	specs := map[string][]dspec{"SYNA": laneAPullback(260), "SYNB": laneAPullback(260), "SYNC": laneAPullback(260), "SYND": laneAPullback(260)}
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, day, specs, "SYNA", "SYNB", "SYNC", "SYND")}
	ds := testDiscSession(t, MarketUS, t.TempDir(), 50, &discMem{resp: l1USDocs(t, facts)}, discTestAt)
	if err := assembleLaneALogic(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	a := l1Rec(t, in, "SYNA")
	if a.LogicStop == nil || *a.LogicStop != LogicStopOperatingTurn || a.LogicStopFiling != "0009000001-26-000002" {
		t.Errorf("SYNA %+v, want operating_loss_turn on the Q1 filing", a)
	}
	if b := l1Rec(t, in, "SYNB"); b.LogicStop != nil || !slices.Contains(b.Missing, "logic_stop_undecided") {
		t.Errorf("SYNB %+v, want undecided", b)
	}
	if d := l1Rec(t, in, "SYND"); d.LogicStop != nil || !slices.Equal(d.Missing, []string{"cik_absent"}) {
		t.Errorf("SYND %+v, want undecided cik_absent", d)
	}
	const wantC = `{"symbol":"SYNC","latest":"2026 Q1","logic_stop":"","not_judged":["convertible_bond_ratio","audit_nonclean"],"missing":[]}`
	if got := jsonOf(t, l1Rec(t, in, "SYNC")); got != wantC {
		t.Errorf("SYNC record %s, want %s", got, wantC)
	}
	for _, r := range in.LaneALogic {
		if r.Audit != nil || r.CB != nil || r.LogicStopRatio != "" || !slices.Equal(r.NotJudged, []string{LogicStopConvertibleBond, LogicStopAuditNonClean}) {
			t.Errorf("US record %+v carries KR-only values or lacks the not-judged mark", r)
		}
	}
	// 신호 단계: 조립이 채운 판정을 그대로 씀(시가총액 · 공시 항목 · 실적 구간은 다 찬 후보로 둠 — 논리 손절만 가름).
	sc, d := laneAScenario(t, MarketUS, specs)
	var cands []CandidateA
	for _, sym := range []string{"SYNA", "SYNB", "SYNC", "SYND"} {
		cands = append(cands, l1Cand(sym, candOf(t, in, sym).LogicStop))
	}
	acct := l1Account()
	acct.Cash[MarketUS] = "100000"
	c := l1Ctx(t, sc, d, cands...)
	got := map[string]string{}
	for _, s := range evalLaneA(c) {
		got[s.Symbol] = s.Reason
	}
	if jsonOf(t, got) != jsonOf(t, map[string]string{"SYNA": "logic_stop", "SYNB": "logical_unjudgeable", "SYNC": "", "SYND": "logical_unjudgeable"}) {
		t.Errorf("US signal reasons %v", got)
	}
	acct, _ = l1Run(t, acct, c)
	if b := l1Buys(acct); jsonOf(t, b) != jsonOf(t, []Order{{Symbol: "SYNC", Tranche: 1, New: true}}) {
		t.Errorf("US buys %+v, want SYNC only", b)
	}
}

// TestL1USDecideSyntheticInputs 는 US 얇은 판정(laneALogicUSDecide)이 ① 하나로 세 갈래를 냄을 고정함 — ② · ③ 이 판정 불가로 흐르지 않음.
func TestL1USDecideSyntheticInputs(t *testing.T) {
	cases := []struct {
		name string
		qs   []lsQuarter
		want string
	}{
		{"turn", lsSeq("10", "10", "10", "10", "-5"), `"operating_loss_turn"`},
		{"prior missing", lsSeq("", "", "", "", "-5"), "<nil>"},
		{"profit", lsSeq("10", "10", "10", "10", "5"), `""`},
		{"loss continues", lsSeq("-1", "-1", "-1", "-1", "-5"), `""`},
	}
	for _, cs := range cases {
		res, err := laneALogicUSDecide(2026, 1, lsReports(t, "", cs.qs...), nil)
		if err != nil || l1StopText(res.Reason) != cs.want || res.CB != nil {
			t.Errorf("%s: %s %v (cb %v), want %s", cs.name, l1StopText(res.Reason), err, res.CB, cs.want)
		}
	}
}
