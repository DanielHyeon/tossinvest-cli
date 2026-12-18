package console

// a241_buy_order.go — 콘솔 지정가 매수(change a241 L3, design D6 · spec console-pre-buy-order). 주문 경로라 High-risk 임.
//
// 콘솔이 내는 주문은 이 파일의 두 route 뒤 한 종류뿐임: 매수 · 지정가 · 양의 정수 주 수.
//
//	POST /buy-check/preview   확인 화면 — 상태를 바꾸지 않고 1회용 · 5분 확인 표지를 발급(서버 메모리)
//	POST /buy-check/confirm   확정 — 그 표지로만 발주. 아래 순서의 검사 하나라도 실패하면 브로커 호출 0
//
// 확정의 검사 순서(D6-4 · 4a): [바깥 게이트] 세션 · POST · same-origin(원격) · 폼 형식 · CSRF(c.mutating — 기존 상태 변경 route 와 같음)
// → 토글 → 주문 peer 허용 목록 → 실계좌 검증 중 아님 → 표지(존재 · 1회 · 만료) → 매수 · 지정가 → 표지 해시(확인 화면과 같은 값)
// → 종목명 있음 → 시장 KR/US → 지금 다시 계산한 상태가 「판정 못 함」 아님 → 양의 정수 주 수 → 호가 단위
// → 원화 총액(US 는 지금 환율 원 단위 올림, 표지 값과 큰 쪽) → 1회 ≤ 300만 원 → 하루 누적(KST 달력 날짜, 접수분) + 이번 ≤ 5,000만 원
// → 계정 공유 rate budget 결속 → 발주 전 기록 한 줄(실패면 거부) → 발주 → 결과 기록 한 줄.
//
// 콘솔은 파일을 쓰지 않음(static_test.go): 기록 파일의 읽기 · 덧붙이기와 발주는 cmd/tossctl 이 채우는 BuyLimitDesk 가 함.
// 기록 줄의 모양 · 하루 누적 셈은 이 파일의 순수 함수라 시험이 경계를 직접 잼.

import (
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/verifylive"
)

// BuyLimitDesk 는 콘솔 지정가 매수의 유일한 주문 능력임 — cmd/tossctl 이 채움.
//
// Submit 이 받는 DeskTicket 에는 방향 · 주문 종류 칸이 없음: 매수 · 지정가는 cmd/tossctl 쪽이 상수로 정하므로
// 이 seam 으로는 매도 · 시장가 · 정정 · 취소를 표현할 수 없음(static_test.go consoleCapabilities 가 메서드 집합을 고정).
type BuyLimitDesk interface {
	// Settings 는 토글 · 주문 peer 목록 · trading 게이트 상태를 요청마다 운영 설정에서 읽음.
	Settings() (DeskSettings, error)
	// Ledger 는 콘솔 매수 기록 파일의 줄 전부임(파일 없음 = 빈 목록). 읽기 실패는 오류 — 누적을 모르면 내지 않음.
	Ledger() ([]string, error)
	// Append 는 기록 한 줄을 덧붙이고 디스크에 내림(fsync). 실패면 오류.
	Append(line string) error
	// Ready 는 발주할 클라이언트가 계정 공유 rate budget 에 결속돼 있는지 확인함 — 아니거나 모르면 오류.
	Ready(ctx context.Context) error
	// Submit 은 지정가 매수 한 건을 기존 trading.Service.Place 게이트 → 공식 Open API 로 냄. Sent 는 브로커에 요청을 보냈는지임.
	Submit(ctx context.Context, ticket DeskTicket) (DeskReceipt, error)
}

// DeskSettings 는 운영 설정 console.buy_order 와 trading 게이트임.
type DeskSettings struct {
	Enabled bool
	// AllowedPeers 는 주문할 수 있는 접속 IP(정확한 주소) — 비면 루프백만.
	AllowedPeers []string
	// TradingOpen 은 trading.place · trading.allow_live_order_actions 가 둘 다 켜짐임(콘솔은 이 둘을 바꾸지 않음 — 보이기만).
	TradingOpen bool
}

// DeskTicket 은 발주 한 건임 — 매수 · 지정가는 고정이라 칸이 없음.
type DeskTicket struct {
	Market string // "KR" | "US"
	Symbol string
	Shares int64
	// Price 는 호가 단위에 맞는 십진 원문(KR 원 · US 달러)임.
	Price string
	// Key 는 확인 표지 발급 때 만든 멱등 키 — 브로커 요청의 clientOrderId 로 실림(두 번 눌림 · 재시도가 같은 주문으로 접힘).
	Key string
}

// DeskReceipt 는 발주 결과임. Number 는 브로커 주문 번호, Sent 는 요청이 브로커로 나갔는지(오류여도 나갔으면 접수 여부를 모름),
// Rejected 는 브로커가 명시적으로 거절했다는 응답을 받았음(접수 안 됨이 확실 — 하루 누적에서 뺌, 사람 결정 D1-9 2번).
type DeskReceipt struct {
	Number   string
	Sent     bool
	Rejected bool
}

