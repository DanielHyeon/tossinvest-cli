#!/usr/bin/env python3
# a233 W3c-C 자기 변이 하네스 — W3c-B 하네스(../w3cb_mutation/mutate.py)와 같은 방식: W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀.
# 사본 tools/a233-w3cc-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G scope 안(공용 틀의 MEMCAP). 변이 목록과 사본 이름만 바꿈.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 리포트 시험은 상태 디렉터리에 직접 쓴 합성 단계 · Run 으로 계산한 시험 세계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3cc"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3cc-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3cc-mut-"

R = "report.go"
W = "report_w3cc.go"

# --- 앵커 ---
HEAD3 = "\tline(\"%s\", reportNoAutoJudge)\n\tline(\"%s\", reportLS1Revert)\n"
HEAD_SRC = "\tline(\"%s\", reportLimitSource)\n"
REV_CALL = "\tline(\"%s\", reportLS1Revert)\n"
BODY_CALL = "\tr.logicStopRecords(b)\n\tr.heldNonclean(b)\n"
HN_FILTER = "\t\t\tif !rec.Held || rec.Audit == nil || rec.Audit.Outcome != reportAuditNonClean {\n"
HN_REC = "\t\tb.WriteString(\"- \" + reportNoRecord + \"\\n\")\n\t\treturn\n\t}\n\toneLine :="
HN_NONE = "\t\trows = []string{\"없음\"}\n"
HN_EMPTY = "\t\tcase v == \"\":\n"
HN_REPL = "return label + \" 「\" + oneLine.Replace(v) + \"」\""
HN_STOP = "\t\t\t\tif stop == \"\" {\n"
AU_WARN = "\tif 5*u > n {\n"
AU_KEY = "\t\t\tk := doc{rec.Symbol, rec.Audit.FilingID}\n"
AU_UNREAD = "\t\t\t\tunread[rec.Symbol] = true\n\t\t\t\tcontinue\n"
AU_OR = "\t\t\tdocs[k] = docs[k] || rec.Audit.Outcome == reportAuditUnconfirmed\n"
AU_REC = "\tconst pre = \"감사의견(레인 B — 고유 종목·접수번호): \"\n\tif !r.laneBRecorded() {\n"
AU_ZERO = "\tif n == 0 {\n\t\tline(\"%sKR 판정 0"
AU_PCT = ".FloatString(1)\n\tline(\"%sKR 확인 불가"
ST_MIN = "const unjudgedStreakMin = 3\n"
ST_LOOP = "\tfor _, l := range r.stages(MarketKR, stageSignals) {\n\t\tfor _, rec := range l.in.LaneBRecords {\n\t\t\tif rec.LogicStop != nil {\n"
ST_BREAK = "\t\t\t\tdelete(open, rec.Symbol)\n\t\t\t\tcontinue\n"
ST_JUDGED = "\t\t\tif rec.LogicStop != nil {\n\t\t\t\t// 판정이 선 기록이 줄을 끊음"
ST_END = "\tfor sym, run := range open {\n\t\tif len(run) >= unjudgedStreakMin {\n"
ST_TAIL = "\t\ttail := run[len(run)-unjudgedStreakMin:]\n"
ST_LONG = "\t\tif len(run) > unjudgedStreakMin {\n"
ST_SEEN = "\t\t\t\tif !seen[c] {\n"
ST_WHY = "\t\twhy := \"기록 없음\"\n"
ST_WARN = "\tif len(rows) > 0 {\n\t\twarn = \" — **경고**\"\n"
ST_REC = "\tpre := fmt.Sprintf(\"논리 손절 판정 불가 연속 %d회(레인 B — 종목 · 날짜 · 사유 코드): \", unjudgedStreakMin)\n\tif !r.laneBRecorded() {\n"
ST_CLOSE = "\t\t\t\tif len(open[rec.Symbol]) >= unjudgedStreakMin {\n\t\t\t\t\tlast[rec.Symbol] = open[rec.Symbol]\n\t\t\t\t}\n"
HN_LINE = "oneLine := strings.NewReplacer(\"\\r\\n\", \" / \", \"\\n\", \" / \", \"\\r\", \" / \", \"\\v\", \" / \", \"\\f\", \" / \", \"\\u0085\", \" / \", \"\\u2028\", \" / \", \"\\u2029\", \" / \")"
AU_CASE = "\t\t\tcase reportAuditNonClean, reportAuditPass, reportAuditUnconfirmed:\n\t\t\tdefault:\n"
AU_FAIL = "r.fail(fmt.Errorf(\"a233: report: %s %s audit outcome %q is not a known outcome\", l.ref.day, rec.Symbol, rec.Audit.Outcome))"
AU_PASS = "\treportAuditPass        = \"pass\"\n"
LAD = "if e.Kind == EventHeld && e.Reason == ReasonLadderExhausted {"
X_STOP = "\t\tdefault:\n\t\t\ts += \" · 그 밖(\" + reasonText(t.Reason) + \")\"\n"
X_TP = "\t\t\treturn \"그 밖 익절(\" + reasonText(t.Reason) + \") — \" + t.Level + \" 도달\"\n"
X_QUOTE = "\t\treturn `\"\"`\n"
X_DIGIT = "\tif step == \"\" || strings.Trim(step, \"0123456789\") != \"\" {\n"
X_ONE = "\t\tif q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {\n"
X_FRAC = " 도달 · 보유 전량(\" + t.Qty + \"주) · 절반 내림 0 — 절반 불가로 전량 익절\""
LA_CALL = "\tr.laneAOtherTakeProfit(b)\n"
LA_ZERO = "\tif n == 0 {\n\t\treturn\n\t}\n\tkeys := sortedKeys(reasons)\n"
LA_TXT = "\t\tkeys[i] = reasonText(k)\n"
LA_ACC = "\t\t\tfor _, t := range l.acc.Trades[AccountA] {\n\t\t\t\tif t.Kind == TradeTakeProfit && t.Reason != \"target_half\""
LA_HALF = "t.Reason != \"target_half\" && t.Reason != reasonTargetFull {"

