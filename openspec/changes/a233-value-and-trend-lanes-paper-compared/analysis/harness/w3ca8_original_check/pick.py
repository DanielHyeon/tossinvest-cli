#!/usr/bin/env python3
"""41곳 중 원문 대조가 의미 있는 회사 고르기 — 기수마다 값(감사인 · 의견 · 강조사항 · 핵심감사사항)이 다른지. 식별자는 출력하지 않음."""
import collections, json, os, re, sys, hashlib
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "w3ca8_premeasure"))  # 시제품의 읽기 함수를 다시 씀(경로는 유도)
from proto import SRC, strip, key, classify, cur_a8
S = os.path.expanduser("~/.local/share/tossos-a233-w3cd/")
multi = [l.split("\t") for l in open(S + "w3ca8-premeasure-multi-term.tsv", encoding="utf-8").read().splitlines()[1:]]
last = {}
for line in open(SRC, encoding="utf-8"):
    d = json.loads(line); last[d["corp"]] = d
yr = re.compile(r"(20\d{2})")
out = []
for i, m in enumerate(multi):
    d = last[m[0]]; rows = d["audit"]["rows"]
    ks = sorted(set(key(r["period"]) for r in rows))
    g = {k: [r for r in rows if key(r["period"]) == k] for k in ks}
    top, mid = ks[-1], ks[-2]
    f = lambda k, c: tuple(strip(r.get(c) or "") for r in g[k])
    diff = [c for c in ("auditor", "opinion", "emphasis", "key_audit", "special") if f(top, c) != f(mid, c)]
    years = {k: sorted(set(y for r in g[k] for c in ("emphasis", "key_audit", "special") for y in yr.findall(r.get(c) or ""))) for k in ks}
    labels = " | ".join(re.sub(r"\d+", "N", strip(r["period"])) for r in rows)
    out.append((i, m[3], m[4], diff, {("c" if k == top else "b" if k == mid else "a"): v for k, v in years.items()}, labels == "제N기(당기) | 제N기(당기) | 제N기(당기) | 제N기(당기) | 제N기(전기) | 제N기(전기)"))
print("번호 · 전 → 후 · 최신(c)과 가운데(b) 묶음에서 다른 칸 · 글 속 연도 · 37곳 꼴인가")
for o in out:
    if o[3]: print(f"  #{o[0]:2d} {o[1]:24s} → {o[2]:30s} 다름 {o[3]} 연도 {o[4]} 밀림꼴 {o[5]}")
print("값이 c · b 묶음에서 전부 같은 회사:", sum(1 for o in out if not o[3]), "/", len(out))