const (
	// buyTicketTTL 은 확인 표지 수명임(D6-3 — 5분). 정확히 5분이 지나면 만료.
	buyTicketTTL = 5 * time.Minute
	// buyTicketCap 은 메모리에 두는 표지 수 상한임 — 넘으면 발급을 거부(지우지 않음 — 모르는 표지를 만들지 않음).
	buyTicketCap = 64
	// buySubmitTimeout 은 발주 한 건의 상한임. 요청이 끊겨도 발주는 끊지 않음(context.WithoutCancel) — 반쯤 보낸 주문을 남기지 않게.
	buySubmitTimeout = 30 * time.Second
	// buyReadyTimeout 은 rate budget 결속 확인의 상한임.
	buyReadyTimeout = 10 * time.Second
	// buyKeyPrefix 는 콘솔 멱등 키의 머리임 — 기록 · 브로커 화면에서 콘솔 주문을 가려냄.
	buyKeyPrefix = "a241c-"
	// buyKeyWindow 는 같은 주문 내용이 같은 멱등 키를 받는 창임(사람 결정 D1-9 3번 — 브로커 멱등 키 유효 10분과 같음).
	buyKeyWindow = 10 * time.Minute
	// buyKeyEdge 는 칸 끝 여유임 — 칸이 이만큼 안 남았으면 그 키로 내지 않음(브로커 시계와의 어긋남).
	buyKeyEdge = 10 * time.Second
	// buyConfirmWriteWindow 는 확정 응답의 쓰기 기한임 — 서버 공통 WriteTimeout(30초)보다 길게 이 route 만 늘림.
	// 앞 단계(읽기 10초 · 종목명 10초 · 결속 10초) + 발주 30초가 기한을 넘으면 결과 화면이 사라지고, 결과를 못 본 사람이
	// 「매수」 부터 다시 해 새 멱등 키로 두 번째 주문을 낼 수 있음(적대 리뷰 R1 P1-1).
	buyConfirmWriteWindow = 2 * time.Minute
	// buyConfirmPrepLimit 은 확정 앞 단계(읽기 · 종목명 · 결속)의 상한임 — 넘으면 발주하지 않음.
	// 앞 단계 상한 + 발주 30초 + 기록이 쓰기 기한(2분) 안에 들어가게 함.
	buyConfirmPrepLimit = 60 * time.Second
	// buyLedgerRejectCap 은 거부 줄을 더 쓰지 않는 기록 줄 수임 — 주문 peer 밖 기기가 거부 줄을 끝없이 fsync 해
	// 장부와 같은 볼륨을 채우지 못하게 함(적대 리뷰 R2 P2-3). 발주 전 · 결과 줄은 상한 없이 씀.
	buyLedgerRejectCap = 5000
)

// 기록 줄의 결과 낱말. 하루 누적은 accepted 와 「결과 줄이 없는 submitting」(접수 여부 모름 — 더 막는 쪽)만 셈.
const (
	buyResultRejected      = "rejected"        // 콘솔이 발주 전에 거부함
	buyResultSubmitting    = "submitting"      // 발주 전 기록 — 이 뒤에 발주
	buyResultAccepted      = "accepted"        // 브로커가 접수함
	buyResultNotSent       = "not_sent"        // 기존 주문 게이트(trading.*)가 브로커 전에 거부함
	buyResultBrokerError   = "broker_error"    // 브로커로 나갔지만 결과 모름 — 접수됐을 수 있어 누적에 셈(사람 결정 D1-9 2번)
	buyResultBrokerRefused = "broker_rejected" // 브로커가 명시적으로 거절함 — 접수 안 됨이 확실해 누적에서 뺌
)

var deskResults = map[string]bool{buyResultRejected: true, buyResultSubmitting: true, buyResultAccepted: true,
	buyResultNotSent: true, buyResultBrokerError: true, buyResultBrokerRefused: true}

// 사람 결정 원문의 문구(D1-8 · spec) — 바꾸지 않음.
const (
	buyNameMissing  = "종목 이름을 확인하지 못해 주문을 막았어요. (조회 오류 후 최대 1분 뒤 다시 시도해 주세요)"
	buyToggleOff    = "콘솔 매수 꺼짐"
	buyOnceCapText  = "1회 상한 300만 원 초과"
	buyDailyCapText = "하루 상한 5,000만 원 초과"
)

var (
	deskDayPattern    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	deskSharesPattern = regexp.MustCompile(`^[1-9][0-9]{0,8}$`)
)

// buyTicket 은 서버 메모리의 확인 표지 하나임.
type buyTicket struct {
	id, hash             string
	market, symbol, name string
	price                *big.Rat
	priceText            string
	shares               int64
	totalKRW             int64
	key                  string
	issued               time.Time
	used                 bool
}

// buyTicketStore 는 확인 표지 저장소임 — 영값 그대로 씀.
type buyTicketStore struct {
	mu sync.Mutex
	m  map[string]*buyTicket
}

// issue 는 표지를 넣음. 만료된 것을 먼저 치우고, 그래도 상한이면 거부함.
func (s *buyTicketStore) issue(t *buyTicket, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]*buyTicket{}
	}
	for id, old := range s.m {
		if now.Sub(old.issued) >= buyTicketTTL {
			delete(s.m, id)
		}
	}
	if len(s.m) >= buyTicketCap {
		return errors.New("확인 표지가 너무 많이 쌓였어요 — 5분 뒤 다시 해 주세요.")
	}
	s.m[t.id] = t
	return nil
}

// take 는 표지를 꺼내 사용됨으로 표시함(1회용). 없음 · 이미 사용 · 만료면 거부 문장을 돌려줌. 만료돼도 사용됨으로 남김.
func (s *buyTicketStore) take(id string, now time.Time) (buyTicket, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.m[strings.TrimSpace(id)]
	switch {
	case t == nil:
		return buyTicket{}, "확인 표지가 없어요 — 「매수」부터 다시 눌러 주세요."
	case t.used:
		return *t, "이미 사용한 표지예요 — 같은 주문은 한 번만 나가요."
	}
	t.used = true
	if now.Sub(t.issued) >= buyTicketTTL {
		return *t, "확인 표지가 만료됐어요(5분) — 「매수」부터 다시 눌러 주세요."
	}
	return *t, ""
}

