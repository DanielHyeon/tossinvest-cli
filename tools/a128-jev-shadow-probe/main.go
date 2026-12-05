// Command a128-jev-shadow-probe 는 a128 shadow 측정 도구임 — 생산 배선 0.
//
// 무엇을 하는가 (openspec/changes/a128-jev-shadow-judgment-probe)
//
// 정규장 동안 간격마다 official rankings 상위 100 중 1주 가격이 주문 상한(config
// engine.automation_gate.max_order_notional) 이하인 종목에서 무작위 풀(기본 30)을 골라(selection.go)
// 그 공개 시장 데이터로 state 를 조립하고,
// TypeSafe Jev(Noul)에 J1(h분 뒤 상승?)·J2(매수 보류할 악재?)를 물어 p 를 JSONL 원장에 적음.
// 풀 전체의 판단을 적되, J2 p ≥ 0.5 를 빼고 J1 p 내림차순 상위 K(기본 10)를 결선으로 표시함(screen.go) —
// 비결선은 같은 사이클의 대조군으로 함께 라벨링됨.
// h분 뒤 /prices 재조회로 실현 수익률을 같은 원장에 라벨로 적고, report 가 p 구간표를 만듦.
//
// 1.8(state_rev a128-s3): WTS 조회 셋(뉴스 피드·주요 지수·KR 종목 수급 — wts.go)을 더함. 세션은 기존 세션 저장소를
// 기존 클라이언트가 읽고, 실패는 그 블록만 결손 이름으로 남음.
//
// 하지 않는 것: 주문·정정·취소·토글·설정 변경 전부. 브로커에는 공개 시장 데이터 GET 만
// 보냄(marketSource), WTS 에는 조회 셋만(wtsSource). 외부로 나가는 state 는 공개 시장 데이터뿐(PublicState).
//
//	TYPESAFE_API_KEY=… go run ./tools/a128-jev-shadow-probe run --market BOTH --wait-open
//	go run ./tools/a128-jev-shadow-probe report
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // 수동 세션창(--session)의 시장 현지 시각 해석이 컨테이너 tz DB 없이도 맞도록 tz 를 바이너리에 포함

	"github.com/JungHoonGhae/tossinvest-cli/internal/accountbudget"
	"github.com/JungHoonGhae/tossinvest-cli/internal/accountbudgetruntime"
	apppaths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
	wtssession "github.com/JungHoonGhae/tossinvest-cli/internal/session"
)

const (
	defaultLedgerDir = "openspec/changes/a128-jev-shadow-judgment-probe/analysis/shadow-ledger"
	defaultInterval  = 10 * time.Minute
	defaultPool      = 30
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := dispatch(ctx, os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "a128 jev shadow probe: "+err.Error())
		os.Exit(1)
	}
}

func dispatch(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(`a subcommand is required: "run" or "report"`)
	}
	switch args[0] {
	case "run":
		return runCommand(ctx, args[1:], getenv)
	case "report":
		return reportCommand(args[1:], stdout)
	default:
		return fmt.Errorf("unknown subcommand %q; use \"run\" or \"report\"", args[0])
	}
}

// runCommand 는 입력군·출력 경로와 키를 외부 요청 전에 검사함.
func runCommand(ctx context.Context, args []string, getenv func(string) string) error {
	return runCommandWithOptions(ctx, args, getenv)
}

