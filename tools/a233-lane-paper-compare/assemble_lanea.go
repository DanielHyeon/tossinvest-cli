package main

// assemble_lanea.go 는 신호 단계의 레인 A 공시 조립임(design D12 추가 「KR 최신 정기보고서 찾기」 · 「가격 선판정의 사유」, D10 44 · 50, D5).
// 순서: 가격 선판정(laneACheck 의 가격 검사 그대로) → 가격을 통과한 후보만 공시 조회(D10 50 — 떨어진 후보는 공시 호출 0)
// → 채점(ScoreEvaluate) → CandidateA 의 Item2 · 3 · 4 · 6 · Sector 와 기록(lane_a_scores).
// 판정일(as-of)은 단계 날짜(KR 은 KST, US 는 ET 날짜 — 단계 날짜가 곧 그 시장 현지 날짜): 늦은 실행 · 메우기에서 그날 뒤 공시를 섞지 않음.
// 종목 하나의 결정적 실패(모양 · 보고서 없음 · 값 결측 · 법인코드 · CIK 없음)는 그 종목만 결측으로 두고 계속함.
// 일시 실패(5xx · 전송 · 시간 초과 · 401 · 403 걸쇠)와 시장 전체에 걸리는 문서(corpCode · 티커 표)의 그 밖 실패는 오류로 돌려 그 단계를 쓰지 않음.
// 한도(상한 인자 · 429 · OpenDART 020 — discLimit)는 단계를 버리지 않고 다 못 받은 종목을 refresh_deferred 로 씀(사람 결정 D10 72):
// 받는 순서는 보유 종목 먼저 · 그다음 후보 순위, 판정 문서를 다 받은 뒤 Form 4. 기록 순서는 받는 순서와 무관하게 후보 순위 순(한도에 안 닿은 실행의 바이트 불변).
// 메우기 단계(공급자가 정함 — ds.backfill)는 캐시만 읽고 없는 문서는 <문서>_backfill_no_original 결측.
// US 는 실적 구간(USEarningsWindow)과 Form 4 기록도 붙임(assemble_us.go — 가격 통과 후보만).

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// disclosureGapResponseFormat 은 공시 문서를 읽을 수 없어서 생긴 결측의 표지 · 신호 사유임(사람 결정 D10 71 — 보고서 라벨 「응답 형식 오류」).
const disclosureGapResponseFormat = "response_format_error"

// disclosureGapBackfill 은 메우기 단계에서 그 단계 날짜의 저장된 원문이 없어 생긴 결측의 표지 · 신호 사유임(사람 결정 D10 72 — 「없으면 그 날짜는 결측으로 표기」).
// 문서 단위 사유는 <문서>_backfill_no_original(공시 세션이 캐시만 읽다가 못 찾은 문서).
const disclosureGapBackfill = "backfill_no_original"

// disclosureGapDeferred 는 앞으로 도는 단계가 공시 한도(상한 인자 · 429)에 닿아 그 종목 문서를 다 받지 못한 표지 · 신호 사유임(D10 72 — 리포트 「갱신 못 함」).
const disclosureGapDeferred = "refresh_deferred"

// disclosureGapReasons 는 CandidateA · CandidateB 의 DisclosureGap 허용 목록임(W2b 하나 + W2c 둘 — 레인 B 도 같은 목록, state.go 단계 입력 검사). 밖의 값은 단계 입력 검사가 거절함.
var disclosureGapReasons = []string{disclosureGapResponseFormat, disclosureGapBackfill, disclosureGapDeferred}

// laneADisc 는 레인 A 공시 조립기임(레인 A 만 — 레인 B 까지 채우는 조립기는 assemble_laneb.go laneABDisc). Lanes 는 (true, false).
type laneADisc struct{}

func (laneADisc) Lanes() (bool, bool) { return true, false }

func (laneADisc) Assemble(ctx context.Context, ds *discSession, in *StageInput) error {
	return assembleLaneA(ctx, ds, in)
}

// laneAPriceScreen 은 공시를 받기 전 가격만으로 정해지는 레인 A 사유임("" = 가격 통과).
// 판정 함수를 공시 필드 nil 로 그대로 부름 — 같은 가격 함수 · 같은 순서이고, 가격을 통과하면 첫 공시 검사가 input_missing 을 냄(lanea.go laneACheck).
func laneAPriceScreen(c *dayCtx, sym string) string {
	if why := laneACheck(c, CandidateA{Symbol: sym}, &CandidateSignal{}); why != "input_missing" {
		return why
	}
	return ""
}

