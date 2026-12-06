# a233 로트 1a 건전성 변이(tasks 3.4·3.5·3.6·3.6.1·3.6.3)

- 하네스: `lot1a-mutate.sh` (3.0-mutate.sh 와 같은 방식 — 백업 → 한 곳 치환(앵커 1회 아니면 중단) → 패키지 시험 →
  백업에서 복원 → `sha256sum -c`. git checkout·stash·restore 안 씀).
- 원 출력: `lot1a-mutations-output.txt` (무변이 대조군 전·후 GREEN, 변이마다 실패 출력·판정·복원 확인).
- 판정: `--- FAIL` 줄이 있어야 CAUGHT, 빌드 실패는 INVALID, 시험 통과는 SURVIVED.
- 결과(2026-12-07 후속 수리 뒤 전체 재실행): **41 / 41 CAUGHT**, SURVIVED 0, INVALID 0 (mx21~33 은 gstack 리뷰 1·2회차 수정의 회귀 시험, mx34~40 은 Manager 독립 검증 후속 수리). 대조군 전·후 GREEN, 모든 변이 뒤 sha256 복원 확인.

| id | 파일 | 변이(규칙을 이렇게 깨뜨림) | 판정 | 잡은 시험 |
|---|---|---|---|---|
| mx01 | laneb.go | B-noavg 도 물타기 | CAUGHT | TestBAndNoAvgByteIdentical, TestLaneBAveraging |
| mx02 | account.go | leg·averaging_tranche 「정확히 하나」 검사 제거 | CAUGHT | TestCheckRecordsBuyFields |
| mx03 | account.go | 현금 20% → 0% | CAUGHT | TestBuyRoomBoundaries |
| mx04 | account.go | 국면 상한 제거 | CAUGHT | TestBuyRoomBoundaries |
| mx05 | account.go | 종목(업종 묶음) 40% 제거 | CAUGHT | TestPlaceBuyReducesOrHolds, TestBuyRoomBoundaries |
| mx06 | account.go | 손절 체결가 min(손절가, 봉 시가) → 늘 손절가 | CAUGHT | TestEntryDayExitAfterEntryLabel, TestExitPhaseDayTwo, TestExitOverBarsLaneA/B |
| mx07 | account.go | 손절 저가 ≤ → < | CAUGHT | TestExitOverBarsLaneA/B |
| mx08 | account.go | B +3% 단계가 1/7 대신 전량 | CAUGHT | TestBAndNoAvgByteIdentical, TestExitOverBarsLaneB |
| mx09 | account_day.go | 보류된 진입을 다음 날로 이월 | CAUGHT | TestEntryHeldNoCarry |
| mx10 | account_day.go | 수량 내림 → 반올림 | CAUGHT | TestEntryDayExitAfterEntryLabel, TestBAndNoAvgByteIdentical |
| mx11 | dividend.go | 배당 현금 적립 안 함 | CAUGHT | TestDividendCashNoReinvest |
| mx12 | session.go | KR 15:31 이름표 제외(사람 결정 3a 되돌림) | CAUGHT | TestSessionCalendarInput 외 3 |
| mx13 | account_day.go | 기존 보유분 추가에도 진입일 청산 재판정 | CAUGHT | TestEntryDayExitsOnlyForNewPositions |
| mx14 | lanea.go | 국면 악화 축소를 이익 큰 종목부터 | CAUGHT | TestRegimeWorsening |
| mx15 | laneb.go | 국면 악화일 B 신규 매수 허용 | CAUGHT | TestRegimeWorsening |
| mx16 | account_day.go | 지수 -4% 경계 ≤ → < | CAUGHT | TestEntryGapRules |
| mx17 | account_day.go | 청산 단계 없이 진입·신호 단계 허용 | CAUGHT | TestDayPhaseOrder |
| mx18 | regime.go | 국면 낡음 2 → 3 거래일 | CAUGHT | TestRegimeStaleLastBar |
| mx19 | account.go | 하루 신규 매수 2 → 3 | CAUGHT | TestLaneADailyLimitAndPriority |
| mx20 | session.go | 정규장 필터 제거 | CAUGHT | TestExtendedHoursLedgerIdentical(3.6.1 장부 전체) 외 4 |
| mx21 | lanea.go | 주문 high52 를 RatString(「분자/분모」)으로 | CAUGHT | TestExtendedHoursLedgerIdentical(US 소수 52주 고가) |
| mx22 | lanea.go | 5b 중립일에도 US 50% 제한 | CAUGHT | TestLaneAFractionAndCap |
| mx23 | laneb.go | 신호 단계 평가를 D 종가로만(정지 종목이 계좌 신호를 막음) | CAUGHT | TestHaltedHoldingDoesNotBlockSells |
| mx24 | fill.go | 체결 입력 시장·날짜 대조 제거 | CAUGHT | TestDayInputGuards |
| mx25 | account_day.go | 거래일 건너뛰기 허용 | CAUGHT | TestDayInputGuards |
| mx26 | session.go | 0 가격 허용(봉·일봉·포지션 수량·평단) | CAUGHT | TestDayInputGuards, TestCheckRecordsShapes |
| mx27 | account.go | 주문 종류별 필드 검사 제거 | CAUGHT | TestCheckRecordsShapes |
| mx28a | account_day.go | 배당 중복 허용 | CAUGHT | TestDayInputGuards |
| mx28b | account_day.go | 후보 중복 허용(진입·신호 단계) | CAUGHT | TestDayInputGuards |
| mx29 | account.go | 목표가 절반 익절 반복 | CAUGHT | TestExitOverBarsLaneA |
| mx30 | lanea.go | A 재진입 대기 제거 | CAUGHT | TestReentryWait |
| mx31 | laneb.go | B 재진입 14일 제거 | CAUGHT | TestReentryWait |
| mx32 | account_day.go | position_closed 검사 제거 | CAUGHT | TestPendingAddAfterStopIsDropped |
| mx33 | account.go | 같은 종목 두 줄 허용 | CAUGHT | TestCheckRecordsShapes |
| mx34 | account_day.go | 국면 악화 `>` → `>=`(같은 국면도 악화) — Manager 생존 변이 | CAUGHT | TestWorsenedComparesWithPreviousRegime |
| mx35 | account_day.go | 물타기 현금 바닥 실패 시 하지 않음 대신 수량을 줄여 삼 | CAUGHT | TestPlaceBuyHoldReasons/averaging_cash_floor |
| mx36 | account_day.go | equity_unavailable 가드 제거 | CAUGHT(panic) | TestPlaceBuyHoldReasons/equity_unavailable |
| mx37 | account_day.go | qty_zero 가드 제거 | CAUGHT(panic) | TestPlaceBuyHoldReasons/qty_zero |
| mx38 | account_day.go | 진입일 exit_unavailable 기록 안 함 | CAUGHT | TestPlaceBuyHoldReasons/entry_day_exit_unavailable |
| mx39 | account_day.go | 보유·대기 주문 종목 일봉 결함도 건너뜀 | CAUGHT | TestDailyDefectScope, TestDayInputGuards |
| mx40 | account_day.go | 비보유 종목 일봉 결함을 하드 오류로 | CAUGHT | TestDailyDefectScope |

