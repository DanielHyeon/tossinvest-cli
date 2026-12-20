package main

// universe.go 는 후보군(design D3 · D12)을 공식 API 로 짬: ListedStocks(시장 목록, 보통주 STOCK) → StockDetails(200 종목씩, 발행주식수)
// → Prices(200 종목씩, 순위용 현재가) → 발행주식수 × 현재가 내림차순 → KR 상위 200 · US 상위 500.
// 무엇을 안 하나: 결측을 0 으로 채우기(발행주식수 결측은 후보군에서 빼고 shares_missing 에, 응답에 행이 없거나 값이 깨진 종목은 순위에서
// 빼고 확인 불가 목록에 — 목록 · 묶음 호출 자체가 실패하면 후보군 전체 확인 불가), 응답 행을 위치로 맞추기(응답 순서 ≠ 요청 순서 — a235 실측), 후보의 market_cap 을 이 순위 값으로 쓰기
// (순위 값은 float 현재가라 순위 경계만 좌우함 — 후보의 market_cap 은 D 일 종가 × 발행주식수로 다시 계산, universeMarketCap).

import (
	"context"
	"math/big"
	"regexp"
	"sort"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

const (
	// universeBatch 는 StockDetails · Prices 한 번의 종목 수 상한(공식 계약 「최대 200건」 — listed_stocks_reads.go · market_reads.go).
	universeBatch = 200

	universeStatusOK          = "ok"
	universeStatusUnconfirmed = "unconfirmed" // 확인 불가 — 종목 목록을 못 받음(후보 0)
)

// universeTop 은 시장별 후보군 크기임(proposal 결정 1 · 10 — KR KOSPI 시총 상위 200, US 시총 상위 500).
var universeTop = map[Market]int{MarketKR: 200, MarketUS: 500}

// universeListings 는 시장별로 읽는 종목 목록임(design D3 — KR KOSPI, US NYSE · NASDAQ).
var universeListings = map[Market][]string{MarketKR: {"KOSPI"}, MarketUS: {"NYSE", "NASDAQ"}}

// universeReasonEmptyListing 은 종목 목록 하나가 0행일 때의 후보군 확인 불가 사유임(<목록>:empty_listing).
const universeReasonEmptyListing = "empty_listing"

// universeSymbolPattern 은 StockDetails 가 받는 종목 글자임(a235 stockDetailSymbolPattern 과 같은 계약 문자열).
// 밖의 종목 하나가 200 종목 묶음 전체를 요청 전 거절로 만들지 않게 미리 골라 확인 불가로 둠.
var universeSymbolPattern = regexp.MustCompile(`^[A-Za-z0-9.\-]+$`)

// officialCall 은 어댑터의 상한 · 인증 걸쇠 · 시도 계수 · 오류 분류를 읽기 메서드 하나에 씌움(Minute · Daily · Calendar 와 같은 규칙).
// 오류(error)는 취소된 ctx 뿐 — 그 밖 실패는 상태 · 사유로 돌려줌.
func officialCall[T any](ctx context.Context, a *officialAdapter, call func(context.Context) (T, error)) (T, string, string, error) {
	var zero T
	if st, reason := a.blocked(); st != "" {
		if err := ctx.Err(); err != nil {
			return zero, "", "", err
		}
		return zero, st, reason, nil
	}
	out, err := call(a.observe(ctx, nil))
	if cerr := ctx.Err(); cerr != nil {
		return zero, "", "", cerr
	}
	if err != nil {
		st, reason := a.errorOutcome(err)
		return zero, st, reason, nil
	}
	return out, officialStatusOK, "", nil
}

// buildUniverse 는 시장 m 의 후보군을 새로 짬. 두 번째 값은 발행주식수 결측 종목(정렬, 0건이면 빈 목록)임.
// 종목 목록 하나라도 못 받으면 후보군 전체가 확인 불가(일부 시장 목록만으로 순위를 매기면 상위 N 이 조용히 바뀜).
func (a *officialAdapter) buildUniverse(ctx context.Context, m Market, day string) (UniverseRecord, []string, error) {
	rec := UniverseRecord{Status: universeStatusOK, Built: day, Basis: universeBasis,
		Members: []UniverseMember{}, DetailsUnconfirmed: []string{}, PriceUnconfirmed: []string{}}
	missing := []string{}
	// fail 은 후보군 전체를 확인 불가로 냄. 결측 목록은 nil — 상세를 다 받지 못했으니 「0건 기록」이 아니라 「기록 없음」(리포트가 둘을 가름).
	fail := func(reason string) (UniverseRecord, []string, error) {
		return UniverseRecord{Status: universeStatusUnconfirmed, Reason: reason, Built: day, Basis: universeBasis,
			Members: []UniverseMember{}, DetailsUnconfirmed: []string{}, PriceUnconfirmed: []string{}}, nil, nil
	}
	common := true
	seen := map[string]bool{}
	var syms []string
	for _, listing := range universeListings[m] {
		q := official.ListedStocksQuery{Market: listing, SecurityType: "STOCK", CommonShare: &common}
		rows, st, reason, err := officialCall(ctx, a, func(ctx context.Context) ([]official.ListedStock, error) { return a.r.ListedStocks(ctx, q) })
		if err != nil {
			return UniverseRecord{}, nil, err
		}
		if st != officialStatusOK {
			return fail(listing + ":" + reason)
		}
		if len(rows) == 0 {
			// 빈 배열(0행): 그 시장 목록이 정말 비었는지 브로커가 덜 준 것인지 가를 수 없음 — 남은 목록만으로 순위를 매기지 않음(리뷰 A④, 사람 결정 2026-12-21).
			// null 은 공식 클라이언트가 먼저 거절함(listed_stocks_reads.go).
			return fail(listing + ":" + universeReasonEmptyListing)
		}
		for _, row := range rows {
			if seen[row.Symbol] {
				// 같은 종목이 두 목록(또는 한 목록에 두 번)에 있으면 어느 행이 맞는지 고르지 않음.
				return fail(listing + ":duplicate_symbol")
			}
			seen[row.Symbol] = true
			syms = append(syms, row.Symbol)
		}
	}
	rec.Listed = len(syms)
	sort.Strings(syms)

	// 발행주식수 — 행은 Symbol 키로 맞춤. 요청 안 한 종목의 행은 버리고, 같은 종목 행이 둘 이상이면 고르지 않고 확인 불가.
	shares := map[string]*big.Rat{}
	raw := map[string]string{}
	for _, batch := range universeChunks(syms) {
		var ask []string
		for _, s := range batch {
			if universeSymbolPattern.MatchString(s) {
				ask = append(ask, s)
			} else {
				rec.DetailsUnconfirmed = append(rec.DetailsUnconfirmed, s)
			}
		}
		if len(ask) == 0 {
			continue
		}
		rows, st, reason, err := officialCall(ctx, a, func(ctx context.Context) ([]official.StockDetail, error) { return a.r.StockDetails(ctx, ask) })
		if err != nil {
			return UniverseRecord{}, nil, err
		}
		if st != officialStatusOK {
			// 묶음 하나(최대 200 종목)를 빼고 순위를 매기면 상위 N 이 조용히 바뀜 — 목록 실패와 같은 규칙으로 전체 확인 불가.
			return fail("stock_details:" + reason)
		}
		byKey := map[string][]official.StockDetail{}
		for _, row := range rows {
			byKey[row.Symbol] = append(byKey[row.Symbol], row)
		}
		for _, s := range ask {
			rs := byKey[s]
			switch {
			case len(rs) != 1:
				rec.DetailsUnconfirmed = append(rec.DetailsUnconfirmed, s)
			case rs[0].SharesOutstandingMissing:
				missing = append(missing, s)
			default:
				v, err := parseDecimal("shares outstanding", rs[0].SharesOutstanding)
				if err != nil {
					// 방어용, 도달 경로 없음 — a235 가 결측 아님을 같은 10진 문법(양수)으로 판정한 값만 여기 옴.
					rec.DetailsUnconfirmed = append(rec.DetailsUnconfirmed, s)
					continue
				}
				shares[s], raw[s] = v, rs[0].SharesOutstanding
			}
		}
	}

	// 순위용 현재가 — 행은 Symbol 키로 맞춤. 못 받음 · 행 없음 · 둘 이상 · 0 이하 값은 순위에서 빼고 확인 불가(0 으로 채우지 않음).
	priced := make([]string, 0, len(shares))
	for s := range shares {
		priced = append(priced, s)
	}
	sort.Strings(priced)
	type ranked struct {
		sym string
		cap *big.Rat
	}
	var rank []ranked
	for _, batch := range universeChunks(priced) {
		quotes, st, reason, err := officialCall(ctx, a, func(ctx context.Context) ([]domain.Quote, error) { return a.r.Prices(ctx, batch) })
		if err != nil {
			return UniverseRecord{}, nil, err
		}
		if st != officialStatusOK {
			return fail("prices:" + reason) // 상세 묶음 실패와 같은 이유
		}
		byKey := map[string][]float64{}
		for _, q := range quotes {
			byKey[q.Symbol] = append(byKey[q.Symbol], q.Last)
		}
		for _, s := range batch {
			ls := byKey[s]
			// float 현재가를 정확한 유리수로 옮김(반올림 없음). NaN · 무한대는 SetFloat64 가 nil.
			var last *big.Rat
			if len(ls) == 1 {
				last = new(big.Rat).SetFloat64(ls[0])
			}
			if last == nil || last.Sign() <= 0 {
				rec.PriceUnconfirmed = append(rec.PriceUnconfirmed, s)
				continue
			}
			rank = append(rank, ranked{sym: s, cap: new(big.Rat).Mul(shares[s], last)})
		}
	}
	sort.Slice(rank, func(i, j int) bool {
		if c := rank[i].cap.Cmp(rank[j].cap); c != 0 {
			return c > 0
		}
		return rank[i].sym < rank[j].sym
	})
	if n := universeTop[m]; len(rank) > n {
		rank = rank[:n]
	}
	for _, r := range rank {
		rec.Members = append(rec.Members, UniverseMember{Symbol: r.sym, SharesOutstanding: raw[r.sym]})
	}
	sort.Strings(rec.DetailsUnconfirmed)
	sort.Strings(rec.PriceUnconfirmed)
	sort.Strings(missing)
	return rec, missing, nil
}

// universeChunks 는 종목을 universeBatch 개씩 자름.
func universeChunks(syms []string) [][]string {
	var out [][]string
	for len(syms) > 0 {
		n := min(universeBatch, len(syms))
		out = append(out, syms[:n])
		syms = syms[n:]
	}
	return out
}

// universeMarketCap 은 후보의 market_cap = D 일 종가 × 발행주식수를 정확한 10진 문자열로 냄(float 계산 없음).
// 두 10진 수의 곱은 소수 자릿수가 두 자릿수의 합이라 그 자릿수로 쓰면 반올림이 없음.
func universeMarketCap(closePrice, shares string) (string, error) {
	c, err := parsePrice("market cap close", closePrice)
	if err != nil {
		return "", err
	}
	s, err := parseDecimal("shares outstanding", shares)
	if err != nil {
		return "", err
	}
	digits := func(v string) int {
		if _, frac, ok := strings.Cut(v, "."); ok {
			return len(frac)
		}
		return 0
	}
	return new(big.Rat).Mul(c, s).FloatString(digits(closePrice) + digits(shares)), nil
}
