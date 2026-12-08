#!/usr/bin/env python3
# a233 V2 A/B 비교: before.jsonl · after.jsonl(ab_capture.go 의 줄)을 (단계, 열쇠, 열쇠 안 순번)으로 짝지어
# 새 진입 주문(생김 · 사라짐 · 값 바뀜)과 손절 · 익절 체결(생김 · 사라짐 · 가격 바뀜)을 셈. 사유는 after 기록(사건 · 진입 ATR)에서 읽음.
# 실행: python3 -I compare.py <before.jsonl> <after.jsonl>
import collections, json, sys


def load(p):
    seen, out = collections.Counter(), {}
    for line in open(p, encoding="utf-8"):
        r = json.loads(line)
        k = (r["phase"], r["key"])
        out[k + (seen[k],)] = r
        seen[k] += 1
    return out


B, A = load(sys.argv[1]), load(sys.argv[2])
print(f"calls: before {len(B)} after {len(A)}; by phase before {dict(collections.Counter(k[0] for k in B))} after {dict(collections.Counter(k[0] for k in A))}")
common = sorted(set(B) & set(A))
onlyB, onlyA = set(B) - set(A), set(A) - set(B)
print(f"paired calls {len(common)}; only before {len(onlyB)}; only after {len(onlyA)}")

# 오류 분류(짝지은 호출): after 만 오류 = 기준 시험의 손으로 만든 원장 · 주문에 진입 기록이 없어 새 CheckRecords · openPosition 이 거절한 것.
def errcls(e):
    if e is None:
        return None
    for pat, name in [("bad entry_price", "position_without_entry_record"), ("bad stop_price", "position_without_entry_record"),
                      ("entry_atr", "position_without_entry_record"), ("new position buy needs atr", "new_order_without_atr"),
                      ("without a usable entry atr", "new_order_without_atr"), ("stop line at or below zero", "fill_stop_not_positive")]:
        if pat in e:
            return name
    return "other:" + e[:80]

errs = collections.Counter()
for k in common:
    eb, ea = B[k].get("err"), A[k].get("err")
    if eb or ea:
        errs[(k[0], errcls(eb), errcls(ea))] += 1
print("errors on paired calls (phase, before, after): count")
for x, n in sorted(errs.items(), key=str):
    print("   ", x, n)
ok = [k for k in common if not B[k].get("err") and not A[k].get("err")]
print(f"paired calls without error on either side: {len(ok)} (signal {sum(1 for k in ok if k[0]=='signal')}, fill {sum(1 for k in ok if k[0]=='fill')})")

# 새 진입 주문(신호 단계)
def orders(r):
    return {(o["acct"], o["sym"]): o for o in (r.get("new_orders") or [])}

oc = collections.Counter()
rows = []
for k in ok:
    if k[0] != "signal":
        continue
    ob, oa = orders(B[k]), orders(A[k])
    evA = [(e.get("account"), e.get("symbol"), e.get("reason")) for e in (A[k].get("events") or []) if e.get("kind") == "not_held"]
    for key in sorted(set(ob) | set(oa)):
        if key in ob and key not in oa:
            why = [r for (acc, sym, r) in evA if (acc, sym) == key]
            oc["disappeared"] += 1
            rows.append(("disappeared", k[1][:12], key, ob[key], None, why))
        elif key in oa and key not in ob:
            oc["appeared"] += 1
            rows.append(("appeared", k[1][:12], key, None, oa[key], []))
        else:
            diff = sorted(f for f in ("kind", "budget", "limit", "high52") if ob[key].get(f) != oa[key].get(f))
            oc["changed:" + "+".join(diff) if diff else "same"] += 1
            if diff:
                rows.append(("changed", k[1][:12], key, ob[key], oa[key], diff))
print("new entry orders on paired signal calls:", dict(oc))
for r in rows:
    print("   ", r[0], r[1], r[2], "before", r[3] and {f: r[3].get(f) for f in ("budget", "limit", "high52")}, "after", r[4] and {f: r[4].get(f) for f in ("budget", "limit", "high52", "atr")}, "why", r[5])
withatr = collections.Counter()
for k in ok:
    if k[0] == "signal":
        for o in A[k].get("new_orders") or []:
            withatr["atr" if o.get("atr") else "no_atr"] += 1
print("after new entry orders on paired signal calls by entry atr:", dict(withatr))
atrs = collections.Counter()
for k in ok:
    if k[0] == "signal":
        for e in A[k].get("events") or []:
            if e.get("kind") == "not_held" and e.get("reason") in ("atr_unavailable", "stop_not_positive"):
                atrs[e["reason"]] += 1
print("after not_held atr events on paired signal calls:", dict(atrs))

# 손절 · 익절 체결(체결 단계)
def exits(r):
    out = []
    for acct, ts in sorted((r.get("trades") or {}).items()):
        for t in ts:
            if t["kind"] in ("stop", "take_profit"):
                out.append((acct, t["symbol"], t["kind"], t.get("reason", "").split(":")[0], t.get("label")))
    return out

def price(r):
    m = {}
    for acct, ts in (r.get("trades") or {}).items():
        for t in ts:
            if t["kind"] in ("stop", "take_profit"):
                m[(acct, t["symbol"], t["kind"], t.get("reason", "").split(":")[0], t.get("label"))] = (t["price"], t["qty"], t.get("reason", ""))
    return m

ec = collections.Counter()
erows = []
tot = collections.Counter()
for k in ok:
    if k[0] != "fill":
        continue
    pb, pa = price(B[k]), price(A[k])
    for x in pb:
        tot[("before", x[2])] += 1
    for x in pa:
        tot[("after", x[2])] += 1
    for x in sorted(set(pb) | set(pa), key=str):
        kind = x[2]
        if x in pb and x not in pa:
            ec[(kind, "disappeared")] += 1
            erows.append(("disappeared", k[1][:12], B[k]["date"], x, pb[x], None))
        elif x in pa and x not in pb:
            ec[(kind, "appeared")] += 1
            erows.append(("appeared", k[1][:12], A[k]["date"], x, None, pa[x]))
        elif pb[x][:2] != pa[x][:2]:
            ec[(kind, "price_or_qty_changed")] += 1
            erows.append(("changed", k[1][:12], A[k]["date"], x, pb[x], pa[x]))
        else:
            ec[(kind, "same")] += 1
print("exit fills totals on paired fill calls:", dict(sorted(tot.items())))
print("exit fills on paired fill calls:", dict(sorted(ec.items())))
for r in erows:
    print("   ", r[0], r[1], r[2], r[3], "before", r[4], "after", r[5])

# 짝 없는 호출: 앞날 체결이 갈려 전 원장이 달라진 2차 효과(또는 after 쪽 오류로 시험이 일찍 멈춤)
print("unpaired calls by phase: only before", dict(collections.Counter(k[0] for k in onlyB)), "only after", dict(collections.Counter(k[0] for k in onlyA)))

print("exit fill differences grouped (date, account, symbol, kind, reason, label, before, after): count")
g = collections.Counter((r[0], r[2], r[3], r[4], r[5]) for r in erows)
for x, n in sorted(g.items(), key=lambda t: (-t[1], str(t[0]))):
    print("   ", n, x)
