package main

// verify_test.go 는 verify(tasks 3.8, design D8 「재현」)의 시험임: 저장된 inputs.json 만으로 signals · accounts 를 다시 계산해
// 바이트 동일한지 보고, 손댄 파일을 날 · 파일 · 계좌로 짚으며, 시계 · 네트워크 · 공식 클라이언트에 닿지 않음.

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// copyTree 는 src 를 dst 로 복사함(변조 시험마다 깨끗한 사본).
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		out := filepath.Join(dst, rel)
		if fi.IsDir() {
			return os.MkdirAll(out, 0o700)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func stagePath(root string, m Market, day, stage, file string) string {
	return filepath.Join(root, "days", string(m), day, stage, file)
}

// TestVerifyCleanStatePasses 는 Run 이 쓴 그대로의 상태가 검증을 통과하고 단계 수를 셈을 고정함(KR · US 각 3일 × 2단계).
func TestVerifyCleanStatePasses(t *testing.T) {
	root := realState(t)
	n, err := Verify(root)
	if err != nil || n != 12 {
		t.Fatalf("Verify = %d, %v; want 12 stages, nil", n, err)
	}
	// 계산 결과가 실제로 체결을 담는지(빈 계좌끼리 비교하면 검증이 공허함).
	b, err := os.ReadFile(stagePath(root, MarketKR, krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301], StageFills, "accounts.json"))
	if err != nil || !bytes.Contains(b, []byte(`"take_profit"`)) {
		t.Errorf("KR day 301 fills has no take-profit trade — verify would compare empty ledgers (%v)", err)
	}
}

// TestVerifyEmptyStateIsAnError 는 검증할 단계가 0 이면 통과가 아니라 오류임을 고정함(전칭 판정은 표본 0 에서 참이 됨).
func TestVerifyEmptyStateIsAnError(t *testing.T) {
	if n, err := Verify(t.TempDir()); err == nil {
		t.Errorf("Verify on an empty root = %d, nil; want an error", n)
	}
}

