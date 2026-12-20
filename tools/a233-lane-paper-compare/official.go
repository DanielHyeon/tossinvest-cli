package main

// official.go 는 공식 Open API 읽기 어댑터임(design D2·D3, tasks 3.10 의 공식 API 부분).
// 무엇을 하나: 그날 정규장 창(달력), 종목·지수 1분봉(개장 분 도달 증명), 종목·지수 일봉(백필)을 읽어 원문 10진 문자열 그대로 넘김.
// 무엇을 안 하나: 정규장 필터·체결 판정(session.go·minute.go 의 몫), 직전 값·일봉으로 빈 자리 채우기, 주문·계좌 경로.
// 실패는 오류가 아니라 결과의 Status·Reason 으로 돌려줌 — 호출자가 종목·날짜별로 「판정 불가」·「확인 불가」 를 기록해야 하므로.
// 오류(error) 반환은 호출자의 잘못된 입력(빈 종목·뒤집힌 창 등)과 취소된 ctx 뿐임 — 취소된 실행은 결과를 남기지 않고 멈춰야 함
// (한 번만 쓰는 날짜 디렉터리에 「확인 불가」 가 굳지 않게).
// 동시성은 지원하지 않음 — 도구는 단일 고루틴이고 시도 계수기에 잠금이 없음.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"

	paths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// officialReader 는 이 도구가 공식 클라이언트에서 쓰는 읽기 메서드만 모은 좁은 인터페이스임.
// 종목 1분봉은 StrictMinuteCandles(원문 문자열·계약 엄격 — 하네스 minute_coverage.go 와 같은 선택),
// 종목 일봉은 Candles, 지수 봉은 MarketIndicatorCandles, 정규장 창은 TypedMarketCalendar.
// 후보군(design D12)은 ListedStocks(종목 목록) · StockDetails(발행주식수) · Prices(순위용 현재가) — 셋 다 a235 · 시세 읽기 GET.
// 계좌 · 보유 · 주문 조회 메서드는 넣지 않음 — 메서드 집합은 safety_official_test.go 가 리터럴 목록과 같음으로 고정함.
type officialReader interface {
	StrictMinuteCandles(ctx context.Context, market, symbol string, count int, before string) (official.StrictMinutePage, error)
	Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error)
	MarketIndicatorCandles(ctx context.Context, symbol, interval string, count int, before string) (domain.MarketIndicatorCandles, error)
	TypedMarketCalendar(ctx context.Context, country, date string) (official.MarketCalendarResponse, error)
	ListedStocks(ctx context.Context, q official.ListedStocksQuery) ([]official.ListedStock, error)
	StockDetails(ctx context.Context, symbols []string) ([]official.StockDetail, error)
	Prices(ctx context.Context, symbols []string) ([]domain.Quote, error)
}

var _ officialReader = (*official.Client)(nil)

const (
	officialStatusOK          = "ok"
	officialStatusUndecidable = "undecidable" // 판정 불가 — 응답은 받았으나 모자라거나 계약과 다름
	officialStatusUnconfirmed = "unconfirmed" // 확인 불가 — 요청을 못 했거나(호출 상한) 공식 API 가 오류를 돌려줌
	officialStatusClosed      = "closed"      // 휴장 — 달력의 today 가 요청 날짜가 아님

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
	officialReasonDateMissing       = "today_date_missing" // 달력 응답에 today.date 가 없음(빈 응답) — 휴장이 아니라 판정 불가
	officialReasonRegularOffDate    = "regular_market_off_date"
	officialReasonNoSessionBars     = "no_session_bars"
	officialReasonNoBarsAsOf        = "no_bars_as_of"
	officialReasonRateLimited       = "official_rate_limited" // 공식 API 의 429 — 일시 실패 걸쇠 + 그 실행의 남은 호출을 보내지 않음(blocked)
	officialReasonAuth              = "official_auth"
	officialReasonAuthStopped       = "official_auth_stopped"
	officialReasonTokenFailed       = "official_token_failed" // 토큰 발급 POST 가 401 · 403 밖의 이유로 실패(5xx · 4xx · 3xx · 전송 오류 · 토큰 없는 200) — 인증 걸쇠

	// officialPageSize 는 한 쪽 봉 수 상한(공식 문서 max 200 — candle_reads.go·strict_minute_candles.go).
	officialPageSize = 200
	// officialDailyAdjusted: 일봉은 수정주가(adjusted=true)로 읽음. 이평선·52주 고가는 오늘 가격과 같은 기준이어야 하고,
	// 분할이 있으면 비수정 이력은 가짜 이탈을 만듦. 하네스의 일봉 이력 측정(daily-depth-2026-12-07)도 true 였음.
	// 분봉은 StrictMinuteCandles 가 adjusted=false 로 고정함 — 오늘 분봉에서는 두 기준이 같음.
	officialDailyAdjusted = true
)

var officialKST = time.FixedZone("KST", 9*3600)

