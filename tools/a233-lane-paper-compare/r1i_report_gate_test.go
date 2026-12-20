package main

// r1i_report_gate_test.go 는 r1i 셋째 지시(사람 회신 2026-12-17 — 검증을 report 「명령」 에 걸고, 그리는 함수는 시험이 계속 직접 부름)의 시험임.
// 사람 조건 넷을 하나씩 못 박음:
//   1. 검증은 명령이 이미 읽은 바이트로만(다시 읽지 않음) — TestR1iReportDrawReadsNoDisk(그리기 · 판정 폐포에 디스크 읽기 0, 타입 검사 도달) ·
//      TestR1iReportVerifyCannotBeDisabled(명령 본문: 읽은 값 하나를 판정 · 그리기에 같이 넘기고 다시 대입하지 않음) ·
//      TestR1iReportNoRereadAfterVerify(검증 직후 디스크를 바꿔도 출력은 바꾸기 전 바이트).
//   2. 그리는 함수(drawReport)를 부르는 생산 코드는 report 명령 한 자리뿐 — TestR1iReportDrawSingleProductionCall.
//   3. 검증을 끄는 길 0(플래그 · 환경변수 · 빌드 태그 · 판정 서명) — TestR1iReportVerifyCannotBeDisabled.
//   4. 시험이 부르는 그리기 함수 = 명령이 부르는 그리기 함수 — TestR1iReportHelperSameDrawFunction.
// 구조 판정 함수는 모두 지어낸 소스(양성 대조)에도 같은 함수로 돌려 「뚫린 모양을 실제로 잡는지」 를 같이 봄.
// 행동: 변조 상태(accounts · signals 값 · JSON 아님 · 파일 없음 · 기준일 뒤 단계만)는 rc 1 · stdout 0 바이트 · 사유 글자 · 상태 폴더 그대로,
// 고치지 않은 상태 · 판만 다른 같은 바이트 상태는 명령 출력 = 시험 진입점(Report) 출력.

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// --- 구조 판정의 공용 도구 -------------------------------------------------------------------------------

// r1iSources 는 도구 폴더 .go 파일 전부(시험 포함)의 이름 → 바이트임.
func r1iSources(t *testing.T) map[string][]byte {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(officialToolDir(t), "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(p)] = b
	}
	if len(out) < 50 {
		t.Fatalf("소스 %d개 — 도구 폴더를 못 읽음", len(out))
	}
	return out
}

// r1iParse 는 이름 → 바이트를 파싱함(실패하면 시험 실패 — 못 읽은 파일을 「위반 0」 으로 세지 않게).
func r1iParse(t *testing.T, srcs map[string][]byte) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for name, b := range srcs {
		f, err := parser.ParseFile(fset, name, b, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s 파싱 실패: %v", name, err)
		}
		files[name] = f
	}
	return fset, files
}

// r1iWith 는 srcs 를 복사해 바꿀 파일(이름 → 내용)을 덮음 — 양성 대조용.
func r1iWith(srcs map[string][]byte, over map[string]string) map[string][]byte {
	out := map[string][]byte{}
	for k, v := range srcs {
		out[k] = v
	}
	for k, v := range over {
		out[k] = []byte(v)
	}
	return out
}

// r1iReplace 는 s 안의 old 를 new 로 한 번 바꿈(old 가 정확히 한 번이 아니면 시험 실패 — 대조가 공허하지 않게).
func r1iReplace(t *testing.T, s []byte, old, new string) string {
	t.Helper()
	if n := strings.Count(string(s), old); n != 1 {
		t.Fatalf("대조 앵커 %q 가 %d번 — 1번이어야 함", old, n)
	}
	return strings.Replace(string(s), old, new, 1)
}

func r1iIsTest(name string) bool { return strings.HasSuffix(name, "_test.go") }

// r1iFunc 는 시험 파일(test=true) 또는 그 밖에서 받는 쪽 없는 최상위 함수 선언 name 을 찾아 (파일 이름, 선언)을 돌려줌(없으면 "", nil).
func r1iFunc(files map[string]*ast.File, test bool, name string) (string, *ast.FuncDecl) {
	for fn, f := range files {
		if r1iIsTest(fn) != test {
			continue
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == name {
				return fn, fd
			}
		}
	}
	return "", nil
}

// r1iCallee 는 호출 식의 함수 이름(식별자 호출만 — 그 밖은 "")임.
func r1iCallee(c *ast.CallExpr) string {
	if id, ok := c.Fun.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// r1iCalls 는 노드 안의 식별자 호출 이름 → 횟수임.
func r1iCalls(n ast.Node) map[string]int {
	out := map[string]int{}
	ast.Inspect(n, func(x ast.Node) bool {
		if c, ok := x.(*ast.CallExpr); ok {
			if name := r1iCallee(c); name != "" {
				out[name]++
			}
		}
		return true
	})
	return out
}

func r1iExpr(fset *token.FileSet, n any) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, fset, n); err != nil {
		return "(표기 불가)"
	}
	return b.String()
}

// --- 조건 2: 그리는 함수의 생산 호출 자리 ------------------------------------------------------------------

// r1iDrawRefs 는 시험 파일 밖에서 drawReport 식별자가 쓰인 자리(호출 · 함수 값 모두, 선언 이름은 뺌)를 「파일:감싼 함수」 로 돌려줌.
// 패키지 수준 변수 초기화 식에 쓰이면 「파일:(패키지 변수)」.
func r1iDrawRefs(files map[string]*ast.File) []string {
	var out []string
	for name, f := range files {
		if r1iIsTest(name) {
			continue
		}
		for _, d := range f.Decls {
			where := name + ":(패키지 변수)"
			var skip *ast.Ident
			if fd, ok := d.(*ast.FuncDecl); ok {
				where, skip = name+":"+fd.Name.Name, fd.Name
				if fd.Recv != nil && len(fd.Recv.List) == 1 {
					where = name + ":" + r1iRecvName(fd.Recv.List[0].Type) + "." + fd.Name.Name
				}
			}
			ast.Inspect(d, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id != skip && id.Name == "drawReport" {
					out = append(out, where)
				}
				return true
			})
		}
	}
	sort.Strings(out)
	return out
}

func r1iRecvName(e ast.Expr) string {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}

