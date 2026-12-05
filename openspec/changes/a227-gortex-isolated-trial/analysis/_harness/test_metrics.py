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

    def run_main(self, cgc_rows):
        # 판정 칸(호출자 A · 시험 포함): Gortex 는 G(TP) 하나, CGC 는 주어진 행
        base = tempfile.mkdtemp(dir=self.tmp.name)
        root, out = os.path.join(base, "R"), os.path.join(base, "out")
        for c in "AB":
            write(os.path.join(root, c))
        resp = json.dumps({"nodes": [{"id": "g", "name": "G", "file_path": "a.go"}],
                           "edges": [{"from": "g", "to": "t", "file_path": "a.go", "line": 33, "kind": "calls", "origin": "x"}]})
        gp, cp = os.path.join(base, "g.jsonl"), os.path.join(base, "c.jsonl")
        open(gp, "w").write(json.dumps({"fn": P + ".T.M", "q": "callers", "id": "t", "resp": resp}) + "\n")
        open(cp, "w").write(json.dumps({"fn": P + ".T.M", "q": "callers", "rows": cgc_rows}) + "\n")
        argv, so = sys.argv, sys.stdout
        sys.argv = ["metrics.py", root, out, "gortex-typecheck=" + gp, "cgc=" + cp]
        try:
            with open(os.devnull, "w") as dn:
                sys.stdout = dn
                metrics.main()
        finally:
            sys.argv, sys.stdout = argv, so
        return json.load(open(os.path.join(out, "metrics.json")))["axisA"]

    def test_v4_axisA_cgc_precision_none_is_not_a2(self):
        # X5 · r2 N13: CGC 출력 0(TP + FP = 0) → 정밀도 None → A2 False · cgc_precision_is_none True(A3 경로, 측정 불가)
        ax = self.run_main([])
        self.assertEqual((ax["A2"], ax["cgc_precision_is_none"], ax["gortex_precision"], ax["cgc"]["precision"]), (False, True, 1.0, None))
        # 대조: CGC 가 FP 하나만 내면(a.go:15 = T.M 자신, 정답 호출자 아님) 정밀도 0.0(None 아님) → A2 True
        ax = self.run_main([["Function", "M", metrics.CGC_PREFIX + "a.go", 10, 15, "CALLS", 1, 1.0, "EXTRACTED"]])
        self.assertEqual((ax["A2"], ax["cgc_precision_is_none"], ax["cgc"]["precision"]), (True, False, 0.0))


if __name__ == "__main__":
    unittest.main()
