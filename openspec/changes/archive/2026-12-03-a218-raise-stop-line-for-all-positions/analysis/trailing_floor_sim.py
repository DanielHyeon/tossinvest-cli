"""a218 (3) 시뮬레이션 — 고점 추적 하한(overlay) 격자를 닫힌 포지션에 근사 적용. 읽기 전용, 개수 · 방향만 출력함.

실행: python3 -I <이 파일> <journal.db 경로>
  - `file:<경로>?mode=ro` 로만 엶. 출력은 시장별 개수 · 변화 방향 · 미끄러짐 구간 개수뿐 — 종목 · 계좌 · 가격 · 수량 · 금액 · id 없음.
  - 숫자 결과는 커밋하지 않음(방법만 커밋 — a218 지시).

# 왜 경로 재생이 아니라 근사인가 (코드 근거)
exit_events 행은 「전체 판정」에서만 쓰임 — `requiresFullJudgement`(internal/app/engine/exitloop.go:1200-1205)가 참일 때,
즉 고점 · 보호선 · 단계가 바뀌었거나 발의가 있을 때. 아무것도 안 바뀐 관측은 `RefreshExitObservation`
(internal/journal/exit_observation_refresh.go:136, exit_states UPDATE 만)으로 가고 이벤트를 남기지 않음.
a111(2026-08-15, 882a0b490) 이전에도 `!snapshot.Changed` 이면 기록 없이 반환했음. 그래서 남는 경로는 「새 고점들 + 발의」
뿐이고 고점 사이의 눌림(dip)은 없음 → 하한이 고점 사이 눌림에 먼저 걸렸는지 알 수 없음. 그 대신 두 경계를 계산함:
  낙관(OPT): 눌림이 없었다고 봄 — 잔량은 마지막 고점 H 의 하한 f(H) 에 걸려 팔림(실제 청산가가 그보다 높으면 그대로).
  비관(PES): 하한이 켜진 직후 눌림이 있었다고 봄 — 그때 남은 전량이 켜진 순간의 하한 f(1+T) 에 팔림.
실제는 둘 사이(이긴 거래가 더 일찍 팔렸을 가능성 = 비관 쪽).

# 모형 (가격은 진입가 = 1 인 비율, 전부 내부 계산용이고 출력하지 않음)
  비용률: internal/costs/costs.go:189-214 DefaultModel(엔진이 쓰는 모형, cmd/tossctl/engine.go:679) 그대로.
    KR 매수 b=0.0010, 매도 s=0.0010+0.0030=0.0040 / US b=0.0050+0.0050(FX)=0.0100, s=0.0050+0.0010+0.0050=0.0110.
  본전 BE = (1+b)/(1−s)  (BreakEvenSellPriceWithFloor costs.go:552-583, 최소 수수료 없음 → 수량과 무관).
  하한 f(h) = max(BE, h×(1−W)), 고점 h 가 1+T 이상일 때만 켜짐. 기존 정책 하한과의 max 는 「실제 청산가가 이미 그 하한의 결과」로 반영.
  켜지는 순간 하한이 그때 가격(1+T) 보다 높으면(=BE > 1+T) 즉시 그 가격에 전량 매도로 봄.
  실현(초기 1주당, 비용 뒤) = Σ 매도비중×매도가×(1−s) − (1+b).
  실제 잔량 청산가 p_rem 은 trade_outcomes 의 실현 R 에서 역산. 부분익절은 exit_events 로 셈: action LADDER_PARTIAL 로 무장된
    intent 중 같은 proposed_intent_id 의 PROPOSAL_FILLED 행(체결 훅, internal/journal/apply_hook.go:1014-1019)이 있는 것만,
    그 무장 행의 level_after(rung)로 HYBRID_50 표(rung1 +3.0% 잔량의 0.25, rung2 +4.8% 잔량의 1/3)를 적용하고 목표가에 체결됐다고 가정.
    (taken_ratio_total 은 쓰지 않음 — 닫힌 포지션은 전량 청산 뒤 1 이 됨, 1 차 시도에서 확인.) 정책이 HYBRID_50 이 아니거나
    부분익절 rung 이 1 · 2 밖이면 제외(개수 출력).
  미끄러짐: 하한에 걸린 시뮬 매도가 = 하한 − slip. slip 은 실제 손절(STOP_LOSS_LADDER, ratchet.go:104) 청산의 「보호선 − 실제 잔량 청산가」 중앙값을
    시장별로 같은 데이터에서 잼(분포는 구간 개수로 출력). 표본이 없으면 0.
  분류: 손실(실현<0)→본전 이상 / 손실→더 작은 손실 / 손실→더 큰 손실 / 이익→더 큰 이익 / 이익→더 작은 이익(0 이상) / 이익→손실 / 그대로.
"""

