#!/usr/bin/env python3
# a233 W3c-A7 전수 판정 before/after — dartAuditCurrentVerdict 에 들어온 입력 전부(DartAudit 값)를 편집 전 · 후 코드로 판정해 견줌.
# 방식은 W3c-A3 ~ A6 의 fixture_verdicts.py 와 같음(캡처 → 덤프): 패키지 사본의 dartAuditCurrentVerdict 입구에 캡처를 끼워 시험 스위트 전체를 돌리고,
#   base(ac016b8dd = 로트 기준) 스위트 캡처(K) ∪ 작업 트리 스위트 캡처(N — 이 로트가 더한 시험 입력)를 모집단으로, 두 코드의 판정을 덤프 시험으로 뽑음.
# 열: base = ac016b8dd 의 도구 폴더(git archive) · A7 = 작업 트리 사본. 기간 이름(Period) 별 dartAuditIsCurrent 전후도 따로 적음.
# 걸쇠(멈춤 조건 — 어기면 rc 1, 브리프 「진짜로 멈출 조건」): 모집단 전체에서 판정이 바뀐 줄의 방향이 「확인 불가 → 통과 / 비적정 / 확인 불가(사유만)」 밖이면 멈춤
#   (「통과 → 다른 판정」 · 「비적정 → 다른 판정」 0). base 스위트 캡처(K)의 바뀐 줄은 따로 셈(기존 시험 입력).
# 사본은 tools/a233-w3ca7-<용도>-<pid>/ 에만 만들고 끝나면 지움. go test 는 메모리 상한 6G cgroup 에서만 돎(올리지 않음). 실호출 0. 원본 패키지 sha256 전후 대조.
# 실행: python3 -I <this> <출력 txt>
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
OUT = os.path.abspath(sys.argv[1])
BASE_REV = "ac016b8dd"
PID = os.getpid()
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
TMP = os.path.join(os.path.dirname(OUT), f"w3ca7-verdicts-tmp-{PID}")

SIG = "func dartAuditCurrentVerdict(a DartAudit) DartAuditVerdict {\n"
HOOK = (SIG, SIG + "\tw3ca7Capture(a)\n")

CAPTURE_GO = '''package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var w3ca7CapMu sync.Mutex

// w3ca7Capture 는 dartAuditCurrentVerdict 입구로 들어온 값과 부른 시험 파일(맨 바깥 *_test.go 프레임)을 한 줄 JSON 으로 덧붙임(하네스 사본 전용).
func w3ca7Capture(a DartAudit) {
	p := os.Getenv("W3CA7_CAPTURE")
	if p == "" {
		return
	}
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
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
	b, _ := json.Marshal(struct {
		Src string    `json:"src"`
		A   DartAudit `json:"a"`
	}{src, a})
	w3ca7CapMu.Lock()
	defer w3ca7CapMu.Unlock()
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

// TestZZW3ca7Dump 는 입력 DartAudit 마다 dartAuditCurrentVerdict 결과를, 기간 이름마다 dartAuditIsCurrent 결과를 씀(하네스 사본 전용).
func TestZZW3ca7Dump(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("W3CA7_IN"))
	if err != nil {
		t.Fatal(err)
	}
	var in struct {
		Audits  []DartAudit `json:"audits"`
		Periods []string    `json:"periods"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	var out struct {
		Verdicts []DartAuditVerdict `json:"verdicts"`
		Current  []bool             `json:"current"`
	}
	for _, a := range in.Audits {
		out.Verdicts = append(out.Verdicts, dartAuditCurrentVerdict(a))
	}
	for _, p := range in.Periods {
		out.Current = append(out.Current, dartAuditIsCurrent(p))
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("W3CA7_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}
'''


def sh(cmd, **kw):
    return subprocess.run(cmd, capture_output=True, text=True, **kw)


def sha(p):
    return hashlib.sha256(open(p, "rb").read()).hexdigest()