// TestVerifyCatchesTamper 는 손댄 상태를 각각 잡고 처음 갈린 날 · 파일 · 계좌를 말함을 고정함.
func TestVerifyCatchesTamper(t *testing.T) {
	clean := realState(t)
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	us := usWorld(t).sc.days
	flip := func(p, from, to string) func(t *testing.T) {
		return func(t *testing.T) {
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(b, []byte(from)) {
				t.Fatalf("%s has no %q", p, from)
			}
			if err := os.WriteFile(p, bytes.Replace(b, []byte(from), []byte(to), 1), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	cases := []struct {
		name   string
		tamper func(root string) func(t *testing.T)
		want   []string
	}{
		{"one byte in accounts cash of account B", func(root string) func(t *testing.T) {
			p := stagePath(root, MarketKR, kr[300], StageFills, "accounts.json")
			return func(t *testing.T) {
				b, _ := os.ReadFile(p)
				var acc StageAccounts
				if err := json.Unmarshal(b, &acc); err != nil {
					t.Fatal(err)
				}
				from := `"id":"B","cash":{"KR":"` + acc.Ledger.Accounts[1].Cash[MarketKR]
				last := from[len(from)-1]
				to := from[:len(from)-1] + string("0123456789"[(int(last-'0')+1)%10])
				flip(p, from, to)(t)
			}
		}, []string{"KR", kr[300], "fills/accounts.json", "계좌 B"}},
		{"one byte in signals", func(root string) func(t *testing.T) {
			return flip(stagePath(root, MarketKR, kr[299], stageSignals, "signals.json"), `"pass":true`, `"pass":fals`)
		}, []string{"KR", kr[299], "signals/signals.json"}},
		{"one byte in inputs (a minute price)", func(root string) func(t *testing.T) {
			return flip(stagePath(root, MarketKR, kr[301], StageFills, "inputs.json"), `"high":"1272"`, `"high":"1273"`)
		}, []string{"KR", kr[301], "fills/accounts.json"}},
		{"deleted signals.json", func(root string) func(t *testing.T) {
			p := stagePath(root, MarketUS, us[300], stageSignals, "signals.json")
			return func(t *testing.T) {
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
			}
		}, []string{"US", us[300], "signals/signals.json"}},
		{"deleted middle day dir", func(root string) func(t *testing.T) {
			return func(t *testing.T) {
				if err := os.RemoveAll(filepath.Join(root, "days", "KR", kr[300])); err != nil {
					t.Fatal(err)
				}
			}
		}, []string{"KR", kr[301]}},
		{"deleted middle signals stage", func(root string) func(t *testing.T) {
			return func(t *testing.T) {
				if err := os.RemoveAll(filepath.Join(root, "days", "KR", kr[300], stageSignals)); err != nil {
					t.Fatal(err)
				}
			}
		}, []string{"KR", kr[300], "signals"}},
		{"swapped day dirs", func(root string) func(t *testing.T) {
			return func(t *testing.T) {
				a, b := filepath.Join(root, "days", "US", us[299]), filepath.Join(root, "days", "US", us[300])
				tmp := filepath.Join(root, "swap")
				for _, mv := range [][2]string{{a, tmp}, {b, a}, {tmp, b}} {
					if err := os.Rename(mv[0], mv[1]); err != nil {
						t.Fatal(err)
					}
				}
			}
		}, []string{"US", us[299]}},
		{"reordered accounts", func(root string) func(t *testing.T) {
			p := stagePath(root, MarketKR, kr[301], StageFills, "accounts.json")
			return func(t *testing.T) {
				b, _ := os.ReadFile(p)
				var acc StageAccounts
				if err := json.Unmarshal(b, &acc); err != nil {
					t.Fatal(err)
				}
				acc.Ledger.Accounts[0], acc.Ledger.Accounts[1] = acc.Ledger.Accounts[1], acc.Ledger.Accounts[0]
				out, _ := json.Marshal(acc)
				if err := os.WriteFile(p, append(out, '\n'), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}, []string{"KR", kr[301], "fills/accounts.json", "계좌 A"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, clean, root)
			c.tamper(root)(t)
			_, err := Verify(root)
			if err == nil {
				t.Fatalf("tampered state passed verify")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("verify error %q does not name %q", err, w)
				}
			}
		})
	}
}

// offlineFiles 는 상태 · verify · report · 명령 분기 파일임 — 외부 호출 0 을 소스로 고정하는 대상.
var offlineFiles = []string{"state.go", "verify.go", "report.go", "cli.go"}

// TestOfflineFilesTouchNoClockNetworkOrClient 는 verify · report 와 상태 계층이 네트워크 · 프로세스 실행 · 공식 클라이언트 · 시계를
// 쓰지 않음을 AST 로 고정함(design D8 「report 는 상태 디렉터리만 읽고 외부 호출을 하지 않는다」, spec 「외부 호출을 해서는 안 된다」).
func TestOfflineFilesTouchNoClockNetworkOrClient(t *testing.T) {
	dir := officialToolDir(t)
	allowed := map[string]bool{
		"bytes": true, "crypto/sha256": true, "encoding/hex": true, "encoding/json": true, "errors": true, "fmt": true,
		"io": true, "io/fs": true, "math/big": true, "os": true, "path/filepath": true, "slices": true, "sort": true,
		"strconv": true, "strings": true, "time": true,
	}
	bannedSel := map[string]bool{"time.Now": true, "time.Since": true, "time.Until": true, "time.Sleep": true, "time.After": true, "time.Tick": true, "time.NewTimer": true, "time.NewTicker": true}
	bannedIdent := map[string]bool{"officialAdapter": true, "newOfficialAdapter": true, "officialOpen": true, "officialReader": true, "marketHoursBlocked": true}
	fset := token.NewFileSet()
	for _, name := range offlineFiles {
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, im := range f.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			if !allowed[p] {
				t.Errorf("%s imports %q (not in the offline allow list)", name, p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && bannedSel[id.Name+"."+x.Sel.Name] {
					t.Errorf("%s uses %s.%s at %s", name, id.Name, x.Sel.Name, fset.Position(x.Pos()))
				}
			case *ast.Ident:
				if bannedIdent[x.Name] {
					t.Errorf("%s references %s at %s", name, x.Name, fset.Position(x.Pos()))
				}
			}
			return true
		})
	}
}
