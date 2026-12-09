package main

// w3cc_report_test.go 는 W3c-C 리포트 로트(tasks 3.16, design D10 66 · 73 · 74 · 83 · 88 · 89 · 92, review §39)의 시험임:
// 「보유 중 비적정」 목록 · 사전 등록 되돌림 한 줄 · 감사의견 확인 불가 20% 초과 경고 · 논리 손절 판정 불가 연속 3회 경고 ·
// 사다리 소진은 held 사건만(g15) · 모르는 익절 · 손절 사유를 「그 밖」 으로(원문 글자 그대로) · 소수 주 전량 익절 문장.
// 기대 문구는 상수가 아니라 글자 그대로 적음 — 문구를 바꿔치는 변이가 상수와 시험을 같이 바꿔 통과하지 않게 함.
// 기대값의 출처를 시험마다 적음: 「사람」 = 사람 결정 원문, 「Manager」 = Manager 유도(사람이 바꿀 수 있음).
// 종목 · 접수번호 · 문장은 전부 지은 기호와 지은 문장임(실제 종목 · 공시 아님).

import (
	"fmt"
	"strings"
	"testing"
)

// w3ccAudit 는 감사의견 기록 하나임.
func w3ccAudit(outcome, word, sentence, filing string) *LogicStopAudit {
	return &LogicStopAudit{Outcome: outcome, Word: word, Sentence: sentence, FilingID: filing}
}

// w3ccKR 는 KR 날마다 체결 · 신호 단계 쌍을 쓰고 신호 단계에 그날의 레인 B 기록을 실음(기록이 nil 인 날도 단계는 씀).
func w3ccKR(t *testing.T, days []string, recs map[string][]LaneBRecord) string {
	t.Helper()
	root := t.TempDir()
	for _, d := range days {
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: recs[d]}})
	}
	return root
}

// w3ccUSOnly 는 KR 상태가 하나도 없는 상태임(US 단계만 — KR 은 「이 기간 기록 없음」 이어야 함).
func w3ccUSOnly(t *testing.T, d string) string {
	t.Helper()
	root := t.TempDir()
	writeSynth(t, root, MarketUS, d, StageFills, synthStage{})
	writeSynth(t, root, MarketUS, d, stageSignals, synthStage{})
	return root
}

func w3ccStr(s string) *string { return &s }

// TestW3ccHeldNoncleanList 는 「보유 중 비적정」 절이 보유 · 비적정 기록만 날짜 · 종목 · 낱말 · 원문 문장 · 접수번호 · 그날 논리 손절 사유로
// 적음을 고정함(사람 D10 74 「「보유 중 비적정」 목록과 함께 판정에 쓴 낱말·원문 문장·접수번호를 남기세요」 · D10 83 「사유에 접수번호와 원문 문장을
// 그대로 남긴다」). 제목 · 행 꼴 · 끝의 논리 손절 사유는 Manager(D10 92 (iv)). 후보(C) · 적정(P) · 확인 불가(U) · 못 읽음(N)은 빠짐 —
// 후보가 섞이면 목록이 틀림. 빈 값은 지어내지 않고 「기록 없음」(logicStopRecords 의 filing() 관례). 원문 줄바꿈은 표시에서만 「 / 」.
// 기록이 없으면 「이 기간 기록 없음」, 있는데 대상이 0 이면 「없음」(g17 관례 — 둘을 섞지 않음). 절 자리는 「논리 손절 기록」 바로 뒤.
func TestW3ccHeldNoncleanList(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	const title = "## 보유 중 비적정(레인 B, KR — 감사의견 LS1 · 종목 · 일)\n\n"
	ls1, cb := LogicStopAuditNonClean, LogicStopConvertibleBond
	recs := map[string][]LaneBRecord{
		d1: {
			{Symbol: "S", Held: true, Missing: []string{}, LogicStop: &ls1, LogicStopFiling: "20270101000001",
				Audit: w3ccAudit("nonclean", "한정", "가나 문장\n다라 문장\r\n마바", "20270101000001")},
			{Symbol: "C", Missing: []string{}, LogicStop: &ls1, Audit: w3ccAudit("nonclean", "한정", "후보 문장", "20270101000002")},
			{Symbol: "P", Held: true, Missing: []string{}, LogicStop: w3ccStr(""), Audit: w3ccAudit("pass", "", "", "20270101000003")},
			{Symbol: "U", Held: true, Missing: []string{"audit_unconfirmed"}, Audit: w3ccAudit("unconfirmed", "", "확인 불가 문장", "20270101000004")},
			{Symbol: "N", Held: true, Missing: []string{"audit_missing"}},
			{Symbol: "E", Held: true, Missing: []string{"logic_stop_undecided"}, Audit: w3ccAudit("nonclean", "", "", "")},
		},
		d2: {
			{Symbol: "S", Held: true, Missing: []string{}, LogicStop: w3ccStr(""), Audit: w3ccAudit("nonclean", "의견거절", "사 문장", "20270101000001")},
			{Symbol: "K", Held: true, Missing: []string{}, LogicStop: &cb, LogicStopFiling: "20270101000009", LogicStopRatio: "2/5",
				Audit: w3ccAudit("nonclean", "부적정", "아 문장", "20270101000005")},
		},
	}
	_, body := w3cbReport(t, w3ccKR(t, []string{d1, d2}, recs), d2)
	w3cbWant(t, "body", body, title+
		"- "+d1+" S · 낱말 「한정」 · 원문 「가나 문장 / 다라 문장 / 마바」 · 접수번호 20270101000001 · 논리 손절 사유 audit_nonclean\n"+
		"- "+d1+" E · 낱말 기록 없음 · 원문 기록 없음 · 접수번호 기록 없음 · 논리 손절 사유 판정 불가\n"+
		"- "+d2+" S · 낱말 「의견거절」 · 원문 「사 문장」 · 접수번호 20270101000001 · 논리 손절 사유 없음\n"+
		"- "+d2+" K · 낱말 「부적정」 · 원문 「아 문장」 · 접수번호 20270101000005 · 논리 손절 사유 convertible_bond_ratio\n\n## ")
	_, sect, _ := strings.Cut(body, title)
	for _, leak := range []string{" C · ", " P · ", " U · ", " N · "} {
		if strings.Contains(sect, leak) {
			t.Errorf("held-nonclean list has a non-target row %q\n%s", leak, body)
		}
	}
	// 기록은 있는데 대상 0 → 「없음」.
	_, bodyNone := w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: recs[d1][1:5]}), d1)
	w3cbWant(t, "no-target body", bodyNone, title+"- 없음\n\n## ")
	// 레인 B 기록이 없으면 「이 기간 기록 없음」 — 절 자리는 「논리 손절 기록」 바로 뒤, 판정 앞.
	empty := closesState(t, d1, 0, func(int) [3]int { return [3]int{} })
	_, body0 := w3cbReport(t, empty, d1)
	w3cbWant(t, "no-record body", body0, "## 논리 손절 기록(레인 B, KR — 종목 · 일)\n\n- "+reportNoRecord+"\n\n"+title+"- "+reportNoRecord+"\n\n## 판정(D9 일정)")
}

