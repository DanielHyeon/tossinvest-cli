# proposal-freeze r1 — 적대적 리뷰 원문 요지(2026-12-04)

대상 HEAD dc8b6d551 + candidateD2.diff(사본, `patch -p0`). 실제 worktree 불변 확인.

실험 원문:
1. 보호선 3 × 고점 3 × 단계(HR/BE/PL) × NextTarget {"",108,110,112} × NextProtection 3 짝 — `pairs=104976 selected=46548 savedPick=23004 lowered=0 sameLevelDiffTargetAccepted=11664`.
2. `TestA220Sweep` D2 사본: 거부 1,048 → 120(BE→BE 같은 목표), identity 5축 거부 유지, 목표 후퇴 · 고점 하락 · 보호선 하락 변이 ambiguous.
3. 래더 rung 미활성 같은 단계: 목표 1110→999 `saved_monotone`, →9999 `recomputed`, →"" `recomputed`, 같은 목표 다른 보호선 `ErrRecoveryIdentity`, 래더에 HALF_RISK 위조 + 다른 보호선 `recomputed` (→ P2-1).
4. 위조 저장 line(NextTarget 999, 다른 축 같음) 대 손절 발의 재계산: `src=saved_monotone action=""` (→ P2-2; 생산은 derivation 이 선택 전 거부).
5. NextTarget 표기 차이(" 130" · "130.0" · "130 "): 모두 B8 `ErrRecoveryIdentity`(보수 쪽).

탐침 소스: `proposal-freeze-r1-probe_test.go.txt`. 발견과 처분은 `../../review.md` r1 표.

돌리지 않음: 엔진 · 저널 수준(E1~E4 ON, 시험 10 · 12), 래더 순수 전수, -race, 변이, 운영 데이터.
