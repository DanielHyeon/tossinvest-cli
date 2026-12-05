# exit-policy Specification

## Purpose
손익 극대화 exit 정책 — t0 기준선(진입 손절)·baseline ratchet(워터마크 단조 상승)·profit ladder·발의 pending 수명주기·관측 fail-safe·비용 비게이트 요구사항.

## Requirements

### Requirement: t0 기준선 — 진입 손절가가 첫 독자를 갖는다

포지션이 열리는 순간 보호 기준선은 그 포지션을 정당화하는 기록의 손절가로 초기화되어야 한다(SHALL — `exit_states.baseline_price`는 NOT NULL이며 빈 기본값이 없다): 엔진 진입 포지션은 진입 결정의 손절가(RiskIntent.stop), 편입 포지션은 편입 기록의 합성 손절가("외부 취득 포지션의 자동 편입" 요구사항)다. exit_state 개설 경로는 두 출처를 모두 수용해야 한다(SHALL — 편입 포지션은 진입 결정 조회 자체가 성립하지 않으므로 자격 출처별 분기가 필요하다). 기준선 하회 발의 규칙은 t0부터 유효하다(SHALL). entry 결정도 편입 기록도 없는 포지션은 exit 정책의 대상이 아니며(SHALL — R·기준선의 근거가 없다), **그 발견은 `adoption.enabled` 값과 무관하게 운영자 알림을 발송한다**(SHALL — 엔진이 보호하지 않을 포지션 옆에서 거래 중임을 운영자가 알아야 한다; 무알림은 전이 상태에 한한다 — 편입 요구사항).

#### Scenario: 개시 직후 손절 하회
- **WHEN** 진입 체결 직후(+0.4R 도달 전) 관측 가격이 진입 손절가를 하회하면
- **THEN** 전량 청산이 RISK_REDUCING 의도로 발의된다

#### Scenario: 편입 후 외부 포지션
- **WHEN** 편입 기록이 영속된 외부 포지션의 관측 가격이 합성 손절가를 하회하면
- **THEN** 엔진 진입 포지션과 동일하게 전량 청산이 RISK_REDUCING 의도로 발의된다

#### Scenario: 어떤 기록도 없는 포지션
- **WHEN** entry 결정도 편입 기록도 없는 포지션이 전이 상태 밖에서 확인되면
- **THEN** exit 판정은 수행되지 않고 운영자 알림이 발송된다

### Requirement: Baseline Ratchet — 관측 최고가 기반 단조 상승
보호 기준선은 R 트리거로 단계 상승해야 한다(SHALL — StockOS `exit/baseline_ratchet.py` 이식, 수치는 provenance 주석과 §0.9 보수 방향 잠금):

| 트리거(도달 R) | 레벨 | 기준선 후보(R) |
|---|---|---|
| +0.4R | HALF_RISK | −0.5R |
| +0.8R | BREAKEVEN | 실질 본전(비용 차감 `break_even_sell_price`) |
| +1.0R | (레벨 유지) | 부분익절 40% 발의 |
| +1.2R | PARTIAL_LOCK | +0.3R |
| +2.0R | PROFIT_LOCK | +0.8R |

R의 프로브는 **관측 최고가 워터마크**다(SHALL — `exit_states.high_water`, 관측마다 단조 갱신; 원본 `high_since_entry` 의미론). 워터마크는 관측 표본의 최고가이지 참 최고가가 아니며, 표본 사이에 스친 트리거는 놓칠 수 있다(SHALL 명시 — 관측 주기가 허용 오차를 정의한다). 레벨은 워터마크의 함수이므로 단조이며(SHALL), 기준선은 후보 합성으로 결정된다(SHALL — 원본 `compute_protected_stop` 이식): `새 기준선 = max(이전 기준선, 레벨 후보, 레벨 ≥ BREAKEVEN일 때 실질 본전)`, 상승은 strict `>`일 때만 기록한다. R의 분모는 진입 시 확정된 초기 위험(`entry − initial_stop` — `exit_states`에 영속)이며 부분익절·조정 이벤트 후에도 변하지 않는다(SHALL). 입력 검증(초기 손절 ≥ 진입가 등 불변식 위반)은 판정 거부 + 알림이다(SHALL — 원본 `_validate_inputs`).

#### Scenario: 폴링 사이 고점 후 되돌림
- **WHEN** 관측 A(+1.3R)와 관측 B(+0.6R)가 연속되면
- **THEN** 워터마크는 +1.3R로 남아 PARTIAL_LOCK(+0.3R)이 유지되고, 기준선은 하강하지 않는다

#### Scenario: 기준선 단조 property
- **WHEN** 임의의 가격 관측 시퀀스가 평가되면
- **THEN** 기준선·레벨·워터마크 모두 비감소이다 (property 테스트 — 셋 다 검증)

### Requirement: 발의 수명주기 — 레벨당 1회, 미해소 중 억제
부분익절·청산 발의는 pending 수명주기를 가져야 한다(SHALL — `exit_states.pending_action`·`pending_level`(ratchet) 또는 `pending_level`(ladder에서는 rung 인덱스)·`pending_intent_id`): 같은 레벨/rung의 발의는 최대 1회이며(SHALL — ratchet의 40% 부분익절은 레벨 승격과 무관하게 **포지션당 1회**: 원본은 매 평가 재제안을 호출자 dedup에 맡기지만 TossOS는 `taken_ratio_total > 0`이면 ratchet 부분익절을 재발의하지 않는다), 발의가 미해소(미체결·IN_DOUBT)인 동안 새 발의는 억제된다(SHALL NOT 중복 발의). 발의의 체결·거부·취소가 pending을 해소하고, 거부·취소 시 해당 레벨은 재발의 가능해진다(SHALL — 크래시 후 재시작은 pending을 복원해 미재발의·중복발의 둘 다 방지한다). 부분익절 체결 시 `taken_ratio_total`이 이동하며(체결 시점 필드 — 체결 반영 트랜잭션의 원자 apply hook에서만), 누적 비율은 초기 수량 기준, 각 발의 비율은 잔여 수량 기준이다(SHALL — 원본 분모 규칙).

#### Scenario: 미체결 중 재관측
- **WHEN** 40% 부분익절 발의가 미체결인 상태에서 다음 관측이 +1.0R 이상이면
- **THEN** 새 발의는 발생하지 않는다

#### Scenario: 제출 전 크래시
- **WHEN** 발의 기록 후 제출 전에 크래시·재시작되면
- **THEN** pending이 복원되어 같은 레벨이 중복 발의 없이 재개된다

### Requirement: 포지션당 정책 하나
포지션의 exit 정책은 RATCHET 또는 LADDER 중 하나다(SHALL — `exit_states.policy_kind`, 기본값 RATCHET·LADDER는 설정 지정(원본 policy_assignment DEFAULT_ASSIGNMENT 구조); 원본에서 두 모듈은 대안 실행 경로이며 한 포지션의 기준선을 동시에 다투지 않는다). profit ladder는 rung 표(목표%·잠금%·부분비율 — 기본 세트 1.5/2.5/4.0/6.0% 목표, 0/1.0/2.0/3.5% 잠금, 0/0.25/0.25/1.0 부분, `[미검증 — StockOS KOSPI 튜닝값]` provenance)로 정의되고, rung 목표는 단조 증가·잠금은 비감소여야 한다(SHALL — 정책 검증). rung 도달 판정도 워터마크 기반이며 pending 수명주기를 공유한다(SHALL). 원본의 STOP_FIRST 동시 관측 모델은 OHLC 입력이 있는 백테스트 전용이므로 이 change의 SHALL이 아니다(P3 백테스트 도입 시 함께).

#### Scenario: ladder 포지션의 rung 진행
- **WHEN** LADDER 정책 포지션이 rung 1 목표에 도달하면
- **THEN** rung 1 부분익절이 발의되고 잠금이 승격되며, 체결 반영 후 rung 2가 활성화된다

### Requirement: 관측 경로와 fail-safe
exit 판정의 입력은 보유 심볼의 최신가 1점 관측이다(SHALL — 시계열 저장 아님; 주기 기본 2초(a205 — 5초에서 단축, KR·US 공통)·보유 심볼 fan-out·§0.4 rate budget 내·체결 감지 SLO에 양보). 관측 실패 시 기준선·워터마크는 유지되고 판정은 보류된다(SHALL). 단, 관측 두절이 staleness 임계(기본 60초)를 넘으면 critical 알림 + ENTRY_BLOCKED 자동 강화가 발동한다(SHALL — "보류"가 무기한 무손절이 되어서는 안 된다; 브로커측 보호가 없는 구성에서 관측 두절은 보호 부재와 같다). 청산 발의가 RECONCILE 확정 하한으로 캡되면 잔여는 pending으로 유지되어 해소 후 같은 레벨 identity로 재발의되며, 캡 발생은 알림된다(SHALL — 일반 등급 알림이다. 관측 사이클 밖으로 이관하는 과정에서 버려지면 버렸다는 사실이 기록된다, engine-safety 델타). **단, 알림이 켜진 엔진에서 캡이 엔진이 보호하기로 한 포지션의 보호 청산을 0주로 만든 경우(계좌 보유 0 · 관측을 끝내는 취소 그 자체인 조회 실패는 제외)의 등급과 종류는 정본 engine-safety 「등급화된 알림」이 정한다(SHALL — 그 사건은 캡이 아니라 손절이 한 주도 나가지 않은 실패다. a091).** 미해소 진입 attempt가 같은 심볼의 청산 발의를 지연시키는 창은 해소 절차의 우선·유계성이 한정하며, 지연이 유계를 넘으면 critical 알림한다(SHALL — 브로커측 보호 도입 전의 잔존 리스크로 명시).

**관측 사이클은 알림의 원격 전송을 기다려서는 안 된다(SHALL NOT — §0.3).** 사이클이 알림 때문에 쓰는 시간은 **구조화 로그 한 줄과, 그 등급이 갖는 내구 기록**까지이며(SHALL), 원격 전송·시도 간 대기·전달 실패에 따른 진입 게이트 래치·운영 모드 승격은 사이클 밖에서 일어나야 한다(SHALL). 사이클이 일으킨 **운영 모드 전이의 통지**(관측 두절·자격증명 거절에 따른 강화)도 같다 — 통지는 기록까지만 하고 넘어가야 하며(SHALL), 통지를 없애서는 안 된다(SHALL NOT — engine-safety 델타가 정본). **원격 전송을 기다리지 않는다는 이 요구는 등급으로 좁혀지지 않는다(SHALL NOT — 일반 등급의 동기 발행도 같은 네트워크 왕복을 같은 사이클에서 기다린다).** 다만 **내구 기록의 유무는 등급으로 갈린다**(SHALL — critical은 outbox 행을 갖고 일반 등급은 갖지 않는다. engine-safety 델타가 정본이고, 일반 등급에 내구성을 주는 것은 이 change의 범위가 아니다).

> **18판이 이 문단을 갈랐다.** 17판은 두 문장을 붙여 써서 *"내구 기록도 등급으로 좁혀지지 않는다"*로 읽혔고, 그것은 같은 change의 engine-safety 델타(*"일반 등급은 durable 기록을 갖지 않는다"*)와 정면으로 모순이었다(17라운드 A-P4). 좁혀지지 않는 것은 **원격 전송을 안 기다린다는 요구**이고, 내구 기록은 처음부터 등급별이었다.

**사이클에 남는 몫은 이름을 갖고 편성되어야 한다(SHALL).** 그 몫은 관측 주기보다 작아야 하며(SHALL NOT — 같거나 크게 두는 편성은 이 요구를 위반한다), 그 열거는 완전해야 한다(SHALL — 열거에서 빠진 항은 다음 편집이 예산 밖으로 읽는 항이다). 17판의 열거는 둘이다: 그 호출이 쓰는 구조화 로그 줄, 그리고 **critical 알림이면** outbox 트랜잭션 하나. **18판의 열거는 셋이다** — 앞의 둘에 **동기 알림 경로의 잠금(`n.mu`)을 기다리는 시간**이 더해진다(SHALL — 로컬 원장 작업만 덮으므로 원격 왕복은 아니지만, 열거에서 빠지면 다음 편집이 예산 밖으로 읽는다). 22판에서 critical의 outbox 트랜잭션은 **발송 임차를 잡지 않는 기록 트랜잭션 하나**다(engine-safety 델타). **일반 등급은 둘이다** — outbox 트랜잭션이 없으므로 그 항이 빠진다.

> **21판이 셋째 항의 이름을 고쳤다 (20라운드 A-8 = B-9).** 18~20판은 *"배달 실행자와 공유하는 잠금"*이라 적었다. a098의 배달 실행자는 그 잠금을 잡지 않는다. 그러나 **항은 살아 있다** — 그 잠금을 쥐는 것은 다른 호출자의 동기 기록과 운영자 승인이고, 승인(`Notifier.Acknowledge`)은 그 잠금 아래에서 밀린 행을 하나씩 승인한다(`n.mu.Lock` `:851` · `PendingAlerts` `:855` · 행마다 `AcknowledgeAlert` `:864` — `analysis/head-ast-21/internal-obs-notifier--notifier.acknowledge.json`). 그 대기는 밀린 행 수에 비례하는 로컬 원장 작업이다.

**이 요구가 만드는 것은 편성이지 보장이 아니다(SHALL NOT — 실제 체류가 주기를 넘지 않는다고 이 요구를 인용해서는 안 된다).** **열거된 항 전부에 기한이 없다.** 원장이 멈추면 관측도 멈춘다. 17판이 바꾸는 것은 기한 없는 항의 크기이지 기한의 유무가 아니다. 판정은 **이름을 가진 몫이 양수로 남아 있고 주기보다 작은지**로만 한다(SHALL).

**사이클 총 체류는 여전히 약속하지 않는다(SHALL NOT).** 한 관측 사이클은 알림을 여러 번 올릴 수 있고(래치 없는 알림 종류가 있으면 보유 포지션마다 올라간다), 그 수에 비례하는 항이 남는다. 17판이 바꾸는 것은 비례하는 항이 **원격 왕복에서 로컬 쓰기로** 바뀌는 것이다 — 비례가 없어지는 것이 아니다.

**전송기가 프로세스 안에서 직렬화되어 생기던 배수는 없어진다(SHALL).** 16판까지 관측 사이클은 다른 루프가 같은 전송기를 쥐고 있으면 그 전송이 **끝날 때까지** 기다렸다. 18판에서 관측 사이클이 기다릴 수 있는 것은 **그 잠금 보유자의 로컬 원장 작업**이며 원격 왕복은 그 안에 없다(21판: 보유자 하나의 작업이 밀린 행 수에 비례할 수 있다 — 위 셋째 항). **엔진이 조립해 실행하는 발송 경로 가운데 그 잠금을 쥐는 어느 경로든 원격 전송 위에서 쥐는 구현은 이 요구를 만족하지 않는다(SHALL NOT — 그 구성은 배수를 없앤 것이 아니라 옮긴 것이다).**

> **18판이 이 문장을 교정했다 (17라운드 A-P1 · 18라운드 A-P2).** 17판은 *"배달 경로의 잠금을 기록 경로가 잡는 구현은 만족하지 않는다"*로 썼고, 그것은 engine-safety 델타가 18판에서 교정한 것과 **같은 오류**였다 — 금지 대상이 "잠금"이 아니라 "원격 왕복 위의 잠금"이다. 18판은 engine-safety만 고치고 이 문장을 남겨 두었고, **18라운드가 그것을 잡았다.** 결정이 한 문서에만 착지하는 형태가 라운드 하나 만에 재발했다.

관측 주기는 이 요구가 이미 정한 기본 2초이며, 사이클 체류가 그 주기에 더해져 실제 관측 간격이 된다(SHALL — 사이클 뒤에 주기를 자는 구조이므로 체류는 주기를 대체하지 않고 늘린다).

이 규칙은 알림의 **내구성**을 완화하지 않는다(SHALL NOT): critical 알림의 durable 기록은 전송보다 먼저 완료되며, 17판에서는 전송보다 **훨씬** 먼저 완료된다(SHALL). 전달 실패의 결과(outbox 행 보존·신규 진입 차단·운영 모드 강화)는 보존되며, 그것이 걸리는 **시점**이 늦어지는 것은 engine-safety 델타가 대가로 적는다(SHALL — 결과의 보존과 시점의 보존은 다른 것이고, 이 change는 앞의 것만 약속한다).

#### Scenario: 관측 장기 두절
- **WHEN** 보유 포지션의 가격 관측이 60초 이상 실패하면
- **THEN** critical 알림과 함께 ENTRY_BLOCKED로 자동 강화되고 기준선은 유지된다

#### Scenario: 기본 관측 주기 (a205)
- **WHEN** 주기를 따로 지정하지 않은 엔진이 KR·US 보유 포지션을 관측하면
- **THEN** 한 사이클이 끝난 뒤 2초를 자고 다음 사이클을 시작하며, 관측 두절 임계는 주기 수가 아니라 시간(60초)으로 판정된다

#### Scenario: 확정 하한 캡
- **WHEN** RECONCILE 중 전량 청산 발의가 확정 하한 30주로 캡되면
- **THEN** 30주가 제출되고 잔여는 pending으로 남아 해소 후 재발의되며 알림이 발송된다(이관 중 버려지면 버렸다는 사실이 기록된다)

#### Scenario: 응답하지 않는 알림 전송 중의 관측
- **WHEN** 알림 전송 수단이 응답하지 않는 상태에서 관측 사이클이 **critical 알림** 하나를 올리면
- **THEN** 사이클은 **그 호출이 쓰는 구조화 로그 줄 하나와 outbox 트랜잭션**(발송 임차를 잡지 않는 기록 하나)을 마치고 다음 포지션으로 넘어간다 — 전송의 응답을 기다리는 항이 사이클에 없고, 시도별 실패 기록·게이트 래치·승격 트랜잭션도 이 사이클 안에 없다

#### Scenario: 응답하지 않는 전송 중에 일반 등급 알림을 올린다
- **WHEN** 같은 상태에서 관측 사이클이 **일반 등급** 알림 하나를 올리면
- **THEN** 사이클은 **구조화 로그 줄 하나**를 마치고 넘어간다 — 이 등급에는 outbox 행이 없으므로 둘째 항이 없고, 전송은 사이클 밖의 유실 허용 경로가 맡는다. 버려진 경우 **무엇을 버렸는지가 기록된다**

#### Scenario: 다른 경로가 전송기를 쥐고 있다
- **WHEN** 배달 경로가 밀린 알림을 발행하는 중에 관측 사이클이 알림을 올리면
- **THEN** 관측 사이클은 그 발행이 끝나기를 기다리지 않는다 — 16판까지 이 시나리오의 결과였던 "앞의 전송이 끝날 때까지 더 기다린다"는 17판에서 위반이다

#### Scenario: 한 사이클이 알림을 여러 번 올린다
- **WHEN** 같은 사이클에서 보유 포지션 3건이 각각 청산 제안 거부 알림을 올리면
- **THEN** 사이클 체류는 로그 3줄과 outbox 트랜잭션 3건에 비례해 늘어나며, 이 요구는 그 총합을 유계로 만들지 않는다 — 비례는 남고 비례 계수가 바뀐다

#### Scenario: durable 기록이 실패한다
- **WHEN** 관측 사이클이 올린 critical 알림의 outbox 기록 자체가 실패하면
- **THEN** 진입 게이트 래치와 운영 모드 승격이 그 사이클 안에서 동기로 일어나며, 그것은 이 요구의 위반이 아니다 — 미룰 대상인 행이 존재하지 않는다

#### Scenario: 기록은 남고 전송은 나중이다
- **WHEN** critical 알림이 올라오고 전송이 그 사이클 밖에서 전부 실패하면
- **THEN** outbox 행은 미전달로 보존되고 신규 진입이 차단되며, 그 차단은 사이클이 아니라 배달 경로가 건다

#### Scenario: 보호 청산이 0주로 캡된다 (a091)
- **WHEN** 알림이 켜진 엔진에서 확정 하한이 보호 청산의 제출 수량을 0으로 만든다(계좌 보유는 0이 아니다)
- **THEN** 그 알림의 등급과 종류는 engine-safety 「등급화된 알림」을 따르고, 발의는 해제되어 해소 후 같은 레벨 identity로 다시 발의된다

### Requirement: 비용은 청산 게이트가 아니다
청산·부분익절 발의는 예상 비용을 이유로 차단되지 않는다(SHALL NOT — §0.3, StockOS SELL_COST_BUFFER 미이식). 실질 본전 계산에 쓰이는 비용률은 검증 게이트(비수치·NaN·음수·상한 초과 거부, 상한 `MAX_RATE=0.05` 이식)를 통과한 값만 허용된다(SHALL — 상한 없는 과대 추정은 본전 기준선을 무한히 끌어올려 승자 포지션을 즉시 청산시킨다).

#### Scenario: 비용률 상한 초과 설정
- **WHEN** 상한을 넘는 비용률이 설정되면
- **THEN** 설정이 거부된다 (본전 기준선의 폭주 방지)

### Requirement: 외부 취득 포지션의 자동 편입

`adoption.enabled`가 참인 엔진은 기록이 정당화하지 않는 보유(외부·수동 취득)를 발견하면 exit 관리에 편입해야 한다(SHALL — 사용자 결정 2026-07-26). `adoption.enabled`의 기본값은 false이며(SHALL — §0.2 zero-value 안전; false에서의 동작은 무관리 보유 알림을 포함한 기존 동작과 동일하다), true 전환은 audit 기록과 사람의 직접 승인을 요한다(SHALL — §0.5·§0.7; 루프백 콘솔의 세션+CSRF 게이트를 통과한 사람의 저장은 직접 승인이고, audit은 저장 시점 엔트리(operator-console 스펙 소유)와 엔진 기동 시의 설정 변경 기록의 이중이다). 편입은 영속이 선행한다(SHALL): `position_adoptions` 기록(심볼·시장·수량·원가와 그 출처 표기·편입 시점 관측가·합성 손절가·관측 시각·digest — adopt-external-positions design A1이 정본)이 journal에 영속되고 `positions.adoption_id`가 이를 가리킨 뒤에만 exit_state가 열린다.

