package main

import (
	"strings"
	"testing"
)

// v5d_test.go 는 V5d(사람 회신 2026-12-10 16:40 1절)의 리포트 시험임: 원문 「결측(봉 부족)과 0을 원장에서 구분해서 남겨라 … 0에는 atr_zero,
// 봉 부족에는 atr_unavailable. 새 문구를 리포트에 만들지는 말고 코드만 나눠라」. 사유 코드를 가르는 세 자리(진입 · 레그 · 물타기)의 원장 기대는
// TestV2EntryATRMissingNoOrder · TestV3EffATR · TestV3AveragingTrigger · TestV3AppendixC/C14 · TestV5ATRZeroSkipsAveraging 이 고정함.

// TestV5dReportCountsATRZeroWithMissing 는 atr_zero 가 atr_unavailable 이 세어지는 바로 그 줄 · 그 집계에 함께 세어짐을 고정함:
// 신규 진입 「ATR 결측 — 손절선 미정」 줄과 물타기 안 함의 「ATR 결측(atr_unavailable)」 줄. 같은 입력에서 Q · Z 의 코드만 바꾼 두 원장의
// 머리말이 바이트까지 같아야 함(문구 · 줄 수 · 줄 순서 불변 — 「그 밖 atr_zero」 같은 새 줄이 생기면 깨짐).
func TestV5dReportCountsATRZeroWithMissing(t *testing.T) {
	d := "2027-01-04"
	head := func(zero string) string {
		t.Helper()
		root := t.TempDir()
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{events: []Event{
			{Account: AccountA, Market: MarketKR, Symbol: "M", Kind: EventNotHeld, Reason: ReasonATRUnavailable},
			{Account: AccountB, Market: MarketKR, Symbol: "Q", Kind: EventNotHeld, Reason: zero},
			{Account: AccountB, Market: MarketKR, Symbol: "T", Kind: EventAveragingBlocked, Reason: ReasonATRUnavailable},
			{Account: AccountB, Market: MarketKR, Symbol: "Z", Kind: EventAveragingBlocked, Reason: zero},
			{Account: AccountB, Market: MarketKR, Symbol: "Z", Kind: EventLegBlocked, Reason: zero}, // 레그 건너뜀은 리포트가 안 셈(V5 보강과 같음)
		}})
		out, err := Report(root, d)
		if err != nil {
			t.Fatal(err)
		}
		return out[:strings.Index(out, reportBodyMarker)]
	}
	zero, missing := head(ReasonATRZero), head(ReasonATRUnavailable)
	if zero != missing {
		t.Errorf("head with atr_zero differs from head with atr_unavailable\n--- atr_zero\n%s\n--- atr_unavailable\n%s", zero, missing)
	}
	for _, w := range []string{
		reportATRMissing + "(신규 진입 주문 없음 — 계좌·종목·일 건수와 종목): KR 2(A M, B Q) · US " + reportNoRecord,
		"  - ATR 결측(atr_unavailable): KR 2(B T, B Z) · US — (레인 B 는 KR 전용)\n",
	} {
		if !strings.Contains(zero, w) {
			t.Errorf("head lacks %q\n%s", w, zero)
		}
	}
	if strings.Contains(zero, ReasonATRZero) {
		t.Errorf("head names %s — the code is counted under the missing line, no new phrase\n%s", ReasonATRZero, zero)
	}
}

// TestV5dVerifyRecomputeDiffersOnlyInRecord 는 숨기지 않고 적는 한 자리를 고정함(회신 2026-12-10 4절 ③): V5d 전에 ATR 0 인 날이 atr_unavailable 로
// 저장된 단계를 verify 가 다시 계산하면 새 코드는 atr_zero 를 내 accounts.json 바이트가 갈림 — 처음 갈린 곳은 「기록(events)」 이고 계좌 · 체결 · 진행은 같음
// (판정은 같고 기록 코드만 갈림). 저장된 단계가 있는 상태 폴더에서만 걸리는 일(이 로트는 상태 폴더를 열지 않음).
func TestV5dVerifyRecomputeDiffersOnlyInRecord(t *testing.T) {
	stage := func(why string) []byte {
		t.Helper()
		b, err := encodeJSON(StageAccounts{InputsSHA256: "x", Ledger: NewLedger(), Trades: map[string][]Trade{AccountA: {buyTrade(MarketKR, "H", "1", "1")}},
			Events: []Event{{Account: AccountB, Market: MarketKR, Symbol: "T", Kind: EventAveragingBlocked, Reason: why}}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if got := firstDiff(2, stage(ReasonATRZero), stage(ReasonATRUnavailable)); got != "기록(events)" {
		t.Errorf("first difference = %q, want 기록(events) (ledger · trades · progress equal)", got)
	}
}
