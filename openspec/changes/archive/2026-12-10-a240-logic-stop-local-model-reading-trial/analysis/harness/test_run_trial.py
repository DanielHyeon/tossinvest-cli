"""a240 시험 하네스 단위 시험 — 가짜 모델 서버 · 지어낸 글만 씀(실제 표본 · 실제 모델 접근 0).

실행: python3 -m unittest discover -s <이 폴더> -p 'test_*.py'
모든 글 · 회사명 · 번호는 지어낸 것임.
"""

from __future__ import annotations

import contextlib
import io
import json
import os
import shlex
import signal
import socket
import stat
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from unittest import mock

import run_trial as rt

MODEL = "fake-model:1b"
DIGEST = "0123456789ab" + "c" * 52
DESIGN = Path(__file__).resolve().parents[2] / "design.md"

EXPECTED_FORMAT = {
    "type": "object",
    "properties": {
        "verdict": {"type": "string", "enum": ["발동", "미발동", "모름"]},
        "evidence_quote": {"type": "string"},
        "reason": {"type": "string"},
    },
    "required": ["verdict", "evidence_quote", "reason"],
}

# 라벨 파일의 안 쓰는 칸에 심는 표식 — 두 결과 파일 어디에도 나오면 안 됨
CORP_MARK = "가짜회사표식큐큐"
FILING_MARK = "접수표식ZZ9911"


def ans(verdict, quote, reason="지어낸 이유 한 문장."):
    return json.dumps({"verdict": verdict, "evidence_quote": quote, "reason": reason}, ensure_ascii=False)


# ---------------------------------------------------------------- 가짜 서버


class FakeOllama:
    """가짜 ollama — 받은 요청을 모두 적고, 글마다 정해 둔 답을 돌려줌."""

    def __init__(self):
        self.lock = threading.Lock()
        self.requests: list[tuple[str, str, object]] = []
        self.models = [{"name": MODEL, "model": MODEL, "digest": DIGEST,
                        "details": {"quantization_level": "Q4_K_M", "parameter_size": "1B",
                                    "family": "fake", "format": "gguf"}}]
        self.answers: dict[str, dict] = {}
        self.unload: dict = {}  # 모델 내림(/api/generate) 응답 꼴 — {"delay": 초} 또는 {"drip": 간격}

    def record(self, method, path, body):
        with self.lock:
            self.requests.append((method, path, body))

    def paths(self, method=None, path=None):
        with self.lock:
            return [r for r in self.requests if (method is None or r[0] == method) and (path is None or r[1] == path)]

    def chat_spec(self, body):
        user = body["messages"][1]["content"]
        text = user[len("글:\n<<<\n"):-len("\n>>>")]
        return self.answers.get(text, {"content": ans("모름", "")})


class _Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def _send(self, status, payload):
        data = payload if isinstance(payload, bytes) else json.dumps(payload, ensure_ascii=False).encode()
        try:
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)
        except OSError:
            pass  # 시간 초과로 하네스가 먼저 끊은 경우

    def _drip(self, gap):
        """헤더 뒤 gap 초마다 한 바이트씩 끝없이 흘림 — 간격이 소켓 시한(읽기 한 번) 아래라 소켓 시한으로는 안 끊기는 꼴."""
        try:
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(10 ** 6))
            self.end_headers()
            end = time.monotonic() + 15  # 시험 실행이 멎지 않게 둔 상한 — 수리 전 코드는 이 끝에서야 풀림
            while time.monotonic() < end:
                self.wfile.write(b" ")
                time.sleep(gap)
        except OSError:
            pass  # 하네스가 시한에서 끊은 경우

    def do_GET(self):
        fake = self.server.fake
        fake.record("GET", self.path, None)
        if self.path == "/api/version":
            self._send(200, {"version": "0.0.0-fake"})
        elif self.path == "/api/tags":
            self._send(200, {"models": fake.models})
        elif self.path == "/api/ps":
            self._send(200, {"models": [{"name": MODEL, "model": MODEL, "size": 5000, "size_vram": 4000}]})
        else:
            self._send(404, {"error": "not found"})

    def do_POST(self):
        fake = self.server.fake
        body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")
        fake.record("POST", self.path, body)
        if self.path == "/api/generate":
            if "drip" in fake.unload:
                self._drip(fake.unload["drip"])
                return
            time.sleep(fake.unload.get("delay", 0))
            self._send(200, {"done": True})
            return
        if self.path != "/api/chat":
            self._send(404, {"error": "not found"})
            return
        spec = fake.chat_spec(body)
        time.sleep(spec.get("delay", 0))
        if spec.get("status", 200) != 200:
            self._send(spec["status"], {"error": "fake failure"})
            return
        msg = {"role": "assistant", "content": spec.get("content", "")}
        if "thinking" in spec:
            msg["thinking"] = spec["thinking"]
        if "drip" in spec:
            self._drip(spec["drip"])
            return
        payload = {"model": MODEL, "message": msg, "done": True, "done_reason": "stop",
                   "total_duration": 1_234_000, "eval_count": 17}
        self._send(200, payload)


class _Server(ThreadingHTTPServer):
    daemon_threads = True

    def handle_error(self, request, client_address):
        pass


