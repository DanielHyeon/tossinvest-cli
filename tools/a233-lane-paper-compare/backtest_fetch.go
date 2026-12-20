package main

// backtest_fetch.go 는 백테스트 일봉 받기의 고리임(design D11 받기 조건 · D10 148): 계획(후보군 · 기준일) → 지수 → 종목 순으로 쪽을 받아
// 체크포인트(쪽 파일 + 진행 원장)를 쓰고, 끝에 체크포인트만으로 계산 입력(inputs.json)과 빠진 범위(fetch/missing.json)를 다시 만듦.
// 재시도 규칙은 여기(page), 걸쇠 · 하루 상한 · 간격은 문(backtest_fetch_gate.go)에 있음. 규칙 코드와 실시간 상태에는 닿지 않음.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

const (
	fetchPlanFile     = "plan.json"
	fetchProgressFile = "progress.jsonl"
	fetchMissingFile  = "missing.json"
	fetchCallsFile    = "calls.jsonl"
	fetchLockFile     = "fetch.lock"
	fetchIndexDir     = "_index" // 지수 쪽의 폴더 이름이자 원장의 종목 칸 값 — 계획의 종목 이름으로는 못 씀(fetchLoadPlan)

	// 실행이 끝난 사유임(진행 원장의 stop 줄 · 종료 코드 · 빠진 범위 기록의 사유). done 만 종료 코드 0.
	fetchDone         = "done"             // 남은 요청 없음
	fetchIncomplete   = "incomplete"       // 끝까지 돌았지만 못 받은 종목이 있음(다시 실행하면 그 종목만 다시 받음)
	fetchStop429      = "stopped_429"      // 429 가 재시도 뒤에도 이어짐
	fetchStop403      = "stopped_403"      // 403 이 사다리 끝까지 이어짐
	fetchStopErrors   = "stopped_errors"   // 연속 세 종목 실패
	fetchStopIndex    = "stopped_index"    // 지수를 못 받음(또는 받은 지수 쪽이 서로 어긋남)
	fetchStopUniverse = "stopped_universe" // 후보군이 확인 불가이거나 계획으로 쓸 수 없음 — 계획을 쓰지 않음(까닭은 fail 줄의 사유)
)

// fetchReasonBadPlan 은 확인된 후보군이 계획 검사(fetchPlan.check)를 통과하지 못했을 때 fail 줄에 적는 사유임.
const fetchReasonBadPlan = "bad_plan"

// fetchPages 는 시장별로 받는 쪽 수임(한 쪽 200봉 — design D11 의 호출 추정 「KR 200 × 약 5쪽, US 500 × 약 4쪽」). 지수도 같은 쪽 수.
var fetchPages = map[Market]int{MarketKR: 5, MarketUS: 4}

// fetchBackoff 는 403 과 한도 미상 429 의 쉼 사다리(초)임(design D11 「1 → 2 → 4 → … 최대 60초」). 마지막 칸 뒤에도 실패하면 멈춤.
var fetchBackoff = []int{1, 2, 4, 8, 16, 32, 60}

// fetchFailStreak 은 연속 몇 종목이 실패하면 멈추는지임 — 서버가 죽었을 때 남은 종목마다 한 번씩 부르며 하루 상한을 태우지 않게.
// fetch429Limit 은 한도를 아는 모드에서 연속 몇 번째 429 에 멈추는지임(쉼은 그보다 한 번 적음).
const (
	fetchFailStreak = 3
	fetch429Limit   = 3
)

// fetchNamePattern 은 경로 조각으로 쓰는 이름(실행 id · 종목 코드)의 글자임. "." · ".." 는 fetchSafeName 이 따로 막음.
var fetchNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func fetchSafeName(s string) bool { return fetchNamePattern.MatchString(s) && s != "." && s != ".." }

