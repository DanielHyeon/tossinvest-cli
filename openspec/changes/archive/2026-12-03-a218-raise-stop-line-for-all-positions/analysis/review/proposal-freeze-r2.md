# a218 proposal-freeze 적대 리뷰 — 2회차(마지막)

대상: `/home/daniel/tossos-work/a218` HEAD `44cb2857a`(읽기만, `git status` 깨끗 — 전후 확인). 실험 코드 없음. 근거는 코드 읽기와
`openspec validate a218-raise-stop-line-for-all-positions --strict`(통과)다. 시험 · 변이는 돌리지 않았다.

판정: **수정 뒤 freeze**. P0 0 · P1 0 · P2 3 · P3 8. r1 의 P1 2 · P2 7 은 문서에 반영됐다. 새 결함은 D2 시험 문구(P2-1)와 D5(P2-2 · P2-3)에 있다.

## 확인된 것(문제 없음)

- **D3 의 「하한 없이 다시 평가 = OFF」 는 맞다** — 확인함(코드).
  - LADDER 의 돌파는 합성 보호선 기준이다(ladder.go:446 `observed.Cmp(baseline) < 0`, baseline = max(입력, lock, trail)). RATCHET 도 같다(ratchet.go:422).
    하한 F 가 관측가 q 보다 낮으면(D1) `q < max(F, X)` 와 `q < X` 는 같은 명제다. 그래서 돌파 여부와 익절 발의 여부(ladder 6·7단계, ratchet 5단계는
    baseline 을 읽지 않음)는 하한이 있든 없든 같다.
  - 바뀌는 것은 CurrentProtection · Raised · WinningReason · InputDigest/SnapshotID/DecisionID, 그리고 RATCHET 의 NextProtection(snapshot.go 의
    nextRatchetLine `protection := decision.Baseline`)뿐이다.
  - 따라서 (a) 「실행 가능한 발의」 검사는 OFF 가 발의를 내는 주기와 정확히 겹친다. 되돌린 뒤 입력(m.state · pending · rung · 관측 · observationID)도 OFF 와 같다.
  - pending 때문에 억제된 발의는 `Orderable` 이 거짓이라(snapshot.go:55) 하한이 커밋된다. record 도 `orderable` 이 거짓이라 B5 · 정리 갈래를 타지 않는다.
  - 평가 오류 · 알림이 두 번 나는 경로: 하한 때문에 생기는 평가 오류는 없다. baseline 검증은 `positive` 와 `ComputeProtectedStop` 의 max 뿐이고
    `canonicalNumber` 에는 자릿수 상한이 없다. `clearRefused` 를 두 번 부르는 것뿐이다.
- **매 주기 발의가 나는 포지션에서 하한이 영원히 커밋되지 않는 경우**: 발의가 무장되면 pending 이 다음 주기를 억제하므로, 영구 미커밋은 무장 실패가 반복될 때뿐이다
  (정리 실패 · ErrProposalPending). 그 주기들의 결과는 OFF 와 같으므로 OFF 보다 나빠지지 않는다. RATCHET BREAKEVEN · taken 0 · 0.8R ≤ r < 1.0R
  에서 하한이 한 번 들어간 뒤 더 오르지 않는 것은 사용자 결정 ① 그대로다.
- **D4 는 현재 코드보다 나쁘지 않다** — 확인함(코드, 예외는 P3-1).
  - 관측가가 저장 보호선보다 낮으면 a150 없는 평가도 반드시 돌파를 낸다. 발의는 같은 Ratio "1" 전량이다.
  - workingSet L741 의 사본은 L743 대입 직전 값이라 a150 이 없는 경로와 같다.
  - 재기동 시나리오(관측가 ≥ 저장 보호선)와 다른 generation(울타리 nil)은 바뀌지 않는다.
  - 엄격 `<` 를 저장 보호선(`floorExpectedState.Baseline`)과 비교하는 것은 평가기의 돌파 조건과 맞다.
  - MODIFIED 본문은 main 과 한 문장 · 한 시나리오만 다르다(diff 로 확인).
- **D1 수치**: 트리거 `≥` · 적용 `floor < quote` · 평가기 `<` 는 서로 맞는다.
  - KR 비용은 비례식이다(costs.go:485-514, 최소 수수료 없음). 부분익절 뒤의 본전은 float ulp 차이만 난다. 그 차이가 하한을 미세하게 올리면 커밋 한 번이 늘 뿐(보수 방향)이다.
  - 다음 주기 재계산 값은 수치로 같아(`CompareDecimal`) 재상향 고리가 없다.