**종목별 편입(SHALL — 사용자 결정 2026-07-27)**: `adoption.include_symbols`의 심볼은 `enabled`가 false여도 편입 후보다. 후보 판정은 `(enabled ∨ include(심볼)) ∧ ¬exclude(심볼)`이며 `exclude_symbols`가 항상 우선한다(SHALL — include·exclude 동시 등재는 편입하지 않고 무관리 알림이 남는다). include 경유 편입은 신선 조건·staleness·manage-forward·알림 규칙 전부에서 enabled 경유 편입과 동일하다(SHALL — 별도 축소 경로 금지). 빈 include 목록은 이 요구 이전 동작과 동일하다(SHALL — §0.2). include 목록은 정규화되며(SHALL — 대문자·공백 제거·중복 제거) **시장 무관 심볼 단위**다(SHALL — exclude의 기존 의미론 상속; 시장 한정 목록은 별도 스펙 변경 사안). 지정은 상시 규칙이다(SHALL 명시 — CLOSED 후 재매수 인스턴스도 재편입되며, 목록에서의 제거는 장래 편입에만 영향을 주고 이미 편입된 포지션에 영향을 주지 않는다 — 편입 해제 부재는 design A5 유지). `include_symbols`의 변경은 §0.5 audit 대상이다(SHALL — 엔진 기동 설정 기록(recordGateSettings)에 항목으로 포함된다; 특정 실보유를 매도 가능 관리 대상으로 만드는 설정이 무audit이어서는 안 된다).

**manage-forward t0**(SHALL — design A2): EntryPrice는 **편입 판정에 쓴 관측가**이고 InitialStop은 `관측가 × (1 − adoption.default_stop_pct)`다(워터마크는 개설 규칙상 entry로 자동 seed된다). 관측가는 **편입 트랜잭션 직전의 시세 관측**이어야 하며 staleness 15초를 초과하면 편입을 연기한다(SHALL — 묵은 가격으로 동결된 합성 손절은 즉발 청산 경로가 된다). 소스는 exit 관측과 동일한 시세 경로이며 `[기존 제약 — 엔진 가격 경로 float64]`. 원가는 브로커 원문 decimal 문자열로 보존하되(SHALL — cost_basis에 한정) R 산식(분자·분모 모두)에 쓰지 않는다(SHALL NOT — 기록·표시용). **편입 행위 자체는 매도 발의를 생성하지 않는다**(SHALL NOT — 편입 트랜잭션에 exit 판정이 포함되지 않는다). 편입 관측과 첫 exit 관측 사이의 가격 이동으로 인한 첫 틱 발의는 정상 exit 동작이다(SHALL 명시). `adoption.default_stop_pct`는 `0.02 ≤ pct < 1` 범위를 벗어나면 설정 거부다(SHALL — 하한 근거: 관측 노이즈·왕복 비용 규모보다 작은 보호폭은 즉발 청산 장치가 된다, provenance 기록). 범위 검증은 블록이 의미 있을 때 — `enabled`가 참이거나 include 목록이 비어 있지 않을 때 — 요구된다(SHALL — include만으로 편입되는 심볼도 같은 합성 손절 분모를 쓴다; 거부된 블록은 전면 zeroing되어 편입이 전면 비활성으로 남는다). +0.8R 도달 시 기준선이 **편입가 기준** 실질 본전으로 승격된다는 귀결을 운영 문서에 명시한다(SHALL — 편입은 편입일 가격+비용을 보호 바닥으로 만든다).

편입 조건(SHALL): `AutomationStatus.Verified`인 엔진에서, 해당 심볼이 RECONCILE 상태가 아니고, 신선한 보유 확인 — Stabiliser 통과(최소 2초 간격 연속 2회 동일 스냅샷) + 관측 staleness 10초 이내 — 을 만족할 때만. Stabiliser 미수렴 시 편입은 연기되며 이는 fail-closed 의도 동작이다(SHALL 명시). `adoption.exclude_symbols`의 심볼은 편입하지 않는다(SHALL NOT). 편입 이후 래칫·부분익절·관측·pending·staleness 규칙은 엔진 진입 포지션과 동일 규칙이 적용된다(SHALL — 별도 축소 경로 금지; ladder는 정책 배정 경로가 생기면 동일 적용). 단 `adoption.floor_only_exit`가 참인 엔진이 편입한 포지션의 익절·보호선 정책은 「편입 전용 보호선 정책」이 정한다(SHALL — 그 토글이 거짓이면 이 문장은 a208 이전과 같다; 관측·pending·staleness·손절 규칙은 토글과 무관하게 엔진 진입 포지션과 동일하다). CLOSED 후 재매수로 생긴 새 인스턴스의 재편입은 의도된 동작이다(SHALL 명시 — include 심볼의 재매수도 동일하다).

알림(SHALL — design A4): 무관리 보유 발견 알림은 enabled와 무관하게 유지된다. enabled=true 또는 include 경유의 편입 성공은 편입가·합성 손절을 담은 이벤트로 기록·통지되어 그 알림을 대체하고, 제외 목록 심볼·편입 실패는 알림이 남는다. 무관리 알림의 사유 문구는 실제 상태를 말해야 한다(SHALL — 사유 행렬: 설정 거부/의도적 제외(enabled·include 무관)/enabled 시도 실패/enabled 연기(시세 읽기 오류·관측 없음·관측 묵음으로 시도하지 못함)/include 지정 시도 실패/include 지정 연기/꺼져 있고 미지정 — 연기와 시도 실패는 다른 사실이고 등급은 engine-safety 「무관리 보유 보고의 등급은 사실이 정한다」가 정한다, a095): 특히 include 심볼의 편입 실패 알림은 시도와 실패를 말하고 "꺼져 있다"고 말해서는 안 된다(SHALL NOT). 전이 상태(RECONCILE 대기·인터록 미검증·Stabiliser 미수렴)만 무알림이다. RECONCILE 대기가 전이 상태인 범위는 「대사 차단으로 편입되지 못한 보유의 침묵은 전이 상태에 한한다」가 정한다. 편입은 매수·사이징을 변경하지 않는다(SHALL NOT).

#### Scenario: 수동 매수 종목의 자동 편입
- **WHEN** enabled=true 엔진에서 수동 매수 심볼이 신선 조건을 충족해 편입되면
- **THEN** exit_state가 관측가 기준 t0(R=0)로 열리고, 편입 트랜잭션은 매도 발의를 생성하지 않으며, 편입 이벤트가 통지된다

#### Scenario: 종목별 지정 편입
- **WHEN** enabled=false 엔진에서 include_symbols에 있는 심볼의 무결정 보유가 신선 조건을 충족하면
- **THEN** 그 심볼만 편입되고, 목록에 없는 무결정 보유는 편입 없이 무관리 알림이 유지된다

#### Scenario: include와 exclude 동시 등재
- **WHEN** 같은 심볼이 include_symbols와 exclude_symbols에 모두 있으면
- **THEN** 편입되지 않고 무관리 보유 알림이 발송된다 (exclude 우선)

#### Scenario: 편입 관측과 첫 exit 관측 사이의 가격 이동
- **WHEN** 편입 시 관측가와 다른 가격이 첫 exit 관측에 나타나면
- **THEN** 래칫 규칙이 그 가격에 정상 적용된다(기준선 하회면 청산 발의 — 이는 편입의 결함이 아니라 exit 동작이다)

#### Scenario: enabled=false의 무관리 보유
- **WHEN** `adoption.enabled`가 false이고 include_symbols가 비어 있는 엔진이 무관리 보유를 발견하면
- **THEN** 편입 없이 운영자 알림이 발송된다(기존 동작 유지)

#### Scenario: RECONCILE 중 편입 시도
- **WHEN** 심볼이 스스로 풀리는 RECONCILE 상태이고 유예(10분) 안일 때 무결정 보유가 관측되면
- **THEN** 편입은 일어나지 않고 해소 후 다음 관측에서 재평가된다(전이 상태 — 무알림)

#### Scenario: 제외 목록 심볼
- **WHEN** `adoption.exclude_symbols`에 있는 심볼의 무결정 보유가 관측되면
- **THEN** 편입 없이 운영자 알림만 발송된다

#### Scenario: 편입 기록 영속 후 크래시
- **WHEN** position_adoptions 영속 후 exit_state open 전에 크래시·재시작되면
- **THEN** 재시작 복구가 영속된 기록으로부터 exit_state open을 완결하고 중복 편입은 발생하지 않는다

#### Scenario: 범위 밖 손절폭 설정
- **WHEN** `adoption.default_stop_pct`가 0.02 미만 또는 1 이상으로 설정되면(enabled 또는 비어 있지 않은 include와 함께)
- **THEN** 설정이 거부되고 편입은 전면 비활성으로 남는다

### Requirement: exit 기준선은 하나의 권위 snapshot으로 계산된다
시스템은 entry, initial stop, current protection, high-water, active rung, next target, next protection, proposal action·ratio·projected quantity를 하나의 immutable decimal snapshot으로 계산해야 한다 (SHALL). 실행과 화면은 이 결과를 별도로 재계산해서는 안 된다 (MUST NOT).
snapshot은 immutable policy ID/version/digest, position generation, observation identity, deterministic snapshot ID와 decision ID를 포함해야 한다 (SHALL).

#### Scenario: 다음 익절과 보호선 계산
- **WHEN** 관리 포지션이 현재 rung과 high-water를 가진 채 평가된다
- **THEN** snapshot은 현재 보호선과 다음 도달 목표·다음 보호선을 함께 반환한다

#### Scenario: 단조 보호선
- **WHEN** 새 후보 보호선이 저장된 보호선보다 낮다
- **THEN** snapshot은 기존 보호선을 유지하고 낮은 값을 적용하지 않는다

### Requirement: 1주는 중간 익절 없이 끝까지 보호한다
whole-share 보유 수량이 정확히 1주일 때 시스템은 중간 부분익절 주문을 생성해서는 안 되며 (MUST NOT), rung과 보호선 승격은 계속 적용해야 한다 (SHALL). 최종 전량익절 또는 보호선 breach는 정확히 1주 전량 청산을 제안해야 한다 (SHALL).

#### Scenario: 1주 중간 목표 도달
- **WHEN** 1주 포지션이 partial ratio 0.25인 중간 rung에 도달한다
- **THEN** 주문 proposal은 없고 active rung과 보호선만 상승하며 수량은 1주로 남는다

#### Scenario: 1주 최종 목표 도달
- **WHEN** 같은 포지션이 final take-full rung에 도달한다
- **THEN** 정확히 1주 전량익절 proposal을 생성한다

#### Scenario: 1주 보호선 이탈
- **WHEN** 같은 포지션의 현재가가 active protection 아래로 내려간다
- **THEN** 중간 익절 이력과 무관하게 정확히 1주 전량보호 proposal을 생성한다

### Requirement: 0수량 주문은 존재할 수 없다
부분익절 projected quantity가 최소 주문 단위보다 작으면 시스템은 state-only transition으로 처리하고 0수량 intent·reservation·broker request를 만들어서는 안 된다 (MUST NOT).

#### Scenario: 내림 결과 0주
- **WHEN** 잔량과 partial ratio의 곱을 whole-share로 내림한 결과가 0이다
- **THEN** exit state는 승격될 수 있지만 journal mutation attempt와 broker call은 0건이다

### Requirement: 공통 정책 descriptor는 계산 기본값과 설명을 제공한다
시스템은 `COMMON_LADDER_BALANCED`, `COMMON_LADDER_RUNNER`, `COMMON_LADDER_HYBRID_50`의 label, summary, recommended 여부, rung별 target/stop/partial, runner gap, 단위와 1주 projection을 server-authoritative descriptor로 제공해야 한다 (SHALL). UI가 descriptor 밖의 기본 수치를 발명해서는 안 된다 (MUST NOT).

#### Scenario: 미승인 공통 정책
- **WHEN** 운영자가 공통 정책을 아직 승인하지 않았다
- **THEN** effective 상태는 `기존 RATCHET 유지`, 추천 선택은 `COMMON_LADDER_HYBRID_50`으로 서로 구분된다

#### Scenario: 1주 descriptor preview
- **WHEN** descriptor를 1주 포지션에 적용해 preview한다
- **THEN** 모든 intermediate partial은 `매도 0주 · 보호선 승격`, 최종 take-full과 protection breach는 `1주 전량`으로 설명된다

### Requirement: 설정 descriptor는 transport-neutral이고 유한한 선택만 허용한다
시스템은 UI나 HTTP 타입에 의존하지 않는 field key/type, control kind, finite stable option ID, default/effective state, apply timing, safety direction과 provenance 계약을 제공해야 한다 (SHALL). 동일 policy ID/version의 canonical digest가 달라지면 해당 descriptor와 snapshot을 거부해야 한다 (SHALL).

#### Scenario: policy identity 충돌
- **WHEN** 같은 policy ID/version으로 서로 다른 rung digest가 로드된다
- **THEN** registry와 exit evaluation은 fail-closed하고 기존 identity의 의미를 덮어쓰지 않는다

#### Scenario: 자유 입력 없는 정책 선택
- **WHEN** transport가 공통 정책 descriptor를 렌더링한다
- **THEN** finite stable option ID만 선택할 수 있고 transport가 별도 수치나 기본값을 발명하지 않는다

### Requirement: 복구된 기준선은 낮아질 수 없다
exit recovery는 저장 snapshot과 현재 재계산 후보 중 더 안전한 기준만 채택하고 baseline과 high-water를 낮춰서는 안 된다 (MUST NOT).
선택은 검증된 coherent snapshot 단위로 수행해야 하며 (SHALL), 서로 다른 policy version/rung/target의
field별 최댓값을 조합해 합성 snapshot을 만들어서는 안 된다 (MUST NOT).
protection/high-water 비교는 같은 policy digest 안에서만 허용하고 (SHALL), rung과 next target/protection은 선택된 immutable policy에서 파생해야 한다 (SHALL). policy digest가 다르거나 안전한 후보 하나를 결정할 수 없으면 해당 포지션을 격리해야 한다 (SHALL).

#### Scenario: 재시작 후 낮은 현재가
- **WHEN** 재시작 시 재계산 후보가 저장된 active protection보다 낮다
- **THEN** 저장된 protection을 유지하고 포지션을 더 낮은 손절선으로 재해석하지 않는다

#### Scenario: 손상 snapshot
- **WHEN** 한 포지션의 snapshot이 invalid decimal 또는 unknown policy version을 포함한다
- **THEN** 해당 포지션의 자동 판정은 fail-closed이고 운영 경고를 남기며 다른 포지션의 emergency exit는 계속한다

#### Scenario: 더 높은 값이 서로 다른 후보에 분산됨
- **WHEN** saved 후보는 더 높은 protection을, recomputed 후보는 더 높은 rung을 가지지만 tuple 조합이 정책상 불가능하다
- **THEN** 검증된 후보 하나를 통째로 선택하거나 해당 포지션을 격리하고 field별 max snapshot을 만들지 않는다

### Requirement: 전역 정책 변경은 활성 포지션을 재해석하지 않는다
시스템은 common policy 변경만으로 기존 exit state의 policy ID/version을 변경해서는 안 된다 (MUST NOT).

#### Scenario: 공통값 변경
- **WHEN** 활성 BALANCED 포지션이 있는 동안 공통값을 RUNNER로 저장한다
- **THEN** 기존 포지션은 BALANCED snapshot을 유지하고 새 lifecycle만 RUNNER를 사용한다

### Requirement: 미국 include-only 편입 경로는 실제 engine boundary에서 회귀 검증된다
미국 보유분은 market-agnostic include 규칙과 기존 신선도/대사 조건을 충족하면 한국 보유분과 동일한 fold→adopt→exit t0 경로를 사용해야 한다 (SHALL). adoption quote는 candidate market과 일치하는 currency provenance(KR→KRW, US→USD)를 가져야 하며 (SHALL), currency가 비었거나 다르거나 같은 symbol이 서로 다른 candidate market에 중복되면 편입을 연기해야 한다 (MUST). 다른 symbol/market의 가격을 사용해서는 안 된다 (MUST NOT).

#### Scenario: 미국 include-only 보유분 편입
- **WHEN** Verified engine에서 adoption.enabled=false, include_symbols=[AAPL], stable/fresh US AAPL holding 두 관측과 fresh official AAPL USD quote 200이 주어진다
- **THEN** 다음 정상 RunOnce는 Folded=1, Adopted=1, Unmanaged=0이고 external-adoption provenance, t0 entry/high-water 200, 5% synthetic initial-stop/baseline 190을 하나의 편입 transaction으로 영속한다

#### Scenario: account-wide quantity mismatch가 미국 편입을 보류한다
- **WHEN** 같은 candidate에 account-wide permanent quantity-mismatch block이 active다
- **THEN** RunOnce는 adoption transaction과 exit state를 만들지 않고 read projector는 미국 미지원이 아닌 `RECONCILE_BLOCKED`로 설명한다

#### Scenario: 미국 candidate에 KRW 또는 무통화 quote가 온다
- **WHEN** US AAPL candidate의 quote currency가 KRW이거나 비어 있다
- **THEN** 편입과 exit t0 생성은 연기되고 잘못된 가격 provenance는 journal에 영속되지 않는다

#### Scenario: 같은 symbol이 KR/US candidate에 동시에 있다
- **WHEN** 동일 symbol이 KR과 US의 미편입 candidate로 동시에 존재하고 quote transport가 symbol-only다
- **THEN** market identity가 모호하므로 두 candidate 모두 편입되지 않는다

### Requirement: Automatic adoption obeys every authoritative RECONCILE state

Before pricing or adopting a holding, the engine SHALL use active journal RECONCILE states for the account as the authority and SHALL block every candidate covered by an account- or symbol-scoped state, regardless of which producer created the state. The runtime management projection SHALL expose the same covering states. Failure to read or update that authority MUST stop the cycle before adoption.

#### Scenario: Non-quantity reconcile cause covers a candidate
- **WHEN** an included or globally enabled holding is covered by `SNAPSHOT_UNAVAILABLE`, `SNAPSHOT_STALE`, `IDENTIFIER_CONFLICT`, or `ATTRIBUTION_FAILED`
- **THEN** the engine performs no adoption and no price read, while `/positions` reports the authoritative reconcile block rather than ordinary adoption pending

#### Scenario: Tracker persistence fails before adoption
- **WHEN** the reconciliation comparison cannot durably enter or release its block state
- **THEN** the cycle returns an error before candidate pricing and the holding remains unadopted

### Requirement: 성공한 exit 관측은 상태 변화와 독립적으로 권위 snapshot을 최신화한다
시스템은 관리 포지션의 유효하고 신선한 공식 가격 관측을 성공적으로 평가할 때 가격·high-water·보호선·rung·action이 변하지 않았더라도 권위 exit snapshot의 관측 증거를 영속해야 한다 (SHALL). `SEED`의 첫 성공 관측은 완전한 canonical `EVALUATED` snapshot을 만들어야 하며 (SHALL), 이후 의미가 동일한 관측은 snapshot provenance와 freshness만 원자적으로 최신화하고 exit transition event, proposal, intent, cancel 또는 broker order를 생성해서는 안 된다 (MUST NOT).

#### Scenario: ratchet의 첫 가격이 seed와 같다
- **WHEN** `SEED` ratchet 포지션의 첫 유효 공식 가격이 entry·high-water와 같고 exit 조건을 넘지 않는다
- **THEN** 하나의 canonical `EVALUATED` snapshot과 첫 평가 event가 영속되고 proposal·cancel·order는 0건이다

#### Scenario: ladder의 첫 가격이 adoption t0와 같다
- **WHEN** 자동 편입된 common-ladder 포지션의 첫 유효 공식 가격이 adoption t0와 같다
- **THEN** current protection, next target, next protection을 가진 `EVALUATED` snapshot이 영속되고 편입 또는 첫 평가는 주문을 만들지 않는다

#### Scenario: 같은 가격의 후속 관측
- **WHEN** `EVALUATED` 포지션이 동일한 운영 line을 산출하는 더 최신의 동일 가격을 관측한다
- **THEN** 최신 observation identity와 observed-at이 원자적으로 영속되며 exit event 수, proposal 상태, policy state와 모든 주문 adapter 호출 수는 변하지 않는다

#### Scenario: 가격은 움직였지만 exit line은 같다
- **WHEN** 새 유효 가격이 이전 observed price와 다르지만 protection·high-water·rung·action·projection을 바꾸지 않는다
- **THEN** 새 observed price와 provenance는 refresh되고 semantic exit event는 추가되지 않는다

#### Scenario: 의미가 달라진 후속 평가
- **WHEN** 가격은 같더라도 잔량 변화가 projection을 바꾸거나 pending suppression 등 다른 운영 line 필드가 이전 effective snapshot과 달라진다
- **THEN** 시스템은 freshness-only 갱신으로 덮지 않고 완전한 judgement 경로에서 monotone recovery와 proposal 규칙을 다시 적용한다

#### Scenario: 동시에 더 강한 상태가 기록된다
- **WHEN** flat refresh가 읽은 뒤 같은 lifecycle의 보호선 또는 rung이 다른 transaction에서 전진한다
- **THEN** refresh transaction은 conflict로 아무것도 쓰지 않고 더 강한 권위 상태를 보존한다

#### Scenario: 최신 refresh 뒤 오래된 refresh가 commit을 시도한다
- **WHEN** 더 최신 observation이 먼저 영속된 뒤 같은 line의 더 오래된 observation refresh가 도착한다
- **THEN** 오래된 refresh는 typed stale conflict로 아무 column도 되돌리지 않는다

#### Scenario: 같은 observation이 재전달된다
- **WHEN** 같은 observed-at과 observation identity의 refresh가 다시 전달된다
- **THEN** transaction은 event뿐 아니라 exit state의 `updated_at`도 바꾸지 않는 성공 no-op이다

#### Scenario: frozen clock의 cycle fallback이 전진한다
- **WHEN** zero-fetched-at compatibility source가 같은 engine timestamp에서 더 큰 persisted `cycle:<sequence>`로 다음 유효 관측을 제출한다
- **THEN** refresh는 sequence 순서로 전진하며 낮은 sequence, 같은 sequence의 다른 identity 또는 official same-time/different-identity evidence는 no-write conflict다

