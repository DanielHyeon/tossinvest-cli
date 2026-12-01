#!/usr/bin/env bash
# a213 원인 4 재현: 빈 GOMODCACHE 에서 a112 의 오프라인 `go mod verify`(identity.go verifyOfflineModuleClosure 와 같은 env)가
# `go test` 식 지연 다운로드만으로는 실패하고 `go mod download` 뒤에는 통과하는지 잼.
# 캐시는 인자로 받은 스크래치 디렉터리에만 둠(~/go/pkg/mod · ~/.cache/go-build 불변).
# 사용: cold-modcache.sh <scratch-dir> [go 실행 파일 ...]   (저장소 최상위에서 실행)
set -uo pipefail
scratch=${1:?scratch dir}; shift
repo=$(git rev-parse --show-toplevel)
gos=("$@"); [ ${#gos[@]} -eq 0 ] && gos=("$(command -v go)")
cd "$repo"

fresh() { chmod -R u+w "$1" 2>/dev/null; rm -rf "$1"; mkdir -p "$1"; }
count() { find "$1/cache/download" -name '*.mod' 2>/dev/null | wc -l; }

for go in "${gos[@]}"; do
	echo "######## $go — $(GOTOOLCHAIN=local "$go" version)"
	export GOTOOLCHAIN=local GOCACHE="$scratch/gocache"
	mc="$scratch/modcache"

	echo "== 음성 대조: 빈 캐시 → go list -deps -test ./... (go test 가 받는 만큼만) → 오프라인 verify"
	fresh "$mc"
	GOMODCACHE="$mc" GOFLAGS=-modcacherw "$go" list -deps -test ./... >/dev/null; echo "list rc=$?  .mod 파일 $(count "$mc")"
	GOMODCACHE="$mc" GOPROXY=off GOFLAGS= GOENV=off "$go" mod verify 2>&1 | tail -3; echo "verify rc=${PIPESTATUS[0]}"

	echo "== 수리: 빈 캐시 → go mod download → 오프라인 verify"
	fresh "$mc"
	GOMODCACHE="$mc" GOFLAGS=-modcacherw "$go" mod download; echo "download rc=$?  .mod 파일 $(count "$mc")"
	GOMODCACHE="$mc" GOPROXY=off GOFLAGS= GOENV=off "$go" mod verify 2>&1 | tail -3; echo "verify rc=${PIPESTATUS[0]}"
	fresh "$mc"
done