import sqlite3
import statistics
import sys
from collections import Counter

RATES = {"KR": (0.0010, 0.0040), "US": (0.0100, 0.0110)}
T_GRID = (0.010, 0.012, 0.015)
W_GRID = (0.015, 0.020, 0.025)
PARTIAL_RUNGS = {"1": (0.25, 1.030), "2": (1 / 3, 1.048)}  # HYBRID_50 rung → (잔량 대비 비율, 목표가 비율), common_policy.go:63-64
EPS = 1e-9

QUERY = """
SELECT p.market, COALESCE(e.policy_id,''), e.policy_kind, e.entry_price, e.high_water, e.baseline_price,
       t.realized_r, t.initial_risk,
       (SELECT x.action FROM exit_events x WHERE x.position_id = p.id
          AND COALESCE(x.action,'') NOT IN ('', 'COMPLETED', 'PROPOSAL_FILLED') ORDER BY x.id DESC LIMIT 1),
       (SELECT group_concat(a.level_after, ',') FROM exit_events a
         WHERE a.position_id = p.id AND a.action = 'LADDER_PARTIAL' AND COALESCE(a.proposed_intent_id,'') <> ''
           AND EXISTS (SELECT 1 FROM exit_events f WHERE f.position_id = p.id AND f.action = 'PROPOSAL_FILLED'
                        AND f.proposed_intent_id = a.proposed_intent_id))
  FROM positions p
  JOIN exit_states e ON e.position_id = p.id
  JOIN trade_outcomes t ON t.position_id = p.id
 WHERE p.state = 'CLOSED'
"""


def net(sales, b, s):
    return sum(w * p for w, p in sales) * (1 - s) - (1 + b)


def classify(actual, sim):
    if abs(sim - actual) < EPS:
        return "unchanged"
    if actual < 0:
        if sim >= 0:
            return "loss->>=breakeven"
        return "loss->smaller_loss" if sim > actual else "loss->larger_loss"
    if sim < 0:
        return "win->loss"
    return "win->larger_win" if sim > actual else "win->smaller_win"


def bucket(v, edges):
    for lo, hi in zip(edges, edges[1:]):
        if lo <= v < hi:
            return f"[{lo},{hi})pp"
    return f"<{edges[0]}pp" if v < edges[0] else f">={edges[-1]}pp"