// TestW3ccRevertLineSecond 는 사전 등록 되돌림 한 줄(사람 D10 83 「사전 등록 되돌림은 runbook(5.1)과 리포트 머리에 한 줄로 적는다」 — 문구는 사람 원문,
// 괄호 안 「감사의견 비적정 매도」 만 Manager 풀이)이 머리의 첫 줄(세 신호 경고) 바로 다음에 리포트 전체에서 정확히 한 번 나옴을 고정함.
func TestW3ccRevertLineSecond(t *testing.T) {
	d := "2027-01-04"
	const revert = "- 사전 등록 되돌림: LS1(감사의견 비적정 매도) 때문에 파는 종목에서 오탐이 1건이라도 확인되면, LS1을 매도에서 경고로 내리는 change를 그 자리에서 올린다. 그전에 표본을 더 모으자는 말로 미루지 않는다.\n"
	for name, root := range map[string]string{
		"kr":      closesState(t, d, 0, func(int) [3]int { return [3]int{} }),
		"us only": w3ccUSOnly(t, d),
	} {
		head, body := w3cbReport(t, root, d)
		if !strings.Contains(head, "## 한계 — 먼저 읽을 것\n\n- 관리종목 · 상장폐지 / 횡령 · 배임 / 재무제표 재작성 — 자동 판정 없음(표본 전)\n"+revert) {
			t.Errorf("%s: revert line is not right after the first head line\n%s", name, head)
		}
		if n := strings.Count(head+body, "사전 등록 되돌림"); n != 1 {
			t.Errorf("%s: revert line count = %d, want 1", name, n)
		}
	}
}

