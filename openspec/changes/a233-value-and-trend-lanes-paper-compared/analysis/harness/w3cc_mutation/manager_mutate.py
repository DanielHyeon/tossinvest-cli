#!/usr/bin/env python3
# a233 W3c-C Manager 독립 변이 — 생산 코드(report_w3cc.go · report.go 의 로트 diff)를 읽어 고름. 구현자 목록은 보지 않음.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "w3cc_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ccmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ccmgr-mut-"
W, R = "report_w3cc.go", "report.go"
KEY = "\t\t\tk := doc{rec.Symbol, rec.Audit.FilingID}\n"
ns["M"] = [
    ("c1", W, [("\tif 5*u > n {\n", "\tif 5*u >= n {\n")], "정확히 20% 에도 경고"),
    ("c2", W, [("\tif 5*u > n {\n", "\tif 4*u > n {\n")], "문턱을 25% 로"),
    ("c3", W, [("docs[k] = docs[k] || rec.Audit.Outcome == reportAuditUnconfirmed", "docs[k] = rec.Audit.Outcome == reportAuditUnconfirmed")], "같은 문서의 갈래를 마지막 날 값으로 덮음"),
    ("c4", W, [(KEY, "\t\t\tk := doc{rec.Symbol, rec.Audit.FilingID + l.ref.day}\n")], "고유 문서가 아니라 종목·일로 셈"),
    ("c5", W, [(KEY, "\t\t\tk := doc{\"\", rec.Audit.FilingID}\n")], "종목을 빼고 접수번호만으로 묶음(빈 접수번호 두 종목이 하나로)"),
    ("c6", W, [("\t\t\t\tunread[rec.Symbol] = true\n", "\t\t\t\tunread[rec.Symbol] = true\n\t\t\t\tdocs[doc{rec.Symbol, \"?\"}] = false\n")], "못 읽음을 분모에 섞음"),
    ("c7", W, [("\t\t\t\tunread[rec.Symbol] = true\n", "\t\t\t\tunread[rec.Symbol+l.ref.day] = true\n")], "못 읽음을 종목·일로 셈"),
    ("c8", W, [("big.NewRat(int64(n), 1)).FloatString(1)", "big.NewRat(int64(n), 1)).FloatString(0)")], "비율 소수 자리 0"),
    ("c9", W, [("\tif n == 0 {\n\t\tline(", "\tif u == 0 {\n\t\tline(")], "확인 불가 0 을 판정 0 으로 적음"),
    ("c10", W, [("\tif !r.laneBRecorded() {\n\t\tline(\"%sKR %s%s\", pre, reportNoRecord, laneBOnlyUS)\n\t\treturn\n\t}\n\ttype doc", "\tif false {\n\t\tline(\"%sKR %s%s\", pre, reportNoRecord, laneBOnlyUS)\n\t\treturn\n\t}\n\ttype doc")], "감사의견 줄: 기록 없음을 판정 0 으로"),
    ("s1", W, [("\t\t\t\tif len(open[rec.Symbol]) >= unjudgedStreakMin {\n", "\t\t\t\tif len(open[rec.Symbol]) > unjudgedStreakMin {\n")], "판정이 끊은 정확히 3회 줄을 버림"),
    ("s2", W, [("\t\t\t\tdelete(open, rec.Symbol)\n", "\t\t\t\t_ = open\n")], "판정이 서도 줄을 안 끊음"),
    ("s3", W, [("\t\t\tif rec.LogicStop != nil {\n\t\t\t\t// 판정이 선 기록이 줄을 끊음", "\t\t\tif rec.LogicStop != nil && *rec.LogicStop != \"\" {\n\t\t\t\t// 판정이 선 기록이 줄을 끊음")], "사유 없음(\"\")이 줄을 안 끊음(판정 불가로 셈)"),
    ("s4", W, [("\tfor sym, run := range open {\n\t\tif len(run) >= unjudgedStreakMin {\n", "\tfor sym, run := range open {\n\t\tif len(run) > unjudgedStreakMin {\n")], "열린 정확히 3회 줄을 버림"),
    ("s5", W, [("\t\ttail := run[len(run)-unjudgedStreakMin:]\n", "\t\ttail := run[:unjudgedStreakMin]\n")], "가장 최근이 아니라 가장 오래된 세 날짜"),
    ("s6", W, [("\t\tif len(run) > unjudgedStreakMin {\n", "\t\tif len(run) >= unjudgedStreakMin {\n")], "정확히 3회에도 (연속 3회) 꼬리"),
    ("s7", W, [("const unjudgedStreakMin = 3", "const unjudgedStreakMin = 2")], "문턱 2회"),
    ("s8", W, [("const unjudgedStreakMin = 3", "const unjudgedStreakMin = 4")], "문턱 4회"),
    ("s9", W, [("\t\t\t\tif !seen[c] {\n", "\t\t\t\tif true {\n")], "사유 코드 중복을 안 거름"),
    ("s10", W, [("\tif len(rows) > 0 {\n\t\twarn = \" — **경고**\"", "\tif len(rows) > 1 {\n\t\twarn = \" — **경고**\"")], "한 종목이면 경고 표시 없음"),
    ("s11", W, [("\tfor sym, run := range open {\n\t\tif len(run) >= unjudgedStreakMin {\n", "\tfor sym, run := range open {\n\t\tif len(run) >= 1 {\n")], "짧은 열린 줄이 끊긴 긴 줄을 덮음 · 1회도 줄로 침"),
    ("s12", W, [("\tif !r.laneBRecorded() {\n\t\tline(\"%sKR %s%s\", pre, reportNoRecord, laneBOnlyUS)\n\t\treturn\n\t}\n\ttype try", "\tif false {\n\t\tline(\"%sKR %s%s\", pre, reportNoRecord, laneBOnlyUS)\n\t\treturn\n\t}\n\ttype try")], "연속 줄: 기록 없음을 0종목으로"),
    ("s13", W, [("open[rec.Symbol] = append(open[rec.Symbol], try{l.ref.day, rec.Missing})", "open[rec.Symbol] = append(open[rec.Symbol], try{l.ref.day, nil})")], "사유 코드를 버림"),
    ("h1", W, [("if !rec.Held || rec.Audit == nil || rec.Audit.Outcome != reportAuditNonClean {", "if rec.Audit == nil || rec.Audit.Outcome != reportAuditNonClean {")], "후보를 보유 목록에 섞음"),
    ("h2", W, [("rec.Audit.Outcome != reportAuditNonClean {", "rec.Audit.Outcome == reportAuditUnconfirmed {")], "통과도 비적정 목록에(확인 불가만 뺌)"),
    ("h3", W, [("\t\t\tstop := \"판정 불가\"\n", "\t\t\tstop := \"없음\"\n")], "판정 불가를 사유 없음으로 적음"),
    ("h4", W, [("\t\t\t\tif stop == \"\" {\n", "\t\t\t\tif stop == \"x\" {\n")], "사유 없음을 빈 글자로 적음"),
    ("h5", W, [("\tif len(rows) == 0 {\n\t\trows = []string{\"없음\"}", "\tif len(rows) == 0 {\n\t\trows = []string{reportNoRecord}")], "대상 0 을 기록 없음으로"),
    ("h6", W, [("\tif !r.laneBRecorded() {\n\t\tb.WriteString(\"- \" + reportNoRecord + \"\\n\")\n\t\treturn\n\t}\n\toneLine", "\tif false {\n\t\tb.WriteString(\"- \" + reportNoRecord + \"\\n\")\n\t\treturn\n\t}\n\toneLine")], "절: 기록 없음을 없음으로"),
    ("h7", W, [("\"\\r\\n\", \" / \", \"\\n\", \" / \", ", "\"\\r\\n\", \" / \", ")], "원문의 \\n 을 그대로 둠(행이 깨짐)"),
    ("h8", W, [("val(\"낱말\", a.Word, true), val(\"원문\", a.Sentence, true)", "val(\"낱말\", a.Sentence, true), val(\"원문\", a.Word, true)")], "낱말 · 원문 맞바꿈"),
    ("h9", W, [("\t\tcase v == \"\":\n", "\t\tcase false:\n")], "빈 값을 기록 없음으로 안 적음"),
    ("h10", W, [("val(\"접수번호\", a.FilingID, false)", "val(\"접수번호\", rec.LogicStopFiling, false)")], "감사의견 접수번호 대신 논리 손절 근거 접수번호"),
    ("l1", W, [("t.Reason != \"target_half\" && t.Reason != reasonTargetFull {", "t.Reason != \"target_half\" {")], "전량 익절을 그 밖으로 셈"),
    ("l2", W, [("l.acc.Trades[AccountA] {\n\t\t\t\tif t.Kind == TradeTakeProfit && t.Reason != \"target_half\"", "l.acc.Trades[AccountB] {\n\t\t\t\tif t.Kind == TradeTakeProfit && t.Reason != \"target_half\"")], "레인 B 익절을 셈"),
    ("l3", W, [("\t\t\t\tif t.Kind == TradeTakeProfit && t.Reason != \"target_half\"", "\t\t\t\tif t.Reason != \"target_half\"")], "익절 아닌 체결도 그 밖 익절로"),
    ("l4", W, [("\tif n == 0 {\n\t\treturn\n\t}\n\tkeys", "\tif n < 0 {\n\t\treturn\n\t}\n\tkeys")], "0건에도 줄을 냄"),
    ("l5", W, [("\t\tkeys[i] = reasonText(k)\n", "\t\tkeys[i] = k\n")], "빈 사유가 안 보임"),
    ("l6", W, [("\tfor _, m := range []Market{MarketKR, MarketUS} {\n\t\tfor _, l := range r.st[m] {\n\t\t\tfor _, t := range l.acc.Trades[AccountA]", "\tfor _, m := range []Market{MarketKR} {\n\t\tfor _, l := range r.st[m] {\n\t\t\tfor _, t := range l.acc.Trades[AccountA]")], "US 를 안 셈"),
    ("t1", W, [("\tif s == \"\" {\n\t\treturn `\"\"`", "\tif s == \"x\" {\n\t\treturn `\"\"`")], "빈 사유에 따옴표 없음"),
    ("t2", W, [("\tif step == \"\" || strings.Trim(step, \"0123456789\") != \"\" {", "\tif step == \"\" {")], "step_x 를 분할 매도로"),
    ("t3", W, [("\tif step == \"\" || strings.Trim(step, \"0123456789\") != \"\" {", "\tif strings.Trim(step, \"0123456789\") != \"\" {")], "step_ (번호 없음)를 분할 매도로"),
    ("e1", R, [("\t\t\ts += \" · 그 밖(\" + reasonText(t.Reason) + \")\"\n", "\t\t\t_ = s\n")], "모르는 손절 사유를 조용히 뺌"),
    ("e2", R, [("\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {\n", "\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) != 0 {\n")], "1주 · 소수 주 문장 맞바꿈"),
    ("e6", R, [("\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {\n", "\t\tif t.Qty == \"1\" {\n")], "글자 비교로 되돌림(US 1.0000 이 소수 주 문장)"),
    ("e7", R, [("\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {\n", "\t\tif q, ok := new(big.Rat).SetString(t.Qty); !ok || q.Cmp(big.NewRat(1, 1)) == 0 {\n")], "읽기 실패를 1주로 침"),
    ("e8", R, [("\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {\n", "\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) >= 0 {\n")], "1 이상을 1주로 침"),
    ("e9", R, [("\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {\n", "\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) <= 0 {\n")], "1 이하(소수 주)를 1주로 침"),
    ("e3", R, [("\t\tif !ok {\n\t\t\treturn \"그 밖 익절(\"", "\t\tif !ok && t.Level == \"\" {\n\t\t\treturn \"그 밖 익절(\"")], "모르는 익절 사유를 분할 매도 꼴로"),
    ("e4", R, [("\tcase t.Kind == TradeTakeProfit:\n", "\tcase t.Kind == TradeTakeProfit || t.Kind == TradeOpenSell:\n")], "시가 매도가 그 밖 익절로 나옴"),
    ("e5", R, [("\t\tcase \"\":\n\t\tdefault:\n", "\t\tcase \"\", \"weird\":\n\t\tdefault:\n")], "특정 모르는 사유 하나를 조용히 뺌(시험이 쓰는 글자면 잡힘 — 양성 대조)"),
    ("p1", R, [("\tline(\"%s\", reportNoAutoJudge)\n\tline(\"%s\", reportLS1Revert)\n", "\tline(\"%s\", reportLS1Revert)\n\tline(\"%s\", reportNoAutoJudge)\n")], "되돌림 줄이 첫 줄"),
    ("p2", R, [("\tr.auditUnconfirmedLine(line)\n\tr.unjudgedStreakLine(line)\n\tline(\"%s\", reportLimitSource)\n", "\tline(\"%s\", reportLimitSource)\n\tr.auditUnconfirmedLine(line)\n\tr.unjudgedStreakLine(line)\n")], "두 경고 줄이 출처 줄 뒤로"),
    ("p3", R, [("\tr.logicStopRecords(b)\n\tr.heldNonclean(b)\n", "\tr.heldNonclean(b)\n\tr.logicStopRecords(b)\n")], "새 절이 논리 손절 기록 앞"),
    ("f1", W, [("\t\t\tcase reportAuditNonClean, reportAuditPass, reportAuditUnconfirmed:\n", "\t\t\tcase reportAuditNonClean, reportAuditUnconfirmed:\n")], "pass 를 모르는 갈래로 봄"),
    ("f2", W, [("\t\t\t\tr.fail(fmt.Errorf(\"a233: report: %s %s audit outcome %q is not a known outcome\", l.ref.day, rec.Symbol, rec.Audit.Outcome))\n", "\t\t\t\t_ = l\n")], "모르는 갈래를 실패시키지 않고 확인됨으로 셈"),
    ("f3", W, [("\t\t\tcase reportAuditNonClean, reportAuditPass, reportAuditUnconfirmed:\n", "\t\t\tcase reportAuditNonClean, reportAuditPass, reportAuditUnconfirmed, \"\":\n")], "빈 갈래를 받아 줌"),
    ("p4", R, [("\tr.laneAOtherTakeProfit(b)\n", "")], "그 밖 익절 줄 호출을 뺌"),
]
if DRY:
    bad = 0
    for mid, f, reps, _ in ns["M"]:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, _b in reps:
            if s.count(a) != 1:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:60]))
    print("dry: 변이", len(ns["M"]), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
