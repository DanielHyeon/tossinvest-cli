package main

// r1i_gate_test.go 는 외부 리뷰 셋째 묶음 지적 2(사람 회신 2026-12-17 「검증을 진입 조건으로」)의 시험임:
// verify 명령 · run(runCommand 클라이언트 열기 전 · Run 쓰기 전)이 같은 판정(verifyState)을 지나고, 갈리면 사유 글자
// (state_unreadable · state_mismatch · state_other_edition — 글자 그대로 단언)와 불일치 목록을 남기고 아무것도 쓰지 · 고치지 않음.
// 브리프 표(2부)의 행마다: 1 accounts · signals 고침 / 2 inputs 바뀜 / 3 중간 단계 못 읽음 / 4 다른 판 / 5 다른 시장 / 6 마지막 날 통째 삭제(못 잡음 — 그대로).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// r1iFakeStamp 는 시험이 지어낸 옛 판임(모양은 맞음 — 판 글자 · sha 는 실제 판이 아님).
var r1iFakeStamp = RulesStamp{Edition: "2000-01-01", SHA256: strings.Repeat("ab", 32)}

// r1iState 는 realState 와 같은 상태(KR · US 각 days[299..301] × 2단계)를 stamp 판으로 씀(nil 이면 지금 판).
func r1iState(t *testing.T, stamp *RulesStamp) string {
	t.Helper()
	if stamp != nil {
		s := *stamp
		stageRulesStamp = func() (RulesStamp, error) { return s, nil }
		defer func() { stageRulesStamp = rulesStamp }()
	}
	return realState(t)
}

// r1iBump 는 파일 p 의 첫 from 을 to 로 바꿈(없으면 시험 실패 — 변조가 공허하지 않게).
func r1iBump(t *testing.T, p, from, to string) {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), from) {
		t.Fatalf("%s has no %q", p, from)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), from, to, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
}

