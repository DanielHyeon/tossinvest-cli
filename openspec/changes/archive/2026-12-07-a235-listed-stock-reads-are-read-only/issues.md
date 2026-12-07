# a235 Issues

## 1. 실응답 미대조

두 경로의 기대값은 동결 스냅숏 `docs/migration/openapi.latest.json`(문서)뿐이다. 실제 브로커 응답은 한 번도 받지 않았다(tasks 4 — 사람 승인 뒤).
스냅숏 자체도 required 를 다 지키지 않는다: `/api/v1/stocks` 의 `etf` 예시 행(069500)에 required `englishName` 이 없다(2026-12-07 측정).
`StockDetail` 은 `englishName` 을 싣지 않아 디코드는 성공하지만, 브로커가 「required」를 늘 지킨다는 가정은 문서 안에서부터 깨져 있다.

## 2. 모르는 종목 응답 계약 미측정

`symbols` 에 모르는 · 상폐 종목이 섞이면 브로커가 행을 빼는지, 400 을 주는지, null 필드 행을 주는지 모른다.
`StockDetails` 는 행 수 · 순서 · 요청 종목과의 대응을 검사하지 않는다(design D1). 행이 빠져도 오류가 아니다.

## 3. required 엄격 검사가 거절할 수 있는 정상 입력

- 목록 5 필드 · 상세 7 필드(`sharesOutstanding` 제외) 중 하나라도 키 없음 · null 이면(symbol 은 빈 문자열도) 묶음 전체가 `ErrServer` 로 실패한다.
- `sharesOutstanding` 은 사람 결정(2026-12-07 넷째 답 1번)으로 **행 단위 결측 표시**가 됐다 — 키 없음 · null · `""` · 0 · 음수 · 숫자 아님은
  `SharesOutstandingMissing = true`, 원문 그대로, 묶음은 실패하지 않는다(design D1). 「음수 · 숫자 아님 = 결측」은 Manager 해석.
- 나머지 필드가 실응답에서 빠져 나오면 「행 단위 보류」로 바꿀지는 사람 결정이다(design D1). 임의로 풀지 않는다.
- 이 오류는 `ErrServer` 라 `ShouldFallback` 이 true 이고 `internal/execgw/retry.go:81` 의 재시도 대상이다 — 결정적 위반이므로 재시도해도 같은 결과다. 소비자가 그 경로를 타면 rate budget 만 쓴다.

## 4. 읽기 전용 못의 범위

- 못(design D2)은 `internal/official/listed_stocks_reads.go` **한 파일**만 지킨다. 다른 파일에 `Client` 메서드를 더하는 것은 못 막는다 — a233 화이트리스트 층의 몫.
- review R1(판정 함수가 `Client` 식별자를 어디서나 허용하던 구멍)은 후속 수리로 닫음 — `Client` 는 메서드 수신자 타입 자리에서만(review.md 「후속 수리」).
- 「상태를 쓰지 않는다」의 예외는 기존 GET 경로가 늘 하는 둘이다: 토큰 갱신(401 → `POST /oauth2/token` · 토큰 캐시 파일 쓰기, design D2 ③)과
  메모리 안 rate budget 기록(`doRequest` → `c.rates.record`, 응답마다 — 외부 리뷰 7 이 「유일한 예외」 문구를 정정). 주문 · 저널 · 계좌 상태 쓰기는 0.
- 판정 함수는 **한 파일의 구문**을 센다 — 타입 검사 · 호출 그래프가 아니다. 같은 패키지 다른 파일에 헬퍼를 두고 이 파일이 부르면 「이 파일이 선언한 함수가 아닌 호출」로 걸리지만,
  이 파일이 선언한 헬퍼의 **본문**도 같은 규칙으로 세므로 우회는 다른 파일에 `Client` 메서드를 직접 더하는 것뿐이다(그건 a233 화이트리스트 층).

## 5. 소비자(a233)가 막아야 할 것 — 적대 리뷰 R3~R6

- `{"result":null}` 은 이제 `ErrServer` 실패다(후속 수리). `{"result":[]}` 은 0 행 · 오류 없음 — 「필터에 맞는 종목 0」을 실패로 볼지는 소비자가 정한다.
- 응답 행은 **Symbol 키로만** 요청 종목과 맞춘다(순서로 맞추면 행 누락 시 오귀속). 요청한 종목 중 응답에 없는 것을 세어 보고 · 보류한다.
- `sharesOutstanding` 은 원문 문자열이다 — 「양의 decimal 인가」는 읽는 쪽(`SharesOutstandingMissing`)이 판정하고, 크기 · 길이(스냅숏 maxLength 30) · 그럴듯함은 소비자 몫.
  소비자는 결측 종목을 0 으로 계산하지 말고 순위에서 빼고 **세어 보고**한다(조용히 빠지면 후보군이 줄어든 것을 아무도 모른다).
- 종목 패턴은 소문자를 허용하고 중복을 거르지 않는다 — 대소문자 · 중복 정리는 호출 전에.
- `/api/v1/stocks` 는 기존 `Stocks`(`cmd/tossctl/instrument_names.go:93`, `internal/ops/read_operations.go:198`)와 rate limit 그룹 `STOCK` 을 공유한다. US 수천 종목 ÷ 200 의 연속 호출이 다른 읽기의 429 를 부를 수 있다 — D4 · a233 에서 호출 간격을 정한다.

## 6. 실응답에서 본 것(2026-12-07 표본 4회 — `analysis/measurements/real-response-2026-12-07.txt`)

- **`securityType=STOCK` · `commonShare=true` 필터를 통과하는 채권이 있다.** NASDAQ 앞 200 종목 중 3(`ADAMG` · `ADAMH` · `ADAMI`, 이름 「… 채권(… %)」),
  셋 다 `sharesOutstanding` 이 `"0"` 이라 결측 표시가 가른다. 발행주식수가 0 이 아닌 비주식이 같은 필터를 통과하는지는 이 표본으로 모른다 —
  a233 후보군은 시가총액 상위라 작은 종목은 순위 밖이지만, 「필터 = 보통주」라고 가정하지 않는다(후보군 구성 때 이름 · 유형을 리포트에 남길 것).
- 상세 응답의 행 순서는 요청 순서도 종목 정렬 순서도 아니다(KR · US 둘 다) — Symbol 키로만 대응.
- 이 표본에서 0 이었던 것(= 없음이 아님): required 필드 결측 · null, 스냅숏 밖 키, 요청했는데 응답에 없는 종목, 소수점 든 `sharesOutstanding`.
- 안 잰 것: 모르는 · 상폐 종목이 섞인 `symbols`(issues 2 그대로), KOSDAQ · NYSE · AMEX, rate limit 헤더 · 연속 호출 간격.

