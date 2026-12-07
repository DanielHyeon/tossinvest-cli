# a235 Design

## Context — 증거

- base `5bc3ac536`. CodeGraph 1.6.7(`codegraph_explore`, 2026-12-07) + `rg` + 동결 스냅숏 `docs/migration/openapi.latest.json`.
- 기존 GET 경로의 AST 열거(`analysis/ast-evidence/Client.{get,getWithHeaders,send}.ast.json`, `go run ./tools/logic-map`):
  - `Client.get`(249~251 행): 분기 0, 호출 1 — `c.getWithHeaders`(250 행).
  - `Client.getWithHeaders`(407~426 행): 분기 3(B1 질의 유무 409 · B2 요청 생성 실패 415 · B3 추가 헤더 range 419), 요청 생성 호출은
    `http.NewRequestWithContext` 하나(414 행 — 그 줄의 메서드 인자는 `http.MethodGet`), 끝은 `c.send`(425 행).
  - `Client.send`(335~381 행): 분기 9, `makeReq` 호출 둘(340 · 365 행 — 401 뒤 재시도도 **같은 `makeReq`** 로 요청을 다시 만든다),
    `c.tm.token` · `c.tm.refresh`(토큰 — `POST /oauth2/token` 은 `tokenManager.exchange` 에 있다, a166 `sites.json` 348 행).
  - 이 열거가 뒷받침하는 주장은 하나다: **`c.get` 으로 나가는 `/api/` 요청은 재시도까지 전부 GET 이고 `c.get` 은 추가 헤더를 넘기지 않는다(nil).**
    이 change 는 그 주장을 읽기로만 믿지 않고 D2-③ 의 요청 전수 기록 시험으로도 잰다.
- 패키지 안 쓰기 동사 자리(`rg`, 시험 제외): `client.go:391` DELETE(`deleteAcct`), `client.go:451` POST(`postWithHeaders`), `token.go:143` POST(토큰).
- 스냅숏 계약:
  - `GET /api/v1/stocks/all`(operationId `listStocks`, Rate Limits Group `STOCK_ALL`): 질의 `market`(필수, enum 7: KOSPI · KOSDAQ · NYSE · NASDAQ · AMEX · KR_ETC · US_ETC),
    `status`(SCHEDULED · ACTIVE · DELISTED, 기본 ACTIVE), `securityType`(enum 9), `commonShare`(boolean). 「symbol 오름차순 … 페이지네이션 없이 한 번에 반환」.
    행 `ListedStock` — required 5: `symbol` · `name` · `securityType` · `isCommonShare` · `isinCode`. **`market` · `sharesOutstanding` 없음.**
  - `GET /api/v1/stocks`(Rate Limits Group `STOCK`): 질의 `symbols`(필수, 「콤마로 구분하여 최대 200건」, pattern `^[A-Za-z0-9.,\-]+$`).
    행 `StockInfo` — required 10: `symbol` · `name` · `englishName` · `isinCode` · `market` · `securityType` · `isCommonShare` · `status` · `currency` · `sharesOutstanding`
    (`sharesOutstanding`: string, decimal, 「발행주식수」). nullable 은 `listDate` · `delistDate` · `leverageFactor` · `koreanMarketDetail` 뿐.
- **안 잰 것:** 두 경로의 실응답(스냅숏은 문서다). 모르는 종목이 섞인 `symbols` 에 브로커가 무엇을 돌려주는지(행 누락 · 400). → D4.

## Decisions

### D1 — 메서드 둘, 새 파일 하나

파일 `internal/official/listed_stocks_reads.go`.