#### Scenario: 두 observer가 같은 cycle sequence를 경쟁한다
- **WHEN** 두 observer가 같은 durable maximum에서 같은 `cycle:N`과 timestamp를 발급했지만 서로 다른 price/observation identity로 refresh를 경쟁한다
- **THEN** 먼저 commit된 tuple만 남고 다른 identity는 typed conflict로 state·updated-at·event를 바꾸지 않는다

#### Scenario: restart가 durable cycle sequence를 복구한다
- **WHEN** working set에 `cycle:10` snapshot이 영속된 상태에서 observer가 restart하고 engine clock도 같은 timestamp에 머문다
- **THEN** observer는 working set maximum을 복구해 다음 fallback을 `cycle:11` 이상으로 발급하며 1부터 재시작해 freshness를 굶기지 않는다

#### Scenario: 같은 timestamp에서 fallback과 official source가 교차한다
- **WHEN** persisted `cycle:N` 뒤 같은 timestamp의 valid `quote_fetched_at`이 오거나 persisted official 뒤 같은 timestamp의 fallback이 온다
- **THEN** official은 cycle을 대체할 수 있지만 cycle은 official을 대체할 수 없고, 다른 두 official identity는 ambiguous conflict다

### Requirement: 실패한 관측은 exit-line freshness를 연장하지 않는다
시스템은 누락·invalid·non-finite·future·source-stale 가격, policy/generation 불일치 또는 journal refresh 실패를 성공 관측으로 기록해서는 안 된다 (MUST NOT). 마지막 성공 snapshot은 보존하되 freshness 시계는 연장하지 않아야 한다 (SHALL).

#### Scenario: invalid flat quote
- **WHEN** 마지막 성공 평가 뒤 invalid 또는 source-stale quote만 도착한다
- **THEN** persisted observed-at과 observation identity는 바뀌지 않고 age bound를 넘으면 line은 stale이 된다

#### Scenario: 공식 quote 시각 경계
- **WHEN** batched price 응답의 non-zero fetched-at이 post-read engine clock보다 미래이거나 15초를 초과해 오래됐다
- **THEN** 해당 symbol은 judgement·proposal·refresh에서 제외되며 정확히 15초 old인 quote만 허용된다

#### Scenario: HTTP 성공이지만 모든 quote evidence가 invalid다
- **WHEN** batched Prices 호출은 성공했지만 managed symbol의 quote가 모두 non-positive·non-finite·future 또는 source-stale이다
- **THEN** batch는 typed non-retryable evidence failure로 처리되어 추가 broker retry 없이 `QueryPrice` freshness와 exit outage clock을 성공으로 갱신하지 않는다

#### Scenario: valid sibling과 invalid sibling이 함께 있다
- **WHEN** 한 batched 응답에 유효한 managed-symbol quote와 invalid quote가 함께 있다
- **THEN** query success는 한 번 기록되지만 유효한 symbol만 judgement 대상이고 invalid sibling의 snapshot freshness는 바뀌지 않는다

#### Scenario: 뒤쪽 position 전에 quote가 만료된다
- **WHEN** batched quote가 처음에는 유효했지만 앞선 position 처리 지연으로 뒤쪽 position의 judgement 또는 record 직전 15초 use deadline을 넘는다
- **THEN** 뒤쪽 position은 record·refresh·clear·proposal·order를 수행하지 않고 다음 cycle을 기다린다

#### Scenario: wall clock rollback은 quote lease를 연장하지 않는다
- **WHEN** quote batch 뒤 wall clock이 뒤로 움직여 absolute timestamp상 아직 유효해 보이지만 process-local monotonic elapsed가 15초를 초과했거나 현재 wall time이 official fetched-at보다 앞선다
- **THEN** 해당 position은 judgement·record·refresh·clear·proposal·order를 수행하지 않으며 정확히 15초 elapsed인 경우만 허용된다

#### Scenario: fetched-at이 없는 호환 source
- **WHEN** 성공한 price batch의 quote가 zero fetched-at을 제공한다
- **THEN** 시스템은 post-read engine clock과 durable working-set maximum 다음의 persisted source `cycle:<sequence>`를 사용하되 non-zero invalid 시각을 이 fallback으로 바꾸지 않는다

#### Scenario: refresh journal error
- **WHEN** 의미가 동일한 fresh quote의 snapshot refresh transaction이 실패한다
- **THEN** exit state·event·proposal은 변경되지 않고 해당 관측은 화면 freshness의 증거가 되지 않는다

### Requirement: flat 관측은 기존 cadence와 실행 안전 경계를 보존한다
flat 관측 지원은 기존 exit quote 호출 수와 rate priority를 늘려서는 안 되며 (MUST NOT), pending proposal·re-judgement·실제 state/action 변화의 durable-record-before-submit 순서를 바꾸어서는 안 된다 (MUST NOT).

#### Scenario: 5초 cadence의 flat position
- **WHEN** 한 관리 포지션이 여러 cycle 동안 같은 가격으로 관측된다
- **THEN** 전체 managed symbol set에 대한 기존 batched Prices 호출 1건 이외의 broker 호출은 없고 local snapshot refresh만 수행된다

#### Scenario: 실제 보호선 breach
- **WHEN** flat refresh 사이에 유효 가격이 current protection을 침범한다
- **THEN** 기존 complete judgement, durable arm, submit 순서로 정확히 한 보호 proposal이 처리된다

### Requirement: 포지션별 등록 ladder 평가
exit 관측 루프는 LADDER 포지션마다 저장된 policy ID로 등록 정책을 해석하고, observer 전역 공통표로 서로 다른 활성 포지션을 재해석해서는 안 된다 (SHALL NOT).

#### Scenario: 서로 다른 활성 정책
- **WHEN** 같은 계좌의 두 활성 포지션이 각각 BALANCED와 HYBRID_50 snapshot을 가진다
- **THEN** 각 포지션은 자신의 목표·보호선·부분익절 비율로 평가된다

#### Scenario: 저장된 정책이 등록되지 않음
- **WHEN** LADDER exit state의 non-empty policy ID가 현재 registry에 없다
- **THEN** 그 포지션의 판정과 주문 제출은 보류되고 운영 경고가 기록된다

### Requirement: 기존 청산 우선순위와 단조성 보존
공통 정책 평가는 기존 baseline breach의 위험 축소 우선순위, pending take-profit cancel-first, journal arm-before-submit, baseline/high-water 단조성 규칙을 그대로 적용해야 한다 (SHALL).

#### Scenario: rung 승격과 보호선 이탈 동시 발생
- **WHEN** 한 관측에서 high-water가 새 rung/trailing 보호선을 승격시키고 현재가가 그 보호선 아래다
- **THEN** 더 높은 보호선을 먼저 기록하고 부분익절보다 잔량 전량 보호 청산을 우선한다

#### Scenario: pending 부분익절 중 보호선 이탈
- **WHEN** 부분익절 proposal이 pending인 동안 보호선이 이탈된다
- **THEN** 청산을 보류하지 않고 기존 주문을 먼저 취소한 뒤 잔량 청산 proposal을 처리한다

### Requirement: 같은 정책 안의 rung 전진은 격리 사유가 아니다

시스템은 policy identity·position·generation·entry·initial stop이 모두 일치하는 두 복구 후보에 대해, 한쪽만 rung을 활성화했다는 이유로 그 쌍을 비교 불가로 판정해서는 안 된다(SHALL NOT).
rung 미활성은 ladder 단계의 **최하위**이며, rung 미활성에서 rung n으로의 이동은 정상적인 전진으로 비교해야 한다(SHALL). ladder 정책은 rung으로, ratchet 정책은 ratchet level로 단계를 판정하며, 두 후보가 모두 rung 미활성이면 ratchet level 순위로 먼저 비교하고, 순위가 같고 그 level 이 NONE 이 아니면(RATCHET HALF_RISK 이상 — ladder 는 늘 NONE) 다음 목표(next target)를 같은 단계 안의 하위 단계로 비교해야 한다(SHALL) — 빈 다음 목표는 마지막 라인 뒤라 값이 있는 다음 목표보다 앞이다.

이 요구사항은 격리 자체를 약화해서는 안 된다(SHALL NOT). policy identity가 다르거나, 해석할 수 없는 ratchet level이거나, protection·high-water·단계가 서로 다른 방향으로 움직여 하나의 검증된 후보를 고를 수 없으면 기존대로 해당 포지션을 격리해야 한다(SHALL). 재계산 후보가 저장 후보보다 뒤쳐진 단계이면 저장 후보를 유지해야 하며 기준선을 낮춰서는 안 된다(MUST NOT).

#### Scenario: 첫 rung 활성화
- **WHEN** 저장된 canonical snapshot이 rung 미활성이고 같은 정책의 재계산 후보가 rung 0을 활성화하며 protection과 high-water도 함께 올랐다
- **THEN** 재계산 후보가 통째로 선택되고 포지션은 격리되지 않으며 판정이 계속된다

#### Scenario: rung을 잃은 재계산
- **WHEN** 저장된 후보가 rung n을 보유하고 재계산 후보가 rung 미활성으로 돌아갔다
- **THEN** 저장된 후보가 유지되고 기준선이 낮아지지 않는다

#### Scenario: 여전히 엇갈리는 축
- **WHEN** 재계산 후보의 rung은 더 높은데 protection은 저장 후보보다 낮다
- **THEN** 하나의 후보를 고르지 않고 해당 포지션을 격리한다

#### Scenario: 정책이 다른 두 후보
- **WHEN** 두 후보의 policy identity·entry·initial stop 중 하나라도 다르다
- **THEN** rung 상태와 무관하게 정체성 불일치로 거부한다

#### Scenario: 해석할 수 없는 ratchet level
- **WHEN** 두 후보가 모두 rung 미활성이고 한쪽의 ratchet level이 알려진 순위에 없다
- **THEN** 기존대로 정체성 불일치로 거부한다

#### Scenario: 판정이 멈추지 않는다
- **WHEN** 관리 중인 ladder 포지션이 첫 익절선을 넘는다
- **THEN** 그 포지션은 이후 관측 주기에서도 계속 판정 대상이며 손절 평가가 유지된다

### Requirement: 격리는 그것을 내린 판정자가 바뀌면 한 번 다시 판정된다

격리 행에는 그 판정을 내린 **복구 선택기의 개정**을 기록해야 한다(SHALL).

복구 선택기가 내린 사유(`ambiguous_recovery`)의 활성 격리이고 기록된 개정이 현재 빌드의 개정보다 **낮으면**, 시스템은 그 세대를
판정 대상에서 제외해서는 안 되며(SHALL NOT), 재판정은 그 개정에서 **최대 한 번** 시도된다(SHALL). 그 포지션의 가격을 쓸 수 없는 주기에는 시도를 미룬다. 개정이 기록되지 않은 격리(이 요구사항 이전에
기록된 행)는 가장 낮은 개정으로 취급한다(SHALL). 재판정 기회는 그 포지션의 가격을 얻은 주기에 격리 행을 현재 개정으로 각인하는
순간 소진되며(SHALL), 그 주기의 판정이 복구 선택에 닿기 전에 끝나도 다시 주어지지 않는다 — 격리는 그대로 남고, 해제는 운영자 확인이나
다음 선택기 개정의 시도뿐이다(보수 방향).

기록된 개정이 현재 빌드보다 **높은** 격리는 재판정해서는 안 된다(SHALL NOT) — 롤백한 옛 빌드가 새 선택기가 거부한 것을
받아들여 격리를 풀어서도, 개정이 다른 엔진들이 같은 행을 번갈아 고쳐 써서도 안 된다. 사유가 `ambiguous_recovery` 가 아닌 격리
(예: 선택기를 거치기 전에 정해지는 `stored_snapshot_corrupt` · `legacy_policy_identity_unknown`)는 기록된 개정과 무관하게
재판정해서는 안 되며(SHALL NOT), 그 해제는 운영자 확인뿐이어야 한다(SHALL).

재판정이 검증된 후보 하나를 선택하면 그 격리를 자동 해제하고, 해제 원인이 사람이나
계좌 권위가 아니라 **선택기 개정**임을 원장에서 구별할 수 있어야 한다(SHALL). 해제와
판정 기록은 하나의 원자적 단위여야 한다(SHALL) — 격리는 풀렸는데 판정은 기록되지 않은
상태가 남아서는 안 된다(SHALL NOT).

재판정이 여전히 안전한 후보 하나를 고르지 못하면 기존 격리는 활성으로 남아야 하며(SHALL), 같은 세대에 활성 격리가 있는 한
새 격리 행을 열지 않는다(그 행은 재판정을 시도할 때 이미 현재 개정으로 각인되어 있다). 각인과 판정 사이에 운영자가 격리를 해제했다면
거부는 새 격리를 연다(보수 방향). 같은 개정이 같은 세대를 두 번 재판정해서는
안 된다(SHALL NOT).

이 요구사항은 격리의 판정 기준을 약화해서는 안 된다(SHALL NOT). 재판정은 격리를
만든 것과 동일한 복구 선택을 수행하며, policy identity 불일치·해석 불가능한 단계·
서로 다른 방향으로 움직인 축은 그대로 격리 사유로 남는다. 재판정이 거부로 끝나는 경로는
어떤 주문도 준비해서는 안 된다(SHALL NOT).

선택기 개정이 같은 격리의 해제는 운영자 확인뿐이라는 기존 경로를 그대로 유지한다(SHALL).

#### Scenario: 결함을 고친 빌드가 그 결함이 만든 격리를 만난다
- **WHEN** 선택기 사유의 활성 격리에 기록된 선택기 개정이 현재 빌드의 개정보다 낮고, 재판정이 검증된 후보 하나를 선택한다
- **THEN** 격리는 선택기 개정을 원인으로 자동 해제되고, 같은 트랜잭션에서 판정이 기록되며, 그 포지션은 이후 관측에서 손절을 포함해 정상 판정된다

#### Scenario: 개정 기록이 없는 과거 격리
- **WHEN** 선택기 개정이 기록되지 않은 선택기 사유의 활성 격리를 가진 포지션이 관측된다
- **THEN** 가장 낮은 개정으로 취급해 한 번 재판정한다

#### Scenario: 롤백한 빌드가 더 새 선택기의 격리를 만난다
- **WHEN** 활성 격리에 기록된 선택기 개정이 현재 빌드의 개정보다 높다
- **THEN** 그 세대는 재판정되지 않고 판정 대상에서 제외되며, 격리는 풀리지 않는다

#### Scenario: 선택기를 거치지 않은 사유의 격리
- **WHEN** 사유가 `ambiguous_recovery` 가 아닌 활성 격리(예: `stored_snapshot_corrupt`)가 기록된 개정과 무관하게 관측된다
- **THEN** 재판정하지 않고 판정 대상에서 제외하며, 해제는 운영자 확인만 남는다

#### Scenario: 원인이 아직 남아 있다
- **WHEN** 개정이 낮은 격리를 재판정했는데 여전히 안전한 후보 하나를 고를 수 없다
- **THEN** 기존 격리 행은 현재 개정으로 각인된 채 활성으로 남고(새 행 없음), 어떤 주문도 준비되지 않는다

#### Scenario: 재판정 시도가 복구 선택 전에 끝난다
- **WHEN** 개정이 낮은 격리 행을 가격을 얻은 주기에 현재 개정으로 각인했는데, 그 주기의 판정이 복구 선택에 닿기 전에 끝난다(오류 · 거절 알림 · 시세 사용 기한 만료 · 대기 중 발의 등 이유 무관)
- **THEN** 격리는 활성으로 남고, 다음 주기부터는 같은 개정의 격리로 취급되어 다시 재판정되지 않는다

#### Scenario: 같은 개정은 두 번 시도하지 않는다
- **WHEN** 현재 개정으로 기록된 활성 격리를 가진 포지션이 다음 관측 주기에 다시 나타난다
- **THEN** 그 세대는 재판정되지 않고 지금과 같이 판정 대상에서 제외되며, 해제는 운영자 확인만 남는다

#### Scenario: 해제만 되고 판정이 실패한다
- **WHEN** 재판정 트랜잭션이 격리 해제 이후에 실패한다
- **THEN** 해제와 판정이 함께 취소되고 격리는 활성 상태로 남는다

### Requirement: 손절가는 평균단가 변화를 따라 내려가서는 안 된다

**자동 경로**(판정 · 관측 갱신 · 복구)는 추가 매수로 평균단가가 낮아졌다는 이유로 유효 손절가를 낮추어서는 안 된다(SHALL NOT).

**운영자 재편입(`positionpolicy.ActionReadopt` → reset)은 이 요구 밖이다.** 그것은 이전 기준선과 비교하지 않고
손절을 새 관측의 합성 손절로 다시 세우는 — 따라서 낮출 수 있는 — 명시적 사람 행위다. 그 하향에 승인 · audit를
물릴지는 이 요구가 정하지 않는다.

이것은 누락이 아니라 결정이다. 평균단가가 내려간 포지션의 고정 손절가는 평균단가
기준으로 **더 가까우며**, 그 상태의 주당 위험은 의도한 값보다 **작다**. 손절을 평균단가
기준으로 다시 계산하면 손절가가 **내려가고** 위험이 **커진다** — 안전 불변식 §6이
금지하는 방향이다.

#### Scenario: 평균단가가 내려가도 손절은 따라 내려가지 않는다
- **WHEN** 추가 매수로 평균단가가 낮아져 평균단가 기반 손절가가 기존 손절가보다 낮게 산출된다
- **THEN** 자동 경로의 유효 손절가는 평균단가 하락으로 인해 낮아지지 않는다

#### Scenario: 운영자 재편입은 이 요구 밖이다
- **WHEN** 운영자가 재편입을 실행해 보호 기준이 새 관측으로 다시 세워진다
- **THEN** 이 요구는 새 유효 손절가가 이전 값보다 낮은지를 판정하지 않는다

### Requirement: 관측 두절은 보유 포지션 단위로도 판정한다

관측 주기가 보유 포지션 목록을 읽었을 때, exit 정책 대상인 보유 포지션 중 그 주기에 판정에 닿지 못한 것은 원인과 무관하게(가격 읽기 응답에 없거나 쓸 수 없는 시세, 앞 포지션을 처리하는 동안 사용 임대가 끝난 시세, 판정 목록을 만드는 단계에서 빠진 경우) 포지션 단위로 기록되어야 한다(SHALL — 조용히 건너뛰어서는 안 된다). 미관측이 시작되고 끝날 때 각각 **일반 등급**의 구조화 기록이 운영 로그에 남아야 하고(SHALL — 임계 아래의 미관측은 경보가 아니다), 주기 결과에 미관측 포지션 수가 실려야 한다(SHALL). 경과 시간은 벽시계가 아니라 단조 시계로 재야 한다(SHALL — 벽시계 조정이 창을 늘려서는 안 된다). 한 포지션이 **마지막으로 판정에 닿은 뒤**(한 번도 닿지 않았으면 처음 보유 대상으로 보인 뒤) 계정 두절과 같은 staleness 임계(기본 60초) 이상 판정에 닿지 못하면, 계정 두절과 같은 critical 알림을 그 포지션을 명명하는 **미관측 연속 단위의 key** 로 한 번 적재해야 하고(SHALL), 신규 진입의 자동 강화는 「관측 경로와 fail-safe」 가 두절에 요구하는 것과 같아야 한다(SHALL — 사람이 완화한다). 강화의 원장 기록은 그 자리에서 해야 하고(SHALL), 강화의 공지는 원장에 적재만 하고 전송을 기다려서는 안 된다(SHALL NOT — 다음 주기의 손절 판정을 늦추지 않는다). 같은 미관측 연속에서 한 번 강화된 뒤 사람이 완화했으면 그 연속에서 다시 강화해서는 안 된다(SHALL NOT). 강화는 커밋됐는데 공지 적재가 실패했으면 전이를 다시 하지 않고 같은 전이의 공지 적재를 재시도해야 한다(SHALL). 임계 판정·알림·강화는 그 주기의 모든 포지션 판정이 끝난 **뒤에** 해야 하며(SHALL), 알림은 알림기의 critical 기록 단일 입구로 원장에 적재만 하고 관측 루프에서 전송을 기다려서는 안 된다(SHALL NOT — 뒤 포지션의 손절 판정을 늦추지 않는다). 이 요구가 더하는 알림·공지·로그는 계좌 식별 정보를 실어서는 안 된다(SHALL NOT). 적재가 실패하면 진입을 원장 적재와 독립으로 잠가야 하고(SHALL — 해제 세대는 기록 오류가 돌아온 순간 뒤에 읽는다) 관측 루프와 청산은 멈추어서는 안 된다(SHALL NOT). 그 포지션이 다시 판정에 닿으면 연속은 끝나야 하고(SHALL), 보유 대상에서 사라진 포지션과 exit 정책이 완료된 포지션의 기록은 경보 없이 정리되어야 한다(SHALL). 보유 종목이 하나도 응답하지 않은 주기에는 포지션 단위 계수·경보를 하지 않고(SHALL NOT — 계정 단위 두절이 그 사실을 다룬다) 기록도 지우지 않아야 한다(SHALL — 그 시간은 다음 판정 주기의 경과에 든다). 이 판정은 새 브로커 호출을 더해서는 안 되며(SHALL NOT), 판정·기준선·워터마크·발의·주문과 계정 단위 두절 사다리의 동작을 바꿔서는 안 된다(SHALL NOT).

#### Scenario: 일부 종목만 계속 응답하지 않는다
- **WHEN** 보유 2종목 중 1종목만 가격 읽기에 응답하지 않는 상태가 그 포지션의 마지막 판정 뒤 60초 이상 이어지면
- **THEN** 응답한 종목은 매 주기 정상 판정되고, 응답하지 않은 포지션을 명명한 critical 알림이 그 연속의 key 로 한 번 적재된다

#### Scenario: 양보와 전 종목 실패도 시간에 든다
- **WHEN** 한 포지션이 판정된 뒤 체결 감지 양보나 전 종목 미응답 주기가 이어지다가 그 포지션만 응답하지 않는 주기가 오면
- **THEN** 그 포지션의 임계는 마지막 판정 시각부터 재어지며, 양보·실패 주기의 시간이 포함된다

