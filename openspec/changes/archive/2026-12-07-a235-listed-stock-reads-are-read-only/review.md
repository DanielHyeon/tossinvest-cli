# a235 Review

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(`git diff --stat 5bc3ac536..HEAD -- '*.go'` 6 파일 2593 insertions · 0 deletions, 전부 새 파일: `internal/official/listed_stocks_reads.go` · 시험 3 · 하네스 2). gate ⑤ `check_analysis.py` 실측 「required 0 function(s) — judged at HEAD a492da9bc55b」(origin/main 병합 뒤). 착지 기록 불가(`--record-landing` rc 1 「no `revision: current` evidence pins a landing」 — 고정 번들 0, `analysis/gate/record-landing.log`).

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

## 5.0 외부 리뷰 1회 — Codex(2026-12-07, HEAD `d53024aa3`, 넷째 답 6번 「archive·main 병합 전에는 1회 필수」)

- 실행: `codex exec -s read-only`(codex-cli 0.165.0), 입력 = `5bc3ac536..d53024aa3` 의 생산 파일 · 시험 · 재생 시험 · 하네스 diff + change 문서. 프롬프트
  `analysis/review/codex-external-review-prompt.txt`, 출력 전문 `analysis/review/codex-external-review-2026-12-07.txt`(rc 0, 108 줄).
- **한계:** 샌드박스가 읽기 전용이라 Codex 는 `go test` · `go vet` · 변이를 **하나도 못 돌렸다**(빌드 캐시 초기화 실패) — 발견 7건은 전부 정적 읽기다.
  커밋된 fixture 의 해시 · 행 수 · 결측 행은 Codex 가 따로 읽어 일치를 확인했다. 그래서 아래 수리는 각 발견을 **RED 로 먼저 재현**한다(재현 안 되면 기각 사유로 적는다).
- 4분류(런타임 오류만 blocker): **생산 코드의 런타임 오류 · 주문 경로 구멍 0.** 「검토해 맞다고 본 것」에 현재 생산 메서드가 `c.get` 만 쓰고 헤더 · 본문 · 주문/저널 쓰기가 없음이 들어 있다.

| # | Codex 등급 | 발견 | 처분 |
|---|---|---|---|
| 1 | P1 | 판정 함수가 `ctx.Value("w").(interface{ post(…) error })` 뒤 `.post(…)` 를 위반 0 으로 통과시킨다(수신자 `c` 를 가린 지역 변수 · 선택자 이름은 미해소 식별자가 아님) | **수리** — 사용자 조건(「시그니처와 시험으로 못 박으세요」)의 못에 난 구멍. design D2 ② 「호출은 허용 목록 안에서만」 + 양성 대조군. 생산 코드는 그대로 |
| 6 | P2 | `fmt.Println(…)` · `ErrServer = …` · 지역 구조체 `func()` 필드 호출도 위반 0 | **수리** — 1 과 같은 규칙 + 「파일 밖 이름에 쓰지 않는다」 |
| 2 | P1 | 하네스의 시도 수는 `RoundTrip` 호출 수 — 재사용 연결이 응답 전에 끊기면 Go transport 가 GET 을 안에서 다시 보내 실제 전송이 상한 6 을 넘을 수 있다 | **수리**(한 줄: keep-alive 끔 → 재사용 연결이 없어 그 재전송 경로가 없다) + **기록 정정**: 오늘 실행의 「시도 4」는 recorder 가 센 수다. 네 호출은 전부 첫 응답이 200 이었고 7 초 안에 끝났지만 transport 안쪽 재전송이 0 이었다는 증거는 없다(측정 기록에 한 줄) |
| 3 | P1 | 토큰 교환 실패 본문 · `/api/` 4xx 본문에 자격이 되울리면 오류 문구 · `meta.json` · 저장 본문으로 샐 수 있다. 비밀 시험이 gz 를 풀지 않고 본다 | **수리**(오류는 분류 · 상태 코드만 출력, 시험은 gz 를 풀어 검사). 오늘 실행에는 해당 없음 — 토큰 교환 0(mtime 불변) · 전부 200 이고, 커밋 트리는 Manager 가 gz 를 풀어 실제 자격 값과 대조해 일치 0(3.2 3차) |
| 4 | P1 | 승인 창 검사가 날짜 상한이 없고(12-08 도 통과) 시작 때 한 번뿐(09:29:59 시작이면 제외 창 안에서 호출) | **수리**(날짜 = 2026-12-07 고정 · 호출마다 검사). 오늘 실행은 09:00:24~09:00:39 로 창 안 |
| 5 | P1 | `LoadCredentials(os.Getenv, …)` 는 env 자격을 파일보다 먼저 쓴다 — `--config-dir` 가 자격을 못 박지 못한다 | **수리**(env 를 안 읽는 getenv). 오늘 실행은 두 env 가 unset 임을 구현자가 실행 전에 확인(측정 기록 9 행) |
| 7 | P2 | 「토큰 외 상태를 쓰지 않는다」는 과장 — 모든 GET 이 `c.rates.record` 로 메모리 안 rate budget 을 고친다 | **문서 정정**(spec Requirement 문구 · issues 4). 코드 변경 없음 — 기존 GET 경로의 동작이고 주문 · 저널 쓰기가 아니다 |

