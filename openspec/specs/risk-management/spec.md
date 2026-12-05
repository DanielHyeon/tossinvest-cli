# risk-management Specification

## Purpose
Guardian 판정 체인(고정 순서·reason-code)·위험 기반 수량·발급 절차와 예약 권위·정책 수치 provenance·kill switch·운영 모드(모드×클래스 표) 요구사항.

## Requirements

### Requirement: Guardian 판정 체인
모든 자동 진입 의도는 Guardian 판정 체인을 통과해야 하며(SHALL), 체인은 고정 순서로 평가되고 첫 실패에서 정지한다: kill switch/운영 모드 → 게이트 상태(진입 차단 latch: 401/403·SLO 위반·RECONCILE·recovery 미완료) → 심볼 allowlist → 구조적 손절 계약(No Stop=No Trade·보호적 stop·실질 본전 미달 target 거부) → 주문 크기 한도 → 최소 RR(신규 검사) → 현금 검증(비용 포함) → 당일 재진입 규칙 → 총 개방 노출 한도 → 일일 손실 한도 → 중복 주문 검사 → ALLOW. 각 거부는 안정적 reason-code로 기록된다(SHALL).

**순서의 권위는 이 표다**(SHALL — StockOS `evaluate_guardian`과의 대응은 `docs/guardian-chain.md` 참고 산출물로 남기되 순서 보존을 규범으로 주장하지 않는다: 원 체인에는 미이식 단계가 섞여 있고 최소 RR은 원 체인에 없는 신규 검사다). 이식 분류의 열거(SHALL):

- **이식**: kill switch·모드, 진입 latch, 손절 계약(reason: STOP_MISSING·STOP_NOT_BELOW_ENTRY·TARGET_NOT_ABOVE_ENTRY·INVALID_TARGET_STOP·TARGET_BELOW_BREAK_EVEN), 주문 크기(INVALID_ORDER_SIZE·MAX_ORDER_EXCEEDED), 현금(INSUFFICIENT_CASH·비용 포함), 당일 재진입(쿨다운 기본 30분 `[미검증]`·당일 심볼당 최대 진입 수 기본 2회 `[미검증]`·**미체결 매수 존재 시 진입 차단 PENDING_BUY_ORDER_BLOCKED**), 총 노출, 일손실, 중복 주문
- **신규**: 최소 RR, 심볼 allowlist, STOP_MISSING(원본은 생성자 강제라 카운터파트 없음), 하루 매수 총액(DAILY_TURNOVER 의 매수 측 — 체인 단계가 아니라 결정·예약 원자 트랜잭션에서 판정한다: 「하루 매수 총액 한도」 요구), 최대 보유 포지션 수(MAX_POSITIONS — 체인 단계가 아니라 결정·예약 원자 트랜잭션에서 판정한다: 「최대 보유 포지션 수 한도」 요구)
- **제외**: KIS 고유(CASH_ONLY 등), LLM 게이트, capital stage, ARM/DASHBOARD 확인(운영 UI 소관 — 게이트 flip 승인이 대체), LIVE_DISABLED(인터록이 대체), BUY_PAUSED/SELL_ONLY(운영 모드가 대체), 미국장 진입 시간창, CANCEL_RATE(P3), SELL_COST_BUFFER(§0.3)
- **구조 대체**: 레버리지/인버스·ETF/ETN 클래스 차단 → 심볼 allowlist(분류 소스 `[미측정]`, P3 재설계)

체인의 모든 입력은 의도 필드·브로커 스냅샷·journal 상태에서 온다(SHALL — 신호 계층 산물 없음: 구조적 RR 계산·등급배수는 P3). 총계 한도의 경계값은 도달 시 차단(≥)이며(SHALL — 예약 트랜잭션의 실장과 일치), 주문 단위 한도는 포함 상한(초과 시 차단)을 유지한다. 최대 보유 포지션 수는 허용되는 최대 개수이므로 그 개수를 넘게 될 때 차단한다(SHALL — 「최대 보유 포지션 수 한도」).

#### Scenario: 체인 첫 실패 정지
- **WHEN** kill switch가 활성인 상태에서 진입 의도가 평가되면
- **THEN** 후속 판정 없이 KILL_SWITCH_ACTIVE로 즉시 거부된다

#### Scenario: allowlist 밖 심볼
- **WHEN** allowlist에 없는 심볼의 진입 의도가 평가되면
- **THEN** SYMBOL_NOT_ALLOWED로 거부된다

#### Scenario: 총계 경계값 도달
- **WHEN** 당일 실현 손실이 한도에 정확히 도달한 상태에서 진입 의도가 평가되면
- **THEN** DAILY_LOSS_LIMIT_REACHED로 거부된다 (계좌자본 0 이하이면 즉시 차단)

### Requirement: No Stop = No Trade와 위험 기반 수량
손절가가 없거나 보호적이지 않은 진입 의도는 수량 계산 이전 단계에서 거부되어야 한다(SHALL). TossOS는 long-only이므로 진입은 매수이고 보호적 손절은 `stop < entry`이며, 매도는 보유수량 이하 reduce-only, short 노출은 구조적으로 금지된다(SHALL NOT). 위험 기반 수량은 `floor(위험예산 / (entry − stop))`이고(등급배수는 P3까지 1.0 고정 — 보수 하한), stop 폭 0 이하는 수량 0(fail-closed)이다(SHALL). 최소 RR은 의도 필드의 순수 산술 `(target − entry) / (entry − stop)`로 검사하며(신규 검사 — 세션 구조 기반 산출은 P3), 기본값 2.0 미달·계산 불가는 거부한다(SHALL — 0 대체 금지).

**임계값 2.0의 provenance는 총·구조 RR 기준에 한정된다**(SHALL — 순 기준으로 이전 적용해서는 안 된다): 인용 출처는 StockOS 라이브 게이트 `live_entry_contract.py:53`의 2.0(시장 한정·설정 범위 1.0~5.0의 구조 RR 플로어)과 `default_lock` 초기값(Plan 044가 1.3으로 완화 — §0.9상 미추종)이다. **1.5를 기각한 근거는 설정 범위의 최저 티어 값이라는 사실이며 이 근거는 기준(총·순)에 의존하지 않는다**(SHALL — 기준을 순으로 바꾸는 것만으로 이 기각이 해소되지 않는다).

순 기준 선례로 거론되는 시장별 KRX 1.5 / US 2.0과 사후 분석 처방 1.3은 **파일·문서 경로와 검증 상태를 병기하지 않는 한 provenance 없는 수치다**(SHALL NOT — 출처 없는 수치를 선례로 인용해서는 안 된다). 순 기준 임계값을 정하는 change는 총 기준 2.0을 승계 근거로 인용할 수 없고(SHALL NOT), 관측된 분포에서 도출해야 한다.

**provenance 규율이 완화 경로가 되어서는 안 된다**(SHALL NOT). 순·총 기준의 엄격성 순서는 **손절 폭에 따라 뒤집힌다**: 실질본전 비율을 `c`, 순 임계값을 `r`, 총 임계값을 `R`(`R > r`)이라 하면 두 요구 target이 같아지는 손절 폭은

```
s* = (1 + r)(c − 1) / (R − r)
```

이다. `r=1.5·R=2.0`에서 `s* = 5(c − 1) ≈ 5 × (매수측 요율 + 매도측 요율)`이며, 현행 `DefaultModel`에서 KR(`c` = 1.0050201) `s*` = **2.51%**, US(`c` = 1.0212336) `s*` = **10.62%**다. 손절 폭이 `s*`를 넘으면 순 1.5가 총 2.0보다 느슨하다 — KR 손절 −5%에서 총 2.0은 target +10.000%를 요구하는데 순 1.5는 +8.755%만 요구한다(그 target의 총 RR은 1.751로 현행 거부 대상이다).

**이 두 교차점은 `[미검증]` 과대추정 요율에서 나온 상한이다**(SHALL — 2b 실측이 요율을 낮추면 `s*`도 낮아져 완화 구간이 넓어진다: 수수료 0.015%·거래세 0.18%면 `c` = 1.0021041, `s*` = **1.05%**). 교차점 수치는 비용모델 지문과 함께만 인용될 수 있다(SHALL). US 교차점이 10.62%라는 사실이 증명 의무를 면제하지 않는다(SHALL NOT — TossOS는 손절 폭 상한을 갖지 않으므로 그보다 넓은 손절도 허용 입력이다).

순 기준으로 전환하는 change는 임계값의 출처와 무관하게 **지원되는 모든 시장·허용 입력에서 새 게이트의 허용 집합이 현행 총 RR 2.0의 허용 집합을 초과하지 않음을 증명해야 한다**(SHALL — §0.9). 단일 임계값 수치 비교로는 불충분하고, **반례가 하나라도 있으면 그 임계값을 채택해서는 안 된다**(SHALL NOT). 이 요구의 귀결을 명시한다: 손절 폭이 커지면 `r·s`와 `R·s`가 지배하므로 **`r < 2.0`인 어떤 순 임계값도 충분히 넓은 손절에서는 반드시 완화된다.** 따라서 §0.9를 만족하는 형태는 둘뿐이다 — 순 임계값을 2.0 이상으로 두거나, 현행 총 2.0을 **유지한 채 순 검사를 논리곱으로 추가**하는 것(후자는 구성상 단조 강화다).

진입 손절가는 사전 검사로 끝나지 않고 포지션 개시 시 exit 정책의 t0 기준선이 된다(SHALL — exit-policy).

#### Scenario: 손절 없는 진입
- **WHEN** stop이 없는 진입 의도가 평가되면
- **THEN** STOP_MISSING으로 거부되고 수량 계산은 수행되지 않는다

#### Scenario: RR 미달
- **WHEN** (target−entry)/(entry−stop)이 2.0 미만인 의도가 평가되면
- **THEN** MIN_RR_NOT_MET으로 거부된다

#### Scenario: 보유수량 초과 매도
- **WHEN** 보유수량을 초과하는 매도 의도가 평가되면
- **THEN** short 노출이 되므로 거부된다

#### Scenario: 순 기준 임계값의 근거 제한
- **WHEN** 순 기준 최소 RR 임계값을 정하는 변경이 제안되면
- **THEN** 총 기준 2.0을 승계 근거로 인용할 수 없고 관측된 분포를 근거로 제시해야 한다

#### Scenario: 손절 폭에 따른 엄격성 역전
- **WHEN** 순 기준 임계값이 어떤 손절 폭에서는 현행 총 기준보다 느슨해지는 것으로 확인되면
- **THEN** 그 값은 채택될 수 없고, 운용 범위 전체에서 느슨해지지 않는 값이 선택되어야 한다

### Requirement: 발급 절차와 예약의 권위
발급 절차는 실장 가능한 순서를 따른다(SHALL): 체인 ALLOW → **결정 영속과 예약 삽입을 하나의 journal 트랜잭션으로 수행**(신규 원자 API — 예약의 결정 FK가 만족되면서 결정과 예약 사이 크래시 창이 없다) → Gateway 제출. 총계 한도의 최종 권위는 예약 트랜잭션이며(SHALL), 예약이 거부되면 결정도 같은 트랜잭션에서 함께 롤백되어 제출 가능한 결정이 남지 않는다(SHALL — Gateway의 HELD 예약 검증이 이를 이중으로 강제한다: engine-safety delta). 예약 실패는 원인별 안정 reason-code로 기록된다(SHALL): LIMIT_REACHED(한도 도달·즉시), SNAPSHOT_RECOLLECTION_EXHAUSTED(재수집 상한·데드라인 소진), VERSION_CONFLICT(원장 버전 경합), DECISION_EXPIRED(재수집 중 결정 만료). 재수집 시 체인은 재실행하지 않는다(SHALL — 모드·latch는 Gateway 제출 시 EntryGate 재검사가 커버하고, 결정 만료(60초 — 실장 `DefaultDecisionTTL`)가 나머지 입력의 신선도 상한이다. 재수집 예산 10초 < TTL).

**관측 기록은 이 원자 트랜잭션의 구성원이 아니다**(SHALL — 진입 판정의 관측 기록 요구사항이 정의하는 seam): 관측은 트랜잭션 커밋 이후에 시작되며, 그 실패는 예약 실패 reason-code 집합에 속하지 않고 위험 거부로 분류되지 않는다(SHALL NOT).

발급 순서 자체는 변경되지 않는다(SHALL — 체인 ALLOW → 결정·예약 원자 트랜잭션 커밋 → Gateway 제출). **관측 기록은 Gateway 제출의 선행조건이거나 동기 대기 지점이어서는 안 되며, 그 실패·지연이 제출이나 HELD 예약 검증을 지연·취소해서는 안 된다**(SHALL NOT — 관측 쓰기가 제출 앞을 막으면 원장 지연이 결정 TTL을 소진해 정상 진입을 잃는다). 이 순서가 만드는 크래시 창은 관측 결손의 부분 복원 가능성으로 상계된다.