// TestR1iReportDrawSingleProductionCall 은 사람 조건 2 — 시험 파일 밖에서 그리는 함수(drawReport)를 쓰는 자리가 정확히 1개이고
// 그것이 report 명령(report_cmd.go reportCommand)임을 고정함. 함수 값으로 넘기는 것도 셈(옆문이 호출이 아니어도 잡게).
// 양성 대조: 둘째 생산 호출 · 함수 값 대입 · 패키지 변수 초기화 각각을 지어 넣으면 같은 판정이 2개로 셈.
func TestR1iReportDrawSingleProductionCall(t *testing.T) {
	srcs := r1iSources(t)
	_, files := r1iParse(t, srcs)
	if got, want := r1iDrawRefs(files), []string{"report_cmd.go:reportCommand"}; !slices.Equal(got, want) {
		t.Errorf("시험 파일 밖 drawReport 사용 = %v, want %v", got, want)
	}
	for _, c := range []struct{ name, src, want string }{
		{"second call", "package main\n\nfunc r1iSide() { _, _ = drawReport(heldState{}, \"\") }\n", "zz_side.go:r1iSide"},
		{"func value", "package main\n\nfunc r1iSide() { f := drawReport; _ = f }\n", "zz_side.go:r1iSide"},
		{"package var", "package main\n\nvar r1iSide = drawReport\n", "zz_side.go:(패키지 변수)"},
		{"method", "package main\n\ntype r1iT struct{}\n\nfunc (r1iT) side() { _, _ = drawReport(heldState{}, \"\") }\n", "zz_side.go:r1iT.side"},
	} {
		_, f := r1iParse(t, r1iWith(srcs, map[string]string{"zz_side.go": c.src}))
		got := r1iDrawRefs(f)
		if len(got) != 2 || !slices.Contains(got, c.want) {
			t.Errorf("양성 대조 %s: %v — 둘째 자리 %s 를 못 잡음", c.name, got, c.want)
		}
	}
	// 시험 파일 안의 자리는 세지 않음(65곳 시험이 직접 부르는 길) — 대조: 시험 파일에 넣으면 그대로 1개.
	_, f := r1iParse(t, r1iWith(srcs, map[string]string{"zz_side_test.go": "package main\n\nfunc r1iSide() { _, _ = drawReport(heldState{}, \"\") }\n"}))
	if got := r1iDrawRefs(f); len(got) != 1 {
		t.Errorf("시험 파일 자리를 셈: %v", got)
	}
}

// --- 조건 3: 검증을 끄는 길 0 ------------------------------------------------------------------------------

// r1iEnvReads 는 시험 파일 밖의 환경변수 읽기(os · syscall 의 Getenv · LookupEnv · Environ · ExpandEnv, os.UserHomeDir 류)를
// 「파일:감싼 함수 패키지.이름」 으로 돌려줌. os 를 점 import 하면 그 자체를 위반으로 냄(이름만으로 못 가르므로).
func r1iEnvReads(files map[string]*ast.File) []string {
	env := map[string]bool{"Getenv": true, "LookupEnv": true, "Environ": true, "ExpandEnv": true,
		"UserHomeDir": true, "UserConfigDir": true, "UserCacheDir": true}
	var out []string
	for name, f := range files {
		if r1iIsTest(name) {
			continue
		}
		local := map[string]string{}
		for _, im := range f.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			if p != "os" && p != "syscall" {
				continue
			}
			n := p
			if im.Name != nil {
				n = im.Name.Name
			}
			if n == "." {
				out = append(out, name+": 점 import "+p)
			}
			local[n] = p
		}
		for _, d := range f.Decls {
			where := name + ":(패키지 변수)"
			if fd, ok := d.(*ast.FuncDecl); ok {
				where = name + ":" + fd.Name.Name
			}
			ast.Inspect(d, func(n ast.Node) bool {
				if s, ok := n.(*ast.SelectorExpr); ok {
					if x, ok := s.X.(*ast.Ident); ok && local[x.Name] != "" && env[s.Sel.Name] {
						out = append(out, where+" "+local[x.Name]+"."+s.Sel.Name)
					}
				}
				return true
			})
		}
	}
	sort.Strings(out)
	return out
}

// r1iBuildConstrained 는 시험 파일 밖에서 빌드 조건이 붙은 파일을 돌려줌: //go:build · // +build 줄이 있거나,
// 파일 이름의 GOOS · GOARCH 꼬리 때문에 linux/amd64 · windows/arm64 중 한쪽에서 빠지는 파일(어느 쪽이든 「어떤 빌드에서는 다른 파일이 들어간다」).
func r1iBuildConstrained(t *testing.T, srcs map[string][]byte) []string {
	t.Helper()
	var out []string
	for name, b := range srcs {
		if r1iIsTest(name) {
			continue
		}
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); constraint.IsGoBuild(l) || constraint.IsPlusBuild(l) {
				out = append(out, name+": "+l)
			}
		}
		for _, osArch := range [][2]string{{"linux", "amd64"}, {"windows", "arm64"}} {
			ctx := build.Default
			ctx.GOOS, ctx.GOARCH, ctx.BuildTags, ctx.CgoEnabled = osArch[0], osArch[1], nil, false
			src := b
			ctx.OpenFile = func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(src)), nil }
			ok, err := ctx.MatchFile("/r1i", name)
			if err != nil {
				t.Fatalf("%s MatchFile: %v", name, err)
			}
			if !ok {
				out = append(out, name+": "+osArch[0]+"/"+osArch[1]+" 빌드에서 빠짐")
			}
		}
	}
	sort.Strings(out)
	return out
}

// r1iReportFlags 는 cli 의 명령별 허용 인자 표에서 "report" 줄의 글자들임(못 찾으면 nil).
func r1iReportFlags(files map[string]*ast.File) []string {
	_, fd := r1iFunc(files, false, "cli")
	if fd == nil {
		return nil
	}
	var out []string
	found := 0
	ast.Inspect(fd, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		if k, ok := kv.Key.(*ast.BasicLit); !ok || k.Value != `"report"` {
			return true
		}
		found++
		if cl, ok := kv.Value.(*ast.CompositeLit); ok {
			for _, e := range cl.Elts {
				if s, ok := e.(*ast.BasicLit); ok {
					v, _ := strconv.Unquote(s.Value)
					out = append(out, v)
				} else {
					out = append(out, "(글자 아님)")
				}
			}
		}
		return true
	})
	if found != 1 {
		return []string{"(report 줄 " + strconv.Itoa(found) + "개)"}
	}
	return out
}

// r1iRootIdent 는 대입 왼쪽 식의 뿌리 식별자 이름임(s · s.x · s.x[k] · *s → "s").
func r1iRootIdent(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return ""
		}
	}
}

