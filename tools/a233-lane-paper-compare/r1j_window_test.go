package main

// r1j_window_test.go 는 첫 실행 창 확인의 시험임(design D10 135 ~ 137 — 사람 회신 2026-12-17 12:55 · 14:52 · 16:05): run 명령 → 공급자 → Run 의 생산 경로에서
// 직전 영업일 사슬이 창 끝(W0)까지 걷고(구멍에서 멈추지 않음) · 창 끝 물음 · 시간 상한 · 끊김과 이어 걷기 · 한 번만 · 시장 단위 · 저절로 닫히는 구멍 ·
// 진행 줄 · 리포트 첫 줄을 고정함. 실호출 0(httptest 세계), 날짜 · 지수는 지어낸 값. 달력 호출은 「시장 날짜」 글자로 단언함.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const r1jD = "2025-10-27" // 세계의 실행 날짜 D(지수 봉은 2025-01-01 부터 모든 날 — runFirstDaily)

// r1jWorld 는 모든 날이 거래일인 KR · US 세계임(달력 표 10-24 ~ 10-31, 그보다 앞선 날은 같은 「하루 전」 달력 — 창 확인이 걷는 옛 날짜). drop 날짜의 KOSPI 봉을 뺌.
func r1jWorld(t *testing.T, drop ...string) *runWorld {
	t.Helper()
	w := newRunWorld(t, r1i7Days("2025-10-24", "2025-10-31"))
	w.f.oldCalendarJSON = runCalendarJSON
	if len(drop) > 0 {
		r1i7DropDaily(t, w.f.series[officialIndexKey("KOSPI", "1d")], drop...)
	}
	return w
}

// r1jW0 는 day 실행이 받는 지수 봉(그날 이하 마지막 250봉 — supplyDailyWant)의 마지막 200봉 창의 가장 오래된 봉 날짜임(손으로 셈 — 모든 날에 봉, drop 은 뺌).
func r1jW0(day string, drop ...string) string {
	var bars []string
	for d := "2025-01-01"; d <= day; d = calendarDayShift(d, 1) {
		if !slices.Contains(drop, d) {
			bars = append(bars, d)
		}
	}
	return bars[len(bars)-200]
}

// r1jWalk 는 창 끝 물음(w0) 뒤 x 부터 w0 바로 다음 날까지 하루씩 거꾸로 부르는 KR 달력 호출 목록임.
func r1jWalk(w0, x string) []string {
	out := []string{"KR " + w0}
	for d := x; d > w0; d = calendarDayShift(d, -1) {
		out = append(out, "KR "+d)
	}
	return out
}

// r1jRun 은 KR 한 회차를 돌려 stdout 을 돌려줌(실패면 시험 실패).
func r1jRun(t *testing.T, w *runWorld, day, stage string) string {
	t.Helper()
	hh, mm := 15, 45
	if stage == stageSignals {
		hh, mm = 20, 30
	}
	rc, out, errOut := w.run(t, atKST(day, hh, mm), "--market", "KR", "--date", day, "--stage", stage)
	if rc != 0 {
		t.Fatalf("%s %s rc %d out %q err %q", day, stage, rc, out, errOut)
	}
	return out
}

// r1jLine 은 run 진행 줄 글자임(design D10 136 (사) · 137 (아) 항목 그대로).
func r1jLine(steps int, x, w0 string, reached, gaps int, end, stop string) string {
	return fmt.Sprintf("run: 창 확인 KR — 걸음 %d · 확인한 가장 이른 날 %s · 창의 가장 오래된 봉 %s · 창 200봉 가운데 %d번째 봉까지 · 구멍 %d · 창 끝 물음 %s · 멈춘 이유 %s\n",
		steps, x, w0, reached, gaps, end, stop)
}

// calendarAt 은 달력 요청이고 그 날짜인지임(fail 손잡이용).
func calendarAt(r *http.Request, date string) bool {
	return strings.Contains(r.URL.Path, "/market-calendar/") && r.URL.Query().Get("date") == date
}

