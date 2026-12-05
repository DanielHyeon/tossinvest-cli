package exitpolicy

// a220 순수 시험(design 「시험」 1~7 · 6b): 같은 ratchet 단계 안의 다음 라인 이동을 복구 선택이 어떻게 다루는지 고정함.
// 픽스처는 전부 합성 값(진입 100 · 초기 손절 90). 실계좌 · 외부 호출 없음.

import (
	"errors"
	"testing"
)

// a220Line 은 recoveryFixture 위에 단계 · 보호선 · 고점 · 다음 라인만 바꾼 후보를 만듦(ID 는 바꾼 뒤 다시 묶음).
func a220Line(t *testing.T, id string, level Level, protection, high, nextTarget, nextProtection string) ExitLineSnapshot {
	t.Helper()
	identity, err := LegacyRatchetPolicyIdentity()
	if err != nil {
		t.Fatal(err)
	}
	line := recoveryFixture(identity, id, protection, high, level)
	line.NextTarget, line.NextProtection = nextTarget, nextProtection
	line.finishIDs()
	return line
}

// a220Select 는 선택 결과를 (출처, 오류)로 돌려주고, 고른 후보가 두 입력 중 하나 통째인지도 확인함.
func a220Select(t *testing.T, saved, recomputed ExitLineSnapshot) (RecoverySource, error) {
	t.Helper()
	got, source, err := SelectRecoverySnapshot(&saved, recomputed)
	if err != nil {
		return "", err
	}
	switch source {
	case RecoveryRecomputed:
		if got != recomputed {
			t.Fatalf("source %s but the selected line is not the whole recomputed candidate", source)
		}
	case RecoverySavedMonotone:
		if got != saved {
			t.Fatalf("source %s but the selected line is not the whole saved candidate", source)
		}
	}
	return source, nil
}

// 시험 1: N2 모양 — BREAKEVEN 에서 1.0R 을 넘어 다음 목표만 앞으로 감(보호선 같음 · 고점 상승) → 재계산 채택.
func TestA220SameStageForwardTargetIsAForwardMove(t *testing.T) {
	saved := a220Line(t, "s1", LevelBreakeven, "105", "108", "110", "105")
	recomputed := a220Line(t, "r1", LevelBreakeven, "105", "109", "112", "105")
	if source, err := a220Select(t, saved, recomputed); err != nil || source != RecoveryRecomputed {
		t.Fatalf("forward next target in the same stage: source=%s err=%v, want the recomputed candidate", source, err)
	}
	// 자릿수 경계를 넘는 전진 — 문자열 비교면 "10080" < "9900" 이라 뒤로 간 목표로 읽혀 엇갈림이 됨(구현 리뷰 X1 고정).
	for i, pair := range [][2]string{{"9900", "10080"}, {"99.5", "100.1"}} {
		saved := a220Line(t, "s1d", LevelBreakeven, "105", "108", pair[0], "105")
		recomputed := a220Line(t, "r1d", LevelBreakeven, "105", "109", pair[1], "105")
		if source, err := a220Select(t, saved, recomputed); err != nil || source != RecoveryRecomputed {
			t.Fatalf("digit-boundary forward target %d (%s → %s): source=%s err=%v, want the recomputed candidate", i, pair[0], pair[1], source, err)
		}
	}
}

// 시험 2: 같은 단계에서 목표는 뒤로 가고 고점은 오름 — 엇갈린 축이라 고르지 않음.
func TestA220SameStageRetreatingTargetWithHigherWaterIsAmbiguous(t *testing.T) {
	saved := a220Line(t, "s2", LevelBreakeven, "105", "108", "112", "105")
	recomputed := a220Line(t, "r2", LevelBreakeven, "105", "109", "110", "105")
	if _, err := a220Select(t, saved, recomputed); !errors.Is(err, ErrRecoveryAmbiguous) {
		t.Fatalf("retreating target with higher water: err=%v, want ambiguity", err)
	}
}

