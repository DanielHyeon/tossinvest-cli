package engine

// a225 — 상한 자리 · 열 조건 · 자리 순서를 직접 잼(design 시험 5 · 6 · 14, 변이 M1~M3 · M8 · M10 · M16~M18 · M23).

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

var (
	a225Stop       = exitpolicy.Proposal{Action: exitpolicy.ActionBaselineBreach}
	a225LadderStop = exitpolicy.Proposal{Action: exitpolicy.ActionLadderStop}
	a225TakeProfit = exitpolicy.Proposal{Action: exitpolicy.ActionLadderTakeProfit}
)

// 시험 5(M1 · M2 · M3): 열 조건은 보호 손절 ∧ 확정 거절 ∧ dispatch_rejected_by_broker 뿐.
func TestA225TheQueueOpensOnlyOnAProtectiveDispatchRejection(t *testing.T) {
	rejected := execgw.Outcome{State: journal.StateFailedConfirmed, Reason: execgw.ReasonCode(journal.ReasonDispatchRejected)}
	for name, tc := range map[string]struct {
		p    exitpolicy.Proposal
		out  execgw.Outcome
		want bool
	}{
		"stop refused by the broker":        {a225Stop, rejected, true},
		"ladder stop refused by the broker": {a225LadderStop, rejected, true},
		"take profit refused by the broker": {a225TakeProfit, rejected, false},
		"stop refused for an opposite order": {a225Stop, execgw.Outcome{State: journal.StateFailedConfirmed,
			Reason: execgw.ReasonOppositePendingOrder}, false},
		"stop refused for auth": {a225Stop, execgw.Outcome{State: journal.StateFailedConfirmed,
			Reason: execgw.ReasonBrokerAuthRejected}, false},
		"stop refused for consent": {a225Stop, execgw.Outcome{State: journal.StateFailedConfirmed,
			Reason: execgw.ReasonFXConsentRequired}, false},
		"stop refused for funding": {a225Stop, execgw.Outcome{State: journal.StateFailedConfirmed,
			Reason: execgw.ReasonFundingRequired}, false},
		"stop not dispatched with that reason": {a225Stop, execgw.Outcome{State: journal.StateNotDispatched,
			Reason: execgw.ReasonCode(journal.ReasonDispatchRejected)}, false},
		"stop in doubt": {a225Stop, execgw.Outcome{State: journal.StateInDoubt,
			Reason: execgw.ReasonCode(journal.ReasonDispatchRejected)}, false},
	} {
		if got := sellableCapOpens(tc.p, tc.out); got != tc.want {
			t.Errorf("%s: opens = %v, want %v", name, got, tc.want)
		}
	}
}

func a225Observer(now time.Time, mem sellableMemory) (*ExitObserver, managed) {
	o := &ExitObserver{clk: clock.NewFake(now), sellableMemo: map[string]sellableMemory{mem.item.positionID: mem}}
	m := managed{position: journal.Position{ID: mem.item.positionID, InstanceSeq: mem.item.instanceSeq, Market: "kr", Symbol: "005930"}}
	return o, m
}

var a225Now = time.Date(2026, 3, 30, 1, 0, 0, 0, time.UTC)

func a225Mem(quantity string, requestedAt time.Time) sellableMemory {
	return sellableMemory{item: externalBuyItem{positionID: "p-1", instanceSeq: 2, market: "kr", symbol: "005930"},
		quantity: quantity, requestedAt: requestedAt}
}

// 시험 6(M10): 기억은 한 번만 — 같은 포지션의 둘째 제출은 판정 수량(a221 재판정이 같은 주기에 다시 submit 에 닿는 경우).
func TestA225TheCapUsesTheMemoryOnce(t *testing.T) {
	o, m := a225Observer(a225Now, a225Mem("6", a225Now))
	if q, capped := o.capAtSellable(m, a225Stop, "10", false, false); q != "6" || !capped {
		t.Fatalf("first submit = %s capped=%v, want 6 capped", q, capped)
	}
	if q, capped := o.capAtSellable(m, a225Stop, "10", false, false); q != "10" || capped {
		t.Fatalf("second submit = %s capped=%v, want the judged 10", q, capped)
	}
}

