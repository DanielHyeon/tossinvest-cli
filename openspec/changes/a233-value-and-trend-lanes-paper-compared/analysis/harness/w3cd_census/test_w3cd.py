# a233 W3c-D 실행기 시험 — 실호출 0(가짜 전송 · 임시 폴더). 픽스처 문장은 전부 합성.
# 실행: python3 -I -B -m unittest discover -s <이 폴더> -p 'test_w3cd.py'
#   test_go_* 는 도구 사본을 메모리 상한 안에서 컴파일해 돌림(몇 분 걸림, 호스트 status/HEAD 불변 단언은 실행기가 함).
import json, os, shutil, subprocess, sys, tempfile, unicodedata, unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # 하네스 폴더에 __pycache__ 를 남기지 않음
sys.path.insert(0, HERE)
import w3cd  # noqa: E402

SCRIPT = os.path.join(HERE, "w3cd.py")


def fake_classify(ops, pers, audits):
    """Go 판정기 대역(규칙 시험용) — 「한정의견:」 이면 비적정, 나머지 통과. 회사 판정은 당기 null 이 있으면 확인 불가."""
    cur = lambda p: "(당기)" in unicodedata.normalize("NFKC", p)
    v = [["nonclean", "한정", ""] if "한정의견:" in o else ["pass", "", ""] for o in ops]
    vs = []
    for a in audits:
        cr = [r.get("opinion") for r in a["rows"] if cur(r["period"])]
        vs.append({"outcome": "unconfirmed", "unconfirmed": "audit_opinion_absent"} if None in cr else {"outcome": "pass"})
    return v, [cur(p) for p in pers], vs


def line(corp, stock, rows, result="ok", fid=None):
    l = {"corp": corp, "stock": stock, "year": 2025, "result": result, "fetched_at": "2026-12-10T06:00:00+09:00"}
    if result == "ok":
        l["audit"] = {"filing_id": fid or "2026031" + corp[1:] + "0", "settlement_date": "2025-12-31",
                      "rows": [{"period": p, "auditor": "합성회계법인", "opinion": o, "special": "", "emphasis": "", "key_audit": ""} for p, o in rows]}
    return l


class SwitchTest(unittest.TestCase):
    def test_live_needs_both(self):
        self.assertFalse(w3cd.live_on(True, {}))
        self.assertFalse(w3cd.live_on(False, {"W3CD_LIVE": "1"}))
        self.assertFalse(w3cd.live_on(True, {"W3CD_LIVE": "0"}))
        self.assertTrue(w3cd.live_on(True, {"W3CD_LIVE": "1"}))

    def test_go_env(self):
        e = w3cd.go_env({"W3CD_LIVE": "1", "W3CD_LIVE_ARG": "--live", "GODEBUG": "x=1"}, False)
        self.assertNotIn("W3CD_LIVE_ARG", e)  # 바깥에서 넣은 인자 표지는 가짜 모드에서 지움
        self.assertEqual(e["GODEBUG"], "x=1")
        e = w3cd.go_env({"W3CD_LIVE": "1", "GODEBUG": "x=1"}, True)
        self.assertEqual((e["W3CD_LIVE_ARG"], e["GODEBUG"]), ("--live", "x=1,tlsrsakex=1"))

    def test_max_calls_rejected_before_go(self):
        for bad in ["0", "2001"]:
            p = subprocess.run([sys.executable, "-I", SCRIPT, "collect", "full", "--max-calls", bad, "--store", "/nonexistent-w3cd"],
                               capture_output=True, text=True)
            self.assertNotEqual(p.returncode, 0)
            self.assertIn("1..2000", p.stderr)