// laneASlot 은 가격 통과 후보 하나의 조립 결과임 — 받는 순서와 기록 순서를 떼어 놓으려고 후보 순위 자리에 모아 둠.
type laneASlot struct {
	rec    LaneAScore
	sub    EdgarSubmissions
	subWhy string // US submissions 결측 사유(빈 값 = 받음) — 실적 구간 · Form 4 를 건너뜀
	earn   []EarnRecord
	f4     Form4Result
	src    []SourceRecord // 판정 문서 출처
	f4src  []SourceRecord // Form 4 출처
}

// assembleLaneA 는 in 의 레인 A 후보에 공시 필드를 채우고 lane_a_scores 를 적음. 가격 통과 후보가 없으면 공시 호출 0.
func assembleLaneA(ctx context.Context, ds *discSession, in *StageInput) error {
	c, err := newDayCtx(in.Day, RegimeResult{})
	if err != nil {
		return err // SignalPhase 도 같은 입력에서 실패함(구조 결함) — 쓰지 않음
	}
	var pass []int
	for i, cand := range in.Day.CandidatesA {
		// 후보군 밖 줄(공급자가 붙인 계좌 A 보유 종목 — L1)은 점수를 매기지 않음: 신규 매수 대상이 아니고 논리 손절 문서만 받음(assemble_lanea_logic.go).
		if laneAInUniverse(in.Universe, cand.Symbol) && laneAPriceScreen(c, cand.Symbol) == "" {
			pass = append(pass, i)
		}
	}
	in.LaneAScores = []LaneAScore{}
	if in.Day.Market == MarketUS {
		in.Earnings, in.Form4 = []EarnRecord{}, []Form4Result{} // 기록됨 · 0건(가격 통과 0 이어도) — KR 은 nil(기록 없음) 그대로
	}
	if len(pass) == 0 {
		return nil
	}
	if ds == nil {
		return errors.New("a233: lane A needs a disclosure session (run opens it)")
	}
	m, day := in.Day.Market, in.Day.Date
	fut := &usFuture{ds: ds, day: day}
	// US 미래 거래일(공식 달력 — 가격 쪽)은 EDGAR 호출보다 먼저 받음: 달력 일시 실패면 EDGAR 호출 0 으로 단계 미기록(EDGAR 예산을 헛되이 쓰지 않음).
	// 메우기 단계도 받음(가격 쪽 — 공시 실호출 0 규칙 밖).
	if m == MarketUS {
		if _, err := fut.get(); err != nil {
			return fmt.Errorf("a233: lane A %s %s future trading days: %w", m, day, err)
		}
	}
	var ids map[string]string // KR 종목코드 → 법인코드
	var ciks map[string]int   // US 티커 → CIK
	table := discDocCorpCode
	if m == MarketKR {
		ids, err = ds.dartCorpCodes(ctx, day)
	} else {
		table = discDocTickers
		ciks, err = ds.edgarTickers(ctx, day)
	}
	src := ds.take()
	if err != nil {
		// 시장 전체 표: 한도면 가격 통과 후보 전원 refresh_deferred, 메우기 원문 없음이면 전원 <표>_backfill_no_original(단계는 씀).
		// 그 밖 실패는 종류와 무관하게 단계를 쓰지 않음 — 결정적 실패로 보면 전 후보가 결측으로 한 번만 쓰는 단계에 굳음.
		why := ""
		if discLimit(err) {
			why = disclosureGapDeferred
		} else if w, ok := discMissReason(table, err); ok && discBackfillMiss(w) {
			why = w
		} else {
			return fmt.Errorf("a233: lane A %s %s %s: %w", m, day, table, err)
		}
		for _, i := range pass {
			cand := &in.Day.CandidatesA[i]
			rec := laneAWhole(cand.Symbol, why, m)
			rec.apply(cand)
			in.LaneAScores = append(in.LaneAScores, rec)
			if m == MarketUS {
				in.Form4 = append(in.Form4, Form4Result{Symbol: cand.Symbol, Status: Form4StatusUnavailable, Reason: why})
			}
		}
		return nil
	}
	slots := make([]laneASlot, len(pass))
	order := laneAFetchOrder(in.Day.CandidatesA, pass, ds.held)
	// 1) 판정 문서(채점 · US 실적 구간) — 보유 종목 먼저. 한도 뒤에도 캐시로 끝낼 수 있는 종목은 채점함(호출 0).
	for _, k := range order {
		cand := &in.Day.CandidatesA[pass[k]]
		price, ok := laneAClose(in.Day, cand.Symbol)
		if !ok {
			// 방어용, 도달 경로 없음 — 가격 선판정(seriesAt)이 D 봉이 있는 종목만 통과시킴.
			return fmt.Errorf("a233: lane A %s %s: D close missing after price screen", m, cand.Symbol)
		}
		sl := &slots[k]
		if m == MarketKR {
			sl.rec, err = laneAScoreKR(ctx, ds, ids, cand.Symbol, day, price)
		} else {
			sl.rec, sl.sub, sl.subWhy, err = laneAScoreUS(ctx, ds, ciks, cand.Symbol, day, price)
		}
		sl.src = ds.take()
		if err != nil {
			if !discLimit(err) {
				return fmt.Errorf("a233: lane A %s %s %s: %w", m, day, cand.Symbol, err)
			}
			// 일부만 받은 종목도 통째로 「갱신 못 함」 — 부분 문서로 채점하지 않음(조용히 낡은 · 덜 받은 값으로 돌지 않게). 받은 문서는 캐시에 남아 다음 회차가 이어 받음.
			sl.rec, sl.subWhy, sl.src = laneAWhole(cand.Symbol, disclosureGapDeferred, m), disclosureGapDeferred, nil
			continue
		}
		if m == MarketUS && sl.subWhy == "" {
			future, _ := fut.get() // 위에서 이미 받음(오류면 거기서 멈춤)
			cand.USEarningsWindow, sl.earn, sl.rec.USEarnings = usEarnings(cand.Symbol, sl.sub, day, in.Day.TradingDays, future)
		} else if m == MarketUS {
			sl.rec.USEarnings = sl.subWhy
		}
	}
	// 2) Form 4(기록만 — design D5) — 판정 문서를 다 받은 뒤, 같은 받는 순서. 한도 · 일시 실패는 그 종목 Form 4 만 확인 불가(edgarForm4).
	if m == MarketUS {
		for _, k := range order {
			sl := &slots[k]
			sym := in.Day.CandidatesA[pass[k]].Symbol
			if sl.subWhy != "" {
				sl.f4 = Form4Result{Symbol: sym, Status: Form4StatusUnavailable, Reason: sl.subWhy}
				continue
			}
			if sl.f4, err = ds.edgarForm4(ctx, sym, ciks[sym], sl.sub, day); err != nil {
				return fmt.Errorf("a233: lane A %s %s %s form 4: %w", m, day, sym, err)
			}
			sl.f4src = ds.take()
		}
	}
	// 3) 기록은 후보 순위 순(받는 순서와 무관 — W2b 와 같은 바이트): 점수 · 실적 기록 · Form 4 · 출처(표 → 종목마다 판정 문서 · Form 4).
	for k, i := range pass {
		sl := &slots[k]
		sl.rec.apply(&in.Day.CandidatesA[i])
		in.LaneAScores = append(in.LaneAScores, sl.rec)
		if m == MarketUS {
			in.Earnings = append(in.Earnings, sl.earn...)
			in.Form4 = append(in.Form4, sl.f4)
		}
		src = append(append(src, sl.src...), sl.f4src...)
	}
	in.Sources = append(in.Sources, src...)
	return nil
}

