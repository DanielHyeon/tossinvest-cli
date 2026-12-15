package main

// r1e5_cb_test.go 는 전환사채 발행결정 「확인 단위」 규칙(사람 회신 2026-12-15 「가」 + 접수일 조건, D10 127 · 128 · 129)과
// 보류 종목 수리(D10 128 (라))를 고정함:
//   - 확인 단위 = 원 공시(대괄호 머리 없음) + 거기 붙은 머리 행. 목록에 어느 원 공시의 정정본인지 알 칸이 없어 「어떻게 묶어도 미확인」 일 때만 판정 불가.
//     계산: 단계 날짜 이하 발행결정 행(접수번호로 중복 걷음)을 (목록 접수일, 접수번호 숫자) 내림차순으로 훑음 — 상세 없는 행은 자기보다 늦은 머리 행 하나가 덮어야 함.
//   - 보류 행(이름이 「전환사채권발행결정」 을 포함하지만 같지 않음)의 접수번호에 상세가 없으면 판정 불가(cvbd_held_unconfirmed).
//   - 덮인 행 수는 기록 칸 cvbd_covered_by_amendment(관측만).
// 입력은 전부 지어낸 값(합성 복제 000100 · 레인 A 합성 종목) · 메모리 전송뿐(실호출 0).

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// r1e5Held 는 보류로 분류되는 지어낸 공시 이름임(포함하지만 같지 않음).
const r1e5Held = "주요사항보고서(전환사채권발행결정 철회)"

// r1e5Cvbd 는 기록 결측 중 cvbd_ 글자만(정렬)임.
func r1e5Cvbd(miss []string) []string {
	var out []string
	for _, m := range miss {
		if strings.HasPrefix(m, "cvbd_") {
			out = append(out, m)
		}
	}
	slices.Sort(out)
	return out
}

// r1e5Want 는 want 가 비면 확인 완료(사유 없음 "" · cvbd 결측 없음), 아니면 판정 불가(nil)이고 cvbd 결측이 정확히 want 임을 봄. 덮임 수도 봄.
func r1e5Want(t *testing.T, name string, r LaneBRecord, covered int, want ...string) {
	t.Helper()
	slices.Sort(want)
	got := r1e5Cvbd(r.Missing)
	switch {
	case len(want) == 0 && (r.LogicStop == nil || *r.LogicStop != "" || len(got) != 0):
		t.Errorf("%s: logic stop %v missing %v, want confirmed (\"\") with no cvbd missing", name, r.LogicStop, r.Missing)
	case len(want) > 0 && (r.LogicStop != nil || !slices.Equal(got, want)):
		t.Errorf("%s: logic stop %v cvbd missing %v, want undecided (nil) with exactly %v", name, r.LogicStop, got, want)
	}
	if r.CBCovered != covered {
		t.Errorf("%s: covered %d, want %d", name, r.CBCovered, covered)
	}
}

const (
	r1e5Small = "1,000" // 비율이 문턱 한참 아래 — 판정이 서면 사유 없음 ""
	r1e5Inc   = "cvbd_detail_incomplete"
	r1e5HeldU = "cvbd_held_unconfirmed"
)

