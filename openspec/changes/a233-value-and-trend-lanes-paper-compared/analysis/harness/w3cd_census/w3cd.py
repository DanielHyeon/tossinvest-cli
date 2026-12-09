#!/usr/bin/env python3
# a233 W3c-D 실행기 — 실제 공시 감사의견 수집(collect) · 세기(census) · 수집기 자체 시험(selftest).
# 방법(Manager 하네스 w3ca5c_verdicts/manager_verdicts.py 와 같음): `git archive <ref> tools/a233-lane-paper-compare` 를
#   호스트 워크트리의 tools/a233-w3cd-<pid>/ 에 풀고, 같은 폴더의 zz_w3cd_test.go 를 넣어 메모리 상한 안에서 `go test -run` 하나만 돌림.
#   끝나면 사본 삭제 · 호스트 git status · HEAD 불변 단언. 호스트 · 경로는 이 파일 위치에서 유도함(다른 워크트리로 옮겨도 돎).
# 실호출은 `collect --live` 와 환경변수 W3CD_LIVE=1 이 둘 다 있을 때만 — 하나라도 없으면 가짜 전송(픽스처)으로 돎.
# 파이썬 표준 라이브러리만 씀. 사용법은 README.md.
import argparse, base64, collections, glob, json, os, re, shutil, subprocess, sys, tempfile, time, unicodedata

HERE = os.path.dirname(os.path.abspath(__file__))
TOOL = "tools/a233-lane-paper-compare"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
DEFAULT_STORE = os.path.join(os.path.expanduser("~"), ".local", "share", "tossos-a233-w3cd")
DEFAULT_OUT = os.path.normpath(os.path.join(HERE, "..", "..", "measurements", "w3cd-real-opinion-census.txt"))
DEFAULT_FAKE = os.path.join(HERE, "fake_fixture.json")
YEAR = 2025


def host_root():
    return subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], check=True, capture_output=True, text=True).stdout.strip()


def live_on(flag, environ):
    """실호출 스위치 — 인자 --live 와 W3CD_LIVE=1 둘 다 있어야 참."""
    return bool(flag) and environ.get("W3CD_LIVE") == "1"


def go_env(base, live):
    """go test 에 넘길 환경. 가짜 모드면 W3CD_LIVE_ARG 를 지워 Go 쪽도 가짜로 돎(두 겹)."""
    env = {k: v for k, v in base.items() if k != "W3CD_LIVE_ARG"}
    if live:
        env["W3CD_LIVE_ARG"] = "--live"
        # OpenDART 가 Go 기본 TLS 설정을 handshake failure 로 끊음 — RSA 키 교환을 켜야 200(Manager 실측 2026-12-09 20:17 KST, go1.26.5).
        # live 에서만 켬. 도구 생산 코드는 고치지 않음(5.2 첫 실호출 문제로 Manager 가 따로 보고).
        env["GODEBUG"] = ",".join(x for x in [base.get("GODEBUG", ""), "tlsrsakex=1"] if x)
    return env


def run_go(ref, test_re, env, capture=False):
    """도구 사본에서 시험 하나를 돌리고 rc(capture 면 (rc, 출력))를 돌려줌. 사본은 끝나면 지움."""
    root = host_root()
    git = lambda *a: subprocess.run(["git", "-C", root, *a], check=True, capture_output=True, text=True).stdout
    assert git("rev-parse", "--show-toplevel").strip() == root
    status0, head0 = git("status", "--porcelain"), git("rev-parse", "HEAD").strip()
    dst = os.path.join(root, "tools", f"a233-w3cd-{os.getpid()}")
    tmp = tempfile.mkdtemp(prefix=f"w3cd-{os.getpid()}-")
    try:
        ar = subprocess.run(["git", "-C", root, "archive", ref, TOOL], check=True, capture_output=True).stdout
        subprocess.run(["tar", "-x", "-C", tmp], input=ar, check=True)
        shutil.move(os.path.join(tmp, TOOL), dst)
        src = open(os.path.join(HERE, "zz_w3cd_test.go"), encoding="utf-8").read()
        assert src.startswith("//go:build ignore\n")
        open(os.path.join(dst, "zz_w3cd_test.go"), "w", encoding="utf-8").write(src.split("\n", 1)[1])
        cmd = MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-timeout", "0", "-v", "-run", test_re, "."]
        if capture:
            p = subprocess.run(cmd, cwd=dst, env=env, capture_output=True, text=True)
            res = (p.returncode, p.stdout + p.stderr)
        else:
            res = subprocess.run(cmd, cwd=dst, env=env).returncode
    finally:
        shutil.rmtree(dst, ignore_errors=True)
        shutil.rmtree(tmp, ignore_errors=True)
    assert git("status", "--porcelain") == status0 and git("rev-parse", "HEAD").strip() == head0, "호스트 트리가 실행 중에 바뀜"
    return res