#### Scenario: 예약 거부 시 결정 부재
- **WHEN** 체인 ALLOW 후 동시 결정이 한도 잔여를 소진해 예약이 거부되면
- **THEN** LIMIT_REACHED가 기록되고, 롤백으로 제출 가능한 결정이 존재하지 않는다

#### Scenario: 발급과 제출 사이 모드 강화
- **WHEN** 발급 직후 자동 강화로 ENTRY_BLOCKED가 되면
- **THEN** Gateway 제출 시 EntryGate 재검사가 진입을 거부한다

#### Scenario: 관측 실패가 발급을 되돌리지 않는다
- **WHEN** 원자 트랜잭션이 커밋된 뒤 관측 기록이 실패하면
- **THEN** 발급된 결정과 예약은 유지되고, 제출은 정상 진행된다

### Requirement: GuardianDecision 발급자
Guardian은 engine-safety 메인 스펙의 결정 계약을 구현하는 발급자다(SHALL): EXPOSURE_RAISING 결정(RiskIntent preimage·`f(decision_id, generation)` 멱등키·인터록이 감사한 설정 한도 스냅샷·만료 60초·nonce)과 위험 감소의 ReductionIntent 결정(한도 없음)을 발급하고, `ExposureLimiter`를 구현해 자기 한도를 진술한다(SHALL — 인터록 단일 출처 검증 통과). 위험 입력은 발급 요청의 원 의도에서 오고, 발급 후 변조는 Gateway의 journal 기반 재검증이 차단한다.

#### Scenario: 발급자 한도 진술
- **WHEN** 인터록이 Guardian의 ExposureLimits를 감사된 설정 한도와 대조하면
- **THEN** 필드·Set 비트 단위로 일치한다

### Requirement: 정책 수치의 provenance

모든 한도·정책 수치는 코드에 출처와 함께 기록되어야 하며(SHALL — 출처는 ① StockOS 파일·심볼과 그 검증 상태, 또는 ② TossOS 실측이다; ②는 `verify-*` change의 `measurements.md`에 남은 관측을 **식별자로 인용**해야 한다(SHALL — 관측 번호·날짜·시장; "관측했다"는 서술은 출처가 아니다)), 사용자 미확정 시 보수 기본값 전체 집합을 사용한다(SHALL — 인터록 5필드를 전부 충족): 주문당 notional 1,000,000 KRW·주문당 수량 100주·총 노출 10,000,000 KRW·일일 손실 100,000 KRW·일일 손실 자본비 1%·통화 KRW. 하루 매수 총액 한도의 기본값은 10,000,000 KRW이며(SHALL), 그 출처는 사용자 결정(2026-10-14, change a136)이다 — 이전에 상한이 없던 새 검사이므로 이 수치의 등재는 완화가 아니다. 이 기본값은 통화가 KRW인 게이트에만 적용되며 다른 통화로 환산해 적용해서는 안 된다(SHALL NOT). 최대 보유 포지션 수의 기본값은 6이며(SHALL), 그 출처는 사용자 결정(2026-10-15, change a138)이다 — 이전에 상한이 없던 새 검사이므로 이 수치의 등재는 완화가 아니다. 개수는 통화와 무관하므로 이 기본값은 모든 통화의 게이트에 적용된다(SHALL). 건당 위험 예산은 설정 수치가 아니라 일일 손실 한도의 1/3을 통화 최소 단위로 내린 유도값이며(SHALL — 기본 집합에서 33,333 KRW, USD 승인 집합에서 16.66 USD), 그 나눗수의 출처는 사용자 결정(2026-10-15, change a139)이다 — 이전 유도(일일 손실 전부)보다 작으므로 등재는 강화다. USD 축의 승인 집합은 주문당 notional 500 USD·주문당 수량 100주·총 노출 1,500 USD·일일 손실 50 USD·일일 손실 자본비 1%이며, 이 집합은 기본값이 아니라 **운영자가 명시적으로 고를 때만** 적용된다(SHALL NOT — 통화가 하나인 게이트에서 USD를 기본값으로 두면 국내 자동 진입이 조용히 닫힌다). "Toss 검증됨" 표시는 실계좌 검증 결과에만 근거해 전환한다(SHALL NOT — 미검증 상태에서 검증됨 표기 금지). 수치 변경은 §0.9(보수 방향만) 검토와 audit 기록을 요구한다(SHALL). 완화 방향의 수치 등재는 **새 통화 축을 등재하는 경우에 한해**, 각 수치가 이미 승인된 다른 통화의 선호 안쪽에 있고(SHALL — 등가 논증과 **그 논증이 깨지는 환율**을 change 문서에 기록한다), 사람이 그 수치를 명시적으로 승인했으며, 근거를 실측 식별자로 인용할 때만 허용한다(SHALL — 셋 중 하나라도 없으면 등재하지 않는다). 환산 환율은 코드에 넣지 않는다(SHALL NOT — 등가는 등재 시점의 정책 논증이며 런타임이 계산할 값이 아니다; 통화 간 정규화는 FX staleness 경계를 가진 riskcalc의 자리다).

#### Scenario: 한도 완화 시도

- **WHEN** 일일 손실 한도를 높이는 설정 변경이 적용되면
- **THEN** audit 로그에 이전·새 값이 기록되고 변경은 사람 승인 절차를 거친다

#### Scenario: 기본값 게이트 ON 기동

- **WHEN** 사용자 미확정 기본값 집합으로 게이트 ON 기동하면
- **THEN** 인터록 한도 검증(5필드·통화)이 통과한다

#### Scenario: 실측 출처를 가진 수치의 등재

- **WHEN** StockOS에 대응 심볼이 없는 수치를 레지스트리에 등재하면
- **THEN** 코드가 그 수치의 근거를 `measurements.md`의 관측 식별자·날짜·시장으로 인용하고, 등가 논증과 그것이 깨지는 지점이 change 문서에 남는다

#### Scenario: 승인 봉투를 벗어나는 완화 거절

- **WHEN** 새 통화 축의 어떤 수치가 이미 승인된 다른 통화의 선호를 넘으면
- **THEN** 그 수치는 등재되지 않고 기존 값이 유지된다

### Requirement: Kill switch와 운영 모드 — 모드×클래스 표

kill switch는 신규 진입 차단 전용(BLOCK-ONLY)이며 어떤 소비자도 강제청산을 유발하지 않는다(SHALL NOT). 운영 모드는 mutation safety class 허용 표로 정의된다(SHALL):

| 모드 | EXPOSURE_RAISING | RISK_REDUCING | PROTECTION_WEAKENING* |
|---|---|---|---|
| NORMAL | 허용 | 허용 | 허용(audit) |
| ENTRY_BLOCKED | 거부 | 허용 | 허용(audit) |
| HALT_ALL | 거부 | 허용 | **거부** |

*PROTECTION_WEAKENING의 발급·소비는 보호주문 도입 change가 정의하며 이 표는 열을 예약한다 — **현재는 landed `RecordDecision`이 전 모드에서 이 class를 거부하므로 허용(audit) 셀은 2c 발급 도입 후에 효력을 갖는다**. HALT_ALL은 이 change 안에서는 ENTRY_BLOCKED와 행동이 같지만, 운영자 전용 진입(자동 강화 없음)이라는 승인 의미와 2c의 PROTECTION_WEAKENING 거부로 구별되므로 유지한다. EXIT_ONLY는 두지 않는다 — ENTRY_BLOCKED와 행동이 동일해지므로(구별 근거 없는 모드는 §0.7 승인 사다리의 무의미 단계다), 실제 행동 차이가 생기는 change가 재도입한다. 수동 flatten-all은 모든 모드에서 통과한다(§0.3).

모드의 강제 지점은 EntryGate 투영이다(SHALL — 모드 전환은 journal 영속과 동시에 EntryGate 계좌 latch로 투영되고, Gateway의 기존 제출 시 재검사가 이를 소비한다; 봉인된 제출 시퀀스는 변경되지 않는다). 전환 승인은 방향 비대칭이다(SHALL): 보수 방향(NORMAL→ENTRY_BLOCKED→HALT_ALL)은 자동·즉시·durable, 완화는 사람 승인(§0.7)+audit. 자동 강화 트리거와 목적 상태의 열거(SHALL): 일일 손실 한도 도달 → ENTRY_BLOCKED, 자격증명 실패(401/403) → ENTRY_BLOCKED, critical 알림 outbox 전달 실패 지속 → ENTRY_BLOCKED, exit 관측 두절 임계 초과 → ENTRY_BLOCKED, **reconcile 사이클 지속 실패(연속 5주기) → ENTRY_BLOCKED, 체결 감지 사이클 지속 실패(연속 5주기) → ENTRY_BLOCKED**(엔진 런타임 change — 대사·체결에 눈이 먼 엔진은 새 진입을 받으면 안 된다) — 전부 메인 스펙의 "신규 진입 차단"과 정합하며 HALT_ALL 자동 진입은 없다(SHALL NOT — HALT_ALL은 운영자 결정). 분석·성과 작업 실패는 트리거가 아니다(SHALL NOT — 대사·체결 감지는 실행 경로이지 분석이 아니다). 모드·kill switch·이력은 journal 영속·재시작 유지(SHALL), 동시 적용 시 보수 우선(SHALL).

#### Scenario: 손실 한도 도달 시 자동 강화
- **WHEN** 일일 손실 한도 도달로 자동 강화가 발동하면
- **THEN** 사람 승인 없이 ENTRY_BLOCKED로 즉시 전환·영속되고 EntryGate에 투영되며 알림이 발송된다

#### Scenario: HALT_ALL 중 청산
- **WHEN** HALT_ALL 상태에서 RISK_REDUCING 청산이 요청되면
- **THEN** 허용된다 (수동 flatten-all 포함)

#### Scenario: 분석 작업 실패는 비트리거
- **WHEN** 성과 집계 작업이 반복 실패하면
- **THEN** 운영 모드는 변하지 않고 분석 재시도만 수행된다

#### Scenario: 재시작 후 모드 유지
- **WHEN** ENTRY_BLOCKED에서 프로세스가 재시작되면
- **THEN** journal에서 복원되어 EntryGate 투영과 함께 유지된다

#### Scenario: 모드 완화 시도
- **WHEN** ENTRY_BLOCKED에서 NORMAL로 되돌리려 하면
- **THEN** 사람 승인 절차와 audit 기록을 거쳐야 한다

#### Scenario: 대사 지속 실패 시 자동 강화
- **WHEN** reconcile 사이클이 연속 5회 실패하면
- **THEN** 사람 승인 없이 ENTRY_BLOCKED로 전환·영속되고 critical 알림이 발송되며 루프는 재시도를 계속한다

### Requirement: Automation gate limits are the production Guardian policy source
The production `RiskGuardian` policy SHALL be derived from the automation gate's
five configured limits and one normalized currency. The Guardian's maximum
quantity, maximum order notional, maximum open exposure, maximum daily loss, and
maximum daily loss ratio SHALL produce a limit snapshot byte-for-byte equivalent
to the interlock's audited snapshot, including configured/set bits and currency.
The per-trade risk budget SHALL equal one third of the configured maximum daily-loss
amount in the same currency, rounded down to the currency's minor unit (KRW 1, USD
0.01); a currency with no known minor unit, or a third that rounds to zero, SHALL leave
the policy invalid so the gate refuses to start. The divisor's source is the user's
decision of 2026-10-15 (change a139); before it the budget equalled the whole daily-loss
amount ceiling, so one stopped-out trade could spend the whole amount ceiling (the
ratio-of-equity ceiling, which can be lower, is not considered by this rule). The change is in
the conservative direction only (§0.9) and SHALL NOT be relaxed without a new decision.
The production policy derives the budget in one function, the default policy carries the
same rule's value pinned equal by a test, and the startup audit SHALL record the derived value with the rule in its detail;
when the budget cannot be derived (for example a gate-off configuration with no daily-loss
amount) the audit line SHALL record an empty value with the reason and SHALL NOT fail the
start, so a gate-off start stays the upstream behaviour. The production Guardian's policy
version SHALL change with this rule (`engine.automation_gate/risk-policy-v2`), so every
decision preimage names the sizing rule it was issued under. The Guardian's daily buy notional ceiling SHALL equal the gate's
resolved `max_daily_buy_notional` (absent or zero resolves to 10,000,000 only when the
currency is KRW) in the same currency, and the startup interlock SHALL compare the
Guardian's declared ceiling with that resolved value; a Guardian that does not declare
one, or declares a different one, SHALL be refused. The ceiling is not part of the
five-field limit snapshot a decision carries, because the reservation transaction —
not the Gateway — is where it is measured. The Guardian's maximum open positions
SHALL equal the gate's resolved `max_open_positions` (absent or zero resolves to 6 in
every currency), and the startup interlock SHALL compare the Guardian's declared
maximum with that resolved value; a Guardian that does not declare one, or declares a
different one, SHALL be refused. The maximum is likewise outside the five-field limit
snapshot and is measured in the reservation transaction.

