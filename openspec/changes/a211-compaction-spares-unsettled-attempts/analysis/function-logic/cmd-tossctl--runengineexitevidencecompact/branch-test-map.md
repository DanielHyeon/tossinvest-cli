# Branch Test Map: `runEngineExitEvidenceCompact`

- Source: `cmd/tossctl/a206_exit_evidence_compact.go` (101-200) — 편집 뒤. AST branches 20.
- RED 원문: `analysis/red.out.txt`. 변이: `analysis/mutation-ledger.md`(M5 · M6 · M7a · M7b).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 105:2` | `--apply` 승인 셋 검사 진입 | `TestA206CompactApplyNeedsTheApprovalTriple` | 해당 없음(a206 시험) | PASS |
| B2 | `range at 106:3` | 셋 순회 | 같음 | 해당 없음 | PASS |
| B3 | `if at 109:4` | 빈 값 거절 | 같음 | 해당 없음 | PASS |
| B4 | `if at 114:2` | `open` nil 배선 거절 | `TestA211IncompleteWiringWithoutOpenIsRefused` | 해당 없음(seam 신설과 같은 커밋 — 사후 시험) | PASS |
| B5 | `if at 118:2` | ctx nil fallback | 시험 없음 | — | — |
| B6 | `if at 122:2` | journalDir 오류 | 시험 없음(a211 무변경) | — | — |
| B7 | `if at 127:2` | 엔진 잠금 보유 중 거절 | `TestA206CompactRefusesWhileTheEngineHoldsTheLock` | 해당 없음 | PASS |
| B8 | `if at 134:2` | dry-run 쓰기 0 | `TestA206CompactWithoutApplyWritesNothing` | 해당 없음 | PASS |
| B9 | `if at 137:3` | OpenReadOnly 오류 | 시험 없음(a211 무변경) | — | — |
| B10 | `if at 141:3` | Close 오류 채택 | 시험 없음(a211 무변경) | — | — |
| B11 | `if at 144:3` | 집계 오류 | 시험 없음(a211 무변경) | — | — |
| B12 | `if at 153:2` | 저널 없음 거절(시작 줄 전) | `TestA206CompactApplyRefusesAMissingJournal` | 해당 없음 | PASS(디렉터리 빈 채) |
| B13 | `if at 161:2` | 시작 줄 기록 | `TestA211ApplyWritesAStartAndAnEndAuditLine` | base FAIL 「audit has 1 lines, want 2」 | PASS |
| B14 | `if at 165:2` | 시작 줄 실패 → 거절 · open 0 | `TestA211ApplyRefusesWhenTheStartLineCannotBeWritten` | base 컴파일 실패(`d.open undefined`) | PASS |
| B15 | `if at 172:2` | 열기 실패 → 끝 줄 failed | `TestA211APreBackupFailureStillWritesTheEndLine` | base 컴파일 실패(`d.open undefined`) | PASS |
| B16 | `else at 174:9` | 정비 본체 | `TestA211ApplyWritesAStartAndAnEndAuditLine` · `TestA211ABusyCheckpointAfterTheBackupStillWritesTheEndLine` | 위와 같음 | PASS |
| B17 | `if at 176:3` | Close 오류 | 시험 없음(주입 seam 없음) | — | — |
| B18 | `if at 187:2` | outcome failed | `TestA211APreBackupFailureStillWritesTheEndLine` · `TestA211ABusyCheckpointAfterTheBackupStillWritesTheEndLine` | 위와 같음 | PASS |
| B19 | `if at 190:2` | 끝 줄 실패 → errors.Join | `TestA211AnUnwritableEndLineIsReportedAsAnError` | 해당 없음(사후 시험) | PASS |
| B20 | `if at 195:2` | 실패 반환 | `TestA211APreBackupFailureStillWritesTheEndLine` | 위와 같음 | PASS |
