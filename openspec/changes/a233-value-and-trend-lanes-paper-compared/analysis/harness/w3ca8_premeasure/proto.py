#!/usr/bin/env python3
"""W3c-A8 사전 측정(Manager 시제품) — 「가장 큰 기수 묶음만 당기」 규칙(D10 100)의 회사 단위 판정 변화를 어림함.

입력은 저장소 밖 수집 파일(W3c-D, ~/.local/share/tossos-a233-w3cd/audit-2025.jsonl)임. 표준 출력에는 표기 모양 · 건수만 내고
식별자(회사 · 접수번호 · 감사인 이름 · 실제 기수 숫자)는 내지 않음 — 기수는 회사 안 순위(a<b<c…)로만 표시함.
회사별 표(식별자 포함)는 저장소 밖 파일 한 개에만 씀. verdict_a7 은 도구(A7)와 회사 단위 0/2,900 으로 맞춘 시제품이고,
verdict_a8 은 시제품임 — 「도구로 돌린 값」 은 구현 뒤 Manager 가 같은 회사 단위로 다시 맞댐.
사용: python3 -I proto.py"""
import collections, json, os, re, sys, unicodedata
SRC = os.path.expanduser("~/.local/share/tossos-a233-w3cd/audit-2025.jsonl")
nfkc = lambda s: unicodedata.normalize("NFKC", s or "")
strip = lambda s: "".join(nfkc(s).split())
shape = lambda s: re.sub(r"\d+", lambda m: "N%d" % len(m.group()), s)
blank = lambda s: strip(s) in ("", "-")
cur_a7 = lambda p: "(당기)" in strip(p) or "(당)기" in strip(p)
cur_a8 = lambda p: "(당기)" in strip(p) or strip(p).endswith("(당)기")

def classify(op):
    if op is None or strip(op) == "": return "absent"
    s = strip(op)
    for w in ("부적정", "비적정", "한정", "의견거절"):
        if w in s: return "nonclean"
    return "pass" if "적정" in s else "unknown"

def verdict_a7(rows):  # 도구(A7)와 회사 단위 0/2,900 으로 맞춘 시제품
    cur = [r for r in rows if cur_a7(r["period"])]
    return judge(cur)

def judge(cur):
    if not cur: return "확인 불가|current_row_absent"
    bl = ab = un = 0
    for r in cur:
        c = classify(r.get("opinion"))
        if c == "nonclean": return "비적정|"
        if c == "unknown": un += 1
        if c == "absent":
            if blank(r.get("auditor")): bl += 1
            else: ab += 1
    if un: return "확인 불가|opinion_unrecognized"
    if ab or bl == len(cur): return "확인 불가|opinion_absent"
    return "통과|"

TERM = re.compile(r"(\d+)(?:기|\(당\)기)")
YEAR = re.compile(r"(?<!\d)((?:19|20)\d{2})(?!\d)")
SUB = re.compile(r"(\d)분기|반기")
def fields(label):
    s = strip(label)
    return tuple(sorted(set(int(x) for x in TERM.findall(s)))), tuple(sorted(set(int(x) for x in YEAR.findall(s)))), bool(SUB.search(s))

def key(label):
    """(기 번호) 우선, 없으면 (연도). 못 읽으면 None."""
    t, y, sub = fields(label)
    if sub: return None
    if len(t) == 1: return ("t", t[0])
    if len(t) == 0 and len(y) == 1: return ("y", y[0])
    return None

def verdict_a8(rows, blank_code_single, same_label_one_group):
    """돌려줌: (판정|사유, 기수 묶음 수[-1 = 못 읽음, 0 = 당기 행 없음], 최신 묶음 키)"""
    cur = [r for r in rows if cur_a8(r["period"])]
    if not cur: return "확인 불가|current_row_absent", 0, None
    if same_label_one_group and len(set(strip(r["period"]) for r in cur)) == 1:
        groups, latest, top = [None], cur, key(cur[0]["period"])
    else:
        ks = [key(r["period"]) for r in cur]
        if any(k is None for k in ks) or len(set(k[0] for k in ks)) > 1:
            return "확인 불가|period_unreadable", -1, None
        groups = sorted(set(ks)); top = groups[-1]
        latest = [r for r, k in zip(cur, ks) if k == top]
    v = judge(latest)
    allblank = all(classify(r.get("opinion")) == "absent" and blank(r.get("auditor")) for r in latest)
    if allblank and (len(groups) > 1 or blank_code_single):
        v = "확인 불가|latest_period_blank"
    return v, len(groups), top

