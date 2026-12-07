package official

// a235 design D2 — 읽기 전용 못 3종(사용자 조건 2026-12-07: 「그 change 의 메서드는 주문 · 상태를 쓰지 않는다는 것을
// 시그니처와 시험으로 못 박으세요」). 이름이 아니라 listed_stocks_reads.go 가 닿을 수 있는 것 전부를 셈.
// ① 선언 · 시그니처 고정, ② import · 수신자 사용 · 파일 밖 식별자 전수(판정 함수 하나 + 양성 대조군),
// ③ 실제 Client 를 기록 서버에 붙여 나간 요청 전수.
// 범위: 이 파일만 지킴 — 다른 파일에 Client 메서드를 더하는 것은 a233 화이트리스트 층의 몫.

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"net/http"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const a235ReadsFile = "listed_stocks_reads.go"

// a235AllowedImports 는 읽기 파일이 가져올 수 있는 패키지 전부임 — 모듈 내부 · net/http · os · reflect · unsafe 0.
var a235AllowedImports = map[string]bool{
	"context": true, "fmt": true, "net/url": true, "regexp": true, "strconv": true, "strings": true,
}

// a235AllowedUnresolved 는 파일 밖에서 오는 이름 중 허용하는 것임(universe 는 따로 셈).
// go/parser 는 import 한 패키지 이름도 미해소로 남기므로(2026-12-07 go1.26.5 실측) 허용 import 의 이름을 함께 둠 —
// 그 이름들은 위 import 허용 목록이 먼저 거름.
var a235AllowedUnresolved = map[string]bool{
	"Client": true, "ErrServer": true,
	"context": true, "fmt": true, "url": true, "regexp": true, "strconv": true, "strings": true,
}

// a235AllowedSelectorCalls 는 읽기 파일이 부를 수 있는 선택자 호출(메서드 이름 → 수신자 종류) 전부임 — 지금 파일이 쓰는 것만(외부 리뷰 1 · 6).
// 수신자 종류: "receiver" = 그 메서드의 수신자, 패키지 이름 = 그 import 식별자, "package var" = 이 파일의 패키지 var,
// "url.Values local" = `x := url.Values{}` 로 선언한 지역 변수. 이름만 맞는 아무 값의 메서드는 통과하지 않음.
var a235AllowedSelectorCalls = map[string]string{
	"get": "receiver", "Errorf": "fmt", "FormatBool": "strconv", "Join": "strings", "ContainsAny": "strings",
	"MustCompile": "regexp", "MatchString": "package var", "Set": "url.Values local",
}

// a235AllowedIdentCalls 는 식별자 호출(이름 → 종류) 전부임 — 내장 셋과 이 파일이 선언한 함수.
var a235AllowedIdentCalls = map[string]string{
	"make": "builtin", "append": "builtin", "len": "builtin",
	"nullResultError": "file func", "requiredFieldError": "file func", "sharesOutstandingMissing": "file func",
}

