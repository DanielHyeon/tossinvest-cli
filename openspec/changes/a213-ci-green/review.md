# a213 review

## 리뷰 등급과 not-applicable 사유 (2026-12-02, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(생산 · 시험 모두, `analysis/verify/go-diff.txt`). gate ⑤ 대상 0.
  원인 주장(분기 · early return)은 손으로 읽지 않고 `tools/logic-map` AST 를 먼저 뽑아 근거로 썼다(`analysis/ast-evidence/` —
  `safeSourceGoDirectory` 분기 0 · return 1, `snapshotGoDistributionContext` 분기 21 중 줄 53, `realGoBinary` 분기 7).
- **변이 원장: not-applicable** — `docs/WORKFLOW.md` 「비례 원칙」: CI 설정 변경, High-risk 경로 · 게이트 판정 불변. 대신 로컬 권한 비트 대조 실험이 그 자리를 맡는다
  (`analysis/verify/mode-bit-experiment.{sh,txt}`): 같은 배포 사본 그대로 PASS(대조) · 루트 `g+w` FAIL(CI 와 같은 문구 · 줄 717/1023/1070) · `chmod -R go-w` PASS · 하위 `src` 만 `o+w` FAIL.
- **다중 적대 리뷰: not-applicable** — 같은 비례 원칙. 주문 · 위험관리 · 원장 · 대사를 건드리지 않는다.
  사용자 standing 지시(2026-11-28)에 따른 구현자별 적대적 리뷰 1 회 · gstack 리뷰 1 회는 Manager 가 진행한다(task 4.1).
- **proposal-freeze 리뷰:** 경량 — `openspec validate --strict` + 작성자 셀프 검토 + Manager 검증(WORKFLOW 「리뷰 게이트」 도구 등급).

## Pre-Edit 선언

- 대상: `.github/workflows/ci.yml` 의 job `test-and-build` · `seam-tagged-tests` — checkout 에 `fetch-depth: 0`, setup-go 뒤 세 단계 추가(Go 사본 · 진단 fail-fast · `go mod download`) · `test-and-build` · `sdd-checks`(Python 판본).
- 바꾸지 않는 것: `tools/a112-mb-us-source/**`(가드 · 생산 · 시험), `risk_pattern_report.py`, Makefile 타깃, 다른 workflow.
- 불변식: 각 job 의 기존 단계 · 순서 · 명령 그대로. 시험 skip 0.
- rollback: 커밋 revert.

## 구현 · 검증 기록 (2026-12-02, 구현자)

| 항목 | 원문 | 결과 |
|---|---|---|
| CI 실패 원문 | `analysis/ci-logs/run-46699863759-excerpt.txt` | 세 job 실패 줄 · setup-go 경로 · `go env GOROOT` · step env(`GOROOT` 미export, `GOTOOLCHAIN: local`) |
| Python 3.11 / 3.12 | `analysis/verify/python-fstring.txt` | 3.11.15 SyntaxError rc 1 · 3.12.3 rc 0 |
| 권한 비트 대조 | `analysis/verify/mode-bit-experiment.txt` | PASS · FAIL(root unsafe) · PASS · FAIL(unsafe directory) |
| a112 세 시험(로컬 `/usr/local/go`) | `analysis/verify/a112-three-*.txt` | 무태그 3/3 PASS rc 0 · `tossos_testseams` 3/3 PASS rc 0 (PATH go = `/usr/local/go`, root 755, go1.26.5) |
| `make sdd-check-ci`(Python 3.12) | `analysis/verify/make-sdd-check-ci.txt` | rc 0 (Python 3.12.3 — CI job `sdd-checks` 와 같은 타깃) |
| `make lint` | `analysis/verify/make-lint.txt` | rc 0 |
| Go diff | `analysis/verify/go-diff.txt` | 빈 출력(Go diff 0) — 바뀐 파일은 ci.yml · PM · 이 change 뿐 |
| 얕은 checkout vs frozen base(git 호출) | `analysis/verify/shallow-frozen-base.txt` | depth 1 · detached: `rev-parse --verify` rc 1 · `merge-base --is-ancestor` rc 128 → `fetch --unshallow` 뒤 둘 다 rc 0 |
| 리뷰어 얕은 클론 재현 | `analysis/ci-logs/reviewer-shallow-sim-a112.txt` | 1차 수리 상태에서 두 시험 FAIL 「frozen base commit does not exist」(두 태그) |
| 진단 fail-fast | `analysis/verify/diag-fail-fast.txt` | go 가 사본이 아니면 `::error::` 와 rc 1 |
| 빈 모듈 캐시 vs 오프라인 verify | `analysis/verify/cold-modcache.{sh,txt}` | go1.26.5 · go1.25.0 각각: `go list -deps -test` 만 → verify rc 1(coninput lookup disabled) · `go mod download` → verify rc 0 · `~/go/pkg/mod` 불변 |
| ci.yml YAML 파싱 | `python3 -c 'import yaml…'`(pyyaml 있음) | 세 job · 단계 순서 확인. actionlint 는 로컬에 없음 — 미실행 |

