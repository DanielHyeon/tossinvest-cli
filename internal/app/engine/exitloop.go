package engine

// exitloop.go is the exit observation loop (add-core-domain tasks 7.4 and 7.5):
// the component that turns internal/exitpolicy's pure judgement into a
// protection decision the account actually feels.
//
// # What one cycle is
//
//	 1. read the account's positions and its open exit states
//	 2. open a state for a newly held position, alert on one that cannot have one
//	 3. one price read for every held symbol, through the Retrier
//	 4. per position: evaluate, persist the judgement, and — if it proposed
//	    something — arm, mint, attach, submit
//
// Steps 1, 2 and 4 are local. Step 3 is the only broker call the loop makes, and
// it is one call for every held symbol rather than one per symbol
// (exit-policy: 보유 심볼 fan-out).
//
// # The rate budget (§0.4)
//
// One `GET /api/v1/prices` per interval, default 5 s, for the whole held set:
// **0.2 req/s**, independent of how many positions are open. The retry matrix's
// steady-state total (archive/2026-07-26-harden-execution-base/retry-matrix.md
// §3) was under 0.5 req/s; this loop takes it to under 0.7 req/s, and the
// retry worst case is bounded by the query budget (8 s) exactly as every other
// GET is. Nothing here polls per position: a fan-out that scaled with the
// portfolio would make the budget a function of a number nobody bounded.
//
// # Deference to fill detection
//
// Fill detection has an SLO and this loop does not, and when the two compete the
// order is fixed: **fill detection first** (exit-policy: 체결 감지 SLO에 양보).
// The reason is not politeness. Fill detection is what moves `taken_ratio_total`
// and resolves a pending proposal; a loop that starved it would go on judging
// against a position it believes is larger than it is, and would re-propose
// take-profits against quantity that has already been sold. So: when the
// injected [SLOPressure] reports the detector is behind, the cycle is skipped
// whole — the price read is not made, the judgement is not run, and the outage
// clock keeps running, which means sustained deference eventually escalates
// exactly as sustained failure does. That last part is deliberate: "we chose not
// to look" and "we could not look" leave a position equally unprotected.
//
// # The outage ladder
//
//	15 s   the landed staleness table blocks new entries (execgw.QueryPrice)
//	60 s   EXIT_OBSERVATION_OUTAGE → ENTRY_BLOCKED + a critical alert
//
// The first rung costs nothing here: [execgw.Retrier] stamps freshness on every
// success and the entry gate expires it on its own. Wiring that stamp is the
// point of routing the price read through the Retrier at all — without it the
// price query is never fresh, and a gate-ON engine refuses every entry with
// QUERY_STALE.
//
// The second rung is this file's, and it is the fourth producer of an automatic
// tightening (issues.md, task 3.2). It fires once per outage: the transition is
// idempotent (a no-op once the mode is already there) but the alert is not, and
// a critical alert re-published every five seconds is a transport budget spent
// on one fact.
//
// # What this file does not do
//
// It does not decide anything about protection — internal/exitpolicy does, from
// values — and it does not write a baseline, a watermark or a level itself:
// every such write goes through journal.RecordExitJudgement, in the same
// transaction as the arming and the history row. It also holds no state that a
// restart would need. The armed proposal, the level, the watermark and the
// baseline are all rows; the only fields on the observer are alert latches and
// timers, whose loss on restart re-raises the alert rather than losing it.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/accountbudget"
	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/orderintent"
	"github.com/JungHoonGhae/tossinvest-cli/internal/risk"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// DefaultExitObservationInterval is the observation period (exit-policy: 주기
// 기본 2초). KR · US 가 한 루프 · 한 가격 배치라 두 시장을 함께 정함 — a205 에서 5초 → 2초(사용자 지시 2026-11-27).
// 하한가 갱신기의 시한도 이 값에서 유도됨(lowerLimitReadTimeout — 2초면 읽기 1초 · 사전조회 1초, a205 design D2).
// 콘솔에 같은 값의 사본이 둘 있음(internal/console lineRefreshInterval · engineRuntimeInterval — 콘솔은 이 패키지를 import 못 함).
const DefaultExitObservationInterval = 2 * time.Second

// DefaultExitObservationOutage is how long observation may fail before the
// account is tightened (exit-policy: staleness 임계 기본 60초).
//
// It is a duration, not a cycle count: at the default interval it is thirty
// intervals (twelve at the old five seconds — the "four" this comment used to
// say was already wrong), which is what makes a single failed read — or a single
// deferred cycle — not an incident while a persistent one is.
const DefaultExitObservationOutage = 60 * time.Second

// DefaultExitLiquidationDelayBound is how long a breach liquidation may be held
// back by an unsettled mutation on the same symbol before it is a critical alert
// (exit-policy: 지연이 유계를 넘으면 critical 알림).
//
// The bound is the IN_DOUBT resolution procedure's own: a mutation that has not
// settled within it is a mutation the resolver has already failed to settle, so
// the delay is no longer "an order is in flight" but "nobody knows what the
// account holds" — and a liquidation waiting on that is the residual risk
// exit-policy names as 브로커측 보호 도입 전의 잔존 리스크.
const DefaultExitLiquidationDelayBound = 30 * time.Second

// PriceReader is the market read the loop makes. Context.Official satisfies it.
type PriceReader interface {
	Prices(ctx context.Context, symbols []string) ([]domain.Quote, error)
}

// ReductionIssuer mints the RISK_REDUCING decision a proposal is submitted
// under. *execgw.RiskGuardian satisfies it.
//
// It is the Guardian path and not the plain issuer on purpose: exit-policy
// requires a proposal to travel "Guardian 위험 감소 경로 경유", which is what
// checks the one thing an exit can get wrong — selling more than the account
// holds. Working-order cancels are minted by the plain execgw.Issuer instead, like manual flatten (a198 D2).
type ReductionIssuer interface {
	IssueReduction(ctx context.Context, req execgw.ReductionIssuance) (execgw.Issued, error)
}

// ExitSubmitter is the order surface. *execgw.Gateway satisfies it, and nothing
// else in this package may: a proposal that reached the broker without a
// persisted decision would be an order with no authority behind it.
type ExitSubmitter interface {
	Place(ctx context.Context, req execgw.PlaceRequest) (execgw.Outcome, error)
	Cancel(ctx context.Context, req execgw.CancelRequest) (execgw.Outcome, error)
	// UnsettledOnSymbol 은 같은 종목의 미종결 attempt 임 — 주문 경로의 checkSymbolFree 와 같은 판정 함수(a094 D−4.7).
	// 청소가 이것을 보고 치움 미완료로 판정하므로, 게이트웨이가 어차피 거절할 제출을 무장 · 해제하지 않음.
	UnsettledOnSymbol(ctx context.Context, market, symbol string) ([]journal.AttemptRecord, error)
}

// ExitAlerter receives the loop's operator alerts. *obs.Notifier satisfies it.
type ExitAlerter interface {
	Notify(ctx context.Context, e obs.Event) error
}

// SLOPressure reports whether fill detection is behind its objective, which is
// the condition this loop yields to. *filldetect.Detector does not satisfy it
// directly — the adapter is in the engine's wiring, so this package does not
// depend on the detector.
type SLOPressure interface {
	FillDetectionBehind() bool
}

// FloorSource supplies the RECONCILE confirmed floor for one symbol (task 7.5).
//
// The bool is "this symbol is under RECONCILE, so the floor applies". A symbol
// that is not is not capped at all: the confirmed floor is the bound on what an
// automated path may sell *while the engine and the account disagree*, and
// applying it in normal operation would put a broker round trip in front of
// every liquidation.
type FloorSource interface {
	ConfirmedFloor(ctx context.Context, market, symbol string) (riskcalc.ConfirmedFloor, bool, error)
}

// ExitObserverOptions is the loop's wiring.
type ExitObserverOptions struct {
	// Journal owns every durable thing the loop touches. Required.
	Journal *journal.Journal
	// Prices is the market read. Required.
	Prices PriceReader
	// Retrier runs that read under the matrix and stamps its freshness.
	// Required — see the file header on QUERY_STALE.
	Retrier *execgw.Retrier
	// Issuer mints the sell-submission reduction decisions (clearing cancels use execgw.Issuer — a198 D2). Required.
	Issuer ReductionIssuer
	// Submit is the order surface. Required.
	Submit ExitSubmitter
	// lowerLimitBoard 는 보호 청산의 하한가 스냅샷임. nil이면 기존 지정가 경로만 사용함.
	lowerLimitBoard *exitLowerLimitBoard
	// Alerts receives the operator alerts. Optional only so the loop can be unit
	// tested; an engine without one judges silently.
	Alerts ExitAlerter
	// Names is how an alert calls a stock. Filled by the reconciliation loop from
	// the holdings snapshot it already takes (a085). Nil renders bare codes.
	Names *InstrumentNames
	// Log receives the structured lines. Optional.
	Log *obs.Logger
	// UnobservedLog 는 a090 의 미관측 줄(exit.position_unobserved, normal)만 받는 전용 로거임. 선택.
	// Log 와 따로 둔 이유: Log 의 기존 줄은 계좌 원문을 싣고(logErr) 생산에서 nil 이라, 새 줄만 내보내려면 좁은 싱크가 필요함.
	UnobservedLog *obs.Logger
	// Costs is the shared cost model, for the real break-even the BREAKEVEN
	// ratchet level is composed from. Required: an unconfigured model drops
	// break-even onto the entry price, which would promote the baseline early.
	Costs costs.Model
	// Floor supplies the RECONCILE cap. Optional; nil caps nothing, which is the
	// right behaviour for a build with no reconciliation loop running.
	Floor FloorSource
	// SLO is the deference source. Optional; nil never defers.
	SLO SLOPressure
	// Escalate persists the outage tightening. Optional; nil leaves the alert as
	// the only consequence. *journal.Journal satisfies it.
	Escalate execgw.ModeEscalation
	// Announcer is told about a transition that changed something. Optional.
	Announcer journal.ModeAnnouncer
	// Critical 은 a094 의 새 critical(park 원인 · 연속 청소 실패 · 종결 증거 대기)을 창 0 으로 기록하는 알림기의
	// 단일 입구임(a092 K6). 조립부가 *obs.Notifier 를 넣음. nil 이면 경고 로그만 남음(durable 아님).
	Critical CriticalRecorder
	// NotificationsEnabled 는 로드된 설정의 notifications.enabled 임(a091 — a095 와 같은 원천). 보호 청산 0주를 critical 로 매기는
	// 전제 — 꺼진 엔진에서 critical 은 보낼 수 없는 행이 되어 진입을 멈추므로(정본 「무관리 보유 보고의 등급은 사실이 정한다」와
	// 같은 규칙) 옛 캡 종류(normal)로 남음. 생산 배선이 호출자 값과 무관하게 덮음.
	NotificationsEnabled bool
	// ZeroFloorLog 는 a091 의 0주 보고 줄(B2 의 가린 오류 · 기록 실패)만 받는 전용 로거임 — 계좌 필드 없는 줄만 씀. Log 는 생산에서 nil 이라
	// 따로 둠(UnobservedLog 와 같은 이유). 생산 배선이 엔진 로거로 덮음. nil 이면 그 줄은 버려짐.
	ZeroFloorLog *obs.Logger
	// ExitOrderLog 는 a129 의 청산 주문 생애 줄(확정 · 결과 미상 · 거부 · 브로커 전 거절 · 체결 · 무체결 종결)만 받는 전용 로거임. 선택.
	// Log 와 따로 둔 이유는 UnobservedLog 와 같음 — 화이트리스트 필드만 씀(exit_order_log.go). nil 이면 줄도 체결 따라가기도 원장 읽기도 0.
	// 생산 배선은 engineRuntime 이 엔진 로거를 넣음(2026-10-07 010170 손절이 engine.log 에 0 줄이던 원인).
	ExitOrderLog *obs.Logger
	// SourceAgeLog 는 a163 의 체결 나이 보고 줄(exit.source_age — 구간 전이 · 거둔 패닉)만 받는 전용 로거임. 선택.
	// Log 와 따로 둔 이유는 UnobservedLog 와 같음(Log 는 생산에서 nil · 계좌 원문). 생산 배선은 engineRuntime 이 엔진 로거를 넣음.
	// nil 이면 줄 0 — 그래서 생산 배선 시험이 따로 있음(a129 선례).
	SourceAgeLog *obs.Logger
	// SourceAgeReport 는 체결 나이 보고 토글임(a163 design D8, 기본 false = 보고 없음 = a163 이전 동작). 판정 입력이 아님 —
	// 보고 진입 함수(exit_source_age.go)만 읽음. 생산 배선(Context.ExitObserver)이 로드된 설정으로 호출자 값과 무관하게 덮음.
	SourceAgeReport bool
	// ExternalBuyCancel 은 손절을 막는 외부 매수 미체결 취소 토글임(a197 design D8, 기본 false = 조회 0 · 취소 0 · park 0 = a197 이전 동작).
	// 생산 배선(Context.ExitObserver)이 로드된 설정으로 호출자 값과 무관하게 덮음. 기동 때만 읽음.
	ExternalBuyCancel bool
	// OpenOrders 는 그 단계가 종목의 미체결 목록을 읽는 판독기임(a197 D4). 생산 배선이 execgw.OfficialOrders 로 덮음.
	// nil 이면 토글이 켜져 있어도 「읽지 못함」 — 취소 0.
	OpenOrders execgw.OrderPager
	// Sellable 은 확정 거절된 보호 손절 뒤 주기 끝에 종목의 매도가능 수량을 읽는 판독기임(a225 design D2). 생산 배선(Context.ExitObserver)이
	// 엔진의 공식 판독기로 호출자 값과 무관하게 덮음. nil 이면 판독 실패로 처리 — 상한 0 = 종전 동작.
	Sellable SellableReader

	// AccountRef scopes everything. Required.
	AccountRef string
	// Clock drives the interval and every duration judgement. Defaults to the
	// system clock.
	Clock clock.Clock
	// Interval is the observation period. Zero takes the default.
	Interval time.Duration
	// OutageAfter is the tightening threshold. Zero takes the default.
	OutageAfter time.Duration
	// DelayBound is the in-flight delay alert threshold. Zero takes the default.
	DelayBound time.Duration

	// Ratchet overrides the trigger table. Nil takes exitpolicy's default.
	Ratchet *exitpolicy.RatchetConfig
	// Ladder overrides the rung table. Nil takes exitpolicy's default.
	Ladder *exitpolicy.LadderPolicy
	// CommonPolicy is the startup snapshot applied only when a new exit state is
	// opened. Empty preserves legacy RATCHET.
	CommonPolicy string

	// NewID mints intent ids. Defaults to 128 bits of randomness.
	NewID func() string

	// TrailingFloor 는 KR · US 추적 손절 하한 토글임(a218 design D6, US 는 a219 부터 — 기본 false = 하한 · 재평가 · 눌림 기록 0 = a218 이전 동작).
	// 생산 배선(Context.ExitObserver)이 로드된 설정으로 호출자 값과 무관하게 덮음. 기동 때만 읽음.
	TrailingFloor bool
	// GivebackMarks 는 a218 눌림 기록 전용 저널 핸들임(design D5 — busy 50 ms). 생산 배선이 토글 참일 때만 열어 넣음. nil 이면 기록 0.
	GivebackMarks *journal.GivebackMarks
	// GivebackLog 는 눌림 기록 실패 줄(고정 문구)만 받는 싱크임 — Log 는 생산에서 nil 이라 따로 둠(UnobservedLog 와 같은 이유).
	GivebackLog *obs.Logger
}

