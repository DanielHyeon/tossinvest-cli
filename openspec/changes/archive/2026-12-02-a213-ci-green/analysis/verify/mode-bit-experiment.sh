#!/usr/bin/env bash
# a213 로컬 실험: a112 시험 세 개가 PATH 첫 go 의 배포 루트 권한 비트만으로 갈리는지 잰다.
# 사본은 인자로 받은 디렉터리(스크래치) 아래에 두고, 저장소 · /usr/local/go 는 건드리지 않음.
# 사용: mode-bit-experiment.sh <scratch-dir>   (저장소 최상위에서 실행)
set -euo pipefail
scratch=${1:?scratch dir}
repo=$(git rev-parse --show-toplevel)
src=$(go env GOROOT)
copy="$scratch/go-copy"
tests='^(TestRealGoExecutionSnapshotRunsUnderSanitizedEnvironment|TestTrimpathBuiltCollectorCompletesOfflineIdentityPreflightBeforeReader|TestTrimpathBuiltCollectorProcessHoldsBeforeExternalReadOnMissingCache)$'

rm -rf "$copy"
cp -a "$src" "$copy"
echo "source GOROOT: $src ($(stat -c '%U %a' "$src"))"

run() { # $1 = 표식
	echo "== $1: $(stat -c '%U %a %n' "$copy")"
	echo "   go on PATH: $(PATH="$copy/bin:$PATH" command -v go), go env GOROOT: $(PATH="$copy/bin:$PATH" go env GOROOT)"
	set +e
	(cd "$repo" && PATH="$copy/bin:$PATH" go test -count=1 -v -run "$tests" ./tools/a112-mb-us-source 2>&1 | grep -E '^(--- |ok|FAIL|PASS)|unsafe')
	echo "   rc=${PIPESTATUS[0]}"
	set -e
}

run "control (사본 그대로)"
chmod g+w "$copy"                 # setup-go tool cache 처럼 그룹 쓰기 가능한 루트를 흉내냄
run "root g+w"
chmod -R go-w "$copy"             # CI 수리와 같은 권한 정리(소유자는 그대로 — 판정은 모드 비트만 봄)
run "after chmod -R go-w"
chmod o+w "$copy/src"             # 루트 아래 디렉터리 하나만 o+w
run "subdir src o+w"
chmod -R go-w "$copy"
rm -rf "$copy"
