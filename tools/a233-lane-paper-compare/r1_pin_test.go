package main

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// r1_pin_test.go 는 R1 3부(사람 답 2026-12-13 D10 112 「넷 다 더하세요, 시험 전용 커밋 하나로」)의 시험임 — Manager 검증에서 살아남은 변이
// 일곱(R10 · S08 · k1 · k2 · k3 · p3 · p5)을 닫음. 기대값 표는 전부 손으로 적음(같은 AST 에서 기대값을 읽어 견주면 무엇이든 통과).
// 종목 · 값은 지어낸 것(quietWorld · runWorld 픽스처).

// ─── ① 거울의 키 ↔ 선언 이름(k1 · k2 · k3) ───────────────────────────────────────────────

// r1MirrorRefs 는 거울 잎마다 값 식이 참조하는 패키지 수준 선언 이름 집합(손으로 적음 — 출처는 1부 analysis/measurements/r1-key-map.txt 와 rules_dump.go).
// 빈 목록 = 손으로 적은 값(글자 · 불리언 · 문장 · 12-09 기록)이라 선언을 읽지 않는 잎. rulesNum · rulesDec(수 표기만 하는 함수)는 세지 않음.
// 잎 경로 규칙: 객체는 키로 내려감 · 객체 배열은 [i] · 그 밖 배열 · 스칼라는 통째로 잎 하나.
// 이 시험이 거부하는 정상 편집: 상수 이름 바꾸기 · 키가 읽는 상수 바꾸기 · 키 더하기/빼기 — 그때는 이 표를 같이 고쳐야 함(값이 같은 다른 상수를 읽는 일을 잡으려는 것).
var r1MirrorRefs = map[string][]string{
	"판":       {"rulesMirrorEdition"},
	"version": {"rulesMirrorEdition"},
	"상태":      {},
	"근거":      {},

	"12-09 사본과 다른 곳[0].번호": {}, "12-09 사본과 다른 곳[0].키": {}, "12-09 사본과 다른 곳[0].12-09": {},
	"12-09 사본과 다른 곳[0].지금": {"MarketUS", "supplyIndex"}, "12-09 사본과 다른 곳[0].왜": {},
	"12-09 사본과 다른 곳[1].번호": {}, "12-09 사본과 다른 곳[1].키": {}, "12-09 사본과 다른 곳[1].12-09": {},
	"12-09 사본과 다른 곳[1].지금": {"RegimeDefense", "RegimeNeutral", "RegimeOffense"}, "12-09 사본과 다른 곳[1].왜": {},
	"12-09 사본과 다른 곳[2].번호": {}, "12-09 사본과 다른 곳[2].키": {"ma200Days", "ma20Days"}, "12-09 사본과 다른 곳[2].12-09": {},
	"12-09 사본과 다른 곳[2].지금": {"usBelow200Cap"}, "12-09 사본과 다른 곳[2].왜": {},
	"12-09 사본과 다른 곳[3].번호": {}, "12-09 사본과 다른 곳[3].키": {}, "12-09 사본과 다른 곳[3].12-09": {},
	"12-09 사본과 다른 곳[3].지금": {}, "12-09 사본과 다른 곳[3].왜": {},
	"12-09 사본과 다른 곳[4].번호": {}, "12-09 사본과 다른 곳[4].키": {}, "12-09 사본과 다른 곳[4].12-09": {},
	"12-09 사본과 다른 곳[4].지금.KR": {"MarketKR", "rulesClock"}, "12-09 사본과 다른 곳[4].지금.US": {"MarketUS", "rulesClock"},
	"12-09 사본과 다른 곳[4].왜":  {},
	"12-09 사본과 다른 곳[5].번호": {}, "12-09 사본과 다른 곳[5].키": {}, "12-09 사본과 다른 곳[5].12-09": {},
	"12-09 사본과 다른 곳[5].지금": {"reasonTargetFull"}, "12-09 사본과 다른 곳[5].왜": {},
	"12-09 사본과 다른 곳[6].번호": {}, "12-09 사본과 다른 곳[6].키": {}, "12-09 사본과 다른 곳[6].12-09": {},
	"12-09 사본과 다른 곳[6].지금": {"ReasonATRZero", "atrWindow"}, "12-09 사본과 다른 곳[6].왜": {},
	"12-09 사본과 다른 곳[7].번호": {}, "12-09 사본과 다른 곳[7].키": {}, "12-09 사본과 다른 곳[7].12-09": {},
	"12-09 사본과 다른 곳[7].지금": {"dartAuditNonCleanWords"}, "12-09 사본과 다른 곳[7].왜": {},
	"12-09 사본과 다른 곳[8].번호": {}, "12-09 사본과 다른 곳[8].키": {}, "12-09 사본과 다른 곳[8].12-09": {},
	"12-09 사본과 다른 곳[8].지금": {}, "12-09 사본과 다른 곳[8].왜": {},
	"12-09 사본과 다른 곳[9].번호": {}, "12-09 사본과 다른 곳[9].키": {}, "12-09 사본과 다른 곳[9].12-09": {},
	"12-09 사본과 다른 곳[9].지금": {"ReasonATRUnavailable", "ReasonATRZero"}, "12-09 사본과 다른 곳[9].왜": {},
	"12-09 사본과 다른 곳[10].번호": {}, "12-09 사본과 다른 곳[10].키": {}, "12-09 사본과 다른 곳[10].12-09": {},
	"12-09 사본과 다른 곳[10].지금": {"EventSignalUnavailable"}, "12-09 사본과 다른 곳[10].왜": {},

	"note":           {"atrWindow"},
	"atr.window":     {"atrWindow"},
	"atr.method":     {},
	"atr.true_range": {},
	// R1m: atr.reference_price 를 둘로 쪼갬 · atr.rounding 은 최상위 price 로 옮김(D10 116).
	"atr.tr_previous_close":                  {},
	"atr.price_anchor":                       {},
	"atr.entry_atr.capture_at":               {},
	"atr.entry_atr.reference_bar":            {},
	"atr.entry_atr.store_field":              {"Position", "rulesJSONTag"},
	"atr.entry_atr.recompute":                {},
	"atr.entry_atr.missing":                  {"ReasonATRUnavailable", "ReasonATRZero"},
	"atr.min_pct_of_price":                   {"atrFloorRatio"},
	"atr.min_pct_note":                       {"atrWindow"},
	"atr.max_stop_pct_of_price":              {"maxStopPctOfPrice"},
	"atr.max_stop_note":                      {},
	"atr.where_floor_applies":                {},
	"price.rounding.KRW":                     {"MarketKR", "priceUnit"},
	"price.rounding.USD":                     {"MarketUS", "priceUnit"},
	"regime.index_by_account.KRW":            {"MarketKR", "supplyIndex"},
	"regime.index_by_account.USD":            {"MarketUS", "supplyIndex"},
	"regime.table[0].above20":                {},
	"regime.table[0].above200":               {},
	"regime.table[0].regime":                 {"RegimeOffense"},
	"regime.table[0].max_exposure":           {"RegimeOffense", "regimeCaps"},
	"regime.table[1].above20":                {},
	"regime.table[1].above200":               {},
	"regime.table[1].regime":                 {"RegimeNeutral"},
	"regime.table[1].max_exposure":           {"RegimeNeutral", "regimeCaps"},
	"regime.table[2].above20":                {},
	"regime.table[2].above200":               {},
	"regime.table[2].regime":                 {"RegimeNeutral"},
	"regime.table[2].max_exposure":           {"RegimeNeutral", "regimeCaps"},
	"regime.table[3].above20":                {},
	"regime.table[3].above200":               {},
	"regime.table[3].regime":                 {"RegimeDefense"},
	"regime.table[3].max_exposure":           {"RegimeDefense", "regimeCaps"},
	"regime.국면이름.aggressive":                 {"RegimeOffense"},
	"regime.국면이름.defensive":                  {"RegimeDefense"},
	"regime.us_laneA_below200_cap":           {"usBelow200Cap"},
	"regime.evaluate_before_buy":             {},
	"regime.rebalance_when_over":             {},
	"regime.cap_excess_alert":                {"capExcessAlert"},
	"laneA.entry.delay_after_open_minutes":   {},
	"laneA.entry.entry_time_local.KR":        {"MarketKR", "rulesClock"},
	"laneA.entry.entry_time_local.US":        {"MarketUS", "rulesClock"},
	"laneA.entry.require_above_ma20":         {},
	"laneA.entry.volume_multiple_min":        {"volumeBreakout"},
	"laneA.entry.index_gap_halve_at":         {"indexGapHalveAt"},
	"laneA.entry.index_gap_block_at":         {"indexGapBlockAt"},
	"laneA.entry.stock_gap_halve_at":         {"stockGapHalveAt"},
	"laneA.stop_atr_mult":                    {"stopATRMult"},
	"laneA.stop_atr_source":                  {},
	"laneA.target_atr_mult":                  {"targetATRMult"},
	"laneA.target_atr_source":                {},
	"laneA.target_use_nearer_of":             {},
	"laneA.target_if_hi52_below_entry":       {},
	"laneA.target_partial":                   {"halfQtyDivisor"},
	"laneA.ma60_exit_volume_mult":            {"volumeBreakout"},
	"laneA.max_position_pct":                 {"stockMax"},
	"laneA.target_partial_rounding":          {},
	"laneA.target_partial_unit":              {"halfFracUnit"},
	"laneA.target_partial_if_below_one_unit": {"reasonTargetFull"},
	// R1m: 레인 A 논리 손절(L1 — D10 116 ①).
	"laneA.logic_stop.targets":                    {},
	"laneA.logic_stop.inputs.KR":                  {},
	"laneA.logic_stop.inputs.US":                  {},
	"laneA.logic_stop.reasons.KR":                 {"LogicStopAuditNonClean", "LogicStopConvertibleBond", "LogicStopOperatingTurn"},
	"laneA.logic_stop.reasons.US":                 {"LogicStopOperatingTurn"},
	"laneA.logic_stop.not_judged.US":              {"laneALogicUSNotJudged"},
	"laneA.logic_stop.on_reason":                  {},
	"laneA.logic_stop.unjudgeable":                {"ReasonLogicalUnjudgeable"},
	"laneA.logic_stop.on_unjudgeable":             {},
	"laneA.logic_stop.unjudgeable_flag":           {"CandidateSignal", "rulesJSONTag"},
	"laneA.logic_stop.record":                     {"StageInput", "rulesJSONTag"},
	"laneA.logic_stop.stage_flag":                 {"DayInput", "rulesJSONTag"},
	"laneA.logic_stop.reentry_wait":               {},
	"laneB.formula":                               {"valCoefBPS", "valCoefDPS", "valCoefEPS", "valCoefScale"},
	"laneB.min_upside":                            {"laneBBuy"},
	"laneB.entry_discount":                        {"legDiscount", "rulesUnity", "sub"},
	"laneB.tranches":                              {"maxLegs"},
	"laneB.averaging.trigger_atr_mult":            {"avgATRMult"},
	"laneB.averaging.trigger_basis":               {},
	"laneB.averaging.qty_rule":                    {"MarketKR", "avgQtyRatio", "qtyUnit"},
	"laneB.averaging.qty_min":                     {"MarketKR", "qtyUnit"},
	"laneB.averaging.qty_unit":                    {},
	"laneB.averaging.max_tranches":                {"maxAveraging"},
	"laneB.averaging.position_cap_pct":            {"stockMax"},
	"laneB.averaging.atr_floor_pct":               {"ReasonATRZero", "atrWindow"},
	"laneB.sell_ladder.step_atr_mult":             {"ladderStepATRMult"},
	"laneB.sell_ladder.step_atr_source":           {},
	"laneB.sell_ladder.basis":                     {},
	"laneB.sell_ladder.steps":                     {"laneBSteps"},
	"laneB.sell_ladder.fraction_per_step":         {"laneBSteps"},
	"laneB.sell_ladder.min_share_accumulate":      {},
	"laneB.sell_ladder.max_step":                  {"laneBSteps"},
	"laneB.sell_ladder.accumulator":               {},
	"laneB.sell_ladder.step_cap_note":             {"laneBSteps"},
	"laneB.sell_ladder.denominator":               {"laneBSteps"},
	"laneB.stop_atr_mult":                         {"stopATRMult"},
	"laneB.stop_atr_source":                       {},
	"laneB.logic_stop":                            {"LogicStopAuditNonClean"},
	"priority":                                    {},
	"priority_rule":                               {},
	"unknown_data.fill_order_unknown":             {},
	"unknown_data.missing_bars":                   {"EventSignalUnavailable"},
	"logicStopAuto.note":                          {},
	"logicStopAuto.require_evidence":              {},
	"logicStopAuto.rules.audit_opinion.label":     {},
	"logicStopAuto.rules.audit_opinion.bad_words": {"dartAuditNonCleanWords"},
	"logicStopAuto.rules.quarter.label":           {},
	"logicStopAuto.rules.cb_issue.label":          {},
	"logicStopAuto.rules.cb_issue.ratio_min":      {"logicStopCBRatioMin"},
	"logicStopAuto.not_automated.실적 추정 하향":        {},

	// R1m: 「파일에 없던 숫자」 45행 — 이름표 다섯(D10 116 ③). 선언 칸은 analysis/measurements/r1m-key-map.txt 의 「파일 키 ↔ 상수 이름」 과 대조함.
	// debt_ratio_cap 셋은 rulesDebtCap(대분류 글자)로 읽음 — 대분류 집합은 TestRulesDebtCapSectionsMatchFilter 가 고정.
	"rule.account.cash_min":                     {"cashMin"},
	"rule.account.new_buys_per_day":             {"newBuysPerDay"},
	"rule.account.qty_unit.KR":                  {"MarketKR", "qtyUnit"},
	"rule.account.qty_unit.US":                  {"MarketUS", "qtyUnit"},
	"rule.account.reduce_qty_unit.KR":           {"MarketKR", "reduceQtyUnit"},
	"rule.account.reduce_qty_unit.US":           {"MarketUS", "reduceQtyUnit"},
	"rule.account.reduce_order":                 {},
	"rule.regime.ma20_days":                     {"ma20Days"},
	"rule.regime.ma200_days":                    {"ma200Days"},
	"rule.regime.stale_trading_days":            {"regimeStaleTradingDays"},
	"rule.laneA.pass_score":                     {"laneAPass"},
	"rule.laneA.full_score":                     {"laneAFull"},
	"rule.laneA.chase_band":                     {"chaseBand"},
	"rule.laneA.prior_high_bars":                {"priorHighBars"},
	"rule.laneA.near_high_band":                 {"nearHighBand"},
	"rule.laneA.week52_bars":                    {"bars52Weeks"},
	"rule.laneA.avg_volume_bars":                {"avgVolumeBars"},
	"rule.laneA.first_tranche.one_third":        {"oneThird"},
	"rule.laneA.first_tranche.two_thirds":       {"twoThirds"},
	"rule.laneA.reentry_wait_trading_days":      {"reentryWaitDays"},
	"rule.laneA.item7.ma5_days":                 {"laneAItem7MA5Days"},
	"rule.laneA.item7.ma20_days":                {"laneAItem7MA20Days"},
	"rule.laneA.item7.ma60_days":                {"laneAItem7MA60Days"},
	"rule.laneA.item7.ma120_days":               {"laneAItem7MA120Days"},
	"rule.laneA.item7.ma20_weeks":               {"laneAItem7MA20Weeks"},
	"rule.laneA.item7.ma10_months":              {"laneAItem7MA10Months"},
	"rule.laneA.target_break.ma20_days":         {"laneATargetBreakMA20Days"},
	"rule.laneA.target_break.action":            {},
	"rule.laneA.inverse.tranche2_ma_days":       {"laneAInverseTranche2MADays"},
	"rule.laneA.inverse.tranche3_ma_days":       {"laneAInverseTranche3MADays"},
	"rule.laneA.entry_gap.halve_factor":         {"laneAEntryGapHalveFactor"},
	"rule.laneA.entry.ma_days":                  {"laneAEntryMADays"},
	"rule.laneA.chase.ma_days":                  {"laneAChaseMADays"},
	"rule.laneA.ma60_exit.ma_days":              {"laneAMA60ExitMADays"},
	"rule.laneA.item_points_max":                {"laneAItemPointsMax"},
	"rule.laneB.ready_upside_min":               {"laneBReady"},
	"rule.laneB.leg_budget":                     {"legBudget"},
	"rule.laneB.leg_cap":                        {"legCapRatio"},
	"rule.laneB.averaging_price.normal":         {"avgPrice"},
	"rule.laneB.averaging_price.defense":        {"avgPriceDefense"},
	"rule.laneB.chart.range_ratio_low":          {"chartRatioLow"},
	"rule.laneB.chart.range_ratio_high":         {"chartRatioHigh"},
	"rule.laneB.chart.min_weeks":                {"chartMinWeeks"},
	"rule.laneB.chart.max_weeks":                {"chartMaxWeeks"},
	"rule.laneB.chart.sideways_weeks":           {"sidewaysWeeks"},
	"rule.laneB.chart.sideways_max":             {"sidewaysMax"},
	"rule.laneB.chart.above_mid":                {"rulesMidFormula", "sidewaysWeeks"},
	"rule.laneB.reentry.calendar_days":          {"reentryDays"},
	"rule.laneB.reentry.bottom_weeks":           {"laneBReentryBottomWeeks"},
	"rule.laneB.reentry.bottom.recent_weeks":    {"laneBReentryBottomRecentWeeks"},
	"rule.laneB.regime_worsened":                {},
	"rule.laneB.upside_floor.unit":              {"laneBUpsideFloorUnit"},
	"rule.laneB.upside_floor.digits":            {"laneBUpsideFloorDigits"},
	"rule.logic_stop.unjudged_streak_min":       {"unjudgedStreakMin"},
	"rule.finfilter.roe_min":                    {"finROEMin"},
	"rule.finfilter.quick_min":                  {"finQuickMin"},
	"rule.finfilter.peer_min":                   {"finPeerMin"},
	"rule.finfilter.cb_window_years":            {"finCBWindowYear"},
	"rule.finfilter.debt_ratio_cap.C":           {"rulesDebtCap"},
	"rule.finfilter.debt_ratio_cap.F":           {"rulesDebtCap"},
	"rule.finfilter.debt_ratio_cap.K":           {"rulesDebtCap"},
	"rule.score.opm_high":                       {"scoreOPMHigh"},
	"rule.score.roe_high":                       {"scoreROEHigh"},
	"rule.score.profit_low":                     {"scoreProfitLow"},
	"rule.score.debt_high":                      {"scoreDebtHigh"},
	"rule.score.debt_low":                       {"scoreDebtLow"},
	"rule.score.yield_high":                     {"scoreYieldHigh"},
	"rule.earnings.window_trading_days":         {"earnWindowTradingDays"},
	"rule.form4.window_days":                    {"form4WindowDays"},
	"rule.form4.cluster_min":                    {"form4ClusterMin"},
	"rule.universe.top.KR":                      {"MarketKR", "universeTop"},
	"rule.universe.top.US":                      {"MarketUS", "universeTop"},
	"rule.minute.gap_proxy_max_offset_min":      {"gapProxyMaxOffsetMin"},
	"rule.session.auction_label_min.KR":         {"MarketKR", "markets"},
	"rule.judge.weeks":                          {"judgeWeeks"},
	"rule.judge.min_closes":                     {"judgeMinCloses"},
	"rule.dividend.us_no_dividend_fiscal_years": {"dividendUSNoDividendFiscalYears"},
	"rule.audit.negation_window_runes":          {"dartAuditNegationWindow"},
	"rule.audit.clean_term_window_runes":        {"dartAuditCleanTermWindow"},
	"rule.audit.clean_opinion_word":             {"dartAuditCleanOpinion"},
	"rule.audit.clean_tail_words":               {"dartAuditCleanTails"},
	"report.prelim_weeks":                       {"prelimWeeks"},
	"report.neutral_warn.over_num":              {"reportNeutralWarnOverNum"},
	"report.neutral_warn.over_den":              {"reportNeutralWarnOverDen"},
	"report.neutral_warn.rule":                  {"ReasonBelow20Above200"},
	"report.target_deep.high52_ratio":           {"reportTargetDeepHigh52Ratio"},
	"report.signal_returns.first_weeks":         {"reportSignalReturnsFirstWeeks"},
	"report.signal_returns.second_weeks":        {"reportSignalReturnsSecondWeeks"},
	"seed.cash.KR":                              {"MarketKR", "seedCash"},
	"seed.cash.US":                              {"MarketUS", "seedCash"},
	"format.money_unit.KR":                      {"MarketKR", "moneyUnit"},
	"format.money_unit.US":                      {"MarketUS", "moneyUnit"},
	"record.valuation_quick.eps_mult":           {"recordValuationQuickEPSMult"},
	"record.valuation_quick.formula":            {},

	// 로트 D ③(외부 리뷰 2번 · 사람 회신 2026-12-15 「가」): 눌림 · 회복이 같은 날 겹치면 회복 — 값이 EntryRecovery.
	"laneA.entry.pullback_and_recovery_same_day": {"EntryRecovery"},

	// r1l(D10 142 — 사람 회신 2026-12-20 「넣음」): 지수 봉 구멍 문턱 셋 · 상한 사다리 · 창 확인 시간 상한(키 ↔ 선언은 analysis/measurements/r1l-key-map.txt).
	"rule.regime.index_bar_gaps.normal_max":       {"indexGapNormalMax"},
	"rule.regime.index_bar_gaps.downgrade_max":    {"indexGapDowngradeMax"},
	"rule.regime.index_bar_gaps.recent_limit":     {"indexRecentGapLimit"},
	"rule.regime.index_bar_gaps.cap_ladder":       {"gapCapLadder", "rulesNumList"},
	"rule.regime.window_check.time_limit_seconds": {"windowTimeLimit"},
	"rule.regime.window_check.kind":               {"ReasonIndexWindowUnverified"},

	// 갭 프록시 교체(D10 180 — 사람 승인 2026-12-25): 갭용 지수는 국면 지수(regime.index_by_account)와 따로 적고 둘 다 supplyIndex 에서 읽음.
	"rule.minute.gap_index_by_account.KRW": {"MarketKR", "supplyIndex"},
	"rule.minute.gap_index_by_account.USD": {"MarketUS", "supplyIndex"},
}

