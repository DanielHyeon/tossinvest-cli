#!/usr/bin/env python3
# a233 W3c-A4 픽스처 전수 판정 diff(W3c-A3 하네스 ../w3ca3_verdicts/fixture_verdicts.py 를 다섯 열 + 규칙별 되돌림 열로 늘림 — 같은 모집단 뽑기 · 같은 사본 규칙).
# 모집단은 손으로 고르지 않음:
#   (1) 시험이 실제로 감사의견 해석기에 넣는 문자열 — 작업 트리 패키지 사본에서 dartAuditClassify(*op) · dartAuditStrip(raw) 입구에 기록 줄을 넣고 패키지 시험 전부를 돌려 모음
#   (2) testdata/ 의 모든 .json 에서 키 「adt_opinion」 의 문자열 값   (3) 아래 PROBES(모집단 밖 탐침 — 실측만)
# 판 다섯: d99cae19d(W3c-A 전) · f57b3badb(W3c-A) · eeb7b106b(W3c-A2) · 68e174a96(W3c-A3) · after(작업 트리 = W3c-A4).
# 규칙별 되돌림(ablation): 작업 트리 사본에서 W3c-A4 규칙 하나만 A3 동작으로 되돌려 같은 모집단을 판정 — A3 → A4 로 바뀐 문장마다 「되돌리면 A3 판정이 돌아오는 규칙」 을 이름으로 적음.
#   전부 되돌린 열(ALL)은 A3 열과 같아야 함(되돌림이 A3 를 충실히 재현하는지의 대조 — 다르면 머리에 적음).
# 실험 열: 뒤 표지 규칙 삭제(브리프 「삭제해 보고 모집단 판정 변화가 0 이면 삭제」) · 용어 꼴 갈래 통째 삭제(두 대안 측정, ../../measurements/w3ca4-term-rule-alternatives.txt).
# 사본은 tools/a233-w3ca4-<용도>-<pid>/ 에만 만들고 끝나면 지움. go test 는 메모리 상한 6G cgroup 에서만 돎(2026-12-08 호스트 OOM 재발 방지).
# 실호출 0: 시험은 testdata · 합성 입력 · 가짜 전송 · 가짜 시계만 씀.
# 실행: python3 -I <this> <판정표 출력> <두 대안 출력>   (저장소 루트는 이 파일 위치에서 git 으로 유도; 중간 결과는 ../../../../../../../.scratch-w3ca4/verdicts-cache.json)
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time, unicodedata

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
PID = os.getpid()
SCRATCH = os.path.join(os.path.dirname(ROOT), ".scratch-w3ca4")
CACHE = os.path.join(SCRATCH, "verdicts-cache.json")
REVS = [("d99cae19d", "d99cae19d"), ("f57b3badb", "f57b3badb"), ("eeb7b106b", "eeb7b106b"), ("A3", "68e174a96"), ("A4", None)]  # None = 작업 트리
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

# 규칙별 되돌림 — (이름, [(옛 글자열, 새 글자열)]) — 작업 트리 opendart_audit.go 에 적용(앵커가 정확히 한 번 나와야 함)
SCOPE_LOOP = "\t\tif strings.HasPrefix(rest, s) {\n\t\t\treturn false\n"
TERM_LOOP = "\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditDeniedBy(rs, j, dartAuditQualifiedDenials)\n"
ABLATIONS = [
    ("R1", [("unicode.Is(unicode.Pe, r) && r != '」'", "unicode.Is(unicode.Pe, r)")]),
    ("R3", [('var dartAuditEmphasisNegation = []string{"강조사항없", "강조사항아님", "강조사항아니"}', "var dartAuditEmphasisNegation = []string{}")]),
    ("R4", [("\tif a.pos == nil || j > a.end {\n", "\tif true {\n"),
            ("for end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {", "for end < min(len(rs), i+dartAuditNegationWindow) && !dartAuditClauseStop(rs[end]) && !nl[end] {")]),
    ("R5", [('var dartAuditDoubleNegation = []string{"않을수없", "않으면안"}', "var dartAuditDoubleNegation = []string{}")]),
    ("아님", [('dartAuditNegationAfter  = []string{"아니", "아님", "없", "않"}', 'dartAuditNegationAfter  = []string{"아니", "없", "않"}')]),
    ("앞 표지 삭제", [(SCOPE_LOOP, "\t\tif strings.HasPrefix(rest, s) || strings.HasSuffix(string(rs[max(i-4, 0):i]), s) {\n\t\t\treturn false\n")]),
    ("용어 꼴 예외", [('var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음"}', "var dartAuditQualifiedDenials = []string{dartAuditTermDenial}")]),
]
EXPERIMENTS = [
    ("뒤 표지 삭제", [(SCOPE_LOOP, "\t\tif false && strings.HasPrefix(rest, s) {\n\t\t\treturn false\n")]),
    ("용어 갈래 없음", [(TERM_LOOP, "\t\tif false && strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditDeniedBy(rs, j, dartAuditQualifiedDenials)\n")]),
]
RULES = [n for n, _ in ABLATIONS]

