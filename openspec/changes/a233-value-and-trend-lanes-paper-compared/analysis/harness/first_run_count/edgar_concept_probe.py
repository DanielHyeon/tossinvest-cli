#!/usr/bin/env python3
"""캐시에 받은 EDGAR companyfacts 에서, 도구가 값을 못 고른 자리마다 「왜 못 골랐는가」 와 「그 자리에 다른 개념 이름의 사실이 있는가」 를 뽑음.
tasks 5.2 — review §88 의 채점 결측 14종목. 외부 호출 0 · 읽기만. 값은 찍지 않음(개념 이름 · 날짜 · 기간 일수 · 건수만).

쓰는 법: python3 -I edgar_concept_probe.py <공시 캐시 폴더> <날짜> <티커> [<티커> ...]

도구의 고르기 규칙(tools/a233-lane-paper-compare/edgar.go parseEdgarFacts · edgarPick, HEAD 583536f84 에서 옮김 — 이 스크립트는 그 사본이라 도구가 바뀌면 낡는다):
- 10-K · 10-Q 접수만, 접수번호의 기말 = 도구가 읽는 개념들의 그 접수번호 사실 중 가장 늦은 end.
- 값은 (접수번호, 기말)이 같은 사실만. 흐름 항목은 가장 이른 start 이고 기간이 분기 수 × 91일 ± 7일이어야 함.
"""
import base64
import collections
import datetime
import glob
import json
import os
import re
import sys

TOOL = [  # (항목, 개념 우선순위, 흐름인가)
    ("revenue", ["RevenueFromContractWithCustomerExcludingAssessedTax"], True),
    ("operating_income", ["OperatingIncomeLoss"], True),
    ("net_income_owners", ["NetIncomeLoss"], True),
    ("equity_owners", ["StockholdersEquity"], False),
    ("total_liabilities", ["Liabilities"], False),
    ("total_equity", ["StockholdersEquity", "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest"], False),
    ("current_assets", ["AssetsCurrent"], False),
    ("current_liabilities", ["LiabilitiesCurrent"], False),
]
EXTRA = [("InventoryNet", "USD"), ("CommonStockDividendsPerShareDeclared", "USD/shares"), ("CommonStockDividendsPerShareCashPaid", "USD/shares")]
PROBE = {  # 채점이 읽는 네 항목만 — 후보 개념을 찾는 이름 거름(넓게 잡음, 판정 아님)
    "revenue": re.compile(r"Revenue|Sales|PremiumsEarned"),
    "operating_income": re.compile(r"OperatingIncomeLoss|IncomeLossFromContinuingOperationsBefore"),
    "net_income_owners": re.compile(r"^NetIncomeLoss|^ProfitLoss$"),
    "total_liabilities": re.compile(r"^Liabilities"),
}
KINDS = {"Q1": ("Q1", 1, "10-Q"), "Q2": ("H1", 2, "10-Q"), "Q3": ("Q3", 3, "10-Q"), "FY": ("FY", 4, "10-K")}
ACCN = re.compile(r"^[0-9]{10}-[0-9]{2}-[0-9]{6}$")
VAL = re.compile(r"^-?[0-9]+(\.[0-9]+)?$")


def body(path):
    with open(path, encoding="utf-8") as f:
        env = json.load(f)
    return env.get("no_data", False), base64.b64decode(env["body"]) if env.get("body") else b""


def days(start, end):
    return (datetime.date.fromisoformat(end) - datetime.date.fromisoformat(start)).days


def pick(facts, accn, end, quarters, flow):
    hits = [f for f in facts if f["accn"] == accn and f["end"] == end and (f.get("start") is not None) == flow]
    if not hits:
        return "concept_absent", None
    if flow:
        first = min(f["start"] for f in hits)
        hits = [f for f in hits if f["start"] == first]
        d = days(first, end)
        if not quarters * 91 - 7 <= d <= quarters * 91 + 7:
            return "duration_mismatch", d
    if len({str(f["val"]) for f in hits}) > 1:
        return "value_conflict", None
    return "", None


def shape(us):
    """도구의 모양 검사에 걸리는 첫 자리(개념 · 무엇)를 돌려줌. 없으면 None."""
    for concept, unit in [(c, "USD") for _, cs, _ in TOOL for c in cs] + EXTRA:
        for i, f in enumerate(us.get(concept, {}).get("units", {}).get(unit, [])):
            if not ACCN.match(str(f.get("accn"))):
                return f"{concept} {i}번째 사실 — 접수번호 모양"
            if not VAL.match(json.dumps(f.get("val")).strip('"')):
                return f"{concept} {i}번째 사실 — 값 모양(지수 표기 등)"
            for k in ("end", "filed"):
                try:
                    datetime.date.fromisoformat(str(f.get(k)))
                except ValueError:
                    return f"{concept} {i}번째 사실 — {k} 날짜 모양"
            if f.get("start") is not None and f["start"] > f["end"]:
                return f"{concept} {i}번째 사실 — start 가 end 뒤"
    return None