def cmd_collect(a):
    live = live_on(a.live, os.environ)
    if a.live and not live:
        print("W3CD --live 를 받았으나 W3CD_LIVE=1 이 없음 — 가짜 전송으로 돎")
    if not a.live and os.environ.get("W3CD_LIVE") == "1":
        print("W3CD W3CD_LIVE=1 이나 --live 가 없음 — 가짜 전송으로 돎")
    max_calls = a.max_calls if a.max_calls is not None else (1 if a.stage == "list" else None)
    if max_calls is None:
        sys.exit("--max-calls 가 필요함(pilot · full)")
    if not 1 <= max_calls <= 2000:
        sys.exit(f"--max-calls {max_calls}: 1..2000 만 받음(design D3 하루 2,000)")
    env = go_env(os.environ, live)
    env.update(W3CD_STAGE=a.stage, W3CD_STORE=os.path.abspath(a.store), W3CD_MAX_CALLS=str(max_calls),
               W3CD_PILOT_N=str(a.pilot_n), W3CD_FAKE=os.path.abspath(a.fake))
    print(f"W3CD {'실호출(live)' if live else '가짜 전송(fake)'} · 단계 {a.stage} · 보관 {a.store} · 판정 사본 {a.ref}", flush=True)
    return run_go(a.ref, "^TestZZW3CDCollect$", env)


def cmd_selftest(a):
    env = go_env(os.environ, False)
    for k in [k for k in env if k.startswith("W3CD_")]:
        del env[k]
    return run_go(a.ref, "^TestZZW3CDSelf", env)


# ---------------- 세기(실호출 0 — 수집 JSONL 만 읽음) ----------------

WORDS13 = ["없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당 없음", "해당없음", "해당사항 없음", "해당사항없음", "미해당"]  # D10 95 2 확정 목록
LINEBRK = "\n\r\v\f\x85  "
DELIMS = "-–—:：−‐‑‒―"  # 대시 셋 · 쌍점(D10 93 3) 에 비슷한 글자를 넓게 더함
NEG = r"(아니|아님|않|없|못)"
NONCLEAN_WORDS = ["한정", "부적정", "의견거절", "거절"]
NAME_HINT = re.compile(r"주식회사|㈜|\(주\)|（주）")

RULES = {
    "2": "「낱말 중간 줄바꿈」 넓게: 줄바꿈(유니코드 줄 구분 전부) 바로 앞 글자가 한글이고, 줄바꿈 뒤 공백을 건너뛴 첫 글자가 한글. "
         "좁게(괄호 안 수): 줄바꿈 양옆에 공백이 전혀 없음. 문장 끝 줄바꿈(「…의견\\n특기사항」)도 넓게에 들어감 — 사람이 목록을 읽어 가름.",
    "1b": "「구두점 뒤 되받는 부정」: 쉼표 · 쌍반점 · 느낌표 · 물음표 · 말줄임 · 가운뎃점 · 빗금 뒤 20자 안(줄바꿈 · 마침표 전)에 「아니 · 아님 · 않 · 없 · 못」.",
    "1c": "「기호 뒤 부정」: 유니코드 기호(S*) · 원문자 숫자(No) 바로 뒤(공백 건너뜀)에 「아니 · 아님 · 않 · 없」.",
    "3": "「구분자 뒤 문형」: 대시 · 쌍점 류(" + DELIMS + ") 뒤 공백을 건너뛴 구절(다음 구분자 · 줄바꿈 · 마침표 · 쉼표 · 괄호 전, 15자까지). "
         "분류: 열셋 = D10 95 목록으로 시작하고 낱말 경계(끝 · 공백 · 글자 아님)로 닫힘 / 사항 없음 류 = 「…사항 없음 · 아님 · 없습니다」 / 그 밖. "
         "「한정 앞」 = 같은 줄에서 그 구분자 앞에 「한정」 이 있음.",
    "3b": "「한정」 과 구분자 사이에 글자가 낀 꼴: 같은 줄 안 「한정」 뒤 20자 안의 첫 구분자까지 사이 글자(공백 뺌)가 있음(마침표 없음). "
          "용어 꼴 = 사이가 「의견」 · 「감사의견」 으로 시작, 그 밖 꼴 = 나머지.",
    "4": "「한정(감사)의견 + 구분자 + 부정 어휘」: 「한정」 · 「감사」 · 「의견」 · 구분자 사이 공백 허용, 뒤가 열셋 목록 중 하나로 시작.",
    "5": "「쉼표 · 그 밖 문장부호 뒤 다른 절」: 같은 줄에서 「한정」 뒤에 쉼표 · 쌍반점 · 빗금 · 가운뎃점 · 느낌표 · 물음표 · 말줄임이 오고 그 뒤(공백 건너뜀)에 한글 2자 이상. "
         "(전체 수 = 「한정」 과 무관하게 그 부호 뒤 한글 2자 이상이 있는 표기)",
}

