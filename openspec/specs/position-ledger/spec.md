# position-ledger Specification

## Purpose
포지션 투영(체결+조정 이벤트)·상태기계 전이표·조정 compare-and-append·체결 반영 원자성(apply hook)·provenance lineage·원장 스키마 확장 규칙.

## Requirements

### Requirement: Position 투영과 단일 권위

Position은 journal의 체결 이벤트와 조정 이벤트의 **투영**이며(SHALL) 직접 변이 API를 노출하지 않는다(SHALL NOT). 투영은 심볼·시장 단위 집계, position-instance 식별자(CLOSED 후 재진입은 새 인스턴스), 평균단가, 수량을 산출하고, 엔진 발 포지션은 진입 결정 참조(`entry_decision_id`)를 가진다(SHALL — 설정 후 인스턴스 수명 동안 변경·NULL화되지 않으며(SHALL NOT), 외부·수동 취득 포지션은 NULL로 남는다). 외부 취득 포지션의 편입은 `positions.adoption_id`(additive v7, `position_adoptions` 단방향 참조 — 편입 행의 심볼·수량 필드는 편입 시점 스냅샷이고 권위는 positions 투영이다)로 기록되며 **set-once**다(SHALL — 전용 tx API로만 기입하고 그 외 UPDATE의 언급은 정적 스캔이 거부한다). exit 정책 대상 자격은 `entry_decision_id 또는 adoption_id`가 설정된 포지션이며(SHALL — 자격 판정은 단일 술어 함수로 모은다), reconcile fold의 "entry 결정 상속 금지" 가드는 자격 술어가 아닌 `entry_decision_id` 명시 비교로 좁혀 유지한다(SHALL — 편입 포지션에 fold가 착지하는 것은 정상 재대사 경로다). adoption_id 부여는 수량·평균단가를 변경하지 않는다(SHALL NOT). 방향은 intent side에서 재도출한다(SHALL — 이 change의 범위에서 모든 로컬 체결은 intent가 있는 주문에서 온다; 발동 주문의 방향 출처는 보호주문 도입 change가 정의한다). 포지션 진실은 하나이므로 reconciliation의 로컬 상태는 이 투영을 소비한다(SHALL — reconciliation delta). decimal 문자열 산술을 사용한다(SHALL NOT float 누적 — 편입 원가(cost_basis)는 브로커 원문 decimal 문자열을 보존하며, 편입 관측가는 엔진 공통 가격 경로를 따른다 `[기존 제약 — 가격 경로 float64]`).

편입 포지션의 lineage 형태(SHALL 명시): `ADOPTION → POSITION → EXIT_EVENT …`이며 intent·MutationAttempt·Fill arm이 비는 것이 정상이다(엔진이 실행한 청산 fill은 그 시점부터 정상 arm으로 나타난다). 조정 이벤트로 포지션 수량이 0이 되면 exit_state는 completed 처리되고 ADJUSTMENT_CLOSED exit_event가 기록되며 알림된다(SHALL — 고아 exit_state 금지). 이 경우 trade_outcome 행은 만들지 않는다(SHALL NOT — 매도가 엔진 밖에서 일어나 매도 leg이 없다; adopt-external-positions design A7).

#### Scenario: 체결 반영으로만 포지션 변화
- **WHEN** 체결 delta가 반영되면
- **THEN** Position 투영이 갱신되고, 그 외 어떤 코드 경로도 Position 수량을 직접 쓰지 못한다

#### Scenario: 청산 후 재진입
- **WHEN** CLOSED된 심볼에 새 진입이 발생하면
- **THEN** 새 position-instance 식별자와 새 진입 결정 참조로 시작하고 이전 인스턴스 기록은 보존된다

#### Scenario: 편입 기록의 set-once
- **WHEN** adoption_id가 이미 설정된 포지션에 재기입이 시도되면
- **THEN** 전용 API가 거부하고 기존 참조는 변하지 않는다

#### Scenario: 외부 매도로 수량 0
- **WHEN** 편입 포지션의 수량이 조정 이벤트로 0이 되면
- **THEN** exit_state가 completed 처리되고 ADJUSTMENT_CLOSED exit_event와 알림이 발생하며 trade_outcome 행은 생성되지 않는다

