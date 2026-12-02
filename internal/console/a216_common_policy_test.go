package console

// a216 — 콘솔 최적화 적용이 config 에 닿고(D2), 화면이 이력 desired · config · 엔진 값을 구분하며(D3), preview 가 실제
// before 와 floor-only 를 보여 줌(D4). 시험 1~6 은 실제 *optimization.Store(임시 DB)와 실제 config 파일(임시)로 돎.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	strategyopt "github.com/JungHoonGhae/tossinvest-cli/internal/optimization"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
	"golang.org/x/net/html"
)

// a216FileExitPolicies 는 생산 seam 처럼 실제 config 파일을 읽고 쓰는 시험 seam 임(audit 없음). 저장 인자를 기록하고 실패를 주입함.
type a216FileExitPolicies struct {
	mu       sync.Mutex
	svc      *config.Service
	path     string
	saves    []string
	failSave error
}

func newA216FileExitPolicies(t *testing.T, initial string) *a216FileExitPolicies {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if initial != "" {
		// 공백이 든 값도 Save 를 거치지 않고 파일에 직접 씀(시험 7 — 읽기 쪽 trim).
		raw := `{"engine":{"exit_policy":{"common_policy":"` + initial + `"}}}`
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &a216FileExitPolicies{svc: config.NewService(path), path: path}
}

func (f *a216FileExitPolicies) Load() (config.ExitPolicy, error) {
	return f.svc.LoadRawEngineExitPolicy()
}

func (f *a216FileExitPolicies) Save(value config.ExitPolicy) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.saves = append(f.saves, value.CommonPolicy)
	if f.failSave != nil {
		return f.failSave
	}
	return f.svc.SaveEngineExitPolicy(value)
}

func (f *a216FileExitPolicies) saved() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.saves...)
}

func (f *a216FileExitPolicies) onDisk(t *testing.T) string {
	t.Helper()
	value, err := f.svc.LoadRawEngineExitPolicy()
	if err != nil {
		t.Fatal(err)
	}
	return value.CommonPolicy
}

type a216Fixture struct {
	h     *dashboardHarness
	store *strategyopt.Store
	clk   *clock.Fake
}

func newA216Fixture(t *testing.T, seam ExitPolicySettings, tweak ...func(*Options)) a216Fixture {
	t.Helper()
	store, clk := newReviewOptimizationStore(t)
	h := newDashboardHarness(t, append([]func(*Options){func(o *Options) {
		o.Optimization = store
		if seam != nil {
			o.ExitPolicies = seam
		}
	}}, tweak...)...)
	h.authenticate(t)
	return a216Fixture{h: h, store: store, clk: clk}
}

func (f a216Fixture) version(t *testing.T) uint64 {
	t.Helper()
	view, err := f.store.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return view.Snapshot.Version
}