// buyTicketHash 는 확인 화면이 보여 준 주문 내용의 해시임(D6-11 — 종목 코드 · 시장 · 종목명 · 방향 · 지정가 · 수량 · 원화 총액 · 멱등 키).
func buyTicketHash(market, symbol, name, priceText string, shares, totalKRW int64, key string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{"a241-console-buy-limit", market, symbol, name, "buy", "limit",
		priceText, strconv.FormatInt(shares, 10), strconv.FormatInt(totalKRW, 10), key}, "\x00")))
	return hex.EncodeToString(sum[:])
}

// buyLedgerLine 은 콘솔 매수 기록 한 줄임. 계좌번호 · 토큰 · 브로커 응답 원문은 칸이 없음.
type buyLedgerLine struct {
	At       string   `json:"at"`  // 한국 시간 RFC3339
	Day      string   `json:"day"` // 한국 시간 달력 날짜 — 하루 누적의 기준(D6-4a)
	Peer     string   `json:"peer"`
	Market   string   `json:"market"`
	Symbol   string   `json:"symbol"`
	Name     string   `json:"name"`
	Shares   int64    `json:"shares"`
	Price    string   `json:"price"`
	TotalKRW int64    `json:"total_krw"`
	State    string   `json:"state"`
	Reasons  []string `json:"reasons"`
	Key      string   `json:"key"`
	Result   string   `json:"result"`
	Number   string   `json:"number,omitempty"`
	Why      string   `json:"why,omitempty"`
}

// buySpentOn 은 기록 줄에서 KST 날짜 day 의 콘솔 매수 합(원)을 셈. 한 줄이라도 읽지 못하면 오류(모르고 내지 않음).
// 셈하는 것: accepted(접수) · broker_error(보냈지만 결과 모름 — 사람 결정 D1-9 2번) · 결과 줄이 없는 submitting(발주 뒤 결과를
// 못 적음 — 접수됐을 수 있음). 빼는 것: rejected · not_sent(브로커 전 거부) · broker_rejected(브로커가 명시적으로 거절).
// 같은 멱등 키는 한 번만(그 키의 가장 큰 금액) 셈 — 10분 칸 안의 같은 키 재접수는 브로커가 같은 주문으로 접음(D1-9 3번).
func buySpentOn(lines []string, day string) (int64, error) {
	// open 은 결과 줄을 아직 못 본 발주 전 줄(키 → 금액), counted 는 센 키(키 → 금액, 같은 키는 큰 금액 하나).
	open := map[string]int64{}
	counted := map[string]int64{}
	count := func(key string, krw int64) {
		if cur, ok := counted[key]; !ok || krw > cur {
			counted[key] = krw
		}
	}
	for i, raw := range lines {
		var l buyLedgerLine
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&l); err != nil {
			return 0, fmt.Errorf("기록 %d번째 줄을 읽지 못함: %w", i+1, err)
		}
		if dec.More() {
			return 0, fmt.Errorf("기록 %d번째 줄에 값이 둘 이상", i+1)
		}
		if !deskDayPattern.MatchString(l.Day) || !deskResults[l.Result] || l.TotalKRW < 0 {
			return 0, fmt.Errorf("기록 %d번째 줄의 날짜 · 결과 · 금액이 맞지 않음", i+1)
		}
		// 셈에 들어갈 수 있는 줄만 금액 상한을 봄 — 상한 초과로 거부된 줄(rejected)이 이후 모든 확정을 영구히 막지 않게(적대 리뷰 P3).
		if (l.Result == buyResultSubmitting || l.Result == buyResultAccepted || l.Result == buyResultBrokerError) && l.TotalKRW > preTradeDailyCapKRW {
			return 0, fmt.Errorf("기록 %d번째 줄의 발주 금액이 하루 상한을 넘음", i+1)
		}
		if l.Day != day {
			continue
		}
		switch l.Result {
		case buyResultSubmitting:
			if l.Key == "" {
				return 0, fmt.Errorf("기록 %d번째 줄에 멱등 키가 없음", i+1)
			}
			// 같은 키의 앞 발주 전 줄이 결과 없이 열려 있으면 그 시도는 결과를 못 적고 끝난 것(확정은 buyMu 로 한 번에 하나라
			// 결과 줄은 자기 발주 전 줄 바로 뒤에 옴) — 접수됐을 수 있으므로 지금 셈. 뒤 시도의 결과가 앞 시도를 지우지 않게(D1-9 리뷰).
			if prev, ok := open[l.Key]; ok {
				count(l.Key, prev)
			}
			open[l.Key] = l.TotalKRW
		case buyResultAccepted, buyResultBrokerError:
			delete(open, l.Key)
			count(l.Key, l.TotalKRW)
		case buyResultNotSent, buyResultBrokerRefused:
			delete(open, l.Key)
		}
	}
	for key, krw := range open {
		count(key, krw)
	}
	var total int64
	for _, krw := range counted {
		total += krw
	}
	return total, nil
}

// buyPeer 는 요청의 실제 peer 주소임 — 소켓의 RemoteAddr 만 봄(X-Forwarded-For 등 머리는 보지 않음 — 원격 보안 감싸개와 같은 값).
func buyPeer(r *http.Request) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

