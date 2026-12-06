//go:build ignore

// a233 분봉 공백 측정 하네스(읽기 전용 GET 만 사용함).
// 실행: go run openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/minute_coverage.go --config-dir <dir>
// 공식 /api/v1/candles 만 부르고 주문 · 변경 경로는 쓰지 않음. 실호출(HTTP 시도) 수는 관측자로 세어 상한을 넘기 전에 멈춤.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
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
