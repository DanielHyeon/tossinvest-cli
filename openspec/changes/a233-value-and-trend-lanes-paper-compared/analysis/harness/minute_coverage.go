//go:build ignore

// a233 분봉 공백 측정 하네스(읽기 전용 GET 만 사용함).
// 실행: go run openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/minute_coverage.go --config-dir <dir>
// 공식 /api/v1/candles 만 부르고 주문 · 변경 경로는 쓰지 않음. 실호출(HTTP 시도) 수는 관측자로 세어 상한을 넘기 전에 멈춤.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	paths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

var maxAttempts = 28 // 사용자 상한 30 아래로 둔 하드 스톱(--volume-reconcile 은 자기 상한을 씀)

var attempts int

type session struct {
	market, symbol string
	open, close    time.Time // 정규장 경계(현지 시각)
}

func main() {
	configDir := flag.String("config-dir", "", "Open API 자격 · 토큰 캐시 디렉터리(필수 — 기본 경로로 떨어지면 토큰 전쟁 위험)")
	krEdges := flag.Bool("kr-edges", false, "005930 2026-12-04 장 시작 · 마감 주변 봉 원문만 출력(2회 호출)")
	dailyDepth := flag.Bool("daily-depth", false, "ONEQ(/candles 1d) · KOSPI(/market-indicators/KOSPI/candles 1d) 일봉 이력 깊이(상한 12 호출)")
	volRecon := flag.Bool("volume-reconcile", false, "ONEQ · AAPL 1분봉 거래량 합 vs 일봉 거래량 대조(US 2026-11-30~12-04, 상한 58 시도)")
	krRecon := flag.Bool("kr-volume-reconcile", false, "005930(12-02~04) · 000660(12-04) 1분봉 구간별 합 · OHLC vs 일봉 대조(NXT 섞임, 상한 24 시도)")
	kospiShape := flag.Bool("kospi-1m-shape", false, "KOSPI 지수 1분봉(/market-indicators/KOSPI/candles 1m) 모양 — 2026-12-04 두 창(상한 2 시도)")
	krSource := flag.Bool("kr-daily-source", false, "KR 일봉 시가 · 종가 출처 대조(종목 × 거래일, 상한 90 시도)")
	krProbe := flag.Bool("kr-page-probe", false, "1분봉 쪽 크기 상한 확인: 005930 before 2026-12-04 15:45 count 1000 한 번(--kr-daily-source 상한에 포함)")
	flag.BoolVar(&cacheOnly, "cache-only", false, "응답 캐시에 없으면 호출하지 않고 실패")
	flag.StringVar(&cacheDir, "cache-dir", "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/measurements/bars", "응답 원문 캐시 디렉터리")
	symList := flag.String("symbols", "005930,000660,035420,005380", "--kr-daily-source 종목(쉼표)")
	nDays := flag.Int("days", 10, "--kr-daily-source 거래일 수(2026-12-04 이하 최근)")
	followup := flag.Bool("kr-followup", false, "후속: KOSPI 지수 일봉 vs 캐시된 지수 1분봉 + 12-04 종목 20:00 창 4건, 어긋나면 051910 조건부(이번 실행 하드 캡 9 시도)")
	flag.Parse()
	if *configDir == "" {
		fail(errors.New("--config-dir 필수"))
	}
	credFile, tokenFile, err := paths.OpenAPI(*configDir)
	if err != nil {
		fail(err)
	}
	// 토큰 캐시가 이미 있어야만 진행함 — 새 캐시를 만들면 같은 키에 둘째 캐시가 생길 수 있음.
	if _, err := os.Stat(tokenFile); err != nil {
		fail(fmt.Errorf("기존 토큰 캐시 없음(새 캐시 생성 거부): %w", err))
	}
	creds, err := official.LoadCredentials(func(string) string { return "" }, credFile) // 환경변수 키 무시, 파일 키만 사용
	if err != nil || creds == nil {
		fail(fmt.Errorf("자격 읽기 실패: %v", err))
	}
	client := official.New(*creds, tokenFile)
	ctx := official.WithAttemptObserver(context.Background(), func(official.AttemptTrace) { attempts++ })

	if *krEdges {
		// 동시호가 체결이 어느 이름표 봉에 실리는지 보려고 경계 봉 원문을 그대로 찍음.
		for _, before := range []string{"2026-12-04T09:05:00+09:00", "2026-12-04T15:35:00+09:00"} {
			guard()
			p, err := client.StrictMinuteCandles(ctx, "KR", "005930", 20, before)
			if err != nil {
				fail(err)
			}
			for _, k := range p.Candles {
				fmt.Printf("KR 005930 before=%s %s vol=%s close=%s\n", before, k.Timestamp, k.Volume, k.Close)
			}
		}
		fmt.Printf("attempts=%d\n", attempts)
		return
	}
	if *dailyDepth {
		dailyDepthRun(ctx, client)
		return
	}
	if *volRecon {
		volumeReconcile(ctx, client)
		return
	}
	if *krRecon {
		krVolumeReconcile(ctx, client)
		return
	}
	if *kospiShape {
		kospi1mShape(ctx, client)
		return
	}
	if *krProbe {
		krPageProbe(ctx, client)
		return
	}
	if *followup {
		krFollowup(ctx, client)
		return
	}
	if *krSource {
		krDailySource(ctx, client, strings.Split(*symList, ","), *nDays)
		return
	}
	ny, _ := time.LoadLocation("America/New_York")
	seoul, _ := time.LoadLocation("Asia/Seoul")
	us := func(sym string, y, m, d int) session {
		return session{"US", sym, time.Date(y, time.Month(m), d, 9, 30, 0, 0, ny), time.Date(y, time.Month(m), d, 16, 0, 0, 0, ny)}
	}
	var sessions []session
	// 최근 완료 US 정규장 5일(ET 날짜): 2026-11-30(월)~12-04(금), 공휴일 · 조기폐장 없음. 12-05 는 토요일.
	sessions = append(sessions, us("ONEQ", 2026, 11, 30))
	for d := 1; d <= 4; d++ {
		sessions = append(sessions, us("ONEQ", 2026, 12, d))
	}
	sessions = append(sessions, us("AAPL", 2026, 12, 4))
	sessions = append(sessions, session{"KR", "005930", time.Date(2026, 12, 4, 9, 0, 0, 0, seoul), time.Date(2026, 12, 4, 15, 30, 0, 0, seoul)})

	fmt.Printf("run_start_utc=%s\n", time.Now().UTC().Format(time.RFC3339))
	for _, s := range sessions {
		measure(ctx, client, s)
	}
	daily(ctx, client, "ONEQ")
	fmt.Printf("run_end_utc=%s attempts=%d\n", time.Now().UTC().Format(time.RFC3339), attempts)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "ERROR:", err)
	os.Exit(1)
}

func guard() {
	if attempts >= maxAttempts {
		fail(fmt.Errorf("호출 상한 %d 도달 — 중단", maxAttempts))
	}
	time.Sleep(400 * time.Millisecond) // 공유 쿼터 배려
}

type bar struct {
	raw string
	t   time.Time
	vol float64
}

// measure 는 정규장 끝+10분을 before 로 잡고 정규장 시작 전까지 최대 3쪽을 거슬러 읽음.
func measure(ctx context.Context, c *official.Client, s session) {
	loc := s.open.Location()
	before := s.close.Add(10 * time.Minute).Format(time.RFC3339)
	var bars []bar
	offsets := map[string]int{}
	var sample []string
	for page := 0; page < 3; page++ {
		guard()
		p, err := c.StrictMinuteCandles(ctx, s.market, s.symbol, 200, before)
		if err != nil {
			fmt.Printf("%s %s %s page=%d ERROR %v\n", s.market, s.symbol, s.open.Format("2006-01-02"), page, err)
			return
		}
		for _, k := range p.Candles {
			t, _ := time.Parse(time.RFC3339, k.Timestamp)
			v, _ := strconv.ParseFloat(k.Volume, 64)
			bars = append(bars, bar{k.Timestamp, t, v})
			offsets[k.Timestamp[len(k.Timestamp)-6:]]++
			if len(sample) < 3 {
				sample = append(sample, fmt.Sprintf("%s vol=%s cur=%s", k.Timestamp, k.Volume, k.Currency))
			}
		}
		if p.Terminal || len(p.Candles) == 0 || !bars[len(bars)-1].t.After(s.open.Add(-time.Minute)) {
			break
		}
		before = p.NextBefore
	}
	// 정규장 창 안의 봉을 두 규약으로 셈: 닫는 시각 라벨(open+1m..close), 여는 시각 라벨(open..close-1m).
	n := int(s.close.Sub(s.open) / time.Minute)
	present := map[int64]bar{}
	outside, pre, post := 0, 0, 0
	var zeroLabels []string
	for _, b := range bars {
		if b.t.Before(s.open) || b.t.After(s.close) {
			outside++
			if b.t.Before(s.open) && b.t.After(s.open.Add(-24*time.Hour+time.Duration(n)*time.Minute)) {
				pre++ // 같은 날 정규장 전(전일 정규장 종료 이후)
			} else if b.t.After(s.close) {
				post++
			}
			continue
		}
		if b.vol == 0 {
			zeroLabels = append(zeroLabels, b.t.In(loc).Format("15:04"))
		}
		present[b.t.Unix()] = b
	}
	_, hasOpenLabel := present[s.open.Unix()]
	_, hasCloseLabel := present[s.close.Unix()]
	// 간격: 받은 봉(최신→과거) 사이 차이 분포(창 안만)
	spacing := map[int]int{}
	var prev time.Time
	for i := len(bars) - 1; i >= 0; i-- {
		b := bars[i]
		if b.t.Before(s.open) || b.t.After(s.close) {
			continue
		}
		if !prev.IsZero() {
			spacing[int(b.t.Sub(prev)/time.Minute)]++
		}
		prev = b.t
	}
	fmt.Printf("\n== %s %s session=%s window_local=%s..%s expected=%d\n", s.market, s.symbol, s.open.Format("2006-01-02"),
		s.open.Format("15:04"), s.close.Format("15:04"), n)
	fmt.Printf("fetched_bars=%d outside_window(incl. bars outside regular session)=%d offsets=%v label_at_open(%s)=%v label_at_close(%s)=%v\n",
		len(bars), outside, offsets, s.open.Format("15:04"), hasOpenLabel, s.close.Format("15:04"), hasCloseLabel)
	if len(bars) > 0 {
		fmt.Printf("fetched_range=%s .. %s\n", bars[len(bars)-1].raw, bars[0].raw)
	}
	fmt.Printf("sample_newest=%v\n", sample)
	fmt.Printf("outside_split: after_close(<=fetch before)=%d before_open_since_prev_close=%d zero_volume_labels_in_window=%v\n", post, pre, zeroLabels)
	fmt.Printf("spacing_minutes_within_window=%v\n", spacing)
	for _, conv := range []struct {
		name  string
		first time.Time
	}{{"close-label(open+1..close)", s.open.Add(time.Minute)}, {"open-label(open..close-1)", s.open}} {
		missing, zero, run, longest := 0, 0, 0, 0
		var runStart, longestStart time.Time
		var gaps []string
		for i := 0; i < n; i++ {
			t := conv.first.Add(time.Duration(i) * time.Minute)
			b, ok := present[t.Unix()]
			if ok && b.vol == 0 {
				zero++
			}
			if !ok {
				missing++
				if run == 0 {
					runStart = t
				}
				run++
			}
			if ok || i == n-1 {
				if run > 0 {
					gaps = append(gaps, fmt.Sprintf("%s+%d", runStart.In(loc).Format("15:04"), run))
					if run > longest {
						longest, longestStart = run, runStart
					}
				}
				run = 0
			}
		}
		ls := "-"
		if longest > 0 {
			ls = fmt.Sprintf("%s len=%d", longestStart.In(loc).Format("15:04"), longest)
		}
		fmt.Printf("[%s] returned=%d omitted=%d zero_volume=%d longest_gap=%s gaps=%s\n",
			conv.name, n-missing, missing, zero, ls, strings.Join(gaps, ","))
	}
}

