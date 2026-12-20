package main

// w3ca_test.go 는 W3c-A 의 시험임(design D10 83 의 1 · D10 84, review §36 · §37):
//   - 전환사채 목록(list.json, corp_code 없음)을 3개월 이하 창으로 나눠 묻기 · 한 창 실패 = 전체 실패 · 「쪽 사이 총계 바뀜」 캐시 고착 풀기
//   - 감사의견(S1) 판정 편입 + LS1(비적정 → 보유 매도 · 근거 없으면 보류 · 확인 불가는 매도 없음 · 단계 날짜 뒤 접수 안 씀)
//   - S6 생존 n3(떨어진 범위 표지) · 전각 「（당기）」 · 확인 불가 원문 문장 · W3b 생존 w10(신규 후보에는 「상승여력 0 이하」 표지 없음)
// 입력은 testdata 실표본 + 코드로 만든 합성 본문(숫자 · 합성 문장만) · 메모리 전송 · 고정 시계뿐(실호출 0).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// lsAuditPass 는 감사의견 통과 입력임(논리 손절 ① ② 갈래 시험이 감사의견 판정 불가에 가려지지 않게 씀).
var lsAuditPass = &LogicStopAudit{Outcome: string(DartAuditPass), FilingID: "20260310000001"}

// ---- 1. 전환사채 목록 창 나누기(D10 84) ----

// TestW3caCBListWindows 는 12개월 창(1년 전 같은 날 ~ 단계 날짜, 양 끝 포함)을 빈틈 · 겹침 없이 3개월 이하 창으로 나눔을 고정함:
// 창 = 끝에서 3개월 전 같은 날 ~ 끝(양 끝 포함), 다음 창은 앞 창 시작 전날에서 끝남, 마지막 창은 12개월 창 시작에서 자름, 순서는 최근 창부터.
// 상수 하나(dartCBListWindowMonths)를 12 로 두면 한 창 = 지금 12개월 창 그대로(실측에서 전체가 돌아오면 되돌리는 자리).
func TestW3caCBListWindows(t *testing.T) {
	if dartCBListWindowMonths != 3 {
		t.Fatalf("list window months %d, want 3 (D10 84)", dartCBListWindowMonths)
	}
	ws, err := dartCBListWindows("20251116", "20261116", dartCBListWindowMonths)
	want := [][2]string{{"20260816", "20261116"}, {"20260515", "20260815"}, {"20260214", "20260514"}, {"20251116", "20260213"}}
	if err != nil || !slices.Equal(ws, want) {
		t.Fatalf("windows %v %v, want %v", ws, err, want)
	}
	parse := func(s string) time.Time {
		d, err := time.Parse("20060102", s)
		if err != nil {
			t.Fatalf("window date %q", s)
		}
		return d
	}
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // 윤일(2024-02-29) · 달 끝(31일) · 해 넘김을 다 지남
	for i := 0; i < 1200; i++ {
		day := start.AddDate(0, 0, i).Format(time.DateOnly)
		bgn, end, err := dartCBWindow(day)
		if err != nil {
			t.Fatal(err)
		}
		ws, err := dartCBListWindows(bgn, end, dartCBListWindowMonths)
		if err != nil || len(ws) < 4 || len(ws) > 5 {
			t.Fatalf("%s: windows %v %v", day, ws, err)
		}
		if ws[0][1] != end || ws[len(ws)-1][0] != bgn {
			t.Errorf("%s: windows %v do not span %s ~ %s", day, ws, bgn, end)
		}
		for k, w := range ws {
			s, e := parse(w[0]), parse(w[1])
			if s.After(e) || s.Before(e.AddDate(0, -3, 0)) {
				t.Errorf("%s: window %v longer than three months or reversed", day, w)
			}
			if k > 0 && !parse(ws[k-1][0]).AddDate(0, 0, -1).Equal(e) {
				t.Errorf("%s: gap or overlap between %v and %v", day, ws[k-1], w)
			}
		}
		if one, err := dartCBListWindows(bgn, end, 12); err != nil || !slices.Equal(one, [][2]string{{bgn, end}}) {
			t.Errorf("%s: 12-month constant gives %v %v, want the one 12-month window", day, one, err)
		}
	}
	for _, bad := range []struct {
		bgn, end string
		months   int
	}{{"2025-11-16", "20261116", 3}, {"20261117", "20261116", 3}, {"20251116", "20261116", 0}} {
		if _, err := dartCBListWindows(bad.bgn, bad.end, bad.months); err == nil {
			t.Errorf("windows %v accepted", bad)
		}
	}
}

// w3caCBWorld 는 레인 B 응답표의 공시 목록을 rows 로 바꾼 것임(목록은 laneBResp 가 질의 창으로 거름).
func w3caCBWorld(t *testing.T, rows ...[4]string) dartDocs {
	t.Helper()
	d := laneBDocs(t)
	d.docs["list 1"] = laneBCBPage(t, rows...)
	return d
}

