# a220 Design

근거: `analysis/evidence.md`(커밋 `ab335ba03`), AST `analysis/ast-evidence/`, 탐침 · 후보 사본 실측 `analysis/experiments/`.
분기 번호(Bn)는 `ast-evidence/*.ast.json` 의 열거다. 사용자 결정: 수리 후보 D2(2026-12-04 「네」), 범위는 완료 게이트 · archive · main 병합 · 운영 배포까지(「a220도 a219 끝나면 이어서 진행해」).

## 결정

| # | 결정 | 근거 |
|---|---|---|
| D1 | `compareRecoveryStage`: 두 후보 모두 rung 미활성이고 ratchet level 순위가 같으며 **그 level 이 NONE 이 아니면**(= RATCHET HALF_RISK 이상 — 래더는 늘 NONE 이라 제외, r1 P2-1) 다음 목표(NextTarget)를 같은 단계 안의 하위 단계로 비교한다. 공백을 걷어낸 문자열이 같으면 0, 빈 값은 「마지막 라인 뒤」 라 비어 있지 않은 값보다 앞, 둘 다 값이면 십진 비교(`compareRecoveryDecimal` — 기존 protection 비교와 같은 해석 · 같은 오류 경로). rung 이 하나라도 활성이면 B1 의 rung 비교 그대로, level 순위가 다르면 그 순위 그대로, level 이 NONE(래더 · RATCHET 시작 전)이면 0 그대로(하위 단계를 보지 않음 — B8 이 지금처럼 다음 라인 차이를 거부). 같은 단계에서 다음 목표가 실제로 움직이는 것은 HALF_RISK · BREAKEVEN 뿐이고 PARTIAL_LOCK · PROFIT_LOCK 은 고정이라 결과 불변(evidence §2). | evidence §2 · §6 후보 B. 단계 앞섬 판정만 바꾸고 선택 규칙(SelectRecoverySnapshot 마지막 두 갈래: 모든 축 ≥ → 재계산, 모든 축 ≤ → 저장, 엇갈림 → ambiguous)은 그대로라 「보호선 · 고점이 내려가는 후보」 는 여전히 고르지 않는다 |
| D2 | `SelectRecoverySnapshot` B8: `stage == 0` 에서 거부하는 조건을 「NextTarget 다름 **또는** (NextProtection 다름 **그리고** ¬(두 후보 모두 rung 미활성 **그리고** 저장 후보 RatchetLevel = HALF_RISK))」 로 좁힌다(r2 P3-3: D1 과 대칭으로 양쪽 rung 미활성 한정 — 래더 rung 활성 쌍에 level 만 위조한 line 이 순수 수준에서 통과하던 것을 닫음; NONE 은 해당 없음 — 래더 · NONE 은 HALF_RISK 가 아니므로 기존 거부 그대로). HALF_RISK 의 같은 목표 · 다른 다음 보호선만 마지막 두 갈래로 넘긴다. | evidence §6 D2. HALF_RISK 의 다음 후보는 Breakeven 이고 그 보호선은 본전(B9) — 수량별 float 끝자리로만 움직인다(§5). BREAKEVEN 의 같은 목표 · 다른 보호선(=Partial 후보의 보호선 = 현재 보호선, L389)은 a218 D3 (b) · a150 floor 가 B8 거부에 기대므로 유지한다(D 후보는 a218 · a219 시험 셋을 깨뜨림, §7) |
| D3 | `RecoverySelectorRevision` 2 → 3. 상수 주석에 a220 행을 덧붙인다(기존 규칙: 선택기가 받아들이는 쌍이 바뀌면 올림, recovery.go L37-55). | 기존 요구사항 「격리는 그것을 내린 판정자가 바뀌면 한 번 다시 판정된다」 — 개정 2 가 만든 N2 격리를 한 번 재판정해 풀게 하는 유일한 자동 경로 |
| D4 | B8 을 좁혀도 위조 탐지는 잃지 않는다는 전제를 **시험으로** 고정한다: 판정 tx 자리(`recordExitJudgementTx` L548)에서 저장 · 재계산 두 후보는 선택 전에 `ValidateRecoveryDerivation`(정확한 입력 재평가 + DeepEqual)을 통과해야 하고, 평가기 출력과 다른 저장 line 은 선택 전에 거부된다. 나머지 생산 호출 자리 셋(`validateExitEventArmSuppression` L502 · `StoredExitSnapshot.validate` L179 · `trailingFloorMustYield` L169)도 선택 전 검증 유무를 edit-surface 에 적는다 — 검증 없이 선택하는 자리가 있으면 구현 전에 Manager 에 보고한다(새 가드는 Manager 결정). | evidence §2 끝 항목(코드 경로 확인, 위조 주입 시험 미실행). 순수 함수 수준의 B8 은 더 이상 「앞선 위조 목표」 를 거부하지 않으므로, 그 몫이 호출자 검증에 있음을 못 박아야 한다 |