func runCommandWithOptions(ctx context.Context, args []string, getenv func(string) string, opts ...official.Option) (result error) {

	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	profile := flags.String("input-profile", "compare", "current, initial, or compare; compare makes two model requests per snapshot")
	market := flags.String("market", "", `required: "KR", "US" or "BOTH"`)
	interval := flags.Duration("interval", defaultInterval, "sampling interval")
	top := flags.Int("top", 10,
		"finalists per market per cycle — the pool symbols without a J2 red flag (p ≥ 0.5) ranked by J1 p, top N")
	pool := flags.Int("pool", defaultPool,
		"symbols judged per market per cycle — a random sample of the ranking top 100 priced within the order cap; "+
			"every pool judgment is written and labeled (non-finalists are the control group); --top ≤ --pool ≤ 100")
	horizon := flags.Int("horizon", 60, "label horizon in minutes")
	model := flags.String("model", defaultJudgeModel, "TypeSafe model id (pinned version by default)")
	out := flags.String("out", "", "ledger directory (ledger.jsonl + states/)")
	configDir := flags.String("config-dir", "",
		"optional: the tossctl config directory (Open API credentials + config.json, read only, for the order cap)")
	waitOpen := flags.Bool("wait-open", false, "wait for the regular session to open instead of refusing")
	sessionWindow := flags.String("session", "",
		`optional: bypass the market calendar with a market-local window "HH:MM-HH:MM" (e.g. "09:00-15:30"); use only when the calendar is wrong`)
	ranking := flags.String("ranking", defaultRanking,
		"official ranking to sample from: "+rankingChoices()+"; a non-default ranking is a separate selection rule and needs --out")
	if err := flags.Parse(args); err != nil {
		return err
	}
	explicitOut := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "out" {
			explicitOut = true
		}
	})
	resolvedOut, err := resolveProfileOutput(*profile, *out, explicitOut)
	if err != nil {
		return err
	}
	*out = resolvedOut
	judge, err := newJudgeClient(getenv(typeSafeAPIKeyEnv), defaultTypeSafeBase, "")
	if err != nil {
		return err
	}
	markets, err := parseMarkets(*market)
	if err != nil {
		return err
	}
	if err := validateRunFlags(*top, *pool, *horizon, *interval); err != nil {
		return err
	}
	// 순위는 요청 전에 검사하고 한 번만 정함(a188 D1·D2) — 거절이면 브로커·Jev 요청 0회.
	if err := setRanking(*ranking, explicitOut); err != nil {
		return err
	}
	// 수동 세션창은 브로커를 부르기 전에 파싱·검증함 — 파싱 실패·역전창은 측정을 시작하기 전에 거부.
	var manualSess *manualWindow
	if strings.TrimSpace(*sessionWindow) != "" {
		manualSess, err = parseManualWindow(*sessionWindow)
		if err != nil {
			return err
		}
	}
	judge.model = *model

	credentialFile, tokenFile, err := apppaths.OpenAPI(*configDir)
	if err != nil {
		return fmt.Errorf("resolving the Open API paths: %w", err)
	}
	credentials, err := official.LoadCredentials(os.Getenv, credentialFile)
	if err != nil {
		return fmt.Errorf("reading the Open API credentials: %w", err)
	}
	if credentials == nil {
		return errors.New("no Open API credentials; run `tossctl openapi login` first")
	}
	// 같은 토큰 캐시 파일을 공유하는 생산 client 를 그대로 씀 — 따로 토큰을 사면 엔진·콘솔의
	// 토큰을 무효화하는 토큰 전쟁이 남(a082). 이 도구는 이 값을 marketSource 로만 다룸.
	mode, modeSet := os.LookupEnv("TOSSOS_ACCOUNT_BUDGET_MODE")
	manifest, manifestSet := os.LookupEnv("TOSSOS_ACCOUNT_BUDGET_MANIFEST")
	budgetConfig, err := accountbudgetruntime.ParseLaunchConfig(mode, modeSet, manifest, manifestSet)
	if err != nil {
		return err
	}
	budgetConfig.CleanupError = func(error) { fmt.Fprintln(os.Stderr, "budget cleanup failed") }
	factory, err := accountbudgetruntime.Open(ctx, budgetConfig)
	if err != nil {
		return err
	}
	defer func() { result = finishTool(result, factory.Close) }()
	client, err := factory.NewClient(*credentials, tokenFile, opts...)
	if err != nil {
		return err
	}
	var src marketSource = client
	ctx = accountbudget.WithPriority(ctx, accountbudget.Auxiliary)

	// 주문 상한은 사이클마다 config 파일에서 읽음(읽기 전용) — 못 읽으면 그 사이클은 gap(selection).
	paths, err := apppaths.Resolve(*configDir, "")
	if err != nil {
		return fmt.Errorf("resolving the config path: %w", err)
	}
	configFile := paths.ConfigFile
	capSource := func(ctx context.Context) (orderCap, error) { return loadOrderCap(ctx, configFile) }

	// 1.8 WTS 조회 입력: 기존 세션 저장소를 기존 클라이언트가 읽음(이 도구는 세션 내용을 로그·원장에 쓰지 않음).
	// 세션이 없거나 못 읽어도 시작함 — 세션이 필요한 읽기는 사이클마다 결손 이름으로 남음.
	wtsSess, wtsStatus := loadWTSSession(ctx, paths.SessionFile)

	ledgerDir, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	l, err := openLedger(ledgerDir)
	if err != nil {
		return err
	}
	defer l.Close()

	cohort := ""
	if *profile != "current" {
		var token [16]byte
		if _, err := rand.Read(token[:]); err != nil {
			return err
		}
		cohort = hex.EncodeToString(token[:])
	}
	p := newProbe(src, judge, l, config{
		InputProfile: *profile, Cohort: cohort, Interval: *interval, TopK: *top, Pool: *pool, Horizon: time.Duration(*horizon) * time.Minute, WaitOpen: *waitOpen,
		LabelTick: 30 * time.Second, ReadGap: 250 * time.Millisecond,
		RetryDelays:  []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second},
		ManualWindow: manualSess, CapSource: capSource,
	})
	existing, err := readLedger(filepath.Join(ledgerDir, ledgerFileName))
	if err != nil {
		return err
	}
	p.wts = newWTSClient(wtsSess, "")
	p.restorePending(existing)
	p.logf("ledger %s · markets %v · model %s · interval %s · pool %d random of %s %d (%s, duration %s) within the order cap (%s) · "+
		"finalists %d by J1 after excluding J2 ≥ %.1f · rule %s · horizon %dm · restored %d pending",
		ledgerDir, markets, judge.model, *interval, *pool, rankings[rankingType].word, rankingFetch, rankingType, rankingDuration, configFile,
		*top, redFlagExclusionP, selectionRuleFor(*top, *pool), *horizon, p.pendingCount())
	p.logf("input profile %s · cohort %s · model requests per candidate %d", *profile, cohort, map[bool]int{true: 2, false: 1}[*profile == "compare"])
	p.logf("WTS read-only inputs (news feed %v · major indices · KR per-stock investor flows): session %s",
		newsFeedScopes, wtsStatus)
	if manualSess != nil {
		p.logf("session: calendar bypassed by --session %s (market-local window; operator override)", manualSess.Raw)
	}
	return p.run(ctx, markets)
}

