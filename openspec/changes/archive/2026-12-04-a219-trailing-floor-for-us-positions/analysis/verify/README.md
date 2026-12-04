# a219 3.3 · 4.2 — 검증 원문(로그는 worktree 밖 스크래치에 쓰고 복사, 스크래치 경로는 `<scratch>`)

Go 코드는 전부 HEAD `5b8fb8827`(3.2 GREEN). 전용 GOCACHE · TMPDIR = 스크래치.

| 파일 | 명령 | 결과 |
|---|---|---|
| `selected-tests.txt` | `go test -count=1 -v -tags tossos_testseams -run 'TestA218\|TestA219\|TestA150\|TestA163\|TestA166'` engine · journal · config · exitpolicy · accountbudgetruntime | rc 0 — PASS 157 줄 · FAIL 0 |
| `unit-untagged.txt` | `go test -timeout 45m -count=1` engine · journal · config · exitpolicy · audit · accountbudgetruntime(GOFLAGS=-trimpath) | journal · config · exitpolicy · audit · accountbudgetruntime ok, engine FAIL 6 — 전부 `-trimpath` 아티팩트(아래) |
| `unit-untagged-rerun.txt` | 그 6 시험만 GOFLAGS 없이 | rc 0 — 6 PASS |
| `unit-tagged.txt` | `go test -timeout 45m -count=1 -tags tossos_testseams` engine · journal · config(GOFLAGS=-trimpath) | journal · config ok, engine FAIL 6 — 같은 6 아티팩트 |
| `unit-tagged-rerun.txt` | 그 6 시험만 태그 · GOFLAGS 없이 | rc 0 — 6 PASS |
| `lint.txt` | `make lint`(gofmt · go vet · 태그 vet) | rc 0 |
| `validate-and-analysis.txt` | `openspec validate a219-… --strict`, `python3 tools/logic-map/check_analysis.py --change a219-…`, `generate_master_tracker.py --check`(HEAD `5eea4825b`) | valid · required 7 · evidence complete · tracker current |

**`-trimpath` 아티팩트.** 실패한 6 시험(`TestA087ProtectiveActionValuesFollowTypedActionSet` · `TestA087ProductionBoardAdmissionFlowIsOnlyLiteralNil` ·
`TestA087SubmitUsesOneChoiceAndMarksOnlyAfterPlace` · `TestA087RunSendsLowerLimitTokenBetweenObserveAndSleep` · `TestA111ObserverUsesClockLeaseHelpersForTheUseLease` ·
`TestA111FallbackSequenceRecoveryIsLazyAndPriceEvidenceUsesTheGateDuration`)은 `runtime.Caller` 나 `go list` 로 소스 파일 경로를 찾는데, `-trimpath` 는 그 경로를
모듈 경로(`github.com/…/exitloop.go`)로 바꿔 「no such file or directory」 가 남. GOFLAGS 없이 같은 시험을 돌리면 6 PASS(두 rerun 파일). a219 편집과 무관
(그 시험들이 읽는 판정 · 제출 구조는 편집하지 않음 — judge 는 주석 한 줄). 하네스(red · 변이 · 커버리지)는 소스 읽기 시험을 대상에 넣지 않아 `-trimpath` 를 그대로 씀.

## 실행하지 않은 범위

- `make test` · `make test-seams` · `make test-race` 전체, 전체 무태그 `go test ./...`: 사용자가 이 작업에서 전체 시험을 요청하지 않음. 대신 편집 패키지
  (app/engine · config · audit · exitpolicy 주석, schemas 설명문)와 그 직접 이웃(journal · accountbudgetruntime a166 census)을 패키지 전체로 돌림.
  engine 에 의존하는 다른 패키지(cmd/tossctl 등)는 이번에 안 돌림 — engine 의 내보낸 API · 시그니처 변경 없음(바뀐 시그니처 둘은 비공개 함수).
- `-race`: a219 는 동시성 경로를 바꾸지 않음(순수 계산 · 기존 defer 안 한 줄) — 안 돌림.
- `make gate` · `make sdd-sync` · `make sdd-check` · `--record-landing` · archive: 종결(5.x) 범위라 안 돎.
- 4.3 구현 적대 리뷰 · gstack review · 4.4 Manager 독립 검증: 이 구현자 범위 밖.
- 운영 저널 · 설정 · 콘솔: 접근 안 함(합성 고정물만). 토글 flip · 배포 · 이미지 없음.

## 4.3 구현 리뷰 처분 반영 뒤 재검증(2026-12-04, Go 코드 HEAD `caccd3cf7`, GOFLAGS 없음 · 출력은 `rtk proxy` 원문)

| 파일 | 명령 | 결과 |
|---|---|---|
| `review-selected-untagged.txt` | `go test -count=1 -v -run 'TestA218\|TestA219' ./internal/app/engine` | rc 0 — 최상위 PASS 24 · FAIL 0 |
| `review-selected-tagged.txt` | 같은 것 + `-tags tossos_testseams` | rc 0 — 최상위 PASS 47 · FAIL 0(새 `TestA219USEntryTriggerBoundaryStillNeedsTheBreakEvenMargin` 포함) |
| `review-vet.txt` | `go vet ./internal/app/engine` · `go vet -tags tossos_testseams ./internal/app/engine` | rc 0 · rc 0 |
| `review-lint.txt` | `make lint`(gofmt · go vet ./... · 태그 vet ./...) | rc 0 |
| `review-validate-and-analysis.txt` | `openspec validate a219-… --strict` · `check_analysis.py --change a219-…` · `generate_master_tracker.py` 뒤 `--check`(처분 문서 커밋 뒤 깨끗한 트리) | 그 파일 참조 |

- 변이 M12 · M13 수리 전후 판정: `analysis/mutation/ledger.md` 끝 절(`ledger-review-pre.json` · `ledger-review-post.json`).
- 이번에 안 돌린 범위: 편집 패키지 전체 재실행 — 바뀐 Go 는 시험 파일 하나와 const 블록 주석 한 줄뿐이라, 4.2 의 패키지 전체 실행(`5b8fb8827`) 뒤 생산 코드 동작 변경 0.
  그 밖의 미실행 범위는 위 「실행하지 않은 범위」 와 같음.