// r1iGateShape 는 report 명령의 모양 위반을 문장으로 돌려줌(없으면 nil). 고정하는 모양:
//   - cli 의 case "report" 는 reportCommand(state, asOf, stdout) 를 한 번 부르고, readState · judgeState · drawReport 를 직접 부르지 않음.
//   - reportCommand 본문의 첫 문장 = `S := readState(<첫 인자>)`, 둘째 문장 = `if _, _, E := judgeState(S, nil); E != nil { return …E… }`
//     (최상위 문장 — if · switch · 플래그에 싸이지 않음, else 없음, 본문은 return 하나), 그 뒤 최상위 문장에서 drawReport(S, …) 를 부름.
//   - 본문에서 readState · judgeState · drawReport 호출은 각각 정확히 1번, S 에 대입(S.x · S[k] 포함)은 첫 문장 1번뿐.
func r1iGateShape(fset *token.FileSet, files map[string]*ast.File) []string {
	var bad []string
	_, cli := r1iFunc(files, false, "cli")
	if cli == nil {
		return []string{"cli 없음"}
	}
	clauses := 0
	ast.Inspect(cli, func(n ast.Node) bool {
		cc, ok := n.(*ast.CaseClause)
		if !ok || len(cc.List) != 1 {
			return true
		}
		if l, ok := cc.List[0].(*ast.BasicLit); !ok || l.Value != `"report"` {
			return true
		}
		clauses++
		calls := r1iCalls(cc)
		for _, f := range []string{"readState", "judgeState", "drawReport"} {
			if calls[f] != 0 {
				bad = append(bad, "cli case report 가 "+f+" 를 직접 부름")
			}
		}
		if calls["reportCommand"] != 1 {
			bad = append(bad, "cli case report 의 reportCommand 호출 "+strconv.Itoa(calls["reportCommand"])+"번")
		}
		ast.Inspect(cc, func(x ast.Node) bool {
			if c, ok := x.(*ast.CallExpr); ok && r1iCallee(c) == "reportCommand" {
				if got := r1iExpr(fset, &ast.CallExpr{Fun: c.Fun, Args: c.Args}); got != "reportCommand(state, asOf, stdout)" {
					bad = append(bad, "cli 의 호출 "+got)
				}
			}
			return true
		})
		return true
	})
	if clauses != 1 {
		bad = append(bad, "cli case \"report\" "+strconv.Itoa(clauses)+"개")
	}
	_, rc := r1iFunc(files, false, "reportCommand")
	if rc == nil || rc.Body == nil {
		return append(bad, "reportCommand 없음")
	}
	body := rc.Body.List
	if len(rc.Type.Params.List) == 0 || len(rc.Type.Params.List[0].Names) == 0 {
		return append(bad, "reportCommand 인자 없음")
	}
	param := rc.Type.Params.List[0].Names[0].Name
	// 첫 문장: S := readState(param)
	var S string
	if len(body) > 0 {
		if as, ok := body[0].(*ast.AssignStmt); ok && as.Tok == token.DEFINE && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
			if c, ok := as.Rhs[0].(*ast.CallExpr); ok && r1iCallee(c) == "readState" && len(c.Args) == 1 {
				if a, ok := c.Args[0].(*ast.Ident); ok && a.Name == param {
					if id, ok := as.Lhs[0].(*ast.Ident); ok {
						S = id.Name
					}
				}
			}
		}
	}
	if S == "" {
		return append(bad, "reportCommand 첫 문장이 `S := readState("+param+")` 가 아님")
	}
	// 둘째 문장: if _, _, E := judgeState(S, nil); E != nil { return …E… }
	verified := false
	if len(body) > 1 {
		if is, ok := body[1].(*ast.IfStmt); ok && is.Else == nil && is.Init != nil && len(is.Body.List) == 1 {
			as, _ := is.Init.(*ast.AssignStmt)
			bin, _ := is.Cond.(*ast.BinaryExpr)
			ret, _ := is.Body.List[0].(*ast.ReturnStmt)
			if as != nil && len(as.Lhs) == 3 && len(as.Rhs) == 1 && bin != nil && bin.Op == token.NEQ && ret != nil && len(ret.Results) == 1 {
				c, _ := as.Rhs[0].(*ast.CallExpr)
				e, _ := as.Lhs[2].(*ast.Ident)
				bx, _ := bin.X.(*ast.Ident)
				by, _ := bin.Y.(*ast.Ident)
				if c != nil && e != nil && bx != nil && by != nil && r1iCallee(c) == "judgeState" && len(c.Args) == 2 &&
					r1iExpr(fset, c.Args[0]) == S && r1iExpr(fset, c.Args[1]) == "nil" && bx.Name == e.Name && by.Name == "nil" &&
					r1iCalls(ret)["judgeState"] == 0 && strings.Contains(r1iExpr(fset, ret.Results[0]), e.Name) {
					verified = true
				}
			}
		}
	}
	if !verified {
		bad = append(bad, "reportCommand 둘째 문장이 `if _, _, err := judgeState("+S+", nil); err != nil { return …err… }` 가 아님")
	}
	// 그 뒤 최상위 문장 중 하나가 drawReport(S, …) 를 부름.
	drawn := false
	for i := 2; i < len(body); i++ {
		ast.Inspect(body[i], func(x ast.Node) bool {
			if c, ok := x.(*ast.CallExpr); ok && r1iCallee(c) == "drawReport" && len(c.Args) == 2 && r1iExpr(fset, c.Args[0]) == S {
				drawn = true
			}
			return true
		})
	}
	if !drawn {
		bad = append(bad, "검증 뒤 최상위 문장에서 drawReport("+S+", …) 를 안 부름")
	}
	calls := r1iCalls(rc.Body)
	for _, f := range []string{"readState", "judgeState", "drawReport"} {
		if calls[f] != 1 {
			bad = append(bad, "reportCommand 의 "+f+" 호출 "+strconv.Itoa(calls[f])+"번")
		}
	}
	assigns := 0
	ast.Inspect(rc.Body, func(x ast.Node) bool {
		switch a := x.(type) {
		case *ast.AssignStmt:
			for _, l := range a.Lhs {
				if r1iRootIdent(l) == S {
					assigns++
				}
			}
		case *ast.IncDecStmt:
			if r1iRootIdent(a.X) == S {
				assigns++
			}
		case *ast.UnaryExpr:
			if a.Op == token.AND && r1iRootIdent(a.X) == S {
				assigns += 100 // 주소를 넘기면 바깥에서 바꿀 수 있음
			}
		}
		return true
	})
	if assigns != 1 {
		bad = append(bad, "reportCommand 에서 "+S+" 대입 "+strconv.Itoa(assigns)+"번(첫 문장 1번이어야 함)")
	}
	return bad
}

// r1iSignatures 는 판정 · 읽기 · 그리기 · 명령 함수의 서명과 읽은 값 타입의 정의를 글자로 돌려줌.
func r1iSignatures(fset *token.FileSet, files map[string]*ast.File) map[string]string {
	out := map[string]string{}
	for name, f := range files {
		if r1iIsTest(name) {
			continue
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				switch d.Name.Name {
				case "judgeState", "readState", "drawReport", "reportCommand", "verifyState":
					if d.Recv == nil {
						out[d.Name.Name] = r1iExpr(fset, &ast.FuncDecl{Name: d.Name, Type: d.Type})
					}
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if ts, ok := s.(*ast.TypeSpec); ok {
						switch ts.Name.Name {
						case "heldState", "heldMarket", "heldStage":
							out[ts.Name.Name] = r1iExpr(fset, r1iNoComments(ts.Type))
						}
					}
				}
			}
		}
	}
	return out
}

