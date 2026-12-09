#!/usr/bin/env python3
# a233 W3c-A5c 픽스처 전수 판정 diff — W3c-A5b 하네스(../w3ca5b_verdicts/fixture_verdicts.py)를 복사해 판을 넷으로(A4 = ac221fc31 → A5 = 4283606ca → A5b = b8fb3bb06 → A5c = 작업 트리).
# 모집단 뽑기 · 사본 규칙 · 규칙별 되돌림 · 걸쇠 셋은 A5b 하네스 그대로(E3 꼬리 되돌림은 A5c 가 그 코드를 지워 뺌). 머리의 L1 · L3 · L4 는 A4 → A5c 로 셈(Manager A5c).
# L3 / L4 는 규칙 귀속이 아니라 뜻으로 가름 — 뜻 분류기(meaning)는 A5b 것을 그대로 씀(Manager A5c 「좁히지 않는다」): 발동 → 미발동 줄에서 용어 꼴 예외가 지운 「한정」 마다 예외 뒤를 보고,
#   (가) 동사 꼴 예외(표명하지않 · 내지않) 뒤(줄바꿈은 넘고 마침표 · 닫는 괄호까지)에 부정어(아니 · 아닙 · 아님 · 아닌 · 없 · 않 · 못 · 안되/안됩/안돼)가 있거나 (나) 이중 부정 꼴(넓은 목록)이 예외 안이나 뒤에 있으면 이중 부정 → L4,
#   (라) 명사 꼴 예외 뒤 쉼표 앞까지 부정어가 이어 붙으면 → L4, (다) 용어 꼴 예외로 지워진 「한정」 이 없으면(다른 명사구의 부정어 등) → L4, 나머지 → L3(단순 부정문).
#   뒤는 마침표 · 다음 「한정」 · 첫 「니다」(문장을 닫는 어미)까지(줄바꿈 · 닫는 괄호는 넘음).
# 걸쇠 ①: A5b → A5c 에서 미발동 → 발동 인 줄 가운데 A4 에서도 미발동이던 줄 = 0 이어야 함(수리가 A4 밖 새 발동을 만들지 않음).
# 걸쇠 ②: A5b → A5c 에서 발동 → 미발동 인 줄 전부를 뜻과 함께 나열(멈춤 조건 아님 — 보고용).
# 문자열이 300자를 넘으면 표에 「앞 40자 …(len N)」 로 적음(×20000 시험 입력 — 전체는 하네스가 다시 만듦).
# 사본은 tools/a233-w3ca5c-<용도>-<pid>/ 에만 만들고 끝나면 지움. go test 는 메모리 상한 6G cgroup 에서만 돎. 실호출 0.
# 실행: python3 -I <this> <판정표 출력> <이웃 꼴 출력>   (캐시는 저장소 옆 .scratch-w3ca5/verdicts-cache-a5c.json; --cache <캐시> 로 표만 다시 씀)
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time, unicodedata

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
PID = os.getpid()
SCRATCH = os.path.join(os.path.dirname(ROOT), ".scratch-w3ca5")
CACHE = os.path.join(SCRATCH, "verdicts-cache-a5c.json")
BASE_REV = "ac221fc31"
A5_REV = "4283606ca"
A5B_REV = "b8fb3bb06"
REVS = [("A4", BASE_REV), ("A5", A5_REV), ("A5b", A5B_REV), ("A5c", None)]  # None = 작업 트리
NAMES = [n for n, _ in REVS]
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

DEN = 'var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음", "없습니다", "해당사항없음", "표명하지않", "내지않"}'
PART = 'var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를")'
DBL = 'var dartAuditDoubleNegation = []string{"않을수없", "않으면안", "아니할수없"}'
WIN = "dartAuditDeniedBy(rs, j, dartAuditTermWindow, dartAuditQualifiedParticles, dartAuditQualifiedDenials)"
TERM_CALL = "\t\t\treturn dartAuditTermDenied(rs, nl, j)\n"
# 규칙별 되돌림 — (이름, [(옛 글자열, 새 글자열)]) — 작업 트리 opendart_audit.go 에 적용(앵커가 정확히 한 번 나와야 함)
ABLATIONS = [
    ("E1 없습니다", [(DEN, DEN.replace(', "없습니다"', ""))]),
    ("E1 해당사항없음", [(DEN, DEN.replace(', "해당사항없음"', ""))]),
    ("E1 표명하지않", [(DEN, DEN.replace(', "표명하지않"', ""))]),
    ("E1 내지않", [(DEN, DEN.replace(', "내지않"', ""))]),
    ("E2 을·를", [(PART, "var dartAuditQualifiedParticles = slices.Clone(dartAuditTermParticles)")]),
    ("E4 아니할수없", [(DBL, DBL.replace(', "아니할수없"', ""))]),
    ("E5 창", [(WIN, WIN.replace("dartAuditTermWindow", "17"))]),
]
RULES = [n for n, _ in ABLATIONS]
# 「ALL」 은 같은 앵커를 여러 규칙이 고치므로 따로 적음(되돌림 전부 = A4 코드와 같은 판정이어야 함)
ALL = [(DEN, 'var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음"}'), (PART, "var dartAuditQualifiedParticles = slices.Clone(dartAuditTermParticles)"),
       (DBL, DBL.replace(', "아니할수없"', "")), (WIN, WIN.replace("dartAuditTermWindow", "17"))]
