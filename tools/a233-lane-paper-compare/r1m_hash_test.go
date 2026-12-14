package main

// r1m_hash_test.go 는 R1m ①′ 의 시험임(사람 회신 D10 118 A 「해시는 입력만 덮고, 판은 그 옆 칸에 따로 적는다」):
// accounts.json 의 inputs_sha256 = inputs.json 바이트에서 규칙 판 멤버(rules)만 바이트로 뺀 것의 SHA-256(stageInputsHash).
// ⓐ 판만 다른 같은 입력 → 해시 · accounts.json 같음 ⓑ rules 밖 한 바이트 → 해시가 달라져 verify 가 잡음
// ⓒ 판 없는 옛 기록의 해시 = 받은 바이트 그대로(기대 해시는 sha256sum 으로 잰 글자) ⓓ Run 이 쓰는 모양이 아닌 판 자리 거절
// ⓔ 판 도장만 바꾼 inputs.json 은 이제 verify 가 통과시킴(해시가 판을 안 덮은 결과 — 숨기지 않음).

import (
	"os"
	"strings"
	"testing"
)

// r1mStage 는 quietWorld 의 한 체결 단계 입력임(새 원장에서 바로 computeStage 가 받는 단계).
func r1mStage(t *testing.T) StageInput {
	t.Helper()
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	in, err := sup(NewLedger(), days[200], StageFills)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

// r1mCompute 는 raw 를 computeStage 로 계산해 accounts.json 바이트를 돌려줌.
func r1mCompute(t *testing.T, in StageInput, raw []byte) ([]byte, error) {
	t.Helper()
	files, _, err := computeStage(NewLedger(), MarketKR, in.Day.Date, in.Stage, raw)
	return files[2], err
}

// TestR1mInputsHashIgnoresStamp 는 ⓐ 를 고정함: 같은 입력에 판이 없음 · 판 A · 판 B 를 실어도 accounts.json(inputs_sha256 포함)이 바이트로 같음.
// inputs.json 은 판 멤버만큼 다름(판은 그 옆 칸에 그대로 남음).
func TestR1mInputsHashIgnoresStamp(t *testing.T) {
	in := r1mStage(t)
	var accs [][]byte
	var raws []string
	for _, s := range []*RulesStamp{nil, fakeStamp("2027-01-01", "a"), fakeStamp("2027-02-02", "b")} {
		in.Rules = s
		raw, err := encodeJSON(in)
		if err != nil {
			t.Fatal(err)
		}
		acc, err := r1mCompute(t, in, raw)
		if err != nil {
			t.Fatal(err)
		}
		accs = append(accs, acc)
		raws = append(raws, string(raw))
	}
	if string(accs[0]) != string(accs[1]) || string(accs[1]) != string(accs[2]) {
		t.Errorf("accounts.json differs by rules stamp:\n%.120s\n%.120s\n%.120s", accs[0], accs[1], accs[2])
	}
	if raws[0] == raws[1] || raws[1] == raws[2] {
		t.Errorf("inputs.json should still carry the stamp")
	}
}

// TestR1mInputsHashCoversInputBytes 는 ⓑ 를 고정함: 판이 찍힌 단계의 inputs.json 에서 rules 밖 한 바이트(맨 앞 { 뒤 공백 하나 —
// 결과에 안 닿는 바이트)를 바꾸면 다시 계산한 accounts.json 의 inputs_sha256 이 저장본과 달라 verify 가 잡음(지금 약속 유지).
func TestR1mInputsHashCoversInputBytes(t *testing.T) {
	old := fakeStamp("2026-01-01", "b")
	root, used := stampChain(t, []*RulesStamp{old, old, old, old, old, old})
	p := stagePath(root, MarketKR, used[1], stageSignals, "inputs.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append([]byte("{ "), b[1:]...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(root); err == nil || !strings.Contains(err.Error(), "accounts.json 이 다시 계산한 값과 다름") {
		t.Errorf("Verify err %v, want accounts.json mismatch", err)
	}
}

// TestR1mVerifyPassesStampOnlyEdit 는 ⓔ 를 고정함: 판 도장(판 글자 · sha)만 다른 모양 맞는 값으로 바꾼 inputs.json 은 이제 verify 가 통과시킴.
// 해시가 판을 덮지 않게 한 결과(D10 118 A)라 숨기지 않고 시험으로 적음 — 판 모양 검사(checkRulesStamp)는 그대로라 모양이 틀린 판은 여전히 거절됨
// (TestRulesStampInjectionRefused).
func TestR1mVerifyPassesStampOnlyEdit(t *testing.T) {
	old := fakeStamp("2026-01-01", "b")
	root, used := stampChain(t, []*RulesStamp{old, old, old, old, old, old})
	p := stagePath(root, MarketKR, used[1], stageSignals, "inputs.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	nb := strings.Replace(string(b), `"edition":"2026-01-01","sha256":"`+strings.Repeat("b", 64)+`"`, `"edition":"2099-12-31.x","sha256":"`+strings.Repeat("c", 64)+`"`, 1)
	if nb == string(b) {
		t.Fatal("stamp not found")
	}
	if err := os.WriteFile(p, []byte(nb), 0o600); err != nil {
		t.Fatal(err)
	}
	if n, err := Verify(root); err != nil || n != 6 {
		t.Errorf("Verify = %d, %v, want 6 stages passing (stamp is outside the input hash)", n, err)
	}
}

// TestR1mInputsHashStampShapeRefused 는 ⓓ 를 고정함: 판이 있는데 Run 이 쓰는 모양(마지막 멤버 `,"rules":{…}}` + 줄바꿈)이 아니면
// 가드 고유 문구로 거절함 — 다른 자리 · 두 번 · 공백이 낌 · 줄바꿈 없음. Run 이 쓴 모양은 통과.
func TestR1mInputsHashStampShapeRefused(t *testing.T) {
	in := r1mStage(t)
	in.Rules = fakeStamp("2027-01-01", "a")
	raw, err := encodeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	member := `"rules":{"edition":"2027-01-01","sha256":"` + strings.Repeat("a", 64) + `"}`
	if !strings.HasSuffix(s, ","+member+"}\n") {
		t.Fatalf("run shape changed: %.80s", s[len(s)-80:])
	}
	body := strings.TrimSuffix(s, ","+member+"}\n") // 판 멤버 앞까지(닫는 괄호 없음)
	const notLast, twice = "rules stamp is not the run-written last member", "rules stamp appears more than once"
	other := `"rules":{"edition":"2027-02-02","sha256":"` + strings.Repeat("b", 64) + `"}`
	for _, c := range []struct {
		name, raw, want string
	}{
		{"run shape", s, ""},
		{"first member", "{" + member + "," + body[1:] + "}\n", notLast},
		{"twice", body + "," + other + "," + member + "}\n", twice},
		{"space after colon", body + `,"rules": ` + member[len(`"rules":`):] + "}\n", notLast},
		{"space before brace", body + "," + member + " }\n", notLast},
		{"no newline", body + "," + member + "}", notLast},
	} {
		_, err := r1mCompute(t, in, []byte(c.raw))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: err %v, want pass", c.name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: err %v, want %q", c.name, err, c.want)
		}
	}
}

// r1mOldStage 는 판 표기 전 모양의 체결 단계 inputs.json 바이트임(지어낸 날짜 · 종목 없음 — 옛 코드의 encodeJSON 이 쓰는 모양 그대로).
const r1mOldStage = `{"stage":"fills","day":{"market":"KR","date":"2027-01-04","trading_days":["2027-01-04"],"index_daily":null,"daily":null,"candidates_a":null,"candidates_b":null,"dividends":null},"fills":{"Cal":{"market":"KR","day":"2027-01-04","open":"09:00","close":"15:30"},"Index":null,"Stocks":{}},"sources":null,"fin_results":null,"shares_missing":null,"shares_substituted":null,"earnings":null,"form4":null,"lane_a_scores":null}` + "\n"

// TestR1mInputsHashOldRecordUnchanged 는 ⓒ 를 고정함: 판 없는 옛 기록의 inputs_sha256 은 받은 바이트 그대로의 SHA-256(다시 인코딩하지 않음).
// 기대 해시는 같은 바이트를 sha256sum 으로 잰 글자(실행 중 계산한 값끼리 비교하지 않음). 공백 하나를 끼운 사본(결과에 안 닿는 바이트)도
// 그 바이트의 해시여야 함 — 다시 인코딩해서 해시하면 두 해시가 같아져 verify 가 그 바이트 변경을 못 잡음.
func TestR1mInputsHashOldRecordUnchanged(t *testing.T) {
	for _, c := range []struct {
		name, raw, want string
	}{
		{"as written", r1mOldStage, "72173875643ac3460f9bc2b5dc5c12ae5ef4a01cc9905e3259af2f4530a9c839"},
		{"one space", "{ " + r1mOldStage[1:], "84fbb142c598d2a9e60d489fbe48541f0f3281ddf2f8079a2d74b05ddf7396d9"},
	} {
		files, _, err := computeStage(NewLedger(), MarketKR, "2027-01-04", StageFills, []byte(c.raw))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if want := `{"inputs_sha256":"` + c.want + `"`; !strings.HasPrefix(string(files[2]), want) {
			t.Errorf("%s: accounts.json %.90s, want prefix %s", c.name, files[2], want)
		}
	}
}
