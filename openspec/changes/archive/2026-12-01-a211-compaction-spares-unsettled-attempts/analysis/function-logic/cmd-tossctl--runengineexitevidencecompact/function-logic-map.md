# Function Logic Map: `runEngineExitEvidenceCompact`

- Source: `cmd/tossctl/a206_exit_evidence_compact.go` (101-200, 편집 뒤 — base 90-181)
- Qualified: `runEngineExitEvidenceCompact`
- Revision: `current` (편집 뒤, `source_sha256` 87b1d7aa1b22eba2…; base 파일 94865166c21585d6…)
- AST evidence: `ast.json` — AST branches 20 · returns 12. base AST 는 `analysis/ast-evidence/cmd-tossctl--runEngineExitEvidenceCompact.ast.json`(claims C1~C4)
- Risk scan: `risk-pattern-report.md`(일치 0)

**역할.** `tossctl engine exit-evidence-compact` 의 실행부. 승인 셋 확인 → 배선 확인 → 엔진 잠금 → dry-run(읽기 전용 집계) 또는
`--apply`(저널 존재 확인 → **시작 audit 줄** → 저널 열기 · 정비 · 닫기 → **끝 audit 줄** → 결과 출력). 생산 호출자 1(cobra `RunE`,
`newEngineExitEvidenceCompactCmdWithDeps`).
a211 편집(design D3): 배선 검사에 `deps.open == nil`, `journal.Open` 직접 호출을 `deps.open` seam 으로, audit 를 「백업이 있을 때 끝에서
한 줄」에서 「열기 전 시작 줄 + 시작 줄 뒤 모든 경로에서 끝 줄」로 바꿈. dry-run 갈래(B8~B11) 무변경.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `opts.apply` · `operator` · `approval` · `note` | `--apply` 면 셋 다 공백 아님 | cobra 플래그 | B3 → 110 거절(잠금 · 저널 전) |
| `deps.journalDir` · `acquire` · `clock` · `open` | 모두 non-nil | `productionExitEvidenceCompactDeps` | B4 → 115 `wiring is incomplete` |
| 엔진 잠금 | 엔진이 쥐지 않음 | `enginelock.Acquire` | B7 → 128 거절(아무것도 안 바뀜) |
| `<dir>/journal.db` | 있음(`--apply`) | 파일 시스템 | B12 → 154 거절(시작 줄 전) |
| `<dir>/audit.log` | 쓰기 가능 | 파일 시스템 | B14 → 166 거절 — 저널을 열지 않음 |

