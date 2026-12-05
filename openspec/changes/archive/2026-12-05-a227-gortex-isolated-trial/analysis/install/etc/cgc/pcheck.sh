#!/bin/bash
# a227 v4 공유 영역 · cgc 프로세스 점검(W7 · X7, 래퍼 밖 · 읽기만). 사용: pcheck.sh <태그>
#  - ~/.codegraphcontext 는 메타데이터만(find -printf). 파일 내용은 열지 않음. 원문 목록은 $ISO/cgc/log 에만 둠(경로 이름을 저장소에 커밋하지 않음).
#  - pgrep 패턴은 X7 글자 그대로. pid · comm · etimes 만 남김(cmdline 안 남김). 자기 셸 · 부모는 pid 로 뺌(pgrep 은 자신을 스스로 뺌).
set -u
ISO=/home/daniel/a227-gortex; tag=$1; L=$ISO/cgc/log
echo "## pcheck $tag at $(date -Is) (epoch $(date +%s.%N))"
/usr/bin/find /home/daniel/.codegraphcontext -xdev -printf '%T@ %s %p\n' 2>&1 | LC_ALL=C sort > $L/shared-$tag.txt
echo "shared-area entries=$(wc -l < $L/shared-$tag.txt) sha256=$(sha256sum < $L/shared-$tag.txt | cut -c1-64) max_mtime=$(cut -d' ' -f1 $L/shared-$tag.txt | LC_ALL=C sort -n | tail -1)"
pids=$(/usr/bin/pgrep -f '(^|[ /])(cgc|codegraphcontext)( |$)' | grep -v -x -e "$$" -e "$PPID" | tr '\n' ',' | sed 's/,$//')
if [ -n "$pids" ]; then echo "cgc-procs:"; /usr/bin/ps -o pid=,comm=,etimes= -p "$pids"; else echo "cgc-procs: none"; fi
