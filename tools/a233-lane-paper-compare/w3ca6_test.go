package main

// w3ca6_test.go 는 W3c-A6 묶음 A(감사의견 절 경계)의 시험임 — 사람 결정 D10 93 · 94 · 95(2026-12-09).
// 대시 셋(- – —)과 쌍점(:)은 절 경계이고, 「한정」 이 든 절이 그 구분자로 끝나며 구분자 바로 뒤 절이 부정 어휘(열셋 — 공백 지운 꼴 열하나)로
// 시작하고 그 어휘가 낱말 경계(글 끝 · 줄바꿈 · 글자 아님 · 원문 공백)에서 끝나면 그 「한정」 은 미발동임.
// 문장은 전부 합성임 — 실제 종목명 · 종목코드 · 공시 문장 없음(「가나회계법인」 은 자리표시 이름). 실호출 0.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"
)

// w3ca6Want 는 의견 하나의 판정 갈래만 봄(비적정이면 걸린 낱말이 「한정」 인지도 봄).
func w3ca6Want(t *testing.T, op string, want DartAuditOutcome) {
	t.Helper()
	o, w, _ := dartAuditClassify(&op)
	if o != want || o == DartAuditNonClean && w != dartAuditQualifiedWord {
		t.Errorf("%q → %s[%s], want %s", op, o, w, want)
	}
}

// w3ca6Words 는 사람이 준 부정 어휘 열셋임(D10 95 원문 순서 그대로 — 공백 있는 꼴 포함).
var w3ca6Words = []string{"없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당 없음", "해당없음", "해당사항 없음", "해당사항없음", "미해당"}

// w3ca6Delims 는 사람이 이름 댄 구분자 넷임(D10 93 · 94 — 대시 `-` `–` `—` 와 쌍점 `:`).
var w3ca6Delims = []string{"-", "–", "—", ":"}

// TestW3ca6HumanExpectations 는 사람 기대값 표를 고정함 — 출처: D10 94 기대값 표(모집단 0198 · 0199 · 0336 · 0446 · 0513 · 0514 · 0541 · 0542) · D10 95 「다시 기대하는 값」.
func TestW3ca6HumanExpectations(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		// D10 94 — 「한정」 이 감사의견 라벨이고 뒷절이 특기사항 필드(비어 있음)라 발동
		{"한정 - 사항 없음", DartAuditNonClean},         // 0513
		{"한정 - 특기사항 없음", DartAuditNonClean},       // 0514
		{"한정(限定) - 사항 없음", DartAuditNonClean},     // 0541
		{"한정(限定) - 특기사항 없음", DartAuditNonClean},   // 0542
		{"적정(연결), 한정 - 해당 없음", DartAuditPass},     // 0198 — 「이건 한정의견이 아니다」(D10 93)
		{"적정(연결), 한정(限定) - 해당 없음", DartAuditPass}, // 0199
		{"적정의견.면제-한정됨", DartAuditNonClean},        // 0336 — 합성 문장 — 실제 공시 문형이 아님(D10 93): 대시가 앞 창 「면제」 를 끊음
		{"적정의견.한정됨-않음", DartAuditPass},            // 0446 — 합성 문장 — 실제 공시 문형이 아님(D10 93): 예외 「않음」
		// D10 95 「다시 기대하는 값」
		{"적정의견. 한정 - 없습니다", DartAuditPass},
		{"적정의견. 한정: 않습니다", DartAuditPass},
		{"적정의견. 한정 - 없음이 아님", DartAuditNonClean},          // 「이 줄이 발동으로 남는 것을 시험으로 고정해라」
		{"적정의견. 한정의견: 해당사항 없음 감사인 가나회계법인", DartAuditPass}, // 한 줄에 펴진 필드 목록 — 원문 공백이 낱말 경계
		{"적정의견. 한정: 아닙니다", DartAuditPass},
	} {
		w3ca6Want(t, c.op, c.want)
	}
}

