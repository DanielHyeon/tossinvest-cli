package main

// w3ca7_test.go 는 W3c-A7(사람 결정 D10 99 — 2026-12-10 「권장대로」)의 시험임.
//   ① 빈 칸 건너뛰기: 당기 행 중 의견 없음(audit_opinion_absent 갈래) + 감사인이 NFKC · 공백 제거 뒤 빈 값 또는 「-」 인 행은 판정에서 뺌.
//      당기 행이 있는데 전부 빈 칸이면 확인 불가 audit_opinion_absent(새 사유 코드 없음).
//   ② 당기 표지: 기간 이름을 NFKC 뒤 유니코드 공백을 모두 지운 글자열에 「(당기)」 또는 「(당)기」 가 들어 있으면 당기 행.
//      (W3c-A8 — D10 100 ⑵ 부터 「(당)기」 는 라벨 끝일 때만 — TestW3ca7SplitMarkBoundaries 의 두 줄 기대값을 뒤집음.)
// 기대값 출처: design.md D10 99 의 「Manager 가 채운 것」 · analysis/measurements/w3ca7-premeasure.txt([1] 짝 구성 · [3] 새로 잡히는 표기 · 여전히 못 잡는 표기).
// 기간 이름은 실제 표기의 숫자만 바꾼 모양(사전 측정 [3] — 숫자는 N 으로 실렸으므로 57 · 56 · 55 를 넣음). 감사인 이름은 지어낸 것(「가나회계법인」).
// 회사명 · 종목코드 · 실제 공시 문장 없음. 실호출 0.

import (
	"strings"
	"testing"
)

const (
	w3ca7Cur   = "제57기\n(당기)"  // 지금도 잡히는 당기 표기(사전 측정 [3] 의 기본 꼴)
	w3ca7Prior = "제56기\n(전기)"  // 전기
	w3ca7PP    = "제55기\n(전전기)" // 전전기
	w3ca7Firm  = "가나회계법인"      // 지어낸 감사인 이름
)

func w3ca7Op(s string) *string { return &s }

// w3ca7Row 는 기간 · 의견 · 감사인 셋만 채운 행임(강조사항 · 핵심감사사항 칸은 판정에 쓰지 않음 — D10 99).
func w3ca7Row(period string, op *string, auditor string) DartAuditRow {
	return DartAuditRow{Period: period, Opinion: op, Auditor: auditor}
}

// w3ca7Blanks 는 빈 칸 행의 모양 전부임 — 의견 쪽 빈 값 셋(nil · 빈 문자열 · 공백뿐) × 감사인 쪽 빈 값 다섯(「-」 · 전각 「－」 · 공백 낀 「 - 」 · 빈 문자열 · 공백뿐).
// 실제 자료는 전부 의견 키 없음/빈 값 + 감사인 「-」 임(사전 측정 [1] 「의견 absent 감사인 -」 639행).
func w3ca7Blanks(period string) []DartAuditRow {
	var out []DartAuditRow
	for _, op := range []*string{nil, w3ca7Op(""), w3ca7Op(" \n\t")} {
		for _, au := range []string{"-", "－", " - ", "", " \n\t"} {
			out = append(out, w3ca7Row(period, op, au))
		}
	}
	return out
}

func w3ca7Verdict(rows ...DartAuditRow) DartAuditVerdict {
	return dartAuditCurrentVerdict(DartAudit{FilingID: "20260310000001", Rows: rows})
}

func w3ca7Same(a, b DartAuditVerdict) bool {
	return a.Outcome == b.Outcome && a.Unconfirmed == b.Unconfirmed && a.NonCleanWord == b.NonCleanWord &&
		a.OpinionRaw == b.OpinionRaw && a.OpinionSentence == b.OpinionSentence && a.FilingID == b.FilingID
}

