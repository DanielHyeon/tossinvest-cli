package main

// r1e2_cb_test.go 는 외부 리뷰 둘째 라운드 8번(사람 회신 2026-12-15 「가」 — Manager 해석: 선택지 가)을 고정함:
// 목록의 그 종목 발행결정 행 중 대괄호 머리가 없는 원 공시 행 수 N(단계 날짜 이하 접수 — 접수번호 앞 8자리, 상세 쪽과 같은 기준)보다
// 단계 날짜 이하 접수 상세 행 수가 적으면 판정 불가(cvbd_detail_incomplete — 새 글자). 상세 0건은 지금 그대로 cvbd_unmatched(글자 불변 · 먼저).
// 정정 공시 정상 꼴(목록 원 공시 + [기재정정] · 상세는 정정본 하나)은 확인 완료 — 거부하면 안 됨.
// 입력은 전부 지어낸 값(합성 복제 000100 · 레인 A 합성 종목) · 메모리 전송뿐(실호출 0).

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// r1e2Incomplete 는 새 사유 글자임 — 상수가 아니라 글자로 적어 값 바꿈 변이를 잡음.
const r1e2Incomplete = "cvbd_detail_incomplete"

// r1e2Day 는 krDay 를 YYYYMMDD 로 쓴 값, r1e2After 는 그다음 날 접수번호 앞 8자리임(단계 날짜 뒤 접수).
const r1e2After = "20261117"

// r1e2Page 는 laneBCBPage 와 같은 합성 목록 한 쪽인데, 행마다 접수일 rcept_dt 를 따로 줄 수 있음(빈 글자면 접수번호 앞 8자리).
// 행 = {법인, 종목, 공시 이름, 접수번호, 접수일}.
func r1e2Page(t *testing.T, rows ...[5]string) []byte {
	t.Helper()
	list := []map[string]string{}
	for _, r := range rows {
		dt := r[4]
		if dt == "" {
			dt = r[3][:8]
		}
		list = append(list, map[string]string{"corp_code": r[0], "corp_name": "n", "stock_code": r[1], "corp_cls": "Y", "report_nm": r[2], "rcept_no": r[3], "flr_nm": "n", "rcept_dt": dt, "rm": ""})
	}
	b, err := json.Marshal(map[string]any{"status": "000", "message": "정상", "page_no": 1, "page_count": 100, "total_count": len(list), "total_page": 1, "list": list})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// r1e2Row 는 합성 복제 000100 의 목록 행임.
func r1e2Row(name, rcept, dt string) [5]string {
	return [5]string{"00000100", "000100", name, rcept, dt}
}

// r1e2LaneB 는 000100(가격 통과 신규 후보) 하나의 레인 B 조립 기록임 — 목록 행 rows · 상세 행 dets(접수번호, 권면총액).
func r1e2LaneB(t *testing.T, rows [][5]string, dets ...[2]string) LaneBRecord {
	t.Helper()
	d := laneBDocs(t)
	u := laneBCBUnrelated
	d.docs["list 1"] = r1e2Page(t, append([][5]string{{u[0], u[1], u[2], u[3], ""}}, rows...)...)
	if len(dets) > 0 {
		d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", dets...)
	}
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(d)}, 1000); err != nil {
		t.Fatal(err)
	}
	return laneBRec(t, in, "000100")
}

// r1e2Undecided 는 기록이 판정 불가(nil)이고 결측에 want 가 있으며 다른 cvbd 사유가 없음을 봄.
func r1e2Undecided(t *testing.T, name string, r LaneBRecord, want string) {
	t.Helper()
	other := map[string]string{r1e2Incomplete: "cvbd_unmatched", "cvbd_unmatched": r1e2Incomplete}[want]
	if r.LogicStop != nil || !slices.Contains(r.Missing, want) || slices.Contains(r.Missing, other) {
		t.Errorf("%s: logic stop %v missing %v, want undecided with %s only", name, r.LogicStop, r.Missing, want)
	}
}

// r1e2Confirmed 는 기록이 확인 완료(사유 없음 "")이고 cvbd 결측이 없음을 봄 — 정상 입력을 거부하지 않음.
func r1e2Confirmed(t *testing.T, name string, r LaneBRecord) {
	t.Helper()
	if r.LogicStop == nil || *r.LogicStop != "" || slices.Contains(r.Missing, r1e2Incomplete) || slices.Contains(r.Missing, "cvbd_unmatched") {
		t.Errorf("%s: logic stop %v missing %v, want confirmed with no reason and no cvbd missing", name, r.LogicStop, r.Missing)
	}
}

