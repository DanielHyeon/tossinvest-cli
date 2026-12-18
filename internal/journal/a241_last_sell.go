package journal

// a241_last_sell.go — 콘솔 「사기 전 확인」(change a241 L1b)이 읽는 「최근 매도 1건」.
//
// 읽기 전용 경로(*ReadOnly — mode=ro · query_only 연결)의 SELECT 하나뿐임. 쓰기 · 마이그레이션 · 새 메서드 없음:
// *ReadOnly 의 메서드 집합(readonly_test.go 의 허용 목록)을 늘리지 않으려고 패키지 함수로 둠.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// LastSell 은 한 종목의 가장 최근 매도 주문 한 건의 체결 요약임.
type LastSell struct {
	// OrderID 는 브로커 주문 번호임.
	OrderID string
	// AveragePrice 는 그 주문의 마지막 체결 사건이 적은 누적 평균 체결가 원문(십진 문자열)임.
	AveragePrice string
	// CommittedAt 은 장부가 그 체결을 기록한 시각(UTC)임.
	CommittedAt time.Time
}

// LastSellSince 는 since 이후(같은 순간 포함) 장부에 기록된 market · symbol 의 매도 체결 중 가장 최근 것 하나를 읽음.
//
// 같은 주문의 체결 사건이 여럿이면 마지막 사건의 평균가가 그 주문 전체의 평균가임(fills.go — 평균가는 누적이 아니라 교체).
// 평균가가 빈 사건은 건너뜀(값을 모르는 체결로 가격 비교를 하지 않음). 없으면 found=false.
// committed_at 은 nowString 이 쓰는 RFC3339 UTC 문자열이라 문자열 비교가 시각 비교와 같음.
func LastSellSince(ctx context.Context, ro *ReadOnly, market, symbol string, since time.Time) (LastSell, bool, error) {
	if ro == nil || ro.db == nil {
		return LastSell{}, false, fmt.Errorf("%w: no read-only journal", ErrInvalidRequest)
	}
	var (
		out       LastSell
		committed string
	)
	err := ro.db.QueryRowContext(ctx, allFillEventsCTE+`
		SELECT order_id, average_price, committed_at
		  FROM all_fill_events
		 WHERE UPPER(TRIM(side)) = 'SELL'
		   AND LOWER(TRIM(market)) = ? AND UPPER(TRIM(symbol)) = ?
		   AND TRIM(average_price) <> ''
		   AND committed_at >= ?
		 ORDER BY committed_at DESC, id DESC
		 LIMIT 1`,
		normaliseMarket(market), normaliseSymbol(symbol), since.UTC().Format(time.RFC3339),
	).Scan(&out.OrderID, &out.AveragePrice, &committed)
	if errors.Is(err, sql.ErrNoRows) {
		return LastSell{}, false, nil
	}
	if err != nil {
		return LastSell{}, false, fmt.Errorf("journal: reading the last sell of %s %s: %w", market, symbol, err)
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(committed))
	if err != nil {
		return LastSell{}, false, fmt.Errorf("journal: the last sell of %s %s has an unreadable time %q: %w", market, symbol, committed, err)
	}
	out.AveragePrice = strings.TrimSpace(out.AveragePrice)
	out.CommittedAt = at.UTC()
	return out, true, nil
}
