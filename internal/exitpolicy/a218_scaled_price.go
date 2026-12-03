package exitpolicy

// a218 design D1 — 엔진의 KR · US(a219) 추적 하한은 평가기가 보호선을 쓰는 것과 같은 표기(formatPrice: 정확한 십진, 비종결이면 12 자리 올림)로
// 만들어야 함. formatPrice 는 이 패키지 비공개라 그 관례를 그대로 내보내는 래퍼 하나만 둠(새 반올림 관례 없음 — 호가 정규화 안 함).

// ScaledPrice 는 price × factor 를 정확한 유리수로 곱해 평가기 보호선 표기로 돌려줌. 두 입력 모두 부호 · 소수점만 있는 십진 문자열이어야 함
// (지수 · 분수 표기는 거절 — parseRat 과 같은 규칙).
func ScaledPrice(price, factor string) (string, error) {
	p, err := parseRat("price", price)
	if err != nil {
		return "", err
	}
	f, err := parseRat("factor", factor)
	if err != nil {
		return "", err
	}
	return formatPrice(p.Mul(p, f)), nil
}
