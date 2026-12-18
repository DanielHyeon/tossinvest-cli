package journal

// a241 L1b — 「최근 매도 1건」 읽기 시험. 값은 전부 지어낸 것(실제 종목 · 금액 아님), 장부는 임시 폴더.

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// a241SeedFills 는 장부를 만들고 체결 사건 행을 직접 넣음 — 이 시험은 읽기 쿼리만 잼.
func a241SeedFills(t *testing.T, rows string) *ReadOnly {
	t.Helper()
	path := filepath.Join(t.TempDir(), "journal.db")
	j := openTestJournalAt(t, path)
	if rows != "" {
		if _, err := j.db.ExecContext(context.Background(), `INSERT INTO fill_events
			(order_id, account_ref, symbol, market, trading_day, side,
			 delta_quantity, cumulative_quantity, average_price, broker_visible_at, committed_at) VALUES `+rows); err != nil {
			t.Fatalf("seeding fills: %v", err)
		}
	}
	return openTestReadOnly(t, path)
}

func TestA241LastSellIsTheNewestSellFillOfThatSymbolAndMarket(t *testing.T) {
	ro := a241SeedFills(t, `
		('o-old','acct','999999','kr','2026-12-01','SELL','5','5','9800','', '2026-12-01T01:00:00Z'),
		('o-new','acct','999999','kr','2026-12-14','SELL','3','3','10050','','2026-12-14T02:00:00Z'),
		('o-new','acct','999999','kr','2026-12-14','SELL','2','5','10100','','2026-12-14T02:00:05Z'),
		('o-buy','acct','999999','kr','2026-12-15','BUY','5','5','10200','', '2026-12-15T01:00:00Z'),
		('o-us','acct','999999','us','2026-12-16','SELL','1','1','12.5','',  '2026-12-16T15:00:00Z'),
		('o-oth','acct','888888','kr','2026-12-17','SELL','1','1','5000','', '2026-12-17T01:00:00Z'),
		('o-nop','acct','999999','kr','2026-12-17','SELL','1','1','','',     '2026-12-17T02:00:00Z')`)
	since := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)
	got, found, err := LastSellSince(context.Background(), ro, "KR", " 999999 ", since)
	if err != nil || !found {
		t.Fatalf("LastSellSince = %+v found=%v err=%v", got, found, err)
	}
	// 매수 · 다른 시장 · 다른 종목 · 평균가 빈 행은 건너뛰고, 같은 주문의 마지막 사건(누적 평균가)을 씀.
	if got.OrderID != "o-new" || got.AveragePrice != "10100" || !got.CommittedAt.Equal(time.Date(2026, 12, 14, 2, 0, 5, 0, time.UTC)) {
		t.Fatalf("최근 매도 = %+v, want o-new 10100 2026-12-14T02:00:05Z", got)
	}
}

func TestA241LastSellWindowIncludesItsStartAndNothingBefore(t *testing.T) {
	ro := a241SeedFills(t, `('o-edge','acct','999999','kr','2026-11-18','SELL','1','1','9900','','2026-11-18T00:00:00Z')`)
	edge := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)
	if _, found, err := LastSellSince(context.Background(), ro, "kr", "999999", edge); err != nil || !found {
		t.Fatalf("창 시작과 같은 시각의 매도를 빠뜨림: found=%v err=%v", found, err)
	}
	if got, found, err := LastSellSince(context.Background(), ro, "kr", "999999", edge.Add(time.Second)); err != nil || found {
		t.Fatalf("창 시작 1초 전 매도를 넣음: %+v found=%v err=%v", got, found, err)
	}
}

func TestA241LastSellWithNoRowsIsNotFound(t *testing.T) {
	ro := a241SeedFills(t, "")
	if got, found, err := LastSellSince(context.Background(), ro, "kr", "999999", time.Time{}); err != nil || found {
		t.Fatalf("빈 장부 = %+v found=%v err=%v", got, found, err)
	}
	if _, _, err := LastSellSince(context.Background(), nil, "kr", "999999", time.Time{}); err == nil {
		t.Fatal("장부 없이 읽기가 성공함")
	}
}