// TestW3caCBListSplitsWindows 는 세션 목록 조회가 창마다 따로 물어 합침을 고정함: 창 경계 양쪽 날짜의 발행결정이 정확히 한 번씩,
// 12개월 창 하루 밖(앞 · 뒤)은 없음, 호출 = 창 넷 × 1쪽, 질의마다 3개월 이하, 같은 날 재개 0 호출.
func TestW3caCBListSplitsWindows(t *testing.T) {
	ctx := context.Background()
	var rows [][4]string
	days := []string{"20251115", "20251116", "20260213", "20260214", "20260514", "20260515", "20260815", "20260816", "20261116", "20261117"}
	want := map[string][]FinFiling{}
	for i, d := range days {
		code := []byte("000101")
		code[5] = byte('0' + i)
		corp, sym, id := "00000"+string(code[3:]), string(code), d+"000001"
		rows = append(rows, [4]string{corp, sym, laneBCBName, id})
		if i > 0 && i < len(days)-1 {
			want[sym] = []FinFiling{{FilingID: id, Date: d[:4] + "-" + d[4:6] + "-" + d[6:]}}
		}
	}
	mem := &discMem{resp: laneBResp(w3caCBWorld(t, rows...))}
	dir := t.TempDir()
	got, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if err != nil {
		t.Fatal(err)
	}
	if jsonOf(t, got.Filings) != jsonOf(t, want) || len(got.Held) != 0 {
		t.Errorf("filings %s held %v, want %s", jsonOf(t, got.Filings), got.Held, jsonOf(t, want))
	}
	if n := mem.calls("list.json"); n != 4 {
		t.Errorf("list calls %d, want 4 (four windows × one page)", n)
	}
	for _, s := range mem.seen {
		_, raw, _ := strings.Cut(s, "?")
		q, err := url.ParseQuery(raw)
		if err != nil {
			t.Fatal(err)
		}
		b, e1 := time.Parse("20060102", q.Get("bgn_de"))
		e, e2 := time.Parse("20060102", q.Get("end_de"))
		if e1 != nil || e2 != nil || b.Before(e.AddDate(0, -3, 0)) {
			t.Errorf("query %s spans more than three months", s)
		}
	}
	n := mem.total()
	again, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if err != nil || mem.total() != n || jsonOf(t, again) != jsonOf(t, got) {
		t.Errorf("same-day rerun: %v calls %d → %d", err, n, mem.total())
	}
}

// TestW3caCBListOneWindowFailsAll 는 창 하나라도 실패(5xx · 013)하면 목록 전체가 실패임을 고정함 — 나머지 창만으로 「공시 없음」을 만들지 않음.
// 조립 안에서도 단계 오류(시장 전체 문서 규칙 그대로).
func TestW3caCBListOneWindowFailsAll(t *testing.T) {
	for _, c := range []struct {
		name string
		code int
		body []byte
	}{{"5xx", http.StatusBadGateway, nil}, {"013", http.StatusOK, []byte(discNoDataSynth)}} {
		base := laneBResp(w3caCBWorld(t, laneBCBUnrelated, [4]string{"00000200", "000200", laneBCBName, "20261020000001"}))
		resp := func(hp string, q url.Values) (int, []byte) {
			if strings.HasSuffix(hp, "/api/list.json") && q.Get("end_de") == "20260514" {
				return c.code, c.body
			}
			return base(hp, q)
		}
		got, err := testDiscSession(t, MarketKR, t.TempDir(), 100, &discMem{resp: resp}, discTestAt).dartCBList(context.Background(), krDay)
		if err == nil || got.Filings != nil || got.Held != nil {
			t.Errorf("%s in one window: %+v %v, want the whole list to fail", c.name, got, err)
		}
		in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300)}, "005930")
		if _, err := laneBAssemble(t, &in, &discMem{resp: resp}, 1000); err == nil || !strings.Contains(err.Error(), "cblist") {
			t.Errorf("%s in one window: assembly %v, want a stage error naming cblist", c.name, err)
		}
	}
}

// w3caListPage 는 합성 목록 한 쪽임(쪽 번호 · 총쪽수 · 총건수를 정해 줌 — 「쪽 사이 총계 바뀜」 재현용).
func w3caListPage(t *testing.T, page, totalPage, totalCount int, rows ...[4]string) []byte {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(laneBCBPage(t, rows...), &d); err != nil {
		t.Fatal(err)
	}
	d["page_no"], d["total_page"], d["total_count"] = page, totalPage, totalCount
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestW3caCBListTotalsMovedNotStuck 는 목록 캐시 고착 풀기를 고정함(D10 84 — 「같은 회차의 판정이 캐시에 굳으면 그날 판정 전체가 오염」):
// 최근 창의 1쪽 · 2쪽 총건수가 어긋나면 이번 실행은 실패(지금처럼 — 조용히 통과시키지 않음), 같은 단계 날짜의 다음 실행은 그 창의 쪽을 다시 받아 성공,
// 그다음 실행은 호출 0. 실패하지 않은 창의 캐시는 그대로 씀.
func TestW3caCBListTotalsMovedNotStuck(t *testing.T) {
	ctx := context.Background()
	newest := "20261116"
	row := [4]string{"00000108", "000108", laneBCBName, "20261110000001"}
	p1Moved, p1, p2 := w3caListPage(t, 1, 2, 1, laneBCBUnrelated), w3caListPage(t, 1, 2, 2, laneBCBUnrelated), w3caListPage(t, 2, 2, 2, row)
	empty := w3caListPage(t, 1, 1, 0)
	moved := true
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		switch {
		case !strings.HasSuffix(hp, "/api/list.json"):
			return http.StatusNotFound, nil
		case q.Get("end_de") != newest:
			return http.StatusOK, empty
		case q.Get("page_no") == "2":
			return http.StatusOK, p2
		case moved:
			return http.StatusOK, p1Moved
		}
		return http.StatusOK, p1
	}}
	dir := t.TempDir()
	if _, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay); discReason(t, err) != discReasonSchema {
		t.Fatalf("totals moved: %v, want the schema failure (this run still fails)", err)
	}
	moved = false
	before := mem.calls("end_de=" + newest)
	got, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if err != nil {
		t.Fatalf("same-day rerun after totals moved: %v — the failed window's cached pages are stuck", err)
	}
	if n := mem.calls("end_de=" + newest); n-before != 2 {
		t.Errorf("rerun fetched the failed window's pages %d times, want 2 (both pages again)", n-before)
	}
	if len(got.Filings["000108"]) != 1 {
		t.Errorf("filings %+v, want 000108 from page 2", got.Filings)
	}
	n := mem.total()
	if _, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay); err != nil || mem.total() != n {
		t.Errorf("third run: %v calls %d → %d, want 0 calls", err, n, mem.total())
	}
}

