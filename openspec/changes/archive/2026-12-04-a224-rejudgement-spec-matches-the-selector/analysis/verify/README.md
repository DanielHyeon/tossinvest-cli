# a224 2.1 — 검증 기록

HEAD `6aa81a380`(측정 시점 worktree 의 생산 코드 · 시험 diff 0), `go1.26.5 linux/amd64`, openspec `1.16.0`.
출력은 `rtk proxy` 로 잘리지 않은 원문이다.

| 파일 | 명령 | rc | 결과 |
|---|---|---|---|
| `validate.txt` | `openspec validate a224-rejudgement-spec-matches-the-selector --strict` | 0 | `Change 'a224-rejudgement-spec-matches-the-selector' is valid` |
| `tests.txt` | `go test ./internal/journal/ -run 'TestARollback\|TestAnUnknownRevision\|TestAQuarantineTheSelectorNeverDecided' -count=1 -v`(design 「검증」) | 0 | PASS 3 함수(+ 하위 2): `TestARollbackDoesNotLetAnOlderSelectorOverturnANewerRefusal` · `TestAnUnknownRevisionStillEarnsItsOneReJudgement` · `TestAQuarantineTheSelectorNeverDecidedIsNotReJudged`(`/stored_snapshot_corrupt` · `/legacy_policy_identity_unknown`) |
| `tests-supplementary.txt` | journal 4 · engine 3 함수(정규식은 파일 안) — design 「검증」 밖, 아래 대조표의 나머지 시나리오용 | 0 · 0 | journal PASS 4, engine PASS 3 |
| `review-tests.txt`(2.2, HEAD `47cf32fa9`) | engine `TestTheReJudgementRetryIsSpentByTheAttempt` · journal `TestARollback\|TestAnUnknownRevision\|TestAQuarantineTheSelectorNeverDecided\|TestAQuarantineFromTheCurrentSelector`, + `openspec validate --strict` 재측정(리뷰 1회차 spec 재작성 뒤), + 첫 engine 시험의 `-coverprofile` 블록 | 0 · 0 · 0 · 0 | engine PASS 1, journal PASS 4(+ 하위 2), validate valid. 커버리지: `exit_snapshot.go:901-903`(SELECTOR_REVISED 해제) 1회 · `exit_state.go:549`(선택 거부) 0회 — 아래 「재판정 시도가 복구 선택 전에 끝난다」 행 |

## 시나리오 ↔ 시험 대조

시험 위치: J = `internal/journal/a084b_rejudgement_eligibility_test.go`, JS = `internal/journal/a084_quarantine_selector_test.go`,
E = `internal/app/engine/a084_quarantine_rejudge_test.go`, E220 = `internal/app/engine/a220_same_stage_recovery_test.go`.
「a224 변경」 열: 이 change 의 delta 가 시나리오를 새로 더했는지(신규) · 문구를 바꿨는지(수정) · 그대로인지(유지).

