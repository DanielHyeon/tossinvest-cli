package main

// w3ca5c_test.go 는 W3c-A5c 의 시험임 — 새 예외 넷(없습니다 · 해당사항없음 · 표명하지않 · 내지않)은 「서술어가 그 자리에서 끝날 때」만 예외(Manager A5c, 2026-12-09).
// 예외 뒤에 끝 꼴(명사 꼴 = 없음, 동사 꼴 = 없음 · 음 · 았음 · 았습니다 · 습니다 · 는다 · 았다) 하나가 오고 그 다음이 글 끝 · 줄바꿈 · 글자 아님(구두점 · 괄호 · 숫자)일 때만 지움.
// 옛 예외 셋(아님 · 없음 · 해당없음)은 A4 그대로. 기대값 출처는 모두 「Manager A5c」. 실호출 0.

import (
	"strings"
	"testing"
	"time"
)

// TestW3ca5cNotEndedFires 는 새 예외 뒤에 서술어가 끝나지 않고 글자가 이어지는 꼴이 발동(A4 와 같은 판정)함을 고정함 — 출처: Manager A5c.
func TestW3ca5cNotEndedFires(t *testing.T) {
	for _, op := range []string{
		// A5b 판정표 L4 열 줄(탐침) — A4 로 돌아옴
		"적정의견. 감사범위 제한으로 한정의견을 표명하지 않을 수가\n없었습니다",
		"적정의견. 한정의견을 표명하지 않을\n수가 없었습니다",
		"적정의견. 한정의견을 내지 않고는 감사보고서를\n발행할 수 없었습니다",
		"적정의견. 한정의견을 표명하지 않을 수(가) 없었습니다",
		"적정의견. 한정의견을 표명하지 않은 것은 아님",
		"적정의견. 한정의견을 표명하지 않은 것이 아닌 점을 밝힙니다",
		"적정의견. 한정의견을 표명하지 않아서는 안 됩니다",
		"적정의견. 한정의견을 표명하지 않고는 감사를 끝내지 못했습니다",
		"적정의견. 한정의견 해당사항 없음이 아님",
		"적정의견. 한정의견 없습니다라고 할 수 없습니다",
		// 0783~0789 계열(A5b 에서 이미 발동 — 계속 발동)
		"적정의견. 한정의견을 표명하지 않을 수가 없었습니다",
		"한정의견을 내지 않을 수가 없었습니다",
		"한정의견을 표명하지 않을 수는 없었습니다",
		"한정의견을 표명하지 않으면 아니 됩니다",
		"한정의견을 표명하지 않은 것은 아닙니다",
		"한정의견을 표명하지 않았다고 볼 수 없습니다",
		"한정의견을 내지 않고는 감사보고서를 발행할 수 없었습니다",
		// 이음 꼴 — 끝 꼴이 아님(앞 줄은 A5b 의 미발동 기대를 뒤집음 — measurements/w3ca5c-expectation-changes.txt)
		"한정의견을 표명하지 않았으며 강조사항 없음",
		"한정의견을 표명하지 않았으며 특기사항 없음",
		// 공백만 사이 — 판정 글자열에서 글자가 바로 이어짐(비용)
		"한정의견 없습니다만 감사범위 제한이 있습니다",
		"한정의견 없습니다 감사범위 제한 없음",
		// 비용 — A4 도 발동
		"한정의견을 표명하지 않았다고",
		"한정의견을 표명하지 않음이 아님",
		"한정의견을 표명하지 않았음을 부인할 수 없습니다",
		"한정의견을 표명하지 않기로 하였습니다",
		// D10 88 아홉째 · 명사 꼴 뒤 이중 부정
		"한정감사의견을 표명하지 않을 수 없었습니다",
		"한정의견 해당사항 없음 않을 수 없",
		// 명사 꼴 뒤에 동사 끝 꼴 — 명사 꼴의 끝 꼴은 「」 하나뿐(출처: 구현 — 변이 C09 생존 보강)
		"한정의견 없습니다습니다",
	} {
		w3ca4Fire(t, op, true)
	}
}

// TestW3ca5cEndedClears 는 새 예외가 끝 꼴 + 「끝」 에서 미발동(예외)으로 남는 꼴을 고정함 — 출처: Manager A5c.
func TestW3ca5cEndedClears(t *testing.T) {
	for _, op := range []string{
		"한정의견을 표명하지 않았습니다",
		"한정의견을 표명하지 않음",
		"한정의견을 표명하지 않았음",
		"한정의견을 표명하지 않습니다",
		"한정의견을 표명하지 않는다",
		"한정의견을 표명하지 않았다",
		"한정의견을 표명하지 않", // 글 끝
		"한정의견을 내지 않았습니다",
		"한정의견(별도)를 표명하지 않았습니다",
		"한정의견을 표명하지 않았습니다. 특기사항 없음",
		"한정의견을 표명하지 않았습니다\n특기사항 없음",
		"한정의견을 표명하지 않았습니다, 특기사항 없음", // 쉼표 — A5b 는 b2 가 발동시켰던 줄
		"(한정의견을 표명하지 않았습니다)",
		"한정의견 없습니다",
		"한정의견은 없습니다",
		"한정의견 없습니다.",
		"한정의견 없습니다, 감사범위 제한도 없습니다",
		"한정의견 해당사항 없음",
		"한정의견 해당사항 없음, 특기사항 없음",
		"한정의견 해당사항 없음1)", // 숫자는 끝
		"적정의견.한정의견\n없습니다",
		"한정의견 없습니다. 않을 수 없는 사정은 없음",
	} {
		w3ca4Fire(t, op, false)
	}
}

