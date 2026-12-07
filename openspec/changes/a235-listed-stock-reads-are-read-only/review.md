# a235 Review

## 3.1 구현자 gstack `review` — r1 (2026-12-07, base `5bc3ac536`, HEAD `139452abe` + 미커밋 구현)

- 범위: `internal/official/listed_stocks_reads.go`(신규) · `a235_listed_stocks_test.go` · `a235_listed_stocks_read_only_test.go` · `docs/pm` Story 등록 · `analysis/`.
- 디스패치: specialist 5(testing · maintainability · security · performance · simplification) + Red Team(DIFF_LINES 1935 > 200) + Claude 적대 패스.
  건너뜀: api-contract · data-migration · design · state-machines(scope 미검출).
- Codex 외부 패스: **실행 안 함** — 이 작업의 규칙 「외부 네트워크 호출 0」(코드를 외부 모델로 보냄). outside coverage 없음.
- Gate scan: `GATE_SUMMARY: listed=2 eligible=0` — 추가된 시험 파일 2개뿐, 완화 0. banned-terms · approval-classes 목록 없음.
- 결과: maintainability · security · performance **NO FINDINGS**. 막는(Blocks: yes) 결함 0.
- 리뷰 횟수: 1회(+ 하네스 수리 뒤 하네스만 재실행 확인). 지시 상한 2회 안.

### 처분

| # | 출처 | 지적 | 처분 |
|---|---|---|---|
| R1 | testing(7) · 구현자 핵심 패스 | D2 ② 판정이 `Client` 식별자를 어디서나 허용 — 파일 안에서 `x := &Client{}; x.post(…)` · `new(Client).deleteAcct(…)` 를 만들면 위반 0. **실측**(사본 `internal/a235-probe-<pid>`, 끝나고 삭제): 두 본문 모두 `violations=[]`. 영값 Client 는 `send` 에서 `c.tm` nil 로 요청 전에 패닉하므로 오늘 실제로 나가는 요청은 없음(우연에 기댐) | **보고만(새 가드)** — design D2 ② 가 허용 집합을 universe ∪ {Client, ErrServer} 로 정함. 수리안: 「`Client` 는 메서드 수신자 타입 자리에서만」 규칙 + 그 규칙만 내는 문구의 양성 대조군. Manager 결정 대기 |
| R2 | simplification(advisory) | `a235SortedKeys` · 427 행 클로저 → `slices.Sorted(maps.Keys(m))` | **적용 안 함** — advisory 는 승인 없이 적용하지 않음, 시험 파일만 13 행 |
| R3 | adversarial #1 | `{"result":null}` 이 0 행 · nil 오류로 성공(기존 `unwrapAndDecode`), 행 수 · 요청 종목 대응 미검사 | **보고만** — design D1 「행 수 · 순서 · 대응은 검사하지 않는다」. 소비자(a233) change 의 필수 입력으로 `issues.md` §5 |
| R4 | adversarial #2 · #6 | `sharesOutstanding` 의 decimal · maxLength 30 미검사, symbol 밖 필드의 빈 문자열 허용 | **보고만(새 가드)** — design D1 「해석은 읽는 쪽」. `issues.md` §5 |
| R5 | adversarial #3 | 응답 행 ↔ 요청 종목 대응을 순서로 맞추면 오귀속, 소문자 · 중복 종목 미거름 | **보고만** — 소비자 계약(Symbol 키 조인). `issues.md` §5 |
| R6 | adversarial #4 | 계약 위반을 `ErrServer` 로 분류 → `ShouldFallback`(`errors.go:66`) true · `internal/execgw/retry.go:81` 재시도 대상 | **보고만** — design D1 이 정한 분류. 결정적 위반의 재시도 비용은 소비자 쪽 위험으로 `issues.md` §5 |
| R7 | adversarial #5 | `encoding/json` 키 대소문자 무시 · 중복 키 마지막 값 | **보고만** — 기존 패키지 전체가 같은 디코더(`unwrapAndDecode`) |
| R8 | adversarial #7 · #8 | 본문 상한 없음(기존 `doRequest`), `STOCK` rate limit 그룹을 기존 `Stocks` 와 공유 | **보고만** — 기존 코드 · D4 실측 항목 |
| R9 | adversarial #9 | 읽기 전용 못은 이 파일만 | 이미 design Risks · `issues.md` §4 |
| R10 | red-team(8) | `mutate.py` 루트가 `parents[5]` 고정 깊이 — 아카이브 뒤 재실행 불가 | **수리** — `git rev-parse --show-toplevel` 로 유도 |
| R11 | red-team(6) | 하네스 사본이 모듈 안에 있는 동안 소스 전수 시험(a112 · a166 census)이 그 사본을 셈, SIGTERM 시 finally 미실행으로 사본 잔류 | **수리** — 남은 `internal/a235-mut-*` 가 있으면 시작 거절, SIGTERM → `sys.exit` 로 finally 실행. 「하네스 실행 중 같은 worktree 에서 다른 go test 금지」는 이 파일 머리에 적음 |
| R12 | red-team | tasks 체크박스 미갱신 → tracker 낡음 | **수리** — 한 task 체크 · tracker 재생성 |

