# a218 design — KR 추적 하한 overlay

근거 표기: `evidence.md` = 1차, `evidence2.md` = 2차, `evidence3.md` = 3차. Bn 은 3차가 `1ec901053` 에서 다시 뽑은 `analysis/ast-evidence/` 번호다.
AST 없이 손으로 읽은 주장은 「추정」 으로 적었고, 1.3 에서 AST · 시험으로 바꾼다.

## 사용자 결정(2026-12-03)

| # | 결정 |
|---|---|
| 1 | 엔진 overlay 하한, 모든 포지션 · 정책(a150 과 같은 계열의 자리) |
| 2 | 첫 상승 = 비용 포함 본전(`breakEven`) |
| 3 | KR: 트리거 T = watermark 수익률 +1.2% 이상, 추적 폭 W = 2.0%. US 는 끔 |
| 4 | 토글 거짓 = 바이트 동일, 기동 때 고정 |
| 5 | 새로 올린 부분만 한 주기 늦을 수 있음, 기존 손절 지연 0 을 시험으로 증명 |
| ① | RATCHET 은 overlay 가 복구 검사와 충돌하는 구간(다음 라인이 Partial)에서만 생략 |
| ② | 하한은 이번 관측가보다 낮을 때만 올림(켤 때 일괄 매도 없음) |
| ③ | a150 기존 지연 수리 — 저장 손절선이 이미 깨졌으면 보류 없이 무장 |
| ④ | 눌림 기록은 토글 ON 일 때만, v38 동반 표, 판정 tx 밖 |
| ⓐ | W 2.0% 유지 — 재시뮬(KR 63건) 낙관 경계는 1.5% 가 앞서나, 눌림 기록으로 1.5% 통과를 실측한 뒤 재결정 |
| ⓑ | a150 이미 깨진 손절 수리(D4)는 토글과 무관하게 항상 적용 — 결정 4 의 예외로 승인 |
| ⓒ | RATCHET 1.0R 통과 주기 격리(OFF 결함, evidence3 N2)는 a218 뒤 별도 change |
| ⓓ | 편입 포지션의 기준가 = 편입 관측가(adoption.go:288) 그대로 진행 |

## D1 overlay 자리와 식

- 자리: `ExitObserver.judge`, `breakEven` 계산(B6 L1042) 바로 뒤 · kind switch(B7 L1047) 앞. 본전 계산이 실패하면 이미 반환하므로 overlay 는 본전이
  있을 때만 돈다(evidence3 §6). a150 overlay(workingSet B31 L740-743)는 가격을 읽기 전이라 그 자리에는 못 둔다 — 관측가가 필요하다(결정 ②).
- 대상: 토글 참 ∧ `clock.ParseMarket(m.position.Market) == KR` ∧ LADDER 또는 RATCHET(정책 · 출처 무관 — 편입 · 엔진 진입 · 편입 사본 · REAPPLY 행 모두).
- 계산(`riskcalc` decimal · `CompareDecimal` 비교. 본전은 `breakEven` 이 costs 패키지 float64 결과로 주는 값 그대로 — costs.go:670, r2 P3-8):
  - `watermark = max(m.state.HighWater, quote.Price)`
  - `armed = watermark ≥ m.state.EntryPrice × (1 + 0.012)` — 경계 포함
  - `floor = max(breakEven, watermark × (1 − 0.020))`
- 적용 조건: `armed ∧ floor > m.state.Baseline ∧ floor < quote.Price`. `m.state.Baseline` 은 a150 이 이미 올렸으면 그 값이다(둘 중 큰 쪽이 남음).
- 적용: `m.floorExpectedState == nil` 이면 올리기 **전** 행을 복사해 `floorExpectedState` 로 둔다(a150 이 이미 세웠으면 그대로 — 저장 행 그대로이므로).
  그다음 `m.state.Baseline = floor`. 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 · generation 은 건드리지 않는다.
- 결정 ② 가 결정 5 의 「기존 손절 지연 0」 을 a218 쪽에서 보장한다: 저장 보호선이 이미 깨졌으면(`quote < baseline`) `floor > baseline > quote` 라 적용 조건이
  거짓 → overlay 없음 → 그 경로는 OFF 와 같다. a218 overlay 는 스스로 그 주기의 돌파를 만들 수 없다(evidence3 §4).
