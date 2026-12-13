//go:build ignore

// a233 R1 「파일에 없는 숫자」 열거 하네스(사람 결정 D10 110 자잘한 것 3 — 「그 세 파일을 정규식이 아니라 값·식 단위로 한 번 더 훑어」).
// go/ast 로 파일을 읽어 수가 들어 있는 식을 하나씩 찍음: ① 수 리터럴(INT · FLOAT) ② 글자 → 수 호출(ratio · big.NewRat · mustRat 등 — 인자 리터럴은
// 따로 세지 않음) ③ 숫자가 든 글자 리터럴(문구 · 형식 · 경로). 분류는 classify.py 의 파일:줄 표가 함 — 이 하네스는 열거만.
// 실행: 인자에 .go 파일이 오면 go run 이 그것까지 컴파일하므로 먼저 빌드함(메모리 상한 안에서) —
// go build -o <스크래치>/r1scan scan.go 뒤 <스크래치>/r1scan <도구>/report.go <도구>/edgar.go <도구>/disclosure_{asof,cache,dividend,http}.go | python3 classify.py
// (glob disclosure_*.go 는 _test.go 까지 잡으므로 쓰지 않음 — 측정 모집단은 _test 아닌 네 파일).
// 출력: 파일:줄 \t 종류 \t 식 \t 값 \t 둘러싼 선언 — 그리고 끝에 종류별 · 파일별 수. 읽기만 함(파일 · 네트워크 쓰기 0).
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

var convCalls = map[string]bool{"ratio": true, "mustRat": true, "NewRat": true, "SetString": true, "SetFloat64": true, "SetInt64": true, "NewInt": true}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: scan.go <file.go> ...")
		os.Exit(2)
	}
	counts := map[string]int{}
	total := 0
	for _, path := range os.Args[1:] {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		name := filepath.Base(path)
		src := func(n ast.Node) string {
			var b strings.Builder
			printer.Fprint(&b, fset, n)
			return strings.Join(strings.Fields(b.String()), " ")
		}
		for _, d := range f.Decls {
			owner := ""
			switch d := d.(type) {
			case *ast.FuncDecl:
				owner = "func " + d.Name.Name
				if d.Recv != nil && len(d.Recv.List) == 1 {
					owner = "func (" + src(d.Recv.List[0].Type) + ")." + d.Name.Name
				}
			case *ast.GenDecl:
				var names []string
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.ValueSpec:
						for _, n := range s.Names {
							names = append(names, n.Name)
						}
					case *ast.TypeSpec:
						names = append(names, s.Name.Name)
					}
				}
				owner = d.Tok.String() + " " + strings.Join(names, ",")
				if len(owner) > 60 {
					owner = owner[:60] + "…"
				}
			}
			emit := func(n ast.Node, kind, expr, val string) {
				counts[kind]++
				counts[name]++
				total++
				fmt.Printf("%s:%d\t%s\t%s\t%s\t%s\n", name, fset.Position(n.Pos()).Line, kind, expr, val, owner)
			}
			ast.Inspect(d, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					fn := ""
					switch y := x.Fun.(type) {
					case *ast.Ident:
						fn = y.Name
					case *ast.SelectorExpr:
						fn = y.Sel.Name
					}
					if convCalls[fn] && len(x.Args) > 0 {
						allLit := true
						var vals []string
						for _, a := range x.Args {
							bl, ok := a.(*ast.BasicLit)
							if !ok {
								allLit = false
								break
							}
							vals = append(vals, bl.Value)
						}
						if allLit {
							emit(x, "conv-call", src(x), strings.Join(vals, ","))
							return false // 인자 리터럴을 따로 세지 않음
						}
					}
				case *ast.BasicLit:
					switch x.Kind {
					case token.INT, token.FLOAT:
						emit(x, "num-lit", src(x), x.Value)
					case token.STRING:
						s, err := strconv.Unquote(x.Value)
						if err == nil && strings.IndexFunc(s, unicode.IsDigit) >= 0 {
							v := strings.ReplaceAll(s, "\n", `\n`)
							if len([]rune(v)) > 140 {
								v = string([]rune(v)[:140]) + "…"
							}
							emit(x, "digit-string", "\""+v+"\"", "")
						}
					}
				}
				return true
			})
		}
	}
	fmt.Printf("# 합계 %d\n", total)
	var ks []string
	for k := range counts {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("# %s %d\n", k, counts[k])
	}
}
