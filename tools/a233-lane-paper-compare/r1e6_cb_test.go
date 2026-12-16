package main

// r1e6_cb_test.go 는 r1e5 뒤 Manager 독립 변이(analysis/harness/r1e5_mgr_mutation)에서 살아남은 자리를 시험으로 닫음(사람 승인 2026-12-16 — 생산 0줄):
//   R1 — 보류 행이 둘 이상인 종목에서 앞 행의 상세 없음이 뒤 행에 묻히지 않음(laneBLoad 보류 고리).
//   R2 — 보류 행이 서로 다른 목록 창에 하나씩 와도 창 합치기가 둘 다 남김(dartCBCollectWindows).
//   R3 — 한 창 안 보류 행 둘이 목록 분류에서 둘 다 남음(addConvertibleBonds).
//   R5 — 덮개는 머리 행마다 하나씩 쌓임: 원 공시 둘 뒤 정정본 둘(둘 다 상세)은 확인 완료 · 덮임 2(정상 입력 — 거부 금지).
//   C5 — got 은 단계 날짜로 거른 sl.cb 에서 만듦(결과가 같아 행동 시험이 못 잡는 자리 — AST 자리 핀, r1d4_swap_pin_test.go 관례).
// 목록 접수일(rcept_dt)은 전부 단계 날짜 이하 — 목록 쪽 날짜 거름이 먼저 빼서 보려는 가드에 안 닿는 일이 없게(r1e5 1판 교훈).
// 입력은 전부 지어낸 값(합성 복제 000100) · 메모리 전송뿐(실호출 0).

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"testing"
)

// TestR1e6HeldRowsEach 는 R1 · R3 을 고정함: 한 창 안 보류 행 둘 — 어느 하나라도 상세가 없으면 판정 불가.
// 행 순서가 앞 · 뒤 어느 쪽이 빠져도 잡히게 두 짝을 다 둠(목록 쪽이 순서를 바꿔도 한쪽은 「남지 않는 쪽」 · 「앞 행」 에 걸림).
func TestR1e6HeldRowsEach(t *testing.T) {
	ws := r1e4Windows(t, krDay)
	h1, h2 := ws[0][0]+"000001", ws[0][0]+"000002"
	rows := [][5]string{r1e2Row(r1e5Held, h1, ""), r1e2Row(r1e5Held, h2, "")}
	det := func(id string) [2]string { return [2]string{id, r1e5Small} }
	r1e5Want(t, "R1·R3: two held rows, only the front one lacks detail", r1e2LaneB(t, rows, det(h2)), 0, r1e5HeldU)
	r1e5Want(t, "R1·R3: two held rows, only the back one lacks detail", r1e2LaneB(t, rows, det(h1)), 0, r1e5HeldU)
	r1e5Want(t, "ok: two held rows, both details", r1e2LaneB(t, rows, det(h1), det(h2)), 0)

	// 목록 분류 직접: 한 창 안 보류 행 둘이 둘 다 남음(R3 — 조립 장면이 행 순서에 기대지 않게 수까지 봄).
	m := newDartCBList()
	addConvertibleBonds(m, []DartListRow{
		{CorpCode: "00000100", StockCode: "000100", ReportName: r1e5Held, RceptNo: h1, RceptDt: h1[:8]},
		{CorpCode: "00000100", StockCode: "000100", ReportName: r1e5Held, RceptNo: h2, RceptDt: h2[:8]},
	})
	if got := m.Held["000100"]; len(got) != 2 {
		t.Errorf("R3: held rows %v, want both %s %s", got, h1, h2)
	}
}

// TestR1e6HeldRowsAcrossWindows 는 R2 를 고정함: 한 종목의 보류 행이 인접한 두 목록 창에 하나씩 — 어느 창 것의 상세가 빠져도 판정 불가.
// 창은 생산 창 함수(dartCBListWindows)가 내는 맨 앞 경계(ws[1] 끝날 | ws[0] 첫날)에서 고름(TestR1e4CBWindowMergeAppends 관례).
func TestR1e6HeldRowsAcrossWindows(t *testing.T) {
	ws := r1e4Windows(t, krDay)
	old, recent := ws[1][1]+"000001", ws[0][0]+"000002"
	rows := [][5]string{r1e2Row(r1e5Held, old, ""), r1e2Row(r1e5Held, recent, "")}
	det := func(id string) [2]string { return [2]string{id, r1e5Small} }
	r1e5Want(t, "R2: held rows across windows, older window's detail missing", r1e2LaneB(t, rows, det(recent)), 0, r1e5HeldU)
	r1e5Want(t, "R2: held rows across windows, recent window's detail missing", r1e2LaneB(t, rows, det(old)), 0, r1e5HeldU)
	r1e5Want(t, "ok: held rows across windows, both details", r1e2LaneB(t, rows, det(old), det(recent)), 0)

	// 세션 경로의 합친 목록에 두 창 것이 다 남음(덮어쓰면 한 창 것만 남음).
	d := laneBDocs(t)
	d.docs["list 1"] = r1e2Page(t, rows...)
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(d)}, discTestAt)
	cb, err := ds.dartCBList(t.Context(), krDay)
	if err != nil {
		t.Fatal(err)
	}
	if got := cb.Held["000100"]; len(got) != 2 {
		t.Errorf("R2: merged held rows %v, want both windows' rows %s %s", got, old, recent)
	}
}