class FakeServerCase(unittest.TestCase):
    def setUp(self):
        self.fake = FakeOllama()
        self.server = _Server(("127.0.0.1", 0), _Handler)
        self.server.fake = self.fake
        self.port = self.server.server_address[1]
        self.base = f"http://127.0.0.1:{self.port}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()
        self.tmp = tempfile.TemporaryDirectory()
        self.dir = Path(self.tmp.name)

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()
        self.tmp.cleanup()

    # 라벨 파일 한 줄 — 쓰지 않는 칸(corp · filing_id 등)도 같이 넣음
    def row(self, rid, label, emphasis, stratum="S9 시험층", ls1="미발동", kb=None, kp=None):
        return {
            "id": rid, "stratum": stratum, "emphasis": emphasis, "label": label, "ls1_on_opinion": ls1,
            "keyword_base": kb or rt.keyword_verdict(emphasis, rt.BASE_WORDS),
            "keyword_plus": kp or rt.keyword_verdict(emphasis, rt.PLUS_WORDS),
            "opinion": "적정(지어냄)", "corp": CORP_MARK, "row": 3, "filing_id": FILING_MARK,
            "fetched_at": "2026-01-01T00:00:00+09:00", "label_evidence_quote": "근거표식", "label_reason": "이유표식",
        }

    def write_labels(self, rows, name="labels.jsonl"):
        p = self.dir / name
        p.write_text("".join(json.dumps(r, ensure_ascii=False) + "\n" for r in rows), encoding="utf-8")
        return p

    def main(self, argv):
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            rc = rt.main(argv)
        return rc, out.getvalue(), err.getvalue()

    def run_trial(self, rows, think="off", base=None, anon="anon.json", raw="raw.json", digest="0123456789ab"):
        labels = self.write_labels(rows)
        argv = ["run", "--labels", str(labels), "--model", MODEL, "--expect-digest", digest, "--think", think,
                "--run-id", "T-1", "--out-anon", str(self.dir / anon), "--out-raw", str(self.dir / raw),
                "--base-url", base or self.base]
        rc, out, err = self.main(argv)
        a = self.dir / anon
        r = self.dir / raw
        return (rc, json.loads(a.read_text(encoding="utf-8")) if a.exists() else None,
                json.loads(r.read_text(encoding="utf-8")) if r.exists() else None, out + err)


# ---------------------------------------------------------------- 답 판정(스키마 · 인용 강등)

TEXT = "가나다 주식회사는 당기 중 전 대표이사의 횡령 혐의로 고소를 제기하였습니다."


class TestSchemaViolationBecomesUnknown(unittest.TestCase):
    def check(self, content, flag="schema_violation"):
        j = rt.judge_answer(TEXT, content)
        self.assertEqual(j["verdict_final"], "모름")
        self.assertEqual(j["verdict_pre"], "모름")
        self.assertIn(flag, j["flags"])

    def test_schema_violation_not_json_is_unknown(self):
        self.check("발동입니다")

    def test_schema_violation_missing_key_is_unknown(self):
        self.check(json.dumps({"verdict": "발동", "evidence_quote": "횡령 혐의"}, ensure_ascii=False))

    def test_schema_violation_verdict_outside_three_values_is_unknown(self):
        self.check(ans("해당", "횡령 혐의"))

    def test_schema_violation_non_string_value_is_unknown(self):
        self.check(json.dumps({"verdict": "발동", "evidence_quote": 3, "reason": "x"}, ensure_ascii=False))

    def test_schema_violation_non_object_json_is_unknown(self):
        self.check(json.dumps(["발동", "횡령 혐의", "x"], ensure_ascii=False))

    def test_empty_content_is_no_answer(self):
        self.check("", flag="no_answer")
        self.check("  \n", flag="no_answer")


class TestQuoteDemotion(unittest.TestCase):
    def test_quote_not_in_text_demotes_to_unknown(self):
        j = rt.judge_answer(TEXT, ans("발동", "배임 혐의"))
        self.assertEqual((j["verdict_pre"], j["verdict_final"]), ("발동", "모름"))
        self.assertFalse(j["quote_verbatim"])
        self.assertIn("demoted", j["flags"])

    def test_empty_quote_demotes_to_unknown(self):
        j = rt.judge_answer(TEXT, ans("미발동", ""))
        self.assertEqual((j["verdict_pre"], j["verdict_final"]), ("미발동", "모름"))
        self.assertIn("demoted", j["flags"])

    def test_one_char_quote_demotes_to_unknown(self):
        j = rt.judge_answer(TEXT, ans("발동", "횡"))
        self.assertEqual(j["verdict_final"], "모름")
        self.assertFalse(j["quote_verbatim"])
        self.assertIn("demoted", j["flags"])

    def test_two_char_quote_passes(self):
        j = rt.judge_answer(TEXT, ans("발동", "횡령"))
        self.assertEqual(j["verdict_final"], "발동")
        self.assertTrue(j["quote_verbatim"])
        self.assertNotIn("demoted", j["flags"])

    def test_whitespace_differing_quote_loose_match_but_demoted(self):
        j = rt.judge_answer(TEXT, ans("발동", "횡령혐의로 고소를"))
        self.assertTrue(j["quote_loose"])
        self.assertFalse(j["quote_verbatim"])
        self.assertEqual(j["verdict_final"], "모름")
        self.assertIn("demoted", j["flags"])

    def test_surrounding_whitespace_only_quote_passes(self):
        j = rt.judge_answer(TEXT, ans("발동", "  횡령 혐의로 고소를\n"))
        self.assertTrue(j["quote_verbatim"])
        self.assertEqual(j["verdict_final"], "발동")

    def test_model_unknown_without_quote_is_not_counted_as_demotion(self):
        j = rt.judge_answer(TEXT, ans("모름", ""))
        self.assertEqual(j["verdict_final"], "모름")
        self.assertNotIn("demoted", j["flags"])


# ---------------------------------------------------------------- 채점 · 등급


def res(label, final, pre=None, verbatim=True):
    return {"label": label, "verdict_pre": pre or final, "verdict_final": final, "quote_verbatim": verbatim,
            "quote_loose": verbatim, "flags": []}


def perfect(n_on=15, n_off=13):
    return [res("발동", "발동") for _ in range(n_on)] + [res("미발동", "미발동") for _ in range(n_off)]


