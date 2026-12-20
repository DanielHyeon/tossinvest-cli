package main

// lanea_w2b_test.go 는 W2b 의 레인 A 판정 · 채점 고정임:
// 공시 결측 표지(DisclosureGap — 사람 결정 D10 71, 총괄 지시 2) · 총점 정확히 8 경계(tasks 3.3) · KR 채점 점수 값(W2a 생존 변이 a13 — 「채점 값 검증 누락」).
// 기대 점수는 전부 픽스처 숫자에서 손으로 유도해 주석에 적음(실행 결과를 베끼지 않음). 실호출 0.

import (
	"bytes"
	"context"
	"math/big"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// scaleSpecs 는 일봉 사양의 시가 · 고가 · 저가 · 종가를 k 배 한 것임(거래량 그대로). 레인 A 가격 검사는 비율로만 보므로 신호 모양은 그대로이고 D 종가만 k 배가 됨.
func scaleSpecs(t *testing.T, specs []dspec, k int64) []dspec {
	t.Helper()
	mul := func(s string) string {
		v, ok := new(big.Int).SetString(s, 10)
		if !ok {
			t.Fatalf("spec value %q", s)
		}
		return v.Mul(v, big.NewInt(k)).String()
	}
	out := make([]dspec, len(specs))
	for i, s := range specs {
		out[i] = dspec{mul(s.o), mul(s.h), mul(s.l), mul(s.c), s.v}
	}
	return out
}

// scoreItems 는 채점 기록의 항목별 점수 · 값임(채점되지 않은 항목은 없음).
func scoreItems(t *testing.T, r LaneAScore) (map[int]int, map[int]map[string]string) {
	t.Helper()
	if r.Score == nil {
		t.Fatalf("%s: no score", r.Symbol)
	}
	pts, vals := map[int]int{}, map[int]map[string]string{}
	for _, it := range r.Score.Items {
		if it.Points != nil {
			pts[it.Item], vals[it.Item] = *it.Points, it.Values
		}
	}
	return pts, vals
}

// samsungKR 는 삼성(005930) 하나가 가격 통과인 KR 신호 단계를 D 종가 1270×k 로 조립함.
func samsungKR(t *testing.T, docs dartDocs, k int64) (StageInput, LaneAScore, CandidateA) {
	t.Helper()
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketKR, "2026-11-16", map[string][]dspec{"005930": scaleSpecs(t, laneAPullback(260), k)}, "005930")}
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: docs.resp}, discTestAt), &in); err != nil {
		t.Fatal(err)
	}
	return in, scoreOf(t, in, "005930"), candOf(t, in, "005930")
}