// officialAdapter 는 officialReader 위의 읽기 어댑터임. attempts 는 실행 전체 HTTP 시도 수, maxAttempts 는 그 상한(생성 시 주입).
// 시도는 공식 클라이언트의 AttemptObserver 로 셈 — 모든 읽기가 get → send → doRequest 를 거치고 doRequest 가 시도마다 관측자를 부름
// (StrictMinuteCandles 도 바깥 관측자를 이어 부름 — strict_minute_candles.go). 토큰 발급 POST 는 관측자를 거치지 않음 — 성공한 발급은 세지 않고,
// 실패한 발급은 errorOutcome 이 시도 1로 셈(tokenEnded — 리뷰 A①).
type officialAdapter struct {
	r           officialReader
	maxAttempts int
	attempts    int
	authStopped bool // 인증 실패 걸쇠 — 한 번 걸리면 그 뒤 모든 논리 호출을 서버 요청 없이 끝냄
	// transient 는 일시 실패 걸쇠임(첫 사유 기록). 호출 상한 · 429 · 5xx · 전송 오류 · IP 거절 · 분류 밖 오류는 다시 돌리면 받을 수 있는
	// 실패라, 한 번만 쓰는 단계 디렉터리에 「확인 불가」로 굳히지 않고 run 이 그 단계를 쓰지 않게 함(supply_official.go supply).
	// 4xx(401 밖) · 계약 거절은 다시 돌려도 같은 답이라 걸쇠를 걸지 않고 확인 불가 · 판정 불가로 기록함. 3xx 는 일시 실패(officialTransient).
	transient string
	// rateLimited 는 429 깃발임: 본 호출이 공식 API 의 429 를 한 번 받으면 서고, 그 뒤 논리 호출은 서버 요청 없이 끝남(blocked — design D10 153).
	// 그 단계는 일시 실패 걸쇠로 어차피 쓰지 않으므로 남은 호출은 한도에 걸린 서버를 더 두드릴 뿐임. 일시 실패 걸쇠(transient)와 따로 둔 까닭:
	// transient 는 「첫 사유」 만 담아서, 5xx 뒤에 온 429 를 가리지 못함. 창 확인 호출(calendarUnlatched)은 이 깃발도 되돌림.
	rateLimited bool
	// tokenEnded 는 「가장 최근에 보낸 HTTP 요청이 토큰 발급 POST 였는가」 임(run 이 기록 전송 sourceRecorder.tokenEnded 를 이음, nil 이면 모름 = 거짓).
	// 논리 호출이 오류로 끝났는데 마지막 요청이 토큰 POST 면 그 호출은 토큰 발급에서 끝난 것 — 발급이 됐다면 뒤에 GET 이 따라옴(client.go send).
	tokenEnded func() bool
}

// officialTransientReasons 는 일시 실패 걸쇠를 거는 사유임(officialErrorOutcome 의 사유 문자열).
var officialTransientReasons = map[string]bool{
	officialReasonRateLimited: true, "official_server": true, "official_transport": true,
	"official_ip_not_allowed": true, "official_canceled": true, "official_other": true,
}

// Transient 는 일시 실패 걸쇠의 첫 사유임(없으면 "").
func (a *officialAdapter) Transient() string { return a.transient }

func (a *officialAdapter) latchTransient(reason string) {
	if a.transient == "" {
		a.transient = reason
	}
}

func newOfficialAdapter(r officialReader, maxAttempts int) *officialAdapter {
	return &officialAdapter{r: r, maxAttempts: maxAttempts}
}

// Attempts 는 지금까지의 HTTP 시도 수 합계임(통합 로트가 inputs.json 에 적음).
func (a *officialAdapter) Attempts() int { return a.attempts }

// AuthStopped 는 인증 실패 걸쇠가 걸렸는지임(통합 로트가 실행을 멈추고 기록함).
func (a *officialAdapter) AuthStopped() bool { return a.authStopped }

// blocked 는 다음 논리 호출을 하지 말아야 하면 그 상태·사유를 돌려줌. 인증 걸쇠가 상한보다 먼저이고, 429 멈춤이 맨 뒤임.
func (a *officialAdapter) blocked() (string, string) {
	if a.authStopped {
		return officialStatusUnconfirmed, officialReasonAuthStopped
	}
	if a.capped() {
		a.latchTransient(officialReasonCallCap)
		return officialStatusUnconfirmed, officialReasonCallCap
	}
	// 429 를 받은 실행은 더 보내지 않음(맨 뒤 — 앞의 두 사유를 가리지 않게). 사유는 그대로 일시 실패라 그 단계는 쓰지 않음.
	if a.rateLimited {
		return officialStatusUnconfirmed, officialReasonRateLimited
	}
	return "", ""
}

// errorOutcome 은 officialErrorOutcome 의 분류(유일한 판정 자리)를 그대로 쓰고, 그 결과가 인증 실패면 걸쇠를 검.
// 사람 지시: 401 즉시 멈춤, 토큰 재발급 반복 금지 — 다음 호출마다 토큰 교환 POST 를 다시 보내지 않게 함.
// 토큰 발급에서 끝난 실패(리뷰 A①, 사람 결정 2026-12-21 「토큰 교환 실패도 호출 상한 포함 + 실행 걸쇠」)는 사유가 무엇이든(5xx · 4xx · 3xx ·
// 전송 오류 · 토큰 없는 200) 시도 1로 세고 인증 걸쇠를 검: 발급 POST 는 관측자 밖이라 호출 상한이 못 막고, 걸쇠가 없으면 남은 논리 호출마다
// 키 · 비밀키를 실은 POST 를 다시 보냄. 사유는 401 · 403 이면 official_auth 그대로, 그 밖은 official_token_failed.
func (a *officialAdapter) errorOutcome(err error) (string, string) {
	st, reason := officialErrorOutcome(err)
	if a.tokenEnded != nil && a.tokenEnded() {
		a.attempts++
		a.authStopped = true
		if reason != officialReasonAuth {
			st, reason = officialStatusUnconfirmed, officialReasonTokenFailed
		}
	}
	if reason == officialReasonAuth {
		a.authStopped = true
	}
	if officialTransient(reason) {
		a.latchTransient(reason)
	}
	// 429 깃발 — 걸쇠의 「첫 사유」 와 무관하게 섬(5xx 뒤의 429 도). 토큰 발급에서 끝난 429 는 위에서 인증 걸쇠가 멈춤.
	if reason == officialReasonRateLimited {
		a.rateLimited = true
	}
	return st, reason
}

