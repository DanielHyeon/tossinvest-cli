package engine

// a225_sellable_cap.go 는 브로커가 확정 거절한 보호 손절을 다음 주기에 매도가능 수량 안으로 다시 내게 하는 단계임(a225 design D1~D8).
//
// # 흐름
//
//   - 판정 경로(submit 의 default 갈래)는 「보호 손절이 dispatch_rejected_by_broker 로 확정 거절됐다」를 대기열에 넣기만 함 —
//     브로커 호출 · 원장 쓰기 0(D1, a197 D1 과 같은 모양).
//   - 관측 주기 끝(endExitOrderCycle, a197 단계 바로 뒤 · 로거 조기 반환 앞)이 먼저 지난 판독의 기억을 지우고(쓰이지 않았으면 만료 warn),
//     그 주기에 a197 이 판독하지 않았으면 대기열에서 한 포지션을 골라 원장으로 재확인한 뒤 매도가능을 한 번 읽어 기억함(D2 · D3 · D4).
//   - 다음 주기의 submit 이 상한 자리(applyFloor 뒤 · IssueReduction 앞)에서 그 기억을 한 번 쓰고 지움(D3 · D5 · D6).
//
// # 지키는 것
//
//   - 손절을 0 주로 만들거나 막지 않음: 상한은 보호 손절이고 1 ≤ floor(매도가능) < 판정 수량일 때만(D5). 판독 실패 · 시한 초과 · 1 미만 ·
//     낡음 · 세대 다름 · 확정 하한 적용 제출은 판정 수량 그대로(HEAD 와 같음).
//   - 판독 시한 1.5 초는 안전 조건(D2) — 없으면 기본 재시도(3 회 · 8 초)대로 돌아 거절된 손절마다 모든 포지션의 다음 관측이 그만큼 늦음.
//   - 기억은 「판독한 단계 → 다음 단계 시작」 사이(= 판독한 주기의 바로 다음 주기)에만 살고, 그 안에서도 판독 요청 시작 뒤 10 초까지만 유효(D3).
//   - 새 critical 없음 — 전용 로거 warn 줄뿐(D7, 이벤트 exit.proposal_capped · stage 로 가름).
//   - 같은 goroutine(ObserveOnce) 소유 — 잠금 없음. 메모리뿐이라 재시작하면 잃음(종전 동작).

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/accountbudget"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

const (
	// sellableReadTimeout 은 판독 하나의 시한임 — 안전 조건(D2, M19). 넘기면 판독 실패.
	sellableReadTimeout = 1500 * time.Millisecond
	// sellableRereadGap 은 포지션별 재판독 최소 간격임(D2).
	sellableRereadGap = 10 * time.Second
	// sellableValidFor 는 판독 요청 시작부터 기억이 유효한 시간임(D3, Manager r2 P2-D).
	sellableValidFor = 10 * time.Second
)

// warn 줄의 stage 값 — 같은 이벤트(exit.proposal_capped, normal)를 단계 사실로 가름(Manager Q5).
const (
	sellableStageCap        = "a225_sellable_cap"
	sellableStageReadFailed = "a225_sellable_read_failed"
	sellableStageExpired    = "a225_sellable_expired"
)

var errNoSellableReader = errors.New("engine: no sellable-quantity reader is wired")

// SellableReader 는 종목의 브로커 매도가능 수량 판독기임(생산: Context.Official — *official.Client).
type SellableReader interface {
	SellableQuantity(ctx context.Context, symbol string) (domain.SellableQuantity, error)
}

// sellableMemory 는 한 번 읽은 매도가능임. quantity 는 floor(판독값) — 1 이상 정수 십진(D4).
// requestedAt 은 판독 요청 시작 시각(o.clk)이고 유효 10 초의 기준임 — 판독 완료 · FetchedAt 을 쓰면 창이 판독 시간만큼 길어짐(M20).
type sellableMemory struct {
	item        externalBuyItem
	quantity    string
	requestedAt time.Time
}

