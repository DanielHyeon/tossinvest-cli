package main

// opendart_audit_s4_test.go 는 S4(design D10 74)의 「한정」 부정문 처리 · 「원문 문장」 필드 · S3 생존 변이 g3 · g4 를 고정함.
// 의견 문자열은 「합성」 이라고 적은 것은 전부 지어낸 값(실표본 아님)이고, 실표본은 dart-18~21 fixture 원문뿐임.
// 창 위치는 「한정」 의 「한」 을 1 로 세어 뒤로 12자째까지, 「정」 을 1 로 세어 앞으로 12자째까지임(D10 74 는 10자였고 D10 76 이 12자로 바꿈).
// D10 76 으로 앞 창 낱말은 「면제」 만, 뒤 창 낱말은 「아니 · 없 · 않」 만이 됨 — 기대값이 뒤집힌 행은 이름에 「D10 76 뒤집힘」 을 적음.
// 새 규칙의 경계 · 예외 시험은 opendart_audit_s5_test.go 에 있음. 「…한정의견」 으로 끝나는 줄 · 전각 마침표 행(과 TestDartAuditNegationLineSeparators)은
// D10 76 뒤로 「한정의견」 예외 · 앞 창 「없」 무시 때문에 경계가 없어도 비적정이라 이제 「원문 문장」 자르기만 못 박음 —
// 창 경계는 opendart_audit_s5_test.go 의 TestDartAuditD1076WindowStops 가 「면제」 · 「않」 으로 못 박음(S5 리뷰).

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// auditSynth 는 당기 행 하나짜리 합성 감사의견 값을 만듦.
func auditSynth(op string) DartAudit {
	return DartAudit{FilingID: "합성", Rows: []DartAuditRow{{Period: "제1기(당기)", Opinion: &op}}}
}

