# a213 — main CI 를 초록으로

## Why

`DanielHyeon/tossinvest-cli` 의 CI workflow(`.github/workflows/ci.yml`)가 main 에서 최근 100 run(2026-10-27 ~ 2026-12-01) 연속 failure 다.
마지막 success 는 2026-08-16(run 31918155768)이다. 그동안 CI 는 아무것도 막지 못했다 — 빨강이 기본값이면 새 실패가 섞여도 보이지 않는다.
사용자 승인 2026-12-02 「1 진행」(Manager 계약 a213).

원인은 넷이고 job 두 묶음에 걸린다(1 은 `sdd-checks`, 2 · 3 · 4 는 `test-and-build` · `seam-tagged-tests`; `analysis/ci-root-cause.md`, CI 원문 `analysis/ci-logs/run-46699863759-excerpt.txt`).

1. **`sdd-checks`**: CI 가 Python 3.11 인데 `tools/logic-map/risk_pattern_report.py:44` 의 f-string 식 안 백슬래시는 3.12(PEP 701)부터 문법이다.
   `make sdd-check-ci` 의 `compileall` 이 SyntaxError 로 멈춘다. 워크스테이션 · 게이트 인터프리터는 3.12 하나다.
2. **`test-and-build` · `seam-tagged-tests`**: a112 시험 3 개
   (`TestRealGoExecutionSnapshotRunsUnderSanitizedEnvironment` · `TestTrimpathBuiltCollectorCompletesOfflineIdentityPreflightBeforeReader` ·
   `TestTrimpathBuiltCollectorProcessHoldsBeforeExternalReadOnMissingCache`)가 `selected Go distribution root is unsafe` 로 실패한다.
   시험은 PATH 첫 `go` 의 배포 루트를 고르고, `safeSourceGoDirectory`(AST: 분기 0, return 1 — 줄 519)는 그 디렉터리에 그룹 · 기타 쓰기 비트가 있으면 거절한다.
   setup-go 가 둔 `/opt/hostedtoolcache/go/1.25.0/x64` 가 그 조건을 못 맞춘다(정확한 모드는 **추정** — 다음 run 의 진단 줄이 찍는다).
   로컬에서 같은 배포의 루트에 `g+w` 만 주면 CI 와 같은 세 문구 · 같은 줄 번호로 실패하고 `chmod -R go-w` 뒤 통과함을 확인했다(`analysis/verify/mode-bit-experiment.txt`).
3. **같은 두 job, 2 뒤에 숨은 둘째 실패**: a112 시험 둘이 보관된 a112 base 커밋이 HEAD 의 조상인지 git 으로 확인하는데(`identity.go` `validateFrozenBaseWith`),
   `actions/checkout` 기본 depth 1 클론에는 그 커밋이 없어 `frozen base commit does not exist` 로 실패한다(적대적 리뷰어 재현, git 호출은 `analysis/verify/shallow-frozen-base.txt` 에서 확인).
4. **같은 두 job, 3 뒤에 숨은 셋째 실패**: a112 의 `verifyOfflineModuleClosure` 가 `GOPROXY=off` 로 `go mod verify` 를 돌리는데, 빈 캐시 러너에서 `go test ./...` 는
   linux 패키지를 주지 않는 모듈(coninput 등)을 받지 않아 verify 가 실패한다(gstack 리뷰어 재현, `analysis/verify/cold-modcache.txt` 에서 go1.25.0 · go1.26.5 로 확인).

## What Changes

`.github/workflows/ci.yml` 만 바꾼다.

- `actions/setup-python` 의 `python-version` 을 `"3.11"` → `"3.12"`(두 job: `test-and-build` · `sdd-checks`).
- `go test ./...` 를 도는 두 job(`test-and-build` · `seam-tagged-tests`)에서 setup-go 바로 뒤에:
  - 같은 Go 배포를 `/usr/local/go-ci` 로 `sudo cp -a` → `chown -R root:root` → `chmod -R go-w` → `$GITHUB_PATH` 로 PATH 앞에 둠(로컬 `/usr/local/go` 와 같은 모양).
    그 전에 setup-go 배포 루트의 소유자 · 모드를 한 줄 찍는다(전제 확인).
  - 진단 단계 하나: `command -v go` · `go env GOROOT GOTOOLCHAIN` · 사본 루트의 `stat` 을 찍고, go 경로 · GOROOT 가 사본이 아니면 그 자리에서 실패.