// officialRedirectReason 은 3xx 응답의 사유 글자임(officialErrorOutcome 의 official_api_<code>).
var officialRedirectReason = regexp.MustCompile(`^official_api_3[0-9]{2}$`)

// officialTransient 는 사유가 일시 실패(걸쇠를 걸어 그 단계를 쓰지 않음)인지임 — 판정 한 곳(errorOutcome 과 창 확인 windowCall 이 같이 씀).
// 3xx: 도구는 리다이렉트를 따라가지 않으므로(run_cmd.go openRecordedOfficial, r1d2) 3xx 는 물은 것의 답이 아니라 길 안내임 — 점검 · 주소 이전처럼
// 다시 돌리면 받을 수 있는 실패로 보고, 한 번만 쓰는 단계에 「확인 불가」 로 굳히지 않음(리뷰 A③, 사람 결정 2026-12-21). 사유 글자는 그대로.
func officialTransient(reason string) bool {
	return officialTransientReasons[reason] || officialRedirectReason.MatchString(reason)
}

// capped 는 상한에 닿았는지임. 닿았으면 다음 논리 호출을 하지 않고 확인 불가로 끝냄(0 으로 채우지 않음).
// 검사는 논리 호출 앞에서만 하므로 한 논리 호출 안의 재시도로 상한을 넘을 수 있음 — send 의 401 재시도가 최대 2 번이라
// 논리 호출 하나는 최대 GET 3 시도(client.go send). 그래서 상한 초과는 많아야 2 시도임.
func (a *officialAdapter) capped() bool { return a.attempts >= a.maxAttempts }

// observe 는 ctx 에 시도 계수 관측자를 닮. also 가 있으면 같은 시도를 그쪽에도 넘김(원문 본문 받기용).
func (a *officialAdapter) observe(ctx context.Context, also func(official.AttemptTrace)) context.Context {
	return official.WithAttemptObserver(ctx, func(t official.AttemptTrace) {
		a.attempts++
		if also != nil {
			also(t)
		}
	})
}

// officialOpen 은 --config-dir 의 자격·토큰 캐시로 공식 클라이언트를 만듦(design D2).
// 빈 디렉터리는 거부함 — 기본 경로로 떨어지면 엔진 토큰 캐시와 섞여 토큰 전쟁이 남.
// 토큰 캐시 파일이 없으면 거부함 — 새 캐시를 만들면 같은 키에 둘째 캐시가 생김(하네스 minute_coverage.go 와 같은 규칙).
// 오류 문구에는 경로만 싣고 파일 내용·해석 오류 본문은 싣지 않음.
// opts 는 run 이 응답 기록 전송(sourceRecorder)을 끼우는 자리임 — 검사를 다 통과한 뒤에만 클라이언트 생성에 넘김.
func officialOpen(configDir string, opts ...official.Option) (*official.Client, error) {
	if configDir == "" {
		return nil, errors.New("a233: --config-dir 필수(기본 경로 금지)")
	}
	// 엔진 기본 설정 디렉터리를 가리키면 거부 — 엔진 키를 쓰면 같은 키의 토큰 캐시가 둘이 되어 토큰 전쟁이 남(문서화된 사고).
	// 심링크·끝 슬래시·상대 경로로 같은 곳을 가리켜도 같게 봄. 기본 디렉터리를 계산 못 하면 같은지 모르므로 거부(fail-closed).
	def, err := paths.Resolve("", "")
	if err != nil {
		return nil, errors.New("a233: 엔진 기본 설정 디렉터리를 계산하지 못해 거부")
	}
	if officialSameDir(configDir, def.ConfigDir) {
		return nil, fmt.Errorf("a233: --config-dir %s 는 엔진 기본 설정 디렉터리임 — 별도 키 디렉터리를 쓸 것", configDir)
	}
	credFile, tokenFile, err := paths.OpenAPI(configDir)
	if err != nil {
		return nil, fmt.Errorf("a233: 공식 API 경로 계산 실패: %w", err)
	}
	if fi, err := os.Stat(tokenFile); err != nil || !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("a233: 토큰 캐시 %s 없음 — 새 캐시를 만들지 않음", tokenFile)
	}
	// 환경변수 키는 무시하고 파일 키만 씀(하네스와 같음) — 엔진 키가 환경에 있어도 섞이지 않게 함.
	creds, err := official.LoadCredentials(func(string) string { return "" }, credFile)
	if err != nil || creds == nil || creds.APIKey == "" || creds.SecretKey == "" {
		return nil, fmt.Errorf("a233: 자격 파일 %s 를 읽지 못함", credFile)
	}
	return official.New(*creds, tokenFile, opts...), nil
}

// officialSameDir 은 두 경로가 같은 디렉터리인지임(절대 경로 → 심링크 풀기 → 정리). 풀 수 없는 경로(없는 디렉터리)는 정리한 절대 경로로 비교.
func officialSameDir(a, b string) bool {
	canon := func(p string) string {
		abs, err := filepath.Abs(p)
		if err != nil {
			return filepath.Clean(p)
		}
		if r, err := filepath.EvalSymlinks(abs); err == nil {
			return r
		}
		return abs
	}
	return canon(a) == canon(b)
}

