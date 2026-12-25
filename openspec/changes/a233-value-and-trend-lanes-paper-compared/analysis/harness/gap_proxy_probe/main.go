//go:build ignore

// a233 갭 프록시 후보 실측 하네스(읽기 전용 GET 만 사용함 — 사람 승인 2026-12-25, design D10 177).
// 미국 종목 하나의 개장 뒤 30분(이름표 09:31 ~ 10:00 ET) 1분봉으로 첫 · 마지막 체결 오프셋 α · β 를 잼.
// 판정식은 도구의 USProxyGap(tools/a233-lane-paper-compare/minute.go)을 옮긴 것임: 창 안 체결 봉(거래량 > 0)만 보고,
// α = 첫 체결 이름표 − 09:30, β = 10:00 − 마지막 체결 이름표, 어느 쪽이든 5분을 넘으면 판정 불가.
// 출력은 이름표 · 건수뿐이고 가격은 찍지 않음.
//
// 실호출: go run <이 파일> --config-dir <키 폴더> --symbol QQQ --days 2026-12-18,2026-12-21
//
//	공식 /api/v1/candles(1m)만 부름. 날짜마다 1회(before = 그날 10:00 ET, count 90). 시도 수가 --max-attempts 에 닿으면 멈춤.
//
// 대조(호출 0): go run <이 파일> --from-inputs <체결 단계 inputs.json>[,<…>]
//
//	도구가 이미 받아 둔 지수 분봉(fills.Index)에 같은 판정식을 적용함 — 도구가 기록한 α · β 와 같아야 이 하네스를 믿을 수 있음.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	paths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

const (
	openMin   = 9*60 + 30 // 09:30 ET
	entryMin  = 10 * 60   // 10:00 ET
	maxOffset = 5         // 도구의 gapProxyMaxOffsetMin
	pageCount = 90        // 10:00 에서 거꾸로 90봉 — 매분 체결되는 종목이면 08:31 까지 닿음
)

var plainDecimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`) // 도구 session.go 와 같은 표기 검사

type bar struct{ Timestamp, Open, High, Low, Close, Volume string }

func fail(err error) {
	fmt.Fprintln(os.Stderr, "ERROR:", err)
	os.Exit(1)
}

func hhmm(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// judge 는 그날 창(09:30, 10:00] 안 봉으로 α · β 와 판정을 한 줄로 만듦. reached 는 받은 봉이 개장 분까지 닿았는지임.
func judge(sym, day string, bars []bar, ny *time.Location, reached bool) string {
	var traded []int
	seen := map[int]bool{}
	zero, bad := 0, 0
	for _, b := range bars {
		t, err := time.Parse(time.RFC3339Nano, b.Timestamp)
		if err != nil || t.Second() != 0 || t.Nanosecond() != 0 {
			fail(fmt.Errorf("%s %s: 봉 시각 모양 %q", sym, day, b.Timestamp))
		}
		l := t.In(ny)
		m := l.Hour()*60 + l.Minute()
		if l.Format("2006-01-02") != day || m <= openMin || m > entryMin {
			continue // 다른 날 · 장 전 · 진입 시각 뒤 봉은 보지 않음
		}
		if seen[m] {
			fail(fmt.Errorf("%s %s: 이름표 %s 중복", sym, day, hhmm(m)))
		}
		seen[m] = true
		ok := plainDecimal.MatchString(b.Volume)
		for _, p := range []string{b.Open, b.High, b.Low, b.Close} {
			if f, err := strconv.ParseFloat(p, 64); !plainDecimal.MatchString(p) || err != nil || f <= 0 {
				ok = false
			}
		}
		if !ok {
			bad++
			continue
		}
		if v, _ := strconv.ParseFloat(b.Volume, 64); v > 0 {
			traded = append(traded, m)
		} else {
			zero++
		}
	}
	sort.Ints(traded)
	head := fmt.Sprintf("%s %s 창 안 봉 %d(체결 %d · 0거래 %d · 값 결함 %d)", sym, day, len(seen), len(traded), zero, bad)
	if !reached {
		return head + " — 받은 봉이 개장 분까지 닿지 않음(판정하지 않음)"
	}
	if bad > 0 {
		return head + " — 판정 불가 minute_invalid"
	}
	if len(traded) == 0 {
		return head + " — 판정 불가 gap_proxy_first_trade_late(체결 봉 없음)"
	}
	alpha, beta := traded[0]-openMin, entryMin-traded[len(traded)-1]
	// 빈 분: 창 30분 가운데 체결 봉이 없는 이름표. 가장 긴 연속 빈 구간도 같이 셈.
	var missing []string
	run, longest := 0, 0
	has := map[int]bool{}
	for _, m := range traded {
		has[m] = true
	}
	for m := openMin + 1; m <= entryMin; m++ {
		if has[m] {
			run = 0
			continue
		}
		missing = append(missing, hhmm(m))
		if run++; run > longest {
			longest = run
		}
	}
	verdict := "판정 가능"
	switch {
	case alpha > maxOffset:
		verdict = "판정 불가 gap_proxy_first_trade_late"
	case beta > maxOffset:
		verdict = "판정 불가 gap_proxy_last_trade_early"
	}
	return fmt.Sprintf("%s · 첫 체결 %s · 마지막 체결 %s · α %d · β %d · 빈 분 %d(가장 긴 연속 %d) — %s%s", head,
		hhmm(traded[0]), hhmm(traded[len(traded)-1]), alpha, beta, len(missing), longest, verdict,
		map[bool]string{true: " · 빈 이름표 " + strings.Join(missing, " "), false: ""}[len(missing) > 0 && len(missing) <= 30])
}

func main() {
	configDir := flag.String("config-dir", "", "Open API 자격 · 토큰 캐시 디렉터리(실호출에 필수 — 기본 경로로 떨어지면 토큰 전쟁 위험)")
	symbol := flag.String("symbol", "", "실호출 종목(예 QQQ)")
	days := flag.String("days", "", "실호출 미국 거래일(쉼표, YYYY-MM-DD)")
	maxAttempts := flag.Int("max-attempts", 8, "실호출 HTTP 시도 상한")
	fromInputs := flag.String("from-inputs", "", "대조: 체결 단계 inputs.json 경로(쉼표) — 호출 0")
	flag.Parse()
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		fail(err)
	}

	if *fromInputs != "" {
		for _, p := range strings.Split(*fromInputs, ",") {
			raw, err := os.ReadFile(p)
			if err != nil {
				fail(err)
			}
			var d struct {
				Fills struct {
					Cal struct {
						Day string `json:"day"`
					}
					Index []struct{ Timestamp, Open, High, Low, Close, Volume string }
				} `json:"fills"`
			}
			if err := json.Unmarshal(raw, &d); err != nil || d.Fills.Cal.Day == "" {
				fail(fmt.Errorf("inputs.json 모양: %v", err))
			}
			bars := make([]bar, len(d.Fills.Index))
			for i, b := range d.Fills.Index {
				bars[i] = bar(b)
			}
			fmt.Println(judge("저장된 지수 분봉", d.Fills.Cal.Day, bars, ny, true)) // 도구가 「도달」 을 확인하고 저장한 봉임
		}
		return
	}

	if *configDir == "" || *symbol == "" || *days == "" {
		fail(errors.New("--config-dir · --symbol · --days 필수(또는 --from-inputs)"))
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
	attempts, codes := 0, map[int]int{}
	ctx := official.WithAttemptObserver(context.Background(), func(t official.AttemptTrace) { attempts++; codes[t.StatusCode]++ })
	kst := time.FixedZone("KST", 9*3600)
	fmt.Printf("시작 %s · 종목 %s · 날짜 %s · 시도 상한 %d\n", time.Now().In(kst).Format("2006-01-02 15:04:05 KST"), *symbol, *days, *maxAttempts)
	for _, day := range strings.Split(*days, ",") {
		d, err := time.ParseInLocation("2006-01-02", day, ny)
		if err != nil {
			fail(err)
		}
		if attempts >= *maxAttempts || codes[429] > 0 {
			fail(fmt.Errorf("시도 상한 %d 도달 또는 429 — 중단(시도 %d)", *maxAttempts, attempts))
		}
		time.Sleep(400 * time.Millisecond) // 공유 한도 배려
		entry := d.Add(entryMin * time.Minute)
		p, err := client.StrictMinuteCandles(ctx, "US", *symbol, pageCount, entry.In(kst).Format(time.RFC3339))
		if err != nil {
			fmt.Printf("시도 %d · 응답 코드별 %v\n", attempts, codes)
			fail(fmt.Errorf("%s %s: %w", *symbol, day, err))
		}
		bars := make([]bar, len(p.Candles))
		oldest := time.Time{}
		for i, c := range p.Candles {
			bars[i] = bar{c.Timestamp, c.Open, c.High, c.Low, c.Close, c.Volume}
			if t, err := time.Parse(time.RFC3339Nano, c.Timestamp); err == nil && (oldest.IsZero() || t.Before(oldest)) {
				oldest = t
			}
		}
		// 개장 분 도달: 받은 봉의 가장 이른 것이 09:31 이름표 이하이거나, 더 받을 봉이 없음(마지막 쪽 · 쪽이 덜 참).
		reached := p.Terminal || len(bars) < pageCount || (!oldest.IsZero() && !oldest.After(d.Add((openMin+1)*time.Minute)))
		fmt.Println(judge(*symbol, day, bars, ny, reached) + fmt.Sprintf(" [받은 봉 %d]", len(bars)))
	}
	fmt.Printf("끝 %s · HTTP 시도 %d · 응답 코드별 %v\n", time.Now().In(kst).Format("2006-01-02 15:04:05 KST"), attempts, codes)
}
