# a213 — main CI 실패 원인

조사 시점 2026-12-02, base `c261edb76`. CI 원문 발췌: `ci-logs/run-46699863759-excerpt.txt`
(run 46699863759 = main `c261edb76`). 최근 100 run(2026-10-27 ~ 2026-12-01)이 모두 failure 이고, 마지막 success 는 run 31918155768(2026-08-16)이다.

세 job 이 서로 다른 두 원인으로 실패한다.

## 1. `sdd-checks` — Python 3.11 에서 f-string 안 백슬래시

- CI 로그: `*** Error compiling 'tools/logic-map/risk_pattern_report.py'` · `line 45` ·
  `SyntaxError: f-string expression part cannot include a backslash` → `make: *** [Makefile:164: sdd-check-ci] Error 1`.
- 원인 줄: `tools/logic-map/risk_pattern_report.py:44` 의 `f"{str(item.get('message', '')).replace('|', '\\|')} |"`.
  f-string 식 부분 안의 백슬래시는 PEP 701(Python 3.12)부터 허용된다. 3.11 은 그 식 전체(줄 43~44)를 닫는 괄호 줄 45 에서 거절한다.
- CI 인터프리터: `.github/workflows/ci.yml` 의 `python-version: "3.11"`(base 25 줄 · 117 줄 — job `test-and-build` · `sdd-checks`).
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
- **로컬 재현(확인함, `verify/mode-bit-experiment.txt`)**: `/usr/local/go`(root 755) 사본(소유자 daniel)을 PATH 앞에 두고
  그대로면 세 시험 PASS, 루트에 `g+w`(775)만 주면 CI 와 **같은 세 문구 · 같은 줄 번호(717 · 1023 · 1070)** 로 FAIL,
  `chmod -R go-w` 뒤 다시 PASS, 루트 아래 `src` 하나만 `o+w` 면 FAIL(문구는 하위 디렉터리 쪽). 소유자가 root 가 아니어도 통과하므로 판정은 모드 비트만 본다.

## 수리 방향 (Manager 계약)

- 가드 · a112 생산 코드 · 시험을 바꾸지 않는다. 시험을 skip 하지 않는다.
- CI 환경을 맞춘다: setup-go 뒤 같은 배포를 `/usr/local/go-ci` 로 `sudo cp -a` → `chown -R root:root` → `chmod -R go-w` → `$GITHUB_PATH` 로 PATH 앞에.
  `go` 는 `GOROOT` 가 export 되지 않았으므로 자기 위치에서 GOROOT 를 유도한다(`/usr/local/go-ci`). `GOTOOLCHAIN=local` 이라 다른 툴체인으로 갈아타지 않는다.
- 적용 job: `go test ./...` 를 도는 `test-and-build`(`make test`) · `seam-tagged-tests`(`make test-seams`). `sdd-checks` 는 `go test ./tools/logic-map` 만 돌아
  a112 시험에 닿지 않으므로 Python 판본만 바꾼다.
