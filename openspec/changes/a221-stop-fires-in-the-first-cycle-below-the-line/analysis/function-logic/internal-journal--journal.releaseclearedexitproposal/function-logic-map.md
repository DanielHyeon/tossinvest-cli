# Function Logic Map: `Journal.ReleaseClearedExitProposal`

- Source: `internal/journal/exit_proposal_release.go` (90-94)
- Qualified: `Journal.ReleaseClearedExitProposal`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 6f3fe938b9dfe7c9…
- AST evidence: `ast.json` — AST branches 0 · returns 2 · calls 2
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 청소(clearTheSymbol)의 발의 해제: releaseExitProposal 에 허용식 `v.releasesUnaccepted() || v == ExitIntentOrdersClosed`(익명 함수)를 넘김 — 판정 읽기와 해제 쓰기가 한 BEGIN IMMEDIATE 트랜잭션(releaseExitProposal). 분기 없음.

**a221 편집 예정(design · edit-surface).** design D2b(9051e4beb freeze): 허용식을 journal 의 이름 붙인 판정 하나(ExitIntentVerdict 메서드, 새 파일)로 빼고 이 함수와 엔진의 첫 판 읽기 전용 재확인이 함께 부름(판정 둘 금지). 이 함수의 편집은 익명 함수를 그 메서드 값으로 바꾸는 것뿐 — 해제 tx · 결과 · 오류 무변.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positionID` · `intentID` | 발의가 무장된 포지션과 그 intent | 엔진 m.state.PendingIntentID | 빈 intent → ErrInvalidRequest(releaseExitProposal) |
| `facts.Verdict` | ExitIntentVerdict | exitIntentAttemptsQ(같은 tx) | 허용식 거짓 → released=false, 쓰기 0 |

불변식: 매도의 취소 접수만으로는 해제하지 않음(a094 D−4.3) — 접수 확정 주문 전부가 종결 증거를 가져야 ORDERS_CLOSED. 판정과 쓰기는 한 트랜잭션.

## Branches and early returns

Exact AST return positions: 91:2, 92:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `branchless happy path at 90:1` | 분기 없음 | — | return(L91) | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 7 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `j.releaseExitProposal` | 기계 열거(pre-edit) | 원문 L91 참조 | AST L91 |
| `v.releasesUnaccepted` | 기계 열거(pre-edit) | 원문 L92 참조 | AST L92 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 허용식 인자 하나(같은 식의 이름 붙인 판정으로).
- High-risk impact: yes(익절 발의 해제 → 손절 무장 경로).