// 시험 14(r2 P3-8 · M3): 익절 제출도 기억을 소비하되 상한은 걸지 않음.
func TestA225ATakeProfitConsumesTheMemoryButIsNotCapped(t *testing.T) {
	o, m := a225Observer(a225Now, a225Mem("6", a225Now))
	if q, capped := o.capAtSellable(m, a225TakeProfit, "10", false, false); q != "10" || capped {
		t.Fatalf("take profit = %s capped=%v, want 10 uncapped", q, capped)
	}
	if _, ok := o.sellableMemo["p-1"]; ok {
		t.Fatal("the take-profit submit left the memory for a later stop")
	}
}

// M8 · M23 · M7 · M4 단위: 다른 세대 · 확정 하한 적용 · 10 초 초과 · 판정 수량 이상이면 판정 수량, 그리고 기억은 지워짐.
func TestA225TheCapKeepsTheJudgedQuantityOutsideItsRule(t *testing.T) {
	for name, tc := range map[string]struct {
		mem          sellableMemory
		seq          int64
		floorApplies bool
		quantity     string
	}{
		"another generation":          {a225Mem("6", a225Now), 3, false, "10"},
		"the confirmed floor applies": {a225Mem("6", a225Now), 2, true, "10"},
		"older than ten seconds":      {a225Mem("6", a225Now.Add(-10*time.Second-time.Nanosecond)), 2, false, "10"},
		"sellable equals judged":      {a225Mem("10", a225Now), 2, false, "10"},
		"sellable above judged":       {a225Mem("15", a225Now), 2, false, "10"},
	} {
		o, m := a225Observer(a225Now, tc.mem)
		m.position.InstanceSeq = tc.seq
		if q, capped := o.capAtSellable(m, a225Stop, tc.quantity, false, tc.floorApplies); q != tc.quantity || capped {
			t.Errorf("%s: submit = %s capped=%v, want %s uncapped", name, q, capped, tc.quantity)
		}
		if _, ok := o.sellableMemo["p-1"]; ok {
			t.Errorf("%s: the memory survived the submit", name)
		}
	}
	// 기존 capped(확정 하한 부분 캡)는 a225 가 지우지 않음.
	o, m := a225Observer(a225Now, a225Mem("6", a225Now))
	if q, capped := o.capAtSellable(m, a225Stop, "8", true, true); q != "8" || !capped {
		t.Fatalf("floor-capped submit = %s capped=%v, want 8 capped as the floor left it", q, capped)
	}
}

// --- 자리 순서(구조 핀) ---------------------------------------------------------------

func a225Function(t *testing.T, file, name string) (*token.FileSet, *ast.FuncDecl) {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, filepath.Join(filepath.Dir(here), file), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range parsed.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == name {
			return fset, fn
		}
	}
	t.Fatalf("%s not found in %s", name, file)
	return nil, nil
}

// a225Calls 는 함수 본문에서 이름별 호출 위치를 모음(같은 이름은 등장 순서대로).
func a225Calls(body ast.Node) map[string][]token.Pos {
	at := map[string][]token.Pos{}
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			name := a087CallName(call)
			at[name] = append(at[name], call.Pos())
		}
		return true
	})
	return at
}

