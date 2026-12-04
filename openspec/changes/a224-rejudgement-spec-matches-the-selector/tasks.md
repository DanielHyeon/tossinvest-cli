# a224 Tasks

> 문서(spec) 만. 생산 코드 · 시험 · 설정 · 스키마 변경 없음. 운영 반영 불필요.
> 사용자 「모두 다 진행」(2026-12-04, a220 issues I1~I5 · US 통화 후보 전부). 리뷰 최대 2회. 로그는 worktree 밖.

## 1. 증거

- [ ] 1.1 `tools/logic-map` AST: `internal/journal/exit_snapshot.go` `ExitSnapshotQuarantine.NeedsReJudgement` 와 그 생산 호출자(`internal/app/engine/exitloop.go` workingSet 의 `!q.NeedsReJudgement()` 자리) — `analysis/ast-evidence/` + INDEX.md. design D1~D3 이 AST 와 맞는지 대조(틀리면 보고 후 정지).
- [ ] 1.2 Story `STORY-TOS-a224`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성.

## 2. 검증

- [ ] 2.1 `openspec validate --strict`, design 「검증」 의 기존 시험 실행 결과를 `analysis/verify/` 에.
- [ ] 2.2 적대 리뷰(spec 문장 ↔ 코드 · 시험 대조) → gstack review — `review.md`(변이 원장 · 다중 리뷰 not-applicable 사유 포함, a220 I2 처분 기록).
- [ ] 2.3 Manager 검증.

## 3. 종결

- [ ] 3.1 착지 기록 → origin/main merge(필요 시) → 완료 게이트 → archive → Story 경로 · PM sync.
