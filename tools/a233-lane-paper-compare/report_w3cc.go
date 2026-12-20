package main

// report_w3cc.go 는 W3c-C 리포트 줄임(tasks 3.16, design D10 66 · 73 · 74 · 83 · 88 · 92, review §39).
// W3c-A6: 감사의견 「못 읽음」 가름 · 「감사 판정 불가」 머리 줄 · 「보고서 없음」 줄 · 연속 줄 라벨(D10 93 · 94 · 95).
// 세는 값은 전부 상태(KR 신호 단계의 레인 B 기록 · 원장 체결)에서 읽고 추정 · 기본값을 만들지 않음(D10 92 조건 2) — 빈 값은 「기록 없음」.
// 네트워크 · 시계 · 파일 쓰기 없음(TestVerifyReportReachNoNetworkFileOrClock).

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// Audit 없는 레인 B 기록을 가르는 결측 글자(상태 Missing 의 글자 그대로 — assemble_laneb.go 감사의견 switch, D10 92 조건 4).
// 리포트(오프라인 경로)가 조립 파일에 기대지 않게 따로 둠 — 조립이 실제로 이 글자를 남기는지는 TestW3ca6FiledAfterStageReread 가 고정.
const (
	reportAuditCodePrefix   = "audit_"                  // 못 읽음 코드 = 이 접두로 시작하는 결측 글자 전부
	reportAuditReportAbsent = "audit_report_absent"     // OpenDART 013 — 문서가 없음(우리가 못 읽은 것이 아님, D10 94 6)
	reportAuditFiledAfter   = "audit_filed_after_stage" // 단계 날짜 뒤 접수 — 그 단계에선 아직 안 쓰는 문서(D10 95 4)
	reportAuditNoCode       = "사유 기록 없음"                // 못 읽음인데 결측 사유가 하나도 없는 기록(0 이나 다른 코드로 안 채움 — 브리프 B1)
	reportAuditOtherReason  = "감사 코드 없음"                // 못 읽음인데 audit_ 코드는 없고 다른 결측 사유가 있는 기록 — 「감사 코드 없음(<그 사유>)」(리뷰 C6)
)

// reportPct 는 100·a/b 를 소수 첫째 자리로 씀(b > 0 — 호출자가 문턱식으로 막음).
func reportPct(a, b int) string {
	return big.NewRat(int64(100*a), int64(b)).FloatString(1)
}

// 감사의견 갈래 글자(LogicStopAudit.Outcome) — opendart_audit.go 의 DartAuditOutcome 세 값과 같음(TestW3ccAuditOutcomeLiterals 가 고정). 셋 밖이면 리포트 실패.
// 리포트(오프라인 경로)가 네트워크 파일 선언에 닿지 않게 따로 둠(discFormatReasons 와 같은 까닭).
const (
	reportAuditNonClean    = "nonclean"
	reportAuditPass        = "pass"
	reportAuditUnconfirmed = "unconfirmed"
)

// reportLS1Revert 는 사전 등록 되돌림 한 줄임 — 문구는 사람 D10 83 원문 그대로, 괄호 안 「감사의견 비적정 매도」 만 Manager 풀이.
const reportLS1Revert = "사전 등록 되돌림: LS1(감사의견 비적정 매도) 때문에 파는 종목에서 오탐이 1건이라도 확인되면, LS1을 매도에서 경고로 내리는 change를 그 자리에서 올린다. 그전에 표본을 더 모으자는 말로 미루지 않는다."

// unjudgedStreakMin 은 판정 불가 경고의 연속 판정 시도 수임(사람 D10 66 「3거래일 연속」 → D10 92 「연속된 판정 시도 3회」).
const unjudgedStreakMin = 3

// laneBOnlyUS 는 레인 B 줄의 US 칸임 — 관측한 0 이 아니라 해당 없음(marketList 와 같은 문구).
const laneBOnlyUS = " · US — (레인 B 는 KR 전용)"

// reasonText 는 「그 밖」 으로 묶는 사유의 원문 글자임(D10 92 조건 4 — 다듬지 않음). 빈 글자는 안 보이므로 「""」 로 적음.
func reasonText(s string) string {
	if s == "" {
		return `""`
	}
	return s
}