- 상수는 새 파일 `internal/app/engine/a218_trailing_floor.go` 에 근거 주석과 함께 둔다(설정화 안 함 — 2026-12-02 「손절 % 설정화 보류」 와 같은 이유).
  비용 모형상 floor 가 본전보다 높아지는 것은 watermark ≈ +2.55% 부터다(KR DefaultModel 본전 ≈ +0.50%). 그 아래는 본전이 하한이다.
- 정규화(r1 P3-1, 1.3 (가) 실측 — Manager 결정 2026-12-03): 기존 baseline 의 관례는 평가기의 `formatPrice` 하나다(정확한 십진 표기, 비종결이면 12 자리 올림,
  호가 무시 — rung lock 은 ladder.go:509, 입력 보호선은 ladder.go:364 를 거침; admitted StopPrice 는 전략 문자열 그대로). 하한 값도 **같은 `formatPrice` 관례**로
  만든 뒤 D1 조건(`> baseline`, `< quote`)을 판정한다. `formatPrice` 는 exitpolicy 비공개(decimal.go:138)라 엔진은 같은 표기를 내는 공개 경로를 쓰거나
  exitpolicy 에 내보낸 래퍼를 둔다(구현 선택). 재상향 고리가 없는 근거는 표기가 아니라 `CompareDecimal` 수치 비교다(r2 P3-6). 호가 정규화는 넣지 않는다 — baseline 이 주문가가 되는 대체 갈래(`exitFallbackLimit` L295 · `sellIntent`
  L1863)는 생산 `submit` 호출(record L1478)이 늘 양의 관측가를 넘겨 닿지 않고, 닿더라도 모든 기존 baseline 과 같은 처지다(issues 후보).

## D2 커밋 경로(새 저장 경로 없음)

- overlay 가 올리면 저장 line 의 보호선과 달라져 `requiresFullJudgement` L1204 둘째 항이 참 → 전체 판정 `record` → `recordExitJudgementTx`(evidence3 §2).
  하한이 다시 오르지 않는 주기는 overlay 조건이 거짓이라 refresh 경로 그대로다.
- `floorExpectedState` 가 있으면 저널 울타리(B12-B17 L448-464)가 그 주기에 읽은 행과 비교하고, 복구 선택 실패는 격리가 아니라
  `ErrExitObservationConflict`(B38 L550)가 된다. overlay 는 반드시 `floorExpectedState` 와 함께 간다(evidence2 E2 — 없으면 같은 실패가 격리가 된다).
- 평가기는 `ComputeProtectedStop` 의 `max(previous, …)` 로 overlay 값을 previous 로 받으므로 단조 규칙(exit-policy spec 기준선 단조)과 맞다.
- `checkLadderPolicyStillFits`(exitloop.go:1286-1312, 생산 호출자 judgeLadder B2 하나)는 하한이 들어간 값을 받는다(B5 L1301 — 1.3 (나) 확인).
  비교값은 **a218 하한을 넣기 전 값**(a150 이 올렸으면 그 값)으로 한다 — `managed` 에 그 값을 담는 필드 하나를 두고 D3 되돌림 값으로도 같이 쓴다.
  **D4 로 a150 하한을 뺀 주기에도 이 비교값은 a150 이 올린 값 그대로다**(r2 P3-1): 저장 보호선과 비교하면 「저장 보호선 < lock ≤ admitted floor」 이고 관측가가
  저장 보호선 아래인 포지션이 매 주기 거절돼 손절이 무장되지 않는다. 판정 입력 · 울타리만 빼고 표 교체 방어의 비교값은 지금 코드와 같게 둔다.
  `floorExpectedState.Baseline`(a150 상향 전 값)과 비교하면 「저장 보호선 < lock ≤ admitted floor」 포지션이 매 주기 거절돼 손절 판정이 멈춘다(1.3 (나) — 기각).
  a150 의 기존 동작은 바꾸지 않는다.

## D3 하한을 빼고 판정하는 경우(결정 ① · 결정 5 · 리뷰 r1 P2-1 · P2-2 · N1)