// 「한정」 부정문 경계(전부 합성). 통과 기대 행은 「적정의견.」 을 앞에 둬서 「한정」 이 빠지면 통과로 감 —
// 그 마침표가 창을 자르므로 경계 위치를 흐리지 않음.
func TestDartAuditQualifiedNegationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, op string
		out      DartAuditOutcome
		word     string
		sentence string
	}{
		{"합성 뒤 10자째 않 → 제외 → 통과", "적정의견.한정가가가가가가가않", DartAuditPass, "", ""},
		{"합성 뒤 11자째 않 → 제외 → 통과(D10 76 뒤집힘 — 창 12)", "적정의견.한정가가가가가가가가않", DartAuditPass, "", ""},
		{"합성 앞 10자째 않 → 비적정(D10 76 뒤집힘 — 앞 창은 면제만)", "적정의견.않가가가가가가가한정", DartAuditNonClean, "한정", "않가가가가가가가한정"},
		{"합성 앞 11자째 않 → 비적정", "적정의견.않가가가가가가가가한정", DartAuditNonClean, "한정", "않가가가가가가가가한정"},
		{"합성 뒤 10자째 없 → 제외", "적정의견.한정가가가가가가가없", DartAuditPass, "", ""},
		{"합성 뒤 9~10자째 아니 → 제외", "적정의견.한정가가가가가가아니", DartAuditPass, "", ""},
		{"합성 뒤 10~11자째 아니 → 제외(D10 76 뒤집힘 — 창 12)", "적정의견.한정가가가가가가가아니", DartAuditPass, "", ""},
		{"합성 앞 9~10자째 면제 → 제외", "적정의견.면제가가가가가가한정", DartAuditPass, "", ""},
		{"합성 앞 10~11자째 면제 → 제외(D10 76 뒤집힘 — 창 12)", "적정의견.면제가가가가가가가한정", DartAuditPass, "", ""},
		{"합성 「한정되는것으로해석되지않습니다」(뒤 12자째 않) → 제외 → 통과(D10 76 뒤집힘 — 창 12)", "적정의견. 한정되는 것으로 해석되지 않습니다",
			DartAuditPass, "", ""},
		{"합성 앞 문장 「없었습니다.」 가 「한정의견근거」 를 지우지 않음", "적정의견. 감사증거를 입수할 수 없었습니다. 한정의견근거",
			DartAuditNonClean, "한정", "한정의견근거"},
		{"합성 뒤 마침표 넘어 않 → 비적정", "적정의견.한정.않", DartAuditNonClean, "한정", "한정"},
		{"합성 「아닙니다」 는 부정 낱말 아님 → 비적정", "적정의견. 한정되는 것은 아닙니다", DartAuditNonClean, "한정", "한정되는 것은 아닙니다"},
		// D10 80 뒤집힘 — 「아니」 가 「적정」 뒤 12자 안이라 확인 불가(「한정」 은 여전히 지워져 비적정 아님)
		{"합성 아니 제외", "적정의견. 한정되지 아니합니다", DartAuditUnconfirmed, "", "적정의견"}, // 확인 불가 원문 문장 = 부정된 「적정」 의 문장(W3c-A)
		{"합성 없 제외", "적정의견. 한정된 사항은 없습니다", DartAuditPass, "", ""},
		{"합성 않 제외", "적정의견. 한정되지 않습니다", DartAuditPass, "", ""},
		{"합성 면제 제외", "적정의견. 면제 범위에 한정", DartAuditPass, "", ""},
		{"합성 부정 한정 + 진짜 한정 → 비적정(진짜 쪽 문장)", "적정의견. 감사범위는 이에 한정되지 않습니다. 한정의견근거",
			DartAuditNonClean, "한정", "한정의견근거"},
		{"합성 진짜 한정 + 부정 한정 → 비적정(진짜 쪽 문장)", "한정의견\n감사범위는 이에 한정되지 않습니다", DartAuditNonClean, "한정", "한정의견"},
		{"합성 부정 한정 + 의견거절 → 비적정 의견거절", "감사범위는 이에 한정되지 않습니다. 의견거절", DartAuditNonClean, "의견거절", "의견거절"},
		{"합성 부정 한정뿐 · 적정 없음 → 확인 불가", "감사범위는 이에 한정되지 않습니다", DartAuditUnconfirmed, "", "감사범위는 이에 한정되지 않습니다"}, // 첫 문장(W3c-A)
		{"합성 부정문 처리는 부적정에 안 걸림", "부적정의견이 없지 않습니다", DartAuditNonClean, "부적정", "부적정의견이 없지 않습니다"},
		{"합성 부정문 처리는 비적정에 안 걸림", "비적정 사항 없음", DartAuditNonClean, "비적정", "비적정 사항 없음"},
		{"합성 부정문 처리는 의견거절에 안 걸림", "의견거절이 아니라는 해석", DartAuditNonClean, "의견거절", "의견거절이 아니라는 해석"},
		// 줄바꿈 · 전각 마침표도 창을 자름(S4 리뷰 — 앞 줄 「없음」 이 다음 줄 머리말 「한정」 을 지워 통과로 새던 자리, D10 74 규칙).
		// D10 76 뒤로 이 묶음은 경계가 아니라 「한정의견」 예외로도 비적정 — 창 경계는 S5 TestDartAuditD1076WindowStops 가 못 박음
		{"합성 앞 줄 「특기사항 없음」 이 다음 줄 「(별도)한정의견」 을 안 지움", "(연결)적정의견\n특기사항 없음\n(별도)한정의견",
			DartAuditNonClean, "한정", "(별도)한정의견"},
		{"합성 앞 줄 「해당사항 없음」(적정 없음) → 비적정", "(연결) 해당사항 없음\n(별도) 한정의견", DartAuditNonClean, "한정", "(별도) 한정의견"},
		{"합성 뒤 줄 「이상 없음」 이 「한정의견」 을 안 지움", "적정\n한정의견\n이상 없음", DartAuditNonClean, "한정", "한정의견"},
		{"합성 CRLF 줄바꿈도 창을 자름", "적정 없음\r\n한정의견", DartAuditNonClean, "한정", "한정의견"},
		{"합성 줄을 바꿔 쓴 「한정되지\n않습니다」 → 비적정(보수 쪽)", "적정의견. 한정되지\n않습니다", DartAuditNonClean, "한정", "한정되지"},
		{"합성 전각 마침표 「．」 가 앞 문장 「없었습니다」 를 자름", "적정의견. 감사증거를 입수할 수 없었습니다． 한정의견근거",
			DartAuditNonClean, "한정", "한정의견근거"},
		{"합성 전각 마침표 「。」 뒤 않 → 비적정", "적정의견。한정。않", DartAuditNonClean, "한정", "한정"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := dartAuditCurrentVerdict(auditSynth(tc.op))
			if v.Outcome != tc.out || v.NonCleanWord != tc.word || v.OpinionSentence != tc.sentence {
				t.Fatalf("verdict = %s word=%q sentence=%q, want %s %q %q", v.Outcome, v.NonCleanWord, v.OpinionSentence, tc.out, tc.word, tc.sentence)
			}
			if tc.out == DartAuditNonClean && v.OpinionRaw != tc.op {
				t.Fatalf("opinion_raw = %q, want whole raw", v.OpinionRaw)
			}
		})
	}
}

