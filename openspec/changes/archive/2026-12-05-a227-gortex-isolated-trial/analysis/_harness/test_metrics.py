"""a227 metrics.py 자기 시험(표준 라이브러리 unittest). 실행: python3 -I -m unittest discover -s <_harness> -p 'test_metrics.py'
작은 정답 · 도구 출력으로 plan.md 분류 순서(TP → 동적 → 참조 → 시험 제외 → FP)와 제외 범주(구성 밖 · 하네스 · 실패 패키지 · 정규화 실패)를 고정."""
import json, os, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import metrics  # noqa: E402

P = "m/p"
FUNCS = [  # 파일 a.go: F(10-20) · G(30-40) · H(50-60) · R(70-80), b_test.go: T(1-9), c.go: X(1-5)
    {"key": P + ".T.M", "file": "a.go", "start": 10, "end": 20, "test": False},
    {"key": P + ".G", "file": "a.go", "start": 30, "end": 40, "test": False},
    {"key": P + ".H", "file": "a.go", "start": 50, "end": 60, "test": False},
    {"key": P + ".R", "file": "a.go", "start": 70, "end": 80, "test": False},
    {"key": P + ".Tst", "file": "b_test.go", "start": 1, "end": 9, "test": True},
    {"key": P + ".X", "file": "c.go", "start": 1, "end": 5, "test": False},
]
EDGES = [
    {"kind": "static", "caller": P + ".G", "callee": P + ".T.M", "file": "a.go", "line": 31, "test": False},
    {"kind": "static", "caller": P + ".Tst", "callee": P + ".T.M", "file": "b_test.go", "line": 2, "test": True},
    {"kind": "static", "caller": P + ".X", "callee": P + ".T.M", "file": "c.go", "line": 2, "test": False},  # 도구가 놓칠 FN
    {"kind": "dynamic", "caller": P + ".H", "callee": P + ".I.M", "iface": P + ".I", "file": "a.go", "line": 51, "test": False},
    {"kind": "ref", "caller": P + ".R", "callee": P + ".T.M", "file": "a.go", "line": 71, "test": False},
]


def write(d, failed=()):
    os.makedirs(d)
    with open(os.path.join(d, "funcs.jsonl"), "w") as f:
        f.write("\n".join(json.dumps(x) for x in FUNCS) + "\n")
    with open(os.path.join(d, "edges.jsonl"), "w") as f:
        f.write("\n".join(json.dumps(x) for x in EDGES) + "\n")
    with open(os.path.join(d, "impls.jsonl"), "w") as f:
        f.write(json.dumps({"iface": P + ".I", "type": P + ".T", "file": "a.go", "line": 1}) + "\n")
    json.dump({"out_of_config": ["tag.go"], "failed_files": list(failed)}, open(os.path.join(d, "packages.json"), "w"))


def item(file, line, name=None):
    return {"file": file, "line": line, "name": name, "kind": "calls", "origin": "x"}


