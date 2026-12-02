# a217 Design — 열린 편입 포지션의 정책 재적용(REAPPLY)

> High-risk. 근거는 `analysis/evidence.md` 와 `analysis/ast-evidence/`(분기 번호 Bn). 아래 「전제」가 틀리면 문서를 고치지 말고 Manager 에게 보고한다.

## 1. 현재 구조 (evidence Q1~Q8 요약)

- 명령: OVERRIDE · INHERIT · RELEASE · READOPT. 콘솔 → 엔진 RPC `PositionPolicyCommandService`(Preview · Apply · 1 회용 capability) → `Journal.ApplyPositionPolicy` 한 tx.
- exit state 의 정책 열을 다시 쓰는 생산 경로는 `OpenExitState`(개시)와 `resetExitStateForReadoptTx`(READOPT)뿐.
- 엔진은 주기마다 exit 행을 다시 읽고 `ladderFor` 가 행의 PolicyID 로 표를 해소한다 — 캐시 없음. 그래서 tx 로 행을 바꾸면 다음 주기에 반영된다(추정, 1.3 에서 확인).
- LADDER 상태: `active_rung` = 정책 표 인덱스(entry 대비 % 트리거 · lock), `taken_ratio_total` 은 LADDER 판정에 쓰이지 않고 검증 · 다이제스트에만 쓰인다(`ladder.go:345`, `snapshot.go:274`; RATCHET 만 `taken>0` 으로 부분익절 억제 — `ratchet.go:440`).

## 2. 결정

### D1. 대상 — 외부 편입 · MANAGED · LADDER · 미체결 exit 없음 · 미완료
거부 조건(각각 이름 있는 오류): 편입 provenance 아님(기존 `ExternalLifecycleEligible`/`prepare` B3 과 같은 판정 재사용), lifecycle RELEASED, 미체결 exit 또는 CLOSING(`previewPositionPolicy` B2/B3 과 같은 판정), `completed=1`, 현재 kind RATCHET, 대상 정책 = 현재 정책, 대상 정책이 등록 3 개 밖(`Request.Validate` B4/B6 재사용).
**정상 입력 중 거부되는 것**: RATCHET 으로 열린 legacy 편입 포지션(정책 ID 빈 값) — 화면이 「해제 후 재편입」을 안내한다. 엔진 진입 포지션 전부(사용자 결정 B1).

### D2. 한 트랜잭션, 해제 없음
`ApplyPositionPolicy` 의 새 갈래 하나(기존 갈래 무편집이 목표): lifecycle CAS(version+1, MANAGED 유지, `desired_policy_id = 대상`) → exit state UPDATE → exit 이벤트 `REAPPLIED` → `position_policy_events` REAPPLY 행 → commit. 어느 단계든 실패하면 전부 롤백.
**generation 은 올리지 않는다**: `trade_outcome_refusal.go:179-185` 가 `lifecycle_generation > 1` 을 「재편입 — 주당 위험이 다시 쓰였다」로 읽는다. REAPPLY 는 진입가 · 초기 손절을 바꾸지 않으므로 generation 을 올리면 그 판정이 거짓이 된다.

### D3. exit state 에 쓰는 값
| 열 | 값 |
|---|---|
| policy_kind · policy_id · policy_version · policy_digest | 대상 정책 identity — 편입 포지션용 해소(`CommonLadderForPosition(id, adopted=true)` · `seedPolicyIdentity(kind, id, adopted=true)`) 재사용 |
| entry_price · initial_stop · high_water · taken_ratio_total · lifecycle_generation · ratchet_level | **유지** |
| active_rung | 새 표에서 `high_water` 가 트리거 이상인 최고 rung(없으면 NoRung) — 그 이하 rung 의 부분익절은 소급하지 않음 |
| baseline_price | D4 |
| 평가 스냅숏 · 결정 · next_* · `effective_snapshot_json` | NULL(옛 정책 다이제스트를 담으므로 — READOPT 의 `apply_hook.go:727-737` 과 같은 열 집합). pending 3 열은 D1 로 이미 NULL |

