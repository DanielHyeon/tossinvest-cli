package main

// rules_dump.go 는 rules-dump 명령임(사람 결정 D10 110 — R1, tasks 3.27): 지금 Go 상수에서 규칙 파일 거울(rules/rules-<판>.json)을 기계적으로 뽑아 stdout 에 찍음.
// 파일은 거울이고 정본은 코드임 — run · verify · report 어디서도 이 파일을 읽지 않음(읽는 것은 시험뿐, rules_dump_test.go 가 고정).
// 정본 뒤집기(코드가 파일 값을 읽게 하는 일)는 R1 뒤 별도 로트(main 승인)임.
// 값은 전부 기존 선언을 참조해서 찍음 — 이 파일에 규칙 숫자를 손으로 적지 않음(수 리터럴 0 · 글자 속 숫자 0 을 시험이 AST 로 고정 — 예외는 단위원
// rulesUnity 하나, 12-09 열 · 행 번호, 결정 참조 · 날짜 · 12-09 키 이름 속 숫자뿐).
// 키 이름은 12-09 사본(rules.json 판 2026-12-08)의 이름을 그대로 쓰고 순서도 그 순서임. 새 키는 아홉 곳을 사실대로 적는 데 필요한 것만, 뜻이 가까운 키 바로 뒤에 둠.
// 상태 디렉터리 · 네트워크 · 시계 · 환경변수를 읽지 않음 — 같은 코드면 언제 돌려도 같은 바이트.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"time"
)

// rulesMirrorEdition 은 거울 파일의 판임(사람 지정 「판」 — 12-09 의 `version` 키도 같은 값으로 찍음, D10 110 (ㄷ)).
// Run · run 출력이 이 값과 거울 바이트의 SHA-256 을 판으로 만들어 단계 기록에 찍고(rules_stamp.go, D10 111), 리포트 · verify 는 기록된 판을 옮겨 적기만 함.
// 판을 올리는 절차(D10 111 (ㅂ)): 규칙 상수를 바꾸면 ① 이 값을 새 판으로 올리고 ② rules-dump 로 rules/rules-<새 판>.json 을 새로 만듦 ·
// ③ 옛 파일은 지우지 않음(옛 기록의 sha256 이 가리키는 파일 — 사람이 sha256sum 으로 맞대 봄) · ④ 리포트 골든 둘(testdata/a233-lot1b-report-golden.txt ·
// a233-v5d-old-ledger-report-golden.txt)의 판 줄도 다시 만듦(골든에 실제 sha 앞 12자가 들어감). 표류 시험은 지금 판의 파일만 견줌.
const rulesMirrorEdition = "2026-12-13"

// rulesUnity 는 단위원 1 임 — laneB.entry_discount = 1 − legDiscount(Go 는 할인 뒤 배율 0.98 로 저장) 한 곳에만 씀. 규칙 값이 아니라 산술 항등원이라 리터럴 예외 목록의 유일한 항목.
var rulesUnity = new(big.Rat).SetInt64(1)

// rulesKV · rulesObj 는 키 순서를 고정한 JSON 객체임 — 맵 순회에 맡기면 순서가 흔들려 바이트 비교가 무의미해짐.
type rulesKV struct {
	k string
	v any
}

type rulesObj []rulesKV

// MarshalJSON 은 키를 적힌 순서대로 씀(값은 rulesJSON — HTML 문자를 이스케이프하지 않음).
func (o rulesObj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("{")
	sep := ""
	for _, kv := range o {
		k, err := rulesJSON(kv.k)
		if err != nil {
			return nil, err
		}
		v, err := rulesJSON(kv.v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", kv.k, err)
		}
		b.WriteString(sep)
		b.Write(k)
		b.WriteString(":")
		b.Write(v)
		sep = ","
	}
	b.WriteString("}")
	return b.Bytes(), nil
}

// rulesJSON 은 값 하나의 압축 JSON 임(「→」 · 「<」 같은 글자를 \u 로 바꾸지 않음).
func rulesJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// rulesNum 은 유리수를 정확한 10진 JSON 수로 찍음. 유한 소수가 아니면(예: 1/3) 분수 표기를 돌려줘 인코딩이 「잘못된 수」 오류로 멈춤 —
// 반올림한 값을 조용히 거울에 적지 않게 함.
func rulesNum(r *big.Rat) json.Number {
	return json.Number(rulesDec(r))
}