class TestScoring(unittest.TestCase):
    def test_false_positive_miss_unknown_counted_separately(self):
        rows = [res("발동", "발동"), res("발동", "미발동"), res("미발동", "발동"), res("미발동", "미발동"),
                res("발동", "모름", pre="발동", verbatim=False)]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual(a["correct"], 2)
        self.assertEqual(a["false_positive"], 1)
        self.assertEqual(a["miss"], 1)
        self.assertEqual(a["unknown_in_denominator"], 1)
        self.assertEqual(a["denominator"], 5)
        self.assertEqual(a["demoted"], 0)  # flags 를 안 준 합성 행 — 강등 수는 표시로만 셈

    def test_human_unknown_rows_outside_denominator(self):
        rows = perfect() + [res("모름", "발동"), res("모름", "미발동")]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual(a["denominator"], 28)
        self.assertEqual(a["correct"], 28)
        self.assertEqual(a["false_positive"], 0)

    def test_unknown_rate_denominator_is_all_rows(self):
        rows = perfect() + [res("모름", "모름"), res("모름", "모름")]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual(a["unknown_total"], 2)
        self.assertEqual(a["total"], 30)
        self.assertEqual(a["unknown_rate"], "2/30")

    def test_unknown_rate_exactly_20pct_is_not_failure(self):
        rows = [res("발동", "모름") for _ in range(6)] + perfect(12, 12)  # 6/30
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual(a["total"], 30)
        self.assertFalse(a["unknown_over_20pct"])

    def test_unknown_rate_over_20pct_is_failure(self):
        rows = [res("발동", "모름") for _ in range(7)] + perfect(12, 11)  # 7/30
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertTrue(a["unknown_over_20pct"])
        self.assertEqual(a["grade"], rt.GRADE_REJECT)


class TestGrade(unittest.TestCase):
    def test_one_false_positive_is_rejected(self):
        rows = perfect(15, 12) + [res("미발동", "발동")]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual(a["false_positive"], 1)
        self.assertEqual(a["grade"], rt.GRADE_REJECT)

    def test_quote_rate_89pct_is_rejected(self):
        rows = [res("발동", "발동") for _ in range(89)] + [res("발동", "모름", pre="발동", verbatim=False) for _ in range(11)]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual((a["quote_verbatim"], a["quote_denominator"]), (89, 100))
        self.assertTrue(a["quote_rate_below_90pct"])

    def test_quote_rate_90pct_is_not_rejected_for_quote(self):
        rows = [res("발동", "발동") for _ in range(90)] + [res("발동", "모름", pre="발동", verbatim=False) for _ in range(10)]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertFalse(a["quote_rate_below_90pct"])

    def test_quote_rate_unmeasurable_is_rejected(self):
        rows = [res("발동", "모름") for _ in range(3)]
        a = rt.aggregate(rows, kw_plus_correct=0)
        self.assertEqual(a["quote_rate"], "측정 불가")
        self.assertEqual(a["grade"], rt.GRADE_REJECT)

    def test_correct_equal_to_keyword_plus_is_rejected(self):
        a = rt.aggregate(perfect(), kw_plus_correct=28)
        self.assertEqual(a["correct"], 28)
        self.assertEqual(a["grade"], rt.GRADE_REJECT)

    def test_correct_one_more_than_keyword_plus_is_undecided(self):
        a = rt.aggregate(perfect(), kw_plus_correct=27)
        self.assertEqual(a["grade"], rt.GRADE_UNDECIDED)
        self.assertEqual(a["grade_reasons"], [])

    def test_only_two_grades_exist(self):
        self.assertEqual({rt.GRADE_REJECT, rt.GRADE_UNDECIDED}, {"불채택(문턱 미달)", "미결(근거 부족)"})


# ---------------------------------------------------------------- 키워드 규칙 두 벌


class TestKeywordRules(FakeServerCase):
    def test_keyword_each_base_word_triggers_both_rules(self):
        for w in ["횡령", "배임", "상장폐지", "매매거래정지", "거래정지", "실질심사", "개선기간", "계속기업"]:
            with self.subTest(word=w):
                text = f"지어낸 글: 회사에 {w} 관련 사항이 있음."
                self.assertEqual(rt.keyword_verdict(text, rt.BASE_WORDS), "발동")
                self.assertEqual(rt.keyword_verdict(text, rt.PLUS_WORDS), "발동")

    def test_keyword_spaced_and_newline_forms_trigger(self):
        for text in ["주식의 매매거래 정지가 결정되었습니다.", "계속\n기업 존속능력", "상장　폐지 사유", "개선 기간을 부여"]:
            with self.subTest(text=text):
                self.assertEqual(rt.keyword_verdict(text, rt.BASE_WORDS), "발동")

    def test_keyword_plus_only_words(self):
        for text in ["상장적격성 여부를 검토하고 있습니다.", "회사는 심사 대상으로 지정되었습니다."]:
            with self.subTest(text=text):
                self.assertEqual(rt.keyword_verdict(text, rt.BASE_WORDS), "미발동")
                self.assertEqual(rt.keyword_verdict(text, rt.PLUS_WORDS), "발동")

    def test_keyword_neither_rule_catches_invented_variant(self):
        text = "주권의 거래정리 절차가 진행 중입니다."
        self.assertEqual(rt.keyword_verdict(text, rt.BASE_WORDS), "미발동")
        self.assertEqual(rt.keyword_verdict(text, rt.PLUS_WORDS), "미발동")

    def labels_for_keyword(self):
        return [
            self.row("E01", "발동", "대표이사의 횡령 혐의가 있습니다.", kb="발동", kp="발동"),
            self.row("E02", "발동", "상장적격성 실질 검토 중입니다.", kb="미발동", kp="발동"),
            self.row("E03", "미발동", "특수관계자 거래가 있습니다.", kb="미발동", kp="미발동"),
            self.row("E04", "미발동", "과거 배임 사건은 종결되었습니다.", kb="발동", kp="발동"),
            self.row("E05", "모름", "(주석 3)", kb="미발동", kp="미발동"),
        ]

    def test_keyword_command_matches_written_values_rc0(self):
        p = self.write_labels(self.labels_for_keyword())
        rc, out, _ = self.main(["keyword", "--labels", str(p)])
        self.assertEqual(rc, 0)
        doc = json.loads(out)
        self.assertEqual(doc["base"]["correct"], 2)
        self.assertEqual((doc["base"]["tp"], doc["base"]["fp"], doc["base"]["fn"], doc["base"]["tn"]), (1, 1, 1, 1))
        self.assertEqual(doc["base"]["wrong_ids"], ["E02", "E04"])
        self.assertEqual(doc["plus"]["correct"], 3)
        self.assertEqual(doc["plus"]["wrong_ids"], ["E04"])
        self.assertEqual(doc["base"]["denominator"], 4)
        self.assertEqual(doc["mismatches"], [])
        self.assertNotIn(CORP_MARK, out)

    def test_keyword_command_mismatch_with_written_value_rc1(self):
        rows = self.labels_for_keyword()
        rows[2]["keyword_plus"] = "발동"  # 적힌 값이 계산과 다름
        p = self.write_labels(rows)
        rc, out, _ = self.main(["keyword", "--labels", str(p)])
        self.assertEqual(rc, 1)
        self.assertIn("E03", out)


