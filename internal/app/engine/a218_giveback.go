package engine

// a218 design D5 — 추적 하한 이후의 눌림 첫 통과 기록(결정 ④ — 토글 참일 때만, 정보성 동반 표, 판정 tx 밖).
//
// 무장(D1 과 같은 식 — US 는 본전 × 1.007 여유까지, a219)된 KR · US 포지션에서 giveback = (watermark − 관측가) / watermark 가 0.5 · 1.0 · 1.5 · 2.0% 를 처음 지날 때 한 행씩.
// 주기 끝(settleUnobserved 뒤) 한 번, 전용 핸들(busy 50 ms)로 한 tx — 바쁘면 그 주기를 버리고 다음 주기에 다시 시도함.
// 실패 · 패닉은 이 함수 안에서 거두고 로그 한 줄(가격 · 수량 없음) — 판정 · 무장에 영향 0. W 2.0% 로 팔리기 전의 0.5 · 1.0 · 1.5% 첫 통과가
// 나중에 W 를 좁힐지의 근거가 됨(넓힐지는 판단 불가 — 팔린 뒤 경로가 없음).

import (
	"context"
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

// givebackMarksFor 는 포지션 하나의 이번 관측에서 지난 눌림 임계를 냄(순수 함수 — KR · US 아님 · 무장 전 · 계산 실패면 없음).
// breakEven 은 US 무장 여유 판정에만 씀(KR 은 빈 값 — 하한과 같은 trailingFloorWatermark 를 부름, a219 D2).
func givebackMarksFor(m managed, quote observedQuote, breakEven string, at time.Time) []journal.GivebackMark {
	market, err := clock.ParseMarket(m.position.Market)
	if err != nil || (market != clock.MarketKR && market != clock.MarketUS) {
		return nil
	}
	watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, market)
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

// givebackCycle 은 한 주기 눌림 기록의 입력임 — ObserveOnce 가 채우고 그 함수의 맨 마지막 defer 가 읽음(구현 리뷰 r1 P3-2 · P3-4).
type givebackCycle struct {
	// states 는 이번 주기 관리 목록(거절 행 포함) — 메모리 키 정리의 기준. nil 이면 작업 집합을 못 읽은 주기라 아무것도 안 함.
	states []managed
	// judged 는 판정에 들어간 포지션 id → 그 판정이 쓴 시세임(시세 없음 · 만료로 건너뛴 포지션은 없음).
	judged map[string]observedQuote
	// at 은 주기 관측 시각 — 시세에 FetchedAt 이 없을 때의 관측 시각.
	at time.Time
}

// recordGivebackMarks 는 이번 주기의 새 눌림 첫 통과를 전용 핸들로 한 번에 씀(ObserveOnce 의 맨 마지막 defer — settleUnobserved ·
// 주문 줄 · 보호 경보 뒤). 판정이 쓴 시세만, 그 주기 판정이 거절(alertRefused)된 포지션은 빼고 기록함. 메모리는 커밋 성공 뒤에만 더함.
func (o *ExitObserver) recordGivebackMarks(ctx context.Context, g *givebackCycle) {
	if !o.opts.TrailingFloor || o.opts.GivebackMarks == nil || g == nil || g.states == nil {
		return // 꺼짐 = a218 이전 동작(쓰기 0) — 핸들도 토글이 참일 때만 열림
	}
	defer func() {
		if recover() != nil {
			o.givebackFailed("panic")
		}
	}()
	if o.givebackMarked == nil {
		o.givebackMarked = map[givebackKey]bool{}
	}
	managedNow := make(map[string]bool, len(g.states))
	var fresh []journal.GivebackMark
	for _, m := range g.states {
		managedNow[m.position.ID] = true
		quote, judged := g.judged[m.position.ID]
		// 판정에 안 들어간 포지션(시세 없음 · 만료)과 이번 판정이 거절된 포지션(신원 · 표 교체 · 평가 오류 — refused 래치)은 기록하지 않음.
		if !judged || m.identityErr != nil || o.refused[m.position.ID] {
			continue
		}
		observedAt := quote.FetchedAt
		if observedAt.IsZero() {
			observedAt = g.at
		}
		// US 무장은 본전 × 1.007 을 요구함 — judge 와 같은 입력(시장 · 진입가, 수량 1 기준 — a223 D1)으로 본전을 다시 계산함(순수 계산, a219 D2).
		// 계산이 실패한 US 포지션은 이번 주기 기록하지 않음. KR 은 본전을 계산하지도 요구하지도 않음(KR 결과 a218 그대로).
		breakEven := ""
		if market, err := clock.ParseMarket(m.position.Market); err == nil && market == clock.MarketUS {
			if breakEven, err = o.breakEven(m); err != nil {
				continue
			}
		}
		for _, mark := range givebackMarksFor(m, quote, breakEven, observedAt) {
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
		o.givebackFailed(journal.GivebackFailureClass(err))
		return
	}
	o.givebackFailClass, o.givebackFailRepeats = "", 0 // 성공하면 다음 실패는 다시 첫 줄부터
	for _, mark := range fresh {
		o.givebackMarked[givebackKeyOf(mark)] = true
	}
}

func givebackKeyOf(m journal.GivebackMark) givebackKey {
	return givebackKey{position: m.PositionID, instance: m.InstanceSeq, gen: m.LifecycleGeneration, bp: m.ThresholdBP}
}

// givebackRepeatEvery 는 같은 종류의 실패가 이어질 때 반복 횟수 줄을 쓰는 최소 간격임(gstack 리뷰 P3-1). 영구 실패(읽기 전용 ·
// 디스크 가득 참)면 매 주기(5 초) 다시 시도하므로, 줄마다 쓰면 엔진 로그(10 MB × 3 회전)가 청산 주문 줄 같은 증거를 밀어냄 —
// 실패 종류가 바뀔 때 한 줄 + 같은 종류는 10 분에 한 줄(그 사이 횟수)로 묶음. 하루 최대 약 144 줄.
const givebackRepeatEvery = 10 * time.Minute

// givebackFailed 는 실패 줄을 씀 — 고정 문구 + 종류(class: busy · check · io · panic · canceled)만, 가격 · 수량 · 계좌 원문 없음.
// 종류가 바뀌면 바로 한 줄, 같은 종류가 이어지면 givebackRepeatEvery 마다 반복 횟수 한 줄. 싱크가 nil 이면 버림(nil-safe).
// 줄 쓰기는 givebackWarn(쓰기마다 recover — a226)을 지남: recordGivebackMarks 의 패닉 처리기가 이 함수를 다시 부르므로 무보호 쓰기는 재패닉 사슬이 됨.
func (o *ExitObserver) givebackFailed(class string) {
	now := o.clk.Now()
	if class != o.givebackFailClass {
		o.givebackFailClass, o.givebackFailRepeats, o.givebackFailLoggedAt = class, 0, now
		o.givebackWarn("class", class,
			obs.FieldDetail, "recording give-back marks failed; retried on the next cycle")
		return
	}
	o.givebackFailRepeats++
	if now.Sub(o.givebackFailLoggedAt) >= givebackRepeatEvery {
		o.givebackWarn("class", class, "repeats", o.givebackFailRepeats,
			obs.FieldDetail, "the same give-back record failure continues; counted since the previous line")
		o.givebackFailRepeats, o.givebackFailLoggedAt = 0, now // 쓰기가 회수돼도 돎 — 다음 반복 줄은 정상 쓰기 뒤와 같은 간격(a226 D2)
	}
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
		c.Log.Warn(obs.EventExitGivebackMarkFailed, "class", "open", obs.FieldDetail,
			"the give-back record handle could not be opened; trailing-floor judgement continues without records")
		return nil
	}
	c.givebackMarks = marks
	return marks
}
