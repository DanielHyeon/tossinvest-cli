package main

// w3ca6_report_test.go 는 W3c-A6 묶음 B(리포트 「못 읽음」 가름 · 「감사 판정 불가」 머리 줄 · 「보고서 없음」 줄 · 단계 뒤 접수 재평가)를 고정함.
// 출처: 사람 D10 93 · 94 · 95(브리프 w3ca6 B1 ~ B4). 종목 기호 · 접수번호는 합성 값 — 실제 종목 · 공시가 아님.

import (
	"context"
	"slices"
	"strings"
	"testing"
)

const w3ca6Pre = "- 감사의견(레인 B — 고유 종목·접수번호): "
const w3ca6US = " · US — (레인 B 는 KR 전용)"

// w3ca6Head 는 레인 B 기록 recs(날짜 → 기록)로 리포트 머리를 만듦(마지막 날 기준).
func w3ca6Head(t *testing.T, days []string, recs map[string][]LaneBRecord) string {
	t.Helper()
	head, _ := w3cbReport(t, w3ccKR(t, days, recs), days[len(days)-1])
	return head
}

// w3ca6Docs 는 Audit 있는 기록 pass 개(통과 · 문서마다 다른 접수번호)와 확인 불가 unc 개를 만듦.
func w3ca6Docs(pass, unc int) []LaneBRecord {
	var out []LaneBRecord
	for i := 0; i < pass; i++ {
		s := string(rune('a' + i))
		out = append(out, LaneBRecord{Symbol: "P" + s, Missing: []string{}, LogicStop: w3ccStr(""), Audit: w3ccAudit("pass", "", "", "p"+s)})
	}
	for i := 0; i < unc; i++ {
		s := string(rune('a' + i))
		out = append(out, LaneBRecord{Symbol: "U" + s, Missing: []string{"audit_opinion_unrecognized"}, Audit: w3ccAudit("unconfirmed", "", "", "u"+s)})
	}
	return out
}

// w3ca6Miss 는 Audit 없는 기록임(그 기록의 Missing 글자 그대로).
func w3ca6Miss(sym string, miss ...string) LaneBRecord {
	return LaneBRecord{Symbol: sym, Missing: append([]string{}, miss...)}
}

// TestW3ca6AuditUnreadByCode 는 Audit 없는 기록의 넷 가름과 코드별 내역을 고정함(사람 D10 94 6 · D10 95 4 · 브리프 B1 · B2):
//   - audit_report_absent → 보고서 없음(함께 붙은 audit_unread 는 안 셈), 아니고 audit_filed_after_stage → 단계 뒤 접수(보고서 없음과 안 합침)
//   - 그 밖 → 못 읽음: 그 기록 Missing 의 audit_ 로 시작하는 글자 그대로(글자순), audit_ 코드가 없으면 그 기록의 결측 사유를 「감사 코드 없음(<사유>)」 로
//     (리뷰 C6 · design D10 145 — 옛 기대는 「사유 기록 없음」. 결측 사유가 빈 기록만 「사유 기록 없음」 — TestReview4AuditUnreadNamesTheRecordedReason)
//   - 세는 단위 = 범주(코드)마다 하루라도 든 고유 종목. 한 종목이 날마다 다른 범주면 각각에 듦 · 코드별 합이 k 보다 클 수 있음(그대로 보임)
func TestW3ca6AuditUnreadByCode(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	recs := map[string][]LaneBRecord{
		d1: append(w3ca6Docs(8, 1),
			w3ca6Miss("A1", "audit_report_absent", "audit_unread", "logic_stop_undecided"),
			w3ca6Miss("A2", "audit_report_absent"),
			w3ca6Miss("L1", "audit_filed_after_stage", "audit_unread", "logic_stop_undecided"),
			w3ca6Miss("R1", "audit_schema", "audit_unread", "logic_stop_undecided"),
			w3ca6Miss("R2", "logic_stop_invalid")),
		// R1 은 다음 날 다른 코드 · L1 은 다음 날 단계 뒤 접수 그대로(고유 종목이라 1) · M 은 첫날 보고서 없음 · 둘째 날 못 읽음(둘 다에 듦)
		d2: {w3ca6Miss("R1", "audit_not_json", "audit_unread"), w3ca6Miss("L1", "audit_filed_after_stage"), w3ca6Miss("M", "audit_http_status")},
	}
	recs[d1] = append(recs[d1], w3ca6Miss("M", "audit_report_absent"))
	head := w3ca6Head(t, []string{d1, d2}, recs)
	// n = 9(통과 8 · 확인 불가 1), u = 1, k = 3(R1 · R2 · M), a = 3(A1 · A2 · M), f = 1(L1). 머리 줄 5×(1+3)=20 > 9+3=12 → 찍음.
	w3cbWant(t, "by code", head,
		"- 감사 판정 불가 — 4/12 (33.3%) · 확인 불가 1 · 못 읽음 3\n"+
			w3ca6Pre+"KR 확인 불가 1/9 (11.1%) · 못 읽음 3 (audit_http_status 1 · audit_not_json 1 · audit_schema 1 · audit_unread 1 · 감사 코드 없음(logic_stop_invalid) 1) · 보고서 없음 3 · 단계 뒤 접수 1"+w3ca6US+"\n")
	// 보고서 없음 줄: 5×3=15 > 9+3+3=15 아님(초과만) → 안 찍음
	if strings.Contains(head, "- 보고서 없음 ") {
		t.Errorf("absent line at exactly 20%%:\n%s", head)
	}
}

