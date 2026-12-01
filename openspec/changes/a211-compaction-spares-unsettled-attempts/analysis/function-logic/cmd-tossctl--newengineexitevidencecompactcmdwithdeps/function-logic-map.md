# Function Logic Map: `newEngineExitEvidenceCompactCmdWithDeps`

- Source: `cmd/tossctl/a206_exit_evidence_compact.go` (57-99, 편집 뒤 — base 54-88)
- Qualified: `newEngineExitEvidenceCompactCmdWithDeps`
- Revision: `current` (편집 뒤, `source_sha256` e73ba74e93281e9f…; base 파일 94865166c21585d6…)
- AST evidence: `ast.json` — AST branches 0 · returns 2(91:4 `RunE` 클로저, 98:2 본 함수)
- Risk scan: `risk-pattern-report.md`(일치 0)

**역할.** cobra 명령(`exit-evidence-compact`)을 만들고 플래그 넷을 붙임. 생산 호출자 1(`newEngineExitEvidenceCompactCmd`), 시험 `a206Run` · `a211Run`.
a211 편집(design D3-6): 도움말 `Long` 문자열만 새 술어(해소 상태 허용 목록 · 미해소 · intent 행만 있는 행 제외)와 audit 계약(시작 줄 ·
모든 경로 끝 줄 · 짝 없는 시작 줄의 뜻)에 맞춤. 분기 · 플래그 · 표지(`mutating: true`) 무변경.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `root` | `*rootOptions` | `newEngineCmd` | 생성 시점에는 읽지 않음 |
| `deps` | 묶음 | `productionExitEvidenceCompactDeps` 또는 시험 | `RunE` 에서 B4 가 검사 |

불변식: `Annotations["mutating"] == "true"`(대화형 에이전트 자동 실행 금지 표지).

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | 직선 함수(AST branches 0) | 지역 `cmd` · 플래그 등록 | return 줄 98 `return cmd`, 클로저 return 줄 91 는 `runEngineExitEvidenceCompact` 결과 | `TestA206CompactCommandIsMutatingAndAttached` · 명령을 실행하는 a206 · a211 cmd 시험 전부 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.TrimSpace` | `Long` 정리 | 없음 | AST 62 |
| `runEngineExitEvidenceCompact` | `RunE` | 오류 그대로 | AST 91 |
| `cmd.Flags().BoolVar/StringVar` | 플래그 넷 | 없음 | AST 94-97 |

## State mutations and fallbacks

- 지역 `cmd` 만 만듦. fallback 없음.

## Safety conclusion

- Safe edit boundary: 도움말 문자열만 바뀜. 동작 · 플래그 · 표지 무변경.
- High-risk impact: no(문서 문자열). 운영자가 읽는 계약 설명이 실제 술어 · audit 동작과 같아짐.
