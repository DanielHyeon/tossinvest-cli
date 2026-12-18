package main

// r1j_regime_test.go 는 r1j 국면 규칙의 시험임(design D10 137 · D10 138 — 사람 회신 2026-12-17 16:05 · 16:38):
// 구멍 = 영업일(거래일 목록 ∪ 창 확인이 찾은 구멍)인데 지수 봉이 없는 날, 누가 찾았든 같은 규칙 · k(200봉 창 안 구멍 수) 등급 0 ~ 2 / 3 ~ 9 / 10 이상 ·
// m(최근 20봉 구간 안 구멍 수) ≥ 3 · 마지막 봉 바로 앞 영업일 구멍만 index_bar_missing · 창 확인 미완료(X > W0) · 판정 순서.
// 사유 · 칸은 상수 이름이 아니라 글자 그대로 단언함. 지수 · 날짜는 전부 지어낸 값(tradingDays 평일 목록 · 오르는 지수).

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// r1jRegime 은 days 의 오르는 지수에서 drop 날짜의 봉을 뺀 뒤 asOf 의 국면을 돌려줌(td = 거래일 목록, x · gaps = 창 확인 칸).
func r1jRegime(t *testing.T, days []string, asOf string, td []string, x string, gaps []string, drop ...string) RegimeResult {
	t.Helper()
	ix := newR1iIndex(t, MarketKR, days)
	for _, d := range drop {
		ix.drop(d)
	}
	r, err := RegimeAt(MarketKR, ix.bars, asOf, td, x, gaps)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// without 는 days 에서 skip 을 뺀 목록임(창 확인만 그 날을 아는 세계 — 거래일 목록에 없음).
func without(days []string, skip ...string) []string {
	return slices.DeleteFunc(slices.Clone(days), func(d string) bool { return slices.Contains(skip, d) })
}

// TestR1jRegimeGapGrades 는 k · m 의 등급 경계(숫자 그대로 — 사람이 정한 2 · 9 · 3)와 마지막 봉 바로 앞 구멍 · 기록 칸을 고정함.
// 세계: 평일 262 일, asOf = days[259] → 판정에 쓰는 200봉 = days[60] ~ days[259](봉이 다 있을 때), 최근 20봉 구간 = days[240] 초과.
func TestR1jRegimeGapGrades(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 262)
	asOf := days[259]
	td := days[:260]
	span := func(from, n int) []string { return slices.Clone(days[from : from+n]) }
	for _, c := range []struct {
		name          string
		drop          []string
		code          string
		k, m          int
		missing, last string
	}{
		{"no gap", nil, "", 0, 0, "", ""},
		{"one gap in the middle (k=1)", []string{days[200]}, "", 1, 0, days[200], ""},
		{"gaps near both window ends (k=2, m=1)", []string{days[61], days[257]}, "", 2, 1, days[61] + " " + days[257], ""},
		{"gap right before the last bar", []string{days[258]}, "index_bar_missing", 1, 1, days[258], days[258]},
		{"k=2 normal", span(100, 2), "", 2, 0, strings.Join(span(100, 2), " "), ""},
		{"k=3 downgrade (judged)", span(100, 3), "", 3, 0, strings.Join(span(100, 3), " "), ""},
		{"k=9 downgrade (judged)", span(100, 9), "", 9, 0, strings.Join(span(100, 9), " "), ""},
		{"k=10 over limit", span(100, 10), "index_gaps_over_limit", 10, 0, strings.Join(span(100, 10), " "), ""},
		{"m=2 does not judge", []string{days[245], days[250]}, "", 2, 2, days[245] + " " + days[250], ""},
		{"m=3 over limit (k=3)", []string{days[245], days[250], days[255]}, "index_recent_gaps_over_limit", 3, 3, days[245] + " " + days[250] + " " + days[255], ""},
		{"k>=10 and m>=3 → gaps over limit", append(span(100, 7), days[245], days[250], days[255]), "index_gaps_over_limit", 10, 3, strings.Join(append(span(100, 7), days[245], days[250], days[255]), " "), ""},
		{"last-bar hole with k>=10 → index_bar_missing", append(span(100, 9), days[258]), "index_bar_missing", 10, 1, strings.Join(append(span(100, 9), days[258]), " "), days[258]},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := r1jRegime(t, days, asOf, td, "", nil, c.drop...)
			if r.Code != c.code || r.Reason != c.code || r.IndexGapCount != c.k || r.IndexRecentGapCount != c.m || r.IndexBarMissing != c.missing || r.IndexBarMissingLast != c.last {
				t.Errorf("RegimeAt = code %q reason %q k %d m %d missing %q last %q, want %q · k %d · m %d · %q · %q",
					r.Code, r.Reason, r.IndexGapCount, r.IndexRecentGapCount, r.IndexBarMissing, r.IndexBarMissingLast, c.code, c.k, c.m, c.missing, c.last)
			}
			if (c.code == "") != (r.Regime == RegimeOffense) {
				t.Errorf("regime %q with code %q — judged days must keep the computed regime, unjudged days are defense", r.Regime, r.Code)
			}
		})
	}
	// m = 2 는 판정에 닿지 않음: 같은 k = 2 에서 m 0 과 국면 · 사유가 같음.
	a, b := r1jRegime(t, days, asOf, td, "", nil, span(100, 2)...), r1jRegime(t, days, asOf, td, "", nil, days[245], days[250])
	if a.Regime != b.Regime || a.Code != b.Code || a.Reason != b.Reason {
		t.Errorf("k=2 m=0 %q/%q vs k=2 m=2 %q/%q — m below 3 must not change the verdict", a.Regime, a.Code, b.Regime, b.Code)
	}
	// 구멍 없는 입력의 기록 바이트에 r1j 칸이 없음(omitempty — 옛 단계를 다시 계산한 바이트가 같음).
	clean, err := json.Marshal(r1jRegime(t, days, asOf, td, "", nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"index_gap_count", "index_recent_gap_count", "index_bar_missing_last", "calendar_checked_from", "window_oldest", "index_bar_missing_dates"} {
		if strings.Contains(string(clean), k) {
			t.Errorf("clean regime JSON has %q: %s", k, clean)
		}
	}
	// 칸 이름 글자 그대로(원장 계약).
	got, _ := json.Marshal(r1jRegime(t, days, asOf, td, "", nil, days[245], days[250], days[258]))
	for _, k := range []string{`"index_gap_count":3`, `"index_recent_gap_count":3`, `"index_bar_missing_last":"` + days[258] + `"`, `"index_bar_missing_dates":"` + days[245] + " " + days[250] + " " + days[258] + `"`} {
		if !strings.Contains(string(got), k) {
			t.Errorf("regime JSON %s lacks %s", got, k)
		}
	}
}

