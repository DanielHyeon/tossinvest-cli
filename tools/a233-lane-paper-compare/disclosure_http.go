package main

// disclosure_http.go 는 OpenDART · EDGAR 읽기 전송 계층임(design D2 · D3, tasks 3.10 의 공시 부분).
// 무엇을 하나: 고정 호스트에 GET 만, 리다이렉트 안 따라감, 타임아웃, 그룹별 실행당 호출 상한, 그룹별 걸쇠(인증 · 한도 오류),
// EDGAR 요청 간격. 무엇을 안 하나: 재시도 · 캐시(design 이 요구하지 않음), 응답 해석(opendart.go · edgar.go 의 몫).
// 실패는 *discError 로 돌려줌 — 호출자는 그 종목 · 항목을 「확인 불가」로 기록함(0 으로 채우지 않음).
// *discError 가 아닌 오류는 취소된 ctx 와 호출자 결함(잘못된 인자 · 그룹 밖 호스트)뿐임.
// 비밀: OpenDART 키는 질의 문자열 crtfc_key 로 나가므로 URL 을 오류 · 기록에 싣지 않음 — 오류에는 그룹 · 호스트+경로 · 사유 ·
// 상태 코드만 실음. http.Client 오류(*url.Error)는 전체 URL 을 담으므로 감싸지 않고 사유로만 바꿈.
// EDGAR 연락처는 User-Agent 헤더로만 보내고 어디에도 기록하지 않음. 동시성은 지원하지 않음(단일 고루틴, 계수기에 잠금 없음).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"time"
)

const (
	dartHost      = "opendart.fss.or.kr"
	edgarDataHost = "data.sec.gov"
	edgarWWWHost  = "www.sec.gov"

	discGroupDART  = "opendart"
	discGroupEDGAR = "edgar"

	// dartDailyLimit 은 design D3 의 보수적 하한(OpenDART 하루 2,000)임. 표본 15 응답 전부에 한도 헤더가 없어 실측값이 아님 —
	// 실행당 상한이 이 값을 넘지 못하게 함(공시는 KR 20:30 회차만 읽음 — D4).
	dartDailyLimit = 2000
	// edgarMinInterval 은 design D3 의 보수적 하한(EDGAR 초당 5회)을 요청 간격으로 바꾼 것임. 두 EDGAR 호스트가 함께 씀.
	edgarMinInterval = time.Second / 5

	// discTimeout 은 요청 하나의 전체 시간 상한임(표본 응답 시간 최대 411ms).
	discTimeout = 30 * time.Second
	// discMaxBody 는 본문 바이트 상한임(표본 최대 4,630,236 B — JPM submissions). 넘으면 확인 불가.
	discMaxBody = 64 << 20
)

// 확인 불가 사유.
const (
	discReasonCallCap    = "call_cap"             // 그룹 상한에 닿음 — 요청 안 함
	discReasonStopped    = "group_stopped"        // 그룹 걸쇠가 걸려 있음 — 요청 안 함
	discReasonHTTP       = "http_status"          // 200 이 아닌 응답(3xx 제외)
	discReasonRedirect   = "redirect"             // 3xx — 따라가지 않음
	discReasonTimeout    = "timeout"              // 타임아웃
	discReasonTransport  = "transport"            // 연결 등 전송 실패
	discReasonTooLarge   = "body_too_large"       // 본문 상한 초과
	discReasonDartStatus = "dart_status"          // OpenDART 본문 status 가 000 이 아님(HTTP 200 이어도)
	discReasonSchema     = "schema"               // 본문이 기대한 모양이 아님
	discReasonUnmeasured = "unmeasured_shape"     // 표본에 없는 모양 — 추측으로 해석하지 않음
	discReasonNotJSON    = "not_json"             // 200 본문이 재시도 뒤에도 JSON 으로 읽히지 않음(사람 결정 D10 71 — 그 문서만 결측)
	discReasonBackfill   = "backfill_no_original" // 메우기 단계에 그 단계 날짜의 저장된 원문이 없음 — 요청 안 함(사람 결정 D10 72)
	discReasonCacheRead  = "cache_unreadable"     // 메우기 단계에 캐시 원문을 열거나 읽지 못함(없음 · 형식 아님 밖의 I/O 오류) — 일시(design D12 추가 4)
)

// discError 는 공시 출처 한 요청의 「확인 불가」 사유임. 요청 · 본문의 값은 싣지 않음(Detail 은 상태 코드 · 고정 문구뿐).
type discError struct {
	Group    string `json:"group"`
	Endpoint string `json:"endpoint"` // 호스트 + 경로, 질의 문자열 없음
	Reason   string `json:"reason"`
	Detail   string `json:"detail,omitempty"`
}

