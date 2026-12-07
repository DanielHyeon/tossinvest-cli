#!/usr/bin/env python3
"""EDGAR companyfacts 표본에서 후보 개념이 10-K · 10-Q 접수 몇 건에 값으로 채워졌는지 셈(실호출 0 — 저장된 본문만 읽음).

사용: python3 -I edgar_concept_frequency.py <companyfacts.body.gz> [최근 창 시작일 YYYY-MM-DD]
사람 결정 D10-42(2026-12-07): 매핑 기준은 「10-K/10-Q 에서 값이 실제로 채워진 빈도」.
"""
import collections, gzip, hashlib, json, re, sys

GROUPS = {
    "total_equity": r"^(StockholdersEquity|StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest)$",
    "paid_in_capital": r"^(CommonStockValue|CommonStocksIncludingAdditionalPaidInCapital|CommonStockValueIncludingAdditionalPaidInCapital|AdditionalPaidInCapital|AdditionalPaidInCapitalCommonStock)$",
    "current_assets": r"^AssetsCurrent$",
    "inventory": r"^Inventory",
    "current_liabilities": r"^LiabilitiesCurrent$",
    "(참고) 합계 개념": r"^(Assets|Liabilities|LiabilitiesAndStockholdersEquity)$",
    "(참고) 배당": r"(CommonStockDividendsPerShare|PaymentsOfDividends)",
}

def main():
    path = sys.argv[1]
    since = sys.argv[2] if len(sys.argv) > 2 else "2021-12-07"
    raw = gzip.decompress(open(path, "rb").read())
    d = json.loads(raw)
    g = d["facts"]["us-gaap"]
    filed, form = {}, {}
    for v in g.values():
        for facts in v["units"].values():
            for f in facts:
                if f.get("form") in ("10-K", "10-Q"):
                    filed[f["accn"]], form[f["accn"]] = f["filed"], f["form"]
    recent = {a for a, fd in filed.items() if fd >= since}
    n10k = sum(1 for a in filed if form[a] == "10-K")
    print(f"source sha256={hashlib.sha256(raw).hexdigest()} bytes={len(raw)} cik={d.get('cik')}")
    print(f"us-gaap concepts={len(g)} | 10-K 접수={n10k} · 10-Q 접수={len(filed) - n10k} | 접수일 {min(filed.values())}~{max(filed.values())} | 최근 창(접수일>={since}) 접수={len(recent)}")
    for name, rx in GROUPS.items():
        print(f"== {name}")
        rows = []
        for c, v in g.items():
            if not re.search(rx, c):
                continue
            acc, last, units, latest = set(), "", set(), None
            for unit, facts in v["units"].items():
                for f in facts:
                    if f.get("form") in ("10-K", "10-Q") and f.get("val") is not None:
                        acc.add(f["accn"]); units.add(unit)
                        if (f["filed"], f["end"]) > (last, latest[0] if latest else ""):
                            last, latest = f["filed"], (f["end"], f["val"])
            if acc:
                rows.append((len(acc & recent), len(acc), c, last, ",".join(sorted(units)), latest))
        if not rows:
            print("  (값이 채워진 후보 개념 0)")
        for r in sorted(rows, reverse=True):
            print(f"  {r[2]:<62} 최근 {r[0]:>2}/{len(recent)} · 전체 {r[1]:>2}/{len(filed)} · 마지막 접수 {r[3]} · 단위 {r[4]} · 최신 값 {r[5][1]} (기말 {r[5][0]})")

if __name__ == "__main__":
    main()
