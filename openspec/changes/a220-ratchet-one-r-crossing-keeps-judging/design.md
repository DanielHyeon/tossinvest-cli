# a220 Design

근거: `analysis/evidence.md`(커밋 `ab335ba03`), AST `analysis/ast-evidence/`, 탐침 · 후보 사본 실측 `analysis/experiments/`.
분기 번호(Bn)는 `ast-evidence/*.ast.json` 의 열거다. 사용자 결정: 수리 후보 D2(2026-12-04 「네」), 범위는 완료 게이트 · archive · main 병합 · 운영 배포까지(「a220도 a219 끝나면 이어서 진행해」).

## 결정

| # | 결정 | 근거 |
|---|---|---|
| D1 | `compareRecoveryStage`: 두 후보 모두 rung 미활성이고 ratchet level 순위가 같으면 다음 목표(NextTarget)를 같은 단계 안의 하위 단계로 비교한다. 공백을 걷어낸 문자열이 같으면 0, 빈 값은 「마지막 라인 뒤」 라 비어 있지 않은 값보다 앞, 둘 다 값이면 십진 비교(`compareRecoveryDecimal` — 기존 protection 비교와 같은 해석 · 같은 오류 경로). rung 이 하나라도 활성이면 B1 의 rung 비교 그대로, level 순위가 다르면 그 순위 그대로(하위 단계를 보지 않음). | evidence §2 · §6 후보 B. 단계 앞섬 판정만 바꾸고 선택 규칙(SelectRecoverySnapshot 마지막 두 갈래: 모든 축 ≥ → 재계산, 모든 축 ≤ → 저장, 엇갈림 → ambiguous)은 그대로라 「보호선 · 고점이 내려가는 후보」 는 여전히 고르지 않는다 |
| D2 | `SelectRecoverySnapshot` B8: `stage == 0` 에서 거부하는 조건을 「NextTarget 다름 **또는** (NextProtection 다름 **그리고** 저장 후보 RatchetLevel ≠ HALF_RISK)」 로 좁힌다. HALF_RISK 의 같은 목표 · 다른 다음 보호선만 마지막 두 갈래로 넘긴다. | evidence §6 D2. HALF_RISK 의 다음 후보는 Breakeven 이고 그 보호선은 본전(B9) — 수량별 float 끝자리로만 움직인다(§5). BREAKEVEN 의 같은 목표 · 다른 보호선(=Partial 후보의 보호선 = 현재 보호선, L389)은 a218 D3 (b) · a150 floor 가 B8 거부에 기대므로 유지한다(D 후보는 a218 · a219 시험 셋을 깨뜨림, §7) |
| D3 | `RecoverySelectorRevision` 2 → 3. 상수 주석에 a220 행을 덧붙인다(기존 규칙: 선택기가 받아들이는 쌍이 바뀌면 올림, recovery.go L37-55). | 기존 요구사항 「격리는 그것을 내린 판정자가 바뀌면 한 번 다시 판정된다」 — 개정 2 가 만든 N2 격리를 한 번 재판정해 풀게 하는 유일한 자동 경로 |
| D4 | B8 을 좁혀도 위조 탐지는 잃지 않는다는 전제를 **시험으로** 고정한다: 판정 tx 자리(`recordExitJudgementTx` L548)에서 저장 · 재계산 두 후보는 선택 전에 `ValidateRecoveryDerivation`(정확한 입력 재평가 + DeepEqual)을 통과해야 하고, 평가기 출력과 다른 저장 line 은 선택 전에 거부된다. 나머지 생산 호출 자리 셋(`validateExitEventArmSuppression` L502 · `StoredExitSnapshot.validate` L179 · `trailingFloorMustYield` L169)도 선택 전 검증 유무를 edit-surface 에 적는다 — 검증 없이 선택하는 자리가 있으면 구현 전에 Manager 에 보고한다(새 가드는 Manager 결정). | evidence §2 끝 항목(코드 경로 확인, 위조 주입 시험 미실행). 순수 함수 수준의 B8 은 더 이상 「앞선 위조 목표」 를 거부하지 않으므로, 그 몫이 호출자 검증에 있음을 못 박아야 한다 |

### 바뀌지 않는 것(불변식)

- identity 축(위치 · 세대 · 정책 id/version/digest · 진입가 · 초기 손절 · input digest) 불일치는 계속 `ErrRecoveryIdentity`(B4).
- 해석할 수 없는 ratchet level 은 계속 `ErrRecoveryIdentity`.
- 래더: rung 이 활성이면 rung 비교만. 둘 다 rung 미활성인 래더 쌍은 같은 정책 · 같은 진입가라 NextTarget 이 같아(nextLadderLine 입력) 하위 단계가 0 — 결과 불변. 래더의 같은 단계 · 다른 다음 라인은 계속 거부(a078 `TestEqualStageWithDifferentDerivedLinesIsStillRefused` 유지).
- 보호선 · 고점이 저장 후보보다 낮은 재계산 후보는 고르지 않는다(마지막 두 갈래 불변). 목표 후퇴 + 보호선/고점 상승 = ambiguous.
- 평가기 · 엔진 · 저널 · a218 술어 · 스키마 · config 무변경.