#### Scenario: USD policy construction
- **WHEN** the gate contains valid USD limits
- **THEN** every Guardian money field and its audited limit snapshot use USD and the configured values without falling back to KRW defaults

#### Scenario: One configured value differs
- **WHEN** any one of the five policy values, the resolved daily buy notional ceiling, the resolved maximum open positions, or the currency differs from the gate
- **THEN** the startup interlock refuses the Guardian as a single-source mismatch

#### Scenario: Risk budget derivation
- **WHEN** the Guardian policy is created from a valid gate
- **THEN** its per-trade risk budget equals one third of the configured daily-loss amount rounded down to the minor unit, and grants no larger loss budget

#### Scenario: Risk budget rounding

- **WHEN** the gate's daily-loss amount is 100000 KRW, 50 USD, or 50.75 USD
- **THEN** the per-trade risk budget is 33333 KRW, 16.66 USD, or 16.91 USD respectively

#### Scenario: Risk budget too small to size

- **WHEN** the gate's daily-loss amount is 0.02 USD so that one third rounds down to zero
- **THEN** the Guardian policy is invalid and the gate-on start is refused

#### Scenario: Gate-off start without a daily loss

- **WHEN** the automation gate is off and the configuration has no daily-loss amount
- **THEN** the start succeeds as before and the startup audit records an empty per-trade risk budget with the reason

### Requirement: Production Guardian uses the engine journal
All decisions and reservations issued by the production Guardian SHALL be
written through the same `journal.Journal` instance owned and closed by the
engine context. Production assembly SHALL NOT open a second Guardian-only
journal.

#### Scenario: Guardian issuance storage
- **WHEN** the production Guardian issues an allowed decision
- **THEN** the decision and reservations are visible through the engine context's journal and share its account scope

#### Scenario: Context closes shared ownership
- **WHEN** the command-assembled context is closed after production Guardian issuance
- **THEN** the one engine-owned journal handle is closed and no Guardian-only journal remains open

### Requirement: 진입 판정의 관측 기록
진입 체인이 판정을 내릴 때마다 그 판정의 관측 기록이 영속되어야 한다(SHALL) — **ALLOW과 거부 양쪽**. 거부는 현재 어떤 영속 경로도 갖지 않으므로(체인 판정이 메모리 상 발급 거부로만 반환된다) 이 요구사항이 거부 모집단의 첫 기록이다. 범위는 **진입(EXPOSURE_RAISING)에 한정된다**(SHALL — 청산 판정은 stop·target을 갖지 않으므로 전 항목이 결측인 행만 만든다).

기록은 자기완결이어야 한다(SHALL — 분석 쿼리가 결정 계약 테이블을 조인하지 않아도 읽힐 것: trade-analytics "분석 경로의 격리"). 항목의 열거(SHALL): 계좌·시장·심볼, 진입가·손절가·목표가, 실질본전, **총 RR**, **순 RR**, 비용 기준 표기, 비용모델 지문, **정지한 체인 단계**와 reason code, **결과 구분**, 관측 시각, 재구성 여부.

**결과 구분은 필수 열거다**(SHALL): `REFUSED_CHAIN`(체인이 거부) · `ALLOWED_ISSUED`(체인 ALLOW·발급 성공) · `ALLOWED_ISSUANCE_REFUSED`(체인 ALLOW·발급 단계 거부, 그 안정 reason-code 병기). 체인 ALLOW과 발급 성공은 같은 사실이 아니므로(발급은 한도·버전·만료로 별도 거부될 수 있다) 결정 참조의 부재만으로는 세 경우를 구별할 수 없다(SHALL NOT — 참조 null을 거부의 표지로 읽어서는 안 된다).

**정지한 체인 단계는 판정이 직접 보고해야 한다**(SHALL): 하나의 reason code가 여러 단계에서 발생하므로 reason에서 단계를 역산해서는 안 된다(SHALL NOT — 입력 결측 사유는 체인 전역에서 발생한다). 판정 값에 단계를 담는 additive 확장이 이 요구사항의 일부다.

결정 참조는 발급된 판정에만 채워지며 **외래키 제약이어서는 안 된다**(SHALL NOT): 계약 테이블의 정리·만료가 분석 행에 막히거나 전파되어서는 안 되고(같은 이유로 소비된 nonce 기록도 제약을 두지 않는다), 제약은 자기완결 요구와도 충돌한다.

기록은 결정 계약을 건드리지 않는다(SHALL NOT): `decisions`의 preimage와 그 해시, 봉인된 제출 시퀀스는 변경되지 않는다. 스키마는 additive 신규 테이블이며 기존 테이블·열은 변경되지 않는다(SHALL — §0.6). 보존 기간 정책을 갖는다(SHALL — 매 평가마다 쓰이므로 무한 증가해서는 안 된다).

#### Scenario: 거부가 처음으로 영속된다
- **WHEN** 진입 의도가 체인의 어느 단계에서 거부되면
- **THEN** 그 거부의 관측 기록이 reason code·정지 단계·결과 구분 `REFUSED_CHAIN`으로 영속된다

#### Scenario: 체인 ALLOW 후 발급이 거부된다
- **WHEN** 체인이 ALLOW를 냈으나 발급 단계가 한도·버전·만료로 거부하면
- **THEN** 결과 구분 `ALLOWED_ISSUANCE_REFUSED`와 그 안정 reason-code가 기록되고, 거부 판정으로 오기록되지 않는다

#### Scenario: 청산 판정은 기록되지 않는다
- **WHEN** 위험 축소 판정이 평가되면
- **THEN** 진입 관측 기록은 생성되지 않는다

### Requirement: 관측 기록의 결손은 복원 가능해야 하고 거래를 막아서는 안 된다
관측 기록은 결정·예약의 원자 트랜잭션 **밖**에서 수행된다(SHALL). 트랜잭션 안에 두면 관측 쓰기 실패가 결정을 함께 롤백해 체인 ALLOW를 사실상 거부로 바꾸므로, 측정 결함이 거래를 멈추게 된다.

그 대가인 크래시 창은 숨기지 않고 **부분 복원 가능성으로 상계한다**(SHALL): 관측이 없는 발급된 결정은 탐지 가능해야 한다(계약 테이블과의 안티조인). 복원되는 항목과 되지 않는 항목의 열거(SHALL): 가격 3개·시장·계좌·심볼·수량·정책 버전은 결정 preimage에서, 발급 시각은 결정 행에서 복원한다. 결과 구분은 커밋된 진입 결정이 존재한다는 사실로 `ALLOWED_ISSUED`로 정한다. **순 RR·실질본전·비용모델 지문은 복원이 아니라 재구성 시점 모델로 새로 산출하는 값이며 원래 관측값의 복원이라고 표현해서는 안 된다**(SHALL NOT — 당시 요율의 지문이 preimage에 없으므로 원래 값은 원리적으로 복원 불가다). 재구성된 행은 재구성 표지와 **발급 시각·재구성 시각 둘 다**, 그리고 재구성 시점 지문을 담아야 한다(SHALL — 한 행의 시계와 다른 행의 지문을 섞어서는 안 된다). 목표가의 복원 가능성은 최소 RR rung이 목표가 없는 진입을 거부한다는 사실에 의존하므로(preimage 계약 자체는 목표가를 선택 항목으로 둔다) 그 의존을 명시한다(SHALL).

**탐지·재구성 작업은 엔진 런타임의 감독 루프로 등록되어서는 안 된다**(SHALL NOT): 감독 루프의 반환은 전 루프 종료이므로 측정 작업의 오류가 청산 관측·체결 감지를 함께 죽이고(§0.3 위반), 연속 실패 임계는 ENTRY_BLOCKED 강화로 이어지며, 감독 루프의 트리거는 폐쇄 열거라 측정 작업이 대사 실패 트리거를 **차용**해 실패 원인을 오귀속하게 된다. 이 작업은 별개 프로세스·스케줄 경계에서 수행되고(SHALL), 그 실패는 어떤 운영 모드 트리거에도 사상되어서는 안 되며 기존 트리거 이름을 재사용해서도 안 된다(SHALL NOT).

재구성은 **관측 쓰기 데드라인을 초과한 결정에만** 적용된다(SHALL — 진행 중인 쓰기를 결손으로 오인해 재구성하면 실제 쓰기가 뒤이어 착지해 한 결정에 두 행이 남고, 라이브 임계값이 도출될 분포가 이중 계수된다). 발급된 판정의 결정 참조에는 **유일 인덱스**를 둔다(SHALL — 외래키가 아닌 유일성).

탐지·재구성 주기는 결정 행 정리 지평보다 짧아야 하며(SHALL — 결정이 정리되면 결손은 탐지도 복원도 불가능해진다), 재구성 전에 정리되어 영구 손실이 된 건수는 계수되어야 한다(SHALL).

거부 측 기록은 참조할 preimage가 없으므로 결손이 복원 불가하다(SHALL — 이 비대칭을 명시한다). 돈이 걸리지 않으므로 수용하되, 결손 자체는 계수되어야 한다(SHALL).

**관측 기록의 실패는 진입 판정을 바꾸지 않으며 운영 모드·진입 latch에 도달해서도 안 된다**(SHALL NOT): 실패는 critical 알림 등급·durable outbox 경로·미전달 알림에 의한 자동 강화·진입 게이트 차단 중 어느 것에도 진입하지 않는다. 측정 결함이 사람 승인을 요구하는 진입 차단으로 번지는 경로가 있어서는 안 된다(SHALL NOT — 메인 스펙의 "분석·성과 작업 실패는 트리거가 아니다"와 정합).

동시에 조용히 넘어가서도 안 된다(SHALL NOT). 실패는 계수되고 알림은 **`SeverityNormal` 등급**으로 발송된다(SHALL) — 알림의 전달 여부가 거래 가능성을 좌우하지 않으면서도 기록되지 않은 판정의 수를 조회할 수 있어야 한다. 관측 실패 이벤트 타입은 **critical 등급표의 구성원이 되어서는 안 되고**(SHALL NOT — 그 표의 구성원 여부가 진입 게이트 차단과 자동 강화로 이어지는 유일한 구조적 스위치다), 비구성원성을 고정하는 테스트를 둔다(SHALL — 기존 등급표 테스트는 포함만 단언한다).

**열화 계수는 관측 행과 독립된 실패영역에 기록되어야 한다**(SHALL). 관측 테이블 자체에 열화 행을 쓰는 설계는 성립하지 않는다(SHALL NOT — 디스크 소진·I/O 오류·스키마 오류로 관측 INSERT가 실패하면 같은 저장소의 열화 쓰기도 함께 실패하므로 자기모순이다). 독립 저장이 불가능한 상황에서는 구조화 로그와 프로세스 내 단조 카운터로 강등하되 거래 경로는 계속되어야 하고(SHALL), 그 강등된 계수를 재시작 후에도 durable하다고 주장해서는 안 된다(SHALL NOT).

#### Scenario: 관측 실패가 모드를 강화하지 않는다
- **WHEN** 관측 쓰기가 실패하고 그에 따른 알림 전달까지 소진되면
- **THEN** 운영 모드와 진입 latch는 불변이고, 열화 기록과 계수만 남는다

#### Scenario: 결손이 재구성된다
- **WHEN** 발급된 결정에 대응하는 관측이 없는 상태가 탐지되면
- **THEN** preimage에서 결정론적으로 재구성되고, 재구성 표지와 재구성 시점 지문이 함께 기록된다

#### Scenario: 거부 결손은 계수만 된다
- **WHEN** 거부 측 관측 쓰기가 실패하면
- **THEN** 복원되지 않고 결손 계수만 증가하며, 진입 판정은 영향받지 않는다

### Requirement: 순 RR은 관측값이며 게이트 입력이 아니다
순 RR은 `(target − 실질본전) / (실질본전 − stop)`으로 산출한다(SHALL). 실질본전은 손절 계약 rung이 이미 소비하는 값과 동일한 `BreakEvenSellPrice(진입가, 수량 1, 시장)`이어야 한다(SHALL — 하나의 본전 정의만 존재해야 두 소비자가 같은 사실을 말한다).

