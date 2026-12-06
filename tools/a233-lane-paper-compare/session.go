package main

// IsRegularLabel 은 이름표 ts 가 market 의 day(현지 날짜 YYYY-MM-DD) 정규장 봉인지 판정함.
func IsRegularLabel(m Market, day, ts string) (bool, error) {
	return false, errNotImplemented
}

// RegularBars 는 정규장 봉만 남겨 시각 오름차순으로 돌려줌.
func RegularBars(m Market, day string, bars []Bar) ([]Bar, error) {
	return nil, errNotImplemented
}
