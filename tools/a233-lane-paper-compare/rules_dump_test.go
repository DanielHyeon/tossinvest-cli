package main

// rules_dump_test.go 는 R1 규칙 파일 거울(rules/rules-<판>.json)의 시험임(사람 결정 D10 110, tasks 3.27).
// 표류 시험(TestRulesFileMatchesCode)이 R1 의 실제 산출물: 코드에서 다시 뽑은 바이트와 저장소 파일을 비교하고, 다르면 어긋난 키 이름과 두 값을 찍음.
// 나머지는 거울이 「코드에서 뽑은 것」 으로 남게 하는 울타리: 덤프 소스의 규칙 숫자 리터럴 0 · 12-09 키 이름 · 한 상수가 받치는 두 키 ·
// 비시험 코드가 파일을 읽지 않음(정본은 코드) · 리포트 문구 속 숫자와 상수의 일치.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// rulesFilePath 는 저장소의 거울 파일 경로임(도구 폴더 rules/ 아래, 판 이름).
func rulesFilePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(officialToolDir(t), "rules", "rules-"+rulesMirrorEdition+".json")
}

// readRulesFile 은 거울 파일을 읽음 — 없으면 「파일 없음」 으로 실패(건너뛰지 않음, 사람 원문 「건너뛰기 금지」).
func readRulesFile(t *testing.T) []byte {
	t.Helper()
	path := rulesFilePath(t)
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("파일 없음: %s — 도구 폴더에서 `go run . rules-dump > rules/%s` 로 만듦", path, filepath.Base(path))
	}
	if err != nil {
		t.Fatalf("파일 못 읽음: %s: %v", path, err)
	}
	return b
}

// rulesLeaves 는 JSON 을 잎 경로(배열 원소는 [i]) → 압축 JSON 값으로 폄 — 어긋난 키 이름과 두 값을 찍는 데 씀.
func rulesLeaves(b []byte) (map[string]string, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	out := map[string]string{}
	var walk func(p string, v any)
	walk = func(p string, v any) {
		switch x := v.(type) {
		case map[string]any:
			if len(x) == 0 {
				out[p] = "{}"
			}
			for k, e := range x {
				if p != "" {
					k = p + "." + k
				}
				walk(k, e)
			}
		case []any:
			if len(x) == 0 {
				out[p] = "[]"
			}
			for i, e := range x {
				walk(fmt.Sprintf("%s[%d]", p, i), e)
			}
		default:
			j, _ := json.Marshal(x)
			out[p] = string(j)
		}
	}
	walk("", v)
	return out, nil
}

// rulesDiffReport 는 파일과 코드의 어긋남을 잎마다 한 줄로 적음(한쪽에만 있는 키 포함). 잎이 다 같으면 바이트만 다른 것(순서 · 들여쓰기 · 끝 줄바꿈).
func rulesDiffReport(file, code []byte) []string {
	fl, err := rulesLeaves(file)
	if err != nil {
		return []string{"파일이 JSON 으로 안 읽힘: " + err.Error()}
	}
	cl, err := rulesLeaves(code)
	if err != nil {
		return []string{"코드 출력이 JSON 으로 안 읽힘: " + err.Error()}
	}
	keys := map[string]bool{}
	for k := range fl {
		keys[k] = true
	}
	for k := range cl {
		keys[k] = true
	}
	var out []string
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		f, inF := fl[k]
		c, inC := cl[k]
		switch {
		case !inC:
			out = append(out, fmt.Sprintf("%s: 파일에만 있음 — 파일 %s", k, f))
		case !inF:
			out = append(out, fmt.Sprintf("%s: 코드에만 있음 — 코드 %s", k, c))
		case f != c:
			out = append(out, fmt.Sprintf("%s: 파일 %s · 코드 %s", k, f, c))
		}
	}
	if len(out) == 0 {
		// 잎 값이 같아도 순서가 다르면 처음 어긋난 자리의 키 이름을 찍음(키 순서 바뀜).
		fo, ferr := rulesOrderedLeaves(file)
		co, cerr := rulesOrderedLeaves(code)
		if ferr == nil && cerr == nil {
			for i := 0; i < len(fo) && i < len(co); i++ {
				if fo[i] != co[i] {
					out = append(out, fmt.Sprintf("키 순서 어긋남 — %d 번째 잎: 파일 %s · 코드 %s", i+1, fo[i], co[i]))
					break
				}
			}
		}
	}
	if len(out) == 0 {
		i := 0
		for i < len(file) && i < len(code) && file[i] == code[i] {
			i++
		}
		out = append(out, fmt.Sprintf("잎 값은 같고 바이트만 다름(키 순서 · 들여쓰기 · 끝 줄바꿈) — 첫 다른 바이트 %d, 길이 파일 %d · 코드 %d", i, len(file), len(code)))
	}
	return out
}

// TestRulesFileMatchesCode 는 표류 시험임(사람 원문 「임시 파일로 다시 뽑아 rules/rules-2026-12-13.json 과 바이트 비교하고, 다르면 어긋난 키 이름과 두 값을
// 실패 메시지에 찍습니다 … 파일이 없으면 시험은 「파일 없음」 으로 실패」). 명령 경로(cli rules-dump)의 stdout 도 같은 바이트여야 함.
func TestRulesFileMatchesCode(t *testing.T) {
	want := readRulesFile(t)
	code, err := rulesMirror()
	if err != nil {
		t.Fatalf("rulesMirror: %v", err)
	}
	tmp := filepath.Join(t.TempDir(), filepath.Base(rulesFilePath(t)))
	if err := os.WriteFile(tmp, code, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("rules 파일이 코드와 어긋남(코드에서 다시 뽑거나 코드를 되돌림):\n%s", strings.Join(rulesDiffReport(want, got), "\n"))
	}
	var out, errb bytes.Buffer
	if rc := cli([]string{"rules-dump"}, &out, &errb); rc != 0 || !bytes.Equal(out.Bytes(), want) {
		t.Errorf("cli rules-dump rc %d err %q — stdout 이 파일과 같은 바이트: %v", rc, errb.String(), bytes.Equal(out.Bytes(), want))
	}
	// 인자를 받지 않음 — 무엇을 주든 사용법 오류(rc 2).
	for _, args := range [][]string{{"rules-dump", "--state", t.TempDir()}, {"rules-dump", "x"}} {
		out.Reset()
		errb.Reset()
		if rc := cli(args, &out, &errb); rc != 2 || out.Len() != 0 {
			t.Errorf("cli %v rc %d out %d 바이트, want rc 2 · 출력 0", args, rc, out.Len())
		}
	}
	// stdout 쓰기 실패는 rc 1 과 오류 한 줄 — 반쯤 쓴 거울을 성공으로 넘기지 않음.
	errb.Reset()
	if rc := cli([]string{"rules-dump"}, rulesFailWriter{}, &errb); rc != 1 || !strings.Contains(errb.String(), "rules-dump 쓰기 실패") {
		t.Errorf("쓰기 실패 rc %d err %q, want rc 1 · 오류 문구", rc, errb.String())
	}
}

