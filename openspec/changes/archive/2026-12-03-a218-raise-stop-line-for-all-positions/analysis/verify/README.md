# a218 4.2 — 검증 원문(로그는 worktree 밖 스크래치에 쓰고 복사)

| 파일 | 명령 | 결과 |
|---|---|---|
| `selected-tests.txt` | `go test -count=1 -v -tags tossos_testseams -run 'TestA218\|TestA150\|TestA163\|TestA166\|TestA197\|TestSchemaTablesAndColumns\|TestA217MigrationV36ToV37\|TestSaveCommonExitPolicy'` engine · journal · config · exitpolicy · accountbudgetruntime | rc 0 (PASS 270 줄) |
| `unit-untagged-all.txt` | `go test -timeout 30m -count=1 ./...`(Manager 가 이 change 에 허락한 전체 무태그 단위 시험 — 완료 게이트 아님) | 1 패키지 실패: `tools/a112-mb-us-source` 2 시험 「compiled input is not approved」 — 그 수집기의 신원 검사가 **미추적** 새 .go(GREEN 커밋 전 실행)를 거절한 것 |
| `unit-a112-rerun.txt` | GREEN 커밋 뒤 `go test -count=1 ./tools/a112-mb-us-source` | rc 0 |
| `test-seams-relevant.txt` | `go test -timeout 45m -count=1 -tags tossos_testseams` — 태그 시험 파일이 있고 바뀐 패키지(journal · obs · audit · config · exitpolicy · app/engine)에 `go list -deps -test` 로 의존하는 7 패키지(cmd/tossctl · app/engine · execgw · journal · strategycoordinator · strategyproposal · strategyrouter) | rc 0 |
| `race-a218.txt` | `go test -race -count=1 -tags tossos_testseams -run TestA218 ./internal/app/engine ./internal/journal` | rc 0 |
| `lint.txt` | `make lint`(gofmt · go vet · 태그 vet) | rc 0 |
| `validate-and-analysis.txt` | `openspec validate a218-… --strict`, `python3 tools/logic-map/check_analysis.py --change a218-…` | valid · evidence complete(required 11) |

## 실행하지 않은 범위

- `make test-race` 전체: a218 은 엔진 동시성 시험(RACE_ENGINE_TESTS)을 만지지 않음 — a218 시험만 -race 로 돎.
- `make test-seams` 전체: 바뀐 패키지에 의존하지 않는 태그 패키지 10(continuationlane · offlinecontinuation · reversallane · risk · riskbucket · strategyaccount ·
  strategyarbiter · strategyflow · strategyworker · weeklyvaluelane) — `go list -deps -test` 로 의존 0 확인.
- `make gate` · `make sdd-sync` · `make sdd-check` · `--record-landing`: 종결(5.x) 범위라 안 돎.
- 운영 저널 · 설정 · 콘솔 화면: 접근 안 함(합성 고정물만). 토글 flip · 배포 · 이미지 없음.

## 구현 리뷰 r1 처분 뒤 재검증(`r1/`, HEAD `11c1df0c7` + 문서)

| 파일 | 명령 | 결과 |
|---|---|---|
| `r1/selected-tests.txt` | 위 선택 시험과 같은 명령 | rc 0 |
| `r1/tagged-engine-journal-config-budget.txt` | `go test -timeout 45m -count=1 -tags tossos_testseams ./internal/app/engine ./internal/journal ./internal/config ./internal/accountbudgetruntime` | rc 0 |
| `r1/lint.txt` | `make lint` | rc 0 |
| `r1/validate-and-analysis.txt` | openspec strict · check_analysis | valid · evidence complete |

r1 뒤 미실행: 전체 무태그 `go test ./...` · cmd/tossctl · execgw · strategy 태그 시험은 다시 돌리지 않음(r1 수리는 engine · journal 파일만 바꿈 — 첫 검증은 위 표).

## gstack 리뷰 처분 뒤 재검증(`gstack/`, HEAD `7a5fc9add` + 재생성 번들)

| 파일 | 명령 | 결과 |
|---|---|---|
| `gstack/selected-tests.txt` | 위 선택 시험과 같은 명령(태그 — app/engine a218 시험 · 눌림 기록 engine/journal 포함) | rc 0 |
| `gstack/lint.txt` | `make lint` | rc 0 |
| `gstack/validate-and-analysis.txt` | openspec strict · check_analysis(번들 11 재생성 뒤) | valid · evidence complete |

gstack 뒤 미실행: 태그 패키지 전체 · 전체 무태그 · race · 변이 재실행(P3-1 은 로그 묶기 · 분류만 — 판정 · 기록 경로 무변, 바뀐 자리를 쓰는 변이 없음).
