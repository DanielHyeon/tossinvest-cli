# a213 tasks

> 착수 2026-12-02(base `c261edb76`, 브랜치 `ci/a213-ci-green`, worktree `/home/daniel/tossos-work/a213`). 사용자 승인 2026-12-02 「1 진행」(Manager 계약 a213).

## 1. 계약과 조사

- [x] 1.1 Story `STORY-TOS-a213` 을 registry · `FEAT-TOS-001`(도구 선례 a202 · a210) 에 등록하고 proposal · tasks · review 를 쓴다. spec delta 없음(`skip_specs: true`). `openspec validate a213-ci-green --strict` 통과.
- [x] 1.2 기억 회고(`scripts/memory-recall.sh` 「CI setup-go」 · 「unsafe Go distribution」 — 결과 0건). CI 원문(run 46699863759 실패 줄 · test-and-build job 의 setup-go · go env)을 `analysis/ci-logs/` 에.
- [x] 1.3 FLM-first: `safeSourceGoDirectory` · `snapshotGoDistributionContext` · `realGoBinary` AST 를 `analysis/ast-evidence/` 에 뽑고, 그 열거를 근거로 `analysis/ci-root-cause.md` 를 쓴다(확인함 / 추정 구분).
- [x] 1.4 로컬 대조 실험: 같은 배포 사본의 권한 비트만 바꿔 세 시험의 PASS/FAIL 이 갈리는지(`analysis/verify/mode-bit-experiment.{sh,txt}`), Python 3.11 / 3.12 `py_compile`(`analysis/verify/python-fstring.txt`).

## 2. 구현

- [x] 2.1 `.github/workflows/ci.yml`: Python `3.11` → `3.12`(두 곳), `test-and-build` · `seam-tagged-tests` 에 root 소유 · `go-w` Go 사본을 PATH 앞에 두는 단계와 진단 단계. YAML 파싱 확인.

- [x] 2.2 적대적 리뷰 수리(2026-12-02): P1 `fetch-depth: 0`(두 job) · P3-1 진단 단계를 fail-fast 검사로 · P2-1 원인 3 과 「CI 초록은 병합 뒤 main run 으로만 증명」 문서화. origin/main(`bb3a0dd9c`) merge.
- [x] 2.3 gstack 리뷰 수리(2026-12-02): C1 `go mod download`(두 job) · I1 남은 위험 · I3 Pre-Edit 대상 · I4 원인 넷 정합. origin/main(`f44a2eb5b`, a212) merge — registry · FEAT-TOS-001 에 a212 · a213 둘 다, tracker 재생성.

## 3. 검증

- [x] 3.1 로컬: a112 세 시험(무태그 · `tossos_testseams`), `make sdd-check-ci`(Python 3.12), `make lint`, 생산 · 시험 Go diff 0 → `analysis/verify/`.
- [x] 3.2 실제 CI run(사용자 선택 「병합 뒤 확인」 — main 병합 뒤 그 push run): ~~세 job 초록~~(사용자 결정 「권장대로」 2026-12-02 로 아래 수락 기준으로 대체), 진단 줄(setup-go 루트 모드 · 사본 루트 `root 755`)을 `analysis/ci-logs/` 에 남기고 `ci-root-cause.md` 의 추정을 확인/정정한다. (브랜치 push 만으로는 CI 가 돌지 않는다 — 트리거가 main push · pull_request.)
  — run 46744562890(main `d477631e7` push, `analysis/ci-logs/run-46744562890-{summary,excerpt}.txt`): `sdd-checks` success · `test-and-build` success ·
  `seam-tagged-tests` failure. seam job 의 환경 단계(checkout · setup-go · Go 사본 · 진단 `/usr/local/go-ci/bin/go` · `/usr/local/go-ci` · `root 755 /usr/local/go-ci` ·
  `go mod download`)는 모두 success 이고 `make test-seams` 가 끝까지 돌아 ok 패키지 122 · FAIL 패키지 1 — `internal/app/engine`
  `TestTwoFamiliesRacingForOneOwnerScopeLeaveOneTransaction`(a112_qfinal_family_test.go:201) 하나. setup-go 배포 루트는 `runner 777`(추정 확인, `ci-root-cause.md`).
  **수락 기준(대체)**: 네 환경 원인(PEP 701 Python · GOROOT 쓰기 비트 · 얕은 checkout frozen base · 빈 모듈 캐시)이 이 run 으로 해소됨 — 두 job success,
  seam job 은 환경 단계를 모두 통과하고 시험 스위트를 돈다. 남은 seam 실패는 시각 의존 High-risk 시험이라 a215(예정)로 넘긴다(사용자 「권장대로」 2026-12-02).
  로컬 cpu 축 재현 `analysis/verify/seam-race-test-cpu.txt`(`-cpu=1 -count=5` 5/5 FAIL · `-cpu=2 -count=20` 0 FAIL). 시험 · 엔진 코드는 바꾸지 않음.

## 4. 리뷰 · 종결 (Manager · 사용자 지시 대기)

- [x] 4.1 적대적 리뷰 → gstack 리뷰 → 처분을 `review.md` 에.
  — 적대적 리뷰 P1 · P3-1 · P2-1(2.2), gstack 리뷰 C1 · I1 · I3 · I4(2.3) 처분은 `review.md`.
- [x] 4.2 Manager 독립 검증.
  — Manager 가 병합(`d477631e7`) 뒤 run 46744562890 의 job · step 결론과 실패 줄을 `gh` 로 재고, 로컬에서 실패 시험을 cpu 축으로 잼
    (`-cpu=1 -count=40` 40/40 FAIL · `-cpu=2 -count=40` · `-count=200` 0 FAIL · `-cpu=4 -count=40` ok). 종결자가 같은 run 을 다시 받아 대조하고 cpu=1 · 2 를 재현(3.2).
- [x] 4.3 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
  — 사용자 「a212·a213 게이트 승인」(2026-12-02). 착지 기록 not-applicable(Go 함수 변경 0) → `git merge origin/main`(rebase 아님) → 이 체크 · tracker 재생성 →
    sdd-sync → sdd-check → `make gate CHANGE=a213-ci-green` → archive · Story 경로 · push(feature 브랜치), main 병합은 Manager.
    게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전에 체크함(a206 3.3 · a211 3.1 · a212 5.3 선례). gate 결과는 `review.md` 「완료 게이트」.
    게이트 1 회차 rc 2(⑧ a124 부하 민감 시각 시험, load ~18) · 2 회차 rc 0 GATE PASS 11/11(사용자 「1번 진행하세요」, load ~4~7, HEAD `dbb57a3f3`) — 원문 `analysis/gate/`.
    a124 · a112 시각 의존 시험 둘은 a215(예정)로 넘김.