**이 표의 로컬 결과는 CI 초록의 증거가 아니다.** 로컬 a112 실행은 전체 이력 · 개발자 HOME · 로컬 Go 판본에서 돌았고, 1차 수리에서 그 차이(얕은 checkout)를
놓쳤다 — 적대적 리뷰가 찾았다. 표는 각 원인의 기전과 수리 방향을 보일 뿐이다.

## 적대적 리뷰 처분 (2026-12-02, Manager 전달)

- **P1 수용**: 얕은 checkout 에 a112 frozen base 커밋 없음 → 두 job `fetch-depth: 0`. 기전은 git 호출로 재확인(`verify/shallow-frozen-base.txt`).
- **P3-1 수용**: 진단 단계가 찍기만 하던 것을 `test` 검사로 — PATH 실수가 a112 가드 실패로 위장하지 않음.
- **P2-1 수용**: 원인 3 · 「첫 실패는 수리 범위가 아니다」를 `ci-root-cause.md` 에, 이 절과 Story 수락 조건에서 「로컬 통과 = CI 초록」 함의를 걷어냄.

## gstack 리뷰 처분 (2026-12-02, Manager 전달)

- **C1 수용**: 빈 모듈 캐시에서 a112 오프라인 `go mod verify` 실패 → 두 job 에 `go mod download` 단계. 음성 대조 · 수리를 go1.25.0 · go1.26.5 로 잼(`verify/cold-modcache.txt`).
- **I1 수용**: 아래 「남은 것」에 `sdd-checks` 의 `make sdd-test` 가 러너에서 처음 돈다는 위험.
- **I3 수용**: Pre-Edit 대상에 `fetch-depth: 0` · `go mod download`.
- **I4 수용**: `ci-root-cause.md` 의 base 줄 번호(115), 「원인 넷 · job 두 묶음」, 원인 4 · 「첫 실패는 수리 범위가 아니다」, proposal · Story 개수 정합, ci.yml 주석 「(a112 의 safeSourceGoDirectory)」.

## 남은 것 — 병합 뒤 main CI run 으로만 증명됨 (사용자 선택 「병합 뒤 확인」)

> **병합 뒤 확인(2026-12-02, run 46744562890 = main `d477631e7`, task 3.2)**: 아래 넷 중 셋은 답이 났다.
> 세 job 초록 — **아님**: `sdd-checks` · `test-and-build` success, `seam-tagged-tests` failure(네 원인 뒤에 숨은 시각 의존 High-risk 시험 하나,
> `internal/app/engine` `TestTwoFamiliesRacingForOneOwnerScopeLeaveOneTransaction`). 사용자 「권장대로」(2026-12-02)로 수락 기준을 「네 환경 원인 해소」로
> 대체하고(proposal 「수락 기준 정정」) 그 시험은 a215(예정)로 넘김. setup-go 배포 루트는 `runner 777`(추정 확인). `sdd-checks` 의 `make sdd-test` 는 러너에서
> 처음 돌아 통과. 원문 `analysis/ci-logs/run-46744562890-{summary,excerpt}.txt`, 로컬 cpu 축 `analysis/verify/seam-race-test-cpu.txt`.

- 세 job 의 초록. 브랜치 push 로는 CI 가 돌지 않고(트리거 `push: main` · `pull_request`), PR 은 열지 않으므로 증명 시점은 main 병합 뒤 그 push run 이다.
- setup-go 배포 루트의 실제 소유자 · 모드(`ci-root-cause.md` 의 **추정**) — 새 단계 첫 줄이 찍는다.
- 네 원인 뒤에 가려진 다른 실패가 있는지 — 3 이 2 뒤에, 4 가 3 뒤에 숨어 있었듯이.
- `sdd-checks` 는 2026-09-02 이후 `compileall` 을 넘은 적이 없다. 그래서 `make sdd-test`(Python 도구 시험 · `go test ./tools/logic-map`)가 러너(얕은 checkout · git 사용자 신원 없음)에서 **처음** 돈다 — 로컬 rc 0 은 전체 이력 · 개발자 git 설정에서 잰 것이라 모르는 실패가 날 수 있다. CI 초록은 여전히 main 병합 뒤 실제 run 으로만 증명된다.
- **아직 CI 에서 한 번도 안 돈 단계**: `seam-tagged-tests` 의 `Run the race detector on the four-family runtime`(`make test-race`)는 run 46744562890 에서도 skipped —
  앞 단계(`make test-seams`)가 실패하면 건너뛰므로 a215 가 그 시험을 고치기 전에는 CI 에서 돈 적이 없다. 로컬 게이트 ⑨ 에서만 돈다.
- **a215(예정)**: `TestTwoFamiliesRacingForOneOwnerScopeLeaveOneTransaction` — 로컬 `-cpu=1` 매번 FAIL(문구 `:194 both families reported success`), CI(문구 `:201 … AUTHORITY_COLLECTION_FAILED … CAS changed`)
  와 로컬 cpu=1 의 실패 문구가 다르다. High-risk(엔진 진입 승인) 경로라 이 change 는 시험 · 엔진 코드를 건드리지 않았다. 그 전까지 main CI 는 seam job 하나로 빨강이다.
