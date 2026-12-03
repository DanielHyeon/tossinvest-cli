package engine

// a218 design D5 — 추적 하한 이후의 눌림 첫 통과 기록(결정 ④ — 토글 참일 때만, 정보성 동반 표, 판정 tx 밖).
//
// 무장(D1 과 같은 식)된 KR 포지션에서 giveback = (watermark − 관측가) / watermark 가 0.5 · 1.0 · 1.5 · 2.0% 를 처음 지날 때 한 행씩.
// 주기 끝(settleUnobserved 뒤) 한 번, 전용 핸들(busy 50 ms)로 한 tx — 바쁘면 그 주기를 버리고 다음 주기에 다시 시도함.
// 실패 · 패닉은 이 함수 안에서 거두고 로그 한 줄(가격 · 수량 없음) — 판정 · 무장에 영향 0. W 2.0% 로 팔리기 전의 0.5 · 1.0 · 1.5% 첫 통과가
// 나중에 W 를 좁힐지의 근거가 됨(넓힐지는 판단 불가 — 팔린 뒤 경로가 없음).

import (
	"context"
	"strings"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// givebackThresholds 는 눌림 임계(bp)와 그 임계의 관측가 상한 배율(1 − bp/10000)임 — 나눗셈 없이 「관측가 ≤ watermark × 배율」 로 판정.
var givebackThresholds = []struct {
	bp     int
	factor string
}{{50, "0.995"}, {100, "0.99"}, {150, "0.985"}, {200, "0.98"}}

// givebackKey 는 엔진 메모리의 「이미 기록함」 키임 — 재편입은 lifecycle_generation 만 올리므로 그것까지 키에 넣음(r1 P2-3).
type givebackKey struct {
	position      string
	instance, gen int64
	bp            int
}

// givebackMarksFor 는 포지션 하나의 이번 관측에서 지난 눌림 임계를 냄(순수 함수 — KR · 무장 · 계산 실패면 없음).
func givebackMarksFor(m managed, quote observedQuote, at time.Time) []journal.GivebackMark {
	if market, err := clock.ParseMarket(m.position.Market); err != nil || market != clock.MarketKR {
		return nil
	}
	watermark, armed, err := trailingFloorWatermark(m, quote)
	if err != nil || !armed {
		return nil
	}
	var out []journal.GivebackMark
	for _, th := range givebackThresholds {
		limit, err := exitpolicy.ScaledPrice(watermark, th.factor)
		if err != nil {
			return nil
		}
		if cmp, err := riskcalc.CompareDecimal(quote.Price, limit); err != nil || cmp > 0 {
			continue
		}
		out = append(out, journal.GivebackMark{PositionID: m.position.ID, InstanceSeq: m.position.InstanceSeq,
			LifecycleGeneration: m.state.LifecycleGeneration, ThresholdBP: th.bp, HighWater: watermark,
			ObservedPrice: quote.Price, ObservedAt: at})
	}
	return out
}

// recordGivebackMarks 는 이번 주기의 새 눌림 첫 통과를 전용 핸들로 한 번에 씀(ObserveOnce 끝, settleUnobserved 뒤 한 자리).
// states 는 이번 주기 관리 목록(거절 행 포함) — 그 밖 포지션의 메모리 키는 지움. 메모리는 커밋 성공 뒤에만 더함.
func (o *ExitObserver) recordGivebackMarks(ctx context.Context, states []managed, quotes map[string]observedQuote, at time.Time) {
	if !o.opts.TrailingFloor || o.opts.GivebackMarks == nil {
		return // 꺼짐 = a218 이전 동작(쓰기 0) — 핸들도 토글이 참일 때만 열림
	}
	defer func() {
		if recover() != nil {
			o.givebackFailed("a recovered panic while recording give-back marks; retried on the next cycle")
		}
	}()
	if o.givebackMarked == nil {
		o.givebackMarked = map[givebackKey]bool{}
	}
	managedNow := make(map[string]bool, len(states))
	var fresh []journal.GivebackMark
	for _, m := range states {
		managedNow[m.position.ID] = true
		if m.identityErr != nil {
			continue // 판정하지 않는(거절 · 격리) 행은 기록하지 않음
		}
		quote, ok := quotes[strings.ToUpper(strings.TrimSpace(m.position.Symbol))]
		if !ok {
			continue
		}
		observedAt := quote.FetchedAt
		if observedAt.IsZero() {
			observedAt = at
		}
		for _, mark := range givebackMarksFor(m, quote, observedAt) {
			if !o.givebackMarked[givebackKeyOf(mark)] {
				fresh = append(fresh, mark)
			}
		}
	}
	for key := range o.givebackMarked {
		if !managedNow[key.position] {
			delete(o.givebackMarked, key)
		}
	}
	if len(fresh) == 0 {
		return
	}
	if err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {
		o.givebackFailed("recording give-back marks failed; retried on the next cycle")
		return
	}
	for _, mark := range fresh {
		o.givebackMarked[givebackKeyOf(mark)] = true
	}
}

func givebackKeyOf(m journal.GivebackMark) givebackKey {
	return givebackKey{position: m.PositionID, instance: m.InstanceSeq, gen: m.LifecycleGeneration, bp: m.ThresholdBP}
}

// givebackFailed 는 실패 줄 하나(고정 문구 — 가격 · 수량 · 계좌 원문 없음)를 씀. 싱크가 nil 이면 버림(obs.Logger 는 nil-safe).
func (o *ExitObserver) givebackFailed(detail string) {
	o.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, obs.FieldDetail, detail)
}

// givebackMarksHandle 은 토글이 참일 때만 눌림 기록 전용 핸들을 한 번 열어 Context 에 둠(수명 = 엔진 저널, Close 가 닫음).
// 열지 못하면 손절 관측을 막지 않고 로그 한 줄 뒤 nil — 그 엔진은 기록만 없음.
func (c *Context) givebackMarksHandle(on bool) *journal.GivebackMarks {
	if !on || c.Journal == nil {
		return nil
	}
	if c.givebackMarks != nil {
		return c.givebackMarks
	}
	marks, err := journal.OpenGivebackMarks(context.Background(), c.Journal.Path())
	if err != nil {
		c.Log.Warn(obs.EventExitGivebackMarkFailed, obs.FieldDetail,
			"the give-back record handle could not be opened; trailing-floor judgement continues without records")
		return nil
	}
	c.givebackMarks = marks
	return marks
}
