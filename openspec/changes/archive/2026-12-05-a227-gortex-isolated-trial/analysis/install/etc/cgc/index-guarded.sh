#!/bin/bash
# 색인 실행 + $ISO 10 GB 상한 감시(9.8e9 B 에서 래퍼를 끝냄 — v3 diskguard 와 같은 문턱). 사용: index-guarded.sh <태그>
ISO=/home/daniel/a227-gortex; CG=$ISO/cgc; tag=$1
bash $CG/etc/pcheck.sh "${tag}-before" > $CG/log/$tag.pcheck-before.txt
A227_CGC_DBDIR=${A227_CGC_DBDIR:-db} bash $CG/etc/run.sh "$tag" /usr/bin/time -v -o $CG/log/$tag.time cgc index --no-progress $CG/snap/TossOS &
bg=$!
max=0
# Manager Y1.1: MemAvailable < 4194304 kB 이면 cgc 에 TERM(운영 엔진 보호). 경합 없게 색인 시작과 같은 스크립트에서 걺.
( cp=""; for i in $(seq 1 60); do cp=$(pgrep -f "bin/cgc index --no-progress" | head -1); [ -n "$cp" ] && break; sleep 1; done
  echo "memguard start $(date -Is) cgc_pid=$cp threshold_kb=4194304" >> $CG/log/$tag.memguard-kill
  while [ -n "$cp" ] && kill -0 $cp 2>/dev/null; do a=$(awk '/MemAvailable/{print $2}' /proc/meminfo); r=$(ps -o rss= -p $cp 2>/dev/null)
    echo "$(date +%T) rss_kb=$r avail_kb=$a" >> $CG/log/$tag.memguard-kill
    if [ "${a:-0}" -lt 4194304 ]; then echo "MEMGUARD KILL avail_kb=$a rss_kb=$r at $(date -Is)" >> $CG/log/$tag.memguard-kill; kill -TERM $cp; break; fi; sleep 20; done
  echo "memguard end $(date -Is)" >> $CG/log/$tag.memguard-kill ) &
while kill -0 $bg 2>/dev/null; do
  s=$(du -sb $ISO 2>/dev/null | cut -f1); [ "$s" -gt "$max" ] && max=$s
  if [ "$s" -gt 9800000000 ]; then echo "DISKGUARD KILL size=$s at $(date -Is)" >> $CG/log/$tag.guard; kill -TERM $bg; fi
  sleep 10
done
wait $bg; echo "guard end max_iso_bytes=$max at $(date -Is)" >> $CG/log/$tag.guard
bash $CG/etc/pcheck.sh "${tag}-after" > $CG/log/$tag.pcheck-after.txt
echo DONE
