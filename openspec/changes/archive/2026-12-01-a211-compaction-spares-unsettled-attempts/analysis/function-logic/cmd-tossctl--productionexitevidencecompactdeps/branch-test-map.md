# Branch Test Map: `productionExitEvidenceCompactDeps`

- Source: `cmd/tossctl/a206_exit_evidence_compact.go` (37-46) — 편집 뒤. AST branches 0 — 직선 함수라 B1 = 정상 경로 한 행.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | 직선(분기 0) | 생산 묶음(생산 `open` = `journal.Open`)으로 적용 성공 | `TestA211ApplyWritesAStartAndAnEndAuditLine` · `TestA206CompactApplyBacksUpEmptiesAndAudits` | 해당 없음(필드 추가 — 없으면 컴파일 실패) | PASS |
