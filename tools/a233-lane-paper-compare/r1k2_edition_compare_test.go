package main

// r1k2_edition_compare_test.go 는 「다른 판」 판정(verify_gate.go otherEditionTail 의 찍힌 판 ↔ 지금 판 비교)이 판 글자와 sha256 을
// **둘 다** 견주는지 고정하는 시험임(Manager 독립 변이 r1k 검증 2026-12-20 의 생존 Q6 「판 글자만」 · Q7 「sha256 만」 을 닫음 — 시험 전용).
// 판 = 판 글자 + 거울 sha256(D10 111 (ㄱ)): 규칙 상수를 바꾸고 판 글자를 안 올린 코드가 쓴 단계는 판 글자가 같고 sha256 만 다름 —
// 그 단계도 run 에서는 다른 판(state_other_edition)이어야 함. 지금 픽스처는 둘 다 다른 판(r1iFakeStamp)과 둘 다 같은 판(realState)뿐이었음.
// 다시 계산 실패 길(judgeState)과 바이트 다름 길(stageDiffError) 두 호출 자리를 다 지남 — 한 길만 재면 다른 길의 인자 배관이 안 잡힘.
// verify(지금 판 없음)는 판을 견주지 않으므로 같은 모양도 손상 사유 그대로(D10 132 (라)). 사유 글자는 상수 이름이 아니라 글자 그대로 단언(D10 132).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// r1k2BreakInput 은 KR day 체결 inputs.json 의 단계를 신호로 바꿈 — JSON 과 판 모양은 그대로인데 다시 계산이 실패함(TestR1iRecomputeFailureEdition 과 같은 변조).
func r1k2BreakInput(t *testing.T, root, day string) {
	t.Helper()
	r1iBump(t, stagePath(root, MarketKR, day, StageFills, "inputs.json"), `"stage":"fills"`, `"stage":"signals"`)
}

// TestR1k2EditionComparesBothParts 는 판 글자 · sha256 가운데 한 칸만 지금 판과 다른 단계가 run 에서 state_other_edition 이고,
// 두 칸 다 같으면 손상 사유이며, verify 에서는 한 칸만 다른 모양도 손상 사유임을 두 호출 자리(다시 계산 실패 · 바이트 다름)에서 고정함.
func TestR1k2EditionComparesBothParts(t *testing.T) {
	kr := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days
	cur, err := rulesStamp()
	if err != nil {
		t.Fatal(err)
	}
	// 한 칸만 다른 판 둘 — 공허하지 않게 「같은 칸은 같고 다른 칸은 다름」 을 먼저 확인함.
	sameEdition := RulesStamp{Edition: cur.Edition, SHA256: strings.Repeat("ab", 32)}
	sameSHA := RulesStamp{Edition: "2000-01-01", SHA256: cur.SHA256}
	if sameEdition.SHA256 == cur.SHA256 || sameSHA.Edition == cur.Edition {
		t.Fatalf("fixture stamps are not one-field-off: cur %+v, %+v, %+v", cur, sameEdition, sameSHA)
	}
	states := map[string]string{
		"same edition, sha differs": r1iState(t, &sameEdition),
		"same sha, edition differs": r1iState(t, &sameSHA),
		"both same":                 realState(t),
	}
	stamps := map[string]RulesStamp{"same edition, sha differs": sameEdition, "same sha, edition differs": sameSHA, "both same": cur}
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
			other bool // state_other_edition 이어야 하는지
		}{
			{"same edition, sha differs", true, true},
			{"same sha, edition differs", true, true},
			{"both same", true, false},
			{"same edition, sha differs", false, false},
			{"same sha, edition differs", false, false},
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
				if c.other {
					want = []string{"state_other_edition: " + p.head,
						" — 이 단계를 쓴 규칙 판 " + was.Edition + " (sha256 " + was.SHA256 + ") · 지금 판 " + cur.Edition + " (sha256 " + cur.SHA256 + ")",
						" — 이어 가려면 새 상태 폴더에서 다시 시작: --state " + filepath.Clean(root) + "-rules-" + cur.Edition}
					not = []string{"state_unreadable", "state_mismatch"}
				} else {
					// 판으로 가르지 않으면 손상 사유 + 찍힌 판 단서(rulesStampNote — 지금 판과 견주지 않음)뿐임.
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
