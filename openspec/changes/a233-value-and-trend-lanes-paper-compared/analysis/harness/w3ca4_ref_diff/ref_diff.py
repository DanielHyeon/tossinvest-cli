#!/usr/bin/env python3
# a233 W3c-A4 참조 대조 하네스(브리프 4): 사람이 준 참조 구현(rules.py)의 「한정」 부정 판정과 Go 판정기(작업 트리 = W3c-A4)를 같은 문자열에 대해 비교하고,
# 다른 문장마다 그 차이를 만드는 갈래 하나(B1~B8, 아니면 「그 밖」)를 이름으로 적음.
# 참조 쪽은 rules.py 의 NEG_CLAUSE · _HANJA_GLOSS · _negated 만 아래에 글자 그대로 옮김(그 밖의 rules.py · rules.json · test_rules.py 는 저장소에 넣지 않음 —
# 예시 포지션 · 금액이 들어 있음, 안전 부트스트랩 8). bad_words 는 브리프가 준 셋(의견거절 · 부적정 · 한정)을 손으로 적음.
# 옮긴 원본: rules.py sha256 = REF_SHA256. --check-against <rules.py> 는 원본의 세 노드와 아래 세 노드의 AST 가 같은지 단언함(다르면 rc 3).
# 모집단: 판정표 하네스(../w3ca4_verdicts/fixture_verdicts.py)와 같은 뽑기 — 시험이 해석기에 넣는 문자열 전부 + testdata adt_opinion + 탐침, 문자열 전체(표처럼 자르지 않음).
# Go 판정은 그 하네스의 classify(작업 트리 사본, 메모리 상한 cgroup)로 잼.
# 갈래 귀속: 참조 구현에 Go 쪽 동작 하나만 맞춘 변형(align)을 돌려 그것만으로 참조 판정이 Go 판정과 같아지면 그 갈래 — 하나로 안 되면 둘을 맞춘 변형, 그래도 안 되면 「그 밖」.
#   B1 앞 「면제」(Go 앞 창 12자) · B2 앞 일반 부정어(참조 창은 「한정」 앞 8자부터 — 부정어 · 이중 부정을 앞에서도 읽음) · B3 정규화(NFKC · 공백 지움 · 줄 구분) ·
#   B4 낱말(Go 는 부적정 · 의견거절을 부정으로 안 지우고 「비적정」 도 낱말) · B5 「」」 밖 닫는 글자(Go 는 유니코드 Pe 전부가 경계) · B6 묶음 안 줄바꿈 ·
#   B7 용어 꼴(「한정의견」 · 「한정감사의견」 갈래) · B8 선삭제 꼬리(참조는 「없\S*」 · 「아니\S*」 로 낱말 끝까지 지움, Go 는 어간까지만)
# 실행: python3 -I <this> <출력 파일> [--check-against <rules.py>] [--cache <판정표 하네스 캐시 json>]
import ast, hashlib, importlib.util, json, os, re, sys, unicodedata

HERE = os.path.dirname(os.path.abspath(__file__))
REF_SHA256 = "30d48672f291935fd7ef677f0ed1e5498676bd2cdf0d0640a5bf3dd95309c4fb"
BAD = ["의견거절", "부적정", "한정"]  # 브리프 4 — 참조 bad_words

# ---- 참조 옮김 시작(rules.py 126~161행, 글자 그대로) ----
NEG_CLAUSE = ('아니', '아님', '아니다', '없', '않')

# 괄호를 절 경계에서 빼는 단 한 가지 예외: 한국어 낱말 뒤에 붙은 **한자 표기**.
# 「한정(限定)」은 한 낱말을 두 문자체계로 쓴 것이고, 「한정(개별)」·「한정(별도)」는 다른 말이다.
# 내용이 정확히 「限定」일 때만 걷어내고, 다른 글자가 섞이면 건드리지 않는다.
_HANJA_GLOSS = re.compile(r'(한정)\s*[(［［]\s*限定\s*[)］］]')


