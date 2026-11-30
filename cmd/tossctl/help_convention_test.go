package main

import (
	"os"
	"strings"
	"testing"
	"unicode"

	"github.com/JungHoonGhae/tossinvest-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// TestMain pins the i18n locale to English before running this package's
// tests so TestShortDescriptionsAreEnglish sees English Short strings
// regardless of the host environment's TOSSCTL_LANG/LANG settings, and runs
// them inside a temporary box so default data/config paths never reach the real
// home directory (a210, a210_isolated_home_test.go).
func TestMain(m *testing.M) {
	i18n.SetLang("en")
	// a210 — 시험 전체를 임시 상자 안에서 돌림(운영 audit · 설정 기본 경로 차단, a210_isolated_home_test.go)
	os.Exit(a210RunBoxed(m))
}

// leafCommands walks the tree and returns commands that actually run (RunE/Run set).
func leafCommands(root *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.RunE != nil || c.Run != nil {
			out = append(out, c)
		}
		for _, ch := range c.Commands() {
			walk(ch)
		}
	}
	walk(root)
	return out
}

// allCommands walks the whole tree including grouping parents.
func allCommands(root *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		out = append(out, c)
		for _, ch := range c.Commands() {
			walk(ch)
		}
	}
	walk(root)
	return out
}

func hasHangul(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hangul) {
			return true
		}
	}
	return false
}

func TestShortDescriptionsAreEnglish(t *testing.T) {
	for _, c := range allCommands(newRootCmd()) {
		path := c.CommandPath()
		if c.Short == "" {
			continue // grouping parent without Short is allowed
		}
		if hasHangul(c.Short) {
			t.Errorf("%s: Short contains Hangul: %q", path, c.Short)
		}
		if strings.HasSuffix(c.Short, ".") {
			t.Errorf("%s: Short should not end with a period: %q", path, c.Short)
		}
		for _, banned := range []string{"공식 API", "TODO", "WTS-only"} {
			if strings.Contains(c.Short, banned) {
				t.Errorf("%s: Short contains banned token %q: %q", path, banned, c.Short)
			}
		}
	}
}

func TestLeafCommandsHaveSourceAnnotation(t *testing.T) {
	// local = command hits no remote market/account API (version, config, doctor,
	// local session ops). official/wts/both = data source for remote commands.
	valid := map[string]bool{"official": true, "wts": true, "both": true, "local": true}
	for _, c := range leafCommands(newRootCmd()) {
		src, ok := c.Annotations["source"]
		if !ok {
			t.Errorf("%s: missing 'source' annotation", c.CommandPath())
			continue
		}
		if !valid[src] {
			t.Errorf("%s: invalid source %q (want official|wts|both|local)", c.CommandPath(), src)
		}
	}
}

func TestMutatingAnnotationOnTradeCommands(t *testing.T) {
	wantMutating := map[string]bool{
		// `ops call` reaches the same write operations `order` does — it dispatches
		// through the same trading.Service gate — so it must declare itself too.
		// Everything else here is a typed trade action.
		"tossctl ops call": true,
		// flatten-all cancels every order and sells every position (task 4.5).
		// It is the most consequential trade action here, so it declares itself
		// like the rest.
		"tossctl flatten-all": true,
		// verify run places live orders — one minimum-quantity limit order at a
		// time, each confirmed at a terminal and cancelled in the same step
		// (verify-execution-capability task 1.5). `verify status` and `verify
		// report` read the local record only and are not listed here.
		"tossctl verify run": true,
		// verify abort cancels what the verification is still holding. It sends
		// only cancels — the safe direction — but a cancel is a live request and
		// the whole reason this command exists is that the objects it reaches are
		// ones no automatic path may touch (verify-observes-the-trigger).
		"tossctl verify abort": true,
		// a121: verify reconcile 은 주문을 내지 않지만(공식 GET 만) 기록에 영속 대사 사건을 쓰고 사람 승인(y/N)을
		// 요구한다 — 같은 운영자 명령 가족이라 자동 실행 금지 표지를 단다(design 「로트 1 처분」 S2).
		"tossctl verify reconcile": true,
		// console drives the same verify runner from a loopback page
		// (verify-execution-capability task 1.6). It places live orders only
		// through that runner and only after the typed approval, but it *can*
		// place them, so it declares itself like `verify run` does.
		"tossctl console": true,
		// engine run drives the reconciliation, exit-observation and fill-detection
		// loops (add-engine-runtime task 1.2). The exit observer places real
		// reduce-only orders once the automation gate is verified, so it declares
		// itself even though interlock clause 6 makes a verified gate unreachable
		// in this build: the annotation describes what the command is, not what
		// this build happens to permit.
		"tossctl engine run": true,
		// a066 5.5(design D8): 진입 손실 잠금 · RISK_OVERAGE latch 의 운영자 해제. 주문은 내지 않지만
		// 노출 증가를 다시 여는 완화이고, 사용자 결정(2026-09-28)이 "tossctl mutating 명령(자동 실행 불가)"을
		// 진입점으로 정했다. 읽기 전용 `engine risk-latch-show` 는 여기 없다.
		"tossctl engine entry-lock-release": true,
		"tossctl engine risk-latch-release": true,
		// a092 단위 ④: 사람의 운영 모드 완화(노출 증가를 다시 여는 완화 — 같은 사용자 결정 가족)와, 원장을 쓰고 진입
		// 래치를 푸는 알림 승인(Manager 판정 4 · a092 C17). 둘 다 주문은 내지 않음 — 자동 실행 금지 표지.
		"tossctl engine mode-release": true,
		"tossctl engine alerts ack":   true,
		// a094 D−4.5: park(UNRESOLVED_IN_DOUBT) 해동 — 원장 전이와 발의 해제를 하는 운영자 해소(주문은 내지 않음). 같은 완화
		// 명령 가족 계약이라 자동 실행 금지 표지를 단다.
		"tossctl engine attempt-resolve": true,
		// a206: 닫힌 포지션의 exit_events 판정 증거를 비우고 VACUUM 하는 정비(주문은 내지 않음). 원장 행을 고치는 운영자 명령이라
		// 같은 가족의 자동 실행 금지 표지를 단다.
		"tossctl engine exit-evidence-compact": true,
		"tossctl order place":                  true,
		"tossctl order cancel":                 true,
		"tossctl order amend":                  true,
		"tossctl order conditional place":      true,
		"tossctl order conditional cancel":     true,
		"tossctl order conditional modify":     true,
	}
	for _, c := range leafCommands(newRootCmd()) {
		path := c.CommandPath()
		isMut := c.Annotations["mutating"] == "true"
		if wantMutating[path] && !isMut {
			t.Errorf("%s: expected mutating=true annotation", path)
		}
		if !wantMutating[path] && isMut {
			t.Errorf("%s: unexpected mutating=true (only trade actions should mutate): %q", path, c.Annotations["mutating"])
		}
	}
}