// TestW3ca7BlankRowTable 은 ① 표임 — 사전 측정 [1] 의 실제 짝 구성을 전부 덮음(빈 칸 모양마다 되풀이).
func TestW3ca7BlankRowTable(t *testing.T) {
	pass, firm := w3ca7Op("적정의견"), w3ca7Firm
	cur := func(op *string) DartAuditRow { return w3ca7Row(w3ca7Cur, op, firm) }
	for _, b := range w3ca7Blanks(w3ca7Cur) {
		for _, tc := range []struct {
			name   string
			rows   []DartAuditRow
			out    DartAuditOutcome
			reason string
		}{
			// 594 회사의 모양: 당기 두 행 중 하나가 빈 칸, 다른 하나가 적정 → 통과(사전 측정 [2] ① 「확인 불가(의견 없음) → 통과」)
			{"pass then blank", []DartAuditRow{cur(pass), b}, DartAuditPass, ""},
			{"blank then pass", []DartAuditRow{b, cur(pass)}, DartAuditPass, ""},
			// 당기 행이 전부 빈 칸 → 확인 불가 audit_opinion_absent(사전 측정 [2] 「확인 불가(당기 행이 전부 빈 칸)」 3 회사)
			{"blank blank", []DartAuditRow{b, b}, DartAuditUnconfirmed, dartAuditOpinionAbsent},
			{"blank only", []DartAuditRow{b}, DartAuditUnconfirmed, dartAuditOpinionAbsent},
			// 모르는 표기는 빈 칸이 있어도 확인 불가 audit_opinion_unrecognized
			{"unknown then blank", []DartAuditRow{cur(w3ca7Op("검토의견")), b}, DartAuditUnconfirmed, dartAuditOpinionUnknown},
			// 의견 없음 + 감사인 값 있음은 빈 칸 아님(사전 측정 [1] 감사인 이름 46행 · 「해당사항없음」 류 13행 — D10 99 「넣지 않는 것」)
			{"pass then absent with firm", []DartAuditRow{cur(pass), cur(nil)}, DartAuditUnconfirmed, dartAuditOpinionAbsent},
			{"absent with firm then blank", []DartAuditRow{cur(nil), b}, DartAuditUnconfirmed, dartAuditOpinionAbsent},
			{"pass then absent 해당사항없음", []DartAuditRow{cur(pass), w3ca7Row(w3ca7Cur, nil, "해당사항없음")}, DartAuditUnconfirmed, dartAuditOpinionAbsent},
			{"pass then absent 해당없음", []DartAuditRow{cur(pass), w3ca7Row(w3ca7Cur, nil, "해당없음")}, DartAuditUnconfirmed, dartAuditOpinionAbsent},
			// 의견이 있으면 감사인이 「-」 여도 그 의견으로 판정(사전 측정 [1] 「의견 pass 감사인 -」 3행)
			{"pass with dash auditor then pass", []DartAuditRow{w3ca7Row(w3ca7Cur, pass, "-"), cur(pass)}, DartAuditPass, ""},
			// 당기 네 행(사전 측정 [3] 당기 행 4 인 회사 39)
			{"pass pass pass blank", []DartAuditRow{cur(pass), cur(pass), cur(pass), b}, DartAuditPass, ""},
		} {
			v := w3ca7Verdict(tc.rows...)
			if v.Outcome != tc.out || v.Unconfirmed != tc.reason {
				t.Errorf("%s (blank opinion!=nil %v auditor=%q): %+v, want %s %q", tc.name, b.Opinion != nil, b.Auditor, v, tc.out, tc.reason)
			}
		}
		// 비적정은 빈 칸이 있어도 비적정 — 낱말 · 원문 · 문장 기록은 빈 칸 없는 판정과 같음
		for _, tc := range []struct {
			name, op, word string
			blankFirst     bool
		}{{"한정의견 then blank", "한정의견", "한정", false}, {"blank then 의견거절", "의견거절", "의견거절", true}} {
			nc := cur(w3ca7Op(tc.op))
			rows := []DartAuditRow{nc, b}
			if tc.blankFirst {
				rows = []DartAuditRow{b, nc}
			}
			v, alone := w3ca7Verdict(rows...), w3ca7Verdict(nc)
			if v.Outcome != DartAuditNonClean || v.NonCleanWord != tc.word || v.OpinionRaw != tc.op || v.OpinionSentence == "" || !w3ca7Same(v, alone) {
				t.Errorf("%s: %+v, want nonclean %s like %+v", tc.name, v, tc.word, alone)
			}
		}
		// 모르는 표기의 원문 문장도 빈 칸 없는 판정과 같음
		if v, alone := w3ca7Verdict(cur(w3ca7Op("검토의견")), b), w3ca7Verdict(cur(w3ca7Op("검토의견"))); !w3ca7Same(v, alone) {
			t.Errorf("unknown + blank %+v, alone %+v", v, alone)
		}
	}
}