// TestR1jWindowFirstRunWalksToTheWindowEnd 는 첫 실행이 직전 영업일 P1 부터 창 끝 W0 까지 하루씩 걷고(창 끝 물음이 첫 창 확인 호출 · W0 미만 호출 0 ·
// W0 은 물음 한 번뿐 · W0 바로 다음 날은 부름), 걸으며 찾은 구멍을 calendar_window_gaps 에 적되 거래일 목록에는 넣지 않고 멈추지 않음을 고정함.
// 같은 날 신호 회차 · 다음 날 실행은 창 확인 호출 0(한 번만). 구멍 하나(k = 1)는 판정됨 — 국면은 구멍 없는 세계와 같음.
func TestR1jWindowFirstRunWalksToTheWindowEnd(t *testing.T) {
	gap := "2025-06-02"
	w0 := r1jW0(r1jD, gap)
	w := r1jWorld(t, gap)
	from := w.f.hitCount()
	out := r1jRun(t, w, r1jD, StageFills)
	want := append([]string{"KR " + r1jD}, r1jWalk(w0, "2025-10-26")...)
	if got := r1i7Calls(w.f, from, w.f.hitCount()); !slices.Equal(got, want) {
		t.Fatalf("calendar calls (%d) %v ... want (%d) %v ... %v", len(got), got[:min(4, len(got))], len(want), want[:4], want[len(want)-2:])
	}
	in := w.stageInput(t, MarketKR, r1jD, StageFills).Day
	if in.CalendarCheckedFrom != w0 || !slices.Equal(in.CalendarWindowGaps, []string{gap}) || in.CalendarWindowEnd != "answered" || slices.Contains(in.TradingDays, gap) {
		t.Errorf("fills input X %q gaps %v end %q gap in trading days %t, want %s · [%s] · answered · false", in.CalendarCheckedFrom, in.CalendarWindowGaps, in.CalendarWindowEnd, slices.Contains(in.TradingDays, gap), w0, gap)
	}
	steps, _ := daysBetween(w0, "2025-10-26")
	if l := r1jLine(steps, w0, w0, 200, 1, "답함", "완료"); !strings.Contains(out, l) {
		t.Errorf("stdout %q lacks %q", out, l)
	}
	from = w.f.hitCount()
	out = r1jRun(t, w, r1jD, stageSignals)
	if got := r1i7Calls(w.f, from, w.f.hitCount()); !slices.Equal(got, []string{"KR " + r1jD}) {
		t.Errorf("signals run calendar calls %v, want only the D calendar (window already checked)", got)
	}
	if l := r1jLine(0, w0, w0, 200, 1, "묻지 않음(완료)", "완료"); !strings.Contains(out, l) {
		t.Errorf("stdout %q lacks %q", out, l)
	}
	sin := w.stageInput(t, MarketKR, r1jD, stageSignals).Day
	if sin.CalendarCheckedFrom != w0 || !slices.Equal(sin.CalendarWindowGaps, []string{gap}) || sin.CalendarWindowEnd != "" {
		t.Errorf("signals input X %q gaps %v end %q", sin.CalendarCheckedFrom, sin.CalendarWindowGaps, sin.CalendarWindowEnd)
	}
	r := r1iStageAccounts(t, w.state, r1jD, stageSignals).Ledger.Progress[MarketKR].Regime
	if r.Code != "" || r.IndexGapCount != 1 || r.IndexBarMissing != gap {
		t.Errorf("signals regime %+v, want judged with k=1 on %s", r, gap)
	}
	from = w.f.hitCount()
	r1jRun(t, w, "2025-10-28", StageFills)
	if got := r1i7Calls(w.f, from, w.f.hitCount()); !slices.Equal(got, []string{"KR 2025-10-28"}) {
		t.Errorf("next day calendar calls %v, want only that day's (no window re-walk)", got)
	}
	// 대조 세계(구멍 없음)는 w 를 다 쓴 뒤에 만듦 — newRunWorld 가 run 의존(runDeps)을 새 세계로 바꿈.
	ctl := r1jWorld(t)
	r1jRun(t, ctl, r1jD, StageFills)
	r1jRun(t, ctl, r1jD, stageSignals)
	if c := r1iStageAccounts(t, ctl.state, r1jD, stageSignals).Ledger.Progress[MarketKR].Regime; c.Regime != r.Regime || c.Code != "" || c.IndexGapCount != 0 {
		t.Errorf("control regime %+v vs gap world %q — one gap must not change the verdict", c, r.Regime)
	}
}

// TestR1jWindowGapsCloseWithoutCalls 는 저장된 구멍이 다음 단계에서 그날 지수 봉과 다시 대조돼 봉이 생기면 빠지고(달력 호출 0), 창 밖(W0 미만)으로 나가면 빠지며,
// 안 채워졌으면 남음을 고정함(사람 「데이터가 나중에 채워지면 저절로 닫힌다」).
func TestR1jWindowGapsCloseWithoutCalls(t *testing.T) {
	gap := "2025-06-02"
	for _, filled := range []bool{true, false} {
		w := r1jWorld(t, gap)
		r1jRun(t, w, r1jD, StageFills)
		r1jRun(t, w, r1jD, stageSignals)
		if filled {
			w.f.series[officialIndexKey("KOSPI", "1d")] = officialDailySeries("", runFirstDaily, 320)
		}
		from := w.f.hitCount()
		r1jRun(t, w, "2025-10-28", StageFills)
		if got := r1i7Calls(w.f, from, w.f.hitCount()); !slices.Equal(got, []string{"KR 2025-10-28"}) {
			t.Errorf("filled=%t calendar calls %v, want no window call", filled, got)
		}
		got := w.stageInput(t, MarketKR, "2025-10-28", StageFills).Day.CalendarWindowGaps
		if want := map[bool][]string{true: nil, false: {gap}}[filled]; !slices.Equal(got, want) {
			t.Errorf("filled=%t next stage gaps %v, want %v", filled, got, want)
		}
	}
	// 창의 첫 봉 바로 뒤 구멍(D − 199): D 에는 창 안(창이 하루 옛날로 늘어남), 다음 날 창 밖으로 나가 목록에서 빠짐.
	edge := calendarDayShift(r1jD, -199)
	w := r1jWorld(t, edge)
	r1jRun(t, w, r1jD, StageFills)
	if got := w.stageInput(t, MarketKR, r1jD, StageFills).Day.CalendarWindowGaps; !slices.Equal(got, []string{edge}) {
		t.Fatalf("D gaps %v, want [%s] (inside the window on D)", got, edge)
	}
	r1jRun(t, w, r1jD, stageSignals)
	r1jRun(t, w, "2025-10-28", StageFills)
	if got := w.stageInput(t, MarketKR, "2025-10-28", StageFills).Day.CalendarWindowGaps; len(got) != 0 {
		t.Errorf("next day gaps %v, want none (the gap left the window)", got)
	}
}