```go
type ListedStocksQuery struct {
	Market       string // 필수. 값의 옳고 그름은 브로커가 판정(400)
	Status       string // 빈 값이면 보내지 않음 → 브로커 기본(ACTIVE)
	SecurityType string // 빈 값이면 보내지 않음 → 전체 유형
	CommonShare  *bool  // nil 이면 보내지 않음 → 보통주 · 우선주 전체
}
type ListedStock struct {
	Symbol, Name, SecurityType string
	IsCommonShare              bool
	IsinCode                   string
}
type StockDetail struct {
	Symbol, Name, Market, Currency, Status, SecurityType string
	IsCommonShare                                        bool
	SharesOutstanding                                    string // 브로커 원문 그대로(키 없음 · null 이면 "") — 0 으로 채우지 않음
	SharesOutstandingMissing                             bool   // 발행주식수 결측(사람 결정 2026-12-07) — true 면 위 값을 수로 쓰지 않음
}
func (c *Client) ListedStocks(ctx context.Context, q ListedStocksQuery) ([]ListedStock, error)
func (c *Client) StockDetails(ctx context.Context, symbols []string) ([]StockDetail, error)
```

- 둘 다 `c.get(ctx, path, url.Values, &raw)` 한 번. 질의는 `url.Values.Encode()`(키 정렬 — 기존 `Stocks` 와 같은 인코딩).
- **요청 전 거절(HTTP 0회):** `ListedStocks` 는 `Market == ""`. `StockDetails` 는 종목 0개 · 200개 초과 · `^[A-Za-z0-9.\-]+$` 밖 종목
  (콤마가 든 종목은 요청의 뜻을 바꾼다). enum 값 검사는 넣지 않는다 — 브로커가 400 으로 판정하고, 같은 목록을 두 곳에 두지 않는다.
- **응답 계약 위반은 읽기 전체 실패:** wire 구조체의 필드를 포인터로 받아, 위 구조체에 싣는 필드 중 required 인 것(목록 5 전부 · 상세는 `sharesOutstanding` 을 뺀 7)이
  키 없음 · null 이면 `ErrServer` 를 감싼 오류(행 번호 · 필드 이름 포함)를 돌려주고 행은 하나도 돌려주지 않는다. `symbol` 은 빈 문자열도 위반.
  기본값(false · "")으로 조용히 채우지 않는다 — `isCommonShare` 가 빠진 행이 「우선주」로 읽혀 후보군에서 말없이 빠지는 것이 그 모양이다.
  - **이 가드가 거절하는 정상 입력:** 브로커가 실제로 일부 종목에 위 필드를 안 주면 그 종목이 든 묶음(최대 200) 전체가 실패한다.
    스냅숏은 required · non-nullable 이라 적지만 실응답은 안 쟀다(D4). 실제로 그렇다면 「행 단위 보류」로 바꾸는 것은 사람 결정이다 — 임의로 풀지 않는다.
- **발행주식수 결측은 행 단위 표시(사람 결정 2026-12-07 넷째 답 1번 — 원문 「값이 없거나 0이면 결측으로 표시(0으로 채우지 말 것)」):**
  `sharesOutstanding` 만은 묶음을 실패시키지 않는다. 판정은 이 파일 한 곳(`sharesOutstandingMissing(raw *string) bool` 류의 비공개 함수 하나)이다.
  - **값 있음** = `^[0-9]+(\.[0-9]+)?$` 에 맞고 0 이 아닌 숫자(`1`~`9`)가 하나라도 있다 → `SharesOutstanding` = 원문, `SharesOutstandingMissing` = false.
  - **결측** = 그 밖 전부: 키 없음 · null · `""` · 0(`"0"` · `"0.0"` · `"000"`) · 음수 · 숫자가 아닌 글자 · 지수 표기 · 앞뒤 공백.
    → `SharesOutstandingMissing` = true, `SharesOutstanding` = **브로커 원문 그대로**(키 없음 · null 이면 `""`). `"0"` 을 지어 넣지 않고, 원문 `"0"` 을 지우지도 않는다
    (무엇을 받았는지가 증거다). 행은 그대로 돌려주고 같은 묶음의 다른 행은 영향받지 않는다.
  - 「음수 · 숫자 아님」을 결측에 넣은 것은 Manager 해석이다(원문은 「없거나 0」): 한 행의 깨진 값이 199 행을 버리게 하지 않고, 결측은 후보에서 빠지는
    보수 방향이다. 다르게 정하면(묶음 실패) 이 줄과 시험 하나를 바꾼다.
  - **이 규칙이 통과시키는 것:** 양의 decimal 이면 크기 · 자릿수는 안 본다(`"1"` · 30 자리 수 모두 값 있음) — 값의 그럴듯함 판정은 소비자 몫(issues 5).
  - 소비자(a233)는 `SharesOutstandingMissing` 이 true 인 종목을 시가총액 순위에서 빼고 「발행주식수 결측」으로 **세어 보고**한다 — 0 으로 계산해 맨 아래에 두지 않는다.
  - 패키지 수준 `var` 는 정규식 둘로 이름 고정: `stockDetailSymbolPattern` · `sharesOutstandingPattern`(D2 ① 의 예외 목록을 정확히 이 둘로).
