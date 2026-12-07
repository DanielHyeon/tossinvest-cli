package main

// opendart_audit_test.go 는 감사의견 조회(accnutAdtorNmNdAdtOpinion, design D10 67 · 73)의 해석 · 판정 · 전송 경로를 고정함.
// 성공 경로는 표본 원문 fixture(testdata/disclosure/dart-13~15 · 18~21), 「합성」 · 「파생」이라고 적은 본문은 경계 경로 전용임.
// 판정 편입은 이 로트 밖(W3 몫, D10 73) — 여기서는 해석 · 판정 함수만 봄.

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
	v := dartAuditCurrentVerdict(a)
	if v.Outcome != DartAuditPass || v.Unconfirmed != "" || v.NonCleanWord != "" || v.FilingID != "20260310002820" {
		t.Fatalf("verdict = %+v, want pass", v)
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
	if v := dartAuditCurrentVerdict(a); v.Outcome != DartAuditPass {
		t.Fatalf("verdict = %+v, want pass", v)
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
	v := dartAuditCurrentVerdict(a)
	if v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionAbsent {
		t.Fatalf("verdict = %+v, want unconfirmed %s", v, dartAuditOpinionAbsent)
	}
}

// 경계(파생 · 합성): 행 없음 · 당기 행 없음 · 비적정 낱말 각각(띄어 쓴 표기 포함) · 「적정」 띄어 쓴 표기 · 모르는 표기 ·
// 빈 값 · 공백뿐 · 키 없음 · 당기 두 행이 다름 · 당기 행끼리 우선순위 · 전기만 다른 의견(판정은 당기만, 전기 원문은 보존).
// 아래 의견 문자열은 전부 합성(표본에서 받은 값이 아님) — 실표본 표기는 TestDartAuditNonCleanFixtures 가 봄.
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
		out                 DartAuditOutcome
		reason, word        string
		raw                 string // 비적정일 때 판정에 실린 원문
	}{
		{"rows absent", ty, "00153861", 2023, func([]map[string]any) []map[string]any { return []map[string]any{} }, DartAuditUnconfirmed, dartAuditRowsAbsent, "", ""},
		{"current absent", ty, "00153861", 2023, func(r []map[string]any) []map[string]any { return r[1:] }, DartAuditUnconfirmed, dartAuditCurrentAbsent, "", ""},
		{"합성 적정 의견(띄어 씀) 통과", ty, "00153861", 2023, setCur("적정 의견"), DartAuditPass, "", "", ""},
		{"합성 적정 앞뒤 줄바꿈 · 탭 통과", ty, "00153861", 2023, setCur("\n적정\t "), DartAuditPass, "", "", ""},
		{"합성 부적정", ty, "00153861", 2023, setCur("부적정"), DartAuditNonClean, "", "부적정", "부적정"},
		{"합성 부적정의견", ty, "00153861", 2023, setCur("부적정의견"), DartAuditNonClean, "", "부적정", "부적정의견"},
		{"합성 비적정", ty, "00153861", 2023, setCur("비적정"), DartAuditNonClean, "", "비적정", "비적정"},
		{"합성 한정", ty, "00153861", 2023, setCur("한정"), DartAuditNonClean, "", "한정", "한정"},
		{"합성 한정의견", ty, "00153861", 2023, setCur("한정의견"), DartAuditNonClean, "", "한정", "한정의견"},
		{"합성 의견거절", ty, "00153861", 2023, setCur("의견거절"), DartAuditNonClean, "", "의견거절", "의견거절"},
		{"합성 의견 거절(띄어 씀)", ty, "00153861", 2023, setCur("의견 거절"), DartAuditNonClean, "", "의견거절", "의견 거절"},
		{"합성 의견\n거절(줄바꿈)", ty, "00153861", 2023, setCur("의견\n거절"), DartAuditNonClean, "", "의견거절", "의견\n거절"},
		{"합성 낱말 둘(한정 · 부적정) → 목록 순서 앞 낱말 기록", ty, "00153861", 2023, setCur("(별도)한정의견 (연결)부적정의견"), DartAuditNonClean, "", "부적정", "(별도)한정의견 (연결)부적정의견"},
		{"합성 모르는 표기", ty, "00153861", 2023, setCur("검토의견"), DartAuditUnconfirmed, dartAuditOpinionUnknown, "", ""},
		{"empty", ty, "00153861", 2023, setCur(""), DartAuditUnconfirmed, dartAuditOpinionAbsent, "", ""},
		{"합성 공백뿐", ty, "00153861", 2023, setCur(" \n\t"), DartAuditUnconfirmed, dartAuditOpinionAbsent, "", ""},
		{"key removed", ty, "00153861", 2023, func(r []map[string]any) []map[string]any { delete(r[0], "adt_opinion"); return r }, DartAuditUnconfirmed, dartAuditOpinionAbsent, "", ""},
		{"합성 당기 둘째 행만 한정의견", ss, "00126380", 2025, func(r []map[string]any) []map[string]any { r[1]["adt_opinion"] = "한정의견"; return r }, DartAuditNonClean, "", "한정", "한정의견"},
		{"합성 비적정이 키 없음보다 우선", ss, "00126380", 2025, func(r []map[string]any) []map[string]any {
			delete(r[0], "adt_opinion")
			r[1]["adt_opinion"] = "한정의견"
			return r
		}, DartAuditNonClean, "", "한정", "한정의견"},
		{"합성 비적정이 모르는 표기보다 우선", ss, "00126380", 2025, func(r []map[string]any) []map[string]any {
			r[0]["adt_opinion"] = "검토의견"
			r[1]["adt_opinion"] = "의견거절"
			return r
		}, DartAuditNonClean, "", "의견거절", "의견거절"},
		{"합성 모르는 표기가 키 없음보다 우선", ss, "00126380", 2025, func(r []map[string]any) []map[string]any {
			delete(r[0], "adt_opinion")
			r[1]["adt_opinion"] = "검토의견"
			return r
		}, DartAuditUnconfirmed, dartAuditOpinionUnknown, "", ""},
		{"합성 키 없음 + 통과 = 확인 불가", ss, "00126380", 2025, func(r []map[string]any) []map[string]any { delete(r[1], "adt_opinion"); return r }, DartAuditUnconfirmed, dartAuditOpinionAbsent, "", ""},
		{"합성 전기만 한정(당기 판정만)", ty, "00153861", 2023, func(r []map[string]any) []map[string]any { r[1]["adt_opinion"] = "한정"; return r }, DartAuditPass, "", "", ""},
		{"FY string 적정의견 on taeyoung", ty, "00153861", 2023, setCur("적정의견"), DartAuditPass, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := parseDartAudit(auditDerive(t, tc.fixture, tc.edit), tc.corp, tc.year)
			if err != nil {
				t.Fatal(err)
			}
			v := dartAuditCurrentVerdict(a)
			if v.Outcome != tc.out || v.Unconfirmed != tc.reason || v.NonCleanWord != tc.word || v.OpinionRaw != tc.raw || v.FilingID != a.FilingID {
				t.Fatalf("verdict = %+v, want out=%s reason=%q word=%q raw=%q", v, tc.out, tc.reason, tc.word, tc.raw)
			}
		})
	}
	// 전기 원문 보존(판정에 안 쓰여도 행에 남음)
	a, _ := parseDartAudit(auditDerive(t, ty, func(r []map[string]any) []map[string]any { r[1]["adt_opinion"] = "한정"; return r }), "00153861", 2023)
	if auditOpinionStr(a.Rows[1].Opinion) != "한정" {
		t.Errorf("prior row raw = %q", auditOpinionStr(a.Rows[1].Opinion))
	}
}