// TestR1jWindowEndQuestion 은 창 끝 물음의 세 결과를 고정함: 답하지 않음 → 그 실행은 걷지 않음(추가 호출 0) · 미완료로 남아 index_window_unverified ·
// 리포트 첫 줄(글자 그대로) / 묻지 못함(429) → 걷지 않되 리포트 첫 줄은 그대로 · 진행 줄에만 / 다음 실행이 다시 물음, 답하면 그 X 에서 이어 걸음.
func TestR1jWindowEndQuestion(t *testing.T) {
	w0 := r1jW0(r1jD)
	for _, c := range []struct {
		name, end, stop, firstLine string
		code                       int
	}{
		{"no answer", "답하지 않음", "창 끝 답 없음", "KR 공식 달력이 창 끝 날짜에 답하지 않음 — 창 확인 미완료 · 새 매수 0\n", http.StatusNotFound},
		{"unasked", "묻지 못함", "일시 실패", "", http.StatusTooManyRequests},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := r1jWorld(t)
			healed := false
			w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
				if !healed && strings.Contains(r.URL.Path, "/market-calendar/") && r.URL.Query().Get("date") < "2025-10-24" {
					http.Error(rw, "no", c.code)
					return true
				}
				return false
			}
			from := w.f.hitCount()
			out := r1jRun(t, w, r1jD, StageFills)
			if got := r1i7Calls(w.f, from, w.f.hitCount()); !slices.Equal(got, []string{"KR " + r1jD, "KR " + w0}) {
				t.Errorf("calls %v, want D then the window end only", got)
			}
			if l := r1jLine(0, "2025-10-26", w0, 2, 0, c.end, c.stop); !strings.Contains(out, l) {
				t.Errorf("stdout %q lacks %q", out, l)
			}
			from = w.f.hitCount()
			r1jRun(t, w, r1jD, stageSignals)
			if got := r1i7Calls(w.f, from, w.f.hitCount()); !slices.Equal(got, []string{"KR " + r1jD, "KR " + w0}) {
				t.Errorf("signals run calls %v, want the window end asked again", got)
			}
			if r := r1iStageAccounts(t, w.state, r1jD, stageSignals).Ledger.Progress[MarketKR].Regime; r.Code != "index_window_unverified" || r.CalendarCheckedFrom != "2025-10-26" || r.WindowOldest != w0 {
				t.Errorf("regime %+v, want index_window_unverified X 2025-10-26 W0 %s", r, w0)
			}
			out2, err := Report(w.state, r1jD)
			if err != nil {
				t.Fatal(err)
			}
			first := out2[:strings.Index(out2, "\n")+1]
			switch {
			case c.firstLine != "" && first != c.firstLine:
				t.Errorf("report first line %q, want %q", first, c.firstLine)
			case c.firstLine == "" && !strings.HasPrefix(first, "# a233 "):
				t.Errorf("report first line %q, want the title (unasked is only in the run line)", first)
			}
			// 다음 날: 다시 물어 답하면 저장된 X(10-26)에서 이어 걸음.
			healed = true
			w0n := r1jW0("2025-10-28")
			from = w.f.hitCount()
			r1jRun(t, w, "2025-10-28", StageFills)
			if got, want := r1i7Calls(w.f, from, w.f.hitCount()), append([]string{"KR 2025-10-28"}, r1jWalk(w0n, "2025-10-26")...); !slices.Equal(got, want) {
				t.Errorf("resume calls (%d) %v ..., want (%d) from the stored X", len(got), got[:min(4, len(got))], len(want))
			}
			if x := w.stageInput(t, MarketKR, "2025-10-28", StageFills).Day.CalendarCheckedFrom; x != w0n {
				t.Errorf("resumed X %s, want %s", x, w0n)
			}
			out3, err := Report(w.state, "2025-10-28")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(out3, "# a233 ") {
				t.Errorf("report after completion starts %q, want the title", out3[:60])
			}
		})
	}
}

