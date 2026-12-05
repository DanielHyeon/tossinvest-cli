#!/bin/bash
# a227 v4 6.4 완료 판정 재료 수집(X3 · X4). 사용: completion.sh <색인 태그>. 질의(6.5) 전에 돎.
# gstack v4 P3-6: 엄격 모드 · 태그 필수 · 옛 산출물 재사용 거부(먼저 지움 — run.sh 는 늘 rc 0 이라 질의가 실패하면 json 이 없어 다음 단계가 멈춤) ·
#   스냅숏 접두사는 _harness/cgc_prefix.txt 한 곳에서 읽음(metrics.py · verify/recompute_cgc.py 와 같은 정본).
set -euo pipefail
: "${1:?tag}"
ISO=/home/daniel/a227-gortex; CG=$ISO/cgc; t=$1; A=/home/daniel/tossos-work/a227/openspec/changes/a227-gortex-isolated-trial/analysis
U=/home/daniel/.local/share/uv/tools/codegraphcontext; P=$(cat "$A/_harness/cgc_prefix.txt")
[ -n "$P" ] && [ -d "$P" ] || { echo "cgc_prefix.txt 접두사가 비었거나 디렉터리가 아님: '$P'" >&2; exit 2; }
for f in "$CG/log/${t}-stats.json" "$CG/log/${t}-controls.json" "$CG/log/${t}-completion.json"; do
  [ -e "$f" ] && { echo "옛 산출물 지움(재사용 거부): $f"; rm -f -- "$f"; }
done
# Y2: DB 디렉터리는 A227_CGC_DBDIR(기본 db). 래퍼 run.sh 호출에도 같은 값이 넘어감(env 상속).
DBD=${A227_CGC_DBDIR:-db}; export A227_CGC_DBDIR=$DBD
echo "## 1. rc · stderr 판정 줄 수(X3 · X4.4 · X9)"
grep "$t" $CG/log/windows.txt
for pat in 'Error parsing .*\.go with go parser' 'Failed to initialize parser for go' 'DownloadError' 'Database Configuration Error' 'Failed to initialize KùzuDB' 'Buffer manager exception' 'Traceback' 'failed to parse'; do
  printf '%s\tstdout=%s\tstderr=%s\n' "$pat" "$(grep -cE "$pat" $CG/log/$t.out)" "$(grep -cE "$pat" $CG/log/$t.err)"
done
echo "## 2. DB(X4.1 · X4.3)"
stat -c '%F %s %y %n' $CG/$DBD/kuzudb 2>&1; ls -la $CG/$DBD; du -sb $CG/$DBD
[ -e $CG/home/.codegraphcontext/global/db ] && echo "X4.3 FAIL global/db exists" || echo "X4.3 PASS \$ISO/cgc/home/.codegraphcontext/global/db 부재"
echo "HOME tree: $(find $CG/home -path $CG/home/.cache -prune -o -printf '%M %s %P\n' | tr '\n' ';')"
echo "## 3. query_cgc.py stats(X4.2) · controls(W2.3) — 래퍼 안, python -I"
bash $CG/etc/run.sh ${t}-stats $U/bin/python -I $CG/etc/query_cgc.py stats $CG/$DBD/kuzudb $CG/log/${t}-stats.json; cat $CG/log/${t}-stats.out; head -c 2000 $CG/log/${t}-stats.err
bash $CG/etc/run.sh ${t}-controls $U/bin/python -I $CG/etc/query_cgc.py controls $CG/$DBD/kuzudb $P $CG/etc/controls.json $CG/log/${t}-controls.json; cat $CG/log/${t}-controls.out; head -c 2000 $CG/log/${t}-controls.err
echo "## 4. W2.2 집합 대조(host, metrics.py completion)"
python3 -I -B $A/_harness/metrics.py completion $ISO/answers/A $CG/snap/TossOS $A/measure/sample.json $CG/log/${t}-stats.json $CG/log/${t}-completion.json
