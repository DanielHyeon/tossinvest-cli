# a169 issues

## 1. 사람 결정 — 열린 질문 Q1~Q12 (2026-10-23)

사용자 답(2026-10-23, Manager 경유): 「Q1~Q12 전부 권장」 — proposal 「열린 질문 + 권장 기본값」의 권장안을 그대로 채택한다.
정본은 proposal 「사람 결정 (2026-10-23)」 표이고, 이 표는 그 사본이다.

| Q | 결정(원문 「권장」) | 이 change 에서 반영할 곳 |
|---|---|---|
| Q1 | U0 · U1 개장 + 30 초, U2 09:30:30 KST 1 회. 선행 정보 차단은 평가기 밖 종목군별 귀속 필터 | design §선정 시각 · 귀속 |
| Q2 | 세션당 1 회 고정 | design |
| Q3 | 직전 20 거래일 일봉 평균(20 일 미만 제외 · 사유 기록), 공식 달력, `tradingVolume` 누적 여부는 첫 세션 1 분봉 합 대조 | design · 첫 세션 영수증 |
| Q4 | 일봉 분산 일정(design) · `/stocks` 1 회 · 분봉 합집합 1 회 폴. 측정 전 리허설 1 세션, 10 분 창 수집 300 초 초과면 재질문 | tasks 3.1 |
| Q5 | 한 번 평가 · 귀속 필터 통과 종목군 전부 귀속 + 겹침 표 · 고유 종목 부분 집계 | 보고서(tasks 4.1) |
| Q6 | a140 도구에 종목군 입력 추가, 기본값 a140 동작(판 digest 불변 시험), **a140 archive 뒤 착수** | tasks 2.2 · 2.3 |
| Q7 | 필터 전 상위 100 · 종목별 제외 사유 원장 기록 + `excludeInvestmentCaution=false` 랭킹 1 GET/세션 | design · 원장 |
| Q8 | 칸별 n ≥ 30 · 평균 순 R > 0 → 후속 검토 후보, 아니면 중단 근거 유지, n < 30 보류 | 보고서 |
| Q9 | a128 D2 §7 유형 대응, 판정 칸 STOCK · ETF · ETN(기타 · 미분류는 개수만) | 보고서 |
| Q10 | 30 미만 종목군은 받고 「30 미만 세션」 표시, 세션 무효 아님 | 원장 · 보고서 |
| Q11 | `securityType` 노출 먼저 진행 | tasks 2.1(지금) |
| Q12 | 첫 세션(또는 리허설) 영수증으로 ETN 심볼 형식 확인, 6 자리 밖이면 재질문 | tasks 3.1 |

남은 사람 확인: Q4 의 WARNING(리허설 결과에 따름) · Q12 의 심볼 형식(영수증에 따름). 둘 다 측정 전 리허설에서 나온다.

## 2. 사람 결정 — design freeze 남은 확인 (2026-10-28)

사용자 답(2026-10-28, Manager 경유): 「권장대로」. design §12 의 넷에 대한 답이고, design §13 에 같은 표가 있다.

| # | 결정 | 반영할 곳 | 비고 |
|---|---|---|---|
| D1 | U2 선정 시각 = 개장 + 30 분 30 초(09:30:30) 수락 | design §2 | — |
| D2 | **생략 안 함(리뷰 §4 P1-2 반영, 2026-10-28)** — 개장 직후 시작 호가 일괄 조회는 a140 기본 동작대로 읽는다. 「a140 과 바이트 동일」 범위는 원래대로(setup · 단계 전이 · 라벨) | design §7.3 · §13 · spec | 처음 답(「생략 채택 — GET 120 절감」)은 생략이 GET 을 줄이지 않고 첫 평가 분으로 옮길 뿐이라(review §4 P1-2) 같은 날 다시 물어 「권장대로」로 대체 |
| D3 | 리허설 WARNING(300 초 초과) 시 (a) 종목군당 20 | design §1 `per_universe` · §7.4 · tasks 3.1 | 20 판은 새 판 + 재리허설 1 세션, 그래도 WARNING 이면 측정 없이 재질문(review §4 P2-1 · P2-2) |
| D4 | 6 자리 숫자 필터 유지, 영문 혼합 코드(`0101N0`)가 빠지는지 리허설 영수증으로 확인 | design §3.1 · tasks 3.1 | Q12 |

