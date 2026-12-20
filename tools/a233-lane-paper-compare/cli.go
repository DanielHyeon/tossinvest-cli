package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// cli.go 는 명령 분기임(design D1): verify(재현 검증) · report(리포트) · run(하루 전진, run_cmd.go).
// verify · report 는 상태 디렉터리만 읽고 외부 호출 · 시계 읽기가 없어 정규장 차단 창과 무관함(D10 26 ②).
// run 만 공식 API 를 부르고 차단 창을 봄. rules-dump 는 Go 상수에서 규칙 파일 거울을 찍기만 함(외부 호출 · 상태 · 시계 0). self-test 는 합성 입력으로 임시 폴더에서만 돎(selftest.go — 외부 호출 · 상태 루트 · 시계 0).
// backtest 는 --dir 의 일봉 입력 파일만 읽어 같은 폴더에 결과를 씀(backtest_cmd.go — 외부 호출 · 상태 루트 · 시계 0).
// backtest-fetch 는 그 입력 파일을 공식 API 에서 받아 만듦(backtest_fetch_cmd.go — 외부 호출 있음, 실시간 상태 루트는 안 씀).

// defaultStateRoot 는 기본 상태 루트(~/.local/share/tossos-a233/state)임 — 홈 경로만 읽음.
func defaultStateRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "tossos-a233", "state"), nil
}

// cli 는 명령을 실행하고 종료 코드를 돌려줌(0 성공, 1 실패, 2 사용법).
func cli(args []string, stdout, stderr io.Writer) int {
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "a233-lane-paper-compare:", msg)
		fmt.Fprintln(stderr, "사용법: verify [--state DIR] | report --as-of YYYY-MM-DD [--state DIR] |")
		fmt.Fprintln(stderr, "        run --market KR|US --date YYYY-MM-DD --config-dir DIR --max-calls N --disclosure-cache DIR")
		fmt.Fprintln(stderr, "            (KR: --max-dart-calls N --stage fills|signals · US: --max-edgar-calls N) [--state DIR]")
		fmt.Fprintln(stderr, "        rules-dump (Go 상수에서 뽑은 규칙 파일 거울을 stdout 에 — 인자 없음)")
		fmt.Fprintln(stderr, "        self-test (합성 입력으로 KR · US 각 20 거래일을 임시 폴더에서 돌려 봄 — 인자 없음, 외부 호출 없음)")
		fmt.Fprintln(stderr, "        backtest --market KR|US --months N --dir DIR (DIR/inputs.json 의 일봉으로 가격 규칙만 돌려 봄 — 판정에 쓰지 않음, 외부 호출 없음)")
		fmt.Fprintln(stderr, "        backtest-fetch --market KR|US --run-id ID --config-dir DIR [--root DIR] (백테스트용 일봉을 공식 API 에서 받음 — 하루 1,500 호출, 끊기면 같은 명령으로 이어받음)")
		return 2
	}
	if len(args) == 0 {
		return usage("명령이 없음")
	}
	// 명령마다 받는 인자만 받음 — 빈 값 · 두 번 준 인자 · 그 명령에 없는 인자는 사용법 오류(빈 --state 가 실제 상태 루트로 떨어지지 않게).
	allowed := map[string][]string{"verify": {"--state"}, "report": {"--state", "--as-of"},
		"run":            {"--state", "--market", "--date", "--stage", "--config-dir", "--max-calls", "--disclosure-cache", "--max-dart-calls", "--max-edgar-calls"},
		"backtest":       {"--market", "--months", "--dir"},
		"backtest-fetch": {"--market", "--run-id", "--config-dir", "--root"}}[args[0]]
	vals := map[string]string{}
	for i := 1; i < len(args); i += 2 {
		if i+1 >= len(args) {
			return usage("값 없는 인자 " + args[i])
		}
		switch {
		case !slices.Contains(allowed, args[i]):
			return usage("모르는 인자 " + args[i])
		case args[i+1] == "":
			return usage("빈 값 " + args[i])
		}
		if _, dup := vals[args[i]]; dup {
			return usage("두 번 준 인자 " + args[i])
		}
		vals[args[i]] = args[i+1]
	}
	// 규칙 값 범위(rules_check.go, D10 121 — 「최근 주」 가 창 길이 이상이면 weeklyBottomOf 가 panic) — 어느 명령이든 상태 루트 · 조회 · 계산 전에 한 번. 오류면 종료 코드 1 과 한 줄.
	if err := startRulesCheck(); err != nil {
		fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
		return 1
	}
	// rules-dump 는 받는 인자가 없고(위 허용 목록에 없음 — 무엇을 주든 사용법 오류) 상태 루트(홈 환경변수)를 읽기 전에 끝냄 —
	// 같은 코드면 언제 돌려도 같은 바이트(rules_dump.go, D10 110).
	if args[0] == "rules-dump" {
		out, err := rulesMirror()
		if err == nil {
			_, err = stdout.Write(out)
		}
		if err != nil {
			fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
			return 1
		}
		return 0
	}
	// self-test 도 받는 인자가 없고 상태 루트를 풀기 전에 끝냄 — 임시 폴더에서만 돌아 실제 상태 루트에 쓸 길이 없음(selftest.go).
	if args[0] == "self-test" {
		if err := selfTestCommand(stdout); err != nil {
			fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
			return 1
		}
		return 0
	}
	// backtest 도 상태 루트를 풀기 전에 끝냄 — --dir 의 입력 파일만 읽고 같은 폴더에만 씀(실시간 상태 days/ 와 섞이지 않음, backtest_cmd.go).
	if args[0] == "backtest" {
		err := backtestCommand(vals, stdout)
		if errors.Is(err, errBacktestUsage) {
			return usage(err.Error())
		}
		if err != nil {
			fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
			return 1
		}
		return 0
	}
	// backtest-fetch 는 실시간 상태 루트를 쓰지 않음 — 자기 자리(--root, 없으면 ~/.local/share/tossos-a233/backtest)에만 씀(backtest_fetch_cmd.go).
	// 공식 API 를 부르는 명령임(하루 1,500 호출 상한 · 둘째 키 · 읽기 전용).
	if args[0] == "backtest-fetch" {
		err := backtestFetchCommand(vals, stdout)
		if errors.Is(err, errFetchUsage) {
			return usage(err.Error())
		}
		if err != nil {
			fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
			return 1
		}
		return 0
	}
	state, asOf := vals["--state"], vals["--as-of"]
	if state == "" {
		root, err := defaultStateRoot()
		if err != nil {
			fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
			return 1
		}
		state = root
	}
	var err error
	switch args[0] {
	case "verify":
		var n int
		if n, err = Verify(state); err == nil {
			fmt.Fprintf(stdout, "verify: %d 단계 바이트 동일\n", n)
		}
	case "report":
		if asOf == "" {
			return usage("report 는 --as-of 가 필요함")
		}
		err = reportCommand(state, asOf, stdout)
	case "run":
		if err = runCommand(vals, state, stdout); errors.Is(err, errRunUsage) {
			return usage(err.Error())
		}
	default:
		return usage("모르는 명령 " + args[0])
	}
	if err != nil {
		fmt.Fprintln(stderr, "a233-lane-paper-compare:", err)
		return 1
	}
	return 0
}
