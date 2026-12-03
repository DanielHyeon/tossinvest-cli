# a217 1.3 — 편집 표면 · 전제 검증

- 측정 순간: 2026-12-03, worktree `/home/daniel/tossos-work/a217`, HEAD `dce8b0c65`(Go 소스는 base `dace86eac` 와 같은 바이트 — 이 change 는 Go 무수정).
- 분기 근거: `analysis/ast-evidence/*.ast.json`(tools/logic-map) 과 그 기계 줄 대응 `ast-evidence/branch-lines.txt`. 표기 `함수 Bn` = 그 ast.json 의 n 번째 분기.
  이번 1.3 에서 23 개를 더 추출했다(`ast-evidence/commands.txt` 끝 절). 손으로 고른 분기 주장 없음.
- 실행 증거: `analysis/experiments/`(scratch 사본에서 돌린 실험 2 개 — 저장소 시험이 아니라 `.go.txt`). 재현: HEAD 를 `git archive HEAD | tar -x` 로
  scratch 에 풀고 두 파일을 `internal/journal/a217_experiment_late_old_policy_test.go` · `internal/exitpolicy/a217_experiment_pnew_test.go` 로 복사한 뒤
  `GOFLAGS='-trimpath -buildvcs=false' go test ./internal/<pkg>/ -run TestA217Experiment -v -count=1`. 원문은 같은 폴더 `*.out.txt`(go1.26.5 linux/amd64).
- CodeGraph: 이 worktree 는 색인이 없고 이번 1.3 에서 CodeGraph 를 새로 질의하지 않았다(호출자 근거는 1.1 의 `analysis/codegraph-callers.txt` — v1.6.7,
  primary 색인 읽기 전용 · `position_policy_command.go` 줄 2 어긋남 — 와 `rg` 전수). `make sdd-sync` 미실행. CodeGraphContext: `not-applicable: CGC 미가동(2026-12-02)`.
- 표기: **확인함**(AST · 실행 · rg 로 직접 봄) / **추정**(코드에서 유도, 실행 안 함) / **확인 못 함**.

## 요약 — design 전제 판정

| 항목 | design 전제 | 판정 |
|---|---|---|
| (가) | 보호선 계산은 exitpolicy 기존 계산 재사용, D3 열 집합 = 스키마 | **맞음(조건부)** — 재사용할 수 있는 것은 `EvaluateLadder` 한 함수(실험으로 P_new · rung 재현). D3 표에 `snapshot_status='SEED'` 가 빠져 있다(필수 — 아래). |
| (나) | 기존 가드가 정책 identity 불일치 판정을 거부하는지 확인 | **거부하지 않음(실험 확인)** → design D5 의 사전 결정 갈래(「정책 identity 불일치 판정 거부」 한 갈래 추가)로 간다. 늦은 판정은 거부되지 않을 뿐 아니라 **정책 identity 를 옛 정책으로 되돌리고 보호선을 내린다**(70700 → 70000). |
| (다) | exit 이벤트 이름 열거 자리 전수, `REAPPLIED` 처리 | 열거 자리 3 곳 모두 `proposed_intent_id` 가 있는 행만 본다 → intent 없는 `REAPPLIED` 는 **어느 목록에도 넣지 않아도 된다**(a200 표지와 같은 선례). census 시험 0. |
| (라) | 브로커 보호 주문이 baseline 을 따라가는지 | **현재 main 에는 따라갈 브로커 보호 주문이 없다(UNWIRED, 생산 호출자 0)**. 다만 진행 중 a100 D9 는 「baseline_price 는 단조」를 상속 불변식으로 두고 후퇴 거부를 계획(tasks.md:492 「5.4 더 안전한 방향으로만 교체. trigger 후퇴 거부.」) — a217 의 승인된 하향과 충돌. **Manager 보고.** |
| (마) | 엔진은 다음 주기에 새 정책을 읽음(캐시 없음) | **맞음** — 정책 캐시 없음, generation 유지 · MANAGED 유지라 작업 집합에서 빠지지 않음. |
| (바) | v37 은 「기존 관례」대로 표 재작성으로 CHECK 확장 | **전제 틀림** — 저장소 관례는 표 재작성이 **아니다**. 마이그레이션 규칙 3 · 4 와 v17 · v18 · v23 선례는 「재작성 대신 동반 표 / 옛 표를 이름 바꿔 보존」. 제자리 재작성 선례 0. **Manager 결정 필요.** SchemaVersion=36 을 리터럴로 고정한 시험은 0. |
| (사) | 편집 함수를 고정한 구조 시험 · 뒤집힐 시험 | a166 shapes/sites 에 편집 함수 0. a111 시험이 `handlePositionManagement` 의 직접 시계 호출 수를 센다. 뒤집힐 시험 4 개(아래 표). |

추가로 Manager 가 정해야 할 것(design 이 다루지 않은 입력 · 결과) — §8.

---

## (가) 보호선 · 도달 rung 계산에 재사용할 exitpolicy 함수, D3 열 집합

**재사용 함수: `exitpolicy.EvaluateLadder` (확인함 — AST + 실험).**
- 「rung lock」과 「runner trail」은 독립 공개 함수가 아니라 `EvaluateLadder` 안의 단계다:
  rung 탐색 `EvaluateLadder` B13 · B15(ladder.go:374-382, `i > newIndex && returnPct >= target`), lock · trail 합성 B16 · B18(ladder.go:386-414 —
  `lockPrice` + `BuildCandidates` + runner trail 후보 + `ComputeProtectedStop`). 공개 함수 `LockPrice`(ladder.go:495, B1 하나)는 lock 하나만 주고
  runner trail 을 공개로 계산하는 함수는 없다(rg `CandidateHighWaterRunner` 생산 사용처 = ladder.go:400 하나). `EvaluateLadderSnapshot` 은 관측 문맥
  (observation id 등)을 요구하는 판정용 감싸개라 preview 계산에 맞지 않다.
