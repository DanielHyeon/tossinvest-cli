package main

// static_official_test.go 는 design D1 의 「의존성 폐포 시험」 과 사람 결정 4a 세 겹 중 첫째·둘째를 고정함
// (spec 「비교 관측 도구는 주문·변경 권한을 갖지 않는다」, 선례 tools/a140-breakout-signal-shadow/static_test.go).
//
//   - 폐포: `go list -deps` 로 이 패키지가 실제로 끌어오는 패키지 전부를 보고 금지 목록 0 을 단언함.
//   - 겹 1: 도구의 비-시험 소스 AST 에서 금지 메서드 이름이 식별자·문자열로 0 번 나옴 + internal/official 의 별칭·점·빈 import 금지,
//     그리고 금지 이름 목록이 internal/official 의 쓰기 메서드 전부와 같음(열거 대조).
//   - 겹 2: go/types 로 도구 소스를 타입 검사해 internal/orderintent·internal/trading 에 속한 객체·타입이 쓰인 자리를
//     화이트리스트(지금 빈 목록)와 대조함 — 직접 import 한 선택자뿐 아니라 official 의 반환 값을 거쳐 닿는 타입도 셈.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

const officialModule = "github.com/JungHoonGhae/tossinvest-cli/"

// officialForbiddenMethods 는 공식 클라이언트의 쓰기 메서드 이름 전부임. design D1 의 다섯에 더해
// ModifyConditionalOrder·ModifyConditionalOrderRef 가 있음 — 아래 열거 대조가 그 둘을 찾아냄(2026-12-07, 로트 3).
var officialForbiddenMethods = []string{
	"PlaceOrder", "CancelOrder", "ModifyOrder", "CreateConditionalOrder", "CancelConditionalOrder",
	"ModifyConditionalOrder", "ModifyConditionalOrderRef",
}

// officialForbiddenPackages 는 폐포에 하나도 있으면 안 되는 패키지(정확히 그 경로 또는 그 아래).
// internal/orderintent·internal/trading 은 뺌 — internal/official 이 import 하므로(사람 결정 4a), 대신 겹 2 가 지킴.
var officialForbiddenPackages = []string{
	"internal/execgw", "internal/journal", "internal/flatten", "internal/manualbuy",
}

// officialForbiddenPackagePrefix 는 이름이 이것으로 시작하는 패키지 전부 금지(internal/protection, internal/protectionX …).
const officialForbiddenPackagePrefix = "internal/protection"

// officialSymbolWhitelist 는 도구 소스가 internal/orderintent·internal/trading 에서 쓸 수 있는 심볼임. 지금은 빈 목록 —
// 새 심볼이 필요하면 여기를 고쳐야 하고 그 변경이 리뷰에 보임.
var officialSymbolWhitelist = map[string]bool{}

var officialWatchedPackages = map[string]bool{
	officialModule + "internal/orderintent": true,
	officialModule + "internal/trading":     true,
}

func officialToolDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("이 시험 파일 위치를 못 찾음")
	}
	return filepath.Dir(thisFile)
}

func officialGo(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("go 실행 파일이 없음 — 폐포·타입 검사를 못 하면 통과가 아니라 실패: %v", err)
	}
	cmd := exec.Command(goBin, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s 실패: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return out
}

// officialToolSources 는 도구의 비-시험 소스 전부를 같은 fset 으로 읽음.
func officialToolSources(t *testing.T, fset *token.FileSet) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(officialToolDir(t), "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s 읽기 실패: %v", path, err)
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		t.Fatal("비-시험 소스가 0개 — 아무것도 안 잼")
	}
	return files
}

// 폐포: 금지 패키지 0. 양성 대조로 internal/official 이 폐포에 있는지도 봄(실제 폐포를 보고 있다는 증거).
func TestOfficialClosureHasNoForbiddenPackages(t *testing.T) {
	out := officialGo(t, officialToolDir(t), "list", "-deps", ".")
	var internal []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if rel, ok := strings.CutPrefix(line, officialModule); ok {
			internal = append(internal, rel)
		}
	}
	sawOfficial := false
	for _, rel := range internal {
		if rel == "internal/official" {
			sawOfficial = true
		}
		for _, bad := range officialForbiddenPackages {
			if rel == bad || strings.HasPrefix(rel, bad+"/") {
				t.Errorf("폐포에 금지 패키지 %s 가 있음", rel)
			}
		}
		if strings.HasPrefix(rel, officialForbiddenPackagePrefix) {
			t.Errorf("폐포에 금지 패키지 %s 가 있음(%s* 금지)", rel, officialForbiddenPackagePrefix)
		}
	}
	if !sawOfficial {
		t.Fatalf("폐포에 internal/official 이 없음 — 이 시험이 실제 폐포를 안 보고 있음: %v", internal)
	}
	t.Logf("폐포의 저장소 내부 패키지 %d개: %v", len(internal), internal)
}

