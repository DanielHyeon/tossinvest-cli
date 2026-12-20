package main

// r1l2_edition_prefix_test.go 는 「다른 판」 판정(verify_gate.go otherEditionTail 의 찍힌 판 ↔ 지금 판 비교)이 판 글자를 앞부분 관계로
// 느슨하게 견주지 않는지 고정하는 시험임(시험 전용 — 생산 0줄).
// 까닭: 이번 판 올림 2026-12-20 → 2026-12-20b 는 앞 판 글자가 새 판 글자의 앞부분인 첫 사례임. 그런데 기존 픽스처는 전혀 다른 글자(2000-01-01)와
// 「글자 같고 sha256 다름」 뿐이라, 「찍힌 판 글자가 지금 판 글자의 앞부분이면 같은 판」 으로 바꾼 변이(Manager 독립 변이 P8, 2026-12-20)가 살아남았음.
// 판 글자는 손으로 적지 않고 rulesStamp() 의 지금 판 글자에서 만듦 — 판을 또 올려도 같은 모양(앞부분 · 뒤에 한 글자 더)을 그대로 잼.
// sha256 은 지금 판과 같게 둠 — 판 글자만 다른 모양이어야 「글자 관계를 느슨하게 보는」 변이가 드러남(sha 도 다르면 sha 비교가 대신 잡음).
// 두 호출 자리(다시 계산 실패 judgeState · 바이트 다름 stageDiffError)를 다 지나고, verify(지금 판 nil)는 같은 모양도 손상 사유 그대로임(r1k2 와 같은 틀).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestR1l2EditionPrefixIsAnotherEdition 은 찍힌 판 글자가 지금 판 글자의 앞부분이거나(앞 판 꼴) 지금 판 글자 뒤에 한 글자를 더 붙인 것이고
// sha256 은 같은 단계가 run 에서 state_other_edition 이며, verify 에서는 손상 사유임을 두 호출 자리에서 고정함.
func TestR1l2EditionPrefixIsAnotherEdition(t *testing.T) {
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	cur, err := rulesStamp()
	if err != nil {
		t.Fatal(err)
	}
	// 앞부분 = 지금 판 글자에서 끝 한 글자를 뺀 것(지금은 2026-12-20b → 2026-12-20, 바로 앞 판과 같은 글자) · 뒤에 붙임 = 지금 판 글자 + 한 글자.
	prefix := RulesStamp{Edition: cur.Edition[:len(cur.Edition)-1], SHA256: cur.SHA256}
	longer := RulesStamp{Edition: cur.Edition + "b", SHA256: cur.SHA256}
	// 공허 방지 — 픽스처가 정말 「글자만 앞부분 관계로 다르고 sha256 은 같은」 모양이고 판 모양 검사를 지나는지 먼저 확인함
	// (모양이 틀리면 otherEditionTail 이 판을 견주기 전에 손상으로 돌려 아래 단언이 다른 갈래를 잼).
	switch {
	case prefix.Edition == "" || prefix.Edition == cur.Edition || !strings.HasPrefix(cur.Edition, prefix.Edition):
		t.Fatalf("prefix fixture is not a proper non-empty prefix: cur %q, prefix %q", cur.Edition, prefix.Edition)
	case longer.Edition == cur.Edition || !strings.HasPrefix(longer.Edition, cur.Edition) || len(longer.Edition) > rulesEditionMax:
		t.Fatalf("longer fixture is not cur plus one char within %d bytes: cur %q, longer %q", rulesEditionMax, cur.Edition, longer.Edition)
	case prefix.SHA256 != cur.SHA256 || longer.SHA256 != cur.SHA256:
		t.Fatalf("fixture sha256 differs from cur: cur %s, prefix %s, longer %s", cur.SHA256, prefix.SHA256, longer.SHA256)
	}
	for _, s := range []RulesStamp{prefix, longer} {
		if err := checkRulesStamp(&s, MarketKR, kr[299], StageFills); err != nil {
			t.Fatalf("fixture stamp %+v fails the shape check: %v", s, err)
		}
	}
	stamps := map[string]RulesStamp{"stamped edition is a prefix of cur": prefix, "cur is a prefix of stamped edition": longer}
	states := map[string]string{}
	for name, s := range stamps {
		states[name] = r1iState(t, &s)
	}
	// 픽스처의 판이 실제로 단계에 찍혔는지 확인함(찍히지 않으면 아래 단언이 다른 모양을 잼).
	for name, root := range states {
		b, err := os.ReadFile(stagePath(root, MarketKR, kr[299], StageFills, "inputs.json"))
		if err != nil {
			t.Fatal(err)
		}
		s := stamps[name]
		if !strings.Contains(string(b), `,"rules":{"edition":"`+s.Edition+`","sha256":"`+s.SHA256+`"}}`) {
			t.Fatalf("%s: inputs.json does not carry stamp %+v", name, s)
		}
	}
	paths := []struct {
		name   string
		tamper func(t *testing.T, root string)
		head   string // 사유 글자 뒤 「: 」 다음에 오는 머리
		damage string // 판으로 가르지 않을 때의 손상 사유 글자
	}{
		{"recompute fails", func(t *testing.T, root string) { r1k2BreakInput(t, root, kr[299]) },
			"KR " + kr[299] + " fills: 다시 계산 실패: ", "state_unreadable"},
		{"bytes differ", func(t *testing.T, root string) { r1iCashTamper(t, root) },
			"KR " + kr[299] + " fills/accounts.json 이 다시 계산한 값과 다름", "state_mismatch"},
	}
	for _, p := range paths {
		for _, c := range []struct {
			state string
			run   bool // true = run(지금 판 cur 를 넘김), false = verify(nil)
		}{
			{"stamped edition is a prefix of cur", true},
			{"cur is a prefix of stamped edition", true},
			{"stamped edition is a prefix of cur", false},
			{"cur is a prefix of stamped edition", false},
		} {
			cmd := map[bool]string{true: "run", false: "verify"}[c.run]
			t.Run(p.name+"/"+c.state+"/"+cmd, func(t *testing.T) {
				root := t.TempDir()
				copyTree(t, states[c.state], root)
				p.tamper(t, root)
				var arg *RulesStamp
				if c.run {
					arg = &cur
				}
				_, _, err := verifyState(root, arg)
				if err == nil {
					t.Fatal("tampered state passed")
				}
				msg := err.Error()
				was := stamps[c.state]
				var want, not []string
				if c.run {
					// run 은 판 글자가 앞부분 관계여도 다른 판으로 가름 — 두 판 글자 · 해시와 지금 판 글자로 된 제안 폴더를 글자 그대로 견줌.
					want = []string{"state_other_edition: " + p.head,
						" — 이 단계를 쓴 규칙 판 " + was.Edition + " (sha256 " + was.SHA256 + ") · 지금 판 " + cur.Edition + " (sha256 " + cur.SHA256 + ")",
						" — 이어 가려면 새 상태 폴더에서 다시 시작: --state " + filepath.Clean(root) + "-rules-" + cur.Edition}
					not = []string{"state_unreadable", "state_mismatch"}
				} else {
					// verify 는 판을 견주지 않으므로 손상 사유 + 찍힌 판 단서(rulesStampNote)뿐임.
					want = []string{p.damage + ": " + p.head, " — 이 단계에 찍힌 규칙 판 " + was.Edition + " (sha256 " + was.SHA256[:12] + ")"}
					not = []string{"state_other_edition", "이 단계를 쓴 규칙 판", "-rules-"}
				}
				if !strings.HasPrefix(msg, want[0]) {
					t.Errorf("err %q does not start with %q", msg, want[0])
				}
				for _, w := range want[1:] {
					if !strings.Contains(msg, w) {
						t.Errorf("err %q lacks %q", msg, w)
					}
				}
				for _, n := range not {
					if strings.Contains(msg, n) {
						t.Errorf("err %q says %q", msg, n)
					}
				}
			})
		}
	}
}