func (e *discError) Error() string {
	s := "a233: " + e.Group + " " + e.Endpoint + ": " + e.Reason
	if e.Detail != "" {
		s += " (" + e.Detail + ")"
	}
	return s
}

// discGroup 은 출처 하나(같은 한도 · 걸쇠를 나누는 호스트 묶음)의 상태임.
type discGroup struct {
	name        string
	hosts       []string
	maxCalls    int
	calls       int
	minInterval time.Duration
	last        time.Time
	stopped     string // 걸쇠 사유(빈 값 = 안 걸림)
}

// discClient 는 두 출처의 읽기 클라이언트임. now · sleep · maxBody 는 시험이 바꿈.
type discClient struct {
	hc      *http.Client
	dartKey string
	edgarUA string
	dart    discGroup
	edgar   discGroup
	maxBody int64
	now     func() time.Time
	sleep   func(time.Duration)
}

// newDiscClient 는 읽기 클라이언트를 만듦. 키 · 연락처는 secrets.go 의 읽기 함수로 검사한 값이어야 함.
// rt 가 nil 이면 기본 전송을 씀(시험은 가짜 전송을 넣음).
func newDiscClient(dartKey, edgarContact string, dartMaxCalls, edgarMaxCalls int, rt http.RoundTripper) (*discClient, error) {
	if dartMaxCalls < 1 || dartMaxCalls > dartDailyLimit {
		return nil, fmt.Errorf("a233: opendart call cap %d outside 1..%d", dartMaxCalls, dartDailyLimit)
	}
	if edgarMaxCalls < 1 {
		return nil, fmt.Errorf("a233: edgar call cap %d must be positive", edgarMaxCalls)
	}
	if rt == nil {
		rt = http.DefaultTransport
	}
	return &discClient{
		hc: &http.Client{
			Transport: rt,
			Timeout:   discTimeout,
			// 리다이렉트는 따라가지 않음 — 3xx 응답을 그대로 받아 확인 불가로 둠(고정 호스트 밖으로 키가 나가지 않게).
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		dartKey: dartKey,
		edgarUA: edgarContact,
		dart:    discGroup{name: discGroupDART, hosts: []string{dartHost}, maxCalls: dartMaxCalls},
		edgar:   discGroup{name: discGroupEDGAR, hosts: []string{edgarDataHost, edgarWWWHost}, maxCalls: edgarMaxCalls, minInterval: edgarMinInterval},
		maxBody: discMaxBody,
		now:     time.Now,
		sleep:   time.Sleep,
	}, nil
}

func discFail(g *discGroup, endpoint, reason, detail string) error {
	return &discError{Group: g.name, Endpoint: endpoint, Reason: reason, Detail: detail}
}

// get 은 그룹 g 의 고정 호스트에 GET 하나를 보내고 200 본문을 돌려줌.
// 순서: ctx → 걸쇠 → 상한 → 호스트 → 간격 → 요청. 걸쇠 · 상한에 걸리면 요청을 보내지 않음.
// 401 · 403 · 429 는 그 그룹의 걸쇠를 검(인증 · 한도 — 같은 그룹의 남은 호출을 멈춤, 다른 그룹은 그대로).
func (c *discClient) get(ctx context.Context, g *discGroup, host, path string, q url.Values) ([]byte, error) {
	endpoint := host + path
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if g.stopped != "" {
		return nil, discFail(g, endpoint, discReasonStopped, g.stopped)
	}
	if g.calls >= g.maxCalls {
		return nil, discFail(g, endpoint, discReasonCallCap, "")
	}
	if !slices.Contains(g.hosts, host) {
		return nil, fmt.Errorf("a233: host %s not allowed for %s", host, g.name)
	}
	if g.minInterval > 0 && !g.last.IsZero() {
		if wait := g.minInterval - c.now().Sub(g.last); wait > 0 {
			c.sleep(wait)
		}
	}
	if g == &c.dart {
		q = withDartKey(q, c.dartKey)
	}
	u := url.URL{Scheme: "https", Host: host, Path: path, RawQuery: q.Encode()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, discFail(g, endpoint, discReasonTransport, "request build") // 원 오류는 URL 을 담아 버림
	}
	if g == &c.edgar {
		req.Header.Set("User-Agent", c.edgarUA)
	}
	g.calls++
	g.last = c.now()
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, c.transportError(ctx, g, endpoint, err)
	}
	defer resp.Body.Close()
	switch code := resp.StatusCode; {
	case code == http.StatusUnauthorized || code == http.StatusForbidden || code == http.StatusTooManyRequests:
		g.stopped = fmt.Sprintf("http_%d", code)
		return nil, discFail(g, endpoint, discReasonHTTP, fmt.Sprint(code))
	case code >= 300 && code < 400:
		return nil, discFail(g, endpoint, discReasonRedirect, fmt.Sprint(code))
	case code != http.StatusOK:
		return nil, discFail(g, endpoint, discReasonHTTP, fmt.Sprint(code))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBody+1))
	if err != nil {
		return nil, c.transportError(ctx, g, endpoint, err)
	}
	if int64(len(body)) > c.maxBody {
		return nil, discFail(g, endpoint, discReasonTooLarge, "")
	}
	return body, nil
}

