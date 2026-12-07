package main

// assemble_us.go 는 US 레인 A 후보의 실적 구간(design D5 · D12 추가 「US 실적 구간과 미래 거래일」)과 Form 4 기록(「Form 4 는 기록만」)임.
// 둘 다 가격 선판정을 통과한 후보만 봄(D10 70 ③ · D10 71). 판정 입력은 CandidateA.USEarningsWindow 하나이고 Form 4 는 기록만.

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// usFutureDays 는 실적 구간 판정에 붙이는 미래 거래일 수임(design 「미래 거래일 7개」 = 넷째 미래 거래일 + 뒤쪽 3거래일).
const usFutureDays = 2*earnWindowTradingDays + 1

// US 실적 구간 판정의 까닭(LaneAScore.USEarnings). 매수 안 함 둘은 earnings.go 의 EarnNotHeldWindow · EarnReasonPriorYearMissing.
const (
	usEarnOutside           = "outside_window"              // 지나지 않은 추정 구간이 모두 b(매수일) 밖 → false
	usEarnFutureUnconfirmed = "future_calendar_unconfirmed" // 미래 거래일이 모자라 구간을 못 정함 → nil(보류)
	usEarnCoverage          = "submissions_coverage"        // submissions recent 가 필요한 기간을 못 덮음 → nil(보류)
	usEarnTradingDays       = "trading_days_short"          // 방어용 — 거래일 목록이 D 로 끝나지 않거나 3개 미만
)

// usFuture 는 단계마다 미래 거래일을 한 번만 받음(가격 통과 US 후보가 처음 필요로 할 때 — 통과 0 이면 달력 호출 0).
type usFuture struct {
	ds   *discSession
	day  string
	done bool
	days []string
}

func (f *usFuture) get() ([]string, error) {
	if !f.done {
		f.done = true
		if f.ds.future != nil { // nil = 공급자 없음(시험 세션) → 미래 거래일 미확인
			d, err := f.ds.future(f.day)
			if err != nil {
				return nil, err
			}
			f.days = d
		}
	}
	return f.days, nil
}

// usLaneARecords 는 US 가격 통과 후보 하나의 실적 구간(후보 필드 + 기록)과 Form 4 기록을 붙임.
// submissions 가 없으면(CIK 없음 · 결정적 실패) 실적 구간 nil · Form 4 확인 불가(같은 사유). 일시 실패는 오류(단계 미기록).
func usLaneARecords(ctx context.Context, ds *discSession, in *StageInput, rec *LaneAScore, cand *CandidateA, cik int, sub EdgarSubmissions, subWhy string, fut *usFuture) error {
	if subWhy != "" {
		rec.USEarnings = subWhy
		in.Form4 = append(in.Form4, Form4Result{Symbol: cand.Symbol, Status: Form4StatusUnavailable, Reason: subWhy})
		return nil
	}
	future, err := fut.get()
	if err != nil {
		return err
	}
	w, recs, why := usEarnings(cand.Symbol, sub, in.Day.Date, in.Day.TradingDays, future)
	cand.USEarningsWindow, rec.USEarnings = w, why
	in.Earnings = append(in.Earnings, recs...)
	f4, err := ds.edgarForm4(ctx, cand.Symbol, cik, sub, in.Day.Date)
	if err != nil {
		return err
	}
	in.Form4 = append(in.Form4, f4)
	return nil
}

// usEst 는 추정일 하나임(from = 그 추정의 근거 8-K 접수일).
type usEst struct{ from, date string }