// TestR1e2CBDetailIncompleteLaneB 는 레인 B 조립에서 ⓐ~ⓖ 를 고정함.
func TestR1e2CBDetailIncompleteLaneB(t *testing.T) {
	orig1, orig2 := r1e2Row(laneBCBName, "20260520000001", ""), r1e2Row(laneBCBName, "20260610000001", "")
	fix := r1e2Row("[기재정정]"+laneBCBName, "20260521000001", "")
	small := "1,000" // 비율이 문턱 한참 아래 — 판정이 서면 사유 없음 ""
	// ⓐ 원 공시 2 · 상세 1 → 판정 불가 · 새 사유.
	r1e2Undecided(t, "a: originals 2, detail 1", r1e2LaneB(t, [][5]string{orig1, orig2}, [2]string{"20260520000001", small}), r1e2Incomplete)
	// ⓑ 원 공시 1 + [기재정정] 1 · 상세 1(정정본 접수번호) → 확인 완료(정상 정정 꼴 — 2026-12-07 표본과 같은 모양).
	r1e2Confirmed(t, "b: original + correction, detail = correction only", r1e2LaneB(t, [][5]string{orig1, fix}, [2]string{"20260521000001", small}))
	// ⓒ 원 공시 0(창 밖) + 정정본만 · 상세 1 → 확인 완료.
	r1e2Confirmed(t, "c: correction only, detail 1", r1e2LaneB(t, [][5]string{fix}, [2]string{"20260521000001", small}))
	// ⓓ 원 공시 2 · 상세 2 → 확인 완료.
	r1e2Confirmed(t, "d: originals 2, detail 2", r1e2LaneB(t, [][5]string{orig1, orig2}, [2]string{"20260520000001", small}, [2]string{"20260610000001", small}))
	// ⓔ 원 공시 2 · 상세 2 인데 하나가 단계 날짜 뒤 접수 → 단계 날짜 이하 상세 1 < 2 → 판정 불가.
	r1e2Undecided(t, "e: originals 2, detail 2 but one filed after the stage", r1e2LaneB(t, [][5]string{orig1, orig2},
		[2]string{"20260520000001", small}, [2]string{r1e2After + "000001", small}), r1e2Incomplete)
	// ⓕ 원 공시 하나가 접수번호로는 단계 날짜 뒤(접수일 rcept_dt 는 단계 날짜 — 표본에 둘이 다른 건이 있음) → N 에 안 셈 → 상세 1 로 확인 완료.
	late := r1e2Row(laneBCBName, r1e2After+"000002", strings.ReplaceAll(krDay, "-", ""))
	r1e2Confirmed(t, "f: an original filed after the stage is not counted", r1e2LaneB(t, [][5]string{orig1, late}, [2]string{"20260520000001", small}))
	// ⓖ 상세 0건(013)은 지금 그대로 cvbd_unmatched — 원 공시 2 라 새 규칙에도 걸리지만 기존 글자가 먼저.
	r1e2Undecided(t, "g: no detail at all", r1e2LaneB(t, [][5]string{orig1, orig2}), "cvbd_unmatched")
}

// TestR1e2CBDetailIncompleteLaneA 는 같은 자료(laneBLoad 의 cbOK)를 쓰는 레인 A 논리 손절에서 ⓐ 가 판정 불가 · ⓑ 가 사유 없음임을 고정함.
func TestR1e2CBDetailIncompleteLaneA(t *testing.T) {
	docs := func(rows [][4]string, dets ...[2]string) dartDocs {
		d := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
		d.docs["list 1"] = laneBCBPage(t, append([][4]string{laneBCBUnrelated}, rows...)...)
		d.docs["cvbd "+l1tCorpS] = laneBCvbd(t, l1tCorpS, dets...)
		return d
	}
	a := docs([][4]string{{l1tCorpS, l1tSymS, laneBCBName, "20260520000007"}, {l1tCorpS, l1tSymS, laneBCBName, "20260610000007"}}, [2]string{"20260520000007", "1,000"})
	l1tUndecided(t, "a: originals 2, detail 1", l1tLogicKR(t, a), r1e2Incomplete)
	b := docs([][4]string{{l1tCorpS, l1tSymS, laneBCBName, "20260520000007"}, {l1tCorpS, l1tSymS, "[기재정정]" + laneBCBName, "20260521000007"}}, [2]string{"20260521000007", "1,000"})
	l1tNoReason(t, "b: original + correction, detail = correction only", l1tLogicKR(t, b))
}

// TestR1e2CBDetailIncompleteCached 는 ⓗ 를 고정함: 원 공시 수는 캐시된 목록 원문(쪽 본문)에서 매번 다시 셈 — 같은 단계 날짜의 둘째 실행이
// 호출 0 으로 캐시만 읽어도 판정 불가가 그대로 남음(새 칸이 디스크에 따로 저장되지 않으므로 「옛 캐시라 칸이 비어 가드가 꺼짐」 길이 없음).
func TestR1e2CBDetailIncompleteCached(t *testing.T) {
	d := laneBDocs(t)
	u := laneBCBUnrelated
	d.docs["list 1"] = r1e2Page(t, [5]string{u[0], u[1], u[2], u[3], ""}, r1e2Row(laneBCBName, "20260520000001", ""), r1e2Row(laneBCBName, "20260610000001", ""))
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", [2]string{"20260520000001", "1,000"})
	dir := t.TempDir()
	run := func(mem *discMem) LaneBRecord {
		in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
		ds := testDiscSession(t, MarketKR, dir, 1000, mem, discTestAt)
		if err := assembleLaneB(t.Context(), ds, &in); err != nil {
			t.Fatal(err)
		}
		return laneBRec(t, in, "000100")
	}
	r1e2Undecided(t, "first run (fetched)", run(&discMem{resp: laneBResp(d)}), r1e2Incomplete)
	offline := &discMem{resp: func(string, url.Values) (int, []byte) { return http.StatusInternalServerError, nil }}
	r1e2Undecided(t, "second run (cache only)", run(offline), r1e2Incomplete)
	if n := offline.calls("list.json") + offline.calls("cvbdIsDecsn.json"); n != 0 {
		t.Fatalf("second run made %d list/detail calls, want 0 — the cache path was not exercised", n)
	}
}