// ExitObserver is the loop.
type ExitObserver struct {
	protectionAlerts []obs.Event
	opts             ExitObserverOptions
	clk              clock.Clock
	ratchet          exitpolicy.RatchetConfig
	ladder           exitpolicy.LadderPolicy

	// afterClearMarks 는 a221 D2 — 이 주기 첫 판 보류가 커밋된 뒤 치움이 확인돼 치움 뒤 재판정할 포지션들. judgeAfterClear 가 비움.
	afterClearMarks map[string]bool
	// judgingAfterClear 는 치움 뒤 재판정 판을 도는 중임 — 그 안에서는 재확인 · 표시 없음(최대 한 번), 연속 실패도 다시 세지 않음(D2d).
	judgingAfterClear bool

	// lastObserved is when a price read last succeeded. Zero means "not yet",
	// which is measured from start so a loop that never reads escalates.
	lastObserved time.Time
	// startedAt anchors that measurement.
	startedAt time.Time
	// outageRaised stops the critical alert repeating for one outage.
	outageRaised bool
	// unmanaged latches the external-position alert, one per position id
	// (exit-policy: 발견 시 알림, not "every five seconds").
	unmanaged map[string]bool
	// refused latches the refusal-to-judge alert per position.
	refused map[string]bool
	// quarantineAnnounced latches the quarantine-creation alert per quarantine
	// row — position, generation and version — so a release followed by a
	// re-quarantine announces again. See exit_quarantine_announce.go. It is
	// initialised lazily on first use; a nil map already reads as "nothing
	// announced", which is the correct starting state.
	quarantineAnnounced map[string]bool
	// delayedSince is when a symbol's liquidation first found the symbol busy.
	delayedSince map[string]time.Time
	// delayAlerted stops that alert repeating within one delay.
	delayAlerted map[string]bool
	// clearStreak 는 포지션별 청소 연속 실패임(a094 D−2.7 · D−7.1 — key 는 연속 id). 관측자 상태라 재시작하면 새 연속.
	clearStreak map[string]*clearStreak
	// episodeRecorded 는 a094 의 명명 critical 을 한 프로세스에서 다시 적재하지 않게 하는 래치임(적재 중복 최적화).
	episodeRecorded map[string]bool
	// clearCancelLogged 는 a198 의 길 치우기 취소 실패 줄 중복 억제 표시임(key 포지션|주문 → 상태|사유). 메모리 — 재시작하면 다시 씀.
	clearCancelLogged  map[string]string
	clearCancelPending []clearCancelLine // 이 주기의 취소 실패 줄 — 주기 끝(endExitOrderCycle)에 씀(a198 D4 재결정)
	// observationSequence distinguishes fallback observations when the quote
	// source supplies no FetchedAt and a test/frozen clock does not advance.
	observationSequence atomic.Uint64
	// unobserved 는 보유·대상 포지션별 미관측 기록임(a090, exit_unobserved.go). 지연 초기화 — nil 이 「기록 없음」.
	// 재시작하면 잃음(파일 머리 계약: 잃으면 다시 세고 다시 알림).
	unobserved map[string]*unobservedRecord
	// pendingModeNotices 는 커밋된 강화의 적재 못 한 공지임 — 처리 주기마다 같은 key 로 재시도(a090 design D10).
	pendingModeNotices []obs.Event
	// cycleUnobserved 는 진행 중인 주기 하나의 표시 · 원인 · 판정 진입 집계임(a090). 주기 신원(owner)으로 묶어,
	// settle 을 부르지 않은 주기(B4)의 집계가 다음 주기로 새지 않게 함.
	cycleUnobserved *unobservedCycle
	// exitOrderQueue 는 이 주기에 submit 이 넣은 a129 줄임 — 주기 끝(endExitOrderCycle)에 씀. ExitOrderLog nil 이면 늘 비어 있음.
	exitOrderQueue []queuedExitOrderLine
	// exitOrderRefused 는 포지션별 마지막 거절 줄의 서명임 — 같은 거절이 연속한 주기에 반복될 때 첫 줄만 쓰게 함(a129).
	exitOrderRefused map[string]string
	// exitOrderRefusedNow 는 이 주기에 거절 줄이 난 포지션임 — 주기 끝에 이 집합 밖의 래치를 풂(a129).
	exitOrderRefusedNow map[string]bool
	// exitFills 는 체결을 따라가는 청산 주문임(intent id → 항목, a129). 지연 초기화 — 재시작하면 잃음.
	exitFills map[string]*exitFillWatch
	// sourceAge 는 a163 체결 나이 보고의 포지션별 래치임(position id → 마지막 구간 · 알림함). 지연 초기화 — 재시작하면 잃음.
	// ObserveOnce 의 goroutine 만 읽고 씀(unobserved 와 같은 소유) — 잠금 없음, concurrent map write 는 recover 로 못 거둠.
	sourceAge map[string]*sourceAgeRecord
	// sourceAgePanicLogged 는 거둔 보고 패닉의 고정 문구 줄을 연속의 첫 주기에만 쓰게 하는 래치임(a163, 같은 goroutine 소유).
	sourceAgePanicLogged bool
	// externalBuyQueue 는 이 주기에 보호 손절이 반대 미체결로 거절된 포지션임(a197 D1) — 판정 경로는 넣기만 하고 주기 끝(endExitOrderCycle)이
	// 꺼내 씀. 같은 goroutine 소유 — 잠금 없음.
	externalBuyQueue []externalBuyItem
	// externalBuyTried 는 포지션별 마지막 처리 시각임(a197 D4 나 — 주기당 하나를 고를 때 가장 오래 처리 안 된 것 먼저). 메모리 — 재시작하면 잃음.
	externalBuyTried map[string]time.Time
	// refusalStreaks 는 포지션별로 이 프로세스가 센 연속 해제(거절 · 취소)임(a207 D5). release 가 원장의 released=true 를 받을 때만 더하고,
	// 확정 수용이 떼어 해소 알림으로 넘김. 같은 goroutine 소유 — 잠금 없음. 메모리 — 재시작하면 0 부터 다시 셈.
	refusalStreaks map[string]*refusalStreak
	// unblockNotices 는 이 주기에 막힘이 풀린 포지션의 해소 알림임(a207 D6) — 확정 갈래는 넣기만 하고 주기 끝(endExitOrderCycle)이 넘김.
	unblockNotices []obs.Event
	// givebackMarked 는 a218 눌림 기록에서 커밋까지 끝난 (포지션 · instance · lifecycle generation · 임계) 키임 — 같은 주기 반복 쓰기를 줄임.
	// 메모리 — 재시작하면 비고 저널의 PK 충돌 DO NOTHING(ON CONFLICT … DO NOTHING)이 중복을 막음. 같은 goroutine 소유 — 잠금 없음.
	givebackMarked map[givebackKey]bool
	// givebackFailClass · givebackFailRepeats · givebackFailLoggedAt 은 눌림 기록 실패 줄 묶기 상태임(a218 gstack 리뷰 P3-1, a218_giveback.go).
	givebackFailClass    string
	givebackFailRepeats  int
	givebackFailLoggedAt time.Time
	// quoteCurrencyWarned 는 a222 꼬리표만 엇갈린 시세 경고의 포지션별 래치임(연속 구간마다 한 줄). 같은 goroutine 소유 — 잠금 없음.
	// 메모리 — 재시작하면 비어 다시 한 줄 씀.
	quoteCurrencyWarned map[string]bool
	// sellableQueue 는 보호 손절이 dispatch_rejected_by_broker 로 확정 거절된 포지션임(a225 D1) — 판정 경로는 넣기만 하고 주기 끝 단계가 꺼내 읽음.
	// sellableMemo 는 그 판독의 기억(포지션 id → 세대 · 정수 매도가능 · 요청 시각, D3), sellableReadAt 은 포지션별 마지막 판독 요청 시각(D2 간격),
	// sellableWarned 는 warn 줄의 stage · 포지션별 연속 구간 래치(D7). 같은 goroutine 소유 — 잠금 없음. 메모리 — 재시작하면 잃음(종전 동작).
	sellableQueue  []externalBuyItem
	sellableMemo   map[string]sellableMemory
	sellableReadAt map[string]time.Time
	sellableWarned map[string]bool
	// sellableLines 는 이 주기의 a225 warn 줄 대기열임(리뷰 r1 P1-1) — submit 은 넣기만 하고 주기 끝 단계가 줄마다 recover 안에서 씀(a129 규칙).
	sellableLines []sellableLine
}

// NewExitObserver validates the wiring and snapshots the common selection used
// only for opening new states. Active ladder states carry their own policy ID
// and are resolved independently on every judgement.
func NewExitObserver(opts ExitObserverOptions) (*ExitObserver, error) {
	switch {
	case opts.Journal == nil:
		return nil, errors.New("engine: the exit observation loop needs the journal that owns the exit states")
	case opts.Prices == nil:
		return nil, errors.New("engine: the exit observation loop needs a price read; a loop with no observation " +
			"holds every judgement forever and never says so")
	case opts.Retrier == nil:
		return nil, errors.New("engine: the exit observation loop needs the Retrier — it is what stamps the " +
			"price query's freshness, and without the stamp every entry is refused as QUERY_STALE")
	case opts.Issuer == nil:
		return nil, errors.New("engine: the exit observation loop needs a reduction issuer; a proposal must " +
			"travel the Guardian risk-reducing path")
	case opts.Submit == nil:
		return nil, errors.New("engine: the exit observation loop needs the execution gateway")
	case strings.TrimSpace(opts.AccountRef) == "":
		return nil, errors.New("engine: the exit observation loop is scoped to one account; none was named")
	case !opts.Costs.Configured():
		return nil, errors.New("engine: the exit observation loop needs a cost model; an unconfigured one " +
			"prices the round trip as free and drops the break-even baseline onto the entry price")
	}

	if !opts.Retrier.EnginePollReaderAllowed(opts.Prices) {
		return nil, errors.New("engine: exit reader does not match poll binding")
	}

	ratchet := exitpolicy.DefaultRatchetConfig()
	if opts.Ratchet != nil {
		ratchet = *opts.Ratchet
	}
	if err := ratchet.Validate(); err != nil {
		return nil, fmt.Errorf("engine: the configured ratchet table is not a ratchet: %w", err)
	}
	ladder := exitpolicy.DefaultLadderPolicy()
	if opts.Ladder != nil {
		ladder = *opts.Ladder
	}
	if err := ladder.Validate(); err != nil {
		return nil, fmt.Errorf("engine: the configured rung table is not a ladder: %w", err)
	}
	if id := strings.TrimSpace(opts.CommonPolicy); id != "" {
		if _, ok := exitpolicy.CommonPolicyByID(id); !ok {
			return nil, fmt.Errorf("engine: unknown common exit policy %q", id)
		}
		opts.CommonPolicy = id
	}

	clk := opts.Clock
	if clk == nil {
		clk = clock.System()
	}
	if opts.NewID == nil {
		opts.NewID = randomExitID
	}
	return &ExitObserver{
		opts:         opts,
		clk:          clk,
		ratchet:      ratchet,
		ladder:       ladder,
		startedAt:    clk.Now(),
		unmanaged:    map[string]bool{},
		refused:      map[string]bool{},
		delayedSince: map[string]time.Time{},
		delayAlerted: map[string]bool{},
	}, nil
}

// Interval is the observation period this observer runs at.
func (o *ExitObserver) Interval() time.Duration {
	if o.opts.Interval > 0 {
		return o.opts.Interval
	}
	return DefaultExitObservationInterval
}

func (o *ExitObserver) outageAfter() time.Duration {
	if o.opts.OutageAfter > 0 {
		return o.opts.OutageAfter
	}
	return DefaultExitObservationOutage
}

func (o *ExitObserver) delayBound() time.Duration {
	if o.opts.DelayBound > 0 {
		return o.opts.DelayBound
	}
	return DefaultExitLiquidationDelayBound
}

