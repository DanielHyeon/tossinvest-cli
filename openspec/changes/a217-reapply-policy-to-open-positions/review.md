# a217 review

## proposal-freeze 적대 리뷰 r1

- 리뷰어: 별도 컨텍스트 적대 리뷰(설계 작성자 아님), 2026-12-03.
- 대상: worktree `/home/daniel/tossos-work/a217`, HEAD `eb878bbca`(Go 소스 = base `dace86eac`). proposal · design(§6 M1–M7 우선) · specs 2 · tasks · `analysis/evidence.md` · `analysis/edit-surface.md` · 실험 원문 2 개.
- 방법: 인용 코드를 현재 HEAD 에서 직접 읽음. 분기 주장은 기존 AST 산출물(`analysis/ast-evidence/branch-lines.txt` 의 Bn)로 인용. 새 AST 추출 · 시험 실행 · CodeGraph 질의 없음(not-applicable: 이 리뷰는 문서 리뷰이고 인용한 분기는 모두 기존 산출물에 있음). 전체 시험 · 게이트 미실행.
- 판정: **freeze 전 수정 필요** — P1 2 건(보호선 하향 재발 경로 1, 격리 우회 · 손절 무기한 정지 1). P0 없음.

### 요약 표

| # | 심각도 | 주장 | 근거 |
|---|---|---|---|
| F1 | P1 | M2 version 가드가 「lifecycle 행 없음」에서 fail-open 될 수 있다 — 가장 흔한 첫 REAPPLY 가 무방비, 실험의 70700→70000 하향이 돌아온다 | apply_hook.go:599-601, position_policy.go:148-153, exit_state.go:477-484(recordExitJudgementTx B21), design M7 「안 준 호출은 검사 생략」 |
| F2 | P1 | 활성 판정 격리 중인 포지션을 REAPPLY 가 거부하지 않는다 — 격리 증거를 지우고, 재판정 창에서는 손절이 무기한 미평가로 남는다 | exitloop.go:688-697(workingSet B21-B26), :1036(judge B5), exit_snapshot.go:782-785, recordExitJudgementTx B33-B35, position-exit-policy-management spec 「판정 격리 해제」 |
| F3 | P2 | (B3 선택지 1) BALANCED 최종 전량 익절 rung 이 「이미 도달」로 처리되면 전량 익절이 영원히 안 나고 보호선은 +3.5% 고정(트레일 없음) — preview · spec 에 없음 | common_policy.go:33-41, ladder.go:453-460(EvaluateLadder B27 · B29), :392(B18) |
| F4 | P2 | 하향 플래그를 「preview 에서 고르는」 방법이 정해지지 않았다 — 브라우저 `confirm` 이 하향을 결정하도록 구현될 여지 | position_policy_command.go:189-192(Apply B2), console/position_policy.go:381-385 · :392-394 |
| F5 | P2 | heartbeat 경로(`RefreshExitObservation`)는 M2 가드 밖이고 SEED · effective NULL 로만 막힌다 — §4 에 고정 시험 없음 | exit_observation_refresh.go:91-100(B12 · B14), 실험 `journal_late_old_policy_judgement.out.txt` |
| F6 | P2 | `REAPPLIED` exit 이벤트가 이력 읽기(`ExitEvents` · 계정 exit 이력)를 깨지 않는다는 시험이 §4 에 없다 | edit-surface §9.1(hydrateExitEventEvidence B3), §(다) |
| F7 | P2 | freeze 문서끼리 모순 — proposal 4 · D6 · §3 · §4-7 · tasks 4.1 이 M2 · M7 과 다르다 | proposal.md:16, design D6 · §3 · §4-7, tasks.md 4.1 |
| F8 | P3 | 시험 · spec 픽스처 「BALANCED rung2 · 부분익절 0.5」는 도달 불가능한 상태(0.4375) | ratchet.go:546-566(TakenAfterFill) |
| F9 | P3 | RATCHET 편입 행에도 REAPPLY 버튼이 그려진다(D7) — 늘 거부되는 버튼, 이 change 가 고치려는 냄새와 같다 | design D7 · D1, exit_state.go:213-214 |
| F10 | P3 | 보호선이 현재가 위로 올라가는 경우 경고 문구가 결과(잔량 전량 손절 매도)를 말하지 않고, 관측가는 저장 스냅숏 값 | design D4 마지막 줄, edit-surface (가) 「마지막 관측가」 |
| F11 | P3 | spec 침묵 3 건: floor_only_exit 토글과 REAPPLY 대상, exit-policy 단조 요구의 운영자 예외, 감사 병합 순서 | exit-policy spec:489-508 · :1100-1102, position_policy.go:329-347 |
| F12 | P3 | (관찰) 기본 max 경로에서는 옛 정책 손절이 새 상태에서도 유효 — M2 의 한 주기 지연은 승인 하향일 때만 필요한 비용 | ladder.go:439(EvaluateLadder B25), design D4 · M2 |
| F13 | P3 | 상승 중인 종목에서 apply 가 반복 거절될 수 있다(M3 비교에 high_water) — fail-closed, 알려진 한계로만 기록 | design M3 |