// M16: 상한은 applyFloor 뒤 · 주문 줄 · Guardian 발행 앞 한 자리(D6) — Guardian 결정 수량 = Place 수량.
func TestA225TheCapSitsAfterTheFloorAndBeforeTheGuardian(t *testing.T) {
	fset, submit := a225Function(t, "exitloop.go", "submit")
	at := a225Calls(submit.Body)
	if len(at["capAtSellable"]) != 1 || len(at["applyFloor"]) != 1 || len(at["IssueReduction"]) != 1 {
		t.Fatalf("calls: capAtSellable=%d applyFloor=%d IssueReduction=%d, want one each",
			len(at["capAtSellable"]), len(at["applyFloor"]), len(at["IssueReduction"]))
	}
	capAt := at["capAtSellable"][0]
	lines := at["exitOrderLineFor"]
	if !(at["applyFloor"][0] < capAt && capAt < lines[len(lines)-1] && capAt < at["IssueReduction"][0]) {
		t.Fatalf("applyFloor=%s cap=%s line=%s guardian=%s; the cap goes after the floor and before the order line and the Guardian",
			fset.Position(at["applyFloor"][0]), fset.Position(capAt), fset.Position(lines[len(lines)-1]), fset.Position(at["IssueReduction"][0]))
	}
	if len(at["noteSellableRefusal"]) != 1 || len(at["sellableCapOpens"]) != 1 || at["noteSellableRefusal"][0] < at["Place"][0] {
		t.Fatalf("the queue is filled once, after Place, behind sellableCapOpens")
	}
}

// M14 · M17: a197 판독 신호는 a197 호출 앞에서 읽고, a225 단계는 a197 뒤 · 로거 조기 반환 앞.
func TestA225TheStageRunsAfterA197AndBeforeTheLoggerReturn(t *testing.T) {
	fset, end := a225Function(t, "exit_order_log.go", "endExitOrderCycle")
	at := a225Calls(end.Body)
	if len(at["runExternalBuyStage"]) != 1 || len(at["runSellableStage"]) != 1 {
		t.Fatalf("calls: a197=%d a225=%d, want one each", len(at["runExternalBuyStage"]), len(at["runSellableStage"]))
	}
	var queueRead, earlyReturn token.Pos
	ast.Inspect(end.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr:
			if a087CallName(n) == "len" && len(n.Args) == 1 && a087SelectorIs(n.Args[0], "o", "externalBuyQueue") && queueRead == token.NoPos {
				queueRead = n.Pos()
			}
		case *ast.IfStmt:
			if earlyReturn == token.NoPos {
				earlyReturn = n.Pos()
			}
		}
		return true
	})
	a197, a225 := at["runExternalBuyStage"][0], at["runSellableStage"][0]
	if queueRead == token.NoPos || !(queueRead < a197 && a197 < a225 && a225 < earlyReturn) {
		t.Fatalf("queue read=%s a197=%s a225=%s early return=%s; want queue read < a197 < a225 < the logger return",
			fset.Position(queueRead), fset.Position(a197), fset.Position(a225), fset.Position(earlyReturn))
	}
}

// M18 · M19: 판독기는 retrier 의 Query 안에서만 불리고(기록 전용 exit retrier — a092 k3 과 같은 모양), 시한 ctx 를 씀.
func TestA225TheReadGoesThroughTheRetrierUnderADeadline(t *testing.T) {
	fset, read := a225Function(t, "a225_sellable_cap.go", "readSellable")
	var query *ast.CallExpr
	deadline := false
	outside := 0
	ast.Inspect(read.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch a087CallName(call) {
		case "Query":
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				if inner, ok := sel.X.(*ast.SelectorExpr); ok && inner.Sel.Name == "Retrier" {
					query = call
				}
			}
		case "WithTimeout":
			if len(call.Args) == 2 && a087SelectorIs(call.Args[1], "sellableReadTimeout", "") {
				deadline = true
			}
		case "SellableQuantity":
			if query == nil || call.Pos() < query.Pos() || call.Pos() > query.End() {
				outside++
			}
		}
		return true
	})
	if query == nil || !deadline || outside != 0 {
		t.Fatalf("%s: Retrier.Query=%v deadline=%v reads outside the retrier=%d", fset.Position(read.Pos()), query != nil, deadline, outside)
	}
	if sellableReadTimeout != 1500*time.Millisecond {
		t.Fatalf("sellableReadTimeout = %s, want 1.5 s (design D2 safety condition)", sellableReadTimeout)
	}
}
