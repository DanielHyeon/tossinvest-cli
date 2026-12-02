# Function Logic Map: `Store.apply`

- Source: `internal/optimization/store.go` (706-920)
- Qualified: `Store.apply`
- Revision: `current`(편집 뒤 판, `source_sha256` eee4bf0c61630418…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 49 · returns 34 · calls 71
- Risk scan: `risk-pattern-report.md`

**역할.** 최적화 적용 capability 를 한 SQLite tx(`BeginTx(ctx, nil)` = modernc `begin` = DEFERRED) 안에서 검증하고 다음 스냅숏 · audit · application 행을 쓰고 commit. 읽기(후보 · 현재 스냅숏) → Replayed 조기 반환 → 대기 · 만료 · 확인 · CAS · 후보 검사 → CAS `UPDATE`(첫 쓰기) → insert 들 → commit.

**a216 편집.** 편집함(D2): 915 의 `tx.Commit` 을 `commitApply(tx, req.BeforeCommit, next)` 로 — 훅은 B48 뒤 · commit 앞, 오류면 defer rollback. Replayed(B13, 771)는 훅 앞에서 반환 — 훅 무접촉(시험 `TestA216RefusedAndReplayedAppliesNeverReachTheHook`).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req.Capability` | preview 가 발급한 opaque 토큰 | 브라우저 폼 · HTTP API | B1 · B4 · B11 → `ErrCapabilityInvalid` |
| `req.Confirmed` | risk 후보면 참 | 폼 `confirm=yes` | B19 → `ErrConfirmationRequired` |
| `actor` | 후보를 만든 actor 와 같음 | `Store.Apply`(s.actor) · `actorCommander.Apply` | B11 |
| 현재 스냅숏 | 후보 base 와 같은 버전 | `optimization_control` · `optimization_snapshots` | B20 · B42 · B43 → `ErrVersionConflict` |
| 시각 | notBefore ≤ now ≤ expires | `s.clock` | B17 · B18 |

불변식: (1) 상태 변경(쓰기)은 모든 검사(B1~B29) 통과 뒤에만 — 첫 쓰기는 877 의 CAS `UPDATE`. (2) DEFERRED tx 라 쓰기 잠금은 그 `UPDATE` 에서 잡히고 commit/rollback 까지 유지됨 — 그 사이(877~915)는 다른 연결의 쓰기가 막힘(busy_timeout 5s, store.go:113-120). 동시 적용의 패자는 B42(locked/busy) · B43 · B20 중 하나로 `ErrVersionConflict`(시험 `TestConcurrentCandidatesAcrossConnectionsHaveOneCASWinner`). (3) 같은 capability 재전송은 B13 에서 쓰기 없이 당시 결과를 돌려줌.

## Branches and early returns

Exact AST return positions: 710:3, 714:3, 728:4, 730:3, 734:3, 738:3, 742:3, 746:3, 750:3, 754:3, 760:3, 764:3, 769:4, 771:3, 778:3, 782:3, 785:3, 788:3, 791:3, 798:3, 801:3, 807:4, 820:4, 832:3, 855:3, 883:4, 885:3, 889:3, 892:3, 896:3, 907:4, 913:3, 917:3, 919:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 709:2` | capability 또는 actor 빈 값 | — | return(710) `ErrCapabilityInvalid` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B2 | `if at 713:2` | `BeginTx` 오류 | — | return(714) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B3 | `if at 725:2` | 후보 행 Scan 실패 | — | (B4 로) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B4 | `if at 727:3` | 행 없음 | — | return(728) `ErrCapabilityInvalid`(아니면 730 원 오류) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B5 | `if at 733:2` | changes JSON 깨짐 | — | return(734) `ErrCapabilityInvalid` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B6 | `if at 737:2` | evidence JSON 깨짐 | — | return(738) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B7 | `if at 741:2` | notBefore 파싱 실패 | — | return(742) | `TestApplyRejectsCorruptCandidateTimes` |
| B8 | `if at 745:2` | expires 파싱 실패 또는 notBefore 이후 아님 | — | return(746) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B9 | `if at 749:2` | createdAt 파싱 실패 | — | return(750) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B10 | `if at 752:2` | 저장된 0/1 플래그 이상 | — | return(754) | `TestApplyMACBindsCandidateIDRawPayloadAndReplayIntegers` |
| B11 | `if at 759:2` | actor 불일치 또는 payload MAC 불일치 | — | return(760) `ErrCapabilityInvalid` | `TestApplyFailsClosedForTamperedCandidateMetadata` · `TestApplyMACBindsCandidateIDRawPayloadAndReplayIntegers` 외 5 |
| B12 | `if at 763:2` | 현재 스냅숏 읽기 실패 | — | return(764) | `TestControlPointerRollbackTamperFailsReadPreviewAndApply` |
| B13 | `if at 766:2` | **이미 적용된 capability(Replayed)** — 만료 · 확인 · CAS 검사 전 | 읽기 tx commit | return(771) `Replayed: true`(스냅숏 읽기 실패면 769) — **a216 훅이 닿으면 안 되는 갈래** | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` · `TestAppliedSnapshotAndConsumedCapabilitySurviveProcessReopen` 외 2 |
| B14 | `if at 768:3` | Replayed 스냅숏 읽기 실패 | — | return(769) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B15 | `if at 774:2` | risk 후보 | expectedNotBefore += riskWait | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 22 |
| B16 | `if at 777:2` | notBefore · expires 가 생성 규칙과 다름 | — | return(778) `ErrCapabilityInvalid` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B17 | `if at 781:2` | 3초 대기 전 | — | return(782) `ErrCapabilityTooEarly` | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` · `TestApplyIsVersionBoundOneShotCASAndAppendOnly` |
| B18 | `if at 784:2` | 만료 | — | return(785) `ErrCapabilityExpired` | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` |
| B19 | `if at 787:2` | risk 인데 미확인 | — | return(788) `ErrConfirmationRequired` | `TestA216RefusedAndReplayedAppliesNeverReachTheHook` · `TestApplyIsVersionBoundOneShotCASAndAppendOnly` |
| B20 | `if at 790:2` | CAS: 현재 버전 ≠ 후보 base | — | return(791) `ErrVersionConflict` | `TestRollbackPreviewAndConflictRecoveryUseTheSameActor` |
| B21 | `if at 796:2` | 카테고리 · 출처 · 사유 무효 | — | return(798) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B22 | `if at 800:2` | 변경 0 | — | return(801) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B23 | `if at 803:2` | evidence 출처 후보 | 현재 evidence 다시 읽음 | — | `TestEvidenceBackedApplyRevalidatesCurrentEvidenceBeforeMutation` |
| B24 | `if at 805:3` | evidence 가 바뀌었거나 불완전 | — | return(807) `ErrInsufficientEvidence` | `TestEvidenceBackedApplyRevalidatesCurrentEvidenceBeforeMutation` |
| B25 | `range at 812:2` | 변경 검증 순회 | seen 갱신 | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B26 | `if at 816:3` | 중복 · 미등록 · 카테고리 · 읽기전용 · before≠현재 desired · timing/safety 불일치 · option 무효 | — | return(820) `ErrCapabilityInvalid` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B27 | `if at 823:3` | safety ≠ neutral | riskDerived | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B28 | `if at 826:3` | next-engine-start · new-position-only | restartDerived | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B29 | `if at 830:2` | 유도한 risk/restart/entry 가 저장값과 다름 | — | return(832) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B30 | `range at 836:2` | 다음 desired/effective 조립 순회 | — | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B31 | `if at 840:3` | rollback 으로 미승인 복귀 | desired 에서 키 삭제 | — | `TestRollbackCreatesANewVersionAndNeverRewritesHistory` |
| B32 | `else at 842:10` | 그 밖의 변경 | `desired[key] = after` | — | `TestApplyIsVersionBoundOneShotCASAndAppendOnly`(블록 경계상 커버리지 도구는 다음 문장 블록으로 셈 — 일반 적용은 늘 이 갈래) |
| B33 | `if at 845:3` | immediate · neutral 키 | effective 도 갱신 | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B34 | `if at 846:4` | 그 키가 rollback 미승인 복귀이고 effective 기본이 값 아님 | effective 에서 삭제 | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B35 | `else at 848:11` | 그 밖 | `effective[key] = after` | — | 시험 없음(B33 본문을 실행한 시험 0 — 등록 키가 contextual 뿐) |
| B36 | `if at 854:2` | audit ID 생성 실패 | — | return(855) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B37 | `if at 862:2` | risk 후보 | manifest digest 비움 · EffectiveEntry false | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B38 | `range at 867:2` | immediate+neutral 전부인지 순회 | — | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B39 | `if at 868:3` | 하나라도 아님 | allImmediateNeutral=false, break | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B40 | `if at 873:2` | 전부 immediate+neutral | EffectiveVersion = Version | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B41 | `if at 881:2` | CAS `UPDATE optimization_control` 오류(**첫 쓰기 — 여기서 쓰기 잠금을 잡음**) | — | (B42 로) 아니면 return(885) | `TestA216HookRunsInsideTheWriteLock` · `TestConcurrentCandidatesAcrossConnectionsHaveOneCASWinner` |
| B42 | `if at 882:3` | 오류 문구에 locked/busy | — | return(883) `ErrVersionConflict` | `TestA216HookRunsInsideTheWriteLock` · `TestConcurrentCandidatesAcrossConnectionsHaveOneCASWinner` |
| B43 | `if at 888:2` | 영향 행 ≠ 1 | — | return(889) `ErrVersionConflict` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B44 | `if at 891:2` | 스냅숏 insert 실패 | — | return(892) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B45 | `if at 895:2` | audit id 조회 실패 | — | return(896) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B46 | `range at 898:2` | audit 행 순회 | optimization_audit insert | — | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` 외 21 |
| B47 | `if at 902:3` | audit insert 실패 | — | return(907) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B48 | `if at 911:2` | application insert 실패 | — | return(913) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/store.apply.json`) |
| B49 | `if at 916:2` | `commitApply`(a216_before_commit.go) 실패 — 훅 오류 = `ErrExternalCommitFailed`, 훅 뒤 commit 실패 = `ErrCommitAfterExternal`, 훅 없으면 원 commit 오류 | 훅(config 저장) → commit — 쓰기 잠금 안 | return(917)(성공이면 919) | `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216HookErrorRollsBackAsExternalCommitFailed` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `s.db.BeginTx(ctx, nil)` | DEFERRED tx(modernc v1.54.0 `tx.go:22-25` — `_txlock` 없으면 `begin`) | 오류 = B2 | AST 712 |
| `verifyCandidatePayloadMAC` | 후보 위변조 검사 | 거짓 = B11 | AST 759 |
| `s.currentSnapshot(ctx, tx)` · `s.snapshot` | 현재 · Replayed 스냅숏 | 오류 그대로 | AST 762 · 767 |
| `s.readEvidence` | evidence 출처 재검증(tx 밖 provider) | B24 | AST 804 |
| `tx.ExecContext(UPDATE optimization_control …)` | CAS 포인터 이동 = **첫 쓰기 · 쓰기 잠금** | locked/busy = 충돌(B42) | AST 877 |
| `insertSnapshot` · audit · application insert | append-only 행 | 오류 = 반환(rollback) | AST 891 · 902 · 911 |
| `commitApply` | 훅 → commit(a216_before_commit.go) | 오류 = B49 반환(두 오류 구분) | AST 916 |

## State mutations and fallbacks

- 쓰기: `optimization_control`(CAS) · `optimization_snapshots` · `optimization_audit` · `optimization_applications` — 한 tx. 오류 반환은 전부 `defer tx.Rollback()`(713 뒤)으로 되돌림.
- 파일 · config · 엔진 쓰기 0(현재). a216 뒤에는 훅이 config 파일을 씀 — tx 가 쓰기 잠금을 쥔 동안.

## Safety conclusion

- Safe edit boundary: B48 뒤 · B49 앞에 훅 호출 하나와 그 오류 반환. 검사 · 쓰기 순서 · Replayed 갈래 무변경.
- High-risk impact: yes(공통 익절 정책이 config 에 닿는 유일 경로의 원자성). 잠금 순서는 SQLite 쓰기 잠금 → config flock(`acquireConfigLock`) 한 방향 — 역순 경로 없음(adoption 저장은 flock 만).
- 남는 창: 훅 성공 뒤 B49 commit 실패 — config 는 바뀌고 스냅숏은 롤백(design D2 수용).
