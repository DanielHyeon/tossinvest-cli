package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rules_stamp_test.go 는 R1 2부(판 표기, 사람 결정 D10 111)의 시험임: 단계 기록(inputs.json) · run 출력 · 리포트 머리 · verify 오류에
// 규칙 판(판 글자 + 거울 바이트 SHA-256)이 찍히는지와, 판 없는 옛 기록 · 판이 섞인 사슬 · 모양이 틀린 판을 어떻게 다루는지를 고정함.
// 종목 · 값은 지어낸 것(quietWorld · runWorld 픽스처).

// stampLabel 은 시험 쪽 기대 표기임(생산 label 을 부르지 않음 — 같은 함수로 기대값을 만들면 순환).
func stampLabel(s RulesStamp) string { return s.Edition + " (sha256 " + s.SHA256[:12] + ")" }

// codeStamp 는 지금 코드의 판임(생산 rulesStamp 를 그대로 부름 — seam 을 거치지 않음).
func codeStamp(t *testing.T) RulesStamp {
	t.Helper()
	s, err := rulesStamp()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// stageRulesOf 는 단계의 inputs.json 을 읽어 판 필드를 돌려줌.
func stageRulesOf(t *testing.T, root string, m Market, day, stage string) *RulesStamp {
	t.Helper()
	b, err := os.ReadFile(stagePath(root, m, day, stage, "inputs.json"))
	if err != nil {
		t.Fatal(err)
	}
	var in StageInput
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	return in.Rules
}

// writeComputed 는 computeStage 로 계산한 단계를 그대로 씀(inputs_sha256 이 맞는 픽스처 — Verify 가 통과해야 하는 사슬용).
func writeComputed(t *testing.T, root string, m Market, day, stage string, in StageInput, prev Ledger) Ledger {
	t.Helper()
	raw, err := encodeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	files, next, err := computeStage(prev, m, day, stage, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeStage(root, m, day, stage, files); err != nil {
		t.Fatal(err)
	}
	return next
}

// stampChain 은 quietWorld 의 연속 세 거래일(체결 · 신호 6 단계)을 computeStage 로 쓰고, 단계마다 stamps[i] 를 판으로 실음(nil = 판 없음).
func stampChain(t *testing.T, stamps []*RulesStamp) (string, []string) {
	t.Helper()
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	root := t.TempDir()
	prev := NewLedger()
	i := 0
	var used []string
	for _, d := range days[200:203] {
		for _, st := range []string{StageFills, stageSignals} {
			in, err := sup(prev, d, st)
			if err != nil {
				t.Fatal(err)
			}
			in.Rules = stamps[i]
			prev = writeComputed(t, root, MarketKR, d, st, in, prev)
			i++
		}
		used = append(used, d)
	}
	return root, used
}

// fakeStamp 는 지어낸 판임(16진 한 글자를 64 번).
func fakeStamp(edition, hexByte string) *RulesStamp {
	return &RulesStamp{Edition: edition, SHA256: strings.Repeat(hexByte, 64)}
}

// TestRulesStampWrittenByRun 은 Run 이 쓴 모든 단계(체결 · 신호 · 빠진 날 메우기)의 inputs.json 에 지금 코드의 판이 있음을 고정함 —
// 공급자가 다른 판을 실어 줘도 Run 이 덮어씀(공급자 · 픽스처가 채우지 않음, D10 111 (ㄴ)).
func TestRulesStampWrittenByRun(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	bogus := func(prev Ledger, day, stage string) (StageInput, error) {
		in, err := sup(prev, day, stage)
		in.Rules = fakeStamp("bogus", "0")
		return in, err
	}
	root := t.TempDir()
	if err := Run(root, MarketKR, days[200], StageFills, days, bogus); err != nil {
		t.Fatal(err)
	}
	// days[200] 신호 · days[201] 체결 · 신호 · days[202] 체결 · 신호 · days[203] 체결 — 앞 다섯은 메우기.
	if err := Run(root, MarketKR, days[203], StageFills, days, bogus); err != nil {
		t.Fatal(err)
	}
	if err := Run(root, MarketKR, days[203], stageSignals, days, bogus); err != nil {
		t.Fatal(err)
	}
	want := codeStamp(t)
	n := 0
	for _, d := range days[200:204] {
		for _, st := range []string{StageFills, stageSignals} {
			got := stageRulesOf(t, root, MarketKR, d, st)
			if got == nil || *got != want {
				t.Errorf("%s %s inputs.json rules = %+v, want %+v", d, st, got, want)
			}
			n++
		}
	}
	if n != 8 {
		t.Fatalf("checked %d stages, want 8", n)
	}
}

// TestRulesStampMatchesMirrorFile 는 찍는 sha256 이 디스크의 rules/rules-<판>.json 바이트의 SHA-256 과 같음을 고정함 —
// 사람이 sha256sum 으로 기록과 파일을 맞대 볼 수 있다는 약속(D10 111 (ㄱ)). 시험만 파일을 읽음.
func TestRulesStampMatchesMirrorFile(t *testing.T) {
	s := codeStamp(t)
	if s.Edition != rulesMirrorEdition {
		t.Errorf("edition %q, want %q", s.Edition, rulesMirrorEdition)
	}
	b, err := os.ReadFile(filepath.Join(officialToolDir(t), "rules", "rules-"+s.Edition+".json"))
	if err != nil {
		t.Fatalf("파일 없음: %v", err)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != s.SHA256 {
		t.Errorf("stamp sha256 %s, file sha256 %s", s.SHA256, got)
	}
}

// TestRulesStampOmittedWhenAbsent 는 판 필드가 없는 입력의 inputs.json 바이트에 rules 글자가 없음을 고정함(옛 기록 바이트 불변 — omitempty).
func TestRulesStampOmittedWhenAbsent(t *testing.T) {
	in := StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: "2027-01-04"}}
	b, err := encodeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"rules"`) {
		t.Errorf("no-stamp input encodes a rules key: %s", b)
	}
	in.Rules = fakeStamp("2027-01-01", "a")
	b, err = encodeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `,"rules":{"edition":"2027-01-01","sha256":"` + strings.Repeat("a", 64) + `"}}`; !strings.HasSuffix(strings.TrimSpace(string(b)), want) {
		t.Errorf("stamped input %s, want suffix %s", b, want)
	}
}

// reportRulesLine 은 리포트의 둘째 줄(제목 바로 아래)임.
func reportRulesLine(t *testing.T, root, asOf string) string {
	t.Helper()
	out, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitN(out, "\n", 3)
	if len(lines) < 3 || !strings.HasPrefix(lines[0], "# a233 ") || lines[2] == "" || lines[2][0] != '\n' {
		t.Fatalf("report head %q, want title · rules line · blank", strings.Join(lines[:min(len(lines), 2)], "\n"))
	}
	return lines[1]
}

// TestRulesStampReportLine 은 리포트 머리 판 줄을 고정함(D10 111 「정정」): 판별 단계 수(판 글자 · sha 정렬)와 판 없는 단계 수,
// 묶음(판 없음도 한 묶음)이 둘 이상일 때만 「섞임」. 리포트는 지금 코드의 판을 만들지 않으므로 코드 판과 견주는 말이 없음.
// 사슬은 computeStage 로 써서 Verify 도 통과해야 함(판만 다르고 바이트가 같으면 통과).
func TestRulesStampReportLine(t *testing.T) {
	cur := codeStamp(t)
	old := fakeStamp("2026-01-01", "b")
	other := fakeStamp("2026-01-01", "a") // 같은 판 글자 · 다른 sha — sha 로 정렬됨
	late := fakeStamp(cur.Edition, "f")   // 지금 판 글자 · 다른 sha
	c := &cur
	head := "규칙 판 — 기록: "
	for _, tc := range []struct {
		name   string
		stamps []*RulesStamp
		want   string
	}{
		{"all current", []*RulesStamp{c, c, c, c, c, c}, head + stampLabel(cur) + " 단계 6"},
		{"no stamp", []*RulesStamp{nil, nil, nil, nil, nil, nil}, head + "판 기록 없음 단계 6"},
		{"one old stamp", []*RulesStamp{old, old, old, old, old, old}, head + stampLabel(*old) + " 단계 6"},
		{"mixed", []*RulesStamp{old, old, other, c, c, nil},
			head + stampLabel(*other) + " 단계 1 · " + stampLabel(*old) + " 단계 2 · " + stampLabel(cur) + " 단계 2 · 판 기록 없음 단계 1 — **섞임**"},
		{"two stamps", []*RulesStamp{c, c, c, c, c, late}, head + stampLabel(cur) + " 단계 5 · " + stampLabel(*late) + " 단계 1 — **섞임**"},
		{"one stamp and no stamp", []*RulesStamp{nil, c, c, c, c, c}, head + stampLabel(cur) + " 단계 5 · 판 기록 없음 단계 1 — **섞임**"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, used := stampChain(t, tc.stamps)
			if n, err := Verify(root); err != nil || n != 6 {
				t.Fatalf("Verify = %d, %v, want 6 stages passing", n, err)
			}
			if got := reportRulesLine(t, root, used[len(used)-1]); got != tc.want {
				t.Errorf("rules line\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// TestRulesStampShapeRefused 는 checkStageInput 이 모양이 틀린 판을 가드마다 다른 문구로 거절하고, 판이 없거나 맞으면 통과함을 고정함.
func TestRulesStampShapeRefused(t *testing.T) {
	base := StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: "2027-01-04"}}
	for _, tc := range []struct {
		name string
		s    *RulesStamp
		want string // "" = 통과
	}{
		{"absent", nil, ""},
		{"valid", fakeStamp("2027-01-01", "0"), ""},
		{"empty edition", &RulesStamp{SHA256: strings.Repeat("a", 64)}, "rules edition is empty"},
		{"32-byte edition", &RulesStamp{Edition: strings.Repeat("A", 31) + ".", SHA256: strings.Repeat("a", 64)}, ""},
		{"33-byte edition", &RulesStamp{Edition: strings.Repeat("a", 33), SHA256: strings.Repeat("a", 64)}, "rules edition has 33 bytes, max 32"},
		{"newline in edition", &RulesStamp{Edition: "2026-12-13\n# x", SHA256: strings.Repeat("a", 64)}, "rules edition must be 0-9A-Za-z.- only"},
		{"space in edition", &RulesStamp{Edition: "2026 12 13", SHA256: strings.Repeat("a", 64)}, "rules edition must be 0-9A-Za-z.- only"},
		{"63 chars", &RulesStamp{Edition: "e", SHA256: strings.Repeat("a", 63)}, "rules sha256 has 63 chars, want 64"},
		{"65 chars", &RulesStamp{Edition: "e", SHA256: strings.Repeat("a", 65)}, "rules sha256 has 65 chars, want 64"},
		{"upper case", &RulesStamp{Edition: "e", SHA256: strings.Repeat("A", 64)}, "rules sha256 must be lowercase hex"},
		{"not hex", &RulesStamp{Edition: "e", SHA256: strings.Repeat("a", 63) + "g"}, "rules sha256 must be lowercase hex"},
	} {
		in := base
		in.Rules = tc.s
		err := checkStageInput(in, MarketKR, "2027-01-04", stageSignals)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: err %v, want pass", tc.name, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: err %v, want %q", tc.name, err, tc.want)
		}
	}
}

// TestRulesStampVerifyNote 는 verify 가 갈렸을 때(바이트 다름 · 다시 계산 실패) 그 단계에 판이 찍혀 있으면 오류 끝에 그 판을 적고,
// 판이 없으면 적지 않음을 고정함(D10 111 「정정」 — 지금 코드의 판과 견주지 않음). 판만 다르고 바이트가 같으면 통과(TestRulesStampReportLine 의 Verify).
func TestRulesStampVerifyNote(t *testing.T) {
	cur := codeStamp(t)
	old := fakeStamp("2026-01-01", "b")
	for _, tc := range []struct {
		name    string
		stamp   *RulesStamp
		break_  func(t *testing.T, root, day string)
		wantErr string
	}{
		{"bytes differ · old stamp", old, tamperAccounts, "이 다시 계산한 값과 다름"},
		{"bytes differ · current stamp", &cur, tamperAccounts, "이 다시 계산한 값과 다름"},
		{"bytes differ · no stamp", nil, tamperAccounts, "이 다시 계산한 값과 다름"},
		{"recompute fails · old stamp", old, tamperInputsStage, "다시 계산 실패"},
		{"recompute fails · no stamp", nil, tamperInputsStage, "다시 계산 실패"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, used := stampChain(t, []*RulesStamp{tc.stamp, tc.stamp, tc.stamp, tc.stamp, tc.stamp, tc.stamp})
			tc.break_(t, root, used[1])
			_, err := Verify(root)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Verify err %v, want %q", err, tc.wantErr)
			}
			if got := strings.Contains(err.Error(), "규칙 판"); got != (tc.stamp != nil) {
				t.Errorf("note present %t, want %t: %v", got, tc.stamp != nil, err)
			}
			if tc.stamp != nil {
				// 판 단서는 첫 줄(머리)의 끝 — 바이트가 갈린 경우 그 뒤 줄들은 불일치 목록(r1i 지적 2).
				if want := " — 이 단계에 찍힌 규칙 판 " + stampLabel(*tc.stamp); !strings.HasSuffix(strings.SplitN(err.Error(), "\n", 2)[0], want) {
					t.Errorf("Verify err %v, want suffix %q", err, want)
				}
			}
		})
	}
}

// tamperAccounts 는 그날 신호 단계 accounts.json 끝에 공백 하나를 끼움(바이트만 갈림).
func tamperAccounts(t *testing.T, root, day string) {
	t.Helper()
	p := stagePath(root, MarketKR, day, stageSignals, "accounts.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append(b[:len(b)-1], ' ', '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

// tamperInputsStage 는 그날 신호 단계 inputs.json 의 단계 이름을 바꿈(판 필드는 그대로 — checkStageInput 이 거절해 다시 계산 실패).
func tamperInputsStage(t *testing.T, root, day string) {
	t.Helper()
	p := stagePath(root, MarketKR, day, stageSignals, "inputs.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	nb := strings.Replace(string(b), `"stage":"signals"`, `"stage":"fills"`, 1)
	if nb == string(b) {
		t.Fatal("stage key not found")
	}
	if err := os.WriteFile(p, []byte(nb), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestRulesStampErrorWritesNothing 는 판을 만들 수 없으면 Run 이 단계를 하나도 쓰지 않음(원장 미전진)을 고정함 — 메우기가 남은 실행도 같음.
func TestRulesStampErrorWritesNothing(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	root := t.TempDir()
	if err := Run(root, MarketKR, days[200], StageFills, days, sup); err != nil {
		t.Fatal(err)
	}
	before := treeDigest(t, root)
	stageRulesStamp = func() (RulesStamp, error) { return RulesStamp{}, errors.New("stamp boom") }
	t.Cleanup(func() { stageRulesStamp = rulesStamp })
	calls = nil
	err := Run(root, MarketKR, days[202], StageFills, days, sup)
	if err == nil || !strings.Contains(err.Error(), "stamp boom") {
		t.Fatalf("Run err %v, want the stamp error", err)
	}
	if got := treeDigest(t, root); got != before {
		t.Errorf("Run wrote stages although the stamp failed")
	}
	if len(calls) != 0 {
		t.Errorf("supplier called %v although the stamp failed", calls)
	}
}

// TestRulesStampRunStdout 는 run 이 stdout 에 판 줄을 한 번, 첫 단계 줄 앞에 냄을 고정함(KR 한 단계 · US 두 단계).
func TestRulesStampRunStdout(t *testing.T) {
	line := "run: 규칙 판 " + stampLabel(codeStamp(t)) + "\n"
	day := "2025-10-27"
	for _, tc := range []struct {
		name  string
		first string
	}{
		{"KR fills", "run: KR " + day + " fills 씀\n"},
		{"US", "run: US " + day + " fills 씀\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newRunWorld(t, []string{day})
			var rc int
			var out, errOut string
			if tc.name == "US" {
				rc, out, errOut = w.run(t, atKST("2025-10-28", 7, 0), "--market", "US", "--date", day)
			} else {
				rc, out, errOut = w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills")
			}
			if rc != 0 {
				t.Fatalf("rc %d err %q", rc, errOut)
			}
			if strings.Count(out, line) != 1 || !strings.HasPrefix(out, line+tc.first) {
				t.Errorf("stdout %q, want %q once right before %q", out, line, tc.first)
			}
			// stdout 의 판 = 그 실행이 쓴 inputs.json 의 판(runCommand 가 판을 따로 한 번 더 만들므로 같은 값임을 못 박음).
			for _, st := range map[bool][]string{false: {StageFills}, true: {StageFills, stageSignals}}[tc.name == "US"] {
				m := map[bool]Market{false: MarketKR, true: MarketUS}[tc.name == "US"]
				got := stageRulesOf(t, w.state, m, day, st)
				if got == nil || "run: 규칙 판 "+stampLabel(*got)+"\n" != line {
					t.Errorf("%s %s inputs.json rules %+v, stdout line %q", m, st, got, line)
				}
			}
		})
	}
}

// TestRulesStampInjectionRefused 는 손으로 고친 inputs.json 의 판 글자(줄바꿈 · 가짜 제목)가 리포트 · verify 문장에 옮겨 적히지 않음을 고정함
// (적대 리뷰 지적 1 · 2): verify 는 다시 계산 실패로 멈추되 그 판 글자를 덧붙이지 않고, 리포트는 판 모양 오류로 멈춤.
func TestRulesStampInjectionRefused(t *testing.T) {
	old := fakeStamp("2026-01-01", "b")
	root, used := stampChain(t, []*RulesStamp{old, old, old, old, old, old})
	p := stagePath(root, MarketKR, used[1], stageSignals, "inputs.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	nb := strings.Replace(string(b), `"edition":"2026-01-01"`, `"edition":"x\n## 가짜 판정"`, 1)
	if nb == string(b) {
		t.Fatal("edition not found")
	}
	if err := os.WriteFile(p, []byte(nb), 0o600); err != nil {
		t.Fatal(err)
	}
	_, verr := Verify(root)
	if verr == nil || !strings.Contains(verr.Error(), "rules edition must be 0-9A-Za-z.- only") || strings.Contains(verr.Error(), "가짜") || strings.Contains(verr.Error(), "\n") {
		t.Errorf("Verify err %q, want the shape refusal without the edition text", verr)
	}
	out, rerr := Report(root, used[len(used)-1])
	if rerr == nil || out != "" || !strings.Contains(rerr.Error(), "rules edition must be 0-9A-Za-z.- only") || strings.Contains(rerr.Error(), "가짜") {
		t.Errorf("Report = %q, %v, want the shape refusal and no report", out, rerr)
	}
}

// TestRulesStampMadeOnlyByRunAndRunCommand 는 판을 만드는 호출 자리를 고정함(적대 리뷰 지적 4, D10 111 「정정」 — 판을 만드는 곳은 Run · runCommand 뿐):
// 비시험 소스에서 stageRulesStamp · rulesStamp 이름이 나오는 자리를 파일별로 셈(선언 자리 포함). verify · report 쪽 파일이 부르면 실패.
func TestRulesStampMadeOnlyByRunAndRunCommand(t *testing.T) {
	fset := token.NewFileSet()
	got := map[string]int{}
	for _, f := range officialToolSources(t, fset) {
		name := filepath.Base(fset.Position(f.Pos()).Filename)
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && (id.Name == "stageRulesStamp" || id.Name == "rulesStamp") {
				got[name+":"+id.Name]++
			}
			return true
		})
	}
	want := map[string]int{
		"state.go:stageRulesStamp":       1, // Run
		"run_cmd.go:stageRulesStamp":     1, // runCommand(stdout 줄)
		"rules_stamp.go:stageRulesStamp": 1, // seam 선언
		"rules_stamp.go:rulesStamp":      2, // seam 초기값 + 함수 선언
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("판을 만드는 이름의 자리 %v, want %v", got, want)
	}
}
