# Branch Test Map: `TestA220OneRCrossingKeepsJudging`

- Source: `internal/app/engine/a220_same_stage_recovery_test.go` (131-157) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 4.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a221 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 133:2` | `for _, on := range []bool{false, true} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B2 | `if at 140:3` | `if got := r.cycles[4].pending; got != "BASELINE_BREACH_EXIT" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B3 | `range at 146:2` | `for _, on := range []bool{false, true} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B4 | `if at 153:3` | `if got := c6.cycles[2].pending; got != "BASELINE_BREACH_EXIT" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