// transportError 는 전송 오류를 사유로만 바꿈(원 오류 문구는 URL 을 담음). 취소된 ctx 는 결과가 아니라 ctx 오류.
func (c *discClient) transportError(ctx context.Context, g *discGroup, endpoint string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return discFail(g, endpoint, discReasonTimeout, "")
	}
	return discFail(g, endpoint, discReasonTransport, "")
}

// withDartKey 는 매개변수 사본에 키를 더함(호출자의 값은 바꾸지 않음 — 기록에 키가 섞이지 않게).
func withDartKey(q url.Values, key string) url.Values {
	out := url.Values{}
	for k, v := range q {
		out[k] = append([]string(nil), v...)
	}
	out.Set("crtfc_key", key)
	return out
}

// OpenDART 본문 status. 표본(2026-12-07)에서 본 값은 000(정상)과 100(dart-00 — 「잘못된 인증키입니다」)뿐임.
// 013(조회 없음) · 010 · 011 · 012 · 020 · 101 · 800 · 900 · 901 등은 OpenDART 문서의 값이고 **표본에 없음**.
// 판정: 000 만 성공. 나머지는 전부 그 요청 확인 불가이고, 013(그 요청의 데이터 없음)을 뺀 전부는 그룹 걸쇠를 검 —
// 인증 · 한도 · 점검 · 정의 안 된 오류를 가르지 않고 멈추는 쪽(남은 OpenDART 종목은 확인 불가, EDGAR 는 그대로).
const (
	dartStatusOK     = "000"
	dartStatusNoData = "013"
	// dartStatusLimit 은 OpenDART 문서의 「요청 제한 초과」임(표본에 없음 — 기존 시험도 「한도 · 합성」으로 둠). 걸쇠는 다른 status 와 같고,
	// 공시 한도(discLimit — D10 72)로 가르는 데에만 씀.
	dartStatusLimit = "020"
)

var dartStatusShape = regexp.MustCompile(`^[0-9]{3}$`)

// dartStatus 는 본문 status 판정의 유일한 자리임(JSON · XML 둘 다 여기로 옴).
func (c *discClient) dartStatus(endpoint, status string) error {
	if status == dartStatusOK {
		return nil
	}
	if !dartStatusShape.MatchString(status) {
		return discFail(&c.dart, endpoint, discReasonSchema, "status field")
	}
	if status != dartStatusNoData {
		c.dart.stopped = "dart_" + status
	}
	return discFail(&c.dart, endpoint, discReasonDartStatus, status)
}

// dartJSONBody 는 OpenDART JSON 엔드포인트 하나를 읽어 본문 status 판정 뒤 본문을 돌려줌(해석은 호출자 몫).
func (c *discClient) dartJSONBody(ctx context.Context, path string, q url.Values) ([]byte, error) {
	endpoint := dartHost + path
	body, err := c.get(ctx, &c.dart, dartHost, path, q)
	if err != nil {
		return nil, err
	}
	var head struct {
		Status *string `json:"status"`
	}
	if json.Unmarshal(body, &head) != nil || head.Status == nil {
		return nil, discFail(&c.dart, endpoint, discReasonSchema, "not json with status")
	}
	if err := c.dartStatus(endpoint, *head.Status); err != nil {
		return nil, err
	}
	return body, nil
}

// errUnmeasured 는 표본에 없는 모양을 만났다는 표지임 — 해석기가 fmt.Errorf("%w ...", errUnmeasured) 로 감쌈.
var errUnmeasured = errors.New("shape not in samples")

// discSchema 는 해석기 오류를 확인 불가로 바꿈(errUnmeasured 면 unmeasured_shape, 그 밖 schema).
// 해석기 오류 문구는 필드 이름 · 행 위치만 담고 본문 값은 담지 않음(서버가 요청 값을 되돌려 실어도 새지 않게).
func discSchema(g *discGroup, endpoint string, err error) error {
	reason := discReasonSchema
	if errors.Is(err, errUnmeasured) {
		reason = discReasonUnmeasured
	}
	return discFail(g, endpoint, reason, err.Error())
}