// daily 는 일봉 2쪽(각 200)을 읽고 개수 · 범위만 적음. nextBefore 는 원 본문에서 꺼냄.
func daily(ctx context.Context, c *official.Client, sym string) {
	before := ""
	total := 0
	var oldest, newest string
	for page := 0; page < 2; page++ {
		guard()
		var body []byte
		pctx := official.WithAttemptObserver(ctx, func(t official.AttemptTrace) { attempts++; body = t.Body }) // 관측자는 덮어쓰기라 여기서도 셈
		chart, err := c.Candles(pctx, sym, "1d", 200, before, true)
		if err != nil {
			fmt.Printf("\n== %s 1d page=%d ERROR %v\n", sym, page, err)
			return
		}
		var env struct {
			Result struct {
				Candles []struct {
					Timestamp string `json:"timestamp"`
				} `json:"candles"`
				NextBefore *string `json:"nextBefore"`
			} `json:"result"`
		}
		_ = json.Unmarshal(body, &env)
		total += len(chart.Candles)
		if page == 0 && len(env.Result.Candles) > 0 {
			newest = env.Result.Candles[0].Timestamp
		}
		if n := len(env.Result.Candles); n > 0 {
			oldest = env.Result.Candles[n-1].Timestamp
		}
		if env.Result.NextBefore == nil || *env.Result.NextBefore == "" {
			break
		}
		before = *env.Result.NextBefore
	}
	fmt.Printf("\n== %s 1d pages<=2 total_bars=%d newest=%s oldest=%s\n", sym, total, newest, oldest)
}

// reconCap 은 사용자 상한 60 아래로 둔 정지선. 한 호출이 재시도로 여러 시도를 쓸 수 있어 여유를 둠.
const reconCap = 58

// volumeReconcile 은 분봉 누락이 "체결 없음"인지 "피드 공백"인지 가리려고
// ET 날짜별 1분봉 거래량 합을 같은 API 의 일봉 거래량과 비교함. 상한 도달 시 fail 대신 멈추고 부분 결과를 표시함.
func volumeReconcile(ctx context.Context, c *official.Client) {
	ny, _ := time.LoadLocation("America/New_York")
	seoul, _ := time.LoadLocation("Asia/Seoul")
	var days []time.Time // ET 자정, 2026-11-30(월)~12-04(금)
	for i := 0; i < 5; i++ {
		days = append(days, time.Date(2026, 11, 30+i, 0, 0, 0, 0, ny))
	}
	start, end := days[0], days[4].AddDate(0, 0, 1)
	capHit := false
	fmt.Printf("run_start_utc=%s cap=%d\n", time.Now().UTC().Format(time.RFC3339), reconCap)
	for _, sym := range []string{"ONEQ", "AAPL"} {
		// 일봉: 최신부터 8개(adjusted=false — 분봉 strict 읽기와 같은 비조정 기준).
		daily := map[string]float64{}
		if attempts >= reconCap {
			capHit = true
		} else {
			time.Sleep(400 * time.Millisecond)
			ch, err := c.Candles(ctx, sym, "1d", 8, "", false)
			if err != nil {
				fmt.Printf("%s 1d ERROR %v\n", sym, err)
			}
			for _, k := range ch.Candles {
				d := k.Time.In(ny).Format("2006-01-02")
				fmt.Printf("%s 1d timestamp=%s ET=%s vol=%.0f\n", sym, k.Time.Format(time.RFC3339), k.Time.In(ny).Format("2006-01-02 15:04 MST"), k.Volume)
				daily[d] = k.Volume
			}
		}
		// 분봉: ET 12-05 00:00 이하 닫는 시각부터 ET 11-30 00:00 까지 거슬러 읽음(중복 이름표는 한 번만 셈).
		seen := map[int64]bar{}
		before := end.In(seoul).Format(time.RFC3339)
		pages, dup := 0, 0
		var oldest time.Time
		for {
			if attempts >= reconCap {
				capHit = true
				break
			}
			time.Sleep(400 * time.Millisecond)
			p, err := c.StrictMinuteCandles(ctx, "US", sym, 200, before)
			if err != nil {
				fmt.Printf("%s 1m page=%d ERROR %v\n", sym, pages, err)
				break
			}
			pages++
			for _, k := range p.Candles {
				t, _ := time.Parse(time.RFC3339, k.Timestamp)
				v, _ := strconv.ParseFloat(k.Volume, 64)
				if _, ok := seen[t.Unix()]; ok {
					dup++
					continue
				}
				seen[t.Unix()] = bar{k.Timestamp, t, v}
				if oldest.IsZero() || t.Before(oldest) {
					oldest = t
				}
			}
			if p.Terminal || len(p.Candles) == 0 || !oldest.After(start) || p.NextBefore == "" {
				break
			}
			before = p.NextBefore
		}
		fmt.Printf("%s 1m pages=%d unique_bars=%d duplicate_labels=%d oldest=%s attempts_so_far=%d\n", sym, pages, len(seen), dup, oldest.In(ny).Format("2006-01-02 15:04 MST"), attempts)
		fmt.Printf("%-4s %-10s %6s %6s %6s %14s %14s %14s %14s %9s %9s %9s %s\n", "sym", "ET_date", "n_reg", "n_ext", "n_all", "V_reg", "V_ext", "V_all", "V_day", "reg/day", "ext/day", "all/day", "coverage")
		for _, d := range days {
			o, cl := d.Add(9*time.Hour+30*time.Minute), d.Add(16*time.Hour)
			eo, ec := d.Add(4*time.Hour), d.Add(20*time.Hour)
			next := d.AddDate(0, 0, 1)
			var nReg, nExt, nAll int
			var vReg, vExt, vAll float64
			for _, b := range seen {
				// 닫는 시각 이름표 기준 반열린 구간 (a, b].
				in := func(a, z time.Time) bool { return b.t.After(a) && !b.t.After(z) }
				if in(d, next) {
					nAll++
					vAll += b.vol
				}
				if in(eo, ec) {
					nExt++
					vExt += b.vol
				}
				if in(o, cl) {
					nReg++
					vReg += b.vol
				}
			}
			cov := "complete"
			if oldest.IsZero() || oldest.After(d) {
				cov = "INCOMPLETE(fetch did not reach ET 00:00)"
			}
			vd, ok := daily[d.Format("2006-01-02")]
			ratio := func(v float64) string {
				if !ok || vd == 0 {
					return "n/a"
				}
				return fmt.Sprintf("%.4f", v/vd)
			}
			vds := "missing"
			if ok {
				vds = fmt.Sprintf("%.0f", vd)
			}
			fmt.Printf("%-4s %-10s %6d %6d %6d %14.0f %14.0f %14.0f %14s %9s %9s %9s %s\n", sym, d.Format("2006-01-02"), nReg, nExt, nAll, vReg, vExt, vAll, vds, ratio(vReg), ratio(vExt), ratio(vAll), cov)
		}
	}
	fmt.Printf("run_end_utc=%s attempts=%d cap_hit=%v\n", time.Now().UTC().Format(time.RFC3339), attempts, capHit)
}

// depthCap 은 --daily-depth 모드 전체 호출 상한(사용자 지시 12). symbolBudget 은 ONEQ 가 다 써서 KOSPI 를 못 재는 일을 막으려는 몫.
const (
	depthCap     = 12
	symbolBudget = 6
	depthTarget  = 2000
)

