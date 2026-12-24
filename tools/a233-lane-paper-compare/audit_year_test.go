package main

// audit_year_test.go 는 KR 감사의견을 **어느 연도로 묻는지**를 고정함(사람 승인 2026-12-24, design D10 171).
// 배경: 감사의견의 접수일 비교는 당일 포함(≤)인데 물을 연도는 재무 보고서 선택(당일 제외 <)에서 나와, 새 사업보고서가 접수된 바로 그날에는
// 지난해 의견만 물었음 — 새 의견이 의견거절이어도 그날 제동이 걸리지 않았음. 감사의견만 당일 접수 사업보고서의 연도로 묻고, 배당 · 주식 총수는 그대로임.
// 세계: 합성 기업 000100(법인 00000100 — 삼성 실표본의 코드만 바꿈)의 2025 사업보고서 접수번호 날짜가 2026-03-10 이고, 시험은 **단계 날짜**를 그 앞뒤로 옮김.
// 메모리 전송뿐 — 실호출 0.

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	auditYearCorp  = "00000100"
	auditYearNew   = "20260310002820" // 2025 사업보고서 접수번호(실표본 번호) — 날짜 2026-03-10(화)
	auditYearOld   = "20250311000100" // 2024 사업보고서 접수번호(합성)
	auditYearFixed = "20260310000009" // 2024 사업보고서의 정정본 접수번호(합성) — 2025 사업보고서와 같은 날
	auditYearCalls = 20               // 당일 접수일 단계의 OpenDART 요청 수 — 수리 **전** 코드로 잰 값(2026-12-24)
)

// auditYearDocs 는 위 세계의 응답표임: 2025 의견은 「의견거절」, 2024 의견은 「적정의견」 — 어느 해를 물었는지가 판정으로 갈림.
// 2024 사업보고서 · 배당 · 주식 총수도 둠(지난해로 물었을 때 013 이 아니라 값이 와야 연도를 바꾼 변이와 갈림).
func auditYearDocs(t *testing.T) dartDocs {
	t.Helper()
	d := laneBDocs(t)
	d.docs["audit "+auditYearCorp+" 2025"] = w3caAuditBody(t, auditYearCorp, auditYearNew, "제10기(당기)", "의견거절")
	d.docs["audit "+auditYearCorp+" 2024"] = []byte(strings.ReplaceAll(string(w3caAuditBody(t, auditYearCorp, auditYearOld, "제9기(당기)", "적정의견")), "2025-12-31", "2024-12-31"))
	back := strings.NewReplacer(auditYearNew, auditYearOld, "2025-12-31", "2024-12-31", `"bsns_year":"2025"`, `"bsns_year":"2024"`)
	for _, k := range []string{"alot " + auditYearCorp + " ", "shares " + auditYearCorp + " "} {
		d.docs[k+"2024"] = []byte(back.Replace(string(d.docs[k+"2025"])))
	}
	fy := "fnltt " + auditYearCorp + " 2024 11011"
	d.docs[fy] = []byte(back.Replace(string(d.docs["fnltt "+auditYearCorp+" 2025 11011"])))
	return d
}

// auditYearRun 은 단계 날짜 day 에 생산 조립기(레인 A 논리 손절 → 레인 A 점수 → 레인 B)를 돌림. 000100 은 두 레인의 보유 종목이고
// 가격 선판정에서 떨어지는 봉이라 보유 경로만 탐.
func auditYearRun(t *testing.T, docs dartDocs, day string) (StageInput, *discMem) {
	t.Helper()
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatal(err)
	}
	high := laneBBase(300)
	high[299] = dspec{"99000000", "99000000", "99000000", "99000000", "1000"}
	in := laneBDay(t, day, map[string][]dspec{"000100": high}, "000100")
	in.Day.CandidatesA, in.Universe = []CandidateA{{Symbol: "000100"}}, nil
	mem := &discMem{resp: laneBResp(docs)}
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, mem, at.Add(11*time.Hour+30*time.Minute)) // 그날 20:30 KST
	ds.held, ds.heldA, ds.heldB = []string{"000100"}, []string{"000100"}, []string{"000100"}
	if err := (laneABDisc{}).Assemble(context.Background(), ds, &in); err != nil {
		t.Fatalf("%s: %v", day, err)
	}
	return in, mem
}

