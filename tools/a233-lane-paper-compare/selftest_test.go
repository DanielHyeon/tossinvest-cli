package main

// selftest_test.go 는 self-test 명령(tasks 3.12 · design D10 146)의 시험임. 임시 폴더는 전부 t.TempDir() 이고 외부 호출 없음.

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestSelfTestCommandRunsBothMarkets 는 self-test 가 KR · US 각 20 거래일(시장마다 40 단계)을 임시 폴더에 전진시키고 verify · report 까지
// 돌려 rc 0 으로 끝남을 고정함. 홈을 읽지 않고(HOME 이 비어도 돎 — 기본 상태 루트를 풀지 않음) 임시 폴더를 남기지 않음.
// 체결 수는 규칙 판이 바뀌면 달라지므로 값이 아니라 하한만 고정함: KR A ≥ 2(진입 · 익절) · B ≥ 3(레그 1 · 물타기 · 익절) · B-noavg ≥ 1 ·
// B > B-noavg(물타기는 B 만 — 두 계좌가 갈려야 비교 도구가 도는 것) · US A ≥ 2.
func TestSelfTestCommandRunsBothMarkets(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("HOME", "")
	var out, errb bytes.Buffer
	if rc := cli([]string{"self-test"}, &out, &errb); rc != 0 {
		t.Fatalf("self-test rc %d out %q err %q", rc, out.String(), errb.String())
	}
	for _, want := range []string{
		"self-test: KR 20거래일 · 40단계\n",
		"self-test: US 20거래일 · 40단계\n",
		"self-test: verify 80단계 바이트 동일\n",
		"self-test: PASS(외부 호출 0 · 상태 루트 미사용 · 임시 폴더 지움)\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	m := regexp.MustCompile(`self-test: 체결 수 KR A (\d+) · B (\d+) · B-noavg (\d+) / US A (\d+)\n`).FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no trade count line:\n%s", out.String())
	}
	n := make([]int, 5)
	for i := 1; i <= 4; i++ {
		n[i], _ = strconv.Atoi(m[i])
	}
	if n[1] < 2 || n[2] < 3 || n[3] < 1 || n[2] <= n[3] || n[4] < 2 {
		t.Errorf("trade counts %v, want KR A ≥ 2 · B ≥ 3 · B-noavg ≥ 1 · B > B-noavg · US A ≥ 2", m[1:])
	}
	if lines := regexp.MustCompile(`self-test: report (\d+)줄\(as-of [0-9-]+\)\n`).FindStringSubmatch(out.String()); lines == nil || lines[1] == "0" {
		t.Errorf("no report line count:\n%s", out.String())
	}
	if ents, err := os.ReadDir(tmp); err != nil || len(ents) != 0 {
		t.Errorf("self-test left %d entries in the temp dir (err %v)", len(ents), err)
	}
}

// TestSelfTestTakesNoArguments 는 self-test 가 인자를 받지 않음을 고정함 — --state 를 받으면 실제 상태 루트에 쓸 길이 생김.
func TestSelfTestTakesNoArguments(t *testing.T) {
	for _, args := range [][]string{{"self-test", "--state", t.TempDir()}, {"self-test", "--as-of", "2026-01-02"}} {
		var out, errb bytes.Buffer
		if rc := cli(args, &out, &errb); rc != 2 || !strings.Contains(errb.String(), "모르는 인자") {
			t.Errorf("cli %v rc %d err %q, want usage rc 2", args, rc, errb.String())
		}
	}
}