// TestR1jRegimeGapMovesWithTheWindow 는 구멍이 창 · 최근 20봉 구간 밖으로 밀리면 등급이 저절로 돌아옴(사람 「k는 구멍이 창 밖으로 밀려나면 저절로 0이 된다」)과
// 구멍이 채워지면 등급이 돌아옴을 고정함.
func TestR1jRegimeGapMovesWithTheWindow(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 264)
	// 10 → 9: days[51] 하나와 days[100..108] 아홉. days[259] 에서는 창(마지막 200봉)이 days[50] 부터라 10, days[260] 에서는 days[52] 부터라 9.
	drop := append([]string{days[51]}, days[100:109]...)
	if r := r1jRegime(t, days, days[259], days[:260], "", nil, drop...); r.IndexGapCount != 10 || r.Code != "index_gaps_over_limit" {
		t.Errorf("days[259]: k %d code %q, want 10 · index_gaps_over_limit", r.IndexGapCount, r.Code)
	}
	if r := r1jRegime(t, days, days[260], days[:261], "", nil, drop...); r.IndexGapCount != 9 || r.Code != "" || strings.Contains(r.IndexBarMissing, days[51]) {
		t.Errorf("days[260]: k %d code %q missing %q, want 9 · judged · %s out of the window", r.IndexGapCount, r.Code, r.IndexBarMissing, days[51])
	}
	// m 3 → 2: days[241] · days[245] · days[250]. days[259] 에서 최근 20봉 구간은 days[237] 초과라 3, days[263] 에서는 days[242] 초과라 2(k 는 3 그대로).
	recent := []string{days[241], days[245], days[250]}
	if r := r1jRegime(t, days, days[259], days[:260], "", nil, recent...); r.IndexRecentGapCount != 3 || r.Code != "index_recent_gaps_over_limit" {
		t.Errorf("days[259]: m %d code %q, want 3 · index_recent_gaps_over_limit", r.IndexRecentGapCount, r.Code)
	}
	if r := r1jRegime(t, days, days[263], days[:264], "", nil, recent...); r.IndexRecentGapCount != 2 || r.Code != "" || r.IndexGapCount != 3 {
		t.Errorf("days[263]: m %d code %q k %d, want 2 · judged · k 3", r.IndexRecentGapCount, r.Code, r.IndexGapCount)
	}
	// 채워짐 3 → 2: 같은 날 구멍 셋 중 하나에 봉이 생김.
	if r := r1jRegime(t, days, days[259], days[:260], "", nil, days[100], days[101]); r.IndexGapCount != 2 {
		t.Errorf("filled: k %d, want 2", r.IndexGapCount)
	}
	// 창 밖(가장 오래된 봉 이전)의 봉 없는 영업일은 구멍이 아님.
	if r := r1jRegime(t, days, days[259], days[:260], "", nil, days[59]); r.IndexGapCount != 0 || r.Code != "" {
		t.Errorf("gap before the window: k %d code %q, want 0", r.IndexGapCount, r.Code)
	}
}