### 바뀌지 않는 것(불변식)

- identity 축(위치 · 세대 · 정책 id/version/digest · 진입가 · 초기 손절) 불일치는 계속 `ErrRecoveryIdentity`(B4). input digest 는 B4 가 **두 후보 모두 비어 있지 않음**만 보고 같음은 보지 않는다(재계산 후보는 관측이 달라 값이 원래 다름) — 설계 초안의 「input digest 불일치」 는 틀린 전제였고, 시험 7 은 빈 값 · 형식 위반으로 잰다(구현 보고 2026-12-04, Manager 정정).
- 해석할 수 없는 ratchet level 은 계속 `ErrRecoveryIdentity`.
- 래더(RatchetLevel 늘 NONE): rung 이 활성이면 rung 비교만. 둘 다 rung 미활성이면 D1 · D2 가 적용되지 않아 다음 라인이 다르면 지금처럼 B8 거부(a078 `TestEqualStageWithDifferentDerivedLinesIsStillRefused` 유지, 설계 시험 6 이 그대로 성립 — r1 P2-1).
- 보호선 · 고점이 저장 후보보다 낮은 재계산 후보는 고르지 않는다(마지막 두 갈래 불변 — r1 순수 전수 104,976 쌍에서 선택 결과가 두 후보보다 낮은 경우 0). 목표 후퇴 + 보호선/고점 상승 = ambiguous(격리).
- **바뀌는 한 모양(r1 P2-2)**: 같은 단계에서 목표만 후퇴하고 보호선 · 고점이 같은 쌍은 전에는 B8 격리(경보)였고, 이제는 stage < 0 → 저장 후보 선택 → `recordExitJudgementTx` 가 저장 후보를 채택하고(exit_state.go L570-573) 그 주기 발의를 버림(L583-586 `judgement.Proposal = nil`, 경보 없음). 생산 도달 경로를 코드로 찾지 못함: 엔진 입력 고점 = 저장 line 고점(평탄화 대조 exit_snapshot.go L701-705), taken 은 줄지 않음(apply_hook.go L438), 재편입은 snapshot 을 NULL 로 지움(apply_hook.go L733-743, `effective_snapshot_json=NULL` L740). 관측기 둘의 동시 판정이면 한 주기만 가능(추정) — 다음 주기는 일관된 입력으로 다시 판정. 이는 다른 축의 stage < 0(rung 후퇴 등)과 같은 기존 의미론이다. 위조된 앞선 저장 line 은 `workingSet` 의 decode → validate(derivation, exit_snapshot.go L182)에서 `stored_snapshot_corrupt` 격리 + 경보로 막혀 선택에 가지 않음(시험 10). **a220 뒤 이 경로의 방어는 derivation 한 겹뿐**이다 — HEAD 에선 B8 이 같은 위조를 시끄럽게 격리했지만, derivation 이 없으면 매 주기 saved_monotone 으로 손절이 조용히 사라진다(r2 실측 M9). 그래서 시험 10 은 「시끄러운 거부」 를 단언한다.
- 평가기 · 엔진 · 저널 · a218 술어 · 스키마 · config 무변경.

### 바뀌는 동작(토글 무관)

| 경우 | 전 | 후 |
|---|---|---|
| N2: RATCHET BE · taken 0 · r 0.9 → 1.05 | 격리 · 이후 판정 정지 | 재계산 채택, 그 주기 부분익절 발의, 이후 손절 판정 |
| N2b: BE · 수동 매도로 taken 0 → 0.2 | 격리 | 재계산 채택 |
| N2c: HALF_RISK · 수동 매도로 본전 끝자리 변화 | 격리 | 재계산 채택(다음 보호선 = 현재 수량 본전) |
| 개정 2 이하로 기록된 `ambiguous_recovery` 활성 격리(관리 중 포지션) | 판정 정지 | 한 번 재판정 — 고르면 자동 해제 + 판정 기록, 못 고르면 개정 3 새 격리. 다른 사유(`stored_snapshot_corrupt` 등)는 `NeedsReJudgement`(exit_snapshot.go L783-786)가 거르므로 대상 아님(r1 P3-1) |

