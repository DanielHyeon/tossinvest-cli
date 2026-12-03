# Branch Test Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1074-1126) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 6.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1077:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B2 | `if at 1078:3` | `if err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B3 | `if at 1088:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B4 | `if at 1108:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B5 | `if at 1116:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B6 | `if at 1119:2` | `if !o.requiresFullJudgement(m, snapshot) {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
