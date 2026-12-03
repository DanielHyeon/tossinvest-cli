# a219 4.1 — 변이 원장

- 하네스 `mutate.py`(사본 전용: `git archive HEAD` → pid 디렉터리, 닿음 확인 = 변이 원문이 사본 HEAD 소스에 정확히 1 회, 무변이 대조군 GREEN 뒤,
  한 번에 하나, 되돌린 파일 sha256 단언, 처음 · 끝에 실제 작업 트리의 HEAD · `git status --porcelain` 이 같음을 단언 — `ledger.json` 의 `worktree_unchanged: true`).
- 실행: HEAD `5b8fb8827`(3.2 GREEN), go1.26.5 linux/amd64, 2026-12-04 — `ledger.json` · `run.log`.
- 시험 명령: `go test -count=1 -tags tossos_testseams -run 'TestA219|TestA218' ./internal/app/engine`(a219 · a218 엔진 시험 전부 — 루프 · 함수 수준).
- 무변이 대조군: rc 0 · 실패 0(17.0 s). 변이 컴파일 실패 0(전부 동작으로 판정).

| ID | design 원장 항목 · 변이 | 판정 | 잡은 시험(전부 — `ledger.json` killed_by) |
|---|---|---|---|
| M01 | 시장 조건 KR 로 되돌림(하한, raiseTrailingFloor) | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` · `TestA219USArmsOnlyFromTheBreakEvenMargin` · `TestA219USBoundaryRaisesToTheBreakEven` 외 7 |
| M02 | 같은 것(기록, givebackMarksFor) | CAUGHT | `TestA218OnlyAToggledKRJudgementTakesTheFloor` · `TestA219GivebackComputesEachUSBreakEvenOnly` · `TestA219USGivebackMarksStartOnlyAfterArming` 외 3 |
| M03 | US 여유 조건 제거 | CAUGHT | `TestA219USLadderBelowTheMarginMatchesOff` · `TestA219USArmsOnlyFromTheBreakEvenMargin` · `TestA219USStillNeedsTheEntryTrigger` 외 3 |
| M04 | 여유 `≥` → `>` | CAUGHT | `TestA219USArmsOnlyFromTheBreakEvenMargin` · `TestA219USBoundaryRaisesToTheBreakEven` · `TestA219USSubDollarBoundaryRaisesToTheBreakEven` 외 2 |
| M05 | 여유를 KR 에도 적용 | CAUGHT | `TestA219KRArmingIgnoresTheUSMargin` · `TestA218TriggerBoundaryRaisesToTheBreakEven`(+1.200% 경계, design 이 예상한 시험) · a218 눌림 시험 5 외 3 |
| M06 | 여유 배율 1.007 → 1 | CAUGHT | `TestA219USLadderBelowTheMarginMatchesOff` · `TestA219USArmsOnlyFromTheBreakEvenMargin` · `TestA219USGivebackMarksStartOnlyAfterArming` 외 2 |
| M07 | 기록이 하한과 다른 무장 판정(기록만 KR 식) | CAUGHT | `TestA219GivebackComputesEachUSBreakEvenOnly` · `TestA219USArmsOnlyFromTheBreakEvenMargin` · `TestA219USStillNeedsTheEntryTrigger` 외 2 |
| M08 | 기록 쪽 본전 누락(US 도 계산 안 함 → 빈 본전) | CAUGHT | `TestA219GivebackComputesEachUSBreakEvenOnly` · `TestA219USGivebackMarksStartOnlyAfterArming` · `TestA219OffLeavesUSPositionsAlone` 외 1 |
| M09 | 다른 포지션 본전 사용(첫 US 본전을 주기 내내 재사용) | CAUGHT | `TestA219GivebackComputesEachUSBreakEvenOnly` · `TestA219MixedCycleUsesEachPositionsOwnBreakEven` |
| M10 | US 의 `진입 × 1.012` 항 제거 | CAUGHT | `TestA219USStillNeedsTheEntryTrigger` 하나 — DefaultModel 에서는 본전 × 1.007(≈ 진입 × 1.0284) > 진입 × 1.012 라 동등(r1 P3-2). 낮은 요율 모형을 본뜬 본전 리터럴 99 로 함수 수준에서 묶음 |
| M11 | US 기록에서 본전 실패를 무시하고 기록 | **SURVIVED — 동등(fail-closed, 설계 선언)** | 아래 사유 |
| R01 | 닿음 확인 — a218 D3 (b) 무력화(`trailingFloorMustYield` 의 복구 선택 거부를 무시) | CAUGHT | `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor` · `TestA218RatchetBreakevenStageCommitsWithoutTheFloor` · `TestA218RatchetPartialCrossingMatchesOff` — a219 시험 5 가 실제로 복구 충돌 경로에 닿음(설계 원장 밖, 3.2 의 시험 가격 수리 확인용) |

## 동등 변이 사유

- **M11** — 실패 뒤에도 기록을 이어가면 `breakEven` 은 빈 값으로 `givebackMarksFor` → `trailingFloorWatermark` 에 들어가고, US 갈래의
  `ScaledPrice("", "1.007")` 이 `parseRat` 에서 오류(internal/exitpolicy/decimal.go:63-64) → 오류 반환 → 무장 안 됨 → 0 행. 그래서 `continue` 의 유무가 결과를
  바꾸지 않음(design 「변이 원장」 · r2 P3-1 이 미리 동등으로 선언). 「빈 본전 → 미무장」 은 `TestA219USStillNeedsTheEntryTrigger`(trailingFloorWatermark 와
  givebackMarksFor 둘 다 빈 본전 단언)가 고정 — 그 단언이 M11 의 안전을 지키는 아래 검사를 못 박음. 생산에서는 같은 입력의 본전 실패를 judge B6 가 먼저 거절해
  refused 래치가 서고 recordGivebackMarks B5 가 그 포지션을 먼저 거름(exitloop.go:1954) — `continue` 갈래는 단위 시험에서만 닿음(커버리지:
  `TestA219GivebackComputesEachUSBreakEvenOnly` 만 B8 을 탐).

## 결과

- design 원장 11 항목: CAUGHT 10 · 동등 1(M11, 설계 선언과 같음). 닿음 확인 R01 CAUGHT.
- M10 은 DefaultModel 에서는 행동 동등이며, 그 항을 묶는 것은 함수 수준의 낮은 본전 리터럴 시험 하나뿐(모형이 바뀌어 US 본전이 진입 × 1.005 미만이 되는 날에만 그 항이 무장을 정함).
