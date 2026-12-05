//go:build tossos_testseams

package engine

// a221 구현 리뷰 P3-1 — design D3(D3-i): 치움 뒤 다시 읽기는 workingSet 의 쓰기 · 경보 갈래를 만나면 재판정하지 않음. 그중 전략 보호 불일치
// (exit_after_clear.go rereadAfterClear 의 `!protection.Legacy && !strategyProtectionMatchesExit(...)`)를 못 박음 — workingSet 은 같은 불일치에서
// 진입 차단 래치 · 경보 뒤 판정을 계속하지만(exitloop.go workingSet), 다시 읽기는 그 쓰기 · 경보 없이 무산(보류 유지)이어야 함.
// 고정물은 a150 전략 진입 포지션(보호와 일치하는 RATCHET exit)이고, 첫 판 뒤 · 재판정 앞의 불일치는 원장 exit_states.initial_stop 을 바꿔 만듦.

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
)

func TestA221AProtectionMismatchOnTheRereadHolds(t *testing.T) {
	ctx := context.Background()
	j, p, _, db := a150ExitFixture(t)
	o, _, _ := a218AdmittedObserver(t, j, p)
	first := a218WorkingState(t, o)
	protection, _, err := j.StrategyProtectionForPosition(ctx, first.position)
	if err != nil || protection.Legacy || !strategyProtectionMatchesExit(protection, first.position, first.state) {
		t.Fatalf("fixture: want a strategy-bound position whose exit matches its admitted protection (legacy=%v err=%v)", protection.Legacy, err)
	}
	// 대조: 일치하면 다시 읽기는 그 포지션을 돌려줌(아래 거짓이 다른 무산 갈래 때문이 아님을 보임).
	if _, ok := o.rereadAfterClear(ctx, first); !ok {
		t.Fatal("control: the re-read of a matching position must succeed")
	}

	// 첫 판 뒤 · 재판정 앞에 저장 exit 의 초기 손절이 admitted 보호와 달라짐(SEED 행 — 증거 열이 없어 손상으로 읽히지 않음).
	if _, err := db.Exec(`UPDATE exit_states SET initial_stop='94' WHERE position_id=?`, p.ID); err != nil {
		t.Fatal(err)
	}
	results, err := j.OpenExitStateResults(ctx, p.AccountRef)
	if err != nil || len(results) != 1 || results[0].Corruption != nil || strategyProtectionMatchesExit(protection, first.position, results[0].State) {
		t.Fatalf("fixture: want one readable exit that no longer matches the protection (results=%+v err=%v)", results, err)
	}
	blocked := a221EntryBlocks(t, db)

	if _, ok := o.rereadAfterClear(ctx, first); ok {
		t.Error("the re-read re-judged a position whose exit no longer matches its admitted protection — want it to hold")
	}
	if len(o.protectionAlerts) != 0 {
		t.Errorf("protection alerts queued by the re-read = %d, want 0 — the alert belongs to the next cycle's workingSet", len(o.protectionAlerts))
	}
	if got := a221EntryBlocks(t, db); got != blocked {
		t.Errorf("campaigns %s → %s, want no latch written by the re-read", blocked, got)
	}
}

// a221EntryBlocks 는 진입 차단된 캠페인 수 · 캠페인 버전 합임(다시 읽기가 ReconcileStrategyProtection 래치를 쓰지 않았음을 잼).
func a221EntryBlocks(t *testing.T, db *sql.DB) string {
	t.Helper()
	var blocked, versions int64
	if err := db.QueryRow(`SELECT coalesce(SUM(entry_blocked),0), coalesce(SUM(version),0) FROM position_campaigns`).Scan(&blocked, &versions); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("blocked=%d versions=%d", blocked, versions)
}
