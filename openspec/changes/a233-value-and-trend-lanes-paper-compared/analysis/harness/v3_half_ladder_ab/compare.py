#!/usr/bin/env python3
# a233 V3 A/B 비교: before.jsonl · after.jsonl(ab_capture.go 의 줄)에서 V3(D10 83)가 바꾸는 값을 셈 — 목표 1/2 · 60일선 절반 수량과 그중 전량(half_unavailable),
# 레인 B 분할 매도 체결 수 · 수량 합 · 7단계 뒤 남은 수량 · 사다리 소진 사건, 신규 진입 주문 수 · stop_too_wide 사건 · 진입 ATR(짝지은 호출에서 하한으로 오른 수),
# 물타기 주문 수 · averaging_blocked 사유.
# raw = 호출 단위(같은 세계를 여러 시험이 다시 돌려 같은 값이 여러 번 셈됨), uniq = (단계, 열쇠) 첫 호출만.
# 실행: python3 -I compare.py <before.jsonl> <after.jsonl>
import collections, json, sys
from fractions import Fraction as F


def load(p):
    rows = [json.loads(l) for l in open(p, encoding="utf-8")]
    seen, uniq = set(), []
    for r in rows:
        k = (r["phase"], r["key"])
        if k not in seen:
            seen.add(k)
            uniq.append(r)
    return rows, uniq


def tally(rows):
    c = collections.Counter()
    q = collections.defaultdict(F)
    left = []
    for r in rows:
        if r.get("err"):
            c["calls with error"] += 1
            continue
        for acct, ts in (r.get("trades") or {}).items():
            for t in ts:
                rs = t.get("reason") or ""
                if t["kind"] == "take_profit" and rs.startswith("target_"):
                    c["target trades"] += 1; q["target qty"] += F(t["qty"])
                    if "half_unavailable" in rs:
                        c["target trades full (half_unavailable)"] += 1
                elif t["kind"] == "take_profit" and rs.startswith("step_"):
                    c["ladder trades"] += 1; q["ladder qty"] += F(t["qty"])
                elif t["kind"] == "open_sell" and rs.startswith("ma60_break_volume"):
                    c["ma60 open_sell trades"] += 1; q["ma60 open_sell qty"] += F(t["qty"])
                    if "half_unavailable" in rs:
                        c["ma60 open_sell trades full (half_unavailable)"] += 1
                if F(t["qty"]) == 0:
                    c["ZERO-QTY trades"] += 1
        if r["phase"] == "signal":
            for o in r.get("orders") or []:
                rs = o.get("reason") or ""
                if o["side"] == "sell" and rs.startswith("ma60_break_volume"):
                    c["ma60 sell orders"] += 1; q["ma60 sell order qty"] += F(o["qty"])
                    if "half_unavailable" in rs:
                        c["ma60 sell orders full (half_unavailable)"] += 1
                if o["side"] == "sell" and F(o["qty"] or "0") == 0:
                    c["ZERO-QTY sell orders"] += 1
                if o.get("averaging_tranche"):
                    c["averaging orders"] += 1
                if o.get("new"):
                    c["new entry orders"] += 1
        for e in r.get("events") or []:
            if e.get("reason") in ("half_qty_below_unit", "ladder_exhausted", "stop_too_wide", "stop_not_positive", "atr_unavailable"):
                c[e["kind"] + " " + e["reason"]] += 1
            if e["kind"] == "averaging_blocked":
                c["averaging_blocked " + e.get("reason", "")] += 1
        if r["phase"] == "fill":
            for p in r.get("positions") or []:
                if p["sell_steps"] >= 7:
                    left.append((r["date"], p["acct"], p["sym"], p["sell_steps"], p["qty"]))
    return c, q, left


for name in ("raw", "uniq"):
    B, A = (load(p)[0 if name == "raw" else 1] for p in sys.argv[1:3])
    print(f"== {name}: calls before {len(B)} after {len(A)}")
    (cb, qb, lb), (ca, qa, la) = tally(B), tally(A)
    for k in sorted(set(cb) | set(ca)):
        print(f"   {k}: {cb[k]} → {ca[k]}")
    for k in sorted(set(qb) | set(qa)):
        print(f"   {k}: {qb[k]} ({float(qb[k]):.4f}) → {qa[k]} ({float(qa[k]):.4f}); diff {float(qa[k] - qb[k]):+.4f}")
    print(f"   positions with sell_steps >= 7 after a fill: {len(lb)} → {len(la)}; after rows (date acct sym steps qty, distinct): {sorted(set(la))[:10]}")

# 짝지은 호출(단계, 열쇠, 순번)에서 체결 · 주문이 달라진 수.
def keyed(p):
    seen, out = collections.Counter(), {}
    for l in open(p, encoding="utf-8"):
        r = json.loads(l)
        k = (r["phase"], r["key"])
        out[k + (seen[k],)] = r
        seen[k] += 1
    return out
KB, KA = keyed(sys.argv[1]), keyed(sys.argv[2])
common = set(KB) & set(KA)
dt = sum(1 for k in common if json.dumps(KB[k].get("trades"), sort_keys=True) != json.dumps(KA[k].get("trades"), sort_keys=True))
do = sum(1 for k in common if json.dumps(KB[k].get("orders"), sort_keys=True) != json.dumps(KA[k].get("orders"), sort_keys=True))
print(f"paired calls {len(common)} (only before {len(set(KB) - common)}, only after {len(set(KA) - common)}); trades differ {dt}; orders differ {do}")

# 짝지은 신호 호출(같은 전 원장 · 입력)에서 신규 진입 주문의 ATR: 같음 / 하한으로 오름 / after 에서 사라짐(상한) / 그 밖.
atr = collections.Counter()
for k in common:
    if k[0] != "signal" or KB[k].get("err") or KA[k].get("err"):
        continue
    nb = {(o["acct"], o["sym"]): o for o in KB[k].get("orders") or [] if o.get("new")}
    na = {(o["acct"], o["sym"]): o for o in KA[k].get("orders") or [] if o.get("new")}
    for ks, o in nb.items():
        if ks not in na:
            atr["new order gone in after"] += 1
        elif F(na[ks]["atr"]) == F(o["atr"]):
            atr["atr same"] += 1
        elif F(na[ks]["atr"]) > F(o["atr"]):
            atr["atr raised (floor)"] += 1
        else:
            atr["atr LOWERED (unexpected)"] += 1
    atr["new order only in after"] += sum(1 for ks in na if ks not in nb)
print("paired signal calls — new entry orders:", dict(sorted(atr.items())))