var (
	auditYearRe   = regexp.MustCompile(`bsns_year=(\d{4})`)
	auditWindowRe = regexp.MustCompile(`(bgn_de|end_de)=\d{8}`) // 공시 목록 창 — 단계 날짜를 따라 움직임
)

// auditYearAsked 는 그 문서(경로 일부)를 물은 사업연도들임(물은 순서대로 — 두 번 물으면 두 번 나옴).
func auditYearAsked(mem *discMem, doc string) []string {
	var out []string
	for _, s := range mem.seen {
		if strings.Contains(s, doc) {
			out = append(out, auditYearRe.FindStringSubmatch(s)[1])
		}
	}
	return out
}

// auditYearWantAsked 는 감사의견과 배당 · 주식 총수를 물은 연도를 각각 단언함(종목당 한 번씩).
func auditYearWantAsked(t *testing.T, name string, mem *discMem, audit, value string) {
	t.Helper()
	for doc, want := range map[string]string{"accnutAdtorNmNdAdtOpinion": audit, "alotMatter": value, "stockTotqySttus": value} {
		if got := auditYearAsked(mem, doc); !slices.Equal(got, []string{want}) {
			t.Errorf("%s: %s asked for years %v, want [%s]", name, doc, got, want)
		}
	}
}

// TestAuditYearFollowsSameDayAnnualReport 는 새 사업보고서 접수일 앞뒤 사흘을 봄:
//   - 다음 날 접수(단계 03-09): 아직 모르는 보고서라 연도를 바꾸지 않음 — 지난해 「적정」.
//   - 당일 접수(03-10): 재무의 최신은 3분기 그대로인데 감사의견만 새 연도로 물어 「의견거절」 로 두 레인 모두 논리 손절. 배당 · 주식 총수는 지난해 그대로.
//   - 전날 접수(03-11): 최신이 새 사업보고서 — 셋 다 새 연도(수리 전과 같음).
func TestAuditYearFollowsSameDayAnnualReport(t *testing.T) {
	for _, c := range []struct {
		name, day, latest, audit, value, outcome, filing string
	}{
		{"filed the next day", "2026-03-09", "2025 Q3", "2024", "2024", reportAuditPass, auditYearOld},
		{"filed the same day", "2026-03-10", "2025 Q3", "2025", "2024", reportAuditNonClean, auditYearNew},
		{"filed the day before", "2026-03-11", "2025 FY", "2025", "2025", reportAuditNonClean, auditYearNew},
	} {
		in, mem := auditYearRun(t, auditYearDocs(t), c.day)
		auditYearWantAsked(t, c.name, mem, c.audit, c.value)
		b, a := laneBRec(t, in, "000100"), l1Rec(t, in, "000100")
		if b.Latest != c.latest || a.Latest != c.latest {
			t.Errorf("%s: latest report B %q A %q, want %q", c.name, b.Latest, a.Latest, c.latest)
		}
		fire := c.outcome == reportAuditNonClean
		for lane, r := range map[string]struct {
			audit  *LogicStopAudit
			stop   *string
			filing string
		}{"B": {b.Audit, laneBCand(t, in, "000100").LogicStop, b.LogicStopFiling}, "A": {a.Audit, in.Day.CandidatesA[0].LogicStop, a.LogicStopFiling}} {
			if r.audit == nil || r.audit.Outcome != c.outcome || r.audit.FilingID != c.filing {
				t.Errorf("%s: lane %s audit %+v, want %s from filing %s", c.name, lane, r.audit, c.outcome, c.filing)
			}
			if got := r.stop != nil && *r.stop == LogicStopAuditNonClean && r.filing == c.filing; got != fire {
				t.Errorf("%s: lane %s logic stop %s filing %q, want audit stop %v", c.name, lane, l1StopText(r.stop), r.filing, fire)
			}
		}
	}
}