// TestW3ca5cOldDenialsAsA4 는 옛 예외 셋이 끝 꼴 규칙을 안 타고 A4 판정 그대로임을 고정함 — 출처: Manager A5c.
func TestW3ca5cOldDenialsAsA4(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		{"한정의견 아님 아니할 수 없", DartAuditUnconfirmed},
		{"적정의견. 한정의견 없음\n않으면 안 되는", DartAuditPass},
	} {
		if o, _, _ := dartAuditClassify(&c.op); o != c.want {
			t.Errorf("%q → %s, want %s", c.op, o, c.want)
		}
	}
	w3ca4Fire(t, "한정의견 없음", false)
}

// TestW3ca5cLongClauseLinear 는 끝 꼴 규칙이 긴 절에서도 선형임을 고정함 — 출처: Manager A5c(×20000 두 입력은 첫 「한정」 에서 발동, 5초 상한 유지).
func TestW3ca5cLongClauseLinear(t *testing.T) {
	for _, op := range []string{
		strings.Repeat("한정의견을 표명하지 않", 20000),
		strings.Repeat("한정의견 없습니다 ", 20000) + "한정의견을 표명하지 않았습니다",
	} {
		start := time.Now()
		if o, _, _ := dartAuditClassify(&op); o != DartAuditNonClean {
			t.Errorf("%d runes → %s, want %s", len([]rune(op)), o, DartAuditNonClean)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Fatalf("%d-rune clause took %s, want < 5s", len([]rune(op)), d)
		}
	}
}

// TestW3ca5cManagerSurvivors 는 Manager 독립 변이 m8 · m9 · m15 · m16 이 살아남은 자리를 고정함 — 출처: Manager 독립 변이 m8 · m9 · m15 · m16.
func TestW3ca5cManagerSurvivors(t *testing.T) {
	// m8 · m9: 옛 셋(없음 · 해당없음)은 뒤에 글자가 이어져도 예외(A4 판정 — 끝 꼴 규칙을 안 탐)
	w3ca4Fire(t, "한정의견 해당없음으로 기재함", false)
	w3ca4Fire(t, "한정의견 없음을 확인하였습니다", false)
	op := "적정의견. 한정의견 없음을 확인하였습니다"
	if o, _, _ := dartAuditClassify(&op); o != DartAuditPass {
		t.Errorf("%q → %s, want %s", op, o, DartAuditPass)
	}
	// m15: 영문자 · 한자도 글자 — 이어지면 끝이 아님(발동)
	w3ca4Fire(t, "한정의견 없습니다A", true)
	w3ca4Fire(t, "한정의견 없습니다限", true)
	// m16: 목록 밖 조사 「에」 는 안 건너뜀 — 지금 동작 고정(조사 목록을 넓히는 것은 사람 결정)
	w3ca4Fire(t, "한정의견에 해당사항 없음", true)
}

// TestW3ca5cHumanDecisionsPinned 는 사람 결정 중 지금 판정과 같은 두 항목을 고정함(판정 변화 0) — 출처: 사람 결정 2026-12-09(D10 91) — 쌍점은 절 경계라 용어 바로 뒤가 아님 ·
// 전각 괄호는 NFKC 로 반각과 같고 「限定」 두 글자일 때만 넘김. 쌍점 줄은 W3c-A6 이 되돌림(D10 94 — 아래 주석).
func TestW3ca5cHumanDecisionsPinned(t *testing.T) {
	// 쌍점 뒤 용어 꼴 — W3c-A6 에서 미발동으로 되돌림. D10 94 원문: 「따라서 D10 91이 「한정의견: 해당사항 없음」을 발동으로 고정한 것은 되돌린다.」 ·
	// 사유 「그 문형은 한정의견이 없다는 뜻이고, 발동으로 두면 안 팔 것을 파는 방향이다.」 — 쌍점 뒤 절이 부정 어휘 「해당사항 없음」 으로 시작함(구분자 예외).
	w3ca4Fire(t, "한정의견: 해당사항 없음", false)
	w3ca4Fire(t, "적정의견. 한정의견: 해당사항 없음", false)
	// 전각 괄호 「（限定）」 는 반각 「(限定)」 와 같은 판정(결과 셋 모두 같음)
	full, half := "한정（限定）의견 없음", "한정(限定)의견 없음"
	fo, fw, fr := dartAuditClassify(&full)
	ho, hw, hr := dartAuditClassify(&half)
	if fo != DartAuditUnconfirmed || fo != ho || fw != hw || fr != hr {
		t.Errorf("%q → (%s, %q, %q), %q → (%s, %q, %q), want both unconfirmed and equal", full, fo, fw, fr, half, ho, hw, hr)
	}
	op := "적정의견. 한정（限定）의견 없음"
	if o, _, _ := dartAuditClassify(&op); o != DartAuditPass {
		t.Errorf("%q → %s, want %s", op, o, DartAuditPass)
	}
	// 「限定」 두 글자가 아닌 묶음은 안 넘김 — 발동
	w3ca4Fire(t, "한정（個別） 강조사항 없음", true)
	w3ca4Fire(t, "한정（限定이）의견 없음", true)
}
