# a211 코드 문맥 대조

기준 commit: `26c0603c7`(base-commit.txt, a206 병합 직후 main).

## 질의와 결과

| 질의 | 도구 | 결과 |
|---|---|---|
| `codegraph affected cmd/tossctl/a206_exit_evidence_compact.go internal/journal/a206_exit_evidence_compact.go --filter '*_test.go'` | CodeGraph 1.6.0, primary checkout `26c0603c7` 에서 `codegraph sync` 뒤(2026-12-01) | 시험 파일 1,041 — 패키지 단위 전이 의존(tools/ · cmd/ 전반)이고, 직접 대상은 `cmd/tossctl/a206_exit_evidence_compact_test.go` · `internal/journal/a206_exit_evidence_compact_test.go` 둘로 rg 와 일치. sync 전 실행은 「없음」(색인이 a206 병합 전)이라 버림 |
| CodeGraphContext | — | not-applicable: advisory 이고 이 change 의 질문(술어 SQL · 한 명령의 audit 순서)은 CodeGraph + rg + AST 로 닫힘. 전제 P 의 호출 사슬은 tasks 2.1 이 CodeGraph 호출자 + AST 로 증명 |
| `rg -l 'ExitEvidenceCompact\|exitEvidenceCompact\|CompactClosedExitEvidence\|a206TargetSQL\|newEngineExitEvidenceCompactCmd\|auditActionExitEvidenceCompact' --glob '*.go'` | rg | 6 파일: 두 생산 파일 · 두 시험 파일 · `cmd/tossctl/engine.go`(명령 부착 한 줄) · `internal/journal/readonly_test.go`(ReadOnly 허용 메서드 집합) |
| `rg -n 'a206TargetSQL'` | rg | 정의 1(49) · 사용 2 — 집계 `exitEvidenceCompactionPlanQ`(88) 와 UPDATE 대상 표 `emptyClosedExitEvidenceTx`(197). 술어를 고치면 dry-run 집계와 적용이 함께 바뀜 |
| audit action 문자열 `journal.exit_evidence_compact` 의 생산 소비자 | rg | 0 — 쓰는 곳은 명령 하나, 읽는 생산 코드 없음(운영자 grep 용) |

## 시험 영향

- `cmd/tossctl/a206_exit_evidence_compact_test.go:200` `TestA206CompactApplyBacksUpEmptiesAndAudits` 는 audit 줄 `len(entries) != 1` 을
  단언함 → 선기록으로 2 줄이 되므로 이 함수 본문을 고쳐야 하고 gate ⑤ 번들이 필요함.
- `internal/journal/a206_exit_evidence_compact_test.go:139-145` 의 `newA206Fixture` U 행은 RECORDED attempt(공유 헬퍼 `insertAttempt`,
  `schema_test.go:755`)를 대상으로 기대함 → 새 술어에서 깨짐. design D4 처분: U 를 해소 상태로 옮기고 RECORDED 는 T1 로, 공유 헬퍼는 그대로
  (proposal-freeze 1회차 gstack P2-1 · 적대적 P3-3).

## 결론

생산 호출 경로는 사람이 실행하는 명령 하나뿐이고 자동 경로(엔진 · 콘솔 · API)에서 닿는 곳은 0 이다. CodeGraph 는 primary
sync 뒤 다시 돌려 rg 와 대조했다.
