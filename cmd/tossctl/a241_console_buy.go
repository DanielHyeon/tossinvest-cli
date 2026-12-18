package main

// a241_console_buy.go — 콘솔 지정가 매수(change a241 L3, design D6)의 주문 창구. High-risk(주문 경로)임.
//
// 콘솔(internal/console)은 이 파일을 모름: console.go 의 얇은 어댑터(consoleBuyLimitView)가 이 창구를 콘솔 타입으로 옮김
// (internal/console 을 import 하는 파일은 console.go 하나 — console_test.go 가 고정).
//
// 하는 일 넷:
//
//	설정   운영 설정 console.buy_order(기본 꺼짐 · 빈 목록) · trading.place · trading.allow_live_order_actions 를 요청마다 읽음
//	기록   데이터 폴더(audit.log 와 같은 곳)의 콘솔 매수 기록 파일 — O_APPEND 한 줄 + fsync, 0600. 지우거나 고치는 경로 없음
//	결속   발주할 공유 공식 클라이언트가 계정 공유 rate budget 에 결속됐는지(UsesAccountBudget) — 아니거나 OFF 면 거부(D6-7)
//	발주   기존 trading.Service.Place(설정 게이트 · 확인 토큰 그대로) → 공식 Open API PlaceOrder 한 곳. 매수 · 지정가 고정,
//	       멱등 키를 clientOrderId 로 실음, 우선순위 Normal(엔진 손절 Critical 을 밀어내지 않음), WTS 경로 없음(공식 전용 창구)
//
// 주문 경로 패키지(internal/trading · internal/hybrid · internal/official)는 고치지 않고 부르기만 함.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/JungHoonGhae/tossinvest-cli/internal/accountbudget"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
	"github.com/JungHoonGhae/tossinvest-cli/internal/orderintent"
	"github.com/JungHoonGhae/tossinvest-cli/internal/trading"
)

// consoleBuyLedgerFile 는 콘솔 매수 기록 파일 이름임 — audit.log 와 같은 데이터 폴더.
const consoleBuyLedgerFile = "console-buy-orders.jsonl"

// consoleBuyOrderer 는 공식 클라이언트의 발주 한 메서드임(*official.Client 가 채움) — 시험은 지어낸 창구로 바꿈.
type consoleBuyOrderer interface {
	PlaceOrder(ctx context.Context, intent orderintent.PlaceIntent) (trading.MutationResult, error)
}

// consoleBuyDesk 는 콘솔 매수 창구임. 함수 칸은 시험이 실 API 없이 갈아 끼우는 자리임.
type consoleBuyDesk struct {
	cfg        *config.Service
	ledgerPath string
	// orderer 는 공유 공식 클라이언트(지연 생성)를 발주 창구로 돌려줌.
	orderer func(ctx context.Context) (consoleBuyOrderer, error)
	// bound 는 그 클라이언트의 계정 공유 rate budget 결속을 확인함.
	bound func(ctx context.Context) error
	mu    sync.Mutex
}

// newConsoleBuyDesk 는 콘솔 공유 해석기(shared) 위의 창구를 만듦. 설정 · 데이터 폴더를 못 정하면 nil(콘솔 매수 꺼짐).
func newConsoleBuyDesk(root *rootOptions, shared *consoleBroker) *consoleBuyDesk {
	svc := configServiceFor(root)
	if svc == nil || shared == nil {
		return nil
	}
	dir, err := journal.DataDir()
	if err != nil {
		return nil
	}
	client := func(ctx context.Context) (*official.Client, error) {
		broker, _, err := shared.resolve(ctx)
		if err != nil {
			return nil, err
		}
		c, ok := broker.(*official.Client)
		if !ok || c == nil {
			return nil, fmt.Errorf("콘솔 공유 클라이언트가 공식 Open API 클라이언트가 아님(%T)", broker)
		}
		return c, nil
	}
	return &consoleBuyDesk{
		cfg:        svc,
		ledgerPath: filepath.Join(dir, consoleBuyLedgerFile),
		orderer: func(ctx context.Context) (consoleBuyOrderer, error) {
			c, err := client(ctx)
			if err != nil {
				return nil, err
			}
			return c, nil
		},
		bound: func(ctx context.Context) error {
			c, err := client(ctx)
			if err != nil {
				return err
			}
			return consoleBuyBudgetBound(ctx, root, c)
		},
	}
}

