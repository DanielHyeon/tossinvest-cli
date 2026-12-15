#!/usr/bin/env python3
# a233 로트 D A/B(브리프 「증명 — A/B 커밋 경계마다」): 시작 fdbd1f2e4 ↔ ①, ① ↔ ②, ② ↔ ③. 옛 쪽 = 인자로 준 커밋(git archive), 새 쪽 = 지금 작업 트리.
# r1m_ab/ab.py 를 고치지 않고 읽어 그 안의 prep · run · stamp · 계측(TESTF)만 씀 — 대조는 여기서 새로 함(그 하네스의 판정은 「리포트에 더한 줄」 을 모름).
# 새 쪽에만 있는 시험 파일은 뺌(r1m_ab prep 그대로) — 두 쪽이 같은 시험 집합 · 같은 단계 · 리포트 순번. 로트 D 새 시험은 시험 전건에서 따로 셈.
# 계측에 더한 것: 단계 · 리포트마다 그것을 만든 시험 이름(맨 바깥 TestX — r1c2_ab 와 같은 runtime.Callers 방식)을 적음. ③ 의 귀속(같은 시험 안에 겹친 날 종목이 있음)에 씀.
# 판정(경계마다):
#   c1(시작 ↔ ①) · c2(① ↔ ②): 판 같음 · signals · inputs · accounts 전부 바이트 동일. 리포트는 c1 만 「개장 지연(open_delayed)」 줄 하나를 더함 —
#     새 쪽에 그 줄이 정확히 한 번(「진입 보류」 줄 바로 다음) · 옛 쪽 0 번이고, 그 줄을 빼면 바이트 동일. c2 는 리포트도 바이트 동일.
#   c3(② ↔ ③): 판 글자 같음 · sha 다름(거울 키 하나). inputs 는 판 멤버 값만, 리포트는 판 표시 + 「눌림 · 회복 겹침」 줄 하나만 다를 수 있음.
#     signals 가 다른 단계는 원소 단위로: 다른 원소가 전부 「옛 pullback → 새 recovery + entry_both:true, 그 밖 칸 같음」 이어야 함(ⓐ).
#     accounts 가 다른 단계는 다른 종목 집합이 같은 시험의 겹친 날 종목(새 쪽 signals 에서 entry_both 인 종목) 안이어야 함(ⓐ 에서 이어지는 원장).
#     리포트 본문 차이(새 줄 · 판 표시 밖)도 같은 시험에 겹친 날 종목이 있을 때만 귀속, 아니면 BAD.
#   공통: 맵 순회로 순번이 섞인 묶음은 정규화한 바이트의 다중집합이 같으면 「순서만 다름」.
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋> <c1|c2|c3>   — 사본 <워크트리>/tools/a233-r1m-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G(r1m_ab run).
import json, os, re, shutil, sys, tempfile
from collections import Counter

