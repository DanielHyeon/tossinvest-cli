package main

// ratelimit_header.go 는 공식 API 응답의 한도 헤더(X-RateLimit-*) 읽기임. 받기 문(backtest_fetch_gate.go — 간격을 정함)과
// 전송 계측(run_meter.go — 값을 세기만 함)이 같은 읽기를 씀. 받기 파일 밖에 둔 까닭: run 쪽 코드가 받기 파일의 선언을 가리키지 않게 함
// (TestFetchReachIsSeparate). 본문은 backtest_fetch_gate.go 에 있던 그대로 옮김(D10 149) — 이름의 fetch 는 그 내력임.

import (
	"net/http"
	"strconv"
)

// fetchLimits 는 응답의 한도 헤더 셋임. ok 는 셋 다 있고 정수이고 범위 안일 때만 참.
type fetchLimits struct {
	ok                      bool
	limit, remaining, reset int
}

// fetchReadLimits 는 X-RateLimit-Limit(초당 허용) · -Remaining · -Reset(토큰 1개 재충전 예상 초)을 읽음.
// 하나라도 없거나 비었거나 정수가 아니거나 Limit < 1 · Remaining < 0 · Reset < 0 이면 ok=false(값도 싣지 않음 — 한도 미상).
func fetchReadLimits(h http.Header) fetchLimits {
	var v [3]int
	for i, name := range []string{"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"} {
		n, err := strconv.Atoi(h.Get(name))
		if err != nil || n < 0 {
			return fetchLimits{}
		}
		v[i] = n
	}
	if v[0] < 1 {
		return fetchLimits{}
	}
	return fetchLimits{ok: true, limit: v[0], remaining: v[1], reset: v[2]}
}