// 유니코드 줄 구분 글자마다 창 · 문장을 자름(전부 합성) — 앞 줄 「없음」 이 다음 줄 머리말 「한정」 을 지우지 않음(D10 74 규칙).
// D10 76 뒤로 판정은 「한정의견」 예외로도 비적정이라 이 시험은 「원문 문장」 자르기만 못 박음 — 창 경계는 S5 TestDartAuditD1076WindowStops.
func TestDartAuditNegationLineSeparators(t *testing.T) {
	for _, sep := range []string{"\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		v := dartAuditCurrentVerdict(auditSynth("(연결)적정의견" + sep + "특기사항 없음" + sep + "(별도)한정의견"))
		if v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" || v.OpinionSentence != "(별도)한정의견" {
			t.Errorf("sep %q verdict = %s %q %q, want nonclean 한정 (별도)한정의견", sep, v.Outcome, v.NonCleanWord, v.OpinionSentence)
		}
	}
}

// 「원문 문장」 200자(rune) 상한 · 낱말이 200자 뒤에 있어도 문장에 듦 · 줄바꿈 · 전각 마침표로 자름 · 줄바꿈에 걸친 낱말(전부 합성).
func TestDartAuditOpinionSentence(t *testing.T) {
	long := strings.Repeat("가", 300)
	for _, tc := range []struct {
		name, op, sentence string
	}{
		{"합성 긴 문장 앞 낱말 → 앞 200자", "의견거절" + long, "의견거절" + strings.Repeat("가", 196)},
		{"합성 긴 문장 뒤 낱말 → 낱말로 끝나는 200자", long + "의견거절", strings.Repeat("가", 196) + "의견거절"},
		{"합성 줄바꿈으로 자름", "머리\n(연결)한정의견\n본문.", "(연결)한정의견"},
		{"합성 줄바꿈에 걸친 낱말", "앞 문장.\n의견\n거절 뒤", "의견\n거절 뒤"},
		{"합성 전각 마침표로 자름", "앞 문장。의견거절 사유．뒤 문장", "의견거절 사유"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := dartAuditCurrentVerdict(auditSynth(tc.op))
			if v.OpinionSentence != tc.sentence {
				t.Fatalf("sentence = %q (%d runes), want %q", v.OpinionSentence, utf8.RuneCountInString(v.OpinionSentence), tc.sentence)
			}
			if utf8.RuneCountInString(v.OpinionSentence) > dartAuditSentenceMax {
				t.Fatalf("sentence %d runes > %d", utf8.RuneCountInString(v.OpinionSentence), dartAuditSentenceMax)
			}
		})
	}
}

// 실표본(dart-18~21) 원문 문장: 짧은 표기는 표기 그대로, dart-19 문단형은 첫 줄 「(별도)의견거절」.
func TestDartAuditNonCleanFixtureSentences(t *testing.T) {
	for _, tc := range []struct {
		fixture, corp string
		year          int
		sentence      string
	}{
		{"dart-18-audit-kgmobility-2020-11011.json", "00138242", 2020, "의견거절"},
		{"dart-19-audit-ihq-2023-11011.json", "00154426", 2023, "(별도)의견거절"},
		{"dart-20-audit-dynamicdesign-2024-11011.json", "00453488", 2024, "한정의견"},
		{"dart-21-audit-dynamicdesign-2025-11011.json", "00453488", 2025, "한정의견"},
	} {
		a, err := parseDartAudit(discFixture(t, tc.fixture), tc.corp, tc.year)
		if err != nil {
			t.Fatal(err)
		}
		if v := dartAuditCurrentVerdict(a); v.Outcome != DartAuditNonClean || v.OpinionSentence != tc.sentence {
			t.Errorf("%s verdict = %s sentence %q, want nonclean %q", tc.fixture, v.Outcome, v.OpinionSentence, tc.sentence)
		}
	}
}