- 호출 모양(새 계산식 없음): `EvaluateLadder(LadderInput{EntryPrice: entry, InitialStop: initial_stop, ObservedPrice: high_water, HighWater: high_water,
  Baseline: initial_stop, State: {새 정책 identity, ActivatedRung: NoRung, TakenRatioTotal: 현재 taken, PendingAction: None, PendingRung: NoRung},
  Policy: CommonLadderForPosition(대상, adopted=true)})` → `NextState.ActivatedRung` = D3 의 active_rung, `Baseline` = D4 의 `P_new`.
  `Baseline: initial_stop` 이면 `ComputeProtectedStop` 의 「previous 아래로 안 감」(candidate.go:86-88, B8)이 `P_new ≥ initial_stop` 을 주고,
  rung 미도달이면 B16 거짓 → `P_new = initial_stop`(D4 문장 그대로). 반환의 `Action` · `Proposal` 은 버린다(실험에서 `LADDER_PARTIAL` 이 나옴 — 소급 매도 금지).
- 실험(`experiments/exitpolicy_pnew_from_evaluate_ladder.out.txt`, 진입 10000 · 초기 손절 9500 · 편입):
  design §4-1 HYBRID_50 hw +4.2% → rung 1 · P_new **10120**(design 값과 같음); HYBRID_50 hw +8% → rung 3 · 10380(lock); hw +20% → rung 3 · 11220(runner trail 이김);
  RUNNER(편입) hw +4.2% → rung 0 · 10000; BALANCED hw +1.0% → NoRung · 9500(=initial_stop).
- 관측가 = 고점으로 넣으므로 breach 갈래(`EvaluateLadder` B25, ladder.go:439 `observed < baseline`)는 타지 않는다: 등록 3 정책의 lock% ≤ 같은 rung 의 trigger%(common_policy.go:33-71 표),
  trail 은 hw × (1 − 6.5%) < hw. **추정**(표에서 유도, 정책 표가 바뀌면 다시 볼 것).
- 다음 주기 정합(확인함 — AST): 엔진은 `checkLadderPolicyStillFits` B5(exitloop.go:1305, 저장 rung 의 lock > baseline 이면 거부)를 지난다 —
  D4 의 baseline = max(현재, P_new) 이고 P_new ≥ lock(새 rung) 이므로 통과. 승인된 하향(baseline = P_new)도 P_new ≥ lock 이라 통과.
  `EvaluateLadder` B2 · B4 · B5(정책 ID · version · digest 일치)는 행 identity 를 `seedPolicyIdentity(LADDER, id, adopted=true)` →
  `LegacyLadderPolicyIdentity(id, true)`(identity.go:51-80) 로 쓰면 `CommonLadderForPosition(id, true).Identity()` 와 같다(RUNNER 편입 사본 digest 포함).
- journal 이 exitpolicy 를 import 할 수 있나: **이미 한다**(exit_state.go · position_policy.go import). 순환 없음.

**D3 열 집합 vs 실제 스키마(확인함 — `exitStateSelect` apply_hook.go:590-597 의 34 열, ALTER 전수 rg).**

| 열 | D3 | 판정 |
|---|---|---|
| policy_kind · policy_id · policy_version · policy_digest | 대상 identity | 맞음 |
| entry_price · initial_stop · high_water · taken_ratio_total · lifecycle_generation · ratchet_level | 유지 | 맞음. **initial_risk · position_generation 도 유지**(D3 에 이름 없음 — 바꿀 까닭 없음) |
| active_rung · baseline_price | D3 · D4 | 맞음 |
| pending_action · pending_level · pending_intent_id | D1 로 이미 NULL | 맞음 |
| completed | D1 로 0 | 맞음 |
| snapshot_id · decision_id · observation_id · next_target · next_protection · last_observation_source · last_observed_at · snapshot_action · snapshot_ratio · projected_quantity · state_only · suppressed_reason · effective_snapshot_json (13) | NULL(「READOPT 와 같은 열 집합」) | 맞음 — READOPT UPDATE(apply_hook.go:727-737)와 같은 13 열 |
| **snapshot_status** | **D3 에 없음** | **`'SEED'` 여야 한다(필수).** `scanExitStateResult` B17 · B18(exit_snapshot.go:675-683): SEED 면 위 13 열이 전부 NULL 이어야 하고, B20(L689): EVALUATED 인데 13 열이 비면 `partial_evaluated_tuple` 손상 → 그 포지션 판정이 손상으로 빠진다. READOPT 도 SEED 를 쓴다(apply_hook.go:738). |
| updated_at | — | now |

- SEED 의 효과(확인함 — AST): 다음 주기 `requiresFullJudgement` B1(exitloop.go:1201, SEED 면 참) → `record` → 전체 판정. heartbeat 경로
  `RefreshExitObservation` 은 B12(L91 effective NULL) · B14(L98 status ≠ EVALUATED)로 거부 — 아래 (나) 실험에서도 두 변형 다 거부됨.
- 「마지막 관측가」(D4 경고) 원천: exit_states 에 관측가 열이 없다. 콘솔이 보이는 관측가는 effective 스냅숏 JSON 의 `ObservedPrice`
  (`operatorview.BuildExitLine`, console/position_policy.go:299-308). REAPPLY preview 는 커밋 **전** 행을 읽으므로 그 값이 있고, 커밋 뒤엔 다음 판정 전까지
  「관측가 없음 · 평가 전」으로 보인다(READOPT 와 같음).

## (나) D5 — 기존 `recordExitJudgementTx` 가드가 「판정의 정책 identity ≠ 현재 행」을 거부하는가

**판정: 거부하지 않는다(확인함 — AST + 실행).** 그리고 거부 안 된 늦은 판정은 REAPPLY 를 조용히 되돌린다.

AST 근거(`journal--Journal.recordExitJudgementTx` 59 분기 · 호출 대상 AST):
- B9(L427) `validateJudgementSnapshot` — 그 함수 B2(exit_snapshot.go:290)는 판정 필드와 **판정 자신의 스냅숏**(`line.Policy == judgement.Provenance.Policy` 등)을
  비교한다. DB 를 읽지 않는다(호출 전에 tx 도 없음 — B10 의 BeginTx 는 L434). 현재 행 identity 와 무관.