## 3. review §4 반영 뒤 남긴 것 (2026-10-28)

독립 리뷰(review §4) 발견 중 문장으로 닫지 못하고 측정 · 사람에게 남긴 것. 발견별 반영 위치는 review §5.

| # | 남긴 것 | 사유 | 닫는 곳 |
|---|---|---|---|
| P2-3 | 5 세션이면 9 칸 거의 전부 「보류」 예상 — 세션 연장 · 갈래 합친 보조 집계 여부 | 측정 세션 수와 보고 범위는 사람 결정(design 은 고르지 않음). 근거 a140 종목-세션 150 → 라벨 22 | design §9 · §12-5, 측정 전 사람 확인 |
| P3-2 | 09:30:30 보충 일봉 수가 클 때 09:2x 에 랭킹 2 GET 으로 후보를 한 번 갱신하는 선택지 | 보충 수는 리허설 `budget` 행 `daily_topup` 으로만 알 수 있음. `selected_at` 정의는 design §3.2 에서 닫음 | 리허설 뒤 판단 |
| P3-3 | 랭킹 `tradingVolume` 누적에 정규장 1 분봉 밖 거래(장전 시간외 · NXT 등)가 드는지 | 미확인 — OpenAPI 가 누적 기준을 적지 않음. 경계 기준 `rankedAt` · 불합격 크기 기록은 design §4.4 에서 닫음 | 리허설 `numerator_check` 불합격 크기의 부호 · 크기 → §12-4 |
| P3-4 | 결측 = 0 구분 불가(`parseDecimal` · `Volume omitempty`) | 생산 코드(`internal/official` · `internal/domain`) 편집은 범위 밖. 기록 칸(`zero_volume_days` · `V == 0`)과 한계 문구로만 다룸 | 보고서 한계 문구 |
| P3-6 | U2 새 종목의 선정 전 돌파가 바로 ARMED 로 가 MARKET_DATA 를 읽고 귀속 없는 라벨을 냄 | 막으면 a140 과의 신호 동일성이 깨짐 — 비용으로만 셈. a140 `report` 출력 인용 금지는 design §1 에서 닫음 | 리허설 `budget` 행 |
| — | a128 의 같은 일봉 경계 결함 | 이 change 범위 밖 — a128 `issues.md` 에 발견 기록만 남김(2026-10-28) | a128 |

## 4. review §6 반영 뒤 남긴 것 (2026-10-29)

재리뷰(review §6) 발견을 문서로 옮기고(위치 review §7) 문장으로 닫지 못한 것. 사람 결정 D5(별도 키)는 design §13.

| # | 남긴 것 | 사유 | 닫는 곳 |
|---|---|---|---|
| P1-3a | **[미측정]** Open API rate limit 이 키별인지 계좌별(또는 IP별)인지 | 공식 문서(open-api.md:67~78)는 그룹별 초당 한도만 적고 단위를 적지 않음. 계좌별이면 별도 키도 MARKET_DATA 예산을 엔진과 나눔 | 리허설의 엔진 rate limit 줄 수 · 도구 `gap` 행의 429 사유 수(design §7.5 · §14-5). 0 이 아니면 측정 0 · 재질문 |
| P1-3b | 리허설 1 세션 자체는 계좌별 한도일 때 공유 예산으로 돎 | 판별 수단이 리허설뿐. a140 은 같은 키로 5 세션을 돌았음 | 엔진 보유 0 인 날 리허설 권장 — 사람 결정(design §12-7) |
| P1-3c | **[미측정]** 엔진 로그가 429 를 어떤 문구로 찍는지 | 오류 값은 `official: rate limited`(errors.go:15)지만 엔진의 감싸기 · 로그 형식은 보지 않음 | runbook 은 `rate limited` · `429` 둘을 보수 쪽으로 셈(design §14-5) |
| P1-3d | **[가정]** 엔진 프로필 = `~/.config/tossctl`(= compose `${TOSSOS_CONFIG_DIR}`) | 운영 override(`~/.local/share/tossos-deploy/`)를 읽지 않음(운영 접근 금지) | runbook §14-1 에서 사람이 확인하고 `--config-dir` 로 명시 |
| P1-3e | 응답 헤더 `X-RateLimit-Remaining` 으로 공유를 GET 0 으로 직접 보는 선택지 | `official.RateBudget` 이름이 기존 시험 `TestNoMutatingAccountOrWriteSurfaceIsNamed` 허용 목록 밖이라 그 시험 함수를 고쳐야 함(FLM 대상 +1). 사용자 요구 범위(엔진 429 = 0) 밖 | 리허설에서 429 가 0 이 아니거나 판별이 필요해지면 사람에게 제안 |
| .env | **[미측정]** 저장소 루트 `.env`(별도 키 · 엔진 키가 같이 있음)의 권한이 `755` 로 보임 | `/mnt/D` 가 fuseblk(ntfs)라 이 권한 값이 실제 접근 제어인지 알 수 없음. 값은 읽지 않음 | 사람 판단 — 측정 프로필은 홈 파일 시스템의 `0600` 파일로 따로 두고(design §14-3, G4 가 강제), `.env` 의 보관 위치 · 권한은 이 change 범위 밖 |
| P2-2a | **[미측정]** 09:30:30 U2 보충 일봉 수와 마감(09:30:55) 안 완료 여부 | 보충 대상은 09:00:30 뒤 두 top-100 에 새로 든 후보뿐이나 그 수를 모름. 응답 시간 0 이어도 마감 안 용량 ≤ 96 GET | 리허설 `budget` `daily_topup` · U2 cohort `status`. 늦은 선정이면 측정 전 재질문(design §12-8, §3 P3-2 와 함께) |