// 겹 1: 금지 메서드 이름은 도구 소스의 어떤 식별자(호출·메서드 값·메서드 식·인터페이스 메서드 선언)로도,
// 문자열(reflect MethodByName 등)로도 나오지 않음. internal/official 은 제 이름으로만 import.
func TestOfficialNoOrderMethodNamedInSource(t *testing.T) {
	forbidden := map[string]bool{}
	for _, n := range officialForbiddenMethods {
		forbidden[n] = true
	}
	fset := token.NewFileSet()
	for _, file := range officialToolSources(t, fset) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.Ident:
				if forbidden[n.Name] {
					t.Errorf("%s: 도구 소스가 %s 를 이름으로 씀 — 주문 메서드 호출·참조 금지", fset.Position(n.Pos()), n.Name)
				}
			case *ast.BasicLit:
				if n.Kind == token.STRING {
					for name := range forbidden {
						if strings.Contains(n.Value, name) {
							t.Errorf("%s: 도구 소스 문자열에 %s 가 있음 — reflect 우회 금지", fset.Position(n.Pos()), name)
						}
					}
				}
			}
			return true
		})
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if path == officialModule+"internal/official" && spec.Name != nil {
				t.Errorf("%s: internal/official 을 %q 로 import — 별칭·점·빈 import 금지(이름 고정이 모든 사용을 보게 함)",
					fset.Position(spec.Pos()), spec.Name.Name)
			}
		}
	}
}

// 겹 1 완전성: internal/official 의 *Client 공개 메서드 중 쓰기 메서드 집합 == officialForbiddenMethods.
//
// 쓰기 판별 기준: 메서드 본문(클로저 포함)에 http.MethodPost·MethodPut·MethodPatch·MethodDelete 선택자나
// "POST"·"PUT"·"PATCH"·"DELETE" 문자열이 있으면 쓰기 원시이고, 받는 쪽 변수로 쓰기 메서드를 부르는(c.post(…)) 메서드도 쓰기임(고정점).
// 고른 이유: 파일 이름(orders_write.go)은 관례라 새 파일에서 깨지고, 「c.get 만 부름」 은 getAcct·getWithHeaders 같은 읽기 변형을
// 일일이 적어야 함 — HTTP 동사는 요청을 만드는 자리에서 반드시 적히는 값이라 가장 단단함.
// 한계(못 봄): 동사를 변수·인자로 넘겨 만드는 요청, *Client 가 아닌 타입(tokenManager 의 토큰 교환 POST 는 의도적으로 제외됨 —
// c.tm.token 은 받는 쪽 직접 호출이 아님)·함수 값·인터페이스를 거친 호출, 시험 파일, 패키지 밖 쓰기 경로.
func TestOfficialForbiddenListCoversEveryWriteMethod(t *testing.T) {
	dir := filepath.Join(officialToolDir(t), "..", "..", "internal", "official")
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("internal/official 소스를 못 찾음(%s): %v", dir, err)
	}
	type method struct {
		recv string
		body *ast.BlockStmt
	}
	methods := map[string]method{}
	fset := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Body == nil {
				continue
			}
			typ := fn.Recv.List[0].Type
			if star, ok := typ.(*ast.StarExpr); ok {
				typ = star.X
			}
			if id, ok := typ.(*ast.Ident); !ok || id.Name != "Client" {
				continue
			}
			recv := ""
			if len(fn.Recv.List[0].Names) == 1 {
				recv = fn.Recv.List[0].Names[0].Name
			}
			methods[fn.Name.Name] = method{recv: recv, body: fn.Body}
		}
	}
	writeVerb := map[string]bool{"MethodPost": true, "MethodPut": true, "MethodPatch": true, "MethodDelete": true}
	writeLit := map[string]bool{`"POST"`: true, `"PUT"`: true, `"PATCH"`: true, `"DELETE"`: true}
	write := map[string]bool{}
	for name, m := range methods {
		ast.Inspect(m.body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.SelectorExpr:
				if x, ok := n.X.(*ast.Ident); ok && x.Name == "http" && writeVerb[n.Sel.Name] {
					write[name] = true
				}
			case *ast.BasicLit:
				if writeLit[n.Value] {
					write[name] = true
				}
			}
			return true
		})
	}
	if len(write) == 0 {
		t.Fatal("쓰기 원시가 0개 — 판별 기준이 아무것도 못 잡음(표본 0 이면 대조가 저절로 통과함)")
	}
	for changed := true; changed; {
		changed = false
		for name, m := range methods {
			if write[name] || m.recv == "" {
				continue
			}
			ast.Inspect(m.body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if x, ok := sel.X.(*ast.Ident); ok && x.Name == m.recv && write[sel.Sel.Name] {
						write[name] = true
						changed = true
					}
				}
				return true
			})
		}
	}
	var exported []string
	for name := range write {
		if ast.IsExported(name) {
			exported = append(exported, name)
		}
	}
	sort.Strings(exported)
	listed := append([]string(nil), officialForbiddenMethods...)
	sort.Strings(listed)
	if strings.Join(exported, ",") != strings.Join(listed, ",") {
		t.Fatalf("internal/official 공개 쓰기 메서드 %v ≠ 금지 목록 %v — 목록에 없는 쓰기 메서드가 있거나 목록이 낡음", exported, listed)
	}
	t.Logf("공개 쓰기 메서드 %d개: %v (쓰기 원시 포함 전체 %d개)", len(exported), exported, len(write))
}

