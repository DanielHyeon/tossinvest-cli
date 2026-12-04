# a222 3.3 · 4.1 · 4.2 — 검증 원문(로그는 worktree 밖 스크래치에 쓰고 복사)

생산 Go 코드는 3.2 GREEN `4def38ff2`. 그 뒤 Go 편집은 술어 표 시험 3 행(`08c87d9d8`)뿐. GOFLAGS 없음(`-trimpath` 안 씀), 출력은 `rtk proxy` 원문.

| 파일 | 명령 | 결과 |
|---|---|---|
| `../tdd/red.txt` | `go test -count=1 -v -run '^TestA222' ./internal/app/engine/`(생산 무편집) | rc 1 — RED 9 함수 FAIL, 불변식 고정 5 PASS(분류는 파일 머리) |
| `../tdd/green.txt` | 같은 명령 + `go test ./internal/obs/`(생산 편집 뒤) | 둘 다 rc 0 |
| `package-tests.txt` | 무태그 · `-tags tossos_testseams` 각각 app/engine(패키지 전체) · cmd/tossctl · position · official · enginewatch · obs | 무태그 rc 0(6 ok, engine 1018.9s) · 태그 rc 0(6 ok, engine 1246.1s) |
| `lint.txt` | `make lint`(gofmt · go vet ./... · 태그 vet ./...) | rc 0 |
| `validate-and-analysis.txt` | `openspec validate a222-… --strict` · `check_analysis.py --change a222-…` | valid rc 0 · required 3 · evidence complete rc 0 |
| `../harness/btm-coverage-post.*` | `harness/btm_coverage_post.py`(편집 후 커버리지 117 시험) | 전부 rc 0 — 번들 3 재생성(`harness/gen_flm_post.py`) |
| `../mutation/ledger.md` | `harness/mutation_ledger.py`(M1~M20, 한 번에 하나, 사본) | CAUGHT 22 · SURVIVED 0 · 무변이 대조군 GREEN · worktree sha 불변 |

패키지 무태그 판은 술어 표 3 행 추가(시험만) 전에 컴파일됐고, 태그 판 · 변이 · 커버리지는 그 뒤 판이다. 생산 코드는 모두 같다.

## 실행하지 않은 범위

- `make test` · `make test-seams` · `make test-race` 전체, 무태그 `go test ./...` 전체: 이 작업에서 전체 시험 요청 없음. 편집 패키지(app/engine · obs)와 그 소비자(cmd/tossctl)·지시 범위(position · official)·event.go 를 읽는 enginewatch 는 패키지 전체로 무태그 · 태그 둘 다 돌림.
- `-race`: 새 래치 map 은 ObserveOnce goroutine 소유(다른 관측자 map 과 같은 소유 규칙) — 동시성 경로 무변이라 안 돌림.
- `make gate` · `make sdd-sync` · `make sdd-check` · `--record-landing` · archive: 종결(5.x) 범위라 안 돎.
- 4.3 구현 적대 리뷰 · gstack review · 4.4 Manager 독립 검증 · 4.5 issues: 이 구현자 범위 밖.
- 운영 저널 · 설정 · 콘솔: 접근 안 함(합성 고정물만). 토글 flip · 배포 · 이미지 없음.
