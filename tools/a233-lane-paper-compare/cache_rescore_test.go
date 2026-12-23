package main

// cache_rescore_test.go 는 캐시 재채점 하네스임(tasks 5.2 — 사람 요청 2026-12-23 「캐시 재채점으로 10종목→15종목 추정을 실측」).
// 실호출이 남긴 공시 캐시(그날의 EDGAR 원문)를 지금 코드로 다시 채점해, 그 신호 단계가 기록한 옛 채점과 종목별로 견줌.
// 외부 호출 0 · 읽기만: 캐시 전용 세션(openCacheOnlySession — 요청이 나갈 자리가 없고 파일을 쓰지 않음)으로 엶.
// 환경변수 셋이 다 있을 때만 돎(없으면 건너뜀 — 여느 시험 실행은 사람 폴더를 읽지 않음):
//
//	A233_RESCORE_STATE=<상태 폴더 루트> A233_RESCORE_CACHE=<공시 캐시 폴더> A233_RESCORE_DAY=<신호 단계 날짜> \
//	  go test ./tools/a233-lane-paper-compare/ -run TestCacheRescoreUS -count=1 -v
//
// 찍는 것은 종목 · 사유 · 개념 이름 · 일수 · 건수뿐임(가격 · 재무 값 · 점수는 찍지 않음).
// 레인 A 논리 손절도 같은 캐시로 다시 판정해 기록된 판정과 종목별로 견줌(사람 결정 2, 2026-12-23, D10 165 — 「판정이 달라진 종목을 보고」).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCacheRescoreUS(t *testing.T) {
	root, cache, day := os.Getenv("A233_RESCORE_STATE"), os.Getenv("A233_RESCORE_CACHE"), os.Getenv("A233_RESCORE_DAY")
	if root == "" || cache == "" || day == "" {
		t.Skip("A233_RESCORE_STATE · A233_RESCORE_CACHE · A233_RESCORE_DAY 가 없음 — 캐시 재채점은 사람이 켤 때만 돎")
	}
	for _, line := range rescoreUS(t, root, cache, day) {
		t.Log(line)
	}
}

