package main

// state_test.go 는 상태 디렉터리(tasks 3.8, design D8)의 시험임 — 한 번만 쓰기 · 원자적 쓰기 순서 · 빠진 날 메우기(최대 10) ·
// 확정 못 한 날 미기록 · 입력에 비밀 자리 없음. 루트는 전부 t.TempDir() 이고 외부 호출 없음.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// supplier 는 world 의 그날 입력을 상태 계층 공급자 모양으로 줌(체결 단계만 분봉을 실음).
func (w world) supplier(t *testing.T) Supplier {
	t.Helper()
	return func(_ Ledger, day, stage string) (StageInput, error) {
		in := StageInput{Stage: stage, Day: w.sc.input(day, w.candA, w.candB)}
		if stage == StageFills {
			f := w.fills(t, day, false)
			in.Fills = &f
		}
		return in, nil
	}
}

// runDays 는 world 의 days[from..to] 를 단계마다 Run 으로 씀.
func runDays(t *testing.T, root string, w world, from, to int) {
	t.Helper()
	for i := from; i <= to; i++ {
		for _, st := range []string{StageFills, stageSignals} {
			if err := Run(root, w.sc.m, w.sc.days[i], st, w.sc.days, w.supplier(t)); err != nil {
				t.Fatalf("Run %s %s %s: %v", w.sc.m, w.sc.days[i], st, err)
			}
		}
	}
}

// realState 는 krWorld · usWorld 의 days[299..301] 을 Run 으로 써 둔 루트임(체결 · 익절 · 레그가 있는 실제 계산 결과).
func realState(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runDays(t, root, krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}), 299, 301)
	runDays(t, root, usWorld(t), 299, 301)
	return root
}

// treeDigest 는 루트 아래 모든 항목(경로 · 종류 · 내용 sha256)의 정렬된 목록임 — 「아무것도 안 바뀜」 단언용.
func treeDigest(t *testing.T, root string) string {
	t.Helper()
	var rows []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			tgt, _ := os.Readlink(p)
			rows = append(rows, rel+" -> "+tgt)
		case d.IsDir():
			rows = append(rows, rel+"/")
		default:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			s := sha256.Sum256(b)
			rows = append(rows, rel+" "+hex.EncodeToString(s[:]))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}

// quietWorld 는 후보 · 보유가 없는 KR n 거래일임(빠진 날 메우기 시험용 — 하루 전진이 늘 성공함).
// calls 에 공급자 호출 순서(날짜 단계)를 남김.
func quietWorld(t *testing.T, n int, calls *[]string) ([]string, Supplier) {
	t.Helper()
	days := tradingDays(t, "2025-01-01", n)
	index := dailyFor(t, MarketKR, days, risingIndex(n))
	return days, func(_ Ledger, day, stage string) (StageInput, error) {
		*calls = append(*calls, day+" "+stage)
		in := StageInput{Stage: stage, Day: DayInput{Market: MarketKR, Date: day, TradingDays: days, IndexDaily: index, Daily: map[string][]DailyBar{}}}
		if stage == StageFills {
			cal := StandardSession(MarketKR, day)
			in.Fills = &MinuteFills{Cal: &cal, Stocks: map[string][]Bar{}}
		}
		return in, nil
	}
}

// TestStateRerunSameDayRefused 는 spec 「같은 날짜 재실행」을 고정함: 이미 쓴 시장 · 날짜 · 단계로 다시 돌리면 거부 사유와 함께 끝나고
// 파일은 하나도 바뀌지 않으며 공급자도 불리지 않음.
func TestStateRerunSameDayRefused(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	root := t.TempDir()
	d := days[205]
	for _, st := range []string{StageFills, stageSignals} {
		if err := Run(root, MarketKR, d, st, days, sup); err != nil {
			t.Fatalf("Run %s: %v", st, err)
		}
	}
	before := treeDigest(t, root)
	calls = nil
	for _, st := range []string{StageFills, stageSignals} {
		err := Run(root, MarketKR, d, st, days, sup)
		if !errors.Is(err, errStageExists) {
			t.Errorf("rerun %s: err = %v, want errStageExists", st, err)
		}
	}
	// 지난 날 단계도 거부(되돌아가 덮어쓰지 않음).
	if err := Run(root, MarketKR, days[204], StageFills, days, sup); !errors.Is(err, errStageExists) {
		t.Errorf("past day fills: err = %v, want errStageExists", err)
	}
	if got := treeDigest(t, root); got != before {
		t.Errorf("rerun changed the tree:\nbefore\n%s\nafter\n%s", before, got)
	}
	if len(calls) != 0 {
		t.Errorf("refused rerun still called the supplier: %v", calls)
	}
}

