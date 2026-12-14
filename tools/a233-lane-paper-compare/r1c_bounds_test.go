package main

// r1c_bounds_test.go 는 로트 C(사람 회신 2026-12-15 D10 121 — 「R1m 11개와 R1 1부 열 자리의 아래 방향은 로트 C 로」)의 시험임.
// R1m 선언을 한 칸 내린 변이(Manager 실측 — 거울 시험 셋만 죽고 행동 시험은 못 잡음) 중 봉 창이 아닌 다섯 자리(주봉 · 월봉 창 · 상승여력 내림 단위 ·
// 중립 경고 분모 · 레그 상한)를 여기서, 일봉 이평 창 일곱은 r1m2b2_boundary_test.go 의 표 boundaryRows 줄로 고정함(판정 함수 · 도우미는 이 파일).
// 기대값은 손으로 셈(코드에서 읽어 비교하지 않음) — 셈은 시험마다 머리 주석에 적음. 날짜 · 가격 · 종목 기호는 전부 지어낸 값임.

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"
)

// r1cItem7Of 는 항목 7 판정을 글자로 돌려줌(boundaryRows 의 항목 7 역배열 줄이 씀 — 오류는 글자에 실음).
func r1cItem7Of(t *testing.T, s []dayBar) string {
	score, inverse, _, err := laneAItem7(s)
	if err != nil {
		return "error: " + err.Error()
	}
	return fmt.Sprintf("score %d inverse %v", score, inverse)
}

// r1cHeldOrders 는 s 의 종가(거래량 전부 1000)로 계좌 A 에 P 포지션 하나(10주, 평단 1000)를 두고 레인 A 신호를 돌린 뒤의 주문 · 사건을 글자로 돌려줌
// (boundaryRows 의 목표 이탈 · 역배열 차수 줄이 씀 — 후보 없음, 신규 진입 0). 주문은 「종목 방향 종류 [qty 수량] [사유] [tranche 차수(매수)]」.
func r1cHeldOrders(t *testing.T, s []dayBar, edit func(*Position)) string {
	specs := make([]dspec, len(s))
	for i, b := range s {
		specs[i] = flatSpec(b.rawClose, "1000")
	}
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P": specs})
	c := ctxFor(t, sc.input(d, nil, nil))
	p := withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: "10", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "10", Target: "1300", Tranche: 1}, 12)
	edit(&p)
	a := NewLedger().Accounts[0]
	a.Positions = []Position{p}
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(c, nil, &log); err != nil {
		return "error: " + err.Error()
	}
	var parts []string
	for _, o := range a.Orders {
		s := fmt.Sprintf("%s %s %s", o.Symbol, o.Side, o.Kind)
		if o.Qty != "" {
			s += " qty " + o.Qty
		}
		if o.Reason != "" {
			s += " " + o.Reason
		}
		if o.Side == SideBuy {
			s += fmt.Sprintf(" tranche %d", o.Tranche)
		}
		parts = append(parts, s)
	}
	return fmt.Sprintf("orders [%s] · events %d", strings.Join(parts, "; "), len(log.Events))
}