// rescoreUS 는 하네스 몸통임 — 찍을 줄을 돌려줌(합성 상태로 하네스 자신을 돌려 보는 시험이 같은 몸통을 씀).
func rescoreUS(t *testing.T, root, cache, day string) []string {
	t.Helper()
	var out []string
	logf := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	raw, err := os.ReadFile(filepath.Join(root, "days", string(MarketUS), day, stageSignals, "inputs.json"))
	if err != nil {
		t.Fatalf("신호 단계 입력을 못 읽음: %v", errRescoreNoPath(err))
	}
	var in StageInput
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	ds, err := openCacheOnlySession(MarketUS, cache, func() time.Time { return time.Time{} })
	if err != nil {
		t.Fatal("공시 캐시 폴더를 못 엶")
	}
	ctx := context.Background()
	ciks, err := ds.edgarTickers(ctx, day)
	if err != nil {
		t.Fatalf("티커 표 캐시: %v", err)
	}
	// 배당 결과는 둘로 봄: 견줄 때는 배당수익률 값까지(withValues — 찍지 않음), 찍을 때는 상태 · 사유만(값은 가격에서 나옴).
	dps := func(r LaneAScore, withValues bool) string {
		s := "근거 " + r.DPSBasis
		for _, m := range r.Missing {
			if strings.HasPrefix(m, "dps_") {
				s += " 결측 " + m
			}
		}
		if r.Score != nil {
			for _, it := range r.Score.Items {
				if it.Item == 6 { // 배당수익률은 항목 6 — 항목 5 는 언제나 NOT_EVALUATED(score.go)
					s += strings.TrimRight(fmt.Sprintf(" 항목6 %s %s", it.Status, it.Reason), " ")
					if withValues {
						s += fmt.Sprintf(" %v", it.Values)
					}
				}
			}
		}
		return s
	}
	bare := func(r LaneAScore) string { // 근거 기록(새 필드)과 실적 구간 까닭(다른 조립 단계가 붙임)을 뺀 기록 바이트
		r.InputNotes, r.USEarnings = nil, ""
		b, _ := json.Marshal(r)
		return string(b)
	}
	var oldOK, newOK, same, dpsDiff, noOriginal int
	for _, old := range in.LaneAScores {
		price, ok := laneAClose(in.Day, old.Symbol)
		if !ok {
			t.Errorf("%s: 그날 종가가 입력에 없음", old.Symbol)
			continue
		}
		now, _, _, err := laneAScoreUS(ctx, ds, ciks, old.Symbol, day, price)
		if err != nil {
			t.Errorf("%s: %v", old.Symbol, err)
			continue
		}
		if len(old.Missing) == 0 {
			oldOK++
		}
		if len(now.Missing) == 0 {
			newOK++
		}
		verdict := "바뀜"
		if bare(old) == bare(now) {
			verdict, same = "같음", same+1
		}
		if rescoreNoOriginal(now.Missing) {
			verdict, noOriginal = "원문이 캐시에 없음(재채점 불가)", noOriginal+1
		}
		if dps(old, true) != dps(now, true) && !strings.HasPrefix(verdict, "원문") {
			dpsDiff++
			verdict += " · 배당 결과 바뀜(" + dps(old, false) + " → " + dps(now, false) + ")"
		}
		var items []string
		if now.Score != nil {
			for _, it := range now.Score.Items {
				if it.Status == "missing" {
					why := slices.Clone(it.Missing)
					if it.Reason == ScoreReasonConceptMixed || it.Reason == ScoreReasonPeriodLength { // 이 두 사유의 values 는 개념 이름 · 일수뿐(금액 아님)
						for _, k := range sortedKeys(it.Values) {
							why = append(why, k+" = "+it.Values[k])
						}
					}
					items = append(items, fmt.Sprintf("항목%d %s(%s)", it.Item, it.Reason, strings.Join(why, " · ")))
				}
			}
		}
		logf("%s | 최신 %s | 옛 결측 %s | 새 결측 %s | 새 결측 항목 %s | %s | 근거 기록 %s", old.Symbol, now.Latest,
			rescoreList(old.Missing), rescoreList(now.Missing), rescoreList(items), verdict, rescoreNotes(now.InputNotes))
	}
	logf("US %s 재채점 %d종목: 결측 없음 옛 %d → 새 %d · 기록이 그대로인 종목 %d · 원문이 캐시에 없는 종목 %d · 배당 결과가 바뀐 종목 %d",
		day, len(in.LaneAScores), oldOK, newOK, same, noOriginal, dpsDiff)

	// 논리 손절: 기록된 판정(이전)마다 같은 캐시로 다시 판정(이후). 근거 기록은 개념 이름 · 일수뿐임.
	stop := func(p *string) string {
		switch {
		case p == nil:
			return "판정 불가"
		case *p == "":
			return "사유 없음"
		}
		return *p
	}
	var changed, whyChanged []string // whyChanged = 판정은 같고 결측 까닭만 바뀜 — 판정이 달라진 종목과 섞어 세지 않음
	lost := 0
	for _, old := range in.LaneALogic {
		now, err := laneALogicUS(ctx, ds, ciks, old.Symbol, day)
		if err != nil {
			t.Errorf("%s 논리 손절: %v", old.Symbol, err)
			continue
		}
		now.Missing = laneBDone(now.Missing)
		verdict := "같음"
		switch {
		case rescoreNoOriginal(now.Missing):
			verdict, lost = "원문이 캐시에 없음(재판정 불가)", lost+1
		case stop(old.LogicStop) != stop(now.LogicStop):
			verdict, changed = "바뀜", append(changed, old.Symbol)
		case !slices.Equal(old.Missing, now.Missing):
			verdict, whyChanged = "같음(결측 까닭만 바뀜)", append(whyChanged, old.Symbol)
		}
		logf("%s 논리 손절 | 최신 %s | 이전 %s(결측 %s) → 이후 %s(결측 %s) | %s | 근거 기록 %s", old.Symbol, now.Latest,
			stop(old.LogicStop), rescoreList(old.Missing), stop(now.LogicStop), rescoreList(now.Missing), verdict, rescoreNotes(now.InputNotes))
	}
	logf("US %s 논리 손절 재판정 %d종목: 판정이 달라진 종목 %d(%s) · 원문이 캐시에 없는 종목 %d", day, len(in.LaneALogic), len(changed), rescoreList(changed), lost)
	logf("US %s 논리 손절 결측 까닭만 바뀐 종목 %d(%s)", day, len(whyChanged), rescoreList(whyChanged))
	return out
}

