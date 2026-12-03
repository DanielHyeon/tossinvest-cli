# a218 4.1 — 변이 원장

- 하네스 `harness.py`(사본 전용: git archive HEAD → pid 디렉터리, 닿음 확인 = 자리마다 정확히 1 회, 무변이 대조군 GREEN 뒤, 한 번에 하나, 복원 sha 단언, 끝에 실제 작업 트리의 internal · cmd 트리/상태 불변 단언), 목록 `mutants.py`.
- 1차 전체 실행: HEAD `5efe712d5` — `ledger.json` · `run.log`(대조군 원문 · 변이별 출력 꼬리). M08b: `ledger-M08b.json` · `run-M08b.log`.
- 시험 명령: engine `go test -count=1 -tags tossos_testseams -run 'TestA218|TestA150|TestA163' ./internal/app/engine`, journal `-run TestA218 ./internal/journal`.
- 첫 시도(HEAD 5f7fc848a)에서 M04 「floor < quote 제거」 가 **SURVIVED** — 루프 수준에서는 하한 ≥ 관측가가 돌파 발의를 만들고 D3 (a) 가 그 주기를 OFF 로 되돌려 결과가 같았음(우연이 지키는 안전). 함수 수준 단언을 더해(커밋 5efe712d5) 다시 돌린 것이 아래 표.