// TestR1cItem7WeekMonthInnerEdge 는 항목 7 「모두 위」 의 20주선 · 10개월선 창의 안쪽 끝 기간을 고정함(행 18 — 아래 방향).
// TestR1mItem7WeekMonthWindows 는 창 바로 바깥 기간에만 값을 둬 창이 한 칸 늘면 잡지만 줄면 못 잡았음(R1m2-A 의 「주만 아래」 · 「월만 아래」 도
// 안쪽 끝 기간을 빼도 이평이 종가 위에 남아 19주 · 9개월에서 같은 점수). 여기서는 안쪽 끝 기간 하나에만 값을 더해 그 기간이 창에 드는지로 점수가 갈리게 함.
// 바탕: 평일 300봉(2025-01-06 월 ~ 2026-02-27 금) 종가 10000 + i(i = 0 부터, 시가 · 고가 · 저가 = 종가) → 2점(TestR1mItem7WeekMonthWindows 의 no probe).
// 종가만 바꾸고 고가는 그대로 둠(52주 고가 조건을 안 건드림).
//
//	20w: 주 종가 = 금요일 i = 4, 9, …, 299(주마다 5씩). 20주 창 = i 204 ~ 299 → 20주선 10000 + (204 + 299) ÷ 2 = 10251.5 < 마지막 주 종가 10299 → 주 조건 참.
//	     안쪽 끝 주(뒤에서 20째 — 2025-10-17 금, i 204) 종가 +3000 → 20주선 10251.5 + 3000 ÷ 20 = 10401.5 > 10299 → 「모두 위」 아님 → 1점.
//	     19주면 i 209 ~ 299 → 10000 + 254 = 10254 < 10299 → 2점. 그날은 월말이 아니고 20일 창(i 280 ~ 299) 밖.
//	10m: 달 종가 = 월말 평일 i = 104(2025-05-30) · 125 · 148 · 169 · 191 · 214 · 234 · 257 · 279 · 299(2026-02-27). 합 2020 → 10개월선 10202 < 10299 → 월 조건 참.
//	     안쪽 끝 달(뒤에서 10째 — 2025-05, i 104) 월말 종가 +3000 → 10개월선 10202 + 300 = 10502 > 10299 → 1점.
//	     9개월이면 (2020 − 104) ÷ 9 = 212.9 → 10212.9 < 10299 → 2점. 그날은 금요일이라 주 종가이나 20주 창(i 204 ~) 밖, 20일 창 밖.
//
// 두 칸은 서브시험을 나눔(한 창만 고친 변이가 다른 칸 단언에 기대지 않게). 고른 날이 다른 쪽 기간의 마지막 날이면 셈이 섞이므로 먼저 확인함.
func TestR1cItem7WeekMonthInnerEdge(t *testing.T) {
	days := tradingDays(t, "2025-01-06", 300)
	wk := r1mLastOfGroups(t, days, func(tm time.Time) string { y, w := tm.ISOWeek(); return fmt.Sprint(y, w) })
	mo := r1mLastOfGroups(t, days, func(tm time.Time) string { return tm.Format("2006-01") })
	for _, c := range []struct {
		name, date string
		at         int
		other      []int
	}{{"20w", "2025-10-17", wk[len(wk)-20], mo}, {"10m", "2025-05-30", mo[len(mo)-10], nil}} {
		t.Run(c.name, func(t *testing.T) {
			if days[c.at] != c.date {
				t.Fatalf("안쪽 끝 기간의 마지막 날 %s, want %s — 손 셈의 날짜가 어긋남", days[c.at], c.date)
			}
			for _, o := range c.other {
				if o == c.at {
					t.Fatalf("고른 날 %s 가 다른 쪽 기간의 마지막 날 — 셈이 섞임", c.date)
				}
			}
			cl := make([]int64, len(days))
			for i := range cl {
				cl[i] = 10000 + int64(i)
			}
			s := r1mBars(days, cl)
			s[c.at].close = big.NewRat(cl[c.at]+3000, 1)
			if score, inverse, _, err := laneAItem7(s); err != nil || score != 1 || inverse {
				t.Errorf("item7 = %d · inverse %v · err %v, want 1(안쪽 끝 기간이 창에 들어 이평이 종가 위)", score, inverse, err)
			}
		})
	}
}

// TestR1cUpsideFloorUnit 은 레인 B 후보 상승여력 글자의 내림 단위 0.000001(행 36)을 고정함 — 단위 아래 자리가 5 이상인 값을 써서
// 단위를 0.0000005 로 내리면(내린 값이 …5 로 끝나 6자리 표기에서 반올림되어 올라감) 글자가 달라지게 함.
// 픽스처 문서(laneBDocs — 000100)의 정밀식 적정가는 85673(아래 단언으로 전제를 확인), 관측가 30000:
// 상승여력 = (85673 − 30000) ÷ 30000 = 55673/30000 = 1.855766666…
// 0.000001 단위 내림 → 1.855766 → 6자리 「1.855766」. (0.0000005 단위면 1.8557665 → 6자리 표기에서 반올림 「1.855767」.)
func TestR1cUpsideFloorUnit(t *testing.T) {
	ctx := context.Background()
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(laneBDocs(t))}, discTestAt)
	ids, err := ds.dartCorpCodes(ctx, krDay)
	if err != nil {
		t.Fatal(err)
	}
	sl := &laneBSlot{}
	if err := laneBLoad(ctx, ds, ids, DartCBList{}, sl, "000100", krDay); err != nil {
		t.Fatal(err)
	}
	cand := CandidateB{Symbol: "000100"}
	laneBJudge(&cand, sl, krDay, "30000", DartCBList{}, []FinPeer{})
	if len(sl.rec.Valuation) == 0 {
		t.Fatal("정밀식 평가 기록 없음")
	}
	if v := sl.rec.Valuation[0]; v.ValuationModel != ValModelPrecise || v.Status != ValStatusOK || v.FairValueMinor != "85673" || v.Upside != "55673/30000" {
		t.Fatalf("전제: 정밀식 %s %s 적정가 %q 상승여력 %q, want 적정가 85673 · 55673/30000", v.ValuationModel, v.Status, v.FairValueMinor, v.Upside)
	}
	if cand.Upside == nil || *cand.Upside != "1.855766" {
		t.Errorf("CandidateB.Upside %v, want 1.855766(0.000001 단위 내림)", cand.Upside)
	}
}

