# Function Logic Map: `ExitObserver.observe`

- Source: `internal/app/engine/exitloop.go` (929-1000)
- Qualified: `ExitObserver.observe`
- Revision: `current` — 편집 후 판(a222 3.1 RED `750476ec0` · 3.2 GREEN `4def38ff2`), `source_sha256` 404f918d7780d21f…
- AST evidence: `ast.json` — AST branches 15 · returns 6 · calls 29
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 주기의 시세 읽기 한 번: `Retrier.Query`(Critical 우선) 안에서 `Prices` 호출(B1 오류 반환) → 요청 기호 집합(B2) → 응답 순회(B3): 미요청 · 0 이하 · NaN · Inf 거름(B4), `FetchedAt` 없음 = 주기 대체(B5), 미래 · 증거 수명 초과 거름(B6 · B7) → `observedQuote` 구성(B7 뒤) → 하나도 없으면 EvidenceInvalid(B8) → 대체 순번 복구(B9~B15).

**a222 편집 결과(3.1 · 3.2).** D3(3.2): B7 뒤 `observedQuote{…}` 리터럴에 `Currency: q.Currency` 키 하나(원문 그대로 — 정규화 · 거름은 `ObserveOnce`). 분기 · 거름 · Retrier · 대체 순번 무편집 (AST 분기 15 그대로). 여기서 거르지 않는 이유: 시장을 모르고, 유일 관리 기호를 거르면 B8 `NewEvidenceInvalidError` → Retrier 재시도로 브로커 호출이 늘 수 있음(edit-surface §1).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `symbols` | 관리 기호(`symbolsOf(states)`) | `ObserveOnce` | 빈 목록은 B3(ObserveOnce) 이 먼저 return |
| (D3 새로 읽음) `q.Currency` | 브로커 원문 문자열 | `official.adaptPrices` L174 | 읽기만 — 실패 없음 |
| `q.Last` · `q.FetchedAt` | 양수 유한 · 유효 시각 | `adaptPrices` | B4 · B7 `continue` |

불변식: `Prices` 호출은 Retrier 안 한 번(재시도는 Retrier 규칙). `leaseAnchor` 대입 1 · 필드 1(a111 census `TestA111ObserverUsesClockLeaseHelpersForTheUseLease`), `SourceTimestamp` 출현 2(a163 census). D3 는 두 census 의 수를 바꾸지 않음(새 키는 `Currency`).

## Branches and early returns

Exact AST return positions: 937:4, 966:4, 969:3, 972:3, 981:4, 999:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 936:3` | `if qerr != nil {` | 원문 참조 | return(L937) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 8 |
| B2 | `range at 945:3` | `for _, symbol := range symbols {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 101 |
| B3 | `range at 949:3` | `for _, q := range quotes {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 101 |
| B4 | `if at 951:4` | `if _, needed := wanted[symbol]; !needed \|\| q.Last <= 0 \|\| math.IsNaN(q.Last) \|\| math.IsInf(q.Last, 0) {` | 원문 참조 | — | taken: `TestAQuoteWithNoLastTradeIsNotAnObservation`, `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade` 외 5 |
| B5 | `if at 955:4` | `if q.FetchedAt.IsZero() {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 87 |
| B6 | `else at 958:11` | `} else if effectiveAt.After(validatedAt) \|\|` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA111UnchangedFirstRatchetQuoteCreatesOneEvaluatedSnapshotWithoutSideEffects`, `TestA111AutomaticallyAdoptedCommonLadderEvaluatesItsUnchangedFirstQuote` |
| B7 | `if at 958:11` | `} else if effectiveAt.After(validatedAt) \|\|` | 원문 참조 | — | taken: `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime`, `TestA111InvalidQuoteNeverRefreshesAnEvaluatedSnapshot` |
| B8 | `if at 965:3` | `if len(next) == 0 {` | 원문 참조 | return(L966) | taken: `TestAQuoteWithNoLastTradeIsNotAnObservation`, `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime` 외 3 |
| B9 | `if at 971:2` | `if err != nil {` | 원문 참조 | return(L972) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 |
| B10 | `if at 974:2` | `if needsFallback {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 87 |
| B11 | `if at 980:3` | `if err != nil {` | 원문 참조 | return(L981) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B12 | `for at 983:3` | `for {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 87 |
| B13 | `if at 985:4` | `if current >= maximum \|\| o.observationSequence.CompareAndSwap(current, maximum) {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 87 |
| B14 | `range at 991:3` | `for symbol, quote := range out {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 87 |
| B15 | `if at 992:4` | `if quote.Source != "" {` | 원문 참조 | return(L999) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Retrier.Query` | 기계 열거(post-edit) | 원문 L933 참조 | AST L933 |
| `accountbudget.WithPriority` | 기계 열거(post-edit) | 원문 L933 참조 | AST L933 |
| `o.opts.Prices.Prices` | 기계 열거(post-edit) | 원문 L935 참조 | AST L935 |
| `clock.LeaseAnchor` | 기계 열거(post-edit) | 원문 L942 참조 | AST L942 |
| `leaseAnchor.UTC` | 기계 열거(post-edit) | 원문 L943 참조 | AST L943 |
| `make` | 기계 열거(post-edit) | 원문 L944 참조 | AST L944 |
| `len` | 기계 열거(post-edit) | 원문 L944 참조 | AST L944 |
| `strings.ToUpper` | 기계 열거(post-edit) | 원문 L946 참조 | AST L946 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L946 참조 | AST L946 |
| `math.IsNaN` | 기계 열거(post-edit) | 원문 L951 참조 | AST L951 |
| `math.IsInf` | 기계 열거(post-edit) | 원문 L951 참조 | AST L951 |
| `q.FetchedAt.UTC` | 기계 열거(post-edit) | 원문 L954 참조 | AST L954 |
| `q.FetchedAt.IsZero` | 기계 열거(post-edit) | 원문 L955 참조 | AST L955 |
| `effectiveAt.After` | 기계 열거(post-edit) | 원문 L958 참조 | AST L958 |
| `validatedAt.Sub` | 기계 열거(post-edit) | 원문 L959 참조 | AST L959 |
| `decimalOf` | 기계 열거(post-edit) | 원문 L962 참조 | AST L962 |
| `execgw.NewEvidenceInvalidError` | 기계 열거(post-edit) | 원문 L966 참조 | AST L966 |
| `fmt.Sprintf` | 기계 열거(post-edit) | 원문 L966 참조 | AST L966 |
| `o.opts.Journal.MaxExitObservationCycle` | 기계 열거(post-edit) | 원문 L979 참조 | AST L979 |
| `o.observationSequence.Load` | 기계 열거(post-edit) | 원문 L984 참조 | AST L984 |
| `o.observationSequence.CompareAndSwap` | 기계 열거(post-edit) | 원문 L985 참조 | AST L985 |
| `o.observationSequence.Add` | 기계 열거(post-edit) | 원문 L989 참조 | AST L989 |
| `strconv.FormatUint` | 기계 열거(post-edit) | 원문 L990 참조 | AST L990 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 63905ba96 · 2.1 문장 정정 4a8495c1f).

## Safety conclusion

- Safe edit boundary: B7 뒤 observedQuote 리터럴 키 하나.
- High-risk impact: 간접(관측가 운반 — 판정이 읽는 필드 Price · FetchedAt · Source · leaseAnchor 불변, 새 필드는 `ObserveOnce` 거름만 읽음).
