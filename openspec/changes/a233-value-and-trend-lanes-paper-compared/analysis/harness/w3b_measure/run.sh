#!/usr/bin/env bash
# W3b 측정: 패키지 사본(tools/a233-w3b-measure-<pid>/)에 측정 시험을 넣어 돌리고 사본을 지움. 실호출 0(메모리 전송 · testdata).
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(git -C "$here" rev-parse --show-toplevel)"
copy="$root/tools/a233-w3b-measure-$$"
trap 'rm -rf "$copy"' EXIT
cp -r "$root/tools/a233-lane-paper-compare" "$copy"
rm -f "$copy/a233-lane-paper-compare"
cp "$here/w3b_measure_test.go.txt" "$copy/w3b_measure_test.go"
cd "$root"
go test -count=1 -run '^TestW3bMeasure$' -v "./tools/a233-w3b-measure-$$/" | grep -v '^=== RUN\|^--- PASS\|^PASS\|^ok'
