package main

// offline_reach_test.go 는 verify · report 의 offline(시계 · 네트워크 미사용) 시험 범위를 파일 목록에서 도달 그래프로 올림(review §21.4-3, tasks 3.11).
// 파일 목록(verify_test.go offlineFiles)만 보면 그 파일이 부르는 다른 파일의 함수는 안 보임 — 그래서 go/types 로 Verify · report 명령(reportCommand)에서
// 닿는 패키지 수준 선언 전부를 모으고, 그 어느 것도 (1) 네트워크 · 프로세스 · 공식 클라이언트를 import 하는 파일에 선언돼 있지 않고
// (2) 벽시계(time.Now 류)를 쓰지 않음을 단언함.
// 도달은 넉넉하게 셈(과대 근사): 이름을 쓴 선언, 식의 타입으로 닿는 이 패키지 타입과 그 타입의 메서드 전부, 인터페이스 메서드 호출은
// 같은 이름의 이 패키지 메서드 전부, 변수는 초기화 식까지.

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// offlineBannedImport 는 이 import 가 있는 파일의 선언에 verify · report 가 닿으면 안 됨을 뜻함.
func offlineBannedImport(path string) bool {
	return path == "net" || strings.HasPrefix(path, "net/") || path == "os/exec" || path == "crypto/tls" ||
		path == officialModule+"internal/official"
}

// offlineBannedClock 은 벽시계 · 대기 함수임(time 패키지).
var offlineBannedClock = map[string]bool{
	"Now": true, "Since": true, "Until": true, "Sleep": true, "After": true, "AfterFunc": true,
	"Tick": true, "NewTimer": true, "NewTicker": true,
}

type offlineReach struct {
	pkg       *types.Package
	info      *types.Info
	node      map[types.Object]ast.Node // 패키지 수준 선언(함수 · 메서드 · 변수 · 상수 · 타입) → 선언 노드
	file      map[types.Object]string
	methods   map[*types.TypeName][]types.Object // 이 패키지 타입 → 그 메서드
	byName    map[string][]types.Object          // 메서드 이름 → 이 패키지의 그 이름 메서드 전부
	netFiles  map[string]bool
	declCount int
}

func newOfflineReach(t *testing.T) *offlineReach {
	t.Helper()
	return offlineReachOf(officialTypeCheck(t))
}

// offlineReachOf 는 타입 검사 결과로 도달 계산기를 만듦 — r1i_report_gate_test.go 의 양성 대조가 고친 소스를 타입 검사해 같은 계산기로 잼.
func offlineReachOf(fset *token.FileSet, files []*ast.File, info *types.Info, pkg *types.Package) *offlineReach {
	r := &offlineReach{pkg: pkg, info: info, node: map[types.Object]ast.Node{}, file: map[types.Object]string{},
		methods: map[*types.TypeName][]types.Object{}, byName: map[string][]types.Object{}, netFiles: map[string]bool{}}
	for _, f := range files {
		name := filepath.Base(fset.Position(f.Pos()).Filename)
		for _, im := range f.Imports {
			if p, _ := strconv.Unquote(im.Path.Value); offlineBannedImport(p) {
				r.netFiles[name] = true
			}
		}
		add := func(id *ast.Ident, n ast.Node) {
			if obj := info.Defs[id]; obj != nil {
				r.node[obj], r.file[obj] = n, name
				r.declCount++
			}
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				add(d.Name, d)
				fn, _ := info.Defs[d.Name].(*types.Func)
				if fn == nil || fn.Signature().Recv() == nil {
					continue
				}
				r.byName[fn.Name()] = append(r.byName[fn.Name()], fn)
				rt := fn.Signature().Recv().Type()
				if p, ok := rt.(*types.Pointer); ok {
					rt = p.Elem()
				}
				if n, ok := rt.(*types.Named); ok {
					tn := n.Origin().Obj()
					r.methods[tn] = append(r.methods[tn], fn)
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.ValueSpec:
						for _, id := range s.Names {
							add(id, s)
						}
					case *ast.TypeSpec:
						add(s.Name, s)
					}
				}
			}
		}
	}
	return r
}

// localTypes 는 타입 t 안에 든 이 패키지의 이름 있는 타입(포인터 · 슬라이스 · 맵 · 함수 서명 등을 풀어서)을 돌려줌.
func (r *offlineReach) localTypes(t types.Type, seen map[types.Type]bool, out *[]types.Object) {
	if t == nil || seen[t] {
		return
	}
	seen[t] = true
	switch tt := t.(type) {
	case *types.Named:
		if obj := tt.Origin().Obj(); obj.Pkg() == r.pkg {
			*out = append(*out, obj)
		}
		if args := tt.TypeArgs(); args != nil {
			for i := 0; i < args.Len(); i++ {
				r.localTypes(args.At(i), seen, out)
			}
		}
	case *types.Alias:
		r.localTypes(types.Unalias(tt), seen, out)
	case *types.Pointer:
		r.localTypes(tt.Elem(), seen, out)
	case *types.Slice:
		r.localTypes(tt.Elem(), seen, out)
	case *types.Array:
		r.localTypes(tt.Elem(), seen, out)
	case *types.Chan:
		r.localTypes(tt.Elem(), seen, out)
	case *types.Map:
		r.localTypes(tt.Key(), seen, out)
		r.localTypes(tt.Elem(), seen, out)
	case *types.Tuple:
		for i := 0; i < tt.Len(); i++ {
			r.localTypes(tt.At(i).Type(), seen, out)
		}
	case *types.Signature:
		r.localTypes(tt.Params(), seen, out)
		r.localTypes(tt.Results(), seen, out)
	case *types.Struct:
		for i := 0; i < tt.NumFields(); i++ {
			r.localTypes(tt.Field(i).Type(), seen, out)
		}
	}
}

