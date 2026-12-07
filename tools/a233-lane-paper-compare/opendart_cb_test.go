package main

// opendart_cb_test.go 는 전환사채권 발행결정 조회(cvbdIsDecsn, design D10 69)의 해석 · 규모 ÷ 자기자본 · 전송 경로를 고정함.
// 성공 경로는 표본 원문 fixture(testdata/disclosure/dart-16 · 17), 「합성」 · 「파생」이라고 적은 본문은 경계 경로 전용임.
// 판정 편입(논리 손절 · 재무 필터 · CandidateB · FinInput)은 이 로트 밖 — 여기서는 해석 · 계산 함수만 봄.

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"testing"
)

const (
	pathDartCB    = dartHost + "/api/cvbdIsDecsn.json"
	cbFixtureLnF  = "dart-16-cvbd-lnf-20251207-20261207.json"
	cbFixtureNone = "dart-17-cvbd-samsung-20251207-20261207.json"
	cbCorpLnF     = "00398701"
)

// cbDerive 는 fixture 의 list 행을 고쳐 새 본문을 만듦(파생 — 원문 행의 값을 바꾸거나 지움).
func cbDerive(t *testing.T, edit func(rows []map[string]any) []map[string]any) []byte {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(discFixture(t, cbFixtureLnF), &d); err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	for _, r := range d["list"].([]any) {
		rows = append(rows, r.(map[string]any))
	}
	d["list"] = edit(rows)
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func cbFace(d DartCBDecision) string {
	if d.FaceValue == nil {
		return "<nil>"
	}
	return d.FaceValue.String()
}

// 엘앤에프 12개월(dart-16): 5건, 접수번호가 건마다 다름, 권면총액은 세 자리 쉼표 원화 정수,
// 첫 건은 해외전환사채(해외 권면 · 통화 · 기준환율 원문 보존, 원화 권면총액은 응답 값 그대로 — 환산하지 않음).
func TestDartCBLnFFixture(t *testing.T) {
	ds, err := parseDartCBDecisions(discFixture(t, cbFixtureLnF), cbCorpLnF)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, d := range ds {
		got = append(got, d.FilingID+"|"+d.BoardDate+"|"+d.Series+"|"+d.FaceValueRaw+"|"+cbFace(d)+"|"+d.Unknown)
	}
	want := []string{
		"20261202000450|2026년 12월 01일|13|266,740,000,000|266740000000|",
		"20261126000724|2026년 11월 26일|11|16,000,000,000|16000000000|",
		"20261126000731|2026년 11월 26일|12|4,000,000,000|4000000000|",
		"20261119000274|2026년 11월 19일|9|121,200,000,000|121200000000|",
		"20261126000706|2026년 11월 19일|10|30,300,000,000|30300000000|",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("decisions =\n%q\nwant\n%q", got, want)
	}
	o := ds[0]
	if o.OverseasFaceRaw != "200,000,000" || o.OverseasCurrency != "USD" || o.OverseasRate != "1,334" {
		t.Fatalf("overseas raw = %q %q %q", o.OverseasFaceRaw, o.OverseasCurrency, o.OverseasRate)
	}
	if ds[1].OverseasCurrency != "-" || ds[1].OverseasFaceRaw != "-" {
		t.Errorf("domestic overseas raw = %q %q", ds[1].OverseasFaceRaw, ds[1].OverseasCurrency)
	}
}

// 목록(list.json, dart-08)과 맞추는 키: 같은 rcept_no. 목록에 원 공시(20261201000440)와 기재정정(20261202000450)이
// 둘 다 있지만 발행결정 응답에는 기재정정 접수번호 하나만 옴 — 원 공시 접수번호로는 규모를 못 찾음(W3 배선 때 주의).
func TestDartCBFilingIDMatchesListAmendmentOnly(t *testing.T) {
	p, err := parseDartListPage(discFixture(t, "dart-08-list-b-page1.json"), 1)
	if err != nil {
		t.Fatal(err)
	}
	m := newDartCBList()
	addConvertibleBonds(m, p.Rows)
	listIDs := []string{}
	for _, f := range m.Filings["066970"] {
		listIDs = append(listIDs, f.FilingID)
	}
	if !slices.Equal(listIDs, []string{"20261202000450", "20261201000440"}) {
		t.Fatalf("list ids = %q", listIDs)
	}
	ds, err := parseDartCBDecisions(discFixture(t, cbFixtureLnF), cbCorpLnF)
	if err != nil {
		t.Fatal(err)
	}
	matched := []string{}
	for _, id := range listIDs {
		if i := slices.IndexFunc(ds, func(d DartCBDecision) bool { return d.FilingID == id }); i >= 0 {
			matched = append(matched, id)
		}
	}
	if !slices.Equal(matched, []string{"20261202000450"}) {
		t.Fatalf("matched = %q, want amendment only", matched)
	}
}

// 경계: 권면총액 키 없음 · 빈 값 · 「-」 → absent, 원화 권면총액 없이 해외 통화만 → foreign_only(환산 안 함),
// 표본에서 못 본 모양(쉼표 없음 · 잘못 묶은 쉼표 · 부호 · 단위 글자 · 공백 · 0 · 소수) → unrecognized. 어느 경우도 0 으로 채우지 않음.
func TestDartCBFaceValueBoundaries(t *testing.T) {
	setFace := func(v any) func([]map[string]any) []map[string]any {
		return func(r []map[string]any) []map[string]any { r[1]["bd_fta"] = v; return r }
	}
	for _, tc := range []struct {
		name   string
		edit   func([]map[string]any) []map[string]any
		reason string
		raw    string
	}{
		{"key removed", func(r []map[string]any) []map[string]any { delete(r[1], "bd_fta"); return r }, dartCBFaceAbsent, ""},
		{"empty", setFace(""), dartCBFaceAbsent, ""},
		{"dash", setFace("-"), dartCBFaceAbsent, "-"},
		{"foreign only", func(r []map[string]any) []map[string]any { r[0]["bd_fta"] = "-"; return r[:1] }, dartCBFaceForeignOnly, "-"},
		{"no comma", setFace("16000000000"), dartCBFaceUnrecognized, "16000000000"},
		{"bad grouping", setFace("16,0000,000"), dartCBFaceUnrecognized, "16,0000,000"},
		{"negative", setFace("-16,000,000,000"), dartCBFaceUnrecognized, "-16,000,000,000"},
		{"unit suffix", setFace("16,000,000,000원"), dartCBFaceUnrecognized, "16,000,000,000원"},
		{"space", setFace(" 16,000,000,000"), dartCBFaceUnrecognized, " 16,000,000,000"},
		{"zero", setFace("0"), dartCBFaceUnrecognized, "0"},
		{"decimal", setFace("16,000.5"), dartCBFaceUnrecognized, "16,000.5"},
		{"leading zero", setFace("016,000"), dartCBFaceUnrecognized, "016,000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ds, err := parseDartCBDecisions(cbDerive(t, tc.edit), cbCorpLnF)
			if err != nil {
				t.Fatal(err)
			}
			d := ds[len(ds)-1]
			if tc.name != "foreign only" {
				d = ds[1]
			}
			if d.FaceValue != nil || d.Unknown != tc.reason || d.FaceValueRaw != tc.raw {
				t.Fatalf("decision = face %s unknown %q raw %q, want nil %q %q", cbFace(d), d.Unknown, d.FaceValueRaw, tc.reason, tc.raw)
			}
			if r, why := dartCBFaceToEquity(d, big.NewRat(1, 1)); r != nil || why != tc.reason {
				t.Fatalf("ratio = %v %q, want nil %q", r, why, tc.reason)
			}
		})
	}
	// 숫자 모양은 그대로인데 bd_fta 가 숫자 JSON 값이면 해석 오류(표본은 문자열뿐)
	if _, err := parseDartCBDecisions(cbDerive(t, setFace(1000)), cbCorpLnF); err == nil {
		t.Error("numeric bd_fta accepted")
	}
}

