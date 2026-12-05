#!/usr/bin/env python3
"""a231 재빌드 선행 조건 (c) — US state 의 daily.last_prior_bar_at 이 관측일 현지(ET) 자정의 UTC 시각인지 셈(읽기 전용).

EST(2026-11-02 뒤) 관측만 셈: 오늘 봉이 05:00Z(= ET 자정)로 찍히면 localDayStart 경계가 그대로 맞고,
04:00Z 고정이면 경계 재설계가 필요함. 개수 · 시각만 출력 — 가격 · 수량 · 계좌 값은 출력하지 않음.
입력: 인자로 준 states 폴더들. 인자가 없으면 primary checkout(git common dir 의 부모)의 a128 운영 원장 두 폴더를 씀.
"""
import collections
import datetime as dt
import json
import pathlib
import subprocess
import sys
from zoneinfo import ZoneInfo

ET = ZoneInfo("America/New_York")
EST_FROM = dt.date(2026, 11, 2)  # 2026-11-01 서머타임 종료 뒤 첫 거래일
A128 = "openspec/changes/a128-jev-shadow-judgment-probe/analysis"


def default_dirs():
    # 운영 원장은 primary checkout 에만 쌓이므로 연결 worktree 가 아니라 git common dir 의 부모를 씀(절대경로 고정 금지).
    common = subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse",
                             "--path-format=absolute", "--git-common-dir"],
                            capture_output=True, text=True, check=True).stdout.strip()
    primary = pathlib.Path(common).parent
    return [primary / A128 / "shadow-ledger/states", primary / A128 / "shadow-ledger-compare/states"]


def main():
    dirs = [pathlib.Path(a) for a in sys.argv[1:]] or default_dirs()
    out = collections.Counter()
    days = collections.defaultdict(collections.Counter)
    for d in dirs:
        if not d.is_dir():
            sys.exit(f"입력 폴더 없음: {d}")  # 빈 표본이 통과로 읽히지 않게 멈춤
        print("input", d, "files", sum(1 for _ in d.glob("*.json")))
        for p in d.glob("*.json"):
            try:
                s = json.loads(p.read_bytes())
            except Exception:
                out["unreadable"] += 1
                continue
            if s.get("market") != "US":
                continue
            obs = s.get("observed_at")
            lp = (s.get("daily") or {}).get("last_prior_bar_at")
            if not obs:
                out["no_observed_at"] += 1
                continue
            od = dt.datetime.fromisoformat(obs.replace("Z", "+00:00")).astimezone(ET).date()
            if od < EST_FROM:
                continue
            if not lp:
                out["no_daily"] += 1
                continue
            b = dt.datetime.fromisoformat(lp.replace("Z", "+00:00"))
            mid = dt.datetime(od.year, od.month, od.day, tzinfo=ET).astimezone(dt.timezone.utc)
            if b == mid:
                kind = "today_local_midnight"
            elif b == mid.replace(hour=4):
                kind = "today_04Z_fixed"
            elif b < mid.replace(hour=4):
                kind = "before_today"
            else:
                kind = "other"
            out[kind] += 1
            days[str(od)][kind + "@" + b.strftime("%H:%MZ")] += 1
    print(dict(out))
    for k in sorted(days):
        print(k, dict(days[k]))


if __name__ == "__main__":
    main()
