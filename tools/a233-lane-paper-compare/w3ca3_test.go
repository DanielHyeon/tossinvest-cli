package main

// w3ca3_test.go 는 W3c-A3 의 시험임(design D10 86 의 귀결 — Manager 판단): 「한정(限定)」 의 한자 표기는 경계에서 넘기지 않고 정규화 단계에서 걷어냄.
// 지킬 성질: 판정(「한정(限定)」 이 든 문장) = 판정(그 「(限定)」 을 지운 문장) — 판정 · 걸린 낱말 · 확인 불가 사유까지(원문 문장만 예외).
// 의견 문자열은 전부 합성 문장 · 이 패키지 시험 파일의 문자열 상수 · testdata 표본임(실호출 0).

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

// w3ca3Verdict 는 원문 문장을 뺀 판정 세 값임(성질 비교용).
type w3ca3Verdict struct {
	out          DartAuditOutcome
	word, reason string
}

func w3ca3Classify(s string) w3ca3Verdict {
	o, w, r := dartAuditClassify(&s)
	return w3ca3Verdict{o, w, r}
}

// TestW3ca3GlossDroppedEqualsPlain 는 W3c-A2 리뷰 탐침(P00 · P02 · P03 · P05 · P07)이 묶음 없는 꼴과 같은 판정이 됨을 고정함(M1 · M2).
func TestW3ca3GlossDroppedEqualsPlain(t *testing.T) {
	for _, c := range []struct {
		gloss, plain string
		want         w3ca3Verdict
	}{
		{"적정의견. 한정(限定)의견 없음", "적정의견. 한정의견 없음", w3ca3Verdict{DartAuditPass, "", ""}},                                       // P00 — 판정 용어 꼴 예외 「없음」(W3c-A4, D10 89; A3 는 비적정)
		{"적정의견.한정(限定) 의견 없음", "적정의견.한정 의견 없음", w3ca3Verdict{DartAuditPass, "", ""}},                                       // P02 — 같음
		{"한정(限定)감사의견 없음", "한정감사의견 없음", w3ca3Verdict{DartAuditUnconfirmed, "", dartAuditOpinionUnknown}},                   // P03 — 같음(「적정」 이 없어 확인 불가)
		{"적정의견. 한정(限定)의견을 내지 않음", "적정의견. 한정의견을 내지 않음", w3ca3Verdict{DartAuditPass, "", ""}},                               // W3c-A5 — 용어 꼴 예외 「내지않」 + 조사 「을」(D10 90; A4 는 비적정)
		{"적정(연결), 한정(限定) - 해당 없음", "적정(연결), 한정 - 해당 없음", w3ca3Verdict{DartAuditPass, "", ""}},                             // P05 — 묶음 없는 꼴의 기존 누수(D10 80 쉼표 · 하이픈 비경계)와 같아짐
		{"한정(限定)되는 것으로 해석되지 않습니다", "한정되는 것으로 해석되지 않습니다", w3ca3Verdict{DartAuditUnconfirmed, "", dartAuditOpinionUnknown}}, // P07 ↔ P08 — 묶음이 12자 창을 먹지 않음
		{"한정(限定)의견이 아님", "한정의견이 아님", w3ca3Verdict{DartAuditUnconfirmed, "", dartAuditOpinionUnknown}},                     // P04 — 용어 바로 뒤 「아님」
	} {
		g, p := w3ca3Classify(c.gloss), w3ca3Classify(c.plain)
		if g != c.want || p != c.want {
			t.Errorf("%q → %+v, plain %q → %+v, want both %+v", c.gloss, g, c.plain, p, c.want)
		}
	}
}