HERE = os.path.dirname(os.path.abspath(__file__))
BASEH = os.path.join(HERE, "..", "r1m_ab", "ab.py")
WT, BASE, STEP = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
assert STEP in ("c1", "c2", "c3"), STEP
sys.argv = [BASEH, WT, BASE, "mirror" if STEP == "c3" else "extract"]
src = open(BASEH, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "r1m_ab tail changed"
ns = {"__name__": "r1d_ab", "__file__": BASEH}
exec(compile(src.rstrip()[: -len("main()")], BASEH, "exec"), ns)

# ── 계측: 단계(abTrace) · 리포트(abReport)마다 만든 시험 이름 ──
T = ns["TESTF"]
IMP = 'import (\n\t"fmt"\n'
RHOOK = "\tabReport = func(s string) {\n\t\tabRep++\n"
SHOOK = "\t\tabSeq++\n\t\tdst := filepath.Join(out, fmt.Sprintf(\"%06d\", abSeq))\n\t\tif err := os.MkdirAll(dst, 0o700); err != nil {\n\t\t\tpanic(err)\n\t\t}\n"
assert T.count(IMP) == 1 and T.count(RHOOK) == 1 and T.count(SHOOK) == 1, "TESTF anchors changed"
NAMEFN = '''
// abTestName 은 호출 사슬에서 맨 바깥 TestX 이름임(시험 고루틴 밖이면 「?」).
func abTestName() string {
	name := "?"
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		f, more := fr.Next()
		fn := f.Function[strings.LastIndex(f.Function, "/")+1:]
		if parts := strings.SplitN(fn, ".", 3); len(parts) >= 2 && strings.HasPrefix(parts[1], "Test") {
			name = parts[1]
		}
		if !more {
			break
		}
	}
	return name
}
'''
RNAME = '''\t\tif err := os.MkdirAll(out+"-rnames", 0o700); err != nil {
\t\t\tpanic(err)
\t\t}
\t\tif err := os.WriteFile(filepath.Join(out+"-rnames", fmt.Sprintf("R%06d", abRep)), []byte(abTestName()), 0o600); err != nil {
\t\t\tpanic(err)
\t\t}
'''
SNAME = '''\t\tif err := os.WriteFile(filepath.Join(dst, "NAME"), []byte(abTestName()), 0o600); err != nil {
\t\t\tpanic(err)
\t\t}
'''
ns["TESTF"] = (T.replace(IMP, 'import (\n\t"fmt"\n\t"runtime"\n').replace(RHOOK, RHOOK + RNAME).replace(SHOOK, SHOOK + SNAME)) + NAMEFN

# ── 리포트에 더한 줄(문구를 정확히 적음 — 수만 자리표시) ──
CNT = r"(?:A \d+ · B \d+ · B-noavg \d+|이 기간 기록 없음)"
L1 = re.compile(r"(- 진입 보류\(entry_minute_missing\): KR " + CNT + " · US " + CNT + r"\n)(- 개장 지연\(open_delayed\): KR " + CNT + " · US " + CNT + r"\n)")
L3 = re.compile(r"- 레인 A 진입 눌림 · 회복이 같은 날 겹친 신호\(회복으로 기록함 — 손절 뒤 재진입 허용\): KR (?:\d+건|이 기간 기록 없음) · US (?:\d+건|이 기간 기록 없음)\n")
NONZERO1 = re.compile(r"- 개장 지연\(open_delayed\): .*[1-9]")
NONZERO3 = re.compile(r"- 레인 A 진입 눌림 · 회복이 같은 날 겹친 신호.*[1-9]건")


def strip_new_lines(x, cnt):
    """새 쪽 리포트에서 더한 줄을 뺀 바이트 — 더한 줄이 정해진 자리에 정확히 한 번 있지 않으면 None."""
    s = x.decode()
    if STEP == "c1":
        ms = L1.findall(s)
        if len(ms) != 1 or s.count("- 개장 지연(open_delayed)") != 1:
            return None
        if NONZERO1.search(s):
            cnt["report_open_delayed_nonzero"] += 1
        s = L1.sub(lambda m: m.group(1), s)
    elif STEP == "c3":
        if len(L3.findall(s)) != 1 or s.count("눌림 · 회복이 같은 날 겹친") != 1:
            return None
        if NONZERO3.search(s):
            cnt["report_overlap_nonzero"] += 1
        s = L3.sub("", s)
    return s.encode()


def main():
    git = ns["git"]
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1dab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        old, _ = ns["prep"]("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        new, dropped = ns["prep"]("new", ns["PKG"], old_tests); dirs.append(new)
        print("step", STEP, "· base", BASE, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped)
        changed_tests = [n for n in sorted(old_tests) if n != "zz_r1mab_test.go" and open(os.path.join(old, n), "rb").read() != open(os.path.join(new, n), "rb").read()]
        print("두 쪽이 바이트가 다른 시험 파일(새 쪽은 새 바이트로 돎):", changed_tests)
        (oed, osha), (ned, nsha) = ns["stamp"](old), ns["stamp"](new)
        print(f"판 옛 {oed} {osha[:12]} · 새 {ned} {nsha[:12]}")
        if STEP in ("c1", "c2"):
            assert (oed, osha) == (ned, nsha), "stamp differs at a non-mirror boundary"
        else:
            assert oed == ned and osha != nsha, "c3 expects the same edition letters and a new sha"
        ost = b'"rules":{"edition":"%s","sha256":"%s"}' % (oed.encode(), osha.encode())
        nst = b'"rules":{"edition":"%s","sha256":"%s"}' % (ned.encode(), nsha.encode())
        olab, nlab = f"{oed} (sha256 {osha[:12]})".encode(), f"{ned} (sha256 {nsha[:12]})".encode()
        RT = ns["RULES_TAIL"]
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = ns["run"](d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        rd = lambda *p: open(os.path.join(*p), "rb").read()
        a, b = sorted(os.listdir(res["old"])), sorted(os.listdir(res["new"]))
        sa, sb = [x for x in a if not x.startswith("R")], [x for x in b if not x.startswith("R")]
        ra, rb = [x for x in a if x.startswith("R")], [x for x in b if x.startswith("R")]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        assert sa == sb and ra == rb, "stage/report count differs"
        cnt = Counter()
        # 새 쪽 signals 에서 겹친 날 종목(entry_both) — 시험 이름별.
        both = {}
        for k in sb:
            for s in json.loads(rd(res["new"], k, "signals.json")):
                if s.get("entry_both"):
                    both.setdefault(rd(res["new"], k, "NAME").decode(), set()).add(s["symbol"])
                    cnt["new_signals_entry_both"] += 1
        print("겹친 날 신호가 있는 시험:", {n: sorted(v) for n, v in sorted(both.items())})
        bad, attributed = [], []

        def sig_ok(x, y):
            # 원소 단위 귀속: 다른 원소는 옛 pullback → 새 recovery + entry_both 만(그 밖 칸 같음).
            ox, oy = json.loads(x), json.loads(y)
            if len(ox) != len(oy):
                return None
            syms = set()
            for p, q in zip(ox, oy):
                if p == q:
                    continue
                q2 = dict(q); q2.pop("entry_both", None)
                if not (p.get("lane") == "A" and p.get("entry") == "pullback" and q.get("entry") == "recovery" and q.get("entry_both") is True and {**q2, "entry": "pullback"} == p):
                    return None
                syms.add(q["symbol"])
            return syms

        def diff_syms(x, y):
            # accounts.json 두 바이트에서 값이 다른 종목 집합 — 「symbol」 칸을 가진 객체를 종목별 다중집합으로 맞대 봄.
            def walk(v, acc):
                if isinstance(v, dict):
                    if "symbol" in v:
                        acc.setdefault(v["symbol"], []).append(json.dumps(v, sort_keys=True))
                    for w in v.values():
                        walk(w, acc)
                elif isinstance(v, list):
                    for w in v:
                        walk(w, acc)
                return acc
            p, q = walk(json.loads(x), {}), walk(json.loads(y), {})
            return {s for s in set(p) | set(q) if sorted(p.get(s, [])) != sorted(q.get(s, []))}

        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL")); continue
            name = rd(pb, "NAME").decode()
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            if ia == ib:
                cnt["inputs_same"] += 1
            elif STEP == "c3" and ia.count(ost) == 1 and ia.replace(ost, nst) == ib:
                cnt["inputs_rules_only"] += 1
            elif STEP == "c3" and RT.search(ia) and RT.search(ib) and RT.sub(b"}\n", ia) == RT.sub(b"}\n", ib):
                cnt["inputs_rules_only_other_sha"] += 1
            else:
                bad.append((k, "inputs", rd(pa, "REL").decode(), name))
            xa, xb = rd(pa, "signals.json"), rd(pb, "signals.json")
            if xa == xb:
                cnt["signals_same"] += 1
            else:
                syms = sig_ok(xa, xb) if STEP == "c3" else None
                if syms and syms <= both.get(name, set()):
                    cnt["signals_overlap_attributed"] += 1
                    attributed.append((k, "signals", rd(pa, "REL").decode(), name, sorted(syms)))
                else:
                    bad.append((k, "signals", rd(pa, "REL").decode(), name))
            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")
            if aa == ab:
                cnt["accounts_same"] += 1
            else:
                syms = diff_syms(aa, ab) if STEP == "c3" else set()
                if syms and syms <= both.get(name, set()):
                    cnt["accounts_overlap_attributed"] += 1
                    attributed.append((k, "accounts", rd(pa, "REL").decode(), name, sorted(syms)))
                else:
                    bad.append((k, "accounts", rd(pa, "REL").decode(), name, sorted(syms)))
        for k in ra:
            cnt["reports"] += 1
            xa, xb = rd(res["old"], k), rd(res["new"], k)
            name = rd(res["new"] + "-rnames", k).decode()
            if STEP == "c3":
                xa = xa.replace(olab, nlab).replace(f"{oed} (sha256 ".encode(), f"{ned} (sha256 ".encode())
            sb_ = strip_new_lines(xb, cnt) if STEP != "c2" else xb
            if sb_ is None:
                bad.append((k, "report: added line missing / misplaced / repeated", name)); continue
            if xa == sb_:
                cnt["reports_same_after_added_lines"] += 1
            elif STEP == "c3" and both.get(name):
                cnt["reports_overlap_attributed"] += 1
                attributed.append((k, "report body", name))
            else:
                bad.append((k, "report", name))
        if bad:
            # 맵 순회로 순번이 섞인 묶음 — 정규화 바이트의 다중집합이 같으면 순서만 다름(r1m_ab 와 같은 허용).
            keys = [x[0] for x in bad]
            def bag(root, is_old):
                out = []
                for k in keys:
                    if k.startswith("R"):
                        x = rd(root, k)
                        if is_old and STEP == "c3":
                            x = x.replace(olab, nlab)
                        if not is_old and STEP != "c2":
                            x = strip_new_lines(x, Counter()) or b"<bad>"
                        out.append((x,))
                    else:
                        parts = []
                        for n in ("REL", "inputs.json", "signals.json", "accounts.json"):
                            x = rd(root, k, n)
                            if STEP == "c3" and n == "inputs.json":
                                x = RT.sub(b',"rules":R}\n', x)
                            parts.append(x)
                        out.append(tuple(parts))
                return sorted(out)
            if bag(res["old"], True) == bag(res["new"], False):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서 — 다중집합 동일):", " ".join(keys))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(dict(sorted(cnt.items())), ensure_ascii=False))
        print("귀속한 차이(ⓐ — 겹친 날 종목이 같은 시험에 있음):", len(attributed))
        for x in attributed:
            print("  ATTR", x)
        for x in bad[:30]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        if os.environ.get("A233_AB_KEEP") == "1":
            print("남긴 산출:", tmp)
        else:
            shutil.rmtree(tmp, ignore_errors=True)


main()