// rulesFailWriter 는 늘 실패하는 stdout 임(rules-dump 의 쓰기 실패 갈래용).
type rulesFailWriter struct{}

func (rulesFailWriter) Write([]byte) (int, error) { return 0, errors.New("rules-dump 쓰기 실패") }

// rulesForbiddenCalls 는 덤프 소스에서 부르면 안 되는 「글자 → 수」 함수임 — 부르면 그 인자가 손으로 적은 규칙 숫자임.
var rulesForbiddenCalls = map[string]bool{"ratio": true, "mustRat": true, "mustATR": true, "parseDecimal": true, "parsePrice": true, "parseATR": true,
	"NewRat": true, "SetString": true, "SetFloat64": true, "SetFrac": true, "SetFrac64": true, "NewFloat": true, "NewInt": true}

// rulesDumpImports 는 덤프 소스가 쓸 수 있는 import 전부임 — 파일 · 네트워크 · 환경을 읽는 패키지(os · io/fs · embed · net …)가 없어야
// 덤프가 거울 파일을 읽어 자기 자신을 맞추는 일이 생기지 않음.
var rulesDumpImports = []string{"bytes", "encoding/json", "fmt", "math/big", "reflect", "strings", "time"}

// rulesDigitAllowed 는 덤프 글자 속 숫자 가운데 규칙 값이 아닌 것임 — 결정 참조(D10 nn · design Dn · v4) · 도구 이름 a233 · 날짜 ·
// 머리 키 「12-09」 · 시각 배치 15:04 · 분수 머리 「1/%d」 · 12-09 사본 키 이름 속 숫자(above20 · ma60 · hi52 …) · 0 이라는 사실(「내림이 0」).
// 이것을 지우고도 숫자가 남으면 손으로 적은 규칙 숫자임(예: 「ATR14」 의 14 는 atrWindow 에서 조립해야 함).
var rulesDigitAllowed = regexp.MustCompile(`D10 \d+|design D\d+|v4 |a233|\d{4}-\d{2}-\d{2}|12-09|15:04|1/%d|[A-Za-z_]*(?:above200|below200|above20|ma20|ma60|hi52)[A-Za-z_]*|내림이 0`)

// rulesMidPhrase 는 글자 속 숫자 가드의 식 글자 예외 하나임(사람 D10 118 B 「중간값 = (a + b) / 2 처럼 식을 글자로」 — ÷ 2 는 산술 항등).
// 예외는 rulesMidFormula 선언의 이 글자 그대로 한 곳뿐(넓은 정규식으로 풀지 않음 — rulesUnity 선례).
const rulesMidPhrase = "중간값 = (최고 + 최저) / 2"

// rulesKeyLits 는 덤프 소스의 「키 자리」 글자 리터럴임 — rulesObj{…} 의 원소(타입 생략 2칸 합성 리터럴)와 rulesKV{…} 의 첫 칸.
// 키 이름 속 숫자(ma60_days)는 이름이지 값이 아니라 글자 속 숫자 가드에서 이 자리만 구조적으로 뺌(R1m · D10 117 — 글자 목록으로 풀지 않음).
// 둘째 칸(값 자리)은 넣지 않음 — 값 자리는 지금대로 숫자 0.
func rulesKeyLits(n ast.Node) map[*ast.BasicLit]bool {
	keys := map[*ast.BasicLit]bool{}
	first := func(c *ast.CompositeLit) {
		if len(c.Elts) == 2 {
			if b, ok := c.Elts[0].(*ast.BasicLit); ok && b.Kind == token.STRING {
				keys[b] = true
			}
		}
	}
	ast.Inspect(n, func(n ast.Node) bool {
		c, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		switch id, _ := c.Type.(*ast.Ident); {
		case id != nil && id.Name == "rulesKV":
			first(c)
		case id != nil && id.Name == "rulesObj":
			for _, e := range c.Elts {
				if kv, ok := e.(*ast.CompositeLit); ok && kv.Type == nil {
					first(kv)
				}
			}
		}
		return true
	})
	return keys
}

// TestRulesKeyLitsOnlyKeyPosition 은 키 자리 예외가 값 자리로 번지지 않음을 지어낸 소스로 고정함 — 값 자리 글자(숫자 든 것)가 예외에 들면 실패.
func TestRulesKeyLitsOnlyKeyPosition(t *testing.T) {
	src := `package p
var a = rulesObj{{"ma60_days", "60일"}, {"outer", rulesObj{{"k1", "v2"}}}, {"k3", []string{"v4"}}}
var b = rulesKV{"k5", "v6"}
var c = []rulesKV{{"v7", "v8"}}
var d = rulesObj{{"x", "y", "z"}}
`
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for b := range rulesKeyLits(f) {
		got = append(got, b.Value)
	}
	sort.Strings(got)
	// []rulesKV{{…}} 의 원소 · 세 칸 원소는 키 자리가 아님(rulesObj 원소 · rulesKV 리터럴의 2칸 첫 칸만).
	if want := []string{`"k1"`, `"k3"`, `"k5"`, `"ma60_days"`, `"outer"`}; !slices.Equal(got, want) {
		t.Errorf("키 자리 리터럴 %q, want %q", got, want)
	}
}

