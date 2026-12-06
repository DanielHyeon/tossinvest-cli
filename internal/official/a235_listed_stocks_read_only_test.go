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
	return out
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
	clientCases := []struct{ name, body, decl string }{
		{"composite literal", "x := &Client{}\n\t_ = x.post(ctx, \"/api/v1/orders\", nil, nil)", ""},
		{"new", `_ = new(Client).deleteAcct(ctx, "/api/v1/orders/1", nil)`, ""},
		{"method expression", "f := (*Client).post\n\t_ = f", ""},
		{"function parameter", "", "func h(x *Client) { _ = x.post(context.Background(), \"/api/v1/orders\", nil, nil) }"},
		{"package var initializer", "", "var leak = new(Client)"},
		{"helper function local (M9)", "", "func a235Sneaky() { x := &Client{}; _ = x }"},
	}
	for _, tc := range clientCases {
		v := listedStocksReadOnlyViolations(plant("", tc.body, tc.decl))
		if len(v) == 0 {
			t.Fatalf("%s: no violations", tc.name)
		}
		for _, s := range v {
			if !strings.HasPrefix(s, clientRule) {
				t.Fatalf("%s: violation %q is not the Client rule (all: %q)", tc.name, s, v)
			}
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
