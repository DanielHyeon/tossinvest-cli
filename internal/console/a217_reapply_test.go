package console

// a217 — 종목별 관리 화면의 REAPPLY 노출 · preview(design §4-11, D7 · F4 · F9 · F10 · §8 · §9 · §10).
// 원장은 임시 경로의 합성 저널(공개 API 로 편입 · exit 행을 만듦), 엔진은 가짜 commander. 운영 저널 · config 무접근.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

// a217Commander 는 여러 행을 돌려주고, REAPPLY preview 에 설정한 Reapply 절을 실어 주는 가짜 엔진임.
type a217Commander struct {
	mu      sync.Mutex
	states  []positionpolicy.State
	reapply *positionpolicy.ReapplyPreview
	// lowerBaseline 이 있으면 하향 preview 가 그 시점의 다른 현재 보호선을 읽은 것처럼 함(gstack GS1).
	lowerBaseline string
	requests      []positionpolicy.Request
}

func (f *a217Commander) Runtime(context.Context) (positionpolicy.ManagementRuntime, error) {
	return positionpolicy.ManagementRuntime{}, nil
}

func (f *a217Commander) List(context.Context) ([]positionpolicy.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]positionpolicy.State(nil), f.states...), nil
}

func (f *a217Commander) Preview(_ context.Context, req positionpolicy.Request) (positionpolicy.Preview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, req)
	var before positionpolicy.State
	for _, state := range f.states {
		if state.PositionID == req.PositionID {
			before = state
		}
	}
	after := before
	after.Version++
	after.DesiredPolicyID, after.EffectivePolicyID = req.PolicyID, req.PolicyID
	preview := positionpolicy.Preview{Before: before, After: after, Action: req.Action, Reason: req.Reason,
		Capability: "cap-keep"}
	if f.reapply != nil {
		section := *f.reapply
		if req.LowersProtection() {
			section.LowerProtection, section.AppliedProtection = true, section.ComputedProtection
			if f.lowerBaseline != "" {
				section.Before.Baseline = f.lowerBaseline
			}
			preview.Capability = "cap-lower"
		}
		preview.Reapply = &section
	}
	return preview, nil
}

func (f *a217Commander) Apply(context.Context, positionpolicy.ApplyRequest) (positionpolicy.State, error) {
	return positionpolicy.State{}, positionpolicy.ErrCapabilityInvalid
}

// a217SeedAdopted 는 합성 저널에 편입 포지션 하나와 exit 행을 만들고 진행 값을 놓음. 위치 ID 를 돌려줌.
func a217SeedAdopted(t *testing.T, path, symbol, policyID, high, baseline string, rung int, quarantine bool) string {
	t.Helper()
	ctx := context.Background()
	j, err := journal.Open(ctx, journal.Options{Path: path,
		FSProber: journal.FixedFSProber(journal.FSInfo{Name: "ext4", Magic: journal.MagicExt})})
	if err != nil {
		t.Fatalf("journal.Open: %v", err)
	}
	defer j.Close()
	watermark, err := j.FillWatermark(ctx, symbol)
	if err != nil {
		t.Fatal(err)
	}
	fold, err := j.ApplyPositionAdjustment(ctx, journal.AdjustmentRequest{
		AccountRef: "acct-1", Market: "kr", Symbol: symbol, Kind: journal.AdjustmentExternal,
		ExpectedPrevQuantity: "0", ExpectedFillWatermark: watermark, NewQuantity: "10", NewAvgPrice: "9000",
		BrokerAsOf: "2026-12-01T00:00:00Z", Evidence: "a217 console fixture",
	})
	if err != nil {
		t.Fatalf("fold %s: %v", symbol, err)
	}
	if _, err := j.AdoptPosition(ctx, journal.AdoptionRequest{PositionID: fold.Position.ID, Symbol: symbol,
		Market: "kr", Quantity: "10", CostBasis: "9000", ObservedPrice: "10000", SyntheticStop: "9500",
		ObservedAt: "2026-12-01T00:00:00Z", ExitPolicyID: policyID}); err != nil {
		t.Fatalf("adopt %s: %v", symbol, err)
	}
	if _, err := j.OpenAdoptedExitState(ctx, fold.Position.ID); err != nil {
		t.Fatal(err)
	}
	if quarantine {
		if _, err := j.QuarantineExitSnapshot(ctx, fold.Position.ID, fold.Position.InstanceSeq,
			journal.QuarantineReasonAmbiguousRecovery, "a217 console fixture"); err != nil {
			t.Fatal(err)
		}
	}
	var rungValue any
	if rung >= 0 {
		rungValue = rung
	}
	execRawArgs(t, path, `UPDATE exit_states SET high_water=?, baseline_price=?, active_rung=? WHERE position_id=?`,
		high, baseline, rungValue, fold.Position.ID)
	return fold.Position.ID
}