// TestRulesDumpHasNoRuleLiterals 는 덤프 소스에 손으로 적은 규칙 숫자가 없음을 AST 로 고정함(사람 원문 「손으로 적은 숫자 0개」):
// 수 리터럴(INT · FLOAT · IMAG · CHAR) 0 — 예외는 단위원 rulesUnity 의 1 하나(그 이름의 참조도 하나), 「글자 → 수」 함수 호출 0,
// 글자 리터럴 속 숫자 0(rulesDigitAllowed 를 지운 뒤 — 키 자리(rulesKeyLits)와 식 글자 rulesMidFormula 의 rulesMidPhrase 한 곳은 뺌), json.Number 에 리터럴 0. 예외 자리는 rulesDiffs 의 row 호출 첫째(번호) ·
// 셋째(12-09 값 — 사람 허용 손 기록) 인자뿐이고, 넷째(지금)는 now 의 필드여야 함(손 값을 「지금」 에 못 적게).
func TestRulesDumpHasNoRuleLiterals(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(officialToolDir(t), "rules_dump.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, im := range f.Imports {
		if p, _ := strconv.Unquote(im.Path.Value); !slices.Contains(rulesDumpImports, p) {
			t.Errorf("rules_dump.go imports %q (허용 목록 밖 — 파일 · 환경을 읽는 패키지 금지)", p)
		}
	}
	// 예외 자리(rulesDiffs 의 row 호출 번호 · 12-09 인자)를 먼저 모음.
	type span struct{ from, to token.Pos }
	var exempt []span
	rows := 0
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "rulesDiffs" {
			ast.Inspect(fd, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "row" && len(c.Args) == 5 {
						rows++
						exempt = append(exempt, span{c.Args[0].Pos(), c.Args[0].End()}, span{c.Args[2].Pos(), c.Args[2].End()})
						if sel, ok := c.Args[3].(*ast.SelectorExpr); !ok || fmt.Sprint(sel.X) != "now" {
							t.Errorf("%s: row 의 「지금」 인자가 now 의 필드가 아님 — 손 값", fset.Position(c.Args[3].Pos()))
						}
					}
				}
				return true
			})
		}
	}
	if rows == 0 {
		t.Fatal("rulesDiffs 의 row 호출을 못 찾음 — 예외 자리를 못 정해 아무것도 안 잼")
	}
	inExempt := func(p token.Pos) bool {
		return slices.ContainsFunc(exempt, func(s span) bool { return s.from <= p && p < s.to })
	}
	keyLits := rulesKeyLits(f)
	unity, unityRefs, mid, midRefs := 0, 0, 0, 0
	for _, d := range f.Decls {
		spec := ""
		if gd, ok := d.(*ast.GenDecl); ok && len(gd.Specs) == 1 {
			if vs, ok := gd.Specs[0].(*ast.ValueSpec); ok && len(vs.Names) == 1 {
				spec = vs.Names[0].Name
			}
		}
		ast.Inspect(d, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BasicLit:
				switch {
				case inExempt(x.Pos()):
				case keyLits[x]:
				case x.Kind == token.STRING && spec == "rulesMidFormula" && x.Value == strconv.Quote(rulesMidPhrase):
					mid++
				case x.Kind == token.STRING:
					if s, _ := strconv.Unquote(x.Value); strings.ContainsAny(rulesDigitAllowed.ReplaceAllString(s, ""), "0123456789") {
						t.Errorf("%s: 글자 리터럴 %s 에 숫자 — 규칙 숫자는 기존 선언에서 조립함", fset.Position(x.Pos()), x.Value)
					}
				case x.Kind == token.INT && x.Value == "1" && spec == "rulesUnity":
					unity++
				default:
					t.Errorf("%s: 수 리터럴 %s — 값은 기존 선언에서 찍음", fset.Position(x.Pos()), x.Value)
				}
			case *ast.Ident:
				if x.Name == "rulesUnity" && spec != "rulesUnity" {
					unityRefs++
				}
				if x.Name == "rulesMidFormula" && spec != "rulesMidFormula" {
					midRefs++
				}
			case *ast.CallExpr:
				name := ""
				switch fn := x.Fun.(type) {
				case *ast.Ident:
					name = fn.Name
				case *ast.SelectorExpr:
					name = fn.Sel.Name
				}
				if rulesForbiddenCalls[name] {
					t.Errorf("%s: %s 호출 — 글자에서 수를 만들지 않고 기존 선언을 참조함", fset.Position(x.Pos()), name)
				}
				if name == "Number" && len(x.Args) == 1 && !inExempt(x.Pos()) {
					if _, lit := x.Args[0].(*ast.BasicLit); lit {
						t.Errorf("%s: json.Number 에 리터럴 — 손으로 적은 수", fset.Position(x.Pos()))
					}
				}
			}
			return true
		})
	}
	if unity != 1 || unityRefs != 1 {
		t.Errorf("단위원 rulesUnity: 리터럴 1 이 %d 번 · 참조 %d 번 — 예외는 정확히 하나씩(1 − legDiscount 한 곳)", unity, unityRefs)
	}
	if mid != 1 || midRefs != 1 {
		t.Errorf("식 글자 rulesMidFormula: 예외 글자 %d 번 · 참조 %d 번 — 예외는 정확히 하나씩(rule.laneB.chart.above_mid 한 곳)", mid, midRefs)
	}
}

// rules1209Leaves 는 12-09 사본(rules.json 판 2026-12-08 — 저장소 밖, 복사하지 않음)의 잎 경로 84개임(값 없이 이름만, 사본의 순서).
// 경로 규칙: 객체는 키로 내려감 · 객체 배열은 「[]」(원소 키의 합집합) · 스칼라 배열은 통째로 잎 하나.
var rules1209Leaves = []string{
	"version", "note", "atr.window", "atr.method", "atr.true_range", "atr.reference_price", "atr.rounding.KRW", "atr.rounding.USD",
	"atr.entry_atr.capture_at", "atr.entry_atr.reference_bar", "atr.entry_atr.store_field", "atr.entry_atr.recompute", "atr.entry_atr.missing",
	"atr.min_pct_of_price", "atr.min_pct_note", "atr.max_stop_pct_of_price", "atr.max_stop_note", "atr.where_floor_applies",
	"regime.index_by_account.KRW", "regime.index_by_account.USD", "regime.table[].above20", "regime.table[].above200", "regime.table[].regime",
	"regime.table[].max_exposure", "regime.evaluate_before_buy", "regime.rebalance_when_over", "laneA.entry.delay_after_open_minutes",
	"laneA.entry.require_above_ma20", "laneA.entry.volume_multiple_min", "laneA.entry.index_gap_halve_at", "laneA.entry.index_gap_block_at",
	"laneA.entry.stock_gap_halve_at", "laneA.stop_atr_mult", "laneA.stop_atr_source", "laneA.target_atr_mult", "laneA.target_atr_source",
	"laneA.target_use_nearer_of", "laneA.target_if_hi52_below_entry", "laneA.target_partial", "laneA.ma60_exit_volume_mult", "laneA.max_position_pct",
	"laneA.target_partial_rounding", "laneA.target_partial_unit", "laneA.target_partial_if_below_one_unit", "laneB.formula", "laneB.min_upside",
	"laneB.entry_discount", "laneB.tranches", "laneB.averaging.trigger_atr_mult", "laneB.averaging.trigger_basis", "laneB.averaging.qty_rule",
	"laneB.averaging.qty_min", "laneB.averaging.qty_unit", "laneB.averaging.max_tranches", "laneB.averaging.position_cap_pct",
	"laneB.averaging.atr_floor_pct", "laneB.sell_ladder.step_atr_mult", "laneB.sell_ladder.step_atr_source", "laneB.sell_ladder.basis",
	"laneB.sell_ladder.steps", "laneB.sell_ladder.fraction_per_step", "laneB.sell_ladder.min_share_accumulate", "laneB.sell_ladder.max_step",
	"laneB.sell_ladder.accumulator", "laneB.sell_ladder.step_cap_note", "laneB.sell_ladder.denominator", "laneB.stop_atr_mult", "laneB.stop_atr_source",
	"laneB.logic_stop", "priority", "unknown_data.fill_order_unknown", "unknown_data.missing_bars", "logicStopAuto.note",
	"logicStopAuto.require_evidence", "logicStopAuto.rules.audit_opinion.label", "logicStopAuto.rules.audit_opinion.bad_words",
	"logicStopAuto.rules.designation.label", "logicStopAuto.rules.designation.values", "logicStopAuto.rules.embezzlement.label",
	"logicStopAuto.rules.restatement.label", "logicStopAuto.rules.quarter.label", "logicStopAuto.rules.cb_issue.label",
	"logicStopAuto.rules.cb_issue.ratio_min", "logicStopAuto.not_automated.실적 추정 하향",
}

