package main

// r1d_kind_test.go 는 로트 D ③(외부 리뷰 2번 — 사람 회신 2026-12-15 「2번 — 가. 겹치면 회복으로 본다(재진입 허용)」)의 시험임.
// 같은 날 20일선 위 눌림(종가 > 20일선 · 저가 ≤ 20일선)과 20일선 회복 돌파(전일 종가 ≤ 전일 20일선 · 종가 > 20일선 · 거래량 ≥ 1.5 × 직전 20봉 평균)가
// 둘 다 맞으면 회복으로 기록하고(손절 뒤 재진입 허용) 신호에 「둘 다 맞음」 표지를 남김. 기대값은 손 셈 — 값은 전부 지어낸 값임.

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
)

// r1dReviewerBars 는 리뷰어가 든 꼴임: 직전 20봉 종가가 100 열아홉 개와 마지막 99(거래량 100), 당일 종가 101 · 저가 99 · 거래량 200 — 21봉.
//
//	당일 20일선 = (100 × 18 + 99 + 101) ÷ 20 = 2000 ÷ 20 = 100 → 종가 101 > 100 · 저가 99 ≤ 100 → 눌림 맞음.
//	전일 20일선 = (100 × 19 + 99) ÷ 20 = 1999 ÷ 20 = 99.95 ≥ 전일 종가 99 · 당일 종가 101 > 당일 20일선 100 → 위로 돌파.
//	직전 20봉 평균 거래량 100 × 1.5 = 150 ≤ 200 → 거래량 맞음 → 회복 돌파도 맞음.
func r1dReviewerBars(t *testing.T) []dayBar {
	t.Helper()
	cl := make([]int64, 21)
	for i := range cl {
		cl[i] = 100
	}
	cl[19], cl[20] = 99, 101
	s := r1mBars(tradingDays(t, "2027-03-01", 21), cl)
	for i := range s {
		s[i].vol = big.NewRat(100, 1)
	}
	s[20].low, s[20].vol = big.NewRat(99, 1), big.NewRat(200, 1)
	return s
}

// TestR1dEntryKindOverlapIsRecovery 는 ⓐ 리뷰어 꼴에서 laneAEntryKind = 회복, 표지 참을 고정함.
// 같은 꼴에서 거래량만 149(< 150)면 눌림만(표지 거짓), 저가만 100.5(> 20일선 100)면 회복만(표지 거짓) — 겹친 날 밖은 전과 같음.
func TestR1dEntryKindOverlapIsRecovery(t *testing.T) {
	s := r1dReviewerBars(t)
	if k, err := laneAEntryKind(s); err != nil || k != "recovery" {
		t.Errorf("reviewer shape: laneAEntryKind = %q · %v, want recovery", k, err)
	}
	if k, both, err := laneAEntrySetup(s); err != nil || k != "recovery" || !both {
		t.Errorf("reviewer shape: laneAEntrySetup = %q · %v · %v, want recovery · both", k, both, err)
	}
	pull := r1dReviewerBars(t)
	pull[20].vol = big.NewRat(149, 1)
	if k, both, err := laneAEntrySetup(pull); err != nil || k != "pullback" || both {
		t.Errorf("volume 149: laneAEntrySetup = %q · %v · %v, want pullback only", k, both, err)
	}
	rec := r1dReviewerBars(t)
	rec[20].low = big.NewRat(201, 2)
	if k, both, err := laneAEntrySetup(rec); err != nil || k != "recovery" || both {
		t.Errorf("low 100.5: laneAEntrySetup = %q · %v · %v, want recovery only", k, both, err)
	}
}

// TestR1dEntryKindNoNewError 는 눌림이 맞는 날 돌파 · 거래량을 못 재는 짧은 이력(20봉 — cross · volumeSurge 는 21봉이 있어야 함)이
// 전처럼 눌림 · 오류 없음임을 고정함(새 오류를 만들지 않음). 20봉 종가 100 열아홉 개와 마지막 101 · 저가 99: 20일선 (1900 + 101) ÷ 20 = 100.05 → 눌림.
func TestR1dEntryKindNoNewError(t *testing.T) {
	cl := make([]int64, 20)
	for i := range cl {
		cl[i] = 100
	}
	cl[19] = 101
	s := r1mBars(tradingDays(t, "2027-03-01", 20), cl)
	s[19].low, s[19].vol = big.NewRat(99, 1), big.NewRat(1000, 1)
	if k, both, err := laneAEntrySetup(s); err != nil || k != "pullback" || both {
		t.Errorf("20 bars pullback: laneAEntrySetup = %q · %v · %v, want pullback without error", k, both, err)
	}
}

// r1dBothSpecs 는 recoverySpecs("1500") 의 마지막 날 저가만 1220 으로 내린 260봉임(시가 · 고가 · 종가 · 거래량 그대로).
// 마지막 날 20일선 = (1240 ~ 1249 열 개 합 12445 + 1200 × 9 + 1260) ÷ 20 = 24505 ÷ 20 = 1225.25 → 종가 1260 > 1225.25 · 저가 1220 ≤ 1225.25 → 눌림,
// 그리고 recoverySpecs 그대로 회복 돌파(전일 종가 1200 ≤ 전일 20일선 · 거래량 1500 ≥ 1000 × 1.5) → 둘 다 맞음.
func r1dBothSpecs() []dspec {
	s := recoverySpecs("1500")
	s[259] = dspec{"1236", "1262", "1220", "1260", "1500"}
	return s
}

