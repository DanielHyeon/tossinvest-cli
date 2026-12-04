#!/usr/bin/env bash
# 사용: cand.sh <A|AQ|B> <probe|regress> — 스크래치 worktree(wt-<C>, detached 412636f8d)의 사본에 후보를 적용하고 잼.
set -uo pipefail
# 준비(커밋된 사본 기준): S 는 스크래치 폴더(필수 환경변수), 그 아래 wt-<C> 는 `git worktree add --detach $S/wt-<C> 412636f8d`,
# 그 worktree 의 internal/app/engine/ 에 experiments/engine_zz_a221_*_test.go.txt 를 .go 로 복사, apply_candidate.py 는 이 폴더에서 $S 로 복사.
C=$1; PHASE=$2; S=${A221_SCRATCH:?스크래치 폴더}; W=$S/wt-$C
cd "$W" || exit 9
[ "$(git rev-parse --show-toplevel)" = "$W" ] || exit 9
[ "$(git rev-parse HEAD)" = 412636f8d9e27c420986bbccb59b1826baf920cf ] || exit 9
if git diff --quiet -- internal/app/engine/exitloop.go; then
  python3 "$S/apply_candidate.py" "$C" internal/app/engine/exitloop.go || exit 9
  python3 - <<'PY'
p='internal/app/engine/exit_held_proposal.go'
s=open(p).read()
s=s.replace("	awaitingClose bool\n}", "	awaitingClose bool\n	// reread 는 a221 후보 — 같은 주기 재확인으로 치워졌음.\n	reread bool\n}",1)
open(p,'w').write(s)
PY
  gofmt -l internal/app/engine/
  git diff -- internal/app/engine/exitloop.go internal/app/engine/exit_held_proposal.go > "$S/candidate$C.diff"
fi
go build ./internal/app/engine/ && go vet -tags tossos_testseams ./internal/app/engine/ > "$S/vet-$C.txt" 2>&1; echo "$C vet rc=$?"
if [ "$PHASE" = probe ]; then
  go test ./internal/app/engine -run 'TestA221Probe$' -count=1 -v > "$S/probe-candidate$C.txt" 2>&1; echo "$C probe rc=$?"
  go test -tags tossos_testseams ./internal/app/engine -run 'TestA221ProbeAdmittedFloorBand' -count=1 -v > "$S/probe-a150-band-candidate$C.txt" 2>&1; echo "$C a150 probe rc=$?"
else
  go test -timeout 45m -tags tossos_testseams ./internal/app/engine ./internal/exitpolicy ./internal/journal -count=1 > "$S/regress-seams-candidate$C.txt" 2>&1; echo "$C regress seams rc=$?"
fi