// TestR1e5CBUnitRule 은 브리프 RED 목록 · 정상 장면 · 가드별 장면을 레인 B 조립으로 고정함.
func TestR1e5CBUnitRule(t *testing.T) {
	o0520, h0521 := r1e2Row(laneBCBName, "20260520000001", ""), r1e2Row("[첨부추가]"+laneBCBName, "20260521000001", "")
	det := func(id string) [2]string { return [2]string{id, r1e5Small} }

	// RED ① 원 공시 + [첨부추가], 옛 원 공시 접수번호의 상세만 옴 → 최신 판 상세 없음 → 판정 불가(회신이 넘긴 첫 실패 시험). 자기는 자기를 못 덮음.
	r1e5Want(t, "1: original + [첨부추가], detail = old original only", r1e2LaneB(t, [][5]string{o0520, h0521}, det("20260520000001")), 0, r1e5Inc)
	// RED ② 옛 건의 정정본(접수일이 앞) + 새 원 공시, 상세는 정정본 것만 → 접수일이 거꾸로라 덮기 불성립 → 판정 불가.
	oldFix := r1e2Row("[기재정정]"+laneBCBName, "20260301000001", "")
	r1e5Want(t, "2: older correction cannot cover a newer original", r1e2LaneB(t, [][5]string{oldFix, o0520}, det("20260301000001")), 0, r1e5Inc)
	// RED ③ 창 밖 원 공시의 정정본만 창 안 + 다른 단위의 상세만 옴 → 정정본이 미확인 → 판정 불가(수 대조는 원 공시 1 · 상세 1 로 통과시켰음).
	r1e5Want(t, "3: correction of an out-of-window original, detail only of another unit", r1e2LaneB(t, [][5]string{oldFix, o0520}, det("20260520000001")), 0, r1e5Inc)
	// RED ④ 보류 행만 있는 종목 · 상세 없음(013) → cvbd_held_unconfirmed.
	held := r1e2Row(r1e5Held, "20260601000001", "")
	r1e5Want(t, "4: held row only, no detail", r1e2LaneB(t, [][5]string{held}), 0, r1e5HeldU)
	// RED ⑤ 보류 + 발행결정 행 · 발행결정은 전부 확인 · 보류 행 상세 없음 → 같은 사유(보류 행은 덮기 대상이 아님 — 덮임 수는 단위 규칙대로 셈).
	fix := r1e2Row("[기재정정]"+laneBCBName, "20260521000002", "")
	r1e5Want(t, "5: decision units confirmed, held row without detail", r1e2LaneB(t, [][5]string{o0520, fix, held}, det("20260521000002")), 1, r1e5HeldU)
	// RED ⑥ 덮임 수: 원 공시 + 정정본, 상세는 정정본 → 1 · 원 공시 + 정정 둘, 상세는 마지막 정정 → 2 · 상세가 행마다 다 옴 → 0.
	fix2 := r1e2Row("[기재정정]"+laneBCBName, "20260610000001", "")
	r1e5Want(t, "6a: original + correction, detail = correction", r1e2LaneB(t, [][5]string{o0520, fix}, det("20260521000002")), 1)
	r1e5Want(t, "6b: original + two corrections, detail = last", r1e2LaneB(t, [][5]string{o0520, fix, fix2}, det("20260610000001")), 2)
	r1e5Want(t, "6c: every row has its detail", r1e2LaneB(t, [][5]string{o0520, fix, fix2}, det("20260520000001"), det("20260521000002"), det("20260610000001")), 0)

	// 두 사유가 한 종목에 같이 서면 둘 다 실음(셈이 가려지지 않게): 단위 미확인 + 보류 행 상세 없음.
	r1e5Want(t, "both reasons", r1e2LaneB(t, [][5]string{o0520, h0521, held}, det("20260520000001")), 0, r1e5Inc, r1e5HeldU)
	// 상세 0건은 지금 그대로 cvbd_unmatched 가 먼저(단위 규칙은 안 봄) — 보류 행 상세 없음은 그 옆에 같이 실음.
	r1e5Want(t, "no detail at all, with a held row", r1e2LaneB(t, [][5]string{o0520, held}), 0, "cvbd_unmatched", r1e5HeldU)

	// 정상 장면(거부하면 안 됨).
	r1e5Want(t, "ok: held row with its detail", r1e2LaneB(t, [][5]string{held}, det("20260601000001")), 0)
	// 단계 날짜 뒤 접수번호 보류 행은 검사 밖(그 상세도 단계 날짜 뒤라 안 씀) — 거름이 없으면 거부됨.
	// 목록 접수일(rcept_dt)은 단계 날짜로 둠: 목록 쪽 날짜 거름을 지나 들어와야 접수번호 거름(krFiledOnOrBefore)만이 막는 장면이 됨
	// (r1e5 변이 1판에서 목록 접수일이 단계 뒤라 이 장면이 거름에 닿지 않아 U9b 가 살아남았음).
	r1e5Want(t, "ok: a held row filed after the stage is not checked", r1e2LaneB(t, [][5]string{r1e2Row(r1e5Held, r1e2After+"000003", strings.ReplaceAll(krDay, "-", ""))}), 0)
	r1e5Want(t, "ok: held row with detail beside a confirmed unit", r1e2LaneB(t, [][5]string{o0520, fix, held}, det("20260521000002"), det("20260601000001")), 1)
	r1e5Want(t, "ok: two units each confirmed by its correction", r1e2LaneB(t, [][5]string{oldFix, r1e2Row(laneBCBName, "20260201000001", ""), o0520, fix},
		det("20260301000001"), det("20260521000002")), 2)
	// 단계 날짜 뒤 접수번호 머리 행은 대상 밖(상세도 단계 날짜 뒤라 안 씀) — 거름이 없으면 상세 없는 최신 행이 되어 거부됨.
	// 목록 접수일은 위와 같은 까닭으로 단계 날짜(1판에서 U7 은 이 시험이 아니라 옛 r1e2 시험만 잡았음).
	r1e5Want(t, "ok: a correction filed after the stage is not a row", r1e2LaneB(t, [][5]string{o0520, r1e2Row("[기재정정]"+laneBCBName, r1e2After+"000001", strings.ReplaceAll(krDay, "-", ""))},
		det("20260520000001"), det(r1e2After+"000001")), 0)

	// 가드: 머리 행만 덮개 — 늦은 원 공시의 상세가 앞 원 공시를 덮지 않음.
	o0610 := r1e2Row(laneBCBName, "20260610000002", "")
	r1e5Want(t, "guard: a later original does not cover an earlier one", r1e2LaneB(t, [][5]string{o0520, o0610}, det("20260610000002")), 0, r1e5Inc)
	// 가드: 머리 행 하나는 한 행만 덮음 — 원 공시 둘 · 정정본 하나(상세) → 하나는 미확인.
	fix3 := r1e2Row("[기재정정]"+laneBCBName, "20260615000001", "")
	r1e5Want(t, "guard: one correction covers one row only", r1e2LaneB(t, [][5]string{o0520, o0610, fix3}, det("20260615000001")), 0, r1e5Inc)
}

