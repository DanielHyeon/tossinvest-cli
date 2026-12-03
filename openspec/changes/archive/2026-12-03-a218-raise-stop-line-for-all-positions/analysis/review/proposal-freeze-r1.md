# a218 proposal-freeze 적대 리뷰 — 1회차

대상: `/home/daniel/tossos-work/a218` HEAD `88fe5daf8`(읽기만). 실험 코드 없음 — 전부 코드 읽기와 `openspec validate --strict`(통과)로 판정.
판정: **수정 뒤 freeze**(P1 2건, P2 7건, P3 6건).

## P1

### P1-1 D4 를 적용해도 「저장 손절선이 깨진 주기 → 그 주기에 무장」 은 대기 중 발의가 있으면 성립하지 않음 — 확인함(코드)
- 경로: a150 floor 가 울타리를 세운 주기(`floorExpectedState != nil`), 관측가 < 저장 보호선, 대기 중 발의(pending)가 있음 → 평가기가 `CancelPendingFirst` →
  D4 는 보류하지 않음 → `clearTheSymbol(withPending=true)` → `ReleaseClearedExitProposal`(exitloop.go:1772-1777) → `clearExitProposalTx` 가
  `exit_states.pending_action/level/intent_id = NULL` 로 씀(apply_hook.go:894-895) → 같은 주기의 기록 tx 울타리가 `floorState.PendingAction != expected.PendingAction`
  (exit_state.go:464)으로 **반드시** `ErrExitObservationConflict`. 취소는 나갔고 손절 무장은 다음 주기.
- OFF(a150 floor 없음)는 울타리가 없어 같은 주기에 무장한다. 즉 design D4 의 「OFF 보다 나빠지지 않는다」 와 spec 「저장 보호선이 이미 깨진 주기의 손절 발의는 … 그 주기에
  무장되어야 한다 (SHALL)」 는 이 경우 거짓이고, 시험 6 을 pending 없이 쓰면 이 경우를 못 잡는다(공허 통과).
- 수리안(최소): 관측가 < 저장 보호선(`floorExpectedState.Baseline`)이면 그 주기는 floor 를 아예 빼고(상향 전 행으로 `m.state` 복원, `floorExpectedState = nil`) OFF 와 같은 경로로
  판정. 돌파는 floor 없이도 나므로(평가기 4·5단계) 결과 발의는 같고 울타리 충돌이 사라진다. D4 의 조건식 수리보다 단순하고 「OFF 와 동일」 을 구조로 보장함.
  시험 6 에 pending 변형(LADDER_PARTIAL pending · 주문 종결) 추가.

### P1-2 D4 가 바꾸는 a150 동작을 정한 main spec 이 delta 에 없음 — 확인함(spec 원문)
- `openspec/specs/risk-management/spec.md` 「Admitted protection floor recovery preserves concurrent protection」: "Raising a weaker baseline SHALL first persist a compatible
  evaluated snapshot **without cancelling or submitting orders**, using an explicit floor-reconciliation suppression reason."
- D4 는 floor 상향 주기에 취소(B6/B7) · 무장 · 제출을 허용한다. delta 는 `exit-policy`(ADDED) · `common-exit-policy` 만 있어 archive 뒤 두 정본이 모순된다.
  `risk-management` MODIFIED delta 필요(P1-1 수리안을 택하면 문구도 그에 맞게: 「저장 보호선 돌파 주기는 floor 없이 판정」).

## P2

### P2-1 a218 overlay 주기의 D4 보류가 OFF 라면 이번 주기에 무장될 손절을 한 주기 늦춤 — 확인함(기전) · 추정(빈도 낮음)
- 평가기의 돌파 비교 대상은 입력 보호선이 아니라 **합성 보호선** max(입력, 레벨/rung 후보)(ratchet.go 「4. The breach, against the baseline this evaluation just composed」,
  ladder.go 5단계). overlay floor < 관측가(②)여도 후보 > 관측가면 돌파.