CAPTURE_GO = open(os.path.join(HERE, "..", "w3ca3_verdicts", "fixture_verdicts.py"), encoding="utf-8").read().split("CAPTURE_GO = '''", 1)[1].split("'''", 1)[0].replace("\\\\n", "\\n")
DUMP_TEST_GO = open(os.path.join(HERE, "..", "w3ca3_verdicts", "fixture_verdicts.py"), encoding="utf-8").read().split("DUMP_TEST_GO = '''", 1)[1].split("'''", 1)[0]

# 「한정」 자리마다 판정 근거(A4 작업 트리 사본 전용): 갈래 · 부정 여부 · 앞 창 글자 · 「한」 부터 절 끝(최대 60자)
EVIDENCE_TEST_GO = '''package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestZZW3ca4Evidence(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("W3CA2_IN"))
	if err != nil {
		t.Fatal(err)
	}
	var in []string
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	out := make([][][4]string, len(in))
	for x, s := range in {
		rs, _, nl := dartAuditStrip(s)
		var after dartAuditAfterWindow
		ev := [][4]string{}
		for i := 0; i+2 <= len(rs); i++ {
			if string(rs[i:i+2]) != dartAuditQualifiedWord {
				continue
			}
			j := i + 2
			neg := dartAuditNegated(rs, nl, i, j, &after)
			rest := string(rs[j:min(j+4, len(rs))])
			kind := "일반"
			for _, sc := range dartAuditQualifiedScopes {
				if strings.HasPrefix(rest, sc) {
					kind = "뒤표지"
				}
			}
			if kind == "일반" {
				for _, tm := range dartAuditQualifiedTerms {
					if strings.HasPrefix(rest, tm) {
						kind = "용어"
					}
				}
			}
			lo := max(j-dartAuditNegationWindow, 0)
			for k := i - 1; k >= lo; k-- {
				if dartAuditClauseStop(rs[k]) || nl[k+1] {
					lo = k + 1
					break
				}
			}
			end := j
			for end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {
				end++
			}
			n := "발동"
			if neg {
				n = "부정"
			}
			ev = append(ev, [4]string{kind, n, string(rs[lo:i]), string(rs[i:min(end, i+60)])})
		}
		out[x] = ev
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("W3CA4_EV_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
'''

HOOKS = [
    ("func dartAuditClassify(op *string) (out DartAuditOutcome, word, reason string) {\n",
     "func dartAuditClassify(op *string) (out DartAuditOutcome, word, reason string) {\n\tif op != nil {\n\t\tw3ca2Capture(\"classify\", *op)\n\t}\n"),
    ("func dartAuditStrip(raw string) (rs []rune, at []int, nl []bool) {\n",
     "func dartAuditStrip(raw string) (rs []rune, at []int, nl []bool) {\n\tw3ca2Capture(\"strip\", raw)\n"),
]
GLOSS_RE = re.compile("한정[ \t　]*[(（][ \t　]*限定[ \t　]*[)）]")
NEGATORS = ["아니", "아님", "없", "않"]  # A4 뒤 창 낱말(근거 표시용 — 판정은 Go 열)
EMPH = ["강조사항없", "강조사항아님", "강조사항아니"]

