package journal

// a217 RED 단계 선언 — 계약만, 동작은 아직 없음.

import "github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"

const ExitEventReapplied = "REAPPLIED"

func (s ExitState) ReapplyProgress() positionpolicy.ExitProgress {
	return positionpolicy.ExitProgress{}
}