// 시험 3: 빈 다음 목표 = 마지막 라인 뒤 = 값이 있는 목표보다 앞. 방향마다 축 규칙대로 갈림.
func TestA220EmptyNextTargetIsTheLastLine(t *testing.T) {
	// 저장 값 → 재계산 빈 값, 보호선 · 고점 ≥ → 재계산.
	saved := a220Line(t, "s3", LevelHalfRisk, "105", "108", "110", "106")
	recomputed := a220Line(t, "r3", LevelHalfRisk, "105", "109", "", "")
	if source, err := a220Select(t, saved, recomputed); err != nil || source != RecoveryRecomputed {
		t.Fatalf("value → empty target: source=%s err=%v, want the recomputed candidate", source, err)
	}
	// 반대 방향(저장 빈 값 → 재계산 값), 다른 축 같음 → 저장 유지.
	savedEmpty := a220Line(t, "s3b", LevelHalfRisk, "105", "108", "", "")
	back := a220Line(t, "r3b", LevelHalfRisk, "105", "108", "110", "")
	if source, err := a220Select(t, savedEmpty, back); err != nil || source != RecoverySavedMonotone {
		t.Fatalf("empty → value target, other axes equal: source=%s err=%v, want the saved candidate", source, err)
	}
	// 반대 방향인데 고점이 오름 → 엇갈림.
	backHigher := a220Line(t, "r3c", LevelHalfRisk, "105", "109", "110", "")
	if _, err := a220Select(t, savedEmpty, backHigher); !errors.Is(err, ErrRecoveryAmbiguous) {
		t.Fatalf("empty → value target with higher water: err=%v, want ambiguity", err)
	}
}

// 시험 4: N2c 모양 — HALF_RISK 같은 목표에서 다음 보호선(본전 float 끝자리)만 다름 → 재계산 채택.
func TestA220HalfRiskBreakEvenDigitsDoNotQuarantine(t *testing.T) {
	saved := a220Line(t, "s4", LevelHalfRisk, "69000", "71200", "72000", "70351.40562248995")
	recomputed := a220Line(t, "r4", LevelHalfRisk, "69000", "71200", "72000", "70351.40562248997")
	if source, err := a220Select(t, saved, recomputed); err != nil || source != RecoveryRecomputed {
		t.Fatalf("HALF_RISK break-even digits: source=%s err=%v, want the recomputed candidate", source, err)
	}
}

// 시험 5: BREAKEVEN 같은 목표 · 다른 다음 보호선은 계속 거부(a218 D3 (b) · a150 floor 가 기대는 거부).
func TestA220BreakevenSameTargetDifferentProtectionIsStillRefused(t *testing.T) {
	saved := a220Line(t, "s5", LevelBreakeven, "70351", "71700", "72000", "70351")
	recomputed := a220Line(t, "r5", LevelBreakeven, "70351", "71750", "72000", "70352")
	if _, err := a220Select(t, saved, recomputed); !errors.Is(err, ErrRecoveryIdentity) {
		t.Fatalf("BREAKEVEN same target, different next protection: err=%v, want identity mismatch", err)
	}
}

// 시험 6: level NONE(래더 rung 미활성 · RATCHET 시작 전)에는 D1 · D2 가 적용되지 않음 — 다른 다음 라인은 계속 거부.
// rung 활성 쌍은 rung 비교 그대로(같은 rung 이면 다른 다음 목표 거부), 래더 rung 활성 쌍에 level 만 HALF_RISK 로 위조해도 거부.
func TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines(t *testing.T) {
	identity := ladderIdentity(t)
	for name, mutate := range map[string]func(*ExitLineSnapshot){
		"next target":     func(l *ExitLineSnapshot) { l.NextTarget = "99999" },
		"next protection": func(l *ExitLineSnapshot) { l.NextProtection = "109" },
	} {
		// 래더 rung 미활성 쌍.
		saved := ladderRecoveryFixture(identity, "s6_ladder", "100", "110", NoRung)
		recomputed := ladderRecoveryFixture(identity, "r6_ladder", "100", "110", NoRung)
		mutate(&recomputed)
		recomputed.finishIDs()
		if _, err := a220Select(t, saved, recomputed); !errors.Is(err, ErrRecoveryIdentity) {
			t.Errorf("ladder NoRung pair, different %s: err=%v, want identity mismatch", name, err)
		}
		// RATCHET NONE 쌍.
		savedNone := a220Line(t, "s6_none", LevelNone, "100", "110", "130", "110")
		recomputedNone := a220Line(t, "r6_none", LevelNone, "100", "110", "130", "110")
		mutate(&recomputedNone)
		recomputedNone.finishIDs()
		if _, err := a220Select(t, savedNone, recomputedNone); !errors.Is(err, ErrRecoveryIdentity) {
			t.Errorf("ratchet NONE pair, different %s: err=%v, want identity mismatch", name, err)
		}
		// 같은 rung 활성 쌍.
		savedRung := ladderRecoveryFixture(identity, "s6_rung", "100", "110", 1)
		recomputedRung := ladderRecoveryFixture(identity, "r6_rung", "100", "110", 1)
		mutate(&recomputedRung)
		recomputedRung.finishIDs()
		if _, err := a220Select(t, savedRung, recomputedRung); !errors.Is(err, ErrRecoveryIdentity) {
			t.Errorf("same active rung, different %s: err=%v, want identity mismatch", name, err)
		}
	}
	// rung 활성 쌍 + 저장 level 만 HALF_RISK 로 위조, 다른 다음 보호선 → 거부(D2 는 양쪽 rung 미활성일 때만, r2 P3-3).
	for _, rung := range []int{0, 2} {
		saved := ladderRecoveryFixture(identity, "s6_forged", "100", "110", rung)
		saved.RatchetLevel = LevelHalfRisk
		saved.finishIDs()
		recomputed := ladderRecoveryFixture(identity, "r6_forged", "100", "110", rung)
		recomputed.NextProtection = "105"
		recomputed.finishIDs()
		if _, err := a220Select(t, saved, recomputed); !errors.Is(err, ErrRecoveryIdentity) {
			t.Errorf("rung %d pair with a forged HALF_RISK saved level: err=%v, want identity mismatch", rung, err)
		}
	}
	// 다른 rung 은 rung 비교 그대로 — 앞선 rung 의 재계산 채택.
	saved := ladderRecoveryFixture(identity, "s6_r1", "100", "110", 1)
	ahead := ladderRecoveryFixture(identity, "r6_r2", "100", "110", 2)
	if source, err := a220Select(t, saved, ahead); err != nil || source != RecoveryRecomputed {
		t.Errorf("rung 1 → 2: source=%s err=%v, want the recomputed candidate", source, err)
	}
}

