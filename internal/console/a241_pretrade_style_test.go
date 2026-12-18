package console

// a241 L1b — 「사기 전 확인」 전용 스타일의 범위 · 대비 시험(사람 결정 ①: 이 화면만 토스 참고 모양).
//
// 이 화면은 공통 스타일("style" 블록)을 싣지 않고 자기 블록("pretrade-style")만 실음. 그래서 공통 디자인 시험
// (TestNoSideTabAccentBorders · TestMotionContract · TestAmbientToneLegibility)이 이 블록을 보지 않음 —
// 같은 규칙을 여기서 이 블록에 걸고, 대비는 두 테마의 토큰을 직접 읽어 잼.

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// ptStyle 은 이 화면 전용 스타일 블록 본문임.
func ptStyle(t *testing.T) string {
	t.Helper()
	start := strings.Index(preTradeTemplates, `{{define "pretrade-style"}}`)
	if start < 0 {
		t.Fatal("pretrade-style 블록이 없음")
	}
	end := strings.Index(preTradeTemplates[start:], "{{end}}")
	return preTradeTemplates[start : start+end]
}

const ptScope = "[data-screen=buy-check]"

func TestA241PreTradeStyleIsScopedToThisScreen(t *testing.T) {
	css := ptStyle(t)
	if strings.Contains(css, ":root") || strings.Contains(css, "--surface-") || strings.Contains(css, "--ink-") {
		t.Error("이 화면 스타일이 공통 토큰(:root · --surface-* · --ink-*)을 건드림")
	}
	// 규칙마다 선택자가 이 화면 범위 안이어야 함(@media 는 감싸개라 뺌).
	for _, m := range regexp.MustCompile(`([^{}]+)\{`).FindAllStringSubmatch(css, -1) {
		sel := strings.TrimSpace(m[1])
		if sel == "" || strings.HasPrefix(sel, "@media") || strings.HasPrefix(sel, `{{define`) {
			continue
		}
		for _, part := range strings.Split(sel, ",") {
			if !strings.HasPrefix(strings.TrimSpace(part), "body"+ptScope) && !strings.HasPrefix(strings.TrimSpace(part), ptScope) {
				t.Errorf("범위 밖 선택자 %q", strings.TrimSpace(part))
			}
		}
	}
	// 공통 규칙 20 · 모션 시험과 같은 금지: 측면 띠 · 전환 all · blur · 키프레임 없음(이 화면은 움직임을 두지 않음).
	if m := regexp.MustCompile(`border-(?:left|right)\s*:\s*[2-9]px|inset\s+-?[2-9]px\s+0\s`).FindAllString(css, -1); len(m) != 0 {
		t.Errorf("측면 띠: %q", m)
	}
	for _, banned := range []string{"transition", "@keyframes", "animation", "blur(", "backdrop-filter", "cubic-bezier"} {
		if strings.Contains(css, banned) {
			t.Errorf("이 화면 스타일에 %q", banned)
		}
	}
	// 「추격 신호 없음」 · 「판정 못 함」 은 회색 — 초록(--bc-ok-*) 금지(사람 원문 P1-2).
	grey := regexp.MustCompile(`\.state\.none,[^{]*\.state\.unknown\{([^}]*)\}`).FindStringSubmatch(css)
	if grey == nil || strings.Contains(grey[1], "--bc-ok") || !strings.Contains(grey[1], "--bc-muted-bg") {
		t.Errorf("회색 상태 규칙 = %q", grey)
	}
	if !strings.Contains(css, ":focus-visible") {
		t.Error("포커스 링 규칙이 없음")
	}
	// 칩 줄은 좁은 화면에서 잘리지 않게 줄바꿈(사람 수정 요청 D1-7).
	if !regexp.MustCompile(`\.chips\{[^}]*flex-wrap:wrap`).MatchString(css) || regexp.MustCompile(`\.chips\{[^}]*overflow-x`).MatchString(css) {
		t.Error("칩 줄이 줄바꿈이 아님")
	}
}

func TestA241PreTradeColoursMeetWCAGInBothThemes(t *testing.T) {
	css := ptStyle(t)
	dark := strings.Index(css, "@media (prefers-color-scheme:dark)")
	if dark < 0 {
		t.Fatal("다크 테마 블록이 없음")
	}
	themes := map[string]string{"light": css[:dark], "dark": css[dark:]}
	// 본문 글자 4.5:1 — 글자 토큰 × 그 글자가 놓이는 면.
	text := [][2]string{
		{"ink", "card"}, {"ink2", "card"}, {"ink3", "card"}, {"ink", "bg"}, {"ink2", "bg"}, {"ink3", "bg"},
		{"on-blue", "blue"}, {"warn", "warn-bg"}, {"ink", "warn-bg"}, {"warn", "card"}, {"ink2", "muted-bg"},
		{"stop-tag", "stop-tag-bg"}, {"ok-ink", "ok-bg"}, {"card", "ink"}, {"stop-tag", "card"}, {"ink", "stop-tag-bg"},
	}
	// UI 경계 3:1 — 입력칸 · 라디오 · 칩 테두리와 버튼 · 포커스 링이 그 둘레 면과.
	ui := [][2]string{{"field-line", "card"}, {"field-line", "bg"}, {"blue", "card"}, {"blue", "bg"}}
	for name, block := range themes {
		hex := func(token string) [3]float64 {
			m := regexp.MustCompile(`--bc-` + token + `:#([0-9a-fA-F]{6})`).FindStringSubmatch(block)
			if m == nil {
				t.Fatalf("%s: --bc-%s 없음", name, token)
			}
			v, _ := strconv.ParseUint(m[1], 16, 32)
			return [3]float64{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}
		}
		for _, p := range text {
			if cr := contrastRatio(hex(p[0]), hex(p[1])); cr < 4.5 {
				t.Errorf("%s: --bc-%s on --bc-%s = %.2f, want >= 4.5", name, p[0], p[1], cr)
			}
		}
		for _, p := range ui {
			if cr := contrastRatio(hex(p[0]), hex(p[1])); cr < 3 {
				t.Errorf("%s: --bc-%s vs --bc-%s = %.2f, want >= 3", name, p[0], p[1], cr)
			}
		}
	}
}