# ---------------------------------------------------------------- 실행: 미측정 · 시간 초과


ON_TEXT = "가나다 주식회사의 전 대표이사가 횡령 혐의로 기소되었습니다."
OFF_TEXT = "회사는 특수관계자에게 지급보증을 제공하고 있으며 이는 감사의견에 영향이 없습니다."
MID_TEXT = "라마바 주식회사는 손상평가의 불확실성이 있습니다."


class TestUnmeasured(FakeServerCase):
    def rows(self):
        return [self.row("E01", "발동", ON_TEXT), self.row("E02", "미발동", OFF_TEXT), self.row("E03", "미발동", MID_TEXT)]

    def assert_unmeasured(self, anon):
        self.assertEqual(anon["status"], "미측정")
        for k in ("aggregate", "grade", "grade_reasons", "rows"):
            self.assertNotIn(k, anon)

    def test_unmeasured_server_absent_closed_port_rc3_no_aggregate(self):
        s = socket.socket()
        s.bind(("127.0.0.1", 0))
        port = s.getsockname()[1]
        s.close()
        rc, anon, raw, _ = self.run_trial(self.rows(), base=f"http://127.0.0.1:{port}")
        self.assertEqual(rc, 3)
        self.assert_unmeasured(anon)
        self.assertNotIn("aggregate", raw)
        self.assertEqual(raw["rows"], [])

    def test_unmeasured_5xx_midrun_rc3_partial_rows_in_raw_only(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        self.fake.answers[OFF_TEXT] = {"status": 500}
        rc, anon, raw, _ = self.run_trial(self.rows())
        self.assertEqual(rc, 3)
        self.assert_unmeasured(anon)
        self.assertEqual([r["id"] for r in raw["rows"]], ["E01"])
        self.assertNotIn("aggregate", raw)
        self.assertEqual(len(self.fake.paths("POST", "/api/chat")), 2)  # 셋째 건은 묻지 않음

    def test_unmeasured_tag_missing_rc3_no_chat(self):
        self.fake.models = []
        rc, anon, _, _ = self.run_trial(self.rows())
        self.assertEqual(rc, 3)
        self.assert_unmeasured(anon)
        self.assertEqual(self.fake.paths("POST", "/api/chat"), [])

    def test_unmeasured_digest_mismatch_rc3_no_chat(self):
        rc, anon, _, _ = self.run_trial(self.rows(), digest="ffffffffffff")
        self.assertEqual(rc, 3)
        self.assert_unmeasured(anon)
        self.assertEqual(self.fake.paths("POST", "/api/chat"), [])


class TestTimeout(FakeServerCase):
    """사람 조건(2026-12-10): 건당 시한을 넘긴 건이 나오면 거기서 멈춤 — 뒤 건은 묻지 않음."""

    def rows(self):
        return [self.row("E01", "발동", ON_TEXT), self.row("E02", "미발동", OFF_TEXT), self.row("E03", "미발동", MID_TEXT)]

    def assert_stopped(self, rc, anon, raw, ids):
        self.assertEqual(rc, 3)
        self.assertEqual(anon["status"], "미측정")
        self.assertEqual(anon["unmeasured_reason"], f"건당 시한 초과 — {ids[-1]} 에서 멈춤")
        for k in ("aggregate", "grade", "grade_reasons", "rows"):
            self.assertNotIn(k, anon)
        self.assertEqual(anon["rows_received"], len(ids))
        self.assertNotIn("aggregate", raw)
        self.assertEqual([r["id"] for r in raw["rows"]], ids)
        last = raw["rows"][-1]
        self.assertEqual(last["flags"], ["timeout"])
        self.assertEqual(last["verdict_final"], "모름")
        self.assertIsNone(last["answer_content"])  # 늦게 온 답은 채점에도 원문에도 안 씀
        self.assertEqual(len(self.fake.paths("POST", "/api/chat")), len(ids))  # 뒤 건 요청 0
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)  # 모델 내림 1회

    def test_timeout_socket_deadline_marks_timeout_and_stops(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        self.fake.answers[OFF_TEXT] = {"content": ans("미발동", "지급보증"), "delay": 1.5}
        with mock.patch.object(rt, "TIMEOUT_S", 0.4):
            rc, anon, raw, _ = self.run_trial(self.rows())
        self.assert_stopped(rc, anon, raw, ["E01", "E02"])
        self.assertEqual(raw["rows"][0]["verdict_final"], "발동")

    def test_timeout_answer_arrived_but_wall_clock_over_marks_timeout_and_stops(self):
        # 둘째 벽(ask 의 벽시계 검사)만 잼 — 요청 전체 시한이 앞에서 끊으므로 서버로는 이 꼴을 못 만듦.
        # 진짜 요청은 곧바로 답하고(타이머 꺼짐) 그 뒤 시한을 넘겨 돌아오는 _request 로 「답은 왔지만 늦음」 을 흉내 냄
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        orig = rt._request

        def late(base, method, path, body=None, timeout=None):
            out = orig(base, method, path, body, timeout)
            if path == "/api/chat":
                time.sleep(0.4)
            return out

        with mock.patch.object(rt, "TIMEOUT_S", 0.3), mock.patch.object(rt, "_request", side_effect=late):
            rc, anon, raw, _ = self.run_trial(self.rows())
        self.assert_stopped(rc, anon, raw, ["E01"])
        self.assertGreater(raw["rows"][0]["wall_ms"], 300)

    def test_timeout_endless_trickle_cut_at_deadline_and_stops(self):
        # 헤더 뒤 0.15초마다 한 바이트씩 끝없이 — 소켓 시한(1초)으로는 안 끊김, 요청 전체 시한이 1초에 끊어야 함
        self.fake.answers[ON_TEXT] = {"drip": 0.15}
        t0 = time.monotonic()
        with mock.patch.object(rt, "TIMEOUT_S", 1.0):
            rc, anon, raw, _ = self.run_trial(self.rows())
        took = time.monotonic() - t0
        sys.stderr.write(f"\n[끝없이 흘리는 응답 · 시한 1초] 실행 전체 {took:.2f}초 · 그 건 {raw['rows'][0]['wall_ms']} ms\n")
        self.assert_stopped(rc, anon, raw, ["E01"])
        self.assertGreaterEqual(raw["rows"][0]["wall_ms"], 1000)
        self.assertLess(took, 2.0)  # 시한 1초 + 여유 1초 안에 스스로 끝남

    def test_request_deadline_timer_disarmed_after_return_and_after_timeout(self):
        rt._request(self.base, "GET", "/api/version", timeout=5)
        self.assertEqual(signal.getitimer(signal.ITIMER_REAL), (0.0, 0.0))
        self.fake.unload = {"drip": 0.1}
        with self.assertRaises(TimeoutError):
            rt._request(self.base, "POST", "/api/generate", {"model": MODEL, "keep_alive": 0}, timeout=0.5)
        self.assertEqual(signal.getitimer(signal.ITIMER_REAL), (0.0, 0.0))

    def test_request_sets_alarm_handler_itself_even_if_ignored_beforehand(self):
        # 요청마다 SIGALRM 처리기를 스스로 건다는 배치를 고정 — 정리 구간 등 앞에서 무시로 바뀌어 있어도 시한에 끊겨야 함
        old = signal.signal(signal.SIGALRM, signal.SIG_IGN)
        self.addCleanup(signal.signal, signal.SIGALRM, old)
        self.fake.unload = {"drip": 0.1}
        t0 = time.monotonic()
        with self.assertRaises(TimeoutError):
            rt._request(self.base, "POST", "/api/generate", {"model": MODEL, "keep_alive": 0}, timeout=0.5)
        self.assertLess(time.monotonic() - t0, 1.5)

    def test_unload_endless_trickle_cut_by_deadline_and_results_written(self):
        # 모델 내림도 같은 요청 전체 시한을 받음 — 시험은 unload 의 시한(60초)만 1초로 줄여 넘김
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        self.fake.unload = {"drip": 0.15}
        orig = rt._request

        def short_unload(base, method, path, body=None, timeout=None):
            return orig(base, method, path, body, 1.0 if path == "/api/generate" else timeout)

        t0 = time.monotonic()
        with mock.patch.object(rt, "_request", side_effect=short_unload):
            rc, anon, raw, out = self.run_trial([self.row("E01", "발동", ON_TEXT)])
        took = time.monotonic() - t0
        self.assertEqual(rc, 0)
        self.assertEqual(anon["status"], "완료")
        self.assertEqual([r["id"] for r in raw["rows"]], ["E01"])
        self.assertIn("모델 내림 실패", out)
        self.assertLess(took, 3.0)

    def test_timeout_smoke_stops_at_first_overrun(self):
        self.fake.answers[rt.SMOKE_TEXTS[0][1]] = {"content": ans("발동", "횡령"), "delay": 1.5}
        with mock.patch.object(rt, "TIMEOUT_S", 0.4):
            rc, out, err = self.main(["smoke", "--model", MODEL, "--think", "off", "--base-url", self.base])
        self.assertEqual(rc, 3)
        self.assertIn("건당 시한 초과", err)
        self.assertEqual(len(self.fake.paths("POST", "/api/chat")), 1)
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)

    def test_smoke_signal_is_unmeasured_rc3_and_unloads(self):
        with mock.patch.object(rt, "ask", side_effect=KeyboardInterrupt("종료 신호(SIGTERM)")):
            try:
                rc, _, err = self.main(["smoke", "--model", MODEL, "--think", "off", "--base-url", self.base])
            except KeyboardInterrupt:  # 새어 나오면 시험 실행 전체가 멎으므로 실패로 바꿔 적음
                self.fail("KeyboardInterrupt 가 smoke 밖으로 새어 나옴")
        self.assertEqual(rc, 3)
        self.assertIn("SIGTERM", err)
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)

    def test_smoke_signal_during_unload_is_ignored_rc_unchanged(self):
        orig = rt.unload

        def kill_then_unload(base, model):
            os.kill(os.getpid(), signal.SIGTERM)  # 모델 내림 바로 앞에서 자기 자신에게 신호
            orig(base, model)

        with mock.patch.object(rt, "unload", side_effect=kill_then_unload):
            try:
                rc, _, _ = self.main(["smoke", "--model", MODEL, "--think", "off", "--base-url", self.base])
            except KeyboardInterrupt:
                self.fail("모델 내림 중 신호가 KeyboardInterrupt 로 smoke 밖으로 새어 나옴")
        self.assertEqual(rc, 0)
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)
        self.assertIs(signal.getsignal(signal.SIGTERM), rt._on_sigterm)  # 정리 구간 뒤 처리기 되돌림

    def test_signal_during_result_write_is_ignored_both_files_whole(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        orig = rt.write_new
        for sig in (signal.SIGTERM, signal.SIGINT):
            with self.subTest(sig=sig.name):
                def kill_then_write(path, obj, mode, sig=sig):
                    os.kill(os.getpid(), sig)  # 결과 파일 쓰기 바로 앞에서 자기 자신에게 신호
                    orig(path, obj, mode)

                with mock.patch.object(rt, "write_new", side_effect=kill_then_write):
                    try:
                        rc, anon, raw, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)],
                                                          anon=f"a-{sig.name}.json", raw=f"r-{sig.name}.json")
                    except KeyboardInterrupt:
                        self.fail("결과 쓰기 중 신호가 KeyboardInterrupt 로 run 밖으로 새어 나옴")
                self.assertEqual(rc, 0)
                self.assertEqual((anon["status"], raw["status"]), ("완료", "완료"))
                self.assertEqual(len(raw["rows"]), 1)
                self.assertIs(signal.getsignal(signal.SIGTERM), rt._on_sigterm)
                self.assertIs(signal.getsignal(signal.SIGINT), signal.default_int_handler)

    def test_test_timeout_env_rejects_bad_values_without_request(self):
        for v in ("abc", "0", "-1", "180", "nan", "inf"):
            with self.subTest(v=v), mock.patch.dict(os.environ, {"A240_TEST_TIMEOUT_S": v}):
                rc, _, _, out = self.run_trial(self.rows(), anon=f"a{v}.json", raw=f"r{v}.json")
                self.assertEqual(rc, 2)
                self.assertIn("A240_TEST_TIMEOUT_S", out)
                self.assertEqual(self.fake.requests, [])
        self.assertEqual(rt.TIMEOUT_S, 180)


