package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"sort"
	"testing"
)

// 이 파일은 a166 census(internal/accountbudgetruntime)가 못 보는 배선 자리를 고정함(design D10 143).
// census 는 함수 선언의 모양만 고정하는데, 생산 경로가 기록 전송을 끼우는 자리는 변수 초기값(runDeps.open)이고
// 호출 상한을 어댑터에 넘기는 자리는 고정하지 않은 큰 함수(runCommand) 안임. 그래서 「누가 누구를 부르는가」 를 소스에서 세어 못 박음.

// officialWiringUse 는 이름 하나가 도구 비-시험 소스에서 쓰인 자리임(선언 자신은 뺌).
type officialWiringUse struct {
	in   string        // 감싼 최상위 선언 — 함수면 이름, 변수 선언이면 "var " + 첫 이름
	call *ast.CallExpr // 그 자리가 호출의 함수 자리면 그 호출. nil 이면 함수 값으로 새는 자리(다른 이름으로 불릴 수 있음)
}

// officialWiringUses 는 name 이 쓰인 자리를 전부 셈. 호출만 세지 않고 식별자를 세므로 `f := name` 같은 우회도 한 자리로 잡힘.
func officialWiringUses(t *testing.T, name string) []officialWiringUse {
	t.Helper()
	var uses []officialWiringUse
	for _, f := range officialToolSources(t, token.NewFileSet()) {
		for _, d := range f.Decls {
			in := ""
			var self *ast.Ident
			switch x := d.(type) {
			case *ast.FuncDecl:
				in, self = x.Name.Name, x.Name
			case *ast.GenDecl:
				if x.Tok == token.VAR && len(x.Specs) > 0 {
					if vs, ok := x.Specs[0].(*ast.ValueSpec); ok && len(vs.Names) > 0 {
						in = "var " + vs.Names[0].Name
					}
				}
			}
			// ast.Inspect 는 호출 노드를 그 함수 자리 식별자보다 먼저 방문하므로, 식별자를 볼 때 calls 는 이미 채워져 있음.
			calls := map[*ast.Ident]*ast.CallExpr{}
			ast.Inspect(d, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if id, ok := x.Fun.(*ast.Ident); ok {
						calls[id] = x
					}
				case *ast.Ident:
					if x.Name == name && x != self {
						uses = append(uses, officialWiringUse{in: in, call: calls[x]})
					}
				}
				return true
			})
		}
	}
	return uses
}

// TestOfficialOpenReachedOnlyThroughRecorder 는 공식 클라이언트를 여는 길이 하나뿐임을 고정함:
// officialOpen 은 openRecordedOfficial 만 부르고, openRecordedOfficial 은 runDeps 의 생산 기본값과 백테스트 받기 명령(backtestFetchCommand — D10 148)만 부름.
// 이 사슬이 끊기면(기록 전송 없이 officialOpen 을 바로 부르면) 읽기 허용 목록 · 허용 주소 밖 요청을 거절하는 장치가 생산 경로에서 빠짐.
func TestOfficialOpenReachedOnlyThroughRecorder(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []string
	}{
		{"officialOpen", []string{"openRecordedOfficial"}},
		{"openRecordedOfficial", []string{"backtestFetchCommand", "var runDeps"}},
	} {
		var got []string
		for _, u := range officialWiringUses(t, c.name) {
			if u.call == nil {
				t.Errorf("%s 가 %q 안에서 직접 호출이 아닌 꼴로 쓰임", c.name, u.in)
			}
			got = append(got, u.in)
		}
		sort.Strings(got)
		if !slices.Equal(got, c.in) {
			t.Errorf("%s 가 쓰인 자리 %q, want %q(각각 직접 호출 하나)", c.name, got, c.in)
		}
	}
}

// TestOfficialCallCapComesFromMaxCallsFlag 는 어댑터의 호출 상한이 --max-calls 값 그대로임을 고정함:
// 실시간에서 어댑터를 만드는 자리는 runCommand 의 하나뿐이고 둘째 인자는 maxCalls 이며, maxCalls 는 --max-calls 를 읽는 대입 한 번으로만 정해짐.
// 그 밖의 자리는 백테스트 받기의 후보군 짜기(makePlan — D10 148) 하나이고 둘째 인자는 하루 상한 상수 fetchDailyCap 임(그 명령의 상한은 전송 계층의 문이 봄).
func TestOfficialCallCapComesFromMaxCallsFlag(t *testing.T) {
	got := map[string]string{}
	for _, u := range officialWiringUses(t, "newOfficialAdapter") {
		arg := "직접 호출 아님"
		if u.call != nil && len(u.call.Args) == 2 {
			arg = types.ExprString(u.call.Args[1])
		}
		got[u.in] += arg + ";"
	}
	if want := map[string]string{"runCommand": "maxCalls;", "makePlan": "fetchDailyCap;"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("newOfficialAdapter 가 쓰인 자리와 둘째 인자 %v, want %v", got, want)
	}
	var run *ast.FuncDecl
	for _, f := range officialToolSources(t, token.NewFileSet()) {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "runCommand" {
				run = fn
			}
		}
	}
	if run == nil {
		t.Fatal("runCommand 를 못 찾음")
	}
	// maxCalls 를 바꾸는 자리를 전부 셈: 대입(= · := · += 등) · 증감(++ · --) · 주소 넘기기(&maxCalls — 다른 함수가 바꿀 수 있음).
	isMax := func(e ast.Expr) bool { id, ok := e.(*ast.Ident); return ok && id.Name == "maxCalls" }
	var sources []string
	ast.Inspect(run, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if isMax(l) {
					src := x.Tok.String()
					if len(x.Rhs) == 1 {
						src += " " + types.ExprString(x.Rhs[0])
					}
					sources = append(sources, src)
				}
			}
		case *ast.IncDecStmt:
			if isMax(x.X) {
				sources = append(sources, x.Tok.String())
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND && isMax(x.X) {
				sources = append(sources, "&maxCalls")
			}
		}
		return true
	})
	const want = `:= strconv.Atoi(vals["--max-calls"])`
	if len(sources) != 1 || sources[0] != want {
		t.Errorf("runCommand 에서 maxCalls 를 정하는 자리 %q, want 하나뿐 %q", sources, want)
	}
}