def _negated(text: str, word: str, span: int = 8) -> bool:
    """「한정」 앞뒤 같은 절 안에 부정어가 있으면 그 낱말은 부정 문맥으로 본다.

    「한정되지 않습니다」는 한정 의견이 아니고, 「한정 의견을 표명하지 않았습니다」도 아니다.
    반대로 「강조사항 없음」처럼 다른 명사구에 붙은 부정어는 한정과 무관하다(절 경계로 자른다).

    예외는 하나 — 「한정(限定)」처럼 뒤 괄호가 같은 낱말의 한자 표기일 때뿐이다.
    그때는 괄호를 걸어내 같은 낱말로 이어 읽고, 「한정(個別) 강조사항 없음」처럼
    괄호 안이 다른 말이면 종전대로 괄호 뒤에서 자른다(뒤의 「없음」이 한정을 지우지 않게).
    """
    text = _HANJA_GLOSS.sub(r'\1', text)
    # 「강조사항 없음/아님」은 고정 문구다 — 감사의견을 부정하지 않으므로 세기 전에 걷어낸다.
    # (이걸 남겨 두면 「한정 의견 - 강조사항 없음」이 한정을 지운 것처럼 읽힌다)
    text = re.sub(r'강조사항\s*(?:없\S*|아님|아니\S*)', ' ', text)
    parts = re.split(r'[.。｡\n]|(?<=[)\]])', text)
    for part in parts:
        i = part.find(word)
        if i < 0:
            continue
        # 창은 절 전체다. 8자 창은 「한정 의견을 표명하지 않았습니다」처럼
        # 낱말이 조금만 떨어져도 부정어를 놓쳐, 부정문을 매도로 만든다.
        window = part[max(0, i - span):]
        if '않을 수 없' in window or '않으면 안' in window:
            return False                 # 이중 부정 = 표명했다는 뜻(부정 아님)
        if not any(n in window for n in NEG_CLAUSE):
            return False
    return True
# ---- 참조 옮김 끝 ----

VERBATIM_NAMES = ("NEG_CLAUSE", "_HANJA_GLOSS", "_negated")


def check_against(path):
    """원본 rules.py 의 세 노드와 이 파일의 세 노드가 AST 로 같은지 봄."""
    got = hashlib.sha256(open(path, "rb").read()).hexdigest()
    def nodes(src):
        out = {}
        for n in ast.parse(src).body:
            name = n.name if isinstance(n, ast.FunctionDef) else (n.targets[0].id if isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Name) else None)
            if name in VERBATIM_NAMES:
                out[name] = ast.dump(n, include_attributes=False)
        return out
    a, b = nodes(open(path, encoding="utf-8").read()), nodes(open(__file__, encoding="utf-8").read())
    same = all(a.get(k) is not None and a.get(k) == b.get(k) for k in VERBATIM_NAMES)
    return got, same


def ref_fire(s):
    return any(w in s and not _negated(s, w) for w in BAD)


# ---- Go 쪽 동작 하나씩 맞춘 참조 변형(갈래 귀속 전용 — 판정 근거가 아님) ----
GO_BREAKS = "\n\r\v\f\u0085  "
GO_TERMS, GO_SCOPES, GO_PARTICLES, GO_DENIALS = ["의견", "감사의견"], ["(별도)", "(연결)"], ["이", "가", "은", "는", "도"], ["아님", "없음", "해당없음"]


# Go dartAuditInvisible 의 Other_Default_Ignorable_Code_Point · Variation_Selector(파이썬 unicodedata 에 속성이 없어 Unicode 15 표를 옮김)
GO_IGNORABLE = [(0x034F, 0x034F), (0x115F, 0x1160), (0x17B4, 0x17B5), (0x180B, 0x180D), (0x180F, 0x180F), (0x2065, 0x2065), (0x3164, 0x3164),
                (0xFE00, 0xFE0F), (0xFFA0, 0xFFA0), (0xFFF0, 0xFFF8), (0xE0000, 0xE0FFF)]


def go_invisible(ch):
    return unicodedata.category(ch) == "Cf" or any(a <= ord(ch) <= b for a, b in GO_IGNORABLE)


def go_norm(s):
    # Go dartAuditStrip 근사: NFKC · 줄 구분 글자는 줄바꿈으로 · 그 밖 공백 · 보이지 않는 글자 지움
    s = unicodedata.normalize("NFKC", s)
    out = []
    for ch in s:
        if ch in GO_BREAKS:
            out.append("\n")
        elif ch.isspace() or go_invisible(ch):
            continue
        else:
            out.append(ch)
    return re.sub(r"\n+", "\n", "".join(out))