// TestW3ca6NoCleanWordUnconfirmed 는 「적정」 이 없는 문장이 「한정」 이 지워져도 통과가 아니라 확인 불가임을 고정함 —
// 출처: D10 95 의 1 「모르는 것은 확인 불가가 맞다」(D10 80 「적정 없으면 확인 불가」 는 이 로트가 바꾸지 않음).
func TestW3ca6NoCleanWordUnconfirmed(t *testing.T) {
	for _, op := range []string{
		"한정 - 없습니다", "한정: 아닙니다", "한정의견: 해당사항 없음 감사인 가나회계법인", "한정 - 해당사항 없음",
		"한정의견 - 없음", "한정의견: 없음", "한정의견 — 해당 없음", "한정의견: 해당사항 없음",
	} {
		w3ca6Want(t, op, DartAuditUnconfirmed)
	}
}

// TestW3ca6WordDelimiterMatrix 는 어휘 열셋 × 구분자 넷을 한 줄씩 고정함(「적정의견. 한정 <구분자> <어휘>」) — 출처: D10 94 「여덟 어휘 × 구분자 넷 각 1줄」 · D10 95 열셋.
// 통과가 기대값이고, 「아니오」 · 「아니요」 는 「적정」 뒤 12자 창의 「아니」(D10 80 — 사람이 그대로 두라고 정함, D10 95 의 1)라 확인 불가. 어느 줄도 비적정이 아님.
func TestW3ca6WordDelimiterMatrix(t *testing.T) {
	for _, w := range w3ca6Words {
		for _, d := range w3ca6Delims {
			op := "적정의견. 한정 " + d + " " + w
			want := DartAuditPass
			if strings.HasPrefix(w, "아니") && w != "아님" && w != "아닙니다" {
				want = DartAuditUnconfirmed
			}
			w3ca6Want(t, op, want)
			if o, _, _ := dartAuditClassify(&op); o == DartAuditNonClean {
				t.Errorf("%q → nonclean, want not nonclean(행렬 어느 줄도 비적정 아님)", op)
			}
		}
	}
}

// TestW3ca6WordBoundaryTwoLines 는 어휘마다 두 줄을 고정함 — 출처: D10 95 「목록에 낱말을 하나 더할 때마다 시험 두 줄(그 낱말이 예외로 먹히는 줄, 낱말 경계가 없어 안 먹히는 줄)」.
// 먹히는 줄은 행렬(TestW3ca6WordDelimiterMatrix)의 대시 줄을 다시 씀. 안 먹히는 줄은 어휘 바로 뒤에 글자가 붙은 꼴 — 발동(비적정).
func TestW3ca6WordBoundaryTwoLines(t *testing.T) {
	glued := map[string]string{
		"없음": "이 아님", "아님": "이 아님", "않음": "이 아님", "해당 없음": "이 아님", "해당없음": "이 아님", "해당사항 없음": "이 아님", "해당사항없음": "이 아님", "미해당": "이 아님",
		"없습니다": "만", "아닙니다": "만", "않습니다": "만", "아니오": "라고 볼 수 없음", "아니요": "라고 볼 수 없음",
	}
	if len(glued) != len(w3ca6Words) {
		t.Fatalf("glued %d, words %d", len(glued), len(w3ca6Words))
	}
	for _, w := range w3ca6Words {
		eaten := "적정의견. 한정 - " + w
		want := DartAuditPass
		if w == "아니오" || w == "아니요" {
			want = DartAuditUnconfirmed // D10 80 12자 창(위 행렬과 같음)
		}
		w3ca6Want(t, eaten, want)
		w3ca6Want(t, "적정의견. 한정 - "+w+glued[w], DartAuditNonClean)
	}
	// Manager 넷째 측정의 같은 꼴(D10 95 (iv)) — 앞 「감사범위」 · 쌍점 꼴
	w3ca6Want(t, "적정의견. 감사범위 한정 - 아니요라고 볼 수 없음", DartAuditNonClean)
	w3ca6Want(t, "적정의견. 한정: 않습니다만", DartAuditNonClean)
}

