package console

// a216 — 공통 익절 정책 선택이 엔진에 닿게 함.
//   D2: 최적화 적용의 commit 직전 훅으로 config 에 한 번 저장 · 실패 문구 구분.
//   D3: 카드의 세 값(이력 desired · 다음 기동 값 config · 실행 중 엔진 값)과 쌍 단위 안내, 선택 표시(config) ≠ 버튼 비활성(이력).
//   D4: preview 의 실제 before(config)와 floor-only 유효/무시.
//   D5: 엔진 값은 기존 읽기 RPC 의 공통 정책 필드로.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	strategyopt "github.com/JungHoonGhae/tossinvest-cli/internal/optimization"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/settingmeta"
)

const commonPolicyKey = "exit.common-policy"

// commonPolicyRuntimeReader 는 최적화 화면이 엔진에서 읽는 유일한 것(Runtime)만 가진 최소 권한 지역 인터페이스임.
type commonPolicyRuntimeReader interface {
	Runtime(context.Context) (positionpolicy.ManagementRuntime, error)
}

// exitPolicyReader 는 다음 기동 값을 읽는 데 필요한 config 읽기(Load)만 가진 최소 권한 지역 인터페이스임 — Save 없음.
type exitPolicyReader interface {
	Load() (config.ExitPolicy, error)
}

// adoptionSettingsReader 는 floor-only 판정에 필요한 편입 설정 읽기(Load)만 가진 최소 권한 지역 인터페이스임 — Save 없음.
type adoptionSettingsReader interface {
	Load() (config.Adoption, string, error)
}

// commonPolicyValue 는 세 출처 중 한 곳의 공통 정책 값임. Known=false 면 Reason 이 모르는 사유,
// Refused 가 있으면 값은 있으나 쓸 수 없는 값(config 거부 · 엔진 미등록)이고 그 화면 문구임.
type commonPolicyValue struct {
	ID      string
	Known   bool
	Reason  string
	Refused string
	// Absent 는 이력에 이 키가 없음(처음이거나 공통 정책 없는 버전으로 되돌린 뒤)임 — 「빈 값 선택」과 다름(gstack S1).
	Absent bool
}

func unknownCommonPolicy(reason string) commonPolicyValue {
	return commonPolicyValue{Reason: reason}
}

// comparable 은 비교 안내에 쓸 수 있는 값인지임 — 모르는 값과 거부된 config 값은 비교하지 않음.
func (v commonPolicyValue) comparable() bool { return v.Known && v.Refused == "" }

// configCommonPolicyValue 는 config 원문 값을 trim 해 화면 값으로 바꿈. 미등록 ID 는 선택으로 그리지 않고 거부로 표시함.
func configCommonPolicyValue(raw config.ExitPolicy) commonPolicyValue {
	value := commonPolicyValue{ID: strings.TrimSpace(raw.CommonPolicy), Known: true}
	if raw.Rejected != "" {
		value.Refused = "거부됨 — " + raw.Rejected
	}
	return value
}

// loadConfigCommonPolicy 는 config seam 에서 다음 기동 값을 읽음. 미배선 · 읽기 실패는 「알 수 없음」 사유가 됨.
func loadConfigCommonPolicy(seam exitPolicyReader) commonPolicyValue {
	if seam == nil {
		return unknownCommonPolicy("config seam 미배선")
	}
	raw, err := seam.Load()
	if err != nil {
		return unknownCommonPolicy(err.Error())
	}
	return configCommonPolicyValue(raw)
}

// engineCommonPolicy 는 실행 중 엔진이 기동 때 읽은 값을 읽기 RPC 로 가져옴. 필드를 모르는 옛 엔진은 Known=false 로 옴.
func engineCommonPolicy(ctx context.Context, reader commonPolicyRuntimeReader) commonPolicyValue {
	if reader == nil {
		return unknownCommonPolicy("엔진 조회 미배선")
	}
	runtime, err := reader.Runtime(ctx)
	if err != nil {
		return unknownCommonPolicy(err.Error())
	}
	if !runtime.CommonPolicyKnown {
		return unknownCommonPolicy("엔진이 공통 정책을 알려 주지 않음(옛 엔진)")
	}
	value := commonPolicyValue{ID: strings.TrimSpace(runtime.CommonPolicy), Known: true}
	if _, ok := exitpolicy.CommonPolicyByID(value.ID); value.ID != "" && !ok {
		value.Refused = "미등록 정책 — " + value.ID
	}
	return value
}

