#!/usr/bin/env python3
# a233 W3c-A6 전수 판정 before/after — 세 열: base(8077e5c80 = 로트 기준) · X3(Manager 넷째 측정의 시제품 치환을 base 에 적용) · A6(작업 트리 = 구현자 코드).
# 입력 = Manager 넷째 측정의 입력 그대로(w3ca5c 판정표 모집단 844 + 탐침 313 — remeasure4.py 를 앞부분만 실행해 rows · PROBE · X3 치환을 그대로 읽음)
#       ∪ base 시험 스위트가 해석기에 넣은 문자열 전부(캡처) ∪ 작업 트리 시험 스위트의 문자열 전부(캡처 — 이 로트가 더한 시험 문장) ∪ testdata adt_opinion.
# 걸쇠(멈춤 조건 — 어기면 rc 1): ① Manager 입력(모집단 M · 탐침 P)에서 A6 ≠ X3 인 줄 0 ② 모집단(M ∪ K) 「발동 → 미발동」 이 사람이 정한 줄 밖에서 0
#   ③ 「한정」 없는 문자열의 base → A6 판정 변화 0 ④ 묶음 성질(판정(s) = 판정(s 의 첫 「한정」 → 「한정(限定)」)) A6 에서 위반 0.
# 줄마다 원문 전체를 적음(D10 93 확인 조건 ①) — 반복이 긴 시험 입력(×20000)은 정확히 되살릴 수 있는 꼴 「repeat("단위", k) + "꼬리"」 로 적음(자르지 않음).
# 사본은 tools/a233-w3ca6-<용도>-<pid>/ 에만 만들고 끝나면 지움. go test 는 메모리 상한 6G cgroup 에서만 돎. 실호출 0. 원본 패키지 sha256 전후 대조.
# 실행: python3 -I <this> <remeasure4.py 경로> <출력 txt>
import hashlib, io, json, os, re, shutil, subprocess, sys, tarfile, time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CH = os.path.join(ROOT, "openspec", "changes", "a233-value-and-trend-lanes-paper-compared", "analysis")
REMEASURE4, OUT = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
BASE_REV = "8077e5c80"
PID = os.getpid()
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
TMP = os.path.join(os.path.dirname(OUT), f"w3ca6-verdicts-tmp-{PID}")

# 사람이 정한 「발동 → 미발동」 줄(D10 94 — D10 91 고정 한 줄 되돌림): 모집단에 들면 이 줄만 허용. 「한정(限定)」 짝은 같은 줄(D10 86 「한 낱말을 두 문자 체계로 쓴 것」 —
# W3c-A3 성질 시험 TestW3ca3GlossPropertyOverLiterals 의 (b) 가 모든 모집단 문자열에 묶음을 끼워 해석기에 넣으므로 캡처 모집단 K 에 들어옴).
ALLOWED_DOWN = {"한정의견: 해당사항 없음", "적정의견. 한정의견: 해당사항 없음", "한정(限定)의견: 해당사항 없음", "적정의견. 한정(限定)의견: 해당사항 없음"}

# --- Manager 넷째 측정의 입력 · X3 치환(remeasure4.py 의 앞부분만 실행 — 사본 · go test 부분은 돌리지 않음) ---
rsrc = open(REMEASURE4, encoding="utf-8").read()
cut_at = rsrc.index("inp = [s for _, s in rows] + PROBE")
saved = sys.argv
sys.argv = [REMEASURE4, ROOT, os.path.join(CH, "measurements", "w3ca5c-fixture-verdicts.txt"), os.path.join(CH, "harness", "w3ca5c_verdicts", "manager_four_items.in.json")]
rm4 = {"__name__": "remeasure4"}
exec(compile(rsrc[:cut_at], REMEASURE4, "exec"), rm4)
sys.argv = saved
M_ROWS, PROBE, X3_PAIRS = rm4["rows"], rm4["PROBE"], dict(rm4["V"])["X3(열셋·원문 낱말 경계)"]

