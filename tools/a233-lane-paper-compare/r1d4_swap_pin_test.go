package main

// r1d4_swap_pin_test.go 는 Manager 선언 맞바꿈 변이(analysis/harness/r1c_mgr_swap — 값이 같은 두 선언을 자리끼리 바꿔 읽음)에서 살아남은 16곳
// (W01 · W02 · W04 · W05 · W13 · W14 · W15 · W16 · W19 · W20 · W21 · W23 · W24 · W30 · W31 · W37)을 자리 ↔ 이름 AST 핀으로 닫음
// (사람 회신 2026-12-15 3번 「표에 줄 추가, 생산 0줄, 이 변이가 나면 이 줄이 죽는다가 보이게 번호」).
// 값이 같으므로 런타임 판정 · 거울 바이트는 그대로 — 행동 시험으로는 못 잡고 「이 자리는 이 이름을 읽는다」 만 잡음.
// 자리 좌표 = 감싼 함수(파일:이름) + 그 안의 식 모양(+ 필요하면 case 갈래). 절대 줄 번호는 쓰지 않음(남의 편집에 안 깨지게).
// 모양에 맞는 자리를 함수(갈래) 안에서 전부 셈 — 자리 수가 표와 다르거나, 어느 자리든 표의 이름이 아닌 다른 이름 · 리터럴 · 식이면 실패.
// 그래서 「같은 함수 안 다른 자리에 그 이름이 있으니 통과」 하는 존재 핀이 아님. 기대값 표는 손으로 적음(같은 AST 에서 읽어 견주면 무엇이든 통과).
// 이 시험이 거부하는 정상 편집: 그 자리의 선언 이름 바꾸기 · 그 모양의 자리 더하기/빼기 — 그때는 표를 같이 고침.

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"testing"
)

// r1d4Render 는 자리의 식을 표와 견줄 글자로 바꿈: 이름이면 그 이름, 숫자 · 글자 리터럴이면 「lit 값」, 그 밖은 「expr 타입」.
func r1d4Render(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.BasicLit:
		return "lit " + x.Value
	}
	return fmt.Sprintf("expr %T", e)
}

// r1d4CallArg 는 이름 fn 인 함수 호출(식별자 호출)의 arg 번째 인자를 자리로 냄.
func r1d4CallArg(fn string, arg int) func(ast.Node) []ast.Expr {
	return func(n ast.Node) []ast.Expr {
		if c, ok := n.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == fn && len(c.Args) > arg {
				return []ast.Expr{c.Args[arg]}
			}
		}
		return nil
	}
}

// r1d4IntList 는 `[]int{…}` 복합 리터럴의 원소를 순서대로 자리로 냄.
func r1d4IntList(n ast.Node) []ast.Expr {
	if cl, ok := n.(*ast.CompositeLit); ok {
		if at, ok := cl.Type.(*ast.ArrayType); ok && at.Len == nil {
			if id, ok := at.Elt.(*ast.Ident); ok && id.Name == "int" {
				return cl.Elts
			}
		}
	}
	return nil
}

// r1d4CmpRHS 는 이항 비교 op 의 왼쪽이 left 에 맞을 때 오른쪽을 자리로 냄.
func r1d4CmpRHS(op token.Token, left func(ast.Expr) bool) func(ast.Node) []ast.Expr {
	return func(n ast.Node) []ast.Expr {
		if b, ok := n.(*ast.BinaryExpr); ok && b.Op == op && left(b.X) {
			return []ast.Expr{b.Y}
		}
		return nil
	}
}

func r1d4IsIdent(name string) func(ast.Expr) bool {
	return func(e ast.Expr) bool { id, ok := e.(*ast.Ident); return ok && id.Name == name }
}

func r1d4IsSel(field string) func(ast.Expr) bool {
	return func(e ast.Expr) bool { s, ok := e.(*ast.SelectorExpr); return ok && s.Sel.Name == field }
}

