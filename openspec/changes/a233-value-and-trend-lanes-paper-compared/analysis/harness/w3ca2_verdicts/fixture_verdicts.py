#!/usr/bin/env python3
# a233 W3c-A2 픽스처 전수 판정 diff 하네스(D10 86 조건 5 — 「새로 거부하는 정상 문장이 있는지는 이 diff 가 답한다」).
# 모집단은 손으로 고르지 않음:
#   (1) 시험이 실제로 감사의견 해석기에 넣는 문자열 — 패키지 사본에서 dartAuditClassify(*op) · dartAuditStrip(raw) 입구에 기록 줄을 넣고
#       패키지 시험 전부를 돌려 모음(부른 시험 파일은 호출 스택의 맨 바깥 *_test.go 프레임 = 시험 함수의 파일). 생성 문자열(루프 · strings.Repeat)도 들어감.
#   (2) testdata/ 의 모든 .json 에서 키 「adt_opinion」 의 문자열 값(시험이 안 넣어도 셈).
# 세 판으로 분류: d99cae19d(W3c-A 전) · f57b3badb(W3c-A) · 작업 트리(W3c-A2 수리 뒤) — 판마다 패키지 사본에 덤프 시험 하나를 넣어 dartAuditClassify 를 부름.
# 사본은 tools/a233-w3ca2-<용도>-<pid>/ 에만 만들고 끝나면 지움. 시험은 메모리 상한 6G cgroup 에서 돎(2026-12-08 호스트 OOM 재발 방지).
# 실호출 0: 시험은 testdata · 합성 입력 · 가짜 전송 · 가짜 시계만 씀.
# 실행: python3 -I <this> <출력 파일>   (저장소 루트는 이 파일 위치에서 git 으로 유도)
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
PID = os.getpid()
SCRATCH = os.path.join(os.path.dirname(ROOT), ".scratch-w3ca2")
REVS = [("d99cae19d", "d99cae19d"), ("f57b3badb", "f57b3badb"), ("after", None)]  # None = 작업 트리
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
REASONS_FILE = os.path.join(HERE, "reasons.json")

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
    cap = os.path.join(ROOT, "tools", f"a233-w3ca2-capture-{PID}")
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
    ver = os.path.join(ROOT, "tools", f"a233-w3ca2-verdicts-{PID}")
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
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3ca2-")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale}")
    pkg_before = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    reasons = json.load(open(REASONS_FILE, encoding="utf-8")) if os.path.exists(REASONS_FILE) else {}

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

    cols = {}
    shas = {}
    for name, rev in REVS:
        shas[name], cols[name] = classify(rev, pop + PROBES)
    probe_cols = {n: cols[n][len(pop):] for n in cols}
    cols = {n: cols[n][:len(pop)] for n in cols}

    pkg_after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if pkg_after != pkg_before:
        sys.exit("source package changed during the run")

    changed, unexplained, newly_rejected = [], [], []
    for i, raw in enumerate(pop):
        a, b, c = (vstr(cols[n][i]) for n, _ in REVS)
        if a != b or b != c:
            why = reasons.get(raw)
            changed.append((i, raw, a, b, c, why))
            if not why:
                unexplained.append(raw)
        if cols["f57b3badb"][i][0] == "pass" and cols["after"][i][0] != "pass":
            newly_rejected.append((i, raw, b, c))

    L = []
    w = L.append
    if unexplained:
        w(f"!!! 설명 못 하는 변화 {len(unexplained)}건 — 병합하지 않음(D10 86 조건 5). 아래 「바뀐 문장」 의 사유 빈 줄.")
    w(f"# W3c-A2 픽스처 전수 판정 diff — 측정 {time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}, "
      f"HEAD {sh(['git', '-C', ROOT, 'rev-parse', '--short=9', 'HEAD']).stdout.strip()}, {sh(['go', 'version']).stdout.split()[2]}")
    w(f"# 하네스: openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w3ca2_verdicts/fixture_verdicts.py (사유: reasons.json)")
    w(f"# opendart_audit.go sha256: " + " · ".join(f"{n}={shas[n][:16]}" for n, _ in REVS))
    w(f"# 모집단: 해석기 입구 기록 {len(rows)}회(사본 패키지 시험 rc {rc}, 기록 줄 탓 FAIL {fails or '없음'}) + testdata adt_opinion {len(td)}건 → 서로 다른 문자열 {len(pop)}건")
    w(f"#   입구별: classify {sum(1 for r in pop if 'classify' in entries[r])} · strip 만 {sum(1 for r in pop if entries[r] == {'strip'})} · testdata 만 {sum(1 for r in pop if entries[r] == {'testdata'})}")
    w("#   자리별 문자열 수(한 문자열이 여러 자리면 자리마다 셈): " + " · ".join(f"{k} {v}" for k, v in sorted(per_file.items())))
    w(f"# 판정 세 열: d99cae19d(W3c-A 전) → f57b3badb(W3c-A) → after(W3c-A2). 판정 = dartAuditClassify(의견) — 비적정[걸린 낱말] · 통과 · 확인불가[사유]")
    w("")
    w(f"## 바뀐 문장 {len(changed)}건 (세 열 중 하나라도 다름)")
    for i, raw, a, b, c, why in changed:
        w(f"C{i:04d} {show(raw)}")
        w(f"      {a} → {b} → {c} | 자리: {', '.join(sorted(srcs[raw]))}")
        w(f"      사유: {why or '(없음 — 설명 못 하는 변화)'}")
    w("")
    w(f"## 새로 거부하는 정상 문장(f57b3badb 통과 → after 비적정 · 확인 불가) {len(newly_rejected)}건")
    if not newly_rejected:
        w("(0건)")
    for i, raw, b, c in newly_rejected:
        w(f"N{i:04d} {show(raw)} | {b} → {c}")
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
        a, b, c = (vstr(cols[n][i]) for n, _ in REVS)
        mark = "*" if (a != b or b != c) else " "
        w(f"{mark}{i:04d} {a} | {b} | {c} | {show(raw)} | {', '.join(sorted(srcs[raw]))}")
    open(dest, "w", encoding="utf-8").write("\n".join(L) + "\n")
    print(f"population {len(pop)} · changed {len(changed)} · unexplained {len(unexplained)} · newly rejected {len(newly_rejected)}")
    sys.exit(2 if unexplained else 0)


main()
