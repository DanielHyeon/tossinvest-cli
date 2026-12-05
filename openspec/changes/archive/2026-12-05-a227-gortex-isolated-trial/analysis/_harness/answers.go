// a227 정답 하네스 — go/types 로 Go 호출 · 참조 · 인터페이스 구현 엣지를 뽑음(design D3 · V1 · V5).
// 표준 라이브러리만 씀(golang.org/x/tools 금지, 규칙 17). `_harness` 디렉터리라 ./... 와 게이트에서 돌지 않음.
package main

import (
	"bytes"
	"encoding/json"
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
	"sort"
	"strings"
)

// listPkg 는 `go list -json` 한 항목 중 쓰는 필드만 담음.
type listPkg struct {
	ImportPath     string
	Name           string
	Dir            string
	Export         string
	ForTest        string
	GoFiles        []string
	IgnoredGoFiles []string
	ImportMap      map[string]string
	Standard       bool
	Module         *struct {
		Path string
		Main bool
	}
	Error *struct{ Err string }
}

// Edge 는 정답 엣지 한 줄. Kind: static(정적 호출) · dynamic(인터페이스 메서드 호출) · ref(호출 아닌 함수 참조) · funcvalue(함수 값 호출).
type Edge struct {
	Kind   string `json:"kind"`
	Caller string `json:"caller"`
	Callee string `json:"callee"`
	Iface  string `json:"iface,omitempty"` // dynamic: 인터페이스 타입 키
	File   string `json:"file"`
	Line   int    `json:"line"`
	Test   bool   `json:"test"`
	InLit  bool   `json:"in_lit,omitempty"` // 함수 리터럴 안의 호출(바깥 FuncDecl 로 귀속)
	Pkg    string `json:"pkg"`
}

