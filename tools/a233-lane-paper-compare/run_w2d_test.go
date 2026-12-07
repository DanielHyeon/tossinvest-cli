package main

// run_w2d_test.go 는 W2d(design 「D12 추가 4」, tasks 3.19)의 run stdout 줄을 고정함:
//   - 메우기 결측은 신호 단계마다 한 줄 `run: 공시 원문 없음(메우기) N종목(<시장> <날짜>): <종목 …>` — 0 이면 줄 없음(「공시 HTTP 시도 0」 한 줄에 묻히지 않게).
//   - review §29 생존 변이 S3: 「공시 갱신 못 함」 줄은 밀린 종목 전부를 실음(둘 이상).
// 실호출 0 — 공식 API 는 로컬 fixture, 공시는 discMem.

import (
	"strings"
	"testing"
)

// krBothPassWorld 는 laneARunWorld 에서 000030 도 가격 통과로 바꾼 세계임(000010 · 000030 둘 다 공시를 받는 후보).
func krBothPassWorld(t *testing.T) (*runWorld, string) {
	t.Helper()
	w, day, _ := laneARunWorld(t)
	all := daysEnding(t, day, 260)
	w.f.series[officialStockKey("000030", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, laneAPullback(260))))
	return w, day
}

// TestRunStdoutListsEverySymbolPerStage 는 두 종목이 같은 사유로 결측일 때 stdout 줄이 종목 전부 · 건수를 싣는지 고정함:
//   - 상한 1(corpCode 하나로 다 씀) → 「공시 갱신 못 함 2종목」(S3), 메우기 줄 없음. 종목 순서는 기록(후보 순위) 순 — 이 세계는 000030 이 앞.
//   - 다음 날 아침 늦은 신호(메우기, 그날 원문 없음) → 「공시 원문 없음(메우기) 2종목」, 갱신 못 함 줄 없음.
func TestRunStdoutListsEverySymbolPerStage(t *testing.T) {
	for _, c := range []struct {
		name, cap string
		hh        int
		next      bool
		want, not string
	}{
		{"limit", "1", 20, false, "run: 공시 갱신 못 함 2종목(KR 2026-11-16): 000030 000010\n", "공시 원문 없음"},
		{"backfill", "2000", 7, true, "run: 공시 원문 없음(메우기) 2종목(KR 2026-11-16): 000030 000010\n", "공시 갱신 못 함"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, day := krBothPassWorld(t)
			if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
				t.Fatalf("fills rc %d %s", rc, errOut)
			}
			w.discCap = c.cap
			at := atKST(day, c.hh, 30)
			if c.next {
				at = atKST("2026-11-17", c.hh, 0)
			}
			rc, out, errOut := w.run(t, at, "--market", "KR", "--date", day, "--stage", "signals")
			if rc != 0 {
				t.Fatalf("signals rc %d err %q", rc, errOut)
			}
			if !strings.Contains(out, c.want) || strings.Contains(out, c.not) {
				t.Errorf("stdout %q, want %q and no %q line", out, c.want, c.not)
			}
		})
	}
}