#### Scenario: 임계 아래의 미응답은 경보가 아니다
- **WHEN** 한 포지션이 마지막 판정 뒤 임계(기본 60초)에 이르기 전에 한 주기 판정에 닿지 못하고 다음 주기에 판정되면
- **THEN** 알림은 적재되지 않고, 연속의 시작과 끝이 일반 등급의 구조화 기록으로 남는다

#### Scenario: 판정 목록에서 빠진 보유 포지션
- **WHEN** 보유 포지션의 exit state 를 여는 일이 매 주기 실패해 그 포지션이 판정 목록에 들지 못하면
- **THEN** 그 포지션도 미관측으로 세어져 임계 뒤 알림이 적재된다

#### Scenario: 알림 전송이 막혀도 뒤 포지션의 판정은 늦어지지 않는다
- **WHEN** 알림 전송이 막힌 상태에서 한 포지션이 임계를 넘고 같은 주기에 다른 포지션이 손절 조건에 들면
- **THEN** 다른 포지션의 판정·제출은 알림 적재보다 먼저 끝나고, 알림은 전송을 기다리지 않고 적재된다

#### Scenario: 전 종목 미응답은 계정 사다리를 탄다
- **WHEN** 한 주기에 보유 종목이 하나도 응답하지 않으면
- **THEN** 계정 단위 두절 시계와 알림이 오늘과 같이 동작하고 포지션 단위 알림은 그 주기에 적재되지 않는다

#### Scenario: 미관측 중 보유가 끝난다
- **WHEN** 판정에 닿지 못하던 포지션이 보유 대상에서 사라지면
- **THEN** 그 포지션의 기록은 정리되고 알림은 적재되지 않는다

#### Scenario: 완료된 exit 정책의 보유 포지션은 세지 않는다
- **WHEN** 보유 중인 포지션의 exit 정책이 이미 완료되어 판정 목록에 들지 않으면
- **THEN** 그 포지션은 미관측으로 세어지지 않고 알림도 적재되지 않는다

#### Scenario: 강화 공지는 다음 주기를 늦추지 않는다
- **WHEN** 포지션 단위 두절로 모드가 강화되고 알림 전송이 막혀 있으면
- **THEN** 강화는 원장에 기록되고 공지는 적재만 되며, 다음 관측 주기의 손절 판정은 지연 없이 진행된다

#### Scenario: 새 알림과 로그에는 계좌 정보가 없다
- **WHEN** 포지션 단위 미관측의 로그·알림·강화 공지가 만들어지면
- **THEN** 그 어디에도 계좌 식별 정보가 실리지 않는다

#### Scenario: 커밋된 강화의 공지 적재가 실패한다
- **WHEN** 모드 강화는 원장에 커밋됐는데 그 공지의 적재가 실패하면
- **THEN** 강화는 다시 하지 않고, 저장소가 복구된 뒤 같은 전이의 공지가 정확히 한 번 적재된다

### Requirement: 보호 청산의 길 치우기는 엔진 귀속 주문만 다룬다

보호 청산이 충돌 주문을 치울 때 그 대상은 엔진에 귀속되는 주문으로 한정해야 한다(SHALL).

엔진에 귀속되는 주문은 엔진의 원장이 이 계좌·시장·종목에서 접수가 확정된 주문으로 기록하고 그 소유 intent가 유일한
주문이다. 엔진에 귀속되지 않는 주문을 이 경로에서 취소해서는 안 된다(SHALL NOT — 다른 포지션이나 사람의 보호 주문을
치울 수 있다).

> **4판(2026-09-27)**: 3판의 「엔진이 내지 않은 주문도 본다」 는 **사용자 결정 대기**로 뺐다(design D−2.4).
> 사람이 넣은 외부 주문의 취소는 이 요구가 다루지 않는다.
>
> **5판(2026-11-25, a197)**: 사람이 넣은 외부 매수의 취소는 별도 요구 「브로커가 반대 미체결을 이유로 보호 손절을 거절하면 외부 매수 미체결을 취소할 수 있다」 가 다룬다. 그 단계는 이 요구의 길 치우기가 아니며, 이 요구의 대상 한정과 금지는 길 치우기 경로에 대해 그대로다.

이 요구의 대상은 다음으로 한정한다(SHALL):

- 보호 청산이 길 치우기를 수행하는 경로에서만 — 이 요구는 그 경로가 열리는 조건을 바꾸지 않는다(SHALL NOT)
- 같은 계좌·시장·종목
- 취소만. 이 경로에서 신규 주문이나 정정을 내서는 안 된다(SHALL NOT — 치우기는 노출을 늘리지 않는다)

치우기가 하나라도 확정 취소에 실패하면 보호 청산을 제출해서는 안 된다(SHALL NOT — 종전 규칙과 같다).

이 요구는 익절 청산에도 같은 방식으로 적용된다(SHALL).

**이 요구는 손절 경로에 브로커 조회를 더하지 않는다**(SHALL NOT — 대상 목록은 원장에서 온다). 외부 반대 매수 치우기의 미체결 조회는 이 요구의 경로가 아니다 — 그 조회는 보호 손절이 브로커에서 반대 미체결을 이유로 확정 거절된 뒤, 그 관측 주기의 모든 판정·제출·해제가 끝난 다음에만 일어나며 손절의 첫 제출 앞에 오지 않는다(「브로커가 반대 미체결을 이유로 보호 손절을 거절하면 외부 매수 미체결을 취소할 수 있다」). 보호 손절이 브로커에서 확정 거절(`dispatch_rejected_by_broker`)된 뒤의 매도가능 판독도 이 요구의 경로가 아니다 — 그 판독은 같은 관측 주기의 모든 판정·제출이 끝난 다음에만 일어나며 손절의 첫 제출 앞에 오지 않고, 그 값은 다음 주기 손절 수량을 줄이기만 하며 늦추거나 막지 않는다(「브로커가 확정 거절한 보호 손절은 다음 주기에 매도가능 수량을 넘지 않게 다시 낸다」).

**주문이 살아 있을 수 있는 발의는 치우기가 비워서는 안 된다**(SHALL NOT). 치우기가 무장된 발의를 해제하기 전에 그 발의 intent의 attempt 중 하나라도 주문이 존재할 수 있는 상태(기록·전송 시작·접수·모호·판정 불능 park)이면 해제하지 않고 치우기를 완료되지 않은 것으로 판정해야 한다(SHALL) — 그 주기에 보호 청산은 제출되지 않는다. 이 상태는 운영자 해소나 종결 증거로만 풀려야 한다(SHALL).

**park된 attempt가 무장한 발의는 치우기 자격과 무관하게 알려져야 한다**(SHALL). 무장된 발의를 가진 포지션이 판정될 때 그 발의 intent의 attempt 중 판정 불능으로 park된 것이 있으면, 그 attempt를 원인으로 명명한 critical 알림을 포지션 단위 key로 한 번 보고해야 한다(SHALL — 무장된 발의가 손절 자신이어서 평가가 새 발의를 억제하는 경우에도; 손절 즉시성은 사람에게 에스컬레이션된 이 상태에서만, 알림과 함께만 양보한다). 이 판정은 평가·억제·치우기의 순서와 결과를 바꾸어서는 안 된다(SHALL NOT).

**매도 주문의 취소 접수는 치움의 증거가 아니다**(SHALL NOT). 치우기가 매도 주문을 취소했다면 그 주문이 원장의 미체결 목록에서 종결 증거(종결 체결 스냅숏)로 빠지기 전에는 치우기를 완료로 판정해서는 안 되고(SHALL NOT) 보호 청산을 제출해서는 안 된다(SHALL NOT). 엔진의 취소가 이미 접수 확정된 주문은 종결 증거를 기다리는 동안 다시 취소해서는 안 된다(SHALL NOT). 무장된 발의의 해제는 그 발의 intent의 접수 확정 주문이 **모두 그 주문 번호로** 종결 증거를 가질 때만 해야 한다(SHALL — 소유가 모호해 미체결 목록에서 빠진 주문을 "없음"으로 읽지 않는다). 매수 주문의 취소는 종전대로 취소 접수로 치운다(SHALL — 초과 매도 방향이 아니다).

> **6판(2026-12-04, a221)**: 「종결 증거가 들어오기 전에는 치움이 아니다」는 그대로다. 같은 관측 주기 안에 그 종결 증거가 이미 원장에 들어와 있으면 그 주기에 원장을 다시 읽어 치움을 확인하고 새로 읽은 상태로 한 번 다시 판정한다 — 「같은 관측 주기에 종결 증거가 들어온 매도 취소는 그 주기에 한 번 다시 판정된다」.
>
> **7판(2026-12-04, a225)**: 확정 거절된 보호 손절 뒤의 주기 끝 매도가능 판독은 이 요구의 길 치우기 경로가 아니다(이 요구의 「손절 경로에 브로커 조회를 더하지 않는다」 문단). 이 요구의 대상 한정 · 금지 · 순서는 그대로다.

**같은 종목에 미종결 attempt가 있으면 치우기는 완료가 아니다**(SHALL). 발의 자신의 intent가 아니어도 같은 종목에 기록·전송 시작·접수·모호 상태의 attempt가 있으면 치우기를 완료로 판정해서는 안 된다(SHALL NOT — 주문 경로가 어차피 그 제출을 거절하며, 완료로 판정하면 무장·해제가 주기마다 반복되고 지연 타이머가 매번 지워진다). 이 판정은 주문 경로가 쓰는 같은 판정 함수로 해야 한다(SHALL — 판정을 둘로 두지 않는다).

**이 요구가 더하는 critical 알림은 원장에 적재만 하고 관측 루프에서 전송해서는 안 된다**(SHALL NOT — 전송은 기존 전달 실행자가 한다; 전달이 막혀도 다른 포지션의 판정이 늦어지지 않는다). 그 기록은 알림기의 critical 기록 단일 입구를 거쳐야 한다(SHALL). 그 알림의 key는 **에피소드 신원**을 담아야 한다(SHALL — park 원인은 park된 attempt, 연속 실패는 연속이 시작될 때 만든 연속 식별자); 에피소드 신원은 원장의 사실에 결속되고 유한해야 한다(SHALL). 적재가 실패하면 진입을 원장 적재와 독립으로 잠가야 하며(SHALL — 해제 세대는 기록 오류가 돌아온 순간 뒤에 읽는다) 관측 루프와 청산은 멈추어서는 안 된다(SHALL NOT).

**매도 취소의 종결 증거를 기다리는 동안 시간 경과로 발의를 해제하거나 보호 청산을 제출해서는 안 된다**(SHALL NOT — 이 기다림에는 시간 상한이 없으며, 기존 지연 경보와 연속 실패 경보가 그것을 드러낸다). 종결 증거는 그 주문의 종결 체결 기록뿐이다(SHALL — 체결 감지가 멈춘 동안에는 어떤 해제도 초과 매도를 배제할 수 없으므로 보류가 불변식의 집행이다; 사람 경로는 체결 감지의 수리다). 이 보류 중에 나가는 지연 경보와 연속 실패 경보는 체결 감지 상태 확인과 복구 절차를 본문에 명시해야 한다(SHALL). 판정에 닿은 포지션에서 엔진의 매도 주문에 대한 엔진 취소가 접수 확정된 뒤 청산 지연 한계 이상 그 주문의 종결 체결 기록이 없으면, 체결 감지의 건강 여부와 무관하게 그 취소를 에피소드로 하는 key로 critical 알림을 한 번 기록해야 한다(SHALL — 건강한 감지에서도 비종결 증거가 이어지는 보류가 침묵해서는 안 된다).

**취소할 수 없는 주문이 보호 청산을 무한히 보류시켜서는 안 된다.**

치우기가 같은 포지션에서 연속으로 실패하면 그 사실은 **기존 지연 경보와 별도의 더 이른 트리거로** 보고되어야 한다(SHALL —
종전에는 지연 한계에 이를 때까지 침묵했다). 이 트리거는 기존 지연 타이머의 시작·해제·한계·중복 방지를 바꾸어서는 안 된다
(SHALL NOT) — 따라서 기존 지연 경보와 **다른 알림 key** 를 써야 하고(SHALL), 기존 경보의 중복 방지 상태를 건드려서는 안 된다
(SHALL NOT).

다만 실패 횟수를 근거로 치우지 못한 충돌 위에 보호 청산을 **제출해서는 안 된다**
(SHALL NOT — 그 제출은 초과 매도 방향이며, 바꾸는 것은 침묵의 길이지 규칙이 아니다).

시장가 주문처럼 **가격이 비어 있는 주문**은 치우기 실패로 취급해서는 안 된다
(SHALL NOT — 가격은 취소 요청의 식별에 쓰이지 않으므로, 그것을 실패로 읽으면 취소
가능한 주문이 보호 청산을 영구 보류시킨다).

**엔진이 낸 취소가 아직 전송·인수 단계인 주문은 새 트리거의 연속 실패 계수에서 제외해야 한다**(SHALL — 그것은 치우지 못하는
중이 아니라 치우는 중이다). 제외 판정은 엔진의 원장에 그 주문을 대상으로 한 취소 attempt가 기록·전송 시작·인수 상태로 있는지로
해야 한다(SHALL). **모호(IN_DOUBT)로 남은 취소는 제외해서는 안 된다**(SHALL NOT — 세션 중에는 풀리지 않으므로 제외하면 새 트리거가
세션 내내 꺼진다).
그 주기에 치우지 못한 주문이 **모두** 그 경우일 때만 계수를 늘리지 않아야 하며(SHALL), 이 제외를 기존 지연 타이머에 적용해서는
안 된다(SHALL NOT — 지연 경보를 약화하지 않는다).

#### Scenario: 엔진이 낸 반대 방향 주문이 손절을 막고 있다
- **WHEN** 엔진이 낸 미체결 매수 주문이 있는 종목에서 보호 청산이 발의되면
- **THEN** 치우기가 그 주문을 취소하고, 취소가 확정된 뒤 보호 청산이 제출된다

#### Scenario: 사람이 넣은 반대 방향 주문은 치우지 않는다
- **WHEN** 엔진에 귀속되지 않는 미체결 주문이 그 종목에 있으면
- **THEN** 치우기는 그 주문을 취소하지 않는다

#### Scenario: 치우기가 실패하면 제출하지 않는다
- **WHEN** 충돌 주문의 취소가 확정되지 않으면
- **THEN** 보호 청산은 제출되지 않고 그 사실이 보고된다

#### Scenario: 치우기는 노출을 늘리지 않는다
- **WHEN** 치우기가 수행되면
- **THEN** 그 경로에서 나가는 mutation은 취소뿐이며 신규 주문도 정정도 발생하지 않는다

#### Scenario: 손절 경로에 새 브로커 왕복이 없다
- **WHEN** 보호 청산이 길 치우기를 수행한다
- **THEN** 그 경로에서 새로 나가는 브로커 조회는 0건이다

#### Scenario: 가격 없는 시장가 주문은 치우기 실패가 아니다
- **WHEN** 치울 대상 주문에 가격이 비어 있으면
- **THEN** 정상적으로 취소 대상이 되고 치우기 실패로 판정되지 않는다

#### Scenario: 엔진의 취소가 전송·인수 단계인 주문은 새 계수에서 빠진다
- **WHEN** 그 주기에 치우지 못한 주문이 모두 엔진이 낸 취소(기록·전송 시작·인수 상태)의 대상이면
- **THEN** 보호 청산은 그 주기에 제출되지 않고 새 트리거의 연속 실패 계수는 늘지 않으며, 기존 지연 타이머는 종전대로 흐른다

#### Scenario: 치우기가 연속으로 실패한다
- **WHEN** 같은 포지션의 치우기가 연속으로 실패하면
- **THEN** 기존 지연 경보와 별도로 이른 경보가 보고되고, 그럼에도 보호 청산이 자동으로 제출되지는 않는다

#### Scenario: 모호로 남은 취소는 새 계수에서 빠지지 않는다
- **WHEN** 치우지 못한 주문의 엔진 취소가 모호(IN_DOUBT)로 남아 있으면
- **THEN** 새 트리거의 연속 실패 계수는 늘어난다

#### Scenario: park된 익절 위에 손절을 얹지 않는다
- **WHEN** 무장된 익절 발의의 attempt가 판정 불능으로 park된 종목에서 손절 조건이 성립하면
- **THEN** 치우기는 그 발의를 비우지 않고 보호 청산은 제출되지 않으며, 그 park된 attempt를 원인으로 명명한 critical 알림이 보고된다

#### Scenario: park된 손절 발의가 알려진다
- **WHEN** 무장된 발의가 손절 자신이고 그 attempt가 판정 불능으로 park된 포지션에서 손절 조건이 다시 성립하면
- **THEN** 평가는 새 발의를 억제한 채로 두고, 그 park된 attempt를 원인으로 명명한 critical 알림이 포지션 key로 한 번 적재된다

#### Scenario: 취소 접수 뒤 종결 증거 전에는 손절을 내지 않는다
- **WHEN** 치우기가 무장된 익절 매도를 취소해 취소가 접수 확정됐지만 그 주문의 종결 체결 스냅숏이 아직 없으면
- **THEN** 그 주기에 발의는 해제되지 않고 보호 청산은 제출되지 않으며, 같은 주문을 다시 취소하지 않는다; 종결 스냅숏이 기록된 뒤 처음 그 포지션을 판정하는 주기(같은 주기 안의 재판정 포함 — 「같은 관측 주기에 종결 증거가 들어온 매도 취소는 그 주기에 한 번 다시 판정된다」)에 발의가 해제되고 손절이 제출된다

#### Scenario: 소유가 모호한 접수 주문은 치운 것이 아니다
- **WHEN** 무장된 발의 intent의 접수 확정 주문이 소유 모호로 미체결 목록에 나오지 않고 종결 증거도 없으면
- **THEN** 발의는 해제되지 않고 보호 청산은 제출되지 않는다

#### Scenario: 다른 intent의 미종결 attempt 위에서 반복하지 않는다
- **WHEN** 무장된 발의가 없는 포지션에서 손절 조건이 성립하고 같은 종목에 다른 intent의 모호 attempt가 있으면
- **THEN** 치우기는 완료가 아니어서 발의가 무장되지 않고, 지연 타이머는 지워지지 않아 기존 지연 경보가 한계에서 발송된다

#### Scenario: 같은 에피소드의 알림은 재시작 뒤에도 한 기록이다
- **WHEN** park 원인 알림이 전달된 뒤 엔진이 재시작되고 같은 attempt가 여전히 park 상태이면
- **THEN** 같은 key의 기록이 재사용되어 다시 전송되지 않고, 다른 attempt가 park되면 새 기록이 적재된다

#### Scenario: 알림 적재가 실패한다
- **WHEN** 이 요구의 critical 알림을 원장에 적재하지 못하면
- **THEN** 진입이 잠기고 관측 루프는 계속 돌며 청산은 영향받지 않는다

#### Scenario: 종결 증거가 오지 않는다
- **WHEN** 취소가 접수 확정된 매도의 종결 체결 스냅숏이 오래도록 기록되지 않으면
- **THEN** 발의는 해제되지 않고 보호 청산은 제출되지 않으며, 기존 지연 경보와 연속 실패 경보가 발송된다

#### Scenario: 감지는 건강한데 취소된 매도의 종결 증거가 오지 않는다
- **WHEN** 취소가 접수 확정된 매도의 브로커 기록이 체결 감지 주기마다 정상으로 읽히지만 종결을 증명하지 못해 청산 지연 한계를 넘기면
- **THEN** 발의는 해제되지 않고 보호 청산은 제출되지 않으며, 그 취소를 명명한 critical 알림이 한 번 기록된다

### Requirement: 엔진이 낸 청산 주문은 운영 로그에 계좌 정보를 더하지 않는 줄을 남긴다

exit 관측 루프가 청산 주문을 제출한 결과 — 브로커 확정, 결과 미상, 브로커 거부, 브로커에 닿기 전의 거절 — 는 운영 로그에 구조화된 줄로 남아야 한다 (SHALL).
같은 포지션에서 같은 거절이 연속한 주기마다 반복되면 그 거절은 결과가 바뀌거나 반복이 끊길 때까지 한 줄로 남아야 하며 (SHALL — 막힌 손절이 5초마다 같은 줄을 쓰지 않는다), 반복이 끊긴 뒤 다시 난 같은 거절은 새 줄로 남아야 한다 (SHALL).
확정되었거나 결과 미상이지만 브로커 주문 번호가 있는 청산 주문은 관측 주기마다 원장의 체결 기록을 그 주문의 정규 신원(계좌·시장·거래일·종목·방향·주문 번호)으로 읽어, 누적 체결 수량이 마지막으로 쓴 값보다 크면 체결 줄을, 늘지 않은 채 종결되었으면 종결 줄을 남겨야 한다 (SHALL).
체결 따라가기는 정해진 수명(24시간) 안에 종결 기록이 오지 않으면 그 사실을 한 줄로 남기고 끝나야 한다 (SHALL).
주문 번호만으로 체결 기록을 읽어 다른 주문의 기록을 그 주문의 체결로 남겨서는 안 된다 (SHALL NOT — 브로커 주문 번호는 재사용된다).
이 줄들은 청산 주문 줄만 받는 전용 로거로만 나가야 하며 (SHALL), 관측자의 다른 줄을 함께 내보내는 로거를 켜서 이 줄을 얻어서는 안 된다 (SHALL NOT).
줄의 필드는 정해진 목록(종목·시장·매도 방향·주문 유형·수량·지정가·청산 액션과 단계·관측가·기준선·intent·포지션·attempt·주문 번호·결과 상태와 사유 코드·누적 체결 수량과 평균가·종결 여부)만이어야 하며 (SHALL), 계좌 참조·잔고·토큰·오류 원문·브로커 응답 본문을 실어서는 안 된다 (SHALL NOT).
줄 쓰기와 체결 기록 읽기는 그 주기의 모든 판정·제출·해제 뒤에 해야 하며 (SHALL), 브로커 호출을 더해서는 안 된다 (SHALL NOT).
제출 경로는 줄을 지연 실행(defer)으로 내서는 안 되고 (SHALL NOT — 다른 패닉을 삼켜 성공처럼 보이게 한다), 줄 쓰기의 실패나 패닉이 제출·해제·반환값·관측 루프를 바꾸어서는 안 된다 (SHALL NOT — 손절 즉시성).
전용 로거가 없으면 관측자의 동작·출력·원장 읽기는 이 요구 이전과 같아야 한다 (SHALL).
판정·기준선·발의·주문·해제·취소의 동작은 바뀌어서는 안 된다 (SHALL NOT).
체결 따라가기는 메모리에 있으므로 재시작 전에 확정된 주문의 체결 줄과, 주문 번호 없이 결과 미상으로 끝난 주문의 체결 줄은 남지 않을 수 있다 — 그 사실의 정본은 원장이다.

