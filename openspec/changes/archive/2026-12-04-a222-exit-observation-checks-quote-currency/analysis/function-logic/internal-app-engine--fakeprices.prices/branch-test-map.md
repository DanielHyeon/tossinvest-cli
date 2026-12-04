# Branch Test Map: `fakePrices.Prices`

- Source: `internal/app/engine/exitloop_test.go` (50-72) — 편집 후 판(a222 3.1 RED `750476ec0` · 3.2 GREEN `4def38ff2` · 4.3 구현 리뷰 수리). AST branches 5.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 정적 대응(헬퍼 — go cover 밖).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 53:2` | `if f.err != nil {` | 정적(소스 출현): `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 1 | 해당 없음(헬퍼 — 정적 대응; RED 분류는 red.txt 머리) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B2 | `range at 57:2` | `for _, s := range symbols {` | 정적(소스 출현): `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 21 | 해당 없음(헬퍼 — 정적 대응; RED 분류는 red.txt 머리) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B3 | `if at 58:3` | `if v, ok := f.last[s]; ok {` | 정적(소스 출현): `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestACandidateWithNoQuoteIsDeferred` | 해당 없음(헬퍼 — 정적 대응; RED 분류는 red.txt 머리) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B4 | `if at 62:4` | `if strings.IndexFunc(s, func(r rune) bool { return r < '0' \|\| r > '9' }) >= 0 {` | 정적(소스 출현): `TestA222FakePricesTagsBySymbolShape`, `TestA219USLadderBelowTheMarginMatchesOff` 외 6 | 해당 없음(헬퍼 — 정적 대응; RED 분류는 red.txt 머리) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
| B5 | `if at 65:4` | `if configured, ok := f.currencies[s]; ok {` | 정적(소스 출현): `TestUSIncludedSymbolFoldsAdoptsAndOpensExitT0`, `TestUSAdoptionRefusesWrongOrEmptyQuoteCurrency` 외 1 | 해당 없음(헬퍼 — 정적 대응; RED 분류는 red.txt 머리) | 해당 없음(헬퍼 — go cover 밖, 정적 대응) |
