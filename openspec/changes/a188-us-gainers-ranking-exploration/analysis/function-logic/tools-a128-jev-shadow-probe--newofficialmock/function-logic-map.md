# Function Logic Map: `newOfficialMock`

- Source: `tools/a128-jev-shadow-probe/helpers_test.go`(67~83행, 편집 뒤)
- AST evidence: `ast.json`(편집 뒤 본문, branches 0). 편집 전 사본 `../../pre-edit-ast/newofficialmock.ast.json`(base 13af6c2e2, 67~82행, 분기 없음, return 1).
- Risk scan: `risk-pattern-report.md`(일치 0건)
- 작성 시점: 편집 전 AST 를 먼저 뽑고(tasks 2.4 RED 커밋 d6af84d07 에 사본), 편집 뒤 다시 뽑음. 시험 전용 도우미 — 생산 경로 아님.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `t` | 시험 핸들 | 호출자 `newTestRig`(helpers_test.go:341) 하나 | — |
| 불변식 | rig 의 공식 mock 은 공식 API 계약을 넘는 요청을 받아 주지 않음(a188 design D2' — 금지 조합은 400) | 스냅숏 `docs/migration/openapi.latest.json` | 스냅숏을 못 읽으면 랭킹 요청에 500(시험이 실패로 드러남) |

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1(기본 경로, 82행 return) | 분기 없음(`branches: null`) | mock 구조체 생성, httptest 서버 시작, `t.Cleanup` 등록 | `*officialMock` | rig 를 쓰는 모든 시험 — 이 change 에서는 `TestA188RigRefusesTheForbiddenRankingDuration`·`TestA188GainersCycleIsASeparateLot`·`TestA188DefaultCycleBytesUnchanged` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `httptest.NewServer(http.HandlerFunc(m.serveWithContract))` | mock 서버 시작 — 편집 뒤 처리기는 계약 검사(`serveWithContract`, a188_contract_test.go 의 새 함수)를 거쳐 기존 `m.serve` 로 감 | 없음 | AST calls `httptest.NewServer`·`http.HandlerFunc` |
| `t.Cleanup(m.server.Close)` | 서버 정리 | 없음 | AST calls |
| `at(10, 0)` | 1분봉 기준 시각 | 없음 | AST calls |

## State mutations and fallbacks

- 상태: 새 mock 구조체만. 대체 경로 없음.

## 편집 (tasks 2.4)

- 처리기 한 개를 `m.serve` → `m.serveWithContract` 로 바꾸고 이유 주석 한 줄을 더함. 분기 수 0 그대로. `serveWithContract` 는 `/api/v1/rankings` 의 (type, duration) 이 스냅숏 금지 조합이면 호출·질의를 기록하고 400 `unsupported-ranking-duration` 을 돌려주며, 그 밖에는 `m.serve` 를 그대로 부름 — 기본 순위(realtime) 요청은 바뀌지 않음(`TestA188DefaultCycleBytesUnchanged` 통과).

## Safety conclusion

- Safe edit boundary: 시험 도우미의 처리기 한 줄.
- High-risk impact: no(시험 코드).