// TestStateSignalsNeedFills 는 signals/ 가 같은 날 fills/ 없이 쓰이지 않음을 고정함(design D8 순서 강제).
func TestStateSignalsNeedFills(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	root := t.TempDir()
	if err := Run(root, MarketKR, days[205], stageSignals, days, sup); err == nil {
		t.Errorf("signals on an empty root: want refusal")
	}
	runFull := func(d string) {
		for _, st := range []string{StageFills, stageSignals} {
			if err := Run(root, MarketKR, d, st, days, sup); err != nil {
				t.Fatalf("Run %s %s: %v", d, st, err)
			}
		}
	}
	runFull(days[205])
	before := treeDigest(t, root)
	calls = nil
	// 다음 날 fills/ 없이 signals/ → 거부(빠진 날을 signals 회차가 메우지도 않음).
	if err := Run(root, MarketKR, days[206], stageSignals, days, sup); err == nil {
		t.Errorf("next-day signals without its fills: want refusal")
	}
	if got := treeDigest(t, root); got != before || len(calls) != 0 {
		t.Errorf("refused signals changed the tree or called the supplier: calls %v", calls)
	}
	if _, err := os.Lstat(filepath.Join(root, "days", "KR", days[206], stageSignals)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("signals dir exists without fills: %v", err)
	}
	// 디스크에서 fills/ 만 사라진 날(signals/ 만 남음)은 상태로 읽지 않음 — verify · 다음 Run 둘 다 그 날을 짚어 거부.
	if err := os.RemoveAll(filepath.Join(root, "days", "KR", days[205], StageFills)); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(root); err == nil || !strings.Contains(err.Error(), "signals/ without fills/") {
		t.Errorf("Verify with signals/ but no fills/ = %v; want the signals-without-fills refusal", err)
	}
	if err := Run(root, MarketKR, days[206], StageFills, days, sup); err == nil || !strings.Contains(err.Error(), "signals/ without fills/") {
		t.Errorf("Run after fills/ vanished = %v; want the signals-without-fills refusal", err)
	}
}

// TestStateWriteCallsSync 는 파일 · 디렉터리 쓰기 함수가 실제 fsync(.Sync() 호출)를 함을 AST 로 고정함 — trace 는 호출 자리만 재므로
// Sync 호출만 지우는 변이는 순서 시험을 통과함(변이 S9). 효과(전원 차단 뒤 내구성)는 시험으로 잴 수 없음.
func TestStateWriteCallsSync(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(officialToolDir(t), "state.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"writeFilesSynced", "syncDir"} {
		n := 0
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Name.Name != name {
				continue
			}
			ast.Inspect(fd.Body, func(x ast.Node) bool {
				if c, ok := x.(*ast.CallExpr); ok {
					if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Sync" && len(c.Args) == 0 {
						n++
					}
				}
				return true
			})
		}
		if n != 1 {
			t.Errorf("%s has %d .Sync() calls; want 1", name, n)
		}
	}
}