// officialMinuteRequest 는 하루 1분봉 읽기 요청임. 창은 호출자가 달력에서 계산해 줌
// (KR 은 달력 끝 T 의 T+1분 이름표까지 — design D4, US 는 (시작, 끝] 이름표).
type officialMinuteRequest struct {
	Index                 bool   // 참: 지수(MarketIndicatorCandles), 거짓: 종목(StrictMinuteCandles)
	Market                string // 종목 읽기의 통화·종목 문법 검사용 "KR"|"US"
	Symbol                string
	FirstLabel, LastLabel time.Time // 그날 정규장 첫·마지막 이름표(봉이 닫히는 시각)
	MaxPages              int
}

// officialMinuteResult 는 하루 1분봉 읽기 결과임. ok 일 때만 Bars 가 있음 — 판정 불가·확인 불가면 받은 일부 봉도 넘기지 않음.
type officialMinuteResult struct {
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Bars   []Bar  `json:"bars,omitempty"`
	Pages  int    `json:"pages"`
}

// Minute 은 before = 마지막 정규장 이름표 다음 분에서 시작해 거꾸로 읽음(design D3). 받은 봉의 가장 이른 이름표가
// 정규장 첫 이름표 이하이고 정규장 창 [첫, 마지막 이름표] 안 봉이 하나 이상일 때만 「도달」(ok) — 전날 봉만이면 no_session_bars. 시간외 봉도 버리지 않고 넘김 — 정규장 필터는 session.go 의 몫.
// 0거래량 자리채움 봉도 봉이므로 도달로 셈 — 체결 여부는 minute.go 의 몫.
func (a *officialAdapter) Minute(ctx context.Context, req officialMinuteRequest) (officialMinuteResult, error) {
	if req.Symbol == "" || req.FirstLabel.IsZero() || req.LastLabel.Before(req.FirstLabel) || req.MaxPages < 1 {
		return officialMinuteResult{}, fmt.Errorf("a233: bad minute request %q %s..%s pages=%d",
			req.Symbol, req.FirstLabel.Format(time.RFC3339), req.LastLabel.Format(time.RFC3339), req.MaxPages)
	}
	if !req.Index && req.Market != "KR" && req.Market != "US" {
		return officialMinuteResult{}, fmt.Errorf("a233: bad minute market %q", req.Market)
	}
	beforeAt := req.LastLabel.Add(time.Minute)
	before := beforeAt.In(officialKST).Format(time.RFC3339) // 공식 시각과 같은 +09:00 표기(엄격 리더는 숫자 오프셋만 받음)
	merged := officialBars{}
	res := officialMinuteResult{}
	fail := func(status, reason string) (officialMinuteResult, error) {
		return officialMinuteResult{Status: status, Reason: reason, Pages: res.Pages}, nil
	}
	for {
		if res.Pages == req.MaxPages {
			return fail(officialStatusUndecidable, officialReasonPageCap)
		}
		p := a.minutePage(ctx, req, before)
		if err := ctx.Err(); err != nil {
			return officialMinuteResult{}, err
		}
		if p.status != "" {
			return fail(p.status, p.reason)
		}
		res.Pages++
		if len(p.bars) == 0 {
			return fail(officialStatusUndecidable, officialReasonEmptyPage)
		}
		prevOldest := merged.oldest
		if reason := merged.add(p.bars, beforeAt); reason != "" {
			return fail(officialStatusUndecidable, reason)
		}
		// 개장 분 도달 증명 — 이 쪽까지 받은 봉 중 가장 이른 것이 정규장 첫 이름표 이하이고, 정규장 창 [첫, 마지막 이름표] 안 봉이
		// 하나 이상. 둘째가 없으면 전날 봉만 온 것(오늘 봉 미게시·잘못된 날짜)이라 도달이 아님. 창 안 모든 분 연속은 요구하지 않음
		// (US 는 거래 없는 분이 빠져 오는 것이 정상).
		if !merged.oldest.After(req.FirstLabel) {
			if !merged.anyWithin(req.FirstLabel, req.LastLabel) {
				return fail(officialStatusUndecidable, officialReasonNoSessionBars)
			}
			res.Status, res.Bars = officialStatusOK, merged.sorted()
			return res, nil
		}
		// 새 쪽이 더 이른 봉을 하나도 보태지 못하면 같은 자리를 맴도는 것임.
		if !prevOldest.IsZero() && !merged.oldest.Before(prevOldest) {
			return fail(officialStatusUndecidable, officialReasonNoProgress)
		}
		if p.terminal {
			return fail(officialStatusUndecidable, officialReasonHistoryEnd)
		}
		next, err := time.Parse(time.RFC3339, p.next)
		if err != nil {
			return fail(officialStatusUndecidable, officialReasonBadPage)
		}
		// 커서는 이번 before 보다 엄격히 이르러야 함 — 아니면 다음 쪽이 같은 자리에서 다시 시작함.
		if !next.Before(beforeAt) {
			return fail(officialStatusUndecidable, officialReasonNoProgress)
		}
		before, beforeAt = p.next, next
	}
}

type officialPage struct {
	bars           []Bar
	next           string
	terminal       bool
	status, reason string // 비어 있지 않으면 이 쪽은 실패
}

