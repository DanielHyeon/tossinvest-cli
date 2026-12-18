package console

// a241 task 1.3 — 콘솔이 옮겨 적은 엔진 값이 엔진 원본과 같은지 원본 파일을 읽어 고정함(design D3,
// spec 「예상 손절선은 엔진이 실제로 쓸 값으로 계산한다」). 엔진 패키지는 import 하지 않음(static_test.go 금지) —
// 소스를 go/parser 로 읽기만 함.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestA241TrailingFloorFactorsMatchTheEngine 은 추적 하한 배율 세 값이 엔진 상수와 같은지 봄 — 엔진 값이 바뀌면 실패함.
func TestA241TrailingFloorFactorsMatchTheEngine(t *testing.T) {
	const path = "../app/engine/a218_trailing_floor.go"
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("엔진 추적 하한 파일을 읽지 못함: %v", err)
	}
	engine := map[string]string{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			value := spec.(*ast.ValueSpec)
			for i, name := range value.Names {
				if i >= len(value.Values) {
					continue
				}
				lit, ok := value.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("엔진 상수 %s 가 문자열 리터럴이 아님(%T) — 대조 방법을 다시 정해야 함", name.Name, value.Values[i])
				}
				text, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				engine[name.Name] = text
			}
		}
	}
	for engineName, consoleValue := range map[string]string{
		"trailingFloorTrigger":           preTradeTrailTrigger,
		"trailingFloorKeep":              preTradeTrailKeep,
		"trailingFloorUSBreakEvenMargin": preTradeTrailUSMargin,
	} {
		got, ok := engine[engineName]
		if !ok {
			t.Errorf("엔진에 %s 상수가 없음 — 이름이 바뀌었으면 콘솔 사본과 이 시험을 같이 고칠 것", engineName)
			continue
		}
		if got != consoleValue {
			t.Errorf("엔진 %s = %q, 콘솔 사본 = %q — 예상 손절선 설명이 엔진과 어긋남", engineName, got, consoleValue)
		}
	}
}

// TestA241BreakEvenUsesTheEnginesCostModelConstructor 는 본전 계산의 비용 모형이 엔진과 같은 생성자인지 봄.
//
// 엔진: cmd/tossctl/engine.go 의 engine.ExitObserverOptions{ … Costs: costs.DefaultModel() … } — ExitObserver.breakEven 이
// 그 opts.Costs 로 BreakEvenSellPrice 를 부름. 콘솔: a241_pretrade.go 가 costs.DefaultModel() 을 부름. 한쪽이 바뀌면 실패함.
func TestA241BreakEvenUsesTheEnginesCostModelConstructor(t *testing.T) {
	const enginePath = "../../cmd/tossctl/engine.go"
	file, err := parser.ParseFile(token.NewFileSet(), enginePath, nil, 0)
	if err != nil {
		t.Fatalf("엔진 배선 파일을 읽지 못함: %v", err)
	}
	var constructors []string
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		typ, ok := lit.Type.(*ast.SelectorExpr)
		if !ok || typ.Sel.Name != "ExitObserverOptions" {
			return true
		}
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if key, isIdent := kv.Key.(*ast.Ident); !ok || !isIdent || key.Name != "Costs" {
				continue
			}
			constructors = append(constructors, exprText(kv.Value))
		}
		return true
	})
	if len(constructors) != 1 || constructors[0] != "costs.DefaultModel()" {
		t.Fatalf("엔진 ExitObserverOptions.Costs 생성자 = %q, want [costs.DefaultModel()] — 콘솔 본전 계산의 생성자를 같이 바꿀 것", constructors)
	}

	source, err := os.ReadFile("a241_pretrade.go")
	if err != nil {
		t.Fatal(err)
	}
	code := strings.Join(nonCommentLines(string(source)), "\n")
	if strings.Count(code, "costs.DefaultModel().BreakEvenSellPrice(") != 1 || strings.Count(code, "costs.") != 1 {
		t.Fatal("a241_pretrade.go 의 본전 계산이 costs.DefaultModel().BreakEvenSellPrice 한 자리가 아님")
	}
}

// exprText 는 시험이 비교할 짧은 식 표기임(선택자 · 인자 없는 호출만).
func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprText(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		if len(x.Args) == 0 {
			return exprText(x.Fun) + "()"
		}
	}
	return "?"
}
