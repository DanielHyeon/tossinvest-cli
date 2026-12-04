# a222 design

## 근거 (증거 커밋 a63988414)

- 시세 출처 표 · AST 9 함수(`analysis/ast-evidence/`) · fixture 집계(`analysis/fixture-census/`) · 재현(K1 · U1 · L4 · L5, 꼬리표 무관성 8 쌍) · 후보 C1~C3 실측(거부 정상 입력 · 깨진 시험).
- 운영(Manager, 저널 사본): 열린 exit 행 1(US), 지금까지 158 행 중 고점/진입 > 3 은 0. 토글 `engine.exit_trailing_floor` 는 a218/a219 배포 기록상 켜짐(config 는 읽지 않음).

## 결정

- D1 (C1) 거름 자리 = `ObserveOnce` 포지션 순회 안, 시세를 기호로 찾은 뒤(`!ok` → `no_quote` 다음) · `quoteUsable` 앞뒤 중 구현자가 AST 로 정한다(포지션 시장을 아는 첫 자리 — `observe` 는 시장을 모른다).
  술어: `qc := upper(trim(quote.Currency))`, `mc, known := adoptionCurrency(position.Market)`, `ref` = 그 포지션 exit 상태의 진입가(파싱 불가 · 0 이하면 규모 판단 불가);
  `qc ∈ {KRW, USD} && known && qc != mc && ref 판단 가능 && (price < ref/20 || price > ref×20)` 이면 거름(C1′, 리뷰 P1).
  `qc ∈ {KRW, USD} && known && qc != mc` 인데 규모가 맞거나 ref 판단 불가면 거르지 않고 판정 + 구조화 경고 로그 1 줄(포지션 id · 시장 · 꼬리표 — 가격 · 수량 없음).
  20 배 문턱 근거: KRW/USD 환율 약 1,300~1,500 ≫ 20, 하루 · 보유 중 정상 가격 변화가 진입가의 20 배를 넘는 일과 꼬리표 오류가 겹치는 경우만 놓친다.
  `currencyFor`(그 밖 시장을 KRW 로 접음)는 쓰지 않는다 — 모르는 시장을 KRW 로 보면 USD 꼬리표 시세를 잘못 거른다.
- D2 거른 포지션은 `noteUnobservedCause(&cycle, id, unobservedQuoteCurrencyMismatch)`(새 원인 상수 `"quote_currency_mismatch"`)로 a090 미관측에 넣는다.
  원인 문자열이 닿는 소비자(로그 · 알림 · 콘솔 · 저널)를 1.3 에서 전수 확인 — 원인 값이 닫힌 enum · 스키마 · 골든이면 보고 후 정지(그 경우 `no_quote` 재사용 + 구조화 로그 1 줄로 대체할지 Manager 결정).
  `giveback.judged` · `cycle.Judged` 에는 넣지 않는다.
- D3 `observedQuote` 에 `Currency string` 을 더하고 `observe` 가 `q.Currency` 를 싣는다(L948 근처). 다른 필드 · 리스 · 시각 판정 불변.
- D4 `fakePrices` 기본 꼬리표: `Prices(symbols)` 는 시장을 모르므로, 하네스에 명시 맵(기호 → 통화)을 두고 맵에 없는 기호는 「숫자로만 된 기호 → KRW, 그 밖 → USD」 규칙을
  쓰되 그 규칙을 고정하는 시험을 둔다(리뷰 P3 — 부정 단언만으로는 잘못된 꼬리표가 숨는다). 기존 시험이 꼬리표에 기대는지 1.3 에서 확인.

## 시험 (RED → GREEN)

1. (RED) K1: KR 포지션(보호선 위 · 아래 둘 다), USD 꼬리표 시세 → 발의 0 · exit_states 무변(고점 · 보호선 · 대기) · 미관측 원인 기록. 다음 주기 KRW 정상 시세 → 평소 판정(보호선 아래면 손절).
2. (RED) U1: US 포지션 LADDER · RATCHET, KRW 꼬리표 140000 → 익절 발의 0 · 고점 무변 · 보호선 무변. 토글 ON 에서 추적 하한 · 눌림 기록 무변(L5 모양).
3. (RED) L4: U1 뒤 정상 USD 시세 → 거짓 매도 없음(대조군과 같은 결과).
4. (회귀 · 대조) 빈 통화 · `"EUR"` · 소문자 `"usd"`(맞는 시장) → 지금처럼 판정, 보호선 아래면 같은 주기 손절. 맞는 꼬리표 시세 결과가 HEAD 와 같다.
5. (RED) 엇갈림 지속 ≥ staleness 임계 → a090 critical 알림 1 · 진입 강화, **알림 · 로그의 원인이 `quote_currency_mismatch`** 임을 단언(리뷰 P3 — 원인 없이 continue 해도 집계는 `not_in_working_set` 으로 같아 M5 가 살아남는다).
5b. (RED) 꼬리표만 틀림: US 진입 100 · KRW 꼬리표 90 → 판정 계속(보호선 아래면 같은 주기 손절) · 경고 로그 1. 규모 경계(정확히 20 배 · 1/20) 양쪽.
5c. 브로커 호출 수: 엇갈린 시세가 있어도 `fakePrices.calls` 가 HEAD 와 같다(spec 「브로커 호출을 더해서는 안 된다」).
5d. 진입가 판단 불가(빈 · 0) + 꼬리표 · 규모 엇갈림 → 거르지 않는다.
6. 시장을 모르는 포지션(파싱 불가 market)은 거르지 않는다(`currencyFor` 를 쓰면 실패하도록).

## 변이 원장

- M1 거름 삭제 → 1 · 2 · 3. M2 빈 통화도 거름 → 4. M3 모르는 통화도 거름 → 4. M4 `adoptionCurrency` 대신 `currencyFor` → 6. M5 미관측 기록 없이 `continue` → 1 · 5.
  M6 비교에서 대소문자 · 공백 정규화 제거 → 4(소문자 맞는 꼬리표) · KR 포지션 `" usd "` 규모 불일치 거름 시험. M7 규모 조건 삭제(꼬리표만) → 5b. M8 문턱 경계(`<` ↔ `<=`) → 5b 경계.
  M9 진입가 판단 불가 시 거름 → 5d. 그 밖 구현자가 찾은 분기.
- 증거의 C1 실측(`experiments/candidateC1.go.txt`)은 `currencyFor` · `no_quote` 를 쓴 판이라 최종 술어와 다르다 — RED/GREEN 에서 최종 술어로 다시 잰다(리뷰 P3).

## 롤백

- a222 배포 직전 이미지(schema 38 같음). 롤백하면 꼬리표 무관 판정으로 돌아갈 뿐 저장 상태 호환 문제 없음.
