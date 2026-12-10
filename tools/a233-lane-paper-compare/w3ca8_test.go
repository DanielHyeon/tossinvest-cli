package main

// w3ca8_test.go 는 W3c-A8(사람 결정 D10 100 · 101 — 2026-12-10)의 시험임.
//   ⑴ 기수는 라벨의 「기」 앞 숫자(없으면 4자리 연도)를 정수로 읽어 비교함 — 문자열 비교 금지.
//   ⑵ 「(당)기」 는 공백 지운 라벨의 끝에 있을 때만 당기 표지.
//   ⑶ 당기 행이 여러 기수 묶음이면 가장 큰 기수 묶음의 행만 판정에 씀.
//   ⑷ 묶음이 둘 이상이고 가장 큰 묶음이 전부 빈 칸이면 옛 묶음으로 안 내려가고 확인 불가 audit_latest_period_blank.
//   ⑸ 당기 라벨이 서로 다른데 기수를 못 읽는 것이 하나라도 있으면 확인 불가 audit_period_unreadable(비적정 행이 있어도).
//   결정 1: 당기 라벨이 모두 같은 글이면 기수를 읽지 않고 한 묶음 · 결정 2: 최신 공란 코드는 옛 묶음이 있을 때만.
// 기대값 출처: design.md D10 100(규칙 명세 다섯) · D10 101(결정 넷 · 채운 세부의 승인) · analysis/measurements/w3ca8-premeasure.txt([3] 아홉 구성 · 라벨 모양).
// 기수 숫자는 지어낸 값(57 · 56 · 55 · 9 · 10 · 99 · 100), 감사인은 지어낸 「가나회계법인」(w3ca7Firm). 회사명 · 종목코드 · 실제 공시 문장 없음. 실호출 0.

import (
	"strings"
	"testing"
)

const (
	w3ca8C      = "제57기(당기)" // 가장 큰 기수(사전 측정의 c)
	w3ca8B      = "제56기(당기)" // 한 칸 밀려 「당기」 가 붙은 전기(b)
	w3ca8A      = "제55기(당기)" // 세 기수 모두 「당기」 인 모양의 전전기(a)
	w3ca8APrior = "제55기(전기)" // 37 회사 모양의 전전기(a — 「전기」 로 밀림)
)

// w3ca8R 는 사전 측정 [3] 의 칸 표기 하나로 행을 만듦 — 적정 · 비적정 · 없음B(빈 칸: 의견 없음 + 감사인 「-」) · 없음A(의견 없음 + 감사인 값 있음).
func w3ca8R(period, kind string) DartAuditRow {
	switch kind {
	case "적정":
		return w3ca7Row(period, w3ca7Op("적정의견"), w3ca7Firm)
	case "비적정":
		return w3ca7Row(period, w3ca7Op("한정의견"), w3ca7Firm)
	case "의견거절":
		return w3ca7Row(period, w3ca7Op("의견거절"), w3ca7Firm)
	case "없음B":
		return w3ca7Row(period, nil, "-")
	case "없음A":
		return w3ca7Row(period, nil, w3ca7Firm)
	}
	panic("w3ca8R: kind " + kind)
}

// w3ca8Rows 는 「라벨:칸」 을 공백으로 이은 글로 행 목록을 만듦(문서 순서 그대로).
func w3ca8Rows(labels map[string]string, spec string) []DartAuditRow {
	var rows []DartAuditRow
	for _, f := range strings.Fields(spec) {
		l, k, _ := strings.Cut(f, ":")
		rows = append(rows, w3ca8R(labels[l], k))
	}
	return rows
}

type w3ca8Want struct {
	out    DartAuditOutcome
	reason string
	word   string // 비적정일 때 걸린 낱말
}

func w3ca8Check(t *testing.T, name string, rows []DartAuditRow, w w3ca8Want) {
	t.Helper()
	v := w3ca7Verdict(rows...)
	if v.Outcome != w.out || v.Unconfirmed != w.reason || v.NonCleanWord != w.word {
		t.Errorf("%s: %+v, want %s %q word %q", name, v, w.out, w.reason, w.word)
	}
}