// TestR1jWindowTimeLimit 은 창 확인의 시간 상한 60초(주입 시계)를 고정함: 창 확인 호출마다 시계가 1초씩 가면 61번째 호출(경과 정확히 60초)까지 부르고
// 62번째(61초)는 부르지 않음 — 단계는 쓰이고(오류 아님) X 는 멈춘 자리, 다음 실행이 그 X 에서 이어 걸음.
func TestR1jWindowTimeLimit(t *testing.T) {
	w := r1jWorld(t)
	w0 := r1jW0(r1jD)
	var ticks atomic.Int64
	base := runDeps.now
	runDeps.now = func() time.Time { return base().Add(time.Duration(ticks.Load()) * time.Second) }
	w.f.fail = func(_ http.ResponseWriter, r *http.Request) bool {
		if strings.Contains(r.URL.Path, "/market-calendar/") && r.URL.Query().Get("date") < "2025-10-27" {
			ticks.Add(1)
		}
		return false
	}
	from := w.f.hitCount()
	out := r1jRun(t, w, r1jD, StageFills)
	got := r1i7Calls(w.f, from, w.f.hitCount())
	x := calendarDayShift("2025-10-26", -60)
	if want := append([]string{"KR " + r1jD}, r1jWalk(w0, "2025-10-26")[:61]...); !slices.Equal(got, want) {
		t.Fatalf("calls (%d) %v, want (%d) — 61 window calls (60 s exactly is still inside)", len(got), got[max(0, len(got)-2):], len(want))
	}
	if in := w.stageInput(t, MarketKR, r1jD, StageFills).Day; in.CalendarCheckedFrom != x {
		t.Errorf("X %s, want %s", in.CalendarCheckedFrom, x)
	}
	reached, _ := daysBetween(x, r1jD) // 창의 봉 가운데 X 이상인 봉 수 = X ~ D 날 수
	if l := r1jLine(60, x, w0, reached+1, 0, "답함", "시간 상한"); !strings.Contains(out, l) {
		t.Errorf("stdout %q lacks %q", out, l)
	}
	from = w.f.hitCount()
	r1jRun(t, w, r1jD, stageSignals)
	if got := r1i7Calls(w.f, from, w.f.hitCount()); len(got) < 3 || got[1] != "KR "+w0 || got[2] != "KR "+x {
		t.Errorf("next run calls %v..., want the window end then the stored X %s", got[:min(3, len(got))], x)
	}
}

// TestR1jWindowStopsAndResumes 는 창 확인이 끊기는 경우마다(429 · 5xx · 달력 비정상 · 직전 영업일 칸 깨짐 · 호출 상한) 단계가 쓰이고(실행 오류 아님)
// X 가 멈춘 자리 · 신호 국면 index_window_unverified · 다음 실행이 그 X 에서 이어 걸음(이미 걸은 날을 다시 부르지 않음) · 두 번에 나눠 끝낸 결과의
// 거래일 목록 · 국면이 한 번에 끝낸 것과 같음을 고정함.
func TestR1jWindowStopsAndResumes(t *testing.T) {
	stopAt := "2025-09-01"
	next := "2025-10-28"
	w0n := r1jW0(next)
	one := r1jWorld(t)
	for _, d := range []string{r1jD, next} {
		r1jRun(t, one, d, StageFills)
		r1jRun(t, one, d, stageSignals)
	}
	oneIn := one.stageInput(t, MarketKR, next, stageSignals).Day
	oneR := r1iStageAccounts(t, one.state, next, stageSignals).Ledger.Progress[MarketKR].Regime
	for _, c := range []struct {
		name string
		fail func(rw http.ResponseWriter)
		stop string
	}{
		{"rate limited", func(rw http.ResponseWriter) { http.Error(rw, "slow", http.StatusTooManyRequests) }, "일시 실패"},
		{"server error", func(rw http.ResponseWriter) { http.Error(rw, "x", http.StatusServiceUnavailable) }, "일시 실패"},
		{"calendar answers another date", func(rw http.ResponseWriter) {
			_, _ = rw.Write([]byte(`{"result":` + runCalendarJSON(MarketKR, "2025-08-29") + `}`))
		}, "달력 비정상"},
		{"previous business day missing", func(rw http.ResponseWriter) {
			_, _ = rw.Write([]byte(`{"result":` + calendarJSON(MarketKR, stopAt, "", "2025-09-02") + `}`))
		}, "달력 비정상"},
		{"previous business day not before", func(rw http.ResponseWriter) {
			_, _ = rw.Write([]byte(`{"result":` + calendarJSON(MarketKR, stopAt, stopAt, "2025-09-02") + `}`))
		}, "달력 비정상"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := r1jWorld(t)
			healed := false
			w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
				if !healed && calendarAt(r, stopAt) {
					c.fail(rw)
					return true
				}
				return false
			}
			out := r1jRun(t, w, r1jD, StageFills)
			if !strings.Contains(out, "· 멈춘 이유 "+c.stop+"\n") || strings.Contains(out, "호출 상한 도달") {
				t.Errorf("stdout %q, want stop %q and no call-cap advice", out, c.stop)
			}
			if x := w.stageInput(t, MarketKR, r1jD, StageFills).Day.CalendarCheckedFrom; x != stopAt {
				t.Errorf("X %s, want the stop point %s", x, stopAt)
			}
			r1jRun(t, w, r1jD, stageSignals) // 다시 물어도 같은 자리에서 멈춤(아직 안 고쳐짐)
			if r := r1iStageAccounts(t, w.state, r1jD, stageSignals).Ledger.Progress[MarketKR].Regime; r.Code != "index_window_unverified" || r1iNewBuys(r1iStageAccounts(t, w.state, r1jD, stageSignals).Ledger) != 0 {
				t.Errorf("interrupted signals regime %+v, want index_window_unverified · no new buy", r)
			}
			healed = true
			from := w.f.hitCount()
			r1jRun(t, w, next, StageFills)
			if got, want := r1i7Calls(w.f, from, w.f.hitCount()), append([]string{"KR " + next}, r1jWalk(w0n, stopAt)...); !slices.Equal(got, want) {
				t.Errorf("resume calls (%d) %v..., want (%d) from %s", len(got), got[:min(4, len(got))], len(want), stopAt)
			}
			r1jRun(t, w, next, stageSignals)
			in := w.stageInput(t, MarketKR, next, stageSignals).Day
			r := r1iStageAccounts(t, w.state, next, stageSignals).Ledger.Progress[MarketKR].Regime
			// X 는 끝낸 날의 창 끝이라 다를 수 있음(한 번에: D 의 W0, 나눠서: 다음 날의 W0) — 둘 다 완료(X ≤ W0)면 국면 · 목록이 같아야 함.
			if !slices.Equal(in.TradingDays, oneIn.TradingDays) || in.CalendarCheckedFrom != w0n || r != oneR {
				t.Errorf("two-run result X %s regime %+v differs from one-shot regime %+v (trading days equal %t)", in.CalendarCheckedFrom, r, oneR, slices.Equal(in.TradingDays, oneIn.TradingDays))
			}
		})
	}
	t.Run("call cap", func(t *testing.T) {
		probe := r1jWorld(t)
		from := probe.f.hitCount()
		out := r1jRun(t, probe, r1jD, StageFills)
		var total int
		if _, err := fmt.Sscanf(out[strings.LastIndex(out, "run: HTTP 시도 "):], "run: HTTP 시도 %d", &total); err != nil {
			t.Fatal(err)
		}
		main := total - (len(r1i7Calls(probe.f, from, probe.f.hitCount())) - 1) // 창 확인 호출(D 달력 밖)을 뺀 본 호출 시도
		w := r1jWorld(t)
		rc, out, errOut := w.runCap(t, atKST(r1jD, 15, 45), fmt.Sprint(main+3), "--market", "KR", "--date", r1jD, "--stage", StageFills)
		if rc != 0 || !strings.Contains(out, "· 멈춘 이유 호출 상한\n") || strings.Contains(out+errOut, "호출 상한 도달") {
			t.Fatalf("rc %d out %q err %q, want the stage written with the window stopped at the cap", rc, out, errOut)
		}
		if x := w.stageInput(t, MarketKR, r1jD, StageFills).Day.CalendarCheckedFrom; x != "2025-10-24" {
			t.Errorf("X %s, want 2025-10-24 (window end + 2 steps within the cap)", x)
		}
	})
}

