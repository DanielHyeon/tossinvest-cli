package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"testing"
)

// TestSelfTestCheckComparesVerifyCount 는 selfTestCheck 가 「Verify 가 본 단계 수 = 시장별 단계 수의 합」 을 비교함을 구조로 고정함.
// 지금은 두 수가 같은 목록(marketStages)에서 나와 행동 시험으로는 이 갈래에 닿지 못함 — Verify 가 단계를 건너뛰게 바뀌는 날
// 「verify 0단계」 로 빈 통과하지 않게 둔 검사라, 지우거나 조건을 죽인 변이를 본문의 문장 모양으로 잡음(변이 판 S05 가 살아남았던 자리).
func TestSelfTestCheckComparesVerifyCount(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "selftest.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	text := func(n ast.Node) string {
		var b bytes.Buffer
		if err := printer.Fprint(&b, fset, n); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	var body []ast.Stmt
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "selfTestCheck" {
			body = fn.Body.List
		}
	}
	// 맨 바깥 문장만 봄 — 조건문 안으로 옮겨져 건너뛸 수 있게 된 것은 세지 않음.
	verifyAt, sumAt, compareAt := -1, -1, -1
	for i, st := range body {
		switch s := st.(type) {
		case *ast.AssignStmt:
			if text(s) == "n, err := Verify(root)" {
				verifyAt = i
			}
		case *ast.RangeStmt:
			for _, in := range s.Body.List {
				if text(in) == "total += stages[m]" {
					sumAt = i
				}
			}
		case *ast.IfStmt:
			if s.Init != nil || text(s.Cond) != "n != total" || s.Else != nil || len(s.Body.List) != 1 {
				continue
			}
			if _, ok := s.Body.List[0].(*ast.ReturnStmt); ok {
				compareAt = i
			}
		}
	}
	if sumAt < 0 || verifyAt <= sumAt || compareAt <= verifyAt {
		t.Errorf("selfTestCheck top-level statements: sum at %d, Verify at %d, `if n != total { return … }` at %d — want all three, in that order", sumAt, verifyAt, compareAt)
	}
}
