package main

// assemble_laneb.go 는 신호 단계의 레인 B 공시 조립임(KR 전용 — design D12 추가 5 W3b, D10 50 · 65 · 66 · 71 · 72 · 75).
// 받는 대상: 레인 B 열린 포지션 종목(가격 선판정과 무관 — D10 75) ∪ 가격 선판정(laneBPriceScreen)을 통과한 신규 후보(떨어진 신규 후보는 공시 호출 0 — D10 50).
// 받는 순서(D10 72 「보유 종목 먼저」): 시장 전체 문서(corpCode · 전환사채 목록) → 보유 종목 문서 → 비교 기업(후보군 전체, 가격과 무관 — D10 65) → 신규 후보 문서.
// 판정: 종목마다 재무 필터(FinEvaluate, 비교 기업 포함) → FilterPass, 적정가(ValEvaluate, 관측가 = D 종가) → Upside, 논리 손절(LogicStopDecide 한 곳 — logicstop.go, D10 82) → LogicStop.
// 논리 손절 ② 의 권면총액은 목록에 12개월 안 발행결정(또는 「전환사채」 를 포함하지만 같지 않은 이름)이 있는 종목만 발행결정 상세를 받음(없는 종목은 호출 0).
// 실패 구분은 레인 A 조립과 같음: 종목 · 문서 하나의 결정적 실패(모양 · 비 JSON · 없음)는 그 종목만 결측(사유 기록 · 단계 계속),
// 일시 실패(5xx · 전송 · 시간 초과 · 401 · 403 걸쇠)와 시장 전체 문서의 그 밖 실패는 오류(그 단계를 쓰지 않음),
// 한도(discLimit)는 단계를 쓰고 다 못 받은 종목을 통째로 refresh_deferred(비교 기업은 QueryFailed), 메우기(ds.backfill)는 캐시만 읽음.
// 논리 손절 ③ LS1 의 감사의견은 종목마다 최근 사업보고서(주식 총수와 같은 사업연도, 단 당일 접수된 새 사업보고서가 있으면 그 해 — D10 171) 하나를 받음(D10 84 — 보유 · 신규 후보 모두 종목당 1 호출, 같은 날 재개 0).

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// laneABDisc 는 레인 A · B 공시 조립기임(run 이 끼움). Lanes 는 (true, true) — KR run 도 돎(사람 승인 2026-12-24, design D10 169. KR 실호출은 따로 승인받음).
// 순서: 레인 A 논리 손절(L1 — 보유 종목 문서를 가장 먼저 받음, D10 72 「보유 먼저」) → 레인 A 점수(같은 문서는 캐시) → 레인 B.
type laneABDisc struct{}

func (laneABDisc) Lanes() (bool, bool) { return true, true }

func (laneABDisc) Assemble(ctx context.Context, ds *discSession, in *StageInput) error {
	if err := assembleLaneALogic(ctx, ds, in); err != nil {
		return err
	}
	if err := assembleLaneA(ctx, ds, in); err != nil {
		return err
	}
	return assembleLaneB(ctx, ds, in)
}

