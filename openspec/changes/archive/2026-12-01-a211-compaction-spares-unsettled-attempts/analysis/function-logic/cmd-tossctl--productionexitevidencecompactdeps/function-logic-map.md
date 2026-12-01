# Function Logic Map: `productionExitEvidenceCompactDeps`

- Source: `cmd/tossctl/a206_exit_evidence_compact.go` (37-46, 편집 뒤 — base 35-43)
- Qualified: `productionExitEvidenceCompactDeps`
- Revision: `current` (편집 뒤, `source_sha256` 87b1d7aa1b22eba2…; base 파일 94865166c21585d6…)
- AST evidence: `ast.json` — AST branches 0 · returns 2(38:2 본 함수, 41:4 `acquire` 클로저)
- Risk scan: `risk-pattern-report.md`(일치 0)

**역할.** 정비 명령의 생산 의존성 묶음을 만듦. 생산 호출자 1(`newEngineExitEvidenceCompactCmd`), 시험 호출자 `a206Run` · `a211Run`.
a211 편집(design D3-5): 필드 `open: journal.Open` 한 줄 추가. 분기 · early return 없음.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| (없음) | — | — | — |

불변식: 돌려주는 묶음의 네 함수 값(`journalDir` · `acquire` · `clock` · `open`)은 모두 non-nil — `runEngineExitEvidenceCompact` B4 가 nil 을 거절함.

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | 직선 함수(AST branches 0) | 없음 | return 줄 38 묶음 반환(클로저 return 줄 41 는 `enginelock.Acquire` 결과 그대로) | `TestA206CompactApplyBacksUpEmptiesAndAudits` · `TestA211ApplyWritesAStartAndAnEndAuditLine`(생산 `open` 으로 실제 저널을 엶) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `enginelock.Acquire` | `acquire` 클로저 | 오류 그대로 | AST 41 |
| `clock.System` | 백업 이름 시각 | 없음 | AST 43 |
| `journal.Open`(값으로만 — 호출 아님) | `open` seam 의 생산 값 | 호출부(`runEngineExitEvidenceCompact` 171)에서 오류 처리 | 소스 44 |

## State mutations and fallbacks

- 없음.

## Safety conclusion

- Safe edit boundary: 필드 하나 추가. 생산 값은 a206 이 직접 부르던 `journal.Open` 그대로라 생산 동작 불변.
- High-risk impact: no(배선). seam 은 시험이 가로채는 자리일 뿐 생산 경로를 바꾸지 않음.
