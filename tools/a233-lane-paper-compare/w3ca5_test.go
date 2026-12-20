package main

// w3ca5_test.go 는 W3c-A5 의 시험임(사람 결정 D10 90 「2,3도 권장대로」 — 용어 꼴 예외 넷 · 이중 부정 「아니할 수 없」, 2026-12-09).
// 발동 = DartAuditNonClean + 걸린 낱말 「한정」, 미발동 = DartAuditNonClean 이 아님(w3ca4Fire). 기대값 출처는 줄마다 적음 —
// 「사람」 은 사람 원문(D10 88 · 89 · 90, 참조 시험 A11), 「유도」 는 Manager 가 브리프에서 위 규칙으로 유도한 것(사람에게 보고됨), 「구현」 은 구현자가 같은 규칙에서 더 유도한 것.
// D10 88 아홉 줄 · D10 89 일곱 줄은 w3ca4_test.go 가 그대로 고정함(이 로트에서 안 바뀜). 실호출 0.

import (
	"testing"
	"unicode/utf8"
)

// TestW3ca5ReferenceA11 은 참조 시험 A11(test_rules.py 12번 묶음)을 미발동으로 고정함 — 사람 D10 90 「진행하세요」 · 「2,3도 권장대로」(② 「표명하지 않」 을 예외에).
// 「(限定)」 은 정규화가 걷어 「한정의견을 표명하지 않았습니다」 와 같은 글자열이 됨(W3c-A3). 「적정」 이 없어 확인 불가.
func TestW3ca5ReferenceA11(t *testing.T) {
	w3ca4Fire(t, "한정(限定) 의견을 표명하지 않았습니다", false)
}

// TestW3ca5TermDenials 는 용어 꼴 예외 넷(E1)과 목적격 조사(E2)를 고정함 — 출처: 유도(브리프 「시험」 미발동 여섯 줄).
func TestW3ca5TermDenials(t *testing.T) {
	for _, op := range []string{
		"한정의견 없습니다",            // E1 「없습니다」
		"한정의견은 없습니다",           // E1 + 조사 「은」
		"한정의견 해당사항 없음",         // E1 「해당사항없음」
		"한정의견을 표명하지 않았습니다",     // E1 「표명하지않」 + E2 「을」
		"한정감사의견을 표명하지 않음",      // 같음, 「한정감사의견」 꼴
		"한정의견을 내지 않았습니다",       // E1 「내지않」 + E2 「을」
		"한정의견(별도)를 표명하지 않았습니다", // 구현: E2 「를」 — 받침 없는 말(「(별도)」) 뒤 목적격
	} {
		w3ca4Fire(t, op, false)
	}
}

// TestW3ca5StillFires 는 예외 밖 꼴이 발동으로 남음을 고정함 — 출처: 유도(브리프 「시험」 발동 여덟 줄).
func TestW3ca5StillFires(t *testing.T) {
	for _, op := range []string{
		"한정의견을 표명하지 않을 수 없었습니다", // E3 — 예외가 맞은 자리에서 「않을수없」 이 이어짐(D10 88 규칙 5)
		"한정의견을 내지 않으면 안 됩니다",    // E3 — 「않으면안」
		"한정의견을 표명하지 아니할 수 없습니다", // 「표명하지아니」 는 예외가 아님(예외는 사람이 준 넷만)
		"한정하지 아니할 수 없습니다",       // E4 — 용어 꼴 밖(그 밖 갈래) 이중 부정 「아니할수없」
		"한정의견 강조사항 없습니다",        // 용어 꼴은 선삭제 전 글자열 — 「없습니다」 가 용어 바로 뒤가 아님(D10 89 「서로 잡아먹지 않아야」)
		"한정의견. 강조사항 없습니다",       // 마침표는 건너뛰는 글자가 아님
		"한정의견 없지 않음",            // 「없지않음」 은 예외가 아님(이웃 꼴은 넣지 않음)
		"한정의견을 표명하였습니다",         // 부정어 없음(D10 89 일곱 줄과 같은 꼴)
	} {
		w3ca4Fire(t, op, true)
	}
}

// TestW3ca5DoubleNegationAniHal 은 이중 부정 「아니할수없」(E4)을 그 밖 갈래에서 대조와 함께 고정함 — 출처: 사람 D10 90 ③ 「넣는다」
// (Manager 가 든 문장 「적정의견. 감사범위를 한정하지 아니할 수 없었습니다」 — A4 다섯 판 모두 통과). 이중 부정을 걷은 같은 문장은 미발동(부정어 「아니」 가 남음).
func TestW3ca5DoubleNegationAniHal(t *testing.T) {
	w3ca4Fire(t, "적정의견. 감사범위를 한정하지 아니할 수 없었습니다", true)
	w3ca4Fire(t, "적정의견. 감사범위를 한정하지 아니하였습니다", false)
}