// laneAWhole 은 종목 하나를 통째로 결측(why 하나 · 점수 없음)으로 둔 기록임 — 한도(refresh_deferred) · 시장 전체 표 메우기 원문 없음.
// US 는 실적 까닭도 같은 사유(실적 구간 nil — 판정 문서를 못 봄).
func laneAWhole(sym, why string, m Market) LaneAScore {
	r := LaneAScore{Symbol: sym, Missing: []string{why}}
	if m == MarketUS {
		r.USEarnings = why
	}
	return r.done()
}

// laneAFetchOrder 는 가격 통과 후보(pass 의 자리)를 받는 순서로 늘어놓음: 보유 · 대기 종목 먼저(그 안은 후보 순위), 그다음 나머지 후보 순위
// (사람 결정 D10 72 — 「보유 종목 먼저 갱신, 신규 후보는 다음 회차」).
func laneAFetchOrder(cands []CandidateA, pass []int, held []string) []int {
	order := make([]int, 0, len(pass))
	for _, first := range []bool{true, false} {
		for k, i := range pass {
			if slices.Contains(held, cands[i].Symbol) == first {
				order = append(order, k)
			}
		}
	}
	return order
}

// laneAClose 는 그 종목 D 봉의 종가 원문임(관측가 — design D12 추가 「관측가 = D 일 종가」).
func laneAClose(d DayInput, sym string) (string, bool) {
	bars := d.Daily[sym]
	for i := len(bars) - 1; i >= 0; i-- {
		if dd, err := dailyDate(markets[d.Market], bars[i].Timestamp); err == nil && dd == d.Date {
			return bars[i].Close, true
		}
	}
	return "", false
}

