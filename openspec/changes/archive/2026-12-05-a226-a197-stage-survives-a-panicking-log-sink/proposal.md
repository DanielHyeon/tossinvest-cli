# a226 — 외부 반대 매수 치우기(a197)와 눌림 기록(a218)은 패닉하는 로그 싱크에 엔진을 내주지 않는다

## Why

청산 관측 루프(`ExitObserver.ObserveOnce`)는 손절이 사는 유일한 루프다. 그 루프 밖으로 패닉이 나가면 `Run` · 감독 goroutine 에 회수가 없어
엔진 프로세스가 내려가고 손절도 함께 사라진다(안전 불변식 4, `analysis/census.md` §0).

이 저장소는 그 위험을 a129 규칙으로 막아 왔다 — 「줄 하나의 쓰기는 그 줄만 감싼 recover 안에서」(`exit_order_log.go:18-22`, 선례
`writeExitOrder` · `writeClearCancelLine` · `sourceAgeRecovered` · a225 `writeSellableLine`). 두 곳이 이 규칙을 지키지 않는다(증거 `analysis/`, base `c7fec3694`):

- **a197 외부 반대 매수 치우기 단계** — `externalBuyLog`(전용 청산 로거 `ExitOrderLog`)가 recover 없이 쓴다. 단계의 패닉 회수 처리기가 같은 함수로
  다시 쓰므로, 싱크가 패닉하면 처리기에서 재패닉해 `endExitOrderCycle` → `ObserveOnce` 밖으로 나간다. 운영 `ExitOrderLog` 를 무보호로 쓰는 곳은 이 함수뿐이다(census §4).
- **a218 눌림 기록** — `givebackFailed`(`GivebackLog` = 엔진 로거)가 recover 없이 쓴다. 기록 실패 줄(본문)과 기록 패닉 회수 처리기의 줄(같은 함수) 둘 다
  `ObserveOnce` 의 마지막 defer 에서 밖으로 나간다.
  기존 a218 요구 「그 실패 · 패닉은 판정과 발의에 영향을 주어서는 안 된다」(exit-policy 「추적 하한 이후의 눌림을 기록한다」)가 로그 싱크 패닉에서 깨져 있다 — 이 change 는 그 약속의 수리다.

탐침(`analysis/probe.txt`, 무태그 · `tossos_testseams` 같음): a197 판독 실패 줄 · 판독기 없음 줄 · 빈 목록 줄, a218 기록 실패 · 기록 패닉 뒤 실패 줄 — 다섯 다
「panic escaped ObserveOnce」. 대조 a129 주문 줄 · a225 판독 실패 줄은 같은 싱크에서 회수된다.

현실성(`analysis/realism.md`, 코드만): 지금 생산 싱크(`redact.Writer(os.Stderr)` 위 slog JSON)에서 패닉이 나는 코드 경로는 찾지 못했다(추정) — **잠복 결함**이다.
싱크가 패닉할 수 있게 되는 순간(Writer · 핸들러 교체, 런타임 결함) 피해는 손절 소멸이다. 운영 노출(싱크 패닉 이력)은 안 봤다.

사용자 결정(2026-12-05): 「a197 결함도 별도 change로 진행해」, 「a218도 같이 포함해서 진행해」.

## What Changes

- `externalBuyLog` 의 줄 쓰기를 그 쓰기만 감싼 recover 안에서 한다 — 단계의 일반 줄 8 자리(L141 · L151 · L155 · L163 · L168 · L172 · L214 · L430)와 패닉 회수 처리기의 줄(L114)이 모두 이 한 함수를 지나므로 한 곳에서 닫힌다.
- `givebackFailed` 의 줄 쓰기(두 갈래)를 같은 방식으로 감싼다 — 기록 실패 줄과 처리기 줄이 이 한 함수를 지난다.
- 싱크가 정상이면 줄 · 래치 · 판정은 바이트 그대로다. 줄 쓰기 밖의 패닉(판독기 · 취소 · 원장 · 기록 핸들)은 종전대로 각 단계의 처리기가 회수한다.

## Impact

- 코드: `internal/app/engine/a197_external_opposite_buy.go` 의 `externalBuyLog`, `internal/app/engine/a218_giveback.go` 의 `givebackFailed` — 기존 함수 본문 두 곳(FLM 번들 대상).
  스키마 · config · 토글 · 원장 · 알림 변경 없음.
- 동작: 싱크가 패닉할 때만 바뀐다 — 종전 「엔진 프로세스 정지(손절 소멸)」 → 「그 줄 하나 유실, 루프 계속」. 정상 싱크에서는 변화 0.
- 토글 OFF(upstream 동일): a197 토글 거짓이면 단계가 열리지 않고, a218 토글 거짓이면 기록이 돌지 않아 두 함수가 불리지 않는다 — 변화 0.
- 불변식 4: 손절을 늦추거나 막는 길을 더하지 않는다(쓰기 회수뿐, 브로커 호출 · 대기 0). 막히는(멈춘) 쓰기는 이 change 로 바뀌지 않는다 — 종전과 같이 다음 주기 시작을 늦춘다.
- 롤백: 이전 이미지(스키마 같음).

## Non-goals

- 같은 싱크의 다른 무보호 쓰기 — 시세 통화 경고(`noteQuoteCurrency`, 판정 순회 안이라 위험 순위가 더 높음 — 다음 후보 1순위), a090 미관측 집계 줄(`logUnobserved`, 탐침 (e) 로 같은 결함 재현), 확정 하한 0 보고(`logZeroFloor`),
  엔진 로거 `c.Log` 를 넘겨받는 부품(census: 범위 밖 12 자리) — issues 로, 별도 change 후보.
- 막힌(멈춘) 쓰기의 시한 — recover 로 닫히지 않는 별도 성질(a129 줄과 같음). `recordExternalBuyCritical` 의 알림 꺼짐 줄이 취소 결정 앞이라 막히면 취소 · 다음 주기 손절이 늦는 것도 종전 그대로(issues).
- stderr 끊긴 파이프의 SIGPIPE 정지(recover 로 못 막음, 추정) — issues.
- 인증 기한 감시(`attestation_watch.go:356`)의 같은 모양 — 관측 루프 밖 보조 실행자(조용히 멈춤), issues.
