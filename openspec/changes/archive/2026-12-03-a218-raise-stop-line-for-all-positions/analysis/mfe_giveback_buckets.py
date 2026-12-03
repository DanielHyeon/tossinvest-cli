"""a218 Q5 — 닫힌 포지션의 최고 유리폭(MFE) · 되돌림(give-back) 집계. 읽기 전용, 개수만 출력함.

실행: python3 -I <이 파일> <journal.db 경로>
  - DB 는 `file:<경로>?mode=ro` URI 로만 엶 — 쓰기 · 마이그레이션 · 파일 생성 없음.
  - 출력은 시장별 버킷 개수뿐임. 종목 · 계좌 · 가격 · 수량 · 금액 · 주문/포지션 id 는 출력하지 않음.
  - 숫자 결과는 커밋하지 않음(방법만 커밋 — a218 지시).

정의(모두 비율이라 가격 자체는 밖으로 안 나감):
  MFE%      = (exit_states.high_water / exit_states.entry_price − 1) × 100
              high_water 는 엔진 관측 표본의 최고가(관측 주기 사이에 스친 고점은 빠짐 — exit-policy spec:35).
              편입 포지션의 entry_price 는 매입 단가가 아니라 편입 시점 관측가임(design A2 manage-forward t0).
  실현%     = trade_outcomes.realized_r × trade_outcomes.initial_risk / entry_price × 100
              (비용 차감 뒤 실현 R 을 초기 주당 위험으로 환산 — 부분익절이 섞이면 수량 가중 평균 결과임)
  되돌림pp  = MFE% − 실현%
  손익 부호 = trade_outcomes.realized_pnl_after_costs 의 부호(금액은 출력 안 함)
  MFE_R     = (high_water − entry_price) / initial_risk  (RATCHET 트리거 축)
  손절 폭%  = initial_risk / entry_price × 100
  끝 손절선 = baseline_price 가 initial_stop 과 같음 → INITIAL,
              initial_stop 보다 높고 entry 미만 → RAISED_BELOW_ENTRY,
              entry 이상 → RAISED_AT_OR_ABOVE_ENTRY

알려진 한계(2026-12-03 1 회 실행 뒤 확인, 재실행 안 함):
  - lost_last_action 은 마지막 비어 있지 않은 action 이라 종결 이벤트 `COMPLETED` 만 잡힘 — 청산 원인(손절 · 익절)을
    보려면 `COMPLETED` 를 빼고 세야 함. 이 파일은 실행한 그대로 두고 이 한계만 적음.
  - trade_outcomes 행이 없는 포지션은 손익 부호가 no_outcome — 「손실로 끝남」 수는 하한임.
  - 갭(손절선과 실제 체결가 차)은 세지 않음 — 보호선 위로 올라간 뒤에도 손실로 끝난 포지션의 원인은 이 집계로 못 가림.
"""

import sqlite3
import sys
from collections import Counter
from decimal import Decimal, InvalidOperation

MFE_EDGES = [Decimal(x) for x in ("0", "0.5", "1", "1.5", "2", "2.5", "3", "4", "6")]
GIVE_EDGES = [Decimal(x) for x in ("0", "0.5", "1", "2", "3", "5")]
R_EDGES = [Decimal(x) for x in ("0", "0.4", "0.8", "1.2", "2")]
STOP_EDGES = [Decimal(x) for x in ("1", "2", "3", "5", "8")]

QUERY = """
SELECT p.market, p.adoption_id IS NOT NULL, p.closed_at,
       e.policy_kind, COALESCE(e.policy_id, ''), e.entry_price, e.initial_stop, e.initial_risk,
       e.baseline_price, e.high_water, e.ratchet_level, e.active_rung,
       t.realized_pnl_after_costs, t.realized_r, t.initial_risk,
       (SELECT x.action FROM exit_events x
         WHERE x.position_id = p.id AND COALESCE(x.action, '') <> ''
         ORDER BY x.id DESC LIMIT 1)
  FROM positions p
  JOIN exit_states e ON e.position_id = p.id
  LEFT JOIN trade_outcomes t ON t.position_id = p.id
 WHERE p.state = 'CLOSED'
"""


def bucket(value, edges, unit=""):
    """값을 [a, b) 구간 이름으로 바꿈. 첫 경계 미만은 '<a', 마지막 이상은 '>=z'."""
    if value is None:
        return "n/a"
    if value < edges[0]:
        return f"<{edges[0]}{unit}"
    for low, high in zip(edges, edges[1:]):
        if low <= value < high:
            return f"[{low},{high}){unit}"
    return f">={edges[-1]}{unit}"


