package main

import "testing"

// r1g_jsontag_test.go 는 r1g(셋째 리뷰 처분 1번 — 생존 M14 닫기, 시험 전용)의 시험임:
// rulesJSONTag 는 구조체에 없는 필드 이름을 받으면 멈춤(거울에 빈 store_field 가 조용히 적히는 것을 막는 가드).
// 지금까지 그 가드가 서는 입력(없는 필드)을 만드는 시험이 없어 가드를 `return ""` 로 바꾼 변이가 스위트를 통과했음.

// TestRulesJSONTagNoFieldStops 는 ① 없는 필드 이름이면 멈추고 멈춘 값이 글자 그대로 「a233: rules-dump: no field <이름>」 임
// ② 있는 필드는 json 태그 이름을 그대로 돌려줌을 고정함. 멈춤은 recover 로 받아 단언함 — 시험 자신이 panic 으로 죽지 않음.
func TestRulesJSONTagNoFieldStops(t *testing.T) {
	if got := rulesJSONTag(Position{}, "EntryATR"); got != "entry_atr" {
		t.Fatalf("rulesJSONTag(Position{}, EntryATR) = %q, want %q", got, "entry_atr")
	}

	// 멈춘 값과 멈췄는지를 recover 로 받아 돌려줌(멈추지 않으면 stopped=false).
	call := func() (got string, val any, stopped bool) {
		defer func() {
			if r := recover(); r != nil {
				val, stopped = r, true
			}
		}()
		got = rulesJSONTag(Position{}, "NoSuchFieldR1g")
		return got, nil, false
	}
	got, val, stopped := call()
	if !stopped {
		t.Fatalf("없는 필드에서 멈추지 않음 — %q 를 돌려줌", got)
	}
	if msg, ok := val.(string); !ok || msg != "a233: rules-dump: no field NoSuchFieldR1g" {
		t.Fatalf("멈춘 값 = %#v, want %q", val, "a233: rules-dump: no field NoSuchFieldR1g")
	}
}