// r1Bind 는 지역 이름(클로저 매개변수 · now)이 가리키는 식과 그 식을 읽을 범위임.
type r1Bind struct {
	e ast.Expr
	s *r1Scope
}

// r1Scope 는 rulesTree · rulesDiffs 안의 지역 이름 범위임 — 클로저(table · row)와 변수(now · 매개변수).
type r1Scope struct {
	vars     map[string]r1Bind
	closures map[string]*ast.FuncLit
	up       *r1Scope
}

func (s *r1Scope) bind(name string) (r1Bind, bool) {
	for ; s != nil; s = s.up {
		if b, ok := s.vars[name]; ok {
			return b, true
		}
	}
	return r1Bind{}, false
}

func (s *r1Scope) closure(name string) *ast.FuncLit {
	for ; s != nil; s = s.up {
		if f, ok := s.closures[name]; ok {
			return f
		}
	}
	return nil
}

// r1Mirror 는 rules_dump.go 를 AST 로 걸어 거울 잎 경로 → 참조 선언 집합을 만드는 장치임(실행 없이 — 값이 같은 다른 상수도 이름으로 갈림).
type r1Mirror struct {
	t       *testing.T
	pkg     map[string]bool          // 패키지 수준 선언 이름(메서드 제외)
	consts  map[string]string        // 글자 상수 값(키 식 string(MarketKR) 풀이용)
	funcs   map[string]*ast.FuncDecl // 패키지 함수
	current map[string]ast.Expr      // rulesCurrent 의 필드 → 식
	leaves  map[string][]string
}