### Requirement: 포지션 상태기계
Position은 FLAT → OPENING → OPEN → (SCALING | CLOSING) → CLOSED 상태를 가지며(SHALL) 전이는 `(현재 상태, 주문 역할, 누적 delta, lineage)`의 **완전한 전이표**로 결정론적으로 정의된다(SHALL — 전이표 전체는 design 산출물이며 태스크는 표의 전 행을 테스트한다). 표는 즉시 전량체결(FLAT→OPEN 직행 허용), OPENING 종료 판단(원주문 수량), SCALING 진입·종료, 정정 교체 주문의 lineage 승계, 매도 체결 귀속, CLOSED 종결성을 다룬다. 허용되지 않은 전이는 오류이며 RECONCILE로 전이한다(SHALL — 산식 보정 금지). 예외는 「수렴 조정이 닫은 인스턴스에 늦게 닿은 엔진 청산 체결은 인정된다」 가 인정한 체결뿐이며(체결마다 인정한다) 그때도 투영 수량은 바뀌지 않는다(SHALL).

#### Scenario: 부분 청산 중 추가 체결
- **WHEN** CLOSING 상태에서 청산 주문의 부분체결이 반영되면
- **THEN** 잔여 수량이 감소하고 전량 체결 시 CLOSED로 전이한다

#### Scenario: 즉시 전량체결
- **WHEN** 진입 주문이 첫 관측에서 전량 체결로 나타나면
- **THEN** 전이표에 따라 OPEN에 도달하며 오류가 아니다

### Requirement: 조정 이벤트
reconciliation이 보고한 차이는 append-only 조정 이벤트로 보정되며(SHALL) 계좌 값이 권위다. 조정 이벤트는 근거(브로커 스냅샷 시각·값)·분류(외부/수동/미상)·**기대 이전 값**을 기록하고(SHALL), 커밋 트랜잭션 안에서 기대 이전 값·체결 watermark의 불변을 재검증해 어긋나면 폐기·재수집한다(SHALL — reconciliation delta의 compare-and-append). Position 행 직접 덮어쓰기는 금지된다(SHALL NOT). 조정 중·후의 청산 수량은 order-execution 메인 스펙의 RECONCILE 확정 하한을 따른다(SHALL — 재정의하지 않음).

#### Scenario: 계좌 수량이 로컬보다 적음
- **WHEN** reconciliation이 계좌 보유수량이 로컬보다 적다고 보고하면
- **THEN** 조정 이벤트가 기대 이전 값 검증을 통과해 기록되고 투영이 계좌 값으로 수렴한다

### Requirement: 체결 반영의 원자성 — tx-scoped apply hook
체결 스냅샷 갱신, Position 투영 갱신, exit 상태 갱신(pending 해소·taken_ratio 이동 포함)은 **journal이 소유한 원자 apply 지점**에서 하나의 트랜잭션으로 커밋되어야 한다(SHALL). 설계 형태는 tx-scoped hook이다(SHALL — 체결 반영 트랜잭션이 주입된 투영·exit 적용 함수를 같은 트랜잭션 스코프에서 호출한다; journal 밖의 후속 별도 커밋은 원자성 요구를 만족하지 않고, journal이 도메인 상태기계를 직접 소유하는 것도 아니다). `taken_ratio_total`은 이 지점에서만 이동한다(SHALL — exit-policy의 체결 시점 필드). 재처리 멱등성은 P1 누적 watermark가 담보한다.

#### Scenario: 체결 반영 직후 크래시
- **WHEN** 체결 반영 트랜잭션 커밋 직후 프로세스가 죽고 재시작되면
- **THEN** 투영·exit 상태·pending 해소가 모두 반영됐거나 모두 미반영이며, 중간 상태는 없다

### Requirement: Provenance Lineage
자동 거래의 전 과정은 결정 근거와 함께 추적 가능해야 한다(SHALL): 후보/신호 식별자(P3 예약, nullable) → GuardianDecision(preimage·한도·예약) → intent → MutationAttempt → Fill → Position 변화(`entry_decision_id` 조인) → **exit 판정 이벤트(append-only `exit_events`)** → 청산까지 journal 내 참조로 연결된다. "이 포지션은 왜 존재하는가"를 단일 질의로 재구성할 수 있어야 하며(SHALL), 그 조인 경로는 스키마의 명시적 참조 컬럼이다(SHALL — 시간창 휴리스틱 매칭 금지).

