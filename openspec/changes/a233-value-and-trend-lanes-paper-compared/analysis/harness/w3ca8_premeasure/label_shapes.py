#!/usr/bin/env python3
"""W3c-A8 사전 탐색 2 — 기수 묶음이 여럿이거나 못 읽는 회사의 여섯 행 라벨 모양(숫자는 회사 안 순위 문자로)."""
import collections, json, os, re, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from proto import *
last = {}
for line in open(SRC, encoding="utf-8"):
    d = json.loads(line); last[d["corp"]] = d
ok = [d for d in last.values() if d["result"] == "ok"]
pat = collections.Counter(); kinds = collections.Counter(); samekind = collections.Counter(); same_label = collections.Counter()
disagree = 0
for d in ok:
    rows = d["audit"]["rows"]
    cur = [r for r in rows if cur_a8(r["period"])]
    if not cur: continue
    ks = [key(r["period"]) for r in cur]
    labels = set(strip(r["period"]) for r in cur)
    multi = any(k is None for k in ks) or len(set(ks)) > 1
    same_label[(len(labels) == 1, "묶음 여럿/못 읽음" if multi else "묶음 하나")] += 1
    # 기 번호와 연도가 같이 있는 라벨: 순서가 어긋나는가
    ty = [(fields(r["period"])[0], fields(r["period"])[1]) for r in rows]
    both = sorted(set((t[0], y[0]) for t, y in ty if len(t) == 1 and len(y) == 1))
    if len(both) > 1 and any(a[0] < b[0] and a[1] > b[1] for a in both for b in both): disagree += 1
    if not multi: continue
    nums = sorted(set(int(x) for r in rows for x in re.findall(r"\d+", strip(r["period"]))))
    rk = {n: chr(ord("a") + i) for i, n in enumerate(nums)}
    seq = " | ".join(re.sub(r"\d+", lambda m: rk[int(m.group())], strip(r["period"])) for r in rows)
    pat[seq] += 1
print("당기 행 라벨이 모두 같은 글인가 × 묶음:", sorted(same_label.items()))
print("기 번호와 연도가 함께 있는 라벨에서 두 순서가 어긋나는 회사:", disagree)
print("\n여섯 행 라벨(문서 순서, 숫자는 회사 안 크기 순위 a<b<c…) — 회사 수")
for s, n in sorted(pat.items(), key=lambda x: -x[1]): print(f"  {n:3d}  {s}")