// preview 는 화면과 같은 POST 로 preview 를 만들고 capability 를 돌려줌.
func (f a216Fixture) preview(t *testing.T, option string) (string, string) {
	t.Helper()
	resp := f.h.post(t, "/optimization/exit-policy", url.Values{
		"csrf": {f.h.csrf}, "base_version": {strconv.FormatUint(f.version(t), 10)}, "category": {"exit-protection"},
		"setting_key": {"exit.common-policy"}, "option_id": {option},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("preview %s status=%d", option, resp.StatusCode)
	}
	page := body(t, resp)
	return previewCapabilityFromHTML(t, page), page
}

func (f a216Fixture) apply(t *testing.T, capability string) *http.Response {
	t.Helper()
	return f.h.post(t, "/optimization/exit-policy", url.Values{
		"csrf": {f.h.csrf}, "action": {"apply"}, "capability": {capability}, "confirm": {"yes"},
	})
}

// storeApply 는 훅 없이 store 에 직접 적용해 이력 desired 만 만듦(config 무접촉).
func (f a216Fixture) storeApply(t *testing.T, option string) {
	t.Helper()
	preview, err := f.store.Preview(context.Background(), strategyopt.PreviewRequest{
		BaseVersion: f.version(t), Category: strategyopt.CategoryExitProtection,
		Changes: map[string]string{"exit.common-policy": option},
		Source:  strategyopt.SourceServerPreset, Reason: strategyopt.ReasonServerPreset,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.clk.Advance(3 * time.Second)
	if _, err := f.store.Apply(context.Background(), strategyopt.ApplyRequest{Capability: preview.Capability, Confirmed: true}); err != nil {
		t.Fatal(err)
	}
}

type a216Button struct {
	disabled bool
	text     string
}

// a216Buttons 는 공통 정책 preset 폼마다 option_id → 버튼 상태 · 문구를 읽음.
func a216Buttons(t *testing.T, page string) map[string]a216Button {
	t.Helper()
	out := map[string]a216Button{}
	for _, form := range a175FormsForAction(a175HTML(t, page), "/optimization/exit-policy") {
		options := nodesByAttribute(form, "input", "name", "option_id")
		buttons := nodesByName(form, "button")
		if len(options) != 1 || len(buttons) != 1 {
			continue
		}
		option, _ := htmlAttribute(options[0], "value")
		_, disabled := htmlAttribute(buttons[0], "disabled")
		out[option] = a216Button{disabled: disabled, text: strings.TrimSpace(a175ElementText(buttons[0]))}
	}
	return out
}

// a216FieldText 는 공통 정책 필드 행(dl.setting-values)의 dt→dd 글자를 읽고, 세 값 행이 비어 있으면 실패함.
func a216FieldText(t *testing.T, page string) map[string]string {
	t.Helper()
	out := map[string]string{}
	doc := a175HTML(t, page)
	for _, dl := range a175NodesByClass(doc, "dl", "setting-values") {
		var term string
		walkHTML(dl, func(node *html.Node) {
			if node.Type != html.ElementNode {
				return
			}
			switch node.Data {
			case "dt":
				term = strings.TrimSpace(a175ElementText(node))
			case "dd":
				text := strings.TrimSpace(a175ElementText(node))
				// 빈칸 금지는 이 change 가 그리는 세 값 행에만 검사함(다른 행은 기존 화면 계약).
				if text == "" && (strings.Contains(term, "Desired") || strings.Contains(term, "Effective") || strings.Contains(term, "다음 기동 값")) {
					t.Errorf("field row %q renders an empty value", term)
				}
				out[term] = text
			}
		})
	}
	return out
}

const (
	a216RestartNotice  = "다음 엔진 기동부터 적용"
	a216MismatchNotice = "두 단계"
)

// 시험 1: 적용 성공 → 훅에서 Save 정확히 1 회(결과 desired), preview 단계 Save 0, 결과 안내에 config 저장 · floor-only 한 줄.
func TestA216ApplySavesTheConfigExactlyOnce(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	f := newA216Fixture(t, seam)
	capability, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	if got := seam.saved(); len(got) != 0 {
		t.Fatalf("preview saved the config: %v", got)
	}
	f.clk.Advance(3 * time.Second)
	resp := f.apply(t, capability)
	page := body(t, resp)
	if resp.StatusCode != http.StatusOK || f.version(t) != 2 {
		t.Fatalf("apply status=%d version=%d", resp.StatusCode, f.version(t))
	}
	if got := seam.saved(); len(got) != 1 || got[0] != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("saves=%q, want exactly [%s]", got, exitpolicy.CommonLadderHybrid50)
	}
	if got := seam.onDisk(t); got != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("config on disk=%q", got)
	}
	for _, want := range []string{"config 저장됨 — 다음 엔진 기동부터 신규 관리 포지션에 적용", "floor-only"} {
		if !strings.Contains(page, want) {
			t.Errorf("result notice lacks %q", want)
		}
	}
}

// 시험 2: 대기 전 · 미확인 · 만료 · CSRF 누락 · GET · 재전송은 Save 0, 재전송 안내는 「저장됨」을 말하지 않음.
func TestA216RefusedAndReplayedAppliesNeverSave(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	f := newA216Fixture(t, seam)
	capability, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	if resp := f.apply(t, capability); resp.StatusCode != http.StatusTooEarly {
		t.Fatalf("too early status=%d", resp.StatusCode)
	}
	f.clk.Advance(3 * time.Second)
	if resp := f.h.post(t, "/optimization/exit-policy", url.Values{"csrf": {f.h.csrf}, "action": {"apply"},
		"capability": {capability}, "confirm": {"no"}}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unconfirmed status=%d", resp.StatusCode)
	}
	f.h.post(t, "/optimization/exit-policy", url.Values{"action": {"apply"}, "capability": {capability}, "confirm": {"yes"}})
	if resp := f.h.get(t, "/optimization/exit-policy"); resp.StatusCode == http.StatusOK && resp.Request.URL.Path == "/optimization/exit-policy" {
		t.Fatalf("GET reached the save route")
	}
	if got := seam.saved(); len(got) != 0 || f.version(t) != 1 {
		t.Fatalf("refused requests saved %v / version %d", got, f.version(t))
	}
	f.apply(t, capability)
	replay := body(t, f.apply(t, capability))
	if got := seam.saved(); len(got) != 1 {
		t.Fatalf("replay saved again: %v", got)
	}
	if !strings.Contains(replay, "이미 적용된 요청 — 다시 저장하지 않음") || strings.Contains(replay, "config 저장됨") {
		t.Fatalf("replay notice must say nothing was saved again")
	}
	expiring, _ := f.preview(t, exitpolicy.CommonLadderBalanced)
	f.clk.Advance(6 * time.Minute)
	if resp := f.apply(t, expiring); resp.StatusCode != http.StatusGone {
		t.Fatalf("expired status=%d", resp.StatusCode)
	}
	if got := seam.saved(); len(got) != 1 {
		t.Fatalf("expired apply saved: %v", got)
	}
}

// 시험 3: Save 실패 → 500 · 「config 저장 실패 — 적용되지 않음」 · 이력 버전 불변 · config 불변.
func TestA216SaveFailureFailsTheApplyWith500(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	seam.failSave = errors.New("disk full")
	f := newA216Fixture(t, seam)
	capability, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	f.clk.Advance(3 * time.Second)
	resp := f.apply(t, capability)
	page := body(t, resp)
	if resp.StatusCode != http.StatusInternalServerError || !strings.Contains(page, "config 저장 실패 — 적용되지 않음") ||
		!strings.Contains(page, "disk full") {
		t.Fatalf("status=%d, want 500 with the save failure and its cause", resp.StatusCode)
	}
	if f.version(t) != 1 || seam.onDisk(t) != "" {
		t.Fatalf("a failed save left version %d / config %q", f.version(t), seam.onDisk(t))
	}
}

// 시험 4: 공통 정책이 없던 버전으로 되돌리기 → Save 1 회, 빈 값.
func TestA216RollbackSavesTheEmptyValue(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	f := newA216Fixture(t, seam)
	capability, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	f.clk.Advance(3 * time.Second)
	f.apply(t, capability)
	resp := f.h.post(t, "/optimization/exit-policy", url.Values{"csrf": {f.h.csrf}, "action": {"rollback-preview"},
		"base_version": {"2"}, "target_version": {"1"}, "category": {"exit-protection"}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rollback preview status=%d", resp.StatusCode)
	}
	rollback := previewCapabilityFromHTML(t, body(t, resp))
	f.clk.Advance(3 * time.Second)
	if resp := f.apply(t, rollback); resp.StatusCode != http.StatusOK {
		t.Fatalf("rollback apply status=%d", resp.StatusCode)
	}
	if got := seam.saved(); len(got) != 2 || got[1] != "" || seam.onDisk(t) != "" {
		t.Fatalf("saves=%q disk=%q, want the rollback to save the empty value once", got, seam.onDisk(t))
	}
}

// 시험 5: 같은 base 의 두 적용 → 하나만 성공(CAS), Save 1 회.
func TestA216SecondApplyOnTheSameBaseSavesNothing(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	f := newA216Fixture(t, seam)
	first, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	second, _ := f.preview(t, exitpolicy.CommonLadderBalanced)
	f.clk.Advance(3 * time.Second)
	if resp := f.apply(t, first); resp.StatusCode != http.StatusOK {
		t.Fatalf("first apply status=%d", resp.StatusCode)
	}
	if resp := f.apply(t, second); resp.StatusCode != http.StatusPreconditionFailed {
		t.Fatalf("second apply status=%d, want 412", resp.StatusCode)
	}
	if got := seam.saved(); len(got) != 1 || got[0] != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("saves=%q", got)
	}
}

// 시험 6: config seam 미배선 → 적용은 성공하고 안내가 엔진에 닿지 않았음을 말함.
func TestA216UnwiredSeamAppliesAndSaysItDidNotReachTheEngine(t *testing.T) {
	f := newA216Fixture(t, nil)
	capability, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	f.clk.Advance(3 * time.Second)
	resp := f.apply(t, capability)
	page := body(t, resp)
	if resp.StatusCode != http.StatusOK || f.version(t) != 2 || !strings.Contains(page, "config seam 미배선 — 엔진에 닿지 않음") {
		t.Fatalf("status=%d version=%d, want success with the unwired notice", resp.StatusCode, f.version(t))
	}
}

// 시험 7: 이력 BALANCED · config " HYBRID_50 "(공백) → 선택 표시 = HYBRID_50, HYBRID_50 버튼 활성, BALANCED 버튼 비활성, 요약 = HYBRID_50.
func TestA216TilesSelectTheConfigAndDisableTheHistoryChoice(t *testing.T) {
	seam := newA216FileExitPolicies(t, " "+exitpolicy.CommonLadderHybrid50+" ")
	f := newA216Fixture(t, seam)
	f.storeApply(t, exitpolicy.CommonLadderBalanced)
	page := f.h.page(t, "/optimization?category=exit-protection")
	buttons := a216Buttons(t, page)
	want := map[string]a216Button{
		exitpolicy.CommonLadderHybrid50: {false, "다음 기동 값 — 콘솔 선택과 맞추기 위해 적용"},
		exitpolicy.CommonLadderBalanced: {true, "이미 콘솔 선택 — 엔진에 넣으려면 먼저 다음 기동 값을 적용"},
		exitpolicy.CommonLadderRunner:   {false, "이 preset 선택 · 미리보기"},
	}
	for option, expected := range want {
		if got := buttons[option]; got != expected {
			t.Errorf("button %s = %+v, want %+v", option, got, expected)
		}
	}
	// 리뷰 P2-4: 비활성 버튼의 이유는 버튼 밖 글로도 있어 키보드 · 스크린리더가 닿음(활성 버튼에는 없음).
	for _, form := range a175FormsForAction(a175HTML(t, page), "/optimization/exit-policy") {
		options := nodesByAttribute(form, "input", "name", "option_id")
		if len(options) != 1 {
			continue
		}
		option, _ := htmlAttribute(options[0], "value")
		reasons := a175NodesByClass(form, "p", "policy-disabled-reason")
		if disabled := want[option].disabled; disabled != (len(reasons) == 1) ||
			(disabled && strings.TrimSpace(a175ElementText(reasons[0])) != want[option].text) {
			t.Errorf("form %s disabled=%v reason paragraphs=%d", option, disabled, len(reasons))
		}
	}
	if got := strings.Count(page, "현재 선택(config · 다음 기동 값)"); got != 1 {
		t.Errorf("selected tile headers=%d, want 1", got)
	}
	if !strings.Contains(page, a216MismatchNotice) {
		t.Error("history ≠ config has no two-step notice")
	}
	summary := f.h.page(t, pathSettingsStrategy)
	if !strings.Contains(summary, "공통 익절 정책 "+exitpolicy.CommonLadderHybrid50) {
		t.Error("settings summary does not show the config value")
	}
	// 이력과 config 가 같으면 그 타일은 「현재 적용됨」(선택 · 비활성).
	same := newA216Fixture(t, newA216FileExitPolicies(t, exitpolicy.CommonLadderBalanced))
	same.storeApply(t, exitpolicy.CommonLadderBalanced)
	if got := a216Buttons(t, same.h.page(t, "/optimization?category=exit-protection"))[exitpolicy.CommonLadderBalanced]; got != (a216Button{true, "현재 적용됨"}) {
		t.Errorf("history = config tile = %+v, want disabled 현재 적용됨", got)
	}
}

// 시험 8(모름 · 거부 갈래): 모르는 값이 낀 비교 안내는 내지 않고, 그 값의 행은 「알 수 없음 — 사유」, 미등록 config 는 「거부됨」으로
// 그림(선택 표시 없음). 단언은 페이지 전체가 아니라 행 · 요소 단위임(리뷰 P1-1).
func TestA216UnknownAndRejectedValuesNeverDriveANotice(t *testing.T) {
	hybrid := "하이브리드 50 · " + exitpolicy.CommonLadderHybrid50
	knownRatchet := &fakePositionPolicyCommander{runtime: positionpolicy.ManagementRuntime{EffectiveKnown: true, CommonPolicyKnown: true}}
	for _, tc := range []struct {
		name                   string
		seam                   func(t *testing.T) ExitPolicySettings
		runtime                PositionPolicyCommander
		settings               *fakeSettings
		wantConfig, wantEngine string
		wantFloor, wantSummary string
		noSelected             bool
	}{
		{name: "engine unwired", seam: a216Config(exitpolicy.CommonLadderHybrid50),
			wantConfig: hybrid, wantEngine: "알 수 없음 — 엔진 조회 미배선"},
		{name: "old engine", seam: a216Config(exitpolicy.CommonLadderHybrid50),
			runtime:    &fakePositionPolicyCommander{runtime: positionpolicy.ManagementRuntime{EffectiveKnown: true}},
			wantConfig: hybrid, wantEngine: "알 수 없음 — 엔진이 공통 정책을 알려 주지 않음(옛 엔진)"},
		{name: "engine error", seam: a216Config(exitpolicy.CommonLadderHybrid50),
			runtime:    &fakePositionPolicyCommander{runtimeError: errors.New("engine socket gone")},
			wantConfig: hybrid, wantEngine: "알 수 없음 — engine socket gone"},
		{name: "config unwired", seam: func(*testing.T) ExitPolicySettings { return nil }, runtime: knownRatchet,
			wantConfig: "알 수 없음 — config seam 미배선", wantEngine: "기존 RATCHET 유지",
			wantSummary: "알 수 없음 — config seam 미배선", noSelected: true},
		{name: "config load error", seam: a216BrokenConfig, runtime: knownRatchet,
			wantConfig: "알 수 없음 — config:", wantEngine: "기존 RATCHET 유지", wantSummary: "알 수 없음 — config:", noSelected: true},
		{name: "config rejected with adoption wired", seam: a216Config("BOGUS_POLICY"),
			settings:   &fakeSettings{block: config.Adoption{Enabled: true, DefaultStopPct: .03, FloorOnlyExit: true}},
			wantConfig: "거부됨 —", wantEngine: "알 수 없음 — 엔진 조회 미배선",
			wantFloor: "floor-only 알 수 없음 — 공통 정책 값을 모름", wantSummary: "거부됨 —", noSelected: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newA216Fixture(t, tc.seam(t), func(o *Options) {
				if tc.runtime != nil {
					o.PositionPolicies = tc.runtime
				}
				if tc.settings != nil {
					o.Settings = tc.settings
				}
			})
			f.storeApply(t, exitpolicy.CommonLadderHybrid50)
			page := f.h.page(t, "/optimization?category=exit-protection")
			fields := a216FieldText(t, page)
			if got := fields["다음 기동 값(config)"]; !strings.HasPrefix(got, tc.wantConfig) {
				t.Errorf("next-start row = %q, want prefix %q", got, tc.wantConfig)
			}
			if got := fields["실행 중 엔진 값 · Effective"]; !strings.HasPrefix(got, tc.wantEngine) {
				t.Errorf("engine row = %q, want prefix %q", got, tc.wantEngine)
			}
			if strings.Contains(page, a216RestartNotice) || strings.Contains(page, a216MismatchNotice) {
				t.Error("an unknown or rejected value produced a comparison notice")
			}
			if tc.wantFloor != "" {
				floor := a175NodesByClass(a175HTML(t, page), "p", "common-policy-floor-only")
				if len(floor) != 1 || !strings.Contains(a175ElementText(floor[0]), tc.wantFloor) {
					t.Errorf("floor-only line lacks %q", tc.wantFloor)
				}
			}
			if tc.noSelected && strings.Contains(page, "현재 선택(config · 다음 기동 값)") {
				t.Error("an unknown or rejected config value was drawn as the selection")
			}
			if tc.wantSummary != "" {
				if got := a216OptimizationSummary(t, f.h.page(t, pathSettingsStrategy)); !strings.HasPrefix(got, tc.wantSummary) {
					t.Errorf("settings summary = %q, want prefix %q", got, tc.wantSummary)
				}
			}
		})
	}
}