#### Scenario: 포지션 provenance 질의
- **WHEN** OPEN 포지션의 provenance를 질의하면
- **THEN** 진입 결정(preimage)·주문·체결·exit 판정 이벤트가 명시적 참조 조인으로 시간순 반환된다

### Requirement: 원장 스키마 확장 규칙

원장 스키마 변경은 additive만 허용된다(SHALL — 기존 테이블 재작성·컬럼 삭제·CHECK 완화 금지). 이 규칙 하에서 core domain 테이블은 단일 원자 additive 마이그레이션 v6으로 추가되었고(테이블 정의는 add-core-domain design D7 표가 정본), **편입 테이블·컬럼은 단일 원자 additive 마이그레이션 v7로 추가된다**(SHALL — 정의는 adopt-external-positions design A1이 정본; positions.adoption_id는 DEFAULT 없는 nullable ADD COLUMN). 스키마 골든 목록 테스트(wantTables·버전별 테이블 목록)는 각 마이그레이션과 함께 갱신된다(SHALL). 구버전 바이너리는 더 새로운 on-disk 스키마를 ErrSchemaTooNew로 거부한다(SHALL — §0.6 rollback 계약).

#### Scenario: v7 적용 후 구버전 기동
- **WHEN** v7이 적용된 journal을 v6 바이너리가 열면
- **THEN** ErrSchemaTooNew로 거부되고 어떤 쓰기도 일어나지 않는다

### Requirement: exit snapshot 핵심 상태는 원자적으로 영속된다
journal은 policy ID/version/digest, snapshot/decision/observation ID, baseline, high-water, active rung, next target/protection, last observation source·time을 포지션 generation에 귀속해 저장해야 한다 (SHALL).

#### Scenario: 평가 commit 뒤 재시작
- **WHEN** 보호선 승격 transaction이 commit된 직후 프로세스가 종료된다
- **THEN** 재시작은 승격된 기준선과 동일한 policy/rung/high-water를 회수한다

#### Scenario: 평가 commit 전 crash
- **WHEN** snapshot transaction이 commit되기 전에 프로세스가 종료된다
- **THEN** journal은 부분 필드가 섞인 snapshot을 노출하지 않고 이전 완전 상태를 유지한다

### Requirement: migration은 additive이고 legacy를 추정하지 않는다
새 snapshot column은 nullable additive migration이어야 하며 (SHALL), legacy NULL을 0 또는 임의 정책값으로 backfill해서는 안 된다 (MUST NOT).

#### Scenario: legacy row 조회
- **WHEN** 새 column이 NULL인 기존 exit row를 읽는다
- **THEN** 결정적으로 복원 가능한 값만 파생하고 나머지는 unknown으로 표시한다

### Requirement: 화면용 snapshot은 저장값과 실효값의 근거를 구분한다
journal read model은 저장값, 현재 재계산값과 최종 실효값을 구분하고 각 값의 policy version, source, observed-at과 stale/unknown reason을 제공해야 한다 (SHALL).

#### Scenario: 저장값이 더 안전함
- **WHEN** 저장 protection이 현재 재계산 후보보다 높다
- **THEN** read model은 두 값을 모두 보존하고 effective source가 saved-monotone임을 표시한다

#### Scenario: 근거가 불완전함
- **WHEN** legacy row에서 다음 target을 결정적으로 복원할 수 없다
- **THEN** read model은 제품 기본값이나 0을 넣지 않고 unknown reason을 반환한다

### Requirement: 정책 lifecycle은 generation에 귀속된다
journal은 override, release와 re-adopt event를 position/adoption generation에 귀속하고 과거 generation의 상태를 새 lifecycle에 적용해서는 안 된다 (MUST NOT).

#### Scenario: 늦게 도착한 과거 event
- **WHEN** release 후 새 generation이 열린 뒤 과거 generation의 event가 도착한다
- **THEN** event를 격리하고 새 exit state를 변경하지 않는다

#### Scenario: 같은 종목의 새 포지션
- **WHEN** 과거 position generation이 격리된 뒤 동일 symbol의 새 position identity가 열린다
- **THEN** 과거 격리는 새 lifecycle로 전파되지 않고 새 generation은 독립 상태로 시작한다

### Requirement: Campaign lineage는 Position 단일 권위를 확장한다