func (a *officialAdapter) minutePage(ctx context.Context, req officialMinuteRequest, before string) officialPage {
	if req.Index {
		return a.rawPage(ctx, officialPageSize, func(ctx context.Context) error {
			_, err := a.r.MarketIndicatorCandles(ctx, req.Symbol, "1m", officialPageSize, before)
			return err
		})
	}
	if st, reason := a.blocked(); st != "" {
		return officialPage{status: st, reason: reason}
	}
	p, err := a.r.StrictMinuteCandles(a.observe(ctx, nil), req.Market, req.Symbol, officialPageSize, before)
	if err != nil {
		st, reason := a.errorOutcome(err)
		return officialPage{status: st, reason: reason}
	}
	bars := make([]Bar, len(p.Candles))
	for i, c := range p.Candles {
		bars[i] = Bar{Timestamp: c.Timestamp, Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume}
	}
	return officialPage{bars: bars, next: p.NextBefore, terminal: p.Terminal}
}

// officialRawCandle 은 공식 봉 하나의 원문임. 포인터라 열쇠가 없거나 null 인 것을 가려냄, 문자열이 아닌 값(숫자)은 해석 오류.
// 어댑터는 값의 10진 형식을 검증하지 않음 — 받는 층이 처리함: 분봉(session.go)은 그 봉만 버리고 minute_invalid 로 남김, 일봉(regime.go)은 parseDecimal 이 거절함.
type officialRawCandle struct {
	Timestamp  *string `json:"timestamp"`
	OpenPrice  *string `json:"openPrice"`
	HighPrice  *string `json:"highPrice"`
	LowPrice   *string `json:"lowPrice"`
	ClosePrice *string `json:"closePrice"`
	Volume     *string `json:"volume"`
}

type officialRawPage struct {
	Result *struct {
		Candles    *[]officialRawCandle `json:"candles"`
		NextBefore *string              `json:"nextBefore"`
	} `json:"result"`
}

// rawPage 는 float 로만 값을 주는 공식 메서드(Candles·MarketIndicatorCandles)를 부르되, 그 호출의 마지막 HTTP 시도 본문을
// AttemptObserver 로 받아 원문 문자열로 다시 읽음(하네스 minute_coverage.go 의 daily 와 같은 방법). 공식 클라이언트가 해석한
// 바로 그 본문이라 두 해석이 서로 다른 바이트를 보지 않음. 관측자를 못 받았으면(가짜 reader 등) 판정 불가.
func (a *officialAdapter) rawPage(ctx context.Context, count int, call func(context.Context) error) officialPage {
	if st, reason := a.blocked(); st != "" {
		return officialPage{status: st, reason: reason}
	}
	var body []byte
	code, seen := 0, false
	traced := a.observe(ctx, func(t official.AttemptTrace) { body, code, seen = t.Body, t.StatusCode, true })
	if err := call(traced); err != nil {
		st, reason := a.errorOutcome(err)
		return officialPage{status: st, reason: reason}
	}
	if !seen || code < 200 || code >= 300 {
		return officialPage{status: officialStatusUndecidable, reason: officialReasonRawBodyMissing}
	}
	return officialParsePage(body, count)
}

// officialParsePage 는 봉 응답 본문 하나를 원문 문자열 쪽으로 읽음(rawPage 의 해석 부분 — 백테스트 받기가 저장해 둔 쪽 본문을 같은 규칙으로 다시 읽음).
// 모양이 계약과 다르면(result · candles 없음, 봉 수 초과, 빈 커서, 빈 값) 판정 불가 bad_page.
func officialParsePage(body []byte, count int) officialPage {
	var raw officialRawPage
	if err := json.Unmarshal(body, &raw); err != nil || raw.Result == nil || raw.Result.Candles == nil || len(*raw.Result.Candles) > count {
		return officialPage{status: officialStatusUndecidable, reason: officialReasonBadPage}
	}
	out := officialPage{terminal: raw.Result.NextBefore == nil}
	if !out.terminal {
		if *raw.Result.NextBefore == "" {
			return officialPage{status: officialStatusUndecidable, reason: officialReasonBadPage}
		}
		out.next = *raw.Result.NextBefore
	}
	for _, c := range *raw.Result.Candles {
		fields := []*string{c.Timestamp, c.OpenPrice, c.HighPrice, c.LowPrice, c.ClosePrice, c.Volume}
		for _, f := range fields {
			if f == nil || *f == "" {
				return officialPage{status: officialStatusUndecidable, reason: officialReasonBadPage}
			}
		}
		out.bars = append(out.bars, Bar{Timestamp: *c.Timestamp, Open: *c.OpenPrice, High: *c.HighPrice,
			Low: *c.LowPrice, Close: *c.ClosePrice, Volume: *c.Volume})
	}
	return out
}

// officialBars 는 여러 쪽의 봉을 이름표(순간) 하나에 하나로 모음.
type officialBars struct {
	byAt   map[int64]officialTimedBar
	oldest time.Time
}

type officialTimedBar struct {
	at  time.Time
	bar Bar
}