// 문단형 합성 표본(실표본 없음 — D10 74 ② 의 표본이 오면 실표본으로 바꿈). 실표본 문단형 비적정은 dart-19(위 · S3 시험).
// 합성 문단형 적정에 「…에 한정되지 않습니다」 가 들어 있어도 통과, 같은 문단에 머리말 「한정의견」 이 붙으면 비적정.
func TestDartAuditParagraphForms(t *testing.T) {
	const body = "우리는 주식회사 합성의 재무제표를 감사하였습니다. 우리의 의견으로는 별첨된 회사의 재무제표는 " +
		"중요성의 관점에서 공정하게 표시하고 있습니다.\n\n감사인의 책임은 재무제표 전체에 대한 의견 표명에 한정되지 않습니다. " +
		"우리는 감사기준에 따라 감사를 수행하였습니다."
	for _, tc := range []struct {
		name, op string
		out      DartAuditOutcome
		word     string
	}{
		// D10 144 (가) 보강: 머리말 「적정의견」 뒤 줄바꿈 다음이 글자(본문)이면 접힌 부정문과 못 가르므로 확인 불가(옛 기대는 통과 — 줄바꿈을 경계로 봄).
		// 머리말과 본문 사이가 구분 기호면 통과(아래 행).
		{"합성 문단형 적정(머리말 뒤 줄바꿈 · 본문)", "(별도)적정의견\n\n" + body, DartAuditUnconfirmed, ""},
		{"합성 문단형 적정(머리말 뒤 구분 기호)", "(별도)적정의견.\n\n" + body, DartAuditPass, ""},
		// D10 144 (가): 머리말 없이 본문에만 「적정하게 …」 가 있으면 허용 꼴이 아니라 확인 불가(옛 기대는 통과 — 부분 문자열 판정)
		{"합성 문단형 적정(머리말 없이 본문에 적정)", "감사인은 재무제표가 적정하게 표시되어 있다고 판단합니다. " + body, DartAuditUnconfirmed, ""},
		{"합성 문단형 한정(머리말)", "(별도)한정의견\n\n" + body, DartAuditNonClean, "한정"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := dartAuditCurrentVerdict(auditSynth(tc.op))
			if v.Outcome != tc.out || v.NonCleanWord != tc.word {
				t.Fatalf("verdict = %+v, want %s %q", v, tc.out, tc.word)
			}
		})
	}
}

// S3 생존 g3: 통과 표기가 「적정」 · 「적정의견」 두 꼴이 아니어도 통과(부분 문자열 판정을 못 박음 — 전부 합성).
func TestDartAuditPassNotExactForms(t *testing.T) {
	for _, op := range []string{"(별도)적정의견 (연결)적정의견", "감사의견: 적정"} {
		if v := dartAuditCurrentVerdict(auditSynth(op)); v.Outcome != DartAuditPass {
			t.Errorf("%q verdict = %+v, want pass", op, v)
		}
	}
	// D10 144 (가): 「적정함」 은 허용 꼴(끝 · 「의견」 · 구분 기호 · 「강조사항」)이 아니라 확인 불가(옛 기대는 통과)
	if v := dartAuditCurrentVerdict(auditSynth("적정함")); v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionUnknown {
		t.Errorf("「적정함」 verdict = %+v, want 확인 불가", v)
	}
}

// S3 생존 g4: 당기 표지가 기간 이름 끝에 있지 않아도 당기 행(전부 합성 — 표본 기간 이름은 전부 「(당기)」 로 끝남).
func TestDartAuditCurrentMarkNotSuffix(t *testing.T) {
	op := "한정의견"
	for _, period := range []string{"제51기(당기)\n", "(당기) 제51기"} {
		a := DartAudit{FilingID: "합성", Rows: []DartAuditRow{{Period: period, Opinion: &op}}}
		if v := dartAuditCurrentVerdict(a); v.Outcome != DartAuditNonClean {
			t.Errorf("period %q verdict = %+v, want nonclean", period, v)
		}
	}
}
