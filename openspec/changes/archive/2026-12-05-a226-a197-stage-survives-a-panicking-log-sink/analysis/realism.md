# a226 현실성 증거 (코드만) — base c7fec3694, Go 1.26.5

근거는 코드 줄뿐임. 코드로 확인하지 못한 것은 **추정** 으로 적음. 운영 노출(운영 로그의 싱크 패닉 이력 · 토글 값)은 **안 봤음**(운영 로그 · config 읽기 금지).

## 1. 생산 싱크에서 패닉이 날 수 있는 길

쓰기 사슬(census.md §4): `obs.Logger.emit` → `slog.Logger.Log`(handler 오류는 버림, `_ = l.Handler().Handle(…)`) → `redact.(*handler).Handle` →
`slog.JSONHandler.Handle` → `redact.(*writer).Write` → `os.Stderr.Write`.

| 자리 | 패닉 거둠 | 판단 |
|---|---|---|
| 속성 값의 `MarshalJSON` · `String` · `Error` · `LogValue` | 거둠 — redact `scrubAttr` recover(sinks.go:94-99), slog `appendValue` recover(handler.go:587), `Value.Resolve` recover(value.go:503) | a197 · a218 줄의 인자는 문자열 · 정수 리터럴뿐(a197:444, a218:145-152)이라 이 길 자체가 없음 |
| `redact.String(r.Message)`(sinks.go:41) · `redact.String` in `writer.Write`(sinks.go:163) | 안 거둠 | 문자열에 대한 RLock · `strings` · `regexp` 치환뿐 — 패닉 길을 코드에서 찾지 못함(**추정: 없음**) |
| slog `ReplaceAttr` → `clk.Now()`(obs/log.go:114-119) | 안 거둠 | 생산 `clock.System()` — 패닉 길 없음(추정) |
| `JSONHandler` 의 `h.mu.Lock(); defer Unlock(); h.w.Write`(handler.go:320-322) · `*os.File.Write` | 안 거둠 | `os.File.Write` 는 오류(EBADF · EPIPE 등)를 돌려줄 뿐 패닉하지 않음(Go 표준 동작, 이 저장소에서 실측 안 함) |

결론: **현재 생산 배선에서 싱크가 패닉하는 코드 경로는 찾지 못함.** 결함은 a129 계약(exit_order_log.go:18-22 「줄 하나의 쓰기는 그 줄만 감싼 recover 안에서」)을
a197 · a218 처리기가 지키지 않는 **잠복 결함**이고, 싱크가 패닉할 수 있게 되는 순간(Writer 교체 · 새 핸들러 · 런타임 결함) 엔진 프로세스가 내려가 손절이 사라짐.
현실 발생 가능성은 낮음(**추정**), 발생 시 피해는 안전 불변식 4 위반(프로세스 정지 = 손절 없음 — runtime.go:306-308 감독 goroutine 에 recover 없음).

참고(범위 밖 · recover 로 못 막음): Go 는 `SIGPIPE` 를 Notify 하지 않은 프로그램이 fd 1 · 2 의 끊긴 파이프에 쓰면 SIGPIPE 로 끝냄(os/signal 문서 — 이 저장소에서 실측 안 함).
`rg 'SIGPIPE|signal\.(Notify|Ignore)'` 결과 엔진은 SIGPIPE 를 다루지 않음(engine.go:843 의 `signal.Notify` 대상 신호는 안 봤음). stderr 를 읽는 쪽이 죽으면 이것이 더 현실적인 정지 경로일 수 있음(**추정**).

## 2. 막히는 쓰기의 영향

- 막힘 지점은 `JSONHandler` 의 `h.mu` 를 쥔 `Write`(handler.go:320-322). 생산 Logger 는 하나라(census.md §4) 같은 핸들러를 쓰는 **모든 goroutine 의 줄**이 함께 멈춤.
- a197 줄: `endExitOrderCycle` L239(AST) → ObserveOnce 의 defer L541(AST) — 그 주기의 판정 · 제출이 다 끝난 뒤. 막히면 ObserveOnce 가 돌아오지 않아 Run 이 L478 · L479(Sleep)에
  못 감 → **다음 주기 시작이 쓰기가 풀릴 때까지 밀림**. 「다음 주기 시작만 늦춘다」 는 이 주기 손절에 대해 맞음. 단 **상한이 없음**(싱크가 계속 막히면 다음 주기 손절도 없음).
  이것은 같은 함수의 a129 줄(L250 writeExitOrder)이 이미 가진 성질과 같음 — a197 이 새로 더하는 막힘 노출은 없음.
  - 예외 하나: `recordExternalBuyCritical` 의 L430 줄(알림 꺼짐, AST B1 if L429)은 handleExternalBuy L177 에서 **취소 결정 · 제출(L186 · L200) 앞**에 씀 — 막히면 외부 매수 취소가 늦어지고,
    그 취소가 다음 주기 손절을 여는 것이므로 손절도 그만큼 늦어짐. L141 · L151 · L155 · L163 · L168 · L172 는 조기 반환 갈래의 마지막 문장이라 그 뒤 일이 없음.
- a218 줄: recordGivebackMarks 는 ObserveOnce 의 맨 마지막 defer(L539) — 막히면 위와 같이 다음 주기 시작이 밀림.
- 범위 밖 참고: `noteQuoteCurrency`(exitloop.go L609, 판정 순회 안) · `settleUnobserved`(L565 · L625, 본문)는 판정 경로 안에서 같은 싱크에 씀 — 막히면 **같은 주기의 뒤 포지션 판정 · 제출**이 밀림.