// dailyDepthRun 은 일봉을 before 로 거슬러 읽어 API 가 주는 이력의 끝(빈 · 짧은 쪽)을 찾음.
// 이력 끝에 닿지 못하고 몫 · 상한에서 멈추면 그렇게 표시하고, 그때 200번째 오래된 봉은 하한이 아니라 "미확정"임.
func dailyDepthRun(ctx context.Context, c *official.Client) {
	ny, _ := time.LoadLocation("America/New_York")
	seoul, _ := time.LoadLocation("Asia/Seoul")
	type page struct {
		ts         []string // 최신 → 과거
		nextBefore string
	}
	// ONEQ: /candles 는 domain.Chart 가 nextBefore · 원문 timestamp 를 버리므로 본문을 직접 읽음.
	oneq := func(before string) (page, error) {
		var body []byte
		pctx := official.WithAttemptObserver(ctx, func(t official.AttemptTrace) { attempts++; body = t.Body }) // 관측자는 덮어쓰기라 여기서 셈
		if _, err := c.Candles(pctx, "ONEQ", "1d", 200, before, true); err != nil {
			return page{}, err
		}
		var env struct {
			Result struct {
				Candles []struct {
					Timestamp string `json:"timestamp"`
				} `json:"candles"`
				NextBefore *string `json:"nextBefore"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &env); err != nil {
			return page{}, err
		}
		var p page
		for _, k := range env.Result.Candles {
			p.ts = append(p.ts, k.Timestamp)
		}
		if env.Result.NextBefore != nil {
			p.nextBefore = *env.Result.NextBefore
		}
		return p, nil
	}
	kospi := func(before string) (page, error) {
		r, err := c.MarketIndicatorCandles(ctx, "KOSPI", "1d", 200, before)
		if err != nil {
			return page{}, err
		}
		p := page{nextBefore: r.NextBefore}
		for _, k := range r.Candles {
			p.ts = append(p.ts, k.Timestamp)
		}
		return p, nil
	}
	fmt.Printf("run_start_utc=%s cap=%d per_symbol_budget=%d target=%d\n", time.Now().UTC().Format(time.RFC3339), depthCap, symbolBudget, depthTarget)
	for _, sp := range []struct {
		name  string
		loc   *time.Location
		fetch func(string) (page, error)
	}{{"ONEQ", ny, oneq}, {"KOSPI", seoul, kospi}} {
		startAttempts := attempts
		budgetEnd := startAttempts + symbolBudget
		if sp.name == "KOSPI" {
			budgetEnd = depthCap // KOSPI 는 남은 상한 전부
		}
		seen := map[string]bool{}
		var all []string // 최신 → 과거, 중복 제거
		before, stop, pages, dup := "", "", 0, 0
		for {
			if attempts >= depthCap || attempts >= budgetEnd {
				stop = fmt.Sprintf("CAP(attempts=%d, symbol budget end=%d, total cap=%d)", attempts, budgetEnd, depthCap)
				break
			}
			time.Sleep(400 * time.Millisecond)
			p, err := sp.fetch(before)
			if err != nil {
				stop = "ERROR " + err.Error()
				break
			}
			pages++
			for _, t := range p.ts {
				if seen[t] {
					dup++
					continue
				}
				seen[t] = true
				all = append(all, t)
			}
			fmt.Printf("%s page=%d got=%d first=%s last=%s nextBefore=%q\n", sp.name, pages, len(p.ts), first(p.ts), last(p.ts), p.nextBefore)
			if len(p.ts) == 0 {
				stop = "HISTORY_END(empty page)"
				break
			}
			if len(p.ts) < 200 {
				stop = fmt.Sprintf("HISTORY_END(short page %d<200)", len(p.ts))
				break
			}
			if p.nextBefore == "" {
				stop = "HISTORY_END(nextBefore null)"
				break
			}
			if len(all) >= depthTarget {
				stop = fmt.Sprintf("TARGET(%d bars reached)", depthTarget)
				break
			}
			before = p.nextBefore
		}
		local := func(raw string) string {
			t, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return "unparsed"
			}
			return t.In(sp.loc).Format("2006-01-02 15:04 MST")
		}
		ma := "n/a(<200 bars)"
		if len(all) >= 200 {
			ma = fmt.Sprintf("%s local=%s", all[len(all)-200], local(all[len(all)-200]))
		}
		fmt.Printf("== %s total_bars=%d duplicate_labels=%d pages=%d calls=%d stop=%s\n", sp.name, len(all), dup, pages, attempts-startAttempts, stop)
		if len(all) > 0 {
			fmt.Printf("   newest=%s local=%s\n   oldest=%s local=%s\n   200th_oldest=%s\n", all[0], local(all[0]), all[len(all)-1], local(all[len(all)-1]), ma)
		}
	}
	fmt.Printf("run_end_utc=%s attempts=%d\n", time.Now().UTC().Format(time.RFC3339), attempts)
}

// krCap 은 --kr-volume-reconcile 전용 하드 상한(사용자 지시 24 시도).
const krCap = 24

type krBar struct {
	raw           string
	t             time.Time
	o, h, l, c, v float64
}

// krVolumeReconcile 은 KR 일봉(거래량 · OHLC)에 NXT 프리 · 애프터 체결이 섞이는지 보려고
// 그날 1분봉을 구간별(닫는 시각 이름표, KST)로 나눠 합한 값을 같은 API 의 일봉(adjusted=false)과 대조함.
// 오류(401 · 429 · 타임아웃 포함)는 재시도 없이 그 자리에서 전체를 멈추고 부분 결과만 표시함.
func krVolumeReconcile(ctx context.Context, c *official.Client) {
	seoul, _ := time.LoadLocation("Asia/Seoul")
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, seoul) }
	plan := []struct {
		sym  string
		days []time.Time
	}{{"005930", []time.Time{day(2), day(3), day(4)}}, {"000660", []time.Time{day(4)}}}
	stopped := ""
	// next 는 상한 · 오류 정지를 한 곳에서 판정함. 한 호출이 401 재시도로 2 시도를 쓸 수 있어 여유 2 를 둠.
	next := func() bool {
		if stopped != "" {
			return false
		}
		if attempts+2 > krCap {
			stopped = fmt.Sprintf("상한 도달(attempts=%d, cap=%d)", attempts, krCap)
			fmt.Println(stopped)
			return false
		}
		time.Sleep(400 * time.Millisecond)
		return true
	}
	pf := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	fmt.Printf("run_start_utc=%s cap=%d\n", time.Now().UTC().Format(time.RFC3339), krCap)
	for _, p := range plan {
		// 일봉: 원문 시각 · 값을 보려고 관측자로 본문을 직접 읽음(관측자는 덮어쓰기라 여기서도 셈).
		daily := map[string]krBar{}
		if next() {
			var body []byte
			pctx := official.WithAttemptObserver(ctx, func(t official.AttemptTrace) { attempts++; body = t.Body })
			n := krDailyCount(p.days[0], time.Now().In(seoul))
			if _, err := c.Candles(pctx, p.sym, "1d", n, "", false); err != nil {
				stopped = fmt.Sprintf("%s 1d ERROR %v", p.sym, err)
				fmt.Println(stopped)
			} else {
				var env struct {
					Result struct {
						Candles []struct {
							Timestamp  string `json:"timestamp"`
							OpenPrice  string `json:"openPrice"`
							HighPrice  string `json:"highPrice"`
							LowPrice   string `json:"lowPrice"`
							ClosePrice string `json:"closePrice"`
							Volume     string `json:"volume"`
						} `json:"candles"`
					} `json:"result"`
				}
				if err := json.Unmarshal(body, &env); err != nil {
					fmt.Printf("%s 1d body unmarshal ERROR %v\n", p.sym, err)
				}
				for _, k := range env.Result.Candles {
					t, err := time.Parse(time.RFC3339, k.Timestamp)
					fmt.Printf("%s 1d count=%d timestamp=%s parse_err=%v O=%s H=%s L=%s C=%s V=%s\n", p.sym, n, k.Timestamp, err != nil, k.OpenPrice, k.HighPrice, k.LowPrice, k.ClosePrice, k.Volume)
					if err == nil {
						daily[t.In(seoul).Format("2006-01-02")] = krBar{k.Timestamp, t, pf(k.OpenPrice), pf(k.HighPrice), pf(k.LowPrice), pf(k.ClosePrice), pf(k.Volume)}
					}
				}
			}
		}
		for _, d := range p.days {
			// 분봉: 그날 20:01 KST 부터 08:00 KST 이전 봉에 닿을 때까지 거슬러 읽음(중복 이름표는 한 번만 셈).
			seen := map[int64]krBar{}
			dup, unparsed, pages := 0, 0, 0
			var oldest time.Time
			before := d.Add(20*time.Hour + time.Minute).Format(time.RFC3339)
			for next() {
				pg, err := c.StrictMinuteCandles(ctx, "KR", p.sym, 200, before)
				if err != nil {
					stopped = fmt.Sprintf("%s %s 1m page=%d ERROR %v", p.sym, d.Format("2006-01-02"), pages, err)
					fmt.Println(stopped)
					break
				}
				pages++
				for _, k := range pg.Candles {
					t, err := time.Parse(time.RFC3339, k.Timestamp)
					if err != nil {
						unparsed++
						continue
					}
					if _, ok := seen[t.Unix()]; ok {
						dup++
						continue
					}
					seen[t.Unix()] = krBar{k.Timestamp, t, pf(k.Open), pf(k.High), pf(k.Low), pf(k.Close), pf(k.Volume)}
					if oldest.IsZero() || t.Before(oldest) {
						oldest = t
					}
				}
				if pg.Terminal || len(pg.Candles) == 0 || pg.NextBefore == "" || oldest.Before(d.Add(8*time.Hour)) {
					break
				}
				before = pg.NextBefore
			}
			krReport(p.sym, d, seen, dup, unparsed, pages, oldest, daily)
		}
	}
	fmt.Printf("run_end_utc=%s attempts=%d stopped=%q\n", time.Now().UTC().Format(time.RFC3339), attempts, stopped)
}

// krDailyCount 는 from 부터 마지막 완료 거래일까지의 평일 수(NXT 08:00 개장 전이면 오늘 제외).
// shortcut: 이 구간(2026-12-02~)에 KR 휴장일이 없다는 전제, 다른 날짜로 쓰면 휴장 달력으로 바꿀 것.
func krDailyCount(from, now time.Time) int {
	end := now
	if now.Hour() < 8 {
		end = now.AddDate(0, 0, -1)
	}
	n := 0
	for d := from; !d.After(end); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n++
		}
	}
	return n
}

// krReport 는 한 종목 · 날짜의 구간별 봉 수 · 0거래량 봉 수 · 거래량 합과 OHLC 대조를 출력함.
// 구간(닫는 시각 이름표, 반열린 (a, b], 같은 KST 날짜): pre = (00:00, 09:00], reg = (09:00, 15:30], aft = (15:30, 24:00).
// 가격 집계는 거래량 > 0 봉만 씀(KR 0거래량 봉은 자리채움이라 체결이 아님).
func krReport(sym string, d time.Time, seen map[int64]krBar, dup, unparsed, pages int, oldest time.Time, daily map[string]krBar) {
	date := d.Format("2006-01-02")
	var bars []krBar
	for _, b := range seen {
		if b.t.After(d) && b.t.Before(d.AddDate(0, 0, 1)) {
			bars = append(bars, b)
		}
	}
	sort.Slice(bars, func(i, j int) bool { return bars[i].t.Before(bars[j].t) })
	type agg struct {
		n, zero      int
		vol, hi, lo  float64
		first, last  *krBar // 거래량 > 0 첫 · 마지막 봉
		lfirst, llst string // 모든 봉(0거래량 포함) 첫 · 마지막 이름표
	}
	const pre, reg, aft, all = 0, 1, 2, 3
	var a [4]agg
	var b1531 *krBar
	for i := range bars {
		b := &bars[i]
		k := aft
		if !b.t.After(d.Add(9 * time.Hour)) {
			k = pre
		} else if !b.t.After(d.Add(15*time.Hour + 30*time.Minute)) {
			k = reg
		}
		if b.t.Equal(d.Add(15*time.Hour + 31*time.Minute)) {
			b1531 = b
		}
		for _, x := range []*agg{&a[k], &a[all]} {
			x.n++
			hm := b.t.In(d.Location()).Format("15:04")
			if x.lfirst == "" {
				x.lfirst = hm
			}
			x.llst = hm
			if b.v == 0 {
				x.zero++
				continue
			}
			x.vol += b.v
			if x.first == nil {
				x.first, x.hi, x.lo = b, b.h, b.l
			}
			x.last = b
			x.hi, x.lo = math.Max(x.hi, b.h), math.Min(x.lo, b.l)
		}
	}
	hm := func(b *krBar) string {
		if b == nil {
			return "-"
		}
		return b.t.In(d.Location()).Format("15:04")
	}
	dv, ok := daily[date]
	ratio := func(v float64) string {
		if !ok || dv.v == 0 {
			return "n/a"
		}
		return fmt.Sprintf("%.4f", v/dv.v)
	}
	cov := "complete"
	if oldest.IsZero() || !oldest.Before(d.Add(8*time.Hour)) {
		cov = "INCOMPLETE(fetch did not reach before 08:00 KST)"
	}
	vds := "missing"
	if ok {
		vds = fmt.Sprintf("%.0f", dv.v)
	}
	v1531 := 0.0
	if b1531 != nil {
		v1531 = b1531.v
	}
	fmt.Printf("\n%-6s %-10s %5s %5s %5s %5s %5s %5s %5s %5s %5s %12s %12s %12s %12s %12s %9s %9s %9s %4s %4s %s\n",
		"sym", "date", "pages", "n_pre", "n_reg", "n_aft", "n_all", "z_pre", "z_reg", "z_aft", "z_all", "V_pre", "V_reg", "V_aft", "V_all", "V_day", "reg/day", "all/day", "regA/day", "dup", "unp", "coverage")
	fmt.Printf("%-6s %-10s %5d %5d %5d %5d %5d %5d %5d %5d %5d %12.0f %12.0f %12.0f %12.0f %12s %9s %9s %9s %4d %4d %s\n",
		sym, date, pages, a[pre].n, a[reg].n, a[aft].n, a[all].n, a[pre].zero, a[reg].zero, a[aft].zero, a[all].zero,
		a[pre].vol, a[reg].vol, a[aft].vol, a[all].vol, vds, ratio(a[reg].vol), ratio(a[all].vol), ratio(a[reg].vol+v1531), dup, unparsed, cov)
	if len(bars) > 0 {
		fmt.Printf("  fetched_range(this date)=%s .. %s oldest_fetched=%s\n", bars[0].raw, bars[len(bars)-1].raw, oldest.Format(time.RFC3339))
	}
	fmt.Printf("  bounds labels(all bars) pre=%s..%s reg=%s..%s aft=%s..%s | traded(vol>0) pre=%s..%s reg=%s..%s aft=%s..%s\n",
		a[pre].lfirst, a[pre].llst, a[reg].lfirst, a[reg].llst, a[aft].lfirst, a[aft].llst,
		hm(a[pre].first), hm(a[pre].last), hm(a[reg].first), hm(a[reg].last), hm(a[aft].first), hm(a[aft].last))
	if b1531 != nil {
		fmt.Printf("  bar_15:31 raw=%s O=%.0f H=%.0f L=%.0f C=%.0f V=%.0f (regA = reg + this bar)\n", b1531.raw, b1531.o, b1531.h, b1531.l, b1531.c, b1531.v)
	}
	if a[reg].first == nil || !ok {
		fmt.Printf("  OHLC n/a (reg traded bars=%v daily=%v)\n", a[reg].first != nil, ok)
		return
	}
	r := a[reg]
	fmt.Printf("  OHLC day O=%.0f H=%.0f L=%.0f C=%.0f | reg O=%.0f(%s) H=%.0f L=%.0f C=%.0f(%s) | all H=%.0f L=%.0f | bar_15:31 C=%s\n",
		dv.o, dv.h, dv.l, dv.c, r.first.o, hm(r.first), r.hi, r.lo, r.last.c, hm(r.last), a[all].hi, a[all].lo, func() string {
			if b1531 == nil {
				return "-"
			}
			return fmt.Sprintf("%.0f", b1531.c)
		}())
	fmt.Printf("  same_reg H=%v L=%v O=%v C=%v | same_all H=%v L=%v | C_day==C_15:31=%v\n",
		dv.h == r.hi, dv.l == r.lo, dv.o == r.first.o, dv.c == r.last.c, dv.h == a[all].hi, dv.l == a[all].lo, b1531 != nil && dv.c == b1531.c)
}

func first(s []string) string {
	if len(s) == 0 {
		return "-"
	}
	return s[0]
}

func last(s []string) string {
	if len(s) == 0 {
		return "-"
	}
	return s[len(s)-1]
}

// ---------------------------------------------------------------------------
// 응답 원문 캐시(--kospi-1m-shape · --kr-page-probe · --kr-daily-source 공용)
// ---------------------------------------------------------------------------

var (
	cacheOnly bool
	cacheDir  string
	haltWhy   string // 401 · 429 · 상한 정지 사유 — 설정되면 이후 실호출 없음
)

// cacheReq 는 캐시 키가 되는 요청 파라미터 전부. 파일 이름은 이것에서만 유도함.
type cacheReq struct {
	Endpoint string `json:"endpoint"` // "candles" = /api/v1/candles, "indicator" = /api/v1/market-indicators/{sym}/candles
	Symbol   string `json:"symbol"`
	Interval string `json:"interval"`
	Count    int    `json:"count"`
	Before   string `json:"before"`
	Adjusted *bool  `json:"adjusted,omitempty"`
}

// cacheEntry 는 마지막 HTTP 시도의 본문을 그대로(AttemptTrace.Body) 담음 — 파싱 전 원문.
type cacheEntry struct {
	Request   cacheReq        `json:"request"`
	FetchedAt string          `json:"fetched_at_utc"`
	Attempts  int             `json:"attempts"`
	Statuses  []int           `json:"http_statuses"`
	Error     string          `json:"error,omitempty"`
	Body      json.RawMessage `json:"body,omitempty"`
	BodyText  string          `json:"body_text,omitempty"` // JSON 이 아닌 본문일 때만
}

func cacheName(r cacheReq) string {
	prefix := "kr"
	if r.Endpoint == "indicator" {
		prefix = "idx"
	}
	before := "latest"
	if r.Before != "" {
		t, err := time.Parse(time.RFC3339, r.Before)
		if err != nil {
			fail(fmt.Errorf("before 형식 오류 %q", r.Before))
		}
		seoul, _ := time.LoadLocation("Asia/Seoul")
		before = t.In(seoul).Format("20060102T1504")
	}
	adj := ""
	if r.Adjusted != nil {
		adj = fmt.Sprintf("-adj%v", *r.Adjusted)
	}
	return fmt.Sprintf("%s-%s-%s-before-%s-n%d%s.json.gz", prefix, r.Symbol, r.Interval, before, r.Count, adj)
}

// liveSpent 는 prefix 캐시 파일에 기록된 실시도 수 합 — 상한을 실행 단위가 아니라 측정 단위(여러 실행 합)로 지키려는 것.
func liveSpent(prefix string) int {
	names, _ := filepath.Glob(filepath.Join(cacheDir, prefix+"*.json.gz"))
	n := 0
	for _, p := range names {
		if e, err := readEntry(p); err == nil {
			n += e.Attempts
		} else {
			fail(fmt.Errorf("캐시 파일 읽기 실패 %s: %w", p, err))
		}
	}
	return n
}

func readEntry(path string) (cacheEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return cacheEntry{}, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return cacheEntry{}, err
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		return cacheEntry{}, err
	}
	var e cacheEntry
	return e, json.Unmarshal(b, &e)
}

// cachedGet 은 캐시가 있으면 호출 0 으로 그 본문을, 없으면 실호출 1회 후 결과(오류 포함)를 캐시에 남김.
// budget 은 이 실행에서 새 호출을 시작할 수 있는 시도 수 상한(호출 시작 전 attempts+1 <= budget).
// 한 호출 안의 401 재시도(최대 +2 시도)는 막을 수 없으므로 B 는 호출자가 여유 2 를 빼서 넘기고, A(상한 2)는 여유 없이 넘김 — 401 이면 그 뒤 즉시 정지.
func cachedGet(ctx context.Context, c *official.Client, r cacheReq, budget int) ([]byte, error) {
	path := filepath.Join(cacheDir, cacheName(r))
	if e, err := readEntry(path); err == nil {
		fmt.Fprintf(os.Stderr, "cache HIT %s\n", filepath.Base(path))
		body := []byte(e.Body)
		if e.BodyText != "" {
			body = []byte(e.BodyText)
		}
		halt(e.Statuses)
		if e.Error != "" {
			return body, errors.New(e.Error)
		}
		return body, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		fail(fmt.Errorf("캐시 파일 손상 %s: %w", path, err))
	}
	if cacheOnly {
		return nil, fmt.Errorf("cache miss %s (--cache-only)", filepath.Base(path))
	}
	if haltWhy != "" {
		return nil, fmt.Errorf("정지됨: %s", haltWhy)
	}
	if attempts+1 > budget {
		haltWhy = fmt.Sprintf("상한 도달(이번 실행 attempts=%d, 남은 몫=%d)", attempts, budget)
		return nil, errors.New(haltWhy)
	}
	time.Sleep(400 * time.Millisecond) // 공유 쿼터 배려(최소 250ms 지시 이상)
	var statuses []int
	var last []byte
	n := 0
	pctx := official.WithAttemptObserver(ctx, func(t official.AttemptTrace) {
		attempts++
		n++
		statuses = append(statuses, t.StatusCode)
		last = t.Body
	})
	var err error
	switch r.Endpoint {
	case "candles":
		_, err = c.Candles(pctx, r.Symbol, r.Interval, r.Count, r.Before, *r.Adjusted)
	case "indicator":
		_, err = c.MarketIndicatorCandles(pctx, r.Symbol, r.Interval, r.Count, r.Before)
	default:
		fail(fmt.Errorf("알 수 없는 endpoint %q", r.Endpoint))
	}
	e := cacheEntry{Request: r, FetchedAt: time.Now().UTC().Format(time.RFC3339Nano), Attempts: n, Statuses: statuses}
	if err != nil {
		e.Error = err.Error()
	}
	if json.Valid(last) {
		e.Body = last
	} else {
		e.BodyText = string(last)
	}
	writeEntry(path, e)
	fmt.Fprintf(os.Stderr, "cache MISS→LIVE %s attempts=%d statuses=%v\n", filepath.Base(path), n, statuses)
	halt(statuses)
	return last, err
}

// halt 는 401 · 429 가 한 번이라도 보이면 이후 실호출을 막음(사용자 안전 규칙 4).
func halt(statuses []int) {
	for _, s := range statuses {
		if s == 401 || s == 429 {
			haltWhy = fmt.Sprintf("HTTP %d 관측 — 즉시 정지", s)
		}
	}
}

// writeEntry 는 gzip 헤더 시각 0 · 이름 없음(기본값)으로 써서 같은 내용이면 같은 바이트가 되게 함.
func writeEntry(path string, e cacheEntry) {
	b, err := json.Marshal(e)
	if err != nil {
		fail(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		fail(err)
	}
	if err := zw.Close(); err != nil {
		fail(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		fail(err)
	}
}

// ---------------------------------------------------------------------------
// 측정 A — KOSPI 지수 1분봉 모양
// ---------------------------------------------------------------------------

func kospi1mShape(ctx context.Context, c *official.Client) {
	seoul, _ := time.LoadLocation("Asia/Seoul")
	budget := 2 - liveSpent("idx-KOSPI-1m-")
	fmt.Printf("run_start_utc=%s cap=2 prior_live_attempts=%d\n", time.Now().UTC().Format(time.RFC3339), 2-budget)
	for _, q := range []struct {
		before string
		n      int
	}{{"2026-12-04T09:41:00+09:00", 60}, {"2026-12-04T15:41:00+09:00", 30}} {
		r := cacheReq{Endpoint: "indicator", Symbol: "KOSPI", Interval: "1m", Count: q.n, Before: q.before}
		body, err := cachedGet(ctx, c, r, budget)
		fmt.Printf("\n== GET /api/v1/market-indicators/KOSPI/candles interval=1m count=%d before=%s\n", q.n, q.before)
		fmt.Printf("error=%v body_bytes=%d\n", err, len(body))
		var top map[string]json.RawMessage
		if json.Unmarshal(body, &top) != nil {
			fmt.Printf("raw_body(non-JSON)=%s\n", body)
			continue
		}
		var res map[string]json.RawMessage
		for _, k := range sortedKeys(top) {
			if k != "result" {
				fmt.Printf("top.%s=%s\n", k, top[k])
			}
		}
		if json.Unmarshal(top["result"], &res) != nil {
			fmt.Printf("top.result=%s\n", top["result"])
			continue
		}
		for _, k := range sortedKeys(res) {
			if k != "candles" {
				fmt.Printf("result.%s=%s\n", k, res[k])
			}
		}
		var cands []json.RawMessage
		_ = json.Unmarshal(res["candles"], &cands)
		fmt.Printf("result.candles (원문, 응답 순서):\n")
		for _, cd := range cands {
			fmt.Printf("  %s\n", cd)
		}
		shapeSummary(cands, seoul)
		if haltWhy != "" {
			fmt.Printf("HALT %s\n", haltWhy)
			break
		}
	}
	fmt.Printf("\nrun_end_utc=%s attempts_this_run=%d\n", time.Now().UTC().Format(time.RFC3339), attempts)
}

func sortedKeys(m map[string]json.RawMessage) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// shapeSummary 는 (a) 이름표 규약 (b) 거래량 필드 (c) 정규장 밖 봉 (d) 빈 분 처리를 기계적으로 셈.
func shapeSummary(cands []json.RawMessage, loc *time.Location) {
	fieldCount := map[string]int{}
	volKind := map[string]int{} // absent · null · empty-string · zero · positive · unparsable
	var labels []time.Time
	vol := map[int64]string{}
	var firstRaw, lastRaw string
	for i, cd := range cands {
		var m map[string]json.RawMessage
		if json.Unmarshal(cd, &m) != nil {
			volKind["candle-not-object"]++
			continue
		}
		for k := range m {
			fieldCount[k]++
		}
		var ts string
		_ = json.Unmarshal(m["timestamp"], &ts)
		if i == 0 {
			firstRaw = ts
		}
		lastRaw = ts
		t, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			volKind["timestamp-unparsable"]++
			continue
		}
		labels = append(labels, t)
		kind := "absent"
		if v, ok := m["volume"]; ok {
			s := strings.TrimSpace(string(v))
			switch {
			case s == "null":
				kind = "null"
			case strings.HasPrefix(s, `"`):
				var str string
				_ = json.Unmarshal(v, &str)
				kind = classifyNum(str, "string")
			default:
				kind = classifyNum(s, "number")
			}
		}
		volKind[kind]++
		vol[t.Unix()] = kind
	}
	fmt.Printf("-- summary: candles=%d first(응답순)=%s last(응답순)=%s\n", len(cands), firstRaw, lastRaw)
	fmt.Printf("   fields(키 → 나온 봉 수)=%v\n   volume_kind=%v\n", fieldCount, volKind)
	sort.Slice(labels, func(i, j int) bool { return labels[i].Before(labels[j]) })
	var hm []string
	offsets := map[string]int{}
	spacing := map[int]int{}
	for i, t := range labels {
		hm = append(hm, t.In(loc).Format("01-02 15:04"))
		offsets[t.Format("-07:00")]++
		if i > 0 {
			spacing[int(t.Sub(labels[i-1])/time.Minute)]++
		}
	}
	fmt.Printf("   labels_sorted_KST=%s\n   tz_offsets=%v spacing_minutes=%v\n", strings.Join(hm, ","), offsets, spacing)
	day := time.Date(2026, 12, 4, 0, 0, 0, 0, loc)
	at := func(h, m int) time.Time { return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }
	var outside []string
	for _, t := range labels {
		if t.Before(at(9, 1)) || t.After(at(15, 30)) {
			outside = append(outside, t.In(loc).Format("01-02 15:04"))
		}
	}
	fmt.Printf("   (c) outside_12-04_09:01..15:30=%d %v\n", len(outside), outside)
	has := func(t time.Time) string {
		if k, ok := vol[t.Unix()]; ok {
			return "present(vol=" + k + ")"
		}
		return "absent"
	}
	fmt.Printf("   (a) label 09:00=%s 09:01=%s 15:30=%s 15:31=%s\n", has(at(9, 0)), has(at(9, 1)), has(at(15, 30)), has(at(15, 31)))
	missing, notTraded := 0, 0
	var miss []string
	covered := len(labels) > 0 && !labels[0].After(at(9, 1)) && !labels[len(labels)-1].Before(at(9, 35))
	if covered {
		for m := 1; m <= 35; m++ {
			k, ok := vol[at(9, m).Unix()]
			if !ok {
				missing++
				miss = append(miss, at(9, m).Format("15:04"))
			} else if k != "positive" {
				notTraded++
			}
		}
		fmt.Printf("   (d) 09:01..09:35 (35분): missing=%d %v present_but_volume_not_positive=%d\n", missing, miss, notTraded)
	} else {
		fmt.Printf("   (d) 09:01..09:35 창이 이 응답 범위 밖 — 이 쪽에서는 셈 안 함\n")
	}
}

