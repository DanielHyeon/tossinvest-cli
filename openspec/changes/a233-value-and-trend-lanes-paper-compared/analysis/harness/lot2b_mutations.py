#!/usr/bin/env python3
"""a233 로트 2b 핵심 가드 변이 하네스(2026-12-07).

무엇을 하나: tools/a233-lane-paper-compare 를 tools/a233-lot2b-mut-<pid> 사본으로 복사하고,
무변이 대조군이 GREEN 인지 먼저 본 뒤 변이마다 사본 파일 하나를 바꿔 `go test -count=1 -timeout 120s ./<사본>/` 를 돌림.
FAIL 이면 CAUGHT, ok 면 SURVIVED. 변이 하나가 끝나면 사본 파일을 원문으로 되돌리고, 끝나면 사본을 지움.
원본 디렉터리는 읽기만 함(시작 · 끝 sha256 대조). 네트워크 0 — 시험은 httptest · fixture 만 씀.

실행: python3 -I <이 파일> <worktree 루트>
"""
import hashlib
import os
import pathlib
import re
import shutil
import subprocess
import sys

ROOT = pathlib.Path(sys.argv[1]).resolve()
SRC = ROOT / "tools" / "a233-lane-paper-compare"
COPY = ROOT / "tools" / f"a233-lot2b-mut-{os.getpid()}"

