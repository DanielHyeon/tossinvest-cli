# Branch Test Map: `Context.Close`

- Source: `internal/app/engine/engine.go` (644-654) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 2.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 645:2` | `if c == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B2 | `if at 650:2` | `if j != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
