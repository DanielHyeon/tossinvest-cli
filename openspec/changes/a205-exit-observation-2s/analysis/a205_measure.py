#!/usr/bin/env python3
"""a205 배포 뒤 관측 하네스 — 운영 저널을 `?mode=ro` 로만 열고 집계만 출력함(tasks 4.2).

사용:
  python3 -I a205_measure.py cadence [초=40]      # exit_states.last_observed_at 을 0.25s 마다 읽어 갱신 간격 분포
  python3 -I a205_measure.py growth [KST시작일=2026-11-24]  # journal.db 크기 · 페이지 · WAL, exit_events KST 일별 행, 압축 행 구성

저널 경로는 TOSSOS_JOURNAL(기본 ~/.config/tossctl/journal.db). 쓰기 · 사본 · VACUUM 0.
출력에는 계좌 · 종목 · 수량 · 금액 · 가격 · 주문/포지션 id 가 없음(건수 · 바이트 · 시각 · 사유 코드 · 분포만).
"""
import datetime as dt
import os
import sqlite3
import statistics
import sys
import time

HOOK_ACTIONS = ("PROPOSAL_REFUSED", "PROPOSAL_CANCELLED", "PROPOSAL_FILLED", "OPENED", "COMPLETED", "ADJUSTMENT_CLOSED")
JSON_LEN = ("length(coalesce(saved_snapshot_json,''))+length(coalesce(recomputed_snapshot_json,''))"
            "+length(coalesce(effective_snapshot_json,''))")
KST = "'+9 hours'"


def journal_path() -> str:
    return os.path.expanduser(os.environ.get("TOSSOS_JOURNAL", "~/.config/tossctl/journal.db"))


def connect() -> sqlite3.Connection:
    # 읽기 전용 URI 로만 엶 — 운영 저널 쓰기 금지
    return sqlite3.connect("file:" + journal_path() + "?mode=ro", uri=True)


def parse_ts(s: str) -> float:
    # 나노초 RFC3339(…ss.fffffffffZ)를 마이크로초로 잘라 epoch 초로 변환함
    head, _, frac = s.rstrip("Z").partition(".")
    return dt.datetime.fromisoformat(head + "." + (frac + "000000")[:6]).replace(tzinfo=dt.timezone.utc).timestamp()


def pct(xs, p):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(round(p * (len(xs) - 1))))]


def cadence(seconds: float) -> None:
    c = connect()
    last = {}       # 행 키 → 마지막으로 본 값(키는 출력하지 않음)
    changed = set()
    gaps = []
    end = time.monotonic() + seconds
    started = dt.datetime.now().astimezone().isoformat(timespec="seconds")
    while time.monotonic() < end:
        for key, v in c.execute("SELECT position_id, last_observed_at FROM exit_states WHERE last_observed_at IS NOT NULL"):
            prev = last.get(key)
            if prev is not None and v != prev:
                changed.add(key)
                gaps.append(parse_ts(v) - parse_ts(prev))
            last[key] = v
        time.sleep(0.25)
    print(f"cadence start={started} poll=0.25s window={seconds:g}s rows_seen={len(last)} rows_changed={len(changed)} gaps={len(gaps)}")
    if gaps:
        print(f"gap_s min={min(gaps):.2f} p50={statistics.median(gaps):.2f} p90={pct(gaps, 0.9):.2f} max={max(gaps):.2f}")


def growth(start_day: str) -> None:
    p = journal_path()
    c = connect()
    q = lambda sql, *a: c.execute(sql, a).fetchall()
    wal = p + "-wal"
    print(f"measured_at={dt.datetime.now().astimezone().isoformat(timespec='seconds')}")
    print(f"db_bytes={os.path.getsize(p)} wal_bytes={os.path.getsize(wal) if os.path.exists(wal) else 0} "
          f"page_count={q('PRAGMA page_count')[0][0]} page_size={q('PRAGMA page_size')[0][0]} freelist={q('PRAGMA freelist_count')[0][0]}")
    print("## exit_events rows per KST day")
    for d, n in q(f"SELECT date(created_at,{KST}), count(*) FROM exit_events WHERE date(created_at,{KST}) >= ? GROUP BY 1 ORDER BY 1", start_day):
        print(f"{d} {n}")
    today = q(f"SELECT max(date(created_at,{KST})) FROM exit_events")[0][0]
    print(f"## {today} (KST) action x effective_source: rows · json_bytes")
    for a, s, n, b in q(f"""SELECT coalesce(action,'(none)'), coalesce(effective_source,'-'), count(*), sum({JSON_LEN})
                            FROM exit_events WHERE date(created_at,{KST}) = ? GROUP BY 1,2 ORDER BY 3 DESC""", today):
        print(f"{a} {s} {n} {b}")
    print(f"## {today} compressed rows (recomputed_repeat) by action x last PLACE reason_code")
    for a, r, n in q(f"""SELECT e.action, coalesce(m.reason_code,'(none)'), count(*) FROM exit_events e
                         LEFT JOIN mutation_attempts m ON m.intent_id=e.proposed_intent_id AND m.kind='PLACE'
                          AND m.attempt_no=(SELECT max(attempt_no) FROM mutation_attempts x WHERE x.intent_id=m.intent_id AND x.kind='PLACE')
                         WHERE e.effective_source='recomputed_repeat' AND date(e.created_at,{KST}) = ?
                         GROUP BY 1,2 ORDER BY 3 DESC""", today):
        print(f"{a} {r} {n}")
    for a, lo, hi, npos in q(f"""SELECT action, time(min(created_at),{KST}), time(max(created_at),{KST}), count(DISTINCT position_id)
                                 FROM exit_events WHERE effective_source='recomputed_repeat' AND date(created_at,{KST}) = ? GROUP BY 1""", today):
        print(f"window_kst {a} {lo}~{hi} positions={npos}")
    # 압축 행 바로 앞의 같은 포지션 무장 행(훅 행 제외)이 같은 action 인지 — 같은 조건 연속 구간에만 생기는지의 근사 대조
    hooks = ",".join(f"'{h}'" for h in HOOK_ACTIONS)
    bad = q(f"""SELECT count(*) FROM exit_events e WHERE e.effective_source='recomputed_repeat' AND date(e.created_at,{KST}) = ?
                AND coalesce((SELECT p.action FROM exit_events p WHERE p.position_id=e.position_id AND p.id<e.id
                              AND p.action IS NOT NULL AND p.action NOT IN ({hooks}) ORDER BY p.id DESC LIMIT 1),'') <> e.action""", today)[0][0]
    print(f"compressed_rows_whose_previous_arming_row_differs={bad}")
    n, b = q(f"""SELECT count(*), sum(j) FROM (SELECT {JSON_LEN} j FROM exit_events
                 WHERE effective_source='recomputed' ORDER BY id DESC LIMIT 100)""")[0]
    print(f"latest_{n}_uncompressed_recomputed_rows json_bytes={b} per_row={b / n:.0f}" if n else "no recomputed rows")


def main() -> None:
    if len(sys.argv) < 2 or sys.argv[1] not in ("cadence", "growth"):
        sys.exit(__doc__)
    if sys.argv[1] == "cadence":
        cadence(float(sys.argv[2]) if len(sys.argv) > 2 else 40.0)
    else:
        growth(sys.argv[2] if len(sys.argv) > 2 else "2026-11-24")


if __name__ == "__main__":
    main()