W3CA3 = open(os.path.join(CH, "harness", "w3ca3_verdicts", "fixture_verdicts.py"), encoding="utf-8").read()
CAPTURE_GO = W3CA3.split("CAPTURE_GO = '''", 1)[1].split("'''", 1)[0].replace("\\\\n", "\\n")
DUMP_TEST_GO = W3CA3.split("DUMP_TEST_GO = '''", 1)[1].split("'''", 1)[0]
CLASSIFY_HOOK = ("func dartAuditClassify(op *string) (out DartAuditOutcome, word, reason string) {\n",
                 "func dartAuditClassify(op *string) (out DartAuditOutcome, word, reason string) {\n\tif op != nil {\n\t\tw3ca2Capture(\"classify\", *op)\n\t}\n")
STRIP_SIGS = ["func dartAuditStrip(raw string) (rs []rune, at []int, nl []bool) {\n", "func dartAuditStrip(raw string) (rs []rune, at []int, nl, sp []bool) {\n"]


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
    d = os.path.join(ROOT, "tools", f"a233-w3ca6-{name}-{PID}")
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
        f = os.path.join(d, "opendart_audit.go")
        src = open(f, encoding="utf-8").read()
        sig = [s for s in STRIP_SIGS if src.count(s) == 1]
        assert len(sig) == 1, "strip signature"
        patch(f, [CLASSIFY_HOOK, (sig[0], sig[0] + "\tw3ca2Capture(\"strip\", raw)\n")])
        open(os.path.join(d, "zz_w3ca2_capture.go"), "w", encoding="utf-8").write(CAPTURE_GO)
        rc, out = go_test(d, {"W3CA2_CAPTURE": log})
        fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
        rows = [json.loads(l) for l in open(log, encoding="utf-8")]
    finally:
        shutil.rmtree(d, ignore_errors=True)
    return rc, fails, rows


def classify(name, rev, pairs, inputs):
    d = place("cls-" + name, rev)
    fin, fout = os.path.join(TMP, f"in-{name}.json"), os.path.join(TMP, f"out-{name}.json")
    try:
        if pairs:
            patch(os.path.join(d, "opendart_audit.go"), pairs)
        audit = sha(os.path.join(d, "opendart_audit.go"))
        open(os.path.join(d, "zz_w3ca2_dump_test.go"), "w", encoding="utf-8").write(DUMP_TEST_GO)
        json.dump(inputs, open(fin, "w", encoding="utf-8"), ensure_ascii=False)
        rc, out = go_test(d, {"W3CA2_IN": fin, "W3CA2_OUT": fout}, run="^TestZZW3ca2Dump$")
        if rc != 0:
            sys.exit(f"dump failed for {name}:\n{out[-2000:]}")
        res = json.load(open(fout, encoding="utf-8"))
    finally:
        shutil.rmtree(d, ignore_errors=True)
    return audit, res


def testdata_opinions(pkg):
    found = []

    def walk(v):
        if isinstance(v, dict):
            for k, x in v.items():
                if k == "adt_opinion" and isinstance(x, str):
                    found.append(x)
                else:
                    walk(x)
        elif isinstance(v, list):
            for x in v:
                walk(x)

    for dp, _, fs in os.walk(os.path.join(pkg, "testdata")):
        for f in sorted(fs):
            if f.endswith(".json"):
                walk(json.load(open(os.path.join(dp, f), encoding="utf-8")))
    return found


def vstr(v):
    o, w, r = v
    return {"nonclean": f"비적정[{w}]", "pass": "통과", "unconfirmed": f"확인불가[{r.replace('audit_opinion_', '')}]"}[o]


def full(s):
    # 정확히 되살릴 수 있는 꼴 — 앞에서 10번 넘게 되풀이되는 단위(40자 이하)가 있으면 repeat(단위, k) + 꼬리, 아니면 JSON 그대로
    for u in range(1, 41):
        unit = s[:u]
        k = 0
        while s.startswith(unit, k * u):
            k += 1
        if k >= 10 and k * u > 300:
            return f"repeat({json.dumps(unit, ensure_ascii=False)}, {k}) + {full(s[k * u:])}"
    return json.dumps(s, ensure_ascii=False)


