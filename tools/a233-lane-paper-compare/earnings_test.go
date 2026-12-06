package main

import (
	"testing"
	"time"
)

// earnDays 는 2026-10-01 ~ 2026-11-30 평일 거래일 목록임(2026-11-26 추수감사절 휴장).
func earnDays() []string {
	var out []string
	for d := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC); d.Month() <= 11; d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday || d.Format("2006-01-02") == "2026-11-26" {
			continue
		}
		out = append(out, d.Format("2006-01-02"))
	}
	return out
}

func earnIn(prior, actual string) EarnInput {
	return EarnInput{Symbol: "AAPL", Quarter: "FY2026Q4", PriorYearFilingDate: valS(prior), ActualFilingDate: valS(actual), TradingDays: earnDays()}
}

func TestEarnWindowEdges(t *testing.T) {
	cases := []struct {
		name, prior, est, start, end string
	}{
		{"trading-day estimate", "2025-10-30", "2026-10-30", "2026-10-27", "2026-11-04"},
		{"weekend estimate", "2025-10-31", "2026-10-31", "2026-10-28", "2026-11-04"},
		{"holiday inside window", "2025-11-24", "2026-11-24", "2026-11-19", "2026-11-30"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := EarnEstimate(earnIn(c.prior, ""))
			if err != nil {
				t.Fatal(err)
			}
			if r.Status != EarnStatusOK || r.EstimatedDate != c.est || r.WindowStart != c.start || r.WindowEnd != c.end || r.EstimateError != nil {
				t.Fatalf("record = %+v, want est %s window %s~%s", r, c.est, c.start, c.end)
			}
		})
	}
}

func TestEarnNotHeldReasonBoundaries(t *testing.T) {
	r, err := EarnEstimate(earnIn("2025-10-30", ""))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"2026-10-26": "", // 구간 하루 전
		"2026-10-27": EarnNotHeldWindow,
		"2026-10-30": EarnNotHeldWindow,
		"2026-11-04": EarnNotHeldWindow,
		"2026-11-05": "", // 구간 하루 뒤
	}
	for day, want := range cases {
		got, err := EarnNotHeldReason(r, day)
		if err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", day, got, err, want)
		}
	}
	if _, err := EarnNotHeldReason(r, "2026/10/27"); err == nil {
		t.Error("bad day accepted")
	}
}

func TestEarnActualAndEstimateError(t *testing.T) {
	cases := []struct {
		actual string
		want   bool
	}{
		{"2026-10-27", false}, {"2026-11-04", false}, {"2026-10-26", true}, {"2026-11-05", true},
	}
	for _, c := range cases {
		r, err := EarnEstimate(earnIn("2025-10-30", c.actual))
		if err != nil {
			t.Fatal(err)
		}
		if r.ActualDate != c.actual || r.EstimateError == nil || *r.EstimateError != c.want {
			t.Errorf("actual %s: %+v, want estimate_error %v", c.actual, r, c.want)
		}
	}
}

func TestEarnPriorYearMissingHolds(t *testing.T) {
	r, err := EarnEstimate(earnIn("", "2026-10-29"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != EarnStatusHold || r.Reason != EarnReasonPriorYearMissing || r.EstimatedDate != "" || r.EstimateError != nil || r.ActualDate != "2026-10-29" {
		t.Fatalf("record = %+v", r)
	}
	for _, day := range []string{"2026-10-01", "2026-11-30"} {
		got, err := EarnNotHeldReason(r, day)
		if err != nil || got != EarnReasonPriorYearMissing {
			t.Errorf("%s: %q %v, want %s", day, got, err, EarnReasonPriorYearMissing)
		}
	}
}

// TestEarnNotHeldReasonRejectsBrokenRecord 는 영값·깨진 레코드가 「매수 가능」으로 새지 않음을 고정함(fail-closed).
func TestEarnNotHeldReasonRejectsBrokenRecord(t *testing.T) {
	ok, err := EarnEstimate(earnIn("2025-10-30", ""))
	if err != nil {
		t.Fatal(err)
	}
	noStart, noEnd, badStatus, inverted := ok, ok, ok, ok
	noStart.WindowStart = ""
	noEnd.WindowEnd = ""
	badStatus.Status = "OK"
	inverted.WindowStart, inverted.WindowEnd = "2026-11-25", "2026-11-10"
	for name, r := range map[string]EarnRecord{"zero record": {}, "no window start": noStart, "no window end": noEnd, "unknown status": badStatus, "inverted window": inverted} {
		if got, err := EarnNotHeldReason(r, "2026-11-20"); err == nil {
			t.Errorf("%s: %q accepted", name, got)
		}
	}
}

func TestEarnRejectsBadInput(t *testing.T) {
	cases := map[string]func(in *EarnInput){
		"unsorted days":     func(in *EarnInput) { in.TradingDays[0], in.TradingDays[1] = in.TradingDays[1], in.TradingDays[0] },
		"duplicate day":     func(in *EarnInput) { in.TradingDays[1] = in.TradingDays[0] },
		"bad day":           func(in *EarnInput) { in.TradingDays[0] = "2026-10-1" },
		"bad prior":         func(in *EarnInput) { in.PriorYearFilingDate = valS("20251030") },
		"bad actual":        func(in *EarnInput) { in.ActualFilingDate = valS("x") },
		"window past end":   func(in *EarnInput) { in.PriorYearFilingDate = valS("2025-11-27") },
		"window past start": func(in *EarnInput) { in.PriorYearFilingDate = valS("2025-10-02") },
	}
	for name, edit := range cases {
		in := earnIn("2025-10-30", "")
		edit(&in)
		if _, err := EarnEstimate(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