// TestR1jWindowAuthStopsTheRun 은 창 확인 구간의 인증 실패만 실행 정지(단계 미기록)임을 고정함.
func TestR1jWindowAuthStopsTheRun(t *testing.T) {
	w := r1jWorld(t)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if calendarAt(r, "2025-10-20") {
			http.Error(rw, "no", http.StatusUnauthorized)
			return true
		}
		return false
	}
	w.tokenCode = http.StatusUnauthorized
	rc, out, errOut := w.run(t, atKST(r1jD, 15, 45), "--market", "KR", "--date", r1jD, "--stage", StageFills)
	if rc != 1 || !strings.Contains(errOut, "official API auth failed — stage not written") || strings.Contains(out, "창 확인") {
		t.Errorf("rc %d out %q err %q, want the run stopped on auth", rc, out, errOut)
	}
	if _, err := os.Stat(stagePath(w.state, MarketKR, r1jD, StageFills, "inputs.json")); err == nil {
		t.Error("stage written after an auth failure in the window check")
	}
}

// TestR1jWindowMarketsAreSeparate 는 창 확인이 시장 단위임을 고정함: 한 시장의 창 끝 물음이 답하지 않아도 다른 시장의 호출 · 국면 · 목록은 영향 없음(반대도).
func TestR1jWindowMarketsAreSeparate(t *testing.T) {
	w0 := r1jW0(r1jD)
	for _, bad := range []Market{MarketKR, MarketUS} {
		t.Run("silent "+string(bad), func(t *testing.T) {
			w := r1jWorld(t)
			w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
				if strings.Contains(r.URL.Path, "/market-calendar/"+string(bad)) && r.URL.Query().Get("date") == w0 {
					http.NotFound(rw, r)
					return true
				}
				return false
			}
			k0 := w.f.hitCount()
			r1jRun(t, w, r1jD, StageFills)
			r1jRun(t, w, r1jD, stageSignals)
			u0 := w.f.hitCount()
			r1i7RunUS(t, w, r1jD)
			for _, c := range r1i7Calls(w.f, k0, u0) {
				if !strings.HasPrefix(c, "KR ") {
					t.Errorf("KR run called %s", c)
				}
			}
			for _, c := range r1i7Calls(w.f, u0, w.f.hitCount()) {
				if !strings.HasPrefix(c, "US ") {
					t.Errorf("US run called %s", c)
				}
			}
			for _, m := range []Market{MarketKR, MarketUS} {
				b, err := os.ReadFile(stagePath(w.state, m, r1jD, stageSignals, "accounts.json"))
				if err != nil {
					t.Fatal(err)
				}
				got := strings.Contains(string(b), `"code":"index_window_unverified"`)
				if got != (m == bad) {
					t.Errorf("%s signals unverified %t, want %t", m, got, m == bad)
				}
				x := w.stageInput(t, m, r1jD, stageSignals).Day.CalendarCheckedFrom
				if (x == w0) == (m == bad) {
					t.Errorf("%s X %s (W0 %s)", m, x, w0)
				}
			}
			out, err := Report(w.state, r1jD)
			if err != nil {
				t.Fatal(err)
			}
			if want := string(bad) + " 공식 달력이 창 끝 날짜에 답하지 않음 — 창 확인 미완료 · 새 매수 0\n# a233 "; !strings.HasPrefix(out, want) {
				t.Errorf("report starts %q, want %q", out[:120], want)
			}
		})
	}
}

