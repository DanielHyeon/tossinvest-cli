package main

// r1c2_bottom_window_test.go 는 로트 C2 의 주봉 바닥 창 시험임(사람 회신 2026-12-15 「weeklyBottom의 5도 C2에서 창 − 1로」):
// 앞 창의 시작과 입력 검증의 위 경계가 같은 식 하나(bottomWeeksAfterOldest = 창 − 1)를 읽음을 창 6 · 7 · 8 에서 행동으로, 배선은 AST 로 고정함.
// 까닭: 앞 창 시작이 숫자 5 로 따로 적혀 있으면 창을 올리는 날 검사는 통과하고 자르는 범위만 옛 값으로 남음(창 7 에서 뒤에서 여섯째 주를 안 봄 · 최근 주 6 에서 panic).
// 기대값은 손 셈(코드에서 읽어 비교하지 않음), 주봉 저가는 지어낸 값(r1m2aWeeks — 주마다 저가 하나, 2027-01-04 부터).

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// r1c2Lows 는 주봉 저가 n 개를 base 로 채우고 set 의 자리만 바꾼 것임(키 k = 뒤에서 k 번째 주, 1 이 마지막 주).
func r1c2Lows(n int, base int64, set map[int]int64) []int64 {
	out := make([]int64, n)
	for i := range out {
		out[i] = base
	}
	for k, v := range set {
		out[n-k] = v
	}
	return out
}

// r1c2Bottom 은 weeklyBottomOf 를 부르고 panic 을 잡아 실패로 돌림(창 · 최근 주를 문구에 실음).
func r1c2Bottom(t *testing.T, lows []int64, window, recent int) (got bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("창 %d · 최근 주 %d · 주봉 %d: panic %v", window, recent, len(lows), r)
		}
	}()
	return weeklyBottomOf(r1m2aWeeks(t, lows...), window, recent)
}

// TestR1c2BottomRecentIsWindowMinusOne 은 최근 주 = 창 − 1(검사가 받는 가장 큰 값)에서 panic 없이 바닥 창이 맞게 잡힘을 창 6 · 7 · 8 에서 고정함.
// 앞 창은 비고(시작 = 끝 = 뒤에서 창 − 1 번째) 기준은 창 안 맨 앞 주(뒤에서 창 번째) 하나:
// ⓐ 그 주 900 · 최근 주들 950 → 950 ≥ 900 참 / ⓑ 최근 첫 주(뒤에서 창 − 1 번째) 899 → 거짓 / ⓒ 최근 마지막 주 899 → 거짓 /
// ⓓ 주봉 창 + 1 개 — 창 밖 첫 주(뒤에서 창 + 1 번째) 800 · 창 안 맨 앞 주 1000 · 최근 950 → 기준 1000 이라 거짓(창 밖이 들면 기준 800 → 참).
func TestR1c2BottomRecentIsWindowMinusOne(t *testing.T) {
	for _, window := range []int{6, 7, 8} {
		recent := window - 1
		for _, c := range []struct {
			name string
			lows []int64
			want bool
		}{
			{"ⓐ 맨 앞 주가 기준 · 최근 위", r1c2Lows(window, 950, map[int]int64{window: 900}), true},
			{"ⓑ 최근 첫 주가 기준 아래", r1c2Lows(window, 950, map[int]int64{window: 900, window - 1: 899}), false},
			{"ⓒ 최근 마지막 주가 기준 아래", r1c2Lows(window, 950, map[int]int64{window: 900, 1: 899}), false},
			{"ⓓ 창 밖 첫 주는 기준 밖", r1c2Lows(window+1, 950, map[int]int64{window + 1: 800, window: 1000}), false},
		} {
			t.Run(fmt.Sprintf("창%d/%s", window, c.name), func(t *testing.T) {
				if got := r1c2Bottom(t, c.lows, window, recent); got != c.want {
					t.Errorf("창 %d · 최근 주 %d · 저가 %v: %v, want %v", window, recent, c.lows, got, c.want)
				}
			})
		}
	}
}