# 탐침(모집단 밖 — 실측만). A3 탐침 21 그대로 + W3c-A4 브리프가 「재기만 하고 보고」 하라고 한 꼴.
PROBES = [
    "적정의견. 한정(限定)의견 없음", "적정의견. 한정의견 없음", "적정의견.한정(限定) 의견 없음", "한정(限定)감사의견 없음", "한정(限定)의견이 아님",
    "적정(연결), 한정(限定) - 해당 없음", "적정 의견, 한정 - 해당 없음", "한정(限定)되는 것으로 해석되지 않습니다", "한정되는 것으로 해석되지 않습니다",
    "한정︵限定︶되지 않습니다", "한정﹙限定﹚되지 않습니다", "한정⁽限定⁾되지 않습니다", "적정의견. 한정(限定)되지 않습니다. (연결)",
    "비한정(限定) 의견", "비한정 의견", "적정의견. 비한정(限定)되지 않습니다", "적정의견. 비한정되지 않습니다", "적정(限定)의견", "부적정(限定)", "의견(限定) 적정",
    "적정의견. 한정(限定)(限定)되지 않습니다",
    # W3c-A4
    "한정(限定) 의견을 표명하지 않았습니다",  # A11 — 시험하지 않음, 실측만(브리프: Go 는 발동)
    "적정의견. 한정의견 없습니다", "적정의견. 한정의견 해당사항 없음", "적정의견. 한정의견 없지 않음",  # 예외가 아닌 꼴(D10 89 — 재기만)
    "적정의견. 감사범위를 한정하지 아니할 수 없었습니다",  # 목록 밖 이중 부정(R5 는 둘뿐)
    "적정의견. 한정 - 강조사항없지않음",  # 선삭제 뒤 꼬리
    "적정의견. 한정의견 해당없음", "적정의견. 한정의견이 없음", "적정의견. 한정의견 - 없음",
    "적정의견. 한정 - 특기사항 없음",  # 다른 명사구의 부정어
    "한정의견 없음", "한정의견 아님",  # 「적정」 없음 → 확인 불가 쪽
]


def sh(cmd, **kw):
    return subprocess.run(cmd, capture_output=True, text=True, **kw)


def sha(path):
    return hashlib.sha256(open(path, "rb").read()).hexdigest()


def go_test(cwd, env, run=None):
    cmd = MEMCAP + ["rtk", "proxy", "go", "test", "-count=1"] + (["-run", run] if run else []) + ["."]
    r = sh(cmd, cwd=cwd, env={**os.environ, **env}, timeout=1800)
    out = r.stdout + r.stderr
    if "signal: killed" in out or "[build failed]" in out or "[setup failed]" in out or re.search(r"^panic: ", out, re.M):
        sys.exit(f"go test in {cwd} did not run cleanly:\n{out[-3000:]}")
    return r.returncode, out


def patch(path, pairs):
    s = open(path, encoding="utf-8").read()
    for old, new in pairs:
        assert s.count(old) == 1, f"anchor not unique in {path}: {old!r} ({s.count(old)})"
        s = s.replace(old, new, 1)
    open(path, "w", encoding="utf-8").write(s)


def capture():
    cap = os.path.join(ROOT, "tools", f"a233-w3ca4-capture-{PID}")
    log = os.path.join(SCRATCH, f"capture-{PID}.jsonl")
    shutil.copytree(PKG, cap)
    try:
        patch(os.path.join(cap, "opendart_audit.go"), HOOKS)
        open(os.path.join(cap, "zz_w3ca2_capture.go"), "w", encoding="utf-8").write(CAPTURE_GO)
        rc, out = go_test(cap, {"W3CA2_CAPTURE": log})
        fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
        rows = [json.loads(l) for l in open(log, encoding="utf-8")]
    finally:
        shutil.rmtree(cap, ignore_errors=True)
        if os.path.exists(log):
            os.remove(log)
    return rc, fails, rows


def testdata_opinions():
    found = []
    td = os.path.join(PKG, "testdata")

    def walk(v, rel):
        if isinstance(v, dict):
            for k, x in v.items():
                if k == "adt_opinion" and isinstance(x, str):
                    found.append(("testdata", rel, x))
                else:
                    walk(x, rel)
        elif isinstance(v, list):
            for x in v:
                walk(x, rel)

    for dp, _, fs in os.walk(td):
        for f in sorted(fs):
            if f.endswith(".json"):
                fp = os.path.join(dp, f)
                walk(json.load(open(fp, encoding="utf-8")), os.path.relpath(fp, PKG))
    return found


