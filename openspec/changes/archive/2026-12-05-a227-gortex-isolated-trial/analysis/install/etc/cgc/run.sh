#!/bin/bash
# 래퍼 실행 창 기록(W7: 공유 영역 변화가 cgc 실행 창 안인지 가름). 사용: run.sh <태그> <cgc-sandbox.sh 인자…>
ISO=/home/daniel/a227-gortex; tag=$1; shift
s=$(date +%s.%N); echo "START $tag $s $(date -Is)" >> $ISO/cgc/log/windows.txt
$ISO/cgc/etc/cgc-sandbox.sh "$@" </dev/null > $ISO/cgc/log/$tag.out 2> $ISO/cgc/log/$tag.err; rc=$?
e=$(date +%s.%N); echo "END   $tag $e $(date -Is) rc=$rc" >> $ISO/cgc/log/windows.txt
echo "rc=$rc"
