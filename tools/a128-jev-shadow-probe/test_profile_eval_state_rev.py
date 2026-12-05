"""a232 P3: profile_eval 짝 집계가 current 행의 state_rev 별로 따로 셈(판본 하나면 결과 불변)."""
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
LEDGER_LEVEL = {"rejected_pair_groups", "invalid_rows", "missing_source_states", "unreadable_states"}


def fixture(root, revs):
    """KR X 두 회차 · US Y 한 회차 짝. revs[i] 는 i 번째 짝의 current state_rev(None 이면 필드 없음)."""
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
            rev = revs[i] if profile == "current" else "initial-fields-v1"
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
    def run_revs(self, revs):
        with tempfile.TemporaryDirectory() as tmp:
            return evalmod.evaluate(*fixture(pathlib.Path(tmp), revs))

    def test_single_state_rev_result_is_unchanged(self):
        for revs in (("a128-s3",) * 3, (None,) * 3, ("",) * 3):
            got = dumped(self.run_revs(revs))
            self.assertEqual(hashlib.sha256(got.encode()).hexdigest(), SINGLE_REV_SHA, (revs, got))

    def test_two_state_revs_are_reported_apart_without_a_total(self):
        got = self.run_revs(("a128-s3", "a128-s5", "a128-s3"))
        # 판본을 합친 짝 집계(paired_stockdays · groups · price_missing · US 선택 차이)는 맨 위에 없어야 함 — 판본별 블록에만
        self.assertEqual(set(got) - {"by_state_rev"}, LEDGER_LEVEL, got)
        blocks = got["by_state_rev"]
        self.assertEqual(list(blocks), ["a128-s3", "a128-s5"])
        # a128-s3: KR X 09:15(비신호 current · 신호 initial) + US Y. a128-s5: KR X 09:30 만(current 신호)
        self.assertEqual({k: v["paired_stockdays"] for k, v in blocks.items()}, {"a128-s3": 2, "a128-s5": 1})
        self.assertIn("KR/current/non-signal/미분류", blocks["a128-s3"]["groups"])
        self.assertIn("KR/current/signal/미분류", blocks["a128-s5"]["groups"])
        self.assertNotIn("US/current/signal/미분류", blocks["a128-s5"]["groups"])
        self.assertEqual(got["rejected_pair_groups"], 0)

    def test_absent_state_rev_is_its_own_block(self):
        got = self.run_revs((None, "a128-s3", "a128-s3"))
        self.assertEqual(list(got["by_state_rev"]), ["", "a128-s3"])


if __name__ == "__main__":
    unittest.main()
