#!/bin/bash
# a227 V6 쓰기 쓸기: stamp 이후 /home/daniel · /tmp(-xdev)에서 바뀐 경로를 분류함.
#   ALLOWED  = design V6 허용 목록($ISO · a227 worktree 의 .codegraph/ .sdd/ change 디렉터리 · go 텔레메트리 · gh 상태 · 세션 scratchpad)
#   NOISE    = 사전 등록한 병행 세션 · 데스크톱 앱 경로(2026-12-05 11:4x 기준선 쓸기에서 a227 단계 전에 관측, pre.txt 에 원문)
#   UNLISTED = 둘 다 아님 → 멈춤 조건 후보(원문을 보고 판정)
# 사용: sweep.sh <stamp파일> <출력파일> [세션 scratchpad — 주면 허용 목록에 듦](gstack v3 P3-9: 세션 경로를 박지 않음)
set -u
stamp=$1; out=$2; SP=${3:-}
ISO=${A227_ISO:-/home/daniel/a227-gortex}
H=/home/daniel
WT=${A227_WT:-$H/tossos-work/a227}
# 빈 SP 로 「$SP(/|$)」 를 넣으면 「^(/|$)」 가 되어 모든 경로가 ALLOWED 가 되므로, 줄 때만 넣음
sp_re=""; [ -n "$SP" ] && sp_re="|$SP(/|\$)"
allowed_re="^($ISO(/|\$)|$WT/\.codegraph(/|\$)|$WT/\.sdd(/|\$)|$WT/openspec/changes/a227-gortex-isolated-trial(/|\$)|$H/\.config/go/telemetry(/|\$)|$H/\.config/gh(/|\$)|$H/\.local/state/gh(/|\$)|$H/\.cache/gh(/|\$)$sp_re)"
noise_re="^(/tmp\$|$H\$|/tmp/claude-1000(/|\$)|/tmp/Test[^/]*(/|\$)|/tmp/go-build[0-9]*(/|\$)|$H/\.config/(google-chrome|Code|Codex|Claude|ponytail|tossctl)(/|\$)|$H/\.cache/(google-chrome|tracker3|claude-cli-nodejs)(/|\$)|$H/\.pg0(/|\$)|$H/\.local/share/(ai-memory|rtk)(/|\$)|$H/\.local/state/codex(/|\$)|$H/\.gstack(/|\$)|$H/\.copilot(/|\$)|$H/\.claude/(projects|sessions|backups|todos|shell-snapshots|statsig|plugins|file-history|debug|ide|history\.jsonl)(/|\$)|$H/\.claude\.json(\.backup|\.tmp|\.lock)?[^/]*\$|$H/\.claude\$|$H/tossos-work\$|$H/\.codex/(models_cache\.json|logs_[0-9]+\.sqlite[^/]*|sessions|log|history\.jsonl|state_[0-9]+\.sqlite[^/]*)(/|\$)|$H/\.claude/skills/synced(/|\$))"
# $ISO 는 쓰기가 많아 내려가지 않고(-prune) 최상위만 허용으로 셈
find $H /tmp -xdev \( -path "$ISO" -prune -printf 'PRUNED %p\n' \) -o -newer "$stamp" -print 2>/dev/null > "$out.raw"
grep -v '^PRUNED ' "$out.raw" | while IFS= read -r p; do
  if [[ $p =~ $allowed_re ]]; then echo "ALLOWED $p"
  elif [[ $p =~ $noise_re ]]; then echo "NOISE $p"
  else echo "UNLISTED $p"; fi
done > "$out.cls"
{
echo "## sweep stamp=$stamp ($(stat -c %y "$stamp")) at $(date -Is)"
echo "## counts"; awk '{print $1}' "$out.cls" | sort | uniq -c
echo "## UNLISTED (전부)"; grep '^UNLISTED' "$out.cls" || echo "(0)"
echo "## ALLOWED (경로 접두 요약)"; grep '^ALLOWED' "$out.cls" | awk '{print $2}' | cut -d/ -f1-7 | sort | uniq -c
echo "## NOISE (경로 접두 요약)"; grep '^NOISE' "$out.cls" | awk '{print $2}' | cut -d/ -f1-5 | sort | uniq -c
} > "$out"
cat "$out"
