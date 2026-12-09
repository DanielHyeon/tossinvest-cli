package main

// w3ca_survivors_test.go 는 W3c-A 로트 끝(5822f53a4) Manager 독립 변이에서 살아남은 일곱(a7 · a8 · c3 · c5 · c6 · e7 · e19)을 잡는 시험임.
// 생산 코드는 그대로 두고 기존 시험이 재지 않던 자리만 더함(시험 전용). 입력은 코드로 만든 합성 본문 · 메모리 전송 · 고정 시계뿐(실호출 0).
// e8(「a.dbl < d」 → 「a.dbl < 0」)은 동등 변이로 판단함 — 근거는 openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/measurements/w3ca-survivors.txt.

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// ---- 1. 전환사채 목록 창 합치기 · 「총계 바뀜」 캐시 지우기(D10 84) ----

// TestW3casCBListSameSymbolTwoWindows 는 한 종목이 서로 다른 두 창에 발행결정을 하나씩 가지면 목록에 둘 다 남음을 고정함(변이 a7):
// 창을 합칠 때 뒤 창이 앞 창의 같은 종목 목록을 덮어쓰면 오래된 발행결정이 빠져 재무 필터의 12개월 전환사채 판정이 느슨해짐.
// 순서는 최근 창 것이 먼저(한 번 질의의 최신순과 같게 — dartCBCollectWindows).
func TestW3casCBListSameSymbolTwoWindows(t *testing.T) {
	ctx := context.Background()
	newer, older := "20261020000001", "20260301000001" // 첫 창(20260816~20261116) · 셋째 창(20260214~20260514)
	rows := [][4]string{{"00000108", "000108", laneBCBName, newer}, {"00000108", "000108", laneBCBName, older}}
	mem := &discMem{resp: laneBResp(w3caCBWorld(t, rows...))}
	got, err := testDiscSession(t, MarketKR, t.TempDir(), 100, mem, discTestAt).dartCBList(ctx, krDay)
	if err != nil {
		t.Fatal(err)
	}
	want := []FinFiling{{FilingID: newer, Date: "2026-10-20"}, {FilingID: older, Date: "2026-03-01"}}
	if jsonOf(t, got.Filings["000108"]) != jsonOf(t, want) || len(got.Filings) != 1 {
		t.Errorf("filings %s, want both windows' decisions for 000108 newest first %s", jsonOf(t, got.Filings), jsonOf(t, want))
	}
}

// TestW3casCBListOtherSchemaKeepsCache 는 「총계 바뀜」 이 아닌 schema 실패(쪽 번호가 어긋난 2쪽)로 끝난 실행이 그 창의 이미 받은 쪽 캐시를 지우지 않음을 고정함(변이 a8):
// 지우기는 「쪽 사이 총계 바뀜」 고착 풀기만을 위한 것 — 다른 실패에 지우면 다음 실행이 멀쩡한 쪽을 다시 받아 공시 상한을 쓸데없이 씀.
// 해석 못 하는 2쪽은 원래 캐시하지 않으므로(dartCBList 의 fetch 콜백) 다음 실행은 2쪽만 다시 받음.
func TestW3casCBListOtherSchemaKeepsCache(t *testing.T) {
	ctx := context.Background()
	ws, err := dartCBListWindows(dartCBWindowOf(t, krDay))
	if err != nil {
		t.Fatal(err)
	}
	p1, p2Bad, p2 := w3caListPage(t, 1, 2, 1, laneBCBUnrelated), w3caListPage(t, 3, 2, 1), w3caListPage(t, 2, 2, 1)
	empty := w3caListPage(t, 1, 1, 0)
	bad := true
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		switch {
		case !strings.HasSuffix(hp, "/api/list.json"):
			return http.StatusNotFound, nil
		case q.Get("end_de") != ws[0][1]:
			return http.StatusOK, empty
		case q.Get("page_no") == "1":
			return http.StatusOK, p1
		case bad:
			return http.StatusOK, p2Bad // page_no 3 을 2쪽 자리에 — 쪽 필드 schema 실패(「총계 바뀜」 아님)
		}
		return http.StatusOK, p2
	}}
	dir := t.TempDir()
	_, err = testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if discReason(t, err) != discReasonSchema || dartCBListTotalsMoved(err) {
		t.Fatalf("bad page 2: %v, want a schema failure that is not totals moved", err)
	}
	bad = false
	q := "end_de=" + ws[0][1] + "&page_count=100&page_no="
	p1Before, p2Before := mem.calls(q+"1&"), mem.calls(q+"2&")
	if _, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay); err != nil {
		t.Fatalf("rerun with page 2 fixed: %v", err)
	}
	if n := mem.calls(q+"1&") - p1Before; n != 0 {
		t.Errorf("rerun fetched the cached page 1 %d times, want 0 (cache kept after a non-totals schema failure)", n)
	}
	if n := mem.calls(q+"2&") - p2Before; n != 1 {
		t.Errorf("rerun fetched page 2 %d times, want 1 (the unparsable page was never cached)", n)
	}
}

