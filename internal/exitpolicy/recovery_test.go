package exitpolicy

import (
	"errors"
	"testing"
)

func TestRecoverySelectsOneWholeCoherentSnapshot(t *testing.T) {
	identity, err := LegacyRatchetPolicyIdentity()
	if err != nil {
		t.Fatal(err)
	}
	saved := recoveryFixture(identity, "els_saved", "100", "110", LevelBreakeven)
	recomputed := recoveryFixture(identity, "els_recomputed", "105", "115", LevelPartialLock)

	got, source, err := SelectRecoverySnapshot(&saved, recomputed)
	if err != nil {
		t.Fatal(err)
	}
	if got.SnapshotID != recomputed.SnapshotID || source != RecoveryRecomputed {
		t.Fatalf("selected = %s/%s, want whole recomputed", got.SnapshotID, source)
	}

	lower := recoveryFixture(identity, "els_lower", "90", "105", LevelHalfRisk)
	got, source, err = SelectRecoverySnapshot(&saved, lower)
	if err != nil {
		t.Fatal(err)
	}
	if got.SnapshotID != saved.SnapshotID || source != RecoverySavedMonotone {
		t.Fatalf("selected = %s/%s, want whole saved", got.SnapshotID, source)
	}
}

func TestRecoveryRefusesCrossedAxesAndPolicyDrift(t *testing.T) {
	identity, err := LegacyRatchetPolicyIdentity()
	if err != nil {
		t.Fatal(err)
	}
	saved := recoveryFixture(identity, "els_saved", "105", "110", LevelBreakeven)
	crossed := recoveryFixture(identity, "els_crossed", "100", "120", LevelPartialLock)
	if _, _, err := SelectRecoverySnapshot(&saved, crossed); !errors.Is(err, ErrRecoveryAmbiguous) {
		t.Fatalf("crossed error = %v, want ambiguity", err)
	}

	drifted := crossed
	drifted.Policy.Digest = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, _, err := SelectRecoverySnapshot(&saved, drifted); !errors.Is(err, ErrRecoveryIdentity) {
		t.Fatalf("drift error = %v, want identity mismatch", err)
	}

	immutable := recoveryFixture(identity, "els_immutable", "105", "115", LevelPartialLock)
	immutable.EntryPrice = "101"
	immutable.finishIDs()
	if _, _, err := SelectRecoverySnapshot(&saved, immutable); !errors.Is(err, ErrRecoveryIdentity) {
		t.Fatalf("entry-axis error = %v, want identity mismatch", err)
	}

	// a220 D1: 같은 BREAKEVEN 단계에서 다음 목표가 앞선 후보(999 > 저장 130)는 순수 함수 수준에서 앞선 후보로 받아들여짐.
	// 평가기와 다른 「앞선 위조 목표」 를 막는 것은 이제 호출자의 derivation 검증 몫임(design D4 · a220 시험 10).
	sameStage := recoveryFixture(identity, "els_same_stage", "106", "116", LevelBreakeven)
	sameStage.NextTarget = "999"
	sameStage.finishIDs()
	if got, source, err := SelectRecoverySnapshot(&saved, sameStage); err != nil || source != RecoveryRecomputed || got != sameStage {
		t.Fatalf("forward next target in the same stage: source=%s err=%v, want the whole recomputed candidate", source, err)
	}

	// 같은 단계에서 목표는 뒤로 가는데(120 < 130) 보호선 · 고점은 앞섬 → 엇갈림, 고르지 않음.
	retreated := recoveryFixture(identity, "els_retreated", "106", "116", LevelBreakeven)
	retreated.NextTarget = "120"
	retreated.finishIDs()
	if _, _, err := SelectRecoverySnapshot(&saved, retreated); !errors.Is(err, ErrRecoveryAmbiguous) {
		t.Fatalf("retreated-target error = %v, want ambiguity", err)
	}

	// BREAKEVEN 의 같은 목표 · 다른 다음 보호선은 계속 정체성 불일치(D2 는 HALF_RISK 만 완화).
	otherProtection := recoveryFixture(identity, "els_other_protection", "106", "116", LevelBreakeven)
	otherProtection.NextProtection = "111"
	otherProtection.finishIDs()
	if _, _, err := SelectRecoverySnapshot(&saved, otherProtection); !errors.Is(err, ErrRecoveryIdentity) {
		t.Fatalf("derived-line error = %v, want identity mismatch", err)
	}
}

func recoveryFixture(identity PolicyIdentity, id, protection, high string, level Level) ExitLineSnapshot {
	snapshot := ExitLineSnapshot{
		InputDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Policy: identity,
		PositionID: "p-1", PositionGeneration: 1, ObservationID: "obs_" + id,
		EntryPrice: "100", InitialStop: "90", ObservedPrice: high,
		CurrentProtection: protection, HighWater: high, RatchetLevel: level,
		ActiveRung: NoRung, NextTarget: "130", NextProtection: "110",
		Action: ActionNone, ProjectedQuantity: "0",
	}
	snapshot.finishIDs()
	return snapshot
}
