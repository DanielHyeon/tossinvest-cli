package main

// r1c_report_head_test.go 는 로트 C 의 리포트 문구 시험임(사람 회신 2026-12-15 D10 121 — 「리포트 머리 「4·8주」 고정 글자 → 두 report 키로 문구를 만들고,
// 값을 바꾸면 문구가 따라오는 시험 한 줄」). 문구 함수(signalReturnsHead — 두 주 수를 인자로)와, 그 함수를 부르는 자리가 두 report 키를 읽음을 따로 고정함.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestR1cSignalReturnsHeadFollowsWeeks 는 문구가 두 주 수를 따라옴을 고정함. 기대 글자는 손으로 적음(코드에서 읽지 않음):
// (4, 8) 은 로트 C 전 고정 문구와 바이트 같음(골든 0줄의 까닭) · (5, 9) 는 「5·9주」 · 달력 7 × 주 = 「35·63일」 · 표 머리 「| 5주 | 9주 |」.
func TestR1cSignalReturnsHeadFollowsWeeks(t *testing.T) {
	for _, c := range []struct {
		first, second int
		want          string
	}{
		{4, 8, "\n## 신호 단위 4·8주 수익(진입가 대비, 달력 28·56일 뒤 그날 이하 마지막 종가)\n\n| 계좌 | 시장 | 종목 | 진입일 | 진입가 | 4주 | 8주 |\n|---|---|---|---|---|---|---|\n"},
		{5, 9, "\n## 신호 단위 5·9주 수익(진입가 대비, 달력 35·63일 뒤 그날 이하 마지막 종가)\n\n| 계좌 | 시장 | 종목 | 진입일 | 진입가 | 5주 | 9주 |\n|---|---|---|---|---|---|---|\n"},
	} {
		if got := signalReturnsHead(c.first, c.second); got != c.want {
			t.Errorf("signalReturnsHead(%d, %d) = %q, want %q", c.first, c.second, got, c.want)
		}
	}
}

// TestR1cSignalReturnsHeadReadsReportKeys 는 signalReturns 가 문구 함수를 한 번 부르고 그 인자가 두 report 키 선언
// (reportSignalReturnsFirstWeeks · reportSignalReturnsSecondWeeks — 이 순서)임을 AST 로 고정함 — 부르는 자리에 숫자를 적으면 상수를 바꿔도 문구가 안 따라옴
// (행동 시험은 상수를 바꿀 수 없어 그 자리를 못 봄).
func TestR1cSignalReturnsHeadReadsReportKeys(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(officialToolDir(t), "report.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "signalReturns" {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := c.Fun.(*ast.Ident); !ok || id.Name != "signalReturnsHead" {
				return true
			}
			var args []string
			for _, a := range c.Args {
				if ai, ok := a.(*ast.Ident); ok {
					args = append(args, ai.Name)
				} else {
					args = append(args, "<식>")
				}
			}
			calls = append(calls, args)
			return true
		})
	}
	if len(calls) != 1 || len(calls[0]) != 2 || calls[0][0] != "reportSignalReturnsFirstWeeks" || calls[0][1] != "reportSignalReturnsSecondWeeks" {
		t.Errorf("signalReturns 의 signalReturnsHead 호출 %v, want 한 번 (reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks)", calls)
	}
}
