#!/usr/bin/env bash
# a234 tasks 2.1 실측 하네스. 저장소 뿌리(또는 그 worktree)를 첫 인자로 받고, 결과를 stdout 으로 낸다.
# 실행: bash measure_2_1.sh /home/daniel/tossos-work/a234 > 2_1-output.txt
# 쓰기는 mktemp 임시 디렉터리에만 함(저장소는 읽기만).
set -euo pipefail
R="$(cd "$1" && git rev-parse --show-toplevel)"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
export OPENSPEC_TELEMETRY=0 DO_NOT_TRACK=1
A233=a233-value-and-trend-lanes-paper-compared
SELF=a234-precommit-strict-openspec-validate

echo "# a234 2.1 실측 — $(date -Is) · openspec $(openspec --version) · HEAD $(git -C "$R" rev-parse --short HEAD)"

echo
echo "## (a) ee8f6f8e4 의 a233 change 만 꺼내 strict / 비 strict"
mkdir "$T/a"
git -C "$R" archive ee8f6f8e4 -- "openspec/changes/$A233/" | tar -x -C "$T/a"
echo "꺼낸 파일:"; (cd "$T/a" && find . -type f | sort)
set +e
(cd "$T/a" && openspec validate "$A233" --strict --no-interactive) >"$T/a.strict" 2>&1; rc_s=$?
(cd "$T/a" && openspec validate "$A233" --no-interactive) >"$T/a.plain" 2>&1; rc_p=$?
set -e
echo "--- --strict rc=$rc_s"; cat "$T/a.strict"
echo "--- --strict 없음 rc=$rc_p"; cat "$T/a.plain"

echo
echo "## (b) checkout-index 로 꺼낸 파일 집합별 판정"
echo "인덱스 파일 수: openspec/ 전체 $(git -C "$R" ls-files -- openspec/ | wc -l) · openspec/specs/ $(git -C "$R" ls-files -- openspec/specs/ | wc -l) · openspec/changes/archive/ $(git -C "$R" ls-files -- openspec/changes/archive/ | wc -l)"
echo "openspec/ 바로 아래 추적 파일: $(git -C "$R" ls-files -- 'openspec/*' | grep -v '^openspec/[^/]*/' | tr '\n' ' ')"
echo "openspec/config.yaml 추적 여부: $(git -C "$R" ls-files -- openspec/config.yaml | wc -l)개 · 작업 트리 존재: $(test -e "$R/openspec/config.yaml" && echo 있음 || echo 없음)"
extract() { # $1=대상 디렉터리, 나머지=경로 명세
  local dst="$1"; shift; mkdir -p "$dst"
  git -C "$R" ls-files -z -- "$@" | (cd "$R" && git checkout-index --prefix="$dst/" -z --stdin)
}
extract "$T/full" openspec/
echo
echo "### (b1) change 디렉터리만 vs openspec/ 전체 — a166(MODIFIED delta 있음)"
extract "$T/only" "openspec/changes/a166-account-shared-rate-limit/"
set +e
(cd "$T/only" && openspec validate a166-account-shared-rate-limit --strict --no-interactive) >"$T/only.out" 2>&1; echo "change 만 rc=$?"
(cd "$T/full" && openspec validate a166-account-shared-rate-limit --strict --no-interactive) >"$T/full.out" 2>&1; echo "openspec/ 전체 rc=$?"
echo "diff(change 만 → 전체):"; diff "$T/only.out" "$T/full.out"
set -e
echo
echo "### (b2) openspec/specs/ + change 디렉터리 vs openspec/ 전체 — 진행 중 change 전수"
for id in $(git -C "$R" ls-files -- openspec/changes/ | cut -d/ -f3 | grep -vx archive | sort -u); do
  rm -rf "$T/min"; extract "$T/min" openspec/specs/ "openspec/changes/$id/"
  set +e
  (cd "$T/min" && openspec validate "$id" --strict --no-interactive) >"$T/min.out" 2>&1; m=$?
  (cd "$T/full" && openspec validate "$id" --strict --no-interactive) >"$T/f.out" 2>&1; f=$?
  set -e
  if [ "$m" = "$f" ] && cmp -s "$T/min.out" "$T/f.out"; then s=SAME; else s=DIFF; fi
  echo "$id min_rc=$m full_rc=$f 출력 $s"
done

echo
echo "## (c) change 하나($SELF) 꺼내기 + 검증 소요 5회"
for i in 1 2 3 4 5; do
  rm -rf "$T/c"
  t0=$(date +%s%N); extract "$T/c" openspec/specs/ "openspec/changes/$SELF/"; t1=$(date +%s%N)
  (cd "$T/c" && openspec validate "$SELF" --strict --no-interactive >/dev/null 2>&1) || echo "rc=$?"
  t2=$(date +%s%N)
  echo "run$i extract_ms=$(( (t1-t0)/1000000 )) validate_ms=$(( (t2-t1)/1000000 )) total_ms=$(( (t2-t0)/1000000 ))"
done | tee "$T/c.txt"
med() { sort -n | sed -n 3p; }
echo "중앙값 validate_ms=$(sed 's/.*validate_ms=\([0-9]*\).*/\1/' "$T/c.txt" | med) total_ms=$(sed 's/.*total_ms=\([0-9]*\).*/\1/' "$T/c.txt" | med)"