// TestAuditYearIgnoresSameDayQuarterlyReport 는 1분기 · 반기 · 3분기보고서의 당일 접수가 감사의견 연도를 바꾸지 않음을 봄
// (그 해 사업보고서는 아직 없음 — 바꾸면 013 이라 판정이 사라짐). 접수번호는 셋 다 실표본 그대로임.
func TestAuditYearIgnoresSameDayQuarterlyReport(t *testing.T) {
	docs := auditYearDocs(t)
	q3 := "fnltt " + auditYearCorp + " 2026 11014"
	docs.docs[q3] = []byte(strings.ReplaceAll(string(docs.docs[q3]), samsungQ3Rcept, samsungQ3RceptReal))
	for day, latest := range map[string]string{"2026-05-15": "2025 FY", "2026-08-14": "2026 Q1", "2026-11-16": "2026 H1"} {
		in, mem := auditYearRun(t, docs, day)
		auditYearWantAsked(t, day, mem, "2025", "2025")
		if r := laneBRec(t, in, "000100"); r.Latest != latest || r.Audit == nil || r.Audit.FilingID != auditYearNew {
			t.Errorf("%s: latest %q audit %+v, want %q and the 2025 opinion", day, r.Latest, r.Audit, latest)
		}
	}
}

// TestAuditYearNeverFallsBack 는 당일 접수된 해의 감사의견으로 판정하지 못하면 거기서 멈추고, 지난해 「적정」 으로 되돌아가 통과시키지 않음을 봄.
//   - 없음(013) · 형식 오류 · 단계 날짜 뒤 접수(정정본): 의견이 결측(Audit 없음).
//   - 모르는 표기(「검토중」): 읽었지만 확인 불가 — 근거 접수번호는 새 보고서임.
func TestAuditYearNeverFallsBack(t *testing.T) {
	for _, c := range []struct {
		missing string
		doc     []byte
		outcome string // 빈 글자 = Audit 없음
	}{
		{"audit_report_absent", nil, ""},
		{"audit_schema", w3caAuditBody(t, auditYearCorp, "", "제10기(당기)", "의견거절"), ""}, // 접수번호 없는 행 — 형식 오류
		{"audit_filed_after_stage", w3caAuditBody(t, auditYearCorp, "20260311000009", "제10기(당기)", "의견거절"), ""},
		{dartAuditOpinionUnknown, w3caAuditBody(t, auditYearCorp, auditYearNew, "제10기(당기)", "검토중"), reportAuditUnconfirmed},
	} {
		docs := auditYearDocs(t)
		delete(docs.docs, "audit "+auditYearCorp+" 2025")
		if c.doc != nil {
			docs.docs["audit "+auditYearCorp+" 2025"] = c.doc
		}
		in, mem := auditYearRun(t, docs, "2026-03-10")
		if got := auditYearAsked(mem, "accnutAdtorNmNdAdtOpinion"); slices.Contains(got, "2024") || !slices.Contains(got, "2025") {
			t.Errorf("%s: audit asked for years %v, want 2025 only", c.missing, got)
		}
		r := laneBRec(t, in, "000100")
		audit := r.Audit == nil
		if c.outcome != "" {
			audit = r.Audit != nil && r.Audit.Outcome == c.outcome && r.Audit.FilingID == auditYearNew
		}
		if !audit || r.LogicStop != nil || !slices.Contains(r.Missing, c.missing) {
			t.Errorf("%s: audit %+v logic stop %s missing %v, want outcome %q undecided with that reason", c.missing, r.Audit, l1StopText(r.LogicStop), r.Missing, c.outcome)
		}
	}
}