원칙: **a218 하한은 발의가 없는 주기에만 커밋한다. 그 밖에는 하한을 빼고(OFF 와 같은 입력으로) 다시 평가한다.**
그러면 a218 의 울타리(`floorExpectedState`)는 발의와 같은 주기에 서지 않아, record B5 보류 · 정리 갈래 · pending 해제(r1 P1-1)와 만나지 않는다.

- 처음부터 빼는 경우: `m.reJudge` 참(격리 재판정의 한 번뿐인 기회를 울타리 충돌로 태우지 않음 — r1 P2-2, exitloop.go:1036 · exit_snapshot.go:783-786).
- 넣고 평가한 뒤 빼는 경우(a218 이 바꾼 `m.state.Baseline` · `floorExpectedState` 를 overlay 전 값으로 되돌린 뒤 같은 관측가로 다시 평가):
  (a) 그 평가 결과에 실행 가능한 발의가 있음 — 보호 발의(평가기 후보 > 관측가, r1 P2-1)든 익절(rung 승격, N1)이든. 하한 없이도 같은 발의가 나오므로 그 주기는
      OFF 와 같이 무장되고, 하한은 다음 무발의 주기에 커밋된다.
  (b) 같은 저장 line 과 그 평가 스냅숏을 `exitpolicy.SelectRecoverySnapshot` 에 넣어 오류(RATCHET 0.8R ≤ r < 1.0R — 다음 라인 Partial 의
      `NextProtection = decision.Baseline`, snapshot.go:389, evidence3 §3). OFF 에도 B8 이 나는 RATCHET 1.0R 통과 주기(N2)도 여기서 빠지므로 그 주기의
      결과는 OFF 와 같다(격리) — 하한이 B8 을 만들지도 감추지도 않는다.
- 되돌릴 때 a150 이 workingSet 에서 이미 올린 값과 울타리는 그대로 남긴다(되돌림 대상은 a218 이 바꾼 것만 — 시험으로 고정).
- 비용: 하한이 오르는 주기에만 평가 한 번 더(순수 함수).
- 편집 자리: 평가 스냅숏은 `judgeLadder` · `judgeRatchet` 안에서 생기므로 재평가는 그 두 함수(또는 둘이 부르는 새 헬퍼)에 들어간다. 1.3 에서 AST 로 자리를 정한다.
- 1.3 (다) 에서 엔진이 가진 저장 line(`m.state.Snapshot`)이 tx 가 다시 읽는 행과 같은 입력인지 확인한다(울타리가 snapshot ID 를 비교 — r1 추정).

## D4 a150 floor 가 이미 깨진 저장 손절선을 늦추지 않게(결정 ③) — 토글 무관

- 지금: a150 은 가격을 읽기 전(workingSet B31 L740-743)에 admitted stop 으로 판정 입력 보호선을 올리고 울타리를 세운다. record B5 L1387 은 가격 조건 없이
  발의를 보류한다 → 저장 손절선이 이미 깨진 주기에도 손절이 한 주기 늦다(evidence3 §4). pending 이 있으면 정리 갈래의 pending 해제가 같은 주기 울타리를
  반드시 깨므로(r1 P1-1, exitloop.go:1772-1777 · apply_hook.go:894-895 · exit_state.go:464) B5 조건만 바꾸는 수리는 부족하다.
- 바꿈: judge 에서 관측가를 받은 뒤, `floorExpectedState != nil ∧ quote < floorExpectedState.Baseline`(저장 손절선이 이미 깨짐)이면 그 주기에는
  a150 하한을 빼고(`m.state = *floorExpectedState`, `floorExpectedState = nil`) 판정한다. 그 주기는 a150 이 없던 경로와 같아 같은 주기에 손절이 무장된다.
  a218 하한도 같은 이유로 걸리지 않는다(D1 의 `floor < quote`). 비교는 평가기와 같은 엄격 `<`.
- record B5 는 고치지 않는다. 관측가 ≥ 저장 손절선인 a150 상향 주기의 보호 발의(새 a150 하한이나 그 주기 합성 후보 — rung lock · trail — 때문에 생긴 돌파)는
  지금처럼 한 주기 보류된다(결정 5 가 허용한 지연, 기존 동작, main spec 의 「Breached floor survives restart」 와 같다 — r2 P3-2).
