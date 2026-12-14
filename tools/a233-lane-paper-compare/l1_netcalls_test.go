package main

// l1_netcalls_test.go 는 L1t 로트(tasks 3.35 — 시험 전용)의 KR 순증 호출 수 측정 · 고정임. 사람 원문 D10 115 「함께 요구」:
// 「한국 단계에서 레인 B와 같이 돌 때의 순증 호출 수도 이번에 재서 표에 넣으세요(후보당 +6은 레인 A 단독 기준이라고 했으니).」
// 생산 조립기(laneABDisc — 레인 A 논리 손절 → 레인 A 점수 → 레인 B, 한 세션 · 한 캐시)를 시나리오마다 새 가짜 전송 · 새 캐시로 한 번 돌려
// 문서 종류별 호출 수를 셈(실호출 0). 측정값 고정 — `analysis/measurements/l1t-kr-net-calls.txt`.
// 종목은 지어낸 S · T(l1_gaps_test.go 의 l1tKRDocs). 후보군 = {S, T} 를 시나리오 사이에 같게 둠(레인 B 비교 기업이 같게 — 차이가 레인 A 몫만 남게),
// 후보군 밖 보유 행(outT)만 후보군 {S} 이고 그 기준선도 {S}.

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// l1tCallKinds 는 문서 종류(표의 열 순서)와 요청 경로 조각임.
var l1tCallKinds = []struct{ name, path string }{
	{"corpCode", "/api/corpCode.xml?"}, {"company", "/api/company.json?"}, {"fnltt", "/api/fnlttSinglAcntAll.json?"}, {"alot", "/api/alotMatter.json?"},
	{"shares", "/api/stockTotqySttus.json?"}, {"audit", "/api/accnutAdtorNmNdAdtOpinion.json?"}, {"list", "/api/list.json?"}, {"cvbd", "/api/cvbdIsDecsn.json?"},
}

// l1tNetCase 는 시나리오 하나임: 레인 A · B 후보 줄, 계좌 A · 레인 B 보유, T 의 일봉(가격 통과 pullback · 가격 탈락 base), 조립기(score = 점수만),
// outT = 후보군에서 T 를 뺌(후보군 밖 보유 — 레인 B 비교 기업에도 안 듦), preL1 = L1 전 조립 순서(레인 A 점수 → 레인 B, 논리 손절 없음 —
// 같은 함수 둘을 같은 세션으로 차례로 부름. 생산 조립기가 아니라 L1 의 자기 몫을 가르는 비교용).
type l1tNetCase struct {
	name                      string
	candsA                    []string
	heldA                     []string
	candsB                    []string
	heldB                     []string
	tPass, score, outT, preL1 bool
}

// l1tNetCases 는 표의 행임(이름 = 측정 기록의 행 이름).
var l1tNetCases = []l1tNetCase{
	{name: "g B candidate S only", candsB: []string{l1tSymS}},
	{name: "g' B held S only", candsB: []string{l1tSymS}, heldB: []string{l1tSymS}},
	{name: "n-held A held T only (price fail)", candsA: []string{l1tSymT}, heldA: []string{l1tSymT}},
	{name: "n-pass A price-pass T only", candsA: []string{l1tSymT}, tPass: true},
	{name: "n-pass-score A price-pass T only, score assembler", candsA: []string{l1tSymT}, tPass: true, score: true},
	{name: "d-held same S: A held + B candidate", candsA: []string{l1tSymS}, heldA: []string{l1tSymS}, candsB: []string{l1tSymS}},
	{name: "r-held T A held (price fail) + S B candidate", candsA: []string{l1tSymT}, heldA: []string{l1tSymT}, candsB: []string{l1tSymS}},
	{name: "r-pass T A price-pass + S B candidate", candsA: []string{l1tSymT}, tPass: true, candsB: []string{l1tSymS}},
	{name: "g'' B held T only (pullback daily)", candsB: []string{l1tSymT}, heldB: []string{l1tSymT}, tPass: true},
	{name: "d-pass same T: A price-pass + B held", candsA: []string{l1tSymT}, tPass: true, candsB: []string{l1tSymT}, heldB: []string{l1tSymT}},
	{name: "g-u B candidate S only, universe {S}", candsB: []string{l1tSymS}, outT: true},
	{name: "r-held-out T A held out of universe + S B candidate", candsA: []string{l1tSymT}, heldA: []string{l1tSymT}, candsB: []string{l1tSymS}, outT: true},
	{name: "r-pass-preL1 T A price-pass + S B candidate, score + B only", candsA: []string{l1tSymT}, tPass: true, candsB: []string{l1tSymS}, preL1: true},
	{name: "d-pass-preL1 same T: A price-pass + B held, score + B only", candsA: []string{l1tSymT}, tPass: true, candsB: []string{l1tSymT}, heldB: []string{l1tSymT}, preL1: true},
}

