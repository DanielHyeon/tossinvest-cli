#!/usr/bin/env python3
"""a235 실응답 표본 측정(tasks 4.1) — internal/official/testdata/a235/ 의 원문을 동결 스냅숏과 대조해 사실만 출력함.

사용(저장소 루트에서): python3 openspec/changes/a235-listed-stock-reads-are-read-only/analysis/harness/realresponse/measure.py
네트워크 0. 결측 판정은 design D1 규칙(^[0-9]+(\\.[0-9]+)?$ 이고 1~9 하나 이상)을 그대로 옮겨 셈 — Go 쪽 정본은 sharesOutstandingMissing.
"""
import collections
import gzip
import json
import re
import subprocess
from pathlib import Path

ROOT = Path(subprocess.run(["git", "-C", str(Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                          capture_output=True, text=True, check=True).stdout.strip())
DATA = ROOT / "internal" / "official" / "testdata" / "a235"
SCHEMAS = json.loads((ROOT / "docs" / "migration" / "openapi.latest.json").read_text())["components"]["schemas"]
VALUE = re.compile(r"^[0-9]+(\.[0-9]+)?$")


def missing(row):
    v = row.get("sharesOutstanding")
    return not isinstance(v, str) or not VALUE.match(v) or not re.search(r"[1-9]", v)


def shape(v):
    if v is None:
        return "null"
    if not isinstance(v, str):
        return type(v).__name__
    return re.sub(r"[1-9]", "9", v)


meta = json.loads((DATA / "meta.json").read_text())
print("== meta.json")
for m in meta:
    print(f"call {m['call']} {m['name']} attempt {m['attempt']} (call try {m['call_attempt']}) {m['method']} {m['path']} "
          f"status={m['status']} bytes={m['body_bytes']} sha256={m['sha256']} at={m['time_kst']} outcome={m['outcome']}")
print(f"total /api/ attempts recorded: {len(meta)}")

for n, name, schema, symfile in ((1, "kospi-listed", "ListedStock", None), (2, "kospi-details", "StockInfo", "kr-symbols.txt"),
                                 (3, "nasdaq-listed", "ListedStock", None), (4, "nasdaq-details", "StockInfo", "us-symbols.txt")):
    path = DATA / f"{n:02d}-{name}.body.gz"
    print(f"\n== {path.name}")
    if not path.exists():
        print("본문 없음(성공한 시도 없음)")
        continue
    env = json.loads(gzip.decompress(path.read_bytes()))
    print("envelope keys:", sorted(env))
    rows = env.get("result")
    if not isinstance(rows, list):
        print("result is not a list:", type(rows).__name__)
        continue
    props, required = set(SCHEMAS[schema]["properties"]), set(SCHEMAS[schema]["required"])
    keys = collections.Counter(k for r in rows for k in r)
    print(f"rows={len(rows)}")
    print("keys seen (count of rows):", dict(sorted(keys.items())))
    print("keys outside snapshot properties:", sorted(set(keys) - props) or "이 표본에서 0")
    absent_req = {k: len(rows) - keys.get(k, 0) for k in sorted(required) if keys.get(k, 0) < len(rows)}
    print("required keys absent in some rows:", absent_req or "이 표본에서 0")
    null_req = {k: sum(1 for r in rows if k in r and r[k] is None) for k in sorted(required)}
    print("required keys present but null:", {k: v for k, v in null_req.items() if v} or "이 표본에서 0")
    if schema == "ListedStock":
        print("securityType values:", dict(collections.Counter(r.get("securityType") for r in rows)))
        print("isCommonShare values:", dict(collections.Counter(r.get("isCommonShare") for r in rows)))
        print("first 5 symbols:", [r.get("symbol") for r in rows[:5]])
        continue
    sent = (DATA / symfile).read_text().split()
    got = [r.get("symbol") for r in rows]
    print(f"{symfile}: {len(sent)} symbols sent, {len(set(sent))} distinct")
    print("requested but absent in response:", sorted(set(sent) - set(got)) or "이 표본에서 0")
    print("in response but not requested:", sorted(set(got) - set(sent)) or "이 표본에서 0")
    print("duplicate symbols in response:", sorted(s for s, c in collections.Counter(got).items() if c > 1) or "이 표본에서 0")
    print("row order equals request order:", got == sent)
    print("row order equals sorted(symbol):", got == sorted(got), "| request order equals sorted(symbol):", sent == sorted(sent))
    print("sharesOutstanding with a decimal point:", sum(1 for r in rows if "." in str(r.get("sharesOutstanding", ""))))
    print("optional keys null count:", {k: sum(1 for r in rows if r.get(k) is None) for k in sorted(props - required)})
    print("market values:", dict(collections.Counter(r.get("market") for r in rows)))
    print("status values:", dict(collections.Counter(r.get("status") for r in rows)))
    print("currency values:", dict(collections.Counter(r.get("currency") for r in rows)))
    print("sharesOutstanding shapes (digits 1-9 → 9):", dict(collections.Counter(shape(r.get("sharesOutstanding", "<absent>")) for r in rows).most_common(12)))
    print("sharesOutstanding samples:", [r.get("sharesOutstanding", "<absent>") for r in rows[:5]])
    miss = [(r.get("symbol"), r.get("sharesOutstanding", "<absent>")) for r in rows if missing(r)]
    print(f"sharesOutstanding missing rows: {len(miss)}", miss if miss else "(이 표본에서 0)")