// add 는 한 쪽의 봉을 보탬. 이름표가 분 경계가 아니거나 upper(이번 쪽의 포함 상한)보다 늦으면 계약 위반(bad_page),
// 같은 이름표가 다시 오면 값이 같을 때만 하나로 — 다르면 어느 쪽이 맞는지 고르지 않고 duplicate_conflict.
func (m *officialBars) add(bars []Bar, upper time.Time) string {
	if m.byAt == nil {
		m.byAt = map[int64]officialTimedBar{}
	}
	for _, b := range bars {
		at, err := time.Parse(time.RFC3339, b.Timestamp)
		if err != nil || at.Second() != 0 || at.Nanosecond() != 0 || (!upper.IsZero() && at.After(upper)) {
			return officialReasonBadPage
		}
		if prev, dup := m.byAt[at.Unix()]; dup {
			if prev.bar != b {
				return officialReasonDuplicateConflict
			}
			continue
		}
		m.byAt[at.Unix()] = officialTimedBar{at: at, bar: b}
		if m.oldest.IsZero() || at.Before(m.oldest) {
			m.oldest = at
		}
	}
	return ""
}

// anyWithin 은 [from, to](양끝 포함) 안의 봉이 하나라도 있는지임.
func (m *officialBars) anyWithin(from, to time.Time) bool {
	for _, b := range m.byAt {
		if !b.at.Before(from) && !b.at.After(to) {
			return true
		}
	}
	return false
}

func (m *officialBars) timed() []officialTimedBar {
	out := make([]officialTimedBar, 0, len(m.byAt))
	for _, b := range m.byAt {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].at.Before(out[j].at) })
	return out
}

func (m *officialBars) sorted() []Bar {
	t := m.timed()
	out := make([]Bar, len(t))
	for i, b := range t {
		out[i] = b.bar
	}
	return out
}

// officialDailyBar 는 일봉 하나의 원문 문자열 전부임(officialDailyBars 로 DailyBar 로 변환).
// 어댑터는 값의 10진 형식을 검증하지 않음 — 받는 층의 parseDecimal(regime.go · rules.go)이 거절함.
type officialDailyBar struct {
	Timestamp string `json:"timestamp"`
	Open      string `json:"open"`
	High      string `json:"high"`
	Low       string `json:"low"`
	Close     string `json:"close"`
	Volume    string `json:"volume"`
}

// officialDailyRequest 는 일봉 읽기 요청임. 평소는 Want 가 작아 1쪽, 최초 백필은 Want=250 이라 200 + 50 두 쪽(design D3).
type officialDailyRequest struct {
	Index    bool   // 참: 지수(MarketIndicatorCandles 1d), 거짓: 종목·ETF(Candles 1d)
	Market   string // 봉 날짜를 정하는 시장 "KR"|"US"
	Symbol   string
	AsOf     string // 그 시장 현지 날짜 YYYY-MM-DD(필수)
	Want     int
	MaxPages int
}

// officialDailyResult 는 일봉 읽기 결과임. HistoryEnd 는 Want 전에 이력이 끝났다는 뜻(신규 상장 등) — 봉 수 부족 판정은 국면 쪽 몫.
// LatestDate 는 남긴 봉 중 가장 새 봉의 그 시장 현지 날짜임 — 낡음·당일 누락 판정은 호출자 몫.
type officialDailyResult struct {
	Status     string             `json:"status"`
	Reason     string             `json:"reason,omitempty"`
	Bars       []officialDailyBar `json:"bars,omitempty"`
	Pages      int                `json:"pages"`
	HistoryEnd bool               `json:"history_end,omitempty"`
	LatestDate string             `json:"latest_date,omitempty"`
}

