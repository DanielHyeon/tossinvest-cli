# a216 변이 원장 — rev `17704ecfb9d1cd0a16b339d89bf2e16d8c26a9ce`, 사본 `/home/daniel/tossos-work/.a216-mut-159400`(pid 159400), go `go version go1.26.5 linux/amd64`

## 무변이 대조군

| 패키지 | -run | 결과 |
|---|---|---|
| `./internal/app/engine` | `^TestA216RuntimeReportsTheStartupCommonPolicyAsKnown$` | GREEN |
| `./internal/console` | `^TestA216(ApplySavesTheConfigExactlyOnce|RollbackSavesTheEmptyValue)$` | GREEN |
| `./internal/console` | `^TestA216ApplySavesTheConfigExactlyOnce$` | GREEN |
| `./internal/console` | `^TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved$` | GREEN |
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

## 판정 요약 (구현자, 2026-12-02)

- 변이 18 개 중 CAUGHT 17, SURVIVED 1(M5b — 기대대로). 잡힌 17 은 모두 **단언**으로 실패(`M*.out.txt` 에 컴파일 실패 0 — `grep 'build failed|undefined'` 0).
- 원복은 변이마다 sha256 대조 「같음」. 사본은 끝에서 지움(pid 사본 · 전용 GOCACHE).
- **M5b SURVIVED 사유**: 훅 인자의 `strings.TrimSpace` 는 실제 Store 로 닿지 않는다 — store 의 결과 desired 는 `ValidateOption`(preview B11)을 지난 등록 option ID 라 공백이 들 수 없다. 방어적 trim 으로 남기고 issues I11 에 기록. 읽기 쪽 trim(M5a)은 시험 7 이 잡는다.
- M4b 는 design §4b 의 결정적 시험(5b)이 잡았다: 훅을 CAS UPDATE 앞으로 옮기면 훅 안의 둘째 적용이 먼저 쓰기 잠금을 잡아 성공하고, 바깥 적용이 `settings version conflict` 로 진다.