// TestW3ca6StillFires 는 예외 목록 밖이라 발동으로 남는 줄을 고정함 — 출처: D10 94 「넣지 않는 것: 사항 없음 · 특기사항 없음 · 강조사항 없음」 · D10 95 「강조사항 아님」.
func TestW3ca6StillFires(t *testing.T) {
	for _, op := range []string{"한정 - 특기사항 없음", "한정 - 사항 없음", "한정 - 강조사항 없음", "한정 - 강조사항 아님", "적정의견. 한정 - 특기사항 없습니다"} {
		w3ca6Want(t, op, DartAuditNonClean)
	}
}

// TestW3ca6Probes 는 Manager 넷째 측정(X3 열)의 탐침 판정을 고정함 — 출처: 브리프 「탐침」 · D10 94 기대값 표 · D10 95 (iv).
func TestW3ca6Probes(t *testing.T) {
	for _, op := range []string{
		"적정의견. 감사범위가 한정되었는지: 아니오", "적정의견. 손해배상책임 한정 — 해당사항 없음", "적정의견. 한정 - 해당사항 없음",
		"적정의견. 한정의견 - 없음", "적정의견. 한정의견: 없음", "적정의견. 한정의견 — 해당 없음", "적정의견. 한정의견: 해당사항 없음",
		"적정의견. 한정: 없음 특기사항 없음",  // 원문 공백 경계(W3)
		"적정의견. 한정: 없음(주1)",      // 글자 아님(괄호) 경계
		"적정의견. 한정되는 것은 - 아닙니다",  // 절 끝(대시) 바로 뒤 예외
		"적정의견. 한정: 없음\n특기사항 없음", // 줄바꿈 경계(구현 — Manager 측정 밖)
	} {
		w3ca6Want(t, op, DartAuditPass)
	}
	for _, op := range []string{
		"적정의견. 한정 - 미해당사항",        // 「미해당」 뒤에 글자가 붙음 — 낱말 경계 없음
		"적정의견. 한정: 아닙니다. 다만 한정의견", // 둘째 「한정의견」 은 예외 밖
	} {
		w3ca6Want(t, op, DartAuditNonClean)
	}
}

// TestW3ca6Neighbours 는 이 로트가 바꾸면 안 되는 이웃의 지금 판정을 고정함 — 출처: 브리프 「바뀌면 안 되는 이웃」(8077e5c80 판정 그대로).
func TestW3ca6Neighbours(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		{"한정: 없음", DartAuditUnconfirmed},
		{"적정의견. 한정: 해당 없음", DartAuditPass},
		{"한정 -\n없음", DartAuditNonClean}, // 구분자와 어휘 사이 줄바꿈 — 예외 아님(줄바꿈은 W3c-D)
		{"적정의견. 한정 -\n해당사항 없음", DartAuditNonClean},
		{"한정\n- 없음", DartAuditNonClean},       // 줄바꿈이 먼저 절을 끊음 — 구분자 절이 아님
		{"한정(별도) - 해당 없음", DartAuditNonClean}, // 범위 표지 갈래가 예외보다 먼저
		{"한정(별도) - 해당사항 없음", DartAuditNonClean},
		{"적정의견. 이에 한정되지, 아니합니다", DartAuditPass}, // 쉼표는 절 경계 아님(D10 93 의 2)
		{"적정의견. 한정 − 없음", DartAuditPass},        // 빼기 기호 U+2212 는 구분자 아님(이름 댄 셋만)
		{"한정 ~ 없음", DartAuditUnconfirmed},
		{"한정 / 없음", DartAuditUnconfirmed},
		{"적정의견. 한정 ~ 없음", DartAuditPass},
		{"적정의견. 한정 / 없음", DartAuditPass},
		{"K-IFRS에 따른 적정의견. 감사범위는 이에 한정되지 않습니다", DartAuditPass},
		{"적정의견. 제3-1기 감사범위는 이에 한정되지 않습니다", DartAuditPass},
		{"한정 - 없음 - 한정", DartAuditNonClean}, // 둘째 「한정」 의 절은 구분자로 끝나지 않음
		// 물결 · 빗금은 절 경계가 아님(이름 댄 넷만, 브리프 A1) — 경계가 되면 앞 창 「면제」 가 끊겨 발동하고 뒤 창 「없음」 이 안 닿아 발동함(변이 A06)
		{"적정의견.면제~한정됨", DartAuditPass},
		{"적정의견.면제/한정됨", DartAuditPass},
		{"한정 ~ 특기사항 없음", DartAuditUnconfirmed},
		{"한정 / 특기사항 없음", DartAuditUnconfirmed},
	} {
		w3ca6Want(t, c.op, c.want)
	}
	// 「부적정 · 의견거절」 판정은 그대로(D10 93 — 「의견거절 - 해당 없음」 은 비적정 그대로) — 걸린 낱말까지 봄
	for op, word := range map[string]string{"의견거절 - 해당 없음": "의견거절", "부적정: 없음": "부적정"} {
		if o, w, _ := dartAuditClassify(&op); o != DartAuditNonClean || w != word {
			t.Errorf("%q → %s[%s], want nonclean[%s]", op, o, w, word)
		}
	}
}