// buyPeerAllowed 는 주문 peer 허용 목록 판정임(D6-2): 목록이 비면 루프백만, 아니면 목록의 정확한 주소만(CIDR 없음).
// 목록에 주소가 아닌 값이 하나라도 있으면 오류 — 틀린 설정으로 넓게 열지 않음.
func buyPeerAllowed(peer netip.Addr, list []string) (bool, error) {
	if len(list) == 0 {
		return peer.IsLoopback(), nil
	}
	allowed := false
	for _, raw := range list {
		addr, err := netip.ParseAddr(strings.TrimSpace(raw))
		if err != nil {
			return false, fmt.Errorf("주문 peer 목록의 %q 는 IP 주소가 아님", raw)
		}
		if addr.Unmap() == peer {
			allowed = true
		}
	}
	return allowed, nil
}

// buyDay 는 한국 시간 달력 날짜 · 시각임(D6-4a).
func buyDay(now time.Time) (day, at string) {
	kst := now.In(ptKST)
	return kst.Format("2006-01-02"), kst.Format(time.RFC3339)
}

// buyIdempotencyKey 는 확인 표지의 멱등 키임 — 무작위가 아니라 시장 · 종목 · 지정가 · 주 수 · 10분 창 시작 시각(주입 시계)에서
// 결정적으로 만듦(D1-9 3번): 뒤로 가기 · 탭 둘로 확인을 두 번 받아도 같은 키라 브로커가 한 주문으로 접음. 창은 시각을 10분 단위로
// 내린 고정 창이라, 창 경계를 사이에 둔 두 번(예: 10:09:59 · 10:10:00)은 다른 키가 됨.
// 형식: buyKeyPrefix + base32 24자(sha256 앞 15바이트) — journal.ValidClientOrderID(≤ 36자 · [A-Za-z0-9_-]) 안.
func buyIdempotencyKey(market, symbol, priceText string, shares int64, now time.Time) string {
	window := now.UTC().Truncate(buyKeyWindow)
	sum := sha256.Sum256([]byte(strings.Join([]string{"a241-console-buy-key", market, symbol, priceText,
		strconv.FormatInt(shares, 10), window.Format(time.RFC3339)}, "\x00")))
	return buyKeyPrefix + base32.StdEncoding.EncodeToString(sum[:15])
}

// buySafetyGaps 는 주문 안전 판정 기준 중 확인하지 못한 것의 사람 말 목록임(D1-9 4번) — 하나라도 있으면 표지 발급 · 확정 거부.
// 기준: 장 시간(거래일 달력) · 지금가 · 추격 한도(오늘 저점 · 하루 평균 움직임 · 추격 배수) · 엔진 손절선(처음 손절 · 추적 하한) ·
// (US) 원/달러 환율. 하루 누적 · 종목명은 처리기가 따로 봄. 「기업가치 적정가」 는 기준이 아님(참고값 — 막지 않음).
// 살 가격이 없어 계산하지 않은 손절선은 여기서 세지 않음(「살 가격과 주 수를 먼저」 가 막음).
func buySafetyGaps(res preTradeResult) []string {
	var gaps []string
	if !res.Session.Known {
		gaps = append(gaps, "장 시간(거래일 달력)")
	}
	if !res.Last.Known {
		gaps = append(gaps, "지금가")
	}
	if !res.ChaseLimit.Known || !res.Usage.Known {
		gaps = append(gaps, "추격 한도(오늘 저점 · 하루 평균 움직임)")
	}
	if res.Ticket.Price != nil && (!res.Stop.Known || !res.Trailing.Known) {
		gaps = append(gaps, "엔진 손절선")
	}
	if res.Market != verifylive.MarketKR && res.Ticket.Total != nil && res.Ticket.TotalKRW == nil {
		gaps = append(gaps, "원/달러 환율")
	}
	return gaps
}

// buySafetyText 는 안전 기준 미확인 거부의 사람 문장임 — 무엇을 확인하지 못했는지와 다시 조회 권고.
func buySafetyText(gaps []string) string {
	return "주문 안전 기준을 확인하지 못했어요 — " + strings.Join(gaps, " · ") + ". 잠시 뒤 다시 조회해 주세요."
}

// buyPriceText 는 호가 단위 가격의 십진 원문임(쉼표 없음) — 해시 · 폼 · 발주가 같은 글자를 씀.
func buyPriceText(price *big.Rat, market string) string {
	return price.FloatString(ptDecimals(price, market))
}

// buyMaxShares 는 1회 상한 안에서 살 수 있는 최대 주 수임 — 원화 단가 = 총액 ÷ 주 수.
func buyMaxShares(totalKRW *big.Int, shares *big.Int) string {
	if totalKRW == nil || shares == nil || shares.Sign() <= 0 || totalKRW.Sign() <= 0 {
		return ""
	}
	unit := new(big.Rat).SetFrac(totalKRW, shares)
	n := new(big.Rat).Quo(big.NewRat(preTradeOnceCapKRW, 1), unit)
	most := new(big.Int).Quo(n.Num(), n.Denom())
	return ptManWon(preTradeOnceCapKRW) + " 안에서는 최대 " + most.String() + "주"
}

// buySettings 는 토글 · peer 판정을 한 번에 함. on 이 거짓이면 why 가 거부 문장임.
func (c *Console) buySettings(r *http.Request) (s DeskSettings, on bool, peerOK bool, peer string, why string) {
	if c.opts.BuyLimit == nil {
		return s, false, false, "", "콘솔 매수가 이 콘솔에 연결되어 있지 않아요."
	}
	s, err := c.opts.BuyLimit.Settings()
	if err != nil {
		return DeskSettings{}, false, false, "", "콘솔 매수 설정을 읽지 못해 꺼진 것으로 봤어요."
	}
	if !s.Enabled {
		return s, false, false, "", "운영 설정에서 콘솔 매수가 꺼져 있어요."
	}
	addr, ok := buyPeer(r)
	if !ok {
		return s, true, false, "", "접속 주소를 읽지 못해 주문하지 않았어요."
	}
	allowed, err := buyPeerAllowed(addr, s.AllowedPeers)
	if err != nil {
		return s, true, false, addr.String(), "주문 허용 기기 설정이 틀려 주문하지 않았어요."
	}
	if !allowed {
		return s, true, false, addr.String(), "이 기기는 주문 허용 목록에 없어 주문하지 않았어요."
	}
	return s, true, true, addr.String(), ""
}

