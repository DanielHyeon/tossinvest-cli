# a222 design

## 근거 (증거 커밋 a63988414)

- 시세 출처 표 · AST 9 함수(`analysis/ast-evidence/`) · fixture 집계(`analysis/fixture-census/`) · 재현(K1 · U1 · L4 · L5, 꼬리표 무관성 8 쌍) · 후보 C1~C3 실측(거부 정상 입력 · 깨진 시험).
- 운영(Manager, 저널 사본): 열린 exit 행 1(US), 지금까지 158 행 중 고점/진입 > 3 은 0. 토글 `engine.exit_trailing_floor` 는 a218/a219 배포 기록상 켜짐(config 는 읽지 않음).

## 결정

> 분기 번호: D1 의 B6 · B7 은 편집 전 번호다. 편집 후 코드(exit_unobserved.go 원인 주석)는 거름 = B7, quoteUsable = B8 이며 의미는 같다.

- D1 (C1) 거름 자리 = `ObserveOnce` 포지션 순회 안, 시세를 기호로 찾은 뒤(`!ok` → `no_quote` 다음) · `quoteUsable` 앞뒤 중 구현자가 AST 로 정한다(포지션 시장을 아는 첫 자리 — `observe` 는 시장을 모른다).
  거름 자리는 B6(`no_quote`) 뒤 · B7(`quoteUsable`) 앞(구현 1.3 AST 확정).
  술어(**방향을 가림**, r2 P2-1): `qc := upper(trim(quote.Currency))`, `mc, known := adoptionCurrency(position.Market)`, 수치는 표준 라이브러리 `math/big.Rat` 으로 정확히 비교
  (유한 양수 십진만 판단 가능, r2 P3-1 · P3-2; float 경계 오차 금지). 정정(구현 2.1 실측 go1.26.5): `big.Rat.SetString` 은 `Inf` · `NaN` 은 거부하지만 `0x10` · `0b101` · `1/20` · `1e3` · `1_000` 을 받는다 — 그래서 먼저 기존 `riskcalc.CanonicalDecimal`(부호 · 숫자 · 점 하나)로 판독한 뒤 `big.Rat` 으로 비교한다(변이 M17).
  - KR 포지션(mc = KRW) · qc = USD · `price < entry/20` → 거름(USD 숫자는 약 1/1400 로 **작아진다**).
  - US 포지션(mc = USD) · qc = KRW · `price > max(entry, highWater)×20` → 거름(KRW 숫자는 약 1400 배로 **커진다**). `highWater` 는 그 exit 상태의 고점이 유한 양수일 때만,
    아니면 entry 만(r2 P3-4 — 20 배 넘게 오른 장기 보유의 꼬리표만 틀린 정상 시세를 거르지 않게).
  - 반대 방향(KR · USD 꼬리표 · 큰 숫자, US · KRW 꼬리표 · 작은 숫자)은 오규모일 수 없으므로 거르지 않는다 — 꼬리표만 틀린 정상 시세(예: US 갭 하락 −96%)의 손절을 끄지 않는다(r2 P2-1).
  - 경계는 배타(정확히 1/20 · 20 배는 거르지 않음).
  `qc ∈ {KRW, USD} && known && qc != mc` 인데 거르지 않은 시세는 판정하고 구조화 경고 로그를 남긴다 — **경고는 B7 통과 뒤 · `cycle.Judged++`(L581) 앞**(판정할 때만, r2 P2-2).
  경고는 포지션별 연속 구간마다 한 번(꼬리표가 시장 통화로 돌아오거나 빈 값이면 래치 해제, 프로세스 메모리) — 2 초 주기로 하루 43,200 줄을 막는다(r2 P3-5).
  필드: 포지션 id · 시장 · 꼬리표만(가격 · 수량 없음).
  20 배 문턱 근거: KRW/USD 환율 약 1,300~1,500 ≫ 20. 문턱의 근거 데이터는 저장소에 없다(evidence.md:141). 놓치는 경우: US 가 진입가(또는 고점) 대비 약 −98.6% 아래로 떨어진 뒤 ·
  KR 이 약 70 배 넘게 오른 뒤의 오규모 시세는 창 안에 들어와 지금처럼(HEAD 와 같이) 판정된다(r2 P3-4 — HEAD 보다 나빠지지 않음).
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
5b. (RED) 꼬리표만 틀림: US 진입 100 · KRW 꼬리표 90 → 판정 계속(보호선 아래면 같은 주기 손절) · 경고 로그 1. 규모 경계(정확히 20 배 · 1/20 은 판정) 양쪽 —
    소수 진입가 경계(예: 진입 0.0029 · 시세 0.0580, 진입 0.0015 · 시세 0.000075 — float 비교면 거르는 값, r2 P3-1) 포함.
    반대 방향 둘(r2 P2-1): US 진입 10 · KRW 꼬리표 0.40(−96%) → 판정 · 보호선 아래면 손절 · 경고; KR 진입 1000 · USD 꼬리표 25000 → 판정 · 경고.
    고점 기준(r2 P3-4): US 진입 10 · 고점 300 · KRW 꼬리표 290 → 판정(entry×20 은 넘지만 고점×20 안).