## 5. review §8 반영 뒤 남긴 것 (2026-10-29)

재리뷰(review §8, FAIL P1 4 · P2 2)를 Manager 결정대로 문서에 옮기고(위치 review §9) 문장으로 닫지 못한 것. 선행 조건은 design §7.5 · §14 · spec 과 같다.

| # | 남긴 것 | 사유 | 닫는 곳 |
|---|---|---|---|
| P1-6a | **[미측정]** 엔진이 **모든** 브로커 429 를 `engine.log` 한 줄로 남기는지 | 429 → `official: rate limited`(errors.go:15 · `classifyStatus` B4@54)는 코드 사실이지만, 엔진에 rate limit 전용 로그 줄은 없고(precheck.go:41 주석 1 건) 오류 문자열을 찍는 경로에서만 보임. 조용히 재시도 · 대체하는 경로가 있으면 감시기가 못 봄 | 감시기는 보수 패턴으로 보이는 것을 끊음. 완전성은 엔진 쪽 로그 계약이 필요 — 엔진 편집은 이 change 범위 밖(필요해지면 별 change, 사람 결정) |
| P1-6b | 첫 엔진 429 자체는 막지 못함 · 취소 직전에 나간 도구 GET 최대 1 | 감시기는 엔진이 쓴 줄을 읽은 뒤 반응함(폴 250 ms) | 보수 쪽 수용 — 엔진의 429 처리(재시도 여부)는 [미측정] |
| P1-6c | **[가정]** 운영 엔진이 콘솔 `startEngine` 으로 떠 stdout 이 `ENGINE_CONFIG_DIR/engine.log` 이고, 그 파일(0600, 컨테이너 UID)을 호스트 사용자가 읽을 수 있음 | 운영 컨테이너 · 파일 권한을 보지 않음(운영 접근 금지) | 못 읽으면 감시기가 시작 거부(fail-closed). 안 자라면 runbook §14-5 가 그 세션을 측정에서 뺌 |
| P1-6d | `429` 패턴의 거짓 양성(가격 · 수량 · id) | 단어 경계로 줄였지만 남음 | 보수 쪽(세션 하나 버림). 잦으면 리허설 뒤 사람이 패턴을 좁힐지 결정 |
| P2-4a | G5 · G6 가 엔진 자격증명 · 토큰 파일 바이트를 디코드 버퍼에 잠시 올림 | 좁은 reader 는 `SecretKey` Go 값을 안 만들지만 Go 는 버퍼 지우기를 보장 못 함 | 더 강한 격리(등록 단계가 남긴 지문만 읽기)는 등록 도구가 하나 더 필요 — 사람이 원하면 별 작업 |
| P1-7a | **[가정 → 사람 확인]** `ENGINE_CONFIG_DIR` 값 | 운영 override 를 에이전트가 읽지 않음 | runbook §14-1 에서 사람이 확인 · G2(b) 가 `engine.lock` · `engine.log` · 자격증명 존재로 틀린 E 를 거부 |

## 6. a166 착지까지 측정 보류 (사람 결정 2026-10-29)