// TestR1jWindowUSWalksInTheSignalsStage 는 US 한 회차(체결 → 신호)에서 창 확인이 신호 단계(그 실행의 마지막 D 단계)에서 걸음을 고정함 —
// 체결 단계에서 걸으면 호출 상한을 써서 같은 실행의 신호 단계가 미기록이 될 수 있음. 체결 단계 입력은 P1 · 물음 칸 없음.
func TestR1jWindowUSWalksInTheSignalsStage(t *testing.T) {
	w := r1jWorld(t)
	r1i7RunUS(t, w, r1jD)
	f, s := w.stageInput(t, MarketUS, r1jD, StageFills).Day, w.stageInput(t, MarketUS, r1jD, stageSignals).Day
	if f.CalendarCheckedFrom != "2025-10-26" || f.CalendarWindowEnd != "" || s.CalendarCheckedFrom != r1jW0(r1jD) || s.CalendarWindowEnd != "answered" {
		t.Errorf("US fills X %q end %q · signals X %q end %q, want 2025-10-26 · \"\" · %s · answered", f.CalendarCheckedFrom, f.CalendarWindowEnd, s.CalendarCheckedFrom, s.CalendarWindowEnd, r1jW0(r1jD))
	}
}

// TestR1jWindowFillInStagesKeepStoredX 는 메우는 지난 날 단계가 걷지 않고 저장된 X 를 그대로 적고(늘 적음 — 빈 값 없음), 걷기는 D 단계에서만 일어남을 고정함.
// 그리고 verifyState 가 X · 구멍을 첫 단계가 아니라 마지막 단계에서 읽음(단계마다 X 가 다름).
func TestR1jWindowFillInStagesKeepStoredX(t *testing.T) {
	w := r1jWorld(t)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if strings.Contains(r.URL.Path, "/market-calendar/") && r.URL.Query().Get("date") == r1jW0("2025-10-24") {
			http.NotFound(rw, r) // 첫 실행의 창 끝 물음만 답하지 않음 — X 가 P1 에 남음
			return true
		}
		return false
	}
	r1jRun(t, w, "2025-10-24", StageFills)
	r1jRun(t, w, "2025-10-24", stageSignals)
	w.f.fail = nil
	from := w.f.hitCount()
	r1jRun(t, w, r1jD, StageFills) // 10-24 신호 뒤 10-25 · 10-26 을 메우고 10-27 체결
	calls := r1i7Calls(w.f, from, w.f.hitCount())
	if want := append([]string{"KR " + r1jD, "KR 2025-10-26", "KR 2025-10-25"}, r1jWalk(r1jW0(r1jD), "2025-10-23")...); !slices.Equal(calls, want) {
		t.Errorf("calls (%d) %v..., want D · chain · one walk from the stored X 2025-10-23 (%d)", len(calls), calls[:min(5, len(calls))], len(want))
	}
	for _, d := range []string{"2025-10-25", "2025-10-26"} {
		for _, st := range []string{StageFills, stageSignals} {
			in := w.stageInput(t, MarketKR, d, st).Day
			if in.CalendarCheckedFrom != "2025-10-23" || in.CalendarWindowEnd != "" {
				t.Errorf("fill-in %s %s X %q end %q, want the stored 2025-10-23 and no window question", d, st, in.CalendarCheckedFrom, in.CalendarWindowEnd)
			}
		}
	}
	if r := r1iStageAccounts(t, w.state, "2025-10-26", stageSignals).Ledger.Progress[MarketKR].Regime; r.Code != "index_window_unverified" {
		t.Errorf("fill-in signals regime %q, want index_window_unverified (stored X not walked)", r.Code)
	}
	vs, _, err := verifyState(w.state, nil)
	if err != nil {
		t.Fatalf("verify after the window fields: %v", err)
	}
	if first := w.stageInput(t, MarketKR, "2025-10-24", StageFills).Day.CalendarCheckedFrom; vs[MarketKR].x != r1jW0(r1jD) || first == vs[MarketKR].x {
		t.Errorf("verified X %q (first stage %q), want the last stage's %s", vs[MarketKR].x, first, r1jW0(r1jD))
	}
}

// r1jDayInputLits 는 Go 소스에서 원소가 있는 DayInput 합성 리터럴 자리(함수 이름)를 셈.
func r1jDayInputLits(t *testing.T, fset *token.FileSet, f *ast.File) []string {
	t.Helper()
	var out []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			if cl, ok := n.(*ast.CompositeLit); ok {
				if id, ok := cl.Type.(*ast.Ident); ok && id.Name == "DayInput" && len(cl.Elts) > 0 {
					out = append(out, fset.Position(cl.Pos()).Filename+":"+fn.Name.Name)
				}
			}
			return true
		})
	}
	return out
}