def classify(name, rev, patches, pop, evidence=False):
    ver = os.path.join(ROOT, "tools", f"a233-w3ca4-verdicts-{PID}")
    inp, outp, evp = (os.path.join(SCRATCH, f"{k}-{PID}.json") for k in ("pop", "out", "ev"))
    try:
        if rev is None:
            shutil.copytree(PKG, ver)
        else:
            os.makedirs(ver)
            tar = subprocess.run(["git", "-C", ROOT, "archive", "--format=tar", f"{rev}:tools/a233-lane-paper-compare"],
                                 capture_output=True, check=True).stdout
            with tarfile.open(fileobj=io.BytesIO(tar)) as t:
                t.extractall(ver, filter="data")
        if patches:
            patch(os.path.join(ver, "opendart_audit.go"), patches)
        audit_sha = sha(os.path.join(ver, "opendart_audit.go"))
        open(os.path.join(ver, "zz_w3ca2_dump_test.go"), "w", encoding="utf-8").write(DUMP_TEST_GO)
        if evidence:
            open(os.path.join(ver, "zz_w3ca4_evidence_test.go"), "w", encoding="utf-8").write(EVIDENCE_TEST_GO)
        json.dump(pop, open(inp, "w", encoding="utf-8"), ensure_ascii=False)
        rc, out = go_test(ver, {"W3CA2_IN": inp, "W3CA2_OUT": outp, "W3CA4_EV_OUT": evp}, run="^TestZZW3ca")
        if rc != 0:
            sys.exit(f"dump failed for {name}:\n{out[-2000:]}")
        res = json.load(open(outp, encoding="utf-8"))
        ev = json.load(open(evp, encoding="utf-8")) if evidence else None
    finally:
        shutil.rmtree(ver, ignore_errors=True)
        for f in (inp, outp, evp):
            if os.path.exists(f):
                os.remove(f)
    print(f"  classified {name}: {len(res)}", file=sys.stderr)
    return audit_sha, res, ev


def collect():
    os.makedirs(SCRATCH, exist_ok=True)
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3ca")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale}")
    pkg_before = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    rc, fails, rows = capture()
    td = testdata_opinions()
    srcs, entries = {}, {}
    for entry, src, raw in rows:
        srcs.setdefault(raw, set()).add(src)
        entries.setdefault(raw, set()).add(entry)
    for _, rel, raw in td:
        srcs.setdefault(raw, set()).add(rel)
        entries.setdefault(raw, set()).add("testdata")
    pop = sorted(srcs)
    base = pop + [p for p in PROBES if p not in srcs]
    probes_in_pop = [p for p in PROBES if p in srcs]
    pa = [(s, GLOSS_RE.sub("한정", s)) for s in base if GLOSS_RE.search(s)]
    pa = [(s, p) for s, p in pa if not GLOSS_RE.search(p)]
    pb = [(s, s.replace("한정", "한정(限定)")) for s in base if "한정" in s and not GLOSS_RE.search(unicodedata.normalize("NFKC", s))]
    extra = sorted(({p for _, p in pa} | {p for _, p in pb}) - set(base))  # 모집단에 이미 있는 짝은 두 번 넣지 않음
    allin = base + extra
    cols, shas, ev = {}, {}, None
    for name, rev in REVS:
        shas[name], cols[name], e = classify(name, rev, None, allin, evidence=rev is None)
        if rev is None:
            ev = e
    for name, pt in ABLATIONS + EXPERIMENTS + [("ALL", [p for _, ps in ABLATIONS for p in ps])]:
        shas["되돌림 " + name], cols["되돌림 " + name], _ = classify(name, None, pt, allin)
    pkg_after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if pkg_after != pkg_before:
        sys.exit("source package changed during the run")
    cache = {"pop": pop, "base": base, "allin": allin, "probes_in_pop": probes_in_pop, "srcs": {k: sorted(v) for k, v in srcs.items()},
             "entries": {k: sorted(v) for k, v in entries.items()}, "rc": rc, "fails": fails, "nrows": len(rows), "ntd": len(td),
             "pa": pa, "pb": pb, "cols": cols, "shas": shas, "ev": ev,
             "head": sh(["git", "-C", ROOT, "rev-parse", "--short=9", "HEAD"]).stdout.strip(), "go": sh(["go", "version"]).stdout.split()[2],
             "time": time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}
    json.dump(cache, open(CACHE, "w", encoding="utf-8"), ensure_ascii=False)
    return cache


