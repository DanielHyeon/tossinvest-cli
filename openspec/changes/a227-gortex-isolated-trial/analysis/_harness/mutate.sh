#!/bin/bash
# a227 하네스 변이 시험(통과는 증거가 아님 — 자기 시험이 범주마다 실제로 무는지 잼).
# 하네스를 사본($1/<변이>/)에 복사해 한 곳만 바꾸고 `go test` 를 돌림. 저장소 파일은 건드리지 않음.
# 사용: mutate.sh <사본 루트(빈 디렉터리)>   env: GOCACHE · GOFLAGS 등은 호출자가 줌(GOPROXY=off).
# 변이마다: 바꾼 자리 수(1 이어야 닿음) · 시험 rc · 실패한 시험 이름을 적음. 무변이 대조군이 GREEN 이 아니면 멈춤.
set -euo pipefail
SRC=$(cd "$(dirname "$0")" && pwd)
ROOT=${1:?사본 루트}
mkdir -p "$ROOT"
run() { # 이름 파일 옛문자열 새문자열
  local name=$1 file=$2 old=$3 new=$4 d="$ROOT/$1"
  rm -rf "${d:?}"; mkdir -p "$d"
  cp -r "$SRC"/*.go "$SRC"/testdata "$d"/
  printf 'module example.com/a227harness\n\ngo 1.26\n' > "$d/go.mod"
  local n=0
  if [ -n "$old" ]; then
    n=$(OLD="$old" python3 -I -c 'import os,sys; print(open(sys.argv[1]).read().count(os.environ["OLD"]))' "$d/$file")
    OLD="$old" NEW="$new" python3 -I -c 'import os,sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace(os.environ["OLD"],os.environ["NEW"]))' "$d/$file"
  fi
  local out rc
  set +e; out=$(cd "$d" && go test -count=1 ./... 2>&1); rc=$?; set -e
  local failed; failed=$(printf '%s\n' "$out" | grep -o -- '--- FAIL: TestA227[A-Za-z]*' | sed 's/--- FAIL: //' | sort -u | tr '\n' ' ' || true)
  [ -z "$failed" ] && [ "$rc" -ne 0 ] && failed="(빌드 실패: $(printf '%s' "$out" | head -3 | tr '\n' ' '))"
  echo "$name	sites=$n	rc=$rc	failed=[$failed]"
  if [ "$name" = control ] && [ "$rc" -ne 0 ]; then echo "무변이 대조군 실패 — 사본 하네스가 깨짐, 멈춤"; printf '%s\n' "$out" | tail -20; exit 3; fi
}
run control answers.go "" ""
run iface-dynamic answers.go 'if iface, ok := isIfaceMethod(obj); ok {' 'if iface, ok := isIfaceMethod(obj); ok && false {'
run universe-impls answers.go '	universeImpls(pkgs, rel, res)' '	_ = universeImpls'
run failed-pkg-kept answers.go 'return // 실패 패키지의' '_ = 0 // 실패 패키지의'
run funclit-skipped answers.go '			litDepth++' '			litDepth++
			return false'
run init-key answers.go 'walk(d, initKey, fname' 'walk(d, "x.y", fname'
run ref-dropped answers.go 'if !ok || callIdents[id] {' 'if !ok || callIdents[id] || true {'
run func-origin answers.go '	f = f.Origin()' '	_ = f.Origin()'
run recv-origin answers.go 'return n.Origin().Obj().Name()' 'return n.String()'
run test-file-flag answers.go 'isTest := strings.HasSuffix(fname, "_test.go")' 'isTest := false'
run universe-dropped-silent answers.go 'res.UniverseDropped = append(res.UniverseDropped, p.ImportPath+": "+err.Error())' '_ = err'
