package console

// a216 — 새 계약(ApplyRequest.BeforeCommit, ManagementRuntime.CommonPolicy)을 직접 쓰는 시험: 3b · 진리표의 엔진 값 갈래.

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	strategyopt "github.com/JungHoonGhae/tossinvest-cli/internal/optimization"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

// a216CancelAfterHook 은 실제 Store 를 감싸 콘솔이 넘긴 훅이 성공한 직후 요청 ctx 를 취소함(탭 닫기 · commit 실패 주입).
type a216CancelAfterHook struct{ *strategyopt.Store }

func (c a216CancelAfterHook) Apply(ctx context.Context, req strategyopt.ApplyRequest) (strategyopt.ApplyResult, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	hook := req.BeforeCommit
	req.BeforeCommit = func(next strategyopt.Snapshot) error {
		if hook == nil {
			return nil
		}
		err := hook(next)
		cancel()
		return err
	}
	return c.Store.Apply(ctx, req)
}

// 시험 3b: 훅 성공 뒤 commit 실패 → 500 · 「config 는 저장되었을 수 있음」 · /optimization 링크, 이력 불변 · config 는 바뀜.
func TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved(t *testing.T) {
	seam := newA216FileExitPolicies(t, "")
	f := newA216Fixture(t, seam)
	f.h.Console.opts.Optimization = a216CancelAfterHook{f.store}
	capability, _ := f.preview(t, exitpolicy.CommonLadderHybrid50)
	f.clk.Advance(3 * time.Second)
	resp := f.apply(t, capability)
	page := body(t, resp)
	if resp.StatusCode != http.StatusInternalServerError || !strings.Contains(page, "config 는 저장되었을 수 있음") ||
		!strings.Contains(page, `href="/optimization?category=exit-protection"`) || strings.Contains(page, "아무것도 변경되지 않았다") {
		t.Fatalf("status=%d, want 500 saying the config may be saved with a link", resp.StatusCode)
	}
	if f.version(t) != 1 || seam.onDisk(t) != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("version=%d config=%q, want history unchanged and config saved", f.version(t), seam.onDisk(t))
	}
}

// 시험 8 · 9(엔진 값 갈래): 두 값을 아는 쌍만 비교해 안내를 냄 — config≠엔진 = 재기동 안내, 이력≠config = 두 단계 안내.
func TestA216NoticesFollowThePairwiseTruthTable(t *testing.T) {
	hybrid := "하이브리드 50 · " + exitpolicy.CommonLadderHybrid50
	runtime := func(policy string) PositionPolicyCommander {
		return &fakePositionPolicyCommander{runtime: positionpolicy.ManagementRuntime{EffectiveKnown: true,
			CommonPolicy: policy, CommonPolicyKnown: true}}
	}
	for _, tc := range []struct {
		name                 string
		history, config      string
		engine               string
		wantRestart, wantTwo bool
		wantEngineRow        string
	}{
		{name: "all equal", history: exitpolicy.CommonLadderHybrid50, config: exitpolicy.CommonLadderHybrid50,
			engine: exitpolicy.CommonLadderHybrid50, wantEngineRow: hybrid},
		{name: "engine still ratchet", history: exitpolicy.CommonLadderHybrid50, config: exitpolicy.CommonLadderHybrid50,
			engine: "", wantRestart: true, wantEngineRow: "기존 RATCHET 유지"},
		{name: "history differs", history: exitpolicy.CommonLadderBalanced, config: exitpolicy.CommonLadderHybrid50,
			engine: exitpolicy.CommonLadderHybrid50, wantTwo: true, wantEngineRow: hybrid},
		{name: "both differ", history: exitpolicy.CommonLadderBalanced, config: exitpolicy.CommonLadderHybrid50,
			engine: "", wantRestart: true, wantTwo: true, wantEngineRow: "기존 RATCHET 유지"},
		{name: "engine unregistered", history: exitpolicy.CommonLadderHybrid50, config: exitpolicy.CommonLadderHybrid50,
			engine: "BOGUS_POLICY", wantRestart: true, wantEngineRow: "미등록 정책 — BOGUS_POLICY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newA216Fixture(t, newA216FileExitPolicies(t, tc.config), func(o *Options) { o.PositionPolicies = runtime(tc.engine) })
			f.storeApply(t, tc.history)
			page := f.h.page(t, "/optimization?category=exit-protection")
			fields := a216FieldText(t, page)
			if len(fields) == 0 {
				t.Fatal("no field rows rendered")
			}
			if got := strings.Contains(page, a216RestartNotice); got != tc.wantRestart {
				t.Errorf("restart notice=%v, want %v", got, tc.wantRestart)
			}
			if got := strings.Contains(page, a216MismatchNotice); got != tc.wantTwo {
				t.Errorf("two-step notice=%v, want %v", got, tc.wantTwo)
			}
			// 리뷰 P1-1: 행 값을 정확히 단언함.
			if got := fields["실행 중 엔진 값 · Effective"]; got != tc.wantEngineRow {
				t.Errorf("engine row = %q, want %q", got, tc.wantEngineRow)
			}
			if got := fields["다음 기동 값(config)"]; got != hybrid {
				t.Errorf("next-start row = %q, want %q", got, hybrid)
			}
		})
	}
}