// 이력을 읽지 못하면(이력 desired 모름) 두 단계 안내는 없고, config 와 엔진 값을 둘 다 알면 재기동 안내만 남음(리뷰 P2-2).
func TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice(t *testing.T) {
	h := newDashboardHarness(t, func(o *Options) {
		o.Optimization = failedOptimizationCommander{}
		o.ExitPolicies = newA216FileExitPolicies(t, exitpolicy.CommonLadderHybrid50)
		o.PositionPolicies = &fakePositionPolicyCommander{runtime: positionpolicy.ManagementRuntime{EffectiveKnown: true, CommonPolicyKnown: true}}
	})
	h.authenticate(t)
	page := h.page(t, "/optimization?category=exit-protection")
	if strings.Contains(page, a216MismatchNotice) {
		t.Error("an unread history produced the two-step notice")
	}
	if !strings.Contains(page, a216RestartNotice) {
		t.Error("config ≠ engine with both known lost the restart notice")
	}
}

// 리뷰 P2-1: 요청 ctx 가 취소돼도 콘솔 적용은 끝까지 감 — Save 1 회 + 이력 commit(갈림 없음).
func TestA216CanceledRequestStillCommitsTheSavedApply(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	f := newA216Fixture(t, seam)
	preview, err := f.store.Preview(context.Background(), strategyopt.PreviewRequest{
		BaseVersion: f.version(t), Category: strategyopt.CategoryExitProtection,
		Changes: map[string]string{"exit.common-policy": exitpolicy.CommonLadderHybrid50},
		Source:  strategyopt.SourceServerPreset, Reason: strategyopt.ReasonServerPreset,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.clk.Advance(3 * time.Second)
	form := url.Values{"csrf": {f.h.csrf}, "action": {"apply"}, "capability": {preview.Capability}, "confirm": {"yes"}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/optimization/exit-policy", strings.NewReader(form.Encode())).WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	f.h.Console.handleOptimizationSave(rec, req)
	if rec.Code != http.StatusSeeOther || f.version(t) != 2 {
		t.Fatalf("status=%d version=%d, want the apply committed despite the canceled request", rec.Code, f.version(t))
	}
	if got := seam.saved(); len(got) != 1 || seam.onDisk(t) != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("saves=%q disk=%q", got, seam.onDisk(t))
	}
}

func a216Config(value string) func(*testing.T) ExitPolicySettings {
	return func(t *testing.T) ExitPolicySettings { return newA216FileExitPolicies(t, value) }
}

func a216BrokenConfig(t *testing.T) ExitPolicySettings {
	seam := newA216FileExitPolicies(t, "")
	if err := os.WriteFile(seam.path, []byte(`{"engine":`), 0o600); err != nil {
		t.Fatal(err)
	}
	return seam
}

// a216OptimizationSummary 는 설정 「전략」 탭에서 최적화 진입점의 요약 글자를 읽음.
func a216OptimizationSummary(t *testing.T, page string) string {
	t.Helper()
	match := regexp.MustCompile(`data-entry-summary="최적화">([^<]*)<`).FindStringSubmatch(page)
	if match == nil {
		t.Fatal("no 최적화 entry summary")
	}
	return strings.TrimSpace(html.UnescapeString(match[1]))
}

// 시험 10: preview 가 실제 before(config)와 after 의 floor-only 유효/무시를 읽기 전용으로 보여 줌.
func TestA216PreviewShowsTheRealBeforeAndFloorOnly(t *testing.T) {
	floor := &fakeSettings{block: config.Adoption{Enabled: true, DefaultStopPct: .03, FloorOnlyExit: true}}
	seam := newA216FileExitPolicies(t, exitpolicy.CommonLadderHybrid50)
	f := newA216Fixture(t, seam, func(o *Options) { o.Settings = floor })
	_, balanced := f.preview(t, exitpolicy.CommonLadderBalanced)
	for _, want := range []string{"다음 기동 값(config) — 실제로 바뀌는 before", exitpolicy.CommonLadderHybrid50, "floor-only 무시"} {
		if !strings.Contains(balanced, want) {
			t.Errorf("BALANCED preview lacks %q", want)
		}
	}
	_, hybrid := f.preview(t, exitpolicy.CommonLadderHybrid50)
	for _, want := range []string{"config 불변 — 이력만 맞춤", "floor-only 유효"} {
		if !strings.Contains(hybrid, want) {
			t.Errorf("HYBRID_50 preview lacks %q", want)
		}
	}
	floor.verdict = "stop fraction refused"
	if _, page := f.preview(t, exitpolicy.CommonLadderBalanced); !strings.Contains(page, "편입 설정 거부 — 토글 무효") {
		t.Error("a refused adoption block is not shown as an invalid toggle")
	}
	floor.verdict = ""
	floor.block.Enabled = false
	if _, page := f.preview(t, exitpolicy.CommonLadderBalanced); !strings.Contains(page, "편입 꺼짐 — 해당 없음") {
		t.Error("disabled adoption is not shown as not applicable")
	}
	card := f.h.page(t, "/optimization?category=exit-protection")
	if !strings.Contains(card, "편입 꺼짐 — 해당 없음") {
		t.Error("the card lacks the floor-only line")
	}
}
