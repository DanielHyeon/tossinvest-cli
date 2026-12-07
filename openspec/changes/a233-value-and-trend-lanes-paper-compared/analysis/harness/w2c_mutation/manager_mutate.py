#!/usr/bin/env python3
# a233 W2c · S4 Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 실행: python3 -I <this> <구현자 mutate.py> <저장소 루트> [--dry] [변이 id ...]
import os, sys

HARN, ROOT = sys.argv[1], os.path.abspath(sys.argv[2])
rest = sys.argv[3:]
DRY = "--dry" in rest
rest = [a for a in rest if a != "--dry"]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
src = src.rstrip()[: -len("main()")]
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "mgr"}
exec(compile(src, HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutw2c-{os.getpid()}")

LA, DC, RP, RC, SO, AU = "assemble_lanea.go", "disclosure_cache.go", "report.go", "run_cmd.go", "supply_official.go", "opendart_audit.go"

M = [
    # --- assemble_lanea.go ---
    ("A1", LA, [("\t\t\tif m == MarketUS {\n\t\t\t\tin.Form4 = append(in.Form4, Form4Result{Symbol: cand.Symbol, Status: Form4StatusUnavailable, Reason: why})",
                 "\t\t\tif false && m == MarketUS {\n\t\t\t\tin.Form4 = append(in.Form4, Form4Result{Symbol: cand.Symbol, Status: Form4StatusUnavailable, Reason: why})")],
     "시장 전체 표 실패 갈래에서 US Form 4 기록을 안 남김"),
    ("A2", LA, [("\t\t\trec.apply(cand)\n", "")], "시장 전체 표 실패 갈래에서 후보에 표지를 안 옮김"),
    ("A3", LA, [("\t\tif discLimit(err) {\n\t\t\twhy = disclosureGapDeferred\n", "\t\tif discLimit(err) {\n\t\t\twhy = disclosureGapBackfill\n")],
     "시장 전체 표 한도를 메우기 표지로(잘못된 라벨)"),
    ("A5", LA, [("\t\t\tsl.rec.USEarnings = sl.subWhy\n", "\t\t\tsl.rec.USEarnings = \"\"\n")], "submissions 결측 종목의 실적 까닭을 비움"),
    ("A6", LA, [("Reason: sl.subWhy}", "Reason: \"\"}")], "submissions 결측 종목의 Form 4 사유를 비움"),
    ("A7", LA, [("\t\t\tin.Earnings = append(in.Earnings, sl.earn...)\n", "")], "실적 기록을 단계에 안 실음"),
    ("A8", LA, [("src = append(append(src, sl.src...), sl.f4src...)", "src = append(append(src, sl.f4src...), sl.src...)")], "출처 순서를 Form 4 먼저로(바이트 불변 깨짐)"),
    ("A9", LA, [("\tif m == MarketUS {\n\t\tr.USEarnings = why\n\t}", "\tif false && m == MarketUS {\n\t\tr.USEarnings = why\n\t}")], "통째 결측 US 기록에 실적 까닭을 안 남김"),
    ("A10", LA, [("slices.Contains(held, cands[i].Symbol) == first", "slices.Contains(held, cands[k+0*i].Symbol) == first")],
     "보유 판정을 후보 자리 대신 통과 자리 번호로(배관 — 가격 탈락 후보가 앞에 있을 때만 갈림)"),
    ("A11", LA, [("\tcase slices.Contains(missing, disclosureGapDeferred):\n\t\treturn disclosureGapDeferred\n\tcase slices.ContainsFunc(missing, discFormatMiss):",
                  "\tcase slices.ContainsFunc(missing, discFormatMiss):")], "후보 표지에서 refresh_deferred 갈래 삭제"),
    ("A13", LA, [("\t\t\tfuture, _ := fut.get() // 위에서 이미 받음(오류면 거기서 멈춤)\n", "\t\t\tvar future []string\n")], "실적 구간에 미래 거래일을 안 넘김(배관)"),
    ("A18", LA, [("\tsrc := ds.take()\n\tif err != nil {", "\tsrc := ds.take()[:0]\n\tif err != nil {")], "시장 전체 표의 출처 기록을 버림"),
    # --- disclosure_cache.go ---
    ("C1", DC, [("\t\treturn s.now().Sub(at) <= discCompanyTTL", "\t\treturn s.now().Sub(at) < discCompanyTTL")], "앞으로 도는 단계 기업개황 30일 경계(<= → <)"),
    ("C2", DC, [("\treturn got <= day && got >= ", "\treturn got < day && got >= ")], "메우기: 단계 날짜 당일 수집 기업개황을 안 읽음"),
    ("C3", DC, [("got >= d.AddDate(", "got > d.AddDate(")], "메우기: 기업개황 30일 하한 경계(>= → >)"),
    ("C5", DC, [("backfill: true, market: m}, nil", "backfill: true}, nil")], "캐시 전용 세션에 시장을 안 넘김(배관)"),
    ("C6", DC, [("wait: discWaitCtx, market: m}\n\tfor _, v := range", "wait: discWaitCtx}\n\tfor _, v := range")], "생산 세션에 시장을 안 넘김(배관)"),
    ("C7", DC, [("\tcase discReasonCallCap:\n\t\treturn true\n", "\tcase discReasonCallCap:\n\t\treturn false\n")], "상한 인자를 한도로 안 봄"),
    ("C8", DC, [("\t\treturn de.Detail == strconv.Itoa(http.StatusTooManyRequests)\n", "\t\treturn false\n")], "HTTP 429 를 한도로 안 봄"),
    ("C9", DC, [(" || de.Detail == \"dart_\"+dartStatusLimit", "")], "020 걸쇠 뒤 요청을 한도로 안 봄(반쪽)"),
    ("C10", DC, [("de.Detail == fmt.Sprintf(\"http_%d\", http.StatusTooManyRequests) || ", "")], "429 걸쇠 뒤 요청을 한도로 안 봄(반쪽)"),
    ("C11", DC, [(" || de.Detail == fmt.Sprintf(\"http_%d\", http.StatusForbidden)", "")], "403 걸쇠 뒤 Form 4 요청을 인증으로 안 봄(반쪽)"),
    ("C12", DC, [("de.Detail == strconv.Itoa(http.StatusUnauthorized) || ", "")], "Form 4 401 을 인증으로 안 봄(반쪽)"),
    ("C13", DC, [("de.Detail == fmt.Sprintf(\"http_%d\", http.StatusUnauthorized) || ", "")], "401 걸쇠 뒤 Form 4 요청을 인증으로 안 봄(반쪽)"),
    ("C14", DC, [("\t\t\twhy = discDocForm4 + \"_\" + de.Reason\n", "\t\t\twhy = discDocForm4 + \"_\" + discReasonTransport\n")], "Form 4 일시 실패 사유 라벨을 고정값으로"),
    ("C15", DC, [("\t\tdefault:\n\t\t\treturn Form4Result{}, err\n", "\t\tdefault:\n\t\t\twhy = discDocForm4 + \"_\" + discReasonTransport\n")],
     "Form 4 인증 걸쇠 · 비 discError 도 기록만(단계 씀)"),
    ("C16", DC, [("Reason: discReasonBackfill}", "Reason: discReasonSchema}")], "메우기 원문 없음을 schema 사유로(응답 형식 오류로 둔갑)"),
    ("C20", DC, [("c.dart.stopped, c.edgar.stopped = \"cache_only\", \"cache_only\"", "c.dart.stopped, c.edgar.stopped = \"cache_only\", \"\"")], "캐시 전용 세션 EDGAR 걸쇠만 삭제"),
    ("C21", DC, [("c.dart.stopped, c.edgar.stopped = \"cache_only\", \"cache_only\"", "c.dart.stopped, c.edgar.stopped = \"\", \"cache_only\"")], "캐시 전용 세션 OpenDART 걸쇠만 삭제"),
    # --- report.go ---
    ("R1", RP, [("\t\t\t\tif slices.ContainsFunc(s.Missing, discBackfillMiss) {\n\t\t\t\t\tnb++", "\t\t\t\tif slices.ContainsFunc(s.Missing, discFormatMiss) {\n\t\t\t\t\tnb++")],
     "리포트 메우기 건수를 형식 오류 판정으로 셈"),
    ("R2", RP, [("\t\t\t\tnd += len(syms)\n", "\t\t\t\tnd++\n")], "갱신 못 함 건수를 종목 수가 아니라 날 수로"),
    ("R3", RP, [("\t\t\trecorded = true\n\t\t\tvar syms []string\n", "\t\t\tvar syms []string\n")], "기록이 있어도 「기록 없음」으로 찍음"),
    ("R4", RP, [("l.ref.day+\": \"+strings.Join(syms, \" \")", "strings.Join(syms, \" \")")], "갱신 못 함 줄에서 단계 날짜 삭제"),
    ("R5", RP, [("\t\t\t\tif slices.Contains(s.Missing, disclosureGapDeferred) {\n\t\t\t\t\tsyms = append(syms, s.Symbol)",
                 "\t\t\t\tif slices.ContainsFunc(s.Missing, discBackfillMiss) {\n\t\t\t\t\tsyms = append(syms, s.Symbol)")], "갱신 못 함 종목을 메우기 판정으로 고름"),
    # --- run_cmd.go ---
    ("U1", RC, [("\tif cacheDir != \"\" {\n\t\tif in, err := insideDir(cacheDir, state); err != nil || in {",
                 "\tif !krFills && cacheDir != \"\" {\n\t\tif in, err := insideDir(cacheDir, state); err != nil || in {")], "KR 체결 회차의 캐시가 상태 디렉터리 안이어도 받음"),
    ("U2", RC, [("\t\tif !krFills {\n\t\t\terr = fmt.Errorf(\"%w (disclosure HTTP attempts %d)\"", "\t\tif true {\n\t\t\terr = fmt.Errorf(\"%w (disclosure HTTP attempts %d)\"")],
     "KR 체결 회차 실패 문구에 공시 시도 수를 붙임"),
    ("U3", RC, [("\tif !krFills {\n\t\tfmt.Fprintf(stdout, \"run: 공시 HTTP 시도", "\tif true {\n\t\tfmt.Fprintf(stdout, \"run: 공시 HTTP 시도")], "KR 체결 회차 stdout 에 공시 시도 줄을 찍음"),
    # --- supply_official.go ---
    ("S2", SO, [("\t\tif slices.Contains(r.Missing, disclosureGapDeferred) {\n\t\t\tlate = append(late, r.Symbol)",
                 "\t\tif slices.ContainsFunc(r.Missing, discBackfillMiss) {\n\t\t\tlate = append(late, r.Symbol)")], "stdout 갱신 못 함 종목을 메우기 판정으로 고름"),
    ("S3", SO, [("len(late), s.m, day, strings.Join(late, \" \")))", "len(late), s.m, day, strings.Join(late[:1], \" \")))")], "stdout 갱신 못 함 줄에 첫 종목만"),
    ("S4x", SO, [("\t\tif s.a.AuthStopped() || s.a.Transient() != \"\" {\n\t\t\treturn nil, fmt.Errorf(\"a233: %s %s future trading days",
                  "\t\tif s.a.AuthStopped() {\n\t\t\treturn nil, fmt.Errorf(\"a233: %s %s future trading days")], "미래 거래일 달력 일시 실패 갈래만 삭제(인증 갈래는 둠)"),
    ("S5", SO, [("\t\ts.ds.backfill = day != s.rec.now().In(markets[s.m].loc).Format(time.DateOnly)\n", "")], "공급자가 메우기 여부를 단계마다 안 정함"),
    # --- opendart_audit.go (S4) ---
    ("q1", AU, [("\t\t\tlo = k + 1\n", "\t\t\tlo = k\n")], "앞 창이 경계 글자 · 앞 줄 마지막 글자를 포함"),
    ("q2", AU, [("\t\t\thi = k\n", "\t\t\thi = k + 1\n")], "뒤 창이 경계 글자 · 다음 줄 첫 글자를 포함"),
    ("q3", AU, [('const dartAuditLineBreaks = "\\n\\r\\v\\f\\u0085\\u2028\\u2029"', 'const dartAuditLineBreaks = "\\n\\v\\f\\u0085\\u2028\\u2029"')], "줄 경계에서 홀로 선 CR 만 뺌"),
    ("q4", AU, [('{"부적정", "비적정", dartAuditQualifiedWord, "의견거절"}', '{"부적정", "비적정", "의견거절", dartAuditQualifiedWord}')], "기록 낱말 순서(한정 ↔ 의견거절)"),
    ("q5", AU, [("v.OpinionSentence = dartAuditSentence(*r.Opinion, word)", "v.OpinionSentence = dartAuditSentence(*r.Opinion, dartAuditQualifiedWord)")],
     "원문 문장을 걸린 낱말이 아니라 「한정」 으로 자름(배관)"),
    ("q6", AU, [("\t\tend = wEnd + k\n", "\t\tend = wEnd + k + 1\n")], "원문 문장 끝에 경계 글자를 포함"),
    ("q7", AU, [("if strings.Contains(before, n) || strings.Contains(after, n) {", "if strings.Contains(before, n) || false && strings.Contains(after, n) {")], "뒤 창 부정을 안 봄"),
    ("q8", AU, [("if strings.Contains(before, n) || strings.Contains(after, n) {", "if false && strings.Contains(before, n) || strings.Contains(after, n) {")], "앞 창 부정을 안 봄"),
    ("q11", AU, [("\tfor i := 0; i+len(w) <= len(rs); i++ {", "\tfor i := 0; i+len(w) < len(rs); i++ {")], "글 맨 끝의 낱말을 놓침"),
    ("q15", AU, [("\tfor k := i - 1; k >= lo; k-- {", "\tfor k := i - 2; k >= lo; k-- {")], "「한정」 바로 앞 경계 글자를 못 봄"),
    ("q16", AU, [("\tfor k := j; k < hi; k++ {", "\tfor k := j + 1; k < hi; k++ {")], "「한정」 바로 뒤 경계 글자를 못 봄"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

ns["main"]()
