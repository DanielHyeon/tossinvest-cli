# a224 design — spec 문구만 코드에 맞춘다

## 결정

- D1 방향: 「다르면」 → 「현재보다 낮으면(기록 없음 = 가장 낮음)」. 근거는 `NeedsReJudgement` 의 `q.SelectorRevision < exitpolicy.RecoverySelectorRevision`
  (분기 근거는 1.1 의 `tools/logic-map` AST 산출물로 고정한다 — 손으로 읽은 주장 아님).
- D2 사유: 재판정 대상은 `QuarantineReasonAmbiguousRecovery` 만. 같은 식의 첫 항.
- D3 호출자: `workingSet`(`internal/app/engine/exitloop.go` `active && !q.NeedsReJudgement()`) 가 재판정 대상이 아닌 활성 격리를 판정 대상에서 뺀다 — 1.1 에서 AST 로 확인.
- D4 a220 I2: 아카이브 편집 없음(proposal 「a220 I2 처분」).

## 검증

- `openspec validate --strict`.
- 기존 시험이 새 문장을 고정하는지 대조: `internal/journal/a084b_rejudgement_eligibility_test.go` 의 `TestARollbackDoesNotLetAnOlderSelectorOverturnANewerRefusal`(높은 개정 미재판정) ·
  `TestAnUnknownRevisionStillEarnsItsOneReJudgement`(기록 없음) · `TestAQuarantineTheSelectorNeverDecidedIsNotReJudged`(선택기 밖 사유).
  `go test ./internal/journal/ -run 'TestARollback|TestAnUnknownRevision|TestAQuarantineTheSelectorNeverDecided' -count=1` 실행 결과를 남긴다.
- 생산 코드 diff 0 → 변이 원장 · 다중 적대 리뷰는 not-applicable(비례 원칙: 문서만). 적대 리뷰 1회(spec ↔ 코드 대조) + gstack review.
