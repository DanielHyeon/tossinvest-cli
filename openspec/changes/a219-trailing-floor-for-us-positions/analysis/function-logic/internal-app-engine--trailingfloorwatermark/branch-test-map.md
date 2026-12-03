# Branch Test Map: `trailingFloorWatermark`

- Source: `internal/app/engine/a218_trailing_floor.go` (114-128) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 3.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 116:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | — |
| B2 | `if at 120:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | — |
| B3 | `if at 124:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | — |
