package main

// w3ca5b_test.go 는 W3c-A5b 의 시험임 — A5 의 「발동 → 미발동」 가운데 이중 부정(진짜 한정의견)을 A4 판정으로 돌려놓는 수리(Manager A5b, 2026-12-09).
// b1: 꼬리 검사(E3)는 새 예외 넷에만 — 옛 예외 셋(아님 · 없음 · 해당없음)은 A4 와 같은 판정. b2: 동사 꼴 둘(표명하지않 · 내지않)은 예외 끝부터 절 끝까지
// (선삭제 뒤)에 부정어 「아니 · 아닙 · 없 · 않」 이 더 있으면 예외가 아님. 기대값 출처는 줄마다 — 「Manager A5b」 는 Manager 지시, 「구현」 은 구현자가 같은 규칙에서 유도. 실호출 0.

import (
	"strings"
	"testing"
	"time"
)

// TestW3ca5bDoubleNegationFires 는 A5 가 미발동으로 바꾼 이중 부정 일곱 줄(판정표 0783~0789)이 A4 와 같이 발동함을 고정함 — 출처: Manager A5b.
func TestW3ca5bDoubleNegationFires(t *testing.T) {
	for _, op := range []string{
		"적정의견. 한정의견을 표명하지 않을 수가 없었습니다",    // 0783 — b2 「없」
		"한정의견을 내지 않을 수가 없었습니다",            // 0784 — b2 「없」
		"한정의견을 표명하지 않을 수는 없었습니다",          // 0785 — b2 「없」
		"한정의견을 표명하지 않으면 아니 됩니다",           // 0786 — b2 「아니」(이 줄의 부정어는 「아니」 하나)
		"한정의견을 표명하지 않은 것은 아닙니다",           // 0787 — b2 「아닙」(이 줄의 부정어는 「아닙」 하나)
		"한정의견을 표명하지 않았다고 볼 수 없습니다",        // 0788 — b2 「없」
		"한정의견을 내지 않고는 감사보고서를 발행할 수 없었습니다", // 0789 — b2 「없」
		"한정의견을 표명하지 않기로 결정하지 않았습니다",       // 구현: b2 「않」(이 줄의 뒤 부정어는 「않」 하나)
		"한정의견을 표명하지 않았으며 특기사항 없음",         // Manager A5b — b2 의 비용(마침표 없이 이어진 다른 명사구의 「없」 도 셈, A4 와 같은 발동)
	} {
		w3ca4Fire(t, op, true)
	}
}

// TestW3ca5bVerbDenialStillClears 는 동사 꼴 예외가 계속 미발동인 꼴을 고정함 — 출처: Manager A5b(A11 · A5 미발동 일곱 줄 · 마침표 · 선삭제), 구현(줄바꿈 · 명사 꼴).
func TestW3ca5bVerbDenialStillClears(t *testing.T) {
	for _, op := range []string{
		"한정(限定) 의견을 표명하지 않았습니다", // A11
		"한정의견 없습니다",             // A5 미발동 일곱 줄
		"한정의견은 없습니다",
		"한정의견 해당사항 없음",
		"한정의견을 표명하지 않았습니다",
		"한정감사의견을 표명하지 않음",
		"한정의견을 내지 않았습니다",
		"한정의견(별도)를 표명하지 않았습니다",
		"한정의견을 표명하지 않았습니다. 특기사항 없음", // Manager A5b — 마침표가 절을 끊음
		// 「한정의견을 표명하지 않았으며 강조사항 없음」 은 Manager A5c 가 발동으로 뒤집음(이음 꼴 — w3ca5c_test.go TestW3ca5cNotEndedFires)
		"한정의견을 표명하지 않았습니다\n특기사항 없음", // 구현 — 줄바꿈도 절을 끊음(그 밖 갈래 뒤 창과 같은 경계)
		"한정의견 해당사항 없음, 특기사항 없음",     // 구현 — 명사 꼴에는 b2 를 쓰지 않음
		"한정의견 없습니다, 감사범위 제한도 없습니다",  // 구현 — 같음(「없습니다」)
	} {
		w3ca4Fire(t, op, false)
	}
}

// TestW3ca5bOldDenialsAsA4 는 옛 예외 셋에 꼬리 검사를 쓰지 않음(b1)을 A4 판정으로 고정함 — 출처: Manager A5b(판정표 0790 · 0579 · 0661).
func TestW3ca5bOldDenialsAsA4(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		{"적정의견. 한정의견 없음\n않으면 안 되는", DartAuditPass},    // 0790
		{"한정(限定)의견 아님 아니할 수 없", DartAuditUnconfirmed}, // 0579
		{"한정의견 아님 아니할 수 없", DartAuditUnconfirmed},     // 0661
	} {
		if o, _, _ := dartAuditClassify(&c.op); o != c.want {
			t.Errorf("%q → %s, want %s", c.op, o, c.want)
		}
	}
}

// TestW3ca5bTailOnNewDenials 는 E3 꼬리 검사를 새 명사 꼴 예외로 고정함 — 출처: 구현(A5 의 꼬리 경계 줄이 옛 예외 「아님 · 없음」 을 써서 b1 뒤에는 꼬리를 못 잼).
// 비문이지만 꼬리 경계(예외 끝에서 바로 · 한 글자 뒤) · 꼬리 길이(+5) · 꼬리를 rs 에서 읽음(창 19 밖)을 하나씩 가름. 명사 꼴이라 b2 가 대신 잡지 않음.
func TestW3ca5bTailOnNewDenials(t *testing.T) {
	w3ca4Fire(t, "한정의견 없습니다 아니할 수 없", true)                // 「아니할수없」 이 예외 끝에서 바로 시작(k == 예외 바이트 길이, 꼬리 +5 가 다 필요)
	w3ca4Fire(t, "한정감사의견(연결)(별도)이 없습니다 아니할 수 없", true)     // 예외 끝은 창 19 안, 이중 부정은 창 밖까지 — 꼬리는 rs 에서 읽음
	w3ca4Fire(t, "적정의견. 한정의견 없습니다. 않을 수 없는 사정은 없음", false) // 이중 부정이 예외 끝 한 글자 뒤 — 예외 그대로(통과)
	w3ca4Fire(t, "한정의견 해당사항 없음 않을 수 없", true)              // 꼬리 꼴 「않을수없」 — 동사 꼴에선 b2 가 먼저 잡아 명사 꼴로만 잼(변이 N08 생존 보강)
}

// TestW3ca5bLongClauseLinear 는 b2 가 긴 절에서 선형임을 고정함 — 출처: Manager A5b(적대 리뷰 입력 「한정의견을 표명하지 않」×20000), 구현(모든 「한정」 이 지워지는 꼴).
func TestW3ca5bLongClauseLinear(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		{strings.Repeat("한정의견을 표명하지 않", 20000), DartAuditNonClean},
		{strings.Repeat("한정의견 없습니다 ", 20000) + "한정의견을 표명하지 않았습니다", DartAuditNonClean}, // Manager A5c — 첫 「없습니다」 뒤에 「한」 이 이어져 발동(A5b 는 미발동)
	} {
		start := time.Now()
		if o, _, _ := dartAuditClassify(&c.op); o != c.want {
			t.Errorf("%d runes → %s, want %s", len([]rune(c.op)), o, c.want)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Fatalf("%d-rune clause took %s, want < 5s", len([]rune(c.op)), d)
		}
	}
}
