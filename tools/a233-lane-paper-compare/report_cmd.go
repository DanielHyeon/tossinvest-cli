package main

import (
	"fmt"
	"io"
)

// report_cmd.go 는 report 명령임(r1i 셋째 지시 — 사람 회신 2026-12-17 「검증을 report 명령에 건다」).
// 상태를 한 번 읽고(readState) → 그 바이트로 검증(judgeState — verify 와 같은 판정, 판은 만들지 않음: cur nil) → 통과하면 같은 바이트로 그림(drawReport).
// 검증이 갈리면 stdout 에 아무것도 쓰지 않고 거부함 — 자동 보정 없음, 사유 글자(state_unreadable · state_mismatch)와 불일치 목록은 verify 그대로.
// 검증을 끄는 인자 · 환경변수 · 빌드 태그는 없음(r1i_report_gate_test.go 가 이 본문의 모양까지 구조로 고정 — 문장 순서를 바꾸면 그 시험이 깨짐).
func reportCommand(state, asOf string, stdout io.Writer) error {
	s := readState(state)
	if _, _, err := judgeState(s, nil); err != nil {
		return fmt.Errorf("a233: report refused — %w", err)
	}
	// 검증이 끝난 순간의 관찰점(시험 전용 stateTrace — 생산에서는 nil): 이 뒤에 디스크가 바뀌어도 그리기는 위의 s 만 씀.
	trace("verified", state)
	out, err := drawReport(s, asOf)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, out)
	return err
}
