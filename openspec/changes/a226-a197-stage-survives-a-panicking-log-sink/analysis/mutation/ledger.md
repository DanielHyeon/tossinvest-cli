# a226 변이 원장(tasks 4.1)

- 사본: `git archive ddc4494c5`(pid 붙은 디렉터리), 무변이 대조군 GREEN 뒤 변이마다 원본 바이트로 되돌리고(sha) 치환(정확히 1 회 일치) — 실제 worktree 의 HEAD · 대상 파일 sha 시작 · 끝 동일 단언(`ledger-*.log`). 하네스 `analysis/harness/mutation_ledger.py`, 표는 `ledger_md.py` 가 JSON 에서 만듦.
- 선택 시험: `go test -count=1 -run '^(TestA226|TestA197|TestA218|TestA129)' ./internal/app/engine/` — 무태그 · `-tags tossos_testseams` 두 판.
- FLM 이 찾은 새 분기 0(편집이 분기를 더하지 않음 — post AST branches 2 · 2 = pre) → 추가 N 변이 없음.

| 변이 | 내용 | 무태그 | 태그 | 잡은 최상위 시험(무태그) | design 기대 |
|---|---|---|---|---|---|
| M1 | externalBuyLog 의 회수 삭제 | CAUGHT | CAUGHT | `TestA226TheA197HandlerLineSurvivesAPanickingSink`, `TestA226TheA197StageLineSurvivesAPanickingSink` | 시험 1 · 2 |
| M2 | externalBuyLog 의 회수를 Warn 갈래에만(Event 갈래 무보호) | CAUGHT | CAUGHT | `TestA226TheA197StageLineSurvivesAPanickingSink` | 시험 1 빈 목록 갈래 (나) |
| M9 | 처리기 줄(L114)만 따로 감싸고 externalBuyLog 는 무보호 | CAUGHT | CAUGHT | `TestA226TheA197StageLineSurvivesAPanickingSink` | 시험 1 (나) |
| M3 | givebackFailed B1 쓰기 회수 삭제 | CAUGHT | CAUGHT | `TestA226AFailedGivebackRecordLineSurvivesAPanickingSink`, `TestA226APanickingGivebackRecordHandlerLineSurvivesAPanickingSink` | 시험 3 · 4 |
| M4 | givebackFailed B2 쓰기 회수 삭제 | CAUGHT | CAUGHT | `TestA226TheGivebackRepeatLineSurvivesAPanickingSink` | 시험 5 |
| M5 | 회수된 B2 쓰기 뒤 반복 집계 초기화 생략(초기화를 회수 클로저 안 · 쓰기 뒤로) | CAUGHT | CAUGHT | `TestA226TheGivebackRepeatLineSurvivesAPanickingSink` | 시험 5 |
| M5p | M5′ givebackFailed 를 함수 전체 defer 로 회수(쓰기 헬퍼 대신) | CAUGHT | CAUGHT | `TestA226TheGivebackRepeatLineSurvivesAPanickingSink` | 시험 5 |
| M6a | 회수 안에서 줄을 버림 — a197(줄을 쓰지 않음) | CAUGHT | CAUGHT | `TestA197AnIncompleteReadCancelsNothing`, `TestA197NoBuyMeansNoCancel`, `TestA197NoOpenOrderReaderCancelsNothing`, `TestA226AReaderPanicIsStillContainedByTheStageHandler`, `TestA226TheA197HandlerLineSurvivesAPanickingSink`, `TestA226TheA197StageLineSurvivesAPanickingSink`, `TestA226WithAHealthySinkEveryLineIsWrittenAsBefore` | 시험 6 |
| M6b | 회수 안에서 줄을 버림 — a218(givebackWarn 이 쓰지 않음) | CAUGHT | CAUGHT | `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA226AFailedGivebackRecordLineSurvivesAPanickingSink`, `TestA226APanickingGivebackRecordHandlerLineSurvivesAPanickingSink`, `TestA226TheGivebackRepeatLineSurvivesAPanickingSink`, `TestA226WithAHealthySinkEveryLineIsWrittenAsBefore` | 시험 6 |
| M7 | 회수를 handleExternalBuy 전체로 넓힘 | CAUGHT | CAUGHT | `TestA226AReaderPanicIsStillContainedByTheStageHandler`, `TestA226TheA197HandlerLineSurvivesAPanickingSink` | 시험 8 |

결론: 10 변이 × 두 판 — 살아남은 변이 0.
