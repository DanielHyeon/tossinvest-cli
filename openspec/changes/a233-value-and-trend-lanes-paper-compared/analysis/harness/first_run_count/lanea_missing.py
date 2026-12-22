#!/usr/bin/env python3
"""신호 단계 하나의 레인 A 채점 기록(lane_a_scores)에서 종목별 결측 사유를 뽑음(tasks 5.2 — review §88 의 「결측 14 / 24」). 외부 호출 0 · 읽기만.

쓰는 법: python3 -I lanea_missing.py <상태 폴더 루트> <시장> <날짜>

찍는 것: 종목 · 최신 정기보고서(「연도 종류」) · 기록 결측 사유 · 항목(2·3·4·6)별 상태와 빠진 입력 이름 · 배당 근거 · 실적 구간 까닭.
가격 · 재무 값 · 점수 값은 찍지 않음(이름과 사유만).
"""
import collections
import json
import os
import sys


def main():
    root, market, day = sys.argv[1:4]
    path = os.path.join(root, "days", market, day, "signals", "inputs.json")
    with open(path, encoding="utf-8") as f:
        recs = json.load(f)["lane_a_scores"]
    scored = [r for r in recs if not r["missing"]]
    print(f"{market} {day} 레인 A 채점 기록 {len(recs)}종목 · 결측 없음 {len(scored)} · 결측 있음 {len(recs) - len(scored)}")
    inputs = collections.Counter()
    for r in recs:
        items = []
        for it in (r.get("score") or {}).get("items", []):
            if it["status"] == "missing":
                miss = it.get("missing") or []
                items.append(f"항목{it['item']} {it.get('reason', '')}({' · '.join(miss)})")
                inputs.update(f"항목{it['item']} {m}" for m in miss)
        print(" | ".join([
            r["symbol"], "최신 " + (r.get("latest") or "없음"),
            "결측 " + (" · ".join(r["missing"]) or "없음"),
            "항목 " + ("; ".join(items) or ("채점 안 함" if r.get("score") is None else "다 채점")),
            "배당 근거 " + (r.get("dps_basis") or "없음"), "실적 " + (r.get("us_earnings") or "—"),
        ]))
    print("---- 빠진 입력 이름별 종목 수 ----")
    for k, n in sorted(inputs.items()):
        print(f"{k} | {n}")


if __name__ == "__main__":
    main()