// TestR1cNeutralWarnDenominator 는 리포트 머리 중립 경고(관측일 중 20일선 아래 · 200일선 위 비율이 3 ÷ 10 「초과」)의 분모 10 을 고정함(행 40 — 아래 방향).
// 판정 = 분모 × n > 분자 × 관측(정수). 관측 30일 중 10일: 10 × 10 = 100 > 3 × 30 = 90 → 경고(33.3%). 분모가 9 면 9 × 10 = 90 > 90 아님 → 경고 없음.
// 9일: 10 × 9 = 90 > 90 아님 → 경고 없음(정확히 30% 는 초과가 아님 — TestReportBelow20Above200Boundary 의 3/10 과 같은 쪽).
func TestR1cNeutralWarnDenominator(t *testing.T) {
	start := "2027-01-04"
	for _, c := range []struct {
		hits  int
		bold  bool
		count string
	}{{10, true, "10일 / 관측 30일 (33.3%)"}, {9, false, "9일 / 관측 30일"}} {
		t.Run(fmt.Sprintf("%d_of_30", c.hits), func(t *testing.T) {
			root := t.TempDir()
			for i := 0; i < 30; i++ {
				d := addDays(t, start, i)
				r := RegimeResult{AsOf: d, Regime: RegimeOffense, CloseSource: dailyCloseSource[MarketKR]}
				if i < c.hits {
					r = RegimeResult{AsOf: d, Regime: RegimeNeutral, Reason: ReasonBelow20Above200, Code: CodeBelow20Above200, CloseSource: dailyCloseSource[MarketKR]}
				}
				writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
				writeSynth(t, root, MarketKR, d, stageSignals, synthStage{regime: &r})
			}
			out, err := Report(root, addDays(t, start, 29))
			if err != nil {
				t.Fatal(err)
			}
			head := out[:strings.Index(out, reportBodyMarker)]
			if got := strings.Contains(head, "**"+reportDominated+"**"); got != c.bold {
				t.Errorf("%d/30: 굵은 경고 %v, want %v\n%s", c.hits, got, c.bold, head)
			}
			if !strings.Contains(head, "KR "+c.count) {
				t.Errorf("%d/30: 머리에 %q 없음\n%s", c.hits, "KR "+c.count, head)
			}
		})
	}
}

// TestR1cMaxLegsThree 는 레인 B 정규 레그 상한 3(maxLegs)이 매수 필드 검사(checkBuyFields)에서 가르는 값을 고정함(R1 1부 R10 — 아래 방향):
// 레그 3 은 받고 4 는 범위 밖. 상한을 2 로 내리면 레그 3 이 범위 밖이 됨(지금까지는 4 거절만 재서 2 로 줄여도 통과했음). B · B-noavg 둘 다.
func TestR1cMaxLegsThree(t *testing.T) {
	for _, id := range []string{AccountB, AccountBNoAvg} {
		if err := checkBuyFields(id, "X", 3, 0); err != nil {
			t.Errorf("%s 레그 3: %v, want 받음", id, err)
		}
		if err := checkBuyFields(id, "X", 4, 0); err == nil || !strings.Contains(err.Error(), "out of range") {
			t.Errorf("%s 레그 4: %v, want out of range", id, err)
		}
	}
}