// r1Formatters 는 수를 글자로 찍기만 하는 함수라 참조 집합에서 뺌(어느 상수를 읽는지와 무관).
var r1Formatters = map[string]bool{"rulesNum": true, "rulesDec": true}

func newR1Mirror(t *testing.T) *r1Mirror {
	t.Helper()
	m := &r1Mirror{t: t, pkg: map[string]bool{}, consts: map[string]string{}, funcs: map[string]*ast.FuncDecl{}, leaves: map[string][]string{}}
	for _, f := range officialToolSources(t, token.NewFileSet()) {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					m.pkg[d.Name.Name] = true
					m.funcs[d.Name.Name] = d
				}
			case *ast.GenDecl:
				for _, sp := range d.Specs {
					switch sp := sp.(type) {
					case *ast.TypeSpec:
						m.pkg[sp.Name.Name] = true
					case *ast.ValueSpec:
						for i, n := range sp.Names {
							m.pkg[n.Name] = true
							if d.Tok == token.CONST && i < len(sp.Values) {
								if lit, ok := sp.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
									m.consts[n.Name], _ = strconv.Unquote(lit.Value)
								}
							}
						}
					}
				}
			}
		}
	}
	cur := m.ret(m.fn("rulesCurrent"))
	lit, ok := cur.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("rulesCurrent 의 반환이 합성 리터럴이 아님: %T", cur)
	}
	m.current = map[string]ast.Expr{}
	for _, el := range lit.Elts {
		kv := el.(*ast.KeyValueExpr)
		m.current[kv.Key.(*ast.Ident).Name] = kv.Value
	}
	return m
}

