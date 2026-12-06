package main

import (
	"context"
	"errors"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// officialReader 는 이 도구가 공식 클라이언트에서 쓰는 읽기 메서드만 모은 좁은 인터페이스임.
type officialReader interface {
	StrictMinuteCandles(ctx context.Context, market, symbol string, count int, before string) (official.StrictMinutePage, error)
	Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error)
	MarketIndicatorCandles(ctx context.Context, symbol, interval string, count int, before string) (domain.MarketIndicatorCandles, error)
	TypedMarketCalendar(ctx context.Context, country, date string) (official.MarketCalendarResponse, error)
}

var _ officialReader = (*official.Client)(nil)

var errOfficialNotImplemented = errors.New("not implemented")

const (
	officialStatusOK          = "ok"
	officialStatusUndecidable = "undecidable"
	officialStatusUnconfirmed = "unconfirmed"
	officialStatusClosed      = "closed"

	officialReasonCallCap           = "call_cap"
	officialReasonPageCap           = "page_cap"
	officialReasonEmptyPage         = "empty_page"
	officialReasonNoProgress        = "no_progress"
	officialReasonHistoryEnd        = "history_end"
	officialReasonBadPage           = "bad_page"
	officialReasonDuplicateConflict = "duplicate_conflict"
	officialReasonRawBodyMissing    = "raw_body_missing"
	officialReasonRegularMissing    = "regular_market_missing"
	officialReasonRegularInvalid    = "regular_market_invalid"
	officialReasonDateMismatch      = "today_date_mismatch"
)

type officialAdapter struct {
	r        officialReader
	maxCalls int
	calls    int
}

func newOfficialAdapter(r officialReader, maxCalls int) *officialAdapter {
	return &officialAdapter{r: r, maxCalls: maxCalls}
}

func officialOpen(configDir string) (*official.Client, error) {
	return nil, errOfficialNotImplemented
}

type officialMinuteRequest struct {
	Index                 bool
	Market                string
	Symbol                string
	FirstLabel, LastLabel time.Time
	MaxPages              int
}

type officialMinuteResult struct {
	Status string
	Reason string
	Bars   []Bar
	Pages  int
}

func (a *officialAdapter) Minute(ctx context.Context, req officialMinuteRequest) (officialMinuteResult, error) {
	return officialMinuteResult{}, errOfficialNotImplemented
}

type officialDailyBar struct {
	Timestamp, Open, High, Low, Close, Volume string
}

type officialDailyRequest struct {
	Index    bool
	Symbol   string
	Want     int
	MaxPages int
}

type officialDailyResult struct {
	Status     string
	Reason     string
	Bars       []officialDailyBar
	Pages      int
	HistoryEnd bool
}

func (a *officialAdapter) Daily(ctx context.Context, req officialDailyRequest) (officialDailyResult, error) {
	return officialDailyResult{}, errOfficialNotImplemented
}

func officialDailyBars(bars []officialDailyBar) []DailyBar { return nil }

type officialSessionDay struct {
	Date                     string
	RegularStart, RegularEnd time.Time
	PreviousBusinessDay      string
	NextBusinessDay          string
}

type officialCalendarResult struct {
	Status string
	Reason string
	Day    officialSessionDay
}

func (a *officialAdapter) Calendar(ctx context.Context, country, date string) (officialCalendarResult, error) {
	return officialCalendarResult{}, errOfficialNotImplemented
}
