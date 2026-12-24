#!/usr/bin/env python3
"""KR 감사의견 연도(assemble_lanea.go krReport · assemble_laneb.go laneBLoad — tasks 5.2, design D10 171)의 변이 목록.

쓰는 법: python3 -I mutate_audit_year.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
Y1 ~ Y6 은 시험을 쓰기 전에 정한 목록이다(design D10 171 「변이 목록」). 앵커와 변이 글자는 구현 뒤에 적었다.
Y7 ~ Y9 는 커밋 0cef23f6d 의 적대 리뷰에서 살아남은 변이 셋(R1 · R2 · R4)이다. 시험을 더한 뒤 목록에 넣었다.
변이마다 도구 시험 전체를 돌리고(좁히지 않음), 틀의 대조군이 앞뒤로 TestA166WiringCensus 도 돌린다.
변이마다의 census 는 같은 변이를 종류만 census-pass 로 다시 실은 Y1c ~ Y9c 가 잰다 — 이 줄들은 census 가 고정한 모양이 아니므로 통과가 기대다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

LANEA, LANEB = "assemble_lanea.go", "assemble_laneb.go"
T_DAY = ["TestAuditYearFollowsSameDayAnnualReport"]
T_QUARTER = ["TestAuditYearIgnoresSameDayQuarterlyReport"]
T_NOFALL = ["TestAuditYearNeverFallsBack"]
T_SAMEYEAR = ["TestAuditYearFollowsSameDayReportOfStageYear"]

NOTE = "\t\tif reprt == dartReprtFY && krFiledOnOrBefore(r.Report.FilingID, day) {\n"
SET = "\t\t\tp.sameDayFY = max(p.sameDayFY, year)\n"
AUDIT = "\ta, noData, err := ds.dartAudit(ctx, d.corp, max(d.dpsYear, d.p.sameDayFY), day)\n"
# 새 연도 의견을 읽은 뒤 어떤 조건이면 지난해 의견으로 되돌아가는 변이의 틀(Y7 · Y8).
FALLBACK = AUDIT + "\tif d.p.sameDayFY > d.dpsYear && err == nil && !noData && %s {\n\t\ta, noData, err = ds.dartAudit(ctx, d.corp, d.dpsYear, day)\n\t}\n"
DPS = "\tr, noData, err := ds.dartDPS(ctx, corp, d.dpsYear, day)\n"

r4.M = [
    ("Y1", "tool", LANEA, SET, "", T_DAY, "당일 접수 사업보고서의 연도를 적지 않음"),
    ("Y2", "tool", LANEB, AUDIT, AUDIT.replace("max(d.dpsYear, d.p.sameDayFY)", "d.dpsYear"), T_DAY, "감사의견 호출이 적어 둔 연도를 쓰지 않음"),
    ("Y3", "tool", LANEA, NOTE, NOTE.replace("krFiledOnOrBefore(r.Report.FilingID, day)", "!noData"), T_DAY, "단계 날짜 뒤에 접수된 사업보고서의 연도도 적음(미래 정보)"),
    ("Y4", "tool", LANEA, NOTE, NOTE.replace("reprt == dartReprtFY && ", ""), T_QUARTER, "분기 · 반기보고서의 당일 접수도 적음"),
    # 배당은 loadKRStock, 주식 총수는 laneBLoad 가 묻지만 둘 다 d.dpsYear 를 읽으므로 배당 호출 앞에서 그 값을 바꾸면 둘이 함께 새 연도가 됨.
    ("Y5", "tool", LANEA, DPS, "\td.dpsYear = max(d.dpsYear, p.sameDayFY)\n" + DPS, T_DAY, "배당 · 주식 총수의 연도까지 새 연도로 바꿈"),
    ("Y6", "tool", LANEB, AUDIT, AUDIT + "\tif noData {\n\t\ta, noData, err = ds.dartAudit(ctx, d.corp, d.dpsYear, day)\n\t}\n", T_NOFALL, "새 연도의 감사의견이 없으면(013) 지난해 의견으로 되돌아감"),
    ("Y7", "tool", LANEB, AUDIT, FALLBACK % "dartAuditCurrentVerdict(a).Outcome == DartAuditUnconfirmed", T_NOFALL, "새 연도의 감사의견이 확인 불가(모르는 표기)면 지난해 의견으로 되돌아감(리뷰 R1)"),
    ("Y8", "tool", LANEB, AUDIT, FALLBACK % 'a.FilingID != "" && !krFiledOnOrBefore(a.FilingID, day)', T_NOFALL, "새 연도의 감사의견이 단계 날짜 뒤 접수면 지난해 의견으로 되돌아감(리뷰 R2)"),
    ("Y9", "tool", LANEA, NOTE, NOTE.replace("krFiledOnOrBefore(r.Report.FilingID, day)", "krFiledOnOrBefore(r.Report.FilingID, day) && fmt.Sprint(year) < day[:4]"), T_SAMEYEAR, "단계 날짜와 같은 해의 사업보고서는 연도를 적지 않음(12월이 아닌 결산 법인, 리뷰 R4)"),
]
r4.M += [(m[0] + "c", "census-pass", *m[2:5], "", m[6] + " — census") for m in r4.M]

if __name__ == "__main__":
    r4.main()