// TestW3ca7BlankAuditorShapes 는 감사인 칸의 빈 칸 판정 경계임 — 빈 값 · 「-」 한 글자(NFKC 뒤 — 전각 「－」 포함, 공백 지운 뒤)만 빈 칸.
// 다른 대시(「–」 · 「—」) · 「--」 · 「없음」 · 「해당사항없음」 · 「해당없음」 은 문서가 이름 대지 않았으므로 빈 칸 아님 → 의견 없음 확인 불가 그대로.
func TestW3ca7BlankAuditorShapes(t *testing.T) {
	pass := w3ca7Row(w3ca7Cur, w3ca7Op("적정의견"), w3ca7Firm)
	for _, au := range []string{"-", "－", " - ", "\n-\t", "", " ", " \n\t", "　-　"} {
		for _, op := range []*string{nil, w3ca7Op(" \n\t")} {
			if v := w3ca7Verdict(pass, w3ca7Row(w3ca7Cur, op, au)); v.Outcome != DartAuditPass {
				t.Errorf("auditor %q opinion nil=%v should be blank → pass, got %+v", au, op == nil, v)
			}
		}
	}
	for _, au := range []string{"–", "—", "--", "- -", "없음", "해당사항없음", "해당없음", "해당사항 없음", "−", w3ca7Firm,
		"\u200b-", "-\u00ad", "\ufeff"} { // 서식 문자는 공백이 아님 — 감사인 칸은 NFKC · 공백 제거만(D10 99, 자기 리뷰 testing 지적)
		for _, op := range []*string{nil, w3ca7Op(" \n\t")} {
			if v := w3ca7Verdict(pass, w3ca7Row(w3ca7Cur, op, au)); v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionAbsent {
				t.Errorf("auditor %q opinion nil=%v is not blank → unconfirmed absent, got %+v", au, op == nil, v)
			}
		}
	}
}