// 비적정 실표본(dart-18~21, 2026-12-07 받은 원문 그대로): 당기 의견 표기 · 접수번호 · 행 수 · 기간 이름과 세 갈래 판정.
// dart-19 는 의견 칸에 감사보고서 문단이 통째로 오고(「(별도)의견거절\n\n우리는 …」), 전기 행 문단에는 「적정성」이 들어 있음 — 비적정 우선의 실례.
// dart-21 전기 행(제26기)은 dart-20 당기 행과 같은 「한정의견」 — 이 표본에서 2024 의견이 다음 해 보고서에서도 바뀌지 않음.
func TestDartAuditNonCleanFixtures(t *testing.T) {
	for _, tc := range []struct {
		fixture, corp string
		year          int
		filing        string
		rows          int
		periods       []string // 행마다 기간 이름 원문
		curPrefix     string   // 당기 첫 행 의견 원문 앞부분(짧은 표기는 전체)
		curExact      bool
		word          string
		priorOpinions []string // 당기 밖 행 의견 원문 앞부분(행 순서)
	}{
		{"dart-18-audit-kgmobility-2020-11011.json", "00138242", 2020, "20210323000883", 3,
			[]string{"제59기(당기)", "제58기(전기)", "제57기(전전기)"}, "의견거절", true, "의견거절", []string{"적정", "적정"}},
		{"dart-19-audit-ihq-2023-11011.json", "00154426", 2023, "20240313001724", 3,
			[]string{"제62기 (당기)", "제61기(전기)", "제60기(전전기)"}, "(별도)의견거절\n\n우리는 주식회사 아이에이치큐", false, "의견거절",
			[]string{"(별도)의견거절 주요 감사절차의 제약 등", "적정"}},
		{"dart-20-audit-dynamicdesign-2024-11011.json", "00453488", 2024, "20250321001537", 6,
			[]string{"제26기\n(당기)", "제26기\n(당기)", "제25기\n(전기)", "제25기\n(전기)", "제24기\n(전전기)", "제24기\n(전전기)"},
			"한정의견", true, "한정", []string{"적정의견", "적정의견", "적정의견", "적정의견"}},
		{"dart-21-audit-dynamicdesign-2025-11011.json", "00453488", 2025, "20260323001749", 6,
			[]string{"제27기\n(당기)", "제27기\n(당기)", "제26기\n (전기)", "제26기\n (전기)", "제25기\n (전전기)", "제25기\n (전전기)"},
			"한정의견", true, "한정", []string{"한정의견", "한정의견", "적정의견", "적정의견"}},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			a, err := parseDartAudit(discFixture(t, tc.fixture), tc.corp, tc.year)
			if err != nil {
				t.Fatal(err)
			}
			if a.FilingID != tc.filing || len(a.Rows) != tc.rows {
				t.Fatalf("filing %q rows %d", a.FilingID, len(a.Rows))
			}
			var periods, prior []string
			for _, r := range a.Rows {
				periods = append(periods, r.Period)
				if !strings.Contains(r.Period, dartAuditCurrentMark) {
					prior = append(prior, auditOpinionStr(r.Opinion))
				}
			}
			if !slices.Equal(periods, tc.periods) {
				t.Fatalf("periods = %q", periods)
			}
			if len(prior) != len(tc.priorOpinions) {
				t.Fatalf("prior rows = %d", len(prior))
			}
			for i, p := range tc.priorOpinions {
				if !strings.HasPrefix(prior[i], p) {
					t.Errorf("prior %d = %.60q, want prefix %q", i, prior[i], p)
				}
			}
			cur := auditOpinionStr(a.Rows[0].Opinion)
			if (tc.curExact && cur != tc.curPrefix) || !strings.HasPrefix(cur, tc.curPrefix) {
				t.Fatalf("current opinion = %.80q", cur)
			}
			v := dartAuditCurrentVerdict(a)
			if v.Outcome != DartAuditNonClean || v.NonCleanWord != tc.word || v.OpinionRaw != cur || v.FilingID != tc.filing || v.Unconfirmed != "" {
				t.Fatalf("verdict = %+v", v)
			}
		})
	}
	// dart-19 전기 행 문단에는 「적정」이 들어 있음(「적정성」) — 비적정 낱말을 먼저 보지 않으면 통과로 샘
	a, err := parseDartAudit(discFixture(t, "dart-19-audit-ihq-2023-11011.json"), "00154426", 2023)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(*a.Rows[1].Opinion, "적정성") {
		t.Fatal("dart-19 prior row lost 적정성")
	}
	if out, word, _ := dartAuditClassify(a.Rows[1].Opinion); out != DartAuditNonClean || word != "의견거절" {
		t.Fatalf("dart-19 prior row classify = %s %q, want nonclean 의견거절", out, word)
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