// TestAssembleLaneAKRScoreValuesTrackObservedPrice 는 KR 채점에 넘기는 관측가가 D 종가임을 점수 **값**으로 고정함(D10 71 — 상태만 보면 관측가를 1 로 바꿔도 통과했음).
// 손 유도(픽스처 samsungDocs — 2026 3분기 최신):
//   - 항목 2: 2025 3분기 · 반기 본문은 2026 표본의 연도 · 접수번호만 바꾼 합성이라 분기 매출 · 영업이익(3분기 누적 − 반기 누적)이 전년 같은 분기와 같음 →
//     「엄격히 큼」 아님 둘 → 0점.
//   - 항목 3: TTM = 2026 3분기 누적 + 2025 사업 − 2025 3분기 누적(합성 = 2026 3분기 누적) = 2025 사업 값. 영업이익률 = 43,601,051 ÷ 333,605,938(백만) ≈ 13.07%
//     (10% 이상 · 20% 미만), ROE = 44,260,956 ÷ 605,443,984(2026 3분기말 지배주주 자본) ≈ 7.31%(10% 미만) → 1점.
//   - 항목 4: 부채총계 177,730,304 ÷ 자본총계 614,111,577(2026 3분기말) ≈ 28.9% ≤ 100% → 2점.
//   - 항목 6: 2025 사업보고서 보통주 주당 현금배당 1,668 ÷ D 종가. k=40 → 50,800 → 1668/50800 = 417/12700 ≈ 3.28% ≥ 2% → 2점(소계 5);
//     k=80 → 101,600 → 417/25400 ≈ 1.64% → 1점(소계 4).
//
// 관측가 「1」 변이는 k=80 행(1668 ≥ 2% → 2점)에서, 「종가 2배」 변이는 k=40 행(101,600 → 1점)에서 잡힘.
func TestAssembleLaneAKRScoreValuesTrackObservedPrice(t *testing.T) {
	for _, c := range []struct {
		k        int64
		item6    int
		yield    string
		subtotal int
	}{{40, 2, "417/12700", 5}, {80, 1, "417/25400", 4}} {
		_, s, cand := samsungKR(t, samsungDocs(t), c.k)
		pts, vals := scoreItems(t, s)
		want := map[int]int{2: 0, 3: 1, 4: 2, 6: c.item6}
		for item, p := range want {
			if got, ok := pts[item]; !ok || got != p {
				t.Errorf("k=%d item %d = %d (scored %v), want %d", c.k, item, got, ok, p)
			}
		}
		if vals[6]["dividend_yield"] != c.yield || s.Score.Subtotal == nil || *s.Score.Subtotal != c.subtotal {
			t.Errorf("k=%d yield %q subtotal %v, want %s and %d", c.k, vals[6]["dividend_yield"], s.Score.Subtotal, c.yield, c.subtotal)
		}
		if cand.Item2 == nil || *cand.Item2 != 0 || *cand.Item3 != 1 || *cand.Item4 != 2 || *cand.Item6 != c.item6 {
			t.Errorf("k=%d candidate items %v %v %v %v", c.k, cand.Item2, cand.Item3, cand.Item4, cand.Item6)
		}
	}
}

// TestLaneATotalExactlyEightBoundary 는 tasks 3.3: 공시 조립을 거친 값으로 총점 정확히 8 은 통과, 7 은 total_below_8 임을 고정함.
// 표본 그대로의 삼성은 소계 최대 5(위 시험) + 항목 7(2) = 7 이라 8 에 못 닿음 — 2025 3분기 **합성** 본문의 매출 누적만 1,000,000원 낮춤:
//   - 항목 2: 2026 3분기 매출 500,626,123,000,000 − 305,372,914,000,000 = 195,253,209,000,000 > 2025 3분기 (500,626,122,000,000 − 305,372,914,000,000)
//     = 195,253,208,000,000 → 매출 1, 영업이익 같음 0 → 1점.
//   - 항목 3: TTM 매출 = 333,605,938,000,000 + 500,626,123,000,000 − 500,626,122,000,000 = 333,605,939,000,000, 영업이익률 ≈ 13.07% → 그대로 1점. 항목 4 그대로 2점.
//   - 항목 6: k=1 → 1668/1270 = 834/635 → 2점 → 소계 6 + 항목 7 2 = **8** → 통과(KR 은 실적 구간 없음).
//     k=80 → 417/25400 → 1점 → 소계 5 + 2 = **7** → total_below_8.
func TestLaneATotalExactlyEightBoundary(t *testing.T) {
	docs := samsungDocs(t)
	k := "fnltt 00126380 2025 11014"
	if n := bytes.Count(docs.docs[k], []byte(`"thstrm_add_amount":"500626123000000"`)); n != 1 {
		t.Fatalf("revenue row count %d, want 1 — the synthetic edit would miss or hit more than the revenue row", n)
	}
	docs.docs[k] = bytes.Replace(docs.docs[k], []byte(`"thstrm_add_amount":"500626123000000"`), []byte(`"thstrm_add_amount":"500626122000000"`), 1)
	for _, c := range []struct {
		k      int64
		total  int
		reason string
	}{{1, 8, ""}, {80, 7, "total_below_8"}} {
		in, s, cand := samsungKR(t, docs, c.k)
		pts, _ := scoreItems(t, s)
		if pts[2] != 1 || pts[3] != 1 || pts[4] != 2 {
			t.Fatalf("k=%d items %v, want 2:1 3:1 4:2", c.k, pts)
		}
		var sig CandidateSignal
		why := laneACheck(ctxFor(t, in.Day), cand, &sig)
		if why != c.reason || sig.Total == nil || *sig.Total != c.total || sig.Item7 == nil || *sig.Item7 != 2 {
			t.Errorf("k=%d reason %q total %v item7 %v, want %q total %d item7 2", c.k, why, sig.Total, sig.Item7, c.reason, c.total)
		}
	}
}