토글 OFF = upstream 위반: **찾지 못함**(REAPPLY 는 운영자 명령 전용, lifecycle version 을 쓰는 생산 경로는 `ApplyPositionPolicy` 뿐 — `rg position_policy_lifecycles` 쓰기 3 곳 전부 position_policy.go:149·154·160 — 이라 M2 가드는 운영자 명령이 없으면 무동작).
타이핑 확인 마찰: **찾지 못함**(하향만 기존 체크박스 + 3 초). 이 리뷰도 새 확인 단계를 제안하지 않는다.

---

### F1 (P1) — version 가드의 「행 없음 = 안 줌」 fail-open

**주장.** 한 번도 정책 명령을 받지 않은 편입 포지션에는 `position_policy_lifecycles` 행이 없다. M7 은 「안 줌(포인터 nil) → 검사 생략」을 허용한다. 엔진 읽기에서 SQL NULL(행 없음)을 nil 로 옮기면 그 포지션의 **첫 REAPPLY** — 운영에서 가장 흔한 경우 — 에 가드가 꺼지고, edit-surface (나) 실험이 보인 「늦은 옛 정책 판정이 정책을 되돌리고 보호선을 70700→70000 으로 내린다」가 승인 없이 재현된다(안전 불변식 6).

**근거(현재 HEAD).**
- 행 없이도 관리 대상: `currentManagedExitLifecycle` 첫 갈래 `NOT EXISTS (SELECT 1 FROM position_policy_lifecycles …)`(apply_hook.go:599-601).
- 행은 운영자 명령 때만 생긴다: lifecycle 표 쓰기는 `ApplyPositionPolicy` 의 INSERT/UPDATE 3 곳뿐(position_policy.go:149 · 154 · 160, rg 전수). 첫 명령은 version 0 → INSERT(B9 갈래, position_policy.go:148-153).
- 판정 tx 도 행 없음을 특별 취급한다: `recordExitJudgementTx` B21(exit_state.go:480) `sql.ErrNoRows → generation 1 · MANAGED` — version 은 읽지 않음. M7 의 비교를 이 SELECT 옆에 두면 「행 없음」의 version 값을 따로 정해야 한다.
- 다른 공급원: `workingSet` B14(exitloop.go:655) `!ok → openState` 로 그 주기에 연 `ExitState` 는 `OpenExitStateResults` 를 거치지 않는다 — M7 의 「OpenExitStateResults 가 version 을 함께 읽음」만으로는 이 경로의 값이 비어 있다.
- design §4-7 은 어떤 픽스처(행 있음/없음)인지 정하지 않는다. tasks 4.1 의 변이 목록에 「NULL→nil」이 없다.

**최소 수리.**
1. M2/M7 에 한 줄: 「lifecycle 행 없음 = version 0. 엔진 읽기는 `coalesce(…,0)` 로 항상 값을 싣고(포인터 non-nil), 판정 tx 의 B21 갈래도 현재 version 을 0 으로 둔다. nil 은 생산 경로에서 나오지 않는다.」 `openState` 경로도 0 을 싣는다.
2. §4-7 에 **행 없는 포지션(version 0 → REAPPLY 뒤 1)** 사례를 필수로, 단언은 정책 identity 불변 + baseline 불변 둘 다.
3. tasks 4.1 변이에 「행 없음을 nil 로 매핑」 · 「openState 경로 version 누락」 추가.