// TestW3ca3GlossNotDropped 는 걷어내지 않는 꼴을 고정함: 묶음 글자 앞 줄바꿈 · 「한정」 이 아닌 낱말 뒤 · 둘째 묶음.
func TestW3ca3GlossNotDropped(t *testing.T) {
	for _, op := range []string{
		"한정\n(限定)되지 않습니다", // 묶음 첫 글자 앞 줄바꿈 — 지금(eeb7b106b) 동작과 같게 걷어내지 않음
		"한정(\n限定)되지 않습니다",
		"한정(限定\n)되지 않습니다",
		"한정(限定)(限定)되지 않습니다", // 한 「한정」 에 한 묶음 — 둘째 묶음의 닫는 괄호는 경계
	} {
		s6Want(t, op, DartAuditNonClean, "한정", "")
	}
	// 「한정」 뒤가 아니면 걷어내지 않음 — 「적정(限定)」 의 「)」 는 「적정」 부정 창과 무관(그 창은 경계 없음), 통과
	s6Want(t, "적정(限定)의견", DartAuditPass, "", "")
	// 묶음 둘 — 앞 문장이 있어도 둘째 묶음이 남아 비적정(Manager 2026-12-09: 지금 동작 고정, 규칙 없음)
	s6Want(t, "적정의견. 한정(限定)(限定)되지 않습니다", DartAuditNonClean, "한정", "")
}

// TestW3ca3NFKCOnlyGloss 는 NFKC 뒤에야 「(」「)」 가 되는 괄호의 묶음을 고정함: 정규화 뒤 글자열에서 걷으므로 묶음 없는 꼴과 같은 판정(확인 불가).
// 원문 정규식(w3ca3GlossRe)에는 안 걸리는 꼴 — 성질 시험 (b) 가 이 꼴에 묶음을 하나 더 끼우지 않도록 NFKC 로 거름(Manager 2026-12-09: 지금 동작 고정).
func TestW3ca3NFKCOnlyGloss(t *testing.T) {
	plain := w3ca3Classify("한정되지 않습니다")
	want := w3ca3Verdict{DartAuditUnconfirmed, "", dartAuditOpinionUnknown}
	if plain != want {
		t.Fatalf("plain → %+v, want %+v", plain, want)
	}
	for _, op := range []string{"한정\uFE35限定\uFE36되지 않습니다", "한정\uFE59限定\uFE5A되지 않습니다", "한정\u207D限定\u207E되지 않습니다"} {
		if v := w3ca3Classify(op); v != want {
			t.Errorf("%q → %+v, want %+v", op, v, want)
		}
	}
}

// TestW3ca3SentenceKeepsGloss 는 걷어낸 뒤에도 「원문 문장」 이 원문 그대로(「(限定)」 포함)이고 자르기가 어긋나지 않음을 고정함(at 배열을 같이 지움).
func TestW3ca3SentenceKeepsGloss(t *testing.T) {
	for _, c := range []struct{ op, sentence string }{
		{"한정(限定) 의견입니다. 강조사항", "한정(限定) 의견입니다"},
		{"적정의견. 한정（限定）의견 있음", "한정（限定）의견 있음"}, // W3c-A4: 「없음」 은 용어 꼴 예외라 입력을 「있음」 으로 바꿈
		{"적정의견.\n한정( 限定 )감사의견。끝", "한정( 限定 )감사의견"},
		{"한정(限定)\u2028의견", "한정(限定)"},
		{"\uFA6C\uFAD0 한정(限定)의견 있음", "\uFA6C\uFAD0 한정(限定)의견 있음"}, // NFKC 로 3바이트 → 4바이트가 되는 호환 한자 앞(W3c-A 패닉 종류)
		{"한정(限定)의견 \uFA6C", "한정(限定)의견 \uFA6C"},                   // 같은 글자가 문장 끝
	} {
		v := s6Verdict(c.op)
		if v.Outcome != DartAuditNonClean || v.OpinionSentence != c.sentence {
			t.Errorf("%q: %+v, want nonclean with sentence %q", c.op, v, c.sentence)
		}
	}
	// 걸린 낱말이 묶음 뒤에 있음 — at 을 rs 와 같이 지우지 않으면 낱말 자리가 앞 문장으로 밀림(변이 H05)
	if v := s6Verdict("한정(限定)되지 않음. 의견거절"); v.Outcome != DartAuditNonClean || v.NonCleanWord != "의견거절" || v.OpinionSentence != "의견거절" {
		t.Errorf("word after gloss: %+v", v)
	}
	// 확인 불가 원문 문장도 원문 그대로
	op := "한정(限定)되지 않습니다. 기타"
	if v := s6Verdict(op); v.Outcome != DartAuditUnconfirmed || v.OpinionSentence != "한정(限定)되지 않습니다" {
		t.Errorf("%q: %+v", op, v)
	}
}