**최소 RR 게이트의 판정 기준은 총 RR 그대로 유지된다**(SHALL — 이 change는 어떤 의도의 ALLOW/REFUSE도 바꾸지 않는다). 순 RR을 게이트로 승격하는 것은 후속 change의 소관이며, 그 change는 관측된 분포를 근거로 임계값을 정해야 하고 추정으로 고정해서는 안 된다(SHALL NOT).

지표의 이름은 **수수료·세금 차감 후 RR**이다(SHALL — 슬리피지는 포함되지 않으므로 "비용 차감 후"라고 부르지 않는다). 비용 범위는 기록에 표기되어야 하며(SHALL), 범위가 넓어지면 표기로 구분 가능해야 한다.

관측 분포의 두 구조적 한계를 명시한다(SHALL). ① **좌측 절단**: 손절 계약 rung이 본전 미달 목표가를 이미 거부하므로 어떤 ALLOW 관측에도 순 RR ≤ 0이 나타나지 않는다 — 절단을 분포의 성질로 오독해서는 안 된다(SHALL NOT). ② **정밀도**: 실질본전이 비용 모델의 부동소수점 산술에서 오므로 순 RR 관측값은 그 상대오차를 물려받는다. 순 RR을 게이트로 승격하는 change는 판정 경계가 가격의 이진 전개에 좌우되지 않도록 정밀도를 먼저 해결해야 한다(SHALL — 이 패키지가 유리수 산술을 쓰는 이유가 그것이다).

#### Scenario: 순 RR이 낮아도 판정은 변하지 않는다
- **WHEN** 총 RR은 임계값을 넘지만 순 RR이 임계값 미만인 의도가 평가되면
- **THEN** 판정은 종전과 동일하게 ALLOW이고, 두 값의 차이가 관측 기록에 남는다

#### Scenario: 본전 정의의 단일성
- **WHEN** 순 RR 관측이 산출되면
- **THEN** 사용된 실질본전은 손절 계약 rung이 목표가를 비교한 값과 동일하다

#### Scenario: 비용 범위 표기
- **WHEN** 관측 기록이 조회되면
- **THEN** 그 순 RR이 수수료·세금만 차감한 값임이 기록 자체로 식별된다

### Requirement: 티어 상한의 사정거리

등록된 티어의 필드별 최대(이하 **상한**)는 콘솔 쓰기 경로 전용의 백스톱이며 기동 인터록의 판정에 참여하지 않는다(SHALL — 인터록은 다섯 값의 양수·유한·비율 (0,1]·통화 비지 않음만 보고 상한을 보지 않는다). 두 판정은 서로를 대체하지 않는다(SHALL NOT — 상한 통과를 인터록 통과로, 인터록 통과를 상한 통과로 읽지 않는다). 상한을 낮게 유지하는 것으로 시스템 전체의 한도를 낮췄다고 결론내서는 안 된다(SHALL NOT — 상한 아래로 표현할 수 없는 정당한 운영 요구가 있으면 운영자는 설정 파일을 직접 편집하게 되고, 그 경로에는 상한 검사가 없다; 백스톱을 우회하게 만드는 상한은 백스톱이 아니다).

#### Scenario: 상한과 인터록은 다른 질문이다

- **WHEN** 등록된 상한을 넘지만 다섯 값이 전부 양수·유한하고 비율이 (0,1]이며 통화가 있는 블록을 검사하면
- **THEN** 콘솔 저장은 거부되고 기동 인터록 규칙은 통과한다

#### Scenario: 티어 추가가 인터록을 바꾸지 않는다

- **WHEN** 레지스트리에 티어를 추가하면
- **THEN** 그 통화의 상한만 이동하고 기동 인터록이 수용·거부하는 블록의 집합은 변하지 않는다

### Requirement: KR과 US는 하나의 account-base Guardian 권위를 공유한다

Production strategy runtime은 계좌마다 정확히 하나의 account-base-currency Guardian을 사용해야 한다 (SHALL).
그 Guardian은 하나의 account-wide exposure/daily-loss 권위를 소유한다. KR과 US에 quote-currency별
Guardian 또는 독립 account-wide cap을 만들어서는 안 된다 (MUST NOT). `limit_currency`는
account base currency를 뜻하고, 주문 notional·총 노출·일일 손실·equity·risk budget은 그 base
minor unit으로 비교해야 한다 (SHALL). Market cash와 broker order cost는 market quote minor
unit으로 비교해야 하며 base와 quote 숫자를 직접 비교해서는 안 된다 (MUST NOT).

각 exposure-raising 요청은 official source가 mint한 request-scoped frozen FX authority를 사용해야
한다 (SHALL). Authority는 base/quote pair, exact decimal rate, conservative haircut,
source/version/digest, observed-at/fresh-until을 봉인해야 하며 (SHALL), caller가 제공한 raw rate나
digest를 authority로 승격해서는 안 된다 (MUST NOT). KR same-currency path도 봉인된 identity FX를
사용하고 US path는 official quote-to-base FX를 사용해야 한다 (SHALL). 같은 authority가 Guardian
sizing, aggregate와 다섯 bucket reservation, decision limits envelope와 Gateway last-moment
validation에 끝까지 사용되어야 하며 중간 재조회나 다른 환율 사용은 금지한다 (MUST NOT).

일일 손실 측정(「일일 손실 한도의 입력은 원장에서 측정된다」)과 하루 매수 총액 한도의 금액 중 account base currency 로 이미 표시된 것은 환산하지 않으며 authority 도 요구하지 않는다 (SHALL).
다른 시장의 손실 또는 매수 금액은 **그 요청과 같은 paired FX collection(같은 observedAt)에 실린 그 시장의 authority** 로만 환산해야 하며 (SHALL), Guardian 은 precheck 에서
그 authority 의 official source · base/quote pair · 신선도를 검증해야 한다 (SHALL). 그 authority 가 없거나 검증에 실패하면 그 요청의 신규 exposure 를 fail-closed 로 거부해야 한다 (SHALL).
이 환산을 위해 FX 를 재조회하거나, caller 가 제공한 환율 또는 다른 파도의 authority 를 써서는 안 된다 (MUST NOT). 이 조항은 요청의 sizing · aggregate exposure · bucket reservation ·
decision limits envelope · Gateway last-moment validation 이 쓰는 FX 규칙을 바꾸지 않는다 (SHALL NOT).

Base reservation은 exposure를 작게 계산하지 않도록 ceil하고 admissible quantity는 floor해야 한다
(SHALL). FX 없음, stale, 역방향, market/quote/base/digest 불일치 또는 완화된 haircut은 해당
시장의 신규 exposure만 거부하고 (SHALL), protection, fill, reconciliation과 reduce-only exit를
차단해서는 안 된다 (MUST NOT).

#### Scenario: KR identity와 US official conversion의 동시 admission

- **WHEN** 같은 account-base Guardian에 KR identity-FX 요청과 US official quote-to-base 요청이 동시에 들어온다
- **THEN** 두 요청은 commit 순서와 무관하게 하나의 base exposure 잔여를 공유하며 합산 cap을 초과하지 않고 어느 시장도 peer 안정화를 기다리지 않는다

#### Scenario: US FX 만료

- **WHEN** US q_final precheck에 사용한 official FX가 issue 또는 Gateway 직전 만료된다
- **THEN** US exposure-raising authority는 broker request와 부분 reservation 없이 거부되고 KR eligible work와 양 시장 safety lifecycle은 계속된다

#### Scenario: quote cash와 base limit 분리

- **WHEN** US 주문 비용은 USD이고 Guardian exposure limit은 account base currency다
- **THEN** cash는 USD order cost와, exposure는 동일 frozen FX로 환산한 base amount와 비교되며 USD 숫자를 base limit 숫자와 직접 비교하지 않는다

#### Scenario: cross-currency concurrent cap race

- **WHEN** KR과 US 요청이 동시에 마지막 account-wide capacity를 예약하려 한다
- **THEN** aggregate와 다섯 bucket의 base reservation transaction은 합산 cap 안의 요청만 commit하고 loser는 bounded fresh recollection 또는 atomic refusal이며 중복 권한은 0건이다

#### Scenario: FX outage 중 exit

- **WHEN** entry용 official FX authority를 만들 수 없지만 기존 US 포지션의 reduce-only exit가 필요하다
- **THEN** 신규 US entry만 닫히고 exit, protection, reconciliation과 fill 처리는 계속된다

#### Scenario: KR 진입의 일일 손실에 든 US 손실

- **WHEN** KR 진입 precheck 의 일일 손실 측정에 같은 일 키의 US 손실(USD)이 있고 같은 paired FX collection 에 검증되는 US authority 가 있다
- **THEN** 그 손실은 US authority 로 base 환산(올림)되어 측정에 들어가고 KR 요청의 sizing · exposure · reservation 은 KR identity authority 를 그대로 쓴다

#### Scenario: 다른 시장 authority 부재

- **WHEN** KR 진입의 일일 손실 측정에 US 손실이 있는데 같은 paired FX collection 에 US authority 가 없다
- **THEN** 그 KR 진입은 일일 손실 단에서 입력 불가로 거부되고 FX 재조회는 일어나지 않으며 exit · protection · reconciliation 은 계속된다

#### Scenario: base 통화 손실

- **WHEN** account base 가 KRW 이고 측정할 손실이 모두 KR(KRW)이다
- **THEN** 환산과 authority 없이 측정된다

#### Scenario: KR 진입의 하루 매수 합계에 든 US 수동 매수

- **WHEN** KR 진입의 하루 매수 합계에 오늘 US 수동 매수(USD)가 있고 같은 paired FX collection 에 검증되는 US authority 가 있다
- **THEN** 그 금액은 US authority 로 base 환산(올림)되어 합계에 들어가고, authority 가 없으면 그 KR 진입은 거부되며 FX 재조회는 일어나지 않는다

### Requirement: Guardian은 q_candidate를 보수적인 q_final로 제한한다

기존 Guardian 판정 체인의 mutation-free precheck가 exposure-raising 의도를 허용한 뒤 multi-horizon calculator는 canonical `q_candidate`와 monetary bucket으로 `q_final`을 확정해야 한다(SHALL). GuardianDecision은 q_final 확정 뒤에만 발급되어야 하며(SHALL), decision과 intent quantity는 q_final과 정확히 같고 q_candidate 및 기존 Guardian 허용 수량을 초과해서는 안 된다(MUST NOT). q_candidate, q_final, worst executable price, fee/FX haircut digest, 각 monetary bucket snapshot/version, binding cap, owner와 refusal reason은 GuardianDecision provenance에 포함되어야 한다(SHALL).

#### Scenario: Bucket이 strategy 수량을 축소
- **WHEN** q_candidate가 10주이고 유효한 q_final이 4주다
- **THEN** GuardianDecision과 intent quantity는 정확히 4주이며 q_candidate 10주와 binding monetary bucket provenance를 보존한다

#### Scenario: Bucket 계산 실패
- **WHEN** required bucket snapshot 또는 valuation을 fail-closed로 계산할 수 없다
- **THEN** Guardian은 exposure-raising decision과 reservation을 발급하지 않고 안정 reason-code를 기록한다

#### Scenario: q_final 전 decision 기록 시도
- **WHEN** q_final과 monetary reservation preimage가 확정되기 전에 GuardianDecision을 기록하려 한다
- **THEN** 발급은 거부되고 제출 가능한 decision과 reservation은 0건이다

### Requirement: Guardian 원자 예약은 lane owner와 모든 bucket을 포함한다

q_final 확정 뒤 결정 영속과 예약의 단일 journal transaction은 q_final GuardianDecision, lane owner 및 horizon, market, strategy, sector, symbol monetary bucket reservation을 함께 commit해야 한다(SHALL). 어느 owner 또는 bucket 검사라도 실패하면 GuardianDecision, 기존 exposure reservation, monetary bucket reservation과 campaign owner가 모두 rollback되어야 한다(SHALL). Gateway는 제출 전에 decision quantity가 q_final과 일치하고 모든 HELD monetary reservation 및 owner가 여전히 유효한지 journal에서 재검증해야 한다(SHALL).

#### Scenario: Sector cap 경쟁
- **WHEN** 동시에 허용된 두 decision 중 하나가 sector 잔여 한도를 먼저 예약한다
- **THEN** 다른 transaction은 LIMIT_REACHED로 전체 rollback되고 제출 가능한 고아 decision이나 부분 reservation이 없다

#### Scenario: 제출 전 owner 상실
- **WHEN** decision 발급 뒤 Gateway 제출 전에 owner 또는 bucket reservation이 유효하지 않게 된다
- **THEN** Gateway는 broker request 전에 제출을 거부한다

### Requirement: 다중 horizon 손실 lock은 entry-only다