보호선 계산은 `exitpolicy` 의 기존 계산(rung lock · runner trail)을 부른다 — 새 계산식을 만들지 않는다. 그 함수가 무엇인지는 1.3 에서 AST 로 확정한다.

**결정 B3 해석(사용자 확인 요청 — Manager 2026-12-03)**: 「이미 판 비율만큼 앞 단계를 건너뛴다」를 「high-water 로 이미 지난 rung 은 도달 처리」로 구현한다. 판 비율(`taken_ratio_total`)만큼 아직 가격이 닿지 않은 rung 까지 건너뛰려면 「매도만 생략하고 lock 은 올리지 않는」 새 상태 열이 필요하다(rung 을 도달로 두면 그 lock 이 보호선이 되어 현재가 위로 올라갈 수 있다). 그 열은 YAGNI 로 넣지 않는다. 차이가 나는 경우: 옛 정책이 새 정책보다 낮은 트리거에서 팔았고 가격이 아직 새 트리거에 못 닿은 포지션 — 새 rung 에서 잔량 × 비율을 한 번 더 판다(같은 주식을 두 번 팔지는 않는다).

### D4. 보호선 — 기본 max, 하향은 명시 승인
- `P_new` = D3 의 새 rung · high-water 로 계산한 보호선(rung 미도달이면 `initial_stop`).
- 기본: `baseline = max(현재 baseline, P_new)`.
- `P_new < 현재 baseline` 이면 preview 가 두 값과 차이를 보이고, 요청에 `lower_protection=true` 가 있을 때만 `baseline = P_new`. 그 요청은 기존 위험 확인 경로(체크박스 + 3 초, `Apply` B2 · `issueCapability` notBefore)를 쓴다. 타이핑 확인 없음.
- 하향 플래그는 capability 에 묶는다 — preview 에서 고른 값과 apply 값이 다르면 거부.
- 바뀐 보호선이 마지막 관측가 이상이면 preview 가 「적용하면 다음 관측 주기에 손절 판정이 날 수 있음」을 보인다(관측가 없으면 「관측가 없음」). 막지는 않는다(보수 방향).

### D5. 경합 — preview 와 apply 사이, exit 루프와
- preview 의 before 에 exit 진행 값(policy identity · baseline · high_water · active_rung · taken · completed · pending)을 넣고, 쓰기 tx 안에서 현재 행과 같아야 쓴다(다르면 version mismatch 와 같은 거부, 아무것도 안 씀). `Apply` B4 · B6 의 before/after 비교가 이 값까지 덮는다.
- exit 루프가 옛 정책으로 계산한 판정이 REAPPLY 커밋 뒤에 기록되는 창: generation 을 안 올리므로 `recordExitJudgementTx` B20/B24 는 막지 못한다. **1.3 에서 기존 가드(B9 `validateJudgementSnapshot`, B12-B17 floor-state 비교)가 「판정의 정책 identity ≠ 현재 행」을 이미 거부하는지 AST · 시험으로 확인**한다. 거부하면 시험으로 고정만 하고, 아니면 `recordExitJudgementTx` 에 「정책 identity 불일치 판정 거부」 한 갈래를 더한다(Manager 사전 결정 — 거부되는 정상 입력: 없음. 같은 정책으로 계산한 판정은 identity 가 항상 같다. 거부된 판정은 다음 주기에 새 정책으로 다시 계산된다).

### D6. 감사 · 스키마
- 스키마 v37: ~~CHECK 확장~~ → M7 동반 표(이 줄은 M7 로 대체됨).
- REAPPLY 행의 before_json/after_json 에 lifecycle State 와 함께 `exit`(policy_id · policy_version · baseline · high_water · active_rung · taken_ratio_total)과 `lower_protection_approved` 를 넣는다.
- exit 이벤트 `REAPPLIED`(같은 tx). exit 이벤트 이름을 열거하는 곳(`a207_compact_evidence.go:16`, `a166_replay_origin.go:38` 등)을 1.3 에서 전수하고 각자 어떻게 다룰지 정한다.

