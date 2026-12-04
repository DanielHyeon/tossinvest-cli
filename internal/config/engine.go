package config

// engine.go adds the automated-trading engine's operating settings to the config
// file (harden-execution-base task 4.2, engine-safety "자동화 게이트 기동 인터록").
//
// # Why a new file in an upstream package
//
// The block has to live in config.File, because config.File is what both
// profiles load and what `tossctl config show` reports. Everything that can be
// additive is additive: the types, the parsing and the defaulting are all here,
// and service.go gains only the field declarations and the four lines that copy a
// present block across. No existing field changes meaning, and no existing
// parsing branch is touched.
//
// # The one rule this block must satisfy
//
// OFF must be indistinguishable from upstream (WORKFLOW §0.2). The zero value of
// every field is therefore the safe one: the gate is off, the limits are zero,
// and a config file written by any earlier schema version — which has no engine
// block at all — loads to exactly that. There is no "unset means on" anywhere in
// this file, and no default that opens anything.
//
// # Why the limits live in the config
//
// engine-safety requires the Guardian to be injected with non-zero limits before
// the gate may be on, and §0.5 requires limit changes to be auditable. A limit
// that lives in a config file is a limit an operator can see, diff, and have
// recorded when it changes; a limit compiled in or passed on a command line is
// neither. The engine reads these into the Guardian's limit snapshot at startup
// and refuses to start if they are zero while the gate is on.

