package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// a188 시험은 패키지 변수 rankingType 을 바꾸므로 병렬로 돌리지 않고(t.Parallel 없음) 끝에 되돌림(design 위험 항목).
func setRankingForTest(t *testing.T, value string) {
	t.Helper()
	savedType, savedDuration := rankingType, rankingDuration
	rankingType = value
	if spec, ok := rankings[value]; ok {
		rankingDuration = spec.duration
	}
	t.Cleanup(func() { rankingType, rankingDuration = savedType, savedDuration })
}

// 기본 순위의 규칙 이름은 편집 전과 같아야 함(a184 2판이 random45 이름을 대조), 급상승은 기본과 다른 이름.
func TestA188SelectionRuleNames(t *testing.T) {
	for _, c := range []struct {
		ranking string
		k, pool int
		want    string
	}{
		{"MARKET_TRADING_AMOUNT", 10, 30, "jev_screen10_of_random30_of_top100_le_order_cap"},
		{"MARKET_TRADING_AMOUNT", 10, 45, "jev_screen10_of_random45_of_top100_le_order_cap"},
		{"TOP_GAINERS", 10, 30, "jev_screen10_of_random30_of_gainers100_le_order_cap"},
		{"TOP_GAINERS", 10, 45, "jev_screen10_of_random45_of_gainers100_le_order_cap"},
	} {
		setRankingForTest(t, c.ranking)
		if got := selectionRuleFor(c.k, c.pool); got != c.want {
			t.Errorf("%s selectionRuleFor(%d, %d) = %q, want %q", c.ranking, c.k, c.pool, got, c.want)
		}
	}
}

// 급상승 실행 한 회차: 요청 type·기간(1d — realtime 은 공식 400)·입력 상태 ranking_type·원장 규칙 이름이 모두 급상승을
// 가리킴(spec 「Gainers run」·「Gainers run uses a duration the official ranking accepts」).
func TestA188GainersCycleIsASeparateLot(t *testing.T) {
	setRankingForTest(t, "TOP_GAINERS")
	rig := newTestRig(t)
	rig.probe.cfg.Pool = 45
	rig.official.setRanking(rankingRow{"AAA", "70000", "KRW"})
	if err := rig.probe.cycle(context.Background(), "KR", rig.session(), at(10, 0)); err != nil {
		t.Fatal(err)
	}
	if got, want := rig.official.query("/api/v1/rankings"), "count=100&duration=1d&marketCountry=KR&type=TOP_GAINERS"; got != want {
		t.Errorf("rankings query = %q, want %q", got, want)
	}
	judgments := rig.contents(t).Judgments
	if len(judgments) == 0 {
		t.Fatal("no judgment rows")
	}
	for _, row := range judgments {
		if row.Selection == nil || row.Selection.Rule != "jev_screen10_of_random45_of_gainers100_le_order_cap" {
			t.Errorf("judgment %s selection = %+v", row.ID, row.Selection)
		}
	}
	requireStatesRankingType(t, rig.dir, "TOP_GAINERS")
}

// requireStatesRankingType 은 원장의 입력 상태 파일마다 ranking_type 이 want 인지 봄 — 파일 0 개도 실패.
func requireStatesRankingType(t *testing.T, dir, want string) {
	t.Helper()
	states, _ := filepath.Glob(filepath.Join(dir, statesDirName, "*.json"))
	if len(states) == 0 {
		t.Fatal("no state files")
	}
	for _, path := range states {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), `"ranking_type":"`+want+`"`) {
			t.Errorf("%s does not record ranking_type %s", filepath.Base(path), want)
		}
	}
}

// 기본 실행(풀 45)은 a184 2판이 읽는 이름 그대로(spec 「Default run is unchanged」).
func TestA188DefaultCycleWithPool45KeepsTheA184Name(t *testing.T) {
	rig := newTestRig(t)
	rig.probe.cfg.Pool = 45
	rig.official.setRanking(rankingRow{"AAA", "70000", "KRW"})
	if err := rig.probe.cycle(context.Background(), "KR", rig.session(), at(10, 0)); err != nil {
		t.Fatal(err)
	}
	if got, want := rig.official.query("/api/v1/rankings"), "count=100&duration=realtime&marketCountry=KR&type=MARKET_TRADING_AMOUNT"; got != want {
		t.Errorf("rankings query = %q, want %q", got, want)
	}
	for _, row := range rig.contents(t).Judgments {
		if row.Selection == nil || row.Selection.Rule != "jev_screen10_of_random45_of_top100_le_order_cap" {
			t.Errorf("judgment %s selection = %+v", row.ID, row.Selection)
		}
	}
	// 골든과 별개로 입력 상태도 기본 순위를 적는지 봄(gstack nit 2).
	requireStatesRankingType(t, rig.dir, "MARKET_TRADING_AMOUNT")
}

