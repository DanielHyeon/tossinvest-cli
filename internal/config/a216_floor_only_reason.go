package config

// a216 D4 — 콘솔이 preview · 카드에서 floor-only 토글의 유효/무시를 엔진과 같은 규칙으로 보이게 하는 공개 감싸개.

// FloorOnlyIgnoredReason 은 비공개 규칙 floorOnlyIgnoredReason 을 그대로 부름(새 규칙 없음 — 정의는 한 곳).
// 토글이 참인데 commonPolicy 에 편입 보호선 사본이 없으면 사유, 그 밖에는 빈 값을 돌려줌.
func (a Adoption) FloorOnlyIgnoredReason(commonPolicy string) string {
	return a.floorOnlyIgnoredReason(commonPolicy)
}