// sellableCapOpens 는 열 조건임(D1): 보호 손절 ∧ 확정 거절 ∧ 사유가 dispatch_rejected_by_broker.
// 반대 미체결(a197 몫) · 인증 · 동의 · 자금 사유 · 익절 · 모호 · 브로커 전 거절은 열지 않음.
func sellableCapOpens(p exitpolicy.Proposal, out execgw.Outcome) bool {
	return isProtective(p) && out.State == journal.StateFailedConfirmed && out.Reason == journal.ReasonDispatchRejected
}

// noteSellableRefusal 은 판정 경로에서 열 조건을 대기열에 넣기만 함 — 판독은 주기 끝 단계가 함(브로커 호출 0).
func (o *ExitObserver) noteSellableRefusal(m managed) {
	for _, q := range o.sellableQueue {
		if q.positionID == m.position.ID {
			return
		}
	}
	// 항목 모양 · 재확인 판정식은 a197 것을 그대로 씀(externalBuyItemCurrent — 세대 = InstanceSeq, r2 P3-8).
	o.sellableQueue = append(o.sellableQueue, externalBuyItem{
		positionID:  m.position.ID,
		instanceSeq: m.position.InstanceSeq,
		market:      strings.ToLower(strings.TrimSpace(m.position.Market)),
		symbol:      strings.ToUpper(strings.TrimSpace(m.position.Symbol)),
	})
}

// dropSellableQueued 는 그 포지션의 대기열 항목을 지움.
func (o *ExitObserver) dropSellableQueued(positionID string) {
	kept := o.sellableQueue[:0]
	for _, q := range o.sellableQueue {
		if q.positionID != positionID {
			kept = append(kept, q)
		}
	}
	o.sellableQueue = kept
}

// capAtSellable 은 submit 의 상한 자리임(D3 · D5 · D6) — applyFloor 뒤 · 주문 줄 · IssueReduction 앞의 한 곳.
//   - 그 포지션의 submit 은 결과 무관 대기열 항목과 기억을 지움(판독 전 재도달 — r2 P3-2, 한 번 쓰기 — D3). 다시 거절되면 B15 가 다시 넣음.
//   - 확정 하한이 적용된 제출은 그 제출에서 새로 읽은 하한이 이기므로 a225 상한을 쓰지 않음(D6, r2 P3-3).
//   - 상한은 보호 손절이고 같은 세대 · 요청 뒤 10 초 이내 · 1 ≤ 기억 < 수량일 때만 — 줄이기만 함(D5).
func (o *ExitObserver) capAtSellable(m managed, proposal exitpolicy.Proposal, quantity string, capped, floorApplies bool) (string, bool) {
	id := m.position.ID
	o.dropSellableQueued(id)
	mem, ok := o.sellableMemo[id]
	delete(o.sellableMemo, id)
	if !ok {
		o.sellableUnlatch(sellableStageCap, id)
		return quantity, capped
	}
	o.sellableUnlatch(sellableStageExpired, id)
	if floorApplies || !isProtective(proposal) || mem.item.instanceSeq != m.position.InstanceSeq {
		o.sellableUnlatch(sellableStageCap, id)
		return quantity, capped
	}
	if o.clk.Now().Sub(mem.requestedAt) > sellableValidFor {
		o.sellableWarn(sellableStageExpired, mem.item, "the sellable quantity read before this stop is older than 10 s; the stop goes out at the judged quantity")
		o.sellableUnlatch(sellableStageCap, id)
		return quantity, capped
	}
	cmp, err := riskcalc.CompareDecimal(mem.quantity, quantity)
	if err != nil || cmp >= 0 {
		o.sellableUnlatch(sellableStageCap, id)
		return quantity, capped
	}
	o.sellableWarn(sellableStageCap, mem.item,
		fmt.Sprintf("매도가능이 판정 수량보다 작아 손절을 %s 주만 냈다(판정 %s 주) — 원장 밖 매도(앱 주문 등) · 원장 매도 · 원장/브로커 보유 표류일 수 있음, "+
			"남은 몫은 덮는 주문이 없으면 다음 판정 전까지 보호되지 않음", mem.quantity, quantity),
		obs.FieldQuantity, mem.quantity, "proposed", quantity)
	return mem.quantity, true
}

