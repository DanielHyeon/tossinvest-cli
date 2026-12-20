package main

// w3ca4_test.go 는 W3c-A4 의 시험임(사람 결정 D10 88 — 「한정」 부정 판정 규칙 다섯 줄, D10 89 — 용어 꼴 유지 + 예외, 사람 회신 2026-12-09 03:50).
// 발동 = DartAuditNonClean + 걸린 낱말 「한정」, 미발동 = DartAuditNonClean 이 아님(통과 · 확인 불가). 사람 원문 「「현재 동작(발동)을 단언」은 금지」 — 기대값만 고정함.
// 의견 문자열은 사람 결정 원문 · 사람이 준 참조 시험(test_rules.py 12번 묶음 A1~A10)의 감사의견 문장 · 규칙마다의 합성 문장임(실호출 0).
// 참조 시험 A11 「한정(限定) 의견을 표명하지 않았습니다」 는 여기 넣지 않음 — A4 때는 용어 꼴 유지(D10 89)와 참조 기대(미발동)가 충돌해 사람이 정하는 중이었고,
// 사람 결정 D10 90 뒤 W3c-A5 가 w3ca5_test.go(TestW3ca5ReferenceA11)에 미발동으로 고정함.

import (
	"strings"
	"testing"
	"time"
)

// w3ca4Fire 는 「한정」 발동 여부를 단언함 — 발동이면 낱말까지 「한정」 이어야 함.
func w3ca4Fire(t *testing.T, op string, fire bool) {
	t.Helper()
	o, w, _ := dartAuditClassify(&op)
	if got := o == DartAuditNonClean; got != fire || fire && w != dartAuditQualifiedWord {
		t.Errorf("%q → %s[%s], want fire=%v", op, o, w, fire)
	}
}

// TestW3ca4D1088NineLines 는 D10 88 「시험 아홉 줄(기대값)」 을 그대로 고정함.
func TestW3ca4D1088NineLines(t *testing.T) {
	for _, c := range []struct {
		op   string
		fire bool
	}{
		{"한정(限定)되지 않습니다", false},
		{"「한정」되지 않습니다", false},        // 규칙 1 — 닫는 낫표는 절 경계가 아님
		{"(연결) 한정(限定)되지 않습니다", false}, // 되묻는 줄 ① — 앞 표지 규칙 삭제
		{"한정(개별) 강조사항 없음", true},      // 닫는 괄호는 경계
		{"한정(別途) 강조사항 없음", true},
		{"한정(별도) - 강조사항 없음", true}, // 규칙 3 — 「강조사항 없음」 선삭제
		{"한정의견. 강조사항 없음", true},
		{"한정(限定) 의견", true},
		{"한정감사의견을 표명하지 않을 수 없었습니다", true}, // 용어 꼴(D10 89) · 이중 부정(규칙 5)
	} {
		w3ca4Fire(t, c.op, c.fire)
	}
}

// TestW3ca4ReferenceA1toA10 은 사람이 준 참조 시험(test_rules.py 12번 묶음)의 감사의견 문장 A1~A10 을 같은 기대값으로 고정함(A11 은 위 머리말).
func TestW3ca4ReferenceA1toA10(t *testing.T) {
	for _, c := range []struct {
		id, op string
		fire   bool
	}{
		{"A1", "한정감사의견을 표명하지 않을 수 없었습니다", true},
		{"A2", "적정의견. 강조사항 없음", false},
		{"A3", "한정 의견이 아님", false},
		{"A4", "적정(연결), 한정(별도) - 강조사항 없음", true},
		{"A5", "한정(限定)되지 않습니다", false},
		{"A6", "한정(개별) 강조사항 없음", true},
		{"A7", "한정(別途) 강조사항 없음", true},
		{"A8", "한정(限定) 의견", true},
		{"A9", "(연결) 한정(限定)되지 않습니다", false},
		{"A10", "한정(限定)감사의견", true},
	} {
		t.Run(c.id, func(t *testing.T) { w3ca4Fire(t, c.op, c.fire) })
	}
}

// TestW3ca4D1089TermForms 는 사람 회신 03:50(D10 89)의 일곱 줄과 「선삭제와 예외가 서로 잡아먹지 않는지」 세 줄을 그대로 고정함.
func TestW3ca4D1089TermForms(t *testing.T) {
	for _, op := range []string{"한정의견 없음", "한정 의견 없음", "한정의견 해당 없음", "감사의견: 한정의견 아님"} {
		w3ca4Fire(t, op, false)
	}
	for _, op := range []string{"한정의견. 강조사항 없음", "한정의견을 표명하였습니다", "한정의견"} {
		w3ca4Fire(t, op, true)
	}
	// 선삭제가 「강조사항」 만 지워 「없음」 을 용어 바로 뒤로 붙이면 미발동으로 샘 — 용어 꼴 판정은 선삭제 전 글자열을 봄
	for _, op := range []string{"한정의견 강조사항 없음", "한정의견 - 강조사항 없음", "한정의견 강조사항 아님"} {
		w3ca4Fire(t, op, true)
	}
	// 예외는 「한정」 쪽에만 — 「적정」 쪽 용어 바로 뒤 「없음」 · 「해당없음」 은 통과도 비적정도 아닌 확인 불가
	// (D10 144 (가): 허용 꼴이 아님 — 옛 기대는 통과. 「적정의견이 없다」 로도 읽히는 꼴이라 매수 허용으로 두지 않음)
	for _, op := range []string{"적정의견 없음", "적정의견 해당 없음"} {
		if o, _, _ := dartAuditClassify(&op); o != DartAuditUnconfirmed {
			t.Errorf("%q → %s, want unconfirmed", op, o)
		}
	}
}

