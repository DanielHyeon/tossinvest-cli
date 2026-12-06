#!/usr/bin/env python3
"""Read-only paired profile evaluation; no preregistered verdict is changed."""
import argparse
import collections
import hashlib
import importlib.util
import json
import os
import pathlib
import statistics
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
SPEC = importlib.util.spec_from_file_location("prereg_eval", ROOT / "openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py")
prereg = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(prereg)


def evaluate(ledger, states_dir, types=None):
    types = types or {}
    rows, labels, sources = [], {}, set()
    with open(ledger, encoding="utf-8") as f:
        for line in f:
            if not line.strip():
                continue
            r = json.loads(line)
            if r.get("cohort") and r.get("source_state_digest"):
                sources.add(r["source_state_digest"].split(":", 1)[-1])
            if r.get("kind") == "judgment" and r.get("question_id") == prereg.J2 and r.get("input_profile") in ("current", "initial"):
                rows.append(r)
            elif r.get("kind") == "label":
                labels[r["judgment_id"]] = r.get("realized_return")
    loaded_states, unreadable = prereg.load_states(states_dir)
    def valid_digest(value):
        raw_digest = value.removeprefix("sha256:") if isinstance(value, str) and value.startswith("sha256:") else (value if isinstance(value, str) and len(value) == 64 else "")
        if len(raw_digest) != 64 or any(c not in "0123456789abcdef" for c in raw_digest):
            return False
        try:
            data = (pathlib.Path(states_dir) / (raw_digest + ".json")).read_bytes()
        except (FileNotFoundError, OSError):
            return False
        if data.endswith(b"\n"):
            data = data[:-1]
        return hashlib.sha256(data).hexdigest() == raw_digest
    all_states = {k:v for k,v in loaded_states.items() if valid_digest(k)}
    source_states = {k: v for k, v in all_states.items() if k in sources}
    bars = prereg.build_bars(source_states)
    grouped = collections.defaultdict(lambda: collections.defaultdict(list))
    invalid_rows = 0
    for r in rows:
        required = ("cohort", "source_state_digest", "state_digest", "market", "symbol", "at", "question_id", "question_rev", "question_digest", "model_requested", "model_answered")
        if any(not r.get(k) for k in required) or not r.get("horizon_minutes", 0) > 0 or not r.get("base_price", 0) > 0 or not str(r.get("source_state_digest", "")).startswith("sha256:") or not str(r.get("state_digest", "")).startswith("sha256:") or (r.get("market") == "US" and r.get("horizon_minutes") != 60) or not valid_digest(r.get("source_state_digest")) or not valid_digest(r.get("state_digest")):
            invalid_rows += 1
            continue
        key = tuple(r.get(k) for k in ("cohort", "source_state_digest", "market", "symbol", "at", "question_id", "question_rev", "question_digest", "model_requested", "model_answered", "horizon_minutes", "base_price"))
        grouped[key][r["input_profile"]].append(r)
    # 짝은 (current 행, initial 행) state_rev 짝(없으면 빈 값)으로 나눠 주식-일에 모음 — 판본이 다른 짝을 한 집계로 섞지 않음(a232 design D1)
    by_rev = collections.defaultdict(lambda: collections.defaultdict(list))
    rejected = 0
    for pair in grouped.values():
        if len(pair["current"]) != 1 or len(pair["initial"]) != 1:
            rejected += 1
            continue
        a, b = pair["current"][0], pair["initial"][0]
        j = {"at": prereg.parse_at(a["at"]), "market": a["market"], "symbol": a["symbol"], "digest": a["state_digest"].split(":", 1)[-1]}
        if prereg.in_window(j, all_states) is not True:
            continue
        by_rev[(pair_rev(a.get("state_rev") or ""), pair_rev(b.get("state_rev") or ""))][prereg.stockday(j)].append((j["at"], a, b))
    ledger_level = {"rejected_pair_groups": rejected, "invalid_rows": invalid_rows, "missing_source_states": len(sources - set(source_states)), "unreadable_states": unreadable}
    # 판본 짝이 하나 이하면 편집 전과 같은 결과(design D2), 둘 이상이면 (current, initial) 순 블록만 — 판본을 합친 집계 키는 맨 위에 없음.
    # 블록 열쇠는 "<current>|<initial>" 문자열(JSON 열쇠라 튜플 불가), 정렬은 튜플로 함
    if len(by_rev) <= 1:
        return {**summarize_pairs(next(iter(by_rev.values()), {}), bars, labels, types), **ledger_level}
    return {**ledger_level, "by_state_rev": {"|".join(rev): summarize_pairs(stockdays, bars, labels, types) for rev, stockdays in sorted(by_rev.items())}}