// walk 는 roots 에서 닿는 선언과, 닿은 선언 안의 시계 사용(선언 → 위치 목록)을 돌려줌.
func (r *offlineReach) walk(t *testing.T, roots ...string) (map[types.Object]bool, map[types.Object][]string) {
	t.Helper()
	reached := map[types.Object]bool{}
	clock := map[types.Object][]string{}
	var queue []types.Object
	push := func(obj types.Object) {
		if fn, ok := obj.(*types.Func); ok {
			obj = fn.Origin()
		}
		if v, ok := obj.(*types.Var); ok {
			obj = v.Origin()
		}
		if _, ok := r.node[obj]; ok && !reached[obj] {
			reached[obj] = true
			queue = append(queue, obj)
		}
	}
	for _, name := range roots {
		obj := r.pkg.Scope().Lookup(name)
		if obj == nil || r.node[obj] == nil {
			t.Fatalf("뿌리 %s 를 못 찾음", name)
		}
		push(obj)
	}
	for len(queue) > 0 {
		obj := queue[0]
		queue = queue[1:]
		if tn, ok := obj.(*types.TypeName); ok {
			for _, m := range r.methods[tn] {
				push(m)
			}
			var ts []types.Object
			r.localTypes(tn.Type().Underlying(), map[types.Type]bool{}, &ts)
			for _, x := range ts {
				push(x)
			}
		}
		ast.Inspect(r.node[obj], func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				use := r.info.Uses[id]
				if use == nil {
					return true
				}
				if use.Pkg() != nil && use.Pkg().Path() == "time" && offlineBannedClock[use.Name()] {
					// 패키지 함수만 셈 — Time.After 같은 메서드는 두 시각을 비교할 뿐 벽시계를 읽지 않음.
					if fn, isFn := use.(*types.Func); isFn && fn.Signature().Recv() == nil {
						clock[obj] = append(clock[obj], "time."+use.Name())
					}
				}
				if fn, ok := use.(*types.Func); ok && fn.Signature().Recv() != nil {
					if _, iface := fn.Signature().Recv().Type().Underlying().(*types.Interface); iface {
						for _, m := range r.byName[fn.Name()] {
							push(m)
						}
					}
				}
				if use.Pkg() == r.pkg {
					push(use)
				}
			}
			if e, ok := n.(ast.Expr); ok {
				var ts []types.Object
				r.localTypes(r.info.TypeOf(e), map[types.Type]bool{}, &ts)
				for _, x := range ts {
					push(x)
				}
			}
			return true
		})
	}
	return reached, clock
}

// violations 는 닿은 선언 중 네트워크 파일 소속 · 시계 사용을 문장으로 돌려줌.
func (r *offlineReach) violations(reached map[types.Object]bool, clock map[types.Object][]string) []string {
	var out []string
	for obj := range reached {
		if r.netFiles[r.file[obj]] {
			out = append(out, "net-file "+r.file[obj]+" "+obj.Name())
		}
		for _, c := range clock[obj] {
			out = append(out, "clock "+r.file[obj]+" "+obj.Name()+" "+c)
		}
	}
	sort.Strings(out)
	return out
}

// TestVerifyReportReachNoNetworkFileOrClock 는 Verify · report 명령(reportCommand — 읽기 · 검증 · 그리기, r1i6 부터 Report 는 시험 진입점)에서 닿는 선언 전부가 네트워크 · 프로세스 · 공식 클라이언트를 import 하는
// 파일 밖에 있고 벽시계를 쓰지 않음을 고정함(design D8 「report 는 상태 디렉터리만 읽고 외부 호출을 하지 않는다」).
// 양성 대조: 같은 계측기로 runCommand 에서 출발하면 네트워크 파일 · 시계 위반이 둘 다 보여야 함(계측기가 눈먼 경우를 가름).
func TestVerifyReportReachNoNetworkFileOrClock(t *testing.T) {
	r := newOfflineReach(t)
	if len(r.netFiles) < 4 {
		t.Fatalf("네트워크 파일 %v — 계측기가 import 를 못 읽음", r.netFiles)
	}
	reached, clock := r.walk(t, "Verify", "reportCommand")
	if v := r.violations(reached, clock); len(v) > 0 {
		t.Errorf("verify · report 에서 닿는 선언이 offline 규칙을 어김:\n%s", strings.Join(v, "\n"))
	}
	// 크기 대조: 도달 집합이 실제 계산 경로(단계 재계산 · 리포트 집계)를 담는지.
	for _, want := range []string{"computeStage", "readStage", "StageInput", "UniverseRecord", "Ledger"} {
		if !reached[r.pkg.Scope().Lookup(want)] {
			t.Errorf("도달 집합에 %s 가 없음 — 도달 계산이 짧게 끊김", want)
		}
	}
	t.Logf("선언 %d 중 verify · report 도달 %d · 네트워크 파일 %d", r.declCount, len(reached), len(r.netFiles))

	runReached, runClock := r.walk(t, "runCommand")
	var net, clk bool
	for _, v := range r.violations(runReached, runClock) {
		net = net || strings.HasPrefix(v, "net-file ")
		clk = clk || strings.HasPrefix(v, "clock ")
	}
	if !net || !clk {
		t.Errorf("양성 대조 실패: runCommand 도달에서 네트워크 파일 %v · 시계 %v — 계측기가 위반을 못 봄", net, clk)
	}
}