short/medium horizon 및 market별 손실 lock은 해당 범위의 신규 EXPOSURE_RAISING decision과 추가 leg만 차단해야 한다(SHALL). lock은 RISK_REDUCING decision 발급, stop, emergency exit, reconciliation, fill detection 또는 기존 reservation 정리에 적용되어서는 안 된다(MUST NOT). 보수 방향 lock 활성화는 즉시 영속할 수 있지만 완화는 사람 승인과 audit를 요구해야 한다(SHALL).

#### Scenario: Medium lock과 short entry
- **WHEN** KR medium-horizon loss lock만 활성이고 독립 한도가 정상인 KR short-horizon 진입이 평가된다
- **THEN** medium lock은 short 요청에 전파되지 않으며 short 요청은 나머지 Guardian 체인을 계속 평가한다

#### Scenario: Market lock 중 emergency exit
- **WHEN** US entry loss lock이 활성인 상태에서 US emergency exit가 발급된다
- **THEN** RISK_REDUCING decision은 lock 평가 없이 진행되고 broker exit 경로가 지연되지 않는다

#### Scenario: 잠금 해제는 운영자 승인과 audit 뒤에만
- **WHEN** 운영자가 승인 참조와 함께 자신이 본 열린 잠금의 해제를 요청한다
- **THEN** audit 줄이 commit 앞에 기록되고 해제는 append-only 기록으로 남으며 자동 경로는 해제를 요청할 수 없다

#### Scenario: 해제는 도는 엔진이 기록한다
- **WHEN** 운영자가 엔진이 돌지 않을 때 해제 명령을 실행한다
- **THEN** 명령은 원장을 직접 열지 않고 거절하며 아무것도 해제되지 않는다. 엔진이 돌 때는 엔진이 자기 원장과 audit 로그로 해제하고, 커밋 뒤 통지 기록이 실패하면 해제는 유지된 채 「완화됨·통지 실패」로 보고된다

#### Scenario: 해제 앞의 새 조이기가 이긴다
- **WHEN** 운영자가 잠금을 본 뒤 같은 범위에 새 활성화(REAFFIRM)가 기록된다
- **THEN** 운영자가 본 상태에 결속된 해제는 stale 로 거절되고 잠금은 유지된다

### Requirement: fill 사실은 risk overage 또는 valuation unknown보다 우선 보존된다

Guardian과 bucket projection은 이미 발생한 authoritative fill과 Position apply를 cap overage, missing actual price/fee/FX 또는 stale risk snapshot을 이유로 거부해서는 안 된다(MUST NOT). Fill transaction은 모든 적용 bucket의 proportional HELD transfer, actual monetary exposure 또는 explicit unknown, `max(transfer, actual)` filled amount 및 overage를 Position과 원자적으로 기록해야 한다(SHALL). `RISK_OVERAGE`와 `UNKNOWN_ACTUAL_RISK`는 신규 exposure만 차단하고 stop, emergency exit, reconciliation, fill detection과 Position apply를 차단해서는 안 된다(MUST NOT).

#### Scenario: unknown actual risk인 authoritative fill
- **WHEN** authoritative fill delta가 있지만 actual fee 또는 FX를 확정할 수 없다
- **THEN** Guardian은 fill/Position을 적용하고 UNKNOWN_ACTUAL_RISK로 신규 exposure만 차단하며 missing 값을 0으로 대체하지 않는다

#### Scenario: 모든 bucket의 overage 기록
- **WHEN** 하나의 fill 뒤 여러 적용 bucket usage가 동시에 cap을 초과한다
- **THEN** fill/Position은 한 번 보존되고 horizon, market, strategy, sector와 symbol 각각의 overage와 RISK_OVERAGE latch가 같은 transaction에 기록된다

#### Scenario: RISK_OVERAGE latch 해제는 본 상태에 결속된다
- **WHEN** 운영자가 읽은 owner 상태 digest 로 승인된 latch 해제를 요청하는데 그 사이 체결이나 latch 가 기록됐다
- **THEN** 해제는 stale 로 거절되고, 결속이 맞으면 RISK_OVERAGE 만 해제되며 UNKNOWN_ACTUAL_RISK 와 overage 수치는 남고 다음 초과 체결은 다시 latch 한다

### Requirement: 하루 매수 총액 한도

Guardian은 계좌 하나의 하루 매수 총액에 상한을 두어야 한다(SHALL). 상한은 `engine.automation_gate.max_daily_buy_notional`(account base 통화 =
`limit_currency`)이며, 키가 없거나 0이면 기본값 10,000,000 KRW를 적용한다(SHALL — 기존 관례: 0은 미설정). 음수·NaN·Inf는 기동 거부다(SHALL).
`limit_currency`가 KRW가 아닌데 값이 없으면 게이트 ON 기동을 거부한다(SHALL — 승인된 다른 통화 기본값이 없고 코드 환율은 금지다).

하루의 경계는 두 시장에 공통인 하나여야 하며(SHALL), **KST 08:00에 넘어간다**: 일 라벨은 `clock.AccountTradingDay(t)` =
`clock.MarketKR.TradingDay(t − 8시간)` 한 곳에서만 계산한다(SHALL — 계좌 단위 일일 판정이 모두 이 함수를 쓴다). 라벨 D 의 하루에는 서울 날짜 D 의
KR 정규장과 뉴욕 날짜 D 의 US 정규장이 함께 들어가며 어느 정규장도 둘로 나뉘지 않는다. 시장별 하루 또는 시장별 별도 한도를 두어서는 안 된다(SHALL NOT).

판정은 체인 단계가 아니라 **결정 영속과 예약 삽입의 원자 journal 트랜잭션 안**에서 해야 한다(SHALL). 오늘의 합계는 같은 트랜잭션에서 읽은
① 오늘(발급일 기준 — 체결일이 아님) 발급된 EXPOSURE_RAISING 결정의 OPEN_EXPOSURE 예약 중 **RELEASED** 이고 체결이 없었음이 증명되지 않은 것 — 제외는 셋뿐이다:
attempt 없이 미소비 만료(EXPIRED_UNCONSUMED)로 해제됨, attempt 가 NOT_DISPATCHED 또는 FAILED_CONFIRMED, 또는 체결 경로 해제(BROKER_TERMINAL)이고 attempt 가 그 결정의
CONFIRMED PLACE 이며 그 주문의 체결 스냅숏이 attempt 의 intent 범위(계좌·시장·거래일·종목·매수)와 attempt 확정 뒤 커밋으로 정확히 한 행 · 종결(fail-closed 아님) ·
누적 체결 0 이고 소유 intent 가 하나이며 그 주문에 체결 이벤트·대체 계보·AMEND 시도가 없음, ② 발급일과 무관하게 아직 HELD인 OPEN_EXPOSURE 예약의 합이며, 새 진입의 예약 금액을 더한 값이 한도에 **도달하면** 발급을 거부하고
LIMIT_REACHED로 기록한다(SHALL — 총계 경계 ≥와 같다). 결정의 발급일과 예약 커밋 순간의 하루가 다르면 그 예약은 거부된다(SHALL — 매수는 발급일에 귀속되므로). 금액은 예약 금액 그대로(`risk.EntryExposureValue` — 비용 포함, account base, US는 요청 단위
frozen FX로 환산·ceil)를 쓰며 새 환율 경로를 만들어서는 안 된다(SHALL NOT). 합계를 계산할 수 없으면 그 매수의 결정과 예약은 함께 롤백된다(SHALL —
fail-closed). EXPOSURE_RAISING 결정의 예약 트랜잭션이 이 한도를 함께 받지 않으면 그 요청은 거부된다(SHALL — 한도를 빠뜨린 발급 문이 조용히 통과하지 못한다).

이 한도는 EXPOSURE_RAISING 진입 발급에만 적용된다(SHALL). RISK_REDUCING 발급, 손절, 익절, 비상 청산, flatten, 보호 주문, 대사, 체결 감지는 이 판정을
지나서는 안 되며 지연되어서도 안 된다(SHALL NOT — §0.3). Guardian 밖의 수동 주문(토스 앱 등)은 이 한도로 막지 않는다(SHALL NOT — OFF = upstream). 그러나 수동 매수는 오늘 합계에 **들어간다**(SHALL —
사용자 결정 2026-10-14 D9=b): 엔진 보조 실행자가 기존 공식 주문 조회(GET /api/v1/orders)로 라벨 D 의 매수 주문을 읽어 시각이 찍힌 스냅숏을 만들고,
이 계좌 attempt 의 `broker_order_id` 와 같은 주문(엔진 자신의 주문 — 예약 원장이 이미 셈)은 뺀다(SHALL). 수동 매수 금액은 체결액과, 세부 상태(`orders[].status`)가 종결이
아닌 주문의 미체결 잔량 × 지정가(금액 기반 시장가는 `orderAmount`)의 합이며, 지정가도 주문 금액도 없는 미체결 주문처럼 금액을 정할 수 없는 행이 있으면 그 스냅숏은 산정 불가다(SHALL). 브로커 조회는 precheck 밖에서만 하며(SHALL — 첫 다리
precheck 의 「journal 변경·브로커 호출 없음」 계약), 스냅숏이 없거나 · 신선도 상한(2분)을 넘었거나 · 산정 불가이거나 · 다른 하루의 것이면 **매수만** 거부한다(SHALL). 실패한 읽기는 산정 불가 스냅숏으로 게시되어 이전 값이 계속 쓰이지 않는다(SHALL).
US 수동 매수의 base 환산은 「KR과 US는 하나의 account-base Guardian 권위를 공유한다」의 paired FX 규칙을 따른다(SHALL).

한도 변경은 기존 한도 설정 seam(콘솔 한도 편집기 → 키 단위 쓰기, `enabled` 비기록)으로 하며 필드별 이전·새 값이 audit 로그에 남아야 한다(SHALL).
설정 파일 수동 편집은 기동 audit 가 해석 값의 변화를 남긴다(SHALL). 콘솔 칸은 현재 한도 통화의 자유 숫자 입력이고 USD 프리셋 값을 만들지 않으며(SHALL NOT),
KRW 에서 미설정이면 적용될 기본값 10,000,000 을, USD 에서 미설정이면 「엔진이 기동을 거부함」을 평이하게 보여 준다(SHALL). 저장이 한도 통화를 바꾸면
`max_daily_buy_notional` 은 0(미설정)으로 지워진다(SHALL — 옛 통화의 숫자가 새 통화로 재해석되지 않게; 미리 채워진 옛 숫자를 그대로 보낸 저장도 지움이며, 운영자가 새 통화로 다른 숫자를 넣은 저장만 그 값을 쓴다). 콘솔 편집에 타이핑 확인이나 추가 승인 단계를
두지 않는다(SHALL NOT). 가동 중인 엔진은 기동 시점 값으로 동작하고 재시작 때 새 값을 쓴다.

#### Scenario: 동시 매수가 함께 넘지 못한다

- **WHEN** 오늘 합계가 9,500,000 KRW이고 각 400,000 KRW인 두 진입이 동시에 발급을 시도하면
- **THEN** 먼저 커밋한 하나만 발급되고 다른 하나는 LIMIT_REACHED로 결정·예약이 함께 롤백된다

#### Scenario: 체결된 매수도 하루가 끝날 때까지 센다

- **WHEN** 오늘 발급된 진입이 체결되어 OPEN_EXPOSURE 보유가 해제된 뒤 새 진입이 평가되면
- **THEN** 체결된 진입의 예약 금액이 오늘 합계에 그대로 남아 새 진입과 함께 한도에 대조된다

#### Scenario: 체결 없음이 증명된 매수는 빠진다

- **WHEN** 오늘 발급된 진입이 체결 수량 0으로 종결되었거나 미전송으로 끝났으면
- **THEN** 그 예약 금액은 오늘 합계에서 빠진다

#### Scenario: 하루 경계

- **WHEN** KST 07:59에 합계가 한도에 도달해 매수가 거부되고 KST 08:00 이후 새 진입이 평가되면
- **THEN** 전날 하루에 발급된 종결 진입은 합계에서 빠지고, 아직 HELD인 미체결 매수만 남아 대조된다

#### Scenario: 합계를 계산할 수 없음

- **WHEN** 오늘 합계에 들어갈 예약 행의 금액이나 통화를 해석할 수 없으면
- **THEN** 그 매수는 결정과 예약 없이 거부되고, 같은 시각의 매도·청산 발급은 영향을 받지 않는다

#### Scenario: 매도는 한도와 무관하다

- **WHEN** 하루 매수 총액이 한도에 도달한 상태에서 손절 또는 reduce-only 매도가 발급되면
- **THEN** 매도는 이 한도를 평가하지 않고 지연 없이 발급된다

#### Scenario: US 매수의 환산

