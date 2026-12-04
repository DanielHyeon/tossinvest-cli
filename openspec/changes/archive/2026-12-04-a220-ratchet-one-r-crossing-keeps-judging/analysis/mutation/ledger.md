# a220 4.1 변이 원장 — design 「변이 원장」 M1~M12 + M13(4.3 구현 리뷰 X1)

- 하니스: `analysis/harness/mutation_ledger.py`(커밋됨). 사본 하나(`git archive HEAD go.mod go.sum internal cmd`)에서 변이마다 대상 파일을 원본 바이트로 되돌리고(sha 단언) 치환 하나(정확히 1 회 일치 단언)를 적용함.
- Go 코드 HEAD `b80ec5484`(3.2 GREEN `d734beead` + 4.3 처분 — 시험 보강 · doc 주석, 생산 판정 로직 무변). 4.3 처분 뒤 M1~M13 전체를 다시 돌린 판(M1~M12 판정 · 잡은 시험은 `d734beead` 판과 같음). 선택 시험: `-run '^(TestA220|TestRecovery|TestEqualStage|TestFirstRung|TestARecomputation|TestCrossedAxes|TestAnUnranked|TestRatchetLevelRanking|TestASupersededQuarantine|TestAQuarantineThisSelector|TestTheFirstRungActivation|TestAGenuinelyAmbiguous|TestExitSnapshotPersists|TestA218Ratchet|TestA219USRatchet)'` · 패키지 ./internal/exitpolicy/, ./internal/journal/, ./internal/app/engine/. GOFLAGS 없음.
- **무변이 대조군 GREEN**(exitpolicy · journal · engine 셋 다 ok, 실패 0) — `ledger.log` 머리.
- **실제 worktree 불변**: `recovery.go` · `exit_snapshot.go` sha 가 실행 전후 같음(`ledger.log` 머리 · 끝).
- 판정: CAUGHT 12 · SURVIVED 1(M11 — 아래 사유, 설계 예상대로 동등).

