#!/usr/bin/env python3
"""a231 2.2 — 커밋된 a128 state 영수증에서 직전 일봉 시각과 관측 현지 날짜의 관계를 셈(읽기 전용).

입력: git 이 추적하는 a128 analysis/shadow-ledger/states/*.json(작업 트리 파일이 아니라 git 목록 기준).
출력: 시장별 분류 개수 · 관측일 목록 · 월요일 관측의 직전 봉 요일 · 지수 직전 종가 정합(WTS 주요 지수 대조).
가격 · 수량 · 계좌 값은 출력하지 않음 — 개수 · 날짜 · 요일만.
"""
import collections
import json
import pathlib
import subprocess
import sys
from datetime import datetime
from zoneinfo import ZoneInfo

# 저장소 루트를 이 파일 위치에서 유도(절대경로 고정 금지).
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
STATES = "openspec/changes/a128-jev-shadow-judgment-probe/analysis/shadow-ledger/states"
TZ = {"KR": ZoneInfo("Asia/Seoul"), "US": ZoneInfo("America/New_York")}
# 지수 오늘 등락(state indices.change_today_pct)과 WTS 주요 지수(change_pct_vs_base)의 대조 쌍(KR 만 지수 블록이 있음).
WTS_CODE = {"KOSPI": "KGG01P", "KOSDAQ": "QGG01P"}
INDEX_TOL_PCT = 0.1  # 두 출처의 시각 차(같은 사이클 안 수 초)로 나는 차이를 허용하는 폭(퍼센트포인트)


def parse(raw):
    return datetime.fromisoformat(raw.replace("Z", "+00:00"))


def main():
    files = subprocess.run(["git", "-C", str(ROOT), "ls-files", STATES], capture_output=True, text=True, check=True).stdout.split()
    if not files:
        sys.exit("no tracked state files under " + STATES)
    kinds = collections.Counter()
    obs_days = collections.defaultdict(set)
    monday = collections.Counter()
    bar_clock = collections.Counter()
    idx = collections.Counter()
    idx_by_day = collections.Counter()
    idx_zero = collections.Counter()
    for rel in files:
        state = json.loads((ROOT / rel).read_bytes())
        market = state["market"]
        loc = TZ[market]
        observed = parse(state["observed_at"]).astimezone(loc)
        obs_days[market].add(observed.date().isoformat())
        daily = state.get("daily")
        if daily is None:
            kinds[(market, "daily_absent")] += 1
        elif not daily.get("last_prior_bar_at"):
            kinds[(market, "no_prior_bar")] += 1
        else:
            bar = parse(daily["last_prior_bar_at"]).astimezone(loc)
            bar_clock[(market, bar.strftime("%H:%M:%S"), bar.strftime("%z"))] += 1
            if bar.date() == observed.date():
                rel_day = "same_local_date"
            elif bar.date() < observed.date():
                rel_day = "earlier_local_date"
            else:
                rel_day = "later_local_date"
            kinds[(market, rel_day)] += 1
            if observed.weekday() == 0:
                monday[(market, "obs_mon", "bar_" + bar.strftime("%a"), rel_day)] += 1
        context = state.get("market_context") or {}
        wts = {m.get("code"): m for m in context.get("major_indices") or []}
        for index in context.get("indices") or []:
            mine, other = index.get("change_today_pct"), wts.get(WTS_CODE.get(index["symbol"]), {}).get("change_pct_vs_base")
            if mine is None or other is None:
                idx[(market, index["symbol"], "not_comparable")] += 1
            elif abs(mine - other) <= INDEX_TOL_PCT:
                idx[(market, index["symbol"], "agrees_with_wts_within_%.1fpp" % INDEX_TOL_PCT)] += 1
                idx_by_day[(market, observed.date().isoformat(), index["symbol"], "agrees")] += 1
            else:
                idx[(market, index["symbol"], "differs_from_wts")] += 1
                idx_by_day[(market, observed.date().isoformat(), index["symbol"], "differs")] += 1
            # 결함 서명: 직전 종가 = 같은 사이클의 현재가(오늘 부분 봉을 직전으로 읽고 그 봉이 방금 캐시됨)면 정확히 0.
            if mine == 0 and other is not None and abs(other) > 0.3:
                idx_zero[(market, observed.strftime("%Y-%m-%d %a %H:%M"), index["symbol"])] += 1
    print("tracked_state_files", len(files))
    for market in sorted(obs_days):
        days = sorted(obs_days[market])
        print(f"{market} observation_local_dates {len(days)}: {' '.join(days)}")
    print("# daily.last_prior_bar_at vs observation local date")
    for key in sorted(kinds):
        print(*key, kinds[key])
    print("# local clock of last_prior_bar_at (market tz)")
    for key in sorted(bar_clock):
        print(*key, bar_clock[key])
    print("# Monday observations: weekday of last_prior_bar_at")
    for key in sorted(monday):
        print(*key, monday[key])
    print("# index change_today_pct vs WTS major index change_pct_vs_base")
    for key in sorted(idx):
        print(*key, idx[key])
    print("# index agreement by observation local date")
    for key in sorted(idx_by_day):
        print(*key, idx_by_day[key])
    print("# index defect signature: change_today_pct == 0 exactly while WTS |change| > 0.3pp")
    for key in sorted(idx_zero):
        print(*key, idx_zero[key])


if __name__ == "__main__":
    main()