// rulesDec 은 유리수의 정확한 10진 표기임(글자 키 조립용). 유한 소수가 아니면 분수 표기.
func rulesDec(r *big.Rat) string {
	n, exact := r.FloatPrec()
	if !exact {
		return r.RatString()
	}
	return r.FloatString(n)
}

// rulesClock 은 시장의 진입 시각 이름표를 현지 「시:분」 으로 찍음(markets 표의 entry — 현지 자정부터의 분).
func rulesClock(m Market) string {
	return time.Time{}.Add(time.Duration(markets[m].entry) * time.Minute).Format("15:04")
}

// rulesJSONTag 는 구조체 필드의 json 태그 이름임(원장에 실제로 저장되는 필드 이름을 코드에서 읽음).
func rulesJSONTag(v any, field string) string {
	f, ok := reflect.TypeOf(v).FieldByName(field)
	if !ok {
		// 필드 이름이 바뀌면 다시 뽑은 거울에 빈 store_field 가 조용히 적히므로 멈춤(프로그램 결함 — 입력으로 생길 수 없음).
		panic("a233: rules-dump: no field " + field)
	}
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return name
}

// rulesMirror 는 거울 파일의 바이트임: 들여쓰기 2칸 · 끝 줄바꿈 하나.
func rulesMirror() ([]byte, error) {
	b, err := rulesJSON(rulesTree())
	if err != nil {
		return nil, fmt.Errorf("a233: rules-dump: %w", err)
	}
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		return nil, fmt.Errorf("a233: rules-dump: %w", err)
	}
	out.WriteString("\n")
	return out.Bytes(), nil
}

// rulesNow 는 12-09 와 다른 곳의 「지금」 값임 — 본문 키와 머리 「12-09 사본과 다른 곳」 이 같은 값을 쓰게 한 곳에서 만듦(둘이 갈리지 않게).
type rulesNow struct {
	usIndex       string
	regimeNames   string
	usBelow200    json.Number
	rebalance     string
	entryTimes    rulesObj
	belowOneUnit  string
	atrFloorNone  string
	badWords      []string
	priority      []string
	entryATRMiss  string
	missingBars   string
	regimeNameMap rulesObj
}

func rulesCurrent() rulesNow {
	return rulesNow{
		usIndex:     supplyIndex[MarketUS].symbol,
		regimeNames: RegimeOffense + " / " + RegimeNeutral + " / " + RegimeDefense,
		usBelow200:  rulesNum(usBelow200Cap),
		// 사람 원문 그대로(D10 110 4 「파일 문구를 이 문장으로 고쳐 쓰세요」).
		rebalance:    "상한이 내려간 회차만 정정, 그 밖은 알림",
		entryTimes:   rulesObj{{string(MarketKR), rulesClock(MarketKR)}, {string(MarketUS), rulesClock(MarketUS)}},
		belowOneUnit: "전량 매도(절반 내림이 0 이면 보유 전량 — 사유 " + reasonTargetFull + ")",
		atrFloorNone: fmt.Sprintf("없음 — ATR%d 가 양수가 아니면 결측(%s), 그 밖은 atr.min_pct_of_price 하한으로 채움", atrWindow, ReasonATRZero),
		badWords:     dartAuditNonCleanWords,
		// 같은 봉 안 순서(fillDay ① 손절 → ② 시가 매도 → 같은 봉 익절 → ③ 매수, design D4) — 시가 매도 둘과 매수 둘은 서로 우선이 없음(priority_rule).
		priority:     []string{"atr_stop", "logic_stop", "ma60_exit", "target_partial", "averaging", "entry"},
		entryATRMiss: "신규 진입 없음(" + ReasonATRUnavailable + " · " + ReasonATRZero + ") · 진입 ATR 없는 포지션은 원장 거절(단계 오류)",
		missingBars:  "후보는 건너뜀(" + EventSignalUnavailable + " 기록) · 보유 · 대기 종목의 봉이 없으면 단계 오류",
		// 대응만 적음 — 코드는 이 키를 읽지 않음(원장에 저장된 국면 글자, D10 110 2).
		regimeNameMap: rulesObj{{"aggressive", RegimeOffense}, {"defensive", RegimeDefense}},
	}
}

