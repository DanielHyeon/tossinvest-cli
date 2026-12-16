#!/usr/bin/env python3
# a233 r1e5 A/B — 「판정 불변」 의 증거(브리프 r1e5 순서 6). r1m_ab/ab.py 를 고치지 않고 읽어 prep · run · stamp · 계측(TESTF)만 씀(r1d2_ab 와 같은 방법),
# 계측에 단계 · 리포트마다 만든 시험 이름을 더함(r1d2_ab 와 같은 runtime.Callers 방식).
# 옛 쪽 = 인자로 준 커밋(git archive), 새 쪽 = 인자로 준 커밋(git archive) 또는 「worktree」(지금 작업 트리 패키지). 새 쪽에만 있는 시험 파일은 뺌.
# 판정:
#   - 단계 수 · REL 같음. signals · accounts 는 바이트 동일이어야 함(아니면 BAD — 자리 · 시험 이름 열거).
#   - inputs 가 다르면 JSON 으로 풀어 다른 곳을 열거: 레인 B 기록(lane_b_records) · 레인 A 논리 손절 기록(lane_a_logic_stops) · 후보 logic_stop 만 다르면
#     「규칙이 바꾼 자리」 로 따로 셈(종목 · missing 옛 → 새 · logic_stop 옛 → 새 · 덮임 칸), 그 밖이 다르면 BAD.
#   - 리포트: 새 쪽에서 새 머리 줄(「- 전환사채 발행결정 확인(레인 B — 종목·일 기록): …」) 한 줄을 지우면 옛 쪽과 바이트 동일이어야 함(아니면 BAD).
#     그 줄이 「기록 없음」 이 아닌(값을 찍은) 리포트 수와 0 이 아닌 값을 찍은 리포트 수를 셈.
#   - 맵 순회로 순번이 섞인 묶음은 정규화한 바이트의 다중집합이 같으면 「순서만 다름」(r1m_ab 와 같은 허용 — 단계는 REL · inputs · signals · accounts 네 바이트 묶음으로,
#     첫 판에서 TestW3cbBadRecordValuesFailReport 의 inputs 여섯 순번이 이 이유로 BAD 로 떠 넓힘 — r1e-ab.txt 에 같은 순번이 순서만 다름으로 적혀 있음).
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋> <새 커밋|worktree>   — 사본 <워크트리>/tools/a233-r1m-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G(r1m_ab run).
import collections, json, os, re, sys, tempfile, shutil

