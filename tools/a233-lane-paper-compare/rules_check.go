package main

import "fmt"

// rules_check.go 는 규칙 값의 범위를 명령 시작에서 한 번 확인함(사람 회신 2026-12-15 D10 121 — 「최근 주 6 이상에서 slice panic → 로트 C에서
// 입력 검증으로 닫는다. 사람이 설정 값을 올렸을 때 panic이 아니라 명확한 오류로 떨어져야 한다」).
// 규칙 값은 파일이 아니라 Go 상수라 「적재 시점」 = 명령 시작(cli) — 상태 루트 · 조회 · 계산 전에 막고, 오류면 종료 코드 1 과 한 줄.
// 지금 값(최근 주 2 · 창 6)은 아무것도 거부하지 않음.

// checkBottomRecentWeeks 는 재진입 주봉 바닥의 「최근 주」 수 recent 가 2 이상 · 창 길이 window − 1 이하인지 봄(값을 인자로 받음 — 시험이 1 · 2 · 5 · 6 을 넣어 봄).
// 위쪽이 「창 길이 이하」 가 아니라 「창 길이 − 1」 인 까닭: weeklyBottomOf 는 앞 창을 w[len(w)-bottomWeeksAfterOldest(창) : len(w)-최근 주] 로 자르므로
// 최근 주가 창 길이와 같으면 자르는 범위가 뒤집혀 그 자리에서 panic(창 − 1 이면 앞 창이 비고 맨 앞 주만 기준 — panic 없음).
// 위 경계는 그 앞 창 시작과 같은 식 bottomWeeksAfterOldest 하나를 읽음(로트 C2 — 숫자가 두 곳에 따로 살면 창을 올리는 날 검사만 통과하고 panic).
// 아래쪽 2 는 사람 원문 「recent_weeks ≥ 2」.
func checkBottomRecentWeeks(recent, window int) error {
	if most := bottomWeeksAfterOldest(window); recent < 2 || recent > most {
		return fmt.Errorf("a233: rule.laneB.reentry.bottom.recent_weeks = %d out of range — allowed 2 ~ %d (rule.laneB.reentry.bottom_weeks %d − 1)", recent, most, window)
	}
	return nil
}

// rulesCheck 는 지금 상수로 위 검사를 부르는 진입점임.
func rulesCheck() error {
	return checkBottomRecentWeeks(laneBReentryBottomRecentWeeks, laneBReentryBottomWeeks)
}

// startRulesCheck 는 cli 가 명령 시작에서 부르는 자리임 — 시험이 오류를 끼우는 seam(생산 값은 rulesCheck, stageRulesStamp 선례).
var startRulesCheck = rulesCheck