// buyConfirmPage 는 확인 화면임 — 주문표와 같은 구조에 확정 단추 하나.
type buyConfirmPage struct {
	CSRF                      string
	Name, Symbol, MarketLabel string
	Result                    *preTradeResult
	QuoteAt                   string
	// PriceText · SharesText · TotalText 는 주문 내용 그대로의 문장 조각, Button 은 확정 단추 문구임.
	PriceText, SharesText, TotalText, Button string
	// Ticket · FormPrice · FormQty 는 확정 폼에 실을 값(표지 id · 호가 단위 가격 원문 · 주 수)임.
	Ticket, FormPrice, FormQty string
	// Blocked 는 확정할 수 없는 사유(비면 확정 단추가 살아 있음), MaxShares 는 상한 초과 때의 안내임.
	Blocked, MaxShares string
	SpentLine          string
	TradingNote        string
}

// buyResultPage 는 확정 결과 화면임.
type buyResultPage struct {
	Title    string
	Lines    []string
	Number   string
	Accepted bool
	Symbol   string
}

// registerBuyLimit 는 확인 · 확정 route 둘을 올림 — 기존 상태 변경 route 와 같은 session0 + mutating(POST · same-origin · CSRF).
func (c *Console) registerBuyLimit(mux *http.ServeMux) {
	mux.HandleFunc("/buy-check/preview", c.session0(c.mutating(c.handleBuyPreview, 4096)))
	mux.HandleFunc("/buy-check/confirm", c.session0(c.mutating(c.handleBuyConfirm, 4096)))
}

// handleBuyPreview 는 확인 화면을 그림 — 상태를 바꾸지 않고, 확정할 수 있을 때만 표지를 발급함.
func (c *Console) handleBuyPreview(w http.ResponseWriter, r *http.Request) {
	settings, on, peerOK, _, why := c.buySettings(r)
	if !on {
		c.refuse(w, http.StatusForbidden, buyToggleOff, why+" 아무것도 전송되지 않았다.")
		return
	}
	if !peerOK {
		c.refuse(w, http.StatusForbidden, "이 기기에서는 주문할 수 없어요", why+" 아무것도 전송되지 않았다.")
		return
	}
	now := c.now()
	symbol, market, ok := preTradeSymbol(r.PostFormValue("symbol"))
	if !ok {
		c.refuse(w, http.StatusUnprocessableEntity, "종목 코드를 확인해 주세요", "한국은 숫자 6자리, 미국은 영문 티커예요. 아무것도 전송되지 않았다.")
		return
	}
	amount, shares := "", r.PostFormValue("qty")
	if r.PostFormValue("by") == "amount" {
		amount, shares = shares, ""
	}
	run := c.preTradeCompute(r.Context(), now, market, symbol, r.PostFormValue("price"), amount, shares)
	res := run.result
	page := buyConfirmPage{CSRF: c.csrf, Name: run.name, Symbol: symbol, MarketLabel: "미국", Result: &res, QuoteAt: run.quoteAt}
	if market == verifylive.MarketKR {
		page.MarketLabel = "한국"
	}
	tk := res.Ticket
	if tk.Price != nil && tk.Shares != nil {
		page.PriceText, page.SharesText = ptPrice(tk.Price, market), tk.Shares.String()+"주"
		page.TotalText = res.Total.Text
		if market != verifylive.MarketKR && tk.TotalKRW != nil {
			page.TotalText += " · 약 " + ptGroup(tk.TotalKRW.String()) + "원"
		}
		page.Button = page.PriceText + " 지정가로 " + page.SharesText + " 매수(" + page.TotalText + ")"
	}
	if !settings.TradingOpen {
		page.TradingNote = "주문 설정(trading.place · allow_live_order_actions)이 꺼져 있어 확정해도 나가지 않아요. 이 화면은 그 설정을 바꾸지 않아요."
	}
	day, _ := buyDay(now)
	spent, spentErr := int64(0), error(nil)
	if lines, err := c.opts.BuyLimit.Ledger(); err != nil {
		spentErr = err
	} else {
		spent, spentErr = buySpentOn(lines, day)
	}
	if spentErr == nil {
		page.SpentLine = "오늘 콘솔 주문 " + ptGroup(strconv.FormatInt(spent, 10)) + "원 / " + ptManWon(preTradeDailyCapKRW)
	}
	hold, _ := c.verifyHold(now)
	gaps := buySafetyGaps(res)
	switch {
	case run.name == "":
		page.Blocked = buyNameMissing
	case len(gaps) > 0:
		page.Blocked = buySafetyText(gaps)
	case tk.Price == nil || tk.Shares == nil || tk.Total == nil:
		page.Blocked = "살 가격과 주 수를 먼저 정해 주세요."
	case tk.CapOver:
		page.Blocked = buyOnceCapText
		page.MaxShares = buyMaxShares(tk.TotalKRW, tk.Shares)
	case !settings.TradingOpen:
		page.Blocked = "주문 설정이 꺼져 있어 주문할 수 없어요."
	case hold:
		page.Blocked = "실계좌 검증이 도는 중이라 주문할 수 없어요."
	case spentErr != nil:
		page.Blocked = "오늘 콘솔 주문 기록을 읽지 못해 주문할 수 없어요."
	case spent+tk.TotalKRW.Int64() > preTradeDailyCapKRW:
		page.Blocked = buyDailyCapText
	}
	if page.Blocked == "" {
		ctx, cancel := context.WithTimeout(r.Context(), buyReadyTimeout)
		err := c.opts.BuyLimit.Ready(ctx)
		cancel()
		if err != nil {
			page.Blocked = "계정 공유 호출 한도(rate budget)에 연결되지 않아 주문할 수 없어요."
		}
	}
	if page.Blocked == "" {
		priceText := buyPriceText(tk.Price, market)
		key := buyIdempotencyKey(market, symbol, priceText, tk.Shares.Int64(), now)
		t := &buyTicket{id: newToken(16), market: market, symbol: symbol, name: run.name, price: tk.Price, priceText: priceText,
			shares: tk.Shares.Int64(), totalKRW: tk.TotalKRW.Int64(), key: key, issued: now}
		t.hash = buyTicketHash(market, symbol, run.name, priceText, t.shares, t.totalKRW, key)
		switch {
		case !journal.ValidClientOrderID(key):
			page.Blocked = "주문 식별 키를 만들지 못해 주문할 수 없어요."
		default:
			if err := c.buyTickets.issue(t, now); err != nil {
				page.Blocked = err.Error()
			} else {
				page.Ticket, page.FormPrice, page.FormQty = t.id, priceText, strconv.FormatInt(t.shares, 10)
			}
		}
	}
	c.render(w, "pretrade-confirm", page)
}