// laneBHeld 는 직전 원장의 시장 m 레인 B 계좌(B · B-noavg) 열린 포지션 종목임(정렬 · 중복 없음).
// 계좌 A 와 대기 주문만 있는 종목은 넣지 않음(D10 75 Manager — 「보유 종목만」). heldSymbols(세 계좌 · 대기 주문 포함)와 다른 집합.
func laneBHeld(prev Ledger, m Market) []string {
	var out []string
	for _, a := range prev.Accounts {
		if a.ID != AccountB && a.ID != AccountBNoAvg {
			continue
		}
		for _, p := range a.Positions {
			if p.Market == m {
				out = append(out, p.Symbol)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// laneBSlot 은 받는 종목 하나의 조립 재료임.
type laneBSlot struct {
	held    bool
	d       krStockDocs
	shares  *ValFact
	basis   string           // 주식수 근거(D10 43 — 「대체」 이면 SharesSubstituted)
	cb      []DartCBDecision // 12개월 안 발행결정 상세(단계 날짜까지 접수)
	cbOK    bool             // 발행결정을 끝까지 확인함(목록에 없음 · 상세 조회 성공) — false 면 논리 손절 ② 판정 불가
	covered int              // 확인 단위 규칙에서 정정 · 추가본에 덮여 확인된 행 수(cvbdUnits — 관측만, 기록 CBCovered)
	audit   *LogicStopAudit  // 최근 사업보고서 당기 감사의견(단계 날짜까지 접수) — nil 이면 못 읽음(논리 손절 ③ 판정 불가, 까닭은 sl.d.missing)
	whole   string           // 통째 결측 사유(refresh_deferred · 시장 전체 문서 메우기 원문 없음) — 받은 문서를 판정에 쓰지 않음
	src     []SourceRecord   // 그 종목 문서 출처
	rec     LaneBRecord
}

// assembleLaneB 는 in 의 레인 B 후보에 공시 필드를 채우고 기록(lane_b_records · fin_results · shares_substituted · lane_b_calls)을 적음. KR 밖은 아무것도 안 함.
func assembleLaneB(ctx context.Context, ds *discSession, in *StageInput) error {
	if in.Day.Market != MarketKR {
		return nil
	}
	c, err := newDayCtx(in.Day, RegimeResult{})
	if err != nil {
		return err // SignalPhase 도 같은 입력에서 실패함(구조 결함) — 쓰지 않음
	}
	var heldB []string
	if ds != nil {
		heldB = ds.heldB
	}
	var heldIdx, newIdx []int
	for i, cand := range in.Day.CandidatesB {
		switch {
		case slices.Contains(heldB, cand.Symbol):
			heldIdx = append(heldIdx, i) // 가격 선판정을 보지 않음(D10 75)
		case laneBPriceScreen(c, cand.Symbol) == "":
			newIdx = append(newIdx, i)
		}
	}
	calls := &LaneBCalls{}
	in.LaneBCalls, in.FinResults, in.SharesSubstituted = calls, []FinResult{}, []string{}
	if len(heldIdx)+len(newIdx) == 0 {
		return nil
	}
	if ds == nil {
		return errors.New("a233: lane B needs a disclosure session (run opens it)")
	}
	day := in.Day.Date
	dartCalls := func() int { return ds.c.dart.calls }
	slots := map[int]*laneBSlot{}
	for _, i := range heldIdx {
		slots[i] = &laneBSlot{held: true}
	}
	for _, i := range newIdx {
		slots[i] = &laneBSlot{}
	}

	// 1) 시장 전체 문서. 한도면 받을 종목 전원 refresh_deferred, 메우기 원문 없음이면 전원 그 사유(단계는 씀), 그 밖 실패는 단계 미기록(레인 A 의 표와 같은 규칙).
	n := dartCalls()
	doc := discDocCorpCode
	ids, err := ds.dartCorpCodes(ctx, day)
	var cb DartCBList
	if err == nil {
		doc = discDocCBList
		cb, err = ds.dartCBList(ctx, day)
	}
	calls.Market = dartCalls() - n
	src := ds.take()
	if err != nil {
		why := ""
		if discLimit(err) {
			why = disclosureGapDeferred
		} else if w, ok := discMissReason(doc, err); ok && discBackfillMiss(w) {
			why = w
		} else {
			return fmt.Errorf("a233: lane B KR %s %s: %w", day, doc, err)
		}
		for _, sl := range slots {
			sl.whole = why
		}
	} else {
		// 2) 보유 종목 문서 → 3) 비교 기업 → 4) 신규 후보 문서.
		load := func(idx []int, count *int) error {
			for _, i := range idx {
				sl, sym := slots[i], in.Day.CandidatesB[i].Symbol
				n := dartCalls()
				err = laneBLoad(ctx, ds, ids, cb, sl, sym, day)
				*count += dartCalls() - n
				sl.src = ds.take()
				if err != nil {
					if !discLimit(err) {
						return fmt.Errorf("a233: lane B KR %s %s: %w", day, sym, err)
					}
					// 일부만 받은 종목도 통째로 「갱신 못 함」 — 부분 문서로 판정하지 않음(레인 A 와 같음).
					*sl = laneBSlot{held: sl.held, whole: disclosureGapDeferred}
				}
			}
			return nil
		}
		if err := load(heldIdx, &calls.Held); err != nil {
			return err
		}
		var peers []FinPeer
		n := dartCalls()
		if in.Universe != nil && in.Universe.Status == universeStatusOK {
			peers = []FinPeer{}
			for _, mb := range in.Universe.Members {
				p, err := laneBPeer(ctx, ds, ids, mb.Symbol, day)
				if err != nil {
					return fmt.Errorf("a233: lane B KR %s peer %s: %w", day, mb.Symbol, err)
				}
				peers = append(peers, p)
			}
		}
		calls.Peers = dartCalls() - n
		src = append(src, ds.take()...)
		if err := load(newIdx, &calls.Candidates); err != nil {
			return err
		}
		for i := range in.Day.CandidatesB {
			if sl, ok := slots[i]; ok && sl.whole == "" {
				price, _ := laneAClose(in.Day, in.Day.CandidatesB[i].Symbol) // 관측가 = D 종가(레인 A 와 같은 원문). 없으면 "" — 적정가 결측
				if fin := laneBJudge(&in.Day.CandidatesB[i], sl, day, price, cb, peers); fin != nil {
					in.FinResults = append(in.FinResults, *fin)
				}
			}
		}
	}
	// 5) 기록은 후보 순서(받는 순서와 무관 — 레인 A 와 같은 관례). 출처: 시장 전체 · 비교 기업 → 종목마다.
	for i := range in.Day.CandidatesB {
		sl, ok := slots[i]
		if !ok {
			continue
		}
		cand := &in.Day.CandidatesB[i]
		if sl.whole != "" {
			sl.rec = LaneBRecord{Missing: []string{sl.whole}}
		}
		sl.rec.Symbol, sl.rec.Held, sl.rec.LogicStop = cand.Symbol, sl.held, cand.LogicStop
		sl.rec.Missing = laneBDone(sl.rec.Missing)
		cand.DisclosureGap = laneAGap(sl.rec.Missing)
		in.LaneBRecords = append(in.LaneBRecords, sl.rec)
		if sl.basis == DartSharesBasisIssuedSubstitute {
			in.SharesSubstituted = append(in.SharesSubstituted, cand.Symbol)
		}
		src = append(src, sl.src...)
	}
	in.Sources = append(in.Sources, src...)
	return nil
}

// laneBDone 은 결측 사유를 정렬 · 중복 제거함(빈 목록 = 공시 필드를 다 채움). 빈 사유는 버림(LaneAScore.done 과 같은 관례).
func laneBDone(m []string) []string {
	return LaneAScore{Missing: m}.done().Missing
}

// laneBLoad 는 레인 B 종목 하나의 문서를 sl 에 채움: 공통 묶음(loadKRStock — 정기보고서 · 업종 · 주당 배당) + 주식 총수(직전 사업보고서, D10 43)
// + 감사의견(최근 사업보고서 — 당일 접수분 포함, D10 84 ③ · 171) + 전환사채 발행결정 상세(목록에 그 종목 행이 있을 때만 — D10 82 ②). 결정적 실패는 sl.d.missing, 일시 실패 · 한도는 오류.
func laneBLoad(ctx context.Context, ds *discSession, ids map[string]string, cb DartCBList, sl *laneBSlot, sym, day string) error {
	d, err := loadKRStock(ctx, ds, ids, sym, day)
	sl.d = d
	if err != nil || d.p.latestQ == 0 {
		return err // 정기보고서가 없으면 적정가 · 논리 손절 모두 판정 불가 — 더 받지 않음
	}
	sh, at, noData, err := ds.dartShares(ctx, d.corp, d.dpsYear, day)
	switch {
	case err != nil:
		w, ok := discMissReason(discDocShares, err)
		if !ok {
			return err
		}
		sl.d.missing = append(sl.d.missing, w)
	case noData:
		sl.d.missing = append(sl.d.missing, "shares_report_absent")
	case !krFiledBefore(sh.FilingID, day): // 값 문서(적정가의 분모) — 당일 접수분도 이 사유(design D10 151)
		sl.d.missing = append(sl.d.missing, "shares_filed_after_stage")
	default:
		if pick := dartValShares(sh, at); pick.Shares != nil {
			sl.shares, sl.basis = pick.Shares, pick.Basis
		} else {
			sl.d.missing = append(sl.d.missing, pick.Missing)
		}
	}
	// 감사의견: 단계 날짜 뒤 접수(정정본 등)는 미래 정보라 쓰지 않음, 013 · 결정적 실패는 못 읽음(③ 판정 불가 — 매도 없음).
	// 연도: 새 사업보고서가 단계 날짜 당일에 접수됐으면 그 해로 물음 — dpsYear 는 당일 접수분을 뺀 연도라, 그대로 쓰면 새 비적정 의견을 하루 늦게 봄(design D10 171).
	// 그 해 의견이 없거나 못 읽으면 결측으로 둠(지난해 의견으로 되돌아가면 새 보고서를 확인하지 않은 채 통과시킴).
	a, noData, err := ds.dartAudit(ctx, d.corp, max(d.dpsYear, d.p.sameDayFY), day)
	switch {
	case err != nil:
		w, ok := discMissReason(discDocAudit, err)
		if !ok {
			return err
		}
		sl.d.missing = append(sl.d.missing, w)
	case noData:
		sl.d.missing = append(sl.d.missing, "audit_report_absent")
	case a.FilingID != "" && !krFiledOnOrBefore(a.FilingID, day):
		sl.d.missing = append(sl.d.missing, "audit_filed_after_stage")
	default:
		// 행이 없으면 접수번호도 없음 — 판정은 확인 불가(audit_rows_absent)라 매도가 되지 않음.
		v := dartAuditCurrentVerdict(a)
		sl.audit = &LogicStopAudit{Outcome: string(v.Outcome), Reason: v.Unconfirmed, Word: v.NonCleanWord, Sentence: v.OpinionSentence, FilingID: v.FilingID}
	}
	// 목록에 발행결정이 없고 애매한 이름도 없으면 「12개월 발행결정 없음」 확인 끝(호출 0).
	listed := len(cb.Filings[sym]) > 0
	if !listed && len(cb.Held[sym]) == 0 {
		sl.cbOK = true
		return nil
	}
	bgn, end, err := dartCBWindow(day)
	if err != nil {
		return err
	}
	decs, noData, err := ds.dartCBDecisions(ctx, d.corp, bgn, end, day)
	if err != nil {
		w, ok := discMissReason(discDocCvbd, err)
		if !ok {
			return err
		}
		sl.d.missing = append(sl.d.missing, w)
		return nil
	}
	for _, x := range decs {
		if krFiledOnOrBefore(x.FilingID, day) { // 단계 날짜 뒤 접수(정정본 등)는 미래 정보라 쓰지 않음
			sl.cb = append(sl.cb, x)
		}
	}
	got := map[string]bool{} // 단계 날짜 이하 상세의 접수번호(한 공시가 상세 여러 행이어도 한 번)
	for _, x := range sl.cb {
		got[x.FilingID] = true
	}
	// 보류 행(이름이 애매 — 무슨 공시인지 모름)은 자기 접수번호의 상세가 와야 확인됨(사람 회신 2026-12-15 4번 · D10 128 (라)). 덮기 대상이 아니고,
	// 발행결정 행이 같이 있는 종목도 같음. 단위 규칙 사유와 따로 실음(한 종목에 둘 다 서면 둘 다 — 셈이 가려지지 않게).
	heldOK := true
	for _, id := range cb.Held[sym] {
		if krFiledOnOrBefore(id, day) && !got[id] {
			heldOK = false
		}
	}
	if !heldOK {
		sl.d.missing = append(sl.d.missing, cvbdHeldUnconfirmed)
	}
	if listed && (noData || len(sl.cb) == 0) {
		// 목록은 발행결정이 있다는데 상세가 없음 — 규모를 모르는 건이 있는 셈이라 판정 불가(없음으로 바꾸지 않음).
		sl.d.missing = append(sl.d.missing, "cvbd_unmatched")
		return nil
	}
	// 확인 단위 규칙(사람 회신 2026-12-15 「가」 + 접수일 조건, D10 128 · 129) — 옛 「서로 다른 상세 수 ≥ 원 공시 수」 대조를 대체함(둘을 나란히 두지 않음).
	// 상세 응답에는 총건수 · 쪽이 없어 이 대조가 잘림을 잡는 유일한 그물. sl.cb 의 행은 그대로 판정에 넘김(목록에 없는 접수번호의 상세 포함).
	covered, ok := cvbdUnits(cb.Filings[sym], cb.Originals[sym], got, day)
	if !ok {
		sl.d.missing = append(sl.d.missing, cvbdDetailIncomplete)
		return nil
	}
	sl.covered = covered
	sl.cbOK = heldOK
	return nil
}

// cvbdRow 는 확인 단위 규칙이 훑는 발행결정 목록 행 하나임. date = 목록 접수일(YYYY-MM-DD), num = 접수번호를 숫자로 읽은 값.
type cvbdRow struct {
	date         string
	id           string
	num          uint64
	head, detail bool // head = 대괄호 머리 행(정정 · 추가본), detail = 그 접수번호의 상세가 옴
}

// cvbdRowCmp 는 (목록 접수일, 접수번호 숫자) 오름차순 비교임. 접수번호는 문자열이 아니라 숫자로 비교함(자릿수가 늘어도 순서가 깨지지 않게 — 사람 조건 D10 129).
// 같은 날은 접수번호로 가름: 접수일만 보면 같은 날의 상세 없는 머리 행 둘이 서로를 덮는 고리가 생김(D10 128 (나) — 사람 승인).
func cvbdRowCmp(a, b cvbdRow) int {
	if c := strings.Compare(a.date, b.date); c != 0 {
		return c
	}
	return cmp.Compare(a.num, b.num)
}

// cvbdUnits 는 확인 단위 규칙임: 목록에 어느 원 공시의 정정본인지 알 칸이 없어 「어떻게 묶어도 미확인」 일 때만 ok 거짓(판정 불가).
//   - 대상 = 단계 날짜 이하(접수번호 앞 8자리 — 상세 쪽과 같은 기준) 발행결정 행, 접수번호로 중복을 걷음(같은 행이 창 · 쪽에 거듭 나와도 판정이 같게).
//   - (접수일, 접수번호) 늦은 행부터 훑음: 상세 없는 행은 자기보다 늦은 머리 행 하나가 덮어야 함. 머리 행 하나는 한 행만 덮고,
//     덮는 머리 행도 상세가 없으면 다시 덮여야 함(사슬의 끝은 상세가 있는 행). 남은 덮개 수 avail 하나로 셈 — 자기는 자기를 못 덮으므로
//     「상세 확인 → 머리 행이면 avail+1」 순서.
//   - covered = 덮여서 넘어간 행 수(관측만 — 판정에 안 씀). 숫자로 못 읽는 접수번호는 판정 불가 쪽으로 닫음(조용히 0 으로 두지 않음).
//
// 못 잡는 꼴(장치로만 드러냄 — D10 128 (다)): 원 공시보다 같거나 늦게 접수된 무관한 정정본 + 잘린 상세.
func cvbdUnits(filings []FinFiling, originals []string, got map[string]bool, day string) (covered int, ok bool) {
	orig := map[string]bool{}
	for _, id := range originals {
		orig[id] = true
	}
	seen := map[string]bool{}
	var rows []cvbdRow
	for _, f := range filings {
		if !krFiledOnOrBefore(f.FilingID, day) || seen[f.FilingID] {
			continue
		}
		seen[f.FilingID] = true
		n, err := strconv.ParseUint(f.FilingID, 10, 64)
		if err != nil {
			return 0, false
		}
		rows = append(rows, cvbdRow{date: f.Date, id: f.FilingID, num: n, head: !orig[f.FilingID], detail: got[f.FilingID]})
	}
	slices.SortFunc(rows, func(a, b cvbdRow) int { return cvbdRowCmp(b, a) }) // 늦은 것부터
	avail := 0
	for _, r := range rows {
		if !r.detail {
			if avail == 0 {
				return 0, false
			}
			avail--
			covered++
		}
		if r.head {
			avail++
		}
	}
	return covered, true
}

// laneBPeer 는 업종 평균의 비교 기업 하나임(기업개황 업종 + 최신 정기보고서의 부채총계 · 자본총계 — D10 65).
// 조회 실패(한도 · 결정적 실패 · 메우기 원문 없음 · 법인코드 없음 · 기업개황 없음 · 업종 코드 비거나 깨짐)는 목록에서 빼지 않고 QueryFailed 로 넘김
// (조용히 빠지면 표본이 줄어 「적용 불가 통과」 쪽으로 밀림 — review §32). 업종을 모르면 코드 ""(그 기업이 어느 중분류일지 몰라 모든 중분류 보류),
// 업종을 안 뒤 재무만 실패하면 그 코드를 남김(D10 65 「실패는 그 중분류만 보류」). 정기보고서가 아예 없으면 실패가 아니라 값 없음(finfilter 가 세지 않음).
// 일시 실패(한도 밖 — 5xx · 전송 · 걸쇠)는 오류(단계 미기록).
func laneBPeer(ctx context.Context, ds *discSession, ids map[string]string, sym, day string) (FinPeer, error) {
	failed := FinPeer{Symbol: sym, QueryFailed: true}
	hard := func(err error) bool { return !discLimit(err) && discTransient(err) }
	corp, ok := ids[sym]
	if !ok {
		return failed, nil
	}
	co, noData, err := ds.dartCompany(ctx, corp, day)
	if err != nil {
		if hard(err) {
			return failed, err
		}
		return failed, nil
	}
	if div, derr := finDivision(co.IndustryCode); noData || derr != nil || div == "" {
		return failed, nil
	}
	failed.IndustryCode = co.IndustryCode
	p, why, err := krLatest(ctx, ds, corp, day)
	switch {
	case err != nil && hard(err):
		return failed, err
	case err != nil:
		return failed, nil
	case slices.Equal(why, []string{"no_periodic_report"}):
		return FinPeer{Symbol: sym, IndustryCode: co.IndustryCode}, nil
	case why != nil:
		return failed, nil
	}
	r := p.latest()
	return FinPeer{Symbol: sym, IndustryCode: co.IndustryCode, TotalLiabilities: r.TotalLiabilities, TotalEquity: r.TotalEquity}, nil
}

// CandidateB.Upside 의 10진 표기 — 정밀식 상승여력을 이 단위로 내리고 이 자릿수로 적음(사람 표 행 36, R1m 이 식 안 숫자를 이름으로 뽑음).
var laneBUpsideFloorUnit = ratio("0.000001")

// laneBUpsideFloorDigits 는 CandidateB.Upside 의 소수 자릿수임(laneBUpsideFloorUnit 과 짝).
const laneBUpsideFloorDigits = 6

// laneBJudge 는 받은 문서로 종목 하나의 CandidateB 공시 필드와 기록(sl.rec)을 채움(호출 0). 비교 기업을 넣은 재무 필터 결과를 돌려줌(기록용, 못 돌렸으면 nil).
// 결측은 0 이나 추정으로 채우지 않음: 업종 · 필터 · 상승여력 · 논리 손절 중 못 정한 것은 nil 이고 그 까닭을 sl.rec.Missing 에 남김.
// peers 가 nil 이면 그날 후보군(비교 기업 집합)을 확인하지 못한 단계 — 업종 평균을 낼 수 없어 FilterPass nil(빈 표본의 적용 불가 통과로 흘리지 않음).
func laneBJudge(cand *CandidateB, sl *laneBSlot, day, price string, cb DartCBList, peers []FinPeer) *FinResult {
	d, rec := sl.d, &sl.rec
	rec.Missing = append(rec.Missing, d.missing...)
	rec.CBCovered = sl.covered
	dc := dividendCalendarFromDisclosure(cand.Symbol, discGroupDART, d.dps)
	rec.Dividend = &dc // 배당락일이 공시에 없어 늘 미반영(disclosure_dividend.go)
	code := ""         // 깨진 · 빈 업종 코드는 필터에 넘기지 않음(업종 평균 · 절대 상한이 보류 — finDivision 오류로 종목 평가 전체가 멈추지 않게)
	if d.industry != nil {
		switch div, err := finDivision(*d.industry); {
		case err != nil:
			rec.Missing = append(rec.Missing, "sector_invalid")
		case div == "":
			rec.Missing = append(rec.Missing, "sector_absent")
		default:
			cand.Sector, code = &div, *d.industry
		}
	}
	if d.p.latestQ == 0 {
		rec.Missing = append(rec.Missing, "logic_stop_undecided") // 정기보고서를 못 받음 → 논리 손절 판정 불가(④)
		return nil
	}
	rec.Latest = fmt.Sprintf("%d %s", d.p.latestY, valKindOf(d.p.latestQ))
	var fin *FinResult
	if peers == nil {
		rec.Missing = append(rec.Missing, "peer_set_unconfirmed")
	} else {
		in := FinInput{Symbol: cand.Symbol, AsOf: day, IndustryCode: code, LatestFiscalYear: d.p.latestY, LatestQuarter: d.p.latestQ, Reports: d.p.list(),
			Peers:                  slices.DeleteFunc(slices.Clone(peers), func(p FinPeer) bool { return p.Symbol == cand.Symbol }),
			ConvertibleBondFilings: cb.Filings[cand.Symbol],
			// 목록에 「포함하지만 같지 않은」 이름이 있으면 그 종목 CB 항목은 보류(D10 45) — 조회했어도 「없음」으로 보지 않음.
			ConvertibleBondChecked: len(cb.Held[cand.Symbol]) == 0}
		if r, err := FinEvaluate(in); err != nil {
			rec.Missing = append(rec.Missing, "fin_filter_invalid") // 그 종목 · 비교 기업 자료 결함 — 그 종목만(design D6 「호출자가 종목별로 격리」)
		} else {
			fin = &r
			switch r.Status {
			case FinStatusExclude:
				cand.FilterPass = bPtrUS(false)
			case FinStatusHold:
				rec.Missing = append(rec.Missing, "fin_filter_hold")
			default: // pass · 적용 불가 통과(종합은 통과와 같음 — 상수로만 비교)
				cand.FilterPass = bPtrUS(true)
			}
		}
	}
	if price == "" {
		rec.Missing = append(rec.Missing, "observed_price_absent")
	} else if vals, err := ValEvaluate(ValInput{Symbol: cand.Symbol, LatestFiscalYear: d.p.latestY, LatestQuarter: d.p.latestQ, Reports: d.p.list(),
		Shares: sl.shares, DPS: d.dps, ObservedPrice: price}); err != nil {
		rec.Missing = append(rec.Missing, "valuation_invalid")
	} else {
		rec.Valuation = vals
		if p := vals[0]; p.ValuationModel == ValModelPrecise && p.Status == ValStatusOK {
			up, _ := new(big.Rat).SetString(p.Upside) // ValDecide 의 RatString — 늘 읽힘
			// CandidateB.Upside 는 10진 문자열이라 1e-6 단위 내림으로 적음: 문턱 0.5 · 0.3 은 그 단위의 배수라 내림이 비교 결과를 바꾸지 않음.
			u := floorTo(up, laneBUpsideFloorUnit).FloatString(laneBUpsideFloorDigits)
			cand.Upside = &u
			if sl.held && up.Sign() <= 0 {
				rec.UpsideNonPositive = p.Upside // 사유로만 기록 — 논리 손절이 아니고 주문 없음(D10 82 (사))
			}
		} else {
			rec.Missing = append(rec.Missing, "valuation_hold")
		}
	}
	ls, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: d.p.latestY, LatestQuarter: d.p.latestQ, Reports: d.p.list(),
		CBChecked: sl.cbOK, CBDecisions: sl.cb, Audit: sl.audit})
	rec.Audit = sl.audit
	if err != nil {
		rec.Missing = append(rec.Missing, "logic_stop_invalid")
	} else {
		cand.LogicStop, rec.LogicStopFiling, rec.LogicStopRatio, rec.CB = ls.Reason, ls.FilingID, ls.Ratio, ls.CB
	}
	if cand.LogicStop == nil {
		// 판정 불가의 까닭(빠진 분기 보고서 · 근거 접수번호 없음 등 LogicStopResult.Missing)도 남김 — 보유 종목이 왜 물타기 중단인지 기록에서 보이게.
		rec.Missing = append(append(rec.Missing, "logic_stop_undecided"), ls.Missing...)
	}
	return fin
}