#### Scenario: 손절 주문이 확정되고 전량 체결된다
- **WHEN** 기준선 이탈로 청산 매도가 제출되어 브로커가 확정하고, 이후 원장에 그 주문의 전량 체결이 기록된다
- **THEN** 운영 로그에 확정 줄 하나와 체결 줄 하나가 남고, 두 줄 모두 종목·수량·지정가·액션·주문 번호를 담는다

#### Scenario: 청산 주문이 한 주도 체결되지 않고 끝난다
- **WHEN** 확정된 청산 매도가 체결 없이 취소·만료로 종결된다
- **THEN** 종결 줄 하나가 체결 수량 0 과 종결 상태로 남는다

#### Scenario: 다른 날 같은 주문 번호의 기록이 있다
- **WHEN** 원장에 이전 거래일의 같은 브로커 주문 번호로 종결된 체결 기록이 있고 오늘의 청산 주문은 아직 체결되지 않았다
- **THEN** 체결 줄은 남지 않고 오늘 주문의 따라가기는 계속된다

#### Scenario: 브로커가 청산 주문을 거부한다
- **WHEN** 청산 매도가 브로커 거부로 끝나고, 해제된 발의가 이어지는 주기에도 같은 거부로 끝난다
- **THEN** 거부 줄은 결과 상태와 사유 코드로 한 번만 남고, 발의는 종전대로 해제되어 다시 발의된다

#### Scenario: 회복 뒤 다시 이탈해 같은 거절이 난다
- **WHEN** 거부된 손절의 가격이 기준선 위로 회복되어 발의가 없는 주기가 지난 뒤, 다시 이탈해 같은 거부로 끝난다
- **THEN** 두 번째 거부도 새 거부 줄로 남는다

#### Scenario: a129 의 줄에는 계좌 정보가 없다
- **WHEN** 계좌 참조·브로커 결과 상세·브로커 응답 본문·사유 문자열·체결 기록에 계좌 번호가 들어 있는 상태로 청산 주문 줄이 만들어진다
- **THEN** 이 요구가 더하는 어느 줄에도 그 계좌 번호가 나타나지 않는다

#### Scenario: 로거가 패닉해도 청산은 진행된다
- **WHEN** 전용 로거의 쓰기 대상이 패닉하는 상태에서 청산 매도가 제출된다
- **THEN** 제출은 종전과 같은 결과를 돌려주고, 거부된 발의의 해제도 끝나며, 다음 관측 주기가 돈다

#### Scenario: 제출 경로의 다른 패닉은 삼키지 않는다
- **WHEN** 전용 로거가 있는 상태에서 브로커 제출 표면이 패닉한다
- **THEN** 그 패닉은 종전대로 관측 주기 밖으로 전파된다

#### Scenario: 전용 로거가 없다
- **WHEN** 전용 로거를 넣지 않고 관측자를 만든다
- **THEN** 관측자의 동작과 다른 로그 출력은 종전과 같고, 체결 확인을 위한 원장 읽기도 더해지지 않는다

### Requirement: 판정 격리의 생성은 그 순간에 관측된다

시스템은 exit snapshot 격리를 만든 관측 사이클 안에서 그 사실을 critical 이벤트로 발행해야 한다 (SHALL). 그 이벤트에는 포지션·세대·quarantine version·사유·증거·격리 시각이 실려야 한다 (SHALL). 격리 생성이 다음 사이클의 판정 거부 알림으로만 드러나서는 안 된다 (MUST NOT — 판정 거부 알림은 포지션당 latch되므로 이미 다른 사유로 거부 중이던 포지션의 격리는 어떤 기록도 남기지 못한다).

exit 관측 루프는 실패한 사이클의 사유를 구조화 로그에 남겨야 한다 (SHALL). 사이클 실패 자체가 critical 알림이 되어서는 안 된다 (MUST NOT — 일시적 원장 오류가 outbox 전달 실패를 거쳐 ENTRY_BLOCKED로 이어지는 경로를 만들기 때문이다).

같은 격리에 대한 반복 발행은 억제되어야 하고 (SHALL), 해제 후 새 version으로 다시 격리되면 다시 발행되어야 한다 (SHALL).

#### Scenario: 격리가 만들어진 사이클
- **WHEN** 복구 후보를 하나로 정할 수 없어 판정 기록이 포지션을 격리한다
- **THEN** 같은 사이클에 quarantine version·사유·증거·격리 시각을 실은 critical 이벤트가 발행된다

#### Scenario: 이미 거부 중이던 포지션의 격리
- **WHEN** 판정 거부 알림이 이미 latch된 포지션이 격리된다
- **THEN** 격리 생성 이벤트는 그와 별개로 발행된다

#### Scenario: 같은 격리의 반복 관측
- **WHEN** 같은 quarantine version이 이어지는 사이클에서 계속 관측된다
- **THEN** 생성 이벤트는 다시 발행되지 않는다

#### Scenario: 해제 후 재격리
- **WHEN** 해제된 포지션이 같은 세대에서 새 quarantine version으로 다시 격리된다
- **THEN** 새 version에 대한 생성 이벤트가 발행된다

#### Scenario: 실패한 관측 사이클
- **WHEN** 관측 사이클이 판정 기록 실패로 끝난다
- **THEN** 그 사유가 구조화 로그에 남고, 그것만으로 신규 진입이 차단되지는 않는다

### Requirement: 브로커 데이터 시각은 보고의 입력이며 청산 판정 자격을 바꾸지 않는다

시스템은 공식 가격 응답의 브로커 데이터 시각을 청산 관측과 함께 보존해야 하며(SHALL), 판정된 포지션의 체결 나이(받은 시각 − 브로커 시각)
구간이 바뀔 때마다(처음 판정 포함) **그 주기의 모든 포지션 판정이 끝난 뒤** 계좌 식별 정보 없는 전용 구조화 로그 한 줄을 남겨야 한다(SHALL).
같은 구간이 이어지는 주기에는 줄을 남겨서는 안 된다(MUST NOT). 생산 조립은 그 로그를 엔진 로거에 배선해야 한다(SHALL). 체결 나이 · 브로커 시각의 부재 · 해독 실패 · 미래 시각은
관측을 판정·기록·refresh·발의·제출에서 제외하는 사유가 되어서는 안 된다(MUST NOT — 손절·비상 청산의 즉시성을 약화·지연하지 않는다).
받은 시각(`fetched-at`)·관측 identity·원장 observed-at 은 브로커 시각으로 대체되어서는 안 된다(MUST NOT). 브로커 시각이 없을 때 받은 시각이나
다른 로컬 시각으로 메워서는 안 된다(MUST NOT).

브로커 시각이 없거나 해독할 수 없는 관측은 **그 주기의 모든 포지션 판정이 끝난 뒤** 일반 등급 알림으로 한 번 보고되어야 하며(SHALL), 같은
포지션의 같은 사유는 그 사유가 풀릴 때까지 다시 보고되지 않아야 한다(SHALL). 보고는 일반 등급 알림 규칙(「관측 사이클은 알림의 원격 전송을
기다려서는 안 된다」)을 따르고 진입 게이트 래치·운영 모드 강화를 일으켜서는 안 된다(MUST NOT). 보고 줄과 알림에는 계좌 식별 정보가 실려서는
안 된다(MUST NOT). 한 주기의 이 보고 알림 수는 상한을 가져야 하며(SHALL), 상한을 넘은 포지션은 다음 주기로 넘어가야 한다(SHALL).

보고 경로의 실패(패닉 포함)는 청산 관측 루프를 끝내거나 그 주기·다음 주기의 판정·발의·제출을 바꿔서는 안 된다(MUST NOT).

이 요구사항의 로그 줄·알림 의무(SHALL)는 아래 「체결 나이 보고는 기본 꺼진 운영 토글 뒤에 있다」의 보고 토글이 켜져 있을 때만 적용된다.
판정·기록·refresh·발의·제출에 관한 금지(MUST NOT)는 토글 값과 무관하게 언제나 적용된다. 이 요구사항의 시나리오는 보고 토글이 켜진 엔진을 전제한다.

#### Scenario: 묵은 체결가로도 손절은 같은 주기에 나간다
- **WHEN** 15초 안에 받은 시세의 브로커 데이터 시각이 9시간 30분 전이고 그 가격이 보호선 아래다
- **THEN** 그 포지션은 그 주기에 판정되어 보호 청산이 발의·제출되고, 판정 뒤 체결 나이 구간이 로그 한 줄로 남으며 알림은 없다

#### Scenario: 브로커 시각이 없다
- **WHEN** 가격 응답의 `timestamp` 가 null 이거나 키가 없거나 해독할 수 없다
- **THEN** 판정·발의·제출은 시각이 있는 경우와 같고, 브로커 시각은 「모름」으로 남아 받은 시각으로 메워지지 않으며, 그 사실이 판정 뒤 일반 등급으로 보고된다

#### Scenario: 브로커 시계가 앞선다
- **WHEN** 브로커 데이터 시각이 받은 시각보다 미래다
- **THEN** 그 관측은 판정에서 제외되지 않고, 미래 시각은 로그에 별도 사유로 기록된다

#### Scenario: 보고는 뒤 포지션의 손절 판정 앞에 서지 않는다
- **WHEN** 한 주기에 보유 포지션 둘의 브로커 시각이 모두 없고 둘째 포지션이 보호선 아래다
- **THEN** 둘째 포지션의 보호 청산 제출이 첫 보고보다 먼저 일어난다

#### Scenario: 같은 사유는 한 번만 보고된다
- **WHEN** 같은 포지션의 브로커 시각 부재가 연속한 주기에 이어진다
- **THEN** 보고는 첫 주기에 한 번이고, 시각이 있는 관측이 한 번 온 뒤 다시 빠지면 다시 한 번 보고된다

#### Scenario: identity 와 원장 시각은 받은 시각이다
- **WHEN** 같은 체결 시각·같은 가격이 서로 다른 두 주기에 받아진다
- **THEN** 두 관측의 identity 와 원장 observed-at 은 각자의 받은 시각으로 만들어져 서로 다르다

#### Scenario: 같은 구간은 다시 적지 않는다
- **WHEN** 같은 포지션의 체결 나이가 연속한 세 주기 동안 같은 구간에 있다
- **THEN** 로그 줄은 첫 주기의 한 줄뿐이고, 구간이 바뀌는 주기에 한 줄이 더 남는다

#### Scenario: 시각 부재와 해독 실패는 구별된다
- **WHEN** 한 포지션의 `timestamp` 는 null 이고 다른 포지션의 `timestamp` 는 해독할 수 없는 형식이다
- **THEN** 두 로그 줄의 구간 값은 서로 다르고, 두 포지션 모두 같은 사유의 일반 등급 알림으로 한 번 보고된다

#### Scenario: 보고 코드가 패닉해도 손절은 계속된다
- **WHEN** 보고 경로가 한 주기에 패닉한다
- **THEN** 그 주기의 관측은 정상 반환하고, 다음 주기의 판정·제출은 보고가 없었을 때와 같다

#### Scenario: 한 주기의 보고 알림에는 상한이 있다
- **WHEN** 재시작 직후 한 주기에 브로커 시각이 없는 포지션이 상한보다 많다
- **THEN** 그 주기에는 상한만큼 보고되고 나머지는 다음 주기에 보고되며, 판정·제출은 모든 포지션에서 시각이 있는 경우와 같다

### Requirement: 체결 나이 보고는 기본 꺼진 운영 토글 뒤에 있다

시스템은 청산 관측 루프의 체결 나이 보고를 엔진 설정의 보고 토글이 켜져 있을 때만 수행해야 한다(SHALL) — 보고는 구간 분류 · 구간 전이 로그 줄 ·
브로커 시각 부재 알림 · 그 래치다. 토글의 기본값은 꺼짐이어야 하며(SHALL), 키가 없거나 명시적으로 꺼짐인 설정은 꺼짐으로 읽혀야 한다(SHALL). 토글이
꺼져 있으면 보고 로그 줄과 보고 알림은 하나도 생겨서는 안 된다(MUST NOT). 토글 값은 판정·기록·refresh·발의·제출의 입력이 되어서는 안 되고
(MUST NOT), 그 주기의 판정과 주문 제출 사이에 서서는 안 된다(MUST NOT). 토글은 공식 가격 어댑터의 브로커 데이터 시각 보존을 막지 않는다.
토글 값은 엔진 기동 때 로드된 설정에서 읽으며, 값이 바뀐 기동은 이전 값과 새 값을 담은 audit 기록 한 건을 남겨야 한다(SHALL). 시스템은 이
토글을 켜는 코드 경로를 가져서는 안 된다(MUST NOT) — 켜는 것은 사람의 행동이다.

#### Scenario: 토글이 꺼져 있으면 보고는 없고 청산 판정은 같다
- **WHEN** 보고 토글이 꺼진(또는 키가 없는) 엔진에서 한 주기에 브로커 시각이 없는 포지션 · 해독할 수 없는 포지션 · 9시간 30분 묵은 포지션이 있고 그중 하나가 보호선 아래다
- **THEN** 체결 나이 로그 줄과 브로커 시각 부재 알림은 0건이고, 그 주기의 판정·발의·제출은 토글이 켜진 엔진과 같다

#### Scenario: 토글이 켜져 있으면 보고한다
- **WHEN** 보고 토글이 켜진 엔진에서 같은 주기가 돈다
- **THEN** 판정이 끝난 뒤 구간 전이 줄과 브로커 시각 부재 알림이 앞 요구사항의 규칙대로 남고, 판정·발의·제출은 토글이 꺼진 엔진과 같다

#### Scenario: automation_gate 키가 없는 설정에서도 토글을 읽는다
- **WHEN** 엔진 설정 블록에 보고 토글만 켜져 있고 automation_gate 키가 없다
- **THEN** 토글은 켜짐으로 읽힌다

#### Scenario: 토글 변경은 audit 에 남는다
- **WHEN** 직전 기동에서 꺼짐이던 보고 토글을 사람이 켜고 엔진이 다시 기동한다
- **THEN** audit 로그에 이전 값 꺼짐 · 새 값 켜짐의 기록이 한 건 남고, 같은 값으로 다시 기동하면 새 기록은 생기지 않는다

### Requirement: 대사 차단으로 편입되지 못한 보유의 침묵은 전이 상태에 한한다

대사 차단(RECONCILE) 때문에 편입 판정에서 빠진 보유를 알리지 않는 것은 그 차단이 전이 상태인 동안에만 허용된다(SHALL). 운영자만 풀 수 있는 차단(자동 해제 경로가 없는 원인의 종목 차단, 계좌 전체 영구 차단)은 전이 상태가 아니다(SHALL NOT). 스스로 풀리는 차단도 같은 보유가 연속 10분 이상 편입 판정에서 빠졌으면 전이 상태가 아니다(SHALL NOT). 연속을 재는 시계는 엔진 프로세스 수명 안에서만 유지되며, 대사 주기 자체가 실패한 동안을 연속이 끊긴 것으로 세어서는 안 된다(SHALL NOT). 이 요구는 차단 종목의 편입을 허용하지 않는다(SHALL NOT).

#### Scenario: 스스로 풀리는 차단이 유예 안에 풀린다
- **WHEN** 수량 불일치 차단 아래의 무결정 보유가 10분이 되기 전에 차단이 풀려 편입되면
- **THEN** 보호 누락 알림은 없고 편입 이벤트가 통지된다

#### Scenario: 대사 주기 실패는 연속을 끊지 않는다
- **WHEN** 수량 불일치 차단 아래의 보유가 빠진 지 6분 뒤 대사 주기가 두 번 실패하고 그 뒤에도 차단이 이어지면
- **THEN** 처음 빠진 시각부터 10분이 되는 주기에 보호 누락 알림이 기록된다

### Requirement: 전이 상태가 아닌 차단으로 편입되지 못한 편입 후보는 보호 누락으로 알려진다

전이 상태가 아닌 차단 아래에서 편입 후보(편입이 켜져 있거나 그 종목이 지정되었고 제외 목록에 없는 무결정 보유)가 편입되지 못했으면, 엔진은 그 차단을 관측한 대사 주기의 시각에 그 종목의 손절·익절이 걸려 있지 않았다는 것을 차단의 원인·차단이 걸린 시각·운영자가 할 일과 함께 과거형으로 알려야 한다(SHALL). 운영자만 풀 수 있는 차단이면 그 보유를 처음 관측한 대사 주기에 알려야 한다(SHALL). 등급은 알림이 켜진 엔진에서 critical, 꺼진 엔진에서 일반 등급이다(SHALL). critical 기록 앞에 메모리 래치를 두어서는 안 된다(SHALL NOT). 알림의 제목·본문·필드에 계좌 정보가 실려서는 안 된다(SHALL NOT).

#### Scenario: 운영자만 풀 수 있는 차단 아래의 새 보유
- **WHEN** 알림과 편입이 켜진 엔진에서 귀속 실패 차단이 활성인 종목의 무결정 보유가 관측되면
- **THEN** 편입은 일어나지 않고, 그 관측 주기에 그 시각 그 종목의 손절이 걸려 있지 않았다는 critical 알림이 차단 원인과 함께 한 번 기록된다

#### Scenario: 스스로 풀리는 차단이 유예를 넘긴다
- **WHEN** 알림이 켜진 엔진에서 수량 불일치 차단 아래의 같은 무결정 보유(편입 후보)가 연속 10분 이상 편입 판정에서 빠지면
- **THEN** 그 시각 그 종목의 손절이 걸려 있지 않았고 차단이 10분 넘게 풀리지 않았다는 critical 알림이 한 번 기록된다

#### Scenario: 알림이 꺼진 엔진
- **WHEN** 알림이 꺼진 엔진에서 운영자만 풀 수 있는 차단 아래의 편입 후보 보유가 관측되면
- **THEN** critical 은 기록되지 않고 일반 등급으로 기록된다

### Requirement: 편입 대상이 아닌 보유는 보호 누락 보고의 대상이 아니다

편입이 꺼져 있고 지정되지도 않은 종목의 보유, 제외 목록 종목의 보유, 이미 exit 관리 중인 보유는 대사 차단 아래에 있어도 보호 누락 보고의 대상이 아니다(SHALL NOT — 그 보유는 차단이 없어도 편입되지 않거나 이미 exit 관리 대상이다). 보호 누락 보고는 편입 조건·차단을 거는 조건·차단의 해제 규칙·청산 경로를 바꾸지 않는다(SHALL NOT).

#### Scenario: 편입 대상이 아닌 보유
- **WHEN** 편입이 꺼져 있고 지정되지 않은 종목의 보유가 운영자만 풀 수 있는 차단 아래에서 관측되면
- **THEN** 보호 누락 알림은 없다

#### Scenario: 제외 목록 종목
- **WHEN** 제외 목록에 있는 종목의 보유가 차단 아래에서 관측되면
- **THEN** 보호 누락 알림은 없다

### Requirement: 길 치우기의 취소는 주문 경로가 받아들이는 취소 결정으로 발행된다

보호 청산의 길 치우기가 엔진 귀속 주문을 취소할 때 그 요청이 싣는 결정은 취소 종류의 위험 감소 결정이어야 하고, 방향과 수량은 취소할 주문의 것이어야 한다(SHALL). 주문 생성 종류의 결정을 취소에 실어서는 안 된다(SHALL NOT — 주문 경로가 그 요청을 기록 전에 거절해 취소가 나가지 않는다). 청산 제출 자신의 결정 발행은 이 요구로 바뀌지 않는다. 외부 반대 매수 치우기의 취소도 같은 종류의 결정(취소 종류의 위험 감소 결정, 방향·수량은 그 매수의 것)으로 발행되어야 한다(SHALL) — 그 단계는 길 치우기가 아니지만 같은 주문 경로를 지난다.

#### Scenario: 엔진이 낸 매수 미체결 위에서 손절이 발의된다
- **WHEN** 엔진 귀속 매수 미체결 주문이 있는 종목에서 보호 손절이 발의되고 길 치우기가 실제 주문 경로로 취소를 내면
- **THEN** 브로커에 취소가 한 번 나가고 원장에 취소 종류의 시도가 접수 확정으로 남으며, 같은 주기에 손절이 제출된다

#### Scenario: 엔진이 낸 매도 미체결 위에서 손절이 발의된다
- **WHEN** 무장된 발의의 매도 주문이 미체결로 남은 종목에서 보호 손절이 발의되면
- **THEN** 그 매도의 취소가 한 번 나가고, 그 주문의 종결 체결 기록이 생긴 뒤 처음 그 포지션을 판정하는 주기(종결 기록이 같은 주기 안에 이미 있으면 그 주기의 재판정)에 손절이 제출된다

### Requirement: 길 치우기의 취소 결합은 실제 주문 경로를 지나는 시험으로 고정된다

길 치우기가 발행한 결정으로 취소가 나가는지는 실제 주문 경로(게이트웨이와 원장)를 지나는 시험으로 고정되어야 한다(SHALL). 결정을 검사하지 않고 접수를 돌려주는 가짜 제출자만으로 이 결합을 시험해서는 안 된다(SHALL NOT — 2026-11-23 까지 그 시험들이 통과하는 동안 운영 조립의 취소는 한 번도 나갈 수 없었다). 운영과 같은 조립으로 만든 관측 루프가 그 시험 가운데 하나를 구동해야 한다(SHALL).