// stepReason 은 분할 매도 사유 step_<숫자>[:avg_lowered] 를 풂 — 그 꼴이 아니면 ok 거짓(모르는 사유로 「그 밖」 에 감).
func stepReason(reason string) (step string, lowered, ok bool) {
	rest, has := strings.CutPrefix(reason, "step_")
	if !has {
		return "", false, false
	}
	step, lowered = strings.CutSuffix(rest, ":"+TradeReasonAvgLowered)
	if step == "" || strings.Trim(step, "0123456789") != "" {
		return "", false, false
	}
	return step, lowered, true
}

// auditUnconfirmedLine 은 감사의견 줄 묶음임(사람 D10 73 · 92 · 93 · 94 · 95). 찍는 차례:
//   - 「감사 판정 불가 — N/M (x%) · 확인 불가 u · 못 읽음 k」(N = u + k, M = n + k): 5N > M(20% 「초과」 — 정수 비교)일 때만 감사의견 줄 바로 위.
//     W3c-C 의 확인 불가만의 경고 꼬리(5u > n)를 대체함(D10 93 「문턱은 새로 만들지 않고 기존 20% 하나에 합산한다」). 리포트는 실패시키지 않음.
//   - 감사의견 줄(내역): 확인 불가 u/n · 못 읽음 k(코드별) · 보고서 없음 a · 단계 뒤 접수 f — 0 이어도 찍음(D10 95 3).
//   - 「보고서 없음 a/(n+k+a) (x%)」: 5a > n + k + a 일 때만 내역 줄 다음에. 판정에 영향 없음 — 머리 줄을 띄우지도 막지도 않음(D10 95 3).
//
// 단위: n · u 는 감사의견을 읽은(Audit 있음) 고유 (종목, 접수번호) — 같은 문서를 보유 종목이 날마다 다시 받아도 한 번만 셈. k · a · f 는 범주마다
// 하루라도 든 고유 종목(한 종목이 날마다 다른 범주면 각각에 듦). 보고서 없음 · 단계 뒤 접수는 N · M 에 안 넣음 — 「넣으면 신규 상장이 많은 기간에
// 우리 실패율이 희석된다」(D10 94).
// 같은 문서의 갈래가 날마다 다르면(판정 규칙이 바뀐 뒤 단계) 하루라도 확인 불가면 확인 불가로 셈 — 경고 쪽으로 기울임(제동 줄이라 오탐 비용이 낮음).
func (r *reporter) auditUnconfirmedLine(line func(string, ...any)) {
	const pre = "감사의견(레인 B — 고유 종목·접수번호): "
	if !r.laneBRecorded() {
		line("%sKR %s%s", pre, reportNoRecord, laneBOnlyUS)
		return
	}
	type doc struct{ sym, filing string }
	docs := map[doc]bool{}
	absent, late, unread := map[string]bool{}, map[string]bool{}, map[string]bool{}
	codes := map[string]map[string]bool{} // 못 읽음 코드 → 고유 종목
	addCode := func(c, sym string) {
		if codes[c] == nil {
			codes[c] = map[string]bool{}
		}
		codes[c][sym] = true
	}
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			if rec.Audit == nil {
				// Audit 없는 기록은 그 기록의 결측 글자로만 가름(기본값 없음 — D10 92 조건 2). 보고서 없음이 단계 뒤 접수보다 먼저(조립은 둘 중 하나만 남김).
				switch {
				case slices.Contains(rec.Missing, reportAuditReportAbsent):
					absent[rec.Symbol] = true
				case slices.Contains(rec.Missing, reportAuditFiledAfter):
					late[rec.Symbol] = true
				default:
					unread[rec.Symbol] = true
					coded := false
					for _, c := range rec.Missing {
						if strings.HasPrefix(c, reportAuditCodePrefix) {
							addCode(c, rec.Symbol)
							coded = true
						}
					}
					if !coded {
						// audit_ 코드가 없는 기록: 그 기록에 적힌 결측 사유를 그대로 보임(수집 미룸 · 정기보고서 없음 등 — 리뷰 C6). 감사 코드를 지어내지 않음.
						// 결측 사유가 정말 빈 기록만 「사유 기록 없음」. 세는 수 k(unread)는 그대로 — 머리 줄 문턱을 좁히지 않음.
						if len(rec.Missing) == 0 {
							addCode(reportAuditNoCode, rec.Symbol)
						}
						for _, c := range rec.Missing {
							addCode(reportAuditOtherReason+"("+c+")", rec.Symbol)
						}
					}
				}
				continue
			}
			switch rec.Audit.Outcome {
			case reportAuditNonClean, reportAuditPass, reportAuditUnconfirmed:
			default:
				// 모르는 갈래(빈 글자 포함)는 상태 결함 — 「확인됨」 으로 세면 기본값을 준 것이라(D10 92 조건 2) 리포트를 실패시킴.
				// 이 검사는 여기 한 곳뿐 — 머리 줄이 늘 먼저 돌아 보유 중 비적정 절도 같은 실패를 받음.
				r.fail(fmt.Errorf("a233: report: %s %s audit outcome %q is not a known outcome", l.ref.day, rec.Symbol, rec.Audit.Outcome))
			}
			k := doc{rec.Symbol, rec.Audit.FilingID}
			docs[k] = docs[k] || rec.Audit.Outcome == reportAuditUnconfirmed
		}
	}
	n, u := len(docs), 0
	for _, un := range docs {
		if un {
			u++
		}
	}
	k, a, f := len(unread), len(absent), len(late)
	if 5*(u+k) > n+k {
		line("감사 판정 불가 — %d/%d (%s%%) · 확인 불가 %d · 못 읽음 %d", u+k, n+k, reportPct(u+k, n+k), u, k)
	}
	// 못 읽음 내역: 코드는 글자순(「사유 기록 없음」 은 한글이라 audit_ 코드들 뒤에 옴), 숫자는 그 코드에 든 고유 종목 — 합이 k 보다 클 수 있음(브리프 B2).
	miss := fmt.Sprint(k)
	if k > 0 {
		var parts []string
		for _, c := range sortedKeys(codes) {
			parts = append(parts, fmt.Sprintf("%s %d", c, len(codes[c])))
		}
		miss += " (" + strings.Join(parts, " · ") + ")"
	}
	rest := fmt.Sprintf("못 읽음 %s · 보고서 없음 %d · 단계 뒤 접수 %d%s", miss, a, f, laneBOnlyUS)
	if n == 0 {
		line("%sKR 판정 0 · %s", pre, rest)
	} else {
		line("%sKR 확인 불가 %d/%d (%s%%) · %s", pre, u, n, reportPct(u, n), rest)
	}
	if 5*a > n+k+a {
		line("보고서 없음 %d/%d (%s%%)", a, n+k+a, reportPct(a, n+k+a))
	}
}