### D7. 콘솔
- 외부 편입 MANAGED 행: 등록 정책 중 현재 effective 가 아닌 것마다 REAPPLY 버튼. preview 는 현재/새 정책 · 현재/새 보호선 · 도달 rung · 부분익절 비율 · 「진입가 · 고점 · 이미 한 익절은 유지」 · 반영 시점(다음 관측 주기, 재기동 불필요) · LIVE 토글 불변을 보인다. 하향이면 위험 확인 영역.
- 엔진 진입 행: 정책 버튼 없음, 「개시 때 정한 정책으로 끝까지 관리됨」.
- OVERRIDE · INHERIT 버튼은 어떤 행에도 그리지 않는다(명령 · journal · 시험은 남긴다 — 삭제는 이 change 범위 밖).
- `EffectiveLabel` 빈 값 → 「저장된 정책 없음」. desired 빈 값은 「공통 정책 상속」 그대로.
- UI 규칙 12 · 13 · 20 적용(`internal/console/` 만). 주문 · 토글 · 승인 버튼은 실측 때 누르지 않는다.

## 3. 안전

- 토글 OFF = upstream: REAPPLY 는 운영자 명령으로만 돈다. 자동 경로 없음.
- 손절 즉시성: 해제 단계가 없고 tx 하나 — 판정 대상에서 빠지는 공백 없음. 단 M2 가드로 명령 커밋 순간에 겹친 판정은 한 주기 밀린다(M2 비용). 보호선 하향은 명시 승인뿐(불변식 6).
- 실계좌 주문을 내는 시험 금지, 합성 값만. 운영 config · 저널 무접근.
- 브로커 보호 주문(a100/a105)이 baseline 변경을 어떻게 따라가는지 1.3 에서 확인한다(evidence 「확인 못 함」 1). 하향 시 브로커 쪽 트리거가 따라 내려가지 않는다면 Manager 보고.

## 4. 시험 (RED 먼저, 새 시험 파일 우선)

1. 편입 BALANCED(rung2, baseline 10200, taken 0.4375 — rung1 25% 뒤 잔량의 25%) → HYBRID_50: policy identity 바뀜, entry · initial_stop · high_water · taken · generation 유지, active_rung = high-water 기준 HYBRID_50 rung, baseline 10200 유지(P_new 10120 < 10200, 하향 미승인).
2. 같은 입력 + `lower_protection=true`(확인 · 3 초 경유): baseline = 10120, 감사에 승인 true.
3. P_new > 현재 baseline 이면 올라간다.
4. 거부 각각(D1 목록) — 아무것도 안 씀, capability 미소비 규칙은 기존과 같게.
5. preview 뒤 exit 행이 바뀌면(engine 판정 기록) apply 거부, 아무것도 안 씀.
6. 원자성: 주입 crash point 에서 lifecycle · exit state · 두 이벤트가 함께 롤백.
7. M2: REAPPLY 전 lifecycle version 으로 읽은 판정이 커밋 뒤 기록되면 거부 — lifecycle 행이 없는(명령을 한 번도 안 받은) 포지션 포함.
8. 엔진 주기: REAPPLY 커밋 뒤 다음 주기 판정이 새 정책 표를 쓴다(엔진 시험 — evidence 가 없다고 한 주기 단위 시험).
9. `trade_outcome_refusal`: REAPPLY 한 포지션은 재편입으로 분류되지 않는다.
10. 스키마 v36 → v37 마이그레이션: 동반 표 `position_policy_reapply_events` 생성, 기존 표 · 행 무변.
11. 콘솔: 편입 행 REAPPLY 버튼 · 엔진 진입 행 버튼 없음 · OVERRIDE/INHERIT 버튼 없음 · 빈 effective 「저장된 정책 없음」 · 하향 preview 의 위험 확인 영역 · 관측가 이상 경고.

## 5. 남은 위험 / 열린 질문

