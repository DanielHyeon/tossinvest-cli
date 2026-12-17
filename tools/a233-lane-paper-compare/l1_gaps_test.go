package main

// l1_gaps_test.go 는 L1t 로트(tasks 3.35 — 시험 전용, 생산 코드 0줄)의 시험임: L1 병합 트리 Manager 독립 변이에서 살아남은 다섯(g1 g3 a1 a2 a8,
// review §56)을 닫음. 기대값 출처 = 사람 원문 D10 115(「생존 다섯 다 닫는다」) — 원문 요지는 시험마다 적음.
// 실호출 0: 공시는 메모리 가짜 전송(discMem), 공식 API 는 로컬 시험 서버(newRunWorld), 시계는 고정.
// 종목 기호 · 법인 코드 · 접수번호 · 금액은 전부 지어낸 값임. KR 합성 문서는 l1KRDocs 첫 후보의 문서를 지어낸 코드로 옮긴 것(원본 코드는 도우미에서 읽음 —
// 이 파일에 옮겨 적지 않음).

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// 지어낸 KR 종목 · 법인 코드(영숫자 6자리 · 숫자 8자리 — OpenDART 모양 검사를 지나는 값).
const (
	l1tSymS, l1tCorpS = "ZZT001", "99000001"
	l1tSymT, l1tCorpT = "ZZT002", "99000002"
)

// l1tKRDocs 는 l1KRDocs 첫 후보(가격 통과 · 사유 없음으로 판정되는 합성 기업)의 문서를 지어낸 (법인, 종목) 쌍마다 옮긴 응답표임.
// corpCode 표는 그 쌍들만, 공시 목록은 원본 그대로(전환사채 무관 행 하나).
func l1tKRDocs(t *testing.T, pairs ...[2]string) dartDocs {
	t.Helper()
	d := l1KRDocs(t)
	src := l1KRWorld(t).Day.CandidatesA[0].Symbol
	corp := ""
	for k, v := range d.docs {
		if c, ok := strings.CutPrefix(k, "company "); ok && bytes.Contains(v, []byte(`"stock_code":"`+src+`"`)) {
			if corp != "" {
				t.Fatalf("two company documents for the source symbol: %s %s", corp, c)
			}
			corp = c
		}
	}
	if corp == "" {
		t.Fatal("no company document for the first l1KRWorld candidate")
	}
	out := dartDocs{status: map[string]int{}, docs: map[string][]byte{"list 1": d.docs["list 1"], "corpcode": laneBCorpZip(t, pairs...)}}
	for _, p := range pairs {
		r := strings.NewReplacer(`"corp_code":"`+corp+`"`, `"corp_code":"`+p[0]+`"`, `"stock_code":"`+src+`"`, `"stock_code":"`+p[1]+`"`)
		for k, v := range d.docs {
			if strings.Contains(k, corp) {
				out.docs[strings.ReplaceAll(k, corp, p[0])] = []byte(r.Replace(string(v)))
			}
		}
	}
	return out
}

// ---------- g1: 표지가 켜졌는데 보유 종목 줄이 아예 없음 ----------