// unjudgedStreakLine 은 논리 손절 판정 불가 연속 경고 줄임(사람 D10 66 · 92). 판정 시도 = 그 종목의 레인 B 기록이 있는 KR 신호 단계 날
// (보유 · 후보 가리지 않음 — 후보가 월 · 수 · 금 판정 불가여도 경고). 기록이 없는 날은 세지도 끊지도 않고, 줄을 끊는 것은 판정이 선 기록
// (logic_stop 있음 — 사유 없음 "" 포함)뿐. 줄마다 종목 · 가장 최근 세 날짜 · 그 세 기록의 missing(중복 없이, 글자 그대로)을 적고,
// 3회보다 길면 「(연속 d회)」. 한 종목에 줄이 여럿이면 가장 최근 줄 하나(Manager D10 92 (i)(ii)).
func (r *reporter) unjudgedStreakLine(line func(string, ...any)) {
	// 라벨은 사람 문구 그대로(D10 95) — 사유 코드는 감사의견 쪽만이 아니라 그 기록의 결측 전체임을 라벨이 말함.
	pre := fmt.Sprintf("논리 손절 판정 불가 연속 %d회(레인 B — 종목 · 날짜 · 사유 코드(상태 결측 전체)): ", unjudgedStreakMin)
	if !r.laneBRecorded() {
		line("%sKR %s%s", pre, reportNoRecord, laneBOnlyUS)
		return
	}
	type try struct {
		day     string
		missing []string
	}
	open, last := map[string][]try{}, map[string][]try{}
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			if rec.LogicStop != nil {
				// 판정이 선 기록이 줄을 끊음 — 끊기 전 줄이 문턱에 닿았으면 그 종목의 가장 최근 줄로 둠.
				if len(open[rec.Symbol]) >= unjudgedStreakMin {
					last[rec.Symbol] = open[rec.Symbol]
				}
				delete(open, rec.Symbol)
				continue
			}
			open[rec.Symbol] = append(open[rec.Symbol], try{l.ref.day, rec.Missing})
		}
	}
	for sym, run := range open {
		if len(run) >= unjudgedStreakMin {
			last[sym] = run
		}
	}
	var rows []string
	for _, sym := range sortedKeys(last) {
		run := last[sym]
		tail := run[len(run)-unjudgedStreakMin:]
		var days, codes []string
		seen := map[string]bool{}
		for _, x := range tail {
			days = append(days, x.day)
			for _, c := range x.missing {
				if !seen[c] {
					seen[c] = true
					codes = append(codes, c)
				}
			}
		}
		why := "기록 없음"
		if len(codes) > 0 {
			why = strings.Join(codes, ", ")
		}
		row := sym + " " + strings.Join(days, " · ") + " · 사유 " + why
		if len(run) > unjudgedStreakMin {
			row += fmt.Sprintf(" (연속 %d회)", len(run))
		}
		rows = append(rows, row)
	}
	warn := ""
	if len(rows) > 0 {
		warn = " — **경고**"
	}
	line("%sKR %d종목%s%s%s", pre, len(rows), laneBOnlyUS, warn, subItems(rows))
}