## 처음 판에서 살아남은 것과 조치

- mx30·31 은 첫 시도에서 INVALID(치환 뒤 `st` 미사용으로 빌드 실패) → `_ = st;` 를 넣어 다시 돌려 CAUGHT.

- mx13 은 첫 판에서 SURVIVED: 레그·물타기 체결 seam 이 빈 분봉만 돌려줘 「추가분 재판정」이 보이지 않았음.
  → `TestEntryDayExitsOnlyForNewPositions` 추가(체결 뒤 폭락 분봉: 신규 레그 1 은 손절, 레그 2·물타기 추가는 매수만) → CAUGHT.
- mx06 은 CAUGHT 였지만 `TestExitPhaseDayTwo` 가 안 잡은 것을 보고 원인 확인: 시험이 비공개 필드 구조체(`sold`)를
  `json.Marshal` 로 비교해 `{}` 끼리 비교(길이만 봄)하고 있었음. `eqSold` 비교로 바꾼 뒤 같은 시험 셋(진입일·둘째 날·B 대조)이
  실제 값으로 통과하고 mx06·mx10 을 잡음.

## TDD 순서 고지

계좌·레인·하루 전진 모듈(account*·lanea·laneb·fill·dividend·account_day)은 시험보다 구현을 먼저 썼음(달력·국면 수정만 RED → GREEN 순서,
`../tdd/3.4-red-calendar-regime.txt`). 그 모듈들의 「시험이 규칙 없이는 실패한다」 증거는 이 변이 표로 대신함(규칙별 실패 출력은 원 출력 파일).

## 후속 수리 TDD 순서(2026-12-07, Manager 지시 「시험 먼저」)

RED `../tdd/3.4-red-lot1a-review3.txt` → GREEN `../tdd/3.4-green-lot1a-review3.txt`. 일봉 결함 범위(TestDailyDefectScope)만 RED 가 실제로 실패했고,
국면 비교·미시험 분기 넷의 시험은 이미 있는 코드의 공백을 메우는 시험이라 구현 전에도 통과함 — 그 증거는 mx34~38 임.

