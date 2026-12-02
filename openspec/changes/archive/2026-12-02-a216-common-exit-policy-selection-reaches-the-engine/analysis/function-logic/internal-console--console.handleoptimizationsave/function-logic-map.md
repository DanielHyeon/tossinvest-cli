# Function Logic Map: `Console.handleOptimizationSave`

- Source: `internal/console/optimization.go` (179-242)
- Qualified: `Console.handleOptimizationSave`
- Revision: `current`(편집 뒤 판, `source_sha256` 18b6cbac550c1786…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 12 · returns 8 · calls 42
- Risk scan: `risk-pattern-report.md`

**역할.** `POST /optimization/exit-policy` 본체: 폼 검증 → commander 배선 → apply · rollback-preview · preview 갈래.

**a216 편집.** 편집함(D2 · 구현 리뷰 P2-1): apply 를 `context.WithoutCancel(r.Context())` 로 부르고(요청 취소가 tx 를 비동기 rollback 해 훅이 잠금 밖에서 도는 길 제거), 요청에 `BeforeCommit: commonPolicyCommitHook(c.opts.ExitPolicies)`, 오류면 먼저 `writeCommonPolicyCommitError`(500 두 갈래, B6), 결과 안내는 `commonPolicyApplyNotice`(저장됨 · 재전송 · 미배선 · floor-only).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 폼 | 허용 필드만 | 브라우저 | B1 → 400 |
| `c.opts.Optimization` | non-nil | Options | B2 → 501 |
| `c.opts.ExitPolicies` | nil 또는 seam | Options | nil → 훅 없음 + 미배선 안내 |

불변식: config 저장은 store 의 commit 직전 훅에서만(이 함수는 훅을 넘길 뿐) — preview · rollback-preview 갈래는 Save 0.

## Branches and early returns

Exact AST return positions: 183:3, 188:3, 201:5, 204:4, 213:4, 220:4, 230:4, 238:4

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 180:2` | 폼 검증 실패 | — | return(183) 400 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B2 | `if at 185:2` | Optimization nil | — | return(188) 501 | `TestOptimizationLifecycleUnwiredRefusesPOSTInsteadOfLegacyBypass` |
| B3 | `switch at 190:2` | action 갈래 | — | — | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216CanceledRequestStillCommitsTheSavedApply` 외 8 |
| B4 | `case at 191:2` | apply | Apply(훅 포함) → 303 + a216 안내 | — | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216CanceledRequestStillCommitsTheSavedApply` 외 8 |
| B5 | `if at 198:3` | Apply 오류 | — | (B6 또는 writeOptimizationApplyError, return 204) | `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` · `TestA216RefusedAndReplayedAppliesNeverSave` 외 4 |
| B6 | `if at 200:4` | 훅 실패 · 훅 뒤 commit 실패 | 500 거절 화면 | return(201) | `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` · `TestA216SaveFailureFailsTheApplyWith500` |
| B7 | `case at 207:2` | rollback-preview | PreviewRollback → preview | — | `TestA216RollbackSavesTheEmptyValue` |
| B8 | `if at 211:3` | rollback 파싱 실패 | — | return(213) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimizationsave.json`) |
| B9 | `if at 218:3` | PreviewRollback 오류 | — | return(220) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimizationsave.json`) |
| B10 | `case at 223:2` | preview | Preview → preview | — | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` 외 15 |
| B11 | `if at 228:3` | preview 필드 파싱 실패 | — | return(230) | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimizationsave.json`) |
| B12 | `if at 236:3` | Preview 오류 | — | return(238) | `TestA154ActualOptimizationDatabaseUnchanged` · `TestA154NoAuthorityAndForgedResearchKey` 외 4 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `commonPolicyCommitHook` | seam 의 Save 를 한 번 부르는 훅(nil seam → nil) | — | AST 196 |
| `c.opts.Optimization.Apply` | 적용(훅은 store 안 commit 직전), ctx 는 WithoutCancel | 오류 분류는 B5 · B6 | AST 193 |
| `c.writeCommonPolicyCommitError` | ErrExternalCommitFailed · ErrCommitAfterExternal → 500 | 그 밖 false | AST 200 |
| `c.commonPolicyApplyNotice` | 결과 안내 | — | AST 206 |

## State mutations and fallbacks

- 쓰기는 `Optimization.Apply` 한 곳(이력 tx + 훅의 config Save).

## Safety conclusion

- 경계: apply 갈래만. rollback · preview 갈래 무변경.
- High-risk impact: yes — 콘솔 적용이 config(다음 엔진 기동의 공통 정책)에 닿는 유일한 경로.