// TestW3ccAuditUnconfirmedRatio 는 감사의견 확인 불가 비율 줄을 고정함(사람 D10 73 「확인 불가 비율이 20%를 넘으면 리포트에 경고」 ·
// D10 92 「고유 (종목, 접수번호) 기준, 사업보고서를 못 읽은 종목은 분모에서 빼고 옆에 따로」 · 「분자와 분모를 같이 찍어라. `확인 불가 3/12 (25.0%)` 꼴」).
// 머리말 · 「못 읽음」 · 「판정 0」 · 경고 꼬리 문구는 Manager. 「넘으면」 = 초과(정확히 20% 는 경고 아님 — D10 73 Manager 경계).
// 같은 문서를 보유 종목이 날마다 다시 받아도 한 번만 셈 · 같은 종목의 새 접수번호는 따로 셈 · 못 읽음(Audit 없음)은 분모에 안 섞음.
// W3c-A6(D10 93 · 94 · 95): 감사의견 줄의 경고 꼬리(5u > n)는 그 위 「감사 판정 불가」 머리 줄(5×(u+k) > n+k)로 바뀜 — 아래 「경고」 는 그 머리 줄을 뜻함.
// 못 읽음은 코드별 내역 · 보고서 없음 · 단계 뒤 접수를 0 이어도 찍음(문턱 · 가름 고정은 w3ca6_report_test.go).
func TestW3ccAuditUnconfirmedRatio(t *testing.T) {
	d1, d2, d3 := "2027-01-04", "2027-01-05", "2027-01-06"
	const pre = "- 감사의견(레인 B — 고유 종목·접수번호): "
	const us = " · US — (레인 B 는 KR 전용)"
	un := func(sym, filing string, held bool) LaneBRecord {
		return LaneBRecord{Symbol: sym, Held: held, Missing: []string{"audit_unconfirmed"}, Audit: w3ccAudit("unconfirmed", "", "", filing)}
	}
	ok := func(sym, filing, outcome string) LaneBRecord {
		return LaneBRecord{Symbol: sym, Missing: []string{}, LogicStop: w3ccStr(""), Audit: w3ccAudit(outcome, "", "", filing)}
	}
	nr := func(sym string) LaneBRecord { return LaneBRecord{Symbol: sym, Missing: []string{"audit_missing"}} }
	// 문서 5개(U·u1 · A·a1 · A·a2 · B·b1 · C·c1) 중 확인 불가 1 = 20.0% — 경고 아님. U·u1 은 사흘 받음(종목·일로 세면 3/7 로 경고가 남).
	// 못 읽음 X(이틀) · Y = 2종목 — 분모에 섞으면 1/8.
	base := map[string][]LaneBRecord{
		d1: {un("U", "u1", true), ok("A", "a1", "pass"), ok("B", "b1", "nonclean"), nr("X")},
		d2: {un("U", "u1", true), ok("A", "a2", "pass"), nr("X"), nr("Y")},
		d3: {un("U", "u1", true), ok("C", "c1", "pass")},
	}
	head, _ := w3cbReport(t, w3ccKR(t, []string{d1, d2, d3}, base), d3)
	// W3c-A6: 못 읽음은 코드별(nr 의 audit_missing 글자 그대로) · 보고서 없음 · 단계 뒤 접수는 0 이어도 찍음, 옛 경고 꼬리 대신 「감사 판정 불가」 머리 줄(5×(u+k) > n+k — 3/7)
	w3cbWant(t, "20% head", head, "- 감사 판정 불가 — 3/7 (42.9%) · 확인 불가 1 · 못 읽음 2\n"+pre+"KR 확인 불가 1/5 (20.0%) · 못 읽음 2 (audit_missing 2) · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	// 문서 하나 더 확인 불가(V·v1) → 2/6 = 33.3% 경고. 4/18 처럼 22.2% 도 경고(초과만).
	over := map[string][]LaneBRecord{d1: append(append([]LaneBRecord{}, base[d1]...), un("V", "v1", false)), d2: base[d2], d3: base[d3]}
	headOver, _ := w3cbReport(t, w3ccKR(t, []string{d1, d2, d3}, over), d3)
	w3cbWant(t, "33% head", headOver, "- 감사 판정 불가 — 4/8 (50.0%) · 확인 불가 2 · 못 읽음 2\n"+pre+"KR 확인 불가 2/6 (33.3%) · 못 읽음 2 (audit_missing 2) · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	var nine []LaneBRecord
	for _, s := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		nine = append(nine, ok("P"+s, "p"+s, "pass"))
	}
	nine = append(nine, un("Q", "q1", false), un("R", "r1", false))
	head9, _ := w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: nine}), d1)
	w3cbWant(t, "22% head", head9, "- 감사 판정 불가 — 2/9 (22.2%) · 확인 불가 2 · 못 읽음 0\n"+pre+"KR 확인 불가 2/9 (22.2%) · 못 읽음 0 · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	// 같은 문서의 갈래가 날마다 다르면(판정 규칙이 바뀐 뒤 단계) 하루라도 확인 불가면 확인 불가로 셈(Manager — 제동 줄이라 경고 쪽).
	flip := map[string][]LaneBRecord{d1: {un("W", "w1", true)}, d2: {ok("W", "w1", "pass")}}
	headFlip, _ := w3cbReport(t, w3ccKR(t, []string{d1, d2}, flip), d2)
	w3cbWant(t, "flip head", headFlip, "- 감사 판정 불가 — 1/1 (100.0%) · 확인 불가 1 · 못 읽음 0\n"+pre+"KR 확인 불가 1/1 (100.0%) · 못 읽음 0 · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	// 고유 묶음의 종목 쪽 — 접수번호가 빈 두 종목(S1 · S2)은 문서 둘로 셈(접수번호만으로 묶으면 1/2 로 줄어듦).
	headSym, _ := w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: {un("S1", "", false), un("S2", "", false), ok("P", "p1", "pass")}}), d1)
	w3cbWant(t, "empty filing head", headSym, "- 감사 판정 불가 — 2/3 (66.7%) · 확인 불가 2 · 못 읽음 0\n"+pre+"KR 확인 불가 2/3 (66.7%) · 못 읽음 0 · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	// 확인 불가 0 · 판정 있음(가장 흔한 경우) → 「판정 0」 이 아니라 0/3 (0.0%), 경고 없음(Manager 독립 변이 n==0 → u==0 생존 닫기).
	headNoUn, _ := w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: {ok("A", "a1", "pass"), ok("B", "b1", "nonclean"), ok("C", "c1", "pass")}}), d1)
	w3cbWant(t, "no unconfirmed head", headNoUn, pre+"KR 확인 불가 0/3 (0.0%) · 못 읽음 0 · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	if strings.Contains(headNoUn, "감사 판정 불가") {
		t.Errorf("no unconfirmed: judge-fail head at 0/3\n%s", headNoUn)
	}
	// 판정이 하나도 없으면(전부 못 읽음) 비율을 안 씀(0 으로 나누지 않음).
	headZero, _ := w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: {nr("X")}}), d1)
	w3cbWant(t, "zero head", headZero, "- 감사 판정 불가 — 1/1 (100.0%) · 확인 불가 0 · 못 읽음 1\n"+pre+"KR 판정 0 · 못 읽음 1 (audit_missing 1) · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	// 레인 B 기록이 없거나 KR 상태가 없으면 「이 기간 기록 없음」(0 이 아님).
	for name, root := range map[string]string{
		"no lane B": closesState(t, d1, 0, func(int) [3]int { return [3]int{} }),
		"no KR":     w3ccUSOnly(t, d1),
	} {
		h, _ := w3cbReport(t, root, d1)
		w3cbWant(t, name+" head", h, pre+"KR "+reportNoRecord+us+"\n")
	}
}