// Run observes until the context ends.
//
// It returns the context's error and never a judgement's: a failed cycle is the
// hold exit-policy specifies (관측 실패 시 … 판정은 보류된다), and a loop that
// exited on one would remove the protection it exists to provide. What a
// repeated failure produces is the outage ladder, not a return.
func (o *ExitObserver) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		o.reportCycle(o.ObserveOnce(ctx))
		o.opts.lowerLimitBoard.cycleComplete(o.Interval())
		if err := o.clk.Sleep(ctx, o.Interval()); err != nil {
			return err
		}
	}
}

// reportCycle writes the line a failed cycle is owed (change a074).
//
// ExitCycle.Err's declaration has always said "It is reported and not returned
// by Run". Nothing reported it: this loop discarded the whole cycle, and it is
// registered in the runtime with no Health, so the supervisor's degradation
// ladder could not count cycle failures either. The failure that made this
// visible was a quarantine — the judgement transaction created one, returned its
// sentinel, and the creating cycle left no trace anywhere.
//
// A log line and not an alert. See obs.EventExitCycleFailed for why: a cycle
// failure has no single meaning, and grading it critical would let a transient
// ledger error stop a live account. The conditions that mean a position is
// actually unprotected raise their own critical events from where they happen.
//
// Successful cycles say nothing. One line every five seconds forever is not
// observability.
func (o *ExitObserver) reportCycle(cycle ExitCycle) {
	if cycle.Err == nil {
		return
	}
	o.logErr(obs.EventExitCycleFailed, cycle.Err,
		"the exit observation cycle did not complete; the loop retries on the next interval")
}

// ExitCycle is what one observation did, for tests and for the status surface.
type ExitCycle struct {
	// Deferred reports that the cycle yielded to fill detection.
	Deferred bool
	// Observed is how many symbols a price came back for.
	Observed int
	// Judged is how many positions were evaluated.
	Judged int
	// Proposed is how many proposals were armed and submitted.
	Proposed int
	// Opened is how many exit states were created this cycle.
	Opened int
	// Unmanaged is how many held positions the policy will not manage.
	Unmanaged int
	// Escalated reports that this cycle tightened the operating mode.
	Escalated bool
	// Unobserved 는 보유·exit 대상인데 이 주기에 판정에 닿지 못한 포지션 수임(a090). 시험·tracer 표면 — 생산 증거는
	// UnobservedLog 의 줄임(Run 은 성공 주기의 결과를 버림).
	Unobserved int
	// Err is the cycle's first failure, if any. It is reported and not returned
	// by Run: the loop holds rather than stops.
	Err error
}

// ObserveOnce runs one cycle. It is exported for the tests and for a tracer
// run, which drives the loop by hand rather than by clock.
func (o *ExitObserver) ObserveOnce(ctx context.Context) ExitCycle {
	// a218 D5 · 구현 리뷰 r1 P3-4: 눌림 기록은 맨 먼저 등록한 defer — 그래서 모든 return 경로에서 판정 · 제출 · settleUnobserved ·
	// 아래 두 defer(주문 줄 · 보호 경보) 뒤 맨 마지막에 돎. 입력은 아래 순회가 채움(판정에 들어간 포지션과 그 판정이 쓴 시세만).
	giveback := &givebackCycle{judged: map[string]observedQuote{}}
	defer o.recordGivebackMarks(ctx, giveback)
	// a129: 이 주기의 청산 주문 줄 쓰기 · 체결 따라가기는 모든 return 경로에서 판정 · 제출 뒤에 돎(원장 읽기만, 브로커 호출 0).
	defer o.endExitOrderCycle(ctx)
	var cycle ExitCycle
	o.protectionAlerts = nil
	defer o.flushStrategyProtectionAlerts(ctx)
	observation := cycleObservation{at: o.clk.Now().UTC()}
	giveback.at = observation.at

	if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {
		// Yield the whole cycle, and let the outage clock keep running. See the
		// file header: an unobserved position is unprotected whether the reason
		// was a failure or a choice.
		cycle.Deferred = true
		o.checkOutage(ctx, &cycle)
		return cycle
	}

	states, err := o.workingSet(ctx, &cycle)
	if err != nil {
		cycle.Err = err
		return cycle
	}
	giveback.states = states
	if len(states) == 0 {
		// a090: 보유·대상 표시가 있는데 전부 탈락했으면 그 주기도 미관측으로 셈 — 표시가 없으면 기록을 비움.
		o.settleUnobserved(ctx, &cycle)
		// Nothing is held, so there is nothing to observe and nothing to be
		// unprotected. The outage clock is reset rather than left running: an
		// account with no positions that has not read a price is not in an
		// outage, and escalating it would block entries for a condition that
		// only entering could clear.
		o.lastObserved = o.clk.Now()
		o.outageRaised = false
		return cycle
	}
	quotes, err := o.observe(ctx, symbolsOf(states), observation)
	if err != nil {
		cycle.Err = err
		o.checkOutage(ctx, &cycle)
		return cycle
	}
	o.lastObserved = o.clk.Now()
	o.outageRaised = false
	cycle.Observed = len(quotes)

	for _, state := range states {
		quote, ok := quotes[strings.ToUpper(strings.TrimSpace(state.position.Symbol))]
		if !ok {
			// A symbol the price read did not answer for is a symbol this cycle
			// did not observe. Hold it; the outage clock is per account and the
			// next cycle may answer.
			// a090: 무음으로 넘기지 않음 — 원인만 적고 판정은 순회 뒤(settleUnobserved).
			o.noteUnobservedCause(&cycle, state.position.ID, unobservedNoQuote)
			continue
		}
		// a222: 시장과 다른 알려진 통화 꼬리표에 오규모 방향 숫자가 붙은 시세는 판정하지 않음 — 그 주기는 원인과 함께 미관측(a090 집계).
		// 시장 · 진입가 · 고점을 함께 아는 첫 자리라 여기서 거름(observe 는 기호만 앎). 술어는 exit_quote_currency.go.
		currency := quoteCurrencyCheck(quote.Currency, state.position.Market, state.state.EntryPrice, state.state.HighWater, quote.Price)
		if currency == quoteCurrencyMisScaled {
			o.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteCurrencyMismatch)
			continue
		}
		if !o.quoteUsable(quote) {
			// A quote that expired while an earlier position was handled is not a
			// judgement. Keep its state untouched until the next one-batch cycle.
			o.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteExpired)
			continue
		}
		// a222: 꼬리표만 엇갈린 시세의 경고는 판정할 때만 — 임대 만료(위)로 거부된 시세에는 남기지 않음(r2 P2-2).
		o.noteQuoteCurrency(state, currency, quote.Currency)
		cycle.Judged++
		giveback.judged[state.position.ID] = quote
		o.noteJudged(&cycle, state)
		if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {
			cycle.Err = err
		}
	}
	// a221 D2: 치움 뒤 재판정은 모든 포지션의 첫 판 뒤 한 번 — reportSourceAge · settleUnobserved 앞(a090 · a163 순서, r1 P2-1).
	o.judgeAfterClear(ctx, states, quotes, observation, &cycle)
	// a222: 통화 경고 래치 정리 — a090 집계를 비우는 settleUnobserved 앞이어야 이번 주기 held 표시를 읽음.
	o.pruneQuoteCurrencyWarned(&cycle)
	// a163: 체결 나이 보고도 모든 판정 · 제출 뒤 한 번 — a090 집계를 비우는 settleUnobserved 앞이어야 판정된 포지션을 읽음.
	// 토글 판단 · 패닉 격리는 그 함수 안(exit_source_age.go) — 이 줄은 토글과 무관하게 무조건임.
	o.reportSourceAge(ctx, &cycle, states, quotes)
	// a090: 임계 판정 · 알림 · 강화는 모든 포지션 판정이 끝난 뒤 한 번 — 뒤 포지션의 손절 판정 앞에 서지 않음.
	o.settleUnobserved(ctx, &cycle)
	return cycle
}

// managed is one position and the exit state that governs it.
type managed struct {
	position           journal.Position
	state              journal.ExitState
	policyIdentity     exitpolicy.PolicyIdentity
	identityErr        error
	floorExpectedState *journal.ExitState
	// reJudge marks the one pass a superseded quarantine earns. The judgement
	// runs; the order side of it does not. See the suppression in record and
	// a084 개정 2 D9 for why a cancel that precedes a refusal is a protection loss.
	reJudge bool
	// reJudgeVersion is the quarantine row the retry will be spent on, stamped by
	// judge once a price is in hand. Stamping in workingSet spent it before the
	// price read, so a venue that did not answer for one symbol — a halt, a
	// suspension, a transport failure — burned the position's only re-judgement
	// with nothing judged and left its stop unevaluated until a human or a new
	// binary revision (개정 2, D8).
	reJudgeVersion int64
	// trailing 은 이 주기 a218 추적 하한이 판정 입력에 한 일임(a218_trailing_floor.go — 표 교체 방어 비교값 · D3 되돌림 값 · 울타리 소유).
	trailing trailingFloorMark
}

// workingSet reconciles the held positions with the exit states, opening the
// ones that are missing and alerting on the ones that cannot have one.
func (o *ExitObserver) workingSet(ctx context.Context, cycle *ExitCycle) ([]managed, error) {
	positions, err := o.opts.Journal.Positions(ctx, o.opts.AccountRef)
	if err != nil {
		return nil, err
	}
	stateResults, err := o.opts.Journal.OpenExitStateResults(ctx, o.opts.AccountRef)
	if err != nil {
		return nil, err
	}
	byPosition := make(map[string]journal.ExitStateResult, len(stateResults))
	for _, result := range stateResults {
		byPosition[result.State.PositionID] = result
	}

	var out, refused []managed
	for _, p := range positions {
		if p.State == journal.PositionClosed || isZeroQuantity(p.Quantity) {
			continue
		}
		if !p.ExitEligible() {
			// exit-policy: entry 결정이 없는 포지션은 exit 정책의 대상이 아니며
			// 발견 시 알림을 발송한다. There is no stop to build a baseline out
			// of and no risk to measure R against, so the honest answer is to
			// name it rather than to invent one.
			cycle.Unmanaged++
			o.alertUnmanaged(ctx, p)
			continue
		}
		// a090: exit 대상이 확정된 첫 자리 — 여기서 표시해야 아래 탈락(B8 · B12 · B14 · B21)이 전부 미관측으로 세어짐.
		o.markHeld(cycle, p)
		result, ok := byPosition[p.ID]
		state := result.State
		var protection journal.StrategyProtection
		if !p.Adopted() {
			var campaign string
			protection, campaign, err = o.opts.Journal.StrategyProtectionForPosition(ctx, p)
			if err == nil && !protection.Legacy && ok && result.Corruption == nil && !strategyProtectionMatchesExit(protection, p, state) {
				err = errors.New("strategy protection: existing exit differs from admitted snapshot")
			}
			if err != nil {
				cause := err
				blockFailed := campaign == ""
				if campaign != "" {
					if latchErr := o.opts.Journal.ReconcileStrategyProtection(ctx, campaign, p); latchErr != nil {
						blockFailed = true
						cause = fmt.Errorf("%v; entry block failed: %w", cause, latchErr)
					}
				}
				if cycle.Err == nil {
					cycle.Err = cause
				}
				o.queueStrategyProtectionAlert(p, cause, ok, blockFailed)
				if !ok && protection.Policy == nil {
					continue
				}
			}
		}
		reJudging := false
		reJudgeVersion := int64(0)
		if !ok {
			opened, err := o.openState(ctx, p, protection)
			if err != nil {
				if cycle.Err == nil {
					cycle.Err = err
				}
				continue
			}
			if opened.PositionID == "" {
				// a090: 완료된 정책은 미관측 계수 범위 밖 — 위 표시를 해제함(관측 실패가 아니라 정책 수명).
				o.unmarkHeld(cycle, p.ID)
				// The state exists and is completed: the position closed and
				// reopened is a new instance, and a completed policy judges
				// nothing further.
				continue
			}
			cycle.Opened++
			state = opened
		}
		if result.Corruption != nil {
			q, qerr := o.opts.Journal.QuarantineExitSnapshot(ctx, p.ID, p.InstanceSeq,
				"stored_snapshot_corrupt", result.Corruption.Error())
			if qerr != nil {
				if cycle.Err == nil {
					cycle.Err = qerr
				}
				continue
			}
			refused = append(refused, managed{position: p, state: state,
				identityErr: fmt.Errorf("%w (quarantine version %d)", result.Corruption, q.Version)})
			o.announceQuarantine(ctx, p, q)
			continue
		}
		if q, active, qerr := o.opts.Journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); qerr != nil {
			if cycle.Err == nil {
				cycle.Err = qerr
			}
			continue
		} else if active && !q.NeedsReJudgement() {
			refused = append(refused, managed{position: p, state: state,
				identityErr: fmt.Errorf("%w (version %d): %s", journal.ErrExitSnapshotQuarantined, q.Version, q.Reason)})
			continue
		} else if active {
			// The selector that wrote this quarantine is older than the one running
			// now, so the comparison it refused may reach a different answer — and
			// until it is allowed to run, this position is not judged at all, its stop
			// included.
			//
			// Two things make letting it through safe, and both are code, not comment:
			// the retry is spent once a price is in hand rather than wherever the
			// judgement happens to land (D8), and the pass never cancels a working
			// order before the transaction that may still refuse it (D9). It does
			// still arm: a rung promotion is submitted only after the judgement
			// commits, so a refusal cannot have placed anything.
			reJudging = true
			reJudgeVersion = q.Version
			o.log(obs.EventExitSnapshotQuarantined, false,
				obs.FieldSymbol, p.Symbol,
				"position_id", p.ID,
				"quarantine_version", q.Version,
				"selector_revision", q.SelectorRevision,
				"current_selector_revision", exitpolicy.RecoverySelectorRevision,
				obs.FieldDetail, "the recovery selector has changed since this quarantine was written; "+
					"the generation is being re-judged once")
		}
		identity, identityErr := managedPolicyIdentity(state, p.Adopted())
		if identityErr != nil {
			q, qerr := o.opts.Journal.QuarantineExitSnapshot(ctx, p.ID, p.InstanceSeq,
				"legacy_policy_identity_unknown", identityErr.Error())
			if qerr != nil {
				if cycle.Err == nil {
					cycle.Err = qerr
				}
				continue
			}
			refused = append(refused, managed{position: p, state: state,
				identityErr: fmt.Errorf("%w (quarantine version %d)", identityErr, q.Version)})
			o.announceQuarantine(ctx, p, q)
			continue
		}
		// Evaluate the admitted stop as a floor without changing the historical
		// entry, initial R, policy, or pending order. The normal snapshot and
		// recovery transaction remains responsible for any durable transition.
		// a221 D3-i: 치움 뒤 다시 읽기와 같은 유도 하나(exit_after_clear.go).
		state, floorExpectedState := admittedFloorOverlay(p, state, protection)
		out = append(out, managed{
			position: p, state: state, policyIdentity: identity, identityErr: identityErr,
			floorExpectedState: floorExpectedState,
			reJudge:            reJudging, reJudgeVersion: reJudgeVersion,
		})
	}
	// Quarantined rows come last. alertRefused may synchronously retry a
	// publisher, so every valid position—including an emergency breach—is
	// recorded/armed/submitted before alert delivery can wait.
	return append(out, refused...), nil
}

