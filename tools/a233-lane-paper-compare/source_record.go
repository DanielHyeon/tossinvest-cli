package main

// source_record.go 는 공식 API 응답의 출처 기록 자리임(design D8 「각 응답 SHA-256 + 조회 시각 + 엔드포인트 이름」, D12).
// 공식 클라이언트에 official.WithHTTPClient 로 끼우는 http.RoundTripper — internal/ 을 고치지 않고 받은 본문 바이트를 그대로 해시함.
// 기록하는 것: 경로 허용 목록(시세 · 달력 · 종목 경로)의 GET 2xx 응답 본문의 SHA-256 · 조회 시각(주입한 시계) · 엔드포인트 이름.
// 기록하지 않는 것: URL 질의 문자열 · 헤더 · 본문(키 · 토큰 · 종목 질의가 섞임), 토큰 발급 응답, 실패한 요청(응답이 없으면 해시도 없음).
// 허용 목록에도 토큰 발급에도 없는 요청은 서버로 보내지 않고 거절함 — 계좌 · 주문 경로가 이 전송을 지나갈 길을 막는 마지막 겹.
// 허용 목록은 경로만이 아니라 scheme · host · port 도 봄(외부 리뷰 5번, 사람 회신 2026-12-15): 기준 주소(origin — openRecordedOfficial 이 공식 클라이언트의
// BaseURL 에서 유도)와 하나라도 다르면 같은 자리에서 거절함. 기준 주소가 없는 기록 전송은 모든 요청을 거절함(빈 기준 주소 = 허용 0).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// officialTokenPath 는 토큰 발급 경로임(internal/official/token.go 의 "/oauth2/token"). 보내기는 허용하고 기록은 하지 않음.
const officialTokenPath = "/oauth2/token"

// officialEndpointName 은 GET 경로를 엔드포인트 이름으로 바꿈. 허용 목록 밖이면 "" 임.
// 이름은 경로에서만 유도함(질의 문자열은 보지 않음) — checkStageInput 이 거절하는 글자(? = @ 공백 ://)가 들어갈 수 없음.
func officialEndpointName(path string) string {
	switch path {
	case "/api/v1/candles":
		return "official/candles"
	case "/api/v1/stocks/all":
		return "official/stocks-all"
	case "/api/v1/stocks":
		return "official/stocks"
	case "/api/v1/prices":
		return "official/prices"
	}
	if rest, ok := strings.CutPrefix(path, "/api/v1/market-indicators/"); ok && strings.HasSuffix(rest, "/candles") && strings.Count(rest, "/") == 1 {
		return "official/market-indicator-candles"
	}
	if rest, ok := strings.CutPrefix(path, "/api/v1/market-calendar/"); ok && (rest == "KR" || rest == "US") {
		return "official/market-calendar"
	}
	return ""
}

// sourceRecorder 는 응답 본문을 해시해 기록하는 전송임. 도구는 단일 고루틴이라 잠금 없음(official.go 의 어댑터와 같음).
type sourceRecorder struct {
	base http.RoundTripper // 실제 전송(생산은 기본 전송 사본, 시험은 httptest 서버의 전송)
	now  func() time.Time  // 조회 시각 시계(주입 — 시험은 고정 시계)
	// origin 은 허용 기준 주소(scheme · host · port 만 봄)임. openRecordedOfficial 이 클라이언트의 BaseURL 에서 정함 — nil 이면 모든 요청 거절.
	origin *url.URL
	recs   []SourceRecord
	// tokenLast 는 가장 최근에 서버로 보낸 요청이 토큰 발급 POST 였는지임(거절한 요청은 보낸 것이 아니라 바꾸지 않음). 응답 · 본문은 보지 않음 —
	// 어댑터가 「논리 호출이 토큰 발급에서 끝났는가」 를 아는 유일한 자리(official.go errorOutcome, 리뷰 A①).
	tokenLast bool
	// meter 는 서버로 보낸 요청의 결과 계측임(run_meter.go — 상태 코드 · 토큰 발급 횟수 · 한도 헤더, 판정 입력 아님).
	meter callMeter
	// pace 는 호출 간격기임(run_pace.go — 보내는 시각만 바꿈, 판정 입력 아님). run 의 기본 open 만 붙임 — nil 이면 간격 없음(받기 도구는 자기 문이 간격을 둠).
	pace *runPacer
}