RE_NL_WIDE = re.compile(r"[가-힣][ \t　]*[" + LINEBRK + r"][\s]*[가-힣]")
RE_NL_TIGHT = re.compile(r"[가-힣][" + LINEBRK + r"][가-힣]")
RE_PUNCT_NEG = re.compile(r"[,，;；!?！？…·/][^" + LINEBRK + r".。]{0,20}?" + NEG)
DCLS = re.escape(DELIMS)
RE_LABEL = re.compile(r"한정([^" + LINEBRK + DCLS + r".。]{1,20}?)[" + DCLS + r"]")
RE_Q_NONE = re.compile(r"한정\s*(감사\s*)?의견\s*[" + DCLS + r"]\s*(" + "|".join(re.escape(w).replace(r"\ ", r"\s*") for w in sorted(WORDS13, key=len, reverse=True)) + ")")
RE_COMMA_AFTER = re.compile(r"[,，;；/·!?！？…]\s*[가-힣]{2,}")


def sym_neg(s):
    for i, ch in enumerate(s):
        if unicodedata.category(ch)[0] == "S" or unicodedata.category(ch) == "No":
            rest = s[i + 1:].lstrip(" \t　")
            if re.match(r"(아니|아님|않|없)", rest):
                return True
    return False


def delim_phrases(s):
    """구분자마다 (구분자, 뒤 구절, 분류, 한정 앞 여부)."""
    out = []
    for m in re.finditer("[" + re.escape(DELIMS) + "]", s):
        rest = s[m.end():].lstrip(" \t　")
        ph = re.split("[" + re.escape(DELIMS) + LINEBRK + r".。,，;；()（）\[\]]", rest, maxsplit=1)[0][:15].rstrip()
        line_start = max(s.rfind(c, 0, m.start()) for c in LINEBRK) + 1
        out.append((m.group(), ph, classify_phrase(ph), "한정" in s[line_start:m.start()]))
    return out


def classify_phrase(ph):
    for w in sorted(WORDS13, key=len, reverse=True):
        if ph.startswith(w):
            nxt = ph[len(w):len(w) + 1]
            if nxt == "" or nxt.isspace() or not nxt.isalpha():
                return "열셋"
    if re.match(r"^\S*사항\s*(없음|아님|없습니다)", ph):
        return "사항 없음 류"
    return "그 밖"


def label_forms(s):
    out = []
    for m in RE_LABEL.finditer(s):
        between = m.group(1)
        if between.strip(" \t　"):
            out.append(("용어 꼴" if re.match(r"[ \t　]*(감사[ \t　]*)?의견", between) else "그 밖 꼴", s[m.start():m.end() + 12]))
    return out


def comma_after_qualified(s):
    for line in re.split("[" + LINEBRK + "]", s):
        k = line.find("한정")
        if k >= 0 and RE_COMMA_AFTER.search(line, k + 2):
            return True
    return False


def norm_period(p):
    return re.sub(r"[0-9]+", "N", p)