// TestW3ccUnjudgedStreak 는 논리 손절 판정 불가 연속 3회 경고를 고정함(사람 D10 66 「판정 불가가 3거래일 연속이면 리포트에 경고」 ·
// D10 92 「그 종목의 연속된 판정 시도 3회로 읽는다」 · 「기록이 없는 날은 세지도, 끊지도 않는다」 · 「줄에는 종목 · 세 날짜 · 사유 코드를 함께 적는다」).
// Manager(D10 92 (i)(ii)): 판정 시도 = 그 종목 기록이 있는 KR 신호 단계 날 · 줄을 끊는 것은 판정이 선 기록(사유 없음 "" 포함)뿐 · 보유 · 후보 가리지 않음 ·
// 사유 코드 = 그 세 기록의 missing(중복 없이, 글자 그대로 — 비면 「기록 없음」) · 3회보다 길면 가장 최근 세 날짜 + 「(연속 d회)」 · 줄이 여럿이면 가장 최근 줄.
func TestW3ccUnjudgedStreak(t *testing.T) {
	var days []string
	for i := 0; i < 7; i++ {
		days = append(days, addDays(t, "2027-01-04", i))
	}
	const pre = "- 논리 손절 판정 불가 연속 3회(레인 B — 종목 · 날짜 · 사유 코드(상태 결측 전체)): "
	const us = " · US — (레인 B 는 KR 전용)"
	nilRec := func(sym string, held bool, miss ...string) LaneBRecord {
		return LaneBRecord{Symbol: sym, Held: held, Missing: append([]string{}, miss...)}
	}
	judged := func(sym string) LaneBRecord {
		return LaneBRecord{Symbol: sym, Missing: []string{}, LogicStop: w3ccStr("")}
	}
	recs := map[string][]LaneBRecord{}
	add := func(i int, r LaneBRecord) { recs[days[i]] = append(recs[days[i]], r) }
	// A(후보): 0 · 2 · 4 일 판정 불가, 1 · 3 일 기록 없음 → 기록 없는 날은 끊지 않음 → 경고.
	add(0, nilRec("A", false, "cb_list_hold"))
	add(2, nilRec("A", false, "cb_list_hold"))
	add(4, nilRec("A", false, "cb_list_hold"))
	// B: 0 · 1 판정 불가, 2 판정(사유 없음), 3 · 4 판정 불가 → 판정이 선 날이 끊음 → 경고 없음.
	add(0, nilRec("B", false, "x"))
	add(1, nilRec("B", false, "x"))
	add(2, judged("B"))
	add(3, nilRec("B", false, "x"))
	add(4, nilRec("B", false, "x"))
	// C(보유): 0~3 판정 불가 4회 → 가장 최근 세 날짜(1 · 2 · 3)와 그 세 기록의 사유(중복 없이 a, b) + (연속 4회).
	add(0, nilRec("C", true, "z"))
	add(1, nilRec("C", true, "a"))
	add(2, nilRec("C", true, "b", "a"))
	add(3, nilRec("C", true))
	// D: 2회 → 경고 없음.
	add(0, nilRec("D", false, "y"))
	add(1, nilRec("D", false, "y"))
	// E: 정확히 3회 · 사유가 다 비어 있음 → 「사유 기록 없음」.
	add(0, nilRec("E", false))
	add(1, nilRec("E", false))
	add(2, nilRec("E", false))
	// F: 0~2 판정 불가, 3 판정, 4~6 판정 불가 → 줄 둘 중 가장 최근(4 · 5 · 6).
	for _, i := range []int{0, 1, 2} {
		add(i, nilRec("F", false, "old"))
	}
	add(3, LaneBRecord{Symbol: "F", Missing: []string{}, LogicStop: w3ccStr(LogicStopOperatingTurn), LogicStopFiling: "f1"})
	for _, i := range []int{4, 5, 6} {
		add(i, nilRec("F", false, "new"))
	}
	head, _ := w3cbReport(t, w3ccKR(t, days, recs), days[6])
	w3cbWant(t, "head", head, pre+"KR 4종목"+us+" — **경고**\n"+
		"  - A "+days[0]+" · "+days[2]+" · "+days[4]+" · 사유 cb_list_hold\n"+
		"  - C "+days[1]+" · "+days[2]+" · "+days[3]+" · 사유 a, b (연속 4회)\n"+
		"  - E "+days[0]+" · "+days[1]+" · "+days[2]+" · 사유 기록 없음\n"+
		"  - F "+days[4]+" · "+days[5]+" · "+days[6]+" · 사유 new\n- ")
	// 연속 3회가 없으면 0종목(경고 없음), 기록이 없으면 「이 기간 기록 없음」.
	headNone, _ := w3cbReport(t, w3ccKR(t, days[:2], map[string][]LaneBRecord{days[0]: recs[days[0]], days[1]: recs[days[1]]}), days[1])
	w3cbWant(t, "none head", headNone, pre+"KR 0종목"+us+"\n- ")
	for name, root := range map[string]string{
		"no lane B": closesState(t, days[0], 0, func(int) [3]int { return [3]int{} }),
		"no KR":     w3ccUSOnly(t, days[0]),
	} {
		h, _ := w3cbReport(t, root, days[0])
		w3cbWant(t, name+" head", h, pre+"KR "+reportNoRecord+us+"\n- ")
	}
}