// rulesDiffs 는 머리 「12-09 사본과 다른 곳」 임 — 사람이 판단한 아홉 곳과 조건부 둘(D10 110). 「12-09」 는 사본 값을 손으로 옮긴 기록이고
// (사람 허용 — 결정의 기록이라 기계 생성 대상이 아님, 사본의 JSON 형 그대로 — 수는 json.Number), 「지금」 은 본문과 같은 rulesNow 값임.
// 시험이 row 호출의 「12-09」 인자(셋째)에만 손 숫자를 허용하고 「지금」 인자(넷째)는 now 의 필드여야 함을 고정함.
func rulesDiffs(now rulesNow) []rulesObj {
	row := func(no, key string, was, cur any, why string) rulesObj {
		return rulesObj{{"번호", no}, {"키", key}, {"12-09", was}, {"지금", cur}, {"왜", why}}
	}
	return []rulesObj{
		row("1", "regime.index_by_account.USD", "^IXIC", now.usIndex, "design D3 · design D7 — ONEQ 유지(D10 110)"),
		row("2", "regime.table[].regime", "aggressive / neutral / defensive", now.regimeNames,
			"원장에 저장된 글자라 바꾸면 기존 원장이 깨짐 — 대응만 regime.국면이름 에 적고 코드는 읽지 않음(D10 110)"),
		row("3", fmt.Sprintf("regime.table[].max_exposure (US 계좌 A · %d일선 위 · %d일선 아래)", ma20Days, ma200Days), json.Number("0.7"), now.usBelow200,
			"레인 A 규칙 유지 — regime.us_laneA_below200_cap(D10 110)"),
		row("4", "regime.rebalance_when_over", true, now.rebalance, "D10 105 · D10 108 — regime.cap_excess_alert"),
		row("5", "laneA.entry.delay_after_open_minutes", json.Number("30"), now.entryTimes, "v4 진입 시각 유지 — laneA.entry.entry_time_local(D10 110)"),
		row("6", "laneA.target_partial_if_below_one_unit", "no_order_report_reason", now.belowOneUnit, "D10 83"),
		row("7", "laneB.averaging.atr_floor_pct", json.Number("0.001"), now.atrFloorNone, "D10 83 · D10 85"),
		row("8", "logicStopAuto.rules.audit_opinion.bad_words", []string{"의견거절", "부적정", "한정"}, now.badWords, "D10 73"),
		row("9", "priority", []string{"logic_stop", "atr_stop", "target_partial", "ma60_exit", "averaging", "entry"}, now.priority,
			"design D4 — priority_rule"),
		row("조건부 1", "atr.entry_atr.missing", "no_new_entry_and_skip_stop_judgement", now.entryATRMiss, "D10 78 · D10 79"),
		row("조건부 2", "unknown_data.missing_bars", "skip_symbol_and_report", now.missingBars,
			"결정 번호 없음 — 보유 · 대기 종목 평가 가격이 없으면 상한 · 현금 확인이 조용히 빠지므로 단계를 멈춤(account_day.go 주석)"),
	}
}

