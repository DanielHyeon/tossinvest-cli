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

## proposal-freeze 적대 리뷰 r2 (최종 회차)

- 리뷰어: 별도 컨텍스트 적대 리뷰(설계 · r1 작성자 아님), 2026-12-03.
- 대상: worktree `/home/daniel/tossos-work/a217`, HEAD `a1d59e1a0`(리뷰 도중 `891f3fc38` 에서 전진 — Manager 요청으로 design §9 A1 · B2 와 spec 두 곳 변경을 범위에 포함; Go 소스 = base `dace86eac`). proposal · design(§6 M1–M7 · §7 r1 처분 · §8 B3 · §9 A1/B2) · specs 2 · tasks · r1 · `analysis/evidence.md` · `analysis/edit-surface.md`.
- 방법: 인용 코드를 현재 HEAD 에서 직접 읽음. 분기 주장은 기존 AST 산출물(`analysis/ast-evidence/branch-lines.txt`, 표기 `함수 Bn`)로 인용 — 이번 회차에 새 AST 추출은 하지 않음(not-applicable: 인용한 분기가 전부 기존 산출물에 있음). `openspec validate a217-… --strict` → valid. 시험 · 실험 · 전체 게이트 미실행, CodeGraph 질의 없음(rg 로 호출자 전수).
- 판정: **수정 후 freeze** — P0 · P1 없음, P2 3 건(전부 문장 · 시험 추가로 닫힘, 새 기제 · 새 확인 단계 없음), P3 6 건(§9 관련 G8 · G9 포함). 이 회차가 마지막이므로 아래 수리를 반영하면 재리뷰 없이 freeze 가능.

### 요약 표

| # | 심각도 | 주장 | 근거 | 최소 수리 |
|---|---|---|---|---|
| G1 | P2 | F1 이 문서상 닫히지 않았다 — `openState` 경로에는 version 원천이 없어 M7 의 「포인터 nil → 검사 생략」으로 떨어진다. 그 주기에 REAPPLY 가 끼면 r1 실험의 정책 복귀 · 보호선 하향(70700→70000)이 승인 없이 재현 | workingSet B14(exitloop.go:655) `!ok → openState` → B17 뒤 `state = opened`(L672); openState B8-B10(L830-835) 이 `OpenExitState` 반환값을 그대로 돌려줌; `OpenExitState` 끝 exit_state.go:200-202 `j.ExitState(ctx,id)` → apply_hook.go:617-619 `exitStateSelect`(version 열 없음); `OpenAdoptedExitState` 도 같은 함수(adoption.go:284); edit-surface §9.2 「workingSet · … 무편집: 필드만 따라간다」 | `ExitState` 의 version 필드는 포인터가 아닌 `int64`(행 없음 · 미적재 = 0)로, `record` 는 늘 그 값을 포인터로 싣는다 — nil 은 journal 시험의 직접 리터럴에서만. §4-7 에 「openState 로 연 첫 주기 판정 사이에 REAPPLY → 거부, 정책 · baseline 불변」, tasks 4.1 에 「openState 경로 version 누락」 변이 |
| G2 | P2 | F2 의 「preview 뒤 격리가 생기는」 경합을 지키는 시험이 없다 — tx 안 판정을 preview 단계로 옮기는 변이가 §4 전체를 통과 | design §7 F2 는 「쓰기 tx 안」이라 적었지만 §4-4 는 「거부 각각(D1 목록)」뿐(격리는 preview 시점에 이미 있음), tasks 4.1 은 「격리 거부 제거」만; M3 비교 집합(§6 M3)에 격리 없음 → tx 안 검사가 유일한 방어 | §4-4 에 「preview 성공 → `QuarantineExitSnapshot` → apply → 거부 · 무기록 · 격리 그대로」, tasks 4.1 에 「격리 판정을 tx 밖으로」 변이. 읽기는 기존 `activeExitSnapshotQuarantineTx`(exit_snapshot.go:826~) 재사용 |
| G3 | P2 | F4 가 설계 문장만 닫혔다 — r1 이 요구한 음성 시험 3 개가 §4 에 없어, 하향을 브라우저 `confirm` 에서 읽는 구현이 §4-1 · §4-2 를 통과 | `Apply` B2(position_policy_command.go:188-193)는 `Confirmed` 를 RELEASE/READOPT 에만 씀; 콘솔 apply 는 `confirm` bool 만 보냄(console/position_policy.go:392-394); §4-1(유지 · 확인 없음) · §4-2(하향 · 확인 있음) 둘 다 「confirm=yes 면 하향」 구현에서 초록 | §4 에 (a) 유지 capability + `confirm=yes` → baseline 유지 · 감사 승인 false, (b) 하향 capability + 확인 없음 → `ErrConfirmationRequired` · capability 미소비, (c) 하향 capability 3 초 전 → `ErrCapabilityTooEarly` |
| G4 | P3 | §8 거부 규칙의 경계(`>=`)는 ladder 와 맞지만 시험이 경계를 못 박지 않는다(+5.9 · +7 만) | `EvaluateLadder` B15(ladder.go:379 `returnPct.Cmp(target) >= 0`, `percentOf` 정확 유리수 L357) — 정확히 +6.0% 면 최종 rung 도달; B29(L458) 전량 익절은 승격 순간에만 → 정확히 +6.0% 를 허용하면 F3 소실이 그대로 남음 | 거부를 별도 비교식이 아니라 M1 결과로 정의: `NextState.ActivatedRung == len(Rungs)-1 && FinalTakeFull`(정책은 `CommonLadderForPosition(대상, adopted=true)`). §4-14 에 고점 10600(정확히 +6.0%) 거부 추가. 콘솔 버튼 감추기도 같은 함수 |
| G5 | P3 | §6–§8 뒤 문서 표류 — 구현자가 빠뜨릴 수 있음 | design D2 「`position_policy_events` REAPPLY 행」(M7 은 동반 표) · D5 「정책 identity 갈래」(M2 는 version); §4 목록은 11 에서 끝나고 12–14 는 §7 · §8 에만, tasks 3.1 은 「§4 의 1~11」; §4-10 「새 action 허용」(동반 표라 기존 CHECK 무변경이 맞음); tasks 4.1 에 §8 의 「FinalTakeFull 거부 제거」 · r1 F5 의 「SEED→EVALUATED」 변이 없음 | 문장만 고침(새 결정 없음) |
| G6 | P3 | 격리 거부의 「같은 generation」이 어느 세대인지 안 정해짐 | 격리 유일 키는 `(position_id, position_generation = positions.instance_seq)`(exit_snapshot.go:77-79, workingSet L688); lifecycle `adoption_generation` 은 READOPT 가 올리는 다른 계수(previewPositionPolicy L262) — 이것으로 찾으면 격리를 놓침 | spec · D1 에 「position generation(instance_seq)」로 명시 |
| G7 | P3 | 손상됐지만 아직 격리 전인 exit 행 위의 REAPPLY 는 SEED · NULL 로 덮어 손상 증거를 지운다 | workingSet B18(L674) 은 주기 시작 읽기의 `Corruption` 으로만 격리; REAPPLY 의 행 읽기가 `scanExitStateResult` 의 Corruption 을 보지 않으면 덮어씀(추정 — 구현 전). 보호 측면은 무해(어차피 격리될 행) | M3 의 tx 안 exit 행 읽기가 Corruption 이 있으면 거부 — 한 줄 |
| G8 | P3 | §9 가 proposal · design 앞 절과 모순 — 구현자가 사본을 계속 거부할 수 있음 | proposal 「하지 않는 것」 「a208 편입 보호선 사본을 선택지에 넣는 것」 · What Changes 1 「등록 공통 정책 3 개」 · 6 「사본 아님」; design D1 · M5 · §7 F9 「floor-only 사본 행에는 버튼을 그리지 않는다」 · F11(a) | 문장만 고침 — proposal · D1 · M5 · §7 F9 를 §9 로 맞춤 |
| G9 | P3 | §9 의 spec 정합 두 곳이 비어 있다: (a) exit-policy 「편입 전용 정책은 편입 기록에 고정된다」(openspec/specs/exit-policy/spec.md:1100-1102) 와 REAPPLY 의 관계, (b) 사본 행 대상 판정식 | (a) REAPPLY 는 `position_adoptions.exit_policy_id` 를 안 바꾸고(편입 기록은 개시 · 다이제스트에만 쓰임 — adoption.go:286-287 · :462, 대조하는 코드 0, rg) exit_states 만 바꾼다 → 두 값이 갈라지는 것이 정상이 됨. (b) §9 「해소된 rung 의 PartialRatio 로」 — 표 전체인지 한 rung 인지, `FinalTakeFull` 을 어떻게 볼지 미정(a208 주석이 BALANCED 를 사본 불가로 본 근거가 FinalTakeFull — a208_adopted_floor_only.go:29) | (a) ADDED spec 에 「REAPPLY 는 편입 기록을 바꾸지 않으며 현재 정책의 정본은 exit state 다 — 「고정」 요구는 토글 변경에 대한 것이고 운영자 REAPPLY 는 READOPT 와 같은 명시 예외」 한 문장. (b) 판정식 = 「`CommonLadderForPosition(대상, true)` 의 모든 rung 에 `isPositive(PartialRatio)` 가 없음 **그리고** `FinalTakeFull` 거짓」(현재 등록부에선 RUNNER 만 통과 — 결과 동일, 미래 정책에 대한 정의만 고정) |