class TestA227Metrics(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        write(os.path.join(self.tmp.name, "A"))
        self.ans = metrics.Answers(os.path.join(self.tmp.name, "A"))
        self.items = [item("a.go", 33), item("a.go", 33), item("b_test.go", 3), item("a.go", 55), item("a.go", 75),
                      item("tag.go", 1), item(metrics.HARNESS_DIR + "z.go", 1), item("q.go", 1, "Nope"), item("a.go", 90, "G"),
                      item("a.go", 45)]
        metrics.PARSERS[("fake", "callers")] = lambda row: (row["items"], False)

    def tearDown(self):
        self.tmp.cleanup()

    def run_cell(self, tests, items=None):
        rows = {P + ".T.M": {"items": self.items if items is None else items}}
        return metrics.cell(self.ans, rows, "fake", "callers", tests)

    def test_classification_order_and_exclusions(self):
        m, per_fn, cats, found = self.run_cell(True)
        # 정답 3(G · Tst · X). G(줄 33, 중복 1 개로 셈) · Tst = TP, 줄 90 은 이름 G 로 정규화돼 같은 G.
        self.assertEqual((m["truth_edges"], m["tp"], m["fn"]), (3, 2, 1))
        ex = m["excluded_from_precision"]
        self.assertEqual((ex["dynamic"], ex["ref"], ex["outside"], ex["harness"], ex["norm_fail"]), (1, 1, 1, 1, 2))
        # q.go(정답에 없는 파일) · 줄 45(범위 밖 · 이름 없음) 둘 다 정규화 실패(FP 아님), FP 는 0
        self.assertEqual(m["fp"], 0)
        self.assertEqual(found, {(P + ".G", P + ".T.M"), (P + ".Tst", P + ".T.M")})

    def test_unexplained_output_is_fp(self):
        m, *_ = self.run_cell(True, [item("a.go", 33), item("c.go", 3)])  # X 는 정답에 있으니 TP — FP 를 만들려면 정답 밖 함수
        self.assertEqual((m["tp"], m["fp"]), (2, 0))
        EDGES_NOX = [e for e in EDGES if e["caller"] != P + ".X"]
        d = os.path.join(self.tmp.name, "B")
        os.makedirs(d)
        for n in ("funcs.jsonl", "impls.jsonl", "packages.json"):
            open(os.path.join(d, n), "w").write(open(os.path.join(self.tmp.name, "A", n)).read())
        open(os.path.join(d, "edges.jsonl"), "w").write("\n".join(json.dumps(x) for x in EDGES_NOX) + "\n")
        m, *_ = metrics.cell(metrics.Answers(d), {P + ".T.M": {"items": [item("c.go", 3)]}}, "fake", "callers", True)
        self.assertEqual((m["tp"], m["fp"], m["precision"]), (0, 1, 0.0))

    def test_test_excluded_cell(self):
        m, *_ = self.run_cell(False)
        self.assertEqual((m["truth_edges"], m["tp"]), (2, 1))  # Tst 엣지는 정답에서 빠지고, 출력에서도 빠짐
        self.assertEqual(m["excluded_from_precision"]["test_excluded"], 1)

    def test_failed_package_file_is_excluded(self):
        d = os.path.join(self.tmp.name, "F")
        write(d, failed=["a.go"])
        m, *_ = metrics.cell(metrics.Answers(d), {P + ".T.M": {"items": [item("a.go", 33)]}}, "fake", "callers", True)
        self.assertEqual((m["tp"], m["excluded_from_precision"]["failed_pkg"]), (0, 1))

    def test_first_json_ignores_trailing_note(self):
        self.assertEqual(metrics.first_json('{"a": 1}\n\n(Session note: ignore me {"b":2})'), {"a": 1})
        self.assertIsNone(metrics.first_json("not json"))

    def test_gortex_parser_keeps_only_edges_into_target(self):
        resp = json.dumps({"nodes": [{"id": "a.go::G", "name": "G", "file_path": "a.go"}],
                           "edges": [{"from": "a.go::G", "to": "id", "file_path": "a.go", "line": 33, "kind": "calls", "origin": "lsp_resolved"},
                                     {"from": "a.go::G", "to": "other", "file_path": "a.go", "line": 34, "kind": "calls"}]}) + " trailing"
        items, trunc = metrics.parse_gortex_callers({"id": "id", "resp": resp})
        self.assertEqual([(i["file"], i["line"], i["name"]) for i in items], [("a.go", 33, "G")])

    # ── v4(CGC 기준선) 하네스 보강: X5 · X6 · X3 ──
    def test_v4_absolute_path_outside_snapshot_is_norm_fail(self):
        # X5 · r2 N9: 접두사 떼기 실패(사본 밖 절대경로)는 구성 밖으로 새지 않고 norm_fail, strip_fail 로 부분 집계
        it = metrics.parse_cgc({"q": "callers", "rows": [["Function", "G", "/elsewhere/a.go", 30, 33, "CALLS", 1, 1.0, "EXTRACTED"],
                                                         ["Function", "Z", "/elsewhere/z.py", 1, 2, "CALLS", 1, 1.0, "EXTRACTED"]]})[0]
        self.assertEqual([i["file"] for i in it], ["/elsewhere/a.go", "/elsewhere/z.py"])
        m, *_ = self.run_cell(True, [item("a.go", 33)] + it)
        self.assertEqual((m["tp"], m["fp"], m["excluded_from_precision"]["norm_fail"], m["strip_fail"], m["excluded_from_precision"]["outside"]),
                         (1, 0, 2, 2, 0))
        self.assertAlmostEqual(m["norm_fail_ratio"], 2 / 3)

    def test_v4_no_answer_range_is_excluded_and_has_sensitivity(self):
        d = os.path.join(self.tmp.name, "N")
        write(d)
        ans = metrics.Answers(d, base_go=["a.go", "b_test.go", "c.go", "tag.go", "nofunc.go"])
        self.assertEqual(ans.no_answer_range, {"nofunc.go"})
        m, *_ = metrics.cell(ans, {P + ".T.M": {"items": [item("a.go", 33), item("nofunc.go", 3), item("c.go", 9, "Nope")]}}, "fake", "callers", True)
        self.assertEqual((m["tp"], m["fp"], m["excluded_from_precision"]["no_answer_range"], m["excluded_from_precision"]["norm_fail"]), (1, 0, 1, 1))
        self.assertEqual((m["precision"], m["precision_not_in_package_as_fp"], m["precision_normfail_as_fp"]), (1.0, 0.5, 0.5))
        # base_go 를 안 주면 종전(v3)대로 정규화 실패
        m, *_ = self.run_cell(True, [item("nofunc.go", 3)])
        self.assertEqual((m["excluded_from_precision"]["no_answer_range"], m["excluded_from_precision"]["norm_fail"]), (0, 1))

    def test_v4_non_go_caller_is_fp_only_for_cgc(self):
        rows = {P + ".T.M": {"q": "callers", "rows": [["Function", "G", metrics.CGC_PREFIX + "a.go", 30, 33, "CALLS", 1, 1.0, "EXTRACTED"],
                                                      ["Function", "py", metrics.CGC_PREFIX + "x.py", 1, 5, "CALLS", 9, 0.3, "AMBIGUOUS"]]}}
        m, *_ = metrics.cell(self.ans, rows, "cgc", "callers", True)
        self.assertEqual((m["tp"], m["fp"], m["non_go_fp"], m["excluded_from_precision"]["outside"]), (1, 1, 1, 0))
        m, *_ = self.run_cell(True, [item("a.go", 33), item("x.py", 5)])
        self.assertEqual((m["fp"], m["excluded_from_precision"]["outside"]), (0, 1))

    def test_v4_cgc_call_line_fallback(self):
        # X5 · r2 N11: r.line_number > 0 → Function 호출자의 정의 줄 → 이름; File 호출자는 줄 0 이면 이름만
        rows = [["Function", "G", metrics.CGC_PREFIX + "a.go", 30, 0, "CALLS", 1, 1.0, "EXTRACTED"],
                ["File", "a.go", metrics.CGC_PREFIX + "a.go", None, 0, "HEURISTIC_CALLS", 8, 0.4, "AMBIGUOUS"],
                ["Variable", "v", metrics.CGC_PREFIX + "a.go", 52, 75, "CALLS", 2, 1.0, "EXTRACTED"]]
        items, _ = metrics.parse_cgc({"q": "callers", "rows": rows})
        self.assertEqual([(i["file"], i["line"], i["name"]) for i in items], [("a.go", 30, "G"), ("a.go", None, "a.go"), ("a.go", 75, "v")])
        m, *_ = metrics.cell(self.ans, {P + ".T.M": {"q": "callers", "rows": rows}}, "cgc", "callers", True)
        # 줄 30 → G(TP), 이름 a.go 는 실패(norm_fail), 줄 75 → R(참조)
        self.assertEqual((m["tp"], m["excluded_from_precision"]["norm_fail"], m["excluded_from_precision"]["ref"]), (1, 1, 1))
        callee, _ = metrics.parse_cgc({"q": "callees", "rows": [["Function", "X", metrics.CGC_PREFIX + "c.go", 1, 7, "CALLS", 1, 1.0, "EXTRACTED"]]})
        self.assertEqual(callee[0]["line"], 1)  # 피호출자는 정의 줄로

    def test_v4_sensitivity_filter(self):
        rows = {P + ".T.M": {"q": "callers", "rows": [["Function", "G", metrics.CGC_PREFIX + "a.go", 30, 33, "CALLS", 1, 1.0, "EXTRACTED"],
                                                      ["Function", "X", metrics.CGC_PREFIX + "c.go", 1, 2, "HEURISTIC_CALLS", 8, 0.4, "AMBIGUOUS"],
                                                      ["Function", "H", metrics.CGC_PREFIX + "a.go", 50, 52, "CALLS", 3, 0.8, "INFERRED"]]}}
        keep = dict(metrics.SENS["cgc"])
        tp = lambda k: metrics.cell(self.ans, rows, "cgc", "callers", True, keep=k)[0]["tp"]
        self.assertEqual((tp(None), tp(keep["calls_only"]), tp(keep["extracted_only"])), (2, 1, 1))

    def test_v4_answer_deflines_set_definition(self):
        # X3(r2 N3): var 블록 init 의사 행은 빼고 func init 은 남기며, (file, start) 중복은 하나로
        d = os.path.join(self.tmp.name, "D")
        os.makedirs(d)
        snap = os.path.join(self.tmp.name, "snap")
        os.makedirs(snap)
        open(os.path.join(snap, "i.go"), "w").write("package p\nvar x = f()\nfunc init() {}\nfunc f() int { return 1 }\n")
        rows = [{"key": P + ".init", "file": "i.go", "start": 2, "end": 2, "test": False, "init": True},
                {"key": P + ".init", "file": "i.go", "start": 3, "end": 3, "test": False, "init": True},
                {"key": P + ".f", "file": "i.go", "start": 4, "end": 4, "test": False},
                {"key": P + ".f", "file": "i.go", "start": 4, "end": 4, "test": False}]
        open(os.path.join(d, "funcs.jsonl"), "w").write("\n".join(json.dumps(r) for r in rows) + "\n")
        open(os.path.join(d, "edges.jsonl"), "w").write("")
        open(os.path.join(d, "impls.jsonl"), "w").write("")
        json.dump({"out_of_config": []}, open(os.path.join(d, "packages.json"), "w"))
        self.assertEqual(metrics.answer_deflines(metrics.Answers(d), snap, ["i.go"]), {"i.go": {3, 4}})

    # ── v4 구현 리뷰 r1 P3-6: 변이 M3 · M5 가 살아남은 두 경로 ──
    def test_v4_controls_skip_self_recursion(self):
        # 자기 재귀(A → A)가 사전순으로 먼저 와도 배관 단언 대조로 고르지 않고 다음 호출 자리(B → A)를 고름
        d = os.path.join(self.tmp.name, "C")
        os.makedirs(d)
        funcs = [{"key": P + ".A", "pkg": P + " [" + P + ".test]", "file": "a.go", "start": 1, "end": 9, "test": False},
                 {"key": P + ".B", "pkg": P, "file": "a.go", "start": 10, "end": 19, "test": False}]
        edges = [{"kind": "static", "caller": P + ".A", "callee": P + ".A", "file": "a.go", "line": 2, "test": False},
                 {"kind": "static", "caller": P + ".B", "callee": P + ".A", "file": "a.go", "line": 12, "test": False}]
        open(os.path.join(d, "funcs.jsonl"), "w").write("\n".join(json.dumps(r) for r in funcs) + "\n")
        open(os.path.join(d, "edges.jsonl"), "w").write("\n".join(json.dumps(r) for r in edges) + "\n")
        open(os.path.join(d, "impls.jsonl"), "w").write("")
        json.dump({"out_of_config": []}, open(os.path.join(d, "packages.json"), "w"))
        sample, out = os.path.join(self.tmp.name, "s.json"), os.path.join(self.tmp.name, "c.json")
        json.dump({"rows": [{"key": P + ".A"}]}, open(sample, "w"))
        with open(os.devnull, "w") as dn:
            so, sys.stdout = sys.stdout, dn
            try:
                metrics.controls([d, sample, out])
            finally:
                sys.stdout = so
        got = json.load(open(out))
        self.assertEqual((got["same_pkg_direct"]["caller"], got["same_pkg_direct"]["call_line"]), (P + ".B", 12))
        self.assertNotIn("test_file", got)

    def run_main_full(self, cgc_rows, gortex_callers=(("a.go", 33, "G"),), fn=P + ".T.M", write_answers=write, codegraph_items=None,
                      gortex_rows=None, cgc_by_fn=None):
        # metrics.py main 을 작은 정답으로 돌리고 metrics.json 전체를 돌려줌. 기본: 판정 칸 Gortex 는 G(TP) 하나, CGC 는 주어진 행.
        base = tempfile.mkdtemp(dir=self.tmp.name)
        root, out = os.path.join(base, "R"), os.path.join(base, "out")
        for c in "AB":
            write_answers(os.path.join(root, c))
        if gortex_rows is None:
            gortex_rows = {fn: gortex_callers}
        if cgc_by_fn is None:
            cgc_by_fn = {fn: cgc_rows}
        gp, cp = os.path.join(base, "g.jsonl"), os.path.join(base, "c.jsonl")
        with open(gp, "w") as f:
            for k, callers in gortex_rows.items():
                nodes = [{"id": "n%d" % i, "name": nm, "file_path": fl} for i, (fl, ln, nm) in enumerate(callers)]
                edges = [{"from": "n%d" % i, "to": "t", "file_path": fl, "line": ln, "kind": "calls", "origin": "x"} for i, (fl, ln, nm) in enumerate(callers)]
                f.write(json.dumps({"fn": k, "q": "callers", "id": "t", "resp": json.dumps({"nodes": nodes, "edges": edges})}) + "\n")
        with open(cp, "w") as f:
            for k, rows in cgc_by_fn.items():
                f.write(json.dumps({"fn": k, "q": "callers", "pick": "ok", "rows": rows}) + "\n")
        args = ["metrics.py", root, out, "gortex-typecheck=" + gp, "cgc=" + cp]
        if codegraph_items is not None:
            dp = os.path.join(base, "d.jsonl")
            open(dp, "w").write(json.dumps({"fn": fn, "q": "callers", "items": codegraph_items}) + "\n")
            args.append("codegraph=" + dp)
        argv, so = sys.argv, sys.stdout
        sys.argv = args
        try:
            with open(os.devnull, "w") as dn:
                sys.stdout = dn
                metrics.main()
        finally:
            sys.argv, sys.stdout = argv, so
        return json.load(open(os.path.join(out, "metrics.json")))

    def run_main(self, cgc_rows):
        return self.run_main_full(cgc_rows)["axisA"]

    def test_v4_axisA_cgc_precision_none_is_not_a2(self):
        # X5 · r2 N13: CGC 출력 0(TP + FP = 0) → 정밀도 None → A2 False · cgc_precision_is_none True(A3 경로, 측정 불가)
        ax = self.run_main([])
        self.assertEqual((ax["A2"], ax["cgc_precision_is_none"], ax["gortex_precision"], ax["cgc"]["precision"]), (False, True, 1.0, None))
        # 대조: CGC 가 FP 하나만 내면(a.go:15 = T.M 자신, 정답 호출자 아님) 정밀도 0.0(None 아님) → A2 True
        ax = self.run_main([["Function", "M", metrics.CGC_PREFIX + "a.go", 10, 15, "CALLS", 1, 1.0, "EXTRACTED"]])
        self.assertEqual((ax["A2"], ax["cgc_precision_is_none"], ax["cgc"]["precision"]), (True, False, 0.0))

    # ── gstack v4 P2-2: 판정을 정하는 갈래(A1 문턱 · norm_fail 5 % · W2.2 완료 대조 · CodeGraph 미탐) ──
    def a1_case(self, per_callee):
        # 피호출 Cj 마다 per_callee[j] 명의 호출자 Gi(g.go)를 둠. Gortex 는 전부 찾고 CGC 는 0 → Gortex 만 찾은 엣지 = 합, 피호출 = 0 아닌 수
        funcs, edges, gortex = [], [], {}
        gi = 0
        for j, n in enumerate(per_callee):
            ck = P + ".C%d" % j
            funcs.append({"key": ck, "pkg": P, "file": "c.go", "start": 10 * j + 1, "end": 10 * j + 5, "test": False})
            gortex[ck] = []
            for _ in range(n):
                gk = P + ".G%d" % gi
                funcs.append({"key": gk, "pkg": P, "file": "g.go", "start": 10 * gi + 100, "end": 10 * gi + 105, "test": False})
                edges.append({"kind": "static", "caller": gk, "callee": ck, "file": "g.go", "line": 10 * gi + 101, "test": False})
                gortex[ck].append(("g.go", 10 * gi + 101, "G%d" % gi))
                gi += 1

        def wa(d):
            os.makedirs(d)
            open(os.path.join(d, "funcs.jsonl"), "w").write("\n".join(json.dumps(x) for x in funcs) + "\n")
            open(os.path.join(d, "edges.jsonl"), "w").write("\n".join(json.dumps(x) for x in edges) + "\n")
            open(os.path.join(d, "impls.jsonl"), "w").write("")
            json.dump({"out_of_config": []}, open(os.path.join(d, "packages.json"), "w"))
        m = self.run_main_full(None, write_answers=wa, gortex_rows=gortex, cgc_by_fn={k: [] for k in gortex})
        return m["axisA"]

    def test_v4_axisA_a1_thresholds_both_boundaries(self):
        # A1 = Gortex 만 찾은 엣지 ≥ 10 그리고 피호출 ≥ 3 — 두 문턱의 경계 양쪽
        ax = self.a1_case([4, 3, 3])
        self.assertEqual((ax["cgc"]["gortex_only_edges"], ax["cgc"]["distinct_callees"], ax["A1"]), (10, 3, True))
        ax = self.a1_case([3, 3, 3])
        self.assertEqual((ax["cgc"]["gortex_only_edges"], ax["cgc"]["distinct_callees"], ax["A1"]), (9, 3, False))
        ax = self.a1_case([5, 5])
        self.assertEqual((ax["cgc"]["gortex_only_edges"], ax["cgc"]["distinct_callees"], ax["A1"]), (10, 2, False))
        ax = self.a1_case([5, 4, 1, 1])
        self.assertEqual((ax["cgc"]["gortex_only_edges"], ax["cgc"]["distinct_callees"], ax["A1"]), (11, 4, True))

    def test_v4_norm_fail_ratio_5pct_boundary(self):
        # A3 일부: norm_fail / 원 항목 ≤ 0.05. 정확히 1/20 = 0.05 는 참, 1/19 는 거짓
        ok = ["Function", "G", metrics.CGC_PREFIX + "a.go", 30, 33, "CALLS", 1, 1.0, "EXTRACTED"]
        nf = ["Function", "Nope", metrics.CGC_PREFIX + "a.go", 45, 45, "CALLS", 1, 1.0, "EXTRACTED"]  # 함수 범위 밖 · 이름 없음 → norm_fail
        ax = self.run_main([ok] * 19 + [nf])
        self.assertEqual((ax["cgc"]["norm_fail_ratio"], ax["norm_fail_ratio_le_5pct"]), (0.05, True))
        ax = self.run_main([ok] * 18 + [nf])
        self.assertEqual((ax["cgc"]["norm_fail_ratio"], ax["norm_fail_ratio_le_5pct"]), (1 / 19, False))

    def test_v4_completion_missing_defline_is_incomplete(self):
        # X3 W2.2: 집합 대조 — 같음 · 정의 줄 하나 빠짐 · 파일 통째 없음. 판정 대상 파일은 표본 정의 파일 ∪ 호출 자리 파일
        d = os.path.join(self.tmp.name, "W")
        os.makedirs(d)
        snap = os.path.join(self.tmp.name, "wsnap")
        os.makedirs(snap)
        funcs = [{"key": P + ".F", "file": "d.go", "start": 3, "end": 4, "test": False},
                 {"key": P + ".D2", "file": "d.go", "start": 6, "end": 7, "test": False},
                 {"key": P + ".E1", "file": "e.go", "start": 2, "end": 5, "test": False},
                 {"key": P + ".E2", "file": "e.go", "start": 8, "end": 9, "test": False},
                 {"key": P + ".H1", "file": "h.go", "start": 1, "end": 2, "test": False}]
        edges = [{"kind": "static", "caller": P + ".E1", "callee": P + ".F", "file": "e.go", "line": 3, "test": False}]
        open(os.path.join(d, "funcs.jsonl"), "w").write("\n".join(json.dumps(x) for x in funcs) + "\n")
        open(os.path.join(d, "edges.jsonl"), "w").write("\n".join(json.dumps(x) for x in edges) + "\n")
        open(os.path.join(d, "impls.jsonl"), "w").write("")
        json.dump({"out_of_config": []}, open(os.path.join(d, "packages.json"), "w"))
        sample, stats, outp = (os.path.join(self.tmp.name, n) for n in ("ws.json", "wst.json", "wout.json"))
        json.dump({"rows": [{"key": P + ".F", "file": "d.go", "start": 3}]}, open(sample, "w"))
        pre = metrics.CGC_PREFIX
        json.dump({"counts": {}, "function_rows": [[pre + "d.go", 3], [pre + "d.go", 6], [pre + "e.go", 2]]}, open(stats, "w"))
        with open(os.devnull, "w") as dn:
            so, sys.stdout = sys.stdout, dn
            try:
                metrics.completion([d, snap, sample, stats, outp])
            finally:
                sys.stdout = so
        r = json.load(open(outp))
        j, a = r["judgment_files"], r["all_answer_files"]
        self.assertEqual((j["files"], j["equal"], j["mismatch"], j["whole_file_missing"]), (2, 1, 1, []))  # 호출 자리 e.go 가 대상에 들어옴
        self.assertEqual(j["mismatches"]["e.go"]["answer_only"], [8])  # 정의 줄 하나 빠짐 → 불일치(= 미완료 재료)
        self.assertEqual((a["files"], a["equal"], a["mismatch"], a["whole_file_missing"]), (3, 1, 2, ["h.go"]))

    def test_v4_codegraph_missed_counts_what_each_tool_found(self):
        # X2: CodeGraph 가 놓친 정적 정답 엣지 중 각 도구가 찾은 수. 정답 G · Tst · X 중 CodeGraph 는 G 만 → 놓친 2(Tst · X)
        cgc = [["Function", "X", metrics.CGC_PREFIX + "c.go", 1, 2, "CALLS", 1, 1.0, "EXTRACTED"]]
        cm = self.run_main_full(cgc, codegraph_items=[item("a.go", 31)])["codegraph_missed"]
        self.assertEqual((cm["count"], cm["distinct_callees"], cm["found_by_gortex-typecheck"], cm["found_by_cgc"]), (2, 1, 0, 1))
        self.assertEqual(cm["found_by_cgc_edges"], [[P + ".X", P + ".T.M"]])

    # ── gstack v3 P2-1 · P3-1 · P3-8: 질의 실패는 판정 칸 「미완료」 · 중복 정답 엣지는 집합 수를 안 바꿈 · 모르는 도구 이름은 거부 ──
    def run_raw(self, tools, extra=()):
        # tools: {도구 이름: [질의 행]}. 반환 (종료 코드 또는 None, metrics.json 또는 None, stdout)
        base = tempfile.mkdtemp(dir=self.tmp.name)
        root, out = os.path.join(base, "R"), os.path.join(base, "out")
        for c in "AB":
            write(os.path.join(root, c))
        args = ["metrics.py"] + list(extra) + [root, out]
        for name, rows in tools.items():
            p = os.path.join(base, name + ".jsonl")
            with open(p, "w") as f:
                f.write("".join(json.dumps(r) + "\n" for r in rows))
            args.append(name + "=" + p)
        import io
        argv, so, buf, code = sys.argv, sys.stdout, io.StringIO(), None
        sys.argv, sys.stdout = args, buf
        try:
            metrics.main()
        except SystemExit as e:
            code = e.code
        finally:
            sys.argv, sys.stdout = argv, so
        mp = os.path.join(out, "metrics.json")
        return code, (json.load(open(mp)) if os.path.exists(mp) else None), buf.getvalue()

    def gx(self, **kw):
        resp = json.dumps({"nodes": [{"id": "g", "name": "G", "file_path": "a.go"}],
                           "edges": [{"from": "g", "to": "t", "file_path": "a.go", "line": 33, "kind": "calls", "origin": "x"}]})
        return dict({"fn": P + ".T.M", "q": "callers", "id": "t", "resp": resp}, **kw)

    def cx(self, **kw):
        return dict({"fn": P + ".T.M", "q": "callers", "pick": "ok",
                     "rows": [["Function", "G", metrics.CGC_PREFIX + "a.go", 30, 33, "CALLS", 1, 1.0, "EXTRACTED"]]}, **kw)

    def test_v3_query_fail_zero_is_complete(self):
        code, m, out = self.run_raw({"gortex-typecheck": [self.gx()], "cgc": [self.cx()]})
        self.assertEqual(code, None)
        self.assertNotIn("judgment_incomplete", m)
        self.assertIn("query_fail gortex-typecheck callers 0 []", out)

    def test_v3_query_fail_each_reason_marks_judgment_incomplete(self):
        cases = [({"gortex-typecheck": [self.gx(is_error=True)], "cgc": [self.cx()]}, "gortex-typecheck", "error"),
                 ({"gortex-typecheck": [self.gx(error={"message": "a227: timeout"})], "cgc": [self.cx()]}, "gortex-typecheck", "error"),
                 ({"gortex-typecheck": [self.gx(resp="Session note: answer NOW")], "cgc": [self.cx()]}, "gortex-typecheck", "not_json"),
                 ({"gortex-typecheck": [self.gx()], "cgc": [self.cx(pick="ambiguous", rows=[])]}, "cgc", "pick"),
                 ({"gortex-typecheck": [self.gx()], "codegraph": [{"fn": P + ".T.M", "q": "callers", "items": [], "rc": 1}]}, "codegraph", "rc")]
        for tools, bad, why in cases:
            code, m, out = self.run_raw(tools)
            self.assertEqual(code, 3, (bad, why))
            self.assertEqual(m["judgment_incomplete"], {bad + "|callers|A|tests": {"query_fail": 1, "fns": {P + ".T.M": why}}}, (bad, why))
            self.assertIn("판정 칸 미완료", out)

    def test_v3_query_fail_missing_row_against_sample(self):
        sp = os.path.join(self.tmp.name, "sample.json")
        json.dump({"rows": [{"key": P + ".T.M"}, {"key": P + ".G"}]}, open(sp, "w"))
        code, m, _ = self.run_raw({"gortex-typecheck": [self.gx()], "cgc": [self.cx()]}, extra=["--sample", sp])
        self.assertEqual(code, 3)
        self.assertEqual(m["judgment_incomplete"]["cgc|callers|A|tests"], {"query_fail": 1, "fns": {P + ".G": "missing_row"}})
        # --sample 없이도 한 도구에만 빠진 행은 다른 도구 행과의 합집합으로 잡힘
        code, m, _ = self.run_raw({"gortex-typecheck": [self.gx(), self.gx(fn=P + ".G")], "cgc": [self.cx()]})
        self.assertEqual((code, m["judgment_incomplete"]["cgc|callers|A|tests"]["fns"]), (3, {P + ".G": "missing_row"}))

    def test_v3_unknown_tool_name_is_refused(self):
        code, m, _ = self.run_raw({"gortex": [self.gx()], "cgc": [self.cx()]})
        self.assertIn("알 수 없는 도구 이름", str(code))
        self.assertIsNone(m)

    def test_v3_duplicate_answer_edges_do_not_change_set_counts(self):
        # 재컴파일 시험 변형(q [p.test])을 다시 type-check 해 같은 정적 엣지가 두 번 나와도 정답 집합 · 칸 수치는 같아야 함
        d = os.path.join(self.tmp.name, "DUP")
        write(d)
        with open(os.path.join(d, "edges.jsonl"), "a") as f:
            f.write("\n".join(json.dumps(x) for x in EDGES if x["kind"] == "static") + "\n")
        dup = metrics.Answers(d)
        self.assertEqual(sum(1 for _ in open(os.path.join(d, "edges.jsonl"))), len(EDGES) + 3)
        self.assertEqual(dup.answer_callers(P + ".T.M", True), self.ans.answer_callers(P + ".T.M", True))
        self.assertEqual(dup.static_sites[P + ".T.M"], self.ans.static_sites[P + ".T.M"])
        rows = {P + ".T.M": {"items": self.items}}
        self.assertEqual(metrics.cell(dup, rows, "fake", "callers", True)[0], metrics.cell(self.ans, rows, "fake", "callers", True)[0])


if __name__ == "__main__":
    unittest.main()