def load_records(store):
    """회사마다 정본 줄 — 마지막 비오류 줄, 없으면 마지막 오류 줄(Manager 규칙)."""
    recs, bad = {}, 0
    path = os.path.join(store, f"audit-{YEAR}.jsonl")
    with open(path, encoding="utf-8") as f:
        for line in f:
            try:
                l = json.loads(line)
            except ValueError:
                bad += 1
                continue
            c = l.get("corp")
            if not c:
                bad += 1
            elif l.get("result") != "error" or recs.get(c, {}).get("result", "error") == "error":
                recs[c] = l
    return recs, bad


def corp_names(store, corps):
    """회사명 가림용 — 도구 캐시 원문(cache/opendart_audit_<corp>_2025_11011_d*.json)의 corp_name. 저장소 산출물에는 싣지 않음."""
    names = {}
    for c in corps:
        for p in sorted(glob.glob(os.path.join(store, "cache", f"opendart_audit_{c}_{YEAR}_11011_d*.json"))):
            try:
                body = json.loads(base64.b64decode(json.load(open(p, encoding="utf-8"))["body"]))
                n = (body.get("list") or [{}])[0].get("corp_name", "")
            except (ValueError, KeyError, OSError, IndexError, AttributeError):
                continue
            if len(n) >= 2:
                names[c] = n
    return names


def go_classify(ref):
    def classify(opinions, periods, audits):
        tmp = tempfile.mkdtemp(prefix=f"w3cd-cls-{os.getpid()}-")
        try:
            fin, fout = os.path.join(tmp, "in.json"), os.path.join(tmp, "out.json")
            json.dump({"opinions": opinions, "periods": periods, "audits": audits}, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
            env = go_env(os.environ, False)
            env.update(W3CD_CLASSIFY_IN=fin, W3CD_CLASSIFY_OUT=fout)
            rc, out = run_go(ref, "^TestZZW3CDClassify$", env, capture=True)
            if rc != 0 or not os.path.exists(fout):
                sys.exit(f"판정 사본 go test rc {rc}\n{out[-3000:]}")
            r = json.load(open(fout, encoding="utf-8"))
            return r["opinions"] or [], r["periods"] or [], r["verdicts"] or []
        finally:
            shutil.rmtree(tmp, ignore_errors=True)
    return classify


def show_verdict(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r}]"}[o]