- D3 의 B3 해석(위) — 사용자 확인 전에는 구현(3.x)을 시작하지 않는다.
- 엔진 진입 포지션은 계속 개시 정책으로 끝까지 간다.
- 스키마 v37 은 롤백 이미지(v36)를 백업 복원 없이 못 쓰게 한다.

## 6. Manager 결정 (2026-12-03, 1.3 보고 `analysis/edit-surface.md` §8) — 위 D1~D7 과 다르면 이 절이 우선

- **M1 계산(가)**: P_new 와 새 rung 은 `exitpolicy.EvaluateLadder` 를 새 정책 · `ActivatedRung=NoRung` · 관측가=high_water · `Baseline=initial_stop` 으로 불러 `NextState` 에서 얻는다(Action 은 버림). D3 표에 `snapshot_status='SEED'` 를 더한다(없으면 `scanExitStateResult` 가 행을 손상으로 본다).
- **M2 늦은 판정 가드(나 · 5)**: 정책 identity 비교 대신 **lifecycle version** 으로 막는다. 판정은 자기가 읽은 lifecycle version 을 들고 가고, `recordExitJudgementTx` 는 현재 version 과 다르면 거부한다(기존 `ExpectedLifecycle` generation 검사 옆 한 갈래). REAPPLY 는 version 을 올리므로 A→B 와 A→B→A 둘 다 막힌다.
  - 거부되는 정상 입력: 운영자 정책 명령(OVERRIDE · INHERIT · REAPPLY)이 커밋되기 전에 읽고 그 뒤에 기록되는 판정. 판정 격리 해제는 lifecycle 을 안 바꾸므로 해당 없음(position-exit-policy-management spec).
  - **비용(안전 불변식 4)**: 그 창에 겹친 손절 판정은 다음 관측 주기로 한 번 미뤄진다. 다음 주기는 새 상태로 다시 판정한다. 받아들이면 보호선이 승인 없이 내려가므로(1.3 실험: 70700→70000) 이 가드를 둔다. 완료 보고에 남은 위험으로 적는다.
- **M3 preview-before 비교(2)**: exit 진행 기대값은 `positionpolicy.State` 에 넣지 않는다. REAPPLY 요청에만 있는 필드로 capability 에 묶이고, `ApplyPositionPolicy` 쓰기 tx 안에서 현재 행과 비교해 다르면 아무것도 안 쓰고 거부한다. 다른 명령의 `Apply` B4 · B6 는 그대로.
- **M4 감사 저장(바)**: 먼저 **스키마 무변경**을 시도한다 — REAPPLY 의 before/after 를 exit 이벤트 `REAPPLIED` 행(action CHECK 없음)에 담고, lifecycle version 증가에 `position_policy_events` 행이 꼭 있어야 하는지(읽는 쪽 · 시험)를 확인한다. 꼭 있어야 하면 (c) 동반 표 `position_policy_reapply_events`(기존 표 무편집, `PositionPolicyAudit` 가 둘을 합쳐 읽음)로 v37. 제자리 재작성(a)과 이름 바꿔 보존(b)은 쓰지 않는다. 어느 쪽인지 3.1 전에 Manager 에게 보고.
- **M5 floor-only 사본 행(3)**: a208 편입 보호선 사본(`IsAdoptedFloorOnlyPolicyID`)으로 열린 행은 REAPPLY 를 거부하고 버튼을 그리지 않는다(exit-policy spec:1062 SHALL NOT 유지). D1 의 거부 목록에 더한다. 정상 입력 중 거부되는 것: floor-only 토글을 켠 채 편입된 HYBRID_50 포지션 전부.
- **M6 a100 충돌(라)**: main 에는 브로커 보호 주문이 배선돼 있지 않다(생산 호출자 0). 진행 중 a100 D9 의 「baseline 단조 상속 · 후퇴 거부」는 a217 의 승인 하향과 충돌한다 — a217 `issues.md` 에 적고, a100 재개 때 Manager 가 a100 design 에 반영한다. a217 은 a100 문서를 고치지 않는다.
- **M7 (2026-12-03, edit-surface §9)**:
  - M4 확정 — exit_events 에는 before/after · 정책 identity 를 담을 수 없다(증거 열을 채우면 `hydrateExitEventEvidence` 가 손상으로 읽음). **(c) 동반 표 `position_policy_reapply_events`, 스키마 v37(기존 표 무편집 · 추가만)**. `REAPPLIED` exit 이벤트는 자유 열(high_water · baseline_after · level_after)만 채운다. 롤백 이미지(v36)는 백업 복원 2 단계.
  - M2 확정 — 최소안(ii): `OpenExitStateResults` 가 lifecycle version 을 함께 읽고, `ExitObserver.record` 가 판정에 싣고, `recordExitJudgementTx` 가 B24 옆에서 비교한다. 「안 줌」은 0 이 아니라 별도 표현(포인터)으로 — 안 준 호출은 검사 생략(기존 journal 시험 호환, generation B19 와 같은 규칙). **생산 호출자 `ExitObserver.record` 가 반드시 싣는다는 것을 시험으로 고정**(그 필드를 빼는 변이가 실패해야 함, 4.1 변이 목록에 추가).
  - 남은 위험(받아들임, 완료 보고에 적음): 거부된 손절 · 전량 청산 판정은 기록 전에 `clearTheSymbol`(record B6-B9)이 그 종목의 작동 중 주문을 이미 취소했을 수 있고 되돌리지 않는다 — 기존 generation 거부와 같은 순서이고, 다음 주기가 다시 판정한다. 창은 운영자 정책 명령 커밋 순간뿐.

