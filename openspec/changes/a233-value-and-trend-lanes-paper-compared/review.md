# Review — a233

## 1. Manager freeze 리뷰 r1 (2026-12-07, light)

- 입력: 사람 답 2026-12-07 세 차례(D10 1~5 승인 · 6b 승인 · 리뷰 지적 A·B·C, 그리고 「6-b, 진입 확정, 배당 a(조건부)」 + 추가 요청 A·B).
- 근거 측정(전부 읽기 전용, `--config-dir ~/.config/tossctl-a184`, 세 토큰 파일 mtime 전후 동일):
  - `analysis/measurements/minute-coverage-2026-12-07.txt` — 분봉 해상도 · ONEQ 결측(하루 277~303/390).
  - `analysis/measurements/oneq-volume-reconcile-2026-12-07.txt` — 호출 38. 대조군 AAPL 부터 1% 안 0일 → 빈 분 성격 판정 불가.
    사람은 이를 알고 6b 를 확정했다.
  - `analysis/measurements/daily-depth-2026-12-07.txt` — 호출 12. ONEQ ≥ 2022-02-24, KOSPI ≥ 2022-01-07(1,200봉씩, 끝 미측정).
  - `analysis/receipts/official-api-coverage-2026-12-07.txt` — 공식 API 배당 경로·필드·문자열 0.

| 발견 | 처분 |
|---|---|
| **R1** design D3 의 ONEQ 갭 문장이 (a)(빈 봉 하나라도 있으면 미적용) 그대로 — 6b 확정과 모순 | 수정 — (b) 문장으로 |
| **R2** proposal 「다음 거래일 저가가 지정가 이하면 체결」이 지적 A(09:35 뒤 분봉) 반영 뒤에도 남음 | 수정 |
| **R3** 1분봉 예산 「후보 수 × 2」 는 US 에서 틀림 — 최신부터 읽으면 시간외 때문에 하루 약 7쪽(AAPL 1,146~1,370봉) | 수정 — `before` = 정규장 마감 다음 분을 필수로, 그러면 2쪽 |
| **R4** 레인 B 지정가의 09:35 봉이 빈 경우 미정 | 수정 — 그 단계 건너뜀 |
| **R5** D 일 디렉터리에 무엇이 들어가는지(체결 vs 신호) 모호 | 수정 — D 일 체결 + D 일 마감 신호 |
| **R6** 일봉에 시간외 체결이 섞이는지 미측정 + US 실행 07:00 KST 는 애프터마켓 중 → D 일 일봉이 아직 안 닫혔을 수 있음 | 기록 — tasks 5.2 첫 실호출에서 일봉 OHLC 대 정규장 분봉 OHLC 대조, 섞이면 US 실행 시각 변경을 사람에게 물음 |
| **R7** 「ONEQ 일봉 400개」는 하네스 2쪽 상한이었음(API 한도 아님) — 앞선 보고의 표현 오류 | 수정 — 재측정 결과로 D7 갱신, 250봉 백필이면 첫 실행부터 200일선 |
| **R8** proposal 「US 는 나스닥 종합 기준」 이 결정 9(ONEQ)와 어긋남 | 수정 |
| **R9** 배당 출처 미실측 — OpenDART 구조화 API 는 지난 기간 값, 앞으로의 배당락일은 거래소 공시 쪽이고 EDGAR 도 배당락일 구조화 값이 없을 수 있음 | 기록 — tasks 5.2 에서 확인, 못 얻으면 `배당 미반영` + 「B 에 불리한 편향」(사람 조건 2) |
| **R10** D10-9(KR 실행 16:30 → 17:00 제안) 미결 | 기록 — runbook(tasks 5.1) 전까지만 정하면 됨, 구현 무영향 |

## 2. Manager freeze 리뷰 r2 (2026-12-07)

- r1 수정 커밋 `68b6b0991` 에서 `rg '검증 대기|사람 확인 필요|결정 대기|미정'` → D10-9 한 줄만 남음. `openspec validate --strict` 통과.
- 리뷰 요청 A(정규장 밖 봉 필터)·B(일봉 시작일·200일선 첫 계산일)의 고정 위치:
  - A: spec 요구사항 「정규장 밖 봉은 가격 계산에 쓰이지 않는다」 + 시나리오 「시간외 봉에 극단 가격」, design D4, tasks 3.6.1.
  - B: spec 리포트 요구사항 문장, design D7(199개 fixture → `ma200_unavailable`), tasks 3.6.2.
  - 둘 다 **시험 코드는 아직 없다** — 구현 단계 RED 로 먼저 쓰고, 적대 리뷰·Manager 검증에서 변이로 실패시켜 확인한다.
- 판정: **freeze**. base-commit `68b6b0991`. 열린 항목은 R6·R9(첫 실호출에서 측정)과 R10(runbook 전 사람 결정).

## 3. Manager freeze 리뷰 r3 — 범위 추가 (2026-12-07)

- 사람 결정(2026-12-07, 일정 단축): 판정 일정 4주 예비 · 8주 1차 판정(고정 문구, 계좌별 청산 10건 미만이면 판정 보류 + 2주 연장 반복) · 12주 없음.
  병렬 백테스트(24개월 일봉, 가격 · 추세 규칙만, 행동 특성 4개, 실시간과 분리, 생존편향 명시). KR 실행 17:00 확정(R10 닫힘).
  07:00/10:30 KST 일봉 비교를 tasks 5.2 에, 배당 달력 조회를 runbook 뒤(5.1)로. A · B 시험 먼저(tasks 3.0).
- Manager 해석(사람에게 보고함):
  - 「레인별 청산 10건」은 세 계좌(`A` · `B` · `B-noavg`) 각각에 적용. 청산 = 포지션이 0주가 된 매도.
  - 「2주 연장」은 가드를 통과할 때까지 2주마다 반복.
  - 백테스트의 **갭 조건은 일봉으로 재현할 수 없어 `미적용`** — 사람 범위에는 있었지만 진입 시각 가격이 일봉에 없다. 표에 적음.
  - 백테스트에서 업종 묶음(공시 출처)과 배당도 뺌. 하루 2건 우선순위는 현재 시가총액 대신 D 일 거래대금(룩어헤드 방지).
  - 백테스트 출력은 행동 특성 4개와 분모만 — 누적 수익률 순위는 내지 않음.
- 판정: freeze 유지. base-commit 을 `21b26226193029ab782a0cc76704b141857a99a8` 로 옮김(구현 착수 전이라 이전 base 에 기댄 산출물 없음).

## 4. Manager freeze 리뷰 r4 — 사람 정정 (2026-12-07)

- 연장 최대 2회(8 → 10 → 12주), 12주 미달이면 「판정 불가(청산 거래 부족)」 + 계좌별 청산 수, 순위 없음. spec 에 시나리오 추가.
- 백테스트 표: 날짜 범위, 상한 때문에 한 번도 보유하지 못한 종목 수(상한별). 갭은 `미적용` 이라 실시간과 비교하지 않음.
- 받기 계획(tasks 7.1) 승인 요청 전 3조건: 한도 헤더 실측(≤5 호출, 스펙상 `X-RateLimit-Limit` 은 초당 버킷)과 간격, 재개 체크포인트,
  빠진 범위 기록. spec 에 「받기가 중간에 죽음」 시나리오 추가.
- strict 경고(요구사항 500자 초과)로 리포트 요구사항을 「한계」·「판정」 둘로 나눔 — `ee8f6f8e4` 는 파이프된 validate 로 커밋돼
  경고를 못 봤고 `6ca6837f9` 에서 고침. 이후 validate 는 파이프 없이 rc 로 판정.
- 구현 배정: 사용자 지시(2026-12-07) 「구현은 다른 세션에서」 — Manager 가 띄운 로트 1 구현자는 파일 읽기 단계에서 중지(코드·커밋 0, 작업 트리 깨끗).
- 판정: freeze 유지. base-commit `6a58cdd29a8195a1936b0da5419d13a67d05fe17`.

## 5. 로트 0 (tasks 3.0) — gstack 리뷰 처분과 Manager 독립 검증 (2026-12-07)

- 구현: Opus 5.5. RED 커밋 `d85015499`(스텁 `errNotImplemented` 10곳) → GREEN → 변이 34개(CAUGHT 34, `analysis/mutation/3.0-mutations.md`).
- gstack `review` 1회차(2회차·Codex 외부 리뷰·탐색 QA 는 돌리지 않음).

| 출처 | 지적 | 처분 |
|---|---|---|
| 시험 T1~T6 | `LimitFill` 진입 전 봉·09:35 저가, `SessionOpen` 룩어헤드, `plainDecimal` 형식, 손절·익절 등호, 거래량 형식·빈 일봉, 잘못된 asOf | 수리 — 시험 추가 + 변이 m5a~h 로 잡힘 확인 |
| 적대 #3 | 형식이 틀린 세션 날짜가 「보류」로 위장 | 수리 — 회귀 RED(`analysis/tdd/3.0-review-red-day-validation.txt`) → `checkDay` |
| 적대 #7·#8 | 진입 전 봉 지정가 체결, `SetString` 이 정규식보다 먼저 | 수리 |
| 유지보수 | `Bar` 주석의 「같음」 표현 | 수리 |
| 적대 #1 | KR 종가 동시호가 체결이 15:31 이름표 봉에 실리는데 (09:00, 15:30] 이 이를 뺌 | **사람 결정 대기** — 측정 `analysis/measurements/kr-daily-vs-minute-2026-12-07.txt` 가 4/4 건에서 확인 |
| 적대 #2 | 조기 폐장·지연 개장 달력 없음(US 2026-12-24 13:00 ET 폐장일의 장후 봉이 정규장으로 셈) | 수용 — 로트 1 에서 정규장 창을 공식 달력(`TypedMarketCalendar`) 입력으로 받는다. spec 「정규장 밖 봉은 가격 계산에 쓰이지 않는다」의 범위 안 |
| 적대 #4 | 잘린 분봉과 무거래를 구분 못 함 | 수용 — 로트 1 어댑터(3.10)가 정규장 개장 분까지 닿았음을 증명하고, 못 닿으면 `확인 불가` |
| 적대 #5 | `RegimeAt` 이 낡은 마지막 봉을 표시 없이 씀 | 수용 — 로트 1 에서 마지막 봉 날짜를 결과에 싣고 asOf 와 다르면 판정 불가 |
| 적대 #6 | KOSPI 지수 1분봉의 거래량·이름표 형태 미측정(0거래량이면 KR 갭이 항상 판정 불가) | **사람 승인 대기** — 실호출 1~2회 필요 |
| 적대 #9 | 변이 하네스가 worktree 원본을 직접 바꿈 | 기록 — sha 복원 34/34 확인됨. Manager 재현은 사본에서 함 |
| 적대 #10 | 체결 0건이면 α·β 가 nil | 기록 — `gap_proxy_first_trade_late` 로 판정 불가는 남음 |

- 구현자가 드러낸 설계 모순: design D1 은 `internal/official` 을 읽기로 쓰라 하면서 금지 목록에 `internal/orderintent`·`internal/trading` 을 넣었다.
  `go list -deps ./internal/official` 에 그 둘이 있다(`internal/official/orders_write.go:10-11`). 둘은 동시에 참일 수 없다 — **사람 결정 대기**.
  로트 0 은 `internal/official` 을 import 하지 않고 자체 `Bar` 타입을 썼다(도구의 저장소 내부 의존 0).
- 구현자가 정한 모호함 중 사람 확인이 필요한 것: 국면 규칙에 없는 조합(20일선 아래·200일선 위)을 `defense` + `regime_rule_undefined` 로 둠 — v4 에 정의가 없다.

Manager 독립 검증(2026-12-07, worktree `d85015499` + 미커밋 GREEN):

- RED: `git archive d85015499` 로 뽑은 사본에서 `go test` → `--- FAIL` 10건(구현자 목록과 같음), `ok` 0.
- GREEN: `go build` rc 0 · `go vet` rc 0 · `gofmt -l` 0줄 · `go test -count=1 ./tools/a233-lane-paper-compare/...` ok.
- 변이(구현자 하네스와 별개, 사본 `tools/a233-mgr-mut-<pid>`, 무변이 대조군 전·후 ok, 끝난 뒤 사본 = 원본·삭제): 6/6 잡힘.

| 변이 | 실패한 시험 |
|---|---|
| 정규장 판정을 `return true` 로 | `TestExtendedHoursBarsDoNotChangePrices`·`TestRegularSessionBoundaryTable`·`TestRegularBarsOnMeasuredKREdges` |
| KR 마감 15:30 → 15:31 | 같은 셋 |
| `n < 200` → `n < 199` | `TestRegime199Versus200Bars`(단언이 아니라 slice 범위 panic 으로 실패) |
| 0거래량 봉을 체결로 | `TestZeroVolumeBarsAreEmpty` |
| 진입 봉 자체로 진입일 청산 | `TestEntryDayExitPrimitive` |
| US 를 EST 고정(서머타임 무시) | `TestExtendedHoursBarsDoNotChangePrices`·`TestDailyHistoryRecordsOldestAndFirstMA200Date`·`TestDailyDateUsesMarketTimezone` |

- 생산 diff: `git diff --stat 162ddec8b -- internal cmd go.mod go.sum` 0, 도구의 `go list -deps` 에 저장소 내부 패키지는 자기 자신뿐.
- 미실행: 전체 시험·`make gate`·`make lint`(비례 원칙 — 새 도구 디렉터리만). 3.6.1 의 「계좌 기록」 바이트 동일과 3.6.2 의 `inputs.json`·리포트 기록은 계좌·상태 디렉터리가 생기는 로트 1 몫이라 tasks 3.6.1·3.6.2 는 열어 둔다.
- 판정: tasks 3.0 완료.

## 6. 사람 결정 반영(2026-12-07) — 5절의 「대기」 항목 처분

5절 표의 「사람 결정 대기」·「사람 승인 대기」 넷과 구현자가 드러낸 설계 모순은 아래로 닫혔다. 문서 수정: `design.md` D1·D2·D3·D4·D7·D8·D9·D10·D11,
`proposal.md` 실행 시각·국면·결정 표 13~18, `specs/lane-paper-comparison/spec.md`(요구사항 3 추가·3 수정), `tasks.md` 3.4·3.6.1·3.6.2·3.9·3.10·3.11·5.1.
`openspec validate a233-value-and-trend-lanes-paper-compared --strict` rc 0.

| 5절 항목 | 사람 결정 | 반영 자리 |
|---|---|---|
| 적대 #1 (15:31 봉) | **3a** — 15:31 봉은 정규장, 15:32 이후 제외. 로트 0 경계 표 한 줄 수정 승인 | D4, spec 「국내 종가 동시호가 봉」, 로트 1a 가 로트 0 시험·코드 수정 |
| 적대 #2 (조기 폐장 달력) | 승인 — 공식 달력에서 정규장 창 | D3, tasks 3.10 |
| 적대 #4 (잘린 분봉) | 승인 — 개장 분 도달 증명, 실패한 날 `판정 불가`, 직전 값 채움 0 | D3·D4, spec 「보유 종목의 분봉을 받지 못함」 |
| 적대 #5 (낡은 봉) | 승인 — 마지막 봉 날짜 기록, 2거래일 이상 낡으면 `판정 불가` | D7, spec 「마지막 봉이 낡음」 |
| 적대 #6 (KOSPI 지수 분봉) | **6a** — 지금 측정(호출 1~2). 0·빈 값이면 대체 근거를 새로 물음 | `analysis/measurements/kospi-1m-shape-2026-12-07.txt`(측정 중) |
| D1 모순 | **4a** — `internal/orderintent`·`internal/trading` 만 금지 목록에서 빼고 세 겹 단언 | D1, spec 시나리오 둘 추가, tasks 3.11 |
| 미정의 국면 조합 | **5b** — 중립 70%, 사유 문구 고정, 30% 초과 시 리포트 경고 | D7·D9, spec 「국면 판정은 근거 봉과 미정의 조합을 드러낸다」 |
| Manager 변이의 199 경계 | slice panic 이 아니라 단언으로 실패하게 | tasks 3.6.2, 로트 1a |

같은 답에서 온 새 규칙(5절에 없던 것):

- **1a** 손절·익절은 모든 보유일에 정규장 분봉 순서로(고가·저가 선후), 손절 체결가 min(손절가, 그 분봉 시가), 체결 없는 분에 체결 0.
  근거 측정 `analysis/measurements/kr-daily-vs-minute-2026-12-07.txt` — KR 일봉은 NXT 포함.
- **2a** KR 회차 둘(15:45 청산 전용, 20:30 진입·국면·후보), 진입 체결은 다음 거래일 09:35 분봉.
- 일봉 시가·종가 출처 확정 측정(5종목 × 10거래일, 약 90 호출, 봉 원문 저장·캐시 재측정) — 확정 전 「종가 출처 미확정」.
- a169 점수 표시용 전환 — `tools/a140-breakout-signal-shadow/` 의 일이라 이 change 밖(별도 change 로 정의).

Manager 가 문서를 고치다 찾은 것(사람 확인 대기 — design D10 대기 13):

- design D1 의 「a182 게이트 사본 + 원본 대조」는 문서에서만 성립했다. 실측: 원본 `tools/a182-kr-crash-day-rule-replay/gate.go` 는 브랜치
  `feat/a182-kr-crash-day-rule-replay`(`e0890b870`)·`feat/a184-kr-jev-warning-live-lane`(`2a12b2449`)에만 있고
  `git merge-base --is-ancestor feat/a182-kr-crash-day-rule-replay HEAD` rc 1 — 이 change 의 트리에는 대조할 원본이 없다.
  그 함수 `marketHoursBlocked` 의 KR 창은 평일 KST 08:30~16:00 이라 사람이 정한 15:45 청산 회차를 막는다.
- 기본 처분: 같은 모양의 함수를 도구에 두되 KR 끝 15:40, 원본 대조 대신 경계 표 시험. 대안: a182 창 그대로 + 청산 회차 16:05(a184 16:30 의 25분 앞).
- 원인: OpenSpec 을 쓰기 전에 「사본」이 가리키는 파일이 현재 트리에 있는지 확인하지 않았다(기억 `tossos-manager-design-from-docs` 의 재발).

Manager 가 정한 것(사람 지시가 아닌 설계 선택 — 틀리면 고친다):

- KR 날짜 디렉터리의 단계별 하위 디렉터리 `exit/`·`entry/`(D8).
- 달력을 못 받은 날은 그 시장 `판정 불가`(기본 창으로 대신하지 않음, D3). 거부되는 정상 입력: 달력 API 가 실패한 거래일 전체.
- 진입 수량 = 신호 시점 예산 ÷ 체결가, 체결 시점에 현금 20%·상한 재확인(D4).

## 7. 측정 두 건(6a · 일봉 출처) — Manager 독립 검증(2026-12-07 05:50 KST)

- 측정자: Opus 5.5(하네스 `analysis/harness/minute_coverage.go` 에 플래그 추가). 실호출 A 2 시도 · B 85 시도(상한 90), 401·429 0.
- Manager 재현(실호출 0): `--kr-daily-source --cache-only` rc 0, `attempts_this_run=0`, 표준 출력 sha256 앞 16자 `e3e2604b23d6fd16`(기록과 같음),
  세 토큰 파일 mtime 전후 `cmp` 동일.
- Manager 독립 집계(하네스를 거치지 않고 `bars/*.json.gz` 원문을 직접 읽음): 40건 중 일봉 시가 == 08:01 봉 시가(거래량 > 0) 40,
  일봉 종가 == 20:00 봉 종가 36(20:00 봉 없음 4 = 12-04), 일봉 시가 == 09:01 시가 0, 일봉 종가 == 15:31 종가 0, 예외 0.
  KOSPI 지수 12-04: 09:01~09:35 빠진 분 0·0거래량 0, 15:30 봉 종가 5241.55·거래량 17768000, 15:31 봉 없음, 0거래량 봉은 15:22~15:29.
- 지시와 다른 점: 5종목이 아니라 4종목(쪽 상한 200 → 5×10 은 105 시도). 12-04 의 20:00 창 4건 미측정.
- 안 잰 것: KOSPI **지수 일봉** 종가의 출처(국면이 쓰는 값), 051910, NXT 비대상 종목, 12-04 외의 지수 09:01~09:35.
- 알려진 한계: 공식 클라이언트는 한 호출 안에서 401 뒤 최대 2회 재시도한다 — 하네스의 상한은 호출 단위라 그만큼 넘을 수 있었다(실제 401 은 0).

## 8. 로트 2a (tasks 3.1 · 3.2 재무 필터 · 3.3 채점 2·3·4·6 + US 실적 구간 · 3.7 집계) — gstack 처분과 Manager 독립 검증

- 구현: Opus 5.5, worktree `a233-lot2`(브랜치 `feat/a233-lot2-disclosure`, base `0cb00e80f`). 새 파일만: `valuation` · `finfilter` · `score` · `earnings` · `form4`
  (+ 각 `_test.go`), 로트 0 파일 · `internal/` · `cmd/` · `go.mod` diff 0. RED/GREEN 원문 `analysis/tdd/3.{1,2,3,7}-*-lot2a-*.txt`,
  구현자 변이 35/35 CAUGHT(`analysis/mutation/lot2a-sanity.md`).
- gstack `review` 2회차(1회차 전문가 3 + 적대 + 레드팀, 2회차 적대만 — Codex 외부 리뷰·security·performance·탐색 QA 는 안 돌림).
  수리 5건(영값 실적 레코드 fail-open, 순이익 결측이 BPS ≤ 0 제외를 가림, 빈 업종 코드, 뒤집힌 구간, 부채 결측이 자본 ≤ 0 제외를 가림) + 시험 보강 6.
  2회차 뒤 수리 2건은 3회차 리뷰를 받지 않았다(상한 2) — 회귀 시험과 변이 M34·M35 로만 확인.
- 완료 범위: tasks **3.1 만 완료**. 3.2 는 차트 조건, 3.3 은 진입 조건·목표가·항목 7, 3.7 은 「플래그 켬/끔 결정 바이트 동일」이 남아 열어 둔다.

Manager 독립 검증(2026-12-07 06:0x KST, worktree `a233-lot2` 미커밋 트리):

- `go build -o /dev/null` rc 0 · `go vet` rc 0 · `gofmt -l` 0줄 · `rtk proxy go test -count=1 -v ./tools/a233-lane-paper-compare/...` rc 0 —
  최상위 PASS 49 · 하위 PASS 83 · FAIL 0(구현자 보고 132 와 같음).
- 변이(구현자 하네스와 별개, 사본 `tools/a233-mgr-mut2-<pid>`, 무변이 대조군 전·후 rc 0, 원본 sha 불변·사본 삭제): **12/12 잡힘**, 전부 단언 문구로 실패(panic 0).

| 변이 | 실패한 시험(첫 문구) |
|---|---|
| TTM 4분기 → 3분기 | `TestFinBasePasses` 외 — `ROE = 3/20, want 1/5` |
| 분기 이월 때 연도 안 내림 | `TestValSignedCumulative` 외 — HOLD `input_missing` |
| 정밀식 BPS 계수 0.45 → 0.5 | `TestValFairValueGoldenAndFloor` — `fair value = 9810, want 9360` |
| 상승여력 30% 경계 `>=` → `>` | `TestValDecideBoundaries` |
| 부채비율 100% 경계 `<=` → `<` | `TestScoreLeverageTable` |
| 배당수익률 2% 경계 `>=` → `>` | `TestScoreYieldTable` |
| 영업이익 보합을 증가로 | `TestScoreGrowthTable` |
| 추정일 당일을 「뒤 거래일」에 셈 | `TestEarnWindowEdges` 외 |
| 구간 끝날 제외 | `TestEarnNotHeldReasonBoundaries` |
| 임원 **또는** 이사 → **그리고** | `TestForm4ClusterTable` |
| 다른 업종 비교 기업도 셈 | `TestFinHoldReasons` — `want hold industry_peers_below_5` |
| 자본잠식 `<` → `<=` | `TestFinBoundaryTable` |

- 구현 중 사고(구현자 보고): `go build ./tools/a233-lane-paper-compare/...` 가 worktree 루트에 실행 파일을 만든다 — 지웠고 이후 `-o /dev/null`.
  같은 이름의 untracked 파일이 `a233` worktree 루트에도 있다(로트 1a 쪽) — 커밋에서 빼고 지운다.
- 구현자가 보고만 하고 구현하지 않은 것 중 **사람 결정 필요**:
  1. 음수일 수 없는 대차 항목이 음수거나 유동부채 ≤ 0 이면 재무 필터가 조용히 통과한다(정규화기가 부호를 틀리거나 0 을 써 넣으면 통과).
     처분안: 음수는 오류, 유동부채 ≤ 0 은 보류. 거부되는 정상 입력: 유동 구분이 없는 은행·보험(보류가 됨).
  2. KSIC 개정판: 10차(C = 10~34, F = 41~42) 기준으로 짰고 OpenDART `induty_code` 가 어느 개정판인지는 미확인 — tasks 5.2 실측 항목에 넣는다.
- 통합 로트로 넘기는 것(정책 아님): 보고서·주식수·DPS 통화 일치, 판정일(as-of)과 접수일로 미래 보고서 차단, 비교 기업의 회계 기간·중복·극단값,
  `EarnNotHeldReason` 에 종목의 모든 분기 구간 넘기기, Form 4 CIK 정규화, 상태 문자열 대소문자(`HOLD`/`hold`)는 상수로만 비교.
- 미실행: 전체 시험·`make gate`·`make lint`(비례 원칙). 판정: 로트 2a 배정 범위 완료, tasks 3.1 체크.

## 9. 사람 결정(2026-12-07 둘째 답) — 6·8절의 대기 항목 처분

| 항목 | 사람 결정 | 반영 |
|---|---|---|
| 정규장 차단 창(6절) | 15:40 자체 함수 승인. 정의 한 곳, 정규장 정의(09:01~15:31)와 순서를 시험으로 묶을 것 | design D1·D10-20, tasks 3.11, 로트 3 에 전달 |
| a169 점수(6절) | 별도 change 만들지 않음. a169 의 보류된 design 재작성 입력 절에 「표시용·판정 미사용」「20일 거래량에 NXT 포함」 기록 | a169 change 문서(이 change 밖) |
| 추가 측정(7절) | 5회 승인, 결론이 안 나면 총 9회까지 | `analysis/measurements/kr-daily-source-followup-2026-12-07.txt`(측정 중) |
| 재무 필터 깨진 숫자(8절) | 음수는 오류. 유동부채 ≤ 0 은 금융·보험(K)이면 그 항목 「적용 불가」 통과, 아니면 보류. 리포트 목록 + 기여 분석 제외. K 판정은 5.2 실측에 | design D6·D9·D10-21, tasks 3.2·3.9·5.2, 로트 2a 후속 |
| 3.7·3.2·3.3 잔여 | 열어 둠. 3.7 은 통과 전에 반드시 닫음 | tasks 그대로 |

- 다른 Manager 세션(tossos-f5)이 `HANDOFF.md`(246196a24)로 넘긴 받기 속도 결정(한도 미상 모드·401 즉시 멈춤·`stopped_403`·하루 1,500)을
  design D11·tasks 3.13·7.1(d) 에 옮겼다. 그 세션은 strict validate pre-commit 을 별도 change a234 로 다룬다(문서만, 미구현).
- Manager 해석으로 넣은 것: K 업종의 유동부채 **결측**도 적용 불가·통과(사람은 ≤ 0 만 말했다). 사람 확인 대상.

## 10. 후속 측정(5 시도) — Manager 독립 검증(2026-12-07 06:2x KST)

- 측정자 Opus 5.5, 1단계 5 시도(전부 HTTP 200) · 2단계 0(1단계가 전부 가설과 맞아 불필요). 승인 상한 9.
- Manager 독립 대조(`bars/` 원문 직접 읽음): KOSPI 지수 일봉 12-04 종가 5241.55 == 15:30 봉 종가, 12-04 시가 5619.51 == 09:01 봉 시가,
  12-03 종가 5518.27 == 15:30 봉 종가. 종목 4건(005930 190900 · 000660 1268000 · 035420 162600 · 005380 271000) 일봉 종가 == 20:00 봉 종가,
  마지막 체결 봉은 4건 모두 20:00. 다섯 파일의 `attempts` 합 5.
- 재현(실호출 0): `--kr-followup --cache-only` rc 0 · `attempts_this_run=0` · 표준 출력 sha256 앞 12자 `c911210e5ba6`(기록과 같음), a184 토큰 mtime 04:23:00 그대로.
- 결론: 국면이 쓰는 KOSPI 지수 일봉은 정규장 값(표본 2일), KR 종목 일봉은 NXT 08:01 시가 ~ 20:00 종가(40/40). 표지 문구 변경은 사람 확정 뒤.

## 11. 로트 3 (tasks 3.10 공식 어댑터 · 3.11 안전 시험) — Manager 독립 검증 1차(2026-12-07)

- 구현자 Opus 5.5, worktree `a233-lot3`(브랜치 `feat/a233-lot3-official`), RED 커밋 `4e78fdbb5`, GREEN 미커밋. gstack `review` 2회차.
  구현자 자체 변이 31/31. gstack 이 잡은 CRITICAL: KR 달력의 정규장 창을 `Today.RegularMarket` 에서 읽고 있었다 —
  KR 은 `Today.Integrated.RegularMarket` 에 있다(수리됨, `TestOfficialCalendar`).
- Manager 재실행(로트 worktree, 실호출 0): `go build -o /dev/null` · `go vet` · `gofmt -l` rc 0 / 출력 없음.
  `rtk proxy go test -count=1 -v ./tools/a233-lane-paper-compare/...` rc 0 — 최상위 36 · 하위 50 PASS, FAIL 0.
  RED 재현: `git archive 4e78fdbb5` 사본에서 FAIL 13, panic 0.
  `git diff --stat main -- internal cmd go.mod go.sum` 빈 출력, 로트 0 파일 diff 0.
- 폐포(도구 + 13): settingmeta · exitpolicy · version · config · app/paths · domain · clock · accountbudget · orderintent · redact ·
  orderlineage · trading · official. 금지 패키지 0.
- Manager 변이(패키지 사본, 무변이 대조군 앞뒤 GREEN, 원본 sha 불변, 사본 삭제) — 13 중 **12 잡힘 · 1 생존**:

| 변이 | 잡은 시험 |
|---|---|
| 호출 상한 `>=` → `>` | `TestOfficialCallCapIsExact` |
| 개장 분 도달 증명을 strict(`Before`)로 | `TestOfficialMinuteZeroVolumeOpenBarCountsAsReached` |
| 다음 쪽 before = 마지막 이름표(+1분 삭제) | `TestOfficialMinuteReachesOpenInTwoPages` |
| 분봉 쪽 상한 검사 삭제 | `TestOfficialMinuteUnreachedIsUndecidable` |
| 일봉 쪽 상한 검사 삭제 | `TestOfficialDailyBackfill` |
| 달력 날짜 불일치 검사 끔 | `TestOfficialCalendar` |
| 차단 창 시작 경계 | `TestMarketHoursBlockedBoundaryTable` |
| 일요일을 평일로 | `TestMarketHoursBlockedBoundaryTable` |
| `orderintent` 심볼 사용 | `TestOfficialOrderPackagesSymbolWhitelist` |
| `ModifyConditionalOrderRef` 메서드 값 | `TestOfficialNoOrderMethodNamedInSource` |
| 별칭 import 로 주문 메서드 | `TestOfficialNoOrderMethodNamedInSource` |
| `internal/journal` blank import | `TestOfficialClosureHasNoForbiddenPackages` |
| **정규장 창 끝 == 시작 허용**(`!End.After(Start)` → `End.Before(Start)`) | **생존 — 시험 없음** |

- Manager 가 찾은 것(구현자 보고에 없던 것): 개장 분 도달 증명이 「가장 이른 봉 ≤ 첫 이름표」뿐이라 **전날 봉만 와도 ok** 가 된다.
- 후속 지시(같은 구현자, 시험 먼저): 생존 변이 시험(KR · US), 달력 창의 현지 날짜 검사, 도달 증명에 「정규장 창 안 봉 ≥ 1」(`no_session_bars`),
  일봉 `AsOf` 컷오프(미래 봉 차단) + 가장 새 봉 날짜 반환, 엔진 기본 설정 디렉터리 거부(토큰 전쟁), 호출 상한을 HTTP 시도 단위로,
  취소된 ctx 는 결과가 아니라 오류. 구현하지 않고 기록만: 휴장일 분류 · KR `integrated` 모양 실측(5.2), 원문 쪽 OHLCV 형식 검증(아래 층이 거절),
  형 정리(통합 로트).
- **설계 구멍(사람 결정 필요)**: design D3 의 유니버스(KOSPI 시총 상위 200 · US 상위 500)는 종목 목록이 필요한데 `internal/official` 에
  `/api/v1/stocks/all` 을 읽는 메서드가 없다(`/api/v1/stocks` · `/stocks/{symbol}/warnings` 뿐, `c.get` 은 비공개).
  생산 diff 0 을 지키면 이 change 안에서 못 만든다.
- 판정: 1차 미완 — 후속 수리 뒤 재검증하고 GREEN 커밋.
- 미실행: 전체 시험 · `make gate` · `make lint`(비례 원칙), 실호출.
- **2차(같은 날)**: 구현자 수리 뒤 재실행 — 최상위 45(하위 포함 103) PASS, FAIL 0, SKIP 0, panic 0, 생산 diff 0. 실호출 0.
  새 사유 코드 `regular_market_off_date` · `no_session_bars` · `no_bars_as_of`. 호출 상한은 HTTP 시도 단위(한 논리 호출 안의 401 재시도로
  많아야 2 시도 초과 — 주석에 명시), 취소된 ctx 는 결과가 아니라 오류. 구현자 변이 누계 47/47.
  Manager 변이(사본, 대조군 앞뒤 rc 0 — `GOFLAGS=-trimpath` 를 쓰면 정적 시험이 사본 경로를 못 찾아 대조군이 깨져서 뺐다) 12 중
  10 잡힘 · 1 무효(빌드 실패: 일봉 날짜를 UTC 로) · **1 생존**:
  길이 0 창 허용(1차 생존 변이) → `TestOfficialCalendar` 가 잡음 / AsOf 당일 봉 버림 · LatestDate 를 가장 옛 봉으로 →
  `TestOfficialDailyAsOfCutoffIsByteIdentical` / 심링크 안 풀고 비교 → `TestOfficialOpenRefusesEngineDefaultConfigDir` /
  시도 상한 `>=` → `>` → `TestOfficialCallCapCountsHTTPAttempts` / KR 도 `today.regularMarket` → `TestOfficialCalendar` /
  토큰 캐시 없어도 열기 · 환경변수 키 읽기 · 빈 config-dir → `TestOfficialOpenRefuses` / 차단 창 KR 끝 15:50 →
  `TestMarketHoursKRLastLabelBlockEndExitRunOrder` / **달력 창 끝의 현지 날짜 검사 삭제 → 생존(시작 쪽만 시험됨)**.
- 3차 지시: 창 끝 날짜 시험, 일봉은 항상 한 쪽 가득 요청하고 가장 새 `Want` 개로 자름(AsOf 가 며칠 늦어도 한 쪽),
  인증 실패 걸쇠(사람 지시 「401 즉시 멈춤 · 토큰 재발급 반복 금지」 — 첫 인증 실패 뒤 모든 호출을 서버 요청 없이 `official_auth_stopped`).
  조건이 맞으면 로컬 커밋까지, 커밋된 트리는 통합 전에 Manager 가 다시 검증한다.
- 통합 로트로 넘기는 것: 일봉 요청의 시장 · 종목은 종목 목록 한 행에서 만든다(KR 봉을 US 로 넣으면 하루 look-ahead),
  **끝 쪽 도달 증명**(받은 분봉이 장 끝까지 왔는지 — KR 은 0 거래량 자리채움이 있는 지수 봉의 가장 새 이름표로 본다, US 는 5.2 에서 자리채움 여부 실측),
  백테스트의 먼 과거 AsOf 는 일봉 `before` 의미 실측(5.2) 뒤, 같은 날 일봉 둘은 아래 층(`regime.go`)이 거절.
- 하지 않는 것: 엔진 키 거부를 경로 밖(자격 복사 · 하드링크)까지 넓히기 — 엔진 자격 파일을 읽어야 한다. runbook(5.1)에 「전용 키 디렉터리」로 적는다.
- **3차(같은 날)**: 로컬 커밋 `e511ec36d` 의 트리를 재실행 — 최상위 51(하위 포함 114) PASS, FAIL 0, panic 0, 생산 diff 0. 구현자 변이 누계 57/57.
  새 사유 `official_auth_stopped`, 새 메서드 `AuthStopped()`. 분류는 `officialErrorOutcome` 한 곳, 걸쇠는 그 사유 코드만 본다.
  Manager 변이(사본, 대조군 앞뒤 rc 0) 6 중 4 잡힘 · 1 무효 · 1 생존: 창 끝 날짜 검사 삭제(2차 생존 변이) →
  `TestOfficialCalendarWindowEndingNextDayIsOffDate` / 걸쇠 안 걸기 → `TestOfficialAuthFailureLatches` / 자르기를 가장 옛 쪽으로 · 쪽 크기 1 →
  `TestOfficialDailyKeepsNewestWant` 외 / 무효: `ErrAuth` 분기를 닿지 않는 자리에 심음 — 닿는 자리(`ErrAuth` 분기 자체를 끔)로 다시 심어
  `TestOfficialAuthFailureLatches` 가 잡음 / **생존: `blocked()` 에서 걸쇠와 상한의 순서 뒤바꿈**(둘 다 걸렸을 때 사유) → 통합 보강 커밋에서 닫음.
- 판정: 로트 3 배정 범위 완료. tasks 3.10(OpenDART · EDGAR 파서)· 3.11(비밀 누출 · 키 파일 권한 · 연락처)은 로트 2b 몫이 남아 체크하지 않는다.
- 남은 위험: 걸쇠는 어댑터 인스턴스(프로세스) 하나에만 걸린다 — 다시 띄우면 토큰 교환을 다시 시도한다. 실행 단위 멈춤 · 기록은 통합 로트가 `AuthStopped()` 로.

## 12. 로트 2a 후속(음수 거절 · 금융업 적용 불가) — Manager 독립 검증 1차(2026-12-07)

- 구현자 Opus 5.5, worktree `a233-lot2`, `finfilter.go` · `finfilter_test.go` 만(미커밋). gstack `review` 1회차, 구현자 변이 16/16.
- Manager 재실행: `go build -o /dev/null` · `go vet` · `gofmt -l` rc 0 / 출력 없음. `rtk proxy go test -count=1 -v` rc 0 —
  최상위 51 · 하위 102 PASS, FAIL 0, panic 0. `git diff --stat main -- internal cmd go.mod go.sum` 빈 출력.
- Manager 변이(패키지 사본, 대조군 앞뒤 rc 0, 원본 sha · HEAD 불변, 사본 삭제) — 12 중 **10 잡힘 · 2 생존**:

| 변이 | 결과 |
|---|---|
| cap nil 가드 삭제 | 잡힘 — 단 panic(nil 역참조)으로만 |
| 적용 불가를 종합에서 보류로 | `TestFinQuickRatioByIndustry` |
| 자본금 / 부채총계 / 유동자산 음수 검사 빠짐(셋) | `TestFinRejectsNegativeBalanceItems` — `negative <필드> accepted` |
| K 유동부채 0 을 적용 불가에서 뺌 | `TestFinQuickRatioByIndustry` |
| 적용 불가 사유 비움 | `TestFinQuickRatioByIndustry` |
| 비교 기업 자본 결측을 음수 검사보다 먼저 | `TestFinRejectsNegativeBalanceItems` |
| 오류 문구에서 필드 이름 뺌 | `TestFinRejectsNegativeBalanceItems` |
| 비-K 유동부채 음수를 계산으로 | `TestFinBoundaryTable` · `TestFinQuickRatioByIndustry` |
| **`finNonNegative` `< 0` → `<= 0`** | **생존** — 비교 기업 부채총계 0 시험 없음 |
| **`readNonNeg` `>= 0` → `> 0`** | **생존** — 같은 부호 판정이 두 곳에 있어 서로를 가림 |

- 처분: 부호 판정을 `finNonNegative` 한 곳으로(판정이 둘이면 반증이 죽는다) + 비교 기업 0 시험. 구현자 보고 1번 채택 —
  K + 유동부채 결측인데 유동자산 · 재고자산이 있으면 결측 보류(design D6 에 반영). 형식이 깨진 비교 기업 부채 → 오류는 그대로.
  비교 기업 결함의 영향 범위(중분류 전체)는 통합 로트가 종목별 격리로 받는다(design D6).
- 판정: 1차 미완 — 수리 뒤 생존 변이 둘 재실행.
- **2차(같은 날)**: 구현자 수리 뒤 재실행 — 최상위 51 · 하위 104 PASS, FAIL 0, panic 0, 생산 diff 0. 부호 판정은 `finNonNegative` 한 곳.
  Manager 변이 재실행(사본, 대조군 앞뒤 rc 0): `< 0` → `<= 0` 잡힘(`TestFinBoundaryTable` · `TestFinRejectsNegativeBalanceItems`),
  「K 결측이면 늘 적용 불가」 · 「K 값 있는 0 이하를 보류로」 · 「적용 불가를 종합 보류로」 셋 모두 `TestFinQuickRatioByIndustry` 가 잡음.
  둘째 생존 변이(`>= 0` → `> 0`)는 그 판정이 코드에서 없어져 대상이 없다. 구현자 변이 21/21.
- 판정: 완료. 로컬 커밋 `a068f1549`(브랜치 `feat/a233-lot2-disclosure`, 12 파일, push 안 함). 재무 필터 규칙은 tasks 3.2 의 일부라 체크는 그대로 둔다.

## 13. 로트 1a (tasks 3.4 · 3.5 · 3.6 · 3.6.1 · 3.6.3 규칙 부분) — Manager 독립 검증 1차(2026-12-07)

- 구현자 Opus 5.5, worktree `a233`(미커밋). gstack `review` 2회차(두 회차 모두 수정이 있었고 상한 2회라 수렴 판정 없이 멈춤),
  구현자 변이 34/34. gstack 이 잡은 CRITICAL 셋(수리됨): US 소수 고가가 분수 문자열로 저장돼 US 실행이 멈춤 / 체결 입력의 달력이
  다른 날이면 봉이 전부 버려져 손절 판정이 조용히 빠짐 / 거래일 건너뛰기를 받아들임.
- **절차 이탈(구현자 고지)**: 계좌 · 레인 · 하루 전진 모듈은 구현을 시험보다 먼저 썼다. 모듈별 RED 원문이 없고 변이로 대신했다.
  달력 · 국면만 RED → GREEN 원문이 있다(`analysis/tdd/3.4-*-calendar-regime.txt`). 후속 수리는 시험 먼저로 지시했다.
- Manager 재실행: `go build -o /dev/null` · `go vet` · `gofmt -l` rc 0 / 출력 없음. `rtk proxy go test -count=1 -v` rc 0 —
  최상위 53 · 하위 6 PASS, FAIL 0, SKIP 0, panic 0. `git diff --stat main -- internal cmd go.mod go.sum` 빈 출력. 루트 실행 파일 없음.
- Manager 변이(패키지 사본, 대조군 앞뒤 rc 0, 원본 sha · HEAD 불변, 사본 삭제) — 18 중 **16 잡힘 · 2 생존**:

| 변이 | 잡은 시험 |
|---|---|
| A 목표가 경계 `>=` → `>` | `TestExitOverBarsLaneA` 외 |
| B 단계 수량을 항상 1/7 | `TestExitOverBarsLaneB` |
| 지수 갭 −3% 경계 / 종목 갭 −2% 경계 | `TestEntryGapRules` |
| 체결 봉 없는 날의 시가 매도를 소멸 | `TestExitPhaseDayTwo` — `orders = [], want 1` |
| 배당락일 아닌 날도 적립 | `TestDividendCashNoReinvest` |
| 5b 조합을 방어로 | `TestRegimeRules` |
| 199봉을 200봉처럼 통과 | `TestRegime199Versus200Bars` — 단언(panic 아님) |
| 정규장 끝 + 1분 포함 / 개장 이름표 포함 | `TestExtendedHoursLedgerIdentical` 외 5 |
| 0 거래량 분에도 체결 | `TestExitPhaseDayTwo` 외 2 |
| 체결 봉 자신도 청산 판정 | `TestMinuteFillsCalendarAndMissing` |
| 종목 40% 를 업종 묶음 없이 | `TestBuyRoomBoundaries` 외 |
| US 에 레인 B 후보 허용 | `TestDayPhaseOrder` |
| 낡음 판정에서 관측일 제외 | `TestRegimeStaleLastBar` |
| 거래일 목록에 없는 D 허용 | `TestDayInputGuards` |
| **국면이 같아도 악화로 셈(`>` → `>=`)** | **생존 — 시험 없음** |
| 전량 손절 뒤 `return` → `continue` | 생존 — 동등(다음 반복이 포지션 없음으로 끝남) |

- 후속 지시: 생존 변이 시험(국면 유지 · 개선일에 축소 매도 없음 · B 신규 허용), 구현자가 적은 미시험 분기 넷, 비보유 후보의 일봉 결함은
  그 종목만 판정 불가(보유 · 대기 주문 · 지수 · 달력 · 장부 결함은 하드 오류 유지), 죽은 둘째 구현 `EntryDayExit` 삭제, `slices.Contains`.
- **사람 결정 대기(코드 손대지 않음)**:
  1. 추가 매수(레그 · 물타기 · A 차수)가 청산 단계가 하루 분봉을 다 본 **뒤에** 체결된다 — 10:00 물타기로 평단이 내려갔어야 할 포지션이
     13:00 에 옛 손절가로 손절되고 물타기는 `position_closed` 로 버려진다(B 대 B-noavg 가 B 에 불리하게 편향). 또 09:35 체결의 상한 확인이
     그날 뒤에 일어난 매도 현금을 포함한다(미래 참조). 사람 결정 2a(두 회차 분리)에서 나온 구조.
  2. 데이터 결손으로 생긴 「판정 불가 → 방어」가 악화로 세어져 A 축소 매도 · B 신규 차단을 일으킨다.
  3. proposal 「국면 악화 시 총 노출 30% 이하」 대 design D7 「새 상한까지」(구현은 D7: 공격 90 · 중립 70 · 방어 50%).
- 통합 · 다음 로트로 넘기는 것: 한 `Ledger` 에 KR · US 가 함께 있음 ↔ D8 `days/<market>/<D>/`(3.8), 정지 종목에 배정된 축소 매도가 체결되지
  않아 상한 초과가 이어짐(Low), 차트 조건의 52주 이력 대 250봉 백필(3.13), 호가 단위 미모델.
- 그대로 두는 것: 익절은 갭 상승에서도 지정가 체결(spec 「지정가」 — 보수 방향), 손절가 · 익절가 올림.
- 판정: 1차 미완 — 후속 수리 뒤 재검증.
- **2차(같은 날)**: 구현자 후속 수리(시험 먼저 — RED `analysis/tdd/3.4-red-lot1a-review3.txt`) 뒤 재실행 — 최상위 55 · 하위 10 PASS,
  FAIL 0, SKIP 0, panic 0, 생산 diff 0, 루트 실행 파일 없음. 구현자 변이 41/41(그중 둘은 panic 으로 잡힘: equity · qty_zero 가드 삭제).
  Manager 변이 재실행(사본, 대조군 앞뒤 rc 0) 8/8: 1차 생존 변이(국면 같아도 악화) → `TestWorsenedComparesWithPreviousRegime`,
  대기 주문 종목 결함 안 봄 · 보유 종목 결함 안 봄 · 결함 이벤트 미기록 · 결함을 「일봉 없음」으로 → `TestDailyDefectScope`(+`TestDayInputGuards`),
  회귀 확인 셋(A 목표가 경계 · 0 거래량 분 체결 · 정규장 끝 + 1분) 그대로 잡힘.
- 바뀐 것: 비보유 · 무주문 종목의 일봉 결함은 그 종목만 `daily_invalid`(이벤트 `signal_unavailable`, 오류 문구는 detail), 보유 · 대기 주문 종목이면
  하드 오류. 둘째 구현 `EntryDayExit` 삭제(그 시험 8 경우는 전부 `exitOverBars` · `MinuteFills` 시험과 중복이라 옮긴 것 0), `slices.Contains`.
- 판정: 로트 1a 배정 범위 구현 완료 — 단 사람 결정 대기 셋(위 1 · 2 · 3)이 3.4 · 3.5 의 계산을 바꿀 수 있어 **tasks 3.4 · 3.5 · 3.6 · 3.6.3 은
  체크하지 않는다**(3.6.3 은 배당 달력 쓰기 · 리포트 문구가 남음). 3.6.1 · 3.6.2 만 체크.
- 미실행: 전체 시험 · `make gate` · `make lint`(비례 원칙), gstack 재리뷰(후속 수리분 — 간단한 수리).

## 14. 로트 통합(1a + 2a + 3) — Manager 독립 검증(2026-12-07)

- 통합자 Opus 5.5. 병합 `a7adefde9`(로트 2a — 충돌 0 · 맞춤 0), `724b287a3`(로트 3 — 텍스트 충돌 0, 컴파일 오류 2: 로트 1a 에서 `sessionOf` 가
  없어짐), 보강 `17bb8b7d9`. 맞춤은 로트 3 파일만: 시간대를 로트 1a 시장 표에서 읽음 / `officialDailyBars` 가 OHLCV 여섯 필드를 다 옮김
  (로트 1a 규칙이 시가 · 고가 · 저가 · 거래량을 읽는다 — 종가만 옮기면 빈 값이 들어갔을 것) / 순서 시험의 `close+1` 삭제(로트 1a 의 close 가 이미
  15:31 을 포함 — 그대로면 15:32 로 이중 가산).
- 보강: 「KR 마지막 정규장 이름표 < 차단 창 끝 15:40 < 청산 회차 15:45」 시험이 마지막 이름표를 `IsRegularLabel` 이 참을 내는 가장 늦은 분으로
  유도하고 15:31 참 · 15:32 거짓을 단언한다(사람 조건 — 차단 창과 15:31 봉 규칙을 한 시험으로). `TestOfficialAuthStopOutranksCallCap`.
  두 시험은 처음부터 통과해 RED 가 없고 통합자 변이 3/3 으로 입증(누계 60/60).
- Manager 재실행(통합 HEAD `17bb8b7d9` = origin 의 같은 브랜치): `go build -o /dev/null` · `go vet` · `gofmt -l` rc 0 / 출력 없음.
  `rtk proxy go test -count=1 -v` rc 0 — 최상위 130 · 하위 포함 295 PASS, FAIL 0, SKIP 0, panic 0.
  `git diff --stat main -- internal cmd go.mod go.sum` 빈 출력. `openspec validate … --strict` rc 0(파이프 없이).
  `go list -deps` 폐포(저장소 안 15): settingmeta · exitpolicy · version · config · app/paths · clock · **costs** · domain · accountbudget ·
  orderintent · redact · orderlineage · trading · official + 도구. 로트 3 단독 14 에서 `internal/costs`(로트 1a 수수료 모델) 하나 늘었고 금지 목록에 없다.
- 판정: 통합 완료 · push 됨. 남은 로트: 1b(상태 디렉터리 · verify · 리포트 · 백테스트 — 사람 결정 대기 항목에 걸림), 2b(OpenDART · EDGAR 파서 ·
  비밀 누출 시험 · 배당 달력), self-test(3.12), 3.7 켬/끔 바이트 동일.
- 미실행: 전체 시험 · `make gate` · `make lint`(비례 원칙), 실호출, 통합분 gstack 리뷰(기계적 통합 — tasks 4.1 · 4.2 가 change 전체에 대해 따로 한다).

## 15. 사람 결정(2026-12-07 셋째 답) — 11 · 13 · 14절의 대기 항목 처분

| 항목 | 사람 결정 | 반영 |
|---|---|---|
| 추가 매수의 시간 순서(13절 1) | 승인 — 그날 체결은 15:45 회차가 분봉 시간 순서로 한 번에, 20:30 은 국면 · 후보 · 주문만. 조건: 같은 분봉은 **손절 → 매도 → 매수** 순서를 시험으로 고정, 체결 없는 분은 「체결 없음」 | design D4 · D8(`fills/` · `signals/`) · D10-27, spec 새 요구사항 + 시나리오 4, tasks 3.4, proposal 결정 8 |
| 국면 악화 축소 목표(13절 3) | design 쪽 — 새 국면 상한까지(v4 §1-1). 30% 는 기각. 정리할 종목 먼저 → 남은 것을 상한까지, 원장에 국면 판정 · 상한 한 줄 | design D7 · D10-28, spec 시나리오, proposal 본문 |
| 데이터 결손 방어(13절 2) | 승인 — 신규 매수만 막고 축소 매도 없음 | design D7 · D10-29, spec 시나리오 2 |
| 종목 목록 읽기(11절) | 승인 — 별도 작은 change. 조건: 주문 · 상태를 쓰지 않음을 시그니처와 시험으로 | design D10-30, 새 change(a233 밖) |
| 종가 출처 | 확정으로 받음 — 근거 한 줄과 함께 | design D10-31(시장별 표지 — US 는 5.2 까지 미확정 유지) |
| a169 main 병합 | 예 | a169 브랜치 → main `--no-ff` |
| 금융업 유동부채 결측 | 승인(유동자산 · 재고자산 있으면 보류, 둘 다 없으면 적용 불가) | 구현됨(`a068f1549`), design D6 · D10-32 |
| OpenDART · EDGAR 파서 | 표본 먼저 — OpenDART 약 8회 · EDGAR 약 6회 승인, 연락처 파일 내용 지정 | design D10-33, tasks 3.9.1 |

- Manager 해석으로 넣은 것(사람 확인 대상): (1) D+1 시가 매도를 같은 분봉 순서의 「매도」 칸에 둠(손절과 겹치면 손절가 체결 — 보수 방향),
  (2) 악화 비교의 기준을 「마지막으로 판정된 국면」으로(판정 불가일이 끼면 진짜 악화가 가려지는 것을 막음), (3) 데이터 결손일에 막는 것은
  새 포지션이고 기존 보유분의 추가 매수는 방어일과 같은 규칙, (4) 종가 출처 표지를 시장별로 나눠 US 는 미확정 유지.

## 16. 로트 1a 재작업(셋째 답 반영 — 체결 단계 한 타임라인 · 국면 축소 · 데이터 결손 국면) — Manager 독립 검증(2026-12-07)

대상 커밋 `621185250`(push 됨). 사용자 지시(2026-12-07 「CI 는 하지 말고 깃에 커밋하고 푸시 할것」)로 커밋 · push 가 Manager 검증보다 먼저다 — 검증은 push 뒤에 했고 고칠 것은 후속 커밋으로 간다.

- 재실행(잘리지 않은 출력): `go build` rc 0, `go vet` rc 0, `gofmt -l` 0줄, `go test -count=1 -v ./tools/a233-lane-paper-compare/` rc 0 — top 148 PASS · sub 165 PASS · FAIL 0. `internal` · `cmd` · `go.mod` · `go.sum` diff 0(`17bb8b7d9..621185250`). strict rc 0.
- 코드 대조: `FillPhase` 가 그날 체결 전부(배당 · 손절 · 시가 매도 · 익절 · 전날 신호의 매수)를 내고 `SignalPhase` 는 `fills` 인자가 없다. `fillDay` 는 이름표 오름차순, 같은 이름표 안 ① 손절 → ② 시가 매도 · 익절 → ③ 매수, 칸 안 종목 오름차순. 체결 단계 평가는 D 미만 일봉만(`fillMarks` `d < in.Date`). 악화 비교는 `LastJudged`, 판정 불가일은 기준을 안 바꾼다. 축소 목표는 `laneACap(m, 새 국면)`.
- Manager 변이 14(사본 `tools/a233-mgr-mut2-<pid>`, 무변이 대조군 전후 rc 0, 원본 sha · HEAD 동일, 사본 삭제 — 하네스는 Manager 세션 스크래치패드): **14 CAUGHT · 0 SURVIVED.**

| 변이 | 잡은 시험(일부) |
|---|---|
| m2 닫힌 포지션에 물타기 허용 | `TestPendingAddAfterStopIsDropped` · `TestSameBarAveragingAndStopStopWins` |
| m3 이름표 역순 | `TestAveragingThenStopUsesNewAverage` 외 6 |
| m5 체결 단계가 `LastJudged` 를 지움 | `TestWorsenedComparedWithLastJudged` |
| m6 판정 불가일에도 `LastJudged` 갱신 | `TestWorsenedComparedWithLastJudged` |
| m7 악화 비교 `>` → `>=` | `TestWorsenedComparesWithPreviousRegime` |
| m8 판정 불가일 A 신규 진입 허용 | `TestUnjudgedRegimeBlocksNewOnly` |
| m9 축소 순서를 수익 큰 종목부터 | `TestRegimeWorsening` |
| m10 축소 목표를 30% 로(기각된 값) | `TestRegimeReduceAfterReasonSells` · `TestRegimeReduceEventUSCap` · `TestRegimeWorsening` |
| m11 체결 단계 평가에 D 봉 포함 | `TestDailyDefectScope` · `TestFillMarksUseDayBeforeEvenWithValidDayBar` |
| m13 체결 단계 상한을 늘 공격 국면으로 | `TestUnjudgedNextDayAddsUseDefenseCap` |
| m14 같은 봉 익절에 첫 봉을 넣음 | `TestBAndNoAvgByteIdentical` 외 5 |
| m15 악화일 축소 안 함 | `TestRegimeReduceAfterReasonSells` 외 4 |
| m16 신호 단계가 체결 단계 없이 돎 | `TestDayPhaseOrder` |
| m17 거래일 건너뛰기 허용 | `TestDayInputGuards` · `TestDayPhaseOrder` |

- 구현자 변이 65 CAUGHT · gstack 리뷰 1회(Testing 전문가 + 적대)가 찾은 시험 공백 8은 시험 6 추가 · 1 보강으로 닫힘(구현자 보고). gstack 2회차 · Codex 외부 패스는 미실행.
- **구현자가 보고만 한 것의 처분**
  1. 보유 · 대기 주문 종목의 일봉이 **아예 없으면**(시리즈 없음 · 빈 시리즈) 하드 오류가 아니라 `equity_unavailable` 로 그 계좌의 그날 매수가 사라지고, 악화일이면 축소 판정이 빠진 채 `LastJudged` 만 전진해 **축소가 영구히 사라진다**(적대 리뷰 E1 · E2 재현, 코드 대조: `laneASignals` 의 조기 반환 뒤 `SignalPhase` 가 `lastJudged = c.regime`). → **수리한다(Manager 결정 — 새 정책 아님):** 이미 정한 계약 「보유 · 대기 주문 종목의 일봉 결함은 하드 오류」의 가장 큰 결함이 「없음」이다. 두 단계 모두 하드 오류로 하고 원장은 전진하지 않는다. 매매정지 종목은 옛 일봉이 남아 있어 막히지 않는다(마지막 종가로 평가 — 아래 4).
  2. 대기 매수 종목 · 지수의 **분봉 값 결함**(파싱 실패 — 조회 실패는 `minute_unavailable` 사유라 해당 없음)이 `FillPhase` 전체를 멈춘다. → 그대로 둔다: 일봉 결함 규칙과 같은 처분(보유 · 대기 주문 종목의 결함 = 단계 정지)이고, 정지는 조용한 건너뛰기가 아니라 그날 미확정이다(다음 실행이 순서대로 메운다). 봉 원문 캐시 때문에 같은 결함이 반복될 수 있다 — 5.2 실측에서 빈도를 보고 사람이 결정할 항목으로 HANDOFF 에 둔다.
  3. 같은 이름표의 매수는 종목 오름차순으로 현금을 쓴다(신호 우선순위 아님). → 문서(D4 「칸 안은 종목 오름차순」)대로다. 하루 2건 우선순위는 신호 단계에서 이미 적용된다.
  4. 평가 가격은 「D−1 이하 마지막 종가」라 매매정지 · 결손 종목은 며칠 묵은 종가로 평가된다(표시 없음). → 로트 1b 리포트(3.9)에서 「묵은 평가 가격」 종목 · 일수를 표시한다(기록만, 동작 변화 없음).
  5. 악화일에도 A 신규 진입은 막지 않는다(상한 안에서만 체결 — `buyRoom` `regime_cap`). → 그대로(v4 에 금지 규칙 없음).
- tasks: 3.4 는 후속 수리(위 1) 뒤 체크. 3.5 · 3.6 은 통합 로트의 물타기 · 갭 통합 시험과 함께.
- 이름 바뀜: `ExitPhase` → `FillPhase`, `EntryPhase` → `SignalPhase`(위 절들의 옛 이름은 당시 기록이라 고치지 않음).

### 16.1 후속 수리 — 보유 · 대기 종목 일봉 없음 = 하드 오류(위 처분 1)

커밋: 이 소절을 담은 커밋(부모 `621185250`, sha 는 그 커밋 메시지 · 구현자 보고). RED `analysis/tdd/3.4-red-lot1a-missing-daily.txt` → GREEN `analysis/tdd/3.4-green-lot1a-missing-daily.txt`
(top 151 · sub 165 PASS · FAIL 0, gofmt 0줄 · vet · build rc 0).

- 코드: `fillMarks` 가 보유 · 대기 종목의 D 미만 봉 0개면 `fill phase … daily <종목> has no bar before the day` 오류. `SignalPhase` 가 보유 · 대기 종목의 D 이하 봉 0개면
  `signal phase … daily <종목> has no bar up to the day` 오류. 둘 다 원장 · 진행(`LastJudged` 포함)을 돌려주지 않음.
- `laneASignals` · `laneBSignals` 의 `equity_unavailable` 조기 반환은 오류 반환으로 바꿈. 닿지 않음의 근거: 두 함수의 호출자는 `SignalPhase` 뿐이고,
  `book` 이 실패하는 유일한 조건은 보유 종목의 `c.marks` 없음인데, `c.marks[sym]` 은 `c.series[sym]` 이 비어 있지 않을 때 설정되고 새 가드가 `prev`(체결 단계 뒤 원장)의 보유 ∪ 주문 종목 전부에서 그것을 먼저 요구함.
- 그대로 둔 다른 경로: `placeBuy` 의 `held equity_unavailable`(체결 단계). `FillPhase` 안에서는 `fillMarks` 가 보유 ∪ 대기 종목 전부의 평가 가격을 요구하고 그날 산 종목도 대기 종목이라 닿지 않지만,
  지시 범위(레인 두 함수) 밖이라 이벤트 그대로 둠 — 직접 부르는 단위 시험(`TestPlaceBuyHoldReasons` 「equity unavailable」)만 닿음.
- 시험: `TestSignalPhaseMissingHeldDailyIsHardError`(악화일 보유 종목 일봉 없음 → 오류 · 원장 없음, 같은 입력에 일봉을 채우면 `regime_reduce`, 마지막 봉이 며칠 전인 보유 종목은 오류 아님 · 그 종가로 평가),
  `TestSignalPhaseMissingCandidateDailyIsNotAnError`(보유 · 대기 아닌 후보의 일봉 없음은 `daily_missing` 만), `TestFillPhaseMissingDailyIsHardError`(보유 · 대기 매수 · D 봉 하나뿐 → 오류, 매매정지 모양은 D−1 봉과 바이트 동일).
  `TestExitPhaseDayTwo` 는 입력에 P 의 D−1 일봉을 더함(이제 필수 입력).
- 변이(구현자 하네스 `lot1a-fillphase-mutate.py`, 무변이 대조군 전후 GREEN): mxM1 체결 가드 삭제 · mxM2 신호 가드 삭제 · mxM3 체결 가드가 보유만(대기 주문 제외) · mxM4 신호 가드를 후보까지 넓힘 → **4/4 CAUGHT**(M4 는 `TestSignalPhaseMissingCandidateDailyIsNotAnError` 가 잡음). 하네스 합계 CAUGHT 69 · RETIRED 1 · SURVIVED 0 · INVALID 0.
  신호 단계 「보유만」 변이는 넣지 않음 — 체결 단계 뒤 원장의 주문은 보유 종목의 이월 시가 매도뿐이라(매수는 이월 없음) 보유 ∪ 주문 = 보유, 동등 변이.
- gstack 리뷰: 생략(작은 수리 — Manager 지시 「다시 안 돌려도 된다」).
- 실제 커밋: `d382634b4`(push 됨).

### 16.2 후속 A — 사용자 넷째 답 4번 「미확정 상태에서는 신규 주문 금지(축소를 잃는 것보다 없는 데이터로 사는 게 나쁨)」

16.1 수리(하드 오류 → 원장 미전진)가 이 조건을 만족함을 시험 이름으로 고정함(생산 코드 변경 0).
- `TestSignalPhaseMissingHeldDailyIsHardError`: 보유 종목 일봉 없음 → 반환 원장의 주문 0, 그 원장으로 다음 날 `FillPhase` 가 돌지 못함(오류 — 매수 체결 0).
- 오류 없이 지나가는 남은 경로는 `placeBuy` 의 `held equity_unavailable` 하나(체결 단계 안에서는 `fillMarks` 가드로 닿지 않고 단위 시험만 닿음).
  `TestPlaceBuyHoldReasons/equity_unavailable_buys_nothing` 이 그 경로에서 신규 진입 · A 차수 2 · B 레그 2 · B 물타기 넷 모두 매수 0 · `held equity_unavailable` 임을 고정함.
- 외부 리뷰: 사용자 6번 「이번 로트는 변이로 갈음 수용, archive · main 병합 전에는 1회 필수」 — 16.1 · 16.2 · 16.3 은 gstack · Codex 없이 변이로 갈음함. **병합 전 외부 리뷰 1회가 남음.**
- Manager 사본 변이(`898d93159`) SURVIVED 4(f5 · f6 레인 함수 평가 불가 → nil, f7 · f8 가드가 첫 종목만)는 16.3 커밋의 시험 보강으로 닫음 — 아래 16.3 「시험 보강」.

### 16.3 후속 B — 사용자 넷째 답 5번 「보유 손절은 다음 유효 봉에서 즉시 평가, 체결가는 min(손절가, 그 봉 시가), "지연 손절"로 표시」

16 처분 2(「분봉 값 결함은 체결 단계를 멈춘다 — 그대로 둔다」)를 이 결정이 대체함(design D10-39).
RED `analysis/tdd/3.4-red-lot1a-delayed-stop.txt` → GREEN `analysis/tdd/3.4-green-lot1a-delayed-stop.txt`.

- 규칙 → 코드:
  1. 값 결함(가격 · 거래량 파싱 실패): `regular()` 가 오류 대신 그 봉에 `bad` 를 달고 가격을 비움(직전 값 채움 0). 시각 결함 · 이름표 중복 · 달력 불일치 · **일봉** 결함은 그대로 하드 오류.
     `fillDay` 는 결함 봉을 체결에 안 쓰고 종목 · 날마다 `minute_invalid` 이벤트 한 줄(사유 빈칸, Detail `dropped=N first=HH:MM`, 계좌마다 — 그 종목을 보유 · 대기한 계좌의 기록에).
     내보내는 `RegularBars` 는 결함을 그대로 오류로 둠. `fills.Matches` 실패는 그대로 하드 오류.
  2. 지연 손절: 보유 종목에 결함 봉(① 칸) · 그날 분봉 통째 `exit_unavailable`(신규 진입분 포함)이 생기면 원장 포지션 `stop_unjudged: true`(`Position.StopUnjudged`).
     다음 유효 봉의 `stopAt` 이 같은 규칙 · 같은 체결가(min(손절가, 시가))로 재고, 닿으면 그 체결만 사유 `delayed_stop`, 안 닿으면 표시를 풂. 포지션이 닫히면 표시도 사라짐.
     칸 순서 불변(지연 손절도 ①). 시가 매도는 첫 **유효** 봉, 익절은 유효 봉에서만 · 표시 없음. `CheckRecords` 는 `delayed_stop` 이 손절 매도가 아니면 거절.
  3. 매수: 진입 기준 봉(KR 09:35 · US 10:00 ET) 결함 → `held minute_invalid`(이월 없음). 지정가는 기준 봉 결함 또는 기준 봉 뒤 체결 전 결함 봉 → `minute_invalid` 미체결(뒤 유효 봉으로 넘어가지 않음).
  4. 갭: 지수 · 종목 시가 판정 구간의 결함 봉 → `판정 불가 — 갭 조건 미적용`(D10-6 (b) 처분 그대로, 새 규칙 없음).
  5. 결함 0 입력은 바이트 동일: `testdata/a233-lot1a-clean-ledger-golden.json`(세계 kr · kr_avg · us, 299~301일 원장 + 기록).
- 서명: `Fills` · `tradedBars` 서명 변경 0. `minuteBar.bad error` 추가, 새 함수 `badAt`, `(*Account).markStopUnjudged`. 새 코드 `EventMinuteInvalid` · `ReasonMinuteInvalid` = `minute_invalid`, `TradeReasonDelayedStop` = `delayed_stop`.
- 시험(시나리오 대응은 아래 표): `TestDelayedStopOnNextValidBar` · `TestDelayedStopMarkClearsOnValidBar` · `TestDelayedStopCarriesAcrossDays` · `TestDroppedBarPriceNeverFills` ·
  `TestBadBarDoesNotStopOtherStops` · `TestBadBarBlocksBuys` · `TestBadIndexBarGapNotApplied` · `TestTakeProfitAfterBadBarIsNotMarked` · `TestCleanInputByteIdenticalToBefore`.
  `TestDayInputGuards` 의 「분봉 가격 0 → 오류」 기대는 새 계약(오류 없음 · `minute_invalid`)으로 바꿈.
- 시험 보강(Manager 사본 변이 f5~f8): `TestMissingDailyNotFirstSymbolIsHardError`(체결 · 신호 단계, 사전순 뒤 종목 · 둘째 계좌에만 · 보유 뒤 대기 매수 → 오류 · 원장 없음),
  `TestLaneSignalsEquityUnavailableIsAnError`(레인 A · B 함수를 평가 가격 없는 `dayCtx` 로 직접 불러 오류 · 매수 주문 증가 0 — 사용자 넷째 답 4번의 둘째 못).

| spec 시나리오 | 시험 |
|---|---|
| 손절 봉이 깨졌고 다음 봉이 손절가 아래로 열림 | `TestDelayedStopOnNextValidBar/open below stop fills at open` |
| 다음 유효 봉이 손절가 위에서 열려 저가가 닿음 | `TestDelayedStopOnNextValidBar/open above stop fills at stop` |
| 하루를 통째로 못 받은 다음 날 | `TestDelayedStopCarriesAcrossDays` |
| 다음 유효 봉에서 닿지 않음 | `TestDelayedStopMarkClearsOnValidBar` (+ 못 잰 구간 가격 미사용 `TestDroppedBarPriceNeverFills`) |
| 깨진 봉이 다른 종목을 멈추지 않음 | `TestBadBarDoesNotStopOtherStops` |
| 깨진 봉이 없으면 결과가 같음 | `TestCleanInputByteIdenticalToBefore` |
| 진입 기준 봉이 깨짐 | `TestBadBarBlocksBuys`(첫 장면 — 진입 09:35) |
| 지정가 판정 구간에 깨진 봉 | `TestBadBarBlocksBuys`(둘째 · 셋째 장면 — 물타기 지정가, 구간 중간 · 기준 봉) |
| 보유 종목의 일봉이 없음 | `TestSignalPhaseMissingHeldDailyIsHardError` · `TestMissingDailyNotFirstSymbolIsHardError` · `TestLaneSignalsEquityUnavailableIsAnError` |
| 보유하지 않은 후보의 일봉이 없음 | `TestSignalPhaseMissingCandidateDailyIsNotAnError` |

- 변이(구현자 하네스 `lot1a-fillphase-mutate.py`, 무변이 대조군 전후 rc 0, 복원 sha256 대조): 하네스 전체 **CAUGHT 82 · RETIRED 1 · SURVIVED 0 · INVALID 0 · NOT APPLIED 0**
  (출력 `analysis/mutation/lot1a-fillphase-mutations-output.txt`). 첫 실행에서 mxF01~F03 은 ① 칸 주석이 바뀌어 NOT APPLIED → 자르는 표지를 고쳐 다시 심어 CAUGHT,
  mxB5b 는 SURVIVED → `TestBadBarBlocksBuys` 셋째 장면 추가 뒤 CAUGHT.

| 변이 | 바꾼 것 | 잡은 시험(처음) |
|---|---|---|
| mxB1 | 결함 봉을 직전 봉 값으로 채움 | `TestDayInputGuards` (+ `TestDelayedStop*`) |
| mxB2 | 못 잰 구간 뒤 손절도 보통 손절 표시 | `TestDelayedStopOnNextValidBar` |
| mxB3 | 표시를 안 풂(다음 보통 손절이 지연으로) | `TestDelayedStopMarkClearsOnValidBar` |
| mxB4 | 지연 손절 체결가를 손절가로 고정 | `TestDelayedStopOnNextValidBar` |
| mxB5 | 지정가 구간 결함 봉을 건너뛰고 뒤 유효 봉에서 매수 | `TestBadBarBlocksBuys` |
| mxB5b | 지정가 기준 봉 결함 무시 → 뒤 유효 봉에서 매수 | `TestBadBarBlocksBuys` |
| mxB6 | 원장 필드 `json:"-"`(날 넘길 때 버림) | `TestDelayedStopCarriesAcrossDays` |
| mxB7 | 버린 봉의 원문 저가로 손절 판정 | `TestDelayedStopOnNextValidBar` · `TestDroppedBarPriceNeverFills` |
| mxB8 | 결함 봉이 체결 단계를 멈춤(옛 동작) | `TestDayInputGuards` |
| mxM5 · mxM6 (Manager f5 · f6) | 레인 A · B 평가 불가 → nil | `TestLaneSignalsEquityUnavailableIsAnError` |
| mxM7 (f7) | 신호 가드가 계좌 첫 종목만 | `TestMissingDailyNotFirstSymbolIsHardError` |
| mxM8 (f8) | 체결 가드가 첫 종목만 | `TestMissingDailyNotFirstSymbolIsHardError` |

- 재실행(GREEN 파일): gofmt 0줄 · vet rc 0 · build `-o /dev/null` rc 0 · 패키지 `go test -count=1 -v` rc 0 — top 162 PASS · sub 165 PASS · FAIL 0(16.1 대비 +11).
  `internal` · `cmd` · `go.mod` · `go.sum` diff 0, `official*.go` · `markethours*` · 공시 계산 파일 diff 0.
- 보고만(안 고침): `official.go:291` 주석 「어댑터는 값의 10진 형식을 검증하지 않음 — 받는 층의 parseDecimal 이 거절함」은 분봉에 한해 낡음(이제 그 봉만 버림 · `minute_invalid`). 일봉 · 지수 일봉은 여전히 거절.
- 골든 한계: 바이트 동일 골든은 `898d93159` + 선언만(쓰지 않는 상수 · omitempty false 필드) 코드로 씀 — 깨끗한 `898d93159` 체크아웃에서 따로 대조하지는 않음.
- 실제 커밋: `0f1da9a21`(push 됨).

#### 16.3.1 Manager 검증 14 변이 · 생존 5 · 보강

Manager 사본 변이(`0f1da9a21`, 패키지 시험 ok · vet rc 0, 무변이 대조군 전후 GREEN) 14: CAUGHT 9 · **SURVIVED 5**. 생산 코드는 그대로 두고 시험만 더해 닫음.

| 변이 | 바꾼 것 | 닫은 시험 |
|---|---|---|
| g5 | `fillDay` ③ 신규 진입분 `exit_unavailable` 의 `markStopUnjudged` 삭제 | `TestNewEntryExitUnavailableDelayedStopNextDay`(첫날 stubFills 로 표시, 다음 거래일 09:01 시가 1000 에 `delayed_stop`) |
| g10 | `SessionOpen` 결함 봉 검사 삭제(뒤 봉 시가 사용) | `TestBadStockOpenBarGapNotApplied`(09:01 결함 · 09:02 시가 1400 → `stock:minute_invalid`, 진입 629@1270 전량 — 1400 으로 쟀다면 -9% 절반) |
| g12 | `USProxyGap` 결함 봉 검사 삭제 | `TestUSProxyGapBadBar`(09:40 결함, 유효 봉만이면 100 → 95 -5% 인 값 → `판정 불가 minute_invalid`) |
| g14 | `CheckRecords` 의 `delayed_stop` 검사 끔 | `TestCheckRecordsDelayedStopOnlyOnStopSells`(익절 · 시가 매도 · 진입 매수 거절 + 가드 문구, 손절 매도 통과) |
| g17 | `regular()` 결함 봉 가격 비우기 삭제 | `TestRegularBadBarHasNoPrices`(저가만 깨진 봉 → 네 가격 nil · traded false — 오늘 읽는 곳 0 인 우연한 안전을 못 박음) |

- g5 경로 메모: 유일한 생산 `Fills` 구현 `MinuteFills` 는 진입(`Entry`)과 청산(`Bars`)이 같은 종목 분봉을 쓰므로 「진입 체결 + 그날 청산 판정 불가」 조합이 생기지 않음 — 이 경로는 지금 seam(stubFills)으로만 닿음.
- 같은 변이를 구현자 하네스에 mxG5 · G10 · G12 · G14 · G17 로 더해 다시 잼: 5/5 CAUGHT, 하네스 합계 **CAUGHT 87 · RETIRED 1 · SURVIVED 0 · INVALID 0 · NOT APPLIED 0**(무변이 대조군 전후 rc 0, 출력 `analysis/mutation/lot1a-fillphase-mutations-output.txt`).
  재실행: gofmt 0줄 · vet · build `-o /dev/null` rc 0 · 패키지 top 167 · sub 165 PASS · FAIL 0(GREEN 파일 덧붙임 절).
- `official.go:291` 주석만 새 계약으로 고침(분봉은 그 봉만 버리고 `minute_invalid`, 일봉은 `parseDecimal` 거절) — 코드 줄 변경 0.
- 외부 리뷰: 사용자 6번에 따라 변이로 갈음(gstack · Codex 미실행). **archive · main 병합 전 외부 리뷰 1회가 남음.**

### 16.4 Manager 독립 검증 — 후속 수리 · 후속 A · 후속 B(2026-12-07)

대상 커밋 `d382634b4` · `898d93159` · `0f1da9a21` · `2bf54cba6`. 방법은 16절과 같다(패키지 사본에 변이 하나씩, 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변 · 사본 삭제 확인).
스크립트는 저장소 밖(Manager scratchpad)이고 변이 목록은 아래 표가 정본이다.

- **1차(`898d93159`, 변이 8):** CAUGHT 4(f1 체결 가드 삭제 · f2 신호 가드 삭제 · f3 신호 오류에 `prev` 원장 반환 · f4 체결 평가에 D 봉 포함) /
  SURVIVED 4(f5 · f6 레인 A · B 평가 불가를 `return nil` 로, f7 신호 가드가 첫 종목만, f8 체결 가드가 첫 종목만).
  생존 넷은 시험 공백이었다(일봉 없는 종목이 늘 첫 · 유일한 종목인 픽스처, 레인 함수의 오류 줄을 직접 부르는 시험 0).
- **2차(`0f1da9a21`, 변이 14):** CAUGHT 9 / SURVIVED 5(g5 · g10 · g12 · g14 · g17 — 16.3.1 표).
- **3차(`2bf54cba6`, 위 22개 전부 재실행):** **CAUGHT 22 · SURVIVED 0.** 패키지 시험 `ok`, `go vet` rc 0. `898d93159..2bf54cba6` 의 `internal` · `cmd` · `go.mod` · `go.sum` diff 0.

| 변이 | 바꾼 것 | 3차에서 처음 잡은 시험 |
|---|---|---|
| f1 | `fillMarks` 일봉 없음을 조용히 건너뜀(옛 동작) | `TestFillPhaseMissingDailyIsHardError` |
| f2 | `SignalPhase` 봉 없음 가드 삭제 | `TestMissingDailyNotFirstSymbolIsHardError` |
| f3 | 신호 오류인데 `prev` 원장 반환 | `TestMissingDailyNotFirstSymbolIsHardError` |
| f4 | 체결 평가에 D 봉 포함 | `TestDailyDefectScope` |
| f5 · f6 | 레인 A · B 평가 불가 → `return nil` | `TestLaneSignalsEquityUnavailableIsAnError` |
| f7 · f8 | 신호 · 체결 가드가 첫 종목만 | `TestMissingDailyNotFirstSymbolIsHardError` |
| g3 | 같은 날 결함 봉에서 「못 잰 구간」 표시 안 함 | `TestDelayedStopOnNextValidBar` |
| g4 | 하루 통째 판정 불가에 표시 안 함 | `TestDelayedStopCarriesAcrossDays` |
| g5 | 신규 진입분 판정 불가에 표시 안 함 | `TestNewEntryExitUnavailableDelayedStopNextDay` |
| g6 | 모든 손절을 지연 손절로 표시 | `TestBadBarDoesNotStopOtherStops` |
| g9 | `EntryPrice` 기준 봉 결함 검사 삭제 | `TestBadBarBlocksBuys` |
| g10 | `SessionOpen` 이 결함 봉을 건너뛰고 뒤 봉 시가 사용 | `TestBadStockOpenBarGapNotApplied` |
| g11 | KR 지수 갭 결함 검사 삭제 | `TestBadIndexBarGapNotApplied` |
| g12 | US 프록시 갭이 결함 봉을 무시 | `TestUSProxyGapBadBar` |
| g14 | `CheckRecords` 가 손절 아닌 거래의 `delayed_stop` 허용 | `TestCheckRecordsDelayedStopOnlyOnStopSells` |
| g15 | `minute_invalid` 이벤트 누락 | `TestDayInputGuards` |
| g16 | 거래량 결함을 빈 봉으로 조용히 처리 | `TestReviewFollowUps` |
| g17 | 결함 봉의 남은 가격을 안 지움 | `TestRegularBadBarHasNoPrices` |
| g18 | 지정가 기준 봉(09:35) 결함 검사 삭제 | `TestBadBarBlocksBuys` |
| g19 | `RegularBars` 가 결함 봉을 정상 봉처럼 내보냄 | `TestRegularBarsRejectsBadInput` |

안 잰 것 · 남은 것:
- **방어용, 도달 경로 없음 — 「진입 뒤 판정 불가」 경로(`account_day.go` `fillDay` ③ 의 `if why := unavailable[pb.o.Symbol]; why != ""` 블록: `exit_unavailable` 이벤트 + `markStopUnjudged`).**
  `TestNewEntryExitUnavailableDelayedStopNextDay` 는 이 블록을 **시험 대역(stubFills)으로만** 지난다 — 실행 경로가 덮은 동작으로 읽지 말 것.
  근거(Manager 가 `2bf54cba6` 에서 직접 읽음 — 2026-12-07): `Fills.Bars` 의 생산 구현은 `MinuteFills.Bars` 하나(`rg "\) Bars\(symbol"` 적중 1)이고,
  `unavailable[sym]` 은 그 반환 사유로만 채워진다(`account_day.go:466`). `MinuteFills` 의 `Entry` · `Limit` · `Bars` 는 같은 `f.stock(symbol)` 을 먼저 부르고
  사유(달력 없음 · 휴장 · 종목 분봉 키 없음)가 있으면 셋 다 판정 불가를 돌려준다 — `Bars` 가 판정 불가인 날에는 그 종목의 매수가 체결될 수 없다
  (`tradedBars` 자신은 사유를 만들지 않는다 — 반환이 `out, "", nil` 하나).
  이 줄이 **도달 가능해지는 조건:** `Fills` 구현이 하나 더 생기거나(로트 3.13 백테스트 체결 등) `MinuteFills` 의 진입과 청산이 다른 입력을 쓰게 될 때 —
  그때는 이 줄을 지우고 실행 경로 시험을 더한다. AST 산출물(`tools/logic-map`)은 만들지 않았다: `not-applicable` — 비 High-risk 도구의 검증 메모이고
  게이트 판정을 바꾸지 않는다(비례 원칙). 손으로 읽은 근거이므로 위 두 파일이 바뀌면 다시 읽는다.
- 원문과 다르게 읽힐 수 있어 사람에게 보고한 것: ① 분봉의 **시각** 결함 · 이름표 중복은 여전히 하드 오류(값 결함만 「그 봉만 버림」),
  ② 종목 시가 구간의 결함 봉 → 갭 `판정 불가 — 갭 조건 미적용` 이고 매수는 줄이지 않은 크기로 진행(빈 분봉과 같은 처분, D10-6),
  ③ 지정가 체결 **뒤**의 결함 봉은 그 체결을 무르지 않음, ④ `minute_invalid` 는 계좌마다 한 줄.
- 리포트 문구 「지연 손절」 · 「분봉 결손 구간의 손절은 잡지 못한다 · 지연 손절 N 건」은 로트 1b(tasks 3.9).
- 외부 리뷰: 이 로트는 변이로 갈음(D10-40). **archive · main 병합 전 1회가 남아 있다.**

## 17. 공시 응답 표본(tasks 3.9.1) — Manager 독립 검증(2026-12-07)

대상 커밋 `ca732fcd7`(브랜치 `feat/a233-lot2b-samples`, Manager 가 비밀 검사 뒤 push).

- 호출: OpenDART 9(형식 오류 1 + 표본 8) · EDGAR 6. 사람 승인은 「OpenDART 약 8회 · EDGAR 약 6회 … 한도를 아끼려고 줄이지 마세요」 — OpenDART 9 는 Manager 해석이고 사용자에게 보고했다. 누계 파일 `{"data.sec.gov":3,"opendart.fss.or.kr":9,"www.sec.gov":3}`.
  - 첫 호출 실패 원인: 키 파일이 `이름=값` 한 줄(53 바이트 · `=` 1개 · 마지막 영숫자 연속 40자 — 내용 출력 없이 모양만 잼)인데 줄 전체를 키로 보냄 → HTTP 200 · status 100. 하네스가 값 40자만 쓰도록 고쳤고(받는 모양 둘: 40자 영숫자 · `이름=40자 영숫자`), 실패 응답은 `dart-00-invalid-key` 로 보존했다.
- 비밀 검사(Manager, 커밋된 트리 대상): 커밋의 32 파일 + 압축 안 본문 15 = 47 blob 에서 키 40자 값 · 53자 줄 · 연락처 줄 · 이메일 · 이름 · 이메일 로컬 부분(대소문자 · URL 인코딩 형태 포함) **0건**. `crtfc_key=` 0건 · `authorization` 0건. 양성 대조군: 알려진 문자열 `ifrs-full_Equity` 가 압축 본문 15 중 3에서 발견(검사기가 압축 안을 읽음).
- 재현: `--cache-only` rc 0, 요약 sha256 앞 16자 `42da748308845dfa` 전후 동일, 누계 파일 전후 동일(실호출 0), 작업 트리 변화 0.
- 표본이 정한 것(파서 로트 2b 입력): OpenDART 는 오류도 HTTP 200(본문 판정) · `sj_div` 로 먼저 거름 · 계정은 `account_id` · 3분기보고서 IS 는 단독/누적 필드가 따로 · KB금융은 유동 구분 행 없음 · `induty_code` 5자리 문자열 · `list.json` 쪽 넘김 필수 · 전환사채는 정확 일치. EDGAR 는 Form 4 참거짓 `true/false/1/0` · `primaryDocument` 접두 제거.
- **표본에 없던 것:** 구조화된 배당 기준일 · 배당락일(두 출처 모두 — HANDOFF Q2 규칙대로 「기준일도 없으면 배당 미반영」이 전 종목에 적용된다), 한도 헤더(전 응답 0 — D3 보수적 하한 유지), 반기 · 1분기 보고서 모양, 삼성 `induty_code`, AAPL 외 회사의 us-gaap 개념.

## 18. 로트 2b(tasks 3.10 공시 쪽 · 3.11 비밀/전송 · 3.6.3 공시 쪽 · D10 41~46) — Manager 독립 검증(2026-12-07)

대상: 브랜치 `feat/a233-lot2b-samples` 의 `5b73c439f`(해석기 · 전송 · 비밀 파일) → `37e52c219`(시험 보강) → `8b26da791`(D10 43~46) → `56c0caee1`(하네스 단계 넷) →
`1d089e811`(1분기 · 반기 표본) → `c1e69d67b`(B1) → `32398dd3c` · `e8a4e4136` · `73e5d6da8`(수리 1~3) → `67ee7359e`(변이 7회차). a233 브랜치 병합 `cc838ec6c`(충돌 0, 추가만 87 파일).

**not-applicable:** 변이 원장 · 다중 적대 리뷰 — 오프라인 도구(`tools/a233-lane-paper-compare/`, 생산 코드 diff 0)라 비례 원칙으로 시험 + Manager 변이로 갈음(넷째 답 6번 「이번 로트는 변이로 갈음 수용」).
change 를 닫기 전 외부 리뷰 1회는 그대로 남는다(D10 40, tasks 6.1 선행).

### 18.1 실행한 것(전부 `rtk proxy`, 잘리지 않은 출력)

- `67ee7359e` 와 병합 트리 `cc838ec6c` 각각: `go test -count=1 ./tools/a233-lane-paper-compare/` ok, `go vet` 출력 0, `gofmt -l` 출력 0, `openspec validate … --strict` valid.
- `internal/` · `cmd/` · `go.mod` · `go.sum` diff 0(`724b287a3..67ee7359e`). 기존 계산 파일 `valuation.go` · `finfilter.go` · `score.go` 편집 0.
- 비밀 스캔(Manager, 커밋 트리를 gz 까지 풀어 실제 키 · 키 줄 · 연락처 · 연락처 메일과 대조, 양성 대조군 통과): `5b73c439f` 일치 0, 표본 커밋 `1d089e811` 파일 10 개 일치 0,
  `1d089e811..67ee7359e` 파일 17 개 일치 0. `crtfc_key=` 문자열은 `disclosure_safety_test.go`(가짜 키로 오류 경로를 보는 시험)에만 있다.

### 18.2 Manager 변이(구현자 스크립트와 별개 — 사본에서만, 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변, 사본 삭제)

| 대상 커밋 | 변이 수 | CAUGHT | 생존 | 처분 |
|---|---|---|---|---|
| `5b73c439f` | 34 | 30 | 4 — h12 실패한 요청을 상한에 안 셈 · h14 status 없는 JSON 을 성공으로 · e4 Form 4 창 30 → 31일 · e7 기간 허용 오차 ±7 → ±40 | 시험 보강 위임 |
| `37e52c219` | 34(같은 것) | 34 | 0 | 넷 다 닫힘(`disclosure_mutant_closure_test.go`) |
| `8b26da791` | 25(D10 43~46 새 변이) | 24 | 1 — u2 US 배당 3년 판정에서 한 회계연도를 두 접수번호가 주장해도 받음 | 시험 위임 |
| `67ee7359e` | 37(위 25 + B1 5 · 수리 2 5 · 수리 3 2) | 36 | 1 — v2 `edgarNonZero` 가 읽을 수 없는 값을 0 으로 | 아래 |

- BUILD-FAIL 은 CAUGHT 로 세지 않았다: o4 는 처음에 컴파일이 안 돼 `false && (…)` 꼴로 다시 돌려 CAUGHT.
- **v2 는 방어용, 정상 입력으로는 도달 경로 없음.** `edgarRawFact.Val` 은 `json.Number` 라 유효한 JSON 숫자만 들어오고 `big.Rat.SetString` 은 그 문법을 다 읽는다.
  지수가 터무니없이 큰 숫자(`1e9999999999` 따위)로만 `!ok` 에 닿는다. 그 분기의 방향(읽지 못하면 「증거 있음」 → 결측)은 0 을 늘리지 않는 쪽이라 그대로 두고,
  **시험은 없다** — 커버된 동작으로 읽지 말 것. 배선 로트에서 그 입력 한 행을 시험에 더한다.

### 18.3 검증하다 Manager 가 찾아 수리시킨 것(셋 다 결측이 늘어나는 방향)

1. **US 「무배당 → 0」 이 개념 하나만 봤다.** `CommonStockDividendsPerShareDeclared` 사실이 세 10-K 에 없으면 0 이었다. 표본 AAPL companyfacts 에는 배당 개념이 여럿이다
   (`PaymentsOfDividends` 231 건 · `PaymentsOfDividendsCommonStock` 25 · `…CashPaid` 1 · `Dividends` 6) — 주당 배당을 `…Declared` 로 태그하지 않는 회사는 배당을 주는데도 0 이 된다.
   사람 원문 「무배당과 정보없음은 다릅니다」에 어긋나 `e8a4e4136` 에서 배당 증거 개념 목록(리터럴 9 개) 어디에도 0 이 아닌 사실이 없을 때만 0 으로 좁혔다.
   **목록 선정은 Manager 해석이다**(회사 1곳 표본에서 본 것 + us-gaap 이름). 주당 값은 여전히 `…Declared` 에서만 읽는다.
   - 방향 예외 하나(구현자 보고): 전에는 옛 10-K 의 `…Declared` 사실이 값 0 이어도 이력으로 쳐 결측이었고, 지금은 0(무배당)이다. 「값 0 인 선언」은 무배당의 증거로 읽는 쪽이 맞다고 보고 그대로 둔다(Manager 판단).
2. **KR 유통주식수 `"0"` 을 값으로 썼다.** a235 의 사람 조건 「값이 없거나 0이면 결측으로 표시(0으로 채우지 말 것)」을 KR 주식수로 넓혀 0 은 `"-"` 와 같게(`73e5d6da8`). 넓혀 읽은 것은 Manager 해석.
3. u2(위 표) — `32398dd3c`.

### 18.4 실 호출(사람 승인 범위 안)

- OpenDART 1분기 · 반기 4회: 사람 승인 다섯째 답 1번(2026-12-07 09:17 KST 사용자 메시지 「OpenDART 1분기·반기 표본 4회까지 승인」). 구현 에이전트는 「전달받은 승인은 사용자 동의로 볼 수 없다」며 실호출을 하지 않았고,
  승인을 직접 받은 Manager 가 하네스로 호출했다. `--dry-run` 으로 OpenDART 4 · EDGAR 0 예정을 먼저 확인 → 2026-12-07 09:50:06~09:50:14 KST 실행, 넷 다 HTTP 200 · status 000, 누계 13/13(남은 상한 0).
  live 와 `--cache-only` 요약 sha256 앞 16자 `4212ade855df0a64` 로 같음.
- 응답에서 본 것(`analysis/measurements/disclosure-samples-2026-12-07.txt` 「보고서별 금액 필드 · 기간 이름」): 분기 · 반기 보고서의 `thstrm_amount` 는 그 분기 3개월, `thstrm_add_amount` 는 회계연도 첫날부터의 누적.
  삼성전자 영업이익 1분기 57,232,797 + 2분기 89,492,412 + 3분기 107,440,482(백만) = 3분기 누적 254,165,691 — 시험 `TestDartQuarterlyCumulativeReducesToThreeMonthAmounts` 가 해석기와 따로 읽은 원문 값으로 맞댄다.
  **기존 TTM 식의 가정(누적 → 분기 환원)이 표본에서 성립해 `valuation.go` 는 고치지 않았다**(D10 41 「응답 모양 모르는 채로 식을 바꾸는 건 순서가 반대」의 결과).
- EDGAR 추가 호출 0(frames API 9회는 승인 요청 중 — 미승인).

### 18.5 남은 것

1. **KR TTM 은 표본만으로는 아직 HOLD** — 2026 3분기 끝 TTM 은 `2025/Q3` 누적이 필요한데 그 보고서 표본이 없다(남은 결측 정확히 하나: `2025/Q3 net_income_owners`, 시험이 고정).
   운영에서는 종목당 `fnlttSinglAcntAll` 5회(사업연도 끝 TTM 은 4회)를 받으면 기존 식 그대로 채워진다 — **기본값: 원 보고서를 받는다**(다른 기간과 같은 출처 · 접수번호 귀속 유지, 식 · 규칙 변경 0).
   2026 보고서의 전기 비교 칸(`frmtrm_add_amount`)으로 대신하는 것은 재작성 수치가 섞이는 선택이라 넣지 않았다.
2. US 재무 매핑 다섯 필드 `not_mapped`(D10 42 — 사람이 표를 보고 정하기 전). 납입자본 처리 · frames API 9회 승인 여부가 사람 결정 대기.
3. 연결이 아직 없는 것(배선 로트): `DartCBList.Held` → 재무 필터 CB 항목 보류(`FinInput` 에 자리가 없다), `dartValShares` → `ValInput.Shares`, `disclosureAsOf` 호출자, 「대체」 · 「배당 미반영」 · 결측 수의 리포트 문구.
4. 공시 클라이언트의 기본 transport 는 재사용 연결에서 GET 을 안쪽에서 다시 보낼 수 있다(a235 외부 리뷰 2 와 같은 종류) — 호출 상한이 `c.get` 진입 수를 세므로 실제 전송이 상한을 넘을 수 있다. 배선 로트에서 keep-alive 를 끄거나 근거를 적는다.
5. tasks 3.10 · 3.11 · 3.6.3 · 3.7 은 위 2~4 가 남아 체크하지 않는다.


## 19. 로트 2b US 재무 매핑(D10 47 · 53~56) — Manager 독립 검증(2026-12-07)

대상: `3b182f8d0`(구현) · `f78817c32`(구현자 변이 M68~M96), 병합 `3990bb084`. 사용자 지시(여덟째 답): 「이 방향으로 2b 닫고 병합하세요」(D10 58).

### 19.1 실행한 것(전부 `rtk proxy`, 잘리지 않은 출력)

- 병합한 트리에서 `go test -count=1 ./tools/a233-lane-paper-compare/` rc 0 · `go vet` rc 0 · `gofmt -l` 출력 없음. `internal/` · `cmd/` · `go.mod` · `go.sum` 변경 0.
- 기존 시험 파일 변경: `edgar_test.go` 17줄(계약이 바뀐 두 시험 — `not_mapped` → 매핑)뿐. KR 재무 필터 시험 파일 변경 0(`git diff --stat add227d83..f78817c32 -- '*_test.go'`).
- 비밀 스캔: 바뀐 파일 21 개(gz 는 풀어서)에서 OpenDART 키 · EDGAR 연락처(줄 · 토큰) 4 바늘 hits 0, 양성 대조군 4/4.
- 전체 시험 · `make lint` · gate 는 돌리지 않았다(요청 없음).

### 19.2 Manager 변이(구현자 스크립트와 별개 — 사본에서만, 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변, 사본 삭제)

12건: CAUGHT 11 · SURVIVED 1 · BUILD-FAIL 0.

| 변이 | 결과 | 잡은 시험 |
|---|---|---|
| e4 SIC 모양 검사 삭제 | CAUGHT | TestEdgarSubmissionsSIC |
| e8 값의 근거 개념(Basis)을 안 남김 | CAUGHT | TestEdgarFactsAAPL 외 2 |
| e10 납입자본 `not_used_us` 표기 누락 | CAUGHT | TestEdgarFactsAAPL · TestEdgarUSBalanceMappingAAPL |
| e11 `…CashPaid` 개념을 읽지 않음 | CAUGHT | TestEdgarDPSCashPaidSecondPriority |
| e14 재고를 기간 값(flow)으로 읽음 | CAUGHT | TestEdgarUSBalanceMappingAAPL · TestFinUSFromAAPLSample |
| e15 2순위 개념을 로드하지 않음 | CAUGHT | TestEdgarUSDerivedShapes |
| e17 유동자산 ↔ 유동부채 개념 뒤바꿈 | CAUGHT | TestEdgarUSBalanceMappingAAPL 외 2 |
| e18 자본총계 2순위를 지배주주 자본 칸에도 씀 | CAUGHT | TestEdgarUSDerivedShapes |
| e19 CashPaid 값이 있어도 버림 | CAUGHT | TestEdgarDPSCashPaidSecondPriority |
| e20 재고 접두 판정을 대소문자 무시로 | **SURVIVED** | — |
| k1 KR 입력의 납입자본을 읽지 않음(US 분기가 KR 로 샘) | CAUGHT | TestFinBasePasses |
| k2 KR 자본잠식 `<` 를 `<=` | CAUGHT | TestFinBoundaryTable · TestFinKRCapitalRuleUnchanged |

- e20 은 시험이 없다. us-gaap 개념 이름은 대문자로 시작하므로 소문자 `inventory…` 키가 실제 응답에 있을지는 재지 않았다. 재고 값은 지금 어느 판정에도 닿지 않는다(19.3).
- `FinEvaluate` US 분기는 Manager 변이를 따로 돌리지 않았다 — 구현자 M78~M94(17건, 전부 CAUGHT)와 겹치는 변이뿐이었고, 그 분기를 부르는 레인이 없다(19.3). KR 쪽 누수 둘(k1 · k2)만 따로 잤다.

### 19.3 부르는 레인이 없는 부분 — 구현 · 시험은 있으나 판정에 닿지 않음

- 재무 필터는 레인 B 규칙이고 레인 B 는 KR 전용이다(proposal 「레인 B 규칙」, `account_day.go` 가 US 레인 B 후보를 오류로 거부).
  그래서 `FinEvaluate` 의 US 분기(자본총계 ≤ 0 · SIC 6000~6999 적용 불가)와 EDGAR 의 유동자산 · 유동부채 · 재고 매핑은 **호출자가 0** 이다.
  US 입력은 부채비율 두 검사가 KSIC 업종 코드 결측으로 늘 보류라, 부른다 해도 통과할 수 없다(구현자 보고 · `TestFinUSFromAAPLSample` 은 전체 상태를 단언하지 않음).
- 판정에 닿는 것: 자본총계(레인 A 채점 4 — 부채총계 ÷ 자본총계), 주당 배당(채점 6), SIC(업종 2자리). `score.go` 가 읽는 값은 매출 · 영업이익 · 순이익 · 지배주주 자본 · 부채총계 · 자본총계 · 주당 배당뿐이다.
- 이 사실은 Manager 가 사람 결정(D10 47 · 54 · 55)을 받을 때 소비자를 확인하지 않아 뒤늦게 드러났다. 사용자에게 알리고 처분을 물은 뒤 「이 방향으로 닫고 병합」 답을 받았다(D10 58 — 「그대로」로 읽은 것은 Manager 해석).
- 리포트의 「적용 불가」 목록은 KR 단계의 재무 결과만 읽는다(`notApplicableLine` · `finRecorded`). US 재무 필터를 부르는 레인이 생기면 그때 US 도 읽게 해야 한다 — 지금은 US 재무 결과가 상태에 들어올 경로가 없어 고치지 않았다.

### 19.3.1 처분(아홉째 답, D10 61) — **구현 보류 — 호출자 없음, US 가치 레인 도입 시 재사용**

- D10 47(US 자본잠식 = 자본총계 ≤ 0) · 54(유동 구분 없음 → SIC 6000~6999 만 적용 불가, SIC 없음은 결측) · 55(재고 접두 규칙 중 재무 필터가 읽는 부분):
  **구현 보류 — 호출자 없음, US 가치 레인 도입 시 재사용.** 사람이 정한 규칙 자체는 유효하고, 구현 · 시험은 커밋 `3b182f8d0`(`finfilter.go` · `us_financial_test.go` 의 TestFin* · 변이 M78~M94)에 있다.
- `finfilter.go` 는 `add227d83` 내용으로 되돌린다(바이트 동일) — 재무 필터는 다시 KR 전용 함수다.
- EDGAR 매핑은 남는다: 자본총계(레인 A 채점 4) · 주당 배당(채점 6) · SIC(업종 2자리). 유동자산 · 유동부채 · 재고는 **기록만, 판정에 안 씀**.
- 빈도표(`analysis/measurements/edgar-concept-frequency-2026-12-07.txt`)는 그대로 둔다.
- 레인 A 채점 4번은 처음부터 부채총계 ÷ 자본총계의 절대 기준이고 KSIC 를 요구하지 않는다(D10 62). 「US 부채비율 늘 보류」 는 위 보류한 분기에만 해당했다.
- 되돌림 커밋 · 검증은 아래 20절에 적는다.

### 19.4 구현자가 정한 해석 · 보고한 것(코드 수정 없이 기록)

1. 2순위 개념은 1순위가 그 접수번호 · 기말에 `concept_absent` 일 때만 쓴다. 1순위의 충돌 · 기간 불일치는 2순위로 가리지 않고 결측이다(주당 배당도 같은 함수).
2. 재고 접두 판정은 회사 companyfacts 전체를 보고, 사실 0건인 키도 「있음」으로 센다 — 사용자 조건 「접두 개념은 있는데 값이 빈 경우도 결측」.
3. 이름이 `Inventory` 로 시작하지 않는 재고 개념(`RetailRelatedInventoryMerchandise` · `LIFOInventoryAmount` · `EnergyRelatedInventory…` 등)만 쓰는 회사는 재고가 0 이 된다 —
   D10 55 문구대로의 결과이고 당좌비율을 부풀리는 방향이다. 몇 곳인지는 재지 않았다(실호출 0). 재고가 판정에 닿게 되는 날 다시 봐야 한다.
4. US 자본총계 1순위(`StockholdersEquity`)는 비지배지분을 뺀 값이고 KR `ifrs-full_Equity` 는 포함한 값이다 — 두 시장의 부채비율 분모 기준이 다르다(US 쪽이 부채비율을 높게 읽는 방향).
5. 접두 판정 · SIC 는 판정일 시점이 아니라 받은 문서 전체를 본다(틀리면 결측 쪽).
6. 읽는 개념이 늘어, 새 개념 하나에 모양이 깨진 사실이 있으면 그 회사 companyfacts 해석 전체가 실패한다(fail-closed).
7. `Basis`(값을 읽은 개념) · `DPSBasis = cash_paid` 는 아직 리포트까지 가지 않는다 — 「지급 기준」 표시를 리포트 문구로 잇는 것은 배선 로트.
8. JPM companyfacts 표본이 없어 금융업 SIC 경로는 기계적으로 자른 파생 fixture 와 합성 입력으로만 시험했다.
9. 구현자 자체 리뷰는 축소판(핵심 검토 1 · 적대 1)이다 — specialist · QA 탐색 없음.

**Function Logic Map: not-applicable** — 고친 함수 넷(`FinEvaluate` · `parseEdgarFacts` · `edgarDPS` · `parseEdgarSubmissions`)이 든 `finfilter.go` · `edgar.go` 는 기준 커밋 `6a58cdd29` 에 없는 파일이다
(`git cat-file -e` 로 확인). 편집 전 · 후 AST 는 `analysis/ast-evidence/lot2b-us--*.{before,after}.ast.json` 에 있다(분기 수 FinEvaluate 56→69 · parseEdgarFacts 34→39 · edgarDPS 6→7 · parseEdgarSubmissions 13→14 — 구현자 측정).
변이 원장 · 다중 적대 리뷰: not-applicable(생산 diff 0 인 관측 도구 — 비례 원칙). 대신 구현자 변이 96 + Manager 변이 12.

### 19.5 남은 것

1. e20(접두 대소문자) 시험 없음 — 재고가 판정에 닿게 되면 닫는다.
2. 「지급 기준」 주당 배당 · 값의 근거 개념을 리포트로 잇기, US 부채비율 규칙(US 재무 필터를 쓰게 될 때)은 배선 로트 또는 그 뒤.
3. 18.5 의 1 · 3 · 4 · 5 는 그대로 남는다(2 는 이 절로 닫힘).

## 20. 재무 필터 US 분기 제거(D10 61) — Manager 검증(2026-12-07)

대상: 구현자 `acb82b058`, 병합 `3dc2a832a`. 간단한 되돌림이라 gstack 리뷰는 생략했다(사용자 운영 방식 「간단한 건 리뷰 할 필요 없음」).

- `git diff add227d83 3dc2a832a -- tools/a233-lane-paper-compare/finfilter.go` 출력 없음 — 재무 필터는 US 매핑 전과 바이트 동일하다(`FinInput.Market` · `SIC` · `FinResult.SIC` · `finSIC` · `finSICFinancial` 없음).
- 병합한 트리에서 `go test -count=1 ./tools/a233-lane-paper-compare/` rc 0(최상위 PASS 237 — 지운 시험 7 만큼 244 에서 줄어듦) · `go vet` rc 0 · `gofmt -l` 출력 없음. `internal/` · `cmd/` · `go.mod` · `go.sum` 변경 0.
- 지운 시험 7: TestFinSICFinancialBoundaries · TestFinUSCapitalImpairment · TestFinUSQuickRatio · TestFinMarketGuards · TestFinUSFromAAPLSample · TestFinKRCapitalRuleUnchanged · TestFinKRQuickRuleUnaffectedByUS.
  뒤 둘의 KR 단언은 `finfilter_test.go` 가 이미 고정한다고 구현자가 보고했다(행 번호 인용) — Manager 는 그 대조를 다시 하지 않았고, KR 필터 파일이 바이트 동일하다는 것으로 갈음한다.
- 구현자 변이: 재무 필터 US 분기 변이 16(M78~M81 · M83~M94)을 빼고 11회차 80/80 CAUGHT(구현자 측정). EDGAR 쪽 변이(M68~M77 · M82 · M95 · M96)와 19.2 의 Manager 변이 e4~e20 은 그대로 유효하다. 19.2 의 k1 · k2 는 대상 코드가 사라졌다.
- 남긴 것: EDGAR 매핑(자본총계 1·2순위 · 주당 배당 Declared → CashPaid · SIC) · 값의 근거(`Basis`). 유동자산 · 유동부채 · 재고는 `edgar.go` 주석에 「기록만, 판정에 안 씀」과 이유.
  SIC 주석은 Manager 가 고쳤다 — 구현자는 「판정에 안 씀」으로 적었으나 SIC 는 레인 A 의 업종 2자리(`rules_input.go` Sector, 배선 로트)에 쓰인다.
- US 채점 경로 고정(`TestEdgarFactsFeedExistingScore`, AAPL 표본 · 관측가 280): 항목 4 = 292455/112093(≈ 261%) → **0점**, 항목 6 = 1.06 ÷ 280 = 53/14000(≈ 0.38%) → **1점**.
  레인 A 채점 4번은 재무 필터 · KSIC 를 거치지 않는다(D10 62).
- 지운 산출물: `analysis/ast-evidence/lot2b-us--FinEvaluate.{before,after}.ast.json`(그 함수는 이제 고쳐지지 않음). 빈도표 · 표본 측정은 그대로.
- 부채비율 경계는 사람이 확정했다(D10 64): 100% 이하 2점 / 100% 초과 ~ 200% 이하 1점 / 200% 초과 0점. D5 문장과 `score.go` 주석을 그 문장으로 고쳤고(주석만 — 판정식 무변경, `git diff` 로 확인),
  경계 시험 `TestScoreLeverageTable`(1 → 2, 1.0001 → 1, 2 → 1, 2.0001 → 0, 자본총계 ≤ 0 → 0)은 이미 같은 표라 바꾸지 않았다.

## 21. 로트 1b(tasks 3.8 상태 디렉터리 · verify, 3.9 리포트) — Manager 독립 검증(2026-12-07)

대상: 구현자 `21879522f`(구현 + 자체 gstack 리뷰 수리) · `8316e23b3`(Manager 변이 생존 처분), 병합 `c9a7bd269`.

### 21.1 실행한 것(전부 `rtk proxy`, 잘리지 않은 출력)

- 병합한 트리에서 `go test -count=1 ./tools/a233-lane-paper-compare/` rc 0(최상위 PASS 276 · FAIL 0) · `go vet` rc 0 · `gofmt -l` 출력 없음. `internal/` · `cmd/` · `go.mod` · `go.sum` 변경 0.
- 새 파일 `state.go` · `verify.go` · `report.go` · `cli.go` 를 전부 읽고 design D8 · D9 · spec 「날짜 상태는 한 번만 쓰이고 다시 계산하면 같다」 · 「리포트는 한계를 먼저 쓴다」 · 「판정은 고정 문구와 청산 가드로만 낸다」 와 대조했다.
  판정 일정 시험표(`TestJudgmentSchedule`)는 spec 시나리오 넷(6주 · 8주 충분 · 8주 부족 → 10주 재판정 · 12주 판정 불가 → 14주 유지)을 그대로 담는다.
- 바뀐 기존 함수: `main`(main.go) 하나 — `cli` 로 넘기기만 한다.
- 전체 시험 · `make lint` · gate 는 돌리지 않았다(요청 없음).

### 21.2 Manager 변이(구현자 하네스 44건과 겹치지 않게 고름 — 사본에서만, 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변, 사본 삭제)

| 대상 | 변이 수 | CAUGHT | SURVIVED | 비고 |
|---|---|---|---|---|
| `21879522f` 1판 | 54 | 26 | 23 | BUILD-FAIL 5 — CAUGHT 로 세지 않고 2판에서 컴파일되는 모양으로 다시 |
| `21879522f` 2판 | 12 | 6 | 6 | CAUGHT 여섯 중 다섯은 1판 BUILD-FAIL 다섯을 컴파일되는 모양으로 다시 넣은 것 |
| `8316e23b3` 재실행 | 60(서로 다른 변이 — 1판 53 + 2판 12 − 겹침 5) | 57 | 3 | 생존 셋은 표시용(아래). 1판의 BUILD-FAIL 다섯은 이번에도 2판의 모양으로만 셈 |

- 첫 커밋 합계: 서로 다른 변이 61 중 CAUGHT 32 · SURVIVED 29. 코드 결함은 없었고 전부 「그 줄을 바꿔도 스위트가 초록」인 자리였다.
- 생존 29 의 처분(구현자 `8316e23b3`, Manager 가 같은 변이를 다시 넣어 확인): 시험으로 닫음 26 · 코드 삭제 1 · 표시용 3.
  - 상태 계층(q2~q15, 11건): 날 디렉터리의 모르는 항목 · 심링크 · 날짜 아닌 이름, 공급자가 다른 날 · 다른 시장 · 분봉 실린 신호 입력을 줌, 목록 밖 날 · 모르는 단계 · 마지막 쓴 날이 목록 밖, URL 모양 엔드포인트, `O_EXCL`.
  - 리포트(15건): 30% 경고의 분자(「20일선 아래·200일선 위」 코드만 — 다른 사유의 중립일을 섞어 고정), 지연 손절의 시장 귀속, 청산 판정 불가 일수, 기여의 배당, 수익률 분모(시드),
    `B − B-noavg` 총자산 · 수익률 차이 부호(양 · 음 둘 다), US 갭 판정 불가 일수, Form 4 군집 아님, 추정 오류 아님, `minute_invalid` 건수, 묵은 평가 가격(세는 경우 · 안 세는 경우 한 시험), 실적 미보유의 레인 구분, 「갈린 지점」의 둘 다 산 종목 제외.
  - 코드 삭제 1(r13b): `filterContribution` 의 적용 불가 조건이 파생 목록과 검사 상태를 OR 하던 것을 검사 상태 하나로 줄였다(같은 판정의 출처가 둘이었음).
  - **표시용 — 사용자 결정, 시험 없음** 3(r19 · r19b · r42, D10 60): 레인 A 익절 평균 보유일(전체 · -40% 묶음). 값이 없으면 「—」. 재실행에서도 SURVIVED 인 것이 맞다.
- 사용자가 지정한 다섯(D10 59 — 묵은 평가 가격 · `B − B-noavg` 총자산 차이 부호 · `minute_invalid` 건수 · 실적 미보유 레인 구분 · 둘 다 산 종목 제외)은 재실행에서 전부 CAUGHT.
  「실적 미보유 레인 구분」 시험은 손으로 만든 신호 입력으로만 닿는다 — 지금 생산 경로에서 레인 B 는 그 사유를 낼 수 없다(구현자 보고). 사용자 결정대로 시험으로 닫았다.

### 21.3 구현자 자체 리뷰가 찾아 고친 것(구현자 보고 — Manager 는 수리를 되돌리는 변이 F1~F15 가 CAUGHT 인 것만 확인)

1. 판정 주수를 `--as-of` 까지 세어, 상태가 3주뿐이어도 8주 판정이 났다 → 상태가 있는 시장들의 마지막 날 중 가장 이른 날까지만 센다(뒤처진 시장이 메워진 뒤 N 이 바뀌는 것도 같이 막음).
2. 신호 4 · 8주 수익이 목표일 전에 끊긴 묵은 종가를 썼다 → 목표일 이후 단계의, 목표일 이하 마지막 거래일 봉만.
3. 일봉 하나의 결함이 리포트 전체를 실패시켰다 → 날짜를 먼저 거르고, 보유가 끝난 종목은 칸에만 적는다.
4. 상태 없는 시장이 0 으로 찍혔다 → 「이 기간 기록 없음」. 「상태 없는 거래일」 은 거래일 목록이 기준일까지 안 닿으면 「셀 수 없음」.
5. 레인 B 필터 기여 · 「갈린 지점」 사유를 기간 마지막 값으로 덮었다 → 그 매수 주문을 낸 신호 단계의 값.
6. 심링크 `days/<시장>` · 단계 파일을 따라 읽었다 → Lstat 로 거부. CLI 의 빈 `--state` 가 실제 상태 루트로 떨어졌다 → rc 2.

### 21.4 Manager 가 읽으며 본 것 · 남은 위험

1. **`verify` 의 한계**: 마지막 날(또는 마지막 단계 · 한 시장 전체)을 통째로 지우면 잡지 못한다 — 뒤에서 참조하는 단계가 없다. 가운데 날 삭제 · 순서 바뀜 · 1바이트 변조는 잡는다.
2. **`report` 는 `verify` 를 돌리지 않는다** — 저장된 `accounts.json` 을 믿는다. runbook(5.1)에 「report 전에 verify」 를 넣는다.
3. **「외부 호출 0」 시험의 범위**: `TestOfflineFilesTouchNoClockNetworkOrClient` 는 네 파일의 import 와 금지 이름 다섯만 본다. 다른 파일의 헬퍼를 거치는 경로는 시험 범위 밖이다.
   실측(`21879522f`): 비시험 코드 전체에서 `time.Now` 류 0건, 네트워크 import 는 공식 어댑터 파일뿐이었다. 병합 뒤에는 공시 클라이언트 파일이 더 있다 — `run` 을 배선하는 로트에서
   「네트워크를 import 하는 파일의 최상위 이름을 `Verify` · `Report` 가 닿는 함수가 참조하지 않는다」 로 범위를 올린다.
4. 공급 기록(`fin_results` · `shares_missing` · `earnings` · `form4` 등)은 하루라도 non-null 이면 기간 전체가 「기록됨」으로 보인다(부분 커버리지 미표시). 공급자를 붙이는 배선 로트에서 다시 본다.
5. 리포트의 「적용 불가」 목록은 KR 단계만 읽는다 — 재무 필터가 KR 전용이라 지금은 맞다(D10 61). 목록은 `FinResult.NotApplicable` 을, 항목별 기여는 검사 상태를 읽는다(전자는 후자의 파생).
6. `laneATakeProfit` 의 보유 거래일은 마지막 단계 입력의 거래일 목록으로 센다 — 그 목록이 매수일까지 거슬러 닿는지는 공급자 모양에 달렸다(표시용 수치).
7. 상태에 코드 · 규칙 판 표시가 없다 — 계산 규칙을 바꾸면 옛 단계는 `verify` 가 영구히 실패한다. 관측 시작(5.2) 뒤 규칙을 바꾸게 되면 그때 결정한다.
8. `Run` 은 이전 원장을 디스크의 마지막 `accounts.json` 에서 읽고 그것을 다시 검증하지 않는다. 동시 실행 잠금은 없다 — 같은 단계를 두 실행이 쓰면 rename 이 한쪽만 통과시키고 진 쪽은 오류로 멈춘다(읽어서 확인, 시험 없음).
9. 일봉(후보 전체)을 단계마다 메모리에 든다 — 실제 공급자 모양에서의 크기는 배선 로트에서 잰다.
10. 구현자 리뷰는 gstack 전문 5 · 적대 · Red Team 까지이고 Codex 외부 리뷰는 없다 — archive · main 병합 전 1회가 남아 있다.

**Function Logic Map: not-applicable** — 바뀐 기존 함수 `main` 이 든 `main.go` 는 기준 커밋 `6a58cdd29` 에 없는 파일이다. 변이 원장 · 다중 적대 리뷰: not-applicable(생산 diff 0 인 관측 도구 — 비례 원칙). 대신 구현자 변이 70 + Manager 변이 61.

### 21.5 tasks

- 3.8 · 3.9 체크. `run` 명령의 배선(공급자 = 공식 API · 공시)은 3.10 배선 로트, `self-test` 는 3.12.

## 22. 열린 task 격차 감사와 배선 로트 분할(2026-12-07, HEAD `afbacf0f4` 기준 읽기 전용 감사 → 병합 뒤 `4a5d931c7`)

방법: Opus 에이전트의 읽기 전용 감사(쓰기 · 커밋 · 실호출 0, `go/types` 로 비시험 파일의 사용처 0 인 객체 52 개 열거, 고른 시험 묶음 PASS 54 · FAIL 0).
Manager 가 아래 「대조」 칸의 항목을 코드에서 직접 다시 읽었다. 나머지는 감사 보고 그대로이며 **Manager 미대조**다.

### 22.1 task 처분
| task | 판단 | 근거 |
|---|---|---|
| 3.2 | 미체크 | 계산 · 경계 시험은 있음. D10 45 「전환사채 포함 → 보류」가 재무 필터에 닿지 않음(`DartCBList.Held` 를 읽는 곳 0, `FinInput` 에 실을 자리 없음) → W3 |
| 3.3 | 미체크 | 총점 정확히 8 경계 행 없음(7 · 9 만) + `ScoreEvaluate` · `EarnEstimate` 호출자 0 → W2 |
| 3.5 · 3.6 | 미체크(감사는 「체크 가능」) | §16 의 「통합 로트의 물타기 · 갭 통합 시험과 함께」가 남음 — W1 의 `run` 끝단 시험 뒤에 체크 |
| 3.6.3 | 미체크 | 배당 달력 쓰기 코드 0(`dividendCalendarFromDisclosure` 호출자 0), 날짜 미상 배당이 리포트 「배당 미반영」 집계에서 빠짐 → W3 |
| 3.7 | 미체크 | Form 4 켬/끔 비교가 타입 트리 · AST 검사뿐(행동 시험 없음). 비교 대상은 Ledger · Trades · Events(`accounts.json` 은 `InputsSHA256` 때문에 바이트가 다름) → W2 |
| 3.10 · 3.10.1 · 3.11 | 미체크 | `run` 미배선 → W1 |
| 3.12 · 3.13 | 코드 없음 | `cli.go` 가 `self-test` 를 거부하는 분기만 |

### 22.2 감사가 보고한 설계 빈칸과 처분
| # | 내용 | Manager 대조 | 처분 |
|---|---|---|---|
| 1 | `ValRecord.Upside` 는 분수 표기(`up.RatString()`), `CandidateB.Upside` 는 10진만 받음(`signedDecimal`) | 확인 — `valuation.go:406` · `rules.go:169` · `laneb.go:116` | W3: 입력이 정확한 유리수 표기를 받게 함(10진 반올림으로 50% 경계가 뒤집히지 않게) |
| 2 | `Supplier(day, stage)` 에 직전 원장이 없음 | 확인 — `state.go:66` · `:372-395` | design D12: `prev` 를 넘김(W1) |
| 3 | 응답 SHA-256 · 조회 시각을 꺼낼 길 없음 | 확인 — `official.WithHTTPClient` 있음(`internal/official/client.go:75`) | design D12: RoundTripper(W1) |
| 4 | D10 50(가격 통과 종목에만 공시 호출)과 D6 (a) 업종 평균(비교 기업 재무 필요)이 부딪힘, 비교 집합 정의 없음 | 확인 — design 235행 · 493행, `FinInput.Peers` | **사람 결정 대기**(W3 선행) |
| 5 | 공시 문서 캐시 없음, 정기보고서 목록 조회 없음 | 확인(캐시) — `disclosure_http.go:5` 주석 「캐시(design 이 요구하지 않음)」는 D10 50 과 어긋남. 목록 조회는 미대조 | W2 · W3 |
| 6 | 날짜 미상 배당이 「배당 미반영」 집계에 안 잡힘, 시장별 분리 없음 | 미대조 | W3 |
| 7 | 논리 손절(`CandidateB.LogicStop`)을 만드는 코드 0 — nil 이면 레인 B 는 매수하지 않음 | 확인 — `laneb.go:109 · 122 · 161 · 228`, proposal 112~113행 | **사람 결정 대기**(정의 확인 · 감사의견 출처) |
| 8 | 감사의견 공시 조회 메서드 없음(D3 65행) | 확인 — design 65행, 표본 없음 | **사람 결정 대기**(실호출 표본 승인 또는 보류) |
| 9 | `StockDetail` 에 가격이 없어 순위용 시가총액에 전 종목 가격이 필요 | Manager 발견 — `listed_stocks_reads.go` `StockDetail` | design D12: 순위는 `Prices` 현재가, 값은 D 종가로 재계산 |

### 22.3 한 일
- origin/main(`ce5b4ed3b`, a235) → a233 병합 `4a5d931c7`: `git merge-tree` 사전 계산 충돌 0, 병합 뒤 `go vet` rc 0 · 도구 패키지 PASS 276 · FAIL 0 ·
  `internal/official` 의 a235 시험 ok. `internal/ cmd/ go.mod go.sum` 의 origin/main 대비 diff 0.
- design D12 추가(`b9c30cd8a`). W1 을 Opus 구현 에이전트에 위임(브랜치 `feat/a233-w1-run-base`).
- 미실행: 전체 시험 · `make gate` · `make lint`(비례 원칙 — 요청 없음).

## 23. S1 — OpenDART 감사의견 표본 3회 · 해석기(D10 67) — Manager 확인(2026-12-07, 커밋 `00ecb6670` → 병합 `4bb8fee5d`)

- 호출: OpenDART 3회(dart-13 삼성전자 2025 사업 · dart-14 태영건설 2023 사업 · dart-15 삼성전자 2026 반기), 전부 HTTP 200 · status 000, 재시도 0, 누계 16/16.
  기록: `analysis/measurements/audit-opinion-samples-2026-12-07.txt`. 엔드포인트는 호출 전 공개 개발가이드로 확인(`/api/accnutAdtorNmNdAdtOpinion.json`).
- **비적정 의견의 실모양은 표본에 나오지 않았다.** 관측한 의견 문자열은 「적정의견」 · 「적정」 둘뿐. 태영건설 2023 도 당기 「적정」(받은 것은 2024-09-27 접수본,
  강조사항 「상장폐지사유발생 · 공동관리절차 개시 · 재무제표 재작성 · 회계정책의 변경」). API 가 최초 접수본과 정정본 중 무엇을 주는지는 이 1회로 확인하지 못했다.
  반기보고서는 당기 행에 `adt_opinion` 키 자체가 없다 — 당기 의견은 사업보고서에서만 읽힌다.
- 해석기(`opendart_audit.go`)는 그 두 문자열만 「적정」으로 인정하고 그 밖(모르는 문자열 · 빈 값 · 키 없음 · 행 없음 · 당기 행 없음)은 사유를 단 「확인 불가」다.
  「부적정」 판정은 없다(한정 · 부적정 · 의견거절의 실제 표기를 모름 — 파생 fixture 로만 시험).
- **판정 편입 0**(사람 지시 「판정 편입은 표본 확인 다음에」): 논리 손절 · 재무 필터 · `CandidateB` 어디에도 연결하지 않았다. 리포트 「감사의견 미반영」 표기를 유지한다(W3 에서 문구 추가).
  편입하려면: 비적정 실응답 표본(새 승인) + 「확인 불가」의 처리 · 볼 보고서에 대한 사람 결정.
- Manager 확인: 커밋된 16 파일(gz 3 해제 포함 19 뷰)에서 OpenDART 키 · EDGAR 연락처 0건(양성 대조군 통과) · `crtfc_key=` 0건 · 커밋 메시지 0건.
  `go vet` rc 0 · 도구 패키지 PASS 282 · FAIL 0(Manager 재실행). `internal/ cmd/ go.mod go.sum` 변경 0. 구현자 손 변이 13 중 CAUGHT 12 · BUILD-FAIL 1(다른 모양으로 다시 재서 CAUGHT).
  Manager 독립 변이 · gstack 리뷰: `not-applicable`(판정에 닿지 않는 해석기 · 간단한 로트 — 편입 로트에서 수행).

## 24. S2 — OpenDART 전환사채권 발행결정 표본 2회 · 해석기(D10 66 · 69) — Manager 확인(2026-12-07, 커밋 `575bb4ddc`)

- 호출: OpenDART 2회(dart-16 엘앤에프 066970 · dart-17 삼성전자, 기간 2025-12-07~2026-12-07), HTTP 200 둘 다. dart-16 status 000 · 5건, dart-17 status 013(list 키 없음).
  재시도 0, 누계 18/18. 기록: `analysis/measurements/cb-decision-samples-2026-12-07.txt`. 엔드포인트는 호출 전 공개 개발가이드로 확인(`/api/cvbdIsDecsn.json`, 권면총액 `bd_fta` 라벨 「(원)」).
- 관측한 규모 모양: `bd_fta` 5건 모두 세 자리 쉼표 양의 정수 문자열. 해외 발행 1건은 `bd_fta` 에 원화 값이 이미 있고 `ovis_fta`(외화) · `ovis_fta_crn` · `ovis_ster`(기준환율)가 따로 온다 —
  기준환율 × 외화(2,668억)가 공시 원화 값(2,667.4억)과 달라 **도구가 환산하면 공시 값과 어긋난다**(환산하지 않고 `bd_fta` 를 씀). 응답에 접수일 필드는 없다(결정일 `bddd` 는 한글 날짜 표기).
- **목록 조회와 맞추는 키는 `rcept_no` 이지만 정정본만 맞는다**: 목록 표본(dart-08)의 엘앤에프 원 공시 20261201000440 과 `[기재정정]` 20261202000450 중 발행결정 응답에는 450 만 있다.
  목록의 접수번호마다 규모를 찾으면 원 공시 쪽은 「규모 미상」이 된다 — 1쌍으로만 확인(시험 `TestDartCBFilingIDMatchesListAmendmentOnly`). W3 은 회사별 발행결정 응답을 규모의 정본으로 삼는다(아래).
- 해석기(`opendart_cb.go`, 호출자 0): 건마다 접수번호 · 결정일 원문 · 회차 · 권면총액 원문과 정확한 정수 값. 표본 모양 밖이면 사유를 단 「규모 미상」(0 채움 없음).
  `dartCBFaceToEquity` 는 `big.Rat` 비율만 내고 문턱 비교는 없다(자기자본 결측 · 0 이하면 비율 없음 + 사유).
- **Manager 판단**: (1) 해외 발행분도 `bd_fta`(공시된 원화 권면총액)를 규모로 쓴다 — 가이드 라벨과 표본 대조가 근거이고 도구 환산은 0. 원화 값이 없고 외화만 있으면 「규모 미상」.
  (2) 013 은 그 회사 · 기간의 발행결정 0건으로 읽는다 — 단 목록에 그 종목의 CB 공시가 있는데 발행결정이 013 이면 어긋남이므로 「규모 미상」으로 두고 건수는 목록 쪽을 따른다(느슨해지는 쪽으로 풀지 않음, D10 45 와 같은 방향).
  (3) W3 의 호출: 목록에서 CB 공시가 잡힌 종목에만 `cvbdIsDecsn` 1회(그 밖 종목 0회).
- **판정 편입 0**. 미관측: 「-」 · 빈 값 · 원화 값 없는 해외 건의 실모양(파생 fixture 로만 시험), 표본은 회사 1곳 · 5건.
- Manager 확인: 13 파일(gz 2 해제 포함 15 뷰)에서 OpenDART 키 · EDGAR 연락처 0건(양성 대조군 통과) · `crtfc_key=` 0건 · 커밋 메시지 0건. `go vet` rc 0 · 도구 패키지 PASS 288 · FAIL 0(Manager 재실행).
  `internal/ cmd/ go.mod go.sum` 변경 0. 구현자 손 변이 16 중 CAUGHT 15 · BUILD-FAIL 1(다른 모양으로 다시 재서 CAUGHT). Manager 독립 변이 · gstack 리뷰: `not-applicable`(판정 미편입 해석기 — W3 편입 로트에서 수행).

## 25. W1 — `run` 기반 배선(tasks 3.10.1 · 3.5 통합 시험, design D12) — Manager 독립 검증(2026-12-07, 커밋 `59d027f35` · 수리 `dfa3d5f75` → 병합 `c2fa8331e`)

- 범위: 공식 API 공급자(`supply_official.go`) · 후보군(`universe.go`) · 응답 해시 기록(`source_record.go`) · `run` 명령(`run_cmd.go`) · 상태 입력의 후보군 기록(`state.go`) ·
  리포트 두 줄(`report.go`) · 시험. `internal/ cmd/ go.mod go.sum` 의 origin/main 대비 diff 0(병합 뒤 Manager 확인). `run` 은 공시 조립(W2 · W3)이 끼워지기 전까지 **거부된다**.
- Manager 재실행(잘리지 않은 출력): 수리 커밋 `go vet` rc 0 · 도구 패키지 최상위 PASS 310 · FAIL 0(하위 227). 병합 뒤 `go vet` rc 0 · PASS 316 · FAIL 0(S2 시험이 더해짐).
  미실행: 전체 시험 · `make lint` · `make gate`(비례 원칙 — 요청 없음).
- **Manager 독립 변이**(사본에서, 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변, 사본 삭제 확인. 빌드 실패는 CAUGHT 로 세지 않고 컴파일되는 모양으로 다시 잼):
  - 1차(`59d027f35`): 서로 다른 변이 40 — CAUGHT 36 · SURVIVED 4. 생존 넷: 분봉 첫 이름표 +1분(s7) · 지수 일봉 `d < day`(s10) · US 이어 쓰기의 날짜 조건(r2) · 실패 메시지의 HTTP 시도 줄(r14).
    수리 `dfa3d5f75` 가 s7 · r2 · r14 를 시험으로 닫았고 s10 은 **방어용, 도달 경로 없음**(어댑터 `Daily` 가 `AsOf` 뒤 봉을 이미 버림 — 코드 주석에 근거).
  - 2차(`dfa3d5f75` 의 새 가드 37): CAUGHT 35 · SURVIVED 2.
    - r5b(US 이어 쓰기에서 「마지막 단계가 체결」 조건 삭제): 마지막 단계가 그날 신호이면 바로 뒤의 다시 쓰기 거부가 같은 입력을 거절한다 — 결과(거부 · 쓰기 0)는 같고 오류 문구의
      단계 이름만 다르다. 그 뒤 가드는 변이 r3b 로 따로 고정돼 있다. 처분: 그대로 둠.
    - r6(실패 메시지에 `(HTTP attempts N)` 를 안 붙임): 성공 쪽 출력 줄(`run: HTTP 시도 N / 상한`)은 시험이 고정하지만 **실패 쪽 접미는 단언이 없다.** 판정에 닿지 않는 진단 문구다.
      처분: W2a 에서 상한 시험에 단언 한 줄을 더한다(그때까지 미고정).
  - 2차가 잡은 것: 시각 하한(지난 날 갈래 · KR 20:00 ± 1분 · 같은 시각 허용 · 검사 삭제 · 체결 하한을 자정으로 · KR 동시호가 1분) 13/13, 공시 미배선 거부 4/4, 다시 쓰기 · 체결 없는 신호 거부 5/5,
    조회 시각(자정으로 적음 · UTC 누락 · 다시 쓴 날 덮어씀) 3/3, 리포트 두 줄 · 순위 근거 문장 8/8, 상한 안내 3/3, 조립기 전달 1/1.
  - 변이 원장 · 다중 적대 리뷰 · FLM: `not-applicable`(High-risk 경로 아님, 새 파일만 — gate ⑤ 가 보는 change base `6a58cdd29` 의 기존 함수 본문 편집 0). 구현자 gstack 리뷰 1회(미해결 0, 자동 수리 6 · 건너뜀 6).
- **Manager 가 받아들인 구현자 해석**(사람 지시 아님): 지난 날(메우기) 단계의 시각 하한은 실행 날짜 D 의 현지 자정 / US 신호 하한 = D 정규장 마지막 이름표 /
  상한 · 일시 실패는 그 단계를 쓰지 않음(D12) / 조회 시각은 후보군을 짠 뒤의 주입 시계(UTC) / 리포트는 `fetched_at` 을 못 읽으면 전체 실패(건너뛰지 않음) /
  다시 쓰기 순서 판정을 클라이언트를 열기 전에 한 번 더 둠(Run 의 판정도 그대로 — 열기 전 것은 호출 절약용).
- **task 체크**: 3.10.1(메서드 집합 리터럴 · `Symbol` 키 · 발행주식수 결측 제외와 수) · 3.5(레인 B 레그 · 물타기가 `run` 끝단 통합 시험 `TestRunKRLaneBAveragingAcrossDays` 로 돎).
  **체크하지 않은 것**: 3.6(통합 시험이 분봉 빈 날의 청산 판정 불가는 보지만 **갭 조건**은 `run` 끝단에서 돌지 않음 → 레인 A 가 켜지는 W2b) · 3.10 · 3.11(공시 쪽 `run` 배선 전 → W2a 이후).
- **이 검증 뒤 Manager 가 정한 것**(design 「D12 추가」): KR 종목 일봉 520봉(통합 시험이 월~목 달력으로 피해 간 「250봉 대 52주」 문제 — W3 에서 고침) · 시각 하한의 여유는 코드가 아니라
  runbook 타이머 시각 · US 실적 구간의 미래 거래일은 달력 `nextBusinessDay` 를 이어 받음(미래 날짜 조회는 미실측) · 가격 선판정 사유는 `price_screened` 기록 · W2a → W2b → W3 순서.
- **남은 위험**: (1) 하한 직후 몇 초 안의 수동 실행은 덜 게시된 봉을 굳힐 수 있다(코드 가드 없음 — runbook). (2) 하한은 호스트 시계를 믿는다. (3) US 일봉에 확장시간이 섞이는지 미실측(5.2).
  (4) NYSE · NASDAQ 목록에 같은 종목 코드가 겹치면 US 후보군 전체가 「확인 불가」(5.2 에서 잼). (5) 429 간격 조절 · 재시도 없음(5.2 측정 뒤). (6) 지난 날을 메우면 후보군 순위가 실행 시점
  목록 · 현재가로 매겨짐(리포트가 건수를 냄). (7) 외부 리뷰(Codex) 1회는 archive · main 병합 전에 남아 있음. (8) 실 API 호출 0 — 실응답과의 일치는 5.2 전까지 미확인.

## 26. W2a — 레인 A 공시 조립 · 문서 캐시 · `laneACheck` 판정 순서(design D12 추가 · D10 70) — Manager 독립 검증(2026-12-07, 커밋 `eb8339e9f` → 병합 `f9aa09349`)

- 범위: 28 파일. 새 파일 `assemble_lanea.go`(가격 선판정 · KR/US 레인 A 채점 조립) · `disclosure_cache.go`(공시 세션 + 문서 캐시) · 시험 셋, 고친 파일 `lanea.go`(`laneACheck` 만) ·
  `state.go` · `supply_official.go` · `run_cmd.go` · `report.go` · `cli.go` · 시험 다섯 · clean 골든 하나. `internal/ cmd/ go.mod go.sum` 의 origin/main 대비 diff 0.
  `Lanes()` 는 (false, false) 그대로 — `run` 은 계속 **거부된다**. 실 API 호출 0. 커밋된 28 파일에 OpenDART 키 · EDGAR 연락처 0건, `crtfc_key=<값>` 0건(Manager 스캔).
- Manager 재실행(잘리지 않은 출력): `eb8339e9f` 에서 `go vet` rc 0 · 최상위 PASS 343 · FAIL 0 · SKIP 0(하위 PASS 259). 병합 뒤 `f9aa09349` 에서 `go vet` rc 0 · PASS 343 · FAIL 0.
  미실행: 전체 시험 · `make lint` · `make gate`(비례 원칙 — 요청 없음).
- **사람 결정 D10 70 의 세 줄 확인**:
  - ① 둘 다 걸리는 후보는 결과가 같고 사유만 가격: `TestLaneAPriceReasonWinsWithoutChangingTrades` 가 그 후보가 있을 때와 없을 때의 원장 · 체결 · 사건 동일(주문이 실제로 생기는 날) ·
    그 후보 주문 0 · 사유 = 가격 사유를 `history_short` · `no_entry_setup` · `near_resistance` 에 대해 단언한다. **일봉 결측 계열 셋(`daily_missing` · `daily_bar_missing` · `daily_invalid`)은
    이 시험에 없다**(등가 시험 `TestLaneAPriceScreenEquivalence` 는 여섯 사유를 다 보지만 계좌까지 돌리지는 않음) → W2b 에서 행을 더한다.
  - ② 가격 통과 + 공시 없음은 `input_missing`: `TestLaneAPricePassDisclosureMissingIsInputMissing` 이 항목 2 · 3 · 4 · 6 · 업종 · 시가총액 각각과 전부 nil 을 단언(만점 후보 통과 대조군 포함).
  - ③ 가격 탈락 후보의 공시 호출 0: `TestAssembleLaneAKR` · `TestRunKRLaneAEndToEnd` 가 가격 탈락 종목의 법인코드로 간 요청 0 을 단언.
  - 전후 대조(`analysis/measurements/w2a-laneacheck-order-ab.txt`): 평가 234건 · 통과 변화 0 · 사유 변화 28건(전부 `input_missing` → 가격 사유).
    재생성된 clean 골든은 Manager 가 구조 대조: 원장 세 시장 동일, 바뀐 것은 가격 탈락 신호 기록의 `item7` · `total` 12 필드가 빠진 것뿐(사유 `no_entry_setup` 그대로).
    `price_screened` 기록 · 리포트 줄은 만들지 않았다(D10 70 에서 폐기).
- **Manager 독립 변이**(사본에서, 무변이 대조군 전후 GREEN, 원본 sha · HEAD 불변, 사본 삭제 확인. 빌드 실패 둘은 컴파일되는 모양으로 다시 재서 둘 다 CAUGHT):
  서로 다른 변이 68 — **CAUGHT 60 · SURVIVED 8 · BUILD-FAIL 0**.
  - 잡힌 것: 판정 순서 5/5(공시 결측 검사를 일부만 가격 앞으로 옮긴 셋 포함) · 가격 선판정 3/3 · KR 최신 보고서 찾기 · as-of · 배당 연도 · 일시/결정 구분 등 조립 13 ·
    캐시(고정 이름 · 013 날짜 이름 · 이름 대조 · 비밀 본문 · 정리 · 심링크 · 걸쇠 · 키 구성 · 날마다 문서 · 상한) 24 · `run` 인자와 실패 문구 10/10(W1 이월 r6 「HTTP attempts」 접미 포함) ·
    공급자 2 · 리포트 3/3.
  - 생존 8 — 코드는 읽어서 맞음을 확인했다. **하나는 채점 값 검증 누락, 일곱은 시험 누락**(사람 구분 D10 71):
    - **a13 — 채점 값 검증 누락(시험 누락으로 뭉뚱그리지 않음)**: KR 관측가(`ObservedPrice`)를 종가 대신 1 로 바꿔도 통과한다. KR 조립 시험이 채점 「상태」(채점됨 · nil 아님)만 보고
      **점수 값을 숫자로 보지 않기** 때문이고, 그대로 두면 채점에 닿는 다른 입력에도 같은 자리가 열려 있다(US 쪽 a14 는 값 단언이 있어 잡힘). W2b 요구: KR 채점 시험은 점수 값을
      숫자로 단언하고, 관측가를 다른 값으로 바꾼 변이가 잡히는지 실제로 돌려 확인한다. Manager 가 W2b 검증에서 같은 변이를 다시 돌린다.
    - c18 US companyfacts 를 캐시 바이트에서 다시 풀 때 판정일을 안 넘겨도 통과 — US as-of 경계가 세션 경유로는 시험되지 않는다(KR 은 `TestAssembleLaneAKRAsOfBoundary` 가 잡음).
    - a4 배당 접수일 「당일 포함」 경계(`>` → `>=`) · a9 필요 보고서의 결정적 실패 사유가 버려짐 · a3 가격 통과 0건일 때 `lane_a_scores` 가 nil(기록 없음) 대 빈 목록(0건) ·
      a22 결측 사유 정렬 · c6 캐시 항목 조회 시각 모양 검사 · s1 공식 API 인증 실패 뒤 공시 호출 건너뛰기(일시 실패 쪽 s1b 만 시험 있음).
  - 변이 원장 · 다중 적대 리뷰 · FLM: `not-applicable`(High-risk 경로 아님. `lanea.go` 를 포함한 도구 파일 전부가 이 change 에서 새로 만든 파일 — gate ⑤ 가 보는 change base
    `6a58cdd29` 의 기존 함수 본문 편집 0). 구현자 gstack 리뷰 1회(전문가 5 + 적대 1 + 레드팀 1, 수리 뒤 재리뷰 패스는 안 돌림) · 구현자 자기 변이 34(CAUGHT 33 · SURVIVED 1 —
    캐시 파일 읽기 상한 삭제, 행동 동등으로 수용).
- **구현자 RED 의 한계**: RED 는 빌드 실패로만 확인됐다(단언 실패 아님). 대신 구현자 · Manager 변이가 가드별로 시험이 실패함을 보였다. W2b 지시서에는 단언 실패 RED 를 요구했다.
- **이 검증 뒤 정해진 것**: Manager 기본값 셋(비 JSON 200 · KR 체결 회차 · Form 4 대상)을 보고했고 **사람이 D10 71 로 답했다** — 비 JSON 은 「단계 미기록」 이 아니라 문서 단위 재시도 3회 뒤
  그 문서만 결측 + 사유 「응답 형식 오류」 + 리포트 건수, KR 체결 회차는 승인 + 리포트 「공시 없이 집행」, Form 4 대상은 승인 + design 호출 표 정정. 덧붙여 **캐시 만료를 지금 넣음**
  (정기보고서 · 배당 24시간, 기업개황 30일 — W2a 의 「만료 없는 고정 이름」 폐기). 전부 W2b 가 구현한다(design D10 71 · 「D12 추가 2」).
- **task 체크**: 없음. 3.3(US 실적 구간 · 총점 8 경계 남음) · 3.10(Form 4 · 레인 B 문서 남음) · 3.11(공시 `run` 배선의 비밀 누출 시험은 생겼으나 실적 · Form 4 경로 남음)은 W2b 뒤에 다시 본다.
- **남은 위험**: (1) W2a 코드의 고정 이름 캐시에는 만료가 없다 — D10 71 로 W2b 가 만료(재무 · 배당 24시간, 기업개황 30일)를 넣는다. 24시간을 문자 그대로 두면 매일 같은 시각 실행에서 최대 약 48시간 묵을 수 있어, 사람이 D10 72 로 재무 · 배당을 「단계 날짜가 바뀌면 만료」 로 바꿨다. (2) KR 재무는 연결(CFS)만 요청 — 별도 재무만 있는 회사는
  `no_periodic_report` 결측. (3) 접수는 됐는데 재무 API 반영이 늦으면 옛 보고서를 최신으로 채점한다(기록의 `latest` 로 추적 가능, 5.2 에서 잼). (4) 공시 호출 상한은 실행 단위 —
  하루 여러 번 돌리면 OpenDART 일일 한도를 합산하지 않는다(runbook). (5) 캐시 디렉터리 소유자 · 권한 검사 없음(새로 만들 때만 0700) — 같은 사용자로 쓸 수 있는 쪽은 재무 값을 심을 수 있고
  `verify` 는 캐시를 읽지 않아 못 잡는다(`inputs.json` 의 해시는 쓴 바이트를 기록). (6) Toss US 티커와 EDGAR 티커 표기 차이(예: BRK.B)는 조용히 `cik_absent` — 5.2 측정.
  (7) 013 본문 · corpCode 실크기 · 정정공시 접수번호 · 단계당 호출 수는 실측 없음(5.2). (8) 외부 리뷰(Codex) 1회는 archive · main 병합 전에 남아 있음. (9) 실 API 호출 0.

## 27. S3 — 감사의견 비적정 표기 표본 4회 · 해석기 판정 세 갈래(D10 73) — Manager 확인(2026-12-07, 커밋 `84d195c00` → 병합 `86e0195f1`)

- 호출: OpenDART 감사의견 조회 4회(승인 5회 중 — 사람 2026-12-07 열여섯째 답), 전부 HTTP 200 · status 000, 재시도 0 · 실패 0 · 멈춤 조건 0. 누계 22/23(남은 1회는 쓰지 않음 —
  확신 있는 다섯째 대상이 없었음). 다른 OpenDART 조회 · EDGAR · 토스 공식 API 0회. 기록: `analysis/measurements/audit-opinion-nonclean-samples-2026-12-07.txt`.
- **관측한 당기 비적정 표기**(Manager 가 fixture 원문에서 직접 읽음):
  dart-18 KG모빌리티 2020 `'의견거절'`(접수 20210323000883) · dart-19 아이에이치큐 2023 `'(별도)의견거절\n\n우리는 …'`(의견 칸에 감사보고서 문단이 통째로, 별도 · 연결 두 문단, 접수 20240313001724) ·
  dart-20 다이나믹디자인 2024 `'한정의견'`(당기 행 둘, 접수 20250321001537) · dart-21 다이나믹디자인 2025 `'한정의견'`(당기 행 둘, 전기 행도 `'한정의견'`, 접수 20260323001749).
  **「부적정」은 미관측**(재무제표 부적정 상장사를 공개 보도에서 특정하지 못해 부르지 않음). 「비적정」 낱말 · 「한정」 단독 · 띄어 쓴 「의견 거절」 「적정 의견」도 실표본에는 없고 합성 시험뿐이다. 못 본 것이지 없는 것이 아니다.
- 정확 일치가 새는 실례를 표본이 보여 줬다: dart-19 당기는 7,022 B 문단이고, 전기 행 문단에는 「적정성」이 들어 있다 — 「적정」을 먼저 보면 의견거절이 통과로 샌다(D10 73 의 「비적정 우선」이 실제로 필요한 자리).
- 해석기(`opendart_audit.go`, **호출자 0 유지**): 공백을 전부 지운 뒤 부분 문자열 — 「부적정 · 비적정 · 한정 · 의견거절」 → `nonclean`(우선) → 「적정」 → `pass` → 그 밖 `unconfirmed`(사유 넷).
  당기 행이 여럿이면 비적정 하나라도 → 비적정 → 확인 불가 하나라도 → 확인 불가 → 전부 통과일 때만 통과. 비적정이면 걸린 낱말 · 원문 · 접수번호를 값에 남긴다.
  표본 판정: dart-18 · 19 비적정(의견거절), dart-20 · 21 비적정(한정), dart-13 · 14 통과, dart-15 확인 불가 — S1 결과 유지. **판정 편입 0**(W3 몫), 「비적정 → 보유 정리」 규칙 없음(사람 결정 대기).
- Manager 확인: 커밋된 17 파일(gz 4 해제 포함)에서 OpenDART 키 · EDGAR 연락처 0건(양성 대조군 통과) · `crtfc_key=<값>` 0건 · 커밋 메시지 0건 → 그 뒤 push.
  병합본 `go vet` rc 0 · 도구 패키지 PASS 344 · FAIL 0(Manager 재실행, `rtk proxy`). `internal/ cmd/ go.mod go.sum` 차이 0. 구현자 손 변이 14 전부 CAUGHT(m10 은 처음 SURVIVED → 합성 경계 추가 뒤 CAUGHT — 구현자 기록).
- **Manager 독립 변이 10**(고정 worktree `a233-lot3` @ `86e0195f1`, 사본 `tools/a233-mgr-mut-s3-<pid>/`, 무변이 대조군 전후 GREEN · 원본 sha · HEAD 불변 · 사본 삭제 확인, 패키지 전체 시험): **CAUGHT 8 · SURVIVED 2 · BUILD-FAIL 0.**
  - 잡힘: g1 공백 제거를 띄어쓰기만 · g2 비적정 낱말 접두 일치 · g5 모르는 표기 행이 통과를 못 막음 · g6 빈 값 행이 통과를 못 막음 · g7 접수번호 안 남김 · g8 당기 행 없음 → 통과 · g9 행 없음 → 통과 · g10 전기 행도 판정에 씀.
  - **생존 g3 — 통과를 정확 두 꼴(「적정」 · 「적정의견」)로 되돌려도 시험이 통과한다.** 통과 쪽 시험 입력이 「적정」 · 「적정의견」 · 「적정 의견」 · 앞뒤 공백뿐이라, 공백을 지운 뒤에는 전부 그 두 꼴이다.
    D10 73 이 막으려던 것(통과 표기를 정확 일치로 짜는 것)이 시험으로는 못 박혀 있지 않다 — 성격은 시험 누락이 아니라 **판정 방식 검증 누락**이다(코드는 부분 문자열이 맞다).
    닫는 법: 두 꼴이 아닌 통과 표기(합성 — 예 「(별도)적정의견 (연결)적정의견」, 문단형 적정)를 통과로 단언하고 g3 변이가 잡히는지 다시 잰다. W3 편입 로트에서 닫는다(tasks 3.16 d).
  - 생존 g4 — 당기 표지 「(당기)」를 접미 일치로 바꿔도 통과(표본 · 합성 기간 이름이 전부 「(당기)」로 끝남). 시험 누락. 같은 로트에서 닫는다.
- gstack 리뷰: `not-applicable`(호출자 0 인 해석기 · 간단한 로트 — 편입 로트 W3 에서 수행, tasks 3.16 d).
- 남은 위험:
  (1) **「한정」 부분 문자열의 거짓 비적정** — 문단형 적정 의견에 「…에 한정되지 않습니다」 같은 문장이 들어 있으면 비적정으로 판정된다. 실표본에서 문단형은 dart-19 하나(의견거절)뿐이라 문단형 **적정**의 실모양은 못 봤다.
      지금 편입 규칙(신규 · 물타기 매수 막음)에서는 놓친 매수 한 건이지만, 「비적정 → 보유 정리」를 넣으면 **거짓 매도**가 된다 — 사람이 정리 규칙을 정할 때 같이 봐야 하는 사실.
  (2) **꼬리표 없는 문단형 비적정이 통과로 샐 수 있다** — 네 낱말이 없고 「적정성」 같은 글자만 든 문단(예: 「의견을 표명하지 않습니다」만 쓰고 「의견거절」 머리말이 없는 경우)은 `pass` 가 된다. 실표본 dart-19 는 머리말 「(별도)의견거절」이 있어 잡혔다. 낱말 목록은 사람 결정이라 Manager 가 늘리지 않는다.
  (3) 한정은 한 회사(두 연도)뿐. (4) 네 표본 각각에 정정 보고서가 따로 있었는지는 확인하지 않았다 — 「접수일이 보도된 최초 제출일과 같다」(dart-18 · 19 · 20)까지만 말할 수 있고 dart-21 은 제출일 보도를 못 찾았다.
  (5) 기간 이름은 공백을 지우지 않고 「(당기)」를 찾는다 — 「( 당기 )」처럼 띄어 쓴 표지는 당기 행 없음(확인 불가)이 된다(미관측). (6) 「부적정」 미관측, 승인 1회 미사용(감사의견 전용).

## 28. W2b — US 실적 구간 · Form 4 기록 · 응답 형식 오류 표지 · 단계 날짜 만료 · KR 체결 무공시(D10 71 · 72) — Manager 독립 검증(2026-12-08, 커밋 `5196120e6` → 병합 `61b737be6`)

- 범위: 30 파일(+4,024 −111). 생산 `internal/ cmd/ go.mod go.sum` 차이 0. 계산 파일 예외 둘은 사람 결정이 있는 자리뿐 — `rules_input.go`(`CandidateA.DisclosureGap` 필드) · `lanea.go`(`laneACheck` 갭 분기 4줄), D10 71.
  허용 목록 밖 한 줄: `disclosure_http.go` 상수 `discReasonNotJSON`. 실 API 호출 0(시험은 전부 가짜 전송 · 가짜 시계 · 주입한 대기).
- Manager 재실행(a233 `fc98bb402` 와의 시험 병합본 = 병합 `61b737be6` 과 트리 같음, `rtk proxy`): `go vet` rc 0 · 최상위 PASS 378 · FAIL 0 · 하위 PASS 300 · panic 0 · SKIP 0 · gofmt 차이 0.
  (구현자 보고 377 + S3 병합분 1.) 비밀: 커밋된 30 파일에서 OpenDART 키 · EDGAR 연락처 0건(양성 대조군 통과) · `crtfc_key=<값>` 0건 · 커밋 메시지 0건.
- **tasks 3.14 — W2a 이월 생존 8 을 같은 변이로 다시 잼: 전부 CAUGHT.**
  a3(`TestAssembleLaneAKRCarryOverSurvivors`) · a4(같음) · a9(같음) · a22(같음) · c6(`TestDiscCacheHashMismatchRefetches`) · c18(`TestAssembleLaneAUSCompanyFactsAsOfViaSession`) · s1(`TestRunSignalsAuthFailureMakesNoDisclosureCall`).
  **a13(채점 값 검증 누락)**: Manager 는 관측가 「1」 · 10배(끝에 0) · **끝자리만 바꿈** 세 모양을 쟀고 셋 다 CAUGHT(`TestAssembleLaneAKR` · `TestAssembleLaneAKRScoreValuesTrackObservedPrice`) —
  끝자리 변이가 잡히는 것은 시험이 상태가 아니라 점수 · 수익률 값을 숫자로 단언한다는 뜻이다. 「종가 2배」는 구현자 하네스 기록(a13b CAUGHT)이고 Manager 가 따로 재지는 않았다. US 쪽 끝자리 변이(a14c)도 CAUGHT.
  조건 ① 시험(`TestLaneAPriceReasonWinsWithoutChangingTrades`)에 일봉 결측 계열 세 행(`daily_missing` · `daily_bar_missing` · `daily_invalid`)과 갭 표지 변형이 들어 있음을 읽어 확인.
- **Manager 독립 변이 74**(고정 worktree `a233-lot3` @ 시험 병합 `0f79153be`, 사본 `tools/a233-mgr-mutw2b-<pid>/`, 무변이 대조군 전후 GREEN · 원본 sha · HEAD 불변 · 사본 삭제, 패키지 전체 시험, 앵커 74/74 적용):
  **CAUGHT 69 · SURVIVED 5 · BUILD-FAIL 0.** 하네스 · 결과는 세션 스크래치(커밋 안 함 — 아래 표가 기록).
  - 잡힘(묶음): 이월 11(위) · 갭 표지 g1~g6 · ap1 · ap2 · st1~st3(가격 사유 > 갭 사유 > `input_missing`, 시총 nil 은 언제나 `input_missing`, 허용 목록 밖 값 거절) · 레인 ln1(`Lanes` true,true — KR 이 열림) · ln2 ·
    US 기록 us1~us3 · 비 JSON 재시도 n1~n7(횟수 · 간격 · 소진 뒤 사유 · 일시 분류 · corpCode 제외 · 유효 JSON 모양 오류 제외 · 대기 오류) · 만료 t1(경계) · t3(31일) · d1 · d2(단계 날짜 이름) ·
    Form 4 f1(해석 못 하는 원문 캐시) · f2(날짜 이름) · f3(결정적 실패 → 오류) · 실적 구간 u1~u14(경계 넷 · 미확인 우선순위 · 보류 · recent 범위 · 판정일 뒤 8-K · 매수일 · 미래 거래일 수 · 기록) ·
    run r1~r5(KR 체결 공시 인자 거절 · 세션 0 · 미래 거래일 공급 · 실패 문구) · 리포트 p1~p7 · p9 · p10.
  - **생존 5 — 전부 W2c 에서 닫음**(성격을 갈라 적음):
    | 변이 | 성격 | 닫는 법 |
    |---|---|---|
    | n8 본문이 nil 인 schema 오류도 재시도 | 동등 추정(분석 근거 — schema 사유는 200 본문을 tap 이 붙잡은 뒤에만 생김. 실행으로 반증하지 않음) | 본문 없는 schema 오류를 주입해 재시도 0 을 단언하거나, 못 만들면 「방어용, 도달 경로 없음」 주석 |
    | t2 30일 만료가 고정 이름 문서 전부(Form 4 원문 포함)에 걸림 | 시험 누락 — 「Form 4 원문 만료 없음」이 못 박혀 있지 않음 | 31일 넘은 Form 4 원문이 적중(호출 0)임을 단언 |
    | s2 다음 영업일이 같은 날이어도 받음(`<=` → `<`) | 시험 누락 — 달력이 같은 날을 돌려주면 미래 거래일 7개가 같은 날로 채워져 실적 구간이 틀어짐(판정 입력) | 같은 날 · 과거 날을 돌려주는 달력에서 멈춤을 단언 |
    | s3 다음 영업일 날짜 모양 검사 삭제 | 시험 누락 — 모양이 깨진 값이 거래일로 들어감 | 깨진 날짜에서 멈춤을 단언 |
    | p8 US 실적 까닭 줄 호출 삭제 | 시험 누락 — 줄 내용은 재지만 리포트 머리에 실리는지는 안 잼 | 리포트 전체 출력에서 그 줄을 단언 |
- D10 70 조건: ① 가격 사유 우선 — g6(갭 사유를 가격 앞으로) CAUGHT. ② 한도에 안 닿은 실행의 기록 — 골든 차이는 16줄(새 머리말 2 · 새 건수 2 · 「공시 없이 집행」 표시 6)뿐이고 `TestRunUSForm4OnOffIdentical` 이 Form 4 켬/끔의 원장 동일을 고정.
  ③ 실적 구간 · Form 4 는 가격 선판정 통과 후보만 — us3 · 호출 수 단언(`TestAssembleLaneAUS` 8회).
- 구현자 자기 변이 61 = CAUGHT 58 · SURVIVED 3(N06 · U10 동등 추정, U09 방어용 — 분석 근거, 실행 반증 없음). gstack 리뷰: 구현자가 testing · maintainability · security · simplification · red-team · 적대 패스를 돌려 수리 4건 + 시험 6개.
  기록은 `completed:false`(탐색 QA 단계를 절차대로 하지 않음 — 구현자 보고 그대로). 게이트를 완화한 시험 편집 하나: `run_guards_test.go` 의 「생산 기본 US 거부」 행 삭제 → 「US 는 거부하지 않음」 단언으로 교체(W2b 의 목적 그대로, ln2 변이가 잡음).
- 구현자 해석 중 받아들인 것: 재시도 대상은 「schema 사유 + 본문이 비 JSON」뿐(corpCode zip · Form 4 XML · 본문 상한 제외, 티커 표 포함) · 사유 문자열을 `state.go` 에 두고 클라이언트 상수와 같음을 시험으로 고정 ·
  실적-실제 접수 짝짓기의 같은 거리 규칙(이른 추정일 · 이른 접수) · 보류 기록의 분기 이름표는 단계 날짜의 달력 분기 · 「직전 연도 8-K 없음」도 신호 사유는 `earnings_window_estimate`(계산 파일을 안 고침 — 실제 까닭은 `LaneAScore.USEarnings`).
- 「공시 없이 집행」 표시: 체결 단계 매매 전부(KR · US)에 붙는다 — 새 매수는 언제나 체결 단계에서 집행되므로 신호 수익 표의 모든 행에 붙고, 머리말이 「공시 판정은 그 주문을 낸 신호 단계의 것」이라고 설명한다(D10 71 「필터를 거친 매매로 읽히면 안 됩니다」).
- **남은 위험 · 열린 것**(구현자 open 항목을 Manager 가 처분):
  (1) 출처 전체가 200 HTML(점검 페이지)을 주면 문서마다 4회 시도 뒤 전 후보가 `response_format_error` 로 굳고 단계가 쓰인다(그날 A 매수 0, 리포트에 건수). D10 71 문자 그대로의 동작 — 「그날 형식 오류 비율이 높으면 경고」는 규칙 추가라 사람에게 묻는다.
  (2) Form 4(기록만)의 일시 실패 · 상한이 단계를 미기록으로 만든다 → **W2c 에서 바꿈**(Form 4 실패는 그 종목 Form 4 「확인 불가」로 두고 단계는 씀, 판정 문서를 Form 4 보다 먼저 받음 — design 「D12 추가 3」).
  (3) KR 체결 회차가 지난 날의 신호 단계를 메우면 「lane A needs a disclosure session」 오류 → **W2c**(KR 체결이 `--disclosure-cache` 를 선택 인자로 받아 캐시 전용 세션, 키를 읽지 않음).
  (4) 미래 날짜 달력 경로는 실측한 적이 없다(5.2). US 실행마다 공식 API 호출 +6. 달력이 일시 실패하면 EDGAR 호출을 쓴 뒤 단계가 버려진다 → W2c 에서 달력을 EDGAR 앞으로.
  (5) 공동 신고 · 보고자로만 들어간 Form 4 는 `parseForm4` 가 거절 → 그 종목은 창 안에서 날마다 Form 4 「확인 불가」(기록만이라 판정 영향 0, 5.2 에서 비율을 잼).
  (6) **submissions 를 많이 내는 회사(은행 · 증권 등)는 recent 범위가 1년을 못 덮어 `submissions_coverage` → 실적 구간 nil → 계속 보류된다. US 레인 A 에 업종 편향이 생긴다** — 5.2 에서 건수를 재고 리포트 한계에 적는다(규칙을 바꿔야 하면 사람에게).
  (7) 기업개황 캐시가 같은 날 한꺼번에 만료되면 약 400건을 다시 받고 정기보고서 · 배당은 날마다 다시 받는다 — KR 을 켜는 W3 뒤 OpenDART 상한 설계가 필요(W2c 의 「갱신 못 함」이 받침). 미래 `fetched_at` 은 만료 안 됨 → W2c.
  (8) 캐시 디렉터리는 계속 커진다(날짜 이름 문서 · Form 4 원문) — runbook(5.1)에 정리 절차. W2a 고정 이름 정기보고서 파일은 실행된 적이 없어 고아가 없다(실호출 0).
  (9) 형식 결측이 하나라도 있으면 그 후보의 다른 nil 항목도 `response_format_error` 로 표시된다(「하나라도」 규칙 — D12 추가 2).
  (10) KR 체결이 공시 상한 인자를 거절하므로 스케줄러는 회차마다 인자를 달리 넘겨야 한다 — runbook.
  (11) 구현자의 첫 push 가 `! [remote rejected] … (failed)` 로 거절됐다가 같은 명령으로 성공(원인 미확인, `git ls-remote` 로 반영 확인).
  (12) 외부 리뷰(Codex) 1회는 archive · main 병합 전에 남아 있음. (13) 실 API 호출 0.

## 29. W2c — 메우기 공시 실호출 0 · 한도는 단계를 쓰고 `refresh_deferred` · Form 4 실패가 단계를 버리지 않음 · KR 체결 캐시 전용 세션(D10 72 · D12 추가 3) — Manager 독립 검증(2026-12-08, 커밋 `030e88fd9` → 병합 `249fb3693`)

- 범위: 23 파일(+3,401 −121), 전부 `tools/a233-lane-paper-compare/` 와 이 change 의 `analysis/`. 생산 `internal/ cmd/ go.mod go.sum` 차이 0. 계산 파일(`lanea.go` · `laneb.go` · `rules_input.go` · `score.go`) 차이 0.
  실 API 호출 0(시험은 가짜 전송 · 가짜 시계). 키 · `~/.config/tossctl` 을 읽지 않음(구현자 보고) — 「캐시 전용 세션이 키를 읽음」 변이는 생산 열기 가짜로 바꿔 냄(하네스 머리말).
- Manager 재실행(고정 worktree `a233-lot3`, feat `52da948d9` + W2c + S4 시험 병합 `c6b768a87` — 도구 패키지 트리가 실제 병합 `840738c4e` 와 같음 `5dc22e1ac`, `rtk proxy`):
  `go vet` rc 0 · 최상위 PASS 415 · FAIL 0 · 하위 PASS 346 · panic 0 · SKIP 0 · ok 37.0s · gofmt 차이 0. (구현자 보고 408 은 S4 병합 전.) 비밀 무늬(`crtfc_key=<값>` · 전자우편 꼴) 0건 — 값 자체는 읽지 않아 양성 대조군은 이번에 돌리지 않음.
- **W2b 생존 5(review §28) 재측정**: 구현자 하네스가 같은 손짓으로 다시 넣어 전부 CAUGHT(n8 `TestDiscSchemaWithoutBodyIsNotRetried` · t2 `TestDiscForm4OriginalNeverExpires` · s2 · s3 `TestSupplierFutureDaysStopsOnSameOrMalformedNext` ·
  p8 `TestRunUSReportHeadHasEarningsReasonLine`) — `analysis/mutation/w2c-mutations-pass1.txt`. Manager 가 따로 다시 넣지는 않았다(구현자 기록을 읽음).
- **Manager 독립 변이 41**(구현자 49 와 겹치지 않게 고름, 사본 `tools/a233-mgr-mutw2c-<pid>/`, 무변이 대조군 전후 GREEN · 원본 sha `1f9e9a94…` 전후 같음 · HEAD · 작업 트리 불변 · 사본 삭제, 패키지 전체 시험, 앵커 41/41 적용):
  **CAUGHT 38 · SURVIVED 3 · BUILD-FAIL 0.** 하네스 `analysis/harness/w2c_mutation/manager_mutate.py`(구현자 `mutate.py` 의 틀에 목록만 바꿈 — 실행: `python3 -I manager_mutate.py <mutate.py> <저장소 루트>`), 결과 `analysis/mutation/w2c-s4-manager-mutations.txt`.
  - 잡힘(묶음): 시장 전체 표 실패 갈래 A1(US Form 4 기록) · A2(후보 표지) · A3(한도를 메우기 라벨로) · submissions 결측 A5 · A6 · 실적 기록 A7 · 통째 결측 US 실적 까닭 A9 · 표지 갈래 A11 · 미래 거래일 배관 A13 · 표 출처 A18 ·
    기업개황 경계 C1(30일 `<=`) · C2(메우기 당일 수집) · C3(메우기 30일 하한) · 시장 배관 C5 · C6(둘 다 `Time.In` panic 으로 잡힘 — 시험이 값이 아니라 죽음으로 잡은 것) · 한도 갈래 C7(상한 인자) · C8(429) · C9(020 걸쇠) · C10(429 걸쇠) ·
    인증 갈래 C11 · C12 · C13(반쪽씩) · Form 4 사유 C14 · C15(인증 걸쇠 · 비 discError 를 기록만으로) · 메우기 사유 C16 · 캐시 전용 걸쇠 C20 · C21(출처별) · 리포트 R1~R5 · run U1(상태 디렉터리 안 캐시) · U2 · U3 ·
    공급자 S2 · S4x(달력 일시 갈래) · S5(단계마다 메우기 판정).
  - **생존 3 — 전부 W2d(tasks 3.19)에서 닫음**:
    | 변이 | 성격 | 닫는 법 |
    |---|---|---|
    | A8 종목 안 출처 순서를 Form 4 먼저로 | 시험 누락 — 주석은 「W2b 와 같은 바이트」 라 하지만 US 단계의 출처 기록 순서(표 → 종목마다 판정 문서 → Form 4)를 단언하는 시험이 없음. 판정 영향 0(기록 순서) | 한도에 안 닿은 US 단계의 `Sources` 순서를 단언 |
    | A10 보유 판정을 후보 자리(`cands[i]`) 대신 통과 자리 번호(`cands[k]`)로 | **시험 누락 — 판정 영향 있음**: 가격 탈락 후보가 보유 종목 앞에 있으면 엉뚱한 종목이 「보유 먼저」 가 되어 한도에서 밀리는 종목이 바뀜. 지금 시험은 통과 자리 = 후보 자리인 입력뿐 | 가격 탈락 후보를 앞에 둔 입력에서 보유 먼저를 단언 |
    | S3 stdout 「갱신 못 함」 줄에 첫 종목만 | 시험 누락 — stdout 줄을 재는 시험의 밀린 종목이 하나뿐(리포트 쪽은 R2 · R5 로 잡힘) | 밀린 종목 둘 이상에서 stdout 줄 전체를 단언 |
- 구현자 자기 변이 49 = CAUGHT 49(pass1 46 → 생존 3 · 빌드 실패 2 를 pass2 에서 닫음). **한계(구현자 보고 그대로)**: pass1 의 CAUGHT 41 은 리뷰 수리 전 트리에서 잰 값이고 46개 전부를 수리 뒤 트리에서 다시 돌리지 않았다 —
  Manager 독립 변이 41 은 수리 뒤 트리(병합본)에서 쟀다. gstack 리뷰: specialist 2(testing · maintainability) + 적대 패스 1, CRITICAL 0, 수리 = 시험 4 · 낡은 주석 6, 기각 1(걸쇠 문자열 helper — YAGNI). 기록은 `completed:false`(탐색 QA · gate-diff 미실행).
  게이트를 완화한 시험 편집 셋: 「상한 → 단계 미기록」 → 「단계 씀 + `refresh_deferred`」 · 「KR fills 가 캐시 인자를 받으면 거절」 행 삭제 · 「Form 4 5xx → 단계 미기록」 → 「단계 씀」 — 셋 다 D10 72 · D12 추가 3 의 목적 그대로이고 L02 · K01 · L09 변이가 새 단언을 잡는다(구현자 기록).
- 구현자 · 적대 리뷰가 남긴 설계 질문 여섯의 처분 → design 「D12 추가 4」. 고침 둘(메우기의 캐시 읽기 실패에서 ENOENT · 형식 아님만 「원문 없음」 · 메우기 결측 stdout 줄)은 W2d. 그대로 둠 넷(EDGAR 403 = 인증 걸쇠 · Form 4 밀림은 건수 밖 · 미래 달력 선호출 비용 · 달력 401 재발급 관찰은 5.2).
- **남은 위험 · 열린 것**:
  (1) 메우기 중 캐시의 ENOENT 아닌 I/O 오류가 「원문 없음」 으로 굳는다 → W2d 까지 열려 있음(실행 0 이라 굳은 단계는 없다).
  (2) EDGAR 한도 응답이 403 이면 그날 US 단계는 미기록 — 다시 돌려야 받는다. 실측 전(5.2).
  (3) 보유 종목의 청산 판정은 `laneASignals` 를 **손으로 읽은** 바로는 가격 계열만 쓰고 공시 표지를 읽지 않는다(`DisclosureGap` 을 읽는 생산 코드는 `laneACheck` 222행과 `state.go` 입력 검사 둘 — `rg` 실측). 그렇다면 「보유 먼저 갱신」 은 지금
      레인 A 의 매매를 바꾸지 않고 점수 기록만 바꾼다. AST 열거가 아니라 손 읽기이므로 미검증 관찰이다(`not-applicable` 사유: 오프라인 관측 도구 · 이 로트가 `laneASignals` 를 고치지 않음). W3 이 레인 B 에 같은 표지를 넣을 때 논리 손절 쪽은 다시 본다.
  (4) 외부 리뷰(Codex) 1회는 archive · main 병합 전에 남아 있음(4.4). (5) 실 API 호출 0.

## 30. S4 — 감사의견 「한정」 부정문 처리 · 판정 값의 「원문 문장」(D10 74) — Manager 독립 검증(2026-12-08, 커밋 `dce7ce96e` → 병합 `840738c4e`)

- 범위: `opendart_audit.go`(+119 −8) · 새 시험 `opendart_audit_s4_test.go` · `analysis/`(tdd · harness · mutation · A/B). 호출자 0 유지(`dartAuditCurrentVerdict` 를 부르는 생산 코드 없음 — 구현자 보고, 판정 편입은 W3). 실 API 호출 0 · OpenDART 승인 누계 22/23 그대로.
- 구현자: 변이 36 = CAUGHT 36, 실표본 7건 A/B 에서 판정이 바뀐 것 0(`analysis/harness/s4_mutation/ab.py`), S3 Manager 생존 g3 · g4 재측정 CAUGHT.
- **Manager 독립 변이 11**(§29 와 같은 실행 · 같은 대조군, 패키지 전체 시험, 앵커 11/11 적용): **CAUGHT 9 · SURVIVED 2.**
  - 잡힘: q2(뒤 창이 다음 줄 첫 글자를 포함) · q3(홀로 선 CR) · q5(원문 문장을 걸린 낱말 아닌 「한정」 으로 — 배관) · q6(문장 끝 경계 글자) · q7 · q8(뒤 · 앞 창 한쪽만) · q11(글 맨 끝 낱말) · q15 · q16(「한정」 바로 앞 · 뒤 경계 글자).
  - **생존 2 — 다음 해석기 로트(부정 규칙 손질 또는 W3)에서 닫음**:
    | 변이 | 성격 | 닫는 법 |
    |---|---|---|
    | q1 앞 창이 줄 경계에서 앞 줄 마지막 글자를 포함(`lo = k`) | 시험 누락 — 앞 줄이 부정 낱말 한 글자(「없」 · 「않」)로 끝나면 다음 줄의 「한정」 이 지워져 통과로 샘. 마침표 경계에서는 동등(경계 글자만 더 들어감) | 「…없\n한정의견」 꼴 합성 입력에서 비적정을 단언 |
    | q4 기록 낱말 순서(「한정」 ↔ 「의견거절」) | 시험 누락 — 판정은 같고(둘 다 비적정) 기록 낱말만 달라짐. 주석 「목록 순서의 앞 낱말을 기록」 이 못 박혀 있지 않음 | 두 낱말이 다 든 입력에서 기록 낱말을 단언 |
- 구현자 해석 중 받아들인 것(design D10 74 에 반영): 창은 「한정」 두 글자를 포함해 10자(예시 「한정되는것으로해석되지않습니다」 를 못 잡는 쪽 = 좁은 쪽) · 문장 경계에 줄바꿈(유니코드 줄 구분 전부) · 전각 마침표를 더함(창을 좁히는 쪽).
- **열린 것 — 사람에게 물음(2026-12-08, 답 대기)**: 지금 규칙이 통과로 흘리는 꼴 셋 — 「적정의견이 아니라 한정의견」(앞 창의 「아니」) · 「틀림없이 한정의견」(앞 창의 「없」) · 「한정의견을 표명하지 않을 수 없었습니다」(뒤 창의 「않」).
  선택지: ① 앞 창은 「면제」 만 · 뒤 창은 「아니 · 없 · 않」 만 보고 「한정의견」 붙은 꼴은 지우지 않음(Manager 권장) ② 앞 창을 「면제」 만으로 ③ 그대로 두고 알려진 한계. **W3 이 해석기를 판정에 끼우기 전에 정한다** — 그 전까지 호출자 0 이라 매매 영향 0.

## 31. W2d — 메우기의 못 읽은 캐시 원문은 단계 미기록 · 메우기 결측 stdout 줄 · W2c Manager 생존 셋 닫기(D12 추가 4) — Manager 독립 검증(2026-12-08, 커밋 `2aa939e43` → 병합 `36918250a`)

- 범위: 14 파일(+625 −21). 생산 코드 넷(`disclosure_cache.go` · `disclosure_http.go` · `supply_official.go` · `run_cmd.go` — `run_cmd.go` 는 주석 한 줄), 새 시험 둘 · 편집한 시험 하나(`run_w2c_test.go` — 단언 추가와 경우 표에 `line` 칸, 지운 단언 0: 바뀐 줄을 Manager 가 읽음).
  계산 파일 · `internal/` · `cmd/` · `go.mod` · `go.sum` 차이 0. 실 API 호출 0.
- Manager 재실행(고정 worktree `a233-lot3` @ `2aa939e43` — 기준이 feat `878671223` 이라 병합 `36918250a` 와 도구 패키지 트리가 같음, `rtk proxy`): `go vet` rc 0 · 최상위 PASS 420 · FAIL 0 · 하위 PASS 365 · panic 0 · SKIP 0 · ok 27.8s · gofmt 차이 0 · 비밀 무늬 0건.
- **W2c Manager 생존 셋(review §29) 재측정**: 구현자가 Manager 하네스를 같은 변이 id 로 다시 돌려 A8 · A10 · S3 전부 CAUGHT(`analysis/mutation/w2d-manager-survivors.txt` — 잡는 시험 `TestAssembleLaneAUSSourcesOrder` ·
  `TestLaneAFetchOrderHeldByCandidateSlot` · `TestRunStdoutListsEverySymbolPerStage/limit`). Manager 는 그 기록을 읽었고 따로 다시 넣지는 않았다.
- **Manager 독립 변이 14**(사본 `tools/a233-mgr-mutw2d-<pid>/`, 무변이 대조군 전후 GREEN · 원본 sha `0de63de9…` 전후 같음 · HEAD · 작업 트리 불변 · 사본 삭제, 패키지 전체 시험, 앵커 14/14 적용): **CAUGHT 13 · SURVIVED 1.**
  하네스 `analysis/harness/w2d_mutation/manager_mutate.py`, 결과 `analysis/mutation/w2d-manager-mutations.txt`.
  - 잡힘: m1(앞으로 도는 단계도 읽기 오류에서 멈춤) · m3(못 읽은 원문을 「원문 없음」 사유로) · m4(오류에 캐시 경로) · m5(ENOENT 를 읽기 오류로) · m6(디렉터리를 읽기 오류로) · m7(해석 불가 · 이름 불일치를 읽기 오류로) ·
    m8(`cache_unreadable` 을 결정적으로) · m9(한도로) · m17(고정 이름 문서의 읽기 오류는 「없음」) · m10 · m11 · m12 · m13(stdout 메우기 줄의 종목 고르기 · 전체 목록 · 한 종목 · 날짜).
  - 생존 m14 — 「갱신 못 함」 줄의 날짜를 단계 날짜 대신 실행 날짜로: **동등 추정**(분석 근거, 실행 반증 없음) — 「갱신 못 함」 은 요청을 시도한 단계에서만 생기고, 메우기 단계는 요청 전에 `backfill_no_original` 로 끝나므로
    그 줄이 찍히는 단계는 언제나 실행 날짜의 단계다(단계 날짜 = 그 시장 현지 오늘). 실행 날짜가 현지 오늘과 다른 실행에서는 줄 자체가 없다.
- 구현자 자기 변이 24 = CAUGHT 22 · SURVIVED 2. 생존 D03(연 핸들의 stat 실패 → 「원문 없음」) · D05(읽기 EIO → 「원문 없음」)는 **방어용 — 시험이 지키지 않는 갈래**다: 연 일반 파일의 fstat · read 실패를 픽스처로 만들 길이 없고
  (심링크는 `O_NOFOLLOW` 로 열기에서 막힘), seam 을 넣지 않았다. 동등 변이가 아니다 — 실제 FUSE EIO 에서는 결과가 갈린다. 열기 단계의 오류(EACCES · ELOOP)는 시험이 지킨다.
- gstack 리뷰(구현자): specialist 넷 중 testing 1건 수리(상한 초과 경우가 문서마다 약 256MB 를 읽던 것을 한 문서로 줄임), 적대 패스 지적 5 는 기각 · 범위 밖 · 질문으로 올림. 기록은 `completed:false`(탐색 QA · gate-diff 미실행).
- 구현자 질문 셋의 처분(Manager — design 「D12 추가 4」 에 덧붙임): stdout 줄은 지금처럼 실행 성공 뒤에만(건수는 리포트에 남음) · `cache_unreadable` 에 errno 문구를 싣지 않음(오류가 캐시 이름을 알려 줌) · 심링크 · 소켓은 일시 실패(단계 미기록)로 둠.
- **남은 위험 · 열린 것**:
  (1) 메우기 중 fstat · read 단계의 I/O 오류 갈래는 시험이 없다(위 D03 · D05).
  (2) run 수준에서 `cache_unreadable` 이 rc 1 · 단계 파일 없음으로 끝나는지는 run 시험이 없다 — 조립 수준의 오류 반환까지 시험했고 그 뒤는 다른 일시 실패와 같은 경로다(구현자가 손으로 읽음, Manager 도 실행으로 확인하지 않음).
  (3) 캐시의 권한 · 심링크 결함은 사람이 고칠 때까지 그 메우기 단계를 매번 실패시키고, 빠진 날이 `maxFillDays`(10)를 넘으면 `Run` 이 거부한다 — fail-closed 이고 runbook(5.1)에 적는다.
  (4) 실행 중 캐시 디렉터리가 사라지면 ENOENT 라 그 단계의 가격 통과 후보 전원이 「원문 없음」 으로 굳는다 — 새 stdout 줄로 보인다.
  (5) 외부 리뷰(Codex) 1회는 4.4 에 남아 있음. (6) 실 API 호출 0.

## 32. W3a — 레인 B 판정 쪽(가격 먼저 · 공시 결측 표지 · 동종 표본 규칙) — Manager 독립 검증(2026-12-08, 커밋 `f91623cac` → 병합 `f19fe6967`)

- **범위**: 생산 `laneb.go` · `finfilter.go` · `rules_input.go` · `state.go`, 기존 시험 `finfilter_test.go`(D10 65 로 뒤집힌 행), 새 시험 둘, analysis 산출물. 공급자 · 조립 · HTTP 변경 0. 실 API 호출 0.
- **직접 실행**(검증 워크트리 `a233-lot3` @ `f91623cac`, 그리고 병합 트리): `go vet` 통과 · `rtk proxy go test -count=1 -v ./tools/a233-lane-paper-compare/` = 최상위 PASS 431 · FAIL 0(둘 다).
- **순서 변경 전후 대조**(구현자 측정 `analysis/measurements/w3a-laneb-order-ab.txt`, Manager 는 읽기만 — 다시 돌리지 않음): 평가 223건에서 매수 후보 여부 변화 0 · 부가 필드 변화 0 · 계좌 상태 · 사건 변화 0, 사유 문자열 32건이 `input_missing` → `history_short`.
- **구현자 gstack 리뷰의 열린 처분에 대한 Manager 답**:
  - 「peers 4」 기대값 보류 → 통과(네 행 이동): 승인 — D10 65 원문 「같은 중분류 표본 5개 미만이면 그 항목만 N/A 통과 + 목록 기록」 · 「「5개 미만이면 보류」를 대체한다」 를 직접 확인.
  - 적용 불가 갈래가 자기 자본총계 ≤ 0 제외를 건너뜀: **수리**(Manager 결정, 보수 방향 — 사람 지시 아님, 2026-12-08 사용자에게 보고). `count < finPeerMin` 앞에 「자기 자본총계 ≤ 0 → 제외」 갈래.
    절대 상한이 없는 업종(예: 도매)은 이 갈래가 없으면 부채 검사 둘이 다 통과가 되고 자본잠식 검사만 남는다(구현자 시험: 납입자본 0 · 자본총계 0 이면 종목 전체가 통과였음).
  - 업종 코드가 빈 조회 실패 기업은 모든 중분류를 보류: 승인(어느 중분류인지 모름 — 보류 쪽).
  - 구현자 생존 O07(선판정이 표지 갈래 입력으로 부름): 동등으로 인정 — 가격 탈락이면 `laneBCheck` 가 공시 입력과 무관하게 가격 사유를 돌려주고(O01 · O03 · Manager a3 이 고정), 가격 통과면 두 입력 모두 「공시 사유 하나」 를 내 선판정 결과가 같다. 실행으로 반증한 것은 아니다(손 추론).
- **Manager 독립 변이 9 = CAUGHT 7 · SURVIVED 2**(`analysis/harness/w3a_mutation/manager_mutate.py`, 기록 `analysis/mutation/w3a-manager-mutations.txt`. 무변이 대조군 전후 GREEN, 원본 sha256 `53a09a01…` 전후 같음, 사본 삭제 확인):

    | id | 변이 | 결과 |
    |---|---|---|
    | a1 | 보유 정리가 「사유 없음」("")에도 팜(값이 아니라 있음만 봄) | CAUGHT |
    | a2 | 보유 종목 논리 손절 정리를 안 함 | CAUGHT |
    | a3 | 일봉 결측 사유를 차트 사유가 덮음 | CAUGHT |
    | a5 | 가격 선판정이 전원 통과 | CAUGHT |
    | b1 | 조회 실패 기업의 깨진 업종 코드 오류를 삼킴 | **SURVIVED** |
    | b3 | 자본총계 ≤ 0 제외가 조회 실패 보류를 이김(갈래 순서) | **SURVIVED** |
    | b5 | 실패 목록 항목의 모양을 바꿈 | CAUGHT |
    | b7 | 조회 실패 기업을 「값 없음」 에도 셈 | CAUGHT |
    | c2 | 레인 B 표지가 빈 값에도 inputs.json 에 실림 | CAUGHT |

  - a1 · a2 는 「보유 종목 정리는 `LogicStop` 의 값으로 판정한다」(브리프에서 손으로 읽었던 주장)를 실행으로 고정한다 — 구현자가 그 줄을 겨눈 변이는 돌리지 않았다.
  - **b1**(시험 누락): 조회 실패 기업의 업종 코드가 깨져 있으면 지금은 종목 평가 전체가 오류다(기존 fail-closed). 그 동작을 고정한 시험이 없다 → **W3b** 가 「조회 실패 + 깨진 코드 → 오류」 한 행을 더한다(W3b 는 실패 기업의 코드를 "" 로 두므로 도달하지 않아야 하는 입력).
  - **b3**(시험 누락): 조회 실패와 자기 자본총계 ≤ 0 이 겹칠 때 그 항목이 보류인지 제외인지가 고정돼 있지 않다. 어느 쪽도 통과는 아니다 → **W3b** 가 지금 순서(조회 실패 보류가 먼저)를 한 행으로 고정한다.
- **W3b 로 넘긴 것**: 조회에 실패한 비교 기업은 반드시 `QueryFailed` 로 표시하고 목록에서 빼지 않음(조용히 빠지면 표본이 줄어 「적용 불가 통과」 쪽으로 밀린다) · 실패 기업의 업종 코드는 "" · `laneBPriceScreen` 의 생산 호출과 조립기 경계 시험 ·
  `assemble_lanea.go` 의 「CandidateA 만」 주석 · 위 b1 · b3 시험.
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4) · 옛 KR 상태에 대한 `verify`(KR `run` 은 아직 거부라 상태 없음 — 상태 디렉터리는 읽지 않았다).

## 33. S5 — 감사의견 「한정」 부정 규칙(D10 76) — Manager 독립 검증(2026-12-08, 커밋 `4f3b18189` → 병합 `f8fb499e6`)

- **범위**: 생산 `opendart_audit.go` 하나(`dartAuditNegated` 와 상수), 시험 `opendart_audit_s5_test.go`(새) · `opendart_audit_s4_test.go`(D10 76 으로 뒤집힌 5행), analysis 산출물. 호출자 0 유지(판정 편입은 W3c). 실 API 호출 0.
- **직접 실행**(검증 워크트리 `a233-lot3` @ `4f3b18189`): `go vet` 통과 · 패키지 시험 최상위 PASS 426 · FAIL 0. 병합 트리(W3a + S5): PASS 437 · FAIL 0.
- **사람이 준 시험 넷 · 새는 꼴 셋**: `TestDartAuditD1076HumanFour` · `TestDartAuditD1076LeakForms` 로 고정됨을 확인(구현자 변이 x0 「예외 삭제」 가 LeakForms 에서 CAUGHT).
- **실표본 전후 대조**(구현자 측정 `analysis/measurements/s5-audit-ab.txt`, Manager 는 읽기만): 감사의견 fixture 7개 판정 변화 0. 부정문 갈래를 지나는 실표본은 0개라 새 창 · 낱말 · 예외는 **실표본으로 재지 못했다**(합성 입력뿐).
- **합성 입력에서 비적정 → 통과로 느슨해진 것 8**: 넷은 D10 76 이 의도한 것(12자 경계 행 셋 + 「한정되는 것으로 해석되지 않습니다」). **넷은 의도하지 않은 꼴**(리뷰가 찾음, D10 74 의 10자에서는 비적정이었음):
  「적정(연결), 한정(별도) - 강조사항 없음」(쉼표 · 괄호 · 하이픈이 경계가 아니고 「없」 이 11자째) · 「(별도)한정감사의견을 표명하지 않을 수 없었습니다」(예외는 「한정」 바로 뒤 「의견」 만) ·
  「(별도)한정｡ 계속기업 불확실성 없음」(반각 「｡」 U+FF61 이 경계가 아님) · 「한정」 과 「의견」 사이에 폭 없는 공백(U+200B)이 낀 꼴.
  이 로트 전부터 있던 것: 「적정의견이 아님」 · 「적정의견 표명 거절」 이 통과(「적정」 쪽에는 부정 처리가 없음) · 서식 문자가 「한」 과 「정」 사이에 끼면 「한정」 자체를 못 찾음.
  → 규칙 모양을 바꾸는 일이라 고치지 않고 **사람에게 물음(2026-12-08, 답 대기 — W3c 판정 편입 앞)**. Manager 권장: 「한정감사의견」 을 예외에 · 서식 문자(ZWSP · BOM · soft hyphen) 제거 · 「｡」 를 경계에 · 「적정」 뒤 부정(「아니 · 거절」)은 확인 불가로. 쉼표 · 하이픈 경계는 권하지 않음(정상 문장을 끊음).
- **Manager 독립 변이 6 = CAUGHT 5 · SURVIVED 1**(`analysis/harness/s5_mutation/manager_mutate.py`, 기록 `analysis/mutation/s5-manager-mutations.txt`. 무변이 대조군 전후 GREEN, 원본 sha256 `62397cb7…` 전후 같음, 사본 삭제 확인. 시험 범위는 구현자 하네스와 같은 `-run '^TestDartAudit'`):

    | id | 변이 | 결과 |
    |---|---|---|
    | m1 | 앞 창 「면제」 가 「한정의견」 예외를 이김(예외를 뒤 창에만) | CAUGHT |
    | m2 | 「면제」 가 「한정」 바로 앞에 붙어야만 부정 | CAUGHT |
    | m3 | 뒤 창 「않」 을 「않습」 으로 좁힘 | CAUGHT |
    | m4 | 앞 창 「면제」 를 「면」 으로 넓힘 | **SURVIVED** |
    | m8 | 「한정」 바로 뒤 글자의 문장 경계를 안 봄 | CAUGHT |
    | m9 | 「한정」 바로 앞 글자의 문장 경계를 안 봄 | CAUGHT |

  - **m4**(시험 누락, 느슨해지는 쪽): 앞 창에 「면」 만 있고 「면제」 는 아닌 입력(예: 「전면 한정됨」)에서 비적정을 단언하는 시험이 없다. 구현자 변이 b0(「면제」 삭제)는 잡히지만 낱말을 넓히는 변이는 안 잡힌다 → 위 사람 결정 뒤의 감사의견 후속 로트(또는 W3c)에서 한 행으로 닫는다.
- **구현자 보고의 FLM 처분 확인**: `opendart_audit.go` 는 change base `6a58cdd29` 에 없는 파일(새 도구 디렉터리)이라 gate ⑤ 대상이 아님 — `Function Logic Map: not-applicable`. 편집 전 · 후 AST 는 `analysis/ast-evidence/s5--dartAuditNegated.*` 에 남음(분기 6 → 9).
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4). OpenDART 실응답에 위 꼴이 실제로 나오는지는 재지 않았다(승인 호출 예산 밖).


## 34. V1 — 레인 B 물타기를 ATR 로(D10 77 · 78) — Manager 독립 검증(2026-12-08, 커밋 `714fd2af1` → 병합 `0781fc9ef`)

- **중단과 재개**: 구현자는 세션 중단으로 미커밋 상태에서 한 번 멈췄고(작업물은 워크트리에 그대로), Manager 가 규칙 변경 없이 재개시켰다. 구현자는 남은 변이 사본 0 · 떠 있는 `go test` 0 을 확인하고 무변이 대조군을 다시 잰 뒤 이어서 마쳤다.
- **시험 재실행(Manager, 고정 워크트리 `a233-lot3` @ `714fd2af1`)**: `go vet` rc 0 · `rtk proxy go test -count=1 -v ./tools/a233-lane-paper-compare/` rc 0, 최상위 PASS 437 · FAIL 0, 하위 PASS 375 · FAIL 0, panic 0 — 구현자 보고와 같음.
  병합 뒤 트리(`0781fc9ef`, S5 포함)에서도 vet rc 0 · 최상위 PASS 443 · FAIL 0.
- **범위**: 생산 편집은 `laneb.go`(상수 셋 · `laneBSignals` 의 발동 판정과 결측 갈래 · `averaging` 수량) · `rules.go`(`atr14` 새 함수) · `account.go`(`roundHalfEven` 새 함수 · 주석 한 줄)뿐. 손절 · 목표 · 분할 매도(V2 범위)는 안 건드림. design · proposal · spec · tasks · review 편집 0.
- **골든**(`testdata/a233-lot1a-clean-ledger-golden.json`, Manager 가 전후 JSON 을 직접 대조): 바뀐 값 21개 전부 `kr_avg` 세계의 계좌 `B`(`accounts[1]`) 포지션 · 현금과 3일차 `B` 체결. `kr` · `us` 세계와 계좌 `A` · `B-noavg` 는 변화 0.
- **전후 측정**(구현자 `analysis/measurements/v1-averaging-atr-ab.txt`, Manager 는 읽기만): 기존 시험 세계에서 계좌 `B` 물타기 주문 6 → 0(고유 입력 기준). 6건 모두 「하락 폭이 1.5 × ATR14 에 못 미침」(시험 세계 ATR 70 → 105원 하락 필요, 실제 20.4 ~ 49원) — ATR 결측 0건, 수량 축소가 원인 아님.
  `B-noavg` 는 물타기 밖 결과 차이 0 · 한쪽에만 있는 열쇠 0. **한계**: 합성 입력(TR 이 70 으로 일정)이라 실제 종목의 발동 빈도는 말하지 않는다 — 「계좌 `B` 의 물타기가 실제로 0 건이 되는가」 는 5.2 실호출 뒤에만 답할 수 있다.
- **Manager 독립 변이 8 = CAUGHT 7 · SURVIVED 1**(`analysis/harness/v1_mutation/manager_mutate.py`, 기록 `analysis/mutation/v1-manager-mutations.txt`. 구현자 변이 31 과 겹치지 않는 자리. 무변이 대조군 전후 GREEN, 원본 sha256 `92ac58ca…` 전후 같음, 사본 삭제 확인):

    | id | 변이 | 결과 |
    |---|---|---|
    | m1 | ATR 을 신호일 D 봉 없이(D−1 까지) 계산 | CAUGHT |
    | m2 | TR 에서 고가 − 저가 항 삭제 | CAUGHT |
    | m4 | 봉 정확히 15개를 결측으로 | CAUGHT |
    | m7 | 반 판정을 단위와 무관한 0.5 로 | **SURVIVED** |
    | m8 | 짝홀을 배수가 아니라 값의 분자로 봄 | CAUGHT |
    | m9 | 발동을 종가 대신 저가로 잼 | CAUGHT |
    | m10 | 수량 기준을 총 보유 수량으로 | CAUGHT |
    | m12 | 결측 사유 문자열을 바꿈 | CAUGHT |

  - **m7**(시험 누락): `roundHalfEven` 을 가격 단위 0.01 에서 「반을 넘으면 올림」 으로 단언하는 행이 없다(변이는 단위 0.01 에서 언제나 내림이 됨). V1 생산 경로는 KR(단위 1)만 써서 지금 결과는 안 바뀌지만, V2 가 이 함수를 달러 손절 · 목표에 쓰므로 **V2 에서 단위 0.01 올림 행으로 닫는다**.
- **구현자가 올린 것의 처분**:
  - ATR 이 0 에 가까우면(평탄한 봉 — 1.5 × ATR 이 반올림으로 0) 발동가 = 직전 매수가가 되어, 종가가 직전 매수가와 같은 날 하락 없이 물타기 주문이 난다(실측: 평탄 15봉 · 종가 = 직전 매수가 → `B` 1주). 문자 그대로의 규칙이라 고치지 않음.
    v6 참조 구현은 `if not atr` 로 ATR 0 을 결측처럼 건너뛴다 — 규칙을 더하는 일이라 **사람에게 물음**(D10 81 G7).
  - 3차를 다 쓴 종목 · 논리 손절 판정 불가 종목도 ATR 결측이면 매일 `atr_unavailable` 이 남는다(결측 검사가 앞). D10 77 의 「보유 종목마다 하루 한 번」 그대로 — 리포트(W3c)에서 사유가 섞이지 않게 묶는다.
  - ATR 입력 품질: 빠진 거래일이 있으면 더 오래된 종가로 TR 을 재서 ATR 이 커지고, 고가 < 저가 봉도 `parsePrice` 를 통과한다. 이 로트 범위 밖 — runbook(5.1) 한계에 적는다.
  - design D10 77 의 「고가 · 저가가 빠졌으면 결측」 은 실제와 다르다: `parseSeries` 가 그런 봉을 거절하고 보유 종목이면 `SignalPhase` 가 단계 전체를 멈춘다(더 엄격). 생산 경로의 결측은 「봉 15개 미만」 뿐 — D10 77 에 정정 줄을 더함.
- **FLM**: `laneb.go` · `rules.go` · `account.go` 는 change base `6a58cdd29` 에 없는 새 도구 디렉터리라 gate ⑤ 대상이 아님 — `Function Logic Map: not-applicable`. 편집 전 · 후 AST 는 `analysis/ast-evidence/v1--*` 에 남음(`laneBSignals` 분기 17 → 20).
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4). 구현자 gstack 리뷰는 completed:false(Codex 미실행 · lot 기준 gate-diff 불가 · 탐색 QA 대상 없음)로 기록됨 — CRITICAL 0.

## 35. V2 — 손절 · A 목표 · B 분할 매도를 진입 ATR 로(D10 78 · 79 · 81) — Manager 독립 검증(2026-12-08, 커밋 `10a5d79b1` + 수리 `53794cd07` → 병합 `a09e33a90`)

- **시험 재실행(Manager, 고정 워크트리 `a233-lot3`)**: `10a5d79b1` 과 `53794cd07` 각각 `go vet` rc 0 · `rtk proxy go test -count=1 -v ./tools/a233-lane-paper-compare/` rc 0, 최상위 PASS 458 · FAIL 0, 하위 PASS 404 · FAIL 0, panic 0 — 구현자 보고와 같음. 병합 뒤 트리(`a09e33a90`)도 vet rc 0 · 458 / 0.
- **범위**: 생산 편집은 `account.go` · `account_day.go` · `lanea.go` · `laneb.go` · `report.go` · `rules.go`, 문서는 `proposal.md` · spec delta. 패키지와 change 디렉터리 밖 변경 0(`git diff --name-only` 로 확인). design · tasks · review 편집 0. 물타기 발동 · 수량(V1), 절반 매도 수량, B 분할 매도 수량, 국면 축소, 논리 손절은 안 건드림.
- **Manager 가 diff 를 읽어 확인한 것**: 손절선은 `openPosition` 이 포지션을 열 때 한 번 정해 `stop_price` 에 저장하고 `stopAt` 은 그 값만 읽음(평단 · 당일 ATR 을 안 봄). 진입 ATR 은 신호 단계에서 주문 `atr` 에 분수 표기(`RatString`)로 실려 체결 때 옮겨짐 — 10진 반올림 없음.
  `laneATarget` 은 52주 고가 ≤ 체결가이면 2 ATR 쪽 + `high52_below_entry`, 아니면 min. B 단계 = `roundHalfEven(평단 + k × 진입 ATR)`. `CheckRecords` 가 `entry_price` · `stop_price` · `entry_atr` 없는 포지션과 `atr` 없는 신규 매수 주문을 거절. spec 시나리오 「물타기 뒤의 손절은 새 평단으로 잰다」 → 「물타기 뒤에도 손절선은 진입 때 값」.
- **병합 전 수리 1(Manager 브리프의 오류)**: 첫 커밋은 체결 시점 손절선 ≤ 0 을 `openPosition` 오류로 처리해 단계 전체가 멈췄다(브리프가 「오류로 드러낸다」 고 지시함). 단계가 안 쓰이면 대기 주문이 그대로 남아 다음 실행도 같은 오류 — 한 주문이 그 시장을 영구히 세운다.
  수리 `53794cd07`: `placeBuy` 가 새 포지션을 여는 매수의 체결가 기준 손절선이 안 서면 `not_held` / `stop_not_positive` 를 남기고 그 주문만 안 삼(장부 불변 · 주문 소비 — `fillDay` 가 매수 주문을 처음에 모두 꺼내므로 다른 「안 삼」 갈래와 같은 관례). `openPosition` 오류는 방어선으로 남음. 리포트 「ATR 결측 — 손절선 미정」 줄 끝에 「손절선 0 이하」 건수.
- **전후 측정**(구현자 `analysis/measurements/v2-stops-atr-ab.txt`, Manager 는 읽기만 — 기존 시험 세계): 신규 진입 주문은 짝 지은 것 전부 같은 값(수리 뒤 292), ATR 결측으로 안 산 사건 0. 손절 3 → 3(같음 1 · 가격만 바뀜 2). 익절 106 → 44 — 사라진 62 는 전부 레인 B 1단계(평단 +3% → 평단 + 1 ATR 로 멀어져 시험 분봉 고가가 안 닿음).
  **한계**: TR 이 거의 일정한 합성 입력이라 실제 종목의 손절 · 익절 빈도를 말하지 않는다(5.2 실호출 뒤).
- **구현자 변이 44 전부 CAUGHT**(수리 뒤 전체 재실행, V1 Manager 생존 m7 포함 — `TestRoundHalfEvenCentUnit` 이 잡음).
- **Manager 독립 변이 10 = CAUGHT 7 · SURVIVED 3**(`analysis/harness/v2_mutation/manager_mutate.py`, 기록 `analysis/mutation/v2-manager-mutations.txt`, 대상 `53794cd07`. 무변이 대조군 전후 GREEN, 원본 sha256 `d49b051f…` 전후 같음, 사본 삭제 확인):

    | id | 변이 | 결과 |
    |---|---|---|
    | k1 | 52주 고가 = 첫 매입가(같음)일 때 경계를 안 탐 | CAUGHT |
    | k3 | 손절 체결의 규칙 값(level)에 손절선 대신 체결가 | **SURVIVED** |
    | k6a | 레인 A: ATR 결측 후보가 하루 2건 한도를 차지 | **SURVIVED** |
    | k6b | 레인 B: ATR 결측 후보가 하루 2건 한도를 차지 | **SURVIVED** |
    | k7a · k7b | 주문에 싣는 진입 ATR 을 소수 둘째 자리로 반올림(A · B) | CAUGHT |
    | k9 | 진입 ATR 0 을 원장 검증이 받음 | CAUGHT |
    | k11 · k12 | 목표 · 분할 매도 체결에 규칙 값을 안 적음 | CAUGHT |
    | k14 | 리포트가 물타기 금지의 ATR 결측도 진입 결측으로 셈 | CAUGHT |

  - **k3**(시험 누락): 갭 하락으로 시가에 체결된 손절(체결가 < 손절선)에서 `level` = 손절선을 단언하는 행이 없다. 생산 코드는 `t.Level = p.StopPrice` 로 맞음.
  - **k6a · k6b**(시험 누락): 「ATR 결측 검사를 하루 2건 한도보다 앞에 둠 — 못 사는 후보가 한도를 차지하지 않게」 가 주석으로만 있고, 결측 후보 뒤의 후보가 실제로 사지는지를 단언하는 시험이 없다. 생산 코드의 순서는 맞음.
  - 셋 다 **W3b 에서 시험 행으로 닫는다**(tasks).
- **구현자가 올린 것의 처분**:
  - `avg_lowered` 표지는 `Tranches > 0` 이면 붙는다(평단이 뒤에 다시 올라도) — D10 79 의 Manager 읽기 그대로.
  - 손절이 진입가 − 3 ATR 로 고정이라 물타기 2 · 3차는 ATR 이 일정하면 닿지 않는다(1차가 발동가보다 1% 아래 지정가로 체결되므로 2차 발동가 = 1차 체결가 − 1.5 ATR < 손절선). 사람이 정한 규칙의 결과이고 가드는 없다(D10 78 「별도 가드를 두지 않는다」) — 2026-12-08 사용자에게 알림.
  - V2 이전 원장을 옮기는 길 없음(읽을 때 거절) — 실 원장이 아직 없어 그대로(D10 81).
  - 리포트의 「손절 · 목표 · 분할 매도 체결」 은 체결마다 머리의 한 줄에 이어 붙는다 — 기간이 길면 매우 길어진다. 천 단위 구분자도 없다. **W3c(리포트 로트)에서 정리**.
  - 52주 고가가 진입가보다 한 틱만 높으면 목표도 한 틱(V2 이전부터 같은 동작, v6 참조 구현도 같음) — 그대로.
- **규칙 위반 가능 건 1(사용자에게 보고)**: 구현자가 띄운 gstack red-team 하위 에이전트가 `ls -la ~/.local/share/tossos-a233/` · `ls ~/.local/share/tossos-a233/state` 를 실행했다(「상태 디렉터리를 읽지 않는다」). 출력은 둘 다 「No such file or directory」 — 디렉터리가 없어 읽힌 내용은 없다. `~/.config/tossos-a233` · `~/.config/tossctl` 에 닿은 호출은 0(구현자가 그 에이전트 기록 18 호출을 확인).
  이후 구현자 브리프에는 「하위 에이전트 프롬프트에도 이 규칙을 적는다」 를 넣는다.
- **FLM**: 고친 파일은 change base `6a58cdd29` 에 없는 새 도구 디렉터리라 gate ⑤ 대상이 아님 — `Function Logic Map: not-applicable`. 편집 전 · 후 AST 는 `analysis/ast-evidence/v2--*` 에 남음. 구현자 메모: 종결 때 gate ⑤ 가 고친 시험 함수의 번들을 요구하면 그때 대응한다.
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4). 수리 커밋 뒤 gstack 재리뷰는 안 함(구현자 gstack 리뷰는 첫 커밋에 1회 — CRITICAL 0 보고).

## 36. S6 — 감사의견 절 경계 부정 · 꼴 예외 · NFKC(D10 80 · 83) — Manager 독립 검증(2026-12-08, 커밋 `267ed3c89` → 병합 `9e8af283e`)

- **순서**: D10 83 의 1(감사의견 비적정이 보유 매도가 됨)의 조건 「부정문·이중 부정 처리」 가 이 로트의 규칙이라 W3c **앞**으로 옮겨 W3b · V3 와 병렬로 돌렸다(생산 파일 `opendart_audit.go` 하나 — 겹침 없음).
- **범위 확인**: 생산 코드는 `opendart_audit.go` 하나 · 기존 시험 한 행(`opendart_audit_s4_test.go`) · 새 시험 파일 하나 · `go.mod` 는 `golang.org/x/text v0.37.0` 한 줄이 indirect → 직접(판 변경 0 · `go.sum` 변경 0). 호출자 연결 없음(편입은 W3c).
- **재실행**(`a233-lot3`, `267ed3c89`): `go vet` rc 0 · 최상위 PASS 475 · FAIL 0 · panic 0. 병합 트리(`9e8af283e`)도 475 · 0.
- **구현자 변이**: 78 전부 CAUGHT(기록 `analysis/mutation/s6-mutations.txt` — 첫 판은 리뷰 하위 에이전트가 패키지에 임시 시험 파일을 만들어 하네스의 「원본 변경」 단언에 걸려 버렸고, 그 수치는 쓰지 않았다고 적혀 있음).
- **Manager 독립 변이**(`analysis/harness/s6_mutation/manager_mutate.py`, 기록 `analysis/mutation/s6-manager-mutations.txt` — 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변): 유효 4 = CAUGHT 3 · 생존 1. (n10 은 내 변이가 컴파일되지 않아 무효 — 셈에서 뺌.)
    | id | 변이 | 결과 |
    | --- | --- | --- |
    | n3 | 연결 · 별도 표지를 「한정」 바로 뒤가 아니라 12자 안 어디든 있으면 비적정으로(넓힘) | **SURVIVED** |
    | n4 | 판정 용어 꼴을 12자 안 어디든 「의견」 이 있으면 꼴로(넓힘) | CAUGHT |
    | n6 | 「적정」 없음 **또는** 부정 → **그리고** | CAUGHT |
    | n7 | 줄바꿈 표시를 안 내림 | CAUGHT |
  - **n3**(시험 누락): 「한정되지 않습니다(별도)」 처럼 표지가 「한정」 에서 떨어져 있는 문장이 지금은 부정으로 지워지는데(생산 코드는 `HasPrefix` — 맞음), 그 문장을 단언하는 시험이 없다. LS1 이 매도가 됐으므로 이 방향(오탐)은 「멀쩡한 보유를 팖」 이다. **W3c 에서 시험 행으로 닫는다.**
- **바뀐 기존 시험 1행**: 「적정의견. 한정되지 아니합니다」 pass → 확인 불가. 「적정」 뒤 12자 창을 절 경계에서 끊지 않기 때문이다(D10 80 원문에 「적정」 쪽 절 규칙은 없음 — 끊으면 「적정의견\n아님」 이 통과로 샘). 매수 차단 쪽이고 매도는 만들지 않는다. 같은 문장의 「않습니다」 꼴은 통과 그대로.
- **사람 결정이 필요해 남긴 것**(구현자 보고 — 사용자에게 보고):
  1. 범위 표지가 **앞에** 붙은 꼴(「(별도)한정 - 강조사항 없음」)은 규칙 밖이라 통과로 샌다. 사람은 뒤붙이 「한정(별도)」 만 말했다.
  2. 판정 용어 꼴을 지우는 「아님」 이 다른 명사의 것이어도 12자 · 같은 절 안이면 지운다(「(별도) 한정의견 - 강조사항 아님」 → 통과).
  3. 닫는 괄호를 절 경계로 보면 「한정(限定)되지 않습니다」 · 「「한정」되지 않습니다」 가 비적정이 된다(오탐 → LS1 매도).
  4. 「적정의견을 표명할 수 없음」 은 통과한다(「적정」 부정 낱말이 「아니 · 아님 · 거절」 셋뿐 — 「없」 을 넣으면 사람 시험 5 「강조사항 없음」 과 충돌).
- **이 로트 밖(기존 코드 — W3c 편입 때 볼 것)**: 공백 삭제가 「대한 정보」 → 「한정」 · 「구체적 정보」 → 「적정」 을 만든다(S3 부터) · 「(당기)」 표지를 원문에서 NFKC 없이 찾아 전각 「（당기）」 면 당기 행을 못 찾는다(확인 불가 — 비적정이어도 매도 없음) · 확인 불가에는 원문 문장이 안 남는다.
- **실표본**: 7건 판정 변화 0. 단 새 갈래(절 경계 · 꼴 부정 · 「적정」 부정)를 지나는 실표본은 0 — 새 규칙은 합성 문장으로만 쟀다(`analysis/measurements/s6-audit-ab.txt`).
- **규칙 어긋남 1(구현자 자진 보고)**: 적대 리뷰 하위 에이전트에게 패키지 안 임시 시험 파일을 허용하는 프롬프트를 줬다(「임시 파일은 사본 · 스크래치에만」 위반). 파일은 지워졌고(`git status` 깨끗 — Manager 확인) 그 사이 돈 변이 판은 버렸다. 금지 경로 접근 0 · 실 API 호출 0.
- **FLM**: `opendart_audit.go` 는 change base 에 없는 새 도구 파일 — `Function Logic Map: not-applicable`. 편집 전 · 후 AST 는 `analysis/ast-evidence/s6--*`.
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4). `dependency-auditor` 는 `not-applicable`(모듈 그래프에 이미 있던 판 그대로 — 새로 받는 것 없음).

## 37. W3b — 레인 B 공시 조립 · 논리 손절 v6(D10 75 · 82) — Manager 독립 검증(2026-12-08, 커밋 `e2fbd39e6` → 병합 `08affde6c`)

- **범위 확인**: 바뀐 경로는 `tools/a233-lane-paper-compare/` 와 이 change 의 `analysis/` 뿐. 새 생산 파일 둘(`assemble_laneb.go` · `logicstop.go`), 고친 생산 파일 여섯(`assemble_lanea.go` · `disclosure_cache.go` · `opendart.go` · `state.go` · `supply_official.go` · `run_cmd.go`). `account.go` · `account_day.go` · `lanea.go` · `laneb.go` · `rules.go` · `report.go` · `internal/` · `cmd/` 변경 0 — V3 와 생산 파일이 겹치지 않는다. 실 API 호출 0.
- **재실행**(`a233-lot3`, `e2fbd39e6`): `go vet` rc 0 · 최상위 PASS 481 · FAIL 0. 병합 트리(`08affde6c`, S6 포함): `go vet` rc 0 · 최상위 PASS 498 · FAIL 0(S6 병합 뒤 475 + W3b 의 새 최상위 시험 23).
- **코드 읽기**(두 새 파일 전부): 논리 손절은 D10 82 원문대로다 — ① `cur.Sign() < 0` 그리고 `ttm(y, q-1).Sign() > 0`, ② 건별 `권면총액 ÷ 자본총계`를 `3/10` 과 비교(이상이면 사유), 근거 접수번호가 없으면 사유를 만들지 않고 판정 불가, 확정 사유가 판정 불가를 이긴다. 조립은 단계 날짜 뒤에 접수된 문서(발행결정 · 주식 총수)를 쓰지 않고, 한도에 걸리면 종목 단위로 미룬다(부분 문서로 판정하지 않음). `Lanes()` 는 여전히 KR 을 거절한다(켜기는 W3c 끝).
- **구현자 변이**: 첫 판 47 = CAUGHT 44 · 생존 2 · 빌드 실패 1 → 수리 뒤 둘째 판 15 전부 CAUGHT(기록 `analysis/mutation/w3b-mutations.txt`). 첫 묶음의 RED 는 구현 뒤 사본에서 만들었다고 적혀 있다(순서 역전 — 자진 기재).
- **Manager 독립 변이**(`analysis/harness/w3b_mutation/manager_mutate.py`, 기록 `analysis/mutation/w3b-manager-mutations.txt` — 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변): 12 = CAUGHT 11 · 생존 1.
    | id | 변이 | 결과 |
    | --- | --- | --- |
    | w1 | ① 최근 분기 영업이익 0 을 적자로(`< 0` → `<= 0`) | CAUGHT |
    | w2 | ① 직전 4분기 합 0 을 흑자로(`> 0` → `>= 0`) | CAUGHT |
    | w3 | ② 정확히 30% 는 사유 아님 | CAUGHT |
    | w4 | ② 확정 사유가 있어도 판정 불가가 섞이면 보류 | CAUGHT |
    | w5 | ② 발행결정을 확인 못 했는데 「사유 없음」 | CAUGHT |
    | w6 | ② 비율 미상 건을 「사유 없음」 | CAUGHT |
    | w7 | 단계 날짜 뒤 접수된 발행결정을 판정에 씀 | CAUGHT |
    | w8 | 목록엔 있는데 쓸 상세가 0건이어도 「확인 끝」 | CAUGHT |
    | w9 | B-noavg 보유 종목이 보유 예외에서 빠짐 | CAUGHT |
    | w10 | 보유가 아닌 신규 후보에도 「상승여력 0 이하」 표지 | **SURVIVED** |
    | w12 | 단계 날짜 뒤 접수된 주식 총수를 씀 | CAUGHT |
    | w14 | 한도로 일부만 받은 종목을 부분 문서로 판정 | CAUGHT |
  - **w10**(시험 누락): 생산 코드는 보유 종목에만 표지를 단다(맞음). 표지는 기록 전용이라 주문에는 닿지 않지만, W3c 가 이 표지로 「상승여력 0 이하 보유」 목록을 만든다 — 그때 신규 후보가 섞이면 목록이 틀린다. **W3c 에서 시험 행으로 닫는다.**
- **병합 전에 확인한 공식 문서 한 건**: OpenDART 공시검색(`list.json`) 개발가이드에 「고유번호(corp_code)가 없는 경우 검색기간은 3개월로 제한」 이라고 적혀 있다. 지금 전환사채 목록 조회(`dartCBWindow` → `dartConvertibleBonds`)는 `corp_code` 없이 12개월을 한 번에 묻는다. 기간을 넘겼을 때의 응답(상태 코드 · 잘린 목록)은 가이드에 없고 **실측도 없다**. 이 로트는 KR 을 켜지 않으므로 병합은 막지 않는다. **KR 을 켜기 전에 창을 3개월 이하로 나눠야 한다 — W3c 필수.**
- **구현자가 남긴 열린 항목**(W3c 또는 그 뒤로):
  1. 위 3개월 제한(창 나누기).
  2. 목록 쪽 캐시가 「총계가 쪽 사이에 바뀜」 에 걸리면 같은 단계 날짜 안에서 풀리지 않는다(쪽마다 날짜 이름 문서 하나).
  3. 레인 A 가 공유 호출 상한을 먼저 써서 레인 B 보유 종목이 미뤄질 수 있다.
  4. 목록 ↔ 상세 대조는 「있음」 만 본다(정정 공시는 접수번호가 다름).
  5. 비교 기업의 재무만 실패해도 업종 코드는 남는다.
  6. 날짜 이름 캐시 문서(cblist · cvbd)가 쌓인다 · 새 단계 날짜마다 비교 기업 호출이 400회 안팎 · 이름이 모호한 종목도 상세를 받는다 · 배당은 달력 기준으로만 기록.
  7. 단계 날짜 뒤 접수된 결정은 무시 · 목록엔 있고 상세가 없으면 판정 불가.
  8. 비교 기업 하나가 깨지면 그 업종 전체가 `fin_filter_invalid`.
  9. KR 일봉 520봉 · 3쪽으로 Toss 호출이 최대 1.5배(미실측).
- **측정**(`analysis/measurements/w3b-measurements.txt`, 시험 세계): 호출 = 보유 10 · 후보 7 · 비교 기업 7 · 시장 2 = 26, 같은 날 재개 0. v6 정의로 더 받는 정기보고서 0. 옛 정의 대비 판정이 바뀐 기록 9 / 14.
- **FLM**: 도구 디렉터리는 change base 에 없다 — `Function Logic Map: not-applicable`. 편집 전 · 후 AST 는 `analysis/ast-evidence/w3b--*`.
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4) · 실 API 호출(3개월 제한의 실제 응답 포함).

## 38. V3 — 절반 내림 · 사다리 누적 · ATR 하한(D10 82 · 83 · 84) — Manager 독립 검증(2026-12-08, 커밋 `f5fe0020a` → 병합 `7ed255f11`)

- **범위 확인**: 생산 파일 다섯(`account.go` · `account_day.go`(호출 한 줄) · `lanea.go` · `laneb.go` · `rules.go`), 새 시험 둘(`v3_rules_test.go` · `v3_appendix_c_test.go`), 기대값을 바꾼 기존 시험 9 + 골든 2, `proposal.md` 문장. `report.go` · `assemble_*` · `opendart*` · `disclosure_cache.go` · `state.go` · `supply_official.go` · `run_cmd.go` 변경 0 — W3b 와 겹치지 않는다. 실 API 호출 0.
- **재실행**(`a233-lot3`, `f5fe0020a`): `go vet` rc 0 · 최상위 PASS 470 · FAIL 0. 병합 트리(S6 · W3b 포함): `go vet` rc 0 · 최상위 PASS 510 · FAIL 0(498 + V3 의 새 최상위 시험 12).
- **코드 읽기**(생산 diff 전부) — 회신 대조:
  - 절반: `halfQty` — 정수 보유는 1주 단위, 아니면 0.01주 단위 내림, 0 이면 보유 전량 + 사유 꼬리 `half_unavailable`. 목표 1/2 와 60일선 절반 둘 다 같은 함수(D10 83 2).
  - 사다리: 분모 = `ladder_base`(첫 단계에 처음 닿은 판정의 시작 보유, 한 번 저장) ÷ 7, 누적은 정확 분수, 판 만큼만 뺌, 단계 번호 상한 7, 8단계 가격에서는 팔지 않고 `ladder_exhausted` 한 번(D10 83 3 · 4, D10 84 「물타기 뒤 불변」).
  - ATR: `effATR = max(ATR14, 0.0266667 × D 종가)` 를 진입 ATR 과 물타기 발동가 양쪽에, `3 × ATR_eff > 0.25 × D 종가` 면 `stop_too_wide` 로 진입 주문 없음(하루 2건 한도 앞). 이미 연 포지션은 소급 없음(D10 83 6, D10 84 「가격 = 신호일 종가」).
  - 「발동가 ≥ 직전 매수가」 가드가 남아 있다 — D10 83 이 「남아 있어도 무해(v9 부록 B 에 같은 검사)」 로 적어 둔 그 가드다. 하한 뒤에는 종가 12.5원 아래에서만 닿는다.
- **구현자 변이**: 넷째 판까지 61 전부 CAUGHT(첫 판 56 = CAUGHT 47 · 생존 4 · 빌드 실패 5 → 시험을 더하고 손짓을 고쳐 닫음. 기록 `analysis/mutation/v3-mutations.txt`).
- **Manager 독립 변이**(`analysis/harness/v3_mutation/manager_mutate.py`, 기록 `analysis/mutation/v3-manager-mutations.txt` — 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변): 17 전부 CAUGHT. 첫 판에서 v12 · v13 은 내 변이가 컴파일되지 않아(쓰지 않는 변수) 손짓을 고쳐 둘만 다시 돌렸다.
    | id | 변이 | 결과 |
    | --- | --- | --- |
    | v1 | 절반: 정수 주도 0.01주 단위로 내림 | CAUGHT |
    | v2 | 절반: 내림 0 이어도 전량으로 안 바꿈 | CAUGHT |
    | v3 | ATR_eff 를 min 으로 | CAUGHT |
    | v4 | 3 ATR = 정확히 25% 도 진입 금지 | CAUGHT |
    | v5 | 진입 ATR 에 하한 미적용 | CAUGHT |
    | v6 | 물타기 발동가에 하한 미적용 | CAUGHT |
    | v7 | 사다리 분모를 매번 현재 보유로 | CAUGHT |
    | v8 | 판 뒤 누적 나머지를 버림 | CAUGHT |
    | v9 | `ladder_base` 를 단계마다 현재 보유로 덮어씀 | CAUGHT |
    | v10 | 사다리 소진 사유를 분봉마다 남김 | CAUGHT |
    | v11 | 사다리 소진을 7단계 가격에서 남김 | CAUGHT |
    | v12 | 60일선 전량 매도에 사유 꼬리 없음 | CAUGHT(2판) |
    | v13 | 원장 읽기: 누적분 1 단위 이상을 받아 줌 | CAUGHT(2판) |
    | v14 | 원장 읽기: 단계 번호만 있고 시작값 없는 원장을 받아 줌 | CAUGHT |
    | v15 | 같은 단계 재판정에 다시 누적 | CAUGHT |
    | v16 | 단계 몫을 소수 4자리로 내림(4주 사다리가 넷째 주를 못 팖) | CAUGHT |
    | v17 | 60일선 절반을 옛 올림으로 | CAUGHT |
- **바뀐 주문 수**(D10 83 요구 — `analysis/measurements/v3-half-ladder-ab.txt`, 기존 시험 458개 전후, 중복 제거 · 괄호는 호출 단위): 절반 매도 체결 8(47) → 8(47), 전량으로 바뀐 것 0, 수량 합 −6.0005. 분할 매도 체결 11(63) → 11(63), 수량 합 464 → 453. 신규 진입 주문 95(292) → 95(292), 짝지은 292 중 하한으로 ATR 이 오른 것 84 · 상한으로 막힌 것 0. 물타기 주문 3(6) → 3(6).
  한계(구현자 기재): 기존 시험 세계에는 「1주 보유가 목표에 닿음」 · 「7단계 완료」 가 없어 그 갈래는 V3 새 시험만 덮는다.
- **부록 C 69건**(`analysis/measurements/v3-appendix-c-map.txt`, 행 69 확인): Go 시험 51 · 다른 로트 소유 12 · 해당 없음 3(C44 · C45 · C50) · 불일치 3(C27 · C28 — 부록은 `entry_atr` 결측 포지션을 건너뛰고 a233 은 원장을 거절 / C55 — 부록 0.1428 은 넷째 자리 자름의 산물, a233 은 1/7). 최종 재집계는 4.3.
- **기대값을 바꾼 기존 시험 9 · 골든 2**: 전부 규칙 변경의 귀결(내림 · `ladder_base ÷ 7` · 하한이 걸린 진입 ATR · `stop_not_positive` 행이 `stop_too_wide` 로)이고 약해진 단언은 못 찾았다.
- **사람 결정이 필요해 남긴 것**(사용자에게 보고):
  1. **레그 2 · 3 매수도 사다리 밖**: 레그 1 만 산 상태에서 1단계에 닿으면 `ladder_base` 가 레그 1 수량으로 굳고, 그 뒤 레그 물량은 사다리로 팔리지 않는다. D10 84 는 물타기만 말했다.
  2. **저장 필드 넷**: D10 83 「저장 필드는 셋이다」 인데 `ladder_exhausted`(사유를 한 번만 남기는 표시, 수량 계산에 안 쓰임)가 더 있다.
  3. **ATR 0**: 진입은 결측으로(주문 없음), 물타기 발동가는 하한으로 채워 판정한다(v9 참조 구현은 0.1% 가드로 건너뜀 — D10 83 「0.1% 과소 가드는 하한이 대신」 대로면 지금이 맞음).
- **이 로트 밖(W3c 리포트 로트로)**: `report.go` 가 새 사유를 표시하지 않는다 — `target_full:half_unavailable` 이 손절 · 목표 체결 줄과 목표 도달 통계에서 빠지고, `stop_too_wide` · `ladder_exhausted` · `trigger_not_below_last_buy` 는 리포트에 안 나온다.
- **원장 호환**: `sell_steps > 0` 인데 `ladder_base` 가 없는 V3 전 원장은 읽을 때 거절한다(이전 경로 없음). 레인 B 는 KR 전용이고 KR `run` 은 켠 적이 없어 그런 원장은 없을 것으로 본다 — 상태 디렉터리는 열지 않았으므로 **확인은 아니다**. 5.2 첫 실호출 앞에서 다시 적는다.
- **gstack 리뷰**: 구현자가 3회 돌렸고 3회 상한에 닿아 「수렴 안 됨」 으로 기록했다(3회차 지적은 시험 · 주석만 수리, 4회차 없음). 남긴 낮은 등급: 가드 사건이 종가 12.5원 아래에서 매일 남음 · `ladder_base` 오류 문구의 낱말 · 아주 싼 종목(종가 6.25원 미만)에서 손절선이 진입가로 맞춰질 수 있음.
- **FLM**: 도구 디렉터리는 change base 에 없다 — `Function Logic Map: not-applicable`. 편집 전 · 후 AST 는 `analysis/ast-evidence/v3--*`(분기 수 CheckRecords 32 → 40 · takeProfitAt 11 → 16 · entryATR 2 → 3 · laneASignals 19 → 20 · laneBSignals 22 → 25 · fillDay 49 → 49).
- **실행하지 않은 것**: `make gate` · `go test ./...` · Codex 외부 리뷰(4.4).

## 39. W3c-B — 리포트: V3 새 사유 · 머리 경고 · 상승여력 · 논리 손절 기록(D10 82 · 83, review §35 · §37 · §38) — Manager 독립 검증(2026-12-09, 커밋 `54391c54d` → 병합 `431efe7af`)

- **범위 확인**: 생산 파일은 `report.go` 하나(+292 −19). 새 시험 `w3cb_report_test.go`, 바뀐 `report_test.go` · 골든 하나, 공용 변이 하네스 `w2c_mutation/mutate.py` 의 메모리 상한(아래). 패키지 밖 변경 0. W3c-A 브랜치와 시험 병합(`git merge-tree`) 충돌 0 — 공용 하네스 수정은 두 브랜치에서 blob 이 같다.
- **재실행**: 병합 트리(`431efe7af`) `go vet` rc 0 · 최상위 PASS 518 · FAIL 0 · 하위 PASS 453 · FAIL 0(기준선 510 + 새 최상위 시험 8, 메모리 상한 6G scope 안에서 46 s). 구현자 기록과 같다.
- **코드 읽기**(생산 diff 전부):
  - `groupThousands` 는 표기만 바꾼다(부호 · 소수부 그대로). `rat` 은 `RatString` 으로 되돌려 같은 글자가 아니면 리포트 전체를 실패시킨다 — 손댄 상태를 조용히 받지 않는다.
  - `marketList` 는 「기록 없음」(상태 0) · 「0」(관측한 0) · 「레인 B 는 KR 전용」(해당 없음)을 가른다.
  - `upsideNonPositive` 는 보유 기록만, 표지가 양수면 실패, 정밀식을 못 낸 보유는 「없음」 에 섞지 않고 따로 센다. `logicStopRecords` 는 판정 불가(nil) · 사유 없음("") · 전환사채 · 그 밖을 가르고, 문턱 아래 비율은 실패.
  - `v3ReasonLines` 의 물타기 사유는 모르는 코드를 「그 밖 <code>」 로 적는다(조용히 빠지지 않음). **익절 · 손절 쪽 `exitPhrase` 는 모르는 사유를 여전히 빼고 센다**(구현자 d — 아래 잔여).
- **구현자 변이**: 63 전부 CAUGHT(첫 판 57 · 생존 4 · 빌드 실패 2 → 시험 행을 더하고 손짓을 고쳐 둘째 판에서 6 전부 CAUGHT, KILLED 0. 기록 `analysis/mutation/w3cb-mutations.txt`). 첫 판 57 은 시험을 더하기 전 트리에서 잰 값이다.
- **Manager 독립 변이**(`analysis/harness/w3cb_mutation/manager_mutate.py` — 구현자 목록을 보지 않고 diff 에서 고름, 로트 브랜치의 공용 하네스를 써서 상한 6G 안 · 무변이 대조군 앞뒤 GREEN · 원본 sha256 `3fbf7183…` 불변 · 사본 삭제, 기록 `analysis/mutation/w3cb-manager-mutations.txt`): **17 중 CAUGHT 16 · SURVIVED 1**.
    | id | 변이 | 결과 |
    | --- | --- | --- |
    | g1 | 쉼표 자리 한 칸 밀림 | CAUGHT |
    | g2 | 맨 앞 쉼표 | CAUGHT |
    | g3 | `RatString` 되돌림 검사 삭제 | CAUGHT |
    | g4 | 레인 A 줄에서도 US 를 「KR 전용」 으로 | CAUGHT |
    | g5 | 상승여력 목록에 신규 후보가 섞임 | CAUGHT |
    | g6 | 상승여력 0 을 상태 결함으로 | CAUGHT |
    | g7 | 문턱 위 비율을 결함으로 · 아래를 받음 | CAUGHT |
    | g8 | 사유 없음을 판정 불가에 섞음 | CAUGHT |
    | g9 | 전량 익절 건수를 안 셈 | CAUGHT |
    | g10 | `stop_too_wide` 를 손절선 0 이하에 섞음 | CAUGHT |
    | g11 | 물타기 줄에 같은 계좌 · 종목 반복 | CAUGHT |
    | g12 | 「자동 판정 없음」 이 머리 첫 줄이 아님 | CAUGHT |
    | g13 | 전량 익절 문장에 수량 대신 1주 고정 | CAUGHT |
    | g14 | 항목을 한 줄에 이어 붙임 | CAUGHT |
    | g15 | 사다리 소진을 사건 종류(`EventHeld`) 안 보고 셈 | **SURVIVED** |
    | g16 | 약식 · HOLD 보유를 못 냄으로 안 셈 | CAUGHT |
    | g17 | 상승여력 절: 기록 없음을 「없음」 으로 | CAUGHT |
  - **g15 처분 — 잔여(W3c-C 에 넘김, 시험 한 줄)**: `ladder_exhausted` 를 쓰는 생산 자리는 `account.go:968` 하나이고 늘 `EventHeld` 다. 그래서 종류 검사는 지금 입력에서는 결과를 바꾸지 않고, 시험에 「held 아닌 사건 + 이 사유」 행이 없어 살아남았다. 안전이 「쓰는 자리가 하나」 에 기대고 있으므로 동등 변이로 넘기지 않는다 — 표시 줄(판정 아님)이라 이 로트는 열어 두고, `w3cb_report_test.go` 의 사다리 픽스처에 그 행을 더하는 일을 W3c-C 에 넣는다.
- **리포트 문구 ↔ 사람 결정 원문 대조**(구현자가 대조 안 했다고 밝힌 것 — design.md 에서 찾음):
  - 원문 그대로: 「자동 판정 없음(표본 전)」(D10 82) · 「사다리 소진(7단계 종료)」(D10 83) · 「발행액 ÷ 자기자본 ≥ 30%」 · 「추정 하향 … 자동화 안 함, 사유로만 기록」(D10 82).
  - 원문에서 바꾼 것 하나: D10 83 의 사유는 「`1주 포지션, 절반 불가로 전량 익절`」 인데 리포트는 「<수량>주 포지션, 절반 불가로 전량 익절」 — 1주 보유면 글자가 같고, US 소수 주(0.01주 등)에서는 수량이 들어간다. 「1주」 를 고정하면 소수 주에서 거짓이 되므로 받아들임(g13 이 이 자리를 잡음). 사람에게 보고.
  - 원문에 없는 라벨(구현자가 지은 것 — 사유 코드 계약이 아니라 절 · 줄 이름): 「60일선 이탈 절반 축소 — 절반 불가로 전량 매도」(원문은 「60일선 이탈 절반 축소도 같은 처리(1주면 전량)」) · 「3 × ATR_eff 가 D 종가의 25% 초과」(원문 「가격의 25%를 넘으면」) · 「상승여력 못 냄」 · 「논리 손절 기록」 · 「그 밖 사유」 · 「사유 없음」 · 「물타기 안 함」. 뜻이 원문과 어긋나는 것은 못 찾았다.
- **골든**: 옛 줄 10 → 새 줄 30(쉼표만 바뀐 줄 7 · 문구가 늘어난 기존 줄 3 · 새 줄). 구현자가 쉼표를 지운 뒤 표 · 차이 줄 29줄의 숫자 불변을 대조함(`analysis/measurements/w3cb-report-golden-diff.txt`) — Manager 는 그 파일이 병합 트리의 골든 diff 와 같은지만 보지 않았고 **다시 계산하지 않았다**(g1 · g2 가 쉼표 자리를, 골든 시험이 숫자를 잡는다).
- **공용 변이 하네스의 메모리 상한**(`w2c_mutation/mutate.py` `run()` — 두 로트가 같은 글자로 넣음): 시험을 `systemd-run --user --scope -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue` 안에서 돌리고 `signal: killed` 는 `KILLED` 로 따로 센다. 2026-12-08 상한 없는 W3c-A 변이 X01 이 호스트 OOM 을 세 번 냈다(15:52 · 16:22 · 16:53 — 커널 로그). 이 로트의 판들에서 KILLED 는 0. 규칙은 `docs/WORKFLOW.md` 「변이 · 반복 시험은 메모리 상한 안에서」(main `d645ccde4`).
- **순서**: RED(`w3cb-red.txt` 15:32)는 `report.go` 편집(15:43) 전 — 구현자 판정, mtime 근거. 시험 `TestW3cbBadRecordValuesFailReport` 는 RED 뒤 적대 리뷰 수리 때 들어옴.
- **구현자가 올린 것의 처분**(a~l — 새 가드 · 정책이라 구현 안 함):
  - 공용 하네스: (a) 종료 코드 ≠ 0 인데 FAIL · panic 이 없으면 CAUGHT 로 셈 — 이번 판들에서 0건(구현자 · Manager 둘 다 「잡은 시험」 이 빈 CAUGHT 없음). (b) `timeout=900` 뒤 scope 안 프로세스가 남을 수 있음. (c) `digest()` 가 `testdata/` 하위를 안 봄. (l) 이제 user systemd 가 있어야 돎. → **하네스 정리 후보로 기록**(다음에 공용 틀을 고칠 때 한 번에).
  - 리포트: (d) 모르는 익절 · 손절 사유가 체결 목록 · 건수에서 조용히 빠짐 → **W3c-C 에 넘김**(물타기 줄처럼 「그 밖」 으로). (e) 사유 문자열을 리터럴로 복사(`"logic_stop_unknown"` · `"ma60_break_volume:"`) → 공유 상수는 `account.go` 를 고쳐야 해서 V5 · W3c-C 때. (g) 표지가 비었는데 평가 upside ≤ 0 인 경우 미대조. (h) US 물타기 사건이 「KR 전용」 뒤에 숨음. (i) · (k) 목록이 기간에 비례해 길어짐. → **기록만**.
  - R1 과 묶임: (f) 「≥ 30%」 머리 하드코딩 · (j) 저장된 비율을 **지금** 문턱으로 검사 — R1 이 문턱을 `rules.json` 으로 옮기면 옛 상태 하나가 리포트 전체를 실패시킬 수 있다 → **R1 브리프에 넣는다**.
- **구현자 gstack 리뷰**: 1회(전문가 셋 + 적대 + red-team 하위 에이전트). 리뷰 기록은 completed:false(미커밋이라 base = HEAD 로 게이트 도구가 거절 · Codex 미실행 · 수정 뒤 재리뷰 없음) — 로트는 변이로 닫는다(2026-12-07 지시), change 종결 전 외부 리뷰 1회는 4.4.

- **골든 파일 diff(사람 지시 D10 88 — 「`git diff --stat`으로 골든 파일 0줄만 확인」, Manager 2026-12-09)**: **0줄이 아니다.** `git diff --numstat 431efe7af^1 431efe7af -- tools/a233-lane-paper-compare/testdata/` →
  `30	10	tools/a233-lane-paper-compare/testdata/a233-lot1b-report-golden.txt`(골든 1파일 · +30 −10, 다른 testdata 변경 0). 0줄 전제가 안 서므로 재계산함: Manager 가 같은 범위의 git diff 를 다시 뽑아
  구현자 대조 파일(`analysis/measurements/w3cb-report-golden-diff.txt`)의 ± 줄과 맞춤 — 둘 다 40줄(+30 −10), 줄 다중집합 일치. 40줄의 내역(Manager 가 diff 를 읽어 셈): 천 단위 쉼표만 바뀐 줄 7쌍(쉼표를 지우면 옛 값과 같음 — 2998231 · 3007641 ×2 · −1769 ×2 · 7641 ×4) ·
  문구가 늘어난 기존 줄 3쌍(ATR 줄에 `stop_too_wide` · 체결 줄이 머리 + 항목 4줄로 · 레인 A 익절 「그중 절반 불가로 전량 익절 0건」) · 새 줄 20(머리 첫 줄 「자동 판정 없음(표본 전)」 1 · 체결 항목 4 · 60일선 전량 1 · 사다리 소진 1 · 물타기 안 함 머리 1 + 사유별 4 · 새 절 둘 8).
  숫자가 바뀐 줄은 없다. 판단은 사람에게 올림(0줄 기대와 다름).

- **골든 diff 두 범주(사람 지시 D10 89, Manager 2026-12-09)** — 판정 범주 변화 **0건**. 범위 `431efe7af^1..431efe7af`, 골든 1파일 +30 −10.

  | 범주 | 항목 | 줄 | 내용 |
  |---|---|---|---|
  | 문구 | 천 단위 쉼표 | −7 +7 | 계좌 표 3 · 종목별 기여 3 · 국면별 1 — 쉼표를 지우면 옛 줄과 글자가 같다(스크립트로 단언) |
  | 문구 | 기존 줄 뒤에 덧붙임 | −2 +2 | ATR 결측 줄 끝에 `stop_too_wide` 건수(KR 0 · US 0) · 레인 A 익절 「전체」 줄 끝에 「그중 절반 불가로 전량 익절 0건」 — 옛 줄이 새 줄의 접두 |
  | 문구 | 한 줄을 머리 + 항목으로 나눔 | −1 +5 | 「손절 · 목표 · 분할 매도 체결」 한 줄 → 머리(「KR 3건 · US 1건」) + 항목 4줄. 체결 4건의 날짜 · 계좌 · 종목 · 사유 문구 · 규칙 값(1272 · 1099 · 1099 · 1272.37)이 그대로 |
  | 문구 | 새 줄 | +16 | 머리 첫 줄 「자동 판정 없음(표본 전)」 1 · 60일선 전량 1 · 사다리 소진 1 · 물타기 안 함 머리 1 + 사유별 4 · 새 절 둘 8(절 머리 · 빈 줄 · 「이 기간 기록 없음」) — 건수는 모두 0 또는 「기록 없음」 |
  | **판정** | 발동/미발동 | **0** | 체결 목록이 같은 4건(목표가 1/2 익절 2 · 분할 매도 1단계 2), 새 줄의 건수는 전부 0 |
  | **판정** | 사유 코드 | **0** | 기존 사유 문구 불변. 새로 보이는 코드(`stop_too_wide` · `trigger_not_below_last_buy` · `atr_unavailable` · `averaging_exhausted` · `logic_stop_unknown`)는 V3 이 이미 만든 사유를 건수 0 으로 **표시**만 함 |
  | **판정** | 단계 번호 | **0** | 「분할 매도 1단계」 2건 그대로 |
  | **판정** | 매도 수량 | **0(골든에 없음)** | 이 골든은 전후 모두 매도 수량을 찍지 않는다 — 골든으로는 증명할 수 없어 다른 증거를 씀: 이 병합의 생산 코드 변경은 `report.go` 하나(`git diff --numstat` 292 / 19, 시험 · testdata 제외), 그리고 총자산 · 기여 숫자가 쉼표 빼고 같다 |

  −10 은 전부 「다른 줄이 된 것」 이다(쉼표 7 · 덧붙임 2 · 나눔 1) — **사라진 줄 0**(− 줄마다 + 쪽 짝을 스크립트로 맞춤, 짝 없는 − 줄 0).
  커밋 분리: W3c-B 는 이 지시 전에 한 커밋으로 병합돼 있어 나누지 않았다(이력 재작성 금지) — 골든만 보려면 위 범위에 골든 경로를 붙인 `git diff`. W3c-C 부터 골든 변경은 별도 커밋(tasks).

## 40. W3c-A — 전환사채 목록 창 · 캐시 고착 · 감사의견 LS1 + 「한정」 부정 규칙(D10 84 · 85 · 86 · 88 · 89 · 90) — Manager 독립 검증(2026-12-09, 커밋 `f57b3badb` · `eeb7b106b` · `68e174a96` · `073eb757b` · `5822f53a4` · `2ae7d7f55` → 병합 `ec569be6e`)

- **범위 확인**: 병합이 바꾼 생산 파일은 여섯(`assemble_laneb.go` · `disclosure_cache.go` · `logicstop.go` · `opendart.go` · `opendart_audit.go` · `state.go`), testdata · 골든 변경 0(`git diff --cached --stat -- tools/a233-lane-paper-compare/testdata` 빈 출력). 패키지 밖은 change 폴더의 분석 산출물뿐. 병합 충돌 0.
- **재실행**: 병합 트리(`ec569be6e`) `go vet` rc 0 · `gofmt -l` 빈 출력 · 패키지 시험 최상위 PASS 556 · FAIL 0(메모리 상한 6G scope 안, 36 s). 로트 브랜치 끝은 구현자 기록 548/0(A4 542 + 생존 보강 6) — 병합 트리의 556 은 W3c-B 의 8 을 더한 값.
- **코드 읽기**: W3c-A 생산 diff(창 나누기 `dartCBListWindows` · `dartCBCollectWindows` · 캐시 지우기 `dropCBListWindow` · 감사의견 조립 갈래 · `LogicStopDecide` ③)와 A4 diff(`git diff 68e174a96..5822f53a4 -- opendart_audit.go` 259줄) 전부.
  - 뒤 창 캐시 `dartAuditAfterWindow`: `dartAuditHit` 이 「한정」 을 앞에서부터 물으므로 같은 절이면 다시 쓰고(`j <= end`), 절을 벗어나면 새로 구함. 「한\n정」 처럼 줄바꿈이 낱말 가운데 오면 `j > end` 로 다시 구함. 선삭제 꼴은 「강」 으로 시작해 「한정」 자리를 지우지 못함.
  - 용어 꼴 갈래는 선삭제 **전** 글자열을 봄 — 「한정의견 강조사항 없음」 의 「없음」 이 용어 바로 뒤로 붙지 않음(발동, D10 89 「서로 잡아먹지 않아야」).
  - 「적정」 쪽 `dartAuditDeniedAfter` 는 「아님」 하나 그대로(예외는 「한정」 쪽만).
- **판정표 Manager 재측정**(`analysis/harness/w3ca4_verdicts/manager_verdicts.py` — 구현자 하네스를 쓰지 않고 리비전마다 `git archive` 로 도구 폴더를 풀어 `dartAuditClassify` 만 부르는 시험 하나를 넣음, 상한 6G, 산출물 `analysis/measurements/w3ca4-manager-verdicts.txt`):
  - 구현자 표의 다섯 열(`d99cae19d` · `f57b3badb` · `eeb7b106b` · A3 · A4) × 674 문자열(표가 자른 긴 문자열 9 는 대조 밖) — **어긋남 0**(판정 · 걸린 낱말 · 사유 글자 그대로).
  - 미발동 → 발동: `d99cae19d` → A4 **20** · `f57b3badb` → A4 43 · `eeb7b106b` → A4 23 · A3 → A4 10. 20건의 id 가 구현자 L1 과 같음.
  - 사람 기대값 열다섯 줄(D10 88 아홉 + D10 89 일곱, 겹치는 한 줄 뺌) 전부 기대값. 「한정」 없는 문자열 106 의 A3 → A4 변화 0.
  - 성질 판정(묶음) = 판정(평문): 243 중 어긋남 2 — 둘 다 이중 묶음 「한정(限定)(限定)」(내 정규식은 묶음 하나만 걷음, A3 가 「한정마다 한 묶음」 으로 발동에 고정한 꼴). 구현자 정의로는 0/245.
  - 공시 표본(`testdata` 의 `adt_opinion` 서로 다른 값 6)의 다섯 판 사이 판정 변화 0 — 바뀐 것은 전부 시험이 만든 합성 문장.
- **미발동 → 발동 20건의 사유**(D10 88 「목록과 사유를 먼저 보여라」 → 사람이 보고 받음, D10 90): 규칙 3 선삭제 4(0016 · 0051 · 0457 · 0461) · 규칙 5 이중 부정 3(0117 · 0118 · 0119) · 용어 꼴에서 「아님」 이 용어 바로 뒤가 아님 5(0008 · 0603 · 0605 · 0585 · 0586) · 「한정(限定)」 = 「한정」 8(0128 · 0181 · 0184 · 0185 · 0310 · 0311 · 0315 · 0444 — 평문은 병합 전에도 발동). 번호는 `w3ca4-fixture-verdicts.txt` 의 행.
- **발동 → 미발동 중 부정문으로 설명 안 되는 10건**(구현자 L4): 다른 명사구의 「없」 8(묶음을 뺀 평문은 병합 전부터 미발동) · 「아님」 규칙으로 새로 미발동이 된 시험 이름 문자열 2(0632 · 0636). 사람이 보고 받음(D10 90).
- **구현자 변이**: A4 새 목록 18/18 CAUGHT · 옛 목록 다시(A2 3/3 · A3 8/8 · W3c-A CAUGHT 48 + X01 KILLED — 끝없이 할당하는 변이라 상한에 걸리는 것이 기대값). 구현자 기록이고 Manager 가 다시 돌리지는 않음.
- **Manager 독립 변이**(`analysis/harness/w3ca_mutation/manager_mutate.py` 28개 + `manager_mutate_a4.py` 22개 — 구현자 목록을 보지 않고 생산 diff 에서 고름, 공용 하네스 · 상한 6G · 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · 사본 삭제, 기록 `analysis/mutation/w3ca-manager-mutations.txt`):
  - 첫 판(`5822f53a4`): **CAUGHT 41 · SURVIVED 8 · BUILD-FAIL 1**(a9 — 내 변이 손짓이 컴파일 안 됨, 고쳐 다시 돌려 CAUGHT).
  - 생존 여덟: a7(뒤 창이 앞 창의 같은 종목 발행결정을 덮음) · a8(다른 schema 실패에도 쪽 캐시를 지움) · c3(다른 창의 쪽 캐시까지 지움) · c5(실패 창이 아니라 처음 읽은 창의 캐시를 지움) · c6(감사의견 문서를 날짜 없는 고정 이름으로) · e7(같은 절 앞 「한정」 몫의 부정어가 뒤 「한정」 도 지움) · e8(이중 부정 자리 비교를 `< 0` 으로) · e19(용어 바로 뒤 창 17 → 16자). 전부 **시험이 비어 있던 자리**이고 생산 코드는 맞음.
  - 시험 보강(`2ae7d7f55` — 새 파일 `w3ca_survivors_test.go` 의 새 시험 여섯, 생산 0줄 · 기존 시험 함수 본문 0줄): 다시 돌려 **일곱 CAUGHT**, 잡은 시험이 전부 새 시험(a7 `TestW3casCBListSameSymbolTwoWindows` · a8 `…OtherSchemaKeepsCache` · c3 · c5 `…TotalsMovedLaterWindow` · c6 `TestW3casAuditStageDayNamed` · e7 `TestW3casQualifiedNegationOwnWindow` · e19 `TestW3casQualifiedTermDenial17`).
  - **e8 은 동등 변이로 둠**: 창 캐시의 기준은 그 절에서 `negated` 에 처음 닿은 「한정」 이라 그 자리의 `d` 는 0 — 원본 `a.dbl < d` 와 변이 `a.dbl < 0` 이 같은 식이고, 같은 캐시를 쓰는 뒤 「한정」 은 기준이 부정(`dbl == -1`)일 때만 물림. 구현자가 조각 15개의 길이 0~5 조각열 813,616 개로 `dartAuditHit` 자리를 비교해 차이 0(양성 대조군 e7 은 3,472 — 계측기는 차이를 봄, `analysis/harness/w3ca_survivors_mutation/e8-diff.log`). 캐시 구조를 고치면 다시 살아 있는 변이가 될 수 있음.
  - 합계: **50 = CAUGHT 49 · 동등 1**.
- **하네스 옮긴 뒤 확인**: 저장소로 옮긴 `manager_mutate_a4.py --dry` 는 병합 트리에서 앵커 50 전부 1곳 일치(`dry: 50 mutants, bad 0`), `manager_verdicts.py` 는 새 경로에서 다시 돌려 위 수치 그대로(커밋한 산출물이 그 실행). 변이 50개 전체를 새 경로에서 다시 돌리지는 않음.
- **not-applicable**: 다중 적대 리뷰 — 오프라인 종이 비교 도구(생산 매매 경로 아님, 비례 원칙). 변이 · 전수 판정 · 참조 차등 대조로 갈음. 전체 게이트 · `go test ./...` · 외부 리뷰는 이 로트에서 돌리지 않음(외부 리뷰는 종결 때 archive 전 1회 — tasks 6.1).
- **잔여**(전부):
  1. 용어 꼴 예외 밖의 부정 꼴이 발동 — 「한정(限定) 의견을 표명하지 않았습니다」(참조 A11) · 「한정의견을 내지 않음」 · 「한정의견 없습니다」 · 「한정의견 해당사항 없음」 · 「한정의견 - 없음」(다섯 판 모두 발동). → W3c-A5(D10 90).
  2. 이중 부정 목록 밖 「적정의견. 감사범위를 한정하지 아니할 수 없었습니다」 가 통과(다섯 판 모두). → W3c-A5.
  3. 용어 꼴 예외가 줄바꿈을 넘음 — 「적정의견.한정\n의견 없음」 이 A4 에서 새로 통과(꼴 인식이 S5 부터 줄을 넘던 것과 같은 범위). 참조 구현은 줄에서 잘라 발동.
  4. 「한정 - 특기사항 없음」 · 「적정(연결), 한정 - 해당 없음」 류는 미발동(선삭제는 「강조사항」 만, 쉼표 · 하이픈은 경계 아님 D10 80) — 병합 전부터.
  5. 선삭제 꼬리: Go 는 「강조사항없」 까지만 지워 「한정 - 강조사항없지않음」 이 미발동(참조는 꼬리까지 지워 발동). 선삭제가 지운 앞뒤가 이어져 생기는 합성 꼴(「…않을 수 강조사항 없 없었습니다」)은 발동으로 고정.
  6. e19 보강의 18자 대조 줄은 「지금 동작」 을 고정함(「한정감사의견(연결)(별도)(연결)없음」 발동) — 창 길이는 사람 결정이 아님. 창을 넓히면 그 한 줄을 고침.
  7. 전각 밖 NFKC 괄호(︵︶ · ﹙﹚ · ⁽⁾)도 묶음으로 받음(NFKC 뒤 「(限定)」) — 사람 답 대기. 이중 묶음은 발동.
  8. 「3개월」 창의 서버 쪽 일수 계산은 첫 실호출 전 확인(개발 중 실호출 0).
  9. 참조 구현(rules.py)과의 차이 122/702 는 그대로 둠(D10 89 (i) — 그대로 옮기지 않음). 참조 쪽 데이터 출처는 야후 · 네이버라 수치도 다를 수 있음(2026-12-09 사용자 알림).


## 41. W3c-A5 — 감사의견 용어 꼴 예외 넷 · 조사 「을 · 를」 · 「아니할 수 없」 · 끝 꼴 규칙(D10 90 · 91) — Manager 독립 검증(2026-12-09, 커밋 `4283606ca` · `b8fb3bb06` · `4593542f7` · `21655aa73` · `553b44bc5` → 병합 `2fd544f13`)

- **범위 확인**: 병합이 바꾼 비시험 Go 파일은 `opendart_audit.go` 하나(+88/−19). 도구 폴더 · change 폴더 밖 변경 0줄(`git diff --stat ac221fc31 HEAD -- . ':!tools/a233-lane-paper-compare' ':!openspec/changes/…'` 빈 출력), `internal/` · `cmd/` 0줄, testdata · 골든 0줄. 시험 줄만 더한 커밋 둘(`21655aa73` · `553b44bc5`)은 `w3ca5c_test.go` +38줄뿐. 병합 충돌 0.
- **재실행**: 병합 트리(`2fd544f13`) 패키지 시험 최상위 PASS **574** · FAIL 0 · SKIP 0(메모리 상한 6G scope 안, 31.6 s, loadavg 3.64) · `go vet` rc 0 · `gofmt -l` 빈 출력. 574 = 구현자 기록 573(`21655aa73`) + 사람 결정 고정 시험 함수 1(`553b44bc5`).
- **로트가 지나온 길**(셋째 판에서 닫힘):
  - A5(`4283606ca`): 예외 넷 · 조사 「을 · 를」 · 예외 뒤 이중 부정 꼬리 · 「아니할수없」 · 창 길이 유도(19). 구현자가 이중 부정 일곱 줄(「한정의견을 표명하지 않을 수가 없었습니다」 · 「…않은 것은 아닙니다」 · 「…내지 않고는 감사보고서를 발행할 수 없었습니다」 류, A4 비적정 → 통과 · 확인 불가)을 「부정문으로 설명됨」 으로 분류 — Manager 판정으로는 이중 부정이라 병합 불가(분류는 규칙 귀속이 아니라 뜻으로).
  - A5b(`b8fb3bb06`): 꼬리 검사를 새 넷에만 · 동사 꼴 예외 뒤 절 끝까지 부정어(아니 · 아닙 · 없 · 않)를 훑음. 탐침이 계속 샘 — 구현자 10(줄바꿈 넘는 이중 부정 · 「수(가)」 · 「아님」 · 「아닌」 · 「안」 · 「못」 · 명사 꼴 뒤 부정어) + Manager 3(「한정의견이 없습니다라는 주장은 사실이 아닙니다」 · 「한정의견 해당사항 없음은 아닙니다」 · 「한정의견을 내지 않고서는 안 되었습니다」). 병합 불가.
  - A5c(`4593542f7`): 방향을 뒤집음 — 새 예외 넷은 끝 꼴 뒤가 글 끝 · 줄바꿈 · 글자 아님일 때만 예외. `dartAuditVerbNegated` · 부정어 목록 · 꼬리 검사 삭제(순 감소). 옛 셋은 A4 그대로.
- **코드 읽기**: `git diff ac221fc31 2fd544f13 -- opendart_audit.go` 전부. `dartAuditTermDenied` 는 예외 자리를 찾은 뒤 옛 셋이면 참, 새 넷이면 끝 꼴 목록을 전부 시도해 `k == len(rs) || nl[k] || !unicode.IsLetter(rs[k])` 일 때만 참 — `k <= len(rs)` 를 자르기 전에, `k == len(rs)` 를 `nl[k]` 앞에 봄(범위 밖 접근 없음).
  「한정」 마다 끝 꼴 일곱까지만 보므로 선형. 「적정」 쪽은 `dartAuditCleanTermWindow = 17` · 조사 다섯 · 「아님」 하나 그대로. 그 밖 갈래(앞 창 · 뒤 창)는 `dartAuditDoubleNegation` 에 「아니할수없」 하나가 더해진 것뿐.
- **판정표 Manager 재측정**(`analysis/harness/w3ca5c_verdicts/manager_verdicts.py` — 구현자 하네스를 쓰지 않고 리비전마다 `git archive` 로 도구 폴더를 풀어 `dartAuditClassify` 만 부르는 시험 하나를 넣음, 상한 6G, 산출물 `analysis/measurements/w3ca5c-manager-verdicts.txt` · A5b 판은 `w3ca5b-manager-verdicts.txt`):
  - 구현자 표의 네 열(A4 `ac221fc31` · A5 · A5b · A5c) × 844 문자열(표가 자른 긴 문자열 8 은 대조 밖) — **어긋남 0**(판정 · 걸린 낱말 · 사유 글자 그대로). A5b 표(세 열 × 796)도 어긋남 0.
  - **미발동 → 발동(A4 → A5c) 4건**: 0251 「적정의견. 감사범위를 한정(限定)하지 아니할 수 없었습니다」 · 0253 그 평문(통과 → 비적정) · 0667 「한정(限定)하지 아니할 수 없습니다」 · 0786 그 평문(확인 불가 → 비적정). 전부 D10 90 ③ 「아니할 수 없」. 사람이 목록을 보고 받음(D10 91).
    탐침 1건 더 — 「적정의견. 회사의 책임은 이에 한정되지 않으며 경영진은 이를 공시하지 아니할 수 없습니다」 통과 → 비적정. 「않을 수 없」 으로 바꾼 같은 문장은 A4 에서도 비적정이고 마침표로 끊으면 통과(Manager 탐침 실측) — 그대로 둠(D10 91 ②).
  - **발동 → 미발동(A4 → A5c) 71건**: Manager 가 전부 읽음 — 전부 단순 부정문(「…표명하지 않았습니다」 · 「…내지 않음」 · 「한정의견 없습니다」 · 「한정의견 해당사항 없음」 과 그 묶음 · 범위 표지 · 조사 · 구두점 뒤 다른 문장 꼴, 조사 「을」 뒤 옛 예외 「한정의견을 없음」 2건 포함). 이중 부정 0.
  - A5b → A5c 판정이 바뀐 36건 중 새 발동인데 A4 에서 미발동이던 줄 **0**. 「한정」 없는 문자열 114 의 A4 → A5c 변화 0. 둘 다 비적정이 아닌데 판정이 다른 줄 0(「적정」 쪽 불변).
  - 성질 판정(묶음) = 판정(평문): 322 중 어긋남 2 — 둘 다 이중 묶음 「한정(限定)(限定)」(내 정규식은 묶음 하나만 걷음 — §40 과 같은 하네스 탓, 구현자 정의로는 0/323).
  - Manager 탐침 37(구현자 표와 따로 고름): 기대를 둔 28 전부 맞음(발동 18 · 미발동 10). A5b 에서는 그중 7 이 기대와 달랐음(위 A5b 누수 3 + 비용 2 + 구두점 뒤 다른 명사구 2).
- **구현자 변이**(구현자 기록, Manager 가 다시 돌리지 않음): A5 N01~N21 21/21 · A5b 31/31(첫 판 N08 생존 → 시험 줄 보강) · A5c 28/28(첫 판 C09 생존 → 「한정의견 없습니다습니다」 줄 보강; 지운 코드에 걸렸던 N07~N10 · N17~N20 · B02~B10 은 목록에서 뺌).
- **Manager 독립 변이**(`analysis/harness/w3ca5c_mutation/manager_mutate.py` 17개 — 구현자 목록을 보지 않고 생산 diff 에서 고름, 공용 하네스 · 상한 6G · 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · 사본 삭제, 기록 `analysis/mutation/w3ca5c-manager-mutations.txt`):
  - 첫 판(`4593542f7`): **CAUGHT 13 · SURVIVED 4**. 생존 넷 — m8 · m9(옛 예외 「해당없음」 · 「없음」 이 끝 꼴 규칙을 탐: 옛 예외 뒤에 글자가 이어지는 시험 줄이 없었음) · m15(한글만 글자로 봄: 영문자 · 한자가 이어지는 줄이 없었음) · m16(조사 목록에 「에」: 목록 밖 조사 줄이 없었음). 전부 시험이 비어 있던 자리이고 생산 코드는 맞음.
  - 시험 보강(`21655aa73` — `TestW3ca5cManagerSurvivors`, 생산 0줄): 「한정의견 해당없음으로 기재함」 · 「한정의견 없음을 확인하였습니다」 미발동 · 「한정의견 없습니다A」 · 「…限」 발동 · 「한정의견에 해당사항 없음」 발동(지금 동작 고정 — 조사 목록 확장은 사람 결정). Manager 가 넷을 다시 돌려 **전부 CAUGHT**(잡은 시험 = 새 함수).
  - 합계: **17 = CAUGHT 17**.
- **사람 결정 고정**(`553b44bc5` — `TestW3ca5cHumanDecisionsPinned`, 생산 0줄, D10 91 ③): 쌍점 뒤 용어 꼴 「한정의견: 해당사항 없음」 발동 · 전각 괄호 「한정（限定）의견 없음」 은 반각과 같은 판정(결과 셋 일치) · 「한정（個別） 강조사항 없음」 · 「한정（限定이）의견 없음」 발동. Manager 실측(`analysis/measurements/w3ca5c-manager-four-items.txt`)과 같음.
  네 항목 중 대시 · 줄바꿈 둘은 판정이 바뀌어야 해서 넣지 않음(D10 91 (iii) → W3c-A6).
- **하네스 옮긴 뒤 확인**: 저장소로 옮긴 `manager_mutate.py --dry` 는 병합 트리에서 앵커 17 전부 1곳 일치(`dry: 17 mutants, bad 0`), `manager_verdicts.py` · `manager_probe.py` 는 새 경로에서 다시 돌려 위 수치 그대로(커밋한 산출물이 그 실행, 호스트는 로트 워크트리 `553b44bc5`). 변이 17개 전체를 새 경로에서 다시 돌리지는 않음.
- **not-applicable**: 다중 적대 리뷰 — 오프라인 종이 비교 도구(생산 매매 경로 아님, 비례 원칙). 구현자 자기 적대 리뷰 각 판 1회 + 변이 · 전수 판정으로 갈음. 전체 게이트 · `go test ./...` · 외부 리뷰는 이 로트에서 돌리지 않음(외부 리뷰는 종결 때 archive 전 1회 — tasks 6.1).
- **잔여**(전부):
  1. 끝 꼴 규칙으로도 새는 꼴(A4 발동 → 미발동, 뜻은 단순 부정 아님 — 구현자 적대 리뷰, `w3ca5c-adversarial-review.txt`): 낱말 중간 줄바꿈(「…표명하지 않\n을 수 없었습니다」 · 「…않았다\n고 볼 수 없습니다」 · 「한정의견 해당사항 없음\n이 아님」) · 구두점 뒤 되받는 부정(「…않았습니다, 라고 할 수 없습니다」 —
     체계 측정 13,440 중 되받는 꼬리 9,408) · 기호 · 결합 부호 뒤(「없습니다①아님」). 사람 결정: 받고 멈춤, **W3c-D 후보 — 실제 공시 사례 수부터 센다**(D10 91 ③).
  2. 「아니할 수 없」 · 「않을 수 없」 의 넓은 도달 — 같은 절 뒤쪽의 무관한 이중 부정이 앞 「한정되지 않으며」 를 되살림(퍼즈 300만 중 새 발동 3,756 전부 이 꼴, 구현자 측정). 사람 결정: 그대로(D10 91 ②).
  3. 비용(A4 와 같은 발동): 이음 꼴 「한정의견을 표명하지 않았으며 강조사항 없음」 · 공백만 사이에 둔 「한정의견 없습니다 감사범위 제한 없음」 · 「…않기로 하였습니다」 · 「…않았음을 부인할 수 없습니다」.
  4. 옛 셋 + 조사 「을 · 를」(A5): 「한정의견을 없음으로 처리할 수 없습니다」 · 「한정감사의견(연결)(별도)(연결)없음이 아님」 미발동 — 옛 셋은 접두 일치(A4 의 성질)이고 조사 · 창 19 가 그 범위를 넓힘.
  5. 절 경계 = 문장부호 전부(D10 91 ③)는 아직 코드가 아님 — 「한정 - 특기사항 없음」 확인 불가 · 「적정의견.한정\n의견 없음」 통과 · 「적정(연결), 한정 - 해당 없음」 통과(시험에 고정). → **W3c-A6**(생산 변경, 「미발동 → 발동」 목록 먼저).
  6. 목록 밖 조사(「한정의견에 해당사항 없음」) · 이웃 꼴(「없다」 · 「해당사항 없습니다」 · 「표명하지 아니」)은 발동 — 넓히는 것은 사람 결정.
  7. 구현자 판정표의 뜻 분류기는 휴리스틱(A5b 에서 세 번 손봄) — L3/L4 수는 Manager 가 71건을 직접 읽은 것으로 확인. 판정표 파일이 큼(A5b 5.9 MB — ×20000 문자열 전체, A5c 부터 잘라 적음).

## 42. W3c-C — 리포트: 「보유 중 비적정」 절 · LS1 되돌림 줄 · 확인 불가 20% · 판정 불가 연속 3회 · 「그 밖」 사유 · 소수 주(D10 66 · 73 · 74 · 83 · 88 · 89 · 92) — Manager 독립 검증(2026-12-09)

- **범위**: 로트 브랜치 `feat/a233-w3c-c-report-audit-list` `66d8f9989..bd5afbdfa`(커밋 다섯 — `3e8438375` 코드 · 시험 · 분석(골든 제외) → `7708d9851` 골든만 → `03749f51d` F6 수리 → `aacef4295` Manager 생존 보강 → `bd5afbdfa` 1주 판정 값 비교). 원격 = 로컬(`git ls-remote`).
  생산 변경은 `report.go` +22/−5 · 새 파일 `report_w3cc.go` +231 둘뿐(`git diff --numstat 66d8f9989..bd5afbdfa -- tools/` — 나머지는 골든 +7 · `w3cb_report_test.go` +1/−1 · `w3cc_report_test.go` +479). 도구 폴더 · change 폴더 밖 0줄. 판정 · 계좌 · 감사의견 코드 0줄(D10 92 조건 1).
- **재실행(Manager, 로트 끝 `bd5afbdfa`, 메모리 상한 6G)**: 패키지 PASS 588 · FAIL 0 · SKIP 0 · `go vet` rc 0 · `gofmt -l` 빈 출력. 기준선 574 + 새 시험 14. `make gate` · `go test ./...` 는 돌리지 않음(이 작업에 요청 없음).
- **코드 읽기(Manager — `report_w3cc.go` 전문 · `report.go` diff)**: 세는 값은 전부 KR 신호 단계 `LaneBRecords` 와 원장 체결에서 읽음(D10 92 조건 2). 첫 판에 기본값 한 자리 — `auditUnconfirmedLine` 이 `unconfirmed` 가 아닌 갈래(빈 글자 · 모르는 값)를 「확인됨」 으로 분모에 넣음(구현자 리뷰 F6 이 올림) → **Manager 판정으로 수리**(`03749f51d`): 세 값 밖이면 `r.fail` 로 리포트 실패(상태 결함을 숫자로 바꾸지 않음 — `upside_nonpositive` 양수 · `logic_stop_ratio` 문턱 미달과 같은 처리). 깨진 기존 픽스처 0.
- **골든(D10 89 · D10 92 조건 3)**: 별도 커밋 `7708d9851`. Manager 가 diff 를 직접 셈 — **+ 7줄 · − 0줄**, 전부 「문구」(되돌림 줄 1 · 감사의견 줄 1 · 연속 줄 1 · 새 절 4(제목 · 빈 줄 · 「이 기간 기록 없음」 · 빈 줄)), 「판정」 0 · 숫자 줄 변화 0. 그 뒤 세 커밋에서 골든 변화 0(`git diff --stat 7708d9851..bd5afbdfa -- …/testdata` 빈 출력).
- **새 리포트 줄(실제 문구)**:
  - 머리 둘째 줄: 「사전 등록 되돌림: LS1(감사의견 비적정 매도) 때문에 파는 종목에서 오탐이 1건이라도 확인되면, LS1을 매도에서 경고로 내리는 change를 그 자리에서 올린다. 그전에 표본을 더 모으자는 말로 미루지 않는다.」(D10 83 원문 + 괄호 풀이)
  - 「감사의견(레인 B — 고유 종목·접수번호): KR 확인 불가 1/5 (20.0%) · 못 읽음 2종목 · US — (레인 B 는 KR 전용)」 — `5u > n` 이면 끝에 「 — **경고: 20% 초과**」, 판정 0 이면 「KR 판정 0 · 못 읽음 k종목」.
  - 「논리 손절 판정 불가 연속 3회(레인 B — 종목 · 날짜 · 사유 코드): KR n종목 · US — (레인 B 는 KR 전용)」 + 종목마다 「<종목> d1 · d2 · d3 · 사유 <Missing 그대로>」(3회 초과면 「(연속 d회)」), n > 0 이면 「 — **경고**」.
  - 본문 「## 보유 중 비적정(레인 B, KR — 감사의견 LS1 · 종목 · 일)」 — 행 「<일> <종목> · 낱말 「W」 · 원문 「S」 · 접수번호 F · 논리 손절 사유 <코드|없음|판정 불가>」. 대상 0 은 「없음」, 기록 없음은 「이 기간 기록 없음」.
  - 체결: 「3 ATR 손절 — L 이탈 · 그 밖(<사유>)」 · 「그 밖 익절(<사유>) — L 도달」(빈 사유는 `""`) · 레인 A 익절 절 끝 「그 밖 익절 사유 n건(…)」(0건이면 줄 없음) · 「… 도달 · 보유 전량(0.0100주) · 절반 내림 0 — 절반 불가로 전량 익절」(1주는 D10 83 원문 그대로).
- **기존 기대값 변경**: 1줄 — `w3cb_report_test.go:75` US 전량 익절 문장(「0.0100주 포지션, …」 → 「보유 전량(0.0100주) · 절반 내림 0 — …」, D10 88 · D10 92 조건 5). 동작이 바뀐 표시(기존 시험 없음): `step_x` · `step_` · 꼬리 없는 `target_full` 익절이 「그 밖 익절」 로 나옴.
- **구현자 변이**: `03749f51d` 에서 전판 67 = CAUGHT 67(1차 판의 39개가 리뷰 수정 전 소스에서 잰 것이라 Manager 가 전판 재실행을 지시) + 보강 4 + 1주 판정 3(Q5 ~ Q7, 앵커가 바뀐 Q1 · Q2 다시 씀) = 74, 전부 CAUGHT. 원장 `analysis/mutation/w3cc-mutations.txt`.
- **Manager 독립 변이**(`analysis/harness/w3cc_mutation/manager_mutate.py` — 구현자 목록을 보지 않고 생산 코드에서 고름, 54개 · 원장 `analysis/mutation/w3cc-manager-mutations.txt`): 첫 판(`03749f51d`) CAUGHT 49 · **생존 4** · BUILD-FAIL 1(Manager 가 잘못 쓴 e3 — 다시 씀). 생존은 전부 시험이 빈 자리:
  | id | 변이 | 빈 자리 | 닫은 시험(`aacef4295`) |
  |---|---|---|---|
  | c9 | 확인 불가 0 을 「판정 0」 으로 적음 | 확인 불가 0 · 판정 있음(가장 흔한 경우) 단언 없음 | `TestW3ccAuditUnconfirmedRatio` 0/3 줄 |
  | s10 | 한 종목이면 경고 표시 없음 | 정확히 한 종목일 때 경고 단언 없음 | `TestW3ccUnjudgedStreakOneSymbol` |
  | l1 | 전량 익절을 「그 밖」 으로 셈 | 전량 익절만 있을 때 줄 부재 단언 없음 | `TestW3ccLaneAOtherTakeProfitMarkets` |
  | l6 | US 를 안 셈 | US 체결 단언 없음 | 같은 시험 |
  둘째 판(`aacef4295`): 넷 + e3 = CAUGHT 5. 셋째 판(`bd5afbdfa` — 1주 판정 자리: 낡은 e2 앵커 갱신 + 새 e6 ~ e9, **옮긴 자리의 하네스로 실행**): CAUGHT 5. **합계 58 = CAUGHT 58.** 세 판 다 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변. 첫 판의 49 는 `03749f51d` 에서 잰 값이고 그 뒤 커밋은 `_test.go` 만 더함.
- **D10 92 조건 6**(W3c-A5 의 Manager 변이 17개 — 옮긴 자리에서 전판 재실행): 기능 브랜치 `66d8f9989` 에서 `analysis/harness/w3ca5c_mutation/manager_mutate.py` 를 그 자리에서 실행 — **CAUGHT 17 · 생존 0**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/w3ca5c-manager-mutations-moved-rerun.txt`).
- **not-applicable**: 다중 적대 리뷰 — 리포트 표시 줄(판정 · 주문 경로 아님)이라 비례 원칙으로 구현자 gstack 리뷰 1회(전문가 5 + 적대 1)와 Manager 독립 변이로 갈음. 구현자 리뷰의 게이트 도구는 「base_contains_head」 로 스캔 못 함(커밋 전 작업 트리) · Codex 미실행 — change 종결 전 외부 리뷰 1회는 4.4 에 그대로.
- **잔여(기록 — 사람이 정할 것은 보고에 올림)**:
  1. 같은 문서의 갈래가 날마다 다르면 「하루라도 확인 불가면 확인 불가」 로 셈(경고 쪽으로 기울임 — Manager 가 받음, 사람에게 보고).
  2. 「못 읽음」 은 종목 단위 · 하루라도 `Audit` 없음이면 셈 — 사업보고서 없음 · 단계 뒤 접수뿐 아니라 감사의견 문서의 결정적 실패(형식 오류 등, `Missing` 의 `audit_*` 코드)도 포함. **OpenDART 형식이 바뀌어 문서가 전부 못 읽음이 되면 20% 경고가 안 뜬다**(분모에서 빠지므로) — 못 읽음을 사유별로 적거나 문턱을 두는 것은 사람 결정.
  3. 연속 줄의 「사유 코드」 는 `Missing` 그대로라 논리 손절과 무관한 결측(가치 · 업종 쪽)도 섞임 — 논리 손절 전용 사유 필드는 `state.go` 변경이라 다음 로트.
  4. 이미 끝난(판정이 선) 연속 줄도 기간 안에서는 계속 경고에 남음 — 진행 중 / 끝남 표시는 없음.
  5. 접수번호가 빈 확인 불가(행 없음)는 종목마다 한 문서로 묶임.
  6. 조용히 빠지는 자리 중 고치지 않은 것(`analysis/measurements/w3cc-silent-skip-sites.txt`): held 사건의 그 밖 사유 · not_held 사건의 세 사유 밖 · 시가 매도의 그 밖 사유 · 모르는 체결 종류 · 기간 안 진입 매수가 없는 레인 A 익절.
  7. W3c-B 변이 하네스의 `exitPhrase` 앵커는 이 로트로 낡음(다시 돌리면 NOT_APPLIED) — 하네스 정리 후보.
  8. **Manager 가 처음에 틀리게 적은 것(정정)**: 「US `"1.0000"` 은 전량 익절 갈래에 오지 않는다」 고 읽었으나 `account.go:837 halfQty` 는 정수 수량의 단위를 1 로 잡아 **US 1주도 절반 내림 0 → 전량 익절**이다(구현자 레드팀 RT3 가 맞음). `Qty == "1"` 글자 비교는 US `"1.0000"` 을 소수 주 문장으로 보냄 → **값 비교로 수리**(`bd5afbdfa` — `big.Rat` 로 읽어 정확히 1 이면 「1주 포지션」, 읽기 실패 · 그 밖은 「보유 전량(글자 그대로)」. `"1"` · `"1.0000"` / `"0.0100"` · `"0.0199"` · `"10"` · `"1.0001"` · 빈 글자 · `"x1"` 시험). `SetString` 은 `"1/1"` · `"1e0"` 도 1 로 읽음 — 원장은 10진 고정 자릿수만 적어 닿지 않음.
- **병합(D10 93 조건 1~6, 2026-12-09)**: 기능 브랜치에 `git merge --no-ff` → `0af94527e`(부모 `6b3bef54c` · `bd5afbdfa`, 충돌 0).
  - 조건 1 — 병합 트리에서 패키지 **PASS 588 · FAIL 0 · SKIP 0**(31.4 s, 메모리 상한 6G) · `go vet` rc 0 · `gofmt -l` 빈 출력.
  - 조건 2 — Manager 변이 58개를 병합 트리에서 전판 재실행: **CAUGHT 58 · 생존 0**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/w3cc-manager-mutations-merged-rerun.txt`, 17:28~18:06 KST).
  - 조건 6 — 병합이 도구 폴더에 들여온 것(`git diff --numstat 6b3bef54c 0af94527e -- tools/`): `report.go` 22/5 · `report_w3cc.go` 231/0 · 골든 7/0 · `w3cb_report_test.go` 1/1 · `w3cc_report_test.go` 479/0. `laneb.go` · `logicstop.go` · `account.go` · `opendart_audit.go` · `state.go` 0줄. 도구 폴더 · change 폴더 밖 0파일.
  - 조건 3 · 4 · 5(push 전 커밋 목록 · `ls-remote` 대조 · force 계열 금지)는 push 때 재서 보고에 올림 — 이 문서에는 push 전 상태까지만 적음.
  - 외부 리뷰(Codex) 없이 병합 — a233 종결 게이트 목록에 그대로 남음(D10 92 · 93).

## 43. W3c-A6 — 감사의견 구분자(대시 셋 · 쌍점) 절 경계 · 구분자 뒤 부정 어휘 예외 · 리포트 「감사 판정 불가」 머리 줄 · 못 읽음 가름(D10 93 · 94 · 95 · 96) — Manager 독립 검증(2026-12-09~10)

- **범위**: 로트 브랜치 `feat/a233-w3c-a6-delimiter-and-unread` `8077e5c80..c3f7de50b`(커밋 여섯 — `702d82ac3` 판정(A) → `f5a2228f0` 리포트(B) → `081493c97` 골든만 → `4bee1a81f` 구현자 자기 리뷰 수리 → `f87071255` D10 96 수리 → `c3f7de50b` Manager 생존 보강). 원격 = 로컬(`git ls-remote`, 2026-12-10 02:00 KST). **병합 안 함**(사람 승인 전).
  생산 변경은 `opendart_audit.go` +77/−28 · `report_w3cc.go` +74/−13 둘뿐(`git diff --numstat 8077e5c80 c3f7de50b -- tools/`). 나머지는 골든 1/1 · 새 시험 `w3ca6_test.go` +315 · `w3ca6_report_test.go` +229 · 기존 시험 다섯 파일 31/20. `report.go` · `logicstop.go` · `laneb.go` · `account.go` · `state.go` 0줄. 「적정」 쪽(D10 80) 함수 0줄.
- **재실행(Manager, 로트 끝 `c3f7de50b` 의 `git archive` 사본, 메모리 상한 6G)**: 패키지 **PASS 608 · FAIL 0 · SKIP 0**(`go test -count=1 -json` 을 Manager 가 직접 셈 — 기준선 588 + 새 시험 20). `f87071255` 에서는 606/0. `go vet` · `gofmt -l` 은 구현자 보고(rc 0 · 빈 출력)이고 Manager 는 다시 돌리지 않음. `make gate` · `go test ./...` 는 돌리지 않음(이 작업에 요청 없음).
- **판정 대조(Manager — 구현을 시제품과 줄 단위로)**: ① `4bee1a81f` 에서 구현(A6) 대 넷째 측정 시제품(X3): 모집단 844 + 탐침 313 에서 **어긋남 0**(`analysis/measurements/w3ca6-manager-verify.txt`). ② D10 96 수리 뒤 `f87071255` 에서 구현(IMPL) 대 좁힌 후보(N2): 1190줄에서 **어긋남 0**(`analysis/measurements/w3ca6-manager-verify2.txt`, 하네스 `analysis/harness/w3ca6_premeasure/mgr_verify.py` · `mgr_verify2.py`). **모집단은 시험 픽스처 문자열이다 — 실제 공시 건수는 이 측정이 말하지 않는다(W3c-D).**
- **멈춘 줄과 사람 결정(D10 96)**: 첫 구현(`4bee1a81f`)은 브리프 문장 「구분자 바로 뒤 절이 부정 어휘로 시작하면 미발동」 을 그대로 옮겨 「한정의견 강조사항: 해당없음」 류(용어 뒤에 라벨이 낀 꼴)가 미발동으로 내려갔다(구현자 리뷰 CRITICAL). **원인은 Manager 가 쓴 브리프 문장이 넓었던 것**이다. 고치지 않고 사람에게 올림 → 「권장대로」 → 용어 꼴(「한정의견」 · 「한정감사의견」)의 구분자 예외는 용어(+조사 하나) 바로 뒤 구분자일 때만, 그 밖 꼴(「한정 <라벨>: 미해당」)은 A6 그대로 두고 W3c-D 에서 실제 건수를 센 뒤 정함 → `f87071255`.
- **기존 기대값 변경(로트 전체)**:
  - `w3ca4_test.go` 「한정 - 사항 없음」 류 2줄: 미발동 → **발동**(대시가 절 경계가 되어 뒤의 「없음」 이 「한정」 을 지우지 않음 — D10 93 의 3 · D10 94 「넣지 않는 것」).
  - `w3ca5c_test.go` 「한정의견: 해당사항 없음」 · 「적정의견. 한정의견: 해당사항 없음」: 발동 → **미발동**(D10 94 가 D10 91 고정을 되돌림 — 「그 문형은 한정의견이 없다는 뜻이고, 발동으로 두면 안 팔 것을 파는 방향이다.」).
  - `s6_audit_clause_test.go`: 「-」 를 「경계 아님」 목록에서 빼고 합성 두 줄(「면제-한정됨」 발동 · 「한정됨-않음」 미발동) 추가 — 실제 공시 문형이 아니라는 주석 포함(D10 93).
  - `opendart_audit_s5_test.go`: `dartAuditStrip` · `dartAuditHit` 서명에 `sp` 추가(기대값 변화 0).
  - `w3cc_report_test.go` 감사의견 줄 일곱: 옛 꼬리 「 — **경고: 20% 초과**」 → 위 줄 「- 감사 판정 불가 — N/M (x%) · 확인 불가 u · 못 읽음 k」(`5×(u+k) > n+k`), 「못 읽음 k종목」 → 「못 읽음 k (코드 내역) · 보고서 없음 a · 단계 뒤 접수 f」(0 이어도 찍음). 연속 줄 제목에 「(상태 결측 전체)」.
  - 골든 1줄(별도 커밋 `081493c97`): 연속 줄 제목의 「(상태 결측 전체)」 — 「문구」 1 · 「판정」 0 · 숫자 줄 0.
- **Manager 독립 변이**(`analysis/harness/w3ca6_mgr_mutation/manager_mutate.py` — 구현자 목록을 보지 않고 생산 diff 에서 고름, **77개** · 원장 `analysis/mutation/w3ca6-manager-mutations.txt`): 판정 쪽 45(`f87071255`) · 리포트 쪽 32(임시 워크트리 `4bee1a81f` — `report_w3cc.go` 는 `4bee1a81f..c3f7de50b` 에서 0줄). 판마다 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변.
  | id | 결과 | 변이 | 처리 |
  |---|---|---|---|
  | 74개 | CAUGHT | — | — |
  | b21 | BUILD-FAIL → CAUGHT | 사유 기록 없음을 안 적음 | Manager 가 쓴 변이문이 컴파일 안 됨(`declared and not used: coded`) — 다시 써서 CAUGHT |
  | b24 | **생존** → CAUGHT | 보고서 없음을 종목 · 일로 셈 | 같은 종목이 두 날 보고서 없음인 입력이 없었음 → `TestW3ca6ReportAbsentSymbolNotDay`(`c3f7de50b`) |
  | d16 | **생존** → CAUGHT | 용어 뒤 건너뛰는 조사에서 「을 · 를」 을 뺌 | 「한정의견을 - 해당없음」 꼴 단언이 없었음 → `TestW3ca6ObjectParticleDelim`(`c3f7de50b`, 대조군 「한정의견을 강조사항 - 해당없음」 발동 포함) |
  | s5 | 동등 | 줄바꿈도 공백 자리(`sp`)로 적음 | `sp` 를 읽는 자리는 `dartAuditDelimDenied` 의 `nl[k] \|\| sp[k]` **한 곳**(`rg '\bsp\b' opendart_audit.go` 로 셈)이고 줄바꿈이면 `nl[k]` 가 이미 참 — 시험으로 가를 수 없음 |
  옛 판(`4bee1a81f`, 13번째에서 Manager 가 중단)의 생존 a9(빼기 기호 「−」 를 구분자로 넣음)는 구현자가 `f87071255` 에서 시험으로 닫았고 판 2 에서 CAUGHT.
  **합계 77 = CAUGHT 76 · 동등 1 · 생존 0**(재확인 판 `c3f7de50b`: b24 · d16 CAUGHT, s5 생존 그대로).
- **not-applicable**: 다중 적대 리뷰 — 감사의견 판정(`opendart_audit.go`)은 오프라인 종이 비교 도구의 판정이고 주문 · 원장 경로가 아니라 비례 원칙으로 구현자 자기 리뷰 1회와 Manager 독립 변이 · 줄 단위 대조로 갈음. 외부 리뷰(Codex)는 a233 종결 전 1회로 4.4 에 그대로.
- **잔여(기록 — 사람이 정할 것은 보고에 올림)**:
  1. 그 밖 꼴(「한정 <라벨>: 미해당 · 아닙니다」)은 A6 규칙 그대로 미발동/통과로 내려감 — D10 96 ② 로 W3c-D 실측 뒤 정함. W3c-D 절반 수집(1,980 회사, 2026-12-09)에서 구분자 · 문장 꼴은 0건이었음(표기 다섯뿐).
  2. `logicstop.go:151,163` 이 `Audit == nil` 이면 늘 `audit_unread` 를 붙여 못 읽음 코드 내역에 겹쳐 찍힘 — 사람 결정 대기.
  3. 머리 줄 분모 M = n + k · 보고서 없음 분모 n + k + a 읽기 — 사람 확인 대기.
  4. 「적정」 없는 세 줄 확인 불가 고정(D10 95) — 그대로.
  5. Manager 변이 리포트 쪽 32개는 `4bee1a81f` 에서 잰 값 — 그 뒤 `report_w3cc.go` 0줄 · 시험은 더하기만이라 다시 돌리지 않음(b24 만 `c3f7de50b` 에서 재확인). 병합 트리 전판 재실행은 병합 때.
- **병합(D10 98 — 채팅 답 「병합 · push 승인」, 2026-12-10)**: 기능 브랜치에 `git merge --no-ff` → `cc3106ceb`(부모 `22e6bf079` · `c3f7de50b`, 충돌 0). 병합 전 `git fetch` 로 원격 로트 = `c3f7de50b` · 원격 기능 브랜치 = `8077e5c80` 확인.
  - 병합 트리에서 패키지 **PASS 608 · FAIL 0 · SKIP 0**(35.9 s, 메모리 상한 6G) · `go vet` rc 0 · `gofmt -l` 빈 출력(이번에는 Manager 가 직접 돌림).
  - Manager 변이 77개를 병합 트리에서 전판 재실행(옮긴 자리의 하네스, `--dry` 앵커 어긋남 0): **CAUGHT 76 · 생존 1(s5 — 위 표의 동등)**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/w3ca6-manager-mutations-merged-rerun.txt`, 02:51~03:41 KST).
  - 병합이 도구 폴더에 들여온 것(`git diff --numstat cc3106ceb^1 cc3106ceb -- tools/`): `opendart_audit.go` 77/28 · `report_w3cc.go` 74/13 · 골든 1/1 · 기존 시험 다섯 파일 31/20 · `w3ca6_test.go` 315/0 · `w3ca6_report_test.go` 229/0. `report.go` · `laneb.go` · `logicstop.go` · `account.go` · `state.go` 0줄. 도구 폴더 · change 폴더 밖 0파일.
  - 병합 트리를 검증한 뒤의 커밋은 문서만(`tools/` 0줄 — D10 94). push 전 커밋 목록 · `ls-remote` 대조 · force 계열 금지는 push 때 재서 보고에 올림.
  - 외부 리뷰(Codex) 없이 병합 — a233 종결 게이트 목록에 그대로 남음.

## 44. W3c-A7 — 감사의견 당기 빈 칸 행 건너뛰기 · 당기 표지 띄어쓰기 변형(D10 99 · 100) + W3c-D 실측 병합 — Manager 독립 검증(2026-12-10)

- **범위**: 로트 `feat/a233-w3c-a7-blank-row-and-current-mark` `ac016b8dd..951a85f29`(커밋 둘 — `67aa6e409` 구현 → `951a85f29` Manager 생존 보강). 생산 변경은 `opendart_audit.go` +47/−8 하나(`dartAuditIsCurrent` · `dartAuditCurrentVerdict` 의 의견 없음 갈래와 마지막 switch · 새 도우미 `dartAuditSquash` · `dartAuditBlankAuditor` · 새 상수 `dartAuditCurrentMarkSplit` · 주석), 새 시험 `w3ca7_test.go` +293. 기존 시험 · 골든 · `report*.go` · `assemble_laneb.go` · 사유 코드 값 0줄(`git diff --stat ac016b8dd..951a85f29 -- tools/` 2파일).
  W3c-D 로트 `feat/a233-w3c-d-real-opinion-census` `8077e5c80..727eb8f84` 는 하네스 · 측정 문서뿐이고 `tools/` 0파일(안의 `zz_w3cd_test.go` 는 `//go:build ignore`).
- **실제 자료 대조(Manager — `analysis/measurements/w3ca7-manager-verify.txt`)**: 응답을 읽은 2,900 회사를 도구에 직접 넣음. 편집 전 통과 2,028 · 비적정 103 · 확인 불가 769 → 로트 끝 통과 2,637 · 비적정 103 · 확인 불가 160(5.5%). **도구 대 시제품 어긋남 0/2,900**(편집 전 · 로트 끝 둘 다). 바뀐 것은 「확인 불가 → 통과」 609(빈 칸 594 · 당기 표지 15)뿐 — 「통과 → 다른 판정」 0 · 비적정 변화 0. 사전 측정(`w3ca7-premeasure.txt`)과 같은 수.
- **재실행(Manager, `git archive` 사본 · 메모리 상한 6G)**: 로트 끝 `67aa6e409` 최상위 시험 614 통과 · 실패 0 · `go vet` rc 0 · `gofmt -l` 빈 출력. 기존 기대값 변경 0(구현자 보고 — 기존 시험 파일 diff 0 으로 확인).
- **구현자 적대 리뷰 #1(당기 표지가 여러 기수에 붙은 회사)**: 실측 41 회사, 지적한 꼴(최신 기수 전부 빈 칸 + 옛 기수 적정 → 통과)은 0 회사. 세다가 기존 동작의 문제 1 회사(최신 기수 적정 · 가운데 기수 비적정 → 회사 전체 비적정)를 찾음. 사람 결정 D10 100: **별도 로트 W3c-A8**(가장 큰 기수 묶음만 당기 · 최신 기수 공란은 확인 불가)로 닫는다 — A7 은 지금 범위로 닫음.
- **Manager 독립 변이**(`analysis/harness/w3ca7_mgr_mutation/manager_mutate.py` — 구현자 목록 22와 다른 축 14): 로트 끝 **CAUGHT 12 · 생존 2**.
  | id | 결과 | 변이 | 처리 |
  |---|---|---|---|
  | 12개 | CAUGHT | — | — |
  | m14 | **생존** → CAUGHT | 「(당)기」 가 끝에 있을 때만 당기 | 표지 뒤에 글이 붙은 표기의 못이 없었음 → `TestW3ca7SplitMarkBoundaries`(`951a85f29`) |
  | m16 | **생존** → CAUGHT | 둘째 표지를 「(당)」 으로 넓힘 | 「(당)분기」 · 「(당)반기」 가 당기 아님을 고정한 줄이 없었음 → 같은 시험 |
  새 시험 줄의 변이 대조(D10 100 「변이 코드에서 실패, 원본에서 통과」): 원본 PASS · m14 에서 뒤에 글 붙은 2줄 실패 · m16 에서 「(당)분기」 류 4줄 실패 · 둘째 표지를 뺀 변이에서 정상 「(당)기」 5줄 실패(줄 단위 출력은 측정 문서 [4]).
  뒤에 글이 붙은 2줄은 A7 에서 **지금 규칙(D10 99 ② 「들어 있음」)대로 당기**로 고정했다(Manager 읽기 — D10 100 「Manager 가 읽은 것」 (가)). W3c-A8 이 「끝에 있을 때만」 으로 생산과 이 두 줄의 기대값을 함께 뒤집는다.
- **not-applicable**: 다중 적대 리뷰 — 오프라인 종이 비교 도구의 판정이고 주문 · 원장 경로가 아니라 비례 원칙으로 구현자 자기 리뷰 1회(gstack — Codex 는 네트워크 금지로 건너뜀)와 Manager 독립 변이 · 실제 자료 전수 대조로 갈음. 외부 리뷰(Codex)는 a233 종결 전 1회로 그대로.
- **병합(D10 100 승인 조건)**: A7 → `ce25f82b9`, W3c-D → `bd12e17db`(로트마다 병합 커밋을 나눔, 충돌 0).
  - 병합 트리 `bd12e17db`: 최상위 시험 **615 통과 · 실패 0 · 건너뜀 0** · `go vet` rc 0 · `gofmt -l` 빈 출력 · 실제 자료 회사별 판정 파일이 로트 끝과 바이트 동일.
  - Manager 변이 14개를 병합 트리에서 전판 재실행: **CAUGHT 14**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/w3ca7-manager-mutations-merged-rerun.txt`).
  - 병합이 도구 폴더에 들여온 것(`git diff --stat 589d03427..bd12e17db -- tools/`): `opendart_audit.go` 47/8 · `w3ca7_test.go` +293 둘뿐.
  - 병합 트리를 검증한 뒤의 커밋은 문서만(`tools/` 0줄). push 전 커밋 목록 · `ls-remote` 대조 · force 계열 금지는 push 때 재서 보고에 올림.
- **잔여**:
  1. W3c-A8(D10 100) — 가장 큰 기수 묶음만 당기 · 「(당)기」 는 라벨 끝에서만 · 최신 기수 공란 → 확인 불가(사유 코드) · 기수를 못 읽는 라벨 → 확인 불가. 41곳 전수를 도구로 다시 셈.
  2. 형식 오류 23 회사(한 사업연도에 사업보고서 둘 — 1곳만 확인) — 도구가 거절 = 못 읽음. 어느 보고서를 고를지 사람 결정 전.
  3. 남는 확인 불가 160: 당기 표지 없음 114(「-」 뿐 55 · 「제N기」 뿐 19 등) · 의견 없음 46(감사인 칸에 값이 있는 행 43 회사 · 전부 빈 칸 3 회사).
  4. 도구의 OpenDART TLS 결함(`GODEBUG=tlsrsakex=1` 없이는 전송 실패) — KR 켜기(5.2) 전 별도 처리.

## 45. W3c-A8 — 가장 큰 기수 묶음만 당기 · 최신 기수 공란 · 기수 못 읽음(D10 100 · 101) · 이웃 기수 차 가드(D10 100 · 101 · 102) — Manager 독립 검증(2026-12-10, 병합됨 `c0ff92f24`)

- **범위**: 로트 `feat/a233-w3c-a8-latest-term-only` `d676fc3c5..03771f882`(커밋 하나, 원격 일치). 생산 변경은 `opendart_audit.go` +123/−8 하나 — 고친 함수 `dartAuditIsCurrent`(「(당)기」 는 끝일 때만) · `dartAuditCurrentVerdict`(가장 큰 묶음의 행만 · 새 갈래 둘), 새 함수 `dartAuditPeriodKey`(기수 읽기) · `dartAuditLatest`(묶기), 새 사유 코드 `audit_latest_period_blank` · `audit_period_unreadable`. 시험 `w3ca8_test.go` +327 · `w3ca7_test.go` +5/−3(뒤에 글이 붙은 「(당)기」 두 줄의 기대값이 당기 아님으로 — D10 100 (가)). 리포트 · 조립 · 골든 · 기존 사유 코드 값 0줄.
- **조건 ⑴ 도구 값과 시제품 값(`analysis/measurements/w3ca8-manager-verify.txt`)**: 2,900 회사 회사 단위 어긋남 0(판정 · 사유 · 기수 묶음 수). 기수 묶음 여럿 41(둘 39 · 셋 2 — 시제품과 같은 회사 집합) · 비적정 → 통과 1 · 통과/확인 불가 → 비적정 0 · 한 칸 밀림 꼴 37 · **41곳 밖 2,859 회사의 판정 · 사유 코드 변화 0**. 집계: 통과 2,637 → 2,638 · 비적정 103 → 102 · 확인 불가 160 → 160(의견 없음 46 → 45 · 최신 기수 공란 0 → 1).
  - 시제품과 다른 값 하나: 「기수 미상 · 단일 묶음 구제」 계수 시제품 3 → 도구 1. 판정 차이 0 — 시제품이 분기 · 반기 표지 라벨 2곳을 못 읽음으로 친 것이고, 도구는 승인된 세부대로 그 표지를 키의 둘째 칸으로 읽는다. 사람에게 보고함.
- **조건 ⑵ 겹침**: 41 ∩ 형식 오류 23 = 0 · 41 ∩ 보고서 없음 1,101 = 0(`w3ca8-premeasure.txt` 덧붙임).
- **조건 ⑶ 원문 대조**: 5곳 불일치 0(`w3ca8-original-crosscheck.txt`) — 원문 표 = 수집 응답 · 표지 기수 = 가장 큰 기수 · 감사용역 표의 기수별 감사인 = 감사의견 표.
- **재실행(Manager, `git archive` 사본 · 메모리 상한 6G)**: 최상위 시험 627 통과 · 실패 0 · 건너뜀 0 · `go vet` rc 0 · `gofmt -l` 빈 출력. 구현자 변이 31/31(판 1 의 컴파일 실패 둘은 변이 문장을 고쳐 다시 돌림 — 원장에 기록).
- **Manager 독립 변이**(`analysis/harness/w3ca8_mgr_mutation/manager_mutate.py` — 구현자 목록과 다른 축 9): **CAUGHT 9 · 생존 0**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/w3ca8-manager-mutations.txt`). 축: 같은 글 판단을 원문으로 · 당기 행이 둘이면 한 묶음 · 묶음 수를 행 수로(두 자리) · 「기」 가 뒤 어딘가에 있으면 기 번호 · 연도를 기 번호보다 먼저 · 표지 비교 뒤집기 · 기수 읽기에서 공백 지우기 빼기 · 빈 칸이 하나라도 있으면 최신 공란.
- **리포트 셈(구현자 지적 1 — 브리프 정정)**: 새 사유 코드 둘은 판정 기록(Audit)이 있는 실제 경로에서 기존 `audit_opinion_absent` 와 같은 「확인 불가」 칸에 세어지고 리포트에 새 줄은 생기지 않는다(`TestW3ca8ReportCountsNewCodes` 가 두 경로를 고정). 브리프의 「audit_ 접두 = 못 읽음으로 센다」 는 Audit 이 없는 기록에만 맞는 말이었다 — 사람 결정(「리포트에는 새 줄을 만들지 않는다」)과는 어긋나지 않는다.
- **not-applicable**: 다중 적대 리뷰 — 오프라인 종이 비교 도구의 판정이라 구현자 자기 리뷰 1회(gstack — Codex 는 네트워크 금지로 건너뜀) + Manager 독립 변이 + 실제 자료 전수 대조로 갈음. 외부 리뷰는 a233 종결 전 1회로 그대로.
- **잔여 · 사람이 정할 것**:
  1. **더 큰 기수가 오타일 때**(구현자 지적 2, A8 이 새로 만든 방향): 「제75기(당기)」 적정 + 「제57기(당기)」 비적정이면 진짜 비적정이 옛 묶음으로 밀려 통과가 된다. 실제 41곳은 전부 이웃 기수 차 0 또는 1. 「묶음 사이 기수 차가 1 보다 크면 확인 불가」 가드를 둘지 사람 결정.
  2. 「기」 앞 숫자 규칙이 「31기준」 같은 글의 숫자도 기 번호로 읽는다(실제 표기 0 — 걸리면 기 번호가 둘이 되어 못 읽음 = 확인 불가 쪽).
  3. 당기 표지가 없는 행의 기수가 더 큰 표는 이 로트 밖(실제 0 회사).
  4. A7 의 전수 측정 문서가 옮겨 적은 기존 픽스처의 실제 접수번호 · 감사인 이름(사람에게 물음 — A8 문서는 옮겨 적지 않음).
- **기수 차 가드(D10 102 — 잔여 1 의 처분)**: 사람 결정 「권장대로」 = 둔다. 로트 보강 커밋 `a59075c61`(`03771f882..a59075c61` — 생산 `opendart_audit.go` +10/−1: `dartAuditLatest` 가 당기 행의 서로 다른 기수를 크기순으로 놓아 **이웃한 쌍 하나라도 차가 1보다 크면** 못 읽음 → `audit_period_unreadable`. 연도 꼴에도 같음. 당기 라벨이 한 종류인 갈래에는 안 걸림. 새 사유 코드 · 리포트 줄 · 계수 0).
  - 시험 `TestW3ca8GapGuard` · `TestW3ca8GapGuardRowOrder`(지어낸 값 — 큰 기수 적정 + 먼 기수 비적정 → 확인 불가 · 반대 배치 · 차 1 은 그대로 · 세 묶음 연속/가운데 빔 · 연도 꼴 · 행 순서 섞기). RED: 가드 전 생산에서 9줄 실패.
  - 구현자 변이 G01~G06 6/6(처음부터 잡힘) · 기대값이 바뀐 기존 시험 0(가드 return 에 계측을 끼워 패키지 전체를 돌려 셈 — 발동 9번 전부 새 시험).
  - **실제 자료**: 가드 전 로트 끝(`03771f882`)과 가드 뒤(`a59075c61`)의 회사별 판정 파일이 **바이트 동일** — 2,900 회사에서 가드가 바꾼 판정 0(41곳의 이웃 기수 차가 전부 0 또는 1 이라는 사전 측정과 맞음).
  - 구현자가 남긴 측정 몫: 합병 · 기수 재시작으로 기수 번호가 실제로 건너뛴 회사는 이 가드로 확인 불가가 된다 — 사업연도 2025 자료에는 0 회사. 다른 해에는 재지 않았다.
- **병합(D10 102 승인)**: 기능 브랜치 `980d010f2` + 로트 `a59075c61` → 병합 커밋 `c0ff92f24`(`--no-ff`, 충돌 0).
  - 병합이 도구 폴더에 들여온 것: `git diff 980d010f2 c0ff92f24 -- tools/` 와 로트 자체의 `git diff d676fc3c5 a59075c61 -- tools/` 가 sha256 동일 — `opendart_audit.go` +131/−8 · `w3ca7_test.go` +5/−3 · `w3ca8_test.go` +382 셋뿐.
  - 병합 트리(`analysis/measurements/w3ca8-merged-verify.txt`): 최상위 시험 **629 통과 · 실패 0 · 건너뜀 0** · `go vet` rc 0 · `gofmt -l` 빈 출력 · 실제 자료 회사별 판정 파일이 로트 끝과 바이트 동일 · 도구 대 시제품 어긋남 0.
  - **판정 변화 표(편집 전 = A7 병합 트리 → 병합 트리, 2,900 회사)**: 통과 2,637 → 2,638 · 비적정 103 → 102 · 당기 행 없음 114 → 114 · 의견 없음 46 → 45 · 최신 기수 공란 0 → 1 · 기수 못 읽음 0 → 0. 바뀐 회사 2(비적정 → 통과 1 · 사유 코드만 1) · → 비적정 0 · 41곳 밖 2,859 회사의 판정 · 사유 코드 변화 0.
  - Manager 변이를 병합 트리에서 전판 재실행 — 앞의 9 + 가드용 독립 축 3(가장 작은 두 기수만 봄 · 건너뛰면 당기 행 전부로 판정 · 기 번호 꼴에는 안 걺): **CAUGHT 12 · 생존 0**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/w3ca8-manager-mutations-merged-rerun.txt`).
  - 안 한 것: 구현자 변이 X01~X31 은 가드 뒤 다시 돌리지 않았다(구현자 보고 — 기존 픽스처에 이웃 차 > 1 인 입력이 0 이라 입력 · 판정은 같지만, 변이 코드가 차 > 1 을 새로 만들면 가드가 다른 판정으로 덮어 「잡은 시험」 목록이 달라질 수 있고 생존으로 바뀌는지는 재지 않음).
  - 병합 뒤 커밋은 문서 · 하네스만(`tools/` 0줄). main 병합은 따로 승인.
- **잔여 4 의 처분(D10 102)**: A7 전수 측정 문서는 접수번호 10 값 · 감사인 이름 6 값을 번호로 가린 판으로 바꿈(`980d010f2`, 식별자 대조 0건). 시험 파일 16개의 표본 픽스처 값 · 설계 문서의 예전 표본 종목코드는 별도 로트(판정 기대값이 걸림). 이미 올라간 커밋의 역사에는 값이 남는다(역사 다시 쓰기 안 함).

## 46. V5 — 레그 2 · 3 체결 수량을 사다리 분모에 더함 · 당일 ATR 0 이면 물타기 판정 건너뜀 · 「사다리 소진」 이 다른 매도를 막지 않음 · 부록 C 71(D10 85) — Manager 독립 검증(2026-12-10, 병합 전)

- **범위**: 로트 `feat/a233-v5-leg-ladder-base-atr-zero` `cc205be36..420e63b34`(커밋 하나, 원격 일치). 생산 변경은 둘 — `account.go` +7/−2(`buyFill` 의 레그 갈래: `LadderBase != ""` 일 때만 체결 수량을 더함 + 주석 둘) · `laneb.go` +4/−2(`laneBSignals`: `!ok || atr.Sign() <= 0` → 결측 갈래 + 주석). 시험 `v5_test.go` +324(새 시험 넷) · `v3_rules_test.go` +11/−6 · `v3_appendix_c_test.go` +4/−3. 「이 로트가 아닌 것」(`takeProfitAt` · `stopAt` · `entryATR` · `CheckRecords` · 리포트 등) diff 0줄 — Manager 가 diff 를 읽어 확인.
- **호출 자리(구현자가 `rg` 로 셈)**: `buyFill` 생산 1곳(`placeBuy` 안) · `laneBSignals` 생산 1곳. 부분 체결 모형이 없어 주문 하나에 `buyFill` 한 번.
- **재실행(Manager, `git archive` 사본 · 메모리 상한 6G)**: 최상위 시험 **633 통과 · 실패 0 · 건너뜀 0**(전 629 + 새 4) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- **변이**: 구현자 18/18(처음부터 잡힘 16 · 시험을 더해 잡힘 1 = 「레그 주문을 만들 때 더함」 — 더하기 전 생존을 실측하고 `TestV5LegOrderLeavesBaseAlone` 추가 · 확인용 1). **Manager 독립 축 5: CAUGHT 5 · 생존 0**, 대조군 앞뒤 GREEN · 원본 sha256 불변(`analysis/mutation/v5-manager-mutations.txt`, 하네스 `analysis/harness/v5_mgr_mutation/manager_mutate.py`) — 레그 3 은 빼고 레그 2 만 · 더하지 않고 뺌 · 체결 전 보유를 더함 · 7단계를 마친 포지션에는 안 더함 · ATR 0 결측 갈래를 계좌 B 에만.
- **기대값이 바뀐 기존 시험**(`analysis/measurements/v5-expectation-changes.txt` — 전부 D10 85 V3 결정 3 = ATR 0): `TestV3AppendixC/C14`(사건 0 → B 에 `atr_unavailable` 한 줄, 주문 0 그대로) · `TestV3AveragingTrigger` 의 ATR 0 행 셋(물타기 · 가드 → 결측) · 가드 행 둘은 입력만 ATR 0 → 2/7 로(재던 것 유지) · 「하한 뒤 가드」 를 0 < ATR 로 재는 새 행 하나. 레그 분모(①) 때문에 기대값이 바뀐 기존 시험 0.
- **부록 C**: 대조표 69 → 71(C70 · C71 = `TestV5ATRZeroSkipsAveraging` 의 서브시험 둘). 대조표 건수를 세는 시험은 없음.
- **not-applicable**: 다중 적대 리뷰 · 정식 변이 원장 — 오프라인 종이 비교 도구(주문 · 원장 경로 아님)라 비례 원칙으로 구현자 자기 리뷰 1회(gstack 로컬 + 적대 리뷰 에이전트 1 — CRITICAL 0 · INFORMATIONAL 5)와 Manager 독립 변이로 갈음. FLM before/after · Branch Test Map 은 `analysis/ast-evidence/v5--*`.
- **사람이 볼 것(구현자 지적 — 결정 문장이 말하지 않은 곳)**:
  1. **레그 몫을 소급하지 않는다.** 레그가 k단계 뒤에 체결되면 그 레그 수량의 k/7 은 사다리로 끝내 팔리지 않고 남는다(출구는 손절 · 논리 손절). 예: 레그 1 = 10주로 1단계를 지난 뒤 레그 2 = 5주 체결 → 남은 6단계가 15/7 씩 → 사다리 합계 10/7 + 6 × 15/7 = 100/7 ≈ 14.29주, 남는 몫 5/7주. 3단계 뒤 체결이면 15/7 ≈ 2.14주. 사람 원문은 「단계 인덱스는 레그 체결로 흔들리지 않음」 까지이고 소급 여부는 없다 — 누적분에 레그 × k/7 을 한 번 더해 주는 방법이 있으나 「누적분 불변」(tasks 3.30)과 부딪힌다.
  2. **ATR 0 인 날에도 레그 2 · 3 주문은 선다.** 「skip = 물타기 판정만」 은 Manager 읽기(D10 85 에 적어 둠)다. 사람의 까닭(「데이터 오류가 주문이 되는 것」)은 레그에도 닿을 수 있고 v10 참조 구현은 그 포지션 판정 전체를 건너뛴다. 레그 조건(종가 ≥ 직전 레그가 · 새 주 · 신호 통과)은 ATR 을 읽지 않는다.
  3. 옛 원장은 이전하지 않는다 — V5 전에 「사다리 시작 뒤 레그 체결」 이 저장된 포지션은 작은 분모 그대로 읽힌다(상태 디렉터리는 열람이 막혀 있어 그런 원장이 실제로 있는지 미확인, D10 85 의 미확인과 같은 뿌리).
  4. 리포트에 「ATR 결측 — 판정하지 않음」 문구는 따로 없다 — 물타기 금지 사유는 기존 `atr_unavailable` 로 세어진다(`report.go` 0줄).
  5. B · B-noavg 의 현금이 물타기로 이미 갈렸으면 레그 체결 수량이 달라 분모도 갈릴 수 있다(D10 83 의 기존 한계).
- **병합**: §47 로 이어짐(보강 뒤 병합).

## 47. V5 보강(회신 D10 103) — 늦은 레그 잔여 기록 · 물타기 체결의 단계 번호 · ATR 결측이면 레그 2 · 3 도 건너뜀 — Manager 독립 검증(2026-12-10, 병합됨 `b7f154660`)

- **범위**: 로트 `420e63b34..b5ff0ff74`(보강 커밋 하나, 원격 일치). 생산 변경 `account.go` +32/−5(`Position.unsold_from_late_legs` · `Trade.late_leg_unsold` · `Trade.sell_steps_at_averaging`(포인터 — 0 도 기록) · `buyFill` 의 잔여 누계 · `CheckRecords` 의 새 칸 검사 셋) · `laneb.go` +10/−3(`legDue` 를 결측 판정 앞으로 · 결측 갈래에서 레그 조건이 맞았을 때만 두 계좌에 `leg_blocked`/`atr_unavailable` 를 남기고 `continue`). 리포트 0줄. FLM before/after 셋(`ast-evidence/v5b--*`) · Branch Test Map.
- **조건식은 그대로**: `!ok || atr.Sign() <= 0` 과 C14 · C70 · C71 · 발동가 표의 물타기 기대값은 안 바뀜(0 과 결측의 충돌 — D10 103 「열림」, 답 대기). 새 시험의 결측 픽스처는 봉 14개(`atr14` ok=false)뿐.
- **병합 트리 재실행**(`analysis/measurements/v5b-merged-verify.txt`): 도구 폴더 트리 해시가 로트와 같음 · 최상위 시험 **637 통과 · 실패 0**(전 633 + 새 4) · `go vet` rc 0 · `gofmt -l` 빈 출력 · `tools/` 의 생산 파일은 `account.go` · `laneb.go` 둘뿐 · 문서 커밋 둘은 `tools/` 0줄.
- **변이**(`analysis/mutation/v5b-merged-mutations.txt`, 병합 트리): 구현자 36(앞 18 재실행 + 보강분 18) CAUGHT 36 · **Manager 독립 11(앞 5 + 보강분 6) CAUGHT 11** · 생존 0 · 대조군 앞뒤 GREEN. 사람이 이름 댄 「ATR 결측으로 레그를 만들어 보는 변이」 = 구현자 C01 · Manager n1, 둘 다 잡힘(봉 부족 결측 시험이 잡으므로 ATR 0 줄을 되돌려도 잡힘).
- **기대값이 바뀐 기존 시험**(`v5-expectation-changes.txt` 6~10번): 실제 결측 1(`TestAveragingATRUnavailableKeepsLegs` → `…SkipsLegs`: 레그 2 → 주문 0 + `leg_blocked`) · **ATR 0 픽스처로 결측 갈래를 타는 줄 3(사람 답이 「0 은 하한」 이면 되돌릴 줄)** · 골든 1(물타기 체결 한 건에 `"sell_steps_at_averaging":0` 한 칸 — 그 밖의 차이 0).
- **회신 1절 실측**: 저장된 단계 0(V5 전 · 후 도구의 `verify` 둘 다 「검증할 상태 단계가 없음」, 기본 경로만 봄) → 저장된 늦은 레그 0. 소급하지 않는 결정은 앞으로 생길 경우만을 위한 것.
- **사람이 볼 것**:
  1. **0 과 결측** — D10 103 「열림」(회신 둘째 줄 대 D10 85 결정 3 · 회신 5절). 지금 병합된 것은 D10 85 쪽(0 = 결측).
  2. **옛 원장의 늦은 레그는 `CheckRecords` 로 못 잡는다**(원장에 선후가 없음 — 새 칸은 새 체결에만). 재계산(`verify`)은 잡으리라는 추론이나 미실측. 회신 5절 기준(「잡아내지 못하면 그 자체가 다음 로트」)에 해당하는지는 사람 판단 — 저장된 옛 원장이 0 이라 실제로 넘어올 것이 없음.
  3. 리포트에 「늦은 레그 잔여 n주」 문구는 없다 — 매수 체결을 문장으로 찍는 자리가 리포트에 없어 체결 기록의 칸으로만 남음(새 절 · 새 집계를 만들지 않음). `leg_blocked` 건수도 원장 사건으로만 셀 수 있음.
  4. 체결 기록 쪽 새 칸의 원장 검사(레그가 아닌 체결의 `late_leg_unsold` · 0..7 밖의 `sell_steps_at_averaging`)는 없음 — 포지션 쪽 칸만 검사.
- **not-applicable**: 다중 적대 리뷰 · 정식 변이 원장 — 오프라인 종이 비교 도구라 비례 원칙으로 구현자 자기 리뷰 1회(`v5b-self-review.txt` — blocker 0) + Manager 독립 변이. CodeGraph: 로트 워크트리에 색인 없음 → `rg` 로 대체(구현자 보고).
- **병합**: 기능 브랜치 `b7f154660`(--no-ff). main 은 따로 승인.

## 48. V5d — ATR 사유 코드 분리(0 은 `atr_zero` · 봉 부족은 `atr_unavailable`, D10 105 · 106) — Manager 독립 검증(2026-12-10, 로컬 병합 `aae64169f` · push 는 사람 보고 대기)

로트 `f66d05c39`(브랜치 `feat/a233-v5d-atr-zero-reason`, 기준 `5f6a0b073`). 사람 조건 셋(D10 106): ① 행동 0 변화 ② 시험 두 줄(0 → `atr_zero` · 봉 부족 → `atr_unavailable`) ③ 옛 원장 재읽기에서 판정이 달라지는 곳 0 + 진입 쪽 「0 = 결측」 고정 시험 유무.

- **병합 트리**(`analysis/measurements/v5d-merged-verify.txt`): 도구 폴더 트리 해시가 로트와 같음(`35c4cba5…`). 사본에서 640/0(기준 637 + 새 시험 3) · `go vet` rc 0 · `gofmt -l` 빈 출력. `tools/` 변경은 생산 넷(`account.go` +8/−3 · `rules.go` +20/−4 · `laneb.go` +4/−4 · `report.go` +9/−4) + 시험 · 골든 하나. 도구 폴더 · change 디렉터리 밖 변경 0.
- **① 행동 0 변화**: 기존 시험 파일에서 바뀐 기대값 줄(주석 제외)을 Manager 가 `git diff -U0` 로 전수 — 전부 `ReasonATRUnavailable` → `ReasonATRZero` 이고 주문 · 수량 · 체결 기대가 바뀐 줄 0(같은 파일 60행 기록). 리포트: `atr_zero` 는 진입 줄 「ATR 결측 — 손절선 미정」 · 물타기 줄 「ATR 결측(atr_unavailable)」 에 함께 셈 — 새 문구 · 새 줄 0(`TestV5dReportCountsATRZeroWithMissing` 이 두 원장의 머리말 바이트 동일로 고정).
- **② 한 규칙**: 0 과 봉 부족을 가르는 자리는 `rules.go` `usableATR14` 한 곳, 진입(`entryATR`) · 물타기 · 레그(`laneBSignals`)가 그것을 씀. 진입 쪽 「0 = 결측」 고정 시험은 이미 있었음(`TestV2EntryATRMissingNoOrder` 의 평탄 창 행 · `TestV3EffATR` 「ATR 0 stays missing」) — 새 줄 없이 기대 코드만 바뀜.
- **③ 옛 원장**: 사유 코드를 읽는 생산 자리는 리포트 둘뿐(Manager `rg` 전수 — 주문 · 수량 · 손절 · 단계 판정에 닿는 자리 0). 옛 코드로 만든 리포트 골든과 바이트 대조(`TestV5dOldLedgerReportUnchanged`). **숨기지 않고 적는 한 자리 — `verify` 의 다시 계산**: V5d 전에 ATR 0 인 날이 `atr_unavailable` 로 저장된 단계는 다시 계산하면 `atr_zero` 가 나와 기록(events)에서 바이트가 갈린다(계좌 · 체결 · 진행은 같음 — `TestV5dVerifyRecomputeDiffersOnlyInRecord`). 저장된 단계는 0개(§47 실측)라 지금 걸리는 것은 없음.
- **변이(병합 트리)**: 구현자 53/53 CAUGHT(v5b 36 — 그대로 25 · 앵커만 옮김 11 — + D01~D09 · H01~H03 · R01~R05, `analysis/mutation/v5d-merged-impl-mutations.txt`). Manager 독립 여섯(`v5d-merged-mgr-mutations.txt`, 스크립트 `analysis/harness/v5d_mgr_mutation/manager_mutate.py`): q2~q6 CAUGHT, **q1 SURVIVED** — 상수 `ReasonATRZero` 의 값을 `"atr_zero"` 에서 다른 철자로 바꿔도 640건이 전부 통과한다. 시험이 모두 상수 이름으로 비교하고 글자 값 `"atr_zero"` 를 직접 적은 시험 · 골든이 0 이기 때문(`"atr_unavailable"` 은 넷이 직접 적음). 사람이 정한 코드 글자(「0에는 `atr_zero`」)가 시험으로 고정돼 있지 않다는 뜻 — 행동 결함은 아님. **사람 조건(생존이 나오면 시험을 더하지 말고 먼저 보고)에 따라 시험을 더하지 않았고 병합 push 를 멈춤.**
- 구현자 기록의 작은 오류: `v5d-expectation-changes.txt` 가 골든을 「93 줄」 이라 적음(빈 줄을 뺀 수 — 실제 125 줄, sha256 은 맞음).

사람이 볼 것: q1 처분(글자 값을 고정하는 시험 한 줄을 더하고 병합 push 할지).

→ 사람 답(2026-12-10, D10 107): 「병합 푸시 하세요」 — 병합 `aae64169f` 를 그대로 올림. q1 은 잔여(글자 값 고정 시험 한 줄 — V4 뒤 시험 전용 로트).

## 49. V4 — 국면 악화 회차의 상한 초과 정정 매도(모든 계좌 · 큰 종목부터) · 알림 둘(D10 82 G2 · 105 · 106) — Manager 독립 검증(2026-12-10, 로컬 병합 `a2a5fe5e4` · push 는 사람 보고 대기)

로트 `b07c654d4`(브랜치 `feat/a233-v4-regime-reduce-all-accounts`, 기준 `f66d05c39` — V5d 로트 끝).

- **병합 트리**(`analysis/measurements/v4-merged-verify.txt`): 도구 폴더 트리 해시가 로트와 같음(`42b996fe…`). 사본에서 653/0(640 + 새 13) · `go vet` rc 0 · `gofmt -l` 빈 출력. 생산 변경: `account.go` +15/−2 · `account_day.go` +2/−4 · `lanea.go` +15/−15 · `laneb.go` +3 · `report.go` +3 · 새 파일 `regime_cap.go` 64 · `report_v4.go` 99. 도구 폴더 · change 디렉터리 밖 변경 0, 로트가 `design.md` · `tasks.md` · `review.md` 를 건드린 것 0.
- **Manager 가 읽은 것**(diff 전문): 정정 매도 · 알림은 `regimeCapCheck` 한 함수 — A · B · B-noavg 가 같은 함수를 부르고, 상한은 `accountCap` 한 곳(매수 `placeBuy` 도 같은 함수). 판정 불가일은 바로 반환(주문 0 · 알림 0), 악화 회차만 `reduceTo`, 그 밖 판정된 날은 노출 > (상한 + 0.10) × 총자산일 때 `cap_excess` 사건 한 줄(주문 0). `reduceTo` 는 전일 종가 평가액 큰 순 · 같으면 종목코드, 올림 단위 `reduceQtyUnit`(KR 1 · US 0.01), 남은 보유를 넘지 않음, 올림 전 필요 수량을 주문 `reduce_need` 에 실어 체결 `round_up_extra` 로 남김(둘 다 omitempty — 다른 주문 · 체결의 JSON 불변). 레인 B 사다리 칸을 고치는 줄 0.
- **(다) 경로**(구현자 `v4-path-check.txt`, 편집 전 AST): 뒤 단계 매도는 `sellFill` 의 `minRat(qty, held)` 가 남은 보유만 팖 — 지금 코드로 이미 됨. 「보유 0 인데 사다리가 살아 있는」 상태는 이 코드에 없음(보유가 0 이 되면 포지션을 지움) — 결과는 사람 답과 같음(없는 수량을 팔지 않음 · 칸 불변).
- **기대값 변경**(Manager `git diff -U0` 전수): `TestRegimeWorsening` 두 행(손실 큰 X 부터 → 평가액 큰 Y 부터) + 빈 B 계좌에 `regime_reduce` 한 줄이 생겨 사건 세는 줄 셋. 「안 팔던 것을 팔게 된」 것은 의도한 셋 — B · B-noavg 의 악화일 정정 · A 의 순서 변경 · US 올림 단위 0.0001 → 0.01주. 골든 셋은 바이트 그대로(알림 줄은 기록이 있을 때만 찍힘).
- **변이(병합 트리)**: 구현자 36 — CAUGHT 35 · SURVIVED 1(**C01**: B 에 A 의 상한 — 레인 B 는 KR 전용이고 `laneACap` 은 US 갈래만 달라 동등). Manager 독립 일곱(`v4-merged-mgr-mutations.txt`, 스크립트 `analysis/harness/v4_mgr_mutation/manager_mutate.py`) — v1 · v2 · v4 · v5 · v7 · v9 CAUGHT, **v8 SURVIVED**: 국면 판정 불가 연속 세기가 시장 사이로 새게(KR 끝의 줄이 US 로 이어지게) 바꿔도 653건 통과. 연속 알림 시험이 한 시장만 써서 「시장별로 센다」 가 고정돼 있지 않음(행동 결함 아님 · 시험 공백). **사람 조건(생존이 나오면 시험을 더하지 말고 먼저 보고)에 따라 시험을 더하지 않았고 병합 push 를 멈춤.**
- 로트 단계에서 닫은 것: 구현자 변이 O04(평가액 대신 가격으로 정렬)가 첫 판에 생존 — 픽스처마다 두 순서가 같은 답을 냄. 두 순서가 갈리는 행(세 계좌) 하나를 더해 닫음(Manager 승인). U01 은 panic 으로 잡혀 전용 단언이 안 보여 U01b(일관되게 3 → 2)로 다시 재서 전용 시험이 잡음.

사람이 볼 것(규칙 — Manager 가 코드에서 확인, 고치지 않음):
1. **등급 악화와 상한 하락이 어긋나는 회차**(US 레인 A 만). 악화는 국면 이름의 순위로만 판정(`account_day.go` 409~411), US 레인 A 상한은 200일선 아래면 50% 이하(`laneACap`). ① 중립(200일선 아래 · 상한 0.50) → 방어(0.50): 등급은 악화 · 상한은 그대로 → **지금은 정정 매도가 나감**(V4 전부터). ② 중립(20일선 아래 · 200일선 위 · 0.70) → 중립(200일선 아래 · 0.50): 등급 같음 · 상한은 내려감 → 정정 0(노출 > 0.60 이면 알림만). 사람 문장 「정정 매도는 국면이 악화되어 상한이 내려간 회차 하나뿐」 은 둘이 함께인 경우만 말함. KR 은 어긋남 없음.
2. **넘어간 정정 매도**. 시가 매도는 그 종목 분봉을 못 받았거나 유효한 봉이 0개인 날 체결되지 못하고 계좌 주문으로 다시 들어감(`account_day.go` 461~497 · 610~615). 다음 신호 단계는 그 주문을 다시 판정하지 않음 — 그 사이 국면이 회복됐거나 판정 불가여도 다음 체결 가능한 날 그대로 체결. 모든 시가 매도의 기존 동작이고 V4 로 B 의 정정 매도에도 해당.
3. minor: 연속 악화일에 넘어간 주문을 더 늘리면 `reduce_need` 가 새 값으로 바뀌어 앞 회차의 올림 몫이 기록에서 빠짐 · V4 전에 저장된 단계를 `verify` 로 다시 계산하면 악화일 · 10%p 초과일에서 바이트가 갈림(저장된 단계 0 — §47 실측).

## 50. T1 — 시험 전용 로트(행동 0줄): 판정 불가 연속 세기의 시장 분리 · 글자 값 `"atr_zero"` 고정(D10 108 1번) — Manager 검증(2026-12-11, 병합 `e5a5da84a`)

- 사람 답(D10 108 1번): V4 병합은 그대로 올리고(원격 `0676fdeeb`), 살아남은 변이 둘(§48 q1 · §49 v8)은 시험 전용 로트로 닫는다 — 「행동 0줄이어야 한다」.
- 로트 `9fcc7669a` → 로컬 병합 `e5a5da84a`. `tools/` diff 는 새 파일 `t1_pin_test.go` 하나(+121), 생산 `.go` 변경 0 — 조건 충족.
- 병합 트리: 655/0(전 653 + 2) · `go vet` rc 0 · `gofmt -l` 빈 출력. 변이(병합 트리 재실행): Manager v8 · q1 **CAUGHT**, 구현자 t01~t05 5/5, 무변이 대조군 앞뒤 GREEN. 기록 `analysis/measurements/t1-merged-verify.txt`.
- 시험이 고정한 것: ① 연속 세기는 시장별 — 「KR 2 + US 1 → 줄 없음」 · 「KR 2 → US 1 → KR 1 → KR 줄 하나」 · 「다른 시장의 판정된 날도 끊지 않음」 · 「두 시장 각자 3연속 → 줄 둘」. ② ATR 0 인 날 기록(물타기 금지 · 레그 건너뜀, B · B-noavg)의 사유 칸 글자가 `atr_zero`.
- gstack 리뷰: `not-applicable` — 시험 전용 · 새 파일 하나 · 생산 diff 0, 판별력은 변이 일곱으로 직접 잼.
- 사람에게 알린 것: 예시 「A 2회 → B 1회 → A 1회」 는 지금 규칙(D10 106)으로는 A 3연속이라 알림이 난다 — 시험은 지금 행동을 고정했고, 다른 시장의 날이 줄을 끊게 하는 것은 판정 변경(별도 결정).

## 51. V4b — 정정 회차 = 상한이 실제로 내려간 회차 · 넘어온 정정 매도 재판정(D10 108 2 · 3번) — Manager 독립 검증(2026-12-11, 로컬 병합 `33c958091` · push 는 사람 보고 대기)

- 로트 `1899c00f1` → 로컬 병합 `33c958091`(T1 병합 `e5a5da84a` 위). 병합 트리: 670/0 · `go vet` rc 0 · `gofmt -l` 빈 출력. 기록 `analysis/measurements/v4b-merged-verify.txt`.
- 구현 단계: 구현자가 변이 생존 셋(P04 · P08 · P09)에서 커밋 전에 멈춤 → Manager 처분: P08(판정 불가일의 지움 기록 — 진짜 공백)은 시험을 더해 닫고, P04 · P09(동등)는 의존을 고정하는 표 시험 셋을 더함. 생산 코드 변경 0. 재실행 CAUGHT 34 · SURVIVED 2(동등).
- 병합 트리 재실행: 구현자 변이 34/36(P04 · P09 동등) · **Manager 독립 변이 3/8 — w1 · w2 · w3 · w4 · w5 생존**(전부 시험 공백, 지금 코드는 사람 답대로 동작).
  - w1: 정정 회차인 날 삼킨 사유 매도를 안 되살려도 통과 — 「삼킨 것이 든 주문 + 다음 날 또 정정 회차」 시험 없음.
  - w2: 그날 닫힌 종목의 정정 주문에 `carried_over` 를 남겨도 통과.
  - w3 · w4: 재판정을 그날 사유 매도를 합친 뒤로 미뤄도 통과 — 「넘어온 정정 주문이 있는 종목에 그날 새 사유 매도」 시험 없음(레인 A · B).
  - w5: 지움 기록의 원래 회차를 오늘 날짜로 적어도 통과 — 시험이 두 날짜를 같게 지음.
- 사람 조건대로 시험을 더하지 않고 병합 push 를 멈춤. 닫을 길: 시험 전용 로트(행동 0줄) 하나에 행 넷 — ① 삼킨 것 + 연속 정정 회차 ② 그날 닫힌 종목 ③ 넘어온 정정 주문 + 같은 종목의 새 사유 매도(작은 수량 · 큰 수량, 레인 A · B) ④ 신호일 ≠ 지우는 날.
- 사람이 볼 것: (가) 문장 그대로 읽은 결과 — 못 나간 정정 매도는 다음 날이 또 상한 하락 회차가 아니면 지워지고 다시 나가지 않는다(D10 108 읽기 ②). (나) 리포트 새 줄의 문구(「넘어온 정정 매도(regime_reduce — 체결 못 하고 다음 거래일로 넘어감 carried_over · 그중 악화 회차가 아니라 지움 canceled_not_aggravated — 계좌 · 시장 · 날짜 · 종목)」). (다) 이 로트 전에 저장된 정정 주문은 삼킨 사유 매도까지 통째로 지워짐 — 저장된 단계 0.

## 52. T2 — 시험 전용 로트(행동 0줄): V4b 의 시험 공백 다섯(w1~w5) 닫기(D10 109) — Manager 검증(2026-12-13, 병합 `9e96e4340`)

- 사람 답(D10 109 「권장 대로 진행」): V4b 병합은 올렸고(§51), 살아남은 Manager 변이 다섯은 시험 전용 로트로 닫는다 — 조건 「행동 0줄」(D10 108 1번).
- 로트 `119372faf` → 로컬 병합 `9e96e4340`. `tools/` diff 는 새 파일 `t2_pin_test.go` 하나(+206, 시험 4), 기존 `.go` 변경 0 — 조건 충족.
- 병합 트리: 674/0(전 670 + 4) · `go vet` rc 0 · `gofmt -l` 빈 출력. 변이(병합 트리 재실행): **Manager w1~w8 8/8 CAUGHT**(w1~w5 는 §51 에서 생존했던 것) · 구현자 x01~x05 5/5 · 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변. 기록 `analysis/measurements/t2-merged-verify.txt`.
- 시험이 고정한 것: ① 삼킨 사유 매도가 든 정정 주문 + 다음 날 또 정정 회차 → 사유 매도가 원래 주문 그대로 되살아나 먼저 세어짐 · 지움 기록 0(정정이 그 종목에 닿는 · 안 닿는 두 픽스처) ② 정정 주문이 걸린 종목이 그날 손절로 닫히면 `carried_over` 0 · 주문도 지워짐(같은 날 다른 종목은 1줄) ③ 넘어온 정정 주문이 있는 종목에 회복일 새 사유 매도 → `canceled_not_aggravated` 1줄 + 새 사유 매도가 자기 수량 · 사유 · 오늘 신호일로(레인 A · B, 수량 대소 세 행) ④ 넘어감 · 지움 기록의 `signal_date` 는 원래 회차.
- 지금 코드가 기대와 달랐던 곳 0 — 결함 후보 없음. gstack 리뷰: `not-applicable`(시험 전용 · 새 파일 하나 · 생산 diff 0, 판별력은 변이 열셋으로 잼).
- 사람에게 알린 것: 레인 B 의 「정정 수량 > 보유」 행은 지금 흐름에서 생기지 않는 지어낸 모양이고 재판정 순서만 잰다. D10 109 의 답 없는 셋(ⓐⓑⓒ)은 그대로다.
- 이 검증부터 워크트리는 D(`/mnt/D/Axipient/workspace/TossOS.worktrees/`)에 있다(D10 110).

## 53. R1 1 · 2부 — rules 거울 파일 · 표류 시험 · 규칙 판 표기(D10 110 · 111) — Manager 독립 검증(2026-12-13, 병합 `4048aee93`)

- 로트 `58d0291f7`(1부 — `rules-dump` · 거울 파일 · 표류 시험 · 숫자 열 자리를 이름으로 뽑음) · `833a1bb22`(2부 — 판 표기) → 병합 `4048aee93`.
- `tools/` diff 17파일 +1997 −20. 오프라인 도달 가드 시험(`offline_reach_test.go`)과 `opendart_audit.go` 는 0줄 — D10 111 「정정」 대로 `Report` · `Verify` 는 기록에 찍힌 판만 읽고 판은 `Run` · `runCommand` 만 만든다.
- 병합 트리: 692/0(전 674 → 682 → 692) · `go vet` rc 0 · `gofmt -l` 빈 출력. 기록 `analysis/measurements/r1-merged-verify.txt`.
- 행동 0줄의 증거(구현자 측정 `r1p2-ab.txt`, Manager 는 읽기만): 2018단계에서 `signals.json` 전부 동일 · `accounts.json` 은 276단계가 `inputs_sha256` 한 값만 다름 · 그 밖 동일.
- 변이(병합 트리 재실행, 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변): 구현자 1부 93/94 · 2부 35/36, Manager 독립 7/12.

| 생존 | 바꾼 것 | 왜 살았나 |
|---|---|---|
| R10(구현자) | `checkBuyFields` 의 `leg > maxLegs` → 숫자 | 값이 같고 `maxLegs` 는 다른 자리에서 여전히 쓰여 이름 도달 시험을 통과 |
| S08(구현자) | `runCommand` 가 판 오류를 삼킴 | `Run` 이 같은 오류로 먼저 멈춤 |
| k1 · k2 · k3 | 거울의 키가 값이 같은 다른 상수를 읽음 | 거울 바이트가 같아 표류 시험이 못 봄 |
| p3 | 체결 단계는 판 모양 검사를 건너뜀 | 시험이 신호 단계로만 그 검사를 지남 |
| p5 | 리포트가 KR 단계의 판 모양만 검사 | 시험이 KR 로만 지남 |

- 처분: 사람에게 보고 → D10 112 「넷 다 더하세요, 시험 전용 커밋 하나로」. 3부(시험 전용)로 닫고 §54 에 적는다. 그때까지 3.27 은 미체크.
- gstack 리뷰: 구현자 자기 리뷰 1부 지적 13(major 2 고침) · 2부 지적 7(전부 처분) — `r1-self-review.txt` · `r1p2-self-review.txt`. 외부 리뷰는 a233 종결 전 1회(따로).
- Manager 가 자기 설계를 줄인 곳: 2부 첫 설계(리포트 · verify 가 지금 코드의 판을 만듦)가 오프라인 도달 가드를 깼다(구현자 실측 689/1, 구현자가 멈추고 보고) → 가드와 판정 파일은 두고 설계를 줄임(D10 111 「정정」).
- 사람에게 올린 것(결정 대기, 답 없으면 지금대로): 「파일에 없는 숫자」 표(`r1-unmirrored-numbers.txt` — 규칙 값으로 보이는 자리 포함) · 「뜻 확인 필요」 일곱 키(`r1-key-map.txt`) · 손으로 적은 값 37 키 · 머리 「12-09 사본과 다른 곳」 11행 밖의 글자 차이(`r1-self-review.txt` 9번) · D10 111 ⓐⓑⓒ.

## 54. R1 3부 — 시험 전용 로트(생산 0줄): 생존 변이 일곱 닫기(D10 112) — Manager 검증(2026-12-14, 병합 `27e700266`)

- 사람 답(D10 112 「넷 다 더하세요, 시험 전용 커밋 하나로」). 로트 `94c73af18` → 병합 `27e700266`. `tools/` diff 는 새 파일 `r1_pin_test.go` 하나(+838, 시험 5), 생산 `.go` · 골든 · 거울 파일 0줄 — 조건 충족.
- 병합 트리: 697/0(전 692 + 5) · `go vet` rc 0 · `gofmt -l` 빈 출력. 기록 `analysis/measurements/r1p3-merged-verify.txt`.
- 변이(병합 트리, 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · 한 번에 한 판): 닫으려던 일곱(R10 · S08 · k1~k3 · p3 · p5) **전부 CAUGHT**. 구현자 25/25. Manager 21/22(앞 판 12 + 알리지 않은 둘째 판 10).
- 시험이 고정한 것: ① 거울 잎 158개(선언을 읽는 70 · 손 값 88)마다 값 식이 참조하는 선언 이름 집합 = 손으로 적은 표(양방향 · `now.필드` 는 `rulesCurrent` 로 풀어 셈 · 잎 경로 집합 = 거울 파일) ② 1부가 뽑은 열 자리(갭 셋 · 절반 나눗수 · 사다리 간격 · 정밀식 계수 넷 · `leg >` 상한)가 그 이름을 참조 · 함수 안 자리 수 ③ 체결 · 신호 단계 입력의 판 가드 다섯이 같은 문구로 거절 / 리포트가 KR · US 어느 쪽의 틀린 판도 거절 ④ 판 생성이 실패하면 `run` 이 클라이언트를 열기 전에 멈춤(서버 요청 0 · 단계 0, 양성 대조 포함).
- **생존 하나(Manager 둘째 판 p8)**: 입력 검사가 US 체결 단계만 판 모양 검사를 건너뛰어도 통과 — ③ 의 단계 시험이 KR 로만 돈다. 리포트는 US 체결 단계의 틀린 판을 거절한다(p5 · p9 CAUGHT). 코드의 그 검사는 `checkStageInput` 끝의 무조건 한 줄이다. 시험을 더하지 않고 사람에게 보고함 — Manager 권장 「지금대로」(시장 × 단계 조합을 하나씩 더하는 길은 끝이 없음).
- 구현자가 바로잡은 기록 둘: S08 은 동등이 아니었음(삼키면 서버 요청 3회 뒤에 멈춤 — 지금 코드는 삼키지 않아 결함 아님) · `checkBuyFields` 의 `leg >` 자리는 1곳(1부 기록 「두 줄」 은 지금 코드에 없음).
- 지금 코드가 기대와 달랐던 곳 0 — 결함 후보 없음. gstack 리뷰: `not-applicable`(시험 전용 · 새 파일 하나 · 생산 diff 0, 판별력은 변이 47개로 잼 — T1 · T2 선례). 구현자 자기 리뷰 지적 8(기록으로 처분, `r1p3-self-review.txt`).
- FLM: `not-applicable`(3부가 고친 기존 Go 함수 0). 1 · 2부의 번들은 `analysis/ast-evidence/r1--*` · `r1p2--*`.
- 3.27 체크. 남은 것(사람 결정 대기, 답 없으면 지금대로): p8 · 「파일에 없는 숫자」 표 · 「뜻 확인 필요」 일곱 키 · D10 111 ⓐⓑⓒ. 정본 뒤집기(코드가 파일 값을 읽음 · 파일 없으면 기동 실패)는 별도 로트 — main 승인.

## 55. p8 — 시험 전용 로트(생산 0줄): US 단계의 판 모양 검사 고정(D10 114 ③) — Manager 검증(2026-12-14, 병합 `e59d4ab6e`)

- 사람 답(D10 114 ③ 「p8은 한 줄로 닫읍시다 … 시험을 더한 뒤 **p8 변이에 대고 다시 돌려 죽는 것까지** 확인해 오세요」). 로트 `a60a9c213` → 병합 `e59d4ab6e`. `tools/` diff 는 새 파일 `r1_pin_us_test.go` 하나(+52, 시험 1 `TestR1PinStampShapeUSStages`), 생산 코드 · 골든 · 거울 파일 0줄.
- 병합 트리(사본 · 상한 6G): 698/0(전 697 + 1) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- 변이(병합 트리, Manager 가 직접 재실행 — 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 · 사본 잔여 0): **p8 CAUGHT**(잡은 시험 `TestR1PinStampShapeUSStages`) · 이웃 p5 · p9 CAUGHT. 기록 `analysis/mutation/p8-merged-mgr-mutations.txt`. 구현자: p8 · 자기 변이 q1(US 신호 단계만 건너뜀) 둘 다 CAUGHT(`p8-mutations.txt`).
- 시험이 고정한 것: US 체결 · 신호 단계에서 틀린 판 다섯 가지(가드마다 그 가드만 어기는 값)의 거절 문구 전체 + 맞는 판의 양성 대조. 기대 문구는 손으로 적음.
- 안 돌린 것: Manager 변이 22개 가운데 p8 · p5 · p9 밖의 19개는 이번에 다시 돌리지 않음(새 시험 파일 하나가 더해졌을 뿐 생산 코드가 같음 — §54 의 결과가 그대로).
- gstack 리뷰 · FLM: `not-applicable`(시험 전용 · 새 파일의 새 함수 하나 · 고친 기존 Go 함수 0). D10 112 ⓓ 닫음.

## 56. L1 — 레인 A 논리 손절(D10 82 5번 · D10 113 · 114) — Manager 독립 검증(2026-12-14, 병합 `0636ab450` — **생존 다섯, 처분 대기 · 병합 push 보류 · 3.28 미체크**)

- 로트 `55ec67425` → 로컬 병합 `0636ab450`(p8 병합 `e59d4ab6e` 위). `tools/` diff 17파일 +1389 −22: 새 생산 파일 셋(`lanea_logic.go` · `assemble_lanea_logic.go` · `report_l1.go`), 새 시험 파일 셋(시험 17), 기존 생산 파일 여덟(+79 −20), 기존 시험 한 곳(`run_cmd_test.go` — 후보군 밖 계좌 A 보유 종목이 후보 줄 끝에 붙는 것이 의도된 변경), 골든 둘(새 절 5줄씩 더해짐 · 기존 줄 변경 0). `tools/` · change 폴더 밖 0줄. `LogicStopDecide` · `rules/` · `rules_dump.go` · `offline_reach_test.go` · `opendart_audit.go` 0줄.
- 병합 트리(사본 · 상한 6G): 715/0(698 + 17) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- Manager 가 생산 diff 를 읽고 확인한 것: (ㄱ) 판정 코드는 새로 쓰지 않음 — KR 은 `laneBLoad` 가 받은 문서로 `LogicStopDecide`, US 는 ② · ③ 을 「해당 없음」 입력으로 같은 함수(`laneALogicUSDecide`, 기록에는 `not_judged` 만). (ㄴ) 보유 판정은 `laneALogic` 한 곳 — 줄이 없거나 nil 이면 판정 불가(매도 없음). (ㄷ) 신규 검사는 `laneACheck` 맨 끝. (ㄹ) 단계 표지 `lane_a_logic_stop`(조립기가 켬) — 꺼진 단계는 L1 전 규칙으로 계산되어 옛 기록 `verify` 바이트 불변, 리포트는 「L1 전 기록 신호 단계 n개」 로 적음. (ㅁ) 조립 순서: 레인 A 논리 손절(보유 먼저) → 레인 A 점수 → 레인 B.
- FLM: `check_analysis` 의 required 는 하네스 셋뿐(§ `l1-pre-gate.txt`) — 도구 패키지는 base 에 없던 새 디렉터리라 L1 이 고친 함수는 요구 대상이 아님. 번들(`l1--*` before · after AST 16 + Branch Test Map)은 있음. 예외 하나: `laneABDisc.Assemble` 의 before 는 편집 뒤에 `git show b15897dd0:` 바이트로 만듦(구현자 보고).
- 변이(병합 트리, 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 · 사본 잔여 0 · 한 번에 한 판):
  - 구현자 43개 재실행: CAUGHT 42 · SURVIVED 1(U03 — US 는 발행결정 목록을 넘기지 않고 `LogicStopDecide` 는 그 목록을 돌 때만 `res.CB` 를 채우므로 `res.CB = nil` 은 하는 일이 없음. 동등 — Manager 가 판정 함수 원문으로 확인). 기록 `l1-merged-impl-mutations.txt`.
  - Manager 독립 12개: CAUGHT 7(g2 g5 g6 a3 a5 a9 s3) · **SURVIVED 5**. 기록 `l1-merged-mgr-mutations.txt`.

| 생존 | 바꾼 것 | 왜 살았나 | 방향 |
|---|---|---|---|
| g1 | 표지가 켜졌는데 그 종목 줄이 없으면 「사유 없음」 | 「줄 없음」 은 매도 0 만 재고 추가 매수 멈춤은 nil 줄로만 잼 | 더 삼(비정상 입력에서만) |
| g3 | 사유 있는 보유의 정리를 일봉이 있을 때만 | 정리 주문이 일봉 검사보다 앞이라는 자리를 재는 시험 없음(D 봉이 없는 보유 종목 — `daily_bar_missing`) | 팔아야 할 것을 안 팖 |
| a1 | KR 전환사채 확인 여부를 늘 「확인함」 | 레인 A 조립에 「발행결정 확인 실패」 픽스처 없음(레인 B 쪽에만) | 판정 불가가 「사유 없음」 으로 — 더 삼 |
| a2 | KR 감사의견을 못 읽으면 통과로 채움 | 레인 A 조립에 「감사의견 못 읽음」 픽스처 없음 | 위와 같음 |
| a8 | 후보군 밖 계좌 A 보유를 KR 단계에만 붙임 | 공급자 시험이 KR 로만 돎 | US 보유가 영영 판정 불가 — 팔아야 할 것을 안 팖 |

- 「안 팔아야 할 것을 파는」 방향의 생존 0: 판정 불가 · 근거 없는 사유 · 다른 종목 줄의 사유 · 틀린 종목 문서(s3) · 수량(H04)은 전부 CAUGHT.
- 지금 코드는 다섯 자리 모두 맞게 돈다(변이가 시험을 통과했을 뿐) — 결함이 아니라 시험 공백. 시험을 더하지 않고 사람에게 보고(Manager 권장: 다섯 다 시험 전용 커밋 하나로 닫음).
- 구현자가 채운 것 · 어긋남(보고 9): (가) 에 `refresh_deferred`(공시를 못 받은 후보)도 셈 · (나) 는 브리프 정의(다른 조건 전부 통과)이고 「계속」(날짜 축)은 세지 않음 — 사람 확인 대기(D10 114 (다)). 리포트 절 자리는 레인 B 논리 손절 절 앞. 필드 이름 `lane_a_logic_stop` · `logic_stop` · `logic_unjudgeable` · `lane_a_logic_stops`.
- 열어 둔 관찰(고치지 않음): `CandidateA.LogicStop` · `CandidateB.LogicStop` 값에 허용 목록이 없다(손으로 고친 `inputs.json` 의 임의 사유 글자가 정리 주문 사유로 감 — 레인 B 와 같은 상태, L1 이 새로 연 것은 아님). KR 후보 하나당 호출 +6(주식 총수 1 은 논리 손절이 안 쓰는 문서 — `laneBLoad` 재사용의 값). 레인 B 와 함께 돈 KR 순증 호출 수는 미측정.
- gstack 리뷰: 구현자 자기 리뷰 1회(`l1-self-review.txt`). 외부 리뷰는 a233 종결 전 1회(4.4).

## 57. L1t — L1 생존 변이 다섯을 시험으로 닫음 + KR 순증 호출 수(D10 115) — Manager 독립 검증(2026-12-14, 병합 `41321a91b` — **닫음**)

- 로트 `c75dfd976` → 병합 `41321a91b`. `tools/` diff = 새 `_test.go` 둘(`l1_gaps_test.go` +365 · `l1_netcalls_test.go` +160). 비시험 `.go` · 골든 · `rules/` · `testdata/` 0줄(Manager 가 `git diff --name-only` 로 확인).
- 병합 트리(사본 · 상한 6G): 722/0(715 + 7) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- Manager 변이 다섯 재실행(같은 하네스 · 병합 트리): **다섯 다 CAUGHT**, 잡은 시험이 전부 새 시험 — g1 `TestL1tHeldNoLineStopsInverseTranche` · g3 `TestL1tLogicStopSaleAcrossHalt` · a1 `TestL1tLaneAKRConvertibleBondUnconfirmed` · a2 `TestL1tLaneAKRAuditUnread` · a8 `TestL1tSupplierAppendsHeldAUS`. 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 · 사본 잔여 0. 기록 `l1t-merged-mgr-mutations.txt`. 구현자 자기 변이 5/5 CAUGHT(`l1t-mutations.txt` — Manager 는 다시 돌리지 않음).
- Manager 가 시험 원문을 읽고 확인한 것: g1 은 「줄 0」 과 「다른 종목 줄만」 두 모양 × 차수 1 · 2, 양성 대조(「사유 없음」 줄이면 차수 주문이 섬) 있음. g3 앞 문장은 D(봉 없음) 주문 → D+1(봉 없음) 체결 0 · 주문 하나 그대로 → D+2 첫 분봉 시가 전량 체결을 `AdvanceDay` 세 번으로 지남. g3 뒤 문장은 이력 없음 · 해석 실패 두 행, 오류 문구 전체를 손으로 적어 단언. 기대값을 실행 중인 코드에서 읽는 자리 없음.
- **지금 코드가 사람 기대와 달랐던 곳 0** — g3 의 「정리 주문은 서고, 체결은 첫 봉이 나온 날의 시가」 는 코드 수정 없이 성립. 사유 코드 `bar_missing_halt` · `bars_unreadable` 은 넣지 않음(생산 코드 변경 — D10 115 (나), 사람에게 다시 물음).
- **KR 순증 호출 수**(가짜 전송 계수기 · 실호출 0, `l1t-kr-net-calls.txt` — 시험 `TestL1tKRNetCallsWithLaneB` 가 14행을 글자 값으로 고정): 같은 종목이 레인 A · B 양쪽이면 **0** · 다른 종목이고 후보군 안이면 레인 B 기준선 대비 **+8**(그중 L1 논리 손절만의 몫 **+2** = 주식 총수 1 · 감사의견 1 — 나머지 6 은 L1 전에도 레인 A 점수가 받던 문서) · 후보군 밖 보유는 **+11** · 레인 B 없이 단독이면 +6(지난 보고의 수 — 공시 목록 4 가 레인 B 와 공유되지 않을 때). 안 잰 것: 실제 후보군에서 두 레인이 겹치는 비율(실 데이터 필요 — 5.2 뒤), 발행결정 행이 있는 종목의 상세 호출(+1/종목), 한도 · 메우기 날.
- 사람 조건 「그 커밋을 붙인 뒤 push」 충족 → L1 병합(`0636ab450`) · 검증 기록 · L1t 병합을 기능 브랜치에 일반 push. tasks 3.28 · 3.35 체크.
- 비례 원칙: 시험 전용 로트 — 다중 적대 리뷰 not-applicable(생산 diff 0줄), 변이로 닫음.

## 58. L1r — 레인 A 논리 손절 리포트 보강(D10 115 · 116) — Manager 독립 검증(2026-12-14, 병합 `c20adbf2a` — **닫음**)

- 로트 `9af4d7b73` → 병합 `c20adbf2a`(L1t 병합 위). `tools/` diff 4파일 +308 −4: `report_l1.go` +16 −1 · 새 `report_l1_streak.go` +80 · 새 `l1r_report_test.go` +196 · `l1_report_test.go` +16 −3(기존 시험 두 함수 `TestL1ReportUnjudgeableCounts` · `TestL1ReportZeroAndUnseen` 의 기대 문자열 — 절 전체를 글자로 고정한 시험이라 새 줄만큼 바뀜, 단언을 지우거나 느슨하게 한 곳 0 · before/after AST 있음). `lanea*.go` · `assemble_*.go` · `state.go` · `rules/` · `logicstop.go` · `offline_reach_test.go` · 골든 0줄(골든 입력 둘이 L1 전 형식이라 새 줄이 나오지 않음 — 새 줄의 글자는 시험 기대값이 고정).
- 병합 트리(사본 · 상한 6G): 726/0(722 + 4) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- Manager 가 생산 diff 전문을 읽고 확인한 것: (ㄱ) 총계 줄 · (나) 줄의 수는 그대로이고 갈래는 더하기만 함(판정 불가 + 수집 미룸 + 기록 없음 = 총계). (ㄴ) 수집 미룸 = 그 단계 기록의 결측 사유에 `refresh_deferred` 가 있는 건 하나뿐(메우기 「원문 없음」 은 판정 불가 쪽 — 사람 승인 D10 116). (ㄷ) 연속은 그 단계 입력의 거래일 목록에서 바로 앞 거래일에 같은 종목의 구간이 끝났을 때만 이음 — 신호 단계가 없는 거래일 · L1 전 단계에서 끊김(사람 승인 D10 116 「결측을 낙관적으로 잇지 않는다」). (ㄹ) 리포트 경로에 새 import 는 표준 라이브러리뿐(`cmp` · `math/big` · `slices`) — `offline_reach_test` 통과.
- 변이(병합 트리, 세 판을 차례로 · 판마다 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 · 사본 잔여 0):
  - Manager 독립 7개(`l1r_mgr_mutation` — k4 기록 없는 표지를 수집 미룸으로 · k6 종목과 무관하게 이음 · k7 이어도 길이 불변 · k9 평균 분모를 종목 수로 · k11 두 줄의 수 맞바꿈 · k15 기록 있을 때만 셈 · k18 종목 수를 구간 수로): **7/7 CAUGHT**. 기록 `l1r-merged-mgr-mutations.txt`.
  - L1r 구현자 18개 재실행: **18/18 CAUGHT**. 기록 `l1r-merged-impl-mutations.txt`. (구현자 첫 판의 생존 셋 S06 · C07 · C08 은 구현자가 시험을 더해 닫음 — `l1r-mutations.txt`.)
  - L1t 구현자 자기 변이 5개 재실행(사람 지시 D10 116): **5/5 CAUGHT**. 기록 `l1t-merged-impl-mutations.txt`.
- g3 의 두 경우를 가르는 시험(사람 조건 D10 116)은 이 병합 트리에 그대로 있음: `TestL1tLogicStopSaleAcrossHalt`(그날 봉만 없음 — 주문이 서고 첫 봉 시가 체결) · `TestL1tHeldDailyHistoryHaltsSignalPhase` 의 `history_absent` · `history_unreadable`(단계 멈춤, 서로 다른 오류 문구) — 726/0 에 포함.
- 열어 둔 관찰(고치지 않음):
  1. 「기록 없음」(신호 표지는 있는데 그 단계 논리 손절 기록에 종목 줄이 없음)은 정상 공급자 경로에서는 생기지 않는다 — 표지가 서는 조건(`laneACheck` 가격 통과 · `LogicStop == nil`)과 기록이 생기는 조건(`assembleLaneALogic` — 보유 또는 후보군 안 · 같은 가격 선판정 통과)이 같은 단계 입력에서 같은 함수로 계산되고, 공급자는 후보군 밖 비보유 종목을 후보에 넣지 않는다(Manager 가 두 함수 원문을 읽음 — 시험으로 재지는 않음). 손으로 고친 입력에서 생기면 셋째 수로 드러난다.
  2. 단계 입력의 거래일 목록에 앞 거래일이 없으면 그 단계의 막힌 날은 늘 1일 구간으로 시작한다(구현자 리뷰 Low). 실제 실행은 `FillPhase` 의 직전 거래일 검사가 목록을 요구해 닿지 않고, 거래일이 하나뿐인 시험 픽스처에서만 나온다.
  3. L1 구현자 하네스의 P03 은 이 로트가 그 줄 끝을 바꿔 앵커가 0곳이 됨(NOT_APPLIED) — 같은 손짓을 S07 이 다시 재고 CAUGHT. 옛 하네스 파일은 고치지 않음(그 로트 시점의 기록).
- gstack 리뷰: 구현자 자기 리뷰 1회(`l1r-self-review.txt` — 재리뷰 판은 돌리지 않음, 수리는 시험과 변이 최종 판으로 확인). 구현자의 `/verify` 는 저장소 전체 범위 · 상한 없음이라 돌리지 않고 패키지 단위 vet · gofmt · 시험으로 대신(구현자 보고). 외부 리뷰는 a233 종결 전 1회(4.4).
- 비례 원칙: 리포트 글만 바꾸는 로트(판정 · 원장 0줄) — 변이 원장으로 닫음, 다중 적대 리뷰는 not-applicable(High-risk 경로 · 게이트 판정 변경 아님).
- 사람 승인(D10 116 「통과하면 기능 브랜치 push 승인」)에 따라 기능 브랜치 일반 push. tasks 3.36 체크.


## 59. R1m — 거울 정리 · 식 안 숫자 뽑기 · 입력 해시가 판을 덮지 않게 · 판 2026-12-14(D10 116 · 117 · 118) — Manager 독립 검증(2026-12-14, 로컬 병합 `3fe8b680c` — **생존 셋 → R1m2-A 로 닫음(§60)**)

- 로트 `feat/a233-r1m-mirror-cleanup` 커밋 여섯(시작 `47153095b`): ⓪ `386a5b82b`(시험만) → ① `ac022224a`(뽑기) → ①′ `b12b49c76`(해시) → ② `59e493711`(거울 · 판) → ③ `01d1385d2`(경고) → `b5a16a6f5`(자기 리뷰 · 시험 하나) → 로컬 병합 `3fe8b680c`(기능 브랜치 `5d53bac14` 위, 충돌 0).
- **범위 확인**(`git show --stat` 커밋마다): ⓪ 생산 `.go` 0줄 · ① 생산 일곱 파일(`account_day.go` · `assemble_laneb.go` · `edgar.go` · `lanea.go` · `laneb.go` · `report.go` · `valuation.go`, +54 −16 — 선언과 그 이름을 쓰는 자리뿐) · ①′ `state.go`(+39 −4) · `rules_stamp.go` 주석 2줄 · ② `rules_dump.go` · 새 거울 `rules/rules-2026-12-14.json` · 시험 표 둘 · 골든 한 줄 · `docs/a233-rules-editions.md` · ③ `report_l1.go` 2줄 + 시험. 도구 폴더 · change 폴더 · `docs/a233-rules-editions.md` 밖 0줄. 옛 거울 `rules-2026-12-13.json` · `offline_reach_test.go` 0줄. `r1_pin_test.go` 는 표 `r1MirrorRefs` 안에서만 바뀜(`git diff -U0` 의 두 묶음이 둘 다 그 표 안 — 걷는 코드 0줄). 골든은 `a233-lot1b-report-golden.txt` 의 판 줄 한 줄.
- **재실행**: 병합 트리 사본(상한 6G) 최상위 PASS **741** · FAIL 0(44.8 s) · `go vet` rc 0 · `gofmt -l` 빈 출력. 741 = 726 + ⓪ 6 + ①′ 5 + ② 2 + ③ 1 + 리뷰 뒤 1.
- **코드 읽기**(생산 diff 전부):
  - ① 은 같은 값을 이름으로 바꾼 것뿐 — 식 모양 · 분기 · 순서 그대로. 새 `*big.Rat` 전역 넷은 `mul` · `floorTo` · `new(big.Rat).Mul` 의 읽는 쪽 인자로만 쓰임(`mul` 은 새 값을 만듦 — 전역이 고쳐지지 않음).
  - ①′ `stageInputsHash`: 판이 없으면 받은 바이트 그대로, 있으면 `Run` 이 쓰는 꼬리(`,"rules":<판>}` + 줄바꿈)일 때만 그 멤버를 바이트로 빼고 해시 · 그 모양이 아니면 고유 문구로 거절 · 뺀 뒤에도 `rules` 가 남으면 거절. `rules` 밖 바이트는 전부 해시에 들어감.
  - ③ 경고 줄은 `ga.norec > 0` 갈래 안, 「기록 없음」 줄 바로 아래.
  - 옛 기록 해시 시험(ⓒ)의 기대값 둘은 Manager 가 같은 글자를 `sha256` 으로 따로 계산해 일치(`7217…c839` · `84fb…96d9`).
- **거울 비교**(Manager 가 두 파일을 잎 단위로 맞댐): 옛 88 잎 → 새 187 잎. 빠진 잎 셋(`atr.reference_price` · `atr.rounding.KRW` · `atr.rounding.USD`) · 값이 바뀐 잎 셋(`판` · `version` · `laneB.logic_stop` 넷째 원소에 「자동 아님 — 사람 판단」) · 더한 잎 102(쪼갠 둘 · `price.rounding` 둘 · `laneA.logic_stop` 13 · 이름표 다섯 아래 85). 옛 키의 규칙 값이 바뀐 잎 0.
- **구현자 변이 재실행**(병합 트리, `analysis/mutation/r1m-merged-impl-mutations.txt`): 선언 값 +1 **18/18** · 해시 6/6 · 거울 10/10 · 경고 4/4 = **38/38 CAUGHT**(무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 · 사본 잔여 0). 선언 값 +1 은 행동 시험(⓪ 시험 또는 기존 시험)과 거울 표류 시험 둘 다에 잡힘. 뽑기 전 묶음(pre — 1차 생존 11 → ⓪ 시험 뒤 18/18)은 구현자 기록이고 병합 트리에는 해당 없음(다시 돌리지 않음).
- **Manager 독립 변이**(`analysis/harness/r1m_mgr_mutation/mutate.py` 13개 — 구현자 목록과 겹치지 않는 축, 기록 `analysis/mutation/r1m-merged-mgr-mutations.txt`): **CAUGHT 10 · SURVIVED 3**.
  - 잡힘: G3 중간값 ÷ 2 → ÷ 3 · G4 간이식 ÷ 2 → ÷ 3(뽑지 않은 항등 둘 다 행동 시험이 고정) · G5 역배열 2차 · 3차 이평 맞바꿈 · G6 중립 경고 분자 · 분모 맞바꿈 · G8 판 찍힌 단계의 해시를 다시 인코딩으로 계산 · G9 체결 단계의 「바로 앞 거래일」 검사 제거(`TestDayInputGuards` · `TestDayPhaseOrder` — D10 117 §6 의 「시험 한 줄」 은 기존 시험이 이미 고정, 새 시험 없음) · G10~G12 거울 키가 값 같은 · 역할 다른 선언을 읽음(`TestR1PinMirrorKeysReadNamedDeclarations`) · G13 판 도장의 판 글자를 손으로 적음(`TestRulesFileReadByTestsOnly`).
  - **생존 G1**: `weeklyBottom` 의 `w[len(w)-5 : len(w)-2]` 를 `-4` 로(앞 4주 중 한 주를 안 봄) — 잡는 시험 없음.
  - **생존 G2**: 같은 함수의 `w[len(w)-2:]` 를 `-1` 로(최근 2주 대신 1주만 봄) — 잡는 시험 없음.
  - **생존 G7**: 항목 7 「모두 위」 가 `ma[laneAItem7MA20Days]` 대신 `ma[laneAItem7MA5Days]` 를 봄 — 잡는 시험 없음(⓪ 시험은 창 길이를 고정하고 「어느 이평을 보는가」 는 고정하지 않음).
  - 셋 다 R1m 이 판정을 바꾼 자리가 아님(뽑기 전 코드에 같은 손짓을 해도 같은 공백) — 시험 공백. 시험을 더하지 않고 사람 보고 먼저(운영 규칙).
- **A/B**(Manager, `analysis/harness/r1m_mgr_ab/ab.py` — 처음 `47153095b` ↔ 끝 `3fe8b680c` 한 번에, 기록 `analysis/measurements/r1m-mgr-ab.txt`): 단계 2297 · 리포트 162 — **BAD 0**. `signals.json` 2297 전부 동일 · `inputs.json` 동일 1963 + 판 멤버 값만 328 + 순번만 섞임 6 · `accounts.json` 동일 1808(판 없는 단계 전부, 해시 포함) + `inputs_sha256` 값만 489(판 찍힌 단계 전부) · 새 해시 = 「판 멤버를 뺀 바이트의 sha256」 509/509 · 리포트 동일 142 + 판 표시만 18 + 경고 줄이 더해진 것 2. 구현자의 커밋별 세 판(`r1m-ab.txt` — 추출 2297/2297 동일, 해시 · 거울 BAD 0)과 같은 결론.
- FLM: 번들 `analysis/ast-evidence/r1m--*`(before · after 44). 도구 패키지는 base(main)에 없던 디렉터리라 gate ⑤ required 대상은 아님(§56 과 같음).
- gstack 리뷰: 구현자 자기 리뷰 1회(`r1m-self-review.txt` — 지적 7, 고침 1 · 문서 2 · 안 고침 3 · 열림 1). 외부 리뷰는 a233 종결 전 1회.
- 비례 원칙: 오프라인 종이 비교 도구 — 변이 원장 · A/B 로 닫음, 다중 적대 리뷰 not-applicable.
- **사람이 정할 것 · 알 것**(전부):
  1. 생존 셋(G1 · G2 · G7)의 처분 — 시험만 더해 닫을지.
  2. `weeklyBottom` 의 5 · 2(행 26, 구현자 리뷰 S2): 거울은 `bottom_weeks = 6` 만 적고 「앞 4주 + 최근 2주」 의 나눔은 파일에 없음. 2 는 같은 값을 이름으로 바꿀 수 있고(식 모양 불변), 5 는 `6 − 1` 이라 이름으로 쓰려면 식에 산술이 하나 생김(D10 117 조건 1 「식 구조 변경 금지」 에 걸림).
  3. 45행 밖의 식 안 숫자 다섯 자리(사람 표에 없음 — 구현자가 세어 보고): `laneAEntryKind` 의 진입 20일선(`maClose(s, 20)` · `cross(s, 20, true)` 한 값 두 자리) · `laneAChasing` 의 60일선 · `laneASignals` 의 60일선 이탈(`cross(s, 60, false)`) · 항목 점수 범위 `*it > 2` · 리포트 사후 수익률 `[]int{4, 8}`(주). 거울에는 키 이름(`require_above_ma20` · `ma60_exit`)에만 있고 값으로는 없음.
  4. 12-13 판 코드가 쓴 「판 찍힌 단계」 는 새 `verify` 에서 `inputs_sha256` 불일치로 멈추고 문구가 「입력이 바뀜」 으로 읽힘(실제로는 해시 정의가 바뀜). 저장소 픽스처에는 0개. 사람 기계의 상태 폴더는 읽지 않음 — 12-13 뒤 기능 브랜치 코드로 `run` 을 돌린 적이 있는지 사람 확인 필요.
  5. 판 도장만 고치거나, 판 멤버를 통째로 지우거나, 판 없는 옛 단계에 판을 붙여도 `verify` 를 지남(D10 118 A 의 결과 — 앞의 것은 시험 ⓔ 로 적음, 뒤 둘은 문서에만). 막으려면 단계 사슬 단위의 판 검사가 따로 필요.
  6. 「중간값」 은 통계의 중앙값이 아니라 최근 `sideways_weeks` 주 주봉 종가의 (최고 + 최저) / 2(거울 식 글자가 그렇게 적음).
- **처분**(D10 119, 2026-12-14 — 사람 답 「네」): 병합 `3fe8b680c` · 이 기록을 기능 브랜치에 일반 push(생존 셋이 열린 채 — 사람 승인, 원격 `85e60a475`).
- **처분 정정**(D10 120, 2026-12-14 — 회신 문서, push 뒤 도착): 로트를 둘로 — **A**(tasks 3.38, 시험 전용 · 생산 0줄: 생존 셋 + 「해시는 판을 읽지 않는다」 + 문서 한 줄 → Manager 가 G1 · G2 · G7 을 다시 돌려 셋 다 죽은 뒤 push) → **B**(tasks 3.39: 다섯 자리 + `bottom.recent_weeks: 2`, A 뒤에 엶 · 생존 0 확인 뒤 push). 주봉 바닥의 5 는 뽑지 않고 거울에도 넣지 않음(관계로 고정). 4번 = 사람 쪽 `run` 기록 없음 · 남아 있으면 재실행 대상. 5번 = 그대로, 별도 로트 없음. 문서가 정한 순서(A 먼저 → push)와 달리 R1m 병합 · 기록은 이미 올라가 있음(되돌리지 않음 — force 금지). 3.37 체크는 A 가 닫힌 뒤.

## 60. R1m2-A — 시험 전용 로트(생산 0줄): R1m 생존 셋을 시험으로 닫음(D10 120) — Manager 독립 검증(2026-12-14, 병합 `315b5076c` — **닫음**)

- 로트 `feat/a233-r1m2-gaps` 커밋 둘(시작 `85e60a475`): `328753d3e`(새 시험 `r1m2a_pins_test.go` 170줄 · 하네스 · 변이 기록) → `76b2a69a9`(`docs/a233-rules-editions.md` 한 줄 — 사람 문장 그대로) → 로컬 병합 `315b5076c`. 바뀐 파일 넷, 생산 `.go` · 기존 시험 · 거울 · 골든 0줄.
- **재실행**(병합 트리 사본 · 상한 6G): 최상위 PASS **745** · FAIL 0(45.2 s) · `go vet` rc 0 · `gofmt -l` 빈 출력. 745 = 741 + 새 시험 넷.
- **새 시험이 드는 사실**(Manager 가 시험 파일 전문을 읽음 — 기대값은 손 셈, 머리 주석에 셈):
  - `TestR1m2aWeeklyBottomPriorIsSixWeeksMinusRecentTwo`: 앞 창 = 「6주 − 최근 2주」(뒤에서 여섯째 ~ 셋째). 네 주 각각이 최저일 때 그 주가 기준이 됨(최근 위 → 참 · 아래 → 거짓), 6주 창 밖의 최저는 기준 밖.
  - `TestR1m2aWeeklyBottomWindowEdges`: 앞 창의 끝(뒤에서 셋째는 듦 · 둘째는 안 듦)과 최근 창의 시작(뒤에서 둘째만 아래 → 거짓 · 마지막만 아래 → 거짓 · 기준과 같으면 안 깸)을 나눈 단언.
  - `TestR1m2aItem7AllUpReadsMA20`: 여섯 이평이 서로 다른 값인 픽스처 — 20일선 위 · 5일선 아래 → 2점, 5일선 위 · 20일선 아래 → 1점.
  - `TestR1m2aItem7AllUpWeekAndMonthEach`: 20주선만 · 10개월선만 어긋나면 각각 1점(바탕 2점) — 기존 시험에 없던 공백(구현자 1차 변이에서 발견).
- **「해시는 판을 읽지 않는다」**: 새로 쓰지 않음 — `r1m_hash_test.go` `TestR1mInputsHashIgnoresStamp` 가 같은 입력에 판 없음 · 판 A · 판 B 를 실어도 `accounts.json` 이 `inputs_sha256` 포함 바이트 동일임을 이미 단언(R1m 해시 변이 6/6 이 그 시험들에 잡힘, §59).
- **변이 — 전부 Manager 가 병합 트리에서 직접 돌림**(`analysis/mutation/r1m2a-merged-mutations.txt`, 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 · 사본 잔여 0):
  - R1m Manager 변이 재실행: **G1 · G2 · G7 셋 다 CAUGHT**(G1 `…PriorIsSixWeeksMinusRecentTwo/뒤에서 다섯째(루프 첫 주)…` · G2 같은 시험과 `…WindowEdges` · G7 `TestR1m2aItem7AllUpReadsMA20`).
  - 구현자 변이 14: CAUGHT 12 · SURVIVED 2(A2 · A6).
  - Manager 독립 변이 6(`analysis/harness/r1m2a_mgr_mutation/mutate.py` — 앞 창이 최고를 집음 · 최근 창을 맨 앞 주와 견줌 · 길이 가드 · 두 경계를 같이 옮김 5 + 1 · 3 + 3 · 「모두 위」 일 조건이 20주선): **6/6 CAUGHT**.
  - **A2 · A6 은 동등 변이**(Manager 가 `weeklyBottom` 을 읽고 따로 확인): A2(앞 창 시작 −5 → −6)가 더 보는 주는 `prior` 가 이미 기준으로 잡은 주라 자기 자신보다 낮을 수 없고, A6(최근 창 시작 −2 → −3)가 더 보는 주는 앞 창 안의 주라 앞 창 최저보다 낮을 수 없음 — 결과가 달라지는 입력이 없음. 시험 공백이 아님.
- 주봉 바닥의 `5` 는 뽑지 않음(D10 120) — 위 시험이 관계로 고정(G1 · A1 · A7 · A8 · H4 · H5 가 그 자리를 건드리는 변이).
- gstack 리뷰: 생략 — 시험 전용 · 생산 0줄(not-applicable). 비례 원칙: 변이로 닫음.
- 이것으로 §59 의 생존 셋은 닫힘 → tasks 3.37 · 3.38 체크. 다음은 로트 B(3.39).

## 61. R1m2-B · B2 — 45행 밖 식 안 숫자 여섯 값을 선언 · 거울 키 일곱으로(B), 아래쪽 경계를 시험으로(B2, 생산 0줄)(D10 120 · 121) — Manager 독립 검증(2026-12-14 ~ 15, 병합 `1f4be176f` · `69b124283` — **닫음**)

- **로트 B** `feat/a233-r1m2b-extract`(시작 `edd343743`): `876b42de5`(시험만) → `0328aff09`(추출 — `lanea.go` · `laneb.go` · `report.go`) → `7c9ab0dde`(거울 — `rules_dump.go` · `rules/rules-2026-12-14.json` · 골든 판 줄 1) → `b22e8661b`(자기 리뷰 기록) → 로컬 병합 `1f4be176f`. 29파일, 범위 밖 0.
  - 뽑은 값 여섯 · 거울 키 일곱(키 ↔ 선언 1:1): `laneAEntryMADays` 20(한 값 두 자리 — `rule.laneA.entry.ma_days`) · `laneAChaseMADays` 60(`rule.laneA.chase.ma_days`) · `laneAMA60ExitMADays` 60(`rule.laneA.ma60_exit.ma_days`) · `laneAItemPointsMax` 2(`rule.laneA.item_points_max`) · `laneBReentryBottomRecentWeeks` 2(`rule.laneB.reentry.bottom.recent_weeks` — 사람 원문 글자대로 객체 `bottom` 안, D10 121 로 확인) · `reportSignalReturnsFirstWeeks` 4 · `reportSignalReturnsSecondWeeks` 8(`report.signal_returns.first_weeks` · `second_weeks`). 주봉 바닥의 5 는 숫자 그대로. `bottom.recent_weeks` 밖의 키 이름 여섯은 구현자가 지음.
  - **재실행**(병합 트리 사본 · 6G): 최상위 PASS **750** · FAIL 0 · `go vet` rc 0 · `gofmt -l` 빈 출력. 생산 diff 는 Manager 가 읽음 — 값 · 식 모양 불변.
  - **거울**: 잎 187 → 194, 더해진 키 일곱뿐 · 없어진 키 0 · 값 바뀐 키 0 · 옛 키 순서 유지. 판 글자 `2026-12-14` 그대로, sha256 앞 12자 `6c3d3768ea19` → `cc5e15be82ce`(판 글자 하나에 sha 둘 — 사람 결정 D10 120 · 121). 골든은 판 표시 한 줄.
  - **A/B**(`r1m_mgr_ab/ab.py` — 로트 시작 ↔ 병합 트리): 2321 단계 신호 전부 동일 · 원장 전부 동일(`accounts_sha_only` 0) · inputs 1988 동일 + 327 `rules` 값만 + 6 맵 순서만 · 리포트 147 동일 + 18 판 표시만 · 경고 줄 추가 0 · BAD 0.
  - **변이**(`analysis/mutation/r1m2b-merged-mutations.txt` — 전부 Manager 가 병합 트리에서): 기준 「값 +1 이 자리마다 죽음」 충족(자리별 +1 일곱 · 구현자 post 7/7 · mirror 6/6 · 뽑기 전 10/11 — P6b 동등). 창 경계 W 8 중 6 CAUGHT · W2 · W6 동등(review §60 의 A2 · A6). 거울 K 3/3. 앞 로트 묶음(R1m 38 · R1m Manager 11 · R1m2-A 8 + 4) 전부 CAUGHT. 옛 하네스의 창 경계 앵커 10개는 이 로트가 그 줄을 바꿔 0곳에 맞음 — 옛 하네스는 고치지 않고 같은 손짓을 W1 ~ W8 로 옮겨 잼.
  - **기준 밖에서 더 잰 아래 방향(자리에서 −1) 생존 여섯**: S1b · S2b(진입 20일선 눌림 · 회복 돌파 20 → 19) · S3b(추격 60 → 59) · S4b(이탈 60 → 59) · S6b · S6d(사후 수익률 4 → 3주 · 8 → 7주). 동등 변이가 아니라 픽스처가 한쪽만 고정(창 바로 밖 봉에만 튀는 값 · 평평한 종가). 시험을 더하지 않고 push 전에 보고 → 사람 결정 D10 121(B2 로 닫고 함께 push).
  - 같은 측정을 R1m 선언 18개에 함(13절): 선언 값을 내리면 거울 시험 셋은 늘 죽고, 그 셋 밖의 행동 시험이 죽인 것은 7, 없는 것 11(항목 7 이평 여섯 · 목표 이탈 20일선 · 역배열 2차 · 3차 · 상승여력 내림 단위 · 중립 경고 분모) → 로트 C(tasks 3.41).
- **로트 B2** `feat/a233-r1m2b2-boundary`(시작 `b22e8661b`): `2a941c94a` 하나 — 새 시험 `r1m2b2_boundary_test.go` 207줄 · 하네스 · 변이 기록. 생산 `.go` · 기존 시험 · 거울 · 골든 0줄(`git diff 1f4be176f..69b124283 -- tools/` = 그 한 파일) → 로컬 병합 `69b124283`.
  - **재실행**: 최상위 PASS **752** · FAIL 0(48.8 s) · `go vet` rc 0 · `gofmt -l` 빈 출력.
  - **새 시험이 드는 사실**(Manager 가 전문을 읽음 — 기대값은 손 셈, 줄 주석에 셈): 헬퍼 `boundaryFixture` + 표 `boundaryRows`(줄 = 자리 하나: 봉 수 · 창 N · 창 끝 · 나머지/안쪽 끝/바깥쪽 첫 봉 값 · 판정 함수 · 기대 둘). `TestR1m2b2WindowBoundary` 가 줄마다 ⓐ 창 N 의 판정 ⓑ 안쪽 끝 봉만 나머지 값으로 바꾸면 판정이 뒤집힘을 단언. 네 줄: `entry_ma20_pullback`(거래량이 없어 돌파 갈래 불가) · `entry_ma20_recovery`(저가 = 종가라 눌림 갈래 불가 — 두 진입 줄이 서로의 자리에 기대지 않음) · `chase_ma60` · `ma60_exit_break`. `TestR1m2b2SignalReturnsMonotonic` 은 종가가 날마다 1씩 오르는 단계 픽스처로 4주 칸 29.00%(3주 22 · 5주 36) · 8주 칸 57.00%(7주 50 · 9주 64)를 서브시험 둘로.
  - **브리프와 다른 곳**(읽고 받아들임): 헬퍼에 「창 끝」 `end` 칸 — `cross` 의 두 자리(돌파 · 이탈)는 전일 창이 판정을 가름. 사후 수익률 둘은 봉 창이 아니라 달력 주 · 단계 디렉터리 픽스처라 표 밖 같은 파일에(브리프가 허용한 갈래).
  - **변이**(`analysis/mutation/r1m2b2-merged-mutations.txt`): Manager 자리별 ±1 **14/14 CAUGHT** — 아래 방향 여섯은 새 파일의 그 자리 줄만이 죽임(S1b → pullback 줄 · S2b → recovery 줄 · S3b → chase 줄 · S4b → exit 줄 · S6b → /4w · S6d → /8w). 구현자 12/12 · need/deny 어긋남 0. 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변.
- **남긴 것 · 안 한 것**: 로트 C(tasks 3.41 — R1m 11개 · R1 1부 열 자리의 아래 방향 · `recent_weeks` 입력 검증 · 리포트 「4·8주」 문구 · 산술 관계 시험)는 push 뒤. R1 1부 열 자리의 아래 방향은 아직 재지 않음. 값이 같은 두 선언을 자리끼리 바꿔 읽는 변이는 재지 않음(지금은 행동 동등 — `TestR1PinExtractedSitesReferenceNames` 는 R1 1부 열 자리만 덮음). 뽑지 않은 `return 2` 네 곳은 사람 답 대기(D10 121 (라)). 외부 리뷰 · `make gate` · 전체 시험은 main 승인 전 한 번에(D10 121). 자기 리뷰: 로트 B 는 구현자 gstack 1회(CRITICAL 0), B2 는 시험 전용이라 생략(not-applicable). 사용자 기계의 상태 폴더는 읽지 않음.

## 62. 로트 C · C2 — 아래 방향 경계 열두 자리 · `return 2` 네 곳 · 입력 검증 · 리포트 문구 · 관계 시험(C), 레그 표 세 레그 · 주봉 바닥 「창 − 1」 식 하나(C2)(D10 121 · 122 · 123) — Manager 독립 검증(2026-12-15, 병합 `c3c659096` · `235168323` — **닫음**)

- **로트 C** `feat/a233-r1c-bounds`(시작 `1a775055b`, 끝 `086ef3813`) → 로컬 병합 `c3c659096`. 생산 diff(Manager 가 읽음): `cli.go` +5(명령 시작의 규칙 값 검사) · `lanea.go` 6 · `score.go` 12(`return 2` 네 곳 → `laneAItemPointsMax`, 가운데 칸 `return 1` 은 그대로 + 주석) · `report.go` 11(사후 수익 머리 문구를 두 report 상수로 만듦) · 새 `rules_check.go` 26. 그 밖은 시험 · change 폴더 analysis 뿐, 거울 · 골든 0줄.
  - **재실행**(병합 트리 사본 · 6G): 최상위 PASS **765** · FAIL 0(49.6 s) · `go vet` rc 0 · `gofmt -l` 빈 출력.
  - **Manager 변이 첫 판**(`analysis/mutation/r1c-merged-mgr-first.txt`, 34개): **CAUGHT 33 · SURVIVED 1**. 열두 자리 아래 방향 중 열하나(N1 ~ N8)는 새 시험이 그 자리 줄로 죽임, `return` 네 자리 +1(X1 ~ X4) 4/4, 입력 검증 경계(K1 ~ K5) 5/5, 관계 시험(R1 ~ R3) 3/3 — 각 관계 시험 이름이 죽인 목록에 있음, 리포트 문구(U1 · U2) 2/2, 앞 로트의 반대 방향(E01 ~ E10) 10/10. **생존 N9**: `laneb.go` `legDue` 자리 `p.Legs < maxLegs-1` — 잡은 시험 0. 까닭: `maxLegs` 가 두 자리(매수 필드 검사 · 다음 레그 판정)에서 읽히는데 `TestR1cMaxLegsThree` 는 앞 자리만 재고, `TestLaneBLegs` 표에는 「레그 2 → 3차」 줄이 없었음(선언이 두 자리에서 읽히면 자리마다 따로 재야 함). 시험을 더하지 않고 push 전에 보고 → 사람 결정 D10 123(C2 로 닫고 함께 push, `weeklyBottom` 의 5 도 C2 에서).
- **로트 C2** 같은 브랜치(시작 `086ef3813`, 끝 `fdd36f291`): `86498c051`(⓪ 시험만 — 레그 표 한 줄 + 3차 예산 시험) → `19608d52f`(① 생산 — `laneb.go` 23 · `rules_check.go` 10 · `cli.go` 2) → `ddfcbe478`(자기 리뷰 지적 3 수리, 시험만) → `fdd36f291`(기록) → 로컬 병합 `235168323`. 로트 C + C2 전체(`1a775055b..235168323`)에서 바뀐 파일은 도구 폴더와 change 폴더뿐.
  - **생산이 바뀐 것**(Manager 가 읽음): `weeklyBottom(s)` 는 서명 · 호출자 그대로, 안쪽 `weeklyBottomOf(s, window, recent)` 를 지금 상수 둘로 부름. 리터럴 `5` 는 없어지고 「창 − 1」 은 `bottomWeeksAfterOldest(window)` 하나 — 앞 창 시작(`w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent]`)과 입력 검증 위 경계(`if most := bottomWeeksAfterOldest(window); recent < 2 || recent > most`)가 같이 읽음. 오류 문구도 그 식의 값(`most`)을 씀.
  - **재실행**: 최상위 PASS **771** · FAIL 0(60.9 s) · `go vet` rc 0 · `gofmt -l` 빈 출력.
  - **Manager 변이**(`analysis/mutation/r1c-merged-mutations.txt`, 13개 — C2 가 건드린 자리 + 첫 판 생존): **13/13 CAUGHT · 생존 0**. N9 는 `TestLaneBLegs`(새 줄 「leg 3 after two」) · `TestR1c2LegThreeBudget` 이 죽임. 창 식이 숫자 5 를 냄(Z1) → 창 7 · 8 줄들, 인자 대신 상수를 읽는 넷(Z2 ~ Z5) → `TestR1c2BottomRecentIsWindowMinusOne` 의 그 줄 · `TestR1c2BottomAcceptedNeverPanics`, 지금 값에서 행동이 같은 어긋남 둘(Z6 검사가 창을 따로 적음 · Z8 최근 주를 숫자 2 로 넘김) → AST 핀 `TestR1c2BottomWindowWiring` 만이 죽임. 입력 검증 K1 ~ K3 은 앵커를 C2 뒤 모양으로 옮겨 다시 CAUGHT. 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝.
  - **A/B**(`analysis/measurements/r1c-merged-ab.txt` — 로트 C 시작 `1a775055b` ↔ 병합 `235168323`, `old-tests`): 단계 2581 신호 전부 동일 · 원장 전부 동일(`accounts_sha_only` 0) · inputs 2575 동일 + 6 맵 순서만(`inputs_rules_only` 0) · 리포트 165 동일 + 2 맵 순서만(`reports_stamp_only` 0) · 경고 줄 추가 0 · **BAD 0**. 판 옛 · 새 모두 `2026-12-14` · `cc5e15be82ce`(거울 · 골든 0줄).
- **원문과 다르게 된 곳 둘**(D10 123 (사) · (아) — 읽고 받아들임, 사람에게 보고): ① 「레그 0 → 1차」 는 표의 줄이 아님 — 레그 기록 0 인 레인 B 보유는 원장 검증이 거절하고(Manager 가 `account.go` 의 그 가드를 읽음), 1차는 새 진입 길에서 나가며 기존 시험이 고정(구현자 변이 L5 · L6 CAUGHT — 구현자 기록, Manager 는 다시 돌리지 않음). ② 옛 동등 변이 둘이 새 AST 핀에 CAUGHT 로 바뀜(행동은 여전히 동등).
- **구현자 기록**(병합됨 — Manager 가 다시 돌리지 않은 것): C 묶음 down 12 · post 5 · check 7 · text 5 · pre 4, C2 묶음 legs 6 · bottom 13 · review 2 · moved 26 전부 CAUGHT, need/deny 어긋남 0(첫 판 어긋남 7 은 하네스 기대값만 고침), A/B BAD 0, 자기 리뷰 1회 CRITICAL 0(지적 3 은 `ddfcbe478` 로 수리). FLM: 도구 폴더가 change base 에 없는 새 디렉터리라 보조 증거(`ast-evidence/r1c--*` · `r1c2--*`).
- **남긴 것 · 안 한 것**: 구현자 묶음 전체 · 앞 로트 묶음 재실행(옛 하네스의 `weeklyBottom` 앵커와 `r1c_mutation` 의 C2 는 이제 0곳에 맞음 — NOT_APPLIED 가 정상, `r1c2_mutation` 의 `moved` 가 대신함) · `pre` 묶음(뽑기 전 커밋) · 값이 같은 두 선언을 자리끼리 바꿔 읽는 변이 · 외부 리뷰(Codex) · `make gate` · 전체 시험은 **main 승인 전 한 번에**(D10 121 · 123). `r1m_pins_test.go` 의 주석 한 줄이 낡음(허용 목록 밖이라 안 고침 — 주석뿐, 판정 무관). 변이 원장 · 다중 적대 리뷰: not-applicable(오프라인 종이 비교 도구 — High-risk 경로 아님, 로트는 변이로 닫고 외부 리뷰는 종결 전 1회). 사용자 기계의 상태 폴더는 읽지 않음.

## 63. 외부 리뷰 1회(Codex, tasks 4.4) — 지적 4, Manager 가 코드와 대조해 넷 다 사실로 확인(2026-12-15, 대상 `fdbd1f2e4` — **처분: 사람 결정 D10 124 · 125 → 로트 D, §65**)

- **실행**: `codex-cli 0.165.0` · `codex exec --sandbox read-only`, 깨끗한 별도 워크트리(detached `fdbd1f2e4`), 2분 38초. 원문 `analysis/measurements/xreview-codex.txt`. 리뷰는 읽기 전용이라 재현을 실행하지 않았고, **53 파일 전수 정독이 아님**(공시 수집 · 캐시 · 감사의견 문장 판별 · 가치평가 · 후보군 · 리포트 · 규칙 적재는 미검토라고 리뷰어가 밝힘).
- **지적과 Manager 확인**(확인 = 그 줄을 직접 읽음, 실행 재현은 하지 않음)
  1. (높음) `session.go` `regular` — 분봉 값은 양수 · 10진 형식만 검사하고 **저가 ≤ 시가 · 종가 ≤ 고가 관계는 검사하지 않음.** 고가 < 저가 같은 모순된 봉이 정상 봉으로 `account.go` `stopAt` 까지 가서 `bar.low ≤ 손절선` 이면 전량 손절 체결. **확인함** — `regular` 의 검사는 `parsePrice` 네 번과 거래량뿐, `stopAt` 은 `bar.low` 와 `bar.open` 만 읽음. 방향: 깨진 자료로 「팔지 말아야 할 것을 파는」 쪽. 전제: 공급원이 모순된 봉을 줄 때만(실제로 주는지는 재지 않음 — 저장소 픽스처는 지어낸 값).
  2. (중간) `lanea.go` `laneAEntryKind` — 눌림 조건을 회복 돌파보다 먼저 보고 반환하므로, 같은 날 둘 다 맞으면 `pullback` 으로 분류되고 손절 뒤 재진입(`sig.Entry != EntryRecovery` 면 `reentry_wait`)이 거절됨. **확인함.** 방향: 사야 할 것을 안 삼(보수 쪽). proposal 「손절 뒤 재진입은 2거래일 뒤 20일선 회복 시」 와 어긋나는지는 **규칙 해석**이라 사람 결정.
  3. (중간) `minute.go` `KRIndexGap` — 개장 시각이 진입 시각(절대 시각) 이후인 날(지연 개장)은 반복이 한 번도 안 돌아 `StatusOK` 에 빈 시가 · 현재가를 돌려줌 → `account_day.go` `entryWithGap` 의 `gapChange` 가 숫자 해석 오류 → 그날 체결 단계 전체가 오류로 끝남. **확인함**(`for min := s.open + 1; min <= s.entry` · 반복 뒤 무조건 `StatusOK`). 방향: 잘못된 매매가 아니라 그날 실행 실패(대기 중인 레인 A 매수가 있을 때). KR 은 수능일 · 연초 첫 거래일에 실제로 개장이 늦음.
  4. (중간) `account.go` `CheckRecords` — 포지션은 중복을 거절하지만 **주문 목록은 중복을 안 봄.** 같은 종목의 신규 매수 주문 두 줄이 든 원장을 받아들이고, `placeBuy` 는 이미 보유한 종목의 신규 주문을 막지 않음. **구조 확인함**(주문 반복에 중복 검사 없음 · `placeBuy` 의 보유 검사는 `o.New && !held` 갈래뿐) — 두 번째 체결 수량은 실행해 보지 않음. 전제: 손상되거나 손으로 고친 상태 파일(정상 신호 생성이 중복을 만든다는 지적은 아님).
- **Manager 의견**(결정 아님): 3 · 4 는 규칙을 바꾸지 않는 결함 수리(오류 → 「판정 불가」, 손상 상태 거절)라 한 로트로 닫을 만함. 1 은 가드를 넣기 전에 **그 가드가 거부할 정상 봉이 있는지**(실제 분봉에 시가 · 종가가 고저 밖인 봉이 오는가)를 먼저 재야 함 — 안 재고 넣으면 정상 봉이 `minute_invalid` 로 빠져 손절 판정이 비는 반대쪽 구멍이 됨. 2 는 규칙 해석 — 사람 결정.

## 64. 외부 리뷰 둘째 라운드(Codex — 첫 라운드가 안 읽은 영역만, D10 124 「다음 리뷰」) — 지적 5(2026-12-15, 대상 `fdbd1f2e4` — **처분: 사람 결정 D10 125 ~ 130 → 로트 D, §65**)

**「지적 0건」 은 「결함 0건」 이 아니다.** 리뷰는 읽기 전용이라 재현을 실행하지 않았고, 범위를 잘라 준 파일만 끝까지 읽었다. 리포트 · 규칙 적재 · 상태 · 실행 명령 영역(셋째 묶음)은 아직 아무도 끝까지 읽지 않았다 — 로트 D 뒤 최종 트리에서 돌린다.

- **실행**: 영역 셋(a1 공시 · 재무 공급원 해석 7 파일 / a2 수집 · 캐시 · 공식 시세 어댑터 · 비밀 가림 11 파일 / b 가치평가 · 필터 · 후보군 · 조립 · 채점 9 파일)을 차례로, 각 2분 안팎. 세 리뷰 모두 「지정 파일 중 다 못 읽은 것 없음」 이라고 적음(검증할 방법은 없음). 원문 `analysis/measurements/xreview2-codex.txt`.
- **지적과 Manager 확인**(확인 = 그 줄을 직접 읽음, 실행 재현 없음)
  1. (높음 · 보안, a2) `run_cmd.go` `openRecordedOfficial` — 공식 API 용 `http.Client` 에 리다이렉트 차단이 없고, `source_record.go` 의 허용 목록은 메서드와 경로만 봄(호스트를 안 봄). 토큰 발급 POST 가 307/308 로 다른 호스트의 같은 경로로 넘겨지면 본문(키 · 비밀키)이 그 호스트로 다시 나감. **확인함** — 같은 도구의 공시 클라이언트(`disclosure_http.go`)는 같은 까닭으로 이미 리다이렉트를 막고 있음(「고정 호스트 밖으로 키가 나가지 않게」), 공식 쪽만 빠짐. 전제: 공식 서버가 그런 응답을 줄 때만(준다는 관측은 없음). 방향: 실계좌 주문에 쓰이는 것과 같은 종류의 키가 나감 — 가능성 낮음 · 피해 큼.
  2. (중간, a2) `official.go` — 호출 상한은 논리 호출 앞에서만 보고, 공유 클라이언트(`internal/official/client.go` `send`)는 401 에 토큰을 갱신해 최대 두 번 다시 보냄. 상한 1 에 GET 2 ~ 3회 · 성공으로 복구된 401 은 인증 걸쇠를 안 검. **확인함 — 단 이미 코드 주석에 적힌 한계**(`capped` 주석 「상한 초과는 많아야 2 시도」). 고치려면 엔진과 같이 쓰는 인증 경로를 바꿔야 함(High-risk · a233 범위 밖).
  3. (중간, a1) `opendart.go` `parseDartListPage` · `dartCBCollect` — 쪽 사이 총계가 같은지만 보고 **총건수와 실제 받은 행 수는 대조하지 않음.** `total_count 1 · list []` 같은 응답이 「전환사채 발행결정 없음」 으로 통과 → 논리 손절이 「판정 불가」 대신 「사유 없음」. **확인함.** 방향: 모르는 것을 깨끗한 것으로 봄(매수 허용 · 손절 사유 누락).
  4. (중간, b) `assemble_laneb.go` `laneBLoad` — 단계 날짜 뒤 접수된 상세를 버린 뒤 남은 상세가 **0건일 때만** `cvbd_unmatched`. 발행결정 둘 중 하나의 상세만 남아도 `cbOK=true`. **확인함**(`if listed && (noData || len(sl.cb) == 0)`). 방향: 3 과 같음.
  5. (중간, b) `score.go` — 부채총계가 음수여도 거절하지 않아 음수 부채비율이 「100% 이하」 로 2점. **확인함**(`scoreLeverage` 는 nil 과 두 문턱만 봄). 전제: 공급원이 음수 부채총계를 줄 때만. 방향: 깨진 재무로 매수 점수 통과.
- **Manager 의견**(결정 아님): 1 은 규칙을 안 바꾸는 한 줄짜리 보안 수리 — 로트 D 에 넣음(승인 대상 아님, 보고함). 같은 약점이 엔진의 공식 클라이언트에도 있는지는 a233 밖이라 재지 않음 — 별도 change 후보로 사람에게 알림. 3 · 4 · 5 는 깨진 입력에서 판정이 「깨끗함」 → 「판정 불가」 로 바뀌는 가드라 사람 결정(가드가 거부할 정상 입력을 먼저 열거할 것 — 3 은 실측 표본에 총건수 칸이 있음, 4 는 「목록의 발행결정 수 ↔ 쓸 수 있는 상세 수」 를 어떻게 셀지 정해야 함). 2 는 알려진 한계로 둘지 사람 결정.

## 65. 로트 D — 외부 리뷰 두 라운드의 지적 수리와 그 뒤 생존 닫기(D10 124 ~ 130) — Manager 독립 검증(2026-12-15 ~ 16, 로트 끝 `8b67e5c93` — **변이로 닫음 · 판 올림과 전체 시험은 남음**)

**「지적 0건」 은 「결함 0건」 이 아니다.** 아래는 변이와 A/B 로 잰 범위만 말한다. 리포트 · 규칙 적재 · 상태 · 실행 명령은 외부 리뷰가 아직 끝까지 읽지 않았다(셋째 묶음 — 이 로트 뒤 최종 트리에서).

- **갈래와 커밋**(전부 일반 push, force · amend · rebase 없음)

  | 갈래 | 끝 커밋 | 한 일 | 생산 코드 |
  |---|---|---|---|
  | r1d · r1d2 | `a21bcdb9e` | §63 의 1 ~ 4 · §64 의 1(지연 개장 · 주문 중복 · 눌림/회복 겹침 · 뒤집힌 봉 · 리다이렉트 거부) | 바뀜 |
  | r1d3 · r1d4 | `6516765dc` | 생존 X2 · X5 · B1 · B7 · B11 · P1 · P2 · Q8 · Q15 · 선언 맞바꿈 16곳 핀 | 0줄 |
  | r1e · r1e2 · r1e3 | `4a94e25c3` | §64 의 3 · 4 · 5(목록 총건수 ↔ 행 수 · 상세 전건 · 음수 부채총계) | 바뀜 |
  | r1e4 | `cf6d898bf` | 생존 K3 · K4 · K1 의 panic 줄 | 0줄 |
  | 합침 | `1692ab3bf` | r1e 끝에 r1d3 끝을 `--no-ff`(충돌 0) | — |
  | r1e5 | `fd7ee24bf` | 확인 단위 규칙(D10 128 · 129) · 보류 행 상세 대조 · 셈 줄 | 바뀜 |
  | r1e6 | `8b67e5c93` | r1e5 생존 여섯 닫기 · 셈 줄에 레인 A · 종목 수(D10 130) | 리포트 · 기록 칸만 |

- **중간 검증에서 나온 생존과 처분**(Manager 가 「시험을 더하지 않고 먼저 보고」 한 것 — 전부 사람 답 뒤 시험으로 닫음)

  | 잰 자리 | 생존 | 닫은 시험 |
  |---|---|---|
  | r1d `a21bcdb9e` Manager 독립 11 | P1 · P2 · Q8 · Q15 | `TestR1d4OpenRecordedRefusesUnusableBase` · `TestR1d4MinuteInvalidDroppedParse` · `TestR1d4ZeroVolumeInvertedBarIsDefect` |
  | 선언 맞바꿈 42(`fdbd1f2e4`) | 16곳 | `TestR1d4PinSwapSitesReferenceNames`(자리 수 + 자리별 이름 — 존재 핀 아님) |
  | r1e `4a94e25c3` Manager 독립 9 | K3 · K4(K1 은 단언 뒤 panic) | `TestR1e4CBWindowMergeAppends` · `TestR1e4CBBracketHeadNotOriginal` · 581행 `Fatalf` |
  | r1e5 `fd7ee24bf` Manager 독립 11 | R1 · R2 · R3 · R5 · R10 | `TestR1e6HeldRowsEach` · `TestR1e6HeldRowsAcrossWindows` · `TestR1e6TwoCorrectionsCoverTwoOriginals` · `TestR1e6ReportCountsPerLane` |
  | r1e5 구현자 44 | C5(결과가 같음) | `TestR1e6PinCvbdGotFromStageFiltered`(AST 자리 핀) |

  R1 ~ R3 이 가장 무거웠음: 보류 공시가 둘인 종목에서 하나가 묻히면 모르는 것을 「확인됨」 으로 읽음 — 이 로트가 막으려던 바로 그 결함인데 시험에 보류 행 둘인 종목이 없었음.

- **끝 커밋 `8b67e5c93` 전체 재실행**(같은 커밋을 두 워크트리에서 나란히, 각 6G 상한 · 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · HEAD 시작 = 끝 — 29 판 모두. 원문 `analysis/mutation/r1e6-mgr-rerun.txt`)

  | 묶음 | CAUGHT | 그 밖 |
  |---|---|---|
  | Manager r1e5(R1 ~ R11 + D3a · D3b · D4a · D4b) | 15 | — |
  | 구현자 r1e6(r1e5 44 + 새 E 17) | 60 | 생존 표기 1 — E2(동등, D10 130) |
  | Manager r1e(N · K) | 7 | 생존 표기 1 — K2 옛 꼴 → 새 꼴 R12 CAUGHT |
  | 구현자 r1e(목록 · 부채) | 15 | — |
  | 선언 맞바꿈(W05 두 자리 포함) | 43 | — |
  | Manager r1d2 · r1d | 11 · 17 | — |
  | 구현자 r1d · r1d2 | 32 · 28 | — |
  | 앞 로트 연쇄(r1c2 · r1c · r1c Manager · r1m2b2 · r1m2b · r1m2a · r1m — 20 판) | 215 | 미적용 17(아래) |
  | 따로 돌린 R12 · R13 · R14 | 3 | — |
  | **합** | **446** | **실제로 놓친 것 0** |

  - 미적용 17 = 옛 앵커가 지금 코드에 없거나 두 곳에 맞음: W1 ~ W8 · H3 · A7 · A8(주봉 바닥 창 — r1c2 `moved` 묶음 25 가 같은 뜻을 새 꼴로 잼, 전부 CAUGHT) · C1 · C2(→ R13 · R14) · D3 · D4 · S2a · S2b(→ D3a · D3b · D4a · D4b). **미적용을 CAUGHT 로 세지 않았고, 새 꼴이 없는 미적용은 0.**
  - 두 묶음에 같은 변이가 겹쳐 있어(예: K3 · K4 · N7) 서로 다른 변이 수는 446 보다 적음 — 세지 않았음.
  - **panic**: 넷(R10 · B6 · B8 · A8). B8 · A8 은 단언 실패 시험이 여럿 같이 잡음. R10 은 무관한 시험이 panic — panic 없는 같은 뜻(E6a)이 단언으로 CAUGHT. **B6 은 panic 으로만 죽음** → 배선 시험만 따로 돌려 단언으로 잡힘을 확인(D10 130). 앞 연쇄 기록의 「CAUGHT 221」 은 B6 을 panic 으로 세었으므로 근거를 이것으로 바꿈.
- **시험**: `go test -count=1 -json .` rc 0 — 최상위 830 통과 · 실패 0 · 건너뜀 0. `go vet` rc 0 · `gofmt -l` 빈 출력.
- **판정 불변 A/B**(`r1e6_ab`, `fd7ee24bf` ↔ `8b67e5c93`): 단계 2,752 · 리포트 183 · BAD 0. 순번이 같은 자리끼리 바이트 동일한 단계: signals 2,748 · accounts 2,748 · inputs 2,742. 나머지 10 순번(시험 둘 — 맵 순회로 단계 순번이 섞임)은 단계 묶음(REL · inputs · signals · accounts)의 정규화 바이트 다중집합이 동일 — 이번에는 **측정**. 리포트 183 은 셈 줄을 빼면 전부 동일. 양성 대조(레인 A 조립 장면): 새 칸 자리 1(`cvbd_covered_by_amendment` 0 → 1) · 그 단계 signals · accounts 동일 — 계측이 새 칸을 봄. **한계**: 시험 스위트가 내는 단계 중 실행 경로로 레인 A 조립을 지난 것이 없어(레인 A 기록이 든 단계는 시험이 합성), 본 판의 「새 칸 자리 0」 은 그 경로에 대해 아무것도 말하지 않음 — 장면 대조 하나가 근거의 전부.
- **픽스처 전수**(`r1e5_scan`, 옛 규칙 = `1692ab3bf` · 새 규칙 = 지금 코드): 대조 밖 40 자리에서 새로 판정 불가 8 — 전부 「보류 행에 상세 없음 → `cvbd_held_unconfirmed`」(규칙 2 가 의도한 변화: 기존 시험 4 + r1e6 장면 4). **단위 규칙이 정상 입력을 거부한 자리 0** · 판정 불가 → 확인 완료 0 · 같은 날 접수번호 역순 쌍 0 · 덮임 수 분포 {0: 31, 1: 8, 2: 1}. 실측 표본(목록 1쪽 100행, 건수만): 발행결정 종목 10 · 머리 행 있는 종목 6 · 보류 행 0 · 같은 날 역순 0. **「정상 입력 거부 0」 은 픽스처 기준** — 실제 값은 5.2 첫 실호출에서 셈(tasks 5.2).
- **Manager 가 코드를 읽어 확인한 것**: `cvbdUnits` 는 승인된 꼴 그대로(단계 날짜 이하 · 접수번호 중복 걷음 · (접수일, 접수번호 숫자) 내림차순 · 덮개 수 하나 · 「상세 확인 → 머리 행이면 +1」 순서 · 숫자로 못 읽으면 판정 불가). 보류 검사는 `cvbd_unmatched` 앞에 서서 두 사유가 같이 실림. 새 칸 `cvbd_covered_by_amendment` 를 읽는 자리는 리포트뿐 — 판정 함수 · 거울은 안 읽음. 로트가 바꾼 파일은 도구 폴더와 `analysis/` 뿐(`git diff --name-only fdbd1f2e4..8b67e5c93`).
- **못 잡는 꼴(고치지 않음 — 셈 줄 · 5.2 실측으로 드러냄)**: 원 공시보다 같거나 늦게 접수된 무관한 정정본 + 잘린 상세는 확인 완료로 통과. 덮임 수가 그 크기의 상한.
- **별도 change 후보(a233 밖 — 기록만)**: 엔진의 공식 클라이언트(`internal/official`)도 리다이렉트를 막지 않는지 재지 않았음(§64 의 1 과 같은 약점일 수 있음). 401 복구 호출이 상한 · 걸쇠 밖(§64 의 2) — 5.2 에서 횟수를 세어 보고.
- **변이 원장 · 다중 적대 리뷰**: `not-applicable`(오프라인 관측 도구 — 주문 · 손절 · 사이징 경로 아님, 비례 원칙). 구현자 자기 리뷰(gstack `review`)는 생산 변경 로트마다 1회 — r1e5 · r1e6 는 하위 에이전트 없이 인라인이라 독립 리뷰가 아님(`analysis/measurements/r1e5-self-review.txt` · `r1e6-self-review.txt`).

## 66. r1f — 규칙 거울 판 올림 2026-12-14 → 2026-12-15(D10 111 (ㅂ) · D10 125 (바)) — Manager 독립 검증(2026-12-17, 로트 끝 `3699b6798` — **판 올림은 놓친 것 0 · 옛 로트 가드에서 생존 1(M14) → 사람에게 먼저 보고, 병합 보류**)

- **로트**(구현자, 브랜치 `feat/a233-r1f-rules-edition-1215`, 시작 `e1d0a3e7c`): `eca074403`(판 글자 한 줄 · `rules-2026-12-15.json` · 12-14 파일을 `fdbd1f2e4` 바이트로 되돌림 · 새 시험) · `50635018a`(리포트 골든 판 줄 한 줄) · `dd75445a1`(판 표 문서 · 절차 주석 ⑤) · `3699b6798`(기록). Go 코드 변경은 `rules_dump.go` 의 const 값 한 줄 + 주석, 새 파일 `r1f_editions_test.go`.
- **Manager 가 직접 잰 것**(로트 끝 커밋, 메모리 상한 6G)
  - 시험 831/0(시작 830 + `TestRulesPastEditionFilesKept`) · `go vet` rc 0 · `gofmt -l` 빈 출력 · `ls-remote` = 로컬.
  - 바뀐 범위: 도구 폴더 · `docs/a233-rules-editions.md` · 이 change 의 `analysis/` 뿐(13 파일).
  - sha256 앞 12자: 12-13 `391b1e9ac537`(안 건드림) · 12-14 `cc5e15be82ce`(= `fdbd1f2e4` 의 그 파일) · 12-15 `d42dbbc5b572`. 12-15 파일과 시작 커밋의 12-14 파일은 「판」 · 「version」 두 줄만 다름(`diff` 로 확인).
  - A/B `r1m_ab` mirror(`e1d0a3e7c` ↔ 끝): 단계 2,774 · 리포트 188 · **BAD 0** — inputs 는 판 도장만 다른 것 341, 리포트는 판 표시만 다른 것 19, 갈린 순번 10 은 맵 순회 순서만 다름(다중집합 동일).
- **변이 재실행**(원문 `analysis/mutation/r1f-mgr-rerun.txt`, 두 워크트리에서 나란히 · 판마다 무변이 대조군 앞뒤 GREEN · 원본 sha256 불변 · 시작 HEAD = 끝 HEAD). 단언으로 잡힌 것만 CAUGHT 로 셈.

  | 묶음 | 수 | 단언 CAUGHT | 그 밖 |
  |---|---|---|---|
  | 구현자 r1f(E1 ~ E8) | 8 | 8 | — |
  | Manager r1f(`harness/r1f_mgr_mutation`, M1 ~ M14 — M5 없음) | 13 | 12 | **SURVIVED 1(M14)** |
  | r1m hash · mirror · post | 34 | 33 | NOT_APPLIED 1(R6 — 옛 판 글자 앵커 → 새 꼴 E1 · M3 CAUGHT) |
  | r1m2b mirror | 6 | 6 | — |
  | r1p2 | 36 | 35 | panic 만 1(C01) |
  | r1p3(S08 O01 K01 ~ K05 G01 ~ G07) | 14 | 14 | — |
  | r1(F01 ~ F07 W01 W02 G01 ~ G15) | 24 | 23 | panic 만 1(G15) |
  | 합 | 135 | 131 | 생존 1 · panic 만 2 · 미적용 1 |

- **panic 으로만 죽은 둘**(panic 은 잡힌 것으로 세지 않음 — 옛 기록 `r1p2-mutations.txt` · `r1-mutations.txt` 에는 CAUGHT 로 적혀 있었고, 2026-12-16 연쇄 재실행(§65)에는 이 두 묶음이 들어 있지 않았음)
  - C01(`checkRulesStamp` 의 nil 통과 가드를 지움): 변이의 결과 자체가 nil 역참조라 어느 시험에서든 panic. 같은 뜻의 panic 없는 꼴 **M11**(nil 을 통과 대신 거절)은 시험 13개가 단언으로 CAUGHT.
  - G15(`rulesJSONTag` 에 없는 필드): 코드가 일부러 panic 으로 멈추는 자리. **M12**(다른 있는 필드를 읽음) · **M13**(없는 필드 + 멈춤 가드 지움 → 빈 `store_field`)은 `TestRulesFileMatchesCode` 가 단언으로 CAUGHT.
- **생존 M14** — `rulesJSONTag` 의 `panic("a233: rules-dump: no field …")` 를 `return ""` 로만 바꿈: 시험 831 전부 통과. 그 가드가 서는 상황(없는 필드)을 만드는 시험이 없음(`recover()` 를 쓰는 시험은 `r1c2_bottom_window_test.go` 둘뿐). 판 올림이 만든 것이 아니라 r1(첫 거울) 때부터의 구멍. 위험한 길: 구조체 필드 이름을 바꾸고 거울 파일을 새로 뽑으면(판 올림 절차 그대로) 가드가 없을 때 빈 `store_field` 가 파일에 적히고 표류 시험도 통과함 — `entry_atr` · `logic_unjudgeable` · `lane_a_logic_stop` 같은 값은 커밋된 파일 바이트로만 고정돼 있음. 매매 판정과는 닿지 않음. **처분: 시험을 더하지 않고 사람에게 먼저 보고함(2026-12-17).**
- **판 올림으로 뜻이 바뀐 옛 변이**: r1 F01 ~ F07 · W01 · W02 는 이제 12-13 파일 바뀜을 새 시험이 잡는 것뿐(표류 시험은 지금 판만 읽음) · 옛 Manager `r1m_mgr` G13 → 새 꼴 M9(값 같은 손글자 — census 가 잡음) · M6(옛 판 손글자 — 판을 올리기 전에는 값이 같아 안 보이던 것, CAUGHT) · `r1m2b_mgr` K1 → 새 꼴 M10.
- **구현자 자기 리뷰가 적은 것 중 남는 것**: 지난 판 sha256 이 시험 표(64자)와 docs 표(12자) 두 곳에 있고 docs 를 대조하는 시험은 없음 · `ca6691153ef7` 바이트는 기능 브랜치에서만 있었음(main 에는 없음) — 그 바이트로 도장이 찍힌 실제 단계가 있는지는 상태 폴더를 읽지 않으므로 미확인.
- not-applicable: FLM(기존 함수 본문 편집 0 — const 값과 주석) · 다중 적대 리뷰(판정 불변 로트 — 구현자 자기 리뷰 1회 + Manager 변이).

## 67. 외부 리뷰 셋째 묶음(Codex — 리포트 / 규칙 적재 · 상태 · 실행 명령, 사람 지시 「로트 D 뒤 최종 트리에서」) — 지적 6(2026-12-17, 대상 `3699b6798` — **처분: 사람 결정 D10 131 → r1g · r1h · r1i**)

**「지적 0건」 은 「결함 0건」 이 아니다.** 리뷰는 읽기 전용이라 재현을 실행하지 않았고, 「지정 파일을 끝까지 읽었다」 는 리뷰어의 말은 검증할 방법이 없다. 둘째 · 셋째 묶음이 지정하지 않은 매매 핵심 파일(`account.go` · `account_day.go` · `fill.go` · `lanea.go` · `laneb.go` · `minute.go` · `session.go` · `types.go`)은 첫 라운드가 읽었지만 전수 정독이 아니었다.

- **실행**: 영역 둘(c1 리포트 6 파일 / c2 규칙 · 거울 · 판 도장 · 상태 · 검증 · 실행 명령 · 국면 12 파일)을 나란히, 1분 52초. 대상은 r1f 끝 커밋의 깨끗한 워크트리(도구 생산 코드는 기능 브랜치 병합 뒤 트리와 같음 — r1f 는 아직 병합 전). 원문 `analysis/measurements/xreview3-codex.txt`.
- **지적과 Manager 확인**(확인 = 그 줄을 직접 읽음, 실행 재현 없음 · `tools/logic-map` AST 는 만들지 않음 — 수리 로트가 그 함수의 FLM 을 먼저 만듦)
  1. (높음, c2) `supply_official.go` 거래일 목록 · `regime.go` `RegimeAt` — 공식 공급자는 거래일 목록을 **지수 일봉에 봉이 있는 날짜 + 요청일** 로 만든다(113 ~ 128행, design 「거래일 목록」). `RegimeAt` 의 낡음 검사는 그 목록에서 「마지막 봉 뒤 ~ 기준일」 인 날을 세는데, 지수 봉이 빠진 날은 목록에도 없으므로 셈이 요청일 하나(1)를 넘을 수 없고 문턱은 2(`regimeStaleTradingDays`). **확인함** — `run_cmd.go:240` 이 `sup.days` 를 `Run` 에 넘기고 `account_day.go:404` 가 `in.TradingDays` 로 `RegimeAt` 을 부름. 결과: 지수 응답에서 최근 봉이 빠지면 `regime_bar_stale` 이 서지 않고 묵은 봉으로 국면을 정하며, `Run` 의 빠진 날 메우기도 같은 목록을 쓰므로 그 날(체결 · 손절 · 배당 처리)을 건너뜀. `verify` 는 저장된 같은 목록으로 다시 계산하므로 못 잡음. 전제: 공급원이 가운데 · 끝 봉을 빼고 줄 때(관측 없음). 방향: 방어로 가야 할 날에 정상 국면(매수 허용) · 손절 처리 하루 건너뜀(늦게 팖). **검사가 자기가 만든 목록으로 자기를 재는 꼴** — 사람 결정 5(2거래일 낡으면 판정 불가)가 공식 경로에서는 발동할 수 없음.
  2. (높음, c2) `state.go` `readLedger` · `Run` — 이어 실행은 마지막 단계의 `accounts.json` 을 JSON 으로 읽어 그대로 이전 원장으로 씀(465 ~ 475 · 532행). 입력 해시 · 다시 계산 대조는 `verify` 명령에만 있고(`cli.go:88`) `run` 은 그것을 먼저 부르지 않음. **확인함.** 전제: 손상되거나 손으로 고친 상태 파일. 방향: 고친 손절선 · 수량을 받아 종이 매매가 이어짐 — 나중의 `verify` 는 그 단계에서 갈림을 잡지만 그 사이 쌓인 단계는 틀린 바닥 위에 있음. 같은 계열의 앞 기록: 「`report` 는 `verify` 를 돌리지 않는다 → runbook 에 report 전에 verify」(이 문서 797행 부근).
  3. (높음, c2) `rules.go` `parseSeries` — 일봉은 네 가격의 양수 · 형식과 거래량, 날짜 중복만 봄. **저가 ≤ 시가 · 종가 ≤ 고가 관계 검사가 없음. 확인함** — 일봉 쪽 관계 검사는 저장소에 없음(`session.go:156` 의 `고가 < 저가` 가드는 분봉 전용, D10 125). 리뷰어 예: 종가가 저가보다 낮은 봉이 통과해 `lanea.go` 20일선 이탈 전량 매도. 방향: 깨진 자료로 **「팔지 말아야 할 것을 파는」** 쪽. 전제: 공급원이 그런 일봉을 줄 때(관측 없음 — 이 문서 20행 부근의 「일봉에 시간외 체결이 섞이는지 미측정」 과 맞물림: 관계를 넓게 검사하면 정상 봉을 거부할 수 있음).
  4. (중간, c1) `report.go` `filterContribution` — 필터 결과는 종목별 **마지막 신규 매수** 것으로 덮어쓰고(`res[t.Symbol] = f`), 기여는 `contributions` 가 종목의 **전체 기간** 매매 · 배당 · 평가를 합침. **확인함.** 같은 종목을 다시 사면 앞 매매의 손익이 뒤 매수 때의 필터 결과(통과 · 적용 불가) 쪽으로 옮겨짐 — 양방향(빠지기도 하고 남의 공이 되기도 함). 리포트만 틀림(판정과 무관).
  5. (중간, c1) `report.go` `forwardReturn` — 목표일 이후 신호 단계를 최신부터 보다가 그 단계의 봉에 목표일(이하 마지막 거래일) 봉이 없으면 곧바로 「봉 없음」 을 돌려주고 더 이른 단계를 보지 않음. **확인함**(`return "봉 없음"` 이 반복 안). 주석은 「봉이 끊겼으면 봉 없음」 이라 의도한 모양일 수 있음. 방향: 틀린 수를 내지 않고 값 대신 「봉 없음」.
  6. (낮음, c1) `report.go` `usGap` — US 체결 단계가 하나도 없어도 「α 값 없음 / β 값 없음 · 판정 불가 0일」 을 냄(기록 없음과 0건이 섞임). **확인함** — 다른 절은 `reportNoRecord` 를 씀. 사람 기준 「0 이면 0, 기록 없으면 기록 없음」(D10 128 (마))과 어긋남.
- **Manager 의견**(결정 아님): 4 · 5 · 6 은 판정을 안 바꾸는 리포트 수리라 한 로트로 닫을 만함(5 는 「이른 단계로 내려가 본다」 로 할지 「봉 없음 그대로 + 까닭 표기」 로 할지 한 줄 결정이 필요). 1 · 3 은 **판정을 바꾸는 규칙** 이라 사람 결정 — 둘 다 가드가 거부할 정상 입력을 먼저 재야 함(1: 실제 지수 응답에 봉이 빠지는 날이 있는가 · 달력으로 과거 거래일을 따로 얻을 길이 없음(공식 달력은 하루치), 3: 실제 일봉에 종가 · 시가가 고저 밖인 봉이 오는가 — 분봉 때는 좁은 가드 `고가 < 저가` 만 넣기로 했음). 2 는 규칙은 아니지만 실행 절차를 바꿈(「run 이 마지막 단계를 먼저 다시 계산해 본다」 는 비용 · 범위 결정) — 사람 결정.

## 68. r1g — 생존 M14 닫기(시험 전용, D10 131 1번) — Manager 독립 검증과 r1f · r1g 병합(2026-12-17, 로트 끝 `143f2fb74` → 병합 `623eb60a3` — **생존 0 · 병합됨**)

- **무엇을**: 새 시험 `TestRulesJSONTagNoFieldStops`(`r1g_jsontag_test.go`) 하나 — `rulesJSONTag` 에 없는 필드를 주면 멈추고 멈춘 값이 글자 그대로 `a233: rules-dump: no field <이름>` 임을 `recover()` 로 받아 단언(멈추지 않으면 `t.Fatalf` — 시험 자신은 panic 으로 죽지 않음), 있는 필드는 `entry_atr` 를 글자로 단언. **생산 코드 0줄**(`git diff 3699b6798 --stat -- tools/… ':!*_test.go'` 빈 출력 — Manager 가 다시 잼). 자기 리뷰는 시험 전용이라 생략.
- **Manager 재실행**(원문 `analysis/mutation/r1g-mgr-rerun.txt`, 05:47 ~ 06:01 KST, 워크트리 둘 · 6G 상한 · 대조군 앞뒤 GREEN · 원본 sha256 `77c969ac…` 불변 · 시작 HEAD = 끝 HEAD)

  | 변이 | 무엇을 | 판정 | 잡은 시험 | panic |
  |---|---|---|---|---|
  | g1(구현자) | 가드를 `return ""` 로(= M14) | CAUGHT | TestRulesJSONTagNoFieldStops | 없음 |
  | g2(구현자) | 가드를 `return field` 로 | CAUGHT | TestRulesJSONTagNoFieldStops | 없음 |
  | g3(구현자) | 가드 문구 글자 바꿈 | CAUGHT | TestRulesJSONTagNoFieldStops | 없음 |
  | g4(구현자) | 가드 조건을 끔 | CAUGHT | TestRulesJSONTagNoFieldStops | 없음 |
  | M11(Manager) | 판 없는 옛 기록을 거절 | CAUGHT | TestAssembleLaneABackfillKR 등 | 없음 |
  | M12(Manager) | 다른 있는 필드를 읽음 | CAUGHT | TestRulesFileMatchesCode 등 | 없음 |
  | M13(Manager) | 없는 필드 + 가드 지움 | CAUGHT | TestRulesFileMatchesCode · TestRulesJSONTagNoFieldStops 등 | 없음 |
  | **M14(Manager)** | **가드만 지움(§66 의 생존)** | **CAUGHT** | **TestRulesJSONTagNoFieldStops** | 없음 |

  시험 전건 832/0(시작 831 + 1) · `go vet` rc 0 · `gofmt -l` 빈 출력 · 원격 = 로컬. M1 ~ M10 은 `3699b6798` 에서 잰 것(§66 — 그 뒤 생산 바이트 불변, 더해진 것은 시험 하나)이라 다시 돌리지 않음.
- **한계(구현자가 적음)**: 새 시험이 단언하는 것은 가드와 `EntryATR` 한 자리. 나머지 세 자리(`LogicUnjudgeable` · `LaneALogic` · `LaneALogicStop`)의 값은 거울 표류 시험(커밋된 거울 파일 바이트)이 고정함 — M12 가 그 길로 잡힘.
- **병합**: `feat/a233-r1f-rules-edition-1215`(`143f2fb74`)를 기능 브랜치에 `--no-ff` 병합 → `623eb60a3`. 병합 트리의 도구 폴더는 `143f2fb74` 와 바이트 동일 · 시험 832/0 · vet rc 0 · gofmt 빈 출력. main 은 건드리지 않음.

## 69. r1h — 일봉 `고가 < 저가` 가드 · 리포트 수리 셋(D10 131 2 · 3번) — Manager 독립 검증(2026-12-17, 로트 끝 `50c480190` — **구현자 변이 28 전부 CAUGHT · A/B BAD 0 · Manager 독립 변이에서 생존 4 → 사람에게 먼저 보고, 병합 보류**)

- **무엇을**: `rules.go` `parseSeries` 에 `고가 < 저가` 가드(기존 값 결함과 같은 길 — 후보는 그 종목만 `daily_invalid`, 보유 · 대기 종목은 단계 오류), `report.go` 에 결함 일봉 줄 · 매매 단위 필터 기여(`laneBPositions`) · 선행 수익을 더 이른 단계까지 · 「US 기록 없음」. 범위는 도구 폴더 · `docs/a233-runbook.md` · `analysis/` 뿐.
- **Manager 재실행**(원문 `analysis/mutation/r1h-mgr-rerun.txt`, 07:04 ~ 08:31 KST, 워크트리 둘 · 6G 상한 · 대조군 앞뒤 GREEN · 원본 sha256 `f4cb8ee6…` 불변 · 시작 HEAD = 끝 HEAD): 시험 전건 843/0 · `go vet` rc 0 · `gofmt -l` 빈 출력. 구현자 변이 28(H01 ~ U14c) **전부 CAUGHT · panic 0**(구현자 첫 판의 CAUGHT-PANIC F09b · 생존 F17 포함 — need 시험이 단언으로 잡음).
- **판정 불변 A/B**(`3699b6798` ↔ `50c480190`, Manager 워크트리에서 다시 돌림): 단계 2774 · signals 2774 같음 · accounts 2770 같음 + 순번만 다른 10(네 파일 바이트 다중집합 동일) · **BAD 0**. 리포트 188 전부 바뀜 — 결함 일봉 줄 188 · 선행 수익 설명 줄 188 · US 갭 158 · 재무 필터 1(기여 합 4,000 · −1,000 그대로, 「통과 종목」 → 「통과 매매(종목)」 표기), 허용 절 밖 0. 「순번만 바뀐 리포트 짝」 판정(옛 R000170 ↔ 새 R000171 — `TestW3ccAuditUnconfirmedRatio` 가 KR 전용 · US 전용 리포트를 맵 순회로 만듦)은 바꿔 짝지은 diff 가 허용 절 안인지 다시 재는 것이라 받아들임.
- **Manager 독립 변이 23**(하네스 `analysis/harness/r1h_mgr_mutation/mutate.py`): CAUGHT 15(K1 K4 K5 K6 K7 K8 K8b K9 K10 K11 K11b K13 K14 K16 K17) · CAUGHT-OTHER 4 · **SURVIVED 4** · panic 0.

  | 변이 | 판정 | 무엇을 | 읽은 원인 |
  |---|---|---|---|
  | K18 | SURVIVED | 매매 단위 기여의 매수 수수료 부호 뒤집음 | `r1hRebuyRoot` 픽스처의 수수료가 전부 `"0"` — 보존 단언(매매 합 + rest = 종목별 기여 합)도 같은 식이라 못 봄 |
  | K18b | SURVIVED | 매도 수수료 부호 뒤집음 | 같음 |
  | K12 | SURVIVED | 매매가 닫혀도 열린 매매로 남김(구현자가 동등이라 한 것) | 실제 원장에서는 같음 — 배당은 보유가 있을 때만 적립(`dividend.go` `applyDividends` 의 `a.position` 확인), 보유 0 뒤의 매수는 새 매수. 지어낸 원장에서만 갈림 |
  | K14b | SURVIVED | 신호 단계의 새 매수도 그 단계 결과에 묶음 | 닿지 않는 갈래 — `log.trade` 호출 넷이 전부 `fillDay` · `placeBuy`(체결 단계) |
  | K2 · K3 | CAUGHT-OTHER | 가드에 「종가 > 고가」 · 「시가 < 저가」 를 넣음 | `TestR1hDailyWideRelationNotChecked` 가 넷 중 둘(종가 < 저가 · 시가 > 고가)만 단언 — 다른 시험의 픽스처가 잡음 |
  | K15 | CAUGHT-OTHER | 잰 날이 전부 판정 불가이면 「US 기록 없음」 | `TestR1hUSGapNoRecord` 에 그 경우 없음 — 옛 `TestReportPerMarketCountsAndFlags` 가 잡음 |
  | K5b | CAUGHT-OTHER | 가드가 첫 봉을 건너뜀 | r1h 의 후보 · 보유 경로 시험이 단언으로 잡음 — Manager 가 need 로 둔 `TestR1hParseSeriesHighBelowLow` 만 결함 봉을 둘째 자리에 둠 |
- **그 밖에 찾은 것**: ① `rules.go` · `report.go` 주석과 runbook 이 회신 번호를 뒤바꿔 적음(지적 3 = 회신 3번, 지적 4·5·6 = 회신 2번 — 동작 무관) ② 기존 동작: 입력에 D 뒤 날짜의 결함 봉이 있어도 그 종목은 판정 불가(`newDayCtx` 가 전 봉을 해석한 뒤 자름 — 이 로트가 바꾼 것 아님).
- **처분**: 병합하지 않음(생존 0 확인 전 병합 금지). 사람에게 「시험 전용 후속 로트(수수료 0 아닌 픽스처 · 닫힌 뒤 금액 · 신호 단계 매수 · 넓은 관계 넷 · 전부 판정 불가 · 첫 봉 + 주석 번호 정정)」 를 권하고 답을 기다림.

### r1h2 — 시험 전용 후속 로트의 Manager 검증과 r1h · r1h2 병합 (대상 `6da69c30b`, 2026-12-17 14:25 ~ 16:02 KST → 병합 `b75d578d8`)

- **생존 0 · 지정 시험 밖 0 · panic 0 — 병합함.** 원문: `analysis/mutation/r1h2-mgr-rerun.txt`.
- 시험 전건 846 통과 / 실패 0(하위 608 / 0) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- 생산 토큰 해시 `50c480190 ↔ 6da69c30b` · `50c480190 ↔ dc76e4747` 둘 다 「같음」(54 파일 · 토큰 112765) — 생산에 닿은 것은 주석의 회신 번호 정정뿐(사람 조건 「다르면 시험 전용이 아니다」 충족).
- A/B `50c480190 ↔ dc76e4747`: 단계 2808 · 리포트 194, signals 2808 동일 · BAD 0 · 바뀐 리포트 0 · OTHER 0(순번만 갈린 단계 10 — 맵 순회, 다중집합 동일).
- 변이: 구현자 28 / 28 CAUGHT · Manager 독립 23 / 23 CAUGHT. 앞 판(§69)의 생존 4(K12 · K14b · K18 · K18b)와 지정 시험 밖 4(K2 · K3 · K5b · K15)가 모두 지정 시험의 단언으로 잡힘 — K12 `TestR1h2FilterContributionAfterClose` · K14b `TestR1h2FilterContributionSignalStageBuy` · K18 · K18b `TestR1h2FilterContributionFees` · K2 · K3 `TestR1hDailyWideRelationNotChecked` 하위 시험 · K5b `TestR1hParseSeriesHighBelowLow` · K15 `TestR1hUSGapNoRecord`. 무변이 대조군 앞 · 뒤 통과, 원본 sha256 불변(두 판).
- 구현자의 「왜 못 잡았나」 한 줄씩과 겹치지 않음 표(`analysis/measurements/r1h2-overlap.txt`)는 Manager 가 읽어 타당하다고 봄(실행 근거는 위 변이 판).
- 병합 트리는 r1h 끝과 도구 폴더가 `r1g_jsontag_test.go` 하나만 다름(기능 브랜치에 먼저 들어온 r1g 시험) → 병합 트리에서 다시 돌림: 847 통과 / 실패 0 · vet rc 0 · gofmt 빈 출력.
- 안 한 것: 저장소 전체 시험 · `make gate`(최종 트리에서 한 번 — 사람 지시).

## 70. r1i — 검증 진입 조건 · 거래일 목록(D10 132) — 첫 보고(2026-12-17, 끝 `f068a01f3` — **일부만: `run` 진입 조건 · 새 국면 판정 둘은 됨, `report` 진입 조건 · 달력 사슬은 멈춤 — Manager 검증은 끝난 뒤에**)

- 구현자 보고(Manager 미검증): 시험 832 → 855/0 · vet · gofmt 통과, 변이 46 중 CAUGHT 40 · CAUGHT-OTHER 2(R05 · R06 — need 로 둔 시험이 상수 이름으로 견줌, 글자 그대로 단언하는 다른 시험이 잡음) · 빌드 실패 2(다시 짠 꼴은 CAUGHT) · 생존 0(R19 는 첫 판 생존 → 시험 보강 뒤 CAUGHT), A/B `143f2fb74` ↔ `f52a38144` signals · accounts BAD 0.
- **Manager 가 직접 본 것**: 워크트리 깨끗 · HEAD = 원격 = `f068a01f3` · 범위 밖 파일 0. 사전 실측 `r1i-gate-premeasure.txt` — 검증을 `Report` 안에 넣으면 거부되는 「지금 성공하는」 자리 65 는 전부 `Report` 를 합성 원장으로 직접 부르는 시험(사유 「inputs.json(sha256 — 입력이 바뀜)」). 생산 코드에서 `Report` 호출자는 `cli.go` 한 자리. `r1i-regime-premeasure.txt` — 공급자 성공 128 호출 전부 달력 스텁의 직전 영업일 칸이 빈 값.
- **자기 리뷰 1번(구현자)**: 지금 공급자 경로는 거래일 목록을 지수 봉 날짜로 만들므로 `index_bar_missing` 이 운영에서 날 수 없음 — ⑤ 가 들어와야 닫힘.
- **처분**: D10 133 — ⑤ 진행(스텁을 명세대로) · ③ 은 사람에게 물음 · 다시 계산 실패의 분류 정함. r1h 는 후속 로트가 정해질 때까지 r1i 에 다시 병합하지 않음.

## 71. r1i — 달력 사슬 · 목록 합치기 · 다시 계산 실패 분류(D10 133 · 134) — Manager 독립 검증(2026-12-17, 대상 `f4e75cb14` — **진행 중: 시험 · vet · gofmt · A/B 끝, 변이 재실행 도는 중. `report` 진입 조건은 새 브랜치에서 구현 중**)

**한계(먼저 읽을 것 — 지금 동작이 정상인 것처럼 읽히면 안 됨, 사람 회신 2026-12-17)**

1. **`index_bar_missing` 은 `d55098b1a`(지수 봉 가드) ~ `0fafbedc4`(사슬) 사이 트리에서는 운영 경로에서 날 수 없었다.** 그 구간의 거래일 목록은 지수 봉 날짜에서 나왔으므로 봉이 없는 날은 목록에도 없었다 — 그 구간에서 본 「`index_bar_missing` 0일」 은 「구멍 없음」 이 아니라 「셀 수 없었음」 이다. 사슬이 들어온 `0fafbedc4` 부터 난다(생산 경로 시험 `TestR1iChainHoleIsIndexBarMissingOnRun`).
2. **그것도 실제 달력 응답이 직전 영업일 칸을 줄 때만이다.** 명세는 필수 칸이라 하지만 실제 응답은 재지 않았다(실호출 금지 — tasks 5.2). 안 주면 `run` 은 첫 실호출부터 `trading_days_undecidable` 로 멈춘다 — 사람: 「실패가 아니라 계측」, 사흘을 넘으면 사슬 입력을 다시 설계.
3. **첫 실행의 창 안쪽 옛 구멍은 여전히 안 보인다.** 사슬은 D 에서 마지막으로 쓴 날 L 까지만 달력으로 확인하고, 상태가 없으면 직전 영업일 하루만 확인한다(`supply_official.go` `chainDays` — `last == ""` 이면 `[P1]`). 첫 실행의 목록 = P1 ∪ 지수 봉 날짜 ∪ D 이므로, 그날 200봉 창 가운데 이미 빠져 있던 날은 어느 근거에도 없다. 그 뒤로 생기는 구멍만 잡힌다(저장 목록 합집합이 이어 줌). 처분은 사람에게 물음(D10 134 (사)).
4. **구멍과 결함 봉이 겹친 날은 리포트의 `index_bar_missing` 일수에서 빠진다**(줄이 국면 코드로만 셈 — `f4e75cb14` 기준). ③ 로트에서 날짜 칸 기준으로 고치는 중(D10 134 (마)).
5. **검증은 `run` 한 번에 두 번 돈다**(클라이언트를 열기 전 · 쓰기 직전). 상태가 길어지면 실행마다 앞 단계 전부를 다시 계산한다. 캐시는 넣지 않았다(사람: 30% 이상 느려지기 전에는 넣지 않음) — 벽시계 수치는 아래 표가 채워지면 본다.

### 검증 결과 (대상 `f4e75cb14`, 2026-12-17 10:41 ~ 13:20 KST)

원문은 `analysis/mutation/r1i-mgr-rerun.txt`, 검증 비용 측정은 `analysis/measurements/r1i-mgr-verify-cost.txt`.

| 항목 | 결과 |
|---|---|
| 시험 전건 | 863 통과 / 0 실패 |
| `go vet` · `gofmt -l` | rc 0 · 빈 출력 |
| 구현자 변이 68 재실행 | CAUGHT 64 · 지정 시험 밖 2(R05 R06) · 빌드 실패 2(R12 R13 — 빌드되는 꼴 R12b R13b 는 CAUGHT) · 생존 0 · panic 0 |
| Manager 독립 변이 19 | CAUGHT 11 · 지정 시험 밖 1(N4) · **생존 7**(N1 N14 N11 N29 N28 N36 N40) · panic 0 |
| 대조군 · 원본 | 세 판 모두 앞뒤 무변이 통과 · 원본 sha256 불변 |
| A/B `50c480190` ↔ `f4e75cb14` | signals 2808/2808 바이트 동일 · accounts 차이 125 는 전부 `inputs_sha256` 한 칸 · inputs 차이 131 은 달력 출처 해시 · 거래일 목록(앞쪽으로만 늘어남 50 단계, 빠진 날 0 · 안쪽 추가 0) · 순번 6 · 리포트 194 는 새 줄 하나만 다름 |

**생존 7 · 지정 시험 밖 3 — 병합 보류.** 생산 코드는 맞고 시험이 빈 자리다(변이는 사본에서만).

| 변이 | 바꾼 것 | 판정 | 왜 안 잡혔나 |
|---|---|---|---|
| N1 | 사슬 끝점 L 을 첫 단계의 날로 | 생존 | 사슬 시험의 상태가 전부 하루짜리(첫 단계 = 마지막 단계) — 확인함 |
| N28 | 불일치 목록 한 칸의 글자 상한 ×1000 | 생존 | `stateDiffValueMax` 를 참조하는 시험이 0(상한 시험은 줄 수 20 만 잼) — 확인함 |
| N14 | `run` 이 공급자에 늘 KR 검증 결과를 넘김 | 생존 | 미확인(닫는 로트에서 한 줄씩) |
| N11 | 저장된 거래일 목록을 첫 단계에서 읽음 | 생존 | 미확인 |
| N29 | 불일치 목록이 처음 갈린 파일만 담음 | 생존 | 미확인 |
| N36 | 지수 봉 가드 창이 asOf 뒤 봉까지 봄 | 생존 | 미확인 |
| N40 | 리포트 결손 줄이 늘 KR 국면을 읽음 | 생존 | 미확인 |
| N4 | 사슬이 늘 KR 달력을 부름 | 지정 시험 밖 | `TestRunUSSkippedDayIsBackfillPerStage` 하나만 잡음(사슬 시험은 통과) |
| R05 R06 | 사유 글자 `index_bar_missing` · `index_bar_malformed` 를 바꿈 | 지정 시험 밖 | `TestR1iRegimeIndexGuard` 가 사유를 상수 이름(`ReasonIndexBarMissing` 등)으로 견줌 — 글자는 다른 시험(리포트 줄 · 코드 목록 · 골든)이 잡음. 구현자 기록에도 같은 판정으로 적혀 있음 |

**검증 비용(사용자 조건 「벽시계 수치를 먼저 보고 · 30% 전에는 캐시 금지」).** 구현자 수치(시험 전건 74.5 → 75.8 초, +1.7%)는 시험 묶음의 시간이지 상태가 긴 `run` 의 시간이 아니다. Manager 가 상태 길이별로 잰 값: 검증 한 번이 3 거래일 64 ms · 30 거래일 589 ms · 97 거래일 1,621 ms(단계당 4 ~ 5 ms, 길이에 비례), `run` 명령 하나가 두 번 부른다. 스텁 세계에서는 마지막 하루 실행 시간의 46% · 83% · 95% 가 검증이다. 실제 `run` 의 API 호출 시간은 재지 않았으므로(5.2) 「30%」 를 넘는지는 아직 모른다 — 캐시는 넣지 않았다.

### 사람 결정(2026-12-17 12:55)과 생존 7 의 성격

원문 · Manager 가 정한 것은 design D10 135.

- **생존 7 은 「동작이 틀렸다」 가 아니라 「시험이 빈 자리」 다.** 일곱 변이 모두 사본에서만 넣은 것이고 생산 코드는 그대로다. 다만 빈 자리이므로, 그 일곱 가지로 코드가 바뀌어도 지금 시험은 알려 주지 않는다. 시험 전용 로트(브리프 `r1i-brief-4.md`)로 닫고, 못 잡은 이유는 변이를 넣은 사본에서 **돌려서** 확인해 한 줄씩 적는다(위 표의 「미확인」 다섯과 Manager 가 본 둘 모두).
- **N36 의 위험**: 지수 봉 가드가 그날 뒤의 봉까지 보도록 바뀌어도(미래 참조) 시험이 모른다. 지난 날을 메울 때 그날 뒤 봉의 결함으로 지난 날 국면이 판정 불가가 되거나, 반대로 그날까지의 결함이 창에서 밀려 안 보일 수 있다. 닫는 단언은 「뒤 봉이 깨져도 가드는 통과」 다 — 뒤 봉 결함으로 판정 불가가 서는 단언은 미래 참조를 고정하므로 넣지 않는다.
- **N4 · N14 · N40 은 한 계열**(시장을 섞어도 모른다)이라 한 시험 묶음 `TestR1iMarketsNotMixed` 로 닫는다. R05 · R06(사유 글자)은 `TestR1iRegimeIndexGuard` 의 사유 칸을 글자로 바꿔 닫는다.
- **첫 실행 창 확인(200거래일) 승인** — 위 한계 3 을 닫는 로트. 조건 4(「종목 단위로 갇힌다」)는 지수 봉 창이 시장마다 하나라 그대로는 적용할 수 없어 「시장 · 단계 단위」 로 읽었고, 옛 구멍이 나오면 그 시장의 새 매수가 구멍이 창을 벗어날 때까지 멈춘다는 점을 사람에게 되물었다(D10 135 (아)).

### 사람 결정(2026-12-17 14:52) — 옛 구멍은 끊긴 지점이다

원문 · Manager 가 정한 것은 design D10 136.

- **앞 회신의 「구멍은 종목 단위로 갇힌다」 는 부정확했다(사람이 직접 고침).** 지수 봉 창은 시장마다 하나다. 그 문장을 근거로 시장 전체를 세우지 않는다.
- **옛 구멍(창 확인이 찾은, 영업일인데 지수 봉이 없는 날)은 그 시장의 새 매수를 멈추지 않는다.** 구멍은 날짜로 기록 · 보고하고 매 실행 다시 대조한다(봉이 생기면 저절로 닫힘). 판정 불가 `index_window_unverified` 는 창 확인이 창 끝에 닿지 못한 동안에만 선다.
- **이 읽기에서 통과하는 것**: 옛 구멍이 있어도 국면은 계산되고, 그 200일선은 구멍을 건너뛴 200봉의 평균이다. 지금 트리가 옛 구멍에 이미 하는 계산과 같고, 달라지는 것은 구멍이 보인다는 점이다. 매수에 미치는 효과는 사람이 거절한 2번과 같으므로 그 점을 사람에게 그대로 보고했다.
- **새 구멍(도구가 돌기 시작한 뒤의 날)은 앞 결정 그대로** `index_bar_missing` — 국면 판정 불가다. 경계는 나이가 아니라 누가 찾았는가다.
- D10 135 에서 바뀌는 것: 창 확인이 걸은 날을 거래일 목록에 넣지 않는다 · 구멍 날짜를 단계 입력의 새 칸에 적는다 · 창 끝 날짜의 달력을 먼저 한 번 묻는다(5.2 의 첫 측정) · 시장마다 한 명령에서 60초까지만 걷는다 · 리포트에 구멍 수 · 날짜 · 구간 길이 · 판정한 이유를 적는다.
- **병합 조건**: 시험 커밋의 부모가 `f4e75cb14` 인지 확인 · 병합 커밋에서 생산 토큰 해시 불변 · 병합 트리에서 저장소 전체 시험. `make gate` 는 change 완료 게이트라 최종 트리에서 한 번 돌린다(D10 136 (자)).

### 사람 결정(2026-12-17 16:05) — 구멍 봉 수 k 로 등급 셋, 「누가 찾았는가」 구분 폐지

원문 · Manager 가 정한 것은 design D10 137(각주는 D10 136 (다) · (라) 끝).

- **k = 200봉 창 안에서 구멍 때문에 밀려난 봉 수**(날짜 유일). 0~2 정상 계산 · 3~9 매수 상한 한 칸 아래 · 10 이상 그 시장 새 매수 0(`index_gaps_over_limit` — 기존 판정 불가와 같은 길). 숫자 2 · 9 는 사람이 정했다.
- **구멍은 누가 찾았든 같은 규칙.** 창 확인이 찾은 것과 실행 중에 드러난 것을 가르던 경계(D10 136 (라))는 폐지 — 상태 폴더를 새로 시작하면 새 구멍이 옛 구멍으로 읽히는 위험 때문(사람). 마지막 봉 바로 앞 영업일에 봉이 없을 때만 `index_bar_missing` 판정 불가이고, 그 밖의 구멍은 k 로 센다.
- **앞 결정이 바뀌는 자리(다음 사람이 옛 문장만 읽지 않게)**: D10 132 의 「하루 뒤에도 안 채워지면 계속 판정 불가 … 사흘을 넘으면 문턱을 다시 연다」 는 더 이상 지금 규칙이 아니다 — 새 구멍은 하루만 판정 불가이고 그 뒤로는 k 로 센다. D10 136 (다)의 「구멍이 있어도 그대로 계산」 은 k 0~2 일 때만 맞다.
- **Manager 가 코드에서 찾은 것 둘(사람에게 물음 — 답이 올 때까지 아래 읽기로 브리프를 둠)**: ① 지금 코드는 상한이 내려가면 보유분을 정정 매도한다(`capDropped` → `regimeCapCheck` B2). 하향을 국면 이름에 걸면 구멍 때문에 보유분이 팔리므로, 하향은 **체결 때 매수 상한 한 자리**(`placeBuy` 712행)에만 건다 — 정정 매도 · 악화 비교는 하향 전 국면. ② 국면은 20일선도 읽는다 — 최근 20봉 구간 안의 구멍은 20일선의 1/20 을 바꾼다(사람의 「1/200」 근거는 200일선에만 맞음). 등급은 k 하나로 만들고 최근 20봉 구간 안 구멍 수를 따로 적어 보이게 한다.
- **그 밖에 Manager 가 정한 것**: 「한 단계」 = 상한 사다리(90 → 70 → 50) 한 칸, 이미 50% 면 기록만 · k 는 거리와 무관(구멍 하나 = 1) · 오늘 봉만 없는 날은 지금의 낡음 규칙 그대로 · 창 끝 물음에 답이 없으면 그 실행은 걷지 않고 리포트 첫 줄에 적음.
- **한계(지금 트리)**: 이 규칙은 아직 코드에 없다 — r1j 로트가 만든다. 지금 트리(`f4e75cb14` 계열)는 거래일 목록 안의 가운데 구멍을 전부 `index_bar_missing` 판정 불가로 두고, 목록 밖(첫 실행 전)의 구멍은 보지 못한다(§71 한계 3).

### 사람 결정(2026-12-17 16:38) — 하향은 매수 한도에만 · m ≥ 3 예외 · 변이 재실행은 병합 트리에서 한 번(귀속 조건)

원문 · Manager 가 정한 것은 design D10 138.

- **k 3 ~ 9 의 하향으로 보유분을 팔지 않는다**(사람: 「데이터 결함이 강제 매도가 된다. 그건 손실을 막는 규칙이 아니라 손실을 만드는 규칙이다」). 새 매수 한도만 낮추고, 노출이 하향된 상한을 넘는 날은 「보유 초과 · 매도 안 함 · 사유: 자료 구멍 k」 로 기록 · 리포트에 남긴다(사건 글자 `gap_cap_excess_held`, 주문 0).
- **20일선 쪽에 등급을 새로 만들지 않는다.** 최근 20봉 안 구멍 수 m 은 리포트에 적기만 하되, **m ≥ 3 이면 k 와 무관하게 그 시장 새 매수 0**(`index_recent_gaps_over_limit`). 숫자 3 은 사람이 정했다.
- **구현자 변이 86 의 재실행은 병합 트리에서 한 번** — 생존이 나오면 각 로트 끝에서 다시 돌려 어느 트리에서 죽는지 밝힌 뒤 보고하고, 귀속이 갈리기 전에는 병합 완료로 적지 않는다.
- 「거부하면 stdout 에 안 쓴다」 가 시험으로 고정됐는지 `report` 로트 결과 표에 한 줄로 적는다(사람 지시).

### 사람 결정(2026-12-17 21:00) — Q6 은 시험 전용으로, 변이 판의 디스크 문턱을 하네스 규칙으로

원문 · Manager 가 정한 것은 design D10 139.

- **Q6**(Manager 독립 변이 — `report` 가 리포트 쓰기 오류를 버려도 어느 시험도 못 잡음; 로트 전 `f4e75cb14` 에서도 생존한 기존 빈 자리)을 **시험 전용**으로 닫는다. 단언 넷: rc ≠ 0 · 오류 문구에 무엇이 실패했는지 · 성공 문구 없음 · 쓰기 실패를 인위적으로 만들어 잼(정적 검사 금지). 로트 r1i8, `report` 로트 브랜치.
- **디스크 문턱**(사람: 「디스크 때문에 실패한 변이를 「CAUGHT」로 읽는다 — 가장 위험한 오독이다」): 변이 20개 이상인 판은 여유 20 GB 미만이면 시작하지 않고, 시작 · 끝 · 10개마다 여유를 찍고, 대조군 실패의 무효 사유에 디스크 수치를 적는다. 하네스 `main()` 한 곳에 넣는다.
- **무효 판(2026-12-17 17:12 ~ 19:24, 병합 트리 `8f04b9cdc` 구현자 변이 86)**: 뒤쪽 27개 빌드 실패 · 끝 대조군 실패. 끝난 직후 홈 디스크 여유 33 MB · go 빌드 캐시 141 GB. 앞쪽 CAUGHT 61 은 채택하지 않았다(사람: 「영향 시점을 모르면 부분 채택은 더 위험하다」).
- 병합 트리 전건 · Manager 변이의 수치는 변이 재실행이 끝난 판의 수치로 다시 확인한다. 두 로트 병합 · push 는 그 뒤.

### 사람 결정(2026-12-17 21:58) — 쓰기 실패 문구는 생산 그대로 · 한계와 후속 후보 · 판별 전용 캐시

원문 · Manager 가 정한 것은 design D10 140.

- **쓰기 실패 문구에 낱말을 더하지 않는다**(생산 0줄 유지). 조건 2 는 「stderr 한 줄이 `write <경로>: ` 로 시작하고 그 경로가 실제 목적지」 로 다시 못 박혔다 — 시험은 경로를 단언하고 낱말을 단언하지 않는다. stdout 이 목적지면 `/dev/stdout` 이 찍히는 것이 정직한 표기다.
- **변이 하네스는 판마다 전용 캐시 폴더**를 쓰고 끝나면 지운다(이름에 트리 SHA + 시작 시각, 정상 종료 · 실패 · 중단 모두에서 정리 · 남으면 다음 판이 지움, 여유는 그 폴더의 드라이브 기준으로도). 로트 r1i9.

#### 한계 — `report` 의 쓰기 실패 동작

- **문서화된 실패 동작(rc 1 · stderr 한 줄 `write <경로>: <사유>`)은 일반 파일 목적지에 한한다.** stdout 이 닫힌 파이프면 Go 런타임이 SIGPIPE 로 프로세스를 바로 끝내 rc 1 · 오류 한 줄이 나오지 않는다. 그 길은 재지 않았고(사람: 「재지 않은 길이니 지금 규칙을 그쪽에 적용하지 마라」), `TestR1iReportWriteFailureIsFailure` 도 일반 파일 목적지만 잰다.
- **쓰다 끊기면 잘린 리포트 앞부분이 목적지에 남는다.** rc 1 로 알릴 뿐 지우지 않는다. 지금 고치지 않는다(temp + rename 은 생산 변경 — 판 올림 뒤 로트).
- **그 리포트를 뒤에서 다시 읽는 경로는 찾은 범위 안에서 없다**(design D10 140 (나) — 도구 생산 코드의 파일 읽기 자리 17곳 · 저장소 안에서 이 도구를 언급하는 문서 둘 · 런북의 `report` 줄 다섯). 보지 않은 범위: 저장소 밖(사람의 스크립트 · 예약 작업 · 참조 구현). 막을 경로가 없어 기록만 한다.
- **변이 판의 디스크 최솟값은 변이와 변이 사이에서만 잰다.** 시험 도중 찼다가 풀린 것은 못 본다(사람이 받아들인 한계). 판 시작 · 끝 여유는 계속 남긴다.

#### 후속 후보(a233 의 이 로트들 밖 — 판 올림 뒤)

- 닫힌 파이프에서의 `report` 종료 동작(SIGPIPE — rc · 오류 줄이 문서와 다름).
- 리포트 쓰기를 temp + rename 으로(끊겨도 잘린 리포트가 목적지에 남지 않게).


## 72. r1i 병합 — report 진입 조건(r1i6) · 시험 전용 생존 닫기(r1i7) · 리포트 쓰기 실패 시험 · 디스크 문턱(r1i8) · 판별 전용 캐시(r1i9) (2026-12-17 ~ 18, 기능 브랜치 → `9223ea6d7`)

**「지적 0건」 은 「결함 0건」 이 아니다.** 아래는 변이와 시험이 고정한 범위만 말한다.

- 기능 브랜치에 들어간 커밋: `0a9a66d12`(r1i 병합 — `4afa46f81` = report 끝 `dc6d517b2` + 시험 전용 끝 `9ebb54b5c`) · `9223ea6d7`(r1i9 `56dc438f3` 병합). 측정한 커밋을 그대로 fast-forward 로 올렸다.
- **잰 트리가 실제 병합 트리와 달랐던 일**: 처음 잰 `4afa46f81` 은 r1h 끝(`50c480190`)에서 갈라져 기능 브랜치의 r1h2 시험(`6da69c30b` — 시험 파일 셋 · 생산 주석)이 없었다. 그래서 실제로 올릴 트리 `9223ea6d7` 를 로컬에 만들어 처음부터 다시 쟀다. 생산 토큰 해시는 `d7ed8e757` 과 같다(58 파일 · 115890).
- **무효 판 하나**(design D10 139 (바)): `8f04b9cdc` 의 첫 구현자 변이 판 — 홈 디스크 여유 33 MB. 일부도 채택하지 않았다.
- **세션 끊김**(2026-12-17 23:24, VS Code 확장 호스트 종료): 도는 판 둘이 죽었다. 끝 대조군이 없어 부분 결과는 버렸고, 이후 판은 사용자 서비스 단위(`systemd-run --user`)로 돌렸다. 이 끊김이 r1i9 하네스의 정리 버그(끊긴 stdout 에 찍다가 캐시를 안 지움)를 드러냈고 r1i9 가 고쳤다(`cbea991e2`).

| 판(최종 트리 `9223ea6d7`) | 결과 | 대조군 · 원본 sha256 |
|---|---|---|
| 도구 시험 전건 · `go vet` · `gofmt -l` | 878 / 0(하위 689 / 0) · rc 0 · 빈 출력 | — |
| 구현자 변이 91(r1i · P18 ~ P22 포함) | CAUGHT 88 · 빌드 실패 3(R12 · R13 · P01 — 빌드되는 꼴 R12b · R13b · P01b 는 CAUGHT) · 생존 0 · 지정 시험 밖 0 · panic 0 | 앞뒤 통과 · 불변 |
| Manager 독립 변이 19(r1i) | 19 / 19 | 앞뒤 통과 · 불변 |
| Manager 독립 변이 18(r1i6 13 + 쓰기 실패 축 Q21 · Q22 · Q24 · Q25 · Q26) | 18 / 18 — Q6 은 `TestR1iReportWriteFailureIsFailure` 에 잡힘 | 앞뒤 통과 · 불변 |
| r1h 구현자 변이 28 · r1h Manager 23(r1h2 시험이 이 트리에 들어왔으므로) | 28 / 28 · 23 / 23 | 앞뒤 통과 · 불변 |
| 디스크 여유 최저(판별 전용 캐시 드라이브 · 임시 · 루트) | 330.4 / 134.4 / 330.4 GB | — |

- 원문: `analysis/mutation/r1i-final/`(f1 · f2 = 최종 트리, m4 ~ m7 = `4afa46f81` 중간 판).
- **저장소 전체 시험(2026-12-18, 기능 브랜치 끝 `ea78820bb` — 사람 지시 2026-12-17 21:00 「병합 트리 순서에서 한 번」)**:
  - `go test ./...`(Manager 가 `-timeout` 을 빠뜨려 Go 기본 10분으로 돎): 120 패키지 ok · 실패 셋 — `internal/accountbudgetruntime` `TestA166WiringCensusBaseline`(「callsite inventory count changed: got 128 expected 120」) · `internal/app/engine` · `internal/journal` 시간 초과(10m0s).
  - 시간 초과 둘은 저장소 표준 제한(Makefile `test` 의 `-timeout 30m`)으로 다시 돌려 **둘 다 ok**(engine 1013초 · journal 1079초 — 구현자 두 명이 같은 기계에서 돌던 때). Manager 의 측정 실수였다.
  - census 실패는 **새 문제가 아님**: main `4e3b1a41d` 에서는 같은 시험이 통과하고 이 트리에서만 실패한다. design D10(L1 앞 게이트 기록)에 이미 「a166 census 128 대 120(a233 도구의 호출 모양 8곳 — 종결 전 처분)」 으로 적힌 항목이다. 이 도구의 새 자리: `official.go` 187 `official.New` · `disclosure_cache.go` 104 · `source_record.go` 87 `RoundTrip` · `disclosure_http.go` 170 `Do` 등(분류는 종결 전, `tools/` 밖 파일이라 사람 보고 뒤).
  - `make test-seams` rc 2 — 실패는 같은 census 하나. `make lint` rc 0. `openspec validate --strict` 통과.
- 아직: census 8곳 분류(종결 전) · r1j 로트 · 판 올림 · `make gate`(최종 트리).

## 73. r1j · r1j2 병합 — 첫 실행 창 확인 · 구멍 수 등급(D10 135 ~ 140) · 리포트 문구 둘 수리(D10 141) — Manager 독립 검증(2026-12-19 ~ 20, 기능 브랜치 → `d2c3bb433`)

**「지적 0건」 은 「결함 0건」 이 아니다.** 아래는 변이와 시험이 고정한 범위만 말한다.

- 기능 브랜치에 들어간 커밋: `d2c3bb433`(일반 병합 — r1j 끝 `20ba80eec` 위에 쌓인 r1j2 끝 `4e3a0ee5b`). 잰 트리는 `4e3a0ee5b` 이고, 병합 트리는 거기에 기능 브랜치의 기록 커밋 하나(`429111de2` — review §72 · 로그)가 더해진 것이다. 병합 트리에서 다시 잰 값은 아래 표 마지막 두 줄.
- **Manager 가 코드에서 찾아 수리시킨 것(r1j2, design D10 141)**: 둘 다 리포트 · 기록 문구이고 주문 · 판정에는 닿지 않는다.
  - 「보유 초과 · 매도 안 함」(`gap_cap_excess_held`)이 상한이 이미 사다리 맨 아래(0.50)인 날에도 적혔다 — 구멍이 내린 것이 없는데 「사유: 자료 구멍」 으로 읽힘. 이제 하향된 상한이 하향 전보다 낮을 때만 적는다(`regime_cap.go`).
  - 구멍 줄 「지금」 이유가 판정 불가 단계에서도 k 등급 문장(「정상 계산」 · 「매수 상한 한 칸 아래」)이었다 — 실제는 새 매수 0. 이제 `새 매수 0 — 국면 판정 불가(<사유>)` 로 적는다(`report_r1j.go`).
  - r1j 에서 1 이던 단언 하나가 0 으로 바뀌었다: 중립 → 방어 정정 매도 회차의 「보유 초과」 줄(방어 0.50 은 바닥). 공격 → 중립 회차(0.70 → 0.50)는 한 줄 그대로다.
- **주문 · 판정 경로**: 구멍 등급 · 판정 순서 · 하향이 `placeBuy` 한 곳에만 걸림은 D10 137 · 138 과 같았다. 결함은 찾지 못했다(찾지 못한 것이지 없다는 뜻이 아님).
- **무효 판 둘**(일부도 채택하지 않음):
  - 시험 전건 첫 실행(`20ba80eec`): Manager 가 `GOFLAGS=-trimpath` 를 붙여 소스 경로를 읽는 시험 30건이 「no such file or directory」 로 실패. 코드 결함 아님 — `-trimpath` 없이 다시 돌림.
  - 최종 트리 Manager 변이 첫 시도: 사용자 서비스 단위에 `PATH` 를 안 넘겨 하네스가 「자식 go 가 전용 캐시를 안 씀 — stop」 으로 변이 0개에서 멈춤. `PATH` 를 넘겨 다시 돌림.
- Manager 가 스스로 멈춘 판 하나: `20ba80eec` 의 변이 첫 실행을 시한 10분짜리 백그라운드 셸로 띄워 곧 멈췄다(결과 0, 잔여 0 확인). 이후 판은 사용자 서비스 단위(`systemd-run --user`, MemoryMax 6G)로 돌렸다.

| 판 | 결과 | 대조군 · 원본 sha256 |
|---|---|---|
| r1j 끝 `20ba80eec` — 도구 시험 전건 · `go vet` · `gofmt -l` | 901 / 0(하위 725 / 0) · rc 0 · 빈 출력 | — |
| r1j 생산 토큰 해시 `19e91ee17` ↔ `20ba80eec` | 같음(60 파일 · 118884) — 뒤 커밋은 시험 · 기록뿐 | — |
| r1j 구현자 변이 161(구현자 측정 — Manager 는 다시 돌리지 않음) | CAUGHT 155 · 빌드 실패 3 · 지정 시험 밖 2(V01 · V03) · panic 1(J57 — 시험 문구 수리 `6cf6eb313` 뒤 판 2 에서 CAUGHT) · 생존 0 | 구현자 기록 `analysis/mutation/r1j-mutations.txt` |
| Manager 독립 변이 20(`20ba80eec`, 2026-12-19 23:23 ~ 2026-12-20 00:11) | 잡힘 16 · 생존 3(Q02 · Q08 · Q17) · 동등 1(Q04) | 앞뒤 통과 · `596ba91a…` 불변 |
| 최종 `4e3a0ee5b` — 도구 시험 전건 · `go vet` · `gofmt -l` | 904 / 0(하위 725 / 0 · 90.1 s) · rc 0 · 빈 출력 | — |
| 최종 생산 토큰 해시 `20ba80eec` ↔ `4e3a0ee5b` | 다름 — 파일 2(`regime_cap.go` · `report_r1j.go`, 118884 → 118913). `93c2aa19e` ↔ `4e3a0ee5b` 는 같음 | — |
| r1j2 구현자 변이 23(구현자 측정, 트리 `b43adf3b0`) | CAUGHT 23 · 생존 0 | 구현자 기록 `analysis/mutation/r1j2-mutations.txt` |
| Manager 독립 변이 20(최종 `4e3a0ee5b`, 2026-12-20 00:56 ~ 01:30) | 잡힘 19 · 생존 0 · 동등 1(Q04) | 앞뒤 통과 · `7bb814a6…` 불변 |
| 디스크 여유 최저(판별 전용 캐시 드라이브 · 임시 · 루트) | 330.3 / 178.2 / 330.3 GB(첫 판) · 330.4 / 178.6 / 330.4 GB(최종 판) | — |
| 병합 트리 `d2c3bb433` — 도구 시험 전건 | 904 / 0(하위 725 / 0 · 87.3 s) · `go vet` rc 0 · `gofmt -l` 빈 출력 | — |
| 병합 트리 생산 토큰 해시 `4e3a0ee5b` ↔ `d2c3bb433` | 같음(60 파일 · 118913) — tree `ec7d8fc9…` 는 병합 전 `git merge-tree` 결과와 같음 | — |

- **생존 셋의 처분**: 셋 다 생산 코드를 고치지 않고 시험으로 닫았다(최종 판에서 각각 그 시험이 잡음).
  - Q02(걷기가 정규장 창이 깨진 달력 응답을 영업일로 받아들임) → `TestR1jWindowStopsOnBrokenSession`.
  - Q08(다른 제약이 묶은 매수를 `gap_regime_cap` 으로 적음) → `TestR1jDowngradeOtherBindingKeepsReason`. 이 사유 글자는 5.2 계측의 「하향된 매수 건수」 를 세는 근거다(D10 137 (차)).
  - Q17(창 밖 날까지 구멍으로 적음) → `TestR1jWindowChainSkipsW0`. 판정에는 닿지 않는 자리다 — `RegimeAt` 은 창 200봉 안의 날만 세고(`indexBarDefects(win, days)`), 다음 실행이 `g < w0` 인 날을 지운다. 닿는 곳은 그 실행의 입력 기록 `calendar_window_gaps` 와 진행 줄 「구멍 N」 둘이고, 달력 사슬이 W0 을 건너뛸 때만이다.
- **동등 하나(Q04)**: `windowCall` 의 `|| res.Reason == officialReasonCallCap` 삭제. 그 사유는 `blocked()` 만 내는데(`official.go` 123 ~ 124행) `windowCall` 이 부르기 직전에 `capped()` 를 먼저 보고 멈추므로 닿지 않는다. 이 판정이 기대는 사전 확인은 구현자 변이 MQ24(`case s.a.capped()` 삭제)가 `TestR1jWindowStopsAndResumes` 에 잡혀 고정돼 있다. 방어 코드로 두고 고치지 않는다.
- **지정 시험 밖 둘(V01 · V03)**: 지정한 `TestR1iChainHoleIsIndexBarMissingOnRun` 은 못 잡지만 다른 시험 8개가 잡는다. 생존이 아니므로 그대로 둔다(지정 시험을 고치지 않음).
- **한계 셋(D10 141 (다) — 고치지 않음, 시험에 글자로 고정)**: ⓐ 리포트의 등급별 날 수는 k 로만 센다(다른 사유로 판정 불가인 날도 k 등급 칸에 들어감). ⓑ 방어 50% 에서 k 3 ~ 9 문장은 「0.50 → 0.50」 그대로다. ⓒ 창 끝 물음 첫 줄은 마지막 단계가 「답하지 않음」 일 때만 나온다 — US 가 체결 단계만 쓰고 끝난 뒤에는 빠진다.
- **회귀 시험 선정(저장소 규칙 — 통합 리팩토링 가이드 3 · 9 · 11절)**: 바뀐 것은 오프라인 비교 도구의 Go 두 파일 11줄(r1j2)과 r1j 14 파일이다. 실행: 도구 패키지 시험 전건 · `go vet` · `gofmt -l` · 생산 토큰 해시 · 독립 변이. **실행하지 않음**: 경합 검사(`-race`) · 벤치마크(동시성 · 성능을 바꾸는 줄 없음) · 저장소 전체 시험 · `make gate` · `make sdd-check`(이 작업에서 요청 없음) · 실 API 호출(5.2 사람 승인 전).
- 리뷰: r1j 는 구현자 gstack 자기 리뷰 1회(`analysis/measurements/r1j-self-review.txt` — CRITICAL 0 · INFO 5). r1j2 는 문구 두 자리의 작은 수리라 리뷰 not-applicable(사용자 지시 2026-12-19 「간단한 건 리뷰 할 필요 없음」) — Manager 가 diff 를 읽고 변이로 검증했다.
- 원문: `analysis/mutation/r1j-mgr-mutations.txt`(Manager 두 판 전체 출력) · 하네스 `analysis/harness/r1j_mgr_mutation/mutate.py`.
- 아직: census 8곳 분류(종결 전) · 판 올림 · 저장소 전체 시험(병합 트리) · `make gate`(최종 트리) · 4.1 ~ 4.4 리뷰 · 5.x 사람 승인 항목.

## 74. r1k · r1k2 병합 — 규칙 거울 판 올림 `2026-12-15` → `2026-12-20`(D10 132 (아) · D10 133 (타)) · 「다른 판」 판정을 고정하는 시험 — Manager 독립 검증(2026-12-20, 기능 브랜치 → `e137c3c3d`)

**「지적 0건」 은 「결함 0건」 이 아니다.** 아래는 변이와 시험이 고정한 범위만 말한다.

- 기능 브랜치에 들어간 커밋: `a38918098`(일반 병합 — r1k 끝 `3ea132b40`) · `e137c3c3d`(일반 병합 — r1k2 끝 `27fa5ed09`). 두 브랜치는 `a92f4b010`(r1k 코드 끝)에서 갈라졌고 겹치는 파일이 없다. 잰 트리는 `a92f4b010`(판 올림) · `27fa5ed09`(판 올림 + 새 시험)이고, 병합 트리에서 다시 잰 값은 아래 표 마지막 두 줄.
- **판 올림이 바꾼 것**(`2f9927e29..a92f4b010`, 5 파일): `rules_dump.go` 의 `const rulesMirrorEdition` 한 줄과 주석 2줄 · 새 파일 `rules/rules-2026-12-20.json`(sha256 `f280bc9d4fb2dc3e839e47df18219b421d3367f1a8818887f917777acc47e00d`) · `r1f_editions_test.go` 의 지난 판 표에 12-15 한 줄 · 리포트 골든 `testdata/a233-lot1b-report-golden.txt` 의 판 줄 한 줄 · `docs/a233-rules-editions.md` 판 표 한 줄과 절차 줄. 거울 키 · 값은 그대로다 — 12-15 파일과 12-20 파일의 diff 는 「판」 · 「version」 두 줄뿐이고, `rules-dump` 출력의 sha256 이 새 파일과 같다. 옛 파일 셋(12-13 · 12-14 · 12-15)의 sha256 은 그대로다. 판 글자는 오늘 날짜 관례로 Manager 가 정했다.
- **판을 올린 까닭**: 12-15 판 뒤로 판정을 바꾸는 코드(r1h 일봉 가드 · r1i 검증 진입 조건과 달력 사슬 · r1j 창 확인과 구멍 수 등급)가 들어왔다. `run` 의 검증 진입 조건은 갈린 단계에 찍힌 판이 지금 판과 같으면 손상, 다르면 다른 판으로 가르므로(`verify_gate.go` `otherEditionTail`), 판 글자를 안 올리면 옛 코드로 만든 단계가 「손상」 으로 읽힌다(D10 132 (아)).
- **Manager 독립 변이가 찾은 생존 둘(Q6 · Q7)과 처분**: 「다른 판」 판정 `*was == *cur` 를 판 글자만 견주게(Q6) · sha 만 견주게(Q7) 바꾸어도 시험이 전부 통과했다. 기존 픽스처가 「둘 다 다름」 과 「둘 다 같음」 뿐이었기 때문이다. 판 올림이 만든 구멍이 아니라 r1i 때부터 있던 것이다. 닿는 곳은 `run` 이 멈출 때의 사유 글자(`state_other_edition` ↔ `state_mismatch` · `state_unreadable`)이고 매매 판정에는 닿지 않는다. 생산 코드를 고치지 않고 시험 전용 로트 r1k2 로 닫았다: `r1k2_edition_compare_test.go` 의 `TestR1k2EditionComparesBothParts`(한쪽만 같은 픽스처 둘 · 실제 판 × 두 길(다시 계산 실패 · 바이트 다름) × run / verify, 사유를 글자 그대로 단언). 재실행에서 Q6 · Q7 을 그 시험이 잡았다.
- **구현자 기록이 「재지 못함」 으로 남긴 칸 하나를 Manager 가 쟀다**: `r1_mutation` 의 W01 · W02(표류 시험의 비교를 약하게 + 파일 값 한 글자)는 12-13 파일을 고치는데, 그 파일이 이제 지난 판이라 약하게 한 비교가 보지 않는다(잡은 것은 지난 판 보존 시험뿐). 지금 판 파일(12-20) 값을 고치는 꼴 Q10 · Q11 을 Manager 하네스에 더해 쟀다 — 둘 다 `TestRulesFileMatchesCode` · `TestRulesStampMatchesMirrorFile` 이 잡았다.
- **무효 판 하나**(일부도 채택하지 않음): 구현자 A/B 첫 판 — 옛 쪽에서 `TestR1iReportDrawReadsNoDisk` 가 계측 변수 때문에 실패. 그 시험을 양쪽에서 빼고 다시 돌린 판을 채택했다(`analysis/measurements/r1k-ab.txt`, r1j A/B 와 같은 처분).
- **Manager 쪽 잘못 둘**(결과에 닿지 않음 — 적어 둠):
  - Manager 하네스 첫 `--dry` 가 `SyntaxError` 로 멈췄다. 사본 접두를 길이가 다른 글자로 바꾸는 일을, 틀에서 변이 목록을 자르는 자리를 구한 **뒤에** 해서 자르는 자리가 6자 어긋났다. 바꾸기를 앞으로 옮겨 고쳤다(변이 0개에서 멈춤 — 판 아님).
  - 마무리 브리프에 구현자 변이 열두 묶음을 「148개 · CAUGHT 136」 으로 적었는데 원문의 결과 줄은 152개 · CAUGHT 줄 140(panic 인 C01 을 빼면 단언 139)이다. Manager 가 잘못 더했다. 아래 표는 원문을 센 값이다.
- **절차 메모**: 판 올림 구현자가 변이 열두 묶음을 끝낸 뒤 기록 · 커밋 전에 멈췄다. 남은 일(빌드 실패 변이의 새 꼴 · 빠진 `r1_mutation` 묶음 · 기록 파일 · 커밋 · push)은 새 Opus 구현자가 시작 단언(HEAD · 추적 안 된 파일 목록 · 도는 변이 0)을 확인한 뒤 이어서 했다. 코드 커밋 셋(`b233ee323` · `af1e7fefb` · `a92f4b010`)은 앞 구현자, 기록 커밋 `3ea132b40` 은 뒤 구현자의 것이다.

| 판 | 결과 | 대조군 · 원본 sha256 |
|---|---|---|
| r1k 코드 끝 `a92f4b010` — 도구 시험 전건 · `go vet` · `gofmt -l`(Manager, 10:12) | 904 / 0(하위 725 / 0) · rc 0 · 빈 출력. 구현자가 14:10 에 다시 잰 값도 같음(`analysis/measurements/r1k-tests.txt`) | — |
| 생산 토큰 해시 `2f9927e29` ↔ `a92f4b010` | 다름 — 파일 2(`rules_dump.go` · 새 `rules/rules-2026-12-20.json`). 생산 .go 60 파일 · 토큰 118913 은 같음(상수 글자와 주석만) | — |
| 생산 토큰 해시 `a92f4b010` ↔ `3ea132b40`(기록 커밋) | 같음 — 커밋에 든 11 파일은 전부 `analysis` 아래 | — |
| 구현자 A/B `2f9927e29` ↔ `a92f4b010`(구현자 측정) | 단계 3,261 · 리포트 235 · BAD 0. 다른 것은 inputs 의 판 도장(661) · 리포트의 판 표시(43)뿐, 순번이 섞인 14 는 다중집합 동일 | `analysis/measurements/r1k-ab.txt` |
| 구현자 변이 열네 판 177(구현자 측정 — Manager 는 기록 원문의 결과 줄을 다시 셈) | 단언 CAUGHT 163 · 지정 시험 밖 시험이 잡음 3(N1 · E8 · M10) · 미적용 8 · 빌드 실패 1(O01) · panic 만 2(C01 · G15) · 생존 0 | 열네 판 모두 앞뒤 통과 · `f5bf12d0…` 불변 · rc 0 · 디스크 여유 최저 328.3 GB |
| Manager 독립 변이 판 1 — 9개(`a92f4b010`, 10:13 ~ 10:35) | 잡힘 7 · **생존 2(Q6 · Q7)** | 앞뒤 통과 · `f5bf12d0…` 불변 |
| r1k2 끝 `27fa5ed09` — 도구 시험 전건 · `go vet` · `gofmt -l` | 905 / 0(하위 735 / 0) · rc 0 · 빈 출력 | — |
| 생산 토큰 해시 `a92f4b010` ↔ `27fa5ed09` | 같음(60 파일 · 118913) — r1k2 는 시험 1 파일 · `analysis` 6 파일 추가뿐 | — |
| r1k2 구현자 변이 9(구현자 측정) | CAUGHT 9 · 생존 0 | 구현자 기록 `analysis/measurements/r1k2-mutation.txt` |
| Manager 독립 변이 판 2 — 9개(`27fa5ed09`, 11:15 ~ 11:47) | 잡힘 9 · 생존 0 | 앞뒤 통과 · `fe8c5710…` 불변 |
| Manager 독립 변이 판 3 — Q10 · Q11(`27fa5ed09`, 14:16 ~ 14:23) | 잡힘 2 · 생존 0 | 앞뒤 통과 · `fe8c5710…` 불변 |
| 디스크 여유 최저(판별 전용 캐시 드라이브 · 임시 · 루트) | 판 1 · 2: 328.4 / 177.1 / 328.4 GB · 판 3: 329.6 / 177.3 / 329.6 GB | — |
| 병합 트리 `e137c3c3d` — 도구 시험 전건 | 905 / 0(하위 735 / 0 · 95.2 s) · `go vet` rc 0 · `gofmt -l` 빈 출력(Manager 14:44 ~ 14:45 — 구현자가 push 전에 잰 값도 같음) | — |
| 병합 트리 생산 토큰 해시 `27fa5ed09` ↔ `e137c3c3d` | 같음(60 파일 · 118913) — tree `c02b0fa1…` 는 두 브랜치 끝을 `git merge-tree` 로 합친 결과와 같음 | — |

- **잡힘이 아닌 구현자 변이 14개의 처분**(원문 `analysis/mutation/r1k-mutations.txt` 의 처분 표와 대조함):
  - 미적용 8 — 앵커가 옛 판 글자이거나(E1 · E7 · M3 · M4 · R6) r1i 가 코드를 옮겼기 때문이다(S06 · V01 · V02). 새 꼴 N1 · N3 · N5 · N6 · S06n · V01n · V02n 을 같은 로트에서 쟀고 전부 시험이 잡았다(N1 은 아래).
  - 지정 시험 밖 3 — N1(판 글자를 12-15 로 되돌림): 12-15 파일이 코드 출력과 같은 바이트라 표류 시험은 통과하고, `TestRulesPastEditionFilesKept` 가 「지금 판이 지난 판 표에 있음」 으로, 리포트 골든 시험이 판 줄로 잡는다. 표류 시험이 못 보는 되돌림을 판 올림 절차 ④ · ⑤(골든 판 줄 · 앞 판을 표에 더함)가 잡는다는 뜻이다. E8 · M10: 옛 꼴이 고치는 12-15 파일이 이제 지난 판이다 — 새 꼴 N4 · N9 가 지정 시험에 잡혔다.
  - 빌드 실패 1 — O01(판 만들기를 클라이언트를 연 뒤로 옮김): r1i 뒤로 `verifyState(state, &stamp)` 가 옮긴 선언보다 앞에 와서 컴파일되지 않는다. 컴파일되는 새 꼴 O01n 을 재서 `TestR1PinRunStampErrorStopsBeforeClients` 가 잡았다(panic 없음).
  - panic 만 2 — C01(nil 역참조) · G15(코드가 일부러 멈추는 자리). panic 없는 같은 뜻 꼴 M11 · M12 · M13 이 잡혔고 가드 자체는 M14 · g1 ~ g4 가 잡는다(review §66 · §68 과 같은 모양).
- **거울에 없는 새 규칙 숫자**(12-15 판 뒤 생산 코드에 생긴 이름 있는 숫자 — `analysis/measurements/r1k-unmirrored-numbers.txt`): `indexGapNormalMax` 2 · `indexGapDowngradeMax` 9 · `indexRecentGapLimit` 3 · `gapCapLadder` 0.9 / 0.7 / 0.5 · `windowTimeLimit` 60초. 이번 판에는 넣지 않았다(새 거울 키 0). 넣을지는 사람에게 묻는다 — 넣으면 거울 키가 늘어 판을 한 번 더 올려야 한다.
- **회귀 시험 선정(저장소 규칙 — 통합 리팩토링 가이드 3 · 9절)**: 바뀐 것은 오프라인 비교 도구의 상수 한 줄 · 거울 파일 · 골든 한 줄 · 시험 파일이다. 실행: 도구 패키지 시험 전건 · `go vet` · `gofmt -l` · 생산 토큰 해시 · 거울 파일 대조 · A/B(구현자) · 변이(구현자 177 + r1k2 9 + Manager 세 판). **실행하지 않음**: 경합 검사(`-race`) · 벤치마크(동시성 · 성능을 바꾸는 줄 없음) · 저장소 전체 시험 · `make gate` · `make sdd-check`(이 작업에서 요청 없음) · 실 API 호출(5.2 사람 승인 전).
- 리뷰: r1k 는 상수 한 줄과 주석, r1k2 는 시험 전용이라 gstack 리뷰 not-applicable(사용자 지시 2026-12-19 「간단한 건 리뷰 할 필요 없음」) — Manager 가 diff 를 읽고 변이로 검증했다. FLM not-applicable: 기존 Go 함수 본문 편집 0(바뀐 것은 패키지 수준 `const` · `var` 표와 새 파일의 새 함수).
- 원문: `analysis/mutation/r1k-mgr-mutations.txt`(Manager 세 판 전체 출력) · 하네스 `analysis/harness/r1k_mgr_mutation/mutate.py` · 구현자 `analysis/mutation/r1k-mutations.txt`.
- 아직: 거울에 없는 숫자를 넣을지(사람 결정) · census 8곳 분류(종결 전) · 저장소 전체 시험(병합 트리) · `make gate`(최종 트리) · 4.1 ~ 4.4 리뷰 · 5.x 사람 승인 항목.

## 75. r1l · r1l2 병합 — 규칙 거울에 숫자 다섯을 넣고 판 `2026-12-20` → `2026-12-20b`(D10 142) · 판 글자 앞부분 관계를 고정하는 시험 — Manager 독립 검증과 저장소 전체 시험(2026-12-20, 기능 브랜치 → `0b98b0e78`)

**「지적 0건」 은 「결함 0건」 이 아니다.** 아래는 변이와 시험이 고정한 범위만 말한다.

- 기능 브랜치에 들어간 커밋: `0b98b0e78`(일반 병합 — 부모 `8792244f4` · `f695d94e4`, 충돌 0, tree `502f2747d` = `git merge-tree` 결과). 브랜치 `feat/a233-r1l-mirror-gap-numbers` 의 커밋 다섯: `f013befbe`(design D10 142) · `59ccebef3`(시험 · 거울 키 · 판 올림) · `87f78eaa0`(기록) — 여기까지 r1l, `30cd39c81`(새 시험 파일 하나) · `f695d94e4`(기록) — r1l2. 병합은 Manager 가 직접 했다(사람 지시 2026-12-20 「별도 지시가 있을 때까지 직접 코딩」 — r1l · r1l2 구현은 그 지시 전이라 Opus 구현자).
- **사람 회신(2026-12-20)의 조건 셋과 충족 근거**:
  1. 「손으로 숫자를 적지 않고 … Go 상수에서 기계적으로 뽑아 `TestRulesFileMatchesCode` 로 검증」 — 새 값 다섯은 전부 선언을 읽는다(`indexGapNormalMax` · `indexGapDowngradeMax` · `indexRecentGapLimit` · `rulesNumList(gapCapLadder)` · `int64(windowTimeLimit / time.Second)`). 리터럴 금지 가드 `TestRulesDumpHasNoRuleLiterals` 의 본문 · 허용 목록은 고치지 않았고 통과한다. 고친 시험 쪽은 패키지 수준 표 셋(`r1MirrorRefs` 여섯 줄 · `rulesNewLeaves` 여섯 잎 · `rulesPastEditions` 한 줄)과 새 시험 파일 둘뿐이다. 회신의 `tools/rules-dump` 는 따로 있는 도구가 아니라 `tools/a233-lane-paper-compare` 의 `rules-dump` 하위 명령이다.
  2. 「60초는 매수 비율이 아니라 … 타임아웃 경계 — 키 맵/표기에서 성격 구분」 — 거울 `rule.regime.window_check.kind` 글 · `docs/a233-rules-editions.md` 판 표 · `analysis/measurements/r1l-key-map.txt` 「성격」 칸 · `rules_dump.go` 주석 네 곳에 「실행 시간 상한 — 매수 비율 · 판정 문턱이 아님」 으로 적혔다. `kind` 는 숫자 없는 글이고 사유 글자만 선언 `ReasonIndexWindowUnverified` 에서 읽는다.
  3. 「판을 한 번 더 올려도 R1m 규칙(판은 입력 해시 밖)이 유지」 — 구현자 A/B(`8792244f4` ↔ `59ccebef3`, 단계 3,297)에서 `accounts.json` 의 `inputs_sha256` 이 같음 939 · 둘 다 빈 값 2,352 · 필드 없음 2 · **다름 0**(판이 찍힌 919 단계에서 판 글자가 바뀌었는데 해시는 같음). 변이로는 구현자 H1 ~ H6(6 / 6)과 Manager P11(입력 해시에 판 글자만 섞음 — `TestR1mInputsHashIgnoresStamp` · `TestR1mVerifyPassesStampOnlyEdit` 가 잡음). A/B 는 구현자 측정이고 Manager 는 기록을 읽었다(다시 돌리지 않음).
- **바뀐 것**(`8792244f4..f695d94e4`): 생산 코드는 `rules_dump.go` 한 파일(판 글자 const · 새 표기 함수 `rulesNumList` · `rule.regime` 묶음 끝에 `index_bar_gaps` 와 `window_check`)과 새 거울 파일 `rules/rules-2026-12-20b.json`(sha256 `58b60f2a0219f93ea5d14e0727e60ea3773f21d069524be720f9274c4670fe62`). 12-20 ↔ 12-20b 파일 diff 는 「판」 · 「version」 두 줄과 새 묶음 둘(그 앞 줄 끝 쉼표)뿐이고, 지난 판 파일 넷(12-13 · 12-14 · 12-15 · 12-20)의 sha256 은 그대로다. 판정 코드(`regime_index_guard.go` · `window_check.go`)와 판 도장 배관 넷(`state.go` · `run_cmd.go` · `verify_gate.go` · `rules_stamp.go`)의 토큰 해시는 같다.
- **Manager 독립 변이가 찾은 생존 하나(P8)와 처분**: 「다른 판」 판정 `*was == *cur` 에 「찍힌 판 글자가 지금 판 글자의 앞부분이면 같은 판」 을 더해도 시험이 전부 통과했다. 지금 코드는 맞다(구조체 값 비교). 다만 `2026-12-20` → `2026-12-20b` 는 앞 판 글자가 새 판 글자의 앞부분인 첫 사례인데, 기존 픽스처는 전혀 다른 글자(`2000-01-01`)와 「글자 같고 sha 다름」 뿐이었다. 닿는 곳은 `run` 이 멈출 때의 사유 글자(`state_other_edition` ↔ 손상 사유)이고 매매 판정에는 닿지 않는다. 생산 코드를 고치지 않고 시험 전용 로트 r1l2 로 닫았다 — `TestR1l2EditionPrefixIsAnotherEdition`(하위 8: 앞부분 · 뒤에 한 글자 더 두 방향 × 두 호출 자리 × run · verify, 판 글자는 `rulesStamp()` 에서 만들어 판을 또 올려도 그대로 잼). 구현자 변이 X1 ~ X4 4 / 4, Manager 판 2 에서 P8 이 그 시험에 잡혔다.
- **구현자가 브리프와 다르게 한 것**(Manager 가 받아들임): ① 표기 함수 `rulesNumList` 신설(사다리를 JSON 수 목록으로 — 기존 `ratio` 는 덤프 금지 호출) — 참조 표에 `{gapCapLadder, rulesNumList}` 로 묶여 표기 함수 바꿔치기도 표가 잡는다 ② 새 시험 `TestR1lWindowTimeLimitWholeSeconds` — 거울이 초 단위로 잘라 적으므로 60.5초면 거울 · 파일이 둘 다 60 이라 표류 시험이 못 본다(구현자 변이 L30 이 이 시험 하나로만 잡힘) ③ `kind` 가 사유 글자를 선언에서 읽음.
- **「거울 전용 키」 표(`rulesMirrorOnlyKeys`)에 새 키 이름을 더하지 않음**(Manager 결정): R1m 의 45 키 · 로트 D 의 키도 더하지 않은 선례와 같고, 파일을 읽는 길은 경로 글자 · `embed` 검사(`TestRulesFileReadByTestsOnly`)가 따로 막는다.
- **무효 판 없음.** Manager 쪽 잘못 없음(하네스 첫 `--dry` 에서 앵커 어긋남 0).

| 판 | 결과 | 대조군 · 원본 sha256 |
|---|---|---|
| r1l 끝 `87f78eaa0` — 도구 시험 전건 · `go vet` · `gofmt -l`(Manager, 19:15 ~ 19:17) | 907 / 0(하위 735 / 0 · 91.7 s) · rc 0 · 빈 출력. 구현자 값(15:37)과 같음(`analysis/measurements/r1l-tests.txt`) | — |
| 생산 토큰 해시 `8792244f4` ↔ `87f78eaa0` | 다름 — 파일 2(`rules_dump.go` · 새 `rules/rules-2026-12-20b.json`). 생산 .go 60 파일 · 토큰 118913 → 119030 | — |
| 거울 출력(`rules-dump`) ↔ 파일 | sha256 같음 `58b60f2a0219…fe62` · 지난 판 파일 넷 불변 | — |
| 구현자 A/B `8792244f4` ↔ `59ccebef3`(구현자 측정) | 단계 3,297 · 리포트 235 · BAD 0. 다른 것은 inputs 의 판 도장(673 + 지어낸 sha 25) · 리포트의 판 표시(43)뿐, 순번이 섞인 10 은 다중집합 동일. `inputs_sha256` 다름 0 | `analysis/measurements/r1l-ab.txt` |
| 구현자 변이 여덟 묶음 118(구현자 측정 — Manager 는 기록 원문의 결과 줄을 다시 셈) | 단언 CAUGHT 107 · 지정 시험 밖 시험이 잡음 5(L13 · L14 · L15 · E8 · M10) · 미적용 5(E1 · E7 · M3 · M4 · R6) · panic 만 1(G15) · 빌드 실패 0 · 생존 0 | 여덟 판 모두 앞뒤 통과 · `9e47d8e7…` 불변 · rc 0 · 디스크 여유 최저 328.3 GB |
| Manager 독립 변이 판 1 — 14개(`87f78eaa0`, 19:19 ~ 19:44) | 잡힘 13 · **생존 1(P8)** | 앞뒤 통과 · `9e47d8e7…` 불변 · rc 0 |
| r1l2 끝 `f695d94e4` — 도구 시험 전건(구현자 19:47) | 908 / 0(하위 743 / 0) · `go vet` rc 0 · `gofmt -l` 빈 출력 · 생산 토큰 해시 `87f78eaa0` ↔ `30cd39c81` 같음 | `analysis/measurements/r1l2-tests.txt` |
| r1l2 구현자 변이 4(구현자 측정) | CAUGHT 4 · 생존 0 | 앞뒤 통과 · `a88f912e…` 불변 · `analysis/mutation/r1l2-mutations.txt` |
| Manager 독립 변이 판 2 — 14개(`f695d94e4`, 20:00 ~ 20:25) | 잡힘 14 · 생존 0(P8 은 `TestR1l2EditionPrefixIsAnotherEdition` 이 잡음) | 앞뒤 통과 · `a88f912e…` 불변 · rc 0 |
| 디스크 여유 최저(판별 전용 캐시 드라이브 · 임시 · 루트) | 판 1: 328.6 / 176.8 / 328.6 GB · 판 2: 328.6 / 175.7 / 328.6 GB | — |
| 병합 트리 `0b98b0e78` — 도구 시험 전건(Manager 20:26 ~ 20:27) | 908 / 0(하위 743 / 0 · 96.7 s) · `go vet` rc 0 · `gofmt -l` 빈 출력 · 거울 출력 sha = 파일 | — |
| 병합 트리 생산 토큰 해시 `f695d94e4` ↔ `0b98b0e78` | 같음(60 파일 · 119030) | — |
| **저장소 전체 시험 `go test -timeout 30m -count=1 ./...`(병합 트리 `0b98b0e78`, 20:28 ~ 20:48 — 사람 회신 2026-12-20)** | rc 1 · ok 122 패키지 · 실패 1 패키지 — `internal/accountbudgetruntime` `TestA166WiringCensusBaseline` 「callsite inventory count changed: got 128 expected 120」 하나. 그 밖 실패 0(`internal/journal` 1173 s · `internal/app/engine` 1089 s — 30분 제한 안) | `analysis/measurements/r1l-full-test.txt` |

- **Manager 변이 14개의 축**(구현자와 다른 축 — 하네스 머리 주석): ① 코드와 거울 파일을 같이 바꿈(표류 시험은 둘이 같아 못 봄): 값 셋(P1 ~ P3) · 묶음 순서(P4) · 넣지 않기로 한 `maxFillDays` 를 묶음에 더함(P5) · `kind` 의 성격 글(P6) · `kind` 의 사유 글자(P7) — 일곱 다 손으로 적은 기대값 시험 `TestR1lMirrorGapNumbers` 가 잡았다 ② 판 글자 `2026-12-20b` 가 앞 판의 뒤 글자라는 점에 기대는 자리: 앞부분이면 같은 판(P8) · 판 글자 모양 검사가 영문자 거절(P9) · 길이 상한 10(P10) ③ 입력 해시에 판 글자를 섞음(P11) ④ 리포트 골든 판 줄 되돌림(P12) ⑤ 표류 시험 비교를 약하게 + 지금 판 파일 값(P13 · P14).
- **잡힘이 아닌 구현자 변이 11개의 처분**(원문 `analysis/mutation/r1l-mutations.txt` 와 대조함):
  - 지정 시험 밖 5 — L13 · L14 · L15(키 빠뜨림 · 키 이름 오타 · 묶음 자리): 구현자 하네스가 need 에 `TestRulesFileKeysMatch1209` 를 넣었는데 그 시험은 저장소 파일만 읽어 코드만 고친 변이에서는 실패할 수 없다(하네스 need 착오). 세 변이 모두 키 ↔ 선언 표 · `TestR1lMirrorGapNumbers` · 표류 시험 · 판 도장 시험 · 골든이 단언으로 잡았고, 파일 쪽 키 집합은 L26 이 잡았다. E8 · M10: 옛 꼴이 고치는 12-15 파일이 이제 지난 판이다 — 새 꼴 N4l · N9l 이 지정 시험에 잡혔다.
  - 미적용 5 — 앵커가 옛 판 글자(E1 · E7 · M3 · M4 는 `2026-12-15`, R6 은 `2026-12-14`). 새 꼴 N1l · N3l · N5l · N6l 이 같은 로트에서 잡혔다.
  - panic 만 1 — G15(코드가 일부러 멈추는 자리). r1k 와 같은 처분 — M12 · M13 · M14 · g1 ~ g4 가 덮는다.
  - 다시 돌리지 않은 묶음: `r1p2` · `r1p3` · `r1i` · `r1i6_mgr`(배관 네 파일의 토큰 해시가 같아 §74 결과를 그대로 둠 — D10 141 (라) 선례). 판 글자와 무관한 꼴 S06n · V01n · V02n · O01n 은 묶음 01 에서 다시 재어 넷 다 잡혔다.
- **저장소 전체 시험의 실패 하나 — a166 census**: 새 문제가 아니다(§72 · design D10 「L1 앞 게이트 기록」). a233 도구의 비시험 소스에 census 가 세는 선택자가 8곳 있고(`sites.json` 120 → 실제 128) 분류가 아직 없다: 주문 예산 필드 `o.Budget` 4(`account.go` `CheckRecords` 1 · `checkOrderShape` 2, `account_day.go` `Account.placeBuy` 1) · 공시 전송 2(`disclosure_cache.go` `discTap.RoundTrip` 의 `t.base.RoundTrip` · `disclosure_http.go` `discClient.get` 의 `c.hc.Do`) · 공식 API 응답 기록 전송 1(`source_record.go` `sourceRecorder.RoundTrip` 의 `r.base.RoundTrip`) · 공식 클라이언트 생성 1(`official.go` `officialOpen` 의 `official.New`). 분류 표는 사람에게 보고했고(2026-12-20), `sites.json` 은 `tools/` 밖 파일이라 답을 받은 뒤 고친다.
- **회귀 시험 선정(저장소 규칙 — 통합 리팩토링 가이드 3 · 9절)**: 바뀐 것은 오프라인 비교 도구의 거울 덤프 한 파일 · 거울 파일 · 골든 한 줄 · 시험 파일이다. 실행: 도구 패키지 시험 전건 · `go vet` · `gofmt -l` · 생산 토큰 해시 · 거울 파일 대조 · A/B(구현자) · 변이(구현자 118 + r1l2 4 + Manager 두 판) · 저장소 전체 시험(사람 회신으로 요청됨). **실행하지 않음**: 태그 시험(`make test-seams`) · Python 시험(`make sdd-test`) · 경합 검사(`-race`) · 벤치마크 · `make gate` · `make sdd-check`(gate 는 리뷰 넷 뒤 최종 트리에서) · 실 API 호출.
- 리뷰: r1l 은 구현자가 gstack `review` 1회(지적 0 — `analysis/measurements/r1l-self-review.txt`, 외부 음성은 돌리지 않음), r1l2 는 시험 전용 · 파일 하나라 not-applicable. FLM: 도구 디렉터리 전체가 이 change 의 새 코드라 not-applicable(design 「FLM · 위험 등급」) — 선례대로 `rulesTree` 의 before / after AST 를 `analysis/ast-evidence/r1l--rulesTree.*.ast.json` 에 남겼다(분기 0 → 0 · return 3 → 3 · 호출 100 → 102).
- 원문: `analysis/mutation/r1l-mgr-mutations.txt`(Manager 두 판 전체 출력) · 하네스 `analysis/harness/r1l_mgr_mutation/mutate.py` · 구현자 `analysis/mutation/r1l-mutations.txt` · `analysis/mutation/r1l2-mutations.txt`.
- 아직: census 8곳 분류(사람 답 뒤 `sites.json`) · 4.1 ~ 4.4 리뷰 · `make gate`(최종 트리) · main 병합 전 최종 표로 승인 요청 · 5.x 사람 승인 항목.

## 76. a166 census 수리 — 도구 자리 8곳 분류 · 안전 장치 함수 모양 10개 고정(D10 143) — Manager 직접 구현과 변이(2026-12-20, 기능 브랜치 `446226969`)

**「지적 0건」 은 「결함 0건」 이 아니다.** 아래는 변이와 시험이 고정한 범위만 말한다.

- 사람 회신(2026-12-20 「census 8곳 분류 확정」)대로 했다. 1 ~ 6번은 표의 제안 분류(`known-data-field` 넷 · `external-data` 둘), 7 · 8번(`officialOpen` 의 `official.New` · `sourceRecorder.RoundTrip`)은 새 분류 `separate-key-readonly-capped` 이고 사유 글은 회신 문장 그대로다. 구현은 Manager 가 직접 했다(사람 지시 2026-12-20 「너가 직접 코딩할것」).
- 커밋 `446226969`(16 파일, 생산 Go 0줄): `sites.json` 120 → 128 · `shapes.json` 90 → 100 · 새 시험 파일 `official_wiring_pin_test.go`(시험 둘) · AST 증거 열 개 · design D10 143 · 하네스 `analysis/harness/census_mutation/`.
- **회신 조건 「7번의 읽기 전용 허용 목록 밖 요청 거절 장치도 누락 없이 시험/고정 대상에 포함되는지 확인」**: `sourceRecorder.RoundTrip` · `sameOrigin` · `officialEndpointName` 셋의 함수 모양을 고정했고, 변이 C07 ~ C11(허용 목록에 경로 추가 · 목록 밖 거절 삭제 · 허용 주소 밖 거절 삭제 · POST 전부 허용 · 기준 주소 없으면 허용) 다섯이 모두 「reviewed function shape changed」 로 잡혔다.
- **census 가 못 보는 자리 셋의 처분**(D10 143): ① 변수 초기값 `runDeps.open` 은 새 시험 `TestOfficialOpenReachedOnlyThroughRecorder` 가 본다(변이 T01 · T09 · T10 — 이 시험 하나만 실패, 시험이 없으면 생존) ② `runCommand` 는 통째로 고정하지 않고 `TestOfficialCallCapComesFromMaxCallsFlag` 와 기존 `TestRunCommandRefusals` 가 본다(T02 · T03 · T08) ③ `blocked()` 를 부르는 네 자리는 고정하지 않고 변이로 쟀다(T04 ~ T07 — 넷 다 기존 동작 시험이 잡음, 아래 표).
- **Manager 쪽 잘못 둘**(둘 다 하네스 — 결과를 부풀리지 않았다): ① 변이 T04 · T06 · T07 의 앵커를 잘못 적어 판 1 에서 미적용(INVALID)이었다. 잡힌 것으로 세지 않고, 앵커를 고쳐 그 셋만 판 2 로 다시 돌렸다 ② 하네스가 `go build` 로 워크트리 루트에 실행 파일을 남겨 판 2 첫 시도가 「워크트리가 깨끗하지 않음」 으로 거절됐다. `-o /dev/null` 로 고치고 그 파일을 지운 뒤 다시 돌렸다. 판 1 의 결과에는 영향이 없다(시작 검사는 판 머리에서만 하고, census 는 `.go` 파일만 읽는다).
- **a166 과제 기록(회신 조건 — 「a166 을 운영에서 켜기 전 선행 항목」)은 아직 커밋하지 못했다.** `openspec/changes/a166-account-shared-rate-limit/tasks.md` 에 4.2.1 을 적었으나, 커밋 훅(a234)이 a166 을 `openspec validate --strict` 로 검사하고 a166 은 내 편집 전부터 경고 3건으로 실패한다(main `4027fc727` 에서 같은 명령 rc 1 — 첫 `##` 앞의 글 · 500자를 넘는 요구사항 둘). `--no-verify` 는 쓰지 않았다. 편집은 워킹 트리에 미커밋으로 남아 있고 패치 내용은 design D10 143 에 적혀 있다 — **사람 결정 대기**.

| 판 | 결과 | 대조군 |
|---|---|---|
| 수리 전 `0b98b0e78` — `TestA166WiringCensusBaseline` | 실패 「callsite inventory count changed: got 128 expected 120」 | — |
| 수리 뒤 `446226969` — `go test -count=1 ./internal/accountbudgetruntime/` | ok(22.99 s) | — |
| 도구 시험 전건(커밋 직전) | 최상위 910 / 0(하위 743 / 0 · 92.5 s) · `go vet` rc 0 · `gofmt -l` 빈 출력 | — |
| 변이 판 1 — 29개(21:44:24 ~ 22:01:52 KST, 분리 워크트리, 메모리 상한 6G) | census 변이 C01 ~ C18 **18 / 18 잡힘** · 음성 대조 N01 통과(기대) · 도구 변이 잡힘 6(T01 · T02 · T03 · T08 · T09 · T10) · 측정 1(T05 — 인증 걸쇠 시험 둘이 잡음, panic 있음) · **미적용 3(T04 · T06 · T07)** | 앞뒤 통과 · rc 0 · 디스크 여유 329.3 → 328.8 GB |
| 변이 판 2 — 미적용 셋 재실행(23:13:52 ~ 23:20:29 KST) | 측정 3 — 전부 잡힘: T04(분봉 읽기) `TestOfficialCallCapIsExact` 등 3 · T06(달력 읽기) `TestOfficialCallCapCountsHTTPAttempts` 등 2(panic 있음) · T07(공통 호출 틀) `TestRunCallCapAsksToRaiseMaxCalls` 1 | 앞뒤 통과 · rc 0 · 328.8 GB |

- 원문: `analysis/mutation/census-mutations.txt`(판 1 · 거절된 시도 · 판 2 그대로).
- 「측정」 변이 넷(T04 ~ T07)의 뜻: 논리 호출 앞의 상한 검사를 지우면 어느 시험이 잡는지 미리 정하지 않고 쟀다. 넷 다 잡혔지만 T05 는 상한 시험이 아니라 인증 걸쇠 시험이 잡았고 T05 · T06 에는 panic 이 섞여 있다 — 「상한 검사 자리 넷이 각각 자기 시험으로 고정됐다」 는 주장은 하지 않는다.
- 회귀 시험 선정(통합 리팩토링 가이드 3 · 9절): 바뀐 것은 census 기준 파일 둘 · 시험 파일 하나 · 문서다. 실행: census 패키지 시험 · 도구 패키지 시험 전건 · `go vet` · `gofmt -l` · 변이 두 판. 저장소 전체 시험은 다시 돌리지 않았다(§75 의 전체 시험에서 실패는 이 census 하나였고 생산 Go 는 그 뒤 0줄 바뀜).
- FLM: 생산 함수 본문 0줄 변경 · 새 시험 파일 — not-applicable. 고정한 열 함수의 AST 열거는 `analysis/ast-evidence/census--*.ast.json`.

## 77. 리뷰 넷(tasks 4.1 ~ 4.4) — 적대 리뷰 셋 · gstack · Manager 독립 검증 · 외부 리뷰 넷째 묶음(2026-12-20, 대상 `446226969`)

**결론: 실행으로 확인한 결함이 하나 있다(감사의견 — 부정된 「적정」 이 통과). 주문 · 쓰기 요청이 나가는 길과 키가 새는 길은 네 리뷰 모두 찾지 못했다. 수리는 하나도 하지 않았다 — 판정 · 기록을 바꾸는 수리는 사람 처분 뒤에 한다(선례 §63 → D10 124 · 125).** 「지적 0건」 은 「결함 0건」 이 아니고, 리뷰어가 「끝까지 읽었다」 고 적은 것을 검증할 방법은 없다.

### 77.1 무엇을 돌렸나

| 리뷰 | 누가 · 어떻게 | 지적 | 원문 |
|---|---|---|---|
| 4.1 별도 적대 리뷰 — 영역 A(외부 호출 · 안전 경계) | Opus 하위 에이전트, 읽기 전용(시험 · 빌드 · 네트워크 미실행), 생산 16 파일 끝까지 | 10(높음 2 · 중간 3 · 낮음 5) | `analysis/measurements/adversarial-review-2026-12-20.txt` |
| 4.1 — 영역 B(장부 · 상태 · 규칙 엔진) | 같음, 25 파일 끝까지 | 5(중간 1 · 낮음 4) | 같은 파일 |
| 4.1 — 영역 C(공시 해석 · 조립 · 리포트) | 같음, 18 파일 끝까지 | 11(차단 1 · 높음 2 · 중간 5 · 낮음 3) | 같은 파일 |
| 4.2 gstack `review`(인라인) | Manager, `cli.go` · `run_cmd.go` · `source_record.go` 전체와 `official.go` 일부를 직접 읽음. 정밀 게이트(`gstack-review-precision gate`)에 실측한 지적 하나를 넣음 | 차단 1(영역 C 1번과 같은 것) · 참고 2(영역 A ② · ⑩ 과 같은 것) | gstack 리뷰 기록(review · edge-case-audit 둘 다 `--finish`) |
| 4.4 외부 리뷰(Codex) 넷째 묶음 | `codex exec --sandbox read-only`, 둘을 나란히: d1 매매 핵심 8 파일(앞선 세 묶음이 지정해 읽히지 않은 것) · d2 나머지 18 파일 | d1 6 · d2 5 | `analysis/measurements/xreview4-codex.txt` |

- gstack 의 외부 음성 단계는 띄우지 않았다 — 같은 HEAD 에서 Codex 넷째 묶음을 따로 돌렸으므로 같은 음성을 두 번 부르지 않았다(면제 사유를 gstack 에 기록).
- 지적 합계 37, 서로 겹치는 것을 묶으면 33 이다(A⑧ = 외부 d2-5 · B4 = 외부 d1-6 · B3 ≈ 외부 d1-2 · C4 ≈ 외부 d2-4).

### 77.2 Manager 독립 검증(4.3)

- 시험 재실행(`446226969`, 2026-12-20 23:20 ~ 23:22 KST): 도구 패키지 최상위 910 / 0(하위 743 / 0 · 96.0 s · stderr 0바이트) · `internal/accountbudgetruntime` ok(24.5 s) · `go vet` rc 0 · `gofmt -l` 빈 출력.
- 의존성 폐포(`go list -deps ./tools/a233-lane-paper-compare` 에서 이 저장소 패키지): `internal/settingmeta` · `exitpolicy` · `version` · `config` · `app/paths` · `clock` · `costs` · `domain` · `accountbudget` · `orderintent` · `redact` · `orderlineage` · `trading` · `official` 열넷과 도구 자신. 금지 목록 `internal/execgw` · `internal/journal` · `internal/flatten` · `internal/manualbuy` 는 0. `orderintent` · `trading` 은 `internal/official` 이 import 해서 폐포에 있고(design 16행 — 사람 결정 4a), 도구 소스가 그 둘의 심볼을 쓰는지는 `static_official_test.go` 의 타입 검사가 본다(허용 목록은 빈 목록).
- **`self-test` 는 돌리지 못했다 — 명령이 아직 배선되지 않았다**(`cli.go:100-101` 「은 아직 배선되지 않음(다음 로트)」, tasks 3.12 미완). 4.3 은 그래서 닫지 않는다.

### 77.3 실행으로 확인한 결함 — 영역 C 1번

- 문장 넷이 감사의견 **통과**로 판정된다: 「적정의견이 아닙니다」 · 「적정의견을 표명하지 않습니다」 · 「적정하지 않음」 · 「재무제표의 적정성에 대하여 의견을 표명하지 않습니다」. 임시 시험으로 `dartAuditClassify` 에 직접 넣어 쟀다(`analysis/measurements/review4-audit-negation-probe.txt` — 넷 다 `outcome=pass`). 손으로 읽은 결론이 아니다.
- 기전: 부정 낱말은 「적」 부터 12자 안의 「아니 · 거절 · 표명할수없」 과 용어 바로 뒤 「아님」 뿐이다(`opendart_audit.go:328 · 666`). 「아닙」 은 「아니」 를 포함하지 않고, 「않 · 없」 은 D10 80 시험 5(「적정의견 강조사항 없음」 은 통과)를 지키려고 일부러 뺐다.
- 방향: 매수 허용 쪽으로 샌다(fail-open). 이 도구가 가장 싫어하는 쪽이다.
- **실제 자료에서의 크기**: 2025 사업보고서 전수 세기(`analysis/measurements/w3cd-real-opinion-census.txt` — 회사 4,024 · 읽음 2,900)에서 당기 의견 칸의 고유 표기는 **넷뿐**이었다(통과 4,744행 고유 1 · 의견거절 169행 고유 1 · 한정 16행 고유 1 · 부적정 1행 고유 1). 위 문장 꼴은 그 4,930행에서 0건이다. 즉 결함은 코드에 있지만 지금까지 본 실제 표기로는 닿지 않는다. 「0」 은 「수집한 4,930행에서 0」 이고 다른 연도 · 분기보고서는 재지 않았다.
- 시험: 이 꼴을 보는 시험은 없다.
- 수리 방향은 사람 결정이다(판정 규칙 변경). 낱말을 더 적는 방식(「아닙 · 표명하지않 · 하지않」)은 금지 목록이라 끝나지 않는다는 선례가 있다(W3c-A5 — 두 판을 버림). Manager 제안: 「적정」 이 통과하려면 **용어 뒤가 허용된 꼴로 끝나야** 하게 바꾼다(끝 · 「의견」 · 구분 기호 · 「강조사항 …」 처럼 실제 자료에서 본 꼴만 통과, 그 밖은 확인 불가). 허용 꼴 목록은 위 전수 세기 표기에서 뽑는다.

### 77.4 지적 전부와 Manager 대조

대조 칸의 말: **실측** = 실행해서 확인 / **코드 확인** = 그 줄을 Manager 가 직접 읽어 리뷰어 글과 맞음 / **미대조** = 그 줄을 직접 읽지 않음(리뷰어 글 그대로) / **도달 불가** = 코드 갈래는 맞지만 생산 경로의 앞 단계가 막음.

| 번호 | 지적(한 줄) | 대조 | Manager 제안 |
|---|---|---|---|
| C1 차단 | 부정된 「적정」 넷이 통과 | 실측(77.3) | 가 — 수리 |
| C2 높음 | EDGAR 가 버린 최신 보고서(fy · fp null · 짝 불일치 · 같은 (fy, 종류)를 두 접수번호가 주장)가 `Notes` 에만 남고 옛 보고서가 최신이 됨 | 코드 확인 — `Notes` 를 읽는 비시험 자리 0(`rg '\.Notes\b'` 는 쓰는 세 줄뿐, `edgar.go:574 · 579 · 594`) | 가 — 수리(버린 것이 판정일 이전 최신이면 결측 사유로) |
| C3 높음 | OpenDART 재무 요청이 `fs_div=CFS` 고정 — 별도재무제표만 내는 회사가 「정기보고서 없음」 | 코드 확인(`opendart.go:338`). OpenDART 가 그런 회사에 무엇을 돌려주는지는 미확인(표본 없음) | 라 — 5.2 실측 뒤 |
| C4 중간 | 국면 판정 불가 날이 리포트 국면 일수 「방어」 로 셈 | 갈래 확인(`report.go:544-549`). 판정 불가 날에 저장되는 국면 값은 직접 보지 않음. 외부 d2-4 와 같은 줄기, D10 141 (다) ⓐ 에 적힌 한계와 겹침 | 다 — 리포트 수리 |
| C5 중간 | 「공시 갱신 못 함」 · 「응답 형식 오류」 줄이 레인 A 점수 기록만 셈(레인 B · 논리 손절 기록 빠짐) | 코드 확인(`report.go:1668-1690` — `laneAScoresOf` 만 돎) | 다 — 리포트 수리 |
| C6 중간 | 감사 판정 불가 머리 줄이 수집 미룸 등을 「사유 기록 없음」 으로 셈 | 갈래 확인(`report_w3cc.go:95-114` — 보고서 없음 · 단계 뒤 접수는 따로 가르고, 그 밖은 사유 코드가 없으면 「코드 없음」) | 다 — 리포트 수리 |
| C7 중간 | KR 「접수일 ≤ 판정일」 판정에 접수번호 앞 8자리를 씀 — 표본에 접수번호 날짜와 `rcept_dt` 가 하루 다른 예가 있음 | 코드 확인(`assemble_lanea.go:318-321` `krFiledBy`). 표본의 날짜 차이는 직접 보지 않음 | 가 — 수리(하루 일찍 본 것으로 치는 방향이라 미래 정보 누수) |
| C8 중간 | 「의견거절: 해당없음」 이 비적정 | 실측(같은 임시 시험 — `nonclean`). 설계대로이고 매수 차단 쪽 | 마 — 기록 |
| C9 낮음 | 국면별 성과 US 행에 B · B-noavg 0.00 | 미대조 | 다 — 리포트 수리 |
| C10 낮음 | 전환사채 필터가 정정 공시를 새 발행결정으로 셈 | 미대조(보수 방향) | 라 |
| C11 낮음 | 발행결정 이름의 띄어쓰기 변형을 못 잡음 | 미대조 | 라 |
| A① 높음 | 토큰 재발급 실패(400 · 429 · 5xx · 전송 오류)는 HTTP 시도로 세지 않고 인증 걸쇠도 401 에만 걸려, 남은 논리 호출마다 자격 POST 가 다시 나감 | 코드 확인(`internal/official/client.go:336-339` — 토큰 실패는 `doRequest` 앞에서 반환 · `official.go:131-139 · 145`) | 가 — 수리(토큰 교환 실패도 그 실행을 멈추는 걸쇠로) |
| A② 높음 | 엔진 키 경계를 디렉터리 경로 비교로만 막음(키 파일 복사 · 파일 단위 심링크는 못 가름) | 코드 확인(앞 구간 — `official.go:168-187`). gstack 인라인도 같은 것을 봄 | 나 — 사람 결정(운영자 실수가 있어야 일어남. 막으려면 키 내용 지문 대조가 필요한데 엔진 설정 폴더를 읽어야 함) |
| A③ 중간 | 공식 API 의 3xx 를 일시 실패가 아닌 것으로 분류 — 단계에 「확인 불가」 로 굳음(공시 쪽은 3xx 를 일시 실패로 봄) | 코드 확인(`official.go:676-680` · 일시 실패 목록 93-96 에 `official_api_3xx` 없음) | 가 — 수리 |
| A④ 중간 | 종목 목록 응답이 빈 배열이면 후보군이 「정상 · 0명」 — US 는 한 거래소가 비면 다른 쪽만으로 상위 500 | 코드 확인(`universe.go:73-90` 에 빈 목록 갈래 없음 · `listed_stocks_reads.go:98-100` 은 null 만 거절). 같은 주 재사용은 직접 보지 않음 | 가 — 수리(빈 목록은 후보군 확인 불가) |
| A⑤ 중간 | 새 시험 `TestOfficialCallCapComesFromMaxCallsFlag` 의 우회(같은 이름 새 변수 선언 · 만든 뒤 필드 대입) | 맞음 — 시험은 대입문 · 증감 · `&` 만 센다(Manager 가 쓴 시험). 지금 코드의 결함은 아님 | 마 — 기록(동작 시험이 T02 · T08 을 같이 잡음) |
| A⑥ 낮음 | 함수 모양 10개 밖의 같은 장치 일부(`blocked()` 호출 자리 넷 등) | 맞음 — D10 143 ③ 이 이미 적은 자리. 변이 T04 ~ T07 로 잼(§76) | 마 — 기록 |
| A⑦ 낮음 | 일시 실패 걸쇠 뒤에도 공식 읽기를 상한까지 계속함 | 코드 확인(`official.go:118-127` `blocked` 가 일시 실패를 안 봄). 기존 시험이 그 동작을 의도로 고정 | 나 — 사람 결정 |
| A⑧ 낮음 | 달력 응답이 비면 「휴장」 으로 분류(사유 `today_date_mismatch`) | 코드 확인(`official.go:625-627`). 외부 d2-5 와 같음. 쓰기는 멈추지만 사유가 틀림 | 가 — 수리(빈 응답은 판정 불가 사유로) |
| A⑨ 낮음 | 공식 자격 파일의 권한(0600)을 검사하지 않음 | 미대조 | 마 — 기록 |
| A⑩ 낮음 | 공시 캐시 경로 검사가 상위 경로의 심링크를 풀지 않음 | 코드 확인(앞 구간 — 함수 주석에 적혀 있음) | 마 — runbook 한계에 추가 |
| B1 중간 | 국면 판정 불가 날에도 보유 종목의 추가 매수(레인 B 레그 2 · 3 · 물타기, 레인 A 역배열 2 · 3차)가 나감 | 코드 확인(`laneb.go:217-250` 에 `c.unjudged` 검사 없음 · 262 는 신규만, `lanea.go:365-379` · 389). 사람 원문(design 1595행 「판정 불가의 뜻은 **매수 금지**다 … 모르면 안 산다」)과 Manager 해석(1604행 · 279행 「새 포지션 없음」)이 다름 | 나 — 사람 결정(넓은 읽기가 맞으면 Manager 해석이 틀린 것) |
| B2 낮음 | 익절 체결가가 갭 상승 시가를 무시하고 목표가로 고정(손절은 시가 반영) | 미대조. 설계에 익절 갭 규칙이 없음 | 라 |
| B3 낮음 | 보유 종목 분봉이 빈 배열이거나 거래량 0 봉뿐이면 판정 불가 표시가 없음 | 빈 배열은 도달 불가(앞 대조 — 어댑터가 빈 응답 · 정규장 봉 없음을 판정 불가로 돌림, `official.go:253 · 265`). 거래량 0 봉뿐인 경우는 미대조. 외부 d1-2 와 같은 줄기 | 라 |
| B4 낮음 | `CheckRecords` 오류 문구가 실행마다 다를 수 있음(map 순회) | 코드 확인(앞 대조). 외부 d1-6 과 같음. 판정은 같음 | 마 — 기록 |
| B5 낮음 | 상승여력 문턱 사본 둘(`valUpside*` ↔ `laneB*`) | 미대조. 판정 영향 없음(기록 글자만) | 마 — 기록 |
| 외부 d1-1 · d2-1 | 종가가 고저 밖인 봉을 정상 처리(분봉 · 지수 봉) | 코드 확인(앞 대조) — 이미 정한 한계(넓은 관계 검사는 5.2 실측 뒤, D10 124 · 125) | 라 |
| 외부 d1-3 | 보유 종목 일봉이 20 · 60봉에 모자라면 이평 이탈 · 60일선 매도 검사를 기록 없이 건너뜀 | 코드 확인(`lanea.go:347-355` — 오류면 그 갈래를 안 탐, 사유 기록 없음). 실제로 짧은 응답이 오는지는 미확인 | 라 |
| 외부 d1-4 | 거래일 목록 중복을 `checkDayInput` 이 안 봄 | 도달 불가(공급자가 중복을 지우고 `Run` 이 `earnCheckDays` 로 다시 봄) | 마 — 기록 |
| 외부 d1-5 | KR 수량에 소수(`1.5`)가 와도 양수만 봄 | 코드 확인. 손으로 고친 원장은 재계산 대조가 막음 | 마 — 기록 |
| 외부 d2-2 | 401 복구 뒤 걸쇠가 안 걸림 | 이미 적힌 한계(`docs/a233-runbook.md`) | 마 |
| 외부 d2-3 | US 리포트 구멍 줄이 「0.70 → 0.50」 이라 적는데 US 계좌 A 의 실제 상한은 이미 0.50 | 코드 확인(`report_r1j.go:50`). 문구만 틀림 — 매매 영향 없음 | 다 — 리포트 수리 |

- 묶음 뜻: **가** 수리 권장(안전 쪽으로 닫는 수리 — 5.2 첫 실호출 전에) / **나** 사람 해석 · 결정이 먼저 / **다** 리포트 문구 · 집계 수리(매매 영향 없음) / **라** 5.2 실측 뒤 결정 / **마** 기록만.
- 미대조 여섯(C9 · C10 · C11 · A⑨ · B2 · B5)과 일부만 대조한 것은 위 칸에 그대로 적었다. 미대조는 「틀렸다」 도 「맞다」 도 아니다.
- 리뷰어 추측 칸(A 6건 · B 5건 · C 6건)은 지적으로 세지 않았다. 원문 파일에 그대로 있다. 그중 5.2 실측 때 볼 것: KR 호가 단위(B) · 3 · 6월 결산 회사의 기말 검사(C) · 종목 일봉의 빠진 거래일(B).

### 77.5 처분 상태

- 4.1 · 4.2 · 4.4: 리뷰는 끝났고 지적 · 대조는 위에 적었다. **처분은 사람 결정 대기**라 tasks 체크박스는 닫지 않는다.
- 4.3: 시험 재실행 · 의존성 폐포는 확인했다. `self-test` 가 미배선이라 닫지 않는다.
- 이번 리뷰가 바꾼 코드는 0줄이다.

## 78. `make gate` 첫 실행 — 2단계(미완료 태스크 23건)에서 멈춤(2026-12-20 23:25 KST, `592d83d8b`)

- 사람 회신(2026-12-20)의 순서 「리뷰 넷 → `make gate`」 대로 돌렸다. 결과: **GATE FAIL — 「미완료 태스크 23 건이 남아 있습니다」**, make rc 2. 1단계(tasks.md 확인)만 통과했고 **3 ~ 11단계는 돌지 않았다**(게이트는 첫 실패에서 끝남 — 미실행은 통과가 아니다). 출력 원문: `analysis/measurements/gate-2026-12-20.txt`.
- `make gate` 는 change 를 닫을 때의 게이트라 체크박스가 하나라도 남으면 통과할 수 없다. 남은 23건을 성격으로 가르면:
  - 사람 승인이 먼저인 것 5: 5.2 첫 실호출 · 5.3 타이머 등록 · 7.1 데이터 받기 계획 승인 · 7.2 일봉 24개월 받기 · 6.2 4 · 8주차 판정 기록.
  - 아직 만들지 않은 것 3: 3.12 `self-test` 명령 · 3.13 `backtest` 명령 · 3.29 S7 공시 표본 6회(실 호출이라 사람 승인 뒤).
  - 이번 리뷰 넷 4: 4.1 · 4.2 · 4.4 는 처분 대기, 4.3 은 `self-test` 미배선(§77.5).
  - 로트 묶음 줄 9: 3.2 · 3.3 · 3.6 · 3.6.3 · 3.7 · 3.10 · 3.11 · 3.16 · 3.43 — 하위 줄 가운데 위 항목(실측 · `self-test` · 표본)에 걸린 것이 남아 닫히지 않은 묶음 머리 줄이다. 줄마다 무엇이 남았는지는 다시 세지 않았다(미측정).
  - 종결 2: 5.1 runbook · state-format 문서 마무리 · 6.1 종결 절차(origin/main 병합 → 착지 기록 → … → gate).
- 즉 지금 순서(리뷰 넷 → gate → main 병합 승인)로는 gate 가 통과할 수 없다. tasks 5절의 옛 순서(D10 73 — 5.1 → 5.2 첫 실호출 → 리뷰 → 6.1)와도 다르다. 어느 쪽으로 갈지는 **사람 결정 대기**다.
- 게이트를 구성하는 명령 가운데 이 change 범위에서 따로 돌린 것: 도구 시험 전건 · census 패키지 시험 · `go vet` · `gofmt -l`(§77.2) · `openspec validate --strict`(커밋 훅 — 통과). 저장소 전체 시험은 §75(`0b98b0e78`, 실패는 census 하나 — §76 에서 수리)가 마지막이고 그 뒤 다시 돌리지 않았다.

## 79. 리뷰 넷 수리 · `self-test` · 백테스트(계산 · 받기) — Manager 직접 구현의 변이 판과 독립 검증(2026-12-21, 기능 브랜치 `eab1f5fd2` → `7035bc2e1`)

사람 회신(2026-12-21, design D10 144)의 순서 「수리 → `self-test` · `backtest` · 5.1 문서 → 5.2 첫 실호출 승인 요청」 가운데 앞 둘을 닫은 기록이다. 구현은 Manager 가 직접 했다(사람 지시 2026-12-20). 무엇을 왜 고쳤는지는 design D10 144 ~ 148 에 있고, 여기는 **잰 것**만 적는다. 실 API 호출은 0 이다.

### 79.1 커밋(전부 기능 브랜치)

| 커밋 | 내용 | 생산 코드 |
|---|---|---|
| `6a80c96af` | 리뷰 넷 수리 묶음 1 — 「모르면 멈춘다」 여섯 자리(C1 · C2 · A① · A③ · A④ · A⑧) + 국면 판정 불가 날 추가 매수 중단(B1), 규칙 판 `2026-12-21` | 도구 14파일 |
| `b5ba83d77` | 리뷰 넷 수리 묶음 2 — 리포트 글자 다섯 자리(C4 · C5 · C6 · C9 · 외부 d2-3) | 리포트 3파일 |
| `9f8313f18` · `c4bcd2a35` · `899d090f0` | a166 spec 델타의 strict 경고 3건 정리(문장 그대로 자리만 나눔)와 병합 · a166 tasks 4.2.1 기록 | 0 |
| `a54d7ec17` | 감사의견 허용 꼴 보강 — 줄바꿈은 경계가 아님(묶음 1 변이 판에서 드러난 구멍) | `opendart_audit.go` |
| `b688152e4` | `self-test` 명령(tasks 3.12) | 새 파일 `selftest.go` · `cli.go` |
| `c9cc0ce3e` · `c261dc8b7` | 백테스트 계산 묶음(tasks 3.13 앞 절반) · 거래량 0 검사 삭제(변이 판에서 드러남) | 새 파일 셋 · `cli.go` |
| `eebf0dbd2` | 백테스트 일봉 받기 `backtest-fetch`(tasks 3.13 뒤 절반) | 새 파일 셋 · `cli.go` · `backtest.go` · `backtest_report.go` · `official.go` |
| `236e1f6a5` · `58f429cd1` · `1a8c08ce5` · `ae3da91a1` · `f48c4253a` · `7035bc2e1` | 변이 판에서 살아남은 자리를 닫는 시험(마지막 것은 `fetchRun.makePlan` 수리 포함) | `backtest_fetch.go`(마지막 것만) |
| `df871e746` | runbook 운영 절 · 상태 폴더 형식 문서(tasks 5.1 의 문서 부분) | 0 |

`eab1f5fd2..7035bc2e1` 사이에 바뀐 생산 Go 는 도구 폴더(`tools/a233-lane-paper-compare`)뿐이다 — 고친 파일 19(`account_day.go` · `assemble_lanea.go` · `assemble_lanea_logic.go` · `cli.go` · `edgar.go` · `lanea.go` · `laneb.go` · `main.go` · `official.go` · `opendart_audit.go` · `regime.go` · `report.go` · `report_r1j.go` · `report_w3cc.go` · `rules_dump.go` · `run_cmd.go` · `source_record.go` · `universe.go` · `window_check.go`), 새 파일 7(`backtest.go` · `backtest_cmd.go` · `backtest_report.go` · `backtest_fetch.go` · `backtest_fetch_cmd.go` · `backtest_fetch_gate.go` · `selftest.go`), 규칙 거울 `rules/rules-2026-12-21.json`. `internal/official` · 엔진 · 주문 · 손절 · 원장 경로는 0줄이다. 그 밖에 census 고정 파일 둘(`internal/accountbudgetruntime/testdata/a166-wiring/`)과 문서가 바뀌었다.

### 79.2 변이 판 — 다섯 묶음, 변이 197개

틀은 `analysis/harness/review4_mutation/mutate.py` 하나다(목록만 바꿔 끼움). 판마다: 이름이 `-r4-mut` 로 끝나는 분리 워크트리 · 시작할 때 HEAD 와 깨끗한 작업 트리 단언 · 무변이 대조군 앞뒤(census + 도구 시험) · 메모리 상한 6G(`systemd-run --user --scope -p MemoryMax=6G -p MemorySwapMax=0`) · 변이마다 원본 바이트로 되돌린 뒤 끝에 `git status` 빈 출력 확인. 빌드 실패 · 앵커 불일치는 `INVALID` 로 찍고 잡힌 것으로 세지 않는다. 모든 판에서 대조군 앞뒤 GREEN · `exit=0` · 끝의 `git status` 빈 출력 · 디스크 여유 328 ~ 332 GB 였다. 원문은 `analysis/mutation/` 의 아래 파일이다.

| 묶음(목록) | 판 · HEAD · 원문 | 결과 |
|---|---|---|
| 수리 묶음 1 — `mutate.py` 47 | 첫 판 `6a80c96af` — `review4-fixes-run1.txt` | 잡힘 37 · 「측정 — 잡힘」 5 · 기대한 통과 1 · **생존 4**(G08 · K06 · B07 · B08) |
| | 다시 `1a8c08ce5`(12개: G01 ~ G09 · K06 · B07 · B08) — `review4-fixes-run2-rerun12.txt` | 잡힘 10 · 「측정 — 잡힘」 1 · **생존 1**(B07) |
| | 다시 `ae3da91a1`(B07) — `review4-fixes-run3-rerun-b07.txt` | 잡힘 1 |
| | 다시 `7035bc2e1`(8개: `official.go` 가 그 뒤 바뀜 — K01 · K02 · K06 · R01 ~ R03 · D01 · D02) — `review4-fixes-run4-rerun-official.txt` | 잡힘 8(04:21:41 ~ 04:44:02 KST, 대조군 앞뒤 GREEN, `exit=0`) |
| 수리 묶음 2(리포트) — `mutate_report.py` 14 | 첫 판 `b5ba83d77` — `review4-report-run1.txt` | 잡힘 13 · `INVALID` 1(P09 — 변이가 빌드 실패) |
| | 다시 `b5ba83d77`(P09 를 빌드되게 고쳐 씀) — `review4-report-run2-rerun-p09.txt` | 잡힘 1 |
| `self-test` — `mutate_selftest.py` 15 | 첫 판 `b688152e4` — `3.12-selftest-run1.txt` | 잡힘 14 · **생존 1**(S05) |
| | 다시 `f48c4253a`(S05) — `3.12-selftest-run2-rerun-s05.txt` | 잡힘 1 |
| | 다시 `7035bc2e1`(2개: `cli.go` 가 그 뒤 바뀜 — S09 · S10) — `3.12-selftest-run3-rerun-cli.txt` | 잡힘 2 |
| 백테스트 계산 — `mutate_backtest.py` 36 | 첫 판 `c9cc0ce3e` — `3.13-backtest-calc-run1.txt` | 잡힘 33 · `INVALID` 2(B01b · B29 — 변이가 빌드 실패) · **생존 1**(B07) |
| | 둘째 판 `c261dc8b7`(36개 전부) — `3.13-backtest-calc-run2.txt` | 잡힘 36 |
| | 셋째 판 `7035bc2e1`(36개 전부 — 받기 묶음이 `backtest.go` · `backtest_report.go` · `cli.go` 를 고침) — `3.13-backtest-calc-run3.txt` | 잡힘 36 |
| 백테스트 받기 — `mutate_fetch.py` 85 | 첫 판 `eebf0dbd2` — `3.13-backtest-fetch-run1.txt` | 잡힘 52 · 「측정 — 잡힘」 18 · 기대한 통과 1 · **생존 14** |
| | 다시 `7035bc2e1`(생존 14) — `3.13-backtest-fetch-run2-rerun14.txt` | 잡힘 14 |
| | 다시 `7035bc2e1`(85개 전부) — `3.13-backtest-fetch-run3-full.txt` | 잡힘 66 · 「측정 — 잡힘」 18 · 기대한 통과 1 · 생존 0 |

「측정 — 잡힘」 은 어느 시험이 잡을지 미리 적지 않은 변이가 시험을 실패시킨 것이다. 「기대한 통과」 는 음성 대조다(주석만 바꾸면 census 가 통과해야 한다).

살아남은 21건과 닫은 방법:

- **G08**(감사의견 — 「의견」 이 줄바꿈에 걸쳐도 같은 용어로 봄): 시험이 없던 것이 아니라 **생산 코드의 구멍**이었다. 「적정의견\n이 아닙니다」 꼴이 통과했다. `a54d7ec17` 에서 「줄바꿈은 허용 꼴이 아니다」 로 고치고 시험을 더했다. 판정이 조여지는 방향이고 2025 사업보고서 전수 표본에서 새로 막히는 행은 0 이다(D10 144 (가) 보강 — 다른 연도 · 반기 · 분기 보고서는 재지 않음). **사람 승인 없이 Manager 가 정한 조임이다 — 보고 항목.**
- **K06**(토큰 발급 실패의 사유 글자): 사유를 고정하는 시험을 더함(`236e1f6a5`).
- **B07 · B08**(국면 판정 불가 날 물타기 차단): B-noavg 는 차단 사건을 남기지 않음(`58f429cd1`) · 물타기와 레그가 같은 회차에 맞으면 차단 사건 한 줄만(`1a8c08ce5`)을 시험으로 고정했다. B07 은 한 번 더 살아남았다 — 시험 행의 종가 1051 이 레인 B 규칙에서 먼저 탈락해(`chart_above_mid`) 재려던 자리에 닿지 않았다. 1050 으로 고쳐(`ae3da91a1`) 잡혔다.
- **S05**(`self-test` 의 「Verify 가 본 단계 수 = 합」 검사): 두 수가 같은 목록에서 나와 행동으로는 갈릴 수 없다. 구조 고정 시험 `TestSelfTestCheckComparesVerifyCount` 로 닫았다(`f48c4253a`, D10 146).
- **백테스트 계산 B07**(거래량 0 날에도 봉을 만듦): 그 갈래는 실시간 체결 코드가 이미 같은 판정을 해서 겹친 검사였다. 검사를 지우고 일봉 거래량을 그대로 싣는다(`c261dc8b7`, D10 147).
- **받기 14건**(F07 · F45a · F45b · F46 · F47 · F48 · F49 · F52 · F53 · F55b · F57 · F60 · F61 · F62): 시험 10개를 더하고 기존 둘을 보강했다(`7035bc2e1`). 열넷 가운데 생산 코드를 고친 것은 F45 하나다 — 한 조건식의 두 항(후보군 확인 불가 · 계획 검사 실패)이 서로를 가려 둘 다 살아남았고, 두 판정을 따로 세워 `fail` 줄 사유로 갈랐다(D10 148 「변이 판」). F07 도 같은 꼴이었다(문의 토큰 걸쇠와 고리의 `tokenFailed` 가 서로를 가림) — 문만 따로 재는 단언을 더했다. 나머지는 재는 시험이 없던 자리다: 지수 쪽 어긋남 · 기준일 앞 봉 없음 · 이번 실행의 실패 사유 · 옛 입력 삭제 · 자정 넘김 · 오류 응답의 헤더 · 요약 세기 · 커서 전진 · 다시 받은 쪽 · 원문을 못 본 성공.

판을 겹쳐 돌린 사실: 수리 묶음 1 의 첫 판(약 2시간)이 도는 동안 다른 분리 워크트리에서 리포트 · `self-test` · 백테스트 계산 판을 같이 돌렸다(워크트리마다 한 판 — 사본을 나눠 쓰지 않음). 대조군은 판마다 따로 앞뒤로 돌았다.

### 79.3 판 뒤에 코드가 바뀐 변이의 처리

변이는 잰 HEAD 에서만 증거다. 그래서 `7035bc2e1` 에서 두 가지를 다시 쟀다.

- 앵커: 다섯 목록의 변이 197개 모두 「옛 글자」 가 `7035bc2e1` 의 대상 파일에 정확히 1회 있다(스크립트로 셈 — 0회 · 2회 0건).
- 대상 파일이 판 뒤에 바뀐 변이만 골라 다시 돌렸다(`git diff --name-only <잰 HEAD>..7035bc2e1`): 수리 묶음 1 은 `official.go` 의 8개, `self-test` 는 `cli.go` 의 2개, 백테스트 계산은 36개 전부, 받기는 85개 전부, 리포트는 0개(리포트 파일 셋이 `b5ba83d77` 뒤 안 바뀜). 감사의견 9개(G01 ~ G09)는 `opendart_audit.go` 의 마지막 변경(`a54d7ec17`) 뒤인 `1a8c08ce5` 에서 쟀다.
- 다시 돌리지 않은 것: 수리 묶음 1 의 나머지 30개(대상 파일 열하나가 잰 HEAD 뒤 안 바뀜 — 잰 HEAD 는 `6a80c96af` 28 · `1a8c08ce5` 1(B08) · `ae3da91a1` 1(B07))와 리포트 14개. 대상 파일은 같지만 **시험 파일은 그 뒤 늘었다**(지운 시험은 없음 — 기대값을 바꾼 기존 시험은 `analysis/measurements/review4-expectation-changes.txt`). 이 44개가 지금 HEAD 에서도 잡히는지는 재지 않았다.

### 79.4 Manager 독립 검증(tasks 4.3 — §77.2 에서 `self-test` 만 남았던 것)

- 시험 재실행(커밋 `7035bc2e1` 직전의 작업 트리 — 생산 · 시험 파일은 그 커밋과 같음, 2026-12-21 04:00 KST 무렵): 도구 패키지 최상위 986 통과 · 실패 0(rc 0 · stderr 0바이트). `go vet` rc 0 · `gofmt -l` 빈 출력 · `internal/accountbudgetruntime` 시험 rc 0 · `openspec validate --strict` rc 0.
- `self-test` 실제 실행(`7035bc2e1`, 스크래치에 빌드한 실행 파일 · `HOME` 빈 값 · `TMPDIR` 은 빈 스크래치 폴더 · 메모리 상한 6G): rc 0 · stderr 0바이트 · 끝난 뒤 `TMPDIR` 에 남은 것 0. 출력 원문:
  ```
  self-test: KR 20거래일 · 40단계
  self-test: US 20거래일 · 40단계
  self-test: verify 80단계 바이트 동일
  self-test: 체결 수 KR A 2 · B 3 · B-noavg 2 / US A 2
  self-test: report 181줄(as-of 2026-03-23)
  self-test: PASS(외부 호출 0 · 상태 루트 미사용 · 임시 폴더 지움)
  ```
  입력은 기록 응답이 아니라 공급자 자리의 합성 입력이다(D10 146) — 공급자 파서 · 실제 응답 모양은 이 실행이 재지 않는다.
- 의존성 폐포(`go list -deps ./tools/a233-lane-paper-compare`): 이 저장소 패키지는 §77.2 와 같은 열넷 + 도구 자신. 금지 목록(`internal/execgw` · `internal/journal` · `internal/flatten` · `internal/manualbuy`)은 0.

### 79.5 남은 것 · 재지 않은 것

- **C7(KR 접수일 `rcept_dt` 기준)은 구현하지 않았다.** 도구가 읽는 응답에 `rcept_dt` 가 없다(D10 144 (카)). 선택지 둘을 사람에게 묻는다: ① 새 호출 없이 임시 보수 규칙 「접수번호 날짜 < 판정일」 ② 회사별 공시 목록 호출로 `rcept_dt` 를 읽음(5.2 뒤). 그래서 4.1 · 4.4 는 닫지 않는다.
- 받기: 실제 서버의 한도 헤더 · 429 · 403 응답 · 쓰는 도중 죽는 경우 · 진짜 HTTP 시간 제한 아래의 쉼은 재지 않았다(D10 148). `fetchRun.page` 의 가드 뒤 절반(상태가 2xx 밖인데 오류 없음)은 닿지 않는 방어 갈래로 두고 따로 재지 않았다.
- 5.1 의 남은 것: 배당 출처 확정 · 배당 달력 조회(5.2 실측 뒤). runbook 의 `[확인 필요]` 값(호출 상한 · 경로 · 키 폴더).
- 저장소 전체 시험 · `make gate` 는 이 구간에 돌리지 않았다(요청 없음 — 마지막 전체 시험은 §75 의 `0b98b0e78`). gate 는 change 를 닫을 때 돌린다(사람 결정 D10 144 결정 3).
- 실 API 호출: 0. `backtest-fetch` 의 실제 실행은 7.2 승인 뒤, 첫 실호출은 5.2 승인 뒤다.

## 80. 전송 계측(첫 실호출 준비) — 구현 · 변이 판 · 독립 검증(2026-12-21, `8319c3a75` → `9b5532b44`)

사람이 정한 순서의 마지막 칸 「5.2 첫 실호출 승인 요청」 을 쓰다가 찾은 빈틈을 닫은 기록이다. 왜 · 무엇을 넣었는지는 design D10 149 에 있다. 실 API 호출은 0 이다.

### 80.1 찾은 것

- tasks 5.2 가 요구하는 측정 가운데 둘 — 「401 을 토큰 갱신으로 복구한 횟수」 · 「응답 헤더의 한도 값」 — 을 `run` 이 어디에도 남기지 않았다. 코드에서 확인한 자리: 기록 전송은 토큰 발급 POST 를 보내기만 하고 적지 않았고(`source_record.go`), 어댑터는 시도 수만 셌고(`official.go` `observe`), `X-RateLimit` 을 읽는 코드는 받기 문뿐이었다.
- 이 상태로 승인을 받아 돌리면 그 두 값은 미측정으로 남는다. 그래서 승인 요청 앞에 계측을 넣었다. 사람 지시가 아니라 Manager 판단이다(판정을 바꾸지 않는 도구 수리 — 기능 브랜치 안).

### 80.2 커밋

| 커밋 | 내용 |
|---|---|
| `8319c3a75` | §79 · design · tasks 와 변이 판 원문 15개(문서 · 증거만) |
| `9b5532b44` | 전송 계측: `run_meter.go`(새) · `ratelimit_header.go`(새 — 함수 둘을 본문 그대로 옮김) · `source_record.go` 한 줄 · `run_cmd.go` 두 자리 · census 키 하나 다시 찍음 · 시험 3 · 변이 목록 |

### 80.3 구현하면서 걸린 것

- 계측이 받기 문의 `fetchReadLimits` 를 그대로 부르자 구조 시험 둘이 실패했다(`TestFetchReachIsSeparate` · `TestBacktestReachOffline` — 「받기 파일 밖의 생산 소스가 받기 파일의 선언을 가리키는 자리는 명령 분기뿐」). 시험이 옳다고 보고 함수를 받기 파일 밖(`ratelimit_header.go`)으로 본문 그대로 옮겼다. 시험의 기대값은 바꾸지 않았다.
- `sourceRecorder.RoundTrip` 본문이 바뀌어 census 시험이 「reviewed function shape changed」 로 실패했고(기대한 실패), 그 키 하나를 다시 찍었다. `sites.json` 은 그대로다(새 송신 자리 없음).
- 새 시험 셋은 구현 직후 한 번에 통과했다. 통과만으로는 근거가 아니라서 아래 변이 판으로 쟀다.

### 80.4 변이 판(`9b5532b44`, 분리 워크트리 · 대조군 앞뒤 · 6G 상한)

| 목록 | 변이 | 원문 | 결과 |
|---|---|---|---|
| 전송 계측 — `mutate_meter.py` 16(시험 전에 정함, 도구 시험 전체) | 16 | `5.2-meter-run1.txt` | 잡힘 16(04:58:13 ~ 05:36:29 KST, 대조군 앞뒤 GREEN, `exit=0`) |
| 수리 묶음 1 가운데 이번에 바뀐 파일(`source_record.go` · `run_cmd.go`)을 겨냥한 것 — K03 · K04 · K05 · C01 ~ C04 · N01 | 8 | `review4-fixes-run5-rerun-meter.txt` | 잡힘 6 · 「측정 — 잡힘」 1 · 기대한 통과 1(05:36:29 ~ 05:45:47, GREEN, `exit=0`) |
| 받기 가운데 바뀐 파일(`backtest_fetch_gate.go` · 옮긴 `ratelimit_header.go` · `run_cmd.go`)을 겨냥한 것 — F01 · F04 ~ F14 · F39c · F50a ~ F54 · F70 · F71(받기 시험으로 좁힘) | 26 | `3.13-backtest-fetch-run4-rerun-meter.txt` | 잡힘 18 · 「측정 — 잡힘」 7 · 기대한 통과 1(05:45:48 ~ 05:50:35, GREEN, `exit=0`) |

- 세 판 모두 생존 0 · `INVALID` 0 · 끝난 뒤 워크트리 `git status` 빈 출력. 원문은 `analysis/mutation/` 에 있다. 다섯 목록 + 계측 목록의 앵커 213개는 `9b5532b44` 대상 파일에 모두 정확히 1회 있다(스크립트로 셈).
- 이 커밋에서 다시 돌리지 않은 것: 대상 파일이 안 바뀐 변이(수리 묶음 1 의 39 · 리포트 14 · `self-test` 15 · 백테스트 계산 36 · 받기 59).

### 80.5 Manager 독립 검증

- `9b5532b44` 작업 트리에서 도구 시험 전건: 최상위 989 통과 · 실패 0(rc 0 · stderr 0바이트). `go vet` rc 0 · `gofmt -l` 빈 출력 · `internal/accountbudgetruntime` 시험 rc 0 · `openspec validate --strict` rc 0.
- 판정 불변: 규칙 판 그대로. AST 분기 · return 수가 전후 같다(`sourceRecorder.RoundTrip` 8 · 4, `runCommand` 39 · 25). 기존 시험의 기대값을 바꾼 것 0.
- 저장소 전체 시험 · `make gate` 는 돌리지 않았다(요청 없음).

### 80.6 남은 것 · 재지 않은 것

- **KR 의 첫 실호출은 `run` 으로 바로 할 수 없다 — 앞에 둘이 남아 있다**(승인 요청을 쓰면서 코드와 기록을 다시 읽어 확인함. 새 결함이 아니라 열어 둔 항목이다).
  1. KR `run` 은 지금 호출 · 쓰기 전에 거절한다: `run_cmd.go` 의 `if la, lb := runDeps.disc.Lanes(); !la || m == MarketKR && !lb` 이고 생산 조립기 `laneABDisc.Lanes()` 는 `true, false` 다. 사람 결정 D10 92 「KR 켜기 — 5.2 뒤로: 전환사채 목록의 3개월 창 응답을 한 번도 실측하지 않은 채 켜면, 실패가 리포트가 아니라 주문 쪽으로 흐른다」 그대로다. 즉 순서는 전환사채 목록(`list.json` · `pblntf_ty=B`) 3개월 창 표본 호출 → `Lanes` true,true → KR 첫 실행이다.
  2. 도구의 OpenDART 연결은 Go 기본 TLS 설정으로는 끊긴다(§44 잔여 4 — 「`GODEBUG=tlsrsakex=1` 없이는 전송 실패」, Manager 실측 2026-12-09 · go1.26.5, `analysis/harness/w3cd_census/README.md`). 도구 코드에는 아직 처리가 없다(`rg tlsrsakex · TLS` 0건). 고치는 방법(OpenDART 호스트에만 암호 스위트를 지정 / 실행 환경변수)은 보안 설정이라 사람에게 묻는다.
- US 는 막힌 것이 없다(`Lanes` 의 레인 A 가 참 — US 는 레인 A 만 봄).
- `run` 의 공식 API 호출에는 간격 두기가 없다(간격은 받기 문에만 있음). 종목 일봉을 수백 번 잇달아 부르므로 실제 한도를 모르는 채 전부 돌리면 429 를 만날 수 있다. 그래서 첫 실호출을 「작은 상한으로 한도 헤더부터 읽기 → 전체」 두 걸음으로 나눠 승인을 묻는다(계측 줄이 실패 문구에도 붙는 까닭).

- 실제 서버가 한도 헤더를 주는지, 401 이 실제로 나는지는 첫 실호출에서 본다(이 계측은 그것을 **셀 자리**를 만든 것이다).
- 걸린 시간은 계측 줄에 없다(D10 149 「넣지 않은 것」). 실행하는 사람이 명령 앞뒤 시각으로 잰다.
- 5.2 의 측정 항목 가운데 리포트에 줄이 없는 것(`cvbd_detail_incomplete` · `cvbd_held_unconfirmed` · `index_recent_gaps_over_limit` · 시가 · 종가가 고저 밖인 분봉 수)은 첫 실행 뒤 상태 폴더의 파일에서 따로 센다. 세는 스크립트는 아직 없다(실제 파일을 본 뒤 씀). 사유 글자가 리포트 파일에 있는지는 `rg` 로만 확인했다 — 줄이 실제 값으로 찍히는지는 첫 실행에서 본다.


## 81. 사람 회신 둘(2026-12-21) 반영 — OpenDART TLS · KR 접수일 · KR 표본 호출 · 429 뒤 멈춤(Manager 직접)

### 81.1 받은 결정

- 첫 회신 「US 첫 실호출 및 3건 결정 승인」: US 첫 실호출 두 걸음(2026-12-21 17:30 ~ 22:30 KST) 승인 · OpenDART TLS ①번 · 접수일 ①번 우선 · KR 표본 호출 2회 승인(원문은 design D10 150 ~ 152).
- 둘째 회신: 제동 문서 넷은 `≤` 유지 · 429 뒤 멈춤 수리(`b0b3ca6de`)와 2단계 기준 승인(원문은 D10 151 · 153).

### 81.2 커밋

| 커밋 | 내용 |
|---|---|
| `975ecb526` | OpenDART 호스트에만 RSA 키 교환 암호 허용(`disclosure_tls.go` 새 파일 · `run_cmd.go` 한 줄 · census `sites.json` 두 항목 · 시험 4) |
| `f0e1d9b8b` | KR 값 문서 세 자리의 접수일 판정을 `<` 로(제동 네 자리는 `≤` 그대로) · 규칙 판 `2026-12-21b` · 시험 3 · 기존 시험 기대값 둘 · 픽스처 한 곳 |
| `b0b3ca6de` | 공식 API 429 뒤 멈춤(`official.go` 세 함수 · census `blocked` 키 다시 찍음 · 시험 5 · 기존 시험 한 행 뺌) |

### 81.3 구현하면서 걸린 것

- 접수일 엄격 판정만 넣고 돌리자 기존 시험 16개가 실패했다. 시험 세계들의 단계 날짜가 표본 3분기 보고서의 접수번호 날짜와 같아서였다. 규칙이 틀린 것이 아니라 픽스처가 「당일 접수」 였다 — 픽스처의 날짜 8자리만 옮기고(합성 표시) 16개의 기대값은 바꾸지 않았다(`analysis/measurements/c7-expectation-changes.txt`).
- 새 전송의 `RoundTrip` 호출 둘이 census 의 「송신 자리 수」 를 바꿨다(129 → 131, 기대한 실패). `external-data` 로 분류해 더했다.
- 판을 올리자 변이 목록 `mutate.py` 의 V01 앵커가 0회가 됐다. 앵커를 새 판 글자로 고쳤다(여덟 목록 245개 앵커 모두 1회 — 스크립트로 셈).
- **429 에서 도구가 멈추지 않았다**(US 실호출 준비로 `blocked` 를 읽다가 찾음 — D10 153). 기존 시험 `TestOfficialRateLimitAndServerErrorDoNotLatch` 가 「429 뒤에도 다음 호출이 서버에 감」 을 고정하고 있었다. 그 시험은 「429 는 인증 실패가 아니다」 를 지키려던 것이라, 429 행을 새 시험으로 옮기고 인증 걸쇠 거짓은 거기서 그대로 본다.
- 429 멈춤 변이의 첫 판에서 둘(Q09 · Q10)이 빌드 실패로 무효였다(안 쓰는 변수). 잡힌 것으로 세지 않고, 뜻은 그대로 둔 채 빌드되는 글자로 고쳐 그 둘만 다시 돌렸다.

### 81.4 변이 판(분리 워크트리 · 대조군 앞뒤 · 6G 상한 · 변이마다 도구 시험 전체)

| 목록 | 커밋 | 변이 | 원문 | 결과 |
|---|---|---|---|---|
| TLS · 접수일 — `mutate_c7tls.py` 22(19개는 시험 전에 정함, 3개는 구현 뒤 더함 — 파일 머리에 밝힘) | `f0e1d9b8b` | 22 | `5.2-c7tls-run1.txt` | 잡힘 22(07:53:19 ~ 08:46:30 KST, 대조군 앞뒤 GREEN, `exit=0`) |
| 429 멈춤 — `mutate_ratelimit.py` 10(시험 전에 정함) | `b0b3ca6de` | 10 | `5.2-ratelimit-run1.txt` | 잡힘 8 · **무효 2**(Q09 · Q10 빌드 실패)(08:46:43 ~ 09:09:06, GREEN, `exit=0`) |
| 위의 무효 둘을 고쳐 다시 | `b0b3ca6de` | 2 | `5.2-ratelimit-run2-q09-q10.txt` | 잡힘 2(09:31:33 ~ 09:44:31, GREEN, `exit=0`) |
| 수리 묶음 1 가운데 `official.go` 를 겨냥한 것 — K01 · K02 · K06 · R01 ~ R03 · D01 · D02 | `b0b3ca6de` | 8 | `review4-fixes-run6-rerun-ratelimit.txt` | 잡힘 8(09:09:06 ~ 09:31:26, GREEN, `exit=0`) |

- 네 판 모두 생존 0 · 끝난 뒤 워크트리 `git status` 빈 출력. 원문은 `analysis/mutation/` 에 있다.
- 제동 네 자리(Y05 ~ Y08)는 「엄격 판정으로 바꾸면 시험이 실패한다」 로 잡혔다 — 사람 결정(`≤` 유지)을 시험이 고정한다.
- `b0b3ca6de` 에서 다시 돌리지 않은 것: `official.go` 밖을 겨냥한 변이(TLS · 접수일 22 는 `f0e1d9b8b` 에서 돌렸고 그 대상 파일은 `b0b3ca6de` 에서 안 바뀜. 나머지 목록은 §80.4 와 같다).

### 81.5 Manager 독립 검증

- `b0b3ca6de` 작업 트리에서 도구 시험 전건: 최상위 1001 통과 · 실패 0(rc 0 · stderr 0바이트). `go vet` rc 0 · `gofmt -l` 빈 출력 · `internal/accountbudgetruntime` 시험 rc 0 · 커밋 훅(`openspec validate --strict`) 통과.
- 판정이 바뀐 것은 값 문서 세 자리뿐이다(판 `2026-12-21b`). TLS · 429 멈춤은 판정 불변(분기 수: `openDiscSessionD2` 4 → 4, `blocked` 2 → 3 — 새 가드 하나, `errorOutcome` 4 → 5 — 깃발 세우기).
- 저장소 전체 시험 · `make gate` 는 돌리지 않았다(요청 없음).

### 81.6 KR 표본 호출 실측(승인분 2회 소진 — 원문 `analysis/measurements/5.2-kr-cb-list-sample.txt`)

- 새 TLS 설정이 실제 서버에 붙었다: 두 호출 다 HTTP 200 · TLS 1.2 · `TLS_RSA_WITH_AES_128_GCM_SHA256`(`GODEBUG` 없음). Go 기본 설정으로는 다시 불러 보지 않았다(승인 범위가 2회).
- 3개월 창 1쪽: `status 000` · 100행 · `total_count 2327` · `total_page 24` · 도구 해석 통과. 12개월 창: `status 100` 오류 → 창 상수 3 유지.
- 한도 헤더 없음. 접수일 − 접수번호 날짜: +0일 98 · +1일 1 · +3일 1(주말 여부 못 가름).

### 81.7 남은 것 · 재지 않은 것

- **US 첫 실호출 두 걸음**(승인됨 — 2026-12-21 17:30 ~ 22:30 KST): 1단계 `--max-calls 30 --max-edgar-calls 1` → 기준(429 0번 · `remaining` 최솟값 ≥ `limit` 의 절반)을 넘으면 2단계 `--max-calls 2000 --max-edgar-calls 2000`. 한도 헤더가 안 읽히면 2단계를 하지 않고 보고한다.
- 1단계의 30 호출이 종목 봉 묶음(공식 스펙의 `MARKET_DATA_CHART`)까지 닿는지는 모른다. 계측 줄은 끝점별로 나누지 않으므로, 1단계의 `remaining` 은 「닿은 끝점들 가운데 최솟값」 이다.
- KR 켜기(`Lanes` true,true)와 KR 첫 실행은 각각 새 승인이다. 접수일 ②번(`list.json` `rcept_dt` 호출)은 KR 첫 실호출 뒤에 정한다.
- 실제 서버의 429 응답은 재지 않았다(가짜 서버로만). 5xx 가 이어질 때 도구는 지금도 남은 호출을 보낸다(사람이 말한 범위가 429 · 한도라 넓히지 않음 — 넓히려면 묻는다).
- RSA 키 교환은 전방 비밀성이 없다(D10 150 「위험」).

## 82. US 첫 실호출 1단계(2026-12-21 17:30 KST) — 429 로 멈춤, 2단계 하지 않음(Manager 직접)

- 원문 `analysis/measurements/5.2-us-first-run-step1.txt` · 결정 기록 design D10 154.
- 실행 전: 17:30:14 KST · HEAD `5d633c67e` = 원격 · 코드 작업 트리 깨끗함. 실행 17:30:23 ~ 17:30:24.
- 결과: 체결 단계 씀(요청 4, 모두 200) · 신호 단계 안 씀(`official_rate_limited`). 서버로 간 GET 6 — 200×5 · 429×1. 401 0 · 토큰 발급 0 · 전송 오류 0. 한도 헤더 6 / 6 읽힘 — `limit 1 · remaining 최소 0 · reset 최대 1`. 공시 호출 0.
- 2단계 기준(1단계 429 0번 · `remaining` 최솟값 ≥ `limit` 의 절반): 미달 → 2단계를 돌리지 않았다.
- 429 뒤 멈춤(§81 의 수리)이 실제 서버에서 동작했다 — 429 뒤 요청 0. §81.7 의 「실제 서버의 429 는 재지 않았다」 가운데 「멈춤」 은 이제 쟀다(응답 본문 모양은 여전히 보지 않음).
- 측정 항목(쓰인 체결 단계 하나 기준): 시가 · 종가가 고저 밖인 봉 0 / 450 · `index_recent_gaps_over_limit` 0 · `cvbd_detail_incomplete` 0 · `cvbd_held_unconfirmed` 0(뒤 둘은 KR 전용). `report` rc 0(관측 0일) · `verify` rc 0(「1 단계 바이트 동일」).
- 재지 못한 것: 429 를 준 끝점 · 묶음별 한도 · 종목 봉의 측정 항목 · 창 확인(달력 약 200 호출) · EDGAR · 걸리는 시간. 모두 신호 단계가 끝나야 잴 수 있다.
- 남은 위험: `run` 에 호출 간격이 없다. 간격을 넣기 전에는 다시 불러도 같은 자리에서 멈춘다.

## 83. `run` 호출 간격(2026-12-21, `1722fd0c5` → `c909438b1`) — 구현 · 변이 판 · 독립 검증(Manager 직접)

### 83.1 받은 지시

- 사람 지시(2026-12-21, 원문): 「엔진 로그 429 줄만 읽고 간격 수리 시작해」. US 1단계를 다시 부르는 것은 이 지시에 없다 — 새 승인을 물었다.

### 83.2 엔진 로그 확인

- 엔진 컨테이너 둘(`tossos-tossos-1` · `tossos-httpapi-1`)의 표준 출력: 17:30:20 ~ 17:30:30 KST 줄 0 · 17:00 ~ 18:00 KST 줄 0 · 최근 24시간 줄 0 · 전체 152 / 46 줄(마지막 줄 2026-12-13 17:12 ~ 17:13 KST) · 전체에서 429 줄 0.
- 결론: 가르지 못함. 그 시간대에 줄 자체가 없으므로 「429 없음」 의 증거가 아니다. 한도가 키별인지 계좌별인지는 모르는 채로 남는다. 저널 · 설정 폴더는 읽지 않았다(승인 범위 밖).

### 83.3 구현(design D10 155)

- 새 파일 `run_pace.go`(간격기) · `source_record.go`(`RoundTrip` 이 보내기 전에 기다리고 응답 뒤에 적음, 칸 `pace`) · `run_cmd.go`(기본 `open` 이 간격기를 붙임 · 간격 줄을 stdout 과 실패 문구에) · census `shapes.json` 의 `sourceRecorder|RoundTrip` 키 하나.
- 시험 `run_pace_test.go` 14개(먼저 씀). RED: 구현 없이 빌드 실패 → 칸 · 빈 함수만 넣고 14개 중 13개 실패(통과한 하나는 「첫 요청은 쉬지 않는다」 — 지나치게 쉬는 변이를 잡는 쪽).
- 구현하면서 걸린 것: 변이 id 글자가 기존 목록과 두 번 겹쳤다(P 는 리포트 목록, N 은 `mutate.py`) → J 로 정했다. 변이 판 전에 고쳤다.

### 83.4 변이 판(분리 워크트리 · 대조군 앞뒤 · 6G 상한 · 변이마다 도구 시험 전체)

| 목록 | 커밋 | 변이 | 원문 | 결과 |
|---|---|---|---|---|
| 호출 간격 — `mutate_pace.py` 24(시험 전에 정함) | `c909438b1` | 24 | `5.2-run-pace-run1.txt` | 잡힘 24(20:22:42 ~ 21:22:09 KST, 대조군 앞뒤 GREEN, `exit=0`, 끝난 뒤 `git status` 빈 출력, 여유 332.9 GB 그대로) |

- 생존 0 · 무효 0. 아홉 변이 목록 269개 앵커가 모두 1회임을 스크립트로 셌다(`c909438b1` 작업 트리).
- 고친 파일 둘(`source_record.go` · `run_cmd.go`)을 겨냥한 기존 변이 17개(K03 ~ K05 · C01 ~ C04 · N01 · T01 · T02 · T11 ~ T14 · T16 · X10 · F39c)는 `c909438b1` 에서 다시 돌린다 — 결과는 83.7.

### 83.5 Manager 독립 검증

- `c909438b1` 작업 트리: 도구 시험 최상위 1015 통과 · 실패 0(rc 0 · stderr 0바이트 — 1001 + 14) · `go vet` rc 0 · `gofmt -l` 빈 출력 · `internal/accountbudgetruntime` 시험 `ok`(키를 다시 찍기 전에는 기대한 실패 「reviewed function shape changed: …sourceRecorder|RoundTrip」) · 커밋 훅 통과.
- 판정 불변: 간격기는 요청을 보내는 시각만 바꾼다. 상태 파일에 쓰는 값 · 규칙 판(`2026-12-21b`)은 그대로다. `RoundTrip` 분기 8 → 9 · return 4 → 5(기다림 실패 때 보내지 않는 갈래 하나).
- 저장소 전체 시험 · `make gate` 는 돌리지 않았다(요청 없음).

### 83.6 남은 것 · 재지 않은 것

- 실제 서버에서의 간격 동작 · 끝점별 한도 · 전체 걸리는 시간 — 다시 불러야 잰다(새 사람 승인).
- 한도가 키별인지 계좌별인지(83.2).
- 한 묶음에 끝점이 둘 이상이고 `remaining` 이 0 이 아닌 채로 끝점이 바뀌는 경우의 초과 — 429 뒤 멈춤이 받는다(D10 155 「한계」).
- 창 확인(달력 약 200 호출 · 시장마다 60초)이 간격 때문에 몇 번의 실행에 걸쳐 끝나는지.

### 83.7 고친 파일을 겨냥한 기존 변이 17개 — `c909438b1` 에서 다시(원문 `analysis/mutation/5.2-run-pace-rerun-existing.txt`)

| 목록 | 변이 | 결과 |
|---|---|---|
| `mutate.py` — K03 · K04 · K05 · C01 ~ C04 · N01 | 8 | 잡힘 6 · 「측정 — 잡힘」 1(K05) · 통과가 기대인 것 1(N01 — 주석만 바꿈)(21:22:28 ~ 21:31:45 KST) |
| `mutate_meter.py` — T01 · T02 · T14 · T11 · T12 · T13 · T16 | 7 | 잡힘 7(21:31:45 ~ 21:49:44) |
| `mutate_c7tls.py` — X10 | 1 | 잡힘 1(21:49:44 ~ 21:56:24) |
| `mutate_fetch.py` — F39c | 1 | 잡힘 1(21:56:24 ~ 21:56:53) |

- 네 판 모두 대조군 앞뒤 GREEN · `exit=0` · 끝난 뒤 `git status` 빈 출력. 생존 0 · 무효 0.
- F39c(「run 이 받기 선언을 가리킴」)가 잡힌다 — 간격기가 받기 파일의 선언을 쓰지 않는다는 경계가 그대로다.
- 다시 돌리지 않은 것: 고치지 않은 파일을 겨냥한 변이(§80.4 · §81.4 와 같다).

### 83.8 US 1단계 다시 부르기 — 하지 않음

- 승인 창(2026-12-21 17:30 ~ 22:30 KST) 안에 다시 부르기 승인이 오지 않았다. 부르지 않았다. 다음에 부르려면 날짜 · 시각 창을 새로 승인받는다.

## 84. 저장소 전체 시험과 게이트 시험 단계(2026-12-22, 사람 요청 — design D10 156 「다음 순서」)

- 원문 `analysis/measurements/6.1-full-suite-2026-12-22.txt`.
- 첫 실행(`go test -count=1 ./...`, `5feb1f4b1`): rc 1 — `ok` 120 패키지 · 실패 3.
  - `internal/candidate` `TestOnlyTheListedFilesCanNameTheChaseVerdict`: **실제 결함**. 이 census 는 저장소 전체에서 `.Passed` 선택자를 매수 판정(`candidate.Chase.Passed`) 읽기로 센다. a233 백테스트 파일 셋(`backtest.go` · `backtest_report.go` · `backtest_test.go`)이 무관한 칸에 같은 이름을 썼다(로트 `c9cc0ce3e` 부터). 수리 `d026ef76b`: 칸 이름 `Passed` → `RulePassed`(JSON 키 `passed` 그대로 — 결과 파일 바이트 불변). census 의 허용 목록은 고치지 않았다(판정을 읽지 않는 파일을 읽는 파일로 적지 않음).
  - `internal/app/engine` · `internal/journal`: 기본 제한 10분 초과. 결함이 아니다 — `make test`(제한 30분)에서 각각 1055.8초 · 1129.3초에 통과한다. 맨 `go test ./...` 를 쓴 것이 원인이다(저장소 진입점은 `make test`).
- 수리 뒤(`d026ef76b`, 01:07:38 ~ 01:51:56 KST): `make test` rc 0(`ok` 123) · `make test-seams` rc 0(`ok` 124) · `make test-race` rc 0(`ok` 8) · `make vet` rc 0. 실패 줄 0.
- 이름 바꿈의 검증: 도구 시험 최상위 1015 통과 · 실패 0 · `go vet` rc 0 · `gofmt -l` 빈 출력 · 변이 목록 앵커 모두 1회(바꾼 이름이 든 앵커 0). 변이 원장은 `not-applicable` — 동작을 바꾸지 않는 이름 바꿈이고 JSON 키가 그대로다.
- 왜 늦게 잡혔나: 백테스트 로트 뒤로 저장소 전체 시험을 돌리지 않았다(전체 시험은 사람 요청이 있을 때만). 도구 폴더 밖의 census 는 도구 시험으로 잡히지 않는다 — 종결 전 전체 시험이 그 자리다.
- 남은 것: `make gate` 자체(둘째 단계 「미완료 과제 0건」 에서 멈춤 — 미완료 20건) · `sdd-check`(이 워크트리에 CodeGraph 색인 없음 — `make sdd-sync` 먼저) · `openspec validate`. US 실측 뒤에 돌려 함께 보고한다.

## 85. US 1단계 다시 부르기(2026-12-22 17:30 KST) — 429 0회, 조건 ① 미달로 2단계 하지 않음(Manager 직접)

- 원문 `analysis/measurements/5.2-us-step1-rerun-2026-12-22.txt` · 결정 기록 design D10 157.
- 부르기 전 확인: 시각 17:30:15 KST(승인 창 안) · HEAD `718453155` = 원격 · 코드 작업 트리 깨끗.
- 결과: 요청 30 · 200×30 · 429 0 · 전송 오류 0 · 한도 헤더 30 / 30 · rc 1(`call_cap` — 상한 30 이라 예상한 끝). 신호 단계는 쓰이지 않았다.
- 끝점별 한도(초당): `candles` 20 · `market-calendar` 3 · `stocks` 5 · `stocks-all` 1. `remaining` 최소 0.
- 간격기 판정: 실제 서버에서 429 를 막았다(전날 6 요청에 429 1 → 오늘 30 요청에 0). 재지 못한 것 — 2000 요청 규모에서의 동작 · 창 확인의 달력 호출(약 200) · EDGAR.
- 2단계: 조건 ① 의 「`remaining` 최솟값 ≥ `limit` 의 절반」 이 미달(0 < 0.5)이라 부르지 않았다. 승인 조건을 Manager 가 고쳐 읽지 않는다 — 사람에게 물었다.
- 찾은 것: 조건 ① 은 `limit` 1 인 끝점이 있으면 충족할 수 없다(추론 — 계측 줄이 끝점을 가르지 않아 직접 재지는 못함). 계측의 빈 곳은 「끝점별 `remaining` 최솟값」 이다.
- 상태 폴더 확인(외부 호출 0): `count.py` rc 0 · `verify` rc 0 · `report` rc 0 — 전날과 같다.

## 86. `make sdd-check` · `make gate` · strict 검증(2026-12-22 17:33 ~ 17:36 KST, 사람 요청)

- 원문 `analysis/measurements/6.1-gate-2026-12-22.txt`.
- `make sdd-check`: 두 번 실패한 뒤 rc 0. ① 작업 트리 전용 `.sdd/.venv` 없음 → `make sdd-infra`. ② PM 검사 「active change has no Story」 → `STORY-TOS-a233`(FEAT-TOS-011) 등록 · tracker 재생성(`877f602da`). Story 가 없던 것은 change 를 연 날부터의 빈 곳이다 — 종결(6.1) 전에 찾았다.
- `make gate`: rc 2 — 2/11 「미완료 태스크 20 건」 에서 멈춤(예상한 끝). 3 ~ 11단계는 돌지 않았다.
- `openspec validate --strict`(이 change): rc 0.
- 게이트 시험 단계에 해당하는 명령은 §84 의 결과(`d026ef76b`, `make test` · `test-seams` · `test-race` · `vet` 모두 rc 0)가 가장 최근이다. 그 뒤 커밋은 문서 · PM 파일뿐이라 다시 돌리지 않았다.

## 87. US 2단계 실호출(2026-12-22 18:14 KST) — 429 0회 · 신호 단계 씀 · EDGAR 0(Manager 직접)

- 원문 `analysis/measurements/5.2-us-step2-2026-12-22.txt` · 결정 기록 design D10 158.
- 부르기 전 확인: 사람 승인 「네」(D10 158) · 시각 18:14 KST(창 안 · 21:00 전) · HEAD `ff1fe0e2b` · 1단계 HEAD 와 코드 차이 0(`git diff --stat 718453155 HEAD -- tools internal go.mod go.sum` 빈 출력).
- 결과: 요청 1129 · 200×1129 · 429 0 · rc 0 · 334.6초. 신호 단계가 쓰였고 `verify` 가 두 단계를 바이트 동일로 판정했다.
- 간격기: 1129 요청 규모에서도 429 를 내지 않았다. 쉰 시간 합 166.6초(끝점별 97.6 + 53.3 + 3.2 + 10.5 + 2.0).
- 창 확인: 한 번의 실행으로 끝나지 않는다(시간 상한에서 멈춤 — 200봉 가운데 76번째까지). 설계대로다(D10 135 — 끝날 때까지 새 매수 0). 끝까지 걸리는 실행 횟수는 아직 못 쟀다.
- 봉 결함 0(종목 일봉 123,979) — 「넓은 관계 검사를 넣을지」(D10 124 · 125 1번)는 US 일봉 기준으로 넣을 근거가 없다. 분봉은 지수 200봉만 봤다(종목 분봉은 체결이 없어 받지 않음).
- **빈 곳 — EDGAR**: 지난 날짜(2026-12-18)를 불러서 그 단계가 메우기가 됐고 공시 실호출이 0 이었다. 5.2 의 US 공시 항목(Form 4 · 실적 구간 · 채점 · EDGAR 호출 수)은 재지 못했다. 원인은 실행 날짜 선택이다(Manager 가 승인 요청 때 이 결과를 말하지 않음). 재려면 미국 현지 오늘을 D 로 부르는 실행 — KST 06:30 ~ 08:30, 새 승인.
- 상태 폴더는 시험용이다. 운영 상태 폴더는 만들지 않았고 타이머도 등록하지 않았다(5.3 은 그대로).

## 88. US 실호출 — EDGAR 첫 실측(2026-12-23 06:31 KST) — 429 0회 · EDGAR 207 요청 · 채점 평가 10 / 결측 14(Manager 직접)

- 승인: 사람 묶음 승인(design D10 160 ②) · 상한 3000(D10 159 「3000으로」). 실행 날짜 2026-12-22 는 실행 때의 미국 현지 오늘 — 메우기가 아니다. HEAD `583536f84`, 코드 변경 0.
- 결과: rc 0 · 공식 API 2133 요청 · 200×2133 · 429 0 · EDGAR HTTP 시도 207 · 469.8초. `verify` 6 단계 바이트 동일 · 봉 결함 0(종목 일봉 371,961).
- 처음 잰 것: EDGAR 호출 수(후보 24종목에 207 — 종목당 약 8.6) · 공시 캐시 199파일 107M · 레인 A 채점(평가 10 · 결측 14) · 실적 구간 · Form 4(플래그 0 · 확인 불가 1) · 논리 손절 사유 1(HON 분기 영업적자 전환).
- **볼 것 — 결측 14 / 24**: 후보의 절반 넘게 채점이 안 됐다. 사유는 항목 입력 결측(`item2` 6 · `item3` 7 · `item4` 3 · `item6` 1)과 companyfacts 모양(`schema` 2 · `unmeasured_shape` 2)이다. 이것이 회사 쪽 공시 모양 때문인지 도구의 개념 목록이 좁아서인지는 아직 가르지 않았다 — 종목별 사유를 상태 폴더에서 뽑아 봐야 한다(외부 호출 0 으로 가능). 판정 규칙을 바꾸는 일이면 착수 전에 보고한다.
- **결측 14종목을 종목별로 가름(측정 파일 4절 — `lanea_missing.py`, 외부 호출 0)**. 세 묶음이다.
  - 보고서를 못 읽은 5종목: CNQ · WPM(`companyfacts_unmeasured_shape`) · ALAB · VG(`companyfacts_schema`) · AER(`no_periodic_report`). 채점까지 가지 못했다.
  - 부채총계만 빠진 3종목: UPS · HON · ROK(`total_liabilities` — 최신 분기 하나). 다른 항목은 채점됐다.
  - 매출 · 영업이익 · 지배주주 순이익이 빠진 6종목: PEP · ELV · CMI · KR · CIEN · ALNY. 빠진 기간이 여럿이다(PEP 는 매출 · 영업이익이 본 기간 전부).
  - 원인 확인(design D10 163 · 측정 파일 5 ~ 7절 — `edgar_concept_probe.py`, 외부 호출 0): 9종목은 개념 이름(매출 `Revenues` 4 · 부채총계 미기재 3 · 순이익 1 · 영업이익 1)과 회계 달력(PEP · KR 의 12 · 16주 분기 — 기간 ± 7일 규칙)과 EDGAR 자료 공백(ALNY 2026 Q1)이 섞여 있다. 5종목 가운데 CNQ · WPM · AER 은 40-F · 20-F 만 내는 외국 기업이고, ALAB · VG 는 원인을 못 갈랐다(형식 오류의 세부 사유와 원문이 남지 않음). 규칙 변경 제안 다섯은 D10 163 에 적었고 사람 결정을 기다린다.
- 창 확인은 161 / 200 봉 — 아직 안 끝났다. 국면 판정 불가가 3일 연속이라 리포트가 경고를 낸다(설계대로 — D10 135).
- 실행 방법이 바뀌었다: 세션의 배경 작업 대신 일회용 systemd 사용자 타이머(D10 161 — 전날 메우기 실행이 세션 종료로 끊김). 상시 타이머는 등록하지 않았다(5.3 은 그대로).

## 89. EDGAR 채점 입력 규칙 변경 — 제안 다섯 반영(2026-12-23) — 캐시 재채점 10 → 15 · 변이 36 / 36(Manager 직접)

- 승인: 사람(2026-12-23 「제안 1~5 전부 승인합니다 …」 — design D10 164 에 원문). 코드 `029fde5c8`, 규칙 판 `2026-12-23`. 외부 호출 0.
- 바꾼 것: 매출 2순위 `Revenues` · 지배주주 순이익 2순위 `NetIncomeLossAvailableToCommonStockholdersBasic` · `Liabilities` 가 없을 때 부채총계 유도 · 재무 항목의 기간 허용 폭 ± 28일 · 근거 기록(`input_notes`)과 리포트 두 줄. 주당 배당의 ± 7일, ROK 영업이익, 20-F · 40-F 는 그대로다.
- **실측(캐시 재채점 — 측정 파일 `analysis/measurements/5.2-edgar-concepts-rescore-2026-12-23.txt`)**: 2026-12-22 US 후보 24종목에서 결측 없는 종목 10 → 15(추정과 같음 — PEP · UPS · HON · CMI · CIEN). 원래 채점되던 10종목 기록 그대로 · 배당 결과가 바뀐 종목 0 · 새 코드로 기존 상태 폴더 `verify` rc 0 「6 단계 바이트 동일」.
- 사람이 요청한 기록: 부채총계 유도 사용 종목과 산식(UPS · HON · ROK · NXPI — `LiabilitiesAndStockholdersEquity - StockholdersEquity`), 옛 ± 7일 밖 실제 일수(PEP 83 · 167 · 251일, KR 111 · 195일). 둘 다 리포트 줄 · 단계 기록 · 측정 파일에 남는다.
- 검증: 도구 패키지 시험 rc 0(132.0초) · `TestA166WiringCensus` rc 0 · `go vet` rc 0 · 변이 36 / 36 CAUGHT(기록 `analysis/mutation/5.2-edgar-concepts-mutation-2026-12-23.txt`). 전체 게이트는 돌리지 않았다(요청 없음).
- 리뷰(Manager 가 diff `abd9b0eba..029fde5c8` 를 직접 읽음 — 경량, 도구 코드): 막는 지적 0. 적어 둘 것 넷.
  - **유도한 부채총계가 실제보다 작게 나올 수 있다.** 두 길이 다 있는 자리의 대조에서 유도가 작은 자리 194(회사 3 — 전부 5% 미만). 부채비율 문턱 바로 위의 회사가 문턱 아래로 읽힐 수 있다. 유도가 큰 자리는 949(보수 방향)다. 유도를 쓴 종목은 리포트에 이름이 남는다.
  - 한 회사 안에서 해마다 개념이 섞이면(CMI 매출 — 2025 `Revenues`, 2026 1순위) 전년 대비 증가율이 두 개념의 차이만큼 틀어질 수 있다(대조에서 차이는 전부 5% 미만).
  - 읽는 개념이 늘어 `latest_report_dropped`(채점 안 함 — 보수 방향)에 걸리는 종목이 늘 수 있다. 캐시 20개 회사에서는 0 이었다.
  - 리포트의 「옛 ± 7일 밖 기간」 일수는 글자 순으로 늘어선다(예 `167 · 251 · 83`). 뜻은 같아 고치지 않았다.
- 절차 어긋남: 구현을 시험보다 먼저 썼다. RED 는 구현 전 커밋에서 따로 확인했다(`analysis/tdd/5.2-edgar-concepts-red.txt`). 변이 판은 시작 둘을 무효로 버렸다(기대 커밋 값 오타 · `-trimpath`) — 변이 0개 실행, 채택한 결과 없음.
- 남은 결측 9종목: ELV(배당 — 후속 확인 항목) · ROK(영업이익) · KR(2025 FY 를 두 접수가 주장) · ALNY(2026 Q1 자료 없음) · AER(20-F) · CNQ · WPM · ALAB · VG(형식 오류 — ALAB · VG 의 세부 사유는 다음 실호출 기록에서 확인).
- 재지 못한 것: 실호출에서의 새 규칙(2026-12-24 06:31 KST 회차가 처음) · 캐시에 원문이 없는 4종목 · 2순위 길만 있는 회사에서 두 길의 실제 차이.

## 90. D10 164 코드(`029fde5c8`)의 사후 적대 리뷰 — 지적 9(막음 3) · 결정 없이 고친 여섯(`0dd23caa5`) · 사람 결정 셋(2026-12-23)

- 대상과 까닭: `029fde5c8` 은 Manager 가 직접 쓴 판정 변경이다. 사람 지시(2026-12-23 「각 구현에이전트별 적대적 리뷰 에이전트를 별도로 구성하여 리뷰 완료 후 gstack 리뷰 한번 더」)에 따라 사후에 별도 Opus 적대 리뷰를 받았다. 리뷰어는 읽기 전용이고 실험은 분리 작업 폴더에서만 했다.
- **§89 정정**: §89 는 「막는 지적 0」 이라고 적었다. 그것은 Manager 자체 검토의 결론이었고 이 리뷰로 뒤집혔다. §89 의 「배당 결과가 바뀐 종목 0」 은 하네스가 항목 5 를 봐서 근거가 없었다(다시 잰 값도 0 — 아래).
- 지적과 처분(Manager 가 코드 · 캐시로 다시 확인한 것은 「확인」 으로 적음):
  1. [막음] 보고서마다 개념을 따로 골라, 다른 개념끼리 빼고 더한 값으로 채점한다. 분기 값은 누적 값 둘의 차이라 개념 차이가 한 분기에 몰린다(리뷰어 재현: 차이 2% 가 분기 값에서 6% → 항목 2 가 0점에서 1점, 순이익 TTM 으로 항목 3 이 1점에서 2점).
     확인: CMI 의 매출은 2025 보고서 넷이 `Revenues` 만, 2026 보고서 셋이 1순위만이다(캐시 — 이름 · 유무만 봄). **처분: 사람 결정 1-1 — 섞이면 결측(design D10 165 (나))**.
  2. [막음] 넓힌 기간 폭과 2순위 개념이 US 논리 손절(종이 장부의 매도 판정)도 바꾼다. D10 164 는 「채점 입력」 이라고만 적었고 논리 손절 기록에는 근거 칸이 없다(리뷰어 재현: 폭 28 에서 `operating_loss_turn`, 폭 7 에서 판정 불가).
     확인: `laneALogicUS` 가 `ds.edgarCompanyFacts` 를 읽는다(`assemble_lanea_logic.go`). **처분: 사람 결정 2-1 — 그대로 적용하고 근거를 논리 손절 기록에 남김(D10 165 (마))**.
  3. [막음 — 기록이 거짓] `cache_rescore_test.go` 가 `it.Item == 5` 를 봤다. 배당은 항목 6 이다(`score.go`). **처분: 고침(`0dd23caa5`) · 다시 잼 — 배당 결과가 바뀐 종목 0**.
  4. [고칠 것] 자본총계가 음수면 부채총계 유도가 실패했다(`value_shape`) — 「도달 경로 없음」 주석이 틀렸다. **처분: 고침(`edgarDecimalSub` 가 부호를 받음). 자본 잠식 회사의 항목 4 는 「채점됨 · 0점」 이 된다**.
  5. [고칠 것] 「부채총계 유도」 기록에 채점이 읽지 않은 보고서의 유도가 들어갔다(NXPI). **처분: 고침 — 최신 보고서 것만 적음**.
  6. [고칠 것] 기간 폭 · 일수 기록 시험이 매출만 쟀다(리뷰어 변이 둘 생존). **처분: 흐름 항목 셋으로 넓힘**.
  7. [고칠 것] 「`Liabilities` 없음」 표지를 보고서 루프 밖으로 옮긴 변이가 살아남았다(코드는 맞음). **처분: 시험 추가**.
  8. [참고] ± 28일이 온전하지 않은 기간을 받는다(1분기 63일 · 119일). 전년 63일 · 올해 119일이면 실적이 같아도 항목 2 가 만점이다. **처분: 사람 결정 3-1 — 단독 분기 일수 차이가 7일을 넘으면 항목 2 결측(D10 165 (다))**.
  9. [참고] 자본총계가 충돌일 때 부채 사유가 `concept_absent` 로 적힌다(판정은 맞고 글자만 다름). **처분: 고치지 않음 — 사람 승인 「자본총계 충돌 사유 글자는 건너뛰기 승인」**.
  - 그 밖 생존 변이 둘(유도 뺄셈이 음수 자본을 받음 · 합계 개념을 접수 · 기말 계산에서 뺌)은 4번 수리와 고정 시험(`TestEdgarLSECountsTowardAccessions`)으로 닫았다.
  - 리뷰어가 확인한 것: 근거 기록(`InputNotes` · `WideDays`)은 판정 · 해시에 새지 않는다. 형식 오류 세부에 본문 값 · 비밀이 실리는 길은 찾지 못했다. KR 경로는 영향이 없다(코드로). 읽는 개념 증가의 부작용은 만든 입력에서 전부 보수 방향이었다.
- 결정 없이 고친 여섯(Opus 구현, `0dd23caa5`): 3 · 4 · 5 · 6 · 7 번과 합계 개념 고정 시험. 시험 먼저(RED 기록 `analysis/tdd/5.2-edgar-concepts-fix-a-red.txt`). 고정 시험 셋은 변이를 손으로 넣어 실패를 확인했다. 검증: 도구 패키지 시험 rc 0(130.7초) · `TestA166WiringCensus` rc 0 · `go vet` rc 0 · gofmt 출력 없음. 간단한 수리라 이 로트만의 리뷰는 두지 않았고, 다음 로트의 적대 리뷰가 두 로트의 diff 를 함께 본다.
- Manager 재측정(외부 호출 0, `0dd23caa5`, 2026-12-22 US 후보 24종목): 결측 없는 종목 10 → 15 · 기록이 그대로인 종목 12 · 원문이 캐시에 없는 종목 4 · 배당(항목 6) 결과가 바뀐 종목 0 · 부채총계 유도 기록 UPS · HON · ROK.

## 91. 로트 A + 결정 셋(`583a7b29d..7331737dd`)의 둘째 적대 리뷰 — 지적 7(막음 1) · 리뷰어 변이 15 중 생존 6 · 수리 로트 C(2026-12-23)

- 대상: `0dd23caa5`(결정 없이 고친 여섯) + `7331737dd`(사람 결정 「1-1, 2-1, 3-1」, 규칙 판 `2026-12-23b`). 구현자와 다른 Opus 에이전트가 분리 워크트리에서 읽기 전용으로 봤다(무변이 대조군 rc 0 · 126.7초, 끝난 뒤 워크트리 삭제 — Manager 가 `git worktree list` 로 확인).
- 결론: **채점 · 매도 판정이 틀리는 입력은 찾지 못했다.** 막음 1 은 판정이 아니라 기록 · 리포트 건수가 사실과 다른 것이다.
- 지적과 처분(Manager 가 코드 · 측정 원문으로 다시 확인한 것은 「확인」 으로 적음):
  1. [막음 — 기록이 사실과 다름] 채점 근거 기록(`laneAInputNotes`)이 회계연도로만 걸러, 채점이 읽지 않은 보고서 · 항목도 적는다(최신 Q3 이면 전년 Q1 전부 · 전년 H1 의 순이익, 최신 FY 이면 전년 Q1 · H1 전부 · 전년 Q3 · FY 의 순이익).
     확인: `assemble_lanea_notes.go` 의 거름은 `FiscalYear < lastFY-1` 하나뿐이다. 재측정 원문(`5.2-edgar-concepts-rescore-b-2026-12-23.txt`)에 PEP(최신 2026 Q3)의 `2025 Q1`, CIEN(최신 2026 FY)의 `2025 Q1` · `2025 H1` 이 적혀 있다. D10 164 ④ 의 문장 「채점이 읽는 보고서들(최신 회계연도와 그 전 해)」 이 틀렸다. **처분: 고침 — 채점이 실제로 읽은 (접수번호, 항목)만 적음(design D10 166 (가)). 판정 불변 · 규칙 판 그대로.**
  2. [고칠 것] 결정 3 의 단독 분기 일수가 최신 3분기 · 사업보고서에서 시험되지 않는다(변이 A01 · A02 생존). 코드는 맞다(리뷰어 시험 Q3 둘 · FY 다섯 통과). FY 픽스처는 판정일 때문에 조용히 Q3 로 내려가는 함정이 있다. **처분: 시험 추가 + 도우미에 최신 보고서 단언.**
  3. [고칠 것] 항목 3 의 영업이익 섞임이 시험되지 않는다(변이 A06 생존). 지금은 영업이익 개념이 하나라 실제 영향 0. **처분: 시험 추가.**
  4. [고칠 것] 재채점 하네스의 「값을 찍지 않음」 시험이 값이 샐 수 있는 줄(「배당 결과 바뀜」)을 지나가지 않는다(변이 A05 생존). 지금 코드는 새지 않는다. **처분: 그 줄이 만들어지는 합성 사례로 단언.**
  5. [고칠 것] 하네스의 논리 손절 비교가 「→ 판정 불가」 방향에서 고정되지 않았다(변이 A15 생존). 논리 손절이 이미 판정 불가일 때 섞임 까닭을 같이 적는지도 고정되지 않았다(변이 A04 생존 — 판정은 같고 기록만 빠짐). 하네스는 사유 글자만 견줘, 결측 까닭만 바뀐 종목이 「같음」 이다. **처분: 시험 추가 + 결측 까닭만 바뀐 종목 수를 따로 한 줄로 셈.**
  6. [참고] 섞임 규칙은 TTM 에서 빼고 더해져 사라지는 중간 누적(올해 Q1 · H1)의 개념만 달라도 결측으로 닫는다. 결정 1 원문과 맞고 보수 방향이다. 14주 분기(차이 7)에 하루가 더 어긋나면 기간 결측이다(실제 사례는 모름). **처분: 고치지 않음 — 사람에게 보고.**
  7. [참고] 논리 손절 기록은 `input_notes` 만으로 「2순위를 안 씀」 과 「판정까지 못 감」 이 갈리지 않는다(`missing` 을 같이 봐야 함). **처분: 고치지 않음 — 사람에게 보고.**
- 리뷰어가 확인하고 문제없던 것: KR 불변(근거 없는 난수 입력 40,000건의 `LogicStopDecide` · `ScoreEvaluate` 직렬화 해시가 두 커밋에서 같음) · 섞임을 우회하는 길 없음 · US 에서 한쪽 일수만 0 인 길 없음 · `FlowDays` 는 직렬화로 잃지 않음 · 논리 손절의 섞임은 확정된 ② · ③ 을 가리지 않음 · 「결정 3 은 논리 손절에 적용할 자리가 없다」 가 코드로 맞음 · 음수 자본의 항목 4 는 `Liabilities` 를 직접 적은 회사와 같은 판정 · 새 필드는 모두 `omitempty` 또는 `json:"-"` · 규칙 판 올림 여섯 단계 전부 됨(앞 판 sha256 `240059ce…`, 새 판 `231dc1e0…`, 두 파일 차이는 「판」 · 「version」 두 줄) · 전역 개념 표를 바꾸는 시험은 `t.Parallel` 0건이라 간섭 없음(병렬 시험이 생기면 깨짐).
- 리뷰어가 보지 못한 것: 실제 상태 폴더 · 캐시와 그 `verify`(금지) · 측정 수치 재현 · 구현자 변이의 재실행 · AST 증거 대조 · 타이머 · 저장소 전체 시험 · `make gate`.
- 수리 로트 C(Opus 구현, `1966bc0cf` — design D10 166): 채점 결과가 항목 2 · 3 · 4 의 읽은 값(`ScoreResult.Read`, `json:"-"`)을 싣고 `laneAInputNotes(reports, read)` 가 (접수번호, 항목)이 그 안에 있는 자리만 적는다. 해 거름 · 부채총계 특례 · `laneALogicNotes` 는 지웠다(논리 손절도 같은 함수에 `OperatingFacts` 를 넘김 — 명세는 「같은 거름을 쓴다」 였고 함수 삭제는 구현자 판단, 기존 시험 `TestAssembleUSLogicStopBasis` 는 고치지 않고 통과). 판정 코드는 `res.Read = append(…)` 세 줄과 `take()` 받는 변수 하나뿐이다(Manager 가 diff 로 확인). 리포트 골든 불변 · 규칙 판 `2026-12-23b` 그대로. 구현자 검사: build rc 0 · gofmt 출력 없음 · vet rc 0 · 도구 시험 rc 0(130.656초) · `TestA166WiringCensus` rc 0. RED 기록 `analysis/tdd/5.2-edgar-concepts-fix-c-red.txt`(새 시험 `TestInputNotesOnlyWhatScoringRead` 네 사례 · `TestCacheRescoreHarness` 다섯 건이 수리 전 코드에서 실패 — 나머지 보강 시험은 기존 동작을 고정하는 것이라 근거는 변이다).
- Manager 재측정(외부 호출 0, `1966bc0cf`, 2026-12-22 US 후보 24종목): 채점 결측 없는 종목 10 → 14 · 배당 결과가 바뀐 종목 0 · 논리 손절 판정이 달라진 종목 2(PEP · KR) · 결측 까닭만 바뀐 종목 0. 앞 측정(`7331737dd`)과 견주면 근거 기록 칸을 뺀 모든 줄이 같다(diff 0줄). 근거 기록이 달라진 종목은 PEP · ELV · CMI · KR · CIEN — PEP 의 `2025 Q1` 과 CIEN 의 `2025 Q1` · `2025 H1` 이 빠졌다. 원문 `analysis/measurements/5.2-edgar-concepts-rescore-c-2026-12-23.txt`.
- gstack 리뷰 1회(`583a7b29d..1966bc0cf`, inline — 전문가 다중 에이전트 · 외부 리뷰 · 자동 수정은 끔): **막음 0 · 참고 3**. 판정이 명세 165 · 166 과 어긋나는 입력은 찾지 못함.
  1. 채점이 `score_error` 로 끝나면(예: 주당 배당이 음수 — `edgarValShape` 는 음수를 받고 `parseDecimal` 은 거절) 이미 읽은 값의 근거 기록이 통째로 사라지고, 주석 「읽은 목록이 없음」 이 사실과 다르다. Manager 확인: `ScoreEvaluate` 는 항목 6 의 오류에서 채워진 `res` 를 돌려주고 `(*LaneAScore).score` 가 버렸다. **처분: 고침(`ac8fbfcd5`).**
  2. design 166 이 인용한 측정 파일이 미추적이고 runbook 이 정정 전 측정 파일을 가리킨다. **처분: 측정 파일 b · c 커밋 · runbook 참조 교체(`ac8fbfcd5`).**
  3. 주석 넷이 넓어진 쓰임(논리 손절 근거도 같은 타입 · 같은 목록)을 따라오지 못했다. **처분: 문장만 고침(`ac8fbfcd5`).**
- 수리 로트 C 에 대한 셋째 적대 리뷰(`7331737dd..1966bc0cf`, 별도 Opus · 분리 워크트리 · 무변이 대조군 rc 0 129초): **막음 0 · 고칠 것 3 · 참고 2**. 채점 · 매도 판정이 틀리는 입력은 찾지 못함.
  - 판정 불변: 근거 없음(KR) · 있음 각각 난수 60,000건에서 `LogicStopDecide` · `ScoreEvaluate` 의 직렬화와 오류 문구 해시가 두 커밋에서 같다. US 조립 1,500건에서 `input_notes` 를 뺀 채점 기록이 1,500 / 1,500 같고, 근거는 더해진 것 0 · 빠진 것 7,519 · 순서 그대로. 논리 손절 근거는 옛 · 새 1,500 / 1,500 같다.
  - 기록 = 읽은 값: 읽기를 계측해 견준 1,500건에서 `score_error` 194건 말고는 빠짐 · 넘침 0.
  - 지적 1 · 2: `score_error` 갈래(gstack 1번과 같음)와 그 nil 가드를 지키는 시험 없음(가드를 지우면 음수 배당 입력에서 panic — 변이 B08 생존). **처분: `ac8fbfcd5` 의 수리로 가드 자체가 없어짐 + 음수 배당 시험.**
  - 지적 3: 「결측으로 끝나도 읽은 값은 적음」 이 항목 3 의 입력 결측에서만 고정됨(변이 B01 · B03 ~ B07, 논리 손절 쪽 B12 · B13 생존). **처분: 시험 사례 추가.**
  - 지적 4(참고): 하네스의 「원문이 캐시에 없음」 갈래에 시험 없음(B11 생존). **처분: 사례 추가.**
  - 지적 5(참고): 옮긴 변이 M25 가 원래보다 잡기 쉬움. **처분: 원래 뜻(2년 이상 옛 보고서만 거르지 않음)의 글자로 바꿈.**
  - 리뷰어 변이 13 가운데 생존 10(B01 · B03 ~ B08 · B11 ~ B13) · 잡힘 3.
- 수리 로트 D(Opus 구현, `ac8fbfcd5`): `(*LaneAScore).score` 가 읽은 값(`[]ValFact`)을 돌려주고 `laneAScoreUS` 가 오류 여부와 무관하게 근거를 적는다(nil 가드와 틀린 주석 삭제). KR 호출 자리는 돌려준 값을 버린다. 판정 · 결측 사유 · 규칙 판 불변, 리포트 골든 불변. 새 시험: `TestInputNotesKeptOnScoreError`(음수 배당 — 양수일 때와 같은 근거 · `score` nil · `missing` 은 `score_error` 하나, 관측가 0 — 읽기 전 오류라 근거 없음) · `TestScoreReadUpToError` · `TestInputNotesOnlyWhatScoringRead` 에 여섯 사례 · `TestAssembleUSLogicStopBasis` 에 둘 · `TestCacheRescoreHarness` 에 하나. 구현자 검사: build rc 0 · gofmt 출력 없음 · vet rc 0 · 도구 시험 rc 0(126.175초) · `TestA166WiringCensus` rc 0. 이 로트에는 별도 적대 리뷰를 붙이지 않았다 — 생산 변경이 함수 하나의 반환값이고 Manager 가 diff 로 확인함(사람 지시 「간단한건 리뷰 할 필요 없음」).
  - 남는 한계(구현자 보고, 코드로 읽음): 한 항목을 읽는 도중 오류가 나면 그 항목에서 이미 읽은 값은 근거에 들어가지 않는다(그 앞에서 끝난 항목까지만). US 에서는 해석기가 값 모양을 먼저 걸러 이 길에 닿는 입력을 찾지 못했다.
  - 변이 B08(nil 가드 삭제)은 목록에 넣지 않았다 — 대상 줄이 수리로 없어졌다. 같은 입력은 U01(오류 때 읽은 목록을 버림)과 `TestInputNotesKeptOnScoreError` 가 잰다.
- 변이 판(Manager 실행, `ac8fbfcd5`, 분리 워크트리 · 메모리 상한 6G · 전용 캐시 · `-trimpath` 없음, 한 번에 한 판): 시작 2026-12-23 17:49:52 KST · 끝 22:01:29 KST. 변이 97 = 앞 판의 65(M 28 · N 8 · R 6 · S 23) + 둘째 리뷰어 A 15 + 근거 기록 T 7 + 오류 갈래 U 1 + 셋째 리뷰어 B 9. 변이마다 도구 시험 전체 + `TestA166WiringCensus`. 대조군 앞 · 뒤 GREEN(census rc 0 · 도구 시험 rc 0 · 빌드 실패 없음). **집계 CAUGHT 97 · 생존 0 · 무효 0.** 97개 모두 이름 있는 시험의 실패로 잡혔다(빌드 실패 · panic · 미적용으로 센 것 0 — Manager 가 출력에서 따로 셈). DISK 여유 329.0 → 322.2 GB(10개마다 기록). 끝난 뒤 `git status` 빈 것, 워크트리 · 캐시 폴더 삭제. 원문 `analysis/mutation/5.2-edgar-concepts-mutation-b-2026-12-23.txt`.
- 최종 재측정(Manager, 외부 호출 0, `ac8fbfcd5`): rc 0. `1966bc0cf` 측정과 견주면 시험 시간 줄 둘 말고 모든 줄이 같다 — 결측 없는 종목 10 → 14 · 논리 손절 판정이 달라진 종목 2(PEP · KR, 둘 다 「판정 불가 → 사유 없음」) · 배당 결과가 바뀐 종목 0 · 결측 까닭만 바뀐 종목 0. 측정 원문은 c 파일 그대로다.
- 타이머(사람 지시 「변이 판(생존 0)까지 마친 뒤 … 재등록」): 옛 기준(`583536f84…`)의 `a233-us-run-1224` 를 멈추고 `a233-us-run-1224b` 를 등록했다(2026-12-24 00:28 KST 등록 · 실행 06:31:00 KST · 실행 날짜 2026-12-23 · `--max-calls 3000 --max-edgar-calls 2000` · 코드 기준 `ac8fbfcd5`). 등록 직후 가드 조건을 미리 봤다 — 기준과 HEAD 사이 코드 diff rc 0 · 코드 작업 트리 깨끗. 이 기록 커밋은 문서뿐이라 가드(`tools internal go.mod go.sum`)에 걸리지 않는다.
- 재지 못한 것: 실호출에서의 새 규칙(2026-12-24 06:31 KST 회차가 처음) · EDGAR 429 · KR 전부 · 원문이 캐시에 없는 4종목(CNQ · WPM · ALAB · VG) · 한 항목을 읽는 도중 오류가 나는 길 · 저장소 전체 시험 · `make gate`(둘 다 이 작업에서 요청받지 않음).

## 92. US 실호출 둘째 회차 — 새 채점 규칙의 첫 실측 · 창 확인 완료 · 묶음 승인 ② 종료(2026-12-24 06:31 KST, Manager 직접)

- 승인: 사람 묶음 승인(design D10 160 ②) · 상한 3000 / EDGAR 2000. 실행 날짜 2026-12-23 은 실행 때의 미국 현지 오늘이다. 타이머 `a233-us-run-1224b`(코드 기준 `ac8fbfcd5`, 실행 때 HEAD `1aa0de493` — 그 사이는 문서 커밋뿐이라 가드 통과). 규칙 판 `2026-12-23b`.
- 결과: rc 0 · 283.9초(빌드 포함) · 공식 API 1042 요청 · 200×1042 · **429 0** · 전송 오류 0 · 토큰 발급 1 · EDGAR HTTP 시도 342 / 2000. `verify` 8 단계 바이트 동일 · 봉 결함 0(종목 일봉 495,964). 원문 `analysis/measurements/5.2-us-run-2026-12-24.txt`.
- **창 확인 완료**: 출력 「멈춘 이유 완료」 · 200봉 가운데 200번째 봉까지 · 구멍 0. 국면이 처음 판정됐다 — 중립(앞 3일은 `index_window_unverified`). **묶음 승인 ② 는 조건(「창 확인이 끝날 때까지」)대로 여기서 끝난다.** 등록된 a233 타이머 0. 다음 US 실호출은 새 사람 승인이 필요하다.
- 채점(2026-12-23 신호 단계, 후보 53종목 — `lanea_missing.py`): 결측 없음 22 · 결측 있음 31. 후보 구성이 2026-12-22(24종목)와 달라 재채점의 10 → 14 와 바로 견주지 않는다. 결측 31 을 까닭으로 가름:
  - 보고서를 못 읽음 11: XOM · BN · ALAB(`companyfacts_schema`) · UBS · CM · CNQ · WPM(`companyfacts_unmeasured_shape`) · CP · FTS(`no_periodic_report`) · FDX · COHR(`latest_report_dropped`).
  - 영업이익 입력 결측 9: BAC · MS · GS · ETN · NEM · KKR · DVN · BKR · RKT(MS · GS · RKT 는 매출도, BAC · DVN · BKR 은 배당도).
  - 매출 입력 결측 3: XEL · DTE · HAL(HAL 은 배당도).
  - 배당만 결측 4: INTC · VRT · IR · TSN(`dps_absent_with_history`).
  - 자본총계 입력 결측 2: QCOM · MRSH(항목 3).
  - 2025 사업보고서 결측 1: KR(항목 3 — 두 접수가 같은 기간을 주장, §89 와 같은 까닭).
  - 개념 섞임 1: FCX(`item3_concept_mixed` — 지배주주 순이익을 2순위 `NetIncomeLossAvailableToCommonStockholdersBasic` 로 읽은 보고서가 섞임). 사람 결정 1-1 이 실호출에서 처음 걸린 사례다.
- 새 규칙의 근거 기록(리포트 줄 — 종목 · 일): 부채총계 유도 12(AMGN · BKR · CMS · DTE · DVN · ETN · INTC · TSN · UAL · XEL · XPO, 비지배 포함 자본으로 MRSH) · 매출 2순위 6(BAC · CIEN · GLW · KKR · NVDA · QCOM) · 그 밖 2순위 1(FCX) · 옛 ± 7일 밖 1(KR: 111 · 195일) · 개념 섞임 결측 1(FCX 항목 3) · 전년 기간 차이 결측 0.
- **형식 오류 세부가 남는다(§88 의 후속 확인 항목)**: 기록 7 — `companyfacts: json shape` 3(ALAB · BN · XOM) · `companyfacts: us-gaap shape not in samples` 4(CM · CNQ · UBS · WPM). ALAB 의 세부는 `json shape` 다. VG 는 이날 후보에 없어 확인하지 못했다.
- 논리 손절(이날 53종목): 판정 불가 20 · 새 사유 0. KR 은 2026 상반기 누적 195일을 근거로 판정됐다(재채점 예측과 같음). 2순위 개념 0 · 개념 섞임 판정 불가 0. 누적(4일)은 사유 1(2026-12-22 HON) · 판정 불가 121 · 사유 없음 48.
- 신호와 장부 주문(종이 장부 — 실주문 아님): 레인 A 500행 가운데 통과 7(AMGN · INTU · MO · MSFT · NSC · NVDA · RGLD). 계좌 A 의 진입 주문 2(MSFT · NVDA), 나머지 5 는 `daily_new_buy_limit`. 보유 0 · 청산 0. 장부 주문은 다음 실행의 체결 단계에서 채워진다 — 다음 실행이 없으면 그대로 남는다.
- 리포트의 「규칙 판 — 섞임」(옛 판 단계 6 · 새 판 단계 2)은 판을 올린 뒤의 예상된 표시다. 갭 프록시는 2026-12-22 · 12-23 이틀이 `gap_proxy_last_trade_early`(β 6 · 17) — 원인은 보지 않았다.
- 재지 못한 것: EDGAR 쪽 응답 코드별 건수(출력에 시도 수만 있음 — 429 면 즉시 중단하는 구조이고 rc 0) · VG · 2026-12-24(미국 조기 마감) 날짜의 실행 · 장부 주문의 체결 · KR 전부.

## 93. 매일 이어 가기 승인의 확인 셋 · 공시 응답 코드 계측(`c62123df4` · `a7d7ef4c9`) · KR 켜기(`d67263732`) — 적대 리뷰 둘 · 변이 11 / 11(2026-12-24)

대상: design D10 168 ~ 170. 구현은 Opus 셋(계측 · KR 스위치 · US 출력 시험 보강), 적대 리뷰는 별도 Opus 둘(계측 diff · KR 첫 실행 경로), 변이 판은 Manager 가 분리 워크트리에서 돌렸다. gstack 리뷰는 두지 않았다 — `not-applicable`: 계측은 세기만 하고 판정을 바꾸지 않으며, KR 스위치는 반환값 한 줄이고 적대 리뷰가 KR 경로 전체를 봤다(D10 168 · 169).

- **확인 1 — 2026-12-24 미국 조기 마감(13:00 ET)**: 폐장 시각은 상수가 아니라 공식 달력의 정규장 끝이다. `TestSessionCalendarInput`(13:00 ET 폐장) 재실행 rc 0. 재지 못한 것: 공식 달력이 그날의 끝을 실제로 13:00 으로 주는지(표본 없음 — 단독 달력 호출은 승인 밖). 2026-12-25 실행 뒤 그날 체결 단계 `inputs.json` 의 `fills.Cal.close` 로 확인한다.
- **확인 2 — 공시 HTTP 응답 코드별 건수**: 기존 출력에 없었다 → `c62123df4` 가 더했다(성공하면 `run: 공시 전송 계측 — 응답 200×N 404×N … · 전송 오류 N` 줄, 실패하면 오류 문구에 같은 내용). 세기만 하고 판정은 그대로다.
- **확인 3 — 갭 프록시 이틀 연속 판정 불가**: 조회 실패가 아니다. 대용 종목(ONEQ)의 분봉은 체결이 있는 분만 오는데 2026-12-22 · 12-23 은 10:00 ET 앞 마지막 체결이 각각 09:54 · 09:43 이라 상한(5분)을 넘었다. 그날은 지수 갭 조건을 적용하지 않고 `gap_not_applied` 만 남긴다(매수는 진행 — 승인된 규칙). 상한 · 대용 종목은 바꾸지 않았다(사람 결정 사항으로 보고함).
- **계측 diff 의 적대 리뷰(대상 `c62123df4`)**: 막는 지적 0 · 고칠 것 1 · 참고 5. 옛 코드(`39b1c9bf1`)와 새 코드를 18 상황(KR 신호 · US × 정상 · 404 · 429 · 401 · 403 · 503 · 302 · 500 · 비 JSON)에서 대조해 상태 폴더 · 공시 캐시의 모든 파일 sha256 · 공시 요청 순서 · 종료 코드가 같았다(달라진 것은 새 줄과 새 실패 문구뿐). 불변식 「코드별 합 + 전송 오류 = 시도 수」 는 진짜 `http.Transport` + 로컬 TLS 서버(HTTP/1.1 · HTTP/2 각 20 시도)에서 매번 성립. `-race` 경합 0.
  - 고칠 것 1 — run 수준 계측 시험 둘이 모두 KR 이라 「성공 줄을 KR 에서만 냄」 · 「실패 문구를 KR 에서만 붙임」 변이가 살아남았다. 매일 도는 것은 US 다. → `a7d7ef4c9` 가 US 시험 둘(`TestRunUSPrintsDiscMeterLine` · `TestRunUSFailureCarriesDiscMeter`)을 더했다(생산 Go 변경 0).
  - 참고(코드 변경 없음): 「전송 오류 0」 이어도 실패 사유가 `transport` · `timeout` 일 수 있다 — 200 머리 뒤 본문이 끊기거나 늦으면 200 칸에만 센다(runbook 에 한 문장 넣음, `a7d7ef4c9`) · 재사용한 HTTP/1.1 연결이 끊기면 Go 전송이 안에서 한 번 더 보내므로 시도 수와 서버가 받은 요청 수가 다를 수 있다(이 diff 전부터 같음 — D10 168 의 「서버로 보낸 요청마다」 는 그만큼 부정확하다) · 탭의 전송 오류에 주소를 싣는 변이는 출력에 닿지 않아 동등(오류 문구는 사유만 남김) · (nil, nil) 전송은 옛 코드와 같은 자리에서 panic(생산 전송은 이 값을 주지 않음).
- **KR 켜기(`d67263732`)**: `laneABDisc.Lanes()` 를 (true, true) 로. `run` 의 문은 그대로다. 기대값을 고친 기존 시험 둘은 모두 스위치의 직접 결과다 — `TestRunDisclosureArgs`(생산 Lanes 값 단언) · `TestRunRefusesWithoutDisclosureAssembler`(「생산 기본 KR 거부」 행을 레인 A 만 끼운 `laneADisc` 행으로 — 거부 기대는 유지). 새 시험 `TestRunKRProductionAssemblerPassesGate` 는 가짜로 바꾸지 않은 생산 조립기로 KR 체결 · 신호 회차를 끝까지 돌리고 신호 단계 입력에 레인 A · B 조립 기록이 둘 다 실린 것까지 본다. 도구 시험 전체 rc 0 · `TestA166WiringCensus` rc 0. **이제 코드에는 KR 실호출을 막는 장치가 없다 — 남은 방벽은 사람 승인 절차다(runbook 에 한 줄).** 등록된 타이머는 모두 US 용이다.
- **KR 첫 실행 경로의 적대 리뷰(대상 `c62123df4` 사본)**: 막음 0 · 고칠 것 3 · 알릴 것 10 — 처분은 D10 170. 감사의견 연도 선택(고칠 것 1)은 판정 변경이라 **사람 승인 대기**, 전환사채 목록의 빈 `stock_code` 행(고칠 것 2)은 첫 실행 뒤 캐시에서 세기로, 늦은 폐장일 안내(고칠 것 3)는 runbook 에 넣음(`a7d7ef4c9`).
- **변이 판(분리 워크트리 · 메모리 상한 6G · 무변이 대조군 앞뒤 GREEN · 변이마다 도구 시험 전체)**: 세 판 모두 `mut rc=0`, 생존 0 · 무효 0, 빌드 실패 · panic · 미적용 0, 끝난 뒤 워크트리 `git status` 빈 값.
  - 계측(`c62123df4`, 07:10:59 ~ 07:30:25 KST): X1 ~ X6 CAUGHT 6 · census 확인 6 PASS(기대). 원문 `analysis/mutation/5.2-disc-meter-mutation-2026-12-24.txt`.
  - KR 켜기(`a7d7ef4c9`, 07:38:53 ~ 07:50:16): K1(KR 을 다시 끔 — `TestRunDisclosureArgs` · `TestRunKRProductionAssemblerPassesGate`) · K2(문에서 KR 의 레인 B 요구를 뺌 — `TestRunRefusesWithoutDisclosureAssembler`) · K3(US 도 레인 B 요구 — 시험 9) CAUGHT 3 · census 확인 3 PASS(기대). 원문 `analysis/mutation/5.2-kr-on-mutation-2026-12-24.txt`.
  - US 출력 시험(`a7d7ef4c9`, 07:50:16 ~ 07:59:18): X7 · X8(리뷰어 생존 변이 둘) CAUGHT 2 · census 확인 2 PASS(기대). 원문 `analysis/mutation/5.2-disc-meter-us-mutation-2026-12-24.txt`.
  - DISK 여유 326.8 → 326.1 GB. 분리 워크트리와 전용 캐시는 지웠다.
- **US 타이머**: 여덟(KST 2026-12-25 · 12-29 · 12-30 · 12-31 · 2027-01-01 · 01-05 · 01-06 · 01-07 의 06:31)을 코드 기준 `a7d7ef4c9` 로 다시 등록했다(2026-12-24 07:42 KST). 도구 코드를 더 커밋하면 다시 등록해야 한다(기준과 다르면 호출 0 으로 멈춤).
- 재지 못한 것: 실호출에서의 계측 줄과 EDGAR 응답 코드 분포 · 2026-12-24 조기 마감일의 달력 응답 · KR 전부(실호출 0) · 저장소 전체 시험 · `make gate`.

## 94. KR 감사의견 연도 수리(`0cef23f6d` · `39eba7ade`) — 적대 리뷰 막음 0 · 리뷰어 생존 변이 셋을 시험으로 닫음 · 변이 9 / 9(2026-12-24)

대상: design D10 171 · 172. 사람 승인 「① 1 (승인)」 뒤 Opus 가 시험 먼저로 구현했고, 별도 Opus 가 적대 리뷰했고, 변이 판은 Manager 가 분리 워크트리에서 돌렸다. gstack 리뷰는 두지 않았다 — `not-applicable`(D10 171: 바뀌는 판정은 연도 선택 한 자리이고 적대 리뷰와 변이 판이 그 자리를 잰다).

- **수리(`0cef23f6d`)**: `krReport` 가 「사업보고서 응답이 있고 접수번호 날짜가 단계 날짜와 같아 값으로는 쓰지 않은」 연도를 `krPeriodic.sameDayFY` 에 적는다. `laneBLoad` 의 감사의견 호출만 `max(d.dpsYear, d.p.sameDayFY)` 로 묻는다. 재무 채점 · 최신 보고서 선택 · 배당 · 주식 총수의 연도는 그대로다. OpenDART 호출 수는 그대로다(당일 접수일 20건 — 수리 전 코드로 잰 값과 같음, `TestAuditYearAddsNoCalls`). 도구 시험 전체 rc 0 · `TestA166WiringCensus` rc 0. 기대값을 고친 기존 시험 0.
- **명세와 다른 점 둘(D10 172 에 정정)**: ① 범위 — `laneBLoad` 를 레인 A 의 KR 논리 손절도 부르므로 KR 두 레인에 적용된다 ② 방향 — 「보수 쪽으로만」 이 아니다. 지난해 비적정 + 당일 새 의견 「적정」 이면 제동이 하루 일찍 풀린다(리뷰어 재현). Manager 가 사람에게 정정해 알렸고 사람이 「지금 코드 그대로 — 당일 새 의견으로 판정」 을 골랐다.
- **적대 리뷰(대상 `0cef23f6d`)**: 막음 0 · 고칠 것 2(위 문장 정정 · 시험 구멍) · 알릴 것 3(D10 172 의 「알려진 한계」). 확인하고 문제없던 것: 옛 연도 정정본이 연도를 낮추지 않음 · 적어 둔 연도가 구조체 복사로 사라지지 않음 · 감사의견 캐시 키에 연도와 단계 날짜가 들어감 · 같은 날 재실행과 메우기는 호출 0 이고 단계 입력 바이트 동일 · 새 연도 원문이 캐시에 없으면 `audit_backfill_no_original` 결측 · `sameDayFY` 는 직렬화되지 않아 `verify` 와 무관 · US 경로는 바뀐 두 함수에 닿지 않음.
- **리뷰어 생존 변이 셋 → 시험 보강(`39eba7ade`, 생산 Go 변경 0)**: R1(새 의견이 확인 불가면 지난해로 되돌아감) · R2(새 의견의 접수번호가 단계 날짜 뒤면 되돌아감) → `TestAuditYearNeverFallsBack` 에 두 줄. R4(단계 날짜와 같은 해의 사업보고서는 연도를 안 적음 — 12월 외 결산) → 새 시험 `TestAuditYearFollowsSameDayReportOfStageYear`. 리뷰어의 나머지 생존 둘(메우기에서 원문이 없으면 되돌아감 · 새 의견이 적정일 때만 지난해도 물음)은 결함으로 세지 않았다 — 앞의 것은 정상 실행으로 그 캐시 상태가 생기지 않아 사실상 동등하고, 뒤의 것은 사람이 고르지 않은 길(선택지 2)의 변형이다. **「지난해 비적정 + 당일 새 적정 = 통과」 방향을 직접 고정한 시험은 없다(후속 항목).**
- **변이 판(분리 워크트리 · 메모리 상한 6G · 무변이 대조군 앞뒤 GREEN · 변이마다 도구 시험 전체)**: 두 판 모두 `mut rc=0`, 생존 0 · 무효 0, 빌드 실패 · panic · 미적용 0, 끝난 뒤 `git status` 빈 값.
  - 첫 판(`0cef23f6d`, 08:50:15 ~ 09:09:16 KST): Y1 ~ Y6 CAUGHT 6 · census 확인 6 PASS(기대). 원문 `analysis/mutation/5.2-audit-year-mutation-2026-12-24.txt`.
  - 둘째 판(`39eba7ade`, 09:12:42 ~ 09:37:30): Y1 ~ Y9 CAUGHT 9(Y7 · Y8 `TestAuditYearNeverFallsBack` · Y9 `TestAuditYearFollowsSameDayReportOfStageYear`) · 새 변이 셋의 census 확인 3 PASS(기대). 원문 `analysis/mutation/5.2-audit-year-mutation-b-2026-12-24.txt`. Y1 ~ Y6 만 시험 전에 정한 목록이고 Y7 ~ Y9 는 리뷰 뒤에 더했다.
  - DISK 여유 326.8 → 325.9 GB. 분리 워크트리와 전용 캐시는 지웠다.
- **US 타이머**: 여덟을 코드 기준 `39eba7ade` 로 다시 등록했다(2026-12-24 09:16 KST — `a7d7ef4c9` 기준은 수리 커밋 때문에 낡았음).
- **KR 첫 실호출 준비(사람 승인 「② 1」)**: 실행 스크립트에 가드 — 허용 날짜 · 시각 창 밖이면 호출 0(rc 98) · 코드 기준과 다르면 호출 0(rc 96) · 신호 회차는 체결 회차가 rc 0 이 아니거나 출력에 `429×` 가 있으면 호출 0(rc 94, 사람 조건 「429 또는 OpenDART 한도 응답이 1회라도 나오면 20:30 신호 회차도 중단」). 호출 없이 멈추는 네 경로를 가짜 입력으로 확인했다(98 · 94 · 94 · 96).
- 재지 못한 것: KR 실제 응답 전부(실호출 0) · 접수 당일 OpenDART 가 새 재무 응답과 감사의견을 바로 주는지 · 실제 12월 외 결산 법인의 응답 모양(시험은 합성) · 저장소 전체 시험 · `make gate`.

## 95. KR 첫 실호출 두 회차 — 체결 15:45 · 신호 20:30(2026-12-24, Manager 직접) · 엔진 로그 자리 정정 · 전환사채 목록 사후 확인 0건

대상: design D10 173. 코드 변경 0(코드 기준 `39eba7ade`, HEAD `1932d84a1` 과 `tools` · `internal` · `go.mod` · `go.sum` 차이 0). 리뷰 · 변이 판은 두지 않았다 — `not-applicable`(바뀐 것은 측정 기록 · 문서 · 읽기 전용 세기 스크립트 둘뿐이고 판정 코드는 그대로다). 원문 `analysis/measurements/5.2-kr-first-run-2026-12-24.txt`.

- **체결 회차(15:45:00 ~ 15:46:08 KST)**: rc 0 · 68.3초 · 공식 API 82 / 250 · 200×82 · 429 0 · 한도 헤더 82 / 82 · OpenDART 0 · `verify` rc 0(9 단계).
- **신호 회차(20:30:00 ~ 20:33:44 KST)**: rc 0 · 224.0초 · 공식 API 692 / 900 · 200×692 · 429 0 · 한도 헤더 692 / 692(remaining 최소 0) · OpenDART 852 / 1000 · 200×852 · 전송 오류 0 · 리포트 「공시 갱신 못 함(한도)」 KR 0 · `verify` rc 0(10 단계) · `count.py` 봉 이상 0 · 사유 합계 0.
- **첫날 결과**: 국면 판정 불가(`index_window_unverified` — 창 확인 159 / 200봉, 구멍 0)라 새 매수 0. 레인 A 통과 2종목은 `regime_unavailable` 로 주문 없음. 레인 B 통과 0(가격 조건 193 · 재무 필터 5 · 형식 오류 2). 세 계좌 보유 0 · 대기 주문 0.
- **정정**: D10 172 가 적은 「엔진 컨테이너 로그」 는 기동 줄만 담는다. 체결 회차 직후 그곳에서 센 「429 0」 은 표본 0 이었다. 사람 승인으로 읽기 전용 조사를 했고(엔진은 살아 있음 — `engine.log` 가 분마다 이어짐) 그 뒤로는 파일 로그에서 센다.
- **엔진 영향(파일 로그, 줄 수와 시각만)**: `engine.log` 한도 줄은 두 회차의 「중」 창에서 0 이고(그 창에 INFO 줄 2 · 4), `soak.log` 는 두 회차 모두 16분 묶음 사이에 끝나 「중」 창 표본이 0 이다 — 앞뒤 묶음 줄 수(4 · 4 → 4 · 4, 6 · 4 · 5 · 4 → 4)로 비교했고 차이가 없다.
- **전환사채 목록 사후 확인(D10 170 「고칠 것 2」)**: 96쪽 9,417행에서 상장사인데 종목 코드가 빈 행 0 · 이름 안 공백으로 놓친 발행결정 0. 코드는 그대로 둔다.
- **새로 본 것(고치지 않음 — 사람 보고)**: 주식 총수 응답 형식 오류 3종목(원문이 캐시에 없어 원인 미확인) · 감사의견 기수 칸에 당기 표지가 없는 회사 1곳(판정 불가로 닫힘).
- **확인하지 못한 것**: OpenDART 시도 852 대 캐시 파일 848 의 차이 4 가운데 1건의 정체 · 캐시에 남지 않은 응답 4건의 status · 창 확인이 다음 회차에 끝나는지 · KR 체결 판정 · 저장소 전체 시험 · `make gate`.
- **승인 범위**: 이번 승인은 두 회차 한 번이다. KR 매일 이어 가기는 다시 묻는다. US 타이머 여덟(`39eba7ade` 기준)은 그대로다 — 이 기록 커밋은 문서와 `analysis/` 만 바꾼다.

## 96. KR 매일 이어 가기 — 실행 스크립트를 change 폴더로 옮김 · 일회용 타이머 22개(2026-12-25, 구현 Opus · 검증 Manager)

- **대상**: `analysis/harness/live_run/kr-run.sh` · `us-run.sh`(새 파일 둘) · design D10 174 · tasks 5.2 아래 줄. 생산 Go · 도구 Go 변경 0(`git diff --quiet 39eba7ade HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 바뀐 것이 셸 스크립트 둘의 기계적 옮김이다. 가드의 순서 · 조건 · 종료 코드 · 출력 문구와 `go run` 줄의 플래그는 원본 그대로이고, `set -uo` 줄부터의 diff 는 인자 받기 · 인자 수 가드(92) · 워크트리 유도와 빈 값 가드(97) · `--config-dir "$K"` 뿐이다. 판정 규칙 · High-risk 경로를 바꾸지 않는다. 대신 구현자의 가드 시험(92 ~ 98)과 Manager 의 직접 대조 · 끝 구간 실행으로 확인했다(D10 174 「검증」).
- **Manager 가 직접 본 것**: 원본 대 새 파일 diff 둘 · `bash -n` rc 0 · 새 파일에 홈 경로 · `/tmp` · `/mnt` 글자 0줄 · 허용 창 안 + 맞는 코드 기준으로 존재하지 않는 키 폴더와 빈 임시 상태 폴더를 준 실행 셋(도구가 시각 가드로 거절 — HTTP 0, 출력의 경로 줄 0, 상태 폴더에 쓴 파일 0) · 등록한 타이머 22개의 시각과 인자.
- **보고해 둔 한계**: 휴장일(12-31 · 01-01)은 달력 API 로 미리 확인하지 못하고 공개 일정으로 뺐다 — 달력만 묻는 명령이 `mutating: true` 표지가 붙은 `tossctl ops call` 뿐이라서다. 달력 확인은 도구가 12-28 · 01-04 회차의 직전 영업일 사슬로 한다. 타이머는 재부팅하면 사라진다(영구 단위 미설치 — 사람 지시). OpenDART 852 대 848 의 남은 1건은 후보 하나로 좁혔을 뿐 확정이 아니다. ShellCheck 미실행(이 기계에 없음).
- **확인하지 못한 것**: 새 스크립트의 실제 API 실행(첫 실행은 12-28 15:45 KR · 12-29 06:31 US) · 코드 작업 트리가 더러울 때의 96(원본과 글자까지 같은 줄) · 저장소 전체 시험 · `make gate`.

## 97. US 매일 이어 가기의 첫 회차 — 확인 셋 · 첫 종이 체결(2026-12-25 06:31 KST, Manager 직접)

- **대상**: 실호출 한 번과 그 기록(`analysis/measurements/5.2-us-run-2026-12-25.txt` · design D10 175 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 39eba7ade HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다. 승인된 실호출을 타이머가 띄웠고 Manager 가 결과를 읽어 적은 것뿐이다.
- **결과**: rc 0 · 242.7초 · 공식 API 1011 / 3000 · 200×1011 · **429 0** · EDGAR 263 / 2000 · 200×263 · 전송 오류 0. `verify` rc 0(12 단계 바이트 동일) · `report --as-of 2026-12-24` rc 0 · 세기 스크립트 rc 0(봉 결함 0).
- **사람이 물은 확인 셋(2026-12-24 승인문)**: ① 조기 마감 — `fills.Cal` close 13:00, 체결 · 국면 날짜 정상 ② EDGAR 응답 코드별 건수 — 출력에 찍힘(200×263, 429 · 5xx · 404 는 0) ③ 갭 프록시 — 사흘째 판정 불가(β 10), ONEQ 의 체결이 드문 것이고 조회 실패 아님. 근거는 측정 기록 5절.
- **새로 본 것**: 첫 종이 체결 2(MSFT · NVDA) · VG 의 세부는 `companyfacts: json shape`(더 좁히려면 재조회 — 새 승인) · 후보 50 가운데 형식 오류로 채점 못 한 것 8.
- **엔진 영향**: 파일 로그 기준 `engine.log` 한도 줄 0(전 · 중 · 후). `soak.log` 는 16분 주기 묶음 그대로.
- **확인하지 못한 것**: `json shape` 의 실제 원인(본문이 캐시에 없음) · EDGAR 시도와 캐시 파일 수의 차이 17 가운데 9 · 보유 종목의 손절 · 익절 판정(보유 첫날이라 아직 돌 일이 없음) · 저장소 전체 시험 · `make gate`.

## 98. VG companyfacts 형식 오류의 원인 확인 — EDGAR 재조회 1건 · 갭 프록시 대체 후보 메모(2026-12-25, Manager 직접)

- **대상**: 승인된 읽기 전용 호출 1건과 그 기록(`analysis/measurements/5.2-us-vg-companyfacts-shape-2026-12-25.txt` · design D10 176 · tasks 5.2 아래 줄). 코드 변경 0.
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다. 수리안과 프록시 교체는 제안일 뿐 착수하지 않았다.
- **확인한 것**: VG 의 `cik` 칸이 문자열이라 `Cik *int` 디코드가 실패한다(표준 디코더 문구로 재현, `cik` 만 빼면 오류 없음). 사실 2,586건의 칸 자료형은 구조체와 맞는다.
- **확인하지 못한 것**: ALAB · APO · BAM · VLTO(와 BN · XOM)의 실제 `cik` 형 — 문구가 같고 나오는 자리가 한 곳이라는 것, CIK 번호 정황까지만 봤다. ALAB 은 정황이 맞지 않는다. QQQ 분봉이 실제로 끊기지 않는지는 재지 않았다.
- **지킨 것**: 호출 1건 · 재시도 없음 · 본문은 저장소 밖 임시 폴더에 두었다가 지움 · 측정 기록에는 칸 이름 · 자료형 · 건수만.


## 99. 네 종목 companyfacts 의 cik 형 확정(EDGAR 4건) · QQQ 개장 뒤 30분 분봉 실측(공식 API 5건)(2026-12-25, Manager 직접)

- **대상**: 사람이 승인한 읽기 전용 호출 9건과 그 기록(`analysis/measurements/5.2-us-cik-shape-4-2026-12-25.txt` · `5.2-us-gap-proxy-qqq-2026-12-25.txt` · 하네스 `analysis/harness/gap_proxy_probe/main.go` · design D10 177). 도구 코드 변경 0(수리는 §100).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 바뀐 것은 측정 기록과 읽기 전용 측정 하네스(`//go:build ignore` — 도구 빌드 · 시험에 들지 않음)뿐이다. 하네스는 Manager 가 썼다(판정 코드가 아니라 재는 도구). 하네스의 판정식이 도구와 같은 답을 내는지는 **호출 0 대조**로 확인했다 — 도구가 저장해 둔 ONEQ 분봉 5일에 적용해 도구가 기록한 봉 수 · 마지막 이름표 · α · β · 판정 불가 사유를 그대로 얻었다.
- **확인한 것**: ALAB · APO · BAM · VLTO 넷 다 `cik` 가 문자열 10글자(숫자만)이고 숫자로 읽으면 요청과 같다. QQQ 는 5거래일(2026-12-18 ~ 12-24) 모두 창 30분에 체결 봉 30 · 빈 분 0 · α 1 · β 0 · 판정 가능.
- **확인하지 못한 것**: XOM · BN 의 `cik` 형(재조회하지 않음) · QQQ 의 5일보다 긴 기간과 지연 개장일 · QQQ 와 ONEQ 의 갭 크기 차이(가격을 비교하지 않음).
- **지킨 것**: EDGAR 종목당 1건 · 재시도 없음 · 본문은 저장소 밖 임시 폴더에 두었다가 지움 · 기록에는 칸 이름 · 자료형 · 건수만. 공식 API 는 날짜마다 1건(시도 5 · 200×5 · 429 0) · 규칙 · 설정 변경 0 · 가격은 찍지 않음.
- **엔진 파일 로그의 한도 줄(`ratewin.py`, 줄 수와 시각만)**: 호출 전(12:45 ~ 13:16) 0 · 호출 중(13:16 ~ 13:22 — EDGAR 13:16:59 ~ 13:17:03, 공식 API 13:21:04 ~ 13:21:07) 0 · 호출 뒤(13:22 ~ 13:40) **1(13:31:53)**. 그 한 줄은 `soak.log` 의 16분 주기 묶음(13:31:53 · 13:32:08 · 13:32:24 · 13:32:39)과 같은 초다. 같은 날 다른 시간대의 `engine.log` 한도 줄도 같은 꼴이다 — 07:00 ~ 13:16 에 5(07:08:03 · 08:12:31 · 08:59:24 · 09:48:23 · 12:11:52), 13:40 ~ 15:02 에 1(14:05:09), 모두 soak 묶음의 시각이다. 이 호출이 끝난 지 10분 뒤이고 평소 빈도(대략 한 시간에 한 번) 안이라 이 호출의 영향으로 보지 않는다. 다만 「soak 묶음이 돌 때 `engine.log` 에도 한도 줄이 생긴다」 는 것은 이번에 처음 적는 관찰이다 — soak 의 16분 주기는 사람 지시로 손대지 않는 기존 현상이라 기록만 한다.

## 100. companyfacts `cik` 형 수리 — 적대 리뷰 · 변이 세 판 · Manager 검증(2026-12-25)

- **대상**: 커밋 `722e5ff0f`(`edgar.go` 생산 21줄 · 새 시험 파일 `edgar_cik_shape_test.go`) · `c68c317ef`(규칙 판 `2026-12-25` · 시험 보강). 설계는 design D10 178. 구현은 Opus, 리뷰는 구현자와 다른 Opus(읽기 전용), 변이 판과 검증은 Manager.
- **적대 리뷰 결과 — 막음 0 · 고칠 것 3 · 참고 6**:
  - 찾지 못한 것(리뷰어가 입력을 만들어 봄): 다른 회사의 본문을 받는 입력 · 정상 본문을 거절하는 입력.
  - 고칠 것 ① 규칙 판을 올리지 않음 — 절차(`rules_dump.go` 주석 · `docs/a233-rules-editions.md`)는 「판정을 바꾸는 코드가 들어가면 거울 키가 안 바뀌어도 판 글자를 올림」 이다. Manager 가 첫 커밋 design 에 「규칙 목록 글자가 안 바뀌었으니 올리지 않는다」 고 쓴 것이 틀렸다. 둘째 커밋에서 `2026-12-23b` → `2026-12-25` 로 올렸다.
  - 고칠 것 ② 디코드 오류 검사를 `_ = dec.Decode(&d)` 로 바꾸는 변이가 첫 커밋의 시험을 모두 통과 — `TestEdgarFactsDecodeErrorRejected` 를 더했다.
  - 고칠 것 ③ 기록의 사실 오류 셋 — RED 기록의 「나머지 27행」(실제 28) · 「리포트 사유 분류가 이 문구에 걸려 있다」(분류는 접미사 `_schema` 이고 문구는 세부 표시에만 쓰임) · 「새로 통과하는 것은 문자열 형 본문뿐」(중복 키 본문도). 셋 다 고쳤다.
  - 참고(고치지 않고 design 에 기록): 중복 키 · 대소문자 다른 키의 느슨함 · `cik` 모양 오류와 디코드 오류의 문구가 같음 · 정규식이 홀로 막는 것은 부호 넷뿐 · 표가 못 잡던 변이 둘(길이 제한 · 32비트 비교 — 행 셋을 더해 닫음) · 옆 칸(`cik_str` · submissions `cik`)의 같은 종류 위험 · 다음 US 회차의 EDGAR 호출 수가 달라질 수 있음.
- **gstack 리뷰 — `not-applicable`**: 생산 변경이 함수 하나의 입력 읽기 21줄이고 주문 · 원장 · 판정식에 닿지 않는다. 적대 리뷰와 변이 판이 같은 자리를 쟀다.
- **변이 세 판(Manager — 분리 워크트리 `…-r4-mut` · 메모리 상한 6G · 전용 캐시 · 한 번에 한 판 · 무변이 대조군 앞뒤 GREEN · 끝 `git status` 빈 값)**:

  | 판 | 기준 커밋 | 시각(KST) | 변이 수 | 결과 |
  |---|---|---|---|---|
  | 첫째 | `722e5ff0f` | 13:43:52 ~ 14:09:46 | 22 | CAUGHT 8 · K2 지정 시험 밖 · K5 SURVIVED(기대) · K9 INVALID · census 확인 PASS 10 · INVALID 1 |
  | 둘째 | `c68c317ef` | 15:02:38 ~ 15:37:29 | 30 | CAUGHT 13 · K5 SURVIVED(기대) · K12 INVALID · census 확인 PASS 14 · INVALID 1 |
  | 셋째 | `c68c317ef` | 15:38:16 ~ 15:45:10 | 2 | K12 CAUGHT · census 확인 PASS 1 |

  - **종합: 변이 15 가운데 14 잡힘.** 생존 하나(K5 — 빈 문자열을 정규식이 받음)는 뒤의 `Atoi` 가 거절하는 둘째 벽이 있어 처음부터 생존을 기대한 측정이다. 빈 문자열 거절 자체는 표의 행이 고정한다.
  - INVALID 둘(K9 · K12)은 생산 코드가 아니라 Manager 의 변이 글자 오류다(빌드 실패) — 글자를 고쳐 다음 판에서 다시 쟀고 둘 다 잡혔다. 무효 판의 일부를 채택하지 않았다: K9 는 둘째 판, K12 는 셋째 판의 결과만 쓴다.
  - K2(숫자 형을 받지 않음)의 첫 판 「지정 시험 밖」: 숫자 형 픽스처가 거절되면 기존 시험 `TestCacheRescoreHarness` 의 시험 코드(`cache_rescore_test.go:268`)가 nil 을 역참조해 panic 하고 시험 실행이 거기서 끝난다. 변이 워크트리에서 같은 변이로 재현해 panic 자리가 생산 코드가 아님을 확인했다(스택 `TestCacheRescoreHarness.func4` → `rescoreHarness`). 지정 시험을 `TestAssembleLaneAUS` 로 바꿔 둘째 판에서 잡았다(실패 9). 시험 도우미는 고치지 않았다 — 후속 항목.
  - 디스크 여유 329.5 → 327.9 GB. 변이 워크트리와 전용 캐시는 지웠다.
- **Manager 검증**: `go vet` rc 0 · EDGAR 시험 PASS 68 FAIL 0 · 패키지 시험 rc 0(144.667초) · `TestA166WiringCensus` rc 0 · `verify --state <시험용>/state` rc 0 「12 단계 바이트 동일」(수리 뒤 · 판 올린 뒤 각 한 번) · 거울 파일 diff 두 줄(「판」 · 「version」) · `openspec validate --strict` rc 0 · 두 커밋 뒤 HEAD = 원격.
- **타이머**: 옛 기준 21개를 멈추고 새 기준 `c68c317ef` 로 21개(KR 14 · US 7)를 한 번 재등록(15:52 KST). 영구 단위 설치 0.
- **확인하지 못한 것**: 저장소 전체 시험 · `make gate`(사람 요청 없음) · 문자열 형 다섯 종목이 실제로 채점까지 가는지(다음 US 회차 2026-12-29) · XOM · BN 의 `cik` 형 · 새 스크립트 기준으로 타이머가 실제로 도는지(첫 실행 2026-12-28 15:45).
- **지킨 것**: 실 API 호출 0(수리 · 리뷰 · 변이 모두 오프라인) · 하위 에이전트는 시험용 폴더와 홈 설정 폴더를 읽지 않음 · `internal/` 변경 0 · 주식 총수 · 감사의견 후속 항목과 갭 프록시 규칙은 건드리지 않음.

## 101. US 갭 프록시 교체(ONEQ → QQQ) — 적대 리뷰 · gstack 리뷰 · 변이 판 · Manager 검증(2026-12-25 ~ 12-27)

- **대상**: 커밋 `3436e052f`(생산 `supply_official.go` · `fill.go` · `report.go` · `rules_dump.go` · `minute.go`(주석) · 새 시험 파일 `gap_proxy_symbol_test.go` 11개 · 규칙 판 `2026-12-25b` · 골든 둘 · spec · proposal · docs 둘). 설계는 design D10 180. 구현은 Opus, 리뷰는 구현자와 다른 Opus(읽기 전용), gstack 리뷰 · 변이 판 · 검증은 Manager.
- **적대 리뷰 결과 — 막음 0 · 고칠 것 3 · 참고 5**:
  - 고칠 것 ① 시험 구멍 둘 — 「지난 날을 메우는 체결 단계만 ONEQ 로 받음」 · 「QQQ 봉이 왔지만 판정 불가인 날 ONEQ 로 다시 받음」 변이가 살아남았다(둘 다 `IndexSymbol` 은 QQQ 인데 봉만 ONEQ). 시험 `TestGapProxyUSBackfilledDayReadsQQQ` · `TestGapProxyUSSparseQQQStaysUndecidable` 을 더했다. 구현자가 두 변이를 손으로 넣어 실패를 확인하고 원복했다(생산 파일 sha256 불변). 변이 판의 G20 · G21 이 같은 둘이다 — 둘 다 잡혔다.
  - 고칠 것 ② 「호출 수는 늘지 않는다」 가 틀림 — QQQ 는 하루 390봉이라 분봉 읽기가 2쪽이 든다(ONEQ 는 94 ~ 126봉이라 1쪽). design 을 「US 체결 단계마다 1건 늘 것으로 예상(미실측)」 으로 고쳤다. Manager 의 D10 176 메모가 틀렸다.
  - 고칠 것 ③ `proposal.md` 의 「QQQ 미사용」 과 spec 의 「받은 종목」 문구가 새 설계와 어긋남 — 고쳤다.
  - 참고(고치지 않고 design 후속 항목에 기록): 리포트 골든에 QQQ 행이 없음 · `selftest.go` 가 새 칸을 적지 않음 · 기록 전용 시험이 파일 이름만 봄 · 지금은 같은 값이라 시험이 못 가르는 변이 둘(변이 판 G22 · G23). 시험 주석의 「omitempty 가 verify 를 지킨다」 는 틀린 글이라 고쳤다(`verify` 는 저장된 바이트를 그대로 해시한다).
  - 문제없던 것(리뷰어가 확인): 분봉을 받는 자리는 한 곳(메우기 · 재개도 같은 `fills`) · 지난 단계 보존 · 리포트 순서 결정적 · 판 절차 · 가짜 서버가 종목 · 간격별로 응답을 가름 · 「0건」 단언은 실제 HTTP 요청 기록에서 셈 · 정상 입력의 새 거부 없음 · 배선 고정 시험(census)은 바뀐 함수를 고정하지 않음.
  - 매수가 더 열릴 수 있는 입력(리뷰어 열거): 「ONEQ 는 −3% / −4% 를 넘고 QQQ 는 못 미치는 날」(크기 차이 미실측) · 「QQQ 만 못 받는 날」(조건 꺼짐 — 교체 전 ONEQ 를 못 받던 날과 같은 기존 규칙).
- **gstack 리뷰(Manager 인라인)**: 생산 diff 전체 · 새 시험 파일 396줄 · 기존 시험 diff 197줄을 읽음. 막을 것 0(`clean` 으로 기록). 기록만: 골든에 QQQ 행 없음 · `selftest` 가 새 칸을 안 적음.
- **변이 판(Manager — 분리 워크트리 `a233-gap-r4-mut` · 메모리 상한 6G · 전용 캐시 · 한 번에 한 판)**:

  | 기준 커밋 | 시각(KST) | 항목 수 | 결과 |
  |---|---|---|---|
  | `3436e052f` | 2026-12-25 18:33:14 ~ 19:31:10 | 46(변이 23 + 배선 고정 시험 사본 23) | CAUGHT 20 · G18 지정 시험 밖(다른 시험 셋이 잡음) · G22 · G23 SURVIVED(기대) · 사본 PASS 23 · INVALID 0 |

  - **종합: 변이 23 가운데 21 잡힘 · 생존 2(기대한 측정) · 무효 0.** 무변이 대조군 앞뒤 GREEN(census rc 0 · 도구 시험 rc 0) · 끝 `git status` 빈 값.
  - G18(거울 USD 를 국면 지수에서 읽음): 실패 셋 `TestReportGoldenAndDeterministic` · `TestRulesFileMatchesCode` · `TestRulesStampMatchesMirrorFile`. Manager 가 지정 시험을 `TestGapProxyRulesMirror` 로 고른 것이 틀렸다 — 그 시험은 커밋된 거울 파일을 읽어 값(USD `QQQ`)을 고정하고, 코드가 그 파일과 같은지는 `TestRulesFileMatchesCode` 가 고정한다. 둘이 짝이라 구멍이 아니다(시험 본문 `gap_proxy_symbol_test.go:376-396` 을 읽어 확인).
  - G22(옛 단계 프록시 이름을 `supplyIndex[MarketUS].symbol` 에서 읽음) · G23(거울 KRW 를 `.symbol` 에서 읽음): 지금은 두 값이 같아 행동이 같다. 처음부터 생존을 기대한 측정이고, 값이 갈라지는 변경을 할 때 같이 고정해야 한다 — 후속 항목.
  - 디스크 여유 329.3 → 328.0 GB. 변이 워크트리와 전용 캐시는 지웠다(2026-12-27).
- **Manager 검증**: `go vet` rc 0 · 패키지 시험 rc 0(구현자 보고 134초 · 변이 판 대조군 앞뒤) · `TestA166WiringCensus` rc 0 · `verify --state <시험용>/state` rc 0 「verify: 12 단계 바이트 동일」 · `report --as-of 2026-12-24` rc 0(판 줄 「2026-12-21b 단계 6 · 2026-12-23b 단계 6 — 섞임」 · 갭 표 5일 모두 `ONEQ` · 「ONEQ 분포(최소 · 중앙 · 최대): α 1 · 1.0 · 4 / β 1 · 6.0 · 17 · 판정 불가 3일(잰 날 5일)」) · 시험용 폴더에 새로 쓰인 파일 0 · `openspec validate --strict` rc 0 · 커밋 뒤 HEAD = 원격.
- **타이머**: 옛 기준 `c68c317ef` 의 21개를 멈추고 새 기준 `3436e052f` 로 21개(KR 14 · US 7)를 한 번 재등록(2026-12-27 09:29 KST). 21개 모두 명령 줄에 새 sha. 영구 단위 설치 0. 변이 판(12-25 19:31 끝)과 재등록 사이에 실행된 타이머는 없다(다음 실행 2026-12-28 15:45).
- **확인하지 못한 것**: 저장소 전체 시험 · `make gate`(사람 요청 없음) · 새 코드로 실제 QQQ 1분봉을 받는지(첫 실측 2026-12-29 06:31 KST 회차) · 호출 +1 예상 · ONEQ 대 QQQ 갭 크기 차이 · 문자열 `cik` 다섯 종목의 채점 통과(같은 회차).
- **지킨 것**: 실 API 호출 0(구현 · 리뷰 · 변이 모두 오프라인) · 지난 `inputs.json` 손대지 않음 · 하위 에이전트는 시험용 폴더와 홈 설정 폴더를 읽지 않음 · `internal/` 변경 0 · 갭 문턱 · 상한 5분 · 판정식 그대로 · 국면 판정은 ONEQ 그대로.

## 102. KR 매일 이어 가기의 첫 회차 — 창 확인 완료 · 국면 첫 실제 판정 · KR 첫 대기 주문(2026-12-28 15:45 · 20:30 KST, Manager 직접)

- **대상**: 타이머가 띄운 실호출 두 회차와 그 기록(`analysis/measurements/5.2-kr-run-2026-12-28.txt` · design D10 181 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 3436e052f HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다. 승인된 실호출(사람 승인 2026-12-25)을 타이머가 띄웠고 Manager 가 결과를 읽어 적은 것뿐이다.
- **체결 회차(15:45:00 ~ 15:45:40 KST)**: rc 0 · 39.6초 · 공식 API 46 / 250 · 200×46 · **429 0** · 한도 헤더 46 / 46 · OpenDART 0.
- **신호 회차(20:30:00 ~ 20:33:25 KST)**: rc 0 · 205.4초 · 공식 API 610 / 900 · 200×610 · **429 0** · 한도 헤더 610 / 610(remaining 최소 0) · OpenDART 663 / 1000 · 200×663 · 전송 오류 0 · 한도 응답 0(리포트 「공시 갱신 못 함(한도)」 KR 0 · 새 캐시 656개의 status `000` 442 · `013` 213 · zip 1).
- **사람이 물은 것 — 창 확인**: 체결 회차에서 200 / 200봉 완료(걸음 40 · 구멍 0 · 멈춘 이유 「완료」). 신호 단계 국면에 `index_window_unverified` 가 붙지 않았다.
- **거래일 사슬**: 거래일 목록 끝이 12-23 · 12-24 · 12-28 — 12-25 는 없다.
- **결과**: 국면 `defense`(첫 실제 판정). 레인 A 통과 1(011200) → 계좌 A 에 진입 매수 대기 주문 1건(KR 첫 종이 주문 — 체결 판정은 12-29 15:45). 레인 B 통과 0. `verify` rc 0(14 단계 바이트 동일) · `report --as-of 2026-12-28` rc 0 · 세기 스크립트 rc 0(봉 결함 0).
- **새로 본 것(고치지 않음 — 후속 항목)**: 주식 총수 형식 오류 두 종목 추가(068270 · 267260 — 누적 다섯) · 새 사유 `fnltt_unmeasured_shape` 1종목(241560 — 레인 A 형식 오류 · 논리 손절 판정 불가).
- **엔진 영향**: 파일 로그 기준 `engine.log` 한도 줄은 두 회차의 「중」 창에서 0(그 창에 INFO 줄 1 · 4). 체결 회차 앞 30분의 2줄(15:21:50 · 15:39:01)은 실행 전이다. `soak.log` 는 16분 주기 묶음 그대로이고 「중」 창 표본은 0 이다.
- **확인하지 못한 것**: KR 체결 판정 · OpenDART 시도 663 대 캐시 656 의 차이 7건의 status · 두 형식 오류의 원인(원문이 캐시에 없음) · 신호 회차 뒤 soak 묶음 · 저장소 전체 시험 · `make gate`.
- **지킨 것**: 추가 실 API 호출 0(확인은 모두 외부 호출 0) · 판정 규칙 · 도구 코드 변경 0 · 타이머 재등록 0(남은 19개 그대로) · 값 · 가격은 기록에 옮기지 않음.

## 103. US 매일 이어 가기 — 새 갭 프록시 QQQ 와 문자열 `cik` 수리의 첫 실측(2026-12-29 06:31 KST · 실행 날짜 2026-12-28, Manager 직접)

- **대상**: 타이머가 띄운 실호출 한 회차와 그 기록(`analysis/measurements/5.2-us-run-2026-12-29.txt` · design D10 182 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 3436e052f HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다. 승인된 실호출(사람 승인 2026-12-24)을 타이머가 띄웠고 Manager 가 결과를 읽어 적은 것뿐이다.
- **회차(06:31:00 ~ 06:35:04 KST)**: rc 0 · 244.3초 · 공식 API 1071 / 3000 · 200×1071 · **429 0** · 한도 헤더 1071 / 1071(remaining 최소 0) · EDGAR 159 / 2000 · 200×159 · 전송 오류 0 · 규칙 판 `2026-12-25b`.
- **갭 프록시**: 체결 입력 `IndexSymbol: "QQQ"` · 리포트 갭 표 2026-12-28 행 「QQQ · α 1 · β 0 · ok」. 호출 수는 예상대로 +1(체결 단계 봉 출처 기록 3 + 종목 넷 × 4 + 1 = 20 — 출처 기록 수로 가른 것).
- **사람이 물은 것 — 문자열 `cik` 다섯 종목**: 오늘 공시를 읽은 넷(VG · ALAB · APO · BAM)은 모두 형식 오류 없이 해석됐다(오늘 `companyfacts_schema` 0건). VG 는 항목을 다 채점했다. ALAB 은 항목 6 만 결측이다. APO · BAM 은 영업이익 입력이 없어 항목 2 · 3 이 결측이고 논리 손절이 판정 불가다(`cik` 와 다른 원인). VLTO 는 가격 선판정 탈락이라 공시를 읽지 않았다 — 미측정.
- **XOM · BN**: 둘 다 가격 선판정 탈락 — 미측정.
- **장부**: 앞 회차의 주문 MO · ECL 은 사건 `held`(`qty_zero:regime_cap`)로 채워지지 않았다(매매 0건). 보유 MSFT · NVDA 그대로. 신호 통과 3(FAST · KO · MO) → 대기 주문 2(KO · FAST) · MO 는 `daily_new_buy_limit`. 국면 `neutral`.
- **확인**: `verify` rc 0(16 단계 바이트 동일) · `report --as-of 2026-12-28` rc 0 · 세기 스크립트 rc 0(봉 결함 0) · 상태 파일 42 → 48.
- **새로 본 것(고치지 않음 — 후속 항목)**: 「us-gaap shape not in samples」 두 종목 추가(GFS · SYY).
- **엔진 영향**: 파일 로그 기준 `engine.log` 한도 줄은 실행 창에서 0 이다. 실행 전 창의 1줄(06:18:20)은 실행 13분 전이다. `soak.log` 는 16분 주기 묶음 그대로다.
- **확인하지 못한 것**: VLTO · XOM · BN 의 해석 · QQQ 갭이 실제 주문에 적용되는 모습(체결 0건) · ONEQ 대 QQQ 갭 크기 차이 · 캐시에 남지 않은 응답 5건 · 실행 뒤 창은 3분만 봄 · 저장소 전체 시험 · `make gate`.
- **지킨 것**: 추가 실 API 호출 0(확인은 모두 외부 호출 0) · 판정 규칙 · 도구 코드 변경 0 · 타이머 재등록 0(남은 18개 그대로) · 값 · 가격은 기록에 옮기지 않음.

## 104. US 매일 이어 가기 — 갭 프록시 QQQ 둘째 실측 · 앞 회차 주문 KO · FAST 의 체결 판정(2026-12-30 06:31 KST · 실행 날짜 2026-12-29, Manager 직접)

- **대상**: 타이머가 띄운 실호출 한 회차와 그 기록(`analysis/measurements/5.2-us-run-2026-12-30.txt` · design D10 183 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 3436e052f HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다. 승인된 실호출(사람 승인 2026-12-24)을 타이머가 띄웠고 Manager 가 결과를 읽어 적은 것뿐이다.
- **회차(06:31:00 ~ 06:34:54 KST)**: rc 0 · 233.8초 · 공식 API 1020 / 3000 · 200×1020 · **429 0** · 한도 헤더 1020 / 1020(remaining 최소 1) · EDGAR 175 / 2000 · 200×175 · 전송 오류 0 · 규칙 판 `2026-12-25b`.
- **갭 프록시**: 체결 입력 `IndexSymbol: "QQQ"` · 리포트 갭 표 2026-12-29 행 「QQQ · α 1 · β 0 · ok」(QQQ 잰 날 2일 · 판정 불가 0일).
- **장부**: 앞 회차의 주문 KO · FAST 는 사건 `held`(`qty_zero:regime_cap`)로 채워지지 않았다(매매 0건). 앞 회차의 MO · ECL 과 같은 사유다 — 두 회차 연속, 주문 넷이 0주다. 보유 MSFT · NVDA 그대로. 신호 통과 4(ECL · GWW · INTU · KO) → 대기 주문 2(KO · ECL) · INTU · GWW 는 `daily_new_buy_limit`. 국면 `neutral`.
- **확인**: `verify` rc 0(19 단계 바이트 동일) · `report --as-of 2026-12-29` rc 0 · 세기 스크립트 rc 0(봉 결함 0) · 상태 파일 51 → 57.
- **새로 본 것(고치지 않음 — 후속 항목)**: `companyfacts_unmeasured_shape` 세 종목 추가(CCJ · RY · SPOT) · `qty_zero:regime_cap` 의 되풀이(까닭 미확인).
- **엔진 영향**: 파일 로그 기준 `engine.log` 한도 줄은 실행 창 1(06:32:20) · 실행 뒤 30분 1(07:04:27)이고 둘 다 `soak.log` 묶음과 같은 초다. 도구 쪽은 429 0 이다. 실행 창의 1줄이 도구 때문인지는 가르지 못했다.
- **확인하지 못한 것**: `qty_zero:regime_cap` 의 까닭 · QQQ 갭이 실제 주문에 적용되는 모습(체결 0건) · ONEQ 대 QQQ 갭 크기 차이 · VLTO · XOM · BN 의 해석(오늘 공시를 읽지 않음) · 캐시에 남지 않은 응답 7건 · 저장소 전체 시험 · `make gate`.
- **지킨 것**: 추가 실 API 호출 0(확인은 모두 외부 호출 0) · 판정 규칙 · 도구 코드 변경 0 · US 타이머 재등록 0 · 값 · 가격은 기록에 옮기지 않음.

## 105. KR 매일 이어 가기 — 첫 종이 체결 뒤 429 두 번으로 사슬이 끊김(2026-12-29 · 2026-12-30 네 회차, Manager 직접)

- **대상**: 타이머가 띄운 실호출 네 회차와 그 기록(`analysis/measurements/5.2-kr-run-2026-12-30.txt` · design D10 184 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 3436e052f HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다. 승인된 실호출(사람 승인 2026-12-25 · 2026-12-30)을 타이머가 띄웠고 Manager 가 결과를 읽어 적은 것뿐이다.
- **2026-12-29 15:45 체결**: rc 0 · 22.5초 · 공식 API 9 / 250 · 200×9 · **429 0** · 계좌 A 보유 `011200`(KR 첫 종이 체결, 매매 1건) · 국면 `defense`.
- **2026-12-29 20:30 신호**: rc 1 · 24.8초 · 81번째 요청에서 **429 한 번** → 즉시 멈춤 · 단계 안 씀 · OpenDART 0.
- **2026-12-30 15:45 체결(상한 900 — 사람 승인 「권장대로」)**: rc 1 · 19.4초 · 10번째 요청에서 **429 한 번** → 즉시 멈춤 · 단계 안 씀(빠진 2026-12-29 신호 단계를 메우는 입력 수집에서 멈춤).
- **2026-12-30 20:30 신호**: 가드 94 로 부르지 않음 · 실 API 호출 0.
- **확인**: `verify` rc 0(19 단계 바이트 동일 — 변화 없음) · 세기 스크립트 rc 0(봉 결함 0) · 상태 JSON 57 그대로 · 2026-12-30 15:44 뒤에 바뀐 시험용 폴더 파일 0 · 타이머 15 → 13.
- **지킨 것**: 429 가 난 날은 다시 밀지 않음 · 추가 실 API 호출 0(확인은 모두 외부 호출 0) · 판정 규칙 · 도구 코드 변경 0 · 타이머 재등록은 사람 승인을 받은 2026-12-30 15:45 건 하나뿐 · 값 · 가격은 기록에 옮기지 않음.
- **엔진 영향**: 두 실패 회차의 실행 창에서 `engine.log` 한도 줄 0. 앞뒤 30분에는 2026-12-29 2 · 2, 2026-12-30 0 · 1 이다. 도구의 429 가 엔진 · soak 과 한도를 나눠 쓴 결과인지는 가르지 못했다.
- **남은 위험(사람 결정 필요)**: 빠진 단계 셋(2026-12-29 신호 · 2026-12-30 체결 · 신호) 때문에 2027-01-04 15:45 체결 회차(상한 250)는 메우기를 끝내지 못할 것으로 어림한다(2026-12-28 실측 신호 610 요청 기준 — 미실측). 그대로 두면 KR 사슬은 2027-01-07 까지 이어지지 않는다.
- **확인하지 못한 것**: 429 두 번의 원인 · 상한 900 이 충분한지 · 메운 신호 단계의 실제 모습 · `maxFillDays` 의 영향 · 저장소 전체 시험 · `make gate`.

## 106. KR 메우기 두 회차 — 평일 장중 차단 창에 막혀 실행 거절, 실 API 호출 0(2026-12-31 11:00 · 11:15 KST, Manager 직접)

- **대상**: 사람 승인(2026-12-31 「1」)으로 등록한 일회용 타이머 둘과 그 기록(`analysis/measurements/5.2-kr-catchup-2026-12-31.txt` · design D10 185 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 3436e052f HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다.
- **결과**: 11:00 체결 메우기 rc 1 · 0.2초(`run refused inside the market-hours block window`) · 11:15 신호 메우기 rc 94(가드 — 부르지 않음). **실 API 호출 0 · 429 0 · 쓰인 단계 0.**
- **까닭**: 도구의 차단 창(평일 Asia/Seoul 08:30 ~ 15:40, `markethours.go` 상수)은 휴장일을 보지 않는다(같은 파일 주석 「휴장일은 보지 않음」). 2026-12-31 11:00 KST 는 목요일 창 안이다.
- **Manager 의 잘못**: 실행 시각을 권하고 등록하기 전에 이 창을 확인하지 않았다. 승인된 창 하나를 호출 0 으로 썼다. 다음부터는 실행 시각을 제안하기 전에 `markethours.go` 상수로 두 시장의 창을 계산한다.
- **승인 문구와 다른 점(등록 직후 사람에게 알림)**: 신호 메우기의 OpenDART 상한을 0 이 아니라 1 로 넘겼다(`run_cmd.go` 가 1 미만을 거절). 실제 OpenDART 호출은 0 이다(부르기 전에 막힘).
- **확인**: `verify` rc 0(21 단계 바이트 동일 — 늘어난 둘은 US 2026-12-30 단계) · 세기 스크립트 rc 0 · 상태 JSON 63 · 10:59 뒤 바뀐 상태 폴더 파일 0 · 타이머 15 → 12 · 실패 단위 5.
- **지킨 것**: 추가 실 API 호출 0 · 다른 시각으로 스스로 다시 등록하지 않음(승인은 11:00 회차에 한함) · 판정 규칙 · 도구 코드 변경 0 · 값 · 가격은 기록에 옮기지 않음.
- **남은 위험(사람 결정 필요)**: 빠진 KR 단계 셋이 그대로라 2027-01-04 15:45 체결 회차(상한 250)는 메우기를 끝내지 못할 것으로 어림한다(미실측 — D10 184).
- **확인하지 못한 것**: 메우기 자체의 결과 · 429 두 번의 원인 · 주말 실행이 거절되지 않는지 · 2026-12-31 US 회차의 상세 · 저장소 전체 시험 · `make gate`.

## 107. KR 메우기 두 회차를 다시 돌림 — 둘 다 rc 0 · 429 0, 빠진 단계 셋을 메움(2026-12-31 16:00 · 16:15 KST, Manager 직접)

- **대상**: 사람 승인(2026-12-31 「1번으로 진행하세요」)으로 등록한 일회용 타이머 둘과 그 기록(`analysis/measurements/5.2-kr-catchup-2026-12-31-1600.txt` · design D10 186 · tasks 5.2 아래 줄). 코드 변경 0(`git diff --quiet 3436e052f HEAD -- tools internal go.mod go.sum` rc 0).
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다.
- **등록 전 확인(사람 지시)**: `markethours.go` 사본(`cmp` 동일)의 `marketHoursBlocked` 로 16:00 · 16:15 KST 가 `blocked=false` 임을 돌려서 봤다. 대조군 11:00 은 `true`.
- **16:00 체결 메우기**: rc 0 · 135.5초 · 공식 API 605 / 900 · 200×605 · **429 0** · 2026-12-29 신호 · 2026-12-30 체결 단계 씀.
- **16:15 신호 메우기**: rc 0 · 132.9초 · 공식 API 599 / 900 · 200×599 · **429 0** · **OpenDART 시도 0 / 상한 1** · 2026-12-30 신호 단계 씀.
- **메운 신호 단계**: 통과 0(두 날 모두). `backfill_no_original` 은 2026-12-29 레인 A 46 · B 6, 2026-12-30 레인 A 25 · B 5. 그 이틀의 KR 새 매수는 0 이다(보수 쪽).
- **확인**: `verify` rc 0(24 단계 바이트 동일, 21 → 24) · 세기 스크립트 rc 0 · `report --as-of 2026-12-30` rc 0 · 상태 JSON 72 · 공시 캐시 변화 0 · 타이머 14 → 12.
- **지킨 것**: 승인된 조건 그대로(실행 날짜 2026-12-30 · 상한 900 · 900 · OpenDART 1) · 추가 실 API 호출 0(확인은 모두 외부 호출 0) · 판정 규칙 · 도구 코드 변경 0 · 값 · 가격은 기록에 옮기지 않음.
- **엔진 영향**: 두 실행 창에서 `engine.log` · `soak.log` 한도 줄 0. 두 회차 사이에 engine 1(16:03:50 — soak 묶음과 같은 초).
- **남은 위험**: 429 두 번(2026-12-29 · 2026-12-30)의 원인은 모른다 — 2027-01-04 부터의 KR 회차에서 다시 날 수 있고, 신호 회차가 빠지면 다음 날 체결 회차(상한 250)가 같은 문제를 만난다. 2026-12-30 의 `regime_reduce` 사건이 `011200` 보유에 미치는 일은 읽지 않았다.
- **확인하지 못한 것**: 위 둘 · 2026-12-29 지수 봉 수 249 의 까닭 · 실행 출력 종목 수와 신호 행 수의 차이 · 2026-12-31 US 회차의 상세 · 저장소 전체 시험 · `make gate`.

## 108. KR 429 두 번의 원인 조사 — 도구가 스스로 묶음을 비운 것은 아님, 원인 미확정(2027-01-01, Manager 직접)

- **대상**: 사람 지시 「원인 확인 해」 에 따른 읽기 전용 조사와 그 기록(`analysis/measurements/5.2-kr-429-cause-2027-01-01.txt` · design D10 187 · tasks 5.2 아래 줄). 코드 변경 0 · 외부 호출 0.
- **적대 리뷰 · gstack 리뷰 · 변이 판 — `not-applicable`**: 코드가 바뀌지 않았다.
- **확인한 것**: ① 도구의 candles 간격은 100ms(2초 ÷ limit 20)이고 실측 초당 약 5 요청이다. ② 두 429 응답은 Remaining 2 이상 · Limit 20 을 달고 왔다 — 명세 사본의 묶음 소진 429(「429 시 0」)와 다르다. ③ 같은 시각에 이 기계의 다른 타이머는 없고, 같은 키를 쓰는 다른 도구의 429 기록은 0 이다.
- **확정하지 못한 것**: 실제 원인. 명세가 이름만 적은 앞단 한도(`edge-rate-limit-exceeded`)일 수 있으나 도구가 429 응답의 오류 코드를 남기지 않아 가르지 못한다.
- **분기 주장에 대한 표시**: 간격 · 계측의 동작은 주석 인용과 손 읽기다. `tools/logic-map` AST 산출물은 만들지 않았다 — 이 절은 코드 변경의 근거가 아니라 조사 기록이고, 수리를 시작하면 그때 대상 함수의 산출물을 먼저 만든다.
- **지킨 것**: 추가 실 API 호출 0 · 엔진 로그는 줄 수와 시각만 · `journal.db` 안 염 · 판정 규칙 · 도구 코드 변경 0 · 타이머 변경 0.
- **남은 위험**: 원인을 모르므로 2027-01-04 뒤 KR 회차에서 429 가 다시 날 수 있다. 신호 회차가 빠지면 다음 날 체결 회차(상한 250)가 메우기를 끝내지 못한다(D10 184 · 186).

## 109. 첫 429 응답의 내용을 계측 줄에 남김(2027-01-01, design D10 188)

- **대상**: `run_meter.go`(`note` · `String` · 필드 하나), 새 파일 `run_meter_429.go` · `run_meter_429_test.go`, `run_meter_test.go`. AST 산출물 `analysis/ast-evidence/5.2-meter-429--*`, RED `analysis/tdd/5.2-meter-429-red.txt`.
- **적대 리뷰(구현과 분리된 에이전트 1)**: 막을 것 0. 변이 15 가운데 12 잡힘 · 3 생존. 지적 4건을 모두 반영했다.
  1. HTTP/1 에서 본문을 읽다 취소 · 시간 초과가 나면 엿보기가 첫 오류를 삼켜 다음 읽기의 오류 글자가 바뀜(리뷰어 실측, 분류 결과는 같음) — 받은 오류를 그대로 넘기게 고침.
  2. Close 전달에 시험 없음(M12 생존) — 닫힘 수 단언을 더함.
  3. 코드 모양 검사의 끝 고정 · 길이 상한에 시험 없음(M13 · M14 생존) — 사례 둘을 더함.
  4. 봉투가 아닌 JSON 을 「없음」 으로 적음 — 「못 읽음」 으로 가름.
- **반영 뒤 다시 돌린 변이**: 생존 셋과 새 변이 둘(M16 · M17) 모두 잡힘, 앞뒤 대조군 통과(`analysis/mutation/5.2-meter-429-mutation-2027-01-01.txt`).
- **둘째 리뷰(gstack) — `not-applicable`**: High-risk 경로도 게이트 판정도 아닌 도구의 관측 출력이다(비례 원칙).
- **시험**: `go test ./tools/a233-lane-paper-compare ./internal/accountbudgetruntime` 통과 · `go vet` rc 0. 저장소 전체 시험 · `make gate` 는 돌리지 않음(보류 지시 유지). 실 API 호출 0.
- **남은 위험**: 429 의 원인은 여전히 모른다. 이 변경은 다음 429 때 가를 값을 남길 뿐이다.