def go_term_denied(rest):
    rest = re.sub(r"\s", "", rest)
    moved = True
    while moved:
        moved = False
        for t in GO_TERMS + GO_SCOPES:
            if rest.startswith(t):
                rest, moved = rest[len(t):], True
                break
    for p in GO_PARTICLES:
        if rest.startswith(p):
            rest = rest[len(p):]
            break
    return any(rest.startswith(d) for d in GO_DENIALS)


def negated_v(text, word, al, span=8):
    """_negated 와 같은 흐름에 al(맞출 갈래 집합)만 Go 쪽으로 바꿈."""
    if "B3" in al:
        text = go_norm(text)
    gloss = re.compile(r'(한정)[^\S\n]*[(［［][^\S\n]*限定[^\S\n]*[)］］]') if "B6" in al else _HANJA_GLOSS
    text = gloss.sub(r'\1', text)
    if "B4" in al and word != "한정":
        return False
    emph = r'강조사항\s*(?:없|아님|아니)' if "B8" in al else r'강조사항\s*(?:없\S*|아님|아니\S*)'
    text = re.sub(emph, ' ', text)
    split = r'[.。｡\n]|(?<=[)\]])'
    if "B5" in al:
        split = r'[.。｡\n]|(?<=[' + "".join(re.escape(c) for c in PE_NOT_KAGI) + r'])'
    dbl = ('않을수없', '않으면안') if "B3" in al else ('않을 수 없', '않으면 안')
    for start, part in split_spans(text, split):
        i = part.find(word)
        if i < 0:
            continue
        # Go 의 용어 꼴은 공백 · 줄바꿈을 지운 글자열에서 봄(절 경계를 넘음) — 꼬리는 절이 아니라 글 전체
        tail = re.sub(r"\s", "", text[start + i + 2:])
        if "B7" in al and word == "한정" and tail.startswith(tuple(GO_TERMS)):
            if go_term_denied(tail):
                continue
            return False
        window = part[i:] if "B2" in al else part[max(0, i - span):]
        if "B1" in al and word == "한정" and "면제" in re.sub(r"\s", "", part[:i])[-10:]:
            continue
        if any(d in window for d in dbl):
            return False
        if not any(n in window for n in NEG_CLAUSE):
            return False
    return True


def split_spans(text, pat):
    # re.split 과 같은 조각을 (시작 위치, 조각) 으로 돌려줌
    out, pos = [], 0
    for m in re.finditer(pat, text):
        out.append((pos, text[pos:m.start()]))
        pos = m.end()
    out.append((pos, text[pos:]))
    return out


PE_NOT_KAGI = [chr(c) for c in range(0x110000) if unicodedata.category(chr(c)) == "Pe" and chr(c) != "」"]


def ref_fire_v(s, al):
    words = BAD + (["비적정"] if "B4" in al else [])
    src = go_norm(s).replace("\n", "") if "B3" in al else s  # Go 는 낱말을 줄바꿈을 지운 글자열에서 찾음
    return any(w in src and not negated_v(s, w, al) for w in words)


BRANCHES = ["B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8"]
BNAME = {"B1": "앞 면제", "B2": "앞 일반 부정어", "B3": "정규화", "B4": "낱말", "B5": "」 밖 닫는 글자", "B6": "묶음 안 줄바꿈", "B7": "용어 꼴", "B8": "선삭제 꼬리"}


def attribute(s, go):
    one = [b for b in BRANCHES if ref_fire_v(s, {b}) == go]
    if one:
        return one
    for x in range(len(BRANCHES)):
        for y in range(x + 1, len(BRANCHES)):
            if ref_fire_v(s, {BRANCHES[x], BRANCHES[y]}) == go:
                return [BRANCHES[x] + "+" + BRANCHES[y]]
    return []


def show(s, n=110):
    j = json.dumps(s, ensure_ascii=False)
    return j if len(j) <= n else j[:n] + f"…(len {len(s)} · sha256 {hashlib.sha256(s.encode()).hexdigest()[:12]})"