// r1iNoComments 는 구조체 필드의 주석을 뗀 사본임(서명 비교가 주석 문구에 흔들리지 않게).
func r1iNoComments(e ast.Expr) ast.Expr {
	st, ok := e.(*ast.StructType)
	if !ok {
		return e
	}
	fl := &ast.FieldList{}
	for _, f := range st.Fields.List {
		fl.List = append(fl.List, &ast.Field{Names: f.Names, Type: f.Type, Tag: f.Tag})
	}
	return &ast.StructType{Fields: fl}
}

// r1iWantSignatures 는 고정한 서명 · 타입 정의임 — 판정 함수에 「건너뛰기」 bool 같은 인자 · 필드가 끼면 여기서 갈림.
var r1iWantSignatures = map[string]string{
	"judgeState":    "func judgeState(s heldState, cur *RulesStamp) (map[Market]verifiedMarket, int, error)",
	"readState":     "func readState(root string) heldState",
	"drawReport":    "func drawReport(s heldState, asOf string) (string, error)",
	"reportCommand": "func reportCommand(state, asOf string, stdout io.Writer) error",
	"verifyState":   "func verifyState(root string, cur *RulesStamp) (map[Market]verifiedMarket, int, error)",
	"heldState":     "struct {\n\troot\tstring\n\tmarkets\tmap[Market]heldMarket\n}",
	"heldMarket":    "struct {\n\tstages\t[]heldStage\n\terr\terror\n}",
	"heldStage":     "struct {\n\tref\tstageRef\n\tfiles\t[3][]byte\n\terr\terror\n}",
}

// TestR1iReportVerifyCannotBeDisabled 는 사람 조건 3(검증을 끄는 길 0)과 조건 1 의 명령 쪽 모양을 같은 시험에서 고정함:
// ① report 명령 본문 — 읽기 → 검증(cur nil) → 그리기 순서, 검증 오류는 조건 없이 return(if · switch · 플래그에 싸이지 않음),
// 읽은 값 하나를 검증 · 그리기에 같이 넘기고 다시 대입하지 않음. ② 시험 파일 밖 환경변수 읽기는 홈 경로 셋뿐(기본 상태 루트 ·
// run 의 비밀 파일 경로 · 백테스트 받기의 기본 자리 — 셋 다 os.UserHomeDir, 검증과 무관; Getenv · LookupEnv · Environ · ExpandEnv 는 0).
// ③ 시험 파일 밖 빌드 조건 0(//go:build · // +build · GOOS/GOARCH 파일 이름). ④ report 인자 표 = --state · --as-of 그대로.
// ⑤ 판정 · 읽기 · 그리기 · 명령 서명과 읽은 값 타입을 글자로 고정(건너뛰기 bool 이 낄 자리 없음).
// 양성 대조: 같은 판정 함수가 if 로 싼 검증 · 그리기 뒤 검증 · 무시한 오류 · 다시 읽기 · 환경변수 · 빌드 태그 · 새 인자 · bool 인자를 각각 잡음.
func TestR1iReportVerifyCannotBeDisabled(t *testing.T) {
	srcs := r1iSources(t)
	fset, files := r1iParse(t, srcs)
	if bad := r1iGateShape(fset, files); len(bad) > 0 {
		t.Errorf("report 명령 모양 위반:\n%s", strings.Join(bad, "\n"))
	}
	if got, want := r1iEnvReads(files), []string{"backtest_fetch_cmd.go:defaultBacktestRoot os.UserHomeDir", "cli.go:defaultStateRoot os.UserHomeDir", "run_cmd.go:openDiscSessionD2 os.UserHomeDir"}; !slices.Equal(got, want) {
		t.Errorf("시험 파일 밖 환경변수 읽기 = %v, want %v", got, want)
	}
	if got := r1iBuildConstrained(t, srcs); len(got) > 0 {
		t.Errorf("시험 파일 밖 빌드 조건 = %v, want 없음", got)
	}
	if got, want := r1iReportFlags(files), []string{"--state", "--as-of"}; !slices.Equal(got, want) {
		t.Errorf("report 인자 표 = %v, want %v", got, want)
	}
	sigs := r1iSignatures(fset, files)
	for k, want := range r1iWantSignatures {
		if sigs[k] != want {
			t.Errorf("%s 서명 · 정의 = %q, want %q", k, sigs[k], want)
		}
	}

	// 양성 대조 — 같은 판정 함수에 지어낸 소스를 넣음.
	cmd := srcs["report_cmd.go"]
	shape := func(name, over string) {
		t.Helper()
		f2, files2 := r1iParse(t, r1iWith(srcs, map[string]string{"report_cmd.go": over}))
		if bad := r1iGateShape(f2, files2); len(bad) == 0 {
			t.Errorf("양성 대조 %s: 모양 위반을 못 잡음", name)
		}
	}
	verifyIf := "\tif _, _, err := judgeState(s, nil); err != nil {\n\t\treturn fmt.Errorf(\"a233: report refused — %w\", err)\n\t}\n"
	shape("verify wrapped in if", r1iReplace(t, cmd, verifyIf, "\tif asOf != \"\" {\n"+verifyIf+"\t}\n"))
	shape("verify error ignored", r1iReplace(t, cmd, verifyIf, "\t_, _, _ = judgeState(s, nil)\n"))
	shape("verify with else", r1iReplace(t, cmd, verifyIf, strings.TrimSuffix(verifyIf, "\n")+" else {\n\t\ttrace(\"x\", state)\n\t}\n"))
	shape("verify after draw", r1iReplace(t, cmd, verifyIf, "\t_, _ = drawReport(s, asOf)\n"+verifyIf))
	shape("re-read after verify", r1iReplace(t, cmd, "\ttrace(\"verified\", state)\n", "\ttrace(\"verified\", state)\n\ts = readState(state)\n"))
	shape("verify a different value", r1iReplace(t, cmd, "judgeState(s, nil)", "judgeState(readState(state), nil)"))
	shape("verify with an edition", r1iReplace(t, cmd, "judgeState(s, nil)", "judgeState(s, &RulesStamp{})"))
	cliSrc := srcs["cli.go"]
	cliShape := func(name, over string) {
		t.Helper()
		f2, files2 := r1iParse(t, r1iWith(srcs, map[string]string{"cli.go": over}))
		if bad := r1iGateShape(f2, files2); len(bad) == 0 {
			t.Errorf("양성 대조 %s: 모양 위반을 못 잡음", name)
		}
	}
	cliShape("cli draws directly", r1iReplace(t, cliSrc, "err = reportCommand(state, asOf, stdout)", "_, err = drawReport(readState(state), asOf)"))
	_, envFiles := r1iParse(t, r1iWith(srcs, map[string]string{"zz_env.go": "package main\n\nimport o \"os\"\n\nfunc r1iSkip() bool { _, ok := o.LookupEnv(\"A233_SKIP_VERIFY\"); return ok }\n"}))
	if got := r1iEnvReads(envFiles); !slices.Contains(got, "zz_env.go:r1iSkip os.LookupEnv") {
		t.Errorf("양성 대조 env: %v", got)
	}
	_, envFiles = r1iParse(t, r1iWith(srcs, map[string]string{"zz_env.go": "package main\n\nimport . \"os\"\n\nvar r1iSkip = Getenv(\"A233_SKIP_VERIFY\")\n"}))
	if got := r1iEnvReads(envFiles); !slices.Contains(got, "zz_env.go: 점 import os") {
		t.Errorf("양성 대조 env 점 import: %v", got)
	}
	for _, c := range []struct{ name, src, want string }{
		{"zz_tag.go", "//go:build !a233noverify\n\npackage main\n", "zz_tag.go: //go:build !a233noverify"},
		{"zz_tag.go", "// +build a233noverify\n\npackage main\n", "zz_tag.go: // +build a233noverify"},
		{"zz_tag_windows.go", "package main\n", "zz_tag_windows.go: linux/amd64 빌드에서 빠짐"},
		{"zz_tag_amd64.go", "package main\n", "zz_tag_amd64.go: windows/arm64 빌드에서 빠짐"},
	} {
		if got := r1iBuildConstrained(t, r1iWith(srcs, map[string]string{c.name: c.src})); !slices.Contains(got, c.want) {
			t.Errorf("양성 대조 빌드 조건 %s: %v", c.name, got)
		}
	}
	_, flagFiles := r1iParse(t, r1iWith(srcs, map[string]string{"cli.go": r1iReplace(t, cliSrc, `"report": {"--state", "--as-of"}`, `"report": {"--state", "--as-of", "--no-verify"}`)}))
	if got := r1iReportFlags(flagFiles); slices.Equal(got, []string{"--state", "--as-of"}) {
		t.Errorf("양성 대조 인자: %v", got)
	}
	f2, sigFiles := r1iParse(t, r1iWith(srcs, map[string]string{"verify_gate.go": r1iReplace(t, srcs["verify_gate.go"],
		"func judgeState(s heldState, cur *RulesStamp) (", "func judgeState(s heldState, cur *RulesStamp, skip bool) (")}))
	if got := r1iSignatures(f2, sigFiles)["judgeState"]; got == r1iWantSignatures["judgeState"] {
		t.Errorf("양성 대조 서명: %q", got)
	}
	f2, sigFiles = r1iParse(t, r1iWith(srcs, map[string]string{"verify_gate.go": r1iReplace(t, srcs["verify_gate.go"],
		"\tmarkets map[Market]heldMarket\n", "\tmarkets map[Market]heldMarket\n\tskip    bool\n")}))
	if got := r1iSignatures(f2, sigFiles)["heldState"]; got == r1iWantSignatures["heldState"] {
		t.Errorf("양성 대조 타입 필드: %q", got)
	}
}

