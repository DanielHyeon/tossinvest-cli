-- a225 — Manager 가 운영 저널 **사본**(엔진 정지 · 복사본)에서 읽기 전용으로 셀 질의. 결과는 **개수 · 범주만** —
-- 계좌 · 수량 · 가격 · 주문 번호 · 포지션 id 는 어떤 질의도 출력하지 않음.
-- 실행: sqlite3 CLI 가 이 기계에 없음 → `A225_OPS_DB=<사본 경로> go test -run TestA225EvidenceOpsQueries -v -count=1 ./internal/app/engine/`
--       (이 파일을 읽어 file:<경로>?mode=ro 로 열고 각 질의 결과 행을 로그로 찍음; 같은 시험이 합성 저널에서 기대값을 먼저 단언함).
-- 스키마 근거(SchemaVersion 38, internal/journal/schema.go:6):
--   intents            internal/journal/schema.go:206-222 (id · market · trading_day · account_ref · symbol · side · source)
--   mutation_attempts  internal/journal/schema.go:228-242 (intent_id · kind · state · broker_order_id · recorded_at · settled_at · reason_code · detail)
--   fill_snapshots     internal/journal/fills.go:1965-1980 (order_id · terminal · committed_at)
--   positions          internal/journal/core_domain.go:127-149 (id · account_ref · market · symbol · state)
--   exit_states        internal/journal/core_domain.go:203-235 (position_id · pending_action · pending_intent_id · completed)
--   exit_events        internal/journal/core_domain.go:251-261 (position_id · action · proposed_intent_id)
--   position_adjustments internal/journal/core_domain.go:158-175 (kind · prev_quantity · new_quantity)
--   flatten_sagas · flatten_steps internal/journal/flatten.go:39-50 · 55-74
-- 「작업 중」 정의는 LiveOrdersForSymbol(internal/journal/fills.go:1854-1883)의 근사: 접수 확정(CONFIRMED) PLACE/AMEND · 주문 번호 있음 ·
-- 소유 뒤(committed_at > settled_at) 종결 스냅숏 없음. 근사 차이: 소유 모호(같은 주문 번호 두 intent) 행 제외와 계보(정정) 해소를 하지 않음,
-- 그리고 종결 스냅숏이 끝내 안 온 지난 거래일 주문도 「작업 중」 으로 셈(그래서 Q1 은 거래일을 latest/older 로 가름).
-- 값 문자열: 손절 발의 action = 'BASELINE_BREACH_EXIT'(internal/exitpolicy/ratchet.go:97) · 'STOP_LOSS_LADDER'(ratchet.go:104),
-- 엔진 intent source = 'engine'(internal/app/engine/gateway.go:64), flatten-all = 'flatten-all'(cmd/tossctl/flatten.go:249).

-- Q1: 지금 열린 관리 포지션 중 무장 발의가 아닌 작업 중 매도가 있는 것(손절이 그 매도를 건너뛰고 전량을 낼 모양 — 무장 발의 없음이 결함 갈래).
WITH working_sells AS (
  SELECT a.intent_id, i.account_ref, lower(trim(i.market)) AS market, upper(trim(i.symbol)) AS symbol, i.source, i.trading_day
    FROM mutation_attempts a JOIN intents i ON i.id = a.intent_id
   WHERE a.state = 'CONFIRMED' AND a.kind IN ('PLACE','AMEND') AND a.broker_order_id <> ''
     AND upper(trim(i.side)) = 'SELL'
     AND NOT EXISTS (SELECT 1 FROM fill_snapshots f
                      WHERE f.order_id = a.broker_order_id AND f.terminal = 1 AND f.committed_at > coalesce(a.settled_at, ''))
)
SELECT w.source,
       CASE WHEN e.pending_action IS NULL THEN 'no_proposal' ELSE 'proposal_armed' END AS proposal,
       CASE WHEN w.trading_day < (SELECT max(trading_day) FROM intents) THEN 'older_day' ELSE 'latest_day' END AS day,
       count(DISTINCT p.id) AS positions, count(*) AS sells
  FROM positions p
  JOIN exit_states e ON e.position_id = p.id AND e.completed = 0
  JOIN working_sells w ON w.account_ref = p.account_ref AND w.market = lower(trim(p.market)) AND w.symbol = upper(trim(p.symbol))
 WHERE p.state <> 'CLOSED' AND w.intent_id <> coalesce(e.pending_intent_id, '')
 GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;

-- Q1d: 분모 — 열린 관리 포지션 수(무장 발의 유무별).
SELECT CASE WHEN e.pending_action IS NULL THEN 'no_proposal' ELSE 'proposal_armed' END AS proposal, count(*) AS positions
  FROM positions p JOIN exit_states e ON e.position_id = p.id AND e.completed = 0
 WHERE p.state <> 'CLOSED'
 GROUP BY 1 ORDER BY 1;