// apply 는 채점 결과를 후보 필드에 옮김. 채점된 항목만 채우고 결측 항목 · 업종은 nil(→ input_missing, 0 으로 채우지 않음).
// 결측 사유가 공시 쪽 사정이면 표지를 붙임(laneAGap — 그 후보의 nil 항목은 input_missing 이 아니라 그 표지가 신호 사유).
func (r LaneAScore) apply(c *CandidateA) {
	c.Sector = r.Sector
	if g := laneAGap(r.Missing); g != "" {
		c.DisclosureGap = g
	}
	if r.Score == nil {
		return
	}
	for _, it := range r.Score.Items {
		if it.Status != ScoreStatusScored {
			continue
		}
		p := *it.Points
		switch it.Item {
		case 2:
			c.Item2 = &p
		case 3:
			c.Item3 = &p
		case 4:
			c.Item4 = &p
		case 6:
			c.Item6 = &p
		}
	}
}

// laneAGap 은 결측 사유들의 후보 표지임. 우선순위: refresh_deferred(그 종목 문서를 다 못 받음 — 다른 사유는 부분 결과)
// > response_format_error(D10 71) > backfill_no_original(D10 72). 뒤 둘이 겹치는 것은 메우기에서 캐시 원문 하나는 해석 불가 · 다른 하나는 없을 때뿐(구현자 해석 —
// 해석 불가는 원문이 있는데 못 읽은 것이라 더 구체적인 사정으로 봄).
func laneAGap(missing []string) string {
	switch {
	case slices.Contains(missing, disclosureGapDeferred):
		return disclosureGapDeferred
	case slices.ContainsFunc(missing, discFormatMiss):
		return disclosureGapResponseFormat
	case slices.ContainsFunc(missing, discBackfillMiss):
		return disclosureGapBackfill
	}
	return ""
}

// discMissReason 은 결정적 실패의 기록 사유(<문서>_<사유>)임 — 일시 실패면 ok=false(호출자가 오류로 돌려줌).
func discMissReason(doc string, err error) (string, bool) {
	if discTransient(err) {
		return "", false
	}
	var de *discError
	errors.As(err, &de) // discTransient 가 false 면 *discError 임
	return doc + "_" + de.Reason, true
}

// score 는 채점하고 항목 결측 사유를 더함. 채점 함수 오류(값 모양 · 같은 보고서 둘)는 그 종목 결측.
// 항목 2 · 3 · 4 가 읽은 값들을 돌려줌 — 오류면 Score 가 nil 이라 읽은 목록을 거기서 꺼낼 수 없음(근거 기록은 오류여도 남겨야 함, D10 166).
func (r *LaneAScore) score(in ScoreInput) []ValFact {
	res, err := ScoreEvaluate(in)
	if err != nil {
		r.Missing = append(r.Missing, "score_error")
		return res.Read
	}
	r.Score = &res
	for _, it := range res.Items {
		if it.Status == ScoreStatusMissing {
			r.Missing = append(r.Missing, fmt.Sprintf("item%d_%s", it.Item, it.Reason))
		}
	}
	return res.Read
}

// done 은 결측 사유를 정렬 · 중복 제거함(빈 목록 = 항목 2 · 3 · 4 · 6 과 업종을 다 채움).
// 빈 사유(사유 없는 배당 결측 — 방어용, 해석기는 늘 사유를 줌)는 버림: 그때도 채점이 item6_input_missing 을 남김.
func (r LaneAScore) done() LaneAScore {
	r.Missing = slices.DeleteFunc(r.Missing, func(s string) bool { return s == "" })
	if r.Missing == nil {
		r.Missing = []string{}
	}
	slices.Sort(r.Missing)
	r.Missing = slices.Compact(r.Missing)
	return r
}

// ---- KR ----