- **`result` 가 null 이면 읽기 실패(`ErrServer`):** 계약은 배열이다. 기존 `unwrapAndDecode` 는 `{"result":null}` 을 오류 없이 통과시켜
  0행 성공이 된다(구현 리뷰 R3, 2026-12-07) — 「목록이 비었다」와 「브로커가 목록을 안 줬다」가 같은 모양이 된다. 디코드 뒤 슬라이스가 nil 이면
  (빈 배열 `[]` 은 nil 이 아니다) 위반으로 본다. 빈 배열은 정상(필터에 맞는 종목 0)이라 거절하지 않는다.
- 요청 전 거절 오류는 `ErrServer` · `ErrAuth` · `ErrTransport` 어느 것도 감싸지 않는다(호출자의 인증 정지 · 재시도 분류가 오작동하지 않게).
- 응답 행 수 · 순서 · 요청 종목과의 대응은 검사하지 않는다(모르는 종목의 계약을 안 쟀다 — 추측을 가드로 세우지 않는다). 행은 브로커 순서 그대로.
- 기존 `Stocks` 를 넓히지 않는 이유: `domain.Quote` 출력(a163 골든 · a169 `security_type`)이 걸려 있고 기존 함수 본문 편집이 된다.

### D2 — 읽기 전용 못 3종(사용자 조건)

「읽기 전용이라고 이름 붙인 함수가 안에서 주문 의도를 만들 수 있으면 화이트리스트를 우회하는 문」 — 이름이 아니라 **파일이 닿을 수 있는 것 전부**를 센다.
시험 파일 `internal/official/a235_listed_stocks_read_only_test.go`.

① **시그니처 · 선언 고정(AST):** 파일의 exported 타입 = {`ListedStocksQuery`, `ListedStock`, `StockDetail`}, exported 메서드 = {`ListedStocks`, `StockDetails`},
   exported 함수 0. 두 메서드의 인자 · 반환 타입 문자열이 D1 과 같다. 구조체 필드 타입 ⊆ {`string`, `bool`, `*bool`, `*string`}(함수 · 인터페이스 · `*Client` 를 실을 수 없다).
   패키지 수준 `var` 0(정규식 둘은 예외로 이름을 고정: `stockDetailSymbolPattern` · `sharesOutstandingPattern` — 둘 다 초기화식은 `regexp.MustCompile(문자열 리터럴)`) · `init` 0 · `go` 문 0.
   **허용 목록은 전부 시험 파일의 리터럴이다(사람 결정 2026-12-07 넷째 답 1번 「화이트리스트 심볼 목록은 시험에 고정」):** exported 이름 · 허용 import ·
   허용 파일 밖 이름 · 허용 `var` 이름. 생산 코드에서 읽어 오지 않는다 — 목록을 늘리려면 시험을 고쳐야 한다.