class CensusRulesTest(unittest.TestCase):
    def test_items_and_no_identifiers(self):
        recs = {
            "91000001": line("91000001", "910001", [("제10기\n(당기)", "적정의견"), ("제10기\n (당기)", None), ("제9기\n(전기)", "적정의견")]),
            "91000002": line("91000002", "910002", [("제20기(당기)", "(별도)한정의견: 해당사항 없음"),
                                                     ("제20기(당기)", "적정의견. 합성상사나 및 종속기업, 종목 910003 참조")]),
            "91000006": line("91000006", "910006", [("제60기(당기)", "적정의견. 합성상사나 와 거래 있음")]),  # 다른 회사 이름
            "91000003": line("91000003", "910003", [("제30기(당기)", "적정의견. 한정의견을 표명하지 않\n을 수 없었습니다"),
                                                     ("제30기(당기)", "적정의견. 한정 강조사항: 해당없음")]),
            "91000004": line("91000004", "910004", [], result="no_report"),
            "91000005": {**line("91000005", "910005", [], result="error"), "reason": "a233: opendart x: transport"},
        }
        text, sources = w3cd.census(recs, {"91000002": "합성상사나"}, fake_classify, "HEAD (test)", "~/store")
        for ident in ["91000001", "910001", "910003", "합성상사나"] + [r["audit"]["filing_id"] for r in recs.values() if r.get("audit")]:
            self.assertNotIn(ident, text)
        self.assertIn("‹회사명›", text)
        self.assertIn("‹식별자›", text)
        self.assertIn("결과(회사마다 정본 줄 — 마지막 비오류 줄): error 1 · no_report 1 · ok 4", text)
        self.assertIn("당기 2 · 일부만 의견 있음", text)  # 당기 행 둘 중 하나 null
        self.assertIn('"제N기\\n (당기)"', text)          # 기간 표기에 줄바꿈 · 공백
        sec = lambda h: text.split(h, 1)[1].split("\n## ", 1)[0]
        self.assertIn("고유 1 · 행 1", sec("## 3) "))     # 낱말 중간 줄바꿈 1
        self.assertIn("용어 꼴: 고유 1", sec("## 7) "))
        self.assertIn("그 밖 꼴: 고유 1", sec("## 7) "))
        self.assertIn("고유 1 · 행 1", sec("## 8) "))     # 「한정의견: 해당사항 없음」 류
        self.assertIn("구분자 2 자리: 열셋 2", sec("## 6) "))
        self.assertIn("고유 0 · 행 0", sec("## 4) "))     # 0 은 0 으로 적음
        # 대조표(저장소 밖)에는 접수번호가 있어야 출처를 찾음
        self.assertTrue(any(s["filings"] for s in sources if s["kind"] == "opinion"))

    def test_resume_canonical_line(self):
        d = tempfile.mkdtemp(prefix=f"w3cd-t-{os.getpid()}-")
        try:
            with open(os.path.join(d, "audit-2025.jsonl"), "w", encoding="utf-8") as f:
                f.write(json.dumps({"corp": "91000009", "result": "error", "reason": "a"}) + "\n")
                f.write(json.dumps(line("91000009", "910009", [("제1기(당기)", "적정의견")])) + "\n")
                f.write(json.dumps({"corp": "91000009", "result": "error", "reason": "b"}) + "\n")
                f.write('{"corp": "910000')  # 쓰다 끊긴 끝 줄
            recs, bad = w3cd.load_records(d)
            self.assertEqual((recs["91000009"]["result"], bad), ("ok", 1))
        finally:
            shutil.rmtree(d)


class GoEndToEndTest(unittest.TestCase):
    """도구 사본을 실제로 컴파일함 — 수집기 자체 시험 + 가짜 전송 list → pilot → full → full → census(다른 cwd 에서)."""

    def run_cli(self, *args):
        p = subprocess.run([sys.executable, "-I", SCRIPT, *args], capture_output=True, text=True, cwd="/")
        self.assertEqual(p.returncode, 0, p.stdout[-3000:] + p.stderr[-3000:])
        return p.stdout

    def test_go_selftest(self):
        out = self.run_cli("selftest")
        self.assertIn("PASS", out)
        self.assertNotIn("--- FAIL", out)

    def test_go_fake_pipeline(self):
        d = tempfile.mkdtemp(prefix=f"w3cd-e2e-{os.getpid()}-")
        try:
            store, out = os.path.join(d, "store"), os.path.join(d, "census.txt")
            env_live = os.environ.get("W3CD_LIVE")
            os.environ["W3CD_LIVE"] = "1"  # 환경변수만 있고 --live 가 없으면 가짜 전송이어야 함
            try:
                o = self.run_cli("collect", "list", "--store", store)
            finally:
                os.environ.pop("W3CD_LIVE") if env_live is None else os.environ.__setitem__("W3CD_LIVE", env_live)
            self.assertIn("가짜 전송으로 돎", o)
            self.assertIn("mode=fake", o)
            self.assertIn("상장사(종목코드 있는 회사) 7", o)
            self.assertEqual(oct(os.stat(store).st_mode & 0o777), "0o700")
            self.assertIn("회사로는 최대 2 곳", self.run_cli("collect", "pilot", "--pilot-n", "2", "--max-calls", "5", "--store", store))
            self.assertIn("회사 5 · 호출 5", self.run_cli("collect", "full", "--max-calls", "20", "--store", store))
            o = self.run_cli("collect", "full", "--max-calls", "20", "--store", store)
            self.assertIn("남음 1", o)  # 오류 줄(합성 결산일 불일치)만 다시 부름
            self.run_cli("census", "--store", store, "--out", out)
            with open(out, encoding="utf-8") as f:
                text = f.read()
            for ident in ["9000000", "900001", "20260390", "합성상사"]:
                self.assertNotIn(ident, text)
            self.assertIn("비적정[한정]", text)
            self.assertTrue(os.path.exists(os.path.join(store, "census-sources.jsonl")))
        finally:
            shutil.rmtree(d)


if __name__ == "__main__":
    unittest.main()