엔진이 campaign을 통해 만든 Position 변화는 `PROSPECTIVE_GENERATION → CAMPAIGN → LEG → ORDER_WATERMARK → DECISION → INTENT → MUTATION_ATTEMPT → FILL → POSITION_GENERATION`의 명시적 journal 참조로 연결되어야 한다(SHALL). Campaign과 Leg는 계획·상태 및 broker order identity별 누적 fill watermark를 소유하지만 Position 수량, 평균단가와 체결 적용 권위를 대체하거나 직접 변경해서는 안 된다(MUST NOT). prospective token 결합, campaign projection과 Position 투영은 기존 tx-scoped first/follow-up fill apply 지점에서 함께 전진하거나 함께 rollback되어야 한다 (SHALL).

replaced/cancelled predecessor의 late positive fill은 campaign terminal 상태, leg cap 초과 또는 ambiguous replacement lineage를 이유로 거부되어서는 안 된다(MUST NOT). immutable broker-order watermark와 Position delta를 same transaction에서 exactly once 보존하고 successor remaining/leg aggregate 및 campaign `RECONCILE` projection을 함께 commit하거나 함께 rollback해야 한다(SHALL).

campaign apply hook은 기동 시 Position 투영 hook과 exit apply hook 사이에 결합되며(SHALL), 그 순서는 Position이 수량 권위를 먼저 확정한 뒤 campaign이 lineage만 기록하도록 보장한다.

#### Scenario: Campaign provenance 질의
- **WHEN** campaign으로 형성된 OPEN Position의 provenance를 질의한다
- **THEN** 각 leg의 계획, 결정, 주문 시도, fill과 Position delta가 시간창 추정 없이 명시적 참조로 반환된다

#### Scenario: Campaign projection hook 실패
- **WHEN** Position fill apply transaction 안에서 campaign projection 갱신이 실패한다
- **THEN** fill snapshot, Position delta와 campaign watermark가 모두 commit되지 않는다

#### Scenario: replacement predecessor의 late fill
- **WHEN** replacement가 제출된 뒤 cancelled predecessor에서 새로운 authoritative positive fill delta가 도착한다
- **THEN** Position과 predecessor watermark는 한 번 전진하고 replacement remaining/leg aggregate가 재계산되며 ambiguous 또는 cap 초과이면 fill을 보존한 채 campaign 신규 entry만 차단한다

### Requirement: Campaign persistence migration은 additive이고 legacy를 추정하지 않는다

Campaign/Leg event, prospective-generation token, per-order watermark, projection과 lineage column은 additive-nullable migration으로 추가되어야 하며(SHALL), 기존 Position row에 임의 campaign identity, generation token, lane owner, leg sequence 또는 stop을 backfill해서는 안 된다 (MUST NOT). 더 새로운 schema를 모르는 바이너리는 ErrSchemaTooNew로 쓰기 전에 거부해야 한다 (SHALL).

campaign command와 event 테이블의 append-only 성질은 DB 트리거로 강제되어야 하며(SHALL), 애플리케이션 코드의 두 번째 판정으로 대체해서는 안 된다(MUST NOT).

#### Scenario: Legacy Position 조회
- **WHEN** campaign migration 전에 생성된 Position을 새 read model로 조회한다
- **THEN** campaign lineage는 명시적 legacy-unknown으로 반환되고 합성 campaign이나 leg는 생성되지 않는다

#### Scenario: 구버전 바이너리 기동
- **WHEN** campaign migration이 적용된 journal을 이전 schema 바이너리가 연다
- **THEN** ErrSchemaTooNew로 종료되고 journal mutation은 0건이다

#### Scenario: campaign event 수정 시도
- **WHEN** 이미 기록된 campaign command 또는 event를 UPDATE하거나 DELETE하려 한다
- **THEN** DB 트리거가 그 문장을 거부한다

### Requirement: 수렴 조정이 닫은 인스턴스에 늦게 닿은 엔진 청산 체결은 인정된다
수렴 조정이 수량 0 으로 닫은 인스턴스에 매도 체결이 와 전이표가 닫힌 인스턴스의 매도로 거절하면, 다음이 모두 참일 때 그 체결을 그 조정이 먼저 반영한 감소의 설명으로 인정해야 한다(SHALL): 그 인스턴스를 닫은 것이 수렴이 쓰는 종류의 수량 0 조정 하나이고, 체결 주문의 소유 intent 가 그 인스턴스의 무장된 청산 발의 intent 이며, 그 intent 의 주문이 정정 없는 접수 확정 주문 하나이고 그 주문 수량이 그 조정의 감소분 이하이며, 그 체결 관측이 들고 온 누적 체결 수량(관측에 주문 수량이 실렸으면 그것도)이 그 감소분 이하다. 인정된 체결은 투영 수량을 다시 빼지 않고(SHALL NOT) 대사 차단을 만들지 않으며(SHALL NOT) exit 이력에 인정 표지 한 줄을 남긴다(SHALL). 하나라도 어긋나면 지금처럼 거절하고 RECONCILE 로 전이한다(SHALL).