def go_test(cwd, env, run=None):
    r = sh(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1"] + (["-run", run] if run else []) + ["."], cwd=cwd, env={**os.environ, **env}, timeout=1800)
    out = r.stdout + r.stderr
    if "signal: killed" in out or "[build failed]" in out or "[setup failed]" in out or re.search(r"^panic: ", out, re.M):
        sys.exit(f"go test in {cwd} did not run cleanly:\n{out[-3000:]}")
    return r.returncode, out


def patch(path, pairs):
    s = open(path, encoding="utf-8").read()
    for old, new in pairs:
        assert s.count(old) == 1, f"anchor not unique in {path}: {old[:60]!r} ({s.count(old)})"
        s = s.replace(old, new, 1)
    open(path, "w", encoding="utf-8").write(s)


def place(name, rev):
    # rev=None 이면 작업 트리 사본, 아니면 그 리비전의 도구 폴더를 git archive 로 풂
    d = os.path.join(ROOT, "tools", f"a233-w3ca7-{name}-{PID}")
    if rev is None:
        shutil.copytree(PKG, d)
    else:
        os.makedirs(d)
        tar = subprocess.run(["git", "-C", ROOT, "archive", "--format=tar", f"{rev}:tools/a233-lane-paper-compare"], capture_output=True, check=True).stdout
        with tarfile.open(fileobj=io.BytesIO(tar)) as t:
            t.extractall(d, filter="data")
    return d


def capture(name, rev):
    d, log = place("cap-" + name, rev), os.path.join(TMP, f"cap-{name}.jsonl")
    try:
        patch(os.path.join(d, "opendart_audit.go"), [HOOK])
        open(os.path.join(d, "zz_w3ca7_capture.go"), "w", encoding="utf-8").write(CAPTURE_GO)
        rc, out = go_test(d, {"W3CA7_CAPTURE": log})
        fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
        rows = [json.loads(l) for l in open(log, encoding="utf-8")]
    finally:
        shutil.rmtree(d, ignore_errors=True)
    return rc, fails, rows


def dump(name, rev, audits, periods):
    d = place("dump-" + name, rev)
    fin, fout = os.path.join(TMP, f"in-{name}.json"), os.path.join(TMP, f"out-{name}.json")
    try:
        audit = sha(os.path.join(d, "opendart_audit.go"))
        open(os.path.join(d, "zz_w3ca7_dump_test.go"), "w", encoding="utf-8").write(DUMP_TEST_GO)
        json.dump({"audits": audits, "periods": periods}, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
        rc, out = go_test(d, {"W3CA7_IN": fin, "W3CA7_OUT": fout}, run="^TestZZW3ca7Dump$")
        if rc != 0:
            sys.exit(f"dump failed for {name}:\n{out[-2000:]}")
        res = json.load(open(fout, encoding="utf-8"))
    finally:
        shutil.rmtree(d, ignore_errors=True)
    return audit, res["verdicts"] or [], res["current"] or []


def key(a):
    return json.dumps(a, ensure_ascii=False, sort_keys=True)


def vstr(v):
    o = v.get("outcome")
    if o == "nonclean":
        return f"비적정[{v.get('nonclean_word', '')}]"
    if o == "pass":
        return "통과"
    return f"확인불가[{v.get('unconfirmed', '').replace('audit_', '')}]"


def rec(v):
    # 판정 기록 전부(원문 · 문장 · 접수번호 포함) — 판정 문자열이 같아도 기록이 바뀌면 따로 셈
    return json.dumps(v, ensure_ascii=False, sort_keys=True)


def rowstr(r):
    op = "nil" if r.get("opinion") is None else json.dumps(r["opinion"], ensure_ascii=False)
    if len(op) > 80:
        op = op[:77] + "…\""
    return f"{json.dumps(r.get('period', ''), ensure_ascii=False)}/{op}/{json.dumps(r.get('auditor', ''), ensure_ascii=False)}"


def astr(a):
    rows = a.get("rows") or []
    return f"filing={json.dumps(a.get('filing_id', ''), ensure_ascii=False)} rows={len(rows)} [" + " ; ".join(rowstr(r) for r in rows) + "]"


def main():
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3ca7-")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale}")
    os.makedirs(TMP)
    before = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    try:
        rc_b, fails_b, cap_b = capture("base", BASE_REV)
        rc_a, fails_a, cap_a = capture("a7", None)
        base_keys = {key(c["a"]) for c in cap_b}
        a7_keys = {key(c["a"]) for c in cap_a}
        srcs = {}
        for c in cap_b + cap_a:
            srcs.setdefault(key(c["a"]), set()).add(c["src"])
        keys = sorted(base_keys | a7_keys)
        audits = [json.loads(k) for k in keys]
        periods = sorted({r.get("period", "") for a in audits for r in (a.get("rows") or [])})
        shas, cols, curs = {}, {}, {}
        for name, rev in [("base", BASE_REV), ("A7", None)]:
            shas[name], vs, cs = dump(name, rev, audits, periods)
            cols[name] = dict(zip(keys, vs))
            curs[name] = dict(zip(periods, cs))
    finally:
        shutil.rmtree(TMP, ignore_errors=True)
    after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if after != before:
        sys.exit("source package changed during the run")

    B, A = cols["base"], cols["A7"]
    tag = lambda k: ("K" if k in base_keys else "") + ("N" if k in a7_keys and k not in base_keys else "")
    changed = [k for k in keys if vstr(B[k]) != vstr(A[k])]
    rec_only = [k for k in keys if vstr(B[k]) == vstr(A[k]) and rec(B[k]) != rec(A[k])]

    def allowed(k):
        # 바뀌어도 되는 방향: 확인 불가 → 통과 · 비적정 · (사유만 바뀐) 확인 불가
        return B[k]["outcome"] == "unconfirmed"

    bad = [k for k in changed if not allowed(k)]
    bad_rec = [k for k in rec_only if B[k]["outcome"] != "nonclean" or A[k]["outcome"] != "nonclean"]
    k_changed = [k for k in changed if k in base_keys]
    pchanged = [p for p in periods if curs["base"][p] != curs["A7"][p]]
    o = []
    w = o.append
    w("# a233 W3c-A7 전수 판정 before/after — 모집단은 시험 픽스처다 — 실제 건수는 Manager 사전 측정(2,900 회사)에 있다(analysis/measurements/w3ca7-premeasure.txt).")
    w(f"# 측정 {time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())} · 호스트 HEAD {sh(['git', '-C', ROOT, 'rev-parse', '--short=9', 'HEAD']).stdout.strip()} · go {sh(['go', 'version']).stdout.split()[2]}")
    w(f"# 열: base = {BASE_REV}(opendart_audit.go sha256 {shas['base'][:16]}) · A7 = 작업 트리(sha256 {shas['A7'][:16]})")
    w("# 하네스: analysis/harness/w3ca7_verdicts/fixture_verdicts.py — dartAuditCurrentVerdict 입구 캡처(사본) → 덤프 시험(사본). 실호출 0.")
    w(f"# 태그: K = base 시험 스위트가 넘긴 입력({len(base_keys)} 고유) · N = 작업 트리 스위트에만 있는 입력(이 로트가 더한 시험, {len(a7_keys - base_keys)} 고유)")
    w(f"# 캡처: base 시험 rc {rc_b} 실패 {fails_b} · 호출 {len(cap_b)} / 작업 트리 시험 rc {rc_a} 실패 {fails_a} · 호출 {len(cap_a)}")
    w(f"# 고유 입력 {len(keys)} · 고유 기간 이름 {len(periods)}")
    w("")
    w("## 걸쇠")
    w(f"① 판정이 바뀐 줄 {len(changed)}(K {len(k_changed)} · N {len(changed) - len(k_changed)}) 중 「확인 불가 → …」 밖(통과 → · 비적정 →): {len(bad)}  ← 0 이어야 함(멈춤 조건)")
    w(f"② 판정 문자열은 같고 기록(원문 · 문장 · 접수번호)만 바뀐 줄 {len(rec_only)} 중 비적정 → 비적정 밖: {len(bad_rec)}  ← 0 이어야 함")
    w(f"③ 기간 이름 dartAuditIsCurrent 가 바뀐 것 {len(pchanged)}(전부 거짓 → 참이어야 함 — 참 → 거짓 {sum(1 for p in pchanged if curs['base'][p])})")
    w("")
    w(f"## 판정이 바뀐 줄 {len(changed)}(base → A7 | 부른 시험 파일 | 입력)")
    for k in changed:
        w(f"[{tag(k)}] {vstr(B[k])} → {vstr(A[k])} | {','.join(sorted(srcs[k]))} | {astr(json.loads(k))}")
    w("")
    w(f"## 기록만 바뀐 줄 {len(rec_only)}")
    for k in rec_only:
        w(f"[{tag(k)}] {vstr(B[k])} | {rec(B[k])} → {rec(A[k])} | {astr(json.loads(k))}")
    w("")
    w(f"## 기간 이름 당기 판정이 바뀐 것 {len(pchanged)}(base → A7)")
    for p in pchanged:
        w(f"{curs['base'][p]} → {curs['A7'][p]} | {json.dumps(p, ensure_ascii=False)}")
    w("")
    w(f"## 기간 이름 전체 표({len(periods)}) — base | A7 | 기간 이름")
    for p in periods:
        w(f"{curs['base'][p]} | {curs['A7'][p]} | {json.dumps(p, ensure_ascii=False)}")
    w("")
    w(f"## 전체 표 — 줄마다 [태그] base | A7 | 부른 시험 파일 | 입력({len(keys)})")
    for k in keys:
        w(f"[{tag(k)}] {vstr(B[k])} | {vstr(A[k])} | {','.join(sorted(srcs[k]))} | {astr(json.loads(k))}")
    open(OUT, "w", encoding="utf-8").write("\n".join(o) + "\n")
    print("\n".join(o[:13]))
    if bad or bad_rec or any(curs["base"][p] for p in pchanged):
        sys.exit(1)


main()