func (m *r1Mirror) fn(name string) *ast.FuncDecl {
	f := m.funcs[name]
	if f == nil {
		m.t.Fatalf("함수 %s 없음", name)
	}
	return f
}

// ret 은 본문의 마지막 return 식임(rulesTree · rulesDiffs · rulesCurrent 는 return 하나로 끝남).
func (m *r1Mirror) ret(body interface{ End() token.Pos }) ast.Expr {
	var stmts []ast.Stmt
	switch b := body.(type) {
	case *ast.FuncDecl:
		stmts = b.Body.List
	case *ast.FuncLit:
		stmts = b.Body.List
	}
	r, ok := stmts[len(stmts)-1].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		m.t.Fatalf("마지막 문장이 값 하나 return 이 아님")
	}
	return r.Results[0]
}

// scopeOf 는 함수 본문의 지역 정의(클로저 · 변수)를 범위로 만듦.
func (m *r1Mirror) scopeOf(stmts []ast.Stmt, up *r1Scope) *r1Scope {
	s := &r1Scope{vars: map[string]r1Bind{}, closures: map[string]*ast.FuncLit{}, up: up}
	for _, st := range stmts {
		as, ok := st.(*ast.AssignStmt)
		if !ok {
			continue
		}
		for i, l := range as.Lhs {
			name := l.(*ast.Ident).Name
			if fl, ok := as.Rhs[i].(*ast.FuncLit); ok {
				s.closures[name] = fl
			} else {
				s.vars[name] = r1Bind{as.Rhs[i], up}
			}
		}
	}
	return s
}