- 같은 두 job 의 `actions/checkout` 에 `fetch-depth: 0`(a112 frozen base 커밋을 클론에 둠).
- 같은 두 job 의 진단 단계 뒤 · 시험 단계 전에 `go mod download`(오프라인 verify 가 찾을 모듈을 캐시에 둠).
- 나머지 단계 · 순서 · 명령은 그대로.

## Non-goals

- `safeSourceGoDirectory` · `safeSourceGoFile` · a112 생산 코드 · a112 시험을 바꾸는 것, 시험을 skip 하는 것(Manager 결정).
- `risk_pattern_report.py` 의 f-string 을 3.11 문법으로 되돌리는 것.
- 다른 workflow(Repository Metadata · Stats 등)의 실패, upstream 저장소.
- CI 가 브랜치 push 에도 돌게 하는 트리거 변경(지금은 main push · pull_request 만).

## Capabilities

### Modified Capabilities

- 없음 — 생산 동작 · 요구사항 불변. CI 설정만 바꾼다(`skip_specs: true`, 선례 a202 · a210).

## Impact

- 위험 등급: CI 설정 — 비 High-risk. 주문 · 손절 · 익절 · 사이징 · Guardian · 원장 · 대사 · 인증 · 체결 경로와 게이트 판정 로직을 바꾸지 않는다.
- 영향 파일: `.github/workflows/ci.yml` 하나(+ 이 change 문서 · PM 등록).
- Go diff 0(생산 · 시험 모두). gate ⑤ 대상 기존 함수 0.
- 효과(병합 뒤 main CI run 으로만 증명됨): 세 job 의 위 네 원인이 사라진다. 그 뒤에 가려져 있던 다른 실패가 나올 수 있다 — 첫 실패는 수리 범위가 아니다.

## 수락 기준 정정 (2026-12-02, 사용자 「권장대로」)

- ~~원래 기준: 병합 뒤 main CI run 에서 세 job(`test-and-build` · `seam-tagged-tests` · `sdd-checks`) 모두 success.~~
- **대체 기준**: 네 환경 원인(1 PEP 701 Python · 2 GOROOT 쓰기 비트 · 3 얕은 checkout frozen base · 4 빈 모듈 캐시)이 병합 뒤 run 46744562890(main `d477631e7`)으로
  해소됨 — `sdd-checks` · `test-and-build` success, `seam-tagged-tests` 는 환경 단계(Go 사본 · 진단 · `go mod download`)를 모두 통과하고 시험 스위트를 끝까지 돈다.
- seam job 의 남은 실패(`internal/app/engine` `TestTwoFamiliesRacingForOneOwnerScopeLeaveOneTransaction`, 로컬 `-cpu=1` 재현)는 네 원인 뒤에 숨어 있던 시각 의존
  High-risk 시험이므로 이 change 범위를 넓히지 않고 새 change a215(예정)로 넘긴다. 원문: `analysis/ci-logs/run-46744562890-*.txt` · `analysis/verify/seam-race-test-cpu.txt`.

## not-applicable / 적용

- Function Logic Map: not-applicable — 기존 Go 함수 본문 변경 0. 원인 주장은 `tools/logic-map` AST(`analysis/ast-evidence/`)를 먼저 뽑아 근거로 썼다.
- 변이 원장 · 다중 적대 리뷰: not-applicable — `docs/WORKFLOW.md` 「비례 원칙」(CI 설정, High-risk 경로 · 게이트 판정 불변). 대신 로컬 권한 비트 대조 실험(그대로 PASS · `g+w` FAIL · `go-w` PASS · 하위 `o+w` FAIL)이 그 자리를 맡는다.
