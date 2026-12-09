#!/usr/bin/env python3
"""W3c-A7 사전 측정(Manager 시제품) — 실제 감사의견 응답에서 새 규칙 둘의 회사 단위 판정 변화를 어림함.

규칙(사람 결정 D10 99):
  ① 빈 칸 건너뛰기 — 당기 행 중 의견이 없고(키 없음 · 공백뿐) 감사인이 빈 값 · 「-」 인 행은 판정에서 뺌. 남은 행이 없으면 확인 불가.
  ② 당기 표지 띄어쓰기 변형 — 기간 이름을 NFKC 뒤 공백을 모두 지운 글자열에서 「(당기)」 또는 「(당)기」 를 찾음.
입력은 저장소 밖 수집 파일(W3c-D, ~/.local/share/tossos-a233-w3cd/audit-2025.jsonl)임. 출력에는 표기 모양 · 건수만 싣고
회사명 · 종목코드 · 고유번호 · 접수번호 · 감사인 이름은 싣지 않음. 이 스크립트의 판정은 도구 판정이 아니라 시제품임
(실제 의견 표기가 넷뿐이라 낱말 포함으로 충분 — 구현 뒤 도구 판정과 회사 단위로 대조함).
사용: python3 -I premeasure.py [수집 파일]
"""
import collections, json, os, re, sys, unicodedata

SRC = sys.argv[1] if len(sys.argv) > 1 else os.path.expanduser("~/.local/share/tossos-a233-w3cd/audit-2025.jsonl")
nfkc = lambda s: unicodedata.normalize("NFKC", s or "")
strip = lambda s: "".join(nfkc(s).split())
blank = lambda s: strip(s) in ("", "-")
shape = lambda s: re.sub(r"\d+", "N", s)
cur_old = lambda p: "(당기)" in nfkc(p)
cur_new = lambda p: "(당기)" in strip(p) or "(당)기" in strip(p)


def classify(op):
    if op is None or strip(op) == "":
        return "absent"
    s = strip(op)
    for w in ("부적정", "비적정", "한정", "의견거절"):
        if w in s:
            return "nonclean"
    return "pass" if "적정" in s else "unknown"


def skip_blank(r):  # ① 의 「빈 칸」
    return classify(r.get("opinion")) == "absent" and blank(r.get("auditor"))


def verdict(rows, cur, skip):
    seen = kept = 0
    ab = un = False
    for r in rows:
        if not cur(r["period"]):
            continue
        seen += 1
        if skip and skip(r):
            continue
        kept += 1
        c = classify(r.get("opinion"))
        if c == "nonclean":
            return "비적정"
        un |= c == "unknown"
        ab |= c == "absent"
    if seen == 0:
        return "확인 불가(당기 행 없음)"
    if kept == 0:
        return "확인 불가(당기 행이 전부 빈 칸)"
    if un:
        return "확인 불가(모르는 표기)"
    if ab:
        return "확인 불가(의견 없음)"
    return "통과"


def main():
    last = {}
    for line in open(SRC, encoding="utf-8"):
        d = json.loads(line)
        last[d["corp"]] = d  # 같은 회사가 여러 줄이면 마지막 줄
    ok = [d for d in last.values() if d["result"] == "ok"]
    res = collections.Counter(d["result"] for d in last.values())
    print(f"모집단: 회사 {len(last)} · 결과 {dict(sorted(res.items()))} · 판정 대상(ok) {len(ok)}")

    print("\n[1] 당기 행(지금 규칙)의 의견 · 감사인 칸 모양 — 행 수")
    c = collections.Counter()
    for d in ok:
        for r in d["audit"]["rows"]:
            if cur_old(r["period"]):
                a = strip(r.get("auditor"))
                ac = "빈 값" if a == "" else "-" if a == "-" else "「해당사항없음」·「해당없음」" if a in ("해당사항없음", "해당없음") else "그 밖(값)"
                c[(classify(r.get("opinion")), ac)] += 1
    for (o, a), n in sorted(c.items(), key=lambda x: -x[1]):
        print(f"  {n:5d}  의견 {o:8s} 감사인 {a}")

    for name, cur, skip in (("지금 규칙", cur_old, None), ("① 만", cur_old, skip_blank), ("② 만", cur_new, None), ("① + ②", cur_new, skip_blank)):
        v = collections.Counter()
        t = collections.Counter()
        for d in ok:
            rows = d["audit"]["rows"]
            a, b = verdict(rows, cur_old, None), verdict(rows, cur, skip)
            v[b] += 1
            if a != b:
                t[(a, b)] += 1
        u = sum(n for k, n in v.items() if k.startswith("확인 불가"))
        print(f"\n[2] {name} — 회사 단위")
        for k, n in sorted(v.items()):
            print(f"  {n:5d}  {k}")
        print(f"  확인 불가 합 {u}/{len(ok)} = {100 * u / len(ok):.1f}%")
        for (a, b), n in sorted(t.items()):
            print(f"  바뀜 {n:4d}  {a} → {b}")

    k = collections.Counter()
    pos = collections.Counter()
    jeon = collections.Counter()
    new = collections.Counter()
    left = collections.Counter()
    for d in ok:
        rows = d["audit"]["rows"]
        idx = tuple(i for i, r in enumerate(rows) if cur_new(r["period"]))
        k[len(idx)] += 1
        pos[idx] += 1
        for r in rows:
            s = shape(strip(r["period"]))
            if cur_new(r["period"]):
                if "전" in s:
                    jeon[s] += 1
                if not cur_old(r["period"]):
                    new[repr(shape(r["period"]))] += 1
        if not idx:
            left[repr(tuple(shape(r["period"]) for r in rows))] += 1
    print("\n[3] 새 당기 규칙(②)")
    print("  회사별 당기 행 수:", sorted(k.items()))
    print("  당기 행 자리:", sorted(pos.items(), key=lambda x: -x[1]))
    print("  당기로 잡힌 행 중 「전」 글자가 든 표기:", dict(jeon) or "0건")
    print("  새로 잡히는 행 표기(숫자는 N):")
    for s, n in sorted(new.items(), key=lambda x: -x[1]):
        print(f"    {n:3d}  {s}")
    print(f"  여전히 당기 행이 없는 회사 {sum(left.values())} — 여섯 행 표기(숫자는 N), 회사 수:")
    for s, n in sorted(left.items(), key=lambda x: -x[1]):
        print(f"    {n:3d}  {s}")


if __name__ == "__main__":
    main()