- **WHEN** account base가 KRW인 계좌에 US 진입이 평가되면
- **THEN** 그 진입이 OPEN_EXPOSURE로 예약하는 frozen FX 환산 금액이 하루 합계에 더해지고 다른 환율은 쓰이지 않는다

#### Scenario: 기본값과 한도 변경 감사

- **WHEN** 설정에 키가 없는 KRW 게이트로 기동했다가 운영자가 콘솔에서 한도를 5,000,000으로 바꾸면
- **THEN** 기동 때는 10,000,000 KRW가 적용되고, 변경은 이전·새 값이 audit 로그에 남으며 재시작 뒤 5,000,000이 적용된다

#### Scenario: 엔진 밖 수동 매수도 합계에 든다

- **WHEN** 오늘 토스 앱으로 4,000,000 KRW 를 산 계좌에서 엔진 합계가 5,000,000 KRW 이고 상한이 10,000,000 KRW 일 때 1,500,000 KRW 진입이 평가되면
- **THEN** 수동 매수는 막히지 않았고, 진입은 4,000,000 + 5,000,000 + 1,500,000 ≥ 10,000,000 으로 LIMIT_REACHED 거부된다

#### Scenario: 수동 매수 스냅숏이 낡음

- **WHEN** 수동 매수 스냅숏이 신선도 상한보다 오래되었거나 없으면
- **THEN** 진입만 거부되고 매도·손절·청산은 영향을 받지 않는다

#### Scenario: 콘솔 통화 전환

- **WHEN** KRW 로 5,000,000 을 넣어 둔 계좌에서 운영자가 콘솔로 한도 통화를 USD 로 저장하면
- **THEN** `max_daily_buy_notional` 은 0 으로 지워지고 콘솔은 USD 미설정이면 엔진이 기동을 거부한다고 보여 준다

#### Scenario: 상한 없는 예약

- **WHEN** EXPOSURE_RAISING 결정의 예약 요청에 하루 매수 상한이 없으면
- **THEN** 그 예약과 결정은 거부되어 남지 않는다

### Requirement: 일일 손실 한도의 입력은 원장에서 측정된다

생산 Guardian 은 자동 진입 의도를 판정하기 전에 엔진 원장에서 그날의 실현 손실을 직접 측정해야 한다 (SHALL). 그날은 하루 매수 총액 한도와 같은 일 키 D 이고, 귀속은 `clock.AccountTradingDay(closed_at) == D`(KST 08:00 에 넘어가는 하루, `closed_at` 은 원장 커밋 시각)로 한다 (SHALL). 시장별 현지일로 귀속해서는 안 된다 (SHALL NOT — 늦게 기록된 손실이 끝난 날로 떨어져 세어지지 않는다). 일 키 함수는 하나여야 한다 (SHALL).
측정 대상은 KR · US 의 관리 포지션(진입 결정 또는 편입이 있는 것)이며 그 밖의 시장은 측정 불가다 (SHALL). 각 포지션의 값은 동결된 비용 차감 후 실현 손익이고, 포지션 사이에서 이익이 손실을 상쇄해서는 안 된다 (SHALL NOT — 음수 행만 합산한다). 합산은 `riskcalc.DailyLoss` 의 계약으로 하며 새 공식을 만들어서는 안 된다 (SHALL NOT).
관리 대상이 아닌 포지션, 아직 열린 포지션의 부분 청산, 미실현 손익은 측정에 들어가지 않는다 (SHALL — 명시 한계). 조정으로 수량 0 이 되어 닫힌 관리 포지션은 그 인스턴스 수명 안에 엔진 매도가 브로커에 나갔을 수 있는 기록 — 발송된 엔진 SELL 주문 attempt, 또는 브로커에 놓였을 수 있는 보호 주문(생성 · 교체) — 이 없을 때만 측정에서 빠지며 (SHALL — 사람의 앱 매도), 있으면 측정 불가다 (SHALL). `closed_at` 이 없거나 해석할 수 없는 CLOSED 관리 포지션이 하나라도 있으면 측정 불가다 (SHALL).
체인이 비교하는 값은 호출자 값과 측정값이 **둘 다 유효할 때** 그 중 큰 쪽이어야 한다 (SHALL). 호출자 값이 무효(해석 불가 · 통화 불일치 · 음수)면 측정값으로 대체하지 않고 거절해야 하며 (SHALL), 측정이 실패하면 호출자 값으로 대체해서는 안 된다 (SHALL NOT).
측정을 할 수 없으면 — 원장 읽기 실패, 그날 체결로 닫힌 관리 포지션의 성과 행 부재, 엔진 SELL 이 섞인 조정 종결, 다른 시장 손실의 환산 authority 부재(환산 규칙은 risk-management 「KR과 US는 하나의 account-base Guardian 권위를 공유한다」의 일일 손실 · 매수 금액 환산 조항 — a136 델타가 MODIFIED 로 둠), 원장 값 해석 불가, 측정 결과의 만료 · 일 키 불일치 — 그 진입은 일일 손실 단에서 입력 불가로 거절되어야 하며 (SHALL), 앞 단의 거절 사유를 가려서는 안 된다 (SHALL NOT).
측정은 진입에만 적용된다: 위험 축소 결정 · 손절 · 비상 청산 · 대사 · 체결 감지는 측정을 호출하거나 기다려서는 안 된다 (MUST NOT). 측정은 원장 행을 연 채 네트워크를 타서는 안 되고 (MUST NOT), mutation-free precheck 의 브로커 호출 금지를 깨서는 안 된다 (MUST NOT).
계좌 자본이 0 이하이면 체인이 일일 손실 한도 도달로 거절하며, 이 경로도 같은 강화를 받는다 (SHALL — 보수 방향).
측정 불가로 일일 손실 단에서 거절된 전략 진입은 레인 결함이나 레인 잠금이 되어서는 안 되며 (SHALL NOT), 잴 수 있을 때까지 매 주기 거절되어야 한다 (SHALL). 측정과 무관한 입력 불가의 분류는 바뀌지 않는다 (SHALL NOT).
측정이 한도 도달을 판정하면 생산 진입 경로는 운영 모드를 ENTRY_BLOCKED(trigger = 일일 손실 한도)로 강화 · 영속해야 한다 (SHALL). 전략 경로에서 ① 그 거절, ② trigger 가 일일 손실 한도인 운영 모드 행이 만든 모드 투영 거절, ③ 그 모드 변경이 원인인 제출 직전 펜스 거절은 주기 오류 · 레인 결함 · 레인 잠금이 되어서는 안 되며 (SHALL NOT), 계좌 단위 진입 차단 결과로 그 주기를 끝내야 하고 (SHALL), 거절 원인과 trigger 는 타입으로 보존되어야 한다 (SHALL). 다른 trigger 의 모드 차단 · 기동 복원 실패 차단 · 그 밖의 진입 관문과 펜스 거절의 동작은 바뀌어서는 안 된다 (SHALL NOT). 같은 주기에 앞서 건너뛴 범위 거절이 있으면 그 보고는 지금처럼 주기의 오류로 남는다 (SHALL — 조용한 건너뛰기 금지).

#### Scenario: 서명 매니페스트가 0 을 적은 손실일
- **WHEN** 계좌 매니페스트의 일일 손실이 0 이고 원장에 그날 닫힌 손실 합계가 한도 이상이다
- **THEN** 진입은 `DAILY_LOSS_LIMIT_REACHED` 로 거절되고 운영 모드는 ENTRY_BLOCKED 로 강화된다

#### Scenario: 포지션 사이의 이익은 상쇄하지 않는다
- **WHEN** 그날 닫힌 두 포지션이 −60,000 과 +80,000 이고 한도가 50,000 이다
- **THEN** 측정값은 60,000 이고 진입은 거절된다

#### Scenario: 늦게 기록된 손실
- **WHEN** 브로커에서 전날 체결된 손절이 KST 08:00 이후에야 원장에 반영되어 `closed_at` 이 오늘 일 키에 든다
- **THEN** 그 손실은 오늘 측정에 들어간다

#### Scenario: 호출자 값이 더 크다
- **WHEN** 호출자 값과 측정값이 모두 유효하고 호출자 값이 더 크다
- **THEN** 체인은 호출자 값으로 판정한다

#### Scenario: 무효한 호출자 값
- **WHEN** 호출자 값이 음수이고 측정은 성공했다
- **THEN** 진입은 일일 손실 단에서 `INPUT_UNAVAILABLE` 로 거절되고 측정값으로 대체되지 않는다

#### Scenario: 측정 실패는 호출자 값으로 떨어지지 않는다
- **WHEN** 호출자 값은 0 으로 유효하고 측정이 실패한다
- **THEN** 진입은 일일 손실 단에서 `INPUT_UNAVAILABLE` 로 거절된다

#### Scenario: 성과 행이 없는 그날의 청산
- **WHEN** 그날 체결로 닫힌 관리 포지션 하나의 성과 동결이 거절되어 성과 행이 없다
- **THEN** 그 일 키의 진입은 일일 손실 단에서 `INPUT_UNAVAILABLE` 로 거절되고, 매도 · 손절 경로와 다른 포지션의 청산은 영향받지 않는다

#### Scenario: 사람이 앱에서 판 관리 포지션
- **WHEN** 관리 포지션이 조정으로 수량 0 이 되어 닫혔고 그 수명에 발송된 엔진 SELL attempt 가 없다
- **THEN** 그 포지션은 측정에 들어가지 않고 진입을 막지도 않는다

#### Scenario: 엔진 매도가 섞인 조정 종결
- **WHEN** 관리 포지션이 조정으로 닫혔는데 그 수명에 발송된 엔진 SELL attempt 가 있다
- **THEN** 측정 불가로 그 일 키의 진입이 거절된다

#### Scenario: 측정 실패 중 손절
- **WHEN** 원장 측정이 실패하는 상태에서 손절 · 비상 청산 위험 축소 결정이 요청된다
- **THEN** 측정은 호출되지 않고 위험 축소 결정은 지연 없이 발급된다

#### Scenario: kill switch 가 켜진 상태의 측정 실패
- **WHEN** kill switch 가 켜져 있고 원장 측정도 실패한다
- **THEN** 거절 사유는 kill switch 단의 것이다

#### Scenario: 서명 활성화된 레인의 한도 도달
- **WHEN** 같은 주기에 앞서 건너뛴 범위 거절이 없고, 서명 활성화된 전략 레인의 진입이 일일 손실 한도로 거절되고 이어 다른 레인의 진입이 그 ENTRY_BLOCKED 로 거절된다
- **THEN** 두 레인 어느 것도 잠기지 않고 그 주기는 오류 없이 끝나며 운영 모드는 ENTRY_BLOCKED 다

#### Scenario: 앞서 건너뛴 범위 거절과 섞인 한도 도달
- **WHEN** 같은 주기에 한 범위가 버킷 고갈로 건너뛰어진 뒤 다른 범위가 일일 손실 한도로 거절된다
- **THEN** 운영 모드는 ENTRY_BLOCKED 로 강화되고 그 주기의 남은 범위 전달은 멈추며, 건너뛴 범위 거절은 지금처럼 주기의 오류로 보고된다

#### Scenario: 다른 원인의 모드 차단은 그대로
- **WHEN** 운영 모드가 일일 손실이 아닌 trigger 로 ENTRY_BLOCKED 이거나 기동 복원 실패로 진입이 막혀 있다
- **THEN** 전략 경로의 거절 동작(서명 활성화된 레인의 잠금 포함)은 이 change 이전과 같다

#### Scenario: 강화와 경합한 제출 직전 펜스
- **WHEN** 레인 B 의 진입이 강화 전에 승인되었고 제출 직전 재확인에서 일일 손실 한도 강화로 인한 모드 변경을 만나 펜스 거절된다
- **THEN** 그 거절은 계좌 단위 진입 차단 결과이고 레인 B 는 잠기지 않으며 브로커 요청은 없다

#### Scenario: 보호 주문이 있던 조정 종결
- **WHEN** 관리 포지션이 조정으로 닫혔는데 그 수명에 브로커에 놓였을 수 있는 보호 주문(생성 · 교체)이 있었다
- **THEN** 측정 불가로 그 일 키의 진입이 거절된다

#### Scenario: 측정 불가인 날의 서명 활성화 레인
- **WHEN** 그날 체결로 닫힌 관리 포지션의 성과 행이 없어 서명 활성화된 레인의 진입이 일일 손실 단에서 입력 불가로 거절된다
- **THEN** 레인은 잠기지 않고 그 주기는 오류 없이 끝나며, 다음 주기의 진입도 성과 행이 채워지거나 일 키가 바뀔 때까지 다시 거절된다

#### Scenario: 자본 0 인 계좌
- **WHEN** 계좌 자본이 0 인 상태에서 전략 진입이 평가된다
- **THEN** 진입은 일일 손실 한도 도달로 거절되고 운영 모드는 ENTRY_BLOCKED 로 강화된다

