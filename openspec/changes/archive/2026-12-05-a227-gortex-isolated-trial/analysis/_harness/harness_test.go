// a227 하네스 자기 시험(design D3 — 범주마다 1건 이상). `_harness` 라 어떤 게이트에서도 돌지 않으므로
// 실행 명령과 결과 원문을 analysis/measure/harness-selftest.txt 에 남김.
package main

import (
	"strings"
	"sync"
	"testing"
)

var (
	fixOnce sync.Once
	fixRes  *Result
	fixErr  error
)

func fix(t *testing.T) *Result {
	t.Helper()
	fixOnce.Do(func() {
		modulePrefix = "example.com/fix"
		fixRes, fixErr = Build("testdata/fix", "")
	})
	if fixErr != nil {
		t.Fatal(fixErr)
	}
	return fixRes
}

func has(r *Result, kind, caller, callee string, pred func(Edge) bool) bool {
	for _, e := range r.Edges {
		if e.Kind == kind && e.Caller == caller && e.Callee == callee && (pred == nil || pred(e)) {
			return true
		}
	}
	return false
}

const pa = "example.com/fix/a"

func TestA227StaticCall(t *testing.T) {
	r := fix(t)
	if !has(r, "static", pa+".Caller", pa+".F", func(e Edge) bool { return !e.InLit }) {
		t.Fatal("Caller → F 정적 호출이 없음")
	}
}

func TestA227FuncLitAttributedToEnclosing(t *testing.T) {
	r := fix(t)
	if !has(r, "static", pa+".Caller", pa+".F", func(e Edge) bool { return e.InLit }) {
		t.Fatal("함수 리터럴 안의 F 호출이 Caller 로 귀속되지 않음")
	}
}

func TestA227GenericNormalizedToOrigin(t *testing.T) {
	r := fix(t)
	n := 0
	for _, e := range r.Edges {
		if e.Kind == "static" && e.Caller == pa+".Caller" && e.Callee == pa+".G" {
			n++
		}
	}
	if n != 2 { // G[int](1) 과 G(2)
		t.Fatalf("제네릭 호출 2건이 Origin 키로 모이지 않음: %d", n)
	}
	if !has(r, "static", pa+".Caller", pa+".L.Get", nil) { // 제네릭 수신자 L[int] 의 메서드 → L.Get
		t.Fatal("제네릭 수신자 메서드 호출이 L.Get 으로 정규화되지 않음")
	}
}

func TestA227InitPseudoCaller(t *testing.T) {
	r := fix(t)
	n := 0
	for _, e := range r.Edges {
		if e.Kind == "static" && e.Caller == pa+".init" && e.Callee == pa+".F" {
			n++
		}
	}
	if n != 2 { // var V = F() 와 func init() { F() }
		t.Fatalf("패키지 초기화 호출 2건이 <pkg>.init 로 세지지 않음: %d", n)
	}
}

func TestA227InterfaceCallIsDynamic(t *testing.T) {
	r := fix(t)
	if !has(r, "dynamic", pa+".Caller", pa+".I.M", func(e Edge) bool { return e.Iface == pa+".I" }) {
		t.Fatal("i.M() 가 dynamic(I.M) 으로 기록되지 않음")
	}
	if has(r, "static", pa+".Caller", pa+".T.M", nil) {
		t.Fatal("인터페이스 호출이 정적 T.M 으로 잘못 기록됨")
	}
}

func TestA227MethodAndFuncValueAreRefs(t *testing.T) {
	r := fix(t)
	if !has(r, "ref", pa+".Caller", pa+".F", nil) {
		t.Fatal("f := F 가 ref 로 기록되지 않음")
	}
	if !has(r, "ref", pa+".Caller", pa+".T.P", nil) {
		t.Fatal("메서드 값 t.P 가 ref 로 기록되지 않음")
	}
	if !has(r, "funcvalue", pa+".Caller", "g", nil) {
		t.Fatal("g() 가 funcvalue 로 기록되지 않음")
	}
	if has(r, "static", pa+".Caller", pa+".T.P", nil) {
		t.Fatal("메서드 값 호출 g() 가 정적 T.P 로 잘못 기록됨")
	}
}

func TestA227InternalTestFile(t *testing.T) {
	r := fix(t)
	if !has(r, "static", pa+".helper", pa+".F", func(e Edge) bool { return e.Test && e.File == "a/a_test.go" }) {
		t.Fatal("내부 시험 파일(a_test.go)의 helper → F 가 없음")
	}
}