// call 은 함수(또는 클로저) 몸을 인자를 매개변수에 묶은 범위로 돌려줌.
func (m *r1Mirror) call(params *ast.FieldList, body []ast.Stmt, args []ast.Expr, argScope, up *r1Scope) *r1Scope {
	s := m.scopeOf(body, up)
	i := 0
	for _, f := range params.List {
		for _, n := range f.Names {
			s.vars[n.Name] = r1Bind{args[i], argScope}
			i++
		}
	}
	if i != len(args) {
		m.t.Fatalf("인자 수 %d · 매개변수 %d", len(args), i)
	}
	return s
}

// isCurrent 는 식이 (매개변수 · 지역 변수를 거쳐) rulesCurrent() 호출에 닿는지임.
func (m *r1Mirror) isCurrent(e ast.Expr, s *r1Scope) bool {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			b, ok := s.bind(x.Name)
			if !ok {
				return false
			}
			e, s = b.e, b.s
		case *ast.CallExpr:
			id, ok := x.Fun.(*ast.Ident)
			return ok && id.Name == "rulesCurrent"
		default:
			return false
		}
	}
}

func (m *r1Mirror) key(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.BasicLit:
		if s, err := strconv.Unquote(x.Value); err == nil {
			return s
		}
	case *ast.CallExpr: // string(MarketKR)
		if fn, ok := x.Fun.(*ast.Ident); ok && fn.Name == "string" && len(x.Args) == 1 {
			if id, ok := x.Args[0].(*ast.Ident); ok {
				if v, ok := m.consts[id.Name]; ok {
					return v
				}
			}
		}
	}
	m.t.Fatalf("키 식을 풀 수 없음: %T", e)
	return ""
}

func r1Join(p, k string) string {
	if p == "" {
		return k
	}
	return p + "." + k
}

// walk 는 값 식을 내려가며 잎마다 참조 집합을 적음.
func (m *r1Mirror) walk(path string, e ast.Expr, s *r1Scope) {
	switch x := e.(type) {
	case *ast.ParenExpr:
		m.walk(path, x.X, s)
		return
	case *ast.CompositeLit:
		switch typ := x.Type.(type) {
		case *ast.Ident:
			if typ.Name == "rulesObj" {
				for _, el := range x.Elts {
					kv := el.(*ast.CompositeLit)
					if len(kv.Elts) != 2 {
						m.t.Fatalf("%s: rulesKV 원소 수 %d", path, len(kv.Elts))
					}
					m.walk(r1Join(path, m.key(kv.Elts[0])), kv.Elts[1], s)
				}
				return
			}
		case *ast.ArrayType:
			if id, ok := typ.Elt.(*ast.Ident); ok && id.Name == "rulesObj" {
				for i, el := range x.Elts {
					m.walk(path+"["+strconv.Itoa(i)+"]", el, s)
				}
				return
			}
		}
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok {
			if fl := s.closure(id.Name); fl != nil {
				cs := m.call(fl.Type.Params, fl.Body.List, x.Args, s, s)
				m.walk(path, m.ret(fl), cs)
				return
			}
			if id.Name == "rulesDiffs" {
				fd := m.fn("rulesDiffs")
				cs := m.call(fd.Type.Params, fd.Body.List, x.Args, s, nil)
				m.walk(path, m.ret(fd), cs)
				return
			}
		}
	case *ast.SelectorExpr:
		if m.isCurrent(x.X, s) {
			f, ok := m.current[x.Sel.Name]
			if !ok {
				m.t.Fatalf("%s: rulesCurrent 에 필드 %s 없음", path, x.Sel.Name)
			}
			m.walk(path, f, nil)
			return
		}
	case *ast.Ident:
		if b, ok := s.bind(x.Name); ok {
			m.walk(path, b.e, b.s)
			return
		}
	}
	if _, dup := m.leaves[path]; dup {
		m.t.Fatalf("잎 경로 겹침 %s", path)
	}
	set := map[string]bool{}
	m.refs(e, s, set)
	out := []string{}
	for k := range set {
		out = append(out, k)
	}
	slices.Sort(out)
	m.leaves[path] = out
}