var (
	w3ca8Pass    = w3ca8Want{out: DartAuditPass}
	w3ca8Qual    = w3ca8Want{out: DartAuditNonClean, word: "한정"}
	w3ca8Absent  = w3ca8Want{out: DartAuditUnconfirmed, reason: dartAuditOpinionAbsent}
	w3ca8Blank   = w3ca8Want{out: DartAuditUnconfirmed, reason: dartAuditLatestBlank}
	w3ca8Unread  = w3ca8Want{out: DartAuditUnconfirmed, reason: dartAuditPeriodUnreadable}
	w3ca8CurNone = w3ca8Want{out: DartAuditUnconfirmed, reason: dartAuditCurrentAbsent}
)

// TestW3ca8PremeasureShapes 는 사전 측정 [3] 의 아홉 구성 전부임(여섯 행, 문서 순서 그대로 — c · b · a 는 회사 안 기수 순위).
// 「*」 가 없는 a 는 「제55기(전기)」(37 회사 모양), 「*」 가 붙은 a 는 「제55기(당기)」(세 기수 모두 「당기」 인 2 회사 모양).
func TestW3ca8PremeasureShapes(t *testing.T) {
	lb := map[string]string{"c*": w3ca8C, "b*": w3ca8B, "a*": w3ca8A, "a": w3ca8APrior}
	for _, tc := range []struct {
		spec string
		want w3ca8Want
	}{
		{"c*:적정 c*:적정 b*:적정 b*:적정 a:적정 a:적정", w3ca8Pass},        // 24 회사
		{"c*:적정 c*:없음B b*:적정 b*:없음B a:적정 a:없음B", w3ca8Pass},     // 9 회사
		{"c*:비적정 c*:비적정 b*:비적정 b*:비적정 a:비적정 a:비적정", w3ca8Qual},  // 2 회사
		{"c*:비적정 c*:없음B b*:비적정 b*:없음B a:적정 a:없음B", w3ca8Qual},   // 1 회사
		{"c*:없음B c*:없음B b*:없음B b*:없음B a:없음B a:없음B", w3ca8Blank}, // 1 회사 — 편집 전 audit_opinion_absent(사유만 바뀜)
		{"c*:적정 c*:없음A b*:적정 b*:없음A a:적정 a:적정", w3ca8Absent},    // 1 회사
		{"c*:적정 c*:없음B b*:적정 b*:없음B a:없음B a:없음B", w3ca8Pass},    // 1 회사
		{"c*:적정 c*:적정 b*:비적정 b*:비적정 a*:적정 a*:적정", w3ca8Pass},    // 1 회사 — 편집 전 비적정(발동 → 미발동)
		{"c*:적정 c*:적정 b*:적정 b*:적정 a*:적정 a*:적정", w3ca8Pass},      // 1 회사
	} {
		w3ca8Check(t, tc.spec, w3ca8Rows(lb, tc.spec), tc.want)
	}
}

