package main

// opendart_audit_s5_test.go 는 S5(사람 결정 D10 76, 2026-12-08)의 「한정」 부정 규칙을 고정함:
// 앞 창 12자에는 「면제」 만, 뒤 창 12자에는 「아니 · 없 · 않」 만 보고, 「한정의견」 꼴(공백을 지운 표기에서 「한정」 바로 뒤 「의견」)은
// 부정 문맥이 있어도 지우지 않음. 12자는 「한정」 두 글자를 포함해 셈(뒤 창 = 「한」 부터 12자, 앞 창 = 「정」 까지 12자 — D10 76 의 Manager 셈법).
// S4 Manager 생존 변이 q1 · q4(review §30)도 여기서 닫음. 의견 문자열은 전부 합성(실표본 아님) — 사람이 준 문장은 그 문장 그대로임.

import (
	"strings"
	"testing"
)

// auditS5Case 는 합성 의견 하나의 기대 판정임(sentence 는 비적정일 때만 봄).
type auditS5Case struct {
	name, op string
	out      DartAuditOutcome
	word     string
	sentence string
}

func auditS5Run(t *testing.T, cases []auditS5Case) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := dartAuditCurrentVerdict(auditSynth(tc.op))
			if v.Outcome != tc.out || v.NonCleanWord != tc.word || (tc.out == DartAuditNonClean && v.OpinionSentence != tc.sentence) {
				t.Fatalf("verdict = %s word=%q sentence=%q, want %s %q %q", v.Outcome, v.NonCleanWord, v.OpinionSentence, tc.out, tc.word, tc.sentence)
			}
		})
	}
}

// 사람이 준 시험 넷(D10 76 원문 「이대로 시험으로 박을 것」 그대로).
func TestDartAuditD1076HumanFour(t *testing.T) {
	// 「…에 한정되지 않습니다」 → 부정 → 판정 제외: 그 「한정」 은 비적정 근거가 아님(다른 낱말이 없어 확인 불가로 넘어감)
	const negated = "…에 한정되지 않습니다"
	rs, _, nl, sp := dartAuditStrip(negated)
	if i := dartAuditHit(rs, nl, sp, dartAuditQualifiedWord); i != -1 {
		t.Fatalf("D10 76 「%s」 한정 hit = %d, want -1(판정 제외)", negated, i)
	}
	auditS5Run(t, []auditS5Case{
		{"D10 76 …에 한정되지 않습니다 → 판정 제외", negated, DartAuditUnconfirmed, "", ""},
		{"D10 76 한정의견 → 비적정 유지", "한정의견", DartAuditNonClean, "한정", "한정의견"},
		{"D10 76 적정의견 → 적정", "적정의견", DartAuditPass, "", ""},
		{"D10 76 부적정 → 비적정", "부적정", DartAuditNonClean, "부적정", "부적정"},
	})
}

// 사람이 든 새는 꼴 셋(S4 규칙이 통과 · 확인 불가로 흘리던 것) → 셋 다 비적정.
func TestDartAuditD1076LeakForms(t *testing.T) {
	var cases []auditS5Case
	for _, op := range []string{"적정의견이 아니라 한정의견", "틀림없이 한정의견", "한정의견을 표명하지 않을 수 없었습니다"} {
		cases = append(cases, auditS5Case{"D10 76 " + op, op, DartAuditNonClean, "한정", op})
	}
	auditS5Run(t, cases)
}