// TestStateWriteStageOnce 는 단계 쓰기의 「한 번만」 관문을 직접 고정함: 이미 있는 단계 디렉터리 · 끊긴 심링크 · 빈 디렉터리 모두
// errStageExists 이고, 있던 것은 그대로이며 심링크 대상은 만들어지지 않음.
func TestStateWriteStageOnce(t *testing.T) {
	files := [3][]byte{[]byte("{}\n"), []byte("[]\n"), []byte("{}\n")}
	day := "2027-01-04"
	t.Run("existing stage", func(t *testing.T) {
		root := t.TempDir()
		if err := writeStage(root, MarketKR, day, StageFills, files); err != nil {
			t.Fatal(err)
		}
		before := treeDigest(t, root)
		other := [3][]byte{[]byte("{\"x\":1}\n"), []byte("[1]\n"), []byte("{\"y\":2}\n")}
		if err := writeStage(root, MarketKR, day, StageFills, other); !errors.Is(err, errStageExists) {
			t.Errorf("second write: err = %v, want errStageExists", err)
		}
		if got := treeDigest(t, root); got != before {
			t.Errorf("second write changed the tree")
		}
	})
	t.Run("dangling symlink", func(t *testing.T) {
		root := t.TempDir()
		dayDir := filepath.Join(root, "days", "KR", day)
		if err := os.MkdirAll(dayDir, 0o700); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(root, "elsewhere")
		if err := os.Symlink(target, filepath.Join(dayDir, StageFills)); err != nil {
			t.Fatal(err)
		}
		if err := writeStage(root, MarketKR, day, StageFills, files); !errors.Is(err, errStageExists) {
			t.Errorf("write over a dangling symlink: err = %v, want errStageExists", err)
		}
		if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("symlink target was created: %v", err)
		}
	})
	t.Run("empty dir", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "days", "KR", day, StageFills), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := writeStage(root, MarketKR, day, StageFills, files); !errors.Is(err, errStageExists) {
			t.Errorf("write over an empty dir: err = %v, want errStageExists", err)
		}
	})
}

// TestStateWriteOrderFsyncRename 는 쓰기 순서를 고정함: 세 파일을 임시 디렉터리에 쓰고 각각 fsync → 임시 디렉터리 fsync →
// rename(공개) → 날 · 시장 · days 디렉터리 fsync. rename 이 fsync 앞에 오면 전원이 나갔을 때 빈 파일이 공개될 수 있음.
func TestStateWriteOrderFsyncRename(t *testing.T) {
	root := t.TempDir()
	var ops []string
	stateTrace = func(op, p string) {
		rel, _ := filepath.Rel(root, p)
		if strings.Contains(rel, ".tmp-") {
			parts := strings.Split(rel, string(filepath.Separator))
			for i, s := range parts {
				if strings.Contains(s, ".tmp-") {
					parts[i] = "TMP"
				}
			}
			rel = filepath.Join(parts...)
		}
		ops = append(ops, op+" "+rel)
	}
	defer func() { stateTrace = nil }()
	files := [3][]byte{[]byte("{}\n"), []byte("[]\n"), []byte("{}\n")}
	if err := writeStage(root, MarketKR, "2027-01-04", StageFills, files); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"fsync days/KR/2027-01-04/TMP/inputs.json",
		"fsync days/KR/2027-01-04/TMP/signals.json",
		"fsync days/KR/2027-01-04/TMP/accounts.json",
		"fsync-dir days/KR/2027-01-04/TMP",
		"rename days/KR/2027-01-04/fills",
		"fsync-dir days/KR/2027-01-04",
		"fsync-dir days/KR",
		"fsync-dir days",
	}
	if !slices.Equal(ops, want) {
		t.Errorf("write ops\n%s\nwant\n%s", strings.Join(ops, "\n"), strings.Join(want, "\n"))
	}
	for i, name := range stateFiles {
		got, err := os.ReadFile(filepath.Join(root, "days", "KR", "2027-01-04", StageFills, name))
		if err != nil || string(got) != string(files[i]) {
			t.Errorf("%s = %q, %v", name, got, err)
		}
	}
}