- B12–B17(L444-462) floor 비교 — `judgement.ExpectedFloorState != nil` 인 floor 후보에서만 돈다. 비교 열은 snapshot id · baseline · high_water · ratchet_level ·
  active_rung · 수량 · taken · pending 3 열 — **policy 열 없음**(B17 L460 원문). 일반 판정(`ExitObserver.record` 가 floor 아닐 때)은 이 블록을 건너뛴다.
- B20(L471) · B24(L485) — lifecycle generation · MANAGED 만 본다. D2 가 generation 을 유지하고 MANAGED 를 유지하므로 통과한다(design D5 문장과 같음).
- B29(L512) `recomputed == nil` 일 때만 `notBelow`(B30 · B31) — 엔진 판정은 늘 스냅숏 경로(생산 호출자는 `exitloop.go:1450` 하나, `record` 가 Provenance 를
  늘 채움)라 **단조 검사도 안 돈다**.
- B33 · B35 → `SelectRecoverySnapshot`(recovery.go) — 그 함수 B2(L138) `saved == nil` 이면 재계산 후보를 그대로 고른다. D3 가 `effective_snapshot_json` 을
  NULL 로 두므로 saved 는 nil 이다. (saved 가 남아 있었다면 B4 L144 `sameRecoveryPolicy` 가 `ErrRecoveryIdentity` → recordExitJudgementTx B36-B38 이 **격리**하고
  commit 한다 — 거부가 아니라 판정 정지. 어느 쪽도 「거부하고 다음 주기 재계산」이 아니다.)
- B44(L585) → UPDATE(L591-601)가 `policy_id · policy_version · policy_digest` 를 **판정 스냅숏의 정책으로** 쓴다.

실행(`experiments/journal_late_old_policy_judgement.out.txt`, 합성 값): HYBRID_50 LADDER 포지션(진입 70000 · 초기 손절 68000)에 고점 71800 판정 기록 →
그 상태로 옛 정책 판정(가격 71900)을 미리 계산 → SQL 로 REAPPLY 흉내(BALANCED identity · rung 1 · baseline 70700 · SEED · 13 열 NULL) → 늦은 판정 기록:

| 변형 | 결과 |
|---|---|
| `effective_snapshot_json=NULL`(design D3) · `RecordExitJudgement` | **err=nil**, 정책 BALANCED→**HYBRID_50**, baseline 70700→**70000**, rung 1→0, 격리 없음 |
| effective 를 남긴 변형 · `RecordExitJudgement` | 위와 같음(saved 도 옛 정책이라 같은 정책 비교를 통과) |
| NULL · `RefreshExitObservation` | 거부(`is not evaluated`) — 무변경 |
| 남긴 변형 · `RefreshExitObservation` | 거부(`refresh requires evaluated state`, SEED 때문) — 무변경 |

결론:
1. design D5 의 사전 결정대로 `recordExitJudgementTx` 에 「판정 정책 identity ≠ 현재 행 identity → 거부(아무것도 안 씀)」 갈래가 **필요하다**.
   이 가드는 정책 정확성만이 아니라 **보호선 하향 경로를 막는 가드**다(위 실험의 70700→70000). 시험 7 은 정책 복귀와 보호선 하향 둘 다 단언할 것.
2. 위치: identity 를 읽어야 하므로 tx 안(B11 `scanExitProgress` 뒤). 현재 `scanExitProgress`(exit_state.go:671-704, 5 분기)는 policy_id · version · digest 를
   읽지 않는다(SELECT 원문) → 그 SELECT 를 넓히거나(편집) 별도 조회(새 함수)가 필요하다. 아래 편집 표면은 전자로 잡았다.
   거부 오류는 엔진이 「다음 주기 재계산」으로 다루는 기존 신원이어야 한다 — `ExitObserver.record` B16-B18(exitloop.go:1451-1458)은 `ErrProposalPending` ·
   `ErrExitSnapshotQuarantined` 만 따로 다루므로, 새 오류가 다른 신원이면 엔진이 그것을 어떻게 기록 · 경보하는지 3.x 에서 정해야 한다(추정 — record 의 나머지 갈래 미열거).
3. 남는 틈(극단 edge, 새 가드 아님 — Manager 판단): **A→B→A 두 번 REAPPLY 가 한 관측 주기 안에** 끝나면 늦은 A 판정은 identity 가 같아 통과하고,
   스냅숏 경로엔 단조 검사가 없어(B29) 그 사이 올라간 보호선을 내릴 수 있다. 주기(수 초) 안에 preview+apply 두 번이 필요하다.

## (다) exit 이벤트 이름을 열거하는 곳 전수와 `REAPPLIED`

rg 전수(`ExitEvent*` 상수 사용처 · `'OPENED'…` SQL 리터럴 · `FROM exit_events` 읽기 18 곳, openspec 제외 — 확인함):

| 자리 | 열거 | 적용 행 | REAPPLIED 처리 |
|---|---|---|---|
| `a207_compact_evidence.go:16-17` `a207HookActions` | 7 개 | 쿼리 L35-36 `coalesce(e.proposed_intent_id,'') <> ''` 인 행만 | 넣지 않음 — REAPPLIED 는 intent 없음 |
| `a206_exit_evidence_compact.go:37-38` `a206KeepSQL` 리터럴 | 7 개 | L36 같은 intent 조건 | 넣지 않음 |
| `a166_replay_origin.go:37-38` `ExitProposalForIntent` B6 · B7 | 7 개 | L16-19 `WHERE e.proposed_intent_id=?` | 넣지 않음 |
| 나머지 읽기(account_views · provenance · trade_outcomes · exit_state.go:891 · backfill) | 없음 / `COMPLETED` 한 값 | — | 원문 action 표시만 |