// rules1209Omitted 는 12-09 경로 가운데 거울에서 의도해 뺀 것과 그 사유임 — Go 에 그 규칙이 없음(넷), 또는 R1m 에서 쪼개거나 옮김(셋).
var rules1209Omitted = map[string]string{
	"atr.reference_price":                    "R1m 에서 둘로 쪼갬 → atr.tr_previous_close(previous_close) · atr.price_anchor(signal_close) — 한 키에 두 기준이 섞여 있었음(D10 116 「일곱 키」)",
	"atr.rounding.KRW":                       "R1m 에서 최상위 price.rounding.KRW 로 옮김 — atr. 아래면 ATR 을 반올림하는 것으로 읽힘(D10 116), 값은 같은 priceUnit",
	"atr.rounding.USD":                       "R1m 에서 최상위 price.rounding.USD 로 옮김(D10 116), 값은 같은 priceUnit",
	"logicStopAuto.rules.designation.label":  "관리종목 · 상장폐지는 Go 에 없음(D10 82 「넣지 않음」 — logicstop.go 머리 주석)",
	"logicStopAuto.rules.designation.values": "관리종목 · 상장폐지는 Go 에 없음(D10 82)",
	"logicStopAuto.rules.embezzlement.label": "횡령 · 배임은 Go 에 없음(D10 82)",
	"logicStopAuto.rules.restatement.label":  "재무제표 재작성은 Go 에 없음(D10 82)",
}

// rulesNewLeaves 는 12-09 에 없는 이름으로 더한 잎 전부임 — 머리 넷(사람 지정) + 아홉 곳을 사실대로 적는 데 필요한 것(D10 110)
// + R1m 의 쪼갬 · 옮김 · 레인 A 논리 손절 · 45행(D10 116 · 117).
var rulesNewLeaves = []string{
	"판", "상태", "근거", rulesDiffHead,
	"regime.국면이름.aggressive", "regime.국면이름.defensive", "regime.us_laneA_below200_cap", "regime.cap_excess_alert",
	"laneA.entry.entry_time_local.KR", "laneA.entry.entry_time_local.US", "priority_rule",
	// R1m(D10 116 · 117): 쪼갠 둘 · 옮긴 price · 레인 A 논리 손절(L1).
	"atr.tr_previous_close", "atr.price_anchor", "price.rounding.KRW", "price.rounding.USD", "laneA.logic_stop.targets", "laneA.logic_stop.inputs.KR",
	"laneA.logic_stop.inputs.US", "laneA.logic_stop.reasons.KR", "laneA.logic_stop.reasons.US", "laneA.logic_stop.not_judged.US",
	"laneA.logic_stop.on_reason", "laneA.logic_stop.unjudgeable", "laneA.logic_stop.on_unjudgeable", "laneA.logic_stop.unjudgeable_flag",
	"laneA.logic_stop.record", "laneA.logic_stop.stage_flag", "laneA.logic_stop.reentry_wait",
	// R1m: 「파일에 없던 숫자」 45행 — 이름표 다섯(rule · report · seed · format · record, 사람 표 D10 116 ③). 키 ↔ 선언은 analysis/measurements/r1m-key-map.txt.
	"rule.account.cash_min", "rule.account.new_buys_per_day", "rule.account.qty_unit.KR", "rule.account.qty_unit.US", "rule.account.reduce_qty_unit.KR",
	"rule.account.reduce_qty_unit.US", "rule.account.reduce_order", "rule.regime.ma20_days", "rule.regime.ma200_days", "rule.regime.stale_trading_days",
	"rule.laneA.pass_score", "rule.laneA.full_score", "rule.laneA.chase_band", "rule.laneA.prior_high_bars", "rule.laneA.near_high_band",
	"rule.laneA.week52_bars", "rule.laneA.avg_volume_bars", "rule.laneA.first_tranche.one_third", "rule.laneA.first_tranche.two_thirds",
	"rule.laneA.reentry_wait_trading_days", "rule.laneA.item7.ma5_days", "rule.laneA.item7.ma20_days", "rule.laneA.item7.ma60_days",
	"rule.laneA.item7.ma120_days", "rule.laneA.item7.ma20_weeks", "rule.laneA.item7.ma10_months", "rule.laneA.target_break.ma20_days",
	"rule.laneA.target_break.action", "rule.laneA.inverse.tranche2_ma_days", "rule.laneA.inverse.tranche3_ma_days", "rule.laneA.entry_gap.halve_factor",
	"rule.laneB.ready_upside_min", "rule.laneB.leg_budget", "rule.laneB.leg_cap", "rule.laneB.averaging_price.normal",
	"rule.laneB.averaging_price.defense", "rule.laneB.chart.range_ratio_low", "rule.laneB.chart.range_ratio_high", "rule.laneB.chart.min_weeks",
	"rule.laneB.chart.max_weeks", "rule.laneB.chart.sideways_weeks", "rule.laneB.chart.sideways_max", "rule.laneB.chart.above_mid",
	"rule.laneB.reentry.calendar_days", "rule.laneB.reentry.bottom_weeks", "rule.laneB.regime_worsened", "rule.laneB.upside_floor.unit",
	"rule.laneB.upside_floor.digits", "rule.logic_stop.unjudged_streak_min", "rule.finfilter.roe_min", "rule.finfilter.quick_min",
	"rule.finfilter.peer_min", "rule.finfilter.cb_window_years", "rule.finfilter.debt_ratio_cap.C", "rule.finfilter.debt_ratio_cap.F",
	"rule.finfilter.debt_ratio_cap.K", "rule.score.opm_high", "rule.score.roe_high", "rule.score.profit_low", "rule.score.debt_high",
	"rule.score.debt_low", "rule.score.yield_high", "rule.earnings.window_trading_days", "rule.form4.window_days", "rule.form4.cluster_min",
	"rule.universe.top.KR", "rule.universe.top.US", "rule.minute.gap_proxy_max_offset_min", "rule.session.auction_label_min.KR", "rule.judge.weeks",
	"rule.judge.min_closes", "rule.dividend.us_no_dividend_fiscal_years", "rule.audit.negation_window_runes", "rule.audit.clean_term_window_runes",
	"rule.audit.clean_opinion_word", "rule.audit.clean_tail_words",
	"report.prelim_weeks", "report.neutral_warn.over_num", "report.neutral_warn.over_den", "report.neutral_warn.rule",
	"report.target_deep.high52_ratio",
	"seed.cash.KR", "seed.cash.US",
	"format.money_unit.KR", "format.money_unit.US",
	"record.valuation_quick.eps_mult", "record.valuation_quick.formula",
	// R1m2-B(D10 120): 45행 밖 식 안 숫자 다섯 자리 + 주봉 바닥 「최근 2주」 — 사람 원문 「추격 판단 60일선 · 60일선 이탈 매도는 rule, 항목 점수 최대 2는 rule,
	// 리포트 사후 수익률 4주·8주는 report 이름표」 · 「2는 넣는다: bottom.recent_weeks: 2」. 키 ↔ 선언은 analysis/measurements/r1m2b-key-map.txt.
	"rule.laneA.entry.ma_days", "rule.laneA.chase.ma_days", "rule.laneA.ma60_exit.ma_days", "rule.laneA.item_points_max",
	"rule.laneB.reentry.bottom.recent_weeks", "report.signal_returns.first_weeks", "report.signal_returns.second_weeks",
	// 로트 D ③(외부 리뷰 2번 · 사람 회신 2026-12-15 「가」): 눌림 · 회복이 같은 날 겹치면 회복.
	"laneA.entry.pullback_and_recovery_same_day",
	// r1l(D10 142 — 사람 회신 2026-12-20 「넣음」): 지수 봉 구멍 문턱 셋 · 상한 사다리 · 창 확인 시간 상한과 그 성격 글.
	"rule.regime.index_bar_gaps.normal_max", "rule.regime.index_bar_gaps.downgrade_max", "rule.regime.index_bar_gaps.recent_limit",
	"rule.regime.index_bar_gaps.cap_ladder", "rule.regime.window_check.time_limit_seconds", "rule.regime.window_check.kind",
	// 갭 프록시 교체(D10 180 — 사람 승인 2026-12-25): 갭용 지수 종목(국면 지수와 따로).
	"rule.minute.gap_index_by_account.KRW", "rule.minute.gap_index_by_account.USD",
}