def dec(value):
    try:
        return Decimal(str(value).strip()) if value is not None and str(value).strip() != "" else None
    except InvalidOperation:
        return None


def stop_kind(baseline, initial, entry):
    if None in (baseline, initial, entry):
        return "n/a"
    if baseline <= initial:
        return "INITIAL"
    return "RAISED_BELOW_ENTRY" if baseline < entry else "RAISED_AT_OR_ABOVE_ENTRY"


def policy_label(kind, policy_id):
    if kind == "RATCHET":
        return "RATCHET"
    return f"LADDER:{policy_id or 'default_v1(NULL)'}"


def main(path):
    con = sqlite3.connect(f"file:{path}?mode=ro", uri=True)
    total_closed = con.execute("SELECT COUNT(*) FROM positions WHERE state='CLOSED'").fetchone()[0]
    rows = con.execute(QUERY).fetchall()
    con.close()

    c = {name: Counter() for name in (
        "n", "month", "mfe_x_give", "mfe_x_sign", "rose_then_lost", "lost_stop", "lost_policy",
        "lost_origin_stop", "lost_rung", "lost_level", "lost_mfe_r", "lost_stop_width", "lost_last_action",
        "all_stop_width")}
    for (market, adopted, closed_at, kind, policy_id, entry, initial, risk, baseline, high, level, rung,
         pnl, realized_r, t_risk, last_action) in rows:
        entry, initial, risk, baseline, high = map(dec, (entry, initial, risk, baseline, high))
        pnl, realized_r, t_risk = map(dec, (pnl, realized_r, t_risk))
        origin = "ADOPTED" if adopted else "ENGINE"
        m = market.upper()
        c["n"][(m, origin)] += 1
        c["month"][(m, (closed_at or "")[:7])] += 1
        if not entry or entry <= 0 or high is None:
            c["mfe_x_give"][(m, "mfe n/a", "")] += 1
            continue
        mfe = (high / entry - 1) * 100
        realised = realized_r * t_risk / entry * 100 if realized_r is not None and t_risk is not None else None
        give = mfe - realised if realised is not None else None
        sign = "no_outcome" if pnl is None else ("loss" if pnl < 0 else ("win" if pnl > 0 else "flat"))
        mfe_b = bucket(mfe, MFE_EDGES, "%")
        c["mfe_x_give"][(m, mfe_b, bucket(give, GIVE_EDGES, "pp"))] += 1
        c["mfe_x_sign"][(m, mfe_b, sign)] += 1
        width = risk / entry * 100 if risk is not None else None
        c["all_stop_width"][(m, origin, bucket(width, STOP_EDGES, "%"))] += 1
        # Manager 요청: MFE +1/+2/+3% 이상 갔는데 최종 손실로 끝난 포지션
        for threshold in (1, 2, 3):
            if mfe >= threshold and sign == "loss":
                c["rose_then_lost"][(m, f"MFE>={threshold}%")] += 1
        if mfe >= 1 and sign == "loss":
            tier = "MFE>=3%" if mfe >= 3 else ("MFE[2,3)%" if mfe >= 2 else "MFE[1,2)%")
            stop = stop_kind(baseline, initial, entry)
            c["lost_stop"][(m, tier, origin, stop)] += 1
            c["lost_policy"][(m, tier, policy_label(kind, policy_id))] += 1
            c["lost_origin_stop"][(m, origin, stop)] += 1
            if kind == "LADDER":
                c["lost_rung"][(m, tier, policy_label(kind, policy_id), "NoRung" if rung is None or rung < 0 else f"rung{rung}")] += 1
            else:
                c["lost_level"][(m, tier, level)] += 1
                mfe_r = (high - entry) / risk if risk else None
                c["lost_mfe_r"][(m, tier, bucket(mfe_r, R_EDGES, "R"))] += 1
            c["lost_stop_width"][(m, tier, origin, bucket(width, STOP_EDGES, "%"))] += 1
            c["lost_last_action"][(m, tier, last_action or "(none)")] += 1

    print(f"closed positions total={total_closed}, with exit_state={len(rows)}, without exit_state={total_closed - len(rows)}")
    for name, counter in c.items():
        print(f"\n## {name}")
        for key in sorted(counter, key=lambda k: tuple(str(x) for x in k)):
            print("  " + " | ".join(str(x) for x in key) + f" | {counter[key]}")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: python3 -I mfe_giveback_buckets.py <journal.db>")
    main(sys.argv[1])