def probe(cache, day, sym, cik):
    print(f"\n## {sym}")
    paths = glob.glob(os.path.join(cache, f"edgar_companyfacts_{cik:010d}_d*.json"))
    subs = glob.glob(os.path.join(cache, f"edgar_submissions_{cik:010d}_d*.json"))
    for p in subs[:1]:
        _, b = body(p)
        recent = json.loads(b).get("filings", {}).get("recent", {})
        forms = collections.Counter(recent.get("form", []))
        periodic = {k: forms[k] for k in ("10-K", "10-Q", "20-F", "40-F", "6-K", "10-K/A", "10-Q/A") if forms[k]}
        print(f"- submissions 최근 접수의 양식 수: {periodic or '정기 양식 없음'}")
    if not paths:
        print("- companyfacts 캐시 파일 없음")
        return
    no_data, b = body(paths[0])
    if no_data or not b:
        print("- companyfacts: 자료 없음 응답(no_data)")
        return
    d = json.loads(b, parse_float=str, parse_int=str)
    facts = d.get("facts", {})
    print("- 이름공간별 개념 수: " + " · ".join(f"{k} {len(v)}" for k, v in sorted(facts.items())))
    us = facts.get("us-gaap")
    if us is None:
        print("- us-gaap 없음 → 도구 사유 unmeasured_shape")
        return
    bad = shape(us)
    if bad:
        print(f"- 모양 검사에 걸림 → 도구 사유 schema: {bad}")
    by = {c: us.get(c, {}).get("units", {}).get("USD", []) for _, cs, _ in TOOL for c in cs}
    by["InventoryNet"] = us.get("InventoryNet", {}).get("units", {}).get("USD", [])
    accns, clash = {}, None
    for fs in by.values():
        for f in fs:
            if f.get("form") not in ("10-K", "10-Q"):
                continue
            head = (f.get("fy"), f.get("fp"), f["form"], f["filed"])
            a = accns.setdefault(f["accn"], {"head": head, "end": f["end"]})
            if a["head"] != head:
                clash = clash or f"{f['accn']} — {a['head']} 대 {head}"
            a["end"] = max(a["end"], f["end"])
    if clash:
        print(f"- 접수번호 머리가 사실마다 다름 → 도구 사유 schema: {clash}")
    if bad or clash:
        return
    forms_all = collections.Counter(f.get("form") for c in us.values() for fs in c.get("units", {}).values() for f in fs)
    print("- us-gaap 사실의 양식별 건수: " + " · ".join(f"{k} {n}" for k, n in forms_all.most_common(6)))
    keys = collections.defaultdict(list)
    for accn, a in accns.items():
        fy, fp, form, filed = a["head"]
        if filed > day:
            continue
        if fy is None or fp is None or fp not in KINDS or KINDS[fp][2] != form:
            # 도구가 버리는 접수(fy · fp 없음 / fp 와 양식이 잰 짝이 아님) — 최근 2년 것만 적음
            if filed >= str(int(day[:4]) - 2) + day[4:]:
                print(f"- 버린 접수: 접수일 {filed} · 양식 {form} · fy {fy} · fp {fp} · 기말 {a['end']}")
            continue
        keys[(int(fy), KINDS[fp][0])].append(accn)
    if not keys:
        print("- 채택한 10-K · 10-Q 접수 0 → 도구 사유 no_periodic_report")
        return
    top = max(k[0] for k in keys)
    order = {"Q1": 1, "H1": 2, "Q3": 3, "FY": 4}
    for (fy, kind) in sorted(keys, key=lambda k: (k[0], order[k[1]])):
        if fy < top - 1:
            continue
        if len(keys[(fy, kind)]) > 1:
            print(f"- {fy} {kind}: 접수번호 {len(keys[(fy, kind)])}개가 같은 기간을 주장 → 버림")
            continue
        accn = keys[(fy, kind)][0]
        end, q = accns[accn]["end"], order[kind]
        out = []
        for field, concepts, flow in TOOL:
            if field not in PROBE:
                continue
            why, dur = "concept_absent", None
            for c in concepts:
                why, dur = pick(by[c], accn, end, q, flow)
                if why != "concept_absent":
                    break
            if why == "":
                continue
            others = []
            for name, c in sorted(us.items()):
                if name in concepts or not PROBE[field].search(name):
                    continue
                w, dd = pick(c.get("units", {}).get("USD", []), accn, end, q, flow)
                if w == "":
                    others.append(name)
                elif w == "duration_mismatch":
                    others.append(f"{name}(기간 {dd}일)")
            note = f"기간 {dur}일(허용 {q * 91 - 7}~{q * 91 + 7})" if dur is not None else ""
            out.append(f"{field}: {why} {note} → 같은 자리의 다른 개념: {' · '.join(others) or '없음'}")
        print(f"- {fy} {kind} (기말 {end}): " + ("; ".join(out) if out else "네 항목 다 고름"))


def main():
    cache, day, syms = sys.argv[1], sys.argv[2], sys.argv[3:]
    _, b = body(os.path.join(cache, f"edgar_tickers_d{day}.json"))
    ciks = {str(v["ticker"]): int(v["cik_str"]) for v in json.loads(b).values()}
    print(f"공시 캐시 {day} — 본 종목 {len(syms)}")
    for s in syms:
        if s not in ciks:
            print(f"\n## {s}\n- 티커 표에 없음")
            continue
        probe(cache, day, s, ciks[s])


if __name__ == "__main__":
    main()
