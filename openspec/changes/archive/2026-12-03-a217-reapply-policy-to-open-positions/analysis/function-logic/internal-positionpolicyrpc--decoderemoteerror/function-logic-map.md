# Function Logic Map: `decodeRemoteError`

- Source: `internal/positionpolicyrpc/client.go` (284-301)
- Qualified: `decodeRemoteError`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` d1cc6d8ae681f7f7…
- AST evidence: `ast.json` — AST branches 1 · returns 1 · calls 3
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 RPC 오류 코드를 positionpolicy sentinel 로 되돌림(메시지는 덧붙임).

**a217 편집(반영 — design 근거).** R3: `lower_confirmation_required` → `ErrLowerProtectionConfirmationRequired`(일반 확인 오류를 감쌈) 맵 한 줄.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `remote.Code` | 알려진 코드 | 엔진 응답 | 모르는 코드 → remote failure |

불변식: 쓰기 없음.

## Branches and early returns

Exact AST return positions: 300:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 297:2` | `if base == nil {` | 원문 참조(편집 후) | return(L300) | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LowerConfirmationCodeDecodesToTheLoweringSentinel` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `errors.New` | 기계 열거(post-edit) | 원문 L298 참조 | AST L298 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L300 참조 | AST L300 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L300 참조 | AST L300 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 맵 항목 하나.
- High-risk impact: no(오류 표기).