// TestL1tHeldNoLineStopsInverseTranche 는 사람 원문 D10 115 g1 을 고정함: 「보유 종목의 판정 줄이 아예 없으면 「사유 없음」이 아니라 판정 불가로 읽는다.
// 그 상태에서 역배열 2·3차 추가 매수는 0건. … 손으로 고친 입력에서도 성립해야 하고 그 계약은 시험이 들고 있어야 합니다.」
// 표지(lane_a_logic_stop)가 켜진 단계에 보유 X 의 CandidatesA 줄이 없음(줄 0 · 다른 종목 줄만) + 역배열 상향 돌파 회차 →
// 매도 0 · X 매수 0 · Tranche 불변 · leg_blocked logical_unjudgeable 한 줄. 양성 대조: 같은 입력에 X 의 「사유 없음」 줄("")을 붙이면 차수 주문이 섬.
func TestL1tHeldNoLineStopsInverseTranche(t *testing.T) {
	up, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": l1CrossUp()})
	for _, tranche := range []int{1, 2} {
		pos := v4Pos(AccountA, MarketKR, "X", "10", "1000.0000")
		pos.Inverse, pos.Tranche = true, tranche
		for _, cs := range []struct {
			name  string
			cands []CandidateA
		}{
			{"no lines at all", nil},
			{"only another symbol's no-reason line", []CandidateA{l1Cand("Y", l1Stop(""))}},
		} {
			a, log := l1Run(t, l1Account(pos), l1Ctx(t, up, d, cs.cands...))
			if s := v4Sells(a); len(s) != 0 {
				t.Errorf("tranche %d %s: sells %+v, want none", tranche, cs.name, s)
			}
			if b := l1Buys(a); len(b) != 0 {
				t.Errorf("tranche %d %s: buys %+v, want none (a missing line is undecided, not no-reason)", tranche, cs.name, b)
			}
			if i, ok := a.position(MarketKR, "X"); !ok || a.Positions[i].Tranche != tranche {
				t.Errorf("tranche %d %s: positions %+v, want X with tranche %d", tranche, cs.name, a.Positions, tranche)
			}
			want := []Event{{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventLegBlocked, Reason: "logical_unjudgeable"}}
			if e := eventsOf([]DayLog{log}, EventLegBlocked); jsonOf(t, e) != jsonOf(t, want) {
				t.Errorf("tranche %d %s: leg_blocked %+v, want one X logical_unjudgeable", tranche, cs.name, e)
			}
		}
		// 양성 대조: X 의 「사유 없음」 줄이 있으면 같은 돌파에서 차수 주문(위의 0 이 시험이 눈멀어서가 아님).
		a, _ := l1Run(t, l1Account(pos), l1Ctx(t, up, d, l1Cand("X", l1Stop(""))))
		if b := l1Buys(a); jsonOf(t, b) != jsonOf(t, []Order{{Symbol: "X", Tranche: tranche + 1}}) {
			t.Errorf("tranche %d control: buys %+v, want one tranche %d order", tranche, b, tranche+1)
		}
	}
}

// ---------- g3: 거래정지로 D 봉이 없는 보유 종목 · 일봉 이력 없음 / 해석 실패 ----------