// 응답 모양: 행 없음 → 0건(오류 아님), 행의 회사가 요청과 다름 · 접수번호 모양 밖 · list 가 배열 아님 → 해석 오류(고르지 않음).
func TestDartCBRowsMustMatchRequest(t *testing.T) {
	ds, err := parseDartCBDecisions(cbDerive(t, func([]map[string]any) []map[string]any { return []map[string]any{} }), cbCorpLnF)
	if err != nil || len(ds) != 0 {
		t.Fatalf("empty list = %v, %v", ds, err)
	}
	if _, err := parseDartCBDecisions(discFixture(t, cbFixtureLnF), "00126380"); err == nil {
		t.Error("corp_code mismatch accepted")
	}
	for name, edit := range map[string]func([]map[string]any) []map[string]any{
		"rcept short":   func(r []map[string]any) []map[string]any { r[2]["rcept_no"] = "2026112600073"; return r },
		"rcept missing": func(r []map[string]any) []map[string]any { delete(r[2], "rcept_no"); return r },
		"corp one row":  func(r []map[string]any) []map[string]any { r[3]["corp_code"] = "00126380"; return r },
	} {
		if _, err := parseDartCBDecisions(cbDerive(t, edit), cbCorpLnF); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := parseDartCBDecisions([]byte(`{"status":"000","list":{}}`), cbCorpLnF); err == nil {
		t.Error("list object accepted") // 합성
	}
}

// 규모 ÷ 자기자본: 정확한 유리수, 자기자본 결측 · 0 · 음수면 비율 없음 + 사유, 권면총액 미상이면 그 사유.
func TestDartCBFaceToEquity(t *testing.T) {
	ds, err := parseDartCBDecisions(discFixture(t, cbFixtureLnF), cbCorpLnF)
	if err != nil {
		t.Fatal(err)
	}
	r, why := dartCBFaceToEquity(ds[0], big.NewRat(1_000_000_000_000, 1)) // 자기자본 1조(합성)
	if r == nil || why != "" || r.Cmp(big.NewRat(26674, 100000)) != 0 {
		t.Fatalf("ratio = %v %q, want 26674/100000", r, why)
	}
	r, why = dartCBFaceToEquity(ds[2], big.NewRat(3, 1)) // 4,000,000,000 / 3 — 나누어떨어지지 않아도 정확한 값
	if r == nil || why != "" || r.Cmp(big.NewRat(4_000_000_000, 3)) != 0 {
		t.Fatalf("ratio = %v %q", r, why)
	}
	for _, tc := range []struct {
		name   string
		equity *big.Rat
		reason string
	}{{"absent", nil, dartCBEquityAbsent}, {"zero", big.NewRat(0, 1), dartCBEquityNotPositive}, {"negative", big.NewRat(-5, 1), dartCBEquityNotPositive}} {
		if r, why := dartCBFaceToEquity(ds[0], tc.equity); r != nil || why != tc.reason {
			t.Errorf("%s: ratio = %v %q, want nil %q", tc.name, r, why, tc.reason)
		}
	}
	// 계산이 인자를 바꾸지 않음(자기자본 · 권면총액 값 그대로)
	eq := big.NewRat(7, 1)
	before := ds[1].FaceValue.String()
	dartCBFaceToEquity(ds[1], eq)
	if eq.Cmp(big.NewRat(7, 1)) != 0 || ds[1].FaceValue.String() != before {
		t.Error("inputs mutated")
	}
}

// 전송: 질의는 정확히 corp_code · bgn_de · end_de(+키), 삼성 표본 013 은 그 요청만 확인 불가(걸쇠 없음),
// 020 은 걸쇠, 모양 밖 인자(회사 코드 · 날짜 · 없는 날 · 시작 > 끝)는 요청 전에 거절, 해석 오류는 schema, 상한은 기존 경로 그대로.
func TestDartCBDecisionsClient(t *testing.T) {
	ctx := context.Background()
	f := newDiscFake(t)
	f.route(pathDartCB, discFakeRoute{body: discFixture(t, cbFixtureLnF)})
	c := newTestDiscClient(t, f, 2, 1)
	ds, err := c.dartCBDecisions(ctx, cbCorpLnF, "20251207", "20261207")
	if err != nil || len(ds) != 5 {
		t.Fatalf("decisions = %d, %v", len(ds), err)
	}
	seen := f.requests()
	if len(seen) != 1 || seen[0].Method != "GET" || seen[0].Host != dartHost || seen[0].Path != "/api/cvbdIsDecsn.json" {
		t.Fatalf("seen = %+v", seen)
	}
	q := seen[0].Query
	if len(q) != 4 || q.Get("corp_code") != cbCorpLnF || q.Get("bgn_de") != "20251207" || q.Get("end_de") != "20261207" || q.Get("crtfc_key") != fakeDartKey {
		t.Fatalf("query = %v", q)
	}
	for _, bad := range [][3]string{
		{"0039870", "20251207", "20261207"}, {cbCorpLnF, "2025-12-07", "20261207"}, {cbCorpLnF, "20251207", "20261332"},
		{cbCorpLnF, "20261207", "20251207"},
	} {
		if _, err := c.dartCBDecisions(ctx, bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if len(f.requests()) != 1 {
		t.Fatalf("rejected args sent requests: %d", len(f.requests()))
	}
	// 해석 오류(회사 불일치) → schema, 그리고 상한 2 에 닿으면 call_cap
	if _, err := c.dartCBDecisions(ctx, "00126380", "20251207", "20261207"); discReason(t, err) != discReasonSchema {
		t.Fatalf("corp mismatch reason = %v", err)
	}
	if _, err := c.dartCBDecisions(ctx, cbCorpLnF, "20251207", "20261207"); discReason(t, err) != discReasonCallCap {
		t.Fatalf("cap reason = %v", err)
	}

	for _, tc := range []struct {
		body    []byte
		status  string
		latched bool
	}{{discFixture(t, cbFixtureNone), "013", false}, {[]byte(`{"status":"020","message":"합성"}`), "020", true}} {
		f := newDiscFake(t)
		f.route(pathDartCB, discFakeRoute{body: tc.body})
		c := newTestDiscClient(t, f, 5, 1)
		_, err := c.dartCBDecisions(ctx, "00126380", "20251207", "20261207")
		var de *discError
		if !errors.As(err, &de) || de.Reason != discReasonDartStatus || de.Detail != tc.status {
			t.Fatalf("status %s: err = %v", tc.status, err)
		}
		if (c.dart.stopped != "") != tc.latched {
			t.Errorf("status %s: latched %q", tc.status, c.dart.stopped)
		}
	}
}