// TestW3ca8LatestBlankHole 은 규칙 ⑷ 의 구멍임(실제 0 곳 — 합성): 가장 큰 묶음이 전부 빈 칸이면 옛 묶음이 적정이든 비적정이든 확인 불가 audit_latest_period_blank.
// 묶음이 하나뿐이면(같은 글이든 같은 기수의 다른 표기든) 지금처럼 audit_opinion_absent(D10 101 결정 2).
func TestW3ca8LatestBlankHole(t *testing.T) {
	for _, b := range w3ca7Blanks(w3ca8C) {
		for _, old := range []string{"적정", "비적정", "의견거절"} {
			rows := []DartAuditRow{b, b, w3ca8R(w3ca8B, old), w3ca8R(w3ca8B, old), w3ca8R(w3ca8APrior, "적정")}
			w3ca8Check(t, "latest blank, older "+old, rows, w3ca8Blank)
			// 최신 묶음이 문서 뒤쪽에 있어도 같음
			w3ca8Check(t, "older "+old+", latest blank last", []DartAuditRow{w3ca8R(w3ca8B, old), w3ca8R(w3ca8B, old), b, b}, w3ca8Blank)
		}
		// 묶음 하나 — 같은 글
		w3ca8Check(t, "one group same text all blank", []DartAuditRow{b, b, w3ca8R(w3ca8APrior, "적정")}, w3ca8Absent)
		// 묶음 하나 — 같은 기수의 다른 표기
		w3ca8Check(t, "one group two notations all blank", []DartAuditRow{b, w3ca7Row("제57기(당기)(주1)", nil, "-")}, w3ca8Absent)
	}
	// 최신 묶음에 빈 칸이 아닌 「의견 없음 + 감사인 값」 이 있으면 지금 사유 그대로(빈 칸 정의는 A7 그대로)
	w3ca8Check(t, "latest blank + absent with firm", []DartAuditRow{w3ca8R(w3ca8C, "없음B"), w3ca8R(w3ca8C, "없음A"), w3ca8R(w3ca8B, "적정")}, w3ca8Absent)
}

// TestW3ca8DirectionLatch 는 방향 걸쇠임 — 최신 묶음이 비적정이면 옛 묶음이 적정이어도 비적정(행 순서를 뒤집어도).
func TestW3ca8DirectionLatch(t *testing.T) {
	for _, rows := range [][]DartAuditRow{
		{w3ca8R(w3ca8C, "비적정"), w3ca8R(w3ca8C, "적정"), w3ca8R(w3ca8B, "적정"), w3ca8R(w3ca8B, "적정")},
		{w3ca8R(w3ca8B, "적정"), w3ca8R(w3ca8B, "적정"), w3ca8R(w3ca8C, "적정"), w3ca8R(w3ca8C, "비적정")},
		{w3ca8R(w3ca8A, "적정"), w3ca8R(w3ca8B, "적정"), w3ca8R(w3ca8C, "비적정"), w3ca8R(w3ca8C, "없음B")},
	} {
		v := w3ca7Verdict(rows...)
		if v.Outcome != DartAuditNonClean || v.NonCleanWord != "한정" || v.OpinionRaw != "한정의견" || v.OpinionSentence == "" {
			t.Errorf("latest nonclean, older clean: %+v, want nonclean 한정", v)
		}
	}
	// 옛 묶음의 모르는 표기 · 의견 없음은 판정에 영향 없음(가장 큰 묶음만 — ④)
	w3ca8Check(t, "older unknown", []DartAuditRow{w3ca8R(w3ca8C, "적정"), w3ca7Row(w3ca8B, w3ca7Op("검토의견"), w3ca7Firm)}, w3ca8Pass)
	w3ca8Check(t, "older absent with firm", []DartAuditRow{w3ca8R(w3ca8B, "없음A"), w3ca8R(w3ca8C, "적정")}, w3ca8Pass)
}

// TestW3ca8IntegerOrder 는 기수를 정수로 비교함을 고정함(⑴ — 문자열 비교면 「9」 > 「10」 · 「99」 > 「100」).
func TestW3ca8IntegerOrder(t *testing.T) {
	for _, p := range []struct{ newer, older string }{
		{"제10기(당기)", "제9기(당기)"},
		{"제100기(당기)", "제99기(당기)"},
		{"2025년(당기)", "2024년(당기)"},
		{"FY2025(당기)", "FY2024(당기)"},
		{"제57(당)기", "제56(당)기"}, // 「(당)기」 앞 숫자도 기 번호
	} {
		for _, order := range []bool{true, false} {
			nw, od := []DartAuditRow{w3ca8R(p.newer, "적정"), w3ca8R(p.newer, "적정")}, []DartAuditRow{w3ca8R(p.older, "비적정"), w3ca8R(p.older, "비적정")}
			clean := append(append([]DartAuditRow{}, nw...), od...)
			if !order {
				clean = append(append([]DartAuditRow{}, od...), nw...)
			}
			w3ca8Check(t, p.newer+" clean over "+p.older, clean, w3ca8Pass)
			nw, od = []DartAuditRow{w3ca8R(p.newer, "비적정")}, []DartAuditRow{w3ca8R(p.older, "적정")}
			rows := append(append([]DartAuditRow{}, nw...), od...)
			if !order {
				rows = append(append([]DartAuditRow{}, od...), nw...)
			}
			w3ca8Check(t, p.newer+" qualified over "+p.older, rows, w3ca8Qual)
		}
	}
}

