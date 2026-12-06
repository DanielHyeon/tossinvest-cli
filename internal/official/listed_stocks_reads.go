package official

// a235 — 종목 목록 · 종목 상세(발행주식수) 읽기 전용 메서드.
// 두 메서드는 c.get 한 번만 부름: 주문 · 계좌 · 토큰 외 상태 쓰기 경로에 닿지 않음을
// a235_listed_stocks_read_only_test.go 가 AST(import · 수신자 사용 · 파일 밖 이름)와 요청 기록으로 고정함.
// 기존 Stocks 는 domain.Quote 출력 계약(a163 · a169)이 걸려 있어 넓히지 않고 따로 둠.

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	listedStocksPath = "/api/v1/stocks/all"
	stockDetailsPath = "/api/v1/stocks"
	// 공식 계약 「콤마로 구분하여 최대 200건」.
	stockDetailsMaxSymbols = 200
)

// stockDetailSymbolPattern 은 종목 하나의 허용 글자임 — 계약 pattern 에서 구분자 콤마만 뺌.
// 콤마가 든 종목은 묶음의 뜻을 바꾸므로 요청 전에 거절함.
var stockDetailSymbolPattern = regexp.MustCompile(`^[A-Za-z0-9.\-]+$`)

// sharesOutstandingPattern 은 발행주식수 값의 모양임 — 부호 · 지수 · 공백 · 콤마 없는 decimal 만.
var sharesOutstandingPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// ListedStocksQuery 는 종목 목록 질의임. 빈 값 · nil 필터는 보내지 않아 브로커 기본값을 따름.
type ListedStocksQuery struct {
	Market       string // 필수. 값의 옳고 그름은 브로커가 판정(400)
	Status       string // 빈 값이면 보내지 않음 → 브로커 기본(ACTIVE)
	SecurityType string // 빈 값이면 보내지 않음 → 전체 유형
	CommonShare  *bool  // nil 이면 보내지 않음 → 보통주 · 우선주 전체
}

// ListedStock 은 /api/v1/stocks/all 의 행(ListedStock) 원문임 — 시장 · 발행주식수는 계약에 없음.
type ListedStock struct {
	Symbol, Name, SecurityType string
	IsCommonShare              bool
	IsinCode                   string
}

// StockDetail 은 /api/v1/stocks 의 행(StockInfo) 중 후보군 구성에 쓰는 필드 원문임.
type StockDetail struct {
	Symbol, Name, Market, Currency, Status, SecurityType string
	IsCommonShare                                        bool
	SharesOutstanding                                    string // 브로커 decimal 문자열 원문(키 없음 · null 이면 "") — 해석은 읽는 쪽
	// SharesOutstandingMissing 은 양의 decimal 이 아닌 발행주식수(키 없음 · null · 0 · 형식 밖) 표시임 — 0 으로 채우지 않음.
	SharesOutstandingMissing bool
}

// apiListedStock · apiStockDetail 은 wire 행임. 포인터로 받아 키 없음 · null 을 기본값(false · "")과 가름 —
// isCommonShare 가 빠진 행이 「우선주」로 읽혀 후보군에서 말없이 빠지는 것을 막기 위함.
type apiListedStock struct {
	Symbol        *string `json:"symbol"`
	Name          *string `json:"name"`
	SecurityType  *string `json:"securityType"`
	IsCommonShare *bool   `json:"isCommonShare"`
	IsinCode      *string `json:"isinCode"`
}

type apiStockDetail struct {
	Symbol            *string `json:"symbol"`
	Name              *string `json:"name"`
	Market            *string `json:"market"`
	Currency          *string `json:"currency"`
	Status            *string `json:"status"`
	SecurityType      *string `json:"securityType"`
	IsCommonShare     *bool   `json:"isCommonShare"`
	SharesOutstanding *string `json:"sharesOutstanding"`
}

// ListedStocks 는 시장 하나의 종목 목록을 브로커 순서 그대로 돌려줌(GET /api/v1/stocks/all, 페이지네이션 없음).
// 빈 Market 은 요청 전 거절. required 필드가 빠진 행이 하나라도 있으면 행 없이 ErrServer 를 감싼 오류.
func (c *Client) ListedStocks(ctx context.Context, q ListedStocksQuery) ([]ListedStock, error) {
	// 요청 전 거절 오류는 브로커 sentinel 을 감싸지 않음 — 호출자의 인증 정지 · 재시도 분류 오작동 방지.
	if q.Market == "" {
		return nil, fmt.Errorf("official: listed stocks: market is required")
	}
	v := url.Values{}
	v.Set("market", q.Market)
	if q.Status != "" {
		v.Set("status", q.Status)
	}
	if q.SecurityType != "" {
		v.Set("securityType", q.SecurityType)
	}
	if q.CommonShare != nil {
		v.Set("commonShare", strconv.FormatBool(*q.CommonShare))
	}
	var raw []apiListedStock
	if err := c.get(ctx, listedStocksPath, v, &raw); err != nil {
		return nil, err
	}
	// 계약은 배열 — null 을 0행으로 받으면 「목록이 비었다」와 「브로커가 목록을 안 줬다」가 같아짐. 빈 배열 [] 은 nil 이 아님.
	if raw == nil {
		return nil, nullResultError(listedStocksPath)
	}
	out := make([]ListedStock, 0, len(raw))
	for i, r := range raw {
		// required 5 전부 검사, symbol 은 빈 문자열도 위반.
		missing := ""
		switch {
		case r.Symbol == nil || *r.Symbol == "":
			missing = "symbol"
		case r.Name == nil:
			missing = "name"
		case r.SecurityType == nil:
			missing = "securityType"
		case r.IsCommonShare == nil:
			missing = "isCommonShare"
		case r.IsinCode == nil:
			missing = "isinCode"
		}
		if missing != "" {
			return nil, requiredFieldError(listedStocksPath, i, missing)
		}
		out = append(out, ListedStock{
			Symbol: *r.Symbol, Name: *r.Name, SecurityType: *r.SecurityType,
			IsCommonShare: *r.IsCommonShare, IsinCode: *r.IsinCode,
		})
	}
	return out, nil
}

