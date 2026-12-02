# a213 — main CI 실패 원인

조사 시점 2026-12-02, base `c261edb76`. CI 원문 발췌: `ci-logs/run-46699863759-excerpt.txt`
(run 46699863759 = main `c261edb76`). 최근 100 run(2026-10-27 ~ 2026-12-01)이 모두 failure 이고, 마지막 success 는 run 31918155768(2026-08-16)이다.

원인 넷이 job 두 묶음에 걸린다 — `sdd-checks` 에 1, `test-and-build` · `seam-tagged-tests` 에 2 · 3 · 4. 1 · 2 는 main CI 로그에 보이는 첫 실패이고,
3 은 2 를 고친 뒤 드러나는 둘째 실패(적대적 리뷰), 4 는 그 뒤의 셋째 실패(gstack 리뷰)다.
**첫 실패는 수리 범위가 아니다** — 순서대로 선 가드는 첫 실패만 보여 준다. 4 뒤에 또 다른 실패가 없다는 것은 실제 CI run 전에는 모른다.

## 1. `sdd-checks` — Python 3.11 에서 f-string 안 백슬래시

- CI 로그: `*** Error compiling 'tools/logic-map/risk_pattern_report.py'` · `line 45` ·
  `SyntaxError: f-string expression part cannot include a backslash` → `make: *** [Makefile:164: sdd-check-ci] Error 1`.
- 원인 줄: `tools/logic-map/risk_pattern_report.py:44` 의 `f"{str(item.get('message', '')).replace('|', '\\|')} |"`.
  f-string 식 부분 안의 백슬래시는 PEP 701(Python 3.12)부터 허용된다. 3.11 은 그 식 전체(줄 43~44)를 닫는 괄호 줄 45 에서 거절한다.
- CI 인터프리터: `.github/workflows/ci.yml` 의 `python-version: "3.11"`(base 25 줄 · 115 줄 — job `test-and-build` · `sdd-checks`).
  로그 `Successfully set up CPython (3.11.18)`.
- **확인함**(로컬 재현, `verify/python-fstring.txt`): uv 의 3.11.15 는 같은 SyntaxError(rc 1), 워크스테이션의 유일한 시스템 인터프리터 3.12.3 은 rc 0.
- 수리: CI 를 3.12 로 맞춘다. 소스는 그대로 둔다 — 개발 · 게이트가 도는 인터프리터가 3.12 이므로 CI 가 그것과 같아야 한다.

## 2. `test-and-build` · `seam-tagged-tests` — a112 시험 3 개가 Go 배포 루트를 거절

- CI 로그(두 job 같은 문구):
  - `TestRealGoExecutionSnapshotRunsUnderSanitizedEnvironment` — `main_test.go:717: selected Go distribution root is unsafe`
  - `TestTrimpathBuiltCollectorCompletesOfflineIdentityPreflightBeforeReader` — `main_test.go:1023: …`
  - `TestTrimpathBuiltCollectorProcessHoldsBeforeExternalReadOnMissingCache` — `main_test.go:1070: …`
- 문구의 출처: `tools/a112-mb-us-source/go_distribution_snapshot_unix.go:53-54`
  (`snapshotGoDistributionContext` 의 21 분기 중 줄 53 `if`, `ast-evidence/snapshotGoDistributionContext.ast.json`).
  루트 디렉터리를 `O_NOFOLLOW|O_DIRECTORY` 로 열고 `Fstat` 한 결과가 `safeSourceGoDirectory` 를 통과하지 못하면 이 문구로 끝난다.
- `safeSourceGoDirectory` 의 조건(`ast-evidence/safeSourceGoDirectory.ast.json`: 518~520 줄, 분기 0, return 1 개 — 줄 519):
  `stat.Mode&S_IFMT == S_IFDIR && stat.Mode&0o022 == 0` — 디렉터리이고 **그룹 · 기타 쓰기 비트가 없을 것**. 소유자(uid)는 보지 않는다.
  같은 함수가 배포 아래 모든 디렉터리에(`enumerateGoDistribution` 156 · 170 줄), 같은 모양의 `safeSourceGoFile` 이 모든 파일에 걸린다.
- 시험이 고르는 배포: `realGoBinary`(`main_test.go:1540`, AST 7 분기 — `ast-evidence/realGoBinary.ast.json`)는
  `A112_TEST_GO_BINARY` 가 없으면 `exec.LookPath("go")` → `EvalSymlinks` 한 경로를 쓰고, 배포 루트는 그 경로의 `../..` 다.
  즉 **PATH 첫 `go` 가 든 디렉터리**가 판정 대상이고, `GOROOT` 환경변수는 보지 않는다.