수리 R10 · R11 뒤 `mutate.py` 재실행: 무변이 대조군 전후 GREEN, 20/20 CAUGHT, 원본 sha · HEAD 불변, 사본 삭제(`analysis/verify/mutation.txt`).

### 남은 것 (Manager 3.2)

- R1 은 design D2 ② 의 「파일이 닿을 수 있는 것 전부」 주장과 어긋남 — 규칙을 더할지 결정 필요.
- design D2 ② 의 허용 집합 정정: `go/parser` 는 import 한 패키지 이름도 `ast.File.Unresolved` 에 남김(go1.26.5 실측 — `context` · `url` · `fmt` 가 목록에 나옴).
  그래서 시험은 허용 집합에 허용 import 6 개의 패키지 이름을 더함(`a235AllowedUnresolved`). design 문서는 고치지 않음.

## 3.2 Manager 검증 1차 (2026-12-07, 커밋 `c551cf2f0`)

- 선택 시험 · vet · gofmt · strict 재실행 통과, 기존 Go 파일 diff 0, 생산 코드 design D1 일치.
- 사본 변이 16 — 하네스는 **Manager 세션 스크래치패드(저장소 밖)** 에 있음. 무변이 대조군 전후 rc 0, 원본 sha `0c1870a18d24e9bb` 전후 동일, HEAD 동일, 사본 삭제.

| 변이 | 결과 |
|---|---|
| M1 목록 경로 → /api/v1/orders | CAUGHT |
| M2 상한 `>` → `>=` | CAUGHT |
| M3 0개 거절 삭제 | CAUGHT |
| M4 상세 name 검사 삭제 | CAUGHT |
| M5 목록 isinCode 검사 삭제 | CAUGHT |
| M6 `v.Set("market", strings.ToUpper(q.Market))` | **SURVIVED** — 시험의 market 이 전부 대문자 |
| M7 구분자 `;` | CAUGHT |
| M8 Market 에 Currency | CAUGHT |
| M9 `func a235Sneaky() { x := &Client{}; _ = x }` | **SURVIVED** — 판정 함수가 `Client` 를 어디서나 허용(R1) |
| M10 위반 때 앞 행 반환 | CAUGHT |
| M11 `StockDetail.IsCommonShare` true 고정 | **SURVIVED** — 상세 fixture 가 전부 true |
| M12 상한 201 | CAUGHT |
| M13 상세 경로 → /stocks/all | CAUGHT |
| M14 패키지 `var` 초기화식 안 `new(Client)` | **SURVIVED** — R1 과 같은 구멍 |
| M15 `v.Set("securityType", "STOCK")` 고정 | **SURVIVED** — 시험의 유형이 전부 STOCK |
| M16 CommonShare 뒤집기 | CAUGHT |

결정: R1 은 넣는다(사용자 조건의 못이 뚫린 것), `{"result":null}` 은 읽기 실패(R3 중 이 부분만, design D1 · spec 시나리오 추가), 살아남은 변이는 시험으로 닫는다.

## 후속 수리 (2026-12-07, 커밋은 이 절과 같은 커밋)

- RED → GREEN: `analysis/tdd/red-followup.txt`
  - (a) 새 시험 + 생산 코드 `c551cf2f0`: `TestA235NullResultFailsWhileAnEmptyListDoesNot` FAIL.
  - (b) 판정 함수에서 Client 규칙만 뺀 사본: `TestA235ReadOnlyJudgeNamesEachPlantedViolation` FAIL(「composite literal: no violations」).
- 생산 코드: 두 메서드에서 디코드 뒤 `raw == nil` 이면 `nullResultError` — `%w: GET <path>: result is null`(ErrServer). `[]` 은 0행 · 오류 없음.
- 판정 함수: `Client` 미해소 식별자가 메서드 수신자 타입 자리 밖이면 「Client used outside a method receiver type」.
  대조군 6 모양(`&Client{}` · `new(Client)` · `(*Client).post` · `func h(x *Client)` · 패키지 `var` 초기화식 `new(Client)` · M9 보조 함수)이
  모두 위반을 내고 **그 위반 전부가 이 규칙 문구**임을 단언. 수신자 선언만 있는 탐침은 위반 0.