// officialTypeCheck 는 도구의 비-시험 소스를 go list -export 의 컴파일 결과로 타입 검사함(겹 2 · 공식 심볼 화이트리스트 · offline 도달 시험이 같이 씀).
func officialTypeCheck(t *testing.T) (*token.FileSet, []*ast.File, *types.Info, *types.Package) {
	t.Helper()
	dir := officialToolDir(t)
	exports := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(officialGo(t, dir, "list", "-export", "-deps", "-f", "{{.ImportPath}}\t{{.Export}}", "."))), "\n") {
		path, file, _ := strings.Cut(line, "\t")
		if file != "" {
			exports[path] = file
		}
	}
	fset := token.NewFileSet()
	files := officialToolSources(t, fset)
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		file, ok := exports[path]
		if !ok {
			return nil, fmt.Errorf("export data 없음: %s", path)
		}
		return os.Open(file)
	})
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Types:      map[ast.Expr]types.TypeAndValue{},
	}
	pkg, err := (&types.Config{Importer: imp}).Check("a233main", fset, files, info)
	if err != nil {
		t.Fatalf("도구 소스 타입 검사 실패: %v", err)
	}
	return fset, files, info, pkg
}

// 겹 2: 도구 소스가 internal/orderintent·internal/trading 에 닿는 자리(import, 그 패키지 객체를 가리키는 식별자,
// 그 패키지 필드·메서드 선택, 그 패키지 타입을 가진 식)를 화이트리스트와 대조. go list -export 의 컴파일 결과로 타입 검사함.
func TestOfficialOrderPackagesSymbolWhitelist(t *testing.T) {
	started := time.Now()
	fset, files, info, _ := officialTypeCheck(t)
	hits := map[string][]string{}
	note := func(pos token.Pos, sym string) {
		if !officialSymbolWhitelist[sym] {
			hits[sym] = append(hits[sym], fset.Position(pos).String())
		}
	}
	watchedObj := func(obj types.Object) (string, bool) {
		if obj == nil || obj.Pkg() == nil || !officialWatchedPackages[obj.Pkg().Path()] {
			return "", false
		}
		return obj.Pkg().Name() + "." + obj.Name(), true
	}
	for _, file := range files {
		for _, spec := range file.Imports {
			if path, _ := strconv.Unquote(spec.Path.Value); officialWatchedPackages[path] {
				note(spec.Pos(), "import "+path)
			}
		}
	}
	for id, obj := range info.Uses {
		if sym, ok := watchedObj(obj); ok {
			note(id.Pos(), sym)
		}
	}
	for sel, s := range info.Selections {
		if sym, ok := watchedObj(s.Obj()); ok {
			note(sel.Pos(), sym)
		}
	}
	for expr, tv := range info.Types {
		for _, sym := range officialWatchedTypeNames(tv.Type, map[types.Type]bool{}) {
			note(expr.Pos(), sym)
		}
	}
	if len(info.Types) == 0 {
		t.Fatal("타입 정보가 0 — 검사가 아무것도 안 봄")
	}
	syms := make([]string, 0, len(hits))
	for sym := range hits {
		syms = append(syms, sym)
	}
	sort.Strings(syms)
	for _, sym := range syms {
		t.Errorf("도구 소스가 화이트리스트(빈 목록)에 없는 %s 를 참조함: %v", sym, hits[sym])
	}
	t.Logf("타입 검사 %d 식 · 소요 %s", len(info.Types), time.Since(started).Round(time.Millisecond))
}