func a217AdoptedState(id, symbol, policyID string) positionpolicy.State {
	return positionpolicy.State{PositionID: id, AccountRef: "acct-1", Market: "kr", Symbol: symbol,
		AdoptionGeneration: 1, Status: positionpolicy.StatusManaged, EffectivePolicyID: policyID,
		PositionState: "OPEN", ExitEligible: true, Provenance: positionpolicy.ProvenanceExternalAdoption,
		Eligibility: positionpolicy.EligibilityExternalLifecycle}
}

// a217RowHTML 은 종목 코드가 든 표 행 하나의 HTML 을 돌려줌.
func a217RowHTML(t *testing.T, page, symbol string) string {
	t.Helper()
	for _, row := range strings.Split(page, "<tr>") {
		if strings.Contains(row, "· "+symbol) {
			return row
		}
	}
	t.Fatalf("no row for %s", symbol)
	return ""
}

func a217Buttons(row string) []string {
	var out []string
	for _, match := range regexp.MustCompile(`aria-label="([^"]+) preview"`).FindAllStringSubmatch(row, -1) {
		out = append(out, match[1])
	}
	return out
}

// a217Label 은 화면 문구를 그대로 고정함(design D7 · §9 의 「보호선만 · 익절 없음(하이브리드 50 사본)」).
func a217Label(id string) string {
	return "지금 이 정책으로 바꾸기 · " + map[string]string{
		exitpolicy.CommonLadderBalanced: "균형형", exitpolicy.CommonLadderRunner: "러너형",
		exitpolicy.CommonLadderHybrid50:                 "하이브리드 50",
		exitpolicy.CommonLadderHybrid50AdoptedFloorOnly: "보호선만 · 익절 없음(하이브리드 50 사본)",
	}[id]
}

