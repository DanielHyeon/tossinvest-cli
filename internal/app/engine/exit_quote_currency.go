package engine

// exit_quote_currency.go 는 a222 — 청산 관측이 시세의 통화 꼬리표를 포지션 시장과 대조하는 부분임.
//
// # 왜 있나
//
// 청산 관측 경로(observe → ObserveOnce → judge)는 시세 숫자만 읽고 통화 꼬리표를 버렸음. 그래서 KR 포지션에 USD 숫자(약 1/1400)가
// 한 번 오면 그 주기에 전량 손절이 발의되고, US 포지션에 KRW 숫자(약 1400 배)가 오면 익절 발의 · 고점 영구 기록 · 보호선 상향이
// 남았음(analysis/evidence.md).
//
// # 무엇을 거르나 — 방향을 가린 오규모만
//
// 꼬리표가 KRW · USD 이고 포지션 시장 통화와 다르며, 숫자도 그 꼬리표가 만드는 방향으로 20 배 넘게 어긋나야 거름:
//
//   - KR 포지션 · USD 꼬리표: 시세 < 진입가 / 20 (USD 숫자는 작아짐)
//   - US 포지션 · KRW 꼬리표: 시세 > max(진입가, 고점) × 20 (KRW 숫자는 커짐 — 고점은 20 배 넘게 오른 장기 보유를 거르지 않게)
//
// 반대 방향(US 갭 하락에 꼬리표만 KRW 등)은 오규모일 수 없으므로 판정함 — 손절이 가장 급한 주기를 끄지 않음(r2 P2-1).
// 경계는 배타이고 비교는 big.Rat 정확 비교임(float 는 정확히 20 배인 소수 진입가를 거름 — r2 P3-1).
// 진입가 · 시세가 평범한 유한 양수 십진이 아니면 규모를 판단할 수 없으므로 거르지 않음. 고점이 그렇지 않으면 진입가만 기준.
// 빈 · 모르는 꼬리표, 시장을 모르는 포지션도 거르지 않음 — currencyFor 는 모르는 시장을 KRW 로 접으므로 쓰지 않음.
//
// # 경고
//
// 꼬리표만 엇갈린(거르지 않은) 시세를 판정할 때 경고 한 줄 — 포지션별 연속 구간마다 한 번(래치, 2 초 주기면 하루 43,200 줄이 됨).
// 시장 통화 꼬리표나 빈 꼬리표가 오면 래치를 풂. 가격 · 수량은 싣지 않음(포지션 id · 시장 · 꼬리표만).

