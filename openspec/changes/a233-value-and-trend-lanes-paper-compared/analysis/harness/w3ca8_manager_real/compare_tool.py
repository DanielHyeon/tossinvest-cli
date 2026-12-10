#!/usr/bin/env python3
"""D10 101 조건 ⑴ — 도구 판정(A8 로트 끝)과 편집 전 도구 판정 · 시제품을 회사 단위로 맞댐. 식별자는 내지 않음."""
import collections, json, os, re, sys
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "w3ca8_premeasure"))
from proto import SRC, strip, verdict_a7, verdict_a8, key
S = os.path.expanduser("~/.local/share/tossos-a233-w3cd/")
tag = sys.argv[1] if len(sys.argv) > 1 else "after"
rd = lambda p: {l.split("\t")[0]: l.rstrip("\n").split("\t")[1:] for l in open(S + p, encoding="utf-8")}
before = rd("w3ca7-tool-verdicts-merged.tsv"); after = rd(f"w3ca8-tool-verdicts-{tag}.tsv")
last = {}
for line in open(SRC, encoding="utf-8"):
    d = json.loads(line); last[d["corp"]] = d
ok = {c: d for c, d in last.items() if d["result"] == "ok"}
assert set(before) == set(after) == set(ok), (len(before), len(after), len(ok))
K = {"pass": "통과", "nonclean": "비적정", "unconfirmed": "확인 불가"}
tool = lambda v: K[v[0]] + "|" + v[1].replace("audit_", "")
# 1) 도구 대 시제품
mism_b = sum(1 for c in ok if tool(before[c]) != verdict_a7(ok[c]["audit"]["rows"]))
pa = {c: verdict_a8(ok[c]["audit"]["rows"], False, True) for c in ok}
mism_a = [c for c in ok if tool(after[c]) != pa[c][0]]
mism_g = [c for c in ok if int(after[c][2]) != pa[c][1]]
print(f"모집단 {len(ok)} 회사")
print(f"[1] 도구 대 시제품 어긋남 — 편집 전(A7 병합 트리) {mism_b} · A8 로트 끝: 판정·사유 {len(mism_a)} · 기수 묶음 수 {len(mism_g)}")
# 2) 도구 전 → 후
multi = {c for c in ok if int(after[c][2]) > 1}
pm = {l.split("\t")[0] for l in open(S + "w3ca8-premeasure-multi-term.tsv", encoding="utf-8").read().splitlines()[1:]}
print(f"[2] 기수 묶음이 둘 이상인 회사(도구) {len(multi)} — 묶음 수별 {sorted(collections.Counter(int(after[c][2]) for c in multi).items())} · 시제품 41곳과 같은 집합: {multi == pm}")
def direction(a, b):
    if a[0] == b[0]: return "변화 없음"
    return "발동→미발동" if a[0] == "nonclean" else "미발동→발동" if b[0] == "nonclean" else f"그 밖({K[a[0]]}→{K[b[0]]})"
tr_in = collections.Counter(); tr_out = collections.Counter(); dirs = collections.Counter()
for c in ok:
    a, b = before[c][:2], after[c][:2]
    if c in multi: dirs[direction(a, b)] += 1
    if a != b: (tr_in if c in multi else tr_out)[(tool(a), tool(b), direction(a, b))] += 1
print("    41곳 안 방향:", dict(dirs))
for k, n in sorted(tr_in.items()): print(f"    41곳 안 바뀜 {n}: {k[0]} → {k[1]} [{k[2]}]")
print(f"    41곳 밖 {len(ok) - len(multi)} 회사에서 판정 또는 사유 코드가 바뀐 회사: {sum(tr_out.values())}", dict(tr_out) if tr_out else "")
print("    미발동→발동(통과·확인 불가 → 비적정) 전체:", sum(1 for c in ok if before[c][0] != "nonclean" and after[c][0] == "nonclean"))
print("    전 집계:", dict(sorted(collections.Counter(tool(before[c]) for c in ok).items())))
print("    후 집계:", dict(sorted(collections.Counter(tool(after[c]) for c in ok).items())))
# 3) 41곳 라벨 꼴
shape = collections.Counter()
for c in multi:
    rows = ok[c]["audit"]["rows"]
    nums = sorted(set(int(x) for r in rows for x in re.findall(r"\d+", strip(r["period"]))))
    rk = {n: chr(ord("a") + i) for i, n in enumerate(nums)}
    shape[" | ".join(re.sub(r"\d+", lambda m: rk[int(m.group())], strip(r["period"])) for r in rows)] += 1
print("[3] 41곳 라벨 꼴(숫자는 회사 안 순위):")
for s, n in sorted(shape.items(), key=lambda x: (-x[1], x[0])): print(f"    {n:3d}  {s}")
# 4) 계수
print(f"[4] 기수 미상 · 단일 묶음 구제(당기 라벨이 한 종류인데 도구가 그 기수를 못 읽는 회사): {sum(1 for c in ok if after[c][3] == 'true')}"
      f" — 그 회사의 전 → 후: {sorted(collections.Counter((tool(before[c]), tool(after[c])) for c in ok if after[c][3] == 'true').items())}")
pr = [c for c in ok if len(set(strip(r['period']) for r in ok[c]['audit']['rows'] if '(당기)' in strip(r['period']) or strip(r['period']).endswith('(당)기'))) == 1 and any(key(r['period']) is None for r in ok[c]['audit']['rows'] if '(당기)' in strip(r['period']))]
print(f"    시제품 기준(분기 · 반기 표지가 든 라벨도 못 읽음으로 침) 같은 계수: {len(pr)} — 도구는 분기 · 반기 표지를 기수 키의 둘째 칸으로 읽으므로(D10 101 승인 세부) 그 둘은 「읽힘」")
print(f"    라벨이 서로 다른데 기수를 못 읽어 확인 불가(audit_period_unreadable)가 된 회사: {sum(1 for c in ok if after[c][1] == 'audit_period_unreadable')}")
print(f"[5] 당기 표지가 없는 행의 기 번호가 당기 행의 가장 큰 기 번호보다 큰 회사: {sum(1 for c in ok if after[c][4] == 'true')}")