- **D2**: a218 하한 전 값과 비교하면 OFF 와 같다. 더 높은 값과 비교하면 표 교체 방어만 느슨해지므로 그 선택은 맞다. 단 시험 15 가 이와 반대다(P2-1).
- **requiresFullJudgement**: 하한이 오르는 주기에는 `CurrentProtection` 이 저장 line 과 달라 항상 record 경로로 간다. `ChangedFromState` 가 하한 값을
  previous 로 받는 것은 a150 선례와 같다. exit_events 행은 Changed 와 무관하게 쓰인다(exit_state.go:623 부근).

## P2

### P2-1 시험 15 가 개정 D2 와 반대다 — 그대로 구현하면 1.3 (나) 에서 기각한 결함이 다시 들어간다 — 확인함(문서)
- design 시험 15: 「`checkLadderPolicyStillFits` 가 **저장 보호선으로** 판정(D2)」.
- 개정 D2 와 review.md (나): 비교값은 **a218 하한 전 값(a150 이 올렸으면 그 값)** 이다. 저장 보호선(`floorExpectedState.Baseline`)과 비교하면
  「저장 보호선 < lock ≤ admitted floor」 포지션이 매 주기 거절되어 손절 판정이 멈춘다(edit-surface (나) 3).
- 변이 원장에 「같은 곳에 a150 상향 전 값」 이 있다. 그런데 시험 15 를 문구대로 쓰면 이 변이가 GREEN 이 되고 올바른 구현이 RED 가 된다.
- 수리: 시험 15 를 다음처럼 고친다. 「a218 하한이 선 주기의 비교값 = a218 하한 전 값. a150 + a218 같은 주기에는 a150 값. a218 이 없으면 m.state.Baseline(OFF 와 같음)」.

### P2-2 D5 의 「전용 연결 또는 conn 단위 busy_timeout — 구현이 고름」 은 두 선택지 모두 저널의 명시 불변식을 건드리고 남는 부작용을 막는 규정이 없다 — 확인함(코드) · 영향은 추정
- 불변식 원문(journal.go:170-174): 「One connection: the journal is a single-writer store, and serialising every statement onto one connection is what makes
  "BEGIN IMMEDIATE then commit then submit" hold without SQLITE_BUSY races between pooled connections.」 `SetMaxOpenConns(1)` 이다.
  DefaultBusyTimeout(journal.go:29-36)은 알림 lease 상한의 입력이기도 하다.
- 선택지 A — 공유 연결 하나에 conn 단위 `PRAGMA busy_timeout=50`:
  - 되돌리기를 건너뛰면(패닉 후 recover, 종료 시 ctx 취소로 되돌림 Exec 실패) 그 연결이 50 ms 로 풀에 돌아간다.
  - 그 뒤 판정 tx(`BEGIN IMMEDIATE`)는 콘솔 · CLI 같은 다른 프로세스가 쓰기 잠금을 쥘 때마다 50 ms 만에 `SQLITE_BUSY` 로 실패한다.
    record 는 오류를 반환하고 손절은 무장되지 않는다. 경합이 이어지면 주기마다 반복된다(안전 불변식 4).
- 선택지 B — 엔진 안의 두 번째 쓰기 핸들:
  - 기록 tx 를 롤백 없이 남기면(패닉 경로에서 `defer tx.Rollback()` 누락) 그 핸들이 쓰기 잠금을 계속 쥔다.
    그러면 판정 tx · 체결 훅을 포함한 모든 주 핸들 쓰기가 5 s 뒤 `SQLITE_BUSY` 로 실패한다. 이것도 손절 무장 실패다.
  - 정상 경로에서도 프로세스 안 쓰기가 처음으로 풀 대기 대신 SQLite busy 대기를 하게 된다. 시간은 fsync 한 번 정도다.
- design 은 이 불변식을 적지 않는다. 시험 19 · 변이 원장에는 「다음 주기 판정이 성공하는가」 와 「주 연결의 busy_timeout 이 5000 으로 남는가」 가 없다.
- 수리:
  - (1) design 에서 하나를 고른다. 이 저장소 관례로는 B 가 덜 위험해 보인다(추정). readonly.go 가 별도 핸들 선례다.
  - (2) 불변식 예외와 그 근거를 적는다.
  - (3) 시험을 더한다: 기록 함수에 패닉 · 시간 초과를 주입한 뒤 **다음 주기**의 판정 tx 가 외부 쓰기 경합 없이 성공한다. A 라면 주 연결의
    `PRAGMA busy_timeout` = 5000 을 단언한다. B 라면 기록 함수 반환 뒤 다른 연결의 `BEGIN IMMEDIATE` 가 즉시 성공한다.
  - (4) 변이를 더한다: 「busy_timeout 되돌림 누락」 · 「기록 tx 롤백 누락」.

