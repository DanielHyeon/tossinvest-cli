#!/bin/bash
# a227 디스크 감시(design D1 멈춤 조건 「$ISO 10 GB 초과」): $ISO 가 상한에 닿기 전에 gortex 를 끊음.
# 사용: diskguard.sh <상한바이트> <로그> <ctl 디렉터리>. ctl/timeline.txt 에 「exit rc」 가 찍히거나 3 시간이 지나면 끝남.
# (1판은 pgrep 으로 종료를 판정했음. 1판은 커밋되지 않았고 $ISO 에도 남지 않음(이 2판으로 덮어씀). 2판으로 바꾼 것은 드라이버 기록이 더 확실해서임 —
#  「12:14:56 에 gortex 가 살아 있는데도 끝났다」 는 옛 기록은 원문과 어긋나 철회: ctl-smoke timeline 은 356.007 s 에 exit rc=0 이고 파일 mtime 12:14:55.93 이라
#  감시 종료 12:14:56 은 세션 끝 뒤임 — gstack v3 P3-6.)
# gstack v3 P3-6: du 가 실패해 크기가 비면 상한 검사가 영영 참이 되지 않으므로 그때는 기록하고 gortex 를 끊음(fail closed).
#  이 줄은 커밋 사본에서만 고쳤고 이 판으로 다시 돌리지 않았음 — 실행된 판은 du 실패 검사 없이 돌았음(diskguard.log 에 du 실패 흔적 없음).
ISO=${A227_ISO:-/home/daniel/a227-gortex}; lim=$1;  # A227_ISO: gstack v3 P3-9
 log=$2; ctl=$3; max=0; end=$(( $(date +%s) + 10800 ))
while ! grep -q 'exit rc' "$ctl/timeline.txt" 2>/dev/null && [ "$(date +%s)" -lt "$end" ]; do
  s=$(du -sb "$ISO" 2>/dev/null | cut -f1)
  if [ -z "$s" ]; then echo "$(date -Is) du 실패 — 크기 모름, gortex 를 끊음" >> "$log"; pkill -TERM -f "gortex mcp"; sleep 5; pkill -KILL -f "gortex mcp"; break; fi
  [ "$s" -gt "$max" ] && max=$s
  if [ "$s" -ge "$lim" ]; then echo "$(date -Is) LIMIT size=$s >= $lim — killing gortex" >> "$log"; pkill -TERM -f "gortex mcp"; sleep 5; pkill -KILL -f "gortex mcp"; break; fi
  sleep 5
done
echo "$(date -Is) guard end ctl=$ctl max=$max" >> "$log"
