package main

// assemble_w2c_test.go 는 W2c(사람 결정 D10 72 · design 「D12 추가 3」)의 레인 A 조립을 고정함:
//   - 메우기 단계: 공시 HTTP 시도 0, 그 단계 날짜 원문으로만 채점, 없는 문서는 <문서>_backfill_no_original, 시장 전체 표가 없으면 가격 통과 후보 전원 결측(단계는 씀).
//   - 앞으로 도는 단계가 한도(상한 · 429)에 닿으면 단계를 버리지 않고 다 못 받은 종목(일부만 받은 종목 포함)을 refresh_deferred 로 씀,
//     받는 순서는 보유 종목 먼저 · 판정 문서 먼저(Form 4 는 뒤), 기록 순서(lane_a_scores · earnings · form4 · sources)는 받는 순서와 무관하게 후보 순위 순.
//   - Form 4 실패(상한 · 5xx)는 그 종목 Form 4 만 확인 불가 · 단계는 씀 · 후보 표지는 그대로, 401 은 단계 미기록.
//   - US 미래 거래일(공식 달력)은 EDGAR 호출보다 먼저.
// 실호출 0 — 공시는 discMem, 미래 거래일은 주입 함수.

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const krDay = "2026-11-16"

// krTwoPass 는 삼성(005930) · KB(105560) 둘 다 가격 통과 + 999999(가격 통과, corpCode 에 없음)인 KR 신호 단계 입력임(후보 순위 = 이 순서).
func krTwoPass(t *testing.T) StageInput {
	t.Helper()
	in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, krDay)}
	in.Day.Daily["105560"] = in.Day.Daily["005930"]
	return in
}

// kbOnlyCalls 는 KB 하나만 가격 통과일 때 KB 문서 호출 수(corpCode 뺌)임 — 상한을 KB 몫에 딱 맞추려고 실제로 잼.
func kbOnlyCalls(t *testing.T) int {
	t.Helper()
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketKR, krDay, map[string][]dspec{"005930": noDip, "105560": laneAPullback(260)}, "005930", "105560")}
	mem := &discMem{resp: samsungDocs(t).resp}
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 100, mem, discTestAt), &in); err != nil {
		t.Fatal(err)
	}
	if kb := scoreOf(t, in, "105560"); kb.Score == nil {
		t.Fatalf("KB-only control not scored: %+v", kb)
	}
	return mem.total() - 1
}

func symbolsOf(scores []LaneAScore) []string {
	var out []string
	for _, s := range scores {
		out = append(out, s.Symbol)
	}
	return out
}

// assertDeferred 는 종목이 통째로 「갱신 못 함」인지 봄: 기록 사유 하나 · 점수 없음 · 후보 공시 필드 nil · 표지 · 판정 사유.
func assertDeferred(t *testing.T, in StageInput, sym string) {
	t.Helper()
	s, c := scoreOf(t, in, sym), candOf(t, in, sym)
	if !slices.Equal(s.Missing, []string{disclosureGapDeferred}) || s.Score != nil || s.Latest != "" {
		t.Errorf("%s record %+v, want only refresh_deferred and no score", sym, s)
	}
	if c.Item2 != nil || c.Item3 != nil || c.Item4 != nil || c.Item6 != nil || c.Sector != nil || c.DisclosureGap != disclosureGapDeferred {
		t.Errorf("%s candidate %+v, want nil disclosure fields and the refresh_deferred mark", sym, c)
	}
	dc, err := newDayCtx(in.Day, RegimeResult{})
	if err != nil {
		t.Fatal(err)
	}
	if why := laneACheck(dc, c, &CandidateSignal{}); why != disclosureGapDeferred {
		t.Errorf("%s signal reason %q, want refresh_deferred", sym, why)
	}
}