// krReprtOf 는 보고서 종류 → OpenDART 보고서 코드임.
var krReprtOf = map[string]string{ValKindFY: dartReprtFY, ValKindQ3: dartReprtQ3, ValKindH1: dartReprtH1, ValKindQ1: dartReprtQ1}

// krPeriodic 은 종목 하나의 KR 정기보고서 묶음임(단계 날짜까지 접수된 것만). 레인 B(W3)도 같은 묶음 · 같은 캐시를 씀.
type krPeriodic struct {
	corp             string
	latestY, latestQ int
	reports          map[string]DiscReport // "연도/종류" → 보고서
	sameDayFY        int                   // 접수번호 날짜가 단계 날짜와 같아 값으로는 쓰지 않은 사업보고서의 가장 최근 연도(0 = 없음) — 감사의견 연도만 씀(design D10 171)
}

// krFiledBy 는 정기보고서를 단계 날짜에 쓸 수 있는지임 — 접수번호 날짜가 단계 날짜 **앞**이어야 함(당일 접수분은 다음 단계부터, krFiledBefore).
func krFiledBy(r DiscReport, day string) bool {
	return krFiledBefore(r.Report.FilingID, day)
}

// krReport 는 (연도, 보고서 코드) 하나를 읽음. 결과: 있음 · 없음(013 또는 단계 날짜 뒤 접수) · 결정적 실패 사유 · 일시 실패 오류.
func (p *krPeriodic) krReport(ctx context.Context, ds *discSession, year int, reprt, day string) (bool, string, error) {
	r, noData, err := ds.dartFinancials(ctx, p.corp, year, reprt, day)
	if err != nil {
		why, ok := discMissReason(discDocFnltt, err)
		if !ok {
			return false, "", err
		}
		return false, why, nil
	}
	if noData || !krFiledBy(r, day) {
		// 당일 접수 사업보고서는 값으로는 내일부터 쓰지만 감사의견(제동)은 오늘 봐야 해서 연도만 적어 둠. 013 은 접수번호가 비어 걸리지 않음.
		if reprt == dartReprtFY && krFiledOnOrBefore(r.Report.FilingID, day) {
			p.sameDayFY = max(p.sameDayFY, year)
		}
		return false, "", nil
	}
	p.reports[fmt.Sprintf("%d/%s", year, r.Report.Kind)] = r
	return true, "", nil
}

// krLatestOrder 는 최신 정기보고서를 찾는 순서임(design D12 추가 — 사업 → 3분기 → 반기 → 1분기).
var krLatestOrder = []struct {
	kind string
	q    int
}{{ValKindFY, 4}, {ValKindQ3, 3}, {ValKindH1, 2}, {ValKindQ1, 1}}

// loadKRPeriodic 은 최신 정기보고서를 찾고(krLatest), 채점 읽기 함수가 요구하는 보고서만 더 받음. why 가 비어 있지 않으면 그 종목은 결측(최신을 못 정함).
// 레인 B(필터 · 적정가)가 읽는 보고서는 채점이 읽는 보고서 안에 듦(시험 TestLaneBNeedsWithinScoreNeeds) — 같은 묶음을 씀.
func loadKRPeriodic(ctx context.Context, ds *discSession, corp, day string) (krPeriodic, []string, error) {
	p, why, err := krLatest(ctx, ds, corp, day)
	if err != nil || why != nil {
		return p, why, err
	}
	var missing []string
	for _, need := range scoreNeededReports(p.latestY, p.latestQ) {
		if _, have := p.reports[fmt.Sprintf("%d/%s", need.year, need.kind)]; have {
			continue
		}
		// 단계 날짜 뒤 접수 · 013 은 없는 보고서로 둠(채점이 그 항목을 결측으로 적음). 결정적 실패는 사유를 남김.
		if _, why, err := p.krReport(ctx, ds, need.year, krReprtOf[need.kind], day); err != nil {
			return p, nil, err
		} else if why != "" {
			missing = append(missing, why)
		}
	}
	return p, missing, nil
}

