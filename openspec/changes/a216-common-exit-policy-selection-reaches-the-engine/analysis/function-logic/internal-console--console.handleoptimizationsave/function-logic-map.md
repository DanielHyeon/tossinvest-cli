# Function Logic Map: `Console.handleOptimizationSave`

- Source: `internal/console/optimization.go` (187-245)
- Qualified: `Console.handleOptimizationSave`
- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` 387f5d445be08e92…)
- AST evidence: `ast.json` — AST branches 11 · returns 7 · calls 39
- Risk scan: `risk-pattern-report.md`

**역할.** `POST /optimization/exit-policy`(라우트 `session0(mutating(...))` — 세션 · CSRF 는 라우트에서) 의 본체. 폼 모양 검증 → commander 배선 확인 → `action` 갈래: `apply`(capability 적용) · `rollback-preview` · 기본(preview).

**a216 편집 예정(design).** D2: `apply` 성공 뒤 결과 스냅숏 desired 의 `exit.common-policy` 가 config 와 다르면 `ExitPolicies.Save` 1회, D3: Save 실패를 redirect 안내에 적음, D5: 새 `action=sync-config` 갈래(스냅숏 desired 를 config 에 다시 쓰기).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 폼(`r.PostForm`) | `validateOptimizationForm` 이 허용한 필드만 | 브라우저 | B1 → 400, 아무것도 안 바뀜 |
| `c.opts.Optimization` | non-nil | Options | B2 → 501, legacy seam 으로 우회 안 함 |
| `action` | `apply` · `rollback-preview` · 빈 값 | 폼 | 그 밖의 값은 B1 에서 이미 400 |
| `capability` · `confirm` | preview 가 발급한 opaque 값 · `yes` | 폼 | 검사는 `Optimization.Apply` 안(B5) |

불변식: (1) 어느 갈래도 `c.opts.ExitPolicies.Save` 를 부르지 않음(AST calls 에 없음 — evidence §6) — a216 이 바꾸는 지점. (2) 확인 · capability · CAS 검사는 `Optimization.Apply` 안에 있고 이 함수는 그 결과만 봄.

## Branches and early returns

Exact AST return positions: 191:3, 196:3, 205:4, 216:4, 223:4, 233:4, 241:4

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 188:2` | 폼 검증 실패 | — | return(191) 400 `최적화 요청 필드 거부` | `TestOptimizationRejectsUnexpectedAndDuplicateFields` |
| B2 | `if at 193:2` | `Optimization` nil | — | return(196) 501 `legacy config seam으로 우회하지 않았다` | `TestOptimizationLifecycleUnwiredRefusesPOSTInsteadOfLegacyBypass` |
| B3 | `switch at 198:2` | `action` 갈래 선택 | — | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |
| B4 | `case at 199:2` | `apply` | `Optimization.Apply`(스냅숏 DB 쓰기) → 303 redirect + notice(desired/effective v · audit) | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |
| B5 | `if at 203:3` | `Apply` 오류 | `writeOptimizationApplyError`(425 · 412 등) | return(205) | `TestOptimizationApplyMapsCASConflictTo412WithoutRetry` |
| B6 | `case at 210:2` | `rollback-preview` | `PreviewRollback` → preview 렌더 | — | 시험 없음(콘솔 시험에 `rollback-preview` 요청 0 — rg 확인) |
| B7 | `if at 214:3` | rollback 숫자 · 카테고리 파싱 실패 | — | return(216) `ErrInvalidCandidate` | 시험 없음 |
| B8 | `if at 221:3` | `PreviewRollback` 오류 | — | return(223) | 시험 없음 |
| B9 | `case at 226:2` | 기본(preview) | `Optimization.Preview` → preview 렌더 | — | `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave` |
| B10 | `if at 231:3` | base · 카테고리 · key · option 누락/파싱 실패 | — | return(233) `ErrInvalidCandidate` | 시험 없음 |
| B11 | `if at 239:3` | `Preview` 오류(서버 미등록 option 등) | — | return(241) | `TestOptimizationLifecycleRejectsAClientInventedPolicy` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `validateOptimizationForm` | 필드 화이트리스트 | 오류 = 400(B1) | AST 188 |
| `c.opts.Optimization.Apply` | capability 1회 적용(확인 · CAS · 3초 대기 검사 포함) | 오류 그대로 `writeOptimizationApplyError`, 재시도 없음 | AST 200 |
| `c.writeOptimizationApplyError` | 적용 오류 → 상태 코드 | — | AST 204 |
| `c.redirectOptimization` | 303 + notice | — | AST 209 |
| `c.opts.Optimization.PreviewRollback` | 되돌리기 preview | 오류 = `writeOptimizationError` | AST 218 |
| `c.opts.Optimization.Preview` | 서버 preset preview | 오류 = `writeOptimizationError` | AST 235 |
| `c.renderOptimizationPreview` | preview 화면 | — | AST 225 · 243 |

## State mutations and fallbacks

- 쓰기는 `Optimization.Apply` 한 곳(스냅숏 DB · `optimization_audit`). config 파일 · 파일 audit 쓰기 0.
- fallback 없음 — 오류는 전부 거절 화면.

## Safety conclusion

- Safe edit boundary: `apply` 성공 뒤(B4 안, B5 통과 후)에만 config seam 호출을 더함, 새 `sync-config` 갈래는 switch 에 case 추가. B1 · B2 · rollback · preview 갈래 무변경.
- High-risk impact: yes(공통 익절 정책이 config 에 저장되는 유일한 콘솔 경로가 됨 → 다음 엔진 기동의 신규 포지션 익절 정책). 주문 · 손절 판정 경로 무편집.
- 순서 불변식(design D2): Save 는 Apply 성공 뒤에만 — 확인 안 한 요청이 config 를 바꾸면 안 됨.