// refs 는 잎 식이 참조하는 패키지 수준 이름을 모음(매개변수 · now.필드 는 그 식으로 풀어 모음, 선택자 오른쪽 이름은 필드라 세지 않음).
func (m *r1Mirror) refs(e ast.Expr, s *r1Scope, set map[string]bool) {
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if m.isCurrent(x.X, s) {
				m.refs(m.current[x.Sel.Name], nil, set)
			} else {
				m.refs(x.X, s, set)
			}
			return false
		case *ast.Ident:
			if b, ok := s.bind(x.Name); ok {
				m.refs(b.e, b.s, set)
			} else if m.pkg[x.Name] && !r1Formatters[x.Name] && s.closure(x.Name) == nil {
				set[x.Name] = true
			}
		}
		return true
	})
}

// r1FileLeaves 는 거울 파일 JSON 의 잎 경로(같은 규칙)임.
func r1FileLeaves(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(rulesFilePath(t))
	if err != nil {
		t.Fatalf("파일 없음: %v", err)
	}
	var v any
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	var out []string
	r1LeavesAny("", v, &out)
	return out
}

// r1LeavesAny 는 디코드한 값의 잎을 모음 — 객체 키 순서는 파일 순서가 아니어도 됨(경로 집합으로만 견줌).
func r1LeavesAny(p string, v any, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			r1LeavesAny(r1Join(p, k), c, out)
		}
	case []any:
		objs := len(x) > 0
		for _, e := range x {
			if _, ok := e.(map[string]any); !ok {
				objs = false
			}
		}
		if objs {
			for i, e := range x {
				r1LeavesAny(p+"["+strconv.Itoa(i)+"]", e, out)
			}
			return
		}
		*out = append(*out, p)
	default:
		*out = append(*out, p)
	}
}

// TestR1PinMirrorKeysReadNamedDeclarations 는 rulesTree 잎마다 값 식이 참조하는 선언 이름 집합이 손으로 적은 표와 같음을 양방향으로 고정함
// (k1 · k2 · k3 — 값이 같은 다른 상수를 읽으면 거울 바이트가 같아 표류 시험이 못 잡음). 잎 수 합 = 거울 파일 잎 수.
func TestR1PinMirrorKeysReadNamedDeclarations(t *testing.T) {
	m := newR1Mirror(t)
	tree := m.fn("rulesTree")
	m.walk("", m.ret(tree), m.scopeOf(tree.Body.List, nil))
	for path, got := range m.leaves {
		want, ok := r1MirrorRefs[path]
		if !ok {
			t.Errorf("거울 잎 %s(참조 %v)이 표에 없음", path, got)
			continue
		}
		if !slices.Equal(got, want) {
			t.Errorf("거울 잎 %s 가 참조하는 선언 %v, 표는 %v", path, got, want)
		}
	}
	for path := range r1MirrorRefs {
		if _, ok := m.leaves[path]; !ok {
			t.Errorf("표의 키 %s 가 rulesTree 에 없음", path)
		}
	}
	file := r1FileLeaves(t)
	slices.Sort(file)
	var ast_ []string
	for p := range m.leaves {
		ast_ = append(ast_, p)
	}
	slices.Sort(ast_)
	if !slices.Equal(file, ast_) {
		t.Errorf("거울 파일 잎 %d 개와 rulesTree 잎 %d 개의 경로가 다름", len(file), len(ast_))
	}
	named, hand := 0, 0
	for _, v := range r1MirrorRefs {
		if len(v) == 0 {
			hand++
		} else {
			named++
		}
	}
	if named+hand != len(file) || len(file) == 0 {
		t.Errorf("표 잎 %d(선언 %d · 손 값 %d) ≠ 파일 잎 %d", named+hand, named, hand, len(file))
	}
	t.Logf("잎: 선언을 읽는 %d · 손 값 %d · 합 %d · 거울 파일 %d", named, hand, named+hand, len(file))
}

// ─── ② 1부가 뽑은 열 자리의 참조(R01~R10) ───────────────────────────────────────────────

