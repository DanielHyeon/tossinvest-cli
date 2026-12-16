package main

// report_v4.go 는 V4 알림 두 줄과 V4b 넘어온 정정 매도 줄임(tasks 3.26 · 3.33, 사람 D10 105 (가)(나) · D10 106 · D10 108 3번). 세 줄 모두 해당 기록이 있을 때만 찍음 — 알림이 없는 기간
// (V4 전 원장 포함)의 머리말은 바이트 그대로(laneAOtherTakeProfit 의 「0건이면 줄을 내지 않음」 관례). 팔라는 말은 쓰지 않음
// (「파는 결정은 그때 내가 판단해서 묻는다」).

import (
	"fmt"
	"math/big"
	"strings"
)

// regimeUnjudgedStreakMin 은 국면 판정 불가 알림의 연속 신호 단계 수임(사람 D10 105 (나) 「판정 불가가 3거래일 연속이면 알린다」 — 세는 단위는
// 그 시장의 신호 단계, 사이에 판정된 날이 끼면 끊김: Manager · D10 106 승인). 논리 손절 연속(unjudgedStreakMin)과 같은 3 이지만 다른 규칙이라 따로 둠.
const regimeUnjudgedStreakMin = 3

// regimeUnjudgedStreakLine 은 국면 판정 불가(데이터 결손 — regimeUnjudgedCodes: ma200_unavailable · regime_bar_stale · index_bar_missing · index_bar_malformed) 연속 알림 줄임. 새 사유 코드 · 새 낱말 없이
// 기존 줄의 「국면 판정 불가(데이터 결손)」 과 unjudgedStreakLine 의 「연속 n회 · 날짜 · 사유 · **경고**」 꼴을 이어 씀(사람 「새 문구를 만들지 마라」).
// 시장마다 문턱에 닿은 가장 최근 줄 하나 — 가장 최근 세 날짜와 그 세 날의 국면 코드(중복 없이), 3회보다 길면 「(연속 d회)」.
// 기록이 없는 날(상태 없는 거래일)은 세지도 끊지도 않음(unjudgedStreakLine 과 같은 읽기).
func (r *reporter) regimeUnjudgedStreakLine(line func(string, ...any)) {
	type try struct{ day, code string }
	var rows []string
	for _, m := range []Market{MarketKR, MarketUS} {
		var run, last []try
		for _, l := range r.stages(m, stageSignals) {
			if c := l.acc.Ledger.Progress[m].Regime.Code; regimeUnjudged(c) {
				run = append(run, try{l.ref.day, c})
				continue
			}
			// 판정된 신호 단계가 줄을 끊음 — 끊기 전 줄이 문턱에 닿았으면 그 시장의 가장 최근 줄로 둠.
			if len(run) >= regimeUnjudgedStreakMin {
				last = run
			}
			run = nil
		}
		if len(run) >= regimeUnjudgedStreakMin {
			last = run
		}
		if last == nil {
			continue
		}
		var days, codes []string
		seen := map[string]bool{}
		for _, x := range last[len(last)-regimeUnjudgedStreakMin:] {
			days = append(days, x.day)
			if !seen[x.code] {
				seen[x.code] = true
				codes = append(codes, x.code)
			}
		}
		row := string(m) + " " + strings.Join(days, " · ") + " · 사유 " + strings.Join(codes, ", ")
		if len(last) > regimeUnjudgedStreakMin {
			row += fmt.Sprintf(" (연속 %d회)", len(last))
		}
		rows = append(rows, row)
	}
	if len(rows) > 0 {
		line("국면 판정 불가 연속 %d회(데이터 결손 — 시장 · 날짜 · 사유 코드) — **경고**%s", regimeUnjudgedStreakMin, subItems(rows))
	}
}