// TestR1dOverlapReentry 는 ⓑ ⓒ 를 고정함: 손절 2거래일 뒤 겹친 날 신호로 재진입 매수 주문이 실제로 서고(1거래일 뒤면 reentry_wait),
// 눌림만 맞는 날은 2거래일 뒤에도 재진입 거절(지금 그대로). 틀은 TestReentryWait 와 같음.
func TestR1dOverlapReentry(t *testing.T) {
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"BOTH": r1dBothSpecs(), "PULL": laneAPullback(260)})
	idx := len(sc.days) - 3 // laneAScenario 는 신호일 뒤로 2일을 더 만듦
	for _, cs := range []struct {
		name    string
		sym     string
		stopAgo int
		ordered bool
	}{
		{"overlap 1 trading day", "BOTH", 1, false},
		{"overlap 2 trading days", "BOTH", 2, true},
		{"pullback only 2 trading days", "PULL", 2, false},
	} {
		c := ctxFor(t, sc.input(d, []CandidateA{candA(cs.sym)}, nil))
		a := NewLedger().Accounts[0]
		a.Stops = []StopRecord{{Market: MarketKR, Symbol: cs.sym, Date: sc.days[idx-cs.stopAgo]}}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := a.laneASignals(c, evalLaneA(c), &log); err != nil {
			t.Fatal(err)
		}
		waited := len(log.Events) == 1 && log.Events[0].Reason == "reentry_wait"
		ordered := len(a.Orders) == 1 && a.Orders[0].Symbol == cs.sym && a.Orders[0].Side == SideBuy && a.Orders[0].New
		if ordered != cs.ordered || waited == cs.ordered {
			t.Errorf("%s: orders %+v events %+v, want ordered %v", cs.name, a.Orders, log.Events, cs.ordered)
		}
	}
}

// TestR1dOverlapSignalRecord 는 ⓓ 의 신호 기록을 고정함: 겹친 날 신호는 entry recovery · entry_both true 이고 JSON 에 "entry_both":true 가 실림,
// 겹치지 않은 신호(회복만 · 눌림만)는 표지가 없고 JSON 에 그 칸이 아예 없음(신호 바이트가 전과 같음).
func TestR1dOverlapSignalRecord(t *testing.T) {
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"BOTH": r1dBothSpecs(), "REC": recoverySpecs("1500"), "PULL": laneAPullback(260)})
	sigs := evalLaneA(ctxFor(t, sc.input(d, []CandidateA{candA("BOTH"), candA("REC"), candA("PULL")}, nil)))
	for _, c := range []struct {
		sym, entry string
		both       bool
	}{{"BOTH", "recovery", true}, {"REC", "recovery", false}, {"PULL", "pullback", false}} {
		s := sigOf(t, sigs, c.sym)
		raw, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if !s.Pass || s.Entry != c.entry || s.EntryBoth != c.both || strings.Contains(string(raw), `"entry_both":true`) != c.both || (!c.both && strings.Contains(string(raw), "entry_both")) {
			t.Errorf("%s: signal pass %v entry %q both %v json %s, want entry %q both %v", c.sym, s.Pass, s.Entry, s.EntryBoth, raw, c.entry, c.both)
		}
	}
}

// TestR1dReportOverlapLine 은 ⓓ 의 리포트 건수를 고정함: 신호 단계의 레인 A 겹친 날 신호(후보 · 일)를 시장별로 셈 — 회복만 · 눌림만 신호는 세지 않고,
// 0건이어도 줄이 나옴.
func TestR1dReportOverlapLine(t *testing.T) {
	d0 := "2027-01-04"
	d1 := addDays(t, d0, 1)
	root := t.TempDir()
	both := CandidateSignal{Lane: "A", Symbol: "P", Pass: true, Entry: EntryRecovery, EntryBoth: true}
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{sigs: []CandidateSignal{both,
		{Lane: "A", Symbol: "Q", Pass: true, Entry: EntryRecovery}, {Lane: "A", Symbol: "R", Pass: true, Entry: EntryPullback}}})
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{sigs: []CandidateSignal{both, {Lane: "A", Symbol: "S", Reason: "total_below_8", Entry: EntryRecovery, EntryBoth: true}}})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	nr := "US " + reportNoRecord
	if w := "- 레인 A 진입 눌림 · 회복이 같은 날 겹친 신호(회복으로 기록함 — 손절 뒤 재진입 허용): KR 3건 · " + nr + "\n"; !strings.Contains(out, w) {
		t.Errorf("report lacks %q\n%s", w, out)
	}
	root2 := t.TempDir()
	writeSynth(t, root2, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root2, MarketKR, d0, stageSignals, synthStage{})
	out2, err := Report(root2, d0)
	if err != nil {
		t.Fatal(err)
	}
	if w := "- 레인 A 진입 눌림 · 회복이 같은 날 겹친 신호(회복으로 기록함 — 손절 뒤 재진입 허용): KR 0건 · " + nr + "\n"; !strings.Contains(out2, w) {
		t.Errorf("zero-count report lacks %q\n%s", w, out2)
	}
}