// TestW3ca7BlankSafetyLatches 는 ① 의 안전 걸쇠임:
//   - 빈 칸만으로는 어떤 경우에도 통과가 되지 않음(빈 칸 1~4 행 · 모양 전부 · 전기 · 전전기 행이 적정이어도) → 확인 불가 audit_opinion_absent
//   - 빈 칸을 더하거나 빼도 판정 기록 전부가 같음(비적정 · 모르는 표기 · 의견 없음 · 통과 — 빈 칸 자리 앞 · 뒤 · 가운데)
//   - 전기 · 전전기 행의 빈 칸 · 비적정은 판정에 영향 없음(지금 그대로)
func TestW3ca7BlankSafetyLatches(t *testing.T) {
	priorKinds := [][]DartAuditRow{
		nil,
		{w3ca7Row(w3ca7Prior, w3ca7Op("적정의견"), w3ca7Firm), w3ca7Row(w3ca7PP, w3ca7Op("적정의견"), w3ca7Firm)},
		{w3ca7Row(w3ca7Prior, w3ca7Op("의견거절"), w3ca7Firm), w3ca7Row(w3ca7PP, w3ca7Op("한정의견"), w3ca7Firm)},
		{w3ca7Row(w3ca7Prior, nil, "-"), w3ca7Row(w3ca7PP, nil, "-")},
	}
	blanks := w3ca7Blanks(w3ca7Cur)
	for _, prior := range priorKinds {
		for n := 1; n <= 4; n++ {
			for i := range blanks {
				var rows []DartAuditRow
				for k := 0; k < n; k++ {
					rows = append(rows, blanks[(i+k)%len(blanks)])
				}
				for _, order := range [][]DartAuditRow{append(append([]DartAuditRow{}, rows...), prior...), append(append([]DartAuditRow{}, prior...), rows...)} {
					if v := w3ca7Verdict(order...); v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionAbsent {
						t.Fatalf("all-blank current rows (n=%d) with prior %d rows → %+v, want unconfirmed absent", n, len(prior), v)
					}
				}
			}
		}
	}
	// 빈 칸을 더하거나 빼도 판정 기록 전부가 같음 — 빈 칸 아닌 당기 행 목록 L 마다 빈 칸을 앞 · 뒤 · 가운데에 끼움
	rowOf := func(op *string, au string) DartAuditRow { return w3ca7Row(w3ca7Cur, op, au) }
	lists := [][]DartAuditRow{
		{rowOf(w3ca7Op("한정의견"), w3ca7Firm)},
		{rowOf(w3ca7Op("의견거절"), w3ca7Firm), rowOf(w3ca7Op("적정의견"), w3ca7Firm)},
		{rowOf(w3ca7Op("적정의견"), w3ca7Firm), rowOf(w3ca7Op("부적정의견"), "-")},
		{rowOf(w3ca7Op("검토의견"), w3ca7Firm), rowOf(w3ca7Op("한정의견"), w3ca7Firm)},
		{rowOf(w3ca7Op("검토의견"), w3ca7Firm)},
		{rowOf(nil, w3ca7Firm), rowOf(w3ca7Op("적정의견"), w3ca7Firm)},
		{rowOf(w3ca7Op("적정의견"), w3ca7Firm), rowOf(w3ca7Op("적정의견"), "-")},
	}
	for li, l := range lists {
		want := w3ca7Verdict(l...)
		for _, b := range blanks {
			for at := 0; at <= len(l); at++ {
				rows := append(append(append([]DartAuditRow{}, l[:at]...), b), l[at:]...)
				for _, prior := range priorKinds {
					if v := w3ca7Verdict(append(rows, prior...)...); !w3ca7Same(v, want) {
						t.Fatalf("list %d blank at %d (prior %d): %+v, want %+v", li, at, len(prior), v, want)
					}
				}
			}
		}
	}
	// 전기 · 전전기 행만 비적정 · 빈 칸이고 당기 행이 적정이면 통과(지금 그대로)
	for _, prior := range priorKinds {
		if v := w3ca7Verdict(append([]DartAuditRow{rowOf(w3ca7Op("적정의견"), w3ca7Firm)}, prior...)...); v.Outcome != DartAuditPass {
			t.Errorf("prior rows %d changed a clean current verdict: %+v", len(prior), v)
		}
	}
}

// w3ca7NewMarks 는 ② 로 새로 잡혀야 하는 실제 표기 아홉임(사전 측정 [3] 「새로 잡히는 행 표기」 — 숫자 N 을 57 로).
var w3ca7NewMarks = []string{
	"제57기\n(당   기)", "제57기\n(당  기)", "제57기(당   기)", "제 57기\n(당 기)",
	"제57(당)기", "제57 (당)기", "제 57 기 (당) 기", "제 57 (당) 기", "제 57(당)기",
}

// w3ca7PriorOf 는 당기 표기의 전기(56 · 「전」) · 전전기(55 · 「전전」) 짝을 만듦 — 같은 띄어쓰기 모양.
func w3ca7PriorOf(cur string) (prior, pp string) {
	return strings.NewReplacer("57", "56", "당", "전").Replace(cur), strings.NewReplacer("57", "55", "당", "전전").Replace(cur)
}