토글 OFF = upstream 위반: **찾지 못함**(REAPPLY · M2 가드 모두 운영자 명령이 없으면 무동작 — lifecycle 쓰기는 `ApplyPositionPolicy` 3 곳뿐, position_policy.go:149·154·160).
새 확인 마찰: **찾지 못함 · 제안하지 않음**(G3 는 기존 체크박스 · 3 초의 시험만 요구).

---

### 질문별 판정

**(1) r1 처분이 실제로 닫았나**

- **F1 — 부분적으로만.** 「행 없음 = version 0」 정의(§7 F1)와 `recordExitJudgementTx` B21(exit_state.go:480 `ErrNoRows`) 쪽은 충분하다: lifecycle `version` 은 `CHECK (version >= 1)`(position_policy.go:28)이라 0 은 행 없음과만 겹치고, 첫 명령은 B9(L153) INSERT 로 1 을 만든다 → 행 없는 포지션의 첫 REAPPLY 뒤 늦은 판정(0)은 1 과 달라 거부된다. 그러나 §7 F1 의 「openState 로 시작한 판정 포함 nil 안 나옴」은 **기제가 없다**(G1). `openState` 경로의 `ExitState` 는 `j.ExitState` 가 `exitStateSelect` 로 읽은 값이고, edit-surface §9.2 는 그 경로를 무편집으로 둔다. 필드를 포인터로 두면 nil → 검사 생략. 창은 「exit 행을 연 직후 첫 판정이 기록되기 전」(가격 조회 · Retrier 대기 포함)뿐이라 좁지만, 결과는 r1 실험과 같은 승인 없는 하향이다(saved 가 둘 다 SEED · NULL 이라 `SelectRecoverySnapshot` 이 늦은 재계산을 그대로 고름 — recordExitJudgementTx B33-B35, edit-surface (나)). G1 수리 뒤 0 은 fail-closed 다: 그 위치에 version ≥ 1 행이 있으면 한 번 거부되고 다음 주기는 `OpenExitStateResults` 경로로 실제 값을 읽는다(openState 는 포지션당 한 번).
- **F2 — 설계 · spec 은 닫힘, 시험은 아님(G2).** in-tx 검사로 (a)(b)(c) 셋이 다 닫힌다: 격리가 있으면 REAPPLY 거부(c 의 도장 경로 포함 — 도장은 격리를 비활성으로 만들지 않으므로 REAPPLY tx 가 여전히 봄, judge B4-B5 · exitloop.go:1026-1040). 커밋 뒤에 늦은 판정이 B36-B38 로 격리를 새로 쓰는 경로는 M2 가드가 「B24 옆」(B33 앞)이라 먼저 거부한다. 남은 것은 tx 안 위치를 못 박는 시험뿐.
  - 관찰: F2(c)의 「도장 뒤 version 거부 → 영구 미평가」는 OVERRIDE · INHERIT 에도 같은 모양이다(둘 다 version 을 올리고 격리 검사가 없음). a217 뒤 이 둘을 내는 생산 경로는 콘솔 버튼뿐이고(rg — 명령 발행자는 `cmd/tossctl/position_policy_commander.go` 하나) 버튼을 그리지 않으므로 지금은 닿지 않는다. **OVERRIDE · INHERIT 를 다시 노출하는 후속 change 는 같은 격리 거부를 붙여야 한다** — `issues.md` 한 줄 권고(새 가드 아님).
- **F4 — 흐름은 닫힘, 시험은 아님(G3).** 두 capability 발급 · `grant.request` 결속(Apply 는 `grant.request` 만 씀, L207)이면 구조적으로 브라우저가 하향을 정할 수 없다. 다만 그 구조를 깨는 구현(Apply 에서 `Confirmed` 로 하향 결정)을 잡을 음성 시험이 §4 에 없다.
- F3 · F5–F13: 처분대로 반영됨(F5 · F6 은 §7 의 12 · 13 — G5 의 목록 표류만 남음).

**(2) §6–§8 이 만든 새 문제**

- **version 가드가 정상 판정을 영원히 막을 수 있나 → 아니오(확인함).** version 을 올리는 쓰기는 `ApplyPositionPolicy` 하나(OVERRIDE · INHERIT · RELEASE · READOPT · REAPPLY, rg 전수), 명령당 한 번이다. 엔진은 매 주기 `OpenExitStateResults` 로 다시 읽는다(workingSet B1-B3). READOPT 는 `adoption_generation+1` · `version=1`(previewPositionPolicy L262-263)이라 (generation, version) 쌍이 겹치지 않고 기존 generation 검사(B20 · B24)가 먼저 막는다. 영구 거부가 되려면 엔진 읽기와 판정 tx 의 version 이 서로 다른 행을 봐야 하는데, 판정 tx 는 최신 generation 행(exit_state.go:477-479)을 읽고 `currentManagedExitLifecycle`(apply_hook.go:599-609)이 작업 집합을 「최신 · MANAGED · 같은 generation」 행으로 거르므로 관리 중 행에서는 같다. 구현 문장에 「엔진 읽기도 최신 generation 행의 version(없으면 0)」을 적어 두면 미래의 어긋남을 막는다(G1 수리에 포함 권고).
- **동반 표 v37**: 기존 표 무편집 · FK(lifecycles) · 같은 tx 라 문제 없음. REAPPLY 갈래는 기존 `position_policy_events` INSERT(L184-188, action CHECK 4 값)를 **타지 않아야** 한다 — 타면 CHECK 위반으로 전체 롤백(fail-closed 이지만 REAPPLY 가 영영 안 됨). D2 문장이 아직 그 표를 가리킨다(G5).
- **FinalTakeFull 거부 규칙**: 의미는 ladder 와 맞다(G4 근거). high_water 가 정확히 트리거면 `EvaluateLadder` 가 최종 rung 을 「도달」로 셈 → M1 이 active_rung = 최종을 주고 전량 익절은 다시 안 남 → 거부가 맞다. 위험은 구현이 별도 비교식(`>` · 부동소수 · 반올림 %)을 쓰는 것뿐 → M1 결과로 정의하면 구조적으로 같아진다.