- 선례: a200 의 `ADJUSTMENT_CLOSE_FILL_RECOGNISED` 도 intent 없는 행이라 세 목록 어디에도 없다(a200_adjustment_close_fill_recognition.go:147). READOPTED 행도 intent 없음(apply_hook.go:751-754).
- `exit_events.action` 에 CHECK 없음(core_domain.go:258) → 스키마 변경 불필요.
- 목록을 고정하는 census 시험: 0(rg `a207HookActions`, `ExitEventReadopted` 시험 사용처 0). exit_e2e_test.go:538-543 은 한 시나리오의 기대 순서이지 census 아님.
- 권고: 세 목록 무편집(YAGNI). `REAPPLIED` 행은 반드시 `ProposedIntentID` 를 비워 쓸 것 — 채우면 세 목록이 그 행을 「무장 행」으로 오인한다(추정 — 쿼리 조건에서 유도).

## (라) 브로커 보호 주문(a100/a105)이 baseline 변경을 따라가는가

- **현재 main: 따라갈 브로커 보호 주문이 없다(확인함 — rg).** `protection.NewController` · `ReplaceFromExitSnapshot` · `TriggerFromExitSnapshot` 생산 호출자 0
  (정의 controller.go:102 · 288 · 296 뿐). `execgw.ProfileProtection = ProtectionUnwired` 상수(execgw/protection.go:66, 「Nothing in this build produces WIRED」).
  콘솔 `Protections` 는 생산 배선 0(`Protections:` 대입 rg 0). 엔진 배선은 `NewPairedReadinessAdapter`(engine/gateway.go:314, 판정 표시용 UNWIRED).
  → REAPPLY 의 baseline 변경은 엔진 관측 루프에만 닿는다. 「하향 시 브로커 트리거가 안 따라 내려감」은 지금 해당 없음.
- **a100 과의 충돌(Manager 보고):** 진행 중 `a100-wire-fill-to-broker-protection` design D9(design.md:503-535)는 상주 trigger 를 `exit_states.baseline_price` 에서 유도하고
  「baseline 단조는 이미 있는 불변식 … 후퇴 거부는 방어적 단언으로 남기고(tasks 5.4), 그 단언이 깨지면 exit 경로의 결함」이라 적는다.
  a217 D4 의 승인된 하향은 그 상속 불변식을 깬다(READOPT 도 이미 깨지만 a100 design 은 재편입을 「목록에서 잠시 사라짐」(design.md:302)으로만 다루고 baseline 하향은 언급하지 않음 — rg `readopt|position_policy|재편입` 1 건).
  a100 이 먼저 착지하면 하향 REAPPLY 뒤 상주 trigger 는 내려가지 않고(더 보수) 단언이 「exit 경로 결함」을 기록할 것이다(추정). 두 change 중 어느 쪽 문서에 이 상호작용을 적을지 결정 필요.
- a105(`protection-supervision-goes-wired`)는 구현 0 · 문서뿐(proposal.md).

## (마) 엔진이 다음 주기에 새 정책을 읽는다는 전제

**맞음(확인함 — AST).**
- `ExitObserver.workingSet` 이 주기마다 `OpenExitStateResults` 로 행을 읽고(evidence Q2, workingSet B1-B3), `ladderFor` B1-B3 가 행의 `PolicyID` 로
  `CommonLadderForPosition(id, Adopted())` 를 해소한다. 관측자 필드 중 정책 관련 상태는 `o.ladder` 하나이고 `default_v1`/빈 ID 일 때만 쓰인다(ladderFor B1 · B2).
  나머지 맵 필드(unmanaged · refused · delayedSince · clearStreak · …, exitloop.go:283-324)는 경보 · 지연 상태이지 정책 캐시가 아니다.
- 작업 집합 유지: `currentManagedExitLifecycle`(apply_hook.go:599-609)은 최신 lifecycle 이 MANAGED 이고 generation 이 같은 행만 고른다 — D2 는 둘 다 유지 → REAPPLY 중 · 뒤 빠지지 않음(보호 공백 없음).
- 엔진 진입 포지션은 범위 밖(B1): workingSet B8(L632) `strategyProtectionMatchesExit` 불일치 래치 — design 과 같음.
- 반영 경로: SEED → `requiresFullJudgement` B1 → `judgeLadder`(B1 ladderFor · B2 checkLadderPolicyStillFits · B6 EvaluateLadderSnapshot) → `record` → 기록.
- 엔진 주기 단위 시험은 아직 없다(evidence 「확인 못 함」 2 그대로) — design §4-8 이 새로 만든다.

## (바) 스키마 v37 — 마이그레이션 관례와 SchemaVersion 고정 시험

**관례(확인함 — schema.go 원문):**
- schema.go:8-22 규칙 — 「1. released step 수정 금지 · 2. 새 열은 nullable/DEFAULT · 3. 다른 버전이 읽을 수 있는 열을 drop/rename 금지 · **4. 마이그레이션에서 과거 행을 다시 쓰지 않는다**」, 다운 마이그레이션 없음(롤백 = 옛 바이너리가 `ErrSchemaTooNew` 로 거부 + 자동 사전 백업).
- 제약을 넓혀야 했던 선례는 전부 **재작성을 피했다**: v17 주석(schema.go:96-100) 「SQLite cannot add columns to an existing primary key, so the released … table remains the immutable legacy surface while new … use an additive companion table」,
  v18(L101-106) 「the released … table cannot have its global UNIQUE constraint widened without a destructive rebuild, so it remains a legacy compatibility surface」,
  v23(L124-129 · risk_bucket.go:756-758) 옛 표를 `*_v22` 로 **이름 바꿔 보존**하고 새 표를 만듦(「explicit compatibility-rebuild exception to rule 3: no legacy table or row is dropped」), v35 는 트리거만 교체.
- 제자리 재작성(새 표 → INSERT SELECT → DROP → RENAME) 선례: **0**(rg `RENAME TO|DROP TABLE` 생산 코드 — v23 의 RENAME 3 줄 · a206 임시 표 DROP 뿐).
- **design D6 의 「기존 마이그레이션 관례를 따르고(표 재작성)」는 관례와 다르다.** 선택지(Manager 결정):
  (a) 제자리 재작성 — 규칙 3 · 4 의 예외를 새로 만듦(행 복사 · 표 drop). 선례 없음.
  (b) v23 꼴 — `position_policy_events` → `position_policy_events_v36` 로 이름 바꿔 보존, 넓힌 CHECK 의 새 표 생성. 읽는 곳 `Journal.PositionPolicyAudit`
      (position_policy.go:329-347, 생산 호출자 0 · 시험만)가 두 표를 합쳐야 하고 `TestSchemaTablesAndColumns` 표 목록(schema_test.go:82-140)에 새 이름 추가.
  (c) v17/v18 꼴 동반 표 — 예: REAPPLY 전용 감사 표(새 표만, 옛 표 무변경). 순수 additive. `PositionPolicyAudit` 합치기 · 표 목록 추가는 (b) 와 같음.
  (b)(c) 둘 다 FK(`position_policy_events` → lifecycles) 를 새 표에도 둘 것. 셋 다 v37 = 롤백 이미지(v36) 거부는 같다.