func classifyNum(s, typ string) string {
	if s == "" {
		return "empty-" + typ
	}
	v, err := strconv.ParseFloat(s, 64)
	switch {
	case err != nil:
		return "unparsable-" + typ
	case v == 0:
		return "zero-" + typ
	default:
		return "positive"
	}
}

// ---------------------------------------------------------------------------
// 측정 B — KR 일봉 시가 · 종가 출처
// ---------------------------------------------------------------------------

const bCap = 90 // 사용자 상한(측정 B 전체, 여러 실행 합)

type wirePage struct {
	Result struct {
		Candles []struct {
			Timestamp  string `json:"timestamp"`
			OpenPrice  string `json:"openPrice"`
			HighPrice  string `json:"highPrice"`
			LowPrice   string `json:"lowPrice"`
			ClosePrice string `json:"closePrice"`
			Volume     string `json:"volume"`
		} `json:"candles"`
		NextBefore *string `json:"nextBefore"`
	} `json:"result"`
}

func parseBars(body []byte) ([]krBar, string, error) {
	var p wirePage
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, "", err
	}
	pf := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	var out []krBar
	for _, k := range p.Result.Candles {
		t, err := time.Parse(time.RFC3339, k.Timestamp)
		if err != nil {
			return nil, "", fmt.Errorf("timestamp %q: %w", k.Timestamp, err)
		}
		out = append(out, krBar{k.Timestamp, t, pf(k.OpenPrice), pf(k.HighPrice), pf(k.LowPrice), pf(k.ClosePrice), pf(k.Volume)})
	}
	nb := ""
	if p.Result.NextBefore != nil {
		nb = *p.Result.NextBefore
	}
	return out, nb, nil
}

