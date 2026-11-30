#!/usr/bin/env python3
"""a205 배포 뒤 관측 하네스 — 운영 저널을 `?mode=ro` 로 열고 집계만 출력함(tasks 4.2).

사용:
  python3 -I a205_measure.py cadence [초=40]      # exit_states.last_observed_at 을 0.25s 마다 읽어 갱신 간격 분포
  python3 -I a205_measure.py growth [KST시작일=2026-11-24]  # journal.db 크기 · 페이지 · WAL, exit_events KST 일별 행, 압축 행 구성 · a207 D2 술어 대조
  python3 -I a205_measure.py wal [표본수=1] [간격초=60]     # db mtime · -shm 헤더(mxFrame · nBackfill) · WAL 헤더 checkpoint 순번 — checkpoint · WAL 재시작 증거
  python3 -I a205_measure.py places <UTC시작> <UTC끝>        # 구간 안 PLACE 시도 수(사유 코드별)
  python3 -I a205_measure.py unblock                         # engine.log 의 exit.proposal_unblocked 건수 · 시각 · 본문 수치 필드와 원장 거절 구간 대조

경로: 저널 TOSSOS_JOURNAL(기본 ~/.config/tossctl/journal.db), 엔진 로그 TOSSOS_ENGINE_LOG(기본 ~/.config/tossctl/engine.log). 경로 문자열은 출력하지 않음.

닿는 범위(「쓰기 0」이 아님): 내용 쓰기 · 사본 · VACUUM 은 0 이지만, `mode=ro` 연결도 WAL 모드에서는 `-shm` 의 읽기 표지(read-mark)를 갱신함.
그래서 `-wal` · `-shm` 이 둘 다 있고 저널 소유 uid 가 이 프로세스 uid 와 같을 때만 저널을 엶(없으면 SQLite 가 새로 만들 수 있고, 다른 uid 로 만들면
엔진이 그 파일을 못 쓸 수 있음) — 엔진과 같은 uid 로만 돌릴 것. `wal` 은 `-shm` · `-wal` 앞 136 · 32 바이트를 open(…, 'rb') 로만 읽음(잠금 0).
출력에는 계좌 · 종목 · 수량 · 금액 · 가격 · 주문/포지션 id · 로그 원문 줄이 없음(건수 · 바이트 · 시각 · 사유 코드 · action · 분포만).
"""
import datetime as dt
import json
import os
import pathlib
import re
import sqlite3
import struct
import statistics
import sys
import time

# 생산 a207HookActions(internal/journal/a207_compact_evidence.go:16-17)와 같은 목록
HOOK_ACTIONS = ("OPENED", "READOPTED", "PROPOSAL_REFUSED", "PROPOSAL_CANCELLED", "PROPOSAL_FILLED", "COMPLETED", "ADJUSTMENT_CLOSED")
HOOKS_SQL = ",".join(f"'{h}'" for h in HOOK_ACTIONS)
JSON_LEN = ("length(coalesce(saved_snapshot_json,''))+length(coalesce(recomputed_snapshot_json,''))"
            "+length(coalesce(effective_snapshot_json,''))")
KST = "'+9 hours'"
# 행 e 의 직전 무장 행 id — 생산 repeatsARefusedArmTx 의 prev 부분질의와 같은 거름(intent 있음 · 훅 아님), 시점은 e 앞
PREV_ARM = f"""(SELECT x.id FROM exit_events x WHERE x.position_id = e.position_id AND x.id < e.id
                AND coalesce(x.proposed_intent_id,'') <> '' AND coalesce(x.action,'') NOT IN ({HOOKS_SQL})
                ORDER BY x.id DESC LIMIT 1)"""
# 생산 술어(a207_compact_evidence.go:27-47)를 행 e 의 저장값(세대 · action · 수준)에 대어 봄. 해제 훅은 e 보다 앞선 행만(판정 시점 재현)
D2_HOLDS = """(p.id IS NOT NULL AND p.decision_id IS NOT NULL
               AND coalesce(p.lifecycle_generation,1) = coalesce(e.lifecycle_generation,1) AND p.action = e.action
               AND coalesce(p.level_after,'') = coalesce(e.level_after,'')
               AND EXISTS (SELECT 1 FROM exit_events h WHERE h.proposed_intent_id = p.proposed_intent_id AND h.id < e.id
                           AND h.action IN ('PROPOSAL_REFUSED','PROPOSAL_CANCELLED')))"""
LAST_PLACE_REASON = """(SELECT m.reason_code FROM mutation_attempts m WHERE m.intent_id = {col} AND m.kind='PLACE'
                        ORDER BY m.attempt_no DESC LIMIT 1)"""


