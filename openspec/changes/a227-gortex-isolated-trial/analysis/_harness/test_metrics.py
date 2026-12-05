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


if __name__ == "__main__":
    unittest.main()
