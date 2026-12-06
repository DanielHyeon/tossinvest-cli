package main

// fixture_test.go 는 시험용 봉 묶음을 코드로 만듦. 외부 호출 없음.
// 모양은 공식 응답과 같음: 시각은 KR·US 모두 +09:00(KST) 표기, 이름표 = 봉이 닫히는 시각,
// 응답 순서는 최신 봉이 먼저(측정 minute-coverage-2026-12-07).

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"testing"
	"time"
)

var kstZone = time.FixedZone("KST", 9*3600)

func marketLoc(t *testing.T, m Market) *time.Location {
	t.Helper()
	if m == MarketKR {
		return kstZone
	}
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("load America/New_York: %v", err)
	}
	return loc
}

// stamp 는 시장 현지 날짜 day + 현지 HH:MM(+dayOffset 일)을 공식 응답 형식의 KST 문자열로 바꿈.
func stamp(t *testing.T, m Market, day, hhmm string, dayOffset int) string {
	t.Helper()
	loc := marketLoc(t, m)
	d, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, loc)
	if err != nil {
		t.Fatalf("stamp %s %s: %v", day, hhmm, err)
	}
	d = d.AddDate(0, 0, dayOffset)
	return d.In(kstZone).Format("2006-01-02T15:04:05.000-07:00")
}

func flatBar(ts, price, vol string) Bar {
	return Bar{Timestamp: ts, Open: price, High: price, Low: price, Close: price, Volume: vol}
}

// regularLabels 는 정규장 이름표 전부(KR 09:01~15:31 391개 — 15:31 은 종가 동시호가 체결 봉, US 09:31~16:00 390개)를
// 현지 HH:MM 으로 만듦.
func regularLabels(m Market) []string {
	start, n := 9*60+1, 391
	if m == MarketUS {
		start, n = 9*60+31, 390
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		mm := start + i
		out = append(out, fmt.Sprintf("%02d:%02d", mm/60, mm%60))
	}
	return out
}

// dayBars 는 labels 의 봉을 price·vol 로 채운 뒤 overrides(현지 HH:MM → 봉)로 덮어씀.
// overrides 의 Timestamp 는 비워 두면 채워 줌.
func dayBars(t *testing.T, m Market, day string, labels []string, price, vol string, overrides map[string]Bar) []Bar {
	t.Helper()
	seen := map[string]bool{}
	out := make([]Bar, 0, len(labels))
	for _, l := range labels {
		seen[l] = true
		b, ok := overrides[l]
		if !ok {
			b = flatBar("", price, vol)
		}
		b.Timestamp = stamp(t, m, day, l, 0)
		out = append(out, b)
	}
	for l := range overrides {
		if !seen[l] {
			t.Fatalf("override %s is not in labels", l)
		}
	}
	return out
}

// poison 은 정규장 밖 봉 하나임. factor 는 정규장 가격 배수(10 또는 0.1).
type poison struct {
	hhmm      string
	dayOffset int
	factor    string
}

// 국내 NXT 프리(08:00~08:50)·애프터(15:40~20:00), 경계 밖 이름표 09:00·15:32, 전날 저녁,
// 그리고 전날·다음날의 정규장 시각 봉(날짜 확인이 빠지면 오늘 정규장으로 섞임).
var krPoison = []poison{
	{"10:00", -1, "0.1"}, {"19:59", -1, "0.1"}, {"10:00", 1, "10"}, {"08:00", 0, "10"}, {"08:30", 0, "0.1"}, {"08:50", 0, "10"},
	{"09:00", 0, "0.1"}, {"15:32", 0, "0.1"}, {"15:45", 0, "10"}, {"16:00", 0, "0.1"},
	{"19:59", 0, "10"}, {"20:00", 0, "0.1"},
}

// 미국 프리(04:00~09:30)·애프터(16:00~20:00), 경계 밖 이름표 09:30·16:01, 전날 애프터,
// 그리고 전날·다음날의 정규장 시각 봉.
var usPoison = []poison{
	{"09:31", -1, "0.1"}, {"19:59", -1, "0.1"}, {"09:59", 1, "10"}, {"04:01", 0, "10"}, {"08:00", 0, "0.1"}, {"09:29", 0, "10"},
	{"09:30", 0, "0.1"}, {"16:01", 0, "0.1"}, {"16:30", 0, "10"}, {"19:59", 0, "0.1"},
	{"20:00", 0, "10"},
}

// poisonBars 는 극단 가격(base × factor)과 큰 거래량을 가진 정규장 밖 봉을 만듦.
func poisonBars(t *testing.T, m Market, day, base string, list []poison) []Bar {
	t.Helper()
	out := make([]Bar, 0, len(list))
	for _, p := range list {
		b, ok := new(big.Rat).SetString(base)
		f, ok2 := new(big.Rat).SetString(p.factor)
		if !ok || !ok2 {
			t.Fatalf("bad decimal %q × %q", base, p.factor)
		}
		price := new(big.Rat).Mul(b, f).FloatString(4)
		out = append(out, flatBar(stamp(t, m, day, p.hhmm, p.dayOffset), price, "99999999"))
	}
	return out
}

// newestFirst 는 공식 응답처럼 최신 봉이 앞에 오게 정렬한 사본을 돌려줌(같은 +09:00 표기라 문자열 정렬 = 시각 정렬).
func newestFirst(parts ...[]Bar) []Bar {
	var out []Bar
	for _, p := range parts {
		out = append(out, p...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Timestamp > out[j].Timestamp })
	return out
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func intp(v int) *int { return &v }