def journal_path() -> str:
    return os.path.expanduser(os.environ.get("TOSSOS_JOURNAL", "~/.config/tossctl/journal.db"))


def journal_uri() -> str:
    # 경로를 퍼센트 인코딩한 file URI 로 만듦 — 경로 속 `?` `#` 이 `?mode=rw` 같은 질의 인자로 읽히지 않게 함
    return pathlib.Path(journal_path()).resolve().as_uri() + "?mode=ro"


def connect() -> sqlite3.Connection:
    # 읽기 전용 URI 로만 엶 — 내용 쓰기 금지(자체 점검 a205_measure_uri_check.py 가 이 함수를 잼)
    return sqlite3.connect(journal_uri(), uri=True)


def open_journal() -> sqlite3.Connection:
    # 운영 저널 전용 입구: -wal · -shm 이 있고 소유 uid 가 같을 때만 엶(docstring 「닿는 범위」)
    p = journal_path()
    for suffix in ("-wal", "-shm"):
        if not os.path.exists(p + suffix):
            sys.exit(f"refuse: journal{suffix} is missing — opening would create it")
    if os.stat(p).st_uid != os.getuid():
        sys.exit("refuse: run as the journal owner's uid (the engine's uid)")
    return connect()


def parse_ts(s: str) -> float:
    # RFC3339(…ss[.fffffffff]Z)를 마이크로초로 잘라 epoch 초로 변환함
    head, _, frac = s.rstrip("Z").partition(".")
    return dt.datetime.fromisoformat(head + "." + (frac + "000000")[:6]).replace(tzinfo=dt.timezone.utc).timestamp()


def kst(s: str) -> str:
    return dt.datetime.fromtimestamp(parse_ts(s), dt.timezone(dt.timedelta(hours=9))).strftime("%H:%M:%S")


def pct(xs, p):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(round(p * (len(xs) - 1))))]


def now() -> str:
    return dt.datetime.now().astimezone().isoformat(timespec="seconds")


