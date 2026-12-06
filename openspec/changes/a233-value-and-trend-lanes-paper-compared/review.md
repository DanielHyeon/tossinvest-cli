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