// TestL1tLogicStopSaleAcrossHalt 는 사람 원문 D10 115 g3 앞 문장을 고정함: 「거래정지로 그날 봉이 없어도 정리 주문은 서고, 체결은 첫 봉이 나온 날의 시가」.
// 계좌 A 보유 P(10주) · 사유 operating_loss_turn. P 일봉 이력은 D 전날까지 있고 D · D+1 봉 없음(분봉도 없음), D+2 에 봉이 돌아옴.
//   - D 신호: logic_stop:operating_loss_turn 전량 매도 주문 하나(일봉 검사보다 앞).
//   - D+1(봉 없음): 체결 0 · 주문이 그대로 넘어감(신호 날짜 D) — 그날 신호 단계 뒤에도 P 매도 주문은 하나 · 전량 · 사유 그대로.
//   - D+2: P 첫 분봉(09:01) 시가 1010 에 전량 체결(open_sell · 같은 사유) · 포지션 닫힘.
//
// 사유 코드는 지금 글자(그날 봉 없음 = daily_bar_missing — 정리 주문이 서는 갈래에서는 사건 없음). 이름 바꾸기(bar_missing_halt)는 사람 결정 대기(D10 115 (나)).
func TestL1tLogicStopSaleAcrossHalt(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 263)
	d0, d1, d2 := days[260], days[261], days[262]
	pDays := append(slices.Clone(days[:260]), d2) // D · D+1 봉 없음
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(len(days))),
		daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, pDays, flatSpecs("1000", len(pDays)))}}
	day := func(d string) DayInput {
		in := sc.input(d, []CandidateA{l1Cand("P", l1Stop(LogicStopOperatingTurn))}, nil)
		in.LaneALogicStop = true
		return in
	}
	halted := func(d string) MinuteFills {
		return fillsFor(MarketKR, d, minuteDay(t, MarketKR, d, "2500", nil), map[string][]Bar{}) // P 분봉 없음(거래정지)
	}
	pTrades := func(log DayLog) []Trade {
		var out []Trade
		for _, tr := range log.Trades[AccountA] {
			if tr.Symbol == "P" {
				out = append(out, tr)
			}
		}
		return out
	}
	sell := Order{Market: MarketKR, Symbol: "P", Side: SideSell, Kind: OrderOpen, Qty: "10", Reason: "logic_stop:operating_loss_turn", SignalDate: d0}

	l := NewLedger()
	l.Accounts[0].Positions = []Position{v4Pos(AccountA, MarketKR, "P", "10", "1000.0000")}
	// D: 봉 없는 날의 신호 단계가 정리 주문을 냄.
	l, log, err := AdvanceDay(l, day(d0), halted(d0))
	if err != nil {
		t.Fatalf("D %s: %v", d0, err)
	}
	if got := jsonOf(t, l.Accounts[0].Orders); got != jsonOf(t, []Order{sell}) {
		t.Fatalf("D orders %s, want one full logic_stop sale %s", got, jsonOf(t, []Order{sell}))
	}
	if tr := pTrades(log); len(tr) != 0 {
		t.Errorf("D trades for P %+v, want none", tr)
	}
	// D+1: 봉 없음 — 체결 0, 넘어간 주문이 신호 단계 뒤에도 하나 · 전량 · 사유 · 신호 날짜 그대로.
	l, log, err = AdvanceDay(l, day(d1), halted(d1))
	if err != nil {
		t.Fatalf("D+1 %s: %v", d1, err)
	}
	if tr := pTrades(log); len(tr) != 0 {
		t.Errorf("D+1 trades for P %+v, want none (no bar)", tr)
	}
	if got := jsonOf(t, l.Accounts[0].Orders); got != jsonOf(t, []Order{sell}) {
		t.Errorf("D+1 orders %s, want the carried order unchanged %s", got, jsonOf(t, []Order{sell}))
	}
	if i, ok := l.Accounts[0].position(MarketKR, "P"); !ok || l.Accounts[0].Positions[i].Qty != "10" {
		t.Errorf("D+1 positions %+v, want P 10 still held", l.Accounts[0].Positions)
	}
	// D+2: 봉이 돌아옴 — 첫 분봉 시가(1010)에 전량.
	open := map[string]Bar{"09:01": {Open: "1010", High: "1020", Low: "1005", Close: "1015", Volume: "100"}}
	back := fillsFor(MarketKR, d2, minuteDay(t, MarketKR, d2, "2500", nil), map[string][]Bar{"P": minuteDay(t, MarketKR, d2, "1000", open)})
	l, log, err = AdvanceDay(l, day(d2), back)
	if err != nil {
		t.Fatalf("D+2 %s: %v", d2, err)
	}
	tr := pTrades(log)
	if len(tr) != 1 || tr[0].Kind != TradeOpenSell || tr[0].Price != "1010" || tr[0].Label != "09:01" || tr[0].Qty != "10" ||
		tr[0].Reason != "logic_stop:operating_loss_turn" || tr[0].PositionQty != "0" {
		t.Errorf("D+2 trades for P %+v, want one open_sell of 10 at the first bar open 1010 (09:01, logic_stop:operating_loss_turn)", tr)
	}
	if _, ok := l.Accounts[0].position(MarketKR, "P"); ok {
		t.Errorf("D+2 positions %+v, want P closed", l.Accounts[0].Positions)
	}
	for _, o := range l.Accounts[0].Orders {
		if o.Symbol == "P" {
			t.Errorf("D+2 order left for P: %+v", o)
		}
	}
}

