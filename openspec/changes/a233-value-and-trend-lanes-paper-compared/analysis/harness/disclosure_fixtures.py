#!/usr/bin/env python3
"""a233 로트 2b 시험 fixture 생성기 — 공시 원문 표본에서 결정적으로 만들고 네트워크는 쓰지 않음.

입력: `analysis/measurements/disclosure-samples/*.gz`(커밋된 원문)와, corpCode zip 하나만 원문 캐시
`~/.cache/tossos-a233/disclosure-samples/raw/dart-01.body.gz`(커밋본은 JSON 발췌라 zip 구조가 없음 — 원문 sha256 을
`dart-01.meta.json` 의 body_sha256 과 대조한 뒤에만 씀).
출력: `tools/a233-lane-paper-compare/testdata/disclosure/`, 그리고 남긴 행 목록을 표준 출력으로(`> analysis/measurements/disclosure-fixtures-2026-12-07.txt`).

규칙 — 구조 · 필드 표기는 바꾸지 않음:
  - 작은 원문은 바이트 그대로 복사함.
  - 큰 JSON 은 배열 원소 · 객체 키만 골라 남기고, 남긴 값은 원문 표기 그대로 다시 씀(숫자는 Decimal 로 읽어 원문 글자 유지,
    공백 없는 compact 표기 — 원문도 compact). 객체 키 순서는 원문 순서.
  - corpCode zip 은 CORPCODE.xml 의 머리(XML 선언 · <result>)와 고른 <list> 블록을 원문 바이트 조각 그대로 잇고
    </result> 로 닫아 다시 zip 으로 묶음(멤버 이름 · 압축 방식 원문과 같음, 시각은 고정).
실행: `python3 -I analysis/harness/disclosure_fixtures.py`(worktree 안 어디서든 — 경로는 이 파일 위치에서 유도).
"""
import decimal
import gzip
import hashlib
import io
import json
import re
import shutil
import sys
import zipfile
from pathlib import Path

ANALYSIS = Path(__file__).resolve().parents[1]
SAMPLES = ANALYSIS / "measurements" / "disclosure-samples"
ROOT = ANALYSIS.parents[3]  # worktree 루트(openspec/changes/<id>/analysis 의 세 단계 위)
OUT = ROOT / "tools" / "a233-lane-paper-compare" / "testdata" / "disclosure"
RAW_ZIP = Path.home() / ".cache" / "tossos-a233" / "disclosure-samples" / "raw" / "dart-01.body.gz"


def sample(name):
    return gzip.decompress((SAMPLES / name).read_bytes())


def emit(v):
    """compact JSON — Decimal 은 원문 글자 그대로(str), 문자열은 ensure_ascii=False(원문에 \\u · \\/ 이스케이프 0 확인)."""
    if isinstance(v, dict):
        return "{" + ",".join(json.dumps(k, ensure_ascii=False) + ":" + emit(x) for k, x in v.items()) + "}"
    if isinstance(v, list):
        return "[" + ",".join(emit(x) for x in v) + "]"
    if isinstance(v, decimal.Decimal):
        return str(v)
    return json.dumps(v, ensure_ascii=False)


def load(raw):
    """원문 전체를 다시 쓰면 바이트가 같아야 함 — 다르면 표기가 바뀐다는 뜻이라 중단."""
    d = json.loads(raw, parse_float=decimal.Decimal)
    if emit(d).encode() != raw:
        sys.exit("JSON 재표기가 원문과 다름 — 표기 보존 실패, 중단")
    return d


def write(name, data, log):
    (OUT / name).write_bytes(data)
    log.append(f"- {name}: {len(data)} B sha256={hashlib.sha256(data).hexdigest()[:16]}")


def pick_parallel(recent, idx):
    """submissions filings.recent 의 병렬 배열에서 같은 위치만 남김(키 순서 원문 그대로)."""
    return {k: [v[i] for i in idx] for k, v in recent.items()}


