#!/usr/bin/env python3
# a233 W3c-B Manager 독립 변이 — 구현자 목록(w3cb_mutation)을 보지 않고 report.go diff 를 읽어 고른 변이.
# 틀은 로트 브랜치의 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G 포함)를 그대로 씀: 사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 앞뒤 · 사본 삭제.
# 실행: python3 -I <this> <로트 워크트리 루트> [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + sys.argv[2:]
ns = {"__name__": "w3cb_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3cbmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3cbmgr-mut-"
R = "report.go"
ns["M"] = [
    ("g1", R, [("(len(whole)-i)%3 == 0", "(len(whole)-i)%3 == 1")], "쉼표 자리 한 칸 밀림"),
    ("g2", R, [("\t\tif i > 0 && (len(whole)-i)%3 == 0 {\n", "\t\tif (len(whole)-i)%3 == 0 {\n")], "맨 앞 쉼표"),
    ("g3", R, [("\tif !ok || x.RatString() != v {\n", "\tif !ok {\n")], "RatString 되돌림 검사 삭제(약분 안 된 분수 · 지수 받음)"),
    ("g4", R, [("\t\tif laneB && m == MarketUS {\n", "\t\tif m == MarketUS {\n")], "레인 A 줄에서도 US 를 「KR 전용」 으로"),
    ("g5", R, [("\t\t\tif !rec.Held {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tif rec.UpsideNonPositive == \"\" {", "\t\t\tif rec.UpsideNonPositive == \"\" {")], "상승여력 목록에 신규 후보가 섞임"),
    ("g6", R, [("\t\t\tif v.Sign() > 0 {\n", "\t\t\tif v.Sign() >= 0 {\n")], "상승여력 0 을 상태 결함으로"),
    ("g7", R, [("\t\t\t\t\tif v.Cmp(logicStopCBRatioMin) < 0 {\n", "\t\t\t\t\tif v.Cmp(logicStopCBRatioMin) > 0 {\n")], "문턱 위 비율을 결함으로 · 문턱 아래를 받음"),
    ("g8", R, [("\t\t\tcase *rec.LogicStop == \"\":\n\t\t\t\tnone++\n", "\t\t\tcase *rec.LogicStop == \"\":\n\t\t\t\tunknown = append(unknown, who)\n")], "사유 없음을 판정 불가에 섞음"),
    ("g9", R, [("\t\t\t\t\tif t.Reason == reasonTargetFull {\n\t\t\t\t\t\tfull++\n\t\t\t\t\t}\n", "")], "전량 익절 건수를 안 셈"),
    ("g10", R, [("\t\t\t\tcase ReasonStopTooWide:\n\t\t\t\t\tws = append(ws, e.Account+\" \"+e.Symbol)\n", "\t\t\t\tcase ReasonStopTooWide:\n\t\t\t\t\tns = append(ns, e.Account+\" \"+e.Symbol)\n")], "stop_too_wide 를 손절선 0 이하에 섞음"),
    ("g11", R, [("\t\t\t\t\t\tif who := e.Account + \" \" + e.Symbol; !seen[who] {\n", "\t\t\t\t\t\tif who := e.Account + \" \" + e.Symbol; true {\n")], "물타기 줄에 같은 계좌 · 종목이 날마다 반복"),
    ("g12", R, [("\tline(\"%s\", reportNoAutoJudge)\n\tline(\"%s\", reportLimitSource)\n", "\tline(\"%s\", reportLimitSource)\n\tline(\"%s\", reportNoAutoJudge)\n")], "자동 판정 없음 경고가 머리 첫 줄이 아님"),
    ("g13", R, [("\" 도달 · \" + t.Qty + \"주 포지션, 절반 불가로 전량 익절\"", "\" 도달 · 1주 포지션, 절반 불가로 전량 익절\"")], "전량 익절 문장에 수량 대신 1주 고정"),
    ("g14", R, [("\treturn \"\\n  - \" + strings.Join(xs, \"\\n  - \")\n", "\treturn \" \" + strings.Join(xs, \"; \")\n")], "항목을 한 줄에 이어 붙임(review §35 되돌림)"),
    ("g15", R, [("\t\t\t\tif e.Kind == EventHeld && e.Reason == ReasonLadderExhausted {\n", "\t\t\t\tif e.Reason == ReasonLadderExhausted {\n")], "사다리 소진을 사건 종류 안 보고 셈"),
    ("g16", R, [("\t\t\t\tif len(rec.Valuation) == 0 || rec.Valuation[0].ValuationModel != ValModelPrecise || rec.Valuation[0].Status != ValStatusOK {\n", "\t\t\t\tif len(rec.Valuation) == 0 {\n")], "약식 · HOLD 보유를 못 냄으로 안 셈"),
    ("g17", R, [("\tif !r.laneBRecorded() {\n\t\tb.WriteString(\"- \" + reportNoRecord + \"\\n\")\n\t\treturn\n\t}\n\tif len(rows) == 0 {", "\tif len(rows) == 0 {")], "상승여력 절: 기록 없음을 「없음」 으로"),
]
if "--dry" in sys.argv:
    bad = 0
    for mid, f, pairs, _ in ns["M"]:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _n in pairs:
            if s.count(old) != 1:
                bad += 1; print(f"NOT_APPLIED {mid}: {s.count(old)} matches: {old[:60]!r}")
    print(f"dry: {len(ns['M'])} mutants, bad {bad}"); sys.exit(1 if bad else 0)
ns["main"]()
