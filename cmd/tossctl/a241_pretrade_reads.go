package main

// a241_pretrade_reads.go — 「사기 전 확인」(change a241 L1) 의 읽기 구현.
//
// 콘솔 공유 공식 클라이언트(consoleBroker)만 씀 — 새 클라이언트 · 새 토큰 관리자 · 백그라운드 폴러 없음(design D3).
// 조회 한 번 = 시세 1 · 일봉 1 · 달력 1 (+ US 환율 1) 과 config 파일 읽기 1. 호출 횟수는 콘솔 쪽 TTL 캐시가 묶음.
// internal/console 을 import 하지 않음(console_test.go 의 「console.go 만」 규칙) — console 타입으로 옮기는 어댑터는 console.go 에 있음.

import (
	"context"
	"strings"
	"time"

	marketclock "github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/scheduler"
)

// preTradeDailyCount 는 일봉 요청 개수임 — ATR14 에 완성 봉 15개 + 오늘 봉이 필요하고, 휴장일 · 상장 직후를 위해 여유를 둠(호출 1번).
const preTradeDailyCount = 30

// preTradeConfigTimeout 은 config 파일 읽기 한 번의 상한임(consoleGateLimitsTimeout 과 같은 이유 — 멈춘 파일시스템이 처리기를 붙잡지 않게).
const preTradeConfigTimeout = 5 * time.Second

// preTradeCandleReader · preTradeFXReader 는 공유 클라이언트에서 필요한 읽기 하나씩만 꺼내는 좁은 인터페이스임
// (verifylive.Broker 에 없는 두 읽기 — 달력의 typedMarketCalendarReader 와 같은 타입 단언 관례).
type preTradeCandleReader interface {
	Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error)
}

type preTradeFXReader interface {
	ExchangeRate(ctx context.Context, base, quote string) (domain.ExchangeRate, error)
}

// consolePreTradeData 는 읽은 값 그대로임 — 칸마다 실패 사유를 따로 둠(console.PreTradeReading 과 같은 모양).
type consolePreTradeData struct {
	Last             float64
	LastErr          string
	Daily            []domain.Candle
	DailyErr         string
	CalendarDate     string
	RegularOpen      time.Time
	RegularClose     time.Time
	HasRegular       bool
	CalendarErr      string
	USDKRW           string
	FXErr            string
	TrailingFloor    bool
	TrailingFloorErr string
}

// consolePreTradeReader 는 공유 해석기와 설정 경로만 가짐 — 브로커 값을 필드로 들고 있지 않음(lazyHoldings 관례).
type consolePreTradeReader struct {
	shared *consoleBroker
	root   *rootOptions
	now    func() time.Time
}

func newConsolePreTradeReader(root *rootOptions, shared *consoleBroker) *consolePreTradeReader {
	return &consolePreTradeReader{shared: shared, root: root, now: time.Now}
}

// read 는 종목 하나를 읽음. 계좌 해석 실패만 오류로 돌려주고(모든 칸이 같은 사유), 그 뒤 읽기 하나의 실패는 그 칸의 사유로 남김.
func (r *consolePreTradeReader) read(ctx context.Context, market, symbol string) (consolePreTradeData, error) {
	ctx, cancel := r.shared.requestContext(ctx)
	defer cancel()
	broker, _, err := r.shared.resolve(ctx)
	if err != nil {
		return consolePreTradeData{}, err
	}
	var out consolePreTradeData

	// 지금가 — 응답에서 요청한 종목 행만 씀(다른 행이 섞여도 엉뚱한 값을 쓰지 않음).
	if quotes, err := broker.Prices(ctx, []string{symbol}); err != nil {
		out.LastErr = err.Error()
	} else {
		for _, q := range quotes {
			if strings.EqualFold(strings.TrimSpace(q.Symbol), symbol) {
				out.Last = q.Last
			}
		}
		if out.Last <= 0 {
			out.LastErr = "시세 응답에 이 종목의 지금가가 없음"
		}
	}

	// 일봉 — 수정주가(API 기본값)로 받아 분할 · 배당락이 ATR 을 끊지 않게 함. 오늘 봉 구분은 콘솔 쪽 계산이 함.
	if reader, ok := broker.(preTradeCandleReader); !ok {
		out.DailyErr = "이 빌드의 브로커에 공식 일봉 읽기가 없음"
	} else if chart, err := reader.Candles(ctx, symbol, "1d", preTradeDailyCount, "", true); err != nil {
		out.DailyErr = err.Error()
	} else {
		out.Daily = chart.Candles
	}

	r.readCalendar(ctx, market, &out)

	if market != "KR" {
		if reader, ok := broker.(preTradeFXReader); !ok {
			out.FXErr = "이 빌드의 브로커에 공식 환율 읽기가 없음"
		} else if rate, err := reader.ExchangeRate(ctx, "USD", "KRW"); err != nil {
			out.FXErr = err.Error()
		} else if strings.TrimSpace(rate.RateRaw) == "" {
			out.FXErr = "환율 응답에 매수 기준 환율이 없음"
		} else {
			out.USDKRW = strings.TrimSpace(rate.RateRaw)
		}
	}

	r.readTrailingFloor(ctx, &out)
	return out, nil
}

// readCalendar 는 오늘(거래소 현지 날짜)의 공식 달력을 읽어 정규장 창을 채움 — 스케줄러 화면과 같은 날짜 · 같은 해석기.
func (r *consolePreTradeReader) readCalendar(ctx context.Context, market string, out *consolePreTradeData) {
	m, err := marketclock.ParseMarket(market)
	if err != nil {
		out.CalendarErr = err.Error()
		return
	}
	loc, err := m.Location()
	if err != nil {
		out.CalendarErr = err.Error()
		return
	}
	now := r.now().UTC()
	payload, err := r.shared.TypedMarketCalendar(ctx, strings.ToUpper(string(m)), now.In(loc).Format("2006-01-02"))
	if err != nil {
		out.CalendarErr = err.Error()
		return
	}
	snapshot, err := scheduler.AdaptOfficialCalendar(m, payload, now)
	if err != nil {
		out.CalendarErr = err.Error()
		return
	}
	out.CalendarDate = snapshot.Today.Date
	if snapshot.Today.Regular != nil {
		out.HasRegular = true
		out.RegularOpen, out.RegularClose = snapshot.Today.Regular.Open, snapshot.Today.Regular.Close
	}
}

// readTrailingFloor 는 config 의 exit_trailing_floor 를 읽음 — 엔진은 기동 때만 읽으므로 이 값은 「다음 기동 값」 임(화면이 그렇게 적음).
func (r *consolePreTradeReader) readTrailingFloor(ctx context.Context, out *consolePreTradeData) {
	svc := configServiceFor(r.root)
	if svc == nil {
		out.TrailingFloorErr = "config 경로를 정하지 못함"
		return
	}
	ctx, cancel := context.WithTimeout(ctx, preTradeConfigTimeout)
	defer cancel()
	cfg, err := svc.Load(ctx)
	if err != nil {
		out.TrailingFloorErr = err.Error()
		return
	}
	out.TrailingFloor = cfg.Engine.ExitTrailingFloor
}