def main():
    if OUT.exists():
        shutil.rmtree(OUT)
    OUT.mkdir(parents=True)
    log = ["# a233 로트 2b fixture 목록 (disclosure_fixtures.py 출력 — 다시 실행하면 바이트 같아야 함)", ""]

    # 1) 원문 그대로 복사하는 것
    for src, dst in [
        ("dart-00-invalid-key.body.gz", "dart-00-invalid-key.xml"),
        ("dart-02.body.gz", "dart-02-company-kb.json"),
        ("dart-03.body.gz", "dart-03-fnltt-samsung-2025-11011.json"),
        ("dart-04.body.gz", "dart-04-fnltt-samsung-2026-11014.json"),
        ("dart-05.body.gz", "dart-05-fnltt-kb-2025-11011.json"),
        ("dart-06.body.gz", "dart-06-alot-samsung-2025.json"),
        ("dart-07.body.gz", "dart-07-stocktotqy-samsung-2025.json"),
        ("dart-08.body.gz", "dart-08-list-b-page1.json"),
        ("dart-09.body.gz", "dart-09-fnltt-samsung-2026-11013.json"),
        ("dart-10.body.gz", "dart-10-fnltt-samsung-2026-11012.json"),
        ("dart-11.body.gz", "dart-11-fnltt-kb-2026-11013.json"),
        ("dart-12.body.gz", "dart-12-fnltt-kb-2026-11012.json"),
        ("dart-13.body.gz", "dart-13-audit-samsung-2025-11011.json"),  # 감사의견 표본(design D10 67)
        ("dart-14.body.gz", "dart-14-audit-taeyoung-2023-11011.json"),
        ("dart-15.body.gz", "dart-15-audit-samsung-2026-11012.json"),
        ("dart-16.body.gz", "dart-16-cvbd-lnf-20251207-20261207.json"),  # CB 발행결정 표본(design D10 69)
        ("dart-17.body.gz", "dart-17-cvbd-samsung-20251207-20261207.json"),
        ("edgar-04.body.gz", "edgar-04-form4-aapl.xml"),
        ("edgar-06.body.gz", "edgar-06-form4-jpm.xml"),
    ]:
        write(dst, sample(src), log)
        log.append(f"  원문 그대로({src})")

    # 2) corpCode zip — 첫 3행 + 005930 · 105560 행(커밋된 발췌와 같은 행), 원문 바이트 조각
    meta = json.loads((SAMPLES / "dart-01.meta.json").read_text())
    raw = gzip.decompress(RAW_ZIP.read_bytes())
    if hashlib.sha256(raw).hexdigest() != meta["body_sha256"]:
        sys.exit("dart-01 원문 캐시 sha256 이 meta 와 다름 — 중단")
    xml = zipfile.ZipFile(io.BytesIO(raw)).read("CORPCODE.xml")
    blocks = [m for m in re.finditer(rb"    <list>\n.*?</list>\n", xml, re.S)]
    head = xml[: blocks[0].start()]
    keep = blocks[:3] + [b for b in blocks if re.search(rb"<stock_code>(005930|105560)</stock_code>", b.group())]
    body = head + b"".join(b.group() for b in keep) + b"</result>"
    zinfo = zipfile.ZipInfo("CORPCODE.xml", date_time=(2026, 12, 7, 0, 0, 0))
    zinfo.compress_type = zipfile.ZIP_DEFLATED
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w") as zf:
        zf.writestr(zinfo, body)
    write("dart-01-corpcode-excerpt.zip", buf.getvalue(), log)
    log.append(f"  CORPCODE.xml <list> {len(blocks)}개 중 {len(keep)}개: 문서 순서 첫 3 + stock_code 005930 · 105560")

    # 3) company_tickers.json — 키 "0"~"2" + ticker JPM 행
    d = load(sample("edgar-01.body.gz"))
    keys = [k for k in d if k in ("0", "1", "2") or d[k]["ticker"] == "JPM"]
    write("edgar-01-tickers-excerpt.json", emit({k: d[k] for k in keys}).encode(), log)
    log.append(f"  키 {len(d)}개 중 {keys}")

    # 4) submissions — recent 에서 form 4 첫 5행 + 8-K · 10-Q · 10-K 전부(같은 위치를 모든 병렬 배열에서), files 는 그대로
    for src, dst in [("edgar-02.body.gz", "edgar-02-submissions-aapl-excerpt.json"),
                     ("edgar-05.body.gz", "edgar-05-submissions-jpm-excerpt.json")]:
        d = load(sample(src))
        r = d["filings"]["recent"]
        f4 = [i for i, f in enumerate(r["form"]) if f == "4"][:5]
        other = [i for i, f in enumerate(r["form"]) if f in ("8-K", "10-Q", "10-K")]
        idx = sorted(set(f4 + other))
        d["filings"]["recent"] = pick_parallel(r, idx)
        write(dst, emit(d).encode(), log)
        log.append(f"  recent {len(r['form'])}행 중 {len(idx)}행(form 4 첫 5 + 8-K · 10-Q · 10-K 전부), 위치 {idx[:8]}…")

    # 5) companyfacts AAPL — dei 그대로, us-gaap 은 도구가 읽는 개념 + 안 읽는 개념 하나(EarningsPerShareBasic),
    #    항목은 filed >= 2025-01-01 이거나 fy 가 null 인 것(8-K 모양)만
    d = load(sample("edgar-03.body.gz"))
    concepts = ["RevenueFromContractWithCustomerExcludingAssessedTax", "OperatingIncomeLoss", "NetIncomeLoss",
                "StockholdersEquity", "Liabilities", "CommonStockDividendsPerShareDeclared", "EarningsPerShareBasic"]
    ug = d["facts"]["us-gaap"]
    kept = {}
    for c in [c for c in ug if c in concepts]:
        v = dict(ug[c])
        v["units"] = {u: [it for it in items if it["filed"] >= "2025-01-01" or it.get("fy") is None]
                      for u, items in ug[c]["units"].items()}
        kept[c] = v
        log.append(f"  us-gaap:{c} " + " · ".join(f"{u} {len(items)}/{len(ug[c]['units'][u])}" for u, items in v["units"].items()))
    d["facts"]["us-gaap"] = kept
    d["facts"] = {k: d["facts"][k] for k in ("dei", "us-gaap")}  # ffd 뺌(도구가 안 읽음)
    write("edgar-03-companyfacts-aapl-excerpt.json", emit(d).encode(), log)

    print("\n".join(log))


if __name__ == "__main__":
    main()