// TestStateCrashResidueIgnored 는 쓰다 죽어 남은 임시 디렉터리(반쯤 쓴 파일)가 「이미 있음」으로 속이지 않고, 상태로 읽히지도
// 않음을 고정함: 잔재가 있는 날을 정상으로 다시 쓸 수 있고, 검증 · 다음 단계가 잔재를 보지 않음.
func TestStateCrashResidueIgnored(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	root := t.TempDir()
	d := days[205]
	tmp := filepath.Join(root, "days", "KR", d, ".fills.tmp-123")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "inputs.json"), []byte(`{"stage":"fi`), 0o600); err != nil {
		t.Fatal(err)
	}
	// 잔재만 있는 날은 쓴 날이 아님 → signals 는 거부, fills 는 통과.
	if err := Run(root, MarketKR, d, stageSignals, days, sup); err == nil {
		t.Errorf("signals over residue-only day: want refusal (fills not written)")
	}
	for _, st := range []string{StageFills, stageSignals} {
		if err := Run(root, MarketKR, d, st, days, sup); err != nil {
			t.Fatalf("Run %s over crash residue: %v", st, err)
		}
	}
	if err := Run(root, MarketKR, days[206], StageFills, days, sup); err != nil {
		t.Fatalf("next day after residue: %v", err)
	}
	if n, err := Verify(root); err != nil || n != 3 {
		t.Errorf("Verify with residue = %d, %v; want 3 stages, nil", n, err)
	}
}

// TestStateGapFillUpToTen 는 빠진 날 메우기를 고정함: 마지막으로 쓴 날 다음부터 순서대로(날마다 fills → signals),
// 빠진 날이 정확히 10 거래일이면 메움.
func TestStateGapFillUpToTen(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 230, &calls)
	root := t.TempDir()
	for _, st := range []string{StageFills, stageSignals} {
		if err := Run(root, MarketKR, days[205], st, days, sup); err != nil {
			t.Fatal(err)
		}
	}
	calls = nil
	if err := Run(root, MarketKR, days[216], StageFills, days, sup); err != nil {
		t.Fatalf("10 missing days: %v", err)
	}
	var want []string
	for i := 206; i <= 215; i++ {
		want = append(want, days[i]+" fills", days[i]+" signals")
	}
	want = append(want, days[216]+" fills")
	if !slices.Equal(calls, want) {
		t.Errorf("fill order\n%v\nwant\n%v", calls, want)
	}
	if n, err := Verify(root); err != nil || n != 2+20+1 {
		t.Errorf("Verify = %d, %v", n, err)
	}
}

// TestStateGapFillElevenRefused 는 빠진 날이 11 거래일 이상이면 메우지 않고 오류로 끝나며 아무것도 쓰지 않음을 고정함(조용히 건너뛰지 않음).
func TestStateGapFillElevenRefused(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 230, &calls)
	root := t.TempDir()
	for _, st := range []string{StageFills, stageSignals} {
		if err := Run(root, MarketKR, days[205], st, days, sup); err != nil {
			t.Fatal(err)
		}
	}
	before := treeDigest(t, root)
	calls = nil
	err := Run(root, MarketKR, days[217], StageFills, days, sup)
	if err == nil || !strings.Contains(err.Error(), "11") {
		t.Errorf("11 missing days: err = %v, want a refusal naming 11", err)
	}
	if got := treeDigest(t, root); got != before || len(calls) != 0 {
		t.Errorf("refused gap fill wrote or fetched: calls %v", calls)
	}
	// 반쯤 쓴 날(fills 만)도 빠진 날로 셈: fills 만 쓴 날 + 10 일 = 11 → 거부.
	if err := Run(root, MarketKR, days[206], StageFills, days, sup); err != nil {
		t.Fatal(err)
	}
	if err := Run(root, MarketKR, days[217], StageFills, days, sup); err == nil {
		t.Errorf("fills-only day + 10 missing days: want refusal")
	}
	calls = nil
	if err := Run(root, MarketKR, days[216], StageFills, days, sup); err != nil {
		t.Fatalf("fills-only day + 9 missing days: %v", err)
	}
	if calls[0] != days[206]+" signals" {
		t.Errorf("gap fill did not resume the half-written day first: %v", calls)
	}
}

