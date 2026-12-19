package main

// r1i7_chain_test.go 는 r1i 후속 시험 전용 로트(r1i7 — Manager 독립 변이 생존 N1 · N11)의 시험임:
// 여러 날짜리 상태(KR 첫 단계 10-20 · 마지막 단계 10-24, 단계마다 저장된 거래일 목록이 다름)에서 사슬의 끝점이 「마지막으로 쓴 날」 이고
// 공급자가 합치는 저장 목록이 「마지막 단계의 목록」 임을 고정함. 지정 시험(TestR1iChainListAndCalls · TestR1iChainHoleIsIndexBarMissingOnRun)의
// 상태는 전부 단계 하나(또는 첫 · 마지막 목록이 같은 하루)라 두 변이가 같은 값을 읽었음(analysis/measurements/r1i7-premeasure.txt).
// 같은 세계를 TestR1iMarketsNotMixed(r1i7_markets_test.go)가 US 쪽까지 씀. 실호출 0 — 공식 API 는 로컬 fixture, 날짜 · 값은 지어낸 것.

import (
	"slices"
	"strings"
	"testing"
)

const r1i7D = "2025-10-27" // 세계의 실행 날짜 D

// r1i7DropDaily 는 일봉 이력에서 그 날짜(KST — ET 로도 같은 날짜, runFirstDaily)의 봉을 뺌. 뺀 것이 없으면 시험 실패(공허한 구멍 방지).
func r1i7DropDaily(t *testing.T, s *officialSeries, dates ...string) {
	t.Helper()
	for _, d := range dates {
		n := len(s.bars)
		s.bars = slices.DeleteFunc(s.bars, func(b officialSeriesBar) bool { return b.at.In(officialTestKST).Format("2006-01-02") == d })
		if len(s.bars) != n-1 {
			t.Fatalf("daily bar %s: removed %d, want 1", d, n-len(s.bars))
		}
	}
}

// r1i7RunUS 는 US 한 회차(체결 → 신호)를 그 다음 날 07:00 KST 에 run 명령으로 돌림(실패면 시험 실패).
func r1i7RunUS(t *testing.T, w *runWorld, day string) {
	t.Helper()
	if rc, out, errOut := w.run(t, atKST(calendarDayShift(day, 1), 7, 0), "--market", "US", "--date", day); rc != 0 {
		t.Fatalf("US %s rc %d out %q err %q", day, rc, out, errOut)
	}
}

// r1i7World 는 두 시장 상태가 서로 다른 세계임(모든 날이 거래일인 달력 — 직전 영업일 = 하루 전):
//   - KR: 10-20 체결 · 신호(첫 단계), 10-24 체결(사슬 10-23 · 10-22 · 10-21 → 메움) · 신호(마지막 단계). KOSPI 일봉에 10-18 · 10-22 봉이 없음 —
//     10-22 는 10-24 실행의 사슬로만 목록에 들어옴(10-22 이후 단계 목록에만 있음), 10-18 은 KR 사슬이 닿지 않아 KR 목록에 없음.
//   - US: 10-19 한 회차(사슬 P1 = 10-18 — ONEQ 일봉에 봉이 없어 US 목록에만 있는 날), 10-25 한 회차(사슬 10-24 … 10-19 → 메움).
//
// 그래서 마지막으로 쓴 날(KR 10-24 · US 10-25) · 저장 목록(10-18 이 US 에만) · 국면 코드의 구멍 날짜(KR 10-22 · US 10-18)가 시장마다 다름.
func r1i7World(t *testing.T) *runWorld {
	t.Helper()
	var days []string
	for d := "2025-10-12"; d <= r1i7D; d = calendarDayShift(d, 1) {
		days = append(days, d)
	}
	w := newRunWorld(t, days)
	r1i7DropDaily(t, w.f.series[officialIndexKey("KOSPI", "1d")], "2025-10-18", "2025-10-22")
	r1i7DropDaily(t, w.f.series[officialStockKey("ONEQ", "1d")], "2025-10-18")
	r1iRunKR(t, w, "2025-10-20", StageFills)
	r1iRunKR(t, w, "2025-10-20", stageSignals)
	r1iRunKR(t, w, "2025-10-24", StageFills)
	r1iRunKR(t, w, "2025-10-24", stageSignals)
	r1i7RunUS(t, w, "2025-10-19")
	r1i7RunUS(t, w, "2025-10-25")
	return w
}

