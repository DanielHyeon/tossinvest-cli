#!/usr/bin/env python3
"""EDGAR 채점 입력 규칙 변경(매출 · 순이익 2순위 개념 · 부채총계 유도 · 기간 허용 폭 ± 28일 · 근거 기록 — design D10 164)의 변이 목록.

쓰는 법: python3 -I mutate_edgar_concepts.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
M01 ~ M28 은 시험을 쓰기 전에 정한 목록이다(analysis/tdd/5.2-edgar-concepts-mutation-list.txt, 2026-12-23). 앵커는 구현 뒤에 적었다.
N01 ~ N08 은 구현 뒤에 더했다(배선 · 해 수 상수 · 판 글자 · 시점 값) — 「시험 전에 정함」 이 아니다.
R01 ~ 은 적대 리뷰(2026-12-23) 뒤에 더함 — R01 · R03 ~ R05 는 그 리뷰에서 살아남은 변이, R02 는 그 리뷰로 고친 음수 뺄셈을 옛 동작으로 되돌리는 변이,
R06 은 그 리뷰로 좁힌 부채총계 근거 기록을 옛 범위로 되돌리는 변이다.
S01 ~ S21 은 사람 결정 셋(개념 섞임 · 전년 기간 차이 · 논리 손절 근거 기록, D10 165)의 변이다 — 뜻은 시험을 쓰기 전에 정했고(design D10 165) 앵커와 변이 글자는 구현 뒤에 적었다.
S18 은 「개념 또는 일수」 라 둘(S18a · S18b)로 나눴다. S22 는 새 리포트 줄의 배선이라 구현 뒤에 더했다(N05 와 같은 꼴). N07 의 앵커는 판 올림 2026-12-23b 에 맞췄다.
A01 ~ A15 는 둘째 적대 리뷰어의 변이, T01 ~ T07 은 그 리뷰로 좁힌 근거 기록(읽은 값만)과 하네스의 변이다(D10 166 — 뜻은 시험을 쓰기 전에 정함, 앵커는 구현 뒤).
근거 기록의 거름이 「해 · 마지막 보고서」 에서 「읽은 (접수번호, 항목)」 하나로 바뀌고 논리 손절도 같은 함수를 쓰게 되어, 지워진 줄을 가리키던 M25 · N01 · N02 · R06 ·
S14 ~ S16 · A11 · A13 을 뜻이 같은 새 줄로 옮겼다. U01 은 gstack 리뷰로 고친 것(채점이 오류로 끝나도 읽은 값의 근거를 남김)을 되돌리는 변이고,
그 수리로 바뀐 줄을 가리키던 N02 의 앵커를 새 줄로 옮겼다(read 가 쓰이지 않아 빌드가 깨지지 않게 `_ = read` 를 남김). B01 · B03 ~ B07 · B11 ~ B13 은 셋째 적대 리뷰(1966bc0cf)에서 살아남은 변이다. 그 리뷰의 B08(점수 nil 가드 삭제)은
가드 줄이 수리로 없어져 싣지 않는다 — 같은 입력(score_error)의 근거 기록은 U01 이 잰다. M25 는 그 리뷰의 B09 글자로 바꿔 처음 뜻(더 옛 보고서를 거르지 않음)으로 되돌렸다 —
거름 전체를 끄던 앞 글자는 T01(최근 두 해) · R06(부채총계) · 새 M25(더 옛 보고서)가 나눠 덮는다. A06 · A14 는 틀이 앵커 하나만 바꾸므로 import · 보조 함수 없이 같은 뜻으로 적었다. A05 · A15 · T07 의 대상은 시험 파일이다.
첫 판(029fde5c8, 36개)에서 M21 은 빌드 실패(INVALID — 쓰이지 않는 frac)였다. 변이 글자를 빌드되는 꼴(자릿수 × 0)로 고쳐 M21 만 다시 돌렸다.
변이마다 도구 시험 전체를 돌린다(좁히지 않음).
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

ED, NOTES, LA, REP, RNOTES = "edgar.go", "assemble_lanea_notes.go", "assemble_lanea.go", "report.go", "report_input_notes.go"
SC, VAL, LS, LOGIC = "score.go", "valuation.go", "logicstop.go", "assemble_lanea_logic.go"
LB, CR = "assemble_laneb.go", "cache_rescore_test.go"
T_TOL = ["TestEdgarFlowDurationTolerance"]
T_WIDE = ["TestEdgarWideDaysRecorded"]
T_DPS = ["TestEdgarDPSDurationStaysNarrow"]
T_2ND = ["TestEdgarSecondConcepts"]
T_DER = ["TestEdgarDerivedLiabilities"]
T_NOTE = ["TestLaneAInputNotes"]
T_FMT = ["TestAssembleLaneAUSFormatDetail"]
T_ASM = ["TestAssembleLaneAUSInputNotes"]
T_LINE = ["TestReportUSInputNotesLines"]

BAND = "\t\tif want := a.quarters * edgarQuarterDays; days < want-tol || days > want+tol {\n"
NARROW = "\treturn days < want-edgarNarrowToleranceDays || days > want+edgarNarrowToleranceDays\n"
REV = '{"revenue", []string{"RevenueFromContractWithCustomerExcludingAssessedTax", "Revenues"}, true,'
INC = '{"net_income_owners", []string{"NetIncomeLoss", "NetIncomeLossAvailableToCommonStockholdersBasic"}, true,'
ORDERED = '\t\tif v, days, reason = edgarPick(byConcept[c], accn, a, flow, tol); reason != "concept_absent" {\n'
ABSENT = '\t\t\tcase reason == "concept_absent" && c.field == edgarLiabilitiesField:\n'
DERIVE_IF = "\t\tif liabilitiesAbsent {\n"
DERIVE_CALL = "r.Report.TotalEquity, r.Basis[edgarTotalEquityField]); reason != \"\" {\n"
EQ_NIL = '\tif equity == nil {\n\t\treturn "", "", "concept_absent"\n\t}\n'
LSE_PICK = '\ttotal, _, reason := edgarPick(lse, accn, a, false, 0)\n'
SUB = "\tv, err := edgarDecimalSub(total, *equity)\n"
BASIS = '\treturn v, edgarLSEConcept + " - " + equityConcept, ""\n'
FRAC = "\treturn new(big.Rat).Sub(x, y).FloatString(max(frac(a), frac(b))), nil\n"
NB = '\t\t\tif b := r.Basis[f]; b != "" && b != primary[f] {\n'
ND = "\t\t\tn := LaneAInputNote{Period: period, Field: f, Days: r.WideDays[f]}\n"
# 근거 기록의 거름 하나(D10 166) — 거름을 바꾸는 변이는 전부 이 조건을 고침(slices 참조는 남겨 빌드가 깨지지 않게 함).
FILTER = "\t\t\tif !slices.ContainsFunc(read, func(v ValFact) bool { return v.FilingID == r.Report.FilingID && v.Name == f }) {\n"
# US 채점의 근거 기록 배선(assemble_lanea.go) — N02 · U01.
NOTE_US = "\trec.InputNotes = append(rec.InputNotes, laneAInputNotes(ef.Reports, read)...)\n"
LASTR = "reports[len(reports)-1].Report"
FMT = '\tif errors.As(err, &de) && (de.Reason == discReasonSchema || de.Reason == discReasonUnmeasured) && de.Detail != "" {\n'
COUNT = "\t\tfor g := range hit {\n\t\t\tg.n++\n\t\t}\n"
WIDE_SET = "\t\t\t\t\tr.WideDays[c.field] = days\n"
WIDE_IF = "\t\t\t\tif c.flow && edgarOutsideNarrow(days, a.quarters) {\n"
# R01 은 선언을 루프 밖으로 옮김 — 틀이 변이마다 앵커 하나만 받아 루프 머리부터 선언까지를 통째로 적음.
LOOP_BODY = (
    "\t\tif len(byKey[key]) > 1 {\n"
    '\t\t\tout.Notes = append(out.Notes, key+": claimed by "+strings.Join(byKey[key], ", ")+" — dropped")\n'
    "\t\t\tfor _, accn := range byKey[key] {\n\t\t\t\tdrop(accn)\n\t\t\t}\n\t\t\tcontinue\n\t\t}\n"
    "\t\taccn := byKey[key][0]\n\t\ta := accns[accn]\n"
    '\t\tr := DiscReport{Report: ValReport{FiscalYear: a.fy, Kind: a.kind, Currency: "USD", FilingID: accn, Period: key, ObservedAt: observedAt}}\n'
    "\t\tr.Basis = map[string]string{}\n"
)
LOOP = "\tfor _, key := range keys {\n"
SIGNED = '\tx, err := valParseSigned("minuend", a)\n\tif err != nil {\n\t\treturn "", err\n\t}\n\ty, err := valParseSigned("subtrahend", b)\n'
HEADS = "\tfor _, facts := range byConcept {\n"
FLOW_TOL = "accn, *a, c.flow, edgarFlowToleranceDays)\n"

# ── S: 개념 섞임 · 전년 기간 차이 · 논리 손절 근거(D10 165) ──
T_MIX = ["TestScoreConceptMixedShapes"]
T_LEN = ["TestScorePeriodLengthMismatch"]
T_ORD = ["TestScoreConceptMixedBeforePeriodLength"]
T_LSM = ["TestLogicStopConceptMixed"]
T_LSA = ["TestAssembleUSLogicStopBasis"]
T_CNT = ["TestReportConceptMixedAndPeriodCounts"]
MIX2 = "\t\tif mixed := valMixedConcepts(read, in.Basis); len(mixed) > 0 {\n\t\t\titem2 ="
MIX3 = MIX2.replace("item2", "item3")
LEN2 = "\t\t} else if days, over := scoreGrowthDays(in); over {\n\t\t\titem2 = scoreUnfit(2, ScoreReasonPeriodLength, days)\n"
BRANCH2 = MIX2 + " scoreUnfit(2, ScoreReasonConceptMixed, mixed)\n" + LEN2
SWAP2 = (
    "\t\tif days, over := scoreGrowthDays(in); over {\n\t\t\titem2 = scoreUnfit(2, ScoreReasonPeriodLength, days)\n"
    "\t\t} else if mixed := valMixedConcepts(read, in.Basis); len(mixed) > 0 {\n\t\t\titem2 = scoreUnfit(2, ScoreReasonConceptMixed, mixed)\n"
)
FIRST = "\t\tif _, seen := first[f.Name]; !seen {\n\t\t\tfirst[f.Name] = c\n\t\t}\n\t\tif c == \"\" || c != first[f.Name] {\n"
ONE = '\t\tif _, seen := first[""]; !seen {\n\t\t\tfirst[""] = c\n\t\t}\n\t\tif c == "" || c != first[""] {\n'
FACTS = "\tfirst, mixed := map[string]string{}, map[string]bool{}\n\tfor _, f := range facts {\n"
OVER = "\t\tover = over || diff > scoreQuarterDaysDiffMax\n"
SUBQ = "\t\t\tif in.LatestQuarter > 1 {\n\t\t\t\td -= toDate(year, in.LatestQuarter-1)\n\t\t\t}\n"
LSMIX = "\tif len(valMixedConcepts(res.OperatingFacts, in.Basis)) > 0 {\n\t\tturn, undecided = false, true\n"
LNOTE = "\t\trec.InputNotes = laneAInputNotes(ef.Reports, ls.OperatingFacts)\n"
FLOWDAY = "\t\t\t\tif c.flow {\n\t\t\t\t\tr.FlowDays[c.field] = days\n"
BASE = "\t\t\tm[f] = ValBasis{Concept: c, Days: r.FlowDays[f]}\n"

# ── A · T: 둘째 적대 리뷰 · 읽은 값으로 좁힌 근거 기록(D10 166) ──
T_READ = ["TestInputNotesOnlyWhatScoringRead"]
T_HARN = ["TestCacheRescoreHarness"]
LSIF = "\tif len(valMixedConcepts(res.OperatingFacts, in.Basis)) > 0 {\n"
NO_OP = "valMixedConcepts(func() (out []ValFact) { for _, f := range read { if f.Name != valItemOperating.name { out = append(out, f) } }; return out }(), in.Basis)"
KRCB = "CBDecisions: sl.cb, Audit: sl.audit})"
PRIOR = "cur, prior := quarter(in.LatestFiscalYear), quarter(in.LatestFiscalYear-1)\n"
ADDREAD = "\tres.Read = append(res.Read, read...)\n"


# 항목이 어떤 사유로 결측이면 그 항목이 읽은 값을 싣지 않음(B01 ~ B07). nxt = 그 싣는 줄 바로 뒤에 오는 항목 번호.
def _drop(nxt, cond):
    after = "\n\t// 항목 %d " % nxt
    return ADDREAD + after, "\tif " + cond + " {\n\t" + ADDREAD + "\t}\n" + after



r4.M = [
    # ── 기간 허용 폭 ──
    ("M01", "tool", ED, "\tedgarFlowToleranceDays = 28\n", "\tedgarFlowToleranceDays = 7\n", T_TOL, "재무 항목 허용 폭 28 → 7(되돌림)"),
    ("M02", "tool", ED, "\tedgarFlowToleranceDays = 28\n", "\tedgarFlowToleranceDays = 29\n", T_TOL, "재무 항목 허용 폭 28 → 29"),
    ("M03", "tool", ED, BAND, BAND.replace("days < want-tol", "days <= want-tol"), T_TOL, "아래쪽 경계 비교 < → <="),
    ("M04", "tool", ED, BAND, BAND.replace("days > want+tol", "days >= want+tol"), T_TOL, "위쪽 경계 비교 > → >="),
    ("M05", "tool", ED, NARROW, "\treturn days < want-28 || days > want+28\n", T_WIDE, "옛 폭 밖 기록 문턱 7 → 28"),
    ("M06", "tool", ED, NARROW, "\treturn days < want-0 || days > want+0\n", T_WIDE, "옛 폭 밖 기록 문턱 7 → 0"),
    ("M07", "tool", ED, WIDE_SET, "\t\t\t\t\tr.WideDays[c.field] = a.quarters * edgarQuarterDays\n", T_WIDE, "기록 일수를 실제 일수 대신 기준 일수로"),
    ("M08", "tool", ED, "latestFY, *a, true, edgarNarrowToleranceDays)", "latestFY, *a, true, edgarFlowToleranceDays)", T_DPS, "주당 배당 허용 폭 7 → 28"),
    # ── 2순위 개념 ──
    ("M09", "tool", ED, REV, REV.replace(', "Revenues"', ""), T_2ND, "매출 2순위 Revenues 삭제"),
    ("M10", "tool", ED, REV, '{"revenue", []string{"Revenues", "RevenueFromContractWithCustomerExcludingAssessedTax"}, true,', T_2ND, "매출 개념 순서 뒤바꿈"),
    ("M11", "tool", ED, INC, INC.replace(', "NetIncomeLossAvailableToCommonStockholdersBasic"', ""), T_2ND, "지배주주 순이익 2순위 삭제"),
    ("M12", "tool", ED, INC, '{"net_income_owners", []string{"NetIncomeLossAvailableToCommonStockholdersBasic", "NetIncomeLoss"}, true,', T_2ND, "지배주주 순이익 개념 순서 뒤바꿈"),
    ("M13", "tool", ED, ORDERED, ORDERED.replace('reason != "concept_absent" {', 'reason != "concept_absent" && reason != "value_conflict" {'), T_2ND, "1순위 충돌을 2순위로 가림"),
    # ── 부채총계 유도 ──
    ("M14", "tool", ED, ABSENT, '\t\t\tcase reason != "" && c.field == edgarLiabilitiesField:\n', T_DER, "유도 조건을 모든 결측 사유로 넓힘"),
    ("M15", "tool", ED, DERIVE_IF, "\t\tif liabilitiesAbsent || byConcept[edgarLSEConcept] != nil {\n", T_DER, "Liabilities 가 있어도 유도 값을 씀"),
    ("M16", "tool", ED, SUB, "\tv, err := edgarDecimalSub(*equity, total)\n", T_DER, "뺄셈 방향 뒤바꿈"),
    ("M17", "tool", ED, DERIVE_CALL, DERIVE_CALL.replace("r.Report.TotalEquity,", "r.Report.EquityOwners,"), T_DER, "자본총계 대신 지배주주 자본을 뺌"),
    ("M18", "tool", ED, EQ_NIL, '\tif equity == nil {\n\t\tzero := "0"\n\t\tequity = &zero\n\t}\n', T_DER, "자본총계 결측을 0 으로 보고 유도"),
    ("M19", "tool", ED, LSE_PICK, LSE_PICK + '\tif reason == "value_conflict" {\n\t\tfor _, f := range lse {\n\t\t\tif f.Accn == accn && f.End == a.end && f.Start == nil {\n\t\t\t\ttotal, reason = string(f.Val), ""\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t}\n', T_DER, "합계가 충돌이면 첫 값을 씀"),
    ("M20", "tool", ED, BASIS, '\treturn v, edgarLSEConcept + " - StockholdersEquity", ""\n', T_DER, "근거 글자에 고정 자본 개념 이름"),
    ("M21", "tool", ED, FRAC, "\treturn new(big.Rat).Sub(x, y).FloatString(max(frac(a), frac(b)) * 0), nil\n", T_DER, "소수 자릿수를 버림"),
    # ── 채점 기록 · 리포트 ──
    ("M22", "tool", NOTES, NB, '\t\t\tif b := r.Basis[f]; false && b != primary[f] {\n', T_NOTE, "2순위 · 유도 근거를 기록하지 않음"),
    ("M23", "tool", NOTES, NB, '\t\t\tif b := r.Basis[f]; b != "" {\n', T_NOTE, "1순위 개념에도 근거 기록"),
    ("M24", "tool", NOTES, ND, "\t\t\tn := LaneAInputNote{Period: period, Field: f}\n", T_NOTE, "일수 기록을 남기지 않음"),
    ("M25", "tool", NOTES, FILTER, FILTER.replace("if !slices", "if r.Report.FiscalYear >= " + LASTR + ".FiscalYear-1 && !slices"), T_NOTE, "최신보다 2년 이상 옛 보고서는 거르지 않음(회계연도 거름을 없앰)"),
    ("M26", "tool", NOTES, FMT, FMT.replace('de.Detail != "" {', 'de.Detail != "" && false {'), T_FMT, "형식 오류 세부를 기록하지 않음"),
    ("M27", "tool", NOTES, FMT, '\tif errors.As(err, &de) && de.Detail != "" {\n', T_FMT, "형식 오류가 아닌 실패에도 세부를 기록"),
    ("M28", "tool", RNOTES, COUNT, "\t\tfor g := range hit {\n\t\t\tg.n += len(s.InputNotes)\n\t\t}\n", T_LINE, "리포트 건수를 종목 · 일이 아니라 기록 수로 셈"),
    # ── 구현 뒤에 더한 것 ──
    ("N01", "tool", NOTES, FILTER, FILTER.replace("if !slices", "if r.Report.FiscalYear < " + LASTR + ".FiscalYear || !slices"), T_NOTE + T_READ, "기록에서 전년 보고서가 빠짐"),
    ("N02", "tool", LA, NOTE_US, "\t_ = read\n", T_ASM + T_READ, "채점 기록에 근거 기록을 싣지 않음(배선)"),
    ("N03", "tool", LA, "\t\tlaneANoteFormat(&rec, discDocSubmissions, err)\n", "", T_FMT, "접수 목록 문서의 형식 오류 세부를 싣지 않음(배선)"),
    ("N04", "tool", LA, "\t\tlaneANoteFormat(&rec, discDocCompanyFacts, err)\n", "", T_FMT, "companyfacts 의 형식 오류 세부를 싣지 않음(배선)"),
    ("N05", "tool", REP, "\tr.usInputNotesLines(line)\n", "", ["TestRunUSReportHeadHasInputNotesLines"], "리포트 머리에 새 두 줄을 싣지 않음(배선)"),
    ("N06", "tool", ED, WIDE_IF, "\t\t\t\tif edgarOutsideNarrow(days, a.quarters) {\n", ["TestEdgarWideDaysOnlyOnFlows"], "시점 값에도 일수 기록을 붙임"),
    ("N07", "tool", "rules_dump.go", 'const rulesMirrorEdition = "2026-12-23b"', 'const rulesMirrorEdition = "2026-12-23"', ["TestRulesPastEditionFilesKept"], "판 글자를 앞 판으로 되돌림"),
    ("N08", "tool", ED, "\tfor _, c := range []string{edgarInventoryConcept, edgarLSEConcept} {\n", "\tfor _, c := range []string{edgarInventoryConcept} {\n", T_DER, "부채와 자본 합계 개념을 읽지 않음"),
    # ── 적대 리뷰(2026-12-23) 뒤에 더한 것 ──
    ("R01", "tool", ED, LOOP + LOOP_BODY + "\t\tliabilitiesAbsent := false\n", "\tliabilitiesAbsent := false\n" + LOOP + LOOP_BODY, ["TestEdgarDerivedLiabilitiesPerReport"], "「Liabilities 없음」 표지를 루프 밖에 선언(앞 보고서 것이 뒤로 샘)"),
    ("R02", "tool", ED, SIGNED, SIGNED.replace("valParseSigned", "parseDecimal"), T_DER, "유도 뺄셈이 음수를 거절(옛 동작)"),
    ("R03", "tool", ED, HEADS, "\tfor name, facts := range byConcept {\n\t\tif name == edgarLSEConcept {\n\t\t\tcontinue\n\t\t}\n", ["TestEdgarLSECountsTowardAccessions"], "합계 개념을 접수 · 기말 계산에서 뺌"),
    ("R04", "tool", ED, FLOW_TOL, 'accn, *a, c.flow, map[bool]int{true: edgarFlowToleranceDays, false: edgarNarrowToleranceDays}[c.field == "revenue"])\n', T_TOL, "영업이익 · 순이익만 옛 폭 7"),
    ("R05", "tool", ED, WIDE_IF, WIDE_IF.replace("c.flow &&", 'c.field == "revenue" &&'), T_WIDE, "일수 기록을 매출에만 남김"),
    ("R06", "tool", NOTES, FILTER, FILTER.replace("if !slices", "if f != edgarLiabilitiesField && !slices"), T_NOTE + T_ASM + ["TestDerivedLiabilitiesNotedOnlyWhenScored"] + T_READ, "부채총계 근거를 모든 보고서에서 적음"),
    # ── 사람 결정 셋(D10 165) ──
    ("S01", "tool", SC, MIX2, MIX2.replace("len(mixed) > 0", "len(mixed) < 0"), T_MIX, "항목 2 의 섞임 검사 삭제"),
    ("S02", "tool", SC, MIX3, MIX3.replace("len(mixed) > 0", "len(mixed) < 0"), T_MIX, "항목 3 의 섞임 검사 삭제"),
    ("S03", "tool", VAL, FIRST, ONE, T_MIX, "섞임 판정이 항목 이름을 가르지 않음"),
    ("S04", "tool", VAL, FACTS, FACTS.replace("range facts", "range facts[:min(2, len(facts))]"), T_MIX, "섞임 판정이 처음 두 값만 봄"),
    ("S05", "tool", VAL, "\tif basis == nil {\n", "\tif false {\n", ["TestScoreEvaluateFull"] + T_LSM, "근거 없는 입력(KR)에서도 검사가 걸림"),
    ("S06", "tool", SC, "\tscoreQuarterDaysDiffMax = 7\n", "\tscoreQuarterDaysDiffMax = 8\n", T_LEN, "기간 문턱 7 → 8"),
    ("S07", "tool", SC, OVER, OVER.replace("diff >", "diff >="), T_LEN, "기간 비교 > → >="),
    ("S08", "tool", SC, SUBQ, "", T_LEN, "단독 분기 대신 누적 일수를 견줌"),
    ("S09", "tool", SC, OVER, OVER.replace("diff >", "it.name != valItemOperating.name && diff >"), T_LEN, "기간 검사에서 영업이익 생략"),
    ("S10", "tool", SC, OVER, OVER.replace("diff >", "it.name != valItemRevenue.name && diff >"), T_LEN, "기간 검사에서 매출 생략"),
    ("S11", "tool", SC, BRANCH2, SWAP2, T_ORD, "사유 순서 뒤집기(기간이 섞임보다 먼저)"),
    ("S12", "tool", LS, LSMIX, LSMIX.replace("> 0", "< 0"), T_LSM + T_LSA, "논리 손절의 섞임 검사 삭제"),
    ("S13", "tool", LS, LSMIX, LSMIX.replace("turn, undecided = false, true", "undecided = true"), T_LSM + T_LSA, "섞임인데 적자 전환 사유가 그대로 나감"),
    ("S14", "tool", LOGIC, LNOTE, LNOTE + '\t\tfor i := range rec.InputNotes {\n\t\t\trec.InputNotes[i].Basis = ""\n\t\t}\n', T_LSA, "논리 손절 근거에서 2순위 개념 생략"),
    ("S15", "tool", LOGIC, LNOTE, LNOTE + "\t\tfor i := range rec.InputNotes {\n\t\t\trec.InputNotes[i].Days = 0\n\t\t}\n", T_LSA, "논리 손절 근거에서 일수 생략"),
    ("S16", "tool", LOGIC, LNOTE, "\t\tfor _, r := range ef.Reports {\n\t\t\tls.OperatingFacts = append(ls.OperatingFacts, ValFact{Name: valItemOperating.name, FilingID: r.Report.FilingID})\n\t\t}\n" + LNOTE, T_LSA, "논리 손절 근거가 판정이 읽지 않은 보고서도 적음"),
    ("S17", "tool", ED, FLOWDAY, FLOWDAY.replace("if c.flow {", "if c.flow && edgarOutsideNarrow(days, a.quarters) {"), ["TestLaneABases"] + T_LEN, "해석이 옛 폭 밖 일수만 담음(안쪽 일수 누락)"),
    ("S18a", "tool", NOTES, BASE, "\t\t\t_ = c\n\t\t\tm[f] = ValBasis{Days: r.FlowDays[f]}\n", ["TestLaneABases"] + T_MIX, "근거 묶음이 개념을 싣지 않음"),
    ("S18b", "tool", NOTES, BASE, "\t\t\tm[f] = ValBasis{Concept: c}\n", ["TestLaneABases"] + T_LEN, "근거 묶음이 일수를 싣지 않음"),
    ("S19", "tool", LA, ", Basis: laneABases(ef.Reports)})\n", "})\n", T_MIX + T_LEN, "채점 조립이 근거를 넘기지 않음"),
    ("S20", "tool", LOGIC, "reports, laneABases(ef.Reports))\n", "reports, nil)\n", T_LSA, "논리 손절 조립이 근거를 넘기지 않음"),
    ("S21", "tool", RNOTES, 'mixed.part("개념 섞임 결측"), length.part("전년 기간 차이 결측"),', "", T_CNT + T_LINE, "리포트 줄의 섞임 · 기간 차이 건수 누락"),
    ("S22", "tool", REP, "\tr.usLogicNotesLine(line)\n", "", ["TestRunUSReportHeadHasLogicNotesLine"], "논리 손절 근거 줄이 리포트 머리에 안 붙음"),
    # ── 둘째 적대 리뷰어의 변이(D10 166) ──
    ("A01", "tool", SC, "\t\t\tif in.LatestQuarter > 1 {\n", "\t\t\tif in.LatestQuarter == 2 {\n", T_LEN, "단독 분기 차감을 2분기에서만(3 · 4분기는 누적 비교)"),
    ("A02", "tool", SC, "d -= toDate(year, in.LatestQuarter-1)", "d -= toDate(year, 1)", T_LEN, "직전 누적 대신 1분기 누적을 뺌"),
    ("A03", "tool", LS, "res.OperatingFacts, vr.missing = vr.take()", "res.OperatingFacts, _ = vr.take()", T_LSM, "① 의 결측 이름표를 되돌려 놓지 않음"),
    ("A04", "tool", LS, LSIF, LSIF.replace("if len", "if !undecided && len"), T_LSM, "이미 판정 불가면 섞임 까닭을 안 적음"),
    ("A05", "tool", CR, 'dps(old, false) + " → " + dps(now, false)', 'dps(old, true) + " → " + dps(now, true)', T_HARN, "하네스가 배당수익률 값을 찍음"),
    ("A06", "tool", SC, MIX3, MIX3.replace("valMixedConcepts(read, in.Basis)", NO_OP), ["TestScoreItem3OperatingMixed"], "항목 3 의 섞임 검사에서 영업이익 생략"),
    ("A07", "tool", LA, "DPS: d.dps, ObservedPrice: price})\n", "DPS: d.dps, ObservedPrice: price, Basis: ValBases{}})\n", ["TestAssembleLaneAKR"], "KR 채점이 빈(비 nil) 근거를 넘김"),
    ("A08", "tool", LOGIC, KRCB, KRCB.replace("})", ", Basis: ValBases{}})"), ["TestL1tLaneAKRAuditUnread"], "KR 레인 A 논리 손절이 빈(비 nil) 근거를 넘김"),
    ("A09", "tool", LB, KRCB, KRCB.replace("})", ", Basis: ValBases{}})"), ["TestAssembleLaneBKR"], "KR 레인 B 논리 손절이 빈(비 nil) 근거를 넘김"),
    ("A10", "tool", VAL, "\t\tif mixed[f.Name] {\n", "\t\tif len(mixed) > 0 {\n", T_MIX, "안 섞인 항목의 개념도 근거에 적음"),
    ("A11", "tool", NOTES, FILTER, FILTER.replace("if !slices", "if !(f == edgarLiabilitiesField && r.Report.FiscalYear == " + LASTR + ".FiscalYear) && !slices"), T_NOTE + T_READ, "부채 유도를 최신 회계연도의 모든 보고서에서 적음"),
    ("A12", "tool", ED, "\t\t\t\t\tr.FlowDays[c.field] = days\n", "\t\t\t\t\tr.FlowDays[c.field] = a.quarters * edgarQuarterDays\n", ["TestLaneABases"] + T_LEN, "판정용 일수를 기준 일수로"),
    ("A13", "tool", LOGIC, LNOTE, LNOTE.replace("ef.Reports,", "slices.DeleteFunc(slices.Clone(ef.Reports), func(r DiscReport) bool { return r.Report.FiscalYear < last.FiscalYear }),"), T_LSA, "논리 손절 근거에서 전년 보고서가 빠짐"),
    ("A14", "tool", SC, PRIOR, PRIOR.replace("quarter(in.LatestFiscalYear-1)", "max(91, quarter(in.LatestFiscalYear-1))"), T_LEN, "전년 단독 일수가 91 미만이면 91 로 봄"),
    ("A15", "tool", CR, "\t\tcase stop(old.LogicStop) != stop(now.LogicStop):\n", "\t\tcase stop(old.LogicStop) != stop(now.LogicStop) && now.LogicStop != nil:\n", T_HARN, "하네스가 「→ 판정 불가」 로 바뀐 종목을 달라진 것으로 세지 않음"),
    # ── 읽은 값으로 좁힌 근거 기록 · 하네스(D10 166) ──
    ("T01", "tool", NOTES, FILTER, FILTER.replace("if !slices", "if (r.Report.FiscalYear < " + LASTR + ".FiscalYear-1 || f == edgarLiabilitiesField && r.Report.FilingID != " + LASTR + ".FilingID) && !slices"), T_NOTE + T_READ, "근거 기록이 읽은 값으로 거르지 않음(해 · 마지막 보고서 기준으로 되돌림)"),
    ("T02", "tool", NOTES, FILTER, FILTER.replace(" && v.Name == f", ""), T_NOTE + T_READ, "접수번호만으로 거름(항목을 가르지 않음)"),
    ("T03", "tool", SC, ADDREAD + "\n\t// 항목 6 ", "\n\t// 항목 6 ", T_READ + T_ASM + ["TestDerivedLiabilitiesNotedOnlyWhenScored"], "항목 4 가 읽은 값이 거름에 안 들어감(부채총계 유도 기록 누락)"),
    ("T04", "tool", SC, ADDREAD + "\n\t// 항목 3 ", "\n\t// 항목 3 ", T_READ, "항목 2 가 읽은 값이 거름에 안 들어감"),
    ("T05", "tool", SC, ADDREAD + "\n\t// 항목 4 ", "\n\t// 항목 4 ", T_READ, "항목 3 이 읽은 값이 거름에 안 들어감"),
    ("T06", "tool", LOGIC, LNOTE, "\t\tfor _, f := range ls.OperatingFacts {\n\t\t\tfor _, name := range laneANotedFields {\n\t\t\t\tls.OperatingFacts = append(ls.OperatingFacts, ValFact{Name: name, FilingID: f.FilingID})\n\t\t\t}\n\t\t}\n" + LNOTE, T_LSA, "논리 손절 근거가 접수번호만으로 거름"),
    ("T07", "tool", CR, "\t\tcase !slices.Equal(old.Missing, now.Missing):\n", "\t\tcase false:\n", T_HARN, "하네스가 결측 까닭만 바뀐 종목을 세지 않음"),
    # ── gstack 리뷰 뒤 — 채점 오류여도 읽은 값의 근거를 남김(D10 166) ──
    ("U01", "tool", LA, NOTE_US, "\tif rec.Score != nil {\n\t" + NOTE_US + "\t}\n", ["TestInputNotesKeptOnScoreError"], "채점 오류면 읽은 목록을 버림(되돌림)"),
    # ── 셋째 적대 리뷰에서 살아남은 변이 ──
    ("B01", "tool", SC, *_drop(3, "len(item2.Missing) == 0"), T_READ, "항목 2 가 입력 결측이면 읽은 값을 안 실음"),
    ("B03", "tool", SC, *_drop(3, "item2.Reason != ScoreReasonConceptMixed"), T_READ, "항목 2 가 개념 섞임이면 읽은 값을 안 실음"),
    ("B04", "tool", SC, *_drop(4, "item3.Reason != ScoreReasonConceptMixed"), T_READ, "항목 3 이 개념 섞임이면 읽은 값을 안 실음"),
    ("B05", "tool", SC, *_drop(3, "item2.Reason != ScoreReasonPeriodLength"), T_READ, "항목 2 가 기간 차이면 읽은 값을 안 실음"),
    ("B06", "tool", SC, *_drop(4, "item3.Reason != ScoreReasonRevenueNonPos"), T_READ, "항목 3 이 매출 0 이하면 읽은 값을 안 실음"),
    ("B07", "tool", SC, *_drop(6, "item4.Reason != ScoreReasonLiabilitiesNeg"), T_READ, "항목 4 가 부채 음수면 읽은 값을 안 실음"),
    ("B11", "tool", CR, "\t\tcase rescoreNoOriginal(now.Missing):\n", "\t\tcase false && rescoreNoOriginal(now.Missing):\n", T_HARN, "하네스가 원문 없는 논리 손절 종목을 판정 · 까닭이 바뀐 것으로 셈"),
    ("B12", "tool", LOGIC, LNOTE, "\t\tif !slices.Contains(ls.Missing, logicStopMissConceptMixed) || len(ls.Missing) == 1 {\n\t" + LNOTE + "\t\t}\n", T_LSA, "논리 손절: 결측과 섞임이 같이 있으면 근거를 안 적음"),
    ("B13", "tool", LOGIC, LNOTE, "\t\tif ls.Reason != nil || slices.Contains(ls.Missing, logicStopMissConceptMixed) {\n\t" + LNOTE + "\t\t}\n", T_LSA, "논리 손절: 입력 결측으로 판정 불가면 근거를 안 적음"),
]

if __name__ == "__main__":
    r4.main()
