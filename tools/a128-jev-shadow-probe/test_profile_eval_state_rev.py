"""a232 P3: profile_eval 짝 집계가 (current 행, initial 행) state_rev 짝별로 따로 셈(판본 짝 하나면 결과 불변)."""
import hashlib
import importlib.util
import json
import pathlib
import tempfile
import unittest

HERE = pathlib.Path(__file__).parent
spec = importlib.util.spec_from_file_location("profile_eval", HERE / "profile_eval.py")
evalmod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(evalmod)

# 편집 전(base d540d652b) evaluate 가 아래 픽스처(판본 하나)에 낸 결과를 main 과 같은 모양으로 직렬화한 sha256
SINGLE_REV_SHA = "94d8821fe619c67f57e390630895ec2befb82211672d1ad8abf9fae6673cafec"
S3, S5 = "a128-s3|initial-fields-v1", "a128-s5|initial-fields-v1"  # by_state_rev 열쇠 = "<current>|<initial>"
LEDGER_LEVEL = {"rejected_pair_groups", "invalid_rows", "missing_source_states", "unreadable_states"}


def fixture(root, revs, initial_revs=("initial-fields-v1",) * 3):
    """KR X 두 회차 · US Y 한 회차 짝. revs[i] · initial_revs[i] 는 i 번째 짝의 current · initial state_rev(None 이면 필드 없음)."""
    states = root / "states"
    states.mkdir()
    records = []
    for i, (market, symbol, when, minute, current, initial, ret) in enumerate((
            ("KR", "X", "2026-10-01T00:15:00Z", 15, .2, .7, .1),
            ("KR", "X", "2026-10-01T00:30:00Z", 30, .7, .2, .1),
            ("US", "Y", "2026-10-01T14:00:00Z", 30, .7, .2, .01))):
        raw = json.dumps({"market": market, "symbol": symbol, "observed_at": when, "minutes_since_open": minute,
                          "intraday": {"bars_1m": [{"t": "10:00", "c": 100}, {"t": "14:10", "c": 110}] if market == "KR" else []}}).encode()
        digest = hashlib.sha256(raw).hexdigest()
        (states / (digest + ".json")).write_bytes(raw + b"\n")
        for profile, p in (("current", current), ("initial", initial)):
            ident = market + when + profile
            r = {"kind": "judgment", "id": ident, "cohort": "c", "source_state_digest": "sha256:" + digest,
                 "state_digest": "sha256:" + digest, "market": market, "symbol": symbol, "at": when,
                 "question_id": evalmod.prereg.J2, "question_rev": "v", "question_digest": "q", "model_requested": "m",
                 "model_answered": "m", "horizon_minutes": 60, "base_price": 100, "input_profile": profile, "p": p}
            rev = revs[i] if profile == "current" else initial_revs[i]
            if rev is not None:
                r["state_rev"] = rev
            records.append(r)
            records.append({"kind": "label", "judgment_id": ident, "realized_return": ret})
    ledger = root / "ledger.jsonl"
    ledger.write_text("\n".join(json.dumps(r) for r in records))
    return ledger, states


def dumped(result):
    return json.dumps(result, ensure_ascii=False, indent=2, sort_keys=True)


class StateRevSplitTest(unittest.TestCase):
    def run_revs(self, revs, initial_revs=("initial-fields-v1",) * 3):
        with tempfile.TemporaryDirectory() as tmp:
            return evalmod.evaluate(*fixture(pathlib.Path(tmp), revs, initial_revs))

    def test_single_state_rev_result_is_unchanged(self):
        for revs in (("a128-s3",) * 3, (None,) * 3, ("",) * 3):
            got = dumped(self.run_revs(revs))
            self.assertEqual(hashlib.sha256(got.encode()).hexdigest(), SINGLE_REV_SHA, (revs, got))

    def test_two_state_revs_are_reported_apart_without_a_total(self):
        got = self.run_revs(("a128-s3", "a128-s5", "a128-s3"))
        # 판본을 합친 짝 집계(paired_stockdays · groups · price_missing · US 선택 차이)는 맨 위에 없어야 함 — 판본별 블록에만
        self.assertEqual(set(got) - {"by_state_rev"}, LEDGER_LEVEL, got)
        blocks = got["by_state_rev"]
        self.assertEqual(list(blocks), [S3, S5])
        # a128-s3: KR X 09:15(비신호 current · 신호 initial) + US Y. a128-s5: KR X 09:30 만(current 신호)
        self.assertEqual({k: v["paired_stockdays"] for k, v in blocks.items()}, {S3: 2, S5: 1})
        self.assertIn("KR/current/non-signal/미분류", blocks[S3]["groups"])
        self.assertIn("KR/current/signal/미분류", blocks[S5]["groups"])
        self.assertNotIn("US/current/signal/미분류", blocks[S5]["groups"])
        self.assertEqual(got["rejected_pair_groups"], 0)

    def test_absent_state_rev_is_its_own_block(self):
        got = self.run_revs((None, "a128-s3", "a128-s3"))
        self.assertEqual(list(got["by_state_rev"]), ["|initial-fields-v1", S3])

    def test_blocks_are_sorted_whatever_the_insertion_order(self):
        # 첫 짝이 a128-s5 라 dict 삽입 순서는 s5 → s3 — 정렬이 빠지면 순서가 뒤집힘(적대 리뷰 1차 G-c)
        got = self.run_revs(("a128-s5", "a128-s3", "a128-s3"))
        self.assertEqual(list(got["by_state_rev"]), [S3, S5])

    def test_absent_initial_state_rev_is_its_own_block(self):
        # initial 행에 state_rev 가 없으면 빈 값 — 판본 짝이 둘이면 "a128-s3|" 블록이 따로 생김(gstack #6)
        got = self.run_revs(("a128-s3",) * 3, (None, "initial-fields-v1", "initial-fields-v1"))
        self.assertEqual(list(got["by_state_rev"]), ["a128-s3|", S3])

    def test_unusable_state_rev_exits_naming_the_value(self):
        # "|" 가 든 값은 "<c>|<i>" 열쇠를 모호하게 하고, 문자열이 아닌 값은 이을 수 없음 — 집계 없이 값을 밝혀 멈춤(gstack #2)
        for revs, want in ((("a|b", "a128-s3", "a128-s3"), "'a|b'"), ((["a128-s3"], "a128-s3", "a128-s3"), "['a128-s3']")):
            with self.assertRaises(SystemExit) as cm:
                self.run_revs(revs)
            self.assertIn(want, str(cm.exception.code), revs)
        with self.assertRaises(SystemExit) as cm:
            self.run_revs(("a128-s3",) * 3, ("initial|x", "initial-fields-v1", "initial-fields-v1"))
        self.assertIn("'initial|x'", str(cm.exception.code))

    def test_initial_state_revs_are_reported_apart(self):
        # current 가 모두 a128-s5 여도 initial 판본(v1 · v2)이 다르면 따로 셈(적대 리뷰 1차 F1)
        got = self.run_revs(("a128-s5",) * 3, ("initial-fields-v2", "initial-fields-v1", "initial-fields-v1"))
        self.assertEqual(set(got) - {"by_state_rev"}, LEDGER_LEVEL, got)
        self.assertEqual({k: v["paired_stockdays"] for k, v in got["by_state_rev"].items()},
                         {"a128-s5|initial-fields-v1": 2, "a128-s5|initial-fields-v2": 1})


if __name__ == "__main__":
    unittest.main()