// TestW3ca6FullwidthDelimiters 는 전각 · 소형 구분자가 NFKC 로 같은 글자가 되어 같은 판정임을 고정함 — 출처: 브리프 A1 「전각은 NFKC 로 같은 글자가 됨」.
func TestW3ca6FullwidthDelimiters(t *testing.T) {
	for _, d := range []string{"－", "﹣", "：", "﹕", "﹘"} {
		w3ca6Want(t, "적정의견. 한정 "+d+" 해당사항 없음", DartAuditPass)
		w3ca6Want(t, "적정의견. 한정 "+d+" 특기사항 없음", DartAuditNonClean)
	}
}

// TestW3ca6GlossEqualsPlain 은 걸쇠 「묶음 있는 문장의 판정 = 묶음 뺀 문장의 판정」(W3c-A3)이 이 로트의 시험 문장 전부에서 유지됨을 봄 — 출처: 브리프 「걸쇠」.
func TestW3ca6GlossEqualsPlain(t *testing.T) {
	var ops []string
	for _, w := range w3ca6Words {
		for _, d := range w3ca6Delims {
			ops = append(ops, "적정의견. 한정 "+d+" "+w, "한정 "+d+" "+w, "적정의견. 한정 "+d+" "+w+"이 아님")
		}
	}
	ops = append(ops, "한정 - 특기사항 없음", "적정(연결), 한정 - 해당 없음", "적정의견. 한정의견: 해당사항 없음 감사인 가나회계법인", "적정의견. 한정 -\n해당사항 없음")
	for _, op := range ops {
		g := strings.Replace(op, "한정", "한정(限定)", 1)
		if w3ca3Classify(op) != w3ca3Classify(g) {
			t.Errorf("%q → %+v, %q → %+v, want equal", op, w3ca3Classify(op), g, w3ca3Classify(g))
		}
	}
}

// TestW3ca6LongClauseLinear 는 구분자 예외가 절 끝을 「한정」 마다 다시 훑지 않음(절마다 한 번 — dartAuditAfterWindow)을 고정함 — 출처: 구현(W3c-A4 · A5c 의 선형 시험과 같은 5초 상한).
func TestW3ca6LongClauseLinear(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		{strings.Repeat("한정가", 20000) + " - 없음", DartAuditUnconfirmed}, // 모든 「한정」 이 구분자 예외로 지워짐 — 「적정」 없음
		{strings.Repeat("한정가", 20000) + " - 특기사항", DartAuditNonClean},  // 예외 아님 — 첫 「한정」 에서 발동
	} {
		start := time.Now()
		w3ca6Want(t, c.op, c.want)
		if d := time.Since(start); d > 5*time.Second {
			t.Fatalf("%d-rune clause took %s, want < 5s", len([]rune(c.op)), d)
		}
	}
}