def main():
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w3ca6-")]
    if stale:
        sys.exit(f"stale copies under tools/: {stale}")
    os.makedirs(TMP)
    before = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    try:
        rc_b, fails_b, cap_b = capture("base", BASE_REV)
        rc_a, fails_a, cap_a = capture("a6", None)
        base_set = {raw for _, _, raw in cap_b} | set(testdata_opinions(PKG))
        a6_set = {raw for _, _, raw in cap_a} | set(testdata_opinions(PKG))
        m_set, p_set = {s for _, s in M_ROWS}, set(PROBE)
        inputs = sorted(m_set | p_set | base_set | a6_set)
        glossed = [s.replace("한정", "한정(限定)", 1) for s in inputs if "한정" in s and "限定" not in s]
        allin = inputs + sorted(set(glossed) - set(inputs))
        shas, cols = {}, {}
        for name, rev, pairs in [("base", BASE_REV, None), ("X3", BASE_REV, X3_PAIRS), ("A6", None, None)]:
            shas[name], res = classify(name, rev, pairs, allin)
            cols[name] = dict(zip(allin, (vstr(v) for v in res)))
    finally:
        shutil.rmtree(TMP, ignore_errors=True)
    after = {n: sha(os.path.join(PKG, n)) for n in sorted(os.listdir(PKG)) if os.path.isfile(os.path.join(PKG, n))}
    if after != before:
        sys.exit("source package changed during the run")

    def tags(s):
        t = ("M" if s in m_set else "") + ("P" if s in p_set else "") + ("K" if s in base_set and s not in m_set else "") + ("N" if s in a6_set and s not in base_set else "")
        return t or "-"

    fired = lambda v: v.startswith("비적정")
    B, X, A = cols["base"], cols["X3"], cols["A6"]
    pop = [s for s in inputs if s in m_set or s in base_set]
    mgr = [s for s in inputs if s in m_set or s in p_set]
    mism_mgr = [s for s in mgr if A[s] != X[s]]
    mism_other = [s for s in inputs if s not in m_set and s not in p_set and A[s] != X[s]]
    up = [s for s in pop if not fired(B[s]) and fired(A[s])]
    down = [s for s in pop if fired(B[s]) and not fired(A[s])]
    other = [s for s in pop if B[s] != A[s] and s not in up and s not in down]
    up_x = [s for s in inputs if s not in pop and not fired(B[s]) and fired(A[s])]
    down_x = [s for s in inputs if s not in pop and fired(B[s]) and not fired(A[s])]
    other_x = [s for s in inputs if s not in pop and B[s] != A[s] and s not in up_x and s not in down_x]
    no_q = [s for s in inputs if "한정" not in s and B[s] != A[s]]
    gl_bad = [(s, s.replace("한정", "한정(限定)", 1)) for s in inputs if "한정" in s and "限定" not in s and A[s] != A[s.replace("한정", "한정(限定)", 1)]]
    gl_bad_base = [p for p in [(s, s.replace("한정", "한정(限定)", 1)) for s in inputs if "한정" in s and "限定" not in s] if B[p[0]] != B[p[1]]]
    bad_down = [s for s in down if s not in ALLOWED_DOWN]
    o = []
    w = o.append
    w("# a233 W3c-A6 전수 판정 before/after — 모집단은 시험 픽스처 문자열이다 — 실제 공시에서 몇 건인지는 이 측정으로 말할 수 없다(W3c-D 의 몫).")
    w(f"# 측정 {time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())} · 호스트 HEAD {sh(['git', '-C', ROOT, 'rev-parse', '--short=9', 'HEAD']).stdout.strip()} · go {sh(['go', 'version']).stdout.split()[2]}")
    w(f"# 열: base = {BASE_REV}(opendart_audit.go sha256 {shas['base'][:16]}) · X3 = base + remeasure4.py 의 X3 치환(sha256 {shas['X3'][:16]}) · A6 = 작업 트리(sha256 {shas['A6'][:16]})")
    w(f"# 하네스: analysis/harness/w3ca6_verdicts/fixture_verdicts.py · 입력 출처 remeasure4.py sha256 {sha(REMEASURE4)[:16]}(기능 브랜치 워크트리 — Manager 넷째 측정)")
    w(f"# 태그: M = Manager 모집단(w3ca5c 판정표, {len(m_set)} — 표가 자른 {rm4['cut']} 줄은 캡처로 들어와 K) · P = Manager 탐침({len(p_set)} 고유 · 목록 {len(PROBE)}) · "
      f"K = base 시험 스위트 캡처 · testdata 중 M 밖({len(base_set - m_set)}) · N = 이 로트가 더한 시험 문장(작업 트리 캡처 중 base 밖, {len(a6_set - base_set)})")
    w(f"# 캡처: base 시험 rc {rc_b} 실패 {fails_b} · 문자열 호출 {len(cap_b)} / 작업 트리 시험 rc {rc_a} 실패 {fails_a} · 문자열 호출 {len(cap_a)}")
    w(f"# 고유 입력 {len(inputs)}(+ 묶음 성질용 「한정(限定)」 짝 {len(allin) - len(inputs)}) · 모집단(M ∪ K) {len(pop)}")
    w("")
    w("## 걸쇠")
    w(f"① Manager 입력(M ∪ P, {len(mgr)} 고유)에서 A6 ≠ X3: {len(mism_mgr)}  ← 0 이어야 함(멈춤 조건)")
    w(f"   그 밖 입력(K ∪ N)에서 A6 ≠ X3: {len(mism_other)}")
    w(f"② 모집단 「발동 → 미발동」 {len(down)} 중 사람이 정한 줄(D10 94 되돌림 — {sorted(ALLOWED_DOWN)}) 밖: {len(bad_down)}  ← 0 이어야 함")
    w(f"③ 「한정」 없는 문자열의 base → A6 판정 변화: {len(no_q)}  ← 0 이어야 함")
    w(f"④ 묶음 성질 위반(A6): {len(gl_bad)} · (참고 base: {len(gl_bad_base)})  ← A6 0 이어야 함")
    w("")
    sec = [("Manager 입력에서 A6 ≠ X3(원문 전체)", mism_mgr), ("그 밖 입력에서 A6 ≠ X3", mism_other),
           (f"모집단 미발동 → 발동 {len(up)}(원문 전체)", up), (f"모집단 발동 → 미발동 {len(down)}(원문 전체)", down), (f"모집단 그 밖 판정 변화(통과 ↔ 확인 불가) {len(other)}", other),
           (f"모집단 밖(P · N) 미발동 → 발동 {len(up_x)}", up_x), (f"모집단 밖(P · N) 발동 → 미발동 {len(down_x)}", down_x), (f"모집단 밖(P · N) 그 밖 변화 {len(other_x)}", other_x)]
    for title, xs in sec:
        w(f"## {title}")
        for s in xs:
            w(f"[{tags(s)}] {B[s]} → {A[s]} (X3 {X[s]}) | {full(s)}")
        w("")
    w(f"## 묶음 성질 위반(A6) {len(gl_bad)}")
    for s, g in gl_bad:
        w(f"{A[s]} ≠ {A[g]} | {full(s)} | {full(g)}")
    w("")
    w(f"## 전체 표 — 줄마다 [태그] base | X3 | A6 | 원문 전체({len(inputs)})")
    for s in inputs:
        w(f"[{tags(s)}] {B[s]} | {X[s]} | {A[s]} | {full(s)}")
    open(OUT, "w", encoding="utf-8").write("\n".join(o) + "\n")
    print("\n".join(o[:14]))
    if mism_mgr or bad_down or no_q or gl_bad:
        sys.exit(1)


main()
