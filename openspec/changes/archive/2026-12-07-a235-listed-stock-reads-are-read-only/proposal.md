# a235 — 종목 목록 · 발행주식수 읽기는 읽기 전용 메서드로 따로 둔다

## Why

a233(레인 A · B 종이 계좌 비교)의 후보군은 「KOSPI 시가총액 상위 200 · US 시총 상위 500」이다. 시가총액 = 발행주식수 × 종가라서
도구가 **시장별 종목 목록**과 **종목별 발행주식수**를 읽어야 하는데, `internal/official` 에는 둘 다 읽는 메서드가 없다
(base `5bc3ac536`, `rg` · CodeGraph 1.6.7):

- 종목 목록 `GET /api/v1/stocks/all` — 읽는 코드 0(`rg "stocks/all"` 의 Go 적중 0, 문서 4건뿐).
- 발행주식수 — `GET /api/v1/stocks` 의 `sharesOutstanding` 에만 있다. 기존 `Client.Stocks`(`stock_reads.go:44`)는 같은 경로를 읽지만
  wire 구조체 `apiStockInfo`(`stock_reads.go:30-40`)에 그 필드가 없어 버린다.

**계약 정정(동결 스냅숏 `docs/migration/openapi.latest.json` 을 읽어 확인):** `/api/v1/stocks/all` 의 행(`ListedStock`)은
`symbol · name · securityType · isCommonShare · isinCode` 다섯뿐이다 — **시장 · 발행주식수가 없다.** a233 `design.md` 58 행의
「종목 목록·발행주식수 | 공식 `/api/v1/stocks/all`」은 틀렸고, 발행주식수는 `/api/v1/stocks`(`StockInfo`, 한 번에 최대 200 종목)에서 받아야 한다.
그래서 이 change 는 읽기 메서드를 **둘** 더한다.

사용자 결정(2026-12-07 세 번째 답 4번): 「읽기 전용 메서드를 추가하는 작은 change 로 따로 만드세요. 조건: **그 change 의 메서드는 주문 · 상태를
쓰지 않는다는 것을 시그니처와 시험으로 못 박으세요.** 읽기 전용이라고 이름 붙인 함수가 안에서 주문 의도를 만들 수 있으면 화이트리스트를 우회하는 문이 됩니다.」
승인 문구는 「종목 목록 읽기」다 — 둘째 메서드(발행주식수)는 위 계약 정정 때문에 Manager 가 같은 목적 · 같은 조건으로 넣었고, 사용자가 확인했다(2026-12-07 넷째 답 1번 「포함 — 단 읽기 전용임을 시험으로 박고, 값이 없거나 0이면 결측으로 표시(0으로 채우지 말 것), 화이트리스트 심볼 목록은 시험에 고정」 — tasks 1.4).

## What Changes

새 파일 `internal/official/listed_stocks_reads.go` 하나(+ 시험 파일). **기존 Go 함수 본문 · 기존 타입은 한 줄도 고치지 않는다.**

- `Client.ListedStocks(ctx, ListedStocksQuery) ([]ListedStock, error)` — `GET /api/v1/stocks/all`.
- `Client.StockDetails(ctx, symbols []string) ([]StockDetail, error)` — `GET /api/v1/stocks`, `Stocks` 가 버리는 필드(발행주식수 등)를 원문으로 돌려준다.
  발행주식수가 없거나 0 이면 그 행에 결측 표시를 달고 0 으로 채우지 않는다(묶음은 실패하지 않는다).
- 읽기 전용 못 3종(design D2): ① 시그니처 · import 고정, ② 파일 안 호출 전수(AST) — 수신자 호출은 `c.get` 하나, ③ 실제 `Client` 를 가짜 서버에 붙여 나간 요청 전수 기록.

## Non-goals

- `tossctl` 명령 · 출력 · `domain` 타입 · `hybrid` · `ops` · `mcp` 배선(읽는 쪽은 a233 도구뿐 — 생기면 그 change 가 한다).
- 기존 `Stocks` · `apiStockInfo` · `adaptStocks` 수정(a163 골든 · a169 출력 계약이 걸려 있다).
- 목록 캐시 · 페이지네이션(API 가 한 번에 준다) · 재시도 정책 · rate limit 대기(`doRequest` 가 예산을 기록만 한다).
- a233 쪽 화이트리스트 · `officialReader` 인터페이스 추가(a233 이 한다), 실 호출(사람 승인 — tasks 4).

## Capabilities

### Modified Capabilities

- `official-read-compatibility`: 종목 목록 · 종목 상세(발행주식수) 읽기 requirement 추가.

## Impact

- 생산 코드: `internal/official/listed_stocks_reads.go`(신규). 그 밖의 `internal/` · `cmd/` · `go.mod` diff 0.
- 위험 등급: `internal/official` 은 인증 · 주문 메서드가 사는 패키지지만 이 change 는 계좌 헤더 없는 시장 데이터 GET 둘을 **더할 뿐**이고
  주문 · 인증 · 토큰 경로의 기존 함수를 고치지 않는다 → High-risk 편집 아님. 변이 원장 · 다중 적대 리뷰는 `not-applicable`(비례 원칙, 기존 함수 편집 0 ·
  게이트 판정 변경 0). 대신 읽기 전용 못 3종과 Manager 변이 검증(design D5)을 둔다.
- 토글: 새 메서드를 부르는 생산 코드가 0 이므로 엔진 · 콘솔 · CLI 동작은 바이트 그대로다(안전 불변식 3).
- a166 census: 새 메서드는 `c.get` → `doRequest` 를 타므로 `hc.Do` 자리가 늘지 않는다 — `internal/accountbudgetruntime` 시험으로 확인한다(a189 · a192 선례).