HERE = os.path.dirname(os.path.abspath(__file__))
BASEH = os.path.join(HERE, "..", "r1m_ab", "ab.py")
WT, OLD, NEW = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
sys.argv = [BASEH, WT, OLD, "extract"]
src = open(BASEH, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "r1m_ab tail changed"
ns = {"__name__": "r1e5_ab", "__file__": BASEH}
exec(compile(src.rstrip()[: -len("main()")], BASEH, "exec"), ns)

T = ns["TESTF"]
IMP = 'import (\n\t"fmt"\n'
RHOOK = "\tabReport = func(s string) {\n\t\tabRep++\n"
SHOOK = "\t\tabSeq++\n\t\tdst := filepath.Join(out, fmt.Sprintf(\"%06d\", abSeq))\n\t\tif err := os.MkdirAll(dst, 0o700); err != nil {\n\t\t\tpanic(err)\n\t\t}\n"
assert T.count(IMP) == 1 and T.count(RHOOK) == 1 and T.count(SHOOK) == 1, "TESTF anchors changed"
NAMEFN = '''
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

NEWLINE = re.compile(r"^- 전환사채 발행결정 확인\(레인 B — 종목·일 기록\): .*\n", re.M)
RECKEYS = ("lane_b_records", "lane_a_logic_stops")


def strip_rules(v):
    return v


def rec_diff(a, b):
    """inputs 두 쪽을 풀어 규칙이 바꾼 자리(기록 · 후보 logic_stop)만 다른지 봄 — (자리 목록, 그 밖도 다른가)."""
    ja, jb = json.loads(a), json.loads(b)
    sites = []
    for k in RECKEYS:
        ra, rb = ja.get(k) or [], jb.get(k) or []
        if len(ra) != len(rb):
            return sites, True
        for x, y in zip(ra, rb):
            if x != y:
                sites.append(f"{k} {x.get('symbol')}: missing {x.get('missing')} → {y.get('missing')} · logic_stop {x.get('logic_stop')!r} → {y.get('logic_stop')!r}"
                             f" · covered {x.get('cvbd_covered_by_amendment', 0)} → {y.get('cvbd_covered_by_amendment', 0)}")
            xx, yy = dict(x), dict(y)
            for z in (xx, yy):
                for f in ("missing", "logic_stop", "cvbd_covered_by_amendment"):
                    z.pop(f, None)
            if xx != yy:
                return sites, True
        ja.pop(k, None); jb.pop(k, None)
    da, db = ja.get("day", {}), jb.get("day", {})
    for ck in ("candidates_a", "candidates_b"):
        ca, cb = da.get(ck) or [], db.get(ck) or []
        if len(ca) != len(cb):
            return sites, True
        for x, y in zip(ca, cb):
            if x.get("logic_stop") != y.get("logic_stop"):
                sites.append(f"{ck} {x.get('symbol')}: logic_stop {x.get('logic_stop')!r} → {y.get('logic_stop')!r}")
            x.pop("logic_stop", None); y.pop("logic_stop", None)
    return sites, ja != jb


def main():
    git = ns["git"]
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1e5ab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        ns["BASE"] = OLD
        old, _ = ns["prep"]("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        if NEW == "worktree":
            new, dropped = ns["prep"]("new", ns["PKG"], old_tests)
        else:
            ns["BASE"] = NEW
            new, dropped = ns["prep"]("new", None, old_tests)
        dirs.append(new)
        print("old", OLD, "· new", NEW, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped)
        changed = [n for n in sorted(old_tests) if n != "zz_r1mab_test.go" and open(os.path.join(old, n), "rb").read() != open(os.path.join(new, n), "rb").read()]
        print("두 쪽이 바이트가 다른 시험 파일(새 쪽은 새 바이트로 돎):", changed)
        (oed, osha), (ned, nsha) = ns["stamp"](old), ns["stamp"](new)
        print(f"판 옛 {oed} {osha[:12]} · 새 {ned} {nsha[:12]}")
        assert (oed, osha) == (ned, nsha), "stamp differs — no mirror change in this lot"
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = ns["run"](d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        rd = lambda p, n: open(os.path.join(p, n), "rb").read()
        a, b = sorted(x for x in os.listdir(res["old"])), sorted(x for x in os.listdir(res["new"]))
        sa, sb = [x for x in a if x[0].isdigit()], [x for x in b if x[0].isdigit()]
        ra, rb = [x for x in a if x.startswith("R") and "-" not in x], [x for x in b if x.startswith("R") and "-" not in x]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        assert sa == sb and ra == rb, "stage/report count differs"
        cnt = collections.Counter()
        bad, sites = [], collections.defaultdict(list)
        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            name = rd(pb, "NAME").decode()
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL", name)); continue
            for f in ("signals.json", "accounts.json"):
                if rd(pa, f) == rd(pb, f):
                    cnt[f + "_same"] += 1
                else:
                    bad.append((k, f, name, rd(pa, "REL").decode()))
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            if ia == ib:
                cnt["inputs_same"] += 1
            else:
                s, other = rec_diff(ia, ib)
                if other:
                    bad.append((k, "inputs(other)", name, rd(pa, "REL").decode()))
                else:
                    cnt["inputs_rule_sites_only"] += 1
                    sites[name] += s
        rnames = os.path.join(res["new"] + "-rnames")
        for k in ra:
            cnt["reports"] += 1
            xa, xb = rd(res["old"], k).decode(), rd(res["new"], k).decode()
            m = NEWLINE.findall(xb)
            if len(m) != 1:
                bad.append((k, "report: new line count %d" % len(m))); continue
            if "이 기간 기록 없음" not in m[0]:
                cnt["reports_line_with_values"] += 1
                if re.search(r"\) [1-9]\d*(행|건)", m[0]):
                    cnt["reports_line_nonzero"] += 1
                    cnt["reports_line_nonzero_in:" + open(os.path.join(rnames, k)).read()] += 1
            if NEWLINE.sub("", xb) == xa:
                cnt["reports_same_without_new_line"] += 1
            else:
                bad.append((k, "report", open(os.path.join(rnames, k)).read()))
        if bad:
            # 맵 순회 순서로 섞인 순번 — 정규화 바이트의 다중집합이 같으면 순서만 다름.
            def bag(root, is_new):
                out = []
                for x in bad:
                    k = x[0]
                    if k.startswith("R"):
                        t = rd(root, k).decode()
                        out.append((NEWLINE.sub("", t) if is_new else t,))
                    else:
                        out.append(tuple(rd(os.path.join(root, k), n) for n in ("REL", "inputs.json", "signals.json", "accounts.json")))
                return sorted(out)
            # 3판(커밋 ↔ 커밋)에서 REL 도 갈림 — TestR1d3NoValidBarCountIgnoresOtherReasons(map[Market] 순회)의 단계 순번이 섞임. 다중집합은 REL 을 튜플에 담아 비교하므로
            # 허용 목록에 REL 을 더해도 엄격함은 그대로(옛 · 새 단계 묶음이 바이트로 같아야 함). 갈린 순번의 시험은 모두 map 순회 시험(rg 확인).
            if all(x[1] in ("REL", "report", "inputs(other)", "signals.json", "accounts.json") for x in bad) and bag(res["old"], False) == bag(res["new"], True):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서 — 다중집합 동일):", " ".join(x[0] for x in bad), "· 시험", sorted({x[2] for x in bad}))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(dict(sorted(cnt.items())), ensure_ascii=False))
        print("규칙이 바꾼 inputs 자리(시험 · 자리):")
        for n in sorted(sites):
            for s in sites[n]:
                print("   ", n, "·", s)
        for x in bad[:30]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        shutil.rmtree(tmp, ignore_errors=True)


main()