**(3) 승인 없는 보호 하락 · 한 주기를 넘는 손절 생략의 남은 경로**

| 경로 | 판정 |
|---|---|
| 기본 max · 승인 하향의 다음 주기 정합 | 닫힘 — `checkLadderPolicyStillFits` B5(exitloop.go:1305): 새 rung lock ≤ P_new ≤ baseline(r1 확인 전제). 다음 판정은 행 baseline 을 `ComputeProtectedStop` 의 previous 로 받으므로(candidate.go:86-88) 내려가지 않음 |
| preview → apply 사이 판정 · 발의 · 고점 변화 | 닫힘 — M3 tx 안 비교(pending 포함) + lifecycle CAS |
| 늦은 옛 정책 판정(A→B, A→B→A) | 닫힘 — M2 version, **단 openState 경로는 G1 수리 전까지 열림** |
| 늦은 heartbeat(`RefreshExitObservation`) | 닫힘 — 커밋 직후는 B12 · B14(SEED · effective NULL), 그 뒤엔 `sameExitOperationalLine`(exit_observation_refresh.go:161-170)이 정책 · baseline · rung · 고점이 모두 같을 때만 씀 → 운영 의미를 못 바꿈. §7 의 시험 12 가 고정 |
| 격리 위 REAPPLY · 격리 해제 뒤 느슨한 판정 | 닫힘(설계) — G2 시험 필요 |
| M2 거부 → 다음 주기 | 한 주기(경보 · 래치 없음, edit-surface §9.2). `clearTheSymbol` 선취소는 §6 M7 남은 위험 그대로 |
| 손상 · 식별 실패 격리로 인한 무기한 미평가 | REAPPLY 가 쓰는 행이 SEED + 13 NULL(M1)이고 identity 가 `seedPolicyIdentity(LADDER,id,true)` 면 `scanExitStateResult` · `managedPolicyIdentity` 를 통과해야 한다 — §4-8 엔진 주기 시험이 실제 배선으로 「격리 없이 새 표로 판정」을 단언할 것(이미 §4-8 범위, 단언 문구만 명시 권고) |

### 확인한 전제(문제 없음)

- lifecycle `version` 은 행이 있으면 ≥ 1(CHECK, position_policy.go:28) — 「0 = 행 없음」과 충돌 없음.
- REAPPLY 를 행 없는 포지션에 내면 B9 INSERT 의 `adoption_generation` 은 기본 1(scanPositionPolicyScope 기본값)이고 `currentManagedExitLifecycle` 의 `coalesce(e.lifecycle_generation,1)` 과 같아 작업 집합에서 빠지지 않음.
- 생산 판정 기록자는 `ExitObserver.record`(exitloop.go:1450) 하나(rg `RecordExitJudgement`), 다른 호출자가 nil 로 가드를 우회할 길 없음 — G1 의 openState 공급원만 예외.
- `Apply` 의 commit 뒤 `result != grant.after`(L211)는 REAPPLY 에서도 성립 — `ApplyPositionPolicy` 는 tx 안 preview 의 `after` 를 돌려줌(L139-141, L200).
- lifecycle `observed_at` 은 생산 읽기가 없다(rg) — 첫 명령이 REAPPLY 여도 다른 판정에 영향 없음.

### 리뷰 범위 밖 · 확인 못 함

- 시험 · 실험 실행 없음. G1 의 경로는 AST · 소스 열거(추정 아님: 공급 함수의 SELECT 원문 확인), 결과(하향)는 r1 의 실험 원문을 근거로 함 — openState 경로 자체로 재현하지는 않음.
- 콘솔 실측 없음(구현 전). a100 충돌(M6) 재검토 안 함.

### §9(A1 · B2) 추가 검토 — Manager 요청(리뷰 도중 a1d59e1a0)

- **사본 ↔ HYBRID_50 같은 rung 표 — 맞음(확인함, 코드).** `adoptedFloorOnlyLadder`(internal/exitpolicy/a208_adopted_floor_only.go:61-81)는 표를 따로 적지 않고 `CommonPolicyByID(HYBRID_50)` 의 복사본에서 rung 마다 `PartialRatio = "0"` 만 바꾼다 — 트리거 · lock · `RunnerTrailPct` 가 같고, 원본 표가 바뀌면 고정 digest 검사(L77)가 판정을 멈춘다. 편입 HYBRID_50 은 `CommonLadderForPosition` 에 편입 변형이 없어(common_policy.go:111-130 — 편입 갈래는 RUNNER 뿐) 등록 표 그대로다. 따라서 HYBRID_50 → 사본 REAPPLY 의 M1 결과(rung · P_new)는 현재 행과 같고 **하향이 생길 수 없다**(§9 시험 15 의 단언과 일치). identity 는 `seedPolicyIdentity(LADDER, 사본, true)` → `LegacyLadderPolicyIdentity` 의 사본 갈래(identity.go:70-72) → `adoptedFloorOnlyIdentity(true)` 로 `adoptedFloorOnlyLadder` 와 같은 값이라 `EvaluateLadder` B2 · B4 · B5 를 통과한다. 엔진 진입 행은 `adoptedFloorOnlyIdentity(false)` 가 오류(L50-53) — §9 시험 17. 사본으로 열린 행은 a208 이후 운영에서 이미 판정되는 모양이라 `ladderFor` · `managedPolicyIdentity` 경로는 새로 생기지 않는다.
- **사본으로 바꾼 뒤 이미 잡힌 pending · arm 된 부분익절이 남을 수 있나 — 정상 경로에선 아니오, G1 경로에선 예.**
  - 커밋 시점: D1 이 pending(미체결 exit · CLOSING) 행을 거부하고 M3 가 tx 안에서 pending 3 열을 다시 비교한다 → 커밋되는 행에 arm 된 발의는 없다. park · 종결 증거 대기(`noteHeldProposal`)도 pending 행이라 같은 거부.
  - 커밋 뒤: arm 은 판정 기록과 같은 tx(`ExitJudgement.Proposal` 주석, exit_state.go:290-293)라, 옛 HYBRID_50 표로 계산한 부분익절 판정은 M2 version 가드에 함께 거부된다. effective 스냅숏을 NULL 로 두므로(D3) 재기동 복구가 옛 발의를 다시 무장할 원천도 없다(`SelectRecoverySnapshot` saved=nil).
  - **예외 = G1**: `openState` 로 연 첫 주기 판정은 version 이 nil 이면 가드를 건너뛰어, 그 사이 사본으로 REAPPLY 된 행에 옛 HYBRID_50 부분익절을 arm 할 수 있다 → exit-policy spec 「그 포지션에는 부분익절 발의가 생겨서는 안 된다(SHALL NOT)」(spec.md:1062 요구) 위반. G1 수리가 이 경로도 닫는다 — §4-7 의 openState 사례에 「사본 REAPPLY + 옛 부분익절 판정 → 거부, pending 무」 단언을 같이 둘 것.
  - 이미 브로커에 나가 있다가 pending 이 정리된 뒤 늦게 오는 체결은 `ApplyExitFill` 이 taken · 수량만 옮긴다(새 발의 아님, 노출 감소) — 기존 동작.
