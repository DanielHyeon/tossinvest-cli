package main

// r1c_rules_check_test.go 는 로트 C 의 입력 검증 시험임(사람 회신 2026-12-15 D10 121 — 「최근 주 6 이상에서 slice panic → 입력 검증으로 닫는다」).
// 판정 함수(checkBottomRecentWeeks — 값을 인자로) · 지금 상수(rulesCheck) · 명령 시작의 자리(cli 의 startRulesCheck seam)를 따로 고정함.

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestR1cBottomRecentWeeksRange 는 「최근 주」 범위 2 ~ 창 길이 − 1 을 창 6 에서 고정함: 1 → 오류(아래쪽 2 미만) · 2 → 통과 · 5 → 통과 ·
// 6 → 오류(= 창 길이 — weeklyBottomOf 의 앞 창 w[len(w)-bottomWeeksAfterOldest(6) : len(w)-6] 이 뒤집혀 panic 나는 값). 오류 문구에 거울 키 · 받은 값 · 허용 범위.
func TestR1cBottomRecentWeeksRange(t *testing.T) {
	for _, c := range []struct {
		recent int
		ok     bool
	}{{1, false}, {2, true}, {5, true}, {6, false}} {
		err := checkBottomRecentWeeks(c.recent, 6)
		if (err == nil) != c.ok {
			t.Errorf("최근 주 %d · 창 6: err %v, want 통과 %v", c.recent, err, c.ok)
			continue
		}
		if err != nil {
			for _, w := range []string{"rule.laneB.reentry.bottom.recent_weeks", fmt.Sprintf("= %d ", c.recent), "allowed 2 ~ 5", "bottom_weeks 6 − 1"} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("최근 주 %d: 오류 %q 에 %q 없음", c.recent, err, w)
				}
			}
			if strings.Contains(err.Error(), "\n") {
				t.Errorf("오류가 한 줄이 아님: %q", err)
			}
		}
	}
}

// TestR1cRulesCheckCurrentPasses 는 지금 상수(최근 주 2 · 창 6)가 검사를 통과함을 고정함 — 이 검증은 지금 값에서 아무것도 거부하지 않음.
func TestR1cRulesCheckCurrentPasses(t *testing.T) {
	if err := rulesCheck(); err != nil {
		t.Errorf("지금 상수가 거부됨: %v", err)
	}
	if startRulesCheck == nil {
		t.Fatal("startRulesCheck seam 이 비었음")
	}
}

// TestR1cRulesCheckStopsEveryCommand 는 검사가 오류를 내면 cli 가 어느 명령이든 상태 · 조회 · 계산에 닿기 전에 종료 코드 1 과 그 한 줄로 멈춤을 고정함
// (verify · report · rules-dump · run). 같은 세계에서 seam 을 되돌리면 각 명령이 정상으로 돎(양성 대조 — 멈춤이 검사 때문임).
func TestR1cRulesCheckStopsEveryCommand(t *testing.T) {
	boom := errors.New("a233: rule.laneB.reentry.bottom.recent_weeks = 6 out of range — boom")
	fail := func(t *testing.T) {
		startRulesCheck = func() error { return boom }
		t.Cleanup(func() { startRulesCheck = rulesCheck })
	}
	stopped := func(t *testing.T, name string, rc int, out, errOut string) {
		t.Helper()
		if rc != 1 || errOut != "a233-lane-paper-compare: "+boom.Error()+"\n" || out != "" {
			t.Errorf("%s: rc %d stdout %q stderr %q, want rc 1 · stdout 없음 · stderr 그 한 줄", name, rc, out, errOut)
		}
	}
	t.Run("verify report rules-dump", func(t *testing.T) {
		root := realState(t)
		asOf := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301]
		before := treeDigest(t, root)
		fail(t)
		for _, args := range [][]string{{"verify", "--state", root}, {"report", "--state", root, "--as-of", asOf}, {"rules-dump"}} {
			var out, errb bytes.Buffer
			rc := cli(args, &out, &errb)
			stopped(t, args[0], rc, out.String(), errb.String())
		}
		if treeDigest(t, root) != before {
			t.Error("상태 트리가 바뀜")
		}
		startRulesCheck = rulesCheck
		for _, args := range [][]string{{"verify", "--state", root}, {"report", "--state", root, "--as-of", asOf}, {"rules-dump"}} {
			var out, errb bytes.Buffer
			if rc := cli(args, &out, &errb); rc != 0 || out.Len() == 0 {
				t.Errorf("대조 %s: rc %d stdout %d 바이트 stderr %q", args[0], rc, out.Len(), errb.String())
			}
		}
	})
	t.Run("run", func(t *testing.T) {
		day := "2025-10-27"
		at := atKST(day, 15, 45)
		args := []string{"--market", "KR", "--date", day, "--stage", "fills"}
		w := newRunWorld(t, []string{day})
		fail(t)
		rc, out, errOut := w.run(t, at, args...)
		stopped(t, "run", rc, out, errOut)
		if n := w.f.hitCount(); n != 0 || w.opened != 0 || w.discOpens != 0 {
			t.Errorf("공식 서버 요청 %d · 클라이언트 열기 공식 %d · 공시 %d, want 0", n, w.opened, w.discOpens)
		}
		if n := r1StageCount(t, w.state); n != 0 {
			t.Errorf("단계 %d 개를 씀, want 0", n)
		}
		startRulesCheck = rulesCheck
		if rc, _, errOut := w.run(t, at, args...); rc != 0 || w.f.hitCount() == 0 || r1StageCount(t, w.state) == 0 {
			t.Errorf("대조 run rc %d 요청 %d 단계 %d err %q", rc, w.f.hitCount(), r1StageCount(t, w.state), errOut)
		}
	})
}