// TestW3ca4DoubleNegationForms 는 이중 부정 꼴 둘(D10 88 규칙 5 원문)을 용어 꼴이 아닌 「한정」 에서 하나씩 고정함 —
// 같은 문장에서 이중 부정을 걷으면 미발동(부정어가 남음)임을 대조로 둠. 꼴 하나가 빠지면 그 줄이 미발동으로 샘.
func TestW3ca4DoubleNegationForms(t *testing.T) {
	for _, c := range []struct{ fire, plain string }{
		{"감사범위를 한정하지 않을 수 없었습니다", "감사범위를 한정하지 않았습니다"},
		{"감사범위를 한정하지 않으면 안 되었습니다", "감사범위를 한정하지 않았습니다"},
	} {
		w3ca4Fire(t, c.fire, true)
		w3ca4Fire(t, c.plain, false)
	}
	// 순서 고정: 선삭제가 이중 부정 검사보다 먼저(참조 _negated 와 같은 순서) — 「강조사항 없」 을 지운 뒤에야 「않을수없」 이 이어지는 합성 꼴(변이 M06).
	// 실제 문장 꼴은 아님 — 참조 구현은 공백을 안 지우고 「없\S*」 로 꼬리까지 지워 이 문장을 미발동으로 봄(정규화 · 선삭제 꼬리 차이, w3ca4-ref-diff.txt).
	w3ca4Fire(t, "감사범위를 한정하지 않을 수 강조사항 없 없었습니다", true)
}

// TestW3ca4EmphasisPreDelete 는 규칙 3(「강조사항」 + 없 · 아님 · 아니 를 세기 전에 지움)을 어간마다 고정함(용어 꼴이 아닌 「한정」).
// 「강조사항」 이 없는 같은 꼴(「한정 - 사항 없음」)은 W3c-A4 ~ W3c-C 에서 미발동이었고, W3c-A6 부터 대시가 절 경계라 발동(대시 뒤 「없음」 은 다른 절).
func TestW3ca4EmphasisPreDelete(t *testing.T) {
	for _, op := range []string{"(별도)한정 - 강조사항 없음", "한정 - 강조사항 아님", "한정 - 강조사항 아니함", "한정 강조사항없음"} {
		w3ca4Fire(t, op, true)
	}
	// W3c-A6: 대시가 절 경계가 되어(D10 93 의 3) 대시 뒤 「없음」 이 「한정」 을 지우지 않음 — 「한정」 이 감사의견 라벨이고 뒷절이 특기사항 필드라 발동(D10 94 「넣지 않는 것」)
	for _, op := range []string{"한정 - 사항 없음", "한정 - 특기사항 없음"} {
		w3ca4Fire(t, op, true)
	}
}

// TestW3ca4AfterWindowToClauseEnd 는 규칙 4(뒤 창은 「한」 부터 절 끝까지 — 12자 상한 없음)와 그 경계를 고정함.
func TestW3ca4AfterWindowToClauseEnd(t *testing.T) {
	g := strings.Repeat("가", 40)
	w3ca4Fire(t, "한정"+g+"않음", false)     // 절이 길어도 절 안이면 부정
	w3ca4Fire(t, "한정"+g+".않음", true)     // 마침표 뒤는 다른 절
	w3ca4Fire(t, "한정"+g+")않음", true)     // 닫는 괄호는 경계
	w3ca4Fire(t, "한정"+g+"」않음", false)    // 닫는 낫표는 경계 아님(규칙 1)
	w3ca4Fire(t, "한정"+g+"』않음", true)     // 「」」 밖의 닫는 글자는 그대로 경계
	w3ca4Fire(t, "한정"+g+"\n않음", true)    // 줄바꿈은 경계
	w3ca4Fire(t, "적정의견.면제」한정됨", false)   // 앞 창도 닫는 낫표를 넘음(규칙 1 은 경계 글자 정의)
	w3ca4Fire(t, "감사범위가 한정이 아님", false)  // 뒤 부정어 「아님」(용어 꼴 밖)
	w3ca4Fire(t, "적정의견. 면제된 한정", false)  // 앞 창 「면제」 그대로(D10 76)
	w3ca4Fire(t, "적정의견이 아니라 한정의견", true) // 앞쪽 일반 부정어는 안 봄(D10 76)
}

// TestW3ca4LongClauseLinear 는 경계 없는 한 절에 부정된 「한정」 이 많아도 선형 시간임을 고정함 — 창이 절 끝까지라 「한정」 마다 절 꼬리를 다시 훑으면 이차 시간(규칙 4).
// 2만 개 「한정가」 뒤 절 끝의 「않음」 이 모두를 지움 → 「적정」 없음 → 확인 불가. 5초 상한은 S6 성능 시험과 같은 값.
func TestW3ca4LongClauseLinear(t *testing.T) {
	op := strings.Repeat("한정가", 20000) + "않음"
	start := time.Now()
	o, _, r := dartAuditClassify(&op)
	if o != DartAuditUnconfirmed || r != dartAuditOpinionUnknown {
		t.Fatalf("got %s %s", o, r)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("60k-rune clause took %s, want < 5s", d)
	}
}