### 바뀌는 동작(토글 무관)

| 경우 | 전 | 후 |
|---|---|---|
| N2: RATCHET BE · taken 0 · r 0.9 → 1.05 | 격리 · 이후 판정 정지 | 재계산 채택, 그 주기 부분익절 발의, 이후 손절 판정 |
| N2b: BE · 수동 매도로 taken 0 → 0.2 | 격리 | 재계산 채택 |
| N2c: HALF_RISK · 수동 매도로 본전 끝자리 변화 | 격리 | 재계산 채택(다음 보호선 = 현재 수량 본전) |
| 개정 2 로 기록된 기존 활성 격리(어떤 사유든) | 판정 정지 | 한 번 재판정 — 고르면 자동 해제 + 판정 기록, 못 고르면 개정 3 새 격리 |

운영: 미해제 `ambiguous_recovery` 5 행은 모두 2026-08 에 닫힌 LADDER 포지션의 것(Manager 2026-12-04 읽기 전용 측정). 재판정은 관리 중인 작업 집합에서만 일어나므로 닫힌 포지션 행은 그대로일 것 — **추정**, 구현 단계에서 `workingSet` 경로로 확인해 edit-surface 에 적는다.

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
6. 래더(rung 미활성 둘 · 같은 단계) · 다른 다음 라인 → 계속 `ErrRecoveryIdentity`; rung 활성 쌍은 rung 비교 그대로.
7. identity 5축 변이 각각 → 계속 `ErrRecoveryIdentity`; 해석 불가 level → `ErrRecoveryIdentity`; NextTarget 이 해석 불가 십진이면 오류(채택 없음).
8. `TestRecoveryRefusesCrossedAxesAndPolicyDrift` sameStage 재정의: 앞선 위조 목표 999 는 순수 수준에서 받아들여짐을 명시하고(호출자 검증 몫 — 시험 10), 후퇴 목표 · BE 의 같은 목표 다른 보호선 거부로 바꿔 단언.

저널 · 엔진(합성 값, 실계좌 없음 — evidence 탐침 하네스 재사용):
9. 엔진 E1(N2, 토글 OFF): 격리 0, 3 주기 부분익절 4 주 무장, 이후 보호선 아래 관측에서 손절 무장(C6 의 기존 한 주기 지연은 대조로 같이 고정 — 수리가 늘리지 않음). 토글 ON(a218)도 같은 결과.
10. 위조: 판정 tx 에서 평가기 출력과 다른 저장 line(예: NextTarget 만 앞당긴 것)이 선택 전에 거부되어 그 line 이 채택되지 않음(D4).
11. 엔진 E2(N2b) · E3(N2c 10 → 7) → 격리 0 · 손절 무장. E3b(10 → 8) 결과 불변.
12. 재판정: 개정 2 로 기록된 N2 격리 행 → 개정 3 빌드가 한 번 재판정 → 선택기 개정 원인으로 해제 + 같은 tx 판정 기록, 그 주기 관측가가 보호선 아래면 손절 무장.
13. 회귀: a078 · a084 · a150 · a218 · a219 선택 시험 그대로 통과(특히 `TestA218RatchetBreakevenStageCommitsWithoutTheFloor` · `TestA218RatchetPartialCrossingMatchesOff` · `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`).

## 변이 원장

M1 D1 하위 단계 비교 제거(level 같으면 0) · M2 빈 NextTarget 순서 뒤집기 · M3 NextTarget 비교 방향 뒤집기 · M4 D2 의 HALF_RISK 조건을 「모든 level」 로 넓힘 ·
M5 D2 조건 제거(원래 B8) · M6 HALF_RISK → BREAKEVEN 으로 바꿈 · M7 개정 상수 2 로 되돌림 · M8 하위 단계를 rung 활성 쌍에도 적용 ·
M9 D4 위조 탐지: 판정 tx 의 저장 line derivation 검증 무력화(시험 10 이 잡아야 함). 각 변이는 사본 하네스 · 무변이 대조군 GREEN · 실제 worktree 불변.

## 배포(사용자 승인 범위)

변경 없는 스키마 → 이미지 교체만. 롤백 = a219 이미지 핀(`f323748d7dee`, schema 38). 배포 기록에: 토글과 무관한 결함 수리 · 개정 3 · 운영 RATCHET 0 건 · 기존 미해제 격리 행 수.
