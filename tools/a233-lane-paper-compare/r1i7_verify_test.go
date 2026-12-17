package main

// r1i7_verify_test.go 는 r1i 후속 시험 전용 로트(r1i7 — Manager 독립 변이 생존 N29 · N28)의 시험임:
// 불일치 목록이 처음 갈린 단계의 갈린 파일 전부를 담음(N29 — 지정 시험의 변조는 단계마다 파일 하나만 갈랐음),
// 값 한 칸의 글자 상한 120 + 「…」 · 줄바꿈 없는 한 줄(N28 — 지정 시험 TestR1iDiffListCap 은 줄 수 상한 20 만 쟀음).
// 근거 실행은 analysis/measurements/r1i7-premeasure.txt. 지어낸 값만.

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// r1i7TwoFilesDiffer 는 TestR1iVerifyReasonsAndList 의 갈래임: 한 단계(KR days[299] 신호)에서 signals.json 과 accounts.json 이 함께 갈리면
// 불일치 목록에 두 파일의 항목이 다 있음(줄 글자 그대로 — 파일 이름 · 항목 · 저장값 · 다시 계산한 값).
func r1i7TwoFilesDiffer(t *testing.T) {
	t.Run("signals and accounts of one stage (N29)", func(t *testing.T) {
		day := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[299]
		root := t.TempDir()
		copyTree(t, realState(t), root)
		r1iBump(t, stagePath(root, MarketKR, day, stageSignals, "signals.json"), `"pass":true`, `"pass":false`)
		// 계좌 B KR 현금(지어낸 시험 세계 값 3000000)에 숫자 하나를 덧붙임 — 해석은 되는 변조.
		r1iBump(t, stagePath(root, MarketKR, day, stageSignals, "accounts.json"), `"id":"B","cash":{"KR":"3000000"`, `"id":"B","cash":{"KR":"30000001"`)
		_, err := Verify(root)
		for _, w := range []string{
			"\n  - signals.json [0].pass: 저장값 false · 다시 계산한 값 true",
			"\n  - accounts.json ledger.accounts[1].cash.KR: 저장값 \"30000001\" · 다시 계산한 값 \"3000000\"",
		} {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("verify error %v\nlacks %q", err, w)
			}
		}
	})
}

// r1i7ValueCap 는 TestR1iDiffListCap 의 갈래임: 불일치 목록 한 칸(저장값 · 다시 계산한 값)은 120 글자까지 그대로, 넘으면 정확히 120 글자 + 「…」,
// JSON 으로 안 읽히는 저장본(파일 전체 한 칸)의 줄바꿈은 한 줄로 접힘. 글자 수는 바이트가 아니라 글자(한글 칸으로 잼).
func r1i7ValueCap(t *testing.T) {
	t.Run("value cell cap 120 (N28)", func(t *testing.T) {
		for _, c := range []struct {
			chars int  // 칸의 글자 수(JSON 따옴표 포함)
			cut   bool // 잘리는지
		}{{119, false}, {120, false}, {121, true}, {400, true}} {
			v := `"` + strings.Repeat("가", c.chars-2) + `"`
			rows := jsonDiffRows("accounts.json", []byte(`{"k":`+v+`}`), []byte(`{"k":"x"}`))
			const pre, post = "accounts.json k: 저장값 ", ` · 다시 계산한 값 "x"`
			if len(rows) != 1 || !strings.HasPrefix(rows[0], pre) || !strings.HasSuffix(rows[0], post) {
				t.Fatalf("%d chars: rows %q", c.chars, rows)
			}
			cell := strings.TrimSuffix(strings.TrimPrefix(rows[0], pre), post)
			want := v
			if c.cut {
				want = string([]rune(v)[:120]) + "…"
			}
			if cell != want || c.cut && (utf8.RuneCountInString(cell) != 121 || !strings.HasSuffix(cell, "…")) {
				t.Errorf("%d chars: cell %d chars %q, want %d chars %q", c.chars, utf8.RuneCountInString(cell), cell, utf8.RuneCountInString(want), want)
			}
		}
		rows := jsonDiffRows("signals.json", []byte("[\n  {\"a\":\n"), []byte("[]"))
		if len(rows) != 1 || rows[0] != `signals.json (전체): 저장값 [ {"a": · 다시 계산한 값 []` {
			t.Errorf("unparseable stored file: rows %q, want one line", rows)
		}
	})
}