// TestAuditYearFollowsSameDayReportOfStageYear 는 단계 날짜와 **같은 해**의 사업보고서가 당일 접수된 경우를 봄(12월이 아닌 결산 법인 —
// 9월 결산의 2026 사업보고서가 2026-11-16 접수). 감사의견은 2026 으로 물어 「의견거절」, 배당 · 주식 총수는 2025 그대로임.
// 2025 의견은 「적정」 으로 둠 — 지난해로 물으면 통과로 갈림. 분기 · 반기 접수일은 12월 결산 표본 그대로라 그 배치는 실제 9월 결산과 다름.
func TestAuditYearFollowsSameDayReportOfStageYear(t *testing.T) {
	const filing = "20261116000001" // 합성
	docs := auditYearDocs(t)
	fy := "fnltt " + auditYearCorp + " 2025 11011"
	docs.docs["fnltt "+auditYearCorp+" 2026 11011"] = []byte(strings.NewReplacer(auditYearNew, filing, `"bsns_year":"2025"`, `"bsns_year":"2026"`).Replace(string(docs.docs[fy])))
	docs.docs["audit "+auditYearCorp+" 2025"] = w3caAuditBody(t, auditYearCorp, auditYearNew, "제10기(당기)", "적정의견")
	docs.docs["audit "+auditYearCorp+" 2026"] = []byte(strings.ReplaceAll(string(w3caAuditBody(t, auditYearCorp, filing, "제11기(당기)", "의견거절")), "2025-12-31", "2026-09-30"))
	in, mem := auditYearRun(t, docs, "2026-11-16")
	auditYearWantAsked(t, "same-year report", mem, "2026", "2025")
	r := laneBRec(t, in, "000100")
	if r.Latest != "2026 Q3" {
		t.Errorf("latest report %q, want 2026 Q3 (the same-day annual report is not used for values)", r.Latest)
	}
	if r.Audit == nil || r.Audit.Outcome != reportAuditNonClean || r.Audit.FilingID != filing || r.LogicStop == nil || *r.LogicStop != LogicStopAuditNonClean {
		t.Errorf("audit %+v logic stop %s, want the 2026 opinion (nonclean, filing %s) to stop", r.Audit, l1StopText(r.LogicStop), filing)
	}
}

// TestAuditYearKeepsNewestAnnualReport 는 옛 사업보고서의 정정본이 당일 접수돼도 연도가 뒤로 가지 않음을 봄. 채점이 전년 사업보고서도 읽으므로
// 그 정정본도 「당일 접수라 쓰지 않은 사업보고서」 로 보임.
//   - 2025 사업보고서와 2024 정정본이 같은 날(03-10): 더 최근인 2025.
//   - 최신이 이미 2025 사업보고서이고 2024 정정본만 당일(03-11): 2025 그대로.
func TestAuditYearKeepsNewestAnnualReport(t *testing.T) {
	for day, rcept := range map[string]string{"2026-03-10": auditYearFixed, "2026-03-11": "20260311000009"} {
		docs := auditYearDocs(t)
		k := "fnltt " + auditYearCorp + " 2024 11011"
		docs.docs[k] = []byte(strings.ReplaceAll(string(docs.docs[k]), auditYearOld, rcept))
		_, mem := auditYearRun(t, docs, day)
		if n := mem.calls("fnlttSinglAcntAll.json?bsns_year=2024&corp_code=" + auditYearCorp + "&fs_div=CFS&reprt_code=11011"); n != 1 {
			t.Fatalf("%s: 2024 annual report asked %d times, want 1 (the case is not reached)", day, n)
		}
		if got := auditYearAsked(mem, "accnutAdtorNmNdAdtOpinion"); !slices.Equal(got, []string{"2025"}) {
			t.Errorf("%s: audit asked for years %v, want [2025]", day, got)
		}
	}
}

// TestAuditYearAddsNoCalls 는 당일 접수일의 OpenDART 요청이 수리 전과 같은 수 · 같은 차례임을 봄(감사의견의 연도만 다름).
// 기준 둘: ① 수리 전 코드로 잰 요청 수(auditYearCalls) ② 하루 앞 단계(03-09) — 새 사업보고서를 아직 안 쓰는 날이라 수리가 닿지 않는 경로임.
func TestAuditYearAddsNoCalls(t *testing.T) {
	shape := func(day string) []string {
		_, mem := auditYearRun(t, auditYearDocs(t), day)
		var out []string
		for _, s := range mem.seen {
			if strings.Contains(s, "accnutAdtorNmNdAdtOpinion") {
				s = auditYearRe.ReplaceAllString(s, "bsns_year=*")
			}
			out = append(out, auditWindowRe.ReplaceAllString(s, "$1=*"))
		}
		return out
	}
	before, same := shape("2026-03-09"), shape("2026-03-10")
	if len(same) != auditYearCalls || !slices.Equal(before, same) {
		t.Errorf("same-day stage made %d calls, want %d and the same sequence as the day before\nday before %v\nsame day   %v", len(same), auditYearCalls, before, same)
	}
}