// runSellableStage 는 주기 끝 단계임(D2 · D3). a197Read 는 그 주기에 a197 단계가 브로커를 읽었는지(endExitOrderCycle 이 a197 앞에서 잼) —
// 읽었으면 판독을 다음 주기로 미룸(대기열 유지 — 주기 끝 체류 합 상한). 단계 안의 패닉은 거둬 관측 루프를 내리지 않음(r2 P3-7).
// 이 주기의 a225 줄(submit 이 넣은 상한 · 만료 줄 포함)은 단계의 마지막 defer 가 씀 — 모든 판정 · 제출 뒤(리뷰 r1 P1-1).
func (o *ExitObserver) runSellableStage(ctx context.Context, a197Read bool) {
	defer o.flushSellableLines()
	var item externalBuyItem
	defer func() {
		if r := recover(); r != nil {
			o.sellableLog(sellableStageReadFailed, item, "the sellable stage panicked and was contained; nothing is remembered this cycle")
		}
	}()
	// 이 단계 앞의 기억은 판독한 주기의 바로 다음 주기를 이미 지났음 — 쓰였으면 submit 이 지웠고, 남은 것은 쓰이지 않고 만료된 것(D3, Manager Q3).
	// 닫힌 포지션의 기억도 같은 규칙으로 한 주기 안에 사라짐.
	for id, mem := range o.sellableMemo {
		delete(o.sellableMemo, id)
		o.sellableWarn(sellableStageExpired, mem.item, "the sellable quantity read for this stop expired unused (no stop reached the order point in the next cycle)")
	}
	if a197Read || len(o.sellableQueue) == 0 || ctx.Err() != nil {
		return
	}
	var ok bool
	if item, ok = o.pickSellableItem(); !ok {
		return
	}
	// 판독 직전 원장 재확인 — 그 포지션이 여전히 열려 있고 같은 세대(InstanceSeq)인가(a197 M-3 와 같은 판정식). 아니면 대기열에서 뺌.
	positions, err := o.opts.Journal.Positions(ctx, o.opts.AccountRef)
	if err != nil {
		o.sellableWarn(sellableStageReadFailed, item, "the positions could not be re-read before the sellable read; nothing is read this cycle")
		return
	}
	o.dropSellableQueued(item.positionID)
	if !externalBuyItemCurrent(item, positions) {
		return
	}
	requested := o.clk.Now()
	if o.sellableReadAt == nil {
		o.sellableReadAt = map[string]time.Time{}
	}
	o.sellableReadAt[item.positionID] = requested
	q, err := o.readSellable(ctx, item.symbol)
	if err != nil {
		o.sellableWarn(sellableStageReadFailed, item, "the sellable quantity could not be read within 1.5 s; the next stop goes out at the judged quantity")
		return
	}
	o.sellableUnlatch(sellableStageReadFailed, item.positionID)
	// 정수화(D4): 0 · 음수 · 1 미만 · 해석 불가(NaN · Inf)는 기억하지 않음 — 거짓 0 이 손절을 늦추는 길이 없음.
	whole := math.Floor(q.Quantity)
	if !(whole >= 1) || math.IsInf(whole, 1) {
		return
	}
	if o.sellableMemo == nil {
		o.sellableMemo = map[string]sellableMemory{}
	}
	// 새 판독은 새 구간임 — 쓰이지 않은 만료를 판독마다 한 줄씩 세게 만료 래치를 풂(gstack P3-A, 운영 집계).
	o.sellableUnlatch(sellableStageExpired, item.positionID)
	o.sellableMemo[item.positionID] = sellableMemory{item: item, quantity: strconv.FormatFloat(whole, 'f', 0, 64), requestedAt: requested}
}

