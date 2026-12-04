#!/usr/bin/env bash
# a223 축소 회귀(사본) — 후보 diff 가 닿는 패키지 위주. 전체 ./... 아님.
set -u
S=${SCRATCH:?}
run() { local d=$1 label=$2; shift 2
  ( cd $S/$d && go test -count=1 -timeout 45m "$@" ) > $S/r2-$d-$label.txt 2>&1; echo "rc=$?" >> $S/r2-$d-$label.txt; }
run cand-c engine ./internal/app/engine &
run cand-c2 engine ./internal/app/engine &
( run cand-b exitpolicy ./internal/exitpolicy
  run cand-b journal-rev -run 'A084' ./internal/journal
  run cand-b engine-rev -run 'A084|A220' ./internal/app/engine ) &
( run cand-a pkgs ./internal/costs ./internal/risk ./internal/exitpolicy ./internal/measure ./internal/console
  run head pkgs ./internal/measure ./internal/console
  run cand-a engine-be -run 'A218|A219|A220' ./internal/app/engine
  run head engine-be -run 'A218|A219|A220' ./internal/app/engine ) &
wait
echo done > $S/r2.done
# 이후 수동 재실행(덮어씀): cand-b · head journal-rev 는 -run 'A084' 가 0 시험이라
#   -run 'Quarantine|ReJudge|Revision|Rollback|Rejudgement|Selector' ./internal/journal 로 다시 돌림.
#   head · cand-c · cand-c2 의 -run 'TestA091TheReportFitsItsShare' ./internal/app/engine 를 부하 14 에서 단독으로 재실행(*-a091.txt).