// TestR1jDayInputBuiltInOnePlace 는 비시험 코드에서 단계 입력(DayInput — 원소 있는 리터럴)을 만드는 자리가 공급자 supply · self-test 의 합성 공급자 · 백테스트의 dayInput 셋뿐임을 고정함
// (빈 X = 검사 안 함이 생산 경로에서 생기지 않게 — 공급자 자리는 windowStage 로 X 를 늘 적고, self-test 자리는 임시 폴더에만 쓰며 X 를 리터럴에 적음:
// TestSelfTestSupplyWritesWindowStart 가 그 값을 잼. 백테스트 자리는 달력을 받지 않아 X 를 비우지만(D10 147) 실시간 상태 days/ 에 쓰지 않음 —
// 백테스트 선언이 verify · report · run 에서 닿지 않음은 TestBacktestReachOffline 이 잼). 양성 대조: 둘째 자리를 심은 소스는 2.
func TestR1jDayInputBuiltInOnePlace(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var sites []string
	for _, p := range files {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		sites = append(sites, r1jDayInputLits(t, fset, f)...)
	}
	if !slices.Equal(sites, []string{"backtest.go:dayInput", "selftest.go:supply", "supply_official.go:supply"}) {
		t.Errorf("DayInput built at %v, want only backtest.go:dayInput, selftest.go:supply and supply_official.go:supply", sites)
	}
	planted, err := parser.ParseFile(fset, "planted.go", "package main\nfunc a() { _ = DayInput{Market: \"KR\"} }\nfunc b() { _ = DayInput{}; _ = DayInput{Date: \"x\"} }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := r1jDayInputLits(t, fset, planted); len(got) != 2 {
		t.Errorf("positive control found %v, want 2 sites", got)
	}
}

// TestR1jWindowCallLeavesNoLatch 는 창 확인 호출이 일시 실패 걸쇠를 남기지 않고(calendarUnlatched), 본 달력 호출(Calendar)의 걸쇠 동작은 그대로임을 고정함.
func TestR1jWindowCallLeavesNoLatch(t *testing.T) {
	w := r1jWorld(t)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if calendarAt(r, "2025-09-01") {
			http.Error(rw, "x", http.StatusServiceUnavailable)
			return true
		}
		return false
	}
	a, _ := officialTestAdapter(t, w.f, 1000)
	if res, err := a.calendarUnlatched(t.Context(), "KR", "2025-09-01"); err != nil || res.Reason != "official_server" || a.Transient() != "" {
		t.Errorf("unlatched: %+v %v transient %q, want official_server and no latch", res, err, a.Transient())
	}
	if res, err := a.Calendar(t.Context(), "KR", "2025-09-01"); err != nil || res.Reason != "official_server" || a.Transient() != "official_server" {
		t.Errorf("main Calendar: %+v %v transient %q, want the latch as before", res, err, a.Transient())
	}
	b, _ := officialTestAdapter(t, w.f, 1000)
	b.transient = "official_rate_limited"
	if _, err := b.calendarUnlatched(t.Context(), "KR", "2025-10-24"); err != nil || b.Transient() != "official_rate_limited" {
		t.Errorf("unlatched kept transient %q, want the earlier latch untouched", b.Transient())
	}
}

// TestR1jWindowLeavesTheRunAdapterUnlatched 는 공급자 경로(supply → 창 확인)의 일시 실패가 그 실행의 어댑터에 걸쇠를 남기지 않음을 고정함 —
// 걸쇠가 남으면 같은 실행의 뒤 단계가 「stage not written」 이 됨(브리프 4번). 대조: 같은 어댑터의 본 달력 호출은 걸쇠를 검.
func TestR1jWindowLeavesTheRunAdapterUnlatched(t *testing.T) {
	w := r1jWorld(t)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if calendarAt(r, "2025-10-20") {
			http.Error(rw, "slow", http.StatusTooManyRequests)
			return true
		}
		return false
	}
	a, _ := officialTestAdapter(t, w.f, 5000)
	s, err := newOfficialSupplier(t.Context(), a, lateRec(r1jD), MarketKR, w.state, r1jD, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	in, err := s.supply(NewLedger(), r1jD, StageFills)
	if err != nil {
		t.Fatalf("supply: %v — a window-check failure must not drop the stage", err)
	}
	if in.Day.CalendarCheckedFrom != "2025-10-20" || s.win.stop != "일시 실패" || a.Transient() != "" {
		t.Errorf("X %q stop %q transient %q, want 2025-10-20 · 일시 실패 · no latch", in.Day.CalendarCheckedFrom, s.win.stop, a.Transient())
	}
	if _, err := a.Calendar(t.Context(), "KR", "2025-10-20"); err != nil || a.Transient() != "official_rate_limited" {
		t.Errorf("main Calendar transient %q err %v, want the latch (control)", a.Transient(), err)
	}
}

// TestR1jStartWindowCheck 는 창 확인의 시작점을 고정함: 상태 없음 → D 의 직전 영업일 P1, 마지막 단계에 X 가 있으면 그 X(첫 단계가 아님),
// 마지막 단계의 X 가 빈 값(이 칸 전 상태)이면 마지막으로 쓴 날 L. 구멍은 마지막 단계 것을 복사(공유하지 않음).
func TestR1jStartWindowCheck(t *testing.T) {
	refs := []stageRef{{day: "2025-10-20", stage: StageFills}, {day: "2025-10-24", stage: stageSignals}}
	gaps := []string{"2025-06-02"}
	for _, c := range []struct {
		name string
		prev verifiedMarket
		want string
	}{
		{"no state", verifiedMarket{}, "2025-10-26"},
		{"stored X", verifiedMarket{refs: refs, x: "2025-04-11", gaps: gaps}, "2025-04-11"},
		{"stored X empty → L", verifiedMarket{refs: refs, gaps: gaps}, "2025-10-24"},
	} {
		w := startWindowCheck(c.prev, "2025-10-26")
		if w.x != c.want || !slices.Equal(w.gaps, c.prev.gaps) {
			t.Errorf("%s: x %q gaps %v, want %q · %v", c.name, w.x, w.gaps, c.want, c.prev.gaps)
		}
		if len(w.gaps) > 0 {
			w.gaps[0] = "changed"
			if gaps[0] != "2025-06-02" {
				t.Errorf("%s: gaps shared with the verified result", c.name)
			}
		}
	}
}

