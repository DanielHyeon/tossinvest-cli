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
- [ ] 3.2 실제 CI run(사용자 선택 「병합 뒤 확인」 — main 병합 뒤 그 push run): 세 job 초록, 진단 줄(setup-go 루트 모드 · 사본 루트 `root 755`)을 `analysis/ci-logs/` 에 남기고 `ci-root-cause.md` 의 추정을 확인/정정한다. (브랜치 push 만으로는 CI 가 돌지 않는다 — 트리거가 main push · pull_request.)

## 4. 리뷰 · 종결 (Manager · 사용자 지시 대기)

- [ ] 4.1 적대적 리뷰 → gstack 리뷰 → 처분을 `review.md` 에.
- [ ] 4.2 Manager 독립 검증.
- [ ] 4.3 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
