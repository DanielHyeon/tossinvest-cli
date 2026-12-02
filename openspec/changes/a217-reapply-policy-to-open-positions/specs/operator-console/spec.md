## ADDED Requirements

### Requirement: 종목별 관리 화면은 실제로 효과가 있는 정책 명령만 보인다
콘솔 `/position-management` 는 재적용 가능한 외부 편입 MANAGED 행(LADDER · 활성 격리 없음)에만 등록 정책과 「보호선만 · 익절 없음」 사본별 REAPPLY 버튼(최종 전량 익절을 이미 지난 정책과, 사본 행에서 부분익절이 있는 정책 제외)을 보여야 하고 (SHALL), 그 밖의 편입 행에는 재적용 불가 사유 한 줄을 보여야 하며 (SHALL), 엔진 진입 행에는 정책 변경 버튼 대신 「개시 때 정한 정책으로 끝까지 관리됨」을 보여야 한다 (SHALL). OVERRIDE · INHERIT 버튼은 어떤 행에도 그려서는 안 된다 (MUST NOT).

#### Scenario: 편입 행
- **WHEN** 운영자가 HYBRID_50 이 적용된 외부 편입 MANAGED 행을 본다
- **THEN** BALANCED · RUNNER REAPPLY 버튼이 있고 HYBRID_50 · OVERRIDE · INHERIT 버튼은 없다

#### Scenario: 엔진 진입 행
- **WHEN** 운영자가 엔진 진입 포지션 행을 본다
- **THEN** 정책 변경 버튼이 없고 개시 정책으로 끝까지 관리된다는 문구가 있다

### Requirement: REAPPLY preview 는 바뀌는 값과 위험을 승인 전에 보인다
REAPPLY preview 는 현재 · 새 정책, 현재 · 새 보호선, 도달 rung, 부분익절 비율, 진입가 · 고점 · 이미 한 익절의 유지, 반영 시점(다음 관측 주기, 재기동 불필요), LIVE toggle 불변을 승인 전에 보여야 한다 (SHALL). 새 보호선이 더 낮으면 「보호선 유지하고 적용」과 「보호선 낮춰 적용」을 별도 선택으로 보이고 낮추는 쪽만 기존 위험 확인(체크박스 · 3 초)을 받아야 하며 (SHALL) 문구 입력을 요구해서는 안 된다 (MUST NOT). 적용 뒤 보호선이 마지막 관측가 이상이면 다음 관측 주기에 잔량 전량이 손절 매도될 수 있음과 그 기준이 저장된 마지막 관측가임을 보여야 한다 (SHALL).

#### Scenario: 하향 preview
- **WHEN** 새 정책의 보호선이 현재보다 낮은 REAPPLY preview 를 연다
- **THEN** 두 값과 차이, 「보호선 유지하고 적용」 · 「보호선 낮춰 적용」 두 선택이 보이고 낮추는 쪽에만 위험 확인 체크박스가 있으며 문구 입력란은 없다

## MODIFIED Requirements

### Requirement: 종목 관리 설정은 기본값과 동작을 가까이 설명한다
`position-management`는 `종목별 정책`과 `외부 매수 자동편입`을 구분하고 모든 설정에 label, 쉬운 설명, 기본값, desired/effective 값, 단위·범위와 적용 시점을 표시해야 한다 (SHALL).

#### Scenario: 초기 자동편입 설정
- **WHEN** 저장 설정이 없는 새 설치가 화면을 연다
- **THEN** 자동편입 OFF, 합성 손절폭 5%, 허용범위 2~20%와 0.5% 조정 단위, 빈 include/exclude 및 exclude 우선을 표시한다

#### Scenario: 종목별 정책 미지정
- **WHEN** 한 종목에 override가 없다
- **THEN** desired 는 `공통 정책 상속`으로, effective 는 저장된 exit snapshot 정책으로 표시되고, 저장된 정책이 없으면 effective 는 `저장된 정책 없음`으로 표시되며 특정 preset을 복제 저장하지 않는다

#### Scenario: 1주 외부 보유
- **WHEN** 자동편입 preview 대상 보유가 1주다
- **THEN** `중간 익절 없음 · 보호선 승격 · 최종/손절 시 1주 전량` 설명을 표시한다

#### Scenario: release 요청
- **WHEN** 운영자가 자동관리 해제를 선택한다
- **THEN** 일반 설정 저장과 분리된 danger confirmation에서 보호 공백과 active exit 충돌 여부를 설명하고 3초 대기·명시 checkbox/button을 제공하되 문구 입력을 요구하지 않는다

#### Scenario: 입력 없는 정책 제어
- **WHEN** 운영자가 종목별 정책 또는 자동편입을 변경한다
- **THEN** server preset·OFF/ON·0.5% stop option·현재 보유 행 action·server reason만 선택할 수 있고 자유 text/number/symbol/reason 입력이나 typed confirmation은 없다