## 7. proposal-freeze 적대 리뷰 r1 처분 (Manager 2026-12-03, `review.md`) — §6 과 함께 우선

- **F1(P1) 수용**: lifecycle 행 없음 = version 0 으로 정의한다. 엔진 읽기는 `coalesce(version, 0)` 로 항상 값을 싣고, 생산 판정 경로(`openState` 로 시작한 판정 포함)에서 「안 줌(nil)」은 나오지 않는다. 「안 줌 → 검사 생략」은 기존 journal 시험용 호출에만 남는다. 시험 §4-7 에 행 없는 포지션, 변이에 「행 없음 → nil」 추가.
- **F2(P1) 수용**: 같은 generation 에 활성 exit snapshot 격리가 있으면 쓰기 tx 안에서 REAPPLY 를 거부하고, 콘솔은 그 행에 REAPPLY 버튼을 그리지 않는다(콘솔이 이미 가진 행별 격리 맵 사용). D1 거부 목록 · spec · §4-4 에 추가. 격리는 사람이 먼저 해제한다.
- **F3(P2)**: B3 비용 — 사용자 결정으로 넘긴다(아래 F3 선택지). 결정 전에는 3.x 착수 금지(1.6).
- **F4(P2) 수용**: 하향은 preview 단계의 **별도 선택**이다. 하향이 필요한 preview 는 「보호선 유지하고 적용」 · 「보호선 낮춰 적용(위험)」 두 capability 를 따로 발급하고(요청에 `lower_protection` 이 묶임), 위험 쪽만 기존 체크박스 · 3 초를 요구한다. 브라우저의 `confirm` 은 하향 여부를 나르지 않는다.
- **F5 · F6(P2) 수용**: §4 에 12. heartbeat `RefreshExitObservation` 이 REAPPLY 직후 행(SEED)에 옛 관측을 쓰지 않음, 13. `REAPPLIED` 이벤트가 있어도 `ExitEvents` · 계정 exit 이력 읽기가 깨지지 않음.
- **F7(P2) 수용**: proposal 4 · D6 · §3 · §4-7 · tasks 4.1 을 M2 · M7 에 맞춤(이 커밋).
- **F8(P3) 수용**: 픽스처 taken 0.4375.
- **F9(P3) 수용**: RATCHET · floor-only 사본 · 격리 행에는 REAPPLY 버튼을 그리지 않는다(거부될 버튼 없음). 행에 「재적용 불가 — 사유」 한 줄.
- **F10(P3) 수용**: 경고 문구 = 「적용하면 다음 관측 주기에 잔량 전량이 손절 매도될 수 있음(기준: 저장된 마지막 관측가)」.
- **F11(P3) 수용**: spec 에 (a) REAPPLY 는 floor_only_exit 토글을 읽지 않고 사본 행만 거부, (b) 승인된 하향은 exit-policy 단조 요구의 운영자 예외(READOPT 와 같은 위치) 문장 추가. 감사 병합 순서는 생산 읽기 0 이라 범위 밖(issues.md).
- **F12(P3)**: 남은 위험으로 완료 보고에 적는다.
- **F13(P3)**: 그대로 둔다(fail-closed, 다시 preview 하면 됨).

