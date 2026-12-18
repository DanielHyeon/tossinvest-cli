package console

// a241 L3 — 「주문 능력은 확인 · 확정 route 둘에만 · 매수 · 지정가만」(operator-console 「주문 route 부재」 시나리오)을 구조로 고정.

import (
	"go/ast"
	"sort"
	"strings"
	"testing"
)

// TestA241BuyLimitIsReachedFromOneHandlerOnly: BuyLimit.Submit 을 부르는 자리는 handleBuyConfirm 하나뿐이고,
// 그 처리기는 /buy-check/confirm 한 route 에만 CSRF 게이트 뒤로 등록됨.
func TestA241BuyLimitIsReachedFromOneHandlerOnly(t *testing.T) {
	var sites []string
	for name, file := range parsedPackage(t) {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if ok && sel.Sel.Name == "Submit" {
					if inner, ok := sel.X.(*ast.SelectorExpr); ok && inner.Sel.Name == "BuyLimit" {
						sites = append(sites, name+":"+fn.Name.Name)
					}
				}
				return true
			})
		}
	}
	if len(sites) != 1 || sites[0] != "a241_buy_order.go:handleBuyConfirm" {
		t.Fatalf("BuyLimit.Submit 을 부르는 자리 = %v, want [a241_buy_order.go:handleBuyConfirm]", sites)
	}

	var orderRoutes []string
	for _, r := range registeredRoutes(t) {
		if strings.Contains(strings.ToLower(r.Path), "buy") {
			orderRoutes = append(orderRoutes, r.Path)
			switch r.Path {
			case "/buy-check":
				if !r.ReadOnly || r.CSRFGated {
					t.Errorf("/buy-check 는 읽기 전용 GET 이어야 함: %+v", r)
				}
			case "/buy-check/preview", "/buy-check/confirm":
				if !r.CSRFGated || !r.Session {
					t.Errorf("%s 는 세션 · CSRF 게이트 뒤여야 함: %+v", r.Path, r)
				}
			default:
				t.Errorf("「buy」 를 이름에 가진 route %s 가 더 있음 — 주문 route 는 확인 · 확정 둘뿐", r.Path)
			}
		}
	}
	sort.Strings(orderRoutes)
	if strings.Join(orderRoutes, ",") != "/buy-check,/buy-check/confirm,/buy-check/preview" {
		t.Fatalf("buy route = %v", orderRoutes)
	}
}

// TestA241DeskTicketCarriesNoSideOrOrderType: 발주 요청 타입에 방향 · 주문 종류 칸이 없음 — 매도 · 시장가를 표현할 수 없음.
func TestA241DeskTicketCarriesNoSideOrOrderType(t *testing.T) {
	declared := packageTypes(parsedPackage(t))
	st, ok := declared["DeskTicket"].(*ast.StructType)
	if !ok {
		t.Fatal("DeskTicket 이 구조체가 아님")
	}
	var fields []string
	for _, f := range st.Fields.List {
		for _, n := range f.Names {
			fields = append(fields, n.Name)
		}
	}
	if got := strings.Join(fields, ","); got != "Market,Symbol,Shares,Price,Key" {
		t.Fatalf("DeskTicket 칸 = %s, want Market,Symbol,Shares,Price,Key", got)
	}
}

// TestA241BuyRouteExceptionIsExact: 계좌 동사 예외는 두 경로 byte 단위 · 「buy」 한 낱말 · CSRF 안에서만 — 넓어지면 걸림.
func TestA241BuyRouteExceptionIsExact(t *testing.T) {
	ok := []route{
		{Path: "/buy-check/preview", CSRFGated: true},
		{Path: "/buy-check/confirm", CSRFGated: true},
	}
	for _, r := range ok {
		if f := routeFindings(r); len(f) != 0 {
			t.Errorf("%s: 예외가 서지 않음 %v", r.Path, f)
		}
	}
	bad := []route{
		{Path: "/buy-check/confirm", CSRFGated: false},
		{Path: "/buy-check/confirm/", CSRFGated: true},
		{Path: "/Buy-check/confirm", CSRFGated: true},
		{Path: "/buy-check/sell", CSRFGated: true},
		{Path: "/buy-check/cancel", CSRFGated: true},
		{Path: "/buy-check/order", CSRFGated: true},
		{Path: "/buy-now", CSRFGated: true},
	}
	for _, r := range bad {
		// 첫 고리(계좌 동사)가 스스로 걸어야 함 — 둘째 고리(상태 변경 목록 밖 행위 동사)에 기대지 않게(변이 X54).
		found := false
		for _, f := range routeFindings(r) {
			found = found || strings.Contains(f, "this console has no route that touches the account")
		}
		if !found {
			t.Errorf("%s (CSRF %v): 계좌 동사 예외가 넓어짐 — 첫 고리에서 걸려야 함", r.Path, r.CSRFGated)
		}
	}
}
