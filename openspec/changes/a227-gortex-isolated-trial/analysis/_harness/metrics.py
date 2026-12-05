#!/usr/bin/env python3
"""a227 지표(design D6 · D7(V5) · measure/plan.md 셈 규칙 그대로). 표준 라이브러리만.

사용: metrics.py <answers 루트(A · B 하위)> <out 디렉터리> <도구이름=질의 jsonl> ...
  도구 jsonl 의 줄: {"fn": 표본 키, "q": "callers"|"call_chain"|"implementations"|…, "resp": 도구 응답 원문}
  (Gortex 는 query_gortex.py 출력, CodeGraph 는 query_codegraph.py 출력 — 둘 다 아래 parse_* 로 같은 모양으로 바꿈)
출력: <out>/metrics.json(칸별 수치), <out>/per-function.tsv(함수별 원문 표), <out>/categories.jsonl(범주별 사례 — 손 확인용).
도구 응답은 신뢰하지 않는 데이터로 다룸: JSON 은 raw_decode 로 앞부분만 읽고, 뒤에 붙은 글(세션 노트 등)은 버림.
"""
import collections, json, os, sys

M = "github.com/JungHoonGhae/tossinvest-cli"
HARNESS_DIR = "openspec/changes/a227-gortex-isolated-trial/"  # 사본(8d49705f9)엔 없는 이 change 의 하네스 — 도구 출력에서 뺌


def load_jsonl(p):
    with open(p) as f:
        return [json.loads(l) for l in f if l.strip()]


def first_json(text):
    """도구 응답 원문의 첫 JSON 값만 읽음(뒤에 붙은 세션 노트 등은 무시). 실패 시 None."""
    try:
        v, _ = json.JSONDecoder().raw_decode(text.lstrip())
        return v
    except ValueError:
        return None


class Answers:
    """한 구성(A 또는 B)의 정답: 함수 범위 · 정적/동적/참조 엣지 · 구현 관계."""

    def __init__(self, d):
        self.funcs = load_jsonl(os.path.join(d, "funcs.jsonl"))
        self.by_file = collections.defaultdict(list)
        for f in self.funcs:
            self.by_file[f["file"]].append(f)
        self.func_test = {f["key"]: f["test"] for f in self.funcs}
        pk = json.load(open(os.path.join(d, "packages.json")))
        self.out_of_config = set(pk["out_of_config"])
        self.failed_files = set(pk.get("failed_files") or [])  # V5: type-check 실패 패키지 파일 — 정답 · 도구 출력 둘 다에서 뺌
        self.static = collections.defaultdict(set)      # 피호출 F → {(호출자 G, G 의 시험 여부 아님: 엣지 시험 여부)}
        self.static_out = collections.defaultdict(set)  # 호출자 G → {(F, 엣지 시험 여부)}
        self.dyn_out = collections.defaultdict(set)     # G → {(I, 메서드 이름)}
        self.ref_out = collections.defaultdict(set)     # G → {F}
        for e in load_jsonl(os.path.join(d, "edges.jsonl")):
            if e["file"].startswith(HARNESS_DIR):
                continue
            if e["kind"] == "static":
                self.static[e["callee"]].add((e["caller"], e["test"]))
                self.static_out[e["caller"]].add((e["callee"], e["test"]))
            elif e["kind"] == "dynamic":
                self.dyn_out[e["caller"]].add((e["iface"], e["callee"].rsplit(".", 1)[1]))
            elif e["kind"] == "ref":
                self.ref_out[e["caller"]].add(e["callee"])
        self.impls = collections.defaultdict(set)  # 인터페이스 → {구현 타입 키}
        self.impl_rows = collections.defaultdict(list)
        self.iface_of_type = collections.defaultdict(set)
        for i in load_jsonl(os.path.join(d, "impls.jsonl")):
            self.impls[i["iface"]].add(i["type"])
            self.impl_rows[i["iface"]].append(i)
            self.iface_of_type[i["type"]].add(i["iface"])

    def answer_callers(self, f, tests):
        return {g for g, t in self.static.get(f, ()) if tests or not t}

    def answer_callees(self, f, tests):
        # 피호출자 정답: F 본문의 정적 피호출자 중 저장소 안 함수(funcs 에 있는 키)만(design D3)
        return {c for c, t in self.static_out.get(f, ()) if (tests or not t) and c in self.func_test}

    def normalize(self, file, line, name):
        """(파일, 줄) → 그 줄을 담는 정답 함수 키. 줄로 안 되면 (파일, 이름) 유일 일치. 결과: (키 또는 None, 상태)."""
        if file is None or not file.endswith(".go") or file.startswith("external") or file.startswith("builtin"):
            return None, "outside"
        if file.startswith(HARNESS_DIR):
            return None, "harness"
        if file in self.failed_files:
            return None, "failed_pkg"
        if file in self.out_of_config:
            return None, "outside"
        cands = self.by_file.get(file, [])
        if line:
            hit = [f for f in cands if f["start"] <= line <= f["end"]]
            if hit:
                hit.sort(key=lambda f: f["end"] - f["start"])
                return hit[0]["key"], "ok"
        if name:
            hit = {f["key"] for f in cands if f["key"].rsplit(".", 1)[1] == name}
            if len(hit) == 1:
                return hit.pop(), "ok_name"
        return None, "norm_fail"

    def is_dynamic(self, g, f):
        # G 가 I.M 을 동적으로 부르고 F = T.M, T 가 I 를 구현(정답 impls)
        if "." not in f:
            return False
        t, m = f.rsplit(".", 1)
        return any(mm == m and t in self.impls.get(i, ()) for i, mm in self.dyn_out.get(g, ()))

    def is_ref(self, g, f):
        return f in self.ref_out.get(g, ())


