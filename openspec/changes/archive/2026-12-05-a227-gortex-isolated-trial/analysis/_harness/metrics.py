#!/usr/bin/env python3
"""a227 지표(design D6 · D7(V5) · measure/plan.md 셈 규칙 그대로). 표준 라이브러리만.

사용: metrics.py [--base-go <base .go 목록>] [--sample <sample.json>] <answers 루트(A · B 하위)> <out 디렉터리> <도구이름=질의 jsonl> ...
  도구 이름은 KNOWN_TOOLS 중 하나여야 함(아니면 rc 2 — 판정 칸 키가 조용히 사라지는 것을 막음, gstack v3 P3-8).
  질의 실패(오류 · 시간 초과 · 비 JSON · pick≠ok · rc≠0 · 표본에 있는데 행 없음)는 query_fail 로 세어 stdout 에 알림.
  판정 칸(<도구>|callers|A|tests)에 query_fail 이 있으면 metrics.json 에 judgment_incomplete 를 적고 rc 3 — 그 칸은 「미완료」(gstack v3 P2-1).
  도구 jsonl 의 줄: {"fn": 표본 키, "q": "callers"|"call_chain"|"implementations"|…, "resp": 도구 응답 원문}
  (Gortex 는 query_gortex.py 출력, CodeGraph 는 query_codegraph.py 출력, CGC 는 query_cgc.py 출력 — 모두 아래 parse_* 로 같은 모양으로 바꿈)
  --base-go: base(8d49705f9) 의 .go 경로 목록(`git ls-tree -r --name-only <base> | grep '[.]go$'`). 주면 범주 no_answer_range 를 켬(v4 X6).
출력: <out>/metrics.json(칸별 수치), <out>/per-function.tsv(함수별 원문 표), <out>/categories.jsonl(범주별 사례 — 손 확인용).
도구 응답은 신뢰하지 않는 데이터로 다룸: JSON 은 raw_decode 로 앞부분만 읽고, 뒤에 붙은 글(세션 노트 등)은 버림.
"""
import collections, json, os, sys

M = "github.com/JungHoonGhae/tossinvest-cli"
HARNESS_DIR = "openspec/changes/a227-gortex-isolated-trial/"  # 사본(8d49705f9)엔 없는 이 change 의 하네스 — 도구 출력에서 뺌
# v4 W3.4 · X5: CGC 는 래퍼 안 절대 · resolve 경로를 저장함. 이 접두사를 떼어 저장소 상대 경로로 바꿈.
# 떼기에 실패한 경로는 바꾸지 않고 절대경로 그대로 넘김 → normalize 가 norm_fail(부분 집계 strip_fail)로 셈(X5 · r2 N9).
# 접두사 정본은 한 곳(cgc_prefix.txt) — completion.sh · verify/recompute_cgc.py 도 같은 파일을 읽음(gstack v4 P3-6).
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "cgc_prefix.txt")) as _f:
    CGC_PREFIX = _f.read().strip()


KNOWN_TOOLS = ("gortex-typecheck", "gortex-callgraph", "codegraph", "cgc")


