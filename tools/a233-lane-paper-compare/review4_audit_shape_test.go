package main

import (
	"strings"
	"testing"
)

// 리뷰 넷의 실측 결함(review §77.3 · design D10 144 (가)): 「적정」 은 용어 뒤가 허용 꼴일 때만 통과함.
// 허용 꼴 = 「적정」 뒤에 「의견」 이 있어도 없어도 되고, 그 다음이 글 끝 · 줄바꿈 · 구분 기호(글자 · 숫자가 아닌 글자) · 「강조사항」 임.
// 금지 낱말을 더하는 방식이 아님 — 그 밖의 꼴은 무엇이 오든 확인 불가(사람 회신 2026-12-21 「검증된 꼴만 통과, 그 밖은 확인 불가」).

// TestReview4NegatedCleanIsUnconfirmed 는 통과로 새던 부정문 넷과 같은 줄기의 꼴이 확인 불가임을 고정함.
func TestReview4NegatedCleanIsUnconfirmed(t *testing.T) {
	for _, s := range []string{
		// 임시 시험으로 통과(pass)임을 잰 네 문장(analysis/measurements/review4-audit-negation-probe.txt)
		"적정의견이 아닙니다",
		"적정의견을 표명하지 않습니다",
		"적정하지 않음",
		"재무제표의 적정성에 대하여 의견을 표명하지 않습니다",
		// 낱말 목록으로는 닫히지 않는 꼴 — 허용 꼴이 아니라서 확인 불가
		"적정의견 표명 보류",
		"적정의견으로 보기 어려움",
		"적정 여부 미정",
		"적정의견1",
		"적정의견 특기사항 있음",
	} {
		out, word, reason := dartAuditClassify(&s)
		if out != DartAuditUnconfirmed || word != "" || reason != dartAuditOpinionUnknown {
			t.Errorf("%q → %v %q %q, want 확인 불가 · 낱말 없음 · %s", s, out, word, reason, dartAuditOpinionUnknown)
		}
	}
}

// TestReview4AllowedCleanShapesPass 는 허용 꼴이 그대로 통과임을 고정함 — 실제 표기(2025 전수 4,744행의 유일한 통과 표기 「적정의견」)와
// 앞선 사람 결정이 통과로 둔 꼴(D10 80 시험 5 「적정의견 강조사항 없음」 · D10 85 의 2 「적정의견 - 강조사항 아님」)이 확인 불가로 넘어가면 매수가 0 이 됨.
func TestReview4AllowedCleanShapesPass(t *testing.T) {
	for _, s := range []string{
		"적정의견", // 실제 표기
		"적정",
		"적정 의견",
		" 적정의견 \n",
		"적정의견 강조사항 없음",
		"적정 강조사항 없음",
		"적정의견 - 강조사항 아님",
		"적정의견.",
		"적정(연결), 적정(별도)",
		"(연결)적정의견\n(별도)적정의견",
		"적정의견\n(별도)적정의견", // 줄바꿈 뒤가 구분 기호 — 줄바꿈은 지워진 글자열에서 다음 글자로 가름
		"적정의견\n강조사항 없음",  // 줄바꿈 뒤가 허용 낱말
		"적정의견\n- 강조사항 아님",
	} {
		out, word, reason := dartAuditClassify(&s)
		if out != DartAuditPass || word != "" || reason != "" {
			t.Errorf("%q → %v %q %q, want 통과", s, out, word, reason)
		}
	}
}

// TestReview4LineBreakThenLetterIsUnconfirmed 는 「적정」(+「의견」) 바로 뒤가 줄바꿈이어도 그 다음 줄이 글자 · 숫자로 시작하면 허용 꼴이 아님을 고정함
// (D10 144 (가) 보강 — 묶음 1 변이 판의 생존 변이를 따라가다 잰 구멍: 줄바꿈을 경계로 보면 「적정의견\n이 아닙니다」 · 「적정\n하지 않음」 이 통과였음.
// 줄이 접힌 부정문과 새 줄의 다른 글은 글자열만으로 가를 수 없으므로 확인 불가 — 「모르면 안 산다」). 2025 전수에서 낱말 중간 줄바꿈은 0행
// (analysis/measurements/w3cd-real-opinion-census.txt 3절)이라 새로 막히는 실제 표기는 그 전수에서 0.
// 「의견」 이 줄바꿈에 걸친 꼴(「적정\n의견」 · 「적정의\n견」)도 검증된 꼴이 아니라 확인 불가.
func TestReview4LineBreakThenLetterIsUnconfirmed(t *testing.T) {
	for _, s := range []string{
		"적정의견\n이 아닙니다",
		"적정\n의견이 아닙니다",
		"적정\n하지 않음",
		"적정의견\n을 표명하지 않습니다",
		"적정의견\n표명 보류",
		"적정의견\n계속기업 관련 중요한 불확실성", // 새 줄의 다른 글일 수 있지만 접힌 문장과 못 가름(묶음 1 첫 판의 기대는 통과)
		"적정의견\n1",
		"적정\n의견",
		"적정의\n견",
	} {
		out, word, reason := dartAuditClassify(&s)
		if out != DartAuditUnconfirmed || word != "" || reason != dartAuditOpinionUnknown {
			t.Errorf("%q → %v %q %q, want 확인 불가 · 낱말 없음 · %s", s, out, word, reason, dartAuditOpinionUnknown)
		}
	}
}

// TestReview4EveryCleanTermIsChecked 는 「적정」 이 여럿이면 하나라도 허용 꼴이 아닐 때 확인 불가임을 고정함(첫 자리만 보면 뒤의 부정문이 샘).
func TestReview4EveryCleanTermIsChecked(t *testing.T) {
	for _, s := range []string{
		"(연결)적정의견\n(별도)적정하지 않음",
		"적정의견, 적정의견이 아닙니다",
		"적정 - 별도재무제표는 적정의견을 표명하지 않습니다",
	} {
		if out, _, reason := dartAuditClassify(&s); out != DartAuditUnconfirmed || reason != dartAuditOpinionUnknown {
			t.Errorf("%q → %v %q, want 확인 불가", s, out, reason)
		}
	}
}

// TestReview4UnknownSentenceShowsMisshapedTerm 은 확인 불가의 「원문 문장」 이 허용 꼴이 아닌 그 「적정」 의 문장임을 고정함(리포트 근거 — 첫 문장으로 떨어지면 사람이 못 찾음).
func TestReview4UnknownSentenceShowsMisshapedTerm(t *testing.T) {
	raw := "강조사항 없음. 당기 재무제표는 적정의견을 표명하지 않습니다. 끝."
	got := dartAuditUnknownSentence(raw)
	if !strings.Contains(got, "표명하지 않습니다") || strings.Contains(got, "강조사항 없음") {
		t.Errorf("원문 문장 %q, want 「…적정의견을 표명하지 않습니다」 가 든 문장 하나", got)
	}
}

// TestReview4NonCleanStillWinsOverShape 는 비적정 낱말이 허용 꼴 검사보다 먼저임을 고정함(순서가 바뀌면 「부적정」 이 확인 불가로 약해짐 — 매도 사유를 잃음).
func TestReview4NonCleanStillWinsOverShape(t *testing.T) {
	for s, want := range map[string]string{
		"부적정의견":          "부적정",
		"적정의견이 아닌 의견거절":  "의견거절",
		"적정(연결), 한정(별도)": "한정",
	} {
		if out, word, _ := dartAuditClassify(&s); out != DartAuditNonClean || word != want {
			t.Errorf("%q → %v %q, want 비적정 %q", s, out, word, want)
		}
	}
}
