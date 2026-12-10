package main

// t1_pin_test.go 는 시험 전용 로트 T1(tasks 3.32, 사람 D10 108 1번)의 시험임 — 생산 코드는 한 줄도 바꾸지 않고 지금 행동을 못 박음.
// ① 국면 판정 불가 연속 세기는 시장별(review §49 Manager 변이 v8 생존 — 연속 알림 시험이 한 시장만 써서 「시장별로 센다」 가 고정돼 있지 않았음).
// ② 사유 코드 글자 값 "atr_zero"(review §48 Manager 변이 q1 생존 — 시험이 상수 이름으로만 비교해 글자 값이 바뀌어도 전부 통과했음).
// 기대 문구 · 코드는 상수가 아니라 글자 그대로 적음 — 상수와 시험이 같이 바뀌어 통과하는 일을 막기 위함. 종목 기호 · 날짜는 지어낸 값임.

import (
	"strings"
	"testing"
)

// t1StreakHead 는 국면 판정 불가 연속 알림의 머리 줄임(report_v4.go regimeUnjudgedStreakLine 의 지금 문구를 글자 그대로).
const t1StreakHead = "- 국면 판정 불가 연속 3회(데이터 결손 — 시장 · 날짜 · 사유 코드) — **경고**\n"

// t1StreakBlock 은 머리말에서 판정 불가 연속 알림 덩어리(머리 줄 + 그 밑 「  - 」 항목 줄 전부)를 잘라 돌려줌 — 줄이 없으면 "".
// 항목을 덩어리째 비교해야 「다른 시장 줄이 하나 더 붙음」 같은 누수도 잡힘(Contains 로는 덧붙은 줄을 못 봄).
func t1StreakBlock(head string) string {
	i := strings.Index(head, t1StreakHead)
	if i < 0 {
		return ""
	}
	lines := strings.SplitAfter(head[i:], "\n")
	out := lines[0]
	for _, l := range lines[1:] {
		if !strings.HasPrefix(l, "  - ") {
			break
		}
		out += l
	}
	return out
}

// TestT1RegimeUnjudgedStreakPerMarket 는 판정 불가 연속 세기가 시장마다 그 시장의 신호 단계만 이어 셈을 고정함(D10 106 승인 규칙 ·
// D10 108 Manager 읽기 ③): 다른 시장의 날은 세지도 끊지도 않음. 행동 변경 없음 — 지금 코드의 답을 그대로 기대값으로 둠.
// 루프는 KR → US 순서라 v8(run 을 시장 루프 밖에 선언)의 누수는 KR 끝의 줄이 US 로 넘어가는 방향뿐임 — 행 (i) · (iii) 이 그 방향을 겨눔.
func TestT1RegimeUnjudgedStreakPerMarket(t *testing.T) {
	stale := &RegimeResult{Regime: RegimeDefense, Code: ReasonRegimeBarStale}
	short := &RegimeResult{Regime: RegimeDefense, Code: ReasonMA200Unavailable}
	judged := &RegimeResult{Regime: RegimeDefense}
	type st struct {
		m      Market
		day    string
		regime *RegimeResult
	}
	cases := []struct {
		name   string
		stages []st
		want   string // 알림 덩어리 전체("" = 줄 없음)
	}{
		// (i) 합치면 3 · 시장별로는 KR 2 와 US 1 → 알림 없음. KR 마지막 두 신호 단계가 판정 불가로 끝나고 US 첫 신호 단계가 판정 불가, 그 뒤 판정된 날.
		{"(i) KR 2 + US 1 is not a streak", []st{
			{MarketKR, "2027-01-04", judged}, {MarketKR, "2027-01-05", stale}, {MarketKR, "2027-01-06", stale},
			{MarketUS, "2027-01-07", short}, {MarketUS, "2027-01-08", judged},
		}, ""},
		// (ii) 날짜순 KR 2회 → US 1회 → KR 1회. KR 로는 자기 신호 단계 세 개가 이어져 3연속이라 KR 줄 하나, US 는 1회라 줄 없음.
		// US 의 판정 불가일은 KR 줄을 끊지 않음(다른 시장의 날은 세지도 끊지도 않음).
		{"(ii) KR 2, US 1, KR 1 alerts KR only", []st{
			{MarketKR, "2027-01-04", stale}, {MarketKR, "2027-01-05", stale},
			{MarketUS, "2027-01-06", short},
			{MarketKR, "2027-01-07", stale},
		}, t1StreakHead + "  - KR 2027-01-04 · 2027-01-05 · 2027-01-07 · 사유 regime_bar_stale\n"},
		// (iv) (ii) 와 같되 사이에 낀 US 날이 판정된 날 — 다른 시장의 판정된 날도 KR 줄을 끊지 않음(첫 변이 판에서 t05 생존으로 드러난 공백을 닫음).
		{"(iv) a judged US day does not break KR", []st{
			{MarketKR, "2027-01-04", stale}, {MarketKR, "2027-01-05", stale},
			{MarketUS, "2027-01-06", judged},
			{MarketKR, "2027-01-07", stale},
		}, t1StreakHead + "  - KR 2027-01-04 · 2027-01-05 · 2027-01-07 · 사유 regime_bar_stale\n"},
		// (iii) 두 시장이 각자 3연속 → 줄 둘(KR 다음 US), 각 줄은 자기 시장의 날짜 · 사유만 · 「(연속 n회)」 없음.
		{"(iii) both markets alert separately", []st{
			{MarketKR, "2027-01-04", stale}, {MarketKR, "2027-01-05", stale}, {MarketKR, "2027-01-06", stale},
			{MarketUS, "2027-01-04", short}, {MarketUS, "2027-01-05", short}, {MarketUS, "2027-01-06", short},
		}, t1StreakHead +
			"  - KR 2027-01-04 · 2027-01-05 · 2027-01-06 · 사유 regime_bar_stale\n" +
			"  - US 2027-01-04 · 2027-01-05 · 2027-01-06 · 사유 ma200_unavailable\n"},
	}
	for _, cs := range cases {
		root := t.TempDir()
		last := ""
		for _, s := range cs.stages {
			writeSynth(t, root, s.m, s.day, StageFills, synthStage{})
			writeSynth(t, root, s.m, s.day, stageSignals, synthStage{regime: s.regime})
			last = max(last, s.day)
		}
		head, _ := w3cbReport(t, root, last)
		if got := t1StreakBlock(head); got != cs.want {
			t.Errorf("%s: streak block\n%q\nwant\n%q\nhead\n%s", cs.name, got, cs.want, head)
		}
	}
}