// TestW3ccUnjudgedStreakClosedRun 은 판정이 선 기록이 끊은 줄(끝까지 열린 줄이 아님)도 문턱에 닿았으면 경고에 남음을 고정함(D10 92 (ii)).
// G: 0~2 판정 불가 → 3 판정이 끊음 → 4 판정 불가 1회(문턱 밑) — 끊긴 정확히 3회 줄이 남아야 함(>= 가 > 가 되면 빠짐).
// H: 0~2 → 3 판정 → 4~7(4회) → 8 판정 — 끊긴 줄이 둘이면 가장 최근 줄(4~7)의 마지막 세 날짜 + (연속 4회).
func TestW3ccUnjudgedStreakClosedRun(t *testing.T) {
	var days []string
	for i := 0; i < 9; i++ {
		days = append(days, addDays(t, "2027-01-04", i))
	}
	recs := map[string][]LaneBRecord{}
	add := func(i int, sym string, judged bool, miss string) {
		r := LaneBRecord{Symbol: sym, Missing: []string{}}
		if judged {
			r.LogicStop = w3ccStr("")
		} else {
			r.Missing = []string{miss}
		}
		recs[days[i]] = append(recs[days[i]], r)
	}
	for _, i := range []int{0, 1, 2} {
		add(i, "G", false, "g")
		add(i, "H", false, "old")
	}
	add(3, "G", true, "")
	add(3, "H", true, "")
	add(4, "G", false, "late")
	for _, i := range []int{4, 5, 6, 7} {
		add(i, "H", false, "new")
	}
	add(8, "H", true, "")
	head, _ := w3cbReport(t, w3ccKR(t, days, recs), days[8])
	w3cbWant(t, "head", head, "- 논리 손절 판정 불가 연속 3회(레인 B — 종목 · 날짜 · 사유 코드(상태 결측 전체)): KR 2종목 · US — (레인 B 는 KR 전용) — **경고**\n"+
		"  - G "+days[0]+" · "+days[1]+" · "+days[2]+" · 사유 g\n"+
		"  - H "+days[5]+" · "+days[6]+" · "+days[7]+" · 사유 new (연속 4회)\n- ")
}

// TestW3ccUnjudgedStreakOneSymbol 은 문턱에 닿은 종목이 정확히 하나일 때도 머리 줄에 경고가 붙고, 0 일 때는 안 붙음을 고정함
// (Manager 독립 변이 len(rows) > 0 → > 1 생존 닫기).
func TestW3ccUnjudgedStreakOneSymbol(t *testing.T) {
	var days []string
	for i := 0; i < 3; i++ {
		days = append(days, addDays(t, "2027-01-04", i))
	}
	const pre = "- 논리 손절 판정 불가 연속 3회(레인 B — 종목 · 날짜 · 사유 코드(상태 결측 전체)): "
	const us = " · US — (레인 B 는 KR 전용)"
	one, none := map[string][]LaneBRecord{}, map[string][]LaneBRecord{}
	for _, d := range days {
		one[d] = []LaneBRecord{{Symbol: "A", Missing: []string{"m"}}, {Symbol: "B", Missing: []string{}, LogicStop: w3ccStr("")}}
		none[d] = []LaneBRecord{{Symbol: "B", Missing: []string{}, LogicStop: w3ccStr("")}}
	}
	head, _ := w3cbReport(t, w3ccKR(t, days, one), days[2])
	w3cbWant(t, "one head", head, pre+"KR 1종목"+us+" — **경고**\n  - A "+days[0]+" · "+days[1]+" · "+days[2]+" · 사유 m\n- ")
	head0, _ := w3cbReport(t, w3ccKR(t, days, none), days[2])
	w3cbWant(t, "zero head", head0, pre+"KR 0종목"+us+"\n- ")
}