// TestW3ca6AuditJudgeFailHead 는 「감사 판정 불가」 머리 줄의 문턱과 문구를 고정함(사람 D10 94 4 · D10 95 3, 브리프 B3):
// N = 확인 불가 u + 못 읽음 k, M = 읽힌 문서 n + k, 5N > M(20% 초과)일 때만 감사의견 줄 바로 위 · 내역은 0 이어도 찍음 ·
// 보고서 없음 · 단계 뒤 접수는 N · M 어디에도 안 넣음 · 감사의견 줄의 옛 경고 꼬리 없음 · 리포트를 실패시키지 않음.
func TestW3ca6AuditJudgeFailHead(t *testing.T) {
	d := "2027-01-04"
	one := func(recs ...LaneBRecord) string { return w3ca6Head(t, []string{d}, map[string][]LaneBRecord{d: recs}) }
	noHead := func(name, head string) {
		t.Helper()
		if strings.Contains(head, "감사 판정 불가") || strings.Contains(head, "경고: 20% 초과") {
			t.Errorf("%s: unexpected judge-fail head or old tail\n%s", name, head)
		}
	}
	// 못 읽음만으로 넘음: n=3 · u=0 · k=1 → 1/4 = 25% (분자에 k 가 없으면 안 찍힘)
	h := one(append(w3ca6Docs(3, 0), w3ca6Miss("R", "audit_schema"))...)
	w3cbWant(t, "k only", h, "- 감사 판정 불가 — 1/4 (25.0%) · 확인 불가 0 · 못 읽음 1\n"+w3ca6Pre+"KR 확인 불가 0/3 (0.0%) · 못 읽음 1 (audit_schema 1) · 보고서 없음 0 · 단계 뒤 접수 0"+w3ca6US+"\n")
	// 정확히 20%: n=4 · k=1 → 1/5 — 안 찍음(분모에 k 가 없으면 1/4 로 찍힘)
	noHead("exactly 20%", one(append(w3ca6Docs(4, 0), w3ca6Miss("R", "audit_schema"))...))
	// 확인 불가만으로 넘음: n=2 · u=1 · k=0 → 1/2, 못 읽음 0 도 찍음(옛 경고 꼬리 없음)
	h = one(w3ca6Docs(1, 1)...)
	w3cbWant(t, "u only", h, "- 감사 판정 불가 — 1/2 (50.0%) · 확인 불가 1 · 못 읽음 0\n"+w3ca6Pre+"KR 확인 불가 1/2 (50.0%) · 못 읽음 0 · 보고서 없음 0 · 단계 뒤 접수 0"+w3ca6US+"\n")
	// 보고서 없음 · 단계 뒤 접수는 N · M 밖: n=3 · k=1 · a=1 · f=1 → 1/4 그대로(a 를 M 에 넣으면 1/5 로 안 찍힘, N 에 넣으면 2/5)
	h = one(append(w3ca6Docs(3, 0), w3ca6Miss("R", "audit_schema"), w3ca6Miss("A", "audit_report_absent"), w3ca6Miss("L", "audit_filed_after_stage"))...)
	w3cbWant(t, "absent outside", h, "- 감사 판정 불가 — 1/4 (25.0%) · 확인 불가 0 · 못 읽음 1\n"+w3ca6Pre+"KR 확인 불가 0/3 (0.0%) · 못 읽음 1 (audit_schema 1) · 보고서 없음 1 · 단계 뒤 접수 1"+w3ca6US+"\n")
	// 보고서 없음 · 단계 뒤 접수가 많아도 머리 줄을 띄우지 않음: n=4 · a=4 · f=4 → 0/4
	var many []LaneBRecord
	for _, s := range []string{"a", "b", "c", "d"} {
		many = append(many, w3ca6Miss("A"+s, "audit_report_absent"), w3ca6Miss("L"+s, "audit_filed_after_stage"))
	}
	h = one(append(w3ca6Docs(4, 0), many...)...)
	noHead("absent and late only", h)
	w3cbWant(t, "absent and late only", h, w3ca6Pre+"KR 확인 불가 0/4 (0.0%) · 못 읽음 0 · 보고서 없음 4 · 단계 뒤 접수 4"+w3ca6US+"\n- 보고서 없음 4/8 (50.0%)\n")
	// 읽힌 문서 0(전부 못 읽음): 「판정 0」 내역 + 머리 줄 1/1
	h = one(w3ca6Miss("R", "logic_stop_invalid"))
	w3cbWant(t, "zero docs", h, "- 감사 판정 불가 — 1/1 (100.0%) · 확인 불가 0 · 못 읽음 1\n"+w3ca6Pre+"KR 판정 0 · 못 읽음 1 (감사 코드 없음(logic_stop_invalid) 1) · 보고서 없음 0 · 단계 뒤 접수 0"+w3ca6US+"\n")
	// 읽힌 문서 0 · 못 읽음 0(보고서 없음뿐): 머리 줄 없음(0/0 을 만들지 않음) · 보고서 없음 줄 1/1
	h = one(w3ca6Miss("A", "audit_report_absent"))
	noHead("absent only", h)
	w3cbWant(t, "absent only", h, w3ca6Pre+"KR 판정 0 · 못 읽음 0 · 보고서 없음 1 · 단계 뒤 접수 0"+w3ca6US+"\n- 보고서 없음 1/1 (100.0%)\n")
}