# (이름, 파일, 원문 조각(정확히 1회), 바꿀 조각, 기대해서 잡을 시험)
MUTANTS = [
    ("M01 OpenDART 본문 status 판정 무력화(HTTP 200 오류를 성공으로)", "disclosure_http.go",
     "	if status == dartStatusOK {\n		return nil\n	}", "	if true {\n		return nil\n	}", "TestDiscDartBodyStatusLatch"),
    ("M02 013 도 걸쇠(조회 없음과 인증 · 한도 구분 삭제)", "disclosure_http.go",
     "	if status != dartStatusNoData {", "	if true {", "TestDiscDartBodyStatusLatch"),
    ("M03 sj_div 거름 삭제(account_id 만으로 찾음)", "opendart.go",
     "if r.SjDiv == div && r.AccountID == id {", "if (r.SjDiv == div || true) && r.AccountID == id {", "TestDartFinancials*"),
    ("M04 IS 우선 삭제(늘 CIS)", "opendart.go",
     "		hasIS = hasIS || r.SjDiv == \"IS\"", "		hasIS = false", "TestDartFinancialsFiltersBySjDiv"),
    ("M05 중복 account_id 를 결측 대신 첫 값", "opendart.go",
     "			if len(hits) > 1 {\n				dup = true", "			if false {\n				dup = true", "TestDartFinancialsDuplicateAndAliasRules"),
    ("M06 영업이익 두 ID 충돌을 첫 값으로", "opendart.go",
     "		case slices.ContainsFunc(found, func(v string) bool { return v != found[0] }):", "		case false:", "TestDartFinancialsDuplicateAndAliasRules"),
    ("M07 3분기 손익을 누적 대신 3분기 단독", "opendart.go",
     "	if reprt != dartReprtFY && flow {", "	if false {", "TestDartFinancialsSamsungQ3IsCumulative"),  # 7회차: B1 로 넓힌 같은 자리
    ("M08 금액 모양 검사 완화(쉼표 · 소수 허용)", "opendart.go",
     "dartAmountShape    = regexp.MustCompile(`^-?[0-9]+$`)", "dartAmountShape    = regexp.MustCompile(`^[-+0-9,. ]+$`)", "TestDartFinancialsAmountShapes"),
    ("M09 쉼표 숫자 모양 완화", "opendart.go",
     "dartGroupedShape   = regexp.MustCompile(`^[0-9]{1,3}(,[0-9]{3})*$`)", "dartGroupedShape   = regexp.MustCompile(`^[0-9,]+$`)", "TestDartDPSRows"),
    ("M10 쉼표를 떼지 않음", "opendart.go",
     "	s := strings.ReplaceAll(v, \",\", \"\")", "	s := v", "TestDartDPSSamsung"),
    ("M11 배당 \"-\" 를 0 으로", "opendart.go",
     "	if v == \"-\" {\n		return nil, nil\n	}", "	if v == \"-\" {\n		z := \"0\"\n		return &z, nil\n	}", "TestDartDPSRows"),
    ("M12 전환사채 정확 일치 → 부분 일치", "opendart.go",
     "	return name == dartCBDecision", "	return strings.Contains(name, \"전환사채\")", "TestDartIsCBDecisionExact"),
    ("M13 대괄호 머리를 하나만 뗌", "opendart.go",
     "	for strings.HasPrefix(name, \"[\") {", "	if strings.HasPrefix(name, \"[\") {", "TestDartIsCBDecisionExact"),
    ("M14 대괄호 머리를 떼지 않음", "opendart.go",
     "		name = name[end+1:]", "		_ = end", "TestDartIsCBDecisionExact"),
    ("M15 전환사채 날짜를 접수번호 앞자리로", "opendart.go",
     "		date := r.RceptDt[:4] + \"-\" + r.RceptDt[4:6] + \"-\" + r.RceptDt[6:]", "		date := r.RceptNo[:4] + \"-\" + r.RceptNo[4:6] + \"-\" + r.RceptNo[6:8]", "TestDartListPageConvertibleBonds"),
    ("M16 쪽 사이 총건수 변동 허용", "opendart.go",
     "		} else if p.TotalPage != first.TotalPage || p.TotalCount != first.TotalCount {", "		} else if p.TotalPage != first.TotalPage {", "TestDartConvertibleBondsPaging"),
    ("M17 corpCode 종목코드 중복 허용(뒤 값)", "opendart.go",
     "		if _, dup := out[stock]; dup {", "		if false {", "TestDartCorpCodesSchema"),
    ("M18 Form 4 불리언 1 표기 무시", "edgar.go",
     "	case \"true\", \"1\":", "	case \"true\":", "TestEdgarParseForm4"),
    ("M19 Form 4 불리언 0 표기 무시(오류)", "edgar.go",
     "	case \"false\", \"0\":", "	case \"false\":", "TestEdgarParseForm4"),
    ("M20 Form 4 불리언 요소 없음을 true 로", "edgar.go",
     "	if p == nil {\n		return false, nil\n	}", "	if p == nil {\n		return true, nil\n	}", "TestEdgarParseForm4"),
    ("M21 Form 4 불리언 처음 보는 표기를 false 로", "edgar.go",
     "	return false, fmt.Errorf(\"form 4: %s boolean shape\", field)", "	return false, nil", "TestEdgarParseForm4Schema"),
    ("M22 Form 4 임원 · 이사 칸 뒤바꿈", "edgar.go",
     "IsOfficer: rel[0], IsDirector: rel[1]", "IsOfficer: rel[1], IsDirector: rel[0]", "TestEdgarParseForm4"),
    ("M23 Form 4 한 건 실패를 건너뜀(부분 목록)", "edgar.go",
     "		body, err := c.get(ctx, &c.edgar, edgarWWWHost, path, nil)\n		if err != nil {\n			return unavailable, err\n		}", "		body, err := c.get(ctx, &c.edgar, edgarWWWHost, path, nil)\n		if err != nil {\n			continue\n		}", "TestEdgarForm4Input"),
    ("M24 submissions 덮개 검사 삭제", "edgar.go",
     "	if subs.CoveredFrom != \"\" && subs.CoveredFrom > start {", "	if false {", "TestEdgarForm4Input"),
    ("M25 companyfacts 누적 대신 가장 늦은 start", "edgar.go",
     "			minStart = min(minStart, *f.Start)", "			minStart = max(minStart, *f.Start)", "TestEdgarFactsAAPL"),
    ("M26 companyfacts 판정일 뒤 접수분 사용", "edgar.go",
     "		if a.filed > asOf {", "		if false {", "TestEdgarFactsAAPL"),
    ("M27 실적 8-K 부분 일치", "edgar.go",
     "slices.Contains(strings.Split(f.Items, \",\"), \"2.02\")", "strings.Contains(f.Items, \"2.02\")", "TestEdgarEarnings8K"),
    ("M28 호출 상한 하나 넘김(>=  → >)", "disclosure_http.go",
     "	if g.calls >= g.maxCalls {", "	if g.calls > g.maxCalls {", "TestDiscCallCapIsExactPerGroup"),
    ("M29 OpenDART 걸쇠가 EDGAR 도 멈춤", "disclosure_http.go",
     "		c.dart.stopped = \"dart_\" + status", "		c.dart.stopped, c.edgar.stopped = \"dart_\"+status, \"dart_\"+status", "TestDiscHTTPAuthAndLimitLatchOnlyTheirGroup|TestDiscDartBodyStatusLatch"),
    ("M30 키 모양 검사 완화(39~41자)", "secrets.go",
     "dartKeyBare  = regexp.MustCompile(`^[A-Za-z0-9]{40}$`)", "dartKeyBare  = regexp.MustCompile(`^[A-Za-z0-9]{39,41}$`)", "TestSecretsDartKeyRejectedShapesLeakNothing"),
    ("M31 이름=값 줄 전체를 키로", "secrets.go",
     "		return m[1], nil", "		return line, nil", "TestSecretsDartKeyAcceptedShapes"),
    ("M32 전송 오류 원문(URL · UA)을 감쌈", "disclosure_http.go",
     "	return discFail(g, endpoint, discReasonTransport, \"\")", "	return discFail(g, endpoint, discReasonTransport, err.Error())", "TestDiscSecretsNeverLeakOnAnyPath"),
    ("M33 타임아웃 오류 원문을 감쌈", "disclosure_http.go",
     "		return discFail(g, endpoint, discReasonTimeout, \"\")", "		return discFail(g, endpoint, discReasonTimeout, err.Error())", "TestDiscSecretsNeverLeakOnAnyPath"),
    ("M34 오류 endpoint 에 질의 문자열(키) 실음", "disclosure_http.go",
     "	endpoint := host + path\n	if err := ctx.Err(); err != nil {", "	endpoint := host + path + \"?\" + withDartKey(q, c.dartKey).Encode()\n	if err := ctx.Err(); err != nil {", "TestDiscSecretsNeverLeakOnAnyPath"),
    ("M35 해석기 오류에 본문 값 실음", "opendart.go",
     "				return DiscReport{}, fmt.Errorf(\"fnltt: %s amount shape\", a.name)", "				return DiscReport{}, fmt.Errorf(\"fnltt: %s amount shape %s\", a.name, *v)", "TestDiscSecretsNeverLeakOnAnyPath"),
    ("M36 EDGAR 오류에 본문 값 실음(티커)", "edgar.go",
     "			return nil, errors.New(\"tickers: ticker repeated\")", "			return nil, fmt.Errorf(\"tickers: ticker repeated %s\", *v.Ticker)", "TestDiscSecretsNeverLeakOnAnyPath"),
    ("M37 EDGAR 오류에 응답 JSON 키 실음(리뷰 지적 경로)", "edgar.go",
     "			return nil, errors.New(\"tickers: entry fields\")", "			return nil, fmt.Errorf(\"tickers: entry fields %v\", d)", "TestDiscSecretsNeverLeakOnAnyPath"),
    # 5회차: 관리자 사본 변이에서 살아남은 넷(h12 · h14 · e4 · e7) — 시험만 더해 닫음(생산 코드 무변경).
    ("M38 (h12) 실패한 전송은 상한을 안 씀(calls++ 를 Do 성공 뒤로)", "disclosure_http.go",
     "\tg.calls++\n\tg.last = c.now()\n\tresp, err := c.hc.Do(req)\n\tif err != nil {\n\t\treturn nil, c.transportError(ctx, g, endpoint, err)\n\t}",
     "\tg.last = c.now()\n\tresp, err := c.hc.Do(req)\n\tif err != nil {\n\t\treturn nil, c.transportError(ctx, g, endpoint, err)\n\t}\n\tg.calls++",
     "TestDiscFailedCallsCountTowardCap"),
    ("M39 (h14) status 필드 없는 JSON 을 통과", "disclosure_http.go",
     "\tif json.Unmarshal(body, &head) != nil || head.Status == nil {",
     "\tif json.Unmarshal(body, &head) == nil && head.Status == nil {\n\t\treturn body, nil\n\t}\n\tif json.Unmarshal(body, &head) != nil || head.Status == nil {",
     "TestDartJSONBodyRequiresStatusField"),
    ("M40 (e4) Form 4 창 시작을 하루 앞당김(−29 → −30)", "edgar.go",
     "-(form4WindowDays - 1)", "-form4WindowDays", "TestEdgarForm4WindowEdge"),
    ("M41 (e7) 흐름 기간 허용 폭 ±7 → ±40", "edgar.go",
     "days < want-7 || days > want+7", "days < want-40 || days > want+40", "TestEdgarFlowDurationTolerance"),
    # 6회차: 사람 결정 D10 43~46(2026-12-07 다섯째 답 3~6번) 새 규칙.
    ("M42 (43) 주식수 대체 표시 누락(발행으로 대체해도 outstanding)", "opendart.go",
     "return DartSharesPick{Shares: &f, Basis: DartSharesBasisIssuedSubstitute}", "return DartSharesPick{Shares: &f, Basis: DartSharesBasisOutstanding}",
     "TestDartValSharesSubstitution"),
    ("M43 (43) 대체 없이 결측(유통 없으면 바로 결측)", "opendart.go",
     "case dartPositive(s.Issued):", "case false && dartPositive(s.Issued):", "TestDartValSharesSubstitution"),  # 7회차: 수리 3 뒤 자리
    ("M44 (43) 둘 다 없으면 0", "opendart.go",
     "return DartSharesPick{Missing: DartSharesMissing}", "return DartSharesPick{Shares: &ValFact{Name: \"shares\", Value: \"0\", Unit: \"shares\"}, Basis: DartSharesBasisOutstanding}",
     "TestDartValSharesSubstitution"),
    ("M45 (44 KR) 세 칸 중 당기만 보고 0", "opendart.go",
     "case cells[1] == nil && cells[2] == nil:", "case true:", "TestDartDPSThreeYearRule"),
    ("M46 (44 KR) 전전기 이력 무시하고 0", "opendart.go",
     "case cells[1] == nil && cells[2] == nil:", "case cells[1] == nil:", "TestDartDPSThreeYearRule"),
    ("M47 (44 US) 이력 있는데 0", "edgar.go",
     "if slices.ContainsFunc(evidence, func(x edgarRawFact) bool", "if false && slices.ContainsFunc(evidence, func(x edgarRawFact) bool", "TestEdgarDPSThreeYearRule"),  # 7회차: 수리 2 뒤 자리
    ("M48 (44 US) 3년 대신 최근 1년만 보고 0", "edgar.go",
     "for y := a.fy; y > a.fy-3; y-- {", "for y := a.fy; y > a.fy-1; y-- {", "TestEdgarDPSThreeYearRule"),
    ("M49 (44) 근거 없는 0", "disclosure_dividend.go",
     "return DiscDPS{DPS: &f, DPSBasis: DPSBasisNoDividend3y}", "return DiscDPS{DPS: &f}", "TestDartDPSThreeYearRule|TestEdgarDPSThreeYearRule"),
    ("M50 (44 US) 값 결함(기간 등)도 이력 판정으로 넘김", "edgar.go",
     "if reason != \"concept_absent\" {", "if false {", "TestEdgarDPSThreeYearRule"),
    ("M51 (45) CB 포함 · 다름을 통과(무시)", "opendart.go",
     "case strings.Contains(r.ReportName, dartCBPhrase):", "case false:", "TestDartCBHeldWhenContainsButNotExact"),
    ("M52 (45) CB 포함 · 다름을 발행으로", "opendart.go",
     "m.Held[r.StockCode] = append(m.Held[r.StockCode], r.RceptNo)", "m.Filings[r.StockCode] = append(m.Filings[r.StockCode], FinFiling{FilingID: r.RceptNo})",
     "TestDartCBHeldWhenContainsButNotExact"),
    ("M53 (46) US 판정일을 ET 대신 KST 날짜로", "disclosure_asof.go",
     "zone = \"America/New_York\"", "zone = \"Asia/Seoul\"", "TestDisclosureAsOfDate"),
    ("M54 (46) companyfacts 당일 접수 제외", "edgar.go",
     "if a.filed > asOf {", "if a.filed >= asOf {", "TestEdgarFactsFiledOnAsOfIncluded"),
    ("M55 (46) Form 4 당일 접수 제외", "edgar.go",
     "f.FilingDate > asOf", "f.FilingDate >= asOf", "TestEdgarForm4FiledOnAsOfIncluded"),
    # 7회차: B1(1분기 · 반기 해석) · 수리 1~3.
    ("M56 (B1) 분기 누적 규칙을 3분기만으로 되돌림(1분기 · 반기 손익을 3개월 값으로)", "opendart.go",
     "\tif reprt != dartReprtFY && flow {", "\tif reprt == dartReprtQ3 && flow {", "TestDartQuarterlyCumulativeReducesToThreeMonthAmounts"),
    ("M57 (B1) 반기만 3개월 값(11012 를 누적 아닌 값으로)", "opendart.go",
     "\tif reprt != dartReprtFY && flow {", "\tif reprt != dartReprtFY && reprt != dartReprtH1 && flow {", "TestDartQuarterlyCumulativeReducesToThreeMonthAmounts"),
    ("M58 (B1) 1분기만 3개월 값(누적 칸 안 읽음)", "opendart.go",
     "\tif reprt != dartReprtFY && flow {", "\tif reprt != dartReprtFY && reprt != dartReprtQ1 && flow {", "TestDartQuarterlyEdgeVerdictsMatchQ3"),
    ("M59 (B1) 1분기 · 반기 종류 뒤바꿈", "opendart.go",
     "dartReprtQ1: ValKindQ1, dartReprtH1: ValKindH1", "dartReprtQ1: ValKindH1, dartReprtH1: ValKindQ1", "TestDartQuarterlyCumulativeReducesToThreeMonthAmounts"),
    ("M60 (B1) 반기 요청을 다시 거절", "opendart.go",
     "case dartReprtFY, dartReprtQ1, dartReprtH1, dartReprtQ3:", "case dartReprtFY, dartReprtQ1, dartReprtQ3:", "TestDartFinancialsReportCodeSetBeforeRequest"),
    ("M61 (B1) 목록 밖 보고서 코드 요청 허용", "opendart.go",
     "case dartReprtFY, dartReprtQ1, dartReprtH1, dartReprtQ3:", "case dartReprtFY, dartReprtQ1, dartReprtH1, dartReprtQ3, \"11015\":", "TestDartFinancialsReportCodeSetBeforeRequest"),
    ("M62 (수리 1 · u2) 한 해를 두 10-K 가 주장해도 첫째만 봄", "edgar.go",
     "if len(ks) != 1 {", "if len(ks) == 0 {", "TestEdgarDPSThreeYearRule"),
    ("M63 (수리 2) 증거 목록에서 PaymentsOfDividends 빼기", "edgar.go",
     "\"PaymentsOfDividends\", \"PaymentsOfDividendsCommonStock\",", "\"PaymentsOfDividendsCommonStock\",", "TestEdgarDPSDividendEvidenceConcepts"),
    ("M64 (수리 2) 0 값 거름 빼기(0 인 사실도 증거)", "edgar.go",
     "slices.Contains(three, x.Accn) && edgarNonZero(x.Val)", "slices.Contains(three, x.Accn)", "TestEdgarDPSDividendEvidenceConcepts"),
    ("M65 (수리 2) 증거를 Declared 하나로 되돌림", "edgar.go",
     "for _, c := range edgarDividendEvidence {", "for _, c := range edgarDividendEvidence[:1] {", "TestEdgarDPSDividendEvidenceConcepts"),
    ("M66 (수리 3) 유통 0 을 그대로 씀", "opendart.go",
     "case dartPositive(s.Outstanding):", "case s.Outstanding != nil:", "TestDartValSharesSubstitution"),
    ("M67 (수리 3) 발행 0 을 대체값으로 씀", "opendart.go",
     "case dartPositive(s.Issued):", "case s.Issued != nil:", "TestDartValSharesSubstitution"),
    # ---- 8회차: US 재무 매핑(D10 47 · 53~56) ----
    ("M68 (US) 자본총계 우선순위 뒤바꿈", "edgar.go",
     '[]string{"StockholdersEquity", "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest"}', '[]string{"StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest", "StockholdersEquity"}', "TestEdgarUSDerivedShapes"),
    ("M69 (US) 2순위를 항상 씀(마지막 개념만 봄)", "edgar.go",
     "	for _, c := range concepts {", "	for _, c := range concepts[len(concepts)-1:] {", "TestEdgarUSDerivedShapes,TestEdgarDPSCashPaidSecondPriority"),
    ("M70 (US) 1순위 충돌을 2순위로 가림", "edgar.go",
     'edgarPick(byConcept[c], accn, a, flow); reason != "concept_absent"', 'edgarPick(byConcept[c], accn, a, flow); reason == ""', "TestEdgarUSPriorityConflictNotMasked"),
    ("M71 (US) 2순위 근거 표시 누락(늘 1순위 이름)", "edgar.go",
     "r.Basis[c.field] = concept", "_ = concept; r.Basis[c.field] = c.concepts[0]", "TestEdgarUSDerivedShapes"),
    ("M72 (US 재고) 값 있음 → 결측", "edgar.go",
     'return v, edgarInventoryConcept, ""', 'return "", "", "concept_absent"', "TestEdgarUSBalanceMappingAAPL"),
    ("M73 (US 재고) 접두 개념 없음(0) → 결측", "edgar.go",
     "	case !hasPrefix:", "	case false:", "TestEdgarUSDerivedShapes"),
    ("M74 (US 재고) 세부만(결측) → 0", "edgar.go",
     'return "", "", edgarMissInventoryDetailOnly', 'return "0", edgarBasisNoInventory, ""', "TestEdgarUSDerivedShapes"),
    ("M75 (US 재고) InventoryNet 있는데 그 기말 사실 없음(결측) → 0", "edgar.go",
     'return "", "", edgarMissInventoryDetailOnly\n\t}\n\treturn "", "", reason', 'return "", "", edgarMissInventoryDetailOnly\n\t}\n\treturn "0", edgarBasisNoInventory, ""', "TestEdgarUSDerivedShapes"),
    ("M76 (US 재고) 접두 판정을 InventoryNet 하나로 좁힘", "edgar.go",
     "strings.HasPrefix(k, edgarInventoryPrefix)", "k == edgarInventoryConcept", "TestEdgarUSDerivedShapes"),
    ("M77 (US 재고) 0 의 근거 표시를 InventoryNet 으로(보고된 0 과 구분 안 됨)", "edgar.go",
     '	case !hasPrefix:\n\t\treturn "0", edgarBasisNoInventory, ""', '	case !hasPrefix:\n\t\treturn "0", edgarInventoryConcept, ""', "TestEdgarUSDerivedShapes"),
    ("M78 (SIC) 경계 >= 6000 → > 6000", "finfilter.go",
     "return ok && n >= 6000 && n <= 6999", "return ok && n > 6000 && n <= 6999", "TestFinSICFinancialBoundaries,TestFinUSQuickRatio"),
    ("M79 (SIC) 경계 <= 6999 → <= 6998", "finfilter.go",
     "return ok && n >= 6000 && n <= 6999", "return ok && n >= 6000 && n <= 6998", "TestFinSICFinancialBoundaries,TestFinUSQuickRatio"),
    ("M80 (SIC) 없음을 금융(적용 불가)으로", "finfilter.go",
     "return ok && n >= 6000 && n <= 6999", "return !ok || n >= 6000 && n <= 6999", "TestFinSICFinancialBoundaries,TestFinUSQuickRatio"),
    ("M81 (SIC) 필터 쪽 4자리 검사 삭제", "finfilter.go",
     'if len(sic) != 4 || strings.Trim(sic, "0123456789") != "" {', 'if strings.Trim(sic, "0123456789") != "" {', "TestFinUSQuickRatio"),
    ("M82 (SIC) 해석 쪽 모양 완화(3~5자리)", "edgar.go",
     "regexp.MustCompile(`^[0-9]{4}$`)", "regexp.MustCompile(`^[0-9]{3,5}$`)", "TestEdgarSubmissionsSIC"),
    ("M83 (US 당좌) 한쪽만 있음을 적용 불가로", "finfilter.go",
     "	case us && ca == nil && cl == nil:", "	case us && (ca == nil || cl == nil):", "TestFinUSQuickRatio"),
    ("M84 (US 당좌) SIC 없음의 빠진 목록 sic 누락", "finfilter.go",
     'append(quickMissing, "sic")', "quickMissing", "TestFinUSQuickRatio"),
    ("M85 (US 자본잠식) <= 0 → < 0", "finfilter.go",
     "totalEq.Sign() <= 0, FinReasonCapitalImpaired", "totalEq.Sign() < 0, FinReasonCapitalImpaired", "TestFinUSCapitalImpairment"),
    ("M86 (US 자본잠식) US 도 납입자본을 읽음(없으면 보류)", "finfilter.go",
     "	if !us { // US 는 납입자본을", "	if true { // US 는 납입자본을", "TestFinUSCapitalImpairment,TestFinUSFromAAPLSample"),
    ("M87 (US 자본잠식) US 에 KR 규칙(자본총계 < 납입자본)", "finfilter.go",
     "	case us:\n\t\tcapCheck = finCompare(FinCheckCapitalImpairment, totalEq, totalEq.Sign() <= 0, FinReasonCapitalImpaired)",
     "	case us:\n\t\tpaidIn, _ = readNonNeg(valItemPaidIn)\n\t\tcapCheck = finCompare(FinCheckCapitalImpairment, totalEq, paidIn == nil || totalEq.Cmp(paidIn) < 0, FinReasonCapitalImpaired)",
     "TestFinUSCapitalImpairment"),
    ("M88 (KR 자본잠식) KR 에 US 규칙(≤ 0)이 샘", "finfilter.go",
     "	case us:\n\t\tcapCheck", "	case us || totalEq.Sign() <= 0:\n\t\tcapCheck", "TestFinKRCapitalRuleUnchanged"),
    ("M89 (KR 당좌) KR 에 US SIC 규칙이 샘", "finfilter.go",
     "	case us && ca == nil && cl == nil:", "	case ca == nil && cl == nil:", "TestFinKRQuickRuleUnaffectedByUS"),
    ("M90 (US 당좌) US 에 KR 금융업(K) 규칙이 샘", "finfilter.go",
     "	case res.Section == finSectionFinancial && (", "	case (res.Section == finSectionFinancial || us) && (", "TestFinUSQuickRatio"),
    ("M91 (가드) US 입력의 KSIC 코드 허용", "finfilter.go",
     '	case us && in.IndustryCode != "":', "	case false:", "TestFinMarketGuards"),
    ("M92 (가드) KR 입력의 SIC 허용", "finfilter.go",
     '	case !us && in.SIC != "":', "	case false:", "TestFinMarketGuards"),
    ("M93 (가드) 모르는 시장 허용", "finfilter.go",
     '	case in.Market != "" && in.Market != MarketKR && !us:', "	case false:", "TestFinMarketGuards"),
    ("M94 (US) 결과에 SIC(업종 칸) 안 남김", "finfilter.go",
     "		res.SIC = in.SIC\n", "		_ = in.SIC\n", "TestFinUSQuickRatio,TestFinUSFromAAPLSample"),
    ("M95 (US 배당) CashPaid 를 Declared 보다 먼저", "edgar.go",
     "[]string{edgarDPSConcept, edgarDPSCashPaid}, latestFY", "[]string{edgarDPSCashPaid, edgarDPSConcept}, latestFY", "TestEdgarDPSCashPaidSecondPriority"),
    ("M96 (US 배당) 지급 기준 표시 누락", "edgar.go",
     "return dpsCashPaid(f)", "return dpsReported(f)", "TestEdgarDPSCashPaidSecondPriority"),
]