// TestW3ccLaneAOtherTakeProfitMarkets 는 「그 밖 익절 사유」 줄이 전량 익절(target_full:half_unavailable)을 세지 않고
// (그것만 있으면 줄이 없음, 섞이면 건수에 안 들어감) US 레인 A 체결도 KR 과 합산함을 고정함(Manager 독립 변이 생존 둘 닫기 —
// reasonTargetFull 조건 삭제 · 시장 순회를 KR 만으로).
func TestW3ccLaneAOtherTakeProfitMarkets(t *testing.T) {
	d := "2027-01-04"
	tp := func(m Market, sym, reason string) Trade {
		x := sellTrade(m, sym, "1")
		x.Kind, x.Reason, x.Level = TradeTakeProfit, reason, "110"
		return x
	}
	// 전량 익절만 → 줄 없음.
	full := t.TempDir()
	writeSynth(t, full, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{
		AccountA: {buyTrade(MarketKR, "H", "1", "1"), tp(MarketKR, "H", reasonTargetFull)},
	}})
	writeSynth(t, full, MarketKR, d, stageSignals, synthStage{})
	_, body := w3cbReport(t, full, d)
	if strings.Contains(body, "그 밖 익절 사유") {
		t.Errorf("target_full alone prints an other take-profit line\n%s", body)
	}
	// KR 모르는 사유 1 + 전량 익절 1 · US 모르는 사유 1 → 2건(전량 익절 빠짐, US 합산).
	mixed := t.TempDir()
	writeSynth(t, mixed, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{
		AccountA: {buyTrade(MarketKR, "H", "1", "1"), tp(MarketKR, "H", reasonTargetFull), buyTrade(MarketKR, "M", "2", "2"), tp(MarketKR, "M", "mystery")},
	}})
	writeSynth(t, mixed, MarketKR, d, stageSignals, synthStage{})
	writeSynth(t, mixed, MarketUS, d, StageFills, synthStage{trades: map[string][]Trade{
		AccountA: {buyTrade(MarketUS, "U", "2", "2"), tp(MarketUS, "U", "us_odd")},
	}})
	writeSynth(t, mixed, MarketUS, d, stageSignals, synthStage{})
	_, bodyMixed := w3cbReport(t, mixed, d)
	w3cbWant(t, "mixed body", bodyMixed, "- 그 밖 익절 사유 2건(mystery, us_odd)\n")
}

// TestW3ccHeldNoncleanOneLine 은 원문 문장의 줄 끊는 글자가 모두 표시에서 「 / 」 가 됨을 고정함(목록 한 행이 여러 줄로 깨지지 않게 —
// \r\n 은 한 번만 바뀜, 외톨이 \r · \v · \f · NEL · U+2028 · U+2029 도 줄을 끊는 글자라 같이 바꿈).
func TestW3ccHeldNoncleanOneLine(t *testing.T) {
	d := "2027-01-04"
	recs := map[string][]LaneBRecord{d: {{Symbol: "S", Held: true, Missing: []string{}, LogicStop: w3ccStr(""),
		Audit: w3ccAudit("nonclean", "한정", "a\r\nb\rc\vd\fe\u0085f g h\ni", "f1")}}}
	_, body := w3cbReport(t, w3ccKR(t, []string{d}, recs), d)
	want := "- " + d + " S · 낱말 「한정」 · 원문 「a / b / c / d / e / f / g / h / i」 · 접수번호 f1 · 논리 손절 사유 없음\n"
	if !strings.Contains(body, want) {
		t.Errorf("one-line sentence missing\nwant %q\n%s", want, body)
	}
}

// TestW3ccLadderExhaustedHeldOnly 는 사다리 소진 줄이 held 사건만 셈을 고정함(review §39 g15 닫기 — 「held 아닌 사건 + ladder_exhausted」 행).
func TestW3ccLadderExhaustedHeldOnly(t *testing.T) {
	d := "2027-01-04"
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{events: []Event{
		{Account: AccountB, Market: MarketKR, Symbol: "L", Kind: EventHeld, Reason: "ladder_exhausted"},
		{Account: AccountB, Market: MarketKR, Symbol: "M", Kind: EventNotHeld, Reason: "ladder_exhausted"},
	}})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{})
	head, _ := w3cbReport(t, root, d)
	w3cbWant(t, "head", head, "- 사다리 소진(7단계 종료)(레인 B — 8단계 이상 가격, 더 팔지 않음 · 계좌·종목·일 건수와 종목): KR 1("+d+" B L) · US — (레인 B 는 KR 전용)\n")
}