// TestAssembleLaneAHeldFirstOnLimit 는 한도에 닿을 때 순서(D10 72 「보유 종목 먼저 갱신, 신규 후보는 다음 회차」)를 고정함:
// 상한을 corpCode + KB 몫에 딱 맞추고 KB 를 보유 종목으로 두면 KB 는 채점되고, 순위가 앞인 삼성은 통째로 refresh_deferred, 999999 는 호출이 필요 없어
// corp_code_absent 그대로. 단계는 오류 없이 쓰이고(D12 「상한 → 단계 미기록」 을 공시 쪽에 한해 대체) 기록 순서는 후보 순위 순.
func TestAssembleLaneAHeldFirstOnLimit(t *testing.T) {
	kb := kbOnlyCalls(t)
	mem := &discMem{resp: samsungDocs(t).resp}
	in := krTwoPass(t)
	s := testDiscSession(t, MarketKR, t.TempDir(), 1+kb, mem, discTestAt)
	s.held = []string{"000001", "105560"} // 후보가 아닌 보유 종목은 순서에 영향 없음
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatalf("limit dropped the stage: %v", err)
	}
	if mem.total() != 1+kb {
		t.Errorf("calls %d, want %d (cap)", mem.total(), 1+kb)
	}
	if r := scoreOf(t, in, "105560"); r.Score == nil || slices.Contains(r.Missing, disclosureGapDeferred) || candOf(t, in, "105560").DisclosureGap != "" {
		t.Errorf("held KB %+v, want scored first", r)
	}
	assertDeferred(t, in, "005930")
	if g := scoreOf(t, in, "999999"); !slices.Equal(g.Missing, []string{"corp_code_absent"}) {
		t.Errorf("999999 %+v, want corp_code_absent (no call needed)", g)
	}
	if got := symbolsOf(in.LaneAScores); !slices.Equal(got, []string{"005930", "105560", "999999"}) {
		t.Errorf("record order %v, want candidate rank order", got)
	}
	if err := checkStageInput(in, MarketKR, krDay, stageSignals); err != nil {
		t.Errorf("stage input with refresh_deferred rejected: %v", err)
	}
}

// TestAssembleLaneAPartialDocsDeferred 는 문서를 일부만 받은 종목도 통째로 refresh_deferred(부분 문서로 채점하지 않음)임을 고정함 —
// 삼성이 정기보고서 3건을 받은 뒤 상한.
func TestAssembleLaneAPartialDocsDeferred(t *testing.T) {
	kb := kbOnlyCalls(t)
	mem := &discMem{resp: samsungDocs(t).resp}
	in := krTwoPass(t)
	s := testDiscSession(t, MarketKR, t.TempDir(), 1+kb+3, mem, discTestAt)
	s.held = []string{"105560"}
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatal(err)
	}
	if n := mem.calls("corp_code=00126380"); n != 3 {
		t.Fatalf("samsung calls %d, want 3 before the cap — the partial case is not exercised", n)
	}
	assertDeferred(t, in, "005930")
	// 갱신 못 한 종목의 부분 문서는 그 단계 판정에 쓰이지 않으므로 출처에 싣지 않음(캐시에는 남아 다음 회차가 이어 받음).
	for _, src := range in.Sources {
		if strings.Contains(src.Endpoint, "00126380") {
			t.Errorf("partial document of the deferred symbol in sources: %+v", src)
		}
	}
}

// TestAssembleLaneACacheHitsScoredAfterLimit 는 한도 뒤에도 캐시에 있는 문서로 끝낼 수 있는 종목은 채점함(호출 0)을 고정함:
// 삼성 문서는 앞선 실행이 받아 둠, 상한 1 · KB 보유 — KB 가 둘째 문서에서 상한 → KB refresh_deferred, 뒤의 삼성은 캐시로 채점.
func TestAssembleLaneACacheHitsScoredAfterLimit(t *testing.T) {
	dir := t.TempDir()
	mem := &discMem{resp: samsungDocs(t).resp}
	first := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, krDay)} // 삼성만 가격 통과
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, dir, 100, mem, discTestAt), &first); err != nil {
		t.Fatal(err)
	}
	before := mem.total()
	in := krTwoPass(t)
	s := testDiscSession(t, MarketKR, dir, 1, mem, discTestAt)
	s.held = []string{"105560"}
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatal(err)
	}
	if mem.total() != before+1 {
		t.Errorf("calls %d, want 1 (cap)", mem.total()-before)
	}
	assertDeferred(t, in, "105560")
	if r := scoreOf(t, in, "005930"); r.Score == nil || len(r.Missing) != 0 || jsonOf(t, r) != jsonOf(t, scoreOf(t, first, "005930")) {
		t.Errorf("cached samsung after the limit %+v, want the same score as before", r)
	}
}

