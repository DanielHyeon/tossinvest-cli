# Function Logic Map: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`

- Source: `internal/exitpolicy/recovery_test.go` (34-82)
- Qualified: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`
- Revision: `current` — 편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강), `source_sha256` 928b83dc42d32f97…
- AST evidence: `ast.json` — AST branches 7 · returns 0 · calls 29
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 선택기 거부 계약 시험: 교차 축 → ErrRecoveryAmbiguous(B2), 정책 digest drift → ErrRecoveryIdentity(B3), 진입가 축 → ErrRecoveryIdentity(B4), 같은 단계(BE) · 다음 목표만 다름(999) → ErrRecoveryIdentity(B5).

**a220 편집 결과(3.2).** design 시험 8: sameStage 블록을 셋으로 바꿈 — 앞선 위조 목표 999 는 순수 수준에서 재계산 채택(B5, 위조 탐지는 호출자 derivation 몫 — a220 시험 10), 목표 후퇴(120) + 보호선 · 고점 앞섬 → ErrRecoveryAmbiguous(B6), BREAKEVEN 같은 목표 · 다른 다음 보호선 → ErrRecoveryIdentity(B7). B1~B4 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `recoveryFixture` | 합성 값(진입 100 · 손절 90 · 목표 130 · 보호 110) | 같은 파일 헬퍼 | — |

불변식: 시험 함수 — 생산 상태 · 외부 호출 없음.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 36:2` | `if err != nil {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 41:2` | `if _, _, err := SelectRecoverySnapshot(&saved, crossed); !errors.Is(err, ErrRecoveryAmbiguous) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 47:2` | `if _, _, err := SelectRecoverySnapshot(&saved, drifted); !errors.Is(err, ErrRecoveryIdentity) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 54:2` | `if _, _, err := SelectRecoverySnapshot(&saved, immutable); !errors.Is(err, ErrRecoveryIdentity) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 63:2` | `if got, source, err := SelectRecoverySnapshot(&saved, sameStage); err != nil \|\| source != RecoveryRecomputed \|\| got != sameStage {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 71:2` | `if _, _, err := SelectRecoverySnapshot(&saved, retreated); !errors.Is(err, ErrRecoveryAmbiguous) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 79:2` | `if _, _, err := SelectRecoverySnapshot(&saved, otherProtection); !errors.Is(err, ErrRecoveryIdentity) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `LegacyRatchetPolicyIdentity` | 기계 열거(post-edit) | 원문 L35 참조 | AST L35 |
| `t.Fatal` | 기계 열거(post-edit) | 원문 L37 참조 | AST L37 |
| `recoveryFixture` | 기계 열거(post-edit) | 원문 L39 참조 | AST L39 |
| `SelectRecoverySnapshot` | 기계 열거(post-edit) | 원문 L41 참조 | AST L41 |
| `errors.Is` | 기계 열거(post-edit) | 원문 L41 참조 | AST L41 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L42 참조 | AST L42 |
| `immutable.finishIDs` | 기계 열거(post-edit) | 원문 L53 참조 | AST L53 |
| `sameStage.finishIDs` | 기계 열거(post-edit) | 원문 L62 참조 | AST L62 |
| `retreated.finishIDs` | 기계 열거(post-edit) | 원문 L70 참조 | AST L70 |
| `otherProtection.finishIDs` | 기계 열거(post-edit) | 원문 L78 참조 | AST L78 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 dc8b6d551).

## Safety conclusion

- Safe edit boundary: sameStage 블록(옛 L58-63 → 새 블록 셋)만.
- High-risk impact: 간접(선택기 계약 고정 시험).