# 실험: 용어 꼴 예외가 줄바꿈을 넘지 않음(「한」 뒤부터 예외 끝까지 줄바꿈이 있으면 예외 아님 · 예외 꼬리도 그 줄에서 자름)
LINECUT = [(TERM_CALL, "\t\t\te := j\n\t\t\tfor e < len(rs) && !nl[e] {\n\t\t\t\te++\n\t\t\t}\n\t\t\treturn !slices.Contains(nl[i+1:j], true) && dartAuditTermDenied(rs[:e], nl[:e], j)\n")]
EXPERIMENTS = [("줄 끊음", LINECUT)]

W3CA3 = open(os.path.join(HERE, "..", "w3ca3_verdicts", "fixture_verdicts.py"), encoding="utf-8").read()
CAPTURE_GO = W3CA3.split("CAPTURE_GO = '''", 1)[1].split("'''", 1)[0].replace("\\\\n", "\\n")
DUMP_TEST_GO = W3CA3.split("DUMP_TEST_GO = '''", 1)[1].split("'''", 1)[0]

# 「한정」 자리마다 판정 근거(A5 작업 트리 사본 전용): 갈래 · 부정 여부 · 용어 꼴이면 맞은 예외와 그 사이 줄바꿈 · 앞 창 · 「한」 부터 절 끝(최대 60자)
EVIDENCE_TEST_GO = '''package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestZZW3ca5Evidence(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("W3CA2_IN"))
	if err != nil {
		t.Fatal(err)
	}
	var in []string
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	out := make([][]map[string]any, len(in))
	for x, s := range in {
		rs, _, nl := dartAuditStrip(s)
		var after dartAuditAfterWindow
		ev := []map[string]any{}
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
			e := map[string]any{"kind": kind, "neg": neg}
			if kind == "용어" {
				if from, to := dartAuditDeniedBy(rs, j, dartAuditTermWindow, dartAuditQualifiedParticles, dartAuditQualifiedDenials); from >= 0 {
					e["denial"], e["nl"], e["span"] = string(rs[from:to]), slices.Contains(nl[i+1:to], true), string(rs[i:min(to+6, len(rs))])
					re := to
					for re < len(rs) && !strings.ContainsRune(".。．｡", rs[re]) { // 뜻 판정용 — 마침표에서만 끊음(줄바꿈 · 닫는 괄호는 넘음 — 코드의 b2 경계와 일부러 다르게)
						re++
					}
					e["rest"] = string(rs[to:min(re, to+80)])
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
			e["front"], e["clause"] = string(rs[lo:i]), string(rs[i:min(end, i+60)])
			ev = append(ev, e)
		}
		out[x] = ev
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("W3CA5_EV_OUT"), b, 0o600); err != nil {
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
NFKC_PARENS = "︵︶﹙﹚⁽⁾₍₎"  # 전각 「（）」 밖에서 NFKC 가 「()」 로 바꾸는 괄호(④)

# 탐침(모집단 밖 — 실측만). A4 탐침 33 그대로 + W3c-A5 브리프 「재서 보고만 하는 것」 ①~④ 의 꼴.
PROBES = [
    "적정의견. 한정(限定)의견 없음", "적정의견. 한정의견 없음", "적정의견.한정(限定) 의견 없음", "한정(限定)감사의견 없음", "한정(限定)의견이 아님",
    "적정(연결), 한정(限定) - 해당 없음", "적정 의견, 한정 - 해당 없음", "한정(限定)되는 것으로 해석되지 않습니다", "한정되는 것으로 해석되지 않습니다",
    "한정︵限定︶되지 않습니다", "한정﹙限定﹚되지 않습니다", "한정⁽限定⁾되지 않습니다", "적정의견. 한정(限定)되지 않습니다. (연결)",
    "비한정(限定) 의견", "비한정 의견", "적정의견. 비한정(限定)되지 않습니다", "적정의견. 비한정되지 않습니다", "적정(限定)의견", "부적정(限定)", "의견(限定) 적정",
    "적정의견. 한정(限定)(限定)되지 않습니다",
    "한정(限定) 의견을 표명하지 않았습니다",
    "적정의견. 한정의견 없습니다", "적정의견. 한정의견 해당사항 없음", "적정의견. 한정의견 없지 않음",
    "적정의견. 감사범위를 한정하지 아니할 수 없었습니다",
    "적정의견. 한정 - 강조사항없지않음",
    "적정의견. 한정의견 해당없음", "적정의견. 한정의견이 없음", "적정의견. 한정의견 - 없음",
    "적정의견. 한정 - 특기사항 없음",
    "한정의견 없음", "한정의견 아님",
    # W3c-A5 ① 줄바꿈을 넘는 예외
    "적정의견.한정\n의견 없음", "적정의견.한정의견\n없습니다", "적정의견.한정의견을\n표명하지 않았습니다", "적정의견.한정의견을 표명하지\n않았습니다",
    # ② 다른 명사구의 부정어
    "적정의견. 한정 - 해당사항 없음", "적정(연결), 한정 - 해당 없음",
    # ③ 예외 밖 이웃 꼴(용어 바로 뒤)
    "적정의견. 한정의견 없다", "적정의견. 한정의견 해당사항 없습니다", "적정의견. 한정의견 해당 사항 없음", "적정의견. 한정의견 해당 사항없음",
    "적정의견. 한정의견을 표명하지 아니하였습니다", "적정의견. 한정의견을 없음", "적정의견. 한정의견을 해당없음",
    # ④ 전각 밖 NFKC 괄호 묶음
    "적정의견. 한정︵限定︶의견 없음", "적정의견. 한정﹙限定﹚ 의견을 표명하지 않았습니다", "적정의견. 한정⁽限定⁾감사의견",
    # E5 — A4 의 e19 창 밖 대조 줄(18자, 시험을 다시 써서 모집단에서 빠짐)
    "한정감사의견(연결)(별도)(연결)없음",
    # 자기 리뷰(적대 리뷰) — 이중 부정 목록 밖 변형이 새 예외 뒤에 오면 A4 발동 → A5 미발동(⑤ — 실측만, 넣는 것은 사람 결정)
    "적정의견. 한정의견을 표명하지 않을 수가 없었습니다", "한정의견을 내지 않을 수가 없었습니다", "한정의견을 표명하지 않을 수는 없었습니다",
    "한정의견을 표명하지 않으면 아니 됩니다", "한정의견을 표명하지 않은 것은 아닙니다", "한정의견을 표명하지 않았다고 볼 수 없습니다",
    "한정의견을 내지 않고는 감사보고서를 발행할 수 없었습니다",
    # 자기 리뷰 — 줄바꿈을 지운 뒤 다음 줄의 이중 부정이 예외 끝에 붙음(E3 이 새로 발동) · 쌍점 뒤 예외(A4 · A5 같음)
    "적정의견. 한정의견 없음\n않으면 안 되는", "적정의견. 한정의견: 해당사항 없음",
    # W3c-A5b 적대 리뷰 — b2 경계(줄바꿈 · 괄호) 밖 · b2 부정어 목록 밖 · 명사 꼴의 이중 부정(A4 발동 → A5b 미발동이면 뜻으로 L4)
    "적정의견. 감사범위 제한으로 한정의견을 표명하지 않을 수가\n없었습니다", "적정의견. 한정의견을 표명하지 않을\n수가 없었습니다",
    "적정의견. 한정의견을 내지 않고는 감사보고서를\n발행할 수 없었습니다", "적정의견. 한정의견을 표명하지 않을 수(가) 없었습니다",
    "적정의견. 한정의견을 표명하지 않은 것은 아님", "적정의견. 한정의견을 표명하지 않은 것이 아닌 점을 밝힙니다",
    "적정의견. 한정의견을 표명하지 않아서는 안 됩니다", "적정의견. 한정의견을 표명하지 않고는 감사를 끝내지 못했습니다",
    "적정의견. 한정의견 해당사항 없음이 아님", "적정의견. 한정의견 없습니다라고 할 수 없습니다",
    "적정의견. 회사의 책임은 이에 한정되지 않으며 경영진은 이를 공시하지 아니할 수 없습니다",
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
    cap = os.path.join(ROOT, "tools", f"a233-w3ca5c-capture-{PID}")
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
    ver = os.path.join(ROOT, "tools", f"a233-w3ca5c-verdicts-{PID}")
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
            open(os.path.join(ver, "zz_w3ca5_evidence_test.go"), "w", encoding="utf-8").write(EVIDENCE_TEST_GO)
        json.dump(pop, open(inp, "w", encoding="utf-8"), ensure_ascii=False)
        rc, out = go_test(ver, {"W3CA2_IN": inp, "W3CA2_OUT": outp, "W3CA5_EV_OUT": evp}, run="^TestZZW3ca")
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
    for name, pt in ABLATIONS + EXPERIMENTS + [("ALL", ALL)]:
        shas["되돌림 " + name], cols["되돌림 " + name], _ = classify(name, None, pt, allin)
    pkg_after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if pkg_after != pkg_before:
        sys.exit("source package changed during the run")
    cache = {"pop": pop, "base": base, "allin": allin, "probes_in_pop": probes_in_pop, "srcs": {k: sorted(v) for k, v in srcs.items()},
             "rc": rc, "fails": fails, "nrows": len(rows), "ntd": len(td), "pa": pa, "pb": pb, "cols": cols, "shas": shas, "ev": ev,
             "head": sh(["git", "-C", ROOT, "rev-parse", "--short=9", "HEAD"]).stdout.strip(), "go": sh(["go", "version"]).stdout.split()[2],
             "time": time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}
    json.dump(cache, open(CACHE, "w", encoding="utf-8"), ensure_ascii=False)
    return cache


def vstr(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.replace('audit_opinion_', '')}]"}[o]


def full(s):
    if len(s) > 300:  # ×20000 시험 입력 — 표가 수 MB 가 되지 않게(Manager A5c)
        return json.dumps(s[:40], ensure_ascii=False) + f"…(len {len(s)})"
    return json.dumps(s, ensure_ascii=False)  # 자르지 않은 전체 문자열(줄바꿈 · 따옴표는 JSON 이스케이프)


def squash(s):
    return re.sub(r"\s", "", unicodedata.normalize("NFKC", s))


def evid(ev):
    out = []
    for e in ev:
        k, neg = e["kind"], e["neg"]
        if not neg:
            out.append(f"{k}·발동 「{e['clause'][:16]}」")
        elif k == "용어":
            out.append(f"용어 꼴 예외 「{e.get('denial', '?')}」{' (줄바꿈 넘음)' if e.get('nl') else ''} 「{e.get('span', '')}」")
        elif "면제" in e["front"]:
            out.append(f"앞 「면제」 「{e['front']}{e['clause'][:2]}」")
        else:
            out.append(f"뒤 창 부정 「{e['clause'][:30]}」")
    if len(out) > 8:  # 「한정」 이 수만 번 되풀이되는 시험 입력 — 앞 여덟 자리만(Manager A5c 「표 파일이 수 MB 가 되지 않게」)
        out = out[:8] + [f"…(「한정」 자리 {len(out)}개)"]
    return " ; ".join(out)


# 뜻으로 가르는 이중 부정 판정(코드의 b2 · E3 목록보다 넓게 — 코드와 같은 목록이면 순환이라 일부러 넓힘)
MEAN_NEG = ("아니", "아닙", "아님", "아닌", "없", "않", "못", "안됩", "안되", "안돼")
MEAN_DBL = ("않을수없", "않을수가없", "않을수는없", "않으면안", "않으면아니", "아니할수없", "아니할수가없", "않은것은아닙", "않은것이아닙", "않을수밖에없", "않았다고볼수없", "않고는")
VERB = ("표명하지않", "내지않")
EMPH = ("강조사항없", "강조사항아님", "강조사항아니")


def meaning(ev_i):
    """발동 → 미발동 줄의 뜻: ('L3', 근거) 또는 ('L4', 근거)."""
    terms = [e for e in ev_i if e["kind"] == "용어" and e["neg"] and "denial" in e]
    if not terms:
        return "L4", "용어 꼴 예외로 지워진 「한정」 없음(다른 명사구의 부정어 등)"
    for e in terms:
        d, rest = e["denial"], e.get("rest", "")
        rest = rest.split("한정", 1)[0]  # 다음 「한정」 부터는 그 자리의 몫
        if "니다" in rest:  # 「-습니다 · -ㅂ니다」 는 문장을 닫는 어미 — 줄바꿈 뒤 다른 문장(「…않았습니다\n특기사항 없음」)은 안 봄
            rest = rest[: rest.index("니다") + 2]
        for x in EMPH:
            rest = rest.replace(x, "")
        near = rest.split(",", 1)[0]  # 명사 꼴: 쉼표 앞까지 이어 붙은 부정어만(「해당사항 없음이 아님」 · 「없습니다라고 할 수 없습니다」)
        if any(x in d + rest for x in MEAN_DBL):
            return "L4", f"이중 부정 꼴 「{d}{rest[:20]}」"
        if d in VERB and any(x in rest for x in MEAN_NEG):
            return "L4", f"동사 꼴 예외 뒤 부정어 「{d}{rest[:20]}」"
        if d not in VERB and any(x in near for x in MEAN_NEG):
            return "L4", f"명사 꼴 예외에 이어 붙은 부정어 「{d}{near[:20]}」"
    return "L3", "단순 부정문 — " + " ; ".join(f"「{e['denial']}」 뒤 「{e.get('rest', '')[:12]}」" for e in terms)


def report(c, dest, nb_dest):
    base, pop = c["base"], c["pop"]
    n = len(base)
    allv = {k: dict(zip(c["allin"], v)) for k, v in c["cols"].items()}
    cols = {k: v[:n] for k, v in c["cols"].items()}
    ev = c["ev"]
    srcs = c["srcs"]
    fire = lambda v: v[0] == "nonclean"
    V = lambda k, i: vstr(cols[k][i])
    site = lambda i: ", ".join(srcs.get(base[i], ["탐침"]))
    H = "A5c"

    def ablate(i):
        return [r for r in RULES if cols["되돌림 " + r][i] == cols["A4"][i]]

    changed = [i for i in range(n) if cols["A4"][i] != cols[H][i]]
    unattr = [i for i in changed if not ablate(i)]
    infidel = [i for i in range(len(c["allin"])) if c["cols"]["되돌림 ALL"][i] != c["cols"]["A4"][i]]
    no_q = [i for i in range(n) if "한정" not in squash(base[i])]
    latch1 = [i for i in no_q if cols["A4"][i] != cols[H][i]]
    latch2 = [i for i in changed if not fire(cols["A4"][i]) and not fire(cols[H][i])]
    prop = {k: ([x for x in c["pa"] if allv[k][x[0]] != allv[k][x[1]]], [x for x in c["pb"] if allv[k][x[0]] != allv[k][x[1]]]) for k in NAMES}
    latch3 = prop[H][0]
    # 걸쇠 ①: A5c → A5c 에서 새로 발동한 줄 중 A4 에서도 미발동이던 줄 · 걸쇠 ②: A5c → A5c 에서 새로 미발동이 된 줄
    up5 = [i for i in range(n) if not fire(cols["A5b"][i]) and fire(cols[H][i])]
    newfire = [i for i in up5 if not fire(cols["A4"][i])]
    newclear = [i for i in range(n) if fire(cols["A5b"][i]) and not fire(cols[H][i])]
    L1 = [i for i in changed if not fire(cols["A4"][i]) and fire(cols[H][i])]
    down = [i for i in changed if fire(cols["A4"][i]) and not fire(cols[H][i])]
    mean = {i: meaning(ev[i]) for i in down + newclear}
    L3 = [i for i in down if mean[i][0] == "L3"]
    L4 = [i for i in down if mean[i][0] == "L4"]
    other = [i for i in changed if i not in L1 and i not in down]
    d55 = [i for i in range(n) if cols["A5b"][i] != cols[H][i]]

    L = []
    w = L.append
    if latch1:
        w(f"!!! 걸쇠 1 — 「한정」 없는 문자열의 판정 변화 {len(latch1)}건 — 멈춤")
    if latch2:
        w(f"!!! 걸쇠 2 — 「적정」 쪽 사유(통과 ↔ 확인 불가)만 바뀐 줄 {len(latch2)}건 — 멈춤")
    if latch3:
        w(f"!!! 걸쇠 3 — 성질 (a) 어긋남 A5c {len(latch3)}건 — 멈춤")
    if newfire:
        w(f"!!! 걸쇠 ① — A5b → A5c 에서 새로 발동한 줄 중 A4 에서도 미발동이던 줄 {len(newfire)}건 — 멈춤")
    if infidel:
        w(f"!!! 전부 되돌린 열이 A4 열과 다름 {len(infidel)}건 — 규칙 귀속을 믿을 수 없음")
    if unattr:
        w(f"!!! 되돌림으로 설명 안 되는 A4 → A5c 변화 {len(unattr)}건")
    w(f"# 걸쇠 1: 「한정」 없는 문자열(NFKC · 공백 지움 뒤) {len(no_q)}건의 A4 → A5c 판정 변화 {len(latch1)}건")
    w(f"# 걸쇠 2: 「적정」 쪽 사유(통과 ↔ 확인 불가)만 바뀐 줄 {len(latch2)}건(A4 · A5c 둘 다 비적정이 아닌데 판정이 다름)")
    w(f"# 걸쇠 3: 성질 (a)(묶음 「(限定)」 유무로 판정이 갈림) A4 {len(prop['A4'][0])}/{len(c['pa'])} · A5 {len(prop['A5'][0])}/{len(c['pa'])} · A5c {len(latch3)}/{len(c['pa'])}"
      f"  ·  참고 성질 (b) A4 {len(prop['A4'][1])} · A5 {len(prop['A5'][1])} · A5c {len(prop[H][1])}/{len(c['pb'])}")
    w(f"# 걸쇠 ①: A5b → A5c 미발동 → 발동 {len(up5)}건 중 A4 에서도 미발동이던 줄 {len(newfire)}건(0 이어야 함)")
    w(f"# 걸쇠 ②: A5b → A5c 발동 → 미발동 {len(newclear)}건(뜻: L3 단순 부정문 {sum(1 for i in newclear if mean[i][0] == 'L3')} · L4 {sum(1 for i in newclear if mean[i][0] == 'L4')}) — 아래 목록")
    w(f"# A4 → A5c: L1 미발동 → 발동 {len(L1)}건 · L3 발동 → 미발동(단순 부정문 — 뜻으로 가름) {len(L3)}건 · L4 발동 → 미발동(이중 부정 · 다른 명사구 — 뜻으로 가름) {len(L4)}건 · 그 밖 변화 {len(other)}건  [발동 = 비적정]")
    w(f"# A4 → A5c 판정이 바뀐 문장 {len(changed)}건 — 규칙별 되돌림 귀속(귀속 안 됨 {len(unattr)}): " + " · ".join(f"{r} {sum(1 for i in changed if r in ablate(i))}" for r in RULES)
      + f"  ·  되돌림 충실도(전부 되돌린 열 ≠ A4 열) {len(infidel)}/{len(c['allin'])}  ·  A5b → A5c 판정이 바뀐 문장 {len(d55)}건")
    w(f"# W3c-A5c 픽스처 전수 판정 diff — 측정 {c['time']}, HEAD {c['head']}(+ 작업 트리), {c['go']}")
    w("# 하네스: openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3ca5c_verdicts/fixture_verdicts.py")
    w("# opendart_audit.go sha256: " + " · ".join(f"{k}={c['shas'][k][:16]}" for k in NAMES))
    w(f"# 모집단: 해석기 입구 기록 {c['nrows']}회(사본 패키지 시험 rc {c['rc']}, 기록 줄 탓 FAIL {c['fails'] or '없음'}) + testdata adt_opinion {c['ntd']}건 → 서로 다른 문자열 {len(pop)}건"
      f" + 모집단 밖 탐침 {n - len(pop)}건(탐침 중 이미 모집단에 있던 것 {len(c['probes_in_pop'])}) = {n}. 성질 짝 {len(c['allin']) - n}건은 걸쇠 3 에만 씀")
    w(f"# 판정 네 열: A4({BASE_REV}) → A5({A5_REV}) → A5b({A5B_REV}) → A5c(작업 트리). 비적정[걸린 낱말] · 통과 · 확인불가[사유]. 문자열은 JSON 문자열(줄바꿈은 \\n), 300자 넘는 것만 「…(len N)」 으로 자름")
    w("# 규칙(되돌림 열, A5c 작업 트리에서 하나씩 A4 동작으로): E1 예외 넷 · E2 조사 「을 · 를」 · E4 「아니할수없」 · E5 창 19")
    w("# 뜻: L3 = 용어 꼴 예외가 지운 단순 부정문, L4 = 이중 부정(동사 꼴 예외 뒤 부정어 · 넓은 이중 부정 꼴) 또는 용어 꼴 예외 밖에서 지워짐 — 하네스 머리 주석의 (가)(나)(다)")
    w("")

    def row(i, why=None):
        w(f"{i:04d} {full(base[i])} | {V('A4', i)} → A5 {V('A5', i)} → A5b {V('A5b', i)} → A5c {V(H, i)} | 규칙: {'·'.join(ablate(i)) or '(귀속 안 됨)'} | 자리: {site(i)}")
        if why:
            w(f"      뜻: {why}")
        w(f"      A5c 근거: {evid(ev[i])}")

    def block(title, idx, why=False):
        w(f"## {title} {len(idx)}건")
        if not idx:
            w("(0건)")
        for i in idx:
            row(i, mean[i][1] if why else None)
        w("")

    block("A4 → A5c L1 미발동 → 발동", L1)
    block("A4 → A5c L4 발동 → 미발동, 이중 부정 · 다른 명사구(뜻)", L4, True)
    block("A4 → A5c L3 발동 → 미발동, 단순 부정문(뜻)", L3, True)
    block("A4 → A5c 그 밖 변화", other)
    block("걸쇠 ① — A5b → A5c 새 발동 중 A4 도 미발동", newfire)
    block("걸쇠 ② — A5b → A5c 발동 → 미발동(뜻)", newclear, True)
    w(f"## A5b → A5c 판정이 바뀐 줄 {len(d55)}건(수리가 바꾼 것 — A4 판정과 같아졌는지 표시)")
    for i in d55:
        w(f"{i:04d} {full(base[i])} | A4 {V('A4', i)} · A5b {V('A5b', i)} → A5c {V(H, i)} | {'A4 와 같음' if cols['A4'][i] == cols[H][i] else 'A4 와 다름'} | 자리: {site(i)}")
    w("")
    w("## 걸쇠 목록")
    for t, idx in (("걸쇠 1", latch1), ("걸쇠 2", latch2)):
        w(f"{t}: {len(idx)}건" + "".join(f"\n  {i:04d} {full(base[i])} | {V('A4', i)} → {V(H, i)}" for i in idx))
    w(f"걸쇠 3: {len(latch3)}건" + "".join(f"\n  {full(a)} ≠ {full(b)}" for a, b in latch3))
    w("")
    w(f"## 탐침 {len(PROBES)}건(모집단 밖이면 실측만 — 시험 고정 없음)")
    for k, raw in enumerate(PROBES):
        i = base.index(raw)
        w(f"P{k:02d} {full(raw)} | {V('A4', i)} → A5 {V('A5', i)} → A5b {V('A5b', i)} → A5c {V(H, i)}{' (모집단에도 있음)' if raw in c['probes_in_pop'] else ''}")
    w("")
    w(f"## 전체 {len(pop)}건(* = A4 와 A5c 판정이 다른 줄)")
    for i in range(len(pop)):
        w(f"{'*' if cols['A4'][i] != cols[H][i] else ' '}{i:04d} {V('A4', i)} | {V('A5', i)} | {V('A5b', i)} | {V(H, i)} | {full(base[i])} | {site(i)}")
    open(dest, "w", encoding="utf-8").write("\n".join(L) + "\n")

    # ---- 재서 보고만 하는 것(코드는 안 바꿈) — A5b 의 ①~④ 를 A5c 열로 다시 ----
    is_probe = lambda i: i >= len(pop)
    tag = lambda i: "탐침" if is_probe(i) else "모집단"
    N = []
    a = N.append
    a(f"# W3c-A5c 재서 보고만 하는 것 ①~④ — 측정 {c['time']}, HEAD {c['head']}(+ 작업 트리). 코드는 안 바꿈(사람이 정함). 판정은 A5c 열(A5 와 다르면 「A5b → A5c」 로 적음), 같은 모집단(+ 탐침)")
    a("# 하네스: ../harness/w3ca5c_verdicts/fixture_verdicts.py — ① 은 근거 덤프(맞은 예외 「한」 ~ 예외 끝 사이 줄바꿈) + 실험 열 「줄 끊음」(사본에서 용어 꼴 예외가 줄바꿈을 넘지 않게 고친 판)")
    a("")
    VV = lambda i: V(H, i) if cols["A5b"][i] == cols[H][i] else f"{V('A5b', i)} → A5c {V(H, i)}"
    one = [i for i in range(n) if any(e["kind"] == "용어" and e["neg"] and e.get("nl") for e in ev[i])]
    cut = [i for i in range(n) if cols["되돌림 줄 끊음"][i] != cols[H][i]]
    a(f"## ① 용어 꼴 예외가 줄바꿈을 사이에 두고 맞는 문장 — 모집단 {sum(1 for i in one if not is_probe(i))}건 · 탐침 {sum(1 for i in one if is_probe(i))}건")
    for i in one:
        a(f"{i:04d} [{tag(i)}] {full(base[i])} | A5c {VV(i)} | 근거: {evid(ev[i])} | 자리: {site(i)}")
    a(f"### 「줄바꿈에서 끊는」 판(사본)과 A5c 의 판정이 갈리는 문장 — 모집단 {sum(1 for i in cut if not is_probe(i))}건 · 탐침 {sum(1 for i in cut if is_probe(i))}건")
    for i in cut:
        a(f"{i:04d} [{tag(i)}] {full(base[i])} | A5c {V(H, i)} → 줄 끊음 {vstr(cols['되돌림 줄 끊음'][i])} | 자리: {site(i)}")
    a("")
    neg2 = [i for i in range(n) if not fire(cols[H][i]) and any(e["kind"] == "일반" and e["neg"] and "면제" not in e["front"] for e in ev[i])]
    pick = [i for i in neg2 if any(e["kind"] == "일반" and e["neg"] and re.match(r"한정[-,·:–—]|한정.*사항(없|아님|아니)", e["clause"]) for e in ev[i])]
    a(f"## ② 「한정 - 특기사항 없음」 처럼 다른 명사구의 부정어로 미발동 — 가려 뽑음(「한정」 바로 뒤 하이픈 · 쉼표 · 가운뎃점 · 쌍점, 또는 「…사항」 + 없/아님/아니) 모집단 {sum(1 for i in pick if not is_probe(i))}건 · 탐침 {sum(1 for i in pick if is_probe(i))}건")
    for i in pick:
        a(f"{i:04d} [{tag(i)}] {full(base[i])} | A4 {V('A4', i)} · A5c {VV(i)} | 근거: {evid(ev[i])} | 자리: {site(i)}")
    a(f"### 참고: A5c 미발동 중 그 밖 갈래 「한정」 이 뒤 창 부정으로 지워진 문장 전부 — 모집단 {sum(1 for i in neg2 if not is_probe(i))}건 · 탐침 {sum(1 for i in neg2 if is_probe(i))}건(가려 뽑기 밖은 「되지 않습니다」 류)")
    for i in neg2:
        if i not in pick:
            a(f"{i:04d} [{tag(i)}] {full(base[i])} | A5c {VV(i)} | 근거: {evid(ev[i])}")
    a("")
    NB = r"(없다|해당사항없습니다|표명하지아니|없지않)"
    nb_re = re.compile(r"한정(감사의견|의견)(\((연결|별도)\))*[이가은는도을를]?" + NB)
    sp_re = re.compile(r"한정\s*(\(\s*限定\s*\)|（\s*限定\s*）)?\s*(감사\s*의견|의견)\s*(\(\s*(연결|별도)\s*\)\s*)*[이가은는도을를]?\s*해당\s+사항\s*없")
    three = []
    for i in range(n):
        sq = GLOSS_RE.sub("한정", squash(base[i]))
        m = nb_re.search(sq)
        sp = sp_re.search(unicodedata.normalize("NFKC", base[i]))
        if m or sp:
            three.append((i, m.group(len(m.groups())) if m else "해당 사항 없음(띄어쓰기 변형)"))
    a(f"## ③ 예외 밖 이웃 꼴(없다 · 해당사항 없습니다 · 「해당 사항 없음」 띄어쓰기 변형 · 표명하지 아니 · 없지 않음)이 용어 바로 뒤 — 모집단 {sum(1 for i, _ in three if not is_probe(i))}건 · 탐침 {sum(1 for i, _ in three if is_probe(i))}건")
    a("#    띄어쓰기 변형은 공백을 지운 뒤 「해당사항없음」 과 같은 글자열이라 E1 예외로 지워짐(판정은 붙여 쓴 꼴과 같음)")
    for i, what in three:
        a(f"{i:04d} [{tag(i)}] {full(base[i])} | 꼴 「{what}」 | A4 {V('A4', i)} · A5c {VV(i)} | 자리: {site(i)}")
    a("")
    four = [i for i in range(n) if any(ch in base[i] for ch in NFKC_PARENS)]
    a(f"## ④ 전각 밖 NFKC 괄호({' '.join(NFKC_PARENS)}) 묶음이 든 문장 — 모집단 {sum(1 for i in four if not is_probe(i))}건 · 탐침 {sum(1 for i in four if is_probe(i))}건")
    for i in four:
        a(f"{i:04d} [{tag(i)}] {full(base[i])} | A4 {V('A4', i)} · A5c {VV(i)} | 자리: {site(i)}")
    open(nb_dest, "w", encoding="utf-8").write("\n".join(N) + "\n")
    print(f"pop {len(pop)} · base {n} · A4→A5c changed {len(changed)} (unattributed {len(unattr)}) · A5b→A5c {len(d55)} · latch1 {len(latch1)}/{len(no_q)} · latch2 {len(latch2)} · latch3 {len(latch3)}/{len(c['pa'])} · "
          f"latch① {len(newfire)}/{len(up5)} · latch② {len(newclear)} · fidelity {len(infidel)} · L1 {len(L1)} L3 {len(L3)} L4 {len(L4)} other {len(other)} · ① {len(one)} cut {len(cut)} · ② {len(pick)} · ③ {len(three)} · ④ {len(four)}")
    return 2 if latch1 or latch2 or latch3 or newfire or infidel or unattr else 0


if __name__ == "__main__":
    if "--cache" in sys.argv:
        k = sys.argv.index("--cache")
        cache = json.load(open(sys.argv[k + 1], encoding="utf-8"))
        args = sys.argv[1:k] + sys.argv[k + 2:]
    else:
        args = sys.argv[1:]
        cache = collect()
    sys.exit(report(cache, os.path.abspath(args[0]), os.path.abspath(args[1])))