// loadWTSSession 은 세션 파일을 기존 저장소로 읽고, 로그용 상태 낱말만 돌려줌(쿠키·헤더 값은 절대 돌려주지 않음).
func loadWTSSession(ctx context.Context, sessionFile string) (*wtssession.Session, string) {
	sess, err := wtssession.NewFileStore(sessionFile).Load(ctx)
	switch {
	case err == nil && sess != nil:
		return sess, "loaded"
	case errors.Is(err, wtssession.ErrNoSession):
		return nil, "not found (WTS reads that need it become missing inputs)"
	default:
		return nil, "unreadable (WTS reads that need it become missing inputs)"
	}
}

// validateRunFlags 는 측정 매개변수 범위를 검사함 — 결선(--top)은 풀(--pool) 안에서만 뽑히므로 top ≤ pool,
// 풀은 랭킹 상위 100 안에서 뜨므로 pool ≤ 100.
func validateRunFlags(top, pool, horizon int, interval time.Duration) error {
	if top < 1 || pool < top || pool > rankingFetch || horizon < 1 || interval < time.Minute {
		return fmt.Errorf("--top must be ≥ 1, --pool must be --top..%d (got --top %d --pool %d), "+
			"--horizon ≥ 1 minute and --interval ≥ 1m", rankingFetch, top, pool)
	}
	return nil
}

func parseMarkets(value string) ([]string, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "KR":
		return []string{"KR"}, nil
	case "US":
		return []string{"US"}, nil
	case "BOTH":
		return []string{"KR", "US"}, nil
	default:
		return nil, fmt.Errorf(`--market must be "KR", "US" or "BOTH", got %q`, value)
	}
}

func reportCommand(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	ledgerPath := flags.String("ledger", "", "ledger.jsonl path (default: comparison ledger)")
	compare := flags.Bool("compare", false, "compare paired input profiles")
	if err := flags.Parse(args); err != nil {
		return err
	}
	explicitLedger := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "ledger" {
			explicitLedger = true
		}
	})
	if !explicitLedger {
		*ledgerPath = filepath.Join(defaultLedgerDir+"-compare", ledgerFileName)
	}
	contents, err := readLedger(*ledgerPath)
	if err != nil {
		return err
	}
	if *compare {
		_, err := io.WriteString(stdout, renderProfileComparison(verifyComparisonStates(contents, filepath.Join(filepath.Dir(*ledgerPath), statesDirName))))
		return err
	}
	// 시간대 표(s4)의 minutes_since_open 은 원장 옆 states/ 의 state 파일에만 있음 — 읽기만 함.
	contents.StateMinutes = readStateMinutes(filepath.Join(filepath.Dir(*ledgerPath), statesDirName), contents.Judgments)
	_, err = io.WriteString(stdout, renderCalibrationReport(contents, *ledgerPath))
	if err == nil && !explicitLedger {
		_, err = io.WriteString(stdout, "\n"+renderProfileComparison(verifyComparisonStates(contents, filepath.Join(filepath.Dir(*ledgerPath), statesDirName))))
	}
	return err
}

func finishTool(result error, closeFactory func() error) error {
	return errors.Join(result, closeFactory())
}
