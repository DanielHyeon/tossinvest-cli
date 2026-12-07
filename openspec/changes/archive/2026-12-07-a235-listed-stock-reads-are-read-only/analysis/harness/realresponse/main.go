//go:build a235live

// a235 실응답 표본 하네스(tasks 4.1, design D4 「승인 기록」) — 사람 승인 범위: 2026-12-07 09:00 KST 이후 4 회, 재시도 포함 총 6 회.
//
// 하는 일: 공식 Open API 읽기 GET 넷(KOSPI 목록 → 그 앞 200 종목 상세 → NASDAQ 목록 → 그 앞 200 종목 상세)을 순서대로 한 번씩 보내고
// /api/ 응답 본문 원문을 gzip 으로 저장함. 계좌 · 주문 · 포지션 읽기 0, mutating 명령 0.
// 기록 금지: 요청 헤더 · 토큰 · 자격 — 어느 로그 · 파일 · 오류 글에도 쓰지 않음(Authorization 은 문자열로 꺼내지도 않음).
// /oauth2/token 응답은 저장 · 출력 0(그대로 통과만).
//
// 실행(저장소 루트에서):
//
//	go run -tags a235live ./openspec/changes/a235-listed-stock-reads-are-read-only/analysis/harness/realresponse \
//	    --config-dir ~/.config/tossctl-a184 --dry-run
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	apppaths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// maxAPIAttempts 는 사람 승인 상한(4 회 + 재시도, 총 6)임 — 넘는 시도는 보내지 않고 거절.
const maxAPIAttempts = 6

var kst = time.FixedZone("KST", 9*60*60)

// errRefused 는 상한 · 정지로 보내지 않은 요청임(전송 0).
var errRefused = errors.New("a235 harness: request refused before sending")

// attemptRecord 는 /api/ 시도 하나의 기록임 — 헤더 필드는 의도적으로 없음.
type attemptRecord struct {
	Call        int    `json:"call"`
	Name        string `json:"name"`
	Attempt     int    `json:"attempt"`      // 전체 /api/ 시도 번호(1..6)
	CallAttempt int    `json:"call_attempt"` // 이 호출 안의 시도 번호(1..2)
	Method      string `json:"method"`
	Path        string `json:"path"`
	Query       string `json:"query"`
	Status      int    `json:"status"` // 0 = 전송 실패(응답 없음)
	BodyBytes   int    `json:"body_bytes"`
	SHA256      string `json:"sha256"`
	TimeKST     string `json:"time_kst"`
	BodyFile    string `json:"body_file,omitempty"`
	Outcome     string `json:"outcome"`
	body        []byte
}