// krLatest 는 최신 정기보고서 하나만 찾음(단계 날짜의 연도 → 전년, 각 사업 → 3분기 → 반기 → 1분기, 접수일 ≤ 단계 날짜인 첫 보고서).
// why 가 비어 있지 않으면 최신을 못 정함(해석 불가 · 정기보고서 없음). 레인 B 비교 기업(최근 분기말 부채 · 자본만 — D10 65)은 이것만 씀.
func krLatest(ctx context.Context, ds *discSession, corp, day string) (krPeriodic, []string, error) {
	p := krPeriodic{corp: corp, reports: map[string]DiscReport{}}
	y0, err := strconv.Atoi(day[:4])
	if err != nil {
		return p, nil, fmt.Errorf("a233: stage day %q", day) // 방어용, 도달 경로 없음 — run 인자 검사가 날짜 모양을 봄
	}
	for _, y := range []int{y0, y0 - 1} {
		for _, k := range krLatestOrder {
			found, why, err := p.krReport(ctx, ds, y, krReprtOf[k.kind], day)
			if err != nil {
				return p, nil, err
			}
			if why != "" {
				// 더 최근 보고서가 해석 불가면 더 오래된 것을 최신으로 고르지 않음(조용히 낡은 값으로 채점하지 않게).
				return p, []string{why}, nil
			}
			if found {
				p.latestY, p.latestQ = y, k.q
				return p, nil, nil
			}
		}
	}
	return p, []string{"no_periodic_report"}, nil
}

// latest 는 최신 보고서임(latestQ > 0 일 때만 부름).
func (p krPeriodic) latest() ValReport {
	return p.reports[fmt.Sprintf("%d/%s", p.latestY, valKindOf(p.latestQ))].Report
}

func (p krPeriodic) list() []ValReport {
	keys := make([]string, 0, len(p.reports))
	for k := range p.reports {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]ValReport, 0, len(keys))
	for _, k := range keys {
		out = append(out, p.reports[k].Report)
	}
	return out
}

type scoreNeed struct {
	year int
	kind string
}