### F2 (P1) — 활성 판정 격리 위의 REAPPLY

**주장.** D1 · spec 거부 목록에 「활성 exit snapshot 격리」가 없다. 격리 중인 포지션에 REAPPLY 를 허용하면 (a) spec 시나리오 「다음 관측 주기에 새 정책 표로 판정」이 거짓이고, (b) 격리가 근거로 삼은 저장 스냅숏을 지워 이후 해제가 판정을 느슨하게 만들며, (c) 재판정 창에서는 손절이 무기한 미평가로 남는다 — M2 가 인정한 「한 주기 지연」을 넘는다(안전 불변식 4).

**근거.**
- 격리는 `(position_id, position_generation=InstanceSeq)` 단위(exit_snapshot.go:77-79 활성 unique index, exitloop.go:688 `ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)`). REAPPLY 는 position_generation 을 안 바꾸므로(D3 「유지」) 격리가 남는다 → `workingSet` B22/B24(exitloop.go:693) `active && !NeedsReJudgement` 이면 판정 거부 목록으로 간다. (a) 성립.
- D3 은 `effective_snapshot_json` 을 NULL 로 둔다. 사람이 격리를 해제한 뒤 다음 판정은 `recordExitJudgementTx` B33-B35 → `SelectRecoverySnapshot(saved=nil, …)` 로 재계산 후보를 그대로 고른다(edit-surface (나) 「saved == nil 이면 재계산 후보를 그대로 고른다」). 모호 복구 격리의 원인(저장 vs 재계산 비교)이 다시 생길 수 없다 → position-exit-policy-management spec 「판정 격리 해제」 의 「해제는 판정을 느슨하게 해서는 안 된다(MUST NOT)」 · 「원인이 남아 있는 해제 → 다시 격리」와 충돌. (b) 성립.
- `NeedsReJudgement`(exit_snapshot.go:782-785: 사유 ambiguous_recovery 이고 selector revision 이 옛것)인 격리는 `judge` B4 · B5(exitloop.go:1026 · 1036)가 **기록 전에** selector 를 도장 찍는다. 그 주기 판정이 M2 version 가드로 거부되면 도장만 남아 `NeedsReJudgement` 가 거짓이 되고, 이후 매 주기 B24 로 거부 — 사람이 해제할 때까지 손절 미평가. 코드 주석(exitloop.go:1028-1032 「refused on every cycle afterwards with its stop unevaluated」, record B8 L1391 주석)이 경고한 바로 그 모양이다. (c) 성립(추정 — 경로는 AST · 소스로 열거, 실행 안 함).
- 콘솔은 이미 행별 격리를 안다(console/position_policy.go:318-320 `quarantines[state.PositionID]`) — 버튼 감추기에 새 읽기가 필요 없다.

**최소 수리.**
1. D1 · ADDED spec 「재적용할 수 없는 포지션」 목록에 「같은 position generation 의 활성 exit snapshot 격리」 추가. 판정은 **쓰기 tx 안**에서(preview 뒤 격리가 생기는 경합 포함). 거부되는 정상 입력: 격리 중인 편입 포지션 전부 — 정상 경로는 기존 격리 해제.
2. D7: 격리 배지가 있는 행에는 REAPPLY 버튼을 그리지 않는다.
3. §4-4 거부 사례에 「활성 격리」 + 「preview 뒤 격리가 생김」 추가.
4. M2 의 「판정 격리 해제는 해당 없음」 문장 옆에 「격리 중 REAPPLY 는 D1 이 거부」를 적어 두 규칙이 서로를 가정하지 않게 한다.

### F3 (P2) — 선택지 1 에서 BALANCED 최종 전량 익절이 사라진다

