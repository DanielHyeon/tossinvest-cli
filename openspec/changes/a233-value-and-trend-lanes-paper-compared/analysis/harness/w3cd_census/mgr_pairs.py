#!/usr/bin/env python3
# a233 W3c-D Manager 보조 세기 — 응답의 행 짝(기간마다 2행) 구성과 「완전히 빈 칸」 을 뺀 어림 판정 분포. 실호출 0(수집 JSONL 만 읽음).
# 어림이다: 당기 판별 · 낱말 분류는 이 스크립트의 것(공백 지운 「당기」 포함 · 낱말 포함)이라 도구 판정(dartAuditCurrentVerdict)과 다를 수 있음 — 규칙 후보의 크기를 보는 용도.
# 식별자(회사명 · 종목코드 · 고유번호 · 접수번호)는 찍지 않음. 실행: python3 -I mgr_pairs.py [수집 JSONL]
import collections, json, os, re, sys
p = sys.argv[1] if len(sys.argv) > 1 else os.path.expanduser("~/.local/share/tossos-a233-w3cd/audit-2025.jsonl")
last = {}
for l in open(p, encoding="utf-8"):
    r = json.loads(l)
    if r["corp"] not in last or r["result"] != "error":
        last[r["corp"]] = r
ok = [r for r in last.values() if r["result"] == "ok"]
NON = ("부적정", "비적정", "한정", "의견거절")
cur = lambda per: "당기" in re.sub(r"\s", "", per or "")
def cls(o):
    if o is None: return "null"
    return "비적정" if any(w in o for w in NON) else ("적정" if "적정" in o else "기타")
empty = lambda x: x.get("opinion") is None and (x.get("auditor") or "-").strip() in ("", "-")  # 의견 null + 감사인도 빔
nrows, where, pair0, across, res, res2, lab = (collections.Counter() for _ in range(7))
for r in ok:
    rows = r["audit"]["rows"]; nrows[len(rows)] += 1
    c = tuple(i for i, x in enumerate(rows) if cur(x["period"])); where[c] += 1
    pair = rows[0:2]
    pair0[tuple("빈칸" if empty(x) else cls(x.get("opinion")) for x in pair)] += 1
    if len(rows) == 6:
        across[tuple("빔" if x.get("opinion") is None else "값" for x in rows)] += 1
    left = [cls(x.get("opinion")) for x in pair if not empty(x)]
    v = "확인 불가" if not left or "null" in left or "기타" in left else ("비적정" if "비적정" in left else "통과")
    res[v] += 1; res2[("당기 표지 있음" if c else "당기 표지 없음", v)] += 1
    if not c:
        for x in rows: lab[re.sub(r"\d+", "N", (x["period"] or "").strip())] += 1
print("정상 회사", len(ok), "· 행 수 분포", dict(nrows))
print("\n## 「당기」 낱말이 든 행의 자리(회사 수)"); [print("  %5d %s" % (v, k)) for k, v in where.most_common()]
print("\n## 맨 앞 짝(행 0 · 1)의 구성 — 빈칸 = 의견 null 이고 감사인도 빔"); [print("  %5d %s" % (v, k)) for k, v in pair0.most_common()]
print("\n## 여섯 행의 의견 유무(기간 셋 × 짝) 상위 12"); [print("  %5d %s" % (v, k)) for k, v in across.most_common(12)]
print("\n## 어림: 맨 앞 짝에서 빈칸을 빼고 남은 행으로 판정(남은 행 0 · null · 기타가 있으면 확인 불가)"); print("  ", dict(res))
for k, v in sorted(res2.items()): print("  %5d %s" % (v, k))
print("\n## 「당기」 낱말이 없는 회사의 기간 표기(숫자는 N) 상위 25"); [print("  %5d %s" % (v, json.dumps(k, ensure_ascii=False))) for k, v in lab.most_common(25)]
