# Function Logic Map: `runConsole`

- Source: `cmd/tossctl/console.go` (209-524)
- Qualified: `runConsole`
- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` 72b06aa2af39f9f3…). 편집 전 AST 분기 열 `iiiiiiiiiieieieieieieieiieiiiiiii` = 편집 뒤 `iiiiiiiiiieieieieieieieiieiiiiiii`(같음).
- AST evidence: `ast.json` — AST branches 33 · returns 21
- Risk scan: `risk-pattern-report.md`

**역할.** `tossctl console` 의 조립: 기록 경로 · 설정 · 엔진 디렉터리 · 업데이트 seam 을 정하고 `console.ListenAndServe(ctx, console.Options{…})` 로 콘솔을 띄움.

**a241 편집.** a241 편집(둘 다 `console.Options` 리터럴 필드 한 줄씩, 분기 · return · 호출 순서 그대로): L1 `PreTrade: consolePreTradeView{…}` · L3 `BuyLimit: consoleBuyLimitSeam(root, reads)`. 새 값은 이미 있는 공유 해석기 `reads`(`newConsoleBroker`)를 넘길 뿐 새 클라이언트를 만들지 않음. `consoleBuyLimitSeam` 은 설정 서비스 · 데이터 폴더를 못 정하면 nil(콘솔 매수 꺼짐), 생성 때 네트워크 · 파일 I/O 없음(발주 창구는 요청 때 지연 해석).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `root` | rootOptions | cobra | 기존 그대로 |
| `reads` | `*consoleBroker`(지연 생성) | 이 함수 안 `newConsoleBroker` | a241 은 받아 넘기기만 함 |

불변식: `internal/console` 로 건너가는 L3 값은 메서드 다섯(Settings · Ledger · Append · Ready · Submit)의 `consoleBuyLimitView` — 공식 클라이언트 · trading.Service 는 건너가지 않음(`TestA241ConsoleBuySeamCarriesFiveMethods`).

## Branches and early returns

Exact AST return positions: 221:3, 226:3, 230:3, 234:3, 238:3, 242:3, 323:5, 325:4, 341:28, 368:3, 371:3, 372:28, 373:29, 418:4, 496:4, 499:4, 502:4, 514:44, 515:44, 518:2, 521:28

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 211:2` | `if ctx == nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B2 | `if at 220:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B3 | `if at 225:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B4 | `if at 229:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B5 | `if at 233:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B6 | `if at 237:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B7 | `if at 241:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B8 | `if at 246:2` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B9 | `if at 254:2` | `if journalPath != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B10 | `if at 256:3` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B11 | `else at 259:10` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B12 | `if at 263:3` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B13 | `else at 266:10` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B14 | `if at 277:2` | `if dir, derr := engineJournalDir(root); derr == nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B15 | `else at 280:9` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B16 | `if at 288:2` | `if os.Getenv("TOSSOS_CONTAINER") == "1" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B17 | `else at 291:9` | `} else if self, serr := binstamp.SelfPath(); serr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B18 | `if at 291:9` | `} else if self, serr := binstamp.SelfPath(); serr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B19 | `else at 293:9` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B20 | `if at 295:3` | `if cerr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B21 | `else at 303:10` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B22 | `if at 297:4` | `if updater, uerr := localupdate.New(self); uerr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B23 | `else at 299:11` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B24 | `if at 306:4` | `if updater != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B25 | `if at 310:4` | `if uerr != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B26 | `else at 312:11` | `} else {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B27 | `if at 319:2` | `if engineDir != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B28 | `if at 322:4` | `if err != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B29 | `if at 336:2` | `if engineBoot != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B30 | `if at 343:2` | `if engineBootNote != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B31 | `if at 364:2` | `if soakBoot != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B32 | `if at 392:2` | `if engineDir != "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |
| B33 | `if at 493:4` | `if soakBoot != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — a241 는 조건 · 본문을 바꾸지 않음. 직접 시험 없음(`runConsole` 은 시험이 부르지 않는 조립 함수) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `consoleBuyLimitSeam(root, reads)`(a241 새 함수) | 발주 창구 어댑터 | 오류 없음 · I/O 없음(nil = 꺼짐) | `cmd/tossctl/console.go`, `TestA241ConsoleBuySeamCarriesFiveMethods` |
| `console.ListenAndServe` | 기존 | 기존 | AST |

## State mutations and fallbacks

- a241 이 더한 상태 변경 없음. 리터럴 필드 한 줄.

## Safety conclusion

- Safe edit boundary: `console.Options` 리터럴의 필드 한 줄. 분기 · return · 다른 필드는 그대로.
- High-risk impact: yes(간접) — 넘기는 값이 콘솔 지정가 매수 창구임. 이 함수의 분기 · 제어 흐름은 바뀌지 않았고, 창구의 거부 갈래는 `internal/console/a241_buy_order.go` · `cmd/tossctl/a241_console_buy.go`(새 파일)의 시험 · 변이가 잼.