def cadence(seconds: float) -> None:
    c = open_journal()
    last = {}       # 행 키 → 마지막으로 본 값(키는 출력하지 않음)
    changed = set()
    gaps = []
    end = time.monotonic() + seconds
    started = now()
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
    c = open_journal()
    q = lambda sql, *a: c.execute(sql, a).fetchall()
    print(f"measured_at={now()}")
    print(f"db_bytes={os.path.getsize(p)} wal_bytes={os.path.getsize(p + '-wal')} "
          f"page_count={q('PRAGMA page_count')[0][0]} page_size={q('PRAGMA page_size')[0][0]} freelist={q('PRAGMA freelist_count')[0][0]}")
    max_day = q(f"SELECT max(date(created_at,{KST})) FROM exit_events")[0][0]
    if max_day is None:
        print("exit_events is empty — nothing to aggregate")
        return
    print(f"## exit_events rows per KST day (0 행인 날 포함; 저널 최대 날짜 {max_day} 는 measured_at 까지의 부분일)")
    per_day = dict(q(f"SELECT date(created_at,{KST}), count(*) FROM exit_events WHERE date(created_at,{KST}) >= ? GROUP BY 1", start_day))
    d = dt.date.fromisoformat(start_day)
    while d.isoformat() <= max_day:
        print(f"{d.isoformat()} {per_day.get(d.isoformat(), 0)}")
        d += dt.timedelta(days=1)
    day = f"date(e.created_at,{KST}) = ?"
    print(f"## max_day {max_day} (KST, 부분일) action x effective_source: rows · json_bytes · first~last KST")
    for a, s, n, b, lo, hi in q(f"""SELECT coalesce(e.action,'(none)'), coalesce(e.effective_source,'-'), count(*), sum({JSON_LEN}),
                                    min(e.created_at), max(e.created_at) FROM exit_events e WHERE {day} GROUP BY 1,2 ORDER BY 3 DESC""", max_day):
        print(f"{a} {s} {n} {b} {kst(lo)}~{kst(hi)}")
    print("## compressed rows (recomputed_repeat) by action x reason_code of the row's own PLACE (its proposed_intent_id, last attempt)")
    for a, r, n in q(f"""SELECT e.action, coalesce({LAST_PLACE_REASON.format(col='e.proposed_intent_id')},'(none)'), count(*)
                         FROM exit_events e WHERE e.effective_source='recomputed_repeat' AND {day} GROUP BY 1,2 ORDER BY 3 DESC""", max_day):
        print(f"{a} {r} {n}")
    for a, npos in q(f"""SELECT e.action, count(DISTINCT e.position_id) FROM exit_events e
                         WHERE e.effective_source='recomputed_repeat' AND {day} GROUP BY 1""", max_day):
        print(f"compressed_positions {a} {npos}")
    print("## compressed rows by action x reason_code of the previous arming row's own PLACE (the refusal it repeats)")
    for a, r, n in q(f"""SELECT e.action, coalesce({LAST_PLACE_REASON.format(col='p.proposed_intent_id')},'(none)'), count(*)
                         FROM exit_events e JOIN exit_events p ON p.id = {PREV_ARM}
                         WHERE e.effective_source='recomputed_repeat' AND {day} GROUP BY 1,2 ORDER BY 3 DESC""", max_day):
        print(f"{a} {r} {n}")
    for a, ts in q(f"""SELECT action, group_concat(t, ' ') FROM (SELECT e.action, time(e.created_at,{KST}) t FROM exit_events e
                       WHERE e.effective_source='recomputed_repeat' AND {day} ORDER BY e.id) GROUP BY action HAVING count(*) <= 10""", max_day):
        print(f"times_kst {a} {ts}")
    # 두 방향: 압축 행 → 술어 참, 압축 안 된 무장 행 → 술어 거짓(참이면 압축됐어야 할 행)
    fwd_total, fwd_ok = q(f"""SELECT count(*), coalesce(sum({D2_HOLDS}),0) FROM exit_events e LEFT JOIN exit_events p ON p.id = {PREV_ARM}
                             WHERE e.effective_source='recomputed_repeat' AND {day}""", max_day)[0]
    rev_total, rev_hold = q(f"""SELECT count(*), coalesce(sum({D2_HOLDS}),0) FROM exit_events e LEFT JOIN exit_events p ON p.id = {PREV_ARM}
                               WHERE coalesce(e.effective_source,'') <> 'recomputed_repeat' AND e.action IS NOT NULL
                                 AND e.action NOT IN ({HOOKS_SQL}) AND {day}""", max_day)[0]
    print(f"d2_forward compressed_rows={fwd_total} predicate_holds={fwd_ok}")
    print(f"d2_reverse uncompressed_arming_rows={rev_total} predicate_holds={rev_hold}")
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
        mtime = dt.datetime.fromtimestamp(st.st_mtime).astimezone().isoformat(timespec="seconds")
        print(f"at={now()} db_mtime={mtime} db_bytes={st.st_size} wal_bytes={os.path.getsize(p + '-wal')} "
              f"wal_ckpt_seq={ckpt_seq} shm_iChange={i_change} mxFrame={mx_frame} nBackfill={n_backfill} nBackfillAttempted={n_attempted}",
              flush=True)


def places(lo: str, hi: str) -> None:
    c = open_journal()
    rows = c.execute("""SELECT reason_code, count(*) FROM mutation_attempts WHERE kind='PLACE' AND recorded_at >= ? AND recorded_at <= ?
                        GROUP BY 1 ORDER BY 2 DESC""", (lo, hi)).fetchall()
    print(f"## PLACE attempts {lo}~{hi}: total={sum(n for _, n in rows)}")
    for r, n in rows:
        print(f"{r or '(none)'} {n}")


# 생산 본문 형식(internal/app/engine/a207_unblock_notice.go:62-64): "<action> (단계 <level>): 이 엔진이 센 거절 <n> 회(처음 <t> · 마지막 <t>) 뒤 …"
BODY = re.compile(r"^(?P<action>[A-Z_]+) \(단계 .*\): 이 엔진이 센 거절 (?P<n>\d+) 회\(처음 (?P<first>\S+) · 마지막 (?P<last>\S+)\) 뒤")
SLACK_S = 2.0  # 엔진 시계로 찍은 거절 시각과 원장 훅 행 created_at(초 단위)의 허용 차