#### Scenario: 수렴 조정 뒤 같은 초에 온 손절 체결
- **WHEN** 수렴 조정이 관리 포지션을 수량 0 으로 닫은 뒤 그 인스턴스의 손절 발의 주문이 같은 초에 전량 체결되면
- **THEN** 투영은 CLOSED · 0 그대로이고 차단 행은 생기지 않으며 인정 표지 한 줄이 남고, exit 상태 · 성과 기록은 조정으로 닫힌 포지션과 같다

#### Scenario: 조정 뒤 부분 체결 여러 번
- **WHEN** 주문 수량이 조정 감소분과 같은 그 손절 주문이 조정 뒤에 여러 번 나뉘어 체결되면
- **THEN** 각 체결이 인정되어 체결마다 표지가 남고 차단 행은 생기지 않는다

#### Scenario: 조건이 어긋난 체결
- **WHEN** 체결로 닫힌 인스턴스에 엔진 매도 체결이 오거나, 체결 주문이 그 인스턴스의 청산 발의가 아니거나(발의가 이미 해소된 뒤의 체결 포함), 주문 수량이 조정 감소분을 넘거나, 체결 관측의 누적 · 주문 수량이 감소분을 넘거나, 그 발의에 정정 · 재제출된 주문이 있거나, 닫은 조정의 종류가 수렴이 쓰는 값이 아니면
- **THEN** 지금처럼 거절되어 귀속 실패 RECONCILE 이 되고 표지는 남지 않는다

#### Scenario: 조정을 사이에 둔 부분 체결
- **WHEN** 주문 수량이 조정의 감소분보다 큰 청산 주문의 체결 일부가 조정 전에 투영에 반영되고 나머지 체결이 조정 뒤에 도착하면
- **THEN** 조정 뒤 첫 체결부터 인정하지 않고 귀속 실패 RECONCILE 이 된다

#### Scenario: 감소분 이하의 부분 청산 주문이 조정을 사이에 둔다
- **WHEN** 주문 수량이 조정의 감소분 이하인 부분 청산 주문의 체결 일부가 조정 전에 반영되고 나머지 체결이 조정 뒤에 도착하면
- **THEN** 조정 뒤의 체결은 인정되어 차단 행이 생기지 않고 투영은 CLOSED · 0 그대로이며 표지가 남는다

### Requirement: exit_events 기존 행은 운영자 정비 명령으로만 바뀐다
exit_events 는 append-only 판정 이력이며 엔진 · 콘솔 · API 의 자동 경로가 기존 행을 고치거나 지워서는 안 된다(SHALL NOT).
예외는 사람이 실행하는 `mutating: true` 정비 명령 하나다(SHALL). 그 명령은 엔진 잠금을 잡지 못하면 거절하고(SHALL),
저널을 열기 전에 시작 audit 줄을 써야 하며 그 줄을 쓰지 못하면 아무것도 바꾸지 않고 거절해야 한다(SHALL),
쓰기 전에 저널 백업을 만들며(SHALL), 시작 줄을 쓴 뒤 명령이 돌아가는 모든 경로에서 결과를 담은 끝 audit 줄을 남겨야 하고(SHALL),
성공한 끝 줄에는 대상 행 수와 전후 크기가 있어야 한다(SHALL).

#### Scenario: 엔진이 돌고 있다
- **WHEN** 엔진이 저널 잠금을 쥔 채 정비 명령을 적용하려 한다
- **THEN** 명령은 아무것도 쓰지 않고 거절한다

#### Scenario: 적용 없이 실행
- **WHEN** 운영자가 `--apply` 없이 정비 명령을 실행한다
- **THEN** 명령은 대상 집계만 출력하고 저널 데이터 · 백업 · audit 어느 것도 쓰지 않는다