// Daily 는 최신부터 거꾸로 AsOf 이하 봉이 Want 개에 닿을 때까지 읽음. 쪽 크기는 늘 최대(200)임.
func (a *officialAdapter) Daily(ctx context.Context, req officialDailyRequest) (officialDailyResult, error) {
	if req.Symbol == "" || req.Want < 1 || req.MaxPages < 1 || !officialValidDate(req.AsOf) || (req.Market != "KR" && req.Market != "US") {
		return officialDailyResult{}, fmt.Errorf("a233: bad daily request %q market=%q asof=%q want=%d pages=%d",
			req.Symbol, req.Market, req.AsOf, req.Want, req.MaxPages)
	}
	s, ok := markets[Market(req.Market)] // 시장 시간대는 로트 1a 의 시장 표 한 곳에서 읽음
	if !ok {
		return officialDailyResult{}, fmt.Errorf("a233: unknown market %q", req.Market)
	}
	// 봉 날짜는 그 시장 시간대로 봄(로트 0 dailyCloses 와 같은 규칙). AsOf 뒤 봉은 버림 — 빠진 날을 나중에 메울 때
	// 최신 쪽에 섞여 오는 미래 봉(look-ahead)을 막음. Want 는 남긴 봉으로 셈.
	// 쪽마다 늘 최대 크기로 받고 결과는 AsOf 이하 봉 중 가장 새 Want 개로 자름 — 호출 하나가 쪽 하나라 호출 수는 늘지 않고,
	// AsOf 가 며칠 늦어도 버릴 봉이 쪽을 다 먹지 않음. 한계: AsOf 가 약 200 거래일 넘게 과거면(백테스트) 여전히 쪽을 소모함.
	// 첫 before 를 AsOf 로 두려면 일봉 before 의 의미(배타인지·임의 시각을 받는지)를 tasks 5.2 에서 실측해야 함.
	localDate := func(b officialTimedBar) string { return b.at.In(s.loc).Format("2006-01-02") }
	kept := func(m *officialBars) []officialTimedBar {
		var out []officialTimedBar
		for _, b := range m.timed() {
			if localDate(b) <= req.AsOf {
				out = append(out, b)
			}
		}
		return out
	}
	merged := officialBars{}
	res := officialDailyResult{}
	fail := func(status, reason string) (officialDailyResult, error) {
		return officialDailyResult{Status: status, Reason: reason, Pages: res.Pages}, nil
	}
	before := ""
	var beforeAt time.Time
	for len(kept(&merged)) < req.Want {
		if res.Pages == req.MaxPages {
			return fail(officialStatusUndecidable, officialReasonPageCap)
		}
		count := officialPageSize
		p := a.rawPage(ctx, count, func(ctx context.Context) error {
			if req.Index {
				_, err := a.r.MarketIndicatorCandles(ctx, req.Symbol, "1d", count, before)
				return err
			}
			_, err := a.r.Candles(ctx, req.Symbol, "1d", count, before, officialDailyAdjusted)
			return err
		})
		if err := ctx.Err(); err != nil {
			return officialDailyResult{}, err
		}
		if p.status != "" {
			return fail(p.status, p.reason)
		}
		res.Pages++
		if len(p.bars) == 0 {
			return fail(officialStatusUndecidable, officialReasonEmptyPage)
		}
		prevOldest, prevN := merged.oldest, len(merged.byAt)
		if reason := merged.add(p.bars, beforeAt); reason != "" {
			return fail(officialStatusUndecidable, reason)
		}
		if len(merged.byAt) == prevN || (!prevOldest.IsZero() && !merged.oldest.Before(prevOldest)) {
			return fail(officialStatusUndecidable, officialReasonNoProgress)
		}
		if p.terminal {
			res.HistoryEnd = len(kept(&merged)) < req.Want // Want 를 채운 마지막 쪽이 이력 끝이면 이력 부족이 아님
			break
		}
		next, err := time.Parse(time.RFC3339, p.next)
		if err != nil {
			return fail(officialStatusUndecidable, officialReasonBadPage)
		}
		if !beforeAt.IsZero() && !next.Before(beforeAt) {
			return fail(officialStatusUndecidable, officialReasonNoProgress)
		}
		before, beforeAt = p.next, next
	}
	bars := kept(&merged)
	if len(bars) == 0 {
		return fail(officialStatusUndecidable, officialReasonNoBarsAsOf)
	}
	if len(bars) > req.Want {
		bars = bars[len(bars)-req.Want:] // 가장 새 Want 개 — 가장 옛 쪽을 자름
	}
	for _, b := range bars {
		x := b.bar // 필드별로 옮김 — Bar 정의(로트 0)가 바뀌어도 타입 변환이 조용히 깨지지 않게 함
		res.Bars = append(res.Bars, officialDailyBar{Timestamp: x.Timestamp, Open: x.Open, High: x.High, Low: x.Low, Close: x.Close, Volume: x.Volume})
	}
	res.LatestDate = localDate(bars[len(bars)-1])
	res.Status = officialStatusOK
	return res, nil
}

// officialDailyBars 는 국면 판정(regime.go)·레인 규칙(rules.go)이 받는 DailyBar 로 바꿈 — 규칙이 시가·고가·저가·거래량을
// 해석하므로 여섯 필드를 다 옮김.
func officialDailyBars(bars []officialDailyBar) []DailyBar {
	out := make([]DailyBar, len(bars))
	for i, b := range bars {
		out[i] = DailyBar{Timestamp: b.Timestamp, Open: b.Open, High: b.High, Low: b.Low, Close: b.Close, Volume: b.Volume}
	}
	return out
}

// officialSessionDay 는 그날 정규장 창임(달력 regularMarket 의 시작·끝 그대로).
type officialSessionDay struct {
	Date                string    `json:"date"`
	RegularStart        time.Time `json:"regular_start"`
	RegularEnd          time.Time `json:"regular_end"`
	PreviousBusinessDay string    `json:"previous_business_day,omitempty"`
	NextBusinessDay     string    `json:"next_business_day,omitempty"`
}

type officialCalendarResult struct {
	Status string             `json:"status"`
	Reason string             `json:"reason,omitempty"`
	Day    officialSessionDay `json:"day"`
}

var officialDate = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// officialValidDate 는 YYYY-MM-DD 형식이고 실제 있는 날짜인지임.
func officialValidDate(date string) bool {
	d, err := time.Parse("2006-01-02", date)
	return officialDate.MatchString(date) && err == nil && d.Format("2006-01-02") == date
}