- 그 주기: OFF = 울타리 없음 → 즉시 무장. ON = a218 이 `floorExpectedState` 를 세움 → D4 조건 `isProtective ∧ 관측가 ≥ 저장 보호선`(floor > 저장 > … 이고 floor < 관측가라 참) → 보류.
  결정 5 「기존 손절 지연 0」 위반. design 의 「새로 올린 하한 때문에만 생긴 돌파만 보류」 는 조건식과 같지 않다 — a218 overlay 는 정의상 돌파를 만들 수 없으므로 a218 주기에 보류할 이유가 없음.
- 도달: 직전 주기 커밋 실패(울타리 · lifecycle stale · ErrProposalPending)로 저장 보호선이 뒤처진 뒤, 또는 R 이 작은 RATCHET(PARTIAL_LOCK 후보가 0.98·wm 을 넘는 R < 약 2.3%).
- 수리안: evidence3 §4 가 스스로 권한 구성 — 보류 표지는 a150 상향에만, a218 은 울타리만. 더 단단히는 「overlay 를 넣은 평가가 보호 발의를 내면 overlay 를 되돌리고 재평가」(D3 와 같은 기전) → 그 주기 OFF 와 동일(같은 이유로 P1-1 의 pending 해제 충돌도 a218 주기에서 사라짐).

### P2-2 재판정(reJudge) 한 번뿐인 기회를 overlay 울타리가 태워 버릴 수 있음 — 확인함(코드)
- judge 가 평가 전에 `StampExitSnapshotQuarantineSelector`(exitloop.go:1036) → 이후 `NeedsReJudgement` 거짓(exit_snapshot.go:783-786). 그 주기에 overlay 가 울타리를 세우고 동시 쓰기로
  `ErrExitObservationConflict` 가 나면 격리는 그대로 남고 다시는 재판정되지 않음(손절 포함 판정 중지). OFF 는 울타리가 없어 같은 창의 동시 쓰기에도 선택으로 진행.
- 수리: `m.reJudge` 면 overlay 생략(시험 · 변이 추가). a150 에도 같은 구멍이 있으나 범위 밖 — issues 에 기록.

### P2-3 눌림 기록 PK · 메모리 키의 generation 이 틀림 — 확인함(코드)
- 재편입(re-adopt)은 **같은 instance_seq** 에서 `entry_price · high_water · baseline` 을 새로 쓰고 `lifecycle_generation` 만 올림(apply_hook.go:733-745, `position_generation=instance_seq` 유지).
  PK(`position_id, instance_seq, threshold_bp`)와 메모리 키(포지션, instance_seq, 임계)면 둘째 lifecycle 의 첫 통과가 `INSERT OR IGNORE` 로 조용히 버려짐.
- 수리: PK · 메모리 키에 `lifecycle_generation` 추가. 시험 17 에 재편입 변형.

### P2-4 눌림 기록 쓰기가 손절 루프를 최대 5초 막을 수 있음 · 「reportSourceAge 와 같은 관례」 는 사실과 다름 — 확인함(코드)
- `reportSourceAge` 는 로그 · 알림만이고 DB 쓰기가 없다(exit_source_age.go:71-). 새 기록은 쓰기 tx 이고 `DefaultBusyTimeout = 5s`(journal.go:36). 위치가 `settleUnobserved`(exitloop.go:570) 앞이고
  루프는 한 goroutine 이라 잠금 경합 시 미관측 판정 · 다음 주기 손절 판정이 최대 5초 밀림. recover 는 지연을 막지 못한다.
- 수리: 짧은 deadline ctx(예: 수백 ms)로 쓰고 초과는 로그 후 포기, 또는 `settleUnobserved` 뒤로. 시험: 다른 연결이 쓰기 잠금을 쥔 채 ObserveOnce 소요 시간 상한 단언.
- 메모리 집합은 **커밋 성공 뒤에만** 갱신해야 「다음 주기 재시도」 가 성립 — design 에 명시 · 시험.

### P2-5 편입 포지션의 「비용 포함 본전」 · 「+1.2%」 는 매수 원가가 아니라 편입 관측가 기준 — 확인함(코드) · 영향 추정
- 편입 exit state 의 `EntryPrice = adoption.ObservedPrice`(adoption.go:288, openState 주석 「The cost basis is in neither」). `breakEven` 도 그 값으로 계산(exitloop.go:1062-1072).
- 근거가 된 손실 사례는 전부 편입 HYBRID_50(proposal Why 1). 사용자는 「본전 = 내 매수 원가」 로 이해했을 가능성이 크다 — 원가보다 낮은 값에 편입한 포지션은 「본전 하한」 이 원가 기준 손실 매도다.
- 수리: proposal · D8 에 명시하고 사용자 확인 대상에 추가(설계 변경 아님). evidence 시뮬레이션 손익 기준(편입가인지 원가인지)도 한 줄로 밝힐 것.