② **닿는 것 전수(AST, 판정 함수 하나 `listedStocksReadOnlyViolations(src) []string`):**
   - import ⊆ {`context`, `fmt`, `net/url`, `regexp`, `strconv`, `strings`} — 모듈 내부 import 0(`orderintent` · `trading` · `journal` · `domain` 포함),
     `net/http` · `os` · `reflect` · `unsafe` 0.
   - 메서드 수신자 식별자의 **모든 사용**이 `c.get(…)` 호출의 수신자 자리다. 그 밖의 사용(`c.post` · `c.getAcct` · `c.hc` · `c.accountSeq` · `d := c` ·
     인자로 넘김)은 위반 — 별칭으로 돌아가는 길을 사용 자리 수로 닫는다.
   - 파일 밖 패키지 식별자: `go/parser` 의 미해소 식별자(`ast.File.Unresolved`)가 Go universe ∪ {`Client`, `ErrServer`} ∪ 허용 import 의
     패키지 이름 안에 있다. (`buildOrderCreate` · `New` · `postWithHeaders` 같은 같은-패키지 이름은 여기서 걸린다.)
     **정정(구현 실측 2026-12-07, go1.26.5):** `Unresolved` 에는 import 한 패키지 이름(`context` · `url` · `fmt` …)도 들어간다 — 처음 적은
     「universe ∪ {`Client`, `ErrServer`}」만으로는 실제 파일도 위반이 된다. 패키지 이름은 import 허용 목록이 먼저 거른다.
   - **`Client` 식별자는 메서드 수신자 타입 자리에서만 나온다**(구현 리뷰 R1 · Manager 변이 M9 · M14 로 실측한 구멍, 2026-12-07):
     위 규칙만으로는 `x := &Client{}; x.post(…)` · `new(Client).deleteAcct(…)` · `(*Client).post` · `func h(x *Client)` 가 위반 0 이었다.
     오늘 요청이 안 나가는 것은 영값 `Client` 의 `tm` 이 nil 이라 먼저 패닉하기 때문이다 — 우연이 닫아 둔 문이다.
     수신자 선언 밖의 `Client` 사용(복합 리터럴 · `new` · 메서드 식 · 인자 · 변수 · 필드 타입 · 패키지 `var` 초기화식)은 전부 위반.
   - **호출은 허용 목록 안에서만(외부 리뷰 1 · 6, 2026-12-07):** 식별자 규칙만으로는 `ctx.Value("w").(interface{ post(…) error })` 로 받은 값의
     `.post(…)` 호출이 위반 0 이었다(선택자 이름은 미해소 식별자가 아니고, 수신자 `c` 를 가린 지역 변수는 다른 객체다). `fmt.Println` · 지역 구조체의
     `func()` 필드 호출도 같았다. 그래서 파일의 **모든 호출식**을 센다: 선택자 호출의 메서드 이름 ⊆ 시험 리터럴 목록(지금 파일이 쓰는 것만 —
     `get` · `Set` · `Errorf` · `FormatBool` · `Join` · `ContainsAny` · `MustCompile` · `MatchString` 류), 식별자 호출 ⊆ {`make` · `append` · `len` ·
     이 파일이 선언한 함수}. 그 밖의 호출(`post` · `Value` · `Println` · 함수 값 호출 · 형 변환 아닌 괄호 호출)은 위반.
     형 단언 · 메서드를 가진 `interface` 리터럴 · 함수 리터럴 · 함수 타입 필드는 파일에 0(지금 0 — 길 자체를 닫는다).
   - **파일 밖 이름에 쓰지 않는다:** 대입 · `++`/`--` · `&` 의 대상 뿌리 식별자가 미해소(파일 밖)면 위반 — `ErrServer = …` 로 패키지 sentinel 을 바꾸는 길.
   - **양성 대조군:** 같은 판정 함수에 위반을 심은 소스 문자열(`c.post` · `c.getAcct` · `d := c` · `c.accountSeq.Store(1)` · `buildOrderCreate(…)` · `import "os"` ·
     `import ".../internal/orderintent"` · `&Client{}` · `new(Client)` · `(*Client).post` · `func h(x *Client)` · 패키지 `var` 초기화식의 `new(Client)` · 외부 리뷰의 넷: `ctx.Value` 형 단언 뒤 `.post` · `fmt.Println` · `ErrServer = …` · 지역 구조체 `func()` 필드 호출)을 넣어 각각 그 위반이 이름과 함께 나오는지 단언한다. 실제 파일은 위반 0.

