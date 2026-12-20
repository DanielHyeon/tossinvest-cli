package main

// s6_audit_clause_test.go 는 S6(사람 결정 D10 80 · D10 83 의 1, 2026-12-08)의 감사의견 규칙을 고정함:
// 부정은 「한정」 이 속한 절 안에서만(절 경계 = 마침표 · 「｡」 · 「。」 · 「．」 · 줄 구분 · 닫는 괄호, 12자 창은 그대로) ·
// 「한정감사의견」 · 「한정 의견」 꼴은 뒤의 「아님」 으로만 지움(「한정 의견이 아님」 미발동 · 「…표명하지 않을 수 없었습니다」 발동) ·
// NFKC 정규화 + 서식 문자(Cf — ZWSP 등) 삭제 · 「적정」 뒤 12자(같은 절) 안 「아니 · 아님 · 거절」 은 확인 불가 · 「한정(별도)」 · 「한정(연결)」 은 비적정.
// 의견 문자열은 「합성」 표시가 없어도 실표본 fixture 밖의 것은 전부 합성임 — 사람이 준 문장은 그 문장 그대로임.

import (
	"strings"
	"testing"
	"time"
)

// s6Verdict 는 합성 의견 하나의 당기 판정을 돌려줌.
func s6Verdict(op string) DartAuditVerdict { return dartAuditCurrentVerdict(auditSynth(op)) }

// s6Want 는 판정 · 기록 낱말 · 확인 불가 사유를 단언함(비적정이 아니면 word 는 빈 값).
func s6Want(t *testing.T, op string, out DartAuditOutcome, word, reason string) {
	t.Helper()
	v := s6Verdict(op)
	if v.Outcome != out || v.NonCleanWord != word || v.Unconfirmed != reason {
		t.Errorf("%q verdict = %s word=%q unconfirmed=%q, want %s %q %q", op, v.Outcome, v.NonCleanWord, v.Unconfirmed, out, word, reason)
	}
}

// --- 사람이 준 시험 여섯(D10 80 원문 순서 그대로) ---

// 시험 1: 「합성 4건 → 비적정 (지금은 통과)」 — S5 리뷰가 든 넷(review §33, s5-audit-ab.txt 의 (b)) 그대로.
func TestDartAuditD1080Human1SyntheticFourNonClean(t *testing.T) {
	for _, op := range []string{
		"적정(연결), 한정(별도) - 강조사항 없음",
		"(연결)적정의견 (별도)한정감사의견을 표명하지 않을 수 없었습니다",
		"(연결)적정의견 (별도)한정｡ 계속기업 불확실성 없음",
		"(연결)적정의견 (별도)한정\u200b의견을 표명하지 않을 수 없었습니다",
	} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
}

