package main

import "fmt"

// defaultRanking 은 --ranking 기본값 — a188 이전과 같은 거래대금 상위 순위.
const defaultRanking = "MARKET_TRADING_AMOUNT"

// rankingType 은 판단 종목을 뽑는 공식 순위 — 기동 때 --ranking 으로 한 번만 정함(a188 design D1). probe.cycle 이
// 랭킹 요청과 입력 상태 ranking_type 에, selectionRuleFor 가 규칙 이름에 읽음.
// shortcut: 프로세스 하나가 순위 하나만 씀, 한 프로세스에서 순위를 둘 이상 쓰게 되면 config 필드로 옮김.
var rankingType = defaultRanking

// rankingRuleWords 는 --ranking 허용값과 선택 규칙 id 의 모집단 낱말(a188 design D2·D3).
// 기본 순위는 옛 이름 「top」을 그대로 씀 — a184 2판이 그 이름을 고정값과 대조하므로 바꾸면 그날 정지함.
var rankingRuleWords = map[string]string{
	defaultRanking: "top",
	"TOP_GAINERS":  "gainers",
}

// validateRanking 은 --ranking 값이 허용값인지 봄 — 대소문자를 고치지 않고, 빈 값·모르는 값은 측정 전에 거절함.
func validateRanking(value string) error {
	if _, ok := rankingRuleWords[value]; !ok {
		return fmt.Errorf(`--ranking must be "MARKET_TRADING_AMOUNT" or "TOP_GAINERS", got %q`, value)
	}
	return nil
}
