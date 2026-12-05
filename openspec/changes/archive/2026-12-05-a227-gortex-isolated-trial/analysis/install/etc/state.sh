#!/bin/bash
# a227 사전 · 사후 상태 스냅숏(evidence 3-0 · 3-6 + design D1 · V6 추가 항목). 래퍼 밖에서 읽기만 함.
# 사용: state.sh <출력파일>. 같은 스크립트를 사전 · 사후에 돌리고 diff 로 비교함.
set -u
ISO=${A227_ISO:-/home/daniel/a227-gortex}  # gstack v3 P3-9: 재측정 때 바꿀 곳은 env A227_ISO 하나(기본값 = 이번 실행 경로)
TOSS=/mnt/D/Axipient/workspace/TossOS
WT=${A227_WT:-/home/daniel/tossos-work/a227}
BASE=${A227_BASE:-8d49705f9}  # 측정 사본 base(gstack v3 P3-9)
out=$1
{
echo "## when $(date -Is)"
echo "## primary HEAD"; git -C "$TOSS" rev-parse HEAD
echo "## primary status (porcelain --ignored, .codegraph/ · .sdd/ 제외 — 기존 sync 훅 · 병행 세션이 씀)"
git -C "$TOSS" status --porcelain=v1 --ignored | grep -v -E '^(!!|\?\?) (\.codegraph/|\.sdd/)' | sha256sum
git -C "$TOSS" status --porcelain=v1 --ignored | grep -v -E "^(!!|\?\?) (\.codegraph/|\.sdd/)" | wc -l
echo "## primary .gortex* count"; find "$TOSS" -xdev -name '.gortex*' -not -path "$TOSS/.git/*" 2>/dev/null | wc -l
echo "## worktree HEAD / branch"; git -C "$WT" rev-parse HEAD; git -C "$WT" branch --show-current
echo "## worktree protected-path diff vs base (생산 · 시험 · 설정 · 정본 — 0 이어야 함)"
git -C "$WT" diff --stat "$BASE" HEAD -- . ':!openspec/changes/a227-gortex-isolated-trial' ':!docs/pm' | tail -3
echo "## worktree .gortex* count"; find "$WT" -name '.gortex*' 2>/dev/null | wc -l
echo "## global gortex counts"
for f in ~/.claude.json ~/.claude/settings.json ~/.claude/CLAUDE.md ~/.codex/config.toml ~/.codex/AGENTS.md ~/.codex/hooks.json ~/.gitconfig; do
  [ -e "$f" ] && printf '%s %s\n' "$(grep -c -i gortex "$f" || true)" "$f"; done
echo "## global sha (~/.claude.json 은 Claude 가 계속 고쳐 써서 제외)"
sha256sum ~/.claude/settings.json ~/.claude/CLAUDE.md ~/.codex/config.toml ~/.codex/AGENTS.md ~/.codex/hooks.json ~/.gitconfig 2>&1
echo "## absent (전부 No such file 이어야 함)"
ls -d ~/.gortex ~/.claude/skills/gortex-* ~/.claude/commands/gortex-* ~/.claude/agents/gortex-* ~/.agents/skills/gortex-* ~/.codex/agents/gortex-* /run/user/1000/gortex.sock /tmp/gortex-* ~/.config/gortex ~/.local/share/gortex ~/.cache/gortex 2>&1 | sed 's/^ls: //'
echo "## gortex processes"; pgrep -af '[g]ortex' | grep -v -E 'state.sh|a227' || echo none
echo "## modcache download entries"; ls ~/go/pkg/mod/cache/download | wc -l
echo "## gh state"; ls -la --time-style=full-iso ~/.config/gh ~/.local/state/gh ~/.cache/gh 2>&1 | grep -v '^total'
echo "## go telemetry dir (허용 — 호스트 go 카운터)"; ls -la --time-style=full-iso ~/.config/go/telemetry/local 2>&1 | tail -3
echo "## ~/.cache/go-build size (병행 세션도 씀 — 참고용)"; du -sb ~/.cache/go-build 2>&1 | cut -f1
echo "## ~/.codegraph"; ls -la --time-style=full-iso ~/.codegraph ~/.codegraph/daemons 2>&1 | grep -v '^total'
echo "## ISO du"; du -sb "$ISO" 2>/dev/null | cut -f1
echo "## df /"; df -B1 / | tail -1
} > "$out" 2>&1