// design §4-11 · D7 · F9 · §8 · §9: 편입 행은 효과가 있는 REAPPLY 만, 거부될 버튼 대신 사유 한 줄, 엔진 진입 행은 정책 버튼 없음,
// OVERRIDE · INHERIT 버튼은 어디에도 없음, 빈 effective 는 「저장된 정책 없음」.
func TestA217PositionManagementDrawsOnlyEffectivePolicyCommands(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, journal.DBFileName)
	hybrid := a217SeedAdopted(t, path, "100001", exitpolicy.CommonLadderHybrid50, "10310", "10120", 1, false)
	passed := a217SeedAdopted(t, path, "100002", exitpolicy.CommonLadderHybrid50, "10700", "10380", 3, false)
	floorOnly := a217SeedAdopted(t, path, "100003", exitpolicy.CommonLadderHybrid50AdoptedFloorOnly, "10310", "10120", 1, false)
	ratchet := a217SeedAdopted(t, path, "100004", "", "10000", "9500", exitpolicy.NoRung, false)
	quarantined := a217SeedAdopted(t, path, "100005", exitpolicy.CommonLadderBalanced, "10000", "9500", exitpolicy.NoRung, true)
	engineEntry := positionpolicy.State{PositionID: "p-engine", AccountRef: "acct-1", Market: "kr", Symbol: "100006",
		AdoptionGeneration: 1, Status: positionpolicy.StatusManaged, PositionState: "OPEN", ExitEligible: true,
		Provenance: positionpolicy.ProvenanceEngineEntry, Eligibility: positionpolicy.EligibilityExitOnly}
	commander := &a217Commander{states: []positionpolicy.State{
		a217AdoptedState(hybrid, "100001", exitpolicy.CommonLadderHybrid50),
		a217AdoptedState(passed, "100002", exitpolicy.CommonLadderHybrid50),
		a217AdoptedState(floorOnly, "100003", exitpolicy.CommonLadderHybrid50AdoptedFloorOnly),
		a217AdoptedState(ratchet, "100004", ""),
		a217AdoptedState(quarantined, "100005", exitpolicy.CommonLadderBalanced),
		engineEntry,
	}}
	h := newDashboardHarness(t, func(options *Options) {
		options.PositionPolicies = commander
		options.JournalPath = path
	})
	h.authenticate(t)
	page := h.page(t, "/position-management")

	want := map[string][]string{
		"100001": {a217Label(exitpolicy.CommonLadderBalanced), a217Label(exitpolicy.CommonLadderRunner),
			a217Label(exitpolicy.CommonLadderHybrid50AdoptedFloorOnly), "자동관리 해제"},
		"100002": {a217Label(exitpolicy.CommonLadderRunner), a217Label(exitpolicy.CommonLadderHybrid50AdoptedFloorOnly), "자동관리 해제"},
		"100003": {a217Label(exitpolicy.CommonLadderRunner), "자동관리 해제"},
		"100004": {"자동관리 해제"},
		"100005": {"자동관리 해제"},
		"100006": nil,
	}
	for symbol, buttons := range want {
		row := a217RowHTML(t, page, symbol)
		if got := a217Buttons(row); strings.Join(got, "|") != strings.Join(buttons, "|") {
			t.Errorf("row %s buttons = %q, want %q", symbol, got, buttons)
		}
	}
	notes := map[string]string{
		"100002": "고점이 균형형 최종 익절 지점(+6.0%)을 넘어 재적용 불가 — 현재 정책 유지",
		"100003": "보호선만 사본 행 — 하이브리드 50 · 균형형으로는 되돌릴 수 없음(러너형 또는 해제 → 재편입만)",
		"100004": "재적용 불가 — 정책 ID 없는 RATCHET 편입 포지션은 해제 후 재편입",
		"100005": "재적용 불가 — 판정 격리 중(먼저 격리 해제)",
		"100006": "개시 때 정한 정책으로 끝까지 관리됨",
	}
	for symbol, note := range notes {
		// html/template 는 「+」를 &#43; 로 씀 — 브라우저가 보는 글로 풀어 비교함.
		if row := html.UnescapeString(a217RowHTML(t, page, symbol)); !strings.Contains(row, note) {
			t.Errorf("row %s lacks %q", symbol, note)
		}
	}
	if row := a217RowHTML(t, page, "100006"); !strings.Contains(row, "effective 저장된 정책 없음") {
		t.Errorf("engine-entry row with no saved policy does not say so")
	}
	// 어떤 행의 선택 token 도 OVERRIDE · INHERIT 를 싣지 않음.
	for _, match := range regexp.MustCompile(`name="action_token" value="([^".]+)\.`).FindAllStringSubmatch(page, -1) {
		raw, err := base64.RawURLEncoding.DecodeString(match[1])
		if err != nil {
			t.Fatal(err)
		}
		var payload policyTokenPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Action == positionpolicy.ActionOverride || payload.Action == positionpolicy.ActionInherit {
			t.Fatalf("page draws a %s button: %+v", payload.Action, payload)
		}
	}
}

func a217PreviewPage(t *testing.T, reapply positionpolicy.ReapplyPreview, lowerBaseline string) (string, *a217Commander) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, journal.DBFileName)
	id := a217SeedAdopted(t, path, "100001", exitpolicy.CommonLadderBalanced, "10420", "10200", 2, false)
	commander := &a217Commander{states: []positionpolicy.State{a217AdoptedState(id, "100001", exitpolicy.CommonLadderBalanced)},
		reapply: &reapply, lowerBaseline: lowerBaseline}
	h := newDashboardHarness(t, func(options *Options) {
		options.PositionPolicies = commander
		options.JournalPath = path
	})
	h.authenticate(t)
	selection := actionToken(t, h.page(t, "/position-management"), a217Label(exitpolicy.CommonLadderHybrid50))
	page := body(t, h.post(t, "/position-management/preview", url.Values{"csrf": {h.csrf}, "action_token": {selection}}))
	return page, commander
}