// TestAssembleLaneA429DefersRemaining 는 HTTP 429(서버 한도)도 한도임을 고정함: 그 종목과 뒤의 미캐시 종목은 refresh_deferred, 429 뒤 HTTP 시도 0, 단계는 씀.
// 시장 전체 표(corpCode)가 429 면 가격 통과 후보 전원 refresh_deferred(999999 포함).
func TestAssembleLaneA429DefersRemaining(t *testing.T) {
	docs := samsungDocs(t)
	docs.status["fnltt 00688996 2026 11011"] = 429 // KB 의 첫 문서
	mem := &discMem{resp: docs.resp}
	in := krTwoPass(t)
	s := testDiscSession(t, MarketKR, t.TempDir(), 100, mem, discTestAt)
	s.held = []string{"105560"}
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatalf("429 dropped the stage: %v", err)
	}
	if mem.total() != 2 {
		t.Errorf("calls %d, want 2 (corpCode + the 429) — no HTTP after the limit", mem.total())
	}
	assertDeferred(t, in, "105560")
	assertDeferred(t, in, "005930")
	docs = samsungDocs(t)
	docs.status["corpcode"] = 429
	in = krTwoPass(t)
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: docs.resp}, discTestAt), &in); err != nil {
		t.Fatalf("corpCode 429 dropped the stage: %v", err)
	}
	for _, sym := range []string{"005930", "105560", "999999"} {
		assertDeferred(t, in, sym)
	}
	// 대조: 5xx 는 한도가 아님 — 단계 미기록(같은 날 다시 돌림).
	docs = samsungDocs(t)
	docs.status["fnltt 00688996 2026 11011"] = 503
	in = krTwoPass(t)
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: docs.resp}, discTestAt), &in); err == nil {
		t.Error("5xx wrote the stage, want it unrecorded")
	}
}

// TestAssembleLaneAHeldOrderKeepsBytes 는 보유 종목 먼저가 받는 순서만 바꾸고 기록은 바꾸지 않음을 고정함(한도에 안 닿은 실행의 inputs.json 바이트 불변):
// 보유 없음 · KB 보유 두 실행의 단계 입력 JSON 이 같고, 받은 순서는 실제로 다름(KB 문서가 먼저).
func TestAssembleLaneAHeldOrderKeepsBytes(t *testing.T) {
	run := func(held []string) (StageInput, *discMem) {
		mem := &discMem{resp: samsungDocs(t).resp}
		in := krTwoPass(t)
		s := testDiscSession(t, MarketKR, t.TempDir(), 100, mem, discTestAt)
		s.held = held
		if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
			t.Fatal(err)
		}
		return in, mem
	}
	plain, m1 := run(nil)
	held, m2 := run([]string{"105560"})
	if jsonOf(t, plain) != jsonOf(t, held) {
		t.Error("held-first changed the stage input bytes (records or sources follow the fetch order)")
	}
	firstFnltt := func(m *discMem) string {
		for _, s := range m.seen {
			if strings.Contains(s, "fnlttSinglAcntAll") {
				return s
			}
		}
		return ""
	}
	if !strings.Contains(firstFnltt(m1), "00126380") || !strings.Contains(firstFnltt(m2), "00688996") {
		t.Errorf("fetch order: plain first %q, held first %q — want samsung then KB first", firstFnltt(m1), firstFnltt(m2))
	}
}