// rulesDiffHead 는 머리 「12-09 사본과 다른 곳」 임 — 결정의 기록이라 키 비교에서는 통째로 잎 하나로 봄.
const rulesDiffHead = "12-09 사본과 다른 곳"

// rulesOrderedLeaves 는 JSON 의 잎 경로를 나온 순서대로 돌려줌(rules1209Leaves 와 같은 경로 규칙).
func rulesOrderedLeaves(b []byte) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	// root 가 있으면 그 아래 전부가 잎 root 하나임(스칼라 배열 · 머리 기록).
	var walk func(p string, tok json.Token, root string) error
	walk = func(p string, tok json.Token, root string) error {
		if root != "" {
			add(root)
		}
		d, ok := tok.(json.Delim)
		if !ok {
			if root == "" {
				add(p)
			}
			return nil
		}
		empty := true
		for dec.More() {
			empty = false
			if d == '{' {
				kt, err := dec.Token()
				if err != nil {
					return err
				}
				k := kt.(string)
				if p != "" {
					k = p + "." + k
				}
				vt, err := dec.Token()
				if err != nil {
					return err
				}
				r := root
				if r == "" && k == rulesDiffHead {
					r = k
				}
				if err := walk(k, vt, r); err != nil {
					return err
				}
				continue
			}
			et, err := dec.Token()
			if err != nil {
				return err
			}
			r := root
			if ed, ok := et.(json.Delim); r == "" && !(ok && ed == '{') {
				r = p
			}
			if err := walk(p+"[]", et, r); err != nil {
				return err
			}
		}
		if empty && root == "" {
			add(p)
		}
		_, err := dec.Token()
		return err
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return out, walk("", tok, "")
}

// TestRulesFileKeysMatch1209 는 키 이름이 12-09 사본과 같음을 고정함(사람 원문 「키 이름은 12-09 사본의 이름을 그대로 … 새 키가 필요하면 12-09 사본에
// 없는 이름만」): 12-09 경로 전부가 있고(뺀 일곱은 없고 — Go 에 없는 넷 · R1m 에서 쪼개거나 옮긴 셋) · 그 밖의 경로는 새 키 표와 정확히 같고 · 12-09 경로의 순서가 사본 순서이고 · 머리 다섯이 맨 앞.
func TestRulesFileKeysMatch1209(t *testing.T) {
	file := readRulesFile(t)
	got, err := rulesOrderedLeaves(file)
	if err != nil {
		t.Fatalf("파일 잎 경로를 못 읽음: %v", err)
	}
	if len(rules1209Leaves) != 84 {
		t.Fatalf("12-09 잎 경로 표가 %d 개 — 사본은 84 개", len(rules1209Leaves))
	}
	has := map[string]bool{}
	for _, p := range got {
		has[p] = true
	}
	in1209 := map[string]bool{}
	var keep []string
	for _, p := range rules1209Leaves {
		in1209[p] = true
		_, omitted := rules1209Omitted[p]
		switch {
		case omitted && has[p]:
			t.Errorf("%s: 뺀 경로가 파일에 있음(사유 %s)", p, rules1209Omitted[p])
		case !omitted && !has[p]:
			t.Errorf("%s: 12-09 경로가 파일에 없음", p)
		case !omitted:
			keep = append(keep, p)
		}
	}
	for p := range rules1209Omitted {
		if !in1209[p] {
			t.Errorf("뺀 경로 표의 %s 는 12-09 경로가 아님", p)
		}
	}
	var extra, order []string
	for _, p := range got {
		if in1209[p] {
			order = append(order, p)
		} else {
			extra = append(extra, p)
		}
	}
	wantNew := slices.Clone(rulesNewLeaves)
	sort.Strings(extra)
	sort.Strings(wantNew)
	if !slices.Equal(extra, wantNew) {
		t.Errorf("12-09 밖의 경로 %q, want 새 키 표 %q", extra, wantNew)
	}
	if !slices.Equal(order, keep) {
		t.Errorf("12-09 경로 순서가 사본과 다름:\n got %q\nwant %q", order, keep)
	}
	if head := []string{"판", "version", "상태", "근거", rulesDiffHead}; len(got) < len(head) || !slices.Equal(got[:len(head)], head) {
		t.Errorf("머리 다섯이 맨 앞이 아님: %q", got[:min(len(got), len(head))])
	}
	// 머리 값은 사람 원문 그대로(D10 110).
	var doc struct {
		Edition string   `json:"판"`
		Version string   `json:"version"`
		State   string   `json:"상태"`
		Basis   []string `json:"근거"`
		Diffs   []struct {
			No string `json:"번호"`
		} `json:"12-09 사본과 다른 곳"`
	}
	if err := json.Unmarshal(file, &doc); err != nil {
		t.Fatal(err)
	}
	wantBasis := []string{"D10 73", "D10 83", "D10 85", "D10 105", "D10 108", "design D3", "design D4", "design D7", "v4 진입 시각"}
	if doc.Edition != rulesMirrorEdition || doc.Version != rulesMirrorEdition || doc.State != "Go 코드에서 생성한 거울 (정본은 아직 코드)" || !slices.Equal(doc.Basis, wantBasis) {
		t.Errorf("머리 값이 사람 원문과 다름: 판 %q version %q 상태 %q 근거 %q", doc.Edition, doc.Version, doc.State, doc.Basis)
	}
	var nos []string
	for _, d := range doc.Diffs {
		nos = append(nos, d.No)
	}
	if want := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "조건부 1", "조건부 2"}; !slices.Equal(nos, want) {
		t.Errorf("「12-09 사본과 다른 곳」 번호 %q, want 아홉 곳 + 조건부 둘 %q", nos, want)
	}
}