func managedPolicyIdentity(state journal.ExitState, adopted bool) (exitpolicy.PolicyIdentity, error) {
	identity := state.PolicyIdentity
	if strings.TrimSpace(identity.ID) != "" || strings.TrimSpace(identity.Version) != "" ||
		strings.TrimSpace(identity.Digest) != "" {
		if err := identity.Validate(); err != nil {
			return exitpolicy.PolicyIdentity{}, err
		}
		return identity, nil
	}
	if state.PolicyKind == journal.ExitPolicyLadder {
		return exitpolicy.LegacyLadderPolicyIdentity(state.PolicyID, adopted)
	}
	return exitpolicy.LegacyRatchetPolicyIdentity()
}

// openState creates the protection state of a position that has just started
// being held.
//
// # Two sources, branched on the record and not on a fallback
//
// exit-policy requires the opening path to accept both (SHALL): an engine-entered
// position's t0 comes from its entry decision, an adopted one's from its adoption
// record. The branch is on which record the projection says justifies the
// position, because for an adopted position the decision lookup is not a lookup
// that fails — there is nothing to look up, and a path that tried and fell back
// would turn "the ledger is broken" and "this position was adopted" into the same
// code path.
//
// For the engine-entered arm the frozen pair is the *entry decision's* limit and
// stop, not the fill's average. Both are known at t0, both are what the Guardian
// chain sized and judged against, and their difference is therefore the initial
// risk the whole R scale is expressed in. The average fill price moves while the
// entry is still filling; freezing a denominator that moves would make the same
// price mean two different R values over the life of one position.
//
// For the adopted arm the pair is the observation the adoption was judged on and
// the synthetic stop derived from it (design A2's manage-forward t0). The cost
// basis is in neither: anchoring on it would put every long-held winner outside
// its own band on the first observation.
func (o *ExitObserver) openState(ctx context.Context, p journal.Position, protection journal.StrategyProtection) (journal.ExitState, error) {
	if p.Adopted() {
		return o.openAdoptedState(ctx, p)
	}
	decision, err := o.opts.Journal.LookupDecision(ctx, p.EntryDecisionID)
	if err != nil {
		return journal.ExitState{}, fmt.Errorf(
			"engine: reading the entry decision of position %s: %w", p.ID, err)
	}
	preimage, err := journal.ParsePreimage(decision.PreimageKind, decision.RiskPreimage)
	if err != nil {
		return journal.ExitState{}, fmt.Errorf(
			"engine: reading the entry decision of position %s: %w", p.ID, err)
	}
	entry, ok := preimage.(journal.RiskIntent)
	if !ok {
		return journal.ExitState{}, fmt.Errorf(
			"engine: the entry decision of position %s is a %s and carries no stop price",
			p.ID, decision.PreimageKind)
	}

	kind, policyID := journal.ExitPolicyRatchet, ""
	identity := exitpolicy.PolicyIdentity{}
	if protection.Policy != nil {
		kind, policyID, identity = protection.Policy.Kind, protection.Policy.PolicyID, protection.Policy.Identity
		entry = protection.Risk
	} else if o.opts.CommonPolicy != "" {
		kind, policyID = journal.ExitPolicyLadder, o.opts.CommonPolicy
	}
	state, err := o.opts.Journal.OpenExitState(ctx, journal.ExitStateSeed{
		PositionID: p.ID, PolicyKind: kind, PolicyID: policyID, PolicyIdentity: identity,
		EntryPrice: entry.EntryPrice, InitialStop: entry.StopPrice,
	})
	switch {
	case errors.Is(err, journal.ErrExitStateExists):
		// It exists but was not in the open set, so it is completed.
		return journal.ExitState{}, nil
	case err != nil:
		return journal.ExitState{}, fmt.Errorf("engine: opening the exit state of %s: %w", p.ID, err)
	}
	o.log(obs.EventEngineStarted, false,
		obs.FieldSymbol, p.Symbol,
		"position_id", p.ID,
		"baseline", state.Baseline,
		"initial_risk", state.InitialRisk,
		obs.FieldDetail, "the exit policy is now managing this position")
	return state, nil
}

// openAdoptedState is the adopted arm. It reads no decision, because there is
// none: the adoption record is the whole justification and the journal seeds the
// row from it in one transaction.
//
// A crash between the adoption commit and this call leaves a position with an
// adoption and no exit state. That is precisely the state this arm recovers
// from — the next cycle finds the position eligible, finds no open state, and
// completes the opening from the record already on disk (exit-policy: 편입 기록
// 영속 후 크래시). Nothing is re-observed and nothing is re-adopted.
func (o *ExitObserver) openAdoptedState(ctx context.Context, p journal.Position) (journal.ExitState, error) {
	state, err := o.opts.Journal.OpenAdoptedExitState(ctx, p.ID)
	switch {
	case errors.Is(err, journal.ErrExitStateExists):
		// It exists but was not in the open set, so it is completed.
		return journal.ExitState{}, nil
	case err != nil:
		return journal.ExitState{}, fmt.Errorf(
			"engine: opening the exit state of adopted position %s: %w", p.ID, err)
	}
	o.log(obs.EventEngineStarted, false,
		obs.FieldSymbol, p.Symbol,
		"position_id", p.ID,
		"adoption_id", p.AdoptionID,
		"baseline", state.Baseline,
		"initial_risk", state.InitialRisk,
		obs.FieldDetail, "the exit policy is now managing this adopted position")
	return state, nil
}

type observedQuote struct {
	Price       string
	FetchedAt   time.Time
	Source      string
	leaseAnchor time.Time
	// SourceTimestamp 는 브로커 데이터 시각 원문을 보고 경로까지 실어 나름(a163). 판정 · identity · 원장 시각은 읽지 않음 —
	// 그 셋은 FetchedAt 임(design D2). 금지 census(a163_judgement_pin_test.go)가 읽는 자리를 셈.
	SourceTimestamp string
	// Currency 는 브로커 시세의 통화 꼬리표 원문임(a222 D3). ObserveOnce 의 통화 대조(exit_quote_currency.go)만 읽음 — 판정 · identity · 원장은 안 읽음.
	Currency string
}

type cycleObservation struct {
	at       time.Time
	sequence uint64
}

// observe performs the one price read of the cycle.
func (o *ExitObserver) observe(ctx context.Context, symbols []string, observation cycleObservation) (map[string]observedQuote, error) {
	var quotes []domain.Quote
	var out map[string]observedQuote
	needsFallback := false
	err := o.opts.Retrier.Query(accountbudget.WithPriority(ctx, accountbudget.Critical), execgw.QueryPrice, func(ctx context.Context) error {
		var qerr error
		quotes, qerr = o.opts.Prices.Prices(ctx, symbols)
		if qerr != nil {
			return qerr
		}
		// Keep this process-local anchor separate from the persisted UTC evidence
		// time. clock.LeaseAnchor preserves the system clock's monotonic reading,
		// while injected clocks deterministically use their Now/Since pair.
		leaseAnchor := clock.LeaseAnchor(o.clk)
		validatedAt := leaseAnchor.UTC()
		wanted := make(map[string]struct{}, len(symbols))
		for _, symbol := range symbols {
			wanted[strings.ToUpper(strings.TrimSpace(symbol))] = struct{}{}
		}
		next := make(map[string]observedQuote, len(quotes))
		for _, q := range quotes {
			symbol := strings.ToUpper(strings.TrimSpace(q.Symbol))
			if _, needed := wanted[symbol]; !needed || q.Last <= 0 || math.IsNaN(q.Last) || math.IsInf(q.Last, 0) {
				continue
			}
			effectiveAt, source := q.FetchedAt.UTC(), "quote_fetched_at"
			if q.FetchedAt.IsZero() {
				effectiveAt, source = validatedAt, ""
				needsFallback = true
			} else if effectiveAt.After(validatedAt) ||
				validatedAt.Sub(effectiveAt) > execgw.QueryPriceEvidenceDuration {
				continue
			}
			next[symbol] = observedQuote{Price: decimalOf(q.Last), FetchedAt: effectiveAt,
				Source: source, leaseAnchor: leaseAnchor, SourceTimestamp: q.SourceTimestamp, Currency: q.Currency}
		}
		if len(next) == 0 {
			return execgw.NewEvidenceInvalidError(fmt.Sprintf("no valid quote evidence for %d managed symbol(s)", len(symbols)))
		}
		out = next
		return nil
	})
	if err != nil {
		return nil, err
	}
	if needsFallback {
		// Official fetched-at evidence never pays for this scan. Only a successful
		// managed quote that actually needs the cycle fallback recovers the durable
		// maximum, and it does so after the one broker read so a local journal error
		// cannot make Retrier repeat that read.
		maximum, err := o.opts.Journal.MaxExitObservationCycle(ctx, o.opts.AccountRef)
		if err != nil {
			return nil, err
		}
		for {
			current := o.observationSequence.Load()
			if current >= maximum || o.observationSequence.CompareAndSwap(current, maximum) {
				break
			}
		}
		sequence := o.observationSequence.Add(1)
		source := "cycle:" + strconv.FormatUint(sequence, 10)
		for symbol, quote := range out {
			if quote.Source != "" {
				continue
			}
			quote.Source = source
			out[symbol] = quote
		}
	}
	return out, nil
}

// checkOutage runs the escalation ladder's second rung.
func (o *ExitObserver) checkOutage(ctx context.Context, cycle *ExitCycle) {
	since := o.lastObserved
	if since.IsZero() {
		since = o.startedAt
	}
	if o.clk.Now().Sub(since) < o.outageAfter() {
		return
	}
	if o.outageRaised {
		return
	}
	o.outageRaised = true

	o.alert(ctx, obs.Event{
		Type:  obs.EventExitObservationOutage,
		Key:   string(obs.EventExitObservationOutage) + "|" + o.opts.AccountRef,
		Title: "청산 관측이 " + o.clk.Now().Sub(since).Round(time.Second).String() + " 동안 끊겼다",
		Body: since.UTC().Format(time.RFC3339) + " 이후 보유 종목의 가격이 한 번도 관측되지 않았다. " +
			"브로커에 상주하는 손절이 없는 상태에서 관측되지 않는 포지션은 보호되지 않는 포지션이므로, " +
			"관측이 복구되고 운영자가 모드를 완화할 때까지 신규 진입을 차단한다.",
		Fields: map[string]any{
			obs.FieldAccount: o.opts.AccountRef,
			"outage_seconds": int(o.clk.Now().Sub(since).Seconds()),
		},
	})

	if o.opts.Escalate == nil || strings.TrimSpace(o.opts.AccountRef) == "" {
		return
	}
	_, changed, err := o.opts.Escalate.EscalateOperatingMode(ctx, o.opts.AccountRef,
		journal.ModeTriggerExitObservationOutage, o.opts.Announcer)
	if err != nil {
		if !errors.Is(err, journal.ErrModeAnnouncementFailed) {
			o.logErr(obs.EventOperatingMode, err,
				"the exit observation outage did not reach the operating mode, so a restart would lift the block")
			return
		}
		// 전이는 커밋됐고 통지 기록만 실패함(a092 보이스 B #7) — 강화된 것으로 셈. 기록 입구가 이미 전달 실패 사유로 잠갔음.
		o.logErr(obs.EventOperatingMode, err,
			"the exit observation outage tightened the operating mode, but its notice could not be recorded")
	}
	cycle.Escalated = changed
}