// scoreNeededReports 는 (최신 연도, 분기)에서 채점 항목 2 · 3 · 4 가 읽는 보고서들임 — 보고서 없이 채점을 한 번 돌려 결측 이름표(「연도/종류 항목」,
// valuation.go valReader.read)를 모음. 읽기 규칙(전년 동기 · TTM · 분기 단독 차감)을 여기서 다시 쓰지 않으려고 기존 읽기 함수에 물음.
func scoreNeededReports(y, q int) []scoreNeed {
	res, err := ScoreEvaluate(ScoreInput{LatestFiscalYear: y, LatestQuarter: q, ObservedPrice: "1"})
	if err != nil {
		return nil // 방어용, 도달 경로 없음 — q 는 krLatestOrder · edgarKinds 의 1~4, 관측가 "1" 은 양수
	}
	seen := map[scoreNeed]bool{}
	var out []scoreNeed
	for _, it := range res.Items {
		for _, label := range it.Missing {
			head, _, _ := strings.Cut(label, " ")
			ys, kind, ok := strings.Cut(head, "/")
			if !ok {
				continue // 항목 6 의 "dps" — 보고서가 아님
			}
			yy, err := strconv.Atoi(ys)
			if err != nil {
				continue // 방어용, 도달 경로 없음 — 이름표는 「%d/%s %s」
			}
			n := scoreNeed{yy, kind}
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	slices.SortFunc(out, func(a, b scoreNeed) int {
		if a.year != b.year {
			return b.year - a.year
		}
		return strings.Compare(a.kind, b.kind)
	})
	return out
}

// laneAScoreKR 은 KR 종목 하나의 채점임: 공통 공시 묶음(loadKRStock — 법인코드 → 정기보고서 → 업종 → 주당 배당) → 채점.
func laneAScoreKR(ctx context.Context, ds *discSession, ids map[string]string, sym, day, price string) (LaneAScore, error) {
	rec := LaneAScore{Symbol: sym}
	d, err := loadKRStock(ctx, ds, ids, sym, day)
	if err != nil {
		return rec, err
	}
	rec.Missing = append(rec.Missing, d.missing...)
	if d.industry != nil {
		rec.setSector(*d.industry, finDivision)
	}
	if d.p.latestQ == 0 {
		return rec.done(), nil
	}
	rec.Latest = fmt.Sprintf("%d %s", d.p.latestY, valKindOf(d.p.latestQ))
	if d.dps != nil {
		rec.DPSBasis = d.dpsBasis
	}
	rec.score(ScoreInput{Symbol: sym, LatestFiscalYear: d.p.latestY, LatestQuarter: d.p.latestQ, Reports: d.p.list(), DPS: d.dps, ObservedPrice: price})
	return rec.done(), nil
}

// krStockDocs 는 KR 종목 하나의 공통 공시 묶음임 — 레인 A 채점과 레인 B 필터 · 적정가가 같은 문서 · 같은 캐시를 씀.
// missing 은 문서 결측 사유(<문서>_<사유> · corp_code_absent · company_no_data · dps_*), industry 는 기업개황 업종 코드 원문(nil = 못 받음).
type krStockDocs struct {
	corp     string
	p        krPeriodic
	industry *string
	dps      *ValFact
	dpsBasis string
	dpsYear  int // 직전 사업보고서 연도(최신 보고서가 있을 때만)
	missing  []string
}

// loadKRStock 은 법인코드 → 정기보고서 묶음 → 업종(기업개황) → 주당 배당(D10 44)을 받음. 결정적 실패는 missing, 일시 실패는 오류.
func loadKRStock(ctx context.Context, ds *discSession, ids map[string]string, sym, day string) (krStockDocs, error) {
	var d krStockDocs
	corp, ok := ids[sym]
	if !ok {
		d.missing = append(d.missing, "corp_code_absent")
		return d, nil
	}
	d.corp = corp
	p, why, err := loadKRPeriodic(ctx, ds, corp, day)
	if err != nil {
		return d, err
	}
	d.p = p
	d.missing = append(d.missing, why...)
	co, noData, err := ds.dartCompany(ctx, corp, day)
	switch {
	case err != nil:
		w, ok := discMissReason(discDocCompany, err)
		if !ok {
			return d, err
		}
		d.missing = append(d.missing, w)
	case noData:
		d.missing = append(d.missing, "company_no_data")
	default:
		d.industry = &co.IndustryCode
	}
	if p.latestQ == 0 {
		return d, nil
	}
	// 직전 연도 주당 배당 = 단계 날짜까지 접수된 가장 최근 사업보고서의 연도(최신이 사업보고서면 그 해, 아니면 전년).
	d.dpsYear = p.latestY - 1
	if p.latestQ == 4 {
		d.dpsYear = p.latestY
	}
	r, noData, err := ds.dartDPS(ctx, corp, d.dpsYear, day)
	switch {
	case err != nil:
		w, ok := discMissReason(discDocAlot, err)
		if !ok {
			return d, err
		}
		d.missing = append(d.missing, w)
	case noData:
		d.missing = append(d.missing, "dps_report_absent")
	case r.DPS == nil:
		d.missing = append(d.missing, r.DPSReason)
	case !krFiledBefore(r.DPS.FilingID, day): // 값 문서 — 당일 접수분도 이 사유(글자는 그대로, design D10 151)
		d.missing = append(d.missing, "dps_filed_after_stage")
	default:
		d.dps, d.dpsBasis = r.DPS, r.DPSBasis
	}
	return d, nil
}

// KR 접수일 판정은 둘임(리뷰 C7 — 사람 결정 2026-12-21, design D10 151). 정기보고서 응답에는 접수일(rcept_dt)이 없어 접수번호 앞 8자리를 쓰는데,
// 그 날짜는 접수일보다 하루 이를 수 있음(공시 목록 표본 100행 중 4행이 접수번호 날짜 + 1일).
//   - krFiledBefore(엄격, 접수번호 날짜 < 단계 날짜): **값을 주는 문서**(재무 · 배당 · 주식 총수). 당일 접수분은 다음 단계부터 씀 —
//     지난 날짜로 돌린 실행이 그날 아직 공개되지 않은 문서를 쓰지 않게(하루 늦게 볼 뿐 일찍 보지 않음).
//   - krFiledOnOrBefore(느슨, ≤): **제동을 거는 문서**(감사의견 · 전환사채 상세 · 보류 행 · 단위 세기). 좁히면 당일 접수된 비적정 의견 ·
//     발행결정을 하루 늦게 봄 — 사람 결정의 범위 밖이라 바꾸지 않음(D10 151 「열림」).
// 짧은 접수번호는 둘 다 거짓(접수된 것으로 치지 않음).

// krFiledBefore 는 접수번호 앞 8자리가 단계 날짜보다 앞인지임(당일 제외).
func krFiledBefore(filingID, day string) bool {
	return len(filingID) >= 8 && filingID[:8] < strings.ReplaceAll(day, "-", "")
}

// krFiledOnOrBefore 는 접수번호 앞 8자리가 단계 날짜 이하인지임(당일 포함 — 제동 문서만 씀).
func krFiledOnOrBefore(filingID, day string) bool {
	return len(filingID) >= 8 && filingID[:8] <= strings.ReplaceAll(day, "-", "")
}

// setSector 는 업종 코드 앞 2자리를 둠. 빈 코드는 sector_absent, 모양 밖은 sector_invalid(추측하지 않음, design D6).
func (r *LaneAScore) setSector(code string, div func(string) (string, error)) {
	s, err := div(code)
	switch {
	case err != nil:
		r.Missing = append(r.Missing, "sector_invalid")
	case s == "":
		r.Missing = append(r.Missing, "sector_absent")
	default:
		r.Sector = &s
	}
}

// ---- US ----

// usSICDivision 은 SIC 앞 2자리임(parseEdgarSubmissions 가 숫자 4자리만 남기고 그 밖은 "").
func usSICDivision(sic string) (string, error) {
	if sic == "" {
		return "", nil
	}
	return sic[:2], nil
}

var usQuarterOf = map[string]int{ValKindQ1: 1, ValKindH1: 2, ValKindQ3: 3, ValKindFY: 4}

// laneAScoreUS 는 US 종목 하나의 채점임: 티커 → CIK → submissions(SIC) → companyfacts(판정일 = 단계 날짜) → 채점.
// 최신 정기보고서는 companyfacts 가 단계 날짜까지 접수로 남긴 보고서 중 (회계연도, 종류)가 가장 늦은 것.
// submissions 와 그 결측 사유(cik_absent · submissions_<사유>, 빈 값 = 받음)도 돌려줌 — 실적 구간 · Form 4 가 같은 문서를 씀(assemble_us.go).
func laneAScoreUS(ctx context.Context, ds *discSession, ciks map[string]int, sym, day, price string) (LaneAScore, EdgarSubmissions, string, error) {
	rec := LaneAScore{Symbol: sym}
	cik, ok := ciks[sym]
	if !ok {
		rec.Missing = append(rec.Missing, "cik_absent")
		return rec.done(), EdgarSubmissions{}, "cik_absent", nil
	}
	sub, err := ds.edgarSubmissions(ctx, cik, day)
	subWhy := ""
	if err != nil {
		w, ok := discMissReason(discDocSubmissions, err)
		if !ok {
			return rec, sub, "", err
		}
		rec.Missing = append(rec.Missing, w)
		laneANoteFormat(&rec, discDocSubmissions, err)
		subWhy = w
	} else {
		rec.setSector(sub.SIC, usSICDivision)
	}
	ef, err := ds.edgarCompanyFacts(ctx, cik, day)
	if err != nil {
		w, ok := discMissReason(discDocCompanyFacts, err)
		if !ok {
			return rec, sub, "", err
		}
		rec.Missing = append(rec.Missing, w)
		laneANoteFormat(&rec, discDocCompanyFacts, err)
		return rec.done(), sub, subWhy, nil
	}
	if len(ef.Reports) == 0 {
		rec.Missing = append(rec.Missing, "no_periodic_report")
		return rec.done(), sub, subWhy, nil
	}
	if ef.LatestDropped != "" {
		// 더 늦게 접수된 보고서를 해석이 버림 — 아래 last 는 최신이 아닐 수 있어 채점하지 않음(리뷰 C2). 논리 손절(assemble_lanea_logic.go)과 같은 판정.
		rec.Missing = append(rec.Missing, edgarMissLatestDropped)
		return rec.done(), sub, subWhy, nil
	}
	last := ef.Reports[len(ef.Reports)-1].Report // parseEdgarFacts 가 (회계연도, 종류) 순으로 정렬함
	rec.Latest = fmt.Sprintf("%d %s", last.FiscalYear, last.Kind)
	reports := make([]ValReport, 0, len(ef.Reports))
	for _, r := range ef.Reports {
		reports = append(reports, r.Report)
	}
	if ef.DPS == nil {
		rec.Missing = append(rec.Missing, ef.DPSReason)
	} else {
		rec.DPSBasis = ef.DPSBasis
	}
	read := rec.score(ScoreInput{Symbol: sym, LatestFiscalYear: last.FiscalYear, LatestQuarter: usQuarterOf[last.Kind], Reports: reports, DPS: ef.DPS, ObservedPrice: price, Basis: laneABases(ef.Reports)})
	// 채점이 오류(score_error)로 끝나도 그 앞에서 읽은 값의 근거는 적음 — 예: 음수 주당 배당은 항목 2 · 3 · 4 를 다 읽은 뒤에 거절됨.
	rec.InputNotes = append(rec.InputNotes, laneAInputNotes(ef.Reports, read)...)
	return rec.done(), sub, subWhy, nil
}