# ---------------------------------------------------------------- 진짜 프로세스(사고가 난 모양)

SCRIPT = Path(__file__).resolve().parent / "run_trial.py"


class TestRealProcess(FakeServerCase):
    """비대화형 셸이 「&」 로 띄운 하네스 — 이 꼴은 SIGINT 가 무시로 물려 옴(2026-12-10 사고)."""

    def spawn(self, rows, test_timeout=None):
        labels = self.write_labels(rows)
        cmd = [sys.executable, str(SCRIPT), "run", "--labels", str(labels), "--model", MODEL,
               "--expect-digest", "0123456789ab", "--think", "off", "--run-id", "P-1",
               "--out-anon", str(self.dir / "anon.json"), "--out-raw", str(self.dir / "raw.json"),
               "--base-url", self.base]
        q = shlex.quote
        script = (f"{shlex.join(cmd)} >{q(str(self.dir / 'out.txt'))} 2>{q(str(self.dir / 'err.txt'))} & "
                  "echo $!; wait $!")
        env = {k: v for k, v in os.environ.items() if k != "A240_TEST_TIMEOUT_S"}
        if test_timeout is not None:
            env["A240_TEST_TIMEOUT_S"] = test_timeout
        t0 = time.monotonic()
        proc = subprocess.Popen(["bash", "-c", script], stdout=subprocess.PIPE, env=env, text=True)
        pid = int(proc.stdout.readline())
        self.addCleanup(self.reap, proc, pid)
        return proc, pid, t0

    def reap(self, proc, pid):
        # 자기가 띄운 pid 만 끝냄(변이 판에서 안 끝난 경우)
        if proc.poll() is None:
            for p in (pid, proc.pid):
                with contextlib.suppress(ProcessLookupError):
                    os.kill(p, signal.SIGKILL)
        proc.wait()
        proc.stdout.close()

    def read(self, name):
        return json.loads((self.dir / name).read_text(encoding="utf-8"))

    def test_background_process_stops_itself_at_5s_deadline(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        self.fake.answers[OFF_TEXT] = {"content": ans("미발동", "지급보증"), "delay": 30}
        proc, _, t0 = self.spawn([self.row("E01", "발동", ON_TEXT), self.row("E02", "미발동", OFF_TEXT),
                                  self.row("E03", "미발동", MID_TEXT)], test_timeout="5")
        rc = proc.wait(timeout=20)  # 바깥 신호 없음 — 기다리기만 함
        took = time.monotonic() - t0
        later = len(self.fake.paths("POST", "/api/chat")) - 2
        sys.stderr.write(f"\n[5초 시한 시험] 끝나는 데 {took:.2f}초 · rc {rc} · 뒤 건(E03) 요청 {later}\n")
        self.assertEqual(rc, 3)
        self.assertGreaterEqual(took, 5.0)
        self.assertLess(took, 10.0)
        self.assertEqual(later, 0)
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)
        anon, raw = self.read("anon.json"), self.read("raw.json")
        self.assertEqual(anon["status"], "미측정")
        self.assertEqual(anon["unmeasured_reason"], "건당 시한 초과 — E02 에서 멈춤")
        self.assertEqual(anon["run"]["timeout_s"], 5.0)
        self.assertEqual(anon["rows_received"], 2)
        self.assertEqual([r["id"] for r in raw["rows"]], ["E01", "E02"])
        self.assertIn("A240_TEST_TIMEOUT_S", (self.dir / "err.txt").read_text(encoding="utf-8"))

    def check_signal(self, sig, name):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의"), "delay": 30}
        proc, pid, _ = self.spawn([self.row("E01", "발동", ON_TEXT), self.row("E02", "미발동", OFF_TEXT)])
        deadline = time.monotonic() + 10
        while not self.fake.paths("POST", "/api/chat") and time.monotonic() < deadline:
            time.sleep(0.05)
        self.assertEqual(len(self.fake.paths("POST", "/api/chat")), 1)
        t0 = time.monotonic()
        os.kill(pid, sig)
        rc = proc.wait(timeout=10)
        sys.stderr.write(f"\n[{name} 시험] 신호 뒤 {time.monotonic() - t0:.2f}초에 끝남 · rc {rc}\n")
        self.assertEqual(rc, 3)
        anon = self.read("anon.json")
        self.assertEqual(anon["status"], "미측정")
        self.assertEqual(anon["unmeasured_reason"], f"종료 신호({name})")
        self.assertEqual(anon["rows_received"], 0)
        self.assertEqual(self.read("raw.json")["rows"], [])
        self.assertEqual(len(self.fake.paths("POST", "/api/chat")), 1)
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)

    def test_background_process_sigint_writes_unmeasured(self):
        self.check_signal(signal.SIGINT, "SIGINT")

    def test_background_process_sigterm_writes_unmeasured(self):
        self.check_signal(signal.SIGTERM, "SIGTERM")

    def check_signal_during_unload(self, sig, name):
        # 1건 실행이 다 끝나고 모델 내림 응답이 1초 늦는 사이에 신호 — 신호가 없을 때와 똑같이 끝나야 함
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        self.fake.unload = {"delay": 1.0}
        proc, pid, _ = self.spawn([self.row("E01", "발동", ON_TEXT)])
        deadline = time.monotonic() + 10
        while not self.fake.paths("POST", "/api/generate") and time.monotonic() < deadline:
            time.sleep(0.02)
        self.assertEqual(len(self.fake.paths("POST", "/api/generate")), 1)
        os.kill(pid, sig)
        rc = proc.wait(timeout=10)
        sys.stderr.write(f"\n[모델 내림 중 {name} 시험] rc {rc}\n")
        self.assertEqual(rc, 0)  # 1건 완료 실행의 rc(신호 없음과 같음)
        anon, raw = self.read("anon.json"), self.read("raw.json")  # 둘 다 온전한 JSON
        self.assertEqual((anon["status"], raw["status"]), ("완료", "완료"))
        self.assertIn("grade", anon)
        self.assertEqual([r["id"] for r in raw["rows"]], ["E01"])

    def test_background_process_sigterm_during_unload_still_writes_results(self):
        self.check_signal_during_unload(signal.SIGTERM, "SIGTERM")

    def test_background_process_sigint_during_unload_still_writes_results(self):
        self.check_signal_during_unload(signal.SIGINT, "SIGINT")