### P2-3 시험 19 의 두 단언은 공허하거나 충족할 수 없다 — 확인함(코드 · 1.3 탐침)
- 「쓰기 오류 · 패닉 주입 → 판정 결과 불변」: 눌림 기록은 `ObserveOnce` 끝, 모든 판정과 `settleUnobserved` 뒤에 돈다(D5). 같은 주기의 판정은 이미 끝났으므로
  이 단언은 어떤 구현에서도 참이다. 실제 위험은 남는 부작용이고(P2-2), 그것은 **다음 주기**에만 보인다.
- 「다른 연결이 저널 쓰기 잠금을 쥔 동안 주기 소요 ≤ 50 ms + 여유」: 판정된 포지션은 매 주기 쓰기 tx 를 연다. record 이거나
  `RefreshExitObservation` 이다(refreshObservation exitloop.go:1207-1226). 같은 잠금 아래에서 그 tx 들이 먼저 약 4.5~5 s 씩 기다린다
  (`analysis/experiments/d5_busy_deadline_probe.out.txt`). 그래서 주기 전체 시간으로는 이 단언을 만족할 수 없다.
  만족하지 못하면 구현자가 단언을 느슨하게 고칠 위험이 있다.
- 수리:
  - 시간 단언은 **기록 함수 호출 구간만** 잰다. 판정 뒤 · 기록 전에 잠금을 잡는 훅을 쓰거나, 기록 함수를 직접 부른다.
  - 패닉 · 오류 단언은 「다음 주기 판정 성공 · 잠금 잔류 없음」 으로 바꾼다(P2-2 (3)).

## P3

- **P3-1 D4 가 a150 을 뺀 주기의 `checkLadderPolicyStillFits` 비교값 — 추정(도달성 미증명).**
  - D4 는 judge 에서 a150 을 빼므로, D2 가 말하는 「a218 하한 전 값」 은 저장 보호선이 된다. 이는 1.3 (나) 가 a150 포지션에 쓰면
    「매 주기 거절 → 손절 판정 정지」 라고 기각한 바로 그 값이다.
  - 「저장 보호선 < lock ≤ admitted floor」 이고 관측가가 저장 보호선 아래면 결과가 갈린다. 지금 코드는 한 주기 보류 뒤 무장한다.
    D4 를 적용하면 관측가가 계속 그 아래인 동안 매 주기 거절된다.
  - BTM 상 B5(거절)에 닿는 시험은 표 교체 시험 하나뿐이다(`function-logic/...checkladderpolicystillfits/branch-test-map.md`). 그래서 정상 운영에서의 도달성은 낮아 보인다.
  - 둘 중 하나는 틀렸다. (나) 의 위험 주장이 과장이었거나, D4 가 그 위험을 a150 쪽에서 다시 연다.
  - 수리: D4 주기의 D2 비교값을 명시한다(a150 값으로 비교하면 평가는 저장 보호선 · lock 합성으로 같은 주기에 손절). 시험 하나를 더한다.
- **P3-2 D4 의 「새 a150 하한 때문에만 생긴 돌파는 지금처럼 한 주기 보류」 는 조건식과 같지 않다 — 확인함.**
  저장 보호선 ≤ 관측가 < 합성 후보(rung lock · trail · 레벨 후보)인 돌파도 B5 에 보류된다. 기존 동작이라 악화는 아니다. 문구를
  「관측가 ≥ 저장 보호선이면 기존 B5 그대로(합성 후보 돌파 포함)」 로 고치고 issues 후보에 둔다.
- **P3-3 risk-management 새 시나리오가 과대 주장한다 — 확인함.**
  「with or without a pending proposal … the protective proposal is armed in the same cycle」 은 두 경우에 거짓이다.
  pending 이 이미 손절이면 평가기가 억제한다(ladder.go:448 · ratchet.go:423 SuppressedPending). 정리가 실패하면 `ArmSuppressedWorkingOrder` 다.
  본문의 「judged and armed without suppression」 도 같다. 「that cycle is judged exactly as a position without the admitted floor」 로 고치면 시험 6 · 6p 와 맞는다.
