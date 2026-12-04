# Branch Test Map: `fakePrices.Prices`

- Source: `internal/app/engine/exitloop_test.go` (50-67) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 4.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 정적 대응(헬퍼 — go cover 밖).
- a222 의 새 시험(design 「시험」 1~6)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 53:2` | `if f.err != nil {` | 정적(소스 출현): `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 1 | 해당 없음(편집 전) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B2 | `range at 57:2` | `for _, s := range symbols {` | 정적(소스 출현): `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 21 | 해당 없음(편집 전) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B3 | `if at 58:3` | `if v, ok := f.last[s]; ok {` | 정적(소스 출현): `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestACandidateWithNoQuoteIsDeferred` | 해당 없음(편집 전) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B4 | `if at 60:4` | `if configured, ok := f.currencies[s]; ok {` | 정적(소스 출현): `TestUSIncludedSymbolFoldsAdoptsAndOpensExitT0`, `TestUSAdoptionRefusesWrongOrEmptyQuoteCurrency` 외 1 | 해당 없음(편집 전) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
