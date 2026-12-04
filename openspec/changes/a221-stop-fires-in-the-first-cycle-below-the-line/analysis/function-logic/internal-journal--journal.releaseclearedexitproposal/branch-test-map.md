# Branch Test Map: `Journal.ReleaseClearedExitProposal`

- Source: `internal/journal/exit_proposal_release.go` (90-94) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 0.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a221 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `branchless happy path at 90:1` | 분기 없음 | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