// TestR1PinExtractedSitesReferenceNames 는 1부가 숫자를 이름으로 뽑은 열 자리가 각자 그 선언 이름을 참조함을 고정함(R10 — checkBuyFields 의
// `leg >` 비교는 값이 같은 숫자 3 으로 되돌려도 시험이 안 잡았음). 자리 = 감싼 함수 + 식 모양, 그 함수 안의 그 모양을 전부 셈(자리 수도 단언).
func TestR1PinExtractedSitesReferenceNames(t *testing.T) {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	for _, f := range officialToolSources(t, fset) {
		file := filepath.Base(fset.Position(f.Pos()).Filename)
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				funcs[file+":"+fd.Name.Name] = fd
			}
		}
	}
	selCall := func(name string, arg int) func(ast.Node) ast.Expr {
		return func(n ast.Node) ast.Expr {
			if c, ok := n.(*ast.CallExpr); ok {
				if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == name && len(c.Args) > arg {
					return c.Args[arg]
				}
			}
			return nil
		}
	}
	for _, tc := range []struct {
		site  string // 자리 이름(실패 문구)
		fn    string // 파일:함수
		shape func(ast.Node) ast.Expr
		scope func(*ast.FuncDecl) ast.Node // nil = 함수 본문 전체
		want  []string                     // 소스 순서대로, 자리 수 = 길이
	}{
		{"entryWithGap 의 .Cmp(…) 인자(지수 막음 · 지수 절반 · 종목 절반)", "account_day.go:entryWithGap", selCall("Cmp", 0), nil,
			[]string{"indexGapBlockAt", "indexGapHalveAt", "stockGapHalveAt"}},
		{"halfQty 의 quo(qty, …) 나눗수", "account.go:halfQty", func(n ast.Node) ast.Expr {
			if c, ok := n.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "quo" && len(c.Args) == 2 {
					return c.Args[1]
				}
			}
			return nil
		}, nil, []string{"halfQtyDivisor"}},
		{"takeProfitAt 의 mul(atr, …) 단계 배수", "account.go:takeProfitAt", func(n ast.Node) ast.Expr {
			if c, ok := n.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "mul" && len(c.Args) == 2 {
					if a, ok := c.Args[0].(*ast.Ident); ok && a.Name == "atr" {
						return c.Args[1]
					}
				}
			}
			return nil
		}, nil, []string{"ladderStepATRMult"}},
		{"ValFairValue 정밀 모델 갈래의 .Mul(…, 계수)", "valuation.go:ValFairValue", selCall("Mul", 1), func(fd *ast.FuncDecl) ast.Node {
			var cc ast.Node
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CaseClause); ok {
					for _, e := range c.List {
						if id, ok := e.(*ast.Ident); ok && id.Name == "ValModelPrecise" {
							cc = c
						}
					}
				}
				return cc == nil
			})
			return cc
		}, []string{"valCoefEPS", "valCoefBPS", "valCoefDPS", "valCoefScale"}},
		{"checkBuyFields 의 leg > … 상한", "account.go:checkBuyFields", func(n ast.Node) ast.Expr {
			if b, ok := n.(*ast.BinaryExpr); ok && b.Op == token.GTR {
				if id, ok := b.X.(*ast.Ident); ok && id.Name == "leg" {
					return b.Y
				}
			}
			return nil
		}, nil, []string{"maxLegs"}},
	} {
		fd := funcs[tc.fn]
		if fd == nil {
			t.Errorf("%s: 함수 %s 없음", tc.site, tc.fn)
			continue
		}
		var root ast.Node = fd.Body
		if tc.scope != nil {
			if root = tc.scope(fd); root == nil {
				t.Errorf("%s: 갈래 없음", tc.site)
				continue
			}
		}
		var got []ast.Expr
		ast.Inspect(root, func(n ast.Node) bool {
			if e := tc.shape(n); e != nil {
				got = append(got, e)
			}
			return true
		})
		if len(got) != len(tc.want) {
			t.Errorf("%s: 자리 수 %d, 표 %d", tc.site, len(got), len(tc.want))
			continue
		}
		for i, e := range got {
			id, ok := e.(*ast.Ident)
			switch {
			case ok && id.Name == tc.want[i]:
			case ok:
				t.Errorf("%s #%d: %s 를 참조, 표는 %s", tc.site, i+1, id.Name, tc.want[i])
			default:
				lit := false
				ast.Inspect(e, func(n ast.Node) bool {
					if b, ok := n.(*ast.BasicLit); ok && (b.Kind == token.INT || b.Kind == token.FLOAT || b.Kind == token.STRING) {
						lit = true
					}
					return true
				})
				t.Errorf("%s #%d: 선언 이름 %s 대신 식 %T(숫자 리터럴 %t) — 1부가 뽑은 자리가 되돌려짐", tc.site, i+1, tc.want[i], e, lit)
			}
		}
	}
}

// ─── ③ 판 모양 검사 — 체결 단계 · US 단계(p3 · p5) ─────────────────────────────────────────

// r1BadStamps 는 가드마다 그 가드만 어기는 판임(앞 가드가 먼저 걸려 뒤 가드가 안 재지는 일 없게). 문구는 checkRulesStamp 의 가드별 문구.
var r1BadStamps = []struct {
	name string
	s    RulesStamp
	want string
}{
	{"empty edition", RulesStamp{Edition: "", SHA256: strings.Repeat("a", 64)}, "rules edition is empty"},
	{"33-byte edition", RulesStamp{Edition: strings.Repeat("a", 33), SHA256: strings.Repeat("a", 64)}, "rules edition has 33 bytes, max 32"},
	{"forbidden char", RulesStamp{Edition: "2026_12_13", SHA256: strings.Repeat("a", 64)}, "rules edition must be 0-9A-Za-z.- only"},
	{"sha 63 chars", RulesStamp{Edition: "2026-12-13", SHA256: strings.Repeat("a", 63)}, "rules sha256 has 63 chars, want 64"},
	{"upper-case hex", RulesStamp{Edition: "2026-12-13", SHA256: strings.Repeat("A", 64)}, "rules sha256 must be lowercase hex"},
}