// TestW3caCBListBackfillKeepsCache 는 메우기(캐시만 읽음)가 「총계 바뀜」 원문을 지우지 않음을 고정함 — 메우기는 다시 받을 수 없으므로
// 원문을 지우면 「원문 없음」으로 굳음(design D12 추가 4 의 결 그대로). 단계는 지금처럼 실패.
func TestW3caCBListBackfillKeepsCache(t *testing.T) {
	dir := t.TempDir()
	store := func(bgn, end string, page int, body []byte) string {
		sum := sha256.Sum256(body)
		name := discGroupDART + "_" + discDocCBList + "_" + bgn + "_" + end + "_" + string(rune('0'+page)) + "_d" + krDay
		raw, err := json.Marshal(discCacheEntry{Name: name, SHA256: hex.EncodeToString(sum[:]), FetchedAt: discTestAt.Format(time.RFC3339Nano), Body: body})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/"+name+".json", raw, 0o600); err != nil {
			t.Fatal(err)
		}
		return dir + "/" + name + ".json"
	}
	ws, err := dartCBListWindows(dartCBWindowOf(t, krDay))
	if err != nil {
		t.Fatal(err)
	}
	f1 := store(ws[0][0], ws[0][1], 1, w3caListPage(t, 1, 2, 101, laneBCBUnrelated))
	f2 := store(ws[0][0], ws[0][1], 2, w3caListPage(t, 2, 2, 102, laneBCBUnrelated))
	ds, err := openCacheOnlySession(MarketKR, dir, func() time.Time { return discTestAt })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ds.dartCBList(context.Background(), krDay); discReason(t, err) != discReasonSchema {
		t.Fatalf("backfill with moved totals: %v, want the schema failure", err)
	}
	for _, f := range []string{f1, f2} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("backfill removed cached original %s: %v", f, err)
		}
	}
}

// dartCBWindowOf 는 단계 날짜의 12개월 창과 생산 창 길이 상수를 dartCBListWindows 인자 꼴로 돌려줌.
func dartCBWindowOf(t *testing.T, day string) (string, string, int) {
	t.Helper()
	bgn, end, err := dartCBWindow(day)
	if err != nil {
		t.Fatal(err)
	}
	return bgn, end, dartCBListWindowMonths
}

// ---- 2. 감사의견 LS1(D10 83 의 1) — 논리 손절 판정 ----

// TestW3caLogicStopAudit 는 LogicStopDecide 의 감사의견 갈래를 고정함:
// 비적정 + 접수번호 → audit_nonclean(근거 = 감사의견 접수번호) / 비적정인데 접수번호 없음 → 보류(판정 불가 — 「근거 필수」) /
// 확인 불가 · 못 읽음 · 모르는 갈래 → 판정 불가(매도 없음) / 통과 → 사유 없음.
// 사유가 겹치면 고정 순서 ① 적자 전환 → ② 전환사채 → ③ 감사의견(Manager 결정 필요로 보고 — 문서에 순서 없음), 확정 사유는 판정 불가를 이김.
func TestW3caLogicStopAudit(t *testing.T) {
	flat := lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "1")...)
	turn := lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "-5")...)
	gap := lsReports(t, "1000", lsQuarter{2026, 1, "1"}, lsQuarter{2026, 2, "1"}, lsQuarter{2026, 3, "-5"}) // ① 직전 합 결측 → 판정 불가
	nc := &LogicStopAudit{Outcome: string(DartAuditNonClean), Word: "한정", Sentence: "한정의견을 표명합니다", FilingID: "20260310000009"}
	ncNoID := &LogicStopAudit{Outcome: string(DartAuditNonClean), Word: "한정", Sentence: "한정의견을 표명합니다"}
	unc := &LogicStopAudit{Outcome: string(DartAuditUnconfirmed), Reason: dartAuditOpinionUnknown, Sentence: "적정의견이 아님", FilingID: "20260310000009"}
	odd := &LogicStopAudit{Outcome: "other", FilingID: "20260310000009"}
	big := []DartCBDecision{lsCB("20260601000001", "900")}
	for _, c := range []struct {
		name      string
		reports   []ValReport
		cbChecked bool
		cb        []DartCBDecision
		audit     *LogicStopAudit
		want      string
		filing    string
		missing   string
	}{
		{"pass", flat, true, nil, lsAuditPass, "", "", ""},
		{"audit unread", flat, true, nil, nil, "<undecided>", "", "audit_unread"},
		{"unconfirmed holds, no sale", flat, true, nil, unc, "<undecided>", "", dartAuditOpinionUnknown},
		{"unknown outcome holds", flat, true, nil, odd, "<undecided>", "", "audit_unread"},
		{"nonclean sells", flat, true, nil, nc, LogicStopAuditNonClean, "20260310000009", ""},
		{"nonclean without filing id holds", flat, true, nil, ncNoID, "<undecided>", "", "logic_stop_filing_absent"},
		{"① before ③", turn, true, nil, nc, LogicStopOperatingTurn, "20270000000003", ""},
		{"② before ③", flat, true, big, nc, LogicStopConvertibleBond, "20260601000001", ""},
		{"③ beats ② unchecked", flat, false, nil, nc, LogicStopAuditNonClean, "20260310000009", ""},
		{"③ beats ① undecided", gap, true, nil, nc, LogicStopAuditNonClean, "20260310000009", ""},
		{"① not hidden by an unconfirmed audit", turn, true, nil, unc, LogicStopOperatingTurn, "20270000000003", ""},
		{"② not hidden by an unread audit", flat, true, big, nil, LogicStopConvertibleBond, "20260601000001", ""},
	} {
		res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: c.reports, CBChecked: c.cbChecked, CBDecisions: c.cb, Audit: c.audit})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		got := "<undecided>"
		if res.Reason != nil {
			got = *res.Reason
		}
		if got != c.want || res.FilingID != c.filing || (c.missing != "" && !slices.Contains(res.Missing, c.missing)) {
			t.Errorf("%s: %s missing %v, want %q %s missing %q", c.name, res, res.Missing, c.want, c.filing, c.missing)
		}
	}
}

