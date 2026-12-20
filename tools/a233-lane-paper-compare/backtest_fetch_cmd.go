package main

// backtest_fetch_cmd.go 는 backtest-fetch 명령임(design D11 · D10 148): 백테스트용 일봉을 공식 API 에서 받아 <root>/<시장>/<실행 id>/ 에
// 체크포인트와 계산 입력(inputs.json)을 씀. 끊기면 같은 명령으로 이어받음. 실시간 상태 루트(days/)는 읽지도 쓰지도 않음.
// 키는 run 과 같은 둘째 키 폴더(--config-dir)이고 엔진 설정 폴더는 거부함(officialOpen).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// errFetchUsage 는 backtest-fetch 인자 오류임(cli 가 사용법 · 종료 코드 2 로 바꿈).
var errFetchUsage = errors.New("backtest-fetch usage")

// fetchDeps 는 받기의 바깥 의존(시계 · 쉼 · 전송 · 클라이언트 옵션)임. 시험만 바꿈.
var fetchDeps = struct {
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
	base  func() http.RoundTripper
	opts  []official.Option
}{
	now: time.Now,
	sleep: func(ctx context.Context, d time.Duration) error {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			return nil
		}
	},
	base: func() http.RoundTripper { return http.DefaultTransport.(*http.Transport).Clone() },
}

// defaultBacktestRoot 는 받기의 기본 자리(~/.local/share/tossos-a233/backtest)임 — 실시간 상태 루트(…/state)의 형제.
func defaultBacktestRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "tossos-a233", "backtest"), nil
}

// backtestFetchCommand 는 backtest-fetch 명령 본체임. 인자를 먼저 다 확인함(하나라도 틀리면 폴더를 만들지도, 요청을 보내지도 않음).
// 순서: 인자 → root 잠금(같은 root 에 받기 둘이 돌면 간격이 반이 되고 하루 상한 세기가 어긋남) → 계획 읽기(시장 불일치 거절) → 문 · 클라이언트 → 받기.
func backtestFetchCommand(vals map[string]string, out io.Writer) error {
	m := Market(vals["--market"])
	if m != MarketKR && m != MarketUS {
		return fmt.Errorf("%w: --market 은 KR 또는 US", errFetchUsage)
	}
	id := vals["--run-id"]
	if !fetchSafeName(id) {
		return fmt.Errorf("%w: --run-id 는 영문 · 숫자 · . _ - 만(폴더 이름이 됨)", errFetchUsage)
	}
	cfg := vals["--config-dir"]
	if cfg == "" {
		return fmt.Errorf("%w: --config-dir 가 필요함(둘째 키 폴더 — 기본 경로 금지)", errFetchUsage)
	}
	root := vals["--root"]
	if root == "" {
		def, err := defaultBacktestRoot()
		if err != nil {
			return fmt.Errorf("a233: backtest-fetch: %w", err)
		}
		root = def
	}
	runDir := filepath.Join(root, string(m), id)
	dir := filepath.Join(runDir, "fetch")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("a233: backtest-fetch: %w", err)
	}
	lock, err := os.OpenFile(filepath.Join(root, fetchLockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("a233: backtest-fetch: %w", err)
	}
	defer lock.Close() // 닫으면(또는 프로세스가 죽으면) 잠금이 풀림
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("a233: backtest-fetch: %s 에서 다른 받기가 돌고 있음 — 끝난 뒤 다시 실행할 것", root)
	}
	plan, err := fetchLoadPlan(dir, m)
	if err != nil {
		return err
	}
	calls, callLines, err := fetchOpenLedger(filepath.Join(root, fetchCallsFile))
	if err != nil {
		return fmt.Errorf("a233: backtest-fetch: %w", err)
	}
	defer calls.Close()
	now := fetchDeps.now
	g := &fetchGate{next: fetchDeps.base(), now: now, sleep: fetchDeps.sleep, calls: calls, market: m, runID: id, slow: 1,
		day: now().In(kst).Format(time.DateOnly)}
	g.used = fetchCountDay(callLines, g.day) // 다시 시작해도 0 으로 돌아가지 않음
	rec := &sourceRecorder{now: now}
	c, err := openRecordedOfficial(cfg, rec, g, fetchDeps.opts...)
	if err != nil {
		return err
	}
	ledger, raw, err := fetchOpenLedger(filepath.Join(dir, fetchProgressFile))
	if err != nil {
		return fmt.Errorf("a233: backtest-fetch: %w", err)
	}
	defer ledger.Close()
	lines, err := fetchParseLines(raw)
	if err != nil {
		return fmt.Errorf("a233: backtest-fetch: %s: %w", filepath.Join(dir, fetchProgressFile), err)
	}
	r := &fetchRun{ctx: context.Background(), g: g, rec: rec, r: fetchPaced{c, g}, m: m, runDir: runDir, dir: dir, plan: plan, ledger: ledger, lines: lines}
	return r.run(out)
}