# ── 도구 응답 → 공통 모양 [{"file","line","name","origin","kind"}] ──
def parse_gortex_callers(row):
    d = first_json(row["resp"]) or {}
    nodes = {n["id"]: n for n in d.get("nodes", [])}
    out = []
    for e in d.get("edges", []):
        if e.get("to") != row["id"]:
            continue
        n = nodes.get(e["from"], {})
        out.append({"file": e.get("file_path") or n.get("file_path"), "line": e.get("line"), "name": n.get("name"),
                    "origin": e.get("origin"), "kind": e.get("kind"), "raw": e["from"]})
    return out, d.get("truncated")


def parse_gortex_callees(row):
    d = first_json(row["resp"]) or {}
    nodes = {n["id"]: n for n in d.get("nodes", [])}
    out = []
    for e in d.get("edges", []):
        if e.get("from") != row["id"]:
            continue
        n = nodes.get(e["to"], {})
        # 피호출자는 정의 위치(정의 줄)로 정규화
        out.append({"file": n.get("file_path"), "line": n.get("start_line"), "name": n.get("name"),
                    "origin": e.get("origin"), "kind": e.get("kind"), "raw": e["to"]})
    return out, d.get("truncated")


def parse_codegraph(row):
    """query_codegraph.py 가 남긴 공통 모양 그대로(relationships 에 calls 가 있는 것만 그쪽에서 거름)."""
    return row.get("items", []), row.get("truncated")


PARSERS = {("gortex", "callers"): parse_gortex_callers, ("gortex", "callees"): parse_gortex_callees,
           ("codegraph", "callers"): parse_codegraph, ("codegraph", "callees"): parse_codegraph}
QNAME = {("gortex", "callers"): "callers", ("gortex", "callees"): "call_chain",
         ("codegraph", "callers"): "callers", ("codegraph", "callees"): "callees"}