// TestLaneADisclosureGapReason 은 D10 71 의 사유 가름을 고정함(가격 통과 후보):
// ⓐ 표지 response_format_error + 공시 항목 · 업종 nil → 그 표지가 사유, ⓑ 표지 없음 + nil → input_missing,
// ⓓ 표지가 있어도 입력이 다 차 있으면 판정 · 신호 기록이 표지 없을 때와 같음, 시가총액 nil 은 표지와 무관하게 input_missing.
func TestLaneADisclosureGapReason(t *testing.T) {
	in := laneADay(t, MarketKR, "2026-11-16", map[string][]dspec{"P": laneAPullback(260)})
	c := ctxFor(t, in)
	gap := func(a CandidateA) CandidateA { a.DisclosureGap = disclosureGapResponseFormat; return a }
	for name, mut := range map[string]func(*CandidateA){
		"item2 nil": func(a *CandidateA) { a.Item2 = nil }, "item3 nil": func(a *CandidateA) { a.Item3 = nil },
		"item4 nil": func(a *CandidateA) { a.Item4 = nil }, "item6 nil": func(a *CandidateA) { a.Item6 = nil },
		"sector nil":         func(a *CandidateA) { a.Sector = nil },
		"all disclosure nil": func(a *CandidateA) { a.Item2, a.Item3, a.Item4, a.Item6, a.Sector = nil, nil, nil, nil, nil },
	} {
		cand := candA("P")
		mut(&cand)
		if why := laneACheck(c, gap(cand), &CandidateSignal{}); why != "response_format_error" {
			t.Errorf("ⓐ %s with gap: reason %q, want response_format_error", name, why)
		}
		if why := laneACheck(c, cand, &CandidateSignal{}); why != "input_missing" {
			t.Errorf("ⓑ %s without gap: reason %q, want input_missing", name, why)
		}
	}
	mc := gap(candA("P"))
	mc.MarketCap = nil
	if why := laneACheck(c, mc, &CandidateSignal{}); why != "input_missing" {
		t.Errorf("market cap nil with gap: reason %q, want input_missing", why)
	}
	mc.Item2 = nil
	if why := laneACheck(c, mc, &CandidateSignal{}); why != "input_missing" {
		t.Errorf("market cap and item2 nil with gap: reason %q, want input_missing (market cap nil always input_missing)", why)
	}
	var s0, s1 CandidateSignal
	w0, w1 := laneACheck(c, candA("P"), &s0), laneACheck(c, gap(candA("P")), &s1)
	if w0 != "" || w1 != "" || jsonOf(t, s0) != jsonOf(t, s1) {
		t.Errorf("ⓓ full inputs: reasons %q / %q, signals differ %v", w0, w1, jsonOf(t, s0) != jsonOf(t, s1))
	}
	// ⓔ 빈 표지는 inputs.json 에 키가 없음(기존 바이트 그대로).
	if j := jsonOf(t, candA("P")); strings.Contains(j, "disclosure_gap") {
		t.Errorf("empty gap serialised: %s", j)
	}
	if j := jsonOf(t, gap(candA("P"))); !strings.Contains(j, `"disclosure_gap":"response_format_error"`) {
		t.Errorf("gap not serialised: %s", j)
	}
}

// TestStageInputRejectsUnknownDisclosureGap 는 허용 목록 밖 표지를 단계 입력 검사(checkStageInput — run 쓰기 · verify 재계산이 함께 지나는 자리)가
// 거절함을 고정함(총괄 지시 2 — 임의 문자열이 신호 사유로 찍히지 않게). 대조: 빈 값 · 허용 값은 통과.
func TestStageInputRejectsUnknownDisclosureGap(t *testing.T) {
	mk := func(gap string) StageInput {
		return StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: "2026-11-16", CandidatesA: []CandidateA{{Symbol: "X", DisclosureGap: gap}}}}
	}
	for _, g := range []string{"", disclosureGapResponseFormat} {
		if err := checkStageInput(mk(g), MarketKR, "2026-11-16", stageSignals); err != nil {
			t.Errorf("gap %q rejected: %v", g, err)
		}
	}
	for _, g := range []string{"input_missing", "made_up", "response_format_error "} {
		if err := checkStageInput(mk(g), MarketKR, "2026-11-16", stageSignals); err == nil {
			t.Errorf("gap %q accepted", g)
		}
	}
}