def census(recs, names, classify, ref_label, store_label, bad_lines=0):
    """보고서 글(저장소용 — 식별자 없음)과 표기 → 접수번호 대조표(저장소 밖용)를 돌려줌."""
    ok = {c: l for c, l in recs.items() if l.get("result") == "ok" and l.get("audit")}
    rows = [(c, r) for c, l in ok.items() for r in (l["audit"].get("rows") or [])]
    opinions = sorted({r["opinion"] for _, r in rows if r.get("opinion") is not None})
    periods = sorted({r.get("period", "") for _, r in rows})
    corps_ok = sorted(ok)
    v_op, v_per, v_co = classify(opinions, periods, [ok[c]["audit"] for c in corps_ok])
    V = dict(zip(opinions, (tuple(x) for x in v_op)))
    CUR = dict(zip(periods, v_per))
    CO = dict(zip(corps_ok, v_co))

    # 가림: 그 회사의 회사명 → ‹회사명›, 모든 식별자(고유번호 · 종목코드 · 접수번호) → ‹식별자›
    ids = set()
    for c, l in recs.items():
        ids.update(x for x in [c, l.get("stock"), (l.get("audit") or {}).get("filing_id")] if x)
    disp = {}

    def red(s, corp):
        if s not in disp:
            d = s
            if names.get(corp):
                d = d.replace(names[corp], "‹회사명›")
            for i in ids:
                if i in d:
                    d = d.replace(i, "‹식별자›")
            disp[s] = d
        return disp[s]

    src = collections.defaultdict(set)  # (종류, 원문) → 접수번호
    cur, oth = collections.Counter(), collections.Counter()
    cur_null = oth_null = 0
    first_corp = {}
    for c, r in rows:
        op = r.get("opinion")
        fid = ok[c]["audit"].get("filing_id", "")
        is_cur = CUR.get(r.get("period", ""), False)
        if op is None:
            cur_null += is_cur
            oth_null += not is_cur
            continue
        first_corp.setdefault(op, c)
        (cur if is_cur else oth)[op] += 1
        src[("opinion", op)].add(fid)
    J = lambda s: json.dumps(red(s, first_corp.get(s, "")), ensure_ascii=False)
    hint = lambda s: "  ⚠회사명?" if NAME_HINT.search(red(s, first_corp.get(s, ""))) else ""

    out = []
    w = out.append
    n_ok = len(ok)
    res = collections.Counter(l.get("result") for l in recs.values())
    fetched = sorted(l.get("fetched_at", "") for l in recs.values() if l.get("fetched_at"))
    w("# a233 W3c-D — 실제 OpenDART 사업보고서 감사의견 표기 세기")
    w(f"# 판정 기준 리비전: {ref_label} · 수집 파일: {store_label}/audit-{YEAR}.jsonl · 생성 {time.strftime('%Y-%m-%d %H:%M %Z')}")
    w("# 이 표는 수집한 실제 공시 표기다(시험 픽스처 아님). 회사명 · 종목코드 · 고유번호 · 접수번호는 싣지 않음 — 표기 → 접수번호 대조표는 저장소 밖(census-sources.jsonl).")
    w("# 「0」 은 「없음」 이 아니라 「수집한 N건에서 0」 이다. 문자열은 JSON 문자열(줄바꿈이 \\n 으로 보임). ⚠회사명? 표시 줄은 커밋 전 사람이 확인.")
    w("")
    w("## 1) 수집 범위")
    w(f"- 회사(고유번호) {len(recs)} · 사업연도 {YEAR} · 사업보고서 11011 · 수집 시각 {fetched[0] if fetched else '-'} ~ {fetched[-1] if fetched else '-'}")
    w(f"- 결과(회사마다 정본 줄 — 마지막 비오류 줄): " + " · ".join(f"{k} {v}" for k, v in sorted(res.items())) + f" · 깨진 줄 {bad_lines}")
    reasons = collections.Counter(re.sub(r"\s+", " ", l.get("reason", "")) for l in recs.values() if l.get("result") == "error")
    w(f"- 실패 사유(오류 정본 줄 {sum(reasons.values())}):" + ("" if reasons else " 0"))
    for k, v in reasons.most_common():
        w(f"    {v:5d}  {json.dumps(red(k, ''), ensure_ascii=False)}")
    w(f"- 의견 행: 정상 회사 {n_ok} 의 행 {len(rows)} · 당기 행 {sum(cur.values()) + cur_null}(의견 null {cur_null}) · 당기 밖 행 {sum(oth.values()) + oth_null}(null {oth_null})")
    w("")

    def dist(counter):
        by = collections.defaultdict(lambda: [0, 0])
        for s, k in counter.items():
            key = show_verdict(V[s])
            by[key][0] += k
            by[key][1] += 1
        return by

    w("## 2) 당기 의견 행의 판정 분포(dartAuditClassify — 행 수 · 고유 표기 수)")
    for k, (rows_n, uniq) in sorted(dist(cur).items(), key=lambda x: -x[1][0]):
        w(f"    {k:40s} 행 {rows_n:6d} · 고유 {uniq}")
    w(f"    {'의견 null(키 없음 — 확인불가[audit_opinion_absent])':40s} 행 {cur_null:6d}")
    co = collections.Counter(show_verdict((v["outcome"], v.get("nonclean_word", ""), v.get("unconfirmed", ""))) for v in CO.values())
    w("- 회사 단위(dartAuditCurrentVerdict — 당기 행 전부): " + " · ".join(f"{k} {v}" for k, v in co.most_common()))
    w("")

    def items(title, rule_key, pred, extra=None):
        hit = collections.Counter({s: k for s, k in cur.items() if pred(s)})
        w(f"## {title}")
        w(f"- 규칙: {RULES[rule_key]}")
        w(f"- 당기 표기 {len(cur)} 고유 · {sum(cur.values())} 행 가운데: 고유 {len(hit)} · 행 {sum(hit.values())}" + (f" · {extra(hit)}" if extra else ""))
        for s, k in hit.most_common():
            w(f"    {k:5d}  {show_verdict(V[s]):32s} {J(s)}{hint(s)}")
        w("")

    items("3) 셀 것 1·2 — 낱말 중간 줄바꿈(D10 91 ③ · 93 4)", "2", lambda s: bool(RE_NL_WIDE.search(s)),
          lambda h: f"좁게 고유 {sum(1 for s in h if RE_NL_TIGHT.search(s))} · 「한정」 이 든 것 고유 {sum(1 for s in h if '한정' in s)}")
    items("4) 셀 것 1 — 구두점 뒤 되받는 부정(D10 91 ③)", "1b", lambda s: bool(RE_PUNCT_NEG.search(s)),
          lambda h: f"「한정」 이 든 것 고유 {sum(1 for s in h if '한정' in s)}")
    items("5) 셀 것 1 — 기호 뒤 부정(D10 91 ③)", "1c", sym_neg, lambda h: f"「한정」 이 든 것 고유 {sum(1 for s in h if '한정' in s)}")

    w("## 6) 셀 것 3 — 구분자 뒤 문형(D10 94 7 · 95 2)")
    w(f"- 규칙: {RULES['3']}")
    ph = collections.defaultdict(lambda: [0, 0])
    for s, k in cur.items():
        for d, p, cat, q in delim_phrases(s):
            key = (cat, d, p)
            ph[key][0] += k
            ph[key][1] += k if q else 0
    cats = collections.Counter()
    for (cat, _, _), (n, _) in ph.items():
        cats[cat] += n
    w(f"- 당기 행에서 구분자 {sum(cats.values())} 자리: " + (" · ".join(f"{c} {n}" for c, n in cats.most_common()) or "0") + " (열셋 밖 「그 밖」 이 목록을 늘릴 후보 — D10 95 늘리는 규칙으로 사람이 가름)")
    for (cat, d, p), (n, q) in sorted(ph.items(), key=lambda x: (x[0][0], -x[1][0])):
        w(f"    {cat:8s} 자리 {n:5d} · 한정 앞 {q:4d}  {json.dumps(d + ' ' + red(p, ''), ensure_ascii=False)}")
    w("")

    w("## 7) 셀 것 3b — 「한정」 과 구분자 사이에 글자가 낀 꼴(W3c-A6 적대 리뷰 · D10 96)")
    w(f"- 규칙: {RULES['3b']}")
    lf = collections.defaultdict(collections.Counter)
    for s, k in cur.items():
        for form, _ in label_forms(s):
            lf[form][s] += k
    for form in ["용어 꼴", "그 밖 꼴"]:
        h = lf[form]
        w(f"- {form}: 고유 {len(h)} · 행 {sum(h.values())}")
        for s, k in h.most_common():
            w(f"    {k:5d}  {show_verdict(V[s]):32s} {J(s)}{hint(s)}")
    w("")
    items("8) 셀 것 4 — 「한정의견: 해당사항 없음」 류(D10 94 — 한정이 있었다는 뜻이면 원문 · 출처와 함께 먼저 보고)", "4", lambda s: bool(RE_Q_NONE.search(s)))
    items("9) 셀 것 5 — 쉼표 · 그 밖 문장부호 뒤 다른 절(D10 93 2 · 5)", "5", comma_after_qualified,
          lambda h: f"전체(「한정」 무관) 고유 {sum(1 for s in cur if RE_COMMA_AFTER.search(s))}")

    # 7(추가) 당기 행 구성
    w("## 10) 당기 행 구성(Manager 추가 7) — 회사 단위, 판정은 dartAuditCurrentVerdict")
    comp = collections.defaultdict(collections.Counter)
    combos = collections.Counter()
    for c in corps_ok:
        cr = [r.get("opinion") for r in ok[c]["audit"].get("rows") or [] if CUR.get(r.get("period", ""), False)]
        n, nulls = len(cr), sum(o is None for o in cr)
        if n == 0:
            kind = "당기 행 0"
        elif nulls == n:
            kind = f"당기 {n} · 전부 null"
        elif nulls:
            kind = f"당기 {n} · 일부만 의견 있음"
        elif len(set(cr)) > 1:
            kind = f"당기 {n} · 서로 다름"
            combos[tuple(sorted(cr))] += 1
        else:
            kind = f"당기 {n} · 같음"
        v = CO[c]
        comp[kind][show_verdict((v["outcome"], v.get("nonclean_word", ""), v.get("unconfirmed", "")))] += 1
    rc = collections.Counter(len([r for r in ok[c]["audit"].get("rows") or [] if CUR.get(r.get("period", ""), False)]) for c in corps_ok)
    w("- 당기 행 수별 회사: " + (" · ".join(f"{k}행 {v}" for k, v in sorted(rc.items())) or "0"))
    for kind, vc in sorted(comp.items()):
        w(f"    {kind:24s} 회사 {sum(vc.values()):5d}  → " + " · ".join(f"{k} {v}" for k, v in vc.most_common()))
    w(f"- 「서로 다름」 조합 {len(combos)}:")
    for combo, k in combos.most_common():
        w(f"    {k:5d}  " + " + ".join(J(s) for s in combo))
    w("")

    # 8(추가) 의견 밖 세 필드
    w("## 11) 의견 밖 세 필드(Manager 추가 8 — 당기 행, special · emphasis · key_audit)")
    for fld in ["special", "emphasis", "key_audit"]:
        fc, fv = collections.Counter(), collections.defaultdict(collections.Counter)
        for c in corps_ok:
            v = CO[c]
            for r in ok[c]["audit"].get("rows") or []:
                if CUR.get(r.get("period", ""), False):
                    val = r.get(fld) or ""
                    first_corp.setdefault(val, c)
                    fc[val] += 1
                    src[(fld, val)].add(ok[c]["audit"].get("filing_id", ""))
                    fv[val][show_verdict((v["outcome"], v.get("nonclean_word", ""), v.get("unconfirmed", "")))] += 1
        w(f"- {fld}: 고유 {len(fc)} · 상위 50")
        for s, k in fc.most_common(50):
            w(f"    {k:5d}  {J(s)}{hint(s)}")
        hits = [s for s in fc if any(x in s for x in NONCLEAN_WORDS)]
        w(f"  {fld} 에 「한정 · 부적정 · 의견거절 · 거절」 이 든 표기 전부 {len(hits)}(오른쪽은 그 회사들의 당기 판정):")
        for s in sorted(hits, key=lambda s: -fc[s]):
            w(f"    {fc[s]:5d}  {J(s)}{hint(s)}  ← " + " · ".join(f"{k} {v}" for k, v in fv[s].most_common()))
    w("")

    # 9(추가) 기간 표기 꼴
    w("## 12) 기간 표기 꼴(Manager 추가 9 — 숫자는 N 으로, 당기 표지 판정은 dartAuditIsCurrent)")
    pf = collections.Counter()
    for _, r in rows:
        pf[(norm_period(r.get("period", "")), CUR.get(r.get("period", ""), False))] += 1
    for (p, isc), k in pf.most_common():
        w(f"    {k:6d}  {'당기' if isc else '당기 아님':6s} {json.dumps(p, ensure_ascii=False)}")
    absent = [c for c in corps_ok if CO[c].get("unconfirmed") == "audit_current_row_absent"]
    w(f"- audit_current_row_absent 회사 {len(absent)} · 그 회사들의 기간 표기:")
    ap = collections.Counter(norm_period(r.get("period", "")) for c in absent for r in ok[c]["audit"].get("rows") or [])
    for p, k in ap.most_common():
        w(f"    {k:5d}  {json.dumps(p, ensure_ascii=False)}")
    w("")

    def full_list(title, pred, top=None):
        hit = collections.Counter({s: k for s, k in cur.items() if pred(V[s])})
        w(f"## {title} — 고유 {len(hit)} · 행 {sum(hit.values())}" + (f" · 상위 {top}" if top else " · 전 목록(건수 내림차순)"))
        for s, k in hit.most_common(top):
            w(f"    {k:5d}  {show_verdict(V[s]):32s} {J(s)}{hint(s)}")
        w("")

    full_list("13) 확인 불가 당기 표기", lambda v: v[0] == "unconfirmed")
    full_list("14) 비적정 당기 표기", lambda v: v[0] == "nonclean")
    full_list("15) 통과 당기 표기", lambda v: v[0] == "pass", top=30)
    only = collections.Counter({s: k for s, k in oth.items() if s not in cur})
    w(f"## 16) 당기 밖 행에만 있는 고유 표기 — 고유 {len(only)} · 행 {sum(only.values())}(분포에 섞지 않음)")
    for s, k in only.most_common():
        w(f"    {k:5d}  {show_verdict(V[s]):32s} {J(s)}{hint(s)}")
    text = "\n".join(out) + "\n"
    # 다른 회사 표기 · 구분자 구절에 든 회사명도 가림 — 3자 이상만(2자 이름은 흔한 낱말과 겹쳐 경고로만, cmd_census)
    for n in sorted({n for n in names.values() if len(n) >= 3}, key=len, reverse=True):
        text = text.replace(n, "‹회사명›")

    left = [i for i in ids if i in text]
    assert not left, f"식별자 {len(left)} 개가 산출물에 남음"
    sources = [{"kind": k, "text": s, "filings": sorted(f for f in fs if f)} for (k, s), fs in sorted(src.items())]
    return text, sources