// TestAssembleLaneABackfillKR 는 KR 메우기 조립을 고정함: 그 단계 날짜 원문이 다 있으면 호출 0 으로 앞으로 도는 단계와 같은 기록,
// 기업개황 원문만 없으면 그 문서만 company_backfill_no_original(나머지는 채점) · 표지 backfill_no_original, 그날 원문이 하나도 없으면
// 시장 전체 표 결측으로 가격 통과 후보 전원 corpcode_backfill_no_original — 단계는 씀, 허용 목록이 받음.
func TestAssembleLaneABackfillKR(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	fwd := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, krDay)}
	if err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, dir, 100, mem, discTestAt), &fwd); err != nil {
		t.Fatal(err)
	}
	calls := mem.total()
	bf := func(day string) StageInput {
		t.Helper()
		in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, day)}
		s := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt.AddDate(0, 0, 3))
		s.backfill = true
		if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
			t.Fatalf("backfill %s: %v", day, err)
		}
		if err := checkStageInput(in, MarketKR, day, stageSignals); err != nil {
			t.Errorf("backfill %s stage input rejected: %v", day, err)
		}
		return in
	}
	same := bf(krDay)
	if jsonOf(t, same) != jsonOf(t, fwd) {
		t.Error("backfill from complete originals differs from the forward stage")
	}
	if err := os.Remove(filepath.Join(dir, "opendart_company_00126380.json")); err != nil {
		t.Fatal(err)
	}
	part := bf(krDay)
	if s, c := scoreOf(t, part, "005930"), candOf(t, part, "005930"); !slices.Equal(s.Missing, []string{"company_" + disclosureGapBackfill}) || c.Item2 == nil || c.Sector != nil ||
		c.DisclosureGap != disclosureGapBackfill {
		t.Errorf("company original missing: record %+v candidate %+v", s, c)
	}
	dc, _ := newDayCtx(part.Day, RegimeResult{})
	if why := laneACheck(dc, candOf(t, part, "005930"), &CandidateSignal{}); why != disclosureGapBackfill {
		t.Errorf("signal reason %q, want backfill_no_original", why)
	}
	none := bf("2026-11-13")
	for _, sym := range []string{"005930", "999999"} {
		if s, c := scoreOf(t, none, sym), candOf(t, none, sym); !slices.Equal(s.Missing, []string{"corpcode_" + disclosureGapBackfill}) || s.Score != nil || c.DisclosureGap != disclosureGapBackfill {
			t.Errorf("%s with no originals: record %+v candidate %+v", sym, s, c)
		}
	}
	if mem.total() != calls {
		t.Errorf("backfill made %d HTTP attempts, want 0", mem.total()-calls)
	}
}

// TestAssembleLaneABackfillUS 는 US 메우기 조립을 고정함: 원문이 다 있으면 호출 0 · 같은 기록, Form 4 원문 하나가 없으면 Form 4 만
// form4_backfill_no_original(후보는 그대로), submissions 원문이 없으면 실적 구간 nil(까닭 submissions_backfill_no_original) · Form 4 같은 사유 · 표지.
// 미래 거래일(공식 달력 — 가격 쪽)은 메우기에서도 받음.
func TestAssembleLaneABackfillUS(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	fwd := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, dir, mem, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s, &fwd); err != nil {
		t.Fatal(err)
	}
	calls := mem.total()
	bf := func() (StageInput, int) {
		t.Helper()
		in := usAAPLWorld(t, "2026-12-07")
		s, fc := usSession(t, dir, mem, usFutureSynth, nil)
		s.backfill = true
		if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
			t.Fatal(err)
		}
		return in, *fc
	}
	same, fc := bf()
	if jsonOf(t, same) != jsonOf(t, fwd) || fc != 1 {
		t.Errorf("backfill from complete originals differs from forward (future calls %d)", fc)
	}
	if err := os.Remove(filepath.Join(dir, "edgar_form4_0001140361-26-046868.json")); err != nil {
		t.Fatal(err)
	}
	f4, _ := bf()
	if f := form4Of(t, f4, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != "form4_"+disclosureGapBackfill {
		t.Errorf("form 4 original missing: %+v", f)
	}
	if jsonOf(t, candOf(t, f4, "AAPL")) != jsonOf(t, candOf(t, fwd, "AAPL")) {
		t.Error("a missing Form 4 original changed the candidate")
	}
	if err := os.Remove(filepath.Join(dir, "edgar_submissions_0000320193_d2026-12-07.json")); err != nil {
		t.Fatal(err)
	}
	sub, _ := bf()
	a, c := scoreOf(t, sub, "AAPL"), candOf(t, sub, "AAPL")
	want := "submissions_" + disclosureGapBackfill
	if a.USEarnings != want || c.USEarningsWindow != nil || !slices.Contains(a.Missing, want) || c.DisclosureGap != disclosureGapBackfill || form4Of(t, sub, "AAPL").Reason != want {
		t.Errorf("submissions original missing: record %+v candidate %+v form 4 %+v", a, c, form4Of(t, sub, "AAPL"))
	}
	if mem.total() != calls {
		t.Errorf("backfill made %d HTTP attempts, want 0", mem.total()-calls)
	}
}