| # | 변이 | 파일 | 판정 | 잡은 시험(실패) |
|---|---|---|---|---|
| M1 | D1 하위 단계 비교 제거(같은 level 이면 0) | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220EmptyNextTargetIsTheLastLine`, `TestA220ManualSellsInTheSameStageKeepJudging`, `TestA220OneRCrossingKeepsJudging`, `TestA220RevisionTwoQuarantineIsReJudgedAndReleased`, `TestA220SameStageForwardTargetIsAForwardMove`, `TestA220SameStageRetreatingTargetAloneKeepsTheSavedCandidate`, `TestA220SameStageRetreatingTargetWithHigherWaterIsAmbiguous`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| M2 | 빈 NextTarget 순서 뒤집기 | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220EmptyNextTargetIsTheLastLine` |
| M3 | NextTarget 비교 방향 뒤집기 | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220ManualSellsInTheSameStageKeepJudging`, `TestA220OneRCrossingKeepsJudging`, `TestA220RevisionTwoQuarantineIsReJudgedAndReleased`, `TestA220SameStageForwardTargetIsAForwardMove`, `TestA220SameStageRetreatingTargetAloneKeepsTheSavedCandidate`, `TestA220SameStageRetreatingTargetWithHigherWaterIsAmbiguous`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| M4 | D2 의 HALF_RISK 조건을 모든 level 로 넓힘 | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff`, `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`, `TestA220BreakevenSameTargetDifferentProtectionIsStillRefused`, `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines`, `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| M5 | D2 조건 제거(원래 B8) | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine`, `TestA220ManualSellsInTheSameStageKeepJudging` |
| M6 | HALF_RISK → BREAKEVEN | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff`, `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`, `TestA220BreakevenSameTargetDifferentProtectionIsStillRefused`, `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine`, `TestA220ManualSellsInTheSameStageKeepJudging`, `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` |
| M7 | 개정 상수 2 로 되돌림 | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220RevisionTwoQuarantineIsReJudgedAndReleased` |
| M8 | 하위 단계를 rung 활성 쌍에도 적용 | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines`, `TestEqualStageWithDifferentDerivedLinesIsStillRefused` |
| M9 | D4: 저장 line derivation 검증 무력화(exit_snapshot.go validate) | `internal/journal/exit_snapshot.go` | **CAUGHT** | `TestA220ForgedAheadSavedLineIsRefusedBeforeSelection`, `TestA220ForgedAheadSavedLineIsRefusedLoudly`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` |
| M10 | D1 의 NONE 제외 제거(래더에도 하위 단계) | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines` |
| M11 | D1 비교 오류 갈래 제거(도달 불가 — 동등 예상) | `internal/exitpolicy/recovery.go` | **SURVIVED** | — |
| M12 | D2 의 양쪽 rung 미활성 조건 제거 | `internal/exitpolicy/recovery.go` | **CAUGHT** | `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines` |
| M13 | X1: 다음 목표 비교를 문자열 비교로(`return strings.Compare(at, bt), nil`) | `internal/exitpolicy/recovery.go` | **CAUGHT**(수리 전 SURVIVED) | `TestA220SameStageForwardTargetIsAForwardMove` |

## 판정 메모

- **M13(4.3 구현 리뷰 X1)**: 같은 하네스로 두 번 잼.
  - 수리 전 사본(`0b32c619b`, `mutation_ledger.py <wt> <scratch> 0b32c619b M13 m13-before`): **SURVIVED**. 대조군 GREEN, 선택 시험 전부 ok, 실패 0(`m13-before.log`). 시험 값이 모두 같은 자릿수였음.
  - 수리 뒤 사본(`b80ec5484`, 전체 판): **CAUGHT**. 원문은 `a220_same_stage_recovery_test.go:56: digit-boundary forward target 0 (9900 → 10080): source= err=exitpolicy: recovery candidates cross safety axes, want the recomputed candidate`.
  - 문자열 비교면 "10080" < "9900" 이라 전진을 후퇴로 읽음. 고점은 오르므로 엇갈림 판정이 되어 격리됨. 리뷰어 엔진 재현(진입 9000 · 저장 다음 목표 9900 → 재계산 10080 · BASELINE_BREACH_EXIT)에서는 saved_monotone 으로 손절 발의가 버려짐 — 리뷰어 실측, 이 원장에서는 재현하지 않음.

- **M9(시험 10 이 잡아야 함)**: 두 판 모두에서 잡힘 — 저널 `a220_forged_saved_line_test.go:69: … err=<nil> source=saved_monotone arm=suppressed_saved_monotone`(위조 line 이 저장 후보로 조용히 선택되고 손절 발의가 억제됨), 엔진 `a220_same_stage_recovery_test.go:278: forged saved line: quarantine active=false`(격리 0 · 경보 없음). design 이 요구한 「격리 0 · 경보 0 · 조용한 saved_monotone」 모양 그대로. 기존 `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` 도 함께 실패함.
- **M7(개정 상수)**: 시험 12 가 `price 72300: the revision-2 quarantine is still active` 로 잡음 — 개정 2 행이 재판정되지 않음.
- **M1 · M3(D1)**: 순수(1 · 2 · 3 · 6b · 8) · 엔진(9 · 11 · 12 의 72300 판)이 같이 잡음. 시험 12 의 72300 판이 M1 을 잰다는 r2 P3-6 전제가 맞음.
- **M2(빈 값 순서)**: 순수 시험 3 만 잡음 — 평가기 출력에서는 빈 다음 목표 쌍이 생기지 않는다는 design 시험 7 문장과 일치.
- **M4 · M6**: 시험 5 · 6 · 8 · 11b 와 a218 · a219 회귀 셋(`TestA218RatchetBreakevenStageCommitsWithoutTheFloor` · `TestA218RatchetPartialCrossingMatchesOff` · `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`)이 잡음 — BREAKEVEN 거부가 a218 D3 (b) 의 전제라는 design D2 근거와 일치.
- **M5(D2 제거)**: 시험 4 · 11(N2c) 이 잡음.
- **M8 · M10 · M12**: 시험 6 이 잡음(M8 은 a078 `TestEqualStageWithDifferentDerivedLinesIsStillRefused` 도).
- **M11 SURVIVED — 도달 불가 · 동등(design 시험 7 · r1 P3-3 예상과 같음)**: `compareRecoveryStage` 의 생산 호출은 `SelectRecoverySnapshot` L165 하나뿐(rg). 그 앞 B1(L142) · B3(L148) 의 `validateRecoverySnapshot` 이 두 후보의 비어 있지 않은 `NextTarget` 을 `positive()`(ratchet.go L592 — 해석 실패 · 0 이하 거부)로 먼저 검사함. D1 은 공백을 걷은 값을 같은 `positive()` 경로(`compareRecoveryDecimal`)로 다시 해석하므로, 선택기에 닿은 입력에서 이 비교는 오류를 낼 수 없음(공백만인 값은 검증 · D1 모두 빈 값으로 다룸). 갈래는 fail-closed 로 남김(지우지 않음).