- **P3-4 시나리오 · 시험의 전제가 빠졌다 — 확인함(평가기 코드).**
  - 시험 11 의 「PARTIAL_LOCK r 1.5 → 하한 적용」: taken 0 · pending 없음이면 RATCHET 부분익절이 실행 가능한 발의로 나온다(ratchet.go 5단계). 그러면 D3 (a) 가
    하한을 빼므로 taken > 0 을 명시해야 한다.
  - exit-policy 시나리오 「트리거 경계」 에는 관측가 > 본전 · 무발의 주기라는 전제가 없다.
  - 「고점 추적(+3.0%)」 은 HYBRID_50 첫 rung(+1.8%)을 그 주기에 넘으면 익절 발의로 하한이 빠진다. 저장 고점 · 활성 rung 이 이미 있다는 전제가 필요하다.
  - 「RATCHET 복구 충돌 구간 … 다음 주기에 같은 충돌이 반복되지 않는다」: 그 구간에서는 하한이 매 주기 사전 검사에 걸려 빠진다.
    「tx 충돌 · 격리가 생기지 않는다」 로 써야 검증할 수 있다.
- **P3-5 tasks 와 design 이 어긋난다 — 확인함.**
  - 3.1 「design 시험 1~20」 은 design 의 1~22 · 6p · 10b 와 다르다. 21 · 22 가 RED 에서 빠진다.
  - 「6 · 7 은 지금 동작이 틀렸음을 보이는 RED」: 7 은 새 기능 시험이고 현재 동작의 결함 시험이 아니다(N1 의 a150 쪽은 이번에 고치지 않음). 6p 가 그 자리에 들어가야 한다.
- **P3-6 「같은 `formatPrice` 관례」 는 엔진에서 그대로 쓸 수 없다 — 확인함.** `formatPrice` 는 exitpolicy 비공개다(decimal.go:138).
  재상향 고리가 없는 근거는 표기가 아니라 `CompareDecimal` 수치 비교다. design 에는 「수치 비교, 표기는 평가기가 다시 씀」 으로 적고,
  export 할지 복사할지는 결정하고 적는다(복사는 두 정본).
- **P3-7 변이 원장에 빠진 항목.**
  - D3 되돌림 뒤 record 에 **하한 판 evaluation · recovery policy** 를 넘김. 그러면 손절 주기에 `validateJudgementSnapshot`(exit_snapshot.go:285)이
    `ErrInvalidRequest` 를 낸다. 시험 8 이 잡겠지만 변이로 고정해야 한다.
  - D4 를 D1 뒤 · D2 필드 계산 뒤로 옮김.
  - watermark 에서 관측가를 뺌(저장 고점만).
  - armed 를 관측가 기준으로 판정.
  - P2-2 의 둘(busy_timeout 되돌림 누락 · 기록 tx 롤백 누락).
- **P3-8 「모두 riskcalc decimal, float 금지」 와 본전 입력 — 확인함.** `breakEven` 은 costs 패키지 float64 결과다(`formatAmount`, costs.go:670).
  해롭지 않다(ulp 차이는 보수 방향 미세 상향뿐). 다만 design 문구는 「본전은 기존 BREAKEVEN 레벨과 같은 값(costs float)」 으로 정정한다.

## 공격 항목별 요약

1. D3: OFF 와 동등 — 확인함(위). 억제 · 보류 발의 처리는 맞다. 부작용 중복 없음. 영구 미커밋은 OFF 와 같은 결과에서만 생긴다.
2. D4: 현재보다 나빠지는 경우는 P3-1 하나다(추정 · 드묾). 엄격 `<` 와 비교 대상은 맞다. main spec 의 재기동 · 다른 generation 시나리오와 모순되지 않는다. 시나리오 문구는 P3-3.
3. D2: 설계는 맞고 시험 15 가 틀렸다(P2-1). managed 필드 census(a090)는 키 지정 리터럴이라 무관하다. a163 렌더 해시에 checkLadderPolicyStillFits 는 없다(FLM 번들은 있음).
4. D5: P2-2 · P2-3.
5. D1 수치: 문제 없음. P3-6 · P3-8 은 문구.
6. spec: strict 통과. ADDED 요구 1 의 「이전 기준선 자리」 명시로 Baseline Ratchet 식과 정합한다. 시나리오 전제와 과대 주장은 P3-3 · P3-4.
7. 시험 · 변이: P2-1 · P2-3 · P3-4 · P3-5 · P3-7.

못 본 것: evidence1~3 의 수치 재계산 · 시뮬레이션, a217 REAPPLY 쪽 코드, 콘솔 저장 splice 재확인(r1 확인을 믿음), Run 루프 실측. 실행 실험은 하지 않았다.