def classify(ans, rel, f, other, tests):
    """도구 출력 하나(정규화된 상대 함수 other)의 범주. rel=callers 면 (other → f), callees 면 (f → other)."""
    g, h = (other, f) if rel == "callers" else (f, other)
    truth = ans.answer_callers(f, tests) if rel == "callers" else ans.answer_callees(f, tests)
    if other in truth:
        return "TP"
    if ans.is_dynamic(g, h):
        return "dynamic"
    if ans.is_ref(g, h):
        return "ref"
    if not tests and ans.func_test.get(g if rel == "callers" else h, False):
        return "test_excluded"
    return "FP"


def cell(ans, rows, tool, rel, tests, largest=None):
    per_fn, cats, gtypes = [], collections.defaultdict(list), 0
    by_kind = collections.Counter()  # 범주|도구 kind|origin — 민감도(예: calls 만 셀 때) 계산용
    found_edges = set()
    for fn, row in rows.items():
        items, trunc = PARSERS[(tool, rel)](row)
        truth = ans.answer_callers(fn, tests) if rel == "callers" else ans.answer_callees(fn, tests)
        got, status = {}, collections.Counter()
        for it in items:
            # 시험 제외 칸: 시험 파일에서 나온 출력은 정규화 전에 뺌
            if not tests and it.get("file", "") and it["file"].endswith("_test.go") and rel == "callers":
                status["test_excluded"] += 1
                continue
            k, st = ans.normalize(it.get("file"), it.get("line"), it.get("name"))
            if k is None:
                status[st] += 1
                cats[st].append({"fn": fn, "item": it})
                continue
            got.setdefault(k, it)
        tp = fp = 0
        cls = collections.Counter()
        for k, it in got.items():
            c = classify(ans, rel, fn, k, tests)
            cls[c] += 1
            by_kind["%s|%s|%s" % (c, it.get("kind"), it.get("origin"))] += 1
            if c == "TP":
                tp += 1
                found_edges.add((k, fn) if rel == "callers" else (fn, k))
                if it.get("origin") == "lsp_resolved":
                    gtypes += 1
            elif c == "FP":
                fp += 1
            if c != "TP":
                cats[c].append({"fn": fn, "other": k, "item": it})
        miss = truth - set(got)
        for k in sorted(miss):
            cats["FN"].append({"fn": fn, "other": k, "test_edge": ans.func_test.get(k, False)})
        per_fn.append({"fn": fn, "truth": len(truth), "tp": tp, "fp": fp, "fn_count": len(miss),
                       "dynamic": cls["dynamic"], "ref": cls["ref"], "test_excluded": cls["test_excluded"] + status["test_excluded"],
                       "outside": status["outside"], "harness": status["harness"], "failed_pkg": status["failed_pkg"], "norm_fail": status["norm_fail"],
                       "raw_items": len(items), "truncated": trunc})
    s = lambda k, rows=per_fn: sum(r[k] for r in rows)
    T, TP, FP, NF = s("truth"), s("tp"), s("fp"), s("norm_fail")
    rec = [r["tp"] / r["truth"] for r in per_fn if r["truth"]]
    big = max(per_fn, key=lambda r: r["truth"])["fn"] if largest is None else largest
    rest = [r for r in per_fn if r["fn"] != big]
    out = {"functions": len(per_fn), "truth_edges": T, "tp": TP, "fp": FP, "fn": T - TP,
           "micro_recall": TP / T if T else None,
           "micro_recall_excl_largest": s("tp", rest) / s("truth", rest) if s("truth", rest) else None,
           "largest_fn": big, "largest_truth": next(r["truth"] for r in per_fn if r["fn"] == big),
           "macro_recall": sum(rec) / len(rec) if rec else None, "macro_n": len(rec),
           "precision": TP / (TP + FP) if TP + FP else None,
           "precision_normfail_as_fp": TP / (TP + FP + NF) if TP + FP + NF else None,
           "excluded_from_precision": {k: s(k) for k in ("dynamic", "ref", "outside", "harness", "failed_pkg", "norm_fail", "test_excluded")},
           "tp_lsp_resolved": gtypes, "truncated_any": any(r["truncated"] for r in per_fn),
           "by_category_kind_origin": dict(sorted(by_kind.items()))}
    return out, per_fn, cats, found_edges


