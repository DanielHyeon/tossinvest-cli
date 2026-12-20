#!/usr/bin/env python3
"""리뷰 넷 수리 묶음 2(리포트 글자 다섯 자리 — design D10 145 (가) ~ (마))의 변이 목록.

쓰는 법: python3 -I mutate_report.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
P01 ~ P11 은 시험을 쓰기 전에 정한 목록이고 P12 ~ P14 는 구현 뒤에 더했다(앵커는 모두 구현 뒤에 적음).
첫 판(b5ba83d77)에서 P09 가 빌드 실패(「declared and not used: coded」)로 무효였다 — 변이 글자를 `if true || !coded {` 로 고쳐 P09 만 다시 돌린다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

SKEW = "\t\t\tif regimeUnjudged(g.Code) {\n\t\t\t\tn[reportRegimeUnjudged]++\n\t\t\t\tcontinue\n\t\t\t}\n"
US_CELL = "\t\t\tif m == MarketUS && reportAccounts[k] != AccountA {\n"
DEFER = "\t\t\t\t\tif slices.Contains(x.miss, disclosureGapDeferred) {\n"
FORMAT = "\t\t\t\t\t\tif discFormatMiss(why) {\n\t\t\t\t\t\t\tn++\n"
BACKFILL = "\t\t\t\t\tif slices.ContainsFunc(x.miss, discBackfillMiss) {\n"
OTHER = '\t\t\t\t\t\t\taddCode(reportAuditOtherReason+"("+c+")", rec.Symbol)\n'

T_SKEW = ["TestReview4RegimeLinesKeepUnjudgedApart"]
T_US = ["TestReview4RegimePerformanceUSLaneBCells"]
T_GAPS = ["TestReview4DisclosureGapsCountOtherRecords"]
T_AUDIT = ["TestReview4AuditUnreadNamesTheRecordedReason"]
T_CAP = ["TestReview4GapLineUsesTheAccountCap"]

r4.M = [
    # ── (가) C4 판정 불가 날을 방어와 따로
    ("P01", "tool", "report.go", SKEW, "", T_SKEW, "쏠림 줄이 판정 불가 날을 다시 방어로 셈"),
    ("P02", "tool", "report.go", "\t\t\tcase regimeUnjudged(g.Code):\n", "\t\t\tcase false && regimeUnjudged(g.Code):\n", T_SKEW, "성과 표가 판정 불가 날을 다시 방어 행에 넣음"),
    # ── (나) C9 US 의 B · B-noavg 칸
    ("P03", "tool", "report.go", US_CELL, "\t\t\tif false && m == MarketUS && reportAccounts[k] != AccountA {\n", T_US, "US 의 B · B-noavg 칸을 다시 금액으로"),
    ("P04", "tool", "report.go", US_CELL, "\t\t\tif reportAccounts[k] != AccountA {\n", T_US, "KR 의 B · B-noavg 칸까지 해당 없음으로"),
    # ── (다) C5 다른 기록 종류의 공시 결측
    ("P05", "tool", "report.go", DEFER, "\t\t\t\t\tif false && slices.Contains(x.miss, disclosureGapDeferred) {\n", T_GAPS, "갱신 못 함을 세지 않음"),
    ("P06", "tool", "report.go", FORMAT, "\t\t\t\t\t\tif true || discFormatMiss(why) {\n\t\t\t\t\t\t\tn++\n", T_GAPS, "모든 결측 사유를 형식 오류로 셈"),
    ("P07", "tool", "report.go", BACKFILL, "\t\t\t\t\tif false && slices.ContainsFunc(x.miss, discBackfillMiss) {\n", T_GAPS, "원문 없음을 세지 않음"),
    # ── (라) C6 감사의견 못 읽음의 사유
    ("P08", "tool", "report_w3cc.go", OTHER, "\t\t\t\t\t\t\t_ = c\n\t\t\t\t\t\t\taddCode(reportAuditNoCode, rec.Symbol)\n", T_AUDIT, "다른 결측 사유를 다시 「사유 기록 없음」 으로"),
    ("P09", "tool", "report_w3cc.go", "\t\t\t\t\tif !coded {\n", "\t\t\t\t\tif true || !coded {\n", T_AUDIT, "audit_ 코드가 있는 기록에도 「감사 코드 없음」 을 덧붙임"),
    # ── (마) d2-3 구멍 줄의 하향 전 상한
    ("P10", "tool", "report_r1j.go", "accountCap(AccountA, m, g))", "ratio(RegimeCap(g.Regime)))", T_CAP, "하향 전 상한을 다시 국면 이름의 상한으로"),
    ("P11", "tool", "report_w3cc.go", OTHER, OTHER + "\t\t\t\t\t\t\tdelete(unread, rec.Symbol)\n", T_AUDIT, "audit_ 코드 없는 기록을 못 읽음 수에서 뺌(경고를 좁힘)"),
    # ── 구현 뒤에 더한 것
    ("P12", "tool", "report.go", "\t\t\t\tn[reportRegimeUnjudged]++\n\t\t\t\tcontinue\n", "\t\t\t\tn[reportRegimeUnjudged]++\n", T_SKEW, "쏠림 줄이 판정 불가 날을 두 칸에 다 셈"),
    ("P13", "tool", "report.go", "\t\t\tif f.laneB && m == MarketUS {\n", "\t\t\tif false && f.laneB && m == MarketUS {\n", T_GAPS, "레인 B 결측 줄의 US 를 해당 없음 대신 셈"),
    ("P14", "tool", "report.go", "\t\t\treturn out, in.LaneBRecords != nil\n", "\t\t\treturn out, true\n", ["TestReportGoldenAndDeterministic"], "레인 B 기록이 없는 단계를 「기록 있음 · 0건」 으로 읽음"),
]

if __name__ == "__main__":
    r4.main()
