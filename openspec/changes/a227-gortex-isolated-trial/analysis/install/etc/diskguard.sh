#!/bin/bash
# a227 디스크 감시(design D1 멈춤 조건 「$ISO 10 GB 초과」): $ISO 가 상한에 닿기 전에 gortex 를 끊음.
# 사용: diskguard.sh <상한바이트> <로그> <ctl 디렉터리>. ctl/timeline.txt 에 「exit rc」 가 찍히거나 3 시간이 지나면 끝남.
# (1판은 pgrep 으로 종료를 판정했는데 12:14:56 에 gortex 가 살아 있는데도 끝났음 — 2026-12-05 실측. 그래서 드라이버 기록으로 바꿈)
ISO=/home/daniel/a227-gortex; lim=$1; log=$2; ctl=$3; max=0; end=$(( $(date +%s) + 10800 ))
while ! grep -q 'exit rc' "$ctl/timeline.txt" 2>/dev/null && [ "$(date +%s)" -lt "$end" ]; do
  s=$(du -sb "$ISO" 2>/dev/null | cut -f1); [ "$s" -gt "$max" ] && max=$s
  if [ "$s" -ge "$lim" ]; then echo "$(date -Is) LIMIT size=$s >= $lim — killing gortex" >> "$log"; pkill -TERM -f "gortex mcp"; sleep 5; pkill -KILL -f "gortex mcp"; break; fi
  sleep 5
done
echo "$(date -Is) guard end ctl=$ctl max=$max" >> "$log"