// TestW3ca8SubWithDifferentTerms 는 분기 · 반기 표지가 붙어도 기 번호가 다르면 기 번호로 순서를 정함을 고정함(브리프 ③ 「기 번호가 다르면 기 번호로 순서」 —
// 표지가 달라 못 읽음은 같은 기 번호일 때만). 자기 리뷰 testing 지적: 표지 비교를 같은 기 번호에 한정하는 조건(seen)을 빼는 변이가 살아 있었음.
func TestW3ca8SubWithDifferentTerms(t *testing.T) {
	for _, rows := range [][]DartAuditRow{
		{w3ca8R("제56기(당기)", "비적정"), w3ca8R("제57기1분기(당기)", "적정")},
		{w3ca8R("제57기1분기(당기)", "적정"), w3ca8R("제56기(당기)", "비적정")},
		{w3ca8R("제56기(당기)제56기(당반기)", "비적정"), w3ca8R(w3ca8C, "적정")},
	} {
		w3ca8Check(t, rows[0].Period+" + "+rows[1].Period+" newer clean", rows, w3ca8Pass)
	}
	w3ca8Check(t, "newer qualified, older has sub", []DartAuditRow{w3ca8R(w3ca8C, "비적정"), w3ca8R("제56기(당기)제56기(당반기)", "적정")}, w3ca8Qual)
}

// TestW3ca8SameTextOneGroup 은 결정 1 임 — 당기 라벨이 모두 같은 글이면 기수를 읽지 않고 한 묶음(기수를 못 읽는 모양이어도).
// 실제 모양 셋(사전 측정 「못 읽는 모양」 — 각 1 회사): 전부 적정이면 통과(편집 전과 같은 판정). 전기 · 전전기는 의견거절로 채움 — 잘못 읽으면 드러남.
func TestW3ca8SameTextOneGroup(t *testing.T) {
	for _, s := range []struct{ cur, prior, pp string }{
		{"제××기(당기)", "제××기(전기)", "제××기(전전기)"},
		{"제57기1분기(당기)", "제56기(전기)", "제55기(전전기)"},
		{"제57기(당기)제57기(당반기)", "제56기(전기)제56기(전반기)", "제55기(전전기)제55기(전전반기)"},
	} {
		rows := []DartAuditRow{w3ca8R(s.cur, "적정"), w3ca8R(s.cur, "적정"), w3ca8R(s.prior, "의견거절"), w3ca8R(s.prior, "의견거절"), w3ca8R(s.pp, "의견거절"), w3ca8R(s.pp, "의견거절")}
		w3ca8Check(t, s.cur+" same text", rows, w3ca8Pass)
		w3ca8Check(t, s.cur+" same text + blank", []DartAuditRow{w3ca8R(s.cur, "적정"), w3ca8R(s.cur, "없음B")}, w3ca8Pass)
		w3ca8Check(t, s.cur+" same text all blank", []DartAuditRow{w3ca8R(s.cur, "없음B"), w3ca8R(s.cur, "없음B")}, w3ca8Absent)
		w3ca8Check(t, s.cur+" same text qualified", []DartAuditRow{w3ca8R(s.cur, "적정"), w3ca8R(s.cur, "비적정")}, w3ca8Qual)
		// 공백만 다른 라벨도 같은 글(공백 지운 글자열로 견줌)
		w3ca8Check(t, s.cur+" same text spaced", []DartAuditRow{w3ca8R(s.cur, "적정"), w3ca8R(" "+strings.Replace(s.cur, "(", "\n(", 1), "적정")}, w3ca8Pass)
	}
	// 「제××기(당기)」 는 기수를 못 읽음 — 통과는 같은 글 구제 덕(구제를 빼면 확인 불가가 됨)
	if _, ok := dartAuditPeriodKey("제××기(당기)"); ok {
		t.Errorf("제××기(당기) should be unreadable")
	}
}