// rescoreNoOriginal 은 결측 까닭이 「캐시에 원문 없음」 인지임 — 규칙이 바뀐 것과 섞어 세지 않음.
func rescoreNoOriginal(missing []string) bool {
	return slices.ContainsFunc(missing, func(m string) bool { return strings.HasSuffix(m, "_"+discReasonBackfill) })
}

func rescoreNotes(ns []LaneAInputNote) string {
	var notes []string
	for _, n := range ns {
		s := n.Period + " " + n.Field
		if n.Basis != "" {
			s += " = " + n.Basis
		}
		if n.Days != 0 {
			s += fmt.Sprintf(" 기간 %d일", n.Days)
		}
		if n.Detail != "" {
			s += " 세부 " + n.Detail
		}
		notes = append(notes, strings.TrimSpace(s))
	}
	return rescoreList(notes)
}

// rescoreHarness 는 하네스 자신을 합성 상태 · 합성 캐시로 돌린 출력임(환경변수 없이, 사람 폴더 0). old 는 신호 단계 기록(「이전」)을 고침.
// 어느 사례든 가격에서 나온 값(배당수익률)은 찍히지 않아야 함.
func rescoreHarness(t *testing.T, s ebShape, old func(*StageInput)) string {
	t.Helper()
	const day = "2026-12-07"
	root, cache := t.TempDir(), t.TempDir()
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, day, map[string][]dspec{"AAPL": laneAPullback(260)}, "AAPL")}
	ds := testDiscSession(t, MarketUS, cache, 10, ecDocs(t, ecFactsURL, ecBody(t, ebFacts(s)...), 0), discTestAt)
	if err := (laneADisc{}).Assemble(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	old(&in)
	dir := filepath.Join(root, "days", string(MarketUS), day, stageSignals)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inputs.json"), []byte(jsonOf(t, in)), 0o600); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(rescoreUS(t, root, cache, day), "\n")
	if strings.Contains(got, "dividend_yield") {
		t.Errorf("harness printed a value taken from the price\n%s", got)
	}
	return got
}