#### Scenario: 종전 결정으로 되돌린다
- **WHEN** 길 치우기의 취소가 주문 생성 종류의 결정을 다시 싣도록 코드를 되돌리면
- **THEN** 실제 주문 경로를 지나는 시험이 실패한다

### Requirement: 길 치우기의 취소 실패는 원인과 함께 기록된다

길 치우기에서 취소 결정의 발행이나 취소의 제출이 실패하면(오류 또는 접수 확정이 아닌 결과) 엔진은 그 사실과 원인을 운영 로그에 계좌 정보 없이 기록해야 한다(SHALL). 그 줄은 그 주기의 모든 판정·제출·해제 뒤에 써야 하며(SHALL — 막히거나 느린 로그가 뒤 포지션의 손절을 늦추지 않는다), 그 주기 끝에 쓰지 않고 넘어가서는 안 된다(SHALL NOT). 이 기록은 치움 미완료 판정과 보호 청산을 제출하지 않는 규칙, 기존 지연 경보와 연속 실패 경보의 시작·한계·key 를 바꾸어서는 안 된다(SHALL NOT). 기록에 계좌 정보가 실려서는 안 된다(SHALL NOT). 외부 반대 매수 치우기의 취소 실패는 이 요구가 아니라 「외부 주문의 취소와 그 원인은 기록되고 운영자에게 알려진다」가 다루며, 그 단계는 같은 번호에 다시 시도하지 않는다(「외부 반대 매수 치우기는 같은 주문 번호에 취소를 한 번만 낸다」) — 이 요구의 「다음 주기가 다시 시도한다」는 길 치우기에만 적용된다.

#### Scenario: 브로커가 취소를 거절한다
- **WHEN** 길 치우기의 취소가 브로커에서 거절되면
- **THEN** 보호 청산은 제출되지 않고 운영 로그에 그 실패와 원인이 한 번 기록되며 다음 주기가 다시 시도한다

#### Scenario: 취소 결정을 발행하지 못한다
- **WHEN** 취소 결정의 기록이 원장 오류로 실패하면
- **THEN** 취소는 나가지 않고 보호 청산은 제출되지 않으며 그 실패와 원인이 기록된다

### Requirement: 엔진의 취소가 접수 확정된 매수는 다시 취소하지 않는다

길 치우기는 엔진의 취소가 이미 접수 확정된 엔진 귀속 매수 주문에 취소를 다시 내서는 안 된다(SHALL NOT). 그 매수는 취소 접수로 치워진 것으로 다루어야 하며(SHALL — 매수의 취소는 취소 접수로 치운다는 기존 규칙의 귀결이다), 그 판정이 다른 주문의 치움 판정을 바꾸어서는 안 된다(SHALL NOT). 매도 주문에는 이 요구를 적용하지 않는다(SHALL NOT — 매도의 취소 접수는 종결 증거를 기다린다). 엔진에 귀속되지 않는 매수에는 이 요구가 아니라 「외부 반대 매수 치우기는 같은 주문 번호에 취소를 한 번만 낸다」가 적용된다 — 그 규칙은 접수 확정만이 아니라 어떤 결과든 다시 내지 않는다.

#### Scenario: 접수 확정 뒤 손절이 거절된 다음 주기
- **WHEN** 엔진 귀속 매수의 취소가 접수 확정되고 같은 주기의 손절이 브로커에서 반대 미체결로 거절된 뒤, 그 종목에 다른 미치움 주문도 미종결 attempt 도 없는 다음 주기가 오면
- **THEN** 그 매수에 취소 요청은 나가지 않고 손절이 다시 제출된다

### Requirement: 브로커가 반대 미체결을 이유로 보호 손절을 거절하면 외부 매수 미체결을 취소할 수 있다

기본 꺼진 운영 토글이 켜진 엔진은 보호 손절의 제출이 브로커에서 반대 방향 미체결 주문의 존재를 이유로 확정 거절되면, 그 종목의 미체결 주문을 브로커에서 읽어 엔진에 귀속되지 않는 매수 주문을 취소해야 한다(SHALL). 이 단계는 엔진의 청산 경로가 엔진에 귀속되지 않는 주문을 취소하는 유일한 경우이고, 기존 길 치우기는 종전대로 원장만 읽고 엔진 귀속 주문만 다룬다.

익절과 그 밖의 거절 사유에서는 이 단계가 열려서는 안 되며, 보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 된다(SHALL NOT). 그 종목에 판정 불능으로 park된 엔진의 발주·정정 시도가 있으면 이 단계는 열려서는 안 된다(SHALL NOT — 번호를 모르는 엔진 주문이 외부 주문으로 보일 수 있다). 이 단계는 발의의 해제 규칙과 재발의 시점을 바꾸지 않고 재제출 간격을 만들지 않는다(SHALL NOT). 토글이 켜져 있으면 청산 전용 기동에서도 이 단계가 동작한다.

#### Scenario: 사람의 매수 미체결이 손절을 막고 토글이 켜져 있다
- **WHEN** 토글이 켜진 엔진에서 보호 손절이 반대 방향 미체결을 이유로 확정 거절되고, 그 종목의 미체결 목록에 엔진에 귀속되지 않는 매수 주문이 하나 있으면
- **THEN** 그 관측 주기의 끝에 엔진은 그 매수 주문의 취소를 내고, 다음 관측 주기의 손절 제출이 접수된다

#### Scenario: 익절이 같은 이유로 거절된다
- **WHEN** 토글이 켜진 엔진에서 익절 청산이 반대 방향 미체결을 이유로 확정 거절되면
- **THEN** 미체결 조회와 취소는 일어나지 않는다

#### Scenario: 다른 이유의 거절
- **WHEN** 토글이 켜진 엔진에서 보호 손절이 호가 단위 위반으로 확정 거절되면
- **THEN** 미체결 조회와 취소는 일어나지 않는다

#### Scenario: 같은 종목에 park된 엔진 발주가 있다
- **WHEN** 그 종목에 판정 불능으로 park된 엔진의 발주 시도가 있는 상태에서 보호 손절이 반대 미체결로 거절되면
- **THEN** 미체결 조회와 취소는 일어나지 않는다

### Requirement: 외부 반대 매수 치우기는 관측 주기의 끝에서 주기당 한 건만 돈다

이 단계의 조회와 취소는 그 관측 주기의 모든 포지션 판정·제출·해제가 끝난 뒤에 실행되어야 하며(SHALL — 같은 주기의 다른 포지션 판정을 늦추지 않는다), 판정 경로에서는 브로커를 호출해서는 안 된다(SHALL NOT). 한 관측 주기에 이 단계가 처리하는 포지션은 하나, 내는 취소는 한 건을 넘어서는 안 된다(SHALL NOT). 실행 직전에 그 포지션이 여전히 열려 있고 판정 때와 같은 인스턴스(세대)인지 다시 확인해야 하며, 아니면 그 항목으로는 조회·취소·알림을 하지 않아야 한다(SHALL — 취소 권한의 근거는 그 포지션의 손절이 지금 거절되고 있다는 사실뿐이다). 이 확인은 보호 필요성을 다시 판정하지 않는다. 이 단계가 도는 시간만큼 다음 관측 주기의 시작이 늦어질 수 있으며, 그 상한에는 시한으로 끊을 수 없는 대기(인증 토큰 획득)가 포함된다 — 이 성질은 운영 문서에 공시되어야 한다(SHALL).

#### Scenario: 같은 주기의 다른 포지션은 기다리지 않는다
- **WHEN** 한 관측 주기에 앞 포지션의 보호 손절이 반대 미체결로 거절되고 뒤 포지션도 손절선을 넘으면
- **THEN** 뒤 포지션의 손절 판정과 제출은 외부 매수의 조회·취소보다 먼저 일어난다

#### Scenario: 판정 뒤 주기 끝 전에 포지션이 닫힌다
- **WHEN** 보호 손절이 반대 미체결로 거절된 뒤 그 주기의 끝 전에 그 포지션이 청산되거나 새 인스턴스로 바뀌면
- **THEN** 그 주기에 미체결 조회와 취소는 일어나지 않는다

#### Scenario: 한 주기에 여러 포지션이 막힌다
- **WHEN** 한 관측 주기에 세 포지션의 보호 손절이 모두 반대 미체결로 거절되면
- **THEN** 그 주기에 미체결 조회는 한 포지션에 대해서만, 취소는 많아야 한 건 일어난다

### Requirement: 외부 반대 매수 치우기는 기본 꺼진 토글 뒤에 있다

외부 반대 매수 치우기의 토글 기본값은 꺼짐이다(SHALL). 토글이 꺼진 엔진은 이 단계의 브로커 조회·취소·park·운영자 알림을 하지 않아야 한다(SHALL). 반대 방향 미체결로 거절된 청산의 알림 문장은 토글과 무관하게 바뀐다(「반대 미체결로 거절된 청산의 알림은 원인을 말한다」). 엔진은 토글을 기동 때 읽으며, 토글 값의 변경은 audit 기록과 사람의 직접 승인을 요한다(SHALL). 토글 값의 audit 은 기존 기동 설정 audit 과 같은 실패 의미를 가져야 한다(SHALL — 기록하지 못하면 엔진은 기동하지 않는다). 끄는 롤백은 토글을 끄고 엔진을 재시작하는 것이다.

#### Scenario: 토글이 꺼져 있다
- **WHEN** 토글이 꺼진 엔진에서 보호 손절이 반대 방향 미체결을 이유로 확정 거절되면
- **THEN** 미체결 조회·취소·park는 일어나지 않고 재발의는 종전과 같다

### Requirement: 외부 반대 매수 치우기의 대상은 식별된 외부 매수뿐이다

취소 대상은 같은 계좌·시장·종목의 미체결 주문 가운데 방향이 매수이고 주문 번호가 있으며, 엔진의 원장이 그 번호를 자기 발주·정정 시도의 번호로 상태와 무관하게 기록하지 않은 것이다(SHALL). 행의 종목과 방향은 조회 조건이 아니라 행의 값으로 다시 확인해야 하고(SHALL), 주문 번호는 행에 적힌 그대로 취소 요청에 실어야 한다(SHALL). 매도 주문은 누구의 것이든 취소해서는 안 되고, 이 단계에서 신규 주문이나 정정을 내서는 안 된다(SHALL NOT). 미체결 목록을 끝까지 읽지 못했거나(다음 쪽이 있다는데 커서가 없는 경우 포함) 어느 행이든 종목·방향·주문 번호를 읽을 수 없으면 그 주기에는 아무것도 취소해서는 안 된다(SHALL NOT). 「읽었고 대상이 없음」과 「읽지 못함」은 구분되는 결과여야 한다(SHALL). 목록 조회는 유한한 시한을 가져야 하고 시한을 넘기면 읽지 못한 것으로 처리해야 한다(SHALL).

#### Scenario: 외부 매도는 건드리지 않는다
- **WHEN** 그 종목의 미체결 목록에 엔진에 귀속되지 않는 매수 주문과 매도 주문이 함께 있으면
- **THEN** 매수 주문만 취소 대상이 되고 매도 주문에는 어떤 요청도 가지 않는다

#### Scenario: 식별할 수 없는 주문이 섞여 있다
- **WHEN** 미체결 목록의 한 행에 주문 번호나 방향이 없거나 행의 종목이 다르면
- **THEN** 그 주기에는 어떤 주문도 취소되지 않는다

#### Scenario: 미체결 목록을 읽지 못한다
- **WHEN** 미체결 조회가 오류로 끝나거나, 시한 안에 끝나지 않거나, 다음 쪽이 있다는데 커서가 없으면
- **THEN** 어떤 주문도 취소되지 않고 다음 거절 때 다시 시도된다

#### Scenario: 엔진이 낸 매수는 이 단계의 대상이 아니다
- **WHEN** 미체결 목록에 엔진의 원장이 자기 발주 시도의 번호로 기록한 매수 주문이 있으면(그 시도의 상태와 무관하게)
- **THEN** 이 단계는 그 주문을 취소하지 않는다

### Requirement: 외부 반대 매수 치우기는 같은 주문 번호에 취소를 한 번만 낸다

이 단계는 같은 계좌·시장·종목에서 엔진이 이미 취소 시도를 기록한 주문 번호에 다시 취소를 내서는 안 된다(SHALL NOT) — 주문 생애당 한 번이며 거래일과 무관하다. 이전 시도의 결과(접수·확정 거절·결과 불명으로 park)는 묻지 않는다. 다른 날 같은 번호로 다시 나온 새 외부 매수도 이 단계의 대상이 아니다(그 경우는 이 단계가 없을 때와 같이 운영자 알림과 사람의 취소로 남는다). 「이미 냈다」는 원장의 취소 시도 기록으로 판정해야 하며(SHALL — 재시작 뒤에도 유지된다), 주문 경로가 기록 전에 거절한 요청(시도 기록이 없는 것)은 낸 것으로 보지 않는다. 치워지지 않은 주문은 운영자 알림으로 사람에게 넘겨야 한다(SHALL).

#### Scenario: 취소가 확정 거절된 다음 거절 주기
- **WHEN** 외부 매수의 취소가 브로커에서 확정 거절되고, 그 매수가 남아 다음 관측 주기의 손절이 다시 반대 미체결로 거절되면
- **THEN** 그 매수 주문에 취소 요청은 다시 나가지 않고, 운영자에게 그 주문이 치워지지 않았다는 알림이 이미 기록되어 있다

#### Scenario: 재시작 뒤
- **WHEN** 외부 매수에 취소를 낸 엔진이 재시작된 뒤(날짜 경계를 넘긴 재시작 포함) 손절이 같은 매수로 다시 거절되면
- **THEN** 그 매수 주문에 취소 요청은 나가지 않는다

#### Scenario: 날짜가 바뀐 뒤
- **WHEN** 취소를 냈던 외부 매수가 시장의 날짜 경계를 넘어 남아 있거나, 다른 날 같은 번호의 외부 매수가 나타나고 손절이 반대 미체결로 거절되면
- **THEN** 그 번호에 취소 요청은 나가지 않는다

#### Scenario: 주문 경로가 기록 전에 거절했다
- **WHEN** 이 단계의 취소가 같은 종목의 미종결 시도 때문에 주문 경로에서 기록 전에 거절되면
- **THEN** 그 번호는 낸 것으로 보지 않고 다음 거절 주기에 다시 대상이 될 수 있다

### Requirement: 외부 반대 매수 취소의 결과가 불명이면 그 자리에서 park 된다

이 단계가 낸 취소가 결과 불명(IN_DOUBT)으로 돌아오면 엔진은 같은 단계 안에서 그 취소 시도를 판정 불능(UNRESOLVED_IN_DOUBT)으로 넘겨야 한다(SHALL — 결과 불명 취소가 같은 종목의 미종결 시도로 남아 다음 주기의 손절을 재시작까지 막지 않게 한다). 이 park는 진입 게이트에 계정 전체의 래치를 걸어서는 안 된다(SHALL NOT). 이 park가 막는 것은 운영자 해소 전까지 그 종목의 신규 진입뿐이며, 그 종목의 손절·익절·길 치우기·수동 청산은 막아서는 안 된다(SHALL NOT). 이 park의 해소는 운영자 명령 하나로만 하고, 재시작 복구는 그것을 다시 해소하지 않는다.

#### Scenario: 취소가 5xx 로 끝난다
- **WHEN** 토글이 켜진 엔진이 외부 매수에 낸 취소가 5xx 로 결과 불명이면
- **THEN** 그 취소 시도는 같은 주기 안에서 판정 불능으로 park되고, 다음 관측 주기의 보호 손절 제출은 park 때문에 막히지 않으며(그 매수가 남아 있으면 브로커가 다시 거절할 수 있다), 운영자에게 확인 절차를 담은 알림이 기록된다

#### Scenario: park 뒤의 진입
- **WHEN** 외부 매수 취소가 park된 종목과 다른 종목에 신규 진입 요청이 오면
- **THEN** park된 종목의 진입은 운영자 해소까지 거절되고 다른 종목의 진입은 영향받지 않는다

#### Scenario: park 뒤의 수동 청산
- **WHEN** 외부 매수 취소가 park된 종목에서 수동 flatten이 취소와 매도를 내면
- **THEN** 그 요청들은 park를 이유로 거절되지 않는다

### Requirement: 세션 안에서 park하지 못한 외부 반대 매수 취소는 재시작 복구가 해소한다

외부 반대 매수 치우기의 종목 범위 park 보장은 세션 안에서 park까지 마친 경우에 한한다. 원장 쓰기 실패로 전송 시작·인수 상태에 남아 park할 수 없는 취소, 그리고 결과 불명 기록 뒤 park 전에 프로세스가 끝난 취소는 재시작 복구가 일반 해소 절차로 해소해야 하며(SHALL), 그 결과(판정 불능이면 계정 진입 래치 포함)를 따른다. 이 경우를 위한 별도 복구 절차를 두지 않는다. 그 사이 그 종목의 손절과 수동 청산은 미종결 시도 때문에 보류될 수 있고, 이 성질은 운영 문서에 공시되어야 한다(SHALL).

#### Scenario: 결과 불명 기록 뒤 park 전에 엔진이 죽는다
- **WHEN** 외부 매수 취소가 결과 불명으로 기록된 뒤 park되기 전에 엔진 프로세스가 끝나고 재시작되면
- **THEN** 재시작 복구가 그 취소를 일반 해소 절차로 해소하고, 판정 불능이면 park와 함께 계정 진입 래치가 걸리며 손절과 청산은 그 래치로 막히지 않는다

### Requirement: 외부 주문의 취소와 그 원인은 기록되고 운영자에게 알려진다

외부 반대 매수 치우기의 취소는 원장에 결정과 취소 시도로 남아야 한다(SHALL). 엔진은 취소를 **내기 전에** 그 주문의 취소를 시도한다는 critical 알림을 (포지션, 주문 번호)마다 한 번 기록해야 하고(SHALL — 접수와 기록 사이의 중단으로 알림이 사라지지 않게), 그 알림은 결과가 불명으로 남으면 그 종목의 진입이 막히고 운영자 해소가 필요하다는 것을 말해야 하며(SHALL — 결과 알림이 남지 못하는 중단에서도 인계가 되게), 그 취소가 접수되지 않으면(확정 거절·park·기록 뒤 실패) 그 주문이 치워지지 않았다는 것과 운영자가 할 일을 담은 critical 알림을 한 번 더 기록해야 한다(SHALL). 알림이 꺼진 엔진은 일반 등급으로 기록한다. 그 알림의 제목·본문·필드에 계좌 정보와 주문 번호가 실려서는 안 된다(SHALL NOT).

#### Scenario: 취소가 접수된다
- **WHEN** 토글이 켜진 엔진이 외부 매수 주문 하나를 취소해 접수되면
- **THEN** 원장에 그 취소 시도가 남고, 취소 요청 전에 critical 알림이 한 번 기록되며, 같은 주문에 대해 주기가 반복되어도 그 알림은 하나다

#### Scenario: 취소가 접수되지 않는다
- **WHEN** 외부 매수 주문의 취소가 확정 거절되거나 park되면
- **THEN** 그 주문이 치워지지 않았다는 것과 운영자가 할 일을 담은 critical 알림이 한 번 기록된다

### Requirement: 반대 미체결로 거절된 청산의 알림은 원인을 말한다

반대 방향 미체결로 거절된 청산의 운영자 알림은 토글과 무관하게 그 종목의 매수 미체결 주문이 청산을 막고 있다는 원인과 운영자가 할 일을 말해야 하며(SHALL), 브로커가 거절한 제출을 브로커에 닿기 전에 거부된 것으로 말해서는 안 된다(SHALL NOT). 알림의 key·등급·재알림 창은 바뀌지 않는다.

#### Scenario: 토글이 꺼진 엔진의 알림
- **WHEN** 토글이 꺼진 엔진에서 손절이 반대 방향 미체결을 이유로 확정 거절되면
- **THEN** 알림은 매수 미체결 주문이 손절을 막고 있다는 것과 앱에서 취소해야 한다는 것을 말한다

### Requirement: 편입 전용 보호선 정책
`adoption.floor_only_exit`(기본 false)가 참인 엔진이 자동 편입하는 포지션은 설정된 공통 정책의 편입 보호선 사본 — 단계 트리거 · 보호선 · 러너 트레일 · 전량 익절 여부가 공통 정책과 같고 부분익절 비율만 0 — 으로 exit state 를 열어야 한다(SHALL — 사용자 결정 2026-11-28 「F3 2」). 사본의 보호선은 공통 정책보다 느슨해서는 안 되고(SHALL NOT), 그 포지션에는 부분익절 발의가 생겨서는 안 된다(SHALL NOT). 보호선은 편입 직후 관측부터 평소대로 올라가야 하며(SHALL — 유예 없음), 편입 알림은 중간 익절을 하지 않는다고 말해야 한다(SHALL).

#### Scenario: 공통 정책이 HYBRID_50 인 엔진의 편입
- **WHEN** `floor_only_exit` 가 참이고 공통 정책이 HYBRID_50 인 엔진이 외부 보유를 편입한 뒤 가격이 HYBRID_50 의 부분익절 rung 목표(+3.0% · +4.8%)를 넘고 T4(+6.5%) 위 새 고점을 만든다
- **THEN** 편입 기록과 exit state 의 정책은 HYBRID_50 편입 보호선 사본이고, 부분익절 발의는 생기지 않으며, 보호선은 HYBRID_50 과 같은 잠금(0 · 1.2 · 2.5 · 3.8%)과 고점 −6.5% 러너 트레일로 승격된다

#### Scenario: 편입 직후 첫 rung 위로 오른다
- **WHEN** `floor_only_exit` 가 참인 엔진이 편입한 포지션의 편입 직후 관측가가 사본 첫 rung 목표를 넘는다
- **THEN** 그 관측에서 보호선이 첫 rung 잠금으로 승격되고(유예 없음) 익절 발의는 없다

#### Scenario: 공통 정책이 RUNNER 인 엔진의 편입
- **WHEN** `floor_only_exit` 가 참이고 공통 정책이 RUNNER 인 엔진이 외부 보유를 편입한다
- **THEN** 편입 기록은 `COMMON_LADDER_RUNNER` 이고 exit state 는 기존 편입 RUNNER 사본(`1.0.0-adopted.1`)으로 열린다