// handleBuyConfirm 는 확정 — 검사 순서는 파일 머리 주석 그대로. 한 번에 한 건만(buyMu): 누적 읽기와 기록 사이에 다른 확정이 끼지 않게.
func (c *Console) handleBuyConfirm(w http.ResponseWriter, r *http.Request) {
	// 이 route 만 쓰기 기한을 늘림 — 결과 화면이 끊기지 않게. 실패해도(기한을 못 바꾸는 연결) 그대로 진행.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(buyConfirmWriteWindow))
	now := c.now()
	day, at := buyDay(now)
	attempt := buyLedgerLine{At: at, Day: day, Market: "", Symbol: ptClip(r.PostFormValue("symbol")), Price: ptClip(r.PostFormValue("price"))}

	_, on, peerOK, peer, why := c.buySettings(r)
	attempt.Peer = peer
	if !on {
		// 꺼짐 · 미배선은 기록하지 않음 — 기능이 꺼진 콘솔은 아무것도 쓰지 않음.
		c.buyResult(w, http.StatusForbidden, buyToggleOff, why)
		return
	}
	refuse := func(status int, title, detail string) {
		attempt.Result, attempt.Why = buyResultRejected, title
		c.buyRecord(attempt)
		c.buyResult(w, status, title, detail)
	}
	// peer 밖은 확정 자리(buyMu)를 잡기 전에 거부 — 허용 목록 밖 기기의 반복 요청이 정상 확정을 409 로 밀어내지 않게.
	if !peerOK {
		refuse(http.StatusForbidden, "이 기기에서는 주문할 수 없어요", why)
		return
	}
	// 앞선 확정이 도는 중이면 기다리지 않고 거부 — 줄을 서면 뒤 요청의 응답이 기한을 넘음. 표지는 쓰지 않으므로 다시 누를 수 있음.
	if !c.buyMu.TryLock() {
		c.buyResult(w, http.StatusConflict, "다른 확정이 처리 중이에요", "앞 주문의 결과가 나온 뒤 다시 눌러 주세요. 이 요청은 아무것도 전송하지 않았어요.")
		return
	}
	defer c.buyMu.Unlock()
	if hold, _ := c.verifyHold(now); hold {
		refuse(http.StatusConflict, "실계좌 검증이 도는 중이라 주문하지 않았어요", "검증이 끝난 뒤 「매수」부터 다시 해 주세요.")
		return
	}
	ticket, bad := c.buyTickets.take(r.PostFormValue("ticket"), now)
	if ticket.key != "" {
		attempt.Key, attempt.Name, attempt.Market, attempt.TotalKRW = ticket.key, ticket.name, ticket.market, ticket.totalKRW
	}
	if bad != "" {
		refuse(http.StatusConflict, bad, "아무것도 전송되지 않았어요.")
		return
	}
	if r.PostFormValue("side") != "buy" || r.PostFormValue("type") != "limit" {
		refuse(http.StatusUnprocessableEntity, "지정가 매수만 할 수 있어요", "매도 · 시장가 · 정정 · 취소는 콘솔에서 하지 않아요. 아무것도 전송되지 않았어요.")
		return
	}
	symbol, market, _ := preTradeSymbol(r.PostFormValue("symbol"))
	qtyText := strings.TrimSpace(r.PostFormValue("qty"))
	shares, qtyErr := strconv.ParseInt(qtyText, 10, 64)
	if qtyErr != nil {
		shares = -1
	}
	if buyTicketHash(market, symbol, ticket.name, strings.TrimSpace(r.PostFormValue("price")), shares, ticket.totalKRW, ticket.key) != ticket.hash {
		refuse(http.StatusConflict, "확인 화면과 다른 값이라 주문하지 않았어요", "「매수」부터 다시 눌러 확인 화면을 새로 받아 주세요. 아무것도 전송되지 않았어요.")
		return
	}
	attempt.Symbol, attempt.Shares, attempt.Price = ticket.symbol, ticket.shares, ticket.priceText
	if strings.TrimSpace(ticket.name) == "" {
		refuse(http.StatusUnprocessableEntity, buyNameMissing, "아무것도 전송되지 않았어요.")
		return
	}
	if ticket.market != verifylive.MarketKR && ticket.market != verifylive.MarketUS {
		refuse(http.StatusUnprocessableEntity, "한국 · 미국 종목만 주문할 수 있어요", "아무것도 전송되지 않았어요.")
		return
	}
	// 지금 다시 계산 — 안전 기준(달력 · 지금가 · 추격 한도 · 손절선 · US 환율) 하나라도 모르면 거부(D1-9 4번 — 「판정 못 함」 도
	// 여기에 듦: 판정 못 함이면 추격 배수나 달력을 모름), US 는 발주 시점 환율을 여기서 얻음(D6-4a).
	run := c.preTradeCompute(r.Context(), now, ticket.market, ticket.symbol, ticket.priceText, "", strconv.FormatInt(ticket.shares, 10))
	attempt.State, attempt.Reasons = run.result.State, run.result.Reasons
	if gaps := buySafetyGaps(run.result); len(gaps) > 0 {
		refuse(http.StatusUnprocessableEntity, "주문 안전 기준을 확인하지 못해 주문하지 않았어요", buySafetyText(gaps)+" 아무것도 전송되지 않았어요.")
		return
	}
	if !deskSharesPattern.MatchString(qtyText) || ticket.shares <= 0 {
		refuse(http.StatusUnprocessableEntity, "1 이상의 정수 주 수만 주문할 수 있어요(소수 주 없음)", "아무것도 전송되지 않았어요.")
		return
	}
	if ticket.price == nil || ticket.price.Sign() <= 0 || ptFloorTick(ticket.price, ticket.market).Cmp(ticket.price) != 0 {
		refuse(http.StatusUnprocessableEntity, "호가 단위에 맞지 않는 가격이에요", "아무것도 전송되지 않았어요.")
		return
	}
	fresh := run.result.Ticket.TotalKRW
	if fresh == nil { // 안전 기준(환율)이 먼저 막으므로 닿지 않는 방어 — 지우면 nil 을 읽음
		refuse(http.StatusServiceUnavailable, "환율을 읽지 못해 주문하지 않았어요", "원화 금액을 모르면 상한과 비교할 수 없어요. 아무것도 전송되지 않았어요.")
		return
	}
	krw := ticket.totalKRW
	if fresh.IsInt64() && fresh.Int64() > krw {
		krw = fresh.Int64()
	} else if !fresh.IsInt64() {
		krw = preTradeDailyCapKRW + 1
	}
	attempt.TotalKRW = krw
	if krw > preTradeOnceCapKRW {
		refuse(http.StatusUnprocessableEntity, buyOnceCapText, buyMaxShares(big.NewInt(krw), big.NewInt(ticket.shares))+". 아무것도 전송되지 않았어요.")
		return
	}
	lines, err := c.opts.BuyLimit.Ledger()
	spent := int64(0)
	if err == nil {
		spent, err = buySpentOn(lines, day)
	}
	if err != nil {
		refuse(http.StatusServiceUnavailable, "오늘 콘솔 주문 기록을 읽지 못해 주문하지 않았어요", "하루 누적을 모르면 내지 않아요. 아무것도 전송되지 않았어요.")
		return
	}
	if spent+krw > preTradeDailyCapKRW {
		refuse(http.StatusUnprocessableEntity, buyDailyCapText, "오늘 접수 "+ptGroup(strconv.FormatInt(spent, 10))+"원 + 이번 "+
			ptGroup(strconv.FormatInt(krw, 10))+"원. 아무것도 전송되지 않았어요.")
		return
	}
	readyCtx, cancelReady := context.WithTimeout(r.Context(), buyReadyTimeout)
	err = c.opts.BuyLimit.Ready(readyCtx)
	cancelReady()
	if err != nil {
		refuse(http.StatusServiceUnavailable, "계정 공유 호출 한도(rate budget)에 연결되지 않아 주문하지 않았어요", "엔진 손절 호출을 밀어내지 않도록 이 연결 없이는 내지 않아요. 아무것도 전송되지 않았어요.")
		return
	}
	// 발주 직전 다시 봄(주입 시계): 앞 단계가 길어 표지 5분을 넘겼거나 쓰기 기한 안에 발주 · 결과를 마칠 수 없으면,
	// 그 사이 실계좌 검증이 시작됐으면 내지 않음(gstack 적대 패스 — 결과 화면을 잃으면 새 키로 두 번째 주문이 생김).
	late := c.now()
	switch {
	case late.Sub(ticket.issued) >= buyTicketTTL:
		refuse(http.StatusConflict, "확인 표지가 만료됐어요(5분) — 「매수」부터 다시 눌러 주세요.", "확인이 오래 걸려 아무것도 전송하지 않았어요.")
		return
	case buyIdempotencyKey(ticket.market, ticket.symbol, ticket.priceText, ticket.shares, late) != ticket.key ||
		buyIdempotencyKey(ticket.market, ticket.symbol, ticket.priceText, ticket.shares, late.Add(buyKeyEdge)) != ticket.key:
		// 표지의 키가 만들어진 10분 칸이 지났거나 끝나 가면 내지 않음 — 같은 키를 실은 발주가 모두 한 칸(브로커 멱등 10분) 안에
		// 들어야 브로커가 한 주문으로 접고, 하루 누적의 「같은 키는 한 번」 이 참이 됨(D1-9 리뷰). 끝 몇 초는 브로커 시계 어긋남 여유.
		refuse(http.StatusConflict, "확인한 지 오래돼 주문하지 않았어요 — 「매수」부터 다시 눌러 주세요.", "같은 주문을 두 번 내지 않으려고 10분 칸이 바뀌면 다시 확인받아요. 아무것도 전송되지 않았어요.")
		return
	case late.Sub(now) > buyConfirmPrepLimit:
		refuse(http.StatusServiceUnavailable, "확인이 너무 오래 걸려 주문하지 않았어요", "잠시 뒤 「매수」부터 다시 해 주세요. 아무것도 전송되지 않았어요.")
		return
	}
	if hold, _ := c.verifyHold(late); hold {
		refuse(http.StatusConflict, "실계좌 검증이 도는 중이라 주문하지 않았어요", "검증이 끝난 뒤 「매수」부터 다시 해 주세요.")
		return
	}
	// 발주 전 기록 — 실패면 내지 않음(기록 없는 주문 금지, D6-8).
	attempt.Result, attempt.Why = buyResultSubmitting, ""
	if err := c.buyAppend(attempt); err != nil {
		c.buyResult(w, http.StatusServiceUnavailable, "기록을 남기지 못해 주문하지 않았어요", "아무것도 전송되지 않았어요.")
		return
	}
	submitCtx, cancelSubmit := context.WithTimeout(context.WithoutCancel(r.Context()), buySubmitTimeout)
	receipt, submitErr := c.opts.BuyLimit.Submit(submitCtx, DeskTicket{Market: ticket.market, Symbol: ticket.symbol,
		Shares: ticket.shares, Price: ticket.priceText, Key: ticket.key})
	cancelSubmit()

	var status int
	var title string
	var detail []string
	switch {
	case submitErr == nil:
		attempt.Result, attempt.Number = buyResultAccepted, receipt.Number
		status, title = http.StatusOK, "주문을 접수했어요"
		detail = []string{"토스 앱에서 확인하세요.", "체결되면 엔진이 앱에서 산 종목처럼 손절을 걸어요(자동관리 설정에 따름)."}
	case !receipt.Sent:
		attempt.Result, attempt.Why = buyResultNotSent, submitErr.Error()
		status, title = http.StatusConflict, "브로커로 보내기 전에 막혀 주문하지 않았어요"
		detail = []string{submitErr.Error(), "아무것도 전송되지 않았어요."}
	case receipt.Rejected:
		// 브로커가 명시적으로 거절한 응답 — 접수 안 됨이 확실해 누적에서 뺌(D1-9 2번). 응답 원문은 싣지 않음(D6-10).
		attempt.Result, attempt.Why = buyResultBrokerRefused, "브로커가 거절함(원문은 남기지 않음)"
		status, title = http.StatusUnprocessableEntity, "브로커가 주문을 거절했어요"
		detail = []string{"접수되지 않았어요. 토스 앱에서도 확인해 보세요."}
	default:
		// 브로커 응답 원문은 보이지도 적지도 않음(D6-10) — 접수 여부를 모르는 상태임을 말함.
		attempt.Result, attempt.Why = buyResultBrokerError, "브로커 오류(원문은 남기지 않음)"
		status, title = http.StatusBadGateway, "주문 결과를 알 수 없어요"
		detail = []string{"토스 앱에서 접수됐는지 먼저 확인하세요. 확인하기 전에 같은 주문을 다시 내지 마세요.",
			"이 주문은 오늘 콘솔 주문 금액에 들어가요(접수됐을 수 있어서)."}
	}
	if err := c.buyAppend(attempt); err != nil {
		title = title + " — 접수됐지만 기록 실패"
		if attempt.Result != buyResultAccepted {
			title = "주문 결과를 기록하지 못했어요"
		}
		detail = append([]string{"결과 기록을 남기지 못했어요. 하루 누적에는 이 주문을 접수된 것으로 셉니다."}, detail...)
	}
	c.renderHTML(w, status, "pretrade-result", buyResultPage{Title: title, Lines: detail, Number: attempt.Number,
		Accepted: attempt.Result == buyResultAccepted, Symbol: ticket.symbol}, consoleHTMLCSP)
}

