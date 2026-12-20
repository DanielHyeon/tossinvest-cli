package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
)

// r1l_mirror_gap_test.go 는 r1l(사람 결정 D10 142 — 2026-12-20 「거울에 없는 숫자 다섯: 넣음」)의 시험임:
// 지수 봉 구멍 문턱 셋(2 · 9 · 3) · 상한 사다리(0.9 / 0.7 / 0.5) · 창 확인 시간 상한(60초)이 거울 rule.regime 묶음에 있는지 고정함.
// 기대값은 전부 손으로 적음(같은 선언에서 읽어 견주면 무엇이든 통과). 키 ↔ 선언 결속은 r1MirrorRefs(TestR1PinMirrorKeysReadNamedDeclarations)가 맡음.

// r1lRegimeLeaves 는 rule.regime 묶음의 잎 경로 순서임 — 기존 셋 뒤에 구멍 묶음 넷 → 창 확인 묶음 둘(D10 142 (가) · (나), D10 110 「뜻이 가까운 키 바로 뒤」).
var r1lRegimeLeaves = []string{
	"rule.regime.ma20_days", "rule.regime.ma200_days", "rule.regime.stale_trading_days",
	"rule.regime.index_bar_gaps.normal_max", "rule.regime.index_bar_gaps.downgrade_max", "rule.regime.index_bar_gaps.recent_limit",
	"rule.regime.index_bar_gaps.cap_ladder",
	"rule.regime.window_check.time_limit_seconds", "rule.regime.window_check.kind",
}

// r1lCheck 는 거울 바이트 하나(코드 출력 또는 저장소 파일)의 새 키 값 · 자리를 손 기대값과 견줌.
func r1lCheck(t *testing.T, name string, b []byte) {
	t.Helper()
	var doc struct {
		Rule struct {
			Regime struct {
				Gaps struct {
					NormalMax    json.RawMessage `json:"normal_max"`
					DowngradeMax json.RawMessage `json:"downgrade_max"`
					RecentLimit  json.RawMessage `json:"recent_limit"`
					CapLadder    json.RawMessage `json:"cap_ladder"`
				} `json:"index_bar_gaps"`
				Window struct {
					TimeLimitSeconds json.RawMessage `json:"time_limit_seconds"`
					Kind             string          `json:"kind"`
				} `json:"window_check"`
			} `json:"regime"`
		} `json:"rule"`
	}
	// 모르는 필드는 허용(거울 전체를 읽음) — 대신 아래 잎 순서 단언이 묶음 안 키 집합을 정확히 고정함.
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%s: 거울을 못 읽음: %v", name, err)
	}
	g, w := doc.Rule.Regime.Gaps, doc.Rule.Regime.Window
	// 값은 압축한 JSON 원문으로 견줌 — 수 표기(따옴표 없음)와 사다리 순서(공격 → 중립 → 방어)까지 고정(json.Number 로 읽으면 글자 "2" 도 받아들임).
	for _, c := range []struct {
		key  string
		got  json.RawMessage
		want string
	}{
		{"index_bar_gaps.normal_max", g.NormalMax, "2"},
		{"index_bar_gaps.downgrade_max", g.DowngradeMax, "9"},
		{"index_bar_gaps.recent_limit", g.RecentLimit, "3"},
		{"index_bar_gaps.cap_ladder", g.CapLadder, "[0.9,0.7,0.5]"},
		{"window_check.time_limit_seconds", w.TimeLimitSeconds, "60"},
	} {
		var got bytes.Buffer
		if len(c.got) > 0 {
			if err := json.Compact(&got, c.got); err != nil {
				t.Fatalf("%s: rule.regime.%s 압축 실패: %v", name, c.key, err)
			}
		}
		if got.String() != c.want {
			t.Errorf("%s: rule.regime.%s = %s, want %s", name, c.key, got.String(), c.want)
		}
	}
	// kind 는 60초의 성격 글(사람 조건 ② — 매수 비율 · 판정 문턱이 아니라 실행 시간 상한). 숫자 없음 · 넘었을 때 남는 사유 글자를 담음.
	if w.Kind == "" {
		t.Errorf("%s: rule.regime.window_check.kind 가 빈 글자", name)
	}
	if strings.ContainsFunc(w.Kind, unicode.IsDigit) {
		t.Errorf("%s: rule.regime.window_check.kind 에 숫자 — %q", name, w.Kind)
	}
	for _, part := range []string{"시간 상한", "index_window_unverified"} {
		if !strings.Contains(w.Kind, part) {
			t.Errorf("%s: rule.regime.window_check.kind 에 %q 없음 — %q", name, part, w.Kind)
		}
	}
	leaves, err := rulesOrderedLeaves(b)
	if err != nil {
		t.Fatalf("%s: 잎 경로를 못 읽음: %v", name, err)
	}
	var regime []string
	for _, p := range leaves {
		if strings.HasPrefix(p, "rule.regime.") {
			regime = append(regime, p)
		}
	}
	if !slices.Equal(regime, r1lRegimeLeaves) {
		t.Errorf("%s: rule.regime 잎 순서\n got %q\nwant %q", name, regime, r1lRegimeLeaves)
	}
}

// TestR1lMirrorGapNumbers 는 코드 출력(rulesMirror)과 저장소의 지금 판 파일 둘 다에서 새 키 여섯의 값 · 자리를 고정함.
func TestR1lMirrorGapNumbers(t *testing.T) {
	code, err := rulesMirror()
	if err != nil {
		t.Fatalf("rulesMirror: %v", err)
	}
	r1lCheck(t, "rulesMirror", code)
	r1lCheck(t, rulesFilePath(t), readRulesFile(t))
}

// TestR1lWindowTimeLimitWholeSeconds 는 거울이 초 단위 정수로 적는 windowTimeLimit 이 초로 나누어떨어짐을 고정함 —
// 60.5초 같은 값이면 거울은 60 으로 잘려 적히고 표류 시험(코드 ↔ 파일)도 둘 다 60 이라 통과하므로 여기서 멈춤.
func TestR1lWindowTimeLimitWholeSeconds(t *testing.T) {
	if windowTimeLimit%time.Second != 0 || windowTimeLimit <= 0 {
		t.Errorf("windowTimeLimit %v 가 양의 초 단위 정수가 아님 — 거울 time_limit_seconds 가 잘려 적힘", windowTimeLimit)
	}
}