// TestRulesSplitKeysShareOneConstant 는 상수 하나가 받치는 두 키 셋(사람 원문 「키를 둘로 쪼개 지금 값을 각각 적고」)이 지금 같은 값임과,
// 같은 값을 두 곳에 따로 둔 선언이 같은 값임을 고정함 — 한쪽만 바꾸면 거울이 둘로 갈라졌다는 뜻이라 여기서 멈춤(쪼개려면 상수부터 쪼갬).
func TestRulesSplitKeysShareOneConstant(t *testing.T) {
	leaves, err := rulesLeaves(readRulesFile(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"laneA.stop_atr_mult", "laneB.stop_atr_mult"},                     // stopATRMult
		{"laneA.entry.volume_multiple_min", "laneA.ma60_exit_volume_mult"}, // volumeBreakout
		{"laneA.max_position_pct", "laneB.averaging.position_cap_pct"},     // stockMax
		{"laneB.averaging.qty_min", "rule.account.qty_unit.KR"},            // qtyUnit[MarketKR](R1m)
	} {
		a, okA := leaves[pair[0]]
		b, okB := leaves[pair[1]]
		if !okA || !okB || a != b {
			t.Errorf("%s = %q · %s = %q — 한 상수가 받치는 두 키는 지금 같은 값이어야 함", pair[0], a, pair[1], b)
		}
	}
	// 상승여력 매수 문턱은 판정(laneBBuy)과 기록(valUpsideBuy) 두 선언 — 이번 로트에서 합치지 않음(브리프), 같은 값만 고정.
	if laneBBuy.Cmp(valUpsideBuy) != 0 {
		t.Errorf("laneBBuy %s ≠ valUpsideBuy %s", laneBBuy.RatString(), valUpsideBuy.RatString())
	}
	// 「준비」 문턱도 판정(laneBReady — 거울 rule.laneB.ready_upside_min)과 기록(valUpsideReady) 두 선언 — 합치지 않음(R1m), 같은 값만 고정.
	if laneBReady.Cmp(valUpsideReady) != 0 {
		t.Errorf("laneBReady %s ≠ valUpsideReady %s", laneBReady.RatString(), valUpsideReady.RatString())
	}
}

// rulesReaderLiteral 은 비시험 코드가 거울 파일 경로를 만들 때 쓸 글자인지 봄(rules 폴더 · rules-<판> 파일 · rules.json).
func rulesReaderLiteral(s string) bool {
	return s == "rules" || strings.HasPrefix(s, "rules/") || (strings.HasPrefix(s, "rules-") && s != "rules-dump") || strings.Contains(s, "rules.json")
}

// rulesMirrorOnlyKeys 는 거울 파일에만 있는 키 이름임 — 비시험 코드(덤프 밖)의 글자 · 구조체 태그에 나오면 파일을 풀어 읽는 코드가 생긴 것임.
// logic_stop · entry_atr 처럼 원장 태그와 같은 이름은 넣지 않음(이미 원장 필드라 정당하게 쓰임).
var rulesMirrorOnlyKeys = []string{"국면이름", "stop_atr_mult", "min_pct_of_price", "max_stop_pct_of_price", "index_by_account", "sell_ladder",
	"us_laneA_below200_cap", "cap_excess_alert", "entry_time_local", "priority_rule", "max_exposure", "rebalance_when_over", "logicStopAuto", "unknown_data"}