REASONS = os.path.join(HERE, "reasons.json")  # L4 분류 · A4 전 변화의 사유(앞 판 사유 파일에 없는 새 문자열만)
REASONS_A3 = os.path.join(HERE, "..", "w3ca3_verdicts", "reasons.json")
REASONS_A2 = os.path.join(HERE, "..", "w3ca2_verdicts", "reasons.json")
NAMES = [n for n, _ in REVS]


def show(s, n=90):
    j = json.dumps(s, ensure_ascii=False)
    return j if len(j) <= n else j[:n] + f"…(len {len(s)} · sha256 {hashlib.sha256(s.encode()).hexdigest()[:12]})"


def vstr(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.replace('audit_opinion_', '')}]"}[o]


def negator_of(ev):
    """A4 판정 근거(「한정」 자리마다)를 사람이 읽는 꼴로 — 자리마다 무엇이 지웠는지."""
    out = []
    for kind, neg, front, cl in ev:
        if neg != "부정":
            out.append(f"{kind}·발동 「{cl[:16]}」")
        elif kind == "용어":
            out.append(f"용어 꼴 예외 「{cl[:14]}」")
        elif "면제" in front:
            out.append(f"앞 「면제」 「{front}{cl[:2]}」")
        else:
            t = cl[2:]
            for e in EMPH:
                t = t.replace(e, "□" * len(e))
            hits = [(t.find(w), w) for w in NEGATORS if t.find(w) >= 0]
            if not hits:  # 근거 덤프는 「한」 부터 60자까지만 — 긴 절은 부정어가 그 밖(창은 절 끝까지, R4)
                out.append(f"뒤 부정어가 60자 밖 「{cl[:12]}…」")
                continue
            k, w = min(hits)
            out.append(f"뒤 「{w}」 「{cl[:2 + k + len(w)]}」")
    return " ; ".join(out)