// TestSelfTestCheckRejectsBadState 는 selfTestCheck 가 성한 상태만 통과시킴을 고정함(3 거래일짜리 짧은 상태 — 신호 · 체결 · 물타기와 익절 날):
// 그대로면 통과(대조), 단계 수가 기대와 다르면 거절, 저장본 한 바이트가 바뀌면 verify 오류로 거절.
func TestSelfTestCheckRejectsBadState(t *testing.T) {
	root := t.TempDir() + "/state"
	asOf, err := selfTestBuild(root, 3)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := selfTestCheck(root, asOf, 3, &out); err != nil {
		t.Fatalf("clean 3-day state: %v", err)
	}
	if !strings.Contains(out.String(), "self-test: verify 12단계 바이트 동일\n") {
		t.Errorf("clean 3-day state output:\n%s", out.String())
	}
	if err := selfTestCheck(root, asOf, 4, io.Discard); err == nil || !strings.Contains(err.Error(), "KR has 6 stages, want 8") {
		t.Errorf("stage count mismatch: err = %v, want the KR stage count refusal", err)
	}
	p := stagePath(root, MarketUS, asOf, StageFills, "accounts.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(b, []byte(`"cash"`))
	if i < 0 {
		t.Fatalf("no cash member to tamper in %s", p)
	}
	b[i+1] = 'C'
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := selfTestCheck(root, asOf, 3, io.Discard); err == nil || !strings.Contains(err.Error(), "verify:") {
		t.Errorf("tampered state: err = %v, want a verify refusal", err)
	}
}

// TestSelfTestInStopsOnCheckFailure 는 검사가 거절하면 self-test 본체가 그 오류를 돌려주고 PASS 줄을 내지 않으며 임시 폴더를 지움을 고정함
// (3 거래일 — 검사 자리에 거절하는 함수를 넣음). 통과 대조: 같은 3 거래일을 생산 검사(selfTestCheck)로 돌리면 PASS 줄로 끝남.
func TestSelfTestInStopsOnCheckFailure(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	left := func() int {
		ents, err := os.ReadDir(tmp)
		if err != nil {
			t.Fatal(err)
		}
		return len(ents)
	}
	refused := errors.New("check refused")
	var out bytes.Buffer
	seen := ""
	err := selfTestIn(&out, 3, func(root, _ string, _ int, _ io.Writer) error {
		seen = root
		if n := left(); n != 1 {
			t.Errorf("temp dir holds %d entries during the check, want the one self-test folder", n)
		}
		return refused
	})
	if !errors.Is(err, refused) || strings.Contains(out.String(), "PASS") {
		t.Errorf("refusing check: err = %v out %q, want the refusal and no PASS line", err, out.String())
	}
	if !strings.HasPrefix(seen, tmp+"/a233-self-test-") {
		t.Errorf("check saw root %q, want a folder under %s", seen, tmp)
	}
	if n := left(); n != 0 {
		t.Errorf("refused self-test left %d entries in the temp dir", n)
	}
	out.Reset()
	if err := selfTestIn(&out, 3, selfTestCheck); err != nil || !strings.HasSuffix(out.String(), "self-test: PASS(외부 호출 0 · 상태 루트 미사용 · 임시 폴더 지움)\n") {
		t.Errorf("3-day self-test: err = %v out:\n%s", err, out.String())
	}
	if n := left(); n != 0 {
		t.Errorf("passing self-test left %d entries in the temp dir", n)
	}
}

// TestSelfTestRequire 는 체결 수 판정을 고정함: KR 세 계좌 · US 계좌 A 가운데 하나라도 0 이면 거절, KR 의 B 가 B-noavg 보다 많지 않으면 거절.
func TestSelfTestRequire(t *testing.T) {
	ok := func() map[Market]map[string]int {
		return map[Market]map[string]int{MarketKR: {AccountA: 2, AccountB: 3, AccountBNoAvg: 1}, MarketUS: {AccountA: 2}}
	}
	if err := selfTestRequire(ok()); err != nil {
		t.Errorf("good counts refused: %v", err)
	}
	for _, c := range []struct {
		m    Market
		id   string
		n    int
		want string
	}{
		{MarketKR, AccountA, 0, "KR account A has no trade"},
		{MarketKR, AccountB, 0, "KR account B has no trade"},
		{MarketKR, AccountBNoAvg, 0, "KR account B-noavg has no trade"},
		{MarketUS, AccountA, 0, "US account A has no trade"},
		{MarketKR, AccountBNoAvg, 3, "did not diverge from B-noavg"},
	} {
		tr := ok()
		tr[c.m][c.id] = c.n
		if err := selfTestRequire(tr); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %s = %d: err = %v, want %q", c.m, c.id, c.n, err, c.want)
		}
	}
}

