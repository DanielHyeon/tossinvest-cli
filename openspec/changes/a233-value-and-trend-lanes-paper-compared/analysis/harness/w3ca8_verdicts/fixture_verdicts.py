#!/usr/bin/env python3
# a233 W3c-A8 전수 판정 before/after — dartAuditCurrentVerdict 에 들어온 입력 전부(DartAudit 값)를 편집 전 · 후 코드로 판정해 견줌.
# 방식은 W3c-A7 의 ../w3ca7_verdicts/fixture_verdicts.py 와 같음(캡처 → 덤프): 패키지 사본의 dartAuditCurrentVerdict 입구에 캡처를 끼워 시험 스위트 전체를 돌리고,
#   base(d676fc3c5 = 로트 기준) 스위트 캡처(K) ∪ 작업 트리 스위트 캡처(N — 이 로트가 더한 시험 입력)를 모집단으로, 두 코드의 판정을 덤프 시험으로 뽑음.
# A7 과 다른 점(브리프): 출력에 접수번호 · 감사인 이름 · 의견 원문 · 실제 기수 숫자를 싣지 않음 — 행마다 시험 파일 이름 · 라벨 모양 · 의견 분류 · 판정만.
#   라벨 모양 = 공백 지운 기간 이름(dartAuditSquash)에서 숫자열을 그 입력 안의 크기 순위 글자(a < b < c …)로 바꾼 것(사전 측정 [3] 의 표기와 같음).
#   의견 분류 = dartAuditClassify · dartAuditBlankAuditor 로 가름: 적정 · 비적정 · 모름 · 없음B(빈 칸) · 없음A(의견 없음 + 감사인 값). 「*」 = 그 코드에서 당기 행.
#   같은 표시 줄은 한 줄로 묶고 건수를 붙임.
# 걸쇠(멈춤 조건 — 어기면 rc 1): K(기존 시험 입력)에서 판정이 바뀐 줄 중 예상 밖(TestW3ca7SplitMarkBoundaries 의 「(당)기」 뒤 글 두 줄 밖)이 있음 ·
#   「→ 비적정」 이 하나라도 있음 · K 에서 기록만 바뀐 줄이 있음.
# 사본은 tools/a233-w3ca8-<용도>-<pid>/ 에만 만들고 끝나면 지움. go test 는 메모리 상한 6G cgroup 에서만 돎(올리지 않음). 실호출 0. 원본 패키지 sha256 전후 대조.
# 실행: python3 -I <this> <출력 txt>
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time
from collections import Counter

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
OUT = os.path.abspath(sys.argv[1])
BASE_REV = "d676fc3c5"
PID = os.getpid()
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
TMP = os.path.join(os.path.dirname(OUT), f"w3ca8-verdicts-tmp-{PID}")

SIG = "func dartAuditCurrentVerdict(a DartAudit) DartAuditVerdict {\n"
HOOK = (SIG, SIG + "\tw3ca8Capture(a)\n")

