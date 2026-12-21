#!/usr/bin/env python3
"""첫 실호출 뒤 상태 폴더에서 리포트에 줄이 없는 측정 항목을 셈(tasks 5.2 — review §80.6). 외부 호출 0 · 읽기만.

쓰는 법: python3 -I count.py <상태 폴더 루트>

세는 것
1. 봉(JSON 객체에 open · high · low · close 가 다 있는 것)마다: 시가 또는 종가가 [저가, 고가] 밖 · 고가 < 저가 · 저가 ≤ 0 · 숫자로 못 읽음.
   파일과 그 봉이 든 자리(JSON 경로의 앞 두 칸)별로 나눠 적음 — 분봉(fills 단계 inputs.json 의 fills)과 일봉을 섞지 않음.
2. 사유 글자 셋(cvbd_detail_incomplete · cvbd_held_unconfirmed · index_recent_gaps_over_limit)이 JSON 값(글자 · 배열 원소)으로 나온 횟수, 파일별.
   0 이면 0 이라고 적음. 글자가 키 이름이나 긴 문장 안에 들어 있는 경우도 따로 셈(값과 정확히 같은 것만 「값」).
종목 이름 · 가격은 찍지 않음(수와 파일 경로만).
"""
import json
import os
import sys
from decimal import Decimal, InvalidOperation

REASONS = ("cvbd_detail_incomplete", "cvbd_held_unconfirmed", "index_recent_gaps_over_limit")
OHLC = ("open", "high", "low", "close")


def walk(node, path, bars, exact, inside):
    if isinstance(node, dict):
        low = {str(k).lower(): v for k, v in node.items()}
        if all(k in low for k in OHLC):
            bars.append((path[:2], [low[k] for k in OHLC]))
        for k, v in node.items():
            for r in REASONS:
                if r in str(k):
                    inside[r] = inside.get(r, 0) + 1
            walk(v, path + (str(k),), bars, exact, inside)
    elif isinstance(node, list):
        for v in node:
            walk(v, path, bars, exact, inside)
    elif isinstance(node, str):
        for r in REASONS:
            if node == r:
                exact[r] = exact.get(r, 0) + 1
            elif r in node:
                inside[r] = inside.get(r, 0) + 1


def judge(vals):
    try:
        o, h, l, c = (Decimal(str(v)) for v in vals)
    except (InvalidOperation, ValueError):
        return "unreadable"
    if h < l:
        return "high_below_low"
    if l <= 0:
        return "low_not_positive"
    if not (l <= o <= h) or not (l <= c <= h):
        return "open_or_close_outside"
    return "ok"


def main():
    root = sys.argv[1]
    if not os.path.isdir(root):
        sys.exit("상태 폴더가 없음: " + root)
    files = sorted(os.path.join(d, f) for d, _, fs in os.walk(root) for f in fs if f.endswith(".json"))
    print("상태 폴더 %s — JSON 파일 %d개" % (root, len(files)))
    total, tex = {}, {r: 0 for r in REASONS}
    for p in files:
        with open(p, encoding="utf-8") as fh:
            doc = json.load(fh)
        bars, exact, inside = [], {}, {}
        walk(doc, (), bars, exact, inside)
        rel = os.path.relpath(p, root)
        by = {}
        for where, vals in bars:
            key = (rel, "/".join(where) or "(최상위)")
            by.setdefault(key, {})
            v = judge(vals)
            by[key][v] = by[key].get(v, 0) + 1
        for key in sorted(by):
            n = by[key]
            print("봉 | %s | %s | 전체 %d · 시가·종가가 고저 밖 %d · 고가<저가 %d · 저가≤0 %d · 못 읽음 %d" % (
                key[0], key[1], sum(n.values()), n.get("open_or_close_outside", 0), n.get("high_below_low", 0), n.get("low_not_positive", 0), n.get("unreadable", 0)))
            t = total.setdefault(key[1], {})
            for k, v in n.items():
                t[k] = t.get(k, 0) + v
        for r in REASONS:
            tex[r] += exact.get(r, 0)
            if exact.get(r, 0) or inside.get(r, 0):
                print("사유 | %s | %s | 값 %d · 다른 글자 안 %d" % (rel, r, exact.get(r, 0), inside.get(r, 0)))
    print("---- 합계 ----")
    for where in sorted(total):
        n = total[where]
        print("봉 합계 | %s | 전체 %d · 시가·종가가 고저 밖 %d · 고가<저가 %d · 저가≤0 %d · 못 읽음 %d" % (
            where, sum(n.values()), n.get("open_or_close_outside", 0), n.get("high_below_low", 0), n.get("low_not_positive", 0), n.get("unreadable", 0)))
    if not total:
        print("봉 합계 | 봉 0개")
    for r in REASONS:
        print("사유 합계 | %s | 값 %d" % (r, tex[r]))


if __name__ == "__main__":
    main()