// 아래 둘은 넓은 seam 을 좁은 지역 인터페이스로만 넘김(nil 인터페이스는 nil 로 바뀜).
func (c *Console) commonPolicyRuntime() commonPolicyRuntimeReader { return c.opts.PositionPolicies }

func (c *Console) adoptionReader() adoptionSettingsReader { return c.opts.Settings }

// commonPolicyDisplay 는 값을 화면 문구로 — 빈칸 · 영값 대신 모름 · 거부 사유, 빈 ID 는 기존 RATCHET 문구(empty).
func commonPolicyDisplay(v commonPolicyValue, empty string, options []settingmeta.Option) string {
	switch {
	case !v.Known:
		return "알 수 없음 — " + v.Reason
	case v.Refused != "":
		return v.Refused
	case v.ID == "":
		return empty
	}
	return displayOption(v.ID, settingmeta.State{}, options)
}

// commonPolicyName 은 안내 문장 안의 짧은 이름임(빈 값 = 공통 정책 없음).
func commonPolicyName(id string) string {
	if id == "" {
		return "없음(기존 RATCHET)"
	}
	return id
}

// floorOnlyLine 은 policy(적용 뒤 또는 다음 기동 값)에서 편입 floor-only 토글이 유효인지 무시되는지를 엔진과 같은 규칙으로 말함.
func floorOnlyLine(reader adoptionSettingsReader, policy commonPolicyValue) string {
	if reader == nil {
		return "floor-only 알 수 없음 — 편입 설정 seam 미배선"
	}
	if !policy.comparable() {
		return "floor-only 알 수 없음 — 공통 정책 값을 모름"
	}
	adoption, verdict, err := reader.Load()
	switch {
	case err != nil:
		return "floor-only 알 수 없음 — " + err.Error()
	case verdict != "":
		// 엔진은 거부된 편입 블록을 0 으로 둠 — 토글도 효과 없음.
		return "편입 설정 거부 — 토글 무효"
	case !adoption.Enabled:
		return "편입 꺼짐 — 해당 없음"
	case !adoption.FloorOnlyExit:
		return "floor-only 꺼짐 — 해당 없음"
	}
	if reason := adoption.FloorOnlyIgnoredReason(policy.ID); reason != "" {
		return "floor-only 무시 — " + reason
	}
	return "floor-only 유효 — 새 편입은 부분익절 없이 " + policy.ID + " 의 보호선 사본을 씀"
}

// commonPolicyButtonLabel 은 선택 표시(config) × 비활성(이력 desired) 2×2 의 버튼 문구임.
func commonPolicyButtonLabel(selected, disabled bool) string {
	switch {
	case selected && disabled:
		return "현재 적용됨"
	case selected:
		return "다음 기동 값 — 콘솔 선택과 맞추기 위해 적용"
	case disabled:
		return "이미 콘솔 선택"
	}
	return "이 preset 선택 · 미리보기"
}

// commonPolicyDisabledReason 은 비활성 버튼 옆에 두는 「왜 막혔는지」 한 문장임(버튼의 aria-describedby 대상, gstack N2).
func commonPolicyDisabledReason(selected bool) string {
	if selected {
		return "이력 desired 와 다음 기동 값이 모두 이 정책이다 — 적용할 변경이 없음"
	}
	return "이 정책은 이미 콘솔 선택이다 — 엔진에 넣으려면 먼저 다음 기동 값을 적용"
}