// 시험 6b: 같은 단계에서 목표만 뒤로 가고 보호선 · 고점이 같으면 저장 후보 유지(바뀌는 한 모양, design r1 P2-2 — 전에는 격리).
func TestA220SameStageRetreatingTargetAloneKeepsTheSavedCandidate(t *testing.T) {
	saved := a220Line(t, "s6b", LevelBreakeven, "105", "108", "112", "105")
	recomputed := a220Line(t, "r6b", LevelBreakeven, "105", "108", "110", "105")
	if source, err := a220Select(t, saved, recomputed); err != nil || source != RecoverySavedMonotone {
		t.Fatalf("retreating target alone: source=%s err=%v, want the saved candidate", source, err)
	}
}

// 시험 7: identity 축 · 해석 불가 level · 해석 불가 다음 목표는 같은 단계 완화와 무관하게 계속 거부.
// 해석 불가 다음 목표는 validateRecoverySnapshot 이 먼저 거부하므로 D1 의 비교 오류 갈래에는 닿지 않음(design 시험 7 · M11).
func TestA220IdentityAndUnparseableInputsAreStillRefused(t *testing.T) {
	saved := a220Line(t, "s7", LevelBreakeven, "105", "108", "110", "105")
	for name, mutate := range map[string]func(*ExitLineSnapshot){
		"position":      func(l *ExitLineSnapshot) { l.PositionID = "p-other" },
		"generation":    func(l *ExitLineSnapshot) { l.PositionGeneration = 2 },
		"policy digest": func(l *ExitLineSnapshot) { l.Policy.Digest = "sha256:" + "c" + saved.Policy.Digest[len("sha256:")+1:] },
		"entry":         func(l *ExitLineSnapshot) { l.EntryPrice = "101" },
		"initial stop":  func(l *ExitLineSnapshot) { l.InitialStop = "91" },
		// input digest 는 B4 가 두 후보 모두 있는지만 봄(관측이 다르면 값은 원래 다름 — 같음을 요구하지 않음).
		// 그래서 축 변이가 아니라 「없음 · 형식 위반」 을 넣음(validateRecoverySnapshot 이 거부).
		"input digest absent":    func(l *ExitLineSnapshot) { l.InputDigest = "" },
		"input digest malformed": func(l *ExitLineSnapshot) { l.InputDigest = "sha256:zz" },
	} {
		recomputed := a220Line(t, "r7", LevelBreakeven, "105", "109", "112", "105")
		mutate(&recomputed)
		recomputed.finishIDs()
		if _, err := a220Select(t, saved, recomputed); !errors.Is(err, ErrRecoveryIdentity) {
			t.Errorf("%s axis: err=%v, want identity mismatch", name, err)
		}
	}
	unranked := a220Line(t, "r7_level", Level("NOT_A_LEVEL"), "105", "109", "112", "105")
	if _, err := a220Select(t, saved, unranked); !errors.Is(err, ErrRecoveryIdentity) {
		t.Errorf("unranked level: err=%v, want identity mismatch", err)
	}
	for _, bad := range []string{"abc", "-1", "0"} {
		garbage := a220Line(t, "r7_target", LevelBreakeven, "105", "109", bad, "105")
		if source, err := a220Select(t, saved, garbage); err == nil {
			t.Errorf("next target %q: selected %s, want a refusal", bad, source)
		}
	}
}
