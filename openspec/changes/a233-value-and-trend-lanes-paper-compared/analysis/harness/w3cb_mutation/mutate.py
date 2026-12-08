#!/usr/bin/env python3
# a233 W3c-B 자기 변이 하네스 — V3 하네스(../v3_mutation/mutate.py)와 같은 방식: W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀.
# 사본 tools/a233-w3cb-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · -trimpath 안 씀. 변이 목록과 사본 이름만 바꿈.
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
ns = {"__name__": "w3cb"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3cb-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3cb-mut-"

R = "report.go"
WARN_LINE = "\tline(\"%s\", reportNoAutoJudge)\n"
SRC_LINE = "\tline(\"%s\", reportLimitSource)\n"
TF_CASE = "\tcase t.Kind == TradeTakeProfit && t.Reason == reasonTargetFull:\n"
TF_RET = "\t\treturn \"목표가 전량 익절 — \" + t.Level + \" 도달 · \" + t.Qty + \"주 포지션, 절반 불가로 전량 익절\"\n"
LA_CASE = "case t.Kind == TradeTakeProfit && (t.Reason == \"target_half\" || t.Reason == reasonTargetFull):"
LA_FULL = "\t\t\t\t\t\tfull++\n"
MA60 = "if t.Kind == TradeOpenSell && t.Reason == \"ma60_break_volume:\"+TradeReasonHalfUnavailable {"
MA60_ROW = "xs = append(xs, l.ref.day+\" \"+id+\" \"+t.Symbol+\" \"+t.Qty+\"주\")"
LAD = "if e.Kind == EventHeld && e.Reason == ReasonLadderExhausted {"
WIDE = "\t\t\t\tcase ReasonStopTooWide:\n"
SNP = "\t\t\t\tcase ReasonStopNotPositive: //"
NH = "\t\t\t\tif e.Kind != EventNotHeld {\n\t\t\t\t\tcontinue\n"
KEY_EX = "\t\tcase EventAveragingExhausted:\n\t\t\treturn EventAveragingExhausted, true\n"
KEY_BL = "\t\tcase EventAveragingBlocked:\n"
DEDUP = "if who := e.Account + \" \" + e.Symbol; !seen[who] {"
LSU = "\t\t{\"logic_stop_unknown\", \"논리 손절 판정 불가(logic_stop_unknown)\"},\n"
OTHER = "\t\tknown = append(known, struct{ code, label string }{k, label})\n"
ISKNOWN = "if k, ok := key(e); ok && !isKnown[k] {"
UP_FILTER = "\t\t\tif !rec.Held {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tif rec.UpsideNonPositive == \"\" {\n"
UP_POS = "\t\t\tif v.Sign() > 0 {\n"
UP_REC = "\t\t}\n\t}\n\tif !r.laneBRecorded() {\n"
UP_ROW = "rows = append(rows, fmt.Sprintf(\"%s %s %s(%s)\", l.ref.day, rec.Symbol, pct(v), rec.UpsideNonPositive))"
LS_NIL = "\t\t\tcase rec.LogicStop == nil:\n"
LS_NONE = "\t\t\tcase *rec.LogicStop == \"\":\n"
LS_CB = "\t\t\tcase *rec.LogicStop == LogicStopConvertibleBond:\n"
LS_RATIO = "\t\t\t\tif rec.LogicStopRatio != \"\" {\n"
LS_CBROW = "cbs = append(cbs, who+\" · \"+ratio+\" · \"+filing(rec.LogicStopFiling))"
LS_REC = "(레인 B, KR — 종목 · 일)\\n\\n\")\n\tif !r.laneBRecorded() {\n"
LS_HELD = "\t\t\tif rec.Held {\n\t\t\t\twho = l.ref.day + \" \" + rec.Symbol + \" 보유\"\n"
LS_UNK = "보유 유지): %d건%s\\n\", len(unknown), subItems(unknown))"
LBR = "\t\tif l.in.LaneBRecords != nil {\n\t\t\treturn true\n"
GRP = "\t\tif i > 0 && (len(whole)-i)%3 == 0 {\n"
SIGN = "\tif strings.HasPrefix(s, \"-\") {\n\t\tsign, digits = \"-\", s[1:]\n"
FRAC = "\t\treturn sign + g.String() + \".\" + frac\n"
MONEY = "func money(m Market, x *big.Rat) string { return groupThousands(fmtSigned(x, moneyDigits[m])) }"
RAT_FAIL = "\t\tr.fail(fmt.Errorf(\"a233: report: bad %s %q\", field, v))\n"
SUB = "\treturn \"\\n  - \" + strings.Join(xs, \"\\n  - \")\n"
EXIT_ROW = "exits = append(exits, string(m)+\" \"+l.ref.day+\" \"+id+\" \"+t.Symbol+\" \"+why)"
EXIT_N = "+\" \"+why)\n\t\t\t\t\t\tn++\n"
ML_ZERO = "\t\tif n == 0 {\n\t\t\tparts = append(parts, string(m)+\" 0\")\n"
ML_NR = "\t\tif len(r.st[m]) == 0 {\n\t\t\tparts = append(parts, string(m)+\" \"+reportNoRecord)\n\t\t\tcontinue\n\t\t}\n\t\tn, names := f(m)\n"
ML_KR = "\t\tif laneB && m == MarketUS {\n"
RAT_RT = "\tif !ok || x.RatString() != v {\n"
CB_MIN = "\t\t\t\t\tif v.Cmp(logicStopCBRatioMin) < 0 {\n"
UP_UNK = "\t\t\t\tif len(rec.Valuation) == 0 || rec.Valuation[0].ValuationModel != ValModelPrecise || rec.Valuation[0].Status != ValStatusOK {\n"
UP_UNKL = "0 이하인지 모름): %d건%s\\n\", len(unknown), subItems(unknown))"
EMPTY_LBL = "\t\t\tlabel = \"그 밖 (빈 사유)\"\n"
LS_CBL = "≥ 30%%): %d건%s\\n\", len(cbs), subItems(cbs))"

M = [
    # --- 2. 머리 경고(D10 82) ---
    ("H1", R, [(WARN_LINE, "")], "머리 경고 줄 삭제"),
    ("H2", R, [("자동 판정 없음(표본 전)\"", "자동 판정 없음\"")], "경고 문구 바꿔치기"),
    ("H3", R, [(WARN_LINE + SRC_LINE, SRC_LINE + WARN_LINE)], "경고를 첫 줄이 아니라 둘째 줄로"),
    # --- 1. V3 새 사유 ---
    ("T1", R, [(TF_CASE, "\tcase false && t.Kind == TradeTakeProfit && t.Reason == reasonTargetFull:\n")], "목표 전량 익절을 체결 줄에서 뺌"),
    ("T2", R, [(TF_RET, TF_RET.replace("절반 불가로 전량 익절", "절반 익절"))], "목표 전량 사유 문장 바꿔치기"),
    ("T3", R, [(TF_RET, TF_RET.replace("t.Qty + \"주 포지션", "\"1주 포지션"))], "판 수량 대신 늘 1주"),
    ("T4", R, [(LA_CASE, "case t.Kind == TradeTakeProfit && t.Reason == \"target_half\":")], "익절 통계에서 전량 익절 뺌"),
    ("T5", R, [(LA_FULL, "")], "전량 익절 건수 안 셈"),
    ("T6", R, [("reasonTargetFull = \"target_full:\" + TradeReasonHalfUnavailable", "reasonTargetFull = \"target_full\"")], "사유 상수 꼬리 빠짐"),
    ("T7", R, [(MA60, "if t.Kind == TradeOpenSell && strings.HasPrefix(t.Reason, \"ma60_break_volume\") {")], "60일선 줄에 절반 매도(꼬리 없음) 섞음"),
    ("T8", R, [(MA60_ROW, "xs = append(xs, l.ref.day+\" \"+id+\" \"+t.Symbol)")], "60일선 줄 수량 빠짐"),
    ("T9", R, [(LAD, "if e.Kind == EventHeld {")], "사다리 줄이 모든 held 사건을 셈"),
    ("T10", R, [(LAD, "if false && e.Kind == EventHeld && e.Reason == ReasonLadderExhausted {")], "사다리 소진 안 셈"),
    ("T11", R, [(WIDE, "\t\t\t\tcase \"stop_too_wide_x\":\n")], "진입 상한 사유 안 셈"),
    ("T12", R, [(SNP, "\t\t\t\tcase ReasonStopNotPositive, ReasonStopTooWide: //"), (WIDE, "\t\t\t\tcase \"\":\n")], "진입 상한을 손절선 0 이하에 합침"),
    ("T13", R, [(NH, "\t\t\t\tif false && e.Kind != EventNotHeld {\n\t\t\t\t\tcontinue\n")], "진입 사유 줄이 물타기 금지 사건도 셈"),
    # --- 5. 물타기 묶음 ---
    ("A1", R, [(KEY_EX, "\t\tcase EventAveragingExhausted:\n\t\t\treturn e.Reason, true\n")], "3차 소진 열쇠를 사유(빈 값)로 → 소진 줄 0"),
    ("A2", R, [(KEY_BL, "\t\tcase EventAveragingBlocked, EventNotHeld:\n")], "물타기 줄이 진입 not_held 도 셈"),
    ("A3", R, [(DEDUP, "if who := e.Account + \" \" + e.Symbol; true {")], "괄호 종목 중복 제거 안 함"),
    ("A4", R, [(LSU, "\t\t{ReasonATRUnavailable, \"논리 손절 판정 불가(logic_stop_unknown)\"},\n")], "판정 불가 줄이 ATR 결측과 섞임"),
    ("A5", R, [(OTHER, "\t\t_ = label\n")], "모르는 물타기 사유를 조용히 뺌"),  # 1판은 label 미사용으로 BUILD-FAIL — `_ = label` 로 바꿈
    ("A6", R, [(ISKNOWN, "if k, ok := key(e); ok {")], "알려진 사유도 「그 밖」 에 중복"),
    ("A7", R, [("{ReasonAvgTriggerNotBelow, \"발동가 ≥ 직전 매수가(trigger_not_below_last_buy)\"}", "{ReasonAvgTriggerNotBelow, \"발동가 가드(trigger_not_below_last_buy)\"}")], "발동가 가드 문구 바꿔치기"),
    # --- 3. 상승여력 0 이하 보유 ---
    ("U1", R, [(UP_FILTER, UP_FILTER.replace("if !rec.Held {", "if false {"))], "목록에 비보유 섞음"),
    ("U2", R, [(UP_POS, "\t\t\tif v.Sign() >= 0 {\n")], "값 0 을 결함으로(0 이하에서 0 뺌)"),
    ("U3", R, [(UP_POS, "\t\t\tif false {\n")], "양수 표지 결함을 받아 줌"),
    ("U4", R, [(UP_REC, "\t\t}\n\t}\n\tif false {\n")], "기록 없음과 없음 합침"),
    ("U5", R, [(UP_ROW, "rows = append(rows, fmt.Sprintf(\"%s %s %s\", l.ref.day, rec.Symbol, pct(v)))")], "원래 값(분수) 빠짐"),
    ("U6", R, [("자동화 안 함, 사유로만 기록 · 정리 사유 아님 · 주문 없음)", "자동화 안 함)")], "기록만이라는 문구 빠짐"),
    # --- 4. 논리 손절 · 전환사채 비율 ---
    ("L1", R, [(LS_NIL, "\t\t\tcase rec.LogicStop == nil || *rec.LogicStop == \"\":\n")], "판정 불가와 사유 없음 합침"),
    ("L2", R, [(LS_NONE, "\t\t\tcase *rec.LogicStop == \"\" && false:\n")], "사유 없음을 「그 밖 사유」 로"),
    ("L3", R, [(LS_CB, "\t\t\tcase false && *rec.LogicStop == LogicStopConvertibleBond:\n")], "전환사채를 「그 밖」 에(비율 없음)"),
    ("L4", R, [(LS_RATIO, "\t\t\t\tif false {\n")], "비율 안 적음"),
    ("L5", R, [(LS_CBROW, "cbs = append(cbs, who+\" · \"+ratio)")], "접수번호 안 적음"),
    ("L6", R, [(LS_REC, LS_REC.replace("if !r.laneBRecorded()", "if false"))], "기록 없음을 0 건으로"),
    ("L7", R, [(LS_HELD, "\t\t\tif !rec.Held {\n\t\t\t\twho = l.ref.day + \" \" + rec.Symbol + \" 보유\"\n")], "보유 · 후보 뒤바뀜"),
    ("L8", R, [(LS_UNK, LS_UNK.replace("subItems(unknown)", "\"\""))], "판정 불가 종목 안 적음"),
    ("L9", R, [(LBR, "\t\tif len(l.in.LaneBRecords) >= 0 {\n\t\t\treturn true\n")], "기록 없는 단계도 기록 있음으로"),
    ("L10", R, [(RAT_FAIL, "")], "깨진 유리수를 0 으로 삼킴"),
    ("L11", R, [("\"- 판정 불가(logic_stop 없음 — 신규 매수 · 물타기 중단, 보유 유지): %d건%s\\n\"", "\"- 판정 불가: %d건%s\\n\"")], "판정 불가 문구 바꿔치기"),
    # --- 5. 천 단위 구분자 ---
    ("G1", R, [(GRP, "\t\tif i > 0 && (len(whole)-i+1)%3 == 0 {\n")], "구분자 자리 +1"),
    ("G2", R, [(GRP, "\t\tif i > 0 && (len(whole)-i-1)%3 == 0 {\n")], "구분자 자리 −1"),
    ("G3", R, [(GRP, "\t\tif (len(whole)-i)%3 == 0 {\n")], "맨 앞에도 구분자"),
    ("G4", R, [(SIGN, "\tif false {\n\t\tsign, digits = \"-\", s[1:]\n")], "음수 부호를 정수부로"),
    ("G5", R, [(FRAC, "\t\t_ = frac\n\t\treturn sign + g.String()\n")], "소수부 버림"),  # 1판은 frac 미사용으로 BUILD-FAIL — `_ = frac` 를 더함
    ("G6", R, [(MONEY, "func money(m Market, x *big.Rat) string { return fmtSigned(x, moneyDigits[m]) }")], "구분자 미적용"),
    # --- 5. 체결 줄 나눔 ---
    ("E1", R, [(SUB, "\treturn \": \" + strings.Join(xs, \"; \")\n")], "체결을 한 줄에 이어 붙임"),
    ("E2", R, [(EXIT_N, "+\" \"+why)\n")], "체결 건수 안 셈"),
    ("E3", R, [(EXIT_ROW, "exits = append(exits, l.ref.day+\" \"+id+\" \"+t.Symbol+\" \"+why)")], "체결 줄 시장 빠짐"),
    ("E4", R, [(ML_ZERO, "\t\tif false {\n\t\t\tparts = append(parts, string(m)+\" 0\")\n")], "0 건을 「0()」 으로"),
    ("E5", R, [(ML_NR, ML_NR.replace("if len(r.st[m]) == 0 {", "if false {"))], "상태 없는 시장을 0 으로"),
    # --- 적대 리뷰 수리(1 · 2 · 4 · 6 · 8) ---
    ("V1", R, [(ML_KR, "\t\tif false {\n")], "레인 B 줄이 US 를 0 으로"),
    ("V2", R, [(ML_KR, "\t\tif m == MarketUS {\n")], "60일선(레인 A) 줄도 US 를 해당 없음으로"),
    ("V3", R, [(RAT_RT, "\tif !ok {\n")], "RatString 아닌 모양(약분 안 됨 · 16진)을 받음"),
    ("V4", R, [(CB_MIN, "\t\t\t\t\tif false {\n")], "문턱 아래 전환사채 비율을 받음"),
    ("V5", R, [(UP_UNK, "\t\t\t\tif false {\n")], "상승여력 못 냄을 안 셈(없음에 섞임)"),
    ("V6", R, [(UP_UNK, "\t\t\t\tif true {\n")], "정밀식이 선 보유도 못 냄으로 셈"),
    ("V7", R, [(UP_UNKL, UP_UNKL.replace("subItems(unknown)", "\"\""))], "못 냄 종목 안 적음"),
    ("V8", R, [(EMPTY_LBL, "")], "빈 사유 라벨이 「그 밖 」"),
    ("V9", R, [(LS_CBL, LS_CBL.replace("subItems(cbs)", "\": \" + strings.Join(cbs, \"; \")"))], "전환사채 기록을 한 줄에 이어 붙임"),
    # --- 이어받은 재개(2026-12-08) gstack 리뷰 testing 지적 — 못 냄 판정의 나머지 두 절 · 문턱 경계 ---
    ("V10", R, [(UP_UNK, UP_UNK.replace(" || rec.Valuation[0].Status != ValStatusOK", ""))], "정밀식 HOLD 보유를 못 냄으로 안 셈(상태 절 삭제)"),
    ("V11", R, [(UP_UNK, UP_UNK.replace(" || rec.Valuation[0].ValuationModel != ValModelPrecise", ""))], "약식 모형 보유를 못 냄으로 안 셈(모형 절 삭제)"),
    ("V12", R, [(CB_MIN, "\t\t\t\t\tif v.Cmp(logicStopCBRatioMin) <= 0 {\n")], "문턱과 같은 전환사채 비율(30%)을 결함으로"),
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