- N1 의 a150 쪽(a150 상향 주기와 LADDER rung 승격이 겹치면 그 rung 익절이 안 나옴)은 기존 결함이고 a150 상향은 admission 뒤 한 번이라 드물다 — 이 change 는
  손대지 않고 issues 후보로 둔다(a218 쪽은 D3 (a)로 생기지 않음).
- main spec `risk-management` 「Admitted protection floor recovery preserves concurrent protection」 을 MODIFIED 로 고친다(r1 P1-2).
- 이 수리는 토글이 거짓이어도 a150 floor 가 있는 주기의 동작을 바꾼다 → 결정 4 의 예외(D7). 손절을 빠르게 하는 쪽만이다.

## D5 눌림 기록(결정 ④)

- 표 `exit_giveback_marks`(스키마 v38, 추가만): `position_id`, `instance_seq`, `lifecycle_generation`, `threshold_bp`(50 · 100 · 150 · 200 CHECK),
  `high_water`, `observed_price`, `observed_at`, PK(`position_id`, `instance_seq`, `lifecycle_generation`, `threshold_bp`) — 재편입은 같은 instance_seq 에서
  `lifecycle_generation` 만 올리므로 그것까지 키에 넣는다(r1 P2-3, apply_hook.go:733-745). `INSERT … ON CONFLICT(PK) DO NOTHING`(PK 충돌만 무시 — CHECK 위반은 오류, 구현 리뷰 r1 P3-3). 기존 표 · 색인 무편집. 롤백은 백업 복원(a217 v37 과 같은 규칙).
- 계산: 토글 참 ∧ KR ∧ armed(D1 과 같은 식)인 포지션에서 `giveback = (watermark − quote) / watermark`. 넘은 임계마다 한 행. 「처음 지남」 은 PK 가 보장하고,
  같은 주기 반복 쓰기를 줄이려 엔진 메모리에 기록한 (포지션, instance_seq, lifecycle_generation, 임계) 집합을 둔다 — 쓰기가 커밋된 뒤에만 넣고,
  이번 주기 관리 목록에 없는 포지션 키는 지운다(r1 P2-4 · P3-6). 재기동하면 비고 PK 충돌 `DO NOTHING` 이 중복을 막는다.
- 자리: `ObserveOnce` 끝, `settleUnobserved`(exitloop.go:570) **뒤** 한 번. 판정이 쓰는 관측가를 순회 중 메모리에 모으고 끝에서 한 tx 로 쓴다.
- 대기 상한(1.3 (사) 실측 · r2 P2-2 — Manager 결정 2026-12-03): context 기한은 SQLite busy 대기를 끊지 못한다(250 ms 기한 → 4.5~4.7 s 뒤 `SQLITE_BUSY`,
  `analysis/experiments/d5_busy_deadline_probe.*`). 그래서 이 쓰기는 **전용 핸들**(같은 저널 파일, `SetMaxOpenConns(1)`, `busy_timeout = 50`, 같은 `_txlock`)로
  한다. conn 단위 PRAGMA 는 기각 — 되돌림이 빠지면 공유 판정 연결이 50 ms 로 남아 판정 tx 가 경합마다 실패한다.
  - 불변식 예외: journal.go:170-174 의 「single-writer … one connection」 은 판정 · 체결 쓰기의 직렬화다. 전용 핸들은 그 밖의 쓰기 하나만 맡고 잠금을 INSERT 몇 줄
    동안만 쥔다(그동안 판정 tx 는 기존 busy 5 s 안에서 기다림). 이 예외는 저널 주석에도 적는다.
  - tx 는 `defer` 롤백(패닉 중에도 실행) → recover. 바쁘면 그 주기 기록을 버리고 다음 주기에 다시 시도(메모리 집합은 커밋 성공 뒤에만 갱신).
  - 핸들 수명은 엔진 저널과 같고(기동에 열고 종료에 닫음), 토글이 거짓이면 열지 않는다.
  구조화 로그는 기각: 엔진 로그는 json-file 10 MB × 3 이고 재배포 때 사라져 몇 주치 근거를 못 남긴다(compose.yaml:81-85).