// buyAppend 는 기록 한 줄을 JSON 한 줄로 덧붙임.
func (c *Console) buyAppend(l buyLedgerLine) error {
	raw, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return c.opts.BuyLimit.Append(string(raw))
}

// buyRecord 는 거부 줄을 남김 — 거부는 이미 정해졌으므로 기록 실패가 결과를 바꾸지 않음.
// 그날(KST) 줄이 buyLedgerRejectCap 개 이상이거나 기록이 읽히지 않으면 거부 줄은 쓰지 않음(디스크를 채우지 않음).
// 날짜로 세므로 다음 날이면 다시 남음.
func (c *Console) buyRecord(l buyLedgerLine) {
	lines, err := c.opts.BuyLimit.Ledger()
	if err != nil {
		return
	}
	today, mark := 0, `"day":"`+l.Day+`"`
	for _, raw := range lines {
		if strings.Contains(raw, mark) {
			today++
		}
	}
	if today >= buyLedgerRejectCap {
		return
	}
	_ = c.buyAppend(l)
}

// buyResult 는 거부 결과 화면임.
func (c *Console) buyResult(w http.ResponseWriter, status int, title, detail string) {
	c.renderHTML(w, status, "pretrade-result", buyResultPage{Title: title, Lines: []string{detail}}, consoleHTMLCSP)
}