// a235ReceiverKind 는 선택자 호출 수신자 x 가 종류 kind 에 맞는지 봄.
func a235ReceiverKind(x ast.Expr, kind string, receivers map[*ast.Object]bool, pkgVars map[*ast.ValueSpec]bool) bool {
	id, ok := x.(*ast.Ident)
	if !ok {
		return false
	}
	switch kind {
	case "receiver":
		return id.Obj != nil && receivers[id.Obj]
	case "package var":
		vs, ok := a235ObjDecl(id).(*ast.ValueSpec)
		return ok && id.Obj.Kind == ast.Var && pkgVars[vs]
	case "url.Values local":
		as, ok := a235ObjDecl(id).(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || len(as.Lhs) != len(as.Rhs) {
			return false
		}
		for i, l := range as.Lhs {
			if lid, ok := l.(*ast.Ident); ok && lid.Obj == id.Obj {
				cl, ok := as.Rhs[i].(*ast.CompositeLit)
				sel, ok2 := cl.Type.(*ast.SelectorExpr)
				if !ok || !ok2 {
					return false
				}
				pkg, ok := sel.X.(*ast.Ident)
				return ok && pkg.Obj == nil && pkg.Name == "url" && sel.Sel.Name == "Values"
			}
		}
		return false
	default: // 패키지 이름 — 미해소 import 식별자만(같은 이름의 지역 값은 Obj 가 있음)
		return id.Obj == nil && id.Name == kind
	}
}

func a235ObjDecl(id *ast.Ident) any {
	if id.Obj == nil {
		return nil
	}
	return id.Obj.Decl
}

// a235WriteRoot 는 대입 · ++/-- · & 대상의 뿌리 식별자임(선택자 · 색인 · 역참조 · 괄호를 벗김).
func a235WriteRoot(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// listedStocksReadOnlyViolations 는 읽기 파일 소스 하나를 받아 읽기 전용 위반을 이름과 함께 전부 돌려줌(D2 ②).
// 실제 파일과 위반을 심은 대조군 소스에 같은 함수를 씀 — 판정이 둘로 갈라지지 않게.
func listedStocksReadOnlyViolations(src []byte) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, a235ReadsFile, src, 0)
	if err != nil {
		return []string{"parse: " + err.Error()}
	}
	var out []string
	// import 허용 목록 밖은 경로 이름으로 보고.
	for _, imp := range f.Imports {
		p, _ := strconv.Unquote(imp.Path.Value)
		if !a235AllowedImports[p] {
			out = append(out, fmt.Sprintf("import %q is not allowed", p))
		}
	}
	// 모든 메서드에서 수신자 식별자의 사용은 c.get(…) 호출의 수신자 자리뿐이어야 함 —
	// 별칭(d := c) · 인자 전달 · 다른 메서드 · 필드 접근 · 호출 없는 메서드 값(c.get)은 전부 위반.
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || fd.Body == nil {
			continue
		}
		for _, field := range fd.Recv.List {
			for _, name := range field.Names {
				if name.Obj != nil {
					out = append(out, a235ReceiverViolations(fd, name)...)
				}
			}
		}
	}
	// Client 는 메서드 수신자 타입 자리에서만 허용 — 그 밖(복합 리터럴 · new · 메서드 식 · 인자 · 변수 · 필드 · 패키지 var 초기화식)에서
	// 손에 쥔 Client 값은 수신자 규칙 밖이라 post · deleteAcct 를 부를 수 있음(구현 리뷰 R1 · Manager 변이 M9 · M14).
	receiverTypes := map[*ast.Ident]bool{}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv != nil {
			for _, field := range fd.Recv.List {
				ast.Inspect(field.Type, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						receiverTypes[id] = true
					}
					return true
				})
			}
		}
	}
	// 파일 밖 이름: universe ∪ 허용 목록 밖은 위반(같은 패키지의 New · buildOrderCreate · postWithHeaders 등).
	for _, id := range f.Unresolved {
		if id.Name == "Client" && !receiverTypes[id] {
			out = append(out, fmt.Sprintf("Client used outside a method receiver type (line %d)", fset.Position(id.Pos()).Line))
		}
		if types.Universe.Lookup(id.Name) == nil && !a235AllowedUnresolved[id.Name] {
			out = append(out, "unresolved identifier "+id.Name)
		}
	}
	// 호출 · 형 단언 · 함수 값 · 파일 밖 쓰기(외부 리뷰 1 · 6) — 식별자 규칙이 못 보는 길: 선택자 이름은 미해소 식별자가 아니고,
	// 수신자를 가린 지역 변수 · ctx.Value 로 받은 값 · 함수 필드는 다른 객체라 수신자 규칙 밖임.
	receivers, pkgVars, unresolved, ownFuncTypes := map[*ast.Object]bool{}, map[*ast.ValueSpec]bool{}, map[*ast.Ident]bool{}, map[*ast.FuncType]bool{}
	for _, id := range f.Unresolved {
		unresolved[id] = true
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			ownFuncTypes[d.Type] = true
			if d.Recv != nil {
				for _, field := range d.Recv.List {
					for _, name := range field.Names {
						if name.Obj != nil {
							receivers[name.Obj] = true
						}
					}
				}
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok && d.Tok == token.VAR {
					pkgVars[vs] = true
				}
			}
		}
	}
	line := func(n ast.Node) int { return fset.Position(n.Pos()).Line }
	write := func(e ast.Expr) {
		if id := a235WriteRoot(e); id != nil && unresolved[id] {
			out = append(out, fmt.Sprintf("file-outside name %s used as a write target (line %d)", id.Name, line(id)))
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			switch fun := x.Fun.(type) {
			case *ast.SelectorExpr:
				name := a235ExprString(fset, fun.X) + "." + fun.Sel.Name
				kind, ok := a235AllowedSelectorCalls[fun.Sel.Name]
				switch {
				case !ok:
					out = append(out, fmt.Sprintf("call to %s is not allowed (line %d)", name, line(x)))
				case !a235ReceiverKind(fun.X, kind, receivers, pkgVars):
					want := kind
					switch kind {
					case "receiver":
						want = "the method receiver"
					case "package var":
						want = "a package var"
					case "url.Values local":
						want = "a url.Values{} local"
					}
					out = append(out, fmt.Sprintf("call to %s on a receiver that is not %s (line %d)", name, want, line(x)))
				}
			case *ast.Ident:
				kind, ok := a235AllowedIdentCalls[fun.Name]
				fileFunc := fun.Obj != nil && fun.Obj.Kind == ast.Fun
				if !ok || (kind == "builtin" && fun.Obj != nil) || (kind == "file func" && !fileFunc) {
					out = append(out, fmt.Sprintf("call to %s is not allowed (line %d)", fun.Name, line(x)))
				}
			default:
				out = append(out, fmt.Sprintf("call to %s is not allowed (line %d)", a235ExprString(fset, x.Fun), line(x)))
			}
		case *ast.TypeAssertExpr:
			out = append(out, fmt.Sprintf("type assertion is not allowed (line %d)", line(x)))
		case *ast.InterfaceType:
			if x.Methods != nil && len(x.Methods.List) > 0 {
				out = append(out, fmt.Sprintf("interface type with methods is not allowed (line %d)", line(x)))
				for _, m := range x.Methods.List {
					if ft, ok := m.Type.(*ast.FuncType); ok {
						ownFuncTypes[ft] = true // 메서드 시그니처는 인터페이스 문구로만 셈
					}
				}
			}
		case *ast.FuncLit:
			ownFuncTypes[x.Type] = true // 함수 리터럴은 자기 문구로만 셈
			out = append(out, fmt.Sprintf("function literal is not allowed (line %d)", line(x)))
		case *ast.FuncType:
			if !ownFuncTypes[x] {
				out = append(out, fmt.Sprintf("function type is not allowed (line %d)", line(x)))
			}
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				write(l)
			}
		case *ast.IncDecStmt:
			write(x.X)
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				write(x.X)
			}
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				for _, e := range []ast.Expr{x.Key, x.Value} {
					if e != nil {
						write(e)
					}
				}
			}
		}
		return true
	})
	return out
}