// TestSelfTestSourceStaysOffline 는 PASS 줄의 주장(외부 호출 0 · 상태 루트 미사용)을 selftest.go 의 모양으로 고정함:
// import 는 허용 목록뿐이고(net/http · internal/official 없음) 시계 · 환경 · 홈을 읽는 호출(time.Now · os.Getenv · os.UserHomeDir …)과
// run 의 바깥 의존(runDeps) · 기본 상태 루트(defaultStateRoot)를 쓰지 않음. 이 파일이 부르는 Run · Verify · reportCommand 는 상태 폴더만 읽고 씀.
func TestSelfTestSourceStaysOffline(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "selftest.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{`"bytes"`: true, `"encoding/json"`: true, `"fmt"`: true, `"io"`: true, `"os"`: true, `"path/filepath"`: true, `"strings"`: true, `"time"`: true}
	for _, im := range f.Imports {
		if !allowed[im.Path.Value] {
			t.Errorf("selftest.go imports %s — not in the offline allow list", im.Path.Value)
		}
	}
	banned := map[string]bool{"time.Now": true, "time.Since": true, "os.Getenv": true, "os.LookupEnv": true, "os.Environ": true,
		"os.UserHomeDir": true, "os.UserConfigDir": true, "os.UserCacheDir": true, "os.Getwd": true}
	seen := 0
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			seen++
			if p, ok := x.X.(*ast.Ident); ok && banned[p.Name+"."+x.Sel.Name] {
				t.Errorf("selftest.go uses %s.%s", p.Name, x.Sel.Name)
			}
		case *ast.Ident:
			if x.Name == "runDeps" || x.Name == "defaultStateRoot" || x.Name == "runCommand" {
				t.Errorf("selftest.go refers to %s", x.Name)
			}
		}
		return true
	})
	if seen < 20 {
		t.Fatalf("only %d selector expressions seen — the walk no longer reaches the file", seen)
	}
}

// TestSelfTestSupplyWritesWindowStart 는 self-test 의 합성 공급자가 두 시장 · 두 단계 모두에서 창 확인 칸 X 를 합성 이력의 첫날로 적음을 고정함
// (빈 X = 창 확인 검사를 건너뜀 — 그 갈래로 PASS 하지 않게). 창 시작(W0)은 지수 봉 날짜 중 하나라 첫날보다 이르지 않으므로 X ≤ W0, 곧 「확인 끝남」 갈래임.
func TestSelfTestSupplyWritesWindowStart(t *testing.T) {
	for _, m := range selfTestMarkets {
		w, err := newSelfWorld(m, 3)
		if err != nil {
			t.Fatal(err)
		}
		day := w.days[len(w.days)-1]
		for _, stage := range []string{StageFills, stageSignals} {
			in, err := w.supply(Ledger{}, day, stage)
			if err != nil {
				t.Fatal(err)
			}
			if x := in.Day.CalendarCheckedFrom; x == "" || x != w.days[0] {
				t.Errorf("%s %s: X %q, want the first synthetic day %s", m, stage, x, w.days[0])
			}
		}
	}
}

// TestSelfTestReachNoNetworkOrClock 는 self-test 명령(selfTestCommand)에서 닿는 선언을 도달 그래프로 고정함(offline_reach_test.go 의 계측기 — 양성 대조는
// 그 파일의 runCommand 가 봄). PASS 줄의 「외부 호출 0」 이 기대는 근거임:
//   - 벽시계 사용 0.
//   - 네트워크 · 프로세스 · 공식 클라이언트를 import 하는 파일에 선언된 **함수 · 메서드** 도달 0.
//   - 그런 파일에 선언된 **값**(상수 · 낱말 표)은 아래 일곱뿐 — Run 이 규칙 거울(rules_dump.go)을 만들며 읽는 숫자 · 낱말이고 호출이 아님.
//     목록이 달라지면(새 값이 닿으면) 이 시험이 실패해 사람이 다시 보게 함.
func TestSelfTestReachNoNetworkOrClock(t *testing.T) {
	r := newOfflineReach(t)
	reached, clock := r.walk(t, "selfTestCommand")
	var values []string
	for obj := range reached {
		if len(clock[obj]) > 0 {
			t.Errorf("self-test reaches the wall clock: %s %s %v", r.file[obj], obj.Name(), clock[obj])
		}
		if !r.netFiles[r.file[obj]] {
			continue
		}
		if _, isFunc := obj.(*types.Func); isFunc {
			t.Errorf("self-test reaches a function in a network file: %s %s", r.file[obj], obj.Name())
			continue
		}
		values = append(values, r.file[obj]+" "+obj.Name())
	}
	slices.Sort(values)
	want := []string{"opendart_audit.go dartAuditCleanOpinion", "opendart_audit.go dartAuditCleanTails", "opendart_audit.go dartAuditCleanTermWindow",
		"opendart_audit.go dartAuditNegationWindow", "opendart_audit.go dartAuditNonCleanWords", "opendart_audit.go dartAuditQualifiedWord", "universe.go universeTop"}
	if !slices.Equal(values, want) {
		t.Errorf("values reached in network files:\n%s\nwant:\n%s", strings.Join(values, "\n"), strings.Join(want, "\n"))
	}
	for _, name := range []string{"Run", "computeStage", "Verify", "reportCommand", "selfTestBuild"} {
		if !reached[r.pkg.Scope().Lookup(name)] {
			t.Errorf("도달 집합에 %s 가 없음 — 도달 계산이 짧게 끊김", name)
		}
	}
}