def tree_sha(d):
    h = hashlib.sha256()
    for p in sorted(d.rglob("*")):
        if p.is_file():
            h.update(str(p.relative_to(d)).encode())
            h.update(p.read_bytes())
    return h.hexdigest()


def run():
    pkg = "./" + str(COPY.relative_to(ROOT)) + "/"
    try:
        p = subprocess.run(["go", "test", "-count=1", "-timeout", "120s", pkg], cwd=ROOT, capture_output=True, text=True, timeout=300)
    except subprocess.TimeoutExpired:
        return -1, ["<harness timeout 300s>"], False, ""
    out = p.stdout + p.stderr
    fails = sorted(set(re.findall(r"^--- FAIL: (\S+)", out, re.M)))
    build = "build failed" in out
    return p.returncode, fails, build, out


def main():
    start = tree_sha(SRC)
    assert not COPY.exists()
    shutil.copytree(SRC, COPY)
    rows = []
    try:
        rc, fails, build, out = run()
        print(f"control rc={rc} fails={fails}", flush=True)
        if rc != 0:
            print(out[-3000:])
            sys.exit("control not GREEN — stop")
        for name, fname, old, new, expect in MUTANTS:
            f = COPY / fname
            orig = f.read_text()
            n = orig.count(old)
            if n != 1:
                rows.append((name, expect, "NOT_APPLIED", f"occurrences={n}"))
                print(" | ".join(rows[-1]), flush=True)
                continue
            f.write_text(orig.replace(old, new))
            try:
                rc, fails, build, out = run()
            finally:
                f.write_text(orig)
            if rc == -1:
                verdict = "TIMEOUT"
            elif "panic: test timed out" in out:
                verdict = "CAUGHT(timeout)"
            else:
                verdict = "CAUGHT" if rc != 0 and not build else ("BUILD_FAIL" if build else "SURVIVED")
            rows.append((name, expect, verdict, ",".join(fails)))
            print(" | ".join(rows[-1]), flush=True)
        rc, fails, build, out = run()
        print(f"post-control rc={rc}")
        assert rc == 0, "post-control not GREEN"
    finally:
        shutil.rmtree(COPY)
    assert tree_sha(SRC) == start, "source tree changed"
    print(f"source sha256 unchanged {start[:16]}")
    print(f"total {len(rows)} caught {sum(r[2].startswith('CAUGHT') for r in rows)}")


main()