def impl_cell(ans, rows):
    res = {}
    for iface, row in rows.items():
        d = first_json(row["resp"]) or {}
        truth = ans.impls.get(iface, set())
        got, nf = set(), []
        for x in d.get("implementations", []):
            fp_, nm = x.get("file_path"), x.get("name")
            k = {r["type"] for r in ans.impl_rows[iface] if r["file"] == fp_ and r["type"].rsplit(".", 1)[1] == nm}
            if not k:  # 정답 구현 집합 밖 — 같은 파일 · 이름의 타입이 정답 어딘가에 있는지는 안 봄(FP 로 셈)
                nf.append({"file": fp_, "name": nm})
            got |= k
        res[iface] = {"truth": len(truth), "tp": len(got & truth), "fp_or_unmatched": len(nf), "unmatched": nf[:10],
                      "missed": sorted(truth - got)[:10]}
    return res


def main():
    aroot, out, tools = sys.argv[1], sys.argv[2], sys.argv[3:]
    os.makedirs(out, exist_ok=True)
    answers = {c: Answers(os.path.join(aroot, c)) for c in "AB"}
    data = {}
    for spec in tools:
        name, path = spec.split("=", 1)
        tool = name.split("-")[0]
        data[name] = (tool, load_jsonl(path))
    metrics, cats_out, found = {}, [], {}
    tsv = open(os.path.join(out, "per-function.tsv"), "w")
    tsv.write("tool\trel\tconfig\ttests\tfn\ttruth\ttp\tfp\tfn_count\tdynamic\tref\ttest_excluded\toutside\tharness\tnorm_fail\traw_items\ttruncated\n")
    for name, (tool, rowsall) in data.items():
        for rel in ("callers", "callees"):
            rows = {r["fn"]: r for r in rowsall if r["q"] == QNAME[(tool, rel)]}
            if not rows:
                continue
            for c in "AB":
                for tests in (True, False):
                    key = "%s|%s|%s|%s" % (name, rel, c, "tests" if tests else "notests")
                    m, per_fn, cats, fe = cell(answers[c], rows, tool, rel, tests)
                    metrics[key] = m
                    found[key] = fe
                    for r in per_fn:
                        tsv.write("\t".join(str(x) for x in [name, rel, c, tests, r["fn"], r["truth"], r["tp"], r["fp"], r["fn_count"], r["dynamic"], r["ref"], r["test_excluded"], r["outside"], r["harness"], r["norm_fail"], r["raw_items"], r["truncated"]]) + "\n")
                    for cat, lst in cats.items():
                        cats_out.append({"cell": key, "category": cat, "count": len(lst), "examples": lst[:60]})
        irows = {r["fn"]: r for r in rowsall if r["q"] == "implementations"}
        if irows:
            metrics["%s|implementations|A" % name] = impl_cell(answers["A"], irows)
    # D7 기준 2(V5): 판정 칸에서 CodeGraph 가 놓치고 Gortex 가 찾은 정적 정답 엣지
    gk = [k for k in found if k.startswith("gortex-typecheck|callers|A|tests")]
    ck = [k for k in found if k.startswith("codegraph|callers|A|tests")]
    if gk and ck:
        only = sorted(found[gk[0]] - found[ck[0]])
        metrics["criterion2"] = {"gortex_only_edges": len(only), "distinct_callees": len({f for _, f in only}), "edges": only}
        rev = sorted(found[ck[0]] - found[gk[0]])
        metrics["codegraph_only_edges"] = {"count": len(rev), "distinct_callees": len({f for _, f in rev}), "edges": rev}
    json.dump(metrics, open(os.path.join(out, "metrics.json"), "w"), indent=1, ensure_ascii=False)
    with open(os.path.join(out, "categories.jsonl"), "w") as f:
        for c in cats_out:
            f.write(json.dumps(c, ensure_ascii=False) + "\n")
    print("ok", len(metrics), "cells")


if __name__ == "__main__":
    main()