// TestR1c2BottomPriorStartFollowsWindow 는 최근 주 2 에서 앞 창의 시작(뒤에서 창 − 1 번째 — 식이 정하는 자리)과 끝(뒤에서 셋째)을 창 6 · 7 · 8 에서 따로 고정함.
// 바탕 1000 · 최근 두 주 950: ⓐ 시작 주만 900 → 기준 900 이라 참(시작을 한 칸 뒤로 옮기거나 숫자 5 로 두면 창 7 · 8 에서 그 주를 안 봐 기준 1000 → 거짓) /
// ⓑ 끝 주(뒤에서 셋째)만 900 → 참 / ⓒ 앞 창이 다 1000 → 950 < 1000 거짓(늘 참을 내는 함수를 막는 대조).
func TestR1c2BottomPriorStartFollowsWindow(t *testing.T) {
	for _, window := range []int{6, 7, 8} {
		for _, c := range []struct {
			name string
			lows []int64
			want bool
		}{
			{"ⓐ 앞 창 시작 주가 기준", r1c2Lows(window, 1000, map[int]int64{window - 1: 900, 2: 950, 1: 950}), true},
			{"ⓑ 앞 창 끝 주가 기준", r1c2Lows(window, 1000, map[int]int64{3: 900, 2: 950, 1: 950}), true},
			{"ⓒ 앞 창이 다 위", r1c2Lows(window, 1000, map[int]int64{2: 950, 1: 950}), false},
		} {
			t.Run(fmt.Sprintf("창%d/%s", window, c.name), func(t *testing.T) {
				if got := r1c2Bottom(t, c.lows, window, 2); got != c.want {
					t.Errorf("창 %d · 최근 주 2 · 저가 %v: %v, want %v", window, c.lows, got, c.want)
				}
			})
		}
	}
}

// TestR1c2BottomCheckAtWindowEdges 는 입력 검증이 창 6 · 7 · 8 에서 최근 주 = 창 을 한 줄 오류로 거절하고 창 − 1 은 받음을 고정함(문구는 손으로 적음).
func TestR1c2BottomCheckAtWindowEdges(t *testing.T) {
	for _, c := range []struct {
		window int
		want   string
	}{
		{6, "a233: rule.laneB.reentry.bottom.recent_weeks = 6 out of range — allowed 2 ~ 5 (rule.laneB.reentry.bottom_weeks 6 − 1)"},
		{7, "a233: rule.laneB.reentry.bottom.recent_weeks = 7 out of range — allowed 2 ~ 6 (rule.laneB.reentry.bottom_weeks 7 − 1)"},
		{8, "a233: rule.laneB.reentry.bottom.recent_weeks = 8 out of range — allowed 2 ~ 7 (rule.laneB.reentry.bottom_weeks 8 − 1)"},
	} {
		if err := checkBottomRecentWeeks(c.window, c.window); err == nil || err.Error() != c.want {
			t.Errorf("창 %d · 최근 주 %d: err %v, want %q", c.window, c.window, err, c.want)
		}
		if err := checkBottomRecentWeeks(c.window-1, c.window); err != nil {
			t.Errorf("창 %d · 최근 주 %d: %v, want 통과", c.window, c.window-1, err)
		}
	}
}