// r1d4CaseWith 는 함수 안에서 case 목록에 이름 name 이 나오는 첫 case 갈래를 범위로 고름(그 갈래 몸만 셈).
func r1d4CaseWith(name string) func(*ast.FuncDecl) ast.Node {
	return func(fd *ast.FuncDecl) ast.Node {
		var cc *ast.CaseClause
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CaseClause); ok && cc == nil {
				for _, e := range c.List {
					ast.Inspect(e, func(m ast.Node) bool {
						if id, ok := m.(*ast.Ident); ok && id.Name == name {
							cc = c
						}
						return cc == nil
					})
				}
			}
			return cc == nil
		})
		if cc == nil {
			return nil
		}
		return &ast.BlockStmt{List: cc.Body}
	}
}

// r1d4FirstResult 는 return 문의 첫 결과를 자리로 냄.
func r1d4FirstResult(n ast.Node) []ast.Expr {
	if r, ok := n.(*ast.ReturnStmt); ok && len(r.Results) > 0 {
		return r.Results[:1]
	}
	return nil
}

// r1d4MapIndex 는 이름 m 인 맵의 색인 식 m[…] 의 색인을 자리로 냄.
func r1d4MapIndex(m string) func(ast.Node) []ast.Expr {
	return func(n ast.Node) []ast.Expr {
		if ix, ok := n.(*ast.IndexExpr); ok {
			if id, ok := ix.X.(*ast.Ident); ok && id.Name == m {
				return []ast.Expr{ix.Index}
			}
		}
		return nil
	}
}

// r1d4AddOne 은 `X+1` 의 X 를 자리로 냄(봉 수 가드 「len(s) < N+1」 꼴).
func r1d4AddOne(n ast.Node) []ast.Expr {
	if b, ok := n.(*ast.BinaryExpr); ok && b.Op == token.ADD {
		if l, ok := b.Y.(*ast.BasicLit); ok && l.Kind == token.INT && l.Value == "1" {
			return []ast.Expr{b.X}
		}
	}
	return nil
}