// judge evaluates one position and acts on what the evaluation asked for.
func (o *ExitObserver) judge(ctx context.Context, m managed, quote observedQuote,
	observation cycleObservation, cycle *ExitCycle) error {
	if !o.quoteUsable(quote) {
		return nil
	}
	// 무장된 발의가 왜 풀리지 않는지(park · 종결 증거 대기)를 판정 진입에서 알림 — 원장 읽기와 기록만, 평가 · 억제 ·
	// 청소의 순서와 결과는 바꾸지 않음(a094 D−4.4 · D−9.3). 억제 · 조기 반환보다 앞이어야 손절 자신의 발의에도 닿음.
	// 입증된 비수용 발의를 여기서 풀었으면 이 주기의 판정은 건너뜀 — m.state 는 해제 전 사본이라 그대로 평가하면 되돌린
	// rung 을 옛 값으로 다시 씀(다음 관측이 새 상태로 판정).
	if o.noteHeldProposal(ctx, m) {
		return nil
	}
	if m.identityErr != nil {
		o.alertRefused(ctx, m, m.identityErr)
		return nil
	}
	if m.reJudge {
		// Spend the retry here, with a price in hand, rather than in workingSet.
		// workingSet runs before the price read, so stamping there handed the
		// position's one re-judgement to any cycle that could not quote it — a
		// halted symbol, a suspended one, a transport failure — and the row came
		// back stamped with nothing judged, refused on every cycle afterwards with
		// its stop unevaluated (개정 2, D8).
		//
		// A failure to stamp leaves the quarantine standing and NeedsReJudgement
		// true, so the next cycle tries again: fail-closed and self-healing.
		if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,
			m.position.ID, m.position.InstanceSeq, m.reJudgeVersion); err != nil {
			return err
		}
	}
	// a218 D4(토글 무관): 저장 손절선이 이미 깨진 주기는 a150 admitted floor 없이 판정 — 같은 주기에 손절을 무장함.
	m = dropBreachedAdmittedFloor(m, quote)
	breakEven, err := o.breakEven(m)
	if err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	// a218 D1 · a219 D1: KR · US 추적 하한 — 본전이 계산된 뒤에만(US 무장은 그 본전 × 1.007 도 요구), 토글 거짓 · 재판정 주기면 무동작.
	m = o.raiseTrailingFloor(m, quote, breakEven)

	switch m.state.PolicyKind {
	case journal.ExitPolicyLadder:
		return o.judgeLadder(ctx, m, quote, observation, breakEven, cycle)
	default:
		return o.judgeRatchet(ctx, m, quote, observation, breakEven, cycle)
	}
}

// breakEven 은 포지션의 비용 포함 본전 매도가임(BREAKEVEN 단계 후보 · 추적 하한 · US 무장 여유의 입력).
//
// 동결된 진입가와 수량 1 로 매김(a223 D1) — Guardian · 순 RR · 진입 관측과 같은 정의. 비용이 전부 금액 비례라
// 본전 식에서 수량이 약분되므로 현재 수량을 넣으면 float 잡음만 남고, 그 잡음이 추가 매수 · 수동 매도 때 끝자리를
// 흔들어 RATCHET 복구 선택이 격리했음(a220 issues I1). 비례 전제는 costs 의 a223 시험이 고정함.
// 수량 검사는 「보유가 있는가」 확인으로만 남김(생산 경로에서는 workingSet 이 먼저 거름).
// §0.3 무관: 이 값은 보호선을 올릴 뿐 청산을 막지 않음(단 배포 · 롤백 순간 S1 모양은 격리 — 배포 전제 Q2 = 0).
func (o *ExitObserver) breakEven(m managed) (string, error) {
	market, err := clock.ParseMarket(m.position.Market)
	if err != nil {
		return "", err
	}
	quantity := strings.TrimSpace(m.position.Quantity)
	if quantity == "" || isZeroQuantity(quantity) {
		return "", fmt.Errorf("position %s holds no quantity to price a break-even against", m.position.ID)
	}
	return o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, "1", market)
}

func (o *ExitObserver) judgeRatchet(ctx context.Context, m managed, quote observedQuote,
	observation cycleObservation, breakEven string, cycle *ExitCycle) error {
	activeIdentity, err := exitpolicy.RatchetPolicyIdentity(o.ratchet)
	if err != nil || !samePolicyIdentity(m.policyIdentity, activeIdentity) {
		if err == nil {
			err = fmt.Errorf("%w: position %s preserves %s@%s/%s, active ratchet is %s@%s/%s",
				exitpolicy.ErrPolicyIdentityConflict, m.position.ID,
				m.policyIdentity.ID, m.policyIdentity.Version, m.policyIdentity.Digest,
				activeIdentity.ID, activeIdentity.Version, activeIdentity.Digest)
		}
		o.alertRefused(ctx, m, err)
		return nil
	}
	snapshotContext, err := o.snapshotContext(m, quote, observation)
	if err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	evaluation := exitpolicy.RatchetSnapshotInput{
		Context: snapshotContext,
		Input: exitpolicy.RatchetInput{
			Entry:           m.state.EntryPrice,
			InitialStop:     m.state.InitialStop,
			ObservedPrice:   quote.Price,
			HighWater:       m.state.HighWater,
			Baseline:        m.state.Baseline,
			RealBreakeven:   breakEven,
			TakenRatioTotal: m.state.TakenRatioTotal,
			Level:           exitpolicy.Level(m.state.RatchetLevel),
			PendingAction:   exitpolicy.Action(m.state.PendingAction),
			Config:          &o.ratchet,
		},
	}
	snapshot, err := exitpolicy.EvaluateRatchetSnapshot(evaluation)
	if err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	// a218 D3: 하한을 넣은 평가가 발의를 내거나 복구 선택이 거부하면 a218 이 바꾼 것만 되돌려 같은 관측가로 처음부터 다시 판정함
	// (평가 입력 · 복구 정책 모두 되돌린 m 으로 새로 만듦 — 되돌린 m 에는 a218 표지가 없어 재귀는 한 번뿐).
	if o.trailingFloorMustYield(m, snapshot) {
		return o.judgeRatchet(ctx, m.withoutTrailingFloor(), quote, observation, breakEven, cycle)
	}
	o.clearRefused(m.position.ID)

	snapshot = snapshot.ChangedFromState(m.state.HighWater, m.state.Baseline,
		exitpolicy.Level(m.state.RatchetLevel), exitpolicy.NoRung)
	if !o.quoteUsable(quote) {
		return nil
	}
	if !o.requiresFullJudgement(m, snapshot) {
		return o.refreshObservation(ctx, m, snapshot, exitpolicy.NewRatchetRecoveryPolicy(evaluation), quote)
	}

	return o.record(ctx, m, snapshot,
		exitpolicy.NewRatchetRecoveryPolicy(evaluation),
		quote, observation, cycle)
}

func (o *ExitObserver) judgeLadder(ctx context.Context, m managed, quote observedQuote,
	observation cycleObservation, breakEven string, cycle *ExitCycle) error {
	ladder, err := o.ladderFor(m)
	if err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	if err := o.checkLadderPolicyStillFits(m, ladder); err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	snapshotContext, err := o.snapshotContext(m, quote, observation)
	if err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	pendingRung := exitpolicy.NoRung
	if m.state.PendingLevel != "" {
		if idx, err := exitpolicy.RungIndex(m.state.PendingLevel); err == nil {
			pendingRung = idx
		}
	}
	evaluation := exitpolicy.LadderSnapshotInput{
		Context: snapshotContext,
		Input: exitpolicy.LadderInput{
			EntryPrice:    m.state.EntryPrice,
			InitialStop:   m.state.InitialStop,
			ObservedPrice: quote.Price,
			HighWater:     m.state.HighWater,
			Baseline:      m.state.Baseline,
			State: exitpolicy.LadderState{
				// The journal snapshot selects the immutable registry policy above,
				// so the evaluator's identity check catches a mismatched state/table.
				PolicyID:        m.policyIdentity.ID,
				PolicyVersion:   m.policyIdentity.Version,
				PolicyDigest:    m.policyIdentity.Digest,
				ActivatedRung:   m.state.ActiveRung,
				TakenRatioTotal: m.state.TakenRatioTotal,
				Completed:       m.state.Completed,
				PendingAction:   exitpolicy.Action(m.state.PendingAction),
				PendingRung:     pendingRung,
			},
			Policy: ladder,
		},
	}
	snapshot, err := exitpolicy.EvaluateLadderSnapshot(evaluation)
	if err != nil {
		o.alertRefused(ctx, m, err)
		return nil
	}
	// a218 D3: judgeRatchet 과 같음 — 하한은 발의 없고 복구 선택이 받는 주기에만 커밋.
	if o.trailingFloorMustYield(m, snapshot) {
		return o.judgeLadder(ctx, m.withoutTrailingFloor(), quote, observation, breakEven, cycle)
	}
	o.clearRefused(m.position.ID)

	snapshot = snapshot.ChangedFromState(m.state.HighWater, m.state.Baseline,
		exitpolicy.Level(m.state.RatchetLevel), m.state.ActiveRung)
	// !Changed skips a judgement that would move nothing. A re-judgement is the
	// exception the condition does not know about: what changed is the selector,
	// not the line, and the retry has already been spent by letting the position
	// through (D8). Returning here would burn that retry without judging anything
	// and leave the quarantine standing forever (a084 개정 2, D8).
	if !o.quoteUsable(quote) {
		return nil
	}
	if !o.requiresFullJudgement(m, snapshot) {
		return o.refreshObservation(ctx, m, snapshot, exitpolicy.NewLadderRecoveryPolicy(evaluation), quote)
	}
	return o.record(ctx, m, snapshot, exitpolicy.NewLadderRecoveryPolicy(evaluation),
		quote, observation, cycle)
}

// requiresFullJudgement keeps the complete event/proposal transaction for any
// lifecycle or operational semantic movement. Only an evaluated exact flat line
// may use the no-event observation heartbeat path.
func (o *ExitObserver) requiresFullJudgement(m managed, snapshot exitpolicy.ExitLineSnapshot) bool {
	if m.reJudge || m.state.SnapshotStatus != journal.SnapshotStatusEvaluated || m.state.Snapshot.Snapshot == nil {
		return true
	}
	return snapshot.Changed || !journal.SameExitOperationalLine(m.state.Snapshot.Snapshot.Line, snapshot)
}

func (o *ExitObserver) refreshObservation(ctx context.Context, m managed, snapshot exitpolicy.ExitLineSnapshot,
	recovery exitpolicy.RecoveryPolicyDefinition, quote observedQuote,
) error {
	if !o.quoteUsable(quote) {
		return nil
	}
	err := o.opts.Journal.RefreshExitObservation(ctx, journal.ExitObservationRefresh{
		PositionID: m.position.ID, LifecycleGeneration: m.state.LifecycleGeneration,
		Snapshot: snapshot, RecoveryPolicy: recovery, ObservationSource: quote.Source, ObservedAt: quote.FetchedAt,
		Provenance: journal.ExitDecisionProvenance{ObservationID: snapshot.ObservationID,
			SnapshotID: snapshot.SnapshotID, DecisionID: snapshot.DecisionID, Policy: snapshot.Policy},
	})
	if errors.Is(err, journal.ErrExitObservationConflict) || errors.Is(err, journal.ErrExitObservationStale) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("engine: refreshing exit observation of %s: %w", m.position.ID, err)
	}
	return nil
}

func (o *ExitObserver) quoteUsable(quote observedQuote) bool {
	// The wall check refuses evidence that is not yet valid after a wall-clock
	// rollback. The elapsed check refuses a rollback from extending a quote's
	// local use lease. Both comparisons intentionally keep the exact boundary.
	now := o.clk.Now()
	if now.UTC().Before(quote.FetchedAt) {
		return false
	}
	return clock.LeaseElapsed(o.clk, quote.leaseAnchor) <= execgw.QueryPriceEvidenceDuration
}

func (o *ExitObserver) snapshotContext(m managed, quote observedQuote,
	fallback cycleObservation) (exitpolicy.SnapshotContext, error) {
	observationID, err := stableObservationID(o.opts.AccountRef, m, quote, fallback)
	if err != nil {
		return exitpolicy.SnapshotContext{}, err
	}
	return exitpolicy.SnapshotContext{
		PositionID: m.position.ID, PositionGeneration: m.position.InstanceSeq,
		ObservationID: observationID, RemainingQuantity: m.position.Quantity,
	}, nil
}

func stableObservationID(accountRef string, m managed, quote observedQuote,
	fallback cycleObservation) (string, error) {
	price, err := riskcalc.CanonicalDecimal(quote.Price)
	if err != nil {
		return "", err
	}
	stampKind, stamp, sequence := "fetched_at", quote.FetchedAt.UTC().Format(time.RFC3339Nano), ""
	if strings.HasPrefix(quote.Source, "cycle:") || quote.FetchedAt.IsZero() {
		stampKind, stamp = "cycle", fallback.at.UTC().Format(time.RFC3339Nano)
		sequence = strings.TrimPrefix(quote.Source, "cycle:")
		if sequence == "" {
			sequence = strconv.FormatUint(fallback.sequence, 10)
		}
	}
	h := sha256.New()
	for _, field := range []string{
		strings.TrimSpace(accountRef), strings.ToLower(strings.TrimSpace(m.position.Market)),
		strings.ToUpper(strings.TrimSpace(m.position.Symbol)), strings.TrimSpace(m.position.ID),
		strconv.FormatInt(m.position.InstanceSeq, 10), stampKind, stamp, sequence, price,
	} {
		_, _ = fmt.Fprintf(h, "%d:", len(field))
		_, _ = h.Write([]byte(field))
	}
	return "obs_" + fmt.Sprintf("%x", h.Sum(nil)), nil
}

func samePolicyIdentity(a, b exitpolicy.PolicyIdentity) bool {
	return strings.TrimSpace(a.ID) == strings.TrimSpace(b.ID) &&
		strings.TrimSpace(a.Version) == strings.TrimSpace(b.Version) &&
		strings.TrimSpace(a.Digest) == strings.TrimSpace(b.Digest)
}

// checkLadderPolicyStillFits is defence in depth after policy-ID resolution: an
// active rung must still exist and its lock must be no stronger than the
// monotone baseline the row already holds.
func (o *ExitObserver) checkLadderPolicyStillFits(m managed, ladder exitpolicy.LadderPolicy) error {
	rung := m.state.ActiveRung
	if rung < 0 {
		return nil
	}
	if rung >= len(ladder.Rungs) {
		return fmt.Errorf(
			"position %s stands on rung %d and the configured table has %d; the rung table was replaced "+
				"under a live position and its stored index no longer names the same rung",
			m.position.ID, rung, len(ladder.Rungs))
	}
	lock, err := exitpolicy.LockPrice(m.state.EntryPrice, ladder.Rungs[rung].StopPct)
	if err != nil {
		return err
	}
	// a218 D2: 비교값은 a218 하한 전 값(a150 이 올렸으면 그 값) — 하한이 표 교체를 가리지 않게.
	cmp, err := riskcalc.CompareDecimal(lock, m.ladderFitBaseline())
	if err != nil {
		return err
	}
	if cmp > 0 {
		return fmt.Errorf(
			"position %s stands on rung %d, whose configured lock %s is above the baseline %s it should "+
				"already have set; the rung table was replaced under a live position",
			m.position.ID, rung, lock, m.ladderFitBaseline())
	}
	return nil
}

