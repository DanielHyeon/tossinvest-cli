package engine

// a222 시험 전용 노출 — 통화 경고 래치(포지션 id 집합)의 사본. 시험이 정리(held 기준)를 잼.
func (o *ExitObserver) QuoteCurrencyLatchForTest() map[string]bool {
	out := make(map[string]bool, len(o.quoteCurrencyWarned))
	for id, warned := range o.quoteCurrencyWarned {
		out[id] = warned
	}
	return out
}