// l1tNetRun 은 시나리오 하나를 돌려 문서 종류별 호출 수(l1tCallKinds 순서)와 합을 돌려줌. 대상마다 기록이 실제로 생겼는지(문서를 받았는지)도 봄.
func l1tNetRun(t *testing.T, cs l1tNetCase) ([]int, int) {
	t.Helper()
	days := daysEnding(t, krDay, 300)
	tSpec := laneBBase(300) // 레인 A 가격 탈락
	if cs.tPass {
		tSpec = laneAPullback(300)
	}
	day := DayInput{Market: MarketKR, Date: krDay, TradingDays: days, IndexDaily: dailyFor(t, MarketKR, days, risingIndex(300)),
		Daily: map[string][]DailyBar{l1tSymS: dailyFor(t, MarketKR, days, laneBBase(300)), l1tSymT: dailyFor(t, MarketKR, days, tSpec)}}
	for _, sym := range cs.candsA {
		day.CandidatesA = append(day.CandidatesA, CandidateA{Symbol: sym, MarketCap: sPtr("1000000000")})
	}
	for _, sym := range cs.candsB {
		day.CandidatesB = append(day.CandidatesB, CandidateB{Symbol: sym, MarketCap: sPtr("1000000000")})
	}
	u := UniverseRecord{Status: universeStatusOK, Built: krDay, Members: []UniverseMember{{Symbol: l1tSymS, SharesOutstanding: "1"}}}
	if !cs.outT {
		u.Members = append(u.Members, UniverseMember{Symbol: l1tSymT, SharesOutstanding: "1"})
	}
	in := StageInput{Stage: stageSignals, Day: day, Universe: &u}
	// 전제(시험이 눈멀지 않게): S 는 레인 B 가격 통과 · 레인 A 가격 탈락, T 는 tPass 대로.
	c := ctxFor(t, day)
	if laneBPriceScreen(c, l1tSymS) != "" || laneAPriceScreen(c, l1tSymS) == "" || (laneAPriceScreen(c, l1tSymT) == "") != cs.tPass {
		t.Fatalf("%s: price screens S(B %q A %q) T(A %q) — fixture no longer fits", cs.name, laneBPriceScreen(c, l1tSymS), laneAPriceScreen(c, l1tSymS), laneAPriceScreen(c, l1tSymT))
	}
	mem := &discMem{resp: laneBResp(l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS}, [2]string{l1tCorpT, l1tSymT}))}
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, mem, discTestAt)
	held := slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(cs.heldA), cs.heldB...))))
	ds.held, ds.heldA, ds.heldB = held, cs.heldA, cs.heldB
	var asm disclosureAssembler = laneABDisc{}
	if cs.score {
		asm = laneADisc{}
	}
	var err error
	if cs.preL1 {
		if err = assembleLaneA(context.Background(), ds, &in); err == nil {
			err = assembleLaneB(context.Background(), ds, &in)
		}
	} else {
		err = asm.Assemble(context.Background(), ds, &in)
	}
	if err != nil {
		t.Fatalf("%s: %v", cs.name, err)
	}
	// 대상마다 판정 기록이 문서로 채워짐(판정 불가 · 결측이 아님) — 호출 수가 「받지 못해서 적은」 값이 아니게.
	if !cs.score && !cs.preL1 {
		for _, sym := range cs.candsA {
			if slices.Contains(cs.heldA, sym) || cs.tPass {
				if r := l1Rec(t, in, sym); r.LogicStop == nil || *r.LogicStop != "" || len(r.Missing) != 0 {
					t.Errorf("%s: lane A logic record %s, want judged without missing", cs.name, jsonOf(t, r))
				}
			}
		}
	}
	for _, sym := range cs.candsB {
		if r := laneBRec(t, in, sym); r.LogicStop == nil || *r.LogicStop != "" {
			t.Errorf("%s: lane B record %s, want judged logic stop", cs.name, jsonOf(t, r))
		}
	}
	counts, sum := make([]int, len(l1tCallKinds)), 0
	for i, k := range l1tCallKinds {
		counts[i] = mem.calls(k.path)
		sum += counts[i]
	}
	if sum != mem.total() {
		t.Errorf("%s: kinds sum %d, total %d — an unclassified request kind %v", cs.name, sum, mem.total(), mem.seen)
	}
	return counts, sum
}