// TestL1tHeldDailyHistoryHaltsSignalPhase 는 사람 원문 D10 115 g3 뒤 문장을 고정함: 「일봉 이력이 아예 없거나 해석 실패면 신호 단계를 멈춘다.
// 두 경우를 각각 시험으로 가르고」. 사유 있는 계좌 A 보유 P 가 (1) 일봉 이력 없음 (2) 해석 실패 — 행마다 SignalPhase 오류(문구 전체 · 둘이 서로 다름),
// 원장 · 기록 변화 없음(돌려준 원장 · 기록이 빈 값, 넘긴 원장 그대로).
// 지금 코드는 사유 코드를 남기지 않고 오류 문구만 남김(단계가 안 쓰임). 이름 바꾸기(bars_unreadable)는 사람 결정 대기(D10 115 (나)).
func TestL1tHeldDailyHistoryHaltsSignalPhase(t *testing.T) {
	days := daysEnding(t, krDay, 260)
	bad := dailyFor(t, MarketKR, days, flatSpecs("1000", 260))
	bad[0].Close = "x" // 최신 봉(D)의 종가가 숫자가 아님
	for _, cs := range []struct {
		name  string
		daily []DailyBar // nil = P 키 없음
		want  string
	}{
		{"history absent", nil, "a233: KR signal phase for 2026-11-16: daily P has no bar up to the day (held or pending)"},
		{"history unreadable", bad, `a233: daily P: a233: bad daily close decimal "x"`},
	} {
		t.Run(cs.name, func(t *testing.T) {
			in := laneADay(t, MarketKR, krDay, map[string][]dspec{"Q": laneAPullback(260)})
			if cs.daily != nil {
				in.Daily["P"] = cs.daily
			}
			in.CandidatesA = []CandidateA{l1Cand("P", l1Stop(LogicStopAuditNonClean))}
			in.LaneALogicStop = true
			prev := NewLedger()
			prev.Progress[MarketKR] = MarketProgress{Date: krDay, Stage: StageFills}
			prev.Accounts[0].Positions = []Position{v4Pos(AccountA, MarketKR, "P", "10", "1000.0000")}
			before := jsonOf(t, prev)
			next, log, err := SignalPhase(prev, in)
			if err == nil || err.Error() != cs.want {
				t.Fatalf("err %v, want %q", err, cs.want)
			}
			if jsonOf(t, next) != jsonOf(t, Ledger{}) || jsonOf(t, log) != jsonOf(t, DayLog{}) {
				t.Errorf("returned ledger %s log %s, want zero values (stage not written)", jsonOf(t, next), jsonOf(t, log))
			}
			if jsonOf(t, prev) != before {
				t.Errorf("previous ledger changed: %s", jsonOf(t, prev))
			}
		})
	}
}

// ---------- a1 · a2: 레인 A KR 조립의 「전환사채 발행결정 확인 실패」 · 「감사의견 못 읽음」 ----------

// l1tLogicKR 는 지어낸 종목 S(가격 통과 · 계좌 A 보유) 하나의 KR 신호 단계에 레인 A 논리 손절 조립(assembleLaneALogic)을 돌림.
func l1tLogicKR(t *testing.T, docs dartDocs) StageInput {
	t.Helper()
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketKR, krDay, map[string][]dspec{l1tSymS: laneAPullback(260)}, l1tSymS)}
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(docs)}, discTestAt)
	ds.held, ds.heldA = []string{l1tSymS}, []string{l1tSymS}
	if err := assembleLaneALogic(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	return in
}

// l1tUndecided 는 S 의 기록 · 후보 입력이 판정 불가(nil)이고 결측에 want 와 logic_stop_undecided 가 있음을 봄.
func l1tUndecided(t *testing.T, name string, in StageInput, want string) {
	t.Helper()
	r := l1Rec(t, in, l1tSymS)
	if r.LogicStop != nil || !r.Held || !slices.Contains(r.Missing, want) || !slices.Contains(r.Missing, "logic_stop_undecided") {
		t.Errorf("%s: record %s, want undecided (nil) with %s and logic_stop_undecided", name, jsonOf(t, r), want)
	}
	if c := candOf(t, in, l1tSymS); c.LogicStop != nil {
		t.Errorf("%s: candidate logic stop %s, want nil", name, l1StopText(c.LogicStop))
	}
}

// l1tNoReason 는 양성 대조임: S 가 「사유 없음」("")으로 판정되고 결측 없음(위의 nil 이 다른 까닭이 아님).
func l1tNoReason(t *testing.T, name string, in StageInput) {
	t.Helper()
	r := l1Rec(t, in, l1tSymS)
	if r.LogicStop == nil || *r.LogicStop != "" || len(r.Missing) != 0 {
		t.Errorf("%s control: record %s, want no reason (\"\") and no missing", name, jsonOf(t, r))
	}
	if c := candOf(t, in, l1tSymS); c.LogicStop == nil || *c.LogicStop != "" {
		t.Errorf("%s control: candidate logic stop %s, want \"\"", name, l1StopText(c.LogicStop))
	}
}

