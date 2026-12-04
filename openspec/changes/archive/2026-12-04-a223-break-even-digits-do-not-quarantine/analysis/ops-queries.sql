-- a223 — Manager 가 운영 저널 **사본**에서 읽기 전용으로 셀 질의(sqlite3 -readonly). 금액 · 계좌 원문은 결과를 기록하지 말고 개수만 남길 것.

-- Q1. 열린 exit 행의 정책 · 단계 · taken 분포(후보 c · a 의 배포 순간 노출 모집단).
SELECT e.policy_kind, e.ratchet_level, coalesce(nullif(e.taken_ratio_total, ''), '0') AS taken, count(*) AS n
  FROM exit_states e JOIN positions p ON p.id = e.position_id
 WHERE e.completed = 0 AND p.state <> 'CLOSED'
 GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;

-- Q2. 배포 · 롤백 순간 격리 후보(격리 시 운영자 해제 전까지 손절 정지)(후보 c · a): RATCHET · BREAKEVEN · taken 0 · 다음 목표 = Partial(1.0R) 이 아직 안 지난 행.
--     배포 · 롤백 모두: 엔진 정지 뒤 · 기동 전 Q2 ≥ 1 이면 보류 · 보고(행별 비교로 통과시키지 않음 — 롤백은 옛 빌드가 BE(현재 수량)을 재계산하는 반대 모양이라 배포 방향 비교로는 늘 0 으로 보임).
SELECT p.id, p.market, p.quantity, e.entry_price, e.initial_stop, e.baseline_price, e.high_water, e.next_target, e.next_protection,
       (CAST(e.high_water AS REAL) - CAST(e.entry_price AS REAL)) / (CAST(e.entry_price AS REAL) - CAST(e.initial_stop AS REAL)) AS r_high
  FROM exit_states e JOIN positions p ON p.id = e.position_id
 WHERE e.completed = 0 AND p.state <> 'CLOSED' AND e.policy_kind = 'RATCHET' AND e.ratchet_level = 'BREAKEVEN'
   AND CAST(coalesce(nullif(e.taken_ratio_total, ''), '0') AS REAL) = 0;

-- Q3. 본전에서 온 보호선을 가진 열린 행(소수 8 자리 이상 = float 본전 문자열 모양). LADDER 행이 나오면 a218 하한(토글 ON)이 본전을 커밋한 것.
SELECT e.policy_kind, e.ratchet_level, count(*) AS n
  FROM exit_states e JOIN positions p ON p.id = e.position_id
 WHERE e.completed = 0 AND p.state <> 'CLOSED' AND instr(e.baseline_price, '.') > 0
   AND length(substr(e.baseline_price, instr(e.baseline_price, '.') + 1)) >= 8
 GROUP BY 1, 2;

-- Q4. 미해제 격리(후보 b 의 개정 4 가 재판정할 모집단 = 열린 포지션의 ambiguous_recovery 만).
SELECT q.reason, coalesce(e.policy_kind, '?') AS policy, p.state, q.selector_revision, count(*) AS n
  FROM exit_snapshot_quarantines q JOIN positions p ON p.id = q.position_id
  LEFT JOIN exit_states e ON e.position_id = q.position_id
 WHERE q.released_at IS NULL
 GROUP BY 1, 2, 3, 4 ORDER BY 1, 2, 3, 4;
