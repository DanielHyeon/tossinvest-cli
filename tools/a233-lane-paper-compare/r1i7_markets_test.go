package main

// r1i7_markets_test.go 는 「시장을 섞어도 모른다」 한 계열(Manager 독립 변이 N4 · N14 · N40 — 사람 지시 2026-12-17 12:55 「한 시험 묶음으로」)의 시험임.
// 두 시장 상태가 서로 다른 세계(r1i7World — 마지막으로 쓴 날 · 저장 목록 · 국면 구멍 날짜 · 결손 일수가 시장마다 다름)에서
// ① run 이 시장 m 의 공급자에 넘긴 것이 m 의 검증 결과(US 새 단계의 거래일 목록이 US 값 글자 그대로) ② 달력 호출이 그 시장 것뿐(「시장 날짜」 글자)
// ③ 리포트 지수 봉 결손 줄이 시장마다 그 시장의 국면을 읽음(줄 전체 글자 그대로). 실호출 0 · 지어낸 값만.

import (
	"slices"
	"strings"
	"testing"
)

// TestR1iMarketsNotMixed 는 위 ① ② ③ 을 한 세계에서 고정함.
func TestR1iMarketsNotMixed(t *testing.T) {
	w := r1i7World(t)
	// 세계가 시장마다 다른지 먼저 — 같으면 섞여도 같은 값이라 아래 단언이 공허함.
	vs, _, err := verifyState(w.state, nil)
	if err != nil {
		t.Fatal(err)
	}
	kr, us := vs[MarketKR], vs[MarketUS]
	if kr.refs[len(kr.refs)-1].day != "2025-10-24" || us.refs[len(us.refs)-1].day != "2025-10-25" ||
		slices.Contains(kr.days, "2025-10-18") || !slices.Contains(us.days, "2025-10-18") {
		t.Fatalf("fixture: KR last %s · US last %s, 2025-10-18 in KR list %t · in US list %t — want 2025-10-24 · 2025-10-25, US only",
			kr.refs[len(kr.refs)-1].day, us.refs[len(us.refs)-1].day, slices.Contains(kr.days, "2025-10-18"), slices.Contains(us.days, "2025-10-18"))
	}
	k0 := w.f.hitCount()
	r1iRunKR(t, w, r1i7D, StageFills)
	r1iRunKR(t, w, r1i7D, stageSignals)
	u0 := w.f.hitCount()
	r1i7RunUS(t, w, r1i7D)
	// ② KR 실행은 US 달력을 0 번, US 실행은 KR 달력을 0 번 — US 실행의 호출은 D 와 사슬(10-26 — 그 직전 영업일 10-25 가 US 의 마지막으로 쓴 날)뿐.
	for _, c := range r1i7Calls(w.f, k0, u0) {
		if !strings.HasPrefix(c, "KR ") {
			t.Errorf("KR run called the %s calendar", c)
		}
	}
	if got, want := r1i7Calls(w.f, u0, w.f.hitCount()), []string{"US 2025-10-27", "US 2025-10-26"}; !slices.Equal(got, want) {
		t.Errorf("US run calendar calls %v, want %v", got, want)
	}
	// ① US 새 단계의 거래일 목록 — US 저장 목록의 10-18(ONEQ 봉 없음 · US 사슬로만 들어온 날)이 있고 KR 목록의 첫 날(2025-02-12)이 아니라 US 의 첫 날부터.
	for _, st := range []string{StageFills, stageSignals} {
		if got, want := w.stageInput(t, MarketUS, r1i7D, st).Day.TradingDays, r1i7Days("2025-02-11", r1i7D); !slices.Equal(got, want) {
			t.Errorf("US %s trading days (%d) %v\nwant (%d) every day 2025-02-11 .. %s", st, len(got), got, len(want), r1i7D)
		}
	}
	// ③ 리포트 줄 — KR 은 10-22 구멍(10-23 신호부터), US 는 10-18 구멍(10-19 신호부터) 일수 · 날짜가 다름.
	head, _ := w3cbReport(t, w.state, r1i7D)
	const want = "- 지수 봉 결손으로 국면 판정 불가(매수 금지 — 신호 단계 일수): " +
		"KR index_bar_missing 5일(2025-10-23, 2025-10-24, 2025-10-25, 2025-10-26, 2025-10-27) · index_bar_malformed 0일 · " +
		"US index_bar_missing 9일(2025-10-19, 2025-10-20, 2025-10-21, 2025-10-22, 2025-10-23, 2025-10-24, 2025-10-25, 2025-10-26, 2025-10-27) · index_bar_malformed 0일 " +
		"(휴장일은 거래일 목록에 없어 세지 않음 — 휴장과 다른 코드)\n"
	if !strings.Contains(head, want) {
		t.Errorf("report head\n%s\nwant line %q", head, want)
	}
}
