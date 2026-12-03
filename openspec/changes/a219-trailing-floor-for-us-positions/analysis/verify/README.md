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