- 하네스 수리 넷(2~5)은 **이미 끝난 실행의 증거를 바꾸지 않는다**(실 호출 재실행 0 — 승인은 오늘 4회로 다 썼고 남은 2회는 재시도 몫이라 쓰지 않는다). 하네스가 저장소에 남아
  다시 쓰일 수 있어서 고친다(a233 5.2 가 같은 틀을 빌릴 수 있다).
- 수리 뒤 Manager 가 Codex 의 우회 넷을 사본에 직접 심어 판정 함수가 잡는지 다시 잰다(아래 「5.0 수리 검증」).

### 5.0 수리(구현자, 2026-12-07) — 각 발견을 RED 로 먼저 재현

RED 원문 `analysis/tdd/red-external-review.txt`, GREEN `analysis/tdd/green-external-review.txt`. 생산 파일 `listed_stocks_reads.go` 편집 0(변이 하네스의 원본 sha 전후 동일), 실 호출 0.

| # | RED 재현 | 수리 | 고정한 시험 |
|---|---|---|---|
| 1 | **재현** — Codex 원문 `if w, ok := ctx.Value("writer").(interface{ post(…) error }); ok { _ = w.post(…) }` 와 지역 이름 `c` 로 가린 판 둘 다 수리 전 판정 함수의 위반 `[]` | 판정 함수(시험 파일)에 호출 허용 목록(이름 + 수신자 종류) · 형 단언 · 메서드 가진 interface · 함수 리터럴 · 함수 타입 금지 | `TestA235ReadOnlyJudgeCatchesExternalReviewBypasses` · `TestA235ReadOnlyJudgeNewRulesEachCatchAlone` · `TestA235CallAllowListIsExactlyWhatTheFileCalls` |
| 6 | **재현** — `fmt.Println("x")` · `ErrServer = fmt.Errorf("replacement")` · 지역 구조체 `func()` 필드 호출 모두 위반 `[]` | 같은 규칙 + 「파일 밖 이름에 쓰지 않는다」(대입 · `++`/`--` · `&` · `for … = range` 대상 뿌리가 미해소면 위반) | 위 셋 |
| 2 | **재현(실측)** — 둘째 `/api/` 요청을 다 읽은 뒤 응답 없이 연결을 끊는 가짜 서버: 서버 5 · recorder 4(Go transport 가 재사용 연결의 GET 을 안에서 다시 보냄) | `newRecorder` 의 transport `DisableKeepAlives = true` | `TestA235HarnessServerCountEqualsRecorderCountOnAHungUpConnection` · `TestA235HarnessTransportDisablesKeepAlives` |
| 3 | **재현** — 토큰 교환 400 본문의 되울린 값이 로그 줄에, `/api/` 400 본문이 `meta.json` outcome 과 저장 gz 에 | 출력 · 반환 · outcome 은 분류 · 상태 코드만(`classify`), 4xx 본문은 저장 않고 sha256 · 바이트만, 비밀 시험은 gz 를 풀어 봄 | `TestA235HarnessTokenExchangeErrorBodyIsNotPrinted` · `TestA235HarnessEchoed4xxBodyIsNotKept` |
| 4 | **재현** — `approvedWindow(2026-12-08 00:00 · 10:00)` 가 nil. 호출별 검사는 시계 주입 시그니처가 없어 컴파일 실패로만 RED | 날짜 2026-12-07(KST) 하루만, `/api/` 요청마다 보내기 직전 검사(넘으면 거절 · 정지), 시계 주입 | `TestA235HarnessApprovalEndsWithTheDay` · `TestA235HarnessWindowIsCheckedBeforeEveryAPIRequest` |
| 5 | **재현** — env 에 가짜 자격을 두면 토큰 교환 `client_id` 가 env 값 | `LoadCredentials(noEnv, …)` | `TestA235HarnessIgnoresEnvironmentCredentials` |