// design D4 · F4 · F10 · §4-11: 하향이 필요한 preview 는 「보호선 유지하고 적용」 · 「보호선 낮춰 적용」 두 capability 를 따로 보이고
// 낮추는 쪽만 체크박스(3 초). 보호선이 마지막 관측가 이상이면 전량 손절 경고. 문구 입력 없음.
func TestA217ReapplyPreviewOffersKeepAndLowerAsSeparateChoices(t *testing.T) {
	page, commander := a217PreviewPage(t, positionpolicy.ReapplyPreview{
		TargetPolicyID: exitpolicy.CommonLadderHybrid50, TargetActiveRung: 1, ComputedProtection: "10120",
		AppliedProtection: "10200", LoweringAvailable: true, LastObservedPrice: "10150", ProtectionAtOrAboveLast: true,
		Before: positionpolicy.ExitProgress{PolicyID: exitpolicy.CommonLadderBalanced, Baseline: "10200", HighWater: "10420",
			ActiveRung: 2, TakenRatioTotal: "0.4375", EntryPrice: "10000", InitialStop: "9500"},
	}, "")
	if len(commander.requests) != 2 || commander.requests[0].LowersProtection() || !commander.requests[1].LowersProtection() {
		t.Fatalf("engine previews = %+v, want keep then a separate lower preview", commander.requests)
	}
	forms := regexp.MustCompile(`(?s)<form method="post" action="/position-management/apply">.*?</form>`).FindAllString(page, -1)
	if len(forms) != 2 {
		t.Fatalf("apply forms = %d, want keep and lower: %s", len(forms), page)
	}
	keep, lower := forms[0], forms[1]
	if !strings.Contains(keep, `value="cap-keep"`) || strings.Contains(keep, `name="confirm"`) || !strings.Contains(keep, "보호선 유지하고 적용") {
		t.Fatalf("keep form = %s", keep)
	}
	if !strings.Contains(lower, `value="cap-lower"`) || !strings.Contains(lower, `name="confirm"`) || !strings.Contains(lower, "보호선 낮춰 적용") {
		t.Fatalf("lower form = %s", lower)
	}
	for _, want := range []string{"10200", "10120", "0.4375", "다음 관측 주기", "재기동 불필요", "LIVE toggle",
		"진입가 · 고점 · 이미 한 익절은 유지",
		"적용하면 다음 관측 주기에 잔량 전량이 손절 매도될 수 있음(기준: 저장된 마지막 관측가 10150)"} {
		if !strings.Contains(page, want) {
			t.Errorf("preview lacks %q", want)
		}
	}
	for _, banned := range []string{`type="text"`, `type="number"`, `<textarea`} {
		if strings.Contains(page, banned) {
			t.Errorf("preview has free input %q", banned)
		}
	}
}

// F10: 관측가가 없으면 「현재가와 비교 못 함」을 말하고, 하향이 없으면 유지 하나만.
func TestA217ReapplyPreviewWithoutObservationSaysSo(t *testing.T) {
	page, commander := a217PreviewPage(t, positionpolicy.ReapplyPreview{
		TargetPolicyID: exitpolicy.CommonLadderHybrid50, TargetActiveRung: 1, ComputedProtection: "10200",
		AppliedProtection: "10200",
		Before:            positionpolicy.ExitProgress{PolicyID: exitpolicy.CommonLadderBalanced, Baseline: "10200", HighWater: "10420", ActiveRung: 2},
	}, "")
	if len(commander.requests) != 1 {
		t.Fatalf("engine previews = %d, want only the keep preview", len(commander.requests))
	}
	if !strings.Contains(page, "저장된 관측가 없음 — 현재가와 비교 못 함") {
		t.Fatal("preview without an observation does not say so")
	}
	if strings.Contains(page, "보호선 낮춰 적용") || strings.Contains(page, `name="confirm"`) {
		t.Fatal("preview without lowering offers a lower choice")
	}
}

// a217PolicyHarnessWithAdoptedExit 는 기존 단일 행 가짜 commander 의 행(BALANCED 편입)을 합성 저널의 실제 편입 exit 행에 맞춤 —
// REAPPLY 버튼은 저장된 exit 행으로 계산하기 때문.
func a217PolicyHarnessWithAdoptedExit(t *testing.T, commander *fakePositionPolicyCommander) *dashboardHarness {
	t.Helper()
	path := filepath.Join(t.TempDir(), journal.DBFileName)
	id := a217SeedAdopted(t, path, "005930", exitpolicy.CommonLadderBalanced, "10100", "9500", exitpolicy.NoRung, false)
	commander.state.PositionID = id
	return newDashboardHarness(t, func(options *Options) {
		options.PositionPolicies = commander
		options.JournalPath = path
	})
}