// commonPolicyNotices 는 쌍 단위 안내임 — 비교에 낀 두 값을 다 알 때만 냄.
func commonPolicyNotices(desired commonPolicyValue, cfg commonPolicyValue, engine commonPolicyValue) []string {
	var out []string
	if cfg.comparable() && engine.Known && cfg.ID != engine.ID {
		out = append(out, "다음 엔진 기동부터 적용 — 사람의 재기동뿐 아니라 자동 재시작·이미지 배포도 기동이다. "+
			"엔진 정지 동안 손절 없음, 사람이 재기동한다면 두 시장 닫힌 창에서.")
	}
	// 이력에 키가 없으면 비교할 콘솔 선택이 없음 — config 가 엔진의 권위(D1)이므로 두 단계 안내를 내지 않음.
	if desired.Known && !desired.Absent && cfg.comparable() && desired.ID != cfg.ID {
		first := "먼저 " + cfg.ID + " 를 적용해 맞춘 뒤"
		if cfg.ID == "" {
			first = "먼저 공통 정책 없는 버전으로 되돌리기를 적용해 맞춘 뒤"
		}
		out = append(out, fmt.Sprintf("콘솔 선택(%s)과 다음 기동 값(%s)이 다름 — %s 를 엔진에 넣으려면 %s %s 를 적용(두 단계).",
			commonPolicyName(desired.ID), commonPolicyName(cfg.ID), commonPolicyName(desired.ID), first, commonPolicyName(desired.ID)))
	}
	return out
}

// fillCommonPolicy 는 /optimization 의 정책 타일 · 필드 행 · 안내 · floor-only 한 줄을 세 값으로 채움.
// config 값은 handleOptimization 이 이미 읽은 LegacyCurrent/LegacyLoadErr 를 씀(두 번 읽지 않음).
func (c *Console) fillCommonPolicy(ctx context.Context, page *optimizationPage) {
	cfg := configCommonPolicyValue(page.LegacyCurrent)
	switch {
	case c.opts.ExitPolicies == nil:
		cfg = unknownCommonPolicy("config seam 미배선")
	case page.LegacyLoadErr != "":
		cfg = unknownCommonPolicy(page.LegacyLoadErr)
	}
	desired := unknownCommonPolicy("최적화 이력을 읽지 못함")
	if page.LifecycleReady {
		id, ok := page.Snapshot.Desired[commonPolicyKey]
		desired = commonPolicyValue{ID: strings.TrimSpace(id), Known: true, Absent: !ok}
	}
	engine := engineCommonPolicy(ctx, c.commonPolicyRuntime())

	selected := selectedCommonPolicy(cfg)
	for _, policy := range exitpolicy.RegisteredCommonPolicies() {
		isSelected := selected != "" && policy.ID == selected
		// 비활성 기준은 이력 desired — store preview 가 같은 값을 거절하는 규칙과 같음.
		disabled := desired.Known && policy.ID == desired.ID
		view := optimizationPolicyView{CommonPolicy: policy, Selected: isSelected,
			Disabled: disabled, ButtonLabel: commonPolicyButtonLabel(isSelected, disabled)}
		if disabled {
			view.DisabledReason = commonPolicyDisabledReason(isSelected)
		}
		page.Policies = append(page.Policies, view)
	}
	for i := range page.Fields {
		field := &page.Fields[i]
		if field.Key != commonPolicyKey {
			continue
		}
		field.CommonPolicy = true
		if desired.Absent {
			field.Desired = "콘솔에서 선택한 적 없음 — 이력에 이 키 없음(처음이거나 공통 정책 없는 버전으로 되돌린 뒤)"
		}
		field.NextStart = commonPolicyDisplay(cfg, field.Default, field.Options)
		if cfg.Refused != "" {
			// 미등록 ID 를 고치는 길을 말함(gstack N4) — 등록 정책을 적용하면 훅이 이 값을 덮어씀.
			field.NextStart += " — 다른 정책을 적용하면 config 가 덮어써진다"
		}
		// 이 키의 스냅숏 effective 는 늘 descriptor 대체값이었음 — 엔진이 실제로 쓰는 값으로 바꿈.
		field.Effective = commonPolicyDisplay(engine, field.Default, field.Options)
	}
	page.CommonPolicyNotices = commonPolicyNotices(desired, cfg, engine)
	page.CommonPolicyFloorOnly = floorOnlyLine(c.adoptionReader(), cfg)
}