- CI 의 PATH 첫 `go`(job 로그, **확인함**): setup-go v6 가 1.25.0 을 받아 `/home/runner/work/_temp/<uuid>` 에 풀고
  `/opt/hostedtoolcache/go/1.25.0/x64` 로 캐시한 뒤 PATH 에 넣음. `go env` 의 `GOROOT='/opt/hostedtoolcache/go/1.25.0/x64'`,
  step env 는 `GOTOOLCHAIN: local` 뿐이고 `GOROOT` 는 export 되지 않음. 러너 이미지 `ubuntu-26.04` 20261122.9.1.
- 그 디렉터리의 권한: **추정**. 거절이 루트(줄 53)에서 났으므로 `/opt/hostedtoolcache/go/1.25.0/x64` 에 그룹 또는 기타 쓰기 비트가 있다는 것까지는
  코드에서 따라 나온다(소유자는 판정에 안 들어감). 정확한 모드(예 775 · 777)와 그것이 tool-cache 의 디렉터리 생성 umask 때문인지는 로그에 없다 —
  수리한 ci.yml 의 첫 줄(`stat -c 'setup-go GOROOT: %U %a %n'`)이 다음 run 에서 이를 찍는다.
  → **확인함(병합 뒤 run 46744562890, `ci-logs/run-46744562890-excerpt.txt`)**: 두 job 모두 `setup-go GOROOT: runner 777 /opt/hostedtoolcache/go/1.25.0/x64`.
  소유자 runner · 모드 777(그룹 · 기타 쓰기 비트 둘 다) — 추정과 맞음. umask 원인은 여전히 미확인.
- **로컬 재현(확인함, `verify/mode-bit-experiment.txt`)**: `/usr/local/go`(root 755) 사본(소유자 daniel)을 PATH 앞에 두고
  그대로면 세 시험 PASS, 루트에 `g+w`(775)만 주면 CI 와 **같은 세 문구 · 같은 줄 번호(717 · 1023 · 1070)** 로 FAIL,
  `chmod -R go-w` 뒤 다시 PASS, 루트 아래 `src` 하나만 `o+w` 면 FAIL(문구는 하위 디렉터리 쪽). 소유자가 root 가 아니어도 통과하므로 판정은 모드 비트만 본다.

## 3. `test-and-build` · `seam-tagged-tests` — 얕은 checkout 에 a112 frozen base 커밋이 없음 (2 뒤에 숨어 있던 둘째 실패)

- 2 를 고친(쓰기 금지 go1.25.0 사본을 PATH 앞에 둔) 상태에서, 적대적 리뷰어가 얕은 클론 · detached HEAD · `env -i` 로 재현:
  `TestRealGoExecutionSnapshotRunsUnderSanitizedEnvironment` 는 PASS 이고 나머지 둘이
  `a112 m-b1 measurement HOLD: pre-request identity: frozen base commit does not exist`(main_test.go:1045 · 1080)로 FAIL, 무태그 · `tossos_testseams` 둘 다
  (`ci-logs/reviewer-shallow-sim-a112.txt`). 리뷰어 보고로는 `git fetch --unshallow` 뒤 PASS(그 실행 원문은 남지 않음).
- 문구의 출처: `tools/a112-mb-us-source/identity.go:591-596` 이 보관된 a112 `base-commit.txt`(`1e25b3a31…`)를 읽고
  `validateFrozenBaseWith`(identity.go:520-537)가 `git rev-parse --verify <base>^{commit}`(530) · `git merge-base --is-ancestor <base> HEAD`(533)를 요구.
  `actions/checkout` 기본은 `fetch-depth: 1` 이라 그 커밋이 클론에 없다.
- **확인함(git 호출 직접 실행, `verify/shallow-frozen-base.txt`)**: depth 1 · detached 사본에서 530 의 호출 rc 1 · 533 의 호출 rc 128,
  `fetch --unshallow` 뒤 둘 다 rc 0. 시험 자체를 얕은 사본에서 다시 돌리지는 않았다(리뷰어 원문으로 갈음).
- 수리: `test-and-build` · `seam-tagged-tests` 의 checkout 에 `fetch-depth: 0`. `sdd-checks` 는 a112 시험을 돌지 않으므로 그대로.

## 4. `test-and-build` · `seam-tagged-tests` — 빈 모듈 캐시에서 a112 의 오프라인 `go mod verify` 실패 (3 뒤에 숨은 셋째 실패)

- a112 의 `verifyOfflineModuleClosure`(`tools/a112-mb-us-source/identity.go:204-221`)는 `prescribedBuildEnvironment`(`GOPROXY=off` · `GOENV=off` · `GOFLAGS=`)로
  실제 GOMODCACHE 에 대해 `go mod verify` 를 돌린다. `go mod verify` 는 go.mod 의 **모든** 모듈을 캐시에서 찾는다.