def pair_rev(value):
    """묶음 열쇠에 쓸 state_rev 를 돌려줌. 문자열이 아니거나 '|' 가 들면 값을 밝혀 종료함(gstack #2).

    by_state_rev 열쇠가 "<current>|<initial>" 이라 '|' 가 든 값은 두 짝을 같은 열쇠로 만들 수 있고, 비문자열은 이을 수 없음.
    거짓으로 평가되는 값은 호출자가 이미 "" 로 바꿈(design Risks N2).
    """
    if not isinstance(value, str) or "|" in value:
        sys.exit(f"profile_eval: state_rev {value!r} 는 묶음 열쇠로 쓸 수 없음(문자열이 아니거나 '|' 포함) — 집계하지 않음")
    return value


def summarize_pairs(stockdays, bars, labels, types):
    """주식-일별 짝 후보로 시장 · 프로필 · 신호 · 유형 집계를 만듦(편집 전 evaluate 의 하류를 그대로 옮김 — 판본마다 같은 계산)."""
    groups = collections.defaultdict(list)
    missing = collections.Counter()
    us_entry_time_difference_stockdays = 0
    for sd, candidates in sorted(stockdays.items()):
        candidates.sort(key=lambda x: x[0])
        market, date, symbol = sd
        kind = prereg.d2_type(symbol, types)
        if market == "US":
            chosen_times = []
            for index in (1, 2):
                flagged = [candidate for candidate in candidates if float(candidate[index]["p"]) >= prereg.P_STRONG]
                chosen_times.append((flagged[0] if flagged else candidates[0])[0])
            us_entry_time_difference_stockdays += chosen_times[0] != chosen_times[1]
        for profile, index in (("current", 1), ("initial", 2)):
            flagged = [candidate for candidate in candidates if float(candidate[index]["p"]) >= prereg.P_STRONG]
            chosen = flagged[0] if flagged else candidates[0]
            a, b = chosen[1], chosen[2]
            if market == "KR":
                ret, why = prereg.kr_trade(bars.get(sd, {}))
            else:
                ra, rb = labels.get(a["id"]), labels.get(b["id"])
                if ra is None or rb is None or ra != rb:
                    ret, why = None, "shared_label_missing_or_mismatch"
                else:
                    ret, why = float(ra), None
            if ret is None:
                missing[profile + ":" + why] += 1
                continue
            side = "signal" if flagged else "non-signal"
            groups[(market, profile, side, kind, date)].append(ret)
    result = {"us_selection_rule": "first flagged observation per profile, otherwise first paired observation; same-observation labels are shared", "us_entry_time_difference_stockdays": us_entry_time_difference_stockdays, "paired_stockdays": len(stockdays), "price_missing": dict(missing), "groups": {}}
    summaries = collections.defaultdict(list)
    for (market, profile, side, kind, date), values in groups.items():
        summaries[(market, profile, side, kind)].append((date, statistics.fmean(values), len(values)))
    for (market, profile, side, kind), daily in sorted(summaries.items()):
        gross = statistics.fmean(v for _, v, _ in daily)
        result["groups"]["/".join((market, profile, side, kind))] = {"stockdays": sum(n for _, _, n in daily), "dates": len(daily), "gross_date_equal": gross, "net_date_equal": gross - prereg.COST_RT[market], "gross_stockday_equal": sum(v*n for _, v, n in daily) / sum(n for _, _, n in daily), "net_stockday_equal": sum(v*n for _, v, n in daily) / sum(n for _, _, n in daily) - prereg.COST_RT[market]}
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("ledger")
    p.add_argument("--states", required=True)
    p.add_argument("--types", help="optional security-types.json")
    args = p.parse_args()
    types = {}
    if args.types:
        with open(args.types, encoding="utf-8") as f:
            raw = json.load(f)
        types = raw.get("types", raw)
    print(json.dumps(evaluate(args.ledger, args.states, types), ensure_ascii=False, indent=2, sort_keys=True))

if __name__ == "__main__":
    main()