func a235ExprString(fset *token.FileSet, e ast.Expr) string {
	var b strings.Builder
	if err := printer.Fprint(&b, fset, e); err != nil {
		return "<expr>"
	}
	return b.String()
}

// a235ReceiverViolations 는 메서드 본문에서 수신자 recv 가 c.get(…) 호출의 수신자 아닌 자리에 쓰인 곳을 셈.
func a235ReceiverViolations(fd *ast.FuncDecl, recv *ast.Ident) []string {
	allowed := map[*ast.Ident]bool{}
	selected := map[*ast.Ident]string{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Obj == recv.Obj && sel.Sel.Name == "get" {
					allowed[id] = true
				}
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Obj == recv.Obj {
				selected[id] = x.Sel.Name
			}
		}
		return true
	})
	var out []string
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || id.Obj != recv.Obj || allowed[id] {
			return true
		}
		if s, ok := selected[id]; ok {
			out = append(out, fmt.Sprintf("method %s: receiver %s used as %s.%s", fd.Name.Name, recv.Name, recv.Name, s))
		} else {
			out = append(out, fmt.Sprintf("method %s: receiver %s used as a value", fd.Name.Name, recv.Name))
		}
		return true
	})
	return out
}

func a235ParseReadsFile(t *testing.T) (*ast.File, *token.FileSet) {
	t.Helper()
	src, err := os.ReadFile(a235ReadsFile)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, a235ReadsFile, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f, fset
}