// TestR1PinStampShapeFillsStage 는 체결 단계 입력의 판 모양이 틀리면 단계 읽기(computeStage — Run · Verify 가 같이 씀)가 신호 단계와 같은 문구로
// 거절함을 가드마다 고정함(p3 — 지금 시험은 신호 단계로만 지났음). 맞는 판은 두 단계 다 통과(양성 대조).
func TestR1PinStampShapeFillsStage(t *testing.T) {
	var calls []string
	days, sup := quietWorld(t, 210, &calls)
	d := days[200]
	raw := func(in StageInput, s *RulesStamp) []byte {
		in.Rules = s
		b, err := encodeJSON(in)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	fills, err := sup(NewLedger(), d, StageFills)
	if err != nil {
		t.Fatal(err)
	}
	_, next, err := computeStage(NewLedger(), MarketKR, d, StageFills, raw(fills, fakeStamp("2027-01-01", "0")))
	if err != nil {
		t.Fatalf("맞는 판 체결 단계: %v", err)
	}
	sigs, err := sup(next, d, stageSignals)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := computeStage(next, MarketKR, d, stageSignals, raw(sigs, fakeStamp("2027-01-01", "0"))); err != nil {
		t.Fatalf("맞는 판 신호 단계: %v", err)
	}
	for _, tc := range r1BadStamps {
		for _, st := range []struct {
			stage string
			prev  Ledger
			in    StageInput
		}{{StageFills, NewLedger(), fills}, {stageSignals, next, sigs}} {
			s := tc.s
			_, _, err := computeStage(st.prev, MarketKR, d, st.stage, raw(st.in, &s))
			if want := "a233: KR " + d + " " + st.stage + " " + tc.want; err == nil || err.Error() != want {
				t.Errorf("%s %s: err %v, want %q", tc.name, st.stage, err, want)
			}
		}
	}
}

// r1USStages 는 KR 사슬과 같은 세 날짜에 US 체결 · 신호 단계를 computeStage 로 씀(맞는 판).
func r1USStages(t *testing.T, root string, days []string, stamp *RulesStamp) {
	t.Helper()
	all := tradingDays(t, "2025-01-01", 210)
	index := dailyFor(t, MarketUS, all, risingIndex(210))
	prev := NewLedger()
	for _, d := range days {
		for _, st := range []string{StageFills, stageSignals} {
			in := StageInput{Stage: st, Day: DayInput{Market: MarketUS, Date: d, TradingDays: all, IndexDaily: index, Daily: map[string][]DailyBar{}}, Rules: stamp}
			if st == StageFills {
				cal := StandardSession(MarketUS, d)
				in.Fills = &MinuteFills{Cal: &cal, Stocks: map[string][]Bar{}}
			}
			prev = writeComputed(t, root, MarketUS, d, st, in, prev)
		}
	}
}

// r1SetStamp 는 이미 쓴 단계의 inputs.json 판만 바꿔 씀(손으로 고친 기록 흉내 — 리포트는 다시 계산하지 않으므로 그대로 읽음).
func r1SetStamp(t *testing.T, root string, m Market, day, stage string, s RulesStamp) {
	t.Helper()
	p := stagePath(root, m, day, stage, "inputs.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var in StageInput
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	in.Rules = &s
	nb, err := encodeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nb, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestR1PinReportRefusesBadStampEitherMarket 는 리포트가 KR 단계뿐 아니라 US 단계의 틀린 판도 가드마다 같은 문구로 거절함을 고정함
// (p5 — KR 만 틀림 · US 만 틀림 두 픽스처). 고치지 않은 사슬은 두 시장 12 단계를 판 줄에 셈(양성 대조 — US 단계를 정말 읽음).
func TestR1PinReportRefusesBadStampEitherMarket(t *testing.T) {
	old := fakeStamp("2026-01-01", "b")
	build := func(t *testing.T) (string, []string) {
		root, used := stampChain(t, []*RulesStamp{old, old, old, old, old, old})
		r1USStages(t, root, used, old)
		return root, used
	}
	root, used := build(t)
	if got, want := reportRulesLine(t, root, used[len(used)-1]), "규칙 판 — 기록: "+stampLabel(*old)+" 단계 12"; got != want {
		t.Fatalf("고치지 않은 사슬 판 줄 %q, want %q", got, want)
	}
	for _, tc := range r1BadStamps {
		for _, m := range []Market{MarketKR, MarketUS} {
			t.Run(tc.name+" "+string(m), func(t *testing.T) {
				root, used := build(t)
				r1SetStamp(t, root, m, used[1], StageFills, tc.s)
				out, err := Report(root, used[len(used)-1])
				if want := "report: a233: " + string(m) + " " + used[1] + " " + StageFills + " " + tc.want; err == nil || err.Error() != want || out != "" {
					t.Errorf("Report = %q, %v, want %q and no report", out, err, want)
				}
			})
		}
	}
}

// ─── ④ run 명령의 판 오류(S08) ──────────────────────────────────────────────────────────

// r1StageCount 는 상태 디렉터리 아래 쓰인 단계(inputs.json) 수임(디렉터리가 없으면 0).
func r1StageCount(t *testing.T, root string) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.Name() == "inputs.json" {
			n++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// TestR1PinRunStampErrorStopsBeforeClients 는 seam stageRulesStamp 가 실패하면 run 명령이 클라이언트를 열기 전에 멈춤을 고정함(S08 — runCommand 가
// 판 오류를 삼키면 Run 이 같은 오류로 멈추긴 하지만 그 전에 공식 · 공시 클라이언트를 열고 지수 일봉 · 달력을 받음): rc 1 · stdout 에 판 줄 없음 ·
// stderr 에 그 오류 · 공식 서버 요청 0 · 클라이언트 열기 0 · 단계 0. 같은 세계에서 seam 을 되돌리면 요청이 생김(양성 대조 — 요청을 세는 눈이 열려 있음).
func TestR1PinRunStampErrorStopsBeforeClients(t *testing.T) {
	day := "2025-10-27"
	for _, tc := range []struct {
		name string
		at   time.Time
		args []string
	}{
		{"KR fills", atKST(day, 15, 45), []string{"--market", "KR", "--date", day, "--stage", "fills"}},
		{"US", atKST("2025-10-28", 7, 0), []string{"--market", "US", "--date", day}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newRunWorld(t, []string{day})
			stageRulesStamp = func() (RulesStamp, error) { return RulesStamp{}, errors.New("stamp boom") }
			t.Cleanup(func() { stageRulesStamp = rulesStamp })
			rc, out, errOut := w.run(t, tc.at, tc.args...)
			if rc != 1 || !strings.Contains(errOut, "stamp boom") {
				t.Errorf("rc %d stderr %q, want 1 and the stamp error", rc, errOut)
			}
			if strings.Contains(out, "규칙 판") {
				t.Errorf("stdout %q carries a rules line although the stamp failed", out)
			}
			if n := w.f.hitCount(); n != 0 {
				t.Errorf("공식 서버 요청 %d, want 0(클라이언트를 열기 전에 멈춤)", n)
			}
			if w.opened != 0 || w.discOpens != 0 {
				t.Errorf("클라이언트 열기 공식 %d · 공시 %d, want 0", w.opened, w.discOpens)
			}
			if n := r1StageCount(t, w.state); n != 0 {
				t.Errorf("단계 %d 개를 씀, want 0", n)
			}
			// 양성 대조: seam 을 되돌리면 같은 명령이 요청을 내고 단계를 씀.
			stageRulesStamp = rulesStamp
			if rc, _, errOut := w.run(t, tc.at, tc.args...); rc != 0 || w.f.hitCount() == 0 || r1StageCount(t, w.state) == 0 {
				t.Errorf("대조 실행 rc %d 요청 %d 단계 %d err %q", rc, w.f.hitCount(), r1StageCount(t, w.state), errOut)
			}
		})
	}
}