def main():
    args = sys.argv[1:]
    dest = os.path.abspath(args[0])
    chk = args[args.index("--check-against") + 1] if "--check-against" in args else None
    cache = args[args.index("--cache") + 1] if "--cache" in args else None
    L = []
    w = L.append
    if chk:
        got, same = check_against(chk)
        if got != REF_SHA256 or not same:
            sys.exit(f"--check-against 실패: sha256 {got[:16]} (기대 {REF_SHA256[:16]}) · AST 같음 {same}")
    spec = importlib.util.spec_from_file_location("fv", os.path.join(HERE, "..", "w3ca4_verdicts", "fixture_verdicts.py"))
    fv = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(fv)
    if cache:
        c = json.load(open(cache, encoding="utf-8"))
        base, go = c["base"], c["cols"]["A4"][:len(c["base"])]
        srcs, head, gov = c["srcs"], c["head"], c["shas"]["A4"]
    else:
        os.makedirs(fv.SCRATCH, exist_ok=True)
        rc, fails, rows = fv.capture()
        srcs = {}
        for _, src, raw in rows:
            srcs.setdefault(raw, set()).add(src)
        for _, rel, raw in fv.testdata_opinions():
            srcs.setdefault(raw, set()).add(rel)
        base = sorted(srcs) + [p for p in fv.PROBES if p not in srcs]
        gov, go, _ = fv.classify("A4", None, None, base)
        head = fv.sh(["git", "-C", fv.ROOT, "rev-parse", "--short=9", "HEAD"]).stdout.strip()
    gofire = [v[0] == "nonclean" for v in go]
    rows = []
    for s, g in zip(base, gofire):
        r = ref_fire(s)
        if r != g:
            rows.append((s, r, g, attribute(s, g)))
    other = [x for x in rows if not x[3]]
    ref_only_not_b1 = [x for x in rows if x[1] and not x[2] and x[3] != ["B1"]]
    w(f"# 「그 밖」 {len(other)}건 · 「참조 발동 / Go 미발동」 중 B1(앞 면제) 하나로 설명 안 되는 것 {len(ref_only_not_b1)}건")
    for s, r, g, a in ref_only_not_b1:
        w(f"#   참조 발동 / Go 미발동 · 갈래 {'·'.join(a) or '그 밖'}: {show(s)}")
    w(f"# W3c-A4 참조 대조 — HEAD {head}, Go opendart_audit.go sha256 {gov[:16]} (작업 트리), 참조 rules.py sha256 {REF_SHA256}"
      f" (--check-against {'했음 — AST 같음' if chk else '안 함'})")
    w("# 하네스: openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3ca4_ref_diff/ref_diff.py")
    w(f"# 모집단 {len(base)}건(시험 입구 기록 + testdata + 탐침, 문자열 전체) · 같음 {len(base) - len(rows)} · 다름 {len(rows)}"
      f"(참조 발동/Go 미발동 {sum(1 for x in rows if x[1])} · 참조 미발동/Go 발동 {sum(1 for x in rows if not x[1])})")
    cnt = {}
    for _, r, g, a in rows:
        k = "·".join(a) if a else "그 밖"
        cnt[k] = cnt.get(k, 0) + 1
    w("# 갈래별 수(한 문장에 갈래가 여럿 맞으면 「·」 로 같이 적음, 「+」 는 둘을 같이 맞춰야 같아짐): "
      + " · ".join(f"{k} {v}" for k, v in sorted(cnt.items())))
    w("# 갈래 이름: " + " · ".join(f"{b} {BNAME[b]}" for b in BRANCHES))
    w("")
    for title, sel in (("참조 발동 / Go 미발동", True), ("참조 미발동 / Go 발동", False)):
        part = [x for x in rows if x[1] == sel]
        w(f"## {title} {len(part)}건")
        for s, r, g, a in part:
            w(f"  [{'·'.join(a) or '그 밖'}] {show(s)} | {', '.join(sorted(srcs.get(s, ['탐침'])))}")
        w("")
    open(dest, "w", encoding="utf-8").write("\n".join(L) + "\n")
    print(f"population {len(base)} · differ {len(rows)} · other {len(other)} · ref-fire/go-not outside B1 {len(ref_only_not_b1)}")


if __name__ == "__main__":
    main()
