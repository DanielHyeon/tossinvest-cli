package main

// c7_filed_before_test.go 는 KR 접수일 보수 규칙(리뷰 C7 — 사람 결정 2026-12-21 「접수번호 날짜 < 판정일」, design D10 151)을 고정함.
// 배경: 접수번호 앞 8자리는 접수일(rcept_dt)보다 하루 이를 수 있음(공시 목록 표본 100행 중 4행). 정기보고서 응답에는 rcept_dt 가 없음.
//   - 값을 주는 문서(재무 · 배당 · 주식 총수): 접수번호 날짜 < 단계 날짜 — 당일 접수분은 다음 단계부터 씀(일찍 보지 않음).
//   - 제동을 거는 문서(감사의견 · 전환사채 상세 · 보류 행 · 단위 세기): 접수번호 날짜 ≤ 단계 날짜 그대로 — 좁히면 제동이 하루 늦어짐
//     (사람 결정의 범위 밖이라 바꾸지 않음 — D10 151 「열림」).
// 재무 · 배당 자리의 조립 시험은 기존 시험 둘이 가짐(TestAssembleLaneAKRAsOfBoundary · TestAssembleLaneAKRCarryOverSurvivors a4).

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// c7Day 는 krDay(2026-11-16)의 접수번호 앞 8자리, c7Prev 는 그 전날임.
const (
	c7Day  = "20261116"
	c7Prev = "20261115"
)

// TestC7FiledBeforeBoundary 는 두 판정의 하루 경계를 고정함: 엄격(값 문서)은 당일 거짓 · 다음 날 참, 느슨(제동 문서)은 당일 참.
// 짧은 접수번호 · 빈 글자는 둘 다 거짓(접수된 것으로 치지 않음).
func TestC7FiledBeforeBoundary(t *testing.T) {
	for _, tc := range []struct {
		id, day       string
		strict, loose bool
	}{
		{"20261116001482", "2026-11-15", false, false},
		{"20261116001482", "2026-11-16", false, true},
		{"20261116001482", "2026-11-17", true, true},
		{"20261231000001", "2026-12-31", false, true},
		{"20261231000001", "2027-01-01", true, true}, // 해 넘김
		{"2026111", "2026-11-17", false, false},      // 짧은 접수번호
		{"", "2026-11-17", false, false},
	} {
		if got := krFiledBefore(tc.id, tc.day); got != tc.strict {
			t.Errorf("krFiledBefore(%q, %s) = %v, want %v", tc.id, tc.day, got, tc.strict)
		}
		if got := krFiledOnOrBefore(tc.id, tc.day); got != tc.loose {
			t.Errorf("krFiledOnOrBefore(%q, %s) = %v, want %v", tc.id, tc.day, got, tc.loose)
		}
	}
}

// TestC7SharesWaitOneDay 는 주식 총수(적정가의 분모 — 값 문서)가 엄격 판정을 씀을 고정함: 전날 접수는 쓰고(상승여력 있음),
// 당일 · 다음 날 접수는 shares_filed_after_stage(상승여력 없음).
func TestC7SharesWaitOneDay(t *testing.T) {
	for rcept, after := range map[string]bool{c7Prev + "002820": false, c7Day + "002820": true, r1e2After + "002820": true} {
		docs := laneBDocs(t)
		docs.docs["shares 00126380 2025"] = []byte(strings.ReplaceAll(string(docs.docs["shares 00126380 2025"]), "20260310002820", rcept))
		in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300)}, "005930")
		if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000); err != nil {
			t.Fatal(err)
		}
		r, c := laneBRec(t, in, "005930"), laneBCand(t, in, "005930")
		if got := slices.Contains(r.Missing, "shares_filed_after_stage"); got != after || (c.Upside == nil) != after {
			t.Errorf("shares filed %s: after-stage %v upside nil %v, want %v", rcept[:8], got, c.Upside == nil, after)
		}
	}
}

// TestC7BrakeDocsSameDay 는 제동 문서 넷이 당일 접수분을 그날 단계에서 봄을 고정함(느슨 판정 그대로 — 엄격으로 바꾸면 제동이 하루 늦어짐).
func TestC7BrakeDocsSameDay(t *testing.T) {
	// 감사의견: 당일 접수 「의견거절」 은 그날 비적정으로 판정됨(audit_filed_after_stage 아님).
	const corp, rcept = "00000100", c7Day + "000100" // 합성 법인코드 · 접수번호
	docs := laneBDocs(t)
	docs.docs["audit "+corp+" 2025"] = w3caAuditBody(t, corp, rcept, "제10기(당기)", "의견거절")
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(docs)}, discTestAt)
	ds.heldB = []string{"000100"}
	high := laneBBase(300)
	high[299] = dspec{"99000000", "99000000", "99000000", "99000000", "1000"}
	in := laneBDay(t, krDay, map[string][]dspec{"000100": high}, "000100")
	in.Universe = nil
	if err := assembleLaneB(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	if r := laneBRec(t, in, "000100"); r.Audit == nil || r.Audit.Outcome != reportAuditNonClean || r.Audit.FilingID != rcept || slices.Contains(r.Missing, "audit_filed_after_stage") {
		t.Errorf("same-day audit: %+v missing %v, want nonclean judged with filing %s", r.Audit, r.Missing, rcept)
	}

	det := func(id string) [2]string { return [2]string{id, r1e5Small} }
	// 전환사채 상세: 당일 접수 발행결정과 그 상세 → 상세를 씀(확인 완료). 엄격이면 상세가 빠져 cvbd_unmatched.
	r1e5Want(t, "same-day decision with its detail", r1e2LaneB(t, [][5]string{r1e2Row(laneBCBName, c7Day+"000002", c7Day)}, det(c7Day+"000002")), 0)
	// 보류 행: 당일 접수 보류 행에 상세가 없으면 cvbd_held_unconfirmed. 엄격이면 검사 밖이 되어 확인 완료로 통과.
	r1e5Want(t, "same-day held row without detail", r1e2LaneB(t, [][5]string{r1e2Row(r1e5Held, c7Day+"000003", c7Day)}), 0, r1e5HeldU)
	// 단위 세기: 당일 접수 정정본(상세 없음)이 머리 행 → cvbd_detail_incomplete. 엄격이면 정정본이 행에서 빠져 옛 원 공시 상세로 통과.
	o0520 := r1e2Row(laneBCBName, "20260520000001", "")
	r1e5Want(t, "same-day correction without detail is the head row",
		r1e2LaneB(t, [][5]string{o0520, r1e2Row("[기재정정]"+laneBCBName, c7Day+"000001", c7Day)}, det("20260520000001")), 0, r1e5Inc)
}