- 최종 호출 허용 목록(시험 리터럴): 선택자 `get`→수신자 · `Errorf`→`fmt` · `FormatBool`→`strconv` · `Join`·`ContainsAny`→`strings` · `MustCompile`→`regexp` · `MatchString`→이 파일의 패키지 var · `Set`→`url.Values{}` 로 선언한 지역, 식별자 `make` · `append` · `len`(내장) · `nullResultError` · `requiredFieldError` · `sharesOutstandingMissing`(이 파일 함수). 실제 파일이 쓰는 호출 이름 집합과 정확히 같음을 시험이 고정.
- 대조군 조정: Client 규칙 대조군 중 `new(Client)` 둘은 호출 규칙(`new` 는 목록 밖)을 반드시 함께 어겨 「그 규칙만」으로 다듬을 수 없음 — 그 둘만 `call to new is not allowed` 를 함께 허용하고 Client 규칙 문구가 **있음**을 단언. 나머지 대조군은 `.post(…)` 호출을 빼 Client 규칙만 어기게 다듬음.

| 변이(사본) | 결과 | 잡은 시험 |
|---|---|---|
| J1 호출 허용 검사 삭제 | CAUGHT | CatchesExternalReviewBypasses · NewRulesEachCatchAlone |
| J2 수신자 종류 검사 삭제 | CAUGHT | NewRulesEachCatchAlone |
| J3 형 단언 금지 삭제 | CAUGHT | CatchesExternalReviewBypasses · NewRulesEachCatchAlone |
| J4 파일 밖 쓰기 규칙 삭제 | CAUGHT | CatchesExternalReviewBypasses · NewRulesEachCatchAlone |
| J5 허용 목록에 `post` 추가 | CAUGHT | CallAllowListIsExactlyWhatTheFileCalls · CatchesExternalReviewBypasses |
| J6 interface 메서드 금지 삭제 | CAUGHT | CatchesExternalReviewBypasses · NewRulesEachCatchAlone |
| J7 함수 리터럴 금지 삭제 | CAUGHT | NewRulesEachCatchAlone |
| J8 함수 타입 금지 삭제 | CAUGHT | CatchesExternalReviewBypasses · NewRulesEachCatchAlone |
| P(a) 생산 파일에 형 단언 뒤 `w.post` | CAUGHT | FileReachesNothingButGet · CallAllowListIsExactly… |
| P(a') 같은 것, 지역 `c` 로 가림 | CAUGHT | FileReachesNothingButGet · CallAllowListIsExactly… |
| P(b) `fmt.Println` | CAUGHT | FileReachesNothingButGet · CallAllowListIsExactly… |
| P(c) `ErrServer = fmt.Errorf(…)` | CAUGHT | FileReachesNothingButGet |
| P(d) 지역 구조체 `func()` 필드 호출 | CAUGHT | FileReachesNothingButGet · CallAllowListIsExactly… |
| 하네스 R2 keep-alive 켬 | CAUGHT | ServerCountEqualsRecorderCount… · TransportDisablesKeepAlives |
| 하네스 R3 오류 원문 출력 · 안 보낸 오류 원문 출력 · 4xx 본문 저장 | CAUGHT ×3 | Echoed4xxBodyIsNotKept / TokenExchangeErrorBodyIsNotPrinted / Echoed4xxBodyIsNotKept |
| 하네스 R4 날짜 상한 삭제 · 호출별 창 검사 삭제 | CAUGHT ×2 | ApprovalEndsWithTheDay / WindowIsCheckedBeforeEveryAPIRequest |
| 하네스 R5 `os.Getenv` 로 되돌림 | CAUGHT | IgnoresEnvironmentCredentials |

- 전체: `mutate.py` 51/51 CAUGHT(`analysis/verify/mutation.txt`), `mutate_harness.py` 11/11 CAUGHT(앞선 4 + 7, `analysis/verify/harness-mutation.txt` — 하네스 변이 스크립트를 이번에 저장소에 둠). 둘 다 무변이 대조군 전후 GREEN, 원본 sha 불변, 사본 삭제.
- 문서와 다를 수 있는 곳: 4xx 본문 비저장은 design D4 「응답 본문 원문을 저장」의 예외다(재시도 대상인 200 · 5xx 본문은 그대로 저장하므로 「저장한 뒤 재시도」와는 충돌 없음). 승인 창 검사는 `/api/` 만 — 토큰 교환 요청은 창 검사를 받지 않음(정지 뒤에는 막힘).

### 5.0 수리 검증(Manager, 2026-12-07) — `46eed0ff0`

- 대상: `46eed0ff0`(origin 과 같음). 생산 파일 `internal/official/listed_stocks_reads.go` 는 `d53024aa3..46eed0ff0` diff 0, sha256 앞 16자 `36c86f79935f8243` 그대로. `5bc3ac536..46eed0ff0` 에서 `internal/official` 의 기존 파일 편집 0(새 파일만).
- 실행(전부 `rtk proxy`, 잘리지 않은 출력으로 판정): `go test -count=1 ./internal/official/ ./internal/accountbudgetruntime/` ok · ok, `go test -count=1 -tags a235live ./…/harness/realresponse/` ok,
  `go vet`(무태그 · `a235live`) 출력 0, `gofmt -l` 출력 0, `openspec validate … --strict` → `Change '…' is valid`. 실 호출 0.
- **Manager 독립 변이**(구현자 스크립트와 별개, 사본에서만 — 무변이 대조군 전후 rc 0, 원본 sha · HEAD 불변, 사본 삭제):

| 묶음 | 수 | 결과 | 비고 |
|---|---|---|---|
| 앞선 3.2 1~3차의 M1~M16 · N1~N11(생산 파일 변이) | 27 | 전부 CAUGHT | 판정 함수를 조인 뒤에도 못이 그대로임 |
| X1~X4 — Codex 가 적은 우회 넷을 생산 파일 사본에 그대로 심음(형 단언 뒤 `.post` · `fmt.Println` · `ErrServer = …` · 지역 구조체 func 필드 호출) | 4 | 전부 CAUGHT | `TestA235ListedStocksFileReachesNothingButGet`(+ X1·X2·X4 는 `…CallAllowListIsExactlyWhatTheFileCalls`) |
| Q1~Q6 — Codex 목록에 없는 Manager 우회: 이 패키지 var 재대입(종목 패턴을 실행 중에 풂) · `(interface{})(ctx)` 형 변환 · type switch 로 메서드 가진 값 얻기 · 같은 수신자로 다른 경로에 GET 한 번 더 · `context.WithValue` 로 ctx 바꿔치기 · 새 비공개 타입 메서드 호출 | 6 | 전부 CAUGHT | Q1 은 판정 함수가 아니라 행동 시험(`…InvalidInputIsRefusedBeforeAnyRequest`)이, Q4 는 요청 기록 시험 셋이 잡음 — **판정 함수는 「같은 파일의 패키지 var 에 쓰기」와 「허용된 `get` 을 다른 경로로 한 번 더」를 스스로는 안 막는다.** 지금은 행동 시험이 막고 있음 |
| H1~H9 — 하네스: keep-alive 켬 · 요청별 창 재확인 삭제 · 날짜 상한 삭제 · env 자격 다시 읽음 · 4xx 본문 저장 · 상한 6 삭제 · 401/429 래치 삭제 · 제외 창 삭제 · 시작 하한 삭제 | 9 | 전부 CAUGHT | |

  첫 실행에서 Q3 · H4 는 변이 글이 컴파일되지 않아 BUILD-FAIL 이었고(없는 import · 안 쓰는 변수), 컴파일되는 꼴로 다시 돌려 CAUGHT 를 얻었다 — BUILD-FAIL 을 CAUGHT 로 세지 않았다.
- **판정: 수리 완료.** 외부 리뷰 발견 7건 중 수리 6 · 문서 정정 1, 남은 것 0. 사용자 조건 「읽기 전용임을 시험으로 박을 것」의 못은 호출 허용 목록(이름 + 수신자 종류)으로 닫혔고, 목록이 실제 파일의 호출 집합과 정확히 같음을 시험이 고정한다.
- 남은 한계(수리 대상 아님, 기록만):
  1. 승인 창 검사는 `/api/` 요청에만 건다 — 토큰 교환 요청은 시작 때 한 번의 창 검사 뒤에 나간다. 승인 날짜가 지났으므로 이 하네스는 이제 어떤 `/api/` 요청도 보내지 못한다(다시 쓰려면 승인 날짜 상수를 고쳐야 하고 그것은 새 사람 승인이다).
  2. keep-alive 를 끈 transport 가 실제 브로커 상대로 재전송 0 인지는 실 호출이 없어 재지 않았다(가짜 서버로만 봄). 오늘 표본의 「시도 4」가 recorder 가 센 수라는 정정은 측정 기록에 그대로 둔다.
  3. Codex 는 읽기 전용 샌드박스라 시험을 못 돌렸다 — 외부 리뷰는 정적 읽기 1회이고, 실행 증거는 구현자 RED 재현과 위 변이다.
- design D4 의 「응답 본문 원문을 저장」에 4xx 예외 한 구절을 더해 코드와 맞췄다(이 커밋).


## 완료 게이트(5.1, 2026-12-07) — PASS

- HEAD `6720c8324ebea3adc799a5277d4a22bcd3d443d7`(origin/main `1f656cda5` 병합 `a492da9bc` 뒤 종결 준비 커밋), `make gate CHANGE=a235-listed-stock-reads-are-read-only` → **`GATE_RC=0`**.
- 실행 2026-12-07 09:31:40 → 10:18:35 KST(약 47분). loadavg 시작 9.64 / 7.59 / 6.95, 끝 9.10 / 7.44 / 7.63(20 코어, 병행 a233 변이 세션 있음).
- 게이트 전: `make sdd-infra`(.sdd/.venv 생성) rc 0 · `make sdd-sync` rc 0(`.codegraph/` 없어 init, 3,632 파일 · 62,359 노드 · 211,009 엣지, 「all indexes current」) · sync 뒤 HEAD 불변.
- 병합 뒤 선택 시험: `go test -count=1 ./internal/official/ ./internal/accountbudgetruntime/` ok · ok, `go test -count=1 -tags a235live ./openspec/changes/a235-listed-stock-reads-are-read-only/analysis/harness/realresponse/` ok.
- 단계 결과 줄(원문, `analysis/gate/gate-r1.log`):
  - ① `OK: openspec/changes/a235-listed-stock-reads-are-read-only/tasks.md`
  - ② `OK: 미완료 태스크 0건`
  - ③ `OK: 짝 선언 없음 — 이 change 는 혼자 배포한다`
  - ④ `OK: openspec/changes/a235-listed-stock-reads-are-read-only/review.md`
  - ⑤ `[logic-map] … required 0 function(s) — judged at HEAD 6720c8324ebe` · `evidence complete or diff-proven exempt` · `OK: Function Logic Map`
  - ⑥ `OK: make sdd-check`
  - ⑦ `OK: make test`
  - ⑧ `OK: make test-seams`
  - ⑨ `OK: make test-race`
  - ⑩ `OK: make vet`
  - ⑪ `(가) OK: a235-listed-stock-reads-are-read-only strict valid` · `(나) OK: 저장소 전체(strict 없음) 오류 0` · `advisory — 판정 아님: 저장소 전체 strict 5 passed, 48 failed (53 items) — 목록: make validate` · `OK: openspec validate`
  - `GATE PASS: a235-listed-stock-reads-are-read-only`
- CI(5.1 넷째 답 3번): main 병합 push 뒤 Manager 가 그 run 결론을 여기에 적는다(archive 뒤라 이 change 의 gate 밖).

## main 병합 · CI 기록(Manager, 2026-12-07)

- main 병합: `ba29d7067`(`--no-ff`, 부모 `1f656cda5` · `82fdd6c66`), push 2026-12-07 10:20:58 KST. 병합 결과 트리는 게이트를 지난 브랜치 끝(`82fdd6c66`)과 같다(`git diff --quiet` rc 0) —
  브랜치가 이미 `origin/main`(`1f656cda5`)을 품고 있었고 그 사이 main 은 움직이지 않았다. 게이트를 돈 HEAD `6720c8324` 뒤의 두 커밋은 `openspec/` · `docs/pm/` 문서뿐이다(그 밖 경로 diff 0).
- 병합 전 Manager 재확인: `go test -count=1 ./internal/official/` ok, `openspec validate --all` 52 passed · 0 failed, PM `--check` rc 0, 생산 파일 sha256 앞 16자 `36c86f79935f8243` 그대로, 아카이브 `tasks.md` 미체크 0.
- **CI 없음.** 넷째 답 3번(원문 「포함하되 조건부 — 그 저장소에 실제 도는 워크플로가 있을 때만. 없으면 로컬 게이트로 닫고 "CI 없음"을 review.md에 명시」)의 「없으면」 쪽이다.
  - 실측(2026-12-07 10:22 KST, `gh workflow list -R DanielHyeon/tossinvest-cli --all`): 워크플로 일곱(`CI` · `Daily Monitor` · `Release` · `Sponsors` · `star-history` · `Stats` · `WTS API Monitor`)이 전부 `disabled_manually`.
  - `gh run list --commit ba29d7067…` → `[]`(run 0). 같은 날 앞선 main push `5a2ac1aa9`(a234 병합, 08:33 KST) · `1f656cda5` 도 run 0. 마지막 `CI` run 은 `5bc3ac536`(2026-12-07 07:50 KST, success)이다 — 그 뒤 어느 시점에 꺼졌다. 누가 · 언제 껐는지는 재지 않았다.
  - 병합 커밋의 check-suite 는 셋(`cursor` · `figma` · `sourcery-ai`) 모두 `queued` 이고 GitHub Actions 것은 없다.
  - tasks 5.1 의 「`ci.yml` 은 main push · pull_request 에서 돈다(08:32 실측)」는 **워크플로 파일의 `on:` 을 읽은 것**이었다. 파일의 트리거와 워크플로가 켜져 있는지는 다른 사실이다 — 이번 판정은 뒤쪽으로 했다.
  - Manager 는 워크플로를 켜지 않았다(저장소 설정 변경은 사람 결정). 이 change 는 로컬 완료 게이트(`GATE_RC=0`, 11단계 OK)로 닫는다.

