package main

// review4_report_test.go 는 리뷰 넷의 리포트 수리 다섯을 고정함(사람 결정 2026-12-21 「리포트 수리(C4, C5, C6, C9, 외부 d2-3)도 매매 판정을
// 건드리지 않는 범위에서 함께 정리」, design D10 145). 전부 리포트 글자만 바꿈 — 원장 · 주문 · 판정 코드는 읽기만 함.
// 원장은 손으로 만든 합성 상태(writeSynth), 날짜 · 종목은 지어낸 값.

import (
	"strings"
	"testing"
)

var r4Days = []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07"}

// r4Regimes 는 시장 m 에 신호 단계를 날마다 하나씩 씀(체결 단계도 같이 — 리포트가 읽는 상태 모양).
func r4Regimes(t *testing.T, root string, m Market, seq ...RegimeResult) {
	t.Helper()
	for i := range seq {
		writeSynth(t, root, m, r4Days[i], StageFills, synthStage{})
		writeSynth(t, root, m, r4Days[i], stageSignals, synthStage{regime: &seq[i]})
	}
}

// TestReview4RegimeLinesKeepUnjudgedApart 는 국면 판정 불가 날이 「방어」 에 섞이지 않음을 고정함(리뷰 C4): 판정 불가 날도 국면 값은 방어로
// 저장되지만(상한은 방어 · 감축 0 · 매수 0) 실제 방어와 효과가 달라, 국면 쏠림 줄과 국면별 성과 표가 따로 셈.
func TestReview4RegimeLinesKeepUnjudgedApart(t *testing.T) {
	root := t.TempDir()
	r4Regimes(t, root, MarketKR,
		RegimeResult{Regime: RegimeOffense},
		RegimeResult{Regime: RegimeDefense},
		RegimeResult{Regime: RegimeDefense, Code: ReasonIndexBarMissing, Reason: ReasonIndexBarMissing},
		RegimeResult{Regime: RegimeOffense})
	head, body := w3cbReport(t, root, r4Days[3])
	w3cbWant(t, "regime skew", head, "- 국면 쏠림(신호 단계 국면 일수): KR 공격 2일 · 중립 0일 · 방어 1일 · 판정 불가 1일 · US "+reportNoRecord+"\n")
	// 국면별 성과는 「그날 상한을 정한 전날 신호 국면」 별: 첫날 · 공격(둘째 날) · 방어(셋째 날) · 판정 불가(넷째 날).
	for _, row := range []string{"| KR | 공격 | 1 |", "| KR | 방어 | 1 |", "| KR | 판정 불가 | 1 |", "| KR | 첫날(직전 신호 없음) | 1 |"} {
		if !strings.Contains(body, row) {
			t.Errorf("regime performance lacks %q\n%s", row, body)
		}
	}
}

// TestReview4RegimePerformanceUSLaneBCells 는 국면별 성과 표의 US 행에서 B · B-noavg 칸이 0.00 이 아니라 「레인 B 는 KR 전용」 임을 고정함
// (리뷰 C9 — 원장은 B 계좌에도 US 현금을 두어 변화 0 이 관측값처럼 보였음. 계좌 표와 같은 문구). KR 행은 그대로 금액.
func TestReview4RegimePerformanceUSLaneBCells(t *testing.T) {
	root := t.TempDir()
	r4Regimes(t, root, MarketKR, RegimeResult{Regime: RegimeOffense})
	r4Regimes(t, root, MarketUS, RegimeResult{Regime: RegimeOffense})
	_, body := w3cbReport(t, root, r4Days[0])
	i := strings.Index(body, "\n## 국면별 성과")
	if i < 0 {
		t.Fatalf("no regime performance section\n%s", body)
	}
	sec := body[i+1:]
	if j := strings.Index(sec, "\n## "); j >= 0 {
		sec = sec[:j]
	}
	const only = "— (레인 B 는 KR 전용)"
	us, kr := 0, 0
	for _, l := range strings.Split(sec, "\n") {
		switch {
		case strings.HasPrefix(l, "| US |"):
			us++
			if !strings.HasSuffix(l, "| "+only+" | "+only+" |") {
				t.Errorf("US row %q, want the B and B-noavg cells to say %q", l, only)
			}
		case strings.HasPrefix(l, "| KR |"):
			kr++
			if strings.Contains(l, only) {
				t.Errorf("KR row %q must keep amounts", l)
			}
		}
	}
	if us != 1 || kr != 1 {
		t.Errorf("rows US %d KR %d, want 1 and 1 — fixture no longer reaches the table\n%s", us, kr, sec)
	}
}