func TestA227ExternalTestPackage(t *testing.T) {
	r := fix(t)
	if !has(r, "static", pa+"_test.TestX", pa+".Caller", func(e Edge) bool { return e.Test }) {
		t.Fatal("외부 시험 패키지(a_test)의 TestX → a.Caller 가 없음")
	}
}

func TestA227InterfaceImplementations(t *testing.T) {
	r := fix(t)
	got := map[string]bool{}
	for _, im := range r.Impls {
		if im.Iface == pa+".I" {
			got[im.Type] = true
		}
	}
	if !got[pa+".T"] {
		t.Fatal("a.T 가 a.I 구현으로 없음")
	}
	if !got["example.com/fix/b.U"] {
		t.Fatal("a 를 import 하지 않는 b.U 의 구조적 구현을 universe 패스가 못 잡음")
	}
}

func TestA227FuncRangesForNormalization(t *testing.T) {
	r := fix(t)
	for _, f := range r.Funcs {
		if f.Key == pa+".Caller" {
			if f.File != "a/a.go" || f.Start >= f.End {
				t.Fatalf("Caller 범위 이상: %+v", f)
			}
			return
		}
	}
	t.Fatal("Caller 함수 범위가 없음")
}

func TestA227FailedPackageExcluded(t *testing.T) {
	modulePrefix = "example.com/fixbad"
	defer func() { modulePrefix = "example.com/fix" }()
	r, err := Build("testdata/fixbad", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Failed) == 0 || len(r.FailedFiles) != 2 {
		t.Fatalf("type-check 실패 패키지가 기록되지 않음: failed=%v files=%v", r.Failed, r.FailedFiles)
	}
	for _, e := range r.Edges {
		t.Fatalf("실패 패키지의 엣지가 정답에 남음: %+v", e)
	}
}

// gstack v3 P3-2: export data 가 없는 패키지(type-check 실패)는 universe 구현 셈에서 빠지되 이름이 기록돼야 함.
func TestA227UniverseDroppedRecorded(t *testing.T) {
	modulePrefix = "example.com/fixbad"
	defer func() { modulePrefix = "example.com/fix" }()
	r, err := Build("testdata/fixbad", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.UniverseDropped) != 1 || !strings.HasPrefix(r.UniverseDropped[0], "example.com/fixbad/bad: ") {
		t.Fatalf("universe 에서 버린 패키지가 기록되지 않음: %v", r.UniverseDropped)
	}
	if d := fix(t).UniverseDropped; len(d) != 0 {
		t.Fatalf("정상 고정물에서 버린 패키지가 생김: %v", d)
	}
}

func TestA227SampleDeterministicAndDisjoint(t *testing.T) {
	var funcs []Func
	for _, d := range designated {
		funcs = append(funcs, Func{Key: "m/" + d, File: "internal/app/engine/x.go", Start: 1})
	}
	for i := 0; i < 60; i++ {
		funcs = append(funcs, Func{Key: "m/internal/execgw.F" + string(rune('A'+i%26)) + string(rune('a'+i/26)), File: "internal/execgw/y.go", Start: i})
	}
	funcs = append(funcs, Func{Key: "m/internal/execgw.T", File: "internal/execgw/y_test.go", Test: true}) // 시험 파일 — 모집단 밖
	funcs = append(funcs, Func{Key: "m/internal/other.Z", File: "internal/other/z.go"})                    // High-risk 밖
	funcs = append(funcs, Func{Key: "m/internal/execgw/sub.S", File: "internal/execgw/sub/s.go"})          // 하위 패키지 — 밖
	a, err := Sample(funcs, "m", 20261205, 28)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Sample(funcs, "m", 20261205, 28)
	if len(a) != 40 {
		t.Fatalf("표본 수 %d", len(a))
	}
	seen := map[string]bool{}
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("같은 시드인데 표본이 다름")
		}
		if seen[a[i].Key] {
			t.Fatalf("중복 %s", a[i].Key)
		}
		seen[a[i].Key] = true
		if a[i].Key == "m/internal/execgw.T" || a[i].Key == "m/internal/other.Z" || a[i].Key == "m/internal/execgw/sub.S" {
			t.Fatalf("모집단 밖 함수가 뽑힘: %s", a[i].Key)
		}
	}
}