// TestW3ccUnknownExitReasons 는 모르는 익절 · 손절 사유가 체결 줄 · 건수에서 조용히 빠지지 않고 「그 밖」 으로 원문 글자와 함께 나옴을 고정함
// (review §39 (d) · 사람 D10 92 조건 4 「「그 밖」 사유로 묶을 때 원문 문자열을 함께 남긴다」). 문구는 Manager. 빈 사유는 「""」 로 보임.
// 아는 꼴: 익절 target_half · target_full:half_unavailable · step_<숫자>[:avg_lowered], 손절 "" · delayed_stop.
func TestW3ccUnknownExitReasons(t *testing.T) {
	d := "2027-01-04"
	tr := func(kind, reason, level string) Trade {
		x := sellTrade(MarketKR, "T", "1")
		x.Kind, x.Reason, x.Level = kind, reason, level
		return x
	}
	for _, c := range []struct {
		t    Trade
		want string
	}{
		{tr(TradeTakeProfit, "mystery", "1000"), "그 밖 익절(mystery) — 1000 도달"},
		{tr(TradeTakeProfit, "", "1000"), "그 밖 익절(\"\") — 1000 도달"},
		{tr(TradeTakeProfit, "step_x", "1000"), "그 밖 익절(step_x) — 1000 도달"},
		{tr(TradeTakeProfit, "step_", "1000"), "그 밖 익절(step_) — 1000 도달"},
		{tr(TradeTakeProfit, "step_2:avg_lowered:x", "1000"), "그 밖 익절(step_2:avg_lowered:x) — 1000 도달"},
		{tr(TradeTakeProfit, "target_full", "1000"), "그 밖 익절(target_full) — 1000 도달"},
		{tr(TradeTakeProfit, "step_3", "1000"), "분할 매도 3단계 — 1000 도달"},
		{tr(TradeTakeProfit, "step_12:avg_lowered", "1000"), "분할 매도 12단계 — 1000 도달 · 평단 변동으로 단계 하향"},
		{tr(TradeTakeProfit, "target_half", "1000"), "목표가 1/2 익절 — 1000 도달"},
		{tr(TradeStop, "", "900"), "3 ATR 손절 — 900 이탈"},
		{tr(TradeStop, "delayed_stop", "900"), "3 ATR 손절 — 900 이탈 · 지연 손절"},
		{tr(TradeStop, "weird", "900"), "3 ATR 손절 — 900 이탈 · 그 밖(weird)"},
		{tr(TradeOpenSell, "ma60_break_volume", "900"), ""},
		{buyTrade(MarketKR, "T", "1", "1"), ""},
	} {
		if got := exitPhrase(c.t); got != c.want {
			t.Errorf("exitPhrase(%s %q) = %q, want %q", c.t.Kind, c.t.Reason, got, c.want)
		}
	}
	// 리포트 체결 줄 · 건수에도 들어감(조용히 빠지지 않음).
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{AccountB: {tr(TradeTakeProfit, "mystery", "1000"), tr(TradeStop, "weird", "900")}}})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{})
	head, _ := w3cbReport(t, root, d)
	w3cbWant(t, "head", head, "- 손절 · 목표 · 분할 매도 체결(사유 — 규칙 값): KR 2건 · US "+reportNoRecord+"\n"+
		"  - KR "+d+" B T 그 밖 익절(mystery) — 1000 도달\n"+
		"  - KR "+d+" B T 3 ATR 손절 — 900 이탈 · 그 밖(weird)\n")
}

// TestW3ccLaneAOtherTakeProfit 는 레인 A 익절 통계가 아는 사유(target_half · target_full)만 세고, 그 밖 사유는 통계에서 빼되 같은 절에
// 「그 밖 익절 사유 <n>건(<사유>…)」 로 원문 글자와 함께 적음을 고정함(review §39 (d) · 사람 D10 92 조건 4, 문구 Manager). 0건이면 줄 없음(골든 불변).
func TestW3ccLaneAOtherTakeProfit(t *testing.T) {
	d := "2027-01-04"
	root := t.TempDir()
	tp := func(sym, reason string) Trade {
		x := sellTrade(MarketKR, sym, "1")
		x.Kind, x.Reason, x.Level = TradeTakeProfit, reason, "110"
		return x
	}
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{
		AccountA: {buyTrade(MarketKR, "H", "2", "2"), tp("H", "target_half"), buyTrade(MarketKR, "M", "2", "2"), tp("M", "mystery"), tp("M", ""), tp("M", "mystery")},
		AccountB: {tp("B", "zzz")},
	}})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{})
	_, body := w3cbReport(t, root, d)
	w3cbWant(t, "body", body, "## 레인 A 익절(목표가 1/2)\n\n- 전체: 1건 · 평균 보유 0.0거래일 · 그중 절반 불가로 전량 익절 0건\n"+
		"- 매입 시 52주 고가 대비 -40% 이하였던 종목: — (목표가가 사실상 진입가 + 2 × 진입 ATR — 52주 고가가 멀어 min 의 2 ATR 쪽)\n"+
		"- 그 밖 익절 사유 3건(\"\", mystery)\n\n## ")
	empty := closesState(t, d, 0, func(int) [3]int { return [3]int{} })
	_, body0 := w3cbReport(t, empty, d)
	if strings.Contains(body0, "그 밖 익절 사유") {
		t.Errorf("zero other take-profit still prints a line\n%s", body0)
	}
}