// TestW3ca8Unreadable 은 ⑸ 임 — 당기 라벨이 서로 다른데 기수를 못 읽는 것이 하나라도 있으면 확인 불가 audit_period_unreadable.
// 그중 한 행이 비적정이어도(어느 자리든) 확인 불가 — 조용히 한쪽을 골라 읽지 않음.
func TestW3ca8Unreadable(t *testing.T) {
	for _, p := range [][2]string{
		{"제××기(당기)", w3ca8C},             // 숫자 없는 라벨
		{w3ca8C, "2025년(당기)"},            // 기 번호 꼴과 연도 꼴이 섞임
		{"제57기(당기)제56기(당반기)", w3ca8C},    // 한 라벨에 기 번호 둘
		{"제57기1분기(당기)", "제57기2분기(당기)"},   // 같은 기 번호에 분기 표지만 다름
		{w3ca8C, "제57기(당기)제57기(당반기)"},    // 같은 기 번호에 반기 표지만 다름
		{"2024년~2025년(당기)", "2025년(당기)"}, // 기 번호 없이 연도 둘
		{"FY(당기)", "(당기)"},               // 둘 다 숫자 없음
		{"20251231(당기)", "2024년(당기)"},    // 여덟 자리 숫자는 연도 아님(앞뒤 숫자 경계)
		{"120250(당기)", "2024년(당기)"},      // 여섯 자리 숫자 안의 「2025」 도 연도 아님
	} {
		for _, kinds := range [][2]string{{"적정", "적정"}, {"비적정", "적정"}, {"적정", "비적정"}, {"비적정", "비적정"}, {"없음B", "없음B"}} {
			name := p[0] + "/" + p[1] + " " + kinds[0] + "," + kinds[1]
			w3ca8Check(t, name, []DartAuditRow{w3ca8R(p[0], kinds[0]), w3ca8R(p[1], kinds[1]), w3ca8R(w3ca8APrior, "적정")}, w3ca8Unread)
			w3ca8Check(t, name+" reversed", []DartAuditRow{w3ca8R(p[1], kinds[1]), w3ca8R(p[0], kinds[0])}, w3ca8Unread)
		}
	}
	// 당기 행이 없으면 못 읽음이 아니라 지금 사유 그대로
	w3ca8Check(t, "no current rows", []DartAuditRow{w3ca8R(w3ca8APrior, "적정"), w3ca8R("제××기(전기)", "적정")}, w3ca8CurNone)
}

// TestW3ca8SameTermNotations 는 같은 기수의 다른 표기가 한 묶음임을 고정함 — 「(주1)」 꼬리 · 맨 앞 라벨에만 「제」 가 없는 실제 1 회사 모양 · 앞자리 0.
func TestW3ca8SameTermNotations(t *testing.T) {
	for _, p := range [][2]string{
		{"제57기(당기)", "제57기(당기)(주1)"},
		{"57기(당기)", "제57기(당기)"},
		{"제057기(당기)", "제57기(당기)"},
	} {
		// 같은 묶음의 두 표기 중 뒤 표기만 비적정 → 비적정(한 표기만 보면 통과로 샘)
		w3ca8Check(t, p[0]+"+"+p[1]+" qualified in 2nd notation",
			[]DartAuditRow{w3ca8R(p[0], "적정"), w3ca8R(p[1], "비적정"), w3ca8R(w3ca8B, "적정"), w3ca8R(w3ca8B, "적정")}, w3ca8Qual)
		w3ca8Check(t, p[0]+"+"+p[1]+" clean over older qualified",
			[]DartAuditRow{w3ca8R(p[0], "적정"), w3ca8R(p[1], "적정"), w3ca8R(w3ca8B, "비적정"), w3ca8R(w3ca8B, "비적정"), w3ca8R(w3ca8APrior, "적정")}, w3ca8Pass)
		// 실제 1 회사 모양 그대로: c기(당기) ×2 · 제b기(당기) ×2 · 제a기(전기) ×2
		w3ca8Check(t, p[0]+" pair, older pair qualified",
			[]DartAuditRow{w3ca8R(p[0], "적정"), w3ca8R(p[0], "적정"), w3ca8R(w3ca8B, "비적정"), w3ca8R(w3ca8B, "비적정"), w3ca8R(w3ca8APrior, "적정"), w3ca8R(w3ca8APrior, "적정")}, w3ca8Pass)
	}
}

