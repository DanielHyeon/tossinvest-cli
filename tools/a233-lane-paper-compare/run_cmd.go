package main

// run_cmd.go 는 run 명령임(design D1 · D2 · D8 · D12): 차단 창 확인 → 공식 클라이언트 열기(별도 키 디렉터리 · 토큰 캐시 필수)
// → 거래일 목록 → 단계 계산 · 쓰기(state.go Run). 시계와 클라이언트 열기는 runDeps 로 주입함(시험은 고정 시계 · httptest).
// 단계 고르기: KR 은 회차가 둘이라(15:45 체결 · 20:30 신호, D4 · D8) --stage 로 받고, US 는 한 회차가 체결 → 신호를 차례로 씀.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// officialHTTPTimeout 은 요청 하나의 시간 상한임 — 공식 클라이언트 기본값(internal/official/client.go defaultTimeout)과 같은 값.
// WithHTTPClient 로 전송을 바꾸면 기본 클라이언트를 못 쓰므로 같은 값을 여기 둠.
const officialHTTPTimeout = 15 * time.Second

// errRunUsage 는 run 인자 오류임(cli 가 사용법 rc 2 로 바꿈).
var errRunUsage = errors.New("run usage")

// runDeps 는 run 의 바깥 의존(시계 · 클라이언트 열기)임. 시험만 바꿈.
var runDeps = struct {
	now  func() time.Time
	open func(configDir string, rec *sourceRecorder) (officialReader, error)
}{
	now: time.Now,
	open: func(configDir string, rec *sourceRecorder) (officialReader, error) {
		c, err := openRecordedOfficial(configDir, rec, http.DefaultTransport.(*http.Transport).Clone())
		if err != nil {
			return nil, err // nil *official.Client 를 인터페이스에 담아 돌려주지 않음
		}
		return c, nil
	},
}

// openRecordedOfficial 은 응답 기록 전송(rec)을 base 위에 끼운 공식 클라이언트를 엶. 키 디렉터리 검사는 officialOpen 그대로.
// extra 는 시험이 로컬 서버 주소를 넘기는 자리임.
func openRecordedOfficial(configDir string, rec *sourceRecorder, base http.RoundTripper, extra ...official.Option) (*official.Client, error) {
	rec.base = base
	opts := append([]official.Option{official.WithHTTPClient(&http.Client{Timeout: officialHTTPTimeout, Transport: rec})}, extra...)
	return officialOpen(configDir, opts...)
}

// runCommand 는 run 을 실행함. vals 는 cli 가 거른 인자(빈 값 · 중복 없음), state 는 상태 루트.
func runCommand(vals map[string]string, state string, stdout io.Writer) error {
	m, day, stage, configDir := Market(vals["--market"]), vals["--date"], vals["--stage"], vals["--config-dir"]
	usage := func(msg string) error { return fmt.Errorf("%w: %s", errRunUsage, msg) }
	switch {
	case m != MarketKR && m != MarketUS:
		return usage("--market 은 KR 또는 US")
	case !officialValidDate(day):
		return usage("--date 는 YYYY-MM-DD")
	case configDir == "":
		return usage("--config-dir 필수(기본 경로 금지)")
	case m == MarketKR && stage != StageFills && stage != stageSignals:
		return usage("KR 은 --stage fills|signals 필요(15:45 체결 · 20:30 신호 회차)")
	case m == MarketUS && stage != "":
		return usage("US 는 --stage 없음(한 회차가 체결 → 신호를 차례로 씀)")
	}
	// 호출 상한은 design 에 수치가 없음(첫 실호출에서 정함, D3) — 지어내지 않고 실행하는 사람이 정함.
	maxCalls, err := strconv.Atoi(vals["--max-calls"])
	if err != nil || maxCalls < 1 {
		return usage("--max-calls 는 양의 정수(HTTP 시도 상한)")
	}
	now := runDeps.now()
	if marketHoursBlocked(now) {
		return fmt.Errorf("a233: run refused inside the market-hours block window (%s)", now.Format(time.RFC3339))
	}
	stages := []string{stage}
	if m == MarketUS {
		stages = []string{StageFills, stageSignals}
		// 앞선 실행이 체결 단계만 쓰고 멈췄으면 신호 단계만 이어 씀.
		refs, err := marketStages(state, m)
		if err != nil {
			return err
		}
		if n := len(refs); n > 0 && refs[n-1].day == day && refs[n-1].stage == StageFills {
			stages = stages[1:]
		}
	}
	rec := &sourceRecorder{now: runDeps.now}
	r, err := runDeps.open(configDir, rec)
	if err != nil {
		return err
	}
	a := newOfficialAdapter(r, maxCalls)
	ctx := context.Background()
	sup, err := newOfficialSupplier(ctx, a, rec, m, state, day)
	if err != nil {
		return err
	}
	// 체결 단계는 D 정규장 마지막 이름표가 지난 뒤에만 — 장중 · 장 전에 쓰면 받지 못한 분봉이 「판정 불가」로 영구히 굳음(한 번만 쓰기).
	if stages[0] == StageFills && !now.After(sup.lastLabel(day)) {
		return fmt.Errorf("a233: %s %s regular session has not ended (last label %s) — fills not written", m, day, sup.lastLabel(day).Format(time.RFC3339))
	}
	for _, st := range stages {
		if err := Run(state, m, day, st, sup.days, sup.supply); err != nil {
			return fmt.Errorf("%w (HTTP attempts %d)", err, a.Attempts())
		}
		fmt.Fprintf(stdout, "run: %s %s %s 씀\n", m, day, st)
	}
	fmt.Fprintf(stdout, "run: HTTP 시도 %d / 상한 %d\n", a.Attempts(), maxCalls)
	return nil
}