#### Scenario: 적용 전 백업
- **WHEN** 운영자가 엔진을 멈추고 정비 명령을 적용한다
- **THEN** 저널을 열기 전에 시작 audit 줄이 남고, 어떤 행도 바뀌기 전에 백업이 만들어지며, 끝 audit 줄에 결과와 대상 행 수 · 전후 크기가 남는다

#### Scenario: audit 를 쓸 수 없다 (a211)
- **WHEN** 시작 audit 줄을 쓸 수 없는 상태에서 정비 명령을 적용한다
- **THEN** 명령은 저널을 열지 않고 거절하며 저널 데이터 · 백업 어느 것도 생기거나 바뀌지 않는다

#### Scenario: 적용이 도중에 끝난다 (a211)
- **WHEN** 적용이 시작 audit 줄을 쓴 뒤 끝 audit 줄을 쓰기 전에 중단된다
- **THEN** audit 에는 시작 줄만 남는다. 명령이 스스로 돌아간 경우(실패 포함)에는 끝 줄이 있고, 끝 줄을 쓰지 못한 경우는 명령이 그 실패를 오류로 보고한다

#### Scenario: 백업 전에 실패한다 (a211)
- **WHEN** 시작 줄을 쓴 뒤 저널 열기 · 집계 · 백업 중 하나가 실패한다
- **THEN** 명령은 오류를 돌려주고 끝 audit 줄에 실패 결과를 남기며 exit_events 의 행과 증거 열은 바뀌지 않는다(저널 열기의 스키마 마이그레이션은 이 요구의 범위 밖)

### Requirement: 정비는 닫힌 포지션의 미연결 행의 판정 증거만 통째로 비운다
정비 대상은 CLOSED 이고 exit 상태가 completed 인 포지션의 행 가운데, 그 행의 intent 에 속한 attempt 가 모두 해소 상태이고
브로커 주문 식별자를 가진 attempt 가 없으며, intent 기록이 있으면 attempt 도 하나 이상 있는 행뿐이고, 반복 거절 압축 행과 그 앵커 행은 대상에서 뺀다(SHALL).
해소 상태는 attempt 상태 전이에서 더 나갈 곳이 없는 상태다(SHALL) — 확정될 수 있는 상태(기록됨(미전송) · 발송 시작 · 접수 ·
불확실 · 미해결 불확실)와 알 수 없는 상태의 attempt 가 하나라도 있으면 그 행은 대상이 아니다(SHALL NOT).
그 행의 판정 증거 열(평가 tuple 과 세 snapshot JSON) 전부를 한 트랜잭션에서 함께 NULL 로 바꿔야 하며(SHALL — 일부만 비우면 리더가
그 행을 손상으로 읽는다), 행 자체와 action · proposed_intent_id · 가격 · 시각은 남긴다(SHALL). 비워진 행은 legacy 행처럼 unknown
근거로 읽혀야 하고 0 이나 재계산 값으로 채워져서는 안 된다(MUST NOT).

#### Scenario: 열린 포지션과 연결 행은 남는다
- **WHEN** 운영자가 정비 명령을 적용한다
- **THEN** 열린 포지션의 행 · 브로커 주문에 연결된 행 · 반복 거절 압축 행과 그 앵커의 증거 열은 바이트 그대로이고, 닫힌 포지션의 나머지 미연결 행만 증거 열 전부가 NULL 이 된다

#### Scenario: 확정되지 않은 attempt 의 행은 남는다 (a211)
- **WHEN** 닫힌 포지션의 판정 행이 아직 해소되지 않은 attempt(나중에 확정될 수 있는 상태이거나 알 수 없는 상태)에 묶여 있거나, intent 기록은 있는데 attempt 가 없고, 정비 명령을 적용한다
- **THEN** 그 행의 증거 열은 바이트 그대로이고 dry-run 집계도 그 행을 대상으로 세지 않는다

#### Scenario: 정비 뒤 리더
- **WHEN** 정비된 저널을 엔진 · 콘솔 리더가 읽는다
- **THEN** 읽기 오류는 0 건이고 비워진 행은 legacy unknown 근거로, orders 연결 결과는 정비 전과 같게 나온다

#### Scenario: 두 번째 실행
- **WHEN** 같은 조건으로 정비 명령을 다시 적용한다
- **THEN** 바뀌는 행은 0 이고 압축 행과 앵커는 여전히 남는다