// capExcessLine 은 상한 + 10%p 초과 알림 줄임(cap_excess 사건 — 사람 D10 105 (가) 「팔지 않고 그 사실만 보고한다」). 계좌 · 시장마다 한 항목,
// 그 안에 날짜 · 노출 비율(노출 ÷ 총자산) · 상한을 신호 단계 순으로 늘어놓음(Manager). 사건 detail 은 regimeCapCheck 가 쓴 「cap= exposure= equity=」 —
// 칸이 빠지거나 숫자가 아니면 상태 결함이라 리포트를 실패시킴(0 으로 채우지 않음).
func (r *reporter) capExcessLine(line func(string, ...any)) {
	pct := func(x *big.Rat) string { return mul(x, big.NewRat(100, 1)).FloatString(1) + "%" }
	var rows []string
	for _, id := range reportAccounts {
		for _, m := range []Market{MarketKR, MarketUS} {
			var items []string
			for _, l := range r.stages(m, stageSignals) {
				for _, e := range l.acc.Events {
					if e.Kind != EventCapExcess || e.Account != id {
						continue
					}
					kv := map[string]string{}
					for _, f := range strings.Fields(e.Detail) {
						if k, v, ok := strings.Cut(f, "="); ok {
							kv[k] = v
						}
					}
					eq := r.num("cap_excess equity", kv["equity"])
					if eq.Sign() <= 0 {
						r.fail(fmt.Errorf("a233: report: %s %s cap_excess equity %q is not positive", l.ref.day, id, kv["equity"]))
						continue
					}
					items = append(items, fmt.Sprintf("%s %s / %s", l.ref.day, pct(quo(r.num("cap_excess exposure", kv["exposure"]), eq)), pct(r.num("cap_excess cap", kv["cap"]))))
				}
			}
			if len(items) > 0 {
				rows = append(rows, id+" "+string(m)+" "+strings.Join(items, " · "))
			}
		}
	}
	if len(rows) > 0 {
		line("국면 상한 + 10%%p 초과(cap_excess — 주문 없음 · 계좌 · 시장 · 날짜 · 노출 비율 / 상한) — **경고**%s", subItems(rows))
	}
}

// carriedReduceLine 은 넘어온 정정 매도 줄임(사람 D10 108 3번 「지울 때는 원래 회차를 carried_over와 canceled_not_aggravated로 남겨라. 세는 표에서 사라지면
// 「왜 안 팔았나」를 못 읽는다」). 계좌 · 시장마다 한 항목 — 넘어간 날(체결 단계) · 지운 날(신호 단계)과 종목을 단계 순으로. 기록이 없으면 줄 없음
// (capExcessLine 관례 — 그 밖의 머리말은 바이트 그대로). 팔라는 말 · 권하는 말 없음.
func (r *reporter) carriedReduceLine(line func(string, ...any)) {
	var rows []string
	for _, id := range reportAccounts {
		for _, m := range []Market{MarketKR, MarketUS} {
			var carried, canceled []string
			for _, l := range r.st[m] {
				for _, e := range l.acc.Events {
					if e.Account != id {
						continue
					}
					switch e.Kind {
					case EventCarriedOver:
						carried = append(carried, l.ref.day+" "+e.Symbol)
					case EventCanceledNotAggravated:
						canceled = append(canceled, l.ref.day+" "+e.Symbol)
					}
				}
			}
			if len(carried)+len(canceled) == 0 {
				continue
			}
			list := func(xs []string) string {
				if len(xs) == 0 {
					return "없음"
				}
				return strings.Join(xs, " · ")
			}
			rows = append(rows, id+" "+string(m)+" 넘어옴 "+list(carried)+" / 지움 "+list(canceled))
		}
	}
	if len(rows) > 0 {
		line("넘어온 정정 매도(regime_reduce — 체결 못 하고 다음 거래일로 넘어감 carried_over · 그중 악화 회차가 아니라 지움 canceled_not_aggravated — 계좌 · 시장 · 날짜 · 종목)%s", subItems(rows))
	}
}
