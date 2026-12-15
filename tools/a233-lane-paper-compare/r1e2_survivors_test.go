package main

// r1e2_survivors_test.go 는 r1e 변이 생존 둘(사람 회신 2026-12-15 「생존은 시험 전용 커밋으로」)을 닫음 — 생산 코드 0줄.
//   L9: dartCBCollect 의 행 수 셈이 비상장(stock_code 빈) 행까지 셈을 직접 단언.
//   N7: 부채총계 음수면 자본총계가 0 이하여도 항목 4 미채점(사유 글자 그대로)을 직접 단언.
// 입력은 전부 지어낸 값 · 메모리 전송뿐(실호출 0).

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// r1e2MixedListBody 는 지어낸 목록 한 쪽임 — listed[i] 가 거짓인 행은 stock_code 가 빈 비상장 행(전부 발행결정 이름).
func r1e2MixedListBody(t *testing.T, page, totalPage, totalCount int, listed []bool) []byte {
	t.Helper()
	list := []map[string]string{}
	for i, l := range listed {
		n := string(rune('0'+page)) + string(rune('0'+i))
		stock := ""
		if l {
			stock = "9800" + n
		}
		list = append(list, map[string]string{"corp_code": "980000" + n, "stock_code": stock, "report_nm": laneBCBName, "rcept_no": "202611200000" + n, "rcept_dt": "20261120"})
	}
	b, err := json.Marshal(map[string]any{"status": "000", "page_no": page, "page_count": 100, "total_count": totalCount, "total_page": totalPage, "list": list})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestR1e2ListCountsUnlistedRows 는 L9 를 닫음: total_count 는 비상장 행까지 센 수이므로, 비상장 행이 섞인 목록에서
// 받은 전체 행 수 = 총건수면 성공(상장 행만 모음), 한 행이 덜 오면 실패(한 쪽 · 여러 쪽).
func TestR1e2ListCountsUnlistedRows(t *testing.T) {
	type pg struct {
		totalPage, totalCount int
		listed                []bool
	}
	for _, c := range []struct {
		name   string
		pages  []pg
		ok     bool
		listed int // 통과면 모은 상장 발행결정 수
	}{
		{"one page, 2 listed + 1 unlisted, total 3", []pg{{1, 3, []bool{true, false, true}}}, true, 2},
		{"two pages, unlisted on both, total 4", []pg{{2, 4, []bool{true, false}}, {2, 4, []bool{false, true}}}, true, 2},
		{"one page, unlisted row missing, total 3", []pg{{1, 3, []bool{true, true}}}, false, 0},
		{"two pages, unlisted row missing, total 4", []pg{{2, 4, []bool{true, false}}, {2, 4, []bool{true}}}, false, 0},
	} {
		f := newDiscFake(t)
		f.mu.Lock()
		f.routes[dartHost+"/api/list.json"] = discFakeRoute{}
		for i, p := range c.pages {
			f.pages = append(f.pages, r1e2MixedListBody(t, i+1, p.totalPage, p.totalCount, p.listed))
		}
		f.mu.Unlock()
		got, err := newTestDiscClient(t, f, 10, 10).dartConvertibleBonds(context.Background(), "20261123", "20261207")
		if c.ok {
			n := 0
			for _, fs := range got.Filings {
				n += len(fs)
			}
			if err != nil || n != c.listed {
				t.Errorf("%s: %d filings, %v — want %d listed filings and no error (unlisted rows count toward total_count)", c.name, n, err, c.listed)
			}
			continue
		}
		if discReason(t, err) != discReasonSchema || !strings.Contains(err.Error(), dartCBRowsMismatch) || got.Filings != nil {
			t.Errorf("%s: %v, want the rows-vs-total_count schema failure", c.name, err)
		}
	}
}

// TestR1e2NegativeLiabilitiesWithNonPositiveEquity 는 N7 을 닫음: 부채총계 음수면 자본총계가 0 이든 음수든 항목 4 는 미채점 ·
// 사유 글자 "total_liabilities_negative" · 소계 결측. 부채총계가 양수면 자본 ≤ 0 은 지금 그대로 0점 채점(TestScoreNonPositiveEquity 와 같은 규칙).
func TestR1e2NegativeLiabilitiesWithNonPositiveEquity(t *testing.T) {
	for _, c := range []struct {
		name, liab, eq string
		unscored       bool
	}{
		{"liabilities -1 · equity 0", "-1", "0", true},
		{"liabilities -1 · equity -1", "-1", "-1", true},
		{"liabilities 600 · equity 0", "600", "0", false},
		{"liabilities 600 · equity -1", "600", "-1", false},
	} {
		in := scoreBase()
		valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.TotalLiabilities, r.TotalEquity = valS(c.liab), valS(c.eq) })
		r, err := ScoreEvaluate(in)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		it := r.Items[3]
		if c.unscored {
			if it.Item != 4 || it.Status != ScoreStatusMissing || it.Points != nil || it.Reason != "total_liabilities_negative" || r.Subtotal != nil || r.SubtotalStatus != ScoreStatusMissing {
				t.Errorf("%s: item 4 %+v subtotal %v/%q, want unscored total_liabilities_negative and missing subtotal", c.name, it, r.Subtotal, r.SubtotalStatus)
			}
			continue
		}
		if it.Status != ScoreStatusScored || scorePoints(it) != 0 || it.Values["debt_ratio"] != "" || r.SubtotalStatus != ScoreStatusScored {
			t.Errorf("%s: item 4 %+v subtotal %q, want scored 0 with undefined ratio", c.name, it, r.SubtotalStatus)
		}
	}
}
