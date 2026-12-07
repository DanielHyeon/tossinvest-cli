#!/usr/bin/env python3
# a233 W3a Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 실행: python3 -I <this> <../w2c_mutation/mutate.py> <저장소 루트> [--dry] [변이 id ...]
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
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutw3a-{os.getpid()}")

LB, FF, RI = "laneb.go", "finfilter.go", "rules_input.go"
SELL = "\t\tif cand.LogicStop != nil && *cand.LogicStop != \"\" {\n\t\t\tmergeSell("

M = [
    ("a1", LB, [(SELL, "\t\tif cand.LogicStop != nil {\n\t\t\tmergeSell(")], "보유 정리가 「사유 없음」(\"\")에도 팜(값이 아니라 있음만 봄)"),
    ("a2", LB, [(SELL, "\t\tif false && cand.LogicStop != nil && *cand.LogicStop != \"\" {\n\t\t\tmergeSell(")], "보유 종목 논리 손절 정리를 안 함"),
    ("a3", LB, [("\ts, price := c.seriesAt(cand.Symbol)\n\tif price == \"\" {\n\t\tprice = laneBChart(s)", "\ts, price := c.seriesAt(cand.Symbol)\n\tif true {\n\t\tprice = laneBChart(s)")], "일봉 결측 사유를 차트 사유가 덮음"),
    ("a5", LB, [("why != \"input_missing\" {\n\t\treturn why\n\t}\n\treturn \"\"", "why != \"input_missing\" {\n\t\treturn \"\"\n\t}\n\treturn \"\"")], "레인 B 가격 선판정이 전원 통과"),
    ("b1", FF, [("\t\tpd, err := finDivision(p.IndustryCode)\n\t\tif err != nil {", "\t\tpd, err := finDivision(p.IndustryCode)\n\t\tif err != nil && !p.QueryFailed {")], "조회 실패 기업의 깨진 업종 코드 오류를 삼킴"),
    ("b3", FF, [("\tcase len(failed) > 0:", "\tcase len(failed) > 0 && !(totalEq != nil && totalEq.Sign() <= 0):")], "자본총계 ≤ 0 제외가 조회 실패 보류를 이김(갈래 순서 바꿈)"),
    ("b5", FF, [("\t\t\tfailed = append(failed, \"peer \"+p.Symbol)", "\t\t\tfailed = append(failed, p.Symbol)")], "실패 목록 항목의 모양을 바꿈"),
    ("b7", FF, [("\t\t\tfailed = append(failed, \"peer \"+p.Symbol)\n\t\t\tcontinue", "\t\t\tfailed = append(failed, \"peer \"+p.Symbol)\n\t\t\tskipped++\n\t\t\tcontinue")], "조회 실패 기업을 「값 없음」(skipped)에도 셈"),
    ("c2", RI, [("W3b 조립기.\n\tDisclosureGap string `json:\"disclosure_gap,omitempty\"`", "W3b 조립기.\n\tDisclosureGap string `json:\"disclosure_gap\"`")], "레인 B 표지가 빈 값에도 inputs.json 에 실림(바이트 변화)"),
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
