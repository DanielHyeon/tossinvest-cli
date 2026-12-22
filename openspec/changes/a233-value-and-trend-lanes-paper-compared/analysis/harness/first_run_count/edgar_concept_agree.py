#!/usr/bin/env python3
"""캐시에 받은 EDGAR companyfacts 에서, 1순위 길과 2순위 길(design D10 164)이 「둘 다 있는」 자리의 값이 같은지 셈.
tasks 5.2 — 2순위 개념 · 부채총계 유도가 1순위와 얼마나 같은 값을 내는지(남은 위험의 크기). 외부 호출 0 · 읽기만.
값은 찍지 않음(회사 수 · 자리 수만). 회사는 CIK 로만 셈(캐시의 companyfacts 파일 전부).

쓰는 법: python3 -I edgar_concept_agree.py <공시 캐시 폴더> <날짜>

자리 = (접수번호, 시작일, 기말)이 같은 10-K · 10-Q 사실 한 쌍. 한 개념이 그 자리에 값을 둘 이상 주면(충돌) 세지 않음.
- 매출: RevenueFromContractWithCustomerExcludingAssessedTax 대 Revenues
- 지배주주 순이익: NetIncomeLoss 대 NetIncomeLossAvailableToCommonStockholdersBasic
- 부채총계: Liabilities 대 (LiabilitiesAndStockholdersEquity − 자본총계). 자본총계는 도구와 같이 StockholdersEquity 먼저, 없으면 비지배지분 포함 개념.
  유도 값이 더 크면 「유도가 큼」(부채비율이 높게 나오는 보수 방향), 더 작으면 「유도가 작음」.
다른 자리는 차이의 크기(|2순위 길 − 1순위 길| ÷ |1순위 길|)를 1% 미만 · 1 ~ 5% · 5% 이상으로 나눠 셈(비율만 — 값은 찍지 않음).
"""
import base64
import collections
import fractions
import glob
import json
import os
import sys

REV = ("RevenueFromContractWithCustomerExcludingAssessedTax", "Revenues")
INC = ("NetIncomeLoss", "NetIncomeLossAvailableToCommonStockholdersBasic")
EQ = ("StockholdersEquity", "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest")


def table(us, concept):
    """(접수번호, 시작일, 기말) → 값(Fraction). 한 자리에 값이 둘 이상이면 None."""
    out = {}
    for f in us.get(concept, {}).get("units", {}).get("USD", []):
        if f.get("form") not in ("10-K", "10-Q") or "accn" not in f or "end" not in f:
            continue
        try:
            v = fractions.Fraction(str(f["val"]))
        except (ValueError, ZeroDivisionError):
            continue
        k = (f["accn"], f.get("start"), f["end"])
        out[k] = v if out.get(k, v) == v else None
    return out


def size(first, second):
    """차이의 크기 구간 이름."""
    if first == 0:
        return "1순위 0"
    r = abs(second - first) / abs(first)
    return "1% 미만" if r < fractions.Fraction(1, 100) else "1 ~ 5%" if r < fractions.Fraction(5, 100) else "5% 이상"


def main():
    cache, day = sys.argv[1:3]
    files = sorted(glob.glob(os.path.join(cache, "edgar_companyfacts_*_d%s.json" % day)))
    tally = collections.Counter()
    firms = collections.defaultdict(set)
    for path in files:
        with open(path, encoding="utf-8") as fh:
            env = json.load(fh)
        if not env.get("body"):
            continue
        try:
            us = json.loads(base64.b64decode(env["body"]))["facts"]["us-gaap"]
        except (ValueError, KeyError, TypeError):
            tally["해석 못 한 파일"] += 1
            continue
        cik = os.path.basename(path).split("_")[2]
        for name, (a, b) in (("매출", REV), ("지배주주 순이익", INC)):
            ta, tb = table(us, a), table(us, b)
            for k in ta.keys() & tb.keys():
                if ta[k] is None or tb[k] is None:
                    continue
                key = name + (" 같음" if ta[k] == tb[k] else " 다름(%s · %s)" % ("2순위가 큼" if tb[k] > ta[k] else "2순위가 작음", size(ta[k], tb[k])))
                tally[key] += 1
                firms[key].add(cik)
        tl, lse = table(us, "Liabilities"), table(us, "LiabilitiesAndStockholdersEquity")
        e1, e2 = table(us, EQ[0]), table(us, EQ[1])
        for k in tl.keys() & lse.keys():
            eq = e1.get(k, e2.get(k)) if k in e1 else e2.get(k)
            if tl[k] is None or lse[k] is None or eq is None:
                continue
            d = lse[k] - eq
            key = "부채총계 " + ("같음" if d == tl[k] else "%s(%s)" % ("유도가 큼" if d > tl[k] else "유도가 작음", size(tl[k], d)))
            tally[key] += 1
            firms[key].add(cik)
    print("companyfacts 캐시 파일 %d개(%s)" % (len(files), day))
    for k in sorted(tally):
        print("%s | 자리 %d | 회사 %d" % (k, tally[k], len(firms[k])))


if __name__ == "__main__":
    main()