// r1i7Calls 는 fixture 가 받은 요청 [from, to) 가운데 달력 요청을 「시장 날짜」 글자로 돌려줌(받은 순서).
func r1i7Calls(f *officialFixture, from, to int) []string {
	var out []string
	for i := from; i < to; i++ {
		u := f.hit(i)
		if m, ok := strings.CutPrefix(u.Path, "/api/v1/market-calendar/"); ok {
			out = append(out, m+" "+u.Query().Get("date"))
		}
	}
	return out
}

// r1i7Days 는 from ~ to(양끝 포함)의 모든 달력 날짜에서 skip 을 뺀 목록임.
func r1i7Days(from, to string, skip ...string) []string {
	var out []string
	for d := from; d <= to; d = calendarDayShift(d, 1) {
		if !slices.Contains(skip, d) {
			out = append(out, d)
		}
	}
	return out
}

// r1i7ChainLongState 는 TestR1iChainListAndCalls 의 여러 날짜리 상태 갈래임(그 시험의 다른 갈래는 단계 하나뿐이라 첫 단계 = 마지막 단계 — N1 생존).
// D 체결 실행의 ① 달력 호출이 D 와 그 사이 날(10-26 · 10-25)뿐 — 사슬 끝점이 마지막으로 쓴 날 10-24(첫 단계 10-20 이 아님)
// ② 새 단계 day.trading_days 가 글자 그대로 — 마지막 단계 목록에만 있는 10-22 가 들어 있고, KR 사슬이 닿지 않은 10-18 은 없음.
func r1i7ChainLongState(t *testing.T) {
	t.Run("multi-day state", func(t *testing.T) {
		w := r1i7World(t)
		first := w.stageInput(t, MarketKR, "2025-10-20", StageFills).Day.TradingDays
		last := w.stageInput(t, MarketKR, "2025-10-24", stageSignals).Day.TradingDays
		if slices.Contains(first, "2025-10-22") || !slices.Contains(last, "2025-10-22") || len(last) <= len(first) {
			t.Fatalf("fixture: first stage list (%d) / last stage list (%d) — want 2025-10-22 only in the last, the last longer", len(first), len(last))
		}
		from := w.f.hitCount()
		r1iRunKR(t, w, r1i7D, StageFills)
		if got, want := r1i7Calls(w.f, from, w.f.hitCount()), []string{"KR 2025-10-27", "KR 2025-10-26", "KR 2025-10-25"}; !slices.Equal(got, want) {
			t.Errorf("calendar calls %v, want %v (chain ends at the last written day 2025-10-24)", got, want)
		}
		if got, want := w.stageInput(t, MarketKR, r1i7D, StageFills).Day.TradingDays, r1i7Days("2025-02-12", r1i7D, "2025-10-18"); !slices.Equal(got, want) {
			t.Errorf("trading days (%d) %v\nwant (%d) every day 2025-02-12 .. %s but 2025-10-18", len(got), got, len(want), r1i7D)
		}
	})
}

// r1i7ChainHoleFromLastStage 는 TestR1iChainHoleIsIndexBarMissingOnRun 의 여러 날짜리 상태 갈래임(그 시험은 첫 · 마지막 단계가 같은 날이라 목록이 같음 — N11 생존):
// 마지막 단계 목록에만 있는 10-22(지수 봉 없음)가 D 국면의 구멍으로 남음 — 사유 글자 index_bar_missing, 구멍 날짜 10-22.
func r1i7ChainHoleFromLastStage(t *testing.T) {
	t.Run("hole only in the last stage's list", func(t *testing.T) {
		w := r1i7World(t)
		r1iRunKR(t, w, r1i7D, StageFills)
		r1iRunKR(t, w, r1i7D, stageSignals)
		// r1j: 10-22 는 D 의 마지막 봉 바로 앞이 아니라 k 로 셈. 10-18(첫 실행 날의 직전 영업일보다 앞 — 옛 사슬은 못 봄)은 창 확인이 찾음 → k = 2, 판정됨.
		if r := r1iStageAccounts(t, w.state, r1i7D, stageSignals).Ledger.Progress[MarketKR].Regime; r.Code != "" || r.IndexBarMissing != "2025-10-18 2025-10-22" || r.IndexGapCount != 2 || r.IndexBarMalformed != "" {
			t.Errorf("D regime code %q missing %q k %d malformed %q, want judged with k=2 on 2025-10-18 2025-10-22", r.Code, r.IndexBarMissing, r.IndexGapCount, r.IndexBarMalformed)
		}
	})
}