// TestL1tLaneAKRConvertibleBondUnconfirmed 는 사람 원문 D10 115 a1 을 고정함: 「레인 A에도 「전환사채 발행결정 확인 실패」 픽스처를 넣어 판정 불가로 떨어지는지.
// 통과로 떨어지면 그게 「안 사야 할 걸 사는」 방향입니다.」 레인 B 쪽 픽스처와 같은 모양(TestAssembleLaneBLogicStopFromDocuments · FormatErrorIsolated):
// 공시 목록에 S 의 발행결정 행이 있는데 상세가 (1) 013(없음) → cvbd_unmatched (2) 비 JSON → cvbd_not_json. 대조: 목록에 없으면 확인 끝 → 「사유 없음」.
func TestL1tLaneAKRConvertibleBondUnconfirmed(t *testing.T) {
	listed := func() dartDocs {
		d := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
		d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{l1tCorpS, l1tSymS, laneBCBName, "20260610000007"}) // 지어낸 접수번호(단계 날짜 전 12개월 안)
		return d
	}
	l1tUndecided(t, "listed decision without detail", l1tLogicKR(t, listed()), "cvbd_unmatched")
	bad := listed()
	bad.docs["cvbd "+l1tCorpS] = []byte("<html>busy</html>")
	l1tUndecided(t, "listed decision with an unreadable detail", l1tLogicKR(t, bad), "cvbd_not_json")
	l1tNoReason(t, "convertible bond", l1tLogicKR(t, l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})))
}

// TestL1tLaneAKRAuditUnread 는 사람 원문 D10 115 a2 를 고정함: 「레인 A에도 「감사의견 못 읽음」 픽스처를 넣어 판정 불가로 떨어지는지.」
// 레인 B 쪽 픽스처와 같은 모양(w3ca6 · 형식 오류 시험): 감사의견 문서가 (1) 013(없음) → audit_report_absent (2) 비 JSON → audit_not_json. 대조: 읽히면(적정) 「사유 없음」.
func TestL1tLaneAKRAuditUnread(t *testing.T) {
	key := "audit " + l1tCorpS + " 2025"
	absent := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
	if _, ok := absent.docs[key]; !ok {
		t.Fatalf("fixture has no %q — the control below would not read an audit opinion", key)
	}
	delete(absent.docs, key)
	l1tUndecided(t, "audit report absent", l1tLogicKR(t, absent), "audit_report_absent")
	bad := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
	bad.docs[key] = []byte("<html>busy</html>")
	l1tUndecided(t, "audit not json", l1tLogicKR(t, bad), "audit_not_json")
	ok := l1tLogicKR(t, l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS}))
	l1tNoReason(t, "audit", ok)
	if r := l1Rec(t, ok, l1tSymS); r.Audit == nil || r.Audit.Outcome != string(DartAuditPass) {
		t.Errorf("audit control: audit %+v, want a read clean opinion", r.Audit)
	}
}

// ---------- a8: 후보군 밖 계좌 A 보유 종목 붙이기 — US 단계 ----------

// l1tUSLogic 은 공급자가 세션에 넘긴 계좌 A 보유와 후보 줄을 잡고, 같은 입력에 생산 레인 A 논리 손절 조립(assembleLaneALogic)을 돌리는 조립기임
// (공시 전송은 EDGAR 합성 응답 — 공급자 세션 대신 시험 세션에 보유를 옮김).
type l1tUSLogic struct {
	ds    *discSession
	heldA []string
	cands []string
}

func (h *l1tUSLogic) Assemble(ctx context.Context, ds *discSession, in *StageInput) error {
	h.heldA = slices.Clone(ds.heldA)
	for _, c := range in.Day.CandidatesA {
		h.cands = append(h.cands, c.Symbol)
	}
	h.ds.held, h.ds.heldA = ds.held, ds.heldA
	return assembleLaneALogic(ctx, h.ds, in)
}
func (*l1tUSLogic) Lanes() (bool, bool) { return true, false }