// TestAssembleLaneANotJSONOneSymbol 은 ⓕ: 한 종목의 문서가 네 시도 다 비 JSON 이어도 단계는 써지고(오류 없음) 그 종목만 <문서>_not_json 결측 ·
// 표지 response_format_error, 다른 종목은 정상 채점임을 고정함. 대조: 4xx(공시 없음)는 표지 없음, 모양만 다른 JSON(schema)은 표지 있음(D10 71 범위).
// 시장 전체 표(티커 표)가 비 JSON 이면 재시도 뒤 단계를 쓰지 않음(총괄 해석).
func TestAssembleLaneANotJSONOneSymbol(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T, resp func(string, url.Values) (int, []byte)) (StageInput, []float64, error) {
		t.Helper()
		in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
		in.Day.Daily["105560"] = in.Day.Daily["005930"] // KB 도 가격 통과로(삼성 일봉 복사 — 합성)
		s := testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: resp}, discTestAt)
		waits := recordWaits(s)
		err := (laneADisc{}).Assemble(ctx, s, &in)
		var secs []float64
		for _, w := range *waits {
			secs = append(secs, w.Seconds())
		}
		return in, secs, err
	}
	docs := samsungDocs(t)
	in, waits, err := run(t, func(hp string, q url.Values) (int, []byte) {
		if strings.HasSuffix(hp, "/api/fnlttSinglAcntAll.json") && q.Get("corp_code") == "00688996" {
			return 200, []byte(discHTMLSynth) // 합성 — KB 재무 문서만 점검 페이지
		}
		return docs.resp(hp, q)
	})
	if err != nil {
		t.Fatalf("one symbol's non-JSON document stopped the stage: %v", err)
	}
	kb, kbCand := scoreOf(t, in, "105560"), candOf(t, in, "105560")
	if !slices.Equal(kb.Missing, []string{"fnltt_not_json"}) || kbCand.DisclosureGap != disclosureGapResponseFormat || kbCand.Item2 != nil {
		t.Errorf("KB %+v gap %q", kb, kbCand.DisclosureGap)
	}
	if !slices.Equal(waits, []float64{1, 2, 4}) {
		t.Errorf("waits %v, want [1 2 4] (one document, three retries)", waits)
	}
	if s, c := scoreOf(t, in, "005930"), candOf(t, in, "005930"); len(s.Missing) != 0 || c.DisclosureGap != "" || c.Item2 == nil {
		t.Errorf("samsung affected: %+v gap %q", s, c.DisclosureGap)
	}
	if why := laneACheck(ctxFor(t, in.Day), kbCand, &CandidateSignal{}); why != "response_format_error" {
		t.Errorf("KB signal reason %q, want response_format_error", why)
	}
	// 대조: 4xx 는 「공시 없음」 → 표지 없음, schema 는 「읽을 수 없음」 → 표지.
	for _, c := range []struct {
		name string
		mut  func(d dartDocs)
		gap  string
	}{
		{"company 404", func(d dartDocs) { d.status["company 00688996"] = 404 }, ""},
		{"fnltt schema", func(d dartDocs) {
			d.docs["fnltt 00688996 2026 11011"] = []byte(`{"합성":"모양 불일치"}`) // 합성 — JSON 이지만 status 없음(schema, 재시도 없음)
		}, disclosureGapResponseFormat},
	} {
		d := samsungDocs(t)
		c.mut(d)
		in, _, err := run(t, d.resp)
		if err != nil {
			t.Fatal(err)
		}
		if got := candOf(t, in, "105560").DisclosureGap; got != c.gap {
			t.Errorf("%s: gap %q, want %q (missing %v)", c.name, got, c.gap, scoreOf(t, in, "105560").Missing)
		}
	}
}