// officialWatchedTypeNames 는 타입 t 가 감시 패키지의 이름 있는 타입이거나 그것을 합성 타입(포인터·슬라이스·배열·맵·채널·
// 함수 서명·튜플)으로 감싼 것이면 그 이름들을 돌려줌. 이름 있는 타입의 속(underlying)으로는 들어가지 않음 — 그 속의 필드를
// 실제로 꺼내 쓰면 그 식의 타입이 따로 info.Types 에 잡힘.
func officialWatchedTypeNames(t types.Type, seen map[types.Type]bool) []string {
	if t == nil || seen[t] {
		return nil
	}
	seen[t] = true
	switch tt := t.(type) {
	case *types.Named:
		var out []string
		if obj := tt.Obj(); obj.Pkg() != nil && officialWatchedPackages[obj.Pkg().Path()] {
			out = append(out, obj.Pkg().Name()+"."+obj.Name())
		}
		if args := tt.TypeArgs(); args != nil {
			for i := 0; i < args.Len(); i++ {
				out = append(out, officialWatchedTypeNames(args.At(i), seen)...)
			}
		}
		return out
	case *types.Alias:
		// trading.MutationResult 는 domain.MutationResult 의 별칭임 — 별칭 자신의 패키지를 먼저 봐야 trading 참조가 보임.
		var out []string
		if obj := tt.Obj(); obj.Pkg() != nil && officialWatchedPackages[obj.Pkg().Path()] {
			out = append(out, obj.Pkg().Name()+"."+obj.Name())
		}
		return append(out, officialWatchedTypeNames(types.Unalias(tt), seen)...)
	case *types.Pointer:
		return officialWatchedTypeNames(tt.Elem(), seen)
	case *types.Slice:
		return officialWatchedTypeNames(tt.Elem(), seen)
	case *types.Array:
		return officialWatchedTypeNames(tt.Elem(), seen)
	case *types.Chan:
		return officialWatchedTypeNames(tt.Elem(), seen)
	case *types.Map:
		return append(officialWatchedTypeNames(tt.Key(), seen), officialWatchedTypeNames(tt.Elem(), seen)...)
	case *types.Tuple:
		var out []string
		for i := 0; i < tt.Len(); i++ {
			out = append(out, officialWatchedTypeNames(tt.At(i).Type(), seen)...)
		}
		return out
	case *types.Signature:
		return append(officialWatchedTypeNames(tt.Params(), seen), officialWatchedTypeNames(tt.Results(), seen)...)
	}
	return nil
}

