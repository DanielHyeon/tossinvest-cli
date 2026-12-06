package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"
)

const form4AsOf = "2026-12-07" // 30일 창 = 2026-11-08 ~ 2026-12-07

func form4Tx(id, code, date string, officer, director, tenPct bool) Form4Transaction {
	return Form4Transaction{ReporterID: id, Code: code, Date: date, IsOfficer: officer, IsDirector: director, IsTenPercentOwner: tenPct, AccessionNumber: id + "-" + date}
}

// form4Two 는 창 안에서 P 로 산 서로 다른 임원·이사 둘임. 셋째 거래 하나로 3명 경계를 민다.
func form4Two() []Form4Transaction {
	return []Form4Transaction{
		form4Tx("0001", "P", "2026-12-01", true, false, false),
		form4Tx("0002", "P", "2026-11-20", false, true, false),
	}
}

func TestForm4ClusterTable(t *testing.T) {
	cases := []struct {
		name  string
		third Form4Transaction
		want  bool
	}{
		{"third officer", form4Tx("0003", "P", "2026-12-07", true, false, false), true},
		{"same reporter again", form4Tx("0001", "P", "2026-12-02", true, false, false), false},
		{"code A", form4Tx("0003", "A", "2026-12-01", true, false, false), false},
		{"code M", form4Tx("0003", "M", "2026-12-01", true, false, false), false},
		{"code F", form4Tx("0003", "F", "2026-12-01", true, false, false), false},
		{"code S", form4Tx("0003", "S", "2026-12-01", true, false, false), false},
		{"lowercase p", form4Tx("0003", "p", "2026-12-01", true, false, false), false},
		{"ten percent owner only", form4Tx("0003", "P", "2026-12-01", false, false, true), false},
		{"ten percent owner and director", form4Tx("0003", "P", "2026-12-01", false, true, true), true},
		{"no relationship", form4Tx("0003", "P", "2026-12-01", false, false, false), false},
		{"day 30 (window start)", form4Tx("0003", "P", "2026-11-08", false, true, false), true},
		{"day 31", form4Tx("0003", "P", "2026-11-07", false, true, false), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := Form4Input{Symbol: "AAPL", Responded: true, Transactions: append(form4Two(), c.third)}
			r, err := Form4Cluster(in, form4AsOf)
			if err != nil {
				t.Fatal(err)
			}
			if r.Status != Form4StatusOK || r.Cluster == nil || *r.Cluster != c.want || r.WindowStart != "2026-11-08" || r.WindowEnd != form4AsOf {
				t.Fatalf("result = %+v, want cluster %v", r, c.want)
			}
		})
	}
	// 센 보고자는 정렬해 남김.
	in := Form4Input{Symbol: "AAPL", Responded: true, Transactions: append([]Form4Transaction{form4Tx("0009", "P", "2026-12-01", true, false, false)}, form4Two()...)}
	r, err := Form4Cluster(in, form4AsOf)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Reporters, []string{"0001", "0002", "0009"}) {
		t.Fatalf("reporters = %v", r.Reporters)
	}
}

func TestForm4UnavailableIsNotZero(t *testing.T) {
	r, err := Form4Cluster(Form4Input{Symbol: "AAPL", Responded: false, Transactions: append(form4Two(), form4Tx("0003", "P", "2026-12-01", true, false, false))}, form4AsOf)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != Form4StatusUnavailable || r.Reason != Form4ReasonNoResponse || r.Cluster != nil || r.Reporters != nil {
		t.Fatalf("result = %+v", r)
	}
	r, err = Form4Cluster(Form4Input{Symbol: "AAPL", Responded: true}, form4AsOf)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != Form4StatusOK || r.Cluster == nil || *r.Cluster {
		t.Fatalf("empty responded = %+v, want ok/false", r)
	}
}

func TestForm4RejectsBadInput(t *testing.T) {
	cases := map[string]func(in *Form4Input) string{
		"future date":    func(in *Form4Input) string { in.Transactions[0].Date = "2026-12-08"; return form4AsOf },
		"empty reporter": func(in *Form4Input) string { in.Transactions[0].ReporterID = ""; return form4AsOf },
		"bad date":       func(in *Form4Input) string { in.Transactions[0].Date = "12/01/2026"; return form4AsOf },
		"bad as-of":      func(in *Form4Input) string { return "2026-12-7" },
	}
	for name, edit := range cases {
		in := Form4Input{Symbol: "AAPL", Responded: true, Transactions: form4Two()}
		asOf := edit(&in)
		if _, err := Form4Cluster(in, asOf); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestForm4NotInDecisionInputs 는 Form 4 플래그가 채점·필터·적정가·실적 구간 함수에 들어갈 길이 없음을 구조로 고정함.
// (플래그 켬/끔 결정 바이트 동일 시험은 통합 로트 몫.)
func TestForm4NotInDecisionInputs(t *testing.T) {
	decision := []any{ValEvaluate, ValFairValue, ValDecide, FinEvaluate, ScoreEvaluate, EarnEstimate, EarnNotHeldReason}
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type, string)
	walk = func(ty reflect.Type, path string) {
		if seen[ty] {
			return
		}
		seen[ty] = true
		if strings.HasPrefix(strings.ToLower(ty.Name()), "form4") {
			t.Errorf("%s reaches Form 4 type %s", path, ty)
		}
		switch ty.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
			if ty.Kind() == reflect.Map {
				walk(ty.Key(), path+"[key]")
			}
			walk(ty.Elem(), path+"[]")
		case reflect.Struct:
			for i := 0; i < ty.NumField(); i++ {
				f := ty.Field(i)
				if strings.Contains(strings.ToLower(f.Name), "form4") || strings.Contains(strings.ToLower(f.Name), "insider") {
					t.Errorf("%s.%s looks like a Form 4 field", path, f.Name)
				}
				walk(f.Type, path+"."+f.Name)
			}
		case reflect.Func:
			for i := 0; i < ty.NumIn(); i++ {
				walk(ty.In(i), path+".in")
			}
		}
	}
	for _, fn := range decision {
		walk(reflect.TypeOf(fn), reflect.TypeOf(fn).String())
	}

	// 판정 파일 본문도 Form 4 식별자를 부르지 않음.
	fset := token.NewFileSet()
	for _, file := range []string{"valuation.go", "finfilter.go", "score.go", "earnings.go"} {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(strings.ToLower(id.Name), "form4") {
				t.Errorf("%s: references %s", fset.Position(id.Pos()), id.Name)
			}
			return true
		})
	}
}