운영: 미해제 `ambiguous_recovery` 5 행은 모두 2026-08 에 닫힌 LADDER 포지션의 것(Manager 2026-12-04 읽기 전용 측정). `workingSet` L636 이 닫힌 포지션을 격리 조회(L712)보다 먼저 건너뛰므로 재판정 · 자동 해제 대상이 아님 — 배포 전후 미해제 행 수가 같아야 정상(edit-surface 1.3(c) 확인).

**a218 · a219 토글 ON(r1 P2-4)**: `trailingFloorMustYield` 의 결과는 선택 오류 여부(bool)다. 하한은 NextTarget · HALF_RISK 의 NextProtection 에 영향이 없으므로 D1 · D2 로 그 bool 이 바뀌는 주기는 **하한을 뺀 판정도 a220 전에 격리였던 주기**뿐이다(코드 추론). 그 주기(N2 · N2b · N2c ON)는 「하한 빼기 → 격리」 에서 「하한 커밋(발의 없는 주기) · 판정 계속」 으로 바뀐다 — 보호선을 올리는 방향. 그 밖의 ON 동작은 불변(a218 · a219 시험 통과, evidence §7). a218 design D3 (b) 의 「N2 는 OFF 와 같은 격리」 문장은 a220 뒤 낡는다(issues).

## 편집 표면

- `internal/exitpolicy/recovery.go`: `compareRecoveryStage`(D1), `SelectRecoverySnapshot`(D2), `RecoverySelectorRevision` · 주석(D3).
- 시험: `internal/exitpolicy/recovery_test.go` 의 `TestRecoveryRefusesCrossedAxesAndPolicyDrift`(sameStage 단언 재정의 — 기존 시험 함수 본문 편집이라 FLM 번들 대상), 새 시험 파일(순수 · 엔진 · 저널).
- 개정 상수를 단언하는 기존 시험이 있으면(예: a084 계열) 전수를 edit-surface 에 적고 값만 따라 바꾼다(rg `RecoverySelectorRevision` · 리터럴 `2`).

## 시험(RED 먼저)

순수(`internal/exitpolicy`):
1. 같은 래칫 단계(BE) · 저장 NextTarget 110 · 재계산 112 · 보호선 같음 · 고점 상승 → 재계산 채택(N2 모양).
2. 같은 단계 · 재계산 NextTarget 후퇴(112 → 110) · 고점 상승 → ambiguous(목표 후퇴는 못 고름).
3. 같은 단계 · 저장 NextTarget 값 · 재계산 빈 값(마지막 뒤) · 보호선 · 고점 ≥ → 재계산; 반대 방향 → 저장 유지 또는 ambiguous(축 방향대로).
4. HALF_RISK · 같은 목표 · 다른 다음 보호선(본전 끝자리) · 보호선 · 고점 같음 → 재계산 채택(N2c 모양).
5. BREAKEVEN · 같은 목표 · 다른 다음 보호선 → 계속 `ErrRecoveryIdentity`(a218 D3 (b) 전제 고정).
6. 래더(rung 미활성 둘 · 같은 단계) · 다른 다음 목표 또는 다른 다음 보호선 → 계속 `ErrRecoveryIdentity`(D1 · D2 는 NONE 에 적용 안 됨); RATCHET NONE 쌍도 같음; rung 활성 쌍은 rung 비교 그대로.
6b. 같은 단계 · 목표만 후퇴 · 보호선 · 고점 같음 → 저장 후보 선택(RecoverySavedMonotone) — 바뀌는 한 모양을 고정(r1 P2-2).
7. identity 5축 변이 각각 → 계속 `ErrRecoveryIdentity`; 해석 불가 level → `ErrRecoveryIdentity`; NextTarget 이 해석 불가 십진이면 오류(채택 없음) — 이 거부는 `validateRecoverySnapshot` 이 먼저 내므로 D1 의 비교 오류 갈래는 `SelectRecoverySnapshot` 에서 닿지 않는다(r1 P3-3): 갈래는 fail-closed 로 두고 원장에 「도달 불가 — 동등」 으로 적는다. M2(빈 값 순서)는 평가기 출력에선 생기지 않으므로 순수 시험으로만 잡는다.
8. `TestRecoveryRefusesCrossedAxesAndPolicyDrift` sameStage 재정의: 앞선 위조 목표 999 는 순수 수준에서 받아들여짐을 명시하고(호출자 검증 몫 — 시험 10), 후퇴 목표 · BE 의 같은 목표 다른 보호선 거부로 바꿔 단언.