③ **나간 요청 전수(행동):** 실제 `Client`(`New` + `WithBaseURL` + `WithHTTPClient`)를 요청을 전부 기록하는 `httptest` 서버에 붙인다 — 생산 경로가 직접 돈다.
   메서드마다 (a) 정상, (b) 첫 응답 401 → 토큰 갱신 → 200. 단언: `/api/` 요청은 전부 `GET`, 경로는 그 메서드의 경로 하나, 질의는 기대 문자열 그대로,
   본문 길이 0, `X-Tossinvest-Account` 헤더 없음, 요청 수는 (a) 1 · (b) 2. `/api/` 밖 요청은 `POST /oauth2/token` 뿐(기존 인증 — 이름을 적어 둔다).
   요청 전 거절 사례는 `/api/` 요청 0.

### D3 — 계약은 스냅숏에서 읽는다

시험이 `docs/migration/openapi.latest.json` 을 읽어 (i) 두 경로의 메서드가 `get` 뿐임, (ii) `ListedStock.required` = 코드가 검사하는 required 집합,
(iii) `StockDetail` 이 싣는 wire 8 필드 ⊆ `StockInfo.required`(`SharesOutstandingMissing` 은 wire 필드가 아니다), (iv) 스냅숏의 응답 예시를 가짜 서버로 흘려 디코드 성공을 단언한다.
설계 산문의 필드 목록이 아니라 동결 파일이 기대값이다.

### D4 — 실응답 대조(사람 승인 뒤)

실 호출 4회: `stocks/all` 2(KOSPI · NASDAQ, `securityType=STOCK` · `commonShare=true`) + `stocks` 2(KR 한 묶음 · US 한 묶음 — 앞 응답의 앞쪽 종목).
응답 본문 원문을 `analysis/measurements/` 에 저장하고(공개 시장 데이터 — 계좌 정보 없음. 요청 헤더 · 토큰은 저장하지 않는다. **예외: 4xx 본문은 저장하지 않고 sha256 · 바이트 수만 남긴다** — 서버가 요청 값을 되울릴 수 있다, 외부 리뷰 3), 그 원문을 가짜 서버로 흘려
실제 디코더가 받는지 시험으로 고정한다. 규칙은 a233 의 실 호출 규칙 그대로(`--config-dir ~/.config/tossctl-a184` 에 해당하는 전용 키 디렉터리 · 새 토큰 캐시 금지 ·
계좌 · 주문 조회 0 · 401/429 면 정지 · 엔진 타이머 시각 회피). 승인이 없으면 실행하지 않고, 종결은 사람 결정(승인 대기 또는 「실응답 미대조」 표지로 종결 후 a233 5.2 에서 대조)을 따른다.

**승인 기록(사람 결정 2026-12-07 넷째 답 2번 — 원문):** 「실응답 표본 4회 승인 — 오늘 09:00 이후 아무 때나. 재시도 필요하면 총 6회까지는 묻지 말고 진행」.
- 상한: `/api/` HTTP 시도 **총 6**(계획 4 + 재시도 2). 401 뒤 자동 재시도도 1 로 센다. 6 을 넘기려면 다시 묻는다. 401 · 429 는 재시도하지 않고 멈춘다(위 규칙이 우선).
- 시각: 2026-12-07 09:00 KST 이후, a184 타이머(09:40 · 16:30) 앞뒤 10 분은 피한다. 날짜가 바뀌면 승인은 끝난다.
- 표본 종목(시험에 고정): KR 묶음 · US 묶음은 앞 응답(`stocks/all`)의 **앞쪽 200 종목**(계약 상한 — 호출 수는 같고 결측을 셀 행이 가장 많다).
  실제로 보낸 종목 목록은 `internal/official/testdata/a235/` 에 파일로 두고 재생 시험이 개수(200) · 응답 행과의 대응(Symbol 키)을 단언한다.