// TestW3ca6ReportAbsentLine 은 「보고서 없음」 줄을 고정함(사람 D10 95 3, 브리프 B3b): 5a > n + k + a 일 때만 내역 줄 다음에
// 「보고서 없음 a/(n+k+a) (x%)」 — 분모는 원문 식 그대로(단계 뒤 접수 f 는 식에 없어 안 넣음) · 판정 불가 줄과 무관(띄우지도 막지도 않음).
func TestW3ca6ReportAbsentLine(t *testing.T) {
	d := "2027-01-04"
	one := func(recs ...LaneBRecord) string { return w3ca6Head(t, []string{d}, map[string][]LaneBRecord{d: recs}) }
	absent := func(n int) []LaneBRecord {
		var out []LaneBRecord
		for i := 0; i < n; i++ {
			out = append(out, w3ca6Miss("A"+string(rune('a'+i)), "audit_report_absent", "audit_unread"))
		}
		return out
	}
	none := func(name, head string) {
		t.Helper()
		if strings.Contains(head, "- 보고서 없음 ") {
			t.Errorf("%s: unexpected absent line\n%s", name, head)
		}
	}
	// n=3 · k=0 · a=1 · f=1 → 1/4 = 25% 찍음(f 를 분모에 넣으면 1/5 로 안 찍힘) · 판정 불가 줄은 안 띄움(u+k = 0)
	h := one(append(append(w3ca6Docs(3, 0), absent(1)...), w3ca6Miss("L", "audit_filed_after_stage"))...)
	w3cbWant(t, "25%", h, "단계 뒤 접수 1"+w3ca6US+"\n- 보고서 없음 1/4 (25.0%)\n")
	if strings.Contains(h, "감사 판정 불가") {
		t.Errorf("absent line raised the judge-fail head\n%s", h)
	}
	// 정확히 20%: n=4 · a=1 → 1/5 안 찍음(n 을 빼면 1/1 로 찍힘)
	none("exactly 20%", one(append(w3ca6Docs(4, 0), absent(1)...)...))
	// 분모의 k: n=3 · k=1 · a=1 → 1/5 안 찍음(k 를 빼면 1/4 로 찍힘) — 판정 불가 줄은 그대로 찍힘(1/4) — 서로 무관
	h = one(append(append(w3ca6Docs(3, 0), absent(1)...), w3ca6Miss("R", "audit_schema"))...)
	none("k in denominator", h)
	w3cbWant(t, "k in denominator", h, "- 감사 판정 불가 — 1/4 (25.0%) · 확인 불가 0 · 못 읽음 1\n")
	// 분모의 a: n=2 · k=1 · a=1 → 1/4 찍음(a 를 빼면 1/3 = 33.3%)
	h = one(append(append(w3ca6Docs(2, 0), absent(1)...), w3ca6Miss("R", "audit_schema"))...)
	w3cbWant(t, "a in denominator", h, "- 보고서 없음 1/4 (25.0%)\n")
}