사용자 답(2026-10-29, Manager 경유): 「권장대로」 — a169 의 리허설(tasks 3.1)과 측정(3.2)을 **a166(계좌 공유 3 req/s 상한 · 모든 429 기록) 착지 뒤로 보류**한다.

**보류 사유**

- 사용자 결정(2026-10-22, `verify-execution-capability/issues.md:578` 결정 3): 「3 req/s 는 계좌 전체 공유」. 그래서 별도 앱 키(D5)로는 예산이 나뉘지 않는다 —
  design §7 의 그룹별 10/s · 5/s 기준 계산(표시 「재계산 필요 — 보류」)과 §7.5 의 「한도 단위 [미측정]」 전제가 이 결정으로 바뀐다.
- U2 보충 최악 200 GET(약 50 초, design §4.5)은 3 req/s 계좌 공유 상한을 넘는다.
- review §10 P1-9(재시도에 삼켜져 로그에 안 남는 429)는 a166 이 소유한다 — 이 change 의 `engine.log` 감시기만으로는 닫히지 않는다.

**재개 조건(셋 다)**

1. a166 이 main 에 착지한 커밋 sha(이 표에 적는다).
2. 측정 도구(a169 모드)도 a166 의 **wire 단위 admission**(계좌 공유 3 req/s)을 타서 엔진과 같은 상한 아래에서만 GET 을 낸다 — 도구 자신의 250 ms 직렬화로 대신하지 않는다.
3. 모든 429 가 a166 의 **정규 이벤트**로 남아(재시도에 삼켜진 것 포함) 감시 · 중단 판정의 입력이 된다.

재개 때 할 일: design §7 의 예산 문장 재계산 · §4.5 마감 용량 재계산 · §7.5 감시기를 a166 이벤트 기반으로 다시 볼지 결정 · review §10 P1-8 · P1-10 처분(review §11).

## 7. 측정 시작 기준점의 과거 gap 처리 (2026-10-31 사람 결정)

사용자 답: 「현재 안정된 시점부터 시작하고 과거 gap은 제외」. stable snapshot에서 얻은 현재 Event/Gap cursor를 시작 기준점으로 잡고 이전 gap을 측정 중 새 사건으로 세지 않는다. 기록 삭제·복구 완료·현재 pending/dirty/읽기 오류 허용을 뜻하지 않는다. 기준점 뒤 gap/429와 무결성 오류는 전송 전 거절한다. `analysis/prewire-fence-plan.md`가 구체 계약이며 독립 검토 전에는 구현하지 않는다. 실제 a169 모드 연결·활성 엔진 결속·당일 abort 저장·운영 재개는 별도다.

## 8. 당일 영속 상태의 정상 재개 계약 유지 (2026-11-06 Manager)

사용자 「네 진행하세요」에 따라 다음 내부 로트를 준비한다. 최초 검토한 일별 immutable claim은 Q2의 정상 재개까지 금지하므로 채택하지 않는다. 정상 재개 여부를 질문했으나 기존 사람 결정 Q2로 이미 해소돼 질문을 철회했다. 정상 일시중단은 paused에서 재개, 오류중단/실행 중 비정상 종료/수집 완료는 aborted/active/completed로 새 수집을 막는다. Pause의 caller drain·이후 전송 금지와 저장 commit 후 오류의 의미는 `analysis/daily-session-plan.md`에 명시한다. 이 로트는 storage 내부 기능이며 실제 measurement·engine identity·first Write 결속·운영 승인이 아니다.

## 9. design 재작성의 입력 — a169 점수는 표시용, 판정에 쓰지 않는다 (2026-12-07 사람 결정)

재작성(§6 재개 조건 뒤)은 아래를 **입력으로 고정**하고 시작한다. 지금 코드는 바꾸지 않는다 — 별도 change 도 만들지 않는다(사람 지시).

사람 결정(2026-12-07, a233 의 KR 일봉 측정 보고에 대한 답):

- 「a169 점수는 **판정에 쓰지 말고 표시용**으로 두세요. 순위 근거로 쓰지 말고, 거래량 기반 항목에는 「NXT 포함」을 붙입니다.」
- 「별도 change를 지금 만들지 마세요. 대신 a169 점수가 「판정에 쓰지 않고 표시용」이라는 사실과 「20일 거래량에 NXT 포함」을 재작성 문서의 입력 절에 못 박아 두세요.」