- position_policy_events 에 트리거 없음(rg `CREATE TRIGGER` — exit_states · position_policy_* 대상 0), 이 표를 참조하는 FK 없음.

**SchemaVersion 을 고정한 시험 · census(확인함 — rg):**
- 리터럴 36 으로 상수를 고정한 시험: **0**. 시험은 `journal.SchemaVersion` 상수와 비교한다(migration_v10/v12/v13 crash 시험, a084, riskbucket/strategyrouter a127 주입 시험 등 — 상수를 따라감).
- 리터럴 36 이 나오는 곳 2 개 — 둘 다 v37 에도 그대로 유효: `internal/journal/a150_marker_migration_test.go:23`(`openJournalAtSchema(t, path, 36)` = `migrationsThrough(36)` 명시 판),
  `tools/a130-outcome-backfill/main_test.go:121`(`schemaGuard(36, 35)` 순수 함수 인자).
- 생산 쪽 상수 소비: riskbucket `production_snapshot_authority.go:419-429` · strategyrouter `production.go:636-645` 는 원장 user_version == 주입 상수(서명값 아님) — 엔진이 기동 때 마이그레이션하므로 영향 없음(추정 — 운영 원장 미열람). `internal/console/portfolio.go:137` 표시용.
- 진행 중 다른 change · 원격 브랜치 중 v37 을 쓰는 것: 0(rg `schemaV37|SchemaVersion = 37` — openspec 활성 change 와 origin 브랜치 schema.go).
- 새 마이그레이션 시험은 최근 선례 `migration_v35_test.go`(openJournalAtSchema 로 옛 판 생성 → 새 판 열기 → 기존 행 보존 · 새 제약 확인)를 따른다.

## (사) 편집 함수를 고정한 구조 시험 · 뒤집힐 기존 시험

**구조 · census:**
- a166 `internal/accountbudgetruntime/testdata/a166-wiring/{shapes,sites}.json`: 아래 편집 함수 0(shapes 에 `PositionPolicy` · `position_policy` · `exit_state` · `exitloop` 0 건;
  sites 에는 `PositionPolicy*Server.Close` 의 `sync.Once` 두 자리뿐). 단 REAPPLY 가 `prepare` 에 **새 시세 읽기**를 넣으면 sites census 와 a166 rate 예산 시험
  (`TestA166ReadoptSharesEnginePriceHint`)이 영향 — design 은 시세 읽기를 요구하지 않음(D4 관측가는 스냅숏에서).
- `internal/console/a111_exit_freshness_test.go:62-91` 가 `runtime.Caller` 로 `handlePositionManagement` 의 **직접** `Clock.Now` 호출 수를 센다(「exactly pre/post」 L301 · L412).
  → 그 함수 본문에 직접 시계 읽기를 더하면 안 된다(버튼 token 시각은 `policyAction` 안 `c.now()` 라 셈 밖).
- `internal/console/static_test.go:403-410` 가 mutating 라우트 목록을 고정 — REAPPLY 는 기존 `/position-management/preview` · `/apply` 를 쓰면 무영향.
- position-management 화면의 렌더 해시 census: 없음(rg `hash|digest|golden` × `templ|render|page` 콘솔 시험 0 건 해당). a163 은 엔진 source-age 로그 시험이라 무관.
- `schema_test.go` `TestSchemaTablesAndColumns`(표 전수) — (바) 의 (b)(c) 를 고르면 표 이름 추가.

**뒤집힐 기존 시험(본문 편집 → gate ⑤ 가 시험 함수 번들도 요구):**

| 시험 | 파일:줄 | 왜 |
|---|---|---|
| `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance` | internal/positionpolicy/model_test.go:29 | 빈 effective 문구 「공통 정책 상속」 → 「저장된 정책 없음」(D7) |
| `TestPositionManagementOffersReleaseOnlyForExternalAdoption` | internal/console/position_policy_test.go:302 | 엔진 진입 행에 「균형형」 버튼을 요구(L314) — D7 은 엔진 진입 행 정책 버튼 0 |
| `TestPositionPolicyStaleReturns412AndNeverRetries` | internal/console/position_policy_test.go:245 | 픽스처 effective = BALANCED 인 편입 행에서 「균형형」 버튼 token 을 찾음(L251) — D7 은 현재 effective 정책 버튼을 그리지 않고 OVERRIDE 버튼 0 |
| `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply` | internal/console/position_policy_test.go:334 | 같은 이유(L338) |

- 유지되는 시험(확인함 — 본문 읽음): `TestPositionManagementIsInputFreeResponsiveAndExplicit` 의 「공통 정책 상속」은 desired 라벨 · 섹션 문구로 계속 나옴;
  `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot`(OVERRIDE 경로 무변경); 「자동관리 해제」 · 「새 generation 재편입」 token 을 쓰는 시험들.
- `State` 에 exit 진행 값을 넣으면(§8-2) `position_policy_events.before_json/after_json` 의 모양이 모든 명령에서 바뀐다 — 그 JSON 내용을 단언하는 시험은 0
  (`TestPositionPolicyOverrideCASAndAuditAreAtomic` 은 비어 있지 않음만 봄, position_policy_test.go:97).

## 편집 표면(설계가 요구하는 기존 함수) — 1.4 번들 대상