// TestR1e5SameDay 는 같은 접수일의 순서를 접수번호로 가름을 고정함(사람 승인 2026-12-15 셋째 회신의 조건 둘 — 「같은 날 고리」 · 「단조 전제」).
// 목록 행 순서는 일부러 접수번호 오름차순으로 줌(순서 가름을 빼면 입력 순서대로 훑게 되어 아래 단언이 갈림).
func TestR1e5SameDay(t *testing.T) {
	det := func(id string) [2]string { return [2]string{id, r1e5Small} }
	const d = "20260610"
	// 같은 날 고리: 같은 접수일의 상세 없는 머리 행 둘 + 다른 단위의 상세 하나 → 서로를 덮지 못하고 판정 불가.
	other := r1e2Row(laneBCBName, "20260520000001", "")
	h1, h2 := r1e2Row("[기재정정]"+laneBCBName, d+"000001", d), r1e2Row("[첨부추가]"+laneBCBName, d+"000002", d)
	r1e5Want(t, "same-day loop: two heads without detail do not cover each other", r1e2LaneB(t, [][5]string{other, h1, h2}, det("20260520000001")), 0, r1e5Inc)
	// 단조 전제(양방향): 같은 날 원 공시 번호 < 정정본 번호 → 정정본이 늦음 → 덮임 · 확인 완료.
	r1e5Want(t, "same day, original number < correction number", r1e2LaneB(t, [][5]string{r1e2Row(laneBCBName, d+"000003", d), r1e2Row("[기재정정]"+laneBCBName, d+"000004", d)},
		det(d+"000004")), 1)
	// 같은 날 원 공시 번호 > 정정본 번호 → 정정본이 앞 → 덮기 불성립 · 판정 불가(사람 읽음: 다른 원 공시의 정정본이라 거부가 맞음).
	r1e5Want(t, "same day, original number > correction number", r1e2LaneB(t, [][5]string{r1e2Row("[기재정정]"+laneBCBName, d+"000005", d), r1e2Row(laneBCBName, d+"000006", d)},
		det(d+"000005")), 0, r1e5Inc)
	// 접수일이 순서의 첫 열쇠: 접수번호는 정정본이 작아도 목록 접수일이 늦으면 덮음(접수번호 앞 8자리와 rcept_dt 가 다른 행 — 표본에 있음).
	r1e5Want(t, "list date first: a later-dated correction covers even with a smaller number", r1e2LaneB(t,
		[][5]string{r1e2Row("[기재정정]"+laneBCBName, "20260520000007", "20260611"), r1e2Row(laneBCBName, "20260610000008", "20260610")}, det("20260520000007")), 1)
}

// TestR1e5LaneA 는 같은 적재(laneBLoad)를 쓰는 레인 A 논리 손절에서 두 사유가 판정 불가로 떨어짐을 고정함.
func TestR1e5LaneA(t *testing.T) {
	docs := func(rows [][4]string, dets ...[2]string) dartDocs {
		d := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
		d.docs["list 1"] = laneBCBPage(t, append([][4]string{laneBCBUnrelated}, rows...)...)
		if len(dets) > 0 {
			d.docs["cvbd "+l1tCorpS] = laneBCvbd(t, l1tCorpS, dets...)
		}
		return d
	}
	orig, head := [4]string{l1tCorpS, l1tSymS, laneBCBName, "20260520000007"}, [4]string{l1tCorpS, l1tSymS, "[첨부추가]" + laneBCBName, "20260521000007"}
	l1tUndecided(t, "unit: latest edition detail missing", l1tLogicKR(t, docs([][4]string{orig, head}, [2]string{"20260520000007", r1e5Small})), r1e5Inc)
	l1tUndecided(t, "held row without detail", l1tLogicKR(t, docs([][4]string{{l1tCorpS, l1tSymS, r1e5Held, "20260601000007"}})), r1e5HeldU)
	l1tNoReason(t, "held row with detail", l1tLogicKR(t, docs([][4]string{{l1tCorpS, l1tSymS, r1e5Held, "20260601000007"}}, [2]string{"20260601000007", r1e5Small})))
}

