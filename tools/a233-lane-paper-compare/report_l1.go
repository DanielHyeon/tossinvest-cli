package main

// report_l1.go 는 리포트의 레인 A 논리 손절 절임(L1, tasks 3.28 — 사람 결정 D10 82 5번 · D10 114).
// 리포트 경로라 네트워크 · 공식 클라이언트를 import 하지 않음(offline_reach_test).
// 「없음」 과 「못 봄」 을 가름: 표지(lane_a_logic_stop)가 켜진 신호 단계가 하나도 없는 시장은 0 이 아니라 「기록 없음」 이고,
// 표지 없는 신호 단계(L1 전 기록 — 논리 손절 검사 없이 계산됨)는 세지 않고 그 단계 수를 따로 적음(조용히 빠지면 「신호가 없었다」 와 구분되지 않음).

import (
	"fmt"
	"strings"
)

// l1ReportHead 는 레인 A 논리 손절 절의 머리임.
const l1ReportHead = "\n## 논리 손절 기록(레인 A — 시장별 · 종목 · 일, 사람 결정 D10 82 5번 · D10 114)"

// laneALogicSection 은 시장마다: 기록 갈래(사유 · 판정 불가 · 사유 없음 — 레인 B logicStopRecords 와 같은 갈래, 섞지 않음),
// 사람 원문 D10 114 ① 의 두 수 (가) 가격 선판정을 통과했고 판정 불가인 후보(신호의 logic_unjudgeable 표지 — 뒤 검사에 가려진 후보 포함) ·
// (나) 그중 판정 불가 하나 때문에 못 산 후보(신호 사유 logical_unjudgeable), 멈춘 역배열 추가 매수, US ② · ③ 「자동 판정 없음」.
// 보유 종목(그 단계 기록의 held)은 신규 매수 대상이 아니라 (가) · (나) 에서 뺌.
// L1r(D10 115): (가) 총계 아래 판정 불가 · 수집 미룸(refresh_deferred) 두 줄(기록 없는 표지는 셋째 수), (나) 끝 괄호에 같은 갈래, 연속 막힌 거래일 한 줄(report_l1_streak.go).
func (r *reporter) laneALogicSection(b *strings.Builder) {
	b.WriteString(l1ReportHead + "\n\n")
	for _, m := range []Market{MarketKR, MarketUS} {
		var on []loaded
		pre := 0
		for _, l := range r.stages(m, stageSignals) {
			if l.in.Day.LaneALogicStop {
				on = append(on, l)
			} else {
				pre++
			}
		}
		preNote := ""
		if pre > 0 {
			preNote = fmt.Sprintf("(L1 전 기록 신호 단계 %d개 — 논리 손절 검사 없음, 세지 않음)", pre)
		}
		if len(on) == 0 {
			if pre > 0 {
				fmt.Fprintf(b, "- %s %s(L1 전 기록 신호 단계 %d개뿐 — 논리 손절 검사 없음)\n", m, reportNoRecord, pre)
			} else {
				fmt.Fprintf(b, "- %s %s\n", m, reportNoRecord)
			}
			continue
		}
		var reasons, unknown []string
		none := 0
		var all, solo int
		allSyms, soloSyms := map[string]bool{}, map[string]bool{}
		blocked := 0
		ga, na := &l1rBlocked{}, &l1rBlocked{} // (가) · (나) 기준의 갈래 · 연속 구간(L1r — D10 115)
		for _, l := range on {
			held := map[string]bool{}
			recs := map[string]LaneALogicRecord{}
			prev := prevTradingDay(l.in.Day.TradingDays, l.ref.day)
			for _, rec := range l.in.LaneALogic {
				recs[rec.Symbol] = rec
				who := l.ref.day + " " + rec.Symbol + " 후보"
				if rec.Held {
					held[rec.Symbol] = true
					who = l.ref.day + " " + rec.Symbol + " 보유"
				}
				switch {
				case rec.LogicStop == nil:
					unknown = append(unknown, who)
				case *rec.LogicStop == "":
					none++
				default:
					filing := "접수번호 기록 없음"
					if rec.LogicStopFiling != "" {
						filing = "접수번호 " + rec.LogicStopFiling
					}
					reasons = append(reasons, who+" · "+*rec.LogicStop+" · "+filing)
				}
			}
			for _, s := range l.sigs {
				if s.Lane != "A" || !s.LogicUnjudgeable || held[s.Symbol] {
					continue
				}
				all++
				allSyms[s.Symbol] = true
				rec, ok := recs[s.Symbol]
				ga.add(s.Symbol, l.ref.day, prev, rec, ok)
				if s.Reason == ReasonLogicalUnjudgeable {
					solo++
					soloSyms[s.Symbol] = true
					na.add(s.Symbol, l.ref.day, prev, rec, ok)
				}
			}
			for _, e := range l.acc.Events {
				if e.Account == AccountA && e.Kind == EventLegBlocked && e.Reason == ReasonLogicalUnjudgeable {
					blocked++
				}
			}
		}
		// 기록은 종목 · 일마다 하나라 기간이 길면 많아짐 — 머리 줄(건수) 아래 한 줄씩(logicStopRecords 와 같은 까닭, review §35).
		var rows []string
		for _, x := range reasons {
			rows = append(rows, "사유: "+x)
		}
		for _, x := range unknown {
			rows = append(rows, "판정 불가: "+x)
		}
		fmt.Fprintf(b, "- %s 기록(종목 · 일): 사유 %d건 · 판정 불가 %d건 · 사유 없음 %d건%s%s\n", m, len(reasons), len(unknown), none, preNote, subItems(rows))
		fmt.Fprintf(b, "- %s 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): %d건(후보 · 일) · %d종목\n", m, all, len(allSyms))
		// 총계 아래 두 갈래(D10 115 「판정 결과와 수집 실패를 한 칸에 합치지 않음」) — 합 = 총계, 기록 없는 표지는 셋째 수로 드러냄(0 이면 줄 없음).
		fmt.Fprintf(b, "- %s 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): %d건(후보 · 일)\n", m, ga.unjudged)
		fmt.Fprintf(b, "- %s 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): %d건(후보 · 일)\n", m, ga.deferred)
		if ga.norec > 0 {
			fmt.Fprintf(b, "- %s 위 총계 중 기록 없음(신호 표지는 있으나 그 단계 논리 손절 기록에 그 종목 줄 없음): %d건(후보 · 일)\n", m, ga.norec)
			// run 은 표지를 켠 단계에 가격 통과 후보 · 보유 종목마다 기록을 쓰므로(assembleLaneALogic) 0 이 아니면 기록이 고쳐졌거나 빠진 것임(R1m ③ · D10 117).
			fmt.Fprintf(b, "- %s 경고: 위 「기록 없음」 은 정상 실행(run)이 쓴 단계에서는 생기지 않는 수임 — 그 신호 단계 inputs.json 의 논리 손절 기록을 확인할 것\n", m)
		}
		fmt.Fprintf(b, "- %s 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): %d건(후보 · 일) · %d종목%s\n", m, solo, len(soloSyms), na.splitNote())
		fmt.Fprintf(b, "- %s 같은 종목이 연속 막힌 거래일(그 단계 입력의 거래일 목록에서 바로 앞 거래일에도 막혀야 이음 — 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음): (가) 기준(가격 선판정 통과 · 판정 불가) %s / (나) 기준(신호 사유 logical_unjudgeable) %s\n", m, ga.streak(), na.streak())
		fmt.Fprintf(b, "- %s 멈춘 역배열 추가 매수(leg_blocked logical_unjudgeable, 단계 소비 없음): %d건\n", m, blocked)
		if m == MarketUS {
			fmt.Fprintf(b, "- %s 전환사채(②) · 감사의견(③): 자동 판정 없음(D10 82 5번 — US 는 분기 영업이익 ① 만 판정, 통과로 세지 않음)\n", m)
		}
	}
}
