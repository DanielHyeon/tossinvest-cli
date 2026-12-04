# Function Logic Map: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`

- Source: `internal/exitpolicy/recovery_test.go` (34-64)
- Qualified: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`
- Revision: `current` — 편집 전 판(Go 소스 = base `8faf9fbd6` 와 같은 바이트), `source_sha256` c34a23ff80a7d64e…
- AST evidence: `ast.json` — AST branches 5 · returns 0 · calls 20
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 선택기 거부 계약 시험: 교차 축 → ErrRecoveryAmbiguous(B2), 정책 digest drift → ErrRecoveryIdentity(B3), 진입가 축 → ErrRecoveryIdentity(B4), 같은 단계(BE) · 다음 목표만 다름(999) → ErrRecoveryIdentity(B5).

**a220 편집 예정(design · edit-surface).** design 「편집 표면」: B5 블록(L58-63) sameStage 단언 재정의. D1 뒤 NextTarget 999(> 저장 130)는 하위 단계가 앞선 후보라 B8 에 안 닿고 재계산 채택(오류 없음) — 사본 D2 실측 FAIL(`analysis/experiments/regress-candidateD2.txt`). 새 기대값과 「여전히 거부」 픽스처(예: 같은 목표 · BE 의 다른 다음 보호선)는 3.1 RED 에서 정함 — Manager freeze 전. B1~B4 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `recoveryFixture` | 합성 값(진입 100 · 손절 90 · 목표 130 · 보호 110) | 같은 파일 헬퍼 | — |

불변식: 시험 함수 — 생산 상태 · 외부 호출 없음.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 36:2` | `if err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 41:2` | `if _, _, err := SelectRecoverySnapshot(&saved, crossed); !errors.Is(err, ErrRecoveryAmbiguous) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 47:2` | `if _, _, err := SelectRecoverySnapshot(&saved, drifted); !errors.Is(err, ErrRecoveryIdentity) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 54:2` | `if _, _, err := SelectRecoverySnapshot(&saved, immutable); !errors.Is(err, ErrRecoveryIdentity) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 61:2` | `if _, _, err := SelectRecoverySnapshot(&saved, sameStage); !errors.Is(err, ErrRecoveryIdentity) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `LegacyRatchetPolicyIdentity` | 기계 열거(pre-edit) | 원문 L35 참조 | AST L35 |
| `t.Fatal` | 기계 열거(pre-edit) | 원문 L37 참조 | AST L37 |
| `recoveryFixture` | 기계 열거(pre-edit) | 원문 L39 참조 | AST L39 |
| `SelectRecoverySnapshot` | 기계 열거(pre-edit) | 원문 L41 참조 | AST L41 |
| `errors.Is` | 기계 열거(pre-edit) | 원문 L41 참조 | AST L41 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L42 참조 | AST L42 |
| `immutable.finishIDs` | 기계 열거(pre-edit) | 원문 L53 참조 | AST L53 |
| `sameStage.finishIDs` | 기계 열거(pre-edit) | 원문 L60 참조 | AST L60 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a220 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B5 블록(L58-63)만.
- High-risk impact: 간접(선택기 계약 고정 시험).