- **exit-policy spec:1062 · 1102 정합.**
  - 1062(「편입 전용 보호선 정책」 — 사본 보호선이 공통보다 느슨하지 않음 · 부분익절 발의 없음): 사본 행 → 부분익절 대상 거부(§9)로 유지된다. 사본 행 → RUNNER 편입판은 부분 0 · FinalTakeFull 없음이라 「부분익절 발의 없음」은 지키지만 **표는 HYBRID_50 이 아니므로** 「사본의 보호선은 공통 정책보다 느슨해서는 안 된다」의 대상이 아니게 된다 — 그 행은 더 이상 사본이 아니고 운영자가 고른 RUNNER 다. 보호선은 max · 승인 하향 규칙(D4)이 지킨다. 문제 없음.
  - 1100-1102(「편입 전용 정책은 편입 기록에 고정된다」 · READOPT 는 토글을 따르지 않음): §9 · ADDED spec 이 「토글은 읽지 않는다」를 적어 READOPT 문장과 같은 꼴이다. 다만 「편입 기록의 정책 ID 로 영속」과 REAPPLY 뒤 갈라지는 exit_states 의 관계는 비어 있다 → G9(a).
  - 1092-1098(「이미 편입된 포지션의 판정은 바뀌지 않는다」 — 기존 ID 해소 불변): REAPPLY 는 해소 함수를 바꾸지 않고 행의 ID 를 바꾼다 — 충돌 없음.
- **`Request.Validate` 를 REAPPLY 에 한해 사본 허용**: 현재 B4(model.go:163-169)는 PolicyID 를 OVERRIDE 에만, `CommonPolicyByID` 로만 받는다 — REAPPLY 갈래를 새로 두고 OVERRIDE 갈래는 그대로 두면 「OVERRIDE 는 그대로 3 개」가 지켜진다. 변이 목록에 「OVERRIDE 가 사본 ID 를 받음」 하나를 더하면 경계가 못 박힌다(P3, G5 에 묶음).
- **관찰(결함 아님, 사용자 확인용)**: 편입 HYBRID_50 행을 사본으로 바꾸면 사본 행 규칙 때문에 HYBRID_50 · BALANCED 로는 다시 못 돌아간다(RUNNER 또는 RELEASE → READOPT 만). 콘솔의 「재적용 불가 — 사유」 한 줄이 이 일방향을 말해야 운영자가 놀라지 않는다.
- **B2(손절선만 올리기)**: 범위 밖 · issues.md 후보로 둔 것에 이견 없음.

## Pre-Edit Gate (task 2.1 — 구현자 Opus, 2026-12-03, HEAD `e60610e39`)

```text
- change id / task id: a217-reapply-policy-to-open-positions / 2.1 → 3.x
- 편집할 기존 함수(본문) — 번들은 analysis/function-logic/(편집 전 판):
  journal  Journal.ApplyPositionPolicy(position_policy.go — lifecycle 쓰기 · hook 뒤 REAPPLY 조기 반환 한 갈래,
           나머지 갈래 무편집), previewPositionPolicy(B3 미체결/CLOSING 거부에 REAPPLY 포함 + REAPPLY case),
           Journal.PreviewPositionPolicy(REAPPLY 면 exit 행을 읽어 Preview.Reapply 를 붙임 — 새 번들),
           Journal.recordExitJudgementTx(lifecycle SELECT 에 version, B24 옆 version 비교 한 갈래 — M2),
           Journal.OpenExitStateResults(version 열을 더한 SELECT · scan 감싸개 — M7),
           Journal.ExitState(openState 경로의 version 원천 — G1, 새 번들),
           Journal.PositionPolicyAudit(동반 표 합쳐 읽기 — M7), 시험 TestSchemaTablesAndColumns(표 목록)
  positionpolicy  Request.Validate(REAPPLY action/reason · 대상 = 등록 3 + 편입 보호선 사본 · Reapply 필드는 REAPPLY 만 — §9),
           State.EffectiveLabel(「저장된 정책 없음」), 시험 TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance
  engine   PositionPolicyCommandService.Apply(하향 REAPPLY 확인 필수 — F4 · G3), .issueCapability(하향 REAPPLY 3 초 +
           preview 의 exit 진행 기대값을 요청에 결속 — M3), ExitObserver.record(판정에 lifecycle version 을 늘 실음 — M2 · G1)
  console  Console.handlePositionManagement(행 action 을 새 함수 호출로 — OVERRIDE · INHERIT 버튼 제거, REAPPLY · 사유 줄 ·
           엔진 진입 문구), reasonForPolicyAction(REAPPLY reason), Console.handlePositionPolicyPreview(하향이면 두 번째
           Preview 로 「낮춰 적용」 capability 를 따로 받음 — F4), 시험 3 개(edit-surface (사) 표)
- 편집 안 함(번들 3.3 에서 삭제): scanExitStateResult(scan 감싸개로 피함), PositionPolicyCommandService.prepare(REAPPLY 는
  시세 읽기 없음), policyAction · policyTokenPayload.request(하향 플래그는 token 이 아니라 두 번째 Preview 요청이 실음),
  writePositionPolicyError(새 오류는 기존 sentinel 을 감쌈), PositionPolicyCommandService.Preview · verifyCapability,
  exitloop.go 의 record 밖 전부, resetExitStateForReadoptTx, exit 이벤트 열거 3 곳(edit-surface (다)), RefreshExitObservation
- 선언 · 상수: positionpolicy ActionReapply · ReasonPolicyReapply · Request.Reapply · Preview.Reapply 와 새 타입,
  journal ExitState.LifecycleVersion · ExitJudgement.LifecycleVersion(*int64) · ExitEventReapplied, SchemaVersion 37 ·
  migrations 항목, 템플릿 문자열
- 새 파일: internal/positionpolicy/a217_reapply.go(계획 순수 함수 — 콘솔 · 원장이 같은 함수),
  internal/journal/a217_reapply.go(읽기 · 쓰기 tx 헬퍼 · v37 DDL · version SELECT), internal/console/a217_reapply.go
  (행 action · preview 보조)
- 불변식: (1) REAPPLY 는 한 tx(lifecycle CAS → exit UPDATE → REAPPLIED 이벤트 → 동반 감사 → commit), 실패는 전부 롤백
  (2) 진입가 · 초기 손절 · 초기 위험 · high-water · taken · lifecycle_generation · position_generation · ratchet_level 유지
  (3) baseline = max(현재, P_new), 하향은 lower capability(확인 + 3 초)만 (4) P_new · 새 rung 은 EvaluateLadder 재사용(M1),
  SEED · 13 증거 열 NULL (5) 쓰기 tx 안에서 preview 기대값 비교 · 활성 격리(instance_seq) · 손상 · 완료 · pending 거부
  (6) 판정은 읽은 lifecycle version 을 늘 싣고(행 없음 = 0) 기록 tx 는 다르면 ErrExitLifecycleStale(M2)
  (7) REAPPLIED 이벤트는 자유 열만 · proposed_intent_id 빈 값 (8) 토글 OFF = upstream — 운영자 명령 없으면 무동작
- CodeGraph / CGC: analysis/codegraph-callers.txt(1.1, v1.6.7) · edit-surface(rg 전수). CodeGraphContext: not-applicable: CGC 미가동(2026-12-02)
- FLM/BTM: analysis/function-logic/(편집 전 판, 1.4 + 이번 2 개 추가) → 3.3 재생성
- 실패 시험 선행: yes — analysis/tdd/red.txt(3.1)
- 설정 · DB · journal 변경: 스키마 v36 → v37(동반 표 position_policy_reapply_events 추가만, 기존 표 무편집 — M7).
  rollback = 커밋 revert. **배포 뒤 롤백은 백업 복원 2 단계** — v37 저널은 v36 이미지가 ErrSchemaTooNew 로 거부하므로
  마이그레이션 전 자동 백업(backup.go)으로 저널을 되돌린 뒤 롤백 이미지를 띄움(그 사이 REAPPLY 기록은 사라짐).
- §0 안전 불변식: 손절 즉시성 — 해제 단계 없음, M2 거부는 한 주기 지연(남은 위험), 보호선 하향은 명시 승인만,
  LIVE 주문 시험 0, 운영 config · 저널 · 콘솔 무접촉(시험은 임시 경로 · 합성 값)
```

