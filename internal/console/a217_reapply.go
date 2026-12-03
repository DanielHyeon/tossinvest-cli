package console

// a217 — 종목별 관리 화면의 REAPPLY(지금 이 정책으로 바꾸기) 버튼 · 사유 줄 · preview 의 하향 선택.
//
// 버튼을 그릴지는 원장이 쓰는 같은 계획 함수(positionpolicy.PlanReapply)로 정함 — 화면이 그린 버튼은 원장이 받아들이고,
// 거부될 버튼은 그리지 않고 사유 한 줄을 보임(design D7 · F9 · §10 G4).

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

const (
	engineEntryPolicyNote = "개시 때 정한 정책으로 끝까지 관리됨"
	// R3: 출처가 엔진 진입으로 확정되지 않은 행은 그 사실을 말함(버튼 없음은 같음).
	ambiguousPolicyNote = "엔진 진입과 외부 편입 기록이 함께 있는 행 — 정책 변경 불가"
	unknownPolicyNote   = "엔진 진입 · 외부 편입 기록이 없는 행 — 정책 변경 불가"
	// R1: v10 판정 증거가 없는 옛 exit 행(원장도 ErrReapplyLegacyExit 로 거부).
	legacyExitPolicyNote = "판정 기록이 없는 옛 행 — 재적용 불가, 해제 · 재편입 사용"
)

// reapplyActions 는 MANAGED 행 하나의 REAPPLY 버튼과, 그리지 않은 이유(중복 없이)를 돌려줌.
func (c *Console) reapplyActions(state positionpolicy.State, stored journal.PositionExit, known, quarantined bool) ([]policyActionView, []string) {
	// 엔진 진입(그리고 출처가 편입이 아닌) 행은 개시 정책으로 끝까지 감 — 정책 버튼 없음(사용자 결정 B1).
	if !state.ExternalLifecycleEligible() {
		switch state.Provenance {
		case positionpolicy.ProvenanceEngineEntry:
			return nil, []string{engineEntryPolicyNote}
		case positionpolicy.ProvenanceAmbiguous:
			return nil, []string{ambiguousPolicyNote}
		default:
			return nil, []string{unknownPolicyNote}
		}
	}
	if !known || !stored.HasExit {
		return nil, []string{"재적용 불가 — 저장된 exit 상태를 읽지 못함"}
	}
	// 격리 중이면 판정이 멈춰 있음 — 사람이 먼저 해제함(F2). 원장도 쓰기 tx 안에서 거부함.
	if quarantined || stored.Quarantine != nil {
		return nil, []string{"재적용 불가 — 판정 격리 중(먼저 격리 해제)"}
	}
	if state.HasPendingExit || state.PositionState == journal.PositionClosing {
		return nil, []string{"재적용 불가 — 미체결 청산 진행 중"}
	}
	if stored.Exit.SnapshotStatus == "" || stored.Exit.PositionGeneration < 0 {
		return nil, []string{legacyExitPolicyNote}
	}
	progress := stored.Exit.ReapplyProgress()
	var actions []policyActionView
	var notes []string
	for _, target := range positionpolicy.ReapplyTargets() {
		if target == progress.PolicyID {
			continue // 현재 정책은 버튼도 사유도 없음.
		}
		if _, err := positionpolicy.PlanReapply(progress, target, false); err != nil {
			if note := reapplyRefusalNote(err, target); !containsString(notes, note) {
				notes = append(notes, note)
			}
			continue
		}
		actions = append(actions, c.policyAction(state, positionpolicy.ActionReapply, target,
			"지금 이 정책으로 바꾸기 · "+reapplyTargetLabel(target), false))
	}
	return actions, notes
}

// reapplyRefusalNote 는 계획 거부를 운영자 문장으로 바꿈.
func reapplyRefusalNote(err error, target string) string {
	switch {
	case errors.Is(err, positionpolicy.ErrReapplyRatchet):
		return "재적용 불가 — 정책 ID 없는 RATCHET 편입 포지션은 해제 후 재편입"
	case errors.Is(err, positionpolicy.ErrReapplyFinalTakePassed):
		// 문구의 지점은 대상 정책 표의 최종 rung 트리거에서 읽음(하드코딩 없음).
		last := ""
		if ladder, ladderErr := exitpolicy.CommonLadderForPosition(target, true); ladderErr == nil && len(ladder.Rungs) > 0 {
			last = ladder.Rungs[len(ladder.Rungs)-1].TargetPct
		}
		return fmt.Sprintf("고점이 %s 최종 익절 지점(+%s%%)을 넘어 재적용 불가 — 현재 정책 유지", reapplyTargetLabel(target), last)
	case errors.Is(err, positionpolicy.ErrReapplyFloorOnlyTarget):
		// design §10 관찰: 사본으로 바꾼 행은 부분익절이 있는 정책으로 되돌아갈 수 없음(일방향).
		return "보호선만 사본 행 — 하이브리드 50 · 균형형으로는 되돌릴 수 없음(러너형 또는 해제 → 재편입만)"
	case errors.Is(err, positionpolicy.ErrReapplyCompleted):
		return "재적용 불가 — exit 가 이미 완료됨"
	default:
		return "재적용 불가 — " + err.Error()
	}
}

// reapplyTargetLabel 은 대상 정책의 화면 이름임(사본은 등록부 밖이라 따로 적음 — design §9 문구).
func reapplyTargetLabel(id string) string {
	if exitpolicy.IsAdoptedFloorOnlyPolicyID(id) {
		return "보호선만 · 익절 없음(하이브리드 50 사본)"
	}
	if policy, ok := exitpolicy.CommonPolicyByID(id); ok {
		return policy.Label
	}
	return id
}

func containsString(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

// withReapplyLowerChoice 는 하향이 가능한 REAPPLY preview 에 「보호선 낮춰 적용」 capability 를 별도 엔진 preview 로 받아 붙임.
// 하향 여부는 그 capability 에 묶인 요청이 정함 — 브라우저 confirm 은 위험 확인 문만 엶(F4).
func (c *Console) withReapplyLowerChoice(ctx context.Context, req positionpolicy.Request,
	page positionPolicyPreviewPage) positionPolicyPreviewPage {
	keep := page.Preview.Reapply
	if keep == nil || !keep.LoweringAvailable || req.LowersProtection() {
		return page
	}
	lowerReq := req
	lowerReq.Reapply = &positionpolicy.ReapplyRequest{LowerProtection: true}
	lower, err := c.opts.PositionPolicies.Preview(ctx, lowerReq)
	switch {
	case err != nil:
		page.LowerErr = err.Error()
	case lower.Reapply == nil || strings.TrimSpace(lower.Capability) == "":
		page.LowerErr = "engine 이 하향 capability 를 주지 않았다"
	default:
		page.Lower, page.LowerToken = lower.Reapply, lower.Capability
	}
	return page
}

// Reapplying 은 이 preview 가 REAPPLY 인지 알려줌(템플릿용).
func (p positionPolicyPreviewPage) Reapplying() bool {
	return p.Preview.Action == positionpolicy.ActionReapply
}

// RungText 는 도달 rung 을 사람 말로 보임(0 시작 인덱스 → 1 단계).
func (p positionPolicyPreviewPage) RungText(rung int) string {
	if rung < 0 {
		return "도달 단계 없음"
	}
	return fmt.Sprintf("%d 단계", rung+1)
}