// TestW3ca8SplitMarkEnd 는 ⑵ 임 — 「(당)기」 는 공백 지운 라벨의 끝에 있을 때만 당기, 「(당기)」 는 지금처럼 들어 있으면 당기.
func TestW3ca8SplitMarkEnd(t *testing.T) {
	for _, p := range []string{"제57(당)기", "제 57 (당) 기", "제57(당)기\n", "제57（당）기"} {
		if !dartAuditIsCurrent(p) {
			t.Errorf("%q should be current", p)
		}
	}
	for _, p := range []string{"제57(당)기(주1)", "제57(당)기\n(2025년)", "제57(당)", "제57(당)분기", "제57(당)반기"} {
		if dartAuditIsCurrent(p) {
			t.Errorf("%q should not be current", p)
		}
		w3ca8Check(t, p, []DartAuditRow{w3ca8R(p, "적정"), w3ca8R(p, "적정")}, w3ca8CurNone)
	}
	// 「(당기)」 뒤에 글이 붙은 실제 모양 여섯 — 그대로 당기(숫자는 지어낸 값)
	for _, p := range []string{"제57기(당기)(2025년)", "제57기(당기)(주1)", "제57기(당기)2025년", "제7기(당기)(2025년1~12월)", "제57기(당기)주1)",
		"제57기(당기)(2025년1월1일~2025년12월31일)"} {
		if !dartAuditIsCurrent(p) {
			t.Errorf("%q should stay current", p)
		}
		w3ca8Check(t, p, []DartAuditRow{w3ca8R(p, "적정"), w3ca8R(p, "적정"), w3ca8R("제56기(전기)", "의견거절")}, w3ca8Pass)
	}
}

// TestW3ca8PeriodKey 는 기수 읽기 도우미(dartAuditPeriodKey)의 표임 — Manager 측정 하네스가 직접 부르는 함수(D10 101 (가)).
func TestW3ca8PeriodKey(t *testing.T) {
	for _, tc := range []struct {
		label string
		ok    bool
		year  bool
		n     int
		sub   string
	}{
		{"제57기(당기)", true, false, 57, ""},
		{"제 57 기\n(당기)", true, false, 57, ""},
		{"57기(당기)", true, false, 57, ""},
		{"제057기(당기)", true, false, 57, ""},
		{"제57(당)기", true, false, 57, ""},
		{"제７기（당기）", true, false, 7, ""},
		{"제7기(당기)(2025년1~12월)", true, false, 7, ""}, // 기 번호가 있으면 연도는 안 봄
		{"제57기(당기)(2025년1월1일~2025년12월31일)", true, false, 57, ""},
		{"제57기1분기(당기)", true, false, 57, "1분기"},
		{"제57기(당기)제57기(당반기)", true, false, 57, "반기"},
		{"2025년(당기)", true, true, 2025, ""},
		{"FY2025(당기)", true, true, 2025, ""},
		{"1999년(당기)", true, true, 1999, ""},
		{"2025.12.31(당기)", true, true, 2025, ""},
		{"제××기(당기)", false, false, 0, ""},
		{"(당기)", false, false, 0, ""},
		{"제57기(당기)제56기(당반기)", false, false, 0, ""},
		{"2024년~2025년(당기)", false, false, 0, ""},
		{"20251231(당기)", false, false, 0, ""},
		{"120250(당기)", false, false, 0, ""},
		{"3025년(당기)", false, false, 0, ""},
		{"제99999999999999999999기(당기)", false, false, 0, ""},      // 정수 범위를 넘으면 못 읽음
		{"제57기(당기)99999999999999999999", false, false, 0, ""},    // 기 번호가 있어도 넘치는 숫자열이 하나라도 있으면 못 읽음(자기 리뷰 testing — 넘침 가드 자체를 고정)
		{"2025년(당기)(2025.1.1~2025.12.31)", true, true, 2025, ""}, // 기 번호 없이 같은 연도가 여러 번 → 한 값(자기 리뷰 testing — 연도 겹침 지움 고정)
	} {
		k, ok := dartAuditPeriodKey(tc.label)
		if ok != tc.ok || ok && (k.year != tc.year || k.n != tc.n || k.sub != tc.sub) {
			t.Errorf("%q: %+v ok=%v, want ok=%v year=%v n=%d sub=%q", tc.label, k, ok, tc.ok, tc.year, tc.n, tc.sub)
		}
	}
}