func a235Expr(t *testing.T, fset *token.FileSet, e ast.Expr) string {
	t.Helper()
	var b strings.Builder
	if err := printer.Fprint(&b, fset, e); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// D2 ① — 공개 표면 · 시그니처 · 구조체 필드 타입 · 패키지 수준 상태 · init · go 문을 고정.
// 구조체 필드는 값 타입뿐이라 함수 · 인터페이스 · *Client 를 실어 나를 수 없음.
func TestA235ListedStocksDeclarationsArePinned(t *testing.T) {
	f, fset := a235ParseReadsFile(t)
	exportedTypes, methods, funcs, vars := map[string]bool{}, map[string]string{}, []string{}, []string{}
	fieldTypes := map[string]bool{"string": true, "bool": true, "*bool": true, "*string": true}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.Name == "init" {
				t.Fatalf("%s declares init", a235ReadsFile)
			}
			if d.Recv == nil {
				if d.Name.IsExported() {
					funcs = append(funcs, d.Name.Name)
				}
				continue
			}
			if d.Name.IsExported() {
				var params, results []string
				for _, p := range d.Type.Params.List {
					for range max(1, len(p.Names)) {
						params = append(params, a235Expr(t, fset, p.Type))
					}
				}
				for _, r := range d.Type.Results.List {
					results = append(results, a235Expr(t, fset, r.Type))
				}
				methods[d.Name.Name] = fmt.Sprintf("(%s) (%s) (%s)", a235Expr(t, fset, d.Recv.List[0].Type),
					strings.Join(params, ", "), strings.Join(results, ", "))
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						exportedTypes[s.Name.Name] = true
					}
					st, ok := s.Type.(*ast.StructType)
					if !ok {
						t.Fatalf("type %s is not a struct", s.Name.Name)
					}
					for _, fl := range st.Fields.List {
						if ft := a235Expr(t, fset, fl.Type); !fieldTypes[ft] {
							t.Fatalf("type %s has a field of type %s", s.Name.Name, ft)
						}
					}
				case *ast.ValueSpec:
					if d.Tok == token.VAR {
						for _, n := range s.Names {
							vars = append(vars, n.Name)
						}
						// 패키지 var 초기화식은 regexp.MustCompile(문자열 리터럴) 하나뿐 — 초기화식 안에서 다른 일을 못 하게.
						if len(s.Names) != 1 || len(s.Values) != 1 {
							t.Fatalf("package var %v is not one name with one initializer", s.Names)
						}
						call, ok := s.Values[0].(*ast.CallExpr)
						if !ok || a235Expr(t, fset, call.Fun) != "regexp.MustCompile" || len(call.Args) != 1 {
							t.Fatalf("package var %s is not initialised by regexp.MustCompile(<literal>)", s.Names[0].Name)
						}
						if lit, ok := call.Args[0].(*ast.BasicLit); !ok || lit.Kind != token.STRING {
							t.Fatalf("package var %s pattern is not a string literal", s.Names[0].Name)
						}
					}
				}
			}
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			if g, ok := n.(*ast.GoStmt); ok {
				t.Fatalf("%s has a go statement at %s", a235ReadsFile, fset.Position(g.Pos()))
			}
			return true
		})
	}
	wantTypes := map[string]bool{"ListedStocksQuery": true, "ListedStock": true, "StockDetail": true}
	if !reflect.DeepEqual(exportedTypes, wantTypes) {
		t.Fatalf("exported types = %v, want %v", exportedTypes, wantTypes)
	}
	wantMethods := map[string]string{
		"ListedStocks": "(*Client) (context.Context, ListedStocksQuery) ([]ListedStock, error)",
		"StockDetails": "(*Client) (context.Context, []string) ([]StockDetail, error)",
	}
	if !reflect.DeepEqual(methods, wantMethods) {
		t.Fatalf("exported methods = %v, want %v", methods, wantMethods)
	}
	if len(funcs) != 0 {
		t.Fatalf("exported functions = %v, want none", funcs)
	}
	sort.Strings(vars)
	if !reflect.DeepEqual(vars, []string{"sharesOutstandingPattern", "stockDetailSymbolPattern"}) {
		t.Fatalf("package vars = %v, want [sharesOutstandingPattern stockDetailSymbolPattern]", vars)
	}
}