// pickSellableItem 은 재판독 간격(10 초)이 지난 것 중 가장 오래 안 읽은 포지션 하나를 고름(D2 — 주기당 한 포지션).
func (o *ExitObserver) pickSellableItem() (externalBuyItem, bool) {
	now := o.clk.Now()
	var best externalBuyItem
	found := false
	for _, q := range o.sellableQueue {
		last, read := o.sellableReadAt[q.positionID]
		if read && now.Sub(last) < sellableRereadGap {
			continue
		}
		if !found || last.Before(o.sellableReadAt[best.positionID]) {
			best, found = q, true
		}
	}
	return best, found
}

// readSellable 은 기록 전용 exit retrier 로 시한 1.5 초 안에 한 번 읽음(D2). 판독기 · retrier 가 없으면 판독 실패(r2 P3-7).
// 계좌 예산 우선순위는 a197 선례와 같은 Critical.
func (o *ExitObserver) readSellable(ctx context.Context, symbol string) (domain.SellableQuantity, error) {
	if o.opts.Sellable == nil || o.opts.Retrier == nil {
		return domain.SellableQuantity{}, errNoSellableReader
	}
	ctx, cancel := context.WithTimeout(accountbudget.WithPriority(ctx, accountbudget.Critical), sellableReadTimeout)
	defer cancel()
	var got domain.SellableQuantity
	err := o.opts.Retrier.Query(ctx, execgw.QueryHoldings, func(ctx context.Context) error {
		q, err := o.opts.Sellable.SellableQuantity(ctx, symbol)
		got = q
		return err
	})
	return got, err
}

// sellableWarn 은 포지션 · stage 별 연속 구간 래치를 건 warn 줄임(D7) — 같은 사실이 이어지는 동안 한 줄.
func (o *ExitObserver) sellableWarn(stage string, item externalBuyItem, detail string, extra ...any) {
	key := stage + "|" + item.positionID
	if o.sellableWarned[key] {
		return
	}
	if o.sellableWarned == nil {
		o.sellableWarned = map[string]bool{}
	}
	o.sellableWarned[key] = true
	o.sellableLog(stage, item, detail, extra...)
}

func (o *ExitObserver) sellableUnlatch(stage, positionID string) {
	delete(o.sellableWarned, stage+"|"+positionID)
}

// sellableLine 은 주기 끝에 쓸 a225 warn 줄 하나임.
type sellableLine struct {
	stage  string
	item   externalBuyItem
	detail string
	extra  []any
}

// sellableLog 는 warn 한 줄을 이 주기의 대기열에 넣기만 함(메모리 append) — submit 안(Place 앞)에서도 불리므로 여기서 쓰지 않음(리뷰 r1 P1-1,
// a129 exit_order_log.go 머리 규칙). 단계 recover 처리기도 이것만 부르므로 처리기 안에서 다시 패닉하지 않음(리뷰 r1 P2-1).
func (o *ExitObserver) sellableLog(stage string, item externalBuyItem, detail string, extra ...any) {
	o.sellableLines = append(o.sellableLines, sellableLine{stage: stage, item: item, detail: detail, extra: extra})
}

// flushSellableLines 는 대기열을 비우며 전용 로거(계좌 필드 없음)에 씀 — 알림(outbox) 없음. 로거가 없으면 버림.
func (o *ExitObserver) flushSellableLines() {
	lines := o.sellableLines
	o.sellableLines = nil
	for _, l := range lines {
		o.writeSellableLine(l)
	}
}

// writeSellableLine 은 줄 하나를 씀. recover 는 이 쓰기 하나만 감쌈 — 쓰기 대상의 패닉이 관측 루프를 끝내지 않게(writeExitOrder 와 같은 규칙).
func (o *ExitObserver) writeSellableLine(l sellableLine) {
	logger := o.opts.ExitOrderLog
	if logger == nil {
		return
	}
	defer func() { _ = recover() }()
	args := append([]any{"origin", "exit", "stage", l.stage, "position_id", l.item.positionID, obs.FieldSymbol, l.item.symbol, obs.FieldDetail, l.detail}, l.extra...)
	logger.Warn(obs.EventExitProposalCapped, args...)
}