// TestW3casCBListTotalsMovedLaterWindow 는 처음 읽는 창이 아닌 창(둘째 창)에서 「총계 바뀜」 이 나도 같은 단계 날짜의 다음 실행이 풀림을 고정함:
//   - 실패한 둘째 창의 두 쪽만 다시 받음(변이 c5 — 처음 읽은 창을 지우면 실패한 창이 캐시에 굳어 같은 실패가 되풀이됨)
//   - 그 전에 성공한 첫 창의 쪽은 캐시에서 읽어 호출 0(변이 c3 — 창 구분 없이 그날 목록 쪽을 전부 지우면 다시 받음)
//
// TestW3caCBListTotalsMovedNotStuck 은 처음 읽는 창(가장 최근 창)에서만 실패시켜 두 변이 모두 못 잼.
func TestW3casCBListTotalsMovedLaterWindow(t *testing.T) {
	ctx := context.Background()
	ws, err := dartCBListWindows(dartCBWindowOf(t, krDay))
	if err != nil {
		t.Fatal(err)
	}
	first, failed := ws[0][1], ws[1][1]
	row := [4]string{"00000108", "000108", laneBCBName, ws[1][1] + "000001"}
	p1Moved, p1, p2 := w3caListPage(t, 1, 2, 101, laneBCBUnrelated), w3caListPage(t, 1, 2, 102, laneBCBUnrelated), w3caListPage(t, 2, 2, 102, row)
	empty := w3caListPage(t, 1, 1, 0)
	moved := true
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		switch {
		case !strings.HasSuffix(hp, "/api/list.json"):
			return http.StatusNotFound, nil
		case q.Get("end_de") != failed:
			return http.StatusOK, empty
		case q.Get("page_no") == "2":
			return http.StatusOK, p2
		case moved:
			return http.StatusOK, p1Moved
		}
		return http.StatusOK, p1
	}}
	dir := t.TempDir()
	_, err = testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if !dartCBListTotalsMoved(err) {
		t.Fatalf("totals moved in the second window: %v, want the totals-moved failure (this run still fails)", err)
	}
	if n := mem.calls("end_de=" + first); n != 1 {
		t.Fatalf("first window fetched %d times on the failing run, want 1 (read and cached before the failure)", n)
	}
	moved = false
	firstBefore, failedBefore := mem.calls("end_de="+first), mem.calls("end_de="+failed)
	got, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if err != nil {
		t.Fatalf("same-day rerun after totals moved in the second window: %v — the failed window's cached pages are stuck", err)
	}
	if n := mem.calls("end_de="+failed) - failedBefore; n != 2 {
		t.Errorf("rerun fetched the failed window's pages %d times, want 2 (both pages again)", n)
	}
	if n := mem.calls("end_de="+first) - firstBefore; n != 0 {
		t.Errorf("rerun fetched the earlier successful window %d times, want 0 (its cache is not the failed window's)", n)
	}
	if len(got.Filings["000108"]) != 1 {
		t.Errorf("filings %+v, want 000108 from the second window's page 2", got.Filings)
	}
}

// ---- 2. 감사의견 문서 이름(D10 72 · D10 83 의 1) ----