func (o *ExitObserver) ladderFor(m managed) (exitpolicy.LadderPolicy, error) {
	id := strings.TrimSpace(m.state.PolicyID)
	if id == "" || id == "default_v1" {
		if o.ladder.PolicyID != "default_v1" {
			return exitpolicy.LadderPolicy{}, fmt.Errorf(
				"position %s has legacy policy default_v1 but the injected test policy is %s",
				m.position.ID, o.ladder.PolicyID)
		}
		return o.ladder, nil
	}
	policy, err := exitpolicy.CommonLadderForPosition(id, m.position.Adopted())
	if err != nil {
		return exitpolicy.LadderPolicy{}, fmt.Errorf("position %s: %w", m.position.ID, err)
	}
	return policy, nil
}

// record persists the judgement and, when it proposed something, submits it.
//
// The ordering is the crash contract (apply_hook.go): the judgement transaction
// arms the proposal, then the intent is minted, attached and submitted. Reversed
// — submit first, record after — a crash in between leaves an order the ledger
// cannot explain and the next observation proposes the same level again.
func (o *ExitObserver) record(ctx context.Context, m managed, snapshot exitpolicy.ExitLineSnapshot,
	recoveryPolicy exitpolicy.RecoveryPolicyDefinition, quote observedQuote,
	observation cycleObservation, cycle *ExitCycle) error {
	if !o.quoteUsable(quote) {
		return nil
	}
	proposal := snapshot.ExecutableProposal()
	quantity := snapshot.ProjectedQuantity
	orderable := snapshot.Orderable && !proposal.Zero()
	judgement := journal.ExitJudgement{
		ExpectedFloorState:    m.floorExpectedState,
		ExpectedFloorQuantity: m.position.Quantity,
		Snapshot:              snapshot, RecoveryPolicy: recoveryPolicy,
		ReJudgingVersion: reJudgingVersion(m),
		PositionID:       m.position.ID, LifecycleGeneration: m.state.LifecycleGeneration,
		// a217 M2 · G1: 읽은 lifecycle version 을 늘 실음(행 없음 = 0) — 그 사이 정책 명령이 커밋되면 기록 tx 가 거부함.
		LifecycleVersion: &m.state.LifecycleVersion,
		ObservedPrice:    snapshot.ObservedPrice,
		HighWater:        snapshot.HighWater, Baseline: snapshot.CurrentProtection,
		RatchetLevel: string(snapshot.RatchetLevel), ActiveRung: snapshot.ActiveRung,
		Provenance: journal.ExitDecisionProvenance{
			ObservationID: snapshot.ObservationID, SnapshotID: snapshot.SnapshotID,
			DecisionID: snapshot.DecisionID, Policy: snapshot.Policy,
		},
	}
	judgement.ObservationSource, judgement.ObservedAt = quote.Source, quote.FetchedAt
	if judgement.ObservationSource == "" {
		if quote.FetchedAt.IsZero() {
			judgement.ObservationSource, judgement.ObservedAt = "cycle:"+strconv.FormatUint(observation.sequence, 10), observation.at
		} else {
			judgement.ObservationSource = "quote_fetched_at"
		}
	}

	// Clearing the symbol comes *before* the arming, not after it, and the reason
	// is that one of the two things it clears is an arming.
	//
	//   - The working entry buy is the E31 succession (issues.md, task 6.1): a
	//     liquidation submitted while a buy is still working can be answered by
	//     an entry fill during the close, which the projection refuses as a
	//     forbidden transition and turns into a RECONCILE.
	//   - The outstanding take-profit is what CancelPendingFirst names. Two
	//     working sells on one position can oversell it, and the arming refuses
	//     a second proposal while the first is outstanding — so the first has to
	//     be resolved, and it can only be resolved once its order is off the book.
	//
	// A clear that does not complete does not stop the judgement: the watermark
	// and the baseline still advance, and only the proposal is withheld. §0.3 is
	// why the withholding is noticed rather than silent — noteDelay is what turns
	// a delayed liquidation into an alert once it passes its bound.
	afterClear := false // a221 D2: 첫 판 재확인이 치움을 확인함 — 보류 기록 커밋 뒤에만 표시
	if orderable && m.floorExpectedState != nil {
		// Commit the admitted floor before touching any outstanding order. A fresh
		// observation retries the protective proposal after this transaction.
		orderable = false
		judgement.ArmSuppressedReason = journal.ArmSuppressedFloorReconciliation
	} else if orderable && (snapshot.CancelPendingFirst || isFullExit(proposal)) {
		if m.reJudge && !isProtective(proposal) {
			// The one pass a superseded quarantine earns, and the only pass where the
			// judgement below can still refuse. clearTheSymbol sends real cancels to
			// the broker before RecordExitJudgementResult runs the recovery selection,
			// so cancel-then-refuse would leave the position with no working order,
			// still quarantined and still unjudged.
			//
			// The rule is asymmetric on purpose: a re-judgement withholds profit
			// taking, never protection. Withholding is not free — the next cycle finds
			// the line unchanged and returns before proposing anything, so a withheld
			// rung waits for the next one — which is exactly why a stop is excluded
			// below rather than delayed and alarmed. What is withheld here is an
			// upside order whose loss costs nothing but upside.
			//
			// No noteDelay here, unlike the uncleared-working-order branch below.
			// That clock measures a delayed *liquidation*, and by construction this
			// branch never holds one: isProtective takes stops out of it. Starting
			// that timer for a withheld take-profit would leave it running — this
			// branch has no clearDelay — so a genuine clear failure days later would
			// alarm immediately with an elapsed time of days.
			orderable = false
			judgement.ArmSuppressedReason = journal.ArmSuppressedReJudge
		} else {
			clearCtx := accountbudget.WithPriority(ctx, accountbudget.Normal)
			if isProtective(proposal) {
				clearCtx = accountbudget.WithPriority(ctx, accountbudget.Critical)
			}
			cleared, err := o.clearTheSymbol(clearCtx, m, snapshot.CancelPendingFirst)
			if err != nil {
				return err
			}
			if !cleared.cleared {
				// 지연 경보의 사유는 형태 B(매도 취소의 종결 증거 대기)면 복구 절차를 안내함(a094 D−8.3 — 등급 · key ·
				// 빈도 무변화). 연속 실패 트리거는 기존 타이머와 별개의 이른 경보임(D−2.7).
				o.noteDelay(ctx, m, cleared.why())
				// a221 D2d: 치움 뒤 재판정 판의 재실패는 다시 세지 않음 — 한 주기 한 포지션의 연속 실패는 한 번.
				if !o.judgingAfterClear {
					o.noteClearFailure(ctx, m, cleared)
				}
				afterClear = cleared.closedOnReread
				orderable = false
				judgement.ArmSuppressedReason = journal.ArmSuppressedWorkingOrder
			} else {
				o.clearDelay(m.position.ID)
				o.endClearStreak(m.position.ID)
			}
		}
	}

	intentID := ""
	if orderable {
		intentID = exitIntentID(snapshot.DecisionID)
		if intentID == "" {
			intentID = o.opts.NewID()
		}
		judgement.Proposal = &journal.ExitProposal{
			Action:     string(proposal.Action),
			Level:      proposal.Level,
			IntentID:   intentID,
			Provenance: judgement.Provenance,
		}
	}

	recorded, err := o.opts.Journal.RecordExitJudgementResult(ctx, judgement)
	if err != nil {
		if errors.Is(err, journal.ErrProposalPending) {
			// Another proposal is outstanding. The evaluator suppresses this in
			// the normal path; reaching here means the row moved under the read,
			// and holding is the conservative answer.
			return nil
		}
		if errors.Is(err, journal.ErrExitSnapshotQuarantined) {
			// The transaction quarantined this generation and committed before
			// returning. Announcing here is what makes the creating cycle
			// observable at all — the working set only sees the quarantine on the
			// next cycle, and this is the path all three of the 2026-08-03
			// quarantines came through (change a074).
			//
			// The error is still returned unchanged: the judgement was not
			// recorded, and the announcement decides nothing about that.
			o.announceQuarantineFromLedger(ctx, m.position)
		}
		return fmt.Errorf("engine: recording the exit judgement of %s: %w", m.position.ID, err)
	}
	if afterClear {
		// a221 D2: 보류 행(격리 재판정 해제 포함)이 커밋된 뒤에만 — 기록이 거절 · 실패하면 재판정 없음(HEAD 와 같은 다음 주기).
		o.markAfterClear(m.position.ID)
	}
	if recorded.ArmedProposal == nil || recorded.ArmOutcome != journal.ExitArmArmed {
		return nil
	}
	intentID = recorded.ArmedProposal.IntentID
	cycle.Proposed++
	return o.submit(ctx, m, proposal, quantity, intentID, judgement.ObservedPrice,
		judgement.Provenance)
}

func exitIntentID(decisionID string) string {
	decisionID = strings.TrimSpace(decisionID)
	if !strings.HasPrefix(decisionID, "eld_") || len(decisionID) != len("eld_")+sha256.Size*2 {
		return ""
	}
	return "exit_" + strings.TrimPrefix(decisionID, "eld_")
}

// isFullExit reports a proposal that intends to close the position outright.
func isFullExit(p exitpolicy.Proposal) bool {
	return p.Action == exitpolicy.ActionBaselineBreach || p.Action == exitpolicy.ActionLadderStop ||
		p.Action == exitpolicy.ActionLadderTakeProfit
}

// isProtective reports a proposal that exists to stop a loss rather than to take
// a gain. Nothing may withhold one of these: §0.3 forbids weakening or delaying
// the immediacy of a stop, and a withheld proposal is not re-proposed until the
// line moves again (a084 개정 2, D9).
func isProtective(p exitpolicy.Proposal) bool {
	return p.Action == exitpolicy.ActionBaselineBreach || p.Action == exitpolicy.ActionLadderStop
}

// reJudgingVersion names the quarantine row this judgement is spending its one
// re-judgement on, and 0 when the judgement is an ordinary one.
//
// Naming the row rather than asserting the fact is what keeps the release from
// landing on the wrong row: judge() stamps before the journal transaction opens,
// and in that window an operator can lift the stamped row while a concurrent
// observer opens a new one. A version-blind release closes that new row — the
// one the selector running now just wrote — as SELECTOR_REVISED (개정 4).
func reJudgingVersion(m managed) int64 {
	if !m.reJudge {
		return 0
	}
	return m.reJudgeVersion
}

