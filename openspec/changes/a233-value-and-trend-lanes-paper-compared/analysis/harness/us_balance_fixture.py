#!/usr/bin/env python3
"""a233 로트 2b US 재무 매핑(D10 53~56) 시험 fixture 생성기 — 커밋된 원문 표본만 읽고 네트워크 · 캐시는 쓰지 않음.

입력: `analysis/measurements/disclosure-samples/edgar-03.body.gz`(AAPL companyfacts 원문, 커밋본 raw-gz).
출력: `tools/a233-lane-paper-compare/testdata/disclosure/edgar-03b-companyfacts-aapl-balance.json` 하나(다른 fixture 는 건드리지 않음).

규칙 — edgar-03 발췌(disclosure_fixtures.py 5번)와 같은 항목 거름(filed >= 2025-01-01 이거나 fy 가 null), 같은 표기 보존:
  - us-gaap 개념: 기존 발췌의 일곱 + 매핑 개념(AssetsCurrent · LiabilitiesCurrent · CommonStockDividendsPerShareCashPaid ·
    StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest) + 이름이 정확히 `Inventory` 로 시작하는 개념 전부.
  - 거른 뒤 항목이 하나도 안 남은 개념은 키째 뺌 — 키만 남기면 「접두 개념 있음」(D10 55)을 원문에 없는 모양으로 만듦.
    그래서 원문에 있지만 이 fixture 에 없는 개념은 출력 목록에 「뺌(거른 뒤 0)」으로 적음.
  - 표본에 없는 모양(재고 접두 없음 · 세부만 · 유동 둘 다 없음 · 비지배 포함만 · CashPaid 만)은 이 파일을 시험 코드가
    개념 키를 지우거나 이름을 바꿔 만듦(숫자를 짓지 않음 — us_financial_test.go 의 usDerive).
실행: `python3 -I analysis/harness/us_balance_fixture.py`(worktree 안 어디서든). 다시 실행하면 바이트 같아야 함.
"""
import decimal
import gzip
import hashlib
import json
import sys
from pathlib import Path

ANALYSIS = Path(__file__).resolve().parents[1]
SRC = ANALYSIS / "measurements" / "disclosure-samples" / "edgar-03.body.gz"
OUT = ANALYSIS.parents[3] / "tools" / "a233-lane-paper-compare" / "testdata" / "disclosure" / "edgar-03b-companyfacts-aapl-balance.json"

BASE = ["RevenueFromContractWithCustomerExcludingAssessedTax", "OperatingIncomeLoss", "NetIncomeLoss",
        "StockholdersEquity", "Liabilities", "CommonStockDividendsPerShareDeclared", "EarningsPerShareBasic"]
MAPPED = ["AssetsCurrent", "LiabilitiesCurrent", "CommonStockDividendsPerShareCashPaid",
          "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest"]


def emit(v):
    """disclosure_fixtures.py 의 emit 과 같음(compact, Decimal 원문 글자)."""
    if isinstance(v, dict):
        return "{" + ",".join(json.dumps(k, ensure_ascii=False) + ":" + emit(x) for k, x in v.items()) + "}"
    if isinstance(v, list):
        return "[" + ",".join(emit(x) for x in v) + "]"
    if isinstance(v, decimal.Decimal):
        return str(v)
    return json.dumps(v, ensure_ascii=False)


def main():
    raw = gzip.decompress(SRC.read_bytes())
    meta = json.loads((SRC.parent / "edgar-03.meta.json").read_text())
    if hashlib.sha256(raw).hexdigest() != meta["body_sha256"]:
        sys.exit("edgar-03 원문 sha256 이 meta 와 다름 — 중단")
    d = json.loads(raw, parse_float=decimal.Decimal)
    if emit(d).encode() != raw:
        sys.exit("JSON 재표기가 원문과 다름 — 중단")
    ug = d["facts"]["us-gaap"]
    want = [c for c in ug if c in BASE or c in MAPPED or c.startswith("Inventory")]
    log = [f"# {OUT.name} — 원문 us-gaap 개념 {len(ug)}개 중 후보 {len(want)}개"]
    kept = {}
    for c in want:
        v = dict(ug[c])
        v["units"] = {u: [it for it in items if it["filed"] >= "2025-01-01" or it.get("fy") is None]
                      for u, items in ug[c]["units"].items()}
        n = sum(len(x) for x in v["units"].values())
        log.append(f"- us-gaap:{c} " + " · ".join(f"{u} {len(items)}/{len(ug[c]['units'][u])}" for u, items in v["units"].items())
                   + ("" if n else " → 뺌(거른 뒤 0)"))
        if n:
            kept[c] = v
    for c in MAPPED:
        if c not in ug:
            log.append(f"- us-gaap:{c} 원문에 없음")
    d["facts"]["us-gaap"] = kept
    d["facts"] = {k: d["facts"][k] for k in ("dei", "us-gaap")}
    body = emit(d).encode()
    OUT.write_bytes(body)
    log.append(f"- 출력 {len(body)} B sha256={hashlib.sha256(body).hexdigest()[:16]}")
    print("\n".join(log))


if __name__ == "__main__":
    main()