// TestW3ca6BranchOrderPinned 는 dartAuditNegated 의 갈래 차례(범위 표지 → 구분자 예외 → 용어 꼴)를 소스 구조로 고정함 — 출처: 브리프 A2
// 「범위 표지 갈래(「한정(별도) - 해당 없음」)는 지금처럼 발동(표지 갈래가 먼저)」 · 「이 예외는 용어 꼴 갈래 앞에서 본다」.
// 범위 표지를 예외 뒤로 옮기는 변이(A31)는 행동으로 못 잡음: 표지 「(별도)」 · 「(연결)」 은 늘 닫는 괄호(Pe — 절 경계)로 끝나 그 「한정」 의 절 끝이
// 구분자가 아니므로 예외가 안 맞음. 그 안전은 닫는 괄호가 경계라는 우연에 기대므로, 차례 자체를 구조로 못 박음.
func TestW3ca6BranchOrderPinned(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "opendart_audit.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]token.Pos{}
	var termsEnd, lastDelim token.Pos
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "dartAuditNegated" {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.RangeStmt:
				if id, ok := x.X.(*ast.Ident); ok && pos[id.Name] == 0 {
					pos[id.Name] = x.Pos()
					if id.Name == "dartAuditQualifiedTerms" {
						termsEnd = x.End()
					}
				}
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok {
					if pos[id.Name] == 0 {
						pos[id.Name] = x.Pos()
					}
					if id.Name == "dartAuditDelimDenied" {
						lastDelim = x.Pos()
					}
				}
			}
			return true
		})
	}
	// D10 96: 용어 꼴의 구분자 예외는 용어 꼴 갈래 안(첫 호출), 그 밖 꼴의 절 끝 구분자 예외는 그 갈래 뒤(마지막 호출) — 범위 표지가 둘보다 먼저
	scope, terms, first, last := pos["dartAuditQualifiedScopes"], pos["dartAuditQualifiedTerms"], pos["dartAuditDelimDenied"], lastDelim
	if scope == 0 || terms == 0 || first == 0 || termsEnd == 0 || !(scope < terms && terms < first && first < termsEnd && termsEnd < last) {
		t.Fatalf("dartAuditNegated order scope %d · terms %d..%d · delimiter first %d last %d, want scope < terms < first delimiter < terms end < last delimiter", scope, terms, termsEnd, first, last)
	}
}

// TestW3ca6TrailingAndInvisible 는 W3c-A6 자기 리뷰가 짚은 빈 자리 둘을 고정함.
// ① 구분자가 의견의 마지막 글자인 꼴 — 다음 절이 비어 부정 어휘가 아니라 발동(dartAuditDelimDenied 의 `e+1 >= len(rs)` 가드만 닿는 입력).
// ② 보이지 않는 글자(ZWSP)는 낱말 경계가 아님 — 「없음」 뒤에 붙은 글자가 이어지면 낱말이 안 끝나 발동, 전각 공백(NFKC 로 공백)은 경계라 미발동.
// ③ 「(별도)한정 - 강조사항 없음」 은 대시 절 경계로 발동(「강조사항」 은 부정 어휘가 아님).
func TestW3ca6TrailingAndInvisible(t *testing.T) {
	for _, op := range []string{"한정:", "한정 -", "적정의견. 한정 —", "한정 -\n", "한정(限定) :"} {
		w3ca6Want(t, op, DartAuditNonClean)
	}
	w3ca6Want(t, "적정의견. 한정: 없음​특기사항", DartAuditNonClean)
	w3ca6Want(t, "적정의견. 한정: 없음　특기사항", DartAuditPass)
	w3ca6Want(t, "적정(연결), (별도)한정 - 강조사항 없음", DartAuditNonClean)
}