// ---- 3. 감사의견 LS1 — 조립(assemble_laneb.go) · 매도 ----

// w3caAuditBody 는 합성 감사의견 응답임(행 하나 — 기간 이름 · 의견 원문 · 접수번호를 정함, 결산일 2025-12-31).
func w3caAuditBody(t *testing.T, corp, rcept, period, opinion string) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"status": "000", "message": "정상", "list": []map[string]string{{
		"rcept_no": rcept, "corp_cls": "Y", "corp_code": corp, "corp_name": "n", "bsns_year": period, "adtor": "n", "adt_opinion": opinion,
		"adt_reprt_spcmnt_matter": "-", "emphs_matter": "-", "core_adt_matter": "-", "stlm_dt": "2025-12-31"}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// w3caHeldSells 는 계좌 B 가 000100 을 든 채 in 으로 신호 단계를 돌려 000100 의 논리 손절 매도 주문 사유들을 돌려줌
// (TestAssembleLaneBLogicStopFromDocuments 와 같은 포지션 — 분할 매도 단계 · 손절선이 안 닿게 평단 · 진입 ATR 을 둠).
func w3caHeldSells(t *testing.T, in StageInput) []string {
	t.Helper()
	pos := humanPos("6474")
	pos.EntryATR = "1000000"
	pos.Symbol, pos.AvgPrice, pos.EntryPrice, pos.LastLegPrice, pos.LastBuyPrice = "000100", "99000000.0000", "99000000", "99000000", "99000000"
	s, _ := stopLine(MarketKR, ratio(pos.EntryPrice), mustATR(pos.EntryATR))
	pos.StopPrice = fmtPrice(MarketKR, s)
	prev := NewLedger()
	prev.Progress[MarketKR] = MarketProgress{Date: krDay, Stage: StageFills}
	prev.Accounts[1].Positions = []Position{pos}
	l, _, err := SignalPhase(prev, in.Day)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, a := range l.Accounts {
		for _, o := range a.Orders {
			if o.Symbol == "000100" && o.Side == SideSell && strings.HasPrefix(o.Reason, "logic_stop") {
				out = append(out, o.Reason+" "+o.Qty)
			}
		}
	}
	return out
}

// TestW3caAuditLS1Assembly 는 감사의견이 레인 B 조립을 거쳐 논리 손절 · 매도가 되는 조건과 안 되는 조건을 고정함(D10 83 의 1 원문 조건):
//   - 「한정감사의견을 표명하지 않을 수 없었습니다」(이중 부정) → 발동 · 매도 · 기록에 낱말 · 원문 문장 · 접수번호
//   - 「한정 의견이 아님」 → 미발동(통과), 「한정되지 않습니다(별도)」(S6 n3 — 떨어진 범위 표지) → 미발동
//   - 전각 「（당기）」 기간 이름 → 당기 행으로 읽힘(발동)
//   - 확인 불가 → 매도 없음 · 판정 불가 · 기록에 원문 문장, 단계 날짜 뒤 접수 · 보고서 없음(013) · 형식 오류 → 판정 불가 · 매도 없음
func TestW3caAuditLS1Assembly(t *testing.T) {
	high := laneBBase(300)
	high[299] = dspec{"99000000", "99000000", "99000000", "99000000", "1000"}
	const corp, rcept = "00000100", "20260310000100"
	for _, c := range []struct {
		name     string
		doc      []byte // nil = 키 삭제(013)
		sell     bool
		reason   string // "<undecided>" 또는 사유
		missing  string
		word     string
		sentence string
	}{
		{"double negation fires", w3caAuditBody(t, corp, rcept, "제10기(당기)", "감사범위 제한으로 한정감사의견을 표명하지 않을 수 없었습니다."), true, LogicStopAuditNonClean, "", "한정",
			"감사범위 제한으로 한정감사의견을 표명하지 않을 수 없었습니다"},
		{"negated term form passes", w3caAuditBody(t, corp, rcept, "제10기(당기)", "적정의견. 감사범위는 한정 의견이 아님"), false, "", "", "", ""},
		{"detached scope mark passes (S6 n3)", w3caAuditBody(t, corp, rcept, "제10기(당기)", "적정의견. 감사범위가 한정되지 않습니다(별도)"), false, "", "", "", ""},
		{"full-width current mark", w3caAuditBody(t, corp, rcept, "제10기（당기）", "의견거절"), true, LogicStopAuditNonClean, "", "의견거절", "의견거절"},
		{"unconfirmed keeps the holding", w3caAuditBody(t, corp, rcept, "제10기(당기)", "의견 미기재"), false, "<undecided>", dartAuditOpinionUnknown, "", "의견 미기재"},
		{"filed after the stage day", w3caAuditBody(t, corp, "20261201000100", "제10기(당기)", "의견거절"), false, "<undecided>", "audit_filed_after_stage", "", ""},
		{"no annual audit report (013)", nil, false, "<undecided>", "audit_report_absent", "", ""},
		{"malformed filing id", w3caAuditBody(t, corp, "", "제10기(당기)", "의견거절"), false, "<undecided>", "audit_schema", "", ""},
	} {
		docs := laneBDocs(t)
		delete(docs.docs, "audit "+corp+" 2025")
		if c.doc != nil {
			docs.docs["audit "+corp+" 2025"] = c.doc
		}
		in := laneBDay(t, krDay, map[string][]dspec{"000100": high}, "000100")
		in.Universe = nil
		if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000, "000100"); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		r := laneBRec(t, in, "000100")
		got := "<undecided>"
		if r.LogicStop != nil {
			got = *r.LogicStop
		}
		if got != c.reason || (c.missing != "" && !slices.Contains(r.Missing, c.missing)) {
			t.Errorf("%s: logic stop %q missing %v, want %q with %q", c.name, got, r.Missing, c.reason, c.missing)
		}
		if c.word != "" || c.sentence != "" {
			if r.Audit == nil || r.Audit.Word != c.word || r.Audit.Sentence != c.sentence || r.Audit.FilingID != rcept {
				t.Errorf("%s: audit record %+v, want word %q sentence %q filing %s", c.name, r.Audit, c.word, c.sentence, rcept)
			}
		}
		if c.reason == LogicStopAuditNonClean && r.LogicStopFiling != rcept {
			t.Errorf("%s: logic stop filing %q, want the audit filing %s", c.name, r.LogicStopFiling, rcept)
		}
		sells := w3caHeldSells(t, in)
		if c.sell != (len(sells) == 1 && strings.HasPrefix(sells[0], "logic_stop:"+LogicStopAuditNonClean+" ")) || (!c.sell && len(sells) != 0) {
			t.Errorf("%s: logic-stop sells %v, want sell=%v", c.name, sells, c.sell)
		}
	}
}