// commonPolicyCommitHook 은 적용 commit 직전에 결과 desired 를 config 에 한 번 저장하는 훅임. seam 미배선이면 nil(훅 없음).
func commonPolicyCommitHook(seam ExitPolicySettings) func(strategyopt.Snapshot) error {
	if seam == nil {
		return nil
	}
	return func(next strategyopt.Snapshot) error {
		// shortcut: 등록 키가 exit.common-policy 하나뿐이라 변경 집합을 보지 않고 늘 저장함 — 다른 키가 생기면 이 키가 바뀐 적용에서만 저장하게 바꿀 것.
		// 불변식: Save 한 번 뒤 아무것도 하지 않음. 「훅 오류면 config 불변」은 Save 가 원자 rename 전에만 실패한다는 사실에 기댐.
		return seam.Save(config.ExitPolicy{CommonPolicy: strings.TrimSpace(next.Desired[commonPolicyKey])})
	}
}

// commonPolicyApplyNotice 는 적용 결과 안내임. 재전송은 「저장됨」을 말하지 않고, seam 미배선은 엔진에 닿지 않았음을 말함.
func (c *Console) commonPolicyApplyNotice(result strategyopt.ApplyResult) string {
	notice := fmt.Sprintf("적용됨 — desired v%d / effective v%d · audit %s. LIVE·lane·gate·기존 포지션은 그대로다.",
		result.Snapshot.Version, result.Snapshot.EffectiveVersion, result.Snapshot.AuditID)
	switch {
	case result.Replayed:
		return notice + " 이미 적용된 요청 — 다시 저장하지 않음."
	case c.opts.ExitPolicies == nil:
		return notice + " config seam 미배선 — 엔진에 닿지 않음."
	}
	saved := commonPolicyValue{ID: strings.TrimSpace(result.Snapshot.Desired[commonPolicyKey]), Known: true}
	return notice + " config 저장됨 — 다음 엔진 기동부터 신규 관리 포지션에 적용. " + floorOnlyLine(c.adoptionReader(), saved)
}

// writeCommonPolicyCommitError 는 적용 훅의 두 실패를 500 으로 구분해 그림. 다른 오류면 false(기존 거절 경로로).
func (c *Console) writeCommonPolicyCommitError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, strategyopt.ErrExternalCommitFailed):
		c.refuse(w, http.StatusInternalServerError, "config 저장 실패 — 적용되지 않음",
			"최적화 이력 불변, 엔진에 닿지 않음. 사유: "+err.Error()+" 다시 시도하라.")
	case errors.Is(err, strategyopt.ErrCommitAfterExternal):
		// 기본 거절 문구 「아무것도 변경되지 않았다」는 여기서 거짓임 — config 는 이미 바뀌었을 수 있음.
		c.renderHTML(w, http.StatusInternalServerError, "optimization-commit-after-external",
			struct{ Detail string }{err.Error()}, consoleHTMLCSP)
	default:
		return false
	}
	return true
}

// commonPolicyPreview 는 preview 화면의 읽기 전용 두 줄임: 실제로 바뀌는 before(config)와 after 의 floor-only.
type commonPolicyPreview struct {
	Before          string
	ConfigUnchanged bool
	FloorOnly       string
}

// commonPolicyPreviewFor 는 공통 정책 키가 든 preview 에만 값을 만듦(그 밖에는 nil — 화면에 줄 없음).
func (c *Console) commonPolicyPreviewFor(preview strategyopt.Preview) *commonPolicyPreview {
	for _, change := range preview.Changes {
		if change.Key != commonPolicyKey {
			continue
		}
		cfg := loadConfigCommonPolicy(c.opts.ExitPolicies)
		after := commonPolicyValue{ID: strings.TrimSpace(change.AfterOptionID), Known: true}
		before := commonPolicyDisplay(cfg, commonPolicyName(""), nil)
		if cfg.comparable() && cfg.ID != "" {
			before = cfg.ID
		}
		return &commonPolicyPreview{Before: before,
			ConfigUnchanged: cfg.comparable() && cfg.ID == after.ID,
			FloorOnly:       floorOnlyLine(c.adoptionReader(), after)}
	}
	return nil
}