## 구현 기록 (3.1 · 3.2 · 3.3 — 구현자 Opus, 2026-12-03)

- RED(3.1): `analysis/tdd/red.txt` — (A) 시험 파일만 더한 HEAD `43ecf88c3` 에서 4 패키지 컴파일 실패, (B) 계약 선언만(상수 · 타입 · 필드 ·
  동작 없는 stub) 더한 상태에서 61 개 FAIL(시험 함수 · 하위 시험). 커밋 `51a17ed73`.
- GREEN(3.2): 커밋 `e21057b1c`. 새 함수는 새 파일 3 개(`internal/positionpolicy/a217_reapply.go` · `internal/journal/a217_reapply.go` ·
  `internal/console/a217_reapply.go`) + `internal/app/engine/a217_reapply_binding.go`. 기존 함수 편집은 Pre-Edit 선언 목록과 같음
  (scanExitStateResult · prepare · policyAction · writePositionPolicyError 무편집).
- 설계와 다르게 한 것: 없음. 구현 선택(설계가 정하지 않은 것) —
  (1) 하향 플래그는 선택 token 이 아니라 콘솔이 하향이 가능한 preview 를 받은 뒤 `LowerProtection=true` 로 엔진 preview 를 한 번 더 불러
      받은 두 번째 capability 에 묶임(F4 · §7 「두 capability 를 따로 발급」). `Apply` 는 `grant.request.LowersProtection()` 일 때만 확인을 요구.
  (2) preview 의 exit 진행 기대값은 `issueCapability` 가 `bindReapplyExpectation` 으로 요청에 결속(M3) — 콘솔 · 브라우저가 보낸 값은 버림.
  (3) 감사의 `lower_protection_approved` 는 「실제로 낮춤」(하향 선택 ∧ P_new < 현재)일 때만 참.
  (4) `PositionPolicyAudit` 병합은 기존 표 뒤에 동반 표(issues.md I7, 코드 `shortcut:` 주석).
- 시험 보강(설계 밖 가드 아님): 엔진 진입 거부 사례를 RATCHET 이 아닌 LADDER 행으로 — RATCHET 거부(`ErrReapplyRatchet` 은
  `ErrIneligible` 을 감쌈)가 provenance 거부를 가려 「provenance 검사 제거」 변이가 살아남을 수 있었음.
- 3.3: 번들 20 개 편집 후 판 재생성(`analysis/harness/gen_flm_post.py` — 1.4 생성기를 기계 변환, BTM 의 RED 열은 red.txt FAIL 이름, GREEN 열은
  편집 후 커버리지 `btm-coverage-post.json`). 편집하지 않은 `scanExitStateResult` 번들은 삭제. 기존 시험에 덧붙인 a217 주석을 함수 밖에 두면
  gate ⑤ 가 앞 함수(시험)를 수정으로 셈 → 주석을 함수 본문 첫 줄로 옮김(TestDescriptorPins… · TestPositionPolicyPreviewExplains… 번들 불필요).
  `check_analysis.py --change a217-…` → 「evidence complete」(required 20).
- 편집 표면에서 빠졌던 census: `internal/app/engine/a163_judgement_pin_test.go` 가 `ExitObserver.record` 의 주석 없는 렌더 해시를 굳힘
  (edit-surface (사) 「a163 은 무관」은 틀림). design M7 이 요구한 필드 한 줄 때문이므로 a189 선례대로 `record` 해시만 갱신하고 이유 · 전후 렌더
  diff 를 남김(`analysis/render-hash/record-diff.txt` — 바뀐 것은 ExitJudgement 리터럴의 `LifecycleVersion` 필드 하나). 맵(var) 편집이라 함수 번들 대상 아님.

## 구현 적대 리뷰 r1 (다른 컨텍스트 — Opus, 2026-12-03, HEAD `c7de9b480`, base `dace86eac`)

범위: `rtk proxy git diff dace86eac..HEAD -- '*.go' '*.tmpl' '*.html'`(22 파일, 2,666 줄) 전문 + design §6~§10 · specs · tasks · issues ·
mutation ledger · render-hash. 시험은 `go test -count=1 -run TestA217 ./internal/{positionpolicy,journal,app/engine,console}`
(56 통과)와 아래 탐침 1 개(`-overlay` 로만 주입 — 저장소 무편집)만 돌림. 전체 시험 · 게이트 미실행.

### 요약 표

| # | 심각도 | 요지 | 근거 |
|---|---|---|---|
| R1 | **P2** | v10 증거가 없는 legacy exit 행에 REAPPLY 하면 행이 손상(`partial_policy_tuple`)으로 바뀌어 엔진이 매 주기 격리 → 그 포지션의 손절 판정이 멈춤 | `internal/journal/a217_reapply.go:92,176-181`, `internal/journal/exit_snapshot.go:641,664`, `internal/app/engine/exitloop.go:673-686`, 탐침 실측 |
| R2 | P3 | REAPPLIED exit 이벤트 `created_at` · `exit_states.updated_at` 가 커밋 시각이 아니라 preview 시각(`req.At`, 최대 5 분 전) | `internal/journal/position_policy.go:234`, `a217_reapply.go:195` |
| R3 | P3 | 문구 2 건: 하향 REAPPLY 의 확인 누락 오류가 「해제·재편입의 위험 안내」로 나옴 · provenance AMBIGUOUS/UNKNOWN 인 MANAGED 행에도 「개시 때 정한 정책으로 끝까지 관리됨」 | `internal/console/position_policy.go`(`writePositionPolicyError` ErrConfirmationRequired 갈래), `internal/console/a217_reapply.go:24-26` |

P0 · P1 없음.

### R1 (P2) — legacy(v10 이전) exit 행의 REAPPLY 가 행을 손상시킴 → 손절 판정 정지

- 증거(코드): `scanExitStateResult` 는 v10 증거 열이 전부 NULL 이면 손상이 아니라 `legacy_snapshot_absent` 로 읽음(`exit_snapshot.go:641`).
  그래서 `readReapplyExitTx` 의 손상 거부(G7, `a217_reapply.go:92`)를 통과함. `finishReapplyTx` 의 UPDATE(`a217_reapply.go:176-181`)는
  `snapshot_status='SEED'` · `policy_version` · `policy_digest` 를 쓰지만 **`position_generation` 은 건드리지 않음**(NULL 유지).
  다음 읽기는 status 가 있으니 v10 행으로 읽히고 `!generation.Valid` → `partial_policy_tuple` 손상(`exit_snapshot.go:663-667`).
- 증거(실측 탐침, 저장소 밖 `-overlay`): `a217Adopted(BALANCED)` → `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` 와 같은 UPDATE 로
  v10 17 열 NULL → `a217Reapply(..., HYBRID_50, false)`:
  ```
  before: n=1 corruption=<nil> reason="legacy_snapshot_absent"
  reapply err=<nil>
  after:  n=1 corruption=journal: exit snapshot is corrupt: partial policy tuple reason="partial_policy_tuple"
  ```