// --- 조건 4: 시험의 그리기 = 명령의 그리기 ----------------------------------------------------------------

// r1iHelperProblems 는 시험 진입점 Report 와 명령이 같은 그리기 함수를 부르는지의 위반을 돌려줌:
// Report 는 시험 파일에만 1개, 본문은 `return drawReport(readState(root), asOf)` 한 문장, drawReport 선언은 패키지 전체에 1개(시험 파일 밖),
// 명령(reportCommand)이 부르는 그리기 함수 이름과 시험 진입점이 부르는 이름이 같음, 두 함수 안에서 drawReport 를 지역 이름으로 다시 선언하지 않음.
func r1iHelperProblems(fset *token.FileSet, files map[string]*ast.File) []string {
	var bad []string
	decls := map[string][]string{}
	for name, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && (fd.Name.Name == "Report" || fd.Name.Name == "drawReport") {
				decls[fd.Name.Name] = append(decls[fd.Name.Name], name)
			}
		}
	}
	if len(decls["Report"]) != 1 || !r1iIsTest(decls["Report"][0]) {
		bad = append(bad, "Report 선언 자리 "+strings.Join(decls["Report"], ",")+" — 시험 파일 하나여야 함")
	}
	if len(decls["drawReport"]) != 1 || r1iIsTest(decls["drawReport"][0]) {
		bad = append(bad, "drawReport 선언 자리 "+strings.Join(decls["drawReport"], ",")+" — 시험 파일 밖 하나여야 함")
	}
	drawOf := func(fd *ast.FuncDecl) map[string]bool {
		out := map[string]bool{}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if name := r1iCallee(c); strings.Contains(strings.ToLower(name), "report") || strings.HasPrefix(name, "draw") {
					out[name] = true
				}
			}
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					if id, ok := l.(*ast.Ident); ok && id.Name == "drawReport" {
						out["(지역 drawReport)"] = true
					}
				}
			case *ast.ValueSpec:
				for _, id := range x.Names {
					if id.Name == "drawReport" {
						out["(지역 drawReport)"] = true
					}
				}
			}
			return true
		})
		return out
	}
	_, helper := r1iFunc(files, true, "Report")
	_, cmd := r1iFunc(files, false, "reportCommand")
	if helper == nil || cmd == nil {
		return append(bad, "Report(시험) 또는 reportCommand 없음")
	}
	if len(helper.Body.List) != 1 || r1iExpr(fset, helper.Body.List[0]) != "return drawReport(readState(root), asOf)" {
		bad = append(bad, "시험 진입점 본문 = "+r1iExpr(fset, helper.Body))
	}
	h, c := drawOf(helper), drawOf(cmd)
	if !slices.Equal(r1iKeys(h), []string{"drawReport"}) || !slices.Equal(r1iKeys(c), []string{"drawReport"}) {
		bad = append(bad, "그리기 호출: 시험 "+strings.Join(r1iKeys(h), ",")+" · 명령 "+strings.Join(r1iKeys(c), ","))
	}
	return bad
}