# ---------------------------------------------------------------- 호스트 가드


class TestHostGuard(FakeServerCase):
    def check_rejected(self, base):
        rc, anon, raw, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)], base=base)
        self.assertEqual(rc, 2)
        self.assertIsNone(anon)
        self.assertIsNone(raw)
        self.assertEqual(self.fake.requests, [])

    def test_host_guard_localhost_name_rejected_no_request(self):
        self.check_rejected(f"http://localhost:{self.port}")

    def test_host_guard_other_address_rejected_no_request(self):
        # 가드가 깨져도 요청이 이 기계 밖으로 나가지 않도록 로컬 주소 꼴만 씀
        for base in (f"http://127.0.0.2:{self.port}", f"http://0.0.0.0:{self.port}", f"http://[::1]:{self.port}",
                     f"http://127.1:{self.port}", f"http://x@127.0.0.1:{self.port}"):
            with self.subTest(base=base):
                self.check_rejected(base)

    def test_host_guard_https_rejected_no_request(self):
        self.check_rejected(f"https://127.0.0.1:{self.port}")

    def test_host_guard_smoke_also_rejects(self):
        rc, _, _ = self.main(["smoke", "--model", MODEL, "--think", "off", "--base-url", f"http://localhost:{self.port}"])
        self.assertEqual(rc, 2)
        self.assertEqual(self.fake.requests, [])