**주장.** 고점이 +6% 이상인 포지션을 BALANCED 로 REAPPLY 하면 M1 계산이 `active_rung = 3`(마지막 rung)을 준다. 그 뒤 `EvaluateLadder` 는 승격이 없으면 발의하지 않으므로 전량 익절(FinalTakeFull)은 영원히 안 나고, BALANCED 에는 러너 트레일이 없어 보호선은 진입가 +3.5% 에 고정된다. 보호선 하향은 아니지만 운영자가 고른 「균형형」과 실제 동작이 다르고, D7 preview 목록 · spec 어디에도 없다.

**근거.** 정책 표 common_policy.go:33-41(rung3 `6.0 / 3.5 / 1.0`, `FinalTakeFull: true`, `RunnerTrailPct` 없음). `EvaluateLadder` B27(ladder.go:453 `RungPromotedTo == NoRung` → 반환) · B29(L458 전량 익절은 승격 순간에만) · B18(L392 트레일은 `RunnerTrailPct != ""` 일 때만).

**최소 수리.** B3 사용자 질문에 이 경우를 숫자로 함께 묻는다(아래 B3 평가). 선택지 1 을 고르면 D7 preview 에 「최종 전량 익절 단계도 이미 지난 것으로 처리 — 이후 손절선(+3.5%)만 남음」을 보이고 §4 에 사례 하나(BALANCED 대상 · 고점 +6% 이상 → 다음 주기 발의 없음).

### F4 (P2) — 하향 플래그의 선택 경로가 비어 있다

**주장.** D4 는 「요청에 `lower_protection=true` 가 있을 때만」·「preview 에서 고른 값과 apply 값이 다르면 거부」라고 하지만, (1) 콘솔에는 자유 입력이 없고 선택 token 은 GET 때(P_new 를 모를 때) 서명되며, (2) apply 가 받는 것은 capability 와 브라우저 bool `confirm` 뿐이다. 「apply 값」이 존재하지 않으므로 구현자가 `confirm=yes` 를 하향 승인으로 읽을 여지가 있다 — 그러면 하향이 preview capability 에 묶이지 않고 브라우저 값이 결정한다.

**근거.** `Apply` B2(position_policy_command.go:189-192)는 `apply.Confirmed` 를 RELEASE/READOPT 의 위험 확인으로만 쓴다. 콘솔 apply 는 `Confirmed: r.PostFormValue("confirm") == "yes"`(console/position_policy.go:392-394). preview 의 위험 여부는 `payload.Action` 으로 정해진다(L381) — REAPPLY 하향 여부는 action 이 아니라 preview 결과에 달려 있다.

**최소 수리.** design 에 흐름을 못 박는다: REAPPLY preview 가 P_new < 현재 baseline 이면 화면에 **서버 서명 선택 token 두 개**(유지 / 하향)를 보이고, 하향 token 은 별도 Preview 를 거쳐 `lower_protection=true` 가 묶인 capability(notBefore +3 초)를 받는다. `Confirmed` 는 하향 capability 의 확인 게이트일 뿐 플래그를 바꾸지 않는다. §4 에 음성 시험 3 개: 유지 capability + `confirm=yes` → 하향 안 됨; 하향 capability + 확인 없음 → `ErrConfirmationRequired` · capability 미소비; 3 초 전 → `ErrCapabilityTooEarly`.

### F5 (P2) — heartbeat 경로는 SEED 하나로만 막힌다

**주장.** M2 가드는 `recordExitJudgementTx` 에만 들어간다. 옛 정책으로 계산한 flat heartbeat(`RefreshExitObservation`)가 REAPPLY 뒤 도착하면 막는 것은 B12(exit_observation_refresh.go:91 effective NULL)와 B14(L98 status ≠ EVALUATED)뿐이다. 실험은 두 변형 모두 거부를 보였지만 §4 에 이것을 고정하는 시험이 없어, D3 의 SEED/NULL 을 바꾸는 변이(예: effective 를 남김 + status 를 EVALUATED 로)가 §4 전체를 통과할 수 있다. 같은 경로의 A→B(판정)→A 는 `sameExitOperationalLine` 의 `Policy` 비교(L161)가 막는다 — 이것도 시험 없음.