func r1iKeys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestR1iReportHelperSameDrawFunction 은 사람 조건 4 — 65곳 시험이 직접 부르는 그리기(시험 진입점 Report 가 부르는 함수)와
// report 명령이 부르는 그리기가 같은 함수(같은 이름 · 패키지에 선언 하나)임을 고정함. 양성 대조: 시험 진입점이 다른 그리기 함수를 부르면 잡음.
func TestR1iReportHelperSameDrawFunction(t *testing.T) {
	srcs := r1iSources(t)
	fset, files := r1iParse(t, srcs)
	if bad := r1iHelperProblems(fset, files); len(bad) > 0 {
		t.Errorf("시험 진입점 · 명령의 그리기 함수가 갈림:\n%s", strings.Join(bad, "\n"))
	}
	var helperFile string
	for name, f := range files {
		if _, fd := r1iFunc(map[string]*ast.File{name: f}, true, "Report"); fd != nil {
			helperFile = name
		}
	}
	if helperFile == "" {
		t.Fatal("시험 진입점 Report 없음")
	}
	for _, c := range []struct {
		name string
		over map[string]string
	}{
		{"helper draws another function", map[string]string{
			helperFile:  r1iReplace(t, srcs[helperFile], "return drawReport(readState(root), asOf)", "return drawReportOld(readState(root), asOf)"),
			"zz_old.go": "package main\n\nfunc drawReportOld(s heldState, asOf string) (string, error) { return \"\", nil }\n"}},
		{"production Report again", map[string]string{"zz_old.go": "package main\n\nfunc Report(root, asOf string) (string, error) { return \"\", nil }\n"}},
		{"helper verifies first", map[string]string{
			helperFile: r1iReplace(t, srcs[helperFile], "return drawReport(readState(root), asOf)", "s := readState(root)\n\treturn drawReport(s, asOf)")}},
	} {
		f2, files2 := r1iParse(t, r1iWith(srcs, c.over))
		if bad := r1iHelperProblems(f2, files2); len(bad) == 0 {
			t.Errorf("양성 대조 %s: 갈림을 못 잡음", c.name)
		}
	}
}

// --- 조건 1: 그리기 · 판정 폐포에 디스크 읽기 0 -------------------------------------------------------------

// r1iTypeCheck 는 도구의 비시험 소스(over 로 덮은 것)를 타입 검사함 — exports 는 go list -export 결과(한 번만 구해 재사용).
func r1iTypeCheck(t *testing.T, exports map[string]string, over map[string]string) *offlineReach {
	t.Helper()
	srcs := r1iWith(r1iSources(t), over)
	fset := token.NewFileSet()
	var files []*ast.File
	names := r1iKeysB(srcs)
	for _, name := range names {
		if r1iIsTest(name) {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(officialToolDir(t), name), srcs[name], parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s 파싱 실패: %v", name, err)
		}
		files = append(files, f)
	}
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		file, ok := exports[path]
		if !ok {
			return nil, os.ErrNotExist
		}
		return os.Open(file)
	})
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}, Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := (&types.Config{Importer: imp}).Check("a233main", fset, files, info)
	if err != nil {
		t.Fatalf("타입 검사 실패: %v", err)
	}
	return offlineReachOf(fset, files, info, pkg)
}

func r1iKeysB(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func r1iExports(t *testing.T) map[string]string {
	t.Helper()
	exports := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(officialGo(t, officialToolDir(t), "list", "-export", "-deps", "-f", "{{.ImportPath}}\t{{.Export}}", "."))), "\n") {
		if path, file, _ := strings.Cut(line, "\t"); file != "" {
			exports[path] = file
		}
	}
	return exports
}

// r1iStateReaders 는 상태를 읽는 이 패키지 함수임 — 그리기 · 판정 폐포에 닿으면 「다시 읽기」.
var r1iStateReaders = map[string]bool{"readStage": true, "marketStages": true, "readState": true, "verifyState": true}