// recorder 는 /api/ 요청의 시도 수 상한 · 401/429 정지 · 응답 본문 원문 기록을 맡는 RoundTripper 임.
type recorder struct {
	base http.RoundTripper
	max  int
	now  func() time.Time // 승인 창 검사 시계(시험이 주입)

	mu       sync.Mutex
	attempts int
	stopped  string // 비어 있지 않으면 이후 요청 전부 거절(토큰 요청 포함)
	last     *attemptRecord
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	api := strings.HasPrefix(req.URL.Path, "/api/")
	r.mu.Lock()
	if r.stopped != "" {
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: stopped after %s", errRefused, r.stopped)
	}
	if !api {
		// 토큰 교환 등 — 본문 · 헤더 기록 없이 통과.
		r.mu.Unlock()
		return r.base.RoundTrip(req)
	}
	if r.attempts >= r.max {
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: /api/ attempt cap %d reached", errRefused, r.max)
	}
	// 승인 창은 /api/ 요청마다 보내기 직전에 다시 봄 — 시작 때만 보면 간격 · 재시도 중에 제외 창 · 날짜를 넘음(외부 리뷰 4).
	at := r.now()
	if err := approvedWindow(at); err != nil {
		r.stopped = "approval window closed at " + at.In(kst).Format(time.RFC3339)
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: %s", errRefused, r.stopped)
	}
	r.attempts++
	rec := &attemptRecord{Attempt: r.attempts, Method: req.Method, Path: req.URL.Path, Query: req.URL.RawQuery}
	r.last = rec
	r.mu.Unlock()

	rec.TimeKST = at.In(kst).Format(time.RFC3339)
	resp, err := r.base.RoundTrip(req)
	if err != nil {
		rec.Outcome = "transport error"
		return nil, err
	}
	body, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	rec.Status = resp.StatusCode
	rec.body = body
	rec.BodyBytes = len(body)
	sum := sha256.Sum256(body)
	rec.SHA256 = hex.EncodeToString(sum[:])
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusTooManyRequests {
		r.mu.Lock()
		r.stopped = fmt.Sprintf("HTTP %d on attempt %d", resp.StatusCode, rec.Attempt)
		r.mu.Unlock()
	}
	if readErr != nil {
		rec.Outcome = "body read error"
		return nil, readErr
	}
	// 클라이언트가 같은 본문을 다시 읽도록 채워 돌려줌.
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

// newRecorder 는 keep-alive 를 끈 transport 위의 recorder 임 — 재사용 연결이 없으면 Go transport 가 응답 전 끊긴 GET 을
// 안에서 다시 보내는 경로가 없어 recorder 시도 수 = 실제 전송 수(외부 리뷰 2).
func newRecorder(now func() time.Time) *recorder {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableKeepAlives = true
	return &recorder{base: tr, max: maxAPIAttempts, now: now}
}

// classify 는 오류를 분류 · 상태 코드로만 줄임 — err.Error() 원문은 응답 본문(되울린 자격 포함)을 실을 수 있어
// 출력 · 반환 · meta.json 어디에도 싣지 않음(외부 리뷰 3). status 는 recorder 가 본 /api/ 응답 상태(0 = 응답 없음 · 안 보냄).
func classify(err error, status int) string {
	var apiErr *official.APIError
	switch {
	case status >= 300:
		return fmt.Sprintf("server status=%d", status)
	case status >= 200:
		return "decode"
	case errors.As(err, &apiErr):
		return fmt.Sprintf("server status=%d", apiErr.Code)
	case errors.Is(err, official.ErrAuth):
		return "auth"
	case errors.Is(err, official.ErrRateLimited):
		return "rate limited"
	case errors.Is(err, official.ErrTransport):
		return "transport"
	case errors.Is(err, official.ErrServer):
		return "server"
	default:
		return "error"
	}
}

func (r *recorder) snapshot() (last *attemptRecord, stopped string, attempts int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.last, r.stopped, r.attempts
}

// reader 는 하네스가 부르는 두 읽기뿐인 면임.
type reader interface {
	ListedStocks(context.Context, official.ListedStocksQuery) ([]official.ListedStock, error)
	StockDetails(context.Context, []string) ([]official.StockDetail, error)
}

type harness struct {
	client reader
	rec    *recorder
	out    string
	gap    time.Duration
	log    io.Writer
	meta   []*attemptRecord
}

// call 은 호출 하나를 최대 2 회(재시도 1) 보냄. 401/429 · 상한 거절 · 그 밖 4xx 는 재시도 없이 멈춤.
// 같은 본문에 같은 decode 실패가 두 번이면 그것이 결과 — 멈춤.
func (h *harness) call(ctx context.Context, n int, name string, do func() (int, error)) (rows int, err error) {
	var prev *attemptRecord
	for try := 1; try <= 2; try++ {
		if n > 1 || try > 1 {
			time.Sleep(h.gap)
		}
		_, _, before := h.rec.snapshot()
		rows, err = do()
		last, stopped, attempts := h.rec.snapshot()
		var rec *attemptRecord
		if attempts > before {
			rec = last
		}
		if rec == nil {
			// 보내지 않음 — 요청 전 거절(상한 · 정지 · 승인 창 · 입력 검사 · 토큰 교환 실패).
			class := classify(err, 0)
			if stopped != "" {
				class = "refused: " + stopped // 하네스가 만든 글 — 응답 본문 없음
			} else if attempts >= h.rec.max {
				class = "refused: /api/ attempt cap"
			}
			fmt.Fprintf(h.log, "call %d %s: not sent: %s\n", n, name, class)
			return 0, fmt.Errorf("call %d %s not sent: %s", n, name, class)
		}
		rec.Call, rec.Name, rec.CallAttempt = n, name, try
		if attempts > before+1 {
			// 클라이언트 내부 401 재시도 등으로 한 호출이 둘 이상 보냄 — 정지 사유로만 생김.
			rec.Outcome = fmt.Sprintf("%d /api/ attempts in one call", attempts-before)
		}
		if err == nil {
			rec.Outcome = fmt.Sprintf("ok rows=%d", rows)
		} else {
			rec.Outcome = strings.TrimSpace(rec.Outcome + " error: " + classify(err, rec.Status))
		}
		if werr := h.save(rec, try); werr != nil {
			return rows, werr
		}
		fmt.Fprintf(h.log, "call %d %s attempt %d (global %d): status=%d bytes=%d sha256=%s %s\n",
			n, name, try, rec.Attempt, rec.Status, rec.BodyBytes, rec.SHA256, rec.Outcome)
		if err == nil {
			return rows, nil
		}
		if stopped != "" {
			return rows, fmt.Errorf("call %d %s: stopped (%s)", n, name, stopped)
		}
		retryable := rec.Status == 0 || rec.Status >= 500 || (rec.Status >= 200 && rec.Status < 300)
		if !retryable {
			return rows, fmt.Errorf("call %d %s: HTTP %d, not retried", n, name, rec.Status)
		}
		if prev != nil && prev.SHA256 == rec.SHA256 && rec.Status >= 200 && rec.Status < 300 {
			return rows, fmt.Errorf("call %d %s: same body, same decode failure — result, stopped", n, name)
		}
		prev = rec
	}
	return rows, fmt.Errorf("call %d %s: failed after retry", n, name)
}

// save 는 본문 원문(gzip) · meta.json 을 씀. 성공한 시도는 0N-<name>.body.gz, 실패한 시도는 0N-<name>.try<k>.body.gz.
// 4xx 본문은 저장하지 않고 sha256 · 바이트 수만 남김 — 요청 값(자격 · 헤더)을 되울릴 수 있음(외부 리뷰 3). 200 · 5xx 는 저장.
func (h *harness) save(rec *attemptRecord, try int) error {
	if rec.Status != 0 && (rec.Status < 400 || rec.Status >= 500) {
		file := fmt.Sprintf("%02d-%s.body.gz", rec.Call, rec.Name)
		if !strings.HasPrefix(rec.Outcome, "ok ") {
			file = fmt.Sprintf("%02d-%s.try%d.body.gz", rec.Call, rec.Name, try)
		}
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf) // 헤더 시각 0 — 같은 본문이면 같은 바이트
		if _, err := zw.Write(rec.body); err != nil {
			return err
		}
		if err := zw.Close(); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(h.out, file), buf.Bytes(), 0o644); err != nil {
			return err
		}
		rec.BodyFile = file
	}
	h.meta = append(h.meta, rec)
	data, err := json.MarshalIndent(h.meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(h.out, "meta.json"), append(data, '\n'), 0o644)
}

