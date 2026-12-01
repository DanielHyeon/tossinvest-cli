# Branch Test Map: `newEngineExitEvidenceCompactCmdWithDeps`

- Source: `cmd/tossctl/a206_exit_evidence_compact.go` (57-99) — 편집 뒤. AST branches 0 — 직선 함수라 B1 = 정상 경로 한 행.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | 직선(분기 0) | 명령 생성 · mutating 표지 · 실행 | `TestA206CompactCommandIsMutatingAndAttached` · `TestA211ApplyWritesAStartAndAnEndAuditLine` | 해당 없음(도움말 문자열 편집) | PASS |