// TestW3ca6D1096TermDelimNarrowed 는 사람 결정 D10 96(「권장대로」)을 고정함 — 시험 문장은 모두 합성 문장(리뷰 · Manager 라벨 탐침), 실제 공시 문형이 아님.
// 용어 꼴(「한정의견」 · 「한정감사의견」)의 구분자 예외는 용어 바로 뒤, 또는 용어 + 조사 하나 바로 뒤 구분자만 — 라벨이 낀 꼴은 base 처럼 발동.
func TestW3ca6D1096TermDelimNarrowed(t *testing.T) {
	for _, op := range []string{
		"(연결)적정의견, (별도)한정의견 강조사항: 해당없음", "한정의견 특기사항: 없음", "감사의견: 한정의견 계속기업 불확실성: 해당없음",
		"감사의견 한정의견 강조사항 - 해당사항 없음", "적정의견. 한정의견 핵심감사사항: 해당사항 없음", "한정의견 감사인: 없음", "한정의견 근거 - 없음",
		"적정의견. 한정의견 여부: 없음", "적정의견. 한정의견 해당 여부: 해당없음", "적정의견. 한정의견 표명 여부: 아니오", "한정감사의견 강조사항: 미해당",
		"(연결)적정의견, (별도)한정(限定)의견 강조사항: 해당없음", // 묶음 짝(한자 표기)도 같은 판정
	} {
		w3ca6Want(t, op, DartAuditNonClean)
	}
	// 조사 하나 건너뛴 자리의 구분자는 예외(통과 유지)
	w3ca6Want(t, "적정의견. 한정의견은: 없음", DartAuditPass)
	w3ca6Want(t, "적정의견. 한정의견이 - 아닙니다", DartAuditPass)
	// 조사가 아닌 글자 하나(「서」)를 건너뛴 구분자는 예외 아님 — 발동(D10 96 「조사 하나」 를 조사 목록으로 고정, 합성 문장)
	w3ca6Want(t, "적정의견. 한정의견서: 없음", DartAuditNonClean)
	// 그 밖 꼴은 A6 그대로(절 끝 구분자) — D10 96 「W3c-D 에서 센 뒤 정함」
	for _, op := range []string{
		"적정의견. 한정 계속기업: 미해당", "적정의견. 한정 강조사항: 아닙니다", "적정의견. 감사범위 한정 여부: 미해당", "적정의견. 책임한정계약 체결 여부: 미해당",
		"적정의견. 한정되는 것은 - 아닙니다", "적정의견. 감사범위가 한정되었는지: 아니오",
	} {
		w3ca6Want(t, op, DartAuditPass)
	}
	w3ca6Want(t, "감사의견: 한정 특기사항: 미해당", DartAuditUnconfirmed)
	// 빼기 기호 「−」(U+2212)는 구분자가 아님 — 앞 창 「면제」 를 끊지 않아 통과(대시 「-」 면 발동, s6 시험). Manager 변이(구분자에 「−」 를 더함) 생존을 닫음.
	w3ca6Want(t, "적정의견.면제\u2212한정됨", DartAuditPass)
}

// TestW3ca6ObjectParticleDelim 은 용어 뒤 목적격 조사 「을 · 를」 하나를 건너뛴 자리의 구분자 예외를 고정함(D10 96 「용어(+조사 하나) 바로 뒤 구분자일 때만」 —
// 「을 · 를」 은 dartAuditQualifiedParticles 에만 있고 dartAuditTermParticles 에는 없음, Manager 변이 d16 생존을 닫음). 시험 문장은 합성 — 실제 공시 문형이 아님.
// 「적정」 이 없는 꼴이라 「한정」 이 지워지면 확인 불가, 「적정의견.」 이 붙으면 통과. 조사 뒤가 구분자가 아닌 꼴은 예외 아님(발동) — 을 · 를 예외가 넓어지지 않음.
func TestW3ca6ObjectParticleDelim(t *testing.T) {
	w3ca6Want(t, "한정의견을 - 해당없음", DartAuditUnconfirmed)
	w3ca6Want(t, "한정감사의견를: 아님", DartAuditUnconfirmed)
	w3ca6Want(t, "적정의견. 한정의견을: 없음", DartAuditPass)
	w3ca6Want(t, "적정의견. 한정의견를 - 미해당", DartAuditPass)
	// 대조군: 조사 뒤에 라벨이 낌 → 용어(+조사) 바로 뒤가 구분자 아님 → 발동
	w3ca6Want(t, "한정의견을 강조사항 - 해당없음", DartAuditNonClean)
	w3ca6Want(t, "적정의견. 한정의견를 강조사항: 아님", DartAuditNonClean)
}