func writeSymbols(path string, symbols []string) error {
	return os.WriteFile(path, []byte(strings.Join(symbols, "\n")+"\n"), 0o644)
}

func first200(rows []official.ListedStock) []string {
	var out []string
	for _, r := range rows {
		if len(out) == 200 {
			break
		}
		out = append(out, r.Symbol)
	}
	return out
}

// run 은 네 호출을 순서대로 보냄. 앞 호출이 실패하면 뒤 호출은 보내지 않음.
func (h *harness) run(ctx context.Context) error {
	common := true
	var kr, us []official.ListedStock
	steps := []struct {
		name string
		do   func() (int, error)
	}{
		{"kospi-listed", func() (int, error) {
			var err error
			kr, err = h.client.ListedStocks(ctx, official.ListedStocksQuery{Market: "KOSPI", SecurityType: "STOCK", CommonShare: &common})
			return len(kr), err
		}},
		{"kospi-details", func() (int, error) {
			syms := first200(kr)
			if err := writeSymbols(filepath.Join(h.out, "kr-symbols.txt"), syms); err != nil {
				return 0, err
			}
			d, err := h.client.StockDetails(ctx, syms)
			return len(d), err
		}},
		{"nasdaq-listed", func() (int, error) {
			var err error
			us, err = h.client.ListedStocks(ctx, official.ListedStocksQuery{Market: "NASDAQ", SecurityType: "STOCK", CommonShare: &common})
			return len(us), err
		}},
		{"nasdaq-details", func() (int, error) {
			syms := first200(us)
			if err := writeSymbols(filepath.Join(h.out, "us-symbols.txt"), syms); err != nil {
				return 0, err
			}
			d, err := h.client.StockDetails(ctx, syms)
			return len(d), err
		}},
	}
	for i, s := range steps {
		if _, err := h.call(ctx, i+1, s.name, s.do); err != nil {
			return err
		}
	}
	return nil
}

