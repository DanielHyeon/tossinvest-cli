# a225 4.1 변이 원장

- 대상 HEAD: `08bf2dd1e589ca7f5c8e1b7c0f45d1861378ac41`(origin/main 1f1a82fa0 병합 f46b7d90a 뒤). 하네스 `analysis/harness/mutation_ledger.py`, 원문 `ledger.json` · `ledger.log`.
- 선택 시험: `-run '^(TestA225|TestA087SubmitUsesOneChoice|TestA092ExitObserverGetsRecordOnly|TestA197|TestA129|TestA091|TestA221)' -skip '^TestA225EvidenceOpsQueries$'` ./internal/app/engine/(GOFLAGS 없음). 사본(git archive) 위에서 변이 하나씩, 무변이 대조군 GREEN 확인 뒤 시작, 실제 worktree 대상 파일 sha 시작 · 끝 같음.

| id | 변이 | 파일 | 판정 | 잡은 시험(일부) |
|---|---|---|---|---|
| M1 | 확정 거절 검사 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225RefusalsOutsideTheOpenConditionReadNothing`, `TestA225TheQueueOpensOnlyOnAProtectiveDispatchRejection` |
| M2 | 사유 일치 → 불일치(인증 · 반대 미체결 사유에 열림) | `a225_sellable_cap.go` | CAUGHT | `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129GAFailingOrPanickingLoggerDoesNotStopTheExit`, `TestA225TheQueueOpensOnlyOnAProtectiveDispatchRejection` |
| M3a | 열 조건의 isProtective 제거(익절 거절에 열림) | `a225_sellable_cap.go` | CAUGHT | `TestA225TheQueueOpensOnlyOnAProtectiveDispatchRejection` |
| M3b | 상한의 isProtective 제거(익절에 상한) | `a225_sellable_cap.go` | CAUGHT | `TestA225ATakeProfitConsumesTheMemoryButIsNotCapped` |
| M4 | min 삭제 — 매도가능 ≥ 판정 수량이어도 판독값 그대로(cmp 를 남겨 빌드 유지: -1/0/1 이라 `> 1` 은 늘 거짓) | `a225_sellable_cap.go` | BUILD_FAILED → r2 CAUGHT | `TestA225TheCapKeepsTheJudgedQuantityOutsideItsRule`, `TestA225TheCapOnlyLowersAndNeverZeroes` |
| M5 | 1 ≤ 하한 삭제(0 을 기억 — 0 주 억제) | `a225_sellable_cap.go` | CAUGHT | `TestA225TheCapOnlyLowersAndNeverZeroes` |
| M6 | floor 삭제(소수 판독값을 그대로 — 문자열화에서 반올림) | `a225_sellable_cap.go` | CAUGHT | `TestA225TheCapOnlyLowersAndNeverZeroes` |
| M7 | 10 초 낡음 검사 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225AMemoryOlderThanTenSecondsIsNotUsed`, `TestA225FreshnessIsMeasuredFromTheReadRequest`, `TestA225TheCapKeepsTheJudgedQuantityOutsideItsRule` |
| M8 | 세대 검사 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225TheCapKeepsTheJudgedQuantityOutsideItsRule` |
| M10 | 한 번 쓰기 삭제(submit 이 기억을 지우지 않음) | `a225_sellable_cap.go` | CAUGHT | `TestA225ATakeProfitConsumesTheMemoryButIsNotCapped`, `TestA225TheCapKeepsTheJudgedQuantityOutsideItsRule`, `TestA225TheCapUsesTheMemoryOnce` |
| M11 | 판독 전 원장 재확인 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225APositionClosedBeforeItsTurnIsNotRead` |
| M12 | 주기당 한 포지션 → 대기열 전부 판독 | `a225_sellable_cap.go` | CAUGHT | `TestA225OneReadPerCycleAcrossRefusedPositions` |
| M13 | 재판독 간격(10 초) 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225AFailedReadLeavesTheNextStopWhole`, `TestA225AMissingOrPanickingReaderIsAFailedRead`, `TestA225AResubmissionBeforeTheReadClearsTheQueue` |
| M14 | a197 판독 주기 건너뛰기 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225AnA197ReadCycleDefersTheSellableRead` |
| M15 | 판독을 submit 거절 갈래 안으로(판정 경로 브로커 호출) | `exitloop.go` | CAUGHT | `TestA225ALedgerSellRefusalGoesOutWithinSellableNextCycle`, `TestA225AMemoryOlderThanTenSecondsIsNotUsed`, `TestA225AResubmissionBeforeTheReadClearsTheQueue` 외 5 |
| M16 | 상한을 IssueReduction 뒤로 | `exitloop.go` | CAUGHT | `TestA225AStopRefusedOverAnAppSellGoesOutWithinSellableNextCycle`, `TestA225TheCapSitsAfterTheFloorAndBeforeTheGuardian` |
| M17 | 단계를 로거 조기 반환 뒤로 | `exit_order_log.go` | CAUGHT | `TestA225ALedgerSellRefusalGoesOutWithinSellableNextCycle`, `TestA225TheStageRunsAfterA197AndBeforeTheLoggerReturn`, `TestA225TheStageRunsWithoutTheExitOrderLog` |
| M18 | 공유 retrier 사용(exit 기록 전용 사본 대신) | `exitwiring.go` | CAUGHT | `TestA092ExitObserverGetsRecordOnlyAlertPaths`, `TestA225ProductionWiringFillsTheSellableReader` |
| M19a | 판독 시한 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225TheReadGoesThroughTheRetrierUnderADeadline`, `TestA225TheReadIsCutWithinItsDeadline` |
| M19b | 판독 시한 확대(1.5 s → 8 s) | `a225_sellable_cap.go` | CAUGHT | `TestA225TheReadGoesThroughTheRetrierUnderADeadline`, `TestA225TheReadIsCutWithinItsDeadline` |
| M20a | 신선도 기준을 판독 완료 시각으로 | `a225_sellable_cap.go` | CAUGHT | `TestA225FreshnessIsMeasuredFromTheReadRequest` |
| M20b | 신선도 기준을 FetchedAt 으로 | `a225_sellable_cap.go` | CAUGHT | `TestA225FreshnessIsMeasuredFromTheReadRequest` |
| M21 | 단계 recover 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225AMissingOrPanickingReaderIsAFailedRead` |
| M22 | 다음 주기 검사 삭제(단계 앞 기억 정리 삭제) | `a225_sellable_cap.go` | CAUGHT | `TestA225AMemoryNotUsedInTheNextCycleExpires` |
| M23 | 확정 하한 적용 제출에도 a225 상한 사용 | `a225_sellable_cap.go` | CAUGHT | `TestA225TheCapKeepsTheJudgedQuantityOutsideItsRule`, `TestA225TheConfirmedFloorWinsOverTheSellableCap` |
| M24 | submit 재도달 시 대기열 지움 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225AResubmissionBeforeTheReadClearsTheQueue` |
| N1 | 상한 제출의 capped 표시 삭제(a129 줄 · 확정 로그) | `a225_sellable_cap.go` | CAUGHT | `TestA225AStopRefusedOverAnAppSellGoesOutWithinSellableNextCycle`, `TestA225TheCapUsesTheMemoryOnce` |
| N2 | 가장 오래 안 읽은 것 먼저 → 대기열 첫 항목 | `a225_sellable_cap.go` | SURVIVED → r2 CAUGHT | `TestA225TheLongestUnreadPositionIsReadFirst` |
| N3 | applyFloor 의 「하한 ≥ 수량」 갈래가 applies=false 를 돌려줌 | `exitloop.go` | CAUGHT | `TestA225TheConfirmedFloorWinsOverTheSellableCap` |

- r2(`ledger-r2.json` · `.log`, HEAD `22f725e253a1b57254897fe2c0394eaf02483cba`): M4 은 1차에서 `cmp` 미사용으로 빌드 실패(변이 결함) — `cmp > 1`(늘 거짓)로 다시 만들어 재실행. N2 는 1차 SURVIVED — 가장 오래 안 읽은 포지션 먼저 고르기를 재는 시험이 없었음 → `TestA225TheLongestUnreadPositionIsReadFirst` 추가(22f725e25) 뒤 재실행. r2 의 차이는 시험 파일 · 하네스뿐(생산 diff 0)이라 나머지 1차 판정은 그대로임.

| id | 변이 | 파일 | 판정 | 잡은 시험(일부) |
|---|---|---|---|---|
| M9 | 판독 실패 시 직전 기억 유지 | `a225_sellable_cap.go` | 실행 안 함 — 동등 변이 | — |

## M9 동등 사유

판독이 실패하는 단계에 그 포지션의 「유효한 직전 기억」 이 남아 있는 도달 가능한 상태가 없음: ① 주기 끝 단계는 판독 전에 그 앞의 기억을 모두 지움(M22 자리 — 만료 warn), ② 판독한 항목은 대기열에서 빠지고 같은 포지션은 10 초(`sellableRereadGap`) 안에 다시 읽히지 않음, ③ 기억은 판독한 주기의 바로 다음 주기 ∧ 요청 뒤 10 초까지만 유효함. 그래서 「실패 시 직전 기억 유지」 와 「실패 시 기억 없음」 은 같은 행동임 — 변이를 만들 자리(실패 갈래가 기억을 지우는 코드)가 없음. 같은 성질은 M22(정리 삭제) 가 잼.


## r3 — 리뷰 r1 수리 변이(`ledger-r3.json` · `.log`, HEAD `3edf89c6a7fb436978394b8af8b04cbff2809584`)

| id | 변이 | 파일 | 판정 | 잡은 시험 |
|---|---|---|---|---|
| R1 | 리뷰 r1 P1-1 — a225 줄을 대기열 대신 동기로 씀(submit 안 · Place 앞) | `a225_sellable_cap.go` | CAUGHT | `TestA225TheSubmitPathLinesAreWrittenAfterThePlace` |
| R2 | 리뷰 r1 P2-1 — 줄 쓰기의 recover 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225APanickingSinkDoesNotStopTheStop`, `TestA225APanickingSinkStaysInsideTheStage` |

## r4 — gstack 리뷰 수리 변이(`ledger-r4.json` · `.log`, HEAD `9f7ce8a90f4e3707ce8cc1a84c45a6a7ac6fee57`)

| id | 변이 | 파일 | 판정 | 잡은 시험 |
|---|---|---|---|---|
| G1 | gstack P3-A — 판독 성공 시 expired 래치 해제 삭제 | `a225_sellable_cap.go` | CAUGHT | `TestA225EveryUnusedExpiryIsCounted` |