// D2 ② — 실제 파일은 위반 0.
func TestA235ListedStocksFileReachesNothingButGet(t *testing.T) {
	src, err := os.ReadFile(a235ReadsFile)
	if err != nil {
		t.Fatal(err)
	}
	if v := listedStocksReadOnlyViolations(src); len(v) != 0 {
		t.Fatalf("%s read-only violations:\n%s", a235ReadsFile, strings.Join(v, "\n"))
	}
}

// a235ProbeTemplate 은 위반 0 인 최소 읽기 메서드임 — 대조군은 여기에 한 줄만 심음.
const a235ProbeTemplate = `package official

import (
	"context"
	"fmt"
	/*IMPORT*/
)

func (c *Client) Probe(ctx context.Context) error {
	var raw []string
	if err := c.get(ctx, "/api/v1/stocks", nil, &raw); err != nil {
		return fmt.Errorf("%w: %s", ErrServer, err)
	}
	/*BODY*/
	return nil
}

/*DECL*/
`

// D2 ② 양성 대조군 — 같은 판정 함수가 심은 위반 하나하나를 그 이름으로 보고하는지 단언.
// 「위반 ≥ 1」이 아니라 문구로 가름: 다른 규칙이 우연히 잡아 주는 것을 통과로 치지 않음.
func TestA235ReadOnlyJudgeNamesEachPlantedViolation(t *testing.T) {
	plant := func(imp, body, decl string) []byte {
		src := strings.Replace(a235ProbeTemplate, "/*IMPORT*/", imp, 1)
		src = strings.Replace(src, "/*BODY*/", body, 1)
		return []byte(strings.Replace(src, "/*DECL*/", decl, 1))
	}
	// 수신자 선언(func (c *Client) Probe)만 있는 탐침은 위반 0 — Client 규칙이 수신자 자리를 위반으로 세지 않음.
	if v := listedStocksReadOnlyViolations(plant("", "", "")); len(v) != 0 {
		t.Fatalf("clean probe has violations: %v", v)
	}
	// Client 규칙 대조군 — 각 모양이 「이 규칙의 문구」로 걸리는지, 그리고 다른 규칙 문구로는 안 걸리는지(우연한 통과 금지) 단언.
	const clientRule = "Client used outside a method receiver type"
	// also: 같은 소스에서 Client 규칙 말고 걸려도 되는 문구 — new(Client) 는 호출 규칙(new 는 허용 목록 밖)도 반드시 어김.
	clientCases := []struct{ name, body, decl, also string }{
		{"composite literal", "x := &Client{}\n\t_ = x", "", ""},
		{"new", `_ = new(Client)`, "", "call to new is not allowed"},
		{"method expression", "f := (*Client).post\n\t_ = f", "", ""},
		{"function parameter", "", "func h(x *Client) { _ = x }", ""},
		{"package var initializer", "", "var leak = new(Client)", "call to new is not allowed"},
		{"helper function local (M9)", "", "func a235Sneaky() { x := &Client{}; _ = x }", ""},
	}
	for _, tc := range clientCases {
		v := listedStocksReadOnlyViolations(plant("", tc.body, tc.decl))
		client := false
		for _, s := range v {
			client = client || strings.HasPrefix(s, clientRule)
			if !strings.HasPrefix(s, clientRule) && (tc.also == "" || !strings.HasPrefix(s, tc.also)) {
				t.Fatalf("%s: violation %q is not the Client rule (all: %q)", tc.name, s, v)
			}
		}
		if !client {
			t.Fatalf("%s: no Client-rule violation (all: %q)", tc.name, v)
		}
	}
	cases := []struct {
		name, imp, body, want string
	}{
		{"post", "", `_ = c.post(ctx, "/api/v1/orders", nil, nil)`, "receiver c used as c.post"},
		{"getAcct", "", `_ = c.getAcct(ctx, "/api/v1/holdings", nil, nil)`, "receiver c used as c.getAcct"},
		{"postWithHeaders", "", `_ = c.postWithHeaders(ctx, "/api/v1/orders", nil, nil, nil)`, "receiver c used as c.postWithHeaders"},
		{"alias", "", "d := c\n\t_ = d", "receiver c used as a value"},
		{"argument", "", "fmt.Println(c)", "receiver c used as a value"},
		{"state write", "", "c.accountSeq.Store(1)", "receiver c used as c.accountSeq"},
		{"http client", "", "_ = c.hc", "receiver c used as c.hc"},
		{"method value", "", "g := c.get\n\t_ = g", "receiver c used as c.get"},
		{"same-package order builder", "", "buildOrderCreate(nil)", "unresolved identifier buildOrderCreate"},
		{"constructor", "", `_ = New(Credentials{}, "")`, "unresolved identifier New"},
		{"os import", `"os"`, "", `import "os" is not allowed`},
		{"net/http import", `"net/http"`, "", `import "net/http" is not allowed`},
		{"orderintent import", `"github.com/JungHoonGhae/tossinvest-cli/internal/orderintent"`, "",
			`import "github.com/JungHoonGhae/tossinvest-cli/internal/orderintent" is not allowed`},
	}
	for _, tc := range cases {
		v := listedStocksReadOnlyViolations(plant(tc.imp, tc.body, ""))
		found := false
		for _, s := range v {
			found = found || strings.Contains(s, tc.want)
		}
		if !found {
			t.Fatalf("%s: violations %q do not name %q", tc.name, v, tc.want)
		}
	}
}