**최소 수리.** §4 에 「REAPPLY 커밋 뒤 옛 정책 heartbeat → 거부, 행 무변경」 하나. tasks 4.1 변이에 「D3 SEED 를 EVALUATED 로」 추가.

### F6 (P2) — `REAPPLIED` 이벤트 행의 읽기 호환 시험 없음

**주장.** edit-surface §9.1 은 증거 20 열 중 하나라도 채우면 `hydrateExitEventEvidence` B3 이 `ErrExitSnapshotCorrupt` 를 내 `ExitEvents`(exit_state.go:891) · 계정 exit 이력(account_views.go:308-330)이 깨진다고 확인했고, §(다)는 `proposed_intent_id` 를 채우면 세 열거 목록이 무장 행으로 오인한다고 했다. design §4 에는 이를 지키는 시험이 없다.

**최소 수리.** §4 에 「REAPPLY 뒤 `ExitEvents` 와 계정 exit 이력 읽기가 성공하고 REAPPLIED 행의 증거 열 · `proposed_intent_id` 가 비어 있다」 하나.

### F7 (P2) — freeze 문서끼리 모순

§6 이 D1–D7 을 덮는다고 적었지만 proposal · tasks 는 §6 의 지배를 받지 않는다. 구현자가 읽는 순서상 아래 문장이 그대로 남으면 잘못 구현된다.
- proposal.md:16(What Changes 4) 「`position_policy_events` 에 REAPPLY 행 … 스키마 v37(action · reason CHECK 확장)」 ↔ M7 「동반 표 `position_policy_reapply_events`, 기존 표 무편집」.
- design D6 첫 줄(CHECK 확장 · 표 재작성) ↔ M7. edit-surface (바)가 이미 「관례와 다름」으로 판정.
- design §3 「판정 공백 없음」 ↔ M2 「그 창의 손절 판정은 한 주기 미뤄진다」.
- design §4-7 「옛 정책 **identity** 로 만든 판정 거부」 · tasks 4.1 「정책 identity 판정 가드 제거」 ↔ M2 「identity 대신 lifecycle **version**」(identity 가드는 A→B→A 를 못 막는다 — edit-surface (나) 3).
- 최소 수리: 네 곳 문장을 M2 · M7 로 맞춘다(새 결정 없음).

### F8 (P3) — 도달 불가능한 픽스처 값

`taken_ratio_total` 은 **초기 수량 대비** 누적이고(`TakenAfterFill`, ratchet.go:559-565: `taken + sold×(1−taken)/before`), rung 비율은 **현재 잔량** 대비다. BALANCED rung1 · rung2 부분익절만으로는 0.25 + 0.75×0.25 = **0.4375** 이지 0.5 가 아니다. design §4-1 · ADDED spec 시나리오 「부분익절 0.5」는 합성값이라 LADDER 판정엔 무해(EvaluateLadder B10 은 [0,1] 만 검사)하지만, 감사 · preview 의 「부분익절 비율」 표시와 B3 선택지 2 논의에서 틀린 직관을 굳힌다. 수리: 0.4375 로 바꾸거나 「합성 값」이라 적는다.

### F9 (P3) — RATCHET 행의 늘 실패하는 버튼

D7 은 「외부 편입 MANAGED 행: 등록 정책 중 현재 effective 가 아닌 것마다 REAPPLY 버튼」이고 D1 은 RATCHET 을 거부한다. RATCHET 편입 행의 effective 는 `RATCHET`(exit_state.go:213-214 → `LegacyRatchetPolicyIdentity`)이라 세 버튼이 모두 그려지고 모두 거부된다 — 이 change 가 엔진 진입 행에서 없애려는 「효과 없는 버튼」과 같은 모양. 수리: `EffectivePolicyID == RATCHET` 행에는 버튼 대신 「해제 후 재편입」 안내만(M5 의 floor-only 처리와 같은 자리). §4-11 에 단언 하나.

### F10 (P3) — 「현재가 위 보호선」 경고 문구