// TestRulesFileReadByTestsOnly 는 「파일을 읽는 비시험 코드 0」 을 고정함(사람 원문 「정본은 아직 코드 … 조용히 뒤집지 마세요」 ·
// 「코드는 이 키(국면이름)를 읽지 않게」): 비시험 소스 어디에도 거울 파일 경로 글자 · embed 가 없고, 덤프의 이름(rules_dump.go 의 선언)은
// cli.go 의 rulesMirror 호출 하나 밖에서 쓰이지 않음. 덤프 자신은 import 허용 목록(TestRulesDumpHasNoRuleLiterals)으로 파일을 못 읽음.
func TestRulesFileReadByTestsOnly(t *testing.T) {
	fset := token.NewFileSet()
	files := officialToolSources(t, fset)
	dumpNames := map[string]bool{}
	found := false
	for _, f := range files {
		if filepath.Base(fset.Position(f.Pos()).Filename) != "rules_dump.go" {
			continue
		}
		found = true
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					dumpNames[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.ValueSpec:
						for _, n := range s.Names {
							dumpNames[n.Name] = true
						}
					case *ast.TypeSpec:
						dumpNames[s.Name.Name] = true
					}
				}
			}
		}
	}
	if !found || !dumpNames["rulesMirror"] {
		t.Fatalf("rules_dump.go 를 비시험 소스에서 못 찾음(찾음 %v) — 아무것도 안 잼", found)
	}
	uses := 0
	stampUses := map[string]int{}
	for _, f := range files {
		name := filepath.Base(fset.Position(f.Pos()).Filename)
		if name == "rules_dump.go" {
			continue
		}
		for _, im := range f.Imports {
			if p, _ := strconv.Unquote(im.Path.Value); p == "embed" {
				t.Errorf("%s imports embed — 거울 파일을 묶어 읽을 수 있음", name)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BasicLit:
				if s, _ := strconv.Unquote(x.Value); x.Kind == token.STRING && rulesReaderLiteral(s) {
					t.Errorf("%s: 비시험 코드에 거울 파일 경로 글자 %s", fset.Position(x.Pos()), x.Value)
				} else if x.Kind == token.STRING {
					for _, k := range rulesMirrorOnlyKeys {
						if strings.Contains(s, k) {
							t.Errorf("%s: 비시험 코드에 거울 전용 키 이름 %q(%s) — 파일 키를 읽는 꼴", fset.Position(x.Pos()), k, x.Value)
						}
					}
				}
			case *ast.Ident:
				if dumpNames[x.Name] {
					switch {
					case name == "cli.go" && x.Name == "rulesMirror":
						uses++
					case name == "rules_stamp.go" && (x.Name == "rulesMirror" || x.Name == "rulesMirrorEdition"):
						// 2부(D10 111): 판 = 판 글자 + 거울 바이트 해시 — 메모리에서 만든 바이트만 해시함(파일 읽기 0, 위 경로 글자 · embed 검사가 같이 지킴).
						stampUses[x.Name]++
					default:
						t.Errorf("%s: %s 를 rules_dump.go 밖에서 씀 — 덤프는 cli 명령 · 판 계산(rules_stamp.go)에서만 부름", fset.Position(x.Pos()), x.Name)
					}
				}
			}
			return true
		})
	}
	if uses != 1 {
		t.Errorf("cli.go 의 rulesMirror 호출 %d 곳, want 1", uses)
	}
	if stampUses["rulesMirror"] != 1 || stampUses["rulesMirrorEdition"] != 1 {
		t.Errorf("rules_stamp.go 의 덤프 이름 쓰임 %v, want rulesMirror 1 · rulesMirrorEdition 1", stampUses)
	}
}

// rulesTextCases 는 리포트 · 기록 문구 안에 글자로 박힌 규칙 숫자와 그 상수임(사람 원문 「문구에서 숫자를 뽑아 값과 맞대는 시험 한 줄」, D10 110 자잘한 것 2).
// 문구는 소스의 문자열 리터럴에서 정규식으로 찾고(파일마다 정확히 한 리터럴이 맞아야 함) 잡힌 수를 상수와 맞댐. 표는 analysis/measurements/r1-report-literals.txt.
func rulesTextCases() []struct {
	file, re string
	want     []*big.Rat
} {
	pct := func(r *big.Rat) *big.Rat { return mul(r, ratio("100")) }
	n := func(i int) *big.Rat { return big.NewRat(int64(i), 1) }
	return []struct {
		file, re string
		want     []*big.Rat
	}{
		{"regime.go", `^(\d+)일선 아래·(\d+)일선 위 — 중립 (\d+)%$`, []*big.Rat{n(ma20Days), n(ma200Days), pct(ratio(regimeCaps[RegimeNeutral]))}},
		{"report.go", `발행액 ÷ 자기자본 ≥ (\d+)%%`, []*big.Rat{pct(logicStopCBRatioMin)}},
		{"report.go", `(\d+) × ATR_eff 가 D 종가의 (\d+)%% 초과`, []*big.Rat{stopATRMult, pct(maxStopPctOfPrice)}},
		{"report.go", `^(\d+) ATR 손절 — $`, []*big.Rat{stopATRMult}},
		{"report.go", `사다리 소진\((\d+)단계 종료\)\(레인 B — (\d+)단계 이상 가격`, []*big.Rat{n(laneBSteps), n(laneBSteps + 1)}},
		{"report.go", `^52주 고가가 진입가 아래 — (\d+) ATR 기준 적용$`, []*big.Rat{targetATRMult}},
		{"report.go", `진입가 \+ (\d+) × 진입 ATR — 52주 고가가 멀어 min 의 (\d+) ATR 쪽`, []*big.Rat{targetATRMult, targetATRMult}},
		{"report.go", `## 레인 A 익절\(목표가 1/(\d+)\)`, []*big.Rat{halfQtyDivisor}},
		{"report.go", `^목표가 1/(\d+) 익절 — $`, []*big.Rat{halfQtyDivisor}},
		{"report.go", `^(\d+)차 소진\(averaging_exhausted\)$`, []*big.Rat{n(maxAveraging)}},
		{"report.go", `관측 (\d+)주 이상 (\d+)주 미만`, []*big.Rat{n(prelimWeeks), n(judgeWeeks[0])}},
		{"report.go", `\) — (\d+)주 연장$`, []*big.Rat{n(judgeWeeks[1] - judgeWeeks[0])}},
		{"report_v4.go", `국면 상한 \+ (\d+)%%p 초과`, []*big.Rat{pct(capExcessAlert)}},
		{"account_day.go", `^gap_index_down_(\d+)pct$`, []*big.Rat{pct(new(big.Rat).Neg(indexGapBlockAt))}},
		{"report.go", `근사\(시총 상위 (\d+)\)`, []*big.Rat{n(universeTop[MarketUS])}},
		{"report.go", `^지수 일봉 시작일 · (\d+)일선 첫 계산일: %s$`, []*big.Rat{n(ma200Days)}},
		{"report.go", `^아직 없음\((\d+)봉 미만\)$`, []*big.Rat{n(ma200Days)}},
		{"report.go", `배당 증거 개념 (\d+) 개 목록`, []*big.Rat{n(len(edgarDividendEvidence))}},
	}
}