// w3ca3GlossRe 는 원문에서 「한정」 + 한자 표기 묶음을 찾음(줄바꿈 없는 공백 · 전각 공백 · 전각 괄호만 — 걷어내는 꼴과 같은 범위).
var w3ca3GlossRe = regexp.MustCompile(`한정[ \t\x{3000}]*[(（][ \t\x{3000}]*限定[ \t\x{3000}]*[)）]`)

// w3ca3Population 은 이 패키지 시험 파일의 문자열 상수(go/ast — 파일을 읽으므로 낡지 않음) + testdata 의 adt_opinion 값을 모음.
// 루프 · 연결로 만드는 생성 문자열은 빠짐 — 그 몫은 하네스(analysis/harness/w3ca3_verdicts)가 해석기 입구 기록으로 잼.
func w3ca3Population(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	var pop []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			pop = append(pop, s)
		}
	}
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("test files: %v %d", err, len(files))
	}
	fs := token.NewFileSet()
	for _, f := range files {
		af, err := parser.ParseFile(fs, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			if bl, ok := n.(*ast.BasicLit); ok && bl.Kind == token.STRING {
				if s, err := strconv.Unquote(bl.Value); err == nil {
					add(s)
				}
			}
			return true
		})
	}
	err = filepath.WalkDir("testdata", func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".json") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var walk func(v any)
		walk = func(v any) {
			switch x := v.(type) {
			case map[string]any:
				for k, y := range x {
					if s, ok := y.(string); ok && k == "adt_opinion" {
						add(s)
					} else {
						walk(y)
					}
				}
			case []any:
				for _, y := range x {
					walk(y)
				}
			}
		}
		var v any
		if json.Unmarshal(b, &v) == nil {
			walk(v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return pop
}

// TestW3ca3GlossPropertyOverLiterals 는 성질을 전수로 잼:
// (a) 「한정(限定)」 꼴이 든 문자열 s: classify(s) == classify(묶음을 지운 s)
// (b) 「한정」 이 든 문자열 s: 「한정」 마다 뒤에 「(限定)」 을 끼운 s' 에 대해 classify(s') == classify(s)
func TestW3ca3GlossPropertyOverLiterals(t *testing.T) {
	pop := w3ca3Population(t)
	na, nb, double := 0, 0, 0
	for _, s := range pop {
		if w3ca3GlossRe.MatchString(s) {
			p := w3ca3GlossRe.ReplaceAllString(s, "한정")
			// 한 「한정」 에 묶음이 둘(「한정(限定)(限定)」)이면 하나를 지운 p 에 다시 붙은 묶음이 생김 — 걷어내기는 「한정」 마다 하나뿐(넓히지 않음)이라 (a) 밖
			if w3ca3GlossRe.MatchString(p) {
				double++
				continue
			}
			na++
			if w3ca3Classify(s) != w3ca3Classify(p) {
				t.Errorf("(a) %q → %+v, without gloss %q → %+v", s, w3ca3Classify(s), p, w3ca3Classify(p))
			}
		}
		// 이미 묶음이 든 문자열은 (a) 몫 — 끼우면 한 「한정」 에 묶음이 둘이 되어 둘째가 남음(한 「한정」 에 한 묶음)
		// NFKC 뒤에야 묶음인 꼴(︵限定︶ 등)도 이미 묶음이 든 것 — 걷어내기는 정규화 뒤 글자열에서 함
		if strings.Contains(s, dartAuditQualifiedWord) && !w3ca3GlossRe.MatchString(norm.NFKC.String(s)) {
			nb++
			if g := strings.ReplaceAll(s, "한정", "한정(限定)"); w3ca3Classify(g) != w3ca3Classify(s) {
				t.Errorf("(b) %q → %+v, with gloss → %+v", s, w3ca3Classify(s), w3ca3Classify(g))
			}
		}
	}
	// 모집단이 비면 전칭 판정이 저절로 참이 되므로 하한을 둠(실측 수는 analysis/tdd/w3ca3-green.txt — RED 판 5613 · (a) 28 · (b) 192)
	if len(pop) < 4000 || na < 20 || nb < 150 {
		t.Fatalf("population too small: all %d, (a) %d, (b) %d", len(pop), na, nb)
	}
	t.Logf("population %d · (a) %d · (b) %d · (a) 밖 묶음 둘 %d", len(pop), na, nb, double)
}