// TestW3ccFractionalFullTakeProfit 는 절반 불가 전량 익절 문장을 고정함: 1주는 사람 D10 83 원문 「1주 포지션, 절반 불가로 전량 익절」 그대로,
// 그 밖 수량은 사람 D10 88 「「보유 전량(0.43주)」 형태로 수량을 앞세워라」 · D10 92 조건 5 「수량 네 자리(`0.0100`)와 「절반 내림 0」 사유를 함께」
// (낱말 배치는 Manager). 수량은 원장 표기 그대로(자릿수를 다듬지 않음).
func TestW3ccFractionalFullTakeProfit(t *testing.T) {
	full := func(qty string) Trade {
		x := sellTrade(MarketUS, "F", "0")
		x.Kind, x.Reason, x.Level, x.Qty = TradeTakeProfit, "target_full:half_unavailable", "12.34", qty
		return x
	}
	for qty, want := range map[string]string{
		"1":      "목표가 전량 익절 — 12.34 도달 · 1주 포지션, 절반 불가로 전량 익절",
		"0.0100": "목표가 전량 익절 — 12.34 도달 · 보유 전량(0.0100주) · 절반 내림 0 — 절반 불가로 전량 익절",
		"0.43":   "목표가 전량 익절 — 12.34 도달 · 보유 전량(0.43주) · 절반 내림 0 — 절반 불가로 전량 익절",
		// 1주 판정은 값 비교 — US 원장 표기 "1.0000"(qtyDigits 4)도 1주(halfQty 가 정수 수량을 1주 단위로 내려 절반 0).
		"1.0000": "목표가 전량 익절 — 12.34 도달 · 1주 포지션, 절반 불가로 전량 익절",
		"0.0199": "목표가 전량 익절 — 12.34 도달 · 보유 전량(0.0199주) · 절반 내림 0 — 절반 불가로 전량 익절",
		// 값이 1 이 아니거나(뒤 0 떼기로 "10" 이 "1" 이 되면 안 됨 · 1 초과) 읽을 수 없으면(빈 글자) 1 로 치지 않음 — 글자 그대로 「보유 전량」.
		"10":     "목표가 전량 익절 — 12.34 도달 · 보유 전량(10주) · 절반 내림 0 — 절반 불가로 전량 익절",
		"1.0001": "목표가 전량 익절 — 12.34 도달 · 보유 전량(1.0001주) · 절반 내림 0 — 절반 불가로 전량 익절",
		"":       "목표가 전량 익절 — 12.34 도달 · 보유 전량(주) · 절반 내림 0 — 절반 불가로 전량 익절",
		"x1":     "목표가 전량 익절 — 12.34 도달 · 보유 전량(x1주) · 절반 내림 0 — 절반 불가로 전량 익절",
	} {
		if got := exitPhrase(full(qty)); got != want {
			t.Errorf("exitPhrase(qty %s) = %q, want %q", qty, got, want)
		}
	}
}

// TestW3ccAuditOutcomeLiterals 는 리포트가 쓰는 감사의견 갈래 글자가 판정기 상수와 같음을 고정함 — 리포트는 opendart_audit.go(네트워크 파일)에
// 닿지 않으려고 글자를 따로 둠(TestDiscFormatReasonsMatchClient 와 같은 까닭).
func TestW3ccAuditOutcomeLiterals(t *testing.T) {
	if reportAuditNonClean != string(DartAuditNonClean) || reportAuditPass != string(DartAuditPass) || reportAuditUnconfirmed != string(DartAuditUnconfirmed) {
		t.Errorf("report audit literals %q %q %q differ from %q %q %q", reportAuditNonClean, reportAuditPass, reportAuditUnconfirmed,
			DartAuditNonClean, DartAuditPass, DartAuditUnconfirmed)
	}
}

// TestW3ccAuditUnknownOutcomeFails 는 감사의견을 읽은 기록(Audit 있음)의 갈래가 nonclean · pass · unconfirmed 셋 밖이면(빈 글자 포함)
// 리포트가 실패함을 고정함(Manager 판정 — D10 92 조건 2 「새로 추정하거나 기본값을 만들지 않는다」: 모르는 갈래를 「확인됨」 으로 세면 기본값을 준 것).
// upside_nonpositive 양수 표지와 같은 처리 — 상태 결함을 숫자로 바꾸지 않음. 세 값은 통과(보유 · 후보 가리지 않음).
func TestW3ccAuditUnknownOutcomeFails(t *testing.T) {
	d := "2027-01-04"
	rec := func(sym, outcome string, held bool) LaneBRecord {
		return LaneBRecord{Symbol: sym, Held: held, Missing: []string{}, LogicStop: w3ccStr(""), Audit: w3ccAudit(outcome, "", "", "f-"+sym)}
	}
	for _, bad := range []string{"", "other", "Pass", "pass "} {
		root := w3ccKR(t, []string{d}, map[string][]LaneBRecord{d: {rec("A", "pass", false), rec("B", bad, false)}})
		_, err := Report(root, d)
		want := fmt.Sprintf("report: a233: report: %s B audit outcome %q is not a known outcome", d, bad) // 앞의 「report: 」 는 Report 의 감싸기
		if err == nil || err.Error() != want {
			t.Errorf("outcome %q: err = %v, want %q", bad, err, want)
		}
	}
	// 보유 기록의 모르는 갈래도 같음(보유 중 비적정 절에 조용히 안 빠짐).
	if _, err := Report(w3ccKR(t, []string{d}, map[string][]LaneBRecord{d: {rec("H", "x", true)}}), d); err == nil {
		t.Errorf("held unknown outcome: no error")
	}
	for _, ok := range []string{"nonclean", "pass", "unconfirmed"} {
		if _, err := Report(w3ccKR(t, []string{d}, map[string][]LaneBRecord{d: {rec("A", ok, true)}}), d); err != nil {
			t.Errorf("outcome %q: %v", ok, err)
		}
	}
}