// D2 ③ — 실제 Client(New + WithBaseURL + WithHTTPClient)로 생산 경로를 직접 돌려 나간 요청을 전부 셈.
// (a) 정상, (b) 첫 응답 401 → 토큰 갱신 → 200. /api/ 요청은 전부 그 메서드 경로의 본문 없는 GET, 계좌 헤더 없음.
// /api/ 밖 요청은 기존 인증의 POST /oauth2/token 뿐.
func TestA235OnlyGetsLeaveTheClient(t *testing.T) {
	reads := []struct {
		name, path, query, body string
		call                    func(*Client) error
	}{
		{"ListedStocks", "/api/v1/stocks/all", "commonShare=true&market=KOSPI&securityType=STOCK", a235ListedBody,
			func(c *Client) error {
				_, err := c.ListedStocks(context.Background(),
					ListedStocksQuery{Market: "KOSPI", SecurityType: "STOCK", CommonShare: a235BoolPtr(true)})
				return err
			}},
		{"StockDetails", "/api/v1/stocks", "symbols=005930%2CAAPL", a235DetailBody,
			func(c *Client) error {
				_, err := c.StockDetails(context.Background(), []string{"005930", "AAPL"})
				return err
			}},
	}
	for _, rd := range reads {
		for _, unauthorizedFirst := range []bool{false, true} {
			srv, seen := a235RecordingServer(t, http.StatusOK, rd.body, unauthorizedFirst)
			if err := rd.call(a235Client(t, srv)); err != nil {
				t.Fatalf("%s 401=%v: %v", rd.name, unauthorizedFirst, err)
			}
			wantAPI := 1
			if unauthorizedFirst {
				wantAPI = 2
			}
			all := seen()
			api := a235APIRequests(all)
			if len(api) != wantAPI {
				t.Fatalf("%s 401=%v: %d /api/ requests, want %d: %+v", rd.name, unauthorizedFirst, len(api), wantAPI, all)
			}
			for _, s := range api {
				want := a235Seen{method: http.MethodGet, path: rd.path, query: rd.query}
				if s != want {
					t.Fatalf("%s 401=%v: request %+v, want %+v", rd.name, unauthorizedFirst, s, want)
				}
			}
			for _, s := range all {
				if !strings.HasPrefix(s.path, "/api/") && (s.method != http.MethodPost || s.path != "/oauth2/token") {
					t.Fatalf("%s 401=%v: non-API request %+v is not the token exchange", rd.name, unauthorizedFirst, s)
				}
			}
		}
	}
}

