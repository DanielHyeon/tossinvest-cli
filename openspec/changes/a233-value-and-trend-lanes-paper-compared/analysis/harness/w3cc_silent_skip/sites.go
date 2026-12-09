//go:build ignore

// a233 W3c-C 「모르는 사유가 조용히 빠지는 자리」 열거 하네스(review §39 (d)) — 손으로 고르지 않고 AST 로 전부 셈.
// 실행: go run openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3cc_silent_skip/sites.go <report.go 경로>
// 대상: 체결(Trade) · 사건(Event)의 .Reason · .Kind 를 비교(== · !=) · switch 태그 · strings 함수 인자로 쓰는 자리.
// 출력: 줄 · 둘러싼 함수 · 식 원문(한 줄로). 처분(모르는 값이 빠지는지 · 고침 여부)은 사람이 읽고 measurements 파일에 적음.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"strings"
)

// 사유 · 종류 필드 이름 — 체결 · 사건 타입의 갈래 열쇠.
var fields = map[string]bool{"Reason": true, "Kind": true}

func isField(e ast.Expr) bool {
	s, ok := e.(*ast.SelectorExpr)
	return ok && fields[s.Sel.Name]
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: sites.go <report.go>")
		os.Exit(2)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, os.Args[1], nil, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	src := func(n ast.Node) string {
		var b bytes.Buffer
		printer.Fprint(&b, fset, n)
		return strings.Join(strings.Fields(b.String()), " ")
	}
	n := 0
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		name := fd.Name.Name
		if fd.Recv != nil {
			name = "reporter." + name
		}
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			var hit ast.Node
			kind := ""
			switch v := x.(type) {
			case *ast.BinaryExpr:
				if (v.Op == token.EQL || v.Op == token.NEQ) && (isField(v.X) || isField(v.Y)) {
					hit, kind = v, "compare"
				}
			case *ast.SwitchStmt:
				if v.Tag != nil && isField(v.Tag) {
					hit, kind = v.Tag, "switch-tag"
				}
			case *ast.CallExpr:
				if s, ok := v.Fun.(*ast.SelectorExpr); ok {
					if p, ok := s.X.(*ast.Ident); ok && p.Name == "strings" {
						for _, a := range v.Args {
							if isField(a) {
								hit, kind = v, "strings."+s.Sel.Name
							}
						}
					}
				}
			}
			if hit != nil {
				n++
				fmt.Printf("%d\t%s\t%s\t%s\n", fset.Position(hit.Pos()).Line, name, kind, src(hit))
			}
			return true
		})
	}
	fmt.Printf("# 합계 %d 자리\n", n)
}