- `go test ./...` 는 쓰는 패키지의 모듈만 받는다. linux 패키지를 주지 않는 루트 모듈(coninput · mousetrap · go-localereader · go-strftime, go.mod 37 · 68 · 71 · 77 줄)은 받지 않는다.
- CI 의 캐시: run 46699863759 test-and-build 의 setup-go 단계가 `Cache is not found`(**확인함**, `ci-logs/run-46699863759-excerpt.txt` 끝). setup-go 는 job 이 성공해야 캐시를 저장하고
  마지막 success 는 2026-08-16 이므로 빈 캐시 러너가 기본값이다(**추정**: 그 사이 캐시 만료 · 키 불일치는 확인 안 함).
- **확인함(`verify/cold-modcache.{sh,txt}`, 스크래치 캐시)**: go1.26.5 · go1.25.0 둘 다 — 빈 캐시 → `go list -deps -test ./...` rc 0(.mod 103 개) → 오프라인 verify rc 1
  `github.com/erikgeiser/coninput@…: module lookup disabled by GOPROXY=off`; 빈 캐시 → `go mod download` rc 0(.mod 117 개) → verify rc 0 `all modules verified`.
  a112 시험 자체를 빈 캐시에서 돌리지는 않았다(gstack 리뷰어 재현 보고로 갈음).
- 수리: 두 job 에서 진단 단계 뒤 · 시험 단계 전에 `go mod download`.

## 수리 방향 (Manager 계약)

- 가드 · a112 생산 코드 · 시험을 바꾸지 않는다. 시험을 skip 하지 않는다.
- CI 환경을 맞춘다: setup-go 뒤 같은 배포를 `/usr/local/go-ci` 로 `sudo cp -a` → `chown -R root:root` → `chmod -R go-w` → `$GITHUB_PATH` 로 PATH 앞에.
  `go` 는 `GOROOT` 가 export 되지 않았으므로 자기 위치에서 GOROOT 를 유도한다(`/usr/local/go-ci`). `GOTOOLCHAIN=local` 이라 다른 툴체인으로 갈아타지 않는다.
- 진단 단계는 `command -v go` = `/usr/local/go-ci/bin/go`, `go env GOROOT` = `/usr/local/go-ci` 를 `test` 로 확인해 다르면 그 단계에서 실패한다
  (PATH 실수가 a112 가드 실패로 위장하지 않게, `verify/diag-fail-fast.txt`).
- 적용 job: `go test ./...` 를 도는 `test-and-build`(`make test`) · `seam-tagged-tests`(`make test-seams`). `sdd-checks` 는 `go test ./tools/logic-map` 만 돌아
  a112 시험에 닿지 않으므로 Python 판본만 바꾼다.

## 병합 뒤 첫 main CI run 으로 확인 (task 3.2, run 46744562890 = main `d477631e7`)

원문: `ci-logs/run-46744562890-summary.txt` · `ci-logs/run-46744562890-excerpt.txt`.

- 원인 1 해소: `sdd-checks` success — `make sdd-check-ci` 의 `compileall` 을 넘었고 `make sdd-test` 가 러너에서 처음 돌아 Python 6 묶음 OK · `tools/logic-map` ok.
- 원인 2 해소: 두 job 의 진단 단계가 `/usr/local/go-ci/bin/go` · `/usr/local/go-ci` · `root 755 /usr/local/go-ci` 를 찍고 통과,
  `tools/a112-mb-us-source` 가 두 job 에서 ok(108.5s · 138.1s) — `selected Go distribution root is unsafe` 0.
- 원인 3 · 4 해소: 같은 패키지 ok(`frozen base commit does not exist` 0 · 오프라인 verify 실패 0), `Download every module in go.mod` 단계 success.
- `test-and-build` success(ok 패키지 122 · FAIL 0, Lint · Build 포함).
- **네 원인 뒤에 숨은 다섯째 실패(이 change 범위 밖)**: `seam-tagged-tests` 의 `make test-seams` 에서 `internal/app/engine`
  `TestTwoFamiliesRacingForOneOwnerScopeLeaveOneTransaction`(a112_qfinal_family_test.go:201)만 FAIL(ok 패키지 122 · FAIL 패키지 1).
  로컬에서 `-cpu=1` 로 매번 재현되고 `-cpu=2` 에서는 통과한다(`verify/seam-race-test-cpu.txt`) — 시각 · 스케줄 의존 시험이다.
  High-risk 경로(주문 진입 판정)이므로 사용자 결정(「권장대로」 2026-12-02)으로 새 change a215(예정)로 넘긴다. 시험 · 엔진 코드는 이 change 에서 건드리지 않았다.
