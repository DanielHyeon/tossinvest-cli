package main

// run_kr_on_test.go 는 KR 켜기(design D10 169 — 사람 승인 2026-12-24)를 고정함: 생산 조립기 그대로 KR run 이 공시 조립 문을 지나
// 두 회차를 끝까지 씀. 실호출 0 — 공식 API 는 로컬 fixture, 공시는 discMem.

import (
	"strings"
	"testing"
)

// TestRunKRProductionAssemblerPassesGate 는 가짜로 바꾸지 않은 생산 조립기로 KR 체결 · 신호 회차를 돌림(변이 K1 — Lanes 를 (true, false) 로 되돌리면
// 체결 회차부터 「공시 조립 미배선」 으로 거부됨). Lanes 값만 읽지 않고 신호 단계 입력에 레인 A · B 조립 기록이 둘 다 실린 것까지 봄 —
// 문만 열리고 레인 B 가 안 채워지면 KR 비교가 규칙이 아니라 「배선 안 됨」 을 재게 됨.
func TestRunKRProductionAssemblerPassesGate(t *testing.T) {
	prod := runDeps.disc // laneARunWorld 가 시험 조립기로 바꾸기 전의 생산 기본값
	w, day, docs := laneARunWorld(t)
	runDeps.disc = prod
	// 레인마다 가격 선판정을 통과하는 후보를 하나씩 둠(레인 B 000010 · 레인 A 000030) — 통과 후보가 없으면 그 레인은 후보 문서를 받지 않아 조립을 못 잼.
	all := daysEnding(t, day, 300)
	w.calendarsFrom(MarketKR, all)
	w.f.series[officialIndexKey("KOSPI", "1d")] = runSeries(t, "", dailyAsBars(dailyFor(t, MarketKR, all, risingIndex(300))))
	w.f.series[officialStockKey("000010", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, laneBBase(300))))
	w.f.series[officialStockKey("000030", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, laneAPullback(300))))
	docs.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated)
	docs.docs["shares 00126380 2025"] = discFixture(t, "dart-07-stocktotqy-samsung-2025.json")
	docs.docs["audit 00126380 2025"] = discFixture(t, "dart-13-audit-samsung-2025-11011.json")
	w.disc.resp = laneBResp(docs)
	for _, c := range []struct {
		stage  string
		hh, mm int
	}{{StageFills, 15, 45}, {stageSignals, 20, 30}} {
		rc, out, errOut := w.run(t, atKST(day, c.hh, c.mm), "--market", "KR", "--date", day, "--stage", c.stage)
		if strings.Contains(errOut, "공시 조립 미배선") {
			t.Fatalf("%s: production KR run refused at the lane gate: %s", c.stage, errOut)
		}
		if want := "run: KR " + day + " " + c.stage + " 씀\n"; rc != 0 || !strings.Contains(out, want) {
			t.Fatalf("%s: rc %d err %q stdout %q, want %q", c.stage, rc, errOut, out, want)
		}
	}
	in := w.stageInput(t, MarketKR, day, stageSignals)
	if len(in.LaneAScores) != 1 || len(in.LaneBRecords) != 1 || in.LaneBCalls == nil || in.LaneBCalls.Candidates == 0 {
		t.Errorf("lane A scores %d lane B records %d calls %+v, want both lanes assembled by the production assembler", len(in.LaneAScores), len(in.LaneBRecords), in.LaneBCalls)
	}
	verifyOK(t, w)
}
