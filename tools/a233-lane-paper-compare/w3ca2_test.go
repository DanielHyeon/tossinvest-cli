package main

// w3ca2_test.go 는 W3c-A2 의 시험임(design D10 86 — 「한정」 뒤 괄호 묶음은 내용이 정확히 「限定」 일 때만 절 경계에서 넘김).
// 의견 문자열은 전부 합성 문장임(실호출 0). 「발동」 = 비적정(LS1 audit_nonclean), 「미발동」 = 비적정 아님.

import "testing"

// TestW3ca2D1086HumanLines 는 D10 86 조건 4 의 사람 시험 줄을 한 줄에 한 문장으로 고정함.
func TestW3ca2D1086HumanLines(t *testing.T) {
	for _, c := range []struct {
		op     string
		out    DartAuditOutcome
		word   string
		reason string
	}{
		// 주신 셋
		{"한정(限定)되지 않습니다", DartAuditUnconfirmed, "", dartAuditOpinionUnknown}, // 미발동 — 「한정」 은 지워지고 「적정」 이 없어 확인 불가(조건 2 · D10 86 (iii))
		{"한정(별도) - 강조사항 없음", DartAuditNonClean, "한정", ""},                    // 발동 — 범위 표지 규칙(D10 80)
		{"한정의견. 강조사항 없음", DartAuditNonClean, "한정", ""},                       // 발동 — 판정 용어 꼴
		// 더할 것
		{"한정(個別) 강조사항 없음", DartAuditNonClean, "한정", ""},                           // 발동 — 「限定」 이 아닌 묶음의 닫는 괄호는 경계
		{"한정(別途) 강조사항 없음", DartAuditNonClean, "한정", ""},                           // 발동
		{"한정(限定) 의견", DartAuditNonClean, "한정", ""},                                // 발동 — 넘긴 뒤 부정 낱말 없음
		{"(연결) 한정(限定)되지 않습니다", DartAuditUnconfirmed, "", dartAuditOpinionUnknown}, // D10 86 (i) 되묻는 줄 — 사람 표대로 미발동(W3c-A4 가 앞 범위 표지 규칙을 지움, D10 88)
	} {
		v := s6Verdict(c.op)
		if v.Outcome != c.out || v.NonCleanWord != c.word || v.Unconfirmed != c.reason {
			t.Errorf("%q: %s word=%q unconfirmed=%q, want %s %q %q", c.op, v.Outcome, v.NonCleanWord, v.Unconfirmed, c.out, c.word, c.reason)
		}
	}
}

// TestW3ca2LeakForms 는 W3c-A 구현자가 보고한 누수 다섯 꼴을 고정함(D10 86 「재현은 시험으로」) — 전부 비적정.
func TestW3ca2LeakForms(t *testing.T) {
	for _, op := range []string{
		"적정(연결), 한정(개별) 강조사항 없음",
		"한정[별도] 강조사항 없음",
		"한정(별도기준) 사항 없음",
		"한정(別途) 강조사항 없음",
		"(별도)「한정」 강조사항 없음",
	} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
}

// TestW3ca2GlossExactContent 는 넘김이 묶음 내용 「限定」 과의 정확 일치로만 됨을 고정함(D10 86 조건 1 · 3).
// 공백 · 전각 공백 · 줄 안 공백은 dartAuditStrip 이 지우고, 전각 괄호 「（）」 는 NFKC 가 반각으로 바꿈 — 그래서 넘김. 줄바꿈은 절 경계라 넘기지 않음.
func TestW3ca2GlossExactContent(t *testing.T) {
	// 넘김 → 「없 · 않」 이 「한정」 을 지움(「적정」 이 없으므로 확인 불가)
	// 닫는 낫표 「」」 는 W3c-A4 규칙 1(D10 88)로 절 경계가 아님 → 낫표 뒤 「않」 도 지움(A3 까지는 비적정)
	for _, op := range []string{
		"한정「限定」되지 않습니다",
		"「한정」되지 않습니다",
		"한정」되지 않습니다",
		"한정(限定)」 않음",
		"한정(限定)되지 않습니다",
		"한정( 限定 )되지 않습니다",
		"한정(　限定　)되지 않습니다",
		"한정（限定）되지 않습니다",
		"한정 (限定) 되지 않습니다",
		"한정(限定)된 사항 없음",
	} {
		s6Want(t, op, DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
	}
	// 「적정」 이 따로 있으면 통과(넘김은 「한정」 만 지움)
	for _, op := range []string{"적정의견. 한정(限定)되지 않습니다", "적정의견. 「한정」되지 않습니다", "적정의견. 한정」되지 않습니다"} {
		s6Want(t, op, DartAuditPass, "", "")
	}
	// 안 넘김 → 닫는 괄호가 절 경계라 뒤 「않 · 없」 이 「한정」 에 닿지 않음 → 비적정
	for _, op := range []string{
		"한정(限)되지 않습니다",
		"한정(定)되지 않습니다",
		"한정(定限)되지 않습니다",
		"한정(限定定)되지 않습니다",
		"한정(限定이)되지 않습니다",
		"한정(가限定)되지 않습니다",
		"한정(한정)되지 않습니다",
		"한정()되지 않습니다",
		"한정[限定]되지 않습니다", // 대괄호는 「한정(限定)」 표기가 아님
		"한정(限定]되지 않습니다",
		"한정(限定\n)되지 않습니다", // 줄바꿈은 절 경계
		"한정(\n限定)되지 않습니다",
		"한정(限定)(가) 않음", // 넘기는 것은 「(限定)」 한 묶음뿐 — 둘째 묶음의 닫는 괄호는 경계
		"한정(限",         // 끝에서 잘린 묶음 — 길이 검사(범위 밖 슬라이스 없음)
		"한정(限定",
	} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
}

// TestW3ca2NoVerdictAfterSkipIsUnconfirmed 는 D10 86 조건 2 를 판정 전 경로(dartAuditCurrentVerdict)로 고정함:
// 넘긴 뒤 판정 낱말이 안 남으면 통과도 비적정도 아닌 확인 불가 — 원문 문장은 첫 문장.
func TestW3ca2NoVerdictAfterSkipIsUnconfirmed(t *testing.T) {
	op := "한정(限定)되지 않습니다"
	v := dartAuditCurrentVerdict(DartAudit{FilingID: "20260310000001", Rows: []DartAuditRow{{Period: "제10기(당기)", Opinion: &op}}})
	if v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionUnknown || v.NonCleanWord != "" || v.OpinionSentence != op {
		t.Errorf("%+v, want unconfirmed %q with the first sentence", v, dartAuditOpinionUnknown)
	}
}