-- Q2: 과거 손절 제출 attempt 중, 그 기록 시각에 같은 종목의 다른 intent 매도가 작업 중이던 것(결함 모양)과 아닌 것 — 최종 상태 · 사유별.
WITH stops AS (
  SELECT DISTINCT a.id, a.intent_id, a.state, a.reason_code, a.recorded_at,
         i.account_ref, lower(trim(i.market)) AS market, upper(trim(i.symbol)) AS symbol
    FROM exit_events ev
    JOIN intents i ON i.id = ev.proposed_intent_id
    JOIN mutation_attempts a ON a.intent_id = i.id AND a.kind = 'PLACE'
   WHERE ev.action IN ('BASELINE_BREACH_EXIT', 'STOP_LOSS_LADDER')
)
SELECT st.state, st.reason_code,
       CASE WHEN EXISTS (
         SELECT 1 FROM mutation_attempts o JOIN intents oi ON oi.id = o.intent_id
          WHERE o.state = 'CONFIRMED' AND o.kind IN ('PLACE','AMEND') AND o.broker_order_id <> ''
            AND upper(trim(oi.side)) = 'SELL' AND o.intent_id <> st.intent_id
            AND oi.account_ref = st.account_ref AND lower(trim(oi.market)) = st.market AND upper(trim(oi.symbol)) = st.symbol
            AND coalesce(o.settled_at, '') <> '' AND o.settled_at <= st.recorded_at
            AND NOT EXISTS (SELECT 1 FROM fill_snapshots f
                             WHERE f.order_id = o.broker_order_id AND f.terminal = 1
                               AND f.committed_at > o.settled_at AND f.committed_at <= st.recorded_at)
       ) THEN 'over_working_sell' ELSE 'no_other_working_sell' END AS shape,
       count(*) AS attempts
  FROM stops st
 GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;

-- Q3: 브로커가 확정 거절한 매도 attempt — source · 사유 · detail 안의 브로커 code 별 개수(code 만 뽑음, 본문 · requestId 출력 없음).
SELECT i.source, a.reason_code,
       CASE WHEN instr(a.detail, '"code":"') > 0
            THEN substr(substr(a.detail, instr(a.detail, '"code":"') + 8), 1,
                        min(40, instr(substr(a.detail, instr(a.detail, '"code":"') + 8), '"') - 1))
            WHEN instr(a.detail, '"code": "') > 0
            THEN substr(substr(a.detail, instr(a.detail, '"code": "') + 9), 1,
                        min(40, instr(substr(a.detail, instr(a.detail, '"code": "') + 9), '"') - 1))
            ELSE '(no code)' END AS broker_code,
       count(*) AS attempts
  FROM mutation_attempts a JOIN intents i ON i.id = a.intent_id
 WHERE a.state = 'FAILED_CONFIRMED' AND a.kind = 'PLACE' AND upper(trim(i.side)) = 'SELL'
 GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;

-- Q4a: flatten-all 실행 — 단계 · dry-run 별 개수.
SELECT phase, dry_run, count(*) AS sagas FROM flatten_sagas GROUP BY 1, 2 ORDER BY 1, 2;

-- Q4b: flatten-all 단계 행 — 종류 · 상태별 개수.
SELECT kind, state, count(*) AS steps FROM flatten_steps GROUP BY 1, 2 ORDER BY 1, 2;

-- Q4c: 매도 attempt — source · 상태별 개수(flatten-all 이 원장에 남긴 매도와 엔진 매도의 크기 비교).
SELECT i.source, a.state, count(*) AS attempts
  FROM mutation_attempts a JOIN intents i ON i.id = a.intent_id
 WHERE a.kind = 'PLACE' AND upper(trim(i.side)) = 'SELL'
 GROUP BY 1, 2 ORDER BY 1, 2;

-- Q4d: 엔진 밖 매도의 흔적 — 수량을 줄인 보정(EXTERNAL · MANUAL · UNKNOWN) 개수와 보정으로 닫힌 exit 행 개수. 수동 주문은 mutation_attempts 에
--      남지 않으므로(internal/ops/write_operations.go:191 · 241 — trading.Service 직행) 이것이 원장이 아는 수동 매도의 전부임.
SELECT 'adjustment_decrease:' || kind AS what, count(*) AS n
  FROM position_adjustments WHERE CAST(new_quantity AS REAL) < CAST(prev_quantity AS REAL) GROUP BY kind
UNION ALL
SELECT 'exit_event:ADJUSTMENT_CLOSED', count(*) FROM exit_events WHERE action = 'ADJUSTMENT_CLOSED'
ORDER BY 1;