// fetchPlan 은 계획 파일(fetch/plan.json)임 — 한 번만 쓰고 이어받는 실행은 그대로 읽음(날마다 순위가 바뀌어 종목이 들락거리지 않게).
// AsOf 는 계획을 만든 순간의 그 시장 현지 날짜임: 이 날짜 앞의 봉만 입력에 실림.
type fetchPlan struct {
	Market  Market   `json:"market"`
	AsOf    string   `json:"as_of"`
	Pages   int      `json:"pages"`
	Symbols []string `json:"symbols"`
}

// fetchLoadPlan 은 계획 파일을 읽음(없으면 nil). 시장이 다르거나 모양이 틀리면 거절 — 종목 이름은 폴더 이름이 되므로 경로 조각을 막음.
func fetchLoadPlan(dir string, m Market) (*fetchPlan, error) {
	path := filepath.Join(dir, fetchPlanFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("a233: backtest-fetch: %w", err)
	}
	var p fetchPlan
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("a233: backtest-fetch: %s: %w", path, err)
	}
	if p.Market != m {
		return nil, fmt.Errorf("a233: backtest-fetch: %s holds market %q, not %s — 이 실행 id 는 다른 시장의 것임", path, p.Market, m)
	}
	if err := p.check(); err != nil {
		return nil, fmt.Errorf("a233: backtest-fetch: %s: %w", path, err)
	}
	return &p, nil
}

func (p fetchPlan) check() error {
	if !officialValidDate(p.AsOf) || p.Pages < 1 || p.Pages > fetchPages[p.Market] || len(p.Symbols) == 0 {
		return errors.New("plan has a bad as_of, page count or an empty symbol list")
	}
	seen := map[string]bool{}
	for _, s := range p.Symbols {
		if !fetchSafeName(s) || s == fetchIndexDir || seen[s] {
			return errors.New("plan has a symbol that cannot be a folder name, or the same symbol twice")
		}
		seen[s] = true
	}
	return nil
}

// fetchLine 은 진행 원장(fetch/progress.jsonl)의 한 줄임. kind: start(실행 시작) · page(쪽 하나를 파일로 저장함) · mode(한도 모드가 바뀜) ·
// backoff(쉬고 같은 요청을 다시 함) · fail(그 종목을 이번 실행에서 건너뜀) · stop(실행 끝 — 사유 · 걸린 초 · 보낸 요청 수).
type fetchLine struct {
	Kind           string `json:"kind"`
	At             string `json:"at"`
	Symbol         string `json:"symbol,omitempty"` // 종목 코드, 지수는 "_index"
	Page           int    `json:"page,omitempty"`
	SHA256         string `json:"sha256,omitempty"`
	Bars           int    `json:"bars,omitempty"`
	Terminal       bool   `json:"terminal,omitempty"` // 이력이 이 쪽에서 끝남(응답에 nextBefore 없음)
	Mode           string `json:"mode,omitempty"`
	Limit          int    `json:"limit,omitempty"`
	Status         int    `json:"status,omitempty"`
	WaitSeconds    int    `json:"wait_seconds,omitempty"`
	Reason         string `json:"reason,omitempty"`
	ElapsedSeconds int    `json:"elapsed_seconds,omitempty"`
	Calls          int    `json:"calls,omitempty"`
}

// fetchWholeLines 는 줄 원장의 바이트에서 온전한 줄(줄바꿈으로 끝난 줄)만 고름. 둘째 값은 온전한 부분의 길이임 —
// 끝줄이 줄바꿈 없이 끊겨 있으면(쓰다가 죽음) 그 조각은 줄이 아님.
func fetchWholeLines(raw []byte) ([][]byte, int) {
	keep := bytes.LastIndexByte(raw, '\n') + 1
	var out [][]byte
	for _, l := range bytes.Split(raw[:keep], []byte("\n")) {
		if len(l) > 0 {
			out = append(out, l)
		}
	}
	return out, keep
}