// TestR1jRegimeSameRuleWhoeverFound 는 같은 날짜의 구멍을 ⓐ 창 확인이 찾은 세계(거래일 목록에 없음 · calendar_window_gaps 에 있음) ·
// ⓑ 거래일 목록에 있는 세계(평소 사슬) · ⓒ 둘 다 — 셋의 국면 · 사유 · k 가 같고 ⓒ 는 날짜를 한 번만 셈을 고정함(사람 「같은 규칙」 · 「날짜 단위로 유일하게」).
// 마지막 봉 바로 앞 구멍도 창 확인이 찾은 것이면 index_bar_missing.
func TestR1jRegimeSameRuleWhoeverFound(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 260)
	asOf, x := days[259], days[40] // x ≤ W0(days[60]) — 창 확인 완료
	for _, h := range []string{days[200], days[258]} {
		viaWindow := r1jRegime(t, days, asOf, without(days, h), x, []string{h}, h)
		viaList := r1jRegime(t, days, asOf, days, "", nil, h)
		both := r1jRegime(t, days, asOf, days, x, []string{h}, h)
		listWithX := r1jRegime(t, days, asOf, days, x, nil, h) // 창 확인을 마친 단계에서 목록에만 있는 구멍(실행 중에 드러난 것)
		for name, r := range map[string]RegimeResult{"window": viaWindow, "list": viaList, "both": both, "list with X": listWithX} {
			if r.Regime != viaList.Regime || r.Code != viaList.Code || r.Reason != viaList.Reason || r.IndexGapCount != 1 || r.IndexBarMissing != h {
				t.Errorf("hole %s via %s: regime %q code %q k %d missing %q, want %q · %q · k 1 · %s", h, name, r.Regime, r.Code, r.IndexGapCount, r.IndexBarMissing, viaList.Regime, viaList.Code, h)
			}
		}
		want := ""
		if h == days[258] {
			want = "index_bar_missing"
		}
		if viaWindow.Code != want {
			t.Errorf("hole %s found by the window check: code %q, want %q", h, viaWindow.Code, want)
		}
	}
	// 그 구멍이 두 번째 앞이 되는 다음 거래일에는 판정됨(k = 1) — 실행 중에 드러난 구멍도 하루만 판정 불가(D10 137 (바) ⓑ).
	if r := r1jRegime(t, days, days[259], days, "", nil, days[257]); r.Code != "" || r.IndexGapCount != 1 {
		t.Errorf("hole two bars back: code %q k %d, want judged · k 1", r.Code, r.IndexGapCount)
	}
	// 오늘 봉만 없는 날은 어제 봉으로 판정(낡음 1), 이틀이면 regime_bar_stale.
	if r := r1jRegime(t, days, days[259], days, "", nil, days[259]); r.Code != "" || r.LastBarDate != days[258] {
		t.Errorf("today's bar missing: code %q last %s, want judged on %s", r.Code, r.LastBarDate, days[258])
	}
	if r := r1jRegime(t, days, days[259], days, "", nil, days[259], days[258]); r.Code != "regime_bar_stale" {
		t.Errorf("two bars missing at the end: code %q, want regime_bar_stale", r.Code)
	}
	// X 가 빈 값이면 calendar_window_gaps 를 읽지 않음(이 칸 전 기록 · 시험 입력).
	if r := r1jRegime(t, days, asOf, without(days, days[200]), "", []string{days[200]}, days[200]); r.IndexGapCount != 0 || r.Code != "" {
		t.Errorf("empty X: k %d code %q, want the window gaps unread", r.IndexGapCount, r.Code)
	}
}

