# a222 design

## 근거 (증거 커밋 a63988414)

- 시세 출처 표 · AST 9 함수(`analysis/ast-evidence/`) · fixture 집계(`analysis/fixture-census/`) · 재현(K1 · U1 · L4 · L5, 꼬리표 무관성 8 쌍) · 후보 C1~C3 실측(거부 정상 입력 · 깨진 시험).
- 운영(Manager, 저널 사본): 열린 exit 행 1(US), 지금까지 158 행 중 고점/진입 > 3 은 0. 토글 `engine.exit_trailing_floor` 는 a218/a219 배포 기록상 켜짐(config 는 읽지 않음).

## 결정

- D1 (C1) 거름 자리 = `ObserveOnce` 포지션 순회 안, 시세를 기호로 찾은 뒤(`!ok` → `no_quote` 다음) · `quoteUsable` 앞뒤 중 구현자가 AST 로 정한다(포지션 시장을 아는 첫 자리 — `observe` 는 시장을 모른다).
  술어: `qc := upper(trim(quote.Currency))`, `mc, known := adoptionCurrency(position.Market)`; `qc ∈ {KRW, USD} && known && qc != mc` 이면 거름.
  `currencyFor`(그 밖 시장을 KRW 로 접음)는 쓰지 않는다 — 모르는 시장을 KRW 로 보면 USD 꼬리표 시세를 잘못 거른다.
- D2 거른 포지션은 `noteUnobservedCause(&cycle, id, unobservedQuoteCurrencyMismatch)`(새 원인 상수 `"quote_currency_mismatch"`)로 a090 미관측에 넣는다.
  원인 문자열이 닿는 소비자(로그 · 알림 · 콘솔 · 저널)를 1.3 에서 전수 확인 — 원인 값이 닫힌 enum · 스키마 · 골든이면 보고 후 정지(그 경우 `no_quote` 재사용 + 구조화 로그 1 줄로 대체할지 Manager 결정).
  `giveback.judged` · `cycle.Judged` 에는 넣지 않는다.
- D3 `observedQuote` 에 `Currency string` 을 더하고 `observe` 가 `q.Currency` 를 싣는다(L948 근처). 다른 필드 · 리스 · 시각 판정 불변.
- D4 `fakePrices` 기본 꼬리표: 기호 → 시장 통화(시험 하네스가 이미 아는 시장 정보로). 기존 시험이 꼬리표에 기대는지 1.3 에서 확인.

## 시험 (RED → GREEN)

1. (RED) K1: KR 포지션(보호선 위 · 아래 둘 다), USD 꼬리표 시세 → 발의 0 · exit_states 무변(고점 · 보호선 · 대기) · 미관측 원인 기록. 다음 주기 KRW 정상 시세 → 평소 판정(보호선 아래면 손절).
2. (RED) U1: US 포지션 LADDER · RATCHET, KRW 꼬리표 140000 → 익절 발의 0 · 고점 무변 · 보호선 무변. 토글 ON 에서 추적 하한 · 눌림 기록 무변(L5 모양).
3. (RED) L4: U1 뒤 정상 USD 시세 → 거짓 매도 없음(대조군과 같은 결과).
4. (회귀 · 대조) 빈 통화 · `"EUR"` · 소문자 `"usd"`(맞는 시장) → 지금처럼 판정, 보호선 아래면 같은 주기 손절. 맞는 꼬리표 시세 결과가 HEAD 와 같다.
5. (RED) 엇갈림 지속 ≥ staleness 임계 → a090 critical 알림 1 · 진입 강화(기존 경로가 새 원인을 받는지).
6. 시장을 모르는 포지션(파싱 불가 market)은 거르지 않는다(`currencyFor` 를 쓰면 실패하도록).

## 변이 원장

- M1 거름 삭제 → 1 · 2 · 3. M2 빈 통화도 거름 → 4. M3 모르는 통화도 거름 → 4. M4 `adoptionCurrency` 대신 `currencyFor` → 6. M5 미관측 기록 없이 `continue` → 1 · 5.
  M6 비교에서 대소문자 · 공백 정규화 제거 → 4(소문자 맞는 꼬리표). 그 밖 구현자가 찾은 분기.

## 롤백

- 이전 이미지(schema 38 같음). 롤백하면 꼬리표 무관 판정으로 돌아갈 뿐 저장 상태 호환 문제 없음.