var adjFalse = false

func krPageProbe(ctx context.Context, c *official.Client) {
	budget := bCap - liveSpent("kr-") - 2
	r := cacheReq{Endpoint: "candles", Symbol: "005930", Interval: "1m", Count: 1000, Before: "2026-12-04T15:45:00+09:00", Adjusted: &adjFalse}
	body, err := cachedGet(ctx, c, r, budget)
	fmt.Printf("probe %s error=%v body_bytes=%d\n", cacheName(r), err, len(body))
	bars, nb, perr := parseBars(body)
	if err != nil || perr != nil {
		fmt.Printf("raw_body=%s parse_err=%v\n", body, perr)
	}
	if len(bars) > 0 {
		fmt.Printf("bars=%d first(응답순)=%s last(응답순)=%s nextBefore=%q\n", len(bars), bars[0].raw, bars[len(bars)-1].raw, nb)
	}
	fmt.Printf("attempts_this_run=%d prior_live_attempts=%d\n", attempts, bCap-2-budget)
}

// krDailySource 는 종목 · 거래일마다 일봉 O · C 를 1분봉의 후보 이름표 값과 대조함.
// 1분봉 쪽: M(D) = before D 09:10 n200(D-1 17:51~20:00 + D 08:01~09:10, 밤사이 이어 붙음 전제 — 출력에서 검사),
// P(D) = before D 15:45 n30(15:16~15:45). 창 (iii)(D 의 17:51~20:00)은 다음 거래일의 M 에서 얻고, 가장 최근 날짜는 안 잼.
// 표준 출력은 결정적(캐시 재실행과 비교용), 시각 · 시도 수 · 캐시 적중은 표준 오류로.
func krDailySource(ctx context.Context, c *official.Client, syms []string, nDays int) {
	seoul, _ := time.LoadLocation("Asia/Seoul")
	budget := bCap - liveSpent("kr-") - 2 // 여유 2 = 마지막 호출의 401 재시도 몫
	fmt.Fprintf(os.Stderr, "run_start_utc=%s cap=%d prior_live_attempts=%d cache_only=%v\n", time.Now().UTC().Format(time.RFC3339), bCap, bCap-2-budget, cacheOnly)
	last := time.Date(2026, 12, 4, 0, 0, 0, 0, seoul)
	type symData struct {
		sym   string
		daily map[string]krBar
		dates []time.Time // 최신 → 과거, nDays 개
		prev  map[string]float64
		bars  map[int64]krBar
		conf  int
	}
	var all []*symData
	// 1) 일봉: count 12(adjusted=false) — 2026-12-04 이하 최근 nDays + 전일 종가 1개를 응답에서 고름(달력 가정 없음).
	for _, sym := range syms {
		r := cacheReq{Endpoint: "candles", Symbol: sym, Interval: "1d", Count: 12, Before: "", Adjusted: &adjFalse}
		body, err := cachedGet(ctx, c, r, budget)
		if err != nil {
			fmt.Printf("%s 1d ERROR %v\n", sym, err)
			continue
		}
		bars, _, perr := parseBars(body)
		if perr != nil {
			fmt.Printf("%s 1d PARSE ERROR %v\n", sym, perr)
			continue
		}
		sd := &symData{sym: sym, daily: map[string]krBar{}, prev: map[string]float64{}, bars: map[int64]krBar{}}
		var ds []time.Time
		for _, b := range bars {
			d := b.t.In(seoul)
			d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, seoul)
			fmt.Printf("%s 1d %s O=%.0f H=%.0f L=%.0f C=%.0f V=%.0f\n", sym, b.raw, b.o, b.h, b.l, b.c, b.v)
			sd.daily[d.Format("2006-01-02")] = b
			if !d.After(last) {
				ds = append(ds, d)
			}
		}
		sort.Slice(ds, func(i, j int) bool { return ds[i].After(ds[j]) })
		for i := 0; i < len(ds) && i < nDays; i++ {
			sd.dates = append(sd.dates, ds[i])
			if i+1 < len(ds) {
				sd.prev[ds[i].Format("2006-01-02")] = sd.daily[ds[i+1].Format("2006-01-02")].c
			}
		}
		all = append(all, sd)
	}
	// 2) 계획: 종목마다 날짜당 M · P 두 쪽.
	type page struct {
		sd *symData
		r  cacheReq
	}
	var plan []page
	miss := 0
	for _, sd := range all {
		for _, d := range sd.dates {
			for _, q := range []struct {
				h, m, n int
			}{{9, 10, 200}, {15, 45, 30}} {
				r := cacheReq{Endpoint: "candles", Symbol: sd.sym, Interval: "1m", Count: q.n, Before: d.Add(time.Duration(q.h)*time.Hour + time.Duration(q.m)*time.Minute).Format(time.RFC3339), Adjusted: &adjFalse}
				plan = append(plan, page{sd, r})
				if _, err := os.Stat(filepath.Join(cacheDir, cacheName(r))); err != nil {
					miss++
				}
			}
		}
	}
	fmt.Printf("\nPLAN symbols=%d days_per_symbol=%d minute_pages=%d (종목 · 날짜마다 M: before D 09:10 n200, P: before D 15:45 n30)\n", len(all), nDays, len(plan))
	fmt.Fprintf(os.Stderr, "plan_minute_pages=%d not_cached=%d attempts_so_far=%d budget_this_run=%d\n", len(plan), miss, attempts, budget)
	if !cacheOnly && attempts+miss > budget {
		fmt.Fprintf(os.Stderr, "계획이 상한을 넘음 — 분봉 호출 없이 멈춤\n")
		return
	}
	// 3) 분봉 쪽 받기 — 오류면 그 쪽만 빼고, 401 · 429 · 상한이면 이후 전부 멈춤.
	contig, contigN := 0, 0
	for _, p := range plan {
		body, err := cachedGet(ctx, c, p.r, budget)
		if err != nil {
			fmt.Printf("PAGE %s ERROR %v\n", cacheName(p.r), err)
			if haltWhy != "" {
				fmt.Printf("HALT %s\n", haltWhy)
				break
			}
			continue
		}
		bars, _, perr := parseBars(body)
		if perr != nil {
			fmt.Printf("PAGE %s PARSE ERROR %v\n", cacheName(p.r), perr)
			continue
		}
		for _, b := range bars {
			if old, ok := p.sd.bars[b.t.Unix()]; ok && (old.o != b.o || old.h != b.h || old.l != b.l || old.c != b.c || old.v != b.v) { // time.Time 은 == 비교 불가(Location 포인터)
				p.sd.conf++
			}
			p.sd.bars[b.t.Unix()] = b
		}
		// 밤사이 이어 붙음 검사(M 쪽만): 응답 안에서 D 08:01 봉 바로 다음(과거 쪽)이 전 거래일 20:00 봉인가.
		if p.r.Count == 200 {
			contigN++
			for i := 0; i+1 < len(bars); i++ {
				a, z := bars[i].t.In(seoul), bars[i+1].t.In(seoul)
				if a.Format("15:04") == "08:01" && z.Format("15:04") == "20:00" {
					contig++
					break
				}
			}
		}
	}
	fmt.Printf("night_contiguity: M 쪽 %d 개 중 %d 개에서 'D 08:01 다음 봉 = 전 거래일 20:00'\n", contigN, contig)
	// 4) 대조
	type hyp struct {
		name     string
		t, f, na int
	}
	oh := []*hyp{{name: "O==첫체결봉(08:01~ vol>0).open"}, {name: "O==09:01.open"}, {name: "O==09:01.close"}, {name: "O==전일종가(참고)"}}
	ch := []*hyp{{name: "C==15:31.close"}, {name: "C==15:30.close"}, {name: "C==15:20.close"}, {name: "C==마지막체결봉(~20:00 vol>0).close"}, {name: "C==20:00.close"}}
	tri := func(h *hyp, ok bool, a, b float64) string {
		switch {
		case !ok:
			h.na++
			return "-"
		case a == b:
			h.t++
			return "T"
		default:
			h.f++
			return "F"
		}
	}
	var exc []string
	cases := 0
	fmt.Printf("\n%-6s %-10s %8s %8s | %-14s %8s %8s %8s | %8s %8s %8s %-14s %8s | O:첫 0901o 0901c 전일 | C:1531 1530 1520 마지막 2000\n",
		"sym", "date", "O_day", "C_day", "첫체결(이름표)", "0901.o", "0901.c", "전일C", "1531.c", "1530.c", "1520.c", "마지막(이름표)", "2000.c")
	for _, sd := range all {
		dates := append([]time.Time(nil), sd.dates...)
		sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
		for _, d := range dates {
			ds := d.Format("2006-01-02")
			dv := sd.daily[ds]
			cases++
			at := func(h, m int) (krBar, bool) {
				b, ok := sd.bars[d.Add(time.Duration(h)*time.Hour+time.Duration(m)*time.Minute).Unix()]
				return b, ok
			}
			// 첫 체결: 08:01 부터 위로, 빈 이름표를 만나면(받은 창 끝) 못 잼.
			var firstB, lastB krBar
			firstOK, lastOK := false, false
			for m := 8*60 + 1; m <= 20*60; m++ {
				b, ok := at(0, m)
				if !ok {
					break
				}
				if b.v > 0 {
					firstB, firstOK = b, true
					break
				}
			}
			for m := 20 * 60; m >= 8*60+1; m-- {
				b, ok := at(0, m)
				if !ok {
					break
				}
				if b.v > 0 {
					lastB, lastOK = b, true
					break
				}
			}
			b0901, ok0901 := at(9, 1)
			b1520, ok1520 := at(15, 20)
			b1530, ok1530 := at(15, 30)
			b1531, ok1531 := at(15, 31)
			b2000, ok2000 := at(20, 0)
			pc, okPC := sd.prev[ds]
			ov := []string{tri(oh[0], firstOK, dv.o, firstB.o), tri(oh[1], ok0901, dv.o, b0901.o), tri(oh[2], ok0901, dv.o, b0901.c), tri(oh[3], okPC, dv.o, pc)}
			cv := []string{tri(ch[0], ok1531, dv.c, b1531.c), tri(ch[1], ok1530, dv.c, b1530.c), tri(ch[2], ok1520, dv.c, b1520.c), tri(ch[3], lastOK, dv.c, lastB.c), tri(ch[4], ok2000, dv.c, b2000.c)}
			lab := func(ok bool, b krBar) string {
				if !ok {
					return "-"
				}
				return fmt.Sprintf("%.0f(%s)", b.o, b.t.In(seoul).Format("15:04"))
			}
			labC := func(ok bool, b krBar) string {
				if !ok {
					return "-"
				}
				return fmt.Sprintf("%.0f(%s)", b.c, b.t.In(seoul).Format("15:04"))
			}
			val := func(ok bool, v float64) string {
				if !ok {
					return "-"
				}
				return fmt.Sprintf("%.0f", v)
			}
			fmt.Printf("%-6s %-10s %8.0f %8.0f | %-14s %8s %8s %8s | %8s %8s %8s %-14s %8s | %s | %s\n", sd.sym, ds, dv.o, dv.c,
				lab(firstOK, firstB), val(ok0901, b0901.o), val(ok0901, b0901.c), val(okPC, pc),
				val(ok1531, b1531.c), val(ok1530, b1530.c), val(ok1520, b1520.c), labC(lastOK, lastB), val(ok2000, b2000.c),
				strings.Join(ov, " "), strings.Join(cv, " "))
			// 예외: 해당 쪽 가설이 하나도 T 가 아니면 그 값이 그날 받은 봉의 시가 · 종가 중 어느 이름표에 처음 나오는지 찾음.
			for _, x := range []struct {
				kind string
				v    float64
				res  []string
			}{{"O", dv.o, ov}, {"C", dv.c, cv}} {
				if strings.Contains(strings.Join(x.res, ""), "T") {
					continue
				}
				exc = append(exc, fmt.Sprintf("%s %s %s_day=%.0f 결과=%s 받은 봉 중 첫 등장=%s 받은 창=%s", sd.sym, ds, x.kind, x.v, strings.Join(x.res, ""), firstSeen(sd.bars, d, x.v, seoul), windows(sd.bars, d, seoul)))
			}
		}
	}
	fmt.Printf("\n가설별 집계 (T/F/못잼, 전체 %d 건)\n", cases)
	for _, h := range append(oh, ch...) {
		fmt.Printf("  %-36s T=%d F=%d 못잼=%d  → %d/%d\n", h.name, h.t, h.f, h.na, h.t, cases)
	}
	fmt.Printf("\n예외(해당 쪽 가설 T 0개) %d 건\n", len(exc))
	for _, e := range exc {
		fmt.Printf("  %s\n", e)
	}
	for _, sd := range all {
		fmt.Printf("bars_merged %s=%d label_conflicts=%d\n", sd.sym, len(sd.bars), sd.conf)
	}
	fmt.Fprintf(os.Stderr, "run_end_utc=%s attempts_this_run=%d halt=%q\n", time.Now().UTC().Format(time.RFC3339), attempts, haltWhy)
}