// tokenEnded 는 가장 최근에 보낸 요청이 토큰 발급 POST 였는지임.
func (r *sourceRecorder) tokenEnded() bool { return r.tokenLast }

// sameOrigin 은 요청 주소가 허용 기준 주소와 scheme · host · port 가 전부 같은지임. 포트는 글자 그대로 비교함 — 생략(기본 포트)과 명시(:443 · :80)를
// 다른 주소로 봄: 공식 클라이언트는 요청 주소를 기준 주소 + 경로로 만들므로(client.go · token.go) 정상 요청의 포트 글자는 늘 기준 주소와 같고,
// 같은 것으로 보는 느슨한 쪽은 지킬 정상 요청이 없음. 호스트도 일치만(접두 · 접미 · 포함 아님).
func (r *sourceRecorder) sameOrigin(u *url.URL) bool {
	o := r.origin
	return o != nil && u.Scheme == o.Scheme && u.Hostname() == o.Hostname() && u.Port() == o.Port()
}

// RoundTrip 은 허용된 요청만 보내고, 허용 목록 경로의 GET 2xx 응답이면 본문을 끝까지 읽어 해시한 뒤 같은 바이트로 되돌려 줌.
// 거절은 메서드 · 경로 검사와 주소(scheme · host · port) 검사가 한 자리에서 함 — 어느 쪽이든 base 를 부르기 전에 끝남.
func (r *sourceRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	name := ""
	if req.Method == http.MethodGet {
		name = officialEndpointName(req.URL.Path)
	}
	why := ""
	switch {
	case name == "" && !(req.Method == http.MethodPost && req.URL.Path == officialTokenPath):
		why = "outside the read allow list"
	case !r.sameOrigin(req.URL):
		why = "outside the allowed origin"
	}
	if why != "" {
		// 주소 · 경로 · 질의는 오류에 싣지 않음 — 질의에 종목 · 키가 섞일 수 있음. RoundTripper 계약상 거절할 때도 요청 본문을 닫음
		// (주소 거절은 토큰 POST 본문이 닿을 수 있는 자리 — 경로 거절 쪽은 방어용, 공식 클라이언트의 읽기는 본문 없는 GET 임).
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, fmt.Errorf("a233: %s request %s refused", req.Method, why)
	}
	// 호출 간격(run_pace.go) — 허용 목록 GET 만 기다림. 기다림이 실패하면(취소 · 요청 시간 상한) 보내지 않음: 보낸 것이 아니라 계측 · 토큰 표지도 그대로 둠.
	// 여기 오는 요청은 본문 없는 GET 이라 닫을 본문이 없음(토큰 POST 는 name 이 비어 기다리지 않음).
	if err := r.pace.wait(req.Context(), name); err != nil {
		return nil, err
	}
	r.tokenLast = name == "" // 여기까지 온 요청은 허용 목록 GET(name 있음) 아니면 토큰 발급 POST 뿐
	resp, err := r.base.RoundTrip(req)
	r.meter.note(name == "", resp, err)
	r.pace.note(name, resp, err)
	if err != nil || name == "" || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		// 본문을 다 못 받았으면 해시를 남기지 않음(받지 못한 바이트의 해시는 증거가 아님).
		return nil, err
	}
	sum := sha256.Sum256(body)
	r.recs = append(r.recs, SourceRecord{Endpoint: name, FetchedAt: r.now().UTC().Format(time.RFC3339Nano), SHA256: hex.EncodeToString(sum[:])})
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

// take 는 지금까지 쌓인 기록을 넘기고 비움(단계마다 그 단계가 받은 응답만 싣기 위함).
func (r *sourceRecorder) take() []SourceRecord {
	out := r.recs
	r.recs = nil
	if out == nil {
		out = []SourceRecord{}
	}
	return out
}