// 새 사유와 근거 · 달라진 논리 손절(양쪽 방향) · 결측 까닭만 바뀐 종목 · 바뀐 배당 결과가 줄과 요약에 실림.
func TestCacheRescoreHarness(t *testing.T) {
	ebSecondOperating(t) // 논리 손절의 섞임 사례용 — 실제 개념 표에는 영업이익 2순위가 없음
	none := ""
	logic := func(stop *string, missing ...string) func(*StageInput) {
		return func(in *StageInput) {
			in.LaneALogic = []LaneALogicRecord{{Symbol: "AAPL", LogicStop: stop, Missing: append([]string{}, missing...)}}
		}
	}
	loss := map[string]int{"2026 3": -5}
	mixed := ebShape{last: 3, op: loss, concept: func(fy, _ int, field string) string { // 직전 4분기의 2025 쪽 영업이익만 2순위 → 논리 손절 판정 불가
		if fy == 2025 && field == "operating_income" {
			return ebOp2
		}
		return ""
	}}
	const mixedNow = "이후 판정 불가(결측 logic_stop_concept_mixed; logic_stop_undecided)"
	for _, tc := range []struct {
		name string
		s    ebShape
		old  func(*StageInput)
		want []string
	}{
		{"사유 없음 → 적자 전환", ebShape{last: 3, concept: ebCMI, days: ebDays("operating_income", map[string]int{"2026 3": 281}), op: loss}, logic(&none), []string{
			"항목2 concept_mixed(2025 H1 revenue = Revenues · 2025 Q3 revenue = Revenues · 2026 H1 revenue = " + ecRevenue + " · 2026 Q3 revenue = " + ecRevenue + ")",
			"배당 결과가 바뀐 종목 0",
			"AAPL 논리 손절 | 최신 2026 Q3 | 이전 사유 없음(결측 없음) → 이후 operating_loss_turn(결측 없음) | 바뀜 | 근거 기록 2026 Q3 operating_income 기간 281일",
			"US 2026-12-07 논리 손절 재판정 1종목: 판정이 달라진 종목 1(AAPL) · 원문이 캐시에 없는 종목 0",
			"US 2026-12-07 논리 손절 결측 까닭만 바뀐 종목 0(없음)",
		}},
		{"사유 없음 → 판정 불가", mixed, logic(&none), []string{
			"이전 사유 없음(결측 없음) → " + mixedNow + " | 바뀜 |",
			"판정이 달라진 종목 1(AAPL)", "결측 까닭만 바뀐 종목 0(없음)",
		}},
		{"판정 불가 그대로, 까닭만 바뀜", mixed, logic(nil, "2026/Q3 operating_income", "logic_stop_undecided"), []string{
			"이전 판정 불가(결측 2026/Q3 operating_income; logic_stop_undecided) → " + mixedNow + " | 같음(결측 까닭만 바뀜) |",
			"판정이 달라진 종목 0(없음)", "결측 까닭만 바뀐 종목 1(AAPL)",
		}},
		{"판정 불가 그대로, 까닭도 그대로", mixed, logic(nil, "logic_stop_concept_mixed", "logic_stop_undecided"), []string{
			mixedNow + " | 같음 |", "판정이 달라진 종목 0(없음)", "결측 까닭만 바뀐 종목 0(없음)",
		}},
		// 티커 표에는 있으나 companyfacts 가 캐시에 없는 두 종목 — 이전 판정 · 까닭이 지금과 달라도 규칙이 바꾼 것으로 세지 않음.
		{"논리 손절 원문이 캐시에 없음", ebShape{last: 3}, func(in *StageInput) {
			in.LaneALogic = []LaneALogicRecord{{Symbol: "NVDA", LogicStop: &none, Missing: []string{}}, {Symbol: "GOOGL", Missing: []string{"logic_stop_undecided"}}}
		}, []string{
			"NVDA 논리 손절 | 최신  | 이전 사유 없음(결측 없음) → 이후 판정 불가(결측 companyfacts_" + discReasonBackfill + ") | 원문이 캐시에 없음(재판정 불가) |",
			"US 2026-12-07 논리 손절 재판정 2종목: 판정이 달라진 종목 0(없음) · 원문이 캐시에 없는 종목 2",
			"결측 까닭만 바뀐 종목 0(없음)",
		}},
		// 배당수익률 값만 다른 이전 기록 — 줄에는 상태만 실리고 값은 없음(도우미가 봄).
		{"배당 결과 바뀜", ebShape{last: 3}, func(in *StageInput) {
			in.LaneAScores[0].Score.Items[5].Values = map[string]string{"dividend_yield": "7/9"}
		}, []string{
			"바뀜 · 배당 결과 바뀜(근거 reported 항목6 scored → 근거 reported 항목6 scored)", "배당 결과가 바뀐 종목 1",
		}},
	} {
		got := rescoreHarness(t, tc.s, tc.old)
		for _, want := range tc.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: harness output lacks %q\n%s", tc.name, want, got)
			}
		}
		if strings.Contains(got, "7/9") {
			t.Errorf("%s: harness printed the dividend yield\n%s", tc.name, got)
		}
	}
}

func rescoreList(s []string) string {
	if len(s) == 0 {
		return "없음"
	}
	return strings.Join(s, "; ")
}

// errRescoreNoPath 는 파일 오류에서 경로를 뺀 문구임(사람 폴더 경로를 출력에 싣지 않음).
func errRescoreNoPath(err error) string {
	if pe, ok := err.(*os.PathError); ok {
		return pe.Op + ": " + pe.Err.Error()
	}
	return "읽기 실패"
}