#### Scenario: 일 경계
- **WHEN** KST 08:00 을 지나 일 키가 바뀐다
- **THEN** 이전 일 키의 손실과 성과 행 부재는 새 일 키의 측정에 들어가지 않는다. 이미 강화된 ENTRY_BLOCKED 는 사람이 풀 때까지 유지된다

### Requirement: 최대 보유 포지션 수 한도

Guardian은 계좌 하나가 동시에 드는 포지션의 수에 상한을 두어야 한다(SHALL). 상한은 `engine.automation_gate.max_open_positions`이며, 키가 없거나 0이면
기본값 6을 적용한다(SHALL — 기존 관례: 0은 미설정, 개수는 통화와 무관). 음수·정수가 아님·NaN·Inf는 게이트 ON 기동 거부다(SHALL).

세는 단위는 서로 다른 (시장, 종목) 하나다(SHALL — 같은 종목의 인스턴스·부분 체결 중인 진입과 그 포지션은 하나로 센다). 판정은 체인 단계가 아니라 **결정 영속과
예약 삽입의 원자 journal 트랜잭션 안**에서 해야 하며(SHALL), 같은 트랜잭션에서 읽은 ① 계좌의 살아 있는 포지션(투영에서 CLOSED가 아닌 행 — 엔진 진입·편입·
대사가 접어 넣은 외부 보유를 모두 포함), ② 발급일과 무관하게 아직 HELD인 예약(종류 무관 — Gateway가 제출을 인가하는 술어와 같다)을 가진 EXPOSURE_RAISING 결정의 종목,
③ 이번 결정의 종목, ④ 종목 범위의 활성 RECONCILE 상태 중 ①~③에 없는 것(체결 투영이 거절되어 포지션 행 없이 보유가 남은 종목 — 범위 시장이 있으면 (시장, 종목)으로, 시장이 없는
범위는 종목만으로 ①~③과 맞추고 맞는 것이 없으면 한 칸으로 센다)의
합집합 크기가 상한을 **넘으면** 발급을 거부하고 LIMIT_REACHED로 기록한다(SHALL — 상한은 허용되는 최대 개수다: 상한 6이면 6개는 허용, 7번째 종목은 거부).
이미 집합에 있는 종목에 더 사는 진입은 개수를 늘리지 않으므로 이 한도로 거부되지 않는다(SHALL). 종목은 트랜잭션 안에서 결정의 저장된 preimage에서 읽어야
하며 호출자 값을 써서는 안 된다(SHALL NOT). 개수를 계산할 수 없으면(원장 읽기 실패, preimage 해석 불가) 그 진입의 결정과 예약은 함께 롤백된다(SHALL —
fail-closed, 0으로 대체 금지). EXPOSURE_RAISING 결정의 예약 트랜잭션이 이 상한을 함께 받지 않으면 그 요청은 거부된다(SHALL — 한도를 빠뜨린 발급 문이
조용히 통과하지 못한다).

이 한도는 EXPOSURE_RAISING 진입 발급에만 적용된다(SHALL). RISK_REDUCING 발급, 손절, 익절, 비상 청산, flatten, 보호 주문, 대사, 체결 감지는 이 판정을
지나서는 안 되며 지연되어서도 안 된다(SHALL NOT — §0.3). Guardian 밖의 수동 주문은 이 한도로 막지 않는다(SHALL NOT — OFF = upstream). 명시 한계: 대사가 접어 넣기 전의 외부 매수(대사 주기 60초 이상,
안정 스냅숏이 잡힌 사이클까지), 미체결 수동 매수 주문, 운영자가 HELD 예약을 해제했지만 주문이 살아 있거나 체결된 경우(체결 감지 전), 엔진 진입 주문을 엔진 밖에서
정정한 경우(대사 전)는 세지 않는다. 반대로 엔진 밖에서 판 포지션(대사 수렴 전), 운영자 해제를 기다리는 HELD 예약, 소수 잔량 포지션, RECONCILE 종목은 한 칸씩 센다.
KR과 US는 한 계좌에서 합산된다.

한도 변경은 기존 한도 설정 seam(콘솔 한도 편집기 → 키 단위 쓰기, `enabled` 비기록)으로 하며 이전·새 값이 audit 로그에 남아야 한다(SHALL — 콘솔 저장의 audit 줄은
저장을 되돌리지 않는 best-effort 이고, 기동 audit 가 해석 값을 매 기동 다시 남기는 것이 둘째 기록이다; 0 은 「미설정 — 기본 6」으로 적는다). 설정 파일
수동 편집은 기동 audit가 해석 값의 변화를 남긴다(SHALL). 콘솔 칸은 정수 입력이고, 미설정이면 적용될 기본값 6을 보여 준다(SHALL). 한도 통화를 바꾸는
저장은 이 값을 지우지 않는다(SHALL — 개수는 통화로 재해석되지 않는다). 콘솔 편집에 타이핑 확인이나 추가 승인 단계를 두지 않는다(SHALL NOT). 가동 중인
엔진은 기동 시점 값으로 동작하고 재시작 때 새 값을 쓴다.

#### Scenario: 일곱 번째 종목은 거부된다

- **WHEN** 계좌가 서로 다른 6 종목의 살아 있는 포지션을 들고 있고 상한이 6인 상태에서 새 종목 진입이 평가되면
- **THEN** 진입은 LIMIT_REACHED로 결정·예약이 함께 롤백된다

#### Scenario: 든 종목에 더 사는 진입

- **WHEN** 계좌가 서로 다른 6 종목을 들고 있고 그중 한 종목에 더 사는 진입이 평가되면
- **THEN** 개수가 늘지 않으므로 이 한도로 거부되지 않는다

#### Scenario: 동시 진입이 함께 넘지 못한다

- **WHEN** 5 종목을 든 계좌에서 서로 다른 새 종목 두 진입이 동시에 발급을 시도하면
- **THEN** 먼저 커밋한 하나만 발급되고 다른 하나는 첫 진입의 HELD 예약을 보고 LIMIT_REACHED로 롤백된다

#### Scenario: 편입·외부 보유도 센다

- **WHEN** 계좌가 엔진 진입 4 종목, 편입 1 종목, 대사가 접어 넣은 외부 보유 1 종목을 들고 있고 새 종목 진입이 평가되면
- **THEN** 개수는 6이므로 새 종목 진입은 거부된다

#### Scenario: 투영이 거절된 체결의 종목도 센다

- **WHEN** 진입 주문의 종결 체결이 예약을 해제했지만 포지션 투영이 거절되어 그 종목이 RECONCILE 상태이고 포지션 행이 없을 때, 계좌의 다른 5 종목과 함께 새 종목 진입이 평가되면
- **THEN** RECONCILE 종목이 한 칸으로 세어져 개수는 6이고 새 종목 진입은 거부된다

#### Scenario: 셀 수 없음

- **WHEN** HELD 예약을 가진 결정의 preimage를 해석할 수 없으면
- **THEN** 진입은 결정과 예약 없이 거부되고, 같은 시각의 매도·청산 발급은 영향을 받지 않는다

#### Scenario: 매도는 한도와 무관하다

- **WHEN** 개수가 상한을 넘은 상태(예: 외부 보유가 늘어남)에서 손절 또는 reduce-only 매도가 발급되면
- **THEN** 매도는 이 한도를 평가하지 않고 지연 없이 발급된다

#### Scenario: 기본값과 변경 감사

- **WHEN** 설정에 키가 없는 게이트로 기동했다가 운영자가 콘솔에서 상한을 4로 바꾸면
- **THEN** 기동 때는 6이 적용되고, 변경은 이전·새 값이 audit 로그에 남으며 재시작 뒤 4가 적용된다

#### Scenario: 상한 없는 예약

- **WHEN** EXPOSURE_RAISING 결정의 예약 요청에 최대 보유 포지션 수가 없으면
- **THEN** 그 예약과 결정은 거부되어 남지 않는다

### Requirement: Guardian 상한 0 인 전략 진입은 그 진입만 건너뛴다
전략 첫 다리 진입의 Guardian 상한 0 (위험 예산 또는 주문 금액 상한으로 1주도 안 되는 진입 — `q_existing_guardian` 은 위험 예산 · 주문 수량 · 주문 금액 상한의 최소, 사람 결정 2026-10-18)이어서 q_final precheck 가 `EXISTING_GUARDIAN_CAP` 으로 거절하고 그 원인이 사이징의 「한 단위 미만」 판정일 때, 첫 다리 승인은 그 거절을 레인 결함이 아닌 **그 진입 하나의 건너뜀** 결과 `GUARDIAN_CAP_ZERO` 로 타입과 코드로 분류해야 한다 (SHALL). 이 결정의 출처는 사용자 결정(2026-10-15, change a146)이다. 분류는 거절 타입 · 코드가 맞고 그 sentinel 이 그 거절 자신의 원인 사슬에 있을 때만이며 (SHALL), 오류 문구로 가려서는 안 된다 (SHALL NOT). 같은 코드라도 원인이 다른 거절(상한 정수 해석 실패, 원인 없는 0 상한, FX · 정책 오류)은 오늘처럼 결함(`AUTHORITY_MISMATCH`)으로 남아야 한다 (SHALL). 전략 전달 루프는 건너뜀 결과를 만나면 그 범위만 건너뛰고 같은 주기의 다음 소유자 범위를 계속 평가해야 하며 (SHALL), 건너뜀을 주기 오류에 넣어서는 안 된다 (SHALL NOT). 건너뜀만 있었던 주기는 오류 없이 끝나야 하고, 그 주기는 감독자의 effective worker 를 잠그거나(latch) 권한 갱신 전용 worker 의 삼킨 오류 계수를 올려서는 안 된다 (SHALL NOT) — 생산 감독자는 서명 활성화된 시장도 권한 갱신 전용 worker 로 돌리므로 effective 쪽은 방어 불변식이다. 같은 주기의 범위 거절 보고, 멈추는 결함, 일일 손실 결과의 처리는 이 요구 이전과 같아야 한다 (SHALL) — 단, 첫 다리 결속 결함이 함께 있는 요청의 보고는 「전략 첫 다리 결속 판정은 Guardian 사이징보다 먼저 한다」가 정한다. 건너뜀은 조용해서는 안 된다: 감독자는 시장별로 건너뜀 수와 첫 원인(계좌 값 · 금액 없음)을 진단용 스냅숏에 남겨야 하고 (SHALL), 운영 로그에 경고 줄 `engine.strategy_entry_skipped`(진입가 · 손절가 포함)를 한 프로세스 안에서 계좌 일 키 · 시장 · 종목마다 한 번 내야 하며 (SHALL), 일 키를 셀 수 없을 때도 그 줄을 생략해서는 안 된다 (SHALL NOT). 건너뜀은 원장 · 운영 모드 · 진입 게이트를 바꾸지 않으며 (SHALL NOT), 같은 후보는 다음 주기에 다시 판정된다 (SHALL). 건너뛴 진입은 발급 · dispatch lease · 브로커 요청을 만들지 않는다 (SHALL NOT). 이 분류는 첫 다리(매수) 진입에만 적용된다: 매도 · 손절 · 익절 · 비상 청산 · 대사 · 체결 감지 경로는 이 분류를 거치거나 기다려서는 안 된다 (MUST NOT). 사이징 규칙(위험 예산 1/3 · min 상한)은 이 요구가 바꾸지 않는다 (SHALL NOT). 첫 다리 결속 판정(정책 버전 · 소유자 prospective 세대 · 가격 단위 · 계보 결속 · 포지션 세대 · attempt/활성화 · 주간 예약 결속)의 결함은 상한 0 보다 먼저 보고되므로 상한 0 이 그 결함을 가리지 않는다 (change a157). 명시 한계: 상한 0 거절은 q_final 위에서 도는 Guardian 판정(계보 투영 · 버킷 · 체인 · 노출)보다 앞서므로, 그 판정이 잡을 결함이 상한 0 과 동시에 있으면 그 주기는 건너뜀으로 끝나고 결함은 상한이 한 단위 이상이 되는 주기에 드러난다 — 어느 경우에도 브로커 요청은 없다. 감독자를 만드는 두 `Context` 생산 조립(권한 갱신 감독자 `NewRefreshingPairedStrategyEntrySupervisor` 와 조립 감독자 `NewPairedStrategyEntryProductionAssembly`)은 같은 일일 손실 알림 · 건너뜀 알림 함수를 받아야 하고 (SHALL), 진입 게이트가 있으면 같은 진입 게이트를 받아야 한다 (SHALL). 진입 게이트가 없을 때 nil 값을 게이트 자리에 넣어서는 안 된다 (SHALL NOT).