// r1iCashTamper 는 KR days[299] 체결 단계 accounts.json 의 계좌 B KR 현금 마지막 숫자를 하나 올림(해석은 됨) — 저장값 · 다시 계산한 값을 돌려줌.
func r1iCashTamper(t *testing.T, root string) (stored, recomputed string) {
	t.Helper()
	day := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[299]
	p := stagePath(root, MarketKR, day, StageFills, "accounts.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(b), `"id":"B","cash":{"KR":"`)
	if i < 0 {
		t.Fatal("no account B cash")
	}
	rest := string(b)[i+len(`"id":"B","cash":{"KR":"`):]
	orig := rest[:strings.IndexByte(rest, '"')]
	last := orig[len(orig)-1]
	bumped := orig[:len(orig)-1] + string("0123456789"[(int(last-'0')+1)%10])
	r1iBump(t, p, `"id":"B","cash":{"KR":"`+orig+`"`, `"id":"B","cash":{"KR":"`+bumped+`"`)
	return bumped, orig
}

// TestR1iVerifyReasonsAndList 는 verify 명령의 멈춤 사유 글자와 불일치 목록(항목 · 저장값 · 다시 계산한 값 순서)을 고정함 —
// 표 1 · 2 · 3 · 5 의 판정 층(run 쪽은 TestR1iRunRefusesBeforeOpening).
func TestR1iVerifyReasonsAndList(t *testing.T) {
	clean := realState(t)
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	us := usWorld(t).sc.days
	t.Run("accounts cash (row 1)", func(t *testing.T) {
		root := t.TempDir()
		copyTree(t, clean, root)
		stored, re := r1iCashTamper(t, root)
		_, err := Verify(root)
		if err == nil {
			t.Fatal("tampered state passed verify")
		}
		for _, w := range []string{"verify: state_mismatch: KR " + kr[299] + " fills/accounts.json 이 다시 계산한 값과 다름", "처음 갈린 곳: 계좌 B",
			"불일치 목록(처음 갈린 단계만 — 뒤 단계는 견주지 않음",
			`accounts.json ledger.accounts[1].cash.KR: 저장값 "` + stored + `" · 다시 계산한 값 "` + re + `"`} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("verify error %q lacks %q", err, w)
			}
		}
		if strings.Contains(err.Error(), stateOtherEdition) {
			t.Errorf("verify (no current edition) said %s: %v", stateOtherEdition, err)
		}
	})
	t.Run("signals (row 1)", func(t *testing.T) {
		root := t.TempDir()
		copyTree(t, clean, root)
		r1iBump(t, stagePath(root, MarketKR, kr[299], stageSignals, "signals.json"), `"pass":true`, `"pass":false`)
		_, err := Verify(root)
		if err == nil || !strings.Contains(err.Error(), "state_mismatch: KR "+kr[299]+" signals/signals.json") ||
			!strings.Contains(err.Error(), `signals.json [`) || !strings.Contains(err.Error(), "저장값 false · 다시 계산한 값 true") {
			t.Errorf("verify error %v, want state_mismatch on signals with a pass row", err)
		}
	})
	t.Run("inputs (row 2)", func(t *testing.T) {
		root := t.TempDir()
		copyTree(t, clean, root)
		r1iBump(t, stagePath(root, MarketKR, kr[301], StageFills, "inputs.json"), `"high":"1272"`, `"high":"1273"`)
		_, err := Verify(root)
		if err == nil || !strings.Contains(err.Error(), "state_mismatch: KR "+kr[301]+" fills/accounts.json") || !strings.Contains(err.Error(), "accounts.json inputs_sha256: 저장값 ") {
			t.Errorf("verify error %v, want state_mismatch naming inputs_sha256", err)
		}
	})
	t.Run("middle accounts unparseable (row 3)", func(t *testing.T) {
		root := t.TempDir()
		copyTree(t, clean, root)
		if err := os.WriteFile(stagePath(root, MarketKR, kr[300], StageFills, "accounts.json"), []byte("{\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Verify(root)
		if err == nil || !strings.Contains(err.Error(), "verify: state_unreadable: KR "+kr[300]+" fills/accounts.json") {
			t.Errorf("verify error %v, want state_unreadable on the middle accounts.json", err)
		}
	})
	t.Run("middle signals missing (row 3)", func(t *testing.T) {
		root := t.TempDir()
		copyTree(t, clean, root)
		if err := os.Remove(stagePath(root, MarketKR, kr[300], stageSignals, "signals.json")); err != nil {
			t.Fatal(err)
		}
		_, err := Verify(root)
		if err == nil || !strings.Contains(err.Error(), "verify: state_unreadable: KR "+kr[300]) || !strings.Contains(err.Error(), "signals/signals.json") {
			t.Errorf("verify error %v, want state_unreadable on the missing signals.json", err)
		}
	})
	t.Run("US stage (row 5)", func(t *testing.T) {
		root := t.TempDir()
		copyTree(t, clean, root)
		r1iBump(t, stagePath(root, MarketUS, us[299], StageFills, "accounts.json"), `"inputs_sha256":"`, `"inputs_sha256":"0`)
		_, err := Verify(root)
		if err == nil || !strings.Contains(err.Error(), "state_mismatch: US "+us[299]) {
			t.Errorf("verify error %v, want state_mismatch on US", err)
		}
	})
	r1i7TwoFilesDiffer(t)
}

// TestR1iDiffListCap 는 불일치 목록의 줄 상한(20) 경계와 「외 N건」 을 고정함.
func TestR1iDiffListCap(t *testing.T) {
	rows := func(n int) []string {
		var out []string
		for i := range n {
			out = append(out, "r"+string(rune('a'+i%26)))
		}
		return out
	}
	for _, c := range []struct {
		n, lines int
		more     string
	}{{0, 1, ""}, {20, 20, ""}, {21, 21, "… 외 1건"}, {45, 21, "… 외 25건"}} {
		got := diffListText(rows(c.n))
		ls := strings.Split(got, "\n")
		if len(ls)-1 != c.lines {
			t.Errorf("n=%d: %d rows, want %d\n%s", c.n, len(ls)-1, c.lines, got)
		}
		if c.more != "" && !strings.HasSuffix(got, "  - "+c.more) || c.more == "" && strings.Contains(got, "외 ") {
			t.Errorf("n=%d: tail %q, want %q", c.n, ls[len(ls)-1], c.more)
		}
	}
	// 실제 목록: 한 단계 accounts 를 통째로 다른 단계 것으로 바꾸면 줄이 상한을 넘음.
	clean := realState(t)
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	root := t.TempDir()
	copyTree(t, clean, root)
	b, err := os.ReadFile(stagePath(root, MarketKR, kr[301], StageFills, "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stagePath(root, MarketKR, kr[299], StageFills, "accounts.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Verify(root)
	if err == nil || strings.Count(err.Error(), "\n  - ") != stateDiffMax+1 || !strings.Contains(err.Error(), "  - … 외 ") {
		t.Errorf("whole-file swap: verify error lines %d, want %d rows + 외 N건\n%v", strings.Count(errString(err), "\n  - "), stateDiffMax, err)
	}
	r1i7ValueCap(t)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestR1iRunRefusesBeforeOpening 는 run 이 공시 세션 · 공식 클라이언트를 열기 전(HTTP 0)에 상태 전체를 검증하고, 갈리면 사유 글자로 멈추며
// 상태 폴더의 파일 목록 · 바이트를 바꾸지 않음을 고정함(표 1 · 2 · 3 · 4 · 5). 대조: 고치지 않은 상태 · 판만 다른 상태는 검증을 지나 클라이언트를 엶.
func TestR1iRunRefusesBeforeOpening(t *testing.T) {
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	us := usWorld(t).sc.days
	clean := realState(t)
	stamped := r1iState(t, &r1iFakeStamp)
	cur, err := rulesStamp()
	if err != nil {
		t.Fatal(err)
	}
	next := "2026-03-02" // KR days[301] 뒤 월요일 — 실행 날짜(검증 뒤 단계에서는 공급자 오류로 끝남)
	if next <= kr[301] {
		t.Fatalf("next %s is not after %s", next, kr[301])
	}
	for _, c := range []struct {
		name   string
		from   string
		tamper func(t *testing.T, root string)
		want   []string // nil = 검증을 지나 클라이언트를 엶
	}{
		{"clean", clean, func(*testing.T, string) {}, nil},
		{"other edition, same bytes (passes)", stamped, func(*testing.T, string) {}, nil},
		{"accounts (row 1)", clean, func(t *testing.T, root string) { r1iCashTamper(t, root) },
			[]string{"run refused — state_mismatch: KR " + kr[299] + " fills/accounts.json", "ledger.accounts[1].cash.KR: 저장값 "}},
		{"signals (row 1)", clean, func(t *testing.T, root string) {
			r1iBump(t, stagePath(root, MarketKR, kr[299], stageSignals, "signals.json"), `"pass":true`, `"pass":false`)
		}, []string{"run refused — state_mismatch: KR " + kr[299] + " signals/signals.json"}},
		{"inputs (row 2)", clean, func(t *testing.T, root string) {
			r1iBump(t, stagePath(root, MarketKR, kr[300], StageFills, "inputs.json"), `"date":"`+kr[300]+`"`, `"date":"`+kr[300]+`" `)
		}, []string{"run refused — state_mismatch: KR " + kr[300] + " fills/accounts.json", "inputs_sha256"}},
		{"middle unreadable (row 3)", clean, func(t *testing.T, root string) {
			if err := os.WriteFile(stagePath(root, MarketKR, kr[300], stageSignals, "accounts.json"), []byte("not json"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, []string{"run refused — state_unreadable: KR " + kr[300]}},
		{"other edition, bytes differ (row 4)", stamped, func(t *testing.T, root string) { r1iCashTamper(t, root) },
			[]string{"run refused — state_other_edition: KR " + kr[299] + " fills/accounts.json",
				"이 단계를 쓴 규칙 판 2000-01-01 (sha256 " + r1iFakeStamp.SHA256 + ")", "지금 판 " + cur.Edition + " (sha256 " + cur.SHA256 + ")",
				"이어 가려면 새 상태 폴더에서 다시 시작: --state ", "-rules-" + cur.Edition, "ledger.accounts[1].cash.KR"}},
		{"same edition, bytes differ is not other edition (row 4 contrast)", clean, func(t *testing.T, root string) { r1iCashTamper(t, root) },
			[]string{"state_mismatch"}},
		{"old record without stamp, bytes differ (row 4)", clean, func(t *testing.T, root string) {
			p := stagePath(root, MarketKR, kr[299], StageFills, "inputs.json")
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			i := strings.LastIndex(string(b), `,"rules":`)
			if i < 0 {
				t.Fatal("no rules member")
			}
			if err := os.WriteFile(p, []byte(string(b[:i])+"}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			r1iCashTamper(t, root)
		}, []string{"run refused — state_other_edition: KR " + kr[299], "이 단계를 쓴 규칙 판 없음(판 기록 전 옛 기록)"}},
		{"other market US (row 5)", clean, func(t *testing.T, root string) {
			r1iBump(t, stagePath(root, MarketUS, us[300], stageSignals, "accounts.json"), `"inputs_sha256":"`, `"inputs_sha256":"0`)
		}, []string{"run refused — state_mismatch: US " + us[300]}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRunWorld(t, []string{next})
			if err := os.MkdirAll(w.state, 0o700); err != nil {
				t.Fatal(err)
			}
			copyTree(t, c.from, w.state)
			c.tamper(t, w.state)
			before := treeDigest(t, w.state)
			rc, out, errOut := w.run(t, atKST(next, 15, 45), "--market", "KR", "--date", next, "--stage", "fills")
			if c.want == nil {
				if strings.Contains(errOut, "state_") || w.opened != 1 {
					t.Errorf("rc %d err %q opened %d — want verification passed and the client opened", rc, errOut, w.opened)
				}
				return
			}
			if rc != 1 || w.opened != 0 || w.discOpens != 0 || w.f.hitCount() != 0 {
				t.Errorf("rc %d opened %d disc %d hits %d — want refusal before any client (out %q err %q)", rc, w.opened, w.discOpens, w.f.hitCount(), out, errOut)
			}
			for _, s := range c.want {
				if !strings.Contains(errOut, s) {
					t.Errorf("err %q lacks %q", errOut, s)
				}
			}
			if strings.Contains(c.name, "row 4)") && !strings.Contains(errOut, filepath.Clean(w.state)+"-rules-"+cur.Edition) {
				t.Errorf("err %q does not propose %s", errOut, filepath.Clean(w.state)+"-rules-"+cur.Edition)
			}
			if after := treeDigest(t, w.state); after != before {
				t.Errorf("refused run changed the state tree")
			}
			if _, err := os.Stat(filepath.Clean(w.state) + "-rules-" + cur.Edition); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("refused run created the proposed folder (%v)", err)
			}
		})
	}
}

// TestR1iRunAndVerifyChangeNothing 는 거부된 Run(쓰는 함수 — 시험이 바로 부르는 층) · verify 뒤 상태 폴더의 파일 목록 · 바이트가 그대로임을 고정함(사람 「불일치는 고치지 않는다」).
func TestR1iRunAndVerifyChangeNothing(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	root := t.TempDir()
	runDays(t, root, w, 299, 300) // 다음 단계(301 체결)가 순서상 정상인 상태 — 거부 까닭이 검증뿐이게
	r1iCashTamper(t, root)
	before := treeDigest(t, root)
	err := Run(root, MarketKR, w.sc.days[301], StageFills, w.sc.days, w.supplier(t))
	if err == nil || !strings.Contains(err.Error(), "state_mismatch") {
		t.Errorf("Run on a tampered state = %v, want state_mismatch", err)
	}
	if _, err := Verify(root); err == nil {
		t.Errorf("verify passed a tampered state")
	}
	if treeDigest(t, root) != before {
		t.Errorf("refused Run / verify changed the state tree")
	}
}

// TestR1iRunWritesFromVerifiedLedger 는 Run 이 검증이 다시 계산한 원장으로 이어 쓰고 파일을 다시 읽지 않음을 고정함:
// 검증이 끝난 순간(trace "verified") 마지막 단계 accounts.json 을 바꿔 두면, 파일을 다시 읽는 Run 은 바뀐 현금으로 이어 써서
// 원래 바이트로 되돌린 뒤의 검증이 갈림. 검증한 원장으로 이어 쓰면 되돌린 뒤 검증이 통과함.
func TestR1iRunWritesFromVerifiedLedger(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	root := t.TempDir()
	runDays(t, root, w, 299, 300)
	p := stagePath(root, MarketKR, w.sc.days[300], stageSignals, "accounts.json")
	orig, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	swapped := false
	stateTrace = func(op, path string) {
		if op != "verified" || swapped {
			return
		}
		swapped = true
		s := string(orig)
		i := strings.Index(s, `"id":"A","cash":{"KR":"`)
		if i < 0 {
			t.Fatal("no account A cash")
		}
		j := i + len(`"id":"A","cash":{"KR":"`)
		if err := os.WriteFile(p, []byte(s[:j]+"9"+s[j:]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { stateTrace = nil })
	if err := Run(root, MarketKR, w.sc.days[301], StageFills, w.sc.days, w.supplier(t)); err != nil {
		t.Fatal(err)
	}
	stateTrace = nil
	if !swapped {
		t.Fatal("trace \"verified\" never fired — Run did not verify before writing")
	}
	if err := os.WriteFile(p, orig, 0o600); err != nil {
		t.Fatal(err)
	}
	if n, err := Verify(root); err != nil || n != 5 {
		t.Errorf("Verify after restoring = %d, %v — Run continued from the re-read (swapped) file, not the verified ledger", n, err)
	}
}

// TestR1iRunEmptyStatePasses 는 단계 0 인 상태를 run 이 통과시킴(첫 실행)과 verify 명령은 여전히 오류임을 같이 고정함.
func TestR1iRunEmptyStatePasses(t *testing.T) {
	if vs, n, err := verifyState(t.TempDir(), nil); err != nil || n != 0 || len(vs[MarketKR].refs) != 0 {
		t.Errorf("verifyState(empty) = %d, %v", n, err)
	}
	if _, err := Verify(t.TempDir()); err == nil {
		t.Errorf("Verify(empty) passed")
	}
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	root := t.TempDir()
	if err := Run(root, MarketKR, w.sc.days[299], StageFills, w.sc.days, w.supplier(t)); err != nil {
		t.Errorf("Run on an empty state = %v", err)
	}
}