// TestT1ATRZeroLiteralInRecord 는 ATR14 가 정확히 0 인 날 원장 기록(events)의 사유 칸 글자가 "atr_zero" 임을 고정함(사람 D10 105 · 106
// 「0에는 atr_zero, 봉 부족에는 atr_unavailable」 · D10 108 「글자 값 고정 시험」). 경로는 레인 B 물타기 금지(averaging_blocked — B 만) +
// 레그 건너뜀(leg_blocked — B · B-noavg): 한 픽스처로 사유 코드를 쓰는 기록 자리 두 곳 · 두 계좌를 함께 지남. 픽스처는 TestV5ATRZeroSkipsAveraging 의
// 「ATR 0 takes the missing path for legs too」 꼴 그대로(평탄 15봉 · 종가 140,000 ≥ 직전 레그가 130,000).
// 기대값은 상수 ReasonATRZero 가 아니라 글자 — 상수 값을 바꾸면 이 시험이 깨져야 함.
func TestT1ATRZeroLiteralInRecord(t *testing.T) {
	// 기록 한 줄 전체를 글자로 적음(계좌 · 시장 · 종목 · 종류 · 사유) — 사유 칸만이 아니라 그 칸이 붙은 자리까지 같이 고정.
	want := map[string]string{
		AccountB: `[{"account":"B","market":"KR","symbol":"S","kind":"averaging_blocked","reason":"atr_zero"},` +
			`{"account":"B","market":"KR","symbol":"S","kind":"leg_blocked","reason":"atr_zero"}]`,
		AccountBNoAvg: `[{"account":"B-noavg","market":"KR","symbol":"S","kind":"leg_blocked","reason":"atr_zero"}]`,
	}
	for id, wantJSON := range want {
		a, ctx := v1Holding(t, id, 300, v5ZeroTail("140000"), candB("S", "0.9"), func(p *Position) { p.LastLegPrice = "130000" })
		if v, ok := atr14(ctx.series["S"]); !ok || v.Sign() != 0 {
			t.Fatalf("%s: fixture atr14 = %v %v, want exactly 0", id, v, ok)
		}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := a.laneBSignals(ctx, []CandidateSignal{{Lane: "B", Symbol: "S", Pass: true}}, &log); err != nil {
			t.Fatal(err)
		}
		if len(a.Orders) != 0 {
			t.Errorf("%s: orders %s, want none", id, jsonOf(t, a.Orders))
		}
		// 원장(StageAccounts.Events)에 쓰이는 그대로 직렬화해 비교함.
		if got := jsonOf(t, log.Events); got != wantJSON {
			t.Errorf("%s: events\n%s\nwant\n%s", id, got, wantJSON)
		}
	}
}