// TestW3caAuditCalls 는 감사의견 호출을 고정함: 보유 · 신규 후보 각각 종목당 1(최근 사업보고서 하나), 같은 날 재개 0,
// 한도가 감사의견 차례에 걸리면 그 종목은 통째로 refresh_deferred(부분 문서로 판정하지 않음 — W3b 와 같은 종목 단위 미룸).
func TestW3caAuditCalls(t *testing.T) {
	mem := &discMem{resp: laneBResp(laneBDocs(t))}
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	in.Universe = nil
	ds, err := laneBAssemble(t, &in, mem, 1000, "000100")
	if err != nil {
		t.Fatal(err)
	}
	for _, corp := range []string{"00000100", "00126380"} {
		if n := mem.calls("accnutAdtorNmNdAdtOpinion.json?bsns_year=2025&corp_code=" + corp + "&reprt_code=11011"); n != 1 {
			t.Errorf("audit calls for %s: %d, want 1", corp, n)
		}
	}
	for _, sym := range []string{"005930", "000100"} {
		if r := laneBRec(t, in, sym); r.Audit == nil || r.Audit.Outcome != string(DartAuditPass) || r.Audit.FilingID != "20260310002820" {
			t.Errorf("%s audit record %+v, want pass on the 2025 annual report", sym, r.Audit)
		}
	}
	n := mem.total()
	again := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	again.Universe = nil
	ds2 := testDiscSession(t, MarketKR, ds.dir, 1000, mem, discTestAt)
	ds2.heldB = []string{"000100"}
	if err := assembleLaneB(context.Background(), ds2, &again); err != nil || mem.total() != n {
		t.Errorf("same-day rerun: %v calls %d → %d", err, n, mem.total())
	}
	// 한도: 시장 5(corpCode + 창 넷) + 000100 의 감사의견 앞 문서 10 → 감사의견 차례에서 상한.
	lim := laneBDay(t, krDay, map[string][]dspec{"000100": laneBAbove()}, "000100")
	lim.Universe = nil
	if _, err := laneBAssemble(t, &lim, &discMem{resp: laneBResp(laneBDocs(t))}, 15, "000100"); err != nil {
		t.Fatalf("limit at the audit document dropped the stage: %v", err)
	}
	if r := laneBRec(t, lim, "000100"); !slices.Equal(r.Missing, []string{disclosureGapDeferred}) || r.LogicStop != nil || r.Audit != nil {
		t.Errorf("limit at the audit document: %+v, want refresh_deferred only", r)
	}
}

// ---- 4. 해석기 — S6 n3 · 전각 「（당기）」 · 확인 불가 원문 문장 ----