// rulesTree 는 거울 파일 전체임(키 순서 = 12-09 사본 순서, 머리 다섯이 맨 앞).
func rulesTree() rulesObj {
	now := rulesCurrent()
	table := func(above20, above200 bool, regime string) rulesObj {
		return rulesObj{{"above20", above20}, {"above200", above200}, {"regime", regime}, {"max_exposure", json.Number(regimeCaps[regime])}}
	}
	return rulesObj{
		{"판", rulesMirrorEdition},
		{"version", rulesMirrorEdition},
		{"상태", "Go 코드에서 생성한 거울 (정본은 아직 코드)"},
		{"근거", []string{"D10 73", "D10 83", "D10 85", "D10 105", "D10 108", "design D3", "design D4", "design D7", "v4 진입 시각"}},
		{"12-09 사본과 다른 곳", rulesDiffs(now)},
		{"note", fmt.Sprintf("고정 %%를 폐기하고 모든 임계값을 ATR%d 배수로 둔다. 값은 Go 상수에서 뽑은 거울이다 — 바꾸려면 코드를 바꾸고 rules-dump 로 다시 뽑는다(정본은 코드).", atrWindow)},
		{"atr", rulesObj{
			{"window", atrWindow},
			{"method", "simple_mean_true_range"},
			{"true_range", "max(high-low, abs(high-prev_close), abs(low-prev_close))"},
			{"reference_price", "TR 은 전일 종가(previous_close) 기준 · ATR 하한과 손절 상한의 「가격」 은 신호일 D 종가"},
			{"rounding", rulesObj{{"KRW", rulesNum(priceUnit[MarketKR])}, {"USD", rulesNum(priceUnit[MarketUS])}}},
			{"entry_atr", rulesObj{
				{"capture_at", "new_entry_order"},
				{"reference_bar", "신호일 D 의 마감 봉까지(D 봉 포함 — 체결일 봉은 쓰지 않음)"},
				{"store_field", rulesJSONTag(Position{}, "EntryATR")},
				{"recompute", false},
				{"missing", now.entryATRMiss},
			}},
			{"min_pct_of_price", rulesNum(atrFloorRatio)},
			{"min_pct_note", fmt.Sprintf("ATR 하한 = 가격 × min_pct_of_price — ATR_eff = max(ATR%d, 하한). 저변동주에서 손절이 하루 소음에 털리지 않게 하는 하한(D10 83)", atrWindow)},
			{"max_stop_pct_of_price", rulesNum(maxStopPctOfPrice)},
			{"max_stop_note", "stop_atr_mult × ATR_eff 가 가격 × max_stop_pct_of_price 를 넘으면 신규 진입하지 않는다(초변동주) · 이미 든 포지션은 손절선 그대로"},
			{"where_floor_applies", "entry_atr 캡처와 당일 ATR(물타기 발동가) 모두"},
		}},
		{"regime", rulesObj{
			{"index_by_account", rulesObj{{"KRW", supplyIndex[MarketKR].symbol}, {"USD", now.usIndex}}},
			{"table", []rulesObj{
				table(true, true, RegimeOffense),
				table(true, false, RegimeNeutral),
				table(false, true, RegimeNeutral),
				table(false, false, RegimeDefense),
			}},
			{"국면이름", now.regimeNameMap},
			{"us_laneA_below200_cap", now.usBelow200},
			{"evaluate_before_buy", true},
			{"rebalance_when_over", now.rebalance},
			{"cap_excess_alert", rulesNum(capExcessAlert)},
		}},
		{"laneA", rulesObj{
			{"entry", rulesObj{
				{"delay_after_open_minutes", "Go 는 개장 뒤 지연이 아니라 시장별 현지 절대 진입 시각(entry_time_local)을 씀 — 개장 시각은 날마다 달력 입력"},
				{"entry_time_local", now.entryTimes},
				{"require_above_ma20", true},
				{"volume_multiple_min", rulesNum(volumeBreakout)},
				{"index_gap_halve_at", rulesNum(indexGapHalveAt)},
				{"index_gap_block_at", rulesNum(indexGapBlockAt)},
				{"stock_gap_halve_at", rulesNum(stockGapHalveAt)},
			}},
			{"stop_atr_mult", rulesNum(stopATRMult)},
			{"stop_atr_source", "entry_atr"},
			{"target_atr_mult", rulesNum(targetATRMult)},
			{"target_atr_source", "entry_atr"},
			{"target_use_nearer_of", "hi52"},
			{"target_if_hi52_below_entry", "entry_price + target_atr_mult * entry_atr"},
			{"target_partial", rulesNum(new(big.Rat).Inv(halfQtyDivisor))},
			{"ma60_exit_volume_mult", rulesNum(volumeBreakout)},
			{"max_position_pct", rulesNum(stockMax)},
			{"target_partial_rounding", "floor"},
			{"target_partial_unit", "whole_share, fractional positions " + rulesDec(halfFracUnit)},
			{"target_partial_if_below_one_unit", now.belowOneUnit},
		}},
		{"laneB", rulesObj{
			{"formula", fmt.Sprintf("(EPS*%s + BPS*%s + DPS*%s) * %s", rulesDec(valCoefEPS), rulesDec(valCoefBPS), rulesDec(valCoefDPS), rulesDec(valCoefScale))},
			{"min_upside", rulesNum(laneBBuy)},
			{"entry_discount", rulesNum(sub(rulesUnity, legDiscount))},
			{"tranches", maxLegs},
			{"averaging", rulesObj{
				{"trigger_atr_mult", rulesNum(avgATRMult)},
				{"trigger_basis", "previous_tranche_price"},
				{"qty_rule", fmt.Sprintf("max(ceil(prev_qty * %s), %s) — prev_qty = 직전 매수 체결 수량(last_buy_qty), 올림 단위 qty_unit",
					rulesDec(avgQtyRatio), rulesDec(qtyUnit[MarketKR]))},
				{"qty_min", rulesNum(qtyUnit[MarketKR])},
				{"qty_unit", "whole_share"},
				{"max_tranches", maxAveraging},
				{"position_cap_pct", rulesNum(stockMax)},
				{"atr_floor_pct", now.atrFloorNone},
			}},
			{"sell_ladder", rulesObj{
				{"step_atr_mult", rulesNum(ladderStepATRMult)},
				{"step_atr_source", "entry_atr"},
				{"basis", "current_avg"},
				{"steps", laneBSteps},
				{"fraction_per_step", fmt.Sprintf("1/%d", laneBSteps)},
				{"min_share_accumulate", true},
				{"max_step", fmt.Sprintf("steps (%d단계에서 사다리 종료, 그보다 높은 단계 가격은 매도 없음)", laneBSteps)},
				{"accumulator", "매도하면 판 주식 수만 빼고 누적분의 나머지를 남긴다"},
				{"step_cap_note", fmt.Sprintf("단계 인덱스는 억지로 %d을 넘기지 않는다", laneBSteps)},
				{"denominator", fmt.Sprintf("ladder_base — 사다리 시작 시점 보유 수량으로 고정(현재 보유로 나누면 팔수록 1/%d이 작아져 다 못 판다)", laneBSteps)},
			}},
			{"stop_atr_mult", rulesNum(stopATRMult)},
			{"stop_atr_source", "entry_atr"},
			{"logic_stop", []string{"적자 전환", "전환사채 대량 발행", "감사의견 비적정(" + LogicStopAuditNonClean + " — 「회계 문제」 가운데 Go 가 보는 것)", "실적 추정 하향"}},
		}},
		{"priority", now.priority},
		{"priority_rule", "같은 봉에서 손절 → 시가 매도 → 익절 → 매수, 겹치면 수량 큰 쪽(시가 매도 = logic_stop · ma60_exit — 한 종목에 겹치면 수량 큰 쪽, 같으면 먼저 든 쪽 · 매수 = averaging · entry — 서로 우선 없이 종목 코드 순)"},
		{"unknown_data", rulesObj{
			{"fill_order_unknown", "체결 없는 분에는 체결을 만들지 않음 · 같은 이름표 안 순서는 priority_rule 로 고정이라 순서를 몰라 체결을 버리는 일은 없음"},
			{"missing_bars", now.missingBars},
		}},
		{"logicStopAuto", rulesObj{
			{"note", "논리 손절을 공시 이벤트로 프로그램이 판정한다. 근거(접수번호 또는 URL)가 없는 이벤트는 발동시키지 않는다."},
			{"require_evidence", true},
			// designation · embezzlement · restatement 는 Go 에 없음(D10 82 「넣지 않음」 — logicstop.go) — 거울에서 뺌(시험 표에 사유).
			{"rules", rulesObj{
				{"audit_opinion", rulesObj{{"label", "감사의견 비적정"}, {"bad_words", now.badWords}}},
				{"quarter", rulesObj{{"label", "적자 전환"}}},
				{"cb_issue", rulesObj{{"label", "전환사채 대량 발행"}, {"ratio_min", rulesNum(logicStopCBRatioMin)}}},
			}},
			{"not_automated", rulesObj{{"실적 추정 하향", "컨센서스 데이터가 없다 — 사유만 기록하고 매도하지 않는다"}}},
		}},
	}
}