def main():
    last = {}
    for line in open(SRC, encoding="utf-8"):
        d = json.loads(line); last[d["corp"]] = d
    ok = [d for d in last.values() if d["result"] == "ok"]
    print(f"모집단: 판정 대상(ok) {len(ok)} 회사")
    # [1] 당기 행 라벨에서 읽히는 칸
    f = collections.Counter(); unread = collections.Counter()
    for d in ok:
        for r in d["audit"]["rows"]:
            if cur_a8(r["period"]):
                t, y, sub = fields(r["period"])
                f[(len(t), len(y), sub)] += 1
                if key(r["period"]) is None: unread[shape(strip(r["period"]))] += 1
    print("\n[1] 당기 행 라벨에서 읽힌 칸(기 번호 개수 · 4자리 연도 개수 · 분기/반기 표지) — 행 수")
    for k, n in sorted(f.items(), key=lambda x: -x[1]): print(f"  {n:5d}  기 번호 {k[0]} · 연도 {k[1]} · 분기/반기 {k[2]}")
    print("  기수를 못 읽는 당기 행 라벨 모양:", dict(unread) or "0건")
    # [1b] 당기 아닌 행까지 넓히면
    u_all = collections.Counter(); comp_all = 0
    for d in ok:
        hit = False
        for r in d["audit"]["rows"]:
            if key(r["period"]) is None: u_all[shape(strip(r["period"]))] += 1; hit = True
        comp_all += hit
    print(f"\n[1b] 넓은 읽기(모든 행 라벨): 못 읽는 라벨이 하나라도 있는 회사 {comp_all} — 모양 상위 12(고유 {len(u_all)})")
    for s, n in sorted(u_all.items(), key=lambda x: -x[1])[:12]: print(f"  {n:5d}  {s!r}")
    # [2] 판정 변화 — 선택지 넷
    DIR = lambda a, b: "변화 없음" if a.split("|")[0] == b.split("|")[0] else "발동→미발동" if a.startswith("비적정") else "미발동→발동" if b.startswith("비적정") else "그 밖(" + a.split("|")[0] + "→" + b.split("|")[0] + ")"
    keep = None
    for name, single, same in (("(가) 글자 그대로: ⑸ 를 모든 당기 라벨에 · 최신 공란 코드를 묶음 하나에도", True, False),
                               ("(나) ⑸ 는 그대로 · 최신 공란 코드는 묶음이 둘 이상일 때만", False, False),
                               ("(다) 당기 라벨이 모두 같은 글이면 한 묶음 · 최신 공란 코드를 묶음 하나에도", True, True),
                               ("(라) 당기 라벨이 모두 같은 글이면 한 묶음 · 최신 공란 코드는 묶음이 둘 이상일 때만", False, True)):
        tr = collections.Counter(); after = collections.Counter(); ng = collections.Counter(); out = []
        for d in ok:
            rows = d["audit"]["rows"]
            a = verdict_a7(rows); b, g, top = verdict_a8(rows, single, same)
            after[b] += 1; ng[g] += 1
            if a != b: tr[(a, b, "묶음 %s" % g, DIR(a, b))] += 1
            out.append((d, a, b, g, top))
        print(f"\n[2] A8 시제품 {name}")
        print("  기수 묶음 수별 회사:", sorted(ng.items()), "(0 = 당기 행 없음, -1 = 기수 못 읽음)")
        for k, n in sorted(after.items()): print(f"  {n:5d}  {k}")
        for k, n in sorted(tr.items()): print(f"  바뀜 {n:4d}  {k[0]} → {k[1]}  [{k[2]}] 방향 {k[3]}")
        print("  미발동→발동:", sum(n for k, n in tr.items() if k[3] == "미발동→발동"), "· 묶음 하나인 회사의 바뀜:", sum(n for k, n in tr.items() if k[2] in ("묶음 1", "묶음 -1", "묶음 0")))
        if (single, same) == (False, True): keep = out
    # [3] 묶음이 둘 이상인 회사 전수(익명) — (라) 기준
    multi = [x for x in keep if x[3] > 1]
    print(f"\n[3] 기수 묶음이 둘 이상인 회사 {len(multi)} — 행을 문서 순서대로: 기수 순위(a<b<c) · *=당기 표지 · 의견 · 없음B=빈 칸 · 없음A=감사인 값 있음")
    pat = collections.Counter(); step = collections.Counter(); order = collections.Counter()
    tsv = []
    for d, a, b, g, top in multi:
        rows = d["audit"]["rows"]
        ks = sorted(set(k for k in (key(r["period"]) for r in rows) if k))
        rank = {k: chr(ord("a") + i) for i, k in enumerate(ks)}
        parts = []
        for r in rows:
            k = key(r["period"]); c = classify(r.get("opinion"))
            tag = (rank[k] if k else "?") + ("*" if cur_a8(r["period"]) else "") + ":" + {"pass": "적정", "nonclean": "비적정", "absent": "없음", "unknown": "모름"}[c]
            if c == "absent": tag += "B" if blank(r.get("auditor")) else "A"
            parts.append(tag)
        pat[(" ".join(parts), a, b, DIR(a, b))] += 1
        seq = [key(r["period"])[1] for r in rows if key(r["period"])]
        step[tuple(sorted(set(x - y for x, y in zip(seq, seq[1:]))))] += 1
        order["당기 행 중 맨 앞 행이 가장 큰 기수" if key(rows[0]["period"]) == top else "아님"] += 1
        tsv.append("\t".join([d["corp"], str(g), "%s%d" % top, a, b, DIR(a, b)]))
    for (p_, a, b, dr), n in sorted(pat.items(), key=lambda x: (-x[1], x[0])):
        print(f"  {n:3d}  {a:26s} → {b:30s} {dr:10s} {p_}")
    print("  이웃한 행 사이 기수 차(앞 − 뒤)의 집합 → 회사 수:", sorted(step.items(), key=lambda x: -x[1]))
    print("  ", dict(order))
    dst = os.path.expanduser("~/.local/share/tossos-a233-w3cd/w3ca8-premeasure-multi-term.tsv")
    fd = os.open(dst, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    os.write(fd, ("corp\tgroups\tlatest\tbefore\tafter\tdirection\n" + "\n".join(tsv) + "\n").encode()); os.close(fd)
    print(f"  회사별 표(식별자 포함)는 저장소 밖 파일에 {len(tsv)}줄")
    # [4] 「(당)기」 끝 규칙이 실제 자료에서 바꾸는 행
    diff = sum(1 for d in ok for r in d["audit"]["rows"] if cur_a7(r["period"]) != cur_a8(r["period"]))
    print(f"\n[4] A7 표지 규칙(「(당)기」 들어 있음)과 A8 표지 규칙(끝에 있을 때만)이 갈리는 실제 행: {diff}")
if __name__ == "__main__":
    main()