// TestStateUnconfirmedDayNotWritten 는 spec 「확정하지 못한 날에는 새로 사지 않는다」의 상태 쪽을 고정함: 보유 종목의 일봉이 없어
// 단계가 오류면 그 단계 디렉터리는 생기지 않고(원장 미전진) 마지막 상태와 그 안의 주문은 그대로임.
func TestStateUnconfirmedDayNotWritten(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	root := t.TempDir()
	runDays(t, root, w, 299, 300)
	d := w.sc.days[301]
	drop := func(stage string) Supplier {
		return func(prev Ledger, day, st string) (StageInput, error) {
			in, err := w.supplier(t)(prev, day, st)
			daily := map[string][]DailyBar{}
			for k, v := range in.Day.Daily {
				if k != "P" { // P = 레인 A 보유 종목
					daily[k] = v
				}
			}
			if st == stage {
				in.Day.Daily = daily
			}
			return in, err
		}
	}
	before := treeDigest(t, root)
	if err := Run(root, MarketKR, d, StageFills, w.sc.days, drop(StageFills)); err == nil || !strings.Contains(err.Error(), "P") {
		t.Errorf("fills with held P missing daily: err = %v, want an error naming P", err)
	}
	if got := treeDigest(t, root); got != before {
		t.Errorf("failed fills stage left files")
	}
	if err := Run(root, MarketKR, d, StageFills, w.sc.days, w.supplier(t)); err != nil {
		t.Fatal(err)
	}
	before = treeDigest(t, root)
	if err := Run(root, MarketKR, d, stageSignals, w.sc.days, drop(stageSignals)); err == nil || !strings.Contains(err.Error(), "P") {
		t.Errorf("signals with held P missing daily: err = %v, want an error naming P", err)
	}
	if got := treeDigest(t, root); got != before {
		t.Errorf("failed signals stage left files")
	}
}

// TestStateInputsCarryNoSecrets 는 inputs.json 에 비밀이 들어갈 길이 없음을 고정함:
// (1) 입력 타입 트리에 자격 증명 · 연락처 · URL 을 담는 이름의 필드가 없음, (2) 출처 기록의 엔드포인트는 이름만 받고 URL · 질의 문자열 ·
// 연락처 모양이면 쓰기를 거부함, (3) 거부 오류 문구와 상태 트리 전체에 가짜 키 · 연락처 문자열이 0 번 나옴.
func TestStateInputsCarryNoSecrets(t *testing.T) {
	banned := []string{"key", "token", "secret", "password", "contact", "agent", "url", "email", "auth", "cookie", "session_id", "credential"}
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type, string)
	walk = func(rt reflect.Type, path string) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice || rt.Kind() == reflect.Map {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct || seen[rt] {
			return
		}
		seen[rt] = true
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			name := strings.ToLower(f.Name + " " + f.Tag.Get("json"))
			for _, b := range banned {
				if strings.Contains(name, b) {
					t.Errorf("input field %s.%s (%q) looks like it can carry a secret", path, f.Name, b)
				}
			}
			walk(f.Type, path+"."+f.Name)
		}
	}
	walk(reflect.TypeOf(StageInput{}), "StageInput")

	const fakeKey = "FAKEKEY9f8e7d6c5b4a"
	const fakeContact = "Jane Placeholder jane.placeholder@example.invalid"
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	for _, ep := range []string{
		"https://opendart.fss.or.kr/api/list.json?crtfc_key=" + fakeKey,
		"opendart/list.json?crtfc_key=" + fakeKey,
		fakeContact,
		"edgar/submissions " + fakeContact,
	} {
		root := t.TempDir()
		leaky := func(prev Ledger, day, stage string) (StageInput, error) {
			in, err := sup(prev, day, stage)
			in.Sources = []SourceRecord{{Endpoint: "official/candles", FetchedAt: "2027-01-04T15:45:00+09:00", SHA256: strings.Repeat("a", 64)}, {Endpoint: ep}}
			return in, err
		}
		err := Run(root, MarketKR, days[205], StageFills, days, leaky)
		if err == nil {
			t.Errorf("endpoint %q: want refusal", ep)
			continue
		}
		for _, s := range []string{fakeKey, "jane.placeholder", "Placeholder"} {
			if strings.Contains(err.Error(), s) {
				t.Errorf("refusal message carries %q: %v", s, err)
			}
			if strings.Contains(treeDigest(t, root), s) {
				t.Errorf("state tree carries %q", s)
			}
		}
		if _, err := os.Stat(filepath.Join(root, "days")); err == nil {
			_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					b, _ := os.ReadFile(p)
					for _, s := range []string{fakeKey, "jane.placeholder"} {
						if strings.Contains(string(b), s) {
							t.Errorf("%s carries %q", p, s)
						}
					}
				}
				return nil
			})
		}
	}
}

