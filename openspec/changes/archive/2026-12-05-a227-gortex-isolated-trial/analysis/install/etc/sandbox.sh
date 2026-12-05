#!/bin/bash
# a227 격리 래퍼(design D1 · V2 · V4 · V6 · V7). 저장소 밖 /home/daniel/a227-gortex($ISO) 전용.
#  - bwrap --unshare-all(net · pid · ipc · uts · cgroup · user) · --new-session · --die-with-parent
#  - 필요한 경로만: /usr(+ /bin /lib /lib64 /sbin 심링크) · /etc 최소 4 파일 · 모듈캐시 ro
#  - $ISO/bin · $ISO/etc ro, xdg · tmp · gocache · log · snap · home 만 rw
#  - 정책 파일 둘(.gortex.yaml · config.yaml)은 $ISO/etc 원본을 ro 로 덮음(V4)
#  - 끝에 --remount-ro / : 허용 바인드 밖 쓰기는 EROFS(V6). /tmp · /run 은 래퍼 전용 tmpfs
#  - 안쪽 첫 명령이 /proc/$$/fd 가 0 1 2 뿐이고 그 셋이 socket 이 아닌지 확인하고 아니면 97 로 끝냄(V2).
#    (Claude Bash 도구는 파이프라인에서 stdin 을 하네스 소켓으로 줄 때가 있음 — 2026-12-05 실측. 호출 때 </dev/null) 목록은 /tmp 파일로 받음 —
#    명령 치환으로 받으면 그 파이프가 sh 의 fd 3 으로, 바깥 sh 의 리다이렉션은 dash 가 fd 10 에 저장해 거짓 실패함
#    (2026-12-05 실측). 그래서 자식 sh 가 부모($PPID)의 fd 를 자기 리다이렉션으로 적음
#  - 환경은 env -i 로 비우고 아래 값만 넣음(evidence 3-4 를 D1 경로 구조로 고침, V1 GORTEX_GO_TYPES_TESTS=1)
# 사용: sandbox.sh [--positive-control-docker] <명령> [인자…]
#   --positive-control-docker : V2 양성 대조 전용 — docker 소켓 하나를 일부러 바인드함(그때 보내는 요청은 _ping 하나뿐)
set -euo pipefail
ISO=${A227_ISO:-/home/daniel/a227-gortex}  # gstack v3 P3-9: 재측정 때 바꿀 곳은 env A227_ISO 하나(기본값 = 이번 실행 경로)
SNAP=$ISO/snap/TossOS
extra=()
if [ "${1:-}" = "--positive-control-docker" ]; then extra=(--ro-bind /var/run/docker.sock /run/docker.sock); shift; fi
TOOLS="graph_stats,search_symbols,find_files,get_symbol,get_file_summary,get_callers,get_call_chain,find_usages,find_implementations,get_class_hierarchy,get_dependencies,get_dependents,graph_query,tool_profile"
exec /usr/bin/bwrap \
  --unshare-all --new-session --die-with-parent \
  --proc /proc --dev /dev --tmpfs /tmp --tmpfs /run \
  --ro-bind /usr /usr \
  --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 --symlink usr/sbin /sbin \
  --ro-bind /etc/passwd /etc/passwd --ro-bind /etc/group /etc/group \
  --ro-bind /etc/nsswitch.conf /etc/nsswitch.conf --ro-bind /etc/ld.so.cache /etc/ld.so.cache \
  --ro-bind /home/daniel/go/pkg/mod /home/daniel/go/pkg/mod \
  --ro-bind "$ISO/bin" "$ISO/bin" --ro-bind "$ISO/etc" "$ISO/etc" \
  --bind "$ISO/xdg" "$ISO/xdg" --bind "$ISO/tmp" "$ISO/tmp" --bind "$ISO/gocache" "$ISO/gocache" \
  --bind "$ISO/log" "$ISO/log" --bind "$ISO/snap" "$ISO/snap" --bind "$ISO/home" "$ISO/home" \
  --ro-bind "$ISO/etc/gortex.yaml" "$SNAP/.gortex.yaml" \
  --ro-bind "$ISO/etc/config.yaml" "$ISO/xdg/config/gortex/config.yaml" \
  "${extra[@]}" \
  --chdir "$SNAP" \
  --remount-ro / \
  /usr/bin/env -i \
    HOME="$ISO/home" PATH="$ISO/bin:/usr/local/go/bin:/usr/bin:/bin" LANG=C.UTF-8 \
    XDG_CONFIG_HOME="$ISO/xdg/config" XDG_DATA_HOME="$ISO/xdg/data" \
    XDG_CACHE_HOME="$ISO/xdg/cache" XDG_RUNTIME_DIR="$ISO/xdg/run" TMPDIR="$ISO/tmp" \
    GORTEX_DAEMON_SOCKET="$ISO/xdg/run/gortex.sock" GORTEX_DAEMON_PIDFILE="$ISO/xdg/run/daemon.pid" \
    GORTEX_DAEMON_LOGFILE="$ISO/log/daemon.log" \
    GORTEX_AUTOSTART=0 GORTEX_TELEMETRY=0 DO_NOT_TRACK=1 \
    GORTEX_EMBEDDING_OFFLINE=1 GORTEX_LSP_DISABLE=all GORTEX_GO_TYPES_TESTS=1 \
    GORTEX_TOOLS="$TOOLS" GORTEX_TOOLS_MODE=hide \
    GOPATH=/home/daniel/go GOMODCACHE=/home/daniel/go/pkg/mod GOCACHE="$ISO/gocache" \
    GOPROXY=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0 \
    GIT_CEILING_DIRECTORIES="$ISO/snap" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 \
  /usr/bin/sh -c '/usr/bin/sh -c "ls /proc/\$PPID/fd > /tmp/.a227-fd; for i in 0 1 2; do readlink /proc/\$PPID/fd/\$i; done > /tmp/.a227-fdt"; f=$(tr "\n" " " < /tmp/.a227-fd); s=$(grep -c "^socket:" /tmp/.a227-fdt); [ "$f" = "0 1 2 " ] && [ "$s" = 0 ] || { echo "A227 FD CHECK FAIL: fds=[$f] stdio-sockets=$s" >&2; exit 97; }; exec "$@"' a227-fdcheck "$@"
