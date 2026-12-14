package main

// r1c_rules_wiring_test.go 는 입력 검증의 배선(진입 함수 → 판정 함수 · seam → 진입 함수)을 AST 로 고정함.
// 까닭(자체 리뷰 적대 패스 지적 2): 지금 상수(2 · 6)는 검사를 통과하므로 「rulesCheck 가 nil 만 돌려줌」 · 「seam 초기값이 nil 만 돌려주는 함수」 는
// 지금 값에서 행동이 같음 — 행동 시험은 상수를 바꿀 수 없어 못 봄. 그래서 모양을 직접 셈.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestR1cRulesCheckWiring 은 rules_check.go 에서 ① rulesCheck 본문이 return 한 줄이고 그 값이
// checkBottomRecentWeeks(laneBReentryBottomRecentWeeks, laneBReentryBottomWeeks)(이 순서) 호출이며
// ② startRulesCheck 의 초기값이 이름 rulesCheck 그대로임을 고정함.
func TestR1cRulesCheckWiring(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(officialToolDir(t), "rules_check.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	entry, seam := "", ""
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Name.Name != "rulesCheck" {
				continue
			}
			entry = "<모양 다름>"
			if len(d.Body.List) != 1 {
				continue
			}
			r, ok := d.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(r.Results) != 1 {
				continue
			}
			c, ok := r.Results[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			fn, ok := c.Fun.(*ast.Ident)
			if !ok || len(c.Args) != 2 {
				continue
			}
			a0, ok0 := c.Args[0].(*ast.Ident)
			a1, ok1 := c.Args[1].(*ast.Ident)
			if ok0 && ok1 {
				entry = fn.Name + "(" + a0.Name + ", " + a1.Name + ")"
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				vs, ok := s.(*ast.ValueSpec)
				if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "startRulesCheck" {
					continue
				}
				seam = "<모양 다름>"
				if len(vs.Values) == 1 {
					if id, ok := vs.Values[0].(*ast.Ident); ok {
						seam = id.Name
					}
				}
			}
		}
	}
	if want := "checkBottomRecentWeeks(laneBReentryBottomRecentWeeks, laneBReentryBottomWeeks)"; entry != want {
		t.Errorf("rulesCheck 본문 %q, want return %s 한 줄", entry, want)
	}
	if seam != "rulesCheck" {
		t.Errorf("startRulesCheck 초기값 %q, want rulesCheck", seam)
	}
}