D4 는 보수 방향이라 막지 않고 경고만 한다(동의 — 새 확인 단계를 제안하지 않음). 다만 결과는 「손절 판정이 날 수 있음」이 아니라 **다음 관측 주기에 잔량 전량 손절 매도 발의**다(EvaluateLadder B25 L439 → `ActionLadderStop` ratio 1). 관측가는 저장 스냅숏 값이라 직전 REAPPLY 뒤엔 「관측가 없음」이다. 수리: 문구를 결과 그대로(전량 · 시장 매도 · 다음 주기)로, 관측가가 없으면 「현재가와 비교 못 함」을 명시.

### F11 (P3) — spec 침묵 3 건

1. **floor_only_exit 토글**: exit-policy spec:1102 는 READOPT 가 토글을 따르지 않음을 SHALL NOT 으로 적었다. REAPPLY 대상 HYBRID_50 이 토글을 켠 엔진에서 사본이 아니라 원본(부분익절 있음)으로 해소된다는 사실(design D3 `CommonLadderForPosition(id, adopted=true)`)을 같은 꼴로 ADDED spec 에 한 문장.
2. **단조 요구의 운영자 예외**: exit-policy spec:489-508 은 READOPT 만 「이 요구 밖」으로 적었다. 승인된 REAPPLY 하향도 같은 예외임을 적지 않으면 a100 D9 의 「baseline 단조 상속」(M6) 같은 후속 change 가 spec 을 근거로 하향을 결함으로 판정한다. M6 의 issues.md 기록과 별도로 spec 문장 하나.
3. **감사 병합 순서**: 동반 표와 기존 표의 `id` 는 서로 다른 AUTOINCREMENT 라 비교할 수 없다. `PositionPolicyAudit`(position_policy.go:329-347, 생산 호출자 0)이 합칠 때의 정렬 키(created_at → 표 → id)를 design 에 한 줄.

### F12 (P3, 관찰) — M2 지연은 승인 하향에서만 필요한 비용

기본 max 경로에서는 새 baseline ≥ 옛 baseline 이므로, 옛 상태에서 손절 breach(관측가 < 옛 baseline, EvaluateLadder B25)인 판정은 새 상태에서도 breach 다. 그 경우 M2 거부는 같은 결론의 손절을 한 주기 늦출 뿐이다. 새 기제를 제안하지 않는다 — Manager 가 완료 보고의 남은 위험에 「기본(비하향) REAPPLY 에서도 손절이 한 주기 미뤄질 수 있음」을 그대로 적을 것.

### F13 (P3) — 상승장 반복 거절

M3 비교 집합에 `high_water` 가 있어, 새 고점이 주기마다 갱신되는 동안에는 사람이 preview 를 읽는 사이 apply 가 거절될 수 있다(하향은 3 초 대기까지). fail-closed 라 안전 문제는 아님 — 운영 안내 문구(「고점이 바뀌어 다시 preview 필요」)만 확인.

---

### 확인한 전제(문제 없음)

- M1: 승인 하향 baseline(= P_new)도 `checkLadderPolicyStillFits` B5 를 통과한다 — P_new 는 새 rung lock 을 후보로 포함한 합성값(EvaluateLadder B16 L386-414)이라 lock ≤ P_new.
- 선택지 1 의 `taken_ratio_total` 보존은 판정을 깨지 않는다 — EvaluateLadder 의 taken 검사는 [0,1] 범위뿐(B10 L345), rung 과의 정합 검사 없음.
- 늦은 판정 · 해소 경로 중 pending 을 전제로 하는 것(`ResolveExitProposal` → `rollBackRungTx`, apply_hook.go:880-900)은 D1 의 pending 거부로 REAPPLY 와 겹치지 않는다.
- 성과 분석(`lane_performance.go:180` `p.adoption_id IS NULL`)과 `trade_outcome_refusal` generation 규칙은 편입 포지션 REAPPLY 와 충돌하지 않는다(generation 유지).

### B3 평가

