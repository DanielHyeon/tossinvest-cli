# Branch Test Map: `Store.apply`

- Source: `internal/optimization/store.go` (706-920) — 편집 뒤 판. AST branches 49.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 709:2` | capability 또는 actor 빈 값 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B2 | `if at 713:2` | `BeginTx` 오류 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B3 | `if at 725:2` | 후보 행 Scan 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B4 | `if at 727:3` | 행 없음 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B5 | `if at 733:2` | changes JSON 깨짐 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B6 | `if at 737:2` | evidence JSON 깨짐 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B7 | `if at 741:2` | notBefore 파싱 실패 | `TestApplyRejectsCorruptCandidateTimes` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B8 | `if at 745:2` | expires 파싱 실패 또는 notBefore 이후 아님 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B9 | `if at 749:2` | createdAt 파싱 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B10 | `if at 752:2` | 저장된 0/1 플래그 이상 | `TestApplyMACBindsCandidateIDRawPayloadAndReplayIntegers` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B11 | `if at 759:2` | actor 불일치 또는 payload MAC 불일치 | `TestApplyFailsClosedForTamperedCandidateMetadata` · `TestApplyMACBindsCandidateIDRawPayloadAndReplayIntegers` 외 5 | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B12 | `if at 763:2` | 현재 스냅숏 읽기 실패 | `TestControlPointerRollbackTamperFailsReadPreviewAndApply` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B13 | `if at 766:2` | **이미 적용된 capability(Replayed)** — 만료 · 확인 · CAS 검사 전 | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` · `TestAppliedSnapshotAndConsumedCapabilitySurviveProcessReopen` 외 2 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B14 | `if at 768:3` | Replayed 스냅숏 읽기 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B15 | `if at 774:2` | risk 후보 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 22 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B16 | `if at 777:2` | notBefore · expires 가 생성 규칙과 다름 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B17 | `if at 781:2` | 3초 대기 전 | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` · `TestApplyIsVersionBoundOneShotCASAndAppendOnly` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B18 | `if at 784:2` | 만료 | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B19 | `if at 787:2` | risk 인데 미확인 | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` · `TestApplyIsVersionBoundOneShotCASAndAppendOnly` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B20 | `if at 790:2` | CAS: 현재 버전 ≠ 후보 base | `TestRollbackPreviewAndConflictRecoveryUseTheSameActor` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B21 | `if at 796:2` | 카테고리 · 출처 · 사유 무효 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B22 | `if at 800:2` | 변경 0 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B23 | `if at 803:2` | evidence 출처 후보 | `TestEvidenceBackedApplyRevalidatesCurrentEvidenceBeforeMutation` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B24 | `if at 805:3` | evidence 가 바뀌었거나 불완전 | `TestEvidenceBackedApplyRevalidatesCurrentEvidenceBeforeMutation` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B25 | `range at 812:2` | 변경 검증 순회 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B26 | `if at 816:3` | 중복 · 미등록 · 카테고리 · 읽기전용 · before≠현재 desired · timing/safety 불일치 · option 무효 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B27 | `if at 823:3` | safety ≠ neutral | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B28 | `if at 826:3` | next-engine-start · new-position-only | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B29 | `if at 830:2` | 유도한 risk/restart/entry 가 저장값과 다름 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B30 | `range at 836:2` | 다음 desired/effective 조립 순회 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B31 | `if at 840:3` | rollback 으로 미승인 복귀 | `TestRollbackCreatesANewVersionAndNeverRewritesHistory` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B32 | `else at 842:10` | 그 밖의 변경 | `TestApplyIsVersionBoundOneShotCASAndAppendOnly`(블록 경계상 커버리지 도구는 다음 문장 블록으로 셈 — 일반 적용은 늘 이 갈래) | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B33 | `if at 845:3` | immediate · neutral 키 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B34 | `if at 846:4` | 그 키가 rollback 미승인 복귀이고 effective 기본이 값 아님 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B35 | `else at 848:11` | 그 밖 | 시험 없음(B33 본문을 실행한 시험 0 — 등록 키가 contextual 뿐) | — | — |
| B36 | `if at 854:2` | audit ID 생성 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B37 | `if at 862:2` | risk 후보 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B38 | `range at 867:2` | immediate+neutral 전부인지 순회 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B39 | `if at 868:3` | 하나라도 아님 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B40 | `if at 873:2` | 전부 immediate+neutral | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B41 | `if at 881:2` | CAS `UPDATE optimization_control` 오류(**첫 쓰기 — 여기서 쓰기 잠금을 잡음**) | `TestA216HookRunsInsideTheWriteLock` · `TestConcurrentCandidatesAcrossConnectionsHaveOneCASWinner` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B42 | `if at 882:3` | 오류 문구에 locked/busy | `TestA216HookRunsInsideTheWriteLock` · `TestConcurrentCandidatesAcrossConnectionsHaveOneCASWinner` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B43 | `if at 888:2` | 영향 행 ≠ 1 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B44 | `if at 891:2` | 스냅숏 insert 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B45 | `if at 895:2` | audit id 조회 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B46 | `range at 898:2` | audit 행 순회 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B47 | `if at 902:3` | audit insert 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B48 | `if at 911:2` | application insert 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) | — | — |
| B49 | `if at 916:2` | `commitApply`(a216_before_commit.go) 실패 — 훅 오류 = `ErrExternalCommitFailed`, 훅 뒤 commit 실패 = `ErrCommitAfterExternal`, 훅 없으면 원 commit 오류 | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
