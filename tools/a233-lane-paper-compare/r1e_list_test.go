package main

// r1e_list_test.go 는 a233 로트 D 셋째 묶음 ①(외부 리뷰 둘째 라운드 7번, 사람 회신 2026-12-15)을 고정함:
// 전환사채 목록을 끝 쪽까지 다 읽었을 때 모든 쪽이 준 행 수의 합(걸러내기 전)이 total_count 와 다르면 확인 불가(schema 실패 — 「쪽 사이 총계 바뀜」 과 같은 종류).
// 「총 1건 · 0줄」 을 「발행결정 없음」 으로 통과시키지 않음. 입력은 전부 지어낸 본문 · 메모리 전송뿐(실호출 0).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// r1eListBody 는 지어낸 목록 한 쪽임 — 행마다 다른 지어낸 종목 · 접수번호(전부 발행결정).
func r1eListBody(t *testing.T, page, totalPage, totalCount, rows int) []byte {
	t.Helper()
	list := []map[string]string{}
	for i := 0; i < rows; i++ {
		n := string(rune('0'+page)) + string(rune('0'+i))
		list = append(list, map[string]string{"corp_code": "990000" + n, "stock_code": "9900" + n, "report_nm": laneBCBName, "rcept_no": "202611200000" + n, "rcept_dt": "20261120"})
	}
	b, err := json.Marshal(map[string]any{"status": "000", "page_no": page, "page_count": 100, "total_count": totalCount, "total_page": totalPage, "list": list})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestR1eListRowsMustMatchTotalCount 는 클라이언트 직접 읽기(dartConvertibleBonds — 창 하나)의 규칙을 고정함.
func TestR1eListRowsMustMatchTotalCount(t *testing.T) {
	type pg struct{ totalPage, totalCount, rows int }
	for _, c := range []struct {
		name   string
		pages  []pg
		ok     bool
		detail string // 실패 문구에 실려야 하는 두 수
		filed  int    // 통과면 모은 발행결정 수
	}{
		{"total 1 · 0 rows (one page)", []pg{{1, 1, 0}}, false, "(total_count 1, rows 0)", 0},
		{"one row short over two pages", []pg{{2, 3, 1}, {2, 3, 1}}, false, "(total_count 3, rows 2)", 0},
		{"one row more over two pages", []pg{{2, 1, 1}, {2, 1, 1}}, false, "(total_count 1, rows 2)", 0},
		{"one row more on one page", []pg{{1, 1, 2}}, false, "(total_count 1, rows 2)", 0},
		{"pages sum to the total", []pg{{2, 3, 2}, {2, 3, 1}}, true, "", 3},
		{"total 0 · 0 rows (real none)", []pg{{1, 0, 0}}, true, "", 0},
	} {
		f := newDiscFake(t)
		f.mu.Lock()
		f.routes[dartHost+"/api/list.json"] = discFakeRoute{}
		for i, p := range c.pages {
			f.pages = append(f.pages, r1eListBody(t, i+1, p.totalPage, p.totalCount, p.rows))
		}
		f.mu.Unlock()
		got, err := newTestDiscClient(t, f, 10, 10).dartConvertibleBonds(context.Background(), "20261123", "20261207")
		if c.ok {
			n := 0
			for _, fs := range got.Filings {
				n += len(fs)
			}
			if err != nil || n != c.filed {
				t.Errorf("%s: %d filings, %v — want %d, nil", c.name, n, err, c.filed)
			}
			continue
		}
		if discReason(t, err) != discReasonSchema || !strings.Contains(err.Error(), c.detail) || got.Filings != nil {
			t.Errorf("%s: %+v %v, want the schema failure naming %s (not 「no decisions」)", c.name, got, err, c.detail)
		}
		if !dartCBListTotalsMoved(err) {
			t.Errorf("%s: %v is not a totals failure — the session would keep the bad window cached", c.name, err)
		}
	}
}

// TestR1eListMismatchNotStuck 는 공시 세션 경로를 고정함: 최근 창의 총건수 ≠ 행 수면 이번 실행은 실패(확인 불가),
// 같은 단계 날짜의 다음 실행은 그 창의 쪽을 다시 받아(캐시를 지웠으므로) 서버가 바로잡은 쪽으로 성공함 — 「쪽 사이 총계 바뀜」 과 같은 캐시 규칙.
func TestR1eListMismatchNotStuck(t *testing.T) {
	ctx := context.Background()
	newest := strings.ReplaceAll(krDay, "-", "")
	short := true
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		switch {
		case !strings.HasSuffix(hp, "/api/list.json"):
			return http.StatusNotFound, nil
		case q.Get("end_de") != newest:
			return http.StatusOK, r1eListBody(t, 1, 1, 0, 0)
		case short:
			return http.StatusOK, r1eListBody(t, 1, 1, 2, 1) // 총 2건인데 1줄
		}
		return http.StatusOK, r1eListBody(t, 1, 1, 1, 1)
	}}
	dir := t.TempDir()
	_, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if discReason(t, err) != discReasonSchema || !strings.Contains(err.Error(), "(total_count 2, rows 1)") {
		t.Fatalf("short window: %v, want the schema failure naming both counts", err)
	}
	short = false
	before := mem.calls("end_de=" + newest)
	got, err := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt).dartCBList(ctx, krDay)
	if err != nil {
		t.Fatalf("same-day rerun after a short window: %v — the failed window's cached page is stuck", err)
	}
	if n := mem.calls("end_de=" + newest); n-before != 1 {
		t.Errorf("rerun fetched the failed window %d times, want 1 (its page again)", n-before)
	}
	if len(got.Filings) != 1 {
		t.Errorf("filings %+v, want the one decision", got.Filings)
	}
}

