//go:build tossos_testseams

package engine

// a221 시험 10(대조) — a150 admitted floor(95)가 저장 보호선(90) 위로 판정 입력을 올린 포지션은 a221 과 무관하게 지금과 같음:
// 두 선 사이(93)는 첫 주기 울타리 보류 · 다음 주기 손절, 저장선 아래(89)는 a218 D4 대로 같은 주기 손절(증거 probe-a150-band-current-HEAD.txt).
// workingSet 의 a150 덮어쓰기를 헬퍼로 뺀 뒤(D3-i)에도 같은 판정 입력(울타리 · 기준선 95)이 나오는지도 이 시험이 잼.

import (
	"context"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

func TestA221TheAdmittedFloorBandIsUnchanged(t *testing.T) {
	ctx := context.Background()
	type step struct {
		fence    bool
		base     string
		requests int
		arm      string
		action   string
	}
	want := map[string][2]step{
		"93": {{true, "95", 0, journal.ArmSuppressedFloorReconciliation, ""}, {false, "95", 1, "", "STOP_LOSS_LADDER"}},
		"89": {{true, "95", 1, "", "STOP_LOSS_LADDER"}, {true, "95", 0, "", ""}},
	}
	for price, steps := range want {
		j, p, _ := a218AdmittedFixture(t, "100", "90", "3", -1)
		o, submit, clk := a218AdmittedObserver(t, j, p)
		for i, w := range steps {
			m := a218WorkingState(t, o)
			before := len(submit.requests)
			if err := a218Judge(t, o, clk, m, price, uint64(i+1)); err != nil {
				t.Fatalf("price %s c%d: %v", price, i+1, err)
			}
			e := a218LastEvent(t, j, p.ID)
			got := step{m.floorExpectedState != nil, m.state.Baseline, len(submit.requests) - before, e.ArmSuppressedReason, e.Action}
			if got != w {
				t.Errorf("price %s c%d = %+v, want %+v", price, i+1, got, w)
			}
			clk.Advance(2e9)
		}
	}
	_ = ctx
}