// 외부 리뷰(Codex 2026-12-07) 1 · 6 의 우회 넷 — 식별자 · 수신자 규칙만으로는 위반 0 이던 소스(analysis/tdd/red-external-review.txt).
// 각 우회가 새 규칙(design D2 ② 「호출은 허용 목록 안에서만」 · 「파일 밖 이름에 쓰지 않는다」)의 문구로 걸리는지 단언.
// t.Errorf 로 전부 보고 — 한 우회가 앞의 실패에 가려지지 않게.
func TestA235ReadOnlyJudgeCatchesExternalReviewBypasses(t *testing.T) {
	plant := func(body, decl string) []byte {
		src := strings.Replace(a235ProbeTemplate, "/*IMPORT*/", "", 1)
		src = strings.Replace(src, "/*BODY*/", body, 1)
		return []byte(strings.Replace(src, "/*DECL*/", decl, 1))
	}
	cases := []struct {
		name, body, decl string
		want             []string // 각 문구가 위반 목록에 있어야 함
	}{
		{"(a) ctx.Value type assertion then .post", "if w, ok := ctx.Value(\"writer\").(interface {\n\t\tpost(context.Context, string, any, any) error\n\t}); ok {\n\t\t_ = w.post(ctx, \"/api/v1/orders\", nil, nil)\n\t}", "",
			[]string{"call to ctx.Value is not allowed", "type assertion is not allowed", "interface type with methods is not allowed", "call to w.post is not allowed"}},
		{"(a) same, receiver name c shadowed", "if c, ok := ctx.Value(\"writer\").(interface {\n\t\tpost(context.Context, string, any, any) error\n\t}); ok {\n\t\t_ = c.post(ctx, \"/api/v1/orders\", nil, nil)\n\t}", "",
			[]string{"call to ctx.Value is not allowed", "type assertion is not allowed", "interface type with methods is not allowed", "call to c.post is not allowed"}},
		{"(b) fmt.Println", `fmt.Println("x")`, "", []string{"call to fmt.Println is not allowed"}},
		{"(c) package sentinel write", `ErrServer = fmt.Errorf("replacement")`, "", []string{"file-outside name ErrServer used as a write target"}},
		{"(d) local struct func field", "s := struct{ f func() }{}\n\tif v, ok := ctx.Value(\"f\").(func()); ok {\n\t\ts.f = v\n\t}\n\ts.f()", "",
			[]string{"function type is not allowed", "call to s.f is not allowed"}},
	}
	for _, tc := range cases {
		v := listedStocksReadOnlyViolations(plant(tc.body, tc.decl))
		for _, w := range tc.want {
			found := false
			for _, s := range v {
				found = found || strings.HasPrefix(s, w)
			}
			if !found {
				t.Errorf("%s: violations %q do not name %q", tc.name, v, w)
			}
		}
	}
}