// firstSeen 은 그날(KST) 받은 봉을 시각 순으로 훑어 v 가 시가 또는 종가로 처음 나오는 이름표를 돌려줌.
func firstSeen(bars map[int64]krBar, d time.Time, v float64, loc *time.Location) string {
	var bs []krBar
	for _, b := range bars {
		if b.t.After(d) && b.t.Before(d.AddDate(0, 0, 1)) {
			bs = append(bs, b)
		}
	}
	sort.Slice(bs, func(i, j int) bool { return bs[i].t.Before(bs[j].t) })
	var hits []string
	for _, b := range bs {
		if b.o == v {
			hits = append(hits, b.t.In(loc).Format("15:04")+".open")
		}
		if b.c == v {
			hits = append(hits, b.t.In(loc).Format("15:04")+".close")
		}
	}
	if len(hits) == 0 {
		return "받은 창 안에 없음"
	}
	return fmt.Sprintf("%s (총 %d 곳)", hits[0], len(hits))
}

// windows 는 그날 받은 봉의 연속 구간(이름표)을 적음 — "없음"이 어느 범위에 대한 말인지 남기려는 것.
func windows(bars map[int64]krBar, d time.Time, loc *time.Location) string {
	var ts []time.Time
	for _, b := range bars {
		if b.t.After(d) && b.t.Before(d.AddDate(0, 0, 1)) {
			ts = append(ts, b.t)
		}
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	var out []string
	for i := 0; i < len(ts); {
		j := i
		for j+1 < len(ts) && ts[j+1].Sub(ts[j]) == time.Minute {
			j++
		}
		out = append(out, ts[i].In(loc).Format("15:04")+"~"+ts[j].In(loc).Format("15:04"))
		i = j + 1
	}
	return strings.Join(out, ",")
}

// ---------------------------------------------------------------------------
// 후속 측정 — 지수 일봉 종가 · 시가 출처 + 12-04 종목 종가 4건 + 조건부 051910
// ---------------------------------------------------------------------------

// followCap 은 이 실행 하나의 하드 캡(사람 승인 9 시도, 이전 실행 수와 별개로 셈). 1단계 5 + 2단계 최대 4.
// 한 호출 안의 401 재시도는 막을 수 없어 캡은 "새 호출 시작" 기준이고, 401 · 429 가 보이면 즉시 정지함.
const followCap = 9

func krFollowup(ctx context.Context, c *official.Client) {
	seoul, _ := time.LoadLocation("Asia/Seoul")
	fmt.Fprintf(os.Stderr, "run_start_utc=%s cap_this_run=%d cache_only=%v\n", time.Now().UTC().Format(time.RFC3339), followCap, cacheOnly)
	day := func(m, d int) time.Time { return time.Date(2026, time.Month(m), d, 0, 0, 0, 0, seoul) }
	hm := func(d time.Time, h, m int) time.Time {
		return d.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
	}
	mismatch := false
	eq := func(a, b float64) string {
		if a == b {
			return "T"
		}
		return "F"
	}
	// 캐시된 응답 본문(실호출 0)에서 봉을 읽음 — 측정 A 의 지수 1분봉 재사용.
	cachedBars := func(r cacheReq) map[int64]krBar {
		e, err := readEntry(filepath.Join(cacheDir, cacheName(r)))
		if err != nil {
			fail(fmt.Errorf("기존 캐시 필요 %s: %w", cacheName(r), err))
		}
		bars, _, err := parseBars(e.Body)
		if err != nil {
			fail(err)
		}
		m := map[int64]krBar{}
		for _, b := range bars {
			m[b.t.Unix()] = b
		}
		return m
	}
	byDay := func(bars []krBar) map[string]krBar {
		m := map[string]krBar{}
		for _, b := range bars {
			m[b.t.In(seoul).Format("2006-01-02")] = b
		}
		return m
	}

	// 1단계 (1) KOSPI 지수 일봉 1 시도.
	fmt.Printf("== 1단계 (1) KOSPI 지수 일봉 vs 지수 1분봉(측정 A 캐시)\n")
	ir := cacheReq{Endpoint: "indicator", Symbol: "KOSPI", Interval: "1d", Count: 12}
	body, err := cachedGet(ctx, c, ir, followCap)
	fmt.Printf("GET /api/v1/market-indicators/KOSPI/candles interval=1d count=12 before=(없음) error=%v body_bytes=%d\n", err, len(body))
	var top map[string]json.RawMessage
	var res map[string]json.RawMessage
	var cands []json.RawMessage
	if json.Unmarshal(body, &top) == nil && json.Unmarshal(top["result"], &res) == nil {
		for _, k := range sortedKeys(res) {
			if k != "candles" {
				fmt.Printf("result.%s=%s\n", k, res[k])
			}
		}
		_ = json.Unmarshal(res["candles"], &cands)
	} else {
		fmt.Printf("raw_body=%s\n", body)
	}
	fmt.Printf("result.candles (원문, 응답 순서):\n")
	for _, cd := range cands {
		fmt.Printf("  %s\n", cd)
	}
	idxDaily := map[string]krBar{}
	if err == nil {
		bars, _, perr := parseBars(body)
		if perr != nil {
			fmt.Printf("PARSE ERROR %v\n", perr)
		}
		idxDaily = byDay(bars)
	}
	m1 := cachedBars(cacheReq{Endpoint: "indicator", Symbol: "KOSPI", Interval: "1m", Count: 60, Before: "2026-12-04T09:41:00+09:00"})
	m2 := cachedBars(cacheReq{Endpoint: "indicator", Symbol: "KOSPI", Interval: "1m", Count: 30, Before: "2026-12-04T15:41:00+09:00"})
	for k, v := range m2 {
		m1[k] = v
	}
	for _, q := range []struct {
		d     time.Time
		field string
		h, m  int
	}{{day(12, 4), "close", 15, 30}, {day(12, 4), "open", 9, 1}, {day(12, 3), "close", 15, 30}} {
		dv, okD := idxDaily[q.d.Format("2006-01-02")]
		b, okB := m1[hm(q.d, q.h, q.m).Unix()]
		dval, bval := dv.c, b.c
		if q.field == "open" {
			dval, bval = dv.o, b.o
		}
		v := "-"
		if okD && okB {
			v = eq(dval, bval)
			if q.field == "close" && v == "F" {
				mismatch = true
			}
		}
		fmt.Printf("KOSPI %s 일봉.%s=%s  %02d:%02d 1분봉.%s=%s  같음=%s\n", q.d.Format("2006-01-02"), q.field, fmtF(okD, dval), q.h, q.m, q.field, fmtF(okB, bval), v)
	}

	// 1단계 (2) 12-04 종목 4건: before 20:01 n200 → 16:41~20:00.
	fmt.Printf("\n== 1단계 (2) 12-04 종목 종가 vs 20:00 봉 · 마지막 체결 봉 (일봉은 측정 B 캐시 kr-<sym>-1d-before-latest-n12)\n")
	d4 := day(12, 4)
	for _, sym := range []string{"005930", "000660", "035420", "005380"} {
		daily := byDayList(cachedBars(cacheReq{Endpoint: "candles", Symbol: sym, Interval: "1d", Count: 12, Adjusted: &adjFalse}), seoul)
		r := cacheReq{Endpoint: "candles", Symbol: sym, Interval: "1m", Count: 200, Before: "2026-12-04T20:01:00+09:00", Adjusted: &adjFalse}
		body, err := cachedGet(ctx, c, r, followCap)
		if err != nil {
			fmt.Printf("%s ERROR %v\n", sym, err)
			if haltWhy != "" {
				fmt.Printf("HALT %s\n", haltWhy)
				break
			}
			continue
		}
		bars, _, perr := parseBars(body)
		if perr != nil {
			fmt.Printf("%s PARSE ERROR %v\n", sym, perr)
			continue
		}
		m := map[int64]krBar{}
		for _, b := range bars {
			m[b.t.Unix()] = b
		}
		if mm := closeCheck(sym, d4, daily, m, seoul, bars); mm {
			mismatch = true
		}
	}

	// 2단계(조건부): 지수 종가 ≠ 15:30 이거나 종목 종가 ≠ 20:00 일 때만.
	fmt.Printf("\n== 2단계(051910) 조건: 1단계 종가 어긋남=%v\n", mismatch)
	if !mismatch || haltWhy != "" {
		fmt.Printf("2단계 안 돌림 — %s\n", map[bool]string{true: "1단계에서 정지(" + haltWhy + ")", false: "불필요(1단계 종가 가설 전부 일치)"}[haltWhy != ""])
	} else {
		dr := cacheReq{Endpoint: "candles", Symbol: "051910", Interval: "1d", Count: 12, Adjusted: &adjFalse}
		body, err := cachedGet(ctx, c, dr, followCap)
		var daily map[string]krBar
		if err == nil {
			bars, _, _ := parseBars(body)
			daily = byDay(bars)
			for _, b := range bars {
				fmt.Printf("051910 1d %s O=%.0f H=%.0f L=%.0f C=%.0f V=%.0f\n", b.raw, b.o, b.h, b.l, b.c, b.v)
			}
		} else {
			fmt.Printf("051910 1d ERROR %v\n", err)
		}
		// D+1 = 12-04 · 12-03 · 12-02: 한 쪽이 D 의 17:51~20:00 과 D+1 의 08:01~09:10 을 함께 줌.
		for _, pair := range [][2]time.Time{{day(12, 3), day(12, 4)}, {day(12, 2), day(12, 3)}, {day(12, 1), day(12, 2)}} {
			if err != nil || haltWhy != "" {
				break
			}
			r := cacheReq{Endpoint: "candles", Symbol: "051910", Interval: "1m", Count: 200, Before: hm(pair[1], 9, 10).Format(time.RFC3339), Adjusted: &adjFalse}
			body, perr := cachedGet(ctx, c, r, followCap)
			if perr != nil {
				fmt.Printf("051910 page ERROR %v\n", perr)
				continue
			}
			bars, _, _ := parseBars(body)
			m := map[int64]krBar{}
			for _, b := range bars {
				m[b.t.Unix()] = b
			}
			closeCheck("051910", pair[0], daily, m, seoul, bars)
			openCheck("051910", pair[1], daily, m, seoul)
		}
	}
	fmt.Fprintf(os.Stderr, "run_end_utc=%s attempts_this_run=%d halt=%q\n", time.Now().UTC().Format(time.RFC3339), attempts, haltWhy)
}

func fmtF(ok bool, v float64) string {
	if !ok {
		return "-"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func byDayList(m map[int64]krBar, loc *time.Location) map[string]krBar {
	out := map[string]krBar{}
	for _, b := range m {
		out[b.t.In(loc).Format("2006-01-02")] = b
	}
	return out
}

// closeCheck 는 D 의 일봉 종가를 20:00 봉 종가 · 마지막 체결 봉(20:00 부터 아래로 거래량>0 첫 봉) 종가와 비교하고 어긋나면 true.
func closeCheck(sym string, d time.Time, daily map[string]krBar, m map[int64]krBar, loc *time.Location, page []krBar) bool {
	dv, okD := daily[d.Format("2006-01-02")]
	b2000, ok2000 := m[d.Add(20*time.Hour).Unix()]
	var last krBar
	okLast := false
	for t := d.Add(20 * time.Hour); t.After(d.Add(8 * time.Hour)); t = t.Add(-time.Minute) {
		b, ok := m[t.Unix()]
		if !ok {
			break
		}
		if b.v > 0 {
			last, okLast = b, true
			break
		}
	}
	rng := "-"
	if len(page) > 0 {
		rng = page[len(page)-1].t.In(loc).Format("01-02 15:04") + "~" + page[0].t.In(loc).Format("01-02 15:04")
	}
	t2000, tLast := "-", "-"
	mm := false
	if okD && ok2000 {
		t2000 = map[bool]string{true: "T", false: "F"}[dv.c == b2000.c]
		mm = mm || dv.c != b2000.c
	}
	if okD && okLast {
		tLast = map[bool]string{true: "T", false: "F"}[dv.c == last.c]
		mm = mm || dv.c != last.c
	}
	lastLab := "-"
	if okLast {
		lastLab = fmt.Sprintf("%.0f(%s vol=%.0f)", last.c, last.t.In(loc).Format("15:04"), last.v)
	}
	fmt.Printf("%s %s C_day=%s | 20:00 봉 raw=%s C=%s V=%s | 마지막체결=%s | C==20:00 %s  C==마지막체결 %s | 받은 쪽=%s(%d봉)\n",
		sym, d.Format("2006-01-02"), fmtF(okD, dv.c), b2000.raw, fmtF(ok2000, b2000.c), fmtF(ok2000, b2000.v), lastLab, t2000, tLast, rng, len(page))
	return mm
}

// openCheck 는 D 의 일봉 시가를 08:01 봉 시가 · 첫 체결 봉(08:01 부터 위로 거래량>0 첫 봉) 시가와 비교함.
func openCheck(sym string, d time.Time, daily map[string]krBar, m map[int64]krBar, loc *time.Location) {
	dv, okD := daily[d.Format("2006-01-02")]
	b0801, ok0801 := m[d.Add(8*time.Hour+time.Minute).Unix()]
	var first krBar
	okFirst := false
	for t := d.Add(8*time.Hour + time.Minute); !t.After(d.Add(20 * time.Hour)); t = t.Add(time.Minute) {
		b, ok := m[t.Unix()]
		if !ok {
			break
		}
		if b.v > 0 {
			first, okFirst = b, true
			break
		}
	}
	firstLab, tFirst, t0801 := "-", "-", "-"
	if okFirst {
		firstLab = fmt.Sprintf("%.0f(%s vol=%.0f)", first.o, first.t.In(loc).Format("15:04"), first.v)
		if okD {
			tFirst = map[bool]string{true: "T", false: "F"}[dv.o == first.o]
		}
	}
	if okD && ok0801 {
		t0801 = map[bool]string{true: "T", false: "F"}[dv.o == b0801.o]
	}
	fmt.Printf("%s %s O_day=%s | 08:01 봉 O=%s V=%s | 첫체결=%s | O==08:01 %s  O==첫체결 %s\n",
		sym, d.Format("2006-01-02"), fmtF(okD, dv.o), fmtF(ok0801, b0801.o), fmtF(ok0801, b0801.v), firstLab, t0801, tFirst)
}