// TestR1d4PinSwapSitesReferenceNames 는 맞바꿈 생존 16곳의 자리 ↔ 이름 표임. 줄마다 「이 변이가 나면 이 줄이 죽는다」 를 W 번호로 적음
// (한 줄이 두 변이를 잡으면 둘 다). want 의 #i = 모양에 맞는 i 번째 자리(소스 순서). 실패 문구에 W 번호가 실림.
func TestR1d4PinSwapSitesReferenceNames(t *testing.T) {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	for _, f := range officialToolSources(t, fset) {
		file := filepath.Base(fset.Position(f.Pos()).Filename)
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				funcs[file+":"+fd.Name.Name] = fd
			}
		}
	}
	for _, tc := range []struct {
		ws    string // 이 줄을 죽이는 맞바꿈 변이(r1c_mgr_swap 의 W 번호)
		site  string
		fn    string // 파일:함수
		scope func(*ast.FuncDecl) ast.Node
		shape func(ast.Node) []ast.Expr
		want  []string // 소스 순서, 자리 수 = 길이
	}{
		{"W01 · W14", "laneAItem7 의 일봉 이평 창 목록 []int{…}(#2 ← 진입 20일선이면 W01, #3 ← 추격 60일선이면 W14)",
			"lanea.go:laneAItem7", nil, r1d4IntList,
			[]string{"laneAItem7MA5Days", "laneAItem7MA20Days", "laneAItem7MA60Days", "laneAItem7MA120Days"}},
		{"W02 · W37", "laneAItem7 의 ma[…] 색인(#2 「모두 위」 20일선 ← 목표 이탈 선언이면 W02, #3 역배열 5일선 ← 업종 최소 수면 W37)",
			"lanea.go:laneAItem7", nil, r1d4MapIndex("ma"),
			[]string{"n", "laneAItem7MA20Days", "laneAItem7MA5Days", "laneAItem7MA20Days", "laneAItem7MA20Days", "laneAItem7MA60Days", "laneAItem7MA60Days", "laneAItem7MA120Days"}},
		{"W15", "laneAItem7 의 case allUp 갈래 return 첫 결과(만점 점수 ← 주봉 바닥 최근 주 선언이면 W15)",
			"lanea.go:laneAItem7", r1d4CaseWith("allUp"), r1d4FirstResult,
			[]string{"laneAItemPointsMax"}},
		{"W04", "laneAEntrySetup 의 maClose(s, …) 창(눌림 20일선 ← 항목 7 선언이면 W04)",
			"lanea.go:laneAEntrySetup", nil, r1d4CallArg("maClose", 1),
			[]string{"laneAEntryMADays"}},
		{"W05", "laneAEntrySetup 의 cross(s, …, true) 창(#1 눌림 갈래 안 · #2 회복 갈래 — 어느 쪽이든 목표 이탈 선언이면 W05)",
			"lanea.go:laneAEntrySetup", nil, r1d4CallArg("cross", 1),
			[]string{"laneAEntryMADays", "laneAEntryMADays"}},
		{"W13", "laneAChasing 의 「…+1」 봉 수(#1 가드 · #2 오류 문구 — 추격 60일선 선언이면 W13)",
			"lanea.go:laneAChasing", nil, r1d4AddOne,
			[]string{"priorHighBars", "priorHighBars"}},
		{"W16", "laneACheck 의 *it > … 항목 점수 상한(하루 새 매수 수 선언이면 W16)",
			"lanea.go:laneACheck", nil, r1d4CmpRHS(token.GTR, func(e ast.Expr) bool { _, ok := e.(*ast.StarExpr); return ok }),
			[]string{"laneAItemPointsMax"}},
		{"W19", "laneBSignals 의 newCount == … 하루 새 매수 수(재진입 대기 선언이면 W19)",
			"laneb.go:laneBSignals", nil, r1d4CmpRHS(token.EQL, r1d4IsIdent("newCount")),
			[]string{"newBuysPerDay"}},
		{"W21", "laneBSignals 의 p.Legs < … 다음 레그 판정(물타기 차수 선언이면 W21)",
			"laneb.go:laneBSignals", nil, r1d4CmpRHS(token.LSS, r1d4IsSel("Legs")),
			[]string{"maxLegs"}},
		{"W24", "averaging 의 p.Tranches >= … 물타기 소진 판정(레그 선언이면 W24)",
			"laneb.go:averaging", nil, r1d4CmpRHS(token.GEQ, r1d4IsSel("Tranches")),
			[]string{"maxAveraging"}},
		{"W20", "scoreProfitability 의 scoreROEHigh case 갈래 return(윗 칸 점수 ← 하루 새 매수 수 선언이면 W20)",
			"score.go:scoreProfitability", r1d4CaseWith("scoreROEHigh"), r1d4FirstResult,
			[]string{"laneAItemPointsMax"}},
		{"W23", "checkBuyFields 의 tranche > … 물타기 상한(레그 선언이면 W23)",
			"account.go:checkBuyFields", nil, r1d4CmpRHS(token.GTR, r1d4IsIdent("tranche")),
			[]string{"maxAveraging"}},
		{"W30 · W31", "signalReturns 의 주 수 목록 []int{…}(#1 ← 예비 판정 주 수면 W31, #2 ← 통과 점수면 W30)",
			"report.go:signalReturns", nil, r1d4IntList,
			[]string{"reportSignalReturnsFirstWeeks", "reportSignalReturnsSecondWeeks"}},
	} {
		fd := funcs[tc.fn]
		if fd == nil {
			t.Errorf("[%s] %s: 함수 %s 없음", tc.ws, tc.site, tc.fn)
			continue
		}
		var root ast.Node = fd.Body
		if tc.scope != nil {
			if root = tc.scope(fd); root == nil {
				t.Errorf("[%s] %s: 갈래 없음", tc.ws, tc.site)
				continue
			}
		}
		var got []string
		ast.Inspect(root, func(n ast.Node) bool {
			for _, e := range tc.shape(n) {
				got = append(got, r1d4Render(e))
			}
			return true
		})
		if len(got) != len(tc.want) {
			t.Errorf("[%s] %s: 자리 수 %d %v, 표 %d %v", tc.ws, tc.site, len(got), got, len(tc.want), tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("[%s] %s #%d: %s 를 읽음, 표는 %s", tc.ws, tc.site, i+1, got[i], tc.want[i])
			}
		}
	}
}