def unblock() -> None:
    log = os.path.expanduser(os.environ.get("TOSSOS_ENGINE_LOG", "~/.config/tossctl/engine.log"))
    folder, base = os.path.split(log)
    print(f"measured_at={now()}")
    print(f"log_files_named_{base}*={sum(1 for f in os.listdir(folder) if f.startswith(base))}")
    contains = msg_eq = drops = 0
    first_time = None
    events = []
    with open(log, "r", encoding="utf-8", errors="replace") as f:
        for line in f:
            if first_time is None:
                m = re.search(r'"time":"([^"]+)"', line)
                first_time = m.group(1) if m else None
            if '"msg":"engine.normal_alert_dropped"' in line:
                drops += 1
            if "exit.proposal_unblocked" not in line:
                continue
            contains += 1
            if '"msg":"exit.proposal_unblocked"' not in line:
                continue
            msg_eq += 1
            rec = json.loads(line)
            m = BODY.match(rec.get("detail", ""))
            events.append((rec["time"], m.group("action"), int(m.group("n")), m.group("first"), m.group("last")) if m else (rec["time"], None, None, None, None))
    print(f"first_json_time={first_time}")
    print(f"lines_containing_exit.proposal_unblocked={contains} lines_msg_eq={msg_eq} "
          f"(차이 = trigger_event 로 이 유형을 단 버림 줄 등) all_engine.normal_alert_dropped_lines={drops}")
    c = open_journal()
    refusals = {}  # 포지션 키 → 거절 · 취소 훅 시각 목록(키는 출력하지 않음)
    for pos, at in c.execute("SELECT position_id, created_at FROM exit_events WHERE action IN ('PROPOSAL_REFUSED','PROPOSAL_CANCELLED')"):
        refusals.setdefault(pos, []).append(parse_ts(at))
    accepted = {}  # 포지션 키 → 자기 PLACE 가 broker_accepted 인 무장 행 시각
    for pos, at in c.execute(f"""SELECT e.position_id, e.created_at FROM exit_events e WHERE e.action IS NOT NULL AND e.action NOT IN ({HOOKS_SQL})
                                 AND {LAST_PLACE_REASON.format(col='e.proposed_intent_id')} = 'broker_accepted'"""):
        accepted.setdefault(pos, []).append(parse_ts(at))
    print("## events: log_time · action · engine_refusals · first~last(UTC) · ledger_positions_with_equal_refusal_count_in_window · of_those_with_accepted_arm_within_2s")
    matched = set()
    for t, action, n, first, last in events:
        if n is None:
            print(f"{t} body-unparsed")
            continue
        lo, hi, at = parse_ts(first) - SLACK_S, parse_ts(last) + SLACK_S, parse_ts(t)
        cands = [p for p, ts in refusals.items() if sum(lo <= x <= hi for x in ts) == n]
        with_acc = [p for p in cands if any(abs(x - at) <= SLACK_S for x in accepted.get(p, []))]
        matched.update(with_acc)
        print(f"{t} {action} {n} {first}~{last} {len(cands)} {len(with_acc)}")
    print(f"distinct_positions_matched_by_events={len(matched)}")
    # 반대 방향: 자기 PLACE 가 수용된 무장 행 중 직전 무장 행(같은 세대)이 거절 · 취소된 것 = 해소 알림이 나갔어야 할 후보
    rows = c.execute(f"""SELECT date(e.created_at,{KST}), count(*), coalesce(sum(p.id IS NOT NULL
                             AND coalesce(p.lifecycle_generation,1) = coalesce(e.lifecycle_generation,1)
                             AND EXISTS (SELECT 1 FROM exit_events h WHERE h.proposed_intent_id = p.proposed_intent_id AND h.id < e.id
                                         AND h.action IN ('PROPOSAL_REFUSED','PROPOSAL_CANCELLED'))),0)
                         FROM exit_events e LEFT JOIN exit_events p ON p.id = {PREV_ARM}
                         WHERE e.action IS NOT NULL AND e.action NOT IN ({HOOKS_SQL})
                           AND {LAST_PLACE_REASON.format(col='e.proposed_intent_id')} = 'broker_accepted'
                           AND e.created_at >= ? GROUP BY 1 ORDER BY 1""", (first_time or "",)).fetchall()
    print("## accepted arming rows per KST day since first_json_time: accepted · previous_arm_refused_same_generation(=알림 후보)")
    for d, n, cand in rows:
        print(f"{d} {n} {cand}")


def main() -> None:
    cmds = ("cadence", "growth", "wal", "places", "unblock")
    if len(sys.argv) < 2 or sys.argv[1] not in cmds:
        sys.exit(__doc__)
    a = sys.argv[2:]
    if sys.argv[1] == "cadence":
        cadence(float(a[0]) if a else 40.0)
    elif sys.argv[1] == "growth":
        growth(a[0] if a else "2026-11-24")
    elif sys.argv[1] == "wal":
        wal(int(a[0]) if a else 1, float(a[1]) if len(a) > 1 else 60.0)
    elif sys.argv[1] == "places":
        if len(a) != 2:
            sys.exit(__doc__)
        places(a[0], a[1])
    else:
        unblock()


if __name__ == "__main__":
    main()
