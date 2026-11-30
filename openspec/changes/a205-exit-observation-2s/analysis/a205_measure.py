#!/usr/bin/env python3
"""a205 배포 뒤 관측 하네스 — 운영 저널을 `?mode=ro` 로만 열고 집계만 출력함(tasks 4.2).

사용:
  python3 -I a205_measure.py cadence [초=40]      # exit_states.last_observed_at 을 0.25s 마다 읽어 갱신 간격 분포
  python3 -I a205_measure.py growth [KST시작일=2026-11-24]  # journal.db 크기 · 페이지 · WAL, exit_events KST 일별 행, 압축 행 구성
  python3 -I a205_measure.py wal [표본수=1] [간격초=60]     # db mtime · -shm 헤더(mxFrame · nBackfill) · WAL 헤더 checkpoint 순번 — checkpoint · WAL 재시작 증거
  python3 -I a205_measure.py places <UTC시작> <UTC끝>        # 구간 안 PLACE 시도 수(사유 코드별)

저널 경로는 TOSSOS_JOURNAL(기본 ~/.config/tossctl/journal.db). 쓰기 · 사본 · VACUUM 0. -shm · -wal 은 open(…, 'rb') 로 헤더만 읽음(잠금 0).
출력에는 계좌 · 종목 · 수량 · 금액 · 가격 · 주문/포지션 id 가 없음(건수 · 바이트 · 시각 · 사유 코드 · 분포만).
"""
import datetime as dt
import os
import pathlib
import sqlite3
import struct
import statistics
import sys
import time

HOOK_ACTIONS = ("PROPOSAL_REFUSED", "PROPOSAL_CANCELLED", "PROPOSAL_FILLED", "OPENED", "COMPLETED", "ADJUSTMENT_CLOSED")
JSON_LEN = ("length(coalesce(saved_snapshot_json,''))+length(coalesce(recomputed_snapshot_json,''))"
            "+length(coalesce(effective_snapshot_json,''))")
KST = "'+9 hours'"


def journal_path() -> str:
    return os.path.expanduser(os.environ.get("TOSSOS_JOURNAL", "~/.config/tossctl/journal.db"))


def journal_uri() -> str:
    # 경로를 퍼센트 인코딩한 file URI 로 만듦 — 경로 속 `?` `#` 이 `?mode=rw` 같은 질의 인자로 읽히지 않게 함
    return pathlib.Path(journal_path()).resolve().as_uri() + "?mode=ro"


def connect() -> sqlite3.Connection:
    # 읽기 전용 URI 로만 엶 — 운영 저널 쓰기 금지
    return sqlite3.connect(journal_uri(), uri=True)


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
    print("## exit_events rows per KST day (0 행인 날 포함)")
    per_day = dict(q(f"SELECT date(created_at,{KST}), count(*) FROM exit_events WHERE date(created_at,{KST}) >= ? GROUP BY 1", start_day))
    today = q(f"SELECT max(date(created_at,{KST})) FROM exit_events")[0][0]
    d = dt.date.fromisoformat(start_day)
    while d.isoformat() <= today:
        print(f"{d.isoformat()} {per_day.get(d.isoformat(), 0)}")
        d += dt.timedelta(days=1)
    print(f"## {today} (KST) action x effective_source: rows · json_bytes")
    for a, s, n, b in q(f"""SELECT coalesce(action,'(none)'), coalesce(effective_source,'-'), count(*), sum({JSON_LEN})
                            FROM exit_events WHERE date(created_at,{KST}) = ? GROUP BY 1,2 ORDER BY 3 DESC""", today):
        print(f"{a} {s} {n} {b}")
    print(f"## {today} compressed rows (recomputed_repeat) by action x reason_code of the row's own PLACE (its proposed_intent_id, last attempt)")
    for a, r, n in q(f"""SELECT e.action, coalesce(m.reason_code,'(none)'), count(*) FROM exit_events e
                         LEFT JOIN mutation_attempts m ON m.intent_id=e.proposed_intent_id AND m.kind='PLACE'
                          AND m.attempt_no=(SELECT max(attempt_no) FROM mutation_attempts x WHERE x.intent_id=m.intent_id AND x.kind='PLACE')
                         WHERE e.effective_source='recomputed_repeat' AND date(e.created_at,{KST}) = ?
                         GROUP BY 1,2 ORDER BY 3 DESC""", today):
        print(f"{a} {r} {n}")
    for a, lo, hi, npos in q(f"""SELECT action, time(min(created_at),{KST}), time(max(created_at),{KST}), count(DISTINCT position_id)
                                 FROM exit_events WHERE effective_source='recomputed_repeat' AND date(created_at,{KST}) = ? GROUP BY 1""", today):
        print(f"window_kst {a} {lo}~{hi} positions={npos}")
    # a207 design D2 전체 술어 재현: ① 같은 포지션의 직전 무장 행(proposed_intent_id 있음 · 훅 아님) ② 그 intent 의 해제 훅(거절 · 취소)이 압축 행보다 앞에 있음
    # ①.decision_id 있음 ①의 lifecycle_generation · action · level_after 가 압축 행과 같음 — 넷을 모두 만족하는 압축 행 수를 셈
    hooks = ",".join(f"'{h}'" for h in HOOK_ACTIONS)
    total, ok = q(f"""SELECT count(*), sum(p.id IS NOT NULL AND p.decision_id IS NOT NULL
                       AND p.lifecycle_generation IS e.lifecycle_generation AND p.action = e.action AND p.level_after IS e.level_after
                       AND EXISTS (SELECT 1 FROM exit_events h WHERE h.proposed_intent_id = p.proposed_intent_id AND h.id < e.id
                                   AND h.action IN ('PROPOSAL_REFUSED','PROPOSAL_CANCELLED')))
                      FROM exit_events e
                      LEFT JOIN exit_events p ON p.id = (SELECT x.id FROM exit_events x WHERE x.position_id = e.position_id AND x.id < e.id
                                   AND x.proposed_intent_id IS NOT NULL AND x.action IS NOT NULL AND x.action NOT IN ({hooks})
                                   ORDER BY x.id DESC LIMIT 1)
                      WHERE e.effective_source='recomputed_repeat' AND date(e.created_at,{KST}) = ?""", today)[0]
    print(f"## {today} compressed rows by action x reason_code of the previous arming row's own PLACE (the refusal it repeats)")
    for a, r, n in q(f"""SELECT e.action, coalesce(m.reason_code,'(none)'), count(*) FROM exit_events e
                         JOIN exit_events p ON p.id = (SELECT x.id FROM exit_events x WHERE x.position_id = e.position_id AND x.id < e.id
                                   AND x.proposed_intent_id IS NOT NULL AND x.action IS NOT NULL AND x.action NOT IN ({hooks})
                                   ORDER BY x.id DESC LIMIT 1)
                         LEFT JOIN mutation_attempts m ON m.intent_id=p.proposed_intent_id AND m.kind='PLACE'
                          AND m.attempt_no=(SELECT max(attempt_no) FROM mutation_attempts x WHERE x.intent_id=m.intent_id AND x.kind='PLACE')
                         WHERE e.effective_source='recomputed_repeat' AND date(e.created_at,{KST}) = ? GROUP BY 1,2 ORDER BY 3 DESC""", today):
        print(f"{a} {r} {n}")
    for a, ts in q(f"""SELECT action, group_concat(t, ' ') FROM (SELECT action, time(created_at,{KST}) t FROM exit_events
                       WHERE effective_source='recomputed_repeat' AND date(created_at,{KST}) = ? ORDER BY id)
                       GROUP BY action HAVING count(*) <= 10""", today):
        print(f"times_kst {a} {ts}")
    print(f"compressed_rows={total} matching_a207_D2_key(previous arming row: refused/cancelled hook, decision_id, lifecycle_generation, action, level_after)={ok}")
    n, b = q(f"""SELECT count(*), sum(j) FROM (SELECT {JSON_LEN} j FROM exit_events
                 WHERE effective_source='recomputed' ORDER BY id DESC LIMIT 100)""")[0]
    print(f"latest_{n}_uncompressed_recomputed_rows json_bytes={b} per_row={b / n:.0f}" if n else "no recomputed rows")