// Calendar 는 그날 정규장 창을 공식 달력에서 받음(design D3 — 조기 폐장·지연 개장).
// today.date 가 요청 날짜가 아니면 휴장, regularMarket 이 없거나 뒤집혀 있으면 판정 불가 — 기본 창으로 대신하지 않음.
func (a *officialAdapter) Calendar(ctx context.Context, country, date string) (officialCalendarResult, error) {
	if country != "KR" && country != "US" {
		return officialCalendarResult{}, fmt.Errorf("a233: bad calendar country %q", country)
	}
	if !officialValidDate(date) {
		return officialCalendarResult{}, fmt.Errorf("a233: bad calendar date %q", date)
	}
	s, ok := markets[Market(country)]
	if !ok {
		return officialCalendarResult{}, fmt.Errorf("a233: unknown market %q", country)
	}
	if st, reason := a.blocked(); st != "" {
		// 취소된 실행은 상한 결과도 남기지 않음 — Minute·Daily 와 같게 오류로 멈춤.
		if err := ctx.Err(); err != nil {
			return officialCalendarResult{}, err
		}
		return officialCalendarResult{Status: st, Reason: reason}, nil
	}
	resp, err := a.r.TypedMarketCalendar(a.observe(ctx, nil), country, date)
	if cerr := ctx.Err(); cerr != nil {
		return officialCalendarResult{}, cerr
	}
	if err != nil {
		st, reason := a.errorOutcome(err)
		return officialCalendarResult{Status: st, Reason: reason}, nil
	}
	if resp.Today.Date == "" {
		// today.date 가 없는 응답(빈 본문 {} 포함)은 「다른 날짜를 답함 = 휴장」 이 아님 — 휴장으로 읽으면 지난 거래일을 휴장으로 건너뜀
		// (supply_official.go calendar 가 Holiday 로 적음). 판정 불가로 둠(리뷰 A⑧, 사람 결정 2026-12-21). 불일치 검사보다 앞.
		return officialCalendarResult{Status: officialStatusUndecidable, Reason: officialReasonDateMissing}, nil
	}
	if resp.Today.Date != date {
		return officialCalendarResult{Status: officialStatusClosed, Reason: officialReasonDateMismatch}, nil
	}
	// KR 정규장은 integrated 아래, US 는 today 바로 아래에 있음(OpenAPI KrMarketDay·UsMarketDay, scheduler adaptCalendarDay 와 같은 갈래).
	// 반대쪽 자리의 창은 보지 않음 — 다른 갈래의 창을 그 나라 창으로 쓰지 않으려는 것.
	rm := resp.Today.RegularMarket
	if country == "KR" {
		rm = nil
		if resp.Today.Integrated != nil {
			rm = resp.Today.Integrated.RegularMarket
		}
	}
	if rm == nil {
		return officialCalendarResult{Status: officialStatusUndecidable, Reason: officialReasonRegularMissing}, nil
	}
	if rm.StartTime.IsZero() || !rm.EndTime.After(rm.StartTime) {
		return officialCalendarResult{Status: officialStatusUndecidable, Reason: officialReasonRegularInvalid}, nil
	}
	// 창의 시작·끝이 그 시장 현지 날짜로 요청 날짜 안이어야 함(scheduler adaptCalendarDay 와 같은 기준).
	if rm.StartTime.In(s.loc).Format("2006-01-02") != date || rm.EndTime.In(s.loc).Format("2006-01-02") != date {
		return officialCalendarResult{Status: officialStatusUndecidable, Reason: officialReasonRegularOffDate}, nil
	}
	return officialCalendarResult{Status: officialStatusOK, Day: officialSessionDay{
		Date: date, RegularStart: rm.StartTime, RegularEnd: rm.EndTime,
		PreviousBusinessDay: resp.PreviousBusinessDay.Date, NextBusinessDay: resp.NextBusinessDay.Date,
	}}, nil
}

// calendarUnlatched 는 일시 실패 걸쇠를 남기지 않는 달력 호출임(r1j 창 확인 전용 — design D10 135 (바)): 창 확인 구간의 일시 실패 · 상한이 걸쇠를 걸면
// 그 실행이 쓰는 단계가 통째로 버려져 「200회를 한 번에 성공해야 하는 구조」 가 되므로, 부르기 전 걸쇠 값으로 되돌림. 인증 걸쇠 · 시도 수 · 결과는 Calendar 그대로.
// Calendar 자신(본 호출)의 걸쇠 동작은 바꾸지 않음. 429 깃발(rateLimited)도 같이 되돌림 — 창 확인의 429 는 windowCall 이 스스로 멈춤.
func (a *officialAdapter) calendarUnlatched(ctx context.Context, country, date string) (officialCalendarResult, error) {
	before, limited := a.transient, a.rateLimited
	res, err := a.Calendar(ctx, country, date)
	a.transient, a.rateLimited = before, limited
	return res, err
}

var officialRefusalReason = regexp.MustCompile(`^[A-Z0-9_]{1,40}$`)

// officialErrorOutcome 은 공식 클라이언트 오류를 분류 코드로만 바꿈. err.Error() 는 싣지 않음 — APIError 는 응답 본문을,
// 전송 오류(*url.Error)는 질의 문자열이 붙은 URL 을 담기 때문(design D2). 엄격 리더의 계약 거절은 응답을 받은 것이라 판정 불가.
func officialErrorOutcome(err error) (string, string) {
	var refusal *official.StrictMinuteCandlesError
	var apiErr *official.APIError
	switch {
	case errors.As(err, &refusal):
		if officialRefusalReason.MatchString(refusal.Reason) {
			return officialStatusUndecidable, "official_contract:" + refusal.Reason
		}
		return officialStatusUndecidable, "official_contract"
	case errors.As(err, &apiErr):
		if apiErr.Code == 401 {
			return officialStatusUnconfirmed, officialReasonAuth
		}
		return officialStatusUnconfirmed, "official_api_" + strconv.Itoa(apiErr.Code)
	case errors.Is(err, official.ErrRateLimited):
		return officialStatusUnconfirmed, "official_rate_limited"
	case errors.Is(err, official.ErrIPNotAllowed):
		return officialStatusUnconfirmed, "official_ip_not_allowed"
	case errors.Is(err, official.ErrAuth): // 토큰 교환 실패(401·403)도 여기로 옴 — token.go exchange 가 classifyStatus 를 씀
		return officialStatusUnconfirmed, officialReasonAuth
	case errors.Is(err, official.ErrServer):
		return officialStatusUnconfirmed, "official_server"
	case errors.Is(err, official.ErrTransport):
		return officialStatusUnconfirmed, "official_transport"
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return officialStatusUnconfirmed, "official_canceled"
	}
	return officialStatusUnconfirmed, "official_other"
}
