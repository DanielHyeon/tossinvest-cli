# Manager 독립 재계산: metrics.py 를 쓰지 않고 정답 · cgc.jsonl 만으로 판정 칸(호출자 · 구성 A · 시험 포함) TP/FN/FP 를 셈.
# 사용: python3 -I -B recompute_cgc.py [정답 A 디렉터리] [base .go 목록]
#   기본값: /home/daniel/a227-gortex/answers/A · /home/daniel/a227-gortex/cgc/etc/base-go-files.txt(저장소 밖 — 경로를 이 파일에서 유도할 수 없음).
#   저장소 안 입력(measure/ · _harness/cgc_prefix.txt)은 이 파일 위치에서 유도함(gstack v4 P3-7).
# 설명(FP 에서 뺌, metrics.py classify 와 같은 규칙):
#   dynamic — 정답 dynamic 엣지는 피호출이 인터페이스 메서드 키(I.M)라 그대로는 구체 T.M 과 안 맞음 → impls.jsonl 로 I 를 구현한 T 마다 T.M 으로 펼침.
#   ref — 정답 ref 엣지(피호출 = 구체 함수 키).
#   funcvalue — metrics.py 는 쓰지 않음. 여기서는 따로 세기만 하고 FP 에서 빼지 않음(뺐을 때 값도 찍음).
# 매핑 안 된 행(정밀도 분모 밖)의 범주: outside_snapshot(사본 접두사 아님) · non_go · out_of_config · no_answer_range · in_file_no_range · other.
import json, sys, os, collections

H = os.path.dirname(os.path.abspath(__file__))
W = os.path.join(H, "..", "measure")
PFX = open(os.path.join(H, "..", "_harness", "cgc_prefix.txt")).read().strip()
A = sys.argv[1] if len(sys.argv) > 1 else "/home/daniel/a227-gortex/answers/A"
BASE = sys.argv[2] if len(sys.argv) > 2 else "/home/daniel/a227-gortex/cgc/etc/base-go-files.txt"


def jl(p):
    with open(p) as f:
        return [json.loads(l) for l in f if l.strip()]


with open(os.path.join(W, "sample.json")) as f:
    sample = {r["key"] for r in json.load(f)["rows"]}
impls = collections.defaultdict(set)
for i in jl(os.path.join(A, "impls.jsonl")):
    impls[i["iface"]].add(i["type"])
truth = collections.defaultdict(set)
expl = {"dynamic": collections.defaultdict(set), "ref": collections.defaultdict(set), "funcvalue": collections.defaultdict(set)}
dyn_raw = 0
for j in jl(os.path.join(A, "edges.jsonl")):
    k = j["kind"]
    if k == "static":
        if j["callee"] in sample:
            truth[j["callee"]].add(j["caller"])
    elif k == "dynamic":
        m = j["callee"].rsplit(".", 1)[1]
        for t in impls.get(j["iface"], ()):  # I.M → 구현 T 마다 T.M
            if t + "." + m in sample:
                dyn_raw += 1
                expl["dynamic"][t + "." + m].add(j["caller"])
    elif j["callee"] in sample:  # ref · funcvalue: 피호출이 구체 함수 키
        expl[k][j["callee"]].add(j["caller"])
byfile = collections.defaultdict(list)
for j in jl(os.path.join(A, "funcs.jsonl")):
    byfile[j["file"]].append((j["start"], j["end"], j["key"]))
with open(os.path.join(A, "packages.json")) as f:
    ooc = set(json.load(f)["out_of_config"])
with open(BASE) as f:
    nar = {l.strip() for l in f if l.strip()} - set(byfile) - ooc


def enclose(f, line):
    best = None
    for s, e, k in byfile.get(f, ()):
        if s <= line <= e and (best is None or e - s < best[0]):
            best = (e - s, k)
    return best and best[1]


tp = fn = fp = 0
unmapped = collections.Counter()
ex = collections.Counter()
fpl, fv_fp = [], 0
seen = set()
for j in jl(os.path.join(W, "cgc.jsonl")):
    if j["q"] != "callers" or j["fn"] not in sample or j["fn"] in seen:
        continue
    seen.add(j["fn"])
    got = set()
    for r in j["rows"]:
        path, defl, calll = r[2], r[3], r[4]
        if not path.startswith(PFX):
            unmapped["outside_snapshot"] += 1
            continue
        f = path[len(PFX):]
        cat = "non_go" if not f.endswith(".go") else "out_of_config" if f in ooc else "no_answer_range" if f in nar else None
        if cat:
            unmapped[cat] += 1
            continue
        k = enclose(f, calll) if calll and calll > 0 else (enclose(f, defl) if defl else None)
        if k is None:
            unmapped["in_file_no_range" if f in byfile else "other"] += 1
            continue
        got.add(k)
    T = truth[j["fn"]]
    tp += len(got & T)
    fn += len(T - got)
    for k in sorted(got - T):
        why = next((c for c in ("dynamic", "ref") if k in expl[c][j["fn"]]), None)
        if why:
            ex[why] += 1
            continue
        fp += 1
        fpl.append((j["fn"].rsplit("/", 1)[-1], k.rsplit("/", 1)[-1]))
        if k in expl["funcvalue"][j["fn"]]:
            fv_fp += 1
print("sample", len(sample), "queried", len(seen), "truth", sum(len(truth[k]) for k in sample))
print("answer explain edges in sample: dynamic(expanded via impls)", dyn_raw, "ref", sum(len(v) for v in expl["ref"].values()),
      "funcvalue", sum(len(v) for v in expl["funcvalue"].values()))
print("tp", tp, "fn", fn, "fp", fp, "explained", dict(ex), "unmapped_rows", sum(unmapped.values()), dict(sorted(unmapped.items())))
print("recall", tp / (tp + fn), "precision", tp / (tp + fp))
print("funcvalue_also_explains_fp", fv_fp, "precision_if_funcvalue_excluded", tp / (tp + fp - fv_fp))
for x in fpl[:12]:
    print(" FP", x)