// TestR1e6TwoCorrectionsCoverTwoOriginals 는 R5 를 고정함: 원 공시 둘(상세 없음) 뒤에 정정본 둘(둘 다 상세 · 접수일이 두 원 공시보다 늦음) —
// 늦은 것부터 훑을 때 정정본 둘이 덮개 둘을 쌓아 두 원 공시를 하나씩 덮음 → 확인 완료 · 덮임 2. 덮개를 하나까지만 쌓으면 둘째 원 공시를 못 덮어 거부됨.
func TestR1e6TwoCorrectionsCoverTwoOriginals(t *testing.T) {
	o1, o2 := r1e2Row(laneBCBName, "20260520000001", ""), r1e2Row(laneBCBName, "20260521000001", "")
	f1, f2 := r1e2Row("[기재정정]"+laneBCBName, "20260601000001", ""), r1e2Row("[기재정정]"+laneBCBName, "20260602000001", "")
	r1e5Want(t, "R5: two originals then two corrections, both corrections' details", r1e2LaneB(t, [][5]string{o1, o2, f1, f2},
		[2]string{"20260601000001", r1e5Small}, [2]string{"20260602000001", r1e5Small}), 2)
}

// TestR1e6PinCvbdGotFromStageFiltered 는 C5 를 닫는 자리 핀임: laneBLoad 안에서 몸이 got[…] = … 인 range 고리를 전부 세어
// 하나뿐이고 그 고리가 sl.cb(단계 날짜 이하로 거른 상세)를 돎을 단언함. decs(거르기 전)를 돌아도 판정이 같아(got 은 거름을 지난 접수번호로만 조회)
// 행동 시험으로는 못 잡음 — r1d4 맞바꿈 16곳과 같은 까닭. 자리 = 감싼 함수 + 식 모양, 줄 번호 안 씀.
// 이 시험이 거부하는 정상 편집: got 을 채우는 고리를 더하거나 다른 목록을 돌게 바꾸기 — 그때는 이 표를 같이 고침.
func TestR1e6PinCvbdGotFromStageFiltered(t *testing.T) {
	fset := token.NewFileSet()
	var fd *ast.FuncDecl
	for _, f := range officialToolSources(t, fset) {
		if filepath.Base(fset.Position(f.Pos()).Filename) != "assemble_laneb.go" {
			continue
		}
		for _, d := range f.Decls {
			if x, ok := d.(*ast.FuncDecl); ok && x.Recv == nil && x.Name.Name == "laneBLoad" {
				fd = x
			}
		}
	}
	if fd == nil {
		t.Fatal("[C5] assemble_laneb.go:laneBLoad 없음")
	}
	var got []string
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		rs, ok := n.(*ast.RangeStmt)
		if !ok {
			return true
		}
		fills := false
		for _, s := range rs.Body.List {
			if as, ok := s.(*ast.AssignStmt); ok && len(as.Lhs) == 1 {
				if ix, ok := as.Lhs[0].(*ast.IndexExpr); ok {
					if id, ok := ix.X.(*ast.Ident); ok && id.Name == "got" {
						fills = true
					}
				}
			}
		}
		if fills {
			got = append(got, r1e6Render(rs.X))
		}
		return true
	})
	if len(got) != 1 || got[0] != "sl.cb" {
		t.Errorf("[C5] laneBLoad 의 got[…] 를 채우는 range 고리 %d개 %v, 표는 1개 [sl.cb] — 단계 날짜 거름 전 목록(decs 등)을 돌면 C5", len(got), got)
	}
}

// r1e6Render 는 range 대상 식을 표와 견줄 글자로 바꿈: 이름이면 이름, 「이름.필드」 면 그대로, 그 밖은 타입.
func r1e6Render(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			return id.Name + "." + x.Sel.Name
		}
	}
	return r1d4Render(e)
}