// TestStateRejectsSymlinkedTree 는 상태 트리의 days/<시장>/ 이나 단계 파일이 심링크면 verify · Run 이 따라가지 않고 오류임을 고정함
// (상태 밖을 읽거나 쓰지 않음). 대조: 같은 내용을 일반 파일 · 디렉터리로 두면 통과.
func TestStateRejectsSymlinkedTree(t *testing.T) {
	clean := realState(t)
	if _, err := Verify(clean); err != nil {
		t.Fatalf("control: %v", err)
	}
	t.Run("market dir symlink", func(t *testing.T) {
		root, outside := t.TempDir(), t.TempDir()
		copyTree(t, clean, root)
		kr := filepath.Join(root, "days", "KR")
		if err := os.Rename(kr, filepath.Join(outside, "KR")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(outside, "KR"), kr); err != nil {
			t.Fatal(err)
		}
		if _, err := Verify(root); err == nil || !strings.Contains(err.Error(), "days/KR is not a plain directory") {
			t.Errorf("Verify through symlinked days/KR = %v; want the plain-directory refusal", err)
		}
	})
	t.Run("stage file symlink", func(t *testing.T) {
		root, outside := t.TempDir(), t.TempDir()
		copyTree(t, clean, root)
		days, err := os.ReadDir(filepath.Join(root, "days", "US"))
		if err != nil || len(days) == 0 {
			t.Fatal(err)
		}
		p := filepath.Join(root, "days", "US", days[0].Name(), StageFills, "inputs.json")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		q := filepath.Join(outside, "inputs.json")
		if err := os.WriteFile(q, b, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(q, p); err != nil {
			t.Fatal(err)
		}
		if _, err := Verify(root); err == nil || !strings.Contains(err.Error(), "fills/inputs.json is not a regular file") {
			t.Errorf("Verify with a symlinked inputs.json (same bytes) = %v; want the regular-file refusal", err)
		}
	})
}

// TestStateRejectsMalformedTree 는 marketStages 가 깨진 날 디렉터리 모양을 각각 자기 문구로 거부함을 고정함:
// 날 디렉터리 안의 모르는 항목, 심링크 날 디렉터리(내용은 정상), 날짜가 아닌 날 디렉터리 이름(빈 디렉터리라도).
func TestStateRejectsMalformedTree(t *testing.T) {
	clean := realState(t)
	firstKR := func(t *testing.T, root string) string {
		days, err := os.ReadDir(filepath.Join(root, "days", "KR"))
		if err != nil || len(days) == 0 {
			t.Fatal(err)
		}
		return days[0].Name()
	}
	for _, c := range []struct {
		name   string
		break_ func(t *testing.T, root string)
		want   func(day string) string
	}{
		{"unknown entry in a day dir", func(t *testing.T, root string) {
			if err := os.WriteFile(filepath.Join(root, "days", "KR", firstKR(t, root), "notes.txt"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, func(day string) string { return "KR " + day + ": unknown entry \"notes.txt\"" }},
		{"symlinked day dir", func(t *testing.T, root string) {
			day := firstKR(t, root)
			p, outside := filepath.Join(root, "days", "KR", day), filepath.Join(t.TempDir(), day)
			if err := os.Rename(p, outside); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, p); err != nil {
				t.Fatal(err)
			}
		}, func(day string) string { return "state KR/" + day + " is not a directory" }},
		{"day dir that is not a date", func(t *testing.T, root string) {
			if err := os.Mkdir(filepath.Join(root, "days", "KR", "notadate"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, func(string) string { return "state KR/notadate:" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, clean, root)
			day := firstKR(t, root)
			c.break_(t, root)
			if _, err := Verify(root); err == nil || !strings.Contains(err.Error(), c.want(day)) {
				t.Errorf("Verify = %v; want an error containing %q", err, c.want(day))
			}
		})
	}
}

// TestStateRunRefusesBadArgsAndInputs 는 Run 의 인자 · 공급 입력 가드가 각자 자기 문구로 거부하고 트리를 바꾸지 않음을 고정함:
// 모르는 단계, 목록에 없는 날, 마지막 쓴 날이 목록에 없음, 입력의 날짜 · 시장이 다름, fills 입력에 분봉 없음, signals 입력에 분봉 있음,
// URL 모양 출처(?=@ 공백 없이 :// 만 있는 것).
func TestStateRunRefusesBadArgsAndInputs(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	base := t.TempDir()
	for _, st := range []string{StageFills, stageSignals} {
		if err := Run(base, MarketKR, days[205], st, days, sup); err != nil {
			t.Fatalf("Run %s: %v", st, err)
		}
	}
	edit := func(f func(in *StageInput)) Supplier {
		return func(prev Ledger, day, stage string) (StageInput, error) {
			in, err := sup(prev, day, stage)
			f(&in)
			return in, err
		}
	}
	for _, c := range []struct {
		name  string
		prep  bool // 먼저 days[206] fills 를 정상으로 씀(signals 대상용)
		day   string
		stage string
		list  []string
		sup   Supplier
		want  string
	}{
		{"unknown stage", false, days[206], "bogus", days, sup, `unknown stage "bogus"`},
		{"day not in the list", false, "2030-01-02", StageFills, days, sup, "KR 2030-01-02 is not in the trading-day list"},
		{"last written day not in the list", false, days[206], StageFills, days[206:], sup, "last written day " + days[205] + " is not in the trading-day list"},
		{"input for another day", false, days[206], StageFills, days, edit(func(in *StageInput) { in.Day.Date = days[207] }),
			"stage input is KR " + days[207] + " fills, want KR " + days[206] + " fills"},
		{"input for another market", false, days[206], StageFills, days, edit(func(in *StageInput) { in.Day.Market = MarketUS }),
			"stage input is US " + days[206] + " fills, want KR " + days[206] + " fills"},
		{"fills input without minute fills", false, days[206], StageFills, days, edit(func(in *StageInput) { in.Fills = nil }),
			"fills input has no minute fills"},
		{"signals input with minute fills", true, days[206], stageSignals, days, edit(func(in *StageInput) { in.Fills = &MinuteFills{} }),
			"signals input carries minute fills"},
		{"URL-shaped source endpoint", false, days[206], StageFills, days, edit(func(in *StageInput) {
			in.Sources = []SourceRecord{{Endpoint: "https://example.invalid/v1/quotes"}}
		}), "endpoint must be a bare name"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, base, root)
			if c.prep {
				if err := Run(root, MarketKR, days[206], StageFills, days, sup); err != nil {
					t.Fatal(err)
				}
			}
			before := treeDigest(t, root)
			if err := Run(root, MarketKR, c.day, c.stage, c.list, c.sup); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Run = %v; want an error containing %q", err, c.want)
			}
			if treeDigest(t, root) != before {
				t.Errorf("refused Run changed the tree")
			}
		})
	}
}

// TestStateWriteFilesSyncedRefusesExisting 는 writeFilesSynced 의 계약(O_EXCL — 이미 있는 파일 · 끊긴 심링크면 실패, 덮지 않음)을 직접 고정함.
// 생산 경로는 새 MkdirTemp 디렉터리에만 쓰므로 이 모양에 닿지 않음 — 함수 계약 자체를 못 박는 시험.
func TestStateWriteFilesSyncedRefusesExisting(t *testing.T) {
	files := [3][]byte{[]byte("new\n"), []byte("new\n"), []byte("new\n")}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "inputs.json"), []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeFilesSynced(dir, files); err == nil {
		t.Errorf("writeFilesSynced over an existing inputs.json succeeded")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "inputs.json")); string(b) != "old\n" {
		t.Errorf("existing inputs.json was overwritten: %q", b)
	}
	dir2, target := t.TempDir(), filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Symlink(target, filepath.Join(dir2, "inputs.json")); err != nil {
		t.Fatal(err)
	}
	if err := writeFilesSynced(dir2, files); err == nil {
		t.Errorf("writeFilesSynced through a dangling symlink succeeded")
	}
	if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("symlink target was created: %v", err)
	}
}