// Func 는 함수 정의(FuncDecl) 또는 패키지 초기화식 범위. 도구 출력의 (파일, 줄)을 키로 바꾸는 데 씀.
type Func struct {
	Key   string `json:"key"`
	File  string `json:"file"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Test  bool   `json:"test"`
	Init  bool   `json:"init,omitempty"`
	Pkg   string `json:"pkg"`
}

// Impl 은 인터페이스 → 구현 타입 엣지.
type Impl struct {
	Iface string `json:"iface"`
	Type  string `json:"type"`
	Ptr   bool   `json:"ptr"` // *T 만 구현
	File  string `json:"file"`
	Line  int    `json:"line"`
	Test  bool   `json:"test"`
}

// Result 는 한 구성(태그)의 전체 산출.
type Result struct {
	Tags        string              `json:"tags"`
	Edges       []Edge              `json:"-"`
	Funcs       []Func              `json:"-"`
	Impls       []Impl              `json:"-"`
	Checked     []string            `json:"checked"`      // 소스로 type-check 한 패키지 ID
	Failed      map[string][]string `json:"failed"`       // 실패 패키지 ID → 오류(앞 5개)
	FailedFiles []string            `json:"failed_files"` // 실패 패키지의 파일(저장소 상대)
	OutOfConfig []string            `json:"out_of_config"`
	ListErrors  map[string]string   `json:"list_errors"`
	// gstack v3 P3-2: universeImpls 가 export data 를 못 불러와 버린 패키지("경로: 오류"). 구현 정답(impls)에만 영향 — 엣지 · 함수 범위는 무관.
	UniverseDropped []string `json:"universe_dropped"`
}

// GoList 는 `go list -deps -test -export -json` 을 dir 에서 돌려 항목을 돌려줌. env 는 부모 환경(래퍼 밖, design D1 단계 3).
func GoList(dir, tags string) ([]*listPkg, error) {
	args := []string{"list", "-deps", "-test", "-export", "-trimpath", "-e", "-json"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	args = append(args, "./...")
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		// -e 라도 빌드 실패 패키지가 있으면 rc≠0 일 수 있음: JSON 이 나왔으면 계속하고 오류는 ListStderr 로 남김(실패 패키지는 Failed 로 셈)
		if out.Len() == 0 {
			return nil, fmt.Errorf("go list: %v: %s", err, errb.String())
		}
		ListStderr = errb.String()
	}
	dec := json.NewDecoder(&out)
	var pkgs []*listPkg
	for {
		var p listPkg
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, &p)
	}
	return pkgs, nil
}

// ListStderr 는 go list 가 rc≠0 이었을 때의 stderr(요약에 기록).
var ListStderr string

// basePath 는 "p [p.test]" → "p".
func basePath(id string) string {
	if i := strings.Index(id, " ["); i >= 0 {
		return id[:i]
	}
	return id
}

// FuncKey 는 함수 키를 만듦: "<pkg>.<Name>" 또는 "<pkg>.<Recv>.<Name>"(포인터 표시 없음). 제네릭은 Origin 으로 정규화.
func FuncKey(f *types.Func) string {
	f = f.Origin()
	pkg := ""
	if f.Pkg() != nil {
		pkg = f.Pkg().Path()
	}
	if sig, ok := f.Type().(*types.Signature); ok && sig.Recv() != nil {
		return pkg + "." + recvName(sig.Recv().Type()) + "." + f.Name()
	}
	return pkg + "." + f.Name()
}

func recvName(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	switch n := t.(type) {
	case *types.Named:
		return n.Origin().Obj().Name()
	case *types.Alias:
		return n.Obj().Name()
	}
	return "?" // 이름 없는 인터페이스 리터럴의 메서드 등
}

func isIfaceMethod(f *types.Func) (string, bool) {
	sig, ok := f.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return "", false
	}
	rt := sig.Recv().Type()
	if _, ok := rt.Underlying().(*types.Interface); !ok {
		return "", false
	}
	pkg := ""
	if f.Pkg() != nil {
		pkg = f.Pkg().Path()
	}
	return pkg + "." + recvName(rt), true
}

// Build 는 dir(모듈 루트)의 한 구성 정답을 만듦.
func Build(dir, tags string) (*Result, error) {
	pkgs, err := GoList(dir, tags)
	if err != nil {
		return nil, err
	}
	absDir, _ := filepath.Abs(dir)
	byID := map[string]*listPkg{}
	for _, p := range pkgs {
		byID[p.ImportPath] = p
	}
	res := &Result{Tags: tags, Failed: map[string][]string{}, ListErrors: map[string]string{}}
	rel := func(f string) string {
		r, err := filepath.Rel(absDir, f)
		if err != nil {
			return f
		}
		return filepath.ToSlash(r)
	}
	// 소스로 볼 패키지: 주 모듈 · 비표준 · .test 주 패키지 제외. "p [p.test]" 가 있으면 그것이 p 를 대신함(파일 상위집합).
	hasVariant := map[string]bool{}
	for _, p := range pkgs {
		if p.ForTest != "" && basePath(p.ImportPath) == p.ForTest {
			hasVariant[p.ForTest] = true
		}
	}
	oocSeen := map[string]bool{}
	var targets []*listPkg
	for _, p := range pkgs {
		if p.Standard || p.Module == nil || !p.Module.Main || strings.HasSuffix(p.ImportPath, ".test") {
			continue
		}
		if p.Error != nil {
			res.ListErrors[p.ImportPath] = p.Error.Err
		}
		if p.ForTest == "" {
			for _, f := range p.IgnoredGoFiles {
				r := rel(filepath.Join(p.Dir, f))
				if !oocSeen[r] {
					oocSeen[r] = true
					res.OutOfConfig = append(res.OutOfConfig, r)
				}
			}
			if hasVariant[p.ImportPath] {
				continue
			}
		}
		if len(p.GoFiles) == 0 {
			continue
		}
		targets = append(targets, p)
	}
	sort.Strings(res.OutOfConfig)
	for _, p := range targets {
		checkPkg(p, byID, rel, res)
	}
	universeImpls(pkgs, rel, res)
	sort.Strings(res.Checked)
	sort.Strings(res.FailedFiles)
	return res, nil
}

// lookupFor 는 패키지 p 의 importer 가 쓸 export 파일 찾기. 시험 변형은 같은 시험 빌드의 재컴파일본("d [P.test]")을 먼저 씀.
func lookupFor(p *listPkg, byID map[string]*listPkg) func(string) (io.ReadCloser, error) {
	return func(path string) (io.ReadCloser, error) {
		id := path
		if m, ok := p.ImportMap[path]; ok {
			id = m
		} else if p.ForTest != "" {
			if _, ok := byID[path+" ["+p.ForTest+".test]"]; ok {
				id = path + " [" + p.ForTest + ".test]"
			}
		}
		d, ok := byID[id]
		if !ok || d.Export == "" {
			return nil, fmt.Errorf("no export data for %s (%s)", path, id)
		}
		return os.Open(d.Export)
	}
}

func checkPkg(p *listPkg, byID map[string]*listPkg, rel func(string) string, res *Result) {
	fset := token.NewFileSet()
	var files []*ast.File
	for _, f := range p.GoFiles {
		af, err := parser.ParseFile(fset, filepath.Join(p.Dir, f), nil, parser.SkipObjectResolution)
		if err != nil {
			res.Failed[p.ImportPath] = append(res.Failed[p.ImportPath], err.Error())
			continue
		}
		files = append(files, af)
	}
	var errs []string
	conf := types.Config{
		Importer: importer.ForCompiler(fset, "gc", lookupFor(p, byID)),
		Error: func(err error) {
			if len(errs) < 5 {
				errs = append(errs, err.Error())
			}
			if len(errs) == 5 {
				errs = append(errs, "...")
			}
		},
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	path := basePath(p.ImportPath)
	pkg, _ := conf.Check(path, fset, files, info)
	if len(errs) > 0 || res.Failed[p.ImportPath] != nil {
		res.Failed[p.ImportPath] = append(res.Failed[p.ImportPath], errs...)
		for _, f := range p.GoFiles {
			res.FailedFiles = append(res.FailedFiles, rel(filepath.Join(p.Dir, f)))
		}
		return // 실패 패키지의 엣지는 정답에서 뺌(V5: 도구 출력에서도 뺌 — metrics 가 failed_files 로 거름)
	}
	res.Checked = append(res.Checked, p.ImportPath)
	initKey := path + ".init"
	for _, af := range files {
		fname := rel(fset.Position(af.Pos()).Filename)
		isTest := strings.HasSuffix(fname, "_test.go")
		for _, d := range af.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				key := initKey
				if !(d.Recv == nil && d.Name.Name == "init") {
					obj, ok := info.Defs[d.Name].(*types.Func)
					if !ok {
						continue
					}
					key = FuncKey(obj)
				}
				res.Funcs = append(res.Funcs, Func{Key: key, File: fname, Start: fset.Position(d.Pos()).Line, End: fset.Position(d.End()).Line, Test: isTest, Init: key == initKey, Pkg: p.ImportPath})
				if d.Body != nil {
					walk(d.Body, key, fname, isTest, p.ImportPath, fset, info, res)
				}
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				res.Funcs = append(res.Funcs, Func{Key: initKey, File: fname, Start: fset.Position(d.Pos()).Line, End: fset.Position(d.End()).Line, Test: isTest, Init: true, Pkg: p.ImportPath})
				walk(d, initKey, fname, isTest, p.ImportPath, fset, info, res)
			}
		}
	}
	// 이 패키지(시험 파일 포함)에 선언된 타입 × 이 우주에서 보이는 저장소 인터페이스.
	localImpls(pkg, fset, rel, res)
}

// calleeIdent 는 호출식의 Fun 에서 피호출 식별자를 꺼냄(괄호 · 제네릭 인스턴스화 벗김).
func calleeIdent(fun ast.Expr) *ast.Ident {
	for {
		switch e := fun.(type) {
		case *ast.ParenExpr:
			fun = e.X
		case *ast.IndexExpr:
			fun = e.X
		case *ast.IndexListExpr:
			fun = e.X
		case *ast.Ident:
			return e
		case *ast.SelectorExpr:
			return e.Sel
		default:
			return nil
		}
	}
}

func walk(root ast.Node, caller, fname string, isTest bool, pkgID string, fset *token.FileSet, info *types.Info, res *Result) {
	callIdents := map[*ast.Ident]bool{}
	litDepth := 0
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			if len(stack) > 0 {
				if _, ok := stack[len(stack)-1].(*ast.FuncLit); ok {
					litDepth--
				}
				stack = stack[:len(stack)-1]
			}
			return true
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *ast.FuncLit:
			litDepth++
		case *ast.CallExpr:
			id := calleeIdent(n.Fun)
			if id == nil {
				break
			}
			callIdents[id] = true
			line := fset.Position(n.Lparen).Line
			switch obj := info.Uses[id].(type) {
			case *types.Func:
				if iface, ok := isIfaceMethod(obj); ok {
					res.Edges = append(res.Edges, Edge{Kind: "dynamic", Caller: caller, Callee: FuncKey(obj), Iface: iface, File: fname, Line: line, Test: isTest, InLit: litDepth > 0, Pkg: pkgID})
				} else {
					res.Edges = append(res.Edges, Edge{Kind: "static", Caller: caller, Callee: FuncKey(obj), File: fname, Line: line, Test: isTest, InLit: litDepth > 0, Pkg: pkgID})
				}
			case *types.Var:
				res.Edges = append(res.Edges, Edge{Kind: "funcvalue", Caller: caller, Callee: obj.Name(), File: fname, Line: line, Test: isTest, InLit: litDepth > 0, Pkg: pkgID})
			}
		}
		return true
	})
	// 호출 위치가 아닌 함수 · 메서드 참조(메서드 값 · 함수 값).
	ast.Inspect(root, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || callIdents[id] {
			return true
		}
		if obj, ok := info.Uses[id].(*types.Func); ok {
			res.Edges = append(res.Edges, Edge{Kind: "ref", Caller: caller, Callee: FuncKey(obj), File: fname, Line: fset.Position(id.Pos()).Line, Test: isTest, Pkg: pkgID})
		}
		return true
	})
}

// repoIfaces 는 pkg 와 그 import 폐포에서 주 모듈 경로를 가진 이름 있는 인터페이스(메서드 ≥ 1, 타입 매개변수 없음)를 모음.
func repoIfaces(pkg *types.Package, modPrefix string) []*types.TypeName {
	seen := map[*types.Package]bool{}
	var out []*types.TypeName
	var visit func(p *types.Package)
	visit = func(p *types.Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		if strings.HasPrefix(p.Path(), modPrefix) {
			for _, name := range p.Scope().Names() {
				tn, ok := p.Scope().Lookup(name).(*types.TypeName)
				if !ok || tn.IsAlias() {
					continue
				}
				n, ok := tn.Type().(*types.Named)
				if !ok || n.TypeParams().Len() > 0 {
					continue
				}
				if it, ok := n.Underlying().(*types.Interface); ok && it.NumMethods() > 0 && it.IsMethodSet() {
					out = append(out, tn)
				}
			}
		}
		for _, q := range p.Imports() {
			visit(q)
		}
	}
	visit(pkg)
	return out
}

func typeKey(tn *types.TypeName) string { return tn.Pkg().Path() + "." + tn.Name() }

// modulePrefix 는 비교에 쓸 주 모듈 경로(go.mod 첫 줄에서 읽은 값으로 main 이 채움).
var modulePrefix = ""

func localImpls(pkg *types.Package, fset *token.FileSet, rel func(string) string, res *Result) {
	if pkg == nil {
		return
	}
	ifaces := repoIfaces(pkg, modulePrefix)
	for _, name := range pkg.Scope().Names() {
		tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		n, ok := tn.Type().(*types.Named)
		if !ok || n.TypeParams().Len() > 0 {
			continue
		}
		if _, isIface := n.Underlying().(*types.Interface); isIface {
			continue
		}
		pos := fset.Position(tn.Pos())
		f := rel(pos.Filename)
		for _, it := range ifaces {
			iface := it.Type().Underlying().(*types.Interface)
			v := types.Implements(n, iface)
			ptr := !v && types.Implements(types.NewPointer(n), iface)
			if v || ptr {
				res.Impls = append(res.Impls, Impl{Iface: typeKey(it), Type: typeKey(tn), Ptr: ptr, File: f, Line: pos.Line, Test: strings.HasSuffix(f, "_test.go")})
			}
		}
	}
}

// universeImpls 는 주 모듈 비시험 패키지 전부를 importer 하나(export data)로 불러 한 우주에서 구현을 셈.
// 소스 우주에서는 서로 import 하지 않는 패키지 사이의 구현을 놓치므로 이것으로 보충함(시험 파일 타입은 localImpls 만).
func universeImpls(pkgs []*listPkg, rel func(string) string, res *Result) {
	byPath := map[string]*listPkg{}
	for _, p := range pkgs {
		if p.ForTest == "" && !p.Standard && !strings.HasSuffix(p.ImportPath, ".test") {
			byPath[p.ImportPath] = p
		}
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		d, ok := byPath[path]
		if !ok || d.Export == "" {
			return nil, fmt.Errorf("no export %s", path)
		}
		return os.Open(d.Export)
	})
	var loaded []*types.Package
	for _, p := range pkgs {
		if p.ForTest != "" || p.Standard || p.Module == nil || !p.Module.Main || strings.HasSuffix(p.ImportPath, ".test") || p.Name == "main" {
			continue
		}
		tp, err := imp.Import(p.ImportPath)
		if err != nil {
			res.UniverseDropped = append(res.UniverseDropped, p.ImportPath+": "+err.Error())
			continue
		}
		loaded = append(loaded, tp)
	}
	var ifaces []*types.TypeName
	for _, tp := range loaded {
		ifaces = append(ifaces, repoIfaces(tp, modulePrefix)...)
	}
	seenIface := map[*types.TypeName]bool{}
	var uniq []*types.TypeName
	for _, it := range ifaces {
		if !seenIface[it] {
			seenIface[it] = true
			uniq = append(uniq, it)
		}
	}
	for _, tp := range loaded {
		for _, name := range tp.Scope().Names() {
			tn, ok := tp.Scope().Lookup(name).(*types.TypeName)
			if !ok || tn.IsAlias() {
				continue
			}
			n, ok := tn.Type().(*types.Named)
			if !ok || n.TypeParams().Len() > 0 {
				continue
			}
			if _, isIface := n.Underlying().(*types.Interface); isIface {
				continue
			}
			pos := fset.Position(tn.Pos())
			for _, it := range uniq {
				iface := it.Type().Underlying().(*types.Interface)
				v := types.Implements(n, iface)
				ptr := !v && types.Implements(types.NewPointer(n), iface)
				if v || ptr {
					// -trimpath export data 의 파일명은 "<모듈경로>/<상대경로>" 라 모듈 접두를 떼어 저장소 상대로 맞춤
					res.Impls = append(res.Impls, Impl{Iface: typeKey(it), Type: typeKey(tn), Ptr: ptr, File: strings.TrimPrefix(pos.Filename, modulePrefix+"/"), Line: pos.Line})
				}
			}
		}
	}
}