// TestRulesReportTextMatchesConstants 는 문구 속 숫자가 상수와 같음을 고정함 — 상수를 바꾸고 문구를 안 고치면(또는 그 반대) 실패.
func TestRulesReportTextMatchesConstants(t *testing.T) {
	// 「2주 연장」 문구는 연장 간격 하나만 대조하므로 간격이 모두 같아야 함(8 · 10 · 13 같은 일정이면 문구가 틀림).
	for i := 1; i < len(judgeWeeks); i++ {
		if judgeWeeks[i]-judgeWeeks[i-1] != judgeWeeks[1]-judgeWeeks[0] {
			t.Errorf("judgeWeeks %v 의 연장 간격이 같지 않음 — 「N주 연장」 문구 하나로 못 적음", judgeWeeks)
		}
	}
	parsed := map[string][]string{}
	for _, c := range rulesTextCases() {
		lits, ok := parsed[c.file]
		if !ok {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(officialToolDir(t), c.file), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if bl, ok := n.(*ast.BasicLit); ok && bl.Kind == token.STRING {
					if s, err := strconv.Unquote(bl.Value); err == nil {
						lits = append(lits, s)
					}
				}
				return true
			})
			parsed[c.file] = lits
		}
		re := regexp.MustCompile(c.re)
		var hits [][]string
		for _, s := range lits {
			if m := re.FindStringSubmatch(s); m != nil {
				hits = append(hits, m)
			}
		}
		if len(hits) != 1 {
			t.Errorf("%s %s: 맞는 문구 %d 개, want 1", c.file, c.re, len(hits))
			continue
		}
		for i, w := range c.want {
			got, ok := new(big.Rat).SetString(hits[0][i+1])
			if !ok || got.Cmp(w) != 0 {
				t.Errorf("%s 문구 %q 의 %d 번째 수 %s ≠ 상수 %s", c.file, hits[0][0], i+1, hits[0][i+1], w.RatString())
			}
		}
	}
}

// TestRulesNumRefusesInexact 는 유한 소수가 아닌 값이 반올림되어 거울에 조용히 적히지 않음을 고정함 —
// 분수 표기는 JSON 수가 아니라 인코딩이 그 키 이름과 함께 실패해야 함(rulesDec B1 · MarshalJSON B3 · rulesJSON B1).
func TestRulesNumRefusesInexact(t *testing.T) {
	for _, c := range []struct {
		r    *big.Rat
		want string
	}{{big.NewRat(3, 1), "3"}, {ratio("-0.04"), "-0.04"}, {ratio("0.0266667"), "0.0266667"}, {big.NewRat(1, 3), "1/3"}} {
		if got := rulesDec(c.r); got != c.want {
			t.Errorf("rulesDec(%s) = %q, want %q", c.r.RatString(), got, c.want)
		}
	}
	_, err := rulesJSON(rulesObj{{"좋음", rulesNum(big.NewRat(1, 2))}, {"셋째", rulesNum(big.NewRat(1, 3))}})
	if err == nil || !strings.Contains(err.Error(), "셋째") {
		t.Fatalf("1/3 을 수로 인코딩: err %v, want 키 이름 「셋째」 가 든 오류", err)
	}
}

// TestRulesDumpNamesReachCode 는 덤프가 찍는 다른 파일의 선언이 덤프 밖 비시험 코드에서도 쓰임을 고정함 — 덤프만 읽는 선언은
// 판정과 끊긴 「거울 전용 숫자」(다른 파일에 손 숫자를 적어 리터럴 시험을 돌아가는 꼴)임. 쓰임 셈은 이름 단위라 느슨함 —
// 같은 이름의 지역 변수 · 복합 리터럴 키도 쓰임으로 셈(그쪽으로는 거짓 통과만 생기고 거짓 실패는 없음). 셀렉터 뒤 이름(필드 · 메서드)과 자기 선언 안은 빼고 셈.
func TestRulesDumpNamesReachCode(t *testing.T) {
	fset := token.NewFileSet()
	files := officialToolSources(t, fset)
	type decl struct {
		file     string
		from, to token.Pos
	}
	decls := map[string]decl{}
	for _, f := range files {
		fn := filepath.Base(fset.Position(f.Pos()).Filename)
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					decls[d.Name.Name] = decl{fn, d.Pos(), d.End()}
				}
			case *ast.GenDecl:
				for _, sp := range d.Specs {
					switch sp := sp.(type) {
					case *ast.ValueSpec:
						for _, n := range sp.Names {
							decls[n.Name] = decl{fn, sp.Pos(), sp.End()}
						}
					case *ast.TypeSpec:
						decls[sp.Name.Name] = decl{fn, sp.Pos(), sp.End()}
					}
				}
			}
		}
	}
	refs := map[string]map[string]int{}
	for _, f := range files {
		fn := filepath.Base(fset.Position(f.Pos()).Filename)
		sels := map[*ast.Ident]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			if se, ok := n.(*ast.SelectorExpr); ok {
				sels[se.Sel] = true
			}
			return true
		})
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || sels[id] {
				return true
			}
			d, ok := decls[id.Name]
			if !ok || (d.file == fn && d.from <= id.Pos() && id.Pos() < d.to) {
				return true
			}
			if refs[id.Name] == nil {
				refs[id.Name] = map[string]int{}
			}
			refs[id.Name][fn]++
			return true
		})
	}
	checked := map[string]bool{}
	for name, byFile := range refs {
		if byFile["rules_dump.go"] == 0 || decls[name].file == "rules_dump.go" {
			continue
		}
		checked[name] = true
		other := 0
		for fn, c := range byFile {
			if fn != "rules_dump.go" {
				other += c
			}
		}
		if other == 0 {
			t.Errorf("%s(%s 에 선언)를 rules_dump.go 만 씀 — 판정과 끊긴 거울 전용 값", name, decls[name].file)
		}
	}
	// 양성 대조: 덤프가 찍는 선언 몇을 실제로 셌는지(셈이 비면 아무것도 안 잰 것).
	for _, w := range []string{"atrWindow", "regimeCaps", "volumeBreakout", "valCoefEPS", "indexGapBlockAt", "halfQtyDivisor", "dartAuditNonCleanWords"} {
		if !checked[w] {
			t.Errorf("%s 를 덤프 참조로 못 셈 — 시험이 눈멂", w)
		}
	}
}

// TestRulesDebtCapSectionsMatchFilter 는 거울 rule.finfilter.debt_ratio_cap 의 대분류 키(글자로 적음)가 필터의 표 finKSICSections 와
// 같은 집합 · 같은 순서임을 고정함 — 표에 대분류가 늘거나 줄면 거울이 조용히 빠뜨리지 않게(rulesDebtCap 은 키 하나씩만 찾음).
func TestRulesDebtCapSectionsMatchFilter(t *testing.T) {
	var doc struct {
		Rule struct {
			Finfilter struct {
				DebtRatioCap json.RawMessage `json:"debt_ratio_cap"`
			} `json:"finfilter"`
		} `json:"rule"`
	}
	if err := json.Unmarshal(readRulesFile(t), &doc); err != nil {
		t.Fatal(err)
	}
	got, err := rulesOrderedLeaves(doc.Rule.Finfilter.DebtRatioCap)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, s := range finKSICSections {
		want = append(want, s.section)
	}
	if !slices.Equal(got, want) {
		t.Errorf("거울 debt_ratio_cap 대분류 %q, want finKSICSections %q", got, want)
	}
}