def query_fail_reason(tool, row):
    """질의 행 하나가 답을 못 받았으면 사유, 받았으면 None. 실패 행을 「출력 0」 으로 채점하지 않으려고 씀(gstack v3 P2-1)."""
    if row.get("is_error") or row.get("error"):
        return "error"  # Gortex: MCP isError · mcpdrive 오류(「a227: timeout」 포함)
    if row.get("rc") not in (None, 0):
        return "rc"  # CodeGraph CLI 종료 코드
    if row.get("pick", "ok") != "ok":
        return "pick"  # CodeGraph · CGC: 대상 노드 0 · 2 이상
    if tool == "gortex" and first_json(row.get("resp") or "") is None:
        return "not_json"
    return None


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

    def __init__(self, d, base_go=None):
        self.funcs = load_jsonl(os.path.join(d, "funcs.jsonl"))
        self.by_file = collections.defaultdict(list)
        for f in self.funcs:
            self.by_file[f["file"]].append(f)
        self.func_test = {f["key"]: f["test"] for f in self.funcs}
        pk = json.load(open(os.path.join(d, "packages.json")))
        self.out_of_config = set(pk["out_of_config"])
        self.failed_files = set(pk.get("failed_files") or [])  # V5: type-check 실패 패키지 파일 — 정답 · 도구 출력 둘 다에서 뺌
        # v4 X6(W5 보충): 정답 범위 없는 .go = base .go − funcs.jsonl 파일 − out_of_config.
        # 내역(구성 A 예상 61): archive 35 + 진행 중 a087 `//go:build ignore` 2 + 패키지 안 함수 없는 파일 24.
        # 구성 밖과 같이 정밀도 분모에서 빼고 따로 셈(민감도 precision_not_in_package_as_fp 로 FP 로 넣은 값도 냄 — r2 N7).
        self.no_answer_range = set(base_go or ()) - set(self.by_file) - self.out_of_config
        self.static = collections.defaultdict(set)      # 피호출 F → {(호출자 G, G 의 시험 여부 아님: 엣지 시험 여부)}
        self.static_sites = collections.defaultdict(set)  # 피호출 F → {(호출 자리 파일, 줄, 호출자 G, 엣지 시험 여부)} — v4 W2.2 · 양성 대조용
        self.static_out = collections.defaultdict(set)  # 호출자 G → {(F, 엣지 시험 여부)}
        self.dyn_out = collections.defaultdict(set)     # G → {(I, 메서드 이름)}
        self.ref_out = collections.defaultdict(set)     # G → {F}
        for e in load_jsonl(os.path.join(d, "edges.jsonl")):
            if e["file"].startswith(HARNESS_DIR):
                continue
            if e["kind"] == "static":
                self.static[e["callee"]].add((e["caller"], e["test"]))
                self.static_out[e["caller"]].add((e["callee"], e["test"]))
                self.static_sites[e["callee"]].add((e["file"], e["line"], e["caller"], e["test"]))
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
        if file is None:
            return None, "outside"
        if file.startswith("/"):  # v4 X5: 사본 접두사 떼기 실패(절대경로 그대로 옴) → 정규화 실패(구성 밖으로 새지 않게 맨 앞에서)
            return None, "norm_fail"
        if not file.endswith(".go") or file.startswith("external") or file.startswith("builtin"):
            return None, "outside"
        if file.startswith(HARNESS_DIR):
            return None, "harness"
        if file in self.failed_files:
            return None, "failed_pkg"
        if file in self.out_of_config:
            return None, "outside"
        if file in self.no_answer_range:
            return None, "no_answer_range"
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


def cgc_strip(path):
    """CGC 절대경로 → 저장소 상대. 접두사가 안 맞으면 원래 값 그대로(→ norm_fail, X5)."""
    if isinstance(path, str) and path.startswith(CGC_PREFIX):
        return path[len(CGC_PREFIX):]
    return path


def parse_cgc(row):
    """query_cgc.py 의 행 [label(c), c.name, c.path, c.line_number, r.line_number, label(r), tier, confidence, confidence_label].
    호출자: 호출 줄 대체 순서(X5 · r2 N11) — r.line_number > 0 → Function 호출자의 c.line_number(정의 줄) → 이름(normalize 가 처리).
    피호출자: 정의 위치(c.path, c.line_number)로 정규화. 노드 없음 · 모호(pick != ok)면 rows 가 비어 정답은 전부 FN."""
    out = []
    for lc, name, path, cline, rline, lr, tier, conf, clab in row.get("rows", []):
        if row["q"] == "callers":
            line = rline if isinstance(rline, int) and rline > 0 else (cline if lc == "Function" else None)
        else:
            line = cline
        out.append({"file": cgc_strip(path), "line": line, "name": name, "kind": lr, "origin": clab,
                    "label": lr, "conf_label": clab, "caller_label": lc, "tier": tier, "raw_path": path})
    return out, False


PARSERS = {("gortex", "callers"): parse_gortex_callers, ("gortex", "callees"): parse_gortex_callees,
           ("codegraph", "callers"): parse_codegraph, ("codegraph", "callees"): parse_codegraph,
           ("cgc", "callers"): parse_cgc, ("cgc", "callees"): parse_cgc}
QNAME = {("gortex", "callers"): "callers", ("gortex", "callees"): "call_chain",
         ("codegraph", "callers"): "callers", ("codegraph", "callees"): "callees",
         ("cgc", "callers"): "callers", ("cgc", "callees"): "callees"}