// 구현 리뷰 r1 R1 · R3: v10 증거 없는 옛 행은 버튼 대신 사유, AMBIGUOUS · UNKNOWN 출처 행은 「개시 때 정한 정책」이 아닌 사실 문구.
func TestA217LegacyAndUnclassifiedRowsSayWhy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, journal.DBFileName)
	legacy := a217SeedAdopted(t, path, "100011", exitpolicy.CommonLadderBalanced, "10000", "9500", exitpolicy.NoRung, false)
	execRawArgs(t, path, `UPDATE exit_states SET snapshot_status=NULL, policy_version=NULL, policy_digest=NULL,
		position_generation=NULL WHERE position_id=?`, legacy)
	ambiguous := positionpolicy.State{PositionID: "p-amb", AccountRef: "acct-1", Market: "kr", Symbol: "100012",
		AdoptionGeneration: 1, Status: positionpolicy.StatusManaged, PositionState: "OPEN", ExitEligible: true,
		Provenance: positionpolicy.ProvenanceAmbiguous, Eligibility: positionpolicy.EligibilityExitOnly}
	unknown := ambiguous
	unknown.PositionID, unknown.Symbol = "p-unk", "100013"
	unknown.Provenance, unknown.Eligibility = positionpolicy.ProvenanceUnknown, positionpolicy.EligibilityNone
	commander := &a217Commander{states: []positionpolicy.State{
		a217AdoptedState(legacy, "100011", exitpolicy.CommonLadderBalanced), ambiguous, unknown}}
	h := newDashboardHarness(t, func(options *Options) {
		options.PositionPolicies = commander
		options.JournalPath = path
	})
	h.authenticate(t)
	page := h.page(t, "/position-management")
	for symbol, want := range map[string]string{
		"100011": "판정 기록이 없는 옛 행 — 재적용 불가, 해제 · 재편입 사용",
		"100012": "엔진 진입과 외부 편입 기록이 함께 있는 행 — 정책 변경 불가",
		"100013": "엔진 진입 · 외부 편입 기록이 없는 행 — 정책 변경 불가",
	} {
		row := html.UnescapeString(a217RowHTML(t, page, symbol))
		if !strings.Contains(row, want) || strings.Contains(row, "개시 때 정한 정책") {
			t.Errorf("row %s lacks %q or claims the engine-entry note", symbol, want)
		}
		for _, button := range a217Buttons(row) {
			if strings.HasPrefix(button, "지금 이 정책으로 바꾸기") {
				t.Errorf("row %s offers %q", symbol, button)
			}
		}
	}
}

// 구현 리뷰 r1 R3: 하향 capability 를 확인 없이 내면 하향 전용 문구(해제 · 재편입 문구 아님).
func TestA217UnconfirmedLowerSaysItIsAboutLowering(t *testing.T) {
	h := policyHarness(t, &fakePositionPolicyCommander{state: managedPolicyState()})
	h.authenticate(t)
	rec := httptest.NewRecorder()
	h.Console.writePositionPolicyError(rec, fmt.Errorf("%w: remote", positionpolicy.ErrLowerProtectionConfirmationRequired))
	if text := rec.Body.String(); rec.Code != 400 || !strings.Contains(text, "보호선 하향 확인 필요") || strings.Contains(text, "해제·재편입") {
		t.Fatalf("lower confirmation refusal = %d %s", rec.Code, text)
	}
}

// gstack GS1: 하향 위험 문구의 「현재 → 낮출 값」은 둘 다 하향 capability 가 묶인 하향 preview 의 값(같은 읽기 시점)이어야 함.
func TestA217LowerWarningUsesTheLowerPreviewBaseline(t *testing.T) {
	page, _ := a217PreviewPage(t, positionpolicy.ReapplyPreview{
		TargetPolicyID: exitpolicy.CommonLadderHybrid50, TargetActiveRung: 1, ComputedProtection: "10120",
		AppliedProtection: "10200", LoweringAvailable: true,
		Before: positionpolicy.ExitProgress{PolicyID: exitpolicy.CommonLadderBalanced, Baseline: "10200", HighWater: "10420", ActiveRung: 2},
	}, "10210")
	text := html.UnescapeString(page)
	if !strings.Contains(text, "보호선을 10210 → 10120 로 낮춘다") || strings.Contains(text, "보호선을 10200 → 10120") {
		t.Fatalf("lower warning does not use the lower preview's baseline: %s", text)
	}
}