// run 은 --ranking 을 읽어 자격증명보다 먼저 rankingType 에 대입함 — 빠지면 기본값. 자격증명이 없는 빈 config 디렉터리라
// 「no Open API credentials」에서 멈추므로 요청은 0회.
func TestA188RunSetsTheRankingBeforeCredentials(t *testing.T) {
	t.Setenv("TOSSCTL_OPENAPI_KEY", "")
	t.Setenv("TOSSCTL_OPENAPI_SECRET", "")
	for _, c := range []struct {
		args         []string
		want, period string
	}{
		{nil, "MARKET_TRADING_AMOUNT", "realtime"},
		{[]string{"--ranking", "TOP_GAINERS"}, "TOP_GAINERS", "1d"},
		{[]string{"--ranking", "MARKET_TRADING_AMOUNT"}, "MARKET_TRADING_AMOUNT", "realtime"},
	} {
		setRankingForTest(t, "unset-by-test")
		rankingDuration = "unset-by-test"
		args := append([]string{"--market", "US", "--config-dir", t.TempDir(), "--out", t.TempDir()}, c.args...)
		err := runCommand(context.Background(), args, func(string) string { return "fixture" })
		if err == nil || !strings.Contains(err.Error(), "no Open API credentials") {
			t.Fatalf("run %v: err = %v, want the missing-credentials refusal", c.args, err)
		}
		if rankingType != c.want || rankingDuration != c.period {
			t.Errorf("run %v: ranking = %q/%q, want %q/%q", c.args, rankingType, rankingDuration, c.want, c.period)
		}
	}
}

// 기본이 아닌 순위는 --out 을 명시해야 함(design D6) — 빠지면 자격증명·요청 전에 거절, 순위는 그대로.
// 기본 순위는 --out 없이도 지금처럼 시작함(프로필 기본 원장).
func TestA188NonDefaultRankingNeedsAnExplicitOut(t *testing.T) {
	t.Setenv("TOSSCTL_OPENAPI_KEY", "")
	t.Setenv("TOSSCTL_OPENAPI_SECRET", "")
	setRankingForTest(t, defaultRanking)
	err := runCommand(context.Background(), []string{"--market", "US", "--config-dir", t.TempDir(), "--ranking", "TOP_GAINERS"},
		func(string) string { return "fixture" })
	if err == nil || !strings.Contains(err.Error(), "--out") || strings.Contains(err.Error(), "credentials") {
		t.Fatalf("TOP_GAINERS without --out: err = %v, want the --out refusal before credentials", err)
	}
	if rankingType != defaultRanking || rankingDuration != "realtime" {
		t.Errorf("ranking changed to %q/%q by a refused start", rankingType, rankingDuration)
	}
	err = runCommand(context.Background(), []string{"--market", "US", "--config-dir", t.TempDir()}, func(string) string { return "fixture" })
	if err == nil || !strings.Contains(err.Error(), "no Open API credentials") {
		t.Fatalf("default ranking without --out: err = %v, want the missing-credentials refusal", err)
	}
}

// 모르는 값·소문자·빈 값은 측정 전에 거절함 — 자격증명이 있어도 브로커 요청 0회, rankingType 그대로.
func TestA188UnknownRankingIsRefusedBeforeAnyRequest(t *testing.T) {
	t.Setenv("TOSSCTL_OPENAPI_KEY", "fixture-key")
	t.Setenv("TOSSCTL_OPENAPI_SECRET", "fixture-secret")
	t.Setenv("TOSSOS_ACCOUNT_BUDGET_MODE", "off")
	t.Setenv("TOSSOS_ACCOUNT_BUDGET_MANIFEST", "")
	if err := os.Unsetenv("TOSSOS_ACCOUNT_BUDGET_MANIFEST"); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	tr := server.Client().Transport.(*http.Transport).Clone()
	tr.Proxy = nil
	want := server.Listener.Addr().String()
	tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address != want {
			return nil, errors.New("fixture refused address")
		}
		return (&net.Dialer{}).DialContext(ctx, network, want)
	}
	for _, value := range []string{"TOP_LOSERS", "top_gainers", ""} {
		setRankingForTest(t, "MARKET_TRADING_AMOUNT")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		base := t.TempDir()
		err := runCommandWithOptions(ctx, []string{"--market", "US", "--config-dir", base, "--out", filepath.Join(base, "ledger"), "--ranking", value},
			func(string) string { return "fixture" }, official.WithBaseURL(server.URL), official.WithHTTPClient(&http.Client{Transport: a166AuxTransport{base: tr}}))
		cancel()
		if err == nil || !strings.Contains(err.Error(), `--ranking must be "MARKET_TRADING_AMOUNT" or "TOP_GAINERS"`) {
			t.Errorf("--ranking %q: err = %v, want the ranking refusal", value, err)
		}
		if n := calls.Load(); n != 0 {
			t.Errorf("--ranking %q: %d broker requests, want 0", value, n)
		}
		if rankingType != "MARKET_TRADING_AMOUNT" {
			t.Errorf("--ranking %q: rankingType = %q after the refusal", value, rankingType)
		}
	}
}