# v4 X5 민감도(판정 칸 호출자 A · 시험 포함에서만): 도구별 (이름, 출력 항목 거름)
SENS = {"gortex": [("calls_only", lambda i: i.get("kind") == "calls")],
        "cgc": [("calls_only", lambda i: i.get("label") == "CALLS"),
                ("extracted_only", lambda i: i.get("conf_label") == "EXTRACTED")]}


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


def cell(ans, rows, tool, rel, tests, largest=None, keep=None):
    per_fn, cats, gtypes = [], collections.defaultdict(list), 0
    by_kind = collections.Counter()  # 범주|도구 kind|origin — 민감도(예: calls 만 셀 때) 계산용
    found_edges = set()
    for fn, row in rows.items():
        items, trunc = PARSERS[(tool, rel)](row)
        if keep is not None:
            items = [i for i in items if keep(i)]
        truth = ans.answer_callers(fn, tests) if rel == "callers" else ans.answer_callees(fn, tests)
        got, status = {}, collections.Counter()
        non_go = set()
        for it in items:
            # 시험 제외 칸: 시험 파일에서 나온 출력은 정규화 전에 뺌
            if not tests and it.get("file", "") and it["file"].endswith("_test.go") and rel == "callers":
                status["test_excluded"] += 1
                continue
            k, st = ans.normalize(it.get("file"), it.get("line"), it.get("name"))
            if st == "norm_fail" and (it.get("file") or "").startswith("/"):
                status["strip_fail"] += 1  # norm_fail 의 부분 집계(X5)
            if tool == "cgc" and st == "outside" and it.get("file") and not it["file"].endswith(".go"):
                # v4 X5 · r2 N16: Go 대상의 비 Go 호출자는 CGC 열에서만 FP(정의상 오류). v3 열은 종전대로 outside.
                non_go.add((it["file"], it.get("line"), it.get("name")))
                cats["non_go_fp"].append({"fn": fn, "item": it})
                continue
            if k is None:
                status[st] += 1
                cats[st].append({"fn": fn, "item": it})
                continue
            got.setdefault(k, it)
        tp, fp = 0, len(non_go)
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
                       "raw_items": len(items), "truncated": trunc,
                       "no_answer_range": status["no_answer_range"], "strip_fail": status["strip_fail"], "non_go_fp": len(non_go)})
    s = lambda k, rows=per_fn: sum(r[k] for r in rows)
    T, TP, FP, NF, NAR, RAW = s("truth"), s("tp"), s("fp"), s("norm_fail"), s("no_answer_range"), s("raw_items")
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
           "precision_not_in_package_as_fp": TP / (TP + FP + NAR) if TP + FP + NAR else None,  # v4 X5 · r2 N7
           "excluded_from_precision": {k: s(k) for k in ("dynamic", "ref", "outside", "harness", "failed_pkg", "norm_fail", "test_excluded", "no_answer_range")},
           "strip_fail": s("strip_fail"), "non_go_fp": s("non_go_fp"), "raw_items": RAW,
           "norm_fail_ratio": NF / RAW if RAW else None,  # v4 X5 · r2 N9 · N14: 분자 Σ norm_fail(떼기 실패 포함), 분모 Σ raw_items(중복 제거 전)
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


def answer_deflines(ans, snaproot, files):
    """v4 X3(r2 N3 수리 글자 그대로): 파일 F 의 정답 정의 줄 집합 = funcs.jsonl(구성 A)에서 file == F 인 행의 start 를 중복 없이.
    단 init 이 참이면서 사본의 그 줄이 `func` 로 시작하지 않는 행(= var 블록 의사 행)은 뺌."""
    out = {}
    for f in files:
        lines = None
        s = set()
        for r in ans.by_file.get(f, ()):
            if r.get("init"):
                if lines is None:
                    with open(os.path.join(snaproot, f), encoding="utf-8", errors="replace") as fh:
                        lines = fh.read().split("\n")
                if not lines[r["start"] - 1].startswith("func"):
                    continue
            s.add(r["start"])
        out[f] = s
    return out


def judgment_files(ans, sample_rows):
    """W2.2 대상 파일 = 표본 정의 파일 ∪ 판정 칸(구성 A · 시험 포함) 정답 호출자의 호출 자리 파일."""
    files = {r["file"] for r in sample_rows}
    for r in sample_rows:
        files |= {f for f, _, _, _ in ans.static_sites.get(r["key"], ())}
    return sorted(files)