| # | 함수 | 파일 | 근거(design) | 번들 |
|---|---|---|---|---|
| 1 | `Journal.ApplyPositionPolicy` | internal/journal/position_policy.go | D2 새 REAPPLY 갈래(B6 READOPT 갈래 옆) | `function-logic/internal-journal--journal.applypositionpolicy/` |
| 2 | `previewPositionPolicy` | internal/journal/position_policy.go | D1 거부(B2 · B3 의 pending/CLOSING 갈래에 REAPPLY, B8 switch 에 case) | `internal-journal--previewpositionpolicy/` |
| 3 | `Journal.recordExitJudgementTx` | internal/journal/exit_state.go | D5 정책 identity 불일치 거부 갈래((나) 결론) | `internal-journal--journal.recordexitjudgementtx/` |
| 4 | `scanExitProgress` | internal/journal/exit_state.go | 3 의 가드가 tx 안에서 행 identity 를 읽음 | `internal-journal--scanexitprogress/` |
| 5 | `scanPositionPolicyScope` | internal/journal/position_policy.go | D5 preview before 의 exit 진행 값(+ `positionPolicySelect` 상수) | `internal-journal--scanpositionpolicyscope/` |
| 6 | `Request.Validate` | internal/positionpolicy/model.go | D1 · D4 REAPPLY action/reason · 정책 ID · 하향 플래그 | `internal-positionpolicy--request.validate/` |
| 7 | `State.EffectiveLabel` | internal/positionpolicy/model.go | D7 「저장된 정책 없음」 | `internal-positionpolicy--state.effectivelabel/` |
| 8 | `PositionPolicyCommandService.Apply` | internal/app/engine/position_policy_command.go | D4 하향 REAPPLY 의 확인 체크(B2) | `internal-app-engine--positionpolicycommandservice.apply/` |
| 9 | `PositionPolicyCommandService.issueCapability` | internal/app/engine/position_policy_command.go | D4 하향 REAPPLY 의 3 초(B6) | `internal-app-engine--positionpolicycommandservice.issuecapability/` |
| 10 | `Console.handlePositionManagement` | internal/console/position_policy.go | D7 버튼(B21-B25) | `internal-console--console.handlepositionmanagement/` |
| 11 | `reasonForPolicyAction` | internal/console/position_policy.go | REAPPLY reason(토큰 검증 `verifyPositionPolicyToken` 이 이 표로 action/reason 을 맞춤) | `internal-console--reasonforpolicyaction/` |
| 12 | `Console.handlePositionPolicyPreview` | internal/console/position_policy.go | D4 · D7 하향 위험 확인 · REAPPLY preview(L381 danger 식) | `internal-console--console.handlepositionpolicypreview/` |
| 13-16 | 위 「뒤집힐 기존 시험」 4 개 | — | 시험 함수 본문 편집 | `internal-positionpolicy--testunset…` 외 3 |

**조건부(구현 선택에 따라 — 지금 번들 없음, 고르면 그때 pre-edit 번들):**
- `PositionPolicyCommandService.prepare` — REAPPLY 에 서비스 계층 provenance 검사를 RELEASE 처럼 더할 때(journal `previewPositionPolicy` 의 새 REAPPLY case 가 RELEASE B14 와 같은 `ExternalLifecycleEligible` 판정을 하므로 필수 아님). 편집하면 `TestA166ReadoptSharesEnginePriceHint` 선택.
- `Console.policyAction` · `policyTokenPayload.request` — 하향 플래그를 선택 token 에 실을 때(새 함수로 피할 수 있음). 콘솔엔 자유 입력이 없으므로 플래그는 서명 token 이 운반해야 한다.
- `Console.writePositionPolicyError` — D1 「이름 있는 오류」를 새 sentinel 로 만들 때(기존 sentinel 을 감싸면 불필요).
- `Journal.PositionPolicyAudit` — (바) 에서 (b)(c) 를 고를 때.
- `Journal.PreviewPositionPolicy` — REAPPLY preview 가 State 밖 exit 열(entry · initial_stop · 스냅숏 관측가)을 따로 읽을 때.
- `PositionPolicyCommandService.verifyCapability` — REAPPLY 에도 READOPT 같은 신선도 한도를 둘 때(design 은 정하지 않음).
- 무편집 확인: `exitloop.go` 전부(엔진 판정 경로 무편집), `resetExitStateForReadoptTx`(새 함수는 새 파일), 세 exit 이벤트 목록((다)), `Journal.RefreshExitObservation`((나) — SEED 로 이미 거부).
- 상수 · 변수(gate ⑤ 대상 아님): `SchemaVersion`, `migrations`, `positionPolicySelect`, `positionpolicy` Action/Reason 상수, 템플릿 문자열(`templates_position_policy.go`).

## 8. Manager 결정이 필요한 것(설계 밖 · 전제 불일치)

1. **(바) v37 방식** — design D6 의 「표 재작성 = 관례」는 틀림. (a) 제자리 재작성(새 예외) / (b) v23 꼴 이름 바꿔 보존 / (c) 동반 표 중 선택. (b)(c) 는 `PositionPolicyAudit` 편집 · 표 census 추가.
2. **D5 before 값을 어디에 넣을지** — `positionpolicy.State` 에 exit 진행 값(baseline · high_water · rung · taken · identity)을 넣으면 `Apply` B4(`current != grant.before`,
   position_policy_command.go:205)가 **모든 명령**에 적용되어, preview 와 apply 사이(RELEASE/READOPT 는 최소 3 초)에 고점이 한 번만 움직여도
   OVERRIDE · INHERIT · RELEASE · READOPT 가 `ErrVersionMismatch` 로 거절된다(추정 — 비교 식에서 유도). REAPPLY 에만 비교되는 별도 필드가 필요한지 결정.
   또 B6(L212)은 **commit 뒤** 비교라 「아무것도 안 씀」을 못 지킨다 — design 문장대로 쓰기 tx 안 비교(요청이 기대 exit 값을 운반)가 필요하다(B4 는 tx 밖 읽기라 TOCTOU).
   하향 플래그의 capability 결속은 이미 구조적으로 된다 — Apply 는 `grant.request`(preview 때 묶인 요청)만 쓰고 브라우저는 capability · confirm 외 아무것도 못 보냄.
