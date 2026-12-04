# a222 review

## proposal-freeze 적대 리뷰 1회차 (2026-12-04, HEAD 7240183ec) — BLOCKER 0 · P1 1 · P2 2 · P3 6

| # | 발견 | 처분 |
|---|---|---|
| P1 | 꼬리표만 틀리고 숫자는 맞는 결함이 계속되면 C1 이 정상 손절을 사람 개입 전까지 끈다(scratch 실측: 60 초 알림 · 매도 0). 손 조립 틀 2 곳이 시장 무관 `"KRW"` 고정 — 현실적 결함 유형 | **수용 — C1′**: 꼬리표 불일치 AND 진입가 대비 규모 20 배 밖일 때만 거름, 꼬리표만 틀리면 판정 + 경고 로그(Manager 결정) |
| P2-1 | 비상 청산 `aggressivePrice`(flatten/liquidate.go L380-394) · tracer.go:385 도 통화 미대조 | issues(별도 change 후보) · proposal 고지 |
| P2-2 | 간헐 엇갈림은 a090 critical 로 안 올라감(150 초 교대 실측: 알림 0) — 손절은 격 주기 생존 | Non-goal 고지(횟수 경보 안 만듦) |
| P3-1 | M5 를 시험 5 가 못 잡음(원인 없이 continue 해도 `not_in_working_set` 으로 집계 같음) | 수용 — 시험 5 가 원인 문자열 단언 |
| P3-2 | spec 대소문자 · 공백 처리 미명시(design 은 정규화) | 수용 — spec 명시 |
| P3-3 | D4 구현 불가(`Prices(symbols)` 는 시장 모름) | 수용 — 명시 맵 + 규칙 고정 시험 |
| P3-4 | 증거 C1 실측은 금지된 M4 판(`currencyFor` · `no_quote`) | 수용 — RED/GREEN 에서 최종 술어로 재측정 |
| P3-5 | 롤백 대상 표기 불확실 | 수용 — 「a222 배포 직전 이미지」 |
| P3-6 | 「브로커 호출을 더하지 않음」 시험 없음 | 수용 — 시험 5c |

확인됨(문제없음): 시장 값 집합은 kr/us 뿐(`normaliseMarket` · `adoptionCurrency` · `ParseMarket`), fixture 거부 0, a090 이 새 원인을 받음(원인 소비자 시험 밖 0), 기호 충돌은 C1 이 개선, 거른 주기 부수효과 없음(reportSourceAge · giveback 은 judged 만), 소비 쪽 거름이 Retrier 재호출을 피함.
