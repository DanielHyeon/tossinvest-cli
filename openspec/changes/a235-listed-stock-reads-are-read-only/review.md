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
