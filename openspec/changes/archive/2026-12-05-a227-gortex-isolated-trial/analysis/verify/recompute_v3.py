# Manager 독립 재계산(v3 판정 칸): metrics.py 를 쓰지 않고 정답 · gortex-typecheck.jsonl · codegraph.jsonl 만으로
# 호출자 · 구성 A · 시험 포함 칸의 TP/FN/FP 를 셈. recompute_cgc.py 와 같은 정답 · 설명 규칙(dynamic 은 impls 로 펼침, ref).
# 사용: python3 -I -B recompute_v3.py [정답 A 디렉터리]
# Gortex: 응답 edges 중 to == 질의 노드인 엣지의 (file_path, line) 을 둘러싼 함수로 매핑. 엣지 kind 별로도 셈(calls 만 · 전부).
# CodeGraph: items 의 (file, line) 을 둘러싼 함수로 매핑.
import json, sys, os, collections

H = os.path.dirname(os.path.abspath(__file__))
W = os.path.join(H, "..", "measure")
A = sys.argv[1] if len(sys.argv) > 1 else "/home/daniel/a227-gortex/answers/A"


def jl(p):
    with open(p) as f:
        return [json.loads(l) for l in f if l.strip()]


with open(os.path.join(W, "sample.json")) as f:
    sample = {r["key"] for r in json.load(f)["rows"]}
impls = collections.defaultdict(set)
for i in jl(os.path.join(A, "impls.jsonl")):
    impls[i["iface"]].add(i["type"])
truth = collections.defaultdict(set)
expl = {"dynamic": collections.defaultdict(set), "ref": collections.defaultdict(set)}
for j in jl(os.path.join(A, "edges.jsonl")):
    k = j["kind"]
    if k == "static":
        if j["callee"] in sample:
            truth[j["callee"]].add(j["caller"])
    elif k == "dynamic":
        m = j["callee"].rsplit(".", 1)[1]
        for t in impls.get(j["iface"], ()):
            if t + "." + m in sample:
                expl["dynamic"][t + "." + m].add(j["caller"])
    elif k == "ref" and j["callee"] in sample:
        expl["ref"][j["callee"]].add(j["caller"])
byfile = collections.defaultdict(list)
for j in jl(os.path.join(A, "funcs.jsonl")):
    byfile[j["file"]].append((j["start"], j["end"], j["key"]))
with open(os.path.join(A, "packages.json")) as f:
    ooc = set(json.load(f)["out_of_config"])


def enclose(f, line):
    best = None
    for s, e, k in byfile.get(f, ()):
        if s <= line <= e and (best is None or e - s < best[0]):
            best = (e - s, k)
    return best and best[1]


def score(name, per_fn):
    """per_fn: {표본 키: [(file, line), ...]} → TP/FN/FP, 설명 · 매핑 실패 범주."""
    tp = fn = fp = 0
    ex, un, fpl = collections.Counter(), collections.Counter(), []
    for key in sorted(sample):
        got = set()
        for f, line in per_fn.get(key, ()):
            if not f.endswith(".go"):
                un["non_go"] += 1
                continue
            if f in ooc:
                un["out_of_config"] += 1
                continue
            k = enclose(f, line)
            if k is None:
                un["no_range"] += 1
                continue
            got.add(k)
        T = truth[key]
        tp += len(got & T)
        fn += len(T - got)
        for k in sorted(got - T):
            why = next((c for c in ("dynamic", "ref") if k in expl[c][key]), None)
            if why:
                ex[why] += 1
            else:
                fp += 1
                fpl.append((key.rsplit("/", 1)[-1], k.rsplit("/", 1)[-1]))
    print(f"{name}: queried {len(per_fn)} tp {tp} fn {fn} fp {fp} explained {dict(ex)} unmapped {dict(sorted(un.items()))}")
    print(f"  recall {tp / (tp + fn)} precision {tp / (tp + fp) if tp + fp else None}")
    for x in fpl[:5]:
        print("  FP", x)
    return tp, fn, fp


print("sample", len(sample), "truth", sum(len(truth[k]) for k in sample))
g_all, g_calls, g_kinds = {}, {}, collections.Counter()
for j in jl(os.path.join(W, "gortex-typecheck.jsonl")):
    if j["q"] != "callers" or j["fn"] not in sample or j["fn"] in g_all:
        continue
    r = json.JSONDecoder().raw_decode(j["resp"].lstrip())[0]  # 응답 뒤 꼬리 텍스트는 버리고 첫 JSON 객체만
    es = [e for e in r["edges"] if e["to"] == j["id"]]
    g_kinds.update(e["kind"] for e in es)
    g_all[j["fn"]] = [(e["file_path"], e["line"]) for e in es]
    g_calls[j["fn"]] = [(e["file_path"], e["line"]) for e in es if e["kind"] == "calls"]
print("gortex edge kinds", dict(g_kinds))
score("gortex-typecheck(all kinds)", g_all)
score("gortex-typecheck(calls only)", g_calls)
cg = {}
for j in jl(os.path.join(W, "codegraph.jsonl")):
    if j["q"] == "callers" and j["fn"] in sample and j["fn"] not in cg:
        cg[j["fn"]] = [(i["file"], i["line"]) for i in j["items"]]
score("codegraph", cg)