def main(path):
    con = sqlite3.connect(f"file:{path}?mode=ro", uri=True)
    raw = con.execute(QUERY).fetchall()
    con.close()

    sample, excluded, anomalies = Counter(), Counter(), Counter()
    rows = []
    for market, policy_id, kind, entry, high, baseline, rr, risk, last_action, partial_levels in raw:
        m = market.upper()
        entry, high, baseline, rr, risk = map(float, (entry, high, baseline, rr, risk))
        levels = sorted(set(x.strip() for x in (partial_levels or "").split(",") if x.strip()))
        if kind != "LADDER" or not policy_id.startswith("COMMON_LADDER_HYBRID_50") or any(x not in PARTIAL_RUNGS for x in levels):
            excluded[(m, f"{kind}:{policy_id or '-'}:partial_rungs={levels}")] += 1
            continue
        b, s = RATES[m]
        realised = rr * risk / entry  # 초기 1주당 실현 비율(비용 뒤)
        partials, remainder = [], 1.0
        for level in levels:  # 잔량 기준 비율을 초기 기준 비중으로 바꿈
            ratio, price = PARTIAL_RUNGS[level]
            partials.append((remainder * ratio, price))
            remainder -= remainder * ratio
        sample[(m, f"partials={len(levels)}")] += 1
        gross = (1 + b + realised) / (1 - s)
        p_rem = (gross - sum(w * p for w, p in partials)) / remainder
        h = high / entry
        if p_rem <= 0 or p_rem > h + 1e-6:
            anomalies[(m, "p_rem outside (0, high]")] += 1
            continue
        rows.append((m, h, baseline / entry, partials, remainder, p_rem, realised, last_action))

    # 미끄러짐: 실제 손절 청산(잔량)에서 보호선 − 청산가 (비율)
    slips = {m: [] for m in RATES}
    slip_dist = Counter()
    for m, h, base, partials, rem, p_rem, realised, last_action in rows:
        if last_action == "STOP_LOSS_LADDER":
            slip = base - p_rem
            slips[m].append(slip)
            slip_dist[(m, bucket(slip * 100, [-1, 0, 0.25, 0.5, 1, 2, 5]))] += 1
    slip_used = {m: (statistics.median(v) if v else 0.0) for m, v in slips.items()}

    print("# 표본")
    for key, n in sorted(sample.items()):
        print(f"  simulated {key} | {n}")
    for key, n in sorted(excluded.items()):
        print(f"  excluded {key[0]} | {key[1]} | {n}")
    for key, n in sorted(anomalies.items()):
        print(f"  anomaly {key[0]} | {key[1]} | {n}")
    print("\n# 실제 손절 청산의 미끄러짐(보호선 − 청산가, pp) 분포")
    for key, n in sorted(slip_dist.items()):
        print(f"  {key[0]} | {key[1]} | {n}")
    for m, v in slip_used.items():
        print(f"  used slip {m} | {round(v * 100, 1)}pp | n={len(slips[m])}")
    for m, (b, s) in RATES.items():
        print(f"  breakeven {m} | +{round(((1 + b) / (1 - s) - 1) * 100, 2)}%")

    print("\n# 현행(overlay 없음)")
    base_count = Counter()
    for m, *_rest, realised, _a in rows:
        base_count[(m, "loss" if realised < 0 else "win")] += 1
    for key, n in sorted(base_count.items()):
        print(f"  {key[0]} | {key[1]} | {n}")

    print("\n# 격자 (시장 | T | W | 경계 | 손실 | 이익 | 변화 분류… | 평균 실현 변화 방향)")
    for T in T_GRID:
        for W in W_GRID:
            for bound in ("OPT", "PES"):
                per = {m: Counter() for m in RATES}
                delta = {m: 0.0 for m in RATES}
                for m, h, base, partials, rem, p_rem, realised, _a in rows:
                    b, s = RATES[m]
                    be = (1 + b) / (1 - s)
                    arm_price = 1 + T
                    sim = realised
                    if h >= arm_price - EPS:
                        f_arm = max(be, arm_price * (1 - W))
                        if f_arm > arm_price:  # 켜지는 순간 하한이 가격 위 → 그 가격에 전량
                            sim = net([(1.0, arm_price - slip_used[m])], b, s)
                        elif bound == "PES":
                            sim = net([(1.0, f_arm - slip_used[m])], b, s)
                        else:
                            f_h = max(be, h * (1 - W))
                            if p_rem < f_h:
                                sim = net(partials + [(rem, f_h - slip_used[m])], b, s)
                    per[m][classify(realised, sim)] += 1
                    per[m]["loss" if sim < 0 else "win"] += 1
                    delta[m] += sim - realised
                for m in RATES:
                    c = per[m]
                    changes = " ".join(f"{k}={c[k]}" for k in (
                        "loss->>=breakeven", "loss->smaller_loss", "loss->larger_loss",
                        "win->larger_win", "win->smaller_win", "win->loss", "unchanged"))
                    direction = "+" if delta[m] > EPS else ("-" if delta[m] < -EPS else "0")
                    print(f"  {m} | T={T * 100:.1f}% | W={W * 100:.1f}% | {bound} | loss={c['loss']} | win={c['win']} | "
                          f"{changes} | mean_delta={direction}")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: python3 -I trailing_floor_sim.py <journal.db>")
    main(sys.argv[1])