M = [
    # --- 1. 보유 중 비적정(D10 74 · 83) ---
    ("N1", W, [(HN_FILTER, HN_FILTER.replace("!rec.Held || ", ""))], "후보를 목록에 섞음(Held 검사 삭제)"),
    ("N2", W, [(HN_FILTER, HN_FILTER.replace("!rec.Held", "rec.Held"))], "Held 뒤집기"),
    ("N3", W, [(HN_FILTER, HN_FILTER.replace("Outcome != reportAuditNonClean", "Outcome == reportAuditNonClean"))], "Outcome 뒤집기"),
    ("N4", W, [(HN_FILTER, HN_FILTER.replace(" || rec.Audit.Outcome != reportAuditNonClean", ""))], "Outcome 검사 삭제(적정 · 확인 불가 섞임)"),
    ("N5", W, [(HN_REC, HN_REC.replace("reportNoRecord", "\"없음\""))], "기록 없음과 없음 합치기(기록 없음 → 없음)"),
    ("N6", W, [(HN_NONE, "\t\trows = []string{reportNoRecord}\n")], "기록 없음과 없음 합치기(없음 → 기록 없음)"),
    ("N7", W, [(HN_EMPTY, "\t\tcase false:\n")], "빈 값을 「기록 없음」 대신 빈 글자로"),
    # N8 은 1차에서 변이를 잘못 써 BUILD-FAIL(oneLine 미사용) — 바꾸개를 빈 것으로 바꾸는 꼴로 다시 씀.
    ("N8", W, [(HN_LINE, "oneLine := strings.NewReplacer()")], "원문 줄바꿈 그대로(목록 행이 깨짐)"),
    ("N12", W, [(HN_LINE, HN_LINE.replace(", \"\\u2028\", \" / \", \"\\u2029\", \" / \"", ""))], "U+2028 · U+2029 를 안 바꿈"),
    ("N13", W, [(HN_LINE, HN_LINE.replace(", \"\\r\", \" / \", \"\\v\"", ", \"\\v\""))], "외톨이 \\r 을 안 바꿈"),
    ("N14", W, [(HN_LINE, HN_LINE.replace("\"\\r\\n\", \" / \", ", ""))], "\\r\\n 을 두 번 바꿈( /  / )"),
    ("N9", W, [(HN_STOP, "\t\t\t\tif false {\n")], "사유 없음(\"\")을 「없음」 대신 빈 글자로"),
    ("N10", R, [(BODY_CALL, "\tr.logicStopRecords(b)\n")], "절 호출 삭제"),
    ("N11", R, [(BODY_CALL, "\tr.heldNonclean(b)\n\tr.logicStopRecords(b)\n")], "절 자리를 논리 손절 기록 앞으로"),
    # --- 2. 사전 등록 되돌림(D10 83) ---
    ("V1", R, [(REV_CALL, "")], "되돌림 줄 삭제"),
    ("V2", R, [(HEAD3 + "\tr.auditUnconfirmedLine(line)\n\tr.unjudgedStreakLine(line)\n" + HEAD_SRC,
                "\tline(\"%s\", reportNoAutoJudge)\n\tr.auditUnconfirmedLine(line)\n\tr.unjudgedStreakLine(line)\n" + HEAD_SRC + REV_CALL)],
     "되돌림 줄 자리 옮기기(출처 줄 뒤로)"),
    ("V3", R, [(HEAD3, "\tline(\"%s\", reportLS1Revert)\n\tline(\"%s\", reportNoAutoJudge)\n")], "되돌림 줄을 첫 줄로(세 신호 경고 앞)"),
    ("V4", W, [(" 그전에 표본을 더 모으자는 말로 미루지 않는다.\"", "\"")], "사람 원문 뒷문장 삭제"),
    ("V5", R, [(REV_CALL, REV_CALL + REV_CALL)], "되돌림 줄 두 번"),
    # --- 3. 확인 불가 20%(D10 73 · 92) ---
    ("A1", W, [(AU_WARN, "\tif 5*u >= n {\n")], "초과 → 이상(정확히 20% 경고)"),
    ("A2", W, [(AU_KEY, "\t\t\tk := doc{rec.Symbol, l.ref.day}\n")], "고유 묶음을 종목·일로"),
    ("A3", W, [(AU_UNREAD, "\t\t\t\tunread[rec.Symbol] = true\n\t\t\t\tdocs[doc{rec.Symbol, \"\"}] = docs[doc{rec.Symbol, \"\"}]\n\t\t\t\tcontinue\n")], "못 읽음을 분모에 섞기"),
    ("A4", W, [(AU_OR, "\t\t\tdocs[k] = rec.Audit.Outcome == reportAuditUnconfirmed\n")], "같은 문서 갈래가 다르면 마지막 날 것으로"),
    ("A9", W, [(AU_KEY, "\t\t\tk := doc{\"\", rec.Audit.FilingID}\n")], "고유 묶음에서 종목 빼기(접수번호만)"),
    ("A10", W, [(AU_KEY, "\t\t\tk := doc{rec.Symbol, \"\"}\n")], "고유 묶음에서 접수번호 빼기(종목만)"),
    ("A5", W, [(AU_REC, AU_REC.replace("if !r.laneBRecorded() {", "if false {"))], "기록 없음 대신 판정 0"),
    ("A6", W, [(AU_ZERO, AU_ZERO.replace("if n == 0 {", "if false {"))], "판정 0 을 0 으로 나눔"),
    ("A7", W, [(AU_PCT, AU_PCT.replace("FloatString(1)", "FloatString(2)"))], "비율 소수 두 자리"),
    ("A8", W, [(AU_WARN, "\tif 5*u > n+1 {\n")], "경고 문턱을 한 칸 올림(22.2% 미경고)"),
    # Manager 독립 변이 생존 넷 — 시험 보강으로 닫음(생산 코드 변경 없음)
    ("A11", W, [(AU_ZERO, AU_ZERO.replace("if n == 0 {", "if u == 0 {"))], "판정 0 갈래를 확인 불가 0 으로(0/3 이 「판정 0」)"),
    ("S17", W, [(ST_WARN, ST_WARN.replace("if len(rows) > 0 {", "if len(rows) > 1 {"))], "한 종목일 때 경고 꼬리 없음"),
    ("LA6", W, [(LA_HALF, LA_HALF.replace(" && t.Reason != reasonTargetFull", ""))], "전량 익절도 그 밖으로 셈"),
    ("LA7", W, [("\tfor _, m := range []Market{MarketKR, MarketUS} {\n\t\tfor _, l := range r.st[m] {\n\t\t\tfor _, t := range l.acc.Trades[AccountA] {",
                 "\tfor _, m := range []Market{MarketKR} {\n\t\tfor _, l := range r.st[m] {\n\t\t\tfor _, t := range l.acc.Trades[AccountA] {")], "그 밖 익절 사유를 KR 만 셈"),
    # --- 3b. 모르는 감사의견 갈래는 리포트 실패(Manager F6 판정 — D10 92 조건 2) ---
    ("F1", W, [(AU_CASE, AU_CASE.replace("reportAuditPass, ", ""))], "세 값에서 pass 빼기"),
    ("F2", W, [(AU_CASE, AU_CASE.replace("reportAuditNonClean, ", ""))], "세 값에서 nonclean 빼기"),
    ("F3", W, [(AU_CASE, AU_CASE.replace(", reportAuditUnconfirmed", ""))], "세 값에서 unconfirmed 빼기"),
    ("F4", W, [(AU_FAIL, "_ = 0")], "실패를 건너뜀(옛 동작 — 확인됨으로 셈)"),
    ("F5", W, [(AU_CASE, AU_CASE.replace("\t\t\tdefault:\n", "\t\t\tcase \"\":\n"))], "빈 값만 거절(모르는 값은 통과)"),
    ("F6", W, [(AU_FAIL, AU_FAIL.replace("l.ref.day, rec.Symbol, rec", "rec.Symbol, l.ref.day, rec"))], "오류 문구의 날짜 · 종목 뒤바꿈"),
    ("F7", W, [(AU_PASS, "\treportAuditPass        = \"passed\"\n")], "pass 글자를 판정기와 다르게"),
    # --- 4. 판정 불가 연속(D10 66 · 92) ---
    ("S1", W, [(ST_MIN, "const unjudgedStreakMin = 2\n")], "3회 → 2회"),
    ("S2", W, [(ST_MIN, "const unjudgedStreakMin = 4\n")], "3회 → 4회"),
    ("S3", W, [(ST_LOOP, "\tfor _, l := range r.stages(MarketKR, stageSignals) {\n\t\there := map[string]bool{}\n\t\tfor _, rec := range l.in.LaneBRecords {\n\t\t\there[rec.Symbol] = true\n\t\t}\n"
                         "\t\tfor sym, run := range open {\n\t\t\tif !here[sym] {\n\t\t\t\tif len(run) >= unjudgedStreakMin {\n\t\t\t\t\tlast[sym] = run\n\t\t\t\t}\n\t\t\t\tdelete(open, sym)\n\t\t\t}\n\t\t}\n"
                         "\t\tfor _, rec := range l.in.LaneBRecords {\n\t\t\tif rec.LogicStop != nil {\n")], "기록 없는 날이 줄을 끊음"),
    ("S4", W, [(ST_BREAK, "\t\t\t\tcontinue\n")], "판정이 선 날이 줄을 안 끊음"),
    ("S5", W, [(ST_JUDGED, ST_JUDGED.replace("if rec.LogicStop != nil {", "if rec.LogicStop != nil && *rec.LogicStop != \"\" {"))], "사유 없음(\"\")은 판정이 선 것으로 안 봄"),
    ("S6", W, [(ST_JUDGED, "\t\t\tif !rec.Held {\n\t\t\t\tcontinue\n\t\t\t}\n" + ST_JUDGED)], "후보 빼기(보유만)"),
    ("S7", W, [(ST_END, ST_END.replace("if len(run) >= unjudgedStreakMin {", "if len(run) >= unjudgedStreakMin && last[sym] == nil {"))], "줄이 여럿이면 가장 이른 줄"),
    ("S8", W, [(ST_TAIL, "\t\ttail := run[:unjudgedStreakMin]\n")], "가장 이른 세 날짜"),
    ("S9", W, [(ST_LONG, "\t\tif false {\n")], "(연속 d회) 삭제"),
    ("S10", W, [(ST_SEEN, "\t\t\t\tif true {\n")], "사유 코드 중복 안 지움"),
    ("S11", W, [(ST_WHY, "\t\twhy := \"\"\n")], "빈 사유를 빈 글자로"),
    ("S12", W, [(ST_WARN, ST_WARN.replace("if len(rows) > 0 {", "if false {"))], "경고 꼬리 삭제"),
    ("S14", W, [(ST_CLOSE, "")], "끊긴 줄을 버림(끝까지 열린 줄만 셈)"),
    ("S15", W, [(ST_CLOSE, ST_CLOSE.replace(">= unjudgedStreakMin", "> unjudgedStreakMin"))], "끊긴 줄 문턱 >= → >"),
    ("S16", W, [(ST_CLOSE, ST_CLOSE.replace(">= unjudgedStreakMin {", ">= unjudgedStreakMin && last[rec.Symbol] == nil {"))], "끊긴 줄이 여럿이면 가장 이른 줄"),
    ("S13", W, [(ST_REC, ST_REC.replace("if !r.laneBRecorded() {", "if false {"))], "기록 없음 대신 0종목"),
    # --- 5. g15 ---
    ("G15", R, [(LAD, "if e.Reason == ReasonLadderExhausted {")], "사다리 소진을 사건 종류 안 보고 셈"),
    # --- 6. 그 밖 사유(review §39 (d) · D10 92 조건 4) ---
    ("X1", R, [(X_STOP, "")], "모르는 손절 사유 표시 삭제"),
    ("X2", R, [(X_TP, "\t\t\treturn \"\"\n")], "모르는 익절 사유를 조용히 뺌(옛 동작)"),
    ("X3", W, [(X_QUOTE, "\t\treturn \"\"\n")], "빈 사유 따옴표 삭제"),
    ("X4", W, [(X_DIGIT, "\tif step == \"\" {\n")], "step_ 뒤 숫자 검사 삭제"),
    ("X5", W, [(X_DIGIT, "\tif strings.Trim(step, \"0123456789\") != \"\" {\n")], "step_ 뒤 빈 글자 검사 삭제"),
    ("LA1", R, [(LA_CALL, "")], "레인 A 그 밖 익절 줄 호출 삭제"),
    ("LA2", W, [(LA_ZERO, LA_ZERO.replace("if n == 0 {", "if false {"))], "0건에도 줄을 냄"),
    # LA3 은 1차에서 BUILD-FAIL(i 미사용) — 원문 그대로 넣는 꼴로 다시 씀.
    ("LA3", W, [(LA_TXT, "\t\tkeys[i] = k\n")], "빈 사유를 빈 글자로(원문 따옴표 없음)"),
    ("LA4", W, [(LA_ACC, LA_ACC.replace("Trades[AccountA]", "Trades[AccountB]"))], "레인 A 대신 B 체결"),
    ("LA5", W, [(LA_HALF, LA_HALF.replace("t.Reason != \"target_half\" && ", ""))], "target_half 도 그 밖으로 셈"),
    # --- 7. 소수 주(D10 88 · 92 조건 5) ---
    ("Q1", R, [(X_ONE, X_ONE.replace("ok && q.Cmp(big.NewRat(1, 1)) == 0", "!(ok && q.Cmp(big.NewRat(1, 1)) == 0)"))], "1주 판정 뒤집기"),
    ("Q2", R, [(X_ONE, "\t\tif true {\n")], "늘 1주 문장"),
    ("Q3", R, [(X_FRAC, " 도달 · 보유 전량(\" + t.Qty + \"주) — 절반 불가로 전량 익절\"")], "「절반 내림 0」 삭제"),
    # 1주 판정을 값 비교로(Manager — RT3, US "1.0000")
    ("Q5", R, [(X_ONE, X_ONE.replace("== 0 {", ">= 0 {"))], "값 비교를 >= 1 로"),
    ("Q6", R, [(X_ONE, X_ONE.replace("ok && q.Cmp", "!ok || q.Cmp"))], "읽기 실패를 1 로 침"),
    ("Q7", R, [(X_ONE, "\t\tif t.Qty == \"1\" {\n")], "글자 비교로 되돌림(\"1.0000\" 이 소수 주 문장)"),
    ("Q4", R, [(X_FRAC, " 도달 · \" + t.Qty + \"주 포지션, 절반 불가로 전량 익절\"")], "옛 꼴(수량 포지션)"),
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