// TestW3caAuditParserEdges 는 S6 에서 넘어온 셋을 고정함:
//   - n3: 범위 표지가 「한정」 에서 떨어진 문장(「한정되지 않습니다(별도)」)은 부정으로 지워짐(통과), 붙은 「한정(별도)」 은 비적정(대조)
//   - 전각 「（당기）」 기간 이름도 당기 행(지금은 NFKC 없이 찾아 확인 불가로 샘)
//   - 확인 불가에도 원문 문장: 부정된 「적정」 이 있으면 그 문장, 낱말이 없으면 첫 문장, 의견 없음 · 행 없음은 빈 값
func TestW3caAuditParserEdges(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		// 운반 문장을 「적정의견입니다.」 → 「적정의견.」 으로 바꿈(D10 144 (가) — 「입니다」 가 이어지면 허용 꼴이 아니라 확인 불가, 이 시험이 재는 것은 「한정」 쪽)
		{"적정의견. 감사범위가 한정되지 않습니다(별도)", DartAuditPass},
		{"적정의견. 감사범위가 한정되지 않습니다 (연결)", DartAuditPass},
		{"적정의견입니다. 감사범위가 한정되지 않습니다(별도)", DartAuditUnconfirmed},
		{"적정(연결), 한정(별도) - 강조사항 없음", DartAuditNonClean},
	} {
		if out, _, _ := dartAuditClassify(&c.op); out != c.want {
			t.Errorf("%q: %s, want %s", c.op, out, c.want)
		}
	}
	op := func(s string) *string { return &s }
	for _, c := range []struct {
		name     string
		period   string
		opinion  *string
		want     DartAuditOutcome
		sentence string
	}{
		{"full-width mark nonclean", "제10기（당기）", op("의견거절"), DartAuditNonClean, "의견거절"},
		{"full-width mark pass", "제10기 \n（당기）", op("적정의견"), DartAuditPass, ""},
		{"denied clean keeps its sentence", "제10기(당기)", op("감사인 의견. 적정의견이 아님\n강조사항 없음"), DartAuditUnconfirmed, "적정의견이 아님"},
		{"no word keeps the first sentence", "제10기(당기)", op("의견 미기재. 사유는 별첨"), DartAuditUnconfirmed, "의견 미기재"},
		{"absent opinion has no sentence", "제10기(당기)", nil, DartAuditUnconfirmed, ""},
	} {
		v := dartAuditCurrentVerdict(DartAudit{FilingID: "20260310000001", Rows: []DartAuditRow{{Period: c.period, Opinion: c.opinion}}})
		if v.Outcome != c.want || v.OpinionSentence != c.sentence {
			t.Errorf("%s: %+v, want %s with sentence %q", c.name, v, c.want, c.sentence)
		}
	}
	// 당기 행이 여럿: 첫 확인 불가 행의 문장, 비적정 행이 뒤에 있으면 그 문장이 이김.
	v := dartAuditCurrentVerdict(DartAudit{Rows: []DartAuditRow{{Period: "(당기)", Opinion: op("의견 미기재")}, {Period: "(당기)", Opinion: op("의견거절")}}})
	if v.Outcome != DartAuditNonClean || v.OpinionSentence != "의견거절" {
		t.Errorf("unknown then nonclean rows: %+v", v)
	}
}

// ---- 5. W3b 생존 w10 ----

// TestW3caUpsideMarkHeldOnly 는 「상승여력 0 이하」 표지가 보유 종목에만 붙음을 고정함(W3b Manager 생존 w10 — 리포트 「상승여력 0 이하 보유」 목록의 입력):
// 같은 종목 · 같은 문서 · 관측가가 적정가 위(상승여력 < 0)여도 신규 후보에는 표지 없음, 보유면 그 값.
func TestW3caUpsideMarkHeldOnly(t *testing.T) {
	ctx := context.Background()
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(laneBDocs(t))}, discTestAt)
	ids, err := ds.dartCorpCodes(ctx, krDay)
	if err != nil {
		t.Fatal(err)
	}
	for _, held := range []bool{true, false} {
		sl := &laneBSlot{held: held}
		if err := laneBLoad(ctx, ds, ids, DartCBList{}, sl, "000100", krDay); err != nil {
			t.Fatal(err)
		}
		cand := CandidateB{Symbol: "000100"}
		laneBJudge(&cand, sl, krDay, "99000000", DartCBList{}, []FinPeer{})
		if cand.Upside == nil || ratio(*cand.Upside).Sign() > 0 {
			t.Fatalf("held=%v: upside %v, want ≤ 0 (control)", held, cand.Upside)
		}
		if marked := sl.rec.UpsideNonPositive != ""; marked != held {
			t.Errorf("held=%v: upside_nonpositive %q, want marked only when held", held, sl.rec.UpsideNonPositive)
		}
	}
}

// ---- 6. D10 85 — S6 질문 넷 승인(감사의견 분류기만 바꿈, LS1 매도 판정은 그대로) ----