// TestW3ca6StreakLabel 은 연속 줄 라벨이 사람 문구 「사유 코드(상태 결측 전체)」 임을 고정함(D10 95, 브리프 B4) — 사유 코드는 감사의견 쪽만이 아니라
// 그 기록의 결측 전체(글자 그대로)라는 것을 라벨이 말함.
func TestW3ca6StreakLabel(t *testing.T) {
	var days []string
	recs := map[string][]LaneBRecord{}
	for i := 0; i < 3; i++ {
		days = append(days, addDays(t, "2027-01-04", i))
		recs[days[i]] = []LaneBRecord{w3ca6Miss("C", "cb_list_hold", "audit_unread")}
	}
	w3cbWant(t, "label", w3ca6Head(t, days, recs), "- 논리 손절 판정 불가 연속 3회(레인 B — 종목 · 날짜 · 사유 코드(상태 결측 전체)): KR 1종목"+w3ca6US+" — **경고**\n  - C ")
}

// TestW3ca6FiledAfterStageReread 는 단계 뒤 접수 문서가 다음 단계에서 다시 평가됨을 확인함(사람 D10 95 4 「어느 창에도 안 걸려 영영 안 읽히면
// 그건 못 읽음보다 조용한 구멍이다」 — 브리프 B3c, 생산 변경 없음). 같은 캐시 디렉터리를 쓰는 두 세션(단계 D · D+1)에서 같은 회사 · 같은 문서
// (접수일 D+1)를 받음: D 는 audit_filed_after_stage(Audit 없음), D+1 은 판정(Audit 있음 · 그 접수번호). 감사의견 문서는 단계 날짜 이름(daily)이라
// D+1 에 새로 받음(호출 1 → 2) — 쓰는 조건은 접수일 ≤ 단계 날짜 하나뿐이고 날짜 창이 없음(measurements/w3ca6-filed-after-stage.txt).
func TestW3ca6FiledAfterStageReread(t *testing.T) {
	const corp, rcept = "00000100", "20261117000100" // 합성 법인코드 · 접수번호(접수일 = 단계 D 다음 날)
	const day0, day1 = krDay, "2026-11-17"
	docs := laneBDocs(t)
	docs.docs["audit "+corp+" 2025"] = w3caAuditBody(t, corp, rcept, "제10기(당기)", "의견거절")
	mem := &discMem{resp: laneBResp(docs)}
	dir := t.TempDir()
	const auditCall = "accnutAdtorNmNdAdtOpinion.json?bsns_year=2025&corp_code=" + corp
	high := laneBBase(300)
	high[299] = dspec{"99000000", "99000000", "99000000", "99000000", "1000"}
	for i, day := range []string{day0, day1} {
		ds := testDiscSession(t, MarketKR, dir, 1000, mem, discTestAt)
		ds.heldB = []string{"000100"}
		in := laneBDay(t, day, map[string][]dspec{"000100": high}, "000100")
		in.Universe = nil
		if err := assembleLaneB(context.Background(), ds, &in); err != nil {
			t.Fatalf("%s: %v", day, err)
		}
		r := laneBRec(t, in, "000100")
		if n := mem.calls(auditCall); n != i+1 {
			t.Errorf("%s: audit calls %d, want %d(단계 날짜 이름 문서 — 날마다 새로 받음)", day, n, i+1)
		}
		switch i {
		case 0:
			if r.Audit != nil || !slices.Contains(r.Missing, "audit_filed_after_stage") {
				t.Errorf("%s: audit %+v missing %v, want no audit and %s", day, r.Audit, r.Missing, "audit_filed_after_stage")
			}
		case 1:
			if r.Audit == nil || r.Audit.Outcome != reportAuditNonClean || r.Audit.FilingID != rcept || slices.Contains(r.Missing, "audit_filed_after_stage") {
				t.Errorf("%s: audit %+v missing %v, want nonclean judged with filing %s", day, r.Audit, r.Missing, rcept)
			}
		}
	}
	// 리포트가 가르는 다른 글자(보고서 없음 — 013)도 조립이 그 글자로 남김 — 리포트 시험은 이 두 글자를 그대로 기록에 넣으므로, 리포트 상수가 조립 글자와 갈리면 리포트 시험이 깨짐
	delete(docs.docs, "audit "+corp+" 2025")
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(docs)}, discTestAt)
	ds.heldB = []string{"000100"}
	in := laneBDay(t, day0, map[string][]dspec{"000100": high}, "000100")
	in.Universe = nil
	if err := assembleLaneB(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	if r := laneBRec(t, in, "000100"); r.Audit != nil || !slices.Contains(r.Missing, "audit_report_absent") {
		t.Errorf("013: audit %+v missing %v, want no audit and %s", r.Audit, r.Missing, "audit_report_absent")
	}
}

