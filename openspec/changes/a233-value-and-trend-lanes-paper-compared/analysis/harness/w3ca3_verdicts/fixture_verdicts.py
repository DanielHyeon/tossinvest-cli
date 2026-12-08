#!/usr/bin/env python3
# a233 W3c-A3 픽스처 전수 판정 diff + 성질 하네스(W3c-A2 하네스 ../w3ca2_verdicts/fixture_verdicts.py 를 네 열로 늘림 — 같은 모집단 뽑기 · 같은 사본 규칙).
# 성질(D10 86 의 귀결): 판정(「한정(限定)」 이 든 문장) = 판정(묶음을 지운 문장) — 판정 · 걸린 낱말 · 사유. (a) 묶음 든 s 와 지운 s, (b) 「한정」 든 s 와 「한정」 마다 묶음을 끼운 s'.
# 모집단은 손으로 고르지 않음:
#   (1) 시험이 실제로 감사의견 해석기에 넣는 문자열 — 패키지 사본에서 dartAuditClassify(*op) · dartAuditStrip(raw) 입구에 기록 줄을 넣고
#       패키지 시험 전부를 돌려 모음(부른 시험 파일은 호출 스택의 맨 바깥 *_test.go 프레임 = 시험 함수의 파일). 생성 문자열(루프 · strings.Repeat)도 들어감.
#   (2) testdata/ 의 모든 .json 에서 키 「adt_opinion」 의 문자열 값(시험이 안 넣어도 셈).
# 네 판으로 분류: d99cae19d(W3c-A 전) · f57b3badb(W3c-A) · eeb7b106b(W3c-A2) · 작업 트리(W3c-A3 수리 뒤) — 판마다 패키지 사본에 덤프 시험 하나를 넣어 dartAuditClassify 를 부름.
# 사본은 tools/a233-w3ca3-<용도>-<pid>/ 에만 만들고 끝나면 지움. 시험은 메모리 상한 6G cgroup 에서 돎(2026-12-08 호스트 OOM 재발 방지).
# 실호출 0: 시험은 testdata · 합성 입력 · 가짜 전송 · 가짜 시계만 씀.
# 실행: python3 -I <this> <출력 파일>   (저장소 루트는 이 파일 위치에서 git 으로 유도)
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time, unicodedata

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
PID = os.getpid()
SCRATCH = os.path.join(os.path.dirname(ROOT), ".scratch-w3ca3")
REVS = [("d99cae19d", "d99cae19d"), ("f57b3badb", "f57b3badb"), ("eeb7b106b", "eeb7b106b"), ("after", None)]  # None = 작업 트리
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

CAPTURE_GO = '''package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var w3ca2CapMu sync.Mutex

// w3ca2Capture 는 해석기 입구로 들어온 문자열과 부른 시험 파일을 한 줄 JSON 으로 덧붙임(하네스 사본 전용).
func w3ca2Capture(entry, raw string) {
	p := os.Getenv("W3CA2_CAPTURE")
	if p == "" {
		return
	}
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	// 맨 바깥 *_test.go 프레임(시험 함수 자신) — 안쪽 첫 프레임은 s6Verdict 같은 공용 도우미의 파일이라 자리를 잘못 셈
	src := "?"
	for {
		f, more := fr.Next()
		if strings.HasSuffix(f.File, "_test.go") {
			src = filepath.Base(f.File)
		}
		if !more {
			break
		}
	}
	b, _ := json.Marshal([]string{entry, src, raw})
	w3ca2CapMu.Lock()
	defer w3ca2CapMu.Unlock()
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\\n')); err != nil {
		panic(err)
	}
}
'''

