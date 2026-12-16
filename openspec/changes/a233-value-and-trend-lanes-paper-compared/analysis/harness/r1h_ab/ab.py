#!/usr/bin/env python3
# a233 r1h A/B — 「판정 불변」 의 증거와 리포트 이전/이후 표(브리프 r1h 「증명 · 기록」). r1e5_ab/ab.py(→ r1m_ab prep · run · 시험 이름 계측)를 고치지 않고 읽어 씀.
# 옛 쪽 = 인자로 준 커밋, 새 쪽 = 인자로 준 커밋(둘 다 git archive). 새 쪽에만 있는 시험 파일은 뺌(두 쪽이 같은 시험 집합 — 단계 · 리포트 순번이 맞게).
# 판정:
#   - 단계 수 · REL · signals · inputs · accounts 바이트 동일(아니면 BAD). 맵 순회로 순번이 섞인 묶음은 네 바이트 묶음의 다중집합이 같으면 「순서만 다름」.
#   - 리포트: 순번마다 줄 단위 diff(SequenceMatcher). 바뀐 줄을 그 줄이 속한 절(「## 」 머리 — 머리말 「## 한계」 안의 결함 일봉 줄은 따로)로 가름:
#       daily_line(새 결함 일봉 줄) · filter(재무 필터 항목별 기여 절) · fwd(신호 단위 수익 절) · usgap(US 갭 프록시 절). 그 밖이 바뀌면 OTHER(멈춤 조건).
#     바뀐 (절, 옛 줄, 새 줄) 짝마다 리포트 수와 처음 몇 시험 이름을 적음.
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋> <새 커밋>   — 사본 <워크트리>/tools/a233-r1m-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G(r1m_ab run).
import collections, difflib, json, os, shutil, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
R5 = os.path.join(HERE, "..", "r1e5_ab", "ab.py")
WT, OLD, NEW = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
sys.argv = [R5, WT, OLD, NEW]
src5 = open(R5, encoding="utf-8").read()
assert src5.rstrip().endswith("\nmain()"), "r1e5_ab tail changed"
g5 = {"__name__": "r1h_ab", "__file__": os.path.abspath(R5)}
exec(compile(src5.rstrip()[: -len("main()")], R5, "exec"), g5)
ns = g5["ns"]

SECTIONS = {"## 재무 필터 항목별 기여": "filter", "## 신호 단위 ": "fwd", "## US 갭 프록시": "usgap"}
DAILY = "- 결함 일봉(daily_bar_malformed"


def tags(lines):
    # 줄마다 절 이름(위 SECTIONS 접두로 고른 것 · 아니면 그 머리 글자).
    cur, out = "(제목)", []
    for l in lines:
        if l.startswith("## "):
            cur = next((v for k, v in SECTIONS.items() if l.startswith(k)), l)
        out.append("daily_line" if l.startswith(DAILY) else cur)
    return out