import (
	"sort"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

// Engine holds the automated-trading engine's settings.
//
// The CLI ignores this block entirely: it configures the unattended engine
// profile (internal/app/engine), not `tossctl`.
type Engine struct {
	// Autostart records the operator's separate approval to attempt an engine
	// start whenever the console process starts. It does not grant order
	// capability: the automation gate and the engine's startup interlock remain
	// the only judges of that. Zero/missing is deliberately off.
	Autostart      bool           `json:"autostart"`
	AutomationGate AutomationGate `json:"automation_gate"`
	// Adoption configures whether externally acquired holdings are taken into
	// exit management. Zero value = off, which is what every pre-adoption config
	// produces.
	Adoption Adoption `json:"adoption"`
	// ExitPolicy selects the immutable common profile for newly managed
	// positions. Empty preserves the pre-change RATCHET behavior.
	ExitPolicy ExitPolicy `json:"exit_policy"`
	// Notifications configures where critical alerts are sent. Zero value = off,
	// which wires no transport and is exactly what every pre-a074 config
	// produces. See notifications.go.
	Notifications Notifications `json:"notifications"`
	// ExitSourceAgeReport 는 청산 루프의 체결 나이 보고(구간 전이 로그 줄 · source_missing 알림)를 켬(a163 design D8).
	// 기본 꺼짐 — 키 없음 · 명시 false 는 꺼짐이고 꺼짐 = a163 이전 동작. 판정 입력이 아니며, 켜는 것은 사람(설정 편집 + 엔진 재기동).
	// omitempty: 꺼져 있으면 `tossctl config show` 출력 바이트가 편집 전과 같음.
	ExitSourceAgeReport bool `json:"exit_source_age_report,omitempty"`
	// CancelExternalOppositeBuy 는 손절을 막는 외부 매수 미체결 취소를 켬(a197 design D8).
	// 기본 꺼짐 — 키 없음 · 명시 false 는 꺼짐이고 꺼짐 = a197 이전 동작(조회 0 · 취소 0 · park 0). 엔진은 기동 때만 읽고, 켜는 것은 사람임.
	// omitempty: 꺼져 있으면 `tossctl config show` 출력 바이트가 편집 전과 같음.
	CancelExternalOppositeBuy bool `json:"cancel_external_opposite_buy,omitempty"`
	// ExitTrailingFloor 는 KR · US 포지션의 고점 추적 손절 하한을 켬(a218 design D6 — +1.2% 부터 max(비용 포함 본전, 고점 × 0.98);
	// US 는 a219 부터, 고점이 본전 × 1.007 이상이어야 무장).
	// 기본 꺼짐 — 키 없음 · 명시 false 는 꺼짐이고 꺼짐 = a218 이전 동작(하한 · 재평가 · 눌림 기록 0). 엔진은 기동 때만 읽고, 켜는 것은 사람임.
	// exit_policy 블록 밖이라 콘솔의 공통 정책 저장(값 범위 교체)이 이 키를 바꾸지 않음. omitempty: 꺼져 있으면 config show 바이트 무변.
	ExitTrailingFloor bool `json:"exit_trailing_floor,omitempty"`
}

type ExitPolicy struct {
	CommonPolicy string `json:"common_policy,omitempty"`
	Rejected     string `json:"rejected,omitempty"`
}

func (p ExitPolicy) validate() string {
	id := strings.TrimSpace(p.CommonPolicy)
	if id == "" {
		return ""
	}
	if _, ok := exitpolicy.CommonPolicyByID(id); !ok {
		return "unknown common exit policy " + id
	}
	return ""
}

// Adoption is the external-position adoption feature's settings (change
// adopt-external-positions, design A3).
//
// # Off by default, and off is the landed behaviour
//
// §0.2 again: the zero value is the safe one. With `enabled` false the engine
// behaves exactly as it did before this change — including raising the unmanaged
// holding alert, which design A4 keeps regardless of this toggle. What the
// toggle turns on is the engine *acting* on that discovery.
//
// Turning it on is a §0.7 action: a human decision, recorded in the audit trail
// (recordGateSettings). Nothing in TossOS flips it.
//
// # Why the fraction has a floor and not just a ceiling
//
// `default_stop_pct` is the whole of the synthetic protection: the stop is
// `observed × (1 − pct)` and there is nothing else. Below
// exitpolicy.MinStopPct the band is narrower than the noise between two
// observations and than the round-trip cost of the exit itself, which makes it
// a device that liquidates on the first tick rather than a stop. A value outside
// [0.02, 1) is therefore refused, and a refused block leaves adoption entirely
// off rather than running on a number nobody chose.
type Adoption struct {
	// Enabled turns adoption on. Default false, and false is the only value any
	// pre-adoption config can produce.
	Enabled bool `json:"enabled"`

	// DefaultStopPct is the synthetic stop's distance below the adoption
	// observation, as a fraction. Must be in [0.02, 1) whenever the block is
	// meaningful; see Rejected.
	DefaultStopPct float64 `json:"default_stop_pct,omitempty"`

	// ExcludeSymbols are never adopted. It is the fine-grained control *inside*
	// enabled: an operator who wants the engine to manage everything except one
	// long-term holding names it here rather than turning the feature off.
	ExcludeSymbols []string `json:"exclude_symbols,omitempty"`

	// IncludeSymbols are adoption candidates even with Enabled false — the
	// per-symbol designation (change console-adoption-controls). Exclusion wins
	// when a symbol is on both lists; the engine owns that judgement. The list
	// is market-agnostic, like ExcludeSymbols. Empty is exactly the pre-change
	// behaviour (§0.2).
	IncludeSymbols []string `json:"include_symbols,omitempty"`

	// FloorOnlyExit 가 참이면 새 자동 편입은 설정된 공통 정책의 보호선 표(트리거 · 보호선 · 러너 트레일)를 그대로 쓰고
	// 부분익절만 0 인 편입 보호선 사본을 기록함(a208 D1, F3 사용자 결정). 사본이 없는 공통 정책이면 무시됨(FloorOnlyIgnored).
	// 기본 거짓 · 설정 파일로만 켬(콘솔 저장은 이월만). omitempty 라 거짓이면 콘솔 저장 바이트가 a208 이전과 같음(§0.2).
	FloorOnlyExit bool `json:"floor_only_exit,omitempty"`

	// FloorOnlyIgnored 는 FloorOnlyExit 가 참인데 설정된 공통 정책에 편입 보호선 사본이 없어 토글이 무시될 때의 사유임(a208 F3).
	// 로더가 공통 정책과 함께 파생하는 값이라 파일에 쓰지 않음(json:"-") — 기동 audit 행에만 쓰임.
	FloorOnlyIgnored string `json:"-"`

	// Rejected explains why the block was refused, and is empty when it was
	// accepted. A refused block is zeroed, so `Enabled` is already false — this
	// field exists so the engine can say *why* rather than silently ignoring what
	// an operator wrote.
	Rejected string `json:"rejected,omitempty"`
}

// Excludes reports whether a symbol is on the exclusion list.
func (a Adoption) Excludes(symbol string) bool {
	return onSymbolList(a.ExcludeSymbols, symbol)
}

// Included reports whether a symbol is on the per-symbol designation list.
func (a Adoption) Included(symbol string) bool {
	return onSymbolList(a.IncludeSymbols, symbol)
}

func onSymbolList(list []string, symbol string) bool {
	want := strings.ToUpper(strings.TrimSpace(symbol))
	if want == "" {
		return false
	}
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// validate reports why the block cannot be used, or "" when it can.
//
// A block that is off *and* carries no fraction is not validated at all: that is
// the absent block, and every config written before this change is one.
func (a Adoption) validate() string {
	// "Meaningful" widened by console-adoption-controls: an include list alone
	// promises those symbols a synthetic stop, so it needs the fraction exactly
	// as enabled does. Off with neither is the absent block everybody has.
	if !a.Enabled && len(a.IncludeSymbols) == 0 && a.DefaultStopPct == 0 {
		return ""
	}
	if err := exitpolicy.ValidateStopPct(a.DefaultStopPct); err != nil {
		return err.Error()
	}
	return ""
}

// rawAdoption is the parse shape. Enabled is a pointer for the same reason the
// gate's is: an explicit false and an absent key are distinguishable in tests,
// and both produce false.
type rawAdoption struct {
	Enabled        *bool    `json:"enabled"`
	DefaultStopPct float64  `json:"default_stop_pct"`
	ExcludeSymbols []string `json:"exclude_symbols"`
	IncludeSymbols []string `json:"include_symbols"`
	// a208: 키 없음과 명시 false 가 둘 다 거짓이라 포인터가 필요 없음.
	FloorOnlyExit bool `json:"floor_only_exit"`
}

// AutomationGate is the master switch for unattended order placement.
//
// Turning it on is a §0.7 action — a human decision, recorded in an audit log.
// Nothing in TossOS flips it automatically, and the engine refuses to start with
// it on until a capability attestation and non-zero limits are both in place.
type AutomationGate struct {
	// Enabled turns unattended order placement on. Default false, and false is
	// the only value any pre-v5 config can produce.
	Enabled bool `json:"enabled"`

	// AttestationFile overrides where the capability attestation is read from.
	// Empty uses the per-user default (<config dir>/capability-attestation.json).
	AttestationFile string `json:"attestation_file,omitempty"`

	// MaxOrderQuantity is the largest quantity a single order may carry. Zero
	// means "no quantity limit set", which with the gate on is a startup refusal
	// rather than permission.
	MaxOrderQuantity float64 `json:"max_order_quantity,omitempty"`

	// MaxOrderNotional is the largest quantity×price a single order may carry,
	// expressed in LimitCurrency.
	MaxOrderNotional float64 `json:"max_order_notional,omitempty"`

	// MaxTotalExposure is the account-wide ceiling on open exposure, expressed
	// in LimitCurrency. Zero means "not set", which with the gate on is a
	// startup refusal.
	MaxTotalExposure float64 `json:"max_total_exposure,omitempty"`

	// MaxDailyLossAmount is the absolute daily realised-loss ceiling, in
	// LimitCurrency.
	MaxDailyLossAmount float64 `json:"max_daily_loss_amount,omitempty"`

	// MaxDailyLossRatio is the daily loss ceiling as a fraction of capital, in
	// (0, 1]. 0.02 is two percent.
	MaxDailyLossRatio float64 `json:"max_daily_loss_ratio,omitempty"`

	// LimitCurrency is the account base currency in which all account-wide money
	// ceilings are expressed ("KRW"/"USD"). Market quote cash remains in its
	// quote currency and exposure-raising KR/US paths require frozen official
	// quote-to-base authority.
	LimitCurrency string `json:"limit_currency,omitempty"`

	// MaxDailyBuyNotional 은 계좌 단위 하루(clock.AccountTradingDay) 매수 총액 상한, LimitCurrency 기준(a136).
	// 0 = 미설정이며 실제 적용값은 EffectiveMaxDailyBuyNotional 이 해석함(KRW 면 기본값, 아니면 미설정 그대로).
	MaxDailyBuyNotional float64 `json:"max_daily_buy_notional,omitempty"`

	// MaxOpenPositions 는 계좌가 동시에 드는 서로 다른 (시장, 종목) 의 최대 개수(a138). 0 = 미설정이며 실제 적용값은
	// EffectiveMaxOpenPositions 가 해석함(모든 통화에서 기본 6). float 로 받는 이유: 소수가 게이트 OFF 설정 읽기를 깨지 않게 —
	// 정수성은 게이트 ON 정책 검증(WholeOpenPositions)이 봄.
	MaxOpenPositions float64 `json:"max_open_positions,omitempty"`
}

// LimitsSet reports whether the gate carries any usable limit at all.
//
// It is the weak question — "is anything set" — and it is deliberately not what
// the startup interlock asks. The interlock requires *every* limit to be present,
// positive and finite (execgw.Limits.Validate; engine-safety: "하나라도 누락·0·
// NaN·Inf이면 거부"), because a gate that is unlimited in one dimension is not a
// partially authorised gate, it is an unauthorised one. This helper stays as it
// was for the config surfaces that only need to say whether the block was filled
// in at all.
func (g AutomationGate) LimitsSet() bool {
	return g.MaxOrderQuantity > 0 || g.MaxOrderNotional > 0 ||
		g.MaxTotalExposure > 0 || g.MaxDailyLossAmount > 0 || g.MaxDailyLossRatio > 0
}

// rawAutomationGate is the parse shape. Enabled is a pointer only so that an
// explicit `"enabled": false` and an absent key are distinguishable in tests;
// both produce false, because there is no other safe answer.
type rawAutomationGate struct {
	Enabled            *bool   `json:"enabled"`
	AttestationFile    string  `json:"attestation_file"`
	MaxOrderQuantity   float64 `json:"max_order_quantity"`
	MaxOrderNotional   float64 `json:"max_order_notional"`
	MaxTotalExposure   float64 `json:"max_total_exposure"`
	MaxDailyLossAmount float64 `json:"max_daily_loss_amount"`
	MaxDailyLossRatio  float64 `json:"max_daily_loss_ratio"`
	LimitCurrency      string  `json:"limit_currency"`
	// a136: 선택 키 — 없으면 0(미설정).
	MaxDailyBuyNotional float64 `json:"max_daily_buy_notional"`
	// a138: 선택 키 — 없으면 0(미설정 → 기본 6).
	MaxOpenPositions float64 `json:"max_open_positions"`
}

type rawEngine struct {
	Autostart      *bool              `json:"autostart"`
	AutomationGate *rawAutomationGate `json:"automation_gate"`
	Adoption       *rawAdoption       `json:"adoption"`
	ExitPolicy     *rawExitPolicy     `json:"exit_policy"`
	Notifications  *rawNotifications  `json:"notifications"`
	// a163: 선택 키 — 포인터인 이유는 Autostart 와 같음(키 없음과 명시 false 를 시험에서 가름, 둘 다 false).
	ExitSourceAgeReport *bool `json:"exit_source_age_report"`
	// a197: 선택 키 — 포인터인 이유는 위와 같음(키 없음과 명시 false 를 가름, 둘 다 false).
	CancelExternalOppositeBuy *bool `json:"cancel_external_opposite_buy"`
	// a218: 선택 키 — 포인터인 이유는 위와 같음(키 없음과 명시 false 를 가름, 둘 다 false).
	ExitTrailingFloor *bool `json:"exit_trailing_floor"`
}

type rawExitPolicy struct {
	CommonPolicy string `json:"common_policy"`
}

// mergeAdoption copies a present adoption block onto the defaults, or refuses it.
//
// A refused block is *zeroed*, not partially kept: exit-policy's scenario is
// "설정이 거부되고 편입은 전면 비활성으로 남는다", and a block that kept `enabled`
// while dropping the fraction would be adoption running on a stop nobody chose.
func mergeAdoption(cfg *Engine, raw *rawAdoption) {
	if raw == nil {
		return
	}
	next := Adoption{DefaultStopPct: raw.DefaultStopPct}
	if raw.Enabled != nil {
		next.Enabled = *raw.Enabled
	}
	next.ExcludeSymbols = normaliseSymbols(raw.ExcludeSymbols)
	next.IncludeSymbols = normaliseSymbols(raw.IncludeSymbols)
	// a208: 검증 앞에서 옮김 — 거부되면 아래 전면 0 이 토글도 거짓으로 덮음.
	next.FloorOnlyExit = raw.FloorOnlyExit

	if why := next.validate(); why != "" {
		cfg.Adoption = Adoption{Rejected: why}
		return
	}
	cfg.Adoption = next
}

// normaliseSymbols upper-cases, trims, drops blanks and de-duplicates, so
// "005930" and " 005930 " are one exclusion rather than two and the list can be
// compared as text in the audit trail.
func normaliseSymbols(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		symbol := strings.ToUpper(strings.TrimSpace(s))
		if symbol == "" || seen[symbol] {
			continue
		}
		seen[symbol] = true
		out = append(out, symbol)
	}
	sort.Strings(out)
	return out
}

// mergeEngine copies a present engine block onto the defaults.
//
// An absent block, an absent automation_gate, or a nil receiver all leave the
// defaults alone — and the defaults are off.
func mergeEngine(cfg *Engine, raw *rawEngine) {
	if raw == nil {
		return
	}
	if raw.Autostart != nil {
		cfg.Autostart = *raw.Autostart
	}
	mergeAdoption(cfg, raw.Adoption)
	if raw.ExitPolicy != nil {
		next := ExitPolicy{CommonPolicy: strings.TrimSpace(raw.ExitPolicy.CommonPolicy)}
		next.Rejected = next.validate()
		cfg.ExitPolicy = next
	}
	// a208 F3: 편입 · 공통 정책 두 블록이 모두 병합된 뒤에야 판정 가능 — 토글 값은 그대로 두고 무시 사유만 파생함
	cfg.Adoption.FloorOnlyIgnored = cfg.Adoption.floorOnlyIgnoredReason(cfg.ExitPolicy.CommonPolicy)
	// Before the automation-gate early return below, not after: an engine with the
	// gate off still runs a console and still has critical alerts to deliver, and
	// a notification block silently ignored because the file has no
	// `automation_gate` key would be the worst kind of quiet.
	mergeNotifications(cfg, raw.Notifications)
	// a163: 같은 이유로 조기 반환 앞 — automation_gate 키가 없는 파일에서 보고 토글이 조용히 무시되면 안 됨(design D8).
	if raw.ExitSourceAgeReport != nil {
		cfg.ExitSourceAgeReport = *raw.ExitSourceAgeReport
	}
	// a197: 같은 이유로 조기 반환 앞 — automation_gate 키가 없는 파일에서 토글이 조용히 무시되면 안 됨(design D8).
	if raw.CancelExternalOppositeBuy != nil {
		cfg.CancelExternalOppositeBuy = *raw.CancelExternalOppositeBuy
	}
	// a218: 같은 이유로 조기 반환 앞 — automation_gate 키가 없는 파일에서 토글이 조용히 무시되면 안 됨(design D6).
	if raw.ExitTrailingFloor != nil {
		cfg.ExitTrailingFloor = *raw.ExitTrailingFloor
	}
	if raw.AutomationGate == nil {
		return
	}
	gate := raw.AutomationGate
	if gate.Enabled != nil {
		cfg.AutomationGate.Enabled = *gate.Enabled
	}
	cfg.AutomationGate.AttestationFile = gate.AttestationFile
	cfg.AutomationGate.MaxOrderQuantity = gate.MaxOrderQuantity
	cfg.AutomationGate.MaxOrderNotional = gate.MaxOrderNotional
	cfg.AutomationGate.MaxTotalExposure = gate.MaxTotalExposure
	cfg.AutomationGate.MaxDailyLossAmount = gate.MaxDailyLossAmount
	cfg.AutomationGate.MaxDailyLossRatio = gate.MaxDailyLossRatio
	cfg.AutomationGate.LimitCurrency = gate.LimitCurrency
	cfg.AutomationGate.MaxDailyBuyNotional = gate.MaxDailyBuyNotional
	cfg.AutomationGate.MaxOpenPositions = gate.MaxOpenPositions
}