// heldNonclean 은 「보유 중 비적정」 절임(사람 D10 74 「판정에 쓴 낱말·원문 문장·접수번호」 · D10 83 「사유에 접수번호와 원문 문장을 그대로」).
// 대상은 KR 신호 단계 레인 B 기록 중 보유 · 감사의견 비적정인 것뿐(후보가 섞이면 목록이 틀림). 행 끝에 그날의 논리 손절 사유를 붙여
// 매도 여부를 읽는 사람이 가름(Manager D10 92 (iv) — audit_nonclean 이 아니면 그날 다른 사유, 판정 불가면 근거 없어 보류).
// 원문 문장의 줄바꿈은 표시에서만 「 / 」 로 바꿈(상태 값은 그대로 — 목록 한 행이 여러 줄로 깨지지 않게).
func (r *reporter) heldNonclean(b *strings.Builder) {
	b.WriteString("\n## 보유 중 비적정(레인 B, KR — 감사의견 LS1 · 종목 · 일)\n\n")
	if !r.laneBRecorded() {
		b.WriteString("- " + reportNoRecord + "\n")
		return
	}
	oneLine := strings.NewReplacer("\r\n", " / ", "\n", " / ", "\r", " / ", "\v", " / ", "\f", " / ", "\u0085", " / ", "\u2028", " / ", "\u2029", " / ")
	val := func(label, v string, quote bool) string {
		switch {
		case v == "":
			return label + " 기록 없음"
		case quote:
			return label + " 「" + oneLine.Replace(v) + "」"
		}
		return label + " " + v
	}
	var rows []string
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			if !rec.Held || rec.Audit == nil || rec.Audit.Outcome != reportAuditNonClean {
				continue
			}
			stop := "판정 불가"
			if rec.LogicStop != nil {
				stop = *rec.LogicStop
				if stop == "" {
					stop = "없음"
				}
			}
			a := rec.Audit
			rows = append(rows, strings.Join([]string{l.ref.day + " " + rec.Symbol, val("낱말", a.Word, true), val("원문", a.Sentence, true),
				val("접수번호", a.FilingID, false), "논리 손절 사유 " + stop}, " · "))
		}
	}
	if len(rows) == 0 {
		rows = []string{"없음"}
	}
	for _, row := range rows {
		b.WriteString("- " + row + "\n")
	}
}

// laneAOtherTakeProfit 은 레인 A 익절 체결 중 통계가 세지 않는 사유(target_half · target_full 아님)의 건수와 원문 사유 줄임
// (review §39 (d) · D10 92 조건 4 — 조용히 빠지지 않게, 사유 글자는 그대로). 0건이면 줄을 내지 않음.
func (r *reporter) laneAOtherTakeProfit(b *strings.Builder) {
	n, reasons := 0, map[string]bool{}
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			for _, t := range l.acc.Trades[AccountA] {
				if t.Kind == TradeTakeProfit && t.Reason != "target_half" && t.Reason != reasonTargetFull {
					n++
					reasons[t.Reason] = true
				}
			}
		}
	}
	if n == 0 {
		return
	}
	keys := sortedKeys(reasons)
	for i, k := range keys {
		keys[i] = reasonText(k)
	}
	fmt.Fprintf(b, "- 그 밖 익절 사유 %d건(%s)\n", n, strings.Join(keys, ", "))
}