// 창 12자 경계 · 창마다 보는 낱말 · 「한정의견」 예외의 범위(전부 합성). 통과 기대 행은 「적정의견.」 을 앞에 둬서 「한정」 이 빠지면 통과로 감 —
// 그 마침표가 창을 자르므로 경계 위치를 흐리지 않음.
func TestDartAuditD1076Windows(t *testing.T) {
	g := func(n int) string { return strings.Repeat("가", n) }
	auditS5Run(t, []auditS5Case{
		{"합성 D10 76 뒤 12자째 않 → 제외", "적정의견.한정" + g(9) + "않", DartAuditPass, "", ""},
		{"합성 D10 76 뒤 13자째 않 → 제외(W3c-A4 규칙 4 — 뒤 창은 절 끝까지, 12자 상한 없음)", "적정의견.한정" + g(10) + "않", DartAuditPass, "", ""},
		{"합성 D10 76 뒤 11~12자째 아니 → 제외", "적정의견.한정" + g(8) + "아니", DartAuditPass, "", ""},
		{"합성 D10 76 뒤 12~13자째 아니 → 제외(W3c-A4 규칙 4)", "적정의견.한정" + g(9) + "아니", DartAuditPass, "", ""},
		{"합성 D10 76 앞 11~12자째 면제 → 제외", "적정의견.면제" + g(8) + "한정", DartAuditPass, "", ""},
		{"합성 D10 76 앞 12~13자째 면제(창에 반만) → 비적정", "적정의견.면제" + g(9) + "한정", DartAuditNonClean, "한정", "면제" + g(9) + "한정"},
		// 앞 창에서는 「아니 · 없 · 않」 을 보지 않음(「적정의견이 아니라 한정…」 · 「틀림없이 한정…」 류)
		{"합성 D10 76 앞 창 아니 → 비적정", "적정의견.아니한정", DartAuditNonClean, "한정", "아니한정"},
		{"합성 D10 76 앞 창 없 → 비적정", "적정의견.없한정", DartAuditNonClean, "한정", "없한정"},
		{"합성 D10 76 앞 창 않 → 비적정", "적정의견.않한정", DartAuditNonClean, "한정", "않한정"},
		// 뒤 창에서는 「면제」 를 보지 않음
		{"합성 D10 76 뒤 창 면제 → 비적정", "적정의견.한정면제", DartAuditNonClean, "한정", "한정면제"},
		// 「한정의견」 예외: 뒤 창 부정 · 앞 창 면제 둘 다 지우지 못함, 띄어 쓰거나 줄을 바꿔도 같은 꼴(공백을 지운 표기)
		{"합성 D10 76 한정의견 + 바로 뒤 내지 않 → 제외(W3c-A5 용어 꼴 예외 「내지않」 + 조사 「을」, A4 까지는 비적정)", "적정의견.한정의견을 내지 않음", DartAuditPass, "", ""},
		{"합성 D10 76 면제 + 한정의견 → 비적정", "적정의견.면제된 한정의견", DartAuditNonClean, "한정", "면제된 한정의견"},
		// W3c-A4(D10 89): 용어 바로 뒤 「없음」 은 예외 — 꼴 인식이 띄어쓰기 · 줄바꿈을 넘듯 예외도 넘음(A3 의 「아님」 예외와 같은 범위)
		{"합성 D10 76 한정 의견(띄어 씀) + 바로 뒤 없음 → 제외(W3c-A4 용어 꼴 예외)", "적정의견.한정 의견 없음", DartAuditPass, "", ""},
		{"합성 D10 76 한정\\n의견(줄바꿈) + 바로 뒤 없음 → 제외(W3c-A4 용어 꼴 예외)", "적정의견.한정\n의견 없음", DartAuditPass, "", ""},
		{"합성 W3c-A4 한정 의견(띄어 씀) + 바로 뒤 내지 않 → 제외(W3c-A5 — A4 는 비적정)", "적정의견.한정 의견을 내지 않음", DartAuditPass, "", ""},
		{"합성 W3c-A4 한정\\n의견(줄바꿈) + 바로 뒤 내지 않 → 제외(W3c-A5 — 예외는 줄을 넘음, A4 는 비적정)", "적정의견.한정\n의견을 내지 않음", DartAuditPass, "", ""},
		// 위 행은 A4 까지 예외가 없어도 비적정(뒤 창이 줄에서 끊김)이라 예외가 줄을 넘는지는 못 박지 못했음(W3c-A5 부터는 위 행도 넘음을 보임) — 앞 창 「면제」 로 예외만이 판정을 가르게 함(S5 리뷰)
		{"합성 D10 76 면제 + 한정\\n의견 → 비적정(예외는 줄을 넘음)", "적정의견.면제한정\n의견", DartAuditNonClean, "한정", "면제한정"},
		// 예외는 「의견」 두 글자만 — 「한정의」 뒤가 「견」 이 아니면 부정 문맥이 지움
		{"합성 D10 76 한정의(견 아님) + 뒤 없 → 제외", "적정의견.한정의사항없음", DartAuditPass, "", ""},
		{"합성 D10 76 한정견 + 뒤 없 → 제외", "적정의견.한정견해없음", DartAuditPass, "", ""},
		// 예외는 「한정」 바로 뒤만 — 다른 문장 · 뒤쪽의 「의견」 은 예외를 만들지 않음
		{"합성 D10 76 부정 한정 뒤 다른 문장의 의견 → 제외", "적정의견.한정되지 않음.감사의견 적정", DartAuditPass, "", ""},
	})
}

