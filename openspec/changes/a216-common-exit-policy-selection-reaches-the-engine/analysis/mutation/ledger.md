# a216 변이 원장 — rev `5cdeb67129a55ec0a6842ad80c45d98538d26f0c`, 사본 `/home/daniel/tossos-work/.a216-mut-322008`(pid 322008), go `go version go1.26.5 linux/amd64`

## 무변이 대조군

| 패키지 | -run | 결과 |
|---|---|---|
| `./internal/app/engine` | `^TestA216RuntimeReportsTheStartupCommonPolicyAsKnown$` | GREEN |
| `./internal/console` | `^TestA216(ApplySavesTheConfigExactlyOnce|RollbackSavesTheEmptyValue)$` | GREEN |
| `./internal/console` | `^TestA216(NoticesFollowThePairwiseTruthTable|UnknownAndRejectedValuesNeverDriveANotice)$` | GREEN |
| `./internal/console` | `^TestA216ApplySavesTheConfigExactlyOnce$` | GREEN |
| `./internal/console` | `^TestA216CanceledRequestStillCommitsTheSavedApply$` | GREEN |
| `./internal/console` | `^TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved$` | GREEN |
| `./internal/console` | `^TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice$` | GREEN |
| `./internal/console` | `^TestA216NoticesFollowThePairwiseTruthTable$` | GREEN |
| `./internal/console` | `^TestA216PreviewShowsTheRealBeforeAndFloorOnly$` | GREEN |
| `./internal/console` | `^TestA216RefusedAndReplayedAppliesNeverSave$` | GREEN |
| `./internal/console` | `^TestA216SaveFailureFailsTheApplyWith500$` | GREEN |
| `./internal/console` | `^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$` | GREEN |
| `./internal/console` | `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | GREEN |
| `./internal/console` | `^TestA216UnwiredSeamAppliesAndSaysItDidNotReachTheEngine$` | GREEN |
| `./internal/optimization` | `^TestA216CommitFailureAfterTheHookIsCommitAfterExternal$` | GREEN |
| `./internal/optimization` | `^TestA216HookErrorRollsBackAsExternalCommitFailed$` | GREEN |
| `./internal/optimization` | `^TestA216HookRunsInsideTheWriteLock$` | GREEN |
| `./internal/optimization` | `^TestA216HookRunsOnceWithTheResultSnapshot$` | GREEN |
| `./internal/optimization` | `^TestA216RefusedAndReplayedAppliesNeverReachTheHook$` | GREEN |

## 변이

| ID | 설계 출처 | 파일 | 닿음(원문 1회) | 대상 시험 | 결과 | 기대 | 원복 sha |
|---|---|---|---|---|---|---|---|
| M1 | §4 훅 호출 삭제 | `internal/optimization/a216_before_commit.go` | 예 | `./internal/optimization` `^TestA216HookRunsOnceWithTheResultSnapshot$`<br>`./internal/console` `^TestA216ApplySavesTheConfigExactlyOnce$` | **CAUGHT** | CAUGHT | 같음 |
| M2 | §4 훅을 Replayed 갈래 앞으로 | `internal/optimization/store.go` | 예 | `./internal/optimization` `^TestA216RefusedAndReplayedAppliesNeverReachTheHook$`<br>`./internal/console` `^TestA216RefusedAndReplayedAppliesNeverSave$` | **CAUGHT** | CAUGHT | 같음 |
| M3 | §4 훅 오류 무시(commit 강행) | `internal/optimization/a216_before_commit.go` | 예 | `./internal/optimization` `^TestA216HookErrorRollsBackAsExternalCommitFailed$`<br>`./internal/console` `^TestA216SaveFailureFailsTheApplyWith500$` | **CAUGHT** | CAUGHT | 같음 |
| M4 | §4 훅을 검사 앞으로 | `internal/optimization/store.go` | 예 | `./internal/optimization` `^TestA216RefusedAndReplayedAppliesNeverReachTheHook$`<br>`./internal/console` `^TestA216RefusedAndReplayedAppliesNeverSave$` | **CAUGHT** | CAUGHT | 같음 |
| M4b | §4b 훅을 검사 뒤 · CAS UPDATE(첫 쓰기) 앞으로 | `internal/optimization/store.go` | 예 | `./internal/optimization` `^TestA216HookRunsInsideTheWriteLock$` | **CAUGHT** | CAUGHT | 같음 |
| M5a | §4 trim 삭제(config 읽기) | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$` | **CAUGHT** | CAUGHT | 같음 |
| M5b | §4 trim 삭제(훅 인자) | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216(ApplySavesTheConfigExactlyOnce|RollbackSavesTheEmptyValue)$` | **SURVIVED** | SURVIVED-EXPECTED | 같음 |
| M6 | §4 선택 표시를 스냅숏 우선으로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$` | **CAUGHT** | CAUGHT | 같음 |
| M7 | §4 버튼 비활성을 config 기준으로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$` | **CAUGHT** | CAUGHT | 같음 |
| M8 | §4 Known 무시 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| M8b | D5 Runtime 의 Known 미채움 | `internal/app/engine/position_policy_command.go` | 예 | `./internal/app/engine` `^TestA216RuntimeReportsTheStartupCommonPolicyAsKnown$` | **CAUGHT** | CAUGHT | 같음 |
| M9 | §4 floor-only 표시를 고정값으로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216PreviewShowsTheRealBeforeAndFloorOnly$` | **CAUGHT** | CAUGHT | 같음 |
| M10 | §4b floor-only 를 before 로 판정 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216PreviewShowsTheRealBeforeAndFloorOnly$` | **CAUGHT** | CAUGHT | 같음 |
| M11 | §4b preview 실제 before 를 스냅숏 값으로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216PreviewShowsTheRealBeforeAndFloorOnly$` | **CAUGHT** | CAUGHT | 같음 |
| M12 | §4b Replayed 안내 문구 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216RefusedAndReplayedAppliesNeverSave$` | **CAUGHT** | CAUGHT | 같음 |
| M13 | D2 seam nil 안내 삭제 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216UnwiredSeamAppliesAndSaysItDidNotReachTheEngine$` | **CAUGHT** | CAUGHT | 같음 |
| M14 | D2 commit-after 를 hook-failed 와 섞음 | `internal/optimization/a216_before_commit.go` | 예 | `./internal/optimization` `^TestA216CommitFailureAfterTheHookIsCommitAfterExternal$`<br>`./internal/console` `^TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved$` | **CAUGHT** | CAUGHT | 같음 |
| M15 | D3 쌍 단위 안내 — config≠엔진 비교에서 모름 무시 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| R1 | 리뷰 P2-2 · X1(추정) 이력 읽기 실패를 알려진 빈 값으로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice$` | **CAUGHT** | CAUGHT | 같음 |
| R2 | 리뷰 P1-1 · X2/X7/X9/X10(추정) 빈 ID 행 값을 대체값 아닌 글로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216(NoticesFollowThePairwiseTruthTable|UnknownAndRejectedValuesNeverDriveANotice)$` | **CAUGHT** | CAUGHT | 같음 |
| R3 | 리뷰 P1-1 · 「알 수 없음」 사유 누락 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| R4 | 리뷰 P1-1 · config Load 오류를 빈 config(RATCHET)로 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| R5 | 리뷰 P1-1 · 설정 요약이 config 모름을 「미지정」으로 | `internal/console/settings_tabs.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| R6 | 리뷰 P2-2 · X4(추정) floor-only 가 거부된 config 값으로 판정 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| R7 | 리뷰 P2-2 · X5(추정) 설정 요약이 거부를 선택처럼 | `internal/console/settings_tabs.go` | 예 | `./internal/console` `^TestA216UnknownAndRejectedValuesNeverDriveANotice$` | **CAUGHT** | CAUGHT | 같음 |
| R8 | 리뷰 P2-1 · WithoutCancel 제거 | `internal/console/optimization.go` | 예 | `./internal/console` `^TestA216CanceledRequestStillCommitsTheSavedApply$` | **CAUGHT** | CAUGHT | 같음 |
| R9 | 리뷰 P2-4 · 비활성 이유 글 제거 | `internal/console/templates_optimization.go` | 예 | `./internal/console` `^TestA216TilesSelectTheConfigAndDisableTheHistoryChoice$` | **CAUGHT** | CAUGHT | 같음 |
| R10 | 리뷰 P1-1 · 다음 기동 값 행에 엔진 값 | `internal/console/a216_common_policy.go` | 예 | `./internal/console` `^TestA216NoticesFollowThePairwiseTruthTable$` | **CAUGHT** | CAUGHT | 같음 |

## 판정 요약 (구현자, 2026-12-02 — 구현 적대 리뷰 1회차 처분 뒤 재실행, rev 5cdeb6712)

- 변이 28 개(M 18 + R 10) 중 CAUGHT 27, SURVIVED 1(M5b — 기대대로). 잡힌 27 은 모두 **단언**으로 실패(`*.out.txt` 컴파일 실패 0). 무변이 대조군 GREEN, 원복 sha 전부 「같음」, pid 사본 · 전용 GOCACHE 는 끝에서 지움.
- **M5b SURVIVED 사유**(앞 판과 같음): 훅 인자의 trim 은 실제 Store 로 닿지 않음 — store desired 는 `ValidateOption` 을 지난 등록 option ID. issues I11.
- R1~R10 은 구현 적대 리뷰 1회차 처분(review.md §4)을 따라 추가함. 리뷰어의 X 번호 변이 정의는 이 저장소에 없어, 처분 문구가 가리키는 결함을 내는 변이로 다시 정의하고 대응은 「추정」으로 적음: R1 ↔ X1(이력 Read 실패), R6 ↔ X4 · R7 ↔ X5(거부 config + 편입 배선), R2 · R3 · R4 · R5 · R10 ↔ X2 · X7 · X9 · X10(행 값 · 모름 사유 · Load 오류 · 요약), R8 = P2-1(WithoutCancel 제거), R9 = P2-4(비활성 이유 글 제거).
- 앞 판(rev 17704ecfb)의 M1~M15 결과는 이 판에서 그대로 재현됨.