// TestW3casAuditStageDayNamed 는 감사의견이 단계 날짜 이름 문서임을 고정함(변이 c6): 같은 단계 날짜의 재개는 호출 0, 다른 단계 날짜에는 다시 받음(호출 +1).
// 날짜 없는 고정 이름으로 캐시하면 다음 날 단계가 전날 받은 의견을 그대로 써서 그 사이 정정 · 새 사업보고서를 놓침(사업보고서 문서는 배당 · 주식 총수와 같은 단계 날짜 이름 — D10 72).
func TestW3casAuditStageDayNamed(t *testing.T) {
	ctx := context.Background()
	mem := &discMem{resp: laneBResp(laneBDocs(t))}
	dir := t.TempDir()
	const corp, year = "00126380", 2025
	audit := func(day string) {
		t.Helper()
		if _, noData, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartAudit(ctx, corp, year, day); err != nil || noData {
			t.Fatalf("audit %s: noData %v err %v", day, noData, err)
		}
	}
	calls := func() int { return mem.calls("accnutAdtorNmNdAdtOpinion.json") }
	audit(krDay)
	if n := calls(); n != 1 {
		t.Fatalf("first audit fetch made %d calls, want 1", n)
	}
	audit(krDay)
	if n := calls(); n != 1 {
		t.Errorf("same stage day rerun: %d calls, want still 1 (cache hit)", n)
	}
	audit("2026-11-13")
	if n := calls(); n != 2 {
		t.Errorf("another stage day: %d calls, want 2 (stage-day named document is fetched again)", n)
	}
}

// ---- 3. 「한정」 부정 판정(D10 88 규칙 4 · D10 89) ----

// TestW3casQualifiedNegationOwnWindow 는 한 절에 「한정」 이 둘이고 부정어가 그 사이에만 있으면 뒤 「한정」 이 발동함을 고정함(변이 e7):
// 뒤 창은 「한」 부터 절 끝까지(D10 88 규칙 4)라 앞 「한정」 몫의 부정어(둘 사이)는 뒤 「한정」 의 창 밖임 — 절 캐시가 기준 「한정」 부터의 부정어를 다 세면 뒤 「한정」 까지 지워 비적정이 새어 나감.
// 대조: 부정어가 둘째 뒤에도 있으면 둘 다 지워져 미발동.
func TestW3casQualifiedNegationOwnWindow(t *testing.T) {
	w3ca4Fire(t, "감사범위는 한정되지 않으나 의견은 한정임", true)
	w3ca4Fire(t, "감사범위는 한정되지 않으나 의견은 한정되지 않음", false)
	w3ca4Fire(t, "감사범위는 한정이 아니고 의견도 한정", true) // 부정어 「아니」 · 둘째 「한정」 이 절 끝
}

// TestW3casQualifiedTermDenialWindow 는 용어 꼴 예외(D10 89 · 90)를 찾는 용어 바로 뒤 창의 경계를 고정함(변이 e19):
// 건너뛸 꼴을 다 더한 가장 긴 꼴 「감사의견(연결)(별도)」 12자 + 조사 1 + 가장 긴 예외 「해당사항없음」 6 = 19자(dartAuditTermWindow — W3c-A5 가 목록에서 유도, A4 는 손으로 센 17)가
// 창 안이어야 예외가 걸려 미발동(「적정」 없음 → 확인 불가). 창이 한 글자 짧으면 「해당사항없」 까지만 보여 발동으로 바뀜.
// 대조: 한 글자 더 긴 꼴(20자 — 꼴 16자 + 「해당없음」)은 창 밖이라 예외가 안 걸려 발동(지금 창 길이의 끝 — 창 길이는 사람 결정이 아님).
func TestW3casQualifiedTermDenialWindow(t *testing.T) {
	for _, op := range []string{"한정감사의견(연결)(별도)이 해당사항없음", "한정감사의견(연결)(별도)이 해당사항없음. 기타"} {
		o, _, r := dartAuditClassify(&op)
		if o != DartAuditUnconfirmed || r != dartAuditOpinionUnknown {
			t.Errorf("%q → %s %s, want unconfirmed (term denial inside the window)", op, o, r)
		}
	}
	w3ca4Fire(t, "한정감사의견(연결)(별도)(연결)해당없음", true)
}