// usTwoWorld 는 AAPL(가격 통과) · NVDA(가격 통과 — 티커 표에 CIK 가 있으나 submissions · companyfacts 는 404) 신호 단계 입력임(순위 = 이 순서).
func usTwoWorld(t *testing.T) StageInput {
	return StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, "2026-12-07", map[string][]dspec{"AAPL": laneAPullback(260), "NVDA": laneAPullback(260)}, "AAPL", "NVDA")}
}

// TestAssembleLaneAUSForm4AfterJudgmentDocs 는 판정 문서를 Form 4 보다 먼저 받음(design D12 추가 3)을 고정함: 판정 문서 5건(티커 · AAPL 둘 · NVDA 둘)에
// 상한을 맞추면 두 종목 다 판정 문서를 다 받고, AAPL Form 4 만 form4_refresh_deferred(기록만 — 후보 · 표지 그대로, 단계는 씀).
// Form 4 를 종목마다 먼저 받으면 AAPL Form 4 가 NVDA 판정 문서 몫을 먹어 NVDA 가 refresh_deferred 가 됨.
func TestAssembleLaneAUSForm4AfterJudgmentDocs(t *testing.T) {
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	in := usTwoWorld(t)
	s := testDiscSession(t, MarketUS, t.TempDir(), 5, mem, discTestAt)
	s.future = func(string) ([]string, error) { return usFutureSynth, nil }
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatalf("form 4 cap dropped the stage: %v", err)
	}
	if n := scoreOf(t, in, "NVDA"); !slices.Equal(n.Missing, []string{"companyfacts_http_status", "submissions_http_status"}) {
		t.Errorf("NVDA %+v, want its judgment documents fetched (404s) before any Form 4", n)
	}
	if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != "form4_"+disclosureGapDeferred {
		t.Errorf("AAPL form 4 %+v, want form4_refresh_deferred", f)
	}
	if a := candOf(t, in, "AAPL"); a.DisclosureGap != "" || a.Item2 == nil || a.USEarningsWindow == nil || scoreOf(t, in, "AAPL").Score == nil {
		t.Errorf("form 4 limit changed the AAPL candidate %+v", a)
	}
	if mem.total() != 5 {
		t.Errorf("calls %d, want 5", mem.total())
	}
}

// TestAssembleLaneAUSForm4FailureKeepsStage 는 Form 4(기록만)의 일시 실패가 단계를 버리지 않음을 고정함(design D12 추가 3):
// 5xx → 그 종목 Form 4 form4_http_status, 429 → form4_refresh_deferred, 후보는 그대로. 401 · 403(인증 걸쇠)은 지금처럼 단계 미기록.
func TestAssembleLaneAUSForm4FailureKeepsStage(t *testing.T) {
	p := "/Archives/edgar/data/320193/000114036126046868/form4.xml"
	for code, want := range map[int]string{503: "form4_http_status", 429: "form4_" + disclosureGapDeferred} {
		in := usAAPLWorld(t, "2026-12-07")
		s, _ := usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, map[string]int{p: code})}, usFutureSynth, nil)
		if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
			t.Errorf("form 4 %d dropped the stage: %v", code, err)
			continue
		}
		if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != want || f.Cluster != nil {
			t.Errorf("form 4 %d: %+v, want %s", code, f, want)
		}
		if a := candOf(t, in, "AAPL"); a.DisclosureGap != "" || a.Item2 == nil || a.USEarningsWindow == nil {
			t.Errorf("form 4 %d changed the candidate %+v", code, a)
		}
	}
	// 401 · 403(인증 걸쇠)은 단계 미기록 — 두 갈래를 따로 잼(gstack 리뷰 testing: 403 갈래가 못 박혀 있지 않았음).
	for _, code := range []int{401, 403} {
		in := usAAPLWorld(t, "2026-12-07")
		s, _ := usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, map[string]int{p: code})}, usFutureSynth, nil)
		if err := (laneADisc{}).Assemble(context.Background(), s, &in); err == nil {
			t.Errorf("form 4 %d wrote the stage, want it unrecorded (auth latch)", code)
		}
	}
}