// TestW3caD1085S6Four 는 D10 85 의 네 결정과 사람이 붙인 시험 줄을 고정함(의견 문자열은 전부 합성):
//  1. 앞붙이 「(별도)한정」 · 「(연결)한정」 은 비적정 — 「(연결)적정」 · 「(별도)적정의견」 은 미발동
//     (W3c-A4 가 앞붙이 규칙을 지움, D10 88 — 앞붙이 「한정」 도 일반 부정 규칙을 따름; 아래 「강조사항 없음」 줄은 선삭제로 계속 발동)
//  2. 「아님」 은 용어 바로 뒤(용어 · 범위 표지 · 조사 이 · 가 · 은 · 는 · 도 다음)일 때만 지움 — 「적정의견 - 강조사항 아님」 통과 · 「적정의견이 아님」 확인 불가.
//     「한정의견 - 강조사항 아님」 은 결정 문장대로 비적정(사람 시험 줄의 「미발동」 과 방향이 반대 — Manager 가 되묻는 줄, D10 85 (i))
//  3. 「한정」 바로 뒤에 붙은 닫는 괄호 · 낫표 하나만 절 경계에서 뺌 — 「한정(限定)되지 않습니다」 미발동 · 「한정(별도) - 강조사항 없음」 · 「한정의견. 강조사항 없음」 발동
//     (D10 86 이 좁힘 — 넘김은 묶음 내용이 정확히 「限定」 일 때만, 낫표 넘김은 없음: w3ca2_test.go)
//  4. 「표명할 수 없」 은 확인 불가 — 「적정의견을 표명하지 않을 수 없었습니다」 는 이중 부정이라 통과(D10 85 (iii) — Manager 가 되묻는 줄)
func TestW3caD1085S6Four(t *testing.T) {
	for _, c := range []struct {
		op   string
		want DartAuditOutcome
	}{
		// 1
		{"(별도)한정 - 강조사항 없음", DartAuditNonClean},
		{"(연결)적정의견 (별도)한정 - 강조사항 없음", DartAuditNonClean},
		{"(연결) 한정되지 않습니다", DartAuditUnconfirmed}, // W3c-A4 가 앞붙이 규칙을 지움(D10 88) — 뒤 「않」 이 지우고 「적정」 이 없어 확인 불가
		{"(연결)적정", DartAuditPass},
		{"(별도)적정의견", DartAuditPass},
		// 2
		{"한정의견 - 강조사항 아님", DartAuditNonClean},
		{"(별도) 한정의견 - 강조사항 아님", DartAuditNonClean},
		{"적정의견 - 강조사항 아님", DartAuditPass},
		{"적정의견이 아님", DartAuditUnconfirmed},
		{"적정의견은 아님", DartAuditUnconfirmed},
		{"적정(연결)이 아님", DartAuditUnconfirmed},
		{"적정감사의견 아님", DartAuditUnconfirmed},
		{"한정 의견이 아님", DartAuditUnconfirmed}, // 「한정」 은 지워지고 「적정」 이 없어 확인 불가(D10 83 미발동 그대로)
		{"한정감사의견이 아님. 적정의견", DartAuditPass},
		{"한정감사의견가가아님. 적정의견", DartAuditNonClean}, // 바로 뒤가 아님
		// 3
		{"적정의견. 한정(限定)되지 않습니다", DartAuditPass},
		{"적정의견. 「한정」되지 않습니다", DartAuditPass},    // W3c-A4 규칙 1(D10 88) — 「」」 는 경계가 아님(W3c-A2 가 비적정으로, A4 가 통과로 되돌림)
		{"적정의견. 한정」되지 않습니다", DartAuditPass},     // 같음
		{"한정(별도) - 강조사항 없음", DartAuditNonClean}, // 사람 시험 줄 그대로 — 쉼표를 경계로 넣지 않고 범위 표지 규칙(D10 80 5번)으로 발동(D10 85 (ii))
		{"적정(연결), 한정(별도) - 강조사항 없음", DartAuditNonClean},
		{"한정의견. 강조사항 없음", DartAuditNonClean},
		{"적정의견. 한정됨) 않음", DartAuditNonClean},     // 괄호가 「한정」 바로 뒤가 아님 — 경계 유지
		{"적정의견. 한정」」 않음", DartAuditPass},         // W3c-A4 규칙 1 — 「」」 는 몇 개든 경계가 아님
		{"적정의견. 한정』 않음", DartAuditNonClean},      // 다른 닫는 낫표 「』」 는 그대로 경계
		{"적정의견. 한정(가)(나) 않음", DartAuditNonClean}, // 같음 — 「(가)」 는 「限定」 이 아님
		{"적정의견. 한정(가.없음)", DartAuditNonClean},    // 같음 — 마침표 · 닫는 괄호 모두 경계
		// 4
		{"적정의견을 표명할 수 없음", DartAuditUnconfirmed},
		{"적정감사의견을 표명할 수 없었습니다", DartAuditUnconfirmed},
		{"적정의견을 표명하지 않을 수 없었습니다", DartAuditUnconfirmed}, // D10 144 (가) — 이중 부정(뜻은 긍정)도 허용 꼴이 아니라 확인 불가(옛 기대는 통과, D10 85 의 4)
	} {
		if out, _, _ := dartAuditClassify(&c.op); out != c.want {
			t.Errorf("%q: %s, want %s", c.op, out, c.want)
		}
	}
}

// TestW3caCBListWindowsOneDayTail 는 마지막 창이 하루짜리(창 끝 = bgn)여도 그 하루를 묻는지 고정함(변이 X07 생존 닫기 —
// 12개월 단계 창에서는 하루짜리 마지막 창이 안 생겨 TestW3caCBListWindows 의 1200일 훑기가 못 잡았음).
func TestW3caCBListWindowsOneDayTail(t *testing.T) {
	ws, err := dartCBListWindows("20260515", "20260816", 3)
	want := [][2]string{{"20260516", "20260816"}, {"20260515", "20260515"}}
	if err != nil || !slices.Equal(ws, want) {
		t.Fatalf("windows %v %v, want %v", ws, err, want)
	}
	if ws, err := dartCBListWindows("20260816", "20260816", 3); err != nil || !slices.Equal(ws, [][2]string{{"20260816", "20260816"}}) {
		t.Errorf("one-day range: %v %v, want the one day", ws, err)
	}
}