#### Scenario: effective worker 의 상한 0 진입
- **WHEN** 감독자의 effective worker 가 도는 시장의 주기에서 한 범위의 전략 첫 다리가 위험 예산으로 한 주의 위험도 못 덮어 Guardian 상한 0 으로 거절된다
- **THEN** 그 범위는 건너뛰어지고 주기는 오류 없이 끝나며 시장은 잠기지 않고, 다음 주기에 다시 평가된다

#### Scenario: 권한 갱신 전용 worker 에서 뒤 범위가 굶지 않는다
- **WHEN** 권한 갱신 전용 worker(오늘 생산의 유일한 모양)가 도는 시장의 주기에서 앞 범위가 Guardian 상한 0 으로 건너뛰어진다
- **THEN** 같은 주기의 뒤 범위가 Guardian precheck 까지 평가되고, 삼킨 오류 계수는 오르지 않으며 건너뜀 계수가 오른다

#### Scenario: 같은 코드의 다른 원인은 결함이다
- **WHEN** precheck 가 `EXISTING_GUARDIAN_CAP` 으로 거절했지만 원인이 「한 단위 미만」 판정이 아니다(상한 해석 실패 · 원인 없음 · FX 오류)
- **THEN** 첫 다리 승인은 `AUTHORITY_MISMATCH` 로 남고 effective worker 는 오늘처럼 잠기며 권한 갱신 전용 worker 는 오늘처럼 삼켜 센다

#### Scenario: 범위 거절과 섞인 건너뜀
- **WHEN** 같은 주기에 한 범위가 버킷 고갈로 건너뛰어지고 다른 범위가 Guardian 상한 0 으로 건너뛰어진다
- **THEN** 버킷 고갈 범위 거절은 지금처럼 주기의 오류로 보고되고, 건너뜀은 그 오류에 합쳐지지 않는다

#### Scenario: 하루 한 줄
- **WHEN** 같은 후보가 같은 계좌 일 키 안에서 주기마다 Guardian 상한 0 으로 건너뛰어진다
- **THEN** 건너뜀 계수는 주기마다 오르고 경고 줄은 그 프로세스에서 그 일 키 · 종목에 한 번만 나오며, 다음 계좌 일 키에 다시 한 번 나온다

#### Scenario: 매도 경로는 무관하다
- **WHEN** 보유 포지션의 손절 · 비상 청산이 필요하다
- **THEN** 그 결정은 이 분류를 거치지 않고 지연 없이 처리된다

#### Scenario: 상한 0 뒤에 가려진 결함
- **WHEN** 진입의 계좌 입력이 체인에서 입력 불가가 될 결함을 갖고 있고, 동시에 Guardian 상한이 0 이다
- **THEN** 그 주기는 건너뜀으로 끝나고 브로커 요청은 없으며, 같은 결함은 상한이 한 단위 이상이 되는 주기에 결함(`AUTHORITY_MISMATCH`)으로 드러난다

#### Scenario: 주문 금액 상한으로 1주도 안 되는 진입
- **WHEN** 위험 예산은 넉넉하지만 한 주 가격(US 는 FX 환산 뒤)이 주문 금액 상한보다 커서 Guardian 상한이 0 이다
- **THEN** 그 진입은 위험 예산 상한 0 과 같은 건너뜀으로 분류되고 주기는 오류 없이 끝나며 브로커 요청은 없다

#### Scenario: 스킵은 결함을 가릴 수 없다
- **WHEN** 전달 루프가 받은 오류가 건너뜀과 결함을 함께 품었거나(다중 오류 · 결함 문구가 건너뜀을 감쌈) 건너뜀의 문구만 흉내 낸다
- **THEN** 그 오류는 건너뜀이 아니라 결함으로 다뤄져 주기가 오늘처럼 멈추고 그 오류가 그대로 보고된다

#### Scenario: 상한 0 은 결속 결함을 가리지 않는다
- **WHEN** 전략 첫 다리의 Guardian 상한이 0 이고, 동시에 주간 예약 결속이 봉인된 레인과 맞지 않는다
- **THEN** 그 진입은 건너뜀이 아니라 결속 결함(`AUTHORITY_MISMATCH`)으로 거절되고 브로커 요청은 없다

#### Scenario: 조립 감독자도 같은 알림과 게이트를 받는다
- **WHEN** 로그와 진입 게이트가 있는 엔진이 조립 감독자를 만든다
- **THEN** 그 감독자는 권한 갱신 감독자와 같은 일일 손실 알림 · 건너뜀 알림 함수와 같은 진입 게이트를 갖고, 진입 게이트가 없는 엔진에서는 게이트 자리가 비어 있다

### Requirement: 전략 첫 다리 결속 판정은 Guardian 사이징보다 먼저 한다
Guardian 의 전략 첫 다리 precheck 는 q_final 을 쓰지 않는 일곱 결속 판정 — 정책 버전 결속, 소유자 prospective 세대가 비어 있음, 봉인 가격 단위, 봉인 결과 · q_candidate · 소유자 · 캠페인 결속, 포지션 세대가 현재 세대 + 1, attempt · revision · 활성화 digest 완결, 주간 예약 결속 — 을 Guardian 상한 계산과 진입 판정(버킷 · 체인 · 노출)을 부르기 전에 해야 한다 (SHALL). 이 결정의 출처는 사람 결정(2026-10-18, a146 F10 후속 · freeze 리뷰 뒤 「1-1」, change a157)이다. 판정식 · 거절 코드 · field · 문구는 바뀌지 않아야 하고 (SHALL), 같은 입력과 같은 시계 관측에서 Guardian 이 받아들이는 첫 다리 요청의 집합도 바뀌지 않아야 한다 (SHALL). 결속 결함과 진입 판정 거절이 함께 걸리는 요청은 결속 결함으로 보고되어야 한다 (SHALL). 단, 진입 판정 거절이 일일 손실 한도 도달 또는 일일 손실 측정 불가인 체인 거절이면 그 거절이 보고되어야 하며 (SHALL), 그 요청의 일일 손실 강화와 계좌 단위 진입 차단은 이 요구 이전과 같아야 한다 (SHALL). 「일일 손실 체인 거절」의 판별은 첫 다리 precheck 와 첫 다리 승인 분류가 같은 판별 하나를 써야 한다 (SHALL). 계보 투영은 q_final 이 필요하므로 사이징 뒤에 남는다. precheck 안에서 일곱 결속 판정 각각은 한 자리에만 있어야 한다 (SHALL). Guardian 이 없으면 결속 판정 전에 거절해야 한다 (SHALL). 단독 q_final 진입 precheck(첫 다리가 아닌 발급)의 거절 집합과 순서는 이 요구가 바꾸지 않는다 (SHALL NOT). 매도 · 손절 · 익절 · 비상 청산 · 대사 · 체결 감지 경로는 이 판정을 거치거나 기다려서는 안 된다 (MUST NOT).

#### Scenario: 상한 0 과 결속 결함이 겹친다
- **WHEN** 첫 다리의 Guardian 상한이 0 이고 일곱 결속 판정 중 하나가 결함을 잡는다
- **THEN** precheck 는 그 결속 결함의 코드 · field 로 거절하고, 첫 다리 승인은 건너뜀이 아니라 `AUTHORITY_MISMATCH` 이다

#### Scenario: 일일 손실은 결속 결함보다 먼저 보고된다
- **WHEN** 첫 다리 요청이 결속 결함을 갖고 있고 동시에 일일 손실 한도에 도달했거나 일일 손실을 잴 수 없다
- **THEN** precheck 는 일일 손실 체인 거절을 돌려주고, 첫 다리 승인의 일일 손실 분류 · 강화 · 계좌 단위 진입 차단은 결속 결함이 없을 때와 같다

#### Scenario: 한쪽 판정만 거는 요청은 그대로다
- **WHEN** 첫 다리 요청이 일곱 결속 판정을 모두 통과하고 진입 판정에서만 거절되거나, 진입 판정을 통과하고 결속 판정에서만 거절된다
- **THEN** 거절 코드 · field · 문구 · 원인은 이 요구 이전과 같다

#### Scenario: 받아들이는 요청은 그대로다
- **WHEN** 결속 판정과 진입 판정을 모두 통과하는 첫 다리 요청이다
- **THEN** 봉인된 q_candidate · q_final · 계보 투영 · 주간 결속과 그 뒤의 발급 결과는 이 요구 이전과 같다

### Requirement: Initial protection and sizing share a versioned campaign contract
New supported campaign admission SHALL bind initial stop, price basis, risk budget, final quantity, source and policy identity through execution terms, reservation, journal and exit initialization; pre-submit mismatches SHALL block new entry while existing protective exits continue. Post-fill initialization mismatches SHALL preserve the admitted protection snapshot, block further exposure and enter the existing protection-recovery/reconciliation path with an explicit alarm; they SHALL NOT be reported as a retroactively refused fill.

#### Scenario: Stop mismatch
- **WHEN** before order submission an exit initialization contract stop differs from the admitted initial stop without an authorized tightening transition
- **THEN** new entry is refused with an explicit reason and existing protection is not disabled

#### Scenario: Mismatch after fill
- **WHEN** a fill is confirmed before exit initialization detects a mismatch
- **THEN** the fill remains recorded, additional campaign entry is blocked, the admitted stop is retained for existing protection recovery, and unresolved protection is reported explicitly

#### Scenario: Missing new-version binding
- **WHEN** a decision marked as requiring the new protection contract has a missing or unreadable binding
- **THEN** it does not fall back to legacy admission, new authorization is refused, and any already-existing protection is preserved

#### Scenario: Already authorized transport races with a latch
- **WHEN** a command has passed the final consistent authority read before a campaign latch is persisted
- **THEN** it remains possibly in-flight with reservations and reconciliation preserved rather than being reported as unsent or cancelled; subsequent authority reads after the latch refuse new authorization

#### Scenario: Latch persistence fails
- **WHEN** protection reconciliation cannot persist its campaign latch
- **THEN** the failure is reported and retried without suppressing valid admitted protection, and final transport authorization independently refuses unreadable or conflicting durable protection evidence

### Requirement: Quantity respects all existing caps and risk bases
Sizing SHALL retain all Guardian and bucket caps, reject nonpositive per-share risk and treat a zero cap as zero admissible quantity. Planned and filled risk SHALL be reported separately.

#### Scenario: Zero notional cap
- **WHEN** risk budget allows shares but a mandatory notional cap permits zero
- **THEN** final admitted quantity is zero and no order is dispatched

### Requirement: Admitted protection floor recovery preserves concurrent protection
For a verified same-generation admission, recovery SHALL preserve a tighter existing baseline and historical initial risk provenance. Raising a weaker baseline SHALL first persist a compatible evaluated snapshot without cancelling or submitting orders, using an explicit floor-reconciliation suppression reason. When the observation is already below the stored baseline, the floor SHALL NOT be applied in that cycle, so the existing protection is judged and armed without suppression. The next real observation SHALL use the durable floor through the existing order path. Before selecting a recovery snapshot, the same journal transaction SHALL compare the observed effective snapshot ID, baseline, high-water, level/rung, current quantity, taken ratio and pending proposal fields, retaining existing lifecycle and generation checks. A stale or incompatible candidate SHALL leave existing protection unchanged rather than quarantine it.

#### Scenario: Initial snapshot is absent and another writer advances state
- **WHEN** a floor candidate was evaluated before a concurrent writer changes watermark, quantity or pending proposal while the effective snapshot ID remains empty
- **THEN** its state comparison fails before recovery selection, no order is cancelled or submitted, and the newer protection remains intact for the next observation

#### Scenario: Breached floor survives restart
- **WHEN** a floor-reconciliation snapshot is committed while price breaches the admitted stop and the process restarts before another observation
- **THEN** existing protection and pending orders remain preserved, the next real observation uses the durable floor without repeated floor suppression, and any resulting order retains authoritative sellable limits

#### Scenario: Foreign generation cannot recover from an old admission
- **WHEN** the position generation differs from the verified admission projection
- **THEN** that admission is not returned as a usable seed or floor for the foreign position, while already-existing protection remains available

#### Scenario: Stored stop already breached
- **WHEN** an admitted floor would raise the baseline in a cycle whose observation is already below the stored baseline
- **THEN** that cycle is judged and armed exactly as for a position without an admitted floor, with no floor-reconciliation suppression

### Requirement: Existing campaigns preserve their protection snapshots
Policy changes SHALL apply only to new campaigns and SHALL NOT widen existing stops, rewrite historical rows or activate later legs.

#### Scenario: Policy version changes
- **WHEN** a new initial-stop policy is selected while an old campaign exists
- **THEN** old campaign keeps its bound version and stop; new version requires fresh admission