// TestAssembleLaneAUSFutureBeforeEDGAR 는 US 미래 거래일(공식 달력)을 EDGAR 호출보다 먼저 받음을 고정함(W2b red-team):
// 미래 거래일을 받는 순간 EDGAR 호출 0, 미래 거래일 실패면 EDGAR 호출 0 으로 단계 미기록.
func TestAssembleLaneAUSFutureBeforeEDGAR(t *testing.T) {
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	in := usAAPLWorld(t, "2026-12-07")
	s := testDiscSession(t, MarketUS, t.TempDir(), 50, mem, discTestAt)
	at := -1
	s.future = func(string) ([]string, error) { at = mem.total(); return usFutureSynth, nil }
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatal(err)
	}
	if at != 0 {
		t.Errorf("future trading days fetched after %d EDGAR calls, want before any", at)
	}
	mem = &discMem{resp: usAAPLDocs(t, nil)}
	in = usAAPLWorld(t, "2026-12-07")
	s2, _ := usSession(t, t.TempDir(), mem, nil, errors.New("calendar transient"))
	if err := (laneADisc{}).Assemble(context.Background(), s2, &in); err == nil || mem.total() != 0 {
		t.Errorf("future failure: err %v EDGAR calls %d, want an error and 0 calls", err, mem.total())
	}
}

// TestAssembleLaneAUSTickers429DefersAll 는 US 시장 전체 표(티커 표)가 429 면 가격 통과 후보 전원 refresh_deferred(실적 구간 · Form 4 도 같은 사유)이고
// 단계는 씀을 고정함 — 메우기가 아닌 앞으로 도는 단계의 표 실패 중 한도만 이렇게 씀(5xx 는 단계 미기록).
func TestAssembleLaneAUSTickers429DefersAll(t *testing.T) {
	base := usAAPLDocs(t, nil)
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		if hp == edgarWWWHost+"/files/company_tickers.json" {
			return 429, nil
		}
		return base(hp, q)
	}}
	in := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, t.TempDir(), mem, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatalf("tickers 429 dropped the stage: %v", err)
	}
	for _, sym := range []string{"AAPL", "ZZZZ"} {
		assertDeferred(t, in, sym)
		if scoreOf(t, in, sym).USEarnings != disclosureGapDeferred || form4Of(t, in, sym).Reason != disclosureGapDeferred {
			t.Errorf("%s earnings %q form 4 %+v", sym, scoreOf(t, in, sym).USEarnings, form4Of(t, in, sym))
		}
	}
	if mem.total() != 1 {
		t.Errorf("calls %d, want 1", mem.total())
	}
}

// TestLaneAGapPriority 는 후보 표지 우선순위를 고정함: refresh_deferred > response_format_error > backfill_no_original, 그 밖 사유는 표지 없음.
// 조립기 경로에서 refresh_deferred 기록은 사유가 그것 하나라 겹치지 않고, 형식 오류 · 메우기 원문 없음은 메우기에서 캐시 원문을 손댔을 때만 겹침 — 그래서 함수로 잼.
func TestLaneAGapPriority(t *testing.T) {
	for _, c := range []struct {
		missing []string
		want    string
	}{
		{[]string{"company_schema", disclosureGapDeferred, "fnltt_backfill_no_original"}, disclosureGapDeferred},
		{[]string{"company_schema", "fnltt_backfill_no_original"}, disclosureGapResponseFormat},
		{[]string{"fnltt_backfill_no_original", "company_schema"}, disclosureGapResponseFormat},
		{[]string{"item2_input_missing", "fnltt_backfill_no_original"}, disclosureGapBackfill},
		{[]string{"company_http_status", "item6_input_missing"}, ""},
	} {
		if got := laneAGap(c.missing); got != c.want {
			t.Errorf("laneAGap(%v) = %q, want %q", c.missing, got, c.want)
		}
	}
}

// TestStageInputAcceptsW2CGaps 는 허용 목록이 새 표지 둘을 받고 목록 밖 값은 여전히 거절함을 고정함.
func TestStageInputAcceptsW2CGaps(t *testing.T) {
	for _, gap := range []string{disclosureGapBackfill, disclosureGapDeferred, disclosureGapResponseFormat} {
		in := StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: krDay, CandidatesA: []CandidateA{{Symbol: "X", DisclosureGap: gap}}}}
		if err := checkStageInput(in, MarketKR, krDay, stageSignals); err != nil {
			t.Errorf("%s rejected: %v", gap, err)
		}
	}
	in := StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: krDay, CandidatesA: []CandidateA{{Symbol: "X", DisclosureGap: "backfill"}}}}
	if err := checkStageInput(in, MarketKR, krDay, stageSignals); err == nil {
		t.Error("value outside the allow list accepted")
	}
}