// usEarnings 는 매수일 b(= future[0], D 다음 거래일)가 실적 추정 구간 안인지 판정함(design D12 추가). 돌려주는 값: 후보 필드 · 기록 · 까닭.
//   - 추정일 = Item 2.02 8-K(판정일 이하 접수) 각각의 접수일 + 1년. 추정일 < p3(D 포함 셋째 앞 거래일)이면 구간 끝이 D 이하라 지난 구간.
//   - 지나지 않은 추정일: 넷째 미래 거래일보다 뒤면 구간 밖(정확), 아니면 D 까지 거래일 + 미래 거래일로 EarnEstimate 가 구간을 계산 — 못 하면 미확인.
//   - 하나라도 구간 안 → true, 아니고 미확인이 있으면 nil, 지나지 않은 추정일이 없으면 「직전 연도 8-K 없음」 true(보류), 그 밖 false.
//   - submissions recent 가 p3 − 1년 뒤부터만 덮으면 그 앞 8-K 의 추정일이 빠질 수 있어 확인 불가 nil.
func usEarnings(sym string, sub EdgarSubmissions, day string, tradingDays, future []string) (*bool, []EarnRecord, string) {
	n := len(tradingDays)
	if n < earnWindowTradingDays || tradingDays[n-1] != day {
		return nil, nil, usEarnTradingDays // 방어용, 도달 경로 없음 — 공급자 · 시험 입력은 D 로 끝나는 260 거래일
	}
	p3 := tradingDays[n-earnWindowTradingDays]
	if sub.CoveredFrom != "" {
		cf, err := valParseDay("covered from", sub.CoveredFrom)
		// 덮지 못한 마지막 날(CoveredFrom − 1일)의 8-K 추정일이 p3 이상이면 지나지 않은 추정일이 빠졌을 수 있음.
		if err != nil || cf.AddDate(0, 0, -1).AddDate(1, 0, 0).Format("2006-01-02") >= p3 {
			return nil, nil, usEarnCoverage
		}
	}
	var filed []string // 판정일 이하 접수 실적 8-K 접수일(오름차순, 중복 없음)
	for _, f := range edgarEarnings8K(sub) {
		if officialValidDate(f.FilingDate) && f.FilingDate <= day {
			filed = append(filed, f.FilingDate)
		}
	}
	slices.Sort(filed)
	filed = slices.Compact(filed)
	var passed, unpassed []usEst
	for _, f := range filed {
		e := usEst{from: f, date: usAddYear(f)}
		if e.date < p3 {
			passed = append(passed, e)
		} else {
			unpassed = append(unpassed, e)
		}
	}
	all := append(slices.Clone(tradingDays), future...)
	var recs []EarnRecord
	// 기록 1: 구간을 계산할 수 있는 지난 추정 중 가장 최근 것.
	for i := len(passed) - 1; i >= 0; i-- {
		if r, err := usEarnRecord(sym, passed[i], filed, all); err == nil {
			recs = append(recs, r)
			break
		}
	}
	inWindow, unknown := false, false
	var first *EarnRecord // 기록 2: 구간을 계산할 수 있는 지나지 않은 추정 중 가장 이른 것
	for _, e := range unpassed {
		if len(future) > earnWindowTradingDays && e.date > future[earnWindowTradingDays] {
			continue // 넷째 미래 거래일 뒤 — 구간 시작이 b 보다 뒤(design 「정확한 판정」)
		}
		r, err := usEarnRecord(sym, e, filed, all)
		if err != nil || len(future) == 0 {
			unknown = true // 미래 거래일이 모자라 구간 끝을 못 정함(len(future) == 0 은 방어용 — 그때는 usEarnRecord 가 이미 실패하고, future[0] 색인을 막음)
			continue
		}
		if first == nil {
			first = &r
		}
		why, err := EarnNotHeldReason(r, future[0])
		if err != nil {
			unknown = true // 방어용, 도달 경로 없음 — EarnEstimate 가 만든 ok 기록 · 검사한 날짜
			continue
		}
		inWindow = inWindow || why == EarnNotHeldWindow
	}
	if first != nil {
		recs = append(recs, *first)
	}
	switch {
	case inWindow:
		return bPtrUS(true), recs, EarnNotHeldWindow
	case unknown:
		return nil, recs, usEarnFutureUnconfirmed
	case len(unpassed) == 0:
		// 보류 기록은 EarnEstimate 의 hold 모양 그대로(분기 이름표는 단계 날짜의 달력 분기 — 구현자 해석).
		if r, err := EarnEstimate(EarnInput{Symbol: sym, Quarter: usQuarterLabel(day), TradingDays: all}); err == nil {
			recs = append(recs, r)
		}
		return bPtrUS(true), recs, EarnReasonPriorYearMissing
	}
	return bPtrUS(false), recs, usEarnOutside
}

func bPtrUS(v bool) *bool { return &v }

// usAddYear 는 접수일 + 1년임(EarnEstimate 와 같은 AddDate — 2월 29일은 3월 1일). 입력은 officialValidDate 를 거친 날짜.
func usAddYear(d string) string {
	t, _ := time.Parse("2006-01-02", d)
	return t.AddDate(1, 0, 0).Format("2006-01-02")
}

// usQuarterLabel 은 날짜의 달력 분기 이름표(「2026Q4」)임.
func usQuarterLabel(d string) string {
	t, _ := time.Parse("2006-01-02", d)
	return fmt.Sprintf("%dQ%d", t.Year(), (int(t.Month())-1)/3+1)
}

// usDayDist 는 두 날짜 사이 일수(절댓값)임.
func usDayDist(a, b string) int {
	ta, _ := time.Parse("2006-01-02", a)
	tb, _ := time.Parse("2006-01-02", b)
	d := int(ta.Sub(tb).Hours() / 24)
	if d < 0 {
		return -d
	}
	return d
}

// usEarnRecord 는 추정 e 의 구간 기록임. 실제 접수일: 각 8-K G 를 G 보다 앞선 8-K 들의 추정일 중 가장 가까운 것에 짝짓고(같은 거리면 이른 추정일 —
// design 「Manager 해석」), e 에 짝지어진 G 중 e 에 가장 가까운 것(같으면 이른 것)을 씀. 거래일 목록이 구간 양끝에 못 닿으면 EarnEstimate 오류 그대로.
func usEarnRecord(sym string, e usEst, filed, all []string) (EarnRecord, error) {
	var actual *string
	best := 0
	for _, g := range filed {
		near, nd := "", 0
		for _, f := range filed {
			if f >= g {
				break
			}
			if est := usAddYear(f); near == "" || usDayDist(g, est) < nd {
				near, nd = est, usDayDist(g, est)
			}
		}
		if near != e.date {
			continue
		}
		if actual == nil || nd < best {
			a := g
			actual, best = &a, nd
		}
	}
	from := e.from
	return EarnEstimate(EarnInput{Symbol: sym, Quarter: usQuarterLabel(e.date), PriorYearFilingDate: &from, ActualFilingDate: actual, TradingDays: all})
}