// 창은 문장 경계(마침표 · 전각 마침표 · 유니코드 줄 구분 전부)를 넘지 않음 — 새 규칙의 앞 창 낱말(「면제」)과 뒤 창 낱말(「않」)로 양쪽을 다시 못 박음.
// S4 의 경계 시험은 앞 창을 「없」 으로 쟀는데 D10 76 에서 앞 창 「없」 은 부정이 아니라 그 시험이 더는 앞 창 경계를 못 박지 않음.
func TestDartAuditD1076WindowStops(t *testing.T) {
	for _, sep := range []string{".", "。", "．", "\n", "\r", "\v", "\f", "\u0085", " ", " ", "\r\n"} {
		for _, op := range []string{"적정의견.면제" + sep + "한정됨", "적정의견.한정됨" + sep + "않음"} {
			if v := dartAuditCurrentVerdict(auditSynth(op)); v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" {
				t.Errorf("sep %q op %q verdict = %s %q, want nonclean 한정", sep, op, v.Outcome, v.NonCleanWord)
			}
		}
	}
	// 대조: 경계가 없으면 같은 낱말이 지움(위 비적정이 낱말 때문이 아니라 경계 때문임을 보임)
	for _, op := range []string{"적정의견.면제한정됨", "적정의견.한정됨않음"} {
		if v := dartAuditCurrentVerdict(auditSynth(op)); v.Outcome != DartAuditPass {
			t.Errorf("op %q verdict = %s, want pass", op, v.Outcome)
		}
	}
}

// S4 Manager 생존 q1(review §30): 앞 창은 줄 경계 바로 앞 글자(앞 줄 마지막 글자)를 담지 않음.
// 「면\n제한정」 에서 앞 줄 마지막 글자 「면」 이 창에 들어가면 「면제」 가 이어져 진짜 「한정」 이 지워짐 → 그러면 안 됨.
func TestDartAuditS4q1BeforeWindowExcludesPrevLineLastRune(t *testing.T) {
	for _, sep := range []string{"\n", "\r\n", " "} {
		op := "적정의견.면" + sep + "제한정됨"
		if v := dartAuditCurrentVerdict(auditSynth(op)); v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" {
			t.Errorf("sep %q verdict = %s %q, want nonclean 한정", sep, v.Outcome, v.NonCleanWord)
		}
	}
}

// S4 Manager 생존 q4(review §30): 비적정 낱말이 둘 이상이면 기록 낱말은 목록 순서(부적정 · 비적정 · 한정 · 의견거절)의 앞 낱말 —
// 글 안의 나온 순서가 아님. 「한정」 과 「의견거절」 이 다 들면 「한정」.
func TestDartAuditS4q4RecordedWordFollowsListOrder(t *testing.T) {
	for _, op := range []string{"의견거절\n한정의견", "(연결)한정의견 (별도)의견거절"} {
		if v := dartAuditCurrentVerdict(auditSynth(op)); v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" {
			t.Errorf("%q verdict = %s %q, want nonclean 한정", op, v.Outcome, v.NonCleanWord)
		}
	}
}
