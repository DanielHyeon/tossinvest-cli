package official

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// a235 실응답 재생 시험(tasks 4.1) — 2026-12-07 09:00 KST 사람 승인 실호출 4 회의 원문(testdata/a235/)을 가짜 서버로 실제
// ListedStocks · StockDetails 에 먹임. 행 수 · 요청 종목과의 대응 · 발행주식수 결측 행은 그 표본에서 잰 값으로 고정함.

func a235ReadGz(t *testing.T, name string) string {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "a235", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func a235ReadSymbols(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "a235", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func TestA235RealResponseReplay(t *testing.T) {
	bodies := map[string]string{
		"/api/v1/stocks/all?KOSPI":  a235ReadGz(t, "01-kospi-listed.body.gz"),
		"/api/v1/stocks/all?NASDAQ": a235ReadGz(t, "03-nasdaq-listed.body.gz"),
	}
	kr, us := a235ReadSymbols(t, "kr-symbols.txt"), a235ReadSymbols(t, "us-symbols.txt")
	details := map[string]string{
		strings.Join(kr, ","): a235ReadGz(t, "02-kospi-details.body.gz"),
		strings.Join(us, ","): a235ReadGz(t, "04-nasdaq-details.body.gz"),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"AT","expires_in":3600,"token_type":"Bearer"}`))
		case "/api/v1/stocks/all":
			_, _ = w.Write([]byte(bodies[r.URL.Path+"?"+r.URL.Query().Get("market")]))
		case "/api/v1/stocks":
			body, ok := details[r.URL.Query().Get("symbols")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(body))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	c := a235Client(t, srv)
	ctx := context.Background()
	common := true

	cases := []struct {
		market      string
		listed      int
		symbols     []string
		wantMissing map[string]string // 결측 행 종목 → 원문
	}{
		{"KOSPI", 801, kr, map[string]string{}},
		// NASDAQ 결측 셋은 전부 원문 "0" — 브로커가 STOCK · 보통주로 분류한 Adamas Trust 채권(이름 「…채권(…)」).
		{"NASDAQ", 3091, us, map[string]string{"ADAMG": "0", "ADAMH": "0", "ADAMI": "0"}},
	}
	for _, tc := range cases {
		t.Run(tc.market, func(t *testing.T) {
			listed, err := c.ListedStocks(ctx, ListedStocksQuery{Market: tc.market, SecurityType: "STOCK", CommonShare: &common})
			if err != nil {
				t.Fatal(err)
			}
			if len(listed) != tc.listed {
				t.Fatalf("listed rows = %d, want %d", len(listed), tc.listed)
			}
			// 심볼 파일 = 목록 응답의 앞 200 종목(하네스가 보낸 그대로).
			if len(tc.symbols) != 200 {
				t.Fatalf("symbol file has %d lines, want 200", len(tc.symbols))
			}
			for i, s := range tc.symbols {
				if listed[i].Symbol != s {
					t.Fatalf("symbol file line %d = %q, listed row %d = %q", i+1, s, i, listed[i].Symbol)
				}
			}
			rows, err := c.StockDetails(ctx, tc.symbols)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 200 {
				t.Fatalf("detail rows = %d, want 200", len(rows))
			}
			// 종목 키로 대응 — 응답 순서는 요청 순서와 다름(이 표본), 요청했는데 응답에 없는 종목 0.
			got := make([]string, 0, len(rows))
			missing := map[string]string{}
			for _, r := range rows {
				got = append(got, r.Symbol)
				if r.SharesOutstandingMissing {
					missing[r.Symbol] = r.SharesOutstanding
				}
			}
			if reflect.DeepEqual(got, tc.symbols) {
				t.Fatalf("response order equals request order — the sample said otherwise; re-measure")
			}
			sortedGot, sortedSent := append([]string(nil), got...), append([]string(nil), tc.symbols...)
			sort.Strings(sortedGot)
			sort.Strings(sortedSent)
			if !reflect.DeepEqual(sortedGot, sortedSent) {
				t.Fatalf("response symbols differ from requested symbols")
			}
			if !reflect.DeepEqual(missing, tc.wantMissing) {
				t.Fatalf("shares-missing rows = %v, want %v", missing, tc.wantMissing)
			}
		})
	}
}
