#!/usr/bin/env bash
# KR 실호출 한 회차. 근거: 사람 승인 2026-12-24 · 2026-12-25, design D10 171 · 174. 쓰는 법:
#   kr-run.sh <출력 폴더> <상태 뿌리 폴더> <키 폴더> <이름표> <fills|signals> <실행 날짜> <max-calls> <max-dart-calls(체결은 0)> <코드 기준 sha> <허용 KST 날짜> <시작 HMM> <끝 HMM> [체결 회차 이름표]
# 출력 폴더 · 상태 뿌리 폴더 · 키 폴더는 인자로 받고 저장소에 적지 않음. 키와 장부가 있는 자리가 커밋에 남지 않게 하기 위함.
# 폴더 셋은 절대경로로 줌. 중간에 워크트리로 옮겨 가므로 상대경로는 다른 자리를 가리키게 됨.
# 허용 창 밖 · 코드 기준 다름 · (신호 회차) 체결 회차가 rc 0 이 아니거나 429 가 있었으면 아무것도 부르지 않고 멈춤. 출력은 파일로만.
# 종료 코드(아래 말고는 go run 이 돌려준 rc 그대로):
#   92 인자 부족 · 93 단계 인자 · 94 체결 회차 미성공/429 · 95 같은 이름표 출력 있음
#   96 코드 기준 다름 · 97 워크트리 못 찾음 · 98 허용 창 밖
set -uo pipefail
if [ $# -lt 12 ]; then
  echo "쓰는 법: kr-run.sh <출력 폴더> <상태 뿌리 폴더> <키 폴더> <이름표> <fills|signals> <실행 날짜> <max-calls> <max-dart-calls(체결은 0)> <코드 기준 sha> <허용 KST 날짜> <시작 HMM> <끝 HMM> [체결 회차 이름표]" >&2; exit 92
fi
S=$1; R=$2; K=$3
label=$4; stage=$5; day=$6; calls=$7; dart=$8; want=$9; okdate=${10}; from=${11}; to=${12}; fillsLabel=${13:-}
# 이 파일이 든 워크트리를 씀. 경로를 박으면 다른 체크아웃의 코드를 부를 수 있기 때문임.
D=$(git -C "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" rev-parse --show-toplevel)
out=$S/kr-run-$label.txt
if [ -e "$out" ]; then echo "이미 부른 이름표 $label — 부르지 않음" >&2; exit 95; fi
now=$(TZ=Asia/Seoul date "+%Y-%m-%d %-H%M")
if [ "${now% *}" != "$okdate" ] || [ "${now#* }" -lt "$from" ] || [ "${now#* }" -ge "$to" ]; then
  echo "창 밖($now KST, 허용 $okdate $from~$to) — 부르지 않음" > "$out"; echo "rc=98" >> "$out"; exit 98
fi
case "$stage" in
  fills) extra=() ;;
  signals)
    # 사람 조건: 체결 회차에서 429 나 한도 응답이 한 번이라도 나오면 신호 회차도 멈춤. 체결 회차가 성공(rc 0)하지 않았어도 멈춤.
    f=$S/kr-run-$fillsLabel.txt
    if [ -z "$fillsLabel" ] || [ ! -e "$f" ] || ! grep -qx 'rc=0' "$f" || grep -q '429×' "$f"; then
      echo "체결 회차($fillsLabel)가 rc 0 이 아니거나 429 가 있었음 — 신호 회차를 부르지 않음" > "$out"; echo "rc=94" >> "$out"; exit 94
    fi
    extra=(--max-dart-calls "$dart" --disclosure-cache "$R/disclosure-cache") ;;
  *) echo "단계 인자 $stage" > "$out"; echo "rc=93" >> "$out"; exit 93 ;;
esac
# 빈 값을 먼저 거름. bash 의 cd "" 는 실패하지 않고 지금 폴더에 머물기 때문임.
[ -n "$D" ] || exit 97
cd "$D" || exit 97
head=$(git rev-parse HEAD)
if ! git diff --quiet "$want" HEAD -- tools internal go.mod go.sum || [ -n "$(git status --porcelain -- tools internal go.mod go.sum)" ]; then
  echo "기준 $want 와 HEAD $head 사이에 코드 차이가 있거나 코드 작업 트리가 깨끗하지 않음 — 부르지 않음" > "$out"; echo "rc=96" >> "$out"; exit 96
fi
{
  echo "시작 $(TZ=Asia/Seoul date '+%F %T %Z') HEAD $head 이름표 $label 단계 $stage --max-calls $calls --max-dart-calls $dart"
  echo "\$ go run ./tools/a233-lane-paper-compare run --market KR --date $day --stage $stage --config-dir <둘째 키 폴더> --max-calls $calls ${extra[*]/$R/<시험용>} --state <시험용>/state"
} > "$out"
t0=$(date +%s.%N)
env -u GODEBUG go run ./tools/a233-lane-paper-compare run --market KR --date "$day" --stage "$stage" \
  --config-dir "$K" --max-calls "$calls" "${extra[@]}" --state "$R/state" >> "$out" 2>&1
rc=$?
t1=$(date +%s.%N)
{
  echo "rc=$rc"
  echo "끝 $(TZ=Asia/Seoul date '+%F %T %Z') 걸린 시간 $(python3 -c "print('%.1f' % ($t1-$t0))")초(빌드 포함)"
} >> "$out"
exit $rc