def cmd_census(a):
    recs, bad = load_records(a.store)
    names = corp_names(a.store, recs)
    root = host_root()
    sha = subprocess.run(["git", "-C", root, "rev-parse", "--short=9", a.ref], check=True, capture_output=True, text=True).stdout.strip()
    store_label = a.store.replace(os.path.expanduser("~"), "~", 1)
    text, sources = census(recs, names, go_classify(a.ref), f"{a.ref} ({sha})", store_label, bad)
    leaked = sorted({n for n in names.values() if n in text})
    if leaked:
        # 자기 표기 안의 자기 이름은 가렸음 — 남은 것은 다른 회사 표기에 든 이름이거나 흔한 낱말과 같은 이름
        print(f"W3CD 경고: 회사명 {len(leaked)} 개가 산출물 글자에 남음(다른 회사 표기 · 흔한 낱말일 수 있음) — 커밋 전 확인. 목록은 저장소 밖 census-name-hits.json")
        json.dump(leaked, open(os.path.join(a.store, "census-name-hits.json"), "w", encoding="utf-8"), ensure_ascii=False)
    os.makedirs(os.path.dirname(os.path.abspath(a.out)), exist_ok=True)
    open(a.out, "w", encoding="utf-8").write(text)
    sp = a.sources or os.path.join(a.store, "census-sources.jsonl")
    with open(sp, "w", encoding="utf-8") as f:
        for s in sources:
            f.write(json.dumps(s, ensure_ascii=False) + "\n")
    os.chmod(sp, 0o600)
    print(f"W3CD census: 회사 {len(recs)} → {a.out} · 대조표(저장소 밖) {sp}")
    return 0