// approvedWindow 는 사람 승인 창(2026-12-07 KST 하루 09:00 이후, 09:30~09:50 · 16:20~16:40 제외)임 — 날짜가 바뀌면 승인은 끝남(design D4).
func approvedWindow(now time.Time) error {
	t := now.In(kst)
	if t.Before(time.Date(2026, 12, 7, 9, 0, 0, 0, kst)) {
		return fmt.Errorf("now %s is before the approved start 2026-12-07 09:00 KST", t.Format(time.RFC3339))
	}
	if !t.Before(time.Date(2026, 12, 8, 0, 0, 0, 0, kst)) {
		return fmt.Errorf("now %s is after the approved day 2026-12-07 KST", t.Format(time.RFC3339))
	}
	hm := t.Hour()*60 + t.Minute()
	if (hm >= 9*60+30 && hm < 9*60+50) || (hm >= 16*60+20 && hm < 16*60+40) {
		return fmt.Errorf("now %s is inside an excluded window (09:30-09:50, 16:20-16:40 KST)", t.Format("15:04"))
	}
	return nil
}

func main() {
	if err := realMain(os.Args[1:], os.Stdout, time.Now, ""); err != nil {
		fmt.Fprintln(os.Stderr, "a235 harness:", err)
		os.Exit(1)
	}
}

// realMain 은 시험이 가짜 서버 · 시계로 부를 수 있게 갈라 둔 진입점임. baseURL 은 시험 전용(main 은 "" = 공식 기본 URL)이고
// 비어 있지 않으면 간격 하한 검사만 건너뜀(승인 창은 언제나 검사 — 시작 때와 /api/ 요청마다).
func realMain(args []string, log io.Writer, now func() time.Time, baseURL string) error {
	fs := flag.NewFlagSet("realresponse", flag.ContinueOnError)
	configDir := fs.String("config-dir", "", "Open API 자격 · 토큰 디렉터리(필수, 기본값 없음)")
	out := fs.String("out", "internal/official/testdata/a235", "응답 저장 디렉터리")
	dryRun := fs.Bool("dry-run", false, "보낼 요청 넷만 출력, 전송 0")
	gap := fs.Duration("gap", 2*time.Second, "호출 간격(최소 2s)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *configDir == "" {
		return errors.New("--config-dir is required")
	}
	if *dryRun {
		fmt.Fprintln(log, "dry-run: 0 requests sent. Planned /api/ GETs in order:")
		fmt.Fprintln(log, "1 GET /api/v1/stocks/all?commonShare=true&market=KOSPI&securityType=STOCK")
		fmt.Fprintln(log, "2 GET /api/v1/stocks?symbols=<first 200 symbols of 1, comma-joined>")
		fmt.Fprintln(log, "3 GET /api/v1/stocks/all?commonShare=true&market=NASDAQ&securityType=STOCK")
		fmt.Fprintln(log, "4 GET /api/v1/stocks?symbols=<first 200 symbols of 3, comma-joined>")
		fmt.Fprintf(log, "cap %d /api/ attempts, gap %s, out %s\n", maxAPIAttempts, *gap, *out)
		return nil
	}
	if *gap < 2*time.Second && baseURL == "" {
		return errors.New("--gap must be at least 2s")
	}
	if err := approvedWindow(now()); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(*out, "meta.json")); err == nil {
		return fmt.Errorf("%s/meta.json exists — a previous run; count its attempts before running again", *out)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	credFile, tokenFile, err := apppaths.OpenAPI(*configDir)
	if err != nil {
		return fmt.Errorf("resolving the Open API paths: %w", err)
	}
	if _, err := os.Stat(tokenFile); err != nil {
		return fmt.Errorf("token file missing under --config-dir; refusing to run")
	}
	// env 를 읽지 않음 — env 자격이 --config-dir 의 파일보다 먼저 쓰이면 전용 키 디렉터리가 못 박히지 않음(외부 리뷰 5, 선례 verify_reconcile.go noEnv).
	noEnv := func(string) string { return "" }
	creds, err := official.LoadCredentials(noEnv, credFile)
	if err != nil {
		return errors.New("reading the Open API credentials failed") // 원인 글에 자격 조각이 섞일 수 있어 버림
	}
	if creds == nil {
		return errors.New("no Open API credentials under --config-dir")
	}
	rec := newRecorder(now)
	opts := []official.Option{official.WithHTTPClient(&http.Client{Transport: rec, Timeout: 60 * time.Second})}
	if baseURL != "" {
		opts = append(opts, official.WithBaseURL(baseURL))
	}
	h := &harness{client: official.New(*creds, tokenFile, opts...), rec: rec, out: *out, gap: *gap, log: log}
	runErr := h.run(context.Background())
	_, stopped, attempts := rec.snapshot()
	fmt.Fprintf(log, "total /api/ attempts: %d (cap %d), stopped: %q\n", attempts, maxAPIAttempts, stopped)
	return runErr
}