// TestL1tKRNetCallsWithLaneB 는 KR 순증 호출 수를 고정함(측정값 고정 — l1t-kr-net-calls.txt). 열 = corpCode company fnltt alot shares audit list cvbd · 합.
func TestL1tKRNetCallsWithLaneB(t *testing.T) {
	// 측정값 고정 — l1t-kr-net-calls.txt(손으로 옮겨 적음, 실행 중 값과 견주지 않음). 열 = corpCode company fnltt alot shares audit list cvbd 합.
	want := map[string][]int{
		"g B candidate S only":                                        {1, 2, 9, 1, 1, 1, 4, 0, 19},
		"g' B held S only":                                            {1, 2, 9, 1, 1, 1, 4, 0, 19},
		"n-held A held T only (price fail)":                           {1, 1, 7, 1, 1, 1, 4, 0, 16},
		"n-pass A price-pass T only":                                  {1, 1, 7, 1, 1, 1, 4, 0, 16},
		"n-pass-score A price-pass T only, score assembler":           {1, 1, 7, 1, 0, 0, 0, 0, 10},
		"d-held same S: A held + B candidate":                         {1, 2, 9, 1, 1, 1, 4, 0, 19},
		"r-held T A held (price fail) + S B candidate":                {1, 2, 14, 2, 2, 2, 4, 0, 27},
		"r-pass T A price-pass + S B candidate":                       {1, 2, 14, 2, 2, 2, 4, 0, 27},
		"g'' B held T only (pullback daily)":                          {1, 2, 9, 1, 1, 1, 4, 0, 19},
		"d-pass same T: A price-pass + B held":                        {1, 2, 9, 1, 1, 1, 4, 0, 19},
		"g-u B candidate S only, universe {S}":                        {1, 1, 7, 1, 1, 1, 4, 0, 16},
		"r-held-out T A held out of universe + S B candidate":         {1, 2, 14, 2, 2, 2, 4, 0, 27},
		"r-pass-preL1 T A price-pass + S B candidate, score + B only": {1, 2, 14, 2, 1, 1, 4, 0, 25},
		"d-pass-preL1 same T: A price-pass + B held, score + B only":  {1, 2, 9, 1, 1, 1, 4, 0, 19},
	}
	got := map[string][]int{}
	for _, cs := range l1tNetCases {
		counts, sum := l1tNetRun(t, cs)
		got[cs.name] = append(counts, sum)
		t.Logf("%-52s %v", cs.name, got[cs.name])
	}
	var head []string
	for _, k := range l1tCallKinds {
		head = append(head, k.name)
	}
	t.Logf("columns: %s sum", strings.Join(head, " "))
	for _, cs := range l1tNetCases {
		if fmt.Sprint(got[cs.name]) != fmt.Sprint(want[cs.name]) {
			t.Errorf("%s: calls %v, want %v", cs.name, got[cs.name], want[cs.name])
		}
	}
}
