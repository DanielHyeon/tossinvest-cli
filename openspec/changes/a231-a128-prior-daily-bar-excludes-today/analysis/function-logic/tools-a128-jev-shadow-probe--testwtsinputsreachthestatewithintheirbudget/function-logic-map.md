# Function Logic Map: `TestWTSInputsReachTheStateWithinTheirBudget`

- Source: `tools/a128-jev-shadow-probe/wts_test.go` (178-271)
- Qualified function: `TestWTSInputsReachTheStateWithinTheirBudget` (시험 함수)
- Revision: `current` (편집 뒤 = a231 GREEN 워킹트리(편집 전 AST 는 `analysis/ast-evidence/base/` · 커밋 e019faa09), `source_sha256` 8ab32d733e68c365…)
- AST evidence: `ast.json` — AST branches 26, 반환 0
- Risk scan: `risk-pattern-report.md`
- 편집: B5 의 하드코딩 `"a128-s3"` 를 상수 `stateRev` 로(판본 이름이 아니라 「현재 판본이 실림」을 봄 — a188 병합 시 골든 충돌도 줄임).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 시험 rig | KR 2 종목 · WTS mock | helpers_test.go · wts_test.go | 단언 실패 → t.Fatal* |

불변식: s3 WTS 입력이 state 에 실리고 요청 예산을 지킴.

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 182:2` `if err := rig.probe.cycle(context.Background(), "KR", rig.session(), at(10, 0)); err != nil {` | t.Fatal | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B2 | `if at 186:2` `if first.BrokerReads != 20 \|\| first.WTSRequests != len(newsFeedScopes)+1+2*2 {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B3 | `if at 190:2` `if !reflect.DeepEqual(wts.scopes, newsFeedScopes) {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B4 | `range at 193:2` `for _, row := range rig.contents(t).Judgments {` | 행 순회 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B5 | `if at 194:3` `if row.StateRev != stateRev {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B6 | `range at 197:3` `for _, prefix := range []string{"news:", "investor_flows_per_stock:"} {` | 접두 순회 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B7 | `if at 198:4` `if hasPrefix(row.CollectionGaps, prefix) {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B8 | `range at 204:3` `for _, gap := range row.CollectionGaps {` | 결손 순회 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B9 | `if at 205:4` `if strings.HasPrefix(gap, "market_context:") {` | 수집 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B10 | `if at 209:3` `if !reflect.DeepEqual(contextGaps, []string{"market_context: major_indices: 없는지수 has no positive value"}) {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B11 | `range at 213:2` `for _, state := range outboundStates(t, rig) {` | state 순회 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B12 | `if at 214:3` `if state.News != newsPresent \|\| state.NewsHeadlines == nil {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B13 | `range at 218:3` `for _, h := range state.NewsHeadlines.Symbol {` | 제목 수집 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B14 | `range at 221:3` `for _, h := range state.NewsHeadlines.Market {` | 제목 수집 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B15 | `if at 223:4` `if h.Summary != "" {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B16 | `if at 229:3` `if state.Symbol == "005930" {` | 기대 제목 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B17 | `else at 231:10` `} else {` | 기대 제목 | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B18 | `if at 234:3` `if !reflect.DeepEqual(symbolTitles, wantSymbol) \|\| !reflect.DeepEqual(marketTitles, wantMarket) {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B19 | `if at 237:3` `if state.Symbol == "005930" {` | — | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B20 | `if at 239:4` `if h.Summary != "요약 삼성 관련 아침 본문" \|\| h.CreatedAt != "2026-10-07T00:30:00Z" \|\| h.Source != "통신사" {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B21 | `if at 243:3` `if state.StockFlows == nil \|\| len(*state.StockFlows) != stockFlowDays {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B22 | `if at 247:3` `if flows[0] != (StockFlowState{Date: "2026-10-06", IndividualNetShares: 100, ForeignerNetShares: -40, Insti…` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B23 | `if at 252:3` `if len(major) != 2 \|\| major[0].Name != "나스닥" \|\| major[0].ChangePctVsBase == nil \|\|` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B24 | `if at 256:3` `if len(state.MarketContext.Indices) != 2 {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B25 | `if at 262:2` `if err := rig.probe.cycle(context.Background(), "KR", rig.session(), at(10, 10)); err != nil {` | t.Fatal | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |
| B26 | `if at 267:2` `if second.WTSRequests != len(newsFeedScopes)+1 \|\| wts.count(pathTrend) != 2 \|\| wts.stockInfoCalls() != 2 {` | t.Fatalf | 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `rig.probe.cycle` · `rig.contents` · `outboundStates` · `onlySelection` | rig 구동 · 관측 | 실패 → t.Fatal | AST |
| `reflect.DeepEqual` · `hasPrefix` · `strings.HasPrefix` · `t.*` | 단언 | — | AST |

## State mutations and fallbacks

- 없음(시험 — 임시 디렉터리 원장만).

## Safety conclusion

- Safe edit boundary: B5 의 비교 값 하나.
- High-risk impact: no — 시험.