### P2-6 exit-policy main 「Baseline Ratchet」 식과 ADDED 요구가 충돌 — 확인함(spec · 코드)
- main: `새 기준선 = max(이전, 레벨 후보, 레벨 ≥ BREAKEVEN 일 때 실질 본전)`, 첫 트리거 아래는 보호선 불변(ratchet.go 3단계 주석: HALF_RISK 에서 본전을 넣으면 세 단계를 뛴다).
  a218 은 RATCHET LevelNone · HALF_RISK 에서도 본전을 넣는다(watermark +1.2% 가 0.4R 보다 낮은 R 이 흔함). 의도된 변경이면 그 요구를 MODIFIED 하거나 ADDED 요구에 「이 식에 추가 항」 우선 관계를 적을 것.

### P2-7 편집 표면 · FLM 목록이 설계와 안 맞음 — 확인함(코드)
- D1 은 overlay 를 judge(L1041 뒤 · switch 앞)에 두지만 D3 사전 검사는 **평가된 스냅숏**이 필요하고 그건 `judgeRatchet`/`judgeLadder` 안에서만 생김 → 두 함수 본문 편집 필요.
  D2 수리도 `judgeLadder`(L1135) 또는 `checkLadderPolicyStillFits` 편집. P2-1 수리안이면 `workingSet`/`managed` 도. tasks 1.4 는 judge · record · ObserveOnce · 설정 · 배선 · audit · 마이그레이션만 — gate ⑤ 에서 막힘.
- D2 「a150 에도 같은 수리」 는 토글 OFF 동작 변경이라 D7 예외 목록 · 사람 확인 대상에 넣어야 함.

## P3

- P3-1 design D1 「baseline 은 돌파 비교에만 쓰이고 주문가가 아니다」 는 코드와 다름: `sellIntent` 대체가(exitloop.go:1862-1865), `exitFallbackLimit`(exit_lower_limit.go:294-299), 주문 줄 `baseline` 필드(exit_order_log.go:109).
  관측가가 비지 않으면 대체가는 도달하지 않음(추정 — 1.3 (가) 에서 AST 로 확인). overlay 값은 `riskcalc.CanonicalDecimal` 로 정규화할 것(문자열 비교 · InputDigest 가 자릿수에 민감).
- P3-2 추적성: overlay 상향은 평가기 입장에서 `previous` 라 `WinningReason = previous` · `Raised` 거짓(ChangedFromState 가 overlay 값을 이전값으로 받음, exitloop.go:1114 · 1180). exit_events 에 「왜 올랐나」 가 안 남는다 — 이벤트 사유 또는 로그 한 줄 필요.
- P3-3 audit 자리: a197 은 a163 끝 위치 핀을 깨지 않으려 `recordGateSettings` 뒤에 별도 `RecordChange`(engine.go:493-498). D6 는 목록 끝에 넣고 핀을 고친다 — 선례를 따르면 핀 편집 0.
- P3-4 커밋 못 한 floor 는 「한 주기 늦음」 이 아니라 사라질 수 있음: 커밋 실패(울타리 충돌) 뒤 가격이 floor 아래로 갭하면 ② 로 적용 안 됨. D8 · 결정 5 문구에 명시.
- P3-5 시험 공백 · 공허 통과: 시험 1 「현재 HEAD 와 같음」 은 D4 시나리오를 빼야 성립(빼면 D4 OFF 변화가 시험 밖) — OFF 의 D4 변화는 별도 시험으로 고정. 추가할 시험: P1-1 pending 변형, P2-1 ON/OFF 같은 주기 무장 비교,
  P2-2 reJudge+overlay, P2-3 재편입, P2-4 잠금 중 소요 시간, D3 되돌림이 a150 값으로 복원(저장값 아님), D3 의 B8 외 거부(Ambiguous) → OFF 와 같은 격리, 메모리 집합 커밋 뒤 갱신.
  변이 추가: D3 되돌림을 저장값으로 · reJudge 생략 제거 · 메모리 집합을 쓰기 전에 갱신 · PK 에서 lifecycle_generation 제거.