// fetchOpenLedger 는 줄 원장을 덧붙이기용으로 열고 지금까지의 온전한 줄을 돌려줌. 끊긴 끝줄 조각은 잘라냄 — 두면 다음 줄이 그 조각에 붙어 두 줄을 다 잃음.
func fetchOpenLedger(path string) (*os.File, [][]byte, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, nil, err
	}
	raw, err := io.ReadAll(f)
	lines, keep := fetchWholeLines(raw)
	if err == nil && keep < len(raw) {
		err = f.Truncate(int64(keep))
	}
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, lines, nil
}

func fetchParseLines(lines [][]byte) ([]fetchLine, error) {
	out := make([]fetchLine, 0, len(lines))
	for i, l := range lines {
		var fl fetchLine
		if err := json.Unmarshal(l, &fl); err != nil {
			return nil, fmt.Errorf("progress line %d: %w", i+1, err)
		}
		out = append(out, fl)
	}
	return out, nil
}

// fetchReadLines 는 진행 원장을 읽음(없으면 빈 목록).
func fetchReadLines(path string) ([]fetchLine, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	lines, _ := fetchWholeLines(raw)
	return fetchParseLines(lines)
}

// fetchCountDay 는 호출 원장에서 그날(KST) 줄 수를 셈. 읽지 못한 줄은 그날 것으로 셈(덜 세지 않는 쪽).
func fetchCountDay(lines [][]byte, day string) int {
	n := 0
	for _, l := range lines {
		var c fetchCall
		var at time.Time
		err := json.Unmarshal(l, &c)
		if err == nil {
			at, err = time.Parse(time.RFC3339, c.At)
		}
		if err != nil || at.In(kst).Format(time.DateOnly) == day {
			n++
		}
	}
	return n
}

// fetchWriteFile 은 파일을 임시 파일 → fsync → rename 으로 씀(쓰다 죽어도 반쪽 파일이 그 이름으로 남지 않음).
func fetchWriteFile(path string, body []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(body)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return syncDir(dir)
}

