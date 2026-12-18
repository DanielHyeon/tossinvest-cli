# a241 L1 확인 기록(task 1.2 · 1.3 · 1.5)

값은 전부 지어낸 것(종목 `999999` · `ZZTEST`, 가격 10,000원대 · 100달러대). 실 API · 운영 설정 · 운영 콘솔 0.

## 변이(계산 · 엔진 대조 시험, 2026-12-18, `go test ./internal/console/ -run TestA241`, 사본 없이 원본 교체 → 복원 sha 확인)

| ID | 변이 | 결과 |
|---|---|---|
| M1 | 콘솔 `preTradeTrailKeep` "0.98" → "0.97" | CAUGHT(`TestA241TrailingFloorFactorsMatchTheEngine` 외) |
| M3 | ATR 사용 배수 주의 `>= 2` → `> 2` | CAUGHT |
| M4 | 원화 올림 제거(`ptCeilInt` 의 +1) | CAUGHT |
| M5 | 필요 완성 일봉 15 → 14 | CAUGHT |
| M6 | 완성 봉 판정 `day < today` → `<=`(오늘 봉 섞임) | CAUGHT |
| M7 | KR 주의 `Hour() < 9` → `<= 9` | CAUGHT |
| M8 | 본전 모형 `costs.DefaultModel()` → `costs.Model{}` | CAUGHT(생성자 AST 대조 · 손절 · US 추적 시험) — 첫 판은 문자열이 주석에도 있어 적용 실패(하네스 오류, 결과 아님) → 코드 줄로 다시 적용 |
| M9 | 달력 날짜 불일치 검사 제거 | CAUGHT |
| M10 | 한도 권고 `>` → `>=` | CAUGHT |

리뷰 뒤 수리에 대한 변이(같은 방법):

| ID | 변이 | 결과 |
|---|---|---|
| M11 | 일봉 시각 정렬 제거 | CAUGHT(`TestA241DailyOrderDoesNotMatter`) |
| M12 | 오래된 시세 판정 제외 갈래 제거 | CAUGHT(`TestA241PreTradeCacheBoundsFailuresAndStaleness`) |
| M13 | 계산에 자른 입력을 넘김 | 첫 판 SURVIVED → HTTP 시험 `TestA241OverLongInputIsRejectedNotClipped` 추가 뒤 CAUGHT |
| M14 | KR 달력 개장 전 주의 제거 | CAUGHT(`TestA241KRLateOpenDayIsStillPreOpen`) |
| M15 | 실패 시도 시각 기록 제거(TTL 이 실패를 안 묶음) | CAUGHT |
| M16 | 편입 설정 거부 갈래 제거 | CAUGHT(`TestA241StopNeedsAUsableAdoptionBlock`) |

엔진 쪽 상수를 바꾸는 변이(M2)는 하지 않음 — 엔진 파일은 읽기만(지시서). 엔진 쪽 변화는 같은 AST 대조가 반대 방향으로 잡음(비교가 대칭).
복원: 매 변이 뒤 원본 복사, 끝에 `sha256` 앞 16자 `dafe78d1e2c0ff76` 일치 확인.

## 화면(규칙 13)

- 띄운 방법: 커밋하지 않은 임시 시험 하나가 `newHarness` 콘솔(지어낸 `PreTrade` seam · 가짜 편입 설정 · 고정 시계)을 `127.0.0.1:18741` 에 60초 띄움 → `google-chrome --headless=new` 로 캡처. 끝나고 그 파일은 지움.
- `screens/kr-390.png` — KR, 휴대폰 폭 390px, 지금가 10,360원(추격 한도 10,300원 위): 「주의」 · 2.3배 · 한도 권고 · 손절 10,049원(−3%) · 본전 10,412원 · 추적 하한 설명 · 10주 103,600원 · 1회 상한 이내.
- `screens/us-390.png` — US, 390px, 가격 12.345 입력 → $12.34(호가 내림), 환율 읽기 실패 → 원화 「계산 불가 — 환율 없음」 · 상한 비교 못 함, 「보통」.
- `screens/kr-1280.png` — 같은 KR 화면 데스크톱 폭.
- 캡처 뒤 바꾼 것 둘: ① 상태 줄 시장 세션을 조회 종목 시장으로(캡처의 US 화면 상태 줄은 고치기 전 「outside KR regular hours」 — 고친 뒤 HTML 에서 「US regular hours」 확인), ② 폼 action 에 `#pt-verdict`(제출 뒤 판정 칸으로 이동 — HTML 확인, 다시 캡처 안 함).
- HTTP: GET 200 · `POST /buy-check` 405 · 빈 조회 200(폼만). 상태 줄 시장 세션이 조회 종목 시장을 따름(US 조회에서 「US regular hours」 확인).
- 콘솔 오류: chrome `--enable-logging=stderr` 로그에서 `CONSOLE(` · `Content Security Policy` · `Refused to` 0건(페이지에 스크립트 없음). 실패한 요청은 별도로 재지 않음(외부 자원 없음 — favicon 요청은 확인 안 함).
- 하지 않은 것: 실제 휴대폰 · 테일스케일 경로로 열기(L4, 사람), 스크린리더 실기 확인.

## 자기 리뷰(gstack `review`, 2026-12-18 — task 1.6)

- 돌린 것: 핵심 점검(checklist) · 전문 리뷰 2(Testing · Maintainability) · 적대 패스 1. 건너뛴 것: Security · Performance · Design · Simplification ·
  State Machines 전문 리뷰(비례 원칙 — 읽기 전용 화면, 화면은 위에서 직접 확인). 그래서 gstack 기록상 `completed:false`.
- CRITICAL 0. 고친 것: ① 계산에 32자로 자른 입력이 들어가던 것(원문으로 검사) ② 상한 문구의 「300만 원」 하드코딩(상수에서) ③ 실패 뒤 앞 읽기를
  기한 없이 판정에 쓰던 것(30초 넘으면 계산 불가) ④ 본전 · 무장가 표시가 반올림이라 본전 아래로 보일 수 있던 것(올림) ⑤ KR 늦게 여는 날
  (달력 개장 전도 주의) ⑥ 처음 손절의 기준이 편입 때 관측가라는 안내 ⑦ 시험 보강(추적 폭 문장 · US 무장가 값 · 일봉 역순 · 편입 거부 갈래 ·
  실패 TTL · 오래된 시세 · 저점 대비 · 첫 거래가 · 가격 입력 오류 · 긴 입력).
- 남긴 것(사람 · 다음 로트): 화면 설명 문장의 기준 숫자(2 · 09:00 · 14)가 상수와 별도 표기 · US 환율의 유효 기간(validUntil) 미검사(L3 발주는
  권위 환율 + 유효 기간 필수) · US 일봉 날짜 관례 미측정(화면에 표시) · 정적 검사 예외 확장(consoleAccountReads 에 "/buy-check") 은
  gate 편집이라 사람 확인 대상(spec 문장과 같은 커밋).