| 시나리오 | a224 변경 | 고정하는 시험 | 고정하는 것 · 한계 |
|---|---|---|---|
| 결함을 고친 빌드가 그 결함이 만든 격리를 만난다 | 수정(「다르고」 → 선택기 사유 · 「낮고」) | E `TestASupersededQuarantineIsReJudgedAndReleased`, E220 `TestA220RevisionTwoQuarantineIsReJudgedAndReleased` | E: 개정 없음의 `ambiguous_recovery` 격리가 재판정돼 `SELECTOR_REVISED` 로 닫히고(행 1개), 다음 관측에서 `Judged > 0` · 거부 경보 0. E220: 개정 2 격리가 `SELECTOR_REVISED` 로 닫히고 재판정 주기에 기대 주문이 발의됨. 「같은 트랜잭션」은 이 둘이 직접 재지 않는다(아래 「해제만 되고 판정이 실패한다」 행) |
| 개정 기록이 없는 과거 격리 | 수정(「다른 것」 → 「가장 낮은 개정」) | J `TestAnUnknownRevisionStillEarnsItsOneReJudgement`, JS `TestAQuarantineWrittenBeforeTheColumnReadsAsUnknown` | NULL → 0 으로 읽히고(JS) `NeedsReJudgement()` 가 참(J) |
| 롤백한 빌드가 더 새 선택기의 격리를 만난다 | 신규 | J `TestARollbackDoesNotLetAnOlderSelectorOverturnANewerRefusal` | 개정 `RecoverySelectorRevision+1` 의 `ambiguous_recovery` 격리에서 `NeedsReJudgement()` 가 거짓. **한계**: 엔진 수준(판정 제외 · 격리 유지)은 개정 +1 로 직접 돌리는 시험이 없다 — 같은 `workingSet` B24(L717) 갈래를 E `TestAQuarantineThisSelectorWroteIsStillSkipped`(같은 개정)가 지나고, 갈래 선택은 술어 하나라 1.1 AST 로 등가를 본 것이다 |
| 선택기를 거치지 않은 사유의 격리 | 신규 | J `TestAQuarantineTheSelectorNeverDecidedIsNotReJudged`(하위 2), J `TestAnOperatorOnlyQuarantineSurvivesAGenuineReJudgement` | 개정 NULL(=재판정 자격이 가장 넓은 값)에서도 두 사유 모두 `NeedsReJudgement()` 거짓; 정확한 버전의 재판정 해제 도우미도 `stored_snapshot_corrupt` 를 풀지 못함(운영자 확인만). 개정 = 현재 · 높음 은 `&&` 둘째 항으로 거짓이라 따로 돌리지 않음(1.1 AST) |
| 원인이 아직 남아 있다 | 수정(WHEN 「다른」 → 「낮은」, THEN 리뷰 1회차 P1: 「기존 격리 닫고 새 격리」 → 「기존 행이 현재 개정으로 각인된 채 활성 · 새 행 없음」) | **고정 시험 없음**(2.2 확인). JS `TestANewQuarantineRecordsTheSelectorThatJudgedIt` 는 새 격리가 현재 개정으로 기록되는 것만 봄 | 거부 경로(`exit_state.go:549-559` → `quarantineExitSnapshotTx` 활성 행 반환 `exit_snapshot.go:554-566`)로 끝나는 재판정에서 행 1개 · `released_at` NULL · `selector_revision` = 현재 · 주문 없음을 단언하는 시험이 없다. E `TestASupersededQuarantineIsReJudgedAndReleased` 의 행 수 단언은 성공 경로뿐. 이름 검색 범위: `internal/**/*_test.go` 의 `func Test` 중 rejudg · superseded · quarantine(review.md 「gstack review」 G1) |
| 재판정 시도가 복구 선택 전에 끝난다 | 신규(리뷰 1회차 P2-1) | E `TestTheReJudgementRetryIsSpentByTheAttempt`(`internal/app/engine/a084b_rejudge_bound_test.go:47`) — `review-tests.txt` PASS | **이 시나리오를 고정하지 못한다**(2.2 커버리지 실측). 시험은 같은 시세로 「판정이 기록 전에 반환」을 의도하지만, 실측 HEAD `47cf32fa9` 에서는 각인(`exitloop.go:1050-1061` 1회) 뒤 복구 선택이 후보를 골라 `SELECTOR_REVISED` 해제(`exit_snapshot.go:901-903` 1회, 거부 `exit_state.go:549` 0회)까지 가고, 시험은 `if !active { return }`(:71-73)로 단언 없이 통과한다. 또 WHEN 의 「오류로」 끝남이 아니라 비오류 경로를 겨냥하고, 「다음 주기부터 다시 재판정되지 않는다」(다음 관측)를 재지 않는다. 각인이 선택 앞이라는 순서는 코드(`judge` L1050-1063 → `record` → `recordExitJudgementTx` L548)와 a220 아카이브 AST(같은 sha)로만 본다(review.md G1 · G2) |
| 같은 개정은 두 번 시도하지 않는다 | 유지 | JS `TestAQuarantineFromTheCurrentSelectorIsNotReJudged`, E `TestAQuarantineThisSelectorWroteIsStillSkipped` | 현재 개정 격리의 술어 거짓(JS), 엔진에서 고점 불변 · 거부 경보 ≥1 · 격리 유지(E) |
| 해제만 되고 판정이 실패한다 | 유지 | 이 task 에서 찾지 않음 | 위와 같은 이름 검색 범위에서 대응 시험 이름이 잡히지 않았다 — 「없음」이 아니라 「이 검색으로 안 봤음」 |
