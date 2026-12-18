# Function Logic Map: `runConsole`

- Source: `cmd/tossctl/console.go` (209-520)
- Qualified: `runConsole`
- Revision: `current`(편집 뒤 판, `source_sha256` 5ddc37c9866ac061…). 편집 전 판은 base `7bb567c90` — 같은 도구로 뽑은 분기 33 · return 21, 분기 종류 열이 같음.
- AST evidence: `ast.json` — AST branches 33 · returns 21 · calls 101
- Risk scan: `risk-pattern-report.md`

**역할.** `tossctl console` 의 조립: 기록 경로 · 설정 · 엔진 디렉터리 · 업데이트 seam 을 정하고 `console.ListenAndServe(ctx, console.Options{…})` 로 콘솔을 띄움.

**a241 편집.** `console.Options` 리터럴에 필드 한 줄 `PreTrade: consolePreTradeView{reader: newConsolePreTradeReader(root, reads)}` 를 더함(+ 주석 1줄). 분기 · return · 호출 순서는 그대로이고,
새 값은 이미 있는 공유 해석기 `reads`(`newConsoleBroker`) 를 넘길 뿐 새 클라이언트를 만들지 않음. 생성자는 네트워크 · 파일을 건드리지 않음(구조체 하나 — 읽기는 화면 요청 때).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `root` | rootOptions | cobra | 기존 그대로 |
| `opts` | consoleOptions | cobra 플래그 | 기존 그대로 |
| `reads` | `*consoleBroker`(지연 생성) | 이 함수 안 `newConsoleBroker` | a241 은 받아 넘기기만 함 |

불변식: `internal/console` 로 건너가는 a241 값은 메서드 `Read` 하나인 `consolePreTradeView`(`TestA241PreTradeSeamCarriesOneReadMethod`). 주문 · 설정 쓰기 능력 없음.

## Branches and early returns

Exact AST return positions: 221:3, 226:3, 230:3, 234:3, 238:3, 242:3, 323:5, 325:4, 341:28, 368:3, 371:3, 372:28, 373:29, 418:4, 492:4, 495:4, 498:4, 510:44, 511:44, 514:2, 517:28

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 211:2` | `if ctx == nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B2 | `if at 220:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B3 | `if at 225:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B4 | `if at 229:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B5 | `if at 233:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B6 | `if at 237:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B7 | `if at 241:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B8 | `if at 246:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B9 | `if at 254:2` | `if journalPath != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B10 | `if at 256:3` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B11 | `else at 259:10` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B12 | `if at 263:3` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B13 | `else at 266:10` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B14 | `if at 277:2` | `if dir, derr := engineJournalDir(root); derr == nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B15 | `else at 280:9` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B16 | `if at 288:2` | `if os.Getenv("TOSSOS_CONTAINER") == "1" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B17 | `else at 291:9` | `} else if self, serr := binstamp.SelfPath(); serr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B18 | `if at 291:9` | `} else if self, serr := binstamp.SelfPath(); serr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B19 | `else at 293:9` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B20 | `if at 295:3` | `if cerr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B21 | `else at 303:10` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B22 | `if at 297:4` | `if updater, uerr := localupdate.New(self); uerr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B23 | `else at 299:11` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B24 | `if at 306:4` | `if updater != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B25 | `if at 310:4` | `if uerr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B26 | `else at 312:11` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B27 | `if at 319:2` | `if engineDir != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B28 | `if at 322:4` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B29 | `if at 336:2` | `if engineBoot != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B30 | `if at 343:2` | `if engineBootNote != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B31 | `if at 364:2` | `if soakBoot != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B32 | `if at 392:2` | `if engineDir != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |
| B33 | `if at 489:4` | `if soakBoot != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음(편집 전후 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` 동일). 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수 — 본문 주석 「runConsole은 0.0%다」) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `newConsolePreTradeReader(root, reads)` (a241 새 함수) | 읽기 seam 구조체 생성 | 오류 없음 · I/O 없음 | `cmd/tossctl/a241_pretrade_reads.go`, `TestA241PreTradeReadsThroughTheSharedConsoleClient` |
| `console.ListenAndServe` | 기존 | 기존 | AST |

## State mutations and fallbacks

- a241 이 더한 상태 변경 없음. 리터럴 필드 하나.

## Safety conclusion

- Safe edit boundary: `console.Options` 리터럴의 필드 한 줄. 분기 · return · 다른 필드는 그대로.
- High-risk impact: no — 읽기 전용 seam(시세 · 일봉 · 달력 · 환율 · config 읽기). 주문 · 손절 · 원장 경로 무접촉.
