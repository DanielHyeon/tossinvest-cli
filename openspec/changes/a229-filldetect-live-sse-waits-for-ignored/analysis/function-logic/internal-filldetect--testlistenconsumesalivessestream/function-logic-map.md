# Function Logic Map: `TestListenConsumesALiveSSEStream`

- Source: `internal/filldetect/hints_test.go` (283-324, base `56291c86b`)
- AST evidence: `ast.json`(**편집 뒤** 재추출, revision current, 283-330, source sha `f5f13ab1…` — 편집 전 갈래는 아래 「편집 전」 표와 커밋 `8258bf00c` 의 같은 파일, sha `6d8504ca…`)
- Risk scan: `risk-pattern-report.md`(매칭 0)
- 위험 등급: Low — 시험 함수. 생산 `Hints.Observe` · `Hints.Listen` · `Hints.Run` · `Hints.work`(`internal/filldetect/hints.go`)는 부르기만 하고 바꾸지 않는다(그 AST 는 `../../ast-evidence/`).
- 생산 호출자: 없음(시험).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| SSE 프레임 4 개 | 행동 3(`purchase-price-refresh` · `pending-order-refresh` · `share-holdings`) + 무시 1(`web-push`), 이 순서 | 시험 httptest 서버(297-305) | — |
| `h.Stats().Refreshes` | 토픽별 worker 고루틴 `Hints.work` 가 refresh 마다 +1(hints.go 236) | 생산 | 3 미만이 2 s 이어지면 `waitFor` 「timed out waiting for …」 |
| `h.Stats().Events` · `Ignored` | 청취 고루틴의 `Hints.Observe` 가 **같은 잠금 구간**(hints.go 125-129)에서 `Events++` 후 분류 실패면 `Ignored++` | 생산 | — |
| 두 카운터의 순서 | `Refreshes` 와 `Ignored` 는 **다른 고루틴**이 올림 — 셋째 refresh 가 끝난 순간 넷째 프레임 `Observe` 가 아직일 수 있음 | 생산 · 시험 구조 | 편집 전: B3 가 `ignored = 0, want 1` 로 실패(a227 gate r1) |

## Branches and early returns — 편집 전(base `56291c86b`, 283-324)

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | if 293 `!ok`(ResponseWriter 가 Flusher 아님) | `t.Error`(294) | return 295 — 핸들러 종료 | 이 시험(httptest 는 항상 Flusher — 닿지 않는 방어 갈래) |
| B2 | range 297 프레임 4 개 | `fmt.Fprintf` + `flusher.Flush`(303-304) | — | 이 시험 |
| (반환) | 320 대기 술어 클로저 `return h.Stats().Refreshes >= 3` — **편집 대상(대기 조건)** | 없음 | bool | 이 시험 |
| B3 | if 321 `h.Stats().Ignored != 1` | 없음 | `t.Fatalf("ignored = %d, want 1 (the web-push frame)")`(322) — **a227 gate r1 실패 지점** | 이 시험 · `../../red.out.txt` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.NewFake` · `newBlockingRefresh` · `close(refresh.release)` | 시계 · 막히지 않는 refresh 픽스처 | — | AST 284-286, `hints_test.go:36-` |
| `httptest.NewServer` · `http.HandlerFunc` | 실 SSE 스트림 서버 | 프레임 뒤 `<-r.Context().Done()` 로 연결 유지(306) | AST 289-306 |
| `push.NewListener` · `push.WithStreamURL` | 실 listener 를 시험 서버에 묶음 | 실 Toss 끝점 없음 | AST 310-312 |
| `go h.Run(ctx)` · `go h.Listen(ctx, listener)` | worker · 청취 고루틴 기동 | ctx 취소(`defer cancel` 316)로 종료 | AST go 317 · 318; `Listen` → `ListenWithRetry(ctx, h.Observe)` hints.go 196 |
| `waitFor` | 술어가 참이 될 때까지 2 s 기한 1 ms 폴링 | 기한 넘으면 `t.Fatalf("timed out waiting for %s")` — 바꾸지 않음 | `hints_test.go:75-84` |
| `h.Stats` | 카운터 스냅숏(잠금 안 복사) | — | AST 320 · 321 · 322 |
| `t.Fatalf` | B3 실패 | — | AST 322 |

## State mutations and fallbacks

- 메모리 안 픽스처와 loopback httptest 서버만. 실 네트워크 · 파일 · 운영 설정 · 주문 없음. 폴백 없음.

## Branches and early returns — 편집 뒤(현재, 283-330)

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | if 293 `!ok` | `t.Error`(294) | return 295 | 이 시험(닿지 않는 방어 갈래) |
| B2 | range 297 프레임 4 개 | `fmt.Fprintf` + `flusher.Flush` | — | 이 시험 |
| (반환) | 325 **새** 대기 술어 `s := h.Stats(); return s.Refreshes >= 3 && s.Events >= 4` — a229 | 없음 | bool, 2 s 안에 거짓이면 `waitFor` 「timed out waiting for the three actionable frames and the fourth frame observed」 | 사본 지연 5/5 PASS `../../green.out.txt` [2] |
| B3 | if 327 `h.Stats().Ignored != 1` | 없음 | `t.Fatalf("ignored = %d, want 1 (the web-push frame)")`(328) — 문구 불변 | 반증 사본 5/5 「ignored = 0, want 1」 `../../green.out.txt` [3] |

반환 좌표(AST, 편집 뒤): 295 · 325. 분기 3 개 불변(B3 만 321 → 327 로 이동).

## a229 편집 — 적용됨

- 320 의 한 줄 대기를 `Refreshes >= 3 && Events >= 4` 술어(Stats 한 번 읽어 지역 변수 `s`)로, 「왜」 한글 주석 세 줄(320-322). 대기 이름은 넷째 프레임 관측을 포함하게 바꿈. B3 단언 · 문구 · `waitFor` 불변.
- 편집 뒤 실측: 분기 3(B1 · B2 · B3), 반환 2(295 · 325) — 계획과 같음.

## Safety conclusion

- Safe edit boundary: 시험의 대기 조건만. 단언 불변, 생산 불변.
- High-risk impact: no — 시험 전용, 생산 diff 0(`filldetect` 는 High-risk 경로지만 행동 불변).