// TestR1jWindowStopsOnBrokenSession 은 걷는 도중 한 날의 달력이 상태 OK 인데 정규장 시작 시각에 초가 붙어 깨져 있으면(officialToSession 이 nil)
// 「달력 비정상」 으로 멈추고 X 가 그 날에서 더 내려가지 않으며, 단계는 쓰이고(실행 오류 아님) 신호 국면은 index_window_unverified 임을 고정함.
// r1j2 — Manager 독립 변이 Q02(walkWindow 조건의 「officialToSession(s.m, res.Day) == nil ||」 삭제)가 생존한 자리.
func TestR1jWindowStopsOnBrokenSession(t *testing.T) {
	stopAt := "2025-09-01"
	broken := strings.Replace(calendarJSON(MarketKR, stopAt, calendarDayShift(stopAt, -1), calendarDayShift(stopAt, 1)), "T09:00:00+09:00", "T09:00:30+09:00", 1)
	if !strings.Contains(broken, stopAt+"T09:00:30+09:00") {
		t.Fatalf("fixture did not break the session start: %s", broken)
	}
	w := r1jWorld(t)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if calendarAt(r, stopAt) {
			_, _ = rw.Write([]byte(`{"result":` + broken + `}`))
			return true
		}
		return false
	}
	out := r1jRun(t, w, r1jD, StageFills) // rc 0 이 아니면 r1jRun 이 시험을 실패시킴(단계가 쓰이고 실행 오류 아님)
	if !strings.Contains(out, "· 멈춘 이유 달력 비정상\n") {
		t.Errorf("stdout %q, want the window stopped with 달력 비정상", out)
	}
	if x := w.stageInput(t, MarketKR, r1jD, StageFills).Day.CalendarCheckedFrom; x != stopAt {
		t.Errorf("calendar_checked_from %s, want %s (no step past the broken day)", x, stopAt)
	}
	r1jRun(t, w, r1jD, stageSignals)
	if x := w.stageInput(t, MarketKR, r1jD, stageSignals).Day.CalendarCheckedFrom; x != stopAt {
		t.Errorf("signals calendar_checked_from %s, want %s", x, stopAt)
	}
	if r := r1iStageAccounts(t, w.state, r1jD, stageSignals).Ledger.Progress[MarketKR].Regime; r.Code != ReasonIndexWindowUnverified {
		t.Errorf("signals regime %+v, want index_window_unverified", r)
	}
}

// TestR1jWindowChainSkipsW0 는 달력 사슬이 창 끝 W0 을 건너뛰어(W0 바로 다음 날의 직전 영업일이 W0 보다 이른 날) 걷기의 마지막 걸음이
// 창 밖(W0 미만) · 봉 없는 날에 내려앉아도 그 날을 구멍으로 적지 않음을 고정함 — 그 실행의 calendar_window_gaps 에 W0 미만 날짜 없음 ·
// 진행 줄 「구멍 0」(창 안 구멍 수) · 걷기는 완료(X ≤ W0). W0 앞 날 봉은 창 밖이라 W0 · 국면은 그대로.
// r1j2 — Manager 독립 변이 Q17(walkWindow 의 「p > w0 &&」 삭제)이 생존한 자리.
func TestR1jWindowChainSkipsW0(t *testing.T) {
	before := calendarDayShift(r1jW0(r1jD), -1) // W0 바로 앞 날 — 이 날 봉을 뺌(창 밖)
	w0 := r1jW0(r1jD, before)
	if w0 != r1jW0(r1jD) {
		t.Fatalf("dropping %s moved W0 %s → %s — the fixture must stay outside the window", before, r1jW0(r1jD), w0)
	}
	after := calendarDayShift(w0, 1)
	w := r1jWorld(t, before)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if calendarAt(r, after) { // 사슬이 W0 을 건너뜀: W0 다음 날의 직전 영업일 = W0 앞 날(봉 없음)
			_, _ = rw.Write([]byte(`{"result":` + calendarJSON(MarketKR, after, before, calendarDayShift(after, 1)) + `}`))
			return true
		}
		return false
	}
	out := r1jRun(t, w, r1jD, StageFills)
	in := w.stageInput(t, MarketKR, r1jD, StageFills).Day
	for _, g := range in.CalendarWindowGaps {
		if g < w0 {
			t.Errorf("calendar_window_gaps %v holds %s before W0 %s", in.CalendarWindowGaps, g, w0)
		}
	}
	if in.CalendarCheckedFrom != before || windowUnverified(in.CalendarCheckedFrom, w0) {
		t.Errorf("calendar_checked_from %s, want %s (≤ W0 %s — walk done)", in.CalendarCheckedFrom, before, w0)
	}
	steps, _ := daysBetween(w0, "2025-10-26")
	if l := r1jLine(steps, before, w0, 200, 0, "답함", "완료"); !strings.Contains(out, l) {
		t.Errorf("stdout %q lacks %q", out, l)
	}
}