저널 · 엔진(합성 값, 실계좌 없음 — evidence 탐침 하네스 재사용):
9. 엔진 E1(N2, 토글 OFF): 격리 0, 3 주기 부분익절 4 주 무장, 이후 보호선 아래 관측에서 손절 무장(C6 의 기존 한 주기 지연은 대조로 같이 고정 — 수리가 늘리지 않음). 토글 ON(a218)도 같은 결과.
10. 위조(r2 P2-A 로 재정의): N2 픽스처 1 · 2 주기 뒤 저장 line 의 NextTarget 만 앞당기고(예: 99999) digest 를 `snapshotOutputDigest` 로 다시 봉하고 평탄화 열 `next_target` · `next_protection` 도 맞춘 다음, 보호선 · 초기 손절 아래 관측(69000 · 67000):
    - 엔진 판: `stored_snapshot_corrupt` 격리 + 경보, saved_monotone 이벤트 0, 발의 0(위조가 있으면 손절도 안 나간다 — 시끄러운 정지, 기존 동작). 「손절 무장」 을 기대하지 않는다.
    - 저널 판: `RecordExitJudgement` 가 `ErrExitSnapshotCorrupt` 를 내고 무장 0.
    - M9(exit_snapshot.go L182 derivation 무력화)는 「격리 0 · 경보 0 · 조용한 saved_monotone」 으로 바뀌어 이 시험이 잡아야 한다. validate 순서는 derivation(L182)이 먼저, OutputDigest(L191)가 뒤 — digest 재봉인은 M9 에서 digest 가 대신 잡지 않게 하기 위한 픽스처 전제.
11. 엔진 E2(N2b) · E3(N2c 10 → 7) → 격리 0 · 손절 무장. E3b(10 → 8) 결과 불변. **토글 ON 판도**(r1 P2-4): N2b · N2c ON 에서 격리 0 · 보호선 ≥ OFF · 손절 무장.
11b. 남는 결함 고정(r1 P2-3): 엔진 E4 — RATCHET BE · taken 0 · r < 1.0 에서 추가 매수로 본전 끝자리가 **오르는** 수량 쌍(r2 P3-5: `experiments/be-by-quantity.txt` 기준 6 → 7 — 진입 70000 · 손절 68000 · 6 주, 71700 뒤 BUY 1, 71750 관측; 내려가는 쌍은 보호선 max 로 격리가 안 남) → 지금처럼 격리 + 경보(조용하지 않음). 이 시험은 비목표의 현재 동작을 못 박는 것이고, 뒤에 고치면 뒤집힌다(issues).
12. 재판정: 개정 2 로 기록된 N2 격리 행 → 개정 3 빌드가 한 번 재판정 → 선택기 개정 원인으로 해제 + 같은 tx 판정 기록, 그 주기 관측가가 보호선 아래면 손절 무장. 관측은 두 판: 보호선 아래(69000 → 해제 · 손절) **그리고** 1.0R 을 넘는 값(72300 → 해제 · 부분익절) — 69000 만으로는 D1(M1)을 재지 못한다(r2 P3-6).
13. 회귀: a078 · a084 · a150 · a218 · a219 선택 시험 그대로 통과(특히 `TestA218RatchetBreakevenStageCommitsWithoutTheFloor` · `TestA218RatchetPartialCrossingMatchesOff` · `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`).

## 변이 원장

M1 D1 하위 단계 비교 제거(level 같으면 0) · M2 빈 NextTarget 순서 뒤집기 · M3 NextTarget 비교 방향 뒤집기 · M4 D2 의 HALF_RISK 조건을 「모든 level」 로 넓힘 ·
M5 D2 조건 제거(원래 B8) · M6 HALF_RISK → BREAKEVEN 으로 바꿈 · M7 개정 상수 2 로 되돌림 · M8 하위 단계를 rung 활성 쌍에도 적용 ·
M9 D4 위조 탐지: 판정 tx 의 저장 line derivation 검증 무력화(시험 10 이 잡아야 함 — digest 재봉인 픽스처 전제) · M10 D1 의 NONE 제외 제거(래더에도 하위 단계 — 시험 6 이 잡아야 함) · M11 D1 비교 오류 갈래 제거(도달 불가 — 동등 예상, 원장에 사유) · M12 D2 의 양쪽 rung 미활성 조건 제거(래더 rung 활성 쌍 + HALF_RISK 위조 — 순수 시험으로 잡을 것, r2 P3-3). 각 변이는 사본 하네스 · 무변이 대조군 GREEN · 실제 worktree 불변.

## 배포(사용자 승인 범위)

변경 없는 스키마 → 이미지 교체만. 롤백 = a219 이미지 핀(`f323748d7dee`, schema 38). 배포 기록에: 토글과 무관한 결함 수리 · 개정 3 · 운영 RATCHET 0 건 · 기존 미해제 격리 행 수.
