#!/usr/bin/env bash
# a234 gstack r2: 충돌 rebase · 충돌 cherry-pick · squash merge 에서 git 이 pre-commit 을 몇 번 부르는지 임시 저장소에서 잰다.
# 실행: bash measure_r2_hook_calls.sh > r2-hook-calls.txt (임시 디렉터리만 씀, 끝나면 지움)
set -euo pipefail
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
R="$T/repo"; L="$T/log"; mkdir -p "$R"
g() { git -C "$R" "$@"; }
g init -q -b main
[ "$(g rev-parse --show-toplevel)" = "$R" ]
g config user.name t; g config user.email t@t.invalid
mkdir "$R/hooks"
printf '#!/bin/sh\necho "pre-commit ran MERGE_HEAD=$(git rev-parse -q --verify MERGE_HEAD >/dev/null && echo yes || echo no)" >>"%s"\n' "$L" >"$R/hooks/pre-commit"
chmod 755 "$R/hooks/pre-commit"
g config core.hooksPath "$R/hooks"
echo "# $(git --version) · $(date -Is)"
echo base >"$R/f"; g add f; g commit -q --no-verify -m base
g checkout -q -b feat; echo feat >"$R/f"; g commit -q --no-verify -am feat
g checkout -q main; echo main >"$R/f"; g commit -q --no-verify -am main
FEAT=$(g rev-parse feat)
: >"$L"
echo "== rebase(충돌) --continue"
g checkout -q feat; g rebase main >/dev/null 2>&1 || true
echo resolved >"$R/f"; g add f; GIT_EDITOR=true g rebase --continue >/dev/null 2>&1
echo "훅 호출 $(wc -l <"$L")회"; cat "$L"; : >"$L"
echo "== cherry-pick(충돌) --continue"
g checkout -q main; g checkout -q -b cp; g cherry-pick "$FEAT" >/dev/null 2>&1 || true
echo resolved2 >"$R/f"; g add f; GIT_EDITOR=true g cherry-pick --continue >/dev/null 2>&1
echo "훅 호출 $(wc -l <"$L")회"; cat "$L"; : >"$L"
echo "== merge --squash 뒤 commit"
g checkout -q main; g checkout -q -b sq; g branch -q side main~1
g checkout -q side; echo s >"$R/g"; g add g; g commit -q --no-verify -m side
g checkout -q sq; g merge --squash side >/dev/null 2>&1; g commit -q -m squash
echo "훅 호출 $(wc -l <"$L")회"; cat "$L"