# ---------------------------------------------------------------- 보낸 요청 본문


def design_d2_block():
    text = DESIGN.read_text(encoding="utf-8")
    start = text.index("```text\n") + len("```text\n")
    return text[start:text.index("\n```", start)]


class TestRequestBody(FakeServerCase):
    def test_system_prompt_equals_design_d2_block(self):
        self.assertEqual(rt.SYSTEM_PROMPT, design_d2_block())

    def chat_body(self, think):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        rc, _, _, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)], think=think)
        self.assertEqual(rc, 0)
        (_, _, body), = self.fake.paths("POST", "/api/chat")
        return body

    def check_common(self, body):
        self.assertEqual(body["model"], MODEL)
        self.assertEqual(body["messages"], [
            {"role": "system", "content": design_d2_block()},
            {"role": "user", "content": "글:\n<<<\n" + ON_TEXT + "\n>>>"},
        ])
        self.assertIs(body["stream"], False)
        self.assertEqual(body["format"], EXPECTED_FORMAT)

    def test_request_body_think_off_num_predict_512(self):
        body = self.chat_body("off")
        self.check_common(body)
        self.assertIs(body["think"], False)
        self.assertEqual(body["options"], {"temperature": 0, "seed": 240, "num_ctx": 8192, "num_predict": 512})

    def test_request_body_think_on_num_predict_4096(self):
        body = self.chat_body("on")
        self.check_common(body)
        self.assertIs(body["think"], True)
        self.assertEqual(body["options"], {"temperature": 0, "seed": 240, "num_ctx": 8192, "num_predict": 4096})

    def test_preflight_unload_and_memory_recorded(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의"), "thinking": "생각 열 글자임!!"}
        rc, anon, _, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)])
        self.assertEqual(rc, 0)
        seq = [(m, p) for m, p, _ in self.fake.requests]
        self.assertEqual(seq[:3], [("GET", "/api/version"), ("GET", "/api/tags"), ("GET", "/api/ps")])
        self.assertEqual(seq[-2:], [("GET", "/api/ps"), ("POST", "/api/generate")])
        self.assertEqual(self.fake.requests[-1][2], {"model": MODEL, "keep_alive": 0})
        run = anon["run"]
        self.assertEqual(run["server_version"], "0.0.0-fake")
        self.assertEqual(run["digest"], DIGEST)
        self.assertEqual(run["memory"], {"size": 5000, "size_vram": 4000})
        r = anon["rows"][0]
        self.assertEqual((r["total_duration_ns"], r["eval_count"], r["thinking_chars"]), (1_234_000, 17, 10))


# ---------------------------------------------------------------- 결과 파일: 익명 · 원문 포함


