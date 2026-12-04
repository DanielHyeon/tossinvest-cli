-- a221 — Manager 가 운영 저널 **사본**에서 셀 질의(읽기 전용 SELECT 만). 하네스 저널(합성 값)에서 스키마 · 결과 모양을 검증함
-- (experiments/sql-on-harness.txt). 시각 열은 RFC3339 초 단위(UTC) — 지연 해상도 1 초, 관측 주기 2 초(DefaultExitObservationInterval).
-- Q1 · Q2 의 「판정된 손절」은 그 주기 평가 결과(effective_snapshot_json 의 line.Action)가 손절인데 무장이 보류된 판정 기록임.

-- Q1. 손절이 작업 중 매도(부분익절 주문) 뒤로 보류된 판정 기록 전부 — 보류 사유별 · 포지션별 건수.
SELECT e.position_id,
       e.arm_suppressed_reason,
       json_extract(e.effective_snapshot_json, '$.line.Action') AS judged_action,
       COUNT(*) AS held_cycles,
       MIN(e.created_at) AS first_held_at,
       MAX(e.created_at) AS last_held_at
  FROM exit_events e
 WHERE e.arm_suppressed_reason IN ('working_order_not_cleared', 'admitted_floor_reconciliation')
   AND json_extract(e.effective_snapshot_json, '$.line.Action') IN ('BASELINE_BREACH_EXIT', 'STOP_LOSS_LADDER')
 GROUP BY e.position_id, e.arm_suppressed_reason, judged_action
 ORDER BY first_held_at;

-- Q2. 일화별 지연: 보류된 손절 판정 → 같은 포지션의 다음 손절 무장(exit_events.action) 까지 초 · 보류 주기 수.
--     armed_at 이 NULL 이면 그 뒤 손절이 무장된 적 없음(포지션이 다른 경로로 닫혔거나 아직 보류 중).
WITH held AS (
  SELECT e.id, e.position_id, e.created_at, e.arm_suppressed_reason
    FROM exit_events e
   WHERE e.arm_suppressed_reason IN ('working_order_not_cleared', 'admitted_floor_reconciliation')
     AND json_extract(e.effective_snapshot_json, '$.line.Action') IN ('BASELINE_BREACH_EXIT', 'STOP_LOSS_LADDER')
), paired AS (
  SELECT h.position_id, h.id AS held_id, h.created_at AS held_at, h.arm_suppressed_reason,
         (SELECT MIN(a.id) FROM exit_events a
           WHERE a.position_id = h.position_id AND a.id > h.id
             AND a.action IN ('BASELINE_BREACH_EXIT', 'STOP_LOSS_LADDER')) AS armed_id
    FROM held h
)
SELECT p.position_id, p.arm_suppressed_reason, p.armed_id,
       MIN(p.held_at) AS first_held_at, a.created_at AS armed_at,
       COUNT(*) AS held_cycles,
       CAST(ROUND((julianday(a.created_at) - julianday(MIN(p.held_at))) * 86400) AS INTEGER) AS delay_s
  FROM paired p LEFT JOIN exit_events a ON a.id = p.armed_id
 GROUP BY p.position_id, p.arm_suppressed_reason, p.armed_id
 ORDER BY first_held_at;

-- Q3. 지금 노출: 부분익절 발의가 무장된 채(= 작업 중일 수 있는 익절 매도) 열린 exit 상태 — 정책 · 단계별 건수.
SELECT s.policy_kind, s.pending_action, COUNT(*) AS positions
  FROM exit_states s JOIN positions p ON p.id = s.position_id
 WHERE s.pending_action IN ('RATCHET_PARTIAL', 'LADDER_PARTIAL', 'LADDER_TAKE_PROFIT')
 GROUP BY s.policy_kind, s.pending_action;

-- Q4. 부분익절 무장 → 그 발의의 종결(취소 · 체결) 기록까지 걸린 시간 분포의 재료 — 엔진 매도 취소 접수 시각과
--     그 주문의 종결 스냅숏이 원장에 커밋된 시각(fill_snapshots 는 주문당 한 행 — committed_at 은 마지막 커밋, terminal 이면
--     그 종결 커밋). 체결 감지 지연(운영 지연의 대부분)을 잼. 하네스의 가짜 취소는 CANCEL attempt 를 쓰지 않아 0 행(모양만 검증).
SELECT a.target_order_id, a.settled_at AS cancel_confirmed_at, f.state, f.committed_at AS terminal_committed_at,
       CAST(ROUND((julianday(f.committed_at) - julianday(a.settled_at)) * 86400) AS INTEGER) AS evidence_lag_s
  FROM mutation_attempts a JOIN intents i ON i.id = a.intent_id
  LEFT JOIN fill_snapshots f ON f.order_id = a.target_order_id AND f.terminal = 1
 WHERE a.kind = 'CANCEL' AND a.state = 'CONFIRMED' AND UPPER(i.side) = 'SELL'
 ORDER BY a.settled_at;
-- end