5c. 브로커 호출 수: 엇갈린 시세가 있어도 `fakePrices.calls` 가 HEAD 와 같다(spec 「브로커 호출을 더해서는 안 된다」).
5d. 진입가 판단 불가(빈 · 0 · `"-5"` · `"abc"` · `"Inf"` · `"NaN"`) + 꼬리표 · 규모 엇갈림 → 거르지 않는다(r2 P3-2).
5e. (RED) 꼬리표만 엇갈림 + 임대 만료 → 경고 0, 원인 `quote_expired`(r2 P2-2). 경고 래치: 같은 포지션 연속 N 주기 → 경고 1, 정상 꼬리표 한 주기 뒤 다시 엇갈림 → 경고 1 더.
5f. 경고 내용: 가격 · 수량 필드 없음. 맞는 · 빈 · 모르는 꼬리표, 거른 경우에는 경고 0(r2 P3-5).
5g. (RED) KR 포지션 · 꼬리표 `" usd "` · 오규모 → 거름(정규화 변이를 잡는 시험, r2 P3-3).
6. 시장을 모르는 포지션(파싱 불가 market)은 거르지 않는다(`currencyFor` 를 쓰면 실패하도록).

## 변이 원장

- M1 거름 삭제 → 1 · 2 · 3. M2 빈 통화도 거름 → 4. M3 모르는 통화도 거름 → 4. M4 `adoptionCurrency` 대신 `currencyFor` → 6. M5 미관측 기록 없이 `continue` → 1 · 5.
  M6 비교에서 대소문자 제거 · 공백 정규화 제거(각각) → 5g. M7 규모 조건 삭제(꼬리표만) → 5b. M8 문턱 경계(`<` ↔ `<=`) → 5b 경계.
  M9 진입가 판단 불가 시 거름 → 5d. M10 경고를 B7 앞으로 → 5e. M11 방향 검사 삭제(양쪽 문턱) → 5b 반대 방향. M12 `big.Rat` 대신 float 비교 → 5b 소수 경계.
  M13 고점 기준 삭제(entry 만) → 5b 고점. M14 경고 래치 삭제 → 5e. 그 밖 구현자가 찾은 분기.
- 증거의 C1 실측(`experiments/candidateC1.go.txt`)은 `currencyFor` · `no_quote` 를 쓴 판이라 최종 술어와 다르다 — RED/GREEN 에서 최종 술어로 다시 잰다(리뷰 P3).

## 롤백

- a222 배포 직전 이미지(schema 38 같음). 롤백하면 꼬리표 무관 판정으로 돌아갈 뿐 저장 상태 호환 문제 없음.