// TestW3ca7CurrentMarkSpacing 은 ② 표임. 전기 · 전전기 행은 의견거절로 채움 — 전기 행을 당기로 잘못 읽으면 비적정이 되어 드러남.
func TestW3ca7CurrentMarkSpacing(t *testing.T) {
	pass, nc := w3ca7Op("적정의견"), w3ca7Op("의견거절")
	for _, cur := range w3ca7NewMarks {
		prior, pp := w3ca7PriorOf(cur)
		if !dartAuditIsCurrent(cur) {
			t.Errorf("%q should be current", cur)
		}
		v := w3ca7Verdict(w3ca7Row(cur, pass, w3ca7Firm), w3ca7Row(cur, pass, w3ca7Firm),
			w3ca7Row(prior, nc, w3ca7Firm), w3ca7Row(prior, nc, w3ca7Firm), w3ca7Row(pp, nc, w3ca7Firm), w3ca7Row(pp, nc, w3ca7Firm))
		if v.Outcome != DartAuditPass {
			t.Errorf("%q: %+v, want pass", cur, v)
		}
	}
	// 잡히면 안 되는 표기 — 전부 당기 아님(사전 측정 [3] 「여전히 당기 행이 없는 회사」 의 표기 · 위 아홉의 전 · 전전 짝)
	not := []string{
		"제57기\n(당분기)", "제57기\n(당반기)", "2025년도(제57기, 당기)", "제57기", "-", "2025년\n(제57기)", "해당없음",
		"제57기 1분기\n (당분기)", "제57기\n(57년)", "57년\n(제57기)", "제57기\n(FY57)",
		// 합성 경계(실제 표기 아님): 표지는 여는 괄호부터 맞아야 함 — 「당)기」 만 맞는 꼴 · 괄호 없는 「당기」 는 당기 아님
		"제57기(분당)기", "제57기 당기",
	}
	for _, cur := range w3ca7NewMarks {
		prior, pp := w3ca7PriorOf(cur)
		not = append(not, prior, pp)
	}
	not = append(not, "제56기\n(전기)", "제55기\n(전전기)", "제56(전)기", "제55(전전)기", "제 55 기 (전전) 기")
	for _, p := range not {
		if dartAuditIsCurrent(p) {
			t.Errorf("%q should not be current", p)
		}
		if v := w3ca7Verdict(w3ca7Row(p, nc, w3ca7Firm), w3ca7Row(p, pass, w3ca7Firm)); v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditCurrentAbsent {
			t.Errorf("%q: %+v, want unconfirmed %s", p, v, dartAuditCurrentAbsent)
		}
	}
	// 지금 잡히는 표기는 그대로 잡힘
	for _, cur := range []string{"제57기 \n(당기)", "제51기(당기)", "제57기（당기）", "제57기(당기)제57기(당반기)", "FY57(당기)", "제58기 반기\n(당기)"} {
		if !dartAuditIsCurrent(cur) {
			t.Errorf("%q should stay current", cur)
		}
		if v := w3ca7Verdict(w3ca7Row(cur, pass, w3ca7Firm), w3ca7Row(w3ca7Prior, nc, w3ca7Firm)); v.Outcome != DartAuditPass {
			t.Errorf("%q: %+v, want pass", cur, v)
		}
	}
}