- 실패 · 패닉: 함수 안에서 recover · 로그 한 줄(가격 · 수량 없음), 판정 · 무장에 영향 0. 다음 주기에 같은 임계를 다시 시도.
- 결정 ④ 와 정보: W = 2.0% 로 팔리기 전 0.5 · 1.0 · 1.5% 첫 통과는 관측된다 — 나중에 W 를 좁힐지 판단할 근거. 넓힐지는 판단할 수 없다(팔린 뒤 경로가 없음).

## D6 토글 · 설정 · audit

- `engine.exit_trailing_floor`(bool, `omitempty`, 기본 거짓). `Engine.ExitTrailingFloor` + raw 포인터 병합 — `exit_source_age_report`(a163) · `cancel_external_opposite_buy`
  (a197)와 같은 모양(engine.go:61-68 · 290-292 · 370-375). `engine.exit_policy` 블록 밖이라 `SaveEngineExitPolicy` 의 값 범위 교체가 건드리지 않는다(evidence3 §6).
- 기동 때 고정: `exitwiring.go` 에서 로드된 설정으로 옵션을 덮는다(L357-360 과 같은 규칙). 주기마다 다시 읽지 않는다.
- audit: a197 처럼 기동 때 별도 `RecordChange` 한 행(engine.go:493-498 선례 — r1 P3-3). `recordGateSettings` 목록은 건드리지 않아 a163 · a208 끝 위치 핀이
  안 깨진다. a166 shapes 영향은 1.3 (마) 에서 확인.
- 콘솔 화면 변경 없음(설정 파일로만 켬, a208 선례). 콘솔 설정 저장이 이 키를 이월하는지 시험으로 고정.

## D7 OFF 와의 관계

토글 거짓이면: D1 overlay 함수는 첫 줄에서 반환, D3 사전 검사 없음, D5 기록 함수 호출 없음. 판정 · 발의 · 기존 표 행은 현재와 같다.
예외는 D4(토글 무관 수리 — a150 floor 가 있고 저장 손절선이 이미 깨진 주기만)와 스키마 v38 의 빈 새 표뿐이다.
D2 의 `checkLadderPolicyStillFits` 수리를 a150 에도 넓히게 되면 그것도 예외가 되므로 Manager 결정 뒤에만 넣는다.

## D8 결과로 바뀌는 것(사용자 알림 대상)

- HYBRID_50 러너(최종 rung +6.5% 뒤 6.5% 추적)는 실질적으로 2.0% 추적이 된다. 다만 rung 잠금(+3.8%)이 더 높은 구간이 있어 실제 차이는 고점이 약 +11% 를
  넘은 뒤부터다(evidence2 E4).
- 편입 보호선 사본 · REAPPLY 포지션도 대상이다. a217 REAPPLY 의 「보호선 max(현재, 새 값)」 는 overlay 로 커밋된 보호선을 유지한다(추정 — 시험 3.1-13).
- 엔진 진입 포지션: identity 를 안 바꾸므로 `strategyProtectionMatchesExit` 를 통과한다(baseline 미비교, evidence Q2-1) — 시험 3.1-12 로 고정.
- 토글을 켤 때 이미 고점 대비 2% 넘게 빠진 열린 포지션은 결정 ② 로 하한이 걸리지 않는다. 가격이 하한 위로 돌아오면 그때부터 걸린다.
- **편입 포지션의 기준은 매수 원가가 아니라 편입 관측가다**(`EntryPrice = adoption.ObservedPrice`, adoption.go:288 — r1 P2-5). 그래서 「+1.2%」 와 「비용 포함
  본전」 도 편입 순간 가격 기준이다. 근거 집계(MFE · 실현%)도 같은 기준이라 증거와는 맞지만, 사용자 체감(매수가 기준)과 다를 수 있다 — 사용자 고지 대상.
- a217 REAPPLY 로 운영자가 승인해 보호선을 낮춘 포지션도, 토글이 켜져 있고 조건이 맞으면 다음 주기에 하한이 다시 올린다(PlanReapply B13 L173 max 규칙과 별개 —
  1.3 확인). 「모든 포지션」 결정의 결과이며 사용자 고지 대상.
- 하한은 커밋된 뒤에만 손절 판정에 남는다. D3 로 빠진 주기 · 울타리 충돌 주기에 가격이 하한 아래로 갭하면 그 하한은 걸리지 않는다(그 주기 결과는 OFF 와 같음,
  r1 P3-4).