CAPTURE_GO = '''package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var w3ca8CapMu sync.Mutex

// w3ca8Capture 는 dartAuditCurrentVerdict 입구로 들어온 값과 부른 시험 파일(맨 바깥 *_test.go 프레임)을 한 줄 JSON 으로 덧붙임(하네스 사본 전용).
func w3ca8Capture(a DartAudit) {
	p := os.Getenv("W3CA8_CAPTURE")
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
	w3ca8CapMu.Lock()
	defer w3ca8CapMu.Unlock()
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

// TestZZW3ca8Dump 는 입력 DartAudit 마다 판정 · 행마다 당기 여부 · 의견 분류 · 공백 지운 기간 이름을 씀(하네스 사본 전용).
func TestZZW3ca8Dump(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("W3CA8_IN"))
	if err != nil {
		t.Fatal(err)
	}
	var in []DartAudit
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	type row struct {
		Cur   bool   `json:"cur"`
		Class string `json:"class"`
		Label string `json:"label"`
	}
	type res struct {
		V    DartAuditVerdict `json:"v"`
		Rows []row            `json:"rows"`
	}
	var out []res
	for _, a := range in {
		r := res{V: dartAuditCurrentVerdict(a)}
		for _, x := range a.Rows {
			o, _, why := dartAuditClassify(x.Opinion)
			c := map[DartAuditOutcome]string{DartAuditPass: "적정", DartAuditNonClean: "비적정"}[o]
			switch {
			case why == dartAuditOpinionUnknown:
				c = "모름"
			case why == dartAuditOpinionAbsent && dartAuditBlankAuditor(x.Auditor):
				c = "없음B"
			case why == dartAuditOpinionAbsent:
				c = "없음A"
			}
			r.Rows = append(r.Rows, row{dartAuditIsCurrent(x.Period), c, dartAuditSquash(x.Period)})
		}
		out = append(out, r)
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("W3CA8_OUT"), b, 0o600); err != nil {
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
    d = os.path.join(ROOT, "tools", f"a233-w3ca8-{name}-{PID}")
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
        open(os.path.join(d, "zz_w3ca8_capture.go"), "w", encoding="utf-8").write(CAPTURE_GO)
        rc, out = go_test(d, {"W3CA8_CAPTURE": log})
        fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
        rows = [json.loads(l) for l in open(log, encoding="utf-8")]
    finally:
        shutil.rmtree(d, ignore_errors=True)
    return rc, fails, rows


def dump(name, rev, audits):
    d = place("dump-" + name, rev)
    fin, fout = os.path.join(TMP, f"in-{name}.json"), os.path.join(TMP, f"out-{name}.json")
    try:
        audit = sha(os.path.join(d, "opendart_audit.go"))
        open(os.path.join(d, "zz_w3ca8_dump_test.go"), "w", encoding="utf-8").write(DUMP_TEST_GO)
        json.dump(audits, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
        rc, out = go_test(d, {"W3CA8_IN": fin, "W3CA8_OUT": fout}, run="^TestZZW3ca8Dump$")
        if rc != 0:
            sys.exit(f"dump failed for {name}:\n{out[-2000:]}")
        res = json.load(open(fout, encoding="utf-8"))
        for r in res:
            r["rows"] = r["rows"] or []  # 행 0 인 입력은 Go 가 null 로 씀
    finally:
        shutil.rmtree(d, ignore_errors=True)
    return audit, res


def key(a):
    return json.dumps(a, ensure_ascii=False, sort_keys=True)


def vstr(v):
    o = v.get("outcome")
    if o == "nonclean":
        return f"비적정[{v.get('nonclean_word', '')}]"
    if o == "pass":
        return "통과"
    return f"확인불가[{v.get('unconfirmed', '').replace('audit_', '')}]"


def shape(base, a8):
    # 행 표시: 라벨 모양(숫자열 → 그 입력 안 순위 글자) · 당기 표지(base/A8: 「*」 둘 다 · 「-」 base 만 · 「+」 A8 만) · 의견 분류
    nums = sorted({int(n) for r in base["rows"] for n in re.findall(r"[0-9]+", r["label"])})
    rank = {n: chr(ord("a") + i) if i < 26 else f"#{i}" for i, n in enumerate(nums)}
    out = []
    for rb, ra in zip(base["rows"], a8["rows"]):
        lab = re.sub(r"[0-9]+", lambda m: rank[int(m.group())], rb["label"])
        mark = {(True, True): "*", (True, False): "-", (False, True): "+", (False, False): ""}[(rb["cur"], ra["cur"])]
        out.append(f"{json.dumps(lab, ensure_ascii=False)}{mark}:{rb['class']}")
    return " ".join(out)


def main():
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3ca8-")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale}")
    os.makedirs(TMP)
    before = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    try:
        rc_b, fails_b, cap_b = capture("base", BASE_REV)
        rc_a, fails_a, cap_a = capture("a8", None)
        base_keys = {key(c["a"]) for c in cap_b}
        a8_keys = {key(c["a"]) for c in cap_a}
        srcs = {}
        for c in cap_b + cap_a:
            srcs.setdefault(key(c["a"]), set()).add(c["src"])
        keys = sorted(base_keys | a8_keys)
        audits = [json.loads(k) for k in keys]
        shas, cols = {}, {}
        for name, rev in [("base", BASE_REV), ("A8", None)]:
            shas[name], res = dump(name, rev, audits)
            cols[name] = dict(zip(keys, res))
    finally:
        shutil.rmtree(TMP, ignore_errors=True)
    after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if after != before:
        sys.exit("source package changed during the run")

    B, A = cols["base"], cols["A8"]
    tag = lambda k: "K" if k in base_keys else "N"
    rec = lambda v: json.dumps(v, ensure_ascii=False, sort_keys=True)
    changed = [k for k in keys if vstr(B[k]["v"]) != vstr(A[k]["v"])]
    rec_only = [k for k in keys if vstr(B[k]["v"]) == vstr(A[k]["v"]) and rec(B[k]["v"]) != rec(A[k]["v"])]
    pass_out = [k for k in changed if B[k]["v"]["outcome"] == "pass" and A[k]["v"]["outcome"] != "pass"]
    to_nonclean = [k for k in changed if A[k]["v"]["outcome"] == "nonclean"]
    k_changed = [k for k in changed if k in base_keys]
    # 예상한 기존 기대값 변경: TestW3ca7SplitMarkBoundaries 의 두 줄(「(당)기」 뒤에 글이 붙은 라벨 — D10 100 ⑵ 로 당기 아님)뿐
    expected = [k for k in k_changed if srcs[k] == {"w3ca7_test.go"} and A[k]["v"].get("unconfirmed") == "audit_current_row_absent"
                and all(re.search(r"\(당\)기.", rb["label"]) for rb, ra in zip(B[k]["rows"], A[k]["rows"]) if rb["cur"] != ra["cur"])
                and any(rb["cur"] != ra["cur"] for rb, ra in zip(B[k]["rows"], A[k]["rows"]))]
    unexpected = [k for k in k_changed if k not in expected]
    cur_flip = Counter((r["label"], rb["cur"], ra["cur"]) for k in keys for r, rb, ra in zip(B[k]["rows"], B[k]["rows"], A[k]["rows"]) if rb["cur"] != ra["cur"])

    def line(k, both):
        f = ",".join(sorted(srcs[k]))
        v = f"{vstr(B[k]['v'])} → {vstr(A[k]['v'])}" if both else vstr(B[k]["v"])
        return f"[{tag(k)}] {v} | {f} | {shape(B[k], A[k])}"

    o = []
    w = o.append
    w("# a233 W3c-A8 전수 판정 before/after — 모집단은 시험 픽스처다 — 실제 건수는 Manager 사전 측정(2,900 회사)에 있다(analysis/measurements/w3ca8-premeasure.txt).")
    w(f"# 측정 {time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())} · 호스트 HEAD {sh(['git', '-C', ROOT, 'rev-parse', '--short=9', 'HEAD']).stdout.strip()} · go {sh(['go', 'version']).stdout.split()[2]}")
    w(f"# 열: base = {BASE_REV}(opendart_audit.go sha256 {shas['base'][:16]}) · A8 = 작업 트리(sha256 {shas['A8'][:16]})")
    w("# 하네스: analysis/harness/w3ca8_verdicts/fixture_verdicts.py — dartAuditCurrentVerdict 입구 캡처(사본) → 덤프 시험(사본). 실호출 0.")
    w("# 식별자 없음: 접수번호 · 감사인 이름 · 의견 원문 · 실제 기수 숫자는 싣지 않음. 줄 = [태그] 판정 | 부른 시험 파일 | 행(문서 순서): \"라벨 모양\"당기표지:의견 분류")
    w("#   라벨 모양의 a < b < c … 는 그 입력 안 숫자 크기 순위 · 당기 표지 「*」 = base · A8 둘 다 당기, 「-」 = base 만, 「+」 = A8 만 · 같은 표시 줄은 묶어 「×건수」.")
    w(f"# 태그: K = base 시험 스위트가 넘긴 입력({len(base_keys)} 고유) · N = 작업 트리 스위트에만 있는 입력(이 로트가 더하거나 바꾼 시험, {len(a8_keys - base_keys)} 고유)")
    w(f"# 캡처: base 시험 rc {rc_b} 실패 {fails_b} · 호출 {len(cap_b)} / 작업 트리 시험 rc {rc_a} 실패 {fails_a} · 호출 {len(cap_a)}")
    w(f"# 고유 입력 {len(keys)}")
    w("")
    w("## 걸쇠")
    w(f"① 판정이 바뀐 고유 입력 {len(changed)}(K {len(k_changed)} · N {len(changed) - len(k_changed)}) — K 중 예상한 것(TestW3ca7SplitMarkBoundaries 의 「(당)기」 뒤 글 두 줄 → 당기 행 없음) {len(expected)} · 예상 밖 {len(unexpected)}  ← 예상 밖은 0 이어야 함(멈춤 조건)")
    w(f"② 「→ 비적정」 {len(to_nonclean)}  ← 0 이어야 함(멈춤 조건 「통과 → 비적정」 포함) · 참고: 「통과 → 다른 판정」 {len(pass_out)}(K {sum(1 for k in pass_out if k in base_keys)} = ① 의 예상 둘, 나머지는 N — 이 로트 시험의 못 읽음 · 당기 아님 입력)")
    w(f"③ 판정 문자열은 같고 기록(원문 · 문장 · 접수번호)만 바뀐 고유 입력 {len(rec_only)}(K {sum(1 for k in rec_only if k in base_keys)})  ← K 는 0 이어야 함")
    w(f"④ 당기 표지가 바뀐 기간 이름(공백 지운 글자열 · base → A8, 건수 = 행 수 — 숫자는 실제 값이 아닌 시험 픽스처 값): {len(cur_flip)}")
    for (lab, b, a), n in sorted(cur_flip.items()):
        w(f"    {json.dumps(re.sub(r'[0-9]+', 'N', lab), ensure_ascii=False)} {b} → {a} ×{n}")
    w("")
    groups = Counter(line(k, True) for k in changed)
    w(f"## 판정이 바뀐 줄({len(changed)} 고유 입력 → 표시 줄 {len(groups)})")
    for l, n in sorted(groups.items()):
        w(f"{l} ×{n}")
    w("")
    groups = Counter(line(k, False) for k in keys if k not in changed)
    w(f"## 판정이 같은 줄({len(keys) - len(changed)} 고유 입력 → 표시 줄 {len(groups)})")
    for l, n in sorted(groups.items()):
        w(f"{l} ×{n}")
    open(OUT, "w", encoding="utf-8").write("\n".join(o) + "\n")
    print("\n".join(o[:20]))
    if unexpected or to_nonclean or any(k in base_keys for k in rec_only):
        sys.exit(1)


main()