// TestR1c2BottomAcceptedNeverPanics 는 이 로트의 핵심 불변식 「검사가 받으면 panic 이 없다」 를 창 6 · 7 · 8 에서 고정함:
// 최근 주 0 ~ 창 + 1 가운데 검사가 받는 것은 2 ~ 창 − 1(손으로 적은 목록)이고, 그 값마다 주봉이 창 − 1 · 창 · 창 + 1 개일 때 weeklyBottomOf 가 panic 하지 않음.
// 그리고 검사가 거절하는 최근 주 = 창 은 실제로 앞 창을 자르는 범위가 뒤집히는 값임(주봉 창 개에서 panic) — 거절이 까닭 없는 것이 아님.
func TestR1c2BottomAcceptedNeverPanics(t *testing.T) {
	accepted := map[int]string{6: "[2 3 4 5]", 7: "[2 3 4 5 6]", 8: "[2 3 4 5 6 7]"}
	for _, window := range []int{6, 7, 8} {
		var ok []int
		for recent := 0; recent <= window+1; recent++ {
			if checkBottomRecentWeeks(recent, window) == nil {
				ok = append(ok, recent)
			}
		}
		if got := fmt.Sprint(ok); got != accepted[window] {
			t.Errorf("창 %d: 검사가 받는 최근 주 %s, want %s", window, got, accepted[window])
		}
		for _, recent := range ok {
			for _, n := range []int{window - 1, window, window + 1} {
				r1c2Bottom(t, r1c2Lows(n, 1000, nil), window, recent) // panic 이면 r1c2Bottom 이 창 · 최근 주 · 주봉 수를 실어 실패시킴
			}
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("창 %d · 최근 주 %d(거절되는 값) · 주봉 %d: panic 없음 — 거절 까닭(자르는 범위 뒤집힘)이 사라졌음", window, window, window)
				}
			}()
			weeklyBottomOf(r1m2aWeeks(t, r1c2Lows(window, 1000, nil)...), window, window)
		}()
	}
}

