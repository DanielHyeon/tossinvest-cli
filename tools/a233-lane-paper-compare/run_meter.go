package main

// run_meter.go 는 전송 계측임 — 첫 실호출(tasks 5.2)이 세어야 하는 값 가운데 전송 계층에서만 보이는 것을 셈:
// 허용 목록 GET 응답의 상태 코드별 수(401 포함) · 전송 오류 수 · 토큰 발급 POST 횟수와 그 2xx 수 · 한도 헤더(X-RateLimit-*) 값.
// 공식 클라이언트는 401 뒤의 토큰 재발급을 안에서 처리하고 어댑터에는 시도 수만 올라옴(official.go observe) — 그 횟수가 보이는 자리는 전송뿐임.
// 판정 입력이 아님: run 의 stdout 한 줄(성공)과 오류 문구(실패)에만 실리고 상태 폴더에는 쓰지 않음. 숫자만 실음(주소 · 질의 · 헤더 원문 · 본문 없음).

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// callMeter 는 기록 전송(sourceRecorder)이 서버로 보낸 요청의 결과를 셈. 거절한 요청은 보낸 것이 아니라 세지 않음.
type callMeter struct {
	codes    map[int]int // 허용 목록 GET 응답의 상태 코드별 수
	errs     int         // 허용 목록 GET 의 전송 오류(응답 없음) 수
	tokens   int         // 서버로 보낸 토큰 발급 POST 수
	tokensOK int         // 그중 2xx 응답 수
	// 한도 헤더는 GET 응답에서 셋이 다 읽힐 때만 셈(fetchReadLimits — 받기 문과 같은 읽기). 토큰 응답의 헤더는 읽지 않음.
	withLim   int    // 한도 헤더가 읽힌 GET 응답 수
	limit     int    // 가장 최근에 읽힌 X-RateLimit-Limit
	minRemain int    // 읽힌 X-RateLimit-Remaining 의 최솟값(한도에 가장 가까이 간 순간)
	maxReset  int    // 읽힌 X-RateLimit-Reset 의 최댓값
	first429  string // 첫 429 응답의 기록(run_meter_429.go) — 없었으면 빈 글자
}

// note 는 보낸 요청 하나의 결과를 셈. token 은 그 요청이 토큰 발급 POST 였는지임. err 가 nil 이 아니면 resp 는 nil 임(RoundTripper 계약).
func (m *callMeter) note(token bool, resp *http.Response, err error) {
	switch {
	case token:
		m.tokens++
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			m.tokensOK++
		}
	case err != nil:
		m.errs++
	default:
		if m.codes == nil {
			m.codes = map[int]int{}
		}
		m.codes[resp.StatusCode]++
		if resp.StatusCode == http.StatusTooManyRequests {
			m.note429(resp, runDeps.now()) // 어느 한도였는지 가를 값 — 적기만 함
		}
		if l := fetchReadLimits(resp.Header); l.ok {
			if m.withLim == 0 || l.remaining < m.minRemain {
				m.minRemain = l.remaining
			}
			m.maxReset = max(m.maxReset, l.reset)
			m.limit = l.limit
			m.withLim++
		}
	}
}

// String 은 계측 한 줄임. 상태 코드는 오름차순. 한도 값은 한 번이라도 읽혔을 때만 붙임(안 읽힌 0 을 「한도 0」 처럼 보이게 하지 않음).
func (m *callMeter) String() string {
	var b strings.Builder
	b.WriteString("GET 응답")
	total := 0
	for _, c := range slices.Sorted(maps.Keys(m.codes)) {
		fmt.Fprintf(&b, " %d×%d", c, m.codes[c])
		total += m.codes[c]
	}
	if total == 0 {
		b.WriteString(" 0")
	}
	fmt.Fprintf(&b, " · 전송 오류 %d · 토큰 발급 %d(2xx %d) · 한도 헤더 읽힘 %d / %d", m.errs, m.tokens, m.tokensOK, m.withLim, total)
	if m.withLim > 0 {
		fmt.Fprintf(&b, " · limit %d · remaining 최소 %d · reset 최대 %d", m.limit, m.minRemain, m.maxReset)
	}
	if m.first429 != "" {
		fmt.Fprintf(&b, " · 첫 429 응답(%s)", m.first429)
	}
	return b.String()
}