import (
	"math/big"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// quoteCurrencyScale 은 오규모 문턱임. KRW/USD 환율(약 1,300~1,500) ≫ 20 이라 엇갈린 통화 숫자는 넘음. 문턱의 가격 변동 근거 데이터는
// 저장소에 없음(evidence.md:141) — 진입가(또는 고점) 대비 약 −98.6% 아래 · KR 약 70 배 위의 오규모 시세는 지금처럼 판정됨(HEAD 보다 나빠지지 않음).
const quoteCurrencyScale = 20

// quoteCurrencyVerdict 는 시세 한 건의 통화 대조 결과임.
type quoteCurrencyVerdict int

const (
	quoteCurrencyAgrees    quoteCurrencyVerdict = iota // 시장 통화 꼬리표 · 빈 꼬리표 — 판정, 경고 래치 해제
	quoteCurrencyUnknown                               // 모르는 꼬리표 · 시장을 모름 — 판정, 래치 그대로
	quoteCurrencyTagOnly                               // 꼬리표만 엇갈림(규모 맞음 · 판단 불가 · 반대 방향) — 판정 + 경고
	quoteCurrencyMisScaled                             // 꼬리표와 규모가 같은 방향으로 엇갈림 — 판정하지 않음
)

// quoteCurrencyCheck 는 시세의 통화 꼬리표 · 숫자를 포지션 시장 · 진입가 · 고점과 대조함. 읽기만 함(쓰기 · 브로커 호출 0).
func quoteCurrencyCheck(rawTag, market, entry, highWater, price string) quoteCurrencyVerdict {
	tag := strings.ToUpper(strings.TrimSpace(rawTag))
	if tag == "" {
		return quoteCurrencyAgrees
	}
	want, known := adoptionCurrency(market)
	if !known || (tag != "KRW" && tag != "USD") {
		return quoteCurrencyUnknown
	}
	if tag == want {
		return quoteCurrencyAgrees
	}
	reference, entryOK := quoteCurrencyDecimal(entry)
	quote, quoteOK := quoteCurrencyDecimal(price)
	if !entryOK || !quoteOK {
		return quoteCurrencyTagOnly
	}
	scale := big.NewRat(quoteCurrencyScale, 1)
	if want == "KRW" {
		// USD 숫자는 작아짐: 시세 × 20 < 진입가 일 때만 오규모(정확히 1/20 은 판정).
		if new(big.Rat).Mul(quote, scale).Cmp(reference) < 0 {
			return quoteCurrencyMisScaled
		}
		return quoteCurrencyTagOnly
	}
	// US: KRW 숫자는 커짐. 기준은 진입가와 판독 가능한 고점 중 큰 값 — 시세 > 기준 × 20 일 때만 오규모(정확히 20 배는 판정).
	if high, ok := quoteCurrencyDecimal(highWater); ok && high.Cmp(reference) > 0 {
		reference = high
	}
	if quote.Cmp(new(big.Rat).Mul(reference, scale)) > 0 {
		return quoteCurrencyMisScaled
	}
	return quoteCurrencyTagOnly
}

// quoteCurrencyDecimal 은 평범한 유한 양수 십진만 읽음. big.Rat.SetString 은 16진 · 지수 · 분수 표기도 받으므로 먼저 저장소 판독기
// (riskcalc.CanonicalDecimal — 부호 · 숫자 · 점 하나만)로 거름. 실패하면 「판단 불가」(거르지 않는 쪽).
func quoteCurrencyDecimal(s string) (*big.Rat, bool) {
	canonical, err := riskcalc.CanonicalDecimal(s)
	if err != nil {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(canonical)
	if !ok || r.Sign() <= 0 {
		return nil, false
	}
	return r, true
}

// noteQuoteCurrency 는 판정에 들어가는 시세의 대조 결과로 경고 래치를 다룸: 꼬리표만 엇갈리면 연속 구간의 첫 주기에 경고 한 줄,
// 시장 통화 · 빈 꼬리표면 래치 해제, 그 밖은 그대로.
func (o *ExitObserver) noteQuoteCurrency(m managed, verdict quoteCurrencyVerdict, rawTag string) {
	switch verdict {
	case quoteCurrencyAgrees:
		delete(o.quoteCurrencyWarned, m.position.ID)
	case quoteCurrencyTagOnly:
		if o.quoteCurrencyWarned[m.position.ID] {
			return
		}
		if o.quoteCurrencyWarned == nil {
			o.quoteCurrencyWarned = map[string]bool{}
		}
		o.quoteCurrencyWarned[m.position.ID] = true
		// nil 로거면 줄은 버려짐(obs.Logger 가 nil 을 받음) — 래치는 그대로 셈.
		o.opts.UnobservedLog.Warn(obs.EventExitQuoteCurrencyMismatch, "position_id", m.position.ID,
			"market", strings.ToLower(strings.TrimSpace(m.position.Market)), "currency", strings.ToUpper(strings.TrimSpace(rawTag)))
	}
}

// pruneQuoteCurrencyWarned 는 경고 래치를 이번 주기 보유 · 대상 표시(a090 held)로 정리함 — 체결 나이 래치(reportSourceAge)와 같은
// 기준: held 밖 id(청산 · 대상 제외 · 완료 정책)는 지우고, held 안이지만 판정 못 한 포지션은 그대로 둠. 이 주기 표시가 없으면
// held 는 nil 맵이라 전부 지워짐.
func (o *ExitObserver) pruneQuoteCurrencyWarned(cycle *ExitCycle) {
	var held map[string]unobservedMark
	if tally := o.cycleUnobserved; tally != nil && tally.owner == cycle {
		held = tally.held
	}
	for id := range o.quoteCurrencyWarned {
		if _, ok := held[id]; !ok {
			delete(o.quoteCurrencyWarned, id)
		}
	}
}
