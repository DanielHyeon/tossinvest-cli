package main

// backtest_cmd.go 는 backtest 명령임(design D11 · D10 147): --dir 의 inputs.json(일봉 입력)을 읽어 같은 폴더에 results.json 과 backtest-report.md 를 씀.
// 상태 루트(days/)를 읽지도 쓰지도 않고 외부 호출이 없음 — 일봉을 받는 일과 기본 자리(~/.local/share/tossos-a233/backtest/…)는 받기 묶음이 이음.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// errBacktestUsage 는 backtest 인자 오류임(cli 가 사용법 · 종료 코드 2 로 바꿈).
var errBacktestUsage = errors.New("backtest usage")

const (
	backtestInputsFile  = "inputs.json"
	backtestResultsFile = "results.json"
	backtestReportFile  = "backtest-report.md"
)

// backtestCommand 는 backtest 명령 본체임. 인자를 먼저 다 확인하고(하나라도 틀리면 아무것도 읽지 않음), 입력 파일의 시장이 --market 과 다르면 거절함 —
// 다른 시장의 봉을 그 시장 규칙(시드 · 가격 단위 · 진입 시각)으로 돌리지 않게.
func backtestCommand(vals map[string]string, out io.Writer) error {
	m := Market(vals["--market"])
	if m != MarketKR && m != MarketUS {
		return fmt.Errorf("%w: --market 은 KR 또는 US", errBacktestUsage)
	}
	months, err := strconv.Atoi(vals["--months"])
	if err != nil || months <= 0 {
		return fmt.Errorf("%w: --months 는 1 이상의 정수", errBacktestUsage)
	}
	dir := vals["--dir"]
	if dir == "" {
		return fmt.Errorf("%w: --dir 가 필요함(inputs.json 이 있는 폴더 — 기본 자리에 쓰지 않음)", errBacktestUsage)
	}
	path := filepath.Join(dir, backtestInputsFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("a233: backtest: %w", err)
	}
	var in BacktestInputs
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return fmt.Errorf("a233: backtest: %s: %w", path, err)
	}
	if in.Market != m {
		return fmt.Errorf("a233: backtest: %s holds market %q, not %s", path, in.Market, m)
	}
	res, err := Backtest(in, months)
	if err != nil {
		return err
	}
	body, err := encodeJSON(res)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, backtestResultsFile), body, 0o600); err != nil {
		return fmt.Errorf("a233: backtest: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, backtestReportFile), []byte(backtestReport(res)), 0o600); err != nil {
		return fmt.Errorf("a233: backtest: %w", err)
	}
	fmt.Fprintf(out, "backtest: %s %s ~ %s · 거래일 %d일 · 종목 %d개 → %s\n", m, res.FirstDay, res.LastDay, res.TradingDays, res.Symbols, filepath.Join(dir, backtestReportFile))
	return nil
}