def wal(samples: int, gap: float) -> None:
    # -shm 앞 136 바이트: WalIndexHdr(iChange @8 · mxFrame @16, 네이티브 바이트 순서) · WalCkptInfo(nBackfill @96 · nBackfillAttempted @128)
    # -wal 앞 32 바이트: checkpoint 순번 @12(빅엔디언) — WAL 이 처음부터 다시 쓰일 때마다 1 씩 늚
    p = journal_path()
    for i in range(samples):
        if i:
            time.sleep(gap)
        with open(p + "-shm", "rb") as f:
            shm = f.read(136)
        with open(p + "-wal", "rb") as f:
            walh = f.read(32)
        i_change, = struct.unpack_from("=I", shm, 8)
        mx_frame, = struct.unpack_from("=I", shm, 16)
        n_backfill, = struct.unpack_from("=I", shm, 96)
        n_attempted, = struct.unpack_from("=I", shm, 128)
        ckpt_seq, = struct.unpack_from(">I", walh, 12)
        st = os.stat(p)
        now = dt.datetime.now().astimezone().isoformat(timespec="seconds")
        mtime = dt.datetime.fromtimestamp(st.st_mtime).astimezone().isoformat(timespec="seconds")
        print(f"at={now} db_mtime={mtime} db_bytes={st.st_size} wal_bytes={os.path.getsize(p + '-wal')} "
              f"wal_ckpt_seq={ckpt_seq} shm_iChange={i_change} mxFrame={mx_frame} nBackfill={n_backfill} nBackfillAttempted={n_attempted}",
              flush=True)


def places(lo: str, hi: str) -> None:
    c = connect()
    rows = c.execute("""SELECT reason_code, count(*) FROM mutation_attempts WHERE kind='PLACE' AND recorded_at >= ? AND recorded_at <= ?
                        GROUP BY 1 ORDER BY 2 DESC""", (lo, hi)).fetchall()
    print(f"## PLACE attempts {lo}~{hi}: total={sum(n for _, n in rows)}")
    for r, n in rows:
        print(f"{r or '(none)'} {n}")


def main() -> None:
    if len(sys.argv) < 2 or sys.argv[1] not in ("cadence", "growth", "wal", "places"):
        sys.exit(__doc__)
    a = sys.argv[2:]
    if sys.argv[1] == "cadence":
        cadence(float(a[0]) if a else 40.0)
    elif sys.argv[1] == "growth":
        growth(a[0] if a else "2026-11-24")
    elif sys.argv[1] == "wal":
        wal(int(a[0]) if a else 1, float(a[1]) if len(a) > 1 else 60.0)
    else:
        if len(a) != 2:
            sys.exit(__doc__)
        places(a[0], a[1])


if __name__ == "__main__":
    main()