// 시험 2: 「「적정의견이 아님」·「적정의견 표명 거절」 → 확인 불가」.
func TestDartAuditD1080Human2CleanDeniedUnconfirmed(t *testing.T) {
	for _, op := range []string{"적정의견이 아님", "적정의견 표명 거절"} {
		s6Want(t, op, DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
	}
}

// s6Fixtures 는 감사의견 실표본 7개와 S5 측정(s5-audit-ab.txt)의 당기 판정 · 행별 classify 임 — S6 뒤에도 같아야 함.
var s6Fixtures = []struct {
	name, corp string
	year       int
	verdict    string // outcome + " " + (word | unconfirmed | "-")
	rows       []string
}{
	{"dart-13-audit-samsung-2025-11011.json", "00126380", 2025, "pass -", []string{"pass//", "pass//", "pass//", "pass//", "pass//", "pass//"}},
	{"dart-14-audit-taeyoung-2023-11011.json", "00153861", 2023, "pass -", []string{"pass//", "pass//", "pass//"}},
	{"dart-15-audit-samsung-2026-11012.json", "00126380", 2026, "unconfirmed audit_opinion_absent",
		[]string{"unconfirmed//audit_opinion_absent", "unconfirmed//audit_opinion_absent", "pass//", "pass//", "pass//", "pass//"}},
	{"dart-18-audit-kgmobility-2020-11011.json", "00138242", 2020, "nonclean 의견거절", []string{"nonclean/의견거절/", "pass//", "pass//"}},
	{"dart-19-audit-ihq-2023-11011.json", "00154426", 2023, "nonclean 의견거절", []string{"nonclean/의견거절/", "nonclean/의견거절/", "pass//"}},
	{"dart-20-audit-dynamicdesign-2024-11011.json", "00453488", 2024, "nonclean 한정",
		[]string{"nonclean/한정/", "nonclean/한정/", "pass//", "pass//", "pass//", "pass//"}},
	{"dart-21-audit-dynamicdesign-2025-11011.json", "00453488", 2025, "nonclean 한정",
		[]string{"nonclean/한정/", "nonclean/한정/", "nonclean/한정/", "nonclean/한정/", "pass//", "pass//"}},
}

// 시험 3: 「실표본 7건 판정 불변」 — 당기 판정과 행마다의 classify 를 S5 측정값 그대로 고정.
func TestDartAuditD1080Human3RealSamplesUnchanged(t *testing.T) {
	for _, f := range s6Fixtures {
		a, err := parseDartAudit(discFixture(t, f.name), f.corp, f.year)
		if err != nil {
			t.Fatal(err)
		}
		v := dartAuditCurrentVerdict(a)
		tail := v.NonCleanWord + v.Unconfirmed
		if tail == "" {
			tail = "-"
		}
		if got := string(v.Outcome) + " " + tail; got != f.verdict {
			t.Errorf("%s verdict = %q, want %q", f.name, got, f.verdict)
		}
		if len(a.Rows) != len(f.rows) {
			t.Fatalf("%s rows = %d, want %d", f.name, len(a.Rows), len(f.rows))
		}
		for i, r := range a.Rows {
			out, word, reason := dartAuditClassify(r.Opinion)
			if got := string(out) + "/" + word + "/" + reason; got != f.rows[i] {
				t.Errorf("%s row %d classify = %q, want %q", f.name, i, got, f.rows[i])
			}
		}
	}
}

// 시험 4: 「정상 적정 표본(지금까지 본 문단형 포함) → 통과 유지, 확인 불가 비율이 늘지 않음」.
// 실표본 7개의 통과 행(위 표의 pass 행 22개)은 시험 3 이 행마다 통과로 고정함.
// 여기서는 실표본의 통과 행 수와 확인 불가 행 수를 세어 S5 측정과 같음(통과 22 · 확인 불가 2)을 단언하고, 합성 적정 문장들이 통과로 남음을 봄.
func TestDartAuditD1080Human4CleanStaysPassUnconfirmedNotUp(t *testing.T) {
	pass, unconf := 0, 0
	for _, f := range s6Fixtures {
		a, err := parseDartAudit(discFixture(t, f.name), f.corp, f.year)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range a.Rows {
			switch out, _, _ := dartAuditClassify(r.Opinion); out {
			case DartAuditPass:
				pass++
			case DartAuditUnconfirmed:
				unconf++
			}
		}
	}
	if pass != 22 || unconf != 2 {
		t.Errorf("real rows pass=%d unconfirmed=%d, want 22 · 2 (S5 측정과 같음)", pass, unconf)
	}
	for _, op := range []string{"적정", "적정의견", "적정 의견", "(연결)적정의견\n(별도)적정의견", "적정의견. 한정되지 않습니다",
		"적정의견. 감사범위는 이에 한정되지 아니합니다", "적정의견. 한정된 사항은 없습니다"} {
		s6Want(t, op, DartAuditPass, "", "")
	}
}

// 시험 5: 「「강조사항 없음」만 있는 정상 문장 → 통과 (창 확대가 만드는 오탐 방지)」.
func TestDartAuditD1080Human5EmphasisNoneStaysPass(t *testing.T) {
	for _, op := range []string{"적정의견 강조사항 없음", "적정의견. 강조사항 없음", "적정의견\n강조사항 없음", "적정(연결), 적정(별도) - 강조사항 없음",
		"(연결)적정의견 (별도)적정의견 - 강조사항 없음"} {
		s6Want(t, op, DartAuditPass, "", "")
	}
}

// 시험 6(「확인 불가 비율 20% 초과 시 리포트 경고」)은 리포트 몫이라 이 로트에서는 not-applicable(W3c 가 리포트에 넣음 — 이 파일은 판정 함수만 봄).

// --- v9 부록 C 12절의 감사의견 4건(같은 문장 그대로, 대조표가 이 시험 이름을 적음) ---

func TestDartAuditV9C12QualifiedAuditOpinionDoubleNegationNonClean(t *testing.T) {
	s6Want(t, "한정감사의견을 표명하지 않을 수 없었습니다", DartAuditNonClean, "한정", "")
}

func TestDartAuditV9C12CleanEmphasisNonePass(t *testing.T) {
	s6Want(t, "적정의견. 강조사항 없음", DartAuditPass, "", "")
}

func TestDartAuditV9C12QualifiedOpinionDeniedNotNonClean(t *testing.T) {
	// 「비적정 아님」 — 「한정」 은 지워지고 다른 낱말이 없어 확인 불가로 감(통과도 아님)
	s6Want(t, "한정 의견이 아님", DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
}

func TestDartAuditV9C12ConsolidatedCleanSeparateQualifiedNonClean(t *testing.T) {
	s6Want(t, "적정(연결), 한정(별도) - 강조사항 없음", DartAuditNonClean, "한정", "")
}

// --- 규칙마다의 경계(합성) ---

// 절 경계: 마침표 · 「｡」 · 「。」 · 「．」 · 줄 구분 · 닫는 괄호(유니코드 Pe) 각각이 앞 창(「면제」) · 뒤 창(「않」) 양쪽을 끊음.
// 대조행(경계 없음)은 같은 낱말이 지우므로, 비적정이 낱말이 아니라 경계 때문임을 보임. 쉼표 · 하이픈은 경계가 아님(D10 80).
func TestDartAuditS6ClauseStops(t *testing.T) {
	for _, sep := range []string{".", "｡", "。", "．", "\n", "\u2028", ")", "]", "}", "）", "』", "】", "〕", "〉", "》"} {
		for _, op := range []string{"적정의견.면제" + sep + "한정됨", "적정의견.한정됨" + sep + "않음"} {
			s6Want(t, op, DartAuditNonClean, "한정", "")
		}
	}
	for _, sep := range []string{"", ",", "!", "(", "」"} { // 「」」 는 W3c-A4 규칙 1(D10 88)로 경계가 아님
		for _, op := range []string{"적정의견.면제" + sep + "한정됨", "적정의견.한정됨" + sep + "않음"} {
			s6Want(t, op, DartAuditPass, "", "")
		}
	}
	// 대시는 W3c-A6 부터 절 경계(D10 93 의 3) — 합성 문장 — 실제 공시 문형이 아님(D10 93 「시험 픽스처에만 남기고, 실제 공시 문형이 아니라는 주석을 달아라」).
	// 「면제-한정됨」 은 대시가 앞 창 「면제」 를 끊어 발동, 「한정됨-않음」 은 대시 뒤 절이 부정 어휘 「않음」 으로 시작해 미발동(구분자 예외, D10 95).
	s6Want(t, "적정의견.면제-한정됨", DartAuditNonClean, "한정", "")
	s6Want(t, "적정의견.한정됨-않음", DartAuditPass, "", "")
	// 다른 절의 「없음」 은 무시(D10 80 원문) — 닫는 괄호가 절을 끊음(괄호가 없으면 「없」 이 「한」 부터 10자째라 지워짐)
	s6Want(t, "적정의견.한정됨(재고) 외 없음", DartAuditNonClean, "한정", "")
	// D10 86: 넘기는 묶음은 내용이 「限定」 일 때뿐 — 「(재고)」 의 닫는 괄호는 경계(W3c-A 가 통과로 뒤집었던 줄을 W3c-A2 가 원래 기대로 되돌림)
	s6Want(t, "적정의견.한정(재고) 외 없음", DartAuditNonClean, "한정", "")
}

// 「한정감사의견」 · 「한정 의견」 꼴: 앞 「면제」 · 뒤 「아니 · 없 · 않」 으로 지우지 않고, 용어 바로 뒤(조사 하나 건너)의 「아님 · 없음 · 해당없음」 으로만 지움(없음 · 해당없음은 W3c-A4, D10 89; W3c-A5 가 「없습니다 · 해당사항없음 · 표명하지않 · 내지않」 과 조사 「을 · 를」 을 더함, D10 90).
func TestDartAuditS6QualifiedTermForms(t *testing.T) {
	for _, op := range []string{
		"적정의견.면제된 한정감사의견",
		"적정의견.한정의견을 표명하지 아니할 수 없었습니다", // 이중 부정은 「아니」 로도 발동 — 「아니」 는 지우는 낱말이 아님
		"적정의견.한정의견이 아니라고 할 수 없음",
		"적정의견.한정의견.아님", "적정의견.한정의견)아님", // 다른 절의 「아님」
		"적정의견.한정감사의견가가가가가아님", // 「아님」 이 용어 바로 뒤가 아님
		"한정감사의견가가가가아님. 적정의견", // D10 85 의 2 — 용어와 「아님」 사이에 다른 글자(W3c-A 가 뒤집음, 전에는 12자 창 안이라 통과)
	} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
	// 「적정」 을 뒤에 둠 — 앞에 두면 「아님」 이 「적정」 뒤 12자 안이라 확인 불가가 됨(「적정」 창은 절 경계가 없음)
	for _, op := range []string{"한정 의견이 아님. 적정의견", "한정감사의견이 아님. 적정의견", "한정감사의견아님. 적정의견"} {
		s6Want(t, op, DartAuditPass, "", "")
	}
	// 꼴은 「의견」 · 「감사의견」 둘뿐 — 「한정감사」 뒤가 「의견」 이 아니면 일반 규칙(뒤 「없」 이 지움)
	s6Want(t, "적정의견.한정감사 범위 없음", DartAuditPass, "", "")
	s6Want(t, "적정의견.한정감사의견 없음", DartAuditPass, "", "")     // W3c-A4 용어 꼴 예외 「없음」(D10 89) — A3 까지는 비적정
	s6Want(t, "적정의견.한정감사의견을 내지 않음", DartAuditPass, "", "") // W3c-A5 용어 꼴 예외 「내지않」 + 조사 「을」(D10 90) — A4 까지는 비적정
	// 꼴 밖 「한정」 의 뒤 창 낱말에 「아님」 을 더함(W3c-A4, D10 88) — A3 까지는 비적정
	s6Want(t, "적정의견.한정이 아님", DartAuditPass, "", "")
}

// 「한정(별도)」 · 「한정(연결)」 은 부정 문맥과 무관하게 비적정(연결 · 별도 중 하나라도 한정이면 비적정, D10 80).
func TestDartAuditS6ScopePattern(t *testing.T) {
	for _, op := range []string{"적정(연결), 면제 한정(별도)", "적정(별도), 면제 한정(연결)", "적정(연결), 한정(별도)이 아님", "적정(연결), 면제 한정（별도）"} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
	// 꼴은 「(별도)」 · 「(연결)」 둘만 — 다른 괄호 말은 일반 「한정」 규칙(앞 「면제」 가 지움)
	s6Want(t, "적정(연결), 면제 한정(기타)", DartAuditPass, "", "")
}

// NFKC: 전각 괄호 · 반각 고리점 · 분해된 한글 자모가 정규화되어 판정됨. 원문 문장은 정규화 전 원문 그대로임.
func TestDartAuditS6NFKC(t *testing.T) {
	// 분해형 「한정의견」(초 · 중 · 종성 자모) — NFKC 가 「한정의견」 으로 합침
	jamo := "\u1112\u1161\u11ab\u110c\u1165\u11bc\u110b\u1174\u1100\u1167\u11ab"
	v := s6Verdict("(연결)적정의견 (별도)" + jamo)
	if v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" || v.OpinionSentence != "(연결)적정의견 (별도)"+jamo {
		t.Errorf("jamo verdict = %s %q sentence %q", v.Outcome, v.NonCleanWord, v.OpinionSentence)
	}
	// 전각 「（별도）」 는 「(별도)」 꼴
	s6Want(t, "적정（연결）, 면제 한정（별도）", DartAuditNonClean, "한정", "")
	// 전각 「적정」 류는 없음 — 대신 호환 문자 「㈜」 가 끼어도 판정이 그대로임(정규화가 글자를 지우지 않음)
	s6Want(t, "㈜적정의견", DartAuditPass, "", "")
	// 원문 보존: 서식 문자가 낀 원문은 서식 문자째로 문장에 남음
	op := "(연결)적정의견\n(별도)한\u200b정의견"
	if v := s6Verdict(op); v.Outcome != DartAuditNonClean || v.OpinionSentence != "(별도)한\u200b정의견" || v.OpinionRaw != op {
		t.Errorf("raw kept verdict = %s sentence %q raw %q", v.Outcome, v.OpinionSentence, v.OpinionRaw)
	}
	// 「｡」 는 원문 문장도 끊음
	if v := s6Verdict("적정의견｡한정됨"); v.OpinionSentence != "한정됨" {
		t.Errorf("｡ sentence = %q, want 한정됨", v.OpinionSentence)
	}
}

// 서식 문자(Cf) 삭제 · NBSP: 「한」 과 「정」 사이, 「한정」 과 「의견」 사이에 끼어도 판정이 같음.
func TestDartAuditS6FormatChars(t *testing.T) {
	// 뒤 넷은 Cf 가 아닌 기본 무시 글자 · 이체자 선택자(CGJ · VS16 · 한글 채움 글자 둘 — S6 리뷰가 찾은 누출)
	for _, z := range []string{"\u200b", "\u200c", "\u200d", "\u2060", "\ufeff", "\u00ad", "\u00a0", "\u202f", "\u034f", "\ufe0f", "\u3164", "\u115f"} {
		s6Want(t, "(연결)적정의견 (별도)한"+z+"정의견", DartAuditNonClean, "한정", "")
		s6Want(t, "(연결)적정의견 (별도)한정"+z+"의견을 표명하지 않을 수 없었습니다", DartAuditNonClean, "한정", "")
		s6Want(t, "적"+z+"정의견", DartAuditPass, "", "")
	}
	// 보이는 결합 부호(Mn)는 지우지 않음 — 지우면 「적́정」 같은 변형 표기가 「적정」 으로 읽혀 통과로 들어옴(확인 불가 쪽에 둠)
	s6Want(t, "적\u0301정의견", DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
}

// 「적정」 뒤 12자(「적」 부터) 안의 「아니 · 아님 · 거절」 → 확인 불가. 12자 경계 · 낱말 셋 · 절 경계를 넘음(S6 리뷰 — 끊으면 통과로 샘) · 여러 「적정」.
func TestDartAuditS6CleanDenialWindow(t *testing.T) {
	g := func(n int) string { return strings.Repeat("가", n) }
	for _, w := range []string{"아니", "거절"} {
		// D10 144 (가): 글자가 바로 이어지면 허용 꼴이 아니라 창과 무관하게 확인 불가 — 창 경계는 구분 기호 「.」 뒤에서 잼(허용 꼴이라 창만 판정을 가름)
		s6Want(t, "적정."+g(7)+w, DartAuditUnconfirmed, "", dartAuditOpinionUnknown) // 11~12자째
		s6Want(t, "적정."+g(8)+w, DartAuditPass, "", "")                             // 12~13자째(창에 반만)
		s6Want(t, "적정"+g(9)+w, DartAuditUnconfirmed, "", dartAuditOpinionUnknown)  // 옛 기대는 통과(창 밖) — 이제 「적정가…」 가 허용 꼴이 아님
		for _, sep := range []string{".", ")", "\n", "…", "(연결)", "（별도）"} {        // 절 경계 · NFKC 가 만드는 마침표 · 범위 표지를 넘어도 부정
			s6Want(t, "적정"+sep+w, DartAuditUnconfirmed, "", dartAuditOpinionUnknown) // 「적정의견\n거절」 은 「의견거절」 이 먼저 잡으므로 「의견」 을 뺌
		}
	}
	s6Want(t, "적정(연결)이 아님", DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
	// D10 85 의 2: 「아님」 은 용어(· 범위 표지 · 조사 하나) 바로 뒤일 때만 — 12자 창 · 마침표 · 닫는 괄호 너머는 지우지 않음(W3c-A 가 뒤집음)
	for _, op := range []string{"적정." + g(7) + "아님", "적정.아님", "적정)아님", "적정…아님"} { // 첫 꼴은 D10 144 (가)로 「.」 을 끼움(옛 꼴 「적정가…아님」 은 이제 확인 불가)
		s6Want(t, op, DartAuditPass, "", "")
	}
	for _, op := range []string{"적정아님", "적정\n아님", "적정(연결)아님", "적정（별도）아님", "적정의견(별도)가 아님"} {
		s6Want(t, op, DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
	}
	// 한 「적정」 이라도 부정되면 확인 불가(다른 「적정」 이 멀쩡해도)
	s6Want(t, "(연결)적정의견\n(별도)적정의견이 아님", DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
	// 「없 · 않」 은 부정 낱말이 아니지만(구분 기호 뒤면 통과), 용어에 글자로 이어 붙으면 허용 꼴이 아니라 확인 불가(D10 144 (가) — 옛 기대는 둘 다 통과)
	s6Want(t, "적정의견. 강조사항 없음", DartAuditPass, "", "")
	s6Want(t, "적정의견 없음", DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
	s6Want(t, "적정하지 않음", DartAuditUnconfirmed, "", dartAuditOpinionUnknown)
}

// S5 Manager 생존 m4(review §33): 앞 창 낱말은 「면제」 두 글자 통째 — 「면」 만 있으면 지우지 않음.
func TestDartAuditS5m4BeforeWindowNeedsWholeMyeonje(t *testing.T) {
	for _, op := range []string{"적정의견.전면 한정됨", "적정의견.면 한정됨", "적정의견.제 한정됨"} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
}

// 「한정」 이 많은 긴 문단도 선형 시간에 판정됨 — 「한정」 마다 꼬리 전체를 문자열로 만들던 꼴은 140k 자에서 17초였음(S6 리뷰 실측). 수리 뒤는 수십 ms.
// 5초 상한은 느린 기계 · 병렬 부하에서도 넘지 않을 값이고, 되돌린 꼴(이차 시간)은 이 상한을 넘음.
func TestDartAuditS6LongParagraphLinear(t *testing.T) {
	op := strings.Repeat("한정되지 않음. ", 20000) + "적정"
	start := time.Now()
	s6Want(t, op, DartAuditPass, "", "")
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("140k-rune paragraph took %s, want < 5s", d)
	}
}
