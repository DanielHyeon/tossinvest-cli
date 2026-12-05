# Branch Test Map: `TestA220OneRCrossingKeepsJudging`

- Source: `internal/app/engine/a220_same_stage_recovery_test.go` (133-159) — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신). AST branches 4.
- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 135:2` | `for _, on := range []bool{false, true} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B2 | `if at 142:3` | `if got := r.cycles[3].pending; got != "BASELINE_BREACH_EXIT" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B3 | `range at 148:2` | `for _, on := range []bool{false, true} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B4 | `if at 155:3` | `if got := c6.cycles[1].pending; got != "BASELINE_BREACH_EXIT" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