- 실패 시나리오: 엔진 작업 집합이 `result.Corruption != nil` 을 보고 `stored_snapshot_corrupt` 로 격리하고 판정에서 뺌
  (`exitloop.go:673-686`). 격리를 풀어도 행은 그대로 손상이라 다음 주기에 다시 격리됨. REAPPLY 도 손상(G7) · 격리(F2)로 거부됨.
  복구는 해제 → 재편입(보호 공백)뿐. 그동안 **그 포지션은 손절 판정이 없음**(안전 불변식 4). 콘솔은 이 행에 버튼을 그림
  (`reapplyActions` 의 `PlanReapply` 가 legacy 를 가르지 않음).
- 도달 가능성: v10(a042, 2026-08-01) 이전에 열렸고 그 뒤 한 번도 판정 기록이 없는 편입 exit 행만. 엔진은 쓸 수 있는 시세가 있는 주기마다
  판정을 기록해 행을 v10 으로 채우므로 운영에 남아 있을 가능성은 낮음 — **운영 저널은 확인하지 않음**(접근 금지). 낮은 도달성 × 손절 정지
  영향이라 P2.
- 최소 수정: `readReapplyExitTx` 에서 v10 증거가 없는 행(`state.SnapshotStatus == ""` 또는 `state.PositionGeneration < 0`)을
  `ErrUnknownState` 로 거부하고 아무것도 안 씀(fail-closed — 엔진이 한 주기 판정하면 다시 가능). 콘솔은 같은 조건이면 버튼 대신
  「재적용 불가 — 아직 판정 기록 없음(다음 관측 뒤 다시)」. 시험 1 개(위 탐침을 거부 단언으로) + 변이 「legacy 거부 제거」.
  (`position_generation` 을 `instance_seq` 로 채우는 방식은 판정이 만들지 않은 증거를 지어내므로 권하지 않음.)

### R2 (P3) — 시각이 preview 시각

`after.UpdatedAt = req.At`(`position_policy.go:234`)이고 `req.At` 은 엔진 `prepare` 가 preview 때 찍음. REAPPLY 는 이 값을
`exit_states.updated_at` 과 REAPPLIED 이벤트 `created_at`(`a217_reapply.go:195`)에 씀. capability TTL 5 분 안에서 preview 와 apply 사이에
진행 값을 안 바꾸는 이벤트가 기록되면 `AccountExitEvents`(created_at 정렬)에서 REAPPLIED 가 그보다 앞에 보임. 판정 · 가드가 이 시각을
읽는 곳은 없음(rg `UpdatedAt` — 생산 소비자 0). lifecycle `updated_at` · READOPT 와 같은 관례라 감사 표기 문제만. 수정 불요 — issues.md 에
한 줄이면 충분.

### R3 (P3) — 문구

(1) 하향 capability 를 확인 없이 내면 `ErrConfirmationRequired` → 「해제·재편입의 위험 안내를 확인한 뒤…」 — 하향을 말하지 않음.
(2) `reapplyActions` 는 `!ExternalLifecycleEligible()` 이면 모두 `engineEntryPolicyNote` — AMBIGUOUS(entry+adoption) · UNKNOWN 행에는
사실과 다른 문장. 동작 영향 없음(버튼 없음은 맞음).

### 질문별 판정(문제 없음 — 근거)

- **보호선 하향 경로**: 하향은 `PlanReapply` 의 `plan.LoweringAvailable && lower` 일 때만(`positionpolicy/a217_reapply.go` PlanReapply 끝),
  `lower` 는 capability 에 묶인 `grant.request.Reapply.LowerProtection` 뿐. 콘솔 → 엔진 요청의 `LowerProtection` 은 서버측
  `withReapplyLowerChoice` 만 넣고, 브라우저 선택 token(`policyTokenPayload`, HMAC)에는 Reapply 필드가 없음. `Apply` 는
  `LowersProtection()` 이면 확인 없을 때 미소비 거부, `issueCapability` 는 3 초 notBefore. 브라우저가 정할 수 있는 것은 「어느 capability 를 낼지」와
  confirm 뿐이고 둘 다 기존 위험 확인과 같은 수준. 하향 뒤 엔진 판정은 `EvaluateLadder` 가 입력 baseline 아래로 내리지 않음(ComputeProtectedStop).
  변이 M1 · M4a · M4b 원문 확인 — 대상 줄을 실제로 바꿈.
- **판정 생략 · 지연**: REAPPLY 행은 SEED · effective NULL 이라 다음 주기 `requiresFullJudgement` 가 참(`exitloop.go:1201`) — 거부된 판정은
  「line 불변이라 재발의 안 함」(a084 D9) 함정에 걸리지 않음. heartbeat(`RefreshExitObservation`)는 effective nil 이면 Conflict 로 무시.
  M2 거부는 한 주기 지연(issues I10, 수용).
- **version 가드 우회 · 반복 거부**: `position_policy_lifecycles` 쓰기는 `ApplyPositionPolicy` 한 곳뿐(rg) — 엔진 자신은 version 을 안 올려
  운영자 명령 없이 반복 거부되는 경로 없음. 엔진 읽기(`exitStateVersionedSelect` 의 최신 generation `version`, 없으면 0)와 기록 tx 읽기
  (`exit_state.go:482` 같은 정렬 · ErrNoRows → 0)가 같은 행. `managed.state` 를 만드는 곳은 `workingSet` 뿐이고 openState 는
  `OpenExitState` → `j.ExitState`(versioned)로 끝남. 생산 `recordExitJudgementTx` 호출자는 `ExitObserver.record` 하나(rg) — nil 은 생산에
  없음. `floorExpectedState` 비교는 열 단위라 새 필드 영향 없음. `OpenExitStates`(비versioned)는 생산 호출자 0.
- **REAPPLY tx 원자성 · 순서**: lifecycle CAS 쓰기(쓰기 잠금 획득) → 같은 tx 에서 exit 행 읽기 · 손상 · 격리(instance_seq) · 기대값 비교 →
  `completed=0` 조건 UPDATE(영향 1 행 단언) → REAPPLIED 이벤트 → 동반 감사 → commit. 읽기가 쓰기 잠금 뒤라 판정 tx 와 끼어들 틈 없음.
  `Apply` 의 `result != grant.after` 는 previewPositionPolicy 결정적 재계산이라 일치.
- **v37**: `CREATE TABLE` + `CREATE INDEX` 만, 기존 표 무편집, FK 는 `position_policy_events` 와 같은 부모 키. lifecycle 행 DELETE 경로 0(rg).
- **REAPPLIED 이벤트**: `proposed_intent_id` 빈 값이라 a166 origin · a207 압축 · trade outcome 의 intent 기반 질의에 안 잡힘, 증거 열 NULL.
- **대상 규칙**: 엔진 진입 거부(`ExternalLifecycleEligible` = adoption ∧ ¬entry = `Position.Adopted()` 와 같은 분류), RATCHET 거부, 같은 정책
  거부, 사본 행 → `floorOnlyLadder`(모든 PartialRatio 0 ∧ ¬FinalTakeFull), FinalTakeFull 은 `EvaluateLadder` 가 `returnPct >= target` 로
  최고 rung 까지 한 번에 올리므로 +6.0% 경계 포함 거부. OVERRIDE 는 `CommonPolicyByID`(3 개) 그대로(M15).
- **콘솔**: OVERRIDE · INHERIT 버튼 0, 타이핑 확인 없음(체크박스만), 경고 문구는 F10 그대로.
- **변이가 닿는가**: M6 · M7 · M8 · M11 · M11b 원문을 대조 — 각 old 문자열이 생산 코드의 그 판정 줄이고 첫 실패가 행동 시험.
- **a163 핀 갱신**: `record-diff.txt` 의 전후 렌더 차이는 `LifecycleVersion: &m.state.LifecycleVersion` 필드 하나 — 정당.
- **토글 OFF = upstream**: REAPPLY 는 운영자 명령으로만 돎. 가드는 명령이 없으면 version 이 안 움직여 무동작. (UI 버튼 · 문구 변화는 토글과 무관.)

### 판정

**조건부 통과** — R1(P2) 수정(fail-closed 거부 + 시험 + 변이) 뒤 종결 진행 권고. R2 · R3 은 issues.md 기록 또는 문구 수정(선택).
확인 못 함: 운영 저널에 legacy exit 행이 실제로 있는지(R1 도달성), 콘솔 실측(4.3 산출물 신뢰, 재실측 안 함), 기존 시험 전체(미실행).

### 구현 리뷰 r1 처분 반영 (구현자, 2026-12-03 — Manager 「셋 다 수용」)
- R1: `readReapplyExitTx` 가 `SnapshotStatus == ""` 또는 `PositionGeneration < 0` 인 행을 `ErrReapplyLegacyExit`(ErrUnknownState 를 감쌈)로 거부 —
  preview · apply 둘 다, 아무것도 안 씀(리뷰 탐침을 `TestA217LegacyExitRowIsRefusedAndStaysReadable` 로: 거부 후에도 행이 손상 아닌 legacy 로 읽힘).
  콘솔은 같은 조건이면 버튼 대신 「판정 기록이 없는 옛 행 — 재적용 불가, 해제 · 재편입 사용」. 변이 M18.
- R2: `finishReapplyTx` 의 exit 행 `updated_at` · REAPPLIED `created_at` = `j.nowString()`(apply 시점), lifecycle · 감사는 req.At 유지(주석에 이유). 시험 · 변이 M19.
- R3: `Apply` 가 하향이면 `ErrLowerProtectionConfirmationRequired`(ErrConfirmationRequired 를 감쌈 — 미소비 규칙 같음), RPC 코드
  `lower_confirmation_required`(transport · client), 콘솔 「보호선 하향 확인 필요」 문구. AMBIGUOUS · UNKNOWN 출처 행은 사실 문구. 변이 M20.
- 새로 편집한 기존 함수 3 개(`writePositionPolicyRPCError` · `decodeRemoteError` · `Console.writePositionPolicyError`)의 번들은 **편집 뒤 생성**(사후 —
  WORKFLOW 「사후에 만들었으면 review.md 에 그렇게 적는다」). RED 원문 `analysis/tdd/red-r1.txt`(수정 전 생산 코드 사본 + 새 시험 → 7 FAIL).

## gstack review (gstack `/review` 1 회 — 다른 컨텍스트, 2026-12-03, HEAD `99ba9c5b7`, base `dace86eac`)

- 범위: `rtk proxy git diff dace86eac..HEAD` 전문(49,957 줄 — 그중 `internal/` 생산 코드 1,131 줄 diff 는 전부 읽음, openspec `analysis/` 산출물은 훑기만).
  design §6~§10 · review r1 · r2 · 구현 리뷰 r1 · issues I1~I13 을 읽고 닫힌 항목은 다시 보고하지 않음.
- 리뷰어: 핵심 패스(직접) + 전문가 7(testing · maintainability · security · performance · data-migration · state-machines · simplification)
  + red team 1 + Claude 적대 패스 1(모두 별도 컨텍스트, 읽기 전용). Codex 외부 패스는 돌리지 않음(외부 커버리지 없음).
  시험 파일 · 픽스처는 security · 적대 · red team 패스에서 요약 모드(`--stat`)로만 봄.
- 시험: 선택 시험만 — `go test -count=1 -run 'TestA217|TestPositionPolicy|TestPositionManagement|TestUnsetDesired|TestDescriptorPins|TestDecodeRemote'`
  (`positionpolicy` · `positionpolicyrpc` · `console`), journal `-run 'TestA217|TestPositionPolicy|TestReadopted|TestLateOldGeneration|TestExitEventsCarryLifecycle|TestReadOnlyPositionPolicies|TestLadderExitStateSnapshotsItsPolicyID|TestLegacyLadderNullPolicy|TestAdoptionPolicySnapshotSurvives|TestSchema|TestMigrat|TestKnownLegacyIdentity'`,
  engine `-run 'TestA217|TestA163|TestPositionPolicy|TestReadoptCapability|TestA166ReadoptShares|TestARungTable|TestStoredPolicyWins|TestNewSelfOpenedState|TestA216Runtime'`
  → 5 패키지 모두 `ok`. 전체 시험 · `make test-seams` · 게이트 미실행. 저장소 코드 무편집.
- Gate edits(gstack-gate-diff): 14 listed, 7 eligible 모두 읽음, 발견 0 — a163 `record` 렌더 해시 갱신(근거 `analysis/render-hash/record-diff.txt`,
  필드 하나) · console 시험 3 곳(OVERRIDE 버튼 제거 D7 에 맞춘 대상 변경, 엔진 진입 행 「버튼 없음」 단언은 오히려 강화) · schema 표 목록 +1 ·
  EffectiveLabel 문구(D7). 완화 없음.

### 요약 표

| # | 심각도 | 요지 | 근거 | 처분 제안 |
|---|---|---|---|---|
| GS1 | P3 | 하향 위험 문구가 두 읽기 시점의 값을 섞음 — 「현재」 보호선은 유지 preview 의 `Before.Baseline`, 낮출 값은 별도 하향 preview 의 `AppliedProtection`. 하향 capability 는 하향 preview 의 Expected(나중 읽기)에 묶임 | `internal/console/templates_position_policy.go:108` `{{.Preview.Reapply.Before.Baseline}} → {{.Lower.AppliedProtection}}`, `internal/console/a217_reapply.go:117-134` | 템플릿을 `{{.Lower.Before.Baseline}}` 로 한 줄 수정(+ 시험 단언) — 선택. 아니면 issues.md 기록 |
| GS2 | P3 | `readReapplyExitTx` 의 `sql.ErrNoRows` 갈래는 도달 불가 — `scanExitStateResult` 가 `ErrExitStateNotFound`(ErrNoRows 를 감싸지 않음)로 바꿔 돌려줌. exit 행 없는 MANAGED 편입 포지션의 REAPPLY 는 `ErrUnknownState` 가 아니라 분류 없는 오류로 나감 | `internal/journal/a217_reapply.go:86`, `internal/journal/exit_snapshot.go:602-603`, `internal/journal/apply_hook.go:102` | `errors.Is(err, ErrExitStateNotFound)` 로 수정 — 선택(fail-closed 는 이미 성립, 콘솔은 exit 행 없으면 버튼을 안 그림 `console/a217_reapply.go:41-43`) |
| GS3 | P3 | 새 version 거부가 ambiguous_recovery 격리의 「1 회 재판정 기회」를 태울 수 있음 — `judge()` 가 기록 전에 stamp 하고, 기록 tx 가 version 이동으로 거부하면 `NeedsReJudgement()` 가 거짓이 되어 사람이 격리를 풀 때까지 그 포지션은 판정(손절 포함) 없음 | `internal/app/engine/exitloop.go:1036-1038`(stamp) · `:1452`(record), `internal/journal/exit_state.go:494-499`(a217 가드), `internal/journal/exit_snapshot.go:783-786` | 도달 경로는 OVERRIDE · INHERIT RPC 직접 호출뿐(REAPPLY 는 미해제 격리 전부를 쓰기 tx 에서 거부 — `exit_snapshot.go:831-832` `released_at IS NULL`, 콘솔은 OVERRIDE · INHERIT 버튼 없음). 수정 불요 — issues.md I3 에 「격리 중 OVERRIDE · INHERIT 는 version 거부로 재판정 기회를 태움」 한 줄 추가 권고 |
| GS4 | ADVISORY | `containsString` 이 `slices.Contains`(go 1.25) 와 같음 | `internal/console/a217_reapply.go:106-113` | 선택(동작 무관) |