// settings 는 console.buy_order 와 trading 게이트를 읽음. 하나라도 못 읽으면 오류 — 콘솔은 오류를 꺼짐으로 다룸.
func (d *consoleBuyDesk) settings() (enabled bool, peers []string, tradingOpen bool, err error) {
	block, err := d.cfg.LoadConsoleBuyOrder()
	if err != nil {
		return false, nil, false, err
	}
	cfg, err := d.cfg.Load(context.Background())
	if err != nil {
		return false, nil, false, err
	}
	return block.Enabled, block.AllowedPeers, cfg.Trading.Place && cfg.Trading.AllowLiveOrderActions, nil
}

// lines 는 기록 파일의 줄 전부임. 파일 없음 = 빈 목록. 끝의 줄바꿈 하나만 떼고 나머지 빈 줄은 그대로 둠(콘솔이 깨진 기록으로 거부).
func (d *consoleBuyDesk) lines() ([]string, error) {
	data, err := os.ReadFile(d.ledgerPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	text := string(data)
	if !strings.HasSuffix(text, "\n") {
		// 마지막 줄이 끝나지 않음 = 쓰다 끊긴 줄 — 누적을 모르므로 오류.
		return nil, errors.New("콘솔 매수 기록의 마지막 줄이 끝나지 않았음(쓰다 끊김)")
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n"), nil
}

// appendLine 은 한 줄을 덧붙이고 디스크에 내림. 줄 안의 줄바꿈은 거부(한 줄 = 한 시도).
func (d *consoleBuyDesk) appendLine(line string) (err error) {
	if line == "" || strings.ContainsAny(line, "\r\n") {
		return errors.New("콘솔 매수 기록 줄이 비었거나 줄바꿈을 품음")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(d.ledgerPath), 0o700); err != nil {
		return err
	}
	_, statErr := os.Stat(d.ledgerPath)
	created := errors.Is(statErr, os.ErrNotExist)
	f, err := os.OpenFile(d.ledgerPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if _, err := f.WriteString(line + "\n"); err != nil {
		return err
	}
	// 기록이 페이지 캐시에만 있는 채 전원이 나가면 그 기록은 없던 것 — 발주 전에 디스크로 내림.
	if err := f.Sync(); err != nil {
		return err
	}
	if !created {
		return nil
	}
	// 파일을 처음 만들었으면 폴더 항목도 내림 — 전원이 나가 파일째 사라져 누적이 0 으로 돌아가지 않게.
	dir, err := os.Open(filepath.Dir(d.ledgerPath))
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// ready 는 계정 공유 rate budget 결속을 확인함.
func (d *consoleBuyDesk) ready(ctx context.Context) error {
	if d.bound == nil {
		return errors.New("계정 공유 rate budget 확인이 배선되지 않음")
	}
	return d.bound(ctx)
}

// consoleBuyBudgetBound 는 client 가 이 프로세스의 계정 공유 rate budget 에 결속됐는지 확인함(D6-7).
// budget 이 OFF(nil) · 열리지 않음 · 결속 아님이면 오류 — 결속 없이 내면 엔진의 손절 호출과 같은 계정 한도를 다툼.
func consoleBuyBudgetBound(ctx context.Context, root *rootOptions, client *official.Client) error {
	if root == nil || root.budgetOwner == nil || client == nil {
		return errors.New("계정 공유 rate budget 이 이 프로세스에 없음")
	}
	factory, err := root.budgetOwner.get(ctx)
	if err != nil {
		return fmt.Errorf("계정 공유 rate budget 을 열지 못함: %w", err)
	}
	b, err := factory.Budget()
	if err != nil {
		return fmt.Errorf("계정 공유 rate budget 을 읽지 못함: %w", err)
	}
	if b == nil {
		return errors.New("계정 공유 rate budget 이 꺼져 있음(TOSSOS_ACCOUNT_BUDGET_MODE=off)")
	}
	if !client.UsesAccountBudget(b) {
		return errors.New("콘솔 공유 클라이언트가 계정 공유 rate budget 에 결속되지 않음")
	}
	return nil
}

// errConsoleBuyPlaceOnly 는 콘솔 창구의 발주 아닌 요청 — 정정 · 취소 · 주문 가능 동작 조회는 이 창구에 없음.
var errConsoleBuyPlaceOnly = errors.New("콘솔 매수 창구는 지정가 매수 발주만 함")

// consoleBuyBroker 는 trading.Service 에 꽂는 발주 전용 trading.Broker 임 — 공식 PlaceOrder 한 곳(WTS 없음).
// sent 는 브로커로 요청을 보냈는지임: 게이트가 막아 안 보냈으면 접수 여부를 묻지 않아도 됨.
type consoleBuyBroker struct {
	off  consoleBuyOrderer
	sent bool
}

func (b *consoleBuyBroker) PlacePendingOrder(ctx context.Context, intent orderintent.PlaceIntent) (trading.MutationResult, error) {
	b.sent = true
	return b.off.PlaceOrder(ctx, intent)
}

func (b *consoleBuyBroker) CancelPendingOrder(context.Context, orderintent.CancelIntent) (trading.MutationResult, error) {
	return trading.MutationResult{}, errConsoleBuyPlaceOnly
}

func (b *consoleBuyBroker) AmendPendingOrder(context.Context, orderintent.AmendIntent) (trading.MutationResult, error) {
	return trading.MutationResult{}, errConsoleBuyPlaceOnly
}

func (b *consoleBuyBroker) GetOrderAvailableActions(context.Context, string) (map[string]any, error) {
	return nil, errConsoleBuyPlaceOnly
}

// consoleBuyIntent 는 콘솔 매수 한 건의 주문 의도임 — 방향 buy · 종류 limit 고정, 멱등 키를 그대로 실음.
// KR 은 원(KRW), US 는 달러(USD) 가격 그대로(trading.placeIntentSupported 의 지정가 조건).
func consoleBuyIntent(market, symbol string, shares int64, price, key string) (orderintent.PlaceIntent, error) {
	p, err := strconv.ParseFloat(strings.TrimSpace(price), 64)
	if err != nil || !(p > 0) {
		return orderintent.PlaceIntent{}, fmt.Errorf("지정가 %q 를 읽지 못함", price)
	}
	if shares <= 0 {
		return orderintent.PlaceIntent{}, fmt.Errorf("주 수 %d 는 양의 정수가 아님", shares)
	}
	if !journal.ValidClientOrderID(key) {
		return orderintent.PlaceIntent{}, fmt.Errorf("멱등 키 %q 가 브로커 규칙에 맞지 않음", key)
	}
	intent := orderintent.PlaceIntent{
		Symbol: symbol, Side: "buy", OrderType: "limit",
		Quantity: float64(shares), Price: p, ClientOrderID: key,
	}
	switch market {
	case "KR":
		intent.Market, intent.CurrencyMode = "kr", "KRW"
	case "US":
		intent.Market, intent.CurrencyMode = "us", "USD"
	default:
		return orderintent.PlaceIntent{}, fmt.Errorf("시장 %q 는 콘솔 매수 대상이 아님", market)
	}
	return intent, nil
}

// submit 은 지정가 매수 한 건을 냄. sent 가 거짓이면 브로커로 아무것도 나가지 않았음(게이트 · 결속 · 입력 거부).
func (d *consoleBuyDesk) submit(ctx context.Context, market, symbol string, shares int64, price, key string) (number string, sent bool, err error) {
	// 브로커 전 거부 문장은 고정 문장만 — 오류 원문(설정 파일 경로 · 클라이언트 오류)을 화면 · 기록에 싣지 않음.
	intent, err := consoleBuyIntent(market, symbol, shares, price, key)
	if err != nil {
		return "", false, errors.New("주문 내용이 발주 규칙에 맞지 않아요")
	}
	// 발주 직전에 결속을 다시 확인 — 확인과 발주 사이에 budget 이 닫혔을 수 있음.
	if err := d.ready(ctx); err != nil {
		return "", false, errors.New("계정 공유 rate budget 결속을 확인하지 못했어요")
	}
	cfg, err := d.cfg.Load(context.Background())
	if err != nil {
		return "", false, errors.New("주문 설정을 읽지 못했어요")
	}
	off, err := d.orderer(ctx)
	if err != nil {
		return "", false, errors.New("공식 API 클라이언트를 준비하지 못했어요")
	}
	broker := &consoleBuyBroker{off: off}
	svc := trading.NewService(cfg.Trading, broker)
	// 우선순위는 Normal 로 못 박음 — 엔진 손절(Critical)이 이 주문 뒤에 줄 서지 않게(안전 불변식 4).
	ctx = accountbudget.WithPriority(ctx, accountbudget.Normal)
	res, err := svc.Place(ctx, intent, trading.ExecuteOptions{Execute: true, Confirm: svc.PreviewPlace(intent).ConfirmToken})
	if err != nil {
		if !broker.sent {
			return "", false, consoleBuyGateSentence(err)
		}
		return "", true, err
	}
	return res.OrderID, true, nil
}

// consoleBuyBrokerRefused 는 브로커로 나간 요청의 오류가 「브로커가 명시적으로 거절함」(접수 안 됨이 확실)인지 판정함(D1-9 2번).
// 판정 집합은 엔진과 같은 정본(journal.ClassifyHTTPMutation — 확정 거절은 400 · 401 · 403 · 404 · 405 · 415 · 422)을 그대로 씀:
// 401/403 은 official 이 ErrAuth · ErrIPNotAllowed 로 바꿔 주므로 401 로 옮겨 묻고(execgw.statusOf 와 같은 대응), 그 밖의 4xx 는
// *official.APIError 의 코드로 물음. 429 · 5xx · 408 · 409 같은 목록 밖 코드 · 전송 오류 · 시간 초과 · 응답 해석 실패는 체결 엔진에
// 닿았을 수 있어 거절로 보지 않음 — 「결과 모름」 으로 하루 누적에 셈. 계정 budget transport 가 보내지 않았다고 표시한 것(ErrNotSent)은
// 나가지 않은 요청이라 거절과 같게 셈에서 뺌.
func consoleBuyBrokerRefused(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, accountbudget.ErrNotSent) {
		return true
	}
	status := 0
	var api *official.APIError
	switch {
	case errors.As(err, &api):
		status = api.Code
	case errors.Is(err, official.ErrAuth), errors.Is(err, official.ErrIPNotAllowed):
		status = 401
	default:
		return false
	}
	return journal.ClassifyHTTPMutation(journal.SendComplete, status, nil).Class == journal.DispatchRejected
}

// consoleBuyGateSentence 는 브로커 전에 기존 주문 게이트가 막은 사유를 사람 말로 바꿈(콘솔은 이 설정을 바꾸지 않음 — 알리기만).
func consoleBuyGateSentence(err error) error {
	var disabled *trading.DisabledActionError
	switch {
	case errors.As(err, &disabled):
		return fmt.Errorf("주문 설정 trading.%s 가 꺼져 있어요", disabled.Action)
	case errors.Is(err, trading.ErrLiveActionsDisabled):
		return errors.New("주문 설정 trading.allow_live_order_actions 가 꺼져 있어요")
	default:
		return errors.New("기존 주문 게이트가 막았어요")
	}
}