def report(c, dest, alt_dest):
    base, pop = c["base"], c["pop"]
    n = len(base)
    allv = {k: dict(zip(c["allin"], v)) for k, v in c["cols"].items()}
    cols = {k: v[:n] for k, v in c["cols"].items()}
    ev = c["ev"][:n]
    srcs = c["srcs"]
    reasons = json.load(open(REASONS, encoding="utf-8")) if os.path.exists(REASONS) else {"L4": {}, "history": {}}
    r3 = json.load(open(REASONS_A3, encoding="utf-8"))
    r2 = json.load(open(REASONS_A2, encoding="utf-8"))
    fire = lambda v: v[0] == "nonclean"
    V = lambda k, i: vstr(cols[k][i])
    chain = lambda i: " → ".join(V(k, i) for k in NAMES)
    site = lambda i: ", ".join(srcs.get(base[i], ["탐침"]))

    def ablate(i):
        return [r for r in RULES if cols["되돌림 " + r][i] == cols["A3"][i]]

    missing = []

    def history(i):
        # 판 사이 판정이 바뀐 자리마다 사유: A3 → A4 는 되돌림 열, eeb → A3 는 W3c-A3 사유, 그 앞은 W3c-A2 사유, 둘 다 없으면 이번 reasons.json 「history」
        out = []
        for a, b in zip(NAMES, NAMES[1:]):
            if V(a, i) == V(b, i):
                continue
            if b == "A4":
                at = ablate(i)
                out.append(f"A3→A4: {'·'.join(at) if at else '(되돌림으로 설명 안 됨)'}")
                if not at:
                    missing.append(base[i])
                continue
            # W3c-A3 사유 파일은 네 열 전체(앞 판 변화 포함)를 설명함 — A3 열이 바뀐 줄은 그것만, 그 앞은 A3 · A2 파일 어느 쪽이든
            why = (r3.get(base[i]) if b == "A3" else (r3.get(base[i]) or r2.get(base[i]))) or reasons["history"].get(base[i])
            s = base[i]
            p = GLOSS_RE.sub("한정", s)
            if not why and p != s and p in allv[a]:
                # 묶음 든 문자열(성질 짝 · 탐침) — 평문 판정과 대조해 하네스가 사유를 만듦(실측 대조, 손으로 적지 않음)
                same = vstr(allv[a][s]) == vstr(allv[a][p]) and vstr(allv[b][s]) == vstr(allv[b][p])
                why = (f"(하네스 생성) 묶음 든 꼴 — 평문 「{p[:40]}」 도 {vstr(allv[a][p])}→{vstr(allv[b][p])} 로 같은 변화" if same else
                       f"(하네스 생성) 묶음 처리 차이 — 평문 「{p[:40]}」 은 {vstr(allv[a][p])}→{vstr(allv[b][p])}"
                       f"(d99 는 묶음을 넘기지 않음 · W3c-A 는 괄호 묶음을 내용과 무관하게 넘김 · W3c-A2 는 「(限定)」 만 넘김 · W3c-A3 부터 정규화에서 걷음)")
            if not why:
                missing.append(base[i])
            out.append(f"{a}→{b}: {(why or '(사유 없음)')[:170]}")
        return " | ".join(out)

    # 걸쇠: 「한정」 없는 문자열(NFKC · 공백 지움 뒤)은 A3 → A4 판정 변화 0
    def squash(s):
        return re.sub(r"\s", "", unicodedata.normalize("NFKC", s))
    no_q = [i for i in range(n) if "한정" not in squash(base[i])]
    no_q_changed = [i for i in no_q if cols["A3"][i] != cols["A4"][i]]
    # 되돌림 충실도: 전부 되돌린 열 = A3 열
    infidel = [i for i in range(len(c["allin"])) if c["cols"]["되돌림 ALL"][i] != c["cols"]["A3"][i]]
    a3a4 = [i for i in range(n) if cols["A3"][i] != cols["A4"][i]]
    unattr = [i for i in a3a4 if not ablate(i)]
    # 성질 (a) · (b)
    prop = {k: ([x for x in c["pa"] if allv[k][x[0]] != allv[k][x[1]]], [x for x in c["pb"] if allv[k][x[0]] != allv[k][x[1]]]) for k in NAMES}
    L1 = [i for i in range(n) if not fire(cols["d99cae19d"][i]) and fire(cols["A4"][i])]
    L2 = [i for i in range(n) if not fire(cols["f57b3badb"][i]) and fire(cols["A4"][i])]
    down = {b: [i for i in range(n) if fire(cols[b][i]) and not fire(cols["A4"][i])] for b in NAMES[:-1]}
    downu = sorted(set().union(*down.values()))
    l4keys = reasons["L4"]
    stale_l4 = [k for k in l4keys if k not in {base[i] for i in downu}]
    L4 = [i for i in downu if base[i] in l4keys]
    L3 = [i for i in downu if base[i] not in l4keys]
    rear = [i for i in range(n) if cols["되돌림 뒤 표지 삭제"][i] != cols["A4"][i]]
    alt = [i for i in range(len(c["allin"])) if c["cols"]["되돌림 용어 갈래 없음"][i] != c["cols"]["A4"][i]]
    hist = {i: history(i) for i in sorted(set(L1) | set(L2) | set(downu) | set(a3a4))}

    L = []
    w = L.append
    fa, fb = prop["A4"]
    if no_q_changed:
        w(f"!!! 「한정」 없는 문자열의 A3 → A4 판정 변화 {len(no_q_changed)}건 — 멈춤: {[show(base[i], 40) for i in no_q_changed]}")
    if fa or fb:
        w(f"!!! 성질 어긋남 A4 (a) {len(fa)} · (b) {len(fb)} — 멈춤")
    if infidel:
        w(f"!!! 전부 되돌린 열이 A3 열과 다름 {len(infidel)}건 — 규칙 귀속을 믿을 수 없음")
    if unattr or missing:
        w(f"!!! 사유 없는 변화 {len(set(missing))}건(그중 되돌림으로 설명 안 되는 A3→A4 {len(unattr)}건): {[show(s, 40) for s in sorted(set(missing))]}")
    if stale_l4:
        w(f"!!! reasons.json L4 열쇠가 발동→미발동 목록에 없음 {len(stale_l4)}건: {stale_l4}")
    w(f"# 걸쇠: 「한정」 없는 문자열(NFKC · 공백 지움 뒤) {len(no_q)}건의 A3 → A4 판정 변화 {len(no_q_changed)}건")
    w(f"# 성질 A4: (a) 어긋남 {len(fa)}/{len(c['pa'])} · (b) 어긋남 {len(fb)}/{len(c['pb'])}  ·  되돌림 충실도: 일곱 규칙을 전부 되돌린 열 ≠ A3 열 {len(infidel)}/{len(c['allin'])}")
    w(f"# L1 미발동→발동 d99cae19d→A4 {len(L1)}건 · L2 미발동→발동 f57b3badb→A4 {len(L2)}건(사람 기대 0 — 아래 목록) · "
      f"L3 발동→미발동(부정으로 설명됨) {len(L3)}건 · L4 발동→미발동(설명 안 됨) {len(L4)}건  [발동 = 비적정]")
    w("#   기준 판별 발동→미발동: " + " · ".join(f"{b} {len(down[b])}(L3 {sum(1 for i in down[b] if i in L3)} · L4 {sum(1 for i in down[b] if i in L4)})" for b in NAMES[:-1]))
    w(f"# A3 → A4 판정이 바뀐 문장 {len(a3a4)}건 — 규칙별 되돌림으로 전부 귀속(귀속 안 됨 {len(unattr)}): "
      + " · ".join(f"{r} {sum(1 for i in a3a4 if r in ablate(i))}" for r in RULES))
    w(f"# 뒤 표지 규칙(「한정(별도)」 · 「한정(연결)」) 삭제 실험: 모집단 판정 변화 {len(rear)}건 → {'삭제' if not rear else '유지(아래 문장)'}")
    w(f"# 용어 꼴 두 대안(유지+예외 vs 갈래 없음): 판정이 다른 문자열 {len(alt)}건 → {os.path.relpath(alt_dest, ROOT)}")
    w(f"# W3c-A4 픽스처 전수 판정 diff — 측정 {c['time']}, HEAD {c['head']}(+ 작업 트리), {c['go']}")
    w("# 하네스: openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3ca4_verdicts/fixture_verdicts.py (사유: reasons.json · ../w3ca3_verdicts/reasons.json · ../w3ca2_verdicts/reasons.json)")
    w("# opendart_audit.go sha256: " + " · ".join(f"{k}={c['shas'][k][:16]}" for k in NAMES))
    w(f"# 모집단: 해석기 입구 기록 {c['nrows']}회(사본 패키지 시험 rc {c['rc']}, 기록 줄 탓 FAIL {c['fails'] or '없음'}) + testdata adt_opinion {c['ntd']}건 → 서로 다른 문자열 {len(pop)}건"
      f" + 모집단 밖 탐침 {n - len(pop)}건(탐침 중 이미 모집단에 있던 것 {len(c['probes_in_pop'])}) = {n}")
    w("# 판정 다섯 열: d99cae19d(W3c-A 전) → f57b3badb(W3c-A) → eeb7b106b(W3c-A2) → A3(68e174a96) → A4(작업 트리). 비적정[걸린 낱말] · 통과 · 확인불가[사유]")
    w("# 규칙 이름(되돌림 열): R1 「」」 경계 아님 · R3 강조사항 선삭제 · R4 뒤 창 절 끝까지 · R5 이중 부정 둘 · 아님 뒤 창 낱말 · 앞 표지 삭제 · 용어 꼴 예외(없음 · 해당없음)")
    w("# 사유 칸: 판정이 바뀐 판 사이마다 — A3→A4 는 되돌리면 A3 판정이 돌아오는 규칙, 그 앞은 W3c-A3 · W3c-A2 사유 파일(새 문자열은 이번 reasons.json 「history」)")
    w("# A4 근거: 「한정」 자리마다 무엇이 지웠는지(작업 트리 사본의 근거 덤프 — 갈래 · 앞 창 · 「한」 부터 절 끝을 Go 가 돌려준 것)")
    w("")

    def block(title, idx, extra=None):
        w(f"## {title} {len(idx)}건")
        if not idx:
            w("(0건)")
        for i in idx:
            w(f"{i:04d} {show(base[i])} | {chain(i)} | 자리: {site(i)}")
            if extra:
                w(f"      {extra(i)}")
            w(f"      사유: {hist[i]}")
        w("")

    block("L1 미발동 → 발동(d99cae19d → A4)", L1)
    block("L2 미발동 → 발동(f57b3badb → A4) — 사람 기대 0", L2)
    marks = lambda i: "발동이던 판 " + "·".join(b for b in NAMES[:-1] if i in down[b])
    block("L3 발동 → 미발동, 부정으로 설명됨(기준 판 넷 중 하나라도 발동이던 문장)", L3, lambda i: f"{marks(i)} · A4 근거: {negator_of(ev[i])}")
    block("L4 발동 → 미발동, 설명 안 됨(이중 부정 · 다른 명사구의 부정어 · 사라진 경계 · 그 밖)", L4,
          lambda i: f"{marks(i)} · 분류: {l4keys[base[i]]} · A4 근거: {negator_of(ev[i])}")
    block("A3 → A4 판정이 바뀐 문장", a3a4, lambda i: f"A4 근거: {negator_of(ev[i])}")
    w(f"## 뒤 표지 규칙 삭제 실험 — 판정이 바뀌는 문장 {len(rear)}건(A4 → 삭제했을 때)")
    for i in rear:
        w(f"{i:04d} {show(base[i])} | {V('A4', i)} → {vstr(cols['되돌림 뒤 표지 삭제'][i])} | 자리: {site(i)}")
    w("")
    w("## 성질 (a) · (b) — 판마다(모집단 + 탐침, 판정 · 걸린 낱말 · 사유 비교)")
    for k in NAMES:
        w(f"{k}: (a) 어긋남 {len(prop[k][0])}/{len(c['pa'])} · (b) 어긋남 {len(prop[k][1])}/{len(c['pb'])}")
    w("")
    w(f"## 탐침 {len(PROBES)}건(모집단 밖이면 실측만 — 시험 고정 없음)")
    for k, raw in enumerate(PROBES):
        i = base.index(raw)
        w(f"P{k:02d} {show(raw)} | {chain(i)}{' (모집단에도 있음)' if raw in c['probes_in_pop'] else ''}")
    w("")
    w(f"## 전체 {len(pop)}건")
    for i in range(len(pop)):
        v = [V(k, i) for k in NAMES]
        w(f"{'*' if len(set(v)) > 1 else ' '}{i:04d} {' | '.join(v)} | {show(base[i])} | {site(i)}")
    open(dest, "w", encoding="utf-8").write("\n".join(L) + "\n")

    A = []
    a = A.append
    a(f"# W3c-A4 용어 꼴 규칙 두 대안 — 측정 {c['time']}, HEAD {c['head']}(+ 작업 트리)")
    a("# 대안 1 = 유지 + 예외(작업 트리, D10 89: 「한정의견」 · 「한정감사의견」 은 바로 뒤(조사 하나 건너) 「아님 · 없음 · 해당없음」 일 때만 미발동)")
    a("# 대안 2 = 한 경로(작업 트리 사본에서 용어 꼴 갈래를 통째로 지움 — 용어 꼴도 앞 「면제」 · 뒤 창 부정어 · 이중 부정의 일반 규칙을 탐)")
    a(f"# 하네스: ../harness/w3ca4_verdicts/fixture_verdicts.py(실험 열 「용어 갈래 없음」, 메모리 상한 cgroup) · 대상: 모집단 + 탐침 + 성질 짝 {len(c['allin'])}건 · 판정이 다른 문자열 {len(alt)}건")
    a("# 줄: 문장 | 대안 1(유지+예외) 판정 | 대안 2(한 경로) 판정 | 자리")
    for i in alt:
        s = c["allin"][i]
        a(f"{show(s, 110)} | {vstr(c['cols']['A4'][i])} | {vstr(c['cols']['되돌림 용어 갈래 없음'][i])} | {', '.join(srcs.get(s, ['탐침' if s in PROBES else '성질 짝']))}")
    open(alt_dest, "w", encoding="utf-8").write("\n".join(A) + "\n")
    print(f"pop {len(pop)} · base {n} · A3→A4 {len(a3a4)} (unattributed {len(unattr)}) · no-한정 latch {len(no_q_changed)}/{len(no_q)} · prop (a) {len(fa)} (b) {len(fb)} · "
          f"fidelity {len(infidel)} · L1 {len(L1)} L2 {len(L2)} L3 {len(L3)} L4 {len(L4)} · rear {len(rear)} · alt {len(alt)} · missing reasons {len(set(missing))} · stale L4 {len(stale_l4)}")
    return 2 if no_q_changed or fa or fb or infidel or missing or stale_l4 else 0


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "--collect":
        collect()
        sys.exit(0)
    if "--cache" in sys.argv:
        k = sys.argv.index("--cache")
        cache = json.load(open(sys.argv[k + 1], encoding="utf-8"))
        args = sys.argv[1:k] + sys.argv[k + 2:]
    else:
        args = sys.argv[1:]
        cache = collect()
    sys.exit(report(cache, os.path.abspath(args[0]), os.path.abspath(args[1])))
