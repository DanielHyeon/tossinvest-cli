# a241 L3 Pre-Edit 선언

```text
Pre-Edit Gate:
- change id / task id: a241-console-pre-buy-check-and-order / 3.1 ~ 3.10
- 대상 심볼(패키지.함수):
    고칠 기존 함수(base 7bb567c90 에 있던 것, gate ⑤ 대상 — 번들은 analysis/function-logic/):
      cmd/tossctl.runConsole                                   — console.Options 리터럴 필드 한 줄(BuyLimit)
      internal/console.routeFindings (static_test.go)          — 「buy」 예외 갈래 하나(B5)
      internal/console.TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate — 지도 두 칸
      internal/console.TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued — 지도 한 칸
    같은 파일 편집으로 AST 만 다시 뽑는 L1 번들: Console.routes · TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs
    구조체 · 변수(함수 아님): console.Options(+BuyLimit), console.Console(+buyTickets · buyMu),
      static_test.go consoleStateChanging · consoleCapabilities · consoleBuyLimitRoutes(새)
    새 파일 · 새 함수: internal/console/a241_buy_order.go, cmd/tossctl/a241_console_buy.go,
      internal/config/a241_console_buy_order.go, cmd/tossctl/console.go 의 consoleBuyLimitSeam · consoleBuyLimitView,
      a241 이 L1 에서 만든 함수(registerPreTrade · handlePreTrade) 편집 — base 에 없어 gate ⑤ 대상 아님
- CodeGraph definition/callers/callees/impact: analysis/l3-evidence.md §1 ~ §6
- evidence reconciliation(CodeGraph ↔ 현재 HEAD): l3-evidence.md §7 — 차이 없음
- 기존 동작 파악 근거: trading.Service.Place/guard(service.go:186/237), official PlaceOrder/buildOrderCreate(orders_write.go:182/100),
    hybrid PlacePendingOrder(broker.go:65), newRootOfficialClient(root_budget.go:93), Factory.Budget(runtime_linux.go:284),
    Console.mutating(console.go:953), remoteRuntime.peer/security(remote.go:208/248), 기존 시험 static_test.go · orders_static_test.go
- Function Logic Map / Branch Test Map: analysis/function-logic/ 의 번들 여섯(편집 전 AST 는 scratch 의 pre-ast-*.json 과 분기 열 대조 —
    harness/l3_flm.py 가 단언)
- upstream 상속 테스트 영향: yes — 콘솔 정적 검사 넷이 새 route · 능력을 보고 실패(의도한 RED, analysis/tdd/l3-red-static.txt).
    목록 · 예외를 넓히지 않고 byte 단위 두 경로 · 낱말 하나 · 철자 셋으로 좁혀 고침, 넓어지는 모양 7개를 음성 시험으로 고정
- 실패 테스트 선행 작성: 부분 — 정적 검사 RED 는 편집 전 관찰(l3-red-static.txt), 행동 시험은 구현과 같은 세션에서 썼음.
    구현 전 실행은 컴파일 실패(l3-red-console.txt)뿐이라 갈래별 RED 는 변이 원장(l3-mutations.md)이 대신 증명함 — 그렇게 보고함
- 설정·DB·journal 변경과 rollback:
    설정 — 새 키 console.buy_order.{enabled,allowed_peers}(기본 false · 빈 목록 = 루프백만), 스키마 판 5 그대로(더하기만).
      되돌리기: 키를 지우거나 false — 콘솔은 L1b 와 바이트 단위로 같은 화면(시험 고정)
    DB · journal — 변경 0(장부는 L1b 의 읽기 전용만)
    파일 — 데이터 폴더에 console-buy-orders.jsonl(append-only, 0600). 지우면 하루 누적이 0 부터 — 사람이 지우지 않아야 함(보고)
- 안전 불변식 §0 위반 여부 검토: 통과
    1 LIVE 주문 side effect: 시험은 지어낸 창구 · 로컬 httptest 뿐, 실주문 · 실 API 0. 콘솔 매수는 기본 꺼짐 — 켜는 것은 사람
    2 mutating 명령 자동 실행: 없음
    3 토글 OFF = upstream 동작: 꺼짐 · 미배선 · 설정 오류 셋 모두 GET 화면이 L1b 와 바이트 동일, POST 둘은 403 · 기록 0 · 브로커 0
    4 손절 즉시성: 콘솔 발주는 rate budget Normal(손절 Critical 이 앞섬). 엔진 · 손절 코드 변경 0. 확정 단추에 전환 효과 0
    5 High-risk 경로: 주문 경로 패키지(trading · hybrid · official)는 읽기만. 새 발주 창구는 cmd/tossctl 새 파일
    6 손절 · 익절 · 사이징 변경: 없음
    7 운영 토글 flip: 콘솔에 console.buy_order 를 쓰는 control 없음(쓰기 함수 자체가 없음)
    8 시크릿 · 계좌: 기록 줄에 계좌번호 · 토큰 · 브로커 응답 원문 칸 없음(브로커 오류는 고정 문장)
```

## 거부하는 정상 입력(a198 교훈 — fail-closed 가 무엇을 막는지)

| 가드 | 막히는 정상 입력 | 판단 |
|---|---|---|
| rate budget 결속(D6-7) | 운영 budget 이 OFF 인 콘솔에서의 **모든** 확정 | 의도(사람 결정 「없으면 거부」). 운영 모드 확인은 L4 사람 몫 |
| 기록 파일 한 줄이라도 못 읽음 | 전원 끊김으로 마지막 줄이 잘린 뒤의 모든 확정 | 의도(누적을 모르면 내지 않음). 사람이 잘린 줄을 확인 · 정리해야 풀림 — 보고 |
| 결과 줄 없는 발주 전 줄 = 접수로 셈 | 결과 기록만 실패한 주문의 금액이 그날 누적에 들어감 | 의도(더 막는 쪽) |
| 주문 peer 목록이 있으면 루프백도 목록에 있어야 함 | 목록을 휴대폰 주소로만 채운 뒤 호스트 브라우저에서의 확정 | 해석(지시서 「기본 빈 = 루프백만」). 필요하면 127.0.0.1 을 목록에 더함 — 보고 |
| 확정 때 다시 계산한 상태가 판정 못 함 | 확인 화면 뒤 시세 읽기가 실패한 순간의 확정 | 의도(D6-12) |
| 실계좌 검증 중 | 검증이 도는 동안의 확정 | 지시서 밖 추가 거부 — 검증 측정을 흔들지 않게. 보고 |
| 표지 상한 64개 | 5분 안에 확인 화면을 64번 넘게 연 뒤의 확인 | 메모리 상한 — 5분 뒤 풀림 |
| US 확정 환율이 확인 때보다 높음 | 확인 화면 3,000,000원 → 확정 3,000,001원 | 의도(발주 시점 환율, 큰 쪽) |

## 막지 않는 것(통과하는 것)

- 「장 밖 시간」 · 「추격 자리」 배지(사람 결정 — 보이기만). 장 밖이면서 추격 판정 못 함(오늘 봉 없음 등)도 배지가 「장 밖 시간」 이라 막지 않음 — 보고.
- 브로커 오류(접수 여부 모름)는 하루 누적에 넣지 않음(사람 결정 D6-4a) — 같은 날 다시 내면 실제 접수액이 5,000만 원을 넘을 수 있음 — 남은 위험으로 보고.
- 앱에서 직접 산 금액 · 접수 뒤 앱에서 취소한 주문(취소해도 누적에서 안 뺌 — 더 막는 쪽).