// StockDetails 는 종목 1~200 개의 상세를 브로커 순서 그대로 돌려줌(GET /api/v1/stocks).
// 행 수 · 순서 · 요청 종목과의 대응은 검사하지 않음 — 모르는 종목의 응답 계약을 안 쟀음(design D1).
func (c *Client) StockDetails(ctx context.Context, symbols []string) ([]StockDetail, error) {
	if len(symbols) == 0 || len(symbols) > stockDetailsMaxSymbols {
		return nil, fmt.Errorf("official: stock details: %d symbols, want 1..%d", len(symbols), stockDetailsMaxSymbols)
	}
	for _, s := range symbols {
		if !stockDetailSymbolPattern.MatchString(s) {
			return nil, fmt.Errorf("official: stock details: symbol %q is outside [A-Za-z0-9.-]+", s)
		}
	}
	v := url.Values{}
	v.Set("symbols", strings.Join(symbols, ","))
	var raw []apiStockDetail
	if err := c.get(ctx, stockDetailsPath, v, &raw); err != nil {
		return nil, err
	}
	// 계약은 배열 — null 을 0행으로 받으면 「목록이 비었다」와 「브로커가 목록을 안 줬다」가 같아짐. 빈 배열 [] 은 nil 이 아님.
	if raw == nil {
		return nil, nullResultError(stockDetailsPath)
	}
	out := make([]StockDetail, 0, len(raw))
	for i, r := range raw {
		// sharesOutstanding 을 뺀 7 필드는 StockInfo.required — 하나라도 없으면 묶음 전체 실패.
		// sharesOutstanding 은 행 단위 결측 표시(아래) — 한 종목의 값 결측이 묶음 전체를 버리지 않게.
		missing := ""
		switch {
		case r.Symbol == nil || *r.Symbol == "":
			missing = "symbol"
		case r.Name == nil:
			missing = "name"
		case r.Market == nil:
			missing = "market"
		case r.Currency == nil:
			missing = "currency"
		case r.Status == nil:
			missing = "status"
		case r.SecurityType == nil:
			missing = "securityType"
		case r.IsCommonShare == nil:
			missing = "isCommonShare"
		}
		if missing != "" {
			return nil, requiredFieldError(stockDetailsPath, i, missing)
		}
		// 원문은 그대로 — 키 없음 · null 만 "" 이고 "0" 같은 원문을 지우거나 지어내지 않음.
		shares := ""
		if r.SharesOutstanding != nil {
			shares = *r.SharesOutstanding
		}
		out = append(out, StockDetail{
			Symbol: *r.Symbol, Name: *r.Name, Market: *r.Market, Currency: *r.Currency, Status: *r.Status,
			SecurityType: *r.SecurityType, IsCommonShare: *r.IsCommonShare, SharesOutstanding: shares,
			SharesOutstandingMissing: sharesOutstandingMissing(r.SharesOutstanding),
		})
	}
	return out, nil
}

// sharesOutstandingMissing 은 발행주식수 결측 판정의 유일한 자리임.
// 값 = 형식(sharesOutstandingPattern) 안이고 1~9 숫자가 하나 이상(양수) — 그 밖(키 없음 · null · 0 · 0.0 · 음수 · 지수 등)은 결측.
func sharesOutstandingMissing(raw *string) bool {
	return raw == nil || !sharesOutstandingPattern.MatchString(*raw) || !strings.ContainsAny(*raw, "123456789")
}

// nullResultError 는 {"result":null} 응답을 ErrServer 로 분류함.
func nullResultError(path string) error {
	return fmt.Errorf("%w: GET %s: result is null", ErrServer, path)
}

// requiredFieldError 는 응답 계약 위반을 ErrServer 로 분류함 — 행 번호 · 필드 이름을 실어 어느 행이 깼는지 남김.
func requiredFieldError(path string, row int, field string) error {
	return fmt.Errorf("%w: GET %s row %d: required field %q is missing or null", ErrServer, path, row, field)
}