## 재작업(사람 결정 2026-12-07 셋째 — 체결 단계 한 타임라인 · 국면 축소 목표 · 데이터 결손 · 시장별 종가 출처)

하네스 `lot1a-fillphase-mutate.py`(옛 LIST 를 그대로 읽고 옮겨진 원문만 다시 심음 + mxF01~F17), 출력 `lot1a-fillphase-mutations-output.txt`.
무변이 대조군 전·후 GREEN, 변이마다 원본 sha256 복원 확인. 결과: **CAUGHT 65 · INVALID 0 · SURVIVED 0 · RETIRED 1**
(첫 판 57 + gstack 리뷰 1회차 Testing 전문가가 찾은 생존 변이 8개(mxF18~F25)를 시험 6개 추가·1개 보강 뒤 다시 잼).

- 다시 심음(뜻 같음, 원문만 이동): mx06·07·08(stopAt/takeProfitAt 로 분리), mx09·32·38(fillDay), mx17(StageFills), mx29, mx34(lastJudged).
- mx40 첫 판 INVALID(newDayCtx 반환값이 둘로 줄어 옛 치환이 빌드 실패) → 두 값 반환으로 다시 심어 CAUGHT.
- mx13 은퇴: 「기존 보유분 추가는 진입일 청산을 재판정하지 않음」은 한 타임라인에서 개념이 없어짐(추가분도 다음 봉부터 새 평단으로 잼).
  그 자리는 mxF05(매수 봉 즉시 판정)와 `TestBuyJudgedFromNextBar`(옛 `TestEntryDayExitsOnlyForNewPositions` 를 새 계약으로 다시 씀)가 잼.
- 약한 곳(잡히긴 함): mxF14(체결 단계가 D 일봉으로 평가)는 `TestDailyDefectScope` 만 잡고 `TestFillPhaseIgnoresDayBar` 는 못 잡음 —
  그 시험의 장면에서 D 종가가 상한을 바꾸지 않음. mxF17(물타기 뒤 손절 건너뜀)은 `TestBuyJudgedFromNextBar` 만 잡음.
- 리뷰 1회차 생존 변이 → 시험: mxF18·F20(판정 불가일 하루 끝 Regime 이 방어) → `TestWorsenedComparedWithLastJudged` 에 Regime 단언 추가,
  mxF19(체결 상한을 LastJudged 로) → `TestUnjudgedNextDayAddsUseDefenseCap`, mxF21(정상 D 봉 종가로 평가) → `TestFillMarksUseDayBeforeEvenWithValidDayBar`,
  mxF22 → `TestSameLabelBuysInSymbolOrder`, mxF23 → `TestNewEntryClearsOldStopRecord`, mxF24 → `TestSameLabelStopsInSymbolOrder`, mxF25 → `TestRegimeReduceEventUSCap`.
- 후속 수리(일봉 없음 = 하드 오류): mxM1(체결 가드 삭제) · mxM2(신호 가드 삭제) · mxM3(체결 가드가 보유만) · mxM4(신호 가드를 후보까지) → 4/4 CAUGHT.
  합계 CAUGHT 69 · RETIRED 1. 신호 단계 「보유만」 변이는 동등(체결 단계 뒤 주문 = 보유 종목의 이월 매도뿐)이라 넣지 않음.
- 후속 B(사용자 넷째 답 5번 — 분봉 결함 · 지연 손절, 2026-12-07) + Manager 사본 변이 f5~f8 시험 보강: mxB1~B8 · mxB5b · mxM5~M8 추가, **합계 CAUGHT 82 · RETIRED 1 · SURVIVED 0 · INVALID 0 · NOT APPLIED 0**.
  첫 실행: mxF01~F03 NOT APPLIED(① 칸 주석에 결함 봉 문장이 붙어 자르는 표지 `SLOT1` 이 안 맞음 → 표지를 접두사로 고쳐 CAUGHT),
  mxB5b SURVIVED(지정가 기준 봉 결함 장면 없음 → `TestBadBarBlocksBuys` 셋째 장면 추가 뒤 CAUGHT). mxB1 · mxB8 의 첫 실패가 `TestDayInputGuards` 인 것은
  그 시험이 결함 봉 이벤트(`minute_invalid` 1줄)를 단언하기 때문 — 지연 손절 시험들도 같이 실패함(로그).
- Manager 사본 변이(`0f1da9a21`) SURVIVED 5(g5 · g10 · g12 · g14 · g17)를 시험 5개로 닫고 mxG5 · G10 · G12 · G14 · G17 로 다시 잼 → 5/5 CAUGHT,
  **합계 CAUGHT 87 · RETIRED 1 · SURVIVED 0 · INVALID 0 · NOT APPLIED 0**. 생산 코드 변경 0(`official.go:291` 주석만).