def completion(argv):
    """metrics.py completion <answers A> <사본 루트> <sample.json> <query_cgc stats json> <out json> — W2 · X3 · X4.2 판정 재료."""
    adir, snap, sample, stats, outp = argv
    ans = Answers(adir)
    rows = json.load(open(sample))["rows"]
    st = json.load(open(stats))
    cg = collections.defaultdict(set)
    for path, line in st["function_rows"]:
        cg[cgc_strip(path)].add(line)
    res = {"counts": st["counts"]}
    for scope, files in (("judgment_files", judgment_files(ans, rows)), ("all_answer_files", sorted(ans.by_file))):
        want = answer_deflines(ans, snap, files)
        bad = {f: {"answer_only": sorted(want[f] - cg.get(f, set())), "cgc_only": sorted(cg.get(f, set()) - want[f]),
                   "whole_file_missing": not cg.get(f)} for f in files if want[f] != cg.get(f, set())}
        res[scope] = {"files": len(files), "equal": len(files) - len(bad), "mismatch": len(bad),
                      "whole_file_missing": sorted(f for f, b in bad.items() if b["whole_file_missing"]),
                      "mismatches": dict(list(sorted(bad.items()))[:50])}
    json.dump(res, open(outp, "w"), indent=1, ensure_ascii=False)
    print(json.dumps({k: ({kk: vv for kk, vv in v.items() if kk != "mismatches"} if isinstance(v, dict) else v) for k, v in res.items()}, ensure_ascii=False))


def controls(argv):
    """metrics.py controls <answers A> <sample.json> <out json> — W2.3 양성 대조 엣지 3 개를 정답에서 결정적으로 고름(질의 전).
    규칙: 판정 칸(구성 A · 시험 포함) 정적 정답 호출 자리 (피호출 키, 호출자 키, 파일, 줄) 사전순에서 처음 맞는 것.
      공통: 호출자가 init 아님 · 자기 재귀 아님(호출자 ≠ 피호출 — 재귀는 도구 특성(v3 Gortex FN 1 건)이라 배관 단언에 부적합).
      same_pkg_direct: 시험 아닌 파일 · 호출자 패키지 = 피호출 패키지 · 피호출이 메서드 아닌 함수 · 호출자가 init 아님 (배관 단언, X3)
      cross_pkg: 시험 아닌 파일 · 패키지 다름 · 호출자가 init 아님 (보고용)
      test_file: 호출 자리가 _test.go · 호출자가 init 아님 (보고용)"""
    adir, sample, outp = argv
    ans = Answers(adir)
    meta = {f["key"]: f for f in ans.funcs}
    rows = json.load(open(sample))["rows"]
    sites = sorted((r["key"], g, f, l, t) for r in rows for f, l, g, t in ans.static_sites.get(r["key"], ()))
    pkg = lambda k: meta[k]["pkg"].split(" ")[0]  # 시험 변형 표기 「p [p.test]」 의 앞 경로만
    is_func = lambda k: "." not in k[len(pkg(k)) + 1:]
    preds = {"same_pkg_direct": lambda c, g, f, t: not f.endswith("_test.go") and pkg(g) == pkg(c) and is_func(c),
             "cross_pkg": lambda c, g, f, t: not f.endswith("_test.go") and pkg(g) != pkg(c),
             "test_file": lambda c, g, f, t: f.endswith("_test.go")}
    out = {}
    for name, pr in preds.items():
        for c, g, f, l, t in sites:
            if g in meta and g != c and not meta[g].get("init") and pr(c, g, f, t):
                out[name] = {"callee": c, "callee_file": meta[c]["file"], "callee_start": meta[c]["start"],
                             "caller": g, "caller_file": meta[g]["file"], "caller_start": meta[g]["start"], "call_file": f, "call_line": l}
                break
    json.dump(out, open(outp, "w"), indent=1, ensure_ascii=False)
    print(json.dumps(out, indent=1, ensure_ascii=False))