// TestReview4DisclosureGapsCountOtherRecords 는 레인 B 기록과 레인 A 논리 손절 기록의 공시 결측(형식 오류 · 원문 없음 · 갱신 못 함)이 리포트에
// 세어짐을 고정함(리뷰 C5 — 기존 세 줄은 레인 A 점수 기록만 셈. 「그날 갱신을 못 한 종목은 리포트에 건수와 종목」 D10 72 의 보유 종목이 빠졌음).
// 기존 세 줄은 그대로 두고 기록 종류마다 한 줄을 더함. 판정은 기존 도우미(discFormatMiss · discBackfillMiss · refresh_deferred)와 같음.
func TestReview4DisclosureGapsCountOtherRecords(t *testing.T) {
	root := t.TempDir()
	logic := func(sym string, miss ...string) LaneALogicRecord {
		return LaneALogicRecord{Symbol: sym, Missing: append([]string{}, miss...)}
	}
	day := func(i int, b []LaneBRecord, a []LaneALogicRecord) {
		writeSynth(t, root, MarketKR, r4Days[i], StageFills, synthStage{})
		writeSynth(t, root, MarketKR, r4Days[i], stageSignals, synthStage{in: StageInput{LaneBRecords: b, LaneALogic: a}})
	}
	day(0, []LaneBRecord{
		w3ca6Miss("X", "company_not_json", "fnltt_schema"),
		w3ca6Miss("Y", disclosureGapDeferred),
		w3ca6Miss("W", "cvbd_"+disclosureGapBackfill),
		w3ca6Miss("V"),
		w3ca6Miss("N", "dps_report_absent", "company_http_status"), // 형식 오류 · 원문 없음 · 갱신 못 함 어느 것도 아님
	}, []LaneALogicRecord{logic("Z", disclosureGapDeferred), logic("Q", "fnltt_schema"), logic("P")})
	day(1, []LaneBRecord{w3ca6Miss("Y", disclosureGapDeferred)}, nil)
	writeSynth(t, root, MarketUS, r4Days[0], StageFills, synthStage{})
	writeSynth(t, root, MarketUS, r4Days[0], stageSignals, synthStage{})
	head, _ := w3cbReport(t, root, r4Days[1])
	w3cbWant(t, "other record gaps", head,
		"- 레인 B 공시 기록의 결측(위 세 줄은 레인 A 점수 기록만 셈 — 종목·일 건수): KR 형식 오류 문서 2 · 종목·일 1 / 원문 없음 1 / 갱신 못 함 2("+
			r4Days[0]+": Y; "+r4Days[1]+": Y) · US — (레인 B 는 KR 전용)\n",
		"- 레인 A 논리 손절 기록의 결측(위 세 줄은 레인 A 점수 기록만 셈 — 종목·일 건수): KR 형식 오류 문서 1 · 종목·일 1 / 원문 없음 0 / 갱신 못 함 1("+
			r4Days[0]+": Z) · US "+reportNoRecord+"\n")
}

// TestReview4AuditUnreadNamesTheRecordedReason 은 감사의견을 못 읽은 기록에 audit_ 코드가 없을 때 그 기록의 결측 사유를 그대로 적음을 고정함
// (리뷰 C6 — 수집 미룸 · 정기보고서 없음처럼 사유가 기록돼 있는데 「사유 기록 없음」 으로 적었음). 「사유 기록 없음」 은 결측 사유가 정말 빈 기록만.
// 세는 수(못 읽음 k)와 머리 줄 문턱은 그대로임 — 경고 줄을 좁히지 않음(넓은 읽기, D10 92).
func TestReview4AuditUnreadNamesTheRecordedReason(t *testing.T) {
	d := r4Days[0]
	head := w3ca6Head(t, []string{d}, map[string][]LaneBRecord{d: append(w3ca6Docs(3, 0),
		w3ca6Miss("R", disclosureGapDeferred),
		w3ca6Miss("Q", "logic_stop_undecided", "no_periodic_report"),
		w3ca6Miss("S", "audit_schema", "logic_stop_undecided"), // audit_ 코드가 있으면 그 코드만(다른 사유를 덧붙이지 않음)
		w3ca6Miss("E"))})
	w3cbWant(t, "unread reasons", head,
		"- 감사 판정 불가 — 4/7 (57.1%) · 확인 불가 0 · 못 읽음 4\n"+
			w3ca6Pre+"KR 확인 불가 0/3 (0.0%) · 못 읽음 4 (audit_schema 1 · 감사 코드 없음(logic_stop_undecided) 1 · 감사 코드 없음(no_periodic_report) 1 · "+
			"감사 코드 없음(refresh_deferred) 1 · 사유 기록 없음 1) · 보고서 없음 0 · 단계 뒤 접수 0"+w3ca6US+"\n")
}

// TestReview4GapLineUsesTheAccountCap 은 지수 봉 구멍 줄의 「한 칸 아래」 숫자가 그 시장에서 매수하는 계좌의 실제 상한임을 고정함(외부 리뷰 d2-3):
// US 는 계좌 A 뿐이고 중립 · 200일선 아래면 상한이 이미 0.50 이라 「0.70 → 0.50」 이 아니라 「0.50 → 0.50」(체결 때 placeBuy 가 읽는 accountCap 과 같은 값).
// KR 은 세 계좌 모두 국면 상한 그대로라 전과 같음. 문장 꼴(D10 137 (자))은 그대로.
func TestReview4GapLineUsesTheAccountCap(t *testing.T) {
	for _, c := range []struct {
		name   string
		regime RegimeResult
		kr, us string
	}{
		{"neutral below the 200-day line", RegimeResult{Regime: RegimeNeutral, IndexGapCount: 3}, "0.70 → 0.50", "0.50 → 0.50"},
		{"neutral above the 200-day line", RegimeResult{Regime: RegimeNeutral, Code: CodeBelow20Above200, IndexGapCount: 3}, "0.70 → 0.50", "0.70 → 0.50"},
		{"offense", RegimeResult{Regime: RegimeOffense, IndexGapCount: 3}, "0.90 → 0.70", "0.90 → 0.70"},
	} {
		root := t.TempDir()
		r4Regimes(t, root, MarketKR, c.regime)
		r4Regimes(t, root, MarketUS, c.regime)
		head, _ := w3cbReport(t, root, r4Days[0])
		for m, want := range map[Market]string{MarketKR: c.kr, MarketUS: c.us} {
			if w := string(m) + " 지금 k=3(없음 · 그중 최근 20봉 구간 안 0) — 매수 상한 한 칸 아래(" + want + ") — 정정 매도 없음"; !strings.Contains(head, w) {
				t.Errorf("%s: gap line lacks %q\n%s", c.name, w, head)
			}
		}
	}
}