불변식(a211): (1) `--apply` 에서 `deps.open` 호출은 시작 줄 기록 성공 뒤에만 있음. (2) 시작 줄을 쓴 뒤 함수가 돌아가는 모든 경로는
190 의 끝 줄 `RecordAction` 을 지남(그 사이 return 0 — AST returns 166 다음은 192 · 196 · 199). (3) 끝 줄 쓰기 실패는 정비 결과와 `errors.Join`.

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 105:2` `opts.apply` | — | — | `TestA206CompactApplyNeedsTheApprovalTriple` |
| B2 | `range at 106:3` 승인 셋 순회 | — | — | 같음 |
| B3 | `if at 109:4` 빈 승인 값 | — | return 줄 110 `%s is required` | 같음 |
| B4 | `if at 114:2` 배선 nil(a211: `deps.open` 추가) | — | return 줄 115 `wiring is incomplete` | `TestA211IncompleteWiringWithoutOpenIsRefused` |
| B5 | `if at 118:2` ctx nil | ctx = Background | — | 시험 없음(cobra `ExecuteContext` 가 늘 ctx 를 줌 — 방어 fallback) |
| B6 | `if at 122:2` journalDir 오류 | — | return 줄 123 | 시험 없음(a206 이래 — a211 무변경) |
| B7 | `if at 127:2` 잠금 실패 | — | return 줄 128 `refused … stop the engine first` | `TestA206CompactRefusesWhileTheEngineHoldsTheLock` |
| B8 | `if at 134:2` dry-run | 읽기 전용 연결(-shm · 빈 -wal 만) | return 줄 149 | `TestA206CompactWithoutApplyWritesNothing` · `TestA211DryRunDoesNotCountSparedRows`(집계 술어) |
| B9 | `if at 137:3` OpenReadOnly 오류 | — | return 줄 138 | 시험 없음(a211 무변경) |
| B10 | `if at 141:3` Close 오류를 집계 오류가 없을 때만 채택 | — | — | 시험 없음(a211 무변경) |
| B11 | `if at 144:3` 집계 오류 | — | return 줄 145 | 시험 없음(a211 무변경) |
| B12 | `if at 153:2` 저널 파일 없음 | — | return 줄 154 `no journal` — 시작 줄 전 | `TestA206CompactApplyRefusesAMissingJournal`(디렉터리에 아무 파일도 안 생김 단언) |
| B13 | `if at 161:2` audit.Open 성공 → 시작 줄 `RecordAction`(162) | audit 시작 줄(Summary 빈 값 · `outcome=started`) | — | `TestA211ApplyWritesAStartAndAnEndAuditLine` |
| B14 | `if at 165:2` 시작 줄 실패(Open 또는 기록) | — | return 줄 166 `refused, nothing was changed` — `deps.open` 전 | `TestA211ApplyRefusesWhenTheStartLineCannotBeWritten`(open 호출 0 · 디렉터리 바이트 · 백업 0) |
| B15 | `if at 172:2` `deps.open` 오류 | compactErr 감쌈 | (끝 줄로 진행) | `TestA211APreBackupFailureStillWritesTheEndLine` |
| B16 | `else at 174:9` 열림 → `CompactClosedExitEvidence`(175) · `Close`(176) | 백업 · UPDATE · VACUUM · checkpoint(정비 본체) | (끝 줄로 진행) | `TestA211ApplyWritesAStartAndAnEndAuditLine` · `TestA211ABusyCheckpointAfterTheBackupStillWritesTheEndLine` |
| B17 | `if at 176:3` 정비 성공 뒤 Close 오류 | compactErr 설정 | (끝 줄로 진행) | 시험 없음(Close 실패 주입 seam 없음 — a206 과 같음) |
| B18 | `if at 187:2` compactErr 있음 | outcome = `failed: …` | — | `TestA211APreBackupFailureStillWritesTheEndLine` · `TestA211ABusyCheckpointAfterTheBackupStillWritesTheEndLine` |
| B19 | `if at 190:2` 끝 줄 기록 실패 | — | return 줄 192 `errors.Join(compactErr, recording the end audit line …)` | `TestA211AnUnwritableEndLineIsReportedAsAnError` |
| B20 | `if at 195:2` compactErr | — | return 줄 196 compactErr | `TestA211APreBackupFailureStillWritesTheEndLine` · busy 시험 |
| (정상) | 모두 통과 | 표준 출력 `compacted: …` | return 줄 199 | `TestA206CompactApplyBacksUpEmptiesAndAudits` · `TestA211ApplyWritesAStartAndAnEndAuditLine` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `deps.acquire`(생산 `enginelock.Acquire`) | 엔진 정지 확인 | 실패 = 거절, 재시도 없음 | AST 126 |
| `journal.OpenReadOnly` · `ExitEvidenceCompactionPlan` | dry-run 집계(`a206TargetSQL` 공유) | 오류 그대로 | AST 136 · 140 |
| `os.Stat` | 없는 파일에 새 원장을 만들지 않음 | 오류 = 거절 | AST 153 |
| `audit.Open` · `log.RecordAction`(시작) | 열기 전 시작 줄(fsync 포함 — audit.go Record) | 실패 = 거절, 저널 미접촉 | AST 159 · 162 |
| `deps.open`(생산 `journal.Open`) | 쓰기 연결(마이그레이션 포함 — 비목표) | 오류 = 끝 줄 `failed` | AST 171 |
| `j.CompactClosedExitEvidence` | 정비 본체(백업 → UPDATE → VACUUM → checkpoint → 재집계) | 실패 계약은 그 함수 주석 · claims C5 · C6 | AST 175 |
| `log.RecordAction`(끝) | 결과 · 백업 경로 · outcome | 실패 = `errors.Join` | AST 190 · 192 |

## State mutations and fallbacks

- audit 파일: 시작 줄 1 + 끝 줄 1(성공 · 실패 모두). 끝 줄 실패면 시작 줄만 — 명령이 오류로 보고.
- 저널: `deps.open` 이후에만(정비 본체). 시작 줄 실패 · 파일 없음 · 승인 · 잠금 · 배선 거절에서는 저널 미접촉.
- fallback: ctx nil → Background(B5) 하나.

## Safety conclusion

- Safe edit boundary: audit 순서 · seam 만 바뀜. 정비 본체 호출과 dry-run 갈래 · 잠금 · 승인 셋 거절은 무변경.
- High-risk impact: yes(원장 정비 명령) — 방향은 보수적: 시작 줄을 못 쓰면 이제 **아무것도 바꾸지 않음**(전에는 정비 뒤 audit 실패).
  엔진 · 콘솔 · 주문 경로에서 닿지 않음(호출자는 이 명령 하나).
