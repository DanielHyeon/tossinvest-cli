package official

// a235 design D1 · D3 — 종목 목록(GET /api/v1/stocks/all) · 종목 상세(GET /api/v1/stocks) 읽기의 행동 계약.
// 요청 모양 · 요청 전 거절 · required 위반 시 읽기 전체 실패 · 오류 분류를 실제 Client 와 기록 서버로 잼.
// 계약 기대값은 설계 산문이 아니라 동결 스냅숏 docs/migration/openapi.latest.json 에서 읽음(D3).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// a235Seen 은 기록 서버가 받은 요청 하나의 모양임 — 메서드 · 경로 · 질의 · 본문 길이 · 계좌 헤더.
type a235Seen struct {
	method, path, query string
	bodyLen             int
	hasAccount          bool
}

// a235RecordingServer 는 받은 요청을 전부 기록하는 가짜 브로커임.
// /oauth2/token 은 교환마다 다른 토큰을 줌(401 뒤 갱신이 새 토큰으로 끝나게).
// /api/ 요청은 status 로 답하고, unauthorizedFirst 면 첫 /api/ 요청만 401 로 답함.
func a235RecordingServer(t *testing.T, status int, apiBody string, unauthorizedFirst bool) (*httptest.Server, func() []a235Seen) {
	t.Helper()
	var mu sync.Mutex
	var seen []a235Seen
	tokens, apiCalls := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, hasAccount := r.Header[http.CanonicalHeaderKey("X-Tossinvest-Account")]
		mu.Lock()
		seen = append(seen, a235Seen{r.Method, r.URL.Path, r.URL.RawQuery, len(body), hasAccount})
		mu.Unlock()
		if r.URL.Path == "/oauth2/token" {
			mu.Lock()
			tokens++
			n := tokens
			mu.Unlock()
			_, _ = w.Write([]byte(`{"access_token":"AT` + strconv.Itoa(n) + `","expires_in":3600,"token_type":"Bearer"}`))
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		apiCalls++
		first := apiCalls == 1
		mu.Unlock()
		if unauthorizedFirst && first {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(apiBody))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []a235Seen {
		mu.Lock()
		defer mu.Unlock()
		return append([]a235Seen(nil), seen...)
	}
}

// a235Client 는 생산 생성자(New)로 만든 Client 를 기록 서버에 붙임 — 토큰 캐시는 시험 임시 디렉터리.
func a235Client(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return New(Credentials{APIKey: "k", SecretKey: "s"}, filepath.Join(t.TempDir(), "token.json"),
		WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
}

// a235APIRequests 는 기록에서 /api/ 요청만 고름.
func a235APIRequests(seen []a235Seen) []a235Seen {
	var out []a235Seen
	for _, s := range seen {
		if strings.HasPrefix(s.path, "/api/") {
			out = append(out, s)
		}
	}
	return out
}

// 행 고정값은 필드마다 서로 다른 값을 둘 이상 가짐 — 필드 뒤바뀜 · 상수 고정 변이가 통과하지 않게
// (TestA235FixturesVaryEveryField 가 이 성질을 고정). 브로커 순서(symbol 오름차순)를 일부러 깨 둬 재정렬도 잡힘.
const a235ListedBody = `{"result":[` +
	`{"symbol":"069500","name":"KODEX 200","securityType":"ETF","isCommonShare":true,"isinCode":"KR7069500007"},` +
	`{"symbol":"000660","name":"SK하이닉스","securityType":"STOCK","isCommonShare":true,"isinCode":"KR7000660001"},` +
	`{"symbol":"005930","name":"삼성전자","securityType":"STOCK","isCommonShare":true,"isinCode":"KR7005930003"},` +
	`{"symbol":"005935","name":"삼성전자우","securityType":"STOCK","isCommonShare":false,"isinCode":"KR7005931001"}]}`

var a235ListedWant = []ListedStock{
	{Symbol: "069500", Name: "KODEX 200", SecurityType: "ETF", IsCommonShare: true, IsinCode: "KR7069500007"},
	{Symbol: "000660", Name: "SK하이닉스", SecurityType: "STOCK", IsCommonShare: true, IsinCode: "KR7000660001"},
	{Symbol: "005930", Name: "삼성전자", SecurityType: "STOCK", IsCommonShare: true, IsinCode: "KR7005930003"},
	{Symbol: "005935", Name: "삼성전자우", SecurityType: "STOCK", IsCommonShare: false, IsinCode: "KR7005931001"},
}

const a235DetailBody = `{"result":[` +
	`{"symbol":"005930","name":"삼성전자","englishName":"SamsungElec","isinCode":"KR7005930003","market":"KOSPI",` +
	`"securityType":"STOCK","isCommonShare":true,"status":"ACTIVE","currency":"KRW","sharesOutstanding":"5919637922"},` +
	`{"symbol":"AAPL","name":"애플","englishName":"APPLE INC","isinCode":"US0378331005","market":"NASDAQ",` +
	`"securityType":"STOCK","isCommonShare":true,"status":"ACTIVE","currency":"USD","sharesOutstanding":"14702703000.50"},` +
	`{"symbol":"005935","name":"삼성전자우","englishName":"SamsungElec(1P)","isinCode":"KR7005931001","market":"KOSPI",` +
	`"securityType":"STOCK","isCommonShare":false,"status":"DELISTED","currency":"KRW","sharesOutstanding":"815974664"},` +
	`{"symbol":"069500","name":"KODEX 200","englishName":"KODEX 200","isinCode":"KR7069500007","market":"KOSPI",` +
	`"securityType":"ETF","isCommonShare":true,"status":"SCHEDULED","currency":"KRW","sharesOutstanding":"184150000"}]}`

var a235DetailWant = []StockDetail{
	{Symbol: "005930", Name: "삼성전자", Market: "KOSPI", Currency: "KRW", Status: "ACTIVE", SecurityType: "STOCK",
		IsCommonShare: true, SharesOutstanding: "5919637922"},
	{Symbol: "AAPL", Name: "애플", Market: "NASDAQ", Currency: "USD", Status: "ACTIVE", SecurityType: "STOCK",
		IsCommonShare: true, SharesOutstanding: "14702703000.50"},
	{Symbol: "005935", Name: "삼성전자우", Market: "KOSPI", Currency: "KRW", Status: "DELISTED", SecurityType: "STOCK",
		IsCommonShare: false, SharesOutstanding: "815974664"},
	{Symbol: "069500", Name: "KODEX 200", Market: "KOSPI", Currency: "KRW", Status: "SCHEDULED", SecurityType: "ETF",
		IsCommonShare: true, SharesOutstanding: "184150000"},
}

func a235BoolPtr(b bool) *bool { return &b }

// 행 고정값의 성질 고정 — 공개 필드마다 서로 다른 값이 둘 이상이어야 값 단언이 상수 고정 · 뒤바뀜을 가름
// (Manager 변이 M11: 상세 행이 전부 isCommonShare=true 라 true 고정이 통과했음).
func TestA235FixturesVaryEveryField(t *testing.T) {
	for name, rows := range map[string]any{"listed": a235ListedWant, "detail": a235DetailWant} {
		rv := reflect.ValueOf(rows)
		ft := rv.Type().Elem()
		for f := 0; f < ft.NumField(); f++ {
			if ft.Field(f).Name == "SharesOutstandingMissing" {
				continue // 결측 표시의 두 값은 TestA235MissingSharesOutstandingIsMarkedNotZeroFilled 등이 따로 단언
			}
			distinct := map[any]bool{}
			for i := 0; i < rv.Len(); i++ {
				distinct[rv.Index(i).Field(f).Interface()] = true
			}
			if len(distinct) < 2 {
				t.Fatalf("%s fixture: field %s has a single value %v", name, ft.Field(f).Name, distinct)
			}
		}
	}
}

// 스펙 시나리오 「Listed stocks of one market」 — GET 하나, 질의 문자열 그대로, 행은 브로커 순서 · 원문 그대로.
func TestA235ListedStocksSendsOneGetAndReturnsRowsVerbatim(t *testing.T) {
	srv, seen := a235RecordingServer(t, http.StatusOK, a235ListedBody, false)
	rows, err := a235Client(t, srv).ListedStocks(context.Background(),
		ListedStocksQuery{Market: "KOSPI", SecurityType: "STOCK", CommonShare: a235BoolPtr(true)})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rows, a235ListedWant) {
		t.Fatalf("rows = %+v\nwant %+v", rows, a235ListedWant)
	}
	api := a235APIRequests(seen())
	wantReq := []a235Seen{{method: http.MethodGet, path: "/api/v1/stocks/all", query: "commonShare=true&market=KOSPI&securityType=STOCK"}}
	if !reflect.DeepEqual(api, wantReq) {
		t.Fatalf("api requests = %+v, want %+v", api, wantReq)
	}
}

// 빈 필터는 보내지 않음(브로커 기본값) · false 는 「우선주만」이라 보내야 함.
// 값은 브로커가 판정하므로 원문 그대로 — 소문자 market · STOCK 아닌 유형 · 둘째 status 로 변형 · 상수 고정을 가름(Manager 변이 M6 · M15).
func TestA235ListedStocksSendsOnlyTheFiltersThatAreSet(t *testing.T) {
	cases := []struct {
		q     ListedStocksQuery
		query string
	}{
		{ListedStocksQuery{Market: "KOSDAQ"}, "market=KOSDAQ"},
		{ListedStocksQuery{Market: "kospi"}, "market=kospi"},
		{ListedStocksQuery{Market: "Nasdaq", SecurityType: "ETF"}, "market=Nasdaq&securityType=ETF"},
		{ListedStocksQuery{Market: "NASDAQ", Status: "DELISTED"}, "market=NASDAQ&status=DELISTED"},
		{ListedStocksQuery{Market: "AMEX", Status: "SCHEDULED", SecurityType: "REIT"}, "market=AMEX&securityType=REIT&status=SCHEDULED"},
		{ListedStocksQuery{Market: "KOSPI", CommonShare: a235BoolPtr(false)}, "commonShare=false&market=KOSPI"},
	}
	for _, tc := range cases {
		srv, seen := a235RecordingServer(t, http.StatusOK, `{"result":[]}`, false)
		if _, err := a235Client(t, srv).ListedStocks(context.Background(), tc.q); err != nil {
			t.Fatalf("%+v: %v", tc.q, err)
		}
		api := a235APIRequests(seen())
		if len(api) != 1 || api[0].query != tc.query {
			t.Fatalf("%+v: api requests = %+v, want one with query %q", tc.q, api, tc.query)
		}
	}
}

// 스펙 시나리오 「Stock details carry shares outstanding verbatim」 — 발행주식수는 해석 없이 브로커 decimal 문자열 그대로.
func TestA235StockDetailsCarriesSharesOutstandingVerbatim(t *testing.T) {
	srv, seen := a235RecordingServer(t, http.StatusOK, a235DetailBody, false)
	rows, err := a235Client(t, srv).StockDetails(context.Background(), []string{"005930", "AAPL", "005935", "069500"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rows, a235DetailWant) {
		t.Fatalf("rows = %+v\nwant %+v", rows, a235DetailWant)
	}
	api := a235APIRequests(seen())
	wantReq := []a235Seen{{method: http.MethodGet, path: "/api/v1/stocks", query: "symbols=005930%2CAAPL%2C005935%2C069500"}}
	if !reflect.DeepEqual(api, wantReq) {
		t.Fatalf("api requests = %+v, want %+v", api, wantReq)
	}
}

// 스펙 시나리오 「A null result is not an empty list」 — `{"result":null}` 은 「브로커가 목록을 안 줬다」라 ErrServer 실패,
// `{"result":[]}` 은 「필터에 맞는 종목 0」이라 0행 · 오류 없음. 둘이 같은 모양이 되면 후보군이 조용히 빔(구현 리뷰 R3).
func TestA235NullResultFailsWhileAnEmptyListDoesNot(t *testing.T) {
	reads := []struct {
		name, path string
		call       func(*Client) (int, error)
	}{
		{"ListedStocks", "/api/v1/stocks/all", func(c *Client) (int, error) {
			rows, err := c.ListedStocks(context.Background(), ListedStocksQuery{Market: "KOSPI"})
			if rows == nil && err == nil {
				return -1, nil // 0행 성공은 nil 이 아닌 빈 슬라이스여야 함
			}
			return len(rows), err
		}},
		{"StockDetails", "/api/v1/stocks", func(c *Client) (int, error) {
			rows, err := c.StockDetails(context.Background(), []string{"005930"})
			if rows == nil && err == nil {
				return -1, nil
			}
			return len(rows), err
		}},
	}
	for _, rd := range reads {
		srv, _ := a235RecordingServer(t, http.StatusOK, `{"result":null}`, false)
		n, err := rd.call(a235Client(t, srv))
		if err == nil || !errors.Is(err, ErrServer) || n != 0 {
			t.Fatalf("%s null result: rows=%d err=%v, want no rows and an ErrServer error", rd.name, n, err)
		}
		if !strings.Contains(err.Error(), rd.path) || !strings.Contains(err.Error(), "result is null") {
			t.Fatalf("%s null result: err %q does not name the path and \"result is null\"", rd.name, err)
		}
		srv, _ = a235RecordingServer(t, http.StatusOK, `{"result":[]}`, false)
		if n, err := rd.call(a235Client(t, srv)); err != nil || n != 0 {
			t.Fatalf("%s empty list: rows=%d err=%v, want 0 rows (non-nil) and no error", rd.name, n, err)
		}
	}
}

// 스펙 시나리오 「Market is required」 · 「Symbol batch bounds」 — 요청 0회(토큰 교환도 0) 거절,
// 오류는 ErrServer · ErrAuth · ErrTransport 어느 것도 감싸지 않음(호출자의 인증 정지 · 재시도 분류 오작동 방지).
func TestA235InvalidInputIsRefusedBeforeAnyRequest(t *testing.T) {
	over := make([]string, 201)
	for i := range over {
		over[i] = "A" + strconv.Itoa(i)
	}
	cases := []struct {
		name string
		call func(*Client) error
	}{
		{"empty market", func(c *Client) error {
			_, err := c.ListedStocks(context.Background(), ListedStocksQuery{SecurityType: "STOCK"})
			return err
		}},
		{"zero symbols", func(c *Client) error { _, err := c.StockDetails(context.Background(), nil); return err }},
		{"201 symbols", func(c *Client) error { _, err := c.StockDetails(context.Background(), over); return err }},
		{"comma inside a symbol", func(c *Client) error {
			_, err := c.StockDetails(context.Background(), []string{"005930,AAPL"})
			return err
		}},
		{"empty symbol", func(c *Client) error {
			_, err := c.StockDetails(context.Background(), []string{"AAPL", ""})
			return err
		}},
		{"space", func(c *Client) error { _, err := c.StockDetails(context.Background(), []string{"AAPL "}); return err }},
		{"newline", func(c *Client) error { _, err := c.StockDetails(context.Background(), []string{"AAPL\n"}); return err }},
		{"non-ASCII", func(c *Client) error { _, err := c.StockDetails(context.Background(), []string{"삼성"}); return err }},
		{"query injection", func(c *Client) error {
			_, err := c.StockDetails(context.Background(), []string{"AAPL&x=1"})
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := a235RecordingServer(t, http.StatusOK, `{"result":[]}`, false)
			err := tc.call(a235Client(t, srv))
			if err == nil {
				t.Fatal("refusal returned no error")
			}
			if errors.Is(err, ErrServer) || errors.Is(err, ErrAuth) || errors.Is(err, ErrTransport) {
				t.Fatalf("pre-request refusal wraps a broker sentinel: %v", err)
			}
			if s := seen(); len(s) != 0 {
				t.Fatalf("refusal sent requests: %+v", s)
			}
		})
	}
}

// 200 은 상한 안 — 경계값은 거절하지 않고 GET 하나로 보냄. 「.」 「-」 섞인 종목(BRK.B · 대시)도 허용.
func TestA235TwoHundredSymbolsAreOneRequest(t *testing.T) {
	symbols := make([]string, 200)
	for i := range symbols {
		symbols[i] = "S" + strconv.Itoa(i)
	}
	symbols[0], symbols[1] = "BRK.B", "ABC-W"
	srv, seen := a235RecordingServer(t, http.StatusOK, `{"result":[]}`, false)
	if _, err := a235Client(t, srv).StockDetails(context.Background(), symbols); err != nil {
		t.Fatal(err)
	}
	api := a235APIRequests(seen())
	if len(api) != 1 || api[0].query != "symbols="+strings.ReplaceAll(strings.Join(symbols, ","), ",", "%2C") {
		t.Fatalf("api requests = %+v", api)
	}
}

// 스펙 시나리오 「A row without a required field」 — 뒤 행 하나의 키 없음 · null · (symbol) 빈 문자열이
// 읽기 전체를 ErrServer 로 실패시키고 행은 0개, 오류에 행 번호와 필드 이름이 나옴.
func TestA235ARowMissingARequiredFieldFailsTheWholeRead(t *testing.T) {
	listed := []string{"symbol", "name", "securityType", "isCommonShare", "isinCode"}
	// sharesOutstanding 은 묶음 실패가 아니라 행 단위 결측 표시(사람 결정 2026-12-07 넷째 답 1번) — 나머지 7 필드만 묶음 실패.
	detail := []string{"symbol", "name", "market", "currency", "status", "securityType", "isCommonShare"}
	type read struct {
		name   string
		body   string
		fields []string
		call   func(*Client) (int, error)
	}
	reads := []read{
		{"ListedStocks", a235ListedBody, listed, func(c *Client) (int, error) {
			rows, err := c.ListedStocks(context.Background(), ListedStocksQuery{Market: "KOSPI"})
			return len(rows), err
		}},
		{"StockDetails", a235DetailBody, detail, func(c *Client) (int, error) {
			rows, err := c.StockDetails(context.Background(), []string{"005930", "AAPL"})
			return len(rows), err
		}},
	}
	for _, rd := range reads {
		for _, field := range rd.fields {
			variants := map[string]func(map[string]any){
				"absent": func(m map[string]any) { delete(m, field) },
				"null":   func(m map[string]any) { m[field] = nil },
			}
			if field == "symbol" {
				variants["empty"] = func(m map[string]any) { m[field] = "" }
			}
			for vname, mutate := range variants {
				body := a235MutateLastRow(t, rd.body, mutate)
				srv, _ := a235RecordingServer(t, http.StatusOK, body, false)
				n, err := rd.call(a235Client(t, srv))
				if err == nil || n != 0 {
					t.Fatalf("%s %s %s: rows=%d err=%v, want no rows and an error", rd.name, field, vname, n, err)
				}
				if !errors.Is(err, ErrServer) {
					t.Fatalf("%s %s %s: err does not wrap ErrServer: %v", rd.name, field, vname, err)
				}
				lastRow := strconv.Itoa(strings.Count(rd.body, `"symbol"`) - 1)
				if !strings.Contains(err.Error(), strconv.Quote(field)) || !strings.Contains(err.Error(), "row "+lastRow) {
					t.Fatalf("%s %s %s: err %q does not name the field and row %s", rd.name, field, vname, err, lastRow)
				}
			}
		}
	}
}

// a235MutateLastRow 는 {"result":[...]} 본문의 마지막 행을 mutate 로 바꿔 다시 직렬화함.
func a235MutateLastRow(t *testing.T, body string, mutate func(map[string]any)) string {
	t.Helper()
	var env struct {
		Result []map[string]any `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		t.Fatal(err)
	}
	mutate(env.Result[len(env.Result)-1])
	out, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// 브로커 오류는 기존 분류(classifyStatus) 그대로 지나감 — 새 메서드가 다시 감싸거나 삼키지 않음.
func TestA235BrokerErrorsKeepTheirClassification(t *testing.T) {
	calls := []func(*Client) error{
		func(c *Client) error {
			_, err := c.ListedStocks(context.Background(), ListedStocksQuery{Market: "KOSPI"})
			return err
		},
		func(c *Client) error { _, err := c.StockDetails(context.Background(), []string{"005930"}); return err },
	}
	for i, call := range calls {
		srv, _ := a235RecordingServer(t, http.StatusInternalServerError, `{}`, false)
		if err := call(a235Client(t, srv)); !errors.Is(err, ErrServer) {
			t.Fatalf("call %d: 500 err = %v, want ErrServer", i, err)
		}
		srv, _ = a235RecordingServer(t, http.StatusBadRequest, `{"error":{"code":"invalid-request"}}`, false)
		var apiErr *APIError
		if err := call(a235Client(t, srv)); !errors.As(err, &apiErr) || apiErr.Code != http.StatusBadRequest {
			t.Fatalf("call %d: 400 err = %v, want *APIError 400", i, err)
		}
	}
}

// --- D3: 동결 스냅숏이 기대값 ---

// a235Snapshot 은 동결 스냅숏을 읽음 — 못 찾으면 skip 이 아니라 실패(계약 없이 통과하지 않게).
func a235Snapshot(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "migration", "openapi.latest.json"))
	if err != nil {
		t.Fatalf("frozen OpenAPI snapshot unreadable: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("frozen OpenAPI snapshot is not JSON: %v", err)
	}
	return doc
}

// a235Dig 는 JSON 트리를 키 순서대로 내려감 — 없는 키면 실패.
func a235Dig(t *testing.T, v any, keys ...string) any {
	t.Helper()
	for _, k := range keys {
		m, ok := v.(map[string]any)
		if !ok {
			t.Fatalf("snapshot: %q is not under an object", k)
		}
		if v, ok = m[k]; !ok {
			t.Fatalf("snapshot: key %q missing", k)
		}
	}
	return v
}

func a235StringSet(t *testing.T, v any) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, x := range v.([]any) {
		out[x.(string)] = true
	}
	return out
}

func a235SortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// a235LowerFirst 는 Go 필드 이름을 JSON 키로 바꿈(SharesOutstanding → sharesOutstanding).
func a235LowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }

// (i) 두 경로의 메서드는 get 뿐, (ii) 코드가 검사하는 required 집합 = ListedStock.required,
// (iii) StockDetail 이 싣는 wire 8 필드 ⊆ StockInfo.required 이고 코드가 sharesOutstanding 을 뺀 7 개를 묶음 실패로 검사함
//
//	(sharesOutstanding 은 행 단위 결측 표시 — SharesOutstandingMissing 은 wire 필드가 아님),
//
// (iv) 스냅숏 응답 예시가 실제 디코더를 통과하고 공개 필드가 예시 값과 같음.
// 「코드가 검사하는 집합」은 소스를 읽지 않고 행동으로 잼 — 예시 행에서 키 하나를 지워 읽기가 그 키 이름으로 실패하면 검사됨.
func TestA235SnapshotContractIsWhatTheCodeChecks(t *testing.T) {
	doc := a235Snapshot(t)
	type read struct {
		path, schema string
		carried      map[string]bool // 싣는 wire JSON 키
		call         func(c *Client, example []map[string]any) ([]any, error)
	}
	fieldKeys := func(v any) map[string]bool {
		out := map[string]bool{}
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			out[a235LowerFirst(rt.Field(i).Name)] = true
		}
		return out
	}
	// 상세는 공개 구조체에 wire 아닌 결측 표시가 있어 wire 구조체의 json 태그로 셈.
	wireKeys := func(v any) map[string]bool {
		out := map[string]bool{}
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			out[rt.Field(i).Tag.Get("json")] = true
		}
		return out
	}
	reads := []read{
		{"/api/v1/stocks/all", "ListedStock", fieldKeys(ListedStock{}), func(c *Client, _ []map[string]any) ([]any, error) {
			rows, err := c.ListedStocks(context.Background(), ListedStocksQuery{Market: "KOSPI"})
			out := make([]any, len(rows))
			for i := range rows {
				out[i] = rows[i]
			}
			return out, err
		}},
		{"/api/v1/stocks", "StockInfo", wireKeys(apiStockDetail{}), func(c *Client, example []map[string]any) ([]any, error) {
			symbols := make([]string, len(example))
			for i, row := range example {
				symbols[i] = row["symbol"].(string)
			}
			rows, err := c.StockDetails(context.Background(), symbols)
			out := make([]any, len(rows))
			for i := range rows {
				out[i] = rows[i]
			}
			return out, err
		}},
	}
	for _, rd := range reads {
		// (i) 경로의 HTTP 메서드는 get 하나.
		ops := a235Dig(t, doc, "paths", rd.path).(map[string]any)
		if len(ops) != 1 || ops["get"] == nil {
			t.Fatalf("%s: snapshot methods = %v, want get only", rd.path, a235SortedKeys(func() map[string]bool {
				m := map[string]bool{}
				for k := range ops {
					m[k] = true
				}
				return m
			}()))
		}
		required := a235StringSet(t, a235Dig(t, doc, "components", "schemas", rd.schema, "required"))
		for k := range rd.carried {
			if !required[k] {
				t.Fatalf("%s: carried field %q is not required in %s (required %v)", rd.path, k, rd.schema, a235SortedKeys(required))
			}
		}
		examples := a235Dig(t, ops["get"], "responses", "200", "content", "application/json", "examples").(map[string]any)
		if len(examples) == 0 {
			t.Fatalf("%s: snapshot has no 200 examples", rd.path)
		}
		for name, ex := range examples {
			value := a235Dig(t, ex, "value")
			raw, _ := json.Marshal(value)
			var env struct {
				Result []map[string]any `json:"result"`
			}
			if err := json.Unmarshal(raw, &env); err != nil || len(env.Result) == 0 {
				t.Fatalf("%s example %s: no result rows (%v)", rd.path, name, err)
			}
			// (iv) 예시 그대로 디코드 · 공개 필드 = 예시 값.
			srv, _ := a235RecordingServer(t, http.StatusOK, string(raw), false)
			rows, err := rd.call(a235Client(t, srv), env.Result)
			if err != nil {
				t.Fatalf("%s example %s: decode failed: %v", rd.path, name, err)
			}
			if len(rows) != len(env.Result) {
				t.Fatalf("%s example %s: %d rows, want %d", rd.path, name, len(rows), len(env.Result))
			}
			for i, row := range rows {
				rv := reflect.ValueOf(row)
				for f := 0; f < rv.NumField(); f++ {
					key := a235LowerFirst(rv.Type().Field(f).Name)
					want := env.Result[i][key]
					if key == "sharesOutstandingMissing" {
						want = false // 스냅숏 예시는 전부 양의 decimal
					}
					if got := rv.Field(f).Interface(); got != want {
						t.Fatalf("%s example %s row %d %s = %#v, want %#v", rd.path, name, i, key, got, want)
					}
				}
			}
			// (ii) · (iii) 예시 행의 키를 하나씩 지워 코드가 검사하는 집합을 잼.
			checked := map[string]bool{}
			for key := range env.Result[len(env.Result)-1] {
				body := a235MutateLastRow(t, string(raw), func(m map[string]any) { delete(m, key) })
				srv, _ := a235RecordingServer(t, http.StatusOK, body, false)
				if _, err := rd.call(a235Client(t, srv), env.Result); err != nil && strings.Contains(err.Error(), strconv.Quote(key)) {
					checked[key] = true
				}
			}
			// (iii) 상세의 묶음 실패 검사 집합 = wire 8 필드 − sharesOutstanding(행 단위 결측 표시).
			want := map[string]bool{}
			for k := range rd.carried {
				if k != "sharesOutstanding" {
					want[k] = true
				}
			}
			if rd.schema == "ListedStock" {
				want = required // (ii) 목록은 required 전부가 검사 집합
			}
			if !reflect.DeepEqual(checked, want) {
				t.Fatalf("%s example %s: code checks %v, want %v", rd.path, name, a235SortedKeys(checked), a235SortedKeys(want))
			}
		}
	}
}

// a235DetailBodyWithShares 는 sharesOutstanding 원문 모양(value · absent=키 없음 · null)마다 상세 행 하나를 만든 응답 본문임.
// 다른 필드는 행마다 다르게 둬 결측 행이 이웃 행을 건드리지 않음을 함께 잼.
type a235Shares struct {
	raw  string
	kind string // "value" · "absent" · "null"
}

func a235DetailBodyWithShares(t *testing.T, shares []a235Shares) (string, []string) {
	t.Helper()
	var rows []map[string]any
	var symbols []string
	for i, sh := range shares {
		sym := fmt.Sprintf("S%03d", i)
		row := map[string]any{
			"symbol": sym, "name": "종목" + sym, "englishName": "E" + sym, "isinCode": "KR" + sym, "market": []string{"KOSPI", "NASDAQ"}[i%2],
			"securityType": []string{"STOCK", "ETF"}[i%2], "isCommonShare": i%3 != 0, "status": []string{"ACTIVE", "SCHEDULED"}[i%2],
			"currency": []string{"KRW", "USD"}[i%2],
		}
		switch sh.kind {
		case "value":
			row["sharesOutstanding"] = sh.raw
		case "null":
			row["sharesOutstanding"] = nil
		}
		rows = append(rows, row)
		symbols = append(symbols, sym)
	}
	out, err := json.Marshal(map[string]any{"result": rows})
	if err != nil {
		t.Fatal(err)
	}
	return string(out), symbols
}

// a235WantDetail 은 a235DetailBodyWithShares 가 만든 i 번째 행의 기대값임(결측 판정은 인자로 받음).
func a235WantDetail(i int, text string, missing bool) StockDetail {
	sym := fmt.Sprintf("S%03d", i)
	return StockDetail{
		Symbol: sym, Name: "종목" + sym, Market: []string{"KOSPI", "NASDAQ"}[i%2], Currency: []string{"KRW", "USD"}[i%2],
		Status: []string{"ACTIVE", "SCHEDULED"}[i%2], SecurityType: []string{"STOCK", "ETF"}[i%2], IsCommonShare: i%3 != 0,
		SharesOutstanding: text, SharesOutstandingMissing: missing,
	}
}

// 스펙 시나리오 「Missing or zero shares outstanding is marked, not zero-filled」 — 값 · 키 없음 · null · "0" 네 행이 전부 돌아오고,
// 첫 행만 결측 아님, 값 없는 행은 빈 원문, "0" 행은 원문 "0" 그대로 결측, 어느 행도 읽는 쪽이 지어낸 글이 없음.
// 같은 묶음의 다른 행 필드는 그대로(결측이 묶음을 실패시키거나 이웃 행을 바꾸지 않음).
func TestA235MissingSharesOutstandingIsMarkedNotZeroFilled(t *testing.T) {
	body, symbols := a235DetailBodyWithShares(t, []a235Shares{
		{"5969782550", "value"}, {"", "absent"}, {"", "null"}, {"0", "value"},
	})
	srv, _ := a235RecordingServer(t, http.StatusOK, body, false)
	rows, err := a235Client(t, srv).StockDetails(context.Background(), symbols)
	if err != nil {
		t.Fatalf("a missing shares outstanding failed the batch: %v", err)
	}
	want := []StockDetail{
		a235WantDetail(0, "5969782550", false),
		a235WantDetail(1, "", true),
		a235WantDetail(2, "", true),
		a235WantDetail(3, "0", true),
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %+v\nwant %+v", rows, want)
	}
}

// 스펙 시나리오 「Only a positive decimal counts as a value」 — tasks 2.4 의 표 전체. 결측 행도 원문 그대로 돌아옴.
func TestA235OnlyAPositiveDecimalCountsAsSharesOutstanding(t *testing.T) {
	cases := []struct {
		raw     string
		missing bool
	}{
		{"", true}, {"0", true}, {"0.0", true}, {"000", true}, {"-5", true}, {"1e5", true}, {" 5", true}, {"5 ", true}, {"abc", true},
		{"+5", true}, {"1,000", true}, {".5", true}, {"5.", true},
		{"1", false}, {"5969782550", false}, {"0.5", false}, {"10", false}, {"000123", false},
	}
	shares := make([]a235Shares, len(cases))
	want := make([]StockDetail, len(cases))
	for i, tc := range cases {
		shares[i] = a235Shares{tc.raw, "value"}
		want[i] = a235WantDetail(i, tc.raw, tc.missing)
	}
	body, symbols := a235DetailBodyWithShares(t, shares)
	srv, _ := a235RecordingServer(t, http.StatusOK, body, false)
	rows, err := a235Client(t, srv).StockDetails(context.Background(), symbols)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d", len(rows), len(want))
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Fatalf("sharesOutstanding %q: got %+v, want %+v", cases[i].raw, rows[i], want[i])
		}
	}
}
