#!/usr/bin/env python3
# a233 W3a 자기 변이 하네스 — W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀(W2d 하네스와 같은 방식):
# 사본 tools/a233-w3a-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제. 변이 목록과 사본 이름만 바꿈.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 코드로 만든 입력 · 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3a"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3a-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3a-mut-"

LB, FF = "laneb.go", "finfilter.go"
GAPIF = "\tif cand.DisclosureGap != \"\" && cand.MarketCap != nil && (cand.Sector == nil || cand.Upside == nil || cand.FilterPass == nil || cand.LogicStop == nil) {"
NA = "Status: FinStatusNotApplicable, Reason: FinReasonPeersBelowMin, Missing: debtMissing}"
EQ = "\tcase totalEq != nil && totalEq.Sign() <= 0:\n\t\tindCheck = FinCheck{Check: FinCheckDebtIndustry, Status: FinStatusExclude"

M = [
    # --- (c) 판정 순서: 가격 먼저 ---
    ("O01", LB, [("\tif price != \"\" {\n\t\treturn price\n\t}\n\treturn disc", "\tif disc != \"\" {\n\t\treturn disc\n\t}\n\treturn price")],
     "순서를 되돌림(공시 사유 먼저) → 가격 사유 우선 · 선판정 동치 · 부가 필드 시험"),
    ("O02", LB, [("\tdisc := laneBDisclosure(cand, sig)\n\tif price != \"\" {\n\t\treturn price\n\t}\n\treturn disc",
                  "\tif price != \"\" {\n\t\treturn price\n\t}\n\treturn laneBDisclosure(cand, sig)")],
     "가격 탈락이면 공시 검사를 건너뜀(부가 필드 비움) → 부가 필드 보존 시험"),
    ("O03", LB, [("\tif price != \"\" {\n\t\treturn price\n\t}\n\treturn disc", "\tif price != \"\" && disc != \"input_missing\" {\n\t\treturn price\n\t}\n\treturn disc")],
     "공시 결측(input_missing)이 가격 사유를 이김(절반만 옮김) → 사람 조건 ① 시험"),
    ("O04", LB, [("\tif price != \"\" {\n\t\treturn price\n\t}\n\treturn disc", "\tif price != \"\" && (cand.DisclosureGap == \"\" || disc != cand.DisclosureGap) {\n\t\treturn price\n\t}\n\treturn disc")],
     "공시 결측 표지가 가격 사유를 이김 → 표지 변형 행(가격 사유 우선)"),
    ("O05", LB, [("\tif price == \"\" {\n\t\tprice = laneBChart(s)\n\t}\n", "\t_ = s\n")],
     "차트 조건을 판정에서 뺌(s 미사용 BUILD-FAIL 을 피하려 `_ = s`) → 차트 사유 행"),
    ("O06", LB, [("\tif why := laneBCheck(c, CandidateB{Symbol: sym}, &CandidateSignal{}); why != \"input_missing\" {",
                  "\tif why := laneBCheck(c, CandidateB{Symbol: sym}, &CandidateSignal{}); why != \"\" {")],
     "선판정이 input_missing 을 탈락으로 봄(전원 탈락) → 선판정 동치 시험"),
    ("O07", LB, [("\tif why := laneBCheck(c, CandidateB{Symbol: sym}, &CandidateSignal{}); why != \"input_missing\" {",
                  "\tif why := laneBCheck(c, CandidateB{Symbol: sym, DisclosureGap: disclosureGapDeferred, MarketCap: new(string)}, &CandidateSignal{}); why != disclosureGapDeferred {")],
     "선판정이 판정 함수와 다른 입력으로 부름(표지 갈래) — 동치가 유지되는지(생존이면 성격 기록)"),
    # --- (c) 공시 결측 표지 갈래 ---
    ("G01", LB, [(GAPIF, GAPIF.replace("\tif cand.", "\tif false && cand.", 1))], "표지 갈래 삭제 → 표지 사유 시험"),
    ("G02", LB, [(GAPIF, GAPIF.replace(" && cand.MarketCap != nil", "", 1))], "시가총액 nil 에도 표지 → 시가총액 nil 행"),
    ("G03", LB, [(GAPIF, "\tif cand.DisclosureGap != \"\" && cand.MarketCap != nil {")], "공시 필드가 다 있어도 표지 → 전부 있음 행"),
    ("G04", LB, [(GAPIF, GAPIF.replace("cand.Sector == nil || ", "", 1))], "업종 nil 을 표지에서 뺌 → sector nil 행"),
    ("G05", LB, [(GAPIF, GAPIF.replace("cand.Upside == nil || ", "", 1))], "상승여력 nil 을 표지에서 뺌 → upside nil 행"),
    ("G06", LB, [(GAPIF, GAPIF.replace("cand.FilterPass == nil || ", "", 1))], "필터 nil 을 표지에서 뺌 → filter nil 행"),
    ("G07", LB, [(GAPIF, GAPIF.replace(" || cand.LogicStop == nil", "", 1))], "논리 손절 nil 을 표지에서 뺌 → logic stop nil 행"),
    ("G08", LB, [("\t\treturn cand.DisclosureGap\n\t}\n\tif cand.Sector == nil", "\t\treturn \"input_missing\"\n\t}\n\tif cand.Sector == nil")], "표지 대신 input_missing → 표지 사유 시험"),
    ("S01", "state.go", [("\tfor _, c := range in.Day.CandidatesB {", "\tfor _, c := range in.Day.CandidatesB[:0] {")], "레인 B 표지 입력 검사 삭제 → 입력 검사 시험"),
    ("S02", "state.go", [("\t\tif c.DisclosureGap != \"\" && !slices.Contains(disclosureGapReasons, c.DisclosureGap) {\n\t\t\treturn fmt.Errorf(\"a233: %s %s %s lane B",
                          "\t\tif c.DisclosureGap != \"\" && !strings.HasPrefix(c.DisclosureGap, \"r\") {\n\t\t\treturn fmt.Errorf(\"a233: %s %s %s lane B")],
     "허용 목록 대신 느슨한 판정 → 거절 행(backfill_no_original 은 허용, input_missing · x 는 거절)"),
    # --- 보유 종목 쪽(생산 편집 없음 — 시험이 이빨이 있는지) ---
    ("H01", LB, [("closeD.Cmp(mustRat(p.LastLegPrice)) >= 0 && pass[p.Symbol] {", "closeD.Cmp(mustRat(p.LastLegPrice)) >= 0 {")], "레그가 pass 를 안 봄 → 가격 탈락 보유 종목 레그 0 행"),
    # --- (b) 부채비율 업종 평균 5개 미만 · 조회 실패 ---
    ("F01", FF, [(NA, NA.replace("FinStatusNotApplicable", "FinStatusHold", 1))], "5개 미만을 보류로(옛 동작) → 적용 불가 시험"),
    ("F02", FF, [("\tcase count < finPeerMin:", "\tcase count <= finPeerMin:")], "경계 5 를 적용 불가로 → peers 5 행"),
    ("F03", FF, [("\tcase count < finPeerMin:", "\tcase count < finPeerMin-1:")], "경계 4 를 평균 비교로 → peers 4 행"),
    ("F04", FF, [(NA, NA.replace(", Missing: debtMissing", "", 1))], "적용 불가에서 빠진 항목 목록을 버림 → 목록 행"),
    ("F05", FF, [(NA, NA.replace("Reason: FinReasonPeersBelowMin", "Reason: FinReasonInputMissing", 1))], "적용 불가 사유 바꿈 → 사유 단언"),
    ("F06", FF, [("\tcase len(failed) > 0:", "\tcase false && len(failed) > 0:")], "조회 실패 갈래 삭제(남은 기업만으로 평균) → 5+1 실패 행"),
    ("F07", FF, [("\tcase len(failed) > 0:", "\tcase len(failed) > 0 && count >= finPeerMin:")], "5개 미만이 실패를 이김 → 4+1 실패 행"),
    ("F08", FF, [("\t\tif p.QueryFailed && (pd == div || pd == \"\") {", "\t\tif p.QueryFailed {")], "다른 중분류 실패도 보류 → 다른 중분류 행"),
    ("F09", FF, [("\t\tif p.QueryFailed && (pd == div || pd == \"\") {", "\t\tif p.QueryFailed && pd == div {")], "업종 모르는 실패 기업을 무시 → 업종 모름 행"),
    ("F10", FF, [("\t\t\tfailed = append(failed, \"peer \"+p.Symbol)\n\t\t\tcontinue", "\t\t\tcontinue")], "실패 기업을 조용히 건너뜀 → 실패 행"),
    ("F11", FF, [("finHold(FinCheckDebtIndustry, FinReasonPeerQueryFailed, failed)", "finHold(FinCheckDebtIndustry, FinReasonPeerQueryFailed, nil)")], "실패 기업 목록을 버림 → Missing 단언"),
    ("F12", FF, [("finHold(FinCheckDebtIndustry, FinReasonPeerQueryFailed, failed)", "finHold(FinCheckDebtIndustry, FinReasonInputMissing, failed)")], "실패 사유를 input_missing 으로 → 사유 단언"),
    ("F13", FF, [("\t\tif p.QueryFailed && (pd == div || pd == \"\") {\n\t\t\tfailed = append(failed, \"peer \"+p.Symbol)\n\t\t\tcontinue\n\t\t}\n", "")],
     "실패 표지를 전혀 안 읽음(값 nil 이라 skipped 로 셈) → 실패 행 · skipped 수"),
    # --- Manager 처분 A2: 업종 평균 switch 의 자기 자본총계 ≤ 0 제외 갈래(N/A 보다 먼저) ---
    ("F14", FF, [(EQ, "\tcase false:\n\t\tindCheck = FinCheck{Check: FinCheckDebtIndustry, Status: FinStatusExclude")],
     "자본총계 ≤ 0 제외 갈래 삭제(N/A 가 무한대 비율을 통과시킴) → 표본 4 + 자본총계 0 행(도매는 종목 전체 통과)"),
    ("F15", FF, [(EQ, EQ.replace("<= 0", "< 0", 1))],
     "경계 0 을 뺌(음수만 제외) → 자본총계 0 행"),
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