class TestAnonOutput(FakeServerCase):
    def test_anon_output_has_no_text_fragments(self):
        on = "표식원문하나 가나다 주식회사는 표식인용둘 횡령 혐의로 고소되었습니다."
        off = "표식원문셋 특수관계자 거래가 있습니다."
        self.fake.answers[on] = {"content": ans("발동", "표식인용둘 횡령", reason="표식이유넷 때문."),
                                 "thinking": "표식생각다섯"}
        self.fake.answers[off] = {"content": ans("미발동", "표식원문셋", reason="표식이유넷 아님.")}
        rc, _, _, _ = self.run_trial([self.row("E01", "발동", on), self.row("E02", "미발동", off)])
        self.assertEqual(rc, 0)
        anon_text = (self.dir / "anon.json").read_text(encoding="utf-8")
        raw_text = (self.dir / "raw.json").read_text(encoding="utf-8")
        for mark in ["표식원문하나", "표식인용둘", "표식원문셋", "표식이유넷", "표식생각다섯", "횡령"]:
            with self.subTest(mark=mark):
                self.assertEqual(anon_text.count(mark), 0)
                self.assertGreater(raw_text.count(mark), 0)  # 양성 대조 — 원문 포함 판에는 있음

    def test_unused_label_fields_absent_from_both_outputs(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        rc, _, _, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)])
        self.assertEqual(rc, 0)
        for name in ("anon.json", "raw.json"):
            text = (self.dir / name).read_text(encoding="utf-8")
            for mark in [CORP_MARK, FILING_MARK, "근거표식", "이유표식", "적정(지어냄)"]:
                with self.subTest(file=name, mark=mark):
                    self.assertNotIn(mark, text)

    def test_anon_carries_stratified_note_and_grade(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        rc, anon, _, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)])
        self.assertEqual(rc, 0)
        self.assertIn("층화 표본이므로 정확도를 실제 빈도로 환산하지 않는다", json.dumps(anon, ensure_ascii=False))
        self.assertIn(anon["grade"], {rt.GRADE_REJECT, rt.GRADE_UNDECIDED})
        # 키워드 보강도 1/1 이라 같으면 불채택
        self.assertEqual(anon["aggregate"]["keyword_plus_correct"], 1)
        self.assertEqual(anon["grade"], rt.GRADE_REJECT)


class TestOutputFiles(FakeServerCase):
    def test_out_raw_inside_git_worktree_rejected(self):
        (self.dir / "repo" / ".git").mkdir(parents=True)
        (self.dir / "repo" / "sub").mkdir()
        rc, _, _, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)], raw="repo/sub/raw.json")
        self.assertEqual(rc, 2)
        self.assertFalse((self.dir / "repo" / "sub" / "raw.json").exists())
        self.assertFalse((self.dir / "anon.json").exists())
        self.assertEqual(self.fake.requests, [])

    def test_existing_out_anon_not_overwritten(self):
        (self.dir / "anon.json").write_text("앞 실행", encoding="utf-8")
        labels = self.write_labels([self.row("E01", "발동", ON_TEXT)])
        rc, _, _ = self.main(["run", "--labels", str(labels), "--model", MODEL, "--expect-digest", "0123456789ab",
                              "--think", "off", "--run-id", "T", "--out-anon", str(self.dir / "anon.json"),
                              "--out-raw", str(self.dir / "raw.json"), "--base-url", self.base])
        self.assertEqual(rc, 2)
        self.assertEqual((self.dir / "anon.json").read_text(encoding="utf-8"), "앞 실행")
        self.assertFalse((self.dir / "raw.json").exists())
        self.assertEqual(self.fake.requests, [])

    def test_existing_out_raw_not_overwritten(self):
        (self.dir / "raw.json").write_text("앞 실행", encoding="utf-8")
        labels = self.write_labels([self.row("E01", "발동", ON_TEXT)])
        rc, _, _ = self.main(["run", "--labels", str(labels), "--model", MODEL, "--expect-digest", "0123456789ab",
                              "--think", "off", "--run-id", "T", "--out-anon", str(self.dir / "anon.json"),
                              "--out-raw", str(self.dir / "raw.json"), "--base-url", self.base])
        self.assertEqual(rc, 2)
        self.assertEqual((self.dir / "raw.json").read_text(encoding="utf-8"), "앞 실행")
        self.assertFalse((self.dir / "anon.json").exists())
        self.assertEqual(self.fake.requests, [])

    def test_raw_file_mode_0600(self):
        self.fake.answers[ON_TEXT] = {"content": ans("발동", "횡령 혐의")}
        rc, _, _, _ = self.run_trial([self.row("E01", "발동", ON_TEXT)])
        self.assertEqual(rc, 0)
        self.assertEqual(stat.S_IMODE(os.stat(self.dir / "raw.json").st_mode), 0o600)


# ---------------------------------------------------------------- smoke


class TestSmoke(FakeServerCase):
    def test_smoke_does_not_accept_labels_argument(self):
        p = self.write_labels([self.row("E01", "발동", ON_TEXT)])
        with self.assertRaises(SystemExit) as cm:
            self.main(["smoke", "--labels", str(p), "--model", MODEL, "--think", "off", "--base-url", self.base])
        self.assertEqual(cm.exception.code, 2)
        self.assertEqual(self.fake.requests, [])

    def test_smoke_sends_only_builtin_invented_texts(self):
        rc, out, _ = self.main(["smoke", "--model", MODEL, "--think", "off", "--base-url", self.base])
        self.assertEqual(rc, 0)
        sent = [b["messages"][1]["content"] for _, _, b in self.fake.paths("POST", "/api/chat")]
        self.assertEqual(sent, ["글:\n<<<\n" + t + "\n>>>" for _, t in rt.SMOKE_TEXTS])
        self.assertGreaterEqual(len(rt.SMOKE_TEXTS), 3)
        self.assertIn("스키마", out)


if __name__ == "__main__":
    unittest.main()