**선택지 1 — high-water 로 이미 지난 rung 을 도달 처리(설계안).**
- 기존 의미와 맞는다: `EvaluateLadder` 는 한 관측이 여러 rung 을 뛰어넘으면 가장 높은 rung 만 승격 · 발의하고 중간 rung 은 팔지 않는다(B13-B15 L374-382, B28-B31). 선택지 1 은 「REAPPLY 를 고점 한 번의 관측으로 보되 발의는 버림」과 같아, 새 상태 열 · `EvaluateLadder` 내부 변경 · 복구 다이제스트 변경이 없다(M1 재사용).
- 비용 3 개(사용자에게 숫자로 같이 물을 것):
  1. **BALANCED 최종 전량 익절 소실**(F3) — 고점 ≥ +6% 면 전량 익절 없이 +3.5% 고정 보호선만 남는다.
  2. **이중 매도 · 초과 매도** — 옛 정책이 더 낮은 트리거에서 판 뒤 새 정책의 미도달 rung 이 잔량 × 비율을 또 판다. 예: BALANCED rung1+2(누적 0.4375) → HYBRID_50(고점 +4.2%, rung1 도달) → +4.8% 에서 잔량의 1/3 → 누적 0.625. 두 정책 어느 쪽 단독(BALANCED 0.4375 · HYBRID_50 0.5)보다 많다. 노출을 줄이는 방향이라 안전 불변식 위반은 아니나 사용자 기대와 다르다.
  3. 고점 기준 lock 이 현재가 위로 올라 즉시 전량 손절(F10) — 선택지 2 도 고점이 지난 rung 의 lock 은 올리므로 공통.
- 사용자가 앱에서 직접 판 수량은 `taken` 에 안 잡히지만(아래) 선택지 1 은 `taken` 을 쓰지 않아 영향 없음.

**선택지 2 — 판 비율(`taken_ratio_total`)만큼 앞 rung 을 건너뜀(새 열).**
- 필요한 것: exit_states 새 열(「매도만 생략 · lock 은 안 올림」 rung 표지) → v37 에 exit_states 변경 추가, `scanExitStateResult` 의 SEED/EVALUATED 튜플 검사(exit_snapshot.go:675-689), `exitStateSelect` 7 사용처(edit-surface §9.2), 스냅숏 · 복구 다이제스트(snapshot.go:274 — 새 열이 다이제스트 밖이면 재기동 복구가 건너뛴 rung 을 다시 발의할 수 있다, 추정), `EvaluateLadder` B28-B32 내부 변경(High-risk FLM · 변이 · 다중 리뷰, `TestTheLadderIsMonotoneToo` 등 property 재검증).
- 의미가 정의되지 않았다: `taken` 은 초기 수량 대비(ratchet.go:559-565), rung 비율은 잔량 대비라 「판 비율만큼」을 rung 수로 바꾸려면 누적식 1 − Π(1 − rᵢ) 과 정수 주 반올림 허용 오차라는 **새 산식**이 필요하다(코드에 없음).
- 근거 자체가 불완전하다: `ApplyExitFill` 은 로컬 intent 가 없는 체결을 건너뛴다(apply_hook.go:976-979 「An external order … neither has an exit state to move」) — 편입 포지션에서 흔한 **사용자의 앱 직접 매도**는 `taken` 에 안 들어가므로 선택지 2 도 그 경우의 재매도를 막지 못한다.

**판정.** 선택지 1 이 맞다(코드의 기존 gap 의미와 일치, 새 상태 · 새 산식 없음, 선택지 2 의 이득은 엔진이 판 몫에만 성립). 단 사용자 확인 질문에 위 비용 1 · 2 를 숫자 예와 함께 넣고, F3 · F10 의 preview 문구를 freeze 조건으로 둔다. 사용자가 비용 1 을 받아들이지 않으면 대안은 새 열이 아니라 「고점 ≥ 최종 rung 트리거인 포지션의 FinalTakeFull 정책 REAPPLY 거부」(D1 거부 한 줄)이며, 그것은 Manager · 사용자 결정 사항이다.

### 리뷰 범위 밖 · 확인 못 함

- 시험 · 실험 실행 없음. F2 (c)의 「도장 뒤 거부 → 영구 미평가」는 소스 · AST 경로 열거로만 확인(추정).
- a100 문서와의 충돌(M6)은 재검토하지 않음.
- 콘솔 화면 실측 없음(UI 는 구현 전).
