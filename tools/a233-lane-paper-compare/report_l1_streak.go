package main

// report_l1_streak.go 는 레인 A 논리 손절 절(report_l1.go)의 L1r 계산임(tasks 3.36 — 사람 결정 D10 115 확인 거리 둘).
// 리포트 글만 만듦: 판정 · 주문 · 원장 · 신호 기록을 읽기만 하고 바꾸지 않음. 리포트 경로라 네트워크 · 공식 클라이언트를 import 하지 않음(offline_reach_test).

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
)

// l1rRun 은 같은 종목이 거래일 달력에서 붙어 막힌 구간 하나임(start ~ end, n 거래일).
type l1rRun struct {
	sym, start, end string
	n               int
}

// l1rBlocked 는 시장 하나 · 막힘 기준 하나((가) 또는 (나))의 갈래 수와 연속 구간임.
// 갈래: 판정 불가(그 단계 기록 결측에 refresh_deferred 없음) · 수집 미룸(있음) · 기록 없음(신호 표지는 있는데 그 단계 기록에 종목 줄 없음) — 셋의 합 = 그 기준의 건수.
type l1rBlocked struct {
	unjudged, deferred, norec int
	open                      map[string]*l1rRun // 종목마다 마지막 구간
	runs                      []*l1rRun
}

// add 는 day 에 막힌 후보 하나를 셈. prev = 그 단계 입력의 거래일 목록에서 day 바로 앞 거래일(prevTradingDay — 단계 계산이 직전 단계를 확인하는 것과 같은 목록).
// 그 종목의 마지막 구간이 prev 에서 끝났을 때만 이음: 사이에 신호 단계가 없는 거래일 · L1 전 기록 단계(표지 꺼짐 — 호출자가 넘기지 않음)가 있으면 끊김(못 본 날을 막힌 날로 세지 않음).
func (a *l1rBlocked) add(sym, day, prev string, rec LaneALogicRecord, ok bool) {
	switch {
	case !ok:
		a.norec++
	case slices.Contains(rec.Missing, disclosureGapDeferred):
		a.deferred++
	default:
		// 메우기 「원문 없음」 사유도 여기(판정 불가)로 셈 — 사람 원문이 이름 붙인 수집 실패는 refresh_deferred 하나뿐(D10 115 (다), 수집 쪽으로 옮길지 사람 확인 대기).
		a.unjudged++
	}
	if a.open == nil {
		a.open = map[string]*l1rRun{}
	}
	if r := a.open[sym]; r != nil && prev != "" && r.end == prev {
		r.end, r.n = day, r.n+1
		return
	}
	r := &l1rRun{sym: sym, start: day, end: day, n: 1}
	a.open[sym] = r
	a.runs = append(a.runs, r)
}

// splitNote 는 (나) 줄 끝 괄호임 — 기록 없음은 0 이 아닐 때만.
func (a *l1rBlocked) splitNote() string {
	s := fmt.Sprintf("건수 가름 — 판정 불가 %d · 수집 미룸 %d", a.unjudged, a.deferred)
	if a.norec > 0 {
		s += fmt.Sprintf(" · 기록 없음 %d", a.norec)
	}
	return "(" + s + ")"
}

// streak 은 연속 구간 요약임: 구간 수 · 종목 수 · 최대 N거래일(그 구간의 종목 · 시작일 ~ 끝일) · 평균 N거래일.
// 최대 동률은 (종목, 시작일) 정렬의 첫째(결정적). 평균 = 구간 길이의 산술 평균을 big.Rat 으로 계산해 FloatString(2) —
// 소수 둘째 자리로 반올림하고 정확히 반이면 0 에서 먼 쪽(math/big 규칙). 구간 0 이면 최대 · 평균을 0 으로 적지 않고 「해당 없음」.
func (a *l1rBlocked) streak() string {
	if len(a.runs) == 0 {
		return "구간 0개 — 최대 · 평균 해당 없음"
	}
	runs := slices.Clone(a.runs)
	slices.SortStableFunc(runs, func(x, y *l1rRun) int { return cmp.Or(cmp.Compare(x.sym, y.sym), cmp.Compare(x.start, y.start)) })
	syms := map[string]bool{}
	best, total := runs[0], 0
	for _, r := range runs {
		syms[r.sym] = true
		total += r.n
		if r.n > best.n {
			best = r
		}
	}
	avg := big.NewRat(int64(total), int64(len(runs))).FloatString(2)
	return fmt.Sprintf("구간 %d개 · %d종목 · 최대 %d거래일(%s %s~%s) · 평균 %s거래일", len(runs), len(syms), best.n, best.sym, best.start, best.end, avg)
}
