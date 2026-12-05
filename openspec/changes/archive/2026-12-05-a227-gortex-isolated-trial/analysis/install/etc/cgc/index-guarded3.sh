#!/bin/bash
# a227 v4 Manager Y2 색인 3(index3): 풀 env 없음(cgc 기본) · DB $ISO/cgc/db3/kuzudb · 그 밖은 index2(index-guarded.sh) 와 같음.
# index2 와 다른 점(Y2 지시분만):
#  - 메모리 감시를 색인 띄우기 **전**에 걸고(0 초부터) 모든 표본을 남김(10 초 간격, cgc pid 를 찾기 전에도 avail 기록)
#  - 시작 시 host MemAvailable 과 예상 풀 min(4GiB, max(256MiB, avail/2)) 기록
#  - 래퍼 안에서 env 전체와 /proc/meminfo 의 MemTotal · MemAvailable 을 cgc 를 띄우기 직전에 남김(같은 래퍼 호출 안)
# 사용: index-guarded3.sh  (태그는 index3 고정)
ISO=/home/daniel/a227-gortex; CG=$ISO/cgc; tag=index3; M=$CG/log/$tag.memguard
bash $CG/etc/pcheck.sh "${tag}-before" > $CG/log/$tag.pcheck-before.txt
a0=$(awk '/MemAvailable/{print $2}' /proc/meminfo)
python3 -I -c "import sys; a=int(sys.argv[1])*1024; print('host_start', sys.argv[2], 'MemAvailable_kB=%s expected_pool_bytes=%d (min(4GiB, max(256MiB, avail//2)))' % (sys.argv[1], min(4*1024**3, max(256*1024**2, a//2))))" "$a0" "$(date -Is)" > $CG/log/$tag.start
# 0 초부터 감시: TERM 대상은 cgc 색인 프로세스(pid 를 찾으면). 찾기 전에도 표본은 남김.
( echo "memguard start $(date -Is) threshold_kb=4194304 interval_s=10" >> $M
  cp=""; seen=0
  while :; do
    [ -z "$cp" ] && cp=$(pgrep -f "bin/cgc index --no-progress" | head -1)
    a=$(awk '/MemAvailable/{print $2}' /proc/meminfo)
    if [ -n "$cp" ]; then
      if ! kill -0 $cp 2>/dev/null; then echo "$(date +%T) cgc_pid=$cp exited avail_kb=$a" >> $M; break; fi
      seen=1; r=$(ps -o rss= -p $cp 2>/dev/null | tr -d ' ')
      echo "$(date +%T) cgc_pid=$cp rss_kb=$r avail_kb=$a" >> $M
      if [ "${a:-0}" -lt 4194304 ]; then echo "MEMGUARD KILL avail_kb=$a rss_kb=$r at $(date -Is)" >> $M; kill -TERM $cp; break; fi
    else
      echo "$(date +%T) cgc_pid=none avail_kb=$a" >> $M
      [ -e $CG/log/$tag.launched-done ] && break
    fi
    sleep 10
  done
  echo "memguard end $(date -Is)" >> $M ) &
mg=$!
A227_CGC_POOL_MB=default A227_CGC_DBDIR=db3 bash $CG/etc/run.sh "$tag" /usr/bin/sh -c \
  'env | LC_ALL=C sort > '"$CG/log/$tag.env-inside"'; grep -E "^Mem(Total|Available):" /proc/meminfo > '"$CG/log/$tag.meminfo-inside"'; date -Is >> '"$CG/log/$tag.meminfo-inside"'; exec "$@"' \
  a227-index3 /usr/bin/time -v -o $CG/log/$tag.time cgc index --no-progress $CG/snap/TossOS &
bg=$!
max=0
while kill -0 $bg 2>/dev/null; do
  s=$(du -sb $ISO 2>/dev/null | cut -f1); [ "$s" -gt "$max" ] && max=$s
  if [ "$s" -gt 9800000000 ]; then echo "DISKGUARD KILL size=$s at $(date -Is)" >> $CG/log/$tag.guard; kill -TERM $bg; fi
  sleep 10
done
wait $bg; echo "guard end max_iso_bytes=$max at $(date -Is)" >> $CG/log/$tag.guard
touch $CG/log/$tag.launched-done; wait $mg
bash $CG/etc/pcheck.sh "${tag}-after" > $CG/log/$tag.pcheck-after.txt
echo DONE