### Requirement: 편입 보호선 사본의 정체성
편입 보호선 사본은 고정 정체성으로 해소되어야 한다(SHALL — HYBRID_50 사본은 `COMMON_LADDER_HYBRID_50_ADOPTED_FLOOR_ONLY` · `1.0.0-adopted.1` · 고정 digest, RUNNER 는 기존 편입 RUNNER 사본). 사본은 공통 정책 등록부 · 설정 · 콘솔 · override 의 선택지로 노출되어서는 안 되고(SHALL NOT), 편입이 아닌 포지션의 사본 정체성은 거부되어야 한다(SHALL).

#### Scenario: 사본 ID 를 공통 정책으로 설정한다
- **WHEN** 설정 파일의 `exit_policy.common_policy` 에 사본 ID 를 적는다
- **THEN** 공통 정책 설정이 거부된다

#### Scenario: 엔진 진입 포지션에 사본 ID
- **WHEN** 편입 기록이 없는 포지션의 exit state 를 사본 ID 로 열려고 한다
- **THEN** 정책 정체성 충돌로 거부된다

### Requirement: 사본이 없는 공통 정책에서는 토글을 무시한다
설정된 공통 정책에 편입 보호선 사본이 없으면 — BALANCED(최종 rung 전량 익절) · 공통 정책 없음(RATCHET) — 토글은 무시되어야 하고(SHALL — fail-closed) 편입 기록 · 알림은 토글이 거짓일 때와 같아야 하며(SHALL), 그 사실은 엔진 기동 설정 기록에 값 `ignored` 와 사유로 남아야 한다(SHALL).

#### Scenario: 사본이 없는 공통 정책
- **WHEN** `floor_only_exit` 가 참이고 공통 정책이 BALANCED 이거나 비어 있는 엔진이 외부 보유를 편입한다
- **THEN** 편입 기록 · exit state · 알림은 토글이 거짓일 때와 같고, 기동 설정 기록의 `engine.adoption.floor_only_exit` 값은 `ignored` 이며 사유가 함께 남는다

### Requirement: 이미 편입된 포지션의 판정은 바뀌지 않는다
공통 정책 ID 로 기록된 편입 포지션(편입 HYBRID_50 포함)은 a208 이전과 같은 표 · 정체성으로 해소되어야 한다(SHALL — 사본 도입은 기존 ID 의 해소를 바꾸지 않는다).

#### Scenario: 이미 편입된 HYBRID_50 포지션
- **WHEN** 토글이 거짓일 때 `COMMON_LADDER_HYBRID_50` 으로 편입된 포지션을 a208 엔진이 판정한다
- **THEN** 그 포지션은 등록된 HYBRID_50 표(부분익절 포함)와 `1.0.0` 정체성으로 판정된다

### Requirement: 편입 전용 정책은 편입 기록에 고정된다
편입 전용 정책은 편입 기록의 정책 ID 로 영속되어야 하며(SHALL), `floor_only_exit` 의 이후 변경은 이미 편입된 포지션의 정책을 바꾸어서는 안 된다(SHALL NOT — 「전역 정책 변경은 활성 포지션을 재해석하지 않는다」와 같은 규칙). 운영자 재편입(READOPT)의 정책 선택은 이 토글을 따르지 않는다(SHALL NOT — 별도 change 범위).

#### Scenario: 편입 뒤 토글을 끈다
- **WHEN** 토글이 참일 때 편입된 포지션이 있는 상태에서 토글을 끄고 엔진을 다시 시작한다
- **THEN** 그 포지션은 편입 기록의 편입 보호선 사본으로 계속 판정되고, 이후 편입만 공통 정책을 따른다

### Requirement: 편입 손절 기준은 편입 관측가다
편입 포지션의 손절 기준은 `floor_only_exit` 와 무관하게 편입 관측가 × (1 − `adoption.default_stop_pct`)여야 하며(SHALL — pct 하한 0.02 유지), 매입 평균단가를 손절 · 기준선 · R 산식에 써서는 안 된다(SHALL NOT — 평균단가 기준은 편입 즉시 매도를 낳는다).

#### Scenario: 평가손 보유의 편입
- **WHEN** 평균단가가 현재가보다 높은 보유를 `floor_only_exit` 가 참인 엔진이 편입한다
- **THEN** 손절가는 편입 관측가 × (1 − pct)이고 편입과 첫 관측은 매도 발의를 만들지 않는다(첫 관측가가 그 손절가 아래가 아닌 한)

### Requirement: 편입 전용 정책 토글이 꺼져 있으면 지금과 같다
`floor_only_exit` 가 거짓이거나 키가 없으면 편입 기록의 정책 ID, 편입 알림 문구, 콘솔 저장이 쓰는 설정 파일 바이트가 a208 이전과 같아야 한다(SHALL — §0.2).

#### Scenario: 토글이 꺼져 있다
- **WHEN** `floor_only_exit` 가 거짓(또는 키 없음)인 엔진이 외부 보유를 편입하고 관측한다
- **THEN** 편입 기록의 정책 ID 는 공통 정책이고, 알림 문구 · 판정 · 발의는 a208 이전과 같다

### Requirement: 편입 전용 정책 토글은 기록되고 콘솔 저장이 보존한다
`floor_only_exit` 의 값은 엔진 기동 설정 기록(recordGateSettings)에 항목으로 남아야 하고(SHALL — §0.5; 값은 `true` · `false`, 토글이 참인데 공통 정책에 사본이 없어 무시되면 `ignored` 와 그 사유), 콘솔의 편입 설정 저장은 폼에 없는 이 값을 보존해야 한다(SHALL — 저장이 토글을 끄면 안 된다). 거부된 편입 설정 블록에서는 이 값도 거짓이어야 한다(SHALL). 참 전환은 사람이 직접 한다(SHALL — §0.7).

#### Scenario: 콘솔에서 편입 설정을 저장한다
- **WHEN** `floor_only_exit` 가 참인 설정 파일에서 운영자가 콘솔로 손절폭이나 목록을 바꿔 저장한다
- **THEN** 저장된 블록의 `floor_only_exit` 는 참으로 남는다

#### Scenario: 엔진 기동 기록
- **WHEN** 엔진이 `floor_only_exit` 값이 직전 기록과 다른 설정으로 기동한다
- **THEN** 설정 기록에 `engine.adoption.floor_only_exit` 의 새 값이 한 행 남고, 같은 값의 재기동은 행을 더하지 않는다

### Requirement: 막힌 청산 재시도의 반복 판정은 압축 증거 행으로 기록된다
해제된 청산 발의가 다음 관측에서 다시 무장될 때, 같은 포지션의 직전 무장 행이 같은 수명주기 세대 · action · 수준이고 이미 해제됐다면
그 무장의 exit_events 행은 스냅숏 JSON 셋을 생략하고 decision id 를 포함한 평탄화 판정 증거와 압축 표지를 가진 압축 증거 행으로 기록되어야
한다(SHALL). 같은 조건 연속 구간의 첫 무장 행과 그 밖의 모든 판정 행은 지금처럼 전체 증거로 기록되어야 한다(SHALL).

#### Scenario: 같은 손절이 연달아 거절된다
- **WHEN** 보호 손절이 같은 세대 · 수준에서 반대 미체결로 다섯 번 연속 거절되고 매번 다음 관측에서 다시 무장된다
- **THEN** 첫 무장 행은 스냅숏 셋을 모두 갖고, 나머지 네 무장 행은 스냅숏 없이 decision id 를 포함한 평탄화 증거와 압축 표지만 가지며, 무장 행 다섯과 해제 훅 행 다섯이 모두 남는다

#### Scenario: 조건이 바뀐다
- **WHEN** 다음 무장의 action · 수준 · 세대 중 하나가 직전 무장과 다르거나 직전 무장이 해제되지 않았다
- **THEN** 그 무장 행은 전체 증거로 기록된다

### Requirement: 증거 압축은 청산의 즉시성과 판정을 바꾸지 않는다
증거 압축은 재시도마다 무장 행이 하나씩 남는다는 사실, 무장 · 제출 · 해제 규칙, 재발의 시점, 재제출 간격, 같은 decision 의 중복 판정 거절을
바꾸어서는 안 된다(SHALL NOT — 막힘이 풀리는 첫 관측에서 손절이 나가야 한다). 압축 여부를 가리는 원장 조회가 실패하면 그 무장 행은 전체
증거로 기록되어야 하며 그 조회 오류를 판정 오류로 돌려주어서는 안 된다(SHALL NOT — 저장소가 그 오류로 트랜잭션을 되돌린 경우는 같은 트랜잭션의
다른 읽기가 실패한 경우와 같게 다룬다).

#### Scenario: 막힘이 풀린 첫 관측
- **WHEN** 거절이 이어지던 중 막고 있던 주문이 사라진 뒤 첫 관측이 온다
- **THEN** 그 관측 주기에 손절이 제출되고, 주기마다 제출 시도는 압축이 없을 때와 같은 횟수로 일어난다

#### Scenario: 같은 decision 이 다시 온다
- **WHEN** 압축 행과 같은 decision 의 판정이 다시 기록되려 한다
- **THEN** 판정은 지금처럼 발의 대기 중으로 거절되어 제출되지 않는다

#### Scenario: 압축 판정 조회가 실패한다
- **WHEN** 같은 조건 연속 구간인지 가리는 원장 조회가 오류를 낸다
- **THEN** 트랜잭션이 살아 있는 한 그 무장 행은 전체 증거로 기록되고 무장과 제출은 오류가 없을 때와 같다

### Requirement: 리더는 압축 증거 행을 오류 없이 읽는다
판정 증거 리더는 압축 표지를 가진 행을 오류 없이 「반복 재시도 — 증거는 구간의 첫 행」 사유의 unknown 으로 읽어야 하고(SHALL), 표지가 없는
부분 증거는 지금처럼 손상으로 읽어야 한다(SHALL). orders 연결은 압축 행을 무장 행 하나로 세야 한다(SHALL) — 훅 행을 세지 않는 규칙은 a209 「주문 화면의 청산 근거 연결은 무장 행만 센다」가 정한다(2026-11-28 정정).

#### Scenario: 리더가 압축 행을 읽는다
- **WHEN** 계좌 이력 · 포지션 판정 이력 리더가 압축 행을 읽거나, orders 연결이 압축 행 하나에만 연결된다
- **THEN** 읽기 오류는 0 건이고 그 행의 세 스냅숏 뷰는 반복 재시도 사유의 unknown 으로 나온다

#### Scenario: 무장 행이 둘 이상이다
- **WHEN** orders 연결에서 한 intent 에 무장 행(압축 행 포함)이 둘 이상 연결된다
- **THEN** orders 는 모호한 증거로 표시한다(압축 행 하나 + 체결 훅 행은 a209 에 따라 압축 행 하나에 연결된다)

#### Scenario: 표지 없는 부분 증거
- **WHEN** 압축 표지 없이 스냅숏 JSON 만 빠진 행을 읽는다
- **THEN** 그 행은 지금처럼 손상으로 읽힌다

### Requirement: 막힌 청산의 해소는 한 번 알린다
같은 엔진 프로세스가 한 포지션에서 해제된 무장을 하나 이상 센 뒤 그 포지션의 청산 제출이 브로커에 수용 확정되면, 엔진은 그 관측 주기 끝에
센 거절 횟수 · 처음과 마지막 거절 시각을 담은 일반 등급 알림을 그 해소마다 한 번 넘겨야 한다(SHALL — 전달은 일반 등급 규칙을 따른다).
이 알림을 위해 관측 루프가 원장을 읽어서는 안 되고, 알림이 제출보다 먼저 만들어져서도 안 된다(SHALL NOT). 거절 critical 알림의 key,
재알림 창, 관측마다 남는 구조화 로그는 바뀌어서는 안 된다(SHALL NOT).

#### Scenario: 거절 뒤 수용
- **WHEN** 손절이 세 번 거절된 뒤 네 번째 제출이 수용 확정된다
- **THEN** 그 주기 끝에 거절 3 회와 처음 · 마지막 시각을 담은 해소 알림이 한 번 나가고, 다음 주기에 다시 나가지 않는다

#### Scenario: 거절 없는 수용
- **WHEN** 직전 무장의 해제 없이 청산 제출이 수용 확정된다
- **THEN** 해소 알림은 나가지 않는다

### Requirement: 관리 포지션의 보호선은 고점 추적 하한을 따른다
추적 하한 토글이 참이면 엔진은 KR · US 의 모든 관리 포지션(LADDER · RATCHET, 편입 · 엔진 진입 무관)에서 watermark(저장 고점과 이번 관측가 중 큰 값)가 무장 조건을 넘으면 하한 = max(비용 포함 본전, watermark × 0.98) 을 계산하고, 하한이 현재 보호선보다 높고 이번 관측가보다 낮으면 판정 입력 보호선을 하한으로 올려야 한다 (SHALL). 무장 조건은 KR 은 watermark ≥ 진입가 × 1.012, US 는 그에 더해 watermark ≥ 비용 포함 본전 × 1.007 이다 (SHALL). 이 여유는 고점과 본전 사이 거리이며 관측가와 하한 사이 거리를 보장하지 않는다. 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율은 바꾸지 않는다 (MUST NOT). 하한은 「Baseline Ratchet」 식의 이전 기준선 자리로 들어가므로 RATCHET 레벨이 BREAKEVEN 미만이어도 기준선이 본전 이상일 수 있다.

#### Scenario: 트리거 경계
- **WHEN** 발의가 없는 주기에 KR 포지션의 watermark 수익률이 정확히 +1.2% 이고 비용 포함 본전이 현재 보호선보다 높고 관측가보다 낮다
- **THEN** 보호선은 비용 포함 본전으로 오른다

#### Scenario: 고점 추적
- **WHEN** 발의가 없는 주기에 KR 포지션의 watermark 가 진입가 +3.0%, 관측가가 +2.9% 다
- **THEN** 보호선은 watermark × 0.98 로 오른다

#### Scenario: US 포지션
- **WHEN** US 포지션의 관측가가 비용 포함 본전보다 높지만 watermark 가 본전 × 1.007 미만이다
- **THEN** 보호선은 하한 때문에 바뀌지 않는다

#### Scenario: US 무장
- **WHEN** 발의가 없는 주기에 US 포지션(DefaultModel 본전 ≈ 진입가 × 1.0212 라 본전 × 1.007 이 진입가 × 1.012 보다 큼)의 watermark 가 정확히 본전 × 1.007 이고 관측가가 본전보다 높으며 본전이 현재 보호선보다 높다
- **THEN** 보호선은 비용 포함 본전으로 오른다

### Requirement: 추적 하한은 손절을 늦추거나 일괄 매도를 만들지 않는다
하한이 이번 관측가 이상이면 그 주기에는 하한을 적용하지 않아야 하고 (SHALL), 저장 보호선이 이미 깨진 주기의 손절 발의는 하한과 무관하게 그 주기에 무장되어야 한다 (SHALL). 하한을 넣은 평가가 발의를 내거나 복구 선택에서 거부되거나 격리 재판정 주기이면 그 주기에는 하한 없이 판정해야 하며 (SHALL), 하한은 발의가 없는 주기에만 커밋된다. 올린 보호선은 정상 판정 기록으로만 영속되고 이후 낮아지지 않는다 (MUST NOT).

#### Scenario: 켤 때 이미 빠진 포지션
- **WHEN** 토글을 켠 뒤 첫 주기에 고점 대비 3% 빠져 하한이 관측가보다 높은 포지션이 판정된다
- **THEN** 하한은 적용되지 않고 매도 발의도 하한 때문에 생기지 않는다

#### Scenario: 이미 깨진 손절
- **WHEN** 관측가가 저장 보호선 아래다
- **THEN** 같은 주기에 손절 발의가 무장된다

#### Scenario: RATCHET 복구 충돌 구간
- **WHEN** BREAKEVEN 단계 · 부분익절 전 · 0.9R 인 RATCHET 포지션이 판정된다
- **THEN** 하한 없이 판정이 커밋되어 고점이 저장되고 격리 · 관측 충돌이 생기지 않는다

#### Scenario: 하한 상향과 rung 승격
- **WHEN** 하한이 오를 주기에 LADDER 포지션이 새 rung 에 도달한다
- **THEN** 그 주기에는 하한 없이 익절 발의가 무장되고 하한은 다음 발의 없는 주기에 커밋된다

### Requirement: 추적 하한 이후의 눌림을 기록한다
토글이 참이면 엔진은 KR · US 포지션이 추적 하한 무장 조건을 넘은 뒤 고점 대비 0.5 · 1.0 · 1.5 · 2.0% 눌림을 처음 지날 때 포지션 · lifecycle generation · 임계 · 그때 고점 · 관측가 · 시각을 동반 표에 한 번씩 기록해야 한다 (SHALL). 무장 조건은 추적 하한과 같은 판정을 쓴다 (SHALL). 기록은 판정 트랜잭션 밖 주기 끝에 하고, 그 실패 · 패닉은 판정과 발의에 영향을 주어서는 안 된다 (MUST NOT). 토글이 거짓이면 기록하지 않는다 (MUST NOT).

#### Scenario: 첫 통과만
- **WHEN** 포지션이 여러 주기 동안 고점 대비 1.2% 아래에 머문다
- **THEN** 0.5% · 1.0% 임계 행이 각각 하나만 있다

#### Scenario: 기록 실패
- **WHEN** 눌림 기록 쓰기가 실패한다
- **THEN** 그 주기의 판정 · 발의 결과는 실패가 없을 때와 같다

#### Scenario: US 무장 전
- **WHEN** US 포지션의 watermark 가 본전 × 1.007 미만이다
- **THEN** 눌림 기록 행이 없다

### Requirement: 추적 하한 토글
추적 하한은 `engine.exit_trailing_floor`(기본 거짓) 로만 켜고 엔진 기동 때 고정되어야 하며 (SHALL), 기동 audit 에 값을 남겨야 한다 (SHALL). 콘솔의 공통 정책 저장은 이 값을 바꿔서는 안 된다 (MUST NOT). 거짓이면 하한 계산 · 재평가 · 눌림 기록을 하지 않아 판정 · 발의 · 기존 표의 결과가 토글 도입 전과 같아야 한다 (SHALL) — admitted floor 의 이미 깨진 손절 수리(risk-management)는 토글과 무관하다.

#### Scenario: 콘솔 저장
- **WHEN** 토글이 참인 설정에서 운영자가 콘솔로 공통 정책을 저장한다
- **THEN** 토글은 참으로 남는다

#### Scenario: 거짓
- **WHEN** 토글이 거짓인 엔진이 판정한다
- **THEN** 판정 · 발의는 도입 전과 같고 눌림 기록은 0 행이다

### Requirement: 같은 ratchet 단계 안의 다음 라인 이동은 격리 사유가 아니다

시스템은 identity가 일치하고 둘 다 rung 미활성인 두 RATCHET 복구 후보를 같은 ratchet level(HALF_RISK 이상)이라는 이유만으로 다음 목표가 다르다고 거부해서는 안 된다(SHALL NOT).
다음 목표가 앞선 후보는 같은 단계 안에서 앞선 것으로 비교하고 protection · high-water와 함께 기존 단조 선택을 따라야 한다(SHALL).
저장 후보가 HALF_RISK이고 다음 목표가 같으며 다음 보호선(비용 포함 본전)만 다르면 그 차이를 거부 사유로 삼지 않아야 한다(SHALL).
이 동작은 추적 하한 토글과 무관하다.

#### Scenario: 1.0R 을 넘는 BREAKEVEN 포지션
- **WHEN** RATCHET 포지션이 BREAKEVEN 단계 · 부분 청산 0 에서 r 이 1.0R 을 넘어 다음 목표가 entry+1.0R 에서 entry+1.2R 로 바뀐다
- **THEN** 포지션은 격리되지 않고 재계산 후보가 선택되며, 그 주기 부분익절이 발의되고 이후 관측에서 손절을 포함해 계속 판정된다

#### Scenario: 엔진 밖 수동 매도
- **WHEN** BREAKEVEN 포지션의 일부가 엔진 밖에서 매도되어 부분 청산 비율이 오르고 다음 목표가 바뀐다
- **THEN** 포지션은 격리되지 않고 이후 관측가가 보호선 아래로 오면 손절이 발의된다

#### Scenario: HALF_RISK 의 본전 끝자리 변화
- **WHEN** HALF_RISK 포지션의 다음 보호선(비용 포함 본전) 문자열만 달라지고(예: 배포 · 롤백 순간 옛 빌드가 저장한 본전과 새 빌드의 본전이 끝자리만 다름 — 「청산 판정의 본전은 보유 수량에 따라 달라지지 않는다」 뒤에는 수량 변화로는 생기지 않음) 다음 목표 · protection · high-water 는 같다
- **THEN** 포지션은 격리되지 않고 재계산 후보가 선택된다

### Requirement: 같은 단계 완화는 격리 기준과 위조 탐지를 약화하지 않는다

같은 단계 · 같은 다음 목표 · 다른 다음 보호선은 HALF_RISK 밖(BREAKEVEN 이상 · ladder)에서 기존대로 거부해야 한다(SHALL).
protection이나 high-water가 저장 후보보다 낮은 후보, 다음 목표가 뒤로 갔는데 다른 축이 앞선 후보(엇갈림), identity 불일치, 해석할 수 없는 단계는 기존대로 고르지 않거나 격리해야 한다(SHALL).
판정 트랜잭션에서 평가기 출력과 다른 저장 line은 선택 전에 거부되어야 한다(MUST).

#### Scenario: BREAKEVEN 의 같은 목표 · 다른 보호선
- **WHEN** BREAKEVEN 포지션의 두 후보가 다음 목표는 같고 다음 보호선만 다르다
- **THEN** 기존대로 정체성 불일치로 거부한다

#### Scenario: 뒤로 간 다음 목표
- **WHEN** 재계산 후보의 다음 목표가 저장 후보보다 뒤인데 high-water 는 높다
- **THEN** 하나의 후보를 고르지 않고 해당 포지션을 격리한다