## 8. 사용자 결정 B3 (2026-12-03 「1」) — 3.x 착수 허가

- B3 = 고점 기준(D3 그대로) **+ 거부 한 줄**: 대상 정책이 최종 전량 익절(`FinalTakeFull`)을 갖고 high-water 가 그 최종 rung 트리거 이상이면 REAPPLY 를 거부한다(현재 등록 정책 중 BALANCED, +6.0%). 그렇게 바꾸면 최종 전량 익절이 영원히 나지 않고 보호선이 고정되기 때문(r1 F3). 판정은 하드코딩한 정책 ID 가 아니라 정책 표의 `FinalTakeFull` · 최종 rung 트리거로 한다.
- 거부되는 정상 입력: 고점이 +6% 이상인 편입 포지션의 BALANCED 재적용. 같은 포지션의 RUNNER · HYBRID_50 재적용은 허용. 콘솔은 그 버튼 대신 「고점이 BALANCED 최종 익절 지점(+6%)을 넘어 재적용 불가 — 현재 정책 유지」 한 줄.
- 시험 §4 에 14. 고점 +7% 포지션의 BALANCED REAPPLY 거부(아무것도 안 씀) · 같은 포지션의 HYBRID_50 REAPPLY 허용 · 고점 +5.9% 의 BALANCED 허용. 변이에 「FinalTakeFull 거부 제거」.
- 초과 매도(옛 정책이 더 낮은 트리거에서 판 뒤 새 rung 에서 잔량 비율을 또 팖)는 받아들인다 — 노출 감소 방향, 완료 보고에 남은 위험.

## 9. 사용자 결정 A1 · B2 (2026-12-03)

- **A1 — 편입 보호선 사본을 REAPPLY 대상에 넣는다.** 대상 목록(편입 포지션만) = 등록 3 정책 + `COMMON_LADDER_HYBRID_50_ADOPTED_FLOOR_ONLY`(콘솔 문구 「보호선만 · 익절 없음(하이브리드 50 사본)」). 해소 · identity 는 기존 `CommonLadderForPosition(id, adopted=true)` · `adoptedFloorOnlyIdentity` 를 쓴다 — 새 정책 정의 없음. `Request.Validate` 는 REAPPLY 에 한해 이 ID 를 받는다(OVERRIDE 는 그대로 3 개).
- **M5 를 대체**: 사본으로 열린 행도 REAPPLY 할 수 있다. 단 **사본 행의 대상은 편입 해소 결과에 부분익절이 없는 정책만**(사본 자신 제외 → RUNNER 편입판 — `CommonLadderForPosition(RUNNER, true)` 는 부분 0). 부분익절이 있는 대상(BALANCED · HYBRID_50)은 거부 — exit-policy spec:1062 유지. 판정은 정책 ID 목록이 아니라 해소된 rung 의 `PartialRatio` 로.
- B3 거부 규칙 · max 보호선 · M2 가드 등은 사본 대상에도 그대로. 사본은 `FinalTakeFull` 이 없어 B3 거부 대상이 아니다.
- 시험 §4 에 15. 편입 HYBRID_50 행 → 사본 REAPPLY(이후 부분익절 발의 없음, rung · 보호선은 같은 표라 그대로), 16. 사본 행 → RUNNER 허용 · → BALANCED/HYBRID_50 거부, 17. 엔진 진입 행 → 사본 거부(기존 `adoptedFloorOnlyIdentity` 오류). 변이에 「사본 행 부분익절 대상 거부 제거」.
- **B2 — 열린 포지션의 손절선만 올리는 기능은 별도 change**(a217 범위 밖, issues.md 후보). 근거 · 하한 · 승인 방식은 그 change 에서 정한다.

