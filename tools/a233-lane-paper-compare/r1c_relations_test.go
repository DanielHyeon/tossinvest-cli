package main

// r1c_relations_test.go 는 로트 C 의 관계 시험임(사람 회신 2026-12-15 D10 121 — 「항목 최대 2 ↔ 만점 10 · 통과 8의 산술 → 로트 C에서 관계 시험
// (만점 = 항목 최대의 합, 통과 = 만점의 80%)으로 고정」 · 둘째 회신 「`return 1`(가운데 칸)은 그대로 둔다 … 관계 시험 두 줄을 로트 C에 넣는다」).
// 값 하나를 바꾸는 날 짝이 되는 값이 조용히 옛 값을 들고 남지 않게 관계만 단언함(값 자체는 거울 시험 · 행동 시험이 고정).

import "testing"

// TestR1cItemPointsMaxAboveMiddleScore 는 채점 함수의 가운데 칸 점수 1 이 항목 최고 점수(laneAItemPointsMax)보다 작음을 고정함.
// 가운데 칸 1 은 「만점의 절반」 이 아니라 별개의 부분 점수(사람 회신) — 최고 점수를 바꿔도 1 은 따라 바뀌지 않지만, 최고 점수가 1 이하가 되면
// 가운데 칸이 만점과 같거나 넘어 세 칸(최고 · 가운데 · 0)이 무너짐.
func TestR1cItemPointsMaxAboveMiddleScore(t *testing.T) {
	if !(1 < laneAItemPointsMax) {
		t.Errorf("항목 최고 점수 %d 이 가운데 칸 1 보다 크지 않음", laneAItemPointsMax)
	}
}

// TestR1cFullScoreIsFiveItemsAtMax 는 만점 laneAFull = 채점 항목 수 5 × 항목 최고 점수임을 고정함.
// 항목 다섯 = laneACheck 의 합 식 `total := *cand.Item2 + *cand.Item3 + *cand.Item4 + *cand.Item6 + item7`(공시 항목 2 · 3 · 4 · 6 + 수급 · 차트 항목 7).
func TestR1cFullScoreIsFiveItemsAtMax(t *testing.T) {
	if laneAFull != 5*laneAItemPointsMax {
		t.Errorf("만점 %d ≠ 항목 5 × 최고 점수 %d", laneAFull, laneAItemPointsMax)
	}
}

// TestR1cPassIsEightyPercentOfFull 은 통과 기준 laneAPass 가 만점의 80% 임을 고정함(정수 비교 통과 × 10 = 만점 × 8 — 지금 8 × 10 = 10 × 8).
func TestR1cPassIsEightyPercentOfFull(t *testing.T) {
	if laneAPass*10 != laneAFull*8 {
		t.Errorf("통과 %d 이 만점 %d 의 80%% 가 아님", laneAPass, laneAFull)
	}
}