// TestW3caAuditSentenceNormalizedWidth 는 NFKC 로 바이트 길이가 늘어나는 글자(CJK 호환 한자 3바이트 → 보조면 4바이트)만 든 의견이
// 원문 문장 자르기에서 패닉하지 않음을 고정함(자기 리뷰 적대 패스 실측: 「slice bounds out of range [4:3]」 — run 전체가 죽음).
// 확인 불가 · 원문 문장은 원문 글자 그대로.
func TestW3caAuditSentenceNormalizedWidth(t *testing.T) {
	for _, r := range []rune{0xFA6C, 0xFACF, 0xFAD0, 0xFAD1, 0xFAD5, 0xFAD6, 0xFAD7} {
		op := string(r)
		v := dartAuditCurrentVerdict(DartAudit{FilingID: "20260310000001", Rows: []DartAuditRow{{Period: "(당기)", Opinion: &op}}})
		if v.Outcome != DartAuditUnconfirmed || v.OpinionSentence != op {
			t.Errorf("U+%04X: %+v, want unconfirmed with the original glyph as the sentence", r, v)
		}
	}
	// 비적정 낱말 바로 뒤에 같은 글자가 붙어도 문장은 원문 그대로(낱말 자리 자르기도 같은 함수를 씀).
	op := "의견거절" + string(rune(0xFA6C))
	if v := dartAuditCurrentVerdict(DartAudit{FilingID: "20260310000001", Rows: []DartAuditRow{{Period: "(당기)", Opinion: &op}}}); v.Outcome != DartAuditNonClean || v.OpinionSentence != op {
		t.Errorf("nonclean then wide glyph: %+v", v)
	}
}

// TestW3caCBClientWindows 는 클라이언트 직접 읽기(dartConvertibleBonds — finfilter 경로)도 창마다 따로 묻는지 고정함(변이 X11 생존 닫기):
// 질의 = dartCBListWindows 창 그대로(최근 창부터), 12개월 한 번 질의 없음.
func TestW3caCBClientWindows(t *testing.T) {
	body, err := json.Marshal(map[string]any{"status": "000", "page_no": 1, "page_count": 100, "total_count": 1, "total_page": 1,
		"list": []map[string]string{{"corp_code": "00000001", "stock_code": "000001", "report_nm": "x", "rcept_no": "20261001000001", "rcept_dt": "20261001"}}})
	if err != nil {
		t.Fatal(err)
	}
	f := newDiscFake(t)
	f.mu.Lock()
	f.routes[dartHost+"/api/list.json"] = discFakeRoute{}
	f.pages = [][]byte{body}
	f.mu.Unlock()
	c := newTestDiscClient(t, f, 10, 10)
	if _, err := c.dartConvertibleBonds(context.Background(), "20251116", "20261116"); err != nil {
		t.Fatal(err)
	}
	want, err := dartCBListWindows("20251116", "20261116", dartCBListWindowMonths)
	if err != nil {
		t.Fatal(err)
	}
	var got [][2]string
	for _, q := range f.requests() {
		got = append(got, [2]string{q.Query.Get("bgn_de"), q.Query.Get("end_de")})
	}
	if !slices.Equal(got, want) {
		t.Errorf("client list queries %v, want the windows %v", got, want)
	}
}

// TestW3caCBListDropKeepsOtherDays 는 「총계 바뀜」 캐시 지우기가 그 단계 날짜의 쪽만 지움을 고정함(변이 K04 생존 닫기):
// 이른 단계 날짜의 첫 창은 늦은 단계 날짜의 둘째 창과 이름(창 시작 · 끝)이 같을 수 있음 — 그 날짜의 원문(메우기 근거)은 남아야 함.
// 다른 날짜 쪽은 이번 실행이 받지 않는 쪽 번호(3)로 둠 — 받는 쪽(1 · 2)은 store 가 같은 이름의 다른 날짜를 이미 지우므로 지우기 규칙을 못 잼.
func TestW3caCBListDropKeepsOtherDays(t *testing.T) {
	ctx := context.Background()
	ws, err := dartCBListWindows(dartCBWindowOf(t, krDay))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	other := dir + "/" + discGroupDART + "_" + discDocCBList + "_" + ws[0][0] + "_" + ws[0][1] + "_3_d2026-08-15.json"
	if err := os.WriteFile(other, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	p1Moved, p2 := w3caListPage(t, 1, 2, 101, laneBCBUnrelated), w3caListPage(t, 2, 2, 102, laneBCBUnrelated)
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		if q.Get("page_no") == "2" {
			return http.StatusOK, p2
		}
		return http.StatusOK, p1Moved
	}}
	if _, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay); discReason(t, err) != discReasonSchema {
		t.Fatalf("totals moved: %v, want the schema failure", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("another stage day's cached page of the same window was removed: %v", err)
	}
}

// TestW3caAuditUnknownSentenceFirstRow 는 당기 행이 여럿이고 모두 모르는 표기일 때 원문 문장이 첫 행의 것임을 고정함(변이 P04 생존 닫기).
func TestW3caAuditUnknownSentenceFirstRow(t *testing.T) {
	a, b := "의견 미기재", "사유는 별첨"
	v := dartAuditCurrentVerdict(DartAudit{FilingID: "20260310000001", Rows: []DartAuditRow{{Period: "(당기)", Opinion: &a}, {Period: "(당기)", Opinion: &b}}})
	if v.Outcome != DartAuditUnconfirmed || v.Unconfirmed != dartAuditOpinionUnknown || v.OpinionSentence != a {
		t.Errorf("two unknown current rows: %+v, want the first row's sentence %q", v, a)
	}
}