P0 · P1 · P2 없음.

### 다시 보고하지 않은 것(기존 처분과 같음)

- 적대 패스 「상향 REAPPLY 가 현재가 위 보호선 → 다음 주기 전량 손절, 확인 없이 한 클릭」: design D4(「막지는 않는다 — 보수 방향」) · §7 F10(경고 기준 = 저장된
  마지막 관측가)로 이미 결정됨. 저장 관측가가 현재가보다 높으면 경고가 안 뜨는 틈은 F10 의 「기준: 저장된 마지막 관측가」 문구가 고지함 — 확인 단계 추가는
  사용자 결정 사항(규칙: 확인 마찰 추가 금지)이라 제안하지 않음.
- red team 「version 거부 전에 `clearTheSymbol` 이 브로커 취소를 이미 보냄」(`exitloop.go:1420`): design M7 남은 위험 · issues I10 과 같은 내용(수용).

### 확인한 전제(문제 없음 — 근거)

- 생산 `RecordExitJudgementResult` 호출자는 `ExitObserver.record` 하나이고 늘 `LifecycleVersion` 을 실음. `managed.state` 는 `workingSet`
  (`OpenExitStateResults` — versioned) 또는 `openState` → `OpenExitState` → `j.ExitState`(versioned) 에서만 만들어짐(`exitloop.go:655-672, 746`,
  `exit_state.go:202`). 비versioned 읽기(`strategy_protection_read.go:173`, `account_views.go:274`, `exit_state.go:456` floor 비교)는 판정 version 원천이 아님.
- lifecycle version 을 쓰는 곳은 `ApplyPositionPolicy` 뿐 — 엔진 스스로 version 을 옮겨 매 주기 거부되는 경로 없음.
- capability: `LowersProtection()` 은 결속된 요청에서 읽음, 확인 누락은 미소비 거부, 3 초 notBefore. 브라우저 token 에 Reapply 필드 없음,
  `bindReapplyExpectation` 이 클라이언트 Expected 를 버림(security 전문가 확인).
- v37: 표 · 색인 추가만, FK 대상은 `position_policy_lifecycles` PK(position_id, adoption_generation), `exit_events.action` CHECK 없음(data-migration 확인).
- 쓰기 tx 는 lifecycle CAS 로 쓰기 잠금을 잡은 뒤 exit 행을 읽고 Expected 와 통째 비교 → 판정 tx 와 끼어들 틈 없음.

### 판정

**blocker 없음** — 종결 진행 가능. GS1 · GS2 는 한 줄 수정 선택(하면 시험 1 개씩), GS3 는 issues.md I3 보강 권고, GS4 는 선택.
확인 못 함: 전체 시험 · 게이트, 콘솔 재실측(4.3 산출물 신뢰), GS3 재현 탐침(코드 읽기 판정), Codex 외부 패스.

### gstack 처분 반영 (구현자, 2026-12-03 — Manager: GS1 · GS2 · GS4 수용, GS3 issues)
- GS1: 템플릿 하향 위험 문구를 `{{.Lower.Before.Baseline}} → {{.Lower.AppliedProtection}}` — 둘 다 하향 capability 가 묶인 하향 preview 값. 시험 `TestA217LowerWarningUsesTheLowerPreviewBaseline`.
- GS2: `readReapplyExitTx` 의 행 없음 분류를 `errors.Is(err, ErrExitStateNotFound)` 로(도달 불가였던 `sql.ErrNoRows` 갈래 대체). 시험 `TestA217ManagedLifecycleWithoutExitRowIsUnknownState`.
- GS4: `containsString` 삭제 → `slices.Contains`. GS3: 코드 무변경, issues I3 보강.
- RED 원문 `analysis/tdd/red-gstack.txt`(수정 전 생산 코드 사본 + 새 시험 → 2 FAIL). 편집한 것은 새 파일 함수(`readReapplyExitTx` · `reapplyActions`)와 템플릿 상수뿐 — 기존 함수 번들 변화 없음.

## Manager 독립 검증 (4.5, 2026-12-03)

Manager 가 직접 잰 것:
- 브랜치 = origin(`ed6846ac6`), 워킹트리 clean.
- 선택 시험 `go test -run 'TestA217|TestPositionPolicy|TestA163'` — `internal/positionpolicy` · `internal/positionpolicyrpc` · `internal/journal` · `internal/app/engine` · `internal/console` 전부 ok, rc 0.
- `check_analysis` 증거 완전(종결 시 `--record-landing` 권고, 창 안 base 이후 커밋 29).
- `openspec validate --strict` valid.
- `internal/positionpolicy/a217_reapply.go` `PlanReapply` 하향 규칙 독립 overlay 변이 — (M-a) `|| plan.LoweringAvailable`(승인 없이 하향) · (M-b) 조건 `if true` 둘 다
  `TestA217PlanReapplyKeepsTheHigherProtectionUnlessLoweringIsApproved` · `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` FAIL. 무변이 대조군 ok, 뒤 tree sha 불변.

구현자 보고(Manager 재실행 안 함): 전체 `./...` FAIL 0, lint · test-seams rc 0, 변이 22 CAUGHT, 콘솔 실측 오류 0.

판정: **PASS**.

## 완료 게이트 (2026-12-03, 종결 구현자 — 사용자 「권장대로」 = A1)

선행: 착지 기록 `c3181096f`(커밋 `54d81b942`) → `git merge origin/main`(`58d972c38`, 병합 `8b7207080`, Go 변경 없음) → 선택 시험 재실행 rc 0
(`analysis/gate/post-merge-selected-tests.txt`) → 5.1 체크 · tracker 재생성(`47db0c281`). worktree `/home/daniel/tossos-work/a217`(ext4), `.sdd/.venv` 있음.

| 회차 | HEAD | rc | 결과 | 원문 |
|---|---|---|---|---|
| 1 | `47db0c281` | 2 | ①~⑤ OK, ⑥ `make sdd-check` FAIL — `[index-freshness] FAIL: CodeGraph hard-evidence index is missing or stale` | `analysis/gate/gate-r1.*`, `sdd-sync-r1.*` |
| 2 | `47db0c281` | 0 | **GATE PASS 11/11** — ⑥ WARN 은 codegraphcontext advisory 하나, ⑪ (가) strict valid · (나) 저장소 전체 오류 0(advisory: strict 5 passed · 48 failed) | `analysis/gate/gate-r2.*`, `sdd-sync-r2.*` |

1 회차 원인: 종결 구현자의 절차 오류 — sdd-sync · gate 로그를 worktree 안(untracked, `analysis/gate/`)에 쓰면서 그 파일 내용이 바뀌었고,
fingerprint(`tools/sdd/check_index_freshness.py` `repository_fingerprint` — `git ls-files --cached --others --exclude-standard` 전부의 내용 해시)가
sync 기록 값과 달라짐. 코드 수리 없음 — 로그를 worktree 밖에 쓰고 `make sdd-sync` → 곧바로 gate 재실행. 2 회차 끝 `dirty=0`, 로그는 끝난 뒤 복사.