3. **a208 floor-only 사본 행** — 편입 보호선 사본(`COMMON_LADDER_HYBRID_50_ADOPTED_FLOOR_ONLY`, a208_adopted_floor_only.go:15 · `IsAdoptedFloorOnlyPolicyID`)으로 열린 편입 포지션도 D1 대상이 된다.
   D7 은 그 행에 등록 3 정책 버튼(하이브리드 50 포함)을 모두 그린다 → REAPPLY 하면 부분익절이 다시 켜진다. exit-policy spec:1062 「그 포지션에는 부분익절 발의가 생겨서는 안 된다(SHALL NOT)」,
   spec:1102 는 READOPT 만 「토글 무관 — 별도 change 범위」로 열어 둠. REAPPLY 가 이 행을 거부할지 · 허용하고 spec 을 MODIFIED 할지 결정 필요(design 이 다루지 않음).
   rung 표는 사본과 HYBRID_50 이 같아(트리거 · lock · trail 동일, 부분만 0 — spec:1062) rung 이전은 문제없다.
4. **(라) a100 의 「baseline 단조 상속」과 승인 하향의 충돌** — 어느 change 문서에 적을지.
5. **(나) 극단 edge A→B→A** — 한 주기 안 두 REAPPLY. 정책 identity 가드로는 못 막음. `unsupported` 로 닫을지 결정.

## 확인 못 함 / 안 한 것

- 엔진 주기 단위 실행(REAPPLY 커밋 → 다음 `ObserveOnce` 가 새 표로 판정) — AST 경로만. design §4-8 이 만들 시험.
- `ExitObserver.record` 가 새 거부 오류를 받았을 때의 경보 · 지연 처리(B16-B19 밖 갈래) — 3.x 에서 그 오류 신원을 정할 때 볼 것.
- 운영 저널의 편입 포지션 중 floor-only 사본 · RATCHET · LADDER 분포(운영 저널 열람 금지).
- 전체 시험 · 게이트 · `make sdd-sync` 미실행. 1.4 BTM 의 시험 대응은 후보 시험 파일의 시험 함수를 하나씩 커버리지로 돌려 잼(`analysis/harness/btm_coverage.py` → `btm-coverage.json` · `.log`, 편집 전 HEAD).

## 9. Manager 결정 M1~M6 뒤 실현 가능성 — M4 · M2 (2026-12-03, base design `b9caeeda3`)

새 AST: `ast-evidence/` 의 `engine--ExitObserver.{judge,ObserveOnce,reportCycle}`, `journal--{hydrateExitEventEvidence,exitEventEvidence.any,appendExitEventTx,Journal.PositionPolicyAudit}`(commands.txt 「§9 추가 추출」).

### 9.1 M4 — REAPPLY 감사를 exit 이벤트 행에 담을 수 있나 → **아니오. (c) 동반 표 필요(v37 additive)**

**exit_events 의 열(확인함):** 기본 9 열 `id INTEGER · position_id · observed_price · high_water · baseline_after · level_after · action · proposed_intent_id · created_at` 전부 TEXT(core_domain.go:251-261), v10 증거 20 열(exit_snapshot.go:40-59: position_generation INTEGER · policy_id · policy_version · policy_digest · snapshot_id · decision_id · observation_id · next_target · next_protection · observation_source · observed_at · projected_quantity · proposal_ratio · state_only INTEGER · suppressed_reason · saved/recomputed/effective_snapshot_json · effective_source · arm_suppressed_reason — 그 외 TEXT), `lifecycle_generation INTEGER`(position_policy.go:23). **자유 JSON 열은 없다.**
- 증거 20 열 중 하나라도 채우면 읽기가 깨진다: `exitEventEvidence.any`(exit_snapshot.go:381-388)가 참 → `hydrateExitEventEvidence` B3(L408) `!full()` → `ErrExitSnapshotCorrupt`, full 이어도 B5-B7 이 재계산 스냅숏 JSON · 평탄 열 일치를 요구(L416-425, `validateExitEventFlattenedEvidence` L428-452). 이 읽기를 쓰는 곳: `ExitEvents`(exit_state.go:891) · 계정 exit 이력(account_views.go:308-330) — 콘솔 이력 화면이 깨진다. `policy_id` 도 증거 열이라 정책 identity 를 이벤트 행에 둘 수 없다.
- 남는 자유 열로 담을 수 있는 것: `high_water` · `baseline_after` · `level_after`(rung) — **after 값 셋뿐**. before 값 · 정책 identity · taken · `lower_protection_approved` 는 못 담는다(열을 다른 뜻으로 쓰지 않는 한). `proposed_intent_id` 는 비워야 한다((다)).
- 결론: 스키마 무변경이면 D6 감사 내용(before/after 의 정책 · 보호선 · rung · high-water · taken · 하향 승인)과 ADDED spec 「감사 … 한 트랜잭션」을 못 채운다.

**lifecycle version 증가에 `position_policy_events` 행이 꼭 있어야 하나 → 코드상 강제는 없다(확인함 — rg 전수).**
- 생산 읽기: `Journal.PositionPolicyAudit`(position_policy.go:329-347, B1-B3) 하나, **생산 호출자 0**. 콘솔 · HTTP API(`cmd/tossctl/httpapi_reader.go:136` 은 `PositionPolicies` 만) · CLI 는 이 표를 안 읽는다.
- 표에 트리거 · 참조 FK 없음, version 과 감사 행 수를 대조하는 코드 없음.
- 시험: `position_policy_test.go:93 · 110 · 123 · 452 · 477`, `position_policy_crash_linux_test.go:53 · 111`(lifecycle 과 감사 행이 함께 생기고 함께 롤백), census `schema_test.go:111` · `migration_v12_test.go:28` · `migration_v12_crash_linux_test.go:45`. 전부 기존 명령 경로라 REAPPLY 가 이 표를 안 써도 깨지지 않는다.
- 불변식은 spec 쪽에만: position-exit-policy-management spec:9-11 「before/after/actor/server-defined reason audit 가 한 transaction」, a217 ADDED spec 과 D6.
- **판정: (c) 동반 표 `position_policy_reapply_events` 필요**(기존 `position_policy_events` 무편집, FK 는 lifecycles 로, `PositionPolicyAudit` 가 합쳐 읽음 — design M4). exit 이벤트 `REAPPLIED` 행은 after 의 high_water · baseline_after · level_after 만 담는 보조 기록으로 둔다.
- 추가 편집 표면: `Journal.PositionPolicyAudit`(번들 추가), `TestSchemaTablesAndColumns`(표 목록 — 번들 추가), `Journal.ApplyPositionPolicy` B18(감사 INSERT 갈래 — 이미 번들). 새 마이그레이션 상수 · 새 마이그레이션 시험은 새 코드.