- P3-6 메모리 집합 정리: `reportSourceAge` 처럼 이번 주기 held 밖 id 를 지울 것(지금 설계는 무한은 아니나 프로세스 수명 내 누적).

## 공격 항목별 판정(문제 없음 포함)

1. D1 — 기존 손절 지연: a218 단독으로 저장 보호선 돌파 주기는 overlay 조건이 거짓(floor > baseline > quote)이라 OFF 와 같다 — 확인함(설계식). 지연은 P1-1(a150+pending) · P2-1(합성 돌파) · P2-2(reJudge)에서만.
   **영구 충돌 고리**: 울타리 비교 필드(exit_state.go:464)와 엔진 읽기는 같은 열(exitStateSelect, apply_hook.go:593-600)이라 체계적 불일치는 못 찾음. 고리 원인은 동시 쓰기(체결 · 정책 명령)와 P1-1 해제뿐 — 일시적. N2 는 D3 로 OFF 와 같은 격리.
2. D3 — 엔진 입력 동등성: 울타리가 snapshot ID 를 비교하므로(exit_state.go:455-464) tx 의 saved line 은 엔진이 읽은 것과 같은 행 — 추정(1.3 (다) 로 확정). 되돌린 재평가 = OFF 입력(a150 값 유지 시) → 출력 동일. 비용: 순수 함수 1~2회, 무시 가능.
   LADDER 는 `nextLadderLine`(snapshot.go:327-350)이 baseline 을 안 받아 B8 불가 — 확인함.
3. D4 — 「돌파가 익절보다 먼저」: RATCHET 4단계가 5단계 앞, LADDER 5단계가 6단계 앞 — 확인함. 관측가 < 저장 ≤ 입력 ≤ 합성 이므로 발의가 있으면 보호 발의 — 참. 다만 P1-1 · P2-1 · P1-2.
   익절 무장 자체는 pending 이 없을 때만 나오므로(평가기 억제) 과매도 경로 추가 없음 — 확인함. a150 OFF 변경은 보수 방향(손절 빨리 · 익절 소실 방지)이지만 spec 갱신(P1-2) 필요.
4. D5 — P2-3 · P2-4 · P3-6. 가격을 저널에 저장하는 것은 exit_events 선례와 같고 로그에는 안 남기는 설계라 문제 없음.
5. D6 — `SaveEngineExitPolicy` 는 `exit_policy` 값 범위만 splice(exit_policy_io.go:32-70, 72-107), 다른 저장기도 전부 splice(adoption_io · operating_io · limits_io · notifications_io) → 블록 밖 키 보존 — 확인함. 기동 고정 자리(exitwiring.go:357-360) 선례 맞음.
6. 수치 — 트리거 `≥`(포함) · 적용 `floor < quote`(엄격) · 평가기 돌파 `observed < baseline`(엄격) 서로 맞음. KR 비용은 비례라 본전은 수량 무관(부분익절 뒤 불변, 추정 — float 반올림 자리만). 호가 단위: P3-1.
7. spec — strict validate 통과. common-exit-policy MODIFIED 문구는 기존 시나리오 둘을 보존해 정확. 모순: P1-2(risk-management) · P2-6(Baseline Ratchet).
8. 시험 — P3-5.
9. 코드와 다른 주장 — 「reportSourceAge 와 같은 관례」(P2-4), 「baseline 은 주문가 아님」(P3-1), 「OFF 보다 나빠지지 않는다」 · 「그 주기에 무장 SHALL」(P1-1), 「새 하한만의 돌파만 보류」(P2-1), 「비용 포함 본전」 의 기준(P2-5).

못 본 것: `refreshObservation` · REAPPLY 의 baseline 처리 AST(1.3 (라) 대상), Run 루프 주기 값, NXT 시간대 관측이 고점을 만드는 빈도. 시험 · 변이 실행 없음.