## 10. proposal-freeze 적대 리뷰 r2 처분 (Manager 2026-12-03, `review.md` r2) — freeze

앞 절과 다르면 이 절이 우선한다. 문장 정정: D2 · D6 의 `position_policy_events` 기록은 M7 동반 표로, D5 · §4-7 의 identity 가드는 M2 version 가드로, M5 · §7 F9 · F11(a) 의 「사본 행 거부」는 §9 로 대체됐다. REAPPLY 갈래는 기존 `position_policy_events` INSERT(CHECK 4 값)를 타지 않는다.

- **G1(P2) 수용**: `ExitState` 의 lifecycle version 은 int64(행 없음 = 0)로 읽고, `ExitObserver.record` 는 workingSet · `openState` 어느 경로든 **항상** 실어 보낸다(포인터는 실은 값). nil(검사 생략)은 엔진 판정 경로에서 생기지 않는다. `openState` 경로가 version 을 얻으려면 그 읽기(`j.ExitState` → `exitStateSelect` 사용처)에 version 을 더한다 — 편집 함수 · FLM 번들 추가. 시험 18: openState 로 시작한 주기에 REAPPLY(사본 대상 포함)가 끼면 그 판정은 거부되고 옛 부분익절이 arm 되지 않음.
- **G2(P2) 수용**: 시험 19: preview → 격리 생성 → apply 거부 · 무기록. 격리 읽기는 기존 `activeExitSnapshotQuarantineTx` 를 쓰기 tx 안에서.
- **G3(P2) 수용**: 시험 20: 유지 capability + confirm → 보호선 유지, 21: 하향 capability + 확인 없음 → `ErrConfirmationRequired` · capability 미소비, 22: 하향 capability 3 초 전 → `ErrCapabilityTooEarly`.
- **G4(P3) 수용**: B3 거부는 M1 결과로 정의한다 — `NextState.ActivatedRung == 최종 rung && FinalTakeFull`. 시험 14 에 고점 정확히 +6.0%(10600) 거부 추가.
- **G5(P3) 수용**: 위 문장 정정 · tasks 3.1(1~22) · 4.1 변이 목록 갱신.
- **G6(P3) 수용**: 격리 거부의 「같은 generation」은 position generation(instance_seq — 격리 키)이다.
- **G7(P3) 수용**: 쓰기 tx 안 행 읽기에서 손상(Corruption)이 나오면 거부하고 아무것도 안 쓴다.
- **G8(P3) 수용**: proposal What Changes 1 · 6 · 「하지 않는 것」을 §9 에 맞춤.
- **G9(P3) 수용**: spec 에 (a) REAPPLY 는 편입 기록의 `exit_policy_id` 를 바꾸지 않으며 열린 포지션의 정본은 exit state 정책이다(운영자 명시 예외) (b) 사본 행의 허용 대상 = 편입 해소 결과의 모든 rung 부분익절이 0 이고 `FinalTakeFull` 이 거짓인 정책.
- **관찰(사용자 고지)**: 사본으로 바꾼 행은 HYBRID_50 · BALANCED 로 되돌아갈 수 없다(RUNNER 또는 해제 → 재편입만). 콘솔의 재적용 불가 사유 문구가 이 일방향을 말한다.
- **issues.md 로**: OVERRIDE · INHERIT 를 다시 노출하는 후속 change 는 같은 격리 거부를 붙일 것.
