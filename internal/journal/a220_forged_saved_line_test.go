package journal

// a220 시험 10(저널 판, design D4): 판정 tx 에서 저장 line 이 평가기 출력과 다르면(다음 목표만 앞당긴 위조) 선택 전에 거부됨.
// a220 뒤 순수 선택기는 앞선 다음 목표를 받아들이므로 이 거부는 decodeStoredSnapshot → validate 의 derivation 검사 몫임.
// 픽스처는 OutputDigest 를 다시 봉함 — 안 그러면 digest 검사가 대신 잡아 derivation 무력화(M9)를 못 잼.

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

func TestA220ForgedAheadSavedLineIsRefusedBeforeSelection(t *testing.T) {
	j := exitFixture(t)
	ctx := context.Background()
	_, seed := openedPosition(t, j, "10")

	first, firstRecovery := ratchetSnapshotForState(t, seed, "obs-a220-first", "71800", "71800", "68000")
	if err := j.RecordExitJudgement(ctx, judgementForSnapshot(first, firstRecovery)); err != nil {
		t.Fatalf("first judgement: %v", err)
	}
	// 단계가 NONE 이면 a220 뒤에도 B8 이 다른 다음 목표를 거부해 derivation 없이도 막힘 — M9 를 재려면 HALF_RISK 이상이어야 함.
	if level := exitStateOf(t, j, seed.PositionID).RatchetLevel; level != string(exitpolicy.LevelHalfRisk) && level != string(exitpolicy.LevelBreakeven) {
		t.Fatalf("fixture: saved ratchet level %q, want HALF_RISK or BREAKEVEN", level)
	}

	var raw string
	if err := j.db.QueryRowContext(ctx, `SELECT effective_snapshot_json FROM exit_states WHERE position_id=?`,
		seed.PositionID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	stored, err := decodeStoredSnapshot(raw)
	if err != nil {
		t.Fatalf("fixture: the honest row does not decode: %v", err)
	}
	stored.Line.NextTarget = "99999"
	if stored.OutputDigest, err = snapshotOutputDigest(stored.Line, stored.RecoveryPolicy); err != nil {
		t.Fatal(err)
	}
	// encodeStoredSnapshot 은 validate 를 거쳐 위조를 거부하므로 JSON 을 직접 씀(digest 는 위에서 다시 봉함).
	forgedBytes, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	forged := string(forgedBytes)
	if _, err := j.db.ExecContext(ctx, `UPDATE exit_states SET effective_snapshot_json=?, next_target=? WHERE position_id=?`,
		forged, stored.Line.NextTarget, seed.PositionID); err != nil {
		t.Fatal(err)
	}
	var eventsBefore int
	if err := j.db.QueryRowContext(ctx, `SELECT count(*) FROM exit_events WHERE position_id=?`, seed.PositionID).Scan(&eventsBefore); err != nil {
		t.Fatal(err)
	}

	// 초기 손절 아래 관측의 정직한 재계산 후보 — 손절 발의를 실은 판정.
	state := exitStateOf(t, j, seed.PositionID)
	next, nextRecovery := ratchetSnapshotForState(t, state, "obs-a220-below", "67000", state.HighWater, state.Baseline)
	if !next.Orderable {
		t.Fatalf("fixture: the below-stop observation must propose an exit: %+v", next)
	}
	judgement := judgementForSnapshot(next, nextRecovery)
	judgement.Proposal = &ExitProposal{Action: string(next.Action), Level: next.Level,
		IntentID: "exit-a220-forged", Provenance: judgement.Provenance}
	result, err := j.RecordExitJudgementResult(ctx, judgement)
	if !errors.Is(err, ErrExitSnapshotCorrupt) {
		t.Fatalf("judgement over a forged saved line: err=%v source=%s arm=%s, want ErrExitSnapshotCorrupt",
			err, result.EffectiveSource, result.ArmOutcome)
	}
	if result.ArmedProposal != nil {
		t.Fatalf("a proposal was armed over a forged saved line: %+v", result.ArmedProposal)
	}
	var eventsAfter int
	var stillForged string
	if err := j.db.QueryRowContext(ctx, `SELECT count(*) FROM exit_events WHERE position_id=?`, seed.PositionID).Scan(&eventsAfter); err != nil {
		t.Fatal(err)
	}
	if err := j.db.QueryRowContext(ctx, `SELECT effective_snapshot_json FROM exit_states WHERE position_id=?`,
		seed.PositionID).Scan(&stillForged); err != nil {
		t.Fatal(err)
	}
	if eventsAfter != eventsBefore || stillForged != forged {
		t.Fatalf("the refused judgement wrote: events %d → %d, row rewritten=%v", eventsBefore, eventsAfter, stillForged != forged)
	}
}
