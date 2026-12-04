# a223 — 엔진 본전을 보유 수량과 무관하게 계산해 추가 매수가 RATCHET 포지션을 격리하지 않게 한다

## Why

RATCHET BREAKEVEN · 부분 청산 0 · r < 1.0R 포지션에서 추가 매수(엔진 scale-in 포함)로 보유 수량이 바뀌면, 엔진이 계산한 본전 문자열의
끝자리가 흔들려(예: 진입 70000 KR, 수량 6 → …248995, 7 → …248997) 다음 보호선이 달라지고, 복구 선택기 B8 이 거부해
`ambiguous_recovery` 격리 · 경보가 난다. 격리된 포지션은 손절 판정이 멈춘다(a220 issues I1, 시험 11b 가 현재 동작을 고정).

근본 원인(증거 `analysis/evidence.md` A-1 · A-2, AST `analysis/ast-evidence/`):
- 본전 식 `(buy_notional + buy_cost) / (quantity × (1 − sell_rate))` 에서 비용은 전부 금액 비례(`EstimateTradeCost` — 최소 수수료 · 고정 수수료 · 반올림 없음)이므로
  수량은 **수학적으로 약분**된다. 수량에 따른 차이는 float 곱셈 · 나눗셈 잡음뿐(최대 2.0e-10원, 상대 5.8e-16).
- 수량을 넣는 소비자는 엔진 `ExitObserver.breakEven`(exitloop.go L1099) 하나다. Guardian(`checkStopContract`) · 순 RR(`risk.NetBreakEven`) ·
  진입 관측(`EntryObservation.BreakEvenPrice`)은 이미 `BreakEvenSellPrice(entry, "1", market)` 이다.
- 잡음은 드물지 않다: 진입가 거의 전부(KR 6,251/6,300, US 17,348/17,349)에 「추가 매수로 본전 끝자리가 오르는」 수량 쌍이 있다.
- float 결과를 반올림하는 수리는 근본이 아니다(격자 위 진입가에서 흔들림이 남음, A-2 ③), 정확한 유리수 재계산은 배포 순간 거의 모든 저장 snapshot 과
  어긋난다(A-3 후보 a · a2 — a2 는 모든 RATCHET snapshot 을 `stored_snapshot_corrupt` 로 만들어 손절을 멈춘다).

운영 노출(2026-12-04 Manager 읽기 전용 측정, 저널 사본 · 개수만): 열린 exit 행은 LADDER 1(부분 청산 있음), RATCHET 0,
배포 순간 격리 후보(RATCHET · BREAKEVEN · taken 0) 0 행.

사용자 결정(2026-12-04): 「모두 다 진행」(a220 issues I1~I5 · US 통화 후보 전부). 수리 후보 선택은 Manager(증거 추천 c, 운영 Q2 = 0 확인).

## What Changes

- `ExitObserver.breakEven` 이 본전을 **수량 1 기준**(`BreakEvenSellPrice(entry, "1", market)`)으로 계산한다 — Guardian · 순 RR · 진입 관측과 같은 정의.
  수량이 비었거나 0 인 포지션의 기존 거절은 그대로 둔다(본전과 무관한 보유 검사).
- 시험 11b(`TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`) 를 새 규칙으로 재정의: 추가 매수로 수량이 바뀌어도 격리 0, 이후 손절 발의.
- 선택기 · 평가기 · 저널 · 스키마 · config · 개정 상수(`RecoverySelectorRevision`) 변경 없음.

## Impact

- 코드: `internal/app/engine/exitloop.go` `breakEven` 한 줄(+ 한글 주석). 시험.
- 동작: 엔진 본전 문자열이 수량 1 값으로 고정된다. 값 차이는 ≤ 2.0e-10원(KR) · ≤ 2.0e-13달러(US), 방향은 반반. 저장 보호선은 max 단조라 내려가지 않는다.
  사이징 · 익절 목표 불변.
- **배포 순간 1회 격리 가능성**: 옛 빌드가 BE(현재 수량) < BE(1) 로 저장한 RATCHET · BREAKEVEN · taken 0 포지션은 새 본전으로 다음 보호선이 올라가
  한 번 `ambiguous_recovery` 격리될 수 있다(A-3 S1). 운영은 0 행이므로 배포 전제조건 = 배포 직전 같은 질의 0 행(아니면 배포 보류 후 보고).
- LADDER: 추적 하한(토글 ON) 이 본전 구간이면 배포 뒤 보호선이 잡음만큼(≤ 2e-10) 한 번 다시 올라갈 수 있다(A-3 S5, 보수 방향, 격리 0).
- 토글 OFF 동작이 바뀐다 — 토글이 켜는 기능이 아니라 결함 수리(a220 과 같은 성격).
- 롤백: a220 이미지(schema 38 같음, 백업 복원 불필요). 롤백 빌드는 다시 수량별 본전을 쓰므로 롤백 순간 같은 S1 모양 1회 격리 가능(운영 노출 0).

## Non-goals

- **I5 (복구 선택 둘째 방어층) — 만들지 않는다.** `SelectRecoverySnapshot` 에 저장 후보가 닿는 생산 경로 4곳(HEAD 재측정) 전부가 선택 전에
  derivation 을 검증하거나 저장 후보가 없다(evidence 질문 B 표). 둘째 층이 더 막을 수 있는 것은 DB 를 일관되게 위조하는 경우뿐(신뢰 경계 문제)이고,
  둘째 층은 정상 입력 두 모양(관측기 둘의 같은 주기 1.0R 기록 — a220 시험 6b, rung · level 후퇴 · 보호선 · 고점 같음 쌍)을 격리로 바꿔 손절을 멈춘다.
- 운영자가 비용 요율을 바꿔 재기동할 때의 같은 모양 격리(기존 동작) — 이번 수리로 바뀌지 않음, issues 로.
- 본전 계산의 정확한 십진 산술화(후보 a) · 선택기 수치 허용오차(후보 b).
