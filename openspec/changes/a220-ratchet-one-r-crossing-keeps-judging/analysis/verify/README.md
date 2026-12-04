# a220 3.3 · 4.2 — 검증 원문(로그는 worktree 밖 스크래치에 쓰고 복사)

Go 코드는 전부 HEAD `d734beead`(3.2 GREEN). 이후 커밋은 문서 · 하네스 · 원장뿐. GOFLAGS 없음(`-trimpath` 안 씀), 출력은 `rtk proxy` 원문.

| 파일 | 명령 | 결과 |
|---|---|---|
| `../tdd/green.txt` | 선택 시험 15 개(`-run 'TestA220\|TestRecoveryRefusesCrossedAxesAndPolicyDrift'`, 명령은 `../tdd/red.txt` 머리) exitpolicy · journal · engine | 전부 PASS |
| `package-tests.txt` | `go test -count=1 -timeout 60m` exitpolicy · journal · app/engine · exitquarantine · console · cmd/tossctl(무태그), 이어서 `-tags tossos_testseams` exitpolicy · journal · app/engine | `rc_untagged=0`(6 패키지 ok) · `rc_tagged=0`(3 패키지 ok) |
| `lint.txt` | `make lint`(gofmt · go vet ./... · 태그 vet ./...) | rc 0 |
| `validate-and-analysis.txt` | `openspec validate a220-… --strict` · `python3 tools/logic-map/check_analysis.py --change a220-…` · `generate_master_tracker.py` 뒤 `--check` | valid · required 3 · evidence complete · tracker current(모두 rc 0) |
| `../mutation/ledger.md` | `analysis/harness/mutation_ledger.py` | CAUGHT 11 · SURVIVED 1(M11 도달 불가 동등) · 무변이 대조군 GREEN · worktree sha 불변 |

## 실행하지 않은 범위

- `make test` · `make test-seams` · `make test-race` 전체, 전체 무태그 `go test ./...`: 이 작업에서 전체 시험 요청 없음. 편집 패키지(exitpolicy)와 그 소비자(journal · app/engine · exitquarantine · console · cmd/tossctl)는 패키지 전체로 돌림, 태그 판은 exitpolicy · journal · app/engine 만.
- `-race`: a220 은 순수 비교 함수와 상수만 바꿈(동시성 경로 무변) — 안 돌림.
- `make gate` · `make sdd-sync` · `make sdd-check` · `--record-landing` · archive: 종결(5.x) 범위라 안 돎.
- 4.3 구현 적대 리뷰 · gstack review · 4.4 Manager 독립 검증 · 4.5 issues: 이 구현자 범위 밖.
- 운영 저널 · 설정 · 콘솔: 접근 안 함(합성 고정물만). 토글 flip · 배포 · 이미지 없음.

## 4.3 구현 리뷰 처분 뒤 재측정(2026-12-04, Go 코드 HEAD `b80ec5484`, GOFLAGS 없음 · 출력은 `rtk proxy` 원문)

| 파일 | 명령 | 결과 |
|---|---|---|
| `review-remeasure.txt` | exitpolicy 전체 무태그 · 태그, journal · app/engine 선택 시험(`-run` = 변이 하네스와 같은 정규식: TestA220 · 선택기 · 재판정 · a218/a219 RATCHET 회귀) 무태그 · 태그 | 모두 rc 0. 선택 시험은 최상위 PASS 16 · FAIL 0, 무태그 · 태그 모두 |
| `review-lint.txt` | `make lint`(gofmt · go vet ./... · 태그 vet ./...) | rc 0 |
| `review-validate-and-analysis.txt` | `openspec validate a220-… --strict` · `check_analysis.py --change a220-…` · `generate_master_tracker.py` 뒤 `--check` | 그 파일 참조(valid · required 3 · evidence complete · tracker current) |
| `../mutation/ledger.md` · `m13-before.log` | 변이 하네스 M1~M13(`b80ec5484`) · M13 만(`0b32c619b`) | CAUGHT 12 · SURVIVED 1(M11 동등). M13 은 수리 전 SURVIVED → 수리 뒤 CAUGHT |

번들: doc 주석으로 `recovery.go` 의 source hash 가 바뀌어 3 번들을 다시 만듦(ast → 커버리지 → render). 분기 수(16 · 10 · 7) · 좌표(296-344 · 141-184)는 그대로, 커버리지 산출 `btm-coverage-post.json` 바이트 불변.
실행하지 않은 범위: 위 「실행하지 않은 범위」 그대로. journal · engine 패키지 전체는 처분 뒤 다시 돌리지 않음 — 바뀐 것은 시험 함수 둘 · 시험 헬퍼 하나 · doc 주석 셋이고, 그 시험들은 선택 판에 들어 있음. 4.4 · 5.x 는 안 건드림.
