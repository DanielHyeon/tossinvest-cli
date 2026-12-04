# a222 — 청산 관측이 시장과 다른 알려진 통화의 시세로 판정하지 않게 한다

## Why

청산 관측 경로(`/api/v1/prices` → `official.adaptPrices` → `ExitObserver.observe` → `ObserveOnce` → `judge`)는 시세의 양수 · 유한 · 시각만 보고
**통화 꼬리표를 읽지 않는다**(`observe` 가 `Quote.Currency` 를 버림, exitloop.go L948 — 증거 `analysis/evidence.md` 시세 출처 표, AST `analysis/ast-evidence/`).
편입 경로(`observeCandidates`, adoption.go L341)와 전략 진입 엄격 판독기(`CURRENCY_MISMATCH`)는 통화를 대조한다.

통화가 시장과 엇갈린 시세가 **한 번만** 들어와도(엔진 · 저널 하네스 실측, 토글 2 × 정책 2 전부):
- KR 포지션에 USD 숫자(예: 50.2) → 그 주기에 전량 손절 매도 발의(거짓 손절).
- US 포지션에 KRW 숫자(예: 140000) → 익절 발의 · 고점 영구 기록 · 보호선 상향, 그 주문이 만료된 뒤 정상가에서 전량 매도(토글 ON 이면 추적 하한이 거짓 고점 기준으로 커밋).
- 같은 숫자에 맞는 꼬리표 · 틀린 꼬리표를 붙인 8 쌍의 결과가 줄 단위로 같다 — 경로가 꼬리표를 전혀 보지 않는다.

발생 빈도는 미측정이다(공식 fixture 24 행에 엇갈린 행 0, 실계좌 원문 캡처 0). 운영 저널 사본(2026-12-04 Manager 측정)에서 지금까지 exit 행 158 개 중
고점/진입가 > 3 은 0 — 과거 흔적 없음. 그러나 공식 계약이 `currency` 를 필수로 싣고 「unknown enum 허용」을 예고하며, 오류 한 번의 결과가 전량 매도라
방어 비용(한 술어) 대비 위험이 크다. a219 issues 에서 넘어온 후보.

사용자 결정(2026-12-04): 「모두 다 진행」. 수리 후보 선택은 Manager(증거 추천 C1).

## What Changes

- `ObserveOnce` 의 포지션별 순회에서, 시세 통화가 **알려진 값(KRW · USD)이고** 포지션 시장의 통화(kr → KRW, us → USD)도 알려졌는데 **둘이 다르면**
  그 시세로 판정하지 않고 그 포지션을 그 주기의 미관측으로 기록한다(a090 미관측 경로 — 원인 `quote_currency_mismatch`, 지속되면 기존 staleness critical 알림 · 진입 강화).
- 빈 통화 · 알려지지 않은 통화 · 알려지지 않은 시장의 시세는 **지금처럼 판정한다**(거르지 않음 — 손절 관측을 끄지 않는다, 안전 불변식 4).
- 시세를 판정에 넘기는 내부 값(`observedQuote`)에 통화 꼬리표를 싣는다. 브로커 호출 수 · 시세 출처 · 편입 경로 · 엄격 판독기 변경 없음.
- 시험 가짜 시세(`fakePrices`)의 기본 꼬리표를 기호의 시장 통화로(지금은 US 기호에도 `"KRW"`).

## Impact

- 코드: `internal/app/engine/exitloop.go`(`observe` · `ObserveOnce` · `observedQuote`), `internal/app/engine/exit_unobserved.go`(원인 상수 1), 시험.
- 동작: 엇갈린 시세가 오는 주기에는 그 포지션의 판정(손절 포함)이 그 주기만 멈춘다 — 그 시세로 판정하면 거짓 전량 매도이므로 보수 방향. 계속 오면 a090 의 60 초 staleness
  critical 알림과 진입 강화가 사람을 부른다(조용히 손절이 사라지지 않음).
- 토글 OFF 동작이 바뀐다 — 토글 기능이 아니라 결함 수리.
- 스키마 · config 변경 없음. 롤백: a220(또는 그 뒤 배포된) 이미지, 백업 복원 불필요.

## Non-goals

- 꼬리표는 맞는데 단위가 틀린 시세(가격 비율 상식선 C4) — US 는 가격 제한폭이 없어 실제 폭락에서 손절을 끌 위험, 측정 안 함.
- 빈 통화 · 모르는 통화 거르기(C2 · C3) — 공식 계약이 예고한 unknown enum 에서 손절을 끈다.
- 같은 기호가 KR · US 양쪽에 있을 때 청산 관측이 시장 없이 기호로만 시세를 찾는 문제(exitloop.go L566) — issues.
- 브로커가 터무니없는 지정가를 받는지 — 미측정, issues.