// 새 규칙마다 그 규칙만 어기는 양성 대조군 — 위반이 하나 이상이고 전부 그 규칙의 문구(다른 규칙이 대신 잡는 통과 금지).
func TestA235ReadOnlyJudgeNewRulesEachCatchAlone(t *testing.T) {
	plant := func(body, decl string) []byte {
		src := strings.Replace(a235ProbeTemplate, "/*IMPORT*/", "", 1)
		src = strings.Replace(src, "/*BODY*/", body, 1)
		return []byte(strings.Replace(src, "/*DECL*/", decl, 1))
	}
	cases := []struct{ name, body, decl, rule string }{
		{"selector call outside the list", `fmt.Println("x")`, "", "call to fmt.Println is not allowed"},
		{"builtin call outside the list", `println("x")`, "", "call to println is not allowed"},
		{"allowed method name on a wrong receiver", "var l a235L\n\t_ = l.Errorf(\"x\")", "type a235L struct{}\n\nfunc (a235L) Errorf(string) error { return nil }",
			"call to l.Errorf on a receiver that is not fmt"},
		{"allowed method name on a shadowing local", "stockDetailSymbolPattern := ctx\n\t_ = stockDetailSymbolPattern.MatchString(\"x\")", "",
			"call to stockDetailSymbolPattern.MatchString on a receiver that is not a package var"},
		{"type assertion", "var x any = ctx\n\t_, _ = x.(fmt.Stringer)", "", "type assertion is not allowed"},
		{"interface with methods", "var w interface{ post() }\n\t_ = w", "", "interface type with methods is not allowed"},
		{"function literal", "f := func() {}\n\t_ = f", "", "function literal is not allowed"},
		{"function type", "var f func()\n\t_ = f", "", "function type is not allowed"},
		{"function type field", "", "type a235S struct{ f func() }", "function type is not allowed"},
		{"assign to a file-outside name", "ErrServer = nil", "", "file-outside name ErrServer used as a write target"},
		{"inc of a file-outside name", "ErrServer++", "", "file-outside name ErrServer used as a write target"},
		{"address of a file-outside name", "_ = &ErrServer", "", "file-outside name ErrServer used as a write target"},
	}
	for _, tc := range cases {
		v := listedStocksReadOnlyViolations(plant(tc.body, tc.decl))
		if len(v) == 0 {
			t.Errorf("%s: no violations", tc.name)
			continue
		}
		for _, s := range v {
			if !strings.HasPrefix(s, tc.rule) {
				t.Errorf("%s: violation %q is not %q (all: %q)", tc.name, s, tc.rule, v)
			}
		}
	}
}

// 호출 허용 목록 = 실제 파일이 쓰는 호출 이름 집합 정확히 — 쓰지 않는 이름(예: post)이 목록에 더해지면 실패.
func TestA235CallAllowListIsExactlyWhatTheFileCalls(t *testing.T) {
	f, _ := a235ParseReadsFile(t)
	sel, ident := map[string]bool{}, map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			switch fun := call.Fun.(type) {
			case *ast.SelectorExpr:
				sel[fun.Sel.Name] = true
			case *ast.Ident:
				ident[fun.Name] = true
			}
		}
		return true
	})
	wantSel, wantIdent := map[string]bool{}, map[string]bool{}
	for k := range a235AllowedSelectorCalls {
		wantSel[k] = true
	}
	for k := range a235AllowedIdentCalls {
		wantIdent[k] = true
	}
	if !reflect.DeepEqual(sel, wantSel) || !reflect.DeepEqual(ident, wantIdent) {
		t.Fatalf("file calls selectors %v idents %v; allow-lists %v %v", a235SortedKeys(sel), a235SortedKeys(ident), a235SortedKeys(wantSel), a235SortedKeys(wantIdent))
	}
}