- 값 다양화: 목록 fixture 에 ETF 행(맨 앞 — 브로커 정렬도 깸), 상세 fixture 에 `005935`(우선주 · DELISTED) · `069500`(ETF · SCHEDULED) 행.
  `TestA235FixturesVaryEveryField` 가 두 fixture 의 공개 필드마다 서로 다른 값이 둘 이상임을 고정.
  필터 시험에 `kospi` · `Nasdaq`+`ETF` · `AMEX`+`SCHEDULED`+`REIT` 추가.
- `mutate.py` 에 M6 · M9 · M11 · M14 · M15 와 같은 종류(목록 IsCommonShare · 상세 Status · 양쪽 SecurityType 고정, status 상수, null 검사 삭제 둘) 12 개를 더해
  재실행: **32/32 CAUGHT**(`analysis/verify/mutation.txt`), 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변, 사본 삭제.
- gstack 리뷰 재실행 생략: Manager 지시 — 작은 수리(생산 코드는 null 가드 4줄 × 2 + 오류 함수 1개, 나머지는 시험 · 하네스), 변이 32/32 로 갈음.

## 3.2 Manager 검증 2차(2026-12-07) — 후속 커밋 `d3584e837`

- 생산 diff(`c551cf2f0..d3584e837`)는 두 메서드의 `raw == nil` 가드(각 3줄)와 `nullResultError` 뿐 — design D1 의 null 규칙 그대로, 기존 Go 함수 본문 편집 0.
- 재실행: `go test -count=1 ./internal/official/ ./internal/accountbudgetruntime/` 둘 다 ok(rc 0), `go vet ./internal/official/` rc 0, `gofmt -l internal/official/` 0줄, strict rc 0. 로컬 HEAD = origin(`d3584e837`), 작업 트리 변화 0.
- 1차와 **같은 변이 16개**를 같은 하네스로 다시 심음(사본 `internal/a235-mgr-mut-<pid>`, `-run TestA235`, 무변이 대조군 전후 rc 0, 원본 sha `ca8e330dd6899398` 전후 동일, HEAD 동일, 사본 삭제): **16 CAUGHT · 0 SURVIVED.**
  1차에 살아남았던 다섯이 잡힌 시험 — M6 `TestA235ListedStocksSendsOnlyTheFiltersThatAreSet`, M9 · M14 `TestA235ListedStocksFileReachesNothingButGet`, M11 `TestA235StockDetailsCarriesSharesOutstandingVerbatim`, M15 `TestA235ListedStocksSendsOnlyTheFiltersThatAreSet`.
- 판정: **구현 검증 PASS**(tasks 3.2). 남은 것은 사람 확인(1.4 — 둘째 메서드 포함), 실응답 대조(4), 종결(5 — 완료 게이트 실행 여부는 사람 답 대기: 「CI 는 하지 말고 깃에 커밋하고 푸시 할것」이 완료 게이트를 포함하는지).
- 안 한 것: 전체 시험 · `make gate` · `make lint` · `make sdd-sync`/`sdd-check`, 구현 뒤 별도 적대 리뷰(비례 원칙 — proposal Impact 의 `not-applicable` 사유), Codex 외부 패스.

## 2.4 발행주식수 결측 표시(2026-12-07, 넷째 답 1번)

- 구현: `StockDetail.SharesOutstandingMissing`, 비공개 판정 함수 `sharesOutstandingMissing` 하나, 패키지 var `sharesOutstandingPattern`. 시험 `TestA235MissingSharesOutstandingIsMarkedNotZeroFilled` · `TestA235OnlyAPositiveDecimalCountsAsSharesOutstanding`, D2 ① var 이름 둘 + `regexp.MustCompile(문자열 리터럴)` 초기화식 고정. RED `analysis/tdd/red-missing-shares.txt` → GREEN `green-missing-shares.txt`, 변이 38/38 CAUGHT(`analysis/verify/mutation.txt`, 결측 M1~M7).
- gstack 리뷰 생략: 넷째 답 6번 — 이 로트는 변이(결측 규칙 7종 포함 38/38)로 갈음, archive · main 병합 전 외부 리뷰 1회는 Manager(tasks 5.0).

## 3.2 Manager 검증 3차(2026-12-07) — `fbd3f7a4a`(결측 표시) · `ec44da43d`(실응답 표본)