// TestW3ca8ReasonCodeNames 는 새 사유 코드 두 이름을 글자 그대로 고정함(D10 101 결정 3 — 바꾸려면 마이그레이션 목록).
func TestW3ca8ReasonCodeNames(t *testing.T) {
	if dartAuditLatestBlank != "audit_latest_period_blank" || dartAuditPeriodUnreadable != "audit_period_unreadable" {
		t.Errorf("reason codes %q %q", dartAuditLatestBlank, dartAuditPeriodUnreadable)
	}
}

// TestW3ca8ReportCountsNewCodes 는 새 사유 코드가 리포트 코드를 고치지 않고 세어짐을 고정함(리포트 시험 w3cc_report_test.go 의 방식).
//   - 실제 경로 모양: 조립이 판정을 Audit 에 싣고(assemble_laneb.go) 논리 손절이 사유를 결측에 더함(logicstop.go ③) → 「확인 불가」 로 셈.
//   - 접두 규칙: Audit 없는 기록의 결측 글자로 오면 「못 읽음」 코드별 내역에 글자 그대로(report_w3cc.go reportAuditCodePrefix — 지금 조립은 이 모양을 만들지 않음).
func TestW3ca8ReportCountsNewCodes(t *testing.T) {
	d1 := "2027-01-04"
	const pre = "- 감사의견(레인 B — 고유 종목·접수번호): "
	const us = " · US — (레인 B 는 KR 전용)"
	un := func(sym, filing, code string) LaneBRecord {
		return LaneBRecord{Symbol: sym, Missing: []string{code}, Audit: &LogicStopAudit{Outcome: "unconfirmed", Reason: code, FilingID: filing}}
	}
	ok := LaneBRecord{Symbol: "P", Missing: []string{}, LogicStop: w3ccStr(""), Audit: w3ccAudit("pass", "", "", "p1")}
	head, _ := w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: {
		un("L", "l1", "audit_latest_period_blank"), un("R", "r1", "audit_period_unreadable"), ok}}), d1)
	w3cbWant(t, "audit verdict head", head, "- 감사 판정 불가 — 2/3 (66.7%) · 확인 불가 2 · 못 읽음 0\n"+
		pre+"KR 확인 불가 2/3 (66.7%) · 못 읽음 0 · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
	nr := func(sym, code string) LaneBRecord { return LaneBRecord{Symbol: sym, Missing: []string{code}} }
	head, _ = w3cbReport(t, w3ccKR(t, []string{d1}, map[string][]LaneBRecord{d1: {
		nr("L", "audit_latest_period_blank"), nr("R", "audit_period_unreadable"), ok}}), d1)
	w3cbWant(t, "prefix head", head, "- 감사 판정 불가 — 2/3 (66.7%) · 확인 불가 0 · 못 읽음 2\n"+
		pre+"KR 확인 불가 0/1 (0.0%) · 못 읽음 2 (audit_latest_period_blank 1 · audit_period_unreadable 1) · 보고서 없음 0 · 단계 뒤 접수 0"+us+"\n")
}

