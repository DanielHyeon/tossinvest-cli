package main

import (
	"fmt"
	"sort"
	"strings"
)

// defaultRanking 은 --ranking 기본값 — a188 이전과 같은 거래대금 상위 순위.
const defaultRanking = "MARKET_TRADING_AMOUNT"

// rankingSpec 은 순위 하나의 선택 규칙 낱말과 요청 기간(duration).
type rankingSpec struct {
	word     string
	duration string
}

// rankings 는 --ranking 허용값 표 한 곳(a188 design D2·D2'·D3) — 허용값·규칙 낱말·요청 기간·문구가 모두 여기서 나옴.
// 기본 순위는 옛 이름 「top」과 realtime 을 그대로 씀 — a184 2판이 그 이름을 고정값과 대조하므로 바꾸면 그날 정지함.
var rankings = map[string]rankingSpec{
	defaultRanking: {word: "top", duration: "realtime"},
	// 급상승은 realtime 을 공식 API 가 400 으로 거절함(스냅숏 /api/v1/rankings 설명) — 1d 를 씀(design D2').
	"TOP_GAINERS": {word: "gainers", duration: "1d"},
}

// rankingType·rankingDuration 은 판단 종목을 뽑는 공식 순위와 그 기간 — 기동 때 setRanking 이 한 번만 정함(design D1).
// probe.cycle 이 랭킹 요청과 입력 상태 ranking_type 에, selectionRuleFor 가 규칙 이름에 읽음.
// shortcut: 프로세스 하나가 순위 하나만 씀, 한 프로세스에서 순위를 둘 이상 쓰게 되면 config 필드로 옮김.
var (
	rankingType     = defaultRanking
	rankingDuration = rankings[defaultRanking].duration
)

// rankingChoices 는 허용값을 따옴표로 묶어 기본값 먼저 「or」로 이은 문구(거절 문구·도움말 공용).
func rankingChoices() string {
	names := make([]string, 0, len(rankings))
	for name := range rankings {
		if name != defaultRanking {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	quoted := []string{fmt.Sprintf("%q", defaultRanking)}
	for _, name := range names {
		quoted = append(quoted, fmt.Sprintf("%q", name))
	}
	return strings.Join(quoted, " or ")
}

// setRanking 은 --ranking 값을 검사하고 순위·기간을 한 번 정함 — 대소문자를 고치지 않고, 빈 값·모르는 값은 측정 전에 거절함.
func setRanking(name string, explicitOut bool) error {
	spec, ok := rankings[name]
	if !ok {
		return fmt.Errorf("--ranking must be %s, got %q", rankingChoices(), name)
	}
	// 기본이 아닌 순위는 다른 로트 — 프로필 기본 원장에 섞이면 a184 가 정지하고 재기동 때 상대 로트 행까지 라벨될 수 있음(D6).
	if name != defaultRanking && !explicitOut {
		return fmt.Errorf("--ranking %s writes a separate lot; pass --out with a ledger directory of its own", name)
	}
	rankingType, rankingDuration = name, spec.duration
	return nil
}