// submit takes an armed proposal to the broker.
func (o *ExitObserver) submit(ctx context.Context, m managed, proposal exitpolicy.Proposal,
	quantity, intentID, observed string, provenance journal.ExitDecisionProvenance) error {
	// 보호/익절 구분은 호출자가 넘김 — applyFloor 는 제안이 손절인지 모름(a091 D2). 반환값은 그 구분과 무관함.
	choice := exitLimitPrice(o.clk.Now(), m, proposal, observed, o.opts.lowerLimitBoard)
	submitQuantity, capped, floorApplies, err := o.applyFloor(ctx, m, quantity, isProtective(proposal))
	if err != nil {
		// a129: 하한 산술 실패 — 해제 없음, 줄은 주기 끝에 씀(이하 모든 갈래 같음: noteExitOrder 는 대기열에 넣기만 함).
		o.noteExitOrder(obs.EventOrderNotDispatched, true, true, false,
			exitOrderLineFor(m, proposal, quantity, intentID, observed, choice, false).because(exitOrderFloorArithmeticFailed))
		return err
	}
	// a225 D3 · D5 · D6: 매도가능 상한 자리 — 확정 하한 뒤 · 주문 줄 · Guardian 앞 한 곳(메모리만 읽음, 브로커 조회 0). 기억 · 대기열 소비도 여기서.
	submitQuantity, capped = o.capAtSellable(m, proposal, submitQuantity, capped, floorApplies)
	line := exitOrderLineFor(m, proposal, submitQuantity, intentID, observed, choice, capped)
	if isZeroQuantity(submitQuantity) {
		// The confirmed floor authorises nothing — an absent or stale snapshot
		// while the account is in RECONCILE. Release the proposal so the same
		// level identity is proposed again once the floor lifts; keeping it armed
		// would suppress exactly the re-proposal exit-policy asks for.
		releaseErr := o.release(ctx, m, intentID, journal.ProposalRefused)
		o.noteExitOrder(obs.EventOrderNotDispatched, true, true, false, line.because(exitOrderFloorZero))
		return releaseErr
	}

	issued, err := o.opts.Issuer.IssueReduction(ctx, execgw.ReductionIssuance{
		Intent: risk.Intent{
			AccountRef: o.opts.AccountRef,
			Market:     costs.Market(strings.ToLower(strings.TrimSpace(m.position.Market))),
			Symbol:     m.position.Symbol,
			Side:       risk.SideSell,
			Quantity:   submitQuantity,
		},
		Account: risk.AccountState{HeldQuantity: m.position.Quantity},
		Reason: fmt.Sprintf("exit policy %s at level %s (position %s)",
			proposal.Action, proposal.Level, m.position.ID),
	})
	if err != nil {
		o.alertProposalRefused(ctx, m, proposal, err.Error(), "", "")
		releaseErr := o.release(ctx, m, intentID, journal.ProposalRefused)
		o.noteExitOrder(obs.EventOrderNotDispatched, true, true, false, line.because(exitOrderGuardianRefused))
		return releaseErr
	}

	// Attach before submitting. The id is already in the judgement transaction;
	// this is the belt to that braces — a re-read of the row before an order
	// exists, so an attach that fails stops the submission rather than leaving an
	// order nothing can resolve.
	if err := o.opts.Journal.AttachExitIntent(ctx, m.position.ID, intentID); err != nil {
		o.noteExitOrder(obs.EventOrderNotDispatched, true, true, false, line.because(exitOrderAttachFailed))
		return fmt.Errorf("engine: attaching the exit intent of %s: %w", m.position.ID, err)
	}

	intent, err := o.sellIntent(m, submitQuantity, choice.price)
	if err != nil {
		o.alertRefused(ctx, m, err)
		releaseErr := o.release(ctx, m, intentID, journal.ProposalRefused)
		o.noteExitOrder(obs.EventOrderNotDispatched, true, true, false, line.because(exitOrderIntentInvalid))
		return releaseErr
	}
	placeCtx := accountbudget.WithPriority(ctx, accountbudget.Normal)
	if isProtective(proposal) {
		placeCtx = accountbudget.WithPriority(ctx, accountbudget.Critical)
	}
	out, err := o.opts.Submit.Place(placeCtx, execgw.PlaceRequest{
		Intent:         intent,
		Decision:       issued.Decision,
		IntentID:       intentID,
		ExitProvenance: &provenance,
	})
	if isProtective(proposal) {
		o.opts.lowerLimitBoard.markProtectiveAttempt(m.position.Market, m.position.Symbol, o.clk.Now())
	}
	// a129: 이 아래 줄은 전부 Place 가 돌아온 뒤임 — 키 · 상태 · 사유만 옮기고 Detail · Result 는 싣지 않음.
	line = line.placed(out)
	switch {
	case out.State == journal.StateConfirmed:
		o.log(obs.EventOrderConfirmed, false,
			obs.FieldSymbol, m.position.Symbol,
			obs.FieldQuantity, submitQuantity,
			"action", string(proposal.Action),
			"level", proposal.Level,
			"capped", capped)
		o.noteExitOrder(obs.EventOrderConfirmed, false, false, true, line)
		o.noteUnblocked(m, proposal, intentID) // a207 D6: Place 뒤 — 대기열에 넣기만 함
		return nil
	case out.State == journal.StateInDoubt || out.State == journal.StateUnresolvedInDoubt:
		// The order may exist. The proposal stays armed and the resolver settles
		// it; releasing here would let the next observation submit a second sell
		// on top of one that may already be live.
		doubt := obs.EventOrderInDoubt
		if out.State == journal.StateUnresolvedInDoubt {
			doubt = obs.EventOrderUnresolved
		}
		o.noteExitOrder(doubt, true, false, true, line)
		return nil
	case out.Reason == execgw.ReasonSymbolInFlight:
		o.noteDelay(ctx, m, "another mutation on the symbol is in flight")
		releaseErr := o.release(ctx, m, intentID, journal.ProposalCancelled)
		o.noteExitOrder(obs.EventOrderNotDispatched, true, true, false, line)
		return releaseErr
	case out.AttemptID != "" && out.State != journal.StateNotDispatched && out.State != journal.StateFailedConfirmed:
		// attempt 는 기록됐는데 입증된 비수용이 아님 — 결과를 원장에 쓰지 못해 상태가 빈 경우 포함(gateway 의 결과 쓰기
		// 실패 · 종료 중 취소). 주문은 나갔을 수 있으므로 발의는 무장된 채 남기고, 재시작 복구와 기동 따라잡기가
		// 그 attempt 를 처리함(a094 D−2.5 · 4.3c).
		if err == nil {
			err = fmt.Errorf("attempt %s ended in state %q", out.AttemptID, out.State)
		}
		o.noteExitOrder(obs.EventOrderInDoubt, true, false, true, line)
		return fmt.Errorf("engine: the exit order of %s did not settle as unaccepted; the proposal stays armed: %w",
			m.position.ID, err)
	default:
		detail := out.Detail
		if detail == "" && err != nil {
			detail = err.Error()
		}
		o.alertProposalRefused(ctx, m, proposal, detail, out.State, out.Reason)
		// a197 D1: 보호 손절이 반대 미체결로 확정 거절되면 주기 끝의 외부 매수 치우기에 넘김 — 여기서는 넣기만 함(브로커 호출 0).
		if externalBuyOpens(proposal, out) {
			o.noteExternalBuyBlock(m)
		}
		// a225 D1: 보호 손절이 dispatch_rejected_by_broker 로 확정 거절되면 주기 끝 매도가능 판독에 넘김 — 넣기만 함(브로커 호출 0).
		if sellableCapOpens(proposal, out) {
			o.noteSellableRefusal(m)
		}
		refusal := obs.EventOrderNotDispatched
		if out.State == journal.StateFailedConfirmed {
			refusal = obs.EventOrderRejected
		}
		releaseErr := o.release(ctx, m, intentID, journal.ProposalRefused)
		o.noteExitOrder(refusal, true, true, false, line)
		return releaseErr
	}
}

// release clears an armed proposal that produced no live order, which re-arms
// its level (exit-policy: 거부·취소 시 해당 레벨은 재발의 가능해진다).
//
// 해제는 원장의 판정 하나(ReleaseUnacceptedExitProposal)가 함 — 그 intent 의 attempt 가 전부 입증된 비수용이거나 하나도
// 없고, 무장된 발의가 그 intent 일 때만(a094 D−2.5). 판정이 해제를 허락하지 않으면 발의는 무장된 채 남음.
func (o *ExitObserver) release(ctx context.Context, m managed, intentID string, how journal.ProposalResolution) error {
	_, released, err := o.opts.Journal.ReleaseUnacceptedExitProposal(ctx, m.position.ID, intentID, how)
	if err != nil {
		return fmt.Errorf("engine: releasing the exit proposal of %s: %w", m.position.ID, err)
	}
	if released {
		// a207 D5: 원장이 실제로 풀었을 때만 연속 해제를 셈(메모리 — 해소 알림의 재료).
		o.noteRefusalStreak(m, how)
	}
	return nil
}

// clearTheSymbol takes the working orders that would collide with a liquidation
// off the book, and reports whether the symbol is now clear.
//
// withPending widens it from "the working entry" to "every working order plus
// the proposal that owns one": that is CancelPendingFirst, and it ends by
// releasing the outstanding proposal, because the arming refuses a second one
// while the first is still recorded.
//
// The release is last and only on success. Releasing a proposal whose order is
// still live would re-arm its level over a working sell, which is the oversell
// the whole sequence exists to prevent.
//
// a094 가 더한 규칙 셋(원장만 읽음 — 새 브로커 호출 0):
//
//   - 같은 종목에 미종결 attempt 가 있으면 치움 미완료(D−4.7). 판정은 주문 경로와 같은 함수(Submit.UnsettledOnSymbol).
//   - 매도의 취소 접수는 치움이 아님(D−4.3). 그 매도가 종결 체결 기록으로 미체결 목록에서 빠질 때까지 미완료이고, 엔진
//     취소가 이미 접수 확정된 주문은 매도·매수 모두 다시 취소하지 않음(매수는 a198 D8). 매수 취소는 종전대로 접수로 치움.
//   - 발의 해제는 원장 판정(ReleaseClearedExitProposal)이 함(D−3.2) — 그 intent 의 attempt 가 살아 있을 수 있거나 park
//     이거나 종결 증거를 기다리면 해제하지 않고 치움 미완료임.
func (o *ExitObserver) clearTheSymbol(ctx context.Context, m managed, withPending bool) (clearResult, error) {
	live, err := o.opts.Journal.LiveOrdersForSymbol(ctx,
		o.opts.AccountRef, m.position.Market, m.position.Symbol)
	if err != nil {
		return clearResult{}, fmt.Errorf("engine: reading the working orders of %s: %w", m.position.Symbol, err)
	}
	unsettled, err := o.opts.Submit.UnsettledOnSymbol(ctx, m.position.Market, m.position.Symbol)
	if err != nil {
		return clearResult{}, fmt.Errorf("engine: reading the unsettled mutations on %s: %w", m.position.Symbol, err)
	}
	if len(unsettled) > 0 {
		// 게이트웨이가 어차피 SymbolInFlight 로 거절할 제출을 무장 · 해제하지 않음 — 그 반복이 지연 타이머를 매 주기
		// 지워 30초 경보에 닿지 못하게 했음(272210 의 모양). 엔진 취소가 전송 · 인수 단계인 것뿐이면 계수에서 뺌.
		return clearResult{countable: !onlyEngineCancelsInFlight(unsettled, clearTargets(live, withPending))}, nil
	}
	res := clearResult{cleared: true, countable: true}
	cancelledSells := map[string]bool{} // a221 D1: 이 주기에 취소 접수 확정된 매도
	for _, order := range live {
		buy := strings.EqualFold(strings.TrimSpace(order.Side), "BUY")
		// 엔진 취소가 이미 접수 확정된 주문은 다시 취소하지 않음. 매도는 종결 증거를 기다림 — 발의 유무와 무관함(D−4.3-1):
		// 발의가 풀린 뒤의 주기(withPending=false)에도 그 매도가 취소 전에 얼마나 체결됐는지 모르는 채 손절을 낼 수 없음.
		// 매수는 취소 접수로 치워짐(a198 D8) — 다시 취소하면 계약상 409 already-canceled 가 오고, 치움 판정은 그대로 둠.
		_, accepted, err := o.opts.Journal.ConfirmedCancelOf(ctx, o.opts.AccountRef, order.Market, order.TradingDay, order.Symbol, order.OrderID)
		if err != nil {
			o.warnEpisode(obs.EventExitLiquidationDelayed, err, "reading the engine cancel of order "+order.OrderID)
			// 운영에서 warnEpisode 는 무기록이라(opts.Log nil) 원인을 운영 로그에도 남김 — 원문 오류는 싣지 않음(a198 r2).
			o.noteClearCancelFailure(m, order, "", exitClearCancelLookupFailed, false)
			res.cleared = false
			continue
		}
		if accepted {
			if !buy {
				res.cleared, res.awaitingClose = false, true
			}
			continue
		}
		if !buy && !withPending {
			continue
		}
		quantity, qerr := floatOf("working order quantity", order.Quantity)
		price, perr := workingOrderPrice(order.Price)
		if qerr != nil || perr != nil {
			// a198 D4a: 읽을 수 없는 주문도 치우지 못한 사실을 운영 로그에 한 번 남김(원문 오류는 싣지 않음).
			o.noteClearCancelFailure(m, order, "", exitClearCancelOrderUnreadable, false)
			res.cleared = false
			continue
		}
		// 취소 결정은 수동 flatten 과 같은 발행 함수로 냄(a198 D2) — 주문 생성 결정(멱등 키)을 실으면 원장이 취소를 거절함.
		// 방향 · 수량은 취소할 그 주문의 것이고, 시계는 운영에서 게이트웨이와 같은 관측기 시계임.
		decision, err := (&execgw.Issuer{Journal: o.opts.Journal, Clock: o.clk, AccountRef: o.opts.AccountRef}).
			IssueReduction(ctx, execgw.ReductionRequest{
				Kind:        journal.KindCancel,
				Market:      strings.ToLower(strings.TrimSpace(order.Market)),
				Symbol:      order.Symbol,
				Side:        strings.ToUpper(strings.TrimSpace(order.Side)),
				MaxQuantity: quantity,
				Reason: fmt.Sprintf("cancelling the working %s order %s before liquidating position %s",
					strings.ToUpper(strings.TrimSpace(order.Side)), order.OrderID, m.position.ID),
			})
		if err != nil {
			o.noteClearCancelFailure(m, order, "", exitClearCancelDecisionFailed, false)
			res.cleared = false
			continue
		}
		out, err := o.opts.Submit.Cancel(ctx, execgw.CancelRequest{
			Intent: orderintent.CancelIntent{OrderID: order.OrderID, Symbol: order.Symbol},
			Order: execgw.OrderRef{
				Market:   order.Market,
				Side:     order.Side,
				Quantity: quantity,
				Price:    price,
				Currency: order.Currency,
			},
			Decision: decision,
		})
		if err != nil || out.State != journal.StateConfirmed {
			o.noteClearCancelFailure(m, order, out.State, string(out.Reason), out.AttemptID != "")
			res.cleared = false
			continue
		}
		o.noteClearCancelConfirmed(m, order)
		if !buy {
			// 매도의 취소 접수는 치움의 증거가 아님 — 취소 전에 얼마나 체결됐는지는 종결 체결 기록만 말함(D−4.3).
			// a221 D1: 「치움 아님」 은 순회 뒤에 적음 — 그때 res.cleared 가 참이면 막은 원인이 이 주기 매도 취소뿐임.
			cancelledSells[order.OrderID] = true
		}
	}
	if len(cancelledSells) > 0 {
		// a221 D1 · D2b: 다른 원인이 없고 첫 판이면 원장만 다시 읽어 종결을 확인함(읽기 전용). 치움 판정은 그대로 「아님」 — 첫 판은
		// HEAD 보류 갈래를 지나고(D2), 해제는 치움 뒤 재판정 판이 아래 HEAD 경로로 함.
		res.closedOnReread = res.cleared && !o.judgingAfterClear && o.closedOnReread(ctx, m, withPending, live, cancelledSells)
		res.cleared, res.awaitingClose = false, true
	}
	if !res.cleared {
		return res, nil
	}
	if withPending && m.state.Pending() {
		if strings.TrimSpace(m.state.PendingIntentID) == "" {
			// intent 없는 발의는 attempt 를 찾을 수 없음 — 살아 있을 수 있는 발의로 다룸.
			return clearResult{countable: true}, nil
		}
		verdict, released, err := o.opts.Journal.ReleaseClearedExitProposal(ctx, m.position.ID, m.state.PendingIntentID)
		if err != nil {
			return clearResult{}, fmt.Errorf("engine: releasing the exit proposal of %s: %w", m.position.ID, err)
		}
		if !released {
			return clearResult{countable: true, awaitingClose: verdict == journal.ExitIntentAwaitingClose}, nil
		}
	}
	return res, nil
}