#### Scenario: 다음 목표만 뒤로 간 재계산
- **WHEN** 같은 ratchet 단계에서 재계산 후보의 다음 목표만 저장 후보보다 뒤이고 protection · high-water 는 같다
- **THEN** 저장 후보를 유지하고 기준선을 낮추지 않는다

#### Scenario: ladder 의 같은 단계 · 다른 다음 라인
- **WHEN** 두 ladder 후보가 모두 rung 미활성이고 다음 목표나 다음 보호선이 다르다
- **THEN** 기존대로 정체성 불일치로 거부한다

#### Scenario: 평가기와 다른 저장 line
- **WHEN** 판정 트랜잭션에서 저장 line 이 정확한 평가 입력의 재계산 결과와 다르다(예: 다음 목표만 앞당긴 line)
- **THEN** 선택 전에 거부되어 그 line 은 채택되지 않는다

### Requirement: 청산 판정의 본전은 보유 수량에 따라 달라지지 않는다

청산 판정이 쓰는 실질 본전 매도가는 진입가 · 시장 · 비용 모형만으로 정해져야 하며(SHALL), 보유 수량이 바뀌었다는 이유만으로 값이 달라져서는
안 된다(SHALL NOT). 비용이 금액에 비례하는 동안 본전은 수량 1 기준 값과 같아야 하고(SHALL), 진입 검사(Guardian) · 순 RR · 진입 관측이
쓰는 본전과 같은 정의여야 한다(SHALL).

#### Scenario: 추가 매수 뒤에도 같은 본전
- **WHEN** RATCHET BREAKEVEN · 부분 청산 0 · r < 1.0R 포지션이 추가 매수로 보유 수량이 바뀐 뒤 같은 단계에서 관측된다
- **THEN** 판정이 쓰는 본전 문자열은 추가 매수 전과 바이트 단위로 같고, 복구 선택은 격리하지 않으며, 이후 보호선 아래 관측에서 손절 발의가 난다

#### Scenario: 수동 매도로 수량이 줄어든 뒤에도 같은 본전
- **WHEN** 같은 모양(RATCHET BREAKEVEN · 부분 청산 0 · r < 1.0R)의 포지션이 엔진 밖 매도로 보유 수량이 줄어든 뒤 같은 단계에서 관측된다
- **THEN** 판정이 쓰는 본전 문자열은 줄기 전과 바이트 단위로 같고, 복구 선택은 격리하지 않는다

### Requirement: 청산 관측은 시장과 다른 알려진 통화의 시세로 판정하지 않는다

청산 관측은 포지션마다 시세의 통화 꼬리표(대소문자 · 앞뒤 공백 무시)를 포지션 시장의 통화(KR → KRW, US → USD)와 대조해야 한다(SHALL). 시세 통화가 알려진 값(KRW · USD)이고
시장 통화와 다르며, 동시에 시세 숫자가 오규모 방향으로 어긋나면(KR 포지션 · USD 꼬리표면 진입가의 1/20 미만, US 포지션 · KRW 꼬리표면 진입가와 고점 중 큰 값의 20 배 초과 — 경계 배타, 정확한 십진 비교) 그 시세로 판정 · 기록 · 발의해서는 안 되며(SHALL NOT), 그 포지션을
그 주기의 미관측으로 원인과 함께 기록해야 한다(SHALL — 지속되면 미관측 staleness 알림 · 진입 강화가 그대로 적용된다). 이 대조는 브로커 호출을 더해서는 안 된다(SHALL NOT).

#### Scenario: KR 포지션에 USD 시세
- **WHEN** KR 포지션의 관측 주기에 USD 꼬리표가 붙은 시세가 온다
- **THEN** 그 주기에 그 포지션의 손절 · 익절 발의 · 고점 · 보호선 기록이 없고, 미관측 원인 `quote_currency_mismatch` 가 기록되며, 다음 정상 시세 주기에 평소대로 판정된다

#### Scenario: US 포지션에 KRW 시세
- **WHEN** US 포지션의 관측 주기에 KRW 꼬리표가 붙은 큰 숫자의 시세가 온다
- **THEN** 익절 발의 · 고점 · 보호선 · 추적 하한 변화가 없고 미관측으로 기록된다

#### Scenario: 엇갈림이 계속된다
- **WHEN** 한 포지션에 엇갈린 통화의 시세만 staleness 임계 이상 계속 온다
- **THEN** 기존 미관측 연속 규칙대로 critical 알림이 한 번 적재되고 신규 진입이 강화된다

### Requirement: 통화 대조가 거르지 않는 시세는 지금처럼 판정된다

시세 통화가 비었거나 알려지지 않은 값이면, 포지션 시장의 통화나 진입가를 알 수 없으면, 또는 꼬리표만 엇갈리고 숫자 규모가 진입가와 맞으면 그 시세로 지금처럼
판정해야 한다(SHALL — 통화 대조가 손절 관측을 끄지 않는다). 꼬리표만 엇갈린 시세를 판정할 때(만료 등으로 판정에 쓰이지 않는 시세는 제외) 포지션별 연속 구간마다 한 번 구조화 경고 로그를 남겨야 한다(SHALL — 가격 · 수량 없음).

#### Scenario: 꼬리표만 틀리고 숫자는 맞다
- **WHEN** US 포지션(진입 100)에 KRW 꼬리표가 붙었지만 숫자는 USD 규모(예: 90)인 시세가 온다
- **THEN** 그 시세로 지금처럼 판정하며(보호선 아래면 같은 주기 손절 발의), 꼬리표 불일치 경고 로그가 남는다

#### Scenario: 통화가 비었거나 모르는 값
- **WHEN** 시세 통화가 비었거나 KRW · USD 가 아닌 값이다
- **THEN** 그 시세로 지금처럼 판정하며, 보호선 아래면 같은 주기에 손절 발의가 난다

#### Scenario: US 갭 하락에 꼬리표만 틀리다
- **WHEN** US 포지션(진입 10)에 KRW 꼬리표가 붙은 0.40 시세가 온다(실제 −96% 하락)
- **THEN** 오규모 방향이 아니므로 거르지 않고 판정하며, 보호선 아래면 같은 주기에 손절 발의가 난다

### Requirement: 같은 관측 주기에 종결 증거가 들어온 매도 취소는 그 주기에 한 번 다시 판정된다

길 치우기가 이 관측 주기에 취소를 접수 확정한 엔진 매도 주문이 치우기를 막은 유일한 원인일 때, 엔진은 그 주기 안에서 원장(그 종목의 미체결 목록과
미종결 attempt)을 한 번 더 읽어야 한다(SHALL). 그 매도들이 모두 종결 증거로 미체결 목록에서 빠졌고 같은 종목에 미종결 attempt 가 없으면, 엔진은 그
포지션의 상태(보유 수량 · exit 상태 · 무장된 발의)를 원장에서 새로 읽어 같은 관측 시세로 **한 번** 다시 판정해야 한다(SHALL). 재판정이 손절을 내면
판정 수량은 새로 읽은 보유 수량 — 제출 상한(확정 하한 · 매도가능 상한)은 그 뒤에 적용 — 이어야 하며(SHALL), 취소 전 판정에 쓴 수량을 써서는 안 된다(SHALL NOT — 취소 전 부분 체결이 있으면 과매도다).

#### Scenario: 깨끗한 취소의 종결 증거가 같은 주기에 있다
- **WHEN** 엔진 익절 매도가 작업 중인 포지션의 관측가가 보호선 아래로 내려가 길 치우기가 그 매도를 취소했고, 그 주문의 종결 체결 스냅숏(체결 0)이 같은 주기 안에 원장에 기록됐다
- **THEN** 그 주기에 원장을 다시 읽어 치움을 확인하고, 다시 판정해 보유 전량의 손절을 그 주기에 제출한다

#### Scenario: 취소 전 부분 체결
- **WHEN** 같은 모양에서 익절 매도가 취소 전에 일부 체결됐고 그 종결 스냅숏이 같은 주기 안에 기록됐다
- **THEN** 그 주기의 재판정은 새로 읽은 남은 보유 수량으로 손절을 제출하고, 취소 전 판정 수량으로 제출하지 않는다

### Requirement: 같은 주기 재판정은 원장만 읽고 한 번뿐이며 무산되면 종전처럼 보류한다

재판정을 정하는 재확인 · 다시 읽기는 원장만 읽어야 하고(SHALL — 브로커 조회 추가 0, 재판정 자체는 종전 판정 경로의 취소 · 제출을 따른다) 재판정은 한 포지션에 한 관측 주기 최대 한 번이어야 한다(SHALL).
재확인 읽기 실패 · 종결 증거 없음 · 다른 원인 동반 · 새로 읽은 상태가 판정 대상 아님 · 새로 읽은 무장 발의와 보유 수량이 첫 판정과 같음 · 시세 사용 불가이면 재판정하지 않고 종전 보류 기록
(`working_order_not_cleared`)을 남겨야 한다(SHALL). 첫 판정은 종전 보류 기록으로 먼저 커밋돼야 한다(SHALL). 다시 읽기는 이 주기의 미관측 집계 · 기록, 격리 경보 · 격리 재판정 도장, 판정 수를 바꿔서는 안 된다(SHALL NOT). 토글과 무관하며 손절선 · 사이징 · 익절 값을 바꾸지 않는다(SHALL NOT).

#### Scenario: 재판정 무산
- **WHEN** 재확인은 치움을 확인했지만 새로 읽은 상태에서 그 포지션이 판정 대상이 아니거나(닫힘 · 보유 0 · 격리) 관측 시세를 쓸 수 없다
- **THEN** 재판정하지 않고 종전과 같은 보류 기록을 남기며 주문을 내지 않는다

#### Scenario: 재판정은 집계를 중복하지 않는다
- **WHEN** 한 주기에 재판정이 일어난다
- **THEN** 브로커 조회 호출 수(확정 거절 뒤 주기 끝 매도가능 판독은 제외 — 「브로커가 확정 거절한 보호 손절은 다음 주기에 매도가능 수량을 넘지 않게 다시 낸다」) · 격리 경보 · 격리 재판정 도장 · 다른 포지션의 미관측 집계 · 판정 수는 재판정이 없는 주기와 같고, 그 포지션의 원장에는 보류 행 다음에 재판정 결과 행이 남는다

#### Scenario: 격리 재판정 대상 포지션
- **WHEN** 선택기 개정이 낮아 격리 재판정 대상인 포지션에서 같은 모양(작업 중 익절 매도 · 보호선 아래 · 같은 주기 종결 증거)이 일어난다
- **THEN** 보류 기록과 함께 격리 해제가 커밋되고, 같은 주기 재판정에서 손절이 제출된다

#### Scenario: 소유가 모호한 주문
- **WHEN** 재확인에서 취소한 매도가 미체결 목록에서 빠졌지만 그 주문 번호로 종결 증거가 없다
- **THEN** 치움이 아니므로 재판정하지 않고 보류한다

#### Scenario: 종결 증거가 늦다
- **WHEN** 취소는 접수 확정됐지만 그 주문의 종결 체결 스냅숏이 그 주기 안에 기록되지 않았다
- **THEN** 재판정하지 않고 종전처럼 보류하며(`working_order_not_cleared`), 종결 스냅숏이 기록된 뒤 처음 그 포지션을 판정하는 주기에 손절이 제출된다

#### Scenario: 다른 원인도 치우기를 막는다
- **WHEN** 이 주기 매도 취소와 함께 취소 실패 · 조회 실패 · 앞 주기 취소의 종결 대기 · 다른 미종결 attempt 중 하나가 치우기를 막는다
- **THEN** 재판정하지 않고 종전처럼 보류한다

#### Scenario: 재판정은 한 번뿐이다
- **WHEN** 재판정 안에서 다시 치우기가 완료되지 않는다
- **THEN** 그 주기에 그 포지션을 더 판정하지 않고 보류 기록을 남긴다

### Requirement: 브로커가 확정 거절한 보호 손절은 다음 주기에 매도가능 수량을 넘지 않게 다시 낸다

보호 손절이 브로커의 확정 거절(`dispatch_rejected_by_broker`)로 끝나면, 엔진은 그 관측 주기의 모든 판정 · 제출이 끝난 뒤 차례가 온, 아직 열린 같은 세대 포지션에 한해
그 종목의 브로커 매도가능 수량을 읽어야 한다(SHALL). 그 기억이 유효한 다음 보호 손절 제출에서 그 정수 값이 1 이상이고 판정 수량보다 작으면 손절 수량을 그 값으로 줄여야 하며(SHALL),
제출 수량은 판정 수량을 넘어서는 안 된다(SHALL NOT). 같은 제출에 확정 하한이 적용되면 이 상한은 쓰지 않는다(SHALL NOT — 확정 하한이 그 제출에서 새로 읽은 값이 이긴다).
보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 되며(SHALL NOT), 엔진에 귀속되지 않는 주문을 취소해서는 안 된다(SHALL NOT).

#### Scenario: 사람이 앱에서 건 매도가 매도가능을 묶었다
- **WHEN** 보유 10 주 포지션에 원장 밖 매도 4 주가 작업 중이고 관측가가 보호선 아래로 내려가 손절 10 주가 매도가능 초과로 확정 거절된다
- **THEN** 그 주기 끝에 매도가능을 한 번 읽고, 다음 주기의 손절은 6 주로 제출된다

#### Scenario: 매도가능이 판정 수량 이상이다
- **WHEN** 주기 끝 판독한 매도가능이 판정 수량 이상이다(사람 몫 보유 포함)
- **THEN** 다음 주기의 손절은 판정 수량 그대로 제출되고 늘지 않는다

#### Scenario: 확정 하한과 같은 제출
- **WHEN** 기억이 유효한 제출에 RECONCILE 확정 하한도 적용된다
- **THEN** 제출 수량은 확정 하한이 정한 값이고 매도가능 상한은 쓰이지 않는다

#### Scenario: 거절 없는 손절
- **WHEN** 보호 손절이 첫 제출에서 접수된다
- **THEN** 브로커 매도가능 판독은 일어나지 않고 제출은 종전과 같다

#### Scenario: 열지 않는 거절
- **WHEN** 손절이 반대 미체결 · 인증이나 동의 · 자금 사유로 거절되거나, 익절이 거절되거나, 결과가 모호하다
- **THEN** 매도가능 판독은 일어나지 않는다

#### Scenario: 판독 차례 전에 닫힘
- **WHEN** 손절이 확정 거절된 포지션이 주기 끝 판독 차례 전에 닫혔거나 세대가 바뀌었다
- **THEN** 그 포지션의 매도가능 판독은 일어나지 않고 상한도 걸리지 않는다

#### Scenario: 한 주기에 여러 포지션이 거절됐다
- **WHEN** 한 관측 주기에 두 포지션의 보호 손절이 확정 거절된다
- **THEN** 그 주기 끝 매도가능 판독은 한 포지션뿐이고, 다른 포지션은 다음 주기 끝에 읽는다

#### Scenario: 같은 주기에 외부 매수 미체결 판독이 있었다
- **WHEN** 같은 주기 끝에 반대 미체결 거절로 외부 매수 미체결 판독이 일어났다
- **THEN** 그 주기에 매도가능 판독은 일어나지 않고 다음 주기 끝으로 미뤄진다

#### Scenario: 상한 손절 뒤 남은 몫
- **WHEN** 상한으로 줄인 손절이 접수돼 작업 중이다
- **THEN** 남은 몫은 그 주문이 종결된 뒤의 판정이 다시 손절로 내고, 그동안 남은 몫은 사람의 앱 주문 외에는 보호되지 않는다

### Requirement: 매도가능 상한은 손절을 늦추거나 막지 않는다

매도가능 판독이 실패 · 시한 초과이거나, 읽은 값이 1 주 미만(0 · 빈 값 · 해석 불가 포함)이거나, 기억한 값이 판독한 주기의 바로 다음 주기가 아니거나 판독 요청 뒤 10 초를 넘었거나, 포지션 세대가 다르면,
엔진은 손절 수량을 줄이거나 제출을 막아서는 안 되고(SHALL NOT) 판정 수량으로 제출해야 한다(SHALL). 기억한 값은 제출 수량을 정하는 한 번에만 써야 한다(SHALL).
판독은 관측 주기당 한 포지션, 포지션마다 10 초에 한 번을 넘어서는 안 된다(SHALL NOT). 판독은 1.5 초 이하의 유한한 시한을 가져야 하고 시한을 넘기면 판독 실패로 처리해야 한다(SHALL).
이 단계가 도는 시간만큼 모든 포지션의 다음 관측이 늦어질 수 있음은 운영 문서에 공시되어야 한다(SHALL). 이 동작은 토글과 무관하다.

#### Scenario: 판독 실패
- **WHEN** 손절이 확정 거절된 주기 끝의 매도가능 판독이 오류로 끝난다
- **THEN** 다음 주기의 손절은 판정 수량 전량으로 제출된다

#### Scenario: 매도가능이 0 으로 읽혔다
- **WHEN** 주기 끝 판독이 매도가능 0 을 돌려준다
- **THEN** 다음 주기의 손절은 판정 수량 전량으로 제출되고 제출이 막히지 않는다

#### Scenario: 소수 매도가능
- **WHEN** 판독한 매도가능이 5.5 주이고 판정 수량이 10 주다
- **THEN** 다음 주기의 손절은 5 주로 제출된다

#### Scenario: 상한은 한 번만
- **WHEN** 상한이 걸린 손절이 제출된 뒤 새 판독 없이 다음 제출이 온다
- **THEN** 그 제출은 판정 수량으로 나간다

### Requirement: 외부 반대 매수 치우기와 눌림 기록의 로그 쓰기 패닉은 청산 관측 루프를 끝내지 않는다

외부 반대 매수 치우기 단계와 추적 하한 이후 눌림 기록이 쓰는 로그 줄 하나의 쓰기 패닉은 그 줄의 쓰기에서 회수되어야 한다(SHALL).
그 단계 · 기록의 패닉 회수 처리기가 쓰는 줄도 같다(SHALL). 그래서 쓰기 대상(로그 싱크)의 패닉은 청산 관측 주기 밖으로 나가서는 안 되고(MUST NOT),
같은 주기와 다음 주기의 판정 · 발의 · 제출을 바꿔서는 안 된다(MUST NOT). 같은 쓰기 대상을 쓰는 다른 경로(미관측 집계 · 시세 통화 경고 · 확정 하한 0 보고 등)는 이 요구의 범위가 아니다.

#### Scenario: 치우기 단계의 줄 쓰기에서 싱크가 패닉한다
- **WHEN** 보호 손절이 반대 미체결로 거절된 주기의 끝에서 외부 반대 매수 치우기 단계가 미체결 판독 실패 줄을 쓰고, 그 쓰기에서 로그 싱크가 패닉한다
- **THEN** 그 패닉은 관측 주기 밖으로 나가지 않고, 같은 주기에 치우기 단계 뒤의 주기 끝 단계는 종전대로 돌며, 다음 관측 주기에 그 포지션의 보호 손절은 종전대로 다시 제출된다

#### Scenario: 치우기 단계의 패닉 회수 처리기가 쓰는 줄에서 싱크가 다시 패닉한다
- **WHEN** 외부 반대 매수 치우기 단계 안에서 미체결 판독기가 패닉하고, 처리기가 그 사실을 줄로 쓰는 순간 로그 싱크도 패닉한다
- **THEN** 두 패닉 모두 관측 주기 밖으로 나가지 않는다

#### Scenario: 눌림 기록 실패 줄에서 싱크가 패닉한다
- **WHEN** 추적 하한 토글이 참이고 눌림 기록 저장이 실패해 실패 줄을 쓰는데, 그 쓰기에서 로그 싱크가 패닉한다
- **THEN** 그 패닉은 관측 주기 밖으로 나가지 않고, 다음 관측 주기의 판정 · 발의는 실패가 없을 때와 같다

#### Scenario: 눌림 기록 중 패닉 뒤 처리기의 줄에서 싱크가 다시 패닉한다
- **WHEN** 눌림 기록 저장이 패닉하고, 처리기가 실패 줄을 쓰는 순간 로그 싱크도 패닉한다
- **THEN** 두 패닉 모두 관측 주기 밖으로 나가지 않는다

### Requirement: 외부 반대 매수 치우기와 눌림 기록의 로그 쓰기 회수는 그 줄만 잃고 다른 패닉과 정상 쓰기를 바꾸지 않는다

외부 반대 매수 치우기 단계 · 눌림 기록의 쓰기가 회수되면 그 줄만 유실되며, 그 회수 안에서 같은 줄을 다시 쓰지 않고(SHALL NOT),
다음 주기의 쓰기 동작은 정상 쓰기 뒤와 같아야 한다(SHALL). 쓰기 회수는 그 쓰기 밖의 패닉(미체결 판독 · 취소 · 원장 · 눌림 기록 저장)을 삼켜서는 안 되며(SHALL NOT),
그런 패닉은 종전대로 그 단계 · 기록의 처리기가 회수한다. 쓰기 대상이 정상이면 줄의 문구 · 필드와 반복 줄 간격은 종전과 같아야 한다(SHALL).

#### Scenario: 같은 실패가 이어진 반복 줄에서 싱크가 패닉한다
- **WHEN** 같은 종류의 눌림 기록 실패가 반복 줄 간격을 넘겨 이어져 반복 줄을 쓰는데, 그 쓰기에서 로그 싱크가 패닉한다
- **THEN** 그 패닉은 관측 주기 밖으로 나가지 않고, 싱크가 회복된 뒤 다음 반복 줄은 정상 쓰기 뒤와 같은 간격이 지난 뒤에 쓰인다

#### Scenario: 미체결 판독기의 패닉은 처리기가 회수하고 그 줄이 쓰인다
- **WHEN** 로그 싱크가 정상인 상태에서 외부 반대 매수 치우기 단계의 미체결 판독기가 패닉한다
- **THEN** 단계의 패닉 회수 처리기가 그 패닉을 회수하고, 처리기의 줄이 종전 문구로 쓰인다

#### Scenario: 싱크가 정상이면 줄은 종전과 같다
- **WHEN** 로그 싱크가 정상인 상태에서 치우기 단계 · 눌림 기록의 각 줄이 쓰인다
- **THEN** 각 줄은 종전과 같은 문구 · 필드로 한 번씩 쓰인다
