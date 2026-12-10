#!/usr/bin/env python3
"""D10 101 조건 ⑶ — 받은 원문의 감사의견 표(사업연도 칸이 두 줄에 걸침)를 읽어 수집 응답(API) 행과 맞댐.
출력은 익명: 기수는 회사 안 순위 문자, 감사인은 회사 안 번호. 이름 · 접수번호 · 실제 기수 숫자는 내지 않음."""
import html.parser, json, os, re, sys
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "w3ca8_premeasure"))  # 시제품의 읽기 함수를 다시 씀(경로는 유도)
from proto import SRC, strip
S = os.path.expanduser("~/.local/share/tossos-a233-w3cd/"); D = S + "a8-originals/"
multi = [l.split("\t")[0] for l in open(S + "w3ca8-premeasure-multi-term.tsv", encoding="utf-8").read().splitlines()[1:]]
last = {}
for line in open(SRC, encoding="utf-8"):
    d = json.loads(line); last[d["corp"]] = d

class T(html.parser.HTMLParser):
    """표를 격자로 폄(rowspan · colspan 을 채움)."""
    def __init__(s): super().__init__(); s.tables = []; s.cur = None; s.row = None; s.cell = None; s.span = (1, 1)
    def handle_starttag(s, tag, a):
        a = dict(a)
        if tag == "table": s.cur = []
        elif tag == "tr" and s.cur is not None: s.row = []
        elif tag in ("td", "th") and s.row is not None:
            s.cell = []; s.span = (int(a.get("rowspan") or 1), int(a.get("colspan") or 1))
        elif tag == "br" and s.cell is not None: s.cell.append("\n")
    def handle_endtag(s, tag):
        if tag in ("td", "th") and s.cell is not None: s.row.append(("".join(s.cell), s.span)); s.cell = None
        elif tag == "tr" and s.row is not None: s.cur.append(s.row); s.row = None
        elif tag == "table" and s.cur is not None: s.tables.append(grid(s.cur)); s.cur = None
    def handle_data(s, data):
        if s.cell is not None: s.cell.append(data)

def grid(rows):
    g = []; carry = {}
    for r in rows:
        line = []; ci = 0; it = iter(r)
        while True:
            if ci in carry:
                txt, left = carry[ci]; line.append(txt)
                if left > 1: carry[ci] = (txt, left - 1)
                else: del carry[ci]
                ci += 1; continue
            c = next(it, None)
            if c is None:
                if any(k > ci for k in carry): line.append(""); ci += 1; continue
                break
            txt, (rs, cs) = c
            for _ in range(cs):
                line.append(txt)
                if rs > 1: carry[ci] = (txt, rs - 1)
                ci += 1
        g.append(line)
    return g

def run(i):
    d = last[multi[i]]; rows = d["audit"]["rows"]
    p = T(); p.feed(open(D + f"{i:02d}-sec0.html", encoding="utf-8", errors="replace").read())
    nums = sorted(set(int(x) for r in rows for x in re.findall(r"\d+", strip(r["period"]))))
    rk = {n: chr(ord("a") + k) for k, n in enumerate(nums)}
    lab = lambda s: re.sub(r"\d+", lambda m: rk.get(int(m.group()), "N"), strip(s))
    aud = {}
    def an(s):
        s = strip(s)
        return "(빈 칸)" if s in ("", "-") else aud.setdefault(s, "감사인%d" % (len(aud) + 1))
    res = {"n": i}
    print(f"\n===== #{i}")
    print("  API 행  :", " | ".join(f"{lab(r['period'])}/{an(r.get('auditor') or '')}/{strip(r.get('opinion') or '') or '(없음)'}" for r in rows))
    op = [t for t in p.tables if t and "감사의견" in "".join(strip(c) for c in t[0]) and "핵심감사사항" in "".join(strip(c) for c in t[0])]
    assert len(op) == 1, len(op)
    head = [strip(c) for c in op[0][0]]; body = op[0][1:]
    ix = {h: k for k, h in enumerate(head)}
    print("  원문 머리:", head)
    print("  원문 행 :", " | ".join(f"{lab(r[ix['사업연도']])}[{strip(r[ix['구분']])}]/{an(r[ix['감사인']])}/{strip(r[ix['감사의견']]) or '(없음)'}" for r in body))
    eq = lambda a, b: strip(a).replace("-", "") == strip(b or "").replace("-", "") if (strip(a) in ("", "-") or strip(b or "") in ("", "-")) else strip(a) == strip(b or "")
    allok = len(body) == len(rows)
    for k, (o, r) in enumerate(zip(body, rows)):
        m = {"라벨": strip(o[ix["사업연도"]]) == strip(r["period"]), "감사인": strip(o[ix["감사인"]]) == strip(r.get("auditor") or ""),
             "의견": eq(o[ix["감사의견"]], r.get("opinion")), "강조사항": eq(o[ix["강조사항"]], r.get("emphasis")), "핵심감사사항": eq(o[ix["핵심감사사항"]], r.get("key_audit"))}
        allok &= all(m.values())
        print(f"    행{k}: " + " · ".join(f"{a} {'=' if b else '≠'}" for a, b in m.items()))
    res["api_vs_original"] = allok
    print("  → 원문 감사의견 표와 API 행:", "일치" if allok else "불일치")
    # 같은 절의 다른 표에서 기수 ↔ 감사인(독립 근거)
    api_aud = {}
    for r in rows:
        a = an(r.get("auditor") or "")
        if a != "(빈 칸)": api_aud.setdefault(lab(r["period"]).split("(")[0], set()).add(a)
    for t in p.tables:
        h = [strip(c) for c in t[0]]
        if "감사인" in h and "내용" in h and any("보수" in strip(c) or "감사계약" in strip(c) for row in t[:2] for c in row):
            print("  감사용역 표(같은 절): ", end="")
            fee = {}
            for r in t[1:]:
                L = lab(r[0])
                if not re.search(r"기", L): continue
                fee.setdefault(L.split("(")[0], set()).add(an(r[h.index("감사인")]))
                print(f"{L}/{an(r[h.index('감사인')])}", end=" | ")
            print()
            terms = sorted(set(api_aud) & set(k if k.startswith("제") else "제" + k for k in fee) | set(api_aud) & set(fee))
            norm = lambda k: k if k.startswith("제") else "제" + k
            feeN = {}
            for k, v in fee.items(): feeN.setdefault(norm(k) if re.search(r"[a-z]기?$", k) else k, set()).update(v)
            agree = {k: (api_aud.get(k) == feeN.get(k) or api_aud.get(k) == feeN.get(k.replace("기", ""))) for k in api_aud}
            res["term_auditor_agree"] = agree
            print("  기수별 감사인이 감사의견 표와 감사용역 표에서 같은가:", agree)
    return res

if __name__ == "__main__":
    for a in sys.argv[1:]: run(int(a))