- 보호선이 왜 올랐는지는 이벤트에 `WinningReason = previous` 로만 남는다(r1 P3-2) — 이 change 는 이유 표기를 더하지 않는다(issues 후보).
- **한 번 튄 고가 · 배당락 갭(gstack 리뷰 P2-1)**: watermark 는 관측 한 번으로 정해진다(시세 거름은 0 이하 · NaN · Inf 뿐, 여러 주기 확인 없음).
  NXT 장전 · 장후의 얇은 체결이나 VI 직후의 튄 가격 한 번이 하한(그 가격 × 0.98)을 커밋하면, 다음 주기 정상 가격이 그 아래일 때 전량 손절이 나간다.
  고점 · 하한을 배당락 · 권리락에 맞춰 고치는 코드도 없어, 하한이 관측가 바로 아래(최대 2%)인 포지션은 배당락일 갭하락에 시가 전량 청산될 수 있다(배당은 받음 —
  손실은 아니나 되돌릴 수 없는 매도). 정직한 비교: 기존 LADDER rung lock 도 한 번 관측된 watermark 로 rung 이 서므로 튄 가격 노출 자체는 새 종류가 아니다.
  a218 이 더하는 것은 고점 2% 아래의 추적선과, 그 때문에 배당락 갭이 매도로 이어지는 경우다. 토글을 켜기 전 사용자 고지 · 결정 대상. 수리(여러 관측 확인 · 배당락 조정)는 issues 후보.
- **울타리 충돌 소음(gstack 리뷰 P3-3)**: 하한이 서는 발의 없는 주기에 workingSet 읽기와 판정 tx 사이로 부분 체결 · 콘솔 REAPPLY 가 끼면, a218 울타리 대조가
  `ErrExitObservationConflict` 로 그 주기를 거절해 `exit.cycle_failed` 줄이 남고 그 주기의 고점 · state-only rung 이 저장되지 않는다(다음 주기 다시 판정).
  발의 주기는 D3 이 OFF 입력으로 돌리므로 손절 지연은 0 — 활발한 체결 중 실패 줄이 늘어나는 소음일 뿐이다.
- `exit-policy` 「Baseline Ratchet」 식에서 하한은 「이전 기준선」 자리로 들어간다. 그래서 RATCHET 레벨이 BREAKEVEN 미만이어도 기준선이 본전 이상일 수 있다
  (r1 P2-6 — 새 요구에 명시).

## 시험(RED 먼저, 새 시험 파일 우선)

1. 토글 거짓: 대표 시나리오(LADDER · RATCHET · 편입 · 엔진 진입 · 돌파 · 익절, a150 floor 없는 경우)의 기록 판정이 현재 HEAD 와 같음 + overlay · 재평가 ·
   기록 함수 미호출(구조 단언). D4 의 OFF 변화는 6 · 6p 로 따로 고정(r1 P3-5).