// r1iDiskReads 는 root 에서 닿는 선언 안의 디스크 읽기를 문장으로 돌려줌(없으면 nil):
// 상태 읽기 함수 도달 · os · io/ioutil · io/fs · syscall · os/exec · embed 객체 사용 · path/filepath 의 Walk · WalkDir · Glob · EvalSymlinks · Abs ·
// 이 패키지 수준 함수형 변수 사용(걷지 못하는 갈래 — 값이 어디서 오는지 도달 계산이 못 봄).
func r1iDiskReads(t *testing.T, r *offlineReach, root string) []string {
	t.Helper()
	reached, _ := r.walk(t, root)
	var out []string
	walkFS := map[string]bool{"Walk": true, "WalkDir": true, "Glob": true, "EvalSymlinks": true, "Abs": true}
	for obj := range reached {
		if r1iStateReaders[obj.Name()] && obj.Parent() == r.pkg.Scope() {
			out = append(out, "상태 읽기 함수 "+obj.Name())
		}
		ast.Inspect(r.node[obj], func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			use := r.info.Uses[id]
			if use == nil || use.Pkg() == nil {
				return true
			}
			switch p := use.Pkg().Path(); {
			case p == "os" || p == "io/ioutil" || p == "io/fs" || p == "syscall" || p == "os/exec" || p == "embed":
				out = append(out, r.file[obj]+":"+obj.Name()+" "+p+"."+use.Name())
			case p == "path/filepath" && walkFS[use.Name()]:
				out = append(out, r.file[obj]+":"+obj.Name()+" "+p+"."+use.Name())
			}
			if v, ok := use.(*types.Var); ok && use.Pkg() == r.pkg && v.Parent() == r.pkg.Scope() {
				if _, sig := v.Type().Underlying().(*types.Signature); sig {
					out = append(out, r.file[obj]+":"+obj.Name()+" 함수형 변수 "+use.Name())
				}
			}
			return true
		})
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// TestR1iReportDrawReadsNoDisk 는 사람 조건 1 — 그리는 함수(drawReport)와 판정 함수(judgeState)에서 닿는 선언 전부(타입 검사 도달, 과대 근사)에
// 상태 읽기 함수 · 파일 시스템 접근 · 걷지 못하는 함수형 변수가 0 임을 고정함(읽기는 명령이 readState 로 한 번만).
// 대조: readState 에서 출발하면 readStage · marketStages 와 os 읽기가 보여야 함(계측기가 눈먼 경우를 가름).
// 양성 대조: 그리기 안에 readStage 를 되살리거나 · os.ReadFile 을 부르는 함수를 끼우거나 · 함수형 변수를 부르게 고친 소스를 같은 판정이 잡음.
func TestR1iReportDrawReadsNoDisk(t *testing.T) {
	exports := r1iExports(t)
	r := r1iTypeCheck(t, exports, nil)
	for _, root := range []string{"drawReport", "judgeState"} {
		if got := r1iDiskReads(t, r, root); len(got) > 0 {
			t.Errorf("%s 폐포의 디스크 읽기 · 걷지 못하는 갈래:\n%s", root, strings.Join(got, "\n"))
		}
	}
	ctl := strings.Join(r1iDiskReads(t, r, "readState"), "\n")
	for _, w := range []string{"상태 읽기 함수 readStage", "상태 읽기 함수 marketStages", "state.go:readStage os.ReadFile", "state.go:marketStages os.ReadDir"} {
		if !strings.Contains(ctl, w) {
			t.Errorf("대조 readState 폐포에 %q 가 없음 — 계측기가 읽기를 못 봄:\n%s", w, ctl)
		}
	}
	srcs := r1iSources(t)
	head := "func drawReport(s heldState, asOf string) (string, error) {\n"
	for _, c := range []struct {
		name string
		over map[string]string
		want string
	}{
		{"readStage revived", map[string]string{"report.go": r1iReplace(t, srcs["report.go"], head, head+"\t_, _ = readStage(stageRef{})\n")},
			"상태 읽기 함수 readStage"},
		{"os.ReadFile via helper", map[string]string{"report.go": r1iReplace(t, srcs["report.go"], head, head+"\tr1iCtlRead()\n"),
			"zz_ctl.go": "package main\n\nimport \"os\"\n\nfunc r1iCtlRead() { _, _ = os.ReadFile(\"x\") }\n"}, "zz_ctl.go:r1iCtlRead os.ReadFile"},
		{"func var", map[string]string{"report.go": r1iReplace(t, srcs["report.go"], head, head+"\tif r1iCtlHook != nil {\n\t\tr1iCtlHook()\n\t}\n"),
			"zz_ctl.go": "package main\n\nvar r1iCtlHook func()\n"}, "report.go:drawReport 함수형 변수 r1iCtlHook"},
		{"verify re-reads", map[string]string{"verify_gate.go": r1iReplace(t, srcs["verify_gate.go"],
			"func judgeState(s heldState, cur *RulesStamp) (map[Market]verifiedMarket, int, error) {\n",
			"func judgeState(s heldState, cur *RulesStamp) (map[Market]verifiedMarket, int, error) {\n\ts = readState(s.root)\n")},
			"상태 읽기 함수 readState"},
	} {
		root := "drawReport"
		if c.name == "verify re-reads" {
			root = "judgeState"
		}
		got := r1iDiskReads(t, r1iTypeCheck(t, exports, c.over), root)
		if !slices.Contains(got, c.want) {
			t.Errorf("양성 대조 %s: %v — %q 를 못 잡음", c.name, got, c.want)
		}
	}
}

// --- 행동 ---------------------------------------------------------------------------------------------------

// r1iReportCLI 는 report 명령을 돌려 rc · stdout · stderr 를 돌려줌.
func r1iReportCLI(root, asOf string) (int, string, string) {
	var out, errb bytes.Buffer
	rc := cli([]string{"report", "--state", root, "--as-of", asOf}, &out, &errb)
	return rc, out.String(), errb.String()
}

// TestR1iReportRefusesTamperedState 는 변조 상태에서 report 명령이 rc 1 · stdout 0 바이트 · stderr 에 거부 머리 · 사유 글자 ·
// (불일치면) 불일치 목록 한 줄을 남기고 상태 폴더를 바꾸지 않음을 고정함. 기준일 뒤 단계만 고친 경우도 거부(검증은 기준일과 무관하게 전체) —
// 대조로 시험 진입점(검증 없이 그리기)은 같은 상태 · 기준일에서 그대로 그려짐(그 변조는 그리기에 안 보임 = 거부는 검증이 낸 것).
func TestR1iReportRefusesTamperedState(t *testing.T) {
	clean := realState(t)
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	us := usWorld(t).sc.days
	const head = "a233-lane-paper-compare: a233: report refused — "
	for _, c := range []struct {
		name   string
		asOf   string
		tamper func(t *testing.T, root string) []string // 바라는 stderr 조각(사유 글자 · 목록 줄)
		drawOK bool                                     // 시험 진입점(검증 없음)으로는 그려지는지
	}{
		{"accounts value", kr[301], func(t *testing.T, root string) []string {
			stored, re := r1iCashTamper(t, root)
			return []string{head + "state_mismatch: KR " + kr[299] + " fills/accounts.json 이 다시 계산한 값과 다름",
				"\n  - accounts.json ledger.accounts[1].cash.KR: 저장값 \"" + stored + "\" · 다시 계산한 값 \"" + re + "\""}
		}, true},
		{"signals value", kr[301], func(t *testing.T, root string) []string {
			r1iBump(t, stagePath(root, MarketKR, kr[299], stageSignals, "signals.json"), `"pass":true`, `"pass":false`)
			return []string{head + "state_mismatch: KR " + kr[299] + " signals/signals.json 이 다시 계산한 값과 다름", ": 저장값 false · 다시 계산한 값 true"}
		}, true},
		{"not json", kr[301], func(t *testing.T, root string) []string {
			if err := os.WriteFile(stagePath(root, MarketKR, kr[300], stageSignals, "accounts.json"), []byte("not json"), 0o600); err != nil {
				t.Fatal(err)
			}
			return []string{head + "state_unreadable: KR " + kr[300] + " signals/accounts.json 해석 실패(JSON 아님)\n"}
		}, false},
		{"missing file", kr[301], func(t *testing.T, root string) []string {
			if err := os.Remove(stagePath(root, MarketKR, kr[300], stageSignals, "signals.json")); err != nil {
				t.Fatal(err)
			}
			return []string{head + "state_unreadable: KR " + kr[300] + ": a233: state signals/signals.json: open "}
		}, false},
		{"after as-of only", kr[300], func(t *testing.T, root string) []string {
			r1iBump(t, stagePath(root, MarketKR, kr[301], stageSignals, "accounts.json"), `"inputs_sha256":"`, `"inputs_sha256":"0`)
			return []string{head + "state_mismatch: KR " + kr[301] + " signals/accounts.json 이 다시 계산한 값과 다름",
				"\n  - accounts.json inputs_sha256: 저장값 \"0"}
		}, true},
		{"US stage after as-of", kr[300], func(t *testing.T, root string) []string {
			r1iBump(t, stagePath(root, MarketUS, us[301], StageFills, "accounts.json"), `"inputs_sha256":"`, `"inputs_sha256":"0`)
			return []string{head + "state_mismatch: US " + us[301] + " fills/accounts.json 이 다시 계산한 값과 다름"}
		}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, clean, root)
			want := c.tamper(t, root)
			before := treeDigest(t, root)
			rc, out, errOut := r1iReportCLI(root, c.asOf)
			if rc != 1 || out != "" {
				t.Errorf("rc %d stdout %d 바이트, want rc 1 · 0 바이트", rc, len(out))
			}
			if !strings.HasPrefix(errOut, head) {
				t.Errorf("stderr %q 가 거부 머리로 시작하지 않음", errOut)
			}
			for _, w := range want {
				if !strings.Contains(errOut, w) {
					t.Errorf("stderr lacks %q:\n%s", w, errOut)
				}
			}
			if strings.Contains(errOut, stateOtherEdition) {
				t.Errorf("report(판 없음)가 %s 를 냄: %s", stateOtherEdition, errOut)
			}
			if treeDigest(t, root) != before {
				t.Error("상태 폴더가 바뀜")
			}
			if _, err := Report(root, c.asOf); (err == nil) != c.drawOK {
				t.Errorf("대조: 시험 진입점(검증 없음) err %v, 그려짐 기대 %v", err, c.drawOK)
			}
		})
	}
}