// TestW3ca7CurrentPairAtEnd 는 「(4,5) 자리」 반례임(사전 측정 [3] 당기 행 자리 ((4, 5), 1)) — 당기 짝이 맨 뒤여도 그 짝의 의견으로 판정.
// 「맨 앞 행이 당기」 같은 자리 규칙은 쓰지 않음(D10 99 ② 사유 — 틀리면 옛 의견을 지금 의견으로 읽음).
func TestW3ca7CurrentPairAtEnd(t *testing.T) {
	nc, pass := w3ca7Op("의견거절"), w3ca7Op("적정의견")
	head := []DartAuditRow{w3ca7Row(w3ca7Prior, nc, w3ca7Firm), w3ca7Row(w3ca7Prior, nc, w3ca7Firm), w3ca7Row(w3ca7PP, nc, w3ca7Firm), w3ca7Row(w3ca7PP, nc, w3ca7Firm)}
	for _, cur := range append([]string{w3ca7Cur}, w3ca7NewMarks...) {
		if v := w3ca7Verdict(append(append([]DartAuditRow{}, head...), w3ca7Row(cur, pass, w3ca7Firm), w3ca7Row(cur, pass, w3ca7Firm))...); v.Outcome != DartAuditPass {
			t.Errorf("%q pair at end, clean: %+v, want pass", cur, v)
		}
		v := w3ca7Verdict(append(append([]DartAuditRow{}, head...), w3ca7Row(cur, w3ca7Op("한정의견"), w3ca7Firm), w3ca7Row(cur, pass, w3ca7Firm))...)
		if v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" || v.OpinionRaw != "한정의견" {
			t.Errorf("%q pair at end, qualified: %+v, want nonclean 한정 from the current pair", cur, v)
		}
	}
}

// TestW3ca7BlankWithNewMark 는 ① + ② 겹침임 — 「제57(당)기」 표기의 (적정, 빈 칸) → 통과.
func TestW3ca7BlankWithNewMark(t *testing.T) {
	const cur = "제57(당)기"
	if v := w3ca7Verdict(w3ca7Row(cur, w3ca7Op("적정의견"), w3ca7Firm), w3ca7Row(cur, nil, "-"), w3ca7Row("제56(전)기", w3ca7Op("의견거절"), w3ca7Firm)); v.Outcome != DartAuditPass {
		t.Errorf("new mark + blank: %+v, want pass", v)
	}
	if v := w3ca7Verdict(w3ca7Row(cur, nil, "-"), w3ca7Row(cur, nil, "-")); v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionAbsent {
		t.Errorf("new mark all blank: %+v, want unconfirmed absent", v)
	}
}

// TestW3ca7SplitMarkBoundaries 는 둘째 표지 「(당)기」 의 경계임 — D10 99 ② — Manager 변이 m14 · m16 생존 보강, 합성 표기(실제 자료에 없는 꼴).
//   - 표지가 라벨 끝이면 당기
//   - 표지 뒤에 글이 더 붙으면 당기 아님(W3c-A8 — D10 100 ⑵ 「(당)기는 라벨 끝에 있을 때만」 으로 기대값을 뒤집음, 옛 기대는 「당기」)
//   - 「(당)」 뒤가 「기」 가 아니면 당기 아님(「(당)분기」 · 「(당)반기」 · 「(당)」 — 표지를 「(당)」 으로 줄이면 샘)
func TestW3ca7SplitMarkBoundaries(t *testing.T) {
	pass, nc := w3ca7Op("적정의견"), w3ca7Op("의견거절")
	for _, cur := range []string{"제57(당)기"} {
		if !dartAuditIsCurrent(cur) {
			t.Errorf("%q should be current", cur)
		}
		v := w3ca7Verdict(w3ca7Row(cur, pass, w3ca7Firm), w3ca7Row(cur, pass, w3ca7Firm),
			w3ca7Row(w3ca7Prior, nc, w3ca7Firm), w3ca7Row(w3ca7Prior, nc, w3ca7Firm), w3ca7Row(w3ca7PP, nc, w3ca7Firm), w3ca7Row(w3ca7PP, nc, w3ca7Firm))
		if v.Outcome != DartAuditPass {
			t.Errorf("%q: %+v, want pass", cur, v)
		}
	}
	for _, p := range []string{"제57(당)분기", "제57(당)반기", "제 57 (당) 분기", "제57(당)", "제57(당)기\n(2025년)", "제57(당)기(주1)"} {
		if dartAuditIsCurrent(p) {
			t.Errorf("%q should not be current", p)
		}
		if v := w3ca7Verdict(w3ca7Row(p, nc, w3ca7Firm), w3ca7Row(p, pass, w3ca7Firm)); v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditCurrentAbsent {
			t.Errorf("%q: %+v, want unconfirmed %s", p, v, dartAuditCurrentAbsent)
		}
	}
}