// TestR1jRegimeWindowUnverifiedOrder 는 창 확인 미완료(X > W0)와 판정 순서를 고정함(D10 138 (라)): 봉 < 200 → 낡음 → 결함 봉 → 미완료 → 마지막 봉 바로 앞 구멍 →
// k ≥ 10 → m ≥ 3. 미완료면 구멍이 무엇이든 index_window_unverified(X · W0 를 기록에 남김), X = W0 은 완료, X 가 W0 바로 다음이면 미완료.
func TestR1jRegimeWindowUnverifiedOrder(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 260)
	asOf, w0 := days[259], days[60]
	for _, c := range []struct {
		name string
		x    string
		drop []string
		ix   func(*r1iIndex)
		code string
	}{
		{"X = W0 is complete", w0, nil, nil, ""},
		{"X one day after W0 is unverified", days[61], nil, nil, "index_window_unverified"},
		{"unverified wins over a last-bar hole", days[61], []string{days[258]}, nil, "index_window_unverified"},
		{"unverified wins over k>=10", days[61], days[100:110], nil, "index_window_unverified"},
		{"malformed wins over unverified", days[61], nil, func(x *r1iIndex) { x.set(days[200], "1", "2") }, "index_bar_malformed"},
		{"malformed wins over a last-bar hole", "", []string{days[258]}, func(x *r1iIndex) { x.set(days[200], "1", "2") }, "index_bar_malformed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			ix := newR1iIndex(t, MarketKR, days)
			for _, d := range c.drop {
				ix.drop(d)
			}
			if c.ix != nil {
				c.ix(ix)
			}
			win0 := w0
			if len(c.drop) > 0 { // 봉이 빠진 만큼 창이 옛날로 늘어남
				win0 = days[60-len(c.drop)]
			}
			r, err := RegimeAt(MarketKR, ix.bars, asOf, days, c.x, nil)
			if err != nil {
				t.Fatal(err)
			}
			if r.Code != c.code || r.Reason != c.code {
				t.Errorf("code %q reason %q, want %q", r.Code, r.Reason, c.code)
			}
			if c.code == "index_window_unverified" && (r.CalendarCheckedFrom != c.x || r.WindowOldest != win0) {
				t.Errorf("unverified record X %q W0 %q, want %q · %q", r.CalendarCheckedFrom, r.WindowOldest, c.x, win0)
			}
			if c.code != "index_window_unverified" && (r.CalendarCheckedFrom != "" || r.WindowOldest != "") {
				t.Errorf("X/W0 recorded on code %q", r.Code)
			}
		})
	}
	// 봉 < 200 이면 미완료여도 ma200_unavailable 그대로.
	short := tradingDays(t, "2025-01-01", 150)
	if r, err := RegimeAt(MarketKR, newR1iIndex(t, MarketKR, short).bars, short[149], short, short[148], nil); err != nil || r.Code != "ma200_unavailable" {
		t.Errorf("149 bars + unverified = %+v, %v; want ma200_unavailable", r, err)
	}
	// 판정 불가 목록 — 새 사유 셋도 같은 목록(처분은 기존 판정 불가와 같은 길).
	for _, c := range []string{"index_window_unverified", "index_gaps_over_limit", "index_recent_gaps_over_limit"} {
		if !regimeUnjudged(c) {
			t.Errorf("regimeUnjudged(%q) = false", c)
		}
	}
}