// TestR1c2BottomWindowWiring 은 「창 − 1」 이 식 하나에서만 나옴을 AST 로 고정함 — 지금 값(창 6)에서는 숫자 5 · window-1 을 따로 적어도 행동이 같아 행동 시험이 못 봄:
// ① weeklyBottom 본문 = return weeklyBottomOf(s, laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks) 한 줄(이 순서 — 숫자 6 · 2 아님),
// ② weeklyBottomOf 의 앞 창 시작(슬라이스 아래 끝) = len(w) - bottomWeeksAfterOldest(window) 이고 그 본문에 0 아닌 정수 리터럴이 없음,
// ③ checkBottomRecentWeeks 가 bottomWeeksAfterOldest(window) 를 한 번 불러 그 값으로 위 경계를 비교 · 문구를 만들고 window − 숫자 를 따로 적지 않음.
func TestR1c2BottomWindowWiring(t *testing.T) {
	funcs := map[string]*ast.FuncDecl{}
	for _, file := range []string{"laneb.go", "rules_check.go"} {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(officialToolDir(t), file), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
				funcs[file+":"+fd.Name.Name] = fd
			}
		}
	}
	isIdent := func(e ast.Expr, name string) bool { id, ok := e.(*ast.Ident); return ok && id.Name == name }
	// callsOf 는 본문 안의 bottomWeeksAfterOldest 호출 수 · 그 인자가 window 하나인지 · 0 아닌 정수 리터럴 수 · window − 무엇 꼴 수를 셈.
	callsOf := func(fd *ast.FuncDecl) (calls int, argsOK bool, ints, windowMinus int) {
		argsOK = true
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if isIdent(n.Fun, "bottomWeeksAfterOldest") {
					calls++
					argsOK = argsOK && len(n.Args) == 1 && isIdent(n.Args[0], "window")
				}
			case *ast.BasicLit:
				if n.Kind == token.INT && n.Value != "0" { // 0 은 Cmp 결과 비교(< 0)라 셈 밖 — 창 · 주 수 숫자만 셈
					ints++
				}
			case *ast.BinaryExpr:
				if n.Op == token.SUB && isIdent(n.X, "window") {
					windowMinus++
				}
			}
			return true
		})
		return
	}

	// ① weeklyBottom 한 줄.
	call := "<모양 다름>"
	if fd := funcs["laneb.go:weeklyBottom"]; fd == nil {
		call = "<없음>"
	} else if len(fd.Body.List) == 1 {
		if r, ok := fd.Body.List[0].(*ast.ReturnStmt); ok && len(r.Results) == 1 {
			if c, ok := r.Results[0].(*ast.CallExpr); ok && isIdent(c.Fun, "weeklyBottomOf") && len(c.Args) == 3 {
				a := make([]string, 3)
				for i, x := range c.Args {
					a[i] = fmt.Sprintf("%T", x)
					if id, ok := x.(*ast.Ident); ok {
						a[i] = id.Name
					}
				}
				call = fmt.Sprintf("weeklyBottomOf(%s, %s, %s)", a[0], a[1], a[2])
			}
		}
	}
	if want := "weeklyBottomOf(s, laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks)"; call != want {
		t.Errorf("weeklyBottom 본문 %s, want return %s 한 줄", call, want)
	}

	// ② weeklyBottomOf: 식 호출 하나가 슬라이스 아래 끝 len(w) - bottomWeeksAfterOldest(window) 에 있고 0 아닌 정수 리터럴 0.
	if fd := funcs["laneb.go:weeklyBottomOf"]; fd == nil {
		t.Error("weeklyBottomOf 없음")
	} else {
		calls, argsOK, ints, _ := callsOf(fd)
		low := 0
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if s, ok := n.(*ast.SliceExpr); ok {
				if b, ok := s.Low.(*ast.BinaryExpr); ok && b.Op == token.SUB {
					if c, ok := b.Y.(*ast.CallExpr); ok && isIdent(c.Fun, "bottomWeeksAfterOldest") {
						low++
					}
				}
			}
			return true
		})
		if calls != 1 || !argsOK || low != 1 || ints != 0 {
			t.Errorf("weeklyBottomOf: bottomWeeksAfterOldest 호출 %d(인자 window %v) · 슬라이스 아래 끝 자리 %d · 0 아닌 정수 리터럴 %d, want 1 · true · 1 · 0", calls, argsOK, low, ints)
		}
	}

	// ③ checkBottomRecentWeeks: 같은 식을 한 번 읽어 most 에 담고, 위 경계 비교가 바로 그 most 를 씀(recent > most) · 오류 문구도 most 를 실음 ·
	// window − 숫자 를 따로 적지 않음(자체 리뷰 적대 패스 지적 3 — 식을 부르기만 하고 비교는 recent >= window 로 따로 적으면 행동이 같아 못 봄).
	if fd := funcs["rules_check.go:checkBottomRecentWeeks"]; fd == nil {
		t.Error("checkBottomRecentWeeks 없음")
	} else {
		calls, argsOK, _, windowMinus := callsOf(fd)
		bound, upper, msg := 0, 0, 0
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				if len(n.Lhs) == 1 && len(n.Rhs) == 1 && isIdent(n.Lhs[0], "most") {
					if c, ok := n.Rhs[0].(*ast.CallExpr); ok && isIdent(c.Fun, "bottomWeeksAfterOldest") {
						bound++
					}
				}
			case *ast.BinaryExpr:
				if n.Op == token.GTR && isIdent(n.X, "recent") && isIdent(n.Y, "most") {
					upper++
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && isIdent(sel.X, "fmt") && sel.Sel.Name == "Errorf" {
					for _, a := range n.Args {
						if isIdent(a, "most") {
							msg++
						}
					}
				}
			}
			return true
		})
		if calls != 1 || !argsOK || windowMinus != 0 || bound != 1 || upper != 1 || msg != 1 {
			t.Errorf("checkBottomRecentWeeks: bottomWeeksAfterOldest 호출 %d(인자 window %v) · window − 무엇 %d · most := 식 %d · recent > most %d · 문구 인자 most %d, want 1 · true · 0 · 1 · 1 · 1",
				calls, argsOK, windowMinus, bound, upper, msg)
		}
	}
}
