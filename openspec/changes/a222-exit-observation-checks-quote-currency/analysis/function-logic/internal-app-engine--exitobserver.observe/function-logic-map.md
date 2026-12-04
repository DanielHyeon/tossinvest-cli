# Function Logic Map: `ExitObserver.observe`

- Source: `internal/app/engine/exitloop.go` (915-986)
- Qualified: `ExitObserver.observe`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 15 · returns 6 · calls 29
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 주기의 시세 읽기 한 번: `Retrier.Query`(Critical 우선) 안에서 `Prices` 호출(B1 오류 반환) → 요청 기호 집합(B2) → 응답 순회(B3): 미요청 · 0 이하 · NaN · Inf 거름(B4), `FetchedAt` 없음 = 주기 대체(B5), 미래 · 증거 수명 초과 거름(B6 · B7) → `observedQuote` 구성(L948) → 하나도 없으면 EvidenceInvalid(B8) → 대체 순번 복구(B9~B15).

**a222 편집 예정(design · edit-surface).** D3: L948-949 `observedQuote{…}` 리터럴에 `Currency: q.Currency` 키 하나(원문 그대로 — 정규화 · 거름은 `ObserveOnce`). 분기 · 거름 · Retrier · 대체 순번 무편집. 여기서 거르지 않는 이유: 시장을 모르고(기호만 받음), 유일 관리 기호를 거르면 B8 `NewEvidenceInvalidError` → Retrier 재시도로 브로커 호출이 늘 수 있음(edit-surface §1).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `symbols` | 관리 기호(`symbolsOf(states)`) | `ObserveOnce` | 빈 목록은 B3(ObserveOnce) 이 먼저 return |
| (D3 새로 읽음) `q.Currency` | 브로커 원문 문자열 | `official.adaptPrices` L174 | 읽기만 — 실패 없음 |
| `q.Last` · `q.FetchedAt` | 양수 유한 · 유효 시각 | `adaptPrices` | B4 · B7 `continue` |

불변식: `Prices` 호출은 Retrier 안 한 번(재시도는 Retrier 규칙). `leaseAnchor` 대입 1 · 필드 1(a111 census `TestA111ObserverUsesClockLeaseHelpersForTheUseLease`), `SourceTimestamp` 출현 2(a163 census). D3 는 두 census 의 수를 바꾸지 않음(새 키는 `Currency`).

## Branches and early returns

Exact AST return positions: 923:4, 952:4, 955:3, 958:3, 967:4, 985:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 922:3` | `if qerr != nil {` | 원문 참조(편집 전) | return(L923) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 8 |
| B2 | `range at 931:3` | `for _, symbol := range symbols {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 90 |
| B3 | `range at 935:3` | `for _, q := range quotes {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 90 |
| B4 | `if at 937:4` | `if _, needed := wanted[symbol]; !needed \|\| q.Last <= 0 \|\| math.IsNaN(q.Last) \|\| math.IsInf(q.Last, 0) {` | 원문 참조(편집 전) | — | taken: `TestAQuoteWithNoLastTradeIsNotAnObservation`, `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade` 외 5 |
| B5 | `if at 941:4` | `if q.FetchedAt.IsZero() {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 |
| B6 | `else at 944:11` | `} else if effectiveAt.After(validatedAt) \|\|` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA111UnchangedFirstRatchetQuoteCreatesOneEvaluatedSnapshotWithoutSideEffects`, `TestA111AutomaticallyAdoptedCommonLadderEvaluatesItsUnchangedFirstQuote` |
| B7 | `if at 944:11` | `} else if effectiveAt.After(validatedAt) \|\|` | 원문 참조(편집 전) | — | taken: `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime`, `TestA111InvalidQuoteNeverRefreshesAnEvaluatedSnapshot` |
| B8 | `if at 951:3` | `if len(next) == 0 {` | 원문 참조(편집 전) | return(L952) | taken: `TestAQuoteWithNoLastTradeIsNotAnObservation`, `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime` 외 3 |
| B9 | `if at 957:2` | `if err != nil {` | 원문 참조(편집 전) | return(L958) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 |
| B10 | `if at 960:2` | `if needsFallback {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 |
| B11 | `if at 966:3` | `if err != nil {` | 원문 참조(편집 전) | return(L967) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B12 | `for at 969:3` | `for {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 |
| B13 | `if at 971:4` | `if current >= maximum \|\| o.observationSequence.CompareAndSwap(current, maximum) {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 |
| B14 | `range at 977:3` | `for symbol, quote := range out {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 |
| B15 | `if at 978:4` | `if quote.Source != "" {` | 원문 참조(편집 전) | return(L985) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Retrier.Query` | 기계 열거(pre-edit) | 원문 L919 참조 | AST L919 |
| `accountbudget.WithPriority` | 기계 열거(pre-edit) | 원문 L919 참조 | AST L919 |
| `o.opts.Prices.Prices` | 기계 열거(pre-edit) | 원문 L921 참조 | AST L921 |
| `clock.LeaseAnchor` | 기계 열거(pre-edit) | 원문 L928 참조 | AST L928 |
| `leaseAnchor.UTC` | 기계 열거(pre-edit) | 원문 L929 참조 | AST L929 |
| `make` | 기계 열거(pre-edit) | 원문 L930 참조 | AST L930 |
| `len` | 기계 열거(pre-edit) | 원문 L930 참조 | AST L930 |
| `strings.ToUpper` | 기계 열거(pre-edit) | 원문 L932 참조 | AST L932 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L932 참조 | AST L932 |
| `math.IsNaN` | 기계 열거(pre-edit) | 원문 L937 참조 | AST L937 |
| `math.IsInf` | 기계 열거(pre-edit) | 원문 L937 참조 | AST L937 |
| `q.FetchedAt.UTC` | 기계 열거(pre-edit) | 원문 L940 참조 | AST L940 |
| `q.FetchedAt.IsZero` | 기계 열거(pre-edit) | 원문 L941 참조 | AST L941 |
| `effectiveAt.After` | 기계 열거(pre-edit) | 원문 L944 참조 | AST L944 |
| `validatedAt.Sub` | 기계 열거(pre-edit) | 원문 L945 참조 | AST L945 |
| `decimalOf` | 기계 열거(pre-edit) | 원문 L948 참조 | AST L948 |
| `execgw.NewEvidenceInvalidError` | 기계 열거(pre-edit) | 원문 L952 참조 | AST L952 |
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L952 참조 | AST L952 |
| `o.opts.Journal.MaxExitObservationCycle` | 기계 열거(pre-edit) | 원문 L965 참조 | AST L965 |
| `o.observationSequence.Load` | 기계 열거(pre-edit) | 원문 L970 참조 | AST L970 |
| `o.observationSequence.CompareAndSwap` | 기계 열거(pre-edit) | 원문 L971 참조 | AST L971 |
| `o.observationSequence.Add` | 기계 열거(pre-edit) | 원문 L975 참조 | AST L975 |
| `strconv.FormatUint` | 기계 열거(pre-edit) | 원문 L976 참조 | AST L976 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a222 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L948-949 리터럴 키 하나.
- High-risk impact: 간접(관측가 운반 — 판정이 읽는 필드 Price · FetchedAt · Source · leaseAnchor 불변, 새 필드는 `ObserveOnce` 거름만 읽음).