// w3ca8GapLabels 는 기수 간격 가드(D10 102) 시험용 지어낸 라벨임 — 「75」 는 「57」 의 오타를 흉내 낸 값.
var w3ca8GapLabels = map[string]string{
	"75": "제75기(당기)", "57": "제57기(당기)", "56": "제56기(당기)", "55": "제55기(당기)", "54": "제54기(당기)",
	"50p": "제50기(전기)", // 당기 표지 없음 — 가드 밖
	"y25": "2025년(당기)", "y24": "2024년(당기)", "y23": "2023년(당기)",
}

// TestW3ca8GapGuard 는 서로 다른 기수를 크기순으로 놓아 이웃 차가 1 보다 크면 못 읽음(audit_period_unreadable)임을 고정함(D10 102).
// 막는 구멍: 오타 난 큰 기수(「제75기」)가 진짜 최신 비적정(「제57기」)을 옛 묶음으로 밀어 통과시킴. 방향은 안 가림 — 못 읽음은 비적정 행이 있어도 확인 불가.
func TestW3ca8GapGuard(t *testing.T) {
	for _, tc := range []struct {
		spec string
		want w3ca8Want
	}{
		// ① 큰 기수 적정 + 차 2 이상 작은 기수 비적정 → 통과가 아니라 못 읽음
		{"75:적정 75:적정 57:비적정 57:비적정", w3ca8Unread},
		{"57:적정 55:비적정", w3ca8Unread},
		// ② 반대 배치도 못 읽음
		{"75:비적정 57:적정", w3ca8Unread},
		{"57:비적정 55:적정", w3ca8Unread},
		// ③ 차 1 은 그대로 — 가장 큰 기수만 판정
		{"57:적정 56:비적정", w3ca8Pass},
		{"57:비적정 56:적정", w3ca8Qual},
		// ④ 세 묶음: 연속은 정상, 가운데가 빈 것은 못 읽음 — 위 둘은 차 1 · 아래가 차 2 인 구성 포함
		{"57:적정 56:적정 55:비적정", w3ca8Pass},
		{"57:적정 56:적정 54:비적정", w3ca8Unread},
		{"57:적정 55:적정 54:비적정", w3ca8Unread},
		// ⑤ 연도 꼴에도 같은 규칙
		{"y25:적정 y24:비적정", w3ca8Pass},
		{"y25:적정 y23:비적정", w3ca8Unread},
		// ⑥ 묶음 하나(당기 라벨 한 종류 · 같은 기수의 다른 표기)는 가드와 무관 — 표지 없는 먼 기수는 당기가 아님
		{"57:비적정 50p:적정", w3ca8Qual},
		{"57:적정 57:적정 50p:비적정", w3ca8Pass},
	} {
		w3ca8Check(t, tc.spec, w3ca8Rows(w3ca8GapLabels, tc.spec), tc.want)
	}
	w3ca8Check(t, "one group two notations, far prior", []DartAuditRow{
		w3ca8R("제57기(당기)", "비적정"), w3ca8R("제57기(당기)(주1)", "적정"), w3ca8R("제50기(전기)", "적정")}, w3ca8Qual)
}

// TestW3ca8GapGuardRowOrder 는 이웃을 문서 순서가 아니라 크기순으로 봄을 고정함 — 행을 섞어도 같은 결과.
func TestW3ca8GapGuardRowOrder(t *testing.T) {
	for _, tc := range []struct {
		spec string
		want w3ca8Want
	}{
		{"55:비적정 57:적정 56:적정", w3ca8Pass}, // 문서 순서 이웃 차 2 · 1, 크기순 1 · 1 → 정상
		{"57:적정 55:비적정 56:적정", w3ca8Pass},
		{"56:적정 54:비적정 57:적정", w3ca8Unread}, // 크기순 1 · 2 → 못 읽음
		{"54:비적정 57:적정 56:적정", w3ca8Unread},
	} {
		w3ca8Check(t, tc.spec, w3ca8Rows(w3ca8GapLabels, tc.spec), tc.want)
	}
}