// TestR1iReportCleanEqualsHelper 는 고치지 않은 상태 · 판만 다른 같은 바이트 상태(report 는 판을 만들지 않으므로 통과)에서
// 명령 stdout 이 시험 진입점(같은 그리기 함수) 바이트와 같고 stderr 가 비어 있음을 고정함(기준일 둘).
func TestR1iReportCleanEqualsHelper(t *testing.T) {
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	for _, c := range []struct {
		name string
		root string
	}{{"clean", realState(t)}, {"other edition same bytes", r1iState(t, &r1iFakeStamp)}} {
		for _, asOf := range []string{kr[300], kr[301]} {
			want, err := Report(c.root, asOf)
			if err != nil {
				t.Fatal(err)
			}
			rc, out, errOut := r1iReportCLI(c.root, asOf)
			if rc != 0 || errOut != "" || out != want {
				t.Errorf("%s %s: rc %d stderr %q stdout = 진입점 %v", c.name, asOf, rc, errOut, out == want)
			}
		}
	}
	// 판만 다른 상태가 실제로 다른 판을 찍었는지(대조가 공허하지 않게).
	if b, err := os.ReadFile(stagePath(r1iState(t, &r1iFakeStamp), MarketKR, kr[299], StageFills, "inputs.json")); err != nil || !strings.Contains(string(b), `"edition":"2000-01-01"`) {
		t.Fatalf("판 도장 대조 실패: %v", err)
	}
}

// TestR1iReportNoRereadAfterVerify 는 사람 조건 1 의 행동 쪽 — 검증이 끝난 순간(trace "verified")에 디스크의 상태를 지우거나
// 다른 상태로 바꿔도, 명령 출력은 바꾸기 전 바이트로 그린 것과 같음(그리기가 다시 읽지 않음). 관찰점이 실제로 한 번 불렸는지도 봄.
func TestR1iReportNoRereadAfterVerify(t *testing.T) {
	clean := realState(t)
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	asOf := kr[301]
	want, err := Report(clean, asOf)
	if err != nil {
		t.Fatal(err)
	}
	short := t.TempDir()
	copyTree(t, clean, short)
	for _, m := range []Market{MarketKR, MarketUS} {
		ds, err := os.ReadDir(filepath.Join(short, "days", string(m)))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(short, "days", string(m), ds[len(ds)-1].Name())); err != nil {
			t.Fatal(err)
		}
	}
	if other, err := Report(short, asOf); err != nil || other == want {
		t.Fatalf("대조 상태가 다른 리포트를 내야 함: err %v 같음 %v", err, other == want)
	}
	for _, c := range []struct {
		name string
		swap func(t *testing.T, root string)
	}{
		{"days removed", func(t *testing.T, root string) {
			if err := os.RemoveAll(filepath.Join(root, "days")); err != nil {
				t.Fatal(err)
			}
		}},
		{"swapped to a shorter state", func(t *testing.T, root string) {
			if err := os.RemoveAll(filepath.Join(root, "days")); err != nil {
				t.Fatal(err)
			}
			copyTree(t, short, root)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, clean, root)
			var ops []string
			stateTrace = func(op, path string) {
				ops = append(ops, op)
				if op == "verified" && path == root {
					c.swap(t, root)
				}
			}
			t.Cleanup(func() { stateTrace = nil })
			rc, out, errOut := r1iReportCLI(root, asOf)
			stateTrace = nil
			if !slices.Equal(ops, []string{"verified"}) {
				t.Fatalf("관찰점 %v, want [verified] — 검증 직후 바꾸기가 안 일어남", ops)
			}
			if rc != 0 || out != want {
				t.Errorf("rc %d stderr %q — 출력이 바꾸기 전 바이트로 그린 것과 다름(%v)", rc, errOut, out == want)
			}
		})
	}
}

// TestR1iReportEmptyState 는 단계 0 · 기준일까지 단계 없음의 지금 동작(검증은 통과 — 단계 0 은 run 첫 실행처럼 오류 아님,
// 그리기가 「기준일까지 쓴 상태 단계가 없음」 으로 끝남)을 명령 출력 글자로 고정함(r1i6-premeasure: Report AST B5 · B12).
func TestR1iReportEmptyState(t *testing.T) {
	const msg = "a233-lane-paper-compare: report: 기준일까지 쓴 상태 단계가 없음\n"
	for _, c := range []struct{ name, root, asOf string }{
		{"empty dir", t.TempDir(), "2026-01-05"},
		{"missing dir", filepath.Join(t.TempDir(), "none"), "2026-01-05"},
		{"before first stage", realState(t), "2000-01-03"},
	} {
		rc, out, errOut := r1iReportCLI(c.root, c.asOf)
		if rc != 1 || out != "" || errOut != msg {
			t.Errorf("%s: rc %d stdout %q stderr %q, want rc 1 · %q", c.name, rc, out, errOut, msg)
		}
	}
}

// TestR1iDrawKeepsReadErrors 는 그리는 함수가 받은 값 안의 읽기 실패를 지금까지(옛 Report)와 같은 자리 · 같은 문구로 냄을 고정함 —
// 시험 진입점(검증 없음)으로만 닿는 갈래(명령에서는 검증이 먼저 거부): 기준일 안 단계 파일 없음은 「report: <시장> <날>: …」,
// 기준일 뒤 단계의 실패는 보지 않음(그려짐), 시장 디렉터리 모양이 틀리면 marketStages 문구 그대로.
func TestR1iDrawKeepsReadErrors(t *testing.T) {
	clean := realState(t)
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	root := t.TempDir()
	copyTree(t, clean, root)
	if err := os.Remove(stagePath(root, MarketKR, kr[300], stageSignals, "signals.json")); err != nil {
		t.Fatal(err)
	}
	_, err := Report(root, kr[301])
	if want := "report: KR " + kr[300] + ": a233: state signals/signals.json: open "; err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("기준일 안 단계 파일 없음: err %v, want prefix %q", err, want)
	}
	if _, err := Report(root, kr[299]); err != nil {
		t.Errorf("기준일 뒤 단계의 실패를 봄: %v", err)
	}
	bad := t.TempDir()
	copyTree(t, clean, bad)
	if err := os.RemoveAll(filepath.Join(bad, "days", "US")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "days", "US"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Report(bad, kr[301])
	if want := "a233: state " + filepath.Join(bad, "days", "US") + " is not a plain directory"; err == nil || err.Error() != want {
		t.Errorf("시장 디렉터리 모양: err %v, want %q", err, want)
	}
	// 같은 상태를 명령으로 돌리면 검증이 먼저 거부함(사유 글자 state_unreadable).
	if rc, out, errOut := r1iReportCLI(bad, kr[301]); rc != 1 || out != "" ||
		errOut != "a233-lane-paper-compare: a233: report refused — state_unreadable: US: a233: state "+filepath.Join(bad, "days", "US")+" is not a plain directory\n" {
		t.Errorf("명령: rc %d stdout %q stderr %q", rc, out, errOut)
	}
}
