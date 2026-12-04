# Function Logic Map: `fakePrices.Prices`

- Source: `internal/app/engine/exitloop_test.go` (50-67)
- Qualified: `fakePrices.Prices`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` f09993a5df74088e…
- AST evidence: `ast.json` — AST branches 4 · returns 2 · calls 6
- Risk scan: `risk-pattern-report.md`
- 시험 대응: 헬퍼(_test.go)라 go cover 밖 — `harness/gen_flm_preedit.py` STATIC 의 소스 출현을 감싸는 Test 함수(기계 검색).

**역할.** 시험 가짜 시세 판독기(헬퍼): 호출 기록 → `err` 설정이면 오류(B1) → 요청 기호마다(B2) 가격이 있으면(B3) 통화 꼬리표 기본 `"KRW"`, `currencies` 에 지정이 있으면 그 값(B4).

**a222 편집 예정(design · edit-surface).** D4(fa94fd271): 명시 맵은 기존 `currencies`(B4 지정 우선, 무편집). B3 블록 안 맵에 없을 때의 기본 꼬리표 `"KRW"`(L59)를 규칙으로 — 숫자로만 된 기호 → KRW, 그 밖 → USD — 바꾸고 규칙 고정 시험(새 시험 함수)을 둠. edit-surface §4.2.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `symbols` | 관측자가 요청한 기호 | `observe` · `observeCandidates` | — |
| `f.last` | 기호 → 가격 | 시험(`h.quote` · `holds` · 직접 대입) | 없는 기호 = 응답에서 빠짐(B3 거짓) |
| `f.currencies` | 기호 → 꼬리표 | `driverHarness.holdsMarket`(reconcileloop_test.go L193-203) | 지정이 기본을 이김(B4) |

불변식: 시험 헬퍼 — 생산 상태 · 외부 호출 없음. 편입 경로의 US 시험은 전부 `currencies` 로 꼬리표를 지정(adoption_include_test.go 3 자리) — D4 는 그 값을 바꾸지 않음.

## Branches and early returns

Exact AST return positions: 54:3, 66:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 53:2` | `if f.err != nil {` | 원문 참조(편집 전) | return(L54) | 정적(소스 출현): `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 1 |
| B2 | `range at 57:2` | `for _, s := range symbols {` | 원문 참조(편집 전) | — | 정적(소스 출현): `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 21 |
| B3 | `if at 58:3` | `if v, ok := f.last[s]; ok {` | 원문 참조(편집 전) | — | 정적(소스 출현): `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestACandidateWithNoQuoteIsDeferred` |
| B4 | `if at 60:4` | `if configured, ok := f.currencies[s]; ok {` | 원문 참조(편집 전) | return(L66) | 정적(소스 출현): `TestUSIncludedSymbolFoldsAdoptsAndOpensExitT0`, `TestUSAdoptionRefusesWrongOrEmptyQuoteCurrency` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `append` | 기계 열거(pre-edit) | 원문 L52 참조 | AST L52 |
| `<call: 함수 리터럴>` | 기계 열거(pre-edit) | 원문 L52 참조 | AST L52 |
| `make` | 기계 열거(pre-edit) | 원문 L56 참조 | AST L56 |
| `len` | 기계 열거(pre-edit) | 원문 L56 참조 | AST L56 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a222 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B3 블록 안 기본 꼬리표 결정.
- High-risk impact: 간접(시험 픽스처 — 잘못 고치면 US 시험이 C1 에 걸러져 a219 시험 8 이 거짓 실패하거나, KR 포지션에 USD 를 붙여 손절 시험이 거짓으로 바뀜).
