# a221 — 작업 중 익절 매도를 취소한 주기에 종결 증거가 이미 있으면 그 주기에 손절을 낸다

## Why

엔진 익절 매도(RATCHET 부분익절 · LADDER rung 익절)가 작업 중인 채 관측가가 보호선 아래로 내려가면, 첫 아래 주기에는 익절 매도 취소만 나가고
손절은 무장되지 않는다(`arm_suppressed_reason = working_order_not_cleared`). 손절은 다음 주기에 난다(a220 issues I3 · C6).

근본 원인(증거 `analysis/evidence.md` §0 · §3, AST `analysis/ast-evidence/`): `clearTheSymbol` B12 L1802 → L1804 `res.cleared, res.awaitingClose = false, true` —
이 주기에 취소 접수된 **매도**는 종결 증거가 같은 주기 안에 이미 원장에 있어도 원장을 다시 보지 않고 「치움 아님」으로 판정한다(a094 D−4.3 의 단순화).
→ `record` B12 L1462 → L1467 `orderable=false` → 무장 없는 판정 기록. 다음 주기엔 종결 적용 훅(`ApplyExitFill` B11 L1014 → `ResolvePending` L1016)이 발의를
이미 풀어 둔 상태라 손절이 무장된다.

a094 D−4.3 의 의도(종결 체결 기록 없이 손절 수량을 정하면 과매도)는 옳다. 같은 주기 재확인만 하는 후보 A 는 취소 전 부분 체결에서 실제로 과매도했다
(보유 8 에 sell x10, evidence §5). 후보 B(재확인 → 새로 읽은 상태로 같은 주기 재판정)는 깨끗한 취소 · 부분 체결 두 모양 모두 첫 주기 · 정확한 수량이었다.

운영 측정(2026-12-04 Manager, 저널 사본 · 개수만): 이 보류가 기록된 손절 판정은 지금까지 0 건, 현재 노출(익절 발의 무장 중) 0, 엔진 매도 취소 1 건의
취소 접수 → 종결 스냅숏 지연(δ) 0 초(초 단위) — 다만 재확인은 취소 확정 직후(ms) 한 번뿐이고 운영 종결 스냅숏은 filldetect 가 비동기로 쓴다(poll 3 s · KR 종결 목록 30 s). 그래서 B 는 종결 증거가 그 ms 창 안에 있을 때만 그 주기 손절을 내며, 운영 효과의 크기는 미측정이다(배포 뒤 「같은 주기 보류 행 → 손절 행」 쌍 수로 관측, gstack P3-3 정정 2026-12-04). 창 밖이면 HEAD 와 같다.

사용자 결정(2026-12-04): 「a221 1」 = 후보 B 로 수리.

## What Changes

- ADDED 「같은 관측 주기에 종결 증거가 들어온 매도 취소는 그 주기에 한 번 다시 판정된다」: 이 주기 매도 취소가 치우기를 막은 유일한 원인이면 원장만 다시 읽어
  종결 증거를 확인하고, 확인되면 포지션 상태를 새로 읽어 같은 시세로 한 번 재판정한다(수량 = 새 보유).
- MODIFIED 「보호 청산의 길 치우기는 엔진 귀속 주문만 다룬다」 · 「길 치우기의 취소는 주문 경로가 받아들이는 취소 결정으로 발행된다」: 「종결 스냅숏이 기록된 뒤의 주기」
  시나리오 문구를 「기록된 뒤 처음 그 포지션을 판정하는 주기(같은 주기 재판정 포함)」로. 「종결 증거 전에는 치움 아님」 규칙 자체는 그대로.
- 계약을 고정한 기존 시험 넷의 기대값을 새 규칙으로 바꾼다: `TestABreachDisplacesAnOutstandingTakeProfit`(취소 주기 places) ·
  `TestA218OffJudgementsMatchTheHeadGolden`(S1-ladder c5 골든) · `TestA220OneRCrossingKeepsJudging`(N2 c4) · `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange`(판정 함수 본문 렌더 핀).

## Impact

- 코드: `internal/app/engine` — `ObserveOnce` · `record` · `clearTheSymbol` · `workingSet`(a150 덮어쓰기 헬퍼 추출) · 새 단일 포지션 읽기(+ `clearResult`), `internal/journal` — 발의 해제 허용식을 이름 붙인 판정으로 추출(`ReleaseClearedExitProposal` 과 공유). 저널 스키마 · config · 평가기 · 선택기 무변.
- 동작: 손절 시점이 앞당겨지기만 한다(같은 주기 종결 증거가 있을 때). 늦어지거나 손절선이 내려가는 경우 없음(evidence §5.2). 수량은 새 원장 값이라 과매도 없음.
- 토글 OFF 동작이 바뀐다 — 토글이 켜는 기능이 아니라 손절 즉시성 결함 수리(a220 선례). 안전 불변식 3(토글 OFF = upstream)과의 관계: exit 관측 루프는 upstream 에 없는
  TossOS 고유 경로라 upstream 동작이 바뀌지 않는다.
- exit_events: 치움 뒤 재판정이 일어난 주기는 보류 행 다음에 손절 행이 같은 주기로 남는다(감사 추적).
- 롤백: a220 이미지(또는 a223 이 먼저 배포되면 그 이미지, schema 38 같음). 롤백은 한 주기 늦은 손절로 돌아갈 뿐 상태 이전 없음.

## Non-goals

- 종결 증거 지연(δ) 자체를 줄이기(후보 D — 체결 감지 즉시 조회), 덮이지 않은 수량 먼저 손절(후보 E — 새 정책). 운영 δ 가 커지면 별도 change.
- **R4**(a150 admitted floor 띠 93: 저장선 90 < 관측가 < admitted 95 에서 첫 주기 `admitted_floor_reconciliation` 보류, evidence §2.3) — 다른 원인. 운영 0. issues 로만 기록.