재작성이 지켜야 할 것:

1. U2 점수(`a169U2Score` 의 `RatioPPM` · `IncreasePPM`)는 **표시 열**이다. 판정 · 순위 · 종목군 선정의 근거로 쓰지 않는다.
2. 거래량에서 나온 모든 항목(점수의 분모 `S20`, 비율, 보고서의 거래량 열)에 **「NXT 포함」**을 표기한다.
3. 지금 정의의 U2(proposal 표 「거래량 증가율 상위 30」, Q3)는 이 점수를 **선정 기준 자체**로 쓴다. 1번과 양립하지 않으므로
   재작성은 U2 를 어떻게 둘지(종목군에서 빼기 / 다른 선정 기준) **사람에게 묻고 시작한다** — 여기서 정하지 않는다.
4. **strict 경고 3건을 같은 재작성에서 닫는다**(사람 결정 2026-12-07 — 지금은 막히는 채로 둔다). `openspec validate
   a169-breakout-universes-are-compared-in-shadow --strict` 는 rc 1 이다(non-strict rc 0). strict pre-commit(a234)이 설치된 뒤에는
   이 change 를 만지는 첫 커밋이 아래 셋을 함께 닫아야 통과한다.

strict 경고 원문(openspec 1.16.0, 브랜치 `docs/a169-rewrite-input-score-display-only` `f26f1f83c` 에서 실행 — a169 의 spec 은 main
`559babdd7` 과 같다). 셋 다 같은 문구다: `Requirement text is very long (>500 characters). Move examples and edge cases into
scenarios, or split it into separate requirements that each state one behavior.`

- `breakout-retest-strategy-lane/spec.md`: ADDED "breakout universe variants are measured against the a140 baseline without changing the signal"
- `official-read-compatibility/spec.md`: ADDED "dormant shadow session storage preserves same-day interruption state"
- `official-read-compatibility/spec.md`: ADDED "an optional measurement observation fence starts from a stable current cursor"

닫는 방법: 요구사항 본문의 예시 · 경계 조건을 시나리오로 옮기거나, 한 요구사항이 한 행동만 말하도록 나눈다.

근거(코드 사실 — main `559babdd7` 에서 읽음, 재작성 때 현재 HEAD 로 다시 확인할 것):

- `a169U2Union` 은 제외되지 않은 후보를 `Score.RatioPPM` 내림차순으로 정렬해 앞에서 `n` 개를 고른다
  (`tools/a140-breakout-signal-shadow/a169_u2_union.go:102-105` 정렬, `:121-127` 선택). 즉 점수가 U2 의 선정 기준이다.
- `a169U2Union` 의 호출자는 시험 파일뿐이다(`a169_u2_union_test.go` 13곳, 비-시험 0). 지금 도는 어떤 판정도 이 점수를 쓰지 않는다.
- 점수의 분모는 오늘을 뺀 직전 20 거래일 **일봉 거래량** 합이다(`a169_u2_score.go:56-70`).

근거(측정 — a233, 브랜치 `feat/a233-value-and-trend-lanes-paper-compared`, 아직 main 에 없음):

- KR 종목 일봉의 거래량 · 고가 · 저가는 **NXT 를 포함한다**: 일봉 거래량 ÷ 그날 전체 1분봉 합(08:01~20:00) 0.9908~0.9988,
  ÷ 정규장 1분봉 합 0.7755~0.8460(005930 3일 · 000660 1일, 커밋 `848573bbb` 의
  `openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/measurements/kr-daily-vs-minute-2026-12-07.txt`).
- 같은 change 의 확대 측정(4종목 × 10거래일, 미커밋 시점 기록): 일봉 시가 = 08:01 봉(NXT 프리 첫 분) 시가 40/40,
  일봉 종가 = 20:00 봉(NXT 애프터 마지막 분) 종가 36/36(4건 못 잼) — 못 잰 4건은 후속 측정에서 4/4 일치해 40/40.

안 잰 것: 점수의 분자(랭킹 응답의 당일 누적 `tradingVolume`)가 NXT 를 포함하는지. 분모만 NXT 를 포함하고 분자가 정규장만이면 비율이
체계적으로 낮게 나온다 — Q3 의 「첫 세션에 1분봉 합과 대조」를 할 때 정규장 합과 전체 합 **둘 다**와 대조할 것.
