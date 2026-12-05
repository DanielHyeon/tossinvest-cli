#!/bin/bash
# X7 양성 대조: scratchpad 의 shebang 스크립트 `cgc` + sleep 을 띄워 X7 패턴이 잡는지 확인.
set -u
SP=/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad
mkdir -p $SP/pc && printf '#!/usr/bin/python3\nimport time\ntime.sleep(5)\n' > $SP/pc/cgc && chmod 700 $SP/pc/cgc
$SP/pc/cgc index x & pc=$!
sleep 1
got=$(/usr/bin/pgrep -f '(^|[ /])(cgc|codegraphcontext)( |$)' | grep -v -x -e "$$" -e "$PPID" | tr '\n' ',')
echo "positive-control pid=$pc pgrep=[$got] -> $(echo ",$got" | grep -q ",$pc," && echo DETECTED || echo MISSED)"
/usr/bin/ps -o pid=,comm=,etimes= -p "$pc"
wait $pc; rm -rf $SP/pc