// TestW3ca5CleanSideUnchanged 는 예외 넷 · 「을 · 를」 이 「적정」 쪽에 번지지 않음을 고정함 — 출처: 브리프 「「한정」 쪽에만」 · 「「적정」 판정 전부 건드리지 않음」.
// 「적정」 쪽 용어 바로 뒤 낱말은 「아님」 하나 · 조사는 「이 가 은 는 도」 그대로라 아래는 전부 A4 와 같은 통과.
func TestW3ca5CleanSideUnchanged(t *testing.T) {
	// D10 144 (가): 아래 다섯은 「한정」 쪽 예외가 번져서가 아니라 「적정」 뒤가 허용 꼴이 아니라서 확인 불가(옛 기대는 통과) — 비적정은 여전히 아님
	for _, op := range []string{"적정의견 없습니다", "적정의견 해당사항 없음", "적정의견을 표명하지 않았습니다", "적정의견을 내지 않았습니다", "적정의견을 아님"} {
		if o, _, _ := dartAuditClassify(&op); o != DartAuditUnconfirmed {
			t.Errorf("%q → %s, want unconfirmed", op, o)
		}
	}
	// 범위 표지가 바로 붙은 꼴은 허용 꼴(구분 기호)이고 조사 「를」 은 「적정」 쪽 조사가 아니라 「아님」 이 안 걸림 — A4 와 같은 통과
	if op := "적정의견(별도)를 아님"; true {
		if o, _, _ := dartAuditClassify(&op); o != DartAuditPass {
			t.Errorf("%q → %s, want pass", op, o)
		}
	}
	// 「적정」 쪽 창은 A4 의 17 그대로(dartAuditCleanTermWindow) — 16자 꼴의 「아님」 은 창 안이라 확인 불가(15 로 줄면 통과로 샘)
	op := "적정의견(연결)(별도)(연결)아님"
	if o, _, r := dartAuditClassify(&op); o != DartAuditUnconfirmed || r != dartAuditOpinionUnknown {
		t.Errorf("%q → %s %s, want unconfirmed", op, o, r)
	}
}

// TestW3ca5TermWindowFromLists 는 용어 바로 뒤 창 길이가 목록에서 나온 값임을 고정함(E5 — 손으로 센 수를 두지 않음).
// 가장 긴 꼴 = 가장 긴 용어 「감사의견」 + 범위 표지 전부 「(연결)(별도)」 + 가장 긴 조사 1 + 가장 긴 예외 「해당사항없음」. 목록이 바뀌어 창과 어긋나면 첫 단언이 실패함.
func TestW3ca5TermWindowFromLists(t *testing.T) {
	const longest = "감사의견(연결)(별도)이해당사항없음"
	if n := utf8.RuneCountInString(longest); n != dartAuditTermWindow {
		t.Fatalf("longest skippable form %q is %d runes, window %d", longest, n, dartAuditTermWindow)
	}
	w3ca4Fire(t, "한정"+longest, false)
}

// TestW3ca5ReviewGaps 는 자기 리뷰(gstack review, 2026-12-09)가 찾은 빈칸을 고정함 — 출처: 구현(E1~E5 에서 유도).
// 이웃 꼴이 예외에 들어가면 실패하는 줄(이중 부정 없이) · 꼬리 경계(예외 끝 바로 · 한 글자 뒤) · 창 끝을 넘는 꼬리 · 짝짓지 않은 조사 · E5 로 바뀐 18자 꼴 ·
// 「내지 않」 뒤집기로 빠진 「뒤 부정어가 용어 꼴을 못 지움」 대조(s5 · w3ca3 자리) · 「적정」 창 17 의 위쪽 경계.
func TestW3ca5ReviewGaps(t *testing.T) {
	for _, op := range []string{
		"한정의견을 표명하지 아니하였습니다",              // 이웃 「표명하지아니」 — 예외가 아님(이중 부정 없이 고정)
		"한정의견 없다",                         // 이웃 「없다」
		"한정의견 해당사항 없습니다",                  // 이웃 「해당사항없습니다」
		"한정감사의견(연결)(별도)을 표명하지 않을 수 없었습니다", // E3 — 예외는 창(19) 안, 이중 부정은 창 밖까지 이어짐(꼬리는 rs 에서 읽음)
		"적정의견.한정의견을 표명하지 아니함",             // 뒤 부정어가 용어 꼴을 못 지움(s5 의 「내지 않음」 자리)
		"적정의견. 한정(限定)의견을 표명하지 아니함",        // 같음, 「(限定)」 꼴(w3ca3 의 자리)
	} {
		w3ca4Fire(t, op, true)
	}
	for _, op := range []string{
		"적정의견. 한정의견 없음. 않을 수 없는 사정은 없음", // E3 — 이중 부정이 예외 끝 한 글자 뒤에서 시작하면 예외 그대로
		"한정의견 아님 아니할 수 없",               // W3c-A5b b1 — 옛 예외 「아님」 에는 꼬리 검사를 안 씀(A4 판정 · 꼬리 경계는 w3ca5b_test.go 가 새 예외로 고정)
		"한정의견을 없음",                      // E2 — 조사와 예외를 짝짓지 않음(비문도 미발동, 안 팔 쪽)
		"한정감사의견(연결)(별도)(연결)없음",          // E5 — 18자 꼴은 창 19 안(A4 의 17 에서는 발동)
	} {
		w3ca4Fire(t, op, false)
	}
	// 「적정」 쪽 창 17 의 위쪽 경계였던 18자 꼴 — D10 144 (가)부터 「적정감사의견」 이 허용 꼴이 아니라(「감」 이 이어짐) 창과 무관하게 확인 불가(옛 기대는 통과).
	// 허용 꼴로는 18 · 19자 꼴을 만들 수 없어(「의견」 2 + 범위 표지 4의 배수 + 조사 1 + 「아님」 2) 창 17 ~ 19 는 판정이 같음.
	op := "적정감사의견(연결)(별도)(연결)아님"
	if o, _, _ := dartAuditClassify(&op); o != DartAuditUnconfirmed {
		t.Errorf("%q → %s, want unconfirmed", op, o)
	}
}