- 원문 · 종목 목록은 change 디렉터리가 아니라 **`internal/official/testdata/a235/`** 에 둔다 — archive 가 change 경로를 옮겨도 재생 시험이 안 깨지게
  (측정 기록 `analysis/measurements/real-response-2026-12-07.txt` 는 그 경로와 sha256 을 인용한다). 본문은 gzip, 요청 헤더 · 토큰 · 자격 증명은 저장 0.
- 하네스: `analysis/harness/realresponse/main.go`(빌드 태그 `a235live` — 태그 없는 `go build ./...` · `go vet ./...` · 게이트에 안 잡힌다).
  실제 `official.Client` 에 응답 본문을 받아 적는 `RoundTripper` 를 끼운다(생산 경로가 직접 돈다). `/api/` 시도 수 상한 6 은 **보내기 전에** 거절하고,
  `/api/` 응답이 401 · 429 면 그 뒤 요청을 전부 거절한다. 토큰 파일이 없으면 실행 거부(새 캐시 금지). `--dry-run` 은 보낼 요청 넷을 출력만 한다.
  상한 · 정지 로직은 가짜 서버 시험 하나로 고정한다(실 호출 전에 GREEN).
- 실응답에서 발행주식수 결측(위 D1)이 몇 행인지 센다 — 0 이어도 「이 표본에서 0」이지 「결측 없음」이 아니다.

### D5 — 검증

- 선택 시험: `go test ./internal/official/ ./internal/accountbudgetruntime/`(a166 census — 새 메서드가 `hc.Do` 자리를 안 늘리는지), `go vet` 같은 범위, `gofmt -l`.
  전체 시험 · 전체 게이트는 종결(tasks 5) 때 완료 게이트로만 돈다.
- FLM/BTM: `not-applicable` — 기존 Go 함수 본문 편집 0(새 파일 · 새 시험 파일만). 기존 함수 내부를 근거로 든 주장은 Context 의 AST 산출물 3개가 받친다.
- 변이 원장 · 다중 적대 리뷰: `not-applicable`(proposal Impact). Manager 가 사본에서 변이를 직접 심어 본다(무변이 대조군 전후 GREEN, 원본 sha · HEAD 확인):
  `c.get`→`c.post` · `c.getAcct`, `c.accountSeq.Store` 삽입, 별칭 `d := c`, required 검사 하나 삭제, 200 상한 삭제, 빈 market 거절 삭제, 종목 패턴 완화,
  빈 `Status` 를 그대로 전송, 오류에 `ErrServer` 누락.
  결측 규칙(넷째 답 1번): 결측을 `"0"` 으로 채움, 0 을 값 있음으로 통과, 키 없음을 묶음 실패로 되돌림, 결측 행을 버림, 결측 표시를 늘 false, 원문 `"0"` 을 `""` 로 지움,
  음수 · 지수 표기를 값 있음으로 통과.

## Risks / Trade-offs

- 엄격한 required 검사가 실응답에서 과하게 거절할 수 있다(D1 「거절하는 정상 입력」) — D4 로 잰다.
- ②의 「미해소 식별자」는 `go/parser` 의 파일 단위 해소에 기댄다(같은 패키지 다른 파일의 이름은 미해소로 남는다 — 그래서 잡힌다). 양성 대조군이 그 동작을 고정한다.
- 읽기 전용 못은 **이 파일**을 지킨다. 다른 파일에 `Client` 메서드를 더하는 것은 못 막는다 — a233 쪽 화이트리스트(3층 단언)가 그 층이다.