func fetchSum(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// fetchCheckPage 는 쪽 본문 하나를 읽고 커서를 확인함(받은 직후와 이어받을 때 같은 검사). prevAt 은 이 쪽을 요청한 커서(첫 쪽은 0).
// 돌려주는 시각은 다음 쪽의 커서임. 이력 끝 쪽(nextBefore 없음)은 빈 쪽이어도 됨 — 그 앞에서 이력이 끝난 것.
func fetchCheckPage(body []byte, prevAt time.Time) (officialPage, time.Time, string) {
	pg := officialParsePage(body, officialPageSize)
	if pg.status != "" {
		return pg, time.Time{}, pg.reason
	}
	if pg.terminal {
		return pg, time.Time{}, ""
	}
	if len(pg.bars) == 0 {
		return pg, time.Time{}, officialReasonEmptyPage
	}
	next, err := time.Parse(time.RFC3339, pg.next)
	if err != nil {
		return pg, time.Time{}, officialReasonBadPage
	}
	// 커서는 앞 커서보다 엄격히 이르러야 함 — 아니면 다음 쪽이 같은 자리를 다시 줌(Daily 와 같은 규칙).
	if !prevAt.IsZero() && !next.Before(prevAt) {
		return pg, time.Time{}, officialReasonNoProgress
	}
	return pg, next, ""
}

// fetchStored 는 대조를 통과한 저장 쪽 하나임(원장 줄 + 그 파일 바이트에서 읽은 쪽).
type fetchStored struct {
	line   fetchLine
	page   officialPage
	nextAt time.Time
}

// fetchRun 은 받기 한 실행임.
type fetchRun struct {
	ctx    context.Context
	g      *fetchGate
	rec    *sourceRecorder
	r      officialReader // 간격을 지키는 읽기(fetchPaced)
	m      Market
	runDir string // <root>/<market>/<run-id>
	dir    string // runDir/fetch
	plan   *fetchPlan
	ledger *os.File
	lines  []fetchLine // 원장의 온전한 줄 전부(앞 실행 것 + 이번 실행이 쓴 것)
	mode   string      // 이번 실행이 마지막으로 원장에 적은 모드
	limit  int
}

// line 은 진행 원장에 한 줄을 덧붙이고 디스크에 고정함.
func (r *fetchRun) line(l fetchLine) error {
	l.At = r.g.now().In(kst).Format(time.RFC3339)
	b, err := json.Marshal(l)
	if err == nil {
		_, err = r.ledger.Write(append(b, '\n'))
	}
	if err == nil {
		err = r.ledger.Sync()
	}
	if err != nil {
		return fmt.Errorf("a233: backtest-fetch: 진행 원장 쓰기 실패: %w", err)
	}
	r.lines = append(r.lines, l)
	return nil
}

// noteMode 는 한도 모드(또는 본 가장 작은 Limit)가 바뀌었으면 원장에 적음. 미상이 된 뒤에는 Limit 을 적지 않음.
func (r *fetchRun) noteMode() error {
	mode, limit := r.g.mode, 0
	if mode == fetchModeKnown {
		limit = r.g.minLimit
	}
	if mode == "" || mode == r.mode && limit == r.limit {
		return nil
	}
	r.mode, r.limit = mode, limit
	return r.line(fetchLine{Kind: "mode", Mode: mode, Limit: limit})
}

// tokenFailed 는 방금 실패한 논리 호출이 토큰 발급에서 끝났으면 문의 걸쇠를 검: 가장 최근에 보낸 요청이 발급 POST 인데 호출이 실패했다면
// 발급이 2xx 였어도 쓸 토큰을 못 받은 것(받았다면 뒤에 GET 이 따라옴) — 두면 다음 호출마다 키 · 비밀키를 실은 POST 를 되풀이함.
func (r *fetchRun) tokenFailed() {
	if r.g.stop == "" && r.rec.tokenEnded() {
		r.g.stop = fetchStopToken
	}
}

func (r *fetchRun) pagePath(name string, page int) string {
	return filepath.Join(r.dir, name, fmt.Sprintf("%d.json", page))
}

// stored 는 한 종목(또는 지수)의 저장 쪽을 1쪽부터 이어지는 만큼 돌려줌. 원장에 줄이 있어도 파일이 없거나 바이트의 SHA-256 이 다르거나
// 읽히지 않으면 그 쪽부터 뒤는 받지 않은 것으로 봄. 커서는 원장이 아니라 대조를 통과한 바이트에서 읽음.
func (r *fetchRun) stored(name string) []fetchStored {
	last := map[int]fetchLine{}
	for _, l := range r.lines {
		if l.Kind == "page" && l.Symbol == name {
			last[l.Page] = l // 같은 쪽을 다시 받았으면 나중 줄
		}
	}
	var out []fetchStored
	var prevAt time.Time
	for p := 1; p <= r.plan.Pages; p++ {
		l, ok := last[p]
		if !ok {
			break
		}
		body, err := os.ReadFile(r.pagePath(name, p))
		if err != nil || fetchSum(body) != l.SHA256 {
			break
		}
		pg, nextAt, why := fetchCheckPage(body, prevAt)
		if why != "" {
			break
		}
		out = append(out, fetchStored{line: l, page: pg, nextAt: nextAt})
		if pg.terminal {
			break
		}
		prevAt = nextAt
	}
	return out
}

// complete 는 「다 받음」 인지임: 쪽 수를 채웠거나 마지막 쪽이 이력 끝.
func (r *fetchRun) complete(pages []fetchStored) bool {
	n := len(pages)
	return n > 0 && (n == r.plan.Pages || pages[n-1].page.terminal)
}

// page 는 쪽 하나를 받음(재시도 포함). 돌려주는 값: 본문, 건너뛸 사유(재시도하지 않는 실패), 멈춤 사유(실행 전체를 멈춤).
func (r *fetchRun) page(name, symbol string, index bool, page int, before string) ([]byte, string, string, error) {
	rung, hits := 0, 0
	for {
		var body []byte
		code, seen := 0, false
		ctx := official.WithAttemptObserver(r.ctx, func(t official.AttemptTrace) { body, code, seen = t.Body, t.StatusCode, true })
		var err error
		if index {
			_, err = r.r.MarketIndicatorCandles(ctx, symbol, "1d", officialPageSize, before)
		} else {
			_, err = r.r.Candles(ctx, symbol, "1d", officialPageSize, before, officialDailyAdjusted)
		}
		if lerr := r.noteMode(); lerr != nil {
			return nil, "", "", lerr
		}
		if err != nil {
			r.tokenFailed()
		}
		if r.g.stop != "" {
			return nil, "", r.g.stop, nil
		}
		if err == nil {
			if !seen || code < 200 || code >= 300 {
				return nil, officialReasonRawBodyMissing, "", nil
			}
			if rung > 0 || hits > 0 {
				r.g.slow *= 2 // 백오프 뒤 회복 — 평상 간격을 두 배로(되돌리지 않음)
			}
			return body, "", "", nil
		}
		got, wait := r.g.last, 0
		switch {
		case got.code == http.StatusTooManyRequests && r.g.mode == fetchModeKnown && got.lim.ok:
			// 한도를 아는 429: 서버가 알려 준 Reset 초를 쉬고 같은 요청. 연속 세 번째에서 멈춤.
			if hits++; hits == fetch429Limit {
				return nil, "", fetchStop429, nil
			}
			wait = got.lim.reset
		case got.code == http.StatusForbidden || got.code == http.StatusTooManyRequests:
			// 403(어느 모드든) · 한도 미상의 429: 사다리. 마지막 칸을 쉰 뒤에도 실패하면 멈춤.
			if rung == len(fetchBackoff) {
				if got.code == http.StatusForbidden {
					return nil, "", fetchStop403, nil
				}
				return nil, "", fetchStop429, nil
			}
			wait = fetchBackoff[rung]
			rung++
		default:
			// 5xx · 전송 오류 · 3xx · 4xx · 응답 모양 거절: 재시도하지 않음 — 이 종목은 이번 실행에서 건너뜀.
			_, reason := officialErrorOutcome(err)
			return nil, reason, "", nil
		}
		if lerr := r.line(fetchLine{Kind: "backoff", Symbol: name, Page: page, Status: got.code, WaitSeconds: wait}); lerr != nil {
			return nil, "", "", lerr
		}
		r.g.holdFor(time.Duration(wait) * time.Second)
	}
}

// series 는 한 종목(또는 지수)의 남은 쪽을 받음. 원장에 있고 대조를 통과한 쪽은 다시 요청하지 않음.
// 돌려주는 값: 건너뛴 사유(이 종목만), 멈춤 사유(실행 전체).
func (r *fetchRun) series(name, symbol string, index bool) (string, string, error) {
	have := r.stored(name)
	if r.complete(have) {
		return "", "", nil
	}
	before, prevAt := "", time.Time{}
	if n := len(have); n > 0 {
		before, prevAt = have[n-1].page.next, have[n-1].nextAt
	}
	for p := len(have) + 1; p <= r.plan.Pages; p++ {
		body, why, stop, err := r.page(name, symbol, index, p, before)
		if err != nil || stop != "" {
			return "", stop, err
		}
		var pg officialPage
		var nextAt time.Time
		if why == "" {
			pg, nextAt, why = fetchCheckPage(body, prevAt)
		}
		if why != "" {
			return why, "", r.line(fetchLine{Kind: "fail", Symbol: name, Page: p, Reason: why})
		}
		// 파일을 먼저, 원장 줄을 그 뒤에 — 줄이 있으면 파일이 있음(거꾸로면 죽었을 때 「받음」 줄만 남음).
		path := r.pagePath(name, p)
		err = os.MkdirAll(filepath.Dir(path), 0o700)
		if err == nil {
			err = fetchWriteFile(path, body)
		}
		if err != nil {
			return "", "", fmt.Errorf("a233: backtest-fetch: 쪽 저장 실패: %w", err)
		}
		if err := r.line(fetchLine{Kind: "page", Symbol: name, Page: p, SHA256: fetchSum(body), Bars: len(pg.bars), Terminal: pg.terminal}); err != nil {
			return "", "", err
		}
		if pg.terminal {
			break
		}
		before, prevAt = pg.next, nextAt
	}
	return "", "", nil
}

// makePlan 은 후보군을 실시간과 같은 규칙(buildUniverse)으로 한 번 짜서 계획 파일을 씀. 후보군이 확인 불가이거나 계획 검사를 통과하지 못하면
// 쓰지 않고(다음 실행이 다시 짬) 까닭을 fail 줄(종목 칸 없음)로 남김.
func (r *fetchRun) makePlan() (string, error) {
	asOf := r.g.now().In(markets[r.m].loc).Format(time.DateOnly)
	// 어댑터의 호출 상한은 쓰지 않음(하루 상한은 문이 봄) — 후보군은 많아야 십여 호출.
	u, _, err := newOfficialAdapter(r.r, fetchDailyCap).buildUniverse(r.ctx, r.m, asOf)
	if lerr := r.noteMode(); err == nil {
		err = lerr
	}
	if err != nil {
		return "", err
	}
	if u.Status != universeStatusOK {
		r.tokenFailed()
	}
	if r.g.stop != "" {
		return r.g.stop, nil
	}
	if u.Status != universeStatusOK {
		// 확인 불가 사유(어느 목록 · 어느 호출인지)를 원장에 남김 — 멈춤 사유 글자만으로는 다음 행동을 고를 수 없음.
		return fetchStopUniverse, r.line(fetchLine{Kind: "fail", Reason: u.Reason})
	}
	plan := fetchPlan{Market: r.m, AsOf: asOf, Pages: fetchPages[r.m]}
	for _, mem := range u.Members {
		plan.Symbols = append(plan.Symbols, mem.Symbol)
	}
	if plan.check() != nil {
		// 후보군은 확인됐지만 계획으로 쓸 수 없음(종목 0 · 폴더 이름이 될 수 없는 종목 코드) — 쓰면 다음 실행이 그 파일을 거절해 이 실행 id 가 막힘.
		return fetchStopUniverse, r.line(fetchLine{Kind: "fail", Reason: fetchReasonBadPlan})
	}
	body, err := encodeJSON(plan)
	if err == nil {
		err = fetchWriteFile(filepath.Join(r.dir, fetchPlanFile), body)
	}
	if err != nil {
		return "", fmt.Errorf("a233: backtest-fetch: 계획 저장 실패: %w", err)
	}
	r.plan = &plan
	return "", nil
}

// fetchAll 은 계획 → 지수 → 종목 순으로 받고 실행이 끝난 사유를 돌려줌.
func (r *fetchRun) fetchAll() (string, error) {
	if r.plan == nil {
		if stop, err := r.makePlan(); err != nil || stop != "" {
			return stop, err
		}
	}
	idx := supplyIndex[r.m]
	why, stop, err := r.series(fetchIndexDir, idx.symbol, idx.index)
	switch {
	case err != nil || stop != "":
		return stop, err
	case why != "":
		return fetchStopIndex, nil // 지수 없이는 아무것도 돌릴 수 없음
	}
	if _, _, why := r.bars(r.stored(fetchIndexDir)); why != "" {
		// 지수 쪽끼리 어긋남(같은 날짜에 다른 값 등) — 어느 쪽이 맞는지 고르지 않음. 저장한 쪽은 그대로라 이 실행 id 로는 풀리지 않음.
		return fetchStopIndex, r.line(fetchLine{Kind: "fail", Symbol: fetchIndexDir, Reason: why})
	}
	failed, streak := 0, 0
	for _, sym := range r.plan.Symbols {
		why, stop, err := r.series(sym, sym, false)
		if err != nil || stop != "" {
			return stop, err
		}
		if why == "" {
			streak = 0
			continue
		}
		failed++
		if streak++; streak == fetchFailStreak {
			return fetchStopErrors, nil
		}
	}
	if failed > 0 {
		return fetchIncomplete, nil
	}
	return fetchDone, nil
}

// bars 는 저장 쪽들을 날짜 오름차순 일봉으로 합침. 봉은 기준일 앞 날짜만 실음(덜 닫힌 당일 봉을 빼고, 받은 날이 달라도 모든 종목이 같은 끝날을 갖게).
// 둘째 값은 받은 가장 옛 봉의 날짜(기준일과 무관), 셋째는 합치지 못한 사유(쪽 사이 같은 이름표에 다른 값 duplicate_conflict · 커서보다 늦은 봉 bad_page).
func (r *fetchRun) bars(pages []fetchStored) ([]DailyBar, string, string) {
	var merged officialBars
	var upper time.Time
	for _, p := range pages {
		if why := merged.add(p.page.bars, upper); why != "" {
			return nil, "", why
		}
		upper = p.nextAt
	}
	var out []DailyBar
	oldest := ""
	for _, b := range merged.timed() {
		day := b.at.In(markets[r.m].loc).Format(time.DateOnly)
		if oldest == "" {
			oldest = day
		}
		if day < r.plan.AsOf {
			x := b.bar
			out = append(out, DailyBar{Timestamp: x.Timestamp, Open: x.Open, High: x.High, Low: x.Low, Close: x.Close, Volume: x.Volume})
		}
	}
	return out, oldest, ""
}

// fetchSummary 는 진행 원장에서 받기 요약을 셈(여러 실행의 합).
func fetchSummary(lines []fetchLine, asOf string) *BacktestFetch {
	f := &BacktestFetch{AsOf: asOf}
	open := false
	for _, l := range lines {
		switch l.Kind {
		case "start":
			if open {
				f.Unfinished++ // 앞 실행이 끝 줄 없이 끊김
			}
			open = true
		case "stop":
			open = false
			f.ElapsedSeconds += l.ElapsedSeconds
			f.Calls += l.Calls
		case "backoff":
			f.Backoffs++
		case "mode":
			switch {
			case l.Mode == fetchModeUnknown:
				f.Mode, f.Limit = fetchModeUnknown, 0 // 한 번이라도 미상이면 미상
			case f.Mode != fetchModeUnknown:
				f.Mode = fetchModeKnown
				if f.Limit == 0 || l.Limit < f.Limit {
					f.Limit = l.Limit
				}
			}
		}
	}
	if open {
		f.Unfinished++
	}
	return f
}

// build 는 체크포인트만으로 계산 입력과 빠진 범위 기록을 다시 만듦(네트워크 0). reason 은 이번 실행이 끝난 사유임.
// 지수를 다 받지 못했으면 입력 파일을 쓰지 않음(있던 것은 지움 — 지금의 체크포인트로 만들 수 없는 입력이 남지 않게). 돌려주는 값: 입력에 실은 종목 수, 입력을 썼는지.
func (r *fetchRun) build(reason string) (int, bool, error) {
	in := BacktestInputs{Market: r.m, Daily: map[string][]DailyBar{}}
	source := func(name string, pages []fetchStored) {
		for _, p := range pages {
			in.Sources = append(in.Sources, BacktestSource{Symbol: name, Page: p.line.Page, SHA256: p.line.SHA256, FetchedAt: p.line.At})
		}
	}
	first, last := "", ""
	if idx := r.stored(fetchIndexDir); r.complete(idx) {
		if bars, _, why := r.bars(idx); why == "" && len(bars) > 0 {
			in.IndexDaily = bars
			source(fetchIndexDir, idx)
			first, _ = dailyDate(markets[r.m], bars[0].Timestamp)
			last, _ = dailyDate(markets[r.m], bars[len(bars)-1].Timestamp)
		}
	}
	// 이번 실행이 적은 실패 사유(종목별 마지막 것). 앞 실행의 실패 줄은 쓰지 않음 — 그 뒤 사정이 달라졌을 수 있음.
	failed := map[string]string{}
	for _, l := range r.lines {
		switch l.Kind {
		case "start":
			clear(failed)
		case "fail":
			failed[l.Symbol] = l.Reason
		}
	}
	for _, sym := range r.plan.Symbols {
		pages := r.stored(sym)
		bars, oldest, why := r.bars(pages)
		to := last
		switch {
		case !r.complete(pages):
			// 덜 받은 종목은 통째로 뺌(받은 쪽만 싣지 않음 — 짧은 이력으로 52주 고가 · 긴 이동평균이 계산되지 않게).
			if why = failed[sym]; why == "" {
				why = reason
			}
			if oldest != "" {
				if d, err := time.Parse(time.DateOnly, oldest); err == nil {
					to = d.AddDate(0, 0, -1).Format(time.DateOnly)
				}
			}
		case why != "":
		case len(bars) == 0:
			why = officialReasonNoBarsAsOf // 다 받았지만 기준일 앞의 봉이 없음(갓 상장)
		default:
			in.Daily[sym] = bars
			source(sym, pages)
			continue
		}
		in.Missing = append(in.Missing, BacktestMissing{Symbol: sym, From: first, To: to, Reason: why})
	}
	in.Missing = backtestSortedMissing(in.Missing)
	in.Fetch = fetchSummary(r.lines, r.plan.AsOf)
	if in.Missing == nil {
		in.Missing = []BacktestMissing{}
	}
	body, err := encodeJSON(in.Missing)
	if err == nil {
		err = fetchWriteFile(filepath.Join(r.dir, fetchMissingFile), body)
	}
	inputs := filepath.Join(r.runDir, backtestInputsFile)
	if err == nil && in.IndexDaily == nil {
		if err = os.Remove(inputs); errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		return 0, false, err
	}
	if err == nil {
		body, err = encodeJSON(in)
	}
	if err == nil {
		err = fetchWriteFile(inputs, body)
	}
	if err != nil {
		return 0, false, fmt.Errorf("a233: backtest-fetch: 입력 저장 실패: %w", err)
	}
	return len(in.Daily), true, nil
}

// run 은 한 실행 전체임: 시작 줄 → 받기 → 끝 줄 → 입력 다시 만들기 → 한 줄 요약. 끝난 사유가 done 이 아니면 오류(종료 코드 1).
// 파일 · 원장 쓰기 오류로 중단하면 끝 줄을 쓰지 않음 — 다음 요약이 「끝 줄 없이 끊긴 실행」 으로 셈.
func (r *fetchRun) run(out io.Writer) error {
	t0 := r.g.now()
	if err := r.line(fetchLine{Kind: "start"}); err != nil {
		return err
	}
	reason, err := r.fetchAll()
	if err != nil {
		return err
	}
	if err := r.line(fetchLine{Kind: "stop", Reason: reason, ElapsedSeconds: int(r.g.now().Sub(t0) / time.Second), Calls: r.g.sent}); err != nil {
		return err
	}
	if r.plan == nil {
		return fmt.Errorf("a233: backtest-fetch: %s — 계획(후보군)을 만들지 못해 받은 것이 없음", reason)
	}
	n, wrote, err := r.build(reason)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "backtest-fetch: %s %s · 종목 %d/%d · 이번 실행 호출 %d회\n", r.m, reason, n, len(r.plan.Symbols), r.g.sent)
	if wrote {
		fmt.Fprintf(out, "다음: a233-lane-paper-compare backtest --market %s --months N --dir %s\n", r.m, r.runDir)
	}
	if reason != fetchDone {
		return fmt.Errorf("a233: backtest-fetch: %s — 다 받지 못함(사유별 다음 행동은 runbook 「백테스트 일봉 받기」)", reason)
	}
	return nil
}