2. KR LADDER(관측가 > 본전 · 그 주기 발의 없음 · 활성 rung 이미 있음): watermark +1.19% → 하한 없음, +1.20% 정확히 → 보호선 = 본전(경계 포함).
3. watermark +3.0%, 관측가 +2.9%(그 주기 rung 승격 없음) → 보호선 = watermark × 0.98(본전보다 높음).
4. 하한 ≥ 관측가 → 하한 없음(결정 ②) — 켜는 첫 주기 낡은 고점 경우 포함.
5. 저장 보호선 아래 관측(토글 참) → 하한 없음 · 같은 주기 무장(지연 0).
6. a150 floor 상향 + 저장 보호선 아래 관측 → a150 하한 빠짐 · 같은 주기 무장(D4, 지금은 실패 — RED).
6p. 6 과 같은데 pending 발의가 있음 → 같은 주기 정리 · 무장, 울타리 충돌 없음(r1 P1-1, 지금은 실패 — RED).
7. a218 하한 상향 주기 + LADDER rung 승격 → 하한 빠짐 · 같은 주기 익절 무장 1 건 · 다음 무발의 주기에 하한 커밋(D3 (a)).
8. a218 하한 상향 주기 + 평가기 후보가 관측가 위(보호 발의) → 하한 빠짐 · 같은 주기 무장(ON/OFF 결과 동일, r1 P2-1).
9. a150 floor 상향 + 새 a150 하한 때문에만 생긴 돌파 → 한 주기 보류, 다음 주기 무장(기존 동작 유지).
10. RATCHET BREAKEVEN · taken 0 · r 0.9 → 하한 빠짐, 커밋 성공, 고점 저장(충돌 고리 없음).
10b. RATCHET taken 0 · r 0.9 → 1.05(1.0R 통과, N2) → 결과가 OFF 와 같음(격리 포함).
11. RATCHET HALF_RISK r 0.6 · PARTIAL_LOCK r 1.5(taken > 0 — taken 0 이면 부분익절 발의로 하한이 빠짐) → 하한 적용, 커밋 성공(r2 P3-4).
12. 엔진 진입 strategy protection 포지션 → 하한 적용, protection 일치 latch 없음.
13. a217 REAPPLY 뒤 · 전 하한 보호선 유지(max 규칙).
14. 단조 property: 임의 관측열에서 보호선 비감소, 하한 보호선 < 그 주기 관측가.
15. `checkLadderPolicyStillFits` 의 비교값 = a218 하한 전 값(a150 이 올렸으면 그 값): (가) a218 하한만 오른 주기 → 하한 전 값, (나) a150 + a218 → a150 값,
    (다) D4 로 a150 을 뺀 주기 → 여전히 a150 값(「저장 보호선 < lock ≤ admitted floor」 · 관측가 < 저장 보호선 → 같은 주기 손절 무장, r2 P2-1 · P3-1).
16. US 포지션 → 하한 · 기록 없음. 본전 계산 실패 → OFF 와 같은 거절.
17. reJudge 주기 → 하한 없음, 재판정 기회 보존(r1 P2-2).
18. D3 되돌림이 a150 값 · 울타리를 남김(a150 + a218 같은 주기).
19. 눌림 기록: 임계별 첫 통과 1 행, 반복 주기 쓰기 없음, 재편입(같은 instance_seq · 새 lifecycle_generation) 뒤 다시 기록, 토글 거짓이면 0 행 · 핸들 안 엶,
    보유에서 빠진 포지션 키 정리. 실패 격리는 **다음 주기**로 잰다(r2 P2-3): 쓰기 중 패닉 · 오류 · busy 주입 → 다음 주기 판정 tx 성공 · 잠금 잔류 없음 ·
    판정 연결 busy_timeout 5000 그대로. 시간은 **기록 함수 호출 구간만**: 다른 연결이 쓰기 잠금을 쥔 동안 ≤ 50 ms + 여유 · 기록 버림(1.3 탐침과 같은 방법).
20. 설정: 기본 거짓, 파일 로드, 콘솔 공통 정책 저장 뒤 키 보존, 기동 audit 행.
21. 스키마 v37 → v38 마이그레이션, schema_test 표 목록.
22. 울타리: 하한 주기에 행이 바뀌면 `ErrExitObservationConflict` · 아무것도 안 씀(기존 동작 유지).

## 변이 원장(최소)

경계 `≥` → `>`(트리거) · watermark 에서 관측가 빼기 · armed 를 관측가 기준으로 · `floor < quote` 제거 · `floor > baseline` 제거 · floorExpectedState 를 안 세움 ·
KR 조건 제거 · W 를 본전만으로 · 본전 대신 진입가 · D3 (a) 발의 검사 제거 · D3 (b) 복구 사전 검사 제거 · D3 되돌림 누락 · 되돌린 뒤 하한 판 평가 · recovery policy 를
그대로 넘김 · D3 되돌림이 a150 값까지 지움 · reJudge 생략 제거 · D4 가격 조건 제거 · D4 를 원래대로 · D4 를 D1 · D3 뒤로 옮김 · 토글 무시(항상 참) · 기동 고정 대신
주기 재읽기 · 기록을 판정 tx 안으로 · 기록을 settleUnobserved 앞으로 · 전용 핸들 대신 판정 연결(busy 5 s) · 기록 tx 롤백 누락 · 커밋 전 메모리 집합 갱신 ·
PK 의 lifecycle_generation 제거 · `checkLadderPolicyStillFits` 에 하한 값 · 같은 곳에 a150 상향 전 값(저장 보호선) · audit 행 제거.
닿음 확인 · 무변이 대조군 GREEN 뒤.