| ID | 변이 | 판정 | 잡은 시험(첫 줄) · 비고 |
|---|---|---|---|
| M01 | 트리거 경계 ≥ → > | CAUGHT | `TestA218TriggerBoundaryRaisesToTheBreakEven` |
| M02 | watermark 에서 관측가 빼기(저장 고점만) | CAUGHT | `TestA218EngineEntryProtectionStaysMatchedAfterTheFloor` |
| M03 | armed 를 관측가 기준으로 | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| M04 | floor < quote 조건 제거 | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| M05 | floor > baseline 조건 제거 | CAUGHT | `TestA218FloorStaysBelowTheQuoteAndNeverFalls` |
| M06 | floorExpectedState(울타리)를 안 세움 | CAUGHT | `TestA218FloorStaysBelowTheQuoteAndNeverFalls` |
| M07 | KR 조건 제거 | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| M08 | W 를 본전만으로(고점 추적 없음) | CAUGHT | `FAIL	github.com/JungHoonGhae/tossinvest-cli/internal/app/engine [build failed]` — 컴파일 오류(`trail` 미사용)로만 잡힘 — 동작 아님. 컴파일되는 판 M08b 로 다시 잼 |
| M09 | 본전 대신 진입가 | CAUGHT | `TestA218EngineEntryProtectionStaysMatchedAfterTheFloor` |
| M10 | D3 (a) 발의 검사 제거 | CAUGHT | `TestA218RungPromotionArmsWithoutTheFloorThenTheFloorCommits` |
| M11 | D3 (b) 복구 사전 검사 제거 | CAUGHT | `TestA218RatchetBreakevenStageCommitsWithoutTheFloor` |
| M12 | D3 되돌림 누락(보호선을 하한 그대로 둔 채 표지만 지움) | CAUGHT | `TestA218RungPromotionArmsWithoutTheFloorThenTheFloorCommits` |
| M13 | 되돌린 뒤 하한 판 평가 · 복구 정책으로 계속(재평가 없음) | CAUGHT | `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` — a163 핀 + 동작 시험 3(7 · 10 · 10b) |
| M15 | D3 되돌림이 a150 값 · 울타리까지 지움 | CAUGHT | `TestA218RevertKeepsTheAdmittedFloorAndItsFence` |
| M16 | reJudge 생략 제거 | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| M17 | D4 가격 조건 제거(a150 하한을 늘 뺌) | CAUGHT | `TestA150MismatchedStopCannotWeakenAdmittedProtection` — 기존 a150 시험 6 묶음이 잡음(a150 보류 동작 고정) |
| M18 | D4 를 원래대로(호출 제거) | CAUGHT | `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` — a163 핀 + 동작 시험 6 · 6p · 15(다) |
| M19 | D4 를 D1 뒤로 옮김 | CAUGHT | `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` — **구조로만 잡힘(동작 동등 — 예상대로)**: D4 가 서는 주기는 관측가 < 저장 보호선 ≤ 판정 입력이라 D1 의 「하한 > 보호선 ∧ 하한 < 관측가」 가 거짓 — 순서가 결과를 안 바꿈. a163 렌더 핀이 자리를 고정 |
| M20 | 토글 무시(항상 참) | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| M22 | 기록을 판정 경로 안으로(judge 에서 부름) | CAUGHT | `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` — 구조 시험(호출 자리 하나 · settleUnobserved 뒤) + a163 핀 |
| M23 | 기록을 settleUnobserved 앞으로 | CAUGHT | `TestA218GivebackRecordingRunsAfterTheCycleSettles` — 구조 시험(ObserveOnce 끝 순서) |
| M24 | 전용 핸들 대신 판정 busy(5 s) | CAUGHT | `TestA218GivebackWriterGivesUpQuicklyOnABusyJournal` — busy 대기 5.5 s 로 시간 상한(500 ms) 실패 |
| M25 | 기록 tx 롤백 누락 | CAUGHT | `TestA218GivebackPanicRollsBackAndReleasesTheLock` — 패닉 뒤 판정 쪽 쓰기가 busy 5 s 를 기다리다 실패(잠금 잔류) |
| M26 | 커밋 전 메모리 집합 갱신 | CAUGHT | `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| M27 | PK 의 lifecycle_generation 제거 | CAUGHT | `TestA218MigrationV37ToV38AddsOnlyTheMarksTable` |
| M27b | 엔진 메모리 키의 lifecycle_generation 제거 | CAUGHT | `TestA218GivebackMarksRecordEachFirstCrossingOnce` |
| M28 | 표 교체 방어에 하한 값 | CAUGHT | `TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped` |
| M29 | 표 교체 방어에 a150 상향 전 값(저장 보호선) | CAUGHT | `TestA218FitCheckComparesThePreFloorValue` |
| M30 | 기동 audit 행 제거 | CAUGHT | `TestA218StartupAuditsTheLoadedTrailingFloorToggle` |
| M31 | 토글 거짓에도 전용 핸들을 엶 | CAUGHT | `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` |
| M32 | Context.Close 가 전용 핸들을 안 닫음 | CAUGHT | `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` |
| M33 | D4 가 표 교체 방어 비교값(a150 값)을 안 남김 | CAUGHT | `TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped` |
| M34 | a218 이 a150 울타리를 덮어씀 | CAUGHT | `TestA218RevertKeepsTheAdmittedFloorAndItsFence` |
| M08b | W 를 본전만으로(컴파일되는 판) | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |

## design 목록 중 구조상 표현하지 않은 것(not-applicable)

- **M14 「recovery policy 를 그대로 넘김」**: D3 은 되돌린 m 으로 judgeX 를 처음부터 다시 부르므로 평가 입력 · 복구 정책이 한 호출 안에서 같은 m 으로 만들어짐 — 하한 판 정책만 따로 넘기는 변수가 없음. 가장 가까운 변이는 M13(재평가 없이 하한 판 스냅숏 · 정책으로 계속) — CAUGHT.
- **M21 「기동 고정 대신 주기 재읽기」**: 관측자는 설정 참조 없이 bool 사본만 가짐(Context.ExitObserver 대입). 재읽기를 표현할 경로가 없음. 기동 뒤 설정을 바꿔도 관측자 값이 안 바뀜을 `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` 이 잼.

## 결과

- 34/34 CAUGHT. 동작 시험으로 잡히지 않고 구조 핀으로만 잡힌 것: M19(동작 동등 — 위 사유). 컴파일로만 잡힌 M08 은 M08b 로 동작 확인.
- M24 · M25 는 각각 5 s 대기 뒤 실패 — 전용 핸들 · defer 롤백이 「손절 루프가 기록 때문에 기다리지 않음」 의 유일한 근거임을 보임.

## 구현 리뷰 r1 처분 뒤 재실행(HEAD `11c1df0c7` — `ledger-M22-M23-M23b-M26-M27b-M30-M35-M36-M37-M39.json` · `run-…log`)

수리로 자리가 바뀐 변이(M22 · M23 · M26 · M27b · M30)는 새 자리로 다시 쟀고, 처분이 요구한 새 변이 M35 · M36 · M37 · M39 · M23b 를 더함. 나머지 변이 자리는 수리 뒤에도 바이트 같음(닿음 단언 통과).

| ID | 변이 | 판정 | 잡은 시험(첫 줄) |
|---|---|---|---|
| M22 | 기록을 판정 경로 안으로(judge 에서 부름) | CAUGHT | `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` |
| M23 | 기록을 settleUnobserved 앞으로 | CAUGHT | `TestA218GivebackRecordingRunsAfterTheCycleSettles` |
| M26 | 커밋 전 메모리 집합 갱신 | CAUGHT | `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| M27b | 엔진 메모리 키의 lifecycle_generation 제거 | CAUGHT | `TestA218GivebackMarksRecordEachFirstCrossingOnce` |
| M30 | 기동 audit 행 제거 | CAUGHT | `TestA218StartupAuditsTheLoadedTrailingFloorToggle` |
| M35 | D4 경계: 관측가 = 저장 보호선에서도 a150 하한을 뺌(>= → >) | CAUGHT | `TestA218ObservationAtTheStoredStopKeepsTheAdmittedFloor` |
| M36 | D1 경계: 하한 = 관측가도 적용(>= → >) | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| M37 | 이번 판정이 거절된 포지션도 기록 | CAUGHT | `TestA218GivebackMarksOnlyWhatWasJudged` |
| M39 | PK 충돌만이 아니라 CHECK 위반까지 조용히 버림(INSERT OR IGNORE) | CAUGHT | `TestA218GivebackMarksKeepTheFirstCrossingPerGeneration` |
| M23b | 기록 defer 를 마지막에 등록(다른 주기 끝 defer 보다 먼저 돎) | CAUGHT | `TestA218GivebackRecordingRunsAfterTheCycleSettles` |

- **M35(D4 `below >= 0` → `> 0`) · M36(D1 `below >= 0` → `> 0`)**: 리뷰에서 생존했던 두 경계 변이 — 이제 각각 `TestA218ObservationAtTheStoredStopKeepsTheAdmittedFloor` · `TestA218OnlyAToggledKRJudgementTakesTheFloor` 가 잡음.
- 합계: 1차 34 + 이번 새 변이 5 = 39 CAUGHT(구조로만 잡힌 동작 동등 M19 포함, not-applicable 2 — M14 · M21).