def main(argv=None):
    p = argparse.ArgumentParser(description="a233 W3c-D 수집 · 세기 실행기(README.md)")
    sub = p.add_subparsers(dest="cmd", required=True)
    c = sub.add_parser("collect")
    c.add_argument("stage", choices=["list", "pilot", "full"])
    c.add_argument("--max-calls", type=int, help="이번 실행 호출 상한(1..2000, 재시도 포함). list 는 기본 1, pilot · full 은 필수")
    c.add_argument("--pilot-n", type=int, default=30)
    c.add_argument("--store", default=DEFAULT_STORE)
    c.add_argument("--ref", default="HEAD", help="도구 사본을 풀 리비전")
    c.add_argument("--live", action="store_true", help="W3CD_LIVE=1 과 함께일 때만 실호출")
    c.add_argument("--fake", default=DEFAULT_FAKE, help="가짜 전송 픽스처(가짜 모드에서만 씀)")
    s = sub.add_parser("census")
    s.add_argument("--store", default=DEFAULT_STORE)
    s.add_argument("--ref", default="HEAD", help="판정할 도구 리비전(예: feat/a233-w3c-a6-delimiter-and-unread)")
    s.add_argument("--out", default=DEFAULT_OUT)
    s.add_argument("--sources", help="표기 → 접수번호 대조표(기본: <store>/census-sources.jsonl — 저장소 밖)")
    t = sub.add_parser("selftest")
    t.add_argument("--ref", default="HEAD")
    a = p.parse_args(argv)
    return {"collect": cmd_collect, "census": cmd_census, "selftest": cmd_selftest}[a.cmd](a)


if __name__ == "__main__":
    sys.exit(main())