def main():
    git = ns["git"]
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1hab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        ns["BASE"] = OLD
        old, _ = ns["prep"]("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        ns["BASE"] = NEW
        new, dropped = ns["prep"]("new", None, old_tests); dirs.append(new)
        print("old", OLD, "· new", NEW, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped, flush=True)
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = ns["run"](d, o)
            print(f"{tag}: go test rc {rc}", flush=True)
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        ls = lambda p: sorted(x for x in os.listdir(p) if not x.endswith("-rnames"))
        a, b = ls(res["old"]), ls(res["new"])
        sa, sb = [x for x in a if not x.startswith("R")], [x for x in b if not x.startswith("R")]
        ra, rb = [x for x in a if x.startswith("R")], [x for x in b if x.startswith("R")]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        assert sa == sb and ra == rb, "stage/report count differs"
        rd = lambda p, n: open(os.path.join(p, n), "rb").read()
        names = ("REL", "inputs.json", "signals.json", "accounts.json")
        cnt = collections.Counter()
        bad = []
        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            diff = [n for n in names if rd(pa, n) != rd(pb, n)]
            for n in names:
                if n not in diff:
                    cnt[n + "_same"] += 1
            if diff:
                bad.append((k, diff, rd(pb, "NAME").decode() if os.path.exists(os.path.join(pb, "NAME")) else "?"))
        if bad:
            bag = lambda root: sorted(tuple(rd(os.path.join(root, x[0]), n) for n in names) for x in bad)
            if bag(res["old"]) == bag(res["new"]):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서 — 다중집합 동일):", " ".join(x[0] for x in bad), sorted({x[2] for x in bad}))
                bad = []
        cnt["BAD"] = len(bad)
        for x in bad[:20]:
            print("BAD", x)
        # 리포트
        pairs = collections.OrderedDict()
        rep_by_cat = collections.Counter()
        other = []
        for k in ra:
            xa, xb = rd(res["old"], k).decode().split("\n"), rd(res["new"], k).decode().split("\n")
            cnt["reports"] += 1
            if xa == xb:
                cnt["reports_same"] += 1
                continue
            nmf = os.path.join(res["new"] + "-rnames", k)
            tname = open(nmf).read() if os.path.exists(nmf) else "?"
            ta, tb = tags(xa), tags(xb)
            cats = set()
            for op, i1, i2, j1, j2 in difflib.SequenceMatcher(a=xa, b=xb, autojunk=False).get_opcodes():
                if op == "equal":
                    continue
                olds = [(ta[i], xa[i]) for i in range(i1, i2)]
                news = [(tb[j], xb[j]) for j in range(j1, j2)]
                cs = {c for c, l in olds + news if l.strip()}
                # 절 이름이 없는 자리(빈 줄만)는 새 쪽 바로 앞 줄의 절로 셈.
                for c in cs or {tb[j1 - 1] if j1 > 0 else "(제목)"}:
                    cats.add(c)
                key = (" / ".join(sorted(cs)) or "(빈 줄)", "\n".join(l for _, l in olds), "\n".join(l for _, l in news))
                e = pairs.setdefault(key, {"n": 0, "tests": []})
                e["n"] += 1
                if tname not in e["tests"] and len(e["tests"]) < 4:
                    e["tests"].append(tname)
            for c in cats:
                rep_by_cat[c] += 1
            if cats - {"daily_line", "filter", "fwd", "usgap"}:
                other.append((k, tname, sorted(cats - {"daily_line", "filter", "fwd", "usgap"})))
        # OTHER 가 맵 순회로 순번만 바뀐 리포트인지 가림(예: TestW3ccAuditUnconfirmedRatio 의 `for name, root := range map[...]` — KR · US 리포트 순번이 판마다 바뀜):
        # 같은 시험의 OTHER 끼리 옛 k1 ↔ 새 k2 로 짝지어 다시 diff 했을 때 바뀐 절이 허용 넷 안이면 「순서만 다름」 으로 빼고 그 짝을 적음.
        allowed = {"daily_line", "filter", "fwd", "usgap"}

        def cats_of(xa, xb):
            ta, tb, cs = tags(xa), tags(xb), set()
            for op, i1, i2, j1, j2 in difflib.SequenceMatcher(a=xa, b=xb, autojunk=False).get_opcodes():
                if op != "equal":
                    cs |= {c for c, l in [(ta[i], xa[i]) for i in range(i1, i2)] + [(tb[j], xb[j]) for j in range(j1, j2)] if l.strip()}
            return cs

        okeys = [x[0] for x in other]
        used, swapped = set(), []
        for k1 in okeys:
            for k2 in okeys:
                if k1 == k2 or k1 in used or k2 in used:
                    continue
                a1, b1 = rd(res["old"], k1).decode().split("\n"), rd(res["new"], k2).decode().split("\n")
                a2, b2 = rd(res["old"], k2).decode().split("\n"), rd(res["new"], k1).decode().split("\n")
                if cats_of(a1, b1) <= allowed and cats_of(a2, b2) <= allowed:
                    used |= {k1, k2}
                    swapped.append((k1, k2, sorted(cats_of(a1, b1) | cats_of(a2, b2))))
        for k1, k2, cs in swapped:
            print(f"순번만 바뀐 리포트 짝: 옛 {k1} ↔ 새 {k2} · 옛 {k2} ↔ 새 {k1} — 짝지은 diff 의 바뀐 절 {cs}")
        other = [x for x in other if x[0] not in used]
        cnt["reports_permuted_pairs"] = len(swapped)
        cnt["reports_changed"] = cnt["reports"] - cnt["reports_same"]
        cnt["reports_OTHER"] = len(other)
        print(json.dumps(dict(cnt), ensure_ascii=False))
        print("바뀐 리포트 수(절별):", json.dumps(dict(rep_by_cat), ensure_ascii=False))
        for x in other[:20]:
            print("OTHER", x)
        print("\n## 바뀐 줄 표 — (절, 옛 줄 → 새 줄) · 리포트 수 · 처음 시험 이름")
        for (c, o, n), e in pairs.items():
            print(f"\n[{c}] 리포트 {e['n']} · 시험 {', '.join(e['tests'])}")
            print("  옛: " + (o.replace("\n", "\n      ") if o else "(없음)"))
            print("  새: " + (n.replace("\n", "\n      ") if n else "(없음)"))
        head1 = git("rev-parse", "HEAD").strip()
        print("\nHEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or other or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        shutil.rmtree(tmp, ignore_errors=True)


main()