// applyFloor caps a liquidation at the RECONCILE confirmed floor (task 7.5).
//
// The remainder is not remembered in this process, and that is the design rather
// than an omission. exit-policy asks that a capped remainder be re-proposed with
// the same level identity once the disagreement is resolved; a remainder held in
// memory would be lost by exactly the restart most likely to follow a
// reconciliation incident. What is durable is the *condition* — the baseline is
// still breached, the rung is still unfilled — and the next observation
// re-derives the same proposal from it, under the same level, from the ledger.
//
// protective 는 보고의 등급만 가름(a091) — 보호 청산이 0주로 깎이면 알림 켜진 엔진에서 critical 로 보고함. 반환값은 protective 와 무관함.
// 셋째 반환값 applies 는 확정 하한이 이 제출에 적용됐는지(하한을 세우지 못한 RECONCILE 포함)임 — a225 상한을 쓸지 가름(design D6). 판독만, 수량 무관.
func (o *ExitObserver) applyFloor(ctx context.Context, m managed, quantity string, protective bool) (string, bool, bool, error) {
	if o.opts.Floor == nil {
		return quantity, false, false, nil
	}
	floor, applies, err := o.opts.Floor.ConfirmedFloor(ctx, m.position.Market, m.position.Symbol)
	if err != nil {
		// A floor that cannot be computed is a floor of zero, not an absent one:
		// the account is in RECONCILE and the engine has just failed to establish
		// what it may sell. 보고는 원인 분류 · 등급 · 가린 로그까지 exit_stop_sold_nothing.go 가 맡음(a091) — 반환값은 그대로.
		o.reportZeroFloor(ctx, m, zeroFloor{
			cause: classifyZero(ctx, riskcalc.ConfirmedFloor{}, err), proposed: quantity, protective: protective, err: err,
		})
		return "0", true, true, nil
	}
	if !applies {
		return quantity, false, false, nil
	}
	cmp, err := riskcalc.CompareDecimal(floor.Quantity, quantity)
	if err != nil {
		return "", false, true, fmt.Errorf("engine: comparing the confirmed floor of %s: %w", m.position.Symbol, err)
	}
	if cmp >= 0 {
		return quantity, false, true, nil
	}
	remainder, err := riskcalc.SubDecimal(quantity, floor.Quantity)
	if err != nil {
		return "", false, true, fmt.Errorf("engine: sizing the capped remainder of %s: %w", m.position.Symbol, err)
	}
	if isZeroQuantity(floor.Quantity) {
		// 한 주도 나가지 않는 캡 — 「일부만 나갔다」는 거짓이고, 보호 청산이면 실패로 보고함(a091). 반환값은 부분 캡과 같은 모양.
		o.reportZeroFloor(ctx, m, zeroFloor{
			cause: classifyZero(ctx, floor, nil), proposed: quantity, protective: protective, floor: floor,
		})
		return floor.Quantity, true, true, nil
	}
	o.alert(ctx, obs.Event{
		Type:  obs.EventExitProposalCapped,
		Key:   string(obs.EventExitProposalCapped) + "|" + m.position.ID,
		Title: o.label(m.position.Symbol) + " 청산이 확정 하한에 걸려 일부만 나갔다",
		Body: fmt.Sprintf(
			"%s 제안 · RECONCILE 확정 하한이 허용하는 수량 %s (%s) · 잔여 %s는 매도되지 않는다. "+
				"불일치가 해소되면 같은 단계를 다시 제안한다.",
			quantity, floor.Quantity, floor.Bound, remainder),
		Fields: map[string]any{
			obs.FieldSymbol:   m.position.Symbol,
			obs.FieldQuantity: floor.Quantity,
			"proposed":        quantity,
			"remainder":       remainder,
			"floor_bound":     floor.Bound,
		},
	})
	return floor.Quantity, true, true, nil
}

// sellIntent renders the order a proposal becomes.
//
// 지정가는 호출자가 고른 가격임. 평소에는 관측가, 관측가가 비면 기준선이며 a087 보호 청산의
// 첫 시도만 유효한 그날 하한가가 될 수 있음. 자동 주문은 모두 LIMIT으로 남아 원장에 가격을
// 기록할 수 있고, 기준선보다 이미 낮은 관측가에서 기준선 매도를 내어 대기시키지 않음.
//
// 관측과 브로커 수신 사이 가격은 더 움직일 수 있고 LIMIT은 이를 따라가지 않음. 이는 기존
// sampling window 잔여 위험이며 a087이 새로 만드는 지연이 아님.
func (o *ExitObserver) sellIntent(m managed, quantity, observed string) (orderintent.PlaceIntent, error) {
	price := strings.TrimSpace(observed)
	if price == "" {
		price = strings.TrimSpace(m.state.Baseline)
	}
	if price == "" {
		return orderintent.PlaceIntent{}, fmt.Errorf(
			"position %s has no price to submit a liquidation at", m.position.ID)
	}
	qty, err := floatOf("liquidation quantity", quantity)
	if err != nil {
		return orderintent.PlaceIntent{}, err
	}
	limit, err := floatOf("liquidation limit price", price)
	if err != nil {
		return orderintent.PlaceIntent{}, err
	}
	return orderintent.PlaceIntent{
		Symbol:       m.position.Symbol,
		Market:       m.position.Market,
		Side:         "sell",
		OrderType:    "limit",
		Quantity:     qty,
		Price:        limit,
		CurrencyMode: currencyFor(m.position.Market),
	}, nil
}

// --- alerts -------------------------------------------------------------------

func (o *ExitObserver) alertUnmanaged(ctx context.Context, p journal.Position) {
	if o.unmanaged[p.ID] {
		return
	}
	o.unmanaged[p.ID] = true
	o.alert(ctx, obs.Event{
		Type:  obs.EventExitPositionUnmanaged,
		Key:   string(obs.EventExitPositionUnmanaged) + "|" + p.ID,
		Title: o.label(p.Symbol) + " 보유 중이지만 엔진이 관리하지 않는다",
		Body: "이 포지션에는 진입 결정이 없어 기준선을 만들 손절도, R을 잴 최초 위험도 없다. " +
			"보고만 하고 그대로 둔다 — 손절·익절이 자동으로 걸려 있지 않다.",
		Fields: map[string]any{
			obs.FieldSymbol:   p.Symbol,
			obs.FieldQuantity: p.Quantity,
			"position_id":     p.ID,
		},
	})
}

// alertRefused reports a refusal to *judge*, which exit-policy separates from a
// judgement that decided nothing (판정 거부 + 알림).
func (o *ExitObserver) alertRefused(ctx context.Context, m managed, cause error) {
	if o.refused[m.position.ID] {
		return
	}
	o.refused[m.position.ID] = true
	field := ""
	var refusal *exitpolicy.RefusalError
	if errors.As(cause, &refusal) {
		field = refusal.Field
	}
	o.alert(ctx, obs.Event{
		Type:  obs.EventExitJudgementRefused,
		Key:   string(obs.EventExitJudgementRefused) + "|" + m.position.ID,
		Title: o.label(m.position.Symbol) + " 판정 불가 — 손절도 평가되지 않는다",
		Body: "저장된 보호 상태나 관측 가격을 쓸 수 없어 이 포지션은 지금 판정 대상이 아니다. " +
			"손절을 포함해 아무것도 평가되지 않는다.\n원인: " + cause.Error(),
		Fields: map[string]any{
			obs.FieldSymbol: m.position.Symbol,
			"position_id":   m.position.ID,
			"invariant":     field,
		},
	})
}

func (o *ExitObserver) clearRefused(positionID string) { delete(o.refused, positionID) }

// label names a stock for a person: 이름(코드), or the bare code when the broker's
// name has not been seen. The structured Fields keep the raw symbol either way —
// the ledger is queried by code and must not depend on what a display name was on
// the day an alert was written (a085).
func (o *ExitObserver) label(symbol string) string { return o.opts.Names.Label(symbol) }

func (o *ExitObserver) alertProposalRefused(ctx context.Context, m managed,
	proposal exitpolicy.Proposal, detail string, state journal.AttemptState, reason execgw.ReasonCode) {
	// a197 D9: 브로커가 거절한 제출을 「브로커에 닿기 전」으로 말하지 않음 — 반대 미체결이면 원인과 할 일을 말함(토글 무관).
	body := fmt.Sprintf("%s (단계 %s)가 브로커에 닿기 전에 거부됐다.\n원인: %s", proposal.Action, proposal.Level, detail)
	switch {
	case state == journal.StateFailedConfirmed && reason == execgw.ReasonOppositePendingOrder:
		body = fmt.Sprintf("%s (단계 %s): 이 종목에 매수 미체결 주문이 있어 브로커가 이 청산 주문을 거절했다. 앱에서 그 매수 주문을 취소해야 청산이 나간다.\n원인: %s",
			proposal.Action, proposal.Level, detail)
	case state == journal.StateFailedConfirmed:
		body = fmt.Sprintf("%s (단계 %s)를 브로커가 거절했다.\n원인: %s", proposal.Action, proposal.Level, detail)
	}
	o.alert(ctx, obs.Event{
		Type: obs.EventExitProposalRefused,
		Key: string(obs.EventExitProposalRefused) + "|" + m.position.ID + "|" +
			string(proposal.Action) + "|" + proposal.Level,
		Title: o.label(m.position.Symbol) + " 청산 주문이 제출되지 않았다",
		Body:  body,
		Fields: map[string]any{
			obs.FieldSymbol: m.position.Symbol,
			"position_id":   m.position.ID,
			"action":        string(proposal.Action),
			"level":         proposal.Level,
			obs.FieldDetail: detail,
		},
	})
}

// noteDelay starts (or continues) the in-flight delay clock for one symbol and
// raises the critical alert once the delay passes the bound.
func (o *ExitObserver) noteDelay(ctx context.Context, m managed, why string) {
	now := o.clk.Now()
	since, running := o.delayedSince[m.position.ID]
	if !running {
		o.delayedSince[m.position.ID] = now
		return
	}
	if now.Sub(since) < o.delayBound() || o.delayAlerted[m.position.ID] {
		return
	}
	o.delayAlerted[m.position.ID] = true
	o.alert(ctx, obs.Event{
		Type:  obs.EventExitLiquidationDelayed,
		Key:   string(obs.EventExitLiquidationDelayed) + "|" + m.position.ID,
		Title: o.label(m.position.Symbol) + " 청산이 허용 지연을 넘겼다",
		Body: fmt.Sprintf("%s · 경과 %s. 브로커에 상주하는 손절이 생기기 전까지 이 지연은 "+
			"보호되지 않는 노출이다.", why, now.Sub(since).Round(time.Second)),
		Fields: map[string]any{
			obs.FieldSymbol: m.position.Symbol,
			"position_id":   m.position.ID,
			"delay_seconds": int(now.Sub(since).Seconds()),
			obs.FieldDetail: why,
		},
	})
}

func (o *ExitObserver) clearDelay(positionID string) {
	delete(o.delayedSince, positionID)
	delete(o.delayAlerted, positionID)
}

func (o *ExitObserver) alert(ctx context.Context, e obs.Event) {
	if o.opts.Alerts == nil {
		return
	}
	if err := o.opts.Alerts.Notify(ctx, e); err != nil {
		o.logErr(e.Type, err, "the alert could not be made durable")
	}
}

func (o *ExitObserver) log(t obs.EventType, warn bool, args ...any) {
	if o.opts.Log == nil {
		return
	}
	if warn {
		o.opts.Log.Warn(t, args...)
		return
	}
	o.opts.Log.Event(t, args...)
}

func (o *ExitObserver) logErr(t obs.EventType, err error, detail string) {
	if o.opts.Log == nil {
		return
	}
	o.opts.Log.Error(t, err, obs.FieldAccount, o.opts.AccountRef, obs.FieldDetail, detail)
}

// --- small helpers -------------------------------------------------------------

func symbolsOf(states []managed) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(states))
	for _, m := range states {
		symbol := strings.ToUpper(strings.TrimSpace(m.position.Symbol))
		if symbol == "" || seen[symbol] {
			continue
		}
		seen[symbol] = true
		out = append(out, symbol)
	}
	sort.Strings(out)
	return out
}

// proposalQuantity turns a ratio of the remaining quantity into a whole number
// of units.
//
// It rounds **down**, and the arithmetic is math/big rational rather than
// float64 for the reason internal/risk gives: the boundary of "40 % of 5" is a
// rule, and a boundary decided by a binary expansion is not the rule anybody
// wrote. Rounding down is the conservative direction for a *partial*: selling
// more than the policy asked for would take protection the position was meant to
// keep, and the last unit belongs to the full liquidation that eventually comes.
func proposalQuantity(remaining, ratio string) (string, error) {
	return exitpolicy.ProjectWholeShares(remaining, ratio)
}

func isZeroQuantity(q string) bool {
	q = strings.TrimSpace(q)
	if q == "" {
		return true
	}
	zero, err := riskcalc.CompareDecimal(q, "0")
	return err != nil || zero <= 0
}

// decimalOf renders a broker float as the decimal string the ledger stores.
func decimalOf(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// floatOf is the reverse, for the order intents upstream still expresses in
// float64. A value the engine itself produced always parses; one that does not
// is a refusal rather than a zero, because a quantity of zero is an order that
// silently does nothing.
func floatOf(field, s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("engine: %s %q is not a number: %w", field, s, err)
	}
	return v, nil
}

func currencyFor(market string) string {
	if strings.EqualFold(strings.TrimSpace(market), "us") {
		return "USD"
	}
	return "KRW"
}

func randomExitID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail on the platforms this ships to, and an id
		// derived from a weaker source would be an id an operator could guess.
		panic("engine: reading randomness for an exit intent id: " + err.Error())
	}
	return "exit-" + hex.EncodeToString(b[:])
}