// TestR1e5UnitsDirect 는 cvbdUnits · cvbdRowCmp 를 직접 부르는 가드임(조립 픽스처로는 못 만드는 입력):
//   - 접수번호 숫자 비교: 파서가 14자리만 받아 픽스처로는 자릿수가 다를 수 없음 — 비교 함수에 자릿수가 다른 두 값을 직접 넣음(문자열로는 "999" > "1000").
//   - 숫자로 못 읽는 접수번호는 판정 불가(조용히 0 이나 건너뜀으로 두지 않음).
//   - 접수번호로 중복을 걷음: 같은 정정본 행이 두 번 와도 덮개는 하나 — 원 공시 둘을 덮지 못함.
func TestR1e5UnitsDirect(t *testing.T) {
	short, long := cvbdRow{date: "2026-06-10", id: "999", num: 999}, cvbdRow{date: "2026-06-10", id: "1000", num: 1000}
	if cvbdRowCmp(short, long) >= 0 || cvbdRowCmp(long, short) <= 0 {
		t.Errorf("receipt numbers 999 vs 1000: cmp %d / %d, want numeric order (999 first)", cvbdRowCmp(short, long), cvbdRowCmp(long, short))
	}
	if cvbdRowCmp(cvbdRow{date: "2026-06-11", num: 1}, cvbdRow{date: "2026-06-10", num: 9}) <= 0 {
		t.Errorf("list date must order before the receipt number")
	}
	bad := "20260520x00001"
	if c, ok := cvbdUnits([]FinFiling{{FilingID: bad, Date: "2026-05-20"}}, nil, map[string]bool{bad: true}, krDay); ok || c != 0 {
		t.Errorf("non-numeric receipt number: covered %d ok %v, want undecided", c, ok)
	}
	f := FinFiling{FilingID: "20260610000001", Date: "2026-06-10"}
	o1, o2 := FinFiling{FilingID: "20260520000001", Date: "2026-05-20"}, FinFiling{FilingID: "20260521000001", Date: "2026-05-21"}
	got := map[string]bool{f.FilingID: true}
	if c, ok := cvbdUnits([]FinFiling{f, f, o2, o1}, []string{o1.FilingID, o2.FilingID}, got, krDay); ok {
		t.Errorf("one correction listed twice covered two originals (covered %d) — duplicates must be dropped", c)
	}
	if c, ok := cvbdUnits([]FinFiling{f, f, o1}, []string{o1.FilingID}, got, krDay); !ok || c != 1 {
		t.Errorf("control: correction listed twice + one original: covered %d ok %v, want 1 true", c, ok)
	}
}

// TestR1e5ReportCounts 는 리포트 머리 셈 줄을 고정함: 덮임 행 합 · 확인 단위 미확인 · 보류 행 미확인을 따로(값이 서로 달라 맞바꿈이 보임), 0 이면 0, 기록 없으면 「기록 없음」.
func TestR1e5ReportCounts(t *testing.T) {
	d := "2027-01-04"
	const pre = "- 전환사채 발행결정 확인(레인 B — 종목·일 기록): KR "
	line := func(cov, inc, held int) string {
		return fmt.Sprintf(pre+"정정본에 덮여 확인된 행(cvbd_covered_by_amendment) %d행 · 확인 단위 미확인 판정 불가(cvbd_detail_incomplete) %d건 · 보류 행 상세 없음 판정 불가(cvbd_held_unconfirmed) %d건 · US — (레인 B 는 KR 전용)\n", cov, inc, held)
	}
	none := ""
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: []LaneBRecord{
		{Symbol: "A", Missing: []string{}, LogicStop: &none, CBCovered: 2},
		{Symbol: "B", Missing: []string{"cvbd_detail_incomplete", "logic_stop_undecided"}},
		{Symbol: "C", Missing: []string{"cvbd_held_unconfirmed", "logic_stop_undecided"}},
		{Symbol: "D", Missing: []string{"cvbd_held_unconfirmed", "logic_stop_undecided"}, CBCovered: 1},
	}}})
	head, _ := w3cbReport(t, root, d)
	w3cbWant(t, "head", head, line(3, 1, 2))
	flat := t.TempDir()
	writeSynth(t, flat, MarketKR, d, StageFills, synthStage{})
	writeSynth(t, flat, MarketKR, d, stageSignals, synthStage{in: StageInput{LaneBRecords: []LaneBRecord{{Symbol: "V", Missing: []string{}, LogicStop: &none}}}})
	head0, _ := w3cbReport(t, flat, d)
	w3cbWant(t, "zero head", head0, line(0, 0, 0))
	empty := closesState(t, d, 0, func(int) [3]int { return [3]int{} })
	headE, _ := w3cbReport(t, empty, d)
	w3cbWant(t, "no-record head", headE, pre+reportNoRecord+" · US — (레인 B 는 KR 전용)\n")
}
