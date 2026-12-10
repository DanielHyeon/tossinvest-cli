package main

import (
	"os"
	"strings"
	"testing"
)

// v5d_oldledger_test.go 는 사람 회신 2026-12-10 4절 ③ 「기존 원장을 다시 읽을 때 사유 코드가 바뀌어 판정이 달라지는 곳 0」 의 리포트 쪽 시험임.
// 이 파일은 V5d 전 코드(5f6a0b073)에도 그대로 붙어 컴파일되게 V5d 전부터 있던 이름만 씀 — 골든은 그 옛 코드로 만든 출력이고
// (A233_WRITE_V5D_OLD_GOLDEN=1, 만든 법은 analysis/measurements/v5d-expectation-changes.txt), 새 코드가 같은 옛 원장을 다시 읽어 바이트까지 같아야 함.

const v5dOldGoldenPath = "testdata/a233-v5d-old-ledger-report-golden.txt"

// v5dOldLedgerRoot 는 옛 코드가 쓴 모양의 원장임: ATR 사유는 전부 atr_unavailable(진입 not_held · 물타기 averaging_blocked · 레그 leg_blocked) +
// 다른 사유 · 체결 몇 개. 종목 · 값은 지어낸 것.
func v5dOldLedgerRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	ev := func(acct, sym, kind, why string) Event {
		return Event{Account: acct, Market: MarketKR, Symbol: sym, Kind: kind, Reason: why}
	}
	for i, d := range []string{"2027-01-04", "2027-01-05"} {
		entry := buyTrade(MarketKR, "H", "1", "1")
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{AccountA: {entry}}})
		sig := []Event{
			ev(AccountA, "M", EventNotHeld, ReasonATRUnavailable),
			ev(AccountB, "Q", EventNotHeld, ReasonATRUnavailable),
			ev(AccountB, "T", EventAveragingBlocked, ReasonATRUnavailable),
			ev(AccountB, "T", EventLegBlocked, ReasonATRUnavailable),
			ev(AccountBNoAvg, "T", EventLegBlocked, ReasonATRUnavailable),
			ev(AccountB, "S", EventAveragingBlocked, ReasonAvgTriggerNotBelow),
		}
		if i == 1 {
			sig = append(sig, ev(AccountA, "X", EventNotHeld, ReasonStopTooWide))
		}
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{events: sig})
	}
	return root
}

// TestV5dOldLedgerReportUnchanged 는 옛 원장(ATR 사유가 전부 atr_unavailable)을 V5d 코드로 다시 읽은 리포트 전체가 옛 코드의 출력과 바이트 같음을 고정함.
func TestV5dOldLedgerReportUnchanged(t *testing.T) {
	root := v5dOldLedgerRoot(t)
	out, err := Report(root, "2027-01-05")
	if err != nil {
		t.Fatal(err)
	}
	out = strings.ReplaceAll(out, root, "<root>")
	if os.Getenv("A233_WRITE_V5D_OLD_GOLDEN") == "1" {
		if err := os.WriteFile(v5dOldGoldenPath, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(v5dOldGoldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Errorf("report of the old ledger differs from the pre-V5d golden\n--- got\n%s\n--- want\n%s", out, want)
	}
}