// l1tY24 는 합성 2024 회계연도 누적 영업이익 사실 넷(분기 단독 각 25) + 2025 1분기 −5 임 — 지어낸 접수번호 · 금액, 접수일은 단계 날짜(2025-10-27) 전.
func l1tY24(cik int) []l1Fact {
	accn := func(yy string, n int) string { return fmt.Sprintf("%010d-%s-%06d", cik, yy, n) }
	return []l1Fact{
		{2024, "Q1", "10-Q", "2024-01-01", "2024-03-31", "25", accn("24", 1), "2024-05-01"},
		{2024, "Q2", "10-Q", "2024-01-01", "2024-06-30", "50", accn("24", 2), "2024-08-01"},
		{2024, "Q3", "10-Q", "2024-01-01", "2024-09-30", "75", accn("24", 3), "2024-11-01"},
		{2024, "FY", "10-K", "2024-01-01", "2024-12-31", "100", accn("25", 1), "2025-02-10"},
		{2025, "Q1", "10-Q", "2025-01-01", "2025-03-31", "-5", accn("25", 2), "2025-05-01"},
	}
}

// TestL1tSupplierAppendsHeldAUS 는 사람 원문 D10 115 a8 을 고정함: 「후보군 밖 보유 종목 붙이기 시험을 US 행에도. 미국 보유가 영영 판정 불가로 남으면
// 논리 손절 매도가 안 나옵니다.」 TestL1SupplierPassesHeldA 와 같은 길(공급자 supply → 조립기)을 US 신호 단계로:
// 계좌 A US 보유 SYNA(후보군 밖)가 세션 heldA(US 만 — 같은 계좌의 KR 보유 제외)로 넘어가고 CandidatesA 끝에 붙으며,
// 조립 뒤 SYNA 기록이 held · ① 로 판정됨(operating_loss_turn · 근거 접수번호 — 판정 불가가 아님).
func TestL1tSupplierAppendsHeldAUS(t *testing.T) {
	day, next := "2025-10-27", "2025-10-28"
	w := newRunWorld(t, []string{day})
	w.f.series[officialStockKey("SYNA", "1d")] = officialDailySeries("USD", runFirstDaily, 320) // 보유 종목 평가용 일봉(후보군 목록에는 없음)
	a, _ := officialTestAdapter(t, w.f, 1000)
	at := atKST(next, 12, 0) // US 정규장 마지막 이름표(D 16:00 ET) 뒤
	s, err := newOfficialSupplier(context.Background(), a, &sourceRecorder{now: func() time.Time { return at }}, MarketUS, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	facts := map[int][]byte{9000001: l1FactsBody(t, 9000001, l1tY24(9000001)...)}
	spy := &l1tUSLogic{ds: testDiscSession(t, MarketUS, t.TempDir(), 50, &discMem{resp: l1USDocs(t, facts)}, at)}
	s.disc, s.ds = spy, &discSession{}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketUS, Symbol: "SYNA"}, {Market: MarketKR, Symbol: l1tSymS}}
	in, err := s.supply(prev, day, stageSignals)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(spy.heldA, []string{"SYNA"}) {
		t.Errorf("session heldA %v, want [SYNA] (US only)", spy.heldA)
	}
	if in.Universe == nil || len(in.Universe.Members) == 0 || slices.ContainsFunc(in.Universe.Members, func(m UniverseMember) bool { return m.Symbol == "SYNA" }) {
		t.Fatalf("universe %+v, want a non-empty universe without SYNA", in.Universe)
	}
	if n := len(spy.cands); n == 0 || spy.cands[n-1] != "SYNA" || slices.Index(spy.cands, "SYNA") != n-1 {
		t.Errorf("candidate lines %v, want SYNA appended once at the end", spy.cands)
	}
	r := l1Rec(t, in, "SYNA")
	if !r.Held || r.LogicStop == nil || *r.LogicStop != LogicStopOperatingTurn || r.LogicStopFiling != "0009000001-25-000002" || len(r.Missing) != 0 {
		t.Errorf("held out-of-universe US SYNA %s, want held operating_loss_turn on 0009000001-25-000002", jsonOf(t, r))
	}
	if c := candOf(t, in, "SYNA"); c.LogicStop == nil || *c.LogicStop != LogicStopOperatingTurn {
		t.Errorf("SYNA candidate logic stop %s, want operating_loss_turn", l1StopText(c.LogicStop))
	}
}
