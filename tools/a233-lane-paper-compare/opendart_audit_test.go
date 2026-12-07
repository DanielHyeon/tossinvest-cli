package main

// opendart_audit_test.go 는 감사의견 조회(accnutAdtorNmNdAdtOpinion, design D10 67)의 해석 · 판정 · 전송 경로를 고정함.
// 성공 경로는 표본 원문 fixture(testdata/disclosure/dart-13~15), 「합성」 · 「파생」이라고 적은 본문은 경계 경로 전용임.
// 판정 편입은 이 로트 밖(D10 67 「판정 편입은 표본 확인 다음」) — 여기서는 해석 · 판정 함수만 봄.

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

const pathDartAudit = dartHost + "/api/accnutAdtorNmNdAdtOpinion.json"

// auditDerive 는 fixture 의 list 행을 고쳐 새 본문을 만듦(파생 — 숫자 · 문구를 지어내지 않고 원문 행을 바꾸거나 지움).
func auditDerive(t *testing.T, name string, edit func(rows []map[string]any) []map[string]any) []byte {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(discFixture(t, name), &d); err != nil {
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

func auditOpinionStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// 삼성 2025 사업보고서(dart-13): 행 6(당기 · 전기 · 전전기 각 2 — 두 행을 가르는 필드 없음), 의견 「적정의견」, 기간 이름은 연도가 아닌 원문 그대로.
func TestDartAuditSamsungFYFixture(t *testing.T) {
	a, err := parseDartAudit(discFixture(t, "dart-13-audit-samsung-2025-11011.json"), "00126380", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if a.FilingID != "20260310002820" || a.SettlementDate != "2025-12-31" || len(a.Rows) != 6 {
		t.Fatalf("header = %q %q rows %d", a.FilingID, a.SettlementDate, len(a.Rows))
	}
	r := a.Rows[0]
	if r.Period != "제57기 \n(당기)" || r.Auditor != "삼정회계법인" || auditOpinionStr(r.Opinion) != "적정의견" ||
		r.Special != "-" || r.Emphasis != "해당사항 없음" || !strings.HasPrefix(r.KeyAudit, "1. 건설중인자산의 감가상각개시시점 평가\n") {
		t.Fatalf("row 0 = %+v", r)
	}
	if a.Rows[4].Period != "제55기\n(전전기)" {
		t.Errorf("row 4 period = %q", a.Rows[4].Period)
	}
	v := dartAuditCurrentClean(a)
	if !v.Clean || v.Unconfirmed != "" || v.FilingID != "20260310002820" {
		t.Fatalf("verdict = %+v, want clean", v)
	}
}

// 태영건설 2023 사업보고서(dart-14): 받은 것은 2024-09-27 접수본이고 당기 의견은 「적정」(의견거절 모양은 이 표본에 없음).
// 연도마다 감사인이 다른 것 · 강조사항 원문이 그대로 남음.
func TestDartAuditTaeyoungFixture(t *testing.T) {
	a, err := parseDartAudit(discFixture(t, "dart-14-audit-taeyoung-2023-11011.json"), "00153861", 2023)
	if err != nil {
		t.Fatal(err)
	}
	if a.FilingID != "20240927000935" || a.SettlementDate != "2023-12-31" || len(a.Rows) != 3 {
		t.Fatalf("header = %q %q rows %d", a.FilingID, a.SettlementDate, len(a.Rows))
	}
	got := []string{}
	for _, r := range a.Rows {
		got = append(got, r.Period+"|"+r.Auditor+"|"+auditOpinionStr(r.Opinion))
	}
	want := []string{"제51기(당기)|삼정회계법인|적정", "제50기(전기)|안진회계법인|적정", "제49기(전전기)|안진회계법인|적정"}
	if !slices.Equal(got, want) {
		t.Fatalf("rows = %q, want %q", got, want)
	}
	if !strings.HasPrefix(a.Rows[0].Emphasis, "(1) 상장폐지사유발생\n") {
		t.Errorf("emphasis = %q", a.Rows[0].Emphasis)
	}
	if v := dartAuditCurrentClean(a); !v.Clean {
		t.Fatalf("verdict = %+v, want clean", v)
	}
}

// 삼성 2026 반기보고서(dart-15): 당기 행에는 adt_opinion 키 자체가 없음(nil), 전기 · 전전기 행에만 「적정의견」 → 당기 확인 불가.
func TestDartAuditHalfYearCurrentHasNoOpinion(t *testing.T) {
	a, err := parseDartAudit(discFixture(t, "dart-15-audit-samsung-2026-11012.json"), "00126380", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Rows) != 6 || a.SettlementDate != "2026-06-30" {
		t.Fatalf("rows %d settlement %q", len(a.Rows), a.SettlementDate)
	}
	if a.Rows[0].Period != "제58기 반기\n(당기)" || a.Rows[0].Opinion != nil || a.Rows[1].Opinion != nil {
		t.Fatalf("current rows = %+v %+v, want opinion nil", a.Rows[0], a.Rows[1])
	}
	if auditOpinionStr(a.Rows[2].Opinion) != "적정의견" {
		t.Fatalf("prior row opinion = %q", auditOpinionStr(a.Rows[2].Opinion))
	}
	v := dartAuditCurrentClean(a)
	if v.Clean || v.Unconfirmed != dartAuditOpinionAbsent {
		t.Fatalf("verdict = %+v, want unconfirmed %s", v, dartAuditOpinionAbsent)
	}
}

// 경계: 행 없음 · 당기 행 없음 · 모르는 문자열(표본에 없는 의견은 「적정」 아님 · 「부적정」도 아님 → 확인 불가, 원문 보존) ·
// 빈 값 · 공백 붙은 값 · 당기 두 행이 다름 · 전기만 다른 의견(판정은 당기만, 전기 원문은 보존).
func TestDartAuditVerdictBoundaries(t *testing.T) {
	const ty = "dart-14-audit-taeyoung-2023-11011.json"
	const ss = "dart-13-audit-samsung-2025-11011.json"
	setCur := func(v any) func([]map[string]any) []map[string]any {
		return func(rows []map[string]any) []map[string]any { rows[0]["adt_opinion"] = v; return rows }
	}
	for _, tc := range []struct {
		name, fixture, corp string
		year                int
		edit                func([]map[string]any) []map[string]any
		clean               bool
		reason              string
		row0                string // 당기 첫 행 의견 원문(보존 확인), 빈 값이면 안 봄
	}{
		{"rows absent", ty, "00153861", 2023, func([]map[string]any) []map[string]any { return []map[string]any{} }, false, dartAuditRowsAbsent, ""},
		{"current absent", ty, "00153861", 2023, func(r []map[string]any) []map[string]any { return r[1:] }, false, dartAuditCurrentAbsent, ""},
		{"unknown 의견거절", ty, "00153861", 2023, setCur("의견거절"), false, dartAuditOpinionUnknown, "의견거절"},
		{"unknown 한정", ty, "00153861", 2023, setCur("한정"), false, dartAuditOpinionUnknown, "한정"},
		{"trailing space", ty, "00153861", 2023, setCur("적정 "), false, dartAuditOpinionUnknown, "적정 "},
		{"empty", ty, "00153861", 2023, setCur(""), false, dartAuditOpinionAbsent, ""},
		{"key removed", ty, "00153861", 2023, func(r []map[string]any) []map[string]any { delete(r[0], "adt_opinion"); return r }, false, dartAuditOpinionAbsent, ""},
		{"current pair disagrees", ss, "00126380", 2025, func(r []map[string]any) []map[string]any { r[1]["adt_opinion"] = "한정의견"; return r }, false, dartAuditOpinionUnknown, "적정의견"},
		{"unknown beats absent", ss, "00126380", 2025, func(r []map[string]any) []map[string]any {
			delete(r[0], "adt_opinion")
			r[1]["adt_opinion"] = "한정의견"
			return r
		}, false, dartAuditOpinionUnknown, ""},
		{"prior differs only", ty, "00153861", 2023, func(r []map[string]any) []map[string]any { r[1]["adt_opinion"] = "한정"; return r }, true, "", "적정"},
		{"FY string 적정의견 on taeyoung", ty, "00153861", 2023, setCur("적정의견"), true, "", "적정의견"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := parseDartAudit(auditDerive(t, tc.fixture, tc.edit), tc.corp, tc.year)
			if err != nil {
				t.Fatal(err)
			}
			v := dartAuditCurrentClean(a)
			if v.Clean != tc.clean || v.Unconfirmed != tc.reason {
				t.Fatalf("verdict = %+v, want clean=%v reason=%q", v, tc.clean, tc.reason)
			}
			if tc.row0 != "" && auditOpinionStr(a.Rows[0].Opinion) != tc.row0 {
				t.Errorf("row 0 opinion = %q, want raw %q", auditOpinionStr(a.Rows[0].Opinion), tc.row0)
			}
		})
	}
	// 전기 원문 보존(판정에 안 쓰여도 행에 남음)
	a, _ := parseDartAudit(auditDerive(t, ty, func(r []map[string]any) []map[string]any { r[1]["adt_opinion"] = "한정"; return r }), "00153861", 2023)
	if auditOpinionStr(a.Rows[1].Opinion) != "한정" {
		t.Errorf("prior row raw = %q", auditOpinionStr(a.Rows[1].Opinion))
	}
}

// 행이 요청과 다르면 해석 오류(고르지 않음): corp_code · 접수번호 · 결산일 모양 · 결산일 연도.
func TestDartAuditRowsMustMatchRequest(t *testing.T) {
	const ty = "dart-14-audit-taeyoung-2023-11011.json"
	body := discFixture(t, ty)
	if _, err := parseDartAudit(body, "00126380", 2023); err == nil {
		t.Error("corp_code mismatch accepted")
	}
	if _, err := parseDartAudit(body, "00153861", 2024); err == nil {
		t.Error("stlm_dt year mismatch accepted")
	}
	for name, edit := range map[string]func([]map[string]any) []map[string]any{
		"rcept differs": func(r []map[string]any) []map[string]any { r[2]["rcept_no"] = "20240927000936"; return r },
		"stlm shape":    func(r []map[string]any) []map[string]any { r[1]["stlm_dt"] = "20231231"; return r },
		"stlm differs":  func(r []map[string]any) []map[string]any { r[1]["stlm_dt"] = "2023-06-30"; return r },
	} {
		if _, err := parseDartAudit(auditDerive(t, ty, edit), "00153861", 2023); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := parseDartAudit([]byte(`{"status":"000","list":{}}`), "00153861", 2023); err == nil {
		t.Error("list object accepted") // 합성
	}
}

// 전송: 질의는 정확히 corp_code · bsns_year · reprt_code(+키), 013 은 그 요청만 확인 불가(걸쇠 없음), 020 은 걸쇠,
// 보고서 코드 · 모양 밖 인자는 요청 전에 거절, 호출 상한은 기존 경로 그대로, 해석 오류는 schema 사유.
func TestDartAuditOpinionClient(t *testing.T) {
	ctx := context.Background()
	f := newDiscFake(t)
	f.route(pathDartAudit, discFakeRoute{body: discFixture(t, "dart-14-audit-taeyoung-2023-11011.json")})
	c := newTestDiscClient(t, f, 2, 1)
	a, err := c.dartAuditOpinion(ctx, "00153861", 2023, dartReprtFY)
	if err != nil || len(a.Rows) != 3 {
		t.Fatalf("audit = %+v, %v", a, err)
	}
	seen := f.requests()
	if len(seen) != 1 || seen[0].Method != "GET" || seen[0].Host != dartHost || seen[0].Path != "/api/accnutAdtorNmNdAdtOpinion.json" {
		t.Fatalf("seen = %+v", seen)
	}
	q := seen[0].Query
	if len(q) != 4 || q.Get("corp_code") != "00153861" || q.Get("bsns_year") != "2023" || q.Get("reprt_code") != "11011" || q.Get("crtfc_key") != fakeDartKey {
		t.Fatalf("query = %v", q)
	}
	// 요청 전 거절: 0 요청 증가
	for _, bad := range []struct {
		corp  string
		year  int
		reprt string
	}{{"00153861", 2023, "11010"}, {"0015386", 2023, dartReprtFY}, {"00153861", 1999, dartReprtFY}} {
		if _, err := c.dartAuditOpinion(ctx, bad.corp, bad.year, bad.reprt); err == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
	if len(f.requests()) != 1 {
		t.Fatalf("rejected args sent requests: %d", len(f.requests()))
	}
	// 해석 오류(연도 불일치) → schema, 그리고 상한 2 에 닿으면 call_cap
	if _, err := c.dartAuditOpinion(ctx, "00153861", 2024, dartReprtFY); discReason(t, err) != discReasonSchema {
		t.Fatalf("year mismatch reason = %v", err)
	}
	if _, err := c.dartAuditOpinion(ctx, "00153861", 2023, dartReprtFY); discReason(t, err) != discReasonCallCap {
		t.Fatalf("cap reason = %v", err)
	}

	for _, tc := range []struct {
		status  string
		latched bool
	}{{"013", false}, {"020", true}} {
		f := newDiscFake(t)
		f.route(pathDartAudit, discFakeRoute{body: []byte(`{"status":"` + tc.status + `","message":"합성"}`)})
		c := newTestDiscClient(t, f, 5, 1)
		_, err := c.dartAuditOpinion(ctx, "00153861", 2023, dartReprtFY)
		var de *discError
		if !errors.As(err, &de) || de.Reason != discReasonDartStatus || de.Detail != tc.status {
			t.Fatalf("status %s: err = %v", tc.status, err)
		}
		if (c.dart.stopped != "") != tc.latched {
			t.Errorf("status %s: latched %q", tc.status, c.dart.stopped)
		}
	}
}
