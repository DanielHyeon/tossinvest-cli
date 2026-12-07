package main

// cli_test.go 는 명령 분기의 시험임: verify · report 는 --state 로 받은 상태 디렉터리만 읽고, 아직 배선하지 않은 명령은 실행하지 않음.
// run 의 끝까지 시험은 run_cmd_test.go.

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIVerifyAndReport(t *testing.T) {
	root := realState(t)
	asOf := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301]
	var out, errb bytes.Buffer
	if rc := cli([]string{"verify", "--state", root}, &out, &errb); rc != 0 || !strings.Contains(out.String(), "12") {
		t.Errorf("verify rc %d out %q err %q", rc, out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	want, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if rc := cli([]string{"report", "--state", root, "--as-of", asOf}, &out, &errb); rc != 0 || out.String() != want {
		t.Errorf("report rc %d err %q (output equal to Report: %v)", rc, errb.String(), out.String() == want)
	}
	// 아직 배선하지 않은 명령은 rc 1 과 그 문구로 거부(인자 오류 rc 2 로 통과하지 않게).
	for _, args := range [][]string{{"self-test"}} {
		out.Reset()
		errb.Reset()
		if rc := cli(args, &out, &errb); rc != 1 || !strings.Contains(errb.String(), "아직 배선되지 않음") {
			t.Errorf("cli %v rc %d err %q, want rc 1 not wired", args, rc, errb.String())
		}
	}
	// 사용법 오류는 rc 2 — 빈 --state(실제 상태 루트로 떨어지지 않게) · 두 번 준 인자 · 그 명령에 없는 인자 · --as-of 없는 report.
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"verify", "--state", ""}, "빈 값 --state"},
		{[]string{"verify", "--state", root, "--state", root}, "두 번 준 인자 --state"},
		{[]string{"verify", "--state", root, "--as-of", asOf}, "모르는 인자 --as-of"},
		{[]string{"run", "--as-of", asOf}, "모르는 인자 --as-of"},
		{[]string{"run"}, "--market 은 KR 또는 US"},
		{[]string{"report", "--state", root}, "--as-of 가 필요함"},
		{[]string{}, "명령이 없음"},
		{[]string{"nope"}, "모르는 명령 nope"},
	} {
		out.Reset()
		errb.Reset()
		if rc := cli(c.args, &out, &errb); rc != 2 || !strings.Contains(errb.String(), c.msg) {
			t.Errorf("cli %v rc %d err %q, want rc 2 %q", c.args, rc, errb.String(), c.msg)
		}
	}
}