// TestW3ca6ReportAbsentSymbolNotDay 는 「보고서 없음」 a 를 종목 단위로 세는 것을 고정함 — 같은 종목이 서로 다른 두 날 보고서 없음이어도 a = 1.
// 종목·일 단위로 세면 a = 2 가 되어 문턱(5a > n + k + a)이 갈림: n=3 이면 1/4(25.0%) 대신 2/5(40.0%), n=4 면 1/5(정확히 20%, 안 찍음) 대신 2/6(33.3%) 이 찍힘
// (Manager 변이 b24 — absent 키에 날짜를 붙임 — 생존을 닫음).
func TestW3ca6ReportAbsentSymbolNotDay(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	twoDays := func(pass int) string {
		t.Helper()
		return w3ca6Head(t, []string{d1, d2}, map[string][]LaneBRecord{
			d1: append(w3ca6Docs(pass, 0), w3ca6Miss("A", "audit_report_absent", "audit_unread")),
			d2: {w3ca6Miss("A", "audit_report_absent", "audit_unread")},
		})
	}
	// n=3 · k=0 · a=1 → 5 > 4 → 「보고서 없음 1/4 (25.0%)」(내역도 「보고서 없음 1」)
	h := twoDays(3)
	w3cbWant(t, "n=3 two days", h, w3ca6Pre+"KR 확인 불가 0/3 (0.0%) · 못 읽음 0 · 보고서 없음 1 · 단계 뒤 접수 0"+w3ca6US+"\n- 보고서 없음 1/4 (25.0%)\n")
	// n=4 · a=1 → 5 > 5 아님 → 보고서 없음 줄 없음(날마다 세면 2/6 으로 찍힘)
	h = twoDays(4)
	w3cbWant(t, "n=4 two days", h, w3ca6Pre+"KR 확인 불가 0/4 (0.0%) · 못 읽음 0 · 보고서 없음 1 · 단계 뒤 접수 0"+w3ca6US+"\n")
	if strings.Contains(h, "- 보고서 없음 ") {
		t.Errorf("n=4 two days: absent line at exactly 20%%\n%s", h)
	}
}