def main():
    if sys.argv[1] == "completion":
        return completion(sys.argv[2:])
    if sys.argv[1] == "controls":
        return controls(sys.argv[2:])
    args = sys.argv[1:]
    base_go = sample = None
    while args[0] in ("--base-go", "--sample"):
        if args[0] == "--base-go":
            base_go = [l.strip() for l in open(args[1]) if l.strip()]
        else:
            with open(args[1]) as f:
                sample = {r["key"] for r in json.load(f)["rows"]}
        args = args[2:]
    aroot, out, tools = args[0], args[1], args[2:]
    unknown = [t.split("=", 1)[0] for t in tools if t.split("=", 1)[0] not in KNOWN_TOOLS]
    if unknown:
        sys.exit("알 수 없는 도구 이름 %s — 허용: %s" % (unknown, ", ".join(KNOWN_TOOLS)))
    os.makedirs(out, exist_ok=True)
    answers = {c: Answers(os.path.join(aroot, c), base_go) for c in "AB"}
    data = {}
    for spec in tools:
        name, path = spec.split("=", 1)
        tool = name.split("-")[0]
        data[name] = (tool, load_jsonl(path))
    metrics, cats_out, found = {}, [], {}
    tsv = open(os.path.join(out, "per-function.tsv"), "w")
    tsv.write("tool\trel\tconfig\ttests\tfn\ttruth\ttp\tfp\tfn_count\tdynamic\tref\ttest_excluded\toutside\tharness\tnorm_fail\traw_items\ttruncated\tno_answer_range\tstrip_fail\tnon_go_fp\n")
    # gstack v3 P2-1: 기대 함수 = --sample 이 있으면 표본, 없으면 같은 관계를 질의한 모든 도구 행의 합집합.
    # shortcut: --sample 없이 모든 도구에서 같이 빠진 함수는 못 봄, 재측정 명령은 --sample 을 줌(measure/plan.md).
    expect = {rel: sample if sample is not None else {r["fn"] for t, ra in data.values() for r in ra if r["q"] == QNAME[(t, rel)]}
              for rel in ("callers", "callees")}
    query_fail = {}
    for name, (tool, rowsall) in data.items():
        for rel in ("callers", "callees"):
            rows = {r["fn"]: r for r in rowsall if r["q"] == QNAME[(tool, rel)]}
            if not rows:
                continue
            qf = {fn: query_fail_reason(tool, r) for fn, r in rows.items()}
            qf = {fn: why for fn, why in qf.items() if why}
            qf.update({fn: "missing_row" for fn in expect[rel] - set(rows)})
            query_fail["%s|%s" % (name, rel)] = qf
            print("query_fail", name, rel, len(qf), sorted(qf.items())[:10])
            for c in "AB":
                for tests in (True, False):
                    key = "%s|%s|%s|%s" % (name, rel, c, "tests" if tests else "notests")
                    m, per_fn, cats, fe = cell(answers[c], rows, tool, rel, tests)
                    metrics[key] = m
                    found[key] = fe
                    fp_rows = [(r["fn"], r["failed_pkg"]) for r in per_fn if r["failed_pkg"]]
                    if fp_rows:  # gstack v3 P3-8: TSV 열을 더하면 커밋 산출이 바뀌므로 stdout 으로만
                        print("failed_pkg_per_fn", key, len(fp_rows), fp_rows[:10])
                    for r in per_fn:
                        tsv.write("\t".join(str(x) for x in [name, rel, c, tests, r["fn"], r["truth"], r["tp"], r["fp"], r["fn_count"], r["dynamic"], r["ref"], r["test_excluded"], r["outside"], r["harness"], r["norm_fail"], r["raw_items"], r["truncated"], r["no_answer_range"], r["strip_fail"], r["non_go_fp"]]) + "\n")
                    for cat, lst in cats.items():
                        cats_out.append({"cell": key, "category": cat, "count": len(lst), "examples": lst[:60]})
        # v4 X5 민감도 — 판정 칸(호출자 A · 시험 포함)만
        crow = {r["fn"]: r for r in rowsall if r["q"] == QNAME.get((tool, "callers"))}
        for sname, keep in SENS.get(tool, ()) if crow else ():
            key = "%s~%s|callers|A|tests" % (name, sname)
            m, _, cats, fe = cell(answers["A"], crow, tool, "callers", True, keep=keep)
            metrics[key] = m
            found[key] = fe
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
    if base_go is not None:
        metrics["no_answer_range"] = {c: {"count": len(answers[c].no_answer_range), "files": sorted(answers[c].no_answer_range)} for c in "AB"}
    # v4 축 A(X2 · W6): 판정 칸에서 CGC 가 놓치고 Gortex 가 찾은 정적 정답 엣지(A1), 정밀도 비교(A2), norm_fail 비율(A3 일부)
    J = "|callers|A|tests"
    if any(t == "cgc" for t, _ in data.values()) and not ("gortex-typecheck" + J in found and "cgc" + J in found):
        print("axisA_skipped: 도구 이름이 정확히 'cgc' · 'gortex-typecheck' 가 아님", sorted(data))
    if "gortex-typecheck" + J in found and "cgc" + J in found:
        g, c = found["gortex-typecheck" + J], found["cgc" + J]
        ax = {}
        for cv in ("cgc", "cgc~calls_only", "cgc~extracted_only"):
            only = sorted(g - found[cv + J])
            ax[cv] = {"gortex_only_edges": len(only), "distinct_callees": len({f for _, f in only}), "edges": only,
                      "cgc_only_edges": sorted(found[cv + J] - g), "precision": metrics[cv + J]["precision"],
                      "precision_not_in_package_as_fp": metrics[cv + J]["precision_not_in_package_as_fp"],
                      "precision_normfail_as_fp": metrics[cv + J]["precision_normfail_as_fp"],
                      "norm_fail_ratio": metrics[cv + J]["norm_fail_ratio"]}
        gp = metrics["gortex-typecheck" + J]["precision"]
        cp = metrics["cgc" + J]["precision"]
        ax["A1"] = ax["cgc"]["gortex_only_edges"] >= 10 and ax["cgc"]["distinct_callees"] >= 3
        ax["A2"] = cp is not None and gp is not None and gp >= cp  # X5 · r2 N13: CGC 정밀도 None 이면 A2 가 아니라 A3 실패(측정 불가)로 다룸
        # gstack v3 P2-1 시험에서 드러남: Gortex 출력이 전부 실패면 gp 가 None 이라 비교가 TypeError 로 죽었음(그 칸은 judgment_incomplete 로 따로 알림)
        ax["cgc_precision_is_none"] = cp is None
        ax["norm_fail_ratio_le_5pct"] = metrics["cgc" + J]["norm_fail_ratio"] is not None and metrics["cgc" + J]["norm_fail_ratio"] <= 0.05
        ax["gortex_precision"] = gp
        ax["gortex_calls_only_precision"] = metrics.get("gortex-typecheck~calls_only" + J, {}).get("precision")
        metrics["axisA"] = ax
    if "codegraph" + J in found:
        # X2: CodeGraph 판정 칸 미탐 정적 정답 엣지 중 각 도구가 찾은 수(Gortex 4/4 · CGC x/4)
        fns = {x["fn"] for x in data["codegraph"][1] if x["q"] == "callers"}
        truth = {(k, fn) for fn in fns for k in answers["A"].answer_callers(fn, True)}
        missed = truth - found["codegraph" + J]
        cm = {"count": len(missed), "distinct_callees": len({f for _, f in missed}), "edges": sorted(missed)}
        for t in ("gortex-typecheck", "cgc"):
            if t + J in found:
                cm["found_by_" + t] = len(missed & found[t + J])
                cm["found_by_" + t + "_edges"] = sorted(missed & found[t + J])
        metrics["codegraph_missed"] = cm
    # gstack v3 P2-1: 판정 칸에 질의 실패가 있으면 그 칸은 「미완료」(측정 쓸 수 없음). 없으면 키 자체를 안 씀(커밋 산출 바이트 유지).
    jinc = {k: v for k, v in query_fail.items() if k.endswith("|callers") and v}
    if jinc:
        metrics["judgment_incomplete"] = {k + "|A|tests": {"query_fail": len(v), "fns": dict(sorted(v.items()))} for k, v in jinc.items()}
    json.dump(metrics, open(os.path.join(out, "metrics.json"), "w"), indent=1, ensure_ascii=False)
    with open(os.path.join(out, "categories.jsonl"), "w") as f:
        for c in cats_out:
            f.write(json.dumps(c, ensure_ascii=False) + "\n")
    print("ok", len(metrics), "cells")
    if jinc:
        print("판정 칸 미완료(query_fail > 0):", {k: len(v) for k, v in jinc.items()})
        sys.exit(3)


if __name__ == "__main__":
    main()
