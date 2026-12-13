package main

import (
	"encoding/json"
	"os"
	"testing"
)

// r1_pin_us_test.go 는 Manager 변이 p8(「US 체결 단계만 판 모양 검사를 건너뜀」 — 시험 697개 전부 통과)을 닫는 시험임
// (사람 답 2026-12-14 D10 114 ③ 「p8은 한 줄로 닫읍시다」). TestR1PinStampShapeFillsStage 는 KR 로만 단계를 계산하고,
// TestR1PinReportRefusesBadStampEitherMarket 은 리포트 쪽이라 US 단계 계산의 판 모양 거절이 비어 있었음. 기대 문구는 손으로 적음.

// TestR1PinStampShapeUSStages 는 US 체결 · 신호 단계 입력의 판 모양이 틀리면 단계 계산(computeStage — Run · Verify 가 같이 씀)이
// 가드마다 KR 과 같은 모양의 문구로 거절함을 고정함(p8). 맞는 판은 두 단계 다 통과(양성 대조 — r1USStages 가 실패하면 Fatal).
func TestR1PinStampShapeUSStages(t *testing.T) {
	root := t.TempDir()
	d := tradingDays(t, "2025-01-01", 210)[200]
	r1USStages(t, root, []string{d}, fakeStamp("2027-01-01", "0"))
	// 도우미가 쓴 맞는 입력을 읽어 판만 바꿔 다시 계산함 — US 입력을 새로 짓지 않음.
	raw := func(stage string, s *RulesStamp) []byte {
		b, err := os.ReadFile(stagePath(root, MarketUS, d, stage, "inputs.json"))
		if err != nil {
			t.Fatal(err)
		}
		var in StageInput
		if err := json.Unmarshal(b, &in); err != nil {
			t.Fatal(err)
		}
		in.Rules = s
		nb, err := encodeJSON(in)
		if err != nil {
			t.Fatal(err)
		}
		return nb
	}
	_, next, err := computeStage(NewLedger(), MarketUS, d, StageFills, raw(StageFills, fakeStamp("2027-01-01", "0")))
	if err != nil {
		t.Fatalf("맞는 판 US 체결 단계: %v", err)
	}
	for _, tc := range r1BadStamps {
		for _, st := range []struct {
			stage string
			prev  Ledger
		}{{StageFills, NewLedger()}, {stageSignals, next}} {
			s := tc.s
			_, _, err := computeStage(st.prev, MarketUS, d, st.stage, raw(st.stage, &s))
			if want := "a233: US " + d + " " + st.stage + " " + tc.want; err == nil || err.Error() != want {
				t.Errorf("%s %s: err %v, want %q", tc.name, st.stage, err, want)
			}
		}
	}
}