### 9.2 M2 — 판정이 lifecycle version 을 들고 가려면

**지금 엔진은 version 을 얻지 않는다(확인함).** `exitStateSelect`(apply_hook.go:590-597)는 exit_states 열만, `currentManagedExitLifecycle`(apply_hook.go:599-609)은 MANAGED · generation 을 거르는 `EXISTS` 술어라 값을 돌려주지 않는다. `ExitState`(apply_hook.go:547~) · `ExitJudgement`(exit_state.go:247~)에는 `LifecycleGeneration` 만 있다. `recordExitJudgementTx` 는 tx 안에서 `SELECT adoption_generation,status`(L477-479)만 읽는다.

**바뀌는 함수(권고안 ii — 최소):**
| 함수 | 변경 | 번들 |
|---|---|---|
| `Journal.OpenExitStateResults`(exit_snapshot.go:723-743) | 엔진 작업 집합의 유일한 원천. 같은 SELECT(별칭 `e` 있음)에 현재 lifecycle version 열을 더하고 scan 감싸개(새 함수)로 `ExitState` 새 필드에 담음 | 추가 `internal-journal--journal.openexitstateresults/` |
| `ExitObserver.record`(exitloop.go:1337-1478) | `journal.ExitJudgement` 리터럴(L1349-1358)에 `m.state` 의 version 필드 하나 | 추가 `internal-app-engine--exitobserver.record/` |
| `Journal.recordExitJudgementTx` | L477 SELECT 에 version 추가, B24 옆 한 갈래(다르면 거부) | 이미 있음 |
| 구조체 `ExitState` · `ExitJudgement` 필드 | 함수 아님 | — |
- 왜 `exitStateSelect` 를 안 고치나: 그 상수를 쓰는 곳이 7 곳이고(strategy_protection_read.go:173 · exit_snapshot.go:724 · account_views.go:274 · exit_state.go:452 · apply_hook.go:619 · 633, 상수 정의 590) 별칭 없는 꼴과 `e` 꼴이 섞여 있다 — 상관 부질의 열을 넣으면 별칭 때문에 사용처 SQL 을 다 손봐야 한다(추정, 실측 안 함). 권고안 (i) 「상수 수정」을 고르면 `scanExitStateResult` 와 사용처 함수 6 개가 편집 대상(이번에 `scanExitStateResult` 번들은 대비로 만들어 둠).
- `workingSet` · `judgeLadder` · `RefreshExitObservation` 무편집: `managed.state` 가 `ExitState` 를 통째로 들고 가므로 필드만 따라간다.
- **주의(Manager 판단):** generation 검사는 0 을 「안 줌 → 현재 값」으로 본다(`recordExitJudgementTx` B19 L468). version 은 0 이 정상 값(첫 명령 전 가상 version, `scanPositionPolicyScope` · `previewPositionPolicy` B7)이라 같은 규칙을 쓰면 version 0 판정이 가드를 우회하고, 반대로 필수로 하면 version 을 안 주는 기존 journal 시험(ExitJudgement 리터럴 다수)이 거부된다. 「안 줌」을 따로 표현(포인터 · 별도 bool)해야 한다.

**거부된 판정을 엔진이 어떻게 다루나(확인함 — AST):**
- `ExitObserver.record` B16(L1451) 오류 → B17(`ErrProposalPending` → nil 반환) · B18(`ErrExitSnapshotQuarantined` → 격리 알림) 어느 것도 아니면 L1468 감싼 오류 반환. 새 거부(현 `ErrExitLifecycleStale` 와 같은 신원이면)도 이 갈래.
- `judge`(B7-B9 → judgeLadder/judgeRatchet) 가 그대로 반환 → `ObserveOnce` B8(L562): **첫 오류만** `cycle.Err` 에 담고 다음 포지션 판정을 계속 → `reportCycle` B1(L467): `obs.EventExitCycleFailed` 로그 「the loop retries on the next interval」.
- **경보 · 래치 · 격리 없음**(`alertRefused` · `noteDelay` · 격리 기록 호출 없음 — record B16 경로 AST calls). 다음 주기에 새 행으로 다시 판정한다(design M2 의 「한 주기 미룸」과 일치).
- 부작용 하나(추정 — record 경로에서 유도): 손절 · 전량 청산 발의면 기록 **전에** `clearTheSymbol`(record B6 · B7 · B9, L1390-1433)이 그 종목의 작동 중 주문(진입 매수 등)을 브로커에서 취소한다. 기록이 거부돼도 그 취소는 되돌리지 않는다 — 기존 generation 거부와 같은 순서라 a217 이 새로 만드는 행동은 아니지만, REAPPLY · OVERRIDE · INHERIT 창에 겹친 손절 판정에서도 일어난다. 남은 위험으로 기록.

### 9.3 번들 목록 갱신(1.4)
- 추가 4: `Journal.OpenExitStateResults`, `ExitObserver.record`, `Journal.PositionPolicyAudit`, `TestSchemaTablesAndColumns`(+ 대비용 `scanExitStateResult`).
- 제거 2: `scanExitProgress`(M2 는 identity 가 아니라 version — `recordExitJudgementTx` 안 lifecycle SELECT 로 충분), `scanPositionPolicyScope`(M3 — State 무변경).
- 나머지 조건부(§ 편집 표면 표 아래)는 그대로. M5 는 이미 번들된 `previewPositionPolicy` · `handlePositionManagement` 범위.