// officialClientWhitelist 는 도구의 비-시험 소스가 internal/official 에서 참조하는 이름 전부임(tasks 3.10.1 「화이트리스트를 리터럴 목록 = 같다로」,
// D10 35 — 공식 클라이언트에서 닿는 이름: 함수 · 옵션 · 메서드 · 타입 · 필드). 이름이 늘거나 줄면 이 목록을 고쳐야 하고 그 변경이 리뷰에 보임.
// 계좌 · 포지션 · 주문 이름은 넣지 않음(쓰기 메서드는 겹 1 이 따로 막음).
var officialClientWhitelist = []string{
	"official.APIError",
	"official.APIError.Code",
	"official.AttemptTrace",
	"official.AttemptTrace.Body",
	"official.AttemptTrace.StatusCode",
	"official.Client",
	"official.Client.BaseURL", // 기록 전송의 허용 기준 주소를 클라이언트가 실제로 부를 주소에서 유도(외부 리뷰 5번, run_cmd.go openRecordedOfficial)
	"official.Credentials.APIKey",
	"official.Credentials.SecretKey",
	"official.ErrAuth",
	"official.ErrIPNotAllowed",
	"official.ErrRateLimited",
	"official.ErrServer",
	"official.ErrTransport",
	"official.ListedStock",
	"official.ListedStock.Symbol",
	"official.ListedStocksQuery",
	"official.ListedStocksQuery.CommonShare",
	"official.ListedStocksQuery.Market",
	"official.ListedStocksQuery.SecurityType",
	"official.LoadCredentials",
	"official.MarketCalendarDay.Date",
	"official.MarketCalendarDay.Integrated",
	"official.MarketCalendarDay.RegularMarket",
	"official.MarketCalendarResponse",
	"official.MarketCalendarResponse.NextBusinessDay",
	"official.MarketCalendarResponse.PreviousBusinessDay",
	"official.MarketCalendarResponse.Today",
	"official.MarketCalendarSession.EndTime",
	"official.MarketCalendarSession.StartTime",
	"official.MarketCalendarSessions.RegularMarket",
	"official.New",
	"official.Option",
	"official.RawMinuteCandle.Close",
	"official.RawMinuteCandle.High",
	"official.RawMinuteCandle.Low",
	"official.RawMinuteCandle.Open",
	"official.RawMinuteCandle.Timestamp",
	"official.RawMinuteCandle.Volume",
	"official.StockDetail",
	"official.StockDetail.SharesOutstanding",
	"official.StockDetail.SharesOutstandingMissing",
	"official.StockDetail.Symbol",
	"official.StrictMinuteCandlesError",
	"official.StrictMinuteCandlesError.Reason",
	"official.StrictMinutePage",
	"official.StrictMinutePage.Candles",
	"official.StrictMinutePage.NextBefore",
	"official.StrictMinutePage.Terminal",
	"official.WithAttemptObserver",
	"official.WithHTTPClient",
}

// TestOfficialClientNamesEqualWhitelist 는 도구 소스가 internal/official 에서 쓰는 이름 집합이 officialClientWhitelist 와 같음을 고정함.
// 이름 모양: 패키지 수준은 official.X, 메서드는 official.T.M, 필드는 official.T.F(복합 리터럴 키 포함).
func TestOfficialClientNamesEqualWhitelist(t *testing.T) {
	_, _, info, pkg := officialTypeCheck(t)
	var off *types.Package
	for _, p := range pkg.Imports() {
		if p.Path() == officialModule+"internal/official" {
			off = p
		}
	}
	if off == nil {
		t.Fatal("도구가 internal/official 을 import 하지 않음 — 화이트리스트 대조가 아무것도 안 봄")
	}
	// 필드 → 소유 타입 이름(필드 객체만으로는 소유 타입을 모름).
	owner := map[*types.Var]string{}
	for _, name := range off.Scope().Names() {
		if tn, ok := off.Scope().Lookup(name).(*types.TypeName); ok {
			if st, ok := tn.Type().Underlying().(*types.Struct); ok {
				for i := 0; i < st.NumFields(); i++ {
					owner[st.Field(i)] = name
				}
			}
		}
	}
	got := map[string]bool{}
	for _, obj := range info.Uses {
		if obj == nil || obj.Pkg() != off {
			continue
		}
		switch o := obj.(type) {
		case *types.Func:
			if recv := o.Signature().Recv(); recv != nil {
				rt := recv.Type()
				if p, ok := rt.(*types.Pointer); ok {
					rt = p.Elem()
				}
				if n, ok := rt.(*types.Named); ok {
					got["official."+n.Obj().Name()+"."+o.Name()] = true
					continue
				}
			}
			got["official."+o.Name()] = true
		case *types.Var:
			if o.IsField() {
				got["official."+owner[o]+"."+o.Name()] = true
				continue
			}
			got["official."+o.Name()] = true
		default:
			got["official."+obj.Name()] = true
		}
	}
	names := make([]string, 0, len(got))
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	want := slices.Clone(officialClientWhitelist)
	sort.Strings(want)
	if !slices.Equal(names, want) {
		t.Fatalf("도구가 쓰는 internal/official 이름 ≠ 화이트리스트\n got  %q\n want %q", names, want)
	}
}