DUMP_TEST_GO = '''package main

import (
	"encoding/json"
	"os"
	"testing"
)

// TestZZW3ca2Dump 는 모집단 문자열마다 dartAuditClassify 결과(판정 · 걸린 낱말 · 확인 불가 사유)를 씀(하네스 사본 전용).
func TestZZW3ca2Dump(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("W3CA2_IN"))
	if err != nil {
		t.Fatal(err)
	}
	var in []string
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	out := make([][3]string, len(in))
	for i, s := range in {
		o, w, r := dartAuditClassify(&s)
		out[i] = [3]string{string(o), w, r}
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("W3CA2_OUT"), b, 0o600); err != nil {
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

# 판정이 바뀐 문장의 사유(문장 → (바뀐 판 구간, 사유)). 하네스는 사유가 없는 변화를 맨 위 「설명 못 하는 변화」 로 냄 — 사유를 지어 맞추지 않음.
REASONS = {}  # 아래 REASONS_FILE 에서 읽음(문장 원문 JSON 키)
REASONS_FILE = os.path.join(HERE, "reasons.json")  # eeb7b106b → after 에서 바뀐 문장 · 이번에 새로 든 문장의 사유
REASONS_A2 = os.path.join(HERE, "..", "w3ca2_verdicts", "reasons.json")  # d99 → f57 → eeb 사유(W3c-A2 가 적음)
ACCEPTED = (10, 14)  # (새로 통과, 새로 거부) — Manager 가 2026-12-09 성질 (a) 의 결과로 받은 수(이와 다르면 멈춤)
GLOSS_RE = re.compile("한정[ \t\u3000]*[(（][ \t\u3000]*限定[ \t\u3000]*[)）]")

# 리뷰 탐침(모집단 밖 — gstack 자기 리뷰가 손 추적으로 든 문장, 판정은 실측만 적고 시험으로 고정하지 않음: Manager 결정 항목)
PROBES = [
    "적정의견. 한정(限定)의견 없음",    # 「(限定)」 이 「한정」 과 「의견」 사이 — 판정 용어 꼴 규칙을 건너뜀(리뷰 CRITICAL, W3c-A 부터)
    "적정의견. 한정의견 없음",          # 대조(묶음 없음)
    "적정의견.한정(限定) 의견 없음",
    "한정(限定)감사의견 없음",
    "한정(限定)의견이 아님",
    "적정(연결), 한정(限定) - 해당 없음",
    "적정 의견, 한정 - 해당 없음",       # 대조(기존 기록 누수, s6-audit-ab.txt)
    "한정(限定)되는 것으로 해석되지 않습니다",  # 묶음 4자가 12자 창을 먹음
    "한정되는 것으로 해석되지 않습니다",  # 대조
    "한정︵限定︶되지 않습니다",          # NFKC 가 「(」「)」 로 바꾸는 다른 괄호(U+FE35/6)
    "한정﹙限定﹚되지 않습니다",          # U+FE59/A
    "한정⁽限定⁾되지 않습니다",           # U+207D/E
    "적정의견. 한정(限定)되지 않습니다. (연결)",
    "비한정(限定) 의견",                # 「한정」 으로 끝나는 다른 낱말 — 지금 판정 실측만(규칙 없음)
    "비한정 의견",
    "적정의견. 비한정(限定)되지 않습니다",
    "적정의견. 비한정되지 않습니다",
    "적정(限定)의견",                   # 「한정」 이 아닌 낱말 뒤 묶음 — 걷어내지 않음
    "부적정(限定)",
    "의견(限定) 적정",
    "적정의견. 한정(限定)(限定)되지 않습니다",
]


def sh(cmd, **kw):
    return subprocess.run(cmd, capture_output=True, text=True, **kw)


def sha(path):
    return hashlib.sha256(open(path, "rb").read()).hexdigest()


def go_test(cwd, env, run=None):
    cmd = MEMCAP + ["rtk", "proxy", "go", "test", "-count=1"] + (["-run", run] if run else []) + ["."]
    r = sh(cmd, cwd=cwd, env={**os.environ, **env}, timeout=1200)
    out = r.stdout + r.stderr
    if "signal: killed" in out or "[build failed]" in out or "[setup failed]" in out or re.search(r"^panic: ", out, re.M):
        sys.exit(f"go test in {cwd} did not run cleanly:\n{out[-3000:]}")
    return r.returncode, out


def capture():
    cap = os.path.join(ROOT, "tools", f"a233-w3ca3-capture-{PID}")
    log = os.path.join(SCRATCH, f"capture-{PID}.jsonl")
    shutil.copytree(PKG, cap)
    try:
        p = os.path.join(cap, "opendart_audit.go")
        s = open(p, encoding="utf-8").read()
        for old, new in HOOKS:
            assert s.count(old) == 1, f"hook anchor not unique: {old!r}"
            s = s.replace(old, new, 1)
        open(p, "w", encoding="utf-8").write(s)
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


def classify(rev, pop):
    ver = os.path.join(ROOT, "tools", f"a233-w3ca3-verdicts-{PID}")
    inp, outp = os.path.join(SCRATCH, f"pop-{PID}.json"), os.path.join(SCRATCH, f"out-{PID}.json")
    os.makedirs(ver)
    try:
        if rev is None:
            shutil.rmtree(ver)
            shutil.copytree(PKG, ver)
        else:
            tar = subprocess.run(["git", "-C", ROOT, "archive", "--format=tar", f"{rev}:tools/a233-lane-paper-compare"],
                                 capture_output=True, check=True).stdout
            with tarfile.open(fileobj=io.BytesIO(tar)) as t:
                t.extractall(ver, filter="data")
        audit_sha = sha(os.path.join(ver, "opendart_audit.go"))
        open(os.path.join(ver, "zz_w3ca2_dump_test.go"), "w", encoding="utf-8").write(DUMP_TEST_GO)
        json.dump(pop, open(inp, "w", encoding="utf-8"), ensure_ascii=False)
        rc, out = go_test(ver, {"W3CA2_IN": inp, "W3CA2_OUT": outp}, run="^TestZZW3ca2Dump$")
        if rc != 0:
            sys.exit(f"dump failed for {rev}:\n{out[-2000:]}")
        res = json.load(open(outp, encoding="utf-8"))
    finally:
        shutil.rmtree(ver, ignore_errors=True)
        for f in (inp, outp):
            if os.path.exists(f):
                os.remove(f)
    return audit_sha, res


def show(s, n=90):
    j = json.dumps(s, ensure_ascii=False)
    if len(j) <= n:
        return j
    return j[:n] + f"…(len {len(s)} · sha256 {hashlib.sha256(s.encode()).hexdigest()[:12]})"


def vstr(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.replace('audit_opinion_', '')}]"}[o]


def main():
    dest = os.path.abspath(sys.argv[1])
    os.makedirs(SCRATCH, exist_ok=True)
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3ca")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale}")
    pkg_before = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    reasons = json.load(open(REASONS_FILE, encoding="utf-8")) if os.path.exists(REASONS_FILE) else {}
    reasons_a2 = json.load(open(REASONS_A2, encoding="utf-8"))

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
    per_file = {}
    for raw in pop:
        for s in srcs[raw]:
            per_file[s] = per_file.get(s, 0) + 1

    base = pop + PROBES
    # 성질 입력: (a) 묶음 든 s → 묶음 지운 s(한 「한정」 에 묶음 둘이면 지운 뒤에도 묶음이 남아 (a) 밖), (b) 「한정」 든 s(묶음 없는 것) → 「한정」 마다 묶음 끼움
    pa = [(s, GLOSS_RE.sub("한정", s)) for s in base if GLOSS_RE.search(s)]
    pa_double = [s for s, p in pa if GLOSS_RE.search(p)]
    pa = [(s, p) for s, p in pa if not GLOSS_RE.search(p)]
    # NFKC 뒤에야 묶음이 되는 글자(︵ ﹙ ⁽ 등)를 가진 문자열은 (a) 의 원문 치환으로 못 걷고 (b) 에 넣으면 묶음이 둘이 되므로 둘 다에서 뺌(개수는 머리에 적음)
    pk = [s for s in base if not GLOSS_RE.search(s) and GLOSS_RE.search(unicodedata.normalize("NFKC", s))]
    pb = [(s, s.replace("한정", "한정(限定)")) for s in base if "한정" in s and not GLOSS_RE.search(unicodedata.normalize("NFKC", s))]
    extra = [p for _, p in pa] + [p for _, p in pb]
    cols = {}
    shas = {}
    for name, rev in REVS:
        shas[name], cols[name] = classify(rev, base + extra)
    allv = {n: dict(zip(base + extra, cols[n])) for n in cols}
    probe_cols = {n: cols[n][len(pop):len(base)] for n in cols}
    cols = {n: cols[n][:len(pop)] for n in cols}

    pkg_after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if pkg_after != pkg_before:
        sys.exit("source package changed during the run")

    changed, unexplained, newly_rejected, newly_passing = [], [], [], []
    for i, raw in enumerate(pop):
        v = [vstr(cols[n][i]) for n, _ in REVS]
        if len(set(v)) > 1:
            late = v[2] != v[3]
            why = reasons.get(raw) if late else (reasons.get(raw) or reasons_a2.get(raw))
            changed.append((i, raw, v, why, late))
            if not why:
                unexplained.append(raw)
        if cols["eeb7b106b"][i][0] == "pass" and cols["after"][i][0] != "pass":
            newly_rejected.append((i, raw, v[2], v[3]))
        if cols["eeb7b106b"][i][0] != "pass" and cols["after"][i][0] == "pass":
            newly_passing.append((i, raw, v[2], v[3]))
    plain_of = dict(pa)  # 묶음 하나 든 문자열 → 묶음 지운 평문(성질 (a) 짝)
    # 걸쇠: 묶음 없는 문자열(NFKC 뒤 기준)은 A3 가 건드릴 까닭이 없음 — eeb7b106b → after 판정 변화는 0 이어야 함
    nogloss = [i for i, raw in enumerate(pop) if not GLOSS_RE.search(unicodedata.normalize("NFKC", raw))]
    nogloss_late = [pop[i] for i in nogloss if vstr(cols["eeb7b106b"][i]) != vstr(cols["after"][i])]
    # Manager 수용(2026-12-09): 새로 통과 · 새로 거부는 성질 (a) 의 결과일 때만 — 전부 묶음 든 문자열이고 after 판정 = 평문 after 판정
    def by_property(lst):
        return all(raw in plain_of and allv["after"][raw] == allv["after"][plain_of[raw]] for _, raw, _, _ in lst)
    accepted = by_property(newly_passing) and by_property(newly_rejected) and (len(newly_passing), len(newly_rejected)) == ACCEPTED
    # 「묶음을 걷으면 「평문」 — 평문 판정 V」 꼴 사유는 실측과 대조(사유가 판정을 지어 맞추지 못하게)
    bad_reasons = []
    for i, raw, v, why, _ in changed:
        m = why and re.match(r"묶음을 걷으면 「(.*)」 — 평문 판정 ([^\s(]+)", why, re.S)
        if m and (plain_of.get(raw) != m.group(1) or vstr(allv["after"][m.group(1)]) != m.group(2)):
            bad_reasons.append(raw)
    json.dump([{"raw": raw, "v": v, "late": late, "a2": bool(reasons_a2.get(raw)), "plain": plain_of.get(raw),
                "plain_v": [vstr(allv[n][plain_of[raw]]) for n, _ in REVS] if raw in plain_of else None}
               for _, raw, v, _, late in changed], open(os.path.join(SCRATCH, "changed-rows.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1)
    prop = {}
    for n, _ in REVS:
        fa = [(s, p) for s, p in pa if allv[n][s] != allv[n][p]]
        fb = [(s, p) for s, p in pb if allv[n][s] != allv[n][p]]
        prop[n] = (fa, fb)

    L = []
    w = L.append
    if unexplained:
        w(f"!!! 설명 못 하는 변화 {len(unexplained)}건 — 병합하지 않음(D10 86 조건 5). 아래 「바뀐 문장」 의 사유 빈 줄.")
    if bad_reasons:
        w(f"!!! 사유가 실측과 다름 {len(bad_reasons)}건: {[show(r, 40) for r in bad_reasons]}")
    if nogloss_late:
        w(f"!!! 묶음 없는 문자열(NFKC 뒤 기준)의 eeb7b106b → after 판정 변화 {len(nogloss_late)}건 — 멈춤: {[show(r, 40) for r in nogloss_late]}")
    if (newly_passing or newly_rejected) and not accepted:
        w(f"!!! 새로 통과하는 문장 {len(newly_passing)}건 · 새로 거부 {len(newly_rejected)}건 — 성질 (a) 의 결과가 아니거나 수가 수용한 {ACCEPTED} 와 다름 — 멈춤.")
    w(f"# 걸쇠: 묶음 없는 문자열(NFKC 뒤 기준) {len(nogloss)}건의 eeb7b106b → after 판정 변화 {len(nogloss_late)}건")
    if accepted:
        w(f"# 새로 통과하는 문장 {len(newly_passing)}건 · 새로 거부하는 문장 {len(newly_rejected)}건 — 성질 (a) 의 결과 — Manager 수용 2026-12-09(전부 묶음 든 문자열 · after 판정 = 묶음 지운 평문 판정)")
    w(f"# W3c-A3 픽스처 전수 판정 diff — 측정 {time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}, "
      f"HEAD {sh(['git', '-C', ROOT, 'rev-parse', '--short=9', 'HEAD']).stdout.strip()}, {sh(['go', 'version']).stdout.split()[2]}")
    w(f"# 하네스: openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3ca3_verdicts/fixture_verdicts.py (사유: reasons.json · ../w3ca2_verdicts/reasons.json)")
    w(f"# opendart_audit.go sha256: " + " · ".join(f"{n}={shas[n][:16]}" for n, _ in REVS))
    w(f"# 모집단: 해석기 입구 기록 {len(rows)}회(사본 패키지 시험 rc {rc}, 기록 줄 탓 FAIL {fails or '없음'}) + testdata adt_opinion {len(td)}건 → 서로 다른 문자열 {len(pop)}건")
    w(f"#   입구별: classify {sum(1 for r in pop if 'classify' in entries[r])} · strip 만 {sum(1 for r in pop if entries[r] == {'strip'})} · testdata 만 {sum(1 for r in pop if entries[r] == {'testdata'})}")
    w("#   자리별 문자열 수(한 문자열이 여러 자리면 자리마다 셈): " + " · ".join(f"{k} {v}" for k, v in sorted(per_file.items())))
    w(f"# 판정 네 열: d99cae19d(W3c-A 전) → f57b3badb(W3c-A) → eeb7b106b(W3c-A2) → after(W3c-A3). 판정 = dartAuditClassify(의견) — 비적정[걸린 낱말] · 통과 · 확인불가[사유]")
    w(f"# 사유: eeb7b106b → after 가 바뀐 줄은 reasons.json(W3c-A3), 그 앞 판만 바뀐 줄은 ../w3ca2_verdicts/reasons.json(W3c-A2)")
    w("")
    w("## 성질 (a) · (b) — 모집단 + 탐침, 판정 · 걸린 낱말 · 사유 비교(원문 문장 제외)")
    w(f"# (a) 묶음 든 문자열 {len(pa)}건(한 「한정」 에 묶음 둘이라 (a) 밖 {len(pa_double)}건: {[show(s, 40) for s in pa_double]}) · (b) 「한정」 든 묶음 없는 문자열 {len(pb)}건 · NFKC 뒤에만 묶음이라 (a)(b) 밖 {len(pk)}건: {[show(s, 40) for s in pk]}")
    for n, _ in REVS:
        fa, fb = prop[n]
        w(f"{n}: (a) 어긋남 {len(fa)} · (b) 어긋남 {len(fb)}")
    for s, p in prop["after"][0] + prop["after"][1]:
        w(f"  after 어긋남: {show(s)} {vstr(allv['after'][s])} ↔ {show(p)} {vstr(allv['after'][p])}")
    w("")
    late = [c for c in changed if c[4]]
    w(f"## 바뀐 문장 {len(changed)}건 (네 열 중 하나라도 다름) — 그중 eeb7b106b → after 가 바뀐 것 {len(late)}건은 아래 「W3c-A3 이 바꾼 문장」")
    w(f"### W3c-A3 이 바꾼 문장 {len(late)}건")
    for i, raw, v, why, _ in late:
        w(f"C{i:04d} {show(raw)}")
        w(f"      {' → '.join(v)} | 자리: {', '.join(sorted(srcs[raw]))}")
        w(f"      사유: {why or '(없음 — 설명 못 하는 변화)'}")
    w(f"### 앞 판만 바뀐 문장 {len(changed) - len(late)}건(eeb7b106b → after 불변)")
    for i, raw, v, why, is_late in changed:
        if not is_late:
            w(f"C{i:04d} {show(raw)} | {' → '.join(v)} | 사유: {why or '(없음 — 설명 못 하는 변화)'}")
    w("")
    w(f"## 새로 거부하는 정상 문장(eeb7b106b 통과 → after 비적정 · 확인 불가) {len(newly_rejected)}건")
    if not newly_rejected:
        w("(0건)")
    elif accepted:
        w(f"# {len(newly_rejected)}건 — 성질 (a) 의 결과 — Manager 수용 2026-12-09")
    for i, raw, b, c in newly_rejected:
        w(f"N{i:04d} {show(raw)} | {b} → {c}")
    w("")
    w(f"## 새로 통과하는 문장(eeb7b106b 비적정 · 확인 불가 → after 통과) {len(newly_passing)}건")
    if not newly_passing:
        w("(0건)")
    elif accepted:
        w(f"# {len(newly_passing)}건 — 성질 (a) 의 결과 — Manager 수용 2026-12-09")
    for i, raw, b, c in newly_passing:
        w(f"T{i:04d} {show(raw)} | {b} → {c}")
    w("")
    w("## 나머지(D10 86 — 고치지 않는 비대칭) 대조: 「한정되지 않습니다」 + 범위 표지 앞/뒤 문장")
    for i, raw in enumerate(pop):
        if "한정되지않습니다" in re.sub(r"\s", "", raw) and ("(연결)" in raw or "(별도)" in raw) and len(raw) < 200:
            w(f"R{i:04d} {show(raw)} | " + " → ".join(vstr(cols[n][i]) for n, _ in REVS))
    w("")
    w(f"## 리뷰 탐침 {len(PROBES)}건(모집단 밖 — 실측만, 시험 고정 없음, Manager 결정 항목)")
    for k, raw in enumerate(PROBES):
        w(f"P{k:02d} {show(raw)} | " + " → ".join(vstr(probe_cols[n][k]) for n, _ in REVS))
    w("")
    w(f"## 전체 {len(pop)}건")
    for i, raw in enumerate(pop):
        v = [vstr(cols[n][i]) for n, _ in REVS]
        mark = "*" if len(set(v)) > 1 else " "
        w(f"{mark}{i:04d} {' | '.join(v)} | {show(raw)} | {', '.join(sorted(srcs[raw]))}")
    open(dest, "w", encoding="utf-8").write("\n".join(L) + "\n")
    fa, fb = prop["after"]
    print(f"population {len(pop)} · changed {len(changed)} (late {len(late)}) · unexplained {len(unexplained)} · newly rejected {len(newly_rejected)} · newly passing {len(newly_passing)} · property after (a) {len(fa)}/{len(pa)} (b) {len(fb)}/{len(pb)}")
    print(f"no-gloss eeb→after {len(nogloss_late)}/{len(nogloss)} · bad reasons {len(bad_reasons)} · accepted {accepted}")
    sys.exit(2 if unexplained or bad_reasons or nogloss_late or ((newly_passing or newly_rejected) and not accepted) or fa or fb else 0)


main()
