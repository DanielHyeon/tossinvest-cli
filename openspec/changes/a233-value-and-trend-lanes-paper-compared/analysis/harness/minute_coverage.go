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
	"os"
	"strconv"
	"strings"
	"time"

	paths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

const maxAttempts = 28 // 사용자 상한 30 아래로 둔 하드 스톱

var attempts int

type session struct {
	market, symbol string
	open, close    time.Time // 정규장 경계(현지 시각)
}

func main() {
	configDir := flag.String("config-dir", "", "Open API 자격 · 토큰 캐시 디렉터리(필수 — 기본 경로로 떨어지면 토큰 전쟁 위험)")
	krEdges := flag.Bool("kr-edges", false, "005930 2026-12-04 장 시작 · 마감 주변 봉 원문만 출력(2회 호출)")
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