// r1eBumpTotals 는 목록 응답의 total_count 를 1 늘린 가짜 응답임(행은 그대로) — 빈 창은 「총 1건 · 0줄」 이 됨.
func r1eBumpTotals(t *testing.T, base func(string, url.Values) (int, []byte)) func(string, url.Values) (int, []byte) {
	return func(hp string, q url.Values) (int, []byte) {
		code, body := base(hp, q)
		if !strings.HasSuffix(hp, "/api/list.json") || code != http.StatusOK {
			return code, body
		}
		var d map[string]any
		if err := json.Unmarshal(body, &d); err != nil {
			t.Fatal(err)
		}
		d["total_count"] = d["total_count"].(float64) + 1
		b, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		return code, b
	}
}

// TestR1eListMismatchAssembly 는 조립까지 감: 목록 총건수 ≠ 행 수면 시장 전체 문서(cblist) 실패라 레인 B · 레인 A 논리 손절 모두 단계 오류
// (지금의 「시장 전체 문서 실패 = 단계 미기록」 규칙 그대로 — 그 종목을 「발행결정 없음 → 사유 없음」 으로 판정하지 않음).
// 대조: 같은 세계에서 총건수가 맞으면 오류 없이 「사유 없음」.
func TestR1eListMismatchAssembly(t *testing.T) {
	world := laneBResp(w3caCBWorld(t, laneBCBUnrelated))
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: world}, 1000); err != nil {
		t.Fatalf("lane B control: %v", err)
	}
	if r := laneBRec(t, in, "000100"); r.LogicStop == nil || *r.LogicStop != "" {
		t.Fatalf("lane B control: %+v, want 「no reason」 — the mismatch case below would not be telling", r)
	}
	in = laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: r1eBumpTotals(t, world)}, 1000); err == nil || !strings.Contains(err.Error(), "cblist") || !strings.Contains(err.Error(), "rows") {
		t.Errorf("lane B with total_count ≠ rows: %v (%d records), want a stage error naming cblist and the counts", err, len(in.LaneBRecords))
	}
	// 레인 A 논리 손절(KR) — 같은 시장 전체 문서.
	l1tNoReason(t, "lane A logic stop", l1tLogicKR(t, l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})))
	ina := StageInput{Stage: stageSignals, Day: laneADay(t, MarketKR, krDay, map[string][]dspec{l1tSymS: laneAPullback(260)}, l1tSymS)}
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: r1eBumpTotals(t, laneBResp(l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})))}, discTestAt)
	ds.held, ds.heldA = []string{l1tSymS}, []string{l1tSymS}
	if err := assembleLaneALogic(context.Background(), ds, &ina); err == nil || !strings.Contains(err.Error(), "cblist") {
		t.Errorf("lane A logic stop with total_count ≠ rows: %v (%d records), want a stage error naming cblist", err, len(ina.LaneALogic))
	}
}