// TestAssembleLaneAKRCarryOverSurvivors 는 W2a 생존 변이 a4 · a9 · a22 · a3 을 고정함:
//   - a4: 배당 공시 접수번호 날짜가 단계 날짜 전날이면 포함, 당일 · 다음 날이면 dps_filed_after_stage(리뷰 C7 — 사람 결정 2026-12-21
//     「접수번호 날짜 < 판정일」, design D10 151. 그 전 기대값은 당일 포함).
//   - a9 · a22: 필요한 보고서(2025 반기)의 결정적 실패 사유가 결측에 남고, 결측 사유는 정렬됨(조립 순서는 fnltt → 기업개황이라 정렬이 없으면 순서가 뒤집힘).
//   - a3: 가격 통과 0 이면 lane_a_scores 는 null 이 아니라 빈 목록(기록됨 · 0건).
func TestAssembleLaneAKRCarryOverSurvivors(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T, docs dartDocs) StageInput {
		t.Helper()
		in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, "2026-11-16")}
		if err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: docs.resp}, discTestAt), &in); err != nil {
			t.Fatal(err)
		}
		return in
	}
	for rcept, after := range map[string]bool{"20261115000001": false, "20261116000001": true, "20261117000001": true} {
		docs := samsungDocs(t)
		docs.docs["alot 00126380 2025"] = bytes.ReplaceAll(docs.docs["alot 00126380 2025"], []byte(`"rcept_no":"20260310002820"`), []byte(`"rcept_no":"`+rcept+`"`)) // 합성 — 접수번호만 바꿈
		in := run(t, docs)
		s, c := scoreOf(t, in, "005930"), candOf(t, in, "005930")
		if got := slices.Contains(s.Missing, "dps_filed_after_stage"); got != after || (c.Item6 == nil) != after {
			t.Errorf("dps filed %s: after-stage %v item6 nil %v, want %v", rcept[:8], got, c.Item6 == nil, after)
		}
	}
	docs := samsungDocs(t)
	docs.docs["fnltt 00126380 2025 11012"] = []byte(`{"합성":"모양 불일치"}`) // 합성 — 필요 보고서(2025 반기)의 모양 불일치
	delete(docs.docs, "company 00126380")
	s := scoreOf(t, run(t, docs), "005930")
	if !slices.Contains(s.Missing, "fnltt_schema") || !slices.Contains(s.Missing, "company_no_data") || !slices.IsSorted(s.Missing) {
		t.Errorf("missing %v, want fnltt_schema and company_no_data, sorted", s.Missing)
	}
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	none := StageInput{Stage: stageSignals, Day: laneADay(t, MarketKR, "2026-11-16", map[string][]dspec{"105560": noDip}, "105560")}
	if err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: samsungDocs(t).resp}, discTestAt), &none); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(jsonOf(t, none), `"lane_a_scores":[]`) {
		t.Errorf("zero price pass: lane_a_scores not an empty list: %s", jsonOf(t, none.LaneAScores))
	}
}

// TestDiscFormatReasonsMatchClient 는 상태 계층의 형식 오류 사유 이름이 클라이언트의 사유 상수와 같음을 고정함(오프라인 경로 때문에 둘로 둔 값).
func TestDiscFormatReasonsMatchClient(t *testing.T) {
	want := []string{discReasonNotJSON, discReasonSchema, discReasonUnmeasured, discReasonTooLarge}
	if !slices.Equal(discFormatReasons, want) {
		t.Errorf("format reasons %v, want %v", discFormatReasons, want)
	}
	for why, want := range map[string]bool{"fnltt_not_json": true, "company_schema": true, "alot_unmeasured_shape": true, "submissions_body_too_large": true,
		"company_http_status": false, "dps_report_absent": false, "item2_input_missing": false, "score_error": false, "schema": false} {
		if discFormatMiss(why) != want {
			t.Errorf("discFormatMiss(%q) = %v, want %v", why, !want, want)
		}
	}
}