- **push 전 비밀 스캔(`ec44da43d` — 구현자는 커밋만, push 는 Manager):** `fbd3f7a4a..ec44da43d` 의 blob 16개 전부(gz 는 풀어서 · 원 바이트 둘 다).
  ① `~/.config/tossctl-a184` · `~/.config/tossctl` · `~/.cache/tossctl` 의 자격 증명 · 토큰 파일에서 길이 12 이상 문자열 값 11개를 읽어(출력 0) 부분 문자열 대조 → **일치 0**.
  ② 패턴(`authorization` · `bearer ` · `access_token` · `refresh_token` · `api_key` · `secret_key` · `client_secret` · `x-tossinvest-account` · `accountNo` · `accountSeq` · JWT 모양) →
  데이터 blob(gz 4 · `meta.json` · 종목 목록 2) 적중 0, 코드 · 기록 5 파일 적중은 가짜 서버의 가짜 값(`APIKEY-a235-DO-NOT-LOG` 등) · 주석 · env 이름뿐(줄 단위로 읽어 확인).
  양성 대조군(실제 값 하나를 심은 문자열)은 검출됨. → push `fbd3f7a4a..ec44da43d`.
- **시험 재실행(HEAD `ec44da43d`):** `go test ./internal/official/ ./internal/accountbudgetruntime/` 둘 다 ok, 하네스 `go test -tags a235live …/realresponse/` ok,
  `go vet`(무태그 · 태그) rc 0, `gofmt -l` 0 줄, strict rc 0. `5bc3ac536..HEAD` 의 `internal` · `cmd` · `go.mod` · `go.sum` diff = `internal/official` 의 새 파일 11개뿐(기존 파일 편집 0).
- **사본 변이 27(기존 M1~M16 + 결측 규칙 N1~N11), 무변이 대조군 전후 GREEN · 원본 sha · HEAD 불변 · 사본 삭제: CAUGHT 27 · SURVIVED 0.**

| 변이 | 바꾼 것 | 잡은 시험(첫째) |
|---|---|---|
| N1 | 결측 판정을 nil 만으로(0 · 형식 밖 통과) | `TestA235MissingSharesOutstandingIsMarkedNotZeroFilled` |
| N2 | 0 검사 삭제 | 같음 |
| N3 | 형식 검사 삭제(`-5` · `1e5` · `" 5"` 통과) | `TestA235OnlyAPositiveDecimalCountsAsSharesOutstanding` |
| N4 | 패턴 끝 앵커 삭제 | 같음 |
| N5 | 패턴이 `5.` 허용 | 같음 |
| N6 | 결측이면 원문을 `"0"` 으로 채움 | `TestA235MissingSharesOutstandingIsMarkedNotZeroFilled` |
| N7 | 결측이면 원문 `"0"` 을 `""` 로 지움 | 같음(+ `TestA235RealResponseReplay`) |
| N8 | 결측 행을 건너뜀 | 같음(+ 재생 시험) |
| N9 | 결측 표시를 뒤집음 | 같음 |
| N10 | `sharesOutstanding` 키 없음을 다시 묶음 실패로 | 같음 |
| N11 | 선행 0 을 결측으로(`000123`) | `TestA235OnlyAPositiveDecimalCountsAsSharesOutstanding` |

- **표본 독립 재계산(커밋된 fixture 에서):** 넷 다 sha256 · 바이트 수가 `meta.json` 과 일치, 행 801 · 200 · 3091 · 200, 요청 200 종목과 응답 종목 집합 일치(KR · US), 응답 순서 ≠ 요청 순서(KR · US),
  결측 행 KR 0 · US 3(`ADAMG` · `ADAMH` · `ADAMI`, 원문 `"0"`, 셋 다 `securityType=STOCK` · `isCommonShare=true`). `/api/` 시도 4(상한 6).
- **사람에게 보고한 것(새 정책이라 구현 안 함):** ① US 결측 3 행은 이름이 「… 채권(… %)」 — `commonShare=true&securityType=STOCK` 필터를 통과하는 채권이 있다.
  이 표본에서는 결측 표시가 셋을 가르지만, 발행주식수가 0 이 아닌 채권이 있으면 결측 표시로는 못 거른다(a233 후보군 구성 때 볼 것 — issues 6).
  ② 상세 응답 순서는 요청 순서가 아니다 — 소비자는 Symbol 키로만 대응(issues 5 에 이미 있음, 이제 실측).
  ③ 하네스가 401 · 429 뒤 토큰 요청까지 막는다(지시보다 보수적).
- **표본의 한계:** KOSPI 앞 200 · NASDAQ 앞 200(종목 정렬 앞쪽) 한 시각 한 번. 「required 결측 0 · 스냅숏 밖 키 0 · 요청 종목 누락 0」은 **이 표본에서 0** 이다.
  모르는 · 상폐 종목이 섞인 요청, KOSDAQ · NYSE · AMEX, 소수점 든 `sharesOutstanding` 은 안 쟀다.
- 외부 리뷰(tasks 5.0)는 아직이다.

